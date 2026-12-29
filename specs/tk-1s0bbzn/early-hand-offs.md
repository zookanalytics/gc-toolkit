---
name: Hand-offs to a named agent written before the agent can act
description: The census tk-1s0bbzn made of the writers that hand the mechanik or a refinery a bead it cannot act on yet, with the evidence for each, what each writer does instead after this change, and the Gas City search behind the deferred hand-off the change adds to the arm. Read it when a named agent is nudged about a bead it cannot take, or before changing how work is handed to a named agent.
---

# Hand-offs to a named agent written before the agent can act

## The question

The operator, in conversation gc-woukr6 in the gascity rig on 2026-12-19, on
the reminders the mechanik could not act on: "the issue is the non-actionable
nudges, which means something is routed it can't act on, not that it shouldn't
get a nudge." Gas City's route reminder (core's `nudge-on-route`) is off in
this city, and gascity's gc-5c0na6 rebuilds it to nudge a session once for each
hand-off, a route or an assignee, with no readiness check. Once it runs here
(gc-spm9we turns it back on), each hand-off of a bead that still waits gives
the agent one nudge it cannot act on. This census names those writers.

## How the census was made

- **The event log.** `$GC_CITY_PATH/.gc/events.jsonl` and its archives held
  2026-12-12T22:03Z to 2026-12-20T00:30Z when read. A `bead.created` or
  `bead.updated` event carries the bead's status, assignee and metadata. A
  hand-off is an event whose `gc.routed_to` or assignee names a named agent and
  differs from the bead's previous event. That gave 186 hand-offs to the
  mechanik, a refinery, the keeper or the mayor, the beads first seen already
  handed over left out.
- **Waiting at the hand-off.** For each, `gc bd dep list <bead> --json` gave
  each `blocks` blocker's `created_at` and `closed_at`. A hand-off waited when
  a blocker created before it closed after it. A blocker created later is not
  counted, so an edge added after the hand-off onto an older blocker can read
  as a wait. 19 of the 186 waited: 2 routes to the mechanik and 17 assignments
  to a refinery.
- **Whether the agent could act.** The refinery's search
  (`services/gctk/refinery/next.go`, `Search.Next`) takes a bead past an ask or
  a conversation on its PR, which hold only the PR's merge, and leaves a bead
  any other wait holds. 11 of the 17 refinery hand-offs waited only on asks
  and conversations, so the refinery could act on them. The other 6 waited on
  a human gate or on an integration effort's members.
- **The writer.** The event's actor is the cache, so the writer comes from the
  session transcript that ran the command, the bead's `created_by`, or the
  code that writes that shape.

## The writers

