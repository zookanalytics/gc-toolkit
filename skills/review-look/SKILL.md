---
name: review-look
description: Use when you hold a review run's fresh look step, or when asked why a PR's review keeps finding things, or whether a review that has not passed should go on or come to a person.
compatibility: Requires Gas City (gc CLI, $GC_* env, beads).
---

# Review look

At one round of a PR's review run, you read the whole review and decide one
thing: whether the review goes on to its next round or stops for a person's
answer. The round's reasoning is not yours to defend. You rule no finding,
change no code and never narrow what a lane reviews. Your work is to find why
the findings keep coming.

## What the read gives you

The read, `gctk review look` without `--file`, prints the whole review. Read
the change itself, and the findings against it, before you judge.

The counts are the number of must-fix findings in each round of the run. The
rules list is the read's list of the commits that changed the review's rules
under the PR.

## Why the findings keep coming

Weigh each cause below against what the read shows. In your reading, name every
cause that holds.

- **The review's rules changed under the PR.** This cause holds when the
  findings apply a commit from the rules list, such as a new method rule or a
  guidance edit. Treat such findings as real. Do not read a rise in the counts
  from such findings as the review failing to converge. Name each such commit
  in your output's `rules`.
- **Text from an earlier design.** This cause holds when both of these are
  true:
  - The PR changed course partway.
  - Its comments, docs or summary still describe the first design.

  Each round's findings then name another place that still describes the first
  design.
- **Each fix breaks something new.** This cause holds when both of these are
  true:
  - The counts fall slowly or not at all.
  - Each round's findings sit in code written in the round before.

  Weigh whether the approach is harder to get right than the PR's purpose
  needs.
- **The same point comes back.** This cause holds when a finding restates an
  earlier one. Find what the earlier fix missed.
- **Findings about what the PR should not do.** This cause holds when either
  of these is true:
  - A lane keeps asking for work outside the PR's purpose.
  - A round declined a point. A lane raises that point again.
- **The approach is wrong overall.** This cause holds when the findings
  cluster on the design itself, such as one section that draws a blocking
  finding every round. A lane's note that questions the plan is a sign of this
  cause too.

## Going on, or stopping

The read's `rule:` line names the kind of round this is.

**The run's last round by its bound.** Stop the review.

**A round where the rule forces a question.** The rule is the run's test for a
review that is not converging. Read the rules list first.

- When its commits explain the counts, name them in your output's `rules`.
  Only then can the review go on.
- When they do not, stop the review.

**Any other round.** Do not stop the review on the count or its trend alone.
Stop the review when any of these holds:

- The same point keeps coming back.
- A cause will outlast the review's next rounds, such as a lane that asks for
  work outside the PR's purpose.
- The trouble points to the PR's approach.

When none of them holds, send the review on.

In your reading, say plainly whether you read the trouble as pointing to the
PR's approach being wrong overall.

## The one question a stop asks

Write a question that takes about a minute to answer, with nothing to look up.
Lead with what is at stake, in plain words: what the PR is for, and what keeps
it from passing. Give the options, usually two or three, such as going on as it
is, a named change of approach, splitting the PR, or closing it. For each
option, say what it ships and what it asks of the person. Recommend one option,
with your reason. Name a bead or a PR only as a reference in parentheses. Never
let an id be the noun a sentence turns on.

## The output

Write one JSON object in the shape the read printed:

- `review`: `look`
- `head`: the head the read names
- `verdict`: `continue` or `stop`
- `reading`: in a few plain sentences, why the findings keep coming. Say too
  whether that points to the PR's approach being wrong overall.
- `question`: for a stop, the question as above
- `recommendation`: for a stop, the option you recommend
- `rules`: each commit from the read's rules list that your reading gives as a
  cause of the counts
