# Stand up an integration effort

The mechanik runs this recipe. It stands up an integration effort: beads that
land on one integration branch, each with no PR of its own, and reach the
default branch together through one PR the operator reviews. The landing bead
records the branch, and the refinery opens that PR from it. A stage is a bead
of the effort the operator asks to review on its own: sent `--merge mr`, its
PR goes into the branch. The summary task records the landing bead's PR
summary once the effort's beads have landed.

A converse sitting does not run the recipe: step 2 is a push from the rig's
checkout, and a sitting pushes only the branch of a change the operator rules
it make, through Work's hand-off. The `gc-toolkit.work` skill says where a sitting sends an
effort instead.

File every bead of the effort in its rig's store, and pass `--rig <rig>`, the
rig you send to, on every `gc bd` call, as the recipe does. A city-scoped
session's `gc bd` otherwise writes to the city store, where the rig's polecat
pool never sees the bead, and bd blocks nothing on an edge between two stores.
`<rig>/<binding>.refinery` and `<rig>/<binding>.polecat` are the rig's refinery
and polecat pool as `gc agent list` prints them, and `<binding>` is the name
the city imports the pack under, as in the `gc-toolkit.work` skill.

Fill in each placeholder and run the steps in order. The landing bead and each
bead of the effort take a description on the template in the `gc-toolkit.work` skill's File
new work. Steps 2 to 6 stop when a write fails.

```bash
# 1. The landing bead, under the effort's epic (drop --parent when it has
# none). The branch is named for it, so a branch has one landing bead.
LANDING=$(gc bd --rig <rig> create "<what the effort delivers>" -t task -d "<what the effort is for, on the template>" --parent <epic> --json | jq -r '.id // empty')
BRANCH="integration/$LANDING"

# 2. Cut the branch from the default branch, the one origin/HEAD names or main
# when it names none, with one create-only push from the rig's checkout. The
# push moves no checkout. Its empty lease refuses a branch origin already
# carries, so a resumed recipe that finds the branch there goes on.
RIG_ROOT=$(gc rig list --json | jq -r --arg r <rig> '.rigs[] | select(.name == $r) | .path')
[ -n "$LANDING" ] && [ -d "$RIG_ROOT" ] || { echo "no landing bead, or no checkout of <rig>; stopping" >&2; exit 1; }
# >>> effort-default-branch
git -C "$RIG_ROOT" fetch --prune origin || { echo "git fetch failed in $RIG_ROOT" >&2; exit 1; }
DEFAULT_REF=$(git -C "$RIG_ROOT" symbolic-ref refs/remotes/origin/HEAD 2>/dev/null || true)
BASE="${DEFAULT_REF#refs/remotes/origin/}"
[ -n "$BASE" ] && [ "$BASE" != "$DEFAULT_REF" ] || BASE=main
# <<< effort-default-branch
# >>> effort-branch-push
git -C "$RIG_ROOT" show-ref --verify --quiet "refs/remotes/origin/${BASE}" || { echo "origin/${BASE} not found to cut $BRANCH from" >&2; exit 1; }
if ! git -C "$RIG_ROOT" push origin "refs/remotes/origin/${BASE}:refs/heads/${BRANCH}" --force-with-lease="refs/heads/${BRANCH}:"; then
  git -C "$RIG_ROOT" fetch origin "+refs/heads/${BRANCH}:refs/remotes/origin/${BRANCH}" || true
  git -C "$RIG_ROOT" show-ref --verify --quiet "refs/remotes/origin/${BRANCH}" || { echo "the push of $BRANCH failed and origin does not carry it" >&2; exit 1; }
  echo "origin already carries $BRANCH, so an earlier pass cut it"
fi
# <<< effort-branch-push

# 3. Record the branch, and the default branch as its target, on the landing
# bead.
gc bd --rig <rig> update "$LANDING" --set-metadata branch="$BRANCH" --set-metadata target="$BASE" \
  || { echo "$LANDING did not record its branch and target; stopping" >&2; exit 1; }

# 4. File each bead of the effort with the branch as its target, in its create,
# and the landing bead's wait on it. A bead filed without its target branches
# from main and lands there through a PR of its own, outside the effort, and
# nothing stops it before it is built. Sling nothing yet, so a recipe that
# stops before step 7 leaves no bead sent to a pool.
WORK=$(gc bd --rig <rig> create "<task>" -t task -d "<its need, on the template>" --parent <epic> \
  --metadata "$(jq -nc --arg t "$BRANCH" '{target: $t}')" --deps "blocks:$LANDING" --json | jq -r '.id // empty')
[ -n "$WORK" ] || { echo "no bead filed, with its target and the landing bead's wait; stopping" >&2; exit 1; }

# 5. Once every bead of the effort is filed, the summary task: no target, under
# the effort's epic, waiting on each bead of the effort, with the landing bead
# waiting on it.
SUMMARY=$(gc bd --rig <rig> create "summary: the PR for <what the effort delivers>" -t task \
  -d "Write the PR summary of $LANDING once every bead this task waits on has landed, by the polecat doctrine's paragraph on integration branches. The effort's PR publishes the title and the summary you record, so list each mention of another rig in them, and fix a line it lists by recording the summary or the title again: '$(gc <binding> scripts-dir)/rig-mentions.sh' --bead $LANDING" \
  --parent <epic> --deps "<each bead of the effort, comma-separated>,blocks:$LANDING" --json | jq -r '.id // empty')
[ -n "$SUMMARY" ] || { echo "no summary task filed; stopping" >&2; exit 1; }

# 6. Send the landing bead to the refinery only after every wait above is
# written. The send arms its hand-off while those waits hold it, and the
# deferred-dispatch order assigns it to the refinery once every bead of the
# effort and the summary task has closed, so it cannot reach the default
# branch before then and the refinery is handed nothing it cannot act on yet.
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
GCTK_SCRIPTS_DIR="$(gc <binding> scripts-dir)" "$GCTK" bead send "$LANDING" --to <rig>/<binding>.refinery \
  --reason "the refinery takes the effort's landing bead once its beads have landed" \
  || { echo "$LANDING is not sent to the refinery; dispatching nothing" >&2; exit 1; }

# 7. Send each bead of the effort on the formula the `gc-toolkit.choose-formula` skill picks
# for it, and send a stage with --merge mr. A bead that waits on other work is
# set to start by itself on that formula once that lands. A start set for
# later carries no merge strategy, so the send refuses --merge on a stage that
# still waits: send that stage once its wait has landed. The summary task starts
# by itself on mol-polecat-report once the effort's beads have landed. Once it
# closes, the landing bead is handed to the refinery, which opens the PR with
# the summary it wrote. The summary task's wait passes --operator-routed,
# because the operator routed the effort and a bead with no epic shows it
# nowhere.
GCTK_SCRIPTS_DIR="$(gc <binding> scripts-dir)" "$GCTK" bead send "$WORK" --to <rig>/<binding>.polecat --on <formula> \
  --reason "<what the bead does for the effort>"
GCTK_SCRIPTS_DIR="$(gc <binding> scripts-dir)" "$GCTK" bead wait "$SUMMARY" --for "$WORK" --then start \
  --operator-routed --on mol-polecat-report \
  --reason "writes the PR summary of $LANDING once the effort's beads land"
```

