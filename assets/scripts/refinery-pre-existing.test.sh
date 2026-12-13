#!/usr/bin/env bash
# Hermetic test for refinery-pre-existing.sh, the refinery's path for a failed
# check already red on the target. Runs the real script against real git
# repositories and a fake gc and gctk (refinery-test-lib.sh), with a stub for
# preexisting-failure.sh that logs its calls.
# Proves:
#   - a failure already tracked is confirmed, nothing is filed, and the tracker
#     is marked on the bead at the prepared head and printed;
#   - an untracked failure is filed with its key and its evidence, then marked;
#   - a lint finding is keyed by its linter alone, and a linter's tracker
#     passes only a flagged file one of its sightings names, so a finding the
#     branch adds in a file the target does not flag lands nothing while that
#     tracker is open, and a sightings read that does not answer lands
#     nothing; that holds for a tracker the filing prints because another gate
#     filed it after the lookup, and a tracker this call files names the file;
#     a sighting names the file by its whole repo-relative path, so a longer
#     path that holds it, whatever character joins them, or another
#     checkout's absolute path, is none, and the path set off by backticks,
#     a line number or the punctuation that ends a phrase is one;
#     a placeholder left for the flagged file is a usage error;
#   - a rework child's mark goes on the anchor it names;
#   - a failure whose tracker is the bead itself, or the anchor a rework child
#     lands for, lands nothing, and nothing is marked;
#   - a lookup that does not answer, a filing that does not land, or a failure
#     given no evidence lands nothing, and nothing is marked;
#   - a mark that does not land leaves the landing going ahead;
#   - a bead whose branch the refinery's tree does not hold gets no write.
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-refinery-pre-existing-test.XXXXXX")"
TMP="$(cd "$TMP" && pwd -P)"
trap 'rm -rf "$TMP"' EXIT
# shellcheck source=refinery-test-lib.sh
. "$HERE/refinery-test-lib.sh"

