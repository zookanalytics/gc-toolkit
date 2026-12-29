---
name: Worktree ownership
description: One table of every kind of git worktree a rig's repository has in the city, with what makes it and what removes it. Read it to find what owns a worktree, or before changing what makes or removes one.
---

# Worktree ownership

Apart from a rig's own checkout, which a person makes, every worktree of a
rig's repository in a city that runs this pack is made by the pack or by an
agent working by hand, and none by Gas City. Gas City removes a pool slot's
home, and a sitting's, when its session closes. Its closed-bead reaper, where
the city turns it on, removes a tree left behind once the tree's bead closes,
and `gc doctor --fix`, which a person runs, removes some trees whose git link
is broken.

## Scope

**Mandate.** Each kind of git worktree of a rig's repository in a city that
runs this pack: what makes it, what removes it once its job is done, and what
removes it if it is left behind.

**Boundaries.** What a removal checks before it acts, and what it leaves,
belongs to the page or the code the table names for it. Who may hold each
removal, with the evidence it needs and its limits, is
[authority-map.md](authority-map.md).

## The trees

| Worktree | Made by | Removed once its job is done | Removed if it is left behind |
|---|---|---|---|
| A pool slot's home, such as a polecat's | [`worktree-setup.sh`](pack-authoring.md#a-rig-scoped-agent-runs-in-a-worktree-of-its-rig), before a session starts | Gas City, when the slot's session closes | nothing |
| A named agent's home, such as the po's or the refinery's | [`worktree-setup.sh`](pack-authoring.md#a-rig-scoped-agent-runs-in-a-worktree-of-its-rig), before a session starts | nothing | nothing, except that `gc doctor --fix` deletes the po's or the witness's home if its git link breaks |
| A sitting's home | [`worktree-setup.sh`](pack-authoring.md#a-rig-scoped-agent-runs-in-a-worktree-of-its-rig), before a session starts | Gas City, when the sitting's session closes ([`prune_worker_dir`](gascity/human-engagement.md#a-closed-sessions-folder-goes-where-its-agent-sets-prune_worker_dir)) | nothing |
| A bead's work tree, or a sitting's change | [`work-setup.sh`](worktree-reclaim.md) | [`work-submit.sh`](worktree-reclaim.md#at-the-hand-off), at the hand-off, or the sitting when it [drops its change](../skills/converse-edit/SKILL.md#drop-a-change) | Gas City's [closed-bead reaper](worktree-reclaim.md#the-controllers-closed-bead-reaper), once the bead closes. `gc doctor --fix`, if its git link breaks |
| The refinery's tree for a bead | `refinery-prep.sh`, under the refinery's home | the [refinery's scripts](authority-map.md#powers-over-the-worktrees-a-rigs-checks-run-in), when they are done with it | the refinery's next prep or the end of its session, or Gas City's closed-bead reaper once the bead closes |
| A sitting's checkout of an open PR | the sitting, under its home ([converse-edit](../skills/converse-edit/SKILL.md#an-open-prs-branch)) | the sitting, when it lets go of the PR | Gas City, with the sitting's home, or its closed-bead reaper once the PR's bead closes |
| A review run's workspace, or a `mol-rig-demo` run's | [`review-workspace.sh add`](review-workspace.md) | [`review-workspace.sh reap`](review-workspace.md#when-it-is-removed), run by its order, once its bead closes | the same reap |
| The `gascity-keeper` pack's upstream trees | the pack's [upstream formulas](../packs/gascity-keeper/formulas/) | nothing | Gas City's closed-bead reaper, once the issue's bead closes. `gc doctor --fix`, if its git link breaks |
| A tree an agent cuts by hand, such as for a [PR's demo](../skills/demo-capture/SKILL.md#demo-a-pr) or a test harness | the agent | the agent | nothing, unless it sits where another removal reaches, such as a session's scratch, which the [scratch reap](scratch-reclaim.md) deletes whole |
| A rig's own checkout | the person who adds the rig ([`gc rig add`](https://docs.gascity.com/reference/cli#gc-rig-add)) | nothing | nothing |

Gas City's removals in the table are the session-close prune
([`auto_prune_worker_dir`](https://docs.gascity.com/reference/config#daemonconfig)),
the closed-bead reaper
([`auto_reap_closed_bead_worktrees`](https://docs.gascity.com/reference/config#daemonconfig)),
and the fix `gc doctor --fix` makes for a broken git link (`WorktreeCheck` in
Gas City's `internal/doctor/checks.go`).
