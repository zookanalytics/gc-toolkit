#!/usr/bin/env bash
# mutant.test.sh — tools/mutant.sh, which runs named cases against the
# pre-change code or a mutant in a git worktree of a commit.
#
# Asserted here:
#   - an edit that changes nothing, a control path that names a directory or
#     no file, a mutant of a file the commit does not track or of a symlink,
#     and a case that is neither a suite nor a Go test with its name are
#     refused at exit 2 before any suite runs, as are a run with no edit, no
#     case or no base;
#   - a suite's case is killed by a failure line that holds its label, survived
#     when the whole log shows it on another line, a passing case's line or a
#     comment line that holds FAIL among them, or the suite passed, did not
#     run when the whole log never names it, and is unread when the runner cut
#     the log and the part it printed does not name it; an unlabeled suite is
#     killed by any failure, with the lines that killed it shown;
#   - a case the baseline does not pass is void for every edit;
#   - a shell mutant that does not parse is not viable, and its suite does not
#     run;
#   - the control puts back a file the change deleted with its mode, removes
#     one the change added, and is printed as a stat, while each mutant is
#     printed as its whole diff;
#   - a Go test is killed or survived by its own events, a Go mutant that does
#     not build and a test file that does not build are not viable, and a test
#     name go runs nothing for is void;
#   - the exit is 0 only when the control killed every case and each mutant
#     killed one, and the tree is removed after every run;
#   - a run from a working tree with changes the commit lacks says so.
#
# Hermetic: runs a copy of mutant.sh, with copies of tools/run-tests.sh and the
# test floor, in a throwaway git repository whose suites and Go package are
# fixtures. Its Go cases need the go toolchain.

set -u

HERE="$(cd "$(dirname "$0")" && pwd)"
# shellcheck source=../assets/scripts/test-harness.sh
. "$HERE/../assets/scripts/test-harness.sh"   # its contains only

PASS=0; FAIL=0
ok()  { PASS=$((PASS + 1)); printf '  ok    %s\n' "$1"; }
bad() { FAIL=$((FAIL + 1)); printf '  FAIL  %s\n        %s\n' "$1" "$2"; }
eq()  { if [ "$1" = "$2" ]; then ok "$3"; else bad "$3" "got '$1' want '$2'"; fi; }
has() { if contains "$1" "$2"; then ok "$3"; else bad "$3" "missing '$2' in: $1"; fi; }
hasnt() { if contains "$1" "$2"; then bad "$3" "found '$2' in: $1"; else ok "$3"; fi; }

TMP="$(mktemp -d "${TMPDIR:-/tmp}/mutant-test.XXXXXX")" || { echo "cannot mktemp"; exit 1; }
TMP="$(cd "$TMP" && pwd -P)" || { echo "cannot resolve the temp dir"; exit 1; }
trap 'rm -rf "$TMP"' EXIT

command -v go >/dev/null 2>&1 || { echo "FAIL - no Go toolchain, which the Go cases need"; exit 1; }

REPO="$TMP/repo"
STATE="$TMP/state"
RUNTMP="$TMP/runtmp"
mkdir -p "$REPO/tools" "$REPO/lib" "$REPO/pkg" "$STATE" "$RUNTMP"
cp "$HERE/mutant.sh" "$HERE/run-tests.sh" "$REPO/tools/"
cp -R "$HERE/test-floor" "$REPO/tools/"
gitc() { git -C "$REPO" -c user.name=mutant-test -c user.email=mutant-test@example.invalid -c commit.gpgsign=false "$@"; }
gitc init -q

