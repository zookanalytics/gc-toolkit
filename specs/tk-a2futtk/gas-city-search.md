---
name: Gas City search for setting an idea aside
description: The Gas City and bd primitives searched for the po's set-aside, a held idea that leaves the po's queue with the question that would decide it and comes back on a date or at a portfolio sync, and the record of the po's queue read moving from Gas City's listing to bd's. It says what each search found at a named upstream commit, which primitive the set-aside composes, Gas City's reason for folding bd's statuses with its test in this city, why that fold is no fault for this need, and how fast bd's own wake returns a dated deferral here. Read it when changing how the po's queue is read or how a bead is set aside, or when the arch check asks for the search.
---

# Gas City search for setting an idea aside

Read on 2026-11-29 at `gastownhall/gascity` main 3c50c8bcfa9b, in the city's
clone fetched that day, and at bd v1.3.4 (`gastownhall/beads` tag v1.3.4), the
build the city runs: `gc bd version` prints `bd version 1.3.4`.

## The need

The po sets an idea aside when it serves the rig's goals, waits on nothing, no
open epic covers it and nothing would file it again if it mattered. Set aside,
it leaves the po's queue, costs nothing while it waits and keeps the question
that would decide it. It comes back by itself on a date that means something
for it, or else at the po's next portfolio sync, which reads it at a line.
While it is set aside, no worker or first reaction is offered it, and the
board does not show it as new work waiting for the operator.

## What was searched

- **bd's deferral, which the set-aside composes.** `bd defer --help`:
  "Deferred issues are deliberately set aside - not blocked by anything
  specific, just postponed for future consideration. Unlike blocked issues,
  there's no dependency keeping them from being worked. Unlike closed issues,
  they will be revisited." With a date: "A defer WITH a date is a snooze: once
  --until passes, the next ready-front read returns the issue to open
  automatically (same shape as 'bd undefer')." Without one: "it stays deferred
  until someone runs 'bd undefer'." `--reason` is "appended to notes": both
  write paths, `cmd/bd/defer.go` and `cmd/bd/defer_proxied_server.go`, append a
  newline and the reason to the bead's notes, and `--until` takes a plain date
  such as `2025-01-15` (`timeparsing.ParseRelativeTime`). bd's ready query
  leaves out a deferred bead, and `uow.WakeExpiredDefersAdvisory` returns each
  deferral past its date to open before a ready read, a `--ready` list and a
  claim (`internal/storage/uow/issue_reader.go`, `ready_claimer.go`). A plain
  `bd list` wakes nothing. This covers the need whole: the status, the date,
  the reason in the notes, the return on the date and the return by hand. The
  set-aside keeps the bead's `hold:mayor` beside it, so the bead is unplaced and
  the po's when it comes back. bd's own word for the status is "set aside", so
  the pack defines no state of its own, and the set-aside needs no warrant
  ([foundation.md](../../docs/foundation.md), Boundaries, 2).
