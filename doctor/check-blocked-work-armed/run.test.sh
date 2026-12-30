#!/usr/bin/env bash
# Hermetic test for doctor/check-blocked-work-armed. Stubs gc, bd, gctk and
# run-lib.sh's verbs only; no live city, Dolt, or network. Covers: the finding
# (blocked plainly-work bead with neither route nor arm, including one carrying
# only gc.execution_routed_to — provenance, not a dispatch path — and one whose
# route or arm holds only whitespace), every exemption (routed, armed, assigned,
# worked by a live run, merge anchor, an ask its PR's bead waits on, held by
# either hold label in any case, held by a converse sitting's gate, a first
# reaction's question or the validating closer's, or the question its
# recommendation names with a yes that carries it on, step/workflow metadata, a
# feedback pattern, decision/epic/infra types), a bead whose recommendation's
# yes leaves it to its own wait or whose question was answered or gone, a task
# shaped like an ask that no PR
# bead on its branch waits on or that only a parked rework child waits on, a
# bead carrying only the retired placement marker, the per-rig labelling, the
# remedy string, the fail-closed probes (unreadable blocked listing, unreadable
# runs, unreadable gate listing, unreadable recommendation, a dry run that
# names no carries_on, unreadable rig
# list), a raw control byte in a listing's row, and the quiet paths (empty
# store, all-armed store).
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# gc's own handling of the store a gc bd call names, refused by path and found
# by rig or city, before the bd stub answers (gc-bd.stub.sh).
export GC_BD_STUB="$HERE/../../assets/scripts/gc-bd.stub.sh"
CHECK="$HERE/run.sh"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-check-blocked-work-armed-test.XXXXXX")"; trap 'rm -rf "$TMP"' EXIT
PASS=0; FAIL=0
ok()  { PASS=$((PASS + 1)); echo "ok   - $1"; }
bad() { FAIL=$((FAIL + 1)); echo "FAIL - $1"; }
eq()  { if [ "$1" = "$2" ]; then ok "$3"; else bad "$3 (got '$1' want '$2')"; fi; }
has() { case "$1" in *"$2"*) ok "$3" ;; *) bad "$3 (missing '$2' in: $1)" ;; esac; }
hasnt() { case "$1" in *"$2"*) bad "$3 (found '$2')" ;; *) ok "$3" ;; esac; }

mkdir -p "$TMP/bin" "$TMP/stores" "$TMP/alpha" "$TMP/beta" "$TMP/pack"
cat > "$TMP/rigs.json" <<EOF
{"rigs":[
  {"name":"alpha","path":"$TMP/alpha"},
  {"name":"beta","path":"$TMP/beta"}]}
EOF

{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/bin/gc" <<'GC'
case "$1 $2" in
  "rig list") rc="${RIGS_RC:-0}"; [ "$rc" -eq 0 ] || exit "$rc"; cat "$RIGS_JSON" ;;
  "bd "*)     shift; VIA_GC_BD=1 exec "$GC_BD_STUB" run "$RIGS_JSON" "$(dirname "$0")/bd" "$@" ;;
  *) exit 0 ;;
