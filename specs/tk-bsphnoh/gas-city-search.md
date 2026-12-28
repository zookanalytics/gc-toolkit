---
name: Gas City search for polecat-codex's empty nudge (tk-bsphnoh)
description: The Gas City behavior that polecat-codex's empty nudge avoids, the reason Gas City gives for it, its measurement in this city's Codex rollouts, the primitives searched that do not cover it, and the source fix with the bead that records it. Read it when reviewing the change, as AGENTS.md asks of a change that accommodates a behavior of Gas City.
---

# Gas City search for polecat-codex's empty nudge

The change sets polecat-codex's `nudge` to the empty string, and the
polecat-codex prompt carries the polecat nudge's text. It adds no script, verb,
key or state. It accommodates one Gas City behavior: Gas City types an agent's
nudge into a Codex session that it has just started with the role prompt as
the session's first turn. Symbols are cited at `gastownhall/gascity` main
68a2d72dbd (2026-12-28).

## The behavior and the reason Gas City gives

- Gas City passes a Codex agent's prompt on Codex's command line, as its first
  turn. The builtin `codex` profile sets `PromptMode: "arg"`
  (`internal/worker/builtin/profiles.go`).
- Once the session is up, Gas City types the agent's nudge when one is set.
  Step 6 of `launchOrchestration` in `internal/runtime/tmux/adapter.go` runs
  only `if cfg.Nudge != ""`, and `cmd/gc/template_resolve.go` takes the
  agent's nudge as written (step 12, `nudge := cfgAgent.Nudge`). An empty
  nudge types nothing, so the session's only instruction is its prompt.
- `Agent.Nudge`'s documentation in `internal/config/config.go` gives the
  nudge's purpose: "Used for CLI agents that don't accept command-line
  prompts." Codex accepts one.
- Past the start, an empty nudge also silences the legacy claim backstop,
  which sends its claim nudge only to an agent whose nudge is not empty
  (`claimNudgeFor` in `cmd/gc/idle_nudge.go`). That backstop runs only with
  `[daemon] work_ladder = "off"` (`workLadder` in
  `cmd/gc/reconcile_steps_nudges.go`). This city runs the v2 reconciler with
  the ladder at its default, on, and the same documentation says claim
  recovery sends Gas City's own instruction "whatever Nudge says".
- Gas City knows that typed input aborts a running Codex turn. The codex
  profile says "Input typed into a running Codex turn aborts it (the
  2026-11-03 shadow: 18 of 20 mid-turn deliveries aborted their turn), so it
  declares the hold". The comment on `Provider.Nudge` names the cause,
  "Codex's Escape-led submit", and says nothing is typed while that turn is
  still running. `sendStartupNudgeWithRetry` retries a startup nudge that "a
  running turn, such as the startup turn of an argv prompt" held back.
- The startup nudge's call site names the race this change meets: "A
  resume-mode (or cold-start) session's startup nudge races the TUI's own
  boot: readiness detection and the TUI actually being able to accept input
  are not the same moment". This city leaves `[session] program_status` at its
  default, off, under which the startup ladder decides from the screen alone
  (`DecideStartup` in `internal/config/program_status.go`). A startup turn the
  pane does not yet show as running takes the nudge, and the nudge's submit
  aborts that turn.

## Tested against this city

Counted on 2026-12-28 from this city's polecat-codex rollouts dated 2026-12-13
to 2026-12-27, the Codex home's `sessions/2026/12/13` to `27` (codex-cli
0.167.2 and 0.177.3). The count reads each rollout's session metadata and
leaves out the 415 rollouts that a seat's subagent wrote. It sorts each of the
634 seat sessions by which of these comes first: the prompt message, a
`turn_aborted`, the end of the first turn, the nudge's message or the first
`gc hook --claim`.

| How the start went | Seat sessions |
|---|---:|
| The prompt was recorded, and the first turn claimed before any nudge arrived | 250 |
| The prompt was recorded, then the turn was aborted | 189 |
| The turn was aborted before Codex recorded the prompt | 172 |
| The prompt was recorded, and the nudge arrived as a turn of its own before the first claim | 23 |
| The prompt was recorded, and the first turn ended without a claim | 0 |

In all 361 aborted starts, the next message after the abort, past the context
Codex adds itself, is the nudge. So the typed nudge aborted those turns.

Over the same rollouts, 24 of 1,515 step closes ended the seat's task with no
claim and no drain, neither in the closing command nor after it. All 24 came
from sessions whose prompt the abort lost, in three rigs: 18 in one, 4 in
another and 2 in a third. No session that kept its prompt stopped that way.
gc-toolkit's rig had 147 seats that lost their prompt and no stop, because the
town's city.toml gives its polecat-codex a nudge that runs `gc prime` first,
which loads the prompt.

So Gas City's hold does not keep the startup turn whole here, and the nudge
adds nothing to a seat whose first turn runs: all 250 such seats claimed from
the prompt alone.

## Primitives searched that do not cover the need

- The `[session] program_status` switch at `on`. With it the startup ladder
  decides with Codex's own record, only to confirm a nudge it typed or to
  hold one while the program reports a dialog (`DecideStartup` in
  `internal/config/program_status.go`, and `Tmux.programStartupLadder` in
  `internal/runtime/tmux/program_status_decide.go`). The mid-turn hold
  governs the conversation lane and the starved-delivery bypass, and "Every
  other delivery is unchanged" (`HoldMidTurn` in the same file). Neither
  holds the startup nudge while the prompt's turn runs.
- `gc hook --claim --drain-ack` (`cmd/gc/cmd_hook_claim.go`) claims or drains
  in one call, and a seat runs it only when its instructions tell it to. A
  seat that lost its prompt has lost those instructions.

## The fix at the source

Upstream PR 6521, "fix(tmux): keep Codex startup prime and nudge atomic",
folds the nudge into the argv prompt, in +94 −9 lines over 4 files:
`internal/runtime/tmux/adapter.go`, its startup test, and the runtime tmux
test manifest with its test. It was opened on 2026-09-22, and on 2026-12-28
it conflicts with upstream main and has no review. The city's gc is built
from its fork at b144e85f40, which does not carry it. Upstream finding
tk-mcvcpad records the fault and the PR. The external-issue skill gives a bug
that the city's own configuration fixes that configuration change as its fix,
and the fork carries no patch for it. An empty nudge leaves nothing to fold,
so the change stays correct once the source fix lands.