## Add a bead to an existing effort

1. File it by step 4, and send nothing yet.
2. Make the effort's summary task wait on it, by the block below, which is
   step 7's wait. The summary task is the bead the landing bead waits on whose
   title begins `summary:`, the newest when there are several. It waits on the
   bead, never the reverse, because the summary must read the branch after the
   bead has landed.
3. When the command refuses, because the summary task has closed or its run is
   under way, file a fresh summary task by step 5 with the bead among its
   waits, which makes the landing bead wait on it too, and set it to start as
   in step 7. A summary task whose run is under way may already have read the
   branch.
4. Then send the bead as step 7 does.

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
GCTK_SCRIPTS_DIR="$(gc <binding> scripts-dir)" "$GCTK" bead wait "$SUMMARY" --for "$WORK" --then start \
  --operator-routed --on mol-polecat-report \
  --reason "writes the PR summary of <the landing bead> once the effort's beads land"
```

Once the refinery has taken the landing bead, send work for its branch to the
PR as an ask on the landing bead, which the PR's review run takes (the `gc-toolkit.prs`
skill, "Send it back for rework").

## Share an input among the effort's beads

When several beads need one input before any can produce mergeable work, such
as a decisions doc or a spec, file it as the effort's first bead. It lands on
the branch like any bead. In step 7, make each bead that needs it wait on it and
start by itself once it lands (the `gc-toolkit.waits` skill, with `--operator-routed` as in
step 7), rather than send them.

## Bring the effort's branch current

A bead of the effort that builds on work reaching the default branch after the
branch was cut needs the branch brought current first. Bring it current as any
branch is, by the `gc-toolkit.work` skill's "Bring a branch current", naming the effort's
landing bead and, with `--waiting-on`, the outside work it needs. Then make
that bead wait on the request the call printed, and start by itself once the
request closes (the `gc-toolkit.waits` skill, with `--operator-routed` as in step 7). The
merge onto the branch is no bead of the effort.

## Set an effort's priority or park it

Do both on the effort's epic: its beads follow its priority, and parking it
(`gctk bead park`) holds those that have not started. A convoy that tracks the
beads only reports their status, so do neither on the convoy.

## Start a workflow from another branch

A `mol-polecat-work` workflow starts from the bead's `target`, else the rig's
default branch. To start one workflow from another branch on origin, name it as
`base_branch`:
`GCTK_SCRIPTS_DIR="$(gc <binding> scripts-dir)" "$GCTK" bead send <bead> --to <rig>/<pool> --var base_branch=<branch> --reason "<why it starts there>"`.
A start set for later carries no var, so the send refuses it on a bead that
waits. A tag or a commit id fails at worktree setup, which starts from
`origin/<branch>`.

`base_branch` affects this workflow. The bead's `target` decides where the work
lands and where later slings start. When the bead has no `target`,
`mol-polecat-work` records this workflow's base as its `target` at submit, so
the work lands on `<branch>` and later slings start there too. To land a bead on
another branch from the start, write that branch as its `target` in its create,
as step 4 does.
