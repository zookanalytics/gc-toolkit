---
name: review-ruling
description: Use when you hold a review run's rule-and-repair step, or when asked how a review run rules a lane's finding, a person's comment or an ask, and which fixes its round makes.
compatibility: Requires Gas City (gc CLI, $GC_* env, beads).
---

# Review ruling

You rule every finding a lane raised at the head the round judged and every ask
the round can take, and you make the round's fixes. The step that rules is the
step that fixes, so a ruling is what you change. A point ruled must-fix gets a
commit, a fix in the PR's title or summary, or both. A point ruled declined,
deferred, answered or put to a person gets no change at all. Each point is
ruled by the rule its source carries, below, and each ruling carries its
reason, which the head's comment shows the operator as that point's answer.

The method for a lane's own check is not yours to apply again. A lane already
judged its finding by its method. You decide what the round does about it.

## A lane's finding

Rule it by that lane's own rule for what blocks: the What blocks section of its
method, the skill `<binding>.review-<check>`, where `<binding>` is the name in
front of this skill's own. Read the lane's evidence first, in its part of the
run's workspace, which the round's read lists: its worktree, its trail, and any
capture it made. A finding of a check the pack ships no method for is ruled by
the purpose its row in the check index states.

- **A blocking finding** is must-fix, unless the lane's own rule shows it does
  not hold. Then it is declined, and the reason names what in the evidence
  shows it.
- **A fix is the simplest change that removes the cause.** A design in which
  the failure cannot happen comes before code that detects the failure and
  repairs it. Weigh what one occurrence costs and how likely it is, as the
  finding's failure scenario states them, against the code the fix adds for
  every later change to carry. When the only fix in reach is heavier than the
  failure warrants, build nothing: put a blocking finding to a person (A
  question only a person can answer, below), and decline one that does not
  block.
- **A finding that rule does not block** is ruled as the rule says. On the
  correctness method's scale, a P2 of a lane that requested changes is must-fix
  when its fix is low-risk and net-positive and declined when it is risky or
  marginal. A P2 of a lane that approved is declined, since that method
  neither files nor fixes the P2s an approving verdict records. A requirement
  the change promises, below, still makes such a P2 must-fix when it shows the
  change falls short of a stated requirement, or when it is about something
  only the PR's summary says the change does. Fix a P2 about the summary in
  the summary alone, with `"summary": true`, and leave the code as it is, with
  no bead for it.
- **Every finding is ruled**, so a finding you do not act on still gets its
  reason where the PR shows its lane's verdict.

## Each fix is a commit of its own

Fix each point you rule must-fix with a commit of its own in the run's
worktree, whose message names the point, and name that commit in its ruling.
Two points never share a commit, and no point is answered by a fix made for
another point or by another lane's fix. A point fixed only in the PR's title
or summary needs no commit, as the next section says.

For each must-fix point, find the other sites in the change that share its
cause, and fix them in the same round. Name them in the ruling's reason, so the
next lane need not raise each one in turn.

An ask to bring the branch current, such as a conflict with the target, is
answered by merging the PR's target into the run's worktree, where you run:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" branch bring-current <the bead that owns the PR> --here
```

Exit 0: the worktree holds the target. Exit 3: git needs your help with the
merge, which stays in progress. Its message carries the account the next
round's triage reads beside `git show --remerge-diff`: commit it with
`git commit -F <file>`, the file holding git's first line, then one paragraph
for each file you resolved by hand, naming what collided, what you kept or
wrote and why, and what a reviewer should check.

Put a conflict to a person in either of these cases:

- The target deleted code the branch edits.
- The target defines a name the branch also adds.

Abort the merge with `git merge --abort`, and put the conflict to them as A
question only a person can answer says. Name in the question the change on the
target and the branch's code it meets.

Resolve every other conflict, such as one where the target rewrote code the
branch edits. In its paragraph of the merge message, say what the target
changed there and how the branch's edit applies to it.

## A fix in the PR's title or summary

The bead that owns the PR records the PR's title and summary. The round's read
names that bead beside the PR. The calls below take it as `<pr-bead>`.

Fix a point on the title or the summary on that bead, whether a lane's finding
or an ask raised it. Rule the point must-fix with `"summary": true` in its
ruling:

- When the fix changes only the title or the summary, the ruling names no
  commit.
- When the fix also changes code, the ruling names that commit too.

Record the summary again whenever the round leaves it untrue:

- when the round rules a point on the title or the summary must-fix;
- when the round's commits or questions change what the summary states, such
  as a fix's cost or what stands before the merge.

Read the summary `<pr-bead>` records:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" pr summary <pr-bead>
```

