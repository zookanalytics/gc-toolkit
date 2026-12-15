---
name: Gas City search for the first reaction's marks (tk-qy1fm8q)
description: The primitives searched in Gas City and bd for the surface this build adds, the `gctk reaction unmarked` list and the acceptance lock `gctk bead place` shares with a first reaction's exit, with what each covers and why each gap is gctk's, the search for a claim that would hold a reaction's subject while it reads it, with why that claim does not fit Gas City, and the record of the Gas City fault that gives a queued bead its card while it waits on another, with the fix at the source and the bead that carries it. Read it when reviewing that surface, as AGENTS.md asks of a change that adds a command or grows one or accommodates Gas City, or when deciding how a first reaction holds the bead it reads.
---

# Gas City search for the first reaction's marks

This build changes which beads take a first reaction: the sweep takes a bead by
a mark its filer wrote, and the check admits a held bead that carries no
headline. It adds one gctk verb, `gctk reaction unmarked`, and the acceptance
lock that `gctk bead place` and a first reaction's exit share. It adds no order, no bead key, no bead kind and no lifecycle
state: `finding.scope` is a key `patrol-finding.sh` already writes, which gctk
now reads. Each need names the primitive searched, at `gastownhall/gascity`
main 9285cfb3ed (2026-11-24) and bd v1.3.4, the `github.com/steveyegge/beads`
version Gas City's go.mod requires. A queued bead that waits on another gets
its card during the wait only through a fault in Gas City, which the last
section records.

## List the beads filed with no mark that nothing claims

The po's backlog refinement needs the open beads in a rig's store that carry no
mark a first reaction reads and that no owner, route, arm, hold, wait or run
claims.

**Covered in part: bd's ready read.** `bd ready` (cmd/bd/ready.go) answers
readiness, which is "no wait", and its `--unassigned` and `--exclude-type`
flags answer "no owner" and "no epic". The list is that read, the same one the
sweep makes, and gctk filters its rows.

**Not covered: the rest of the filter.** `bd ready` selects on a label's exact
text (`--exclude-label`) or on a key being set (`--has-metadata-key`,
`--metadata-field`), and on neither key's absence nor a label in any case. The
list needs a bead with no `hold:mayor` in any spelling Gas City's
`HasDispatchHold` (internal/beadmeta/hold_labels.go) reads as the hold, no
`finding.scope`, no route, no arm, no parent, and none of the keys machinery
carries. Gas City's `gc beads list` (cmd/gc/cmd_beads.go) filters by one exact
label, a status and an assignee, and has no absence filter either.

**Not covered: whether a live run works a bead, for a whole list.** Gas City
answers it per source bead: `sourceworkflow.ListLiveRoots`
(internal/sourceworkflow/sourceworkflow.go) lists the live workflow roots whose
`gc.source_bead_id` names one bead. No command lists every bead a live run
works. gctk's `waits.LiveRuns` already reads the store's live roots once for the
sweep, and the list reuses it.

So the list is a gctk verb over the sweep's read, in the reaction package that
holds the marks, and it starts no work, which a pack script could not keep in
one rule with the sweep.

## Keep a first reaction's exit from undoing a placement

