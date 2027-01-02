---
name: Gas City search for evaluating an epic ahead of its review
description: The search the arch check asks for before the evaluate-before-review flow adds a cooldown order, a command in gctk's epic domain and the epic-evaluation task kind with its tracks edge. What Gas City and bd ship for finding the epics whose next move is a ruling, starting an agent on each and recording that one ran, read at named upstream commits, and why the flow composes a cooldown order, the shared standing reader, a task bead with a tracks edge, and gc sling. Read it when building a unit of the flow, or when checking whether one can move onto a Gas City or bd primitive.
---

# Gas City search for evaluating an epic ahead of its review

The design in [epics-evaluated-before-review.md](epics-evaluated-before-review.md)
adds operational surface once its units land: a cooldown order in each rig, a
command in gctk's epic domain, and a task kind, `task_kind=epic-evaluation`,
tied to its epic by a `tracks` edge. So the arch check asks what Gas City and
bd already ship for the need
([review-arch.md](../../docs/review-arch.md#the-checks), check 1), and the
units that build the surface rest on this search.

## The need

- On a schedule, find in one rig's store each epic whose next move is the
  operator's ruling, as the board counts it.
- Start an agent on each, once for each time the epic's work has all closed,
  and not while a conversation on the epic is open.
- Tell later whether an evaluation is running, or has closed since the epic's
  last close.
- Show the evaluation to the review's sitting and to the board.

## Where the search looked

Each was read on 2026-12-30:

- Gas City at upstream main `afadc0cd46` (gastownhall/gascity, 2026-12-29).
- bd at v1.4.2 (`581c4b783230`, gastownhall/beads), the build the city runs,
  read from that tag's source of the Go module `github.com/steveyegge/beads`.

## What each one does, and what it covers

**Event orders.** `internal/events/events.go` defines `bead.created`,
`bead.closed`, `bead.deleted` and `bead.updated`, and no event for the close of
an epic's last member. A trigger answers with `TriggerResult`
(`internal/orders/triggers.go`), which carries `Due`, `Reason`, `TimedOut`,
`ReadFailed` and `LastRun` and nothing from the event. The exec environment an
order gets (`orderExecEnvWithError` in `cmd/gc/order_store.go`) names no event
and no bead, and its channel for values set at dispatch, the dispatch vars, is
empty for an order a trigger fires ("Auto-triggered orders carry no args
channel", `cmd/gc/order_dispatch.go`). The orders tutorial
(`docs/tutorials/07-orders.md`, "Trigger types") says that an event order that
has never run fires only on events recorded after the orchestrator started,
and that delivery is at least once. So an order on `bead.closed`
would fire on every close in the rig and read the store each time to find the
epics due. It would also need a reconcile order beside it for the closes it
missed, as the pack pairs `orders/mail-notify-on-send.toml` with
`orders/mail-notify-reconcile.toml`. It covers no part of the need that a
schedule does not.

**Condition orders.** The tutorial's `condition` trigger runs its check on
every tick, synchronously, bounded by `check_timeout`, 10 seconds by default,
and asks that the check be kept fast. A check that read a rig's store to find
the epics due would delay every tick. A cooldown exec reads the store once per
interval and files nothing when nothing is due.

**Cooldown orders.** A `cooldown` order runs its action once `interval` has
passed since its last run, and a rig-scoped order registers once in each
importing rig (the tutorial, "Trigger types" and "Order scope"). The sweep
composes this, as `orders/proactive-scan-sling.toml` does for first reactions:
an exec line that names gctk, the rig's store through `GC_RIG_ROOT`, and a
timeout, with a deadline inside it that the sweep keeps. The tutorial says an
exec that overruns its timeout is killed ("Timeouts"), and a kill partway
through a sling would cut its pour short.

**bd's epic status.** `bd epic status --eligible-only` lists the epics whose
children have all closed. It named the same 12 epics as the board on
2026-12-30. It reads no park, no conversation and no evaluation, so it answers
the half of the first test that bd can, and none of the rest. The sweep reads
the board's shared reader instead, `standing.Read` over one listing of the
rig's store, as `gctk bead stands --db` does
(`services/gctk/internal/cli/beadstands.go`). That way the board, the po's
listing and the sweep agree on the set row by row, and the reader's park test,
`Reading.Parked`, leaves a parked epic out. `bd epic close-eligible` closes
those epics, which [epics.md](../../docs/epics.md#how-an-epic-closes) rules
out.

**gc sling.** `gc sling <target> <bead> --on <formula>` routes a bead to a pool
on a formula, and Gas City refuses a second live run of the same formula on a
bead (`checkLegacySourceWorkflowConflict` in `internal/sling/sling_core.go`).
Each evaluation is a new task bead, so that refusal does not keep the sweep
from filing a second evaluation, and the sweep's own tests do. `gc sling` given
text creates a task with a title and, through `--stdin`, a description, and
none of its flags sets a label, a metadata key or an edge on that task
(`gc sling --help`), so the sweep files the task with bd and slings it by its
id. Slinging the formula on the epic itself is ruled out twice. Gas City's
demand predicate leaves a routed epic out of a pool's work
(`cmd/gc/demand_serve_predicate.go`), and `mol-polecat-report`'s write-report
step closes the bead it runs on.

**bd's edge types.** Among bd's non-blocking types (the `DependencyType`
constants in `internal/types/types.go`) are `tracks`, "Convoy → issue tracking
(non-blocking)"; `relates-to`, "Loose knowledge graph edges", and `related`,
which bd keeps as a type of its own though the two read as synonyms
(`issueops/treewalker.go`); `validates`, "Approval/validation relationship";
`caused-by`, "Triggered by target (audit trail)"; and `discovered-from`. The
evaluation tracks its epic:

- Gas City's convoy readers act on a tracker only when it is a convoy, and
  skip any other kind (`trackingConvoys` in `internal/convoy/membership.go`,
  which the autoclose that follows a close reads through
  `TrackingConvoysForItem`). Its walks of an order's or a workflow's
  descendants follow a `tracks` edge only out of a bead whose type or keys
  mark it as part of a workflow (`orderWispMayHaveGraphDependents` in
  `cmd/gc/order_dispatch.go`, `mayHaveGraphDependents` in
  `internal/storebinding/beads_adapter.go`), and neither an epic nor an
  evaluation task carries such a mark. A conversation already tracks the bead
  it is about by the same edge.
- The pack's readers tell a tracker's kind before they act on it. `waits` takes
  only a convoy for a run (`runsWorking` in `services/gctk/waits/run.go`). The
  readers of conversations, the shared reader's kind and the first reaction's
  refusal among them, take only a task whose assignee is `human` or names the
  task's own id (`conversation.IsCandidate`), which a polecat's alias never
  does. `gctk bead read` lists every tracker as `tracked-by`, so the review's
  prime shows the evaluation with no change.
- `relates-to` is symmetric, and `bd show` prints `related` with it, so
  neither would say which bead evaluates which.
- `validates` reads as the approval that the operator's ruling gives, which an
  evaluation must not claim.
- `caused-by` has no reader in the pack or in Gas City, so neither the prime
  nor the board would show the evaluation without new reads.
- `parent-child` would make the evaluation a member of the epic, so the epic
  would have open work while it ran, and its close would become the epic's last
  close.

**bd's issue types.** bd's `decision` type is a record of a decision made,
whose sections are "Decision", "Rationale" and "Alternatives Considered"
(`RequiredSections` in `internal/types/types.go`), and the shared reader takes
an open decision for a question a person owes (`askOf`, `KindDecision`). An
evaluation filed as one would put a second ask beside the epic's ruling row.
bd's `spike`, a "Timeboxed investigation to reduce uncertainty", fits an
evaluation's work as well as `task` does. The pack decides a bead's role from
`task_kind` and not from its type (`lifecycle/lifecycle.toml`), so the
evaluation stays a task, as the trial ran it, with `epic-evaluation` beside
`rework` and `observation` in that key's vocabulary.

**A key on the epic.** A time key in the manner of `epic_weighed_at` could
record when an epic was last evaluated. The task and its edge already carry
both answers the sweep needs, in bd's own fields: the task's status and its
close time. A key would mark the epic itself, which the pack's convention
avoids ("No key marks an epic as reviewed", `lifecycle/lifecycle.toml`).

## What the change composes

- A cooldown order in each rig, whose exec line names gctk.
- The shared standing reader for the ruling ask and the park, `standing.Read`
  and `Reading.Parked`, over one listing of the rig's store.
- bd's create of a task that carries `task_kind`, its label and a `tracks` edge
  onto the epic, and bd's status and close time to read it back.
- `gc sling` of the task to the rig's polecat pool on `mol-polecat-report`.
- `gctk bead read`'s `tracked-by`, for the review's prime.

## Whether it is a pack noun

No. Every state the flow reads is a platform object, or bd's own field on one:
the task, its edge, its status and its close time. The order is config, and the
command is glue that composes native calls
([foundation.md](../../docs/foundation.md#boundaries), tests 1 and 3). The kind
is a value in the pack's existing role key. An evaluation stands in for no Gas
City primitive, because it is a bead slung to a pool on a formula, which is Gas
City's own flow. An ask carries a warrant because it is a request that no pool
claims, held for the run already on a pull request
([warrants.md](../../docs/warrants.md#asks)). The proactive scan's order, the
pattern the sweep follows, carries none. So no unit lands a warrant for the
flow.

## What it leaves in place

The create and the sling are two writes, because `gc sling` sets no label, key
or edge on a task it files from text. When a sling fails after its create, the
task is open with no run, and the sweep's next pass slings it again: an open
evaluation that no live run works and nothing holds is one the sweep sends.

The flow avoids no Gas City behavior and works around none. It uses a cooldown
order as the orders tutorial describes one, and ends each pass inside the
order's timeout.
