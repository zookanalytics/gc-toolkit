---
name: Gas City search for a scenario run's effort (tk-zlot608.33)
description: What Gas City provides toward starting a lesson scenario's run at its class's effort, with upstream citations. It covers reading a class's resolved options, reading the flags they render to, running a prompt as a class, and how Gas City renders effort for claude and codex. Read it to review the effort launch.sh passes, the option refusal it adds and the effort key in its usage log.
---

# Gas City search for a scenario run's effort

A lesson scenario's run is one start of the class's CLI by
`promptfoo/launch.sh`. It took the class's model and not its effort, so it ran
at the CLI's default while the city runs each Claude class at the effort its
provider sets. The change has `launch.sh` read the class's effort, pass it the
way Gas City renders it, refuse a class that sets an option the run does not
handle, and write the effort it asked for in its usage log line. This is the
search behind each.

Searched in `gastownhall/gascity` main at 920375bbb5 (committed
2026-12-31T15:43:32Z), read from the `upstream` remote of the city's checkout of
Gas City, with gc 1.4.3 on this machine. The research this build follows is the
`## Research` comment on tk-zlot608.33, whose findings F1 to F3 this page
carries.

## What each need found

**A read of a class's resolved options.** Nothing prints them whole.
`gc config explain --agent <name>` prints an agent's fields with provenance and
no options, and `--json` works only with `--provider`. `gc config explain
--provider <name> --json` prints the provider's merged options as
`resolved.option_defaults` (the JSON payload in `cmd/gc/cmd_config.go`), without
the agent's layer. The agent's layer is the agent's `OptionDefaults` in `gc
config show --json`. `ComputeEffectiveDefaults` in `internal/config/options.go`
puts the agent's option defaults over the provider's, and `mergeAgentOverrides`
in `internal/config/resolve.go` also adds options inferred from the agent's own
args. No agent in this city writes args (`gc config show --json`, 2027-01-01),
so the two reads `launch.sh` already made give Gas City's value for every class
here. The API's session response carries a live session's effective options,
which needs a live session of the class, and its agent and provider responses
carry no agent layer (`handler_sessions.go`, `handler_agents.go` and
`handler_providers.go` in `internal/api`).

**A read of the flags those options render to.** Nothing prints them.
`BuildProviderLaunchCommand` in `internal/config/launch_command.go` renders a
class's start command, and its callers start sessions
(`cmd/gc/cmd_session.go`, `internal/api/handler_session_create.go`); none
prints the command. `resolved.option_flags` in `gc config explain` holds only
permission flags written in args (`OptionFlags` in
`internal/config/provider.go`), and is null for every provider here. `gc start
--dry-run` prints agent names and sessions (`printDryRunPreview` in
`cmd/gc/cmd_start.go`). A search of the issues and pull requests on
`gastownhall/gascity` on 2027-01-01, for an agent's resolved or effective
options and for printing a launch command, found none that would add such a
read. So `launch.sh` maps each option it passes to the CLI's flag itself, as it
already did for the model.

**Running a prompt as a class.** No command does. `gc prompt synth` and
session title generation run a provider with its args and print args, and no
option flags (`defaultPromptSynthRunner` in `cmd/gc/cmd_prompt.go`,
`internal/api/title_generate.go`). So `launch.sh` keeps its own start of the
CLI, as the design's search found for the model
([../tk-zlot608.22/gas-city-search.md](../tk-zlot608.22/gas-city-search.md)).

**How effort renders.** `effortOption` in `internal/worker/builtin/profiles.go`
renders a tier as `--effort <tier>` for claude, and `codexEffortOption` renders
it as `-c model_reasoning_effort=<tier>` for codex. The empty value is the
"Default" choice, which renders no flag. `launch.sh` renders the same forms.

**An option Gas City adds later.** Because nothing prints the rendered flags, an
option Gas City adds reaches no run until `launch.sh` maps it. The claude
options schema is `permission_mode`, `effort` and `model`, and codex adds
`sandbox` (`profiles.go`). A run has no tools, so `permission_mode` and
`sandbox` have nothing to act on. `launch.sh` refuses a run whose class sets any
other option it does not pass, so a new option stops the runs with its name
rather than leaving them on a lighter agent with nothing to say so.

## Why the logic stays in launch.sh

The pack's rule puts new pack code in gctk, and leaves out tooling that runs
only on this repository (AGENTS.md). The suite runs only this repository's
instructions, and the design records that its launcher stays a shell script
beside it for that reason (`specs/tk-zlot608.22/design.md`, "What still has to
be written around promptfoo"). `launch.sh` already held both reads the effort
comes from, so the effort joins them there.
