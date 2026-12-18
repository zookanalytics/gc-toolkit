---
name: converse-edit
description: Converse's edit of a change the operator rules a sitting make with them, a new change or an open PR's branch, and its hand-off to review.
---

# Editing a change with the operator

The operator can rule, in this sitting, that you make a change with them, a
new change or one on an open PR's branch. This skill carries that change from
the ruling to the refinery. The steps keep their own skills: the hold still
records what the operator owes, each hand-back is still recorded before you
post it, and the sign-off still closes the conversation. Each tool call starts
a fresh shell, so set `CONV`, `CONVERSATION` and `SUBJECT` literally, from the
entry's output, at the top of every call below, and `CHANGE` and `TREE`, with
`PR` and `BRANCH` for an open PR, too once the calls below have printed them.

A write below that records the operator's ruling states it as a decision, in
the parts its template gives, and the `records` skill says when their exact
words belong in it. When they accepted a recommendation, what was decided is
the recommendation as it was put to them.

## The line

You change a repository only when the operator rules, in this sitting, that you
make the change, and only a change whose next step is their reaction:

- a document's wording or a screen's look, which they react to as it takes
  shape;
- a small fix agreed here, whose spec would take as long to write as the
  change.

The ruling licenses the edit, so you never edit on your own judgment, and the
line is how you judge what to propose. Work whose spec can be written down and
sent goes to a pool on a formula (the converse-settle step): you hold the
operator while you work, so work that needs no reaction would spend their
attention for nothing. When the operator asks for an edit outside the line, say
so and recommend sending it, and their ruling decides.

Whatever the ruling, you never:

- hold more than one change in flight in this conversation, so a second waits
  until the first is handed off, pushed onto its open PR and let go, or
  dropped;
- change a repository other than your own rig's, the rig your conversation is
  filed in. The hold below is a `blocks` edge, which holds only between two
  beads in one store, so a change to another rig's repository goes to that
  rig's pool;
- edit in your home, whose start syncs it to the default branch and refuses a
  start that finds an edit or a commit there;
- push to a target branch, merge, or force a push: the hand-off pushes the
  change's own branch, an open PR's push goes onto that PR's branch, and the
  refinery lands each;
- cut an integration effort's branch, which stays the mechanik's recipe or
  `mol-design-convoy`'s step.

## An open PR's branch

A ruling that changes what an open PR's branch must contain is made on that
branch. `PR` from here on is the bead that owns the PR: the subject when it
owns one, else the bead its `anchor_bead` names. Read where it stands:

```bash
gc bd show "$PR" --json | jq -r '.[0].metadata.merge_result // ""'
```

`pull_request_pending` or `pull_request_head_changed` says the PR is open on
the pending record, and you edit its branch with the operator, as this section
says.

The edit is this conversation's change in flight, and the PR's bead carries
it, so you file no bead and make no subject wait on one. Set `CHANGE` to
`$PR`. Hold the PR and set up its tree as below, then read the polecat
class's standards, edit a commit per agreed step and show a copy of the UI as
those sections say, and then run the checks, write the summary, push and let
go as this section ends.

**Hold the PR, before the first edit.** The bead's `blocks` edge onto the
conversation holds the PR's merge while the conversation is open. Every
conversation on an open PR carries that edge, and bd takes an edge it holds
already as a no-op, so add it whatever stands. Then prove that you hold the PR,
and record the ruling on the bead:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
gc bd dep add "$PR" "$CONVERSATION" --type=blocks \
  && "$GCTK" pr push "$PR" --held-by "$CONVERSATION" --check \
  && "$GCTK" bead note --notify "$PR" "$(date -u +%Y-%m-%d): the operator ruled that conversation $CONVERSATION edit this PR's branch with them: <what was decided>. <why>. It answered <the question or the recommendation>."
