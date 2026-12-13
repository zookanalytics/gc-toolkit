#!/usr/bin/env bash
# Exit condition for the `self-review` check loop in mol-polecat-work.
#
# Exit 0 ("pass" — closes the control bead and releases submit-and-exit) ONLY
# when the tree checked out right now is clean, `gctk rig` holds a passing
# record at its HEAD of the run the step declares for each of the rig's recorded
# checks (test, lint and typecheck), and the work bead notes that setup and
# build, as the step declares them, passed at that HEAD, a fail of any of them
# passing only by the work bead's pre-existing mark for it. For a check the step
# declares no command for, whatever run the iteration made in its place answers.
# Every other state, including any internal error in this script, exits non-zero.
# Fail-closed is deliberate: a false pass hands an unverified diff to the
# refinery, which is the red handoff this loop exists to stop.
#
# Exit: 0 green at HEAD · 1 not yet: a check red or unrecorded at HEAD, a dirty
#       tree, or a run wired wrong, so the next iteration runs, and on the
#       loop's last attempt the loop ends failed · 75 no verdict: a read this
#       script needs did not answer, so Gas City runs it again without spending
#       an attempt.
#
# ## Why a read it could not make exits 75
#
# Gas City grades a non-zero exit other than 75 as the verdict "not yet", which
# spends one of the loop's attempts, each a fresh session, and on the last
# attempt ends the loop failed. A read that did not answer, such as a bead store
# that did not reply, a record store gctk could not read, or a tree git could
# not read, says nothing about the work, so it exits 75 with NO VERDICT on
# stderr. formula-spec-v2.md, section 3.1
# ("Infrastructure outcomes — exit 75"), makes that a run with no verdict: Gas
# City runs this script again on a later pass, for the same iteration, and
# charges the run to an infrastructure budget the control bead counts in
# gc.check_infra_retry instead of to an attempt. That budget spans the whole
# loop, and once it is spent Gas City grades a 75 as a failure.
#
# ## Why this READS the records instead of running the checks
#
# The runtime executes this script inline in the control dispatcher
# (internal/dispatch/ralph.go -> internal/convergence/condition.go), which
# constrains it three ways:
#
#   1. The gate exec is bounded by check.timeout (default 5m). A rig's declared
#      test/build gate can run far longer, so running it here would time out.
#   2. The exec blocks the control dispatcher for its whole duration — a
#      long-running gate here stalls control-bead processing city-wide.
#   3. PATH is the sandboxed condition PATH (bd, gc, dolt, jq plus
#      /usr/local/bin:/usr/bin:/bin) and HOME is redirected to the city root.
#      A language toolchain such as `go` is not guaranteed to be on it, and the
#      build/module caches under the redirected HOME start cold.
#
# So the iteration agent runs the declared checks in its own session — real
# HOME, real toolchain, no dispatcher held open — through `gctk rig`, which runs
# each command itself and records its result against the commit it ran at,
# under the rig clone's git common directory that every worktree of the clone
# shares. This script reads those records at the live HEAD with `gctk rig
# <check> --check`, which runs nothing and calls nothing but git, so it answers
# here, where gc can fail. A record names one commit, so any later commit has
# none until the checks run again, and a record cannot certify a tree the
# command did not run on.
#
# ## Why cwd is not trusted
#
# The runtime sets cwd from inherited work_dir metadata, which need not resolve
# to this molecule's worktree. The worktree is resolved explicitly below from
# the work bead's metadata.work_dir (stamped by workspace-setup), and every git
# call is pinned to it with `git -C`.
#
# ## Why resolution is bd-only
#
# Every bead lookup here goes through `bd`, never `gc` (and `gc bd` is `gc` for
# this purpose). `bd` talks to the bead store directly; `gc` subcommands first
# load the full city config including the pack import closure, which in the
# condition env can be cold — then the `gc` call dies before doing anything
# ("... locked but not cached ...; run 'gc import install'"). A read that dies
# that way dies on every run, so its no-verdict exits would spend the
# infrastructure budget and then the loop's attempts, blind to an already-green
# gate. Keeping resolution on `bd` keeps it working in a minimal env. Each `bd`
# call carries a `# raw-bd:` marker, which the raw-bd-invocation lint reads.
# Whether a pre-existing mark holds a recorded fail is gctk's question (step 5),
# which reads the store through `gc`, as the review loop's condition does
# through `gctk review passed`. Where gc cannot start, that question does not
# answer, so a recorded fail at HEAD is no verdict there.
#
# ## Why this script notes the LAST failing attempt on the work bead
#
# When gc.attempt reaches gc.max_attempts the orchestrator closes the control
# bead gc.outcome=fail and stops, and nothing else touches the work bead. The
# loop asks a person before that, from its last iteration's own session: an
# iteration that finds a check still red on the last attempt declines its run
# through a human gate on the work bead (self-review-exhausted), with the work's
# re-sling armed behind it, as the step says. This script cannot ask, because it
# runs inside the control dispatcher's judgment of the control bead that the
# run's end would close. When the last attempt closed red instead, this script
# is the only thing that runs at that moment, so it appends what it found to the
# work bead's notes. That note is its one write: it routes, assigns and nudges
# nothing. It fires only on a verdict on the budget's last attempt
# (GC_ITERATION >= gc.max_attempts) and only once for a run (a work bead whose
# notes already record this run's exhaustion is left alone). The write is
# best-effort: a note that fails must not change the verdict, which is a FAIL
# either way.
#
# A run that exits 75 spent no attempt, so it writes no note. Once the
# infrastructure budget is spent, Gas City grades the last attempt's 75 as a
# failure and the loop ends with no note on the work bead, because this script
# cannot tell that 75 from one Gas City will run again: the budget's bound is a
# constant in gc's code (maxCheckInfraRetries, internal/dispatch/ralph.go), and
# no bead carries it.

