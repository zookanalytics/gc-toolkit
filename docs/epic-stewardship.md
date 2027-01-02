---
name: Epic Stewardship — holding an epic open until its hypothesis is ruled closed
description: Use when you rule on or close an epic, close a Delivery, or extend the enforcement that holds an epic open until its hypothesis is ruled closed. The contract an epic carries is epics.md.
---

# Epic Stewardship

Epic stewardship holds an epic to its contract. An epic stays open until the
operator rules it closed and records the outcome, or until a disposition closes
it ([epics.md](epics.md)). The pack enforces that with a finalize-gate clause on
every close path that runs the gate
([Closing an epic](#closing-an-epic-the-before-close-enforcement)). The clause
does not hold a Delivery, the level under an epic that SAFe calls a Feature, and
the Epic Checkpoint closes it
([Closing a Delivery](#closing-a-delivery)). The pack does
not yet prompt the rulings themselves: the machinery that will is direction,
described at the end of this doc.

## Scope

**Mandate.** The enforcement that an epic closes only on a recorded close
ruling or a disposition: the ruling fields an epic carries, the finalize-gate
clause, and the direction the stewardship grows in.

**Boundaries.** Not the contract an epic carries or what each ruling means —
that is [epics.md](epics.md). Not how a bead becomes a member of an epic;
membership classification and repair are a separate concern. Not the finalize
gate's full contract ([finalize-gate.md](finalize-gate.md)) or the invariant
catalog ([component-model.md](component-model.md)).

## Recording a ruling

The operator rules at a review of the epic
([epics.md](epics.md#reviewing-an-epic)), and the ruling is recorded on the
epic bead as metadata: `epic_ruling` is `continue`, `shift`, or `close`, and
`epic_ruling_reason` says why. On a close ruling the reason is the outcome (the
hypothesis held, was disproven, cannot be met as stated, stalled, or ran past
its cost), and the close requires it. Each ruling overwrites the last, so the
epic carries its latest ruling, and a continue recorded at an earlier sitting
never stands in for the close.

```bash
gc bd update <epic> --set-metadata epic_ruling=close \
  --set-metadata epic_ruling_reason="<the outcome>" \
  --set-metadata epic_ruling_evidence=<the human gate the ruling cleared>
```

The fields are registered in
[`lifecycle/lifecycle.toml`](../lifecycle/lifecycle.toml)
`[metadata.epic_stewardship]`. The contract lands in the create that files an
epic, which
[`gctk epic create`](../services/gctk/internal/cli/epic.go) makes. It refuses an
epic with no hypothesis unless the epic's parent is an epic, which makes it a
Delivery. A field the filer writes is its proposal, and the epic's notes say
whose words each field is ([epics.md](epics.md#the-contract-an-epic-carries)).
After the filing, a contract field takes only words the operator stated or
approved, and the ruling's fields are stamped when the operator rules, at a
review or by accepting an evaluation's question on the board, with the review's
block in the epic's notes as the dated record. No pack script writes the
ruling's fields.

| Field | Meaning |
|---|---|
| `epic_handle` | the 3–5 word handle |
| `epic_hypothesis` | the one-sentence hypothesis — a floor field. An epic whose parent is an epic and that carries none is a Delivery, which the close requirement does not hold |
| `epic_boundaries` | the epic's boundaries |
| `epic_closure_condition` | the 3–6 operator-runnable closure checks |
| `epic_indicators` | the 1–3 leading indicators |
| `epic_ruling` | the latest ruling: `continue`, `shift`, or `close` |
| `epic_ruling_reason` | why the latest ruling was made; on `close`, the outcome |
| `epic_ruling_at` / `epic_ruling_by` / `epic_ruling_evidence` | when the operator ruled, who recorded it, and the human gate whose resolve carried the ruling |
| `epic_shifted_at` | when the operator last ruled shift, which a later ruling leaves standing, so the po's next portfolio sync still weighs the shift |
| `epic_weighed_at` | the time of the read the rig's po last weighed the epic from at a portfolio sync, stamped with the sync's note on it |

## Closing an epic: the before-close enforcement

There is no automatic transition to intercept. No parent→child close cascade
exists for `parent-child` edges, and the only native auto-close is
convoy-scoped and cannot fire on an `issue_type=epic`. So the "never a last-unit
auto-close" discipline ([epics.md](epics.md)) is a guardrail against building
such a cascade, and an epic reaches closed only through an explicit act, such
as a bare `gc bd close` or `bead-rehome.sh`'s close-with-successor.

The finalize-gate clause enforces the ruling with one predicate. An epic may
close only once it is ruled close with its outcome recorded. A continue or shift
ruling holds it as an absent ruling does. A disposed epic (its duplicates or
supersedes edge, written by `bead-rehome.sh`) carries a recorded terminal reason
and passes. A Delivery passes too ([Closing a Delivery](#closing-a-delivery)).
Any other epic with no hypothesis is an incomplete Epic, which is fixed by
recording its hypothesis ([epics.md](epics.md#the-contract-an-epic-carries)),
and the clause holds it until it is ruled close.

The clause (`finalize-gate.sh` `clause_epic_ruling_recorded`) refuses to
finalize an epic the predicate holds, on every close path that runs the gate.
A review of an epic runs it on each Delivery it closes and, once it has
recorded the close ruling, on the epic. `bead-rehome.sh` asks the gate about
the epic as its disposition will leave it (`--as-disposed`), before it writes
anything and in its read-only `--check`, so `stand-down.sh` carries out a
person's ruling that an epic will not go on. The clause is the precondition
any gate-running close of an epic inherits, not a choke point on today's
closes. A bare `gc bd close` runs no gate, and nothing reports an epic closed
that way without its ruling.

## Closing a Delivery

A Delivery ([epics.md](epics.md#deliveries-and-epic-checkpoints)) is an epic-typed
child of its epic that carries no hypothesis, so the finalize-gate clause never
holds it. It carries no ruling of its own either. The ruling answers the
epic's hypothesis, and the clause reads it on the epic.

The Epic Checkpoint closes a Delivery, as one of the ruling's writes, with the
ruling as the close reason. What stands in the way of that close is bd, which
refuses to close a bead with an open child or an open blocker such as a park
unless the close is forced, and the checkpoint does not force it. The sitting
also holds a landed Delivery's close with a human gate until the operator rules,
and the ruling answers that gate. So the Delivery closes once every Story under
it has closed, the ruling has answered its gate, and the sitting has released it
from any park. A child epic that carries a hypothesis of its own is an epic, not a
Delivery, and the clause holds it as one.

## Direction: an epic evaluated before its review

A review of an epic, the Epic Checkpoint among them, runs by hand, as a sitting
that follows the
[`converse-epic-review`](../skills/converse-epic-review/SKILL.md) skill
([epics.md](epics.md#reviewing-an-epic)), and it starts only when someone calls
it. An epic or a Delivery whose work has all closed asks for its ruling on the
helm board, among the rows the operator owes, and the operator calls the
sitting from there. An evaluation whose proposal states every write the ruling
makes also puts it to the operator as a question they can accept on the board,
with no sitting ([`epic-evaluation`](../skills/epic-evaluation/SKILL.md),
"Asking the operator for a yes"). The rig's po proposes a review at its portfolio sync for an
epic with no open work or one that has stalled, so an answered or stalled epic
waits until a sync proposes its review or someone else calls one.

The direction is the design in
[`specs/tk-wmwcdlc.4/epics-evaluated-before-review.md`](../specs/tk-wmwcdlc.4/epics-evaluated-before-review.md).
The review it designs is built: a review starts from an evaluation of the epic
([epics.md](epics.md#reviewing-an-epic)), and the ruling the sitting records
stays the one the gate reads. The checklist an evaluation answers is built too,
in the [`epic-evaluation`](../skills/epic-evaluation/SKILL.md) skill, and so
is the sweep that starts each evaluation: the `epic-evaluation` order runs
`gctk epic evaluate` in each rig, which files the evaluation of each epic due
one and sends it to the rig's polecat pool (`gctk epic evaluate --help` says
which epics are due). The po's portfolio sync reads where each evaluation
stands from that command's dry run, beside the epics it names due a review
([`portfolio-sync`](../skills/portfolio-sync/SKILL.md)), and the board reads
it too (`epic.Over`, in the
[helm README](../services/helm/README.md#the-rig-board-get-mounthelmrigsrig)).

Membership (re-homing work that drifted outside its epic) is a separate concern
with its own deferral, recorded in `specs/tk-isd5sa/design.md`.
