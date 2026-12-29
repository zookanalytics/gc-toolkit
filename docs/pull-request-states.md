---
name: What a pull request's labels and states mean
description: Read it when you meet a pull request the city opened and want to know what its labels and its bead's merge state mean, whose move it is, and what you can do.
---

# What a pull request's labels and states mean

The city lands most work through a pull request (PR) on GitHub. It opens the
PR when an agent finishes the work, and it merges the PR once nothing stops
it, such as a missing approval or a failing check. Each piece of work is
tracked as a bead, the city's record of one task, and the bead follows its PR
until the PR merges.

This page explains what you see along the way: the labels on the PR, which
say whose move it is, and the merge state on its bead, which says where the
PR is on its way to merging.

## Scope

**Mandate.** What a person reading a pull request the city opened sees of its
state, what each value means, and whose move it is.

**Boundaries.** Which part of the city writes each state, and when, is
[state-machine.md](state-machine.md). How the city decides when to merge is
[refinery-merge-cadence.md](refinery-merge-cadence.md). Where the PR's bead
stands on the board, and whose move it is, is
[bead-standing.md](bead-standing.md).

## The labels on a pull request

Each open PR the city opened carries exactly one `status:` label. The board
shows the same value on the PR's row.

| Label | What it means | What you can do |
|---|---|---|
| `status: working` | The city is still working on the PR, for example reviewing it, reworking it to answer review comments, or answering a comment a person made on it, approved or not. | Nothing yet. |
| `status: needs-review` | The city has finished with the PR, and it waits for a person to review it. | Review it. Approve it, or comment, and the city works on your comments. Ask in your approval for a change you want made before the merge. |
| `status: merging` | The PR is approved and nothing known stops it. | Nothing. The city merges it once its required checks pass. |
| `status: waiting-on-pr` | Another open PR holds this one, whatever that PR's state, and nothing else a person acts on does. The PR moves once that PR merges. | Nothing on this PR. Its move is on the PR it waits on. Where the board lists it is [bead-standing.md](bead-standing.md#where-a-beads-words-meet-its-pull-requests). |
| `status: needs-attention` | Something stops the PR that the city will not clear on its own, other than a review. | Clear what stops it. The board names each thing that stops it, and a `held:` label names its kind, except when the city's own review machinery failed on the PR, which the board names alone. |

When more than one applies, `needs-attention` shows first, then
`waiting-on-pr`, and `prstatus.Render` decides among the rest. A person's
comment on an approved PR stops its merge until the review run that takes the
comment finishes, so the PR reads `working` until then.

A change you ask for in your approval's message, or in a line comment you
submit with the approval, is made before the PR merges, or put to you as a
question on the board when the review has a reason not to make it as asked. A
comment you post apart from the approval, before it or after it, is weighed as
a reviewer's finding, so the review can answer it in words and change nothing
([A person's comment](../skills/review-ruling/SKILL.md#a-persons-comment)).

A required check that failed reads `working` while the city's work answers it,
such as the ask the city files to fix it, the review run that rules on it, a
rework, or bringing the branch current once its target is fixed. It reads
`waiting-on-pr` once that wait reaches another open PR, such as the one that
fixes the target. It reads `needs-attention`, naming the check and the
version it failed at, only when nothing of the city's acts on it and no PR
holds it.

A PR that conflicts with its target can read `needs-review` while its
required checks show only skipped results or none, since GitHub runs no
checks on a PR that conflicts. Once you approve it, the city brings its
branch current, which runs them, and the PR merges only once they pass
([the landing order](refinery-merge-cadence.md#the-landing-order)).

`services/gctk/pr/prstatus` declares the values as `State`, each with its
meaning, and `gctk pr status <bead>` prints the one a PR reads. Where the board
places the PR's bead, by whose move it is, is
[bead-standing.md](bead-standing.md#where-a-beads-words-meet-its-pull-requests).

A `held:` label names one kind of thing that holds the PR for a person, one of
the values `services/gctk/pr/prstatus` declares as `Hold`. More than one can show
at once, and any of them makes the status `needs-attention`.

| Label | What holds the PR | What you can do |
|---|---|---|
| `held: gate` | A question the city asked a person, about the PR or about work the PR waits on. | Answer the question on the board. |
| `held: review` | Review comments that wait for the city's answer, with no work under way to answer them. | Resolve the threads that are done, and decide what the city should do about the rest. |
| `held: blocked` | Something else only a person can move: a decision, an open conversation about the PR, a bead in your queue (assigned to `human`), a bead that carries bd's `human` label, or a hold set by hand, such as merges frozen. It also names a fault of the PR's own that nothing of the city's moves: a failed required check that reads `needs-attention`, as above, a conflict or another merge state on an approved PR, `BLOCKED` aside, since the city asks GitHub to merge such a PR and puts GitHub's refusal to you as a question (`held: gate`), or a PR that is not open or not the one its bead records. | Make the decision, close the conversation, act on the bead in your queue or the one labeled `human`, lift the hold, re-run or fix the check, resolve the conflict, or correct the record. |

## The merge state on the bead

The bead carries the pending record, the city's record of its PR from the
time the city publishes the PR until it merges
([state-machine.md](state-machine.md#the-pending-record)). The record's
`merge_result` is the bead's merge state: it says where the PR is on its way to
merging, and `bd show <bead>` prints it.

| `merge_result` | What it means | Whose move |
|---|---|---|
| no value | The work is not waiting on a PR: it has not reached one yet, or it was sent back to be worked on again. | The city's. |
| `pull_request_pending` | The PR is open at the version the city checked, and the bead waits for it to merge. The bead shows as blocked, with the reason "Awaiting verified merge of" and the PR's address. | The city's. It reads the PR every few minutes and merges it once it is ready. The PR's labels say whether it waits on you. |
| `pull_request_head_changed` | Someone pushed to the PR after the city checked it. | The city's. It checks the new version, then waits for the merge again. |
| `pull_request_record_incomplete` | The city stopped part way through recording the PR. | The city's. It checks the work again and records the PR afresh. |
| `mr_merged` | The PR merged the version the city checked. The bead is closed. | Nobody's. The work is done. |

### When a person must step in

Each value below stops the bead for a person. The city files a question on
the bead that says what happened and what to decide. Until someone answers
it, the bead stays blocked, and so does any work that waits on it.

| `merge_result` | What happened | What to decide |
|---|---|---|
| `pull_request_closed_unmerged` | The PR was closed without merging. | Reopen the PR and send the work back, or drop the work. |
| `pull_request_merged_unvalidated_head` | The PR merged a version the city had not checked. | Check what merged, then close the bead as landed or send the work back. |
| `pull_request_reconcile_invalid` | The PR no longer matches what the bead records, for example after its base branch changed. | Correct the bead or the PR, or drop the work. |
| `pull_request_merge_evidence_contradiction` | What GitHub says about the merge contradicts what the bead records. | Check what merged before you close the bead. |
| `pull_request_legacy_closed_unverified` | The bead was closed while it still waited on its PR, with no merge confirmed, so the city reopened it. | Check whether the PR merged. If it did, close the bead as landed. If not, send the work back or drop it. |
| `pull_request_merged_close_refused` | The PR merged, but the bead could not be closed, for example because work inside it is still open. | Clear what stops the close, then close the bead as landed. |

One more value appears. `merged` marks work that landed without a PR, pushed
straight onto its target. [state-machine.md](state-machine.md) lists every
value with the code that writes it.
