---
name: Gas City search for who a sitting waits on (tk-tpjra28)
description: The primitives searched in Gas City and Claude Code for marking a converse sitting's tmux session with who it waits on, the operator or work, a probe of the Stop hook that runs the mark in a real Claude Code session, the read and write costs that set its bounds, and the one measured lag after a return. Read it when reviewing gctk session waiting-on, gctk's tmux adapter, the Stop hook the converse overlay registers, or the title line the converse templates set, as AGENTS.md asks of a change that adds operational surface.
---

# Gas City search for who a sitting waits on

This change adds one gctk verb, `gctk session waiting-on`, gctk's tmux adapter
(`services/gctk/internal/tmux`), two tmux session user options, `@waiting_on`
and the verb's own `@stay_handback_at`, and a Stop hook in
`overlays/converse-compact`, the overlay the Claude converse agents run. It changes the title line the four `converse-<model>` templates
set. It adds no order, script, metadata key, bead kind or lifecycle state, and
it accommodates no behavior of Gas City. Each need below names the primitive
searched, at `gastownhall/gascity` main 409386182ee6 (read 2026-12-28), and
Claude Code 2.1.358, the version this host runs.

The need is the operator's: a sitting's tab says whether the sitting waits on
them or on work it sent, so a sitting that needs them stands out from one that
does not yet. The record already decides it. A sitting that holds its
conversation keeps it in progress under its alias, and a sitting that stays
for work it sent leaves it open under its alias with an open gate of the
stay's type blocking it (`conversation.Staying`, `person.Stays`).

## Publish who a session waits on, where a terminal-side reader reads it