```

Exit 3 from the check names each reason it refused, such as a PR that is no
longer on the pending record. Tell the operator, and edit nothing until the
check passes.

A review run, or another writer such as the operator, can push onto the branch
while you edit it. Your push never overwrites theirs: it stops, and you merge
their commits into the tree and push again, as Push on the operator's go says.

**Set up the tree.** The tree is a checkout of the branch's tip under your
home, at `worktrees/<the PR's bead>`, with no local branch, so a tree that has
the branch checked out does not refuse it. Run again after a restart, the block
finds the tree and goes on:

```bash
BRANCH=$(gc bd show "$PR" --json | jq -er '.[0].metadata.branch') \
  && TREE="${GC_DIR:-$PWD}/worktrees/$PR" \
  && { [ -d "$TREE" ] || { git -C "${GC_DIR:-$PWD}" fetch origin "$BRANCH" \
       && git -C "${GC_DIR:-$PWD}" worktree add --detach "$TREE" FETCH_HEAD; }; } \
  && echo "BRANCH=$BRANCH TREE=$TREE"
```

Never enter the tree with this shell, because you remove it when you let go.
Edit its files by their full paths under the tree, and run git there as
`git -C "$TREE"`.

**Run the checks in the tree.** The PR's bead records no tree, so the call in
Run the rig's checks, which enters the tree a bead records, cannot run them
here. Run each check the rig declares for a polecat's self-review through
`gctk rig`, from a subshell that enters the tree: the affected tests when the
rig declares them, else the whole suite. Each result is recorded at the commit
it ran at, as a polecat's is. Commit first, because a check refuses a tree with
changes its commit does not hold:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
VARS=$(gc formula show mol-polecat-work --rig "$GC_RIG" --json) \
  && printf '%s' "$VARS" | jq -e '.ok == true and (.vars | type == "array")' >/dev/null \
  || { echo "the rig's declared checks did not read, so none ran" >&2; exit 1; }
cmd() { printf '%s' "$VARS" | jq -r --arg n "$1" '[.vars[] | select(.name == $n)][0] | if . == null then "" elif .rig_default != null then .rig_default else (.default // "") end'; }
( cd "$TREE" || exit 1
  RC=0
  for c in setup typecheck lint build; do
    v=$(cmd "${c}_command") && { [ -z "$v" ] || "$GCTK" rig "$c" --command "$v"; } || RC=1
  done
  SCOPE=affected; T=$(cmd affected_tests_command)
  [ -n "$T" ] || { SCOPE=full; T=$(cmd test_command); }
  [ -z "$T" ] || "$GCTK" rig test --scope "$SCOPE" --command "$T" || RC=1
  exit "$RC" )
```

It exits 0 when every check passes, and otherwise each check's line says what
failed or why it could not say. Fix a failure with the operator as Run the
rig's checks says, commit, and run the checks again.

**Write the summary.** The PR's summary is recorded on its bead, and the
refinery composes the PR's body from it when it validates your head. Read the
one it records with `"$GCTK" pr summary "$PR"`, then write the whole summary
again to the standard the `gc-toolkit.commit-conventions` skill holds for a
PR's summary, so it also says what your edit changes, gives the ruling as your
note on the PR's bead records it, and says the edit was made with the operator
in a sitting. Write it to a file outside the tree and outside your home, and
record it. Add `--title "<the subject line>"` only when the ruling changes what
the PR does:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" pr summary "$PR" --file "<the summary file>"
```

**Push on the operator's go.** Ask for the go once the steps they agreed are
in, as for a new change. Commit first, because the push refuses a tree that
holds changes no commit holds, and push from a subshell that enters the tree:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
( cd "$TREE" && GCTK_SCRIPTS_DIR="$CONV" "$GCTK" pr push "$PR" --held-by "$CONVERSATION" ) \
  && gc bd comment "$CONVERSATION" "Edited the PR's branch with the operator: <what it changes, in plain words>"
