---
name: Gas City search for kept replays (tk-zlot608.22)
description: What Gas City, bd and the tools beside them provide toward running a lesson's replay, holding a lesson open until its replay passes, and re-running replays when a model or the tested words change, with upstream citations, and the gap the design's gctk runner fills. Read it to review the surface the design adds.
---

# Gas City search for kept replays

The design ([design.md](design.md)) adds operational surface: the `gctk replay`
noun with three verbs, the replay store in the city's
`.gc/runtime/packs/gc-toolkit/replays/`, and two kinds of task the distiller
slings. This is the search behind each part.

Searched on 2026-12-19 in `gastownhall/gascity` main at 12c515e49aa5, read from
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
runs a given prompt as a given agent class and returns its answer. The runner
composes the same primitive: the class's provider, model and effort as Gas City
resolves them, run with the provider's one-shot arguments.

**Read the model and effort an agent class runs.** `Agent.OptionDefaults`
"adds or overrides provider option defaults for this agent"
(`internal/config/config.go`). `gc config show --json` gives each agent's
`Provider` and `OptionDefaults`, and `gc config explain --provider <name>
--json` gives the provider's resolved `option_defaults`. This covers the need.
The runner reads the class's model and effort there each time and keeps no copy
of the config.

**Notice that a class's model changed.** Searched the order triggers and the
event types. The trigger kinds are cooldown, cron, condition, event, manual and
webhook (`CheckTriggerWithOptions` in `internal/orders/triggers.go`), and none
fires on a config or model change. `internal/events/events.go` has no event
type for a config reload, which Gas City records only as a metric and a log
event (`RecordConfigReload` in `internal/telemetry/recorder.go`), and its
`provider.swapped` event is about the session transport, not the model. A
condition order could compare hashes, as the pack's own `gctk-build` order does
for its binary. The distiller already runs once a day over every adopted rule,
so the comparison runs there (`gctk replay due`) and no order is added.

**Find the record of the mistake.** `gc session logs <session> --json` returns
a session's `transcript_path`, closed sessions included
(`cmd/gc/cmd_session_logs.go`, with `FindSessionFileByID` in
`internal/sessionlog/reader.go`). It needs the session, and an observation
names a PR comment or a bead turn, so the replay builder first finds the
session from the bead. Five sessions tried here on 2026-12-19 resolved once.
Three reported no session file, which a transcript Claude Code's 30-day sweep
has deleted would also report, and one reported its work directory as
ambiguous. The replay skill tries the command first and searches the
transcripts and rollouts when it returns nothing, so the design depends on no
answer from it.

**Hold a lesson open until its replay passes.** Searched for a close guard, a
gate that reads a result, and a hook that runs before a close. bd refuses to
close an issue with a live `blocks` blocker unless forced (`bd close --help`,
`bd update --help`). `bd gate` has the types human, timer, gh:run, gh:pr and
bead, none of which reads a verdict. bd has no hook that runs a check before a
close, and Gas City's one close gate is the work-record gate
(`internal/workrecord/gate.go`), whose rule is fixed. The `blocks` edge holds a
lesson while its replay task or its fix is open. The distiller, which already
writes every lesson's state, reads the verdict before it closes the lesson.

**Repeat work until a check passes.** `gc converge` repeats a formula on a root
bead until a gate passes (`internal/convergence`). It does not fit: a replay
is a fixed case run a counted number of times, and a fix waits on the
operator's placement and review between attempts, which a loop that repeats
on its own skips.

**Evaluate agent sessions.** Searched file names and code for eval, replay,
fixture, `claude -p`, `codex exec` and `plugin eval`. Nothing evaluates an
agent session. `internal/convergence/evaluate.go` is the converge loop's
evaluate step, and `internal/citywriteauth/replay.go` guards authenticated
writes against replay.

## Tools beside Gas City

**promptfoo**, an open-source eval runner, ran here: version 0.128.0 ran two
committed scenarios on Claude and Codex through its `exec:` provider, and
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
| Inspect AI | An evaluation framework. | It needs API-key providers and Docker. |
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
