#!/usr/bin/env bash
# launch.sh: the exec provider promptfooconfig.yaml names. One run of a lesson
# scenario on its agent class: the class's prompt as rendered at SCENARIO_REF,
# without the lesson's rule in the "without" arm, then the scenario's task.
# promptfoo passes the task, the provider's options and the test's context as
# the three arguments.
#
# The run starts the class's CLI through the command the class's provider names
# in the city's config, so it takes the account the city's own sessions take:
# gc config show names the class's provider, or the workspace's for a class
# that names none, as Gas City's ResolveProvider does, and gc config explain
# resolves the provider's command and the CLI it derives from. Its model is the
# test's model variable, which the eval gives with --var model=<model>, since a
# scenario's test.yaml names none. `launch.sh --model <class>` prints that
# model from the same provider read: the class's own, else its provider's.
#
# Its effort is the class's, read from the same two answers when the run
# starts: the agent's own option default, else its provider's, as Gas City
# layers them (ComputeEffectiveDefaults, in Gas City's internal/config). An
# effort an agent writes in its own args is a layer this read does not see. A
# class that sets an option the run neither passes nor counts moot, because a
# run with no tools gives it nothing to act on, refuses the run, so an option
# that changes a class's output cannot go unpassed unnoticed.
#
# The "without" arm reads the class's render, each skill, each file and each
# step at SCENARIO_WITHOUT when that is set, a fix's base commit. Otherwise it
# takes the lesson's anchored rule out of the render at SCENARIO_REF: its
# anchor comment, which can span lines up to "-->", and the bullet after it, up
# to the next blank line.
#
# A scenario states its tools in its tools variable. The run gives the agent
# none, and refuses a scenario that states any other.
#
# The run starts clean on the machine's own logins. Claude runs under
# --safe-mode, which keeps the login and turns off CLAUDE.md, skills, plugins,
# hooks and MCP servers, with no tools. Codex runs ephemeral and read-only,
# with apps and hooks off. No login is copied anywhere. A run whose CLI exited
# non-zero or did not answer, whose Claude result names another model than the
# run asked for, or whose Codex events show a tool, exits non-zero, which
# promptfoo records as an error and never as an output its judge could pass.
# Codex's events name no model, so a Codex run's model is the one it asked for.
#
# Environment: SCENARIO_REPO (a checkout of this repository), SCENARIO_REF (the
# commit whose instructions the run takes) and SCENARIO_WITHOUT (optional, as
# above). SCENARIO_USAGE_LOG, when set, names a file each run appends its token
# usage to, because promptfoo keeps only the text an exec provider prints.
set -uo pipefail

