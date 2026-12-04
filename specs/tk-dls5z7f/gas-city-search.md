---
name: Gas City search — a stuck prompt on the row of the work it holds up
description: The search behind the helm board naming each stuck prompt on the row of the work it holds up, through session.Stuck, standing's join and rigboard.ReadStuck. It covers Gas City's live list of the prompts sessions wait at and its per-session form, the pending events and the nudge_refused escalation, the dashboard's pending-decision alert, and the run keys the join follows, why none of them answers which row a stuck prompt holds up, what the read adds to a render, and what it leaves uncovered. Read it when changing how the board reads stuck prompts, or when a review asks why the board reads them as it does.
---

# Gas City search for tk-dls5z7f

Gas City is read at gastownhall/gascity main 7d17f8fcd8 (2026-12-04). A path
without a repository is Gas City's. The city runs the fork's gc, which is not
evidence here. The measurements are this city's, taken on 2026-12-04 between
18:14Z and 18:42Z.

The need: while a session doing the city's work waits at a prompt Gas City
escalated, the board's row of that work says it needs attention and names the
agent, how long it has waited, the prompt and the command that answers it. The
row reads as it did once the prompt is answered or its session is gone, and
nothing is written for either.

## The live list: GET /v0/city/{city}/pending

**Searched.** A Gas City read of the prompts sessions wait at now.

- `humaHandleCityPending` (`internal/api/huma_handlers_sessions_query.go`,
  routed in `internal/api/supervisor_city_routes.go`) answers one item per
  session with a pending interaction, `cityPendingEntry`
  (`internal/api/huma_types_sessions.go`): `session_id`, `request_id` and
  `kind`. It probes every session in state active or none at the read, up to
  `cityPendingProbeConcurrency` (8) at once, through `PendingByName`, which
  can capture a tmux session's pane (`probeCityPending`). A probe that
  fails leaves its session out and sets `partial`, with `partial_errors`
  naming it. The answer has no pages.
- `humaHandleSessionPending` answers one session's interaction whole
  (`GET /v0/city/{city}/session/{id}/pending`): its prompt, options and
  metadata.

**Why it does not cover the need alone.** The list names every prompt a
session waits at, and most clear inside the session's own wait, before the
work ladder escalates the seat. It names no bead the session holds. The board
composes it: it is the read that says a prompt still waits. A prompt answered
since the prompt alert's last pass, and one whose session is gone, which may
record no clear, are not on it, so the board names neither.

The per-session read is not used: the alert's ledger already holds each
prompt's text from `session.pending`'s payload, and the read would cost a
request per session.

## The escalation and the pending events

**Searched.** A Gas City record that links a prompt to the work its session
holds, and says the prompt outlasted the ladder's nudges.

- `work.escalated` with reason `nudge_refused` names the seat's session and
  the bead it holds (`bead_id`), and `session.pending` and
  `session.pending_cleared` carry each prompt and its clear. The prompt alert
  reads all three, and
  [specs/tk-npkp7mk.7/gas-city-search.md](../tk-npkp7mk.7/gas-city-search.md)
  cites each. The escalation is the only Gas City record that links a prompt
  to a bead.
- `SessionPending`'s comment (`internal/events/events.go`) gives the reason a
  clear can be missing: the announced set is rebuilt from the event log at a
  restart, and that "can miss the clear of an interaction outstanding when a
  clean stop parked its session", with `pendingwatch.RebuildSince` saying
  when.

**What the board takes from them.** The alert's ledger is its record of each
escalated prompt, with the agent, the bead and the prompt, and a stuck prompt
is the alert's open incident ([`session.Stuck`](../../services/gctk/session/stuck.go)),
so the mail and the board name the same prompts and the board writes no second
definition. Reading the events again would.