# The fixtures. Each suite logs its runs to STATE, so a case can count them.
fix() { mkdir -p "$(dirname "$REPO/$1")"; cat >"$REPO/$1"; }
fix lib/greet.test.sh <<'F'
#!/usr/bin/env bash
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
echo run >>"$MUTANT_TEST_STATE/greet.runs"
. "$HERE/greet.sh"
PASS=0; FAIL=0
check() { if [ "$1" = "$2" ]; then PASS=$((PASS + 1)); echo "ok   - $3"; else FAIL=$((FAIL + 1)); echo "FAIL - $3 (got '$1')"; fi; }
check "$(greet ann)" "hello ann" "greet names who it greets"
check "$(greet "")" "nobody" "greet with no name says nobody"
echo "# FAIL: a comment line, which names greet asked for bob"
check "$(greet bob)" "hello bob" "(BOB-FAIL) greet names bob"
echo "passed: $PASS  failed: $FAIL"
[ "$FAIL" -eq 0 ]
F
fix lib/tool.test.sh <<'F'
#!/usr/bin/env bash
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PASS=0; FAIL=0
check() { if eval "$1"; then PASS=$((PASS + 1)); echo "ok   - $2"; else FAIL=$((FAIL + 1)); echo "FAIL - $2"; fi; }
check '[ ! -e "$HERE/helper.sh" ] || [ -x "$HERE/helper.sh" ]' "helper.sh is executable where it is"
check '[ "$("$HERE/tool.sh")" = new ]' "tool.sh prints new"
check '[ -f "$HERE/added.sh" ]' "added.sh is there"
[ "$FAIL" -eq 0 ]
F
fix lib/many.test.sh <<'F'
#!/usr/bin/env bash
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
. "$HERE/many.sh"
FAIL=0
for (( i = 1; i <= 250; i++ )); do echo "ok   - check $i"; done
for (( i = 1; i <= 45; i++ )); do
  if [ "$(value)" = 1 ]; then echo "ok   - another $i"; else FAIL=1; echo "FAIL - another $i"; fi
done
if [ "$(value)" = 1 ]; then echo "ok   - the value is one"; else FAIL=1; echo "FAIL - the value is one"; fi
for (( i = 1; i <= 30; i++ )); do echo "ok   - after $i"; done
[ "$FAIL" -eq 0 ]
F
fix lib/broken.test.sh <<'F'
#!/usr/bin/env bash
echo "FAIL - this suite fails at the commit"
exit 1
F
fix lib/many.sh <<'F'
value() { echo 1; }
F
fix go.mod <<'F'
module example.invalid/calc

go 1.21
F
fix pkg/calc_test.go <<'F'
package calc

import "testing"

func TestAdd(t *testing.T) {
	if got := Add(2, 3); got != 5 {
		t.Fatalf("Add(2, 3) = %d, want 5", got)
	}
}
F

# The base: the code before the change.
fix lib/greet.sh <<'F'
greet() { echo "hello $1"; }
F
fix lib/tool.sh <<'F'
#!/usr/bin/env bash
echo old
F
fix lib/helper.sh <<'F'
#!/usr/bin/env bash
echo helping
F
chmod +x "$REPO/lib/tool.sh" "$REPO/lib/helper.sh"
ln -s greet.sh "$REPO/lib/greet-link.sh"
fix pkg/calc.go <<'F'
package calc

// Add is a - b, the bug the change fixes.
func Add(a, b int) int { return a - b }
F
gitc add -A && gitc commit -q -m base
BASE="$(git -C "$REPO" rev-parse HEAD)"

# The change.
fix lib/greet.sh <<'F'
greet() {
  case "$1" in
    "") echo nobody ;;
    *)  echo "hello $1" ;;
  esac
}
F
fix lib/tool.sh <<'F'
#!/usr/bin/env bash
echo new
F
fix lib/added.sh <<'F'
added() { :; }
F
rm "$REPO/lib/helper.sh"
fix pkg/calc.go <<'F'
package calc

// Add is a + b.
func Add(a, b int) int { return a + b }
F
gitc add -A && gitc commit -q -m change

