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
  marginal, and a P2 of a lane that approved is answered and not fixed.
- **Every finding is ruled**, so a finding you do not act on is still answered
  where the PR shows its lane's verdict.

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
answered by merging the PR's target into the run's worktree. When git needs your
help with that merge, its message carries the account the next round's triage
reads beside `git show --remerge-diff`: commit it with `git commit -F <file>`,
the file holding git's first line, then one paragraph for each file you resolved
by hand, naming what collided, what you kept or wrote and why, and what a
reviewer should check.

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
`gc bd show <pr-bead>` prints it, or in the part of a design or a plan that the
bead points the change at. A requirement is stated for a point when a sentence
there names what the change must do in the case the point is about, such as the
path, the file or the behavior the point finds missing. Quote that sentence in
the ruling's reason, and only that sentence, so the answer on the PR shows why
the change owes the fix.

A point that shows the change falls short of a stated requirement is must-fix,
whatever grade its source gives it, and never deferred: the round makes its fix
wherever its code sits, in code the PR does not touch too. A summary that
discloses the gap beside a bead filed for the rest does not meet the
requirement.

Put the point to the operator as a question instead (A question only a person
can answer, below) in either of these cases:

- The round cannot make the fix, such as a fix in software the rig does not
  own or one that must wait for other work to land.
- The only fix in reach is heavier than the gap warrants.

The question quotes the requirement's sentence and asks whether the PR waits
until it meets the requirement or the requirement leaves what the change
promises. The round never drops a stated requirement on its own, in a fix for
another point too: when the fix a point needs would leave a stated requirement
unmet, put that point to the operator as the same question.

The change does not promise either of these, and a fix for one that reaches
outside the reviewed diff goes to a bead of its own (A fix outside the reviewed
diff, below):

- Something no stated requirement names. A sentence that names no case, such
  as a goal the change serves or an ask to keep all of today's behavior, states
  no requirement for any one case, even where a reading of it would call the
  point owed.
- Something only the PR's summary says the change does.

Where only the summary says the change does something its code does not do,
correct the summary so it says what the change does (A fix in the PR's title
or summary, above), and rule the point must-fix with `"summary": true`. A fix
to the code that reaches outside the reviewed diff still goes to a bead of its
own, which `review-run.sh defer` files and the ruling's reason names.

## A fix outside the reviewed diff

A fix goes to a bead of its own when both of these hold:

- It reaches outside the diff the operator reviews, such as code the PR does
  not touch.
- It fixes something the change does not promise (A requirement the change
  promises, above).

`review-run.sh defer` files that bead waiting on the PR's bead, armed to start
once the PR lands, with the PR's target as its own. Rule the point deferred,
and name the bead in the reason. A site outside the diff that shares the cause
of a point the round fixes inside it meets the same two conditions, even where
the point's failure can still happen through that site until its bead lands.
When its fix goes to a bead, the reason of that point's must-fix ruling names
the bead. The PR stays the change the operator reviewed.

## A person's comment

A person's comment reaches the run as an ask. Grade it on the scale the
correctness method gives a reviewer's finding, in its What blocks, and apply
that scale's rule for the grade: a P0 or a P1 is fixed; a P2 is fixed when its
fix is low-risk and net-positive and declined when it is risky or marginal;
and a nit, a preference that no grade covers, is answered and not fixed. The
reason names the grade.

A batch of a person's comments reaches the run as one ask, and each comment in
it is a human finding naming that ask as its fix unit, which the round's read
lists under the ask. Rule each comment by its grade, as above, and record that
ruling on its finding as well as in the round's output, so the comment is
answered on the PR once the ask closes:

```bash
"$(gc <binding> scripts-dir)/review-run.sh" finding --finding <finding> --ruling <must-fix|declined|deferred|answered|question> --reason "<the answer, naming the grade>"
```

A question also names its gate, `--gate <gate>`. A deferred comment's follow-up
bead is filed by this call, waiting on the PR's bead and taking the PR's target,
so file no second one with `review-run.sh defer`. The call prints the follow-up,
which the ruling's reason names.

An ask that carries a ruling the operator made, as a sitting's send-back does,
is applied as ruled and not graded again.

## A question only a person can answer

Put it to a human gate on the PR's bead with `review-run.sh question`, rule it
question, and name the gate. The round goes no further on that point, and the
run records no passed result while the gate is open. The next run starts from
the answer.

## A decline stands

No round changes code for a point a round of this run declined, deferred,
answered or put to a person. A decline is overruled only by a ruling recorded
where the round reads it: an ask that carries the operator's ruling, which you
rule must-fix as a point of its own. A flag in a commit message or a reason is
no such ruling, and the round's output check refuses a fix for an ask an
earlier round of the run declined.

An ask stays open until the run records its result, so it is ruled again at
each head: answered once the head carries its fix, or once its check ran there.

## Each answer says what the head carries

The head's comment is rendered from your rulings, so write each reason as the
answer the operator reads. A must-fix point's answer names its fix: the commit
the round pushed, the fix in the PR's title or summary, or both. Any other
point's answer says why the head carries no change for it. A reason never says
a point is fixed unless the head or the PR's title or summary carries the fix.
