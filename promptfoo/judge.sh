#!/usr/bin/env bash
# judge.sh: the grader promptfooconfig.yaml and proofs.yaml name for their
# llm-rubric checks. One clean Claude run on promptfoo's grading prompt, its
# first argument, which holds the scenario's judge and the output to grade. The
# provider's options, its second argument, name the city's Claude provider whose
# command starts the run, so a grading takes the account the city's sessions
# take, and the model it runs. It starts Claude as launch.sh starts a Claude run,
# and prints the grader's answer for promptfoo to parse. SCENARIO_USAGE_LOG
# works as launch.sh says.
set -uo pipefail

provider="$(jq -r '.config.provider // ""' <<<"$2")"
model="$(jq -r '.config.model // ""' <<<"$2")"
[ -n "$provider" ] && [ -n "$model" ] ||
  { echo "judge: the grader's options name no provider or no model" >&2; exit 2; }
spec="$(gc config explain --provider "$provider" --json)" ||
  { echo "judge: gc config explain could not resolve the provider $provider" >&2; exit 2; }
[ "$(jq -r '.builtin_ancestor // ""' <<<"$spec")" = claude ] ||
  { echo "judge: the provider $provider does not start Claude" >&2; exit 2; }
command="$(jq -r '.resolved.command // ""' <<<"$spec")"
[ -n "$command" ] || command=claude
command -v "$command" >/dev/null ||
  { echo "judge: the provider $provider's command, $command, is not on PATH" >&2; exit 2; }

# The grading starts in the user's own home, as launch.sh's runs do.
keep=(HOME="$(perl -e 'print((getpwuid($<))[7])')" PATH="$PATH" TMPDIR="${TMPDIR:-/tmp}" LANG=en_US.UTF-8)

work="$(mktemp -d "${TMPDIR:-/tmp}/judge.XXXXXX")" || exit 2
trap 'rm -rf "$work"' EXIT
cd "$work" || exit 2
printf '%s' "$1" |
  env -i "${keep[@]}" \
    perl -e 'alarm shift; exec @ARGV' 300 \
    "$command" -p --safe-mode --restricted --strict-mcp-config --disable-slash-commands \
    --no-session-persistence --tools "" --model "$model" --output-format json >out.json 2>err.txt
rc=${PIPESTATUS[1]}
if [ "$rc" -ne 0 ] || ! jq -e '.is_error == false and (.result | length > 0)' out.json >/dev/null 2>&1; then
  { echo "judge: claude run failed (exit $rc)"; head -c 2000 out.json; head -c 2000 err.txt; } >&2
  exit 1
fi
if ! jq -e --arg m "$model" '.modelUsage // {} | has($m)' out.json >/dev/null; then
  echo "judge: the grading asked for $model and its result names $(jq -r '.modelUsage // {} | keys | join(", ")' out.json)" >&2
  exit 1
fi
[ -z "${SCENARIO_USAGE_LOG:-}" ] ||
  jq -c '{judge: true, ms: .duration_ms, usage}' out.json >>"$SCENARIO_USAGE_LOG"
jq -r '.result' out.json
