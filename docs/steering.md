---
name: Steering — how the operator steers the city's work
description: How the operator steers the city's work, deciding which work runs and when. It states the intake rule for which beads may be routed or armed to a work pool, Gas City's hold:mayor label that holds every other bead and the writers that set it, the emergency check, the queue the po's backlog refinement works (every bead carrying hold:mayor in any spelling), how a bead in it is placed, and how an idea is set aside, leaves the queue and comes back. It states the park, an ordinary blocker on a bead that holds work under the bead that has not started while work in flight finishes, with the moves that make and release a park and what a park holds and leaves running. It states priority flow: a bead's priority is the priority of the bead it follows plus its own shift, the move that sets either, settle, where PR-finishing work ranks and why it never has a parent, the pass that catches raw writes, and the lock the three share. Read it before writing anything that files, routes or arms new work or PR-finishing work, before parking or releasing work, before writing a bead's priority, or before changing a reader that must see a park.
---

# Steering

The operator steers the city's capacity by deciding which work runs, and when.
New work reaches a work pool once the operator has placed it, and not on its
own. An epic is an ordinary bead, and each move acts on a bead and everything
under it, with no logic for epics alone. A Delivery, the level an epic may land
through ([epics.md](epics.md#deliveries-and-epic-checkpoints)), is an epic under an
epic, so what this page says of an epic holds for it. A park holds work under a
bead that has not started and leaves work already in flight running. Which work it holds,
and which it does not, is [below](#what-a-park-holds). A priority decides the
order work queues in, and work under a bead follows the bead's priority, moved
sooner or later by a shift of its own ([Priority](#priority)).

## Scope

**Mandate.** Which beads may enter a work pool and what holds the rest: the
intake rule, the `hold:mayor` label that holds the rest and the writers that
set it, the emergency check, the queue the po's backlog refinement works, and
how a bead is placed or set aside. How
the operator decides when work runs: the steering moves, the state each move
writes, what that state holds and what it leaves running, and how each move is
released. The order work queues in: how a bead's priority is derived, where it
is written, and the writers that keep it there, the landing order's settle of
a review run among them.

**Boundaries.** The design that decides how work is steered by epic, with the
alternatives it rejected and the units that build it, is
[specs/tk-rl8gz4b.2/steer-by-epic.md](../specs/tk-rl8gz4b.2/steer-by-epic.md);
this page states what runs. What an epic or a Delivery is, what it carries, and
when it closes, is [epics.md](epics.md). How a pool claims routed work, and how bd's
blocked flag cascades and a pool reads it, is
[gascity/routing-model.md](gascity/routing-model.md). The hold, the demand and
the shape law a park follows are invariant I1 in
[component-model.md](component-model.md#i1-in-full-the-hold-the-demand-and-the-shape-law).
The first reaction's method is `agents/proactive/prompt.template.md`, and who
may route, arm or hold a bead, or make each steering move, is
[authority-map.md](authority-map.md).

## The intake rule

A bead may be routed or armed to a work pool only when one of these holds:

- it is a member of an epic, or of a Delivery under one, which means it has a
  parent-child parent;
- it is PR-finishing work of an anchor, which means it carries `anchor_bead`;
- it is the tracker of a failure already red on a base branch, which means it
  carries `failure_key`. A gate files one when it reproduces a failure on the
  base, the `actions-track` order files one when a workflow that a push to a
  rig's default branch started fails there, and `gctk failure file` arms each
  tracker it files for its rig's polecat pool in the create, so a failure on
  main goes to be fixed with no placement, a route the operator directed
  ([gas-city-search.md](../specs/tk-jmxx0vm/gas-city-search.md#the-need));
- it is an emergency, a red main or a broken gate, checked rather than asserted;
- the operator routed it, through a sitting, a hand sling or an Accept;
- it is the seed audit's re-audit, the one bead `seed-audit-reaudit.sh` slings
  to re-render the default branch's `generated/seed-audit` once the merge gate
  finds files there that the `gc` binary moved, a route the operator made
  standing ([refinery-merge-cadence.md](refinery-merge-cadence.md)), or once
  the landing order finds files stale there after a landing, the re-render
  after landing the operator approved in the merge design's call 1
  ([design.md](../specs/tk-1tfzr71.66/design.md#what-the-operator-approves));
- it is an epic's evaluation, the task the `epic-evaluation` order files for an
  epic whose next move is the operator's ruling and slings to its rig's polecat
  pool (`gctk epic evaluate --help`), a route the operator made standing by
  approving call 1 of the evaluation's design, "A schedule starts each
  evaluation, not a person"
  ([epics-evaluated-before-review.md](../specs/tk-wmwcdlc.4/epics-evaluated-before-review.md#what-approving-this-does)).

Every other bead waits for placement. A bead held this way is open and
unassigned, carries Gas City's `hold:mayor` label, and has no route and no arm.
Gas City keeps a bead carrying the label out of its default work query, the
hook, pool demand and the route-restore sweeps, so no pool is offered it. The
label names Gas City's default coordinator, and no code branches on who that
is. In this pack each rig's po works it. The city's mayor seat, whose name the
label carries, takes none of it.

A held bead carries no route. Gas City's hold conventions say a pack that parks
finished work on a hold usually clears its route, because the next actor is not
the pool that worked it, and intake holds new work with no route the same way.
Gas City's `hold-label-routed-to` doctor check wants the route to equal the
label's value, and Gas City's issue 6069 reports that check as a bug. So it
warns on every held bead. The doctor order never runs its fix, and
`doctor/accepted.toml` accepts the warning, so the city page folds it.

## The writers that hold new work

Each writer that files or disposes new work follows the rule.

- **The first reaction** (`gctk reaction dispose`). It reacts to every patrol
  finding, every operator capture and every bead filed into the queue, because
  its card is the triage that backlog refinement reads. Its actionable exit
  routes a member, PR-finishing work, a failure's tracker or a confirmed
  emergency. It releases any other bead with no route, then holds it through
  the write `gctk bead hold-for-placement` makes (`hold.Write` in
  `services/gctk/hold`), the label with a note that says why. The blocked
  exit's `--then-route` arms a dispatch only for a bead the rule admits. Any
  other bead it holds, and arms nothing, while its wait still lands as a
  `blocks` edge. A bead that arrived held keeps its hold, since its placement
  is the sitting's: the actionable exit routes it, and the blocked exit arms
  it, only as a confirmed emergency, and neither writes a hold over the
  filer's. The close exit keeps its validating closer, because a close shrinks
  the queue, whether it slings the closer now or arms it for when the bead that
  ends its job lands (`--waiting-on`). Work that is a named agent's own
  (`--assign`, `--then-assign`) is not pool work, so the rule does not read it.
  Neither flag may name the po, which takes no work by assignment.
- **The tracker writer** (`gctk failure file`) files each failure's tracker
  with no hold and armed in its create for the `default_sling_target` of its
  rig, so the deferred-dispatch order sends it on that agent's default formula.
  A bead it finds already tracking the failure it neither files nor arms, so a
  failure is sent once.
- **The witness** files mail about a pack defect as a bug carrying `hold:mayor`
  from its create and routed to no pool (`agents/witness/prompt.template.md`).
- **The feedback distiller** files each prompt-update and engineering bead
  carrying `hold:mayor` from its create and routed to no pool
  (`formulas/mol-feedback-distiller.toml`, the file-and-dispatch step). The
  operator still reviews each one at its PR once a polecat builds it.
- **The store-only exit** of `mol-polecat-work`
  (`assets/scripts/store-only-exit.sh`). When the run's record finishes its work
  bead, it arms the bead's validating closer, whether or not the rule admits
  the bead. Like the first reaction's close exit, it keeps that closer because
  a close shrinks the queue.
- **The wait** (`gctk bead wait`, the waits skill). A bead that waits on the
  landing that ends its job is armed to its validating closer for when the bead
  it waits on closes, whether or not the rule admits it, because a close
  shrinks the queue. A bead set to start by itself once its wait lands is armed
  only when the rule admits it, and a bead the rule does not admit is held for
  placement instead.
- **The po**, in a sitting and only once the operator agrees, holds a bead with
  the Hold lever of its prompt (`agents/po/prompt.template.md`).
- **The epic evaluation** (`gctk epic evaluate`, which the `epic-evaluation`
  order runs in each rig) files each evaluation with no hold and slings it to
  its rig's polecat pool, the route the intake rule admits for it, and files
  nothing else.

The witness, the distiller and the first reaction's blocked exit, for a blocker
it files (`--blocker`), write the label in the create, which is the bead's own
record of it. A bead that exists is held through `gctk bead
hold-for-placement`, which the po's lever runs, and through its write, which the
first reaction's exit makes: the label added with `--add-label`, in the update
whose note says why. bd removes no label an update does not name
(`ApplyLabelPatch` in `internal/storage/issueops/aggregate.go`,
gastownhall/beads), so a hold another writer put on the bead, such as
`hold:external`, stays beside `hold:mayor`. Gas City's hold conventions set a
hold with `set-state`, whose event bead records the reason, but set-state swaps
the first `hold:` label the bead carries, in label order, for the one it sets
(`findStateLabel` in `cmd/bd/state.go`), so it would remove that hold.

A bead that exists can carry an arm from an earlier dispatch, a route or an
assignee, and each would still send it once its hold is lifted. The verb removes
them in the hold's own write, under the bead's dispatch lock, and refuses a bead
it cannot hold without undoing work or a wait, such as one armed for its
validating closer (`gctk bead hold-for-placement --help`). The first reaction's
release removes them before its exit writes the hold. The held bead then
carries nothing that sends it, and its placement decides how it is sent
([Placing a bead](#placing-a-bead)).

A first reaction cut off part way through its exit is finished by its run's
next worker (`Check` and `Dispose` in `services/gctk/reaction`).

## The emergency check

The first reaction claims an emergency with `--emergency <check>`, on the
actionable exit or on the blocked exit with `--then-route`. The claim names the
check on main whose failure the bead is about: a check run's name or a commit
status's context. It is checked against the head of the default branch of the
subject's repository, read from GitHub through the rig checkout's origin. A
check run by that name that concluded `failure`, `timed_out` or
`startup_failure`, or a commit status with that context of `failure` or
`error`, confirms it. A run still going, or one cancelled by a newer push, does
not. Another check failing on main confirms nothing, so a flaky or unrelated red
check cannot carry a routine bead past placement at P0. Every check run and
commit status on the head is read, across all their pages. Each GitHub read is
bounded in time, and a read that does not answer confirms nothing.

A confirmed emergency is written P0, and once that write exits 0 the bead is
routed or armed. A claim the check does not confirm, including one the
check cannot run, is held for placement like any other bead, and the note it
leaves on the bead says what the check found, naming any other check that fails
there. A broken gate counts when it shows as a failing check on main. A latent
hazard, a doctor finding marked blocking, or a failure on one PR's branch does
not.

## The queue the po works

The placement sitting is the po's backlog refinement. Each rig has its own po,
the operator's prioritization partner for that rig's work, and the operator
opens a rig's po from the People page of Engage's form or with `gc-helm po
--rig <rig>` ([human-engagement.md](human-engagement.md#a-po-sitting)).
The two work that rig's queue together: every bead in the rig's store that
carries `hold:mayor` in a spelling Gas City reads as the hold, trimmed and in
any case. A bead the po has set aside is out of the queue until it comes back
([Placing a bead](#placing-a-bead)). Its status is bd's `deferred`.

A read of the queue writes nothing. It reads the label trimmed and in any case,
which `--label hold:mayor` does not. It reads the status from bd's listing,
`gc bd list`, because Gas City's `gc beads list` reads a bead set aside with no
date as open. The label and bd's status alone decide whether a bead is in the
queue. No reader infers it from the bead's other fields. The po's read is in
its prompt.

Each bead filed into the queue takes a first reaction, whether or not it waits
on another bead (`gctk reaction sweep --help`), so an arrival comes to the
sitting with a card on it, and a headline shows that a first reaction or a
sitting has concluded on a bead. A bead filed with no mark sits in no queue
and takes no reaction: `gctk reaction unmarked --rig <rig>` lists those that
nothing else claims, and the sitting holds each one the operator agrees is new
work. The next sweep reacts to a bead held that way unless it carries a
headline, because the headline is its read, so the sitting brings that headline
with the bead instead.

A set-aside bead is out of every reader that would act on it. Its hold keeps
it from every pool and hook, and its status from a first reaction, which
takes only an open bead (`rowRefusal` in `services/gctk/reaction/refusal.go`).
bd's ready set leaves out a deferred bead as well. The board's Unprioritized
page leaves it out (`queue.SetAside`), so no page shows it.

A rig's queue, with the beads its po has set aside, is all its po receives.
`doctor/check-po-queue-only` reports anything else that reaches a po: a bead
that no hold holds and that is routed or assigned to the po, unread mail to the
po, and a held bead that is not new work or that an arm, an assignee or a live
run already sends (I16 in
[component-model.md](component-model.md#3-invariants)).

`has_dispatch_hold`, in `assets/scripts/dispatch-path.sh`, is the one test of a
hold for the pack's shell readers, which test rows they have already read. It
reads either of Gas City's hold labels, `hold:mayor` and `hold:external`, each
trimmed and in any case, as Gas City's own `HasDispatchHold` does. Its readers:

- `doctor/check-blocked-work-armed` owes a held bead no arm, because its dispatch
  is the route it gets once the sitting places it;
- `doctor/check-po-queue-only` takes a bead routed or assigned to the po as
  reaching it only when no hold holds it, because Gas City serves a held bead
  to no seat;
- the proactive sweep reads `hold:mayor` as the mark that files a bead into
  the queue for a first reaction, and `hold:external` as a hold for an actor
  outside the store, whose next move it is (`rowRefusal` in
  `services/gctk/reaction/refusal.go`);
- the deferred-dispatch pass slings no armed bead while it is held, because a
  sling reads no hold, and its dry run (`gctk bead start-armed --dry-run`)
  names the label that holds the arm;
- `gctk bead place` refuses a bead that `hold:external` also holds, because a
  placement lifts only `hold:mayor`.

## Placing a bead

The sitting reads the queue by outcome before it rules on any bead. It groups
the beads that serve one outcome and names, for each group, the open epic whose
hypothesis covers it. Then it does one of these things with each bead, so that
the work it rules on leaves the queue placed, waiting on what releases it, or
closed. The po applies each once the operator agrees to it, and the operator
can apply one directly. A placement made while a first reaction is queued for
the bead or reading it goes through as one made with none, so the bead is
placed without the reaction's card. The reaction leaves the placement as it is
(`Check` and `Dispose` in `services/gctk/reaction`).

- **Place it under an epic.** Its parent is the epic's open Delivery whose aim
  covers it, which `gc bd list --parent <epic> -t epic --limit 0` lists, and
  otherwise the epic itself ([epics.md](epics.md#deliveries-and-epic-checkpoints)):
  `gctk bead place <bead> --under <delivery-or-epic>`. A park on the Delivery
  or the epic holds it from then on, through bd's parent-child cascade. The
  epic can be one the sitting graduates from a theme, a group of beads whose
  outcome no open epic's hypothesis covers. The po proposes an epic for that
  outcome. On the operator's agreement, the po files it
  ([epics.md](epics.md#the-contract-an-epic-carries)). When the ruling says its
  push waits, the po parks it. Only then does the po place the beads under it.
  A placement sends at once a bead that nothing holds.
- **Place it on its own**, with no parent, at its own priority:
  `gctk bead place <bead> --standalone`. It is for an emergency that cannot
  wait for an epic, such as the host going down. It is also for work the
  operator names to run on its own.
- **Make it wait on a bead**, when it cannot start until another bead lands. It
  also waits when that bead's landing may end its job. `gctk bead wait` (the
  waits skill) makes the wait. Work that goes on once that bead lands waits for
  placement as well and is then placed. `place` arms it while the wait holds
  it. Work whose job may end there is armed to its validating closer, and its
  hold is lifted. The closer checks it once that bead closes.
  A bead can also wait on the operator, when it cannot go until they answer or
  act. Such a bead was ruled on already. It waits on a human gate that says
  what they owe, which the waits skill files too. It is then placed as any
  other bead. `place` arms it while the gate holds it and lifts its hold, so
  it leaves the queue for the operator's board. It starts once the operator
  clears the gate.
- **Close it**, when the work is not wanted. Work that waits on nothing closes
  too, when each of these holds:
  - it is not worth an epic's time;
  - something would file it again if it mattered, such as the check, the
    patrol or the failing run that found a defect, run again.

  The po names what would file it again. Work closed that way is filed again
  when it bites. Nothing reads the label on a closed bead. Work is not closed
  for want of a release when both of these hold:
  - it serves the rig's goals;
  - nothing would file it again, as for an idea or a defect a person reported
    by hand.

  Such work is set aside when each condition the next bullet lists holds.
- **Set it aside**, when each of these holds:
  - it serves the rig's goals;
  - it waits on nothing;
  - no open epic covers it;
  - its group is no theme worth a push now;
  - nothing would file it again.

  The po names the question that would decide it: what would make it worth
  doing, and what we would look at to know. bd's deferral, `gc bd defer`, sets
  the bead's status to `deferred` and appends a reason that gives the question
  to its notes, with the words the `backlog-refinement` skill gives. The hold
  stays, so the bead is unplaced and the po's when it comes back. It comes back
  one of two ways:
  - On a date, given with `--until` only when the date means something, such
    as a result due by then. Once the date passes, bd's own wake returns the
    bead to open, so it is in the queue again with its question in its notes.
    The next sitting proposes for it again.
  - Otherwise at the po's next portfolio sync. The sync opens with how many
    beads are set aside and the age of the oldest. It reads each at a line, its
    title and its question, and brings the operator only those it would now
    place or close. `gctk bead place` places one as it places any held bead.

```
gctk bead place <bead-id> --under <parent> [--shift <±n>] [--route <rig>/<pool>] [--on <formula>]
gctk bead place <bead-id> --standalone [--route <rig>/<pool>] [--on <formula>]
```

A sling reads no hold, and no write of Gas City's both sends a bead and lifts
its hold, so `place` runs the writes in one order, each taking its exit:

1. It refuses what it does not place, with nothing written (`Places.Place` in
   `services/gctk/place`). It holds the bead's acceptance lock
   (`recommendation.LockBead`) from this read to its last write. While
   anything else holds it, `place` writes nothing, and is run again once that
   one finishes.
2. It clears any route, since the `--fix` of Gas City's `hold-label-routed-to`
   check writes one and `gctk bead arm` refuses a routed bead. With
   `--under` it removes a relates-to link between the bead and the parent,
   which bd refuses beside a parent edge, sets the parent, and moves `--shift`
   through `queue-priority.sh move`.
3. It settles the bead's priority, because a pour copies it once
   ([Settle](#settle)).
4. It dispatches the bead to `--route`, or else to the polecat pool of the
   bead's rig, on `--on`, or else on that pool's default formula. While a
   blocker holds the bead or a parent above it, such as a park, it arms the
   dispatch (`gctk bead arm`), so the run starts once nothing holds
   the bead. Otherwise it slings.
5. It lifts the hold, with a note saying where the bead went, in one write
   that removes each label spelling the hold, one `--remove-label` each:
   `gc bd update <bead> --remove-label hold:mayor --append-notes "Placed ..."`.

The dispatch comes before the lift, so a dispatch that fails leaves the bead
held, in the queue. A run cut off between the two goes on with the hold still
on its bead, and the next `place` finishes the lift. Running `place` again
after a stop at any write finishes the placement without a second run: it
dispatches nothing once an assignee, a `merge_result`, a live run other than a
first reaction's or an arm shows a dispatch, and `gc sling` refuses a second
live run of one formula at one bead. That holds while the run is live, or once
it has claimed, landed or closed the bead, as the hand-off of `mol-polecat-work`
does before its run ends. A run that ends with none of those, such as one of a
formula that only reads its bead, leaves nothing `place` reads as the dispatch,
so a stop at the lift names the lift by hand, which dispatches nothing, rather
than a re-run.

A hold also lifts these ways:

- `gctk bead takeaway --release` with `--route` or `--assign` lifts it in
  the release write, ahead of the sling or beside the assignee, and
  `gctk bead accept` lifts it from a bead whose yes carries it on
  (`carries_on` in its dry run), because that yes is the operator's placement
  of the bead, and Gas City serves no bead a hold label holds, assigned or
  not.
- `gctk reaction dispose` lifts it from a bead that arrived held when its exit
  sends the bead on, to the named agent whose work it is, a confirmed
  emergency's pool or its validating closer, because Gas City serves a held
  bead to no hook and fires no arm on one.
- `gctk bead wait` lifts it from a bead it has checked and closed once other
  work lands, because deferred dispatch fires the validating closer's arm only
  once the hold lifts.
- `converse-signoff.sh` lifts it from a subject the operator's ruling leaves
  waiting on work, once it has armed the subject's validating closer, because
  the ruling places the subject and deferred dispatch fires a held bead's arm
  only once its hold lifts. It removes every spelling in one write, before it
  answers any gate.
- By hand, `gc bd update <bead> --remove-label hold:mayor` lifts it, with one
  `--remove-label` for each other spelling of the label that
  `gc bd label list <bead>` shows, such as `Hold:Mayor`, because Gas City reads
  the label in any case and bd removes a label only by its exact text. A bead
  lifted with nothing else written carries no mark, so the proactive sweep
  passes over it, `gctk reaction unmarked` lists it for the next sitting, and
  the board lists it under Not scheduled until then. A bead a first reaction or
  a sitting has read keeps its headline, so it takes another reaction only when
  someone asks for one.
- A close leaves the label on a closed bead, which nothing reads.

`gc bd set-state` cannot lift a hold, because it refuses an empty value. A bead
slung by hand while it is held runs with its label on, and `place` finishes
it.

## A park

A park is an ordinary blocker: a `blocks` edge from the parked bead onto an open
bead in the same store. bd marks a bead blocked when it, or any of its
parent-child ancestors, has an open blocker, and `bd ready` leaves a blocked
bead out. So a park on an epic takes the epic and every member under it out of
`bd ready`. What a park holds needs no reader to tell it from any other
blocker. The rig board tells a park apart only to leave parked work out of what
Needs you counts ([below](#what-reads-a-park-as-a-fault)).

Across a rig's epics, a park separates whether the rig works on an epic from
where the epic ranks. An epic nothing parks is one the rig works on now, and
every other epic is parked, with what releases it. Priority ranks the epics
within each group. How many epics the rig works on is the operator's choice as
they prioritize, never a count. The rig's po brings these parks and priorities
to the operator in its portfolio sync
([human-engagement.md](human-engagement.md#a-po-sitting)).

### Parking a bead

```
gctk bead park <bead-id> "<text>" [--body "<detail>"]
gctk bead park <bead-id> --waiting-on <bead-id>
```

The text form files a gate of its own and makes the bead wait on it. The gate is
`issue_type=gate`, titled with the text, which says why the bead is parked and
what releases it. The text is required. It is one line of at most 140
characters, refused over the cap rather than cut, the rule a takeaway headline
follows. `--body` is the gate's description. The gate carries no await type and
no hold marker: it is a plain blocker that pauses the bead, not a human gate,
and no sweep closes it. It is filed
in the bead's own store, because bd resolves an edge only within one store, and
it is born with the bead's edge in one write. Who parked the bead, and when, are
the gate's creator and creation time. Re-running the text form with the same
text files no second gate. A `--body` on the re-run becomes that gate's
description, which is how the detail of a park is corrected.

`--waiting-on` parks the bead behind a bead that already exists and files no
gate. Naming another park's gate parks one more bead for the same reason.
Naming a task parks the bead until the task closes, and naming a human gate
parks it until a person clears the gate. A park takes one form or the other,
never both.

Either form fails when bd refuses the write that makes the edge, and otherwise
prints what the park holds and what it leaves running.

`park` refuses:

- a bead in flight, because its own edge would hold its merge and its close
  (next section), and for the same reason a bead that a live run on a formula
  whose load-context does not read the park works, which the park does not
  hold ([What a park holds](#what-a-park-holds));
- a closed bead to park, a closed or pinned bead to wait on, a bead in another
  store to wait on, and one of the bead's own parts to wait on, since each edge
  would hold nothing or bd refuses it. The store counts a pinned blocker as
  none.

### In flight

A bead is in flight once work on it has started, which any of these shows:

- someone has claimed it, so its status is `in_progress` or `hooked`, bd's
  claim statuses;
- it carries `branch`, `merge_result` or `rejection_reason`;
- a workflow poured for it has passed load-context, or its formula has no
  load-context step. A pour sets its own root `in_progress` and never claims the
  bead it was poured for, so the bead's status does not show that run.

A live first reaction (`mol-first-reaction`) puts no bead in flight, though its
formula has no load-context step, because it triages the bead and works none of
it.

A park leaves work in flight running:

- A claimed bead stays with whoever claimed it. `bd ready` never offers a
  claimed bead, so the cascade, which works by keeping beads out of `bd ready`,
  changes nothing for it.
- A poured workflow is out of the cascade's reach. Its root has no parent, and
  its steps hang off the root by `tracks` edges, which bd does not cascade.
- PR-finishing work carries `anchor_bead` and a `blocks` edge to its anchor,
  never a parent edge.
- An anchor under a parked epic still merges and closes. An anchor carries
  `merge_result`, so it is in flight, and work in flight is held only by its own
  waits ([gctk-architecture.md](gctk-architecture.md#the-bead-holds-contract)).
  The landing order's evaluator therefore never holds the anchor's merge on an
  ancestor's wait. bd refuses a close only for open children or a live direct
  blocker.

That is why `park` refuses a bead in flight. The bead's own edge would be a live
direct blocker, so the evaluator would hold its merge and bd would refuse its
close.
Parking its parent instead holds the rest of the parent's work and leaves the PR
landing.

A park leaves a rejected handoff running too. When the refinery sends a
handed-off bead back, `refinery-requeue.sh` records the `rejection_reason` on it
and dispatches the rebuild through `gc sling` as a fresh `mol-polecat-work`
pour. A bead that records an open PR (`pull_request_head_changed`) keeps what it
carries, and the reason goes to the PR's review run as an ask, which the landing
order pours a run for. The cascade does not reach a poured workflow, and the
rejected bead is in flight, so load-context holds it only by its own waits and
the rebuild runs. When that sling does not pour, the arm the requeue leaves on
the bead sends it. Deferred dispatch slings it once bd reports the bead ready,
which a park on its epic delays until the park lifts, because bd's readiness
holds a bead on its ancestors' waits whether or not its work has started.

### What a park holds

A park holds this work that has not started, in the bead and under it:

- the bead itself and every pool-routed member, because the pool offers only
  what `bd ready` returns;
- a member placed under the bead later, through the same cascade;
- an armed member, because deferred dispatch slings an armed bead only once
  bd reports it ready, and a wait on any of its ancestors keeps it from bd's
  ready set;
- a sling of the parked bead or a member onto a formula whose load-context
  reads what holds its bead, a step the formula marks `work_gate`
  (`lifecycle/lifecycle.toml`), made by hand or poured before the park, until
  its run passes load-context. `gc sling --on`
  pours without reading any edge, so the run starts, and load-context's gate
  then asks `gctk bead holds`. It refuses a bead the answer holds, cancels the
  run and arms a re-dispatch that fires once nothing holds the bead. `park`
  names the poured workflows still at load-context.

A park does not hold a run of any other formula, even one still at
load-context, because no other formula's load-context reads what holds its
bead. Such a run goes on through the park, as work in flight does.

An armed member in flight waits too, such as a rejected handoff armed for a
retry. Deferred dispatch sends what the pool would serve, and bd's readiness
holds a bead in flight under a parked epic as it holds one not yet started, so
the retry waits for the park to lift. That is the one place a park holds work in
flight: work already running keeps running.

### Releasing a park

Unparking closes the gate (`gc bd close <gate>`), which releases every bead that
waits on it, as closing any blocker does. To release one bead from a gate that
holds several, remove that bead's edge (`gc bd dep remove <bead> <gate>`). The
operator closes a park gate once it holds nothing. A released bead returns to
`bd ready` on the next read, so the pool offers it again if it is routed, and
its arm fires if it is armed and no other blocker holds it or any of its
ancestors.

### What reads a park as a fault

`doctor/check-blocked-work-armed` reports a held bead as a fault. It reads
`bd blocked`, which lists each member a park holds, and flags one that has
neither a route nor an arm. Its remedy, arming the member, leaves the member
held until the park is released, since an ancestor's wait holds an armed bead
that has not started.

The rig board's Needs you lists a need about parked work apart from the rest
and does not count it. It tells a park as a wait on a gate that is no human
gate and carries no `human` label, the gate the text form of `park` files,
which its table reads as "Held by a gate". A park made with `--waiting-on` onto
a task or a human gate reads as the wait it is. A need that waits on a park, or
sits under an epic or Delivery that does, does not count, and neither does a
question, decision or conversation about nothing but what is parked, what
carries `hold:mayor`, or other needs that do not count
([services/helm/README.md](../services/helm/README.md), *What it counts*).

### Where a park goes

A blocker on a bead with children holds every part of it, so such a bead carries
one only for a wait that belongs to all of its parts: a park on an epic, or a
prerequisite of all of an epic's work. A wait that belongs to one part goes on
that part. This is I1's shape law in
[component-model.md](component-model.md#i1-in-full-the-hold-the-demand-and-the-shape-law).

## Priority

A pool claims the ready bead with the most urgent priority first, and within a
level the oldest ([gascity/routing-model.md](gascity/routing-model.md#the-read-side-the-claim-predicate)).
So a bead's priority decides where it queues.

### The rule

A bead's priority is the priority of the bead it follows, plus its own shift,
kept within P0 to P4 at each level.

- A member follows its parent, so a Story under a Delivery follows the Delivery,
  and the Delivery follows its epic. A member with several parents follows the most
  urgent one, the parent with the lowest P-number.
- PR-finishing work, a bead carrying `anchor_bead`, follows its anchor. Once
  the anchor's PR is approved, it runs at P0 whatever its shift
  ([PR-finishing work](#pr-finishing-work)). The root of a PR's review run is
  PR-finishing work of the bead that owns the PR too, and the run's steps follow
  the root.
- A workflow's input convoy, root and steps follow the bead the workflow was
  poured for, at shift 0. They carry no shift of their own. An input convoy
  follows the bead it tracks only when it tracks exactly one; a convoy that
  tracks several follows none of them. A review run's root is the exception: it
  follows the bead that owns the PR in place of its input convoy, at a shift of
  -1 until a move writes one on it.
- A bead that follows nothing has its priority set directly. An epic with no
  parent is such a bead, and its priority is where its work starts.

A bead is followed only when its own store holds it and it is neither closed
nor pinned, so a member of a closed epic follows nothing and keeps the priority
it last had.

The shift is a signed integer in the key `priority_shift`: +1 is one level
later, -1 is one level sooner, and absent or empty reads as 0. Shifts add up
through levels, and each level stops at P0 and P4. Under a P1 epic, a member
with no shift queues at P1, a member at shift -1 at P0, and a member at shift +2
at P3. Under a P0 epic, a Delivery at shift -1 stays at P0, and a Story under it
at shift +1 queues at P1. A shift that is not a signed integer makes its bead
unreadable, and every bead that follows it, so no writer computes a priority
from it.

`assets/scripts/priority-lib.sh` is the one definition of the rule, and
`priority-lib.fixture.json` holds the cases any copy of it must agree with.

### Where a priority is written

The bd priority field holds the priority a bead competes at, because a claim
reads that field and a pour copies it once into the workflow's convoy, root and
steps. So the field of a bead that follows something is computed, never chosen:
a hand edit of it is overwritten at the bead's next computation, and the way to
rank such a bead is its shift.

A writer rewrites a bead's computed priority only while the bead is open,
blocked or deferred. A claim already made stands, so a bead `in_progress` or
`hooked` keeps the priority it was claimed at, and a closed or pinned bead is
never written. A workflow root is the exception: its pour sets it `in_progress`
with no claim behind it, and work the workflow fans out later takes the root's
priority, so the root is written while it is live. A move's input is not a
computed priority. The move writes its P-value or its shift to the bead it
moves even when that bead is claimed, because everything that follows the bead
is computed from that input.

Each writer reads the store asking for every class of bead a listing hides by
default: gates, infrastructure beads, template molecules and ephemeral rows. A
bead of any class can be followed, so the move, settle and the pass read the
same beads and compute the same priority for each.

### Moving a priority

```
queue-priority.sh move <bead-id> <P0-P4> [--dry-run]
queue-priority.sh move <bead-id> --shift <±n> [--dry-run]
```

A P-value sets the priority of a bead that follows nothing. `--shift` sets the
shift of a bead that follows a parent or an anchor. A P-value on a bead that
follows something is refused, and the refusal names the shift that lands it
there: for a member of a P1 epic, P3 is `--shift +2`. A shift on a bead that
follows nothing is refused, because nothing is there to shift from. Either form
on a workflow's convoy, root or step is refused, because it takes the priority
of the bead the workflow was poured for, and the refusal names that bead. A
review run's root follows an anchor, so it takes a shift as other PR-finishing
work does, and a move on one of its steps names the root.

The move writes the bead's own input first. It then writes every bead that
follows the bead, directly or through others: the members under it, the
PR-finishing work of each anchor among them, and the live workflow of each,
meaning its input convoy, its root and every open step. Held beads are written
too, so a parked epic's members take a new priority while the park holds them,
and each is at its priority when the park is released. Each write the move makes
takes its exit. `--dry-run` prints what it would write and writes nothing. The
writer is `assets/scripts/queue-priority.sh move`.

### Settle

`queue-priority.sh settle <bead-id>` computes a bead's priority and writes it to
the bead and to every live workflow poured for it. It exits non-zero when the
priority cannot be computed or a write fails. A bead
that follows nothing keeps its own priority, and its workflows take it.

Every writer that settles a bead before making it claimable does so in one
order. It runs settle first and goes on only once settle exits zero. A sling
then pours a workflow, which copies the bead's priority. A route is then
written on its own, with no priority in it. Until then no pool can claim the
bead, and a move that runs after the settle rewrites the bead itself. Such a
writer computes and writes no priority of its own.

`queue-priority.sh settle <bead-id> --print` computes the same priority, prints
the number and writes nothing. It takes no lock, so no writer writes the number
it prints. A move that ran between that computation and a write would be undone
by the write.

### PR-finishing work

PR-finishing work carries an anchor's built branch to its merge. A child
carries `anchor_bead` and follows its anchor. A review run and its
asks are no children. An ask is neither routed nor claimed, since only a run
takes it. The landing order pours the run onto the anchor itself, and the run
is the anchor's PR-finishing work all the same: its root names the anchor in
its `pr_bead` var (`gc.var.pr_bead`) and follows the anchor, and the run's
steps, on every pool, follow the root. So a settle of the anchor writes the
run's input convoy and leaves the run to its root, and the pass settles a
queued step of the run with its root. The pour writes no shift on the root, so
its shift reads -1, one level sooner than its anchor, until a move writes one.
The landing order settles the root once the act that poured it has freed
the record lock, because the pour gives every bead it makes the anchor's own
priority. A run whose settle fails runs at that priority until the pass
reaches a step of it queued for the polecat pool. An approval that comes after
the pour reaches the run the same way, because the re-rank below settles the
anchor's children and not the run.

**It never has a parent.** Each child is joined to its anchor with a `blocks`
edge and a membership edge, never a parent-child edge, so no cascade reaches
it: a park or a decision hold on the anchor's epic leaves the PR's finishing
work running.

**Its rank.** Its priority is:

- P0 once the anchor's PR is approved, whatever its shift;
- otherwise its anchor's priority plus its shift: at -1, P1 for an anchor at P2,
  and P0 for an anchor at P1 or P0.

**Reading the approval.** For the rank, a PR is approved when its anchor owns
an open PR, at `pull_request_pending` or `pull_request_head_changed` on the
pending record, and the read the one-PR update saved on it (`pr_github_read`)
names an approver and no request for changes, read at the head the store holds:
`observed_pr_head_sha` on a changed head, `pr_head_sha` otherwise
([state-machine.md](state-machine.md#the-prs-conversation)). The approvers and
requesters are the accounts whose approval or request for changes stands, as
the evaluator's approval rule reads the reviews. A read at any other head is of
code the PR no longer carries, so it ranks nothing at P0. An anchor that rests
anywhere else has no open PR to be approved, whatever read an earlier PR left
on it.

**Re-ranked when its rank moves.** The rank moves when the PR watch saves a read
that moves the anchor into or out of an approval at its head, and when the
anchor leaves the values of an open PR. No writer settles the work at that
moment: the fifteen-minute pass ([The pass](#the-pass)) settles each bead the
polecat pool's queue offers at the rank the priority function reads, so a moved
rank reaches the anchor's PR-finishing work waiting in that queue, with its live
workflows, within that interval.

### The pass

`orders/queue-priority.toml` runs `queue-priority.sh reconcile` in each rig every
fifteen minutes. The pass reads the beads `bd ready` offers the polecat pool,
ephemeral ones included, as the pool's claim reads them, and settles each one
queued at a priority other than the one it follows, together with its whole
workflow. It is there for the raw writes no writer sees: a hand
`bd update --priority` on an epic, a parent edge written by hand or by
`bd create --parent`, and a bead routed or slung without a settle, which queues
at the priority it was filed with until the pass reaches it. Nothing tells the
pack such a write happened, so the pass looks. It takes only the ids from the
queue and reads each queued bead again, the way settle and the move read beads,
then reads what each queued bead follows, never the whole store. A bead that is
not queued waits for its own writer, or for the pass once it is queued. A pass
settles the most urgent beads first and leaves what its time budget cannot
cover for the next pass.

A queued workflow bead is settled with the bead its workflow was poured for.
The pass also writes the queued bead itself and every bead between it and that
bead, because a workflow poured for a step of another workflow is not one of
the workflows poured for the outer one, and still follows it. A pass whose
writes do not reach a stale queued bead names it and fails, so a bead it cannot
settle is never reported settled.

The pool is the agent that `gc agent list` places in the rig under the name
`polecat`. That agent's name carries the binding the city imports the pack
under, which the pack cannot know, and a queue read under any other name reads
back empty. So a pass that cannot read the roster, or finds no such agent in
the rig, or finds several, fails and reads no queue.

### The lock

The move, settle and the pass take one lock per store, a `flock` on
`queue-priority.lock` in the store's `.beads` directory. A pass or a settle that
read an old priority therefore cannot write it back after a move. The move and
settle wait for the lock, and a pass that finds it held skips its tick.

The writer that holds the lock records its pid and the time it took the lock in
`queue-priority.holder` beside it, and clears the record when it exits, while it
still holds the lock. A pass that finds the lock held fails, reporting the lock
wedged, only when the writer the record names is still running and took the
lock longer ago than the stall bound (`QUEUE_PRIORITY_LOCK_STALL_SECS`, 900
seconds, above the order's timeout). A writer records itself only after it
takes the lock, so a record whose writer has exited is not the holder's: the
pass skips its tick.
