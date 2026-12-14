#!/usr/bin/env bash
# Hermetic test: a formula step that creates a git worktree names the rig by
# path, so the session's cwd never chooses the repository.
#
# A static guard scans formulas/ and packs/*/formulas/ and fails on any bare
# `git worktree add`, so a new site cannot land without -C. Positive controls
# show each detector flags the bare shapes, so a green guard is not a detector
# that matches nothing. No live city, store, or network.
#
# run-tests-scope: tree
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
REBASE_TOML="$ROOT/packs/gascity-keeper/formulas/mol-upstream-gc-rebase.toml"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-formula-worktree-rig-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

PASS=0; FAIL=0
ok()  { PASS=$((PASS + 1)); echo "ok   - $1"; }
bad() { FAIL=$((FAIL + 1)); echo "FAIL - $1${2:+ ($2)}"; }
eq()  { if [ "$1" = "$2" ]; then ok "$3"; else bad "$3" "got '$1' want '$2'"; fi; }

[ -s "$REBASE_TOML" ] || { echo "formula not found: $REBASE_TOML" >&2; exit 1; }

# bare_git <file>: the first argument of every git invocation that does not
# start with -C, outside comment lines. Empty means each call names its repo.
bare_git() {
  awk '
    /^[[:space:]]*#/ { next }
    {
      line = $0
      while (match(line, "(^|[^-.A-Za-z0-9_/])git[[:space:]]+[^[:space:]]+")) {
        n = split(substr(line, RSTART, RLENGTH), w, "[[:space:]]+")
        if (w[n] != "-C") print w[n]
        line = substr(line, RSTART + RLENGTH)
      }
    }' "$1" | tr '\n' ' '
}

# bare_adds <file>...: file:line of every `git worktree add` without -C,
# outside comment lines.
bare_adds() {
  awk '
    /^[[:space:]]*#/ { next }
    match($0, "(^|[^-.A-Za-z0-9_/])git[[:space:]]+worktree[[:space:]]+add([^-A-Za-z0-9_]|$)") { print FILENAME ":" FNR }
  ' "$@"
}

# --- Guard: no formula runs a bare `git worktree add`. -------------------------
echo "── guard ──"
cat > "$TMP/detector.sh" <<'SAMPLE'
X=$(git rev-parse HEAD)
git worktree add "$W" --detach main
see `git worktree add` in prose
git -C "$R" worktree add "$W" --detach main
P="$(git -C "$R" rev-parse --git-common-dir)/x"
# git fetch inside a comment is not a call
SAMPLE
# Positive controls: each detector flags the bare shapes and passes the -C ones,
# so a green guard below is not a detector that matches nothing.
eq "$(bare_git "$TMP/detector.sh")" "rev-parse worktree worktree " \
  "detector: bare_git reports each bare call and skips -C calls, comments and --git-* flags"
eq "$(bare_adds "$TMP/detector.sh" | sed 's|.*:||' | tr '\n' ' ')" "2 3 " \
  "detector: bare_adds flags a bare add in code and in prose, never the -C form"

FILES=()
for f in "$ROOT"/formulas/*.toml "$ROOT"/packs/*/formulas/*.toml; do
  [ -f "$f" ] && FILES+=("$f")
done
case " ${FILES[*]} " in
  *" $REBASE_TOML "*) ok "guard: the scan covers ${REBASE_TOML#"$ROOT"/}" ;;
  *)                  bad "guard: the scan covers ${REBASE_TOML#"$ROOT"/}" ;;
esac
eq "$(bare_adds "${FILES[@]}" | sed "s|^$ROOT/||" | tr '\n' ' ')" "" \
  "guard: no formula in formulas/ or packs/*/formulas/ runs a bare git worktree add"

echo "-----"
echo "formula-worktree-rig: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
