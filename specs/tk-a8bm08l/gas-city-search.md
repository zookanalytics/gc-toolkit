---
name: Gas City search for gctk refinery land (tk-a8bm08l)
description: The primitives searched in Gas City, Gas Town and Claude Code for refusing a second land of a bead while one runs, with what each covers and why the gap is the verb's lock. Read it when reviewing gctk refinery land, its exit 3 or its lock file, as AGENTS.md asks of a change that adds a gctk verb.
---

# Gas City search for gctk refinery land

This change adds one gctk verb, `gctk refinery land <bead>`, with an exit
status of its own (3) and a lock file per bead while it lands,
`land-<bead>.lock` in the city's `.gc/runtime/packs/gc-toolkit`. The merge-push
step of `mol-refinery-patrol` calls the verb in place of `refinery-land.sh`,
which the verb runs. The lock is a pack noun, so the change lands its warrant.
It adds no order, no bead key and no lifecycle state.
Each need names the primitive searched, at `gastownhall/gascity` main
a1ee88afd306 (2026-12-28), `gastownhall/gascity-packs` 66897e7132c9 (the
version that gascity commit pins in its `go.mod` and bundles as the gastown
pack), and Claude Code 2.1.358 as installed on this host, with its
documentation read on 2026-12-28.

## Refuse a second land of a bead while one runs

**Not covered by Gas Town.** Gas Town's refinery lands inline in its
merge-push step and holds nothing for the bead: the `direct` path runs
`git -C "$MERGE_WT" push origin "HEAD:$TARGET"` and the `mr` path
`git push origin HEAD:$BRANCH --force-with-lease`, each in the step's own
shell block, with no lock, no check for a land already running and no handling
of a call that outlasts its tool call (`gastown/formulas/mol-refinery-patrol.toml`,
step `merge-push`, at gascity-packs 66897e7132c9).

**Not covered by Gas City.** Gas City's per-bead lock,
`sourceworkflow.WithLock` (`internal/sourceworkflow/sourceworkflow.go`), "Guarantees
at-most-one concurrent graph-workflow launch or recovery per (scopeRef,
sourceBeadID) across processes". Its callers are gc's own launch and recovery
paths (`internal/sling/sling.go`, `internal/sling/sling_core.go`,
`cmd/gc/cmd_convoy_dispatch.go`, `cmd/gc/cmd_formula.go`), it waits for the
holder where a land must refuse, and no gc command runs a caller's command
under it (`docs/reference/cli.md`). The config reference
(`docs/reference/config.md`) bounds sessions, not the processes a session
runs: `max_active_sessions`, "the agent-level cap on concurrent sessions", is
already 1 for the refinery (`agents/refinery/agent.toml`), and `idle_timeout`
and the orders' `max_timeout` bound a session's idleness and an order's
dispatch. None of them sees a second process one session starts for one bead,
which is the failure: the refinery that ran five lands of one bead was one
session holding one claim.

**Partly covered by Claude Code, and not enough.** Claude Code moves a
foreground command into the background "When a foreground command reaches its
timeout" ([tools reference](https://code.claude.com/docs/en/tools-reference),
"Foreground commands that move to the background"), and when a message
arrives while it runs, "that work moves to the background and keeps running"
([interactive mode](https://code.claude.com/docs/en/interactive-mode), "When
Claude Code sends what you queued"). The installed binary's notice for a moved
command tells the session "It is running now: do not start a second copy while
it runs.", and it refuses to start a command only when it is "this same
command, in this directory", which "was moved to the background". Both leave
the session to judge whether its land still runs, and the refusal stops no land
written another way. The refinery session in this city that ran five lands
of one bead on 2026-12-21, on Claude Code 2.1.353 (the research comment on
tk-a8bm08l), started them as a pipe into `tail -30`, a `cd` with a redirect, a
`timeout 580` wrapper and two detached python3 subprocesses, in turn. Neither
reaches a land another session started, or a session of another provider.

**Not covered by Claude Code's switches either.** `BASH_MAX_TIMEOUT_MS` is the
"Maximum timeout the model can set for a foreground Bash or PowerShell tool
command" ([environment variables](https://code.claude.com/docs/en/env-vars)), so
it does nothing unless each call asks for the longer timeout, and a message
still moves the command. `CLAUDE_CODE_DISABLE_BACKGROUND_TASKS=1` "disables
auto-backgrounding, so a command that reaches its timeout stops instead"
(tools reference, same section), which would stop a land partway when a call
asked for too short a timeout.

So the verb holds the refusal itself: a flock(2) on the bead's lock file,
taken without waiting and held while `refinery-land.sh` runs, which the kernel
frees when its holder ends, however it ends. It follows the gctk locks that
already guard one act per bead or per start, the acceptance lock
(`services/gctk/recommendation/lock.go`), the dispatch lock
(`services/gctk/arm/lock.go`) and the distiller's start lock
(`services/gctk/distiller/lock.go`).

## A status the step can name

**Not covered.** `refinery-land.sh` exits 0, 1, 2, 4 and 6, and the step names
each. A refusal needs a status the step can tell from a failed land, because
the step runs a land again on exit 1 and sends a second exit 1 to a patrol
finding. The verb passes the script's status through unchanged and exits 3,
gctk's status for a refusal, only when it started nothing because another land
runs.

## Keep the lock until the land ends

**Covered by the host adapter, composed.** The verb starts the script through
gctk's host adapter, `host.Spec` with `Session`, so the script leads a process
group of its own, and passes a SIGTERM, SIGINT or SIGHUP it gets on to that
group with `SignalGroup`, as `rig.Lead` ends a served copy's whole group when a
signal reaches it (`services/gctk/internal/rig/serve.go`). The verb ends, and
frees the lock,
only once the script has ended. Claude Code's own stop still reaches the land:
"when you stop a background task from `/tasks` or Claude Code stops it at
exit, processes that detached from the task's shell, such as ones started
under `setsid` or `timeout`, stop too" (interactive mode, "How backgrounding
works").

## A warrant

**[The land lock](../../docs/warrants.md#the-land-lock).** A pack noun is a
state or a mechanism the pack keeps in the platform's place
([review-arch.md](../../docs/review-arch.md#the-checks), check 2). A lock a
caller holds on a bead is one, as the acceptance lock's warrant records
([Accept's lock](../../docs/warrants.md#accepts-lock)): Gas City keeps its
per-bead lock inside its own launches. The land lock leaves Gas City's claim,
the bead's assignee and status, the one record of who works the bead. It keeps
the claim's holder from running its own land twice.
