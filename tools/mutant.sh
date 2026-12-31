#!/usr/bin/env bash
# mutant.sh — run named test cases against an edit of a commit's tree, the
# pre-change code or a mutant, and read whether the cases catch each edit.
#
# A case that pins a change should fail without it. To show that, the case runs
# against the commit with the change taken back out, the control, or with the
# behavior it pins broken by hand, a mutant. This script makes that tree with
# git, so it holds everything the commit tracks, refuses an edit that changes
# nothing or does not build, and reads a case only from a run that built and
# ran it.
#
# Usage:
#   mutant.sh [--commit REV] [--base REV] [--control PATH]...
#             [--mutant PATH=FILE]... CASE...
#
#   --commit REV     the commit whose tree the cases run in (default: HEAD)
#   --base REV       the commit the control puts its paths back to (default:
#                    the merge base of the commit with origin/main)
#   --control PATH   put PATH back as the base has it, or remove it when the
#                    change added it. Each --control adds a path to the one
#                    control edit.
#   --mutant PATH=FILE
#                    put FILE's content in PATH, a regular file the commit
#                    tracks. Each --mutant is an edit of its own.
#
# A CASE is one of:
#
#   <suite>.test.sh           a shell suite, read by its whole file
#   <suite>.test.sh#<label>   a case of the suite, by text its lines hold, such
#                             as the label it passes to ok or bad
#   <package dir>#<Test>      a Go test, by the name go test -json gives it,
#                             a subtest after a slash
#
# Paths are read from the repository root. Any other case, such as a web test,
# is refused, since this script runs neither npm nor a browser.
#
# The tree is a detached git worktree of the commit, under the physical path
# of the temp directory, and is removed on every exit. Because the tree is the
# commit, a change the working tree holds and the commit lacks is not in it, and
# the run says so when there is one.
#
# Each edit is staged in the tree, so a suite that reads git's index sees it
# too, and the tree goes back to the commit before the next edit. The control
# takes each path it names from the base with git checkout, which keeps the
# file's mode, and the run prints its diff's stat. A mutant's FILE is read once,
# before anything runs, so an edit made to it during the run does not reach the
# tree, and the run prints its whole diff, so one that changed a line beside the
# one meant shows. An edit is refused, before anything runs, when it changes
# nothing: a control path the change did not touch, or a FILE that matches the
# commit's PATH. A mutant of a symlink is refused too, because writing FILE
# there would change the file the link points to and stage the link unchanged.
# Before an edit's cases run, bash -n checks each shell script
# the edit leaves in place, and go build ./... builds the module when the edit
# touches a .go file, go.mod or go.sum. An edit that fails either is not viable,
# and its cases do not run.
#
# The cases run once in the tree as the commit has it, the baseline, and once
# with each viable edit. A suite runs through the tree's own tools/run-tests.sh
# --only, once for every case of it. A Go test runs as the gate runs Go tests,
# from the tree's root, with -race, and here with -json, -count=1 and a -run
# that matches its name alone, with no GC_* or BEADS_* variable of the caller's
# and the tree's test floor at the front of PATH.
#
# Each case's reading for each edit is one of:
#
#   killed      the case ran and failed with the edit
#   survived    the case ran and passed with the edit
#   not viable  the edit did not build, so the case did not run
#   not run     the case did not run with the edit, such as a Go test go found
#               no test of that name for, or a skipped one
#   unread      the suite failed, but the runner printed only part of its log,
#               and the part it printed does not name the case
#   void        the baseline did not pass the case, so no edit's run of it
#               says anything about the edit
#
# A suite passes or fails as a whole, and the runner prints the log of a failed
# run only, so a passing run of a suite cannot show that a case of it ran. A
# case of a suite is killed when a failure line of the failed run, one that
# opens with one of the runner's markers (FAIL, not ok or ✗), holds the label,
# so neither a passing case whose label holds such a word nor a comment line
# that names one reads as a failure. It survived when the suite passed, or when
# the runner printed the whole log and the label is only on other lines. It did not run when the whole log never names it. A Go
# test is read from go test -json's events: a build failure, which go marks
# with FailedBuild, makes the edit not viable; a fail or a pass of the test is
# killed or survived; and a test with neither, or one go skipped, did not run.
# The run prints the failure lines that killed a suite's case and the first
# errors of an edit that is not viable.
#
# Exit: 0 the control, when there is one, killed every case, and each mutant
# killed at least one; 1 any other reading; 2 a usage error, or an edit or a
# case refused before anything ran.

set -uo pipefail

