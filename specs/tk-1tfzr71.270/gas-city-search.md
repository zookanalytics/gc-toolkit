---
name: Gas City search for when a PR's bead records why its head went back
description: The Gas City behavior the landing order's hand-over accommodates, core's spawn-storm-detect, read at a named upstream commit and measured against this city's alerts, with what was searched, the fix at the source and the bead that carries it. Read it when changing when the PR record writes rejection_reason, or when the arch check asks for this change's record.
---

# Gas City search for when a PR's bead records why its head went back

Read on 2026-12-04 at `gastownhall/gascity` main a34ec57617, and Gas Town at
`gastownhall/gascity-packs` 7f86098c04ea. Measured in this city on 2026-12-04
between 09:03Z and 09:06Z.

## The behavior accommodated

Core's `spawn-storm-detect` order runs
`internal/bootstrap/packs/core/assets/scripts/spawn-storm-detect.sh` on a
5-minute cooldown. Its step 3 reads the ready, unassigned beads of every store
through `gc ready --unassigned`. It counts a bead that carries a non-empty
`rejection_reason` or `recovered` each time the bead's `updated_at` differs from
the one the last sweep saw there, and at a count of 2 it mails `human`
"SPAWN_STORM: bead <id> reset 2x". A count lasts until the bead closes.

The city runs that copy. `gc order show spawn-storm-detect` names the core pack
in the city's repository cache as the order's source, and the script there has
the same sha256 as main's. Upstream last changed the script at 6cf1cccd64
(2026-11-17), and its counting is the same at 19bfa91c2a (2026-11-07).

## The reason Gas City gives, tested here

The script's header says it finds "beads stuck in a recovery loop", counting "a
bead each time it comes back to that pool carrying recovery or rejection
metadata". Its mail says "This likely indicates a polecat crash loop on this
specific work."

The city store's `wisps` table holds 45 SPAWN_STORM messages, from
2026-11-11T19:37Z to 2026-11-29T23:46Z, and none after. For each of the 18 from
2026-11-18 on, the bead's row at the alert is the `old_value` of the first event
that `gc bd history <id> --events --json` lists after the alert. All 18 rows
read open, assigned to nobody, routed to no pool (`gc.routed_to` empty), at
`merge_result` `pull_request_head_changed`, with the landing order's
`rejection_reason`: "PR head changed after refinery validation (<validated> ->
<found>); quality gates must run again". This record does not classify the 27
earlier alerts.

That row is the state the landing order's requeue leaves while a review run
attached to the bead, or a withdrawal open on it, holds the head from the
refinery (`sendBack` in `services/gctk/pr/landing.go`). Gas City's generic pool
demand is "ready work with `assignee=""` and `gc.routed_to=<target>`"
(`engdocs/architecture/dispatch.md`), so a bead routed nowhere is in no pool,
and none of the 18 came back to one. The detector counted writes made while the
bead waited, such as the PR watch's, so its stated reason does not hold for
them.

The failure is live. At 09:03Z the detector's ledger
(`.gc/runtime/packs/core/spawn-storm-counts.json` in the city) counted 16 beads.
PR beads at a changed head were among them at a count of 1, and the next hold
of one of them takes it to 2.

## What was searched

- **A hold the detector does not read.** It reads ready, unassigned beads, so a
  bead assigned to someone, or one that is not ready, is not counted. Assigning
  the bead is not open, because Gas City retires a review run whose input bead
  is assigned to an agent outside it (`workflowInputMembersSettled`, read for
  [tk-1tfzr71.209](../tk-1tfzr71.209/gas-city-search.md)). A blocked status
  would keep the bead out of `gc ready`, as it keeps a waiting PR's bead out,
  but every reader of the record holds a head-changed bead open: the landing
  order decides a blocked bead only at pending or merged, and the scripts and
  docs that read the record pair `pull_request_head_changed` with open.
- **The detector's setting.** Its one setting is `SPAWN_STORM_THRESHOLD`, set
  through an order override's `env`
  ([tk-1tfzr71.158's search](../tk-1tfzr71.158/gas-city-search.md#the-reworks-own-key-rework_reason)).
  A higher count delays the mail and cannot tell a write to a waiting bead from
  a return.
- **Gas Town's record.** `requeue_changed_open_head` and
  `recover_incomplete_open_marker` in
  `gastown/commands/pr-merge-reconcile/run.sh` write `rejection_reason` only in
  a write that also assigns the bead to `$GC_AGENT`, so a Gas Town bead never
  waits unassigned with one.

## What the change composes

No key, value, state or bead kind is added. `rejection_reason` keeps its
declared meaning, why the work was sent back to the refinery, and the record
writes it only in the write that hands the bead to the refinery (`Settle` in
`services/gctk/pr/record`), as Gas Town does. While a run or a withdrawal holds
a changed head, `pr_head_sha` and `observed_pr_head_sha` say the head changed,
and the bead carries no reason.

## The fix at the source

The detector counts any write to a waiting bead that carries either key, where
its stated reason is a bead that comes back to its pool. A detector that counts
only a return is ask 4 in section 14 of
[tk-1tfzr71.158's design](../tk-1tfzr71.158/design.md). The rows it reads cannot
tell a return from another write, since a bead claimed and reset between two
sweeps and a bead written while it waits both end open, unassigned and with a
new `updated_at`. So the fix needs either a key that only a return writes, set
on every path that returns a bead to a pool, or a read of each candidate bead's
events since the last sweep. That design says Gas City's own releases write
neither key today. Either way it changes core's detector, and the first changes
Gas City's release paths as well.

gc-m0ntdv, a bead in the city's Gas City rig held for placement, carries the
detector's fix. Its notes hold this measurement and ask 4 as a direction beside
its own, a higher count or a time bound. The alerts that remain once this
change lands are the count that decides it.
