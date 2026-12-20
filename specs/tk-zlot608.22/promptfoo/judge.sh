#!/usr/bin/env bash
# judge.sh: the grader promptfooconfig.yaml names for its llm-rubric checks. One
# clean Claude Opus run on promptfoo's grading prompt, its first argument, which
# holds the scenario's judge and the output to grade. It starts as launch.sh
# starts a Claude run, and prints the grader's answer for promptfoo to parse.
# SCENARIO_USAGE_LOG works as launch.sh says.
set -uo pipefail

work="$(mktemp -d "${TMPDIR:-/tmp}/judge.XXXXXX")" || exit 2
trap 'rm -rf "$work"' EXIT
cd "$work" || exit 2
printf '%s' "$1" |
  env -i HOME="$HOME" PATH="$(dirname "$(command -v claude)"):/usr/bin:/bin" TMPDIR="${TMPDIR:-/tmp}" LANG=en_US.UTF-8 \
    perl -e 'alarm shift; exec @ARGV' 300 \
    claude -p --safe-mode --restricted --strict-mcp-config --disable-slash-commands \
    --no-session-persistence --tools "" --model claude-opus-5-5 --output-format json >out.json 2>err.txt
if ! jq -e '.is_error == false and (.result | length > 0)' out.json >/dev/null 2>&1; then
  { echo "judge: claude run failed"; head -c 2000 out.json; head -c 2000 err.txt; } >&2
  exit 1
fi
[ -z "${SCENARIO_USAGE_LOG:-}" ] ||
  jq -c '{judge: true, ms: .duration_ms, usage}' out.json >>"$SCENARIO_USAGE_LOG"
jq -r '.result' out.json
