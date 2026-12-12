---
name: Gas City search for the waiting-on-pr status and the PRs a PR waits on
description: The search AGENTS.md asks for before the pack adds the status value waiting-on-pr, the waiting_on key of `gctk pr status --json` and of the rig board's pull request, and engage's offer of the PR a PR waits on. What Gas City, bd and the packs Gas City publishes ship near that need, read at named upstream commits, and why the pack composes bd's blocks edges and Gas Town's pending record instead.
---

# Gas City search for the waiting-on-pr status and the PRs a PR waits on

A pull request that another open pull request holds now reads `waiting-on-pr`,
whatever that pull request's state, until it merges. Before this change it read
`needs-attention` or `working` depending on the other pull request's own state.
Every reason for `needs-attention` is now named. This change adds or widens
these pieces of surface:

- **`waiting-on-pr`, a new `status:` value.** `prstatus.Render` and
  `prstatus.Derive` give it. The landing order writes the label through
  `prstatus.Labels`, and `assets/scripts/pr-status-label.sh` spells it again
  for the old path.
- **`waiting_on`, a new key in `gctk pr status --json`.** It lists the open pull
  requests a PR waits on, by bead and title. `gc-helm.sh` engage offers each one
  beside the reasons, so engaging a PR still names everything that holds it.
- **`waiting_on`, a new key on the rig board's pull request.** It names each
  open pull request by bead, number and link. The page shows it as "waiting on
  #n". The board's Needs you counts two kinds of pull request need in place of
  one: those that need review and those that need attention.

The search was read on 2026-11-29 at `gastownhall/gascity` main 3c50c8bcfa9b,
`gastownhall/gascity-packs` main 44b9db7168f6 and `gastownhall/beads` main
3b9e9716641a.

## What Gas City and bd ship near the need

- **bd's dependency reads.** `bd dep tree` shows what blocks a bead, walked
  through its `blocks` edges (`depTreeCmd` in `cmd/bd/dep.go`), and `bd
  blocked` lists the beads that wait on another (`blockedCmd` in
  `cmd/bd/ready.go`). Both treat a blocker that owns an open pull request like
  any other blocker. Neither can stop at such a blocker or say that one pull
  request waits on another, and neither projects anything onto GitHub.
  `prstatus.Holding` already reads the same `blocks` edges through the ledger.
  This change only makes the walk stop at a bead whose `merge_result` is on Gas
  Town's pending record, and record that bead as a pull request the root waits
  on.
- **bd's `gh:pr` gate.** It waits for a pull request to merge
  (`checkGHPRWithRunner` in `cmd/bd/gate.go`), so it has the shape of a wait on
  another pull request. The city's waits on another pull request are `blocks`
  edges onto the bead that owns it, which the rework, the bring-current and the
  red-check asks file. A gate carries no status for the pull request that
  waits on it, so nothing would read it for the label or the board.
- **Gas City's pull request readiness monitor.** It reads each open pull
  request's draft flag, merge state, base and head refs and check rollup
  (`pullRequestsQuery` in `internal/githubmonitor/client.go`). It files a
  repair bead labeled `github`, `ci`, `repair` and `pr-monitor`
  (`cmd/gc/cmd_github.go`). It reads no dependency between pull requests, and
  it writes no label on a pull request.
- **Gas City's dashboard attention view.** Each row names why a bead needs the
  operator: `escalated`, `ready-unclaimed`, `stalled` or `waiting-human`
  (`BeadAttentionReason` and `selectBeadsNeedingAttention` in
  `internal/api/dashboardspa/web/frontend/src/attention/beadsNeedingAttention.ts`).
  It keeps the same rule this change keeps, that every row the operator sees
  says why, and it leaves out a bead that only waits on a dependency, as
  [What upstream says of the need](#what-upstream-says-of-the-need) quotes. It
  has no pull request states, and it says nothing about a pull request another
  pull request holds.
- **The packs Gas City publishes.** Gas Town's pending record names an open
  pull request by `merge_result` `pull_request_pending` or
  `pull_request_head_changed`, which the pack reads through `record.OnRecord`.
  No pack keeps a label on a pull request that says whose move it is. The one
  label a pack writes on a pull request is `status/needs-info`, which the
  `pr-review` pack's `mol-pr-merge-only` and `mol-adopt-pr` formulas add when
  they ask the author for more.

## What upstream says of the need

Read on 2026-11-30.

- **A pull request's phases belong in a pack.** `gastownhall/gascity#3177`
  merged a delivery bead and a pull request phase state machine into Gas
  City's core on 2026-06-07, and `gastownhall/gascity#3334` reverted it on
  2026-06-11. A maintainer's comment on #3177 that day gives the reason: "It is
  a great feature for a pack, but we would like to keep the core SDK as
  agnostic as possible to work."
- **A wait on a blocker is not attention.** At `gastownhall/gascity`
  3c50c8bcfa9b, and unchanged at main 7f092064ee5a, the header comment of
  `internal/api/dashboardspa/web/frontend/src/attention/beadsNeedingAttention.ts`
  says the dashboard's Needs you selector "EXCLUDES plain dependency-blocked
  beads", because "a bead waiting on its blocker is working-as-intended
  queuing, not attention."
- **The nearest open proposal has no pull request case.**
  `gastownhall/gascity#3304`, open with changes requested, proposes
  `gc beads state`, which gives each bead one state and the owner of its next
  action (`Classify` and `Owner` in `internal/beads/state/classify.go` at the
  PR's head 07502514cf6d). A bead that other beads block is one state there,
  `blocked-deps`, owned by `upstream-beads`, and no state names a pull request.

## What the pack builds, and why

Nothing above records that one open pull request holds another, and upstream
keeps a pull request's phases out of its core, so the pack keeps its own status
vocabulary, `services/gctk/pr/prstatus`, and gives it one more value. The value
comes from facts the platform already records: bd's `blocks` edges, and Gas
Town's pending record for whether the bead at the far end of an edge owns an
open pull request. The pack stores no new state and adds no new metadata key.
The new label value, the new output keys and the new board kinds are each a
projection of that read, computed at each read the way the existing `status:`
and `held:` labels are.
