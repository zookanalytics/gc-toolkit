#!/usr/bin/env bash
# Hermetic test: the gascity-keeper sub-pack's pr-prep hands a bead back to the
# keeper with its notice and never writes a route, and the gh command it hands
# back names the fork's owner.
#
# mol-upstream-gc-pr-prep's hand-backs are read in its text: no write of
# gc.routed_to, and every mail to the keeper requests its turn. pr-prep's block
# that builds the gh commands is extracted from the formula as Python's tomllib
# decodes it, rendered as a pour renders it, and run in a fork checkout against
# a stub gc, once for each origin URL shape it parses, under the runner's own
# sed, which on macOS is BSD sed. The gh_pr_command it stores names the fork's
# owner in --head.
# formula-git-rig.test.sh runs pr-prep's workspace-setup hand-back. No live
# city, store or network.
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
PRPREP_TOML="$ROOT/packs/gascity-keeper/formulas/mol-upstream-gc-pr-prep.toml"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-keeper-hand-back-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

PASS=0; FAIL=0
# shellcheck source=test-harness.sh
. "$HERE/test-harness.sh"   # ok, bad, eq, has, hasnt and tomllib_python
[ -s "$PRPREP_TOML" ] || { echo "formula not found: $PRPREP_TOML" >&2; exit 1; }
if ! PY="$(tomllib_python)"; then
  echo "skip - keeper hand-backs: $PY"
  exit 0
fi

# step_block <toml> <step id> <text> : the step's one bash block that holds
# <text>, as the agent reads it. It fails unless exactly one block does.
cat > "$TMP/block.py" <<'PY'
import re
import sys
import tomllib

with open(sys.argv[1], "rb") as f:
    formula = tomllib.load(f)
steps = [s for s in formula.get("steps") or [] if s.get("id") == sys.argv[2]]
if len(steps) != 1:
    sys.exit(f"{sys.argv[2]}: {len(steps)} steps by that id")
blocks = [b for b in re.findall(r"```bash\n(.*?)```", steps[0].get("description", ""), re.S)
          if sys.argv[3] in b]
if len(blocks) != 1:
    sys.exit(f"{sys.argv[2]}: {len(blocks)} bash blocks hold {sys.argv[3]!r}")
sys.stdout.write(blocks[0])
PY
step_block() { "$PY" "$TMP/block.py" "$@"; }

# The stub gc logs each call on one line and succeeds.
BIN="$TMP/bin"; mkdir -p "$BIN"
cat > "$BIN/gc" <<'GC'
#!/usr/bin/env bash
printf '%s\n' "$*" | tr '\n' ' ' >> "$LOG"; echo >> "$LOG"
exit 0
GC
chmod +x "$BIN/gc"

# render <block file> : the block as a pour renders it.
render() {
  sed -e 's|{{issue}}|tk-iss|g' -e 's|{{origin_remote}}|origin|g' -e 's|{{upstream_branch}}|main|g' "$1"
}

echo "── the keeper pack writes no route ──"
eq "$(grep -c 'gc\.routed_to' "$PRPREP_TOML" || true)" 0 "${PRPREP_TOML##*/}: no step writes gc.routed_to"
eq "$(grep -c 'takeaway' "$PRPREP_TOML" || true)" 0 "${PRPREP_TOML##*/}: no step parks the bead on a headline"

echo "── mol-upstream-gc-pr-prep: every mail to the keeper is its notice ──"
MAILS=$(grep -c 'gc mail send "\$REQUESTING_KEEPER"' "$PRPREP_TOML" || true)
[ "$MAILS" -ge 5 ] && ok "pr-prep: each hand-back mails the keeper ($MAILS mails)" || bad "pr-prep: each hand-back mails the keeper (found $MAILS)"
eq "$(grep 'gc mail send "\$REQUESTING_KEEPER"' "$PRPREP_TOML" | grep -cv -- ' --notify ' || true)" 0 \
  "pr-prep: every mail to the keeper requests its turn"
eq "$(grep -c 'gc session nudge' "$PRPREP_TOML" || true)" 0 "pr-prep: the hand-back notifies by mail, not by a nudge"

echo "── mol-upstream-gc-pr-prep: the gh command names the fork's owner ──"
# git reads no global or system config here, because get-url applies its
# insteadOf rewrites, which could hand the block the other URL shape.
if step_block "$PRPREP_TOML" prepare-pr-handoff 'FORK_OWNER=' > "$TMP/pr-cmd.tmpl"; then
  render "$TMP/pr-cmd.tmpl" > "$TMP/pr-cmd.sh"
  case "$(cat "$TMP/pr-cmd.sh")" in
    *'{{'*) bad "pr-prep: the gh command block renders with every placeholder filled" ;;
    *)      ok "pr-prep: the gh command block renders with every placeholder filled" ;;
  esac
  while read -r shape url; do
    d="$TMP/pr-cmd-$shape"; mkdir -p "$d"; : > "$d/gc.log"
    ( export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null
      git init -q -b upstream-pr/abc1234 "$d/fork" && git -C "$d/fork" remote add origin "$url" &&
        cd "$d/fork" && env PATH="$BIN:$PATH" LOG="$d/gc.log" bash "$TMP/pr-cmd.sh" ) >"$d/out" 2>&1
    eq "$(cat "$d/out")" "" "pr-prep/$shape: the block runs without an error"
    has "$(cat "$d/gc.log")" "gh_pr_command=gh pr create --repo gastownhall/gascity --base main --head zookanalytics:upstream-pr/abc1234 --title " \
      "pr-prep/$shape: the stored gh_pr_command's --head names the fork's owner"
  done <<'URLS'
git@ git@github.com:zookanalytics/gascity.git
https https://github.com/zookanalytics/gascity.git
URLS
else
  bad "pr-prep: prepare-pr-handoff holds the block that builds the gh commands"
fi

echo "-----"
echo "keeper-hand-back: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
