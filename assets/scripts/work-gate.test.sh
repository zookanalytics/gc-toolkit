#!/usr/bin/env bash
# Hermetic test for assets/scripts/work-gate.sh, load-context's gate.
#
# Two dispatch surfaces can reach one work bead. Before the workspace is touched
# the gate refuses a bead that is gone, parked, in flight under a live owner or in
# another live run, waiting on a blocker, or finished.
#
# What it holds:
#   1. DISCRIMINATION: a no-op on work that is this session's to build.
#   2. NOBODY DECIDES: a finished bead and a live duplicate end the run with
#      nothing asked.
#   3. A PERSON DECIDES: a parked bead files a gate first, and a bead the store
#      does not have files a finding.
#   4. THE STORE: a store that does not answer asks nothing and cancels nothing,
#      and gives the step back before the drain, which Gas City refuses while
#      the session holds a step it started.
#   5. FAIL CLOSED: a part that does not land stops what follows it.
#   6. ANOTHER RUN: of the live runs of this formula on the bead the oldest builds
#      it and the others refuse, with nothing written. A run of another formula is
#      no duplicate, a claimant with no run of its own refuses any of them, and the
#      gate asks for nothing Gas City's released core pack does not ship.
#   7. WAITING: a bead something holds, by the answer of `gctk bead holds`, waits
#      on that wait and is armed, and a retry after any failure still knows the
#      pool. Fresh work is held through a parked ancestor, work in flight only by
#      its own waits, and an own waits-for edge holds as unjudged, while a
#      pinned blocker of its own holds nothing. A read with no answer asks
#      nothing and cancels nothing.
#
# The siblings it calls are stubs that log, except decline.sh, work-lib.sh and
# hand-back.sh, which are the real ones, and run-lib.stub.sh answers which runs
# work a bead. What holds the bead is the answer of the gctk this checkout
# builds, over a stub store of the fixture's rows (holds-store.stub.sh). The
# step this session claimed is a row of its own, which gc hook current names, a
# landed cancel closes and a hand-back reopens, and the stub's drain-ack is
# refused while that row reads in_progress under this session, as Gas City
# refuses a session's own drain-ack while it holds a claim it started and has
# not finished. No live city, Dolt or network.
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-work-gate-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

PASS=0; FAIL=0
ok()  { PASS=$((PASS + 1)); echo "ok   - $1"; }
bad() { FAIL=$((FAIL + 1)); echo "FAIL - $1${2:+ ($2)}"; }
eq()  { if [ "$1" = "$2" ]; then ok "$3"; else bad "$3" "got '$1' want '$2'"; fi; }
has() { case "$1" in *"$2"*) ok "$3" ;; *) bad "$3" "'$2' not in '$1'" ;; esac; }
no()  { case "$1" in *"$2"*) bad "$3" "'$2' unexpectedly in '$1'" ;; *) ok "$3" ;; esac; }

command -v jq >/dev/null 2>&1 || { echo "jq is required for this test" >&2; exit 1; }
unset "${!GC_@}" "${!BEADS_@}" 2>/dev/null || true

PACK="$TMP/pack"
mkdir -p "$TMP/bin" "$PACK"
cp "$HERE/work-gate.sh" "$HERE/work-lib.sh" "$HERE/decline.sh" "$HERE/hand-back.sh" "$HERE/bd-lib.sh" "$HERE/run-lib.sh" "$HERE/run-lib.stub.sh" "$PACK/"

stub() { # <name> <TRACE word> <capture file var> <rc var>
  cat > "$PACK/$1" <<STUB
#!/usr/bin/env bash
printf '$2\n' >> "\$FAKE_LOG"
printf '%s\n' "\$*" >> "\${$3:-/dev/null}"
exit "\${$4:-0}"
STUB
  chmod +x "$PACK/$1"
}
# A cancel that lands closes every member of the run, the held step among them.
cat > "$PACK/run-cancel.sh" <<'STUB'
#!/usr/bin/env bash
printf 'CANCEL\n' >> "$FAKE_LOG"
printf '%s\n' "$*" >> "${FAKE_CANCEL:-/dev/null}"
[ "${FAKE_CANCEL_RC:-0}" = 0 ] || exit "$FAKE_CANCEL_RC"
if [ -n "${FAKE_STEP_FILE:-}" ]; then
  jq -c '.[0].status = "closed"' "$FAKE_STEP_FILE" > "$FAKE_STEP_FILE.new" && mv "$FAKE_STEP_FILE.new" "$FAKE_STEP_FILE"
fi
STUB
chmod +x "$PACK/run-cancel.sh"
stub human-gate.sh GATE FAKE_GATE FAKE_GATE_RC
stub patrol-finding.sh FINDING FAKE_FINDING FAKE_FINDING_RC
stub await-ruling.sh AWAIT FAKE_AWAIT FAKE_AWAIT_RC