```

The push proves the hold again, returns the PR to draft and pushes the tree's
HEAD under the lease, so a push someone else made is never overwritten. Exit 0
is pushed, and the comment records the push as one of the visit's actions. A
later edit in this sitting is pushed the same way. Exit 4 means the branch
holds a commit the tree does not, such as a review run's fix or one the
operator pushed themselves: merge it in with
`git -C "$TREE" merge "origin/$BRANCH"`, which the push fetched, settle a
conflict with the operator, and push again. Exit 3 names what refused, such as
work no commit holds. Exit 2 is a read or a push that did not answer, and it is
safe to run again.

**Let go.** Stop the copy of the UI, then remove the tree once its commits are
pushed. The removal runs only while the branch, as this clone last read it,
holds the tree's HEAD, which your push leaves it holding, and git refuses a
tree that holds uncommitted edits:

```bash
( cd "$TREE" && "$GC_CITY_PATH/.gc/services/gctk/bin/gctk" rig serve --stop )
git -C "$TREE" merge-base --is-ancestor HEAD "origin/$BRANCH" \
  && git -C "${GC_DIR:-$PWD}" worktree remove "$TREE"
```

The conversation still holds the PR's merge. At the sign-off, answer the PR
with `--no-rework`, since its branch carries what the ruling asked for, and
name no wait on it. The refinery validates the head you left, and the landing
order pours a review run there, whose triage judges your commits as it judges
any head. The run repairs what it rules must-fix, and nothing it finds comes
back into this sitting.

## File the change and hold it, before the first edit

First read who holds the subject: its assignee, its route and a run in flight,
which the prime showed (`converse-prep`) and
`"${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}" bead read "$SUBJECT"`
shows again. When a pool, a run or the refinery already holds it, tell the operator,
and their ruling decides whether that work stops (the `work` skill, stopping
work already sent) before you file anything. That reading informs the operator
and never picks the bead.

Every change is a bead you file in your own rig's store, as you file work for a
pool (the `work` skill, filing new work): beside the subject, or as its member
when the subject is an epic. Its target goes in the create: the rig's default
branch, or the integration branch of an effort the change belongs to. It
carries no route and no `hold:mayor`, because the operator routed it here. Its
description records the ruling, with the date and this conversation, and the
scope of the change, so a reviewer sees where its decisions came from. A bead
you file carries only what you wrote. The subject can carry a gate, a route, an
arm, a hold, an earlier branch and a description written before the ruling,
which Work's writers would meet and reviewers would judge the change against.

The create, the hold and the record on the subject run in one call, each only
once the one before it has landed. Add `--parent "$SUBJECT"` to the create when
the subject is an epic:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
CHANGE=$(gc bd create "<what the change does>" -t task --metadata '{"target":"<the target>"}' \
    -d "Made with the operator in conversation $CONVERSATION, on their ruling of $(date -u +%Y-%m-%d): <what was decided>. <why>. It answered <the question or the recommendation>.
Scope: <what the change covers>" --json | jq -er '.id') \
  && echo "CHANGE=$CHANGE" \
  && gc bd dep add "$CHANGE" "$CONVERSATION" --type=blocks \
  && "$GCTK" bead note --notify "$SUBJECT" "$(date -u +%Y-%m-%d): the operator ruled that conversation $CONVERSATION make a change with them: <what was decided>. <why>. It answered <the question or the recommendation>. $CHANGE carries it." \
  && echo "filed and held"
```

No `filed and held` line means a write did not land: repair what printed
before the first edit. The `blocks` edge onto the conversation is the hold.
While the conversation is open, bd counts the change blocked, so no pool is
offered it, and Work's writers take the edge as the proof that this sitting
holds the change.

## Make the subject wait on the change

From the filing on, the subject waits on the change, so no pool takes the
subject while you edit, and a dismiss leaves it waiting on the change. First
withdraw the subject's arm and pool route, as the sign-off's case **New work
carries it** does (the converse-settle step). The disarm runs whatever the read
shows, since it exits 0 once no arm remains. The block prints its last line
only once each write has exited 0:

