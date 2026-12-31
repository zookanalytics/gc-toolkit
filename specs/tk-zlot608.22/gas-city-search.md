---
name: Gas City search for lesson scenarios (tk-zlot608.22)
description: What Gas City, bd and the tools beside them provide toward running a lesson's scenario on an agent class, holding a lesson open until its fix lands with its scenarios, keeping each scenario's record and running it again once that record is a month old or its class's model changes, with upstream citations, and the evaluation tools read for the job. Read it to review the surface the design adds.
---

# Gas City search for lesson scenarios

The design ([design.md](design.md)) adds operational surface: the
`lesson-scenarios` order, gctk's `scenarios run`, `scenarios list` and
`scenario check` verbs, the one promptfoo store every run writes to, the label
the distiller adds to a lesson closed unproved, and the `promptfoo/` suite
with the command that starts a run and the judge's command.
This is the search behind each part.

Searched in `gastownhall/gascity` main at 12c515e49aa5 on 2026-12-19, and at
ceb401fc4e48 on 2026-12-20 for the order that starts each day's pass, read from
the city's checkout of Gas City as its `upstream/main`. The city runs gc 1.4.3
and bd 1.4.0, and pins its core and bd packs at upstream e38ce9cc55d1
(`packs.lock`). bd's own source is not checked out here, so bd's facts come
from the help text of the bd 1.4.0 the city runs.

## What each need found

**Run an agent class's prompt once, on its model, outside a session.**
Searched for a command that runs a prompt as a given agent. Gas City's provider
spec has `PrintArgs`, "CLI arguments that enable one-shot non-interactive mode"
(`internal/config/provider.go`), set to `-p` for Claude and `exec` for Codex in
`internal/worker/builtin/profiles.go`. Its callers are `gc prompt synth`, which
generates an agent's prompt template, and session title generation. No command
runs a given prompt as a given agent class and returns its answer. The suite
composes the same primitive: the class's CLI with its one-shot arguments,
started by promptfoo's `exec:` provider.

**Read the model an agent class runs.** `Agent.OptionDefaults`
"adds or overrides provider option defaults for this agent"
(`internal/config/config.go`). `gc config show --json` gives each agent's
`Provider` and `OptionDefaults`, and `gc config explain --provider <name>
--json` gives the provider's resolved `option_defaults`. This covers the need.
Each day's pass reads each class's model there on each call, gives it to that
class's runs as the test's `model` variable, and keeps no copy of the config.

**Run each scenario once its own last run is a month old, and notice that a
class's model changed.**
At ceb401fc4e48 the trigger kinds are cooldown, cron, condition, event, manual
and webhook (`CheckTriggerWithOptions` in `internal/orders/triggers.go`). A
cooldown or cron trigger keeps a month, and none fires on a config or model
change. At 12c515e49aa5, `internal/events/events.go` has no event type for a
config reload, which Gas City records only as a metric and a log event
(`RecordConfigReload` in `internal/telemetry/recorder.go`), and its
`provider.swapped` event is about the session transport, not the model. A
condition trigger runs the order's `check` command and finds the order due when
it exits 0, within its `check_timeout`, 10 seconds by default (`checkCondition`
in `internal/orders/triggers.go`, `CheckTimeout` in `internal/orders/order.go`),
as the pack's own `gctk-build` order does for its binary. Gas City runs the
check on each pass of its orders lane, at least once a patrol interval
(`startOrdersLane` in `cmd/gc/orders_lane.go`), which this city sets to 30
seconds (`patrol_interval` in its city.toml). No trigger reads a
date that each scenario keeps for itself, so no trigger picks the scenarios
that are due. A condition check could, but it would read promptfoo's store on
each pass, and each read starts promptfoo. So a cooldown order with a 24-hour
interval starts a pass, and its exec picks the scenarios due from the store
and the models Gas City resolves, which notices a model change within a day.
Each day's dispatch writes a tracking bead (`labelOrderTracking` in
`cmd/gc/order_dispatch.go`).

