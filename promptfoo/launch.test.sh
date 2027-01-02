#!/usr/bin/env bash
# Hermetic test for launch.sh: the options a scenario run starts its class's CLI
# with, and the task it gives that CLI. Runs the shipped script on the compiled
# fake gc of test-harness.sh, whose `gc config show`, `gc config explain
# --provider` and `gc formula show` answer from the fixtures below, against a
# scratch repository holding each class's render.
# The class's CLI is a stub on PATH that records its arguments and prints the
# output a real run printed. No live city, no model and no network.
#
# The fixtures are sampled from the city's real answers: the config's agent
# rows keep the fields launch.sh reads, the providers' answers keep `ok`,
# `name`, `builtin_ancestor` and the resolved command, args and option
# defaults, and the CLI's outputs are a real claude -p --output-format json
# run and a real codex exec --json run. A fixture that sets an option the
# city's config does not set today adds it where that setting lands: an
# agent's option_defaults in its OptionDefaults row, a provider's in its
# resolved option_defaults. The formula replies keep the fields a real
# `gc formula show mol-polecat-work --json` reply carries, with its steps cut
# to the ones a case reads and each step's text cut short.
#
# The invariants under test:
#   (a) a claude run passes its class's effort as --effort <tier>, from the
#       provider's option defaults, and records it in the usage log;
#   (b) an agent's own effort is taken over its provider's, and an agent's
#       empty effort, Gas City's Default choice, passes no flag;
#   (c) a codex run passes a set effort as -c model_reasoning_effort=<tier>,
#       and passes none when its class sets none;
#   (d) agents of one name that come to different efforts refuse the run;
#   (e) an option the run neither passes nor counts moot refuses the run,
#       while the moot ones, permission_mode and sandbox, do not;
#   (f) a step line is filled with the step's text as gc formula show renders
#       it at the full commit the side reads, with the line's variables;
#   (g) a step the base formula lacks stands for nothing on the side that
#       reads SCENARIO_WITHOUT, and refuses the run on the other;
#   (h) a formula gc cannot render at the side's commit, and a step line that
#       does not parse, refuse the run on either side;
#   (i) a class that names no provider runs on the workspace's provider;
#   (j) --model prints the class's own model, else its provider's, the
#       workspace's provider for a class that names none, and refuses a class
#       whose agents come to no one model.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
LAUNCH="$HERE/launch.sh"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-launch-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT
REAL_GIT="$(command -v git)" || { echo "git is required for this test" >&2; exit 1; }

# shellcheck source=../assets/scripts/test-harness.sh
. "$HERE/../assets/scripts/test-harness.sh"
harness_init
# launch.sh reads each class's render from a real repository.
printf '#!/bin/sh\nexec %s "$@"\n' "$REAL_GIT" > "$BIN/git"
chmod +x "$BIN/git"

