---
name: Why the first reaction reads its subject unclaimed (tk-qy1fm8q)
description: Item 1 of the rework brief on tk-qy1fm8q (2026-12-15), done before any claim is built. The recorded reason a first reaction reads its queued subject without claiming it, each of the operator's suspicions tested against the city's gc and this repository, what that leaves for the claim the brief asks for, and the operator's call on it. Read it before changing how a first reaction holds the bead it reads.
---

# Why the first reaction reads its subject unclaimed

The operator sent PR #1699 back with the course that the first reaction claim
the queued bead it reads, and with their note that it was likely left
unclaimed for a reason, such as a bead that could not be released after the
work or a reader that took a claimed bead to be heading to done (conversation
tk-jgkgxn1). This record is the search the brief's item 1 asks for. The Gas
City symbols it relies on are cited in the search record,
[gas-city-search.md](gas-city-search.md), section "Hold the subject with a
claim while the reaction reads it", read at `gastownhall/gascity` main
bed0f70e2bc1 and the city's gc build 4c5fb30a5f.

## The recorded reason

The design that made a first reaction a run slung on its subject,
[specs/tk-1tfzr71.105/design.md](../tk-1tfzr71.105/design.md) (PR #1520,
2026-11-15), gives it in its call 1 and in section 1, "Why not the work
query". Gas City's claim takes only a bead routed to the claiming pool, so a
reaction that claimed its subject would need the subject routed to the
proactive pool. The subject would then read as pool work for the whole
reaction, every exit would first release the worker's claim, and a person who
ruled on the subject meanwhile could not stop the worker, because Gas City
stops the holders of a run and no holder of a bare bead. The run instead gives
the lease, its step's claim, the stop, Gas City's run cancel, and one live
reaction per subject.

The model before it, which the same design retired, had the worker claim a
reaction bead of its own that tracked the subject, not the subject. The one
marker of ownership the reaction respected on a subject was
`gc.reaction_owned`, which `gc-helm.sh engage --new-subject` wrote (#937,
2026-10-01). Its retired definition was removed with the other registry
entries nothing uses (#1838). The phrase "works none of it" in
`services/gctk/place/place.go` (#1617) says why a placement reads a reaction's
run as no dispatch, and gives no reason about the claim.

## What of it still holds

The part about routing does not reach the brief's course. The brief's claim
takes the subject beside the run, with no route, so the run keeps the lease
and the stop.

What the claim meets instead is the release Gas City gives a claim whose
session ends. The close cascade and the drain-ack give it back and stamp the
seat's own pool on a bead that carries no route, and the reaction's own pour
has cleared the subject's route. So a reaction cut off while it holds the
claim leaves the proactive pool's name on its subject, and route recovery
turns that name into the subject's route once anything lifts the hold without
pouring a workflow. The subject is then bare work for the proactive pool,
which since #1840 has no instructions for it and hands it back still routed.
Graph.v2 itself puts the claim on a run's steps and not on the bead the run
works, which is the model the first reaction follows now.

## The operator's suspicions, tested

**(a) Releasing the claim after the work.**

- On each exit, the finish can let the claim go as its last write with a
  guarded update, or hand the bead on with its own send. bd enforces both, and
  nothing in Gas City stands in the way.
- On a run cut off part way, or a session that drains or dies, Gas City
  releases the claim itself, through the close cascade or the drain-ack, and
  that release stamps the proactive pool on the subject as above. This is the
  case the operator suspected, and it holds.
- Core's orphan sweep frees an `in_progress` claim only when the city can
  vouch for its holder, so a claim under an identity no session answers to is
  never freed. Moving the claim off the session's identity would trade the
  stamp for a claim nothing releases when the reaction dies.
- How often a reaction is cut off was not measured. Sessions are cut off
  often: the controller started three times in the hour before this round
  (`controller.started` at 05:26Z, 06:24Z and 06:31Z on 2026-12-15), and the
  06:31Z start ended every polecat session, this round's earlier session
  among them.

**(b) A reader that takes a claimed bead as work heading to done.**

- `gc hook`: a held bead stays out of the hook's claim tiers
  (`HasDispatchHold` in `cmd/gc/cmd_hook_claim.go`), so the reaction's session
  is never handed its subject as work. No misreading.
- The queue and the helm board: the queue reads a dispatch hold before an
  assignee (`scheduled` in `services/gctk/queue/queue.go`), so a claim on a
  held bead changes neither. No misreading.
- `doctor/check-po-queue-only`: it reports a queued bead that carries an
  assignee, since Gas City serves a held bead to no assignee. Every reaction
  would trip it until the check learns to pass over a reaction's claim.
- `gctk bead hold-for-placement`: it clears an assignee, so a hold the po
  writes during a reaction would end the reaction's claim.
- `gctk bead place`: it reads any assignee as an earlier dispatch, so it would
  lift the hold and send nothing, which the brief's item 3 changes.

**(c) Anything else.**

- `gc sling`'s skip of a claimed bead never reaches a placement's pour, since
  it applies only to a bead already routed to the sling's target. So the claim
  does not replace the acceptance lock between a placement and a reaction's
  exit.

## What it leaves

A reason holds that no Gas City or bd primitive meets cleanly: a cut-off
reaction's claim comes back as proactive work on the subject. Keeping the
claim needs Gas City to stamp no pool route when it releases a held bead, a
change upstream, or pack code that clears the stamp after Gas City writes it.
The brief sends such a finding to the operator as the round's question, with
the sitting's first course, a finish that only adds, as the other way. The
round put it to them on gate tk-utejr4u and built no claim.

The operator answered in conversation tk-bh25ta0 on 2026-12-18, with "yes as
recommended" to the sitting's recommendation: no claim on the bead the first
reaction reads, a finish that only adds and never undoes anything, and a
placement that waits for the reaction's card. The rework brief of that date
on tk-qy1fm8q carries the course. In conversation tk-sryrhto on 2026-12-19,
the operator ruled the last part out, as the rework brief of that date on
tk-qy1fm8q records: a placement made while a first reaction is queued or
reading goes through, as it does on main, and the bead is placed without the
card. So the reaction's run step stays the only claim, the reaction knows its
subject arrived held from its run's own vars, and a placement and the
reaction's exit share the acceptance lock, so the two never both send the
bead on (gas-city-search.md).