PROG="mutant"
usage() { sed -n '2,/^$/p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'; }
die() { echo "$PROG: $*" >&2; exit 2; }

case "${BASH_VERSINFO[0]}" in
  [0-3]) die "needs bash 4 or later, and $BASH is bash $BASH_VERSION" ;;
esac

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)" || exit 2
ROOT="$(git -C "$HERE" rev-parse --show-toplevel 2>/dev/null)" || die "not inside a git repository ($HERE)"

COMMIT_REV="HEAD"
BASE_REV=""
declare -a CONTROL=() MUT_PATH=() MUT_FILE=() CASES=()
while [ $# -gt 0 ]; do
  case "$1" in
    --commit)    [ $# -ge 2 ] || die "--commit needs a commit"; COMMIT_REV="$2"; shift 2 ;;
    --commit=*)  COMMIT_REV="${1#--commit=}"; shift ;;
    --base)      [ $# -ge 2 ] || die "--base needs a commit"; BASE_REV="$2"; shift 2 ;;
    --base=*)    BASE_REV="${1#--base=}"; shift ;;
    --control)   [ $# -ge 2 ] || die "--control needs a path"; CONTROL+=("$2"); shift 2 ;;
    --control=*) CONTROL+=("${1#--control=}"); shift ;;
    --mutant|--mutant=*)
      if [ "$1" = --mutant ]; then
        [ $# -ge 2 ] || die "--mutant needs PATH=FILE"; m="$2"; shift 2
      else
        m="${1#--mutant=}"; shift
      fi
      case "$m" in
        ?*=?*) MUT_PATH+=("${m%%=*}"); MUT_FILE+=("${m#*=}") ;;
        *)     die "--mutant takes PATH=FILE, not '$m'" ;;
      esac ;;
    -h|--help)   usage; exit 0 ;;
    --)          shift; CASES+=("$@"); break ;;
    -*)          die "unknown option '$1'" ;;
    *)           CASES+=("$1"); shift ;;
  esac
done
[ "${#CONTROL[@]}" -gt 0 ] || [ "${#MUT_PATH[@]}" -gt 0 ] || die "name an edit: --control PATH, or --mutant PATH=FILE"
[ "${#CASES[@]}" -gt 0 ] || die "name a case to run, such as assets/scripts/<name>.test.sh"

COMMIT="$(git -C "$ROOT" rev-parse --verify --quiet "$COMMIT_REV^{commit}")" || die "--commit '$COMMIT_REV' names no commit"
if [ "${#CONTROL[@]}" -gt 0 ]; then
  if [ -n "$BASE_REV" ]; then
    BASE="$(git -C "$ROOT" rev-parse --verify --quiet "$BASE_REV^{commit}")" || die "--base '$BASE_REV' names no commit"
  else
    BASE="$(git -C "$ROOT" merge-base "$COMMIT" origin/main 2>/dev/null)" ||
      die "the commit has no merge base with origin/main, so name the control's base with --base"
  fi
fi