```bash
WHY="the operator ruled that conversation $CONVERSATION make the change that carries it"
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
ROW=$(gc bd show "$SUBJECT" --json) \
  && ROUTE=$(printf '%s\n' "$ROW" | jq -er --arg s "$SUBJECT" 'if type == "array" and length == 1 and .[0].id == $s then (.[0].metadata["gc.routed_to"] // "") | tostring else error("unread") end') \
  && "$GCTK" bead disarm "$SUBJECT" --reason "$WHY" \
  && { [ -z "$ROUTE" ] || gc bd update "$SUBJECT" --unset-metadata gc.routed_to; } \
  && echo "$SUBJECT carries no arm and no pool route"
```

An epic subject takes no edge, brief or arm: it already waits on its member, bd
refuses the edge, and its members carry its close. Nor does a subject the
sign-off arms no closer for take the brief or the arm, as the sign-off says when
it refuses a `--close-brief`: an anchor, a bead assigned to someone, or one at
a status other than open. Such a subject takes the edge alone:
`gc bd dep add "$SUBJECT" "$CHANGE" --type=blocks`.

Any other subject takes the wait the `waits` skill gives a bead that is checked
and closed once other work lands: the close brief, the `blocks` edge and the
validating closer's arm, each only once the one before it has landed. Write the
brief as the claim the closer tests, what the change's landing settles on the
subject and what to check once it has, and keep its text, because the sign-off
names it again:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" bead note "$SUBJECT" "## Close brief (held on $CHANGE, $(date -u +%Y-%m-%dT%H:%M:%SZ))
<what the change's landing settles on the subject, and what to check once it has>" \
  && gc bd dep add "$SUBJECT" "$CHANGE" --type=blocks \
  && "$GCTK" bead arm "$SUBJECT" --target "$GC_RIG/<binding>.polecat" --on mol-validate-close --reason "waits for $CHANGE, the change conversation $CONVERSATION makes; the validating closer checks it once that lands" \
  && gc bd label list "$SUBJECT"
```

`<binding>` is the name the city imports the pack under, which gc puts in front
of this skill's name: `gc-toolkit` in `gc-toolkit.converse-edit`. `gc skill
list` prints it in this skill's FROM column.

The deferred-dispatch pass sends no arm while `hold:mayor` holds the subject,
so remove each label it lists that spells `hold:mayor`, in any case, one
`--remove-label` each, because bd removes a label only by its exact text:
`gc bd update "$SUBJECT" --remove-label hold:mayor`.

## Resume a change a sitting filed

The one bead you edit that this sitting did not file is a change an earlier
sitting filed and a dismiss left open, which the operator engages to resume. It
is then this conversation's subject. You know it for a change by its own record,
the ruling its description holds, never by who holds it now. Its original
subject has waited on it since it was filed, and that wait stands. Add only your
hold, and append this sitting's ruling to the change, which as the subject also
takes your outcome record:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
gc bd dep add "$SUBJECT" "$CONVERSATION" --type=blocks \
  && "$GCTK" bead note "$SUBJECT" "$(date -u +%Y-%m-%d): resumed in conversation $CONVERSATION on the operator's ruling: <what was decided>. <why>. It answered <the question or the recommendation>. <what is left to do>" \
  && echo "held and recorded"
```

`CHANGE` is the subject from here on. Write no close brief, no closer's arm and
no edge that makes the change wait on itself, before the first edit or at the
sign-off.

## Read the polecat class's standards before the first edit

Your prompt carries the standards for what a sitting writes. The standards for
changing a repository are the polecat class's, in their fragments, so read them
before the first edit, when they are not in your context:

```bash
cat "$CONV"/../../template-fragments/work-quality-polecats.template.md "$CONV"/../../template-fragments/learned-conventions-polecat.template.md
```

## Set up the tree

Work's setup cuts the change's tree beside the agents' homes, at
`.gc/worktrees/<rig>/<the change>` in the city, on `polecat/<the change>` fresh
from its target, and records `work_dir` and `branch` on the change, as it does
for a polecat's work.
Under `--held-by` it takes your hold as the proof that you hold the change:

```bash
"$CONV/work-setup.sh" --bead "$CHANGE" --held-by "$CONVERSATION"
```

Its last line is the tree, `TREE` from here on. Run again, after a restart or
in a later sitting, it re-enters the tree the change records, wherever that is.
Exit 1 is a refusal, and its message says why (When a writer refuses, below).

