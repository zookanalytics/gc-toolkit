#!/usr/bin/env bash
# Thin wiring check: the command the human-gate-withdraw fragment teaches stays
# runnable against human-gate.sh. A gate closed with a bare `gc bd close`
# carries no resolve reason, so the board reads it as a need nobody met. The
# fragment tells a role other than converse to withdraw its own gate through
# human-gate.sh, so its shell runs no bare close, and every flag it passes is
# one human-gate.sh parses.
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$HERE/../.."
FRAG="$ROOT/template-fragments/human-gate-withdraw.template.md"
HG="$HERE/human-gate.sh"
PASS=0; FAIL=0
ok()  { PASS=$((PASS + 1)); echo "ok   - $1"; }
bad() { FAIL=$((FAIL + 1)); echo "FAIL - $1"; }

for f in "$FRAG" "$HG"; do
  [ -s "$f" ] || { echo "missing $f" >&2; exit 1; }
done

# What an agent runs is the fragment's fenced shell, not its prose, which names
# the bare close only to rule it out.
CODE=$(awk '/^```/ { inb = !inb; next } inb' "$FRAG")
[ -n "$CODE" ] || bad "the fragment carries no fenced shell"

if printf '%s\n' "$CODE" | grep -qE 'bd close|--status[= ]closed|gate resolve'; then
  bad "the fragment's shell closes or resolves a gate itself"
else
  ok "the fragment's shell runs no bare close or resolve"
fi

# Every flag the fragment passes human-gate.sh is one it parses, so a renamed
# flag fails here rather than in an agent's hands.
LINE=$(printf '%s\n' "$CODE" | grep -F '"$SCRIPTS/human-gate.sh"')
if [ -z "$LINE" ]; then
  bad "the fragment no longer calls human-gate.sh"
else
  N=0
  for f in $(printf '%s\n' "$LINE" | grep -oE -- '--[a-z][a-z-]*' | sort -u); do
    N=$((N + 1))
    if grep -qE -- "^[[:space:]]*$f\)" "$HG"; then
      ok "human-gate.sh parses $f"
    else
      bad "human-gate.sh does not parse $f, which the fragment passes it"
    fi
  done
  [ "$N" -gt 0 ] || bad "the fragment calls human-gate.sh with no flags"
fi

echo
echo "human-gate-withdraw-wiring: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
