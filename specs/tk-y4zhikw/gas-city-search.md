---
name: Gas City search for the stand-in reader's one-turn model call
description: The search the arch check asks for before gctk adds `gctk conversation stand-in`, the Claude Code adapter's one-turn call and the Codex adapter. What Gas City ships for running one model turn on a prompt, outside any agent session, read at a named upstream commit, and why the change runs the provider CLIs through gctk's adapters instead. It also says why the command takes the operator's turns from the sitting rather than from Gas City's session-log reader. Read it when checking whether the stand-in's call can move onto a Gas City primitive.
---

# Gas City search for the stand-in reader's one-turn model call

Before a converse sitting posts a message that asks the operator something, it
has a stand-in read it: one model turn that sees only what the operator typed in
the conversation and the message, and reports what it could not follow. The
change adds this surface:

- `gctk conversation stand-in`, a new verb.
- A one-turn call in the Claude Code adapter (`internal/claudecode`, `Run`).
- A Codex adapter (`internal/codex`), which runs one turn of `codex exec`.

The read must be clean. It runs no session, loads none of the city's or the
project's instructions, has no memory and no tools, and has a time limit. The
search asks what Gas City already ships for such a call
([review-arch.md](../../docs/review-arch.md#the-checks), check 1).

Gas City ships nothing that runs one model turn on a prompt and hands back the
reply. Every model call it makes is a turn of an agent session, which starts
from an agent template. A session starts with that template's prompt, the rig's
project instructions and the provider's hooks. That is the context a clean read
must leave out. So gctk runs the provider's own CLI headless, through one
adapter per CLI, as it already does to ask Claude Code where memory lives.

## What was searched

Each was read at upstream `gastownhall/gascity` commit
`77bf378d155a634d7ce62f8e3a6e6ba2cd8f8562` (2026-12-11).

| Primitive | Where | Why it does not cover the call |
|---|---|---|
| `gc session new <template>` | `cmd/gc/cmd_session.go` (the `new` command) | It creates a chat session from an agent template. The session runs the template's prompt, the rig's instructions and the provider's hooks, and a reply goes to its transcript, not back to a caller. |
| `gc session submit`, `gc session nudge` | `cmd/gc/cmd_session.go` (the `submit` command) | Each delivers a message to a session that already exists, the sitting's own included. A turn in the sitting's own session is the reader the change must avoid, since it knows everything the sitting read. |
| The `one_shot` lifecycle | `internal/config/config.go`, `AgentLifecycleOneShot` and the agent config's `Lifecycle` field: "the command is expected to do bounded work and exit cleanly" | It changes how the runtime treats an agent session's exit. The session is still an agent's, started by the reconciler with the agent's template and runtime. |
| `gc converge` | `cmd/gc/cmd_converge.go`, `internal/convergence` | A bounded loop over a root bead, a formula and a gate, whose steps agents carry out. It runs no model call of its own. |
| The ACP runtime's prompt | `internal/runtime/acp/acp.go`, `(*Provider).sendPrompt` | It sends a prompt to a live ACP session that the runtime started and holds. |
| `gc agent-script` | `cmd/gc/cmd_agent_script.go` | It runs a deterministic YAML script for examples and demos, and calls no model. |
| `gc session logs <session>` | `cmd/gc/cmd_session_logs.go`, `internal/sessionlog` (Codex rollouts through `FindCodexSessionFilesByID`) | It reads a session's transcript and runs no model. The next section says why the command does not use it for the operator's turns either. |

## The operator's turns come from the sitting

The reader's first input is what the operator typed in the conversation. Gas
City's session-log reader could seem to supply it, and was measured for the job
on 2026-12-12:

- On a Claude session, `gc session logs <session> --json --tail 0` returns the
  transcript's entries. A nudge from the city (`[<city>] <agent> • <time>`), a
  skill's loaded text and a compaction summary come back in the same user role
  as the operator's typing. A turn the operator types while the sitting is busy
  is logged only as a `queue-operation` record. A filter over these would need
  to know every kind of text Claude Code puts in a user turn, and each release
  can add one.
- On a Codex session of this city, it answered `no session file found`. It
  looks for Codex sessions only under `~/.codex/sessions` of the home gc runs
  under and in the city's `observe_paths` (`sessionlog.DefaultCodexSearchPaths`
  and `mergeCodexSearchPaths`). This city's Codex sessions keep theirs under
  their own account's home, which `observe_paths` does not name.

The sitting tells its operator's turns from city text in its own thread on
either provider. So the command takes them from the sitting, verbatim, and reads
only the conversation's description from the store, for the case where the
operator has typed nothing yet.

## What the change composes

- The provider CLIs' own headless modes: `claude -p` with `--safe-mode`,
  `--restricted`, `--strict-mcp-config`, `--disable-slash-commands`,
  `--no-session-persistence`, `--tools ""` and `--max-turns 1`, and
  `codex --no-daemon exec` with `--ephemeral`, `--skip-git-repo-check`, the
  read-only sandbox and the account's apps and hooks off. These are the forms
  the stand-in was measured with.
- `GC_PROVIDER`, which Gas City sets in each session's environment, to pick the
  sitting's own provider.
- The ledger's read of one bead for the conversation's description.