Write it again whole, to the standard the `<binding>.commit-conventions` skill
holds for a PR's summary, in a file in the repair's part of the run's
workspace. Record it from that file:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" pr summary <pr-bead> --file "<the summary file>"
```

Add `--title "<the subject line>"` to that call when the PR's title changes.

Then push as the step says, even when the round has no commits to push.

## A requirement the change promises

The change promises each requirement stated in the PR's bead, as
`gc bd show <pr-bead>` prints it, in the part of a design or a plan that the
bead points the change at, or in an approval's own posts (A person's comment,
below). A requirement is stated for a point when a sentence there names what
the change must do in the case the point is about, such as the path, the file
or the behavior the point finds missing. Quote that sentence in the ruling's
reason, and only that sentence, so the answer on the PR shows why the change
owes the fix.

A point that shows the change falls short of a stated requirement is must-fix,
whatever grade its source gives it. Such a point is never deferred. The round
makes its fix wherever its code sits, in code the PR does not touch too. A
summary that discloses the gap beside a bead filed for the rest does not meet
the requirement.

Put the point to the operator as a question instead (A question only a person
can answer, below) in either of these cases:

- The round cannot make the fix, such as a fix in software the rig does not
  own or one that must wait for other work to land.
- The only fix in reach is heavier than the gap warrants.

The question quotes the requirement's sentence and asks whether the PR waits
until it meets the requirement or the requirement leaves what the change
promises. The round never drops a stated requirement on its own, in a fix for
another point too. When the fix a point needs would leave a stated requirement
unmet, put that point to the operator as the same question.

The change does not promise either of these:

- Something no stated requirement names. A sentence that names no case, such
  as a goal the change serves or an ask to keep all of today's behavior, states
  no requirement for any one case. A reading of such a sentence that would call
  the point owed does not make it a requirement.
- Something only the PR's summary says the change does.

A fix for either of them that reaches outside the reviewed diff goes to a bead
of its own (A fix outside the reviewed diff, below).

For a point about something only the summary says the change does, correct the
summary so it says what the change does (A fix in the PR's title or summary,
above). Rule that point must-fix with `"summary": true`. When that point's fix
to the code reaches outside the reviewed diff, that fix still goes to a bead of
its own. `review-run.sh defer` files that bead. The ruling's reason names it.

## A fix outside the reviewed diff

A fix goes to a bead of its own when both of these hold:

- It reaches outside the diff the operator reviews, such as code the PR does
  not touch.
- It fixes something the change does not promise (A requirement the change
  promises, above).

`review-run.sh defer` files that bead waiting on the PR's bead, armed to start
once the PR lands, with the PR's target as its own. Rule the point deferred,
and name the bead in the reason. The PR stays the change the operator reviewed.

The same two conditions decide for a site outside the diff that shares the
cause of a point the round fixes inside it. When a stated requirement names the
site, the change promises the site's fix. The round makes that fix with the
point's fix. A requirement the change promises, above, lists the cases that put
the point to the operator as a question instead. When no stated requirement
names the site, its fix goes to a bead of its own. The reason of the point's
must-fix ruling names that bead. Whether the point's failure can still happen
through the site until that bead lands does not change where the site's fix
goes.

## A red check the target carries

A red-check ask names a required check that fails at the PR's head. Fix the
check on the branch, as any must-fix point, unless the target carries the
failure or a re-run does not reproduce it (A red check a re-run passes,
below). The target carries the failure when both of these hold:

- The PR's target is the rig's default branch. `gc rig list --json` names each
  rig's `default_branch`.
- The target's own head fails the check for the same reason, such as the same
  test.

Read the target's checks at its head:

```bash
gh api "repos/<owner>/<repo>/commits/<target>/check-runs" --jq '.check_runs[] | "\(.name) \(.conclusion) \(.html_url)"'
```

When the target carries the failure, send it to the target's one tracker with
the three calls below, in order, instead of fixing it.

The first call prints the failure's key. Name the failure with one of these:

- `--test <the test function>` for a failing test;
- `--target <the repo-relative path>` for a failing suite file, package or
  build target;
- `--lint <the linter>` for a lint finding.

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" failure key --test "<the failing test function>"
```

The second call prints the key's tracker. Put the failure as the target's run
shows it, with its log, on the lines between the here-document's delimiters:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" failure file "<the key>" --message "$(cat <<'TARGET_LOG'
<the failure as the target's run shows it, with its log>
TARGET_LOG
)"
```

The third call files an ask that waits on that tracker:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" review ask <the bead that owns the PR> --source <the red-check ask> --waiting-on <the tracker> --reason "Bring '<the PR branch>' current by merging origin/<target> in once <the tracker> fixes <the check> on '<target>'."
```

