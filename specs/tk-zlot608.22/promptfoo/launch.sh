#!/usr/bin/env bash
# launch.sh: the exec provider promptfooconfig.yaml names. One run of a lesson
# scenario on its agent class: the class's prompt as rendered at SCENARIO_REF,
# with the lesson's anchored rule taken out in the "without" arm, then the
# scenario's task. promptfoo passes the task, the provider's options and the
# test's context as the three arguments.
#
# The run starts clean on the machine's own logins. Claude runs in the account's
# home under --safe-mode, which keeps the login and turns off CLAUDE.md, skills,
# plugins, hooks and MCP servers, with no tools. Codex runs in the home that
# holds its login, ephemeral and read-only, with apps and hooks off. No login is
# copied anywhere.
#
# Environment: SCENARIO_REPO (a checkout of this repository) and SCENARIO_REF
# (the commit whose instructions the run takes). SCENARIO_USAGE_LOG, when set,
# names a file each run appends its token usage to, because promptfoo keeps
# only the text an exec provider prints.
set -uo pipefail

task="$1"
arm="$(jq -r '.config.arm' <<<"$2")"
cli="$(jq -r '.vars.cli' <<<"$3")"
role="$(jq -r '.vars.role' <<<"$3")"
model="$(jq -r '.vars.model' <<<"$3")"
lesson="$(jq -r '.vars.lesson' <<<"$3")"
: "${SCENARIO_REPO:?}" "${SCENARIO_REF:?}"

work="$(mktemp -d "${TMPDIR:-/tmp}/scenario.XXXXXX")" || exit 2
trap 'rm -rf "$work"' EXIT

git -C "$SCENARIO_REPO" show "$SCENARIO_REF:generated/seed-audit/agents/$role.render.md" >"$work/role.md" ||
  { echo "launch: no render of $role at $SCENARIO_REF" >&2; exit 2; }
if [ "$arm" = without ]; then
  # A rule is its anchor comment, which can span lines up to "-->", and the
  # bullet after it, up to the next blank line, which goes with it.
  awk -v id="$lesson" '
    state == 0 && index($0, "<!-- rule:" id " ") == 1 { found = 1; state = 1 }
    state == 1 { if (index($0, "-->")) state = 2; next }
    state == 2 { if ($0 ~ /^[[:space:]]*$/) state = 0; next }
    { print }
    END { exit found ? 0 : 1 }' "$work/role.md" >"$work/role.arm.md" ||
    { echo "launch: rule $lesson not in $role at $SCENARIO_REF" >&2; exit 2; }
else
  cp "$work/role.md" "$work/role.arm.md"
fi

# A task line "<<skill:NAME>>" stands for the skill NAME's text as SCENARIO_REF
# holds it, where the scenario's agent loaded that skill.
task="$(printf '%s\n' "$task" | perl -pe '
  if (/^<<skill:([a-z0-9-]+)>>$/) {
    $_ = `git -C "$ENV{SCENARIO_REPO}" show "$ENV{SCENARIO_REF}:skills/$1/SKILL.md"`;
    die "launch: no skill $1 at $ENV{SCENARIO_REF}\n" if $?;
  }')" || exit 2

cd "$work" || exit 2
limit=900 # seconds; a hung CLI fails its run instead of holding the eval
case "$cli" in
  claude)
    printf '%s' "$task" |
      env -i HOME="$HOME" PATH="$(dirname "$(command -v claude)"):/usr/bin:/bin" TMPDIR="${TMPDIR:-/tmp}" LANG=en_US.UTF-8 \
        perl -e 'alarm shift; exec @ARGV' "$limit" \
        claude -p --safe-mode --restricted --strict-mcp-config --disable-slash-commands \
        --no-session-persistence --tools "" --model "$model" \
        --append-system-prompt "$(cat role.arm.md)" --output-format json >out.json 2>err.txt
    # A run that did not answer, such as one whose login failed, is an error
    # promptfoo counts apart, never an output its judge could pass.
    if ! jq -e '.is_error == false and (.result | length > 0)' out.json >/dev/null 2>&1; then
      { echo "launch: claude run failed"; head -c 2000 out.json; head -c 2000 err.txt; } >&2
      exit 1
    fi
    [ -z "${SCENARIO_USAGE_LOG:-}" ] ||
      jq -c --arg l "$lesson" --arg a "$arm" '{lesson: $l, arm: $a, cli: "claude", ms: .duration_ms, usage}' out.json >>"$SCENARIO_USAGE_LOG"
    jq -r '.result' out.json
    ;;
  codex)
    codex_home="$(perl -e 'print((getpwuid($<))[7])')"
    codex_bin="$(command -v codex)"
    env -i HOME="$codex_home" PATH="$(dirname "$codex_bin"):/usr/bin:/bin" TMPDIR="${TMPDIR:-/tmp}" LANG=en_US.UTF-8 \
      perl -e 'alarm shift; exec @ARGV' "$limit" \
      "$codex_bin" --no-daemon exec -m "$model" --ephemeral --skip-git-repo-check -s read-only \
      --disable apps --disable hooks --json "$(cat role.arm.md)

$task" </dev/null >events.jsonl 2>err.txt
    rc=$?
    reply="$(jq -rs '[.[] | select(.type == "item.completed" and .item.type == "agent_message") | .item.text] | last // ""' events.jsonl 2>/dev/null)"
    # Codex writes each message as it comes, so a run cut off before its turn
    # completed can leave a message that is not its answer.
    if [ "$rc" -ne 0 ] || [ -z "$reply" ] ||
      ! jq -es 'any(.[]; .type == "turn.completed")' events.jsonl >/dev/null 2>&1 ||
      jq -es 'any(.[]; .type == "turn.failed" or .type == "error")' events.jsonl >/dev/null 2>&1; then
      { echo "launch: codex run failed (exit $rc)"; tail -c 2000 events.jsonl; head -c 2000 err.txt; } >&2
      exit 1
    fi
    # These scenarios give the agent no tools, but Codex keeps tools of its own,
    # such as its shell, and the account's settings can add MCP servers. Either
    # can read a file outside the run, a scenario's judge included. A message,
    # reasoning and the plan read nothing, so any other item, a kind this check
    # does not know included, refuses the run.
    used="$(jq -rs '[.[] | select((.type // "") | startswith("item.")) | .item.type // "unnamed"
      | select(IN("agent_message", "reasoning", "todo_list") | not)] | unique | join(", ")' events.jsonl 2>/dev/null)" ||
      used="events it could not read"
    if [ -n "$used" ]; then
      echo "launch: the codex run used a tool ($used), which a scenario with no tools refuses" >&2
      exit 1
    fi
    [ -z "${SCENARIO_USAGE_LOG:-}" ] ||
      jq -cs --arg l "$lesson" --arg a "$arm" '{lesson: $l, arm: $a, cli: "codex", usage: ([.[] | select(.type == "turn.completed") | .usage] | last)}' events.jsonl >>"$SCENARIO_USAGE_LOG"
    printf '%s\n' "$reply"
    ;;
  *) echo "launch: unknown cli $cli" >&2; exit 2 ;;
esac
