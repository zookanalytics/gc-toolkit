#!/usr/bin/env bash
# bd-lib.test.sh — hermetic tests for bd_list, the anchor graph's read and
# backfill (bd_anchor_children, bd_anchor_backfill), and the per-rig state key,
# the pass lock and pass_child (state_key, rig_state_key, take_pass_lock,
# pass_child).
#
# Call counts come from STUB_GC_LOG, where the stub gc logs every invocation one
# per line; a `gc bd list` logs a line starting `bd list`.
#
# warn and die, the report every script that sources the library makes, row_meta,
# the metadata read it shares with them, bd_gates_open_under_key, the order
# every writer and reader of one situation's human gates reads them in, and
# $DISPOSITION_JQ, the one reading of a disposition, are pinned first; they read
# no store. bd_disposed_to, its store read, follows them. The readers that judge
# a gate by $HUMAN_GATE_JQ are checked last, for sourcing it rather than copying
# it.
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-bd-lib-test.XXXXXX")"; trap 'rm -rf "$TMP"' EXIT
. "$HERE/test-harness.sh"
harness_init
. "$HERE/bd-lib.sh"

# --- warn and die: a script's report, under its name, and die's exit status -----
LIB="$HERE/bd-lib.sh"
report() { # <script body> -> the script's stderr and its exit status, one line each
  mkdir -p "$TMP/report"
  printf '. "%s"\n%s\n' "$LIB" "$1" > "$TMP/report/thing.sh"
  bash "$TMP/report/thing.sh" 2>&1; echo "rc=$?"
}
eq "$(report 'warn careful now')" "thing: careful now
rc=0" "warn reports under the script's file name, without .sh, and every word"
eq "$(report 'PROG=other; warn careful now')" "other: careful now
rc=0" "…and under \$PROG when the script sets one"
eq "$(report 'die stopped')" "thing: stopped
rc=1" "die exits 1 by default"
eq "$(report 'DIE_STATUS=4; die stopped')" "thing: stopped
rc=4" "…or the script's own DIE_STATUS"
eq "$(report 'DIE_STATUS=4; die stopped 7')" "thing: stopped
rc=7" "…and the status a call gives wins over both"

# --- row_meta: one metadata value off a show row, as a string -----------------
ROW='[{"id":"tk-m","metadata":{"branch":"polecat/tk-m","pr_number":42,"gc.routed_to":"rig/pool"}}]'
eq "$(row_meta "$ROW" branch)" "polecat/tk-m" "row_meta reads a metadata value"
eq "$(row_meta "$ROW" pr_number)" "42" "…a number as its string"
eq "$(row_meta "$ROW" gc.routed_to)" "rig/pool" "…a dotted key whole"
eq "$(row_meta "$ROW" target)" "" "…an absent key as empty"
eq "$(row_meta '{"error":"no issues found"}' branch)" "" "…and a row that is not a show array as empty"