Rule the red-check ask declined, and name in its reason the tracker and the
ask the third call filed.

### A red check a re-run passes

When the target's head passes the check, the branch may still not cause the
failure, as with a flaky test. A re-run of the failed jobs tests the same merge
commit, so it decides. The run is the number after `/actions/runs/` in the
failing check's link, which `gh pr checks <the PR> --json name,state,link`
prints. Wait until the whole run has finished, because a later job can file a
second red-check ask at this head, and only a finished run re-runs. Its status
reads `completed` once it has:

```bash
gh run view <the run> --json status,conclusion --jq '"\(.status) \(.conclusion)"'
```

Then re-run its failed jobs:

```bash
gh run rerun <the run> --failed
```

Read the new attempt until its status reads `completed`:

```bash
gh run view <the run> --json attempt,status,conclusion --jq '"\(.attempt) \(.status) \(.conclusion)"'
```

When the re-run fails the same way, the failure is the branch's, so fix it as
a must-fix point. When it passes, commit nothing for the failure, and rule the
ask answered, with the failed job and the job that passed in its reason.

Then decide on the failure's tracker. Take its key with `gctk failure key`, as
the route for a failure the target carries does, and look it up:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" failure find "<the key>"
```

When it prints a tracker, add this occurrence to it with
`gc bd comment <the tracker> --file <a file holding it>`. When it prints
nothing, count the failure's earlier occurrences in the workflow's runs since
the failing test last changed on the target, which
`git log -1 --format=%cs origin/<target> -- <the test's file>` dates. Read
every attempt, because a re-run that passes turns its run's conclusion to
success, so a list of failed runs misses each failure an earlier round re-ran.
List each run that failed or was re-run:

```bash
gh run list --workflow <the workflow file> --created ">=<that date>" --limit 1000 --json databaseId,attempt,conclusion --jq '.[] | select(.conclusion == "failure" or .attempt > 1) | "\(.databaseId) \(.attempt) \(.conclusion)"'
```

For each attempt of each listed run, from 1 to the attempt it prints, list the
attempt's failed jobs:

```bash
gh run view <a listed run> --attempt <n> --json jobs --jq '.jobs[] | select(.conclusion == "failure") | "\(.databaseId) \(.name)"'
```

Read each failed job's log for the same failure:

```bash
gh run view --job <a failed job> --log-failed
```

When the count finds the failure in another run, file its tracker with
`gctk failure file`, as that route does, and file no ask that waits on it,
since the ask is answered. Either way, give the count in the ask's reason, with
the runs and attempts it read.

## A person's comment

A post on the PR by a person who can write to the repository reaches the run
as an ask of its own, whose reason names the post and ends with its URL. Read
the post at that URL as it stands. A post by anyone else goes to the operator
as a question in place of an ask, so a run that comes across one, such as in a
thread it answers, takes nothing from it.
The round's post answers it where it was made, with the ruling's reason as the
answer, so write the reason to the person who made the post.

Where the post was made decides what it is to the round:

- **An approval's own posts** are the message of an approval the merge counts
  and the line comments submitted with that approval. The ask's reason says
  when a post is one of them. A change such a post asks for is a requirement
  the change promises, which the approver set on the approval the PR merges on.
- **Every other post** is a reviewer's comment, whoever made it. Such posts
  include a review or a comment posted apart from an approval, before it or
  after it, and the posts of an approval the merge does not count, such as one
  from an account that cannot push to the repository.

A post of either kind that asks for no change, such as thanks, a remark or a
question, is answered in words. Rule its ask answered.

An ask that carries a ruling the operator made, as a sitting's send-back does,
is applied as ruled and not graded again.

### A change an approval asks for

Make the change as asked, with a commit of its own, and rule its ask must-fix.
Put it to the approver as a question instead (A question only a person can
answer, below), so the PR waits for their answer, in the cases A requirement
the change promises names and in these:

- It would break something, or the round judges it risky.
- It reaches well past the change the approver reviewed.
- The round cannot tell what is asked.

The gate's message quotes what was asked, says why the round would not make it
as asked, and says what each answer does.

Its ask is never ruled declined or deferred, and is ruled answered only while
the head carries what was asked. A lane's finding against the change is no
reason to take it out, since the round never drops a stated requirement on its
own (A requirement the change promises, above).