{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/bin/gc" <<'GC'
# A read the gctk under test makes answers from the store the run wrote, through
# the seam holds-store.stub.sh keeps.
if [ -n "${HOLDS_STUB_READ:-}" ] && [ "${1:-}" = bd ]; then
  shift
  exec "${HOLDS_STUB:?}" answer "$@"
fi
# The step this session claimed, FAKE_HELD, is a row of its own in
# FAKE_STEP_FILE: gc hook current names it, a show reads it, and an update writes
# it. A guarded update lands only while the step shows the status and assignee
# its guards name, and otherwise exits 13 with nothing written, as bd's does.
# FAKE_STEP_DOWN fails its reads and FAKE_RELEASE_RC its writes.
mine() { [ -n "$1" ] && case "$1" in "${GC_SESSION_NAME:-}"|"${GC_SESSION_ID:-}"|"${GC_ALIAS:-}"|"${GC_AGENT:-}") true ;; *) false ;; esac; }
held_write() {
  local s="" a="" set_a=0 w want=() drop=()
  while [ $# -gt 0 ]; do
    case "$1" in
      --append-notes) printf 'NOTE\n' >> "$FAKE_LOG"; return 0 ;;
      --if-status=*) want+=("status=${1#*=}") ;;
      --if-assignee=*) want+=("assignee=${1#*=}") ;;
      --status=*) s="${1#*=}" ;;
      --assignee=*) a="${1#*=}"; set_a=1 ;;
      --unset-metadata) drop+=("$2"); shift ;;
    esac
    shift
  done
  for w in "${want[@]}"; do
    [ "$(jq -r --arg f "${w%%=*}" '.[0][$f] // ""' "$FAKE_STEP_FILE")" = "${w#*=}" ] || return 13
  done
  jq -c --arg s "$s" --arg a "$a" --argjson set_a "$set_a" --args \
    '.[0] |= ((if $s == "" then . else .status = $s end) | (if $set_a == 1 then .assignee = $a else . end)
              | .metadata |= del(.[$ARGS.positional[]]))' "${drop[@]}" \
    < "$FAKE_STEP_FILE" > "$FAKE_STEP_FILE.new" && mv "$FAKE_STEP_FILE.new" "$FAKE_STEP_FILE" || return 1
  printf 'RELEASE\n' >> "$FAKE_LOG"
}
if [ -n "${FAKE_HELD:-}" ] && [ "${1:-}" = bd ] && [ "${3:-}" = "$FAKE_HELD" ]; then
  case "$2" in
    show) [ -z "${FAKE_STEP_DOWN:-}" ] || exit 1; cat "$FAKE_STEP_FILE"; exit 0 ;;
    update) [ -z "${FAKE_RELEASE_RC:-}" ] || exit "$FAKE_RELEASE_RC"; shift 3; held_write "$@"; exit $? ;;
  esac
fi
case "$1 $2" in
  # Gas City's released core pack has no helper this gate could ask for.
  "core scripts-dir") printf 'CORE\n' >> "$FAKE_LOG"; exit 1 ;;
  "convoy status")
    [ -z "${FAKE_CONVOY_DOWN:-}" ] || { echo "convoy: store down" >&2; exit 1; }
    ONE='{"children":[{"id":"tk-work"}]}'
    printf '%s\n' "${FAKE_CONVOY:-$ONE}"; exit 0 ;;
  # The step this session claimed, which a decline reads before it writes and a
  # drain reads before it gives the step back.
  "hook current") printf '%s\n' "${FAKE_HELD:-${FAKE_HOOK_CURRENT:-tk-step}}"; exit 0 ;;
  # Gas City refuses a session's own drain-ack while the session holds a claim
  # it started and has not finished.
  "runtime drain-ack")
    if [ -n "${FAKE_HELD:-}" ] && [ "$(jq -r '.[0].status' "$FAKE_STEP_FILE")" = in_progress ] \
        && mine "$(jq -r '.[0].assignee // ""' "$FAKE_STEP_FILE")"; then
      printf 'REFUSED\n' >> "$FAKE_LOG"
      echo "gc runtime drain-ack: this session holds $FAKE_HELD, which it started and has not finished: continue it (an operator acks from outside this session with --operator); nothing acknowledged" >&2
      exit 1
    fi
    printf 'DRAIN\n' >> "$FAKE_LOG"; exit 0 ;;
  # With --state all, gc lists every session the city ever closed, so a dead
  # owner would read as live: the owner check reads the default listing.
  "session list")
    case " $* " in *" --state"*) echo "gc stub: the owner check asked for closed sessions too" >&2; exit 2 ;; esac
    printf '%s' "${FAKE_SESSIONS:-}"; exit 0 ;;
  "bd show")
    if [ -n "${FAKE_SHOW_OUT+x}" ]; then printf '%s' "$FAKE_SHOW_OUT"; exit "${FAKE_SHOW_RC:-1}"; fi
    cat "$FAKE_ROW_FILE"; exit 0 ;;
  "bd update") shift 2; printf 'UPDATE\n' >> "$FAKE_LOG"; printf '%s\n' "$*" >> "${FAKE_UPDATE:-/dev/null}"; exit "${FAKE_UPDATE_RC:-0}" ;;
  "bd list")
    shift 2; printf '%s\n' "$*" >> "${FAKE_LIST:-/dev/null}"
    [ -z "${FAKE_LIST_DOWN:-}" ] || exit 1
    printf '%s' "${FAKE_ROOTS:-[]}"; exit 0 ;;
esac
echo "gc stub: unsupported '$*'" >&2
exit 2
GC
chmod +x "$TMP/bin/gc"
export PATH="$TMP/bin:$PATH"
# What holds the bead is the answer of gctk bead holds, built from this checkout
# and run over the stub store.
HOLDS_STUB="$HERE/holds-store.stub.sh"
GCTK_BIN="$("$HOLDS_STUB" build "$TMP/gctk")" || { echo "FAIL - gctk did not build, so no hold can be read"; exit 1; }
export GCTK_BIN HOLDS_STUB GC_NO_API=1

SELF_NAME="hq-me-pool"; SELF_ID="sess-me"; SELF_AGENT="rig/rig.polecat"; SELF_ALIAS="me-alias"
REFINERY="gc-toolkit/gc-toolkit.refinery"
# The step this session claimed, as `gc hook --claim` leaves it: in_progress under
# the alias the claim records, pinned to the session, and routed to its pool.
STEP_ROW="$(jq -nc --arg a "$SELF_ALIAS" --arg id "$SELF_ID" --arg n "$SELF_NAME" '{id: "tk-step", status: "in_progress", assignee: $a,
  metadata: {"gc.step_ref": "mol-polecat-work.load-context", "gc.root_bead_id": "tk-root", "gc.routed_to": "rig/rig.polecat", "gc.session_id": $id, "gc.session_name": $n}}')"
SESS_EMPTY='{"sessions":[]}'
SESS_REAL='{"sessions":[{"session_name":"hq-busy","id":"sess-busy","alias":"rig/rig.polecat-busy"}]}'
SESS_OTHER='{"sessions":[{"session_name":"hq-other"}]}'

# row '<json fields>' -> one array row with id tk-work
row() { printf '[%s]' "$(jq -c '. + {id: "tk-work"}' <<<"$1")"; }