# --- row_meta_all: every metadata value of a row, as row_meta reads each -------
# Values whose reading row_meta settles: a number, false and null, an object,
# newlines inside and at the end, shell syntax a reader must not run, and keys a
# subscript must keep whole.
WIDE=$(jq -nc '[{id: "tk-w", metadata: {branch: "polecat/tk-w", n: 42, f: false, z: null, o: {a: [1, "b"]},
  nl: "one\ntwo\n\n", only: "\n\n", sh: "it'"'"'s $(touch '"$TMP"'/ran) `touch '"$TMP"'/ran` ${HOME} \\ \"q\"",
  "gc.routed_to": "rig/pool", "a]b[c": "bracketed", "q'"'"'k": "quoted key", "sp ace": "spaced"}}]')
row_meta_all WIDE_META "$WIDE"
eq "$?" 0 "row_meta_all reads a row"
same=1
for k in branch n f z o nl only sh gc.routed_to "a]b[c" "q'k" "sp ace" absent; do
  [ "${WIDE_META[$k]-}" = "$(row_meta "$WIDE" "$k")" ] || { same=0; bad "…row_meta_all reads '$k' as '${WIDE_META[$k]-}', row_meta as '$(row_meta "$WIDE" "$k")'"; }
done
[ "$same" = 1 ] && ok "…each key as row_meta reads it, an absent one as empty"
eq "${WIDE_META[nl]-}" "one
two" "…a value losing the newlines that end it, as a command substitution drops them"
eq "$([ -e "$TMP/ran" ] && echo ran || echo not-run)" "not-run" "…and runs nothing a value spells"
row_meta_all WIDE_META "$ROW"
eq "${#WIDE_META[@]}:${WIDE_META[branch]-}:${WIDE_META[n]-}" "3:polecat/tk-m:" "…emptying the array before it reads the next row"
eq "$(row_meta_all WIDE_META '[{"metadata":{"":"blank","k":"v"}}]' 2>&1; echo "${#WIDE_META[@]}:${WIDE_META[k]-}")" "1:v" \
  "…a key that is empty taking no subscript, and saying nothing about it"
row_meta_all WIDE_META '{"error":"no issues found"}'
eq "${#WIDE_META[@]}" 0 "…and a row that is not a show array as no key at all"
row_meta_all 'not-a-name' "$ROW"
eq "$?" 2 "…and refuses an array name that is not a name"

# --- bd_gates_open_under_key: the open gates under a key, in the one order ----
# gate_row <id> <key> <status> <created_at> — one row as bd_human_gates prints it.
gate_row() { jq -nc --arg id "$1" --arg k "$2" --arg st "$3" --arg at "$4" \
  '{id: $id, status: $st, issue_type: "gate", await_type: "human", await_id: $k} + (if $at == "" then {} else {created_at: $at} end)'; }
open_ids() { bd_gates_open_under_key "$1" | jq -r '[.[].id] | join(" ")'; }
GATES_IN="[$(gate_row g-late k open 2026-10-22T00:00:02Z),$(gate_row g-b k open 2026-10-22T00:00:01Z),$(gate_row g-a k open 2026-10-22T00:00:01Z),$(gate_row g-shut k closed 2026-10-21T00:00:00Z),$(gate_row g-other other open 2026-10-21T00:00:00Z)]"
eq "$(printf '%s' "$GATES_IN" | open_ids k)" "g-a g-b g-late" "bd_gates_open_under_key keeps the open gates under the key, by created_at, then id"
eq "$(printf '%s' "$GATES_IN" | open_ids none)" "" "…and is an empty array when none is open under the key"
# created_at is read as a time. As text, '.' sorts before 'Z', so a fraction
# would sort ahead of the whole second it follows, and an offset would sort by
# its local clock.
GATES_IN="[$(gate_row g-whole k open 2026-10-22T00:00:01Z),$(gate_row g-frac k open 2026-10-22T00:00:00.900Z),$(gate_row g-zero k open 2026-10-22T00:00:00Z)]"
eq "$(printf '%s' "$GATES_IN" | open_ids k)" "g-zero g-frac g-whole" "…a fractional second sorts after the whole second it follows"
GATES_IN="[$(gate_row g-utc k open 2026-10-22T00:00:00Z),$(gate_row g-east k open 2026-10-22T01:59:59+02:00),$(gate_row g-west k open 2026-10-21T17:59:58-06:00)]"
eq "$(printf '%s' "$GATES_IN" | open_ids k)" "g-west g-east g-utc" "…an offset is read as the instant it names"
GATES_IN="[$(gate_row g-none k open ""),$(gate_row g-word k open yesterday),$(gate_row g-late k open 2026-10-22T00:00:02Z),$(gate_row g-early k open 2026-10-22T00:00:01Z)]"
eq "$(printf '%s' "$GATES_IN" | open_ids k)" "g-early g-late g-none g-word" "…a created_at that is absent or not a time sorts after every one that is, then by id"
for bad_in in '{"error":"not found"}' ''; do
  out=$(printf '%s' "$bad_in" | bd_gates_open_under_key k); rc=$?
  eq "$rc" 1 "…returns 1 on input that is not an array ('$bad_in')"
  eq "$out" "" "…and prints nothing then"
done

# --- $DISPOSITION_JQ: the successor a disposed bead names, off either row shape -
# A `gc bd list` row names an edge's far bead by depends_on_id and its type as
# type; a `gc bd show` row names it by the far bead's id and dependency_type.
disp() { printf '%s' "$1" | jq -r "$DISPOSITION_JQ"'.[0] | [disposed_to, duplicate_to] | join("|")'; }
eq "$(disp '[{"id":"a","dependencies":[{"issue_id":"a","depends_on_id":"b","type":"supersedes"}]}]')" "b|" \
  "disposed_to reads a list row's supersedes edge, which names no canonical"
eq "$(disp '[{"id":"a","dependencies":[{"issue_id":"a","depends_on_id":"c","type":"duplicates"}]}]')" "c|c" \
  "…and a duplicates edge, which also names the canonical"
eq "$(disp '[{"id":"a","dependencies":[{"id":"b","dependency_type":"supersedes"}]}]')" "b|" \
  "…a show row's edge by the far bead's id"
eq "$(disp '[{"id":"a","dependencies":[{"id":"p","dependency_type":"parent-child"},{"issue_id":"a","depends_on_id":"g","type":"blocks"},{"issue_id":"a","depends_on_id":"b","type":"supersedes"}]}]')" "b|" \
  "…past the edges of other types"
eq "$(disp '[{"id":"a","dependencies":[{"id":"p","dependency_type":"parent-child"},{"id":"t","dependency_type":"tracks"}]}]')" "|" \
  "…and names none for a bead whose edges are all of other types"
eq "$(disp '[{"id":"a","metadata":{"gc.superseded_by":"b"}}]')" "|" \
  "…or for one that carries only the retired key"

# --- bd_exact_row and bd_disposed_to: a bead's own list row --------------------
# The edge onto x-1, a bead in another rig's store, rides only the list row.
store '[{"id":"tk-d","status":"closed","metadata":{},"dependencies":[{"issue_id":"tk-d","depends_on_id":"x-1","type":"supersedes","external":true}]},
        {"id":"tk-n","status":"closed","metadata":{}},
        {"id":"tk-g","status":"closed","issue_type":"gate","metadata":{},"dependencies":[{"issue_id":"tk-g","depends_on_id":"tk-g2","type":"supersedes"}]}]'
out=$(bd_exact_row tk-n); rc=$?
eq "$rc/$(printf '%s' "$out" | jq -r 'map(.id) | join(",")')" "0/tk-n" "bd_exact_row answers the bead's own row, whatever else the listing holds"
out=$(bd_exact_row tk-g); rc=$?
eq "$rc/$(printf '%s' "$out" | jq -r 'map(.id) | join(",")')" "0/tk-g" "…a gate's, which a plain list hides"
out=$(bd_exact_row tk-gone); rc=$?
eq "$rc/$out" "0/[]" "…no row for a bead the store does not hold, at exit 0"
out=$(STUB_LIST_FAIL=1 bd_exact_row tk-n); rc=$?
eq "$rc/$out" "1/" "…and returns 1 for a read that fails"
out=$(STUB_LIST_TRAILING=tk-n bd_exact_row tk-n); rc=$?
eq "$rc/$out" "1/" "…or an answer with unreadable bytes after the listing"
out=$(_bd_call() { printf '{"error":"database is locked"}'; }; bd_exact_row tk-n); rc=$?
eq "$rc/$out" "1/" "…or an answer that is no listing, at exit 0"
: > "$STUB_GC_LOG"
out=$(bd_disposed_to tk-d); rc=$?
eq "$rc/$out" "0/x-1" "bd_disposed_to names the successor an edge into another store records"
has "$(cat "$STUB_GC_LOG")" "bd list --id tk-d --all --include-gates --include-infra --include-templates" "…read off the bead's list row, every type included"
out=$(bd_disposed_to tk-g); rc=$?
eq "$rc/$out" "0/tk-g2" "…and names a gate's successor too"
out=$(bd_disposed_to tk-n); rc=$?
eq "$rc/$out" "0/" "…prints nothing for a bead that names none"
out=$(bd_disposed_to tk-gone); rc=$?
eq "$rc/$out" "1/" "…returns 1 for a bead the store does not hold"
out=$(STUB_LIST_FAIL=1 bd_disposed_to tk-d); rc=$?
eq "$rc/$out" "1/" "…and for a read that fails, so 'none' and 'unread' stay apart"
: > "$STUB_GC_LOG"
bd_disposed_to tk-d "$TMP/other/.beads" >/dev/null
has "$(cat "$STUB_GC_LOG")" "--db $TMP/other/.beads" "…and reads another store when named one"

# --- bd_same_store: the prefix up to an id's first hyphen names its store ------
: > "$STUB_GC_LOG"
bd_same_store tk-a1.2 tk-b; r1=$?
bd_same_store tk-a hq-wisp-x1; r2=$?
bd_same_store hq-wisp-x1 hq-b; r3=$?
bd_same_store tk-a tkx-a; r4=$?
bd_same_store wb gate1; r5=$?
bd_same_store tk-a gate1; r6=$?
eq "$r1$r2$r3$r4$r5$r6/$(wc -c < "$STUB_GC_LOG" | tr -d ' ')" "010100/0" \
  "bd_same_store: one prefix is one store, a child id and a wisp id included, a longer prefix is another store, an id with no hyphen carries no prefix to differ, as bd reads it, and it reads nothing"

store '[{"id":"tk-a","status":"open","assignee":"","title":"a","notes":"","metadata":{"anchor_bead":"tk-anc"}}]'

list_calls() { grep -c '^bd list' "$STUB_GC_LOG" 2>/dev/null; }
reset_log()  { : > "$STUB_GC_LOG"; }

# --- bd_list: every call reads the server -------------------------------------
reset_log
a=$(bd_list --status=open); rc=$?
b=$(bd_list --status=open)
eq "$rc" 0 "bd_list returns 0 on a readable array"
has "$a" 'tk-a' "bd_list returns the row"
eq "$a" "$b" "repeated reads agree"
eq "$(list_calls)" 2 "every call hits the server"

# --- a server error is "could not tell", never "none" -------------------------
export STUB_LIST_FAIL=1
bd_list --status=open; rc=$?
unset STUB_LIST_FAIL
eq "$rc" 1 "a server error returns non-zero (could not tell)"

# --- the anchor graph -----------------------------------------------------------
dep_calls()  { grep -c '^bd dep list' "$STUB_GC_LOG" 2>/dev/null; }
dep_adds()   { grep -c '^bd dep add' "$STUB_GC_LOG" 2>/dev/null; }
kv_calls()   { grep -c '^bd kv' "$STUB_GC_LOG" 2>/dev/null; }
edges()      { LC_ALL=C sort "$STUB_DEPS" | paste -sd' ' -; }
ids_of()     { printf '%s' "$1" | jq -r '[ .[].id ] | sort | join(",")'; }
mark_store() { printf '%s=%s\n' "$ANCHOR_JOINED_KEY" 2026-10-11T00:00:00Z > "$STUB_KV"; }
ALL=open,in_progress,blocked,deferred,hooked,pinned,closed
LIVE=open,in_progress,blocked,deferred,hooked,pinned

# One anchor in every shape a child can take: closed children with the edge, a
# validation pass joined by a tracks edge, an open review filed without the edge, a
# closed review filed without it, a convoy tracking the anchor, and a bead moved
# to another anchor that still carries its old edge.
store '[
  {"id":"tk-anc","status":"open","metadata":{"merge_result":"pull_request"}},
  {"id":"tk-two","status":"open","metadata":{"merge_result":"pull_request"}},
  {"id":"tk-r1","status":"closed","metadata":{"anchor_bead":"tk-anc","task_kind":"review"}},
  {"id":"tk-r2","status":"open","metadata":{"anchor_bead":"tk-anc","task_kind":"review"}},
  {"id":"tk-vis","status":"closed","metadata":{"anchor_bead":"tk-anc","task_kind":"validation"}},
  {"id":"tk-bare","status":"open","metadata":{"anchor_bead":"tk-anc","task_kind":"review"}},
  {"id":"tk-cbare","status":"closed","metadata":{"anchor_bead":"tk-anc","task_kind":"review"}},
  {"id":"tk-cv","status":"open","metadata":{}},
  {"id":"tk-mv","status":"closed","metadata":{"anchor_bead":"tk-two","task_kind":"rework"}}
]'
printf '%s\n' 'tk-r1|related|tk-anc' 'tk-r2|related|tk-anc' 'tk-vis|tracks|tk-anc' \
  'tk-cv|tracks|tk-anc' 'tk-mv|related|tk-anc' 'tk-r2|blocks|tk-anc' > "$STUB_DEPS"

