---
name: Gas City search for making a pruned agent home again at the default tip
description: Use when you judge why worktree-setup.sh cuts an existing per-target branch at the default tip again when it adds a home, how it tells a branch holding nothing a session made from one holding a session's commit, why remote branches do not count and why the re-cut writes no upstream, or when you re-verify the agent home provisioning warrant.
---

# Gas City search for making a pruned agent home again at the default tip

Read on 2026-12-28 at `gastownhall/gascity` main 7a0748883a13 and
`gastownhall/gascity-packs` main d2eca32560b1, with git 2.98.0. The change it
records makes `add_worktree` in `assets/scripts/worktree-setup.sh` cut an
existing per-target branch at the default tip again when the tip or another
local branch or tag holds every commit the branch holds. Before it, an existing
branch was added as it stood, so a home Gas City pruned was made again wherever
its branch was. In the rig that holds this city's fork of Gas City, the fork's
rig below, that can be history a rewrite of its main dropped, and the sync
refuses a home there once the reflog no longer records that history.

## What the search looked for

- **A Gas City owner that makes a pruned home again.** None. The prune,
  `pruneAgentHomeWorktreeIfSafe` in `cmd/gc/session_worktree_prune.go`, removes
  a pool home that has no uncommitted work and nothing `git log HEAD --not
  --remotes` lists (`HasUnpushedCommitsResult` in `internal/git/git.go`). It
  removes the home with `WorktreeRemove` in `internal/git/git.go`, which runs
  `git worktree remove <path> --force` and deletes no branch. A home the sync
  left detached at the tip passes that probe, and its own branch stays where the
  sync left it. The agent's `pre_start` makes the home again at the next start,
  as the agent home provisioning warrant in
  [docs/warrants.md](../../docs/warrants.md#agent-home-provisioning) records.
- **The reason Gas City gives for the prune, and whether it holds here.** Its
  comment says "Pool sessions are transient by design — their own worktrees were
  never meant to outlive the session bead." That holds here: the sync refuses a
  home holding anything a session left, and the agent's `pre_start` makes the
  home again at the next start. So the prune is no fault to fix at its source.
  The supervisor log since its rotation at 2026-12-27T16:57Z, read at
  2026-12-28T06:17Z, records 112 prunes of an agent home: 62 in this rig, 1 in
  the fork's rig and 49 in the city's four other rigs. Each pruned home is made
  again through the add at its slot's next start.
- **The test the change mirrors.** `HasUnreachableCommitsResult` in
  `internal/git/git.go` runs `git log HEAD --oneline --not --branches --remotes
  --tags`, and its comment calls the answer "commits that removing this worktree
  would orphan". The change asks the same question of the home's branch rather
  than of HEAD, in one call: `git rev-list -n1 refs/heads/<branch> --not
  <default ref> --exclude=<branch> --branches --tags`. `--exclude` leaves the
  branch itself out of `--branches`, and its pattern omits `refs/heads/` there
  ([git-rev-list](https://git-scm.com/docs/git-rev-list), under `--exclude`).
  Measured on git 2.98.0, the spelling `--exclude=refs/heads/<branch>` excludes
  nothing, so a branch reads as holding its own commits and a branch holding a
  session's commit would be reset.
- **Why remote branches other than the tip do not count.** Gas City's set
  answers whether removing a checkout would lose a commit. The sync also reports
  what a session left in a home, since the operator said "edits to a home should
  be flagged quickly and vocally, they are a sign of a bug" (conversation
  tk-g0hh666, 2026-11-05T19:36Z, recorded in tk-1tfzr71.10's notes). A branch
  holding a commit a session pushed to a branch of its own is therefore added as
  it stands, and its home's start fails and is reported. That is the reason
  [specs/tk-p0fbvug/gas-city-search.md](../tk-p0fbvug/gas-city-search.md) gives
  for turning down a test that counts remote branches.
- **git's own reset.** `git worktree add <path> -B <branch> <commit-ish>`
  resets an existing branch: "-B overrides this safeguard, resetting
  <new-branch> to <commit-ish>"
  ([git-worktree](https://git-scm.com/docs/git-worktree)). With a
  remote-tracking start point, git also writes the branch's upstream into the
  config every worktree of the repository shares. Measured on git 2.98.0 with
  `.git/config.lock` held, `worktree add -B` and `-b` each reset or created the
  branch, failed to write the upstream ("could not lock config file") and exited
  255 without making the worktree. `--no-track -B` made the worktree, kept the
  branch's upstream and left the config's inode unchanged. `-B` refuses a branch
  another worktree holds, with the same error a plain add gives.
- **Gas Town's copy.** `gastown/assets/scripts/worktree-setup.sh` at
  d2eca32560b1, last changed on 2026-10-03 (f709abe5d0c6), adds an existing
  branch as it stands (lines 277 to 283). Its sync refuses a stable branch the
  default branch does not contain (lines 134 to 141).

## What the rigs show

Every per-target branch (`refs/heads/gc-*`) in the city's six rigs, read-only
with `GIT_OPTIONAL_LOCKS=0` at 2026-12-28T06:18Z:

| Rigs | Per-target branches | Not contained in the default tip | Holding a commit no other local branch or tag holds |
|---|---|---|---|
| The fork's rig | 62 | 59 | 0 |
| The other five, this one included | 822 | 0 | 0 |

- Each of the fork's 59 branches the tip does not contain still holds nothing
  unique with every other `gc-*` branch excluded, so none depends on a sibling
  home's branch.
- The fork's checkout keeps its local `main` at `origin/main`. Its last rewrite
  of main, on 2026-12-27, was pushed from that checkout, as origin/main's reflog
  entry "update by push" shows, and a `backup/pre-sync-<date>` branch holds the
  tip it replaced. Case (ah) builds its rewrite the same way.
- The probe took 48 to 84 ms on eight branches in this rig (7,478 refs) and in
  the fork's (3,940 refs). It runs only when an existing branch is added, not at
  every start.

## What the change is

- **The rule.** When the per-target branch exists and the probe prints nothing,
  `add_worktree` runs `git worktree add <home> --no-track -B <branch> <default
  ref>`, which cuts the branch at the tip again and keeps its upstream. A branch
  the probe finds a commit for is added as it stands, and so is every existing
  branch when the probe fails or there is no `origin/HEAD`. A new branch is cut
  at the tip as before. A branch the tip contains is cut there too, which is
  the fast-forward the sync would make, made at the add.
- **What still fails the start.** A branch holding a commit that neither the tip
  nor another local branch or tag holds, a commit only a remote branch holds
  included, is added as it stands, and the sync refuses its home and reports the
  commit (case (ah)).
- **What it adds.** One `rev-list` when an existing branch is added, and the
  branch ref git's reset writes. No config write, no reflog read and no state of
  its own.

## Where this meets the 2026-11-05 ruling

In the same conversation the operator said: "Handling the forced push situation
(why gascity fork has issues) is an isolated scenario and can have clear steps
to resolve instead of having it be a core part of the packs logic." The change's
rule is not keyed on a rewrite. It cuts at the tip any existing branch whose
commits the tip or another local branch or tag holds, which gives a home made
again the branch the script's header already promises, "a per-target branch cut
from the remote default-branch tip". Its motivating case is a rewrite, though,
because only the fork's rewrites leave branches the tip does not contain today.
A step in the fork's sync that moved those branches
would bound the fix to that rig. The cutover step that went unrun on 2026-11-06
and left the rig starting nothing for 41 minutes is recorded in
[specs/tk-p0fbvug/gas-city-search.md](../tk-p0fbvug/gas-city-search.md).

## How this copy differs from Gas Town's

One row joins the table in
[specs/tk-1tfzr71.10/gas-city-search.md](../tk-1tfzr71.10/gas-city-search.md#how-this-copy-differs-from-gas-towns).

| This script | Gas Town's | Why | Ends when |
|---|---|---|---|
| An existing per-target branch is cut at the tip again when the add makes a home, unless it holds a commit that neither the tip nor another local branch or tag holds | Adds the existing branch as it stands | A pruned home's branch can sit on history a rewrite of the default branch dropped, where the sync refuses the home once the reflog no longer records that history | Gas Town's script takes the same rule |

## Not built

- **A move of the branch in the sync.** `fast_forward` could move a detached
  home's own branch to the tip when the branch holds nothing unique. It cannot
  reach a home made again after the reflog window, because `check_head` refuses
  that home before `fast_forward` runs.
- **A step in the fork's sync procedure.** It runs only when a person remembers
  it, and it leaves the branches already stranded in place until then.

## Limits of this record

- A rewrite that leaves no local ref on the old tip makes the stranded branches
  hold each other's history. The homes made again first start at the tip, and
  the last is refused and reported, as every such home was before.
- A session's commit that another local branch also holds leaves the home's
  branch with no report once the home is pruned and made again. The other branch
  keeps it. No per-target branch holds a session's commit today. In the five
  other rigs, the tip contains every per-target branch (the census above). In
  the fork's rig, read again at 2026-12-28T07:27Z, the `backup/pre-sync-<date>`
  refs its syncs leave on main's old tips hold every commit the tip lacks on the
  59 branches it does not contain.
- The census is one moment.
