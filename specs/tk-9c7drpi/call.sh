#!/usr/bin/env bash
# call.sh <writer> <run-dir> [<system-prompt-file>]: one clean single-turn model
# call of <run-dir>/prompt.md, written to <run-dir>/out.json as Claude Code's
# JSON result ({"result": <text>, ...}). out.json is written only from a call
# that succeeded, so a run that has one is skipped and a batch can be run again
# after a failure. A failed call exits 1 and writes no out.json. Its err.txt,
# and Codex's events.jsonl, say why.
#
# <writer> is a Claude model id, or codex:<model> for a Codex model. Claude runs
# headless with no tools, user settings, hooks, MCP servers, slash commands,
# session record or inherited environment, from an empty directory, with the
# system prompt file as its whole system prompt. Codex runs with no daemon,
# session record, apps or hooks, read-only, from an empty directory and with
# stdin closed; Gas City starts a Codex agent with its prompt as the first
# message, so the system prompt file goes at the head of the one message.
#
# BRIEF_TEST_CLAUDE names the claude command to run (default: claude), such as
# a wrapper that picks the account a run goes on. BRIEF_TEST_CODEX_HOME is the
# HOME that holds the Codex login (default: the user's home from the password
# database).
set -u
writer=$1 run=$2 sys=${3:-}
# The Claude call runs from an empty directory, where a relative run path
# names nothing.
case $run in /*) ;; *) run=$PWD/$run ;; esac
prompt="$run/prompt.md" out="$run/out.json" part="$run/out.json.part"
[ -s "$out" ] && jq -e '(.result // "") | length > 0' "$out" >/dev/null 2>&1 && exit 0
empty=$(mktemp -d "${TMPDIR:-/tmp}/brief-test-cwd.XXXXXX") || exit 1
trap 'rmdir "$empty" 2>/dev/null' EXIT
case "$writer" in
codex:*)
    model=${writer#codex:}
    text=$(if [ -n "$sys" ]; then cat "$sys"; printf '\n\n---\n\n'; fi; cat "$prompt")
    home=${BRIEF_TEST_CODEX_HOME:-$(perl -e 'print((getpwuid($<))[7])')}
    # An earlier call's last.txt would stand in for a reply this call never wrote.
    rm -f "$run/last.txt"
    env -i HOME="$home" PATH="$PATH" TMPDIR="${TMPDIR:-/tmp}" LANG=en_US.UTF-8 TERM=dumb \
        codex --no-daemon exec --ephemeral --skip-git-repo-check -s read-only \
        --disable apps --disable hooks --model "$model" -C "$empty" --json \
        -o "$run/last.txt" "$text" </dev/null >"$run/events.jsonl" 2>"$run/err.txt" || exit 1
    # An error event can be a reconnect the turn recovers from, so the turn's own
    # end decides.
    jq -e -n -R '[inputs | fromjson? | .type] | any(. == "turn.completed") and all(. != "turn.failed")' \
        "$run/events.jsonl" >/dev/null || exit 1
    [ -s "$run/last.txt" ] || exit 1
    jq -n --rawfile r "$run/last.txt" --arg m "$model" '{result: $r, model: $m}' >"$part" || exit 1
    ;;
*)
    args=(-p --safe-mode --restricted --strict-mcp-config --disable-slash-commands
        --no-session-persistence --permission-prompts none --tools ""
        --model "$writer" --max-turns 1 --output-format json)
    [ -n "$sys" ] && args+=(--system-prompt "$(cat "$sys")")
    (cd "$empty" && env -i HOME="$HOME" PATH="$PATH" TMPDIR="${TMPDIR:-/tmp}" \
        LANG=en_US.UTF-8 TERM=dumb "${BRIEF_TEST_CLAUDE:-claude}" "${args[@]}" \
        <"$prompt" >"$part" 2>"$run/err.txt") || exit 1
    # Claude Code reports an API error as a result with is_error set.
    jq -e '.is_error != true and ((.result // "") | length > 0)' "$part" >/dev/null 2>&1 || exit 1
    ;;
esac
mv "$part" "$out"