# An unmarked store reads every child by anchor_bead, the read before the edge.
: > "$STUB_KV"; reset_log
kids=$(bd_anchor_children tk-anc "$ALL"); rc=$?
eq "$rc" 0 "unmarked: bd_anchor_children reads the anchor"
eq "$(ids_of "$kids")" "tk-bare,tk-cbare,tk-r1,tk-r2,tk-vis" \
  "unmarked: every bead naming the anchor in anchor_bead, closed included, edge or not"
eq "$(list_calls):$(dep_calls)" "1:0" "unmarked: …in one anchor_bead read, and no edge read"
has "$(grep '^bd list' "$STUB_GC_LOG")" "--status=$ALL" "unmarked: …over the statuses asked for"
reset_log
live=$(bd_anchor_children tk-anc "$LIVE")
eq "$(ids_of "$live")" "tk-bare,tk-r2" "a live read answers the live children, edge or not"
eq "$(list_calls):$(dep_calls):$(kv_calls)" "1:0:0" "…from one anchor_bead read, without asking for the mark"

# A marked store reads the live children by anchor_bead and the closed ones
# through the edge.
mark_store; reset_log
kids=$(bd_anchor_children tk-anc "$ALL"); rc=$?
eq "$rc" 0 "marked: bd_anchor_children reads the anchor"
eq "$(ids_of "$kids")" "tk-bare,tk-r1,tk-r2,tk-vis" \
  "marked: the live children whatever their edge, and the closed dependents naming the anchor (a tracks-joined validation pass is one; a convoy and a moved bead are not)"