# A mutant's FILE is read from the caller's directory, before the run changes
# directory, and copied once (see the header).
WORK="$(mktemp -d "$(cd "${TMPDIR:-/tmp}" && pwd -P)/mutant.XXXXXX")" || die "mktemp failed"
TREE="$WORK/tree"
cleanup() {
  [ ! -d "$TREE" ] || git -C "$ROOT" worktree remove --force "$TREE" >/dev/null 2>&1
  rm -rf "$WORK"
  git -C "$ROOT" worktree prune >/dev/null 2>&1
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

kind_at() { git -C "$ROOT" cat-file -t "$1:$2" 2>/dev/null; } # <commit> <path>

# Each edit is refused before anything runs (see the header).
for p in ${CONTROL[@]+"${CONTROL[@]}"}; do
  at_commit="$(kind_at "$COMMIT" "$p")"; at_base="$(kind_at "$BASE" "$p")"
  if [ "$at_commit" = tree ] || [ "$at_base" = tree ]; then
    die "--control $p names a directory; name each file of it the change touched"
  fi
  [ -n "$at_commit$at_base" ] || die "--control $p is a file neither the commit nor the base holds"
  if git -C "$ROOT" diff --quiet "$BASE" "$COMMIT" -- "$p"; then
    die "--control $p changes nothing: the base and the commit hold the same file"
  fi
done
mkdir "$WORK/edits" || die "cannot make $WORK/edits"
for i in "${!MUT_PATH[@]}"; do
  p="${MUT_PATH[$i]}" f="${MUT_FILE[$i]}"
  [ "$(kind_at "$COMMIT" "$p")" = blob ] || die "--mutant $p=$f: the commit tracks no file $p"
  if [ "$(git -C "$ROOT" ls-tree "$COMMIT" -- "$p" | cut -d' ' -f1)" = 120000 ]; then
    die "--mutant $p=$f: the commit's $p is a symlink, to $(git -C "$ROOT" cat-file blob "$COMMIT:$p"), so name the file it points to"
  fi
  [ -f "$f" ] && [ -r "$f" ] || die "--mutant $p=$f: cannot read $f"
  cp "$f" "$WORK/edits/$i" || die "--mutant $p=$f: cannot copy $f"
  if git -C "$ROOT" show "$COMMIT:$p" | cmp -s - "$WORK/edits/$i"; then
    die "--mutant $p=$f changes nothing: $f matches the commit's $p"
  fi
done

# Each case, refused before anything runs when it names nothing this script
# runs (see the header).
declare -a C_KIND=() C_PATH=() C_NAME=()
for c in "${CASES[@]}"; do
  path="${c%%#*}" name=""
  [ "$path" = "$c" ] || name="${c#*#}"
  while [ "${path#./}" != "$path" ]; do path="${path#./}"; done
  case "$name" in *$'\n'*) die "case '$c': a label holds no line break" ;; esac
  case "$path" in
    *.test.sh)
      [ "$(kind_at "$COMMIT" "$path")" = blob ] || die "case '$c': the commit tracks no suite $path"
      C_KIND+=(shell) ;;
    *)
      if [ "$(kind_at "$COMMIT" "${path%/}")" != tree ] ||
         ! grep -q '_test\.go$' < <(git -C "$ROOT" ls-tree --name-only "$COMMIT" -- "${path%/}/"); then
        die "case '$c' is neither a *.test.sh nor a Go package directory of the commit with tests; this script runs no other kind of test"
      fi
      [ -n "$name" ] || die "case '$c': a Go case names its test, as <package dir>#<Test>"
      path="${path%/}"
      C_KIND+=(go) ;;
  esac
  C_PATH+=("$path"); C_NAME+=("$name")
done

if ! git -C "$ROOT" diff --quiet "$COMMIT" -- 2>/dev/null ||
   [ -n "$(git -C "$ROOT" ls-files --others --exclude-standard 2>/dev/null | head -n 1)" ]; then
  echo "$PROG: the working tree holds changes $(git -C "$ROOT" rev-parse --short "$COMMIT") lacks, and the run's tree is that commit, so they are not in it"
fi

git -C "$ROOT" worktree add --quiet --detach "$TREE" "$COMMIT" >/dev/null 2>&1 ||
  die "git could not make a worktree of $COMMIT at $TREE"
TMP_REAL="$(cd "${TMPDIR:-/tmp}" && pwd -P)"
printf '%s: the tree is %s (%s), at %s\n' "$PROG" "$(git -C "$TREE" rev-parse --short HEAD)" \
  "$(git -C "$TREE" log -1 --format=%s)" "$TREE"

# hermetic <command>... runs the command in the tree as the gate runs Go tests
# (see the header).
hermetic() {
  (
    unset "${!GC_@}" "${!BEADS_@}"
    export PATH="$TREE/tools/test-floor:$PATH" TMPDIR="$TMP_REAL"
    cd "$TREE" && "$@"
  )
}

declare -a EDIT_NAME=() EDIT_PATHS=()
if [ "${#CONTROL[@]}" -gt 0 ]; then EDIT_NAME+=(control); EDIT_PATHS+=("${CONTROL[*]}"); fi
for i in "${!MUT_PATH[@]}"; do EDIT_NAME+=("mutant-$((i + 1))"); EDIT_PATHS+=("${MUT_PATH[$i]}"); done

