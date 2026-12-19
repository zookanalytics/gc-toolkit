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

**claude plugin eval**, Claude Code's own eval runner
([plugin evals](https://code.claude.com/docs/en/plugin-evals)). Trial
tk-zlot608.20 ran its 99 Claude runs on it. It isolates each run well, but it
runs only Claude, and its model grader keeps the votes and not the reasons. A
result from that trial holds only `"judge votes: PASS PASS PASS"`
(`~/.cache/tk-zlot608.20/suite/evals/results/2026-12-18T05-32-52-104Z/aggregate-result.json`).
It never reuses the prompt cache, because each run's system prompt names its
own temporary directory. It publishes its report to claude.ai by default under
a claude.ai login, and `--no-publish` holds for one run only.

**promptfoo**, an open-source eval runner. Probed on 2026-12-19 at 0.128.0,
on a neutral prompt that holds nothing of the city's. The probe is kept at
`~/.cache/tk-zlot608.22/promptfoo-probe/`. Through its `exec:` provider it
drove a clean Claude run and a clean Codex run, and graded both through a
command that runs Claude, keeping the judge's reasons. It does three things by
default that a replay must never do:

- **It caches.** A second run of the same config without `--no-cache` returned
  all four answers from its cache in under a second and reported "4 passed".
  The model is chosen inside the command, so it is not part of the cache key,
  and a re-run after a model change would report the old model's answers.
  Within the first run, the second grading of an identical answer also came
  from the cache.
- **It sends telemetry**, unless `PROMPTFOO_DISABLE_TELEMETRY` is set, and
  then still sends one opt-out ping per process
  ([telemetry](https://www.promptfoo.dev/docs/configuration/telemetry/),
  [FAQ](https://www.promptfoo.dev/docs/faq/)).
- **It can share results**: sharing is opt-in until a Cloud login, after which
  runs can upload results on their own
  ([sharing](https://www.promptfoo.dev/docs/usage/sharing/)).

Its own Codex provider supports Codex SDK versions below 0.175.0 and bundles
its own CLI, while the city runs codex 0.177.3
([Codex SDK provider](https://www.promptfoo.dev/docs/providers/openai-codex-sdk/)),
so a replay through it would not run the agents' Codex. The install was 576
packages and 678 MB.

## What the design builds for the gap

No primitive runs a fixed case on an agent class's model, grades it, counts it
against a bar and keeps the result. So the design builds `gctk replay` over the
two CLIs the agents already run, and keeps the replays and their last runs in
the pack's state directory. The replays and the runs are state the pack keeps,
so the build adds a warrant entry, "Kept replays", to
[warrants.md](../../docs/warrants.md) that cites this search.