| Writer | What it wrote | Instances, with evidence | After this change |
| --- | --- | --- | --- |
| The work skill, "Send a bead to a named agent", which told a writer that a bead that still waits takes the route alone (the mechanik) or the assignee alone (a refinery, the keeper). Every agent that hands work to a named agent reads it. | A route or an assignee on a bead a blocker or a gate still held. | tk-1tfzr71.252, 2026-11-27T19:41:15Z: the polecat implementing tk-1tfzr71.122 ran `gc bd dep add tk-1tfzr71.252 tk-1tfzr71.122 --type=blocks ... && gc sling gc-toolkit.mechanik tk-1tfzr71.252 --no-formula --no-convoy` (transcript `714471aa-e25e-4c1d-ab28-240f3aadc3b7.jsonl`, in the Claude project folder of `gc-toolkit.polecat-3`'s home). The route reminder then sent the mechanik "check for assigned work" seven runs in a row (gc-5c0na6's notes). tk-npkp7mk.10, 2026-12-17T08:04:36Z: the polecat on the investigation tk-npkp7mk.8 read the work skill at 08:00:32Z, filed the bead and a human gate on it (tk-97nmb7j, open until 2026-12-18T05:13Z), then ran `gc sling gc-toolkit.mechanik tk-npkp7mk.10 --no-formula --no-convoy` (transcript `f95e6689-c2a9-420e-8ed9-43f0127b93e3.jsonl`, in the Claude project folder of `gc-toolkit.polecat-2`'s home). gc-spm9we, 2026-12-20T00:27:09Z: routed to the mechanik by the sitting `gascity/gc-toolkit.gc-woukr6`, its `created_by`, while it waits on gc-5c0na6 (event log). tk-1tfzr71.184 (waited four weeks on tk-1tfzr71.174) and tk-1tfzr71.263 were routed the same way before the log's window, as tk-6u51vln records. | The skill hands every bead over with one command, `gctk bead arm <bead> --target <agent> --hand-off`, which hands a bead nothing holds over at once and arms the hand-off of one that waits, or with `gctk bead wait <bead> --for <blocker> --then hand-off --to <agent>` when it also makes the bead wait. |
| `gctk reaction dispose`, the blocked exit with `--then-assign` (first reaction). | The route or the assignee at once, with the nudge deferred to the blocker's close. | None in the window. The proactive prompt teaches the call, and `reaction/blocked_test.go` pins it. | The exit arms the hand-off, as `--then-route` arms a pool's dispatch. |
| `services/gctk/pr/handover.go`, `keepOwed`, and the landing order's other hand-over paths. | The refinery as assignee of a PR's bead whose changed head another wait holds, so that core's blocker-close nudge would reach it. | tk-1tfzr71.243 at 2026-12-13T14:20:46Z, under the human gate tk-i0ece4a until 2026-12-14T03:43Z; the refinery claimed it 44 s after the gate closed. tk-xecm6uv.1 at 2026-12-14T03:01Z (gate tk-6xt61zx) and 2026-12-15T10:17Z (gate tk-ow5t45m). tk-qy1fm8q at 2026-12-15T08:45Z (gate tk-utejr4u). gc-7jt7fb at 2026-12-19T12:41Z (gate gc-vgox1v). Each assignment came with the PR's record at `pull_request_head_changed` and a gate open, the shape `keepOwed` writes. | Unchanged here. `revalidate` and the requeue path in `pr/landing.go` write the same early assignee, and `Landing.owesMark` finds a bead owing the marker by that assignee, so the fix is a change of its own to the landing order: tk-ljrvzz7. Until it lands and the route reminder runs, each such hand-off gives the refinery one nudge it cannot act on, five in the census week. |
| `mol-design-convoy`'s setup-dispatch step. | The refinery as assignee of the subject, the landing bead, while it waits on its design child, its implementation child and its summary task. | tk-zlot608.21 at 2026-12-19T07:55:31Z, waiting on tk-zlot608.22, .23 and .24, all open when read. | The step arms the subject's hand-off to the refinery, which lands once the effort's beads and the summary task have closed. |
| `gctk branch`'s request to bring a branch current, which the work skill's "Bring a branch current" and an effort's bring-current file with `--waiting-on`. | A request filed assigned to the refinery and blocked by its waits in the same create (`branch.Branches.request`). | None in the window. | A request whose wait is still open is filed armed to be handed to the refinery, and one whose waits have all closed is assigned at once. |
| `skills/work/integration-effort.md`, step 6. | The refinery as assignee of an effort's landing bead while it waits on each bead of the effort. | None in the window. tk-1tfzr71.174's landing was handed over before it. | Step 6 arms the landing bead's hand-off to the refinery. |

The rest of the 186 hand-offs had nothing holding them, or only an ask or a
conversation the refinery takes the bead past. Each blocker read as a
conversation is a task assigned to the alias of its own id, the shape
`conversation.IsCandidate` reads.

## What still tells an agent of a bead

A bead handed over once it can be worked draws Gas City's own nudges as
before. Core's `cascade-nudge-on-blocker-close` nudges a bead's assignee, or
else its route, once no blocker holds it. A bead whose hand-off is armed has
neither while it waits, so the blocker's close nudges nobody, and the
deferred-dispatch pass that hands it over nudges the agent. That pass runs on
the order's cadence, so the hand-off lands within one cadence of the wait
clearing (`orders/deferred-dispatch.toml`).

## Gas City search for the deferred hand-off

The change grows the arm with a hand-off that pours nothing. Read at
`gastownhall/gascity` main 77fde84e822c (2026-12-19):

- **`gc sling`** routes a bead at once, through the target's `sling_query`, and
  its `--nudge` flag (`cmd/gc/cmd_sling.go`, "nudge target after routing")
  nudges right after. Nothing in `internal/sling` or `cmd/gc/cmd_sling.go`
  reads the bead's readiness before the route. The open fixes for a formula
  slung onto a blocked bead (gastownhall/gascity#7163 and #8832, PRs #9406
  and #9666, the arm's warrant in `docs/warrants.md`) hold a poured workflow
  until its input bead is ready, and a route that pours nothing has no
  workflow to hold.
- **`nudge-on-route`** (`internal/bootstrap/packs/core/assets/scripts/nudge-on-route.sh`)
  nudges the target a bead is already routed to. It hands nothing over.
- **`cascade-nudge-on-blocker-close`**
  (`internal/bootstrap/packs/core/assets/scripts/cascade-nudge-on-blocker-close.sh`,
  `still_held`) nudges a dependent's assignee, else its route, once no blocker
  holds it. It reaches only a bead handed over already, which is the early
  hand-off this change removes.
- **bd** holds a bead out of the ready set while a `blocks` edge or a gate
  holds it, and `bd defer --until` holds one until a time. Neither writes an
  assignee or a route when the hold ends.

So Gas City can hand a named agent a bead at once, or tell an agent of a bead
it holds already, and nothing hands one over once its wait clears. The arm
already starts a pour once nothing holds a bead
([warrants.md](../../docs/warrants.md#deferred-dispatch-residual)), and the
hand-off is the same wait with a route or an assignee at its end. It retires
with the arm, or sooner if Gas City routes a bead to a named agent once it is
ready.