# apply <edit-index> stages the edit in the tree.
apply() {
  local e="$1" p
  if [ "${EDIT_NAME[$e]}" = control ]; then
    for p in "${CONTROL[@]}"; do
      if [ -n "$(kind_at "$BASE" "$p")" ]; then
        git -C "$TREE" checkout --quiet "$BASE" -- "$p" || return 1
      else
        git -C "$TREE" rm --quiet -- "$p" || return 1
      fi
    done
  else
    local i=$(( ${EDIT_NAME[$e]#mutant-} - 1 ))
    cat "$WORK/edits/$i" >"$TREE/${MUT_PATH[$i]}" || return 1
    git -C "$TREE" add -- "${MUT_PATH[$i]}" || return 1
  fi
}

# viable <edit-index> <file> checks the applied edit builds, writing why not to
# the file (see the header).
viable() {
  local e="$1" why="$2" p go=0
  for p in ${EDIT_PATHS[$e]}; do
    case "$p" in *.go|go.mod|go.sum|*/go.mod|*/go.sum) go=1 ;; esac
    [ -f "$TREE/$p" ] || continue
    case "$p" in
      *.sh) ;;
      *) grep -qE '^#!.*[/ ](ba)?sh([[:space:]]|$)' < <(head -n 1 "$TREE/$p") || continue ;;
    esac
    bash -n "$TREE/$p" >"$why" 2>&1 || { sed -i.bak "1s|^|bash -n $p: |" "$why"; rm -f "$why.bak"; return 1; }
  done
  if [ "$go" -eq 1 ]; then
    hermetic go build ./... >"$why" 2>&1 || { sed -i.bak '1s|^|go build ./...: |' "$why"; rm -f "$why.bak"; return 1; }
  fi
  return 0
}

# go_run_regex <name> anchors each part of a test's name for -run.
go_run_regex() {
  local part out="" IFS=/
  for part in $1; do
    part="$(printf '%s' "$part" | sed 's/[][\.*^$+?(){}|]/\\&/g')"
    out="${out:+$out/}^$part\$"
  done
  printf '%s' "$out"
}

# go_read <json> <name> prints build, failed, passed, skipped or none.
go_read() {
  jq -nrR --arg t "$2" '
    [inputs | fromjson? // empty] as $e
    | if any($e[]; .Action == "build-fail" or (.Action == "fail" and (.FailedBuild // "") != "")) then "build"
      else [$e[] | select(.Test == $t) | .Action] as $a
        | if any($a[]; . == "fail") then "failed"
          elif any($a[]; . == "pass") then "passed"
          elif any($a[]; . == "skip") then "skipped"
          else "none" end
      end' <"$1"
}

# run_edit <tag> runs every case in the tree as it stands, leaving each case's
# result in RES[<tag>,<case>] as passed, failed, skipped, build, none or norun,
# and each output in $WORK/out/<tag>.<n>.
declare -A RES=() SUITE_RC=()
mkdir "$WORK/out" || die "cannot make $WORK/out"
run_edit() {
  local tag="$1" i out rc r
  SUITE_RC=()
  for i in "${!CASES[@]}"; do
    out="$WORK/out/$tag.$i"
    if [ "${C_KIND[$i]}" = shell ]; then
      local key="${C_PATH[$i]}"
      if [ -z "${SUITE_RC[$key]:-}" ]; then
        (cd "$TREE" && tools/run-tests.sh --only "$key") >"$WORK/out/$tag.suite.$i" 2>&1
        SUITE_RC[$key]="$?:$WORK/out/$tag.suite.$i"
      fi
      rc="${SUITE_RC[$key]%%:*}"
      cp "${SUITE_RC[$key]#*:}" "$out"
      case "$rc" in 0) r=passed ;; 1) r=failed ;; *) r=norun ;; esac
    else
      hermetic go test -race -json -count=1 -run "$(go_run_regex "${C_NAME[$i]}")" "./${C_PATH[$i]}" >"$out" 2>"$out.err"
      r="$(go_read "$out" "${C_NAME[$i]}")" || r=none
    fi
    RES["$tag,$i"]="$r"
  done
}

# dump <file> prints the part of a failed suite's report that holds its logs,
# from the runner's ===== N failed ===== line on, which covers each part of a
# suite that declares parts.
dump() { awk '/^===== [0-9]+ failed =====$/ { found = 1 } found' "$1"; }

# fail_lines prints the failure lines of a report on stdin: those that open
# with one of the runner's markers, past the line number the runner puts before
# each line it lists from a cut log (see the header).
fail_lines() {
  awk '{ s = $0; sub(/^[0-9]+:/, "", s); sub(/^[[:space:]]+/, "", s) } s ~ /^(FAIL|not ok|✗)/'
}

# shell_reading <out> <label> reads a failed run's case (see the
# header), printing the reading and then the lines that decided it.
shell_reading() {
  local out="$1" label="$2" body cut=0
  body="$(dump "$out")"
  case "$body" in *" lines; failing markers, then tail)"*) cut=1 ;; esac
  local hits
  hits="$(printf '%s\n' "$body" | fail_lines | L="$label" awk 'index($0, ENVIRON["L"]) { print }')"
  if [ -n "$hits" ]; then
    echo killed; printf '%s\n' "$hits" | head -n 5
  elif [ "$cut" -eq 1 ]; then
    echo unread
  elif printf '%s\n' "$body" | L="$label" awk 'index($0, ENVIRON["L"]) { f = 1 } END { exit !f }'; then
    echo survived
  else
    echo "not run"
  fi
}

