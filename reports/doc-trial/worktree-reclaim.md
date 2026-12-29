# Worktree reclaim

What removes a polecat's per-bead worktree, why one is still on disk, and how
to release or restore it.

A polecat works each bead in its own git worktree at
`.gc/worktrees/<rig>/<bead>` and records the path in `metadata.work_dir`.

## What removes a tree

| Remover | When | Removes |
|---|---|---|
| The hand-off (`work-submit.sh`) | the branch is pushed and the step is closed | the tree, the local `polecat/<bead>` branch, and `work_dir` |
| Gas City's closed-bead reaper | each controller tick, once the bead has closed | the tree only, never a branch or ref |

Neither forces a removal. The reaper is off unless `city.toml` sets it
([DaemonConfig](https://docs.gascity.com/reference/config#daemonconfig)):

```toml
[daemon]
auto_reap_closed_bead_worktrees = true
```

Without it, nothing removes a tree the hand-off leaves.

## Why a tree is still there

```bash
gc events --type bead.worktree.reap_skipped --since 24h \
  | jq -r '"\(.payload.path)\t\(.payload.reason)"'
```

The event is recorded when the reaper first holds a tree and again when the
reason changes, so a tree held for days can have one event. Read back further
if you see none.

| Cause | What clears it |
|---|---|
| The run never handed off: a store-only exit, a halt before push (`auto_push=false`), or a run that ended early | the reaper, once the bead closes |
| Uncommitted or untracked files | commit or discard them; the next tick takes the tree |
| Commits no branch, tag or remote ref reaches | pin them with a tag ([below](#release-a-tree-with-unreachable-commits)) |
| The bead is still open, or an open bead names the tree in `work_dir` | close the bead |
| A process or session is running in it | end it |
| Younger than 10 minutes (`auto_reap_closed_bead_worktrees_min_age_minutes`) | wait |
| A stash exists anywhere in the rig, on a Gas City build without b244d69f5 | drop the stash, or upgrade |
| It is outside `.gc/worktrees/<rig>/`, or its name holds no closed bead's id | nothing; the reaper never takes it. An agent's home and a review's workspace are such trees ([worktree-ownership.md](worktree-ownership.md)) |

The hand-off also keeps a tree that holds a checkout of another repository.

> **The reaper deletes ignored files.** It does not look under the tree first,
> so a checkout of another repository under an ignored path goes with the tree
> once its bead closes. This is filed as work on Gas City.

## Release a tree with unreachable commits

Removing such a tree would lose the commits, so it stays until a ref reaches
them. An annotated tag does that, and the next tick takes the tree:

```bash
# which trees
gc events --type bead.worktree.reap_skipped --since 168h \
  | jq -r 'select(.payload.reason | contains("unreachable=true")) | .payload.path' | sort -u

# which commits
git -C <tree> log HEAD --oneline --not --branches --remotes --tags

# pin them
sha=$(git -C <tree> rev-parse HEAD)
git -C <tree> tag -a "archive/worktree/<bead>@${sha:0:12}" "$sha" \
  -m "worktree <tree> (bead <bead>) pinned so the controller can remove it
Restore: git -C <repo> worktree add <path> archive/worktree/<bead>@${sha:0:12}"
```

## Restore a removed tree

```bash
git -C <repo> tag -l 'archive/worktree/*'                        # what can be restored
git -C <repo> cat-file -p archive/worktree/<bead>@<sha>          # its path, bead and restore command
git -C <repo> worktree add <path> archive/worktree/<bead>@<sha>
git -C <path> switch -c <branch>                                 # the tree is detached at the tag
```

Restore to a path outside `.gc/worktrees/`. At its old path the tree belongs to
its closed bead again and the reaper takes it within 10 minutes.

Never delete an `archive/worktree/*` tag. It can be the only ref to its commits.

## What was removed

```bash
gc events --type bead.worktree.reaped --since 24h | jq -r '.payload.path'
```

Each event names the bead, path, rig and branch.

## Branches left behind

Nothing deletes the `polecat/<bead>` branch of a tree the hand-off kept. It
costs one ref, and it keeps unlanded commits reachable so the reaper can still
take the tree.