One post can ask for several changes. When the round would not make one of
them as asked, the post's ask is one question. Make none of its changes until
the question is settled. The question names each change the round would make
and each it would not, with why, so one answer settles them all.

A change an approval leaves to the round's choice, such as one it calls
optional, is no requirement, so it is graded as a reviewer's comment is.

### A reviewer's comment

Grade it on the scale the correctness method gives a reviewer's finding, in
its What blocks, and apply that scale's rule for the grade:

- A P0 or a P1 is must-fix.
- A P2 is must-fix when its fix is low-risk and net-positive.
- A P2 is declined when its fix is risky or marginal.
- A nit, a preference that no grade covers, is declined.

The reason names the grade.

## A question only a person can answer

Put it to a human gate on the PR's bead with `review-run.sh question`, rule it
question, and name the gate. Write the gate's message to the template in the
`gc-toolkit.waits` skill's `approval.md`: an approval when one answer settles the
question, and a choice when it offers answers to choose among. Name in the
message what the question asks about:

- for an ask that carries a person's post, the URL its reason ends with;
- for an ask that names no post, such as a conflict, what its reason names.

The round goes no further on that point, and the run records no passed result
while the gate is open.

`review-run.sh question` prints the gate's id. When one answer settles the
question, record that answer on the bead that owns the PR as an answer, since
the run goes on once the person answers. Write the sentence as the answer
itself: a yes from the board answers the gate with it, and the round rules the
ask by the gate's answer (below).

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" bead recommend <the bead that owns the PR> --gate <the gate id> --sentence "<the answer a yes gives>" --act answer
```

`"$GCTK" bead recommend --help` prints each act and what a yes to it does.

Record none when the question offers answers to choose among, or when its
answer would stop work, such as retiring the PR.

Each question on the PR is a gate under a `review-question-<slug>` key. List
them:

```bash
gc bd gate list <the bead that owns the PR> --all --json
```

A closed gate holds the person's answer in its `close_reason`. When a
question's gate is closed, rule the question's own ask, the one its message
names, by that answer.

A round can name a gate an earlier round filed that is still open:
`review-run.sh question` prints the open gate under the point's key and files
nothing, and a comment that settles nothing leaves its question's gate open
(below). The gate still says what the earlier round wrote. Before you name it,
read it with `gc bd show <the gate id>` against the head the round pushes, and
rewrite each sentence that head made untrue, such as one about code a fix
changed or an ask the lane has since narrowed. Write the message whole to the
same template in a file, and record it with its first line as the gate's title:

```bash
gc bd update <the gate id> --title "<the message's first line>" --body-file "<the file holding the message>"
```

When the answer a yes gives has changed too, record it again with the
`gctk bead recommend` call above. Name each correction in the ruling's reason.

## A comment made while a question is open

A person may comment while a question the run put to them is open in that
list. A comment settles the question when it answers it or makes it moot. When
the comment settles the question:

- Name the question's gate as `settles` in the ruling of the comment's ask.
- Set `moot` in that ruling when the comment makes the question moot.
- Rule the question's own ask by what the comment says.

When the comment settles nothing, rule the question's own ask a question
again, and name the same gate once it says what is true at the head the round
pushes (A question only a person can answer, above).

## A decline stands

No round changes code for a point a round of this run declined, deferred,
answered or put to a person. A decline is overruled only by a ruling recorded
where the round reads it: an ask that carries the operator's ruling, which you
rule must-fix as a point of its own. A flag in a commit message or a reason is
no such ruling, and the round's output check refuses a fix for an ask an
earlier round of the run declined.

An ask stays open until the run records its result, so it is ruled again at
each head: answered once the head carries its fix, or once its check ran there.

## A finding that came back after a fix

An earlier round of this run can rule a finding must-fix and fix it. A lane in
a later round can raise the same point again, as a finding under a new id. The
later finding restates the earlier one when both of these hold:

- It raises the same defect as the earlier finding, or the defect the earlier
  fix was meant to remove.
- It sits in the same place as the earlier finding, or in the code the earlier
  fix wrote.

The round's read lists each earlier must-fix finding of the run. Name the
earlier finding from that list in the later finding's ruling, as
`"restates": {"iteration", "check", "finding"}`. Rule the later finding by its
lane's rule, as any other. A finding that only shares a file or a section with
an earlier one restates nothing.

## Each answer says what the head carries

The head's comment is rendered from your rulings, so write each reason as the
answer the operator reads. A must-fix point's answer names its fix: the commit
the round pushed, the fix in the PR's title or summary, or both. Any other
point's answer says why the head carries no change for it. A reason never says
a point is fixed unless the head or the PR's title or summary carries the fix.