**Run a long job once at a time.** At ceb401fc4e48 an exec order's dispatch
runs up to its `timeout`, 300 seconds by default for an exec, and
`[orders] max_timeout` caps every order's (`Timeout` in
`internal/orders/order.go`, `MaxTimeout` in `internal/config/config.go`). The
city sets no cap, so the order sets its own. Gas City dispatches an order again
only once the last dispatch's tracking bead and work have closed (`hasOpenWork`,
"the strict single-flight gate", in `cmd/gc/order_dispatch.go`), so a run in
progress is never started twice.

**Keep each scenario's record.** Gas City keeps a tracking bead for each
dispatch, and the dispatcher reads from those beads only whether one is open
and when the last ran (`orderTrackingSummary` in `cmd/gc/order_dispatch.go`).
Nothing there carries what an exec found, and a run no order started, such as a
fix's proving run in its builder's session, leaves no tracking bead at all.
promptfoo, which runs every scenario, already keeps each result in its own
store as the result finishes, with its time, its side, the test's variables
and the tags the run was started with, and gives them back through `promptfoo
export eval` (design.md section 6, from a probe on 2026-12-27). That covers the
record, so the pack keeps none of its own and adds no warrant entry. It also
covers a check a pass left part way: `promptfoo eval --resume <id>` finishes an
eval a kill cut short, running only the tests it had not finished, and
`--filter-errors-only <id>` runs again the tests that errored (design.md
section 6). Two gaps
are left. Each agent home keeps a store of its own unless a run names one
(`PROMPTFOO_CONFIG_DIR`, which the trial's runs set), so every run names the
city's. And the model a result's variables name is the one the test asked for,
so the command that starts a Claude run checks it against the model the CLI
reports it served, the keys of `modelUsage` in its JSON result, which named
`claude-haiku-5-5` for a run asked for it on 2026-12-27.

**Count the lessons closed unproved.** bd's labels are the store's own
mark for a bead a query should find (`gc bd list --label`, in the help of the
bd 1.4.0 the city runs). The distiller adds `lesson:unproved` when it closes
a lesson whose fix landed unproved, `gctk scenarios list` counts by it, and
the pass reads it to leave such a lesson's rule out of the evidence it files for
the retirement pass. A close reason would cover it only as text each reader
parsed.

**Ask the operator when no scenario shows the mistake.** Searched for what
puts a question to a person and holds work until it is answered. bd's human
gate holds a bead (`gc bd gate create --help`), and the pack already composes
it with a conversation: the waits skill's "Ask the operator for a
conversation" opens one with `gc-helm.sh open`, and a polecat's `decline.sh`
files the gate on the fix and arms the fix's re-sling behind it. The design
uses both as they are and adds no surface for this.

**Find the record of the mistake.** `gc session logs <session> --json` returns
a session's `transcript_path`, closed sessions included
(`cmd/gc/cmd_session_logs.go`, with `FindSessionFileByID` in
`internal/sessionlog/reader.go`). It needs the session, and an observation
names a PR comment or a bead turn, so the scenario's builder first finds the
session from the bead. Five sessions tried here on 2026-12-19 resolved once.
Three reported no session file, which a transcript Claude Code's 30-day sweep
has deleted would also report, and one reported its work directory as
ambiguous. The scenario skill tries the command first and searches the
transcripts and rollouts when it returns nothing, so the design depends on no
answer from it.

**Hold a lesson open until its fix lands with its scenarios.** Searched for a
close guard, a gate that reads a result, and a hook that runs before a close. bd
refuses to close an issue with a live `blocks` blocker unless forced
(`bd close --help`, `bd update --help`). `bd gate` has the types human, timer,
gh:run, gh:pr and bead, none of which reads a test's result. bd has no hook
that runs a check before a close, and Gas City's one close gate is the
work-record gate (`internal/workrecord/gate.go`), whose rule is fixed. The
`blocks` edge holds a lesson while its fix is open. The distiller, which
already writes every lesson's state, checks for the fix's scenario on
origin/main before it closes the lesson.

**Repeat work until a check passes.** `gc converge` repeats a formula on a root
bead until a gate passes (`internal/convergence`). It does not fit: a scenario
is a fixed case run a counted number of times, and a fix waits on the
operator's placement and review between attempts, which a loop that repeats on
its own skips.

**Evaluate agent sessions.** Searched file names and code for eval, replay,
fixture, `claude -p`, `codex exec` and `plugin eval`. Nothing evaluates an
agent session. `internal/convergence/evaluate.go` is the converge loop's
evaluate step, and `internal/citywriteauth/replay.go` guards authenticated
writes against replay.

**Check a scenario before a public push.** Searched for a check of text against
a private source and for a secret scan. Gas City has neither. The pack's
`rig-mentions.sh` lists another rig's names, bead ids and paths in a branch's
added lines, and self-review runs it before submit pushes, so `gctk scenario
check` adds only the comparison with the private record, which reads the
public sources a scenario names through `git` and `gh`, and a secret scan.
The repository's GitHub secret scanning settings are not readable with the
city's login, whose read of the repository returns no `security_and_analysis`,
so the design does not count on them.

## Tools beside Gas City

**promptfoo**, an open-source eval runner, ran here: version 0.128.0 ran the
trial's scenarios on Claude and Codex through its `exec:` provider, and
design.md section 7 gives the results. By its documentation its own Codex
provider supports Codex SDK versions below 0.175.0 and bundles its own CLI,
while the city runs codex 0.177.3
([Codex SDK provider](https://www.promptfoo.dev/docs/providers/openai-codex-sdk/)),
so the suite does not use it. With its cache on, a run after an instruction
change and one after a model change returned the earlier answers (design.md
section 7), and its configuration turns the cache off
([caching](https://www.promptfoo.dev/docs/configuration/caching/)).

**claude plugin eval**, Claude Code's own eval runner
([plugin evals](https://code.claude.com/docs/en/plugin-evals)), ran in trial
tk-zlot608.20, which made its 99 Claude runs on it. It runs only Claude, and
its model grader keeps the votes and not the reasons. A result from that trial
holds only `"judge votes: PASS PASS PASS"`
(`~/.cache/tk-zlot608.20/suite/evals/results/2026-12-18T05-32-52-104Z/aggregate-result.json`).
It publishes its report to claude.ai by default under a claude.ai login, and
`--no-publish` holds for one run only.

**Read from documentation, and not run.** The comments conversation
tk-hywmn52 left on tk-zlot608.22 hold what was read on 2026-12-20 and its
sources.

| Tool | What it is | Why it is set aside |
|---|---|---|
| LangSmith | LangChain's hosted service for tracing, datasets and experiments. An SDK evaluation runs its target and evaluators as functions on the user's machine, `upload_results=False` keeps a run local in Python only, and self-hosting is an Enterprise add-on. | The operator: "hosted and less useful for that reason for our purposes". |
| Inspect AI | An evaluation framework. | It needs API-key providers. |
| OpenAI Evals | OpenAI's hosted evaluation product. | It shut on 2026-11-30, and points to promptfoo. |
| Langfuse, Arize Phoenix | Tracing and evaluation platforms. | They keep results in a database of their own, which is a service to run. |
| DeepEval, Braintrust | Evaluation frameworks. | They need the session written as code. |
| Harbor, coder-eval, Vercel's agent-eval | Harnesses for coding agents. | They need API keys for Codex or for the judge, where the suite runs on the plan logins. |
| Caliper | A runner under the MIT license, seven months old, with one main maintainer, that starts a fresh home with the plan login carried in. | It compares a run with a skill and without it, not two versions of a role prompt. |

Sources: promptfoo.dev/docs (configuration/caching,
providers/claude-agent-sdk, providers/openai-codex-sdk,
configuration/expected-outputs/model-graded, configuration/telemetry,
configuration/outputs, guides/evaluate-coding-agents, integrations/ci-cd),
promptfoo.dev/blog/promptfoo-joining-openai, code.claude.com/docs/en
(plugin-evals, headless), anthropic.com/engineering/demystifying-evals-for-ai-agents,
docs.langchain.com/langsmith (local, self-hosted, repetition, define-target-function,
code-evaluator-sdk), inspect.aisi.org.uk (providers, model-graded, caching),
deepeval.com/docs/data-privacy, braintrust.dev/docs,
developers.openai.com/api/docs/guides (evals, evaluation-best-practices),
langfuse.com/self-hosting, arize.com/docs/phoenix,
github.com/harbor-framework/harbor, github.com/edonadei/caliper,
github.com/UiPath/coder_eval, hamel.dev/blog/posts (evals, evals-faq).
