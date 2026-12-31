---
name: The Gas City search behind gctk bead send
description: The Gas City and bd primitives searched before gctk bead send was built, why none of them sends an existing bead whatever holds it, the record of the gc sling behavior the send accommodates, and how it reads the run its caller is part of. Read it before changing how a bead is sent to a pool or a named agent, or when the upstream fixes it names land.
---

# The Gas City search behind gctk bead send

`gctk bead send <bead> --to <pool or agent>` sends a bead that exists to a pool
on a formula, or to a named agent, and reads what holds the bead to choose the
act. It adds one verb to gctk and takes `--hand-off` off `gctk bead arm`,
since the send makes that hand-off to the mechanik, a refinery or the keeper.
Upstream was read at `gastownhall/gascity` main `fcd6c055e8f4` on
2026-12-31. The research that preceded the build is in the comment thread of
tk-xecm6uv.2, and this record cites only what was read again for the build.

## The primitives searched

**`gc sling`, to a pool.** It pours whatever holds the bead:

- `validateExistingBeadInQuerier` (`internal/sling/sling_core.go`) checks only
  that the bead exists.
- `checkReadBeadState` (`internal/sling/sling_attachment.go`) reads the bead's
  route, its assignee and its pool label. It reads no hold label, no blocker
  and no status.
- Its launch check refuses a second run only of the same formula while the
  first is live (`checkLegacySourceWorkflowConflict` in `sling_core.go`, whose
  comment says "distinct formulas concurrently targeting one bead are
  legitimate"), and the command exits 3 on that conflict (`cmd/gc/cmd_sling.go`).

So a sling of a bead a wait holds starts its run at once, a sling of a bead
held for placement starts it with `hold:mayor` left on, and a sling on another
formula starts a second run beside a live one. The send reads each of these
before it slings, and arms or refuses instead.

The launch check reads a run as live by its root's status alone
(`IsTerminalStatus` in `liveConvoyTrackedWorkflowRoots`,
`sling_attachment.go`). A pour that fails part way, whose beads Gas City
stamps `molecule_failed=true`, is closed when the pour fails
(`closeFailedGraphV2Roots` in `sling.go`), and a root that close misses stays
live to the check until it closes. Each later sling of its formula on the bead
without `--force` then exits 3, and its refusal names
`gc workflow delete <root> --force`, which closes the run's open beads, as the
cleanup (`sourceWorkflowConflictCleanup` in `cmd/gc/cmd_sling.go`). No store
in this city holds a bead stamped `molecule_failed=true`
(`gc bd list --all --limit 0 --metadata-field molecule_failed=true` in each
rig's store and the city's, at 2026-12-31T08:13:19Z). The send reads such a
run as no send made, as the arm's start does (`arm.FailedPour`), and names
that cleanup in place of a success.

**`gc sling --no-formula --no-convoy`, and an assignee write, to a named
agent.** Each hands the bead over at once, while it waits too, which leaves
the agent a bead it cannot act on. The census of those writers is
[specs/tk-1s0bbzn/early-hand-offs.md](../tk-1s0bbzn/early-hand-offs.md). The
send hands a bead over at once only while nothing holds it, through the arm's
hand-off, and arms the hand-off otherwise.

**Gas City's own orders.** None pours or hands over later. The 34 order and
script files of the bundled `core` pack (`internal/bootstrap/packs/core/orders`
and `assets/scripts`, 6,975 lines) hold no `gc sling` call outside a comment,
against 7 `gc session nudge` calls as the control.
`cascade-nudge-on-blocker-close.sh` and `nudge-on-route.sh` nudge an agent of a
bead handed to it already.

**A send verb.** The one cobra command named `send` in `cmd/gc` is
`gc mail send` (`cmd/gc/cmd_mail.go`), which sends mail. No gc or bd command
sends a bead by reading what holds it.

**Upstream's hold-label rule.** `internal/beadmeta/hold_labels.go` says that
"every path that serves a bead to an agent as work" must leave out a bead a
hold label holds, by "the short rule: filter on holds when deciding what to
DO". `gc sling` serves no such filter, and upstream tracks that as two open P1
bugs (below).

## The accommodation: gc sling pours whatever holds the bead

**The reason Gas City gives.** None for the behavior itself. Upstream's rule,
quoted above, says the opposite. Two open bugs track the break:

- gastownhall/gascity#7163, "a formula slung onto a blocked bead runs before
  its blockers close", whose fix is PR #9406: open, conflicting, last updated
  2026-11-22, +3143/−156 in 28 files.
- gastownhall/gascity#8832, "native execution admission loses current input
  readiness", whose fix is PR #9666: open, conflicting, last updated
  2026-12-09, +4012/−132 in 34 files. It withholds a workflow's steps while an
  input bead carries a dispatch-hold label, `hold:mayor` among them.

Neither fix is on main: GitHub's code search of the repository finds none of
`InputAdmission`, `SourceBlockers` or `graphLaunchBlockedBy`, the fixes'
symbols, against 17 files for `HasDispatchHold` as the control.

**How often it fires here.** The research counted it across the city's six rig
stores on 2026-12-31. A sling reached a polecat while a wait held its bead 6
times, 4 of them in this rig, and each cost one polecat session up to its work
gate, which cancelled the run and armed the bead. No sling reached a bead at a
status other than open. The build counted the held case again at
2026-12-31T02:37:45Z, over `gc bd list --label hold:mayor --all` in each store:
of 565 beads that carry `hold:mayor`, 2 carry a work pool's run, one in this
rig, closed on 2026-11-25, and one in another rig, and 189 carry the
proactive pool's run, which is a first reaction's by design. So the failure
is rare. Its cost is a bead whose work runs while it stays in the operator's
placement queue, and every agent had to read the bead's holds to avoid it,
which is the cost the send removes.

**The fix at the source** is PR #9666 with PR #9406, upstream's. This city
carries it as tk-zhc0s0z, an upstream finding at bd's deferred status. Once it
lands, the send's arm for a pool becomes the sling the send already makes
while nothing holds the bead, which the "Retires when" of the warrant
[Deferred dispatch residual](../../docs/warrants.md#deferred-dispatch-residual)
records. The send still refuses a held bead then, since a sling that waits for
the hold to lift would take the bead out of the operator's placement.

## The caller's own run

A formula step that hands its own subject on, as `mol-design-convoy`'s dispatch
step hands its subject to the refinery, runs inside a live run on that subject,
which the send would read as an earlier dispatch. The send reads that run
itself. `gc hook current --id-only` prints the bead the calling session last
claimed, which the claim protocol stamps on the session's own bead, and exits 1
for a call from no session as for a session that has claimed nothing
(`cmd/gc/cmd_hook_current.go`). That bead's `gc.root_bead_id` names the run it
was poured under. gctk's runtime adapter makes the call
(`gascity.Runtime.CurrentClaim`), so the caller passes nothing. Gas City renders
no variable that names a run's root into a formula: the bundled `core` formulas
use `{{convoy_id}}`, `{{base_branch}}` and inputs of their own, and none names
the root. `gc hook --claim --root` (`cmd/gc/cmd_hook_root.go`) scopes a claim to
a root and reads none.

## Why gctk

The send composes code gctk already holds: placement's read of an earlier
dispatch (`place.Dispatched`), the arm's admission, its arm and its hand-off
(`services/gctk/arm`), the wait's report (`wait.Report`) and the acceptance
lock (`recommendation.LockBead`). No script could reach them.
