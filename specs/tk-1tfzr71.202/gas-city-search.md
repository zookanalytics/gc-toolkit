---
name: Gas City search for the hand-over of a changed head another wait held
description: What Gas City does when a wait that is not a conversation or an ask stops holding a PR's changed head while a conversation or an ask stays open, why neither its demand nor its cascade nudge gives the refinery a turn then, how often the case stands in this city, and where the fix goes. Read it when changing or reviewing the hand-over in services/gctk/pr/handover.go, or when the arch check asks for the record.
---

# Gas City search for the hand-over of a changed head another wait held

Read on 2026-11-29 at `gastownhall/gascity` main 3c50c8bcfa. The search for
the wake itself, at the moments a requeue or a review run's end makes a head
the refinery's to take, is
[specs/tk-1tfzr71.165/gas-city-search.md](../tk-1tfzr71.165/gas-city-search.md).
This record covers a third moment it did not: a wait that is not a
conversation or an ask closes while one of them stays open.

## The need

A changed head on the pending record waits for the refinery's validation. A
human gate, or another wait that is neither a conversation nor an ask on the
PR, can hold the bead beside a conversation or an ask. The conversation and
the ask hold only the PR's merge, and the refinery's search takes the bead past
them (`gctk refinery next`). So once the other wait closes, the bead is the
refinery's to take, and the refinery needs a turn at that moment, while the
conversation or the ask is still open.

## What Gas City does at that moment

- **A session's demand.** An open bead assigned to a session is demand that
  wakes it only while the store reads the bead ready (`workBeadHasAwakeDemand`
  in `cmd/gc/compute_awake_set.go`). The conversation's or the ask's `blocks`
  edge keeps the bead from reading ready, so the other wait's close makes no
  demand.
- **Core's cascade nudge.** The core order `cascade-nudge-on-blocker-close`
  nudges a closed blocker's dependent only when no other blocker still holds
  it (`still_held` in
  `internal/bootstrap/packs/core/assets/scripts/cascade-nudge-on-blocker-close.sh`).
  The conversation or the ask still holds the bead, so the close nudges no one.
- **A session wait, or an event order.** As the earlier record found, a
  `gc session wait` on the refinery does not outlast the next `gc session wake`
  of it, and an exec order on `bead.closed` would be a second reader of the
  record beside the landing order. bd's events journal, which a reader of
  changes would need, is off in all seven stores (`gc bd --rig <rig> config
  get events-journal` read `false` for each on 2026-11-29), and gate tk-hydlgp3, ruled
  on 2026-11-22, has the landing order evaluate the saved state on each pass
  rather than read changes.

## Gas City's reason, tested here

The script gives its reason for `still_held`: "while a blocker holds it, its
assignee or routed target has nothing to do, and a nudge to an asleep seat
parked on it would wake that seat for nothing (it wakes on its own once the
dependent is ready)". That holds for a blocker that holds the work. It does not
hold for a conversation or an ask on a PR. The refinery has the head to
validate while either is open, and the bead never reads ready while it stays
open, so the refinery does not wake on its own.

How often the case stands here:

- **PR #268 in the gascity rig** (anchor gc-7jt7fb, read from the gascity
  store). Gate gc-515by8 closed at 2026-11-29T07:02:09Z, three seconds after
  its sitting filed rework ask gc-07pce9, and conversation gc-nb25cy stayed
  open. The review run that answers the ask, gc-8yptvp, was poured at
  14:14:26Z, 7h12m later, after unrelated demand gave the refinery a turn.
- **A census** at 2026-11-29T19:58Z over the seven rig stores. Each store was
  listed with `gc bd --rig <rig> list --metadata-field
  merge_result=pull_request_head_changed --status open,in_progress,blocked
  --json --limit 0`, and each bead with no marker was read with
  `gctk bead holds`. 15 beads, 13 in gc-toolkit and 2 in gascity, sat at a
  changed head assigned to the refinery with no marker. Human gates held 14
  of them, 12 of those gates review-loop-exhausted gates, and a task held the
  15th. None was held only by a conversation or an ask at that moment. Each
  would wait as PR #268 did if its gate closed while a conversation or an ask
  stayed open.

## Where the fix goes

The behavior is no Gas City fault: a `blocks` edge holds the work in Gas City
and in bd. Its reason fails here because the pack expresses a hold on a PR's
merge as a `blocks` edge onto the PR's bead. The fix at that source is a hold on
the merge that Gas City does not read as a hold on the bead's work. Then Gas
City's own demand and cascade nudge would give the refinery its turn. Every
reader and writer of a merge hold changes with it: the evaluator's own waits,
the refinery's search, the ask's filing, the conversation's edge and the
board's holds. tk-pe2jki8 carries it, held for placement.

Until then, the landing order keeps the record's marker while another wait
holds a changed head or a half-written record. Its pass already reads every
marked record from one read of the store, and it wakes the refinery once only
conversations and asks hold the bead (`services/gctk/pr/handover.go`).