declare -A KILLS=()
report() { # <reading> <edit> <case> [<note>]
  printf '  %-10s  %-9s  %s\n' "$1" "$2" "$3"
  [ -z "${4:-}" ] || printf '%s\n' "$4" | sed 's/^/                           /'
  [ "$1" != killed ] || KILLS[$2]=$(( ${KILLS[$2]:-0} + 1 ))
}

echo "$PROG: the baseline, the tree as the commit has it"
run_edit base

declare -a ORDER=()
for e in "${!EDIT_NAME[@]}"; do
  name="${EDIT_NAME[$e]}"
  git -C "$TREE" reset --quiet --hard "$COMMIT" || die "cannot put the tree back to $COMMIT"
  apply "$e" || die "cannot apply $name to the tree"
  if [ "$name" = control ]; then
    echo "$PROG: the control puts back, as $(git -C "$ROOT" rev-parse --short "$BASE") has them: ${EDIT_PATHS[$e]}"
    git -C "$TREE" diff --cached --stat "$COMMIT" | sed 's/^/    /'
  else
    i=$(( ${name#mutant-} - 1 ))
    echo "$PROG: $name puts ${MUT_FILE[$i]} in ${MUT_PATH[$i]}"
    git -C "$TREE" diff --cached "$COMMIT" | sed 's/^/    /'
  fi
  if viable "$e" "$WORK/why.$e"; then
    run_edit "$e"
  else
    RES["$e,viable"]=no
  fi
  ORDER+=("$e")
done

echo "$PROG: readings"
for e in "${ORDER[@]}"; do
  name="${EDIT_NAME[$e]}"
  for i in "${!CASES[@]}"; do
    c="${CASES[$i]}" b="${RES[base,$i]}"
    if [ "$b" != passed ]; then
      case "$b" in
        build)   why="the baseline did not build" ;;
        skipped) why="the baseline skipped the test" ;;
        none)    why="the baseline ran no test of that name" ;;
        norun)   why="the baseline did not run: $(grep -m 1 'run-tests:' "$WORK/out/base.$i" 2>/dev/null)" ;;
        *)       why="the baseline failed" ;;
      esac
      report void "$name" "$c" "$why"
      continue
    fi
    if [ "${RES[$e,viable]:-}" = no ]; then
      report "not viable" "$name" "$c" "$(head -n 3 "$WORK/why.$e")"
      continue
    fi
    r="${RES[$e,$i]}" out="$WORK/out/$e.$i"
    case "${C_KIND[$i]}:$r" in
      *:passed) report survived "$name" "$c" ;;
      go:failed) report killed "$name" "$c" ;;
      go:build) report "not viable" "$name" "$c" "$(jq -nrR '[inputs | fromjson? // empty] | map(select(.Action == "build-output") | .Output) | join("")' <"$out" | head -n 3)" ;;
      go:skipped) report "not run" "$name" "$c" "go skipped the test" ;;
      go:*) report "not run" "$name" "$c" "go ran no test of that name${out:+$(head -n 2 "$out.err" | sed 's/^/: /' | tr -d '\n')}" ;;
      shell:norun) report "not run" "$name" "$c" "$(grep -m 1 'run-tests:' "$out")" ;;
      shell:failed)
        if [ -z "${C_NAME[$i]}" ]; then
          report killed "$name" "$c" "$(dump "$out" | fail_lines | head -n 5)"
        else
          reading="$(shell_reading "$out" "${C_NAME[$i]}")"
          report "$(head -n 1 <<<"$reading")" "$name" "$c" "$(tail -n +2 <<<"$reading")"
        fi ;;
    esac
  done
done

caught=1
for e in "${ORDER[@]}"; do
  name="${EDIT_NAME[$e]}" k="${KILLS[${EDIT_NAME[$e]}]:-0}"
  if [ "$name" = control ]; then
    [ "$k" -eq "${#CASES[@]}" ] || caught=0
    echo "$PROG: the control was killed by $k of ${#CASES[@]} cases"
  else
    [ "$k" -ge 1 ] || caught=0
    echo "$PROG: $name was killed by $k of ${#CASES[@]} cases"
  fi
done
[ "$caught" -eq 1 ]
