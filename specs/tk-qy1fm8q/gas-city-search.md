---
name: Gas City search for the first reaction's marks (tk-qy1fm8q)
description: The primitives searched in Gas City and bd for the surface this build adds, the `gctk reaction unmarked` list and the acceptance lock `gctk bead place` shares with a first reaction's exit, with what each covers and why each gap is gctk's, why a placement made while a first reaction reads its bead needs no refusal, the record Gas City keeps that tells a reaction's exit its subject arrived held, and the record of the Gas City fault that gives a queued bead its card while it waits on another, with the fix at the source and the bead that carries it. Read it when reviewing that surface, as AGENTS.md asks of a change that adds a command or grows one or accommodates Gas City.
---

# Gas City search for the first reaction's marks

This build changes which beads take a first reaction: the sweep takes a bead
by a mark its filer wrote, and the check admits a held bead that carries no
headline. It adds one gctk verb, `gctk reaction unmarked`, and the acceptance
lock that `gctk bead place` and a first reaction's exit share. It adds no
order, no bead key, no bead kind and no lifecycle state:
`finding.scope` is a key `patrol-finding.sh` already writes, which gctk now
reads, and the run var that tells a reaction's exit its subject arrived held
is kept by Gas City on the run's root. Each need names the primitive searched,
at `gastownhall/gascity` main 9285cfb3ed (2026-11-24) and bd v1.3.4, the
`github.com/steveyegge/beads` version Gas City's go.mod requires. A queued
bead that waits on another gets its card during the wait only through a fault
in Gas City, which the last section records.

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

## A placement made while a first reaction reads the bead

**Searched: Gas City's one live run per bead.** `gc sling <bead> --on
<formula>` launches a graph.v2 run under a per-bead lock
(`withGraphV2SourceWorkflowLock` in internal/sling/sling_core.go, over
`sourceworkflow.WithLock` in internal/sourceworkflow/sourceworkflow.go), and
the sourceworkflow package states the invariant of one live graph workflow per
source bead (`ListLiveRoots`, and `ConflictError`, which `gc sling` exits 3
on). For the convoy-first launch that both a reaction's sling and a placement
make, the invariant reaches only the formula launched. `attachFormulaToBead`'s
graph.v2 branch passes over a live workflow attachment (`checkNoMoleculeChildren`
with `allowLiveWorkflow`, internal/sling/sling_attachment.go), and
`checkLegacySourceWorkflowConflict` finds a convoy-tracked live root only of
the same formula ("distinct formulas concurrently targeting one bead are
legitimate", #5420). Such a root carries no `gc.source_bead_id` for
`ListLiveRoots` to find. The branch returns before `withSourceWorkflowLaunchLock`,
whose conflict over every formula only the non-graph path and a batch's
children reach. Read at `gastownhall/gascity` main c51cccfae5ec (2026-12-17),
where each symbol is as at bed0f70e2bc1 and at the city's gc build
4c5fb30a5f. A run of the city's gc in an isolated city, recorded in this
bead's comment thread on 2026-12-18, started a second formula's run beside a
live one (exit 0) and refused only a second run of the same formula (exit 3).

**So a placement needs no refusal.** Gas City starts a placement's build beside
a live first reaction, and `gctk bead place` reads the reaction's run as no
dispatch (`Place`, step 4, in services/gctk/place/place.go). So a placement
made while a reaction is queued for the bead or reading it lands as one made
with none: it slings the build, or arms it behind a wait, and lifts the hold.
The bead is placed without the reaction's card. The reaction then leaves the
placement as it is (`Check` and `Dispose` in services/gctk/reaction).

**Not covered: a placement between an exit's read and its send.** Gas City's
per-bead lock is taken inside one launch and released when it returns. It holds neither a placement's writes from its read to its
hold's lift nor an exit's from its read of whether the bead was sent on to its
own send. Without a lock across both, an exit can read that nothing sent the
bead on, a placement can then sling its build, and the exit's own send, such
as the close exit's validating closer, starts beside the build, which Gas City
does not refuse, since the two formulas differ. So a placement and an exit
hold the bead's acceptance lock, the one `gctk bead accept` holds
(docs/warrants.md, "Accept's lock"), each from its read to its last write.

## Tell a reaction's exit that its subject arrived held

**Searched: the record Gas City keeps of a run's start.** A graph.v2 run's
root carries the vars its caller gave, a JSON object Gas City writes at the
pour (`RuntimeVarsMetadataKey`, `gc.graphv2_vars.v1`, in
internal/beadmeta/keys.go and internal/graphv2/invocation.go, written in
internal/sling/sling.go), at `gastownhall/gascity` main c51cccfae5ec and the
city's gc build 4c5fb30a5f. The isolated-city run in this bead's comment
thread found `"arrival":"held"` on the root of a run slung with
`--var arrival=held`.

**Covered.** `gctk reaction sling` gives a bead held for placement the run var
`arrival=held`, which mol-first-reaction declares, and the exit reads it from
the root its `--run` names. It adds no key of the pack's: the var is the
formula's, and the key Gas City's.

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
a live run works (`dropInFlight` in `services/gctk/reaction/sweep.go`). A
placement made during the wait goes through as it does beside any live
reaction: it arms the bead's build behind the wait and lifts the hold. Once
the wait lifts, the reaction's check refuses the bead its arm or its build
now sends, so the reaction ends with nothing written (`Check` in
`services/gctk/reaction/refusal.go`).