**Program status: not covered.** It carries a program's own report over the
OSC 7501 protocol, whose root states are idle, working, done, blocked and
error, with block kinds permission, question and auth (`ProgramState` and
`ProgramBlockKind` in
[internal/runtime/program_status.go](https://github.com/gastownhall/gascity/blob/409386182ee6/internal/runtime/program_status.go)).
No state says a session waits on work, and the pack cannot add one, because the
state is the program's own claim. gc's tap publishes the report to the pane
options `@gc_ps` and `@gc_ps_text`, guarded by a nonce in `@gc_ps_tap`
([internal/runtime/programstatus/tap/publisher.go](https://github.com/gastownhall/gascity/blob/409386182ee6/internal/runtime/programstatus/tap/publisher.go)).
The city switch, `[session] program_status`, is `off` by default
([docs/reference/config.md](https://github.com/gastownhall/gascity/blob/409386182ee6/docs/reference/config.md)),
and this city's `[session]` table does not set it.

**Session metadata: not covered.** `Provider.SetMeta` writes a key to the
session's tmux environment, and mirrors one key of Gas City's own,
`GC_RESTART_REQUESTED`, into the session user option `@GC_RESTART_REQUESTED`
for a reader that lists panes
([internal/runtime/tmux/adapter.go](https://github.com/gastownhall/gascity/blob/409386182ee6/internal/runtime/tmux/adapter.go),
`restartRequestedOption`). The commands that write a session's metadata are
`gc runtime`'s, which write only the lifecycle keys of drain, drain-ack,
request-restart and undrain, and the hold `heartbeat` sets on the session's
bead ([docs/reference/cli.md](https://github.com/gastownhall/gascity/blob/409386182ee6/docs/reference/cli.md),
"gc runtime"). No command writes a key a pack names. The mirror is the form
this change takes: `set-option -t <the session's pane> <option> <value>` sets a
user option on the session the pane runs in.

**Registered waits: not covered.** `gc session wait --on-beads` and the waits
`gc wait list` shows are kept in the store, and nothing publishes them to tmux
([docs/reference/cli.md](https://github.com/gastownhall/gascity/blob/409386182ee6/docs/reference/cli.md),
"gc session wait" and "gc wait"). A sitting's stay does not use one
([warrants.md](../../docs/warrants.md#the-stays-gate)).

**Session states: not covered.** A `gc session list` row carries the session's
lifecycle state, and program status only when the supervisor's API serves the
read and its server reports one
([docs/reference/cli.md](https://github.com/gastownhall/gascity/blob/409386182ee6/docs/reference/cli.md),
"gc session list").

**Titles: Gas City sets none.** No Go file outside the tests under `internal/`
or `cmd/` names `set-titles`. `session_live` is "re-applied on config change
without triggering a restart"
([docs/reference/config.md](https://github.com/gastownhall/gascity/blob/409386182ee6/docs/reference/config.md)),
so the converse templates' title line, which already reads Gas City's drain
flag, reads the option too, and a changed line reaches running sittings.

## Run a reader each time a sitting ends a turn

**Gas City's own hooks: no Stop.** Its Claude hooks run at SessionStart
(`startup`), PreCompact and UserPromptSubmit
([internal/hooks/config/claude.json](https://github.com/gastownhall/gascity/blob/409386182ee6/internal/hooks/config/claude.json)).
A pack ships a hook of its own through an agent's overlay, `overlay_dir` on a
`[[patches.agent]]` stanza (`OverlayDir` in
[internal/config/patch.go](https://github.com/gastownhall/gascity/blob/409386182ee6/internal/config/patch.go)),
which this change composes: the Stop hook rides `overlays/converse-compact`,
which `pack.toml` already gives the Claude converse agents and no other agent.

**`gc hook run`: not covered.** It runs a hook's command under a hard timeout,
but its child is the gc executable with the arguments given
([docs/reference/cli.md](https://github.com/gastownhall/gascity/blob/409386182ee6/docs/reference/cli.md),
"gc hook run"), so it cannot bound gctk. The verb bounds its own reads instead,
through the ledger's context, which kills the processes a read started once the
bound passes.

**Claude Code: a Stop hook, run in the background.** Stop runs when the main
agent has finished responding, and a command hook with `"async": true` runs in
the background without blocking (code.claude.com/docs/en/hooks). The probe
below shows 2.1.358 honouring it.

## Read who the sitting waits on

The reads are native: bd's listing of the beads assigned to the sitting's
alias, open or in progress, and of the beads the conversation's `blocks` edges
name, through `gc bd list`. The rule is the pack's own. A conversation is the
pack's bead shape (`conversation.IsCandidate`, `conversation.Shape`), its
assignee the sitting's alias (`conversation.IsAssignee`), and a stay is a gate
of the pack's own type (`person.Stays`), the rules the board reads a stay by.
No Gas City noun carries "holds its conversation" or "stays for work", so the
mark is no converter (docs/review-arch.md, "Pack nouns and converters"): it
copies no Gas City field, and publishes the pack's own reading of the pack's
own record. Its warrant is [warrants.md](../../docs/warrants.md#who-a-sitting-waits-on).

## Tell a hand-back since the stay from the stay's own

The operator's yes on gate tk-39a9bvi has a staying sitting read as waiting on
them once it records a hand-back after the one it posted as it stayed. The
conversation keeps only its latest hand-back, `gc.handback` with its time
`gc.handback_at`, each one replacing the last (`gc-helm.sh handback`), so the
verb keeps the time it first read the stay with and compares the next ones
with it. The value needs a home that lives as long as the sitting's session.

**Session metadata: not covered,** by the finding above: no command writes a
key a pack names.

**A metadata key on the conversation: not taken.** bd would keep it across a
restart, which a tmux session does not. It would also make the hook a writer
to the store at every stay, and add a key to `lifecycle/lifecycle.toml` that
only this verb reads. The gate put the tmux session's trade to the operator,
"A sitting that restarts while your answer is owed goes back to 'waiting on
work'", and they answered yes.

**A tmux session user option: taken,** in the form `@waiting_on` takes, read
back with `show-options -q -v`, which prints nothing for an option the session
does not hold and the value with a newline for one it holds. The option dies
with the session, so a restart starts the next reading of a stay afresh.

## Naming

The option and the verb say who the sitting waits on: `@waiting_on`, with the
values `operator` and `work`, and `gctk session waiting-on`. Gas City's
`gc session wait` and `gc wait` name a wait registered in the store, which the
mark neither reads nor writes, and the verb sits under gctk's `session` noun,
beside `session title` and `session beacon`, which also name what they write.
The option's name takes no `@gc_` or `@GC_` form, which Gas City's own options
take, and no environment variable carries it: a `GC_` name is Gas City's
("keys gc sets itself (GC_*, BEADS_*, BD_*, GT_ROOT)",
[docs/reference/config.md](https://github.com/gastownhall/gascity/blob/409386182ee6/docs/reference/config.md)),
and an environment variable passes into every process the session starts
later. `@stay_handback_at` names what it holds, the hand-back time a stay was
first read with, and no reader on the terminal's side needs it.

## The probe: the Stop hook in a real Claude Code session

Run 2026-12-28 at 09:21Z on Claude Code 2.1.358 with Haiku, in a private tmux
server, under `env -i` with the profile's home, `GC_ALIAS` set to a recorded
conversation's alias, and the overlay's `settings.json` staged in the work
directory. The hook line ran as committed. `GCTK_BIN` named a wrapper that put
a stub `gc` first on `PATH` and ran the branch's gctk. The stub answered from
the recorded rows in `services/gctk/internal/cli/testdata/waiting-on`, logged
each call with its time, and held the assignee listing 8 seconds.

| Time (s) | Event |
|---|---|
| 0.000 | the first turn is sent |
| 1.238 | its answer is on screen |
| 1.354 | the hook starts gctk, with the pane's `TMUX` and `TMUX_PANE` and the alias |
| 1.731 | the second turn is sent |
| 2.490 | its answer is on screen, while the first hook's listing still waits |
| 10.053 | `@waiting_on` reads `operator` |

The turn's end does not wait for the hook: the second turn was answered while
the first hook's read was held. The transcript's `stop_hook_summary` lists the
hook with no duration beside the profile's own Stop hook, which took 80 ms.
Two more turns switched the stub to the staying row and then to no
conversation, and the option read `work`, then nothing, within five seconds of
each turn's end. No line the verb printed reached the model: the transcript of
the four turns holds no `waiting_on`. The transcript and the call log are kept
in `~/.cache/tk-tpjra28/probe/` on the host.

## What a mark costs, and its bounds

A read of the store took one to two and a half seconds on this host at a load
average of about 107: `gc bd show` 1.0 s, `gc bd list --id` 2.4 s and
`gc bd dep list --type blocks` 0.9 s (this bead's research pass, 2026-12-28).
At a load average of about 22, `gc bd where --json` took 0.19 s and the
assignee listing 0.28 s. A mark makes three reads, `gc bd where`, the assignee
listing and, for an open conversation, the listing by id. Its bound,
`waitingOnBound` in `services/gctk/internal/cli/session_waiting.go`, leaves a
loaded store several times that.

The write comes after the read however the read ended, so it has a bound of
its own, `markWriteBound` in `services/gctk/session/waiting.go`. A write that
shared the read's bound could not start once a read had used it up: Go's
`exec.Cmd.Start` returns the context's error for a context already done
(`os/exec/exec.go`, Go 1.27), so the option would keep its last value. Timed on
2026-12-28 at a load average of about 29, a read-only `tmux display-message`
round trip to the city's tmux server, which held 28 sessions, took a median of
151 ms and at most 482 ms over 40 runs, and a `tmux set-option` or
`set-option -u` on a private server with one session took a median of 9.8 ms and
at most 52 ms over 80.

## The lag after a return

When the work a stay waits for comes back while the sitting is up, the mark
reads `work` until a turn ends. Measured once, on a sitting attached and up
since 2026-12-27T17:02Z: its stay's gate closed at 2026-12-28T06:56:21Z, Gas
City's notice "blocker <gate> closed — your dependent ... may be unblocked"
reached the sitting at 07:02:40Z, 6 minutes 19 seconds later, queued until a
safe boundary, and the return's hold ran at 07:04:27Z (the sitting's
transcript, read by this bead's research pass). The notice's latency is Gas
City's nudge delivery.