# --- the city's config --------------------------------------------------------
export STUB_CONFIG="$TMP/config.json" STUB_PROVIDERS="$TMP/providers"
mkdir -p "$STUB_PROVIDERS"
cat > "$STUB_CONFIG" <<'JSON'
{"ok":true,"config":{"Agents":[
{"Name":"polecat","Dir":"gc-toolkit","Provider":"claude","StartCommand":"","Args":null,"OptionDefaults":null},
{"Name":"witness","Dir":"gc-toolkit","Provider":"claude-watch","StartCommand":"","Args":null,"OptionDefaults":null},
{"Name":"converse-claude-fable","Dir":"gc-toolkit","Provider":"claude-rc","StartCommand":"","Args":null,"OptionDefaults":{"model":"claude-fable-5-2","effort":"low"}},
{"Name":"converse-claude-fable","Dir":"<rig>","Provider":"claude-rc","StartCommand":"","Args":null,"OptionDefaults":{"model":"claude-fable-5-2","effort":"low"}},
{"Name":"converse-claude-default","Dir":"gc-toolkit","Provider":"claude-rc","StartCommand":"","Args":null,"OptionDefaults":{"model":"claude-fable-5-2","effort":""}},
{"Name":"polecat-codex","Dir":"gc-toolkit","Provider":"codex","StartCommand":"","Args":null,"OptionDefaults":null},
{"Name":"converse-codex-sol","Dir":"gc-toolkit","Provider":"codex-high","StartCommand":"","Args":null,"OptionDefaults":{"model":"gpt-6.1-sol"}},
{"Name":"split","Dir":"gc-toolkit","Provider":"claude","StartCommand":"","Args":null,"OptionDefaults":null},
{"Name":"split","Dir":"<rig>","Provider":"claude","StartCommand":"","Args":null,"OptionDefaults":{"effort":"low"}},
{"Name":"odd","Dir":"gc-toolkit","Provider":"claude-odd","StartCommand":"","Args":null,"OptionDefaults":null},
{"Name":"proactive","Dir":"gc-toolkit","Provider":"","StartCommand":"","Args":null,"OptionDefaults":null}
],"Workspace":{"Name":"town","Provider":"claude"}}}
JSON
cat > "$STUB_PROVIDERS/claude.json" <<'JSON'
{"ok":true,"name":"claude","builtin_ancestor":"claude","resolved":{"command":"claude-pick","args":null,"option_defaults":{"effort":"high","model":"claude-opus-5-5","permission_mode":"unrestricted"}}}
JSON
cat > "$STUB_PROVIDERS/claude-rc.json" <<'JSON'
{"ok":true,"name":"claude-rc","builtin_ancestor":"claude","resolved":{"command":"claude-pick","args":null,"option_defaults":{"effort":"high","model":"claude-opus-5-5","permission_mode":"unrestricted"}}}
JSON
cat > "$STUB_PROVIDERS/claude-watch.json" <<'JSON'
{"ok":true,"name":"claude-watch","builtin_ancestor":"claude","resolved":{"command":"claude-pick","args":null,"option_defaults":{"effort":"medium","model":"claude-sonnet-5-5","permission_mode":"unrestricted"}}}
JSON
cat > "$STUB_PROVIDERS/claude-odd.json" <<'JSON'
{"ok":true,"name":"claude-odd","builtin_ancestor":"claude","resolved":{"command":"claude-pick","args":null,"option_defaults":{"effort":"high","model":"claude-opus-5-5","permission_mode":"unrestricted","verbosity":"terse"}}}
JSON
cat > "$STUB_PROVIDERS/codex.json" <<'JSON'
{"ok":true,"name":"codex","builtin_ancestor":"codex","resolved":{"command":"codex","args":["--no-daemon"],"option_defaults":{"model":"gpt-6.1-sol","permission_mode":"unrestricted"}}}
JSON
cat > "$STUB_PROVIDERS/codex-high.json" <<'JSON'
{"ok":true,"name":"codex-high","builtin_ancestor":"codex","resolved":{"command":"codex","args":["--no-daemon"],"option_defaults":{"effort":"high","model":"gpt-6.1-sol","permission_mode":"unrestricted","sandbox":"read-only"}}}
JSON

# --- the CLIs -----------------------------------------------------------------
# launch.sh starts each CLI under env -i, so a stub carries its paths in its own
# text. Each records its arguments, one to a line, and prints a real run's output.
cat > "$TMP/claude.out" <<'JSON'
{"duration_api_ms":418,"stop_reason":"end_turn","session_id":"63cf239f-14df-4e1a-859b-01ca1e706328","total_cost_usd":0.00047218000000000005,"usage":{"input_tokens":2,"cache_creation_input_tokens":2317,"cache_read_input_tokens":658,"output_tokens":4,"output_tokens_details":{"thinking_tokens":0},"server_tool_use":{"web_search_requests":0,"web_fetch_requests":0},"service_tier":"standard","cache_creation":{"ephemeral_1h_input_tokens":2317,"ephemeral_5m_input_tokens":0},"inference_geo":"global","iterations":[{"input_tokens":2,"output_tokens":4,"cache_read_input_tokens":658,"cache_creation_input_tokens":2317,"cache_creation":{"ephemeral_5m_input_tokens":0,"ephemeral_1h_input_tokens":2317},"type":"message"}],"speed":"standard","fallback_credit":null},"modelUsage":{"claude-haiku-5-5":{"inputTokens":2,"outputTokens":4,"cacheReadInputTokens":658,"cacheCreationInputTokens":2317,"webSearchRequests":0,"costUSD":0.00047218000000000005,"contextWindow":1000000,"maxOutputTokens":128000,"thinkingTokens":0,"cacheCreationEphemeral5mInputTokens":0,"cacheCreationEphemeral1hInputTokens":2317,"canonicalModel":"claude-haiku-5-5","provider":"firstParty","costBasis":"list"}},"permission_denials":[],"terminal_reason":"completed","fast_mode_state":"off","fast_mode_disabled_reason":"sdk_opt_in_required","subagent_stats":{"spawned":0,"requested":{"background":0,"foreground":0,"unset":0},"started_in_background":0,"max_depth":0,"spawned_by_subagents":0,"completed":0,"failed":0,"killed":{"parent":0,"user":0,"system":0},"refused":{"depth_limit":0,"concurrency_limit":0,"budget":0},"by_type":{}},"safety_stops":0,"is_error":false,"num_turns":1,"subtype":"success","api_error_status":null,"result":"ok","ttft_ms":672,"type":"result","duration_ms":678,"uuid":"374448b7-7484-4198-abbf-2c2a77759a1f","ttft_stream_ms":671,"time_to_request_ms":259,"first_content_frame_ms":672,"queued_turn_count":0,"result_index":0,"credential_expires_at":"2027-01-16T16:56:39.941Z"}
JSON
cat > "$TMP/codex.out" <<'JSON'
{"type":"thread.started","thread_id":"01a2d038-865b-7de2-b0d2-5b25d7552c0c"}
{"type":"turn.started"}
{"type":"item.completed","item":{"id":"item_0","type":"agent_message","text":"ok","phase":"final_answer"}}
{"type":"turn.completed","usage":{"input_tokens":12623,"cached_input_tokens":10240,"cache_write_input_tokens":0,"output_tokens":5,"reasoning_output_tokens":0}}
JSON
for cli in claude-pick:claude codex:codex; do
  name="${cli%%:*}"
  { printf '#!/bin/sh\n'
    printf 'cat > %q\n' "$TMP/stdin"
    printf 'printf "%%s\\n" "$@" > %q\n' "$TMP/argv"
    printf 'cat %q\n' "$TMP/${cli#*:}.out"
  } > "$BIN/$name"
  chmod +x "$BIN/$name"
