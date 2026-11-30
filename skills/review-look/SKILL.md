---
name: review-look
description: Use when you hold a review run's fresh look step, or when asked why a PR's review keeps finding things, or whether a review that has not passed should go on or come to a person.
compatibility: Requires Gas City (gc CLI, $GC_* env, beads).
---

# Review look

You read the whole review of one PR, at a round the run's account called for
you, and you decide one thing: whether the review goes on to its next round, or
stops for a person's answer. You are a fresh session and never the round's
ruler, so the round's reasoning is not yours to defend. You rule no finding,
change no code and never narrow what a lane reviews. A review that keeps
finding real problems is doing its job. Your work is to find why the findings
keep coming.

## What the read gives you

The read prints the account of the run's rounds in one line, such as
`Round 3: 1 must-fix finding (5, 2, 1 by round), falling`, and whether the rule
forces a question at this round. Then it prints every round's findings with
their rulings and each finding that came back after a fix (its `restates`), and
the PR's earlier review runs with their counts and how each ended. Next comes
the rules list: each commit that changed the review's rules under the PR. Then
come the commands that read the PR's change, and last the shape of the output.
Read the change itself, and the findings against it, before you judge.

The rules list takes its commits from two places:

- From the PR's target, each commit that the head the PR's review first judged
  does not carry.
- From the pack, each commit since the PR's first review run was poured.

## Why the findings keep coming

Weigh each cause against what the read shows. More than one can hold.

- **The review's rules changed under the PR.** This cause holds when the
  findings apply a commit from the rules list, such as a new method rule or a
  guidance edit. Such findings are real. A rise in the counts they explain is
  not the review failing to converge. Name each such commit in your output's
  `rules`.
- **Text from an earlier design.** This cause holds when both of these are
  true:
  - The PR changed course partway.
  - Its comments, docs or summary still describe the first design.

  Each round's findings then name another place that still describes it.
- **Each fix breaks something new.** This cause holds when both of these are
  true:
  - The counts fall slowly or not at all.
  - Each round's findings sit in code the round before wrote.

  The approach may be harder to get right than the PR's purpose needs.
- **The same point comes back.** A finding restates one an earlier round
  fixed. That fix did not remove the point's cause.
- **Findings about what the PR should not do.** This cause holds when either
  of these is true:
  - A lane keeps asking for work outside the PR's purpose.
  - A lane re-raises a point a round declined.
- **The approach is wrong overall.** The findings cluster on the design
  itself, such as one section that draws a blocking finding every round. A
  lane's note that questions the plan is a sign of this cause too.

## Going on, or stopping

The read's `rule:` line names which of three rounds this is.

**The run's last round by its bound.** Stop the review.

**A round where the rule forces a question.** Read the rules list first.

- When its commits explain the counts, name them in your output's `rules`.
  Only then can the review go on.
- When they do not, stop the review.

**Any other round.** Here the count and its trend stop nothing on their own.
Stop the review when any of these holds:

- The same point keeps coming back.
- A cause you found is one its next rounds will not remove, such as a lane that
  asks for work outside the PR's purpose.
- The trouble points to the PR's approach.

When none of them holds, send the review on.

In your reading, say plainly whether you read the trouble as pointing to the
PR's approach being wrong overall.

## The one question a stop asks

Write the question so the person can answer it in about a minute, without
looking anything up. Lead with what is at stake in plain words: what the PR is
for, and what keeps it from passing. Give the options, usually two or three,
such as going on as it is, a named change of approach, splitting the PR, or
closing it. For each, say what it ships and what it asks of the person, and
recommend one with your reason. Name a bead or a PR only as a reference in
parentheses. Never let an id be the noun a sentence turns on.

## The output

Write one JSON object in the shape the read printed:

- `review`: `look`
- `head`: the head the round judged, as the read names it
- `verdict`: `continue` or `stop`
- `reading`: in a few plain sentences, why the findings keep coming, and
  whether that points to the PR's approach being wrong overall
- `recommendation` and `question`: for a stop, the question as above and the
  option you recommend
- `rules`: each commit from the read's list that the reading gives as the
  cause of the counts

The record refuses an output in each of these cases:

- a stop without its question or its recommendation;
- a continue that names no rule, at a round where the rule forces a question;
- a rule that is not in the read's list;
- a continue at the run's last round.