# run <row-json> [gate args...] -> prints "<rc>|<ordered trace>"
# The store gctk reads holds $FAKE_STORE_ROWS, the work bead's row, and a row for
# each bead the row names an edge onto, at the status the edge reads.
run() {
  : > "$TMP/log"; : > "$TMP/update"; : > "$TMP/cancel"; : > "$TMP/await"; : > "$TMP/gate"; : > "$TMP/finding"; : > "$TMP/run-reads"; : > "$TMP/list"
  printf '%s' "$1" > "$TMP/row.json"
  printf '[%s]' "$STEP_ROW" > "$TMP/step.json"
  jq -c --argjson more "${FAKE_STORE_ROWS:-[]}" '(if type == "array" then . else [] end) as $r
    | $more + $r + [ $r[].dependencies[]? | {id, status: (.status // "open")} ] | unique_by(.id)' \
    "$TMP/row.json" > "$TMP/holds.json" 2>/dev/null || printf '[]' > "$TMP/holds.json"
  printf '%s' "${FAKE_RUNS:-[]}" > "$TMP/runs.json"
  shift
  local rc=0
  [ "$#" -gt 0 ] || set -- --convoy cv-1
  ( cd "$TMP" || exit 97
    GC_SESSION_NAME="$SELF_NAME" GC_SESSION_ID="$SELF_ID" GC_AGENT="$SELF_AGENT" GC_ALIAS="$SELF_ALIAS" \
    WORK_READ_WAIT=0 FAKE_ROW_FILE="$TMP/row.json" HOLDS_STORE="$TMP/holds.json" FAKE_HELD=tk-step FAKE_STEP_FILE="$TMP/step.json" \
    GC_RUN_LIB="$PACK/run-lib.stub.sh" RUN_LIB_STUB_RUNS="$TMP/runs.json" RUN_LIB_STUB_LOG="$TMP/run-reads" FAKE_LIST="$TMP/list" \
    FAKE_LOG="$TMP/log" FAKE_UPDATE="$TMP/update" FAKE_CANCEL="$TMP/cancel" FAKE_AWAIT="$TMP/await" FAKE_GATE="$TMP/gate" FAKE_FINDING="$TMP/finding" \
    FAKE_SESSIONS="${FAKE_SESSIONS-$SESS_EMPTY}" \
      "$PACK/work-gate.sh" "$@" ) > "$TMP/out" 2>&1 || rc=$?
  printf '%s|%s' "$rc" "$(tr '\n' ';' < "$TMP/log")"
}
asked() { cat "$TMP/gate" "$TMP/finding"; }
DONE_NOBODY="1|UPDATE;CANCEL;DRAIN;"
DONE_PERSON="1|UPDATE;GATE;CANCEL;DRAIN;"
# A store that does not answer: the step goes back, then the session drains.
OUTAGE="1|RELEASE;DRAIN;"

# --- 1. Discrimination. ----------------------------------------------------------
eq "$(run "$(row '{"status":"open","assignee":"","metadata":{}}')")" "0|" "fresh work (open, unassigned): passes"
eq "$(run "$(row '{"status":"open","metadata":{}}')")" "0|" "open with no assignee at all: passes"
eq "$(run "$(row '{"status":"open","assignee":"","metadata":{"branch":"polecat/tk-work"}}')")" "0|" "rework child (open, branch set, no merge_result): passes"
# What refinery-requeue.sh leaves on a bead it sends back from a park: open,
# unassigned, its branch, target, PR and reason kept, merge_result cleared
# (refinery-requeue.test.sh). Left with the park's merge_result, it would read
# as finished work.
REQUEUED='"branch":"polecat/tk-work","target":"main","existing_pr":"https://github.com/zook/rig/pull/9","rejection_reason":"Conflicts with main at 1234567"'
eq "$(run "$(row "{\"status\":\"open\",\"assignee\":\"\",\"metadata\":{$REQUEUED}}")")" "0|" "a parked bead the refinery's requeue sent back, its merge_result cleared: passes"
eq "$(run "$(row "{\"status\":\"open\",\"assignee\":\"\",\"metadata\":{$REQUEUED,\"merge_result\":\"blocked\",\"blocked_reason\":\"parked\"}}")")" "$DONE_NOBODY" "…the same bead still carrying the park's merge_result: refused as finished"
for self in "$SELF_NAME" "$SELF_ID" "$SELF_AGENT" "$SELF_ALIAS"; do
  eq "$(run "$(row "{\"status\":\"in_progress\",\"assignee\":\"$self\",\"metadata\":{}}")")" "0|" "in_progress under this session's '$self': passes"
done
eq "$(FAKE_SESSIONS="$SESS_EMPTY" run "$(row '{"status":"in_progress","assignee":"hq-dead","metadata":{}}')")" "0|" \
   "in_progress under an owner no session list names: passes, the work is ours to take over"

# --- 2. Nobody decides. ----------------------------------------------------------
eq "$(run "$(row "{\"status\":\"open\",\"assignee\":\"$REFINERY\",\"metadata\":{}}")")" "$DONE_NOBODY" "completed handoff: cancels with nothing asked"
has "$(cat "$TMP/update")" 'already handed off' "handoff: the note names it"
has "$(cat "$TMP/update")" 'run cancelled with nothing asked' "handoff: the note records the cancel"
has "$(cat "$TMP/cancel")" '--step mol-polecat-work.load-context' "the cancel names this step"
has "$(cat "$TMP/cancel")" 'duplicate dispatch (work finished)' "handoff: the reason reads as a duplicate of finished work"
eq "$(asked)" '' "handoff: nothing asked"

eq "$(run "$(row '{"status":"open","assignee":"","metadata":{"merge_result":"pull_request"}}')")" "$DONE_NOBODY" "merge_result with no assignee: cancels with nothing asked"
has "$(cat "$TMP/cancel")" 'merge_result=pull_request' "merge_result: the reason names the stamp"
eq "$(asked)" '' "merge_result: nothing asked"

eq "$(run "$(row '{"status":"closed","assignee":"","metadata":{}}')")" "$DONE_NOBODY" "closed and unowned: cancels with nothing asked"
has "$(cat "$TMP/update")" 'Closed before claim; run cancelled with nothing asked' "closed: the note has its own label"
no "$(cat "$TMP/update")" 'Duplicate dispatch' "closed: the note does not call it a duplicate"
has "$(cat "$TMP/cancel")" 'closed before claim: tk-work already closed' "closed: the reason names the close"
no "$(cat "$TMP/cancel")" 'duplicate dispatch' "closed: the reason does not call it a duplicate"
eq "$(asked)" '' "closed: nothing asked"
for self in "$SELF_NAME" "$REFINERY"; do
  eq "$(run "$(row "{\"status\":\"closed\",\"assignee\":\"$self\",\"metadata\":{}}")")" "$DONE_NOBODY" "closed under '$self': cancels with nothing asked"
done
eq "$(FAKE_SESSIONS="$SESS_OTHER" run "$(row '{"status":"closed","assignee":"hq-other","metadata":{}}')")" "$DONE_NOBODY" "closed under a live owner: finished, the liveness read does not apply"

run "$(row '{"status":"closed","assignee":"","close_reason":"duplicate of tk-twin:\n  landed there first","dependencies":[{"id":"tk-twin","status":"open","dependency_type":"duplicates"}],"metadata":{"gc.outcome":"duplicate"}}')" >/dev/null
has "$(cat "$TMP/cancel")" 'superseded by tk-twin' "closed: the reason names what superseded it"
has "$(cat "$TMP/cancel")" 'outcome duplicate' "closed: the reason names gc.outcome"
has "$(cat "$TMP/cancel")" 'close reason: duplicate of tk-twin: landed there first' "closed: the close reason rides on one line"
LONG="$(printf 'r%.0s' $(seq 1 260))"
run "$(row "{\"status\":\"closed\",\"close_reason\":\"$LONG\",\"metadata\":{}}")" >/dev/null
has "$(cat "$TMP/cancel")" "close reason: $(printf 'r%.0s' $(seq 1 200)))" "closed: a long close reason is cut to 200 characters"
no "$(cat "$TMP/cancel")" "$(printf 'r%.0s' $(seq 1 201))" "closed: nothing past the 200th character survives"
run "$(row '{"status":"closed","metadata":{"merge_result":"merged"}}')" >/dev/null
has "$(cat "$TMP/cancel")" 'merge_result=merged' "closed with a merge_result: the stamp is the reason"
no "$(cat "$TMP/cancel")" 'closed before claim' "closed with a merge_result: the stamp wins over the bare close"

eq "$(FAKE_SESSIONS="$SESS_OTHER" run "$(row '{"status":"in_progress","assignee":"hq-other","metadata":{}}')")" "$DONE_NOBODY" "in_progress under a live owner: cancels with nothing asked"
has "$(cat "$TMP/update")" 'Duplicate dispatch refused; run cancelled' "live owner: the note names the duplicate"
has "$(cat "$TMP/cancel")" 'duplicate dispatch: tk-work already in_progress under live hq-other' "live owner: the reason names the owner"
eq "$(asked)" '' "live owner: nothing asked"
eq "$(FAKE_SESSIONS='' run "$(row '{"status":"in_progress","assignee":"hq-other","metadata":{}}')")" "$DONE_NOBODY" "a session list that cannot be read proves nobody gone"
eq "$(FAKE_SESSIONS="$SESS_OTHER" run "$(row '{"status":"in_progress","assignee":"hq-other","metadata":{"merge_result":"pull_request"}}')")" "$DONE_NOBODY" "live owner with a merge_result: still the live duplicate"
has "$(cat "$TMP/cancel")" 'under live hq-other' "live owner with a merge_result: the owner is the reason"

# --- 3. A person decides. --------------------------------------------------------
for st in blocked deferred hooked pinned; do
  eq "$(FAKE_SESSIONS="$SESS_REAL" run "$(row "{\"status\":\"$st\",\"assignee\":\"\",\"metadata\":{}}")")" "$DONE_PERSON" "parked ($st): files a gate, cancels"
done
eq "$(run "$(row "{\"status\":\"blocked\",\"assignee\":\"$SELF_AGENT\",\"metadata\":{}}")")" "$DONE_PERSON" "parked under this session: not built"
eq "$(run "$(row "{\"status\":\"deferred\",\"assignee\":\"$REFINERY\",\"metadata\":{}}")")" "$DONE_PERSON" "parked under another assignee: files a gate"
eq "$(run "$(row '{"status":"blocked","metadata":{"merge_result":"pull_request"}}')")" "$DONE_NOBODY" "parked with a merge_result: finished, nothing asked"
run "$(row '{"status":"deferred","assignee":"","metadata":{}}')" >/dev/null
has "$(cat "$TMP/gate")" '--subject tk-work --key polecat-parked-work' "parked: the gate blocks the work under its own key"
has "$(cat "$TMP/gate")" 'tk-work is deferred' "parked: the gate names the status"
has "$(cat "$TMP/gate")" 'Nothing re-slings it when it is released' "parked: the gate says the release needs a re-sling"
has "$(cat "$TMP/gate")" 'gc sling <pool> tk-work --on mol-polecat-work' "parked: and names it"
no "$(cat "$TMP/gate")" '--quiet-window' "parked: the gate declares no quiet window"
has "$(cat "$TMP/update")" 'Parked work bead; run cancelled for a person' "parked: the note names the park"
has "$(cat "$TMP/cancel")" 'parked work bead: tk-work parked (status deferred)' "parked: the reason names the status"

NOTFOUND='{"error":"no issues found matching the provided IDs","schema_version":1}'
eq "$(FAKE_SHOW_OUT="$NOTFOUND" run '')" "1|UPDATE;FINDING;CANCEL;DRAIN;" "a bead the store does not have: files a finding, cancels"
has "$(cat "$TMP/finding")" '--scope polecat-findings --key polecat-unreadable-work.tk-work' "no such bead: the finding has its own key, per bead"
has "$(cat "$TMP/finding")" 'Could not read work bead tk-work' "no such bead: the finding says so"
no "$(cat "$TMP/finding")" 'Duplicate dispatch' "no such bead: the finding claims no duplicate"
eq "$(cat "$TMP/gate")" '' "no such bead: no gate, since a bead nobody can read cannot be blocked"
has "$(cat "$TMP/cancel")" 'unreadable work bead: tk-work unreadable' "no such bead: the reason names it"

eq "$(run '' --bead tk-work --step mol-x.y >/dev/null; grep -c . "$TMP/run-reads")" "0" "an empty row at a direct claim reads no runs"

MANY='{"children":[{"id":"a"},{"id":"b"}]}'
eq "$(FAKE_CONVOY="$MANY" run '')" "1|GATE;CANCEL;DRAIN;" "a convoy that tracks more than one bead: files a gate on the convoy, cancels"
has "$(cat "$TMP/gate")" '--subject cv-1 --key polecat-malformed-convoy' "malformed convoy: the gate blocks the convoy"
has "$(cat "$TMP/cancel")" 'does not have exactly one tracked member' "malformed convoy: the reason says so"

# --- 4. The store. ---------------------------------------------------------------
eq "$(FAKE_SHOW_OUT='' run '')" "$OUTAGE" "a store that never answers: asks nothing, cancels nothing, gives the step back and drains"
has "$(cat "$TMP/out")" 'The store did not answer' "no answer: says so"
has "$(cat "$TMP/out")" 'tk-step goes back to the pool' "no answer: and that the step goes back to the pool"
eq "$(jq -c '.[0] | [.status, .assignee, .metadata["gc.session_id"], .metadata["gc.session_name"], .metadata["gc.routed_to"]]' "$TMP/step.json")" \
   '["open","",null,null,"rig/rig.polecat"]' "no answer: the step is open and unassigned, its pins gone and its route kept, so its pool offers it again"
eq "$(FAKE_SHOW_OUT='bd: invalid connection' run '')" "$OUTAGE" "error text on stdout is no answer"
eq "$(FAKE_SHOW_OUT='' FAKE_SHOW_RC=0 run '')" "$OUTAGE" "exit 0 with nothing printed is no answer"
eq "$(FAKE_SHOW_OUT="$(row '{"status":"open","metadata":{}}')" FAKE_SHOW_RC=1 run '')" "$OUTAGE" "a row beside a failed exit is no answer"
eq "$(FAKE_SHOW_OUT='[{"id":"tk-other","status":"open","metadata":{}}]' FAKE_SHOW_RC=0 run '')" "$OUTAGE" "a row for another bead is no answer"
eq "$(FAKE_CONVOY_DOWN=1 run '')" "$OUTAGE" "a convoy read the store does not answer: gives the step back, drains and asks nothing"

# Gas City refuses the drain while the session holds the step it started, so a
# step that does not go back stays with the session, and the output says so.
eq "$(FAKE_RELEASE_RC=1 FAKE_SHOW_OUT='' run '')" "1|REFUSED;" "a release the store refuses: the drain is refused too"
has "$(cat "$TMP/out")" 'tk-step is not given back' "a release the store refuses: says so"
has "$(cat "$TMP/out")" 'which it started and has not finished' "a release the store refuses: and Gas City's refusal follows"
eq "$(jq -r '.[0] | .status + " " + .assignee' "$TMP/step.json")" "in_progress $SELF_ALIAS" "a release the store refuses: the step stays this session's"
eq "$(FAKE_STEP_DOWN=1 FAKE_SHOW_OUT='' run '')" "1|REFUSED;" "a step the store cannot read: not given back, and the drain is refused"
has "$(cat "$TMP/out")" 'tk-step could not be read, so it is not given back' "a step the store cannot read: says so"
# Gas City counts only claims under this session's names, so a step another
# session holds by the drain is left to it, with nothing written to it.
eq "$(STEP_ROW="$(jq -c '.assignee = "rig/rig.polecat-busy"' <<<"$STEP_ROW")" FAKE_SHOW_OUT='' run '')" "1|DRAIN;" "a step another session holds: left to it, no note on it, and the drain goes ahead"
no "$(cat "$TMP/out")" 'given back' "a step another session holds: no give-back is reported"
eq "$(jq -r '.[0] | .status + " " + .assignee' "$TMP/step.json")" "in_progress rig/rig.polecat-busy" "a step another session holds: it stays that session's"

# A read that fails once and answers on the retry is an answer.
RETRY_ROW="$(row '{"status":"open","assignee":"","metadata":{}}')"
FLAKY_BIN="$TMP/flaky-bin"; mkdir -p "$FLAKY_BIN"
cat > "$FLAKY_BIN/gc" <<GC
#!${BASH:-/usr/bin/env bash}
if [ "\$1 \$2" = "bd show" ]; then
  if [ ! -e "$TMP/flaky.seen" ]; then : > "$TMP/flaky.seen"; exit 1; fi
fi
exec "$TMP/bin/gc" "\$@"
GC
chmod +x "$FLAKY_BIN/gc"
eq "$(PATH="$FLAKY_BIN:$PATH" run "$RETRY_ROW")" "0|" "a read that fails once and answers on the retry: passes"

# --- 5. Fail closed. -------------------------------------------------------------
eq "$(FAKE_FINDING_RC=1 FAKE_SHOW_OUT="$NOTFOUND" run '')" "1|UPDATE;FINDING;" "no such bead, the finding fails: no cancel, no drain"
eq "$(FAKE_GATE_RC=1 run "$(row '{"status":"deferred","metadata":{}}')")" "1|UPDATE;GATE;" "parked, the gate fails: no cancel, no drain"
eq "$(FAKE_CANCEL_RC=1 FAKE_SHOW_OUT="$NOTFOUND" run '')" "1|UPDATE;FINDING;CANCEL;" "no such bead, the cancel fails: no drain"
eq "$(FAKE_CANCEL_RC=1 run "$(row "{\"status\":\"open\",\"assignee\":\"$REFINERY\",\"metadata\":{}}")")" "1|UPDATE;CANCEL;" "finished, the cancel fails: no drain, asks nothing"
eq "$(FAKE_CANCEL_RC=1 FAKE_SESSIONS="$SESS_OTHER" run "$(row '{"status":"in_progress","assignee":"hq-other","metadata":{}}')")" "1|UPDATE;CANCEL;" "live duplicate, the cancel fails: no drain"

OUT="$(FAKE_UPDATE_RC=1 run "$(row '{"status":"closed","assignee":"","metadata":{}}')")"
eq "$OUT" "$DONE_NOBODY" "the refusal note refused: the cancel and drain still run"
has "$(cat "$TMP/out")" 'The refusal note did not land on tk-work' "the refused note is reported"
has "$(cat "$TMP/cancel")" 'already closed' "the cancel reason still records it"
run "$(row '{"status":"closed","assignee":"","metadata":{}}')" >/dev/null
no "$(cat "$TMP/out")" 'did not land' "a note that landed reports nothing"

# --- 6. Another run. -------------------------------------------------------------
run_of() { # <root> <convoy> [<formula>] [<live>]
  jq -nc --arg r "$1" --arg c "$2" --arg f "${3:-mol-polecat-work}" --argjson l "${4:-true}" '{root: $r, convoy: $c, bead: "tk-work", formula: $f, live: $l}'
}
FREE="$(row '{"status":"open","assignee":"","metadata":{}}')"
MINE="$(run_of r-mine cv-1)"; PEER="$(run_of r-peer cv-0)"
OLDER_PEER='[{"id":"r-peer","created_at":"2026-11-01T09:00:00Z"},{"id":"r-mine","created_at":"2026-11-01T10:00:00Z"}]'
YOUNGER_PEER='[{"id":"r-mine","created_at":"2026-11-01T09:00:00Z"},{"id":"r-peer","created_at":"2026-11-01T10:00:00Z"}]'

eq "$(FAKE_RUNS="[$MINE]" run "$FREE")" "0|" "this run alone on the bead: passes, nothing written, and no core helper asked for"
eq "$(cat "$TMP/run-reads")" "runs store_read tk-work" "this run alone: the runs that work the bead are read"
eq "$(cat "$TMP/list")" "" "this run alone: no ages are read"

eq "$(FAKE_RUNS="[$MINE,$PEER]" FAKE_ROOTS="$OLDER_PEER" run "$FREE")" "$DONE_NOBODY" "an older live run: cancels with nothing asked"
has "$(cat "$TMP/update")" "Duplicate dispatch refused; run cancelled" "an older live run: the note names the duplicate"
has "$(cat "$TMP/update")" "in flight in live run r-peer" "an older live run: the note names it"
has "$(cat "$TMP/cancel")" "duplicate dispatch: tk-work in flight in live run r-peer" "an older live run: the reason names it"
eq "$(asked)" "" "an older live run: nothing asked"
eq "$(cat "$TMP/await")" "" "an older live run: this run's work needs no wait"
has "$(cat "$TMP/list")" "--all --include-ephemeral" "the ages are read whatever tier a root is in"
has "$(cat "$TMP/list")" "--id r-mine,r-peer " "the ages are read for those roots"

eq "$(FAKE_RUNS="[$MINE,$PEER]" FAKE_ROOTS="$YOUNGER_PEER" run "$FREE")" "0|" "a younger live run: this run builds it"
SAME='[{"id":"r-mine","created_at":"2026-11-01T09:00:00Z"},{"id":"r-peer","created_at":"2026-11-01T09:00:00Z"}]'
eq "$(FAKE_RUNS="[$MINE,$PEER]" FAKE_ROOTS="$SAME" run "$FREE")" "0|" "the same second: the lower id builds it"
eq "$(FAKE_RUNS="[$(run_of r-zed cv-1),$(run_of r-mine cv-0)]" FAKE_ROOTS='[{"id":"r-zed","created_at":"2026-11-01T09:00:00Z"},{"id":"r-mine","created_at":"2026-11-01T09:00:00Z"}]' run "$FREE")" "$DONE_NOBODY" "the same second: the higher id refuses"
THREE="[$MINE,$PEER,$(run_of r-third cv-2)]"
eq "$(FAKE_RUNS="$THREE" FAKE_ROOTS="$OLDER_PEER" run "$FREE")" "$DONE_NOBODY" "three live runs: this one is not the oldest"
has "$(cat "$TMP/cancel")" "in flight in live run r-peer, r-third" "three live runs: the reason names each"

eq "$(FAKE_RUNS="[$MINE,$(run_of r-peer cv-0 mol-polecat-work false)]" run "$FREE")" "0|" "a run that has ended: passes"
eq "$(cat "$TMP/list")" "" "a run that has ended: no ages are read"
eq "$(FAKE_RUNS="[$MINE,$(run_of r-peer cv-0 mol-review)]" run "$FREE")" "0|" "a live run of another formula: no duplicate, as to gc sling"
eq "$(FAKE_RUNS="[$(run_of r-peer cv-0 mol-other)]" FAKE_ROOTS="$OLDER_PEER" run "$FREE" --convoy cv-1 --formula mol-other)" "$DONE_NOBODY" "the formula the gate is told of is the one it compares"

# Both dispatches read the same rows, whichever reaches the gate first.
dispatch() { # <convoy> <dir>
  mkdir -p "$2"
  printf '%s' "$FREE" > "$2/row.json"
  printf '%s' "$FREE" > "$2/holds.json"
  printf '%s' "[$MINE,$PEER]" > "$2/runs.json"
  ( cd "$TMP" || exit 97
    env GC_SESSION_NAME="$SELF_NAME" GC_SESSION_ID="$SELF_ID" GC_AGENT="$SELF_AGENT" GC_ALIAS="$SELF_ALIAS" \
      WORK_READ_WAIT=0 FAKE_ROW_FILE="$2/row.json" HOLDS_STORE="$2/holds.json" GC_RUN_LIB="$PACK/run-lib.stub.sh" RUN_LIB_STUB_RUNS="$2/runs.json" \
      FAKE_LOG="$2/log" FAKE_CANCEL="$2/cancel" FAKE_SESSIONS="$SESS_EMPTY" FAKE_ROOTS="$YOUNGER_PEER" \
      "$PACK/work-gate.sh" --convoy "$1" >"$2/out" 2>&1
    echo "$?" > "$2/rc" ) &
}
for round in 1 2 3; do
  rm -rf "$TMP/race-a" "$TMP/race-b"
  dispatch cv-1 "$TMP/race-a"; dispatch cv-0 "$TMP/race-b"; wait
  eq "$(cat "$TMP/race-a/rc")$(cat "$TMP/race-b/rc")" "01" "two concurrent dispatches, round $round: exactly the older one builds"
  eq "$(tr '\n' ';' < "$TMP/race-b/log")" "UPDATE;CANCEL;DRAIN;" "two concurrent dispatches, round $round: the other declines as a live duplicate does"
  eq "$(cat "$TMP/race-a/log" 2>/dev/null)" "" "two concurrent dispatches, round $round: the one that builds writes nothing"
done

eq "$(FAKE_RUNS="[$PEER]" run "$FREE" --bead tk-work)" "$DONE_NOBODY" "a direct claim beside a live run: it has no run of its own, so it refuses"
has "$(cat "$TMP/cancel")" "in flight in live run r-peer" "a direct claim beside a live run: the reason names it"
eq "$(cat "$TMP/list")" "" "a direct claim beside a live run: no ages are read"
eq "$(FAKE_RUNS="[$(run_of r-old "")]" run "$FREE" --bead tk-work)" "$DONE_NOBODY" "a direct claim beside a classic molecule, which names no convoy: refuses"
eq "$(FAKE_RUNS='[]' run "$FREE" --bead tk-work)" "0|" "a direct claim with no run on the bead: passes"
eq "$(FAKE_RUNS="[$(run_of r-peer cv-0 mol-review)]" run "$FREE" --bead tk-work)" "0|" "a direct claim beside another formula's run: passes"

eq "$(RUN_LIB_STUB_FAIL=all run "$FREE")" "$OUTAGE" "the runs cannot be read: asks nothing, cancels nothing, gives the step back and drains"
has "$(cat "$TMP/out")" "could not read the runs that work tk-work" "the runs cannot be read: says so"
eq "$(FAKE_LIST_DOWN=1 FAKE_RUNS="[$MINE,$PEER]" run "$FREE")" "$OUTAGE" "the ages cannot be read: asks nothing, cancels nothing, gives the step back and drains"
has "$(cat "$TMP/out")" "could not read the age of the runs that work tk-work" "the ages cannot be read: says so"
eq "$(FAKE_ROOTS='[{"id":"r-peer","created_at":"2026-11-01T09:00:00Z"}]' FAKE_RUNS="[$MINE,$PEER]" run "$FREE")" "$DONE_NOBODY" "this run's root is not returned: it cannot be the oldest"
eq "$(FAKE_RUNS="[$MINE,$PEER]" FAKE_ROOTS="$OLDER_PEER" FAKE_CANCEL_RC=1 run "$FREE")" "1|UPDATE;CANCEL;" "an older live run, the cancel fails: no drain"

# Each refusal that comes first reads no runs.
for fields in \
  "{\"status\":\"open\",\"assignee\":\"$REFINERY\",\"metadata\":{}}" \
  '{"status":"closed","metadata":{}}' \
  '{"status":"open","metadata":{"merge_result":"pull_request"}}' \
  '{"status":"deferred","metadata":{}}' \
  '{"status":"open","metadata":{},"dependencies":[{"id":"tk-x","dependency_type":"blocks","status":"open"}]}'; do
  run "$(row "$fields")" >/dev/null
  eq "$(cat "$TMP/run-reads")" "" "no runs read for a bead refused first: $fields"
done
FAKE_SESSIONS="$SESS_OTHER" run "$(row '{"status":"in_progress","assignee":"hq-other","metadata":{}}')" >/dev/null
eq "$(cat "$TMP/run-reads")" "" "no runs read for a live owner"

# --- 7. Waiting. -----------------------------------------------------------------
BLOCKED="$(row '{"status":"open","assignee":"","metadata":{"gc.execution_routed_to":"rig/pool"},"dependencies":[{"id":"tk-blocker","dependency_type":"blocks","status":"open"},{"id":"tk-c2","dependency_type":"blocks","status":"in_progress"},{"id":"tk-done","dependency_type":"blocks","status":"closed"},{"id":"tk-rel","dependency_type":"related","status":"open"}]}')"
eq "$(run "$BLOCKED")" "1|AWAIT;UPDATE;CANCEL;DRAIN;" "an open blocker: waits on it, notes the arm, cancels, drains"
eq "$(cat "$TMP/await")" "tk-work --held-by tk-blocker --formula mol-polecat-work" "an open blocker: the wait names the first wait and the formula, and adds no edge"
has "$(cat "$TMP/update")" "held by its own wait on tk-blocker, tk-c2 (gctk bead holds: blocked)" "an open blocker: the note names only the waits that hold it"
has "$(cat "$TMP/update")" "A re-sling is armed to fire once nothing holds it" "an open blocker: the note records the arm"
has "$(cat "$TMP/cancel")" "tk-work is held by its own wait on tk-blocker, tk-c2 (blocked)" "an open blocker: the reason names them"
eq "$(cat "$TMP/gate")" "" "an open blocker: nothing asked when the arm lands"
eq "$(run "$(row '{"status":"open","metadata":{},"dependencies":[{"id":"tk-x","dependency_type":"blocks","status":"closed"}]}')")" "0|" "a blocker that is closed: passes"
eq "$(run "$(row '{"status":"open","metadata":{},"dependencies":[{"id":"tk-x","dependency_type":"related","status":"open"}]}')")" "0|" "an open dep that is not blocks: passes"
eq "$(FAKE_AWAIT_RC=1 run "$BLOCKED")" "1|AWAIT;GATE;CANCEL;DRAIN;" "the wait does not land: no note claims an arm, a gate asks for the re-sling, then cancels"
has "$(cat "$TMP/gate")" "--subject tk-work --key polecat-blocked-work" "the fallback gate has its own key"
has "$(cat "$TMP/gate")" "re-sling this work once nothing holds it, when gctk bead holds tk-work answers clear" "the fallback gate says what to do"
eq "$(FAKE_AWAIT_RC=1 FAKE_GATE_RC=1 run "$BLOCKED")" "1|AWAIT;GATE;" "neither the wait nor the gate lands: no cancel, no drain"
eq "$(FAKE_CANCEL_RC=1 run "$BLOCKED")" "1|AWAIT;UPDATE;CANCEL;" "the wait landed and the cancel did not: no drain"

# Fresh work held through an ancestor: its epic is parked on an open gate. The
# bead has no wait of its own, its work has not started, and this run's own
# load-context step is open, so the park holds it.
PARKED='[{"id":"tk-epic","status":"open","issue_type":"epic","dependencies":[{"id":"tk-park","dependency_type":"blocks"}]},{"id":"tk-park","status":"open","issue_type":"gate"}]'
UNDER_PARK="$(row '{"status":"open","assignee":"","parent":"tk-epic","metadata":{"gc.execution_routed_to":"rig/pool"}}')"
eq "$(FAKE_STORE_ROWS="$PARKED" run "$UNDER_PARK")" "1|AWAIT;UPDATE;CANCEL;DRAIN;" "fresh work under a parked epic: waits on the park, notes the arm, cancels, drains"
eq "$(cat "$TMP/await")" "tk-work --held-by tk-park --formula mol-polecat-work" "fresh work under a parked epic: the wait names the park and writes no edge onto it"
has "$(cat "$TMP/update")" "held through its ancestor tk-epic, which waits on tk-park, and its work has not started (gctk bead holds: held)" \
  "fresh work under a parked epic: the note names the ancestor and its wait"
eq "$(cat "$TMP/gate")" "" "fresh work under a parked epic: nothing asked, since the park's release re-slings it"
eq "$(cat "$TMP/run-reads")" "" "fresh work under a parked epic: refused before the runs are read"

# Work in flight is held only by its own waits, so the park leaves it running.
eq "$(FAKE_STORE_ROWS="$PARKED" run "$(row '{"status":"open","assignee":"","parent":"tk-epic","metadata":{"branch":"polecat/tk-work"}}')")" "0|" \
  "a rework child under a parked epic: in flight, the park does not hold it"
eq "$(FAKE_STORE_ROWS="$PARKED" run "$(row "{\"status\":\"in_progress\",\"assignee\":\"$SELF_NAME\",\"parent\":\"tk-epic\",\"metadata\":{}}")" --bead tk-work)" "0|" \
  "a claimant with no poured workflow under a parked epic: its claim puts it in flight, the park does not hold it"
eq "$(FAKE_STORE_ROWS="$PARKED" run "$(row '{"status":"open","assignee":"","parent":"tk-epic","metadata":{"branch":"polecat/tk-work"},"dependencies":[{"id":"tk-sib","dependency_type":"blocks","status":"open"}]}')")" "1|AWAIT;UPDATE;CANCEL;DRAIN;" \
  "a rework child under a parked epic with an open blocker of its own: it waits"
eq "$(cat "$TMP/await")" "tk-work --held-by tk-sib --formula mol-polecat-work" "in flight: the wait is its own blocker, not the park"
has "$(cat "$TMP/update")" "held by its own wait on tk-sib (gctk bead holds: blocked)" "in flight: the note names its own wait alone"

# A waits-for edge of its own holds as unjudged, even with its gate open: the
# spawner here has no live child.
eq "$(run "$(row '{"status":"open","assignee":"","metadata":{"gc.execution_routed_to":"rig/pool"},"dependencies":[{"id":"tk-spawn","dependency_type":"waits-for","status":"open"}]}')")" "1|AWAIT;UPDATE;CANCEL;DRAIN;" \
  "an own waits-for edge: held as unjudged, waits, cancels, drains"
eq "$(cat "$TMP/await")" "tk-work --held-by tk-spawn --formula mol-polecat-work" "an own waits-for edge: the wait names its spawner and writes no edge"
has "$(cat "$TMP/update")" "held by its own waits-for edge onto tk-spawn, which the store cannot judge yet (gctk bead holds: unjudged)" \
  "an own waits-for edge: the note says the store cannot judge it"

# A conditional-blocks edge onto a live bead holds, as a blocks edge does.
eq "$(run "$(row '{"status":"open","assignee":"","metadata":{"gc.execution_routed_to":"rig/pool"},"dependencies":[{"id":"tk-cond","dependency_type":"conditional-blocks","status":"open"}]}')")" "1|AWAIT;UPDATE;CANCEL;DRAIN;" \
  "an own conditional-blocks edge onto a live bead: it waits"
eq "$(cat "$TMP/await")" "tk-work --held-by tk-cond --formula mol-polecat-work" "an own conditional-blocks edge: the wait names it"

# A pinned blocker holds nothing, as the store counts it.
eq "$(run "$(row '{"status":"open","assignee":"","metadata":{},"dependencies":[{"id":"tk-pin","dependency_type":"blocks","status":"pinned"}]}')")" "0|" \
  "a pinned blocker of its own: holds nothing, passes"
eq "$(cat "$TMP/await")" "" "a pinned blocker of its own: no wait is recorded"

# A read with no answer is no fact about the work.
eq "$(GCTK_BIN="$TMP/no-gctk" run "$UNDER_PARK")" "$OUTAGE" "no gctk binary: asks nothing, cancels nothing, gives the step back and drains"
has "$(cat "$TMP/out")" "no gctk binary at '$TMP/no-gctk'" "no gctk binary: says so"
eq "$(cat "$TMP/await")" "" "no gctk binary: no wait is recorded"
eq "$(HOLDS_FAIL=all FAKE_STORE_ROWS="$PARKED" run "$UNDER_PARK")" "$OUTAGE" "a holds read that fails: asks nothing, cancels nothing, gives the step back and drains"
has "$(cat "$TMP/out")" "could not read what holds work bead tk-work (gctk bead holds gave no answer for it)" "a holds read that fails: says so"
eq "$(HOLDS_FAIL=blocked run "$BLOCKED")" "$OUTAGE" "a failed blocked listing is no answer, never a clear one"
eq "$(cat "$TMP/await")" "" "a failed blocked listing: no wait is recorded"

# Each name a claim writes as an assignee finds the session that goes by it.
for owner in hq-busy sess-busy rig/rig.polecat-busy rig.polecat-busy; do
  eq "$(FAKE_SESSIONS="$SESS_REAL" run "$(row "{\"status\":\"in_progress\",\"assignee\":\"$owner\",\"metadata\":{}}")")" "$DONE_NOBODY" "in_progress under '$owner', a listed session's name: refused"
done

# --- usage ------------------------------------------------------------------------
OUT="$("$PACK/work-gate.sh" 2>&1)"; eq "$?" "2" "no work named: usage error"
OUT="$("$PACK/work-gate.sh" --convoy a --bead b 2>&1)"; eq "$?" "2" "both named: usage error"
OUT="$("$PACK/work-gate.sh" --nope 2>&1)"; eq "$?" "2" "an unknown flag: usage error"

echo "----"
echo "PASS=$PASS FAIL=$FAIL"
[ "$FAIL" -eq 0 ]
