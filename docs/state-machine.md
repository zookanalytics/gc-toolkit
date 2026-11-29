---
name: The anchor state machine
description: The lifecycle of a unit of work — every value its anchor's merge_result takes, every transition with the one writer that performs it, the check vocabulary, the merge condition, and the handoff and rework loops. Read it before touching anything that writes bead state.
---

# The anchor state machine

A unit of work has exactly one **anchor** bead. Its state is
`status` × `merge_result`. A bead whose work goes through a PR carries Gas
Town's pending-through-merge record, whose values `gctk`'s pr domain declares
and writes ([The pending record](#the-pending-record)). Outside the record, the
refinery's direct landing writes `merged` through `assets/scripts/lifecycle.sh`,
which makes one atomic `bd update` carrying every field, whose exit decides
whether it landed, and the refinery's parks write `blocked` or
`refused_false_completion` with one guarded `gc bd update` after the park's
human gate. No writer checks a value against the one before it: the doctor
checks the beads after the write. `doctor/check-state-space` reports a value no
writer gives, and `doctor/check-closed-implies-landed` a closed bead whose
record says its work did not land. Every other pack-written metadata key is
registered in `lifecycle/lifecycle.toml`.

`lifecycle.sh` is the command every caller of that write invokes, and
`gctk lifecycle` (`services/gctk`) implements it: the script `exec`s the
compiled binary the `gctk-build` order publishes. With no binary to run, the
call is refused with exit 1 and nothing is written.

## Scope

**Mandate.** The anchor lifecycle: states, transitions, writers, the check
vocabulary, and the merge condition.

**Boundaries.** The landing order that drives the pending record's writers is
[refinery-merge-cadence.md](refinery-merge-cadence.md). The refinery's steps
are `formulas/mol-refinery-patrol.toml` and the scripts each step calls. The
invariants over
these values and their doctor checks are
[component-model.md](component-model.md) §3. How completion propagates to a
waiting conversation is [lifecycle-composition.md](lifecycle-composition.md).
What the status labels and the pending record's values mean to a person
reading a pull request is [pull-request-states.md](pull-request-states.md).

## The machine

No transition here is performed by a repair pass. Writers complete their own
transitions in one atomic write; the only reactive edges respond to facts the
pack does not write — GitHub closing or retargeting a PR (the landing order),
a session dying (witness orphan recovery).

```mermaid
stateDiagram-v2
  direction TB

  state "unanchored (merge_result absent, status open)" as UN {
    [*] --> filed
    filed --> routed: gc sling / gctk bead start-armed
    routed --> claimed: gc hook --claim (runtime)
    claimed --> routed: witness patrol — dead session
    state "poured (gc.execution_routed_to)" as poured
  }

  claimed --> handed_off: mol-polecat-work submit (one atomic bd update)
  poured --> handed_off: the pour's mol-polecat-work submit
  handed_off --> merged: direct-merge-push.sh, direct strategy (lifecycle.sh)
  handed_off --> pull_request_pending: refinery-publish.sh (gctk pr record)
  merged --> [*]

  handed_off --> poured: refinery-requeue.sh — rejection_reason, then gc sling on mol-polecat-work

  handed_off --> blocked: the refinery's park — a branch or target missing, a strategy it does not land, a PR it cannot take
  handed_off --> refused_false_completion: refinery-land.sh's park — no change found
  blocked --> handed_off: its gate cleared, the refinery takes it again
  refused_false_completion --> handed_off: its gate cleared, the refinery takes it again

  blocked --> [*]: human
  refused_false_completion --> [*]: human
```

`pull_request_pending` is the pending record's first value, and
[The pending record](#the-pending-record) draws the record's own transitions.

`handed_off` is the unanchored bead after the polecat's single handoff write
(branch recorded, assignee = refinery, `merge_result` still absent). `poured`
is an unanchored bead a `mol-polecat-work` workflow is driving: it carries no
assignee and no `gc.routed_to`, only the pour's `gc.execution_routed_to`, which
no queue reads (`assets/scripts/dispatch-path.sh`). The anchored states are the
`merge_result` values. `merged`, like the record's `mr_merged`, is a value only
a closed bead carries, and it names a landing at `merged_sha`. The values that
park an anchor for a person, `blocked` and `refused_false_completion`, stay
open, held by the human gate their writer files on the bead, and the write
into one writes no route. A refinery park keeps the bead assigned to the
refinery behind the park's gate, which hands it back when a person clears it.

The write that enters `merged` also records what the landing shipped, which is
the work record the runtime's close gate checks: `gc.work_outcome=shipped`,
`gc.work_commit` set to the `merged_sha`, and `gc.work_branch` set to
`merged_target`. A landing that names no commit id, such as the
`unverified:PR#<n>` sentinel, or no `merged_target` records none of the three,
and the bead keeps the record it already had. The gate asks the rig's checkout
whether that commit is on `origin/<merged_target>`, and the direct landing
records only once its fetch of the target into the rig's checkout carries the
commit (`direct-merge-push.sh`).

A sitting that holds a bead for an operator decision writes no state. The human
gate it files blocks the bead, so `bd ready` leaves the bead out until the gate
is resolved, and the board reads the open gate as the bead's hold
([human-engagement.md](human-engagement.md#the-sitting)). The bead keeps the
state, the route and any deferred-dispatch arm it carried. A conversation on
an open PR holds the PR's merge until it closes: the PR's anchor depends on the
conversation through a `blocks` edge, which `gc-helm.sh open` and engage add,
and the conversation's close frees the merge by whatever route it closes
([human-engagement.md](human-engagement.md#a-conversation-on-an-open-pr-holds-its-merge)).
The anchor keeps its state on the pending record. The one other bead a conversation
blocks is a change its sitting makes with the operator, which waits on it the
same way until its hand-off to the refinery removes the edge
([human-engagement.md](human-engagement.md#a-sittings-change)).

## Transition table

| From → To | Writer | Trigger |
|---|---|---|
| filed → routed | `gc sling` (runtime); the deferred-dispatch order's `gctk bead start-armed`, for a bead `gctk bead arm` armed, when blockers must close first | dispatch |
| routed → claimed | `gc hook --claim` (runtime) | pool demand spawns a session |
| claimed → routed | witness patrol (`mol-witness-patrol`) | session died with the claim held |
| claimed → handed_off | `mol-polecat-work` submit step (ONE atomic `gc bd update`) | push verified on the remote |
| handed_off → merged | `direct-merge-push.sh`, which the refinery's merge-push step runs for the `direct` strategy, via `lifecycle.sh` | FF merge pushed and verified on the target, or found there by a later patrol through the bead's `direct_landing_sha` stamp; record + close in one call |
| handed_off → pull_request_pending | `refinery-publish.sh`, the refinery's merge-push step for the `mr` strategy, through `gctk pr record` | the PR is published at the prepared head ([The pending record](#the-pending-record)) |
| handed_off → blocked | the refinery's parks, one `gc bd update` guarded on the assignee, after the park's human gate: `refinery-prep.sh`, `refinery-land.sh`, `refinery-publish.sh` | a target or branch origin does not carry, a `merge_strategy` the refinery does not land, a recorded PR it cannot reuse, or a PR another account opened; the bead stays assigned to the refinery, and clearing the gate hands it back |
| handed_off → refused_false_completion | `refinery-land.sh`'s park, as above | the zero-diff check found no change on the handed-off branch, and the target carries no `direct_landing_sha` stamp |
| handed_off → poured | `refinery-requeue.sh`, from the refinery's rebase and handle-failures steps | a conflict with the target or a failure the branch caused, on a bead that records no open PR (`pull_request_head_changed`): one write guarded on the assignee and status reopens it unassigned with `rejection_reason` and clears the `merge_result` and `blocked_reason` a park or a half-written record left, and `gc sling` pours `mol-polecat-work` on it, keeping its branch and the PR it may reuse |
| poured → handed_off | the pour's `mol-polecat-work` submit step | push verified on the remote |

A request-changes verdict does NOT transition the anchor: `signoff.sh` files one
routed rework child that blocks the anchor, with the reviewer's findings and the
lane's validation pass beside it. The anchor keeps its value on the pending
record. The child's and the
pass's `blocks` edges hold the merge, and so does the lane, since a
request-changes close backs no lane.

## The pending record

The bead that owns a PR carries Gas Town's pending-through-merge record, with Gas Town's values and their meanings
(`gastown/commands/pr-merge-reconcile` in gascity-packs at 7f86098c04ea). The
pack adds one value of its own, the exception `pull_request_merged_close_refused`,
and keeps no other state beside the record. `services/gctk/pr/record`
declares its keys and values. No machine checks its writers: the refinery
publishes a PR's record through `gctk pr record`, in its `mr` step and when it
sends a PR on the record back to the PR's review run (`refinery-requeue.sh`),
the landing order writes each later step through `gctk pr reconcile`,
deciding each from the bead and the read the PR watch saved on it, with a
merge decided on the one-PR update's re-read of the PR in full
([refinery-merge-cadence.md](refinery-merge-cadence.md#the-landing-order)),
and `gctk pr withdraw` sets the record's marker when it files a withdrawal on a
record that carries none. The record's `pr_state` and `pr_last_checked_at` are
the PR watch's, which writes them with GitHub's side of the PR
([refinery-merge-cadence.md](refinery-merge-cadence.md#the-pr-watch)), so they
say what GitHub showed when the watch last read the PR, where Gas Town's also
record a read that could not decide. The doctor checks the beads once they are
written.

```mermaid
stateDiagram-v2
  direction TB
  [*] --> pull_request_pending: refinery-publish.sh (gctk pr record)
  pull_request_pending --> pull_request_head_changed: landing order — the PR is open at another head
  pull_request_head_changed --> pull_request_pending: the refinery validates the new head
  pull_request_pending --> mr_merged: landing order — merged at the validated head, the commit on the target
  mr_merged --> [*]
  [*] --> pull_request_record_incomplete: landing order — a publication stopped between its two writes
  pull_request_record_incomplete --> pull_request_pending: the refinery validates it again
  pull_request_record_incomplete --> [*]: refinery-requeue.sh — the work goes back to the pool
  pull_request_pending --> exception: landing order — see the table
  exception --> [*]: a person, through the exception's gate
```

| Value | Status, assignee | Meaning |
|---|---|---|
| no record | — | The bead has not landed and owns no PR on the record. A bead the landing order sends back to the refinery keeps its record, and one the refinery sends back to the pool keeps the PR it may reuse as `existing_pr`, so absence never means "rejected": `rejection_reason` says that. |
| `pull_request_pending` | `blocked`, nobody | The PR is open at the head the refinery validated, and the bead waits on its merge. The record names the PR (`pr_url`, `pr_number`, `pr_repo`), the validated head (`pr_head_sha`), the intended target (`merged_target`) and `blocked_reason`. The PR watch's one-PR update adds the PR's state as it last read it (`pr_state`) and when (`pr_last_checked_at`), with each write it makes on a bead on the record. |
| `pull_request_head_changed` | open, nobody until the head is handed over, then the refinery | The PR is open at a head the refinery has not validated, such as after a person's push or a review run's fix. The bead keeps `pr_head_sha` and records `existing_pr`, the head found (`observed_pr_head_sha`) and why (`rejection_reason`). The landing order assigns the bead to the refinery once no withdrawal and no review run holds the head, and the refinery validates the new head and records it pending again, on the same PR. |
| `mr_merged` | closed | The PR merged the validated head, and the merge commit is on the freshly fetched target. The record names `merged_sha`, `merged_target` and `pr_merged_at`, the merge's evidence, and the work record the runtime's close gate checks: `gc.work_outcome=shipped`, `gc.work_commit` set to the `merged_sha`, and `gc.work_branch` set to `merged_target`. |
| `pull_request_record_incomplete` | open, the refinery | A writer that died between the publication's two writes left the record half written, so the bead goes back to the refinery to be validated again, keeping the PR it may reuse. |
| `pull_request_closed_unmerged` | `blocked` | The PR closed without merging. |
| `pull_request_merged_unvalidated_head` | `blocked` | The PR merged a head the refinery did not validate. |
| `pull_request_reconcile_invalid` | `blocked` | The PR's URL, number, branch or base no longer match the record, such as after a change of base, or the record does not read as one. |
| `pull_request_merge_evidence_contradiction` | `blocked` | GitHub's merge facts contradict a recorded merge. |
| `pull_request_legacy_closed_unverified` | `blocked` | A closed bead still carries the marker and records no verified merge, such as one that a close taking no lock reached between the publication's two writes. |
| `pull_request_merged_close_refused` | `blocked` | The PR merged the validated head and the merge commit is on the target, but bd refused to close the bead, such as for an open child or a live blocker. The record keeps the merge's evidence, `merged_sha`, `merged_target`, `pr_merged_at` and the work record, and the gate tells a person to clear what holds the close, then close the bead as landed. Gas Town's record has no such value, since its run retries the close. |

The `blocked` values after `mr_merged`'s row are the exceptions. Each keeps
the bead open behind a human gate keyed by its value, so none releases the work
that waits on the bead. An act of the landing order that does not complete,
such as a request GitHub refused or did not answer, a fetch that failed, a
merge commit not yet on the fetched target, or a close the store failed for a
reason of its own, records nothing: its difference stays on the bead, the next
run acts on it, and it never closes the bead. Its runs also keep the PR's
`status:` and `held:` labels equal to what the store derives through every
value, an exception's among them, and take them off once the PR watch saves the
PR merged or closed, the net taking them off a PR whose bead closed first, and
a label write that does not land records nothing either
([The status label](#the-status-label-github-projection)). `merged`, the
machine's value, is the record of a `direct` landing on either path, and the
doctor's landing checks (I2 and I5) read it and `mr_merged` alike as landed.

`pr_reconcile_pending` is the marker that a reconciliation is still owed. The
publication writes it first, with the PR the refinery may reuse
(`existing_pr`), while the bead is still open, and then the whole record with
the `blocked` status and the bead assigned to nobody in one write, so a
refinery that dies between them leaves an open bead that names its PR, never a
blocked bead with half a record. The
landing order reads a record whose marker is `true` while its bead is open,
blocked or closed, and clears the marker once the record owes no further run:
the bead closed on a verified merge, had its changed head or its half-written
record handed to the refinery, or met an exception whose human gate is filed.
A changed head keeps
its marker, and its bead stays assigned to nobody, while a withdrawal is open
on the bead or a review run is attached to it, so the order still carries the
withdrawal out there and reads the run's end. `gctk pr withdraw` marks such a
record when it files one. A head or a half-written record the refinery can
take, because nothing holds its bead or only conversations and asks do, is
handed to the refinery in two
writes with the wake between them: the order assigns the bead to the refinery
and keeps the marker, wakes and nudges the refinery, and only then clears the
marker. A wake that does not land leaves the
bead assigned to the refinery and marked, the run prints why and exits 2, and
the next run wakes the refinery again
([refinery-merge-cadence.md](refinery-merge-cadence.md#the-landing-order)). A
bead at any other status, such as one claimed or deferred, keeps its marker,
and no run reads it.
The marker is never a review or approval fact. On an open or blocked bead whose
marker is `true`, the record's `blocked_reason` waits on the order's next run,
and I1 reads that reason as answered (`settled_keys` in
`lifecycle/lifecycle.toml`). At any other status or marker value, and once the
marker clears, a reason still on the bead holds, and the bead owes its wait
edge. Every writer of the record takes the store's
record lock, and `bead-rehome.sh`'s close takes it too and clears any marker it
finds. Each write is guarded on the status and assignee the writer read, so a
bead that a close or an assignment reached first gets no record.

A bead's assignee says who works it now, Gas City's meaning
([the search](../specs/tk-1tfzr71.209/gas-city-search.md)): the refinery from
the polecat's hand-off until its publication, and again from the landing
order's hand-over of a changed head until it publishes that head, and nobody
while the PR waits. The publication's second write assigns the bead to nobody,
and so no review run is ever attached to a bead the refinery is assigned,
which Gas City's claim would read as handed off. A bead on the record assigned
to anyone else is that assignee's while they work it: the landing order writes
nothing to it and requests no merge, the PR's status names who holds it, and
the order works it again once the assignee is gone. A writer that takes a PR off
the record says so in its own write: the refinery's send-back to the pool clears
the marker in the write that reopens the bead, `gctk bead takeaway --release`
refuses a bead on the record, and a ruling retires the PR.

## Checks

A check is one review of a PR at a head, by the check's own method. On a rig on
the pending record, a PR's checks run as the lanes of a review run,
`mol-pr-review`, one run per head the refinery validates. The landing order
pours it, attached to the bead that owns the PR by `gc formula cook --attach`,
so the bead's `blocks` edge onto the run's root holds the bead while the run
lives. It pours one when the evaluator finds no passed result at the validated
head and target, or when the bead carries an ask the run can take. It pours none
while a run is attached, while another open bead other than an ask names the
branch, or while a human gate holds it
([refinery-merge-cadence.md](refinery-merge-cadence.md#the-landing-order)),
unless every gate that holds it is a question a review run put to a person
(`review-question-<key>`) and an ask the run can take, filed after the newest
of them, carries a person's post: that run rules the post, which can settle
the question. A conversation on the PR holds its merge and nothing else, so runs
are poured while one is open.

The run is a checked loop, and each iteration judges one head: the run's first
head, the one the refinery validated, then each head its own repair pushes.

- **Triage** first checks that the run still stands, and cancels a run whose
  vars no longer name the bead's record, or whose PR is no longer open at the
  head the iteration judges, with no result. It then reads the change at the
  head: none at a head a run already passed at for the target, else since the
  last head a run passed at for the target, else the run's own repair since its
  first head, else the whole PR, with each merge in it read from its commit
  ([Bringing a branch current](#bringing-a-branch-current)). It picks the
  checks the head needs, `correctness` at the PR's first judged head whatever
  the diff and the checks an ask the run takes sends back, and rules whether the
  change is material.
- **A lane** of `mol-pr-review-lane` runs each check triage picked, by its
  method, in a worktree of its own at that head
  ([review-workspace.md](review-workspace.md)), and writes its verdict and
  findings as its step's output.
- **Rule-and-repair** rules every finding by its own lane's rule for what blocks
  and every ask the round can take, by the bar the `review-ruling` skill holds.
  It pushes the round's fixes as one new head, and answers them on the PR: in
  one comment for the head, which carries every lane's verdict at that head,
  and at each person's post, where it was made
  ([Operator feedback](#operator-feedback)).

The loop's check, `gctk review passed --record`, passes an iteration when
triage wrote the head it judged, every lane it picked wrote its verdict there,
every finding and every ask the round could take was ruled, nothing was ruled
must-fix and nothing was pushed. A finding its lane's rule declines, and a
question put to a person, count as ruled, and a finding ruled must-fix at an
earlier head names the commit that fixes it. The check reads only the store,
and it exits 75 when the store does not answer, which runs it again without
spending an attempt.

The check is also the run's final validate and record, so no step records the
result. At the iteration that ends the loop, a pass or the loop's last attempt,
it writes the run's result for the last head it judged and the target, a
`{head, target, passed, run}` entry in the bead's `review_results`, `run`
naming the run's root, under the store's record lock, before the loop closes.
`passed` is true only when the iteration passed and no gate the run filed is
open. A loop that spent its attempts records `passed: false` and files a human
gate keyed `review-loop-exhausted`, and a loop that a step's hard failure
closed runs no check and records nothing. A record that does not land exits 75
as well. The evaluator counts a result only for the PR's live head and target.
A run that ends without a result is poured again, and a second such run at the
same head files a human gate keyed `review-run-failed`. A closed run counts as
one that recorded its result only while the entry for its last head and target
names it, because Gas City grades a check whose re-runs ran out as an ordinary
failure, which closes the loop as a recorded `passed: false` does
([The machine axis](#the-machine-axis)).

**Asks.** Work the PR's branch needs, or a check owed at its next head, is an
ask: an open task with no assignee, neither of Gas City's routes
(`gc.routed_to`, `gc.execution_routed_to`) and no `task_kind`, that blocks the
bead by its own edge, names the branch, and may name checks in
`review_checks`. `gctk review ask` files one, and finds an ask of the same
source and reason first, open or closed, so a re-run files nothing. An ask
that must wait for other work, as a sitting's send-back that waits for another
PR does, carries its own `blocks` edge onto each bead it waits on from the
create that files it (`--waiting-on`), so no pass reads it clear before it
waits. Each such bead carries the PR bead's id prefix, which is the one its
store gives the ask, and is held by its store, since bd keeps an edge between
beads of two prefixes as one into
another store, which holds nothing even when this store holds the bead, and a
re-run that names a wait the ask it finds lacks is refused. The refinery's requeue of a PR on the record,
the landing order's take of a person's post and its red-check and conflict
acts, a sitting's send-back, and a must-fix point a sitting or the mechanik
puts on another open PR each file one. A run takes an ask only while
`gctk bead holds` reads it clear, so an ask that waits on other work starts no
round and spends no attempt, and holds the PR by its own edge until a run takes
it. The loop's check closes each ask the run answered as it records the result,
with the runtime's work record.

**What the run reads of the check index and of `check_set`.** The index is the
pack's `review-checks.toml` with the rows of the rig's own laid over it, which
`gctk review` reads at the commit the reader judges:

- triage's read prints the whole index at its head (`gctk review checks --at
  <head>`), over which its picks are closed, and the rig's guidance for triage
  there (`gctk review guidance triage --at <head>`);
- each lane's read prints the rig's guidance for its check at its head (`gctk
  review guidance <check> --at <head>`);
- a lane whose check has no method in the reviewer's skill catalog reads the
  check's row at its head (`gctk review checks --check <check> --at <head>`) and
  judges against the purpose the row states, and approves a check no index
  declares with a `needs_you` note, so the operator decides whether it stays;
- the correctness lane's verdict write, `gctk review output`, reads whether the
  change edits its own review guidance, `review-checks.toml` or a
  `docs/review-*.md`, and refuses an approve whose `needs_you` does not name the
  edit;
- `gctk review ask --check <name>` refuses a name the index at the record's
  validated head does not declare.

No step of the run reads `check_set` or a check's phase. Every check triage
picks runs before the run records a result, and the landing order marks the PR
ready only on a passed result, so no phase orders the checks.

**Approval.** The evaluator applies the approval contract by GitHub's own
eligibility. Each account's latest review that approves or requests changes
counts when GitHub says the account can push to the repository, a later review
that only comments leaves it standing, and a dismissed review counts for
nothing. No account is excluded, the city's own included, though GitHub refuses
an approval from the PR's author, which is the city's account, and no line of
the city's own counts against an approval GitHub still shows. An approval stands
across pushes until triage rules a head material, by changing what the PR does,
inferring one side's intent or choosing between two live designs. Triage then
files a withdrawal (`gctk pr withdraw`), a task that blocks the bead and names
the head in `withdraw_head`, before it writes its output, which
`gctk review output` refuses until that withdrawal is filed. The landing order
carries it out once the take has filed the posts an approval it would dismiss
carries. It dismisses each
approval given on a commit that does not contain the head, in the history the
rig's clone holds once it fetches the PR's branch, with the reason and the
city's mark, reads the reviews again, and closes the withdrawal once none
stands. A dismissal GitHub refuses files a human
gate keyed `approval-withdraw-refused`.

**The draft.** Each city writer returns the PR to draft before it pushes onto
the branch (`gctk pr draft`), and the landing order marks a draft ready once a
run has passed at the head the refinery validated, with no run attached and no
ask a run can take open, and once the read the PR watch saved shows the draft
at that head. A draft holds nothing on its own: a human gate, an open
ask or `merge_hold` still holds the PR the order readied.

What a person says on the PR short of a verdict is no check either: see
[The PR's conversation](#the-prs-conversation) below.

### The old path's checks

The old review path runs a PR's checks as review beads. Its readers enumerate
only `pre_open_gate` and `pull_request` anchors, which no bead carries, and its
code stays until its retirement ([Debt](#debt)). This subsection is that path's
account, and so are the validation pass and the review bead that
[Operator feedback](#operator-feedback) describes after the definition of
feedback.

**Vocabulary.** The anchor declares its checks in `check_set`, a comma list of
check names. `none` and `off` are sentinels that declare no check at all (`none`
is the spelling the rest of this pack uses). `approval` is a third name a
check_set may carry, but it is a universal merge rule, not a check (below). The
one resolver, `gctk review checks --resolve <cs> --through <phase> --at <oid>`,
reads the check index at the commit the reader judges, drops all three and
returns the checks whose phase gates `<phase>`, so no reader of a stage
transition re-derives that drop: `gate-ensure.sh`, `review-outcome.sh` and
`liveness-sweep.sh` all ask it rather than tokenizing
`check_set` themselves.
`bring-current-guard.sh` judges no transition and asks no phase, and it reads
`check_set`'s names itself three times. When it records a conflicted round, it
rules on the round itself for a set of `none` or `off`, and it adds `triage` to
a set that declares no triage lane. When it records triage's ruling, it refuses
one that reopens a lane the anchor does not declare, and none of the three
names counts as a lane there
([Bringing a branch current](#bringing-a-branch-current)).

Every other name is opaque to the machinery: gate-ensure dispatches whatever
it finds there, and `signoff.sh` records the verdict on that check's review
bead. Which names an anchor starts with is configuration, not doctrine.
`gate-ensure.sh --default` puts them there without reading the diff: it
normalizes an anchor whose set is absent or empty, taking its value from
`REFINERY_RECONCILE_CHECK_SET`.
The registry records the same value at `lifecycle/lifecycle.toml`
`[gates] check_set_default`. Who may depart from it is
[authority-map.md](authority-map.md).

`correctness` is one such review check, opaque like the rest, and it declares a
**phase** in the index: the stage transition by which it must derive green. The
four phases are ordered `pre-open < open-as-draft < ready-for-review < merge`,
each fixed by what the check consumes — a check that reads only the diff is
`pre-open`, one that needs the deployed preview is `open-as-draft`. The stage
transitions gate on the checks their phase reaches, not one shared list. An
empty `check_set` is not the opt-out at any transition: it means never
normalized, and gate-ensure stamps the default earlier in the same pass. The
index is the pack's
`review-checks.toml`, which declares every check the pack ships, with the rows
of the rig's own `review-checks.toml` at the commit being judged laid over it, so
a rig that keeps none has the pack's checks. A name no layer declares takes
`pre-open`, so it gates every transition. A declared phase outside the four is
an index error: every transition whose check_set names that check holds until
the index is fixed.

Each check is a **lane**. A lane's state is derived from the anchor's beads and
never stored on the anchor, and it is a state of the lane, never a claim about a
commit. `lane-state.sh` derives `green`, the one state every gating reader
asks; the others name what holds a lane short of it:

| State | Derives from | Merge effect |
|---|---|---|
| `reviewing` | a review bead for this lane on the anchor is open | holds |
| `validating` | a validation pass on the anchor is open | holds |
| `fixing` | a must-fix finding on this lane is open | holds |
| `green` | a closed review backs the lane (`signoff_verdict=approve`, a `reviewed_oid`, not superseded), or an operator's APPROVED GitHub review does, and no review for the lane is open | merges |
| `unreviewed` | nothing backs the lane and nothing is in flight on it | holds |

**Green survives new commits.** A push creates and closes no bead the
derivation reads, so it does not move a lane out of `green`, does not stale it,
and does not buy a review, and no pass re-gates a branch for having grown a
commit. A lane returns to `unreviewed` only when the reviews backing it are
superseded (`review-outcome.sh`, [authority-map.md](authority-map.md)): the
validator rules a fresh whole-diff review warranted, an operator ruling's
rework child is dispatched, or the ruling on a conflicted bring-current round
reopens the lane. The full lane state machine is
[specs/tk-ztapg/review-cycle-architecture.md](../specs/tk-ztapg/review-cycle-architecture.md).

`approval` is not a check and has no lane: it is a **universal merge rule**.
The landing order's evaluator merges a PR only on a standing APPROVED review
from an account that can push to the repository
([refinery-merge-cadence.md](refinery-merge-cadence.md#the-landing-order)). The
old path's readers take `review-verdict.sh`'s statement of it: a latest
APPROVED review by an account other than the city's, with a standing
CHANGES_REQUESTED from any other account a veto. An approval stands across later pushes until it is
dismissed, so it counts whatever commit it was given at. A dismissed review is
dropped before each reviewer's latest review is taken, so it neither approves
nor vetoes, and it does not hide its author's older approval. A small fix after
an approval lands on it. An outside approval is dismissed by
`bring-current-guard.sh` when the ruling on a conflicted
[bring-current round](#bringing-a-branch-current) lifts it, and by
`approval-withdraw.sh` when the validator rules a fresh whole-diff review
warranted. Each dismisses every approval an account has not had dismissed (the
guard, every one given before the round), not only its latest, because an older
approval would otherwise count again. A ruling that
lifts the approval also draws a line on the anchor, `bring_current_lifted_at`,
at the round's time, and no approval submitted at or before it counts, so a
dismissal GitHub refuses cannot land the PR and an approval given after the
round lands it. No `check_set` token arms it or opts out, and GitHub branch
protection is an extra layer, not the authority.
`lifecycle/lifecycle.toml` records the rule. **`signoff.sh` is the single
writer of check verdicts** (component-model I7): it closes the review bead with
`signoff_verdict`, the record a lane's green derives from. A verdict binds to no
commit: the reviewed oid is recorded on the review bead and named in the posted
artifact, and a lane's green does not compare it to a head.

### Operator feedback

Feedback from a person is review the branch has never been answered against.
On a PR on the pending record, each post a person makes is an ask of its own,
which the landing order files and marks 👀, and the PR's review run rules it,
reading the post at the URL its reason names. The round that rules a post
answers it where it was made (`review-run.sh post`, through `gctk pr answer`):
a reply in an inline comment's thread, which it then resolves, a comment that
links a review's message or a conversation comment where the ruling owes words,
and the city's 👍 once nothing more is owed, while a question's reply names its
gate and leaves its thread open. Once every point of a person's request for
changes is answered, the round's post dismisses that review and asks its author
to review again. What makes an item feedback is its provenance, not its author: every
review, inline comment, and conversation comment that is not the city's own
post is feedback, whoever wrote it, unless it is not for review. A comment is
not for review when its body opens with gc-toolkit's no-review mark or with a
prefix its rig declares for a third-party integration
([not-for-review.md](not-for-review.md)). A review's state is not its body: an
approval or a change request counts whatever its body carries. The city's own
post is one that `assets/scripts/pr-post.sh` marked, which is every post the
pack makes —
`signoff.sh`'s verdicts, a review run's comment
for each head and its replies to a person's posts, the sitting reminder, a demo delivery,
`pr-dispose.sh`'s closing comment. An unmarked post under the city's login
after its PR's provenance cutover, described next, is feedback like a person's,
whoever posted it. Rework hand-backs post nothing.

A PR's posts from before the city marked anything carry no mark. Each anchor
records the instant the city first read its open PR (`pr_provenance_since`),
which the one-PR update (`gctk pr refresh`) stamps in the write that saves the
first conversation it reads for a bead that lacks it, and an unmarked post under the city's login from
before that instant is still the city's own, so the notices already on a PR do
not turn into feedback all at once. A post counts from the moment it was
published: an inline comment from its review's submission, not from its draft,
so a review drafted before the instant and submitted after it is feedback whole.
Without the instant, or with a stamp that is not a UTC instant, every post under
that login is the city's own. `tools/lint-learned.d/pr-post-bypass.sh` fails any
post in the pack that does not go through the helper, and the agents' gh guard
refuses an unmarked one an agent types ([gh-origin-guard.md](gh-origin-guard.md)).

The city posts no `CHANGES_REQUESTED`: `signoff.sh` records both of its
verdicts as COMMENT reviews, and `pr-post.sh` has no change-request verb. A
codex veto is therefore a marked COMMENT review, the city's own, and raises no
batch; `signoff.sh`'s rework loop answers it. A `CHANGES_REQUESTED` under the
city's login from before the cutover is the city's own the same way. Every
other `CHANGES_REQUESTED` is feedback, including an unmarked one under the
city's login after the cutover, and the landing order takes it on the same
terms as any other feedback: its message and each of its inline comments
become an ask of their own. GitHub
refuses a change request from a PR's author, so on a PR the city opened only
another login can leave one.

The review bead carries the `mol-review` formula (attached at dispatch via
`gc sling --on`); the reviewing polecat follows its steps. The dispatch pins
`reviewed_oid=<live head>` on the review bead, naming the commit the reviewer
read, and nothing moves or clears it afterwards: `signoff.sh` refuses a
verdict that names another commit. The pin binds no lane state, and a push
that only adds commits on top (the branch growing) leaves the pin `on` the
branch and is not this check's business. What the pin still guards against is
a rewrite: `signoff.sh` asks
whether `reviewed_oid` is still an ancestor of the live head
(`git merge-base --is-ancestor`, with a GitHub compare consulted first when a
PR is open); a rebase, amend, or force-push that takes the pinned commit off
the branch answers `gone`, and **both verdicts are refused** — findings about
a diff the branch no longer carries would mint a rework child with nothing to
implement. The refusal is not a dead end an operator must clear by hand: it
closes the review bead `gc.outcome=superseded` with its pin in place, so
gate-ensure's in-flight probe stops seeing it and pours a fresh review at the
live head on its next pass. No verdict is recorded either way. A close the
store does not take exits 2, and the next claimant reviews the same departed
commit once more before its verdict meets the same refusal.

`signoff.sh` writes the commit the verdict names back to the review bead as
`reviewed_oid` before it posts anything, on both verdicts and whether or not
the PR is open: the pin, or on a review whose record carries none, the commit
the call names or else the live head. The lane state itself names no commit, so that record is
the whole of what a city verdict leaves behind: the city posts no APPROVED
GitHub review, and `lane-state.sh` derives a lane's green only against a
review bead carrying it. A store that will not take the record costs a
re-run: signoff exits 2 with nothing posted and the review left open.

Pre-open, the verdict body is read back off the same bead on the same terms.
Its notes are the only copy: a request-changes child names the bead it came
from in `source_review_bead` and has nowhere else to read its findings. So an
append that did not land also costs a re-run, rather than a backing or a
rework child standing on findings nobody can read.

`signoff.sh` closes the review bead itself, last, stamping
`signoff_verdict=<approve|request-changes>` in the same write as the close —
`lane-state.sh` reads it to tell an approving review bead from one that
recorded request-changes, and so does `doctor/check-gate-marker-provenance`. A
bead that is already closed therefore had its verdict recorded, was retired
unjudged by `review-sweep.sh`, or was closed `superseded` by the ancestry
refusal above, and either verdict against it is refused on the same terms:
nothing written.

**Merge condition.** The landing order's evaluator decides a PR's merge from
the bead's own waits, its holds, the review results recorded for the PR's head
and target, GitHub's facts and the posts the city has not taken
([refinery-merge-cadence.md](refinery-merge-cadence.md#the-landing-order)), and
the merge is pinned to the head the refinery validated. One anchor per PR is
asserted structurally by `doctor/check-one-anchor-per-pr`.

## The PR's conversation

Checks record what the machine decided. What a person says on a PR lives on
GitHub, and the city keeps two things of it. The read the one-PR update saves
on the bead that owns the PR (`pr_github_read`) holds, in its conversation
part, the accounts whose approval or request for changes stands, each post that
is feedback the city has not taken, and the review threads that wait on the
city's answer. The update is that key's one writer
([refinery-merge-cadence.md](refinery-merge-cadence.md#the-pr-watch)). The
city's own marks on the posts are its receipts: its 👀 (`EYES`) on a post it
has taken, which the landing order puts once the post's ask stands, and its 👍
(`THUMBS_UP`) on a post it owes nothing more, which a review round puts once the
post's answer is on the PR ([Operator feedback](#operator-feedback)). No key on
the bead copies GitHub's state.

| Key | Value | Meaning |
|---|---|---|
| `pr_github_read` | one JSON object | GitHub's side of the PR as the one-PR update last read it; its conversation part names the approvers, the requesters, the posts the city has not taken and the threads that wait on its answer |
| `pr_provenance_since` | `<UTC instant>` | when the city first read the open PR, stamped by the one-PR update with the first conversation it saved; an unmarked post under the city's login from before it is the city's own |

Each post the city has not taken holds the PR's merge through the landing
order's evaluator, and the merge's own read of GitHub applies the same
condition, so a post made seconds before the merge holds it though no saved
read holds it yet. The landing order takes each such post as an ask of its own,
and the PR's review run rules every open ask together. The PR-finishing rank
reads the saved read too: an anchor whose PR is open on the pending record ranks
its PR-finishing work, its review run among it, at P0 while its saved read, at
the head the store holds, names an approver and no request for changes. The
landing order settles a review run's root once it pours the run, and the
priority reconcile settles that work at the rank the function reads
([steering.md](steering.md#pr-finishing-work)).

The old path's keys, its receipts and its posture (`pr_posture`,
`pr_merge_state`, `pr_head_oid`), `pr_finishing_settled` and `pr.conversation`
among them, are registered in `lifecycle/lifecycle.toml`, which names what still
reads each, so residue on a bead reads as known.

## The status label (GitHub projection)

Where a PR stands is derived from what the city records on its bead, the read
the PR watch saved there among it. Its projection onto GitHub's pull request
list is a workflow-owned label from a mutually-exclusive `status:` group, so a person
scanning the list sees whose move each open PR is without opening it. An open PR
carries exactly one value, and setting one removes any other `status:` value.

| Label | Whose move | When |
|---|---|---|
| `status: working` | the city's, changing the PR | an unapproved PR with the city's work left on it: live work on the anchor (a rework or fix child, a validation pass, a review, a finding), a draft the landing order has yet to mark ready, or a required check still running. Also a PR the PR watch has yet to read at the head the store holds, a PR, approved or not, whose merge a conversation holds while its sitting stays for the work it sent, or a decision holds while the work its ruling sent is out, a PR, approved or not, that carries a person's post the city works: one the city has not taken, or one whose ask is open, and a PR, approved or not, whose required check failed while the city's work acts on it: a live bead anchored to it, or a wait of its bead's own that is no gate, no bead a person owes and no stay, such as the red-check ask, the review run that rules on it, a rework, or a bring-current that waits on the fix of a failure its target carries |
| `status: merging` | the city's, landing the PR | a ready PR, or an approved one with only the city's work left and no person's post it works: its required checks may still be running, a merge-in rework or other city work may be in flight, or GitHub has yet to compute its merge state |
| `status: needs-review` | a human's review | an unapproved PR with nothing in flight and nothing holding it, such as one marked ready, reworked and handed back, or left comments by a non-blocking review: only an approval is left, or the lift of a request for changes by the account that made it |
| `status: waiting-on-pr` | the move on another PR | another open PR holds this one, on its anchor's own `blocks` edges or behind a bead it waits on, such as a review ask or the tracker of a failure its target carries, whatever that PR's state, until it merges, and nothing that reads `needs-attention` stands |
| `status: needs-attention` | a person's, to clear a blocker | a blocker stands that the city will not clear on its own: an operator freeze, a rebase hold, anything a `held:` label names, a required check that failed with no work of the city's acting on it, a PR that is not open or not the one the record names, a merge state on an approved PR that nothing of the city's changes, such as a conflict or a branch behind a base that requires it current, or a failure of the city's own review machinery ([The machine axis](#the-machine-axis)). It stands exactly while one of the PR's reasons does (`prstatus.RenderReasons`, and `prstatus.Reasons` off the record), so the board always names what it needs |

Precedence when inputs overlap: `needs-attention` > `waiting-on-pr` >
`merging` > `working` > `needs-review`. It follows from the middle column. A
blocker the city will not clear holds the PR whatever else is in flight.
Another open PR holds it until that PR merges, so nothing of this PR's moves
it before then, and why that PR has not merged is that PR's concern. An
approved PR with nothing
blocking it is the city's to land, whatever work is in flight on the way. A
conversation whose sitting stays for the work it sent, or a decision a ruling
left waiting on the work it sent, holds the merge until that work closes, so a
PR it holds reads `working`, approved or not, until then, or `waiting-on-pr`
while that work is an open PR, and `needs-attention` from then until the
conversation or the decision closes. A
person's post the city works holds the merge too, from when the PR watch saves
it as one the city has not taken until the ask the take filed for it closes,
so a PR that carries one reads `working`, approved or not, until then
(`prstatus.Render`).
City work on an unapproved PR comes before the verdict it leads to, and the
verdict is what remains when neither stands. A hold that only a human can release reads
`needs-attention` with no rule of its own.

A PR on the pending record renders the evaluator's answer for its anchor, with
that precedence (`prstatus.Render`, which `gctk pr status` prints). The
evaluator decides over the store as it stands and the GitHub read the PR
watch's one-PR update saved on the bead, and reads nothing on GitHub, so the
label and the rig board give one answer. The draft flag is GitHub's, read
through the evaluator as the city's work in progress. The `held:` reasons are
the gates and the beads a person owes that the walk below names, and the
review threads the saved read finds waiting on the city's answer while no work
of the city's acts on them. Beside them stand the PR's own faults that nothing
of the city's moves, each `held: blocked`: a hold set by hand, a pending record that lacks a part or
names another PR, a PR that is not open, a merge state only a person moves, and
a required check that failed while no work of the city's acts on it and no
other open PR holds the PR, named with the head it failed at. GitHub reads a
failing required check as `BLOCKED`, so a failed check explains that merge
state, which is not named again. A failure of the city's own review machinery reads
`needs-attention` with no `held:` value
([The machine axis](#the-machine-axis)). A review run's question to a person,
its gate keyed `review-question-<key>`, is a person's hold, `held: gate`.
`gctk pr status` asks the evaluator only for a bead on the record. For any
other bead, such as one that owns no PR or one whose record a writer left half
written, it derives the status from the facts the store records alone
(`prstatus.Derive`), which hold no approval, so such a bead reads
`needs-attention`, `waiting-on-pr`, `working` or `needs-review`.

Beside the one `status:` value, a workflow-owned `held:` label names each thing
that holds an open PR which the city will not clear on its own. Each value is a
label of its own, so more than one can stand at once, and a PR nothing holds
carries none.

| Label | What holds the PR | Read from |
|---|---|---|
| `held: gate` | an open human gate holds the anchor: on the anchor itself, or behind a bead it waits on, such as a rework | `prstatus.Holding`, which follows the anchor's `blocks` edges through every blocker that is not closed and keeps the human gates it reaches, one a person has claimed included. A conversation is no human gate, so it never counts here: one that holds an open PR's merge counts under `held: blocked`, except while its sitting stays for the work it sent |
| `held: review` | review feedback the city has not answered, and nothing in flight acts on it | the review threads the evaluator finds waiting on the city's answer in the GitHub read the PR watch saved, by the rule below |
| `held: blocked` | a blocker holds the PR that no automated actor will clear | a bead a person owes the next move on that `prstatus.Holding` reaches through the anchor's open `blocks` edges, on the anchor or behind a bead it waits on, such as its rework. That bead is a decision, though not while a ruling leaves it waiting on the work it sent, with an open `blocks` edge of its own onto a bead that is no gate, is a conversation, which holds an open PR's merge until it closes, though not while its sitting stays for the work it sent, open under the sitting with an open `blocks` edge of its own (each as `person.Stays` reads it), is any other bead assigned to `human`, the operator's queue, or is any other bead that carries bd's `human` label. Live work that waits on such a bead is not the city changing the PR, so the PR reads `needs-attention` and not `working`. A human gate is not among them, because `held: gate` counts it, and neither is an open PR, which the walk reaches as a PR the anchor waits on and does not look past, so the anchor reads `waiting-on-pr`. It also names each fault of the PR's own that nothing of the city's moves: a hold set by hand, a failed required check, a merge state, a PR that is not open or a record that names another, each as `prstatus.RenderReasons` reads it |

Any `held:` label reads `status: needs-attention`, because each names something
a person has to act on, and every reason for `needs-attention` carries one but
the machine's fault ([The machine axis](#the-machine-axis)). A blocker the city
is landing, one an automated actor holds and no person owes, is no hold, and
the PR keeps its status. Another open PR the anchor waits on is no hold either:
it reads `waiting-on-pr`, with no `held:` value.

`held: review` stands on any base, approved or not, for review feedback the city
has not answered. When the PR watch reads a PR on GitHub, it saves on the
bead, beside the PR's other facts, the review threads that wait on the city's
answer. A thread waits when it is unresolved and the newest of its posts that
asks or answers is feedback (`gc_thread_awaits_answer` in `pr-post.sh`). A post
not for review neither asks nor answers, whoever posted it. Neither does a post
the city marked handled with the THUMBS_UP a review round puts on a post it
owes nothing more, which is the only answer a point declined with
no reply owed gets. Nor does a post a dismissal retired (`live_comments`, also
in `pr-post.sh`). A thread the city answered and left open, such as one
whose question waits on a human gate, does not wait on the city and is not
counted. The threads hold the PR while nothing of the city's acts on them: no
feedback waits for the city to take it, no live bead names the PR's bead as
its anchor, and no wait of the bead's own is work, such as work on the PR's
branch. A wait on another open PR is no such work, because that PR's work
answers none of this PR's threads, so the threads also hold a PR that waits on
another. A thread that waits is one of the evaluator's conditions, so it holds
the landing order's merge too, whether or not the base requires thread
resolution.

`prstatus.RenderHeld` is the rule, over the evaluator's answer and the facts
`prstatus.Read` gathers for every reader: the anchor's own row, its in-flight
set, every bead bd's listing shows that carries the anchor's `anchor_bead`, any
`task_kind`, at a live status (`prstatus.InFlightStatuses`), and the gates and
the beads a person owes that its walk reaches. `gctk pr status`, the rig board
and the landing order each hand `prstatus.Read` the one store over the ledger
(`prstatus.Over`), each over its own pass, and none of them gathers or decides
any of it.

`prstatus.Holding` is the one reader of what holds a PR through its edges, the
human gates, the beads a person owes the next move on and the open PRs it waits
on, and `prstatus.Read` gathers through it. It stops at an open PR, one whose
`merge_result` is on the pending record, so a gate or a bead a person owes
behind that PR holds that PR and not the ones that wait on it. A merge anchor
whose PR is not open is walked as any other bead, so the question the city files
on a PR that closed unmerged holds what waits on it. The `held:` labels count
the gates and the beads a person owes. The board's row asks for each gate and
each blocker of its own a person owes, and names any other bead in its needs as
where the move is. `gc-helm engage` on the PR offers each, beside every other
reason `gctk pr status --json` gives. Each
bead walks for itself, and the walks of one call share their reads: each bead is
read once, and its edges a level at a time. So a PR reads the same on the board,
which walks a rig's PRs together, as on its label and at engage, which walk it
alone. A walk is bounded, and one that passes its bound reads as a read that did
not answer, for that bead alone.

A read that does not answer changes no label. The landing order writes no
label for a PR whose derivation did not read, and when gctk is unavailable, or
the anchor, its in-flight set, its blockers or the walk from them do not read,
`pr-status-label.sh` exits 2 and leaves both families as they are. Otherwise
each writes both from one derivation: the `status:` value and a `held:` label
for each held value, with every other label under either prefix taken off. A
`held:` label comes off on the first derivation after its condition clears.

The labels come off when the PR merges or closes, where GitHub's own Merged or
Closed state takes over. The landing order takes them off a PR a live bead owns
once the PR watch saves the PR merged or closed, and the net takes them off a
PR no live bead owns, such as one whose bead closed. Neither records a clear
that does not land: the landing order's next run, or the net's next search,
finds the labels still on the PR and clears them again
([refinery-merge-cadence.md](refinery-merge-cadence.md#the-landing-order)).

An open human gate holds the anchor through its `blocks` edge onto it, read by
`bd_human_gates` in `assets/scripts/bd-lib.sh`: the bead's `blocks` edges, kept
to the gates whose await type is human. The landing order's evaluator holds
the merge on each wait of the anchor's own, a gate among them, and a gate behind
a bead the anchor waits on holds the merge through that open blocker. The
finalize gate (`finalize-gate.sh`) refuses the anchor's close while one is open
on it. The labels count each human gate `prstatus.Holding` reaches that is
not closed, one a person has claimed included.
A conversation on an open PR blocks the anchor until it closes, so while it
is open the PR reads `needs-attention` with `held: blocked`, naming the
conversation, and once it closes the labels read what they read before it
opened. A conversation whose sitting lifted the hold blocks nothing, so it
holds no label.

The labels read GitHub only through the read the PR watch saved on the
anchor, beside the city's own state: the anchor's holds, the open human gates
and the beads a person owes that its `blocks` edges reach, and its live work.
The `working`->`needs-review` flip rests on the live work, which closes as the
fix lands, so a sticky `CHANGES_REQUESTED` never traps the label in `working`
after a rework hands back.

The label is workflow state and never says a PR may merge. The draft flag is a
phase signal, not a merge signal: the refinery opens every PR as a draft, and
the landing order marks it ready once a review result has passed at the head
the refinery validated
([refinery-merge-cadence.md](refinery-merge-cadence.md#the-landing-order)).
Every call that derives one family writes the other. The landing order keeps
them by comparison for every PR the rig's live beads own: each run compares the
city's labels that the PR watch saved on the PR's bead with the ones the store
derives over the run's listing, and where they differ it writes the labels it
derived, reading the PR's labels first and changing only those that differ:
the derived labels on an open PR, and none on one that merged or closed. The
labels it writes are as old as the listing, which the run reads as it starts,
so a write lands within the run's 45 seconds and the act's 30 of the read it
derives from. A change on the store's side reaches the labels at the next run,
and a label a person changes on GitHub once the PR watch has saved it. On the
old path, `signoff.sh` re-derives them on each of the city's own verdicts,
through `assets/scripts/pr-status-label.sh`, which derives them with
`gctk pr status` and writes them in one edit.

A human gate or a blocker filed or cleared reaches the labels at the landing
order's next run, which compares every owned PR's labels with what the store
derives. Every write is
pinned to the origin, and a label is not an approval.

## The machine axis

Checks say whether one review passed. The machine axis says whether the city's
machinery is still moving the PR, or has stopped on a fault of its own, so the
board and the `status:` label tell a failed machine from a person's hold.

On the pending record nothing stores it. `prstatus` renders the evaluator's
`review` condition, and the review result its answer carries for the head and
target it judged, with the state of the PR's review runs, the roots of
`mol-pr-review` that the bead's `blocks` edges name, open or closed. A run
attached is the city's work in flight. A run that closed with no result at the
evaluator's head and target, while no run is live, reads `needs-attention` and
names the run that closed last. So does an open human gate that a run's failure
filed: `review-run-failed`, which the landing order files when the last two runs
at one head both ended without a result since that gate last closed, and
`review-loop-exhausted`, which a run files when its loop spent its attempts.
All three are the machine's fault, so none carries a `held:` value, and nothing
reads one as a person's hold or a ruling owed. Clearing either gate gets one
more run.

### `pr.machine`, on the old path

On the old review path ([Debt](#debt)), **`pr.machine`** says what the
reconcile cadence can do with the anchor as a whole on its next pass, so a
reader learns whether an anchor is moving without re-implementing the
predicates. It is declared in `lifecycle/lifecycle.toml` `[machine_axis]` and
written by `gate-ensure.sh` through `lifecycle.sh`.

| Value | Meaning |
|---|---|
| `progressing` | some automated actor will act: a declared lane is short of green, or a fix unit, rework child or validation pass is in flight |
| `settled` | every declared check derives `green`, and the cadence is done |
| `blocked` | a hold no automated actor will clear, with its cause in `pr.machine_cause` and a sentence in `pr.machine_reason`. Nothing writes it |

`gate-ensure.sh` replaces a `blocked` verdict at the same head only when an
automated actor is due to act. For the `blocker` cause it asks
`assets/scripts/blocker-holder.sh` whether an automated actor holds any of the
anchor's live blockers, because quiescence counts a rework child or validation
pass by its status alone. A verdict at a head the branch has left is replaced.

**Dated keys.** `pr.machine` carries a third component,
`<value>@<oid>@<since>`, under one write rule that `lifecycle.sh --set-dated`
owns: keep the existing instant while the value and the oid both hold, stamp the
current one when either differs. The reconcile cadence re-derives the same
verdict at the same head every few minutes, so a naive clock would restart a
three-day wait on every pass. The instant lives inside the value rather than in a
key beside it, because a timestamp that can be written when the value is not ends
up dating a state that no longer holds, with nothing in either key saying so.

## The handoff

The one boundary crossing between the work and merge workflows is a single
atomic write. There is nothing to reconstruct afterward: a session that dies
before the write leaves a claimed bead the witness patrol re-routes; one that
dies after it leaves a complete handoff the refinery picks up.

```mermaid
sequenceDiagram
  autonumber
  participant P as polecat (mol-polecat-work)
  participant G as GitHub
  participant L as ledger
  participant R as refinery (mol-refinery-patrol)
  participant W as PR watch (1m)
  participant O as landing order (1m)
  P->>G: push polecat/BEAD under the lease on the commit it read
  P->>G: git ls-remote — verify HEAD == remote
  Note over P: push refused or unverified ⇒ abort, keep the bead
  P->>L: handoff — branch, target,<br/>assignee=RIG/refinery, in ONE atomic gc bd update
  P->>P: claim-close + drain
  R->>L: find-work — nothing holds the bead, no other open bead works its branch
  R->>G: prep — merge the target in, run the rig's gate
  R->>G: mr — edit the PR's title and body, push the head under the lease,<br/>or push and open it as a draft
  R->>L: gctk pr record — pull_request_pending, blocked, assigned to nobody
  W->>G: ask whether the PR moved; read what moved
  W->>L: gctk pr refresh — save GitHub's side of the PR on the bead
  O->>L: the evaluator finds the PR ready on the saved read
  O->>G: gctk pr refresh's re-read of the PR in full, saved on the bead
  O->>G: mergePullRequest, pinned to the head the evaluator judged on that read (expectedHeadOid),<br/>under the subject the bead's title composes to at the request (commitHeadline)
  W->>L: the watch saves the PR merged, with its merge commit
  O->>L: mr_merged + close, once the merge commit is on the fetched target
```

## Rejection and rework loops

A rework child is discriminable by metadata alone. It carries
`task_kind=rework` and `anchor_bead=<anchor>`, stamped by whichever component
files it, and it resumes the anchor's own branch. Without those two keys its
metadata is the anchor's, and the title prefix is the only thing telling them
apart. A review bead carries `task_kind=review`. An anchor carries
`merge_result` and neither key. Every consumer that selects on `anchor_bead`
also narrows by `task_kind=review` or by title, so a marked child joins no
review's result set.

On the pending record a PR's review run is the one worker on its branch, so
work a loop below would send onto the branch of a PR on the record is an ask
the run takes ([Checks](#checks)), as the Rejection, Ruling and External rework
bullets say. The rework children, the verdict's rework, quiescence, the
disposal sweep and the dispatch on a lane are the old path's ([Debt](#debt)).

- **Rejection** (refinery judgment): the branch conflicts with its target, or
  the gate failed for a reason the branch caused. The refinery sends the work
  back through `refinery-requeue.sh`, with the branch kept and a
  `rejection_reason` the resumed worker starts from. A bead that records no open PR
  goes back itself: one write, guarded on the assignee and status the refinery read,
  reopens it unassigned with the reason, clearing any `merge_result` a park left,
  and `gc sling` pours `mol-polecat-work`
  on it, so it rests `poured`. It is a pour, not a route on the bead, because
  the bead is a member of its epic and bd's blocked flag cascades down
  parent-child edges, while a poured workflow's root has no parent, so a hold on
  the epic leaves the rebuild running. A bead that records an open PR
  (`pull_request_head_changed`) keeps its PR and its record, and goes back to
  the PR's review run as an ask. The requeue files the ask with the reason
  (`gctk review ask`), opening on a line that names the head the prep read, or
  takes the open ask an earlier requeue of that head filed. Only then does it
  record the PR pending again at that head (`gctk pr record`), so the landing
  order reads the bead and pours a run at that head whose repair answers the
  ask. The ask goes first because its blocks edge onto the bead is a wait the
  evaluator reads: wherever the requeue stops, no pass of the landing order
  finds the head pending, with a passed result an earlier run may have left
  there, and nothing asked of it. When the ask does not land, or the open asks
  on the branch do not read, the requeue writes nothing, and the bead stays
  with the refinery, whose next session retries it. A record refused because the
  bead changed after the refinery read it leaves the bead as it stands, with
  the ask holding its merge. A record that does not land for any other reason
  also leaves the ask holding the merge, and files a human gate keyed
  `refinery-requeue-failed` on the bead, which names the record to write by
  hand. One worker per branch: when an open rework child is already on the
  branch of a bead that records an open PR, running or parked, the reason goes
  to that child's notes and nothing else is filed.
- **Rework** (review verdict): `signoff.sh --verdict request-changes` files
  and slings exactly one rework child through `rework-child.sh`, with the
  reviewer's findings and the lane's validation pass beside it. The validator
  rules on the findings, and once the must-fix set closes it rules whether the
  lane has converged or owes a fresh whole-diff review. Convergence is judged by
  the validator, not counted in rounds
  (`specs/tk-ztapg/review-cycle-architecture.md`), so request-changes files a
  child every round and nothing in the cadence bounds them. One writer, one
  verdict: no second component writes a verdict.
- **Ruling** (operator, via converse): a ruling that reaches an open PR,
  whether given at the sign-off or on a turn that answers a gate without
  signing off (`--answer`), must say what it does to the PR
  (`converse-signoff.sh --rework`, `--no-rework` or `--retire <kind>`), and one
  that says none of them is refused. It reaches the subject when the subject
  is an open PR, and each open PR that a gate it answers releases, such as a
  member of an epic subject. The rework or the retirement acts on one PR,
  which `--pr-anchor` names when the ruling reaches more than one, and each
  other one stands. Each runs before any gate the ruling answers is resolved,
  because a gate can be what holds the merge, and in that PR's own rig, after
  the conversation records which PR it acts on (`gc.ruling_consequence`), so a
  re-run of the same ruling acts on the same PR even once it has closed. The
  record names the rework too once it is filed, and a re-run that finds that
  rework closed files no second one. A re-run whose record names no rework yet
  adopts an open one and records it, and is refused before any write while a
  closed one stands that no recorded ruling names, since the attempt that
  stopped may have filed it.
  `--retire` records the
  disposition and closes the PR through `pr-dispose.sh`, and the landing order
  closes the anchor once the PR reads closed ([Disposition](#disposition)). On
  `--rework`, `converse-rework.sh` files an ask on the anchor that carries the
  ruling, sourced by the conversation, with each check the ruling sends back
  (`--check`), and supersedes nothing, since the run triages the head its fix
  pushes. A ruling on a published PR so becomes demand the PR's review run
  answers rather than prose nobody reads. A sitting the operator rules make the change
  with them edits the branch of an open PR on the pending record itself, beside
  any review run that works it, pushes through `gctk pr push` under the lease
  and answers the PR with `--no-rework`, and the head it leaves is triaged as
  any head is. Otherwise a ruling that changes an open PR's branch files this
  ask, which the PR's review run takes.
- **Quiescence** (`gate-ensure.sh`): no review is dispatched while anything is
  acting on the anchor — a fix unit in flight (including the one answering an
  open `must-fix` finding on any lane), a validation pass in flight, or a full
  review already in flight on the lane. A `must-fix` finding no fix unit answers
  holds the merge, not the dispatch. One authority computes the set, so it
  cannot disagree with itself about whether a review was already out, and a
  review that read a mid-change diff would raise only the no-op rework the
  declination texts are full of.
  There is no dispatch ceiling: quiescence forbids the redundant round a ceiling
  would have bounded, and the runaway shapes left — a reviewer that dies after
  claim, a rework child filed with its dependency edge reversed — stop the PR
  moving rather than spin the dispatcher.
- **External rework** (the landing order): a PR that is approved, by the
  approvers its saved read names, and that GitHub reads `DIRTY`, gets one ask to
  merge its target in while nothing holds the bead and no open bead other than
  an ask names its branch, and a required check that failed for a cause a code
  change fixes gets an ask to fix it
  ([refinery-merge-cadence.md](refinery-merge-cadence.md#the-landing-order)).
  The PR's review run takes each. An unapproved PR that conflicts gets nothing:
  a bring-current costs a run's round and a CI run and goes stale whenever main
  moves, and a PR nobody approved cannot land however current its branch is. A
  hold set by hand (`merge_hold`, `rebase_hold`) or a human gate on the anchor
  files no conflict ask at all: bringing the branch current is routinely one
  horn of what a person is being asked, so an ask filed under one answers the
  question by performing it. Clearing the gate is what releases it. When a
  change that landed first deleted code the branch edits, the run's ruling on
  the conflict ask decides whether the branch still has work to do, by the
  review-ruling skill's rule for a conflict ask.
- **Disposal** (`review-sweep.sh`, cadence arm 8): a review outlives its own
  subject when the anchor closes and the branch is deleted before any verdict
  lands. There is no commit left for a verdict to name, so the arm closes
  the review with `gc.outcome=moot` and records the reason on it, and writes
  nothing to the anchor. It requires both the closed anchor and the absent
  branch, so an unfetched branch and a still-gating anchor each hold.
- **Duplicate / superseded disposal** (`bead-rehome.sh`, the one evidence-gated
  close-with-successor writer): a bead that duplicates another or was fixed
  upstream closes through `bead-rehome.sh --kind duplicate|fixed-upstream`, which
  gates its own evidence — the named successor resolves in the same store, and
  under `fixed-upstream` it is closed or shipped, AND the origin recorded no work
  (`work_outcome=no-op` or no work-product key at all), unless the origin carries
  the operator's pre-recorded PR-close disposition for that kind and successor —
  and holds on anything it cannot establish. A duplicate closes at once, whatever
  state its canonical is in, because the canonical carries the work. While the
  canonical has neither closed nor shipped, each open bead the duplicate blocks
  first gains a `blocks` edge onto it, so none goes ready before the canonical
  delivers, as under every kind whose successor carries the work (Disposition,
  below). Converse and operator dispositions use the
  same writer, and so does a polecat whose work
  bead duplicates another: that close is the one a polecat makes on its work
  bead, before it declines its run. A never-dispatched rework twin, an open
  rework child whose same-source sibling landed, holds its anchor until a person
  or a sitting closes it the same way. A first reaction never closes a bead: it
  hands a confident no-op to the validating closer (`mol-validate-close`).
- **No re-gate on head move**: a new commit stales nothing. gate-ensure
  dispatches on the lane — a declared check that is neither `green` nor in
  flight gets one review bead (stamp first, then attach `mol-review` via `gc
  sling --on`, read the pour back) — and a lane that already derives `green`
  keeps deriving it however far the branch advances. Re-review is a judgement
  the validator or an operator ruling makes, or triage's ruling on a
  bring-current round that conflicted, not a trigger a push pulls.
  gate-ensure holds dispatch rather than pouring a second review while an open
  rework child is already in flight for the lane — a `blocks`-dep bead on the
  anchor carrying a non-empty `source_review_bead` or `source_ruling_bead` (the
  review or the ruling the rework answers).

### Bringing a branch current

A branch is brought current by merging its base in, never by a rebase. Whoever
resolves a merge by hand writes what collided and what it decided in the merge
commit's message, a paragraph for each file it resolved, so
`git show --remerge-diff` shows a reviewer exactly the hunks resolved by hand
beside the account of them.

On the pending record, a conflict on a PR's branch is an ask, which the
refinery's requeue and the landing order's conflict act file and the PR's
review run takes. The run's repair merges the target into the run's worktree and pushes the
merge as a new head, which goes back through the refinery's validation before
anything merges. At each head it judges, triage reads every merge in the change
from its commit, its remerge diff and its message, and rules whether the change
is material, and a material head's withdrawal lifts the approvals that did not
see it ([Checks](#checks)). No guard holds the repair's push for its round,
since triage reads every head.

#### The bring-current guard and audit, on the old path

On the old review path ([Debt](#debt)), the shapes that bring a branch current
are a rework answering review feedback that merges the base in as it resumes,
and an anchor the refinery's prepare re-queues on a conflict. Each resumes
through `mol-polecat-work`'s resume block, which starts a round: it stamps
`bring_current_from` (the PR head the round starts from) and
`bring_current_scope` (`merge-only` when the rejection asked for nothing but the
bring-current, else `with-work`), and clears the previous round's audit.

**The worker writes the audit.** For each file git could not merge, the worker
resolves it, writes its account into the merge commit's message as above, and
records one entry with `bring-current-audit.sh add`: what collided (the two
intents), what it decided and why, what a reviewer should check, and its own
rating, `routine` (an adjacent-line collision, an
overlapping comment edit, an obvious composition) or `judgment` (an inferred
intent, a side chosen on substance, something new). An edit beyond what the
merge needed owes an entry too, and on a `merge-only` bead so does each file a
commit of the bead's own changes. A conflict the worker cannot resolve without
guessing is a question, not a guess: `bring-current-audit.sh ask` files a human gate
on the anchor carrying the entries so far and the question, the merge is
aborted, nothing is pushed, and the bead is held until a person answers.

**The guard enforces coverage and routes; it weighs no round.** At the
handoff, `bring-current-guard.sh` reads the round on any branch that carries a
review to keep current (its anchor is gating, or a PR stands on it):

- **Clean**: every commit the round adds is a merge of the base whose tree is
  git's own result. Nothing was resolved by hand; the round is recorded on the
  anchor and lands quietly.
- **Conflicted**: anything else. Each item git did not produce on its own (a
  conflicted file, an edit beyond the merge, a merge of something but the base,
  a rewritten history) must have an audit entry, or the handoff is refused and
  the worker completes the audit. A covered round is stored on the anchor as
  `bring_current_record` with the guard's evidence beside each entry (what git's
  replay of the conflict shows the resolution kept), and the triage lane is
  reopened: it is added to `bring_current_reopened` with the round's time,
  `bring_current_round_at`, and its standing review is superseded. An anchor
  whose `check_set` declares no triage lane (`correctness` alone, say) gains
  `triage` in the same write, with a note saying why, so triage rules on its
  conflicted round and the merge, which waits on every declared lane, waits
  for that ruling.
- **Conflicted, on an opt-out anchor**: the `none` and `off` opt-outs are the
  one case where the guard rules on a round itself. Only a person sets or
  widens an opt-out, so the guard leaves the `check_set` as it is, and no
  review weighs the round. Approval is the one merge rule the opt-out leaves,
  so nothing reopens and the approval given before the round is lifted, the
  lift line drawn as for triage's ruling below, with no gate. The ruling is
  stored in the record marked `by: guard`, and a re-run of the same hand-off
  carries it out again, so a lift that stopped half-way is finished.

Generated renders (linguist-generated) owe no entry. A hand-off with no
`bring_current_from` stamp that pushed nothing past the origin head it started
from is refused rather than read as clean, because nothing records where its
work began. A round whose resume stamped `bring_current_from` but not
`bring_current_scope` owes no entries: that resume step asks for no audit, and
the submit step poured with it drains on any refusal, so a refusal would only
re-offer the same hand-off. Its items are stored with the guard's evidence
alone, and the round is routed to triage like any other.

**Triage decides what reopens.** gate-ensure dispatches triage again, and its
verdict (`signoff.sh --reopen <lanes>|none --round-reason <why>
[--dismiss-approval]`) is the round's ruling, refused when absent: nothing; lanes
that run again on the merged code (any the anchor declares, and any it adds with
`--add-gates`); and whether the round made a call that is the operator's to
make. Only such a call lifts the human approval: the round changed what the PR
does, by inferring one side's intent or by choosing between two live designs,
and the ruling's reason names that call. A round that only changed how the
approved behavior is achieved reopens the lanes that can check it, and the
approval stands. `bring-current-guard.sh decide` records the ruling in the
anchor's record and supersedes each reopened lane. A ruling that lifts the
approval first draws the
lift line: the round's time is stored as `bring_current_lifted_at` and read
back, and from then on the approval rule counts no approval submitted at or
before it. Each approver is then re-requested and each standing approval given
before the round is dismissed; one submitted after the round saw the merged
code and stands. When GitHub refuses a dismissal, the line still holds the
merge, the failure is noted on the anchor, and an approval given after the
round lands the PR with nothing else to clear. A later round whose ruling keeps
the approval leaves the line where it was. A lane in `bring_current_reopened`
is backed by a GitHub approval only when the approval was submitted after
`bring_current_round_at` (`lane-state.sh`), so a standing approval neither lets
the merge skip a reopened lane nor keeps its review from being dispatched. A
round can therefore keep the approval while its lanes re-run, and only a call
that is the operator's removes it.

**Every message is composed from the stored record.** Triage's posted verdict
opens, like every review comment, with the verdict and then the one decision it
needs from the operator, or that nothing does. The round's account sits
collapsed beneath that line, rendered from the record with
`bring-current-audit.sh` the same way whether or not the approval was lifted:
what the round needed and the ruling, then each judgment entry in full (what
collided, what was decided and why, what to check) and each routine entry on
one line. An item no entry covers is listed with the guard's evidence alone.
When the ruling lifts the approval, the call it names opens the verdict and is
the note on the dismissed approval. A lifted approval files no gate: the
re-request, the dismissal note and triage's posted verdict are what a person
reads, and the board shows the approval as owed until a new one stands. A ruling the guard made itself
posts no verdict, so its dismissal note tells it as the guard's, points at no
triage comment, and names the entries itself. The one human gate a round
files is the question the worker could not resolve, rendered from its entries
so far and its question.

What no guard reaches: the refinery's own prepare merge, which aborts on any
conflict and so only ever pushes git's own result; and a merge the worker ran
by hand, outside the resume block, and pushed before submit, which the guard
reads only from the push's own start.

## Disposition

A close that is not a landing must say so from the store the bead lived in:
`assets/scripts/bead-rehome.sh` closes the bead and records its successor in
bd's own edge from it, so a sound disposition and a careless false close are
distinguishable on read. The edge is `duplicates` under `duplicate`, which
`bd show` renders as DUPLICATE OF, and `supersedes` under every other kind. It
lives in the bead's own store, and it may name a bead in another rig's store,
which bd keeps unverified: `gc bd list --json` returns such an edge and `gc bd
show` leaves it out, so `bd-lib.sh`'s `$DISPOSITION_JQ`, the one reading of a
disposition, reads the list row where the far end can be another store's. Four
kinds — `re-homed`, `folded`, `fixed-upstream`, `duplicate` — say the work
relocated, and the edge names the bead that carries it now. The fifth,
`not-needed`, says nothing carries it: the bead was not needed, and the edge
names the evidence that concluded so, typically the conversation of the
sitting that ruled, or the human gate its ruling answered. The successor is
required under every kind, because it is the whole of that distinction. The
kind's phrase and the successor ride the close as an appended note, as in
`Disposition <time>: not needed, per <successor> in <store>`, because bd's
guarded close sets no close reason; when the edge is added after an earlier
close, a `Disposition recorded` note carries them instead. The close also
records `gc.work_outcome=no-op`, the work record Gas City's close gate asks of
a plain task bead, unless the origin records a work outcome already. The read side
searches every store before concluding a close was false. Consumers: the
close paths of the `work` skill and the converse-settle skill, the mechanik's prompt,
which searches every store before it reopens a closed bead, `stand-down.sh` (a
person's ruling that work a human gate holds will not go on),
`preexisting-failure.sh` (a pre-existing-failure gate follows a closed
tracker's edge to the live bead that carries its failure, and a `not-needed`
close ends that chain), the doctor's I5 and I15, the board's subject resolver,
and any patrol judging a closed bead.

`bead-rehome.sh` proves the evidence kinds itself. Under `fixed-upstream` and
`duplicate` it re-establishes that the successor is in the same store and that
the origin recorded no work, and under `fixed-upstream` that the successor is
closed or shipped, unless the origin carries the operator's pre-recorded
PR-close disposition for that kind and successor.
Under every kind but `not-needed` it also keeps the waits on the bead in force,
because the successor carries the bead's work, and bd's ready rule follows a
`blocks` edge and never a `duplicates` or `supersedes` edge. So before such a
close, while the successor has neither closed nor shipped, each open bead the
origin blocks gains a `blocks` edge onto the successor, all in one bulk write
that bd commits whole or not at all. A `fixed-upstream` close meets this only on
a ruling that closes it before its fix has landed. The successor itself, a bead
it already blocks, and a bead a ruling has recorded a PR-close disposition on
need none: the ruled bead closes under that ruling and waits for nothing more.
A waiter that cannot take the edge refuses the close before anything is
written: one the successor already joins by another edge type, since bd keeps
one edge per pair, and every waiter of a successor in another store, where the
edge would hold nothing. A write bd refuses, for a cycle or a parent chain,
refuses the close too. A bead that comes to wait on the origin while it closes
gains its edge just after the close. Under `not-needed` nothing carries the
work, and the waits on the bead end with its close.
Under `re-homed`, `folded` and `not-needed` it applies only the checks every
kind gets: the origin is not a review bead, a step bead or a workflow root, and
no other session holds it in progress. The judgment that the bead should close
is the caller's. A hand disposition, by the mechanik, converse or the operator,
judges the bead itself. An automated caller proves its own case before it
calls, and [authority-map.md](authority-map.md) records the power in its
Close-with-successor row. Whoever judges, `bead-rehome.sh` stays the one
writer of the close and its edge. The edge goes on first and is read back, so
a reader finds the writer's close with its successor, and a second caller
finds the first one's choice on the bead, a reopened bead included, and refuses
to name another. bd keeps one edge per pair of beads and none per bead, so two
callers that read the bead before either wrote can each add one, and the caller
that finds another disposition edge beside its own takes its own back. The close
is bd's checked close, in one write bd applies only while the bead still has the
status and assignee its gates read, so a caller whose gates passed before another
actor claimed or closed the bead closes nothing and takes its edge back. `bd
duplicate` and `bd supersede` write the same two things in the same order, but
they close past an open human gate and an open child, and refuse a successor in
another store, so the pack closes through the writer instead.

A disposition ends the bead's branch, the way a merge ends a landed one
through the repository's delete-on-merge setting. Once the close has landed,
`bead-rehome.sh` hands the branch the bead names in `metadata.branch` to
`assets/scripts/branch-end.sh`, which deletes it from the git remote. The
branch stays while a live owner names it. A live owner is a bead in the rig's
store whose status is outside the `done` category and whose `metadata.branch`
or `metadata.target` is the branch: another anchor, work not yet handed off, a
convoy or a member landing on its integration branch, or a successor that
resumed the branch. The retired bead's own review scaffolding, the beads whose
`anchor_bead` names it, is not an owner. `scaffolding-sweep.sh` retires that
scaffolding, and `review-sweep.sh` closes a review only once the branch is
gone, so counting it would keep nearly every retired branch. A ledger that does
not read keeps the branch, and the default branch, `main` and `claude/*` are
never ended. Before the delete the tip is pinned. A pull request whose
`refs/pull/<n>/head` on origin equals the tip already pins it, because GitHub
keeps that ref after the branch is deleted. Otherwise an annotated
`archive/<branch>@<short-sha>` tag is pushed at the tip and read back on
origin. The delete's lease names the checked tip, so origin refuses it if the
branch moved, and a moved branch is left alone. The bead's notes record what
became of its branch: ended and what pins its tip, kept and which owner names
it, or still on the remote and the `branch-end.sh` command that ends it. The
close never depends on any of it: a branch that cannot be ended leaves the
disposition standing.

A subject whose PR is still in flight is disposed by **retiring** it, on the
operator's ruling in a sitting to close it: the PR is closed and the anchor is
routed through this same disposition close as superseded, in one
act. The PR is closed rather than left open, so nothing is unlanded, and the
anchor is disposed rather than bare-closed, so `check-closed-implies-landed`
exempts it the way it exempts any disposal. A bare close of a subject whose
`merge_result` says its work did not land remains the violation
`check-closed-implies-landed` reports, with the repairs it names; retiring is
the sanctioned path, not an exception to the invariant.

An anchor whose PR is still open cannot take that close directly: closing it
while its PR is open on the pending record would strand a PR the landing order
still watches. So a deliberate supersede/not-planned PR close records the SAME
disposition as INTENT on the still-open anchor — `assets/scripts/pr-dispose.sh`
stamps `gc.pr_close_disposition_kind`, `gc.pr_close_disposition_successor`, and
an optional `_store` naming the intended `bead-rehome.sh` invocation — and
closes the PR. The landing order consummates the marker, so `bead-rehome.sh`
stays the sole writer of the disposition edge and the disposition reaches the
same terminal state through the same verb. A PR closed with no recorded
disposition leaves its anchor at `pull_request_closed_unmerged`, behind that
exception's human gate. The landing order requests no merge of a PR whose
anchor carries the marker. `pr-dispose.sh` reads the anchor and stamps the
marker under the store's record lock, which a run's act holds from its read of
a record to its last write of it, so a merge an act requests comes before the
marker, never after it. The landing order reads such an anchor's record
whatever its own `pr_reconcile_pending`, so a changed head it had handed to the
refinery is read too, while the anchor is assigned to nobody or to the
refinery. Once the saved read shows the PR CLOSED and no review run is
attached to the anchor, it closes the asks and the approval withdrawals still
open on the anchor, which nothing takes once the PR is closed, and then, with
the record lock free, runs `bead-rehome.sh` as the refinery. It names the
status and assignee it read the anchor under and the
ruling it read there, so `bead-rehome.sh` closes the anchor only while its own
read under the lock still finds them, and an assignment or a second ruling
that lands once the lock is free leaves the anchor to the next run, which reads it
again. A close `bead-rehome.sh` holds, such as one the ruling's open
conversation holds, is tried again by the next run, with no gate filed. A
close it refuses until a person acts, such as one a bead that waits on the
anchor refuses while the successor is in another store, is put to a person.
The run files one human gate under `pr-dispose-failed.<num>` that names the
refusal, and every later run tries the close again and names that key to
`bead-rehome.sh`, which withdraws the gate just before the close once nothing
refuses it. When a later run's close is refused for a different obstruction
than the one the gate names, the run rewrites the description of each such
gate no person is assigned to name the new one. A
changed head the refinery is already validating can reach the refinery's
publication before that close, and the publication finds the PR closed and
parks the anchor behind `refinery-invalid-existing-pr`, which a stand-down
under that key answers.

That drop reaches only the parked, branch-carrying children. The rest of the
machine review scaffolding is a fix unit, the finding beads and the validation
pass. Each holds a `blocks` edge on the anchor, and a fix unit also blocks every
must-fix finding it answers, so an open one refuses the anchor's close the same
way. `scaffolding-sweep.sh` retires it: the cadence runs it as arm 9 over every
disposed anchor, and a close the scaffolding refuses is tried again by the
landing order's next run. It closes every
`task_kind=validation|finding|rework` bead whose `anchor_bead` names a disposed,
non-merged anchor (its disposition edge or `gc.pr_close_disposition_kind`
present) as `gc.outcome=moot`, reworks before the findings they block, so no
close is refused by a blocker still open in the same pass. A bead an operator
froze (`rebase_hold`) is left standing, like a frozen child.

A finding is mooted only when it objects to the disposed diff: a machine-lane
finding, a human finding whose locus names no file, or a human comment on a
line the PR added or removed. A human comment on a line the PR left unchanged
can cite code the target branch already carries, and the disposal does not
answer it, so that finding is carried forward instead. A bug bead takes its
objection, with no `anchor_bead`, so it reaches a first reaction like any
discovered work, and the finding closes through `bead-rehome.sh` pointed at it.
When a finding's comment line does not read, the sweep leaves the finding open
for its next pass, so the anchor does not close before the finding is judged.
The sweep never touches `task_kind=review` (`review-sweep.sh`'s) or the human
side, a human gate or a conversation: a disposed PR does not moot the
human conversation about why it closed, and `finalize-gate.sh` holds the
anchor's own close while a human gate on it is open. Clearing the machine side
is what lets that close land once the human side is done.

## Debt

Each entry is a place where what runs falls short of the review run this page
describes, why a reader must know it, and the work that retires it.

- **The old review path's code still runs.** It checks a PR by review beads
  that the reconcile cadence sends out, `signoff.sh` records each verdict and
  files its findings, and a validation pass rules them for a rework child to
  fix. Its readers enumerate only `pre_open_gate` and `pull_request` anchors,
  which no bead carries, so it finds no work. The lanes and `check_set`
  ([The old path's checks](#the-old-paths-checks)), the `pr.machine` verdict
  ([`pr.machine`, on the old path](#prmachine-on-the-old-path)) and the
  bring-current guard and audit
  ([on the old path](#the-bring-current-guard-and-audit-on-the-old-path)) are
  that path's. Its retirement (tk-1tfzr71.122) deletes it, and these accounts.