set -uo pipefail

# Resolved as we go; the exhaustion note needs $ISSUE and runs from failure
# paths that can fire before it is set.
ROOT=""
ISSUE=""

note() { printf 'self-review-check: %s\n' "$1" >&2; }

fail() {
	printf 'self-review-check: FAIL: %s\n' "$1" >&2
	note_if_budget_exhausted "$1"
	exit 1
}

# A truthful "not done yet": run another iteration, unless this was the last —
# in which case the exhaustion note is the durable record.
incomplete() {
	note "$1"
	note_if_budget_exhausted "$1"
	exit 1
}

# A read this script needs did not answer: see "Why a read it could not make
# exits 75".
no_verdict() {
	printf 'self-review-check: NO VERDICT: %s\n' "$1" >&2
	exit 75
}

# The iteration bead this attempt ran on, read at most once (memoized). Empty
# when GC_BEAD_ID is unset or the read fails; callers treat empty as "nothing to
# say" rather than an error.
ITERATION_JSON=""
ITERATION_JSON_READ=0
iteration_json() {
	if [ "$ITERATION_JSON_READ" = "0" ]; then
		ITERATION_JSON_READ=1
		if [ -n "${GC_BEAD_ID:-}" ]; then
			# raw-bd: gc bd loads the city config, which can be cold here — see "Why resolution is bd-only"
			ITERATION_JSON=$(bd show "$GC_BEAD_ID" --json 2>/dev/null) || ITERATION_JSON=""
		fi
	fi
	printf '%s' "$ITERATION_JSON"
}