eq "$(printf '%s' "$kids" | jq -r '[ .[] | select(.id == "tk-bare") | .status ] | .[0]')" "open" \
  "marked: an open review filed without the edge is read, so it holds its lane"
eq "$(printf '%s' "$kids" | jq -r '[ .[] | select(.id == "tk-cbare") ] | length')" "0" \
  "marked: a closed child without the edge is not read: the edge answers for the closed ledger"
eq "$(printf '%s' "$kids" | jq -r '[ .[] | .id ] | length')" "$(printf '%s' "$kids" | jq -r '[ .[] | .id ] | unique | length')" \
  "marked: …and no child is answered twice"
eq "$(list_calls):$(dep_calls):$(kv_calls)" "1:1:1" "marked: …in one mark read, one live anchor_bead read and one edge read"
has "$(grep '^bd list' "$STUB_GC_LOG")" "--status=$LIVE" "marked: …the anchor_bead read covering the live statuses only"
eq "$(dep_adds)" 0 "marked: a read writes nothing"
eq "$(printf '%s' "$kids" | jq -r '[ .[] | select(.id == "tk-r1") | .metadata.task_kind ] | .[0]')" "review" \
  "marked: a closed row carries the child's metadata"
reset_log
closed=$(bd_anchor_children tk-anc closed)
eq "$(ids_of "$closed")" "tk-r1,tk-vis" "marked: a closed-only read answers from the edge alone"
eq "$(list_calls):$(dep_calls)" "0:1" "marked: …with no anchor_bead read"

# A child that closes between the live read and the edge read is reported once,
# as the live read saw it. _bd_call is the hook every read goes through, so the
# test closes tk-r2 in the store right after the first of the two reads answers:
# the edge read going first would miss it, and no de-duplication would answer
# it twice.
_bd_call() {
  gc bd "$@"; local rc=$?
  if [ "${1:-}" != kv ] && [ ! -e "$TMP/flipped" ]; then
    : > "$TMP/flipped"
    jq -c 'map(if .id == "tk-r2" then .status = "closed" else . end)' "$STUB_STORE" > "$STUB_STORE.n" && mv "$STUB_STORE.n" "$STUB_STORE"
  fi
  return "$rc"
}
rm -f "$TMP/flipped"
kids=$(bd_anchor_children tk-anc "$ALL")
_bd_call() { gc bd "$@"; }
eq "$(printf '%s' "$kids" | jq -r '[ .[] | select(.id == "tk-r2") | .status ] | join(",")')" "open" \
  "marked: a child that closes between the two reads is reported once, live"
jq -c 'map(if .id == "tk-r2" then .status = "open" else . end)' "$STUB_STORE" > "$STUB_STORE.n" && mv "$STUB_STORE.n" "$STUB_STORE"

