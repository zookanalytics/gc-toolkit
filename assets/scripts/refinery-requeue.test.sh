#!/usr/bin/env bash
# Hermetic test for refinery-requeue.sh, which sends work the refinery will
# not land back to the polecat pool. Runs the real script against real git
# repositories and a fake gc (refinery-test-lib.sh). Proves:
#   - a bead with no record goes back itself, in the refinery's claim: a write
#     guarded on the assignee and status it read reopens it with the reason,
#     still assigned, and clears its claim route; an arm binds it to the pool
#     on mol-polecat-work; a write guarded on the refinery and open unassigns
#     it and clears its pour stamp and session pins; and it is slung on
#     mol-polecat-work, its branch, target and existing_pr kept, with its arm
#     left beside the run;
#   - a requeue cut off before or after any of those steps leaves the bead
#     assigned to the refinery, open or in progress, or open, unassigned and
#     armed for the pool, and a retry from a bead the refinery holds sends it
#     back with one arm and one sling;
#   - an arm another writer makes once the sling lands, after the
#     deferred-dispatch order retired the requeue's, is left as that writer
#     made it, whether it pours another formula or the same one;
#   - a half-written record, the marker and existing_pr, goes back the same way,
#     with its marker cleared in the write that reopens it, so a run of the
#     landing order that read it writes nothing and no later run reads it;
#   - a bead a park left blocked, or one the landing order sent back to be
#     validated again, goes back with its merge_result and blocked_reason
#     cleared, since the work gate refuses a bead that carries one, and keeps
#     the PR it may reuse;
#   - a bead that owns an open PR on the record keeps it, and its branch goes
#     to the review run: an ask with the reason, opening on a line that names
#     the head the prep read, is filed on the bead, and only then is the PR
#     recorded pending at that head, with no rework child. An ask that does
#     not land records nothing. A record that does not land after the ask
#     leaves the bead as it was, held by the ask and so never pending without
#     it, and asks a person to write the record; a requeue of the same head
#     then finds the open ask and files no second, whatever its reason;
#   - a rework child handed back goes back itself, and its anchor is untouched;
#   - a write whose guard no longer holds writes nothing (exit 3), and a write
#     the store fails is no move of the bead: it stops (exit 1); either at the
#     release leaves the bead armed and the refinery's, with nothing slung;
#   - an arm that does not land, as the real verb refuses one, files a gate and
#     leaves the bead open and the refinery's, unreleased and not slung; a
#     sling that fails leaves the arm to pour it;
#   - a bead whose branch the refinery's tree does not hold gets no write.
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-refinery-requeue-test.XXXXXX")"
TMP="$(cd "$TMP" && pwd -P)"
trap 'rm -rf "$TMP"' EXIT
# shellcheck source=refinery-test-lib.sh
. "$HERE/refinery-test-lib.sh"