Never enter the tree with this shell, because the hand-off removes it. Edit its
files by their full paths under the tree, and run git there as
`git -C "$TREE"`.

## Edit with the operator, a commit per agreed step

Make each step with the operator, and commit it once they agree to it, so the
tree holds nothing a later sitting cannot read. The commits stay local until
the hand-off pushes them. Commit with no identity flags: your session's own git
configuration signs the commit and names its author, as a polecat's does. The
subject and body follow the `gc-toolkit.commit-conventions` skill, with the
change's id at the end of the subject:

```bash
git -C "$TREE" add <the files> \
  && git -C "$TREE" commit -m "<type>(<scope>): <what this step changes> ($CHANGE)" -m "<why: the ruling, and what this step does>"
```

After the first commit, read its signature:

```bash
git -C "$TREE" log -1 --format=%G?
```

`G` is a good signature. Anything else means this session's commits carry no
signature the rig can verify, and a rig that requires verified signatures
refuses the push at the hand-off. Tell the operator now, while the change is
one commit.

## Show the operator a copy of the UI

When the change is to a rig's UI, the operator reacts to a copy of it: a live
page served from the tree on fixture data, at an address of its own that they
open in their own browser. `gctk rig serve` runs the copy from the checkout you
run it in, as a demo capture of the rig runs it: inside the capture's sandbox,
where the live city cannot be reached, for a rig whose `app_reads_city` is not
`"false"`, and as an ordinary process for any other rig. Start one once the
tree is set up, with the rig's serve command and the city's publisher, which
the rig's formula vars carry:

```bash
VARS=$(gc formula show mol-rig-demo --rig "$GC_RIG" --json)
var() { printf '%s' "$VARS" | jq -r --arg n "$1" '[.vars[] | select(.name == $n)][0].rig_default // empty'; }
SERVE=$(var ui_serve_command)
[ -n "$SERVE" ] || echo "rig $GC_RIG declares no ui_serve_command, so it offers no copy"
[ -z "$SERVE" ] || ( cd "$TREE" && GCTK_SCRIPTS_DIR="$CONV" "$GC_CITY_PATH/.gc/services/gctk/bin/gctk" rig serve --command "$SERVE" \
  --publish-command "$(var ui_publish_command)" --address-pattern "$(var ui_address_pattern)" )
```

It prints one JSON line: `address` is the address to give the operator, and
`port` is the copy's port on this host. A tree has one copy, so the start is
safe to run again, after a restart too. It reports the copy that runs, or starts
one, and publishes again a copy that has lost its address.
`( cd "$TREE" && "$GC_CITY_PATH/.gc/services/gctk/bin/gctk" rig serve --check )`
says whether the copy runs, is up and still has its address. A copy that runs
and is not up, such as one whose start was cut off while its serve command
built, reads as `"state":"not-answering"`: run the start again, which waits for
it to be up and stops it when it is not. The copy runs what its serve command
built when it started, so an edit the command does not reload shows only once
you stop the copy and start it again, which gives it a new port and address to
give the operator.

Where `address` is empty, `detail` says why. A copy whose command brought its
app up on a simulator, such as an iOS app, never has one, because the app runs
on this host's simulator and not on the copy's port, so stop it as below. A copy
whose publish command ended gets its address back when you run the start again.
A start that fails says why in `reason` and `detail`. One that fails
`address-taken` found the copy on a port another mapping already publishes, and
left it running there, so stop the copy and start it again, which runs it on
another port. Where the city sets no
publisher, or a second start still prints no address, the city can give no
address and the operator cannot open the copy, so stop it with
`( cd "$TREE" && "$GC_CITY_PATH/.gc/services/gctk/bin/gctk" rig serve --stop )`.
A rig that declares no serve command offers no copy at all, and the block says
so. Either way the look cannot be shown live. Tell the operator, and recommend
sending the change on a formula (the converse-settle step), and the operator's
ruling decides. A small fix agreed here, whose next step is not a look, is still
inside the line.