# Every read goes through _bd_call, so a script that pins its reads redefines it
# and the anchor reads follow (liveness-sweep.sh's --db pin).
_bd_call() { printf '%s\n' "$*" >> "$TMP/hook.log"; gc bd "$@"; }
: > "$TMP/hook.log"
bd_anchor_children tk-anc "$ALL" >/dev/null
_bd_call() { gc bd "$@"; }
eq "$(cut -d' ' -f1-2 "$TMP/hook.log" | paste -sd, -)" "kv get,list --metadata-field,dep list" \
  "the mark, the live read and the edge read all go through _bd_call"

# "Could not tell" is never "no children".
reset_log
export STUB_DEP_PARTIAL=1
kids=$(bd_anchor_children tk-anc "$ALL"); rc=$?
unset STUB_DEP_PARTIAL
[ "$rc" -ne 0 ] && ok "marked: a failed edge read is reported non-zero" || bad "a failed edge read read as no closed children"
eq "$kids" "" "…with nothing printed"
export STUB_LIST_FAIL=1
kids=$(bd_anchor_children tk-anc "$ALL"); rc=$?
unset STUB_LIST_FAIL
[ "$rc" -ne 0 ] && ok "marked: a failed live read is reported non-zero" || bad "a failed live read read as no live children"
kids=$(bd_anchor_children tk-gone "$ALL"); rc=$?
[ "$rc" -ne 0 ] && ok "marked: an anchor that does not resolve is reported non-zero" || bad "a missing anchor read as no children"
# A mark that does not read is an unmarked store: the read falls back to
# anchor_bead, which answers every child.
reset_log
kids=$(STUB_KV_FAIL=1 bd_anchor_children tk-anc "$ALL"); rc=$?
eq "$rc:$(ids_of "$kids")" "0:tk-bare,tk-cbare,tk-r1,tk-r2,tk-vis" \
  "an unreadable mark reads every child by anchor_bead"
eq "$(list_calls):$(dep_calls)" "1:0" "…in the one read an unmarked store makes"
: > "$STUB_KV"

# --- bd_anchor_backfill: join what the edge read does not reach -----------------
store '[
  {"id":"tk-old","status":"open","metadata":{"merge_result":"pull_request"}},
  {"id":"tk-o1","status":"closed","metadata":{"anchor_bead":"tk-old","task_kind":"review"}},
  {"id":"tk-o2","status":"open","metadata":{"anchor_bead":"tk-old","task_kind":"finding"}},
  {"id":"tk-o3","status":"closed","metadata":{"anchor_bead":"tk-old","task_kind":"rework"}},
  {"id":"tk-ok","status":"closed","metadata":{"anchor_bead":"tk-old","task_kind":"review"}},
  {"id":"tk-ov","status":"open","metadata":{"anchor_bead":"tk-old","task_kind":"validation"}},
  {"id":"tk-cv","status":"open","metadata":{}}
]'
printf '%s\n' 'tk-ok|related|tk-old' 'tk-ov|tracks|tk-old' 'tk-cv|tracks|tk-old' 'tk-o2|blocks|tk-old' > "$STUB_DEPS"
before=$(edges)
reset_log
out=$(bd_anchor_backfill tk-old --check); rc=$?
eq "$rc" 0 "backfill --check reads the anchor"
eq "$(printf '%s\n' "$out" | paste -sd, -)" "tk-o1,tk-o2,tk-o3" \
  "…naming each child its edge read does not reach, closed or live, and not one on the pair by another type"
eq "$(edges)" "$before" "…and writes nothing"
reset_log
out=$(bd_anchor_backfill tk-old); rc=$?
eq "$rc:$(printf '%s\n' "$out" | paste -sd, -)" "0:tk-o1,tk-o2,tk-o3" "backfill joins them and names them"
eq "$(dep_adds)" 1 "…in one write"
eq "$(edges)" "tk-cv|tracks|tk-old tk-o1|related|tk-old tk-o2|blocks|tk-old tk-o2|related|tk-old tk-o3|related|tk-old tk-ok|related|tk-old tk-ov|tracks|tk-old" \
  "…each child on the pair once, the one joined by tracks left on that edge"
out=$(bd_anchor_backfill tk-old); rc=$?
eq "$rc:$out" "0:" "a second backfill joins nothing"
# bd refuses the one-transaction write when one pair is refused; each pair is
# then joined alone, so the refused pair costs only itself.
printf '%s\n' 'tk-ok|related|tk-old' 'tk-ov|tracks|tk-old' > "$STUB_DEPS"
out=$(STUB_DEP_ADD_FAIL=tk-o2 bd_anchor_backfill tk-old 2>"$TMP/bf.err"); rc=$?
eq "$rc" 1 "backfill reports a pair bd refused"
eq "$(printf '%s\n' "$out" | paste -sd, -)" "tk-o1,tk-o3" "…after joining every other child pair by pair"
eq "$(grep -c '|related|' "$STUB_DEPS")" 3 "…so the refused pair is the only one left out"
has "$(cat "$TMP/bf.err")" "could not join tk-o2 to anchor tk-old" "…naming the refused pair"
has "$(cat "$TMP/bf.err")" "simulated refusal for tk-o2" "…with bd's reason"
export STUB_DEP_PARTIAL=1
bd_anchor_backfill tk-old >/dev/null 2>&1; rc=$?
unset STUB_DEP_PARTIAL
eq "$rc" 2 "backfill exits 2 when a read does not answer"