**The missing clear, measured.** In the week to 2026-12-04T18:41Z, the event
log holds 3 `session.pending` events, and each has a later
`session.pending_cleared` for the same session and request: 2 `resolved` and
1 `replaced`. No clear went missing in that week. The live list is read all the
same, because the board must stop naming a prompt once its session is gone,
whatever the log records. [What the read adds](#what-the-read-adds) gives its
cost. The missing clear is Gas City's documented
limit of its restart contract, not a fault the board works around, so it
carries no fix of its own here.

## The dashboard's pending-decision alert

**Searched.** A Gas City surface that already puts a waiting prompt before the
operator.

- `pendingInteractionToAlert`
  (`internal/api/dashboardspa/web/shared/src/pending.ts`) turns every pending
  interaction into a `pending-decision` alert with severity `attention`, which
  links to the session's agent page.

**Why it does not cover the need.** It shows every prompt, escalated or not,
to someone watching the dashboard, and names no work. The operator reads the
helm board, whose rows are the pack's ([bead-standing.md](../../docs/bead-standing.md)),
so no Gas City surface can say which row a prompt holds up.

## The join: from the bead a seat holds to the row

The escalation names the bead the seat holds, which is usually a step.
Standing follows it to the open bead that has a row
([`Reading.Prompts`](../../services/gctk/standing/standing.go)), through keys
Gas City writes and the pack's own:

- A step names the root it was poured under in `gc.root_bead_id`, read through
  `waits.StepRoot`.
- A live root names the convoy it was poured over in `gc.input_convoy_id`, and
  the convoy's `tracks` edge names the bead the run works, read through
  `waits.LiveRuns`, which standing already reads.
- Work a merge anchor carries, such as a rework, names its anchor in
  `anchor_bead`, the pack's key, and has no row of its own, so its anchor's
  row, the pull request's, is the one held up.

Gas City has no read that answers the work a step serves, and the board's one
listing already holds every bead and run the join reads, so it costs no read.
In the record this join was drawn from, the wait of 2026-11-29 held review step
tk-w0vnxy3, whose root tk-sbhdpoy was poured over convoy tk-c4c5iaj, which
tracks tk-zlot608.15, the pull request's bead.

## What the read adds

- This city's `GET /v0/city/{city}/pending` took 0.29 s to 0.43 s over 6
  reads, with 20 active sessions, and listed no prompt.
- `helm-svc board --json --rig gc-toolkit`, run four times from main's build
  (b6fb8f1116) and four from this branch's, alternated, took 6.75 s to 7.32 s
  on main and 6.80 s to 9.35 s on the branch. Each pair of documents was
  byte-identical, less `read_at`.
- `rigboard.Read` starts the list's read beside the store's and returns once
  both have, so a list read that outlasts the store's delays the board's read
  by the difference, up to the time limit of the supervisor's client
  (`source.NewSupervisorAPI`) or the read's own deadline, whichever ends
  first. The reads above measured a list that answered in tenths of a second,
  not a slower one.
- The ledger is one small file, read once per gather without the alert's lock:
  a pass replaces it whole by a rename.

The server reads the stuck prompts once per rig gather, so a page open on a rig
adds one read of the list each time its document's cache runs out
(`server.RigBoardTTL`), and `board --json` reads them once per run for every
rig.

## The record behind it

At 2026-12-04T18:00Z, the 168 hours before held 16 `nudge_refused`
escalations, all from one wait: a pool seat's session on 2026-11-29, holding
review step tk-w0vnxy3. None came after the prompt alert landed. The four long
waits of 2026-11-23 to 2026-11-29 held two review runs' rule-and-repair steps,
a pull request in review, one implement step, work with no pull request, and
one feedback-distiller run, which works no bead and holds up no row.

## What it leaves uncovered

- **A seat the ladder never escalates.** The ladder paces pool seats only, so
  a prompt in any other session is not stuck by this definition, as the
  alert's search says.
- **A prompt before its escalation.** The ladder's first escalation of a wait
  came 22 to 47 minutes after its prompt in the record, and the row reads as
  ordinary until then.
- **`gctk bead stands`, and what reads it, and the pull request's labels.**
  None is handed the prompts, so each reads the work as though no prompt
  held it up, while the board and the mail name it.
- **A read that fails.** A list or ledger read that fails names no prompt. The
  service logs why, and `board --json` says it on stderr. A session the list
  leaves out, because its probe failed, reads as answered until a read lists
  it. The alert's mail reaches the operator either way.
- **The cache.** A prompt answered since the rig's last gather reads on its row
  until the cache's time to live ends.
