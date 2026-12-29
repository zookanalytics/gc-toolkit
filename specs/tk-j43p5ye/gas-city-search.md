---
name: Gas City search for the beacon after a compaction (tk-j43p5ye)
description: The primitives searched in Gas City, bd and Claude Code for printing a session's beacon again after a compaction, what gc prime's SessionStart path would do if it ran then, the reason Gas City gives for running that path on a start alone and its measurement in this city, and the fix at the source. Read it when reviewing gctk session beacon or the SessionStart hook the Claude overlays register, as AGENTS.md asks of a change that adds operational surface or accommodates Gas City.
---

# Gas City search for the beacon after a compaction

This change adds one gctk verb, `gctk session beacon`, and one read to gctk's
runtime adapter, `CityName`. Each Claude overlay registers the verb in a
SessionStart hook matched on `compact`. The change adds no order, script,
metadata key, bead kind or state. It also accommodates a behavior of Gas City:
its Claude hooks run its SessionStart hook on a start alone. Each need below
names the primitive searched, at `gastownhall/gascity` main 12c515e49aa5
(2026-12-19) and Claude Code 2.1.353.

The need comes from the city's fork. The fork passes an agent's prompt to
Claude as its system prompt, with the beacon line in front of it. A compaction
keeps the system prompt and summarizes the conversation, so today that copy is
the only beacon a compacted conversation keeps. The fork's PR #281 takes the
beacon out of the system prompt, so that Claude's prompt cache matches from one
start to the next. With it alone, nothing prints the beacon after a compaction.

## Print the beacon after a compaction

