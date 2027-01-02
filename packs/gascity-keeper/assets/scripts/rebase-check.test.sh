#!/usr/bin/env bash
# Hermetic test for rebase-check.sh, the exit condition of the `rebase` check
# loop in mol-upstream-gc-rebase.
#
# This script decides whether a rebase is finished and safe to install/push, so
# every wrong PASS asks the operator to force-push an unverified history onto
# the fork's main branch and every wrong FAIL burns an iteration. The cases below pin both
# directions, with particular attention to the two ways a stale stamp could
# certify the wrong tree:
#
#   - check_passed_sha left over from an earlier HEAD (gate ran, then more
#     commits landed), and
#   - a `git rebase --abort` that returns HEAD to the pre-rebase tip, which an
#     old check_passed_sha stamped on that same tip would otherwise match.
#
# The second half pins the exhaustion handback: on the LAST failing attempt the
# script reassigns the work bead to the requesting keeper with
# `aborted_at=rebase-loop-exhausted`, because nothing else runs after the control
# bead closes `gc.outcome=fail`. Both directions matter — a handback one attempt
# early tells the operator a healthy loop failed, and a missing one strands the
# rebase with no pending item anywhere.
#
# The last section pins the per-iteration timing record, the only measurement of
# what a cycle of this loop costs: it must land on every attempt, key on the
# attempt so a retried exec records once, refuse an array it cannot read back,
# and never move the verdict.
#
# EXECUTES the real shipped script against stub `bd` / `gc` binaries, the
# run-lib.sh stub (the run of the root each case names), and a real temporary
# git repo. No live city, Dolt, network, or worktrees.
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SCRIPT="$HERE/rebase-check.sh"
RUN_LIB_STUB="$(cd "$HERE/../../../../assets/scripts" && pwd)/run-lib.stub.sh"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-rebase-check-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT
# Host signing of commits and tags must not make this suite need a signing agent.
export GIT_CONFIG_COUNT=2 GIT_CONFIG_KEY_0=commit.gpgsign GIT_CONFIG_VALUE_0=false \
  GIT_CONFIG_KEY_1=tag.gpgsign GIT_CONFIG_VALUE_1=false

# shellcheck source=../../../../assets/scripts/test-harness.sh
. "$HERE/../../../../assets/scripts/test-harness.sh"   # its assertions only
PASS=0; FAIL=0

[ -f "$SCRIPT" ] || { echo "missing $SCRIPT" >&2; exit 1; }

# --- stubs -------------------------------------------------------------------
# Both stubs read $TMP/state.env, so each case can vary the bead metadata the
# script sees without re-writing the stubs.
mkdir -p "$TMP/bin"