Stop the copy at the hand-off, at a drop and at the sign-off, as those sections
say. A copy left running ends once your session has ended, because Gas City's
orphan sweep ends a process that carries an ended session's id.

## Run the rig's checks

Before you ask for the go, run the checks a polecat's self-review runs, with
the commands the rig declares for it. They run through `gctk rig` in the tree,
which records each result at the commit it ran at, so the pass is recorded at
the head you hand off, and the correctness review reads it there as it reads a
polecat's. Commit first, because a check refuses a tree with changes its commit
does not hold. An open PR's checks run in its tree instead, as An open PR's
branch says, because the PR's bead records no tree for this call to enter:

```bash
VARS=$(gc formula show mol-polecat-work --rig "$GC_RIG" --json) \
  && printf '%s' "$VARS" | jq -e '.ok == true and (.vars | type == "array")' >/dev/null \
  || { echo "the rig's declared checks did not read, so none ran" >&2; exit 1; }
cmd() { printf '%s' "$VARS" | jq -r --arg n "$1" '[.vars[] | select(.name == $n)][0] | if . == null then "" elif .rig_default != null then .rig_default else (.default // "") end'; }
"$CONV/rig-checks.sh" self-review --bead "$CHANGE" --setup "$(cmd setup_command)" --typecheck "$(cmd typecheck_command)" \
  --lint "$(cmd lint_command)" --build "$(cmd build_command)" --affected "$(cmd affected_tests_command)" --test "$(cmd test_command)"
```

It exits 0 when every check passes, 1 when one fails, and 4 when a check could
not say, which `gctk rig`'s line explains. A suite can pin a prompt's or a
skill's wording, so a wording change can fail it, and the operator is here to
decide whether the pin or the wording changes. Fix a failure with them, commit,
and run the checks again. The hand-off does not wait on a pass, because the
PR's checks are the change's checks: the refinery's gate, the review checks, CI
and the operator's approval. A failure you hand off goes in the summary, with
why.

## Write the summary and the title

You hold the rulings, so you write the PR's summary, to the standard the
`gc-toolkit.commit-conventions` skill holds for a PR's summary. It gives the
ruling as the change's description records it, and says that the change was
made with the operator in a sitting. Write it to a file outside the tree and
outside your home, such as the one `mktemp "${TMPDIR:-/tmp}/summary.XXXXXX"`
prints, and the hand-off removes the file once it has used it. The title is the
change's subject line, by the same skill, with its type and scope and no bead
id.

## Hand it off on the operator's go

Ask for the operator's go once the steps they agreed are in. They can give it
when they rule the edit, which leaves the moment to you. After the hand-off
every further change waits a review round, so the go is the operator saying
they have finished reacting.

The hand-off is the polecat's submit under `--held-by`: the same branch gate,
push and check of origin's ref, summary and title on the anchor, three
hand-off writes, wake of the refinery, and removal of the tree with its local
branch. Its last write removes your hold, once the refinery holds the change.
The change is then the anchor, as a polecat's fresh work is: one bound for the
default branch reaches a PR, and one in an effort lands on the effort's branch.
Stop the copy of the UI first, because the tree it serves goes too:
`( cd "$TREE" && "$GC_CITY_PATH/.gc/services/gctk/bin/gctk" rig serve --stop )`,
which exits 0 when no copy runs. Run
the hand-off in a subshell that enters the tree, so your own shell stays in its
home when the tree goes:

```bash
( cd "$TREE" && "$CONV/work-submit.sh" --bead "$CHANGE" --held-by "$CONVERSATION" \
    --notes "Handed off from conversation $CONVERSATION on the operator's go: <what the change does>" \
    --summary-file "<the summary file>" --title "<the subject line>" ) \
  && gc bd comment "$CONVERSATION" "Made a change with the operator and handed it to review: <what it does, in plain words>"
```

Exit 0 is handed off, and the comment records the hand-off as one of the
visit's actions, which the comment on the subject's pull request lists once the
visit ends. Exit 3 means you owe something first, such as a file left
uncommitted: do it, and run the hand-off again. Exit 1 is a refusal or a stop,
below.