# --- state_key: one directory name per identity --------------------------------
ck() { printf '%s' "$1" | cksum | cut -d' ' -f1; }
eq "$(state_key gc-toolkit gc-toolkit)" "gc-toolkit" "state_key: a safe name that is its own identity is used as it is"
eq "$(state_key 'a/b' 'a/b')" "a_b-$(ck 'a/b')" "…a name with a character outside the safe set is its safe form and a checksum"
eq "$(state_key 'a_b' 'a_b')" "a_b" "…so it never lands on the name its safe form spells"
eq "$(state_key '..' '..')" "rig-$(ck '..')" "…a name that would climb out of its directory reads as rig"
eq "$(state_key '' '')" "rig-$(ck '')" "…and so does an empty one"
LONG="$(printf '%070d' 0 | tr 0 x)"
eq "$(state_key "$LONG" "$LONG")" "$(printf '%064d' 0 | tr 0 x)-$(ck "$LONG")" "…a name longer than 64 bytes is cut to 64, then the checksum"
eq "$(state_key dup /one/dup)" "dup-$(ck /one/dup)" "…and a name that reads other than its identity carries the identity's checksum"

# --- rig_state_key: GC_RIG, else the rig root, else _unscoped -----------------
eq "$(GC_RIG=gc-toolkit GC_RIG_ROOT=/x/gc-toolkit rig_state_key)" "gc-toolkit" "rig_state_key: GC_RIG names the rig"
eq "$(GC_RIG_ROOT=/one/dup rig_state_key)" "dup-$(ck /one/dup)" "…with only GC_RIG_ROOT, the root's last element and a checksum of the whole root"
[ "$(GC_RIG_ROOT=/one/dup rig_state_key)" != "$(GC_RIG_ROOT=/two/dup rig_state_key)" ] \
  && ok "…so two roots that end in one name keep apart" || bad "two roots that end in one name share a key"
eq "$(GC_RIG_ROOT=/one/dup/ rig_state_key)" "dup-$(ck /one/dup/)" "…a trailing slash still reads the last element"
eq "$(rig_state_key)" "_unscoped" "…and with neither the key is _unscoped"

# --- take_pass_lock: one pass at a time ------------------------------------------
lock_free() { ( exec 8>>"$1/pass.lock"; flock -n 8 ) 2>/dev/null; }
await_file() { local i=0; while [ ! -e "$1" ] && [ "$i" -lt 400 ]; do sleep 0.05; i=$((i + 1)); done; [ -e "$1" ]; }
LD="$TMP/locks/rig"
out=$(take_pass_lock "$LD" 60; rc=$?
      printf 'rc=%s note=%s\n' "$rc" "$LOCK_NOTE"
      if lock_free "$LD"; then echo held=no; else echo held=yes; fi
      if { : >&9; } 2>/dev/null; then echo fd9=open; else echo fd9=closed; fi)
has "$out" "rc=0 note=" "take_pass_lock: a free lock is taken (0)"
has "$out" "held=yes" "…and held while the process that took it runs"
has "$out" "fd9=open" "…on fd 9"
read -r hpid hsince < "$LD/pass.holder"
eq "$hpid" "$$" "…recording the pid of the process that took it"
case "$hsince" in ''|*[!0-9]*) bad "…and when it took it (got '$hsince')" ;; *) ok "…and when it took it" ;; esac
lock_free "$LD" && ok "…and freed once that process exits" || bad "the lock outlived the process that took it"
( exec 9>>"$LD/pass.lock"; flock -n 9 || exit 1; : > "$TMP/lock-held"
  i=0; while [ ! -e "$TMP/lock-release" ] && [ "$i" -lt 6000 ]; do sleep 0.05; i=$((i + 1)); done ) </dev/null >/dev/null 2>&1 &
LH=$!
if await_file "$TMP/lock-held"; then
  printf '%s %s\n' "$LH" "$(( $(date -u +%s) - 5 ))" > "$LD/pass.holder"
  out=$(take_pass_lock "$LD" 60; rc=$?
        printf 'rc=%s note=%s\n' "$rc" "$LOCK_NOTE"
        if { : >&9; } 2>/dev/null; then echo fd9=open; else echo fd9=closed; fi)
  has "$out" "rc=1 note=pid $LH, " "take_pass_lock: a lock another pass took inside the stall bound is busy (1), naming that pass"
  has "$out" "s elapsed" "…and how long it has held the lock"
  has "$out" "fd9=closed" "…and a busy lock leaves no descriptor open"
  printf '%s 1\n' "$LH" > "$LD/pass.holder"
  eq "$(take_pass_lock "$LD" 60; echo "rc=$?")" "rc=2" "…one taken longer ago than the stall bound is stalled (2)"
  rm -f "$LD/pass.holder"
  eq "$(take_pass_lock "$LD" 60; echo "rc=$? note=$LOCK_NOTE")" "rc=1 note=pid unknown" "…and a holder that left no record is busy, by an unknown pid"
else
  bad "the holder fixture never took the lock"