# The loop's budget, from the ralph control bead's gc.max_attempts. The ralph
# condition env sets GC_ITERATION but leaves GC_MAX_ITERATIONS at its zero value,
# so the budget comes from the beads. Echoes nothing when it cannot be resolved —
# an unknown budget means no note, never a guessed one.
resolve_budget() {
	local subject_json step
	subject_json=$(iteration_json)
	[ -n "$subject_json" ] || return 0

	# GC_BEAD_ID is normally the iteration bead, but the runtime falls back to
	# the control bead when there is no subject — then the budget is already here.
	local direct
	direct=$(printf '%s' "$subject_json" | jq -r '.[0].metadata."gc.max_attempts" // empty')
	if [ -n "$direct" ]; then
		printf '%s' "$direct"
		return 0
	fi

	[ -n "$ROOT" ] || return 0
	# gc.control_for on the iteration is the step id the control carries as
	# gc.step_id — the join key when a molecule has more than one check loop.
	step=$(printf '%s' "$subject_json" | jq -r '.[0].metadata."gc.control_for" // empty')
	# raw-bd: gc bd loads the city config, which can be cold here — see "Why resolution is bd-only"
	bd list --all --include-infra --limit 0 --json \
		--metadata-field "gc.root_bead_id=$ROOT" \
		--metadata-field "gc.kind=ralph" 2>/dev/null |
		jq -r --arg step "$step" '
			[ .[] | select($step == "" or (.metadata."gc.step_id" // "") == $step) ]
			| .[0].metadata."gc.max_attempts" // empty'
}

note_if_budget_exhausted() {
	local reason="$1"
	[ -n "$ISSUE" ] || return 0

	local attempt budget
	attempt="${GC_ITERATION:-}"
	case "$attempt" in
	'' | *[!0-9]*) return 0 ;;
	esac
	budget=$(resolve_budget)
	case "$budget" in
	'' | *[!0-9]*) return 0 ;;
	esac
	[ "$budget" -gt 0 ] || return 0
	[ "$attempt" -ge "$budget" ] || return 0

	# Re-read rather than trusting a snapshot: a retried exec of this same
	# attempt must not append a second note. The note names the run, so an
	# earlier run's exhaustion on the same bead leaves this one's to be written.
	local issue_json marker
	marker="Self-review loop of run $ROOT exhausted its budget"
	# raw-bd: gc bd loads the city config, which can be cold here — see "Why resolution is bd-only"
	issue_json=$(bd show "$ISSUE" --json 2>/dev/null) || {
		note "WARN: could not re-read $ISSUE for the exhaustion note"
		return 0
	}
	if printf '%s' "$issue_json" | jq -e --arg m "$marker" '.[0].notes // "" | contains($m)' >/dev/null 2>&1; then
		note "budget exhausted; $ISSUE already notes run $ROOT's exhaustion (leaving it)"
		return 0
	fi

	local worktree branch
	worktree=$(printf '%s' "$issue_json" | jq -r '.[0].metadata.work_dir // "(not recorded)"')
	branch=$(printf '%s' "$issue_json" | jq -r '.[0].metadata.branch // "(not recorded)"')

	# raw-bd: gc bd loads the city config, which can be cold here — see "Why resolution is bd-only"
	if ! bd update "$ISSUE" --append-notes "$(
		cat <<EOF
$marker (attempt $attempt of $budget) without a verified-green gate, so its
control bead closes gc.outcome=fail and no further iteration runs. A last
attempt still red asks a person through a self-review-exhausted human gate on
this bead; with no such gate here, nobody has been asked.

Last exit-condition verdict: $reason
Worktree: $worktree
Branch: $branch

The branch and worktree are intact. Resume by driving the declared checks to
green on the branch, then re-slinging mol-polecat-work on this bead; or judge the
change unshippable and dispose of it.
EOF
	)" >/dev/null 2>&1; then
		note "WARN: the exhaustion note did not land on $ISSUE (loop still reports FAIL)"
		return 0
	fi
	note "budget exhausted at attempt $attempt/$budget; noted on $ISSUE"
}

# --- 1. Resolve the molecule root (wisp) -------------------------------------
# GC_WISP_ID is exported by the condition env; fall back to the iteration bead's
# gc.root_bead_id, which molecule instantiation stamps on every member.
ROOT="${GC_WISP_ID:-}"
if [ -z "$ROOT" ]; then
	[ -n "${GC_BEAD_ID:-}" ] || fail "neither GC_WISP_ID nor GC_BEAD_ID is set"
	# raw-bd: gc bd loads the city config, which can be cold here — see "Why resolution is bd-only"
	ROOT=$(bd show "$GC_BEAD_ID" --json 2>/dev/null |
		jq -r '.[0].metadata."gc.root_bead_id" // empty') ||
		no_verdict "could not read root bead id from $GC_BEAD_ID"
fi
[ -n "$ROOT" ] || fail "could not resolve the molecule root bead"