**Searched: Gas City's per-bead launch lock and its duplicate guard.**
`gc sling <bead> --on <formula>` launches under a per-bead lock
(`withGraphV2SourceWorkflowLock` in internal/sling/sling_core.go, over
`sourceworkflow.WithLock` in internal/sourceworkflow/sourceworkflow.go) and
refuses only a second live root of the same formula
(`checkLegacySourceWorkflowConflict` there: "distinct formulas concurrently
targeting one bead are legitimate", #5432). It passes over a live workflow
attachment (`checkNoMoleculeChildren` in internal/sling/sling_attachment.go).
That is `gastownhall/gascity` main d6d5784f9c, and the city's gc build,
03d08fa593, carries #5432. So a live first reaction never stops a placement's
build, and the lock is released when the launch returns.

**Not covered: a decision of several writes.** A placement writes from its
read to its hold's lift, and a first reaction's exit from its read to its
release, which ends every run under the bead, removes its arm and parks it. An
exit that read the bead before a placement sent it on would undo that
placement, and Gas City's lock covers neither sequence.

So a placement and an exit hold the bead's acceptance lock, the one
`gctk reaction accept` holds (docs/warrants.md, "Accept's lock"), each from
its read to its last write. An exit that finds a dispatch it did not make, a
live run of another formula, a route, an arm or an assignee, lands its
headline alone. A placement goes out whether or not a reaction runs.

## Hold the subject with a claim while the reaction reads it

The rework brief on tk-qy1fm8q (2026-12-15) asks the reaction to claim the
queued bead when it starts, through bd's atomic claim or a guarded
assignment, to let the claim go or hand the bead on as its finish's last
write, and to have a placement refuse a bead a reaction holds. Each primitive
below was read at `gastownhall/gascity` main bed0f70e2bc1 (2026-12-15), where
each symbol is the same as at the city's gc build 4c5fb30a5f, and in bd 1.4.0
(98652e20e), the bd the city runs.

**Covered: the claim itself.** `gc bd update --claim` sets the assignee and
`in_progress` in one atomic write, and a guarded update (`--if-assignee ''`,
`--if-status open`) writes nothing on a mismatch and exits 13. bd refuses to
let another actor's `--assignee` overwrite a live `in_progress` claim without
`--force` (`gc bd update --help`). So the store can enforce a reaction's hold
on its subject.

**Not covered: a claim whose session ends while it holds it.** Gas City gives
back the claims of a session that closes or acks its drain (`releasePolicies`
in `cmd/gc/work_release.go`: `releaseCloseCascade` and `releaseDrainAck`). The
drain-ack keeps a claim its seat's started record names, but never one on a
dispatch hold (`releaseSeat.keepsStarted`), so a held subject's claim is
always given back. On a plain bead that carries neither `gc.routed_to` nor
`gc.run_target`, the release takes the seat's own route as the bead's lane
(`releaseRoute`) and stamps it as `gc.run_target` in the release's write
(`workAssignment.releaseWorkBead` in `cmd/gc/work_assignment.go`), "so the
reopened work stays reachable by the controller demand query". The reaction's
own pour clears both keys on its subject (`restampWorkBeadRouting` in
`internal/sling/sling_core.go`), so a reaction cut off while it holds the
claim leaves the proactive pool's name on the subject. Route recovery passes
over a held bead (`carriedPoolRoute` in `cmd/gc/route_recovery.go`: "A bead
on a dispatch hold is parked rather than lost"), and copies that name into
`gc.routed_to` once a write lifts the hold without pouring a workflow, whose
restamp would clear it. The subject is then bare work for the proactive pool.
Since #1840 a pool worker that claims bare work finds no instructions for it
and hands it back still routed, and no check is known to catch the repeat.
bd and Gas City offer nothing that keeps a release from stamping a held
bead's lane. A claim taken under an identity no session answers to escapes
the release, but then nothing frees it when the reaction dies: core's orphan
sweep releases a claim only when the city can vouch for its holder
(`internal/bootstrap/packs/core/assets/scripts/orphan-sweep.sh`).

**Not covered: a placement that meets the claim.** `gc sling` skips attaching
a formula to a claimed bead only inside `resolveIdempotentShortCircuit`, for
a bead already routed to the target (`onFormulaNeedsAttachment` reports
`SkippedForClaim`), and the graph.v2 launch reads no assignee. A queued bead
is routed nowhere, so a placement's pour never meets the skip and pours beside
a claim. The claim therefore does not replace the acceptance lock against a
reaction that claims between a placement's read and its sling.

**Not covered: Gas City's model of a run's claim.** In graph.v2 a workflow's
steps carry the claim and its work bead does not: the restamp clears the work
bead's routing at the pour because the pool's claim query and the workflow's
own dispatch "are two uncoordinated authorities" (`restampWorkBeadRouting`).
The run's step claim is the reaction's lease and its run cancel the stop
(specs/tk-1tfzr71.105/design.md, section 1). The pack's readers follow that
model, so a claim on a queued bead would need each one taught:
`doctor/check-po-queue-only` reports a queued bead that carries an assignee,
`gctk bead hold-for-placement` clears an assignee, and `gctk bead place`
reads one as an earlier dispatch.

So the claim fits bd and not Gas City: kept clean, it needs Gas City to stamp
no pool route when it releases a held bead, a change upstream, or pack code
that clears the stamp after Gas City writes it. The rework brief sends such a
finding to the operator with the add-only finish as the other way, and the
round put it to them on gate tk-utejr4u.

## Give a queued bead that waits on another its card

The sweep offers a bead held for placement with no headline whether or not it
waits on another bead, and slings its first reaction at once (`candidates` in
`services/gctk/reaction/sweep.go`). The reaction reads a waiting bead during
its wait only because of a fault in Gas City, so the change accommodates that
fault, and this is its record.

**The behavior.** `gc sling <target> <bead> --on <formula>` pours a graph.v2
workflow at once and reads none of the bead's waits.
`validateExistingBeadInQuerier` (`internal/sling/sling_core.go`) checks only
that the bead exists, and nothing in the launch copies the bead's blockers
onto the workflow's beads. So the workflow's first step is ready and routed
while the bead's blockers are still open. That is `gastownhall/gascity` main
bed0f70e2bc1. Upstream main at 576a36ba703e (2026-12-15) changes nothing in
`internal/sling`, and the city's gc build, 4c5fb30a5f, copies no blockers
either.

**Gas City's reason.** It gives none. Upstream tracks the behavior as an open
P1 bug, #7163, "a formula slung onto a blocked bead runs before its blockers
close".

**How often it applies here.** On 2026-12-15, 10 of the 198 beads held for
placement with no headline waited on an open blocker. The count is the
sitting's census, an SQL read of each rig's store from 04:20 to 04:39Z, in
tk-qy1fm8q's comments. This record takes that count and makes none of its
own.

**The fix at the source.** Upstream's open PR #9406, "fix(sling): hold a
graph workflow slung onto a blocked bead with --on", copies the bead's own
blocking edges onto every bead the workflow creates, so the run waits until
the blockers close. At its head 4b44c124550f it changes 28 files, +3,143 and
-156 lines: +855 and -149 in 18 files of code and build rules across
`internal/sling`, `internal/molecule`, `internal/graphv2`,
`internal/dispatch` and `cmd/gc`, and +2,288 and -7 in 10 files of tests. It
was open and unmerged on 2026-12-15.

**The bead that carries it.** tk-zhc0s0z, the upstream finding the
`gc-toolkit.external-issue` skill files for a Gas City fault, deferred under
the `upstream-finding` label. It records #7163, #9406 and the pack's
workarounds for the fault, and its notes record this change's reliance on it.

**Why the fork carries no patch.** docs/fork-patching.md admits a local patch
only when the fix is small and surgical and does not diverge from a fix
upstream already has in flight. #9406 is in flight and is not small, so the
fault waits for upstream's fix to arrive through a sync.

**When the fix lands.** A reaction slung onto a waiting bead then waits with
it, and the bead's card comes once its wait lifts, as a waiting bead's card
did before this change. Nothing is slung twice, since the sweep drops a bead
a live run works (`dropInFlight` in `services/gctk/reaction/sweep.go`).