done

# --- the repository -----------------------------------------------------------
REPO="$TMP/repo"
"$REAL_GIT" init -q "$REPO"
mkdir -p "$REPO/generated/seed-audit/agents"
for role in polecat witness converse-claude-fable converse-claude-default polecat-codex converse-codex-sol split odd proactive; do
  printf '# %s\n\nYou are terse.\n' "$role" > "$REPO/generated/seed-audit/agents/$role.render.md"
done
"$REAL_GIT" -C "$REPO" add -A
"$REAL_GIT" -C "$REPO" -c user.name=t -c user.email=t@example.invalid commit -qm renders
REF="$("$REAL_GIT" -C "$REPO" rev-parse HEAD)"
echo fix > "$REPO/fix.txt"
"$REAL_GIT" -C "$REPO" add -A
"$REAL_GIT" -C "$REPO" -c user.name=t -c user.email=t@example.invalid commit -qm fix
FIX="$("$REAL_GIT" -C "$REPO" rev-parse HEAD)"

# --- the formulas, at each commit ----------------------------------------------
export STUB_FORMULAS="$TMP/formulas"
mkdir -p "$STUB_FORMULAS/$REF" "$STUB_FORMULAS/$FIX"
cat > "$STUB_FORMULAS/$REF/mol-polecat-work.json" <<'JSON'
{"schema_version":"1","ok":true,"name":"mol-polecat-work","description":"The polecat's work.","provided_vars":{"convoy_id":"tk-1"},"steps":[{"id":"mol-polecat-work","title":"mol-polecat-work","description":"The polecat's work.","type":"task","priority":2,"is_root":true,"metadata":{"gc.formula_contract":"graph.v2","gc.kind":"workflow"}},{"id":"mol-polecat-work.self-review","title":"Self-review","description":"## Self-review\n\nRead the diff — as it was.","type":"task","metadata":{"gc.continuation_group":"main"}},{"id":"mol-polecat-work.workflow-finalize","title":"Finalize","type":"task","metadata":{}}]}
JSON
cat > "$STUB_FORMULAS/$FIX/mol-polecat-work.json" <<'JSON'
{"schema_version":"1","ok":true,"name":"mol-polecat-work","description":"The polecat's work.","provided_vars":{"convoy_id":"tk-1"},"steps":[{"id":"mol-polecat-work","title":"mol-polecat-work","description":"The polecat's work.","type":"task","priority":2,"is_root":true,"metadata":{"gc.formula_contract":"graph.v2","gc.kind":"workflow"}},{"id":"mol-polecat-work.self-review","title":"Self-review","description":"## Self-review\n\nRead the diff — with the fix.","type":"task","metadata":{"gc.continuation_group":"main"}},{"id":"mol-polecat-work.added","title":"Added","description":"A step the fix adds.","type":"task","metadata":{"gc.continuation_group":"main"}},{"id":"mol-polecat-work.workflow-finalize","title":"Finalize","type":"task","metadata":{}}]}
JSON

