#!/usr/bin/env bash
# The polecat's two tiers for blocked work: mail carries a blocker to the
# witness, an agent peer that can resolve it, and human-gate.sh files a human
# gate on the work bead, which spends a person. The patrol-scoped ban on bare
# `gc mail send` (see witness-human-gate-wiring.test.sh) does not reach the
# polecat: a patrol tops the agent tier with no peer to mail, a worker has one.
# So neither the doctrine nor mol-polecat-work bans mail outright.
#
# A gate is an event of its run, so the doctrine's human-gate.sh call declares
# no quiet window.
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$HERE/../.."
DOCTRINE="$ROOT/template-fragments/polecat-doctrine.template.md"
FORMULA="$ROOT/formulas/mol-polecat-work.toml"
PASS=0; FAIL=0
ok()  { PASS=$((PASS + 1)); echo "ok   - $1"; }
bad() { FAIL=$((FAIL + 1)); echo "FAIL - $1"; }

[ -s "$DOCTRINE" ] || { echo "missing $DOCTRINE" >&2; exit 1; }
[ -s "$FORMULA" ]  || { echo "missing $FORMULA" >&2; exit 1; }

if grep -qi 'mail budget is zero' "$DOCTRINE" "$FORMULA"; then
  bad "the doctrine or mol-polecat-work bans mail again — that routes worker blockers to a human"
else
  ok "neither the doctrine nor mol-polecat-work bans mail outright"
fi

CALLS=$(grep -n '"\$SCRIPTS/human-gate\.sh"' "$DOCTRINE")
if printf '%s\n' "$CALLS" | grep -q -e '--quiet-window'; then
  bad "a doctrine call declares a quiet window; a decline is an event of its run, and a window would mute the next one"
else
  ok "no doctrine call declares a quiet window"
fi

echo
echo "polecat-human-gate-wiring: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