# --- 2. Root -> the work bead -------------------------------------------------
# The bead the root's run works, as run-lib.sh reads it: the one bead its input
# convoy tracks, which is the "exactly one member" invariant mol-polecat-work is
# built on. A root whose gc.var.issue names another bead names none, so a
# molecule wired wrong is refused rather than certified against either bead.
# The reads go through `bd` only. The root's own row is read first, since the
# step's commands are read from it below. A run that cannot be read leaves
# gc.var.issue on that row, which the self-review iteration stamps as the
# fallback for a degraded store, so the check still has a bead to go on; it says
# the run went unverified.
# raw-bd: gc bd loads the city config, which can be cold here — see "Why resolution is bd-only"
ROOT_JSON=$(bd show "$ROOT" --json 2>/dev/null) && [ -n "$ROOT_JSON" ] ||
	no_verdict "could not read root bead $ROOT"
# shellcheck source=run-lib.sh
. "${GC_RUN_LIB:-$(cd "$(dirname "$0")" && pwd)/run-lib.sh}" || no_verdict "cannot source run-lib.sh beside this script"
# raw-bd: gc bd loads the city config, which can be cold here — see "Why resolution is bd-only"
review_bd() { bd "$@"; }
if RUN_JSON=$(run_lib subject review_bd "$ROOT"); then
	ISSUE=$(printf '%s' "$RUN_JSON" | jq -r 'if length == 1 then .[0].bead else empty end' 2>/dev/null)
	[ -n "$ISSUE" ] || fail "the run of root $ROOT works no single bead: $(printf '%s' "$RUN_JSON" | jq -c . 2>/dev/null) (its input convoy must track exactly one bead, the one gc.var.issue names when the root records it)"
else
	ISSUE=$(printf '%s' "$ROOT_JSON" | jq -r '.[0].metadata."gc.var.issue" // empty' 2>/dev/null)
	[ -n "$ISSUE" ] || no_verdict "could not read the run of root $ROOT, and the root carries no gc.var.issue"
	note "WARN: could not read the run of root $ROOT; proceeding on root gc.var.issue=$ISSUE (membership unverified)"
fi

# --- 3. The worktree, as recorded by workspace-setup -------------------------
# raw-bd: gc bd loads the city config, which can be cold here — see "Why resolution is bd-only"
ISSUE_JSON=$(bd show "$ISSUE" --json 2>/dev/null) || no_verdict "could not read work bead $ISSUE"
WORKTREE=$(printf '%s' "$ISSUE_JSON" | jq -r '.[0].metadata.work_dir // empty')
[ -n "$WORKTREE" ] || fail "work bead $ISSUE has no metadata.work_dir yet"
[ -d "$WORKTREE" ] || fail "recorded work_dir does not exist: $WORKTREE"
git -C "$WORKTREE" rev-parse --git-dir >/dev/null 2>&1 ||
	fail "work_dir is not a git worktree: $WORKTREE"

# --- 4. The tree must be clean ----------------------------------------------
# Uncommitted changes mean the iteration left work the declared checks never
# saw, and no record at HEAD describes them. The status is read with the flags
# gctk reads it with (Checkout.Dirty in services/gctk/internal/git), so a tree
# gctk refuses to certify is a dirty tree here, whatever config such as
# status.showUntrackedFiles would hide from a plain status.
DIRTY=$(git -C "$WORKTREE" status --porcelain --untracked-files=normal --ignore-submodules=none 2>/dev/null) ||
	no_verdict "could not read git status in $WORKTREE"
if [ -n "$DIRTY" ]; then
	printf '%s\n' "$DIRTY" >&2
	incomplete "worktree is dirty; another iteration is needed (see the status above)"
fi

HEAD_SHA=$(git -C "$WORKTREE" rev-parse HEAD 2>/dev/null) ||
	no_verdict "could not resolve HEAD in $WORKTREE"