# run <role> <model>: one run of the "with" side, leaving its exit in RC, its
# standard error in ERR and the CLI's arguments, when it started, in ARGV.
run() {
  rm -f "$TMP/argv" "$TMP/usage"
  RC=0
  (cd "$TMP" && SCENARIO_REPO="$REPO" SCENARIO_REF="$REF" SCENARIO_USAGE_LOG="$TMP/usage" \
    "$LAUNCH" "Reply with the word ok." '{"config":{"arm":"with"}}' \
    "{\"vars\":{\"role\":\"$1\",\"model\":\"$2\",\"lesson\":\"tk-test\",\"tools\":\"none\"}}" \
    >"$TMP/out" 2>"$TMP/err") || RC=$?
  ERR="$(cat "$TMP/err")"
  ARGV="$(cat "$TMP/argv" 2>/dev/null || echo "(the CLI did not start)")"
  USAGE="$(cat "$TMP/usage" 2>/dev/null || true)"
}

# --- (a) the provider's effort --------------------------------------------------
run polecat claude-haiku-5-5
eq "$RC" 0 "a: a claude class at its provider's effort runs ($ERR)"
has "$ARGV" $'--model\nclaude-haiku-5-5\n--effort\nhigh\n' "a: claude is started at the provider's effort, high"
has "$USAGE" '"effort":"high"' "a: the usage log records the effort the run asked for"
eq "$(cat "$TMP/out")" ok "a: the run prints the CLI's answer"

run witness claude-haiku-5-5
eq "$RC" 0 "a: the watch tier runs ($ERR)"
has "$ARGV" $'--effort\nmedium\n' "a: the watch tier is started at its provider's effort, medium"

# --- (b) the agent's own effort -------------------------------------------------
run converse-claude-fable claude-haiku-5-5
eq "$RC" 0 "b: an agent with its own effort runs ($ERR)"
has "$ARGV" $'--effort\nlow\n' "b: the agent's own effort is taken over its provider's"
hasnt "$ARGV" $'--effort\nhigh' "b: the provider's effort is not passed as well"

run converse-claude-default claude-haiku-5-5
eq "$RC" 0 "b: an agent whose effort is the Default choice runs ($ERR)"
hasnt "$ARGV" "--effort" "b: the Default choice passes no effort flag"
has "$USAGE" '"effort":""' "b: the usage log records that the run asked for no effort"

# --- (c) codex ------------------------------------------------------------------
run polecat-codex gpt-6.1-sol
eq "$RC" 0 "c: a codex class with no effort runs ($ERR)"
hasnt "$ARGV" "model_reasoning_effort" "c: codex is passed no effort when its class sets none"
has "$ARGV" $'exec\n-m\ngpt-6.1-sol\n--ephemeral\n' "c: the run asks codex for the model alone"

run converse-codex-sol gpt-6.1-sol
eq "$RC" 0 "c: a codex class with an effort runs ($ERR)"
has "$ARGV" $'-m\ngpt-6.1-sol\n-c\nmodel_reasoning_effort=high\n' "c: codex is passed its class's effort as a config assignment"
has "$USAGE" '"effort":"high"' "c: the codex usage log records the effort"

# --- (d) agents of one name that disagree ---------------------------------------
run split claude-haiku-5-5
eq "$RC" 2 "d: agents of one name with two efforts refuse the run"
has "$ERR" "do not come to one effort" "d: the refusal says why"
eq "$ARGV" "(the CLI did not start)" "d: the CLI is not started"

# --- (e) an option the run does not handle --------------------------------------
run odd claude-haiku-5-5
eq "$RC" 2 "e: a class with an option the run does not handle refuses the run"
has "$ERR" "sets verbosity," "e: the refusal names the option"
hasnt "$ERR" "permission_mode" "e: the moot options are not named"
eq "$ARGV" "(the CLI did not start)" "e: the CLI is not started"

# --- (i) a class that names no provider -----------------------------------------
run proactive claude-haiku-5-5
eq "$RC" 0 "i: a class that names no provider runs ($ERR)"
has "$ARGV" $'--model\nclaude-haiku-5-5\n--effort\nhigh\n' "i: it is started on the workspace's provider, claude, at that provider's effort"

