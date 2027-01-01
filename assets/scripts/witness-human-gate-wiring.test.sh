#!/usr/bin/env bash
# The witness's prompt carries no `gc mail send`, because the po's mailbox is
# not an escalation channel: what the witness reports is a finding, a bead.
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$HERE/../.."
PROMPT="$ROOT/agents/witness/prompt.template.md"
PASS=0; FAIL=0
ok()  { PASS=$((PASS + 1)); echo "ok   - $1"; }
bad() { FAIL=$((FAIL + 1)); echo "FAIL - $1"; }

[ -s "$PROMPT" ] || { echo "missing $PROMPT" >&2; exit 1; }

if grep -n 'gc mail send' "$PROMPT"; then
  bad "the prompt contains a bare 'gc mail send': findings are beads"
else
  ok "no bare 'gc mail send' anywhere in the prompt"
fi

echo
echo "witness-human-gate-wiring: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