# --- 5. Every recorded check must pass at THIS HEAD, as the step declares it --
# The iteration ran each check through `gctk rig`. A check the rig declares no
# command for is recorded as a pass that ran nothing, so each of the three has a
# record to read. `--check` reports whatever is recorded at HEAD, whichever run
# made it, and a run that stops short of a result (exit 4, or a signal) records
# nothing and leaves the record it found. A run call answers only from the
# record of the run it declares, the same command line and, for test, the same
# scope, and a record counts here on the same terms: only when it is the run the
# step declares. Another run's record, such as one an earlier pour's commands
# left at this HEAD, says nothing about the declared run, which may have
# stopped. The declared runs are the commands the pour rendered into the step:
# gascity stamps each var it rendered non-empty on the root as gc.var.<name>,
# base_branch among them since the formula defaults it to main, so a root
# without that stamp carries none to read. The step's heredocs drop a value's
# trailing newlines, as the command substitution below does. A check the rig
# declares no command for has no command to match, and the iteration may run
# the repo's own gate in its place, so any run's record answers for it.
#
# A recorded fail passes only while the work bead's pre-existing mark holds it:
# the iteration found the same failure red on the base, carried by a tracker,
# and marked that very record at this HEAD. judged gives `gctk rig
# pre-existing` the record or note read here, and gctk judges that one and
# reads none of its own, so a run that replaced the record after this read
# cannot excuse it with a mark of its own fail. A mark holds only for the
# record it judged, so a run with another command or scope needs a judgment of
# its own, and only while a tracker it names is open.
FAILED=""
UNRECORDED=""
# judged <check> <record> : a fail at HEAD fails the check unless the work
# bead's pre-existing mark for it holds <record>, the record or note of it read
# here. gctk's exits are graded as --check's are below: a call it refused is a
# verdict, and an answer it could not give is no verdict.
judged() {
	local why rc
	why=$(cd "$WORKTREE" && "$GCTK" rig pre-existing "$1" --bead "$ISSUE" --record "$2" 2>"$RIG_ERR")
	rc=$?
	cat "$RIG_ERR" >&2
	case "$rc" in
	0) note "$1: the fail at $HEAD_SHA is $why" ;;
	1)
		FAILED="$FAILED $1"
		[ -z "$why" ] || note "$1: $why"
		;;
	2) fail "$1: gctk rig pre-existing $1 refused the call: $(head -n 1 "$RIG_ERR")" ;;
	*) no_verdict "$1: gctk rig pre-existing $1 exited $rc, so nothing shows the fail at $HEAD_SHA is pre-existing${why:+: $why}" ;;
	esac
}
# declared <var> : what the pour rendered into the step for {{<var>}}, empty for
# nothing.
declared() { printf '%s' "$ROOT_JSON" | jq -r --arg k "gc.var.$1" '.[0].metadata[$k] // "" | tostring'; }
[ -n "$(declared base_branch)" ] ||
	fail "root $ROOT carries no gc.var.base_branch, so the commands its pour rendered into the step cannot be read"
if ! { TEST_RUN=$(declared affected_tests_command) && FULL_RUN=$(declared test_command) &&
	LINT_RUN=$(declared lint_command) && TYPECHECK_RUN=$(declared typecheck_command) &&
	SETUP_RUN=$(declared setup_command) && BUILD_RUN=$(declared build_command); }; then
	fail "could not read the commands root $ROOT's pour rendered into the step"
