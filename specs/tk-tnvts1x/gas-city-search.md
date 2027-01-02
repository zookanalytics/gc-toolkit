---
name: Gas City search for the hand-back a stay began with
description: The search the arch check asks for before the pack adds gctk conversation handback, its --stay mark and the gc.stay_handback key. What Gas City and bd ship for recording which message a session sent a person and whom it waits on, read at named upstream commits, and why the pack marks the stay's hand-back on the conversation. Read it when checking the stay's hand-back warrant, or a change to the mark or to who records it.
---

# Gas City search for the hand-back a stay began with

A converse sitting that stays waits for the one piece of work it sent, and its
conversation reads as waiting on that work, not on the operator. While it
stays, the sitting can still post the operator a hand-back, such as a decision
it needs or a report. Before this change nothing on the board, a PR's status or
the operator's tab said that the sitting now waited on them. This change marks
which hand-back each stay began with, so a hand-back recorded after it says the
sitting has spoken to the operator since. The rule that reads it is
`handback.SinceStay` (`services/gctk/handback`), and `person.Stays` reads the
rule for the board, a PR's status and the tab.

## The surface and the need

- `gctk conversation handback <conversation> --file -` records a sitting's
  hand-back on its conversation as `gc.handback`, with the time as
  `gc.handback_at`. It is the writer `gc-helm.sh handback` held, moved into
  gctk.
- `--stay` also marks the record as the one a stay began with, in the
  `gc.stay_handback` key, which names the record's time and the open stay gate
  the conversation waits on. The stay skill's waiting case passes it.
- `gctk conversation handback <conversation>...` with no `--file` prints the
  hand-back each conversation records, one JSON line each, for the shell
  readers that read the keys themselves before this change.

The need is the one the research on this bead measured, from the converse
transcripts on this host on 2026-12-30. In 34 stays, 26 by Claude sittings and
8 by Codex sittings, six recorded a hand-back after their stay's own. In one of
them the operator owed a move for about 70 minutes with nothing showing it. The
operator approved the course in conversation tk-u712lyu: the command that
records a sitting's messages moves into Go and notes which message each stay
began with. The research, and the approach the design chose within that course,
the stay step's `--stay`, are in the comment thread of tk-tnvts1x.

## What Gas City and bd ship near the need

Read at `gastownhall/gascity` main a4006e1ab074 and bd 1.4.2 (581c4b783230),
the bd this city runs. The research read Gas City at b463ed37e577, and none of
the files cited below changed between the two commits.

- **The session wait.** [gc session wait](https://docs.gascity.com/reference/cli#gc-session-wait)
  registers a session's wait on beads. It records nothing a session sent, and
  the stay does not use it, for the reasons the warrant
  [The stay's gate](../../docs/warrants.md#the-stays-gate) gives.
- **The dashboard's needs-you for an agent.** `AgentNeedsYouReason` in
  `internal/api/dashboardspa/web/shared/src/agents/needsYou.ts` is
  awaiting-input, errored, rate-limited or stalled. Awaiting-input comes from a
  pending interaction, a prompt the provider raises, which the supervisor
  detects (`cmd/gc/pending_interaction_lane.go`). A hand-back is prose at the
  end of a turn and raises no pending interaction.
- **The dashboard's waiting-on-human row for a bead.** `waitingHumanRow` and
  `waitingHoldText` in
  `internal/api/dashboardspa/web/frontend/src/attention/beadsNeedingAttention.ts`
  read a bead as waiting on a person when it carries a non-empty
  `gc.checkpoint_hold` or `gc.founder_gate`, `gc.checkpoint=awaiting-human`, or
  a `hold:` label, and name the person from `gc.waiting_on`. No non-test Go in
  Gas City names any of these keys: a `git grep` for them at a4006e1ab074 finds
  them in that file and in no `.go` file. gc-toolkit neither writes nor reads
  them. The marker says that a bead waits on a person now, not which message
  began a stay, and its reader is Gas City's dashboard, which the board does
  not read. A `hold:` label does not fit a conversation either: the same file,
  citing `engdocs/contributors/hold-label-conventions.md`, calls `hold:mayor`
  and `hold:external` "the ONLY sanctioned hold values", and a sitting waiting
  on the operator is neither the mayor nor outside the bd instance.
- **bd's `human` label.** `HumanLabel` in `internal/beadmeta/hold_labels.go` is
  "bd's native label for a bead waiting on a person's decision". The board's
  human-needed ask reads it, but the stand rule checks the stay first, so a
  staying conversation with the label still reads as queued. `bd human respond`
  "adds comment and closes", and of `bd human dismiss` bd says "The issue is
  closed with a "Dismissed" reason" (their help in bd 1.4.2), so on a
  conversation either would close it outside its sitting's sign-off.
- **External messaging.** `LastMessageID` in `internal/extmsg/types.go`
  (`engdocs/design/external-messaging-fabric.md`) is the last message delivered
  on a binding between a session and an external provider's conversation, such
  as a Discord thread. No converse sitting has such a binding.
- **bd comments.** A comment carries its own time, but a conversation's
  comments are its visit comment's actions ("The actions are the
  conversation's comments, oldest first", `assets/scripts/pr-sitting-comment.sh`),
  so a hand-back kept as a comment would be published there.
- **The session's transcript.** Gas City reads a session's transcript after
  the session ends (`resolveSessionLogContext` in
  `cmd/gc/session_logs_resolve.go`, and `humaHandleSessionTranscript` in
  `internal/api`), and nothing on an entry says which text is a hand-back. That
  search is [specs/tk-6sn8yea/gas-city-search.md](../tk-6sn8yea/gas-city-search.md),
  and it is why the hand-back is recorded at all.

## Why the pack marks it on the conversation

The mark is one more metadata key on the conversation, written in the same bd
update as the hand-back it marks. bd's
[Issue Metadata](https://beads.gascity.com/core-concepts/metadata) page, as the
hand-back's search quotes it, calls metadata "the preferred extension point for
data that is specific to an integration, orchestrator, team workflow, or
experimental automation". The mark names the
stay's gate, which is already native (a bd gate the conversation waits on), so
a mark that names a gate the conversation no longer waits on reads as an
earlier stay's.

The sitting carries the mark, through `--stay`, because only the sitting knows
which hand-back a stay began with. For a first stay the record could infer it
as the first hand-back after the gate was filed. A second stay on a gate it
keeps, the stay skill's rework form, dates nothing it writes, so an inferred
mark would read that stay's own hand-back as a later one. The approach on
tk-tnvts1x weighs this and the other means.

## Where the search stops

The dashboard code and the Go call sites were read, not every page of Gas
City's documentation. A Gas City or bd primitive that records a session's
message to a person as such, with whom it waits on, would tell against the
mark. None turned up in the searches above, and the warrant
[The stay's hand-back](../../docs/warrants.md#the-stays-hand-back) retires
when one ships.

## The writer's move into gctk

The move adds no need of its own. The hand-back writer grows a mode and a key,
so under the repository's rule for new pack code its intent moves into gctk
whole. `gc-helm.sh handback` stays as a bridge that hands its input to the new
verb, because a converse sitting's prompt is rendered when its session starts,
and on 2026-12-30T23:43Z sixteen open sittings had prompts that name the old
verb, the oldest from 2026-12-18. tk-k7ci43w removes the bridge once no open
sitting's prompt names it.