fresh() {
  rm -rf "${TMP:?}"/*
  rt_init refinery-requeue.sh
}
run() { OUT=$("$SUT/refinery-requeue.sh" "$@" 2>&1); RC=$?; }
kid() { jq -r '[ .[] | select(.metadata.task_kind == "rework") ][0].id // ""' "$STORE"; }
POOL_ROUTE="rig-a/gc-toolkit.polecat"
# who <id> — who moves the bead next: the refinery, which takes a bead assigned
# to it that is open or in progress; the pool, through the deferred-dispatch
# order, for a bead open, unassigned and armed for it on mol-polecat-work;
# nobody otherwise.
who() {
  jq -r --arg id "$1" --arg r "$GC_AGENT" --arg p "$POOL_ROUTE" '.[] | select(.id == $id)
    | if (.assignee // "") == $r and (.status == "open" or .status == "in_progress") then "the refinery"
      elif (.assignee // "") == "" and .status == "open" and .metadata["gc.dispatch_when_ready"] == $p
        and ((.metadata["gc.dispatch_when_ready_args"] // "[]") | fromjson) == ["--on", "mol-polecat-work"] then "the pool"
      else "nobody" end' "$STORE"
}
# update <n> — the nth `gc bd update` the logs hold.
update() { awk 'index($0, "bd update ") == 1' "$LOGS/gc.log" | sed -n "${1}p"; }
# arms <id> — how many arms were written on the bead, by the notes they leave.
arms() { bnotes "$1" | grep -c '^deferred-dispatch: dispatch armed'; }
# claimed <id> — the bead as the refinery's next session claims it (gc hook --claim).
claimed() { jq --arg id "$1" 'map(if .id == $id then .status = "in_progress" else . end)' "$STORE" > "$STORE.n" && mv "$STORE.n" "$STORE"; }

echo "# a bead with no record goes back itself: reopened in the refinery's claim, armed, released, slung"
fresh
branch_with polecat/a a.txt >/dev/null
work a polecat/a '{"existing_pr":"https://github.com/zook/rig/pull/9","gc.routed_to":"x","gc.execution_routed_to":"rig-a/gc-toolkit.polecat","gc.session_id":"s-1","gc.session_name":"refinery-1"}' in_progress
prepared a polecat/a
run --bead a --reason "test TestX fails on the branch"
eq "$RC" 0 "the requeue of a bead the refinery claimed exits 0"
eq "$(bstatus a) $(bassignee a)" "open " "the bead is open and unassigned"
eq "$(meta a rejection_reason)" "test TestX fails on the branch" "it carries the reason"
eq "$(meta a gc.execution_routed_to)$(meta a gc.routed_to)$(meta a gc.session_id)$(meta a gc.session_name)" "<absent><absent><absent><absent>" "its route, pour stamp and session pins are cleared"
eq "$(meta a branch) $(meta a existing_pr)" "polecat/a https://github.com/zook/rig/pull/9" "its branch and existing_pr stay"
has "$(update 1)" "--if-assignee=rig-a/gc-toolkit.refinery --if-status=in_progress --status=open --set-metadata rejection_reason=" "the first write is guarded on the assignee and status read, and reopens the bead with the reason"
hasnt "$(update 1)" "--assignee=" "…and keeps it assigned to the refinery"
has "$(update 1)" "--unset-metadata gc.routed_to" "…and clears its claim route, which the arm refuses"
has "$(logged gctk)" "bead arm a --target $POOL_ROUTE --on mol-polecat-work" "an arm binds it to the pool on mol-polecat-work"
has "$OUT" "armed a for $POOL_ROUTE on mol-polecat-work. It is assigned to rig-a/gc-toolkit.refinery" "…made while the refinery still holds the bead"
has "$(update 2)" "--if-assignee=rig-a/gc-toolkit.refinery --if-status=open --assignee= --unset-metadata gc.execution_routed_to --unset-metadata gc.session_id --unset-metadata gc.session_name" "the second write, guarded on the refinery and open, unassigns it and clears its pour stamp and session pins"
has "$(logged gc)" "sling --rig rig-a rig-a/gc-toolkit.polecat a --on mol-polecat-work" "it is slung on mol-polecat-work"
eq "$(who a) $(arms a)" "the pool 1" "…beside the one arm the notes record, which the requeue leaves for the deferred-dispatch order to retire"
hasnt "$(logged gc)" "workflow delete-source" "no gc workflow delete-source, which finds no run a pour attaches through its convoy"

echo "# a requeue cut off at any point leaves the bead with the refinery or armed for the pool"
for at in "gc bd update#1|before the write that reopens it|the refinery|in_progress <absent> <absent>|0|nothing is slung while the refinery holds it" \
          "gctk bead arm#1|after the write that reopens it|the refinery|open test TestX fails <absent>|0|nothing is slung while the refinery holds it" \
          "gc bd update#2|after the arm|the refinery|open test TestX fails $POOL_ROUTE|0|nothing is slung while the refinery holds it" \
          "gc sling#1|after the write that releases it|the pool|open test TestX fails $POOL_ROUTE|0|nothing is slung, which the arm's pour on the order's next pass stands for"; do
  IFS='|' read -r cut where owner state slung said <<< "$at"
  fresh
  branch_with polecat/k k.txt >/dev/null
  work k polecat/k '{"gc.execution_routed_to":"rig-a/gc-toolkit.polecat","gc.session_id":"s-1","gc.session_name":"refinery-1"}' in_progress
  prepared k polecat/k
  STUB_CUT="$cut" run --bead k --reason "test TestX fails"
  eq "$RC $(logged cut)" "137 $cut" "cut off $where: the requeue dies, as a killed session's command does"
  eq "$(who k)" "$owner" "…and $owner moves the bead next"
  eq "$(bstatus k) $(meta k rejection_reason) $(meta k gc.dispatch_when_ready)" "$state" "…as the steps before the cut left it"
  eq "$(logged gc | grep -c '^sling ')" "$slung" "…and $said"
  if [ "$owner" = "the refinery" ]; then
    [ "$(bstatus k)" = in_progress ] || claimed k
    reset_logs
    run --bead k --reason "test TestX fails"
    eq "$RC $(who k)" "0 the pool" "…and the retry of the refinery's next session sends it back"
    eq "$(arms k) $(logged gc | grep -c '^sling ')" "1 1" "…with one arm and one sling"
  else
    eq "$(bassignee k)$(meta k gc.execution_routed_to)$(meta k gc.session_id)" "<absent><absent>" "…unassigned, with its pour stamp and session pins cleared"
  fi
done

echo "# an arm another writer makes once the sling lands is left as that writer made it"
# successor — the fake gc, wrapped so that a sling that lands is followed,
# before the requeue goes on, by the deferred-dispatch order's pass, which
# retires the requeue's arm because Gas City refuses its sling while the run is
# live, and by the run's worker arming the bead again. The pass clears the arm's
# keys, as services/gctk/arm/record declares them, with the note its clear
# leaves (services/gctk/arm/start.go), and the worker's arm is the fake verb's.
successor() {
  mv "$BIN/gc" "$BIN/gc-fake"
  cat > "$BIN/gc" <<'GC'
#!/usr/bin/env bash
"$(dirname "$0")/gc-fake" "$@" || exit
[ "$1" = sling ] || exit 0
keys='["gc.dispatch_when_ready", "gc.dispatch_when_ready_args", "gc.dispatch_when_ready_armed_by",
  "gc.dispatch_when_ready_armed_at", "gc.dispatch_when_ready_reason", "gc.dispatch_when_ready_fail_count"]'
jq --arg id "$SUCCESSOR_BEAD" --argjson k "$keys" \
  --arg n "deferred-dispatch: dispatch record cleared at 2026-11-12T02:05:00Z: gc sling found tk-run working it already, so the arm retires without a second pour" \
  'map(if .id == $id then .metadata |= with_entries(select(.key | IN($k[]) | not)) | .notes = ((.notes // "") + "\n" + $n) else . end)' \
  "$STORE" > "$STORE.n" && mv "$STORE.n" "$STORE"
GC_AGENT=rig-a/gc-toolkit.polecat-1 "$(dirname "$0")/gctk" bead arm "$SUCCESSOR_BEAD" --target "$SUCCESSOR_TARGET" \
  --on "$SUCCESSOR_ON" --reason "$SUCCESSOR_REASON" >/dev/null
GC
  chmod +x "$BIN/gc"
}
# The worker's arm is a validating closer's, with the reason a store-only exit
# gives it, or a re-sling on the requeue's own course, with the reason a run
# declined behind a gate gives it (await-ruling.sh), which no comparison of
# target and formula tells apart from the requeue's arm.
for at in "mol-validate-close|store-only exit: its record finishes it, which mol-validate-close re-checks" \
          "mol-polecat-work|waits on the ruling asked by gate tk-g1 (polecat-blocked)"; do
  IFS='|' read -r on why <<< "$at"
  fresh
  branch_with polecat/n n.txt >/dev/null
  work n polecat/n '{}' in_progress
  prepared n polecat/n
  successor
  SUCCESSOR_BEAD=n SUCCESSOR_TARGET="$POOL_ROUTE" SUCCESSOR_ON="$on" SUCCESSOR_REASON="$why" run --bead n --reason "test fails"
  eq "$RC $(logged gc | grep -c '^sling ')" "0 1" "a requeue whose run is armed again on $on once the sling lands exits 0, slung once"
  eq "$(meta n gc.dispatch_when_ready) $(meta n gc.dispatch_when_ready_args) $(meta n gc.dispatch_when_ready_armed_by)" \
     "$POOL_ROUTE [\"--on\",\"$on\"] rig-a/gc-toolkit.polecat-1" "…and the worker's arm stands"
  eq "$(meta n gc.dispatch_when_ready_reason)" "$why" "…with the reason the worker gave it"
done

echo "# a half-written record goes back the same way, unassigned, with its marker cleared"
fresh
branch_with polecat/h h.txt >/dev/null
work h polecat/h '{"pr_reconcile_pending":"true","existing_pr":"https://github.com/zook/rig/pull/52"}' in_progress
prepared h polecat/h
run --bead h --reason "lint fails"
eq "$RC" 0 "the requeue exits 0"
eq "$(bassignee h)" "" "the half-written bead is left unassigned"
eq "$(bstatus h)" "open" "…and open"
eq "$(meta h pr_reconcile_pending)" "<absent>" "…with its marker cleared, so the landing order reads no PR that waits on it"
has "$(logged gc)" "--if-status=in_progress" "the write is guarded on the status read"
has "$(logged gc)" "--unset-metadata pr_reconcile_pending" "…in the write that reopens it"
eq "$(meta h existing_pr)" "https://github.com/zook/rig/pull/52" "it keeps the PR it may reuse"
hasnt "$(logged gc)" "bd create" "no rework child is filed for it"

echo "# a parked bead, or one sent back to be validated again, goes back with no merge_result"
fresh
branch_with polecat/p p.txt >/dev/null
work p polecat/p '{"merge_result":"blocked","blocked_reason":"refinery-false-completion: no change"}'
prepared p polecat/p
run --bead p --reason "Conflicts with main at 1234567"
eq "$RC" 0 "the requeue of a parked bead exits 0"
eq "$(meta p merge_result) $(meta p blocked_reason)" "<absent> <absent>" "its merge_result and blocked_reason are cleared, so the work gate takes it"
eq "$(bstatus p) $(bassignee p)" "open " "it is open and unassigned"
has "$(logged gc)" "sling --rig rig-a rig-a/gc-toolkit.polecat p --on mol-polecat-work" "it is slung"
branch_with polecat/v v.txt >/dev/null
work v polecat/v '{"merge_result":"pull_request_record_incomplete","pr_state":"revalidation_required","existing_pr":"https://github.com/zook/rig/pull/53"}'
prepared v polecat/v
run --bead v --reason "test TestY fails on the branch"
eq "$RC" 0 "the requeue of a record sent back to be validated again exits 0"
eq "$(meta v merge_result)" "<absent>" "its merge_result is cleared"
eq "$(meta v existing_pr)" "https://github.com/zook/rig/pull/53" "it keeps the PR it may reuse"
hasnt "$(logged gc)" "bd create" "no rework child is filed for either"

echo "# a bead that owns an open PR on the record sends its branch to the review run as an ask"
fresh
branch_with polecat/p p.txt >/dev/null
work p polecat/p '{"merge_result":"pull_request_head_changed","pr_url":"https://github.com/zook/rig/pull/7","existing_pr":"https://github.com/zook/rig/pull/7"}'
prepared p polecat/p
READ=$(git -C "$HOME_DIR/worktrees/p" rev-parse refs/worktree/refinery/polecat/p)
run --bead p --reason "Conflicts with main at abc"
eq "$RC" 0 "the requeue exits 0"
eq "$(kid)" "" "no rework child is filed"
has "$(logged gctk)" "pr record p --pr https://github.com/zook/rig/pull/7 --head $READ --target main --refinery rig-a/gc-toolkit.refinery" "the PR is recorded pending at the head the prep read"
eq "$(bstatus p) $(meta p merge_result) $(meta p pr_head_sha)" "blocked pull_request_pending $READ" "…so the landing order reads the record at that head"
ASK=$(jq -r '[ .[] | select((.title // "") | startswith("Review ask: ")) ][0].id // ""' "$STORE")
[ -n "$ASK" ] && rt_ok "an ask is filed" || rt_bad "an ask is filed"
eq "$(meta "$ASK" branch)" "polecat/p" "…naming the PR's branch"
eq "$(jq -r --arg id "$ASK" '.[] | select(.id == $id) | .description' "$STORE")" "The refinery sent $READ back:
Conflicts with main at abc" "…whose reason opens on a line naming the head, then the refinery's"
ASK_AT=$(grep -n "^review ask p " "$LOGS/gctk.log" | head -n 1 | cut -d: -f1)
RECORD_AT=$(grep -n "^pr record p " "$LOGS/gctk.log" | head -n 1 | cut -d: -f1)
[ -n "$ASK_AT" ] && [ -n "$RECORD_AT" ] && [ "$ASK_AT" -lt "$RECORD_AT" ] \
  && rt_ok "the ask is filed before the PR is recorded pending" || rt_bad "the ask is filed before the PR is recorded pending" "ask at line ${ASK_AT:-none}, record at ${RECORD_AT:-none}"
has "$(cat "$STUB_HOLDS")" "p $ASK" "the bead waits on its ask"
hasnt "$(logged gc)" "sling" "nothing is slung, since the review run is the branch's one writer"
has "$OUT" "takes its ask $ASK" "the requeue names the ask"

echo "# an ask that does not land records nothing, and the bead stays with the refinery"
fresh
branch_with polecat/p p.txt >/dev/null
work p polecat/p '{"merge_result":"pull_request_head_changed","existing_pr":"https://github.com/zook/rig/pull/7"}'
prepared p polecat/p
STUB_ASK_RC=2 run --bead p --reason "test TestX fails"
eq "$RC" 1 "an ask that does not land stops the requeue (exit 1)"
hasnt "$(logged gctk)" "pr record" "the PR is not recorded pending"
hasnt "$(logged scripts)" "human-gate" "no person is asked"
eq "$(bstatus p) $(bassignee p) $(meta p merge_result)" "open rig-a/gc-toolkit.refinery pull_request_head_changed" "the bead stays with the refinery as it was"

echo "# a record that does not land after the ask leaves the ask holding the bead, and asks a person to write it"
fresh
branch_with polecat/p p.txt >/dev/null
work p polecat/p '{"merge_result":"pull_request_head_changed","existing_pr":"https://github.com/zook/rig/pull/7"}'
prepared p polecat/p
READ=$(git -C "$HOME_DIR/worktrees/p" rev-parse refs/worktree/refinery/polecat/p)
STUB_RECORD_RC=2 run --bead p --reason "test TestX fails"
eq "$RC" 1 "a record that does not land stops the requeue (exit 1)"
ASK=$(jq -r '[ .[] | select((.title // "") | startswith("Review ask: ")) ][0].id // ""' "$STORE")
[ -n "$ASK" ] && rt_ok "the ask filed first stands" || rt_bad "the ask filed first stands"
has "$(cat "$STUB_HOLDS")" "p $ASK" "…and holds the bead, so no merge waits only on the record"
eq "$(bstatus p) $(bassignee p) $(meta p merge_result) $(meta p pr_head_sha)" "open rig-a/gc-toolkit.refinery pull_request_head_changed <absent>" "the bead is not recorded pending, so the landing order merges nothing at that head"
has "$(logged scripts)" "human-gate --subject p --key refinery-requeue-failed" "a gate on the bead asks a person"
has "$(logged scripts)" "pr record p --pr https://github.com/zook/rig/pull/7 --head $READ --target main --refinery rig-a/gc-toolkit.refinery" "…naming the record to write by hand"
run --bead p --reason "TestX fails at the second check"
eq "$RC" 0 "the requeue of the same head exits 0"
eq "$(jq '[ .[] | select((.title // "") | startswith("Review ask: ")) ] | length' "$STORE")" "1" "it files no second ask, though its reason differs"
has "$OUT" "ask $ASK, which an earlier requeue of $READ filed, is open" "…and names the ask it found"
eq "$(bstatus p) $(meta p merge_result) $(meta p pr_head_sha)" "blocked pull_request_pending $READ" "the PR is recorded pending at that head"
has "$OUT" "takes its ask $ASK" "…and the run takes the first ask"

echo "# a record the bead's guard refuses leaves the bead as it stands, with the ask holding its merge"
fresh
branch_with polecat/p p.txt >/dev/null
work p polecat/p '{"merge_result":"pull_request_head_changed","existing_pr":"https://github.com/zook/rig/pull/7"}'
prepared p polecat/p
STUB_RECORD_RC=3 run --bead p --reason "test TestX fails"
eq "$RC" 3 "a record the bead's guard refuses exits 3"
has "$OUT" "changed after it was read" "it says the bead moved"
ASK=$(jq -r '[ .[] | select((.title // "") | startswith("Review ask: ")) ][0].id // ""' "$STORE")
[ -n "$ASK" ] && rt_ok "the ask filed first stands" || rt_bad "the ask filed first stands"
has "$(cat "$STUB_HOLDS")" "p $ASK" "…and holds the bead"
eq "$(bstatus p) $(bassignee p) $(meta p merge_result)" "open rig-a/gc-toolkit.refinery pull_request_head_changed" "the bead is left as it stands"
hasnt "$(logged scripts)" "human-gate" "no person is asked"

echo "# a rework child handed back goes back itself, and its anchor is untouched"
fresh
branch_with polecat/an an.txt >/dev/null
put '{"id":"an","title":"Anchor","status":"open","assignee":"","issue_type":"task","notes":"","metadata":{"branch":"polecat/an","merge_result":"pull_request"}}'
work ch polecat/an '{"task_kind":"rework","anchor_bead":"an"}'
prepared ch polecat/an
run --bead ch --reason "test fails"
eq "$RC" 0 "the requeue exits 0"
eq "$(bassignee ch) $(meta ch rejection_reason)" " test fails" "the child goes back unassigned with the reason"
eq "$(meta an merge_result) $(bnotes an)" "pull_request " "the anchor is untouched"
hasnt "$(logged gc)" "bd create" "no new child is filed"

echo "# a write whose guard no longer holds writes nothing"
fresh
branch_with polecat/g g.txt >/dev/null
work g polecat/g
prepared g polecat/g
STUB_GUARD_FAIL=1 run --bead g --reason "test fails"
eq "$RC" 3 "a bead that moved after its read exits 3"
has "$OUT" "changed after it was read" "it says the bead moved"
eq "$(meta g rejection_reason)" "<absent>" "nothing is written"
hasnt "$(logged gctk)" "bead arm" "nothing is armed"
hasnt "$(logged gc)" "sling" "nothing is slung"
fresh
branch_with polecat/g g.txt >/dev/null
work g polecat/g
prepared g polecat/g
STUB_UPDATE_FAIL=1 run --bead g --reason "test fails"
eq "$RC" 1 "a write the store fails stops (exit 1)"
has "$OUT" "a failure of the store rather than a change to g" "it names the store, not a move of the bead"
hasnt "$OUT" "changed after it was read" "…and never says the bead moved"
eq "$(bassignee g) $(meta g rejection_reason)" "rig-a/gc-toolkit.refinery <absent>" "the bead stays with the refinery, unwritten"
hasnt "$(logged gctk)" "bead arm" "nothing is armed"
hasnt "$(logged gc)" "sling" "nothing is slung"

echo "# a release whose guard no longer holds, or that the store fails, leaves the bead armed and the refinery's"
fresh
branch_with polecat/g g.txt >/dev/null
work g polecat/g '{}' in_progress
prepared g polecat/g
STUB_GUARD_FAIL=2 run --bead g --reason "test fails"
eq "$RC" 3 "a bead that moved after it was armed exits 3"
has "$OUT" "changed after it was armed" "it says the bead moved after the arm"
eq "$(bassignee g) $(meta g gc.dispatch_when_ready)" "rig-a/gc-toolkit.refinery $POOL_ROUTE" "the arm stays, on a bead the release did not reach"
hasnt "$(logged gc)" "sling" "nothing is slung"
fresh
branch_with polecat/g g.txt >/dev/null
work g polecat/g '{}' in_progress
prepared g polecat/g
STUB_UPDATE_FAIL=2 run --bead g --reason "test fails"
eq "$RC" 1 "a release the store fails stops (exit 1)"
has "$OUT" "a failure of the store rather than a change to g, which is armed for $POOL_ROUTE" "it names the store, and the arm that stands"
eq "$(who g) $(meta g gc.dispatch_when_ready)" "the refinery $POOL_ROUTE" "the refinery holds the armed bead, so its next session retries"
hasnt "$(logged gc)" "sling" "nothing is slung"

echo "# an arm that does not land leaves the bead with the refinery, unreleased, behind a gate"
fresh
branch_with polecat/s s.txt >/dev/null
work s polecat/s '{}' in_progress
prepared s polecat/s
STUB_ARM_RC=1 run --bead s --reason "test fails"
eq "$RC" 1 "an arm the store fails stops (exit 1)"
eq "$(who s) $(bstatus s) $(meta s rejection_reason) $(meta s gc.dispatch_when_ready)" "the refinery open test fails <absent>" "the bead stays the refinery's, reopened and unarmed"
eq "$(update 2)" "" "no write releases it"
hasnt "$(logged gc)" "sling" "nothing is slung"
has "$(logged scripts)" "human-gate --subject s --key refinery-requeue-failed" "a refinery-requeue-failed gate holds it"
has "$(logged scripts)" "could not read s: the store did not answer" "…naming what refused the arm"
fresh
branch_with polecat/s s.txt >/dev/null
work s polecat/s '{"gc.dispatch_when_ready":"rig-a/gc-toolkit.other","gc.dispatch_when_ready_args":"[\"--on\",\"mol-polecat-work\"]"}' in_progress
prepared s polecat/s
run --bead s --reason "test fails"
eq "$RC $(who s)" "1 the refinery" "an arm the verb refuses, as for a bead armed elsewhere, leaves the bead the refinery's (exit 1)"
has "$(logged scripts)" "s is already armed for rig-a/gc-toolkit.other on mol-polecat-work" "…and the gate names the refusal"
hasnt "$(logged gc)" "sling" "nothing is slung"

echo "# a sling that fails leaves the arm to pour the bead"
fresh
branch_with polecat/s s.txt >/dev/null
work s polecat/s '{}' in_progress
prepared s polecat/s
STUB_SLING_RC=1 run --bead s --reason "test fails"
eq "$RC" 0 "a bead armed for the pool counts as sent back"
eq "$(who s)" "the pool" "it is open, unassigned and armed for the pool"
has "$OUT" "gc sling exited 1, so its arm for $POOL_ROUTE pours it" "it says the arm pours it"
hasnt "$(logged scripts)" "human-gate" "no person is asked"

echo "# a bead whose branch the refinery's tree does not hold gets no write"
fresh
branch_with polecat/w w.txt >/dev/null
branch_with polecat/v v.txt >/dev/null
work w polecat/w
work v polecat/v
prepared v polecat/v
run --bead w --reason "test fails"
eq "$RC" 1 "a bead this iteration did not prepare is refused"
eq "$(meta w rejection_reason) $(bassignee w)" "<absent> rig-a/gc-toolkit.refinery" "nothing is written on it"
run --bead w
eq "$RC" 2 "no reason is usage"

echo
echo "refinery-requeue: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