esac
GC
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/bin/bd" <<'BD'
[ -n "${VIA_GC_BD:-}" ] || { echo "stub bd: called directly, not through gc bd" >&2; exit 127; }
sub="$1"; db=""; prev=""
for a in "$@"; do [ "$prev" = "--db" ] && db="$a"; prev="$a"; done
name=$(basename "$(dirname "$db")")
case "$sub" in
  blocked) [ "$name" = "${BD_FAIL_BLOCKED:-}" ] && exit 3
           f="$STORES/$name.blocked.json"; if [ -f "$f" ]; then cat "$f"; else printf '[]'; fi ;;
  # The check judges every candidate on the `bd blocked` row, a hold included,
  # so the one listing of its own it makes is the read of the store's gates.
  list) case " $* " in
          # `list --type gate` is the read of the store's gates; each one is
          # logged, and BD_FAIL_GATES names a store whose listing fails. It
          # answers in bd's scope: with no --status and no --all, bd leaves out
          # status closed and pinned and every bead whose pinned flag is set;
          # a --status set keeps the rows in it, and a flagged row only when the
          # set names pinned or hooked.
          *" --type gate "*)
            printf '%s\n' "$name" >> "$STORES/gates.calls"
            [ "$name" = "${BD_FAIL_GATES:-}" ] && exit 3
            f="$STORES/$name.gates.json"; [ -f "$f" ] || { printf '[]'; exit 0; }
            st=""; all=""; p=""
            for a in "$@"; do [ "$p" = "--status" ] && st="$a"; [ "$a" = "--all" ] && all=1; p="$a"; done
            jq -c --arg st "$st" --arg all "$all" '
              if $all != "" then .
              elif $st == "" then [ .[] | select((.status // "open") != "closed" and (.status // "open") != "pinned" and (.pinned // false) != true) ]
              else ($st | split(",")) as $set
                | [ .[] | select(((.status // "open") as $s | $set | index($s)) != null)
                        | select(($set | index("pinned")) != null or ($set | index("hooked")) != null or (.pinned // false) != true) ]
              end' "$f" ;;
          *) echo "stub bd: unexpected list: $*" >&2; exit 2 ;;
        esac ;;
  *) printf '[]'; exit 0 ;;
esac
BD
# gctk answers Accept's dry run as `gctk bead accept <bead> --dry-run` printed
# it for a bead of each shape: $STORES/<store>.offer.<bead>.json when the
# fixture gives one, and otherwise its answer for a bead that carries no
# recommendation. Each call is logged, GCTK_FAIL names a store whose read fails,
# and a call that is not a dry run fails, since the check writes nothing.
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/bin/gctk" <<'GCTK'
db=""; prev=""; dry=""
for a in "$@"; do [ "$prev" = "--db" ] && db="$a"; [ "$a" = "--dry-run" ] && dry=1; prev="$a"; done
[ "$1 $2" = "bead accept" ] && [ -n "$dry" ] || { echo "stub gctk: unexpected call: $*" >&2; exit 99; }
name=$(basename "$(dirname "$db")"); bead="$3"
printf '%s %s\n' "$name" "$bead" >> "$STORES/gctk.calls"
[ "$name" = "${GCTK_FAIL:-}" ] && { echo "gctk bead accept: could not read $bead: the store did not answer" >&2; exit 4; }
f="$STORES/$name.offer.$bead.json"
if [ -f "$f" ]; then cat "$f"
else printf '{"bead":"%s","recommendation":null,"holding":[],"carries_on":false,"takes":false,"refused":"%s carries no recommendation, so it is a question to discuss"}\n' "$bead" "$bead"; fi
GCTK
chmod +x "$TMP/bin/gc" "$TMP/bin/bd" "$TMP/bin/gctk"
# The liveness step asks run-lib.sh's map, which run-lib.stub.sh answers from
# the runs the fixture stores' roots and convoys make, by run-lib.sh's own
# run_rows. The ids are distinct across the stores, so one set of runs answers
# for every rig. RUN_LIB_STUB_FAIL fails the read, as an unreadable store does.
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; printf '. %q || exit 1\n' "$HERE/../../assets/scripts/run-lib.sh"; cat; } > "$TMP/bin/fixture-runs" <<'RUNS'
cat "$STORES"/*.alive.json "$STORES"/*.show.*.json 2>/dev/null | jq -cs "$RUN_JQ"'add // [] | run_rows'
RUNS
chmod +x "$TMP/bin/fixture-runs"
export PATH="$TMP/bin:$PATH" STORES="$TMP/stores" GCTK_BIN="$TMP/bin/gctk"
export GC_RUN_LIB="$HERE/../../assets/scripts/run-lib.stub.sh" RUN_LIB_STUB_CMD="$TMP/bin/fixture-runs" RUN_LIB_STUB_FAIL=""

run_check() {
    RIGS_JSON="${RIGS_JSON:-$TMP/rigs.json}" GC_PACK_DIR="$TMP/pack" bash "$CHECK" 2>&1
}
# no_temp_files <cmd>... runs <cmd> where no regular file can take a byte: the
# file size limit is 0, and SIGXFSZ is ignored so a write fails instead of
# ending the writer. BASH_COMPAT=50 has bash stage every here-string in a temp
# file, as it does unasked only for one longer than the pipe buffer, so a read
# a here-string feeds gets nothing, whatever the fixture's size.
no_temp_files() { ( trap '' XFSZ; ulimit -f 0; export BASH_COMPAT=50; "$@" ); }
blocked_store() { local n="$1"; shift; local IFS=,; printf '[%s]' "$*" > "$TMP/stores/$n.blocked.json"; }
clear_stores() { rm -f "$TMP/stores/"*.json "$TMP/stores/gates.calls" "$TMP/stores/gctk.calls"; }
gates_store() { local n="$1"; shift; local IFS=,; printf '[%s]' "$*" > "$TMP/stores/$n.gates.json"; }
gate_reads() { if [ -f "$TMP/stores/gates.calls" ]; then wc -l < "$TMP/stores/gates.calls" | tr -d ' '; else echo 0; fi; }
# offer_store <store> <bead> <json> — what Accept's dry run answers for <bead>.
# gctk_calls — each dry run the check asked for, as "<store> <bead>" lines.
offer_store() { printf '%s\n' "$3" > "$TMP/stores/$1.offer.$2.json"; }
gctk_calls() { if [ -f "$TMP/stores/gctk.calls" ]; then cat "$TMP/stores/gctk.calls"; fi; }
# hgate <id> <key> [<status>] — a human gate filed under <key>, open unless
# <status> says otherwise. hgate_flagged <id> <key> — an open one whose pinned
# flag is set.
hgate() { printf '{"id":"%s","status":"%s","issue_type":"gate","await_type":"human","await_id":"%s"}' "$1" "${3:-open}" "$2"; }
hgate_flagged() { printf '{"id":"%s","status":"open","pinned":true,"issue_type":"gate","await_type":"human","await_id":"%s"}' "$1" "$2"; }

# A blocked plainly-work bead: type task, unassigned, no route/arm — a FINDING.
bwork()   { printf '{"id":"%s","status":"open","assignee":"","issue_type":"task","title":"do the thing","blocked_by":["x-0"],"metadata":{}}' "$1"; }
# The exemptions — each is a blocked bead that must NOT be flagged.
brouted() { printf '{"id":"%s","status":"open","assignee":"","issue_type":"task","blocked_by":["x-0"],"metadata":{"gc.routed_to":"alpha/pack.polecat"}}' "$1"; }
bexec()   { printf '{"id":"%s","status":"open","assignee":"","issue_type":"task","blocked_by":["x-0"],"metadata":{"gc.execution_routed_to":"alpha/pack.polecat"}}' "$1"; }
barmed()  { printf '{"id":"%s","status":"open","assignee":"","issue_type":"task","blocked_by":["x-0"],"metadata":{"gc.dispatch_when_ready":"alpha/pack.polecat"}}' "$1"; }
bassigned() { printf '{"id":"%s","status":"open","assignee":"someone/else","issue_type":"task","blocked_by":["x-0"],"metadata":{}}' "$1"; }
bmeta()   { printf '{"id":"%s","status":"open","assignee":"","issue_type":"task","blocked_by":["x-0"],"metadata":{"%s":"%s"}}' "$1" "$2" "$3"; }
btyped()  { printf '{"id":"%s","status":"open","assignee":"","issue_type":"%s","blocked_by":["x-0"],"metadata":{}}' "$1" "$2"; }
# Liveness fixtures, the rows the runs come from. A live workflow root names its
# input convoy, and the convoy tracks the work bead: present both and a live run
# works the bead, so it reads as in-flight.
alive_store() { local n="$1"; shift; local IFS=,; printf '[%s]' "$*" > "$TMP/stores/$n.alive.json"; }
broot()       { printf '{"id":"%s","status":"in_progress","assignee":"","issue_type":"task","metadata":{"gc.kind":"workflow","gc.input_convoy_id":"%s"}}' "$1" "$2"; }
convoy_tracks() { printf '[{"id":"%s","issue_type":"convoy","dependencies":[{"dependency_type":"tracks","id":"%s"}]}]' "$1" "$2" > "$TMP/stores/$3.show.$1.json"; }

# --- 1. the finding: blocked plainly-work bead with no route and no arm ------
blocked_store alpha "$(bwork a-1)"
OUT=$(run_check); RC=$?
eq "$RC" "1" "a blocked plainly-work bead with no dispatch path warns (exit 1)"
has "$OUT" "no dispatch path" "the headline names the defect"
has "$OUT" "alpha bead a-1" "the finding names the rig and bead"
has "$OUT" "gctk bead arm a-1" "the finding names the arm remedy for that bead"
clear_stores

# --- a converse sitting's hold: its ruling decides the dispatch --------------
# The hold's gate is a human gate under conversation.<id>, and the sign-off
# sends or keeps the bead once the operator rules, so the bead owes no arm.
blocked_store alpha "$(bwork a-1)"; gates_store alpha "$(hgate x-0 conversation.tk-c1)"
OUT=$(run_check); RC=$?
eq "$RC" "0" "a blocked bead a converse sitting's gate holds is not flagged"
eq "$(gate_reads)" "1" "…judged on one read of the store's live gates"
eq "$(gctk_calls)" "" "…with no read of its recommendation"
clear_stores
# A first reaction's question and the validating closer's are answered by a
# sitting or by Accept, and that answer decides the bead's next move, so the
# bead owes no arm, whatever its recommendation.
for key in first-reaction validate-close; do
    blocked_store alpha "$(bwork a-1)"; gates_store alpha "$(hgate x-0 "$key")"
    OUT=$(run_check); RC=$?
    eq "$RC" "0" "a blocked bead a $key question holds is not flagged"
    eq "$(gctk_calls)" "" "…with no read of its recommendation"
    clear_stores
done
# Any other human gate keeps the rule: clearing it is the ruling to proceed,
# and an arm is what sends the work then. The bead's recommendation is read
# once, through Accept's dry run in the bead's own store.
blocked_store alpha "$(bwork a-1)"; gates_store alpha "$(hgate x-0 polecat-blocked)"
OUT=$(run_check); RC=$?
eq "$RC" "1" "a blocked bead another human gate holds is flagged"
has "$OUT" "gctk bead arm a-1" "…with the arm remedy"
eq "$(gctk_calls)" "alpha a-1" "…once its recommendation is read in its own store"
clear_stores
# Such a question is answered by Accept when the bead's recommendation names it
# and a yes to it carries the bead on: Accept makes the bead's next step on a
# yes and refuses that yes beside an arm, so the bead owes none. Each answer
# below is one Accept's dry run printed for a bead of that shape, with the
# bead, its question and its formula put in this suite's.
blocked_store alpha "$(bwork a-1)"; gates_store alpha "$(hgate x-0 waits-for-x)"
offer_store alpha a-1 '{"bead":"a-1","recommendation":{"sentence":"Send the fix to a polecat on mol-polecat-work","question":"x-0","act":{"name":"start","formula":"mol-polecat-work"}},"question":"open","holding":[],"after_yes":"starts mol-polecat-work on a-1","carries_on":true,"takes":true}'
OUT=$(run_check); RC=$?
eq "$RC" "0" "a bead whose recommendation names the question that holds it, with a yes that carries it on, is not flagged"
clear_stores
# Accept takes it once nothing else holds the bead, so other work it waits on
# changes nothing.
blocked_store alpha '{"id":"a-1","status":"open","assignee":"","issue_type":"task","title":"do the thing","blocked_by":["x-0","w-1"],"metadata":{}}'
gates_store alpha "$(hgate x-0 waits-for-x)"
offer_store alpha a-1 '{"bead":"a-1","recommendation":{"sentence":"Send the fix to a polecat on mol-polecat-work","question":"x-0","act":{"name":"start","formula":"mol-polecat-work"}},"question":"open","holding":["w-1"],"after_yes":"starts mol-polecat-work on a-1","carries_on":true,"takes":false,"refused":"a-1 still waits on w-1, and mol-polecat-work starts only once nothing but its question holds it"}'
OUT=$(run_check); RC=$?
eq "$RC" "0" "…nor while work it also waits on holds it"
clear_stores
# A close is a yes that carries the bead on as well, by closing it, whether or
# not Accept takes it now, as when the bead changed since the close was
# recorded and the close is a conversation, which an arm would race.
for offer in \
    '{"bead":"a-1","recommendation":{"sentence":"close it as a duplicate of a-2","question":"x-0","act":{"name":"close","kind":"duplicate","successor":"a-2","digest":"5b186f9009556825ab0f972f18cdade48f213ba23c66163a188f7cc348ab1183"}},"question":"open","holding":[],"after_yes":"a-1 closes as a duplicate of a-2","carries_on":true,"takes":true}' \
    '{"bead":"a-1","recommendation":{"sentence":"close it as a duplicate of a-2","question":"x-0","act":{"name":"close","kind":"duplicate","successor":"a-2","digest":"5b186f9009556825ab0f972f18cdade48f213ba23c66163a188f7cc348ab1183"}},"question":"open","holding":[],"after_yes":"a-1 closes as a duplicate of a-2","carries_on":true,"takes":false,"refused":"a-1 has changed since the close was recorded, in its title, description, notes or comments, so the close is a conversation on the bead as it is now"}'; do
    blocked_store alpha "$(bwork a-1)"; gates_store alpha "$(hgate x-0 waits-for-x)"
    offer_store alpha a-1 "$offer"
    OUT=$(run_check); RC=$?
    eq "$RC" "0" "a bead whose recommendation closes it is not flagged ($(printf '%s' "$offer" | jq -r 'if .takes then "taken" else "refused now" end'))"
    clear_stores
done
# A yes to an answer leaves the bead's next step to its own wait, so the work
# still needs the arm that carries it on, which Accept takes beside it.
blocked_store alpha "$(bwork a-1)"; gates_store alpha "$(hgate x-0 waits-for-x)"
offer_store alpha a-1 '{"bead":"a-1","recommendation":{"sentence":"Yes: the deploy carries the fix","question":"x-0","act":{"name":"answer"}},"question":"open","holding":[],"after_yes":"nothing starts","carries_on":false,"takes":true}'
OUT=$(run_check); RC=$?
eq "$RC" "1" "a bead whose recommendation is an answer is flagged"
has "$OUT" "gctk bead arm a-1" "…with the arm remedy"
clear_stores
# A recommendation whose question was answered, or no longer holds the bead,
# decides nothing.
blocked_store alpha "$(bwork a-1)"; gates_store alpha "$(hgate x-0 polecat-blocked)"
offer_store alpha a-1 '{"bead":"a-1","recommendation":{"sentence":"Send it","question":"x-9","act":{"name":"start","formula":"mol-polecat-work"}},"question":"answered","holding":[],"after_yes":"starts mol-polecat-work on a-1","carries_on":true,"takes":false,"refused":"its question x-9 was answered: \"ruled: no, close it\", and that answer stands"}'
OUT=$(run_check); RC=$?
eq "$RC" "1" "a bead whose recommendation's question was answered is flagged"
clear_stores
blocked_store alpha "$(bwork a-1)"; gates_store alpha "$(hgate x-0 polecat-blocked)"
offer_store alpha a-1 '{"bead":"a-1","recommendation":{"sentence":"Send it","question":"x-9","act":{"name":"start","formula":"mol-polecat-work"}},"question":"gone","holding":[],"after_yes":"starts mol-polecat-work on a-1","carries_on":true,"takes":false,"refused":"its question x-9 no longer holds a-1"}'
OUT=$(run_check); RC=$?
eq "$RC" "1" "a bead whose recommendation's question no longer holds it is flagged"
clear_stores
# A recommendation that cannot be read cannot rule Accept out, so the candidate
# is warned as unverifiable and never flagged.
blocked_store alpha "$(bwork a-1)"; gates_store alpha "$(hgate x-0 waits-for-x)"
OUT=$(GCTK_FAIL=alpha run_check); RC=$?
eq "$RC" "1" "an unreadable recommendation warns (exit 1)"
has "$OUT" "whether a yes to its recommendation carries it on could not be read" "…naming what could not be read"
hasnt "$OUT" "gctk bead arm a-1" "…and flags nothing"
clear_stores
# A dry run that names no carries_on cannot say whether the yes carries the bead
# on, so it is read as unreadable. This one is what a gctk that names no acts
# printed for a start's recommendation, with the bead, its question and its
# formula put in this suite's.
blocked_store alpha "$(bwork a-1)"; gates_store alpha "$(hgate x-0 waits-for-x)"
offer_store alpha a-1 '{"bead":"a-1","recommendation":{"sentence":"Send the fix to a polecat on mol-polecat-work","formula":"mol-polecat-work","gate":"x-0"},"question":"open","holding":[],"takes":true}'
OUT=$(run_check); RC=$?
eq "$RC" "1" "a dry run that names no carries_on warns (exit 1)"
has "$OUT" "gctk bead accept a-1 --dry-run names no carries_on" "…naming what could not be read"
hasnt "$OUT" "gctk bead arm a-1" "…and flags nothing"
clear_stores
# Only a question asks for the read: a bead that waits on work alone is judged
# without one.
blocked_store alpha "$(bwork a-1)"; gates_store alpha "$(hgate x-1 waits-for-x)"
OUT=$(run_check); RC=$?
eq "$RC" "1" "a bead that waits on work alone is flagged"
eq "$(gctk_calls)" "" "…with no read of its recommendation"
clear_stores
# Which gates hold is the rule every reader of a gate shares (bd-lib.sh's
# open_human_gate): every status but closed, pinned included. bd's default
# scope leaves out a gate in status pinned and a gate whose pinned flag is set,
# so the check's listing names every live status, and each such gate still
# holds the bead.
blocked_store alpha "$(bwork a-1)"; gates_store alpha "$(hgate x-0 conversation.tk-c1 pinned)"
OUT=$(run_check); RC=$?
eq "$RC" "0" "a sitting's gate in status pinned holds the bead"
clear_stores
blocked_store alpha "$(bwork a-1)"; gates_store alpha "$(hgate_flagged x-0 conversation.tk-c1)"
OUT=$(run_check); RC=$?
eq "$RC" "0" "a sitting's open gate whose pinned flag is set holds the bead"
clear_stores
# A gate listing that does not read cannot rule a question out, so the
# candidate is warned as unverifiable and never flagged.
blocked_store alpha "$(bwork a-1)"; gates_store alpha "$(hgate x-0 conversation.tk-c1)"
OUT=$(BD_FAIL_GATES=alpha run_check); RC=$?
eq "$RC" "1" "an unreadable gate listing warns (exit 1)"
has "$OUT" "which questions hold it could not be read" "…naming what could not be read"
hasnt "$OUT" "gctk bead arm a-1" "…and flags nothing"
clear_stores
# A store with no candidate reads no gates.
blocked_store alpha "$(barmed a-1)"
OUT=$(run_check); RC=$?
eq "$RC" "0" "an armed blocked bead is not flagged"
eq "$(gate_reads)" "0" "…and no gate listing is read for a store with no candidate"
clear_stores

# gc.execution_routed_to is execution provenance, not a dispatch path. When NO
# live molecule drives the bead (the alive listing is empty, so liveness is
# confirmed), a bead carrying only it still strands when its blocker clears — a
# FINDING. (The live-molecule case, where it must NOT be flagged, is below.)
blocked_store alpha "$(bexec a-1)"
OUT=$(run_check); RC=$?
eq "$RC" "1" "a blocked exec-routed bead no live molecule drives is flagged (stranded)"
has "$OUT" "alpha bead a-1" "the stranded exec-routed bead is named as a finding"
clear_stores

# --- F4: an in-flight bead under a LIVE molecule must NOT be flagged ---------
# A LIVE graph.v2 pour leaves the work bead open, unassigned, gc.routed_to
# retired, gc.execution_routed_to set — the same shape as a stranded bead. It is
# distinguished by a not-closed root naming a convoy that tracks it. Flagging it
# would have the operator arm a bead a live workflow already drives: a double
# dispatch. It is exempt.
blocked_store alpha "$(bexec a-1)"
alive_store  alpha "$(broot root-1 convoy-1)"
convoy_tracks convoy-1 a-1 alpha
OUT=$(run_check); RC=$?
eq "$RC" "0" "an exec-routed bead a live molecule drives is NOT flagged (F4)"
has "$OUT" "OK:" "the store with only an in-flight bead reads clean"
hasnt "$OUT" "alpha bead a-1" "the in-flight bead is not named as a finding"
clear_stores

# When the runs cannot be read, whether a live run works an exec-routed
# candidate is unconfirmed, so it is reported as unverifiable and NOT flagged:
# an unreadable run never becomes an arm-it-now that double-dispatches.
blocked_store alpha "$(bexec a-1)"
alive_store  alpha "$(broot root-1 convoy-1)"
convoy_tracks convoy-1 a-1 alpha
OUT=$(RUN_LIB_STUB_FAIL=map run_check); RC=$?
eq "$RC" "1" "an unconfirmable exec-routed bead makes the pass report (exit 1)"
has "$OUT" "whether a live run works it could not be confirmed" "it says the run could not be confirmed"
has "$OUT" "NOT flagged" "and that it withheld the flag rather than risk a double dispatch"
hasnt "$OUT" "no dispatch path" "it is a warning, not a stranded-work finding"
clear_stores
# A run that has finished works nothing: its exec-routed bead is stranded.
blocked_store alpha "$(bexec a-1)"
alive_store  alpha "$(broot root-1 convoy-1 | jq -c '.status = "closed"')"
convoy_tracks convoy-1 a-1 alpha
OUT=$(run_check); RC=$?
eq "$RC" "1" "an exec-routed bead whose run has finished is flagged (stranded)"
has "$OUT" "alpha bead a-1" "…as a finding"
clear_stores

# A bead with no exec stamp is hand-filed work, not a molecule bead: liveness is
# irrelevant and it is flagged whether or not the alive listing is readable.
blocked_store alpha "$(bwork a-1)"
alive_store  alpha "$(broot root-1 convoy-1)"
OUT=$(run_check); RC=$?
eq "$RC" "1" "a non-exec blocked work bead is flagged regardless of molecule liveness"
has "$OUT" "no dispatch path" "and it is a stranded-work finding, not a liveness warning"
clear_stores

# The allowlist admits every named work type, not just task (which bwork uses):
# a blocked bug/feature/chore/spike/story with no dispatch path is a finding too.
for t in bug feature chore spike story; do
    blocked_store alpha "$(btyped a-1 "$t")"
    eq "$(run_check >/dev/null; echo $?)" "1" "a blocked $t with no dispatch path is flagged (work allowlist)"
    clear_stores
done

# A story-typed bead is work like the others, so the finding reads as stranded
# work and names the type.
blocked_store alpha "$(btyped a-1 story)"
OUT=$(run_check); RC=$?
eq "$RC" "1" "a blocked, unarmed story-typed bead warns"
has "$OUT" "alpha bead a-1 [story]: blocked with no gc.routed_to and no gc.dispatch_when_ready" "…and is reported as stranded work"
has "$OUT" "gctk bead arm a-1" "…with the arm remedy"
clear_stores

# A route or an arm holding only whitespace is no dispatch path
# (assets/scripts/dispatch-path.sh): a pool matches its route byte for byte, and
# gc sling refuses the value as a target. The bead strands like one with neither
# key, so each is a finding.
blocked_store alpha "$(bmeta a-1 gc.routed_to ' ')" "$(bmeta a-2 gc.dispatch_when_ready ' ')"
OUT=$(run_check); RC=$?
eq "$RC" "1" "a blocked bead whose route or arm holds only whitespace warns (exit 1)"
has "$OUT" "alpha bead a-1" "…the whitespace route is named as a finding"
has "$OUT" "alpha bead a-2" "…and so is the whitespace arm"
clear_stores

# --- 2. exemptions: each must NOT be flagged --------------------------------
blocked_store alpha "$(brouted a-1)"
OUT=$(run_check); RC=$?
eq "$RC" "0" "a blocked bead already routed (gc.routed_to) is not flagged"
has "$OUT" "OK:" "clean run prints the OK line"
clear_stores

# A merge anchor (merge_result set) is driven by the refinery and the landing
# order, and offered by no pool queue (lifecycle.toml: anchor state = status x
# merge_result), so
# blocked-and-unrouted is not the anti-pattern for it — not flagged.
blocked_store alpha "$(bmeta a-1 merge_result pre_open_gate)"
eq "$(run_check >/dev/null; echo $?)" "0" "a blocked merge anchor (merge_result) is not flagged"
clear_stores

blocked_store alpha "$(barmed a-1)"
eq "$(run_check >/dev/null; echo $?)" "0" "a blocked bead already armed (gc.dispatch_when_ready) is not flagged"
clear_stores

# A held bead carries one of Gas City's hold labels: intake holds new work for
# the operator's placement sitting with hold:mayor, and its dispatch comes once
# the sitting places it and the hold is lifted, so blocked-and-unrouted is not
# the anti-pattern for it, and the arm remedy would start work the operator has
# not placed. `bd blocked` prints a bead's labels, so the row it gives is the
# one judged, and the check reads no other listing (the stub fails one).
# bheld <id> <label> — a blocked bead carrying that label.
bheld() { printf '{"id":"%s","status":"open","assignee":"","issue_type":"task","blocked_by":["x-0"],"labels":["learning","%s"],"metadata":{}}' "$1" "$2"; }
blocked_store alpha "$(bheld a-1 hold:mayor)"
OUT=$(run_check); RC=$?
eq "$RC" "0" "a blocked bead held for placement (hold:mayor) is not flagged"
hasnt "$OUT" "gctk bead arm a-1" "…and draws no arm remedy"
hasnt "$OUT" "unexpected list" "…judged on the blocked listing's own row"
clear_stores
blocked_store alpha "$(bheld a-1 ' Hold:External')"
eq "$(run_check >/dev/null; echo $?)" "0" "a bead under Gas City's other hold, its label in another case, is not flagged"
clear_stores
# The placement marker is retired: a bead that carries it and no hold label
# holds nothing, so it is work like any other and owes a dispatch path.
blocked_store alpha "$(bmeta a-1 placement pending)"
OUT=$(run_check); RC=$?
eq "$RC" "1" "a blocked bead carrying only the retired placement marker is flagged"
has "$OUT" "gctk bead arm a-1" "…and draws the arm remedy"
clear_stores
blocked_store alpha "$(bheld a-1 hold:po)"
eq "$(run_check >/dev/null; echo $?)" "1" "a label that only resembles a hold exempts nothing"
clear_stores

# --- a raw control byte in one row does not void its listing -----------------
# Each listing is scrubbed before jq first reads it, its type check included, so
# one bead whose title carries a raw control byte leaves the rest judged: the
# store is checked, and a held candidate stays exempt. The runs are run-lib.sh's
# reads, which run-lib.test.sh scrubs.
CTL_ROW=$(printf '{"id":"a-9","status":"open","assignee":"someone/else","issue_type":"task","title":"bell\001here","metadata":{}}')
blocked_store alpha "$(bwork a-1)" "$CTL_ROW"
OUT=$(run_check); RC=$?
eq "$RC" "1" "a blocked listing with a raw control byte in a title is still judged (exit 1)"
has "$OUT" "gctk bead arm a-1" "…its stranded bead is flagged"
hasnt "$OUT" "NOT checked" "…rather than the store reported unchecked"
clear_stores
blocked_store alpha "$(bheld a-1 hold:mayor)" "$CTL_ROW"
OUT=$(run_check); RC=$?
eq "$RC" "0" "a held bead beside a raw control byte in another row's title is still judged held"
hasnt "$OUT" "NOT checked" "…rather than the store reported unchecked"
clear_stores

blocked_store alpha "$(bassigned a-1)"
eq "$(run_check >/dev/null; echo $?)" "0" "an assigned blocked bead is not flagged (not unrouted-and-remember)"
clear_stores

for pair in "gc.step_ref=mol-x.step" "gc.kind=workflow"; do
    k="${pair%%=*}"; v="${pair#*=}"
    blocked_store alpha "$(bmeta a-1 "$k" "$v")"
    eq "$(run_check >/dev/null; echo $?)" "0" "a blocked bead carrying $k is not plainly work — not flagged"
    clear_stores
done
# A task still carrying a demand's gc.demand_for is plainly work: the key names
# no exemption any more, and a work bead a human gate blocks needs its arm. A
# human gate itself is a gate, which the type loop below leaves out.
blocked_store alpha "$(bmeta a-1 gc.demand_for a-9)"
eq "$(run_check >/dev/null; echo $?)" "1" "a blocked task carrying a leftover gc.demand_for is plainly work — flagged"
clear_stores

# A feedback pattern waits on its follow-up, and the distiller decides it once
# that closes, so the distiller is its dispatch path and an arm would sling it
# to a pool with no formula for it.
blocked_store alpha "$(bmeta a-1 task_kind feedback-pattern)"
OUT=$(run_check); RC=$?
eq "$RC" "0" "a feedback pattern waiting on its follow-up is not flagged"
hasnt "$OUT" "gctk bead arm a-1" "…and draws no arm remedy"
clear_stores

# An ask on a PR waits on other work through its own blocks edge and holds the
# bead that owns the PR, which the open ask keeps in the same listing. The PR's
# review run takes the ask once that work closes, so it owes no arm, and an arm
# would start a second worker on the PR's branch. A task of the same shape that
# no PR bead on its branch waits on is work like any other.
# bask <id> <branch> [<task_kind>] — a task naming <branch>, unassigned and
# unrouted, blocked by the work it waits on. bpr <id> <branch> <blocker>... —
# the bead that owns a PR on <branch>, held by each <blocker>.
bask() { printf '{"id":"%s","status":"open","assignee":"","issue_type":"task","title":"Review ask: bring the branch current","blocked_by":["x-0"],"metadata":{"branch":"%s"%s}}' \
    "$1" "$2" "${3:+,\"task_kind\":\"$3\"}"; }
bpr() { local id="$1" br="$2" by; shift 2; by=$(printf '"%s",' "$@")
    printf '{"id":"%s","status":"blocked","assignee":"","issue_type":"task","blocked_by":[%s],"metadata":{"merge_result":"pull_request_pending","branch":"%s"}}' \
    "$id" "${by%,}" "$br"; }
blocked_store alpha "$(bask a-1 polecat/a-2)" "$(bpr a-2 polecat/a-2 a-1)"
OUT=$(run_check); RC=$?
eq "$RC" "0" "an ask that waits on other work and holds its PR's bead is not flagged"
hasnt "$OUT" "gctk bead arm a-1" "…and draws no arm remedy"
eq "$(gate_reads)" "0" "…judged on the blocked listing alone"
clear_stores
blocked_store alpha "$(bask a-1 polecat/a-2)" "$(bask a-3 polecat/a-2)" "$(bpr a-2 polecat/a-2 a-1 a-3)" "$(bwork a-4)"
OUT=$(run_check); RC=$?
eq "$RC" "1" "a store holding two asks on one PR beside stranded work warns"
has "$OUT" "1 finding" "…with the stranded work its one finding"
has "$OUT" "gctk bead arm a-4" "…naming the stranded work"
hasnt "$OUT" "bead a-1 " "…and neither ask"
hasnt "$OUT" "bead a-3 " "…of the two"
clear_stores
blocked_store alpha "$(bask a-1 polecat/a-2)"
eq "$(run_check >/dev/null; echo $?)" "1" "a task shaped like an ask whose PR bead is not in the listing is flagged"
clear_stores
blocked_store alpha "$(bask a-1 polecat/a-2)" "$(bpr a-2 polecat/a-9 a-1)"
eq "$(run_check >/dev/null; echo $?)" "1" "a task naming another branch than the PR bead it holds is flagged"
clear_stores
blocked_store alpha "$(bask a-1 polecat/a-2)" "$(bpr a-2 polecat/a-2 x-5)"
eq "$(run_check >/dev/null; echo $?)" "1" "a task naming a PR bead's branch that the bead does not wait on is flagged"
clear_stores
# A rework child names the bead that owns the PR in anchor_bead, and a park
# stamps a merge_result on it and leaves it with the refinery (refinery_park).
# The PR's review run takes only the asks the owner waits on, so a task of an
# ask's shape that only the child waits on is work like any other.
# bkid <id> <branch> <anchor> <blocker>... — a parked rework child on <branch>
# whose anchor is <anchor>, held by each <blocker>.
bkid() { local id="$1" br="$2" an="$3" by; shift 3; by=$(printf '"%s",' "$@")
    printf '{"id":"%s","status":"open","assignee":"alpha/pack.refinery","issue_type":"task","blocked_by":[%s],"metadata":{"task_kind":"rework","anchor_bead":"%s","branch":"%s","merge_result":"blocked","blocked_reason":"parked behind a gate"}}' \
    "$id" "${by%,}" "$an" "$br"; }
blocked_store alpha "$(bask a-1 polecat/a-2)" "$(bpr a-2 polecat/a-2 x-5)" "$(bkid a-3 polecat/a-2 a-2 a-1 x-6)"
OUT=$(run_check); RC=$?
eq "$RC" "1" "a task shaped like an ask that only a parked rework child waits on is flagged"
has "$OUT" "gctk bead arm a-1" "…with the arm remedy"
clear_stores
blocked_store alpha "$(bask a-1 polecat/a-2)" "$(bpr a-2 polecat/a-2 a-1)" "$(bkid a-3 polecat/a-2 a-2 a-1 x-6)"
eq "$(run_check >/dev/null; echo $?)" "0" "an ask its PR's owner waits on is not flagged when a parked rework child waits on it too"
clear_stores
# An anchor_bead that names the bead itself names no other owner.
blocked_store alpha "$(bask a-1 polecat/a-2)" \
    '{"id":"a-2","status":"blocked","assignee":"","issue_type":"task","blocked_by":["a-1"],"metadata":{"merge_result":"pull_request_pending","branch":"polecat/a-2","anchor_bead":"a-2"}}'
eq "$(run_check >/dev/null; echo $?)" "0" "an ask is not flagged when the PR bead it holds names itself as its anchor_bead"
clear_stores
blocked_store alpha "$(bask a-1 polecat/a-2 rework)" "$(bpr a-2 polecat/a-2 a-1)"
OUT=$(run_check); RC=$?
eq "$RC" "1" "a task with a role that names the branch and holds the PR's bead is work of its own — flagged"
has "$OUT" "gctk bead arm a-1" "…with the arm remedy"
clear_stores

# A negative list would flag any type it forgot; the allowlist exempts every
# non-work type by naming what IS work. Types Gas City's Ready() leaves out
# (step, convoy, session), records no ready list leaves out (spec, event,
# convergence), and epic and milestone must all pass — each of these is flagged
# by the pre-allowlist negative list, so this loop fails against the old check
# and proves the fix.
for t in decision epic merge-request gate molecule step convoy session spec event convergence milestone; do
    blocked_store alpha "$(btyped a-1 "$t")"
    eq "$(run_check >/dev/null; echo $?)" "0" "a blocked $t is not pool work — not flagged"
    clear_stores
done

# --- 3. a mix: the finding is named, the armed sibling is not ----------------
blocked_store alpha "$(bwork a-1)" "$(barmed a-2)"
OUT=$(run_check); RC=$?
eq "$RC" "1" "a store mixing an unarmed and an armed blocked bead warns"
has "$OUT" "a-1" "the unarmed bead is named"
hasnt "$OUT" "bead a-2" "the armed bead is not named as a finding"
has "$OUT" "1 finding" "exactly one finding is counted"
clear_stores

# --- 4. per-rig labelling across stores --------------------------------------
blocked_store alpha "$(bwork a-1)"
blocked_store beta  "$(bwork b-1)"
OUT=$(run_check); RC=$?
eq "$RC" "1" "findings across two rigs warn"
has "$OUT" "alpha bead a-1" "alpha's finding is labelled with its rig"
has "$OUT" "beta bead b-1" "beta's finding is labelled with its rig"
has "$OUT" "2 finding" "both rigs' findings are counted"
clear_stores

# --- F6: a suspended rig is skipped, not queried -----------------------------
# Querying a suspended rig's store with `gc bd blocked --db` auto-starts an
# orphan Dolt server, so the check skips it with a note (like the sibling store
# checks) rather than reading its blocked beads.
cat > "$TMP/rigs-suspended.json" <<EOF
{"rigs":[
  {"name":"alpha","path":"$TMP/alpha","suspended":true},
  {"name":"beta","path":"$TMP/beta"}]}
EOF
blocked_store alpha "$(bwork a-1)"
blocked_store beta  "$(bwork b-1)"
OUT=$(RIGS_JSON="$TMP/rigs-suspended.json" run_check); RC=$?
eq "$RC" "1" "a live rig's finding still warns while a suspended sibling is skipped"
has "$OUT" "alpha: skipped (suspended" "the suspended rig is skipped with a note"
hasnt "$OUT" "alpha bead a-1" "the suspended rig's blocked bead is neither read nor flagged"
has "$OUT" "beta bead b-1" "the live rig is still scanned in the same pass"
clear_stores; rm -f "$TMP/rigs-suspended.json"

# --- 5. quiet paths ----------------------------------------------------------
# No blocked-bead fixture at all: every store answers the empty array.
OUT=$(run_check); RC=$?
eq "$RC" "0" "a city with no blocked beads passes"
has "$OUT" "OK:" "the empty city prints OK"

blocked_store alpha "$(brouted a-1)" "$(barmed a-2)"
blocked_store beta  "$(bassigned b-1)"
eq "$(run_check >/dev/null; echo $?)" "0" "a city whose every blocked work bead has a dispatch path passes"
clear_stores

# --- 6. fail-closed: an unreadable store must NOT read as clean --------------
blocked_store beta "$(bwork b-1)"
OUT=$(BD_FAIL_BLOCKED=alpha run_check); RC=$?
eq "$RC" "1" "an unreadable blocked listing warns (never passes)"
has "$OUT" "NOT checked" "the unreadable store is named as unchecked, not clean"
has "$OUT" "beta bead b-1" "the readable store is still scanned in the same pass"
clear_stores

# --- 7. fail-closed: an unreadable rig list cannot determine anything --------
OUT=$(RIGS_RC=3 run_check); RC=$?
eq "$RC" "1" "an unreadable rig list warns"
has "$OUT" "cannot determine" "it says it could not determine the answer"

# --- 8. a temp file bash cannot write changes no answer ----------------------
# Each run below reads a fixture whose answer turns on a loop that a
# here-string would leave empty under no_temp_files: the stores and their
# candidates behind a finding, a sitting's gates and a candidate's blockers
# behind one exemption, the questions behind a recommendation's read behind
# another, and the beads live runs work behind a third.
clear_stores
blocked_store alpha "$(bwork a-1)"
OUT=$(no_temp_files run_check); RC=$?
eq "$RC" "1" "a blocked bead with no dispatch path is still reported when no temp file can be written"
has "$OUT" "alpha bead a-1" "…naming the rig and bead"
has "$OUT" "gctk bead arm a-1" "…with the arm remedy"
clear_stores
blocked_store alpha "$(bwork a-1)"; gates_store alpha "$(hgate x-0 conversation.tk-c1)"
OUT=$(no_temp_files run_check); RC=$?
eq "$RC" "0" "a bead a converse sitting's gate holds is still not flagged when no temp file can be written"
clear_stores
blocked_store alpha "$(bwork a-1)"; gates_store alpha "$(hgate x-0 waits-for-x)"
offer_store alpha a-1 '{"bead":"a-1","recommendation":{"sentence":"Send the fix to a polecat on mol-polecat-work","question":"x-0","act":{"name":"start","formula":"mol-polecat-work"}},"question":"open","holding":[],"after_yes":"starts mol-polecat-work on a-1","carries_on":true,"takes":true}'
OUT=$(no_temp_files run_check); RC=$?
eq "$RC" "0" "a bead whose recommendation names its question with a yes that carries it on is still not flagged when no temp file can be written"
clear_stores
blocked_store alpha "$(bexec a-1)"
alive_store  alpha "$(broot root-1 convoy-1)"
convoy_tracks convoy-1 a-1 alpha
OUT=$(no_temp_files run_check); RC=$?
eq "$RC" "0" "a bead a live molecule drives is still not flagged when no temp file can be written"
hasnt "$OUT" "alpha bead a-1" "…and is not named as a finding"
clear_stores

echo "----"
echo "PASS=$PASS FAIL=$FAIL"
[ "$FAIL" -eq 0 ]