fi
TEST_SCOPE=affected
[ -n "$TEST_RUN" ] || {
	TEST_SCOPE=full
	TEST_RUN=$FULL_RUN
}
# another_run <record> <scope> <command> : what the record at HEAD ran, against
# the run the step declares.
another_run() {
	printf '%s' "$1" | jq -r --arg s "$2" --arg c "$3" --arg h "$HEAD_SHA" '
		def run($s; $c): if $s == "none" then "a pass that ran nothing"
			else ($c | @json) + (if $s == "" then "" else " (scope " + $s + ")" end) end;
		"the record at \($h) is of " + run(.scope // ""; .command // "") + ", not of the declared " + run($s; $c) + ", so it answers nothing here"' 2>/dev/null ||
		printf 'the record at %s is not of the declared run, so it answers nothing here' "$HEAD_SHA"
}
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
[ -x "$GCTK" ] || no_verdict "no gctk binary at $GCTK to read the recorded checks; the city's gctk-build order publishes it"
RIG_ERR=$(mktemp "${TMPDIR:-/tmp}/self-review-check.XXXXXX") || no_verdict "could not make a file to read gctk rig's lines into"
trap 'rm -f "$RIG_ERR"' EXIT
for CHECK in test lint typecheck; do
	case "$CHECK" in
	test) SCOPE=$TEST_SCOPE RUN=$TEST_RUN ;;
	lint) SCOPE="" RUN=$LINT_RUN ;;
	*) SCOPE="" RUN=$TYPECHECK_RUN ;;
	esac
	# rig's own lines go to stderr, where they say what is recorded, and the
	# record it found is the one JSON line on stdout. Exit 4 is a read gctk
	# could not make, such as a record store it cannot read, and any exit gctk
	# does not give --check an answer with, such as a signal's, answers nothing
	# either, so both are no verdict. Exit 2 is gctk refusing the call as wired,
	# which a run again would meet the same way, so it is a verdict.
	REC=$(cd "$WORKTREE" && "$GCTK" rig "$CHECK" --check 2>"$RIG_ERR")
	RC=$?
	cat "$RIG_ERR" >&2
	case "$RC" in
	0 | 1) ;;
	3)
		UNRECORDED="$UNRECORDED $CHECK"
		continue
		;;
	2) fail "gctk rig $CHECK --check refused the call: $(head -n 1 "$RIG_ERR")" ;;
	4) no_verdict "gctk rig $CHECK --check read nothing at $HEAD_SHA: $(head -n 4 "$RIG_ERR" | paste -sd ' ' -)" ;;
	*) no_verdict "gctk rig $CHECK --check exited $RC in $WORKTREE, which gives no answer" ;;
	esac
	if [ -n "$RUN" ] && ! printf '%s' "$REC" | jq -e --arg s "$SCOPE" --arg c "$RUN" '(.scope // "") == $s and (.command // "") == $c' >/dev/null 2>&1; then
		note "$CHECK: $(another_run "$REC" "$SCOPE" "$RUN")"
		UNRECORDED="$UNRECORDED $CHECK"
		continue
	fi
	[ "$RC" = 0 ] || judged "$CHECK" "$REC"
done

# --- 6. setup and build must have passed at THIS HEAD ------------------------
# gctk rig records nothing for them, so the iteration notes on the work bead's
# self_review_setup_build what they did at the HEAD of the clean tree it ran
# them in, and the commands they ran: pass, fail, or none for a check that ran
# no command. A note's commands count as a record's command does above. One the
# step declares must match, and one it does not has no command to match, so the
# note's outcome for the repo's own setup or build answers for it. A fail holds
# the loop even when every record above passes, unless a pre-existing mark holds
# that very note.
NOTE=$(printf '%s' "$ISSUE_JSON" | jq -c --arg c "$HEAD_SHA" '
	.[0].metadata.self_review_setup_build // empty
	| (if type == "string" then (fromjson? // empty) else . end)
	| select(type == "object" and .commit == $c)' 2>/dev/null)
if [ -n "$NOTE" ] && ! printf '%s' "$NOTE" | jq -e --arg s "$SETUP_RUN" --arg b "$BUILD_RUN" '($s == "" or (.setup_command // "") == $s) and ($b == "" or (.build_command // "") == $b)' >/dev/null 2>&1; then
	note "setup and build: $(printf '%s' "$NOTE" | jq -r --arg s "$SETUP_RUN" --arg b "$BUILD_RUN" '"the note at \(.commit) is of setup \(.setup_command // "" | @json) and build \(.build_command // "" | @json), not of the declared setup \($s | @json) and build \($b | @json), so it answers nothing here"' 2>/dev/null)"
	NOTE=""
fi
if [ -z "$NOTE" ]; then
	UNRECORDED="$UNRECORDED setup build"
else
	for CHECK in setup build; do
		case "$(printf '%s' "$NOTE" | jq -r --arg k "$CHECK" '.[$k] // ""' 2>/dev/null)" in
		pass | none) ;;
		fail) judged "$CHECK" "$NOTE" ;;
		*) FAILED="$FAILED $CHECK" ;;
		esac
	done
fi
[ -z "$FAILED" ] || incomplete "not green at $HEAD_SHA:$FAILED; another iteration is needed"
[ -z "$UNRECORDED" ] || incomplete "nothing recorded at $HEAD_SHA for:$UNRECORDED by the runs the step declares, so another iteration is needed"

note "PASS: self-review green at $HEAD_SHA"
exit 0
