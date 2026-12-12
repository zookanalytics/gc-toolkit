---
name: Gas City search for the hold for placement (tk-pxbnhjl)
description: The primitives searched in Gas City and bd for holding a bead that exists for the operator's placement and cancelling whatever would send it, with what each covers and why the gap is gctk bead hold-for-placement. Read it when reviewing the verb's surface, as AGENTS.md asks of a change that adds a gctk verb.
---

# Gas City search for the hold for placement

This change adds one gctk verb, `gctk bead hold-for-placement <bead> --reason
<text>`, and the domain package `hold` that carries it. It adds no order, no
bead key and no state. Each need names the primitive searched, at
`gastownhall/gascity` main 3c50c8bcfa9b (2026-11-29) and at bd's module
`github.com/steveyegge/beads` v1.3.4, the version Gas City's `go.mod` names
there and the city runs.

## Hold a bead for the operator's placement

**Covered, by the label.** Gas City's hold is a label, `hold:mayor`, one of its
two canonical dispatch holds (`HoldMayorLabel` and `DispatchHoldLabels` in
`internal/beadmeta/hold_labels.go`). Every reader that serves work skips a bead
that carries one, through `beadmeta.HasDispatchHold`: the hook's claim
(`cmd/gc/cmd_hook_claim.go`), the demand a pool serves
(`cmd/gc/demand_serve_predicate.go`), route recovery
(`cmd/gc/route_recovery.go`) and the detached-orphan sweep
(`cmd/gc/pool_detached_orphan_sweep.go`). The verb writes that label and no
other.

**Not covered: a write of it that keeps another hold.** Gas City ships no
command that writes a hold. No `gc` command is named for one, and its
convention for its own tracker sets one with bd's set-state
(`engdocs/contributors/hold-label-conventions.md`, "Set either with the
sanctioned command": `bd set-state <id> hold=mayor --reason "..."`). bd's
set-state removes the bead's first `hold:` label for the one it sets
(`findStateLabel` and `removeStateLabel` in `cmd/bd/state.go`), so a bead held
`hold:external` would lose that hold. bd's update with `--add-label` keeps
every label it does not name (`ApplyLabelPatch` in
`internal/storage/issueops/aggregate.go`), so the verb adds the label through
bd's update, in the one write that carries its note.

## Cancel whatever would send the bead, in the same act

**Not covered.** The label stops a pool from serving the bead, and nothing
else that would send it once the hold is lifted:

- An arm (`gc.dispatch_when_ready`) is the pack's own record of a pending
  dispatch. No Gas City code names it at 3c50c8bcfa9b, so no Gas City or bd
  write removes it, and the pack's start sends an armed bead once nothing holds
  it ([warrants.md](../../docs/warrants.md#deferred-dispatch-residual)).
- A route (`gc.routed_to`) and the session pins a run leaves are Gas City's
  runtime keys, and an assignee is bd's field. bd's update clears each, but only
  where its caller names it. Gas City's route recovery reads a held bead's empty
  route as deliberate, "its next actor is not the pool" (`carriedPoolRoute` in
  `cmd/gc/route_recovery.go`), so a route the hold clears stays clear until the
  placement routes the bead.

A hold written as the label alone left an older arm on a held bead, which
doctor/check-po-queue-only reports, and the caller cannot see which of these a
bead carries without reading it. The verb reads the bead and removes each in
the hold's own write. docs/gctk-architecture.md ("Writes stay native, and pack
logic reacts") gives such an act a verb, because the native write carries it
only on a bead that carries none of them.

## Make the read and the write one act that no start can split

**Covered in part.** bd's update takes `--if-status` and `--if-assignee`, so
the write lands only while the bead still has the status and the assignee read,
and the verb guards its write on both. Nothing in bd or Gas City excludes the
pack's start, which sends an armed bead under the pack's own dispatch lock
(`services/gctk/arm/lock.go`). The verb holds that lock across its read and its
write, as `gctk bead disarm` holds it, so no start sends the bead between them.

## Refuse a bead a hold would harm

**Not covered.** Gas City's readers skip a held bead whatever else it carries.
So a hold on a bead armed for its validating closer (`mol-validate-close`)
would keep the closer from running, a hold stops no live run, and a hold on a
claimed bead leaves its holder working it. The verb refuses each of these, and
PR-finishing work and a bead with a landing state, and names the next step.