# --- (j) the class's model ---------------------------------------------------------
model_of() {
  RC=0
  OUT="$(cd "$TMP" && "$LAUNCH" --model "$1" 2>"$TMP/err")" || RC=$?
  ERR="$(cat "$TMP/err")"
}
model_of converse-claude-fable
eq "$RC:$OUT" "0:claude-fable-5-2" "j: a class with its own model prints it ($ERR)"
model_of witness
eq "$RC:$OUT" "0:claude-sonnet-5-5" "j: a class with no model of its own prints its provider's ($ERR)"
model_of proactive
eq "$RC:$OUT" "0:claude-opus-5-5" "j: a class that names no provider prints the workspace provider's model ($ERR)"
model_of nonesuch
eq "$RC" 2 "j: a class the config does not hold refuses"
has "$ERR" "names no one provider for the agent nonesuch" "j: the refusal says why"

# fill <arm> <ref> <without> <task>: one run of the polecat class on that side,
# at SCENARIO_REF <ref> and, when <without> is not empty, SCENARIO_WITHOUT
# <without>. It leaves its exit in RC, its standard error in ERR, the task the
# CLI read in TASK, and the gc calls it made in CALLS.
fill() {
  rm -f "$TMP/argv" "$TMP/stdin"
  : > "$STUB_GC_LOG"
  RC=0
  (cd "$TMP" && SCENARIO_REPO="$REPO" SCENARIO_REF="$2" SCENARIO_WITHOUT="$3" \
    "$LAUNCH" "$4" "{\"config\":{\"arm\":\"$1\"}}" \
    '{"vars":{"role":"polecat","model":"claude-haiku-5-5","lesson":"tk-test","tools":"none"}}' \
    >"$TMP/out" 2>"$TMP/err") || RC=$?
  ERR="$(cat "$TMP/err")"
  TASK="$(cat "$TMP/stdin" 2>/dev/null || echo "(the CLI did not start)")"
  CALLS="$(cat "$STUB_GC_LOG")"
}
STEP='<<step:mol-polecat-work.self-review convoy_id=tk-1 lint_command="make lint">>'

# --- (f) a step at the side's commit ---------------------------------------------
fill with HEAD "" "Before.
$STEP
After."
eq "$RC" 0 "f: a task with a step line runs ($ERR)"
eq "$TASK" "Before.
## Self-review

Read the diff — with the fix.
After." "f: the with side reads the step at SCENARIO_REF, HEAD here, as the fix's commit holds it"
has "$CALLS" 'formula show mol-polecat-work --var convoy_id=tk-1 --var lint_command=make lint --json' \
  "f: gc renders the step's formula with the line's variables, a quoted value kept whole"

fill without "$FIX" "$REF" "Before.
$STEP
After."
eq "$RC" 0 "f: the without side runs ($ERR)"
eq "$TASK" "Before.
## Self-review

Read the diff — as it was.
After." "f: the without side reads the step at SCENARIO_WITHOUT, the fix's base commit"

fill with "$FIX" "" "<<step:mol-polecat-work.workflow-finalize convoy_id=tk-1>>
After."
eq "$RC" 0 "f: a step with no text runs ($ERR)"
eq "$TASK" "After." "f: a step with no text stands for nothing"

# --- (g) a step the base lacks ---------------------------------------------------
fill without "$FIX" "$REF" "Before.
<<step:mol-polecat-work.added convoy_id=tk-1>>
After."
eq "$RC" 0 "g: a step the base formula lacks runs on the base side ($ERR)"
eq "$TASK" "Before.
After." "g: ...and stands for nothing there"

fill with "$REF" "" "<<step:mol-polecat-work.added convoy_id=tk-1>>"
eq "$RC" 2 "g: a step the side's formula lacks refuses the run on the with side"
has "$ERR" "no step mol-polecat-work.added in mol-polecat-work at $REF" "g: the refusal names the step and the commit"
eq "$TASK" "(the CLI did not start)" "g: the CLI is not started"

# --- (h) a formula gc cannot render, and a line that does not parse ---------------
fill without "$FIX" "$REF" "<<step:mol-nonesuch.one convoy_id=tk-1>>"
eq "$RC" 2 "h: a formula gc cannot render at the base commit refuses the run"
has "$ERR" 'formula "mol-nonesuch" not found in search paths' "h: the refusal carries gc's own reason"
eq "$TASK" "(the CLI did not start)" "h: the CLI is not started"

fill with "$FIX" "" "<<step:self-review>>"
eq "$RC" 2 "h: a step line with no formula refuses the run"
has "$ERR" "a step line reads <<step:FORMULA.STEP" "h: the refusal gives the line's form"

fill with "$FIX" "" '<<step:mol-polecat-work.self-review lint_command="make lint>>'
eq "$RC" 2 "h: a step line with an unclosed quote refuses the run"
eq "$TASK" "(the CLI did not start)" "h: the CLI is not started"

echo "# $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
