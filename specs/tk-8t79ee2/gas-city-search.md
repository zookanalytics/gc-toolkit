---
name: Gas City search for when an observation's feedback was given (tk-8t79ee2)
description: The primitives searched in bd and Gas City for recording when an observation's feedback was given, the capture-lag measurement that decides which capture records it, and what dating by it does to the recurrence counts. Read it when reviewing obs.given_at, or before dating feedback by any other field.
---

# Gas City search for when an observation's feedback was given

The change adds one metadata key to the observation, `obs.given_at`, the time
its feedback was given. The miner writes it, and the recurrence report
(`assets/scripts/learning-recurrence.sh`) dates each event by it.
`lifecycle/lifecycle.toml` registers the whole `obs.*` namespace in its
`[metadata.learning]` table, so the key has no entry of its own there. The
search read `gastownhall/beads` at v1.3.4, the release the city's bd is built
from (`bd version` prints 1.3.4), and `gastownhall/gascity` at e38ce9cc55d1,
the commit the city imports its core and bd packs from (`gc import list`), on
2026-11-29.

## Record when a bead's subject happened, apart from its filing

**bd's issue fields: not covered.** The times on `Issue` in
`internal/types/types.go` are the bead's own. The store sets `CreatedAt` when
it takes the bead, and `bd create` takes no flag that sets it
(`cmd/bd/create.go`). `UpdatedAt`, `StartedAt`, `ClosedAt` and `CompactedAt`
record the bead's changes, and `LeaseExpiresAt` and `HeartbeatAt` a claim's
lease. `DueAt` and `DeferUntil` schedule work (`bd create --due`, `--defer`),
and a deferred bead is hidden from `bd ready`. `ExternalRef` holds a
reference, such as `gh-9`, and no time. None of them records when an outside
event happened. A time written into a schedule field would mean something
there that no reader of that field means.

**bd's provenance log: the primitive for an event's own time, and not
covered.** `ProvenanceEvent` in `internal/types/types.go` keeps an event's
time apart from its ingest time: "OccurredAt (event-time) is distinct from
CreatedAt (ingest-time): a producer may record a fact after it happened."
`bd provenance record --at` writes it. Two things keep it from covering the
need. Its kinds are a closed set of steps in a bead's work (`knownProvKinds`
in `internal/storage/issueops/provenance.go`: cut, claim, suspend, resume,
handoff, commit, land, used), and the record path rejects any other, so
feedback given on a review post has no kind. And the log is read one bead at
a time (`bd provenance log <issue-id>`) or one ref at a time
(`bd provenance by-ref <ref>`, both in `cmd/bd/provenance.go`). The report
reads each store's observations, metadata included, in one `bd list`, so the
log would turn 7 reads into one per observation, some 3,400 on 2026-11-29.

## Gas City's event log: not covered

`Event` in `internal/events/events.go` carries a `Ts`, which the recorder
stamps when the caller leaves it zero (`internal/events/recorder.go`). Its
`Recorder` is best-effort: "a FileRecorder silently drops the event on a
cross-process lock timeout or a write failure". `gc events` lists and watches
the city's own events, and records none for a caller. A review post is not
one of the city's occurrences, and a record that can be dropped cannot hold a
time the metric counts by.

## So the observation carries the time

The time is a field of the observation, beside `obs.provenance`, the key that
names the post. bd's metadata is where a bead kind keeps its own fields, and
`bd list` returns it with each row, so the report reads the time in the
listing it already makes.

## Which captures record it

Read on 2026-11-29 from every store, 3,414 observations in 7 stores, and from
GitHub. 2,077 observations are keyed to a review post, on 483 pull requests.
GitHub returns a time for 2,065 of them, read by the miner's own rule for a
post's time (`gc_city_posted_at` in `assets/scripts/pr-post.sh`): a review's
submission, an inline comment's review's submission, and a conversation
comment's creation. A key that names a review as a comment, which some
self-reports carry, resolves to the review. No review id equals a comment id
among the 9,933 posts those pull requests hold, so that resolution cannot pick
the wrong post.

The capture lag is `created_at` minus the post's time.

| capture | observations | median lag | over a day | over a week |
|---|---:|---:|---:|---:|
| miner | 1,681 | 122.7 h | 1,502 | 728 |
| self-report | 364 | 0.8 h | 12 | 2 |
| operator fast path | 20 | 2.3 h | 4 | 0 |

The miner's captures are the late ones. Its order runs every 48 hours in each
rig, and a rig's first run back-fills the month before it. The miner already
holds each post's time when it files, so it records it. On 2026-10-19 the
miner filed 651 observations, 638 of them in one rig's back-fill, of posts
made from 2026-09-09 to 2026-10-18. The next day another rig's first sweep
filed 114, of posts made since 2026-05-26.

The self-report and the operator fast path file in the turn that brings the
feedback, a median of under an hour after the post for a self-report. So this
change leaves their capture instructions, which every agent's prompt carries,
as they are, and they record no time. A self-report of an outside post still
takes the post's time from the miner's capture of the same post, which the
miner files for every outside post, because the report dates an event by the
earliest time any capture of its post records.

Twelve review-post observations stay dated by their capture. Five are vetoes
(`:veto`), whose PR's latest close can follow the veto's capture. Six carry a
key that names no post id. GitHub no longer returns the post of one.

## What dating by it does to the counts

The report on this branch ran on 2026-11-29 over the live stores. Each
observation's listing carried the time the dating pass writes, added by a
wrapper around `gc` that wrote nothing to a store. On the stores as they stand,
where no observation carries the key yet, the branch's report equals main's.

| rule | adopted | main | dated |
|---|---|---:|---:|
| tk-prvea | 2026-10-08 | 128 | 100 |
| tk-vbyak0 | 2026-08-27 | 52 | 31 |
| tk-0rhvews | 2026-10-07 | 17 | 10 |
| tk-xgaeo | 2026-08-26 | 56 | 53 |
| tk-uzkg2c | 2026-08-26 | 97 | 94 |
| tk-b80kkz | 2026-08-26 | 59 | 57 |
| tk-0slk80 | 2026-09-23 | 14 | 13 |

Every other measurable entry keeps its count, and 27 of the 29 still recur.
65 events leave a count, and 64 of them are miner captures. tk-prvea loses 24
events from the 2026-10-19 back-fill and 4 from the 2026-10-20 sweep. tk-0rhvews
loses 6 from the back-fill and one capture made two days after its post.
tk-vbyak0's 21 are all from the 2026-10-20 sweep.

tk-v32d2u (adopted 2026-10-06) keeps 30. Each of its ten observations from the
2026-10-19 back-fill has a self-report of the same post in the same pattern,
filed before the back-fill, and the report has counted each such pair as one
event dated by the self-report since #1691. Its five posts made before its
adoption were self-reported before its adoption too, so they already do not
count.

tk-zlot608.16 dates the observations filed before the miner records the time.
It waits on this change and starts once it lands.
