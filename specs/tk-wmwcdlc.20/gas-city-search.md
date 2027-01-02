---
name: Gas City search for the epic-ruling carrier
description: Why an evaluation's question sits on a carrier task that tracks the epic instead of on the epic, what Gas City's refusal to sling an epic rests on, read at a named upstream commit and tested against this rig's epics, and why no fix at the source is owed. Read it when checking whether the carrier could go and the question move onto the epic itself.
---

# Gas City search for the epic-ruling carrier

An evaluation that qualifies puts its proposed ruling to the operator as a
question they accept on the board. The pack's Accept records a yes to a
recommendation whose act is start, and the start slings the bead the question
holds on the formula the recommendation names. The need is to run a ruling's
writes once a person says yes. Gas City gives the human gate for the ask and
`gc sling` for the run, and the change composes both through the existing
recommendation and Accept. The one new piece of surface is the `task_kind`
value `epic-ruling`, registered in `lifecycle/lifecycle.toml`. An epic ruling
has no Gas City primitive, because the epic contract is the pack's own
(docs/epics.md).

## The behavior the carrier meets: `gc sling` refuses an epic

`DoSlingBatch` in `internal/sling/sling_core.go`, at gastownhall/gascity main
cf4b41f9bd, refuses any bead of type epic with "bead <id> is an epic;
first-class support is for convoys only", before it hands an ordinary bead to
`DoSling`. `gc sling --rig gc-toolkit tk-2qjtqpn --on mol-polecat-report
--dry-run` gave that refusal here on 2027-01-02.

**The reason Gas City gives.** The refusal came in with upstream commit
6354142f83, "Make convoys the only first-class work container" (2026-03-19).
That commit took `epic` out of `containerTypes` in `internal/beads/beads.go`,
so a sling no longer expands an epic into its members, and it added the
refusal in the same place the expansion had run. engdocs/architecture/glossary.md,
"Epic", states the result: an epic is "an ordinary bead type used for
tracking", not a first-class container, and is not expanded during dispatch.
The refusal keeps a sling meant to dispatch an epic's members from dispatching
the epic as one piece of work.

**Tested against this rig.** The reason assumes an epic has members that a
sling could mean. At 2027-01-02T07:46:56Z the gc-toolkit store held 28 epics
not closed, and 20 of them had at least one child not closed
(`gc bd list --type epic --status open,in_progress,blocked,deferred`, then
`gc bd list --parent <epic>` with the same statuses for each). So the
ambiguity the refusal guards against is real here.

## Why the carrier does not rest on the refusal

The question cannot sit on the epic whatever `gc sling` does. A human gate
blocks the bead it names, and a gate on a bead with open children pauses every
part of it that has not started (`gc-toolkit.waits`, "What it blocks is your
choice"). A continue or a shift leaves work open under the epic, as 20 of the
28 epics had at the census, so a question gate on the epic would hold that
work until the operator answered. The question therefore sits on a bead of its
own, and Accept's start slings the bead the question holds. That bead is the
carrier, a task that tracks the epic as an evaluation task does, and it runs
on core's `mol-polecat-report`, as an evaluation does, so no formula is added.

## No fix at the source is owed

The refusal's reason holds here, as the census shows. A change upstream that
let `gc sling --on <formula>` run a formula on an epic as one bead would
remove no part of this change, because the question would still need a bead
other than the epic. So no upstream finding is filed.