# resolve_class <class>: sets config, provider and spec, the city's answers for
# the class, or refuses.
resolve_class() {
  config="$(gc config show --json)" || { echo "launch: gc config show failed" >&2; exit 2; }
  provider="$(jq -er --arg a "$1" '
    (.config.Workspace.Provider // "") as $ws
    | [.config.Agents[] | select(.Name == $a) | if (.Provider // "") != "" then .Provider else $ws end] | unique
    | if length == 1 and .[0] != "" then .[0] else empty end' <<<"$config")" ||
    { echo "launch: the city's config names no one provider for the agent $1" >&2; exit 2; }
  spec="$(gc config explain --provider "$provider" --json)" ||
    { echo "launch: gc config explain could not resolve the provider $provider" >&2; exit 2; }
}

if [ "${1:-}" = --model ]; then
  [ -n "${2:-}" ] || { echo "launch: --model takes the class" >&2; exit 2; }
  resolve_class "$2"
  jq -er --arg a "$2" --argjson p "$(jq -c '.resolved.option_defaults // {}' <<<"$spec")" '
    [.config.Agents[] | select(.Name == $a) | (.OptionDefaults.model // "") | if . != "" then . else ($p.model // "") end] | unique
    | if length == 1 and .[0] != "" then .[0] else empty end' <<<"$config" ||
    { echo "launch: the agents named $2 do not come to one model" >&2; exit 2; }
  exit 0
fi

task="$1"
arm="$(jq -r '.config.arm // ""' <<<"$2")"
role="$(jq -r '.vars.role // ""' <<<"$3")"
model="$(jq -r '.vars.model // ""' <<<"$3")"
lesson="$(jq -r '.vars.lesson // ""' <<<"$3")"
tools="$(jq -r '.vars.tools // ""' <<<"$3")"
: "${SCENARIO_REPO:?}" "${SCENARIO_REF:?}"
case "$arm" in
  with | without) ;;
  *) echo "launch: the provider's arm is with or without, not '$arm'" >&2; exit 2 ;;
esac
[ -n "$role" ] && [ -n "$lesson" ] || { echo "launch: the test names no role or no lesson" >&2; exit 2; }
[ -n "$model" ] || { echo "launch: no model: give the eval --var model=<the model Gas City resolves for $role>" >&2; exit 2; }
[ "$tools" = none ] || {
  echo "launch: the scenario's tools are '$tools', and a run gives an agent none" >&2
  exit 2
}

resolve_class "$role"
defaults="$(jq -c '.resolved.option_defaults // {}' <<<"$spec")" ||
  { echo "launch: gc config explain gave no options for the provider $provider" >&2; exit 2; }
effort="$(jq -er --arg a "$role" --argjson p "$defaults" '
  [.config.Agents[] | select(.Name == $a) | ($p + (.OptionDefaults // {})).effort // ""] | unique
  | if length == 1 then .[0] else empty end' <<<"$config")" ||
  { echo "launch: the agents named $role do not come to one effort" >&2; exit 2; }
unhandled="$(jq -r --arg a "$role" --argjson p "$defaults" '
  [$p, (.config.Agents[] | select(.Name == $a) | .OptionDefaults // {})
    | to_entries[] | select(.value != "" and .value != null) | .key] | unique
  - ["model", "effort", "permission_mode", "sandbox"] | join(", ")' <<<"$config")" ||
  { echo "launch: the options of $role could not be read" >&2; exit 2; }
[ -z "$unhandled" ] || {
  echo "launch: the class $role sets $unhandled, which a run neither passes to its CLI nor counts moot; pass it below, or add it to the moot options if a run with no tools gives it nothing to act on" >&2
  exit 2
}
command="$(jq -r '.resolved.command // ""' <<<"$spec")"
cli="$(jq -r '.builtin_ancestor // ""' <<<"$spec")"
[ -n "$command" ] || command="$cli"
command -v "$command" >/dev/null ||
  { echo "launch: the provider $provider's command, $command, is not on PATH" >&2; exit 2; }

work="$(mktemp -d "${TMPDIR:-/tmp}/scenario.XXXXXX")" || exit 2
trap 'rm -rf "$work"' EXIT

ref="$SCENARIO_REF"
if [ "$arm" = without ] && [ -n "${SCENARIO_WITHOUT:-}" ]; then ref="$SCENARIO_WITHOUT"; fi
git -C "$SCENARIO_REPO" show "$ref:generated/seed-audit/agents/$role.render.md" >"$work/role.md" ||
  { echo "launch: no render of $role at $ref" >&2; exit 2; }
if [ "$arm" = without ] && [ -z "${SCENARIO_WITHOUT:-}" ]; then
  awk -v id="$lesson" '
    state == 0 && index($0, "<!-- rule:" id " ") == 1 { found = 1; state = 1 }
    state == 1 { if (index($0, "-->")) state = 2; next }
    state == 2 { if ($0 ~ /^[[:space:]]*$/) state = 0; next }
    { print }
    END { exit found ? 0 : 1 }' "$work/role.md" >"$work/role.arm.md" ||
    { echo "launch: rule $lesson not in $role at $ref" >&2; exit 2; }
else
  cp "$work/role.md" "$work/role.arm.md"
fi

# A task line "<<skill:NAME>>" stands for the skill NAME's text at the commit
# the arm reads, where the scenario's agent loaded that skill. A line
# "<<file:PATH>>" stands for the text of PATH in this repository at that
# commit, where it reached the agent, such as the context a hook added after a
# tool call. A line "<<step:STEP_REF k=v ...>>" stands for the formula step
# STEP_REF's text as Gas City renders it from that commit, with each k=v passed
# as a variable the pour filled, and a value holding spaces written as
# k="two words". STEP_REF is the step's id in gc formula show --json, and its
# first segment names the formula. GC_FORMULA_REF takes a full commit, since
# Gas City reads the working tree for "HEAD". A file or a step the fix's base
# commit lacks reached no agent there, so on the side that reads
# SCENARIO_WITHOUT it stands for nothing.
base=""
if [ "$arm" = without ] && [ -n "${SCENARIO_WITHOUT:-}" ]; then base=1; fi
sha="$(git -C "$SCENARIO_REPO" rev-parse --verify --quiet "$ref^{commit}")" ||
  { echo "launch: $ref names no commit" >&2; exit 2; }
task="$(printf '%s\n' "$task" | TASK_REF="$ref" TASK_SHA="$sha" BASE="$base" perl -MJSON::PP -pe '
  if (/^<<skill:([a-z0-9-]+)>>$/) {
    $_ = `git -C "$ENV{SCENARIO_REPO}" show "$ENV{TASK_REF}:skills/$1/SKILL.md"`;
    die "launch: no skill $1 at $ENV{TASK_REF}\n" if $?;
  } elsif (/^<<file:([A-Za-z0-9._\/-]+)>>$/) {
    my $path = $1;
    if (system("git -C \"$ENV{SCENARIO_REPO}\" cat-file -e \"$ENV{TASK_REF}:$path\" 2>/dev/null") == 0) {
      $_ = `git -C "$ENV{SCENARIO_REPO}" show "$ENV{TASK_REF}:$path"`;
      die "launch: no file $path at $ENV{TASK_REF}\n" if $?;
    } elsif ($ENV{BASE}) {
      $_ = "";
    } else {
      die "launch: no file $path at $ENV{TASK_REF}\n";
    }
  } elsif (/^<<step:(([a-z0-9-]+)\.[A-Za-z0-9._-]+)((?:\s+[A-Za-z_][A-Za-z0-9_]*=(?:"[^"]*"|[^\s">]*))*)\s*>>$/) {
    my ($step, $formula, $rest) = ($1, $2, $3);
    my @vars;
    push @vars, "--var", "$1=" . (defined $2 ? $2 : $3) while $rest =~ /([A-Za-z_][A-Za-z0-9_]*)=(?:"([^"]*)"|([^\s">]*))/g;
    local $ENV{GC_FORMULA_REF} = $ENV{TASK_SHA};
    open(my $gc, "-|", "gc", "formula", "show", $formula, @vars, "--json")
      or die "launch: gc formula show could not start: $!\n";
    my $reply = do { local $/; <$gc> };
    close $gc;
    my $shown = eval { decode_json($reply) } || {};
    die "launch: gc formula show $formula at $ENV{TASK_REF} failed: " . ($shown->{error}{message} // "exit " . ($? >> 8)) . "\n"
      if $? || !$shown->{ok};
    my ($found) = grep { $_->{id} eq $step } @{ $shown->{steps} || [] };
    if ($found) {
      $_ = $found->{description} // "";
      utf8::encode($_);
      $_ .= "\n" if length && !/\n\z/;
    } elsif ($ENV{BASE}) {
      $_ = "";
    } else {
      die "launch: no step $step in $formula at $ENV{TASK_REF}\n";
    }
  } elsif (/^<<step:/) {
    die "launch: a step line reads <<step:FORMULA.STEP k=v ...>>, not $_";
  }')" || exit 2

# Each CLI starts in the user's own home, as Gas City starts a session, so the
# class's command takes the run to the account the city's sessions take, such
# as claude-pick spawning the picked caam profile. A session's own HOME can be
# a profile's home already, from which caam finds no profile.
account_home="$(perl -e 'print((getpwuid($<))[7])')"
keep=(HOME="$account_home" PATH="$PATH" TMPDIR="${TMPDIR:-/tmp}" LANG=en_US.UTF-8)

cd "$work" || exit 2
limit=900 # seconds; a hung CLI fails its run instead of holding the eval
case "$cli" in
  claude)
    printf '%s' "$task" |
      env -i "${keep[@]}" \
        perl -e 'alarm shift; exec @ARGV' "$limit" \
        "$command" -p --safe-mode --restricted --strict-mcp-config --disable-slash-commands \
        --no-session-persistence --tools "" --model "$model" ${effort:+--effort "$effort"} \
        --append-system-prompt "$(cat role.arm.md)" --output-format json >out.json 2>err.txt
    rc=${PIPESTATUS[1]}
    if [ "$rc" -ne 0 ] || ! jq -e '.is_error == false and (.result | length > 0)' out.json >/dev/null 2>&1; then
      { echo "launch: claude run failed (exit $rc)"; head -c 2000 out.json; head -c 2000 err.txt; } >&2
      exit 1
    fi
    served="$(jq -r '.modelUsage // {} | keys | join(", ")' out.json)"
    if ! jq -e --arg m "$model" '.modelUsage // {} | has($m)' out.json >/dev/null; then
      echo "launch: the run asked for $model and its result names ${served:-no model}" >&2
      exit 1
    fi
    [ -z "${SCENARIO_USAGE_LOG:-}" ] ||
      jq -c --arg l "$lesson" --arg a "$arm" --arg e "$effort" '{lesson: $l, arm: $a, cli: "claude", effort: $e, ms: .duration_ms, usage}' out.json >>"$SCENARIO_USAGE_LOG"
    jq -r '.result' out.json
    ;;
  codex)
    env -i "${keep[@]}" \
      perl -e 'alarm shift; exec @ARGV' "$limit" \
      "$command" --no-daemon exec -m "$model" ${effort:+-c "model_reasoning_effort=$effort"} \
      --ephemeral --skip-git-repo-check -s read-only \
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
    # Codex keeps tools of its own, such as its shell, and the account's
    # settings can add MCP servers. Either can read a file outside the run, a
    # scenario's judge included. A message, reasoning and the plan read nothing,
    # so any other item, a kind this check does not know included, refuses the
    # run.
    used="$(jq -rs '[.[] | select((.type // "") | startswith("item.")) | .item.type // "unnamed"
      | select(IN("agent_message", "reasoning", "todo_list") | not)] | unique | join(", ")' events.jsonl 2>/dev/null)" ||
      used="events it could not read"
    if [ -n "$used" ]; then
      echo "launch: the codex run used a tool ($used), which a scenario with no tools refuses" >&2
      exit 1
    fi
    [ -z "${SCENARIO_USAGE_LOG:-}" ] ||
      jq -cs --arg l "$lesson" --arg a "$arm" --arg e "$effort" '{lesson: $l, arm: $a, cli: "codex", effort: $e, usage: ([.[] | select(.type == "turn.completed") | .usage] | last)}' events.jsonl >>"$SCENARIO_USAGE_LOG"
    printf '%s\n' "$reply"
    ;;
  *) echo "launch: the provider $provider derives from $cli, and a run starts claude or codex" >&2; exit 2 ;;
esac