{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/bin/bd" <<'BD'
# bd show <id> --json | bd list … --json | bd update <id> …
. "$STATE"
case "$1" in
show)
  case "$2" in
  "$ROOT_ID")
    printf '[{"id":"%s","metadata":{"gc.kind":"workflow"' "$ROOT_ID"
    [ -n "$MD_ROOT_ISSUE" ] && printf ',"gc.var.issue":"%s"' "$MD_ROOT_ISSUE"
    printf '}}]'
    ;;
  "$ISSUE_ID")
    printf '[{"id":"%s","metadata":{' "$ISSUE_ID"
    sep=""
    [ -n "$MD_WORK_DIR" ]   && { printf '%s"work_dir":"%s"' "$sep" "$MD_WORK_DIR"; sep=","; }
    [ -n "$MD_ONTO" ]       && { printf '%s"rebase_onto_sha":"%s"' "$sep" "$MD_ONTO"; sep=","; }
    [ -n "$MD_GATE" ]       && { printf '%s"check_passed_sha":"%s"' "$sep" "$MD_GATE"; sep=","; }
    [ -n "$MD_KEEPER" ]     && { printf '%s"requesting_keeper":"%s"' "$sep" "$MD_KEEPER"; sep=","; }
    [ -n "$MD_NOTIFY" ]     && { printf '%s"notify_recipient":"%s"' "$sep" "$MD_NOTIFY"; sep=","; }
    [ -n "$MD_ABORTED_AT" ] && { printf '%s"aborted_at":"%s"' "$sep" "$MD_ABORTED_AT"; sep=","; }
    [ -n "$MD_BACKUP" ]     && { printf '%s"backup_ref":"%s"' "$sep" "$MD_BACKUP"; sep=","; }
    # iteration_timings as the checker writes it: a JSON array inside a string.
    # MD_TIMINGS is a count of already-recorded attempts (1..N), built here so
    # the escaping survives the state file. MD_TIMINGS_RAW overrides it with a
    # literal, which is how the "unreadable array" case is set up.
    if [ -n "$MD_TIMINGS_RAW" ]; then
      printf '%s"iteration_timings":"%s"' "$sep" "$MD_TIMINGS_RAW"; sep=","
    elif [ -n "$MD_TIMINGS" ]; then
      printf '%s"iteration_timings":"[' "$sep"; sep=","
      i=1
      while [ "$i" -le "$MD_TIMINGS" ]; do
        [ "$i" -gt 1 ] && printf ','
        printf '{\\"attempt\\":%s,\\"verdict\\":\\"incomplete\\"}' "$i"
        i=$((i + 1))
      done
      printf ']"'
    fi
    # conflict_questions as the formula writes it: a JSON array inside a string.
    # MD_QUESTIONS is a count; the entries are built here so the escaping
    # survives the state file instead of being mangled on the way in.
    if [ -n "$MD_QUESTIONS" ]; then
      printf '%s"conflict_questions":"[' "$sep"; sep=","
      i=1
      while [ "$i" -le "$MD_QUESTIONS" ]; do
        [ "$i" -gt 1 ] && printf ','
        printf '{\\"commit_sha\\":\\"sha%s\\"}' "$i"
        i=$((i + 1))
      done
      printf ']"'
    fi
    printf '}}]'
    ;;
  *)
    # An iteration bead: the root pointer for the GC_WISP_ID fallback, the
    # gc.control_for lineage the budget lookup joins the control bead on, and
    # the lifecycle timestamps the timing record decomposes a cycle from.
    printf '[{"id":"%s"' "$2"
    [ -n "$IT_CREATED" ] && printf ',"created_at":"%s"' "$IT_CREATED"
    [ -n "$IT_STARTED" ] && printf ',"started_at":"%s"' "$IT_STARTED"
    [ -n "$IT_CLOSED" ]  && printf ',"closed_at":"%s"' "$IT_CLOSED"
    printf ',"metadata":{"gc.root_bead_id":"%s","gc.control_for":"rebase"' "$ROOT_ID"
    [ -n "$MD_SUBJECT_MAX" ] && printf ',"gc.max_attempts":"%s"' "$MD_SUBJECT_MAX"
    [ -n "$IT_CLAIMED" ]    && printf ',"gc.claimed_at":"%s"' "$IT_CLAIMED"
    [ -n "$IT_SESSION" ]    && printf ',"gc.session_name":"%s"' "$IT_SESSION"
    [ -n "$IT_SESSION_ID" ] && printf ',"gc.session_id":"%s"' "$IT_SESSION_ID"
    printf '}}]'
    ;;
  esac
  ;;
list)
  # The ralph control-bead lookup (gc.root_bead_id + gc.kind=ralph).
  if [ -n "$MD_MAX_ATTEMPTS" ]; then
    printf '[{"id":"control-1","metadata":{"gc.kind":"ralph","gc.step_id":"rebase","gc.max_attempts":"%s"}}]' "$MD_MAX_ATTEMPTS"
  else
    printf '[]'
  fi
  ;;
update)
  [ "$UPDATE_FAILS" = "1" ] && { echo "stub: write refused" >&2; exit 1; }
  printf 'bd update %s\n' "$*" >> "$CALLS"
  ;;