# The mutants, outside the repository.
M="$TMP/mutants"; mkdir -p "$M"
cat >"$M/greet-unparsed.sh" <<'F'
greet() {
  case "$1" in
F
printf '# greet says hello, a line the cases cannot see\n' | cat - "$REPO/lib/greet.sh" >"$M/greet-comment.sh"
sed 's/echo nobody/echo somebody/' "$REPO/lib/greet.sh" >"$M/greet-somebody.sh"
printf 'value() { echo 2; }\n' >"$M/many-two.sh"
sed 's/return a + b/return a + undefinedMutantSymbol/' "$REPO/pkg/calc.go" >"$M/calc-unbuilt.go"
sed 's/got != 5/got != undefinedMutantSymbol/' "$REPO/pkg/calc_test.go" >"$M/calc_test-unbuilt.go"
printf '\n// Sub is a - b.\nfunc Sub(a, b int) int { return a - b }\n' | cat "$REPO/pkg/calc.go" - >"$M/calc-sub.go"
cp "$REPO/lib/greet.sh" "$M/greet-same.sh"

# mutant [args...] -> sets RC and OUT, running the copy from the repository.
mutant() {
  OUT="$(cd "$REPO" && MUTANT_TEST_STATE="$STATE" TMPDIR="$RUNTMP" tools/mutant.sh "$@" 2>&1)"; RC=$?
}
# reads <reading> <edit> <case> <name>: the run printed that reading.
reads() { has "$OUT"$'\n' "$(printf '  %-10s  %-9s  %s' "$1" "$2" "$3")"$'\n' "$4"; }
runs() { if [ -f "$STATE/greet.runs" ]; then wc -l <"$STATE/greet.runs" | tr -d ' '; else echo 0; fi; }
gone() {
  eq "$(git -C "$REPO" worktree list | wc -l | tr -d ' ')" 1 "$1: the run's worktree is gone from git's list"
  eq "$(find "$RUNTMP" -mindepth 1 -maxdepth 1 | wc -l | tr -d ' ')" 0 "$1: and its directory is gone"
}

GN='lib/greet.test.sh#greet with no name says nobody'
GA='lib/greet.test.sh#greet names who it greets'

echo "── refused before anything runs ──"
rm -f "$STATE/greet.runs"
mutant "$GN"
eq "$RC" 2 "a run with no edit is a usage error"
mutant --control lib/greet.sh --base "$BASE"
eq "$RC" 2 "a run with no case is a usage error"
mutant --mutant lib/greet.sh "$GN"
eq "$RC" 2 "a --mutant without =FILE is a usage error"
mutant --control lib/greet.sh "$GN"
eq "$RC" 2 "a control with no --base and no origin/main is a usage error"
has "$OUT" "--base" "…which names --base"
mutant --base "$BASE" --control lib/broken.test.sh "$GN"
eq "$RC" 2 "a control path the change did not touch is refused"
has "$OUT" "changes nothing" "…as an edit that changes nothing"
mutant --base "$BASE" --control lib "$GN"
eq "$RC" 2 "a control path that names a directory is refused"
mutant --base "$BASE" --control lib/nosuch.sh "$GN"
eq "$RC" 2 "a control path neither commit holds is refused"
mutant --mutant "lib/greet.sh=$M/greet-same.sh" "$GN"
eq "$RC" 2 "a mutant that matches the commit's file is refused"
has "$OUT" "changes nothing" "…as an edit that changes nothing"
mutant --mutant "lib/nosuch.sh=$M/greet-comment.sh" "$GN"
eq "$RC" 2 "a mutant of a file the commit does not track is refused"
mutant --mutant "lib/greet-link.sh=$M/greet-same.sh" "$GN"
eq "$RC" 2 "a mutant of a symlink is refused, though its copy differs from the link's text"
has "$OUT" "is a symlink, to greet.sh" "…naming the file the link points to"
mutant --mutant "lib/greet.sh=$M/greet-comment.sh" web/app.test.tsx
eq "$RC" 2 "a case that is neither a suite nor a Go package is refused"
has "$OUT" "runs no other kind of test" "…saying the script runs no other kind"
mutant --mutant "lib/greet.sh=$M/greet-comment.sh" pkg
eq "$RC" 2 "a Go case with no test name is refused"
mutant --mutant "lib/greet.sh=$M/greet-comment.sh" lib/nosuch.test.sh
eq "$RC" 2 "a suite the commit does not track is refused"
eq "$(runs)" 0 "no refused run ran a suite"
gone "the refusals"

echo "── shell cases: the readings of each edit ──"
rm -f "$STATE/greet.runs"
mutant --base "$BASE" --control lib/greet.sh --control lib/tool.sh --control lib/added.sh --control lib/helper.sh \
  --mutant "lib/greet.sh=$M/greet-unparsed.sh" --mutant "lib/greet.sh=$M/greet-comment.sh" \
  "$GN" "$GA" 'lib/greet.test.sh#no such case' 'lib/greet.test.sh#greet names bob' 'lib/greet.test.sh#greet asked for bob' \
  'lib/tool.test.sh#helper.sh is executable where it is' 'lib/tool.test.sh#added.sh is there' lib/broken.test.sh
eq "$RC" 1 "a run where an edit survived exits 1"
reads killed control "$GN" "the control is killed by the failure line that holds the label"
has "$OUT" "FAIL - greet with no name says nobody (got 'hello ')" "…and the line is shown"
reads survived control "$GA" "a case the whole log shows on an ok line survived the control"
reads survived control 'lib/greet.test.sh#greet names bob' "a passing case whose label holds FAIL survived the control"
reads survived control 'lib/greet.test.sh#greet asked for bob' "…as did a label only a comment line naming FAIL holds"
reads "not run" control 'lib/greet.test.sh#no such case' "a label the whole log never names did not run"
reads survived control 'lib/tool.test.sh#helper.sh is executable where it is' "the control puts back a file the change deleted with its mode"
reads killed control 'lib/tool.test.sh#added.sh is there' "the control removes a file the change added"
reads void control lib/broken.test.sh "a suite the baseline fails is void"
has "$OUT" "the baseline failed" "…saying the baseline failed"
reads "not viable" mutant-1 "$GN" "a shell mutant that does not parse is not viable"
has "$OUT" "bash -n lib/greet.sh" "…with bash -n's error"
reads void mutant-1 lib/broken.test.sh "…and a void case stays void for it"
reads survived mutant-2 "$GN" "a mutant the suite passes with survived"
# The runner re-runs a failed file serially, so the control's run counts twice.
eq "$(runs)" 4 "the suite ran for the baseline, the control and the viable mutant, never for the one that does not parse"
has "$OUT" "4 files changed" "the control is printed as a stat"
has "$OUT" '-    "") echo nobody ;;' "a mutant is printed as its whole diff"
has "$OUT" "the control was killed by 2 of 8 cases" "the summary counts the control's kills"
has "$OUT" "mutant-2 was killed by 0 of 8 cases" "…and each mutant's"
hasnt "$OUT" "the working tree holds changes" "a clean working tree draws no note"
gone "the shell run"

echo "── every edit caught exits 0 ──"
mutant --base "$BASE" --control lib/greet.sh --mutant "lib/greet.sh=$M/greet-somebody.sh" "$GN"
eq "$RC" 0 "a run whose control and mutant were each killed exits 0"
reads killed mutant-1 "$GN" "the mutant is killed"
gone "the caught run"

echo "── a log the runner cut ──"
touch "$REPO/untracked-note"
mutant --mutant "lib/many.sh=$M/many-two.sh" 'lib/many.test.sh#the value is one' lib/many.test.sh
rm -f "$REPO/untracked-note"
eq "$RC" 0 "an unlabeled suite's kill catches the mutant"
reads unread mutant-1 'lib/many.test.sh#the value is one' "a label past the printed part of a cut log is unread"
reads killed mutant-1 lib/many.test.sh "the unlabeled suite is killed by its failure"
has "$OUT" "FAIL - another 1" "…with the lines that killed it shown"
has "$OUT" "the working tree holds changes" "a working tree with changes the commit lacks draws a note"
gone "the cut run"

echo "── Go cases ──"
mutant --base "$BASE" --control pkg/calc.go \
  --mutant "pkg/calc.go=$M/calc-unbuilt.go" --mutant "pkg/calc_test.go=$M/calc_test-unbuilt.go" \
  --mutant "pkg/calc.go=$M/calc-sub.go" 'pkg#TestAdd' 'pkg#TestNope'
eq "$RC" 1 "a run with a Go survivor exits 1"
reads killed control 'pkg#TestAdd' "the control is killed by the test's fail event"
reads void control 'pkg#TestNope' "a test name the baseline runs nothing for is void"
has "$OUT" "the baseline ran no test of that name" "…saying so"
reads "not viable" mutant-1 'pkg#TestAdd' "a Go mutant go build refuses is not viable"
has "$OUT" "undefinedMutantSymbol" "…with the compiler's error"
reads "not viable" mutant-2 'pkg#TestAdd' "a test file that does not build is not viable, by FailedBuild"
reads survived mutant-3 'pkg#TestAdd' "a Go mutant the test passes with survived"
gone "the Go run"

echo
echo "passed: $PASS  failed: $FAIL"
[ "$FAIL" -eq 0 ]