fresh() {
  rm -rf "${TMP:?}"/*
  rt_init refinery-pre-existing.sh
  cat > "$SUT/preexisting-failure.sh" <<'PF'
#!/usr/bin/env bash
echo "preexisting-failure $*" >> "$LOGS/scripts.log"
case "$1" in
  key) echo "$3" ;;
  find) [ -z "${PF_FIND_RC:-}" ] || exit "$PF_FIND_RC"; echo "${PF_FOUND:-}" ;;
  file)
    [ -z "${PF_FILE_RC:-}" ] || exit "$PF_FILE_RC"
    # PF_FILED is a tracker another gate filed after the lookup: the filing
    # prints it and files nothing, as preexisting-failure.sh's file does.
    [ -z "${PF_FILED:-}" ] || { echo "$PF_FILED"; exit 0; }
    printf '%s\n' "$4" > "$LOGS/filed.txt"
    jq --arg k "$2" --arg d "$4" '. + [{id: "tk-filed", status: "open", issue_type: "bug",
      title: ("Pre-existing failure: " + $k), description: $d, notes: "", metadata: {failure_key: $k}}]' \
      "$STORE" > "$STORE.n" && mv "$STORE.n" "$STORE"
    echo "tk-filed" ;;
esac
PF
  chmod +x "$SUT/preexisting-failure.sh"
  branch_with polecat/a a.txt >/dev/null
  work a polecat/a
  prepared a polecat/a
  HEAD_A=$(git -C "$HOME_DIR/worktrees/a" rev-parse HEAD)
}
run() { OUT=$(printf '%s\n' "${EVIDENCE-FAIL: TestFoo (pkg/x)}" | "$SUT/refinery-pre-existing.sh" "$@" 2>"$TMP/err"); RC=$?; ERR=$(cat "$TMP/err"); }

echo "# a failure already tracked is confirmed and marked"
fresh
PF_FOUND=tk-old run --bead a --check test --test TestFoo
eq "$RC" 0 "the path exits 0, so the landing goes ahead"
eq "$OUT" "tk-old" "it prints the tracker"
hasnt "$(logged scripts)" "preexisting-failure file" "nothing is filed"
has "$(logged gctk)" "rig pre-existing test --bead a --commit $HEAD_A --tracker tk-old" "the tracker is marked on the bead at the prepared head"
has "$(logged gctk)" "rig pre-existing ran in $HOME_DIR/worktrees/a" "…in the prepared tree"

echo "# an untracked failure is filed with its evidence, then marked"
fresh
run --bead a --check lint --lint shellcheck assets/scripts/x.sh
eq "$RC" 0 "the path exits 0"
eq "$OUT" "tk-filed" "it prints the new tracker"
eq "$(grep '^preexisting-failure key' "$LOGS/scripts.log")" "preexisting-failure key --lint shellcheck" "the key comes from the script, from the linter alone"
has "$(cat "$LOGS/filed.txt")" "Observed on main in assets/scripts/x.sh while the refinery merged a" "the filing names the flagged file"
has "$(cat "$LOGS/filed.txt")" "FAIL: TestFoo (pkg/x)" "the filing carries the evidence"
has "$(cat "$LOGS/filed.txt")" "while the refinery merged a" "…and where it was seen"
has "$(logged gctk)" "--tracker tk-filed" "the new tracker is marked"

echo "# a linter's tracker passes only the files its sightings name"
# lint_tracker <description> <notes> [<comment>...] — the linter's open tracker,
# tk-lint, with the sightings given.
lint_tracker() {
  local d="$1" n="$2"; shift 2
  put "$(jq -nc --arg d "$d" --arg n "$n" '{id: "tk-lint", status: "open", issue_type: "bug",
    title: "Pre-existing failure: shellcheck", description: $d, notes: $n,
    metadata: {failure_key: "shellcheck"}, comments: $ARGS.positional}' --args "$@")"
}
fresh
lint_tracker $'Observed on main.\nIn ./assets/scripts/old.sh line 12:\n  cp -r "$a" "$b"' "" \
  "Also observed on main while starting tk-x: assets/scripts/seen.sh, line 4"
PF_FOUND=tk-lint run --bead a --check lint --lint shellcheck assets/scripts/new.sh:3:1
eq "$RC" 1 "a file no sighting names exits 1, though the linter's tracker is open"
eq "$OUT" "" "…prints no tracker"
hasnt "$(logged gctk)" "rig pre-existing" "…marks nothing"
has "$ERR" "no sighting on it names assets/scripts/new.sh" "…names the file no sighting names"
has "$ERR" "send it back as a failure its branch caused" "…and says to send the work back"
PF_FOUND=tk-lint run --bead a --check lint --lint shellcheck ./assets/scripts/old.sh:12:5
eq "$RC/$OUT" "0/tk-lint" "a file the tracker's description names passes, however the linter spells it"
has "$(logged gctk)" "rig pre-existing lint --bead a --commit $HEAD_A --tracker tk-lint" "…and is marked"
PF_FOUND=tk-lint run --bead a --check lint --lint shellcheck assets/scripts/seen.sh
eq "$RC/$OUT" "0/tk-lint" "a file a comment on the tracker names passes"
PF_FOUND=tk-lint run --bead a --check lint --lint shellcheck "$HOME_DIR/worktrees/a/assets/scripts/seen.sh:4"
eq "$RC/$OUT" "0/tk-lint" "a flagged file spelled from the prepared tree's path is read as the same file"
fresh
lint_tracker "Observed on main: assets/scripts/new.sh.orig and xassets/scripts/new.sh" \
  "Fixing assets/scripts/noted.sh first."
PF_FOUND=tk-lint run --bead a --check lint --lint shellcheck assets/scripts/new.sh
eq "$RC" 1 "a path that only begins or ends another one is not a sighting of the file"
PF_FOUND=tk-lint run --bead a --check lint --lint shellcheck assets/scripts/noted.sh
eq "$RC/$OUT" "0/tk-lint" "a file the tracker's notes name passes"
reset_logs
PF_FOUND=tk-lint STUB_COMMENTS_FAIL=1 run --bead a --check lint --lint shellcheck assets/scripts/noted.sh
eq "$RC" 1 "a sightings read that does not answer exits 1"
hasnt "$(logged gctk)" "rig pre-existing" "…marks nothing"
has "$ERR" "sightings of tk-lint did not read" "…and says the read did not answer"
reset_logs
PF_FILED=tk-lint run --bead a --check lint --lint shellcheck assets/scripts/new.sh
eq "$RC" 1 "a tracker the filing prints, filed by another gate after the lookup, passes only a file a sighting names"
hasnt "$(logged gctk)" "rig pre-existing" "…marks nothing"
has "$ERR" "no sighting on it names assets/scripts/new.sh" "…and names the file no sighting names"
reset_logs
PF_FOUND=tk-lint run --bead a --check lint --lint shellcheck "<the repo-relative path>"
eq "$RC" 2 "a placeholder left for the flagged file is a usage error, not a file no sighting names"
eq "$(logged scripts)$(logged gctk)" "" "…which looks nothing up and marks nothing"
hasnt "$ERR" "send it back" "…and never says to send the work back"
fresh
lint_tracker "Observed on main: packages/demo/assets/scripts/new.sh line 3" "" \
  "In $HOME_DIR/worktrees/a/assets/scripts/abs.sh line 2:" \
  "In /elsewhere/wt/assets/scripts/far.sh line 5:"
PF_FOUND=tk-lint run --bead a --check lint --lint shellcheck assets/scripts/new.sh
eq "$RC" 1 "a longer path that ends in the file names another file, so it is no sighting of it"
hasnt "$(logged gctk)" "rig pre-existing" "…marks nothing"
has "$ERR" "no sighting on it names assets/scripts/new.sh" "…and names the file no sighting names"
PF_FOUND=tk-lint run --bead a --check lint --lint shellcheck assets/scripts/abs.sh
eq "$RC/$OUT" "0/tk-lint" "a sighting spelled from the prepared tree's path names the file"
reset_logs
PF_FOUND=tk-lint run --bead a --check lint --lint shellcheck assets/scripts/far.sh
eq "$RC" 1 "a sighting spelled from another checkout's root is no sighting of the file"
hasnt "$(logged gctk)" "rig pre-existing" "…marks nothing"
fresh
lint_tracker "Observed on main: packages/demo+assets/scripts/new.sh line 4, assets/scripts/new.sh+old" \
  "Fixing scope@assets/scripts/new.sh first." \
  "In assets/scripts/new.sh./child line 2:" \
  "Also observed on main while starting tk-y: \`assets/scripts/tick.sh\`, assets/scripts/line.sh:7:3 and assets/scripts/end.sh."
PF_FOUND=tk-lint run --bead a --check lint --lint shellcheck assets/scripts/new.sh
eq "$RC" 1 "a longer path that holds the file is no sighting of it, whatever character joins them"
hasnt "$(logged gctk)" "rig pre-existing" "…marks nothing"
PF_FOUND=tk-lint run --bead a --check lint --lint shellcheck assets/scripts/tick.sh
eq "$RC/$OUT" "0/tk-lint" "a sighting in backticks names the file"
PF_FOUND=tk-lint run --bead a --check lint --lint shellcheck assets/scripts/line.sh
eq "$RC/$OUT" "0/tk-lint" "a sighting with a line number after a colon names the file"
PF_FOUND=tk-lint run --bead a --check lint --lint shellcheck assets/scripts/end.sh
eq "$RC/$OUT" "0/tk-lint" "a sighting that ends a sentence names the file"

echo "# a rework child's mark goes on its anchor"
fresh
work ch polecat/a '{"task_kind":"rework","anchor_bead":"an"}'
rm -rf "$HOME_DIR/worktrees/a"; git -C "$HOME_DIR" worktree prune
prepared ch polecat/a
PF_FOUND=tk-old run --bead ch --check test --test TestFoo
eq "$RC" 0 "the path exits 0"
has "$(logged gctk)" "rig pre-existing test --bead an " "the mark goes on the anchor"

echo "# a failure the bead was sent to fix lands nothing"
fresh
PF_FOUND=a run --bead a --check test --test TestFoo
eq "$RC" 1 "a tracker that is the bead itself exits 1"
eq "$OUT" "" "…prints no tracker"
hasnt "$(logged gctk)" "rig pre-existing" "…marks nothing"
has "$ERR" "send it back as a failure its branch caused" "…and says to send the work back"
fresh
work ch polecat/a '{"task_kind":"rework","anchor_bead":"an"}'
rm -rf "$HOME_DIR/worktrees/a"; git -C "$HOME_DIR" worktree prune
prepared ch polecat/a
PF_FOUND=an run --bead ch --check test --test TestFoo
eq "$RC" 1 "a tracker that is the anchor a rework child lands for exits 1"
hasnt "$(logged gctk)" "rig pre-existing" "…and marks nothing"

echo "# a lookup, a filing or evidence that is missing lands nothing"
fresh
PF_FIND_RC=1 run --bead a --check test --test TestFoo
eq "$RC" 1 "a lookup that does not answer exits 1"
hasnt "$(logged gctk)" "rig pre-existing" "…and marks nothing"
fresh
PF_FILE_RC=1 run --bead a --check test --test TestFoo
eq "$RC" 1 "a filing that does not land exits 1"
fresh
EVIDENCE="" run --bead a --check test --test TestFoo
eq "$RC" 1 "a failure given no evidence exits 1"
hasnt "$(logged scripts)" "preexisting-failure file" "…and files nothing"

echo "# a mark that does not land leaves the landing going ahead"
fresh
PF_FOUND=tk-old STUB_MARK_RC=1 run --bead a --check test --test TestFoo
eq "$RC" 0 "the path still exits 0"
has "$ERR" "the mark on a did not land" "it says the mark did not land"

echo "# a bead whose branch the refinery's tree does not hold gets no write"
fresh
branch_with polecat/b b.txt >/dev/null
work b polecat/b
PF_FOUND=tk-old run --bead b --check test --test TestFoo
eq "$RC" 1 "a bead this iteration did not prepare is refused"
hasnt "$(logged gctk)" "rig pre-existing" "nothing is marked"
run --bead a --check test
eq "$RC" 2 "no failure named is usage"

echo
echo "refinery-pre-existing: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
