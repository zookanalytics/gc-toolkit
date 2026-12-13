---
name: Gas City search for one command that brings any branch current
description: The Gas City, Gas Town and GitHub primitives read for `gctk branch bring-current`, the one command that brings a PR's branch or an integration effort's branch current with its upstream, each at a named upstream commit, with why none covers the need, and the stored data the retired effort hand-off left. Read it when changing how a branch is brought current, or when the arch check asks for the search.
---

# Gas City search for one command that brings any branch current

Read on 2026-12-13 at `gastownhall/gascity` main 796fdf1c36c0, and Gas Town at
`gastownhall/gascity-packs` main 003b0da0707a. GitHub's REST API is read from its
public reference.

The need: one command, the same for a PR's branch and an integration effort's
branch, that merges the upstream into the branch, a fast-forward when the branch
holds nothing the upstream lacks and never a rebase. It sends a merge that
conflicts to an agent, the PR's review run or a polecat, never to a person. It
runs where the caller works the branch, or hands the branch to the agent that
works it.

## Gas City

- **`gc convoy land`** (`doConvoyLandJSON` in `cmd/gc/cmd_convoy.go`) checks a
  convoy's children are closed, closes the convoy with `closeConvoyWithReason`
  and records `ConvoyClosed`. It runs no git, so it neither merges a branch nor
  keeps one current.
- **`merge_strategy=local`** (`MergeStrategyLocal` in
  `internal/beadmeta/keys.go`) "leaves the work on its branch with no merge and
  no request; the consumer decides what to do with it". It names how a work
  bead lands, and brings nothing current. A request to bring a branch current
  that carried `branch` with this strategy would read to the refinery as work to
  land. A PR's composition would also count it among the beads whose work the
  branch carries (`composeBeads` in `services/gctk/pr/compose.go`). So the
  request names its bead in a key of its own and carries no `branch`.
- **`gc sling --merge`** (`internal/sling/sling.go`, `Merge`) stamps a strategy
  on the bead it slings. The command composes it. The task that sends a
  conflict to a polecat is slung `--merge direct`, so the polecat's merge lands
  on the branch as a fast-forward and keeps its merge commit, where the rig's
  default strategy would open a PR that lands by squash.

Nothing in Gas City keeps a branch current, on demand or otherwise.

## Gas Town

The refinery patrol's `rebase` step (`gastown/formulas/mol-refinery-patrol.toml`)
brings a branch current only as it lands it. `git merge-base --is-ancestor
"origin/$TARGET" "origin/$BRANCH"` skips the step when the target is already in
the branch (`SKIP-REBASE`). Otherwise it runs `git rebase origin/$TARGET`, and a
conflict sends the bead back to the polecat pool. Its `merge-push` step pushes
with `--force-with-lease` and names no commit. A strategy of `local` stops with
"Local-only merge handoff is not implemented". It has no command that brings a
branch current on request and no integration efforts. Its integration branch is
landed by the same step once its convoy's children close
(`integration_branch_auto_land`). The pack merges where Gas Town rebases, so
GitHub's "changes since last review" and a PR's inline comments stay anchored
(docs/built-once-target.md, "Merge, never rebase").

## GitHub

- **Update a pull request branch** (`PUT /repos/{owner}/{repo}/pulls/{pull_number}/update-branch`,
  `gh pr update-branch`) merges the base into a PR's head on the server, with
  `expected_head_sha` as its lease. It covers only a branch with a PR, so not an
  integration effort's branch before its PR. A conflict fails the call and
  leaves nothing in any worker's tree to resolve.
- **Merge a branch** (`POST /repos/{owner}/{repo}/merges`) merges one branch into
  another on the server, with no PR. A conflict answers 409 and leaves nothing to
  resolve either.

The refinery's prep needs the merge in the tree its gate runs in. A review run
needs a conflicted merge in its worktree to resolve, as a polecat does, so a
merge made on the server serves at most the one caller that works no checkout.
A local `git merge` covers every caller with one rule, and git's `merge-tree
--write-tree` makes the same merge with no checkout for the refinery's request.
Its commit is signed as `git merge` signs one, which a rig's ruleset can require
of every commit pushed, as gc-toolkit's does.

## Stored data the hand-off left

The effort hand-off this command replaces was a task assigned to the refinery,
titled "Bring integration/<landing bead> current once ...". On 2026-12-13
`gc bd list --status=open,in_progress,blocked` read in gc-toolkit, signal-loom
and gascity found no bead whose title starts "Bring integration/". Nothing
waits on the hand-off's recipe, its script or the refinery's prompt section, so
they go with no transitional path.