fi
: > "$TMP/lock-release"; wait "$LH" 2>/dev/null
mkdir -p "$TMP/noflock"
eq "$(PATH="$TMP/noflock" take_pass_lock "$LD" 60; echo "rc=$? note=$LOCK_NOTE")" "rc=3 note=flock not found on PATH" \
  "take_pass_lock: with no flock on PATH there is no lock (3)"
mkdir -p "$TMP/locks/blocked/pass.lock"
eq "$(take_pass_lock "$TMP/locks/blocked" 60; echo "rc=$? note=$LOCK_NOTE")" "rc=3 note=cannot create $TMP/locks/blocked/pass.lock" \
  "…nor with a lock file that cannot be created"

# --- pass_child: nothing a pass runs holds the lock after it ----------------------
eq "$(pass_child sh -c 'exit 7'; echo "$?")" "7" "pass_child: returns the program's status"
# A pass that takes the lock and runs one program through pass_child. The
# program records whether it was handed fd 9, leaves a process running that
# keeps every descriptor it has, and waits for its release.
cat > "$TMP/pass.sh" <<'PASS'
. "$1"
take_pass_lock "$2" 60 || exit 9
pass_child "$3"
PASS
cat > "$TMP/prog.sh" <<'PROG'
#!/usr/bin/env bash
if { : >&9; } 2>/dev/null; then echo open; else echo closed; fi > "$PROG_DIR/fd9"
( exec sleep 300 ) </dev/null >/dev/null 2>&1 &
echo "$!" > "$PROG_DIR/daemon"
: > "$PROG_DIR/started"
i=0; while [ ! -e "$PROG_DIR/release" ] && [ "$i" -lt 6000 ]; do sleep 0.05; i=$((i + 1)); done
PROG
chmod +x "$TMP/prog.sh"
export PROG_DIR="$TMP/prog"; mkdir -p "$PROG_DIR"
LC="$TMP/locks/child"
bash "$TMP/pass.sh" "$HERE/bd-lib.sh" "$LC" "$TMP/prog.sh" </dev/null >/dev/null 2>&1 &
PP=$!
if await_file "$PROG_DIR/started"; then
  eq "$(cat "$PROG_DIR/fd9")" "closed" "pass_child: the program runs without fd 9"
  kill -9 "$PP" 2>/dev/null; wait "$PP" 2>/dev/null
  lock_free "$LC" && bad "killing the pass by itself freed the lock while its program ran on" \
    || ok "…the lock stays held while it runs, though the pass that started it was killed"
  : > "$PROG_DIR/release"
  i=0; while ! lock_free "$LC" && [ "$i" -lt 400 ]; do sleep 0.05; i=$((i + 1)); done
  lock_free "$LC" && ok "…and is freed once the program exits" || bad "the lock outlived the program pass_child ran"
  dpid="$(cat "$PROG_DIR/daemon" 2>/dev/null)"
  if [ -n "$dpid" ] && kill -0 "$dpid" 2>/dev/null; then
    ok "…while the process the program left behind still runs, holding no lock"
  else
    bad "the process the program leaves behind never ran, so nothing about it was proven"
  fi
  [ -n "$dpid" ] && kill "$dpid" 2>/dev/null
else
  bad "the pass fixture never started its program"
  : > "$PROG_DIR/release"; kill -9 "$PP" 2>/dev/null; wait "$PP" 2>/dev/null
fi

# --- bd_open_human_gates: one bead's open human gates, by the one rule ----------
# A gate blocks its bead through a `blocks` edge (gate|blocks|bead). A human gate
# holds in every status but closed, a pinned one included. A closed gate, a gate
# of another type, and a gate that blocks some other bead are not this bead's
# open human gates.
store '[{"id":"hg-bead","status":"open","title":"waits","metadata":{}},
  {"id":"tk-a","status":"open","title":"another bead","metadata":{}},
  {"id":"hg-open","status":"open","issue_type":"gate","await_type":"human","await_id":"k1","title":"asks"},
  {"id":"hg-pinned","status":"pinned","issue_type":"gate","await_type":"human","await_id":"k2","title":"pinned"},
  {"id":"hg-closed","status":"closed","issue_type":"gate","await_type":"human","await_id":"k1","title":"answered","close_reason":"ruled: yes"},
  {"id":"hg-timer","status":"open","issue_type":"gate","await_type":"timer","await_id":"k1","title":"a timer"},
  {"id":"hg-other","status":"open","issue_type":"gate","await_type":"human","await_id":"k1","title":"blocks another bead"}]'
printf '%s\n' "hg-open|blocks|hg-bead" "hg-pinned|blocks|hg-bead" "hg-closed|blocks|hg-bead" \
  "hg-timer|blocks|hg-bead" "hg-other|blocks|tk-a" > "$STUB_DEPS"
