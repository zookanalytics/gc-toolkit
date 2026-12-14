---
name: Gas City search for moving the work formula's tree onto the claim's worktree
description: Why mol-polecat-work's workspace-setup keeps its own cut of a work bead's tree, as Gas City's own work formulas cut theirs in a step, rather than take the tree gc hook --claim --worktree cuts for the bead a claim takes. It holds where that flag came from, a census of a week of runs that tests the claim's reason in this city, and what the step uses of Gas City and waits on it to do. Read it when judging the work formula's warrant, a proposal to move workspace-setup onto the claim's tree or onto gc worktree, or a change to assets/scripts/work-setup.sh.
---

# Gas City search for moving the work formula's tree onto the claim's worktree

Read on 2026-12-14 at `gastownhall/gascity` main 5568fd28150e and
`gastownhall/gascity-packs` main 003b0da0707a. The census below was taken on
2026-11-26.

## What was decided

`workspace-setup` keeps its own cut of the work bead's tree
(`assets/scripts/work-setup.sh`), as Gas City's own work formulas cut theirs in
a step. The tree `gc hook --claim --worktree` cuts belongs to the bead the
claim takes, and this formula's claims take its steps, which share one tree.
What would move the step is Gas City's own formulas moving onto `gc worktree`,
and the pack's formula then does the same. The warrant "The work formula's
overrides" carries that trigger.

## What Gas City's own formulas do for a run's tree

- Core's `mol-polecat-commit.toml` and `mol-scoped-work.toml`
  (`internal/bootstrap/packs/core/formulas/`) find the work bead in the run's
  input convoy and reuse the tree its `work_dir` records. Without one, their
  `workspace-setup` runs `git worktree add` at `$GC_DIR/worktrees/<work bead>`,
  detached at `origin/{{base_branch}}`, and records it as `work_dir`. A later
  step removes it with `git worktree remove`.
- Gas Town's `gastown/formulas/mol-polecat-work.toml` cuts a tree for the work
  bead under `.gc/worktrees/<rig>/artifacts/worktrees/`, records it as
  `artifact_dir`, and resumes the branch `metadata.branch` names after a
  rejection.
- No formula in either repository runs `gc worktree` or the claim's
  `--worktree`. Outside Go, `docs/reference/cli.md` is the one file in
  `gastownhall/gascity` that names that flag.
- A workflow's steps "may be worked by different agents, pools, or providers"
  (`docs/reference/specs/formula-spec-v2.md`), so a run's tree outlives the
  claim of the step that cut it.

## Where the claim's flag came from

`gc hook --claim --worktree` is #9082 (b9393bcf41, merged 2026-11-15), "Split
PR 13 of 35 (tracking: gastownhall/gascity#8559)", where #8559 is the Windows
native port. No commit has touched `cmd/gc/cmd_hook_worktree.go` or
`internal/worktree/` since. Its reason, in #9082's text: "so a claimed bead can
receive a verified, gc-owned workspace with its receipt". The claimed bead is
taken to be the work (`hookClaimWorktreeProvisioner.provision`,
`cmd/gc/cmd_hook_worktree.go`):

- **Its key.** The path is `<worktrees root>/<rig>/<claimed bead>`, and the
  receipt, `work_dir`, the work branch and the tree's ownership metadata, is
  stamped on the claimed bead.
- **Its branch and base.** `gc/<rig>/<claimed bead>`, made from the rig's
  `default_branch`. A rig that sets none is refused before the claim
  (`newHookClaimWorktreeProvisioner`).
- **Its check.** `Verify` wants HEAD attached to exactly that branch
  (`verifyGitState`, `internal/worktree/worktree.go`).

## The claim's reason, tested in this city

A census of the city's stores on 2026-11-26 took every closed run of
`mol-polecat-work` created from 2026-11-18, in each rig's store. It counted the
run roots, the step beads that name each root in `gc.root_bead_id` with the
session each step was assigned to, and the work bead each run's input convoy
tracks, with its `branch`, `target`, `task_kind` and `rejection_reason`.

- **The runs.** 252 closed runs in six rigs, 237 that passed and 15 that were
  cancelled, on 247 work beads. Every run had 9 step beads, and none of them is
  the work bead, which no step's claim takes.
- **The tree's sessions.** The steps that work in the tree were claimed by
  three sessions in 199 runs, four in 36 and two in 2, so 237 runs' trees
  served more than one session. 13 ran in one session, and 2 cancelled runs
  never reached the tree.
- **The base and branch.** 48 of the 247 work beads target an integration
  branch, not `main`. 8 ran on a branch that already existed: 4 rework
  children on their anchor's branch and 4 effort landing beads on their own
  `integration/<id>`. 10 resumed a branch with a rejection recorded.
- **The rig's base.** `gc config show` sets `default_branch` for two of the
  city's six rigs, so `--worktree` refuses in the other four before it claims.

So the claim's reason holds for the case it serves, a bead a session claims
directly. A run of this formula is not that case: its claims take steps, and
the tree, its branch and its base belong to the work bead the steps share.

## The fix at the source

None is asked of Gas City. The claim's behavior is no fault: it gives the bead
a session claims a tree of its own, which is the work's tree when the session
claims the work directly. For a formula's run, Gas City's own answer is the
formula's step that cuts the tree, which is what the pack uses. The move that
would change that step is Gas City's own, announced in #9483.

`gc worktree ensure` on the work bead was searched before
([specs/tk-1tfzr71.43/gas-city-search.md](../tk-1tfzr71.43/gas-city-search.md)):
`gc worktree cleanup` removes only a tree merged into its base, so it cannot
remove the tree at the hand-off, before the merge. That still holds.

## What the step does, uses and waits on

- **The pack's own logic.** `workspace-setup` cuts one tree per work bead at
  `.gc/worktrees/<rig>/<bead>` and records it as `work_dir`. Its branch is
  `polecat/<bead>` cut from freshly fetched `origin/<base>`, where the base is
  the work's target and a caller-set `integration/<id>` wins, or the branch
  `metadata.branch` already names, which the run brings current by merge. It
  waits behind a sibling in flight on the same branch, and `submit-and-exit`
  removes the tree with git at the hand-off.
- **What it uses of Gas City's.** The folder the claim's trees use,
  `<city>/.gc/worktrees/<rig>/`, and the closed-bead reaper, which this city
  switches on (`auto_reap_closed_bead_worktrees = true` in `city.toml`). The
  reaper removes a tree there whose bead is closed, once the tree is idle and
  holds nothing unsaved, and keeps one that an open bead names in `work_dir`,
  which the step records (`reapClosedBeadWorktrees` and
  `scanBorrowVetoReferences` in `cmd/gc/bead_worktree_reaper.go`).
- **What it waits on Gas City to do.** Move its own work formulas onto
  `gc worktree ensure` and `gc worktree cleanup`. #9483 is an open pull
  request by a maintainer, who merged 8 of the 15 pull requests merged
  upstream most recently. It was opened on 2026-11-24 and marked ready for
  review on 2026-12-09. It extends the reaper to trees under
  `<rig>/worktrees/` and says it "ships with the companion formula migration
  to `gc worktree ensure` / `gc worktree cleanup`". No public pull request for
  that migration was found in either repository.