**Gas City: not covered.** Its Claude hooks
([internal/hooks/config/claude.json](https://github.com/gastownhall/gascity/blob/12c515e49aa5/internal/hooks/config/claude.json))
run `gc prime --hook --hook-format codex` at SessionStart under the matcher
`startup`. PreCompact runs `gc handoff --auto "context cycle"`, and
UserPromptSubmit runs `nudge drain --inject` and `mail check --inject`. None
of them prints the beacon after a compaction.

`gc prime --hook` is the one command that prints the beacon. `prependHookBeacon`
in `cmd/gc/cmd_prime.go` puts `FormatBeaconAt`'s line
(`internal/runtime/beacon.go`) in front of the prompt. The other callers of
`FormatBeaconAt` build a launch's prompt (`cmd/gc/template_resolve.go`,
`cmd/gc/build_desired_state.go`) and the doctor's prompt budget
(`cmd/gc/doctor_prompt_delivery_budget.go`). No command prints the line alone.

Prime leaves the prompt out when the launch set `GC_STARTUP_PROMPT_DELIVERED=1`
and the hook names the event SessionStart
(`managedSessionHookPromptAlreadyDelivered`). So a hook that ran it after a
compaction would print the beacon and no prompt. Here is everything else its
SessionStart path does, read at 12c515e49aa5:

- **It takes the auto-handoff mail.** `primeHookContextSuffix`
  (`cmd/gc/prime_auto_handoff_inject.go`) renders the mail labeled
  `gc:auto-handoff`, then archives it once the output is written. The
  PreCompact hook has just sent that mail, so the mail would be taken at the
  compaction instead of at the next prompt's `mail check`. It comes after the
  step reminder in the output. Past Claude Code's 10,000-character cap on a
  hook's output, Claude shows a preview of the first 2,000 characters and
  keeps the rest in a file. So when the output passes the cap and the step
  reminder fills the preview, the mail is archived without being read.
- **It adds the unread mail and the step reminder.** Both are read only. The
  next prompt's hooks add both too: in the polecat session that built this
  change, the first prompt's hook printed the step reminder through
  `nudge drain --inject`.
- **It proves the session live first.** `primeHookLiveManagedSession` returns
  nothing for a session whose state is not active, awake, creating or
  start-pending. Prime then prints nothing, the beacon included.
- **It records the provider's session key.** It writes nothing once a key is
  set (`persistPrimeHookProviderSessionKeyAtCity`).
- **It starts a nudge poller** unless the supervisor dispatches nudges
  (`startNudgePollerUnlessDispatched`). This city's `[daemon]` sets
  `nudge_dispatcher = "supervisor"`, so it starts none.

Prime reads the hook's `source` from its input and uses it nowhere. So every
part of this path would run after each compaction, and so would whatever a
later Gas City adds to the path for a start. The path covers the line, but not
the line alone.

**bd: not covered.** bd holds work, and nothing in it writes to a session's
context.

**Claude Code: covers when the hook runs.** SessionStart's matchers include
`compact`, "Auto or manual compaction". For a SessionStart hook, "Claude Code
adds stdout it treats as plain text to Claude's context". The hooks guide's
"Re-inject context after compaction" gives this exact use
([Hooks reference](https://code.claude.com/docs/en/hooks),
[Hooks guide](https://code.claude.com/docs/en/hooks-guide), read 2026-12-19).
"Hook entries merge across settings levels rather than replacing each other",
so an overlay's project settings add the hook beside the ones Gas City's
`--settings` file carries.

**The gap:** a command that prints the beacon alone, with the name and the city
Gas City's hook would print. That command is `gctk session beacon`. It names the
session by `GC_ALIAS`, else `GC_AGENT` (`buildPrimeContextWithIdentity` in
`cmd/gc/cmd_prime.go`). It names the city as `loadedCityName`
(`cmd/gc/effective_identity.go`) does, through `applyWorkspaceIdentityBinding`
(`internal/config/site_binding.go`): the name `.gc/site.toml` binds, else the
declared one, else the root's base name. The runtime adapter reads the binding
first, then `gc config show --json`'s `Workspace.Name`. `configForDisplay`
(`cmd/gc/cmd_config.go`) fills that field with the resolved name when the config
declares none. It prints the line in the JSON shape Gas City's hook prints
(`writeProviderHookContextForEvent` in `cmd/gc/hook_output.go`).

## Reach every Claude agent the pack defines

**Gas City: one overlay per agent, and the pack's own overlay reaches too
far.** An agent takes one `overlay_dir` (`OverlayDir` on `Agent` in
`internal/config/config.go`, and on a patch in `internal/config/patch.go`).
Gas City stages it into the agent's work dir and merges an overlay's
`.claude/settings.json` into one already there (`copyOrMergeFile` in
`internal/overlay/overlay.go`, `MergeSettingsJSON` in
`internal/overlay/merge.go`). A pack's root `overlay/` directory goes to every
agent of the city instead (`PackOverlayDirs` in `internal/config/pack.go`,
`effectiveOverlayDirs` in `cmd/gc/agent_build_params.go`), and it is copied
into the city's root as well (`materializeCityRootPackOverlays` in
`cmd/gc/cmd_init.go`). This city imports gc-toolkit at city scope, so a root
overlay would also reach the agents of the other packs the city imports, and
it would merge into the city's own tracked `.claude/settings.json`.

So the hook goes in each of the four overlays the pack's Claude agents take:
converse-compact, cycle-recycle, gh-origin-guard and work-context. The gh
guard rides the same four, and `gh-origin-guard-wiring.test.sh` holds every
agent that is not Codex to an overlay that carries it.
`beacon_wiring_test.go` holds every overlay that carries the guard to the
beacon's hook, so a Claude agent added later through an overlay gets it too.
Codex reads no `.claude/settings.json`, and `gh-origin-guard-codex.sh` copies
only the overlay's PreToolUse group into a Codex home, so the Codex agents
take no beacon hook.

A session's fingerprint, which decides whether a change restarts it, hashes
the overlay directory's path and not its files (`ConfigFingerprint` and
`hashCoreFieldsExtra` in `internal/runtime/fingerprint.go`). So changing the
four files restarts no session, and a session started after the rig's
checkout advances stages the new files.

## Gas City's reason for a start alone, tested in this city

The reason is in gastownhall/gascity#797 (5036068b9e, 2026-04-17), which
narrowed the matcher from every source to `startup`. Its third reason is about
compaction: "PreCompact already handles compact. `gc handoff "context cycle"`
triggers a session restart with `wake_mode=fresh` → new process →
`SessionStart:startup` fires. Compact recovery still works under `matcher:
"startup"`." Its other reasons are about `resume` and `/clear`, which this
change leaves alone.

Since 7b3b913a6b (2026-05-01, "fix: add auto handoff for precompact") the
PreCompact hook runs `gc handoff --auto`, which "sends mail to self and returns
without requesting a restart" (`cmd/gc/cmd_handoff.go`). The reason predicts
that a compaction ends its session's process, and that a new process starts
with `SessionStart:startup`.

**The measurement**, made 2026-12-19 at 07:37Z with
[compaction-census.py](compaction-census.py), run as `python3 -I
compaction-census.py ~/.claude/projects <city root> 2026-12-05`. It read each
Claude transcript whose folder names a path in this city and that was modified
since 2026-12-05. Each `compact_boundary` record since then is one compaction.
For each one, the script checks whether an assistant turn follows the boundary
in the same transcript. For each one with no turn after it, it checks whether a
new transcript started in the same folder within 10 minutes.

| Count | Result |
|---|---|
| Compactions | 62, all auto, in 42 transcripts |
| By agent | 35 in Fable sittings, 12 in Opus sittings, 8 in polecats, 6 in the mechanik, 1 other |
| Continued in the same transcript | 49 |
| No turn after, and a new transcript within 10 minutes | 0 of 13 |
| `SessionStart:startup` recorded after a boundary | 0 |

No compaction restarted its session, so the reason does not hold here. In a
sampled sitting's transcript, the summary after the boundary itself records
the PreCompact hook's "Handoff: sent auto mail ... (restart skipped)".

## The fix at the source

Gas City's Claude hooks could print the beacon after a compaction: a
SessionStart entry matched on `compact` that runs prime in a mode printing what
fits after a compaction, such as the beacon and the handoff mail, and not the
prompt. Its size is one hook entry, one branch on the hook's source in prime,
and a test. It is recorded as the upstream finding tk-6kcn7au, deferred and
labeled `upstream-finding`, as the `gc-toolkit.external-issue` skill files a
problem in software this rig does not own. Whether it goes upstream is the
operator's decision. The course the operator answered yes to in conversation
gc-juyqti, as the work bead records it, puts the hook in the pack and holds
#281's merge until the hook lands. When Gas City prints the beacon after a
compaction, the verb and the overlays' hook retire
([warrants.md](../../docs/warrants.md#the-beacon-after-a-compaction)).