got=$(bd_open_human_gates hg-bead); rc=$?
eq "$rc" 0 "bd_open_human_gates: a bead whose gates read answers 0"
eq "$(printf '%s' "$got" | jq -c '[.[].id] | sort')" '["hg-open","hg-pinned"]' "…with the open human gates its blocks edges reach, a pinned one included"
eq "$(bd_open_human_gates hg-bead k1 | jq -c '[.[].id]')" '["hg-open"]' "…and with a key, only the open ones under that key"
eq "$(bd_open_human_gates hg-bead k9 | jq -c '.')" '[]' "…an empty array when nothing open is under the key"
got=$(bd_open_human_gates tk-missing); rc=$?
[ "$rc" -ne 0 ] && ok "…non-zero for a bead the store cannot find" || bad "a bead the store cannot find answered 0"
eq "$got" "" "…and nothing printed, so no reader takes it for no gate"
export STUB_DEP_PARTIAL=1
got=$(bd_open_human_gates hg-bead); rc=$?
unset STUB_DEP_PARTIAL
[ "$rc" -ne 0 ] && [ -z "$got" ] && ok "…and the same for a gate read that fails after printing an array" \
  || bad "a failed gate read answered rc=$rc with '$got'"

# The readers rely on these fields of each row, which the read hands on whole:
# the assignee that says a person holds the gate, the description that carries
# its message, and the type fields the rule reads.
store '[{"id":"hf-bead","status":"open","title":"waits","metadata":{}},
  {"id":"hf-gate","status":"open","issue_type":"gate","await_type":"human","await_id":"k1","title":"asks",
   "assignee":"pat","description":"the whole message\nover two lines","created_at":"2026-10-24T00:00:00Z"},
  {"id":"hf-closed","status":"closed","issue_type":"gate","await_type":"human","await_id":"k1","title":"done",
   "close_reason":"ruled: yes","closed_at":"2026-10-24T01:00:00Z"}]'
printf '%s\n' "hf-gate|blocks|hf-bead" "hf-closed|blocks|hf-bead" > "$STUB_DEPS"
row=$(bd_human_gates hf-bead | jq -c '.[] | select(.id == "hf-gate")')
eq "$(printf '%s' "$row" | jq -r '.assignee')" "pat" "bd_human_gates: a row carries the gate's assignee"
eq "$(printf '%s' "$row" | jq -r '.description')" "the whole message
over two lines" "…its description whole"
eq "$(printf '%s' "$row" | jq -r '[.issue_type, .await_type, .await_id, .status, .title, .created_at] | join(" ")')" \
  "gate human k1 open asks 2026-10-24T00:00:00Z" "…and the fields the open-gate rule and the dedup read"
eq "$(bd_human_gates hf-bead | jq -r '.[] | select(.id == "hf-closed") | [.close_reason, .closed_at] | join(" ")')" \
  "ruled: yes 2026-10-24T01:00:00Z" "…and a closed gate its answer and when it came"
eq "$(bd_open_human_gates hf-bead k1 | jq -r '.[0].assignee')" "pat" "bd_open_human_gates hands the same rows on"

# The listing form of the same rule, for a reader that reads many beads at once.
LISTING='[{"id":"g1","issue_type":"gate","await_type":"human","status":"open"},
  {"id":"g2","issue_type":"gate","await_type":"human","status":"closed"},
  {"id":"g3","issue_type":"gate","await_type":"timer","status":"open"},
  {"id":"g4","issue_type":"gate","await_type":"human","status":"pinned"},
  {"id":"w1","issue_type":"task","status":"open","dependencies":[
     {"issue_id":"w1","depends_on_id":"g1","type":"blocks"},
     {"issue_id":"w1","depends_on_id":"g4","type":"tracks"}]}]'
eq "$(printf '%s' "$LISTING" | jq -c "$HUMAN_GATE_JQ"'open_human_gates')" '["g1","g4"]' "open_human_gates: the listing's open human gates, by the same rule"
eq "$(printf '%s' "$LISTING" | jq -c "$HUMAN_GATE_JQ"'open_human_gates as $g | .[] | select(.id == "w1") | gates_blocking($g)')" '["g1"]' \
  "gates_blocking: the open gates a row's own blocks edges reach, and no other edge type"
eq "$(printf '%s' "$LISTING" | jq -c "$HUMAN_GATE_JQ"'open_human_gates as $g | [.[] | select(blocked_by_any($g)) | .id]')" '["w1"]' \
  "blocked_by_any: the rows a gate holds"

# The readers that judge one bead's blockers or a store's gates by this rule
# source it, and keep to themselves only which edges they follow and which key a
# gate is filed under. A test of a gate's await type in one of them is a second
# definition of a human gate. Comment lines are left out, so a reader that names
# the rule in prose but no longer applies it still fails.
ROOT="$(cd "$HERE/../.." && pwd)"
r=doctor/check-blocked-work-armed/run.sh
code=$(grep -vE '^[[:space:]]*#' "$ROOT/$r")
if grep -qE '^[[:space:]]*\.[[:space:]].*bd-lib\.sh' <<< "$code"; then ok "(READERS) $r sources bd-lib.sh"
else bad "(READERS) $r sources bd-lib.sh"; fi
if grep -q 'HUMAN_GATE_JQ' <<< "$code" && grep -q 'open_human_gate' <<< "$code"; then
  ok "(READERS) …and judges a gate by \$HUMAN_GATE_JQ's open_human_gate"
else bad "(READERS) $r judges a gate by \$HUMAN_GATE_JQ's open_human_gate"; fi
if grep -q 'await_type' <<< "$code"; then bad "(READERS) $r tests no gate's await type itself"
else ok "(READERS) …and tests no gate's await type itself"; fi

echo
echo "passed: $PASS  failed: $FAIL"
[ "$FAIL" -eq 0 ]