## When a writer refuses

Under `--held-by` neither writer files a gate, cancels anything or drains: each
stop exits 1 with its reason, because the operator is here to hear it. A
refusal of the proof writes nothing. Read the reason, tell the operator, and
answer it:

- **The refinery holds the change** (`it is assigned to` the refinery). The
  hand-off assigned it, in a run that stopped after the assignment, or the
  refinery took it another way. Either way the change is the refinery's now.
  Remove your edge if it still stands, because it would hold the change until
  the conversation closes, and wake the refinery the refusal names, as the
  hand-off does:

  ```bash
  gc bd dep list "$CHANGE" --direction=down --type blocks --json \
      | jq -e --arg c "$CONVERSATION" 'any(.[]; .id == $c)' >/dev/null \
    && gc bd dep remove "$CHANGE" "$CONVERSATION"
  gc session wake <the refinery>; gc session nudge <the refinery> "Check the merge queue and begin processing."
  ```

  Gas City's reaper removes the tree once the change closes.
- **The refinery published it** (`its PR waits on the pending record`). The
  change is the PR now, assigned to nobody while the landing order works it.
  Remove your edge the same way, because it would hold the PR's merge until the
  conversation closes, and tell the operator. A further edit is an edit of the
  PR's branch (An open PR's branch).
- **Someone else holds it**: it is assigned to another holder, a run works it,
  or it is routed to a pool. Remove your edge the same way, because it would
  hold their work until the conversation closes, and tell the operator who
  holds the change.
- **A check sent the change back** (setup: `it carries a rejection reason`).
  Its branch takes a polecat's resume, which brings it current by merging its
  target in, and a sitting never brings a branch current (After the hand-off).
  Remove your edge the same way, because it would hold that resume until the
  conversation closes, and tell the operator what the rejection reason says.
  Their ruling decides whether the change goes to the pool (the `work` skill).
- **The hold is missing.** `gc hook current` names another bead when this
  session does not hold its conversation, and the entry's claim takes it again.
  When the missing `blocks` edge onto the conversation is the only reason, add
  it as the filing does. Then run the call again.
- **A hand-off cut short**: a write refused, or the call cut off, before the
  refinery was assigned. The change is unassigned and your edge stands, so run
  the hand-off again. It writes nothing the first run did not reach, beyond its
  note appended again.
- **The push refused**, such as a commit the rig refuses unsigned. Nothing is
  handed off, and the change stays with you. Tell the operator what the push
  said.

## Drop a change

When the operator drops a change, their ruling also says what becomes of the
subject's ask. First withdraw the closer's arm from the subject that waits on
the change, when the filing armed it, so the closer does not put a drop they
ruled back to them. The disposition writer moves no wait under not needed, so
the change's close ends the subject's wait, and a closer still armed would then
be sent. That subject is this conversation's subject, or for a resumed change
the bead an earlier sitting made wait on it, which
`gc bd dep list "$CHANGE" --direction=up --type blocks` lists. Then close the
change through the disposition writer as not needed, with this conversation as
the evidence. Naming the conversation is what lets the close land: bd refuses
to close a bead an open bead blocks, and the writer gives your hold way to its
own edge onto the conversation:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" bead disarm <the subject that waits on it> --reason "the operator dropped $CHANGE in conversation $CONVERSATION" \
  && gc bd update "$CHANGE" --set-metadata gc.work_outcome=no-op \
  && "$CONV/bead-rehome.sh" --origin "$CHANGE" --successor "$CONVERSATION" --kind not-needed --note "<the operator's ruling, one sentence>"