*)
  exit 1
  ;;
esac
BD

{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/bin/gc" <<'GC'
# gc session nudge <target> <message>
#
# GC_COLD=1 models the ralph condition env with a cold import cache: every gc
# invocation dies on the import closure before doing any work. The checker must
# still reach a correct verdict, so no bead resolution may depend on gc.
. "$STATE"
if [ "$GC_COLD" = "1" ]; then
  printf 'gc %s\n' "$1" >> "$CALLS"
  echo "city import compound-engineering ... locked but not cached at /nonexistent; run 'gc import install'" >&2
  exit 1
fi
if [ "$1" = "convoy" ]; then
  # Resolution must be bd-only (tk-9l9ka). Record the call so a regression that
  # reintroduces the dependency is visible, and fail the way a cold cache would.
  printf 'gc convoy %s\n' "$2" >> "$CALLS"
  echo "stub: rebase-check.sh must not shell out to gc convoy" >&2
  exit 1
fi
if [ "$1" = "session" ] && [ "$2" = "nudge" ]; then
  printf 'gc session nudge %s\n' "$3" >> "$CALLS"
  exit 0
fi
exit 0
GC

chmod +x "$TMP/bin/bd" "$TMP/bin/gc"
export PATH="$TMP/bin:$PATH"
export STATE="$TMP/state.env"
# Every write the script attempts lands here, one line per call, so a case can
# assert on the handback without a live store.
export CALLS="$TMP/calls.log"

# --- fixture repo ------------------------------------------------------------
# UPSTREAM_SHA is the tip the rebase targets; HEAD carries one replayed commit
# on top of it. DIVERGENT_SHA models a commit that is NOT an ancestor of HEAD.
WT="$TMP/worktree"
mkdir -p "$WT"
git -C "$WT" init -q
git -C "$WT" config user.email t@example.com
git -C "$WT" config user.name  Test
echo base > "$WT/f"; git -C "$WT" add f; git -C "$WT" commit -qm base
UPSTREAM_SHA=$(git -C "$WT" rev-parse HEAD)
git -C "$WT" checkout -q -b divergent
echo other > "$WT/g"; git -C "$WT" add g; git -C "$WT" commit -qm divergent
DIVERGENT_SHA=$(git -C "$WT" rev-parse HEAD)
git -C "$WT" checkout -q master 2>/dev/null || git -C "$WT" checkout -q main
echo kept > "$WT/f"; git -C "$WT" add f; git -C "$WT" commit -qm "kept commit"
HEAD_SHA=$(git -C "$WT" rev-parse HEAD)

write_state() {
  # MD_ROOT_ISSUE defaults to the convoy's member, mirroring a real molecule
  # root (verified on gc-wjkmo: gc.var.issue == the single member gc-c05nr).
  local issue_id="${ISSUE_ID-gc-issue}"
  # The run of the root, as run-lib.sh would name it: by default it works the
  # case's issue, and RUN_BEAD="" is a run that names no bead.
  jq -nc --arg root "${ROOT_ID-wisp-1}" --arg bead "${RUN_BEAD-$issue_id}" \
    '[{root: $root, convoy: "convoy-1", bead: $bead, formula: "mol-upstream-gc-rebase", live: true}]' > "$TMP/runs.json"
  cat > "$STATE" <<EOF
ROOT_ID="${ROOT_ID-wisp-1}"
ISSUE_ID="$issue_id"
MD_ROOT_ISSUE="${MD_ROOT_ISSUE-$issue_id}"
GC_COLD="${GC_COLD-0}"
MD_WORK_DIR="${MD_WORK_DIR-$WT}"
MD_ONTO="${MD_ONTO-$UPSTREAM_SHA}"
MD_GATE="${MD_GATE-$HEAD_SHA}"
MD_KEEPER="${MD_KEEPER-gascity/gascity-keeper.keeper}"
MD_NOTIFY="${MD_NOTIFY-human}"
MD_ABORTED_AT="${MD_ABORTED_AT-}"
MD_BACKUP="${MD_BACKUP-refs/backup/pre-rebase-gc-issue}"
MD_QUESTIONS="${MD_QUESTIONS-}"
MD_TIMINGS="${MD_TIMINGS-}"
MD_TIMINGS_RAW="${MD_TIMINGS_RAW-}"
MD_MAX_ATTEMPTS="${MD_MAX_ATTEMPTS-25}"
MD_SUBJECT_MAX="${MD_SUBJECT_MAX-}"
IT_CREATED="${IT_CREATED-2026-07-22T19:00:00Z}"
IT_STARTED="${IT_STARTED-2026-07-22T19:03:00Z}"
IT_CLAIMED="${IT_CLAIMED-}"
IT_CLOSED="${IT_CLOSED-2026-07-22T19:11:00Z}"
IT_SESSION="${IT_SESSION-gascity--gascity__polecat-1-pool}"
IT_SESSION_ID="${IT_SESSION_ID-hq-iter1}"
UPDATE_FAILS="${UPDATE_FAILS-0}"
EOF
}

# Run the script in a cwd that is deliberately NOT the fixture worktree: the
# script must resolve the worktree from bead metadata, never from cwd.
# GC_ITERATION is the attempt the runtime is on; default 1 keeps the gate cases
# far from the budget so they never trip the handback.
run_case() {
  local desc="$1" want="$2"
  : > "$CALLS"
  ( cd "$TMP" && GC_WISP_ID="${ROOT_ID-wisp-1}" GC_BEAD_ID=iter-1 \
      GC_RUN_LIB="$RUN_LIB_STUB" RUN_LIB_STUB_RUNS="$TMP/runs.json" \
      RUN_LIB_STUB_FAIL="${RUN_FAILS:+subject}" \
      GC_ITERATION="${ITERATION-1}" bash "$SCRIPT" ) >"$TMP/out" 2>&1
  local got=$?
  if [ "$got" = "$want" ]; then
    ok "$desc (exit $got)"
  else
    bad "$desc (got exit $got, want $want)"
    sed 's/^/       /' "$TMP/out"
  fi
}

# Assertions over the writes the last run_case attempted.
assert_call() {
  if contains "$(cat "$CALLS" 2>/dev/null)" "$2"; then ok "$1"; else
    bad "$1"; sed 's/^/       /' "$CALLS" 2>/dev/null
  fi
}
refute_call() {
  if contains "$(cat "$CALLS" 2>/dev/null)" "$2"; then
    bad "$1"; sed 's/^/       /' "$CALLS"
  else ok "$1"; fi
}

# Assertions over what the last run_case said on stderr.
assert_out() {
  if contains "$(cat "$TMP/out" 2>/dev/null)" "$2"; then ok "$1"; else
    bad "$1"; sed 's/^/       /' "$TMP/out" 2>/dev/null
  fi
}

reset_env() {
  unset ROOT_ID RUN_BEAD RUN_FAILS ISSUE_ID MD_WORK_DIR MD_ONTO MD_GATE
  unset MD_KEEPER MD_NOTIFY MD_ABORTED_AT MD_BACKUP MD_MAX_ATTEMPTS MD_SUBJECT_MAX MD_QUESTIONS
  unset MD_TIMINGS MD_TIMINGS_RAW IT_CREATED IT_STARTED IT_CLAIMED IT_CLOSED IT_SESSION IT_SESSION_ID
  unset UPDATE_FAILS ITERATION MD_ROOT_ISSUE GC_COLD
}

# --- 1. happy path -----------------------------------------------------------
reset_env; write_state
run_case "PASS when rebase is done, tree clean, and gate green at HEAD" 0

# --- 2. rebase still in progress --------------------------------------------
reset_env; write_state
mkdir -p "$WT/.git/rebase-merge"
run_case "FAIL while a rebase is in progress (rebase-merge)" 1
rmdir "$WT/.git/rebase-merge"

reset_env; write_state
mkdir -p "$WT/.git/rebase-apply"
run_case "FAIL while a rebase is in progress (rebase-apply)" 1
rmdir "$WT/.git/rebase-apply"

# --- 3. dirty worktree -------------------------------------------------------
reset_env; write_state
echo dirty >> "$WT/f"
run_case "FAIL when the worktree has uncommitted changes" 1
git -C "$WT" checkout -q -- f

# --- 4. gate not yet run -----------------------------------------------------
reset_env; MD_GATE=""; write_state
run_case "FAIL when no check_passed_sha is recorded" 1

# --- 5. stale gate stamp -----------------------------------------------------
reset_env; MD_GATE="$UPSTREAM_SHA"; write_state
run_case "FAIL when check_passed_sha is stale (gate ran at an older HEAD)" 1

# --- 6. the abort trap -------------------------------------------------------
# HEAD back at the pre-rebase tip with a matching stamp from an earlier run:
# the ancestry check is the only thing standing between this and a wrong PASS.
reset_env; MD_ONTO="$DIVERGENT_SHA"; MD_GATE="$HEAD_SHA"; write_state
run_case "FAIL when HEAD is not descended from rebase_onto_sha" 1

# --- 7. missing loop state ---------------------------------------------------
reset_env; MD_ONTO=""; write_state
run_case "FAIL when rebase_onto_sha was never stamped" 1

reset_env; MD_WORK_DIR=""; write_state
run_case "FAIL when the work bead has no work_dir" 1

reset_env; MD_WORK_DIR="$TMP/does-not-exist"; write_state
run_case "FAIL when the recorded work_dir is missing from disk" 1

reset_env; MD_WORK_DIR="$TMP"; write_state
run_case "FAIL when the recorded work_dir is not a git worktree" 1

# run-lib.sh names no bead for a run whose convoy tracks no bead.
reset_env; RUN_BEAD=""; write_state
run_case "FAIL when the run names no bead, as for a convoy with no tracked member" 1
assert_out "names the run it could not use" "works no single bead"

# A convoy that gained a second member is just as malformed as an empty one:
# there is then no single work bead whose gate this script could certify, and
# run-lib.sh names none.
reset_env; RUN_BEAD=""; write_state
run_case "FAIL when the run names no bead, as for a convoy with more than one tracked member" 1

# --- 8. HEAD exactly at the upstream tip (empty kept set) --------------------
# A rebase that drops every divergent commit is legitimate: --is-ancestor is
# true for equal commits, so this must PASS rather than look like an abort.
git -C "$WT" checkout -q -B empty-kept "$UPSTREAM_SHA"
reset_env; MD_GATE="$UPSTREAM_SHA"; write_state
run_case "PASS when every commit was dropped and HEAD equals the upstream tip" 0

# --- 9. exhaustion handback --------------------------------------------------
# Back to the normal fixture (one kept commit on top of the upstream tip).
git -C "$WT" checkout -q -B kept "$HEAD_SHA"

# The last attempt fails: nothing runs after this, so the script itself has to
# put the work bead on the keeper's hook.
reset_env; MD_GATE=""; ITERATION=25; write_state
run_case "FAIL on the last attempt (gate never went green)" 1
assert_call "last attempt stamps aborted_at=rebase-loop-exhausted" "aborted_at=rebase-loop-exhausted"
assert_call "last attempt reassigns the work bead to the requesting keeper" "--assignee gascity/gascity-keeper.keeper"
assert_call "last attempt records the attempt count" "rebase_loop_attempts=25"
assert_call "last attempt nudges the keeper" "gc session nudge gascity/gascity-keeper.keeper"

# One attempt earlier the loop is healthy — a handback here would report a
# failure the operator does not have.
reset_env; MD_GATE=""; ITERATION=24; write_state
run_case "FAIL with budget left (attempt 24 of 25)" 1
refute_call "no handback while the loop still has attempts" "aborted_at="

# A green gate on the last attempt is a pass, not an exhaustion. The timing
# record is the only write a passing attempt makes.
reset_env; ITERATION=25; write_state
run_case "PASS on the last attempt when the gate is green" 0
refute_call "a passing last attempt hands nothing back" "aborted_at="
refute_call "a passing last attempt reassigns nobody" "--assignee"

# Idempotent: a retried exec of the same attempt (or an earlier abort path) must
# not append a second handback or overwrite the first reason.
reset_env; MD_GATE=""; MD_ABORTED_AT="install"; ITERATION=25; write_state
run_case "FAIL on the last attempt when aborted_at is already set" 1
refute_call "an existing aborted_at is left alone" "aborted_at="

# No keeper stamped at dispatch: fall back to notify_recipient, the same
# fallback the install/push aborts use.
reset_env; MD_GATE=""; MD_KEEPER=""; ITERATION=25; write_state
run_case "FAIL on the last attempt with no requesting_keeper" 1
assert_call "handback falls back to notify_recipient" "--assignee human"

# Neither stamped: still record the abort durably, just with no one to route to.
reset_env; MD_GATE=""; MD_KEEPER=""; MD_NOTIFY=""; ITERATION=25; write_state
run_case "FAIL on the last attempt with no keeper and no notify_recipient" 1
assert_call "handback still stamps aborted_at with no route" "aborted_at=rebase-loop-exhausted"
refute_call "handback assigns nobody when no route is known" "--assignee"
refute_call "handback nudges nobody when no route is known" "session nudge"

# An unresolvable budget must not be guessed: no control bead, no handback.
reset_env; MD_GATE=""; MD_MAX_ATTEMPTS=""; ITERATION=25; write_state
run_case "FAIL when the budget cannot be resolved" 1
refute_call "an unknown budget never triggers a handback" "aborted_at="

# GC_BEAD_ID can be the control bead itself (no subject); the budget is then
# already on the bead the script was handed.
reset_env; MD_GATE=""; MD_MAX_ATTEMPTS=""; MD_SUBJECT_MAX=25; ITERATION=25; write_state
run_case "FAIL on the last attempt with the budget on the subject bead" 1
assert_call "budget read from the subject bead still hands back" "aborted_at=rebase-loop-exhausted"

# The operator's first question is "what was it stuck on" — the note carries the
# count of recorded conflict questions, read out of the JSON-in-a-string field.
reset_env; MD_GATE=""; ITERATION=25; MD_QUESTIONS=2; write_state
run_case "FAIL on the last attempt with conflict questions recorded" 1
assert_call "handback note counts the recorded conflict questions" "Recorded conflict questions: 2"
assert_call "handback note points at the worktree and backup ref" "refs/backup/pre-rebase-gc-issue"

# A refused write must not turn a FAIL into a PASS.
reset_env; MD_GATE=""; UPDATE_FAILS=1; ITERATION=25; write_state
run_case "FAIL is preserved when the handback write is refused" 1

# Failing before the work bead is resolved leaves nothing to stamp — the loop
# still reports FAIL rather than erroring out mid-handback.
reset_env; RUN_BEAD=""; ITERATION=25; write_state
run_case "FAIL on the last attempt before the work bead resolves" 1
refute_call "no handback without a resolved work bead" "bd update"

# --- 10. bd-only work-bead resolution (tk-9l9ka) -----------------------------
# The regression this section guards: resolution used to go through
# `gc convoy status`, which loads the city import closure. With any import cold
# in the condition env that call dies, the work bead came back empty, and the
# script failed here on every iteration — blind to an already-green gate, and
# with the exhaustion handback suppressed because it is gated on a resolved
# work bead. Nothing about deciding "is this rebase done" needs gc.

# The headline case: a green gate must still be certified when gc is unusable.
reset_env; GC_COLD=1; write_state
run_case "PASS with a green gate when every gc call dies on a cold import cache" 0
refute_call "resolution never shells out to gc convoy" "gc convoy"

# The same env must still produce correct FAILs, not just correct PASSes — a
# checker that ignored gc by always passing would satisfy the case above.
reset_env; GC_COLD=1; MD_GATE="$UPSTREAM_SHA"; write_state
run_case "FAIL on a stale gate stamp with a cold import cache" 1

# The bug's worst consequence: an exhausted loop that stranded the rebase with
# no aborted_at and nothing on anyone's hook. The handback needs the work bead,
# so it only works once resolution stops depending on gc.
reset_env; GC_COLD=1; MD_GATE=""; ITERATION=25; write_state
run_case "FAIL on the last attempt with a cold import cache" 1
assert_call "exhaustion handback still fires when gc is unusable" "aborted_at=rebase-loop-exhausted"
assert_call "cold-cache handback still routes to the keeper" "--assignee gascity/gascity-keeper.keeper"

# Fallback: a run that cannot be read (bd hiccup, not a malformed convoy) falls
# back to the work bead id the root carries.
reset_env; RUN_FAILS=1; write_state
run_case "PASS via the root's gc.var.issue when the run is unreadable" 0
assert_out "warns that membership went unverified" "membership unverified"

reset_env; RUN_FAILS=1; MD_ROOT_ISSUE=""; write_state
run_case "FAIL when the run is unreadable and the root has no gc.var.issue" 1

# Cross-check: two readable sources that disagree mean the molecule is wired
# wrong. Certifying a gate against the wrong bead is the false pass this whole
# script exists to prevent, so run-lib.sh names no bead and the check refuses
# rather than pick a side.
reset_env; MD_ROOT_ISSUE="gc-some-other-bead"; RUN_BEAD=""; write_state
run_case "FAIL when the root's gc.var.issue disagrees with convoy membership" 1

# A root with no gc.var.issue at all (older molecule) still resolves from
# membership alone.
reset_env; MD_ROOT_ISSUE=""; write_state
run_case "PASS from convoy membership alone when the root has no gc.var.issue" 0

# --- 11. per-iteration timing (tk-mt20vx) ------------------------------------
# What one cycle of this loop costs cannot be read from the condition env: the
# ralph path leaves GC_ITERATION_DURATION_MS at its zero value, so this script
# is the only place a cycle can be timed. Both directions matter — an unrecorded
# rebase is one nobody can cost, and an array that grows on every exec is the
# shape that made an earlier audit field unreadable.

reset_env; ITERATION=3; write_state
run_case "PASS records the iteration timing" 0
assert_call "the entry carries the attempt"          '"attempt":3'
assert_call "the entry names the iteration bead"     '"iteration_bead":"iter-1"'
assert_call "the entry carries when it was minted"   '"appended_at":"2026-07-22T19:00:00Z"'
assert_call "the entry carries when work began"      '"started_at":"2026-07-22T19:03:00Z"'
assert_call "the entry carries when work ended"      '"closed_at":"2026-07-22T19:11:00Z"'
assert_call "the entry carries when the check ran"   '"checked_at":"20'
assert_call "the entry names the session"            '"session":"gascity--gascity__polecat-1-pool"'
assert_call "the entry names the session id"         '"session_id":"hq-iter1"'
assert_call "a green gate records verdict=pass"      '"verdict":"pass"'

# Repeated "error" is a wedged loop; repeated "incomplete" is a loop making
# progress. Collapsing the two would hide the difference the timings exist to
# show, so each exit path records its own verdict and its reason.
reset_env; ITERATION=3; MD_GATE=""; write_state
run_case "FAIL records the iteration timing" 1
assert_call "an unfinished iteration records verdict=incomplete" '"verdict":"incomplete"'
assert_call "the entry carries the verdict's reason" 'no metadata.check_passed_sha recorded'

reset_env; ITERATION=3; MD_ONTO=""; write_state
run_case "an internal failure still records the timing" 1
assert_call "a checker that could not decide records verdict=error" '"verdict":"error"'

# Append, not replace: without the earlier attempts the array cannot say what a
# cycle cost, which is the only reason to keep it.
reset_env; ITERATION=3; MD_TIMINGS=2; write_state
run_case "PASS with two attempts already recorded" 0
assert_call "the earlier attempts survive" '{"attempt":1,"verdict":"incomplete"}'
assert_call "the new attempt is appended"  '"attempt":3'

# Keyed on the attempt: a retried exec of one attempt records once.
reset_env; ITERATION=2; MD_TIMINGS=2; write_state
run_case "PASS on an attempt that is already recorded" 0
refute_call "a retried exec of the same attempt records once" "iteration_timings="

# A field that does not read back as an array is not appended to blind — a
# measurement must not be what corrupts the bead it measures.
reset_env; ITERATION=3; MD_TIMINGS_RAW="not-an-array"; write_state
run_case "PASS with an unreadable timings array" 0
refute_call "an unreadable array is left alone" "iteration_timings="
assert_out "an unreadable array is reported out loud" "metadata.iteration_timings on gc-issue is unreadable"

# The verdict is the product; the measurement is a side effect. A refused write
# must move neither direction.
reset_env; ITERATION=3; UPDATE_FAILS=1; write_state
run_case "PASS is preserved when the timing write is refused" 0

reset_env; ITERATION=3; MD_GATE=""; UPDATE_FAILS=1; write_state
run_case "FAIL is preserved when the timing write is refused" 1

# An unobserved span must not read as a zero-length one: a field whose source is
# absent is omitted rather than defaulted.
reset_env; ITERATION=3; IT_CREATED=""; IT_STARTED=""; IT_CLOSED=""; IT_SESSION=""; IT_SESSION_ID=""
write_state
run_case "PASS with an iteration bead carrying no timestamps" 0
refute_call "an unobserved start is omitted, not zeroed" '"started_at"'
refute_call "an unobserved close is omitted, not zeroed" '"closed_at"'
assert_call "the attempt is still recorded" '"attempt":3'

# A bead that never went through the in_progress transition still carries the
# claim stamp, which is the same moment.
reset_env; ITERATION=3; IT_STARTED=""; IT_CLAIMED="2026-07-22T19:04:00Z"; write_state
run_case "PASS with the claim stamp standing in for started_at" 0
assert_call "started_at falls back to gc.claimed_at" '"started_at":"2026-07-22T19:04:00Z"'

# The measurement has to survive the same minimal env the verdict does; the
# iterations most worth costing are the ones where the city is least healthy.
reset_env; ITERATION=3; GC_COLD=1; write_state
run_case "PASS records the timing with a cold import cache" 0
assert_call "timing is recorded when gc is unusable" '"attempt":3'

# Nothing to attach the measurement to: no work bead, no record, no error.
reset_env; ITERATION=3; RUN_BEAD=""; write_state
run_case "FAIL before the work bead resolves" 1
refute_call "no timing without a resolved work bead" "iteration_timings="

# With no override, run-lib.sh is the one in the pack tree above the script.
reset_env; write_state
( cd "$TMP" && unset GC_RUN_LIB; GC_WISP_ID=wisp-1 GC_BEAD_ID=iter-1 GC_ITERATION=1 bash "$SCRIPT" ) >"$TMP/out" 2>&1
if grep -qF "cannot source" "$TMP/out"; then
  bad "with no override the script sources the run-lib.sh above it"; sed 's/^/       /' "$TMP/out"
else
  ok "with no override the script sources the run-lib.sh above it"
fi

echo
echo "passed: $PASS  failed: $FAIL"
[ "$FAIL" -eq 0 ]