- **A park, which does not fit.** The pack's park, `gctk bead park`, is a
  `blocks` edge onto a gate titled with what releases it
  ([steering.md](../../docs/steering.md#a-park)). It is a wait, and an idea
  waits on nothing. A dated park needs a timer gate. bd's gates support the
  `timer` await type (`bd gate --help`) and Gas City's core
  `assets/scripts/gate-sweep.sh` closes one, but `gctk bead park` files only a
  gate titled with its text, so a dated park would be new surface. A parked
  bead's status also stays open, so the queue read would have to read each
  held bead's waits to tell a parked idea from new work.
- **Gas City's hold labels, which do not fit.**
  `internal/beadmeta/hold_labels.go` defines "the two canonical hold:<value> bd
  label values", `hold:mayor` ("the required next actor is the mayor") and
  `hold:external`, and its dispatcher checks for their presence. A third value
  for an idea set aside would be a pack noun no Gas City reader knows.
- **`bd stale`, which does not fit.** It lists beads not updated in a number of
  days, a read with a standing period, which the course the operator accepted
  leaves out.
- **Gas City's listing, which the queue read leaves.** Below.

## Gas City's listing folds bd's statuses, so the po reads bd's

The po's queue read was `gc beads list --format=json`. `mapBdStatus` in
`internal/beads/bdstore.go` maps every bd status but `closed` and
`in_progress` to `open` (added in fefc972075, 2026-02-22, "Add dolt server
management and BdStore for beads-over-dolt"). `IndefinitelyDeferred`, in
`internal/beads/beads.go`, keeps a deferral the store records, and is
`json:"-"`. Its comment, added in 1d6b3179d5 (#8442, 2026-11-01), gives Gas
City's reason:

> No read surface exposes it, so the two projections of the same bead disagree
> by design: a direct .gc/events.jsonl reader sees the status="deferred"
> EncodeBeadEventPayload wrote, while the HTTP, SSE and --json surfaces
> re-project through this struct and report status="open" and
> is_blocked=false, with a defer_until that is null (a dateless deferral) or
> already past (a dated one the store has not woken) — signals that all read as
> "ready" for a bead ready deliberately excludes. An operator asking why a bead
> is not being picked up has nothing to read; giving the exclusion a derived
> read-only representation is a wire-design decision, not a consequence of this
> tag.

**Tested here, 2026-11-29T21:09:18Z to 21:09:29Z.** `gc beads list
--format=json` returned 1,777 beads from the city's seven stores, 1,752 of them
open and 25 in progress, with no other status. In gc-toolkit's store,
`gc bd --rig gc-toolkit list --json --limit 0` reported 164 deferred beads,
128 dated and 36 with no date. Gas City's listing reported all 164 as open.
The 128 dated ones carried `defer_until`, and the 36 others carried nothing
that tells them from open work. An idea set aside with no date is one of those.

So the po's queue read lists bd's own rows, `gc bd --rig <rig> list --json
--limit 0`, and leaves out each held bead whose status is `deferred`. The board
already reads bd's rows, through `services/gctk/internal/gcbd`, and takes the
same answer from `queue.SetAside`. `doctor/check-po-queue-only` keeps Gas
City's listing, because it judges every held bead, set aside or not, and the
fold lists a set-aside bead as open.

**No fault for this need.** Gas City's reason holds for what its listing is
for. Its scheduling reads three states and honors a deferral internally
(`normalizedBdReadState`, `bdstore.go`), so it serves no deferred bead to any
worker. bd's listing is the native read of bd's own status, reached through
Gas City's `gc bd` passthrough, so the po reads the status from the primitive
that owns it rather than working around Gas City. The gap Gas City's comment
names, that an operator cannot read on Gas City's own surfaces why a bead is
not served, is not on a surface this need reads. No upstream finding is filed
for it, and no fork patch is owed.

## How fast a dated set-aside comes back

bd's wake runs on a ready read or a claim, so a dated deferral returns to open
only once something reads its store's ready set after the date. Counted on
2026-11-29 from each rig store's events table, pairing each wake
(`actor = 'bd-defer-wake'`) with the last write of the bead's `defer_until`
before it:

- gc-toolkit's store holds 27 wakes since 2026-08-13. 23 came 0 to 10 seconds
  after their date. Three came together at 2026-11-24T20:55:19Z, about five
  hours after dates between 15:55Z and 16:01Z, and the store recorded no event
  of any kind between 15:56Z and 20:55Z, so nothing read it in that window.
  One came on 2026-08-13, eight days after its date, as the first wake the
  store records. None came before its date.
- One other rig's store holds 4 wakes, each 0 to 4 seconds after its date.
- No other store holds any.

At 20:48:11Z no store held a dated deferral past its date. So a dated
set-aside is back in the queue within seconds of its date while its store is
read, and otherwise at the first read once it is, and the po's read, a plain
list, needs no date logic of its own.