```

Then stop the copy of the UI, and remove the tree and its local branch with
git, from your home, a worktree of the same repository. Git refuses a tree that
holds uncommitted edits, and those are part of the change the operator dropped,
so run the removal again with `--force` then:

```bash
( cd "$TREE" && "$GC_CITY_PATH/.gc/services/gctk/bin/gctk" rig serve --stop )
git -C "${GC_DIR:-$PWD}" worktree remove "$TREE" && git -C "${GC_DIR:-$PWD}" branch -D "polecat/$CHANGE"
```

Once the change has closed, the subject's wait on it holds nothing. Send the
subject on, close it, or leave it waiting on other work, as the operator ruled,
through the sign-off's cases (the converse-settle step).

An edit of an open PR's branch files no bead, so its drop closes nothing. Stop
the copy of the UI as letting go does. Once the operator rules that what the
tree holds beyond the branch goes, its unpushed commits and its edits, remove
it with `git -C "${GC_DIR:-$PWD}" worktree remove --force "$TREE"`. What you
pushed stays on the branch, and a ruling that it must go is a change of its
own.

## A change in flight at a restart, a hand-back or a dismiss

- **The idle sleep** stops a session's process and never touches its disk, and
  it skips a sitting that holds its conversation, so you are not slept while you
  edit.
- **A restart** runs your home's sync, which leaves the tree alone, and the
  entry reads `interrupted` with the hold standing, which re-opens the sitting
  at its hold (`converse-continue`). The conversation's record names
  the change: run Work's setup again, and it re-enters the tree. An open PR's
  tree is found again by the tree block of An open PR's branch.
- **A sitting that must end with the change in flight**, because the operator
  asks to end it before they rule, commits what the tree holds, records on the
  conversation where the change stands, and hands the conversation back
  (`converse-settle`, ending early). The conversation stays open, so the change stays
  held, and the next sitting resumes it from the record. A sitting on another
  model has another home, and it enters the tree where the change records it:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" bead note "$CONVERSATION" "change in flight: $CHANGE at $(git -C "$TREE" rev-parse --short HEAD), its tree at $TREE. In: <the steps agreed and committed>. Left: <what is still to do>."
```

- **A dismiss** closes the conversation and so ends the hold. The change stays
  open and unrouted with its tree, its subject keeps waiting on it, and the
  operator engages the change to resume it or drops it. An open PR goes on
  from the head you last pushed, and its tree keeps what you did not push for
  a later sitting on the PR.
- **The sign-off** closes the conversation too, so a change still in flight is
  left as a dismiss leaves it. Hand it off or drop it first, unless the operator
  rules that it waits for a later sitting.

## At the sign-off

When the operator rules that the change waits for a later sitting, no hand-off
or drop has stopped its copy of the UI. Stop it now:
`( cd "$TREE" && "$GC_CITY_PATH/.gc/services/gctk/bin/gctk" rig serve --stop )`.

Name the subject's wait on the change, `--waiting-on <the change>`, with the
brief's own text as `--close-brief`. The sign-off finds the brief and the arm
you wrote at filing and writes neither again, and bd keeps the headline's edge
as the one edge you wrote, so the subject carries one close brief and one
closer's arm. The converse-settle step carries the rest of the call:

```bash
"$CONV/converse-signoff.sh" --conversation "$CONVERSATION" \
  --outcome "<what this sitting settled or needs next, at most 140 characters>" \
  --ruled yes --ruling "<the ruling, one line>" \
  --waiting-on "$CHANGE" --close-brief "<the brief's own text, as you wrote it at filing>"
```

An epic subject names no wait on its member, because bd refuses that edge, and
a subject that took no brief at filing takes no `--close-brief`. A resumed
change is the subject itself, so its sign-off names no wait on it and passes no
brief. Nor does an edit of an open PR's branch, whose sign-off answers the PR
with `--no-rework` (An open PR's branch, above).

## After the hand-off

A check's send-back goes where any change's goes, even while this sitting is
open, and it never comes back into the sitting. A failure the branch caused at
the refinery's gate returns the change to the polecat pool with its branch kept
and its rejection reason, and a review that requests changes files a rework
child the pool runs. A polecat resumes your branch, because Work's setup takes
the branch the change records. When the operator wants to react to a finding
live, they engage the change. Once it heads an open PR on the pending record,
you edit that PR's branch (An open PR's branch, above), and Work's writers
refuse a change a polecat or the refinery holds, and one whose PR waits on the
pending record.
