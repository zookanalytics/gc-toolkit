---
name: Gas City and human engagement (platform facts)
description: What Gas City offers for engaging a person, and how a session and its pane end, where upstream's docs leave it unsaid — human gates and the core orders that surface them, the primitives a conversation rides, where a question surfaces, the gc-roles worker contract, the idle ladder, max age, manual sessions, the folder a closed session leaves, the stop, the drain flag a drain-ack writes, the no-wake-reason drain, the backstops, the claim releases that keep a bead routed to `human`, where a failed start is recorded, and what an attach does to a session that is not running — each cited and dated. gc-toolkit's own model on these is human-engagement.md.
---

# Gas City and human engagement

This page states Gas City behavior only: the primitives a human
conversation can ride, and how a session and its pane end, where upstream's
docs do not already say it. Each section names its evidence and the date it
was read, and says where the city's gascity fork differs from upstream main.
gc-toolkit's own model on top of these — subjects, human gates,
conversations and the converse sittings that hold them, and the helm board —
is [human-engagement.md](../human-engagement.md).

## Scope

**Mandate.** Gas City's primitives for engaging a person, and how a session
and its pane end, as far as upstream's docs do not state them: what each
does, and when it was read.

**Boundaries.** gc-toolkit's model on top of them is
[human-engagement.md](../human-engagement.md). Routing and the claim predicate
are [gascity/routing-model.md](routing-model.md); agent variants and
session identity are [gascity/agent-types.md](agent-types.md). Upstream's
reference material is indexed by [gascity/README.md](README.md).
Facts here are dated; an undated claim is a bug.

## What upstream's docs already say

Read these first; this page does not restate them. Coverage checked
2026-10-19 against `gastownhall/gascity` at `1e05ae624`, and bd 1.3.1's docs.

- **Continuation groups at the claim**: the hook atomically claims one ready
  bead and preassigns its continuation siblings, held siblings excepted —
  [tutorial 06](https://docs.gascity.com/tutorials/06-beads), "How agents find
  work", and the
  [agent pools design](https://github.com/gastownhall/gascity/blob/main/engdocs/design/agent-pools.md),
  "Graph workflow continuity".
- **Blocking dependencies** hide blocked work from work queries — tutorial 06,
  and bd's `docs/core-concepts/dependencies.md`.
- **Human gates as bd commands** — `bd gate create`, `bd gate list`,
  `bd gate resolve --reason`, and a gated issue staying out of `bd ready`
  until the gate resolves — bd's `docs/cli-reference/gate.md`.
- **External messaging (`extmsg`)**: provider-neutral adapters registered per
  city, bindings to a session or a configured agent, `gc extmsg bind`,
  `handoff` and `unbind`, and the first turn of a conversation binding it —
  [connected clients](https://docs.gascity.com/guides/connected-clients) and
  the [CLI reference](https://docs.gascity.com/reference/cli), `gc extmsg`.
- **Pending interactions**: `GET /v0/city/{cityName}/pending` lists them and
  `POST /v0/city/{cityName}/session/{id}/respond` answers one —
  [API reference](https://docs.gascity.com/reference/api), "Pending
  Interactions".
- **Session config**: an empty `idle_timeout` disables idle checks;
  `assigned_work_defer_limit` caps the idle ladder's assigned-work defers;
  `max_session_age` is off when empty and idle-gated on a pending interaction
  or in-progress assigned work; `wake_mode = "resume"` reuses the provider's
  session key; `[daemon] wisp_ttl` purges closed wisps —
  [config reference](https://docs.gascity.com/reference/config), `Agent` and
  `DaemonConfig`.
- **`gc hook`'s flags** — `--claim`, `--drain-ack`, `--inject`, `--json`; no
  continuation-group filter — CLI reference, `gc hook`.
- **A `[[service]]` process is reverse-proxied under `/svc/{name}`** — config
  reference, `ServiceProcessConfig`, and the
  [pack spec](https://docs.gascity.com/reference/specs/pack-spec), §1.2.6.

## Human gates and the orders that surface them

A `type=human` gate is a bead with `await_type=human`. The core pack ships two
orders that surface open human gates, both looking only at open
`await_type=human` gates:

- `notify-on-human-gate-creation` fires on the `bead.created` event, with no
  cooldown, and notifies each gate once.
- `renudge-stale-human-gates` runs every 5 minutes, reminds a gate first once
  it has been open an hour (`GC_STALE_GATE_THRESHOLD`), then at most once an
  hour (`GC_STALE_GATE_RENUDGE_INTERVAL`).

Both resolve the recipient as the gate's assignee, then
`gc.deferred_assignee`, then `${GC_ESCALATION_RECIPIENT:-human}`, and send
`gc mail send --notify`: mail plus a nudge, the nudge skipped for `human`.

Nothing resolves a human gate but a person. The core gate sweep runs
`gc bd gate check` for `timer` and `gh` gates only, and bd's own gate
evaluation has no `human` case.

`gc.routed_to=human` has no core meaning: nothing claims or routes a bead
routed there, and the core nudge-on-route order simply fails to nudge a
target named `human`. The routed tier of the default work query excludes beads
*labeled* `human`, which is a different thing from that route. (The fork's
session-model doctor check exempts `gc.routed_to=human` from its stale-route
finding.)

*Evidence:* the core pack's `orders/notify-on-human-gate-creation.toml`,
`orders/renudge-stale-human-gates.toml` and their scripts,
`assets/scripts/gate-sweep.sh`, `assets/scripts/nudge-on-route.sh`;
`PoolDemandServeRulesForQuery` (`internal/config/workquery.go`); bd 1.3.1's
`evaluateGates` (`cmd/bd/gate.go`); read at upstream `1e05ae624` and the fork
`a319c2fd6` on 2026-10-19.

`bd gate create --type=human --blocks <bead>` adds one `blocks` dependency
from the bead it names onto the gate, so that bead leaves `bd ready` until the
gate closes, and it takes no assignee or metadata at create. Another bead that
adds its own `blocks` edge onto the gate waits on it the same way.
`bd gate resolve <gate> --reason` closes the gate with that close reason,
skipping the close checks, so anyone may clear it. On a gate already closed it
changes nothing, keeps the first reason, and still reports success with exit
0, so a resolver learns it lost a race only by reading the gate back. It
refuses a bead whose type is not `gate`. `bd ready` excludes gates, and a plain
`bd list` hides them unless `--include-gates` or `--type gate` is given.
`bd dep list <bead> --type blocks --json` lists what the bead waits on,
closed blockers included, and each row carries the far bead's `issue_type`,
`status`, `await_type`, `await_id`, `assignee`, `title` and `close_reason`; with
`--direction=up` from a gate it lists the beads that wait on it.

*Evidence:* bd 1.3.1 `cmd/bd/gate.go` (create 340-437, resolve 559-574),
`internal/storage/issueops/close.go` 339-384, `cmd/bd/dep.go` 917-1052,
`internal/storage/sqlbuild/ready.go` 16-22 and `internal/workapi/list.go`
433-434; a live `gc bd dep list --type blocks --json` on 2026-10-22, whose row
for a closed human gate carried its `close_reason`.

## What a conversation rides

A conversation is an ordinary task, and every fact it rests on is a bd or Gas
City behavior that predates it.

- **Its two edges hold nothing.** `bd create --deps "tracks:<bead>"` makes the
  new task track the bead, and `tracks` never blocks, cascades nothing and is
  outside the cycle check. `bd dep add <task> <gate> --type replies-to` is bd's
  link for conversation threading, from the reply onto the original. It
  affects no ready work and no close, and bd stores it with the reply, so an
  edge onto a gate in another store keeps the gate's id. The task's own
  `bd list --id <task> --json` row carries each edge's `type` and
  `depends_on_id` whichever store holds the far bead, while `bd dep list` of
  one bead leaves an edge whose far bead is in another store out of its JSON
  and names it only on stderr. Nothing in Gas City outside its tests reads or
  writes `replies-to`.
- **The hook claim finds a task assigned to the session.** The default work
  query's first tier finds the session's in-progress work, its second
  (`bd ready --assignee`) its open assigned work, and its third offers routed
  work, which is closed to a manual session whose alias is not its template's
  name. `gc hook --claim` claims under the session's alias, which is also the
  session's bd actor, and returns work it already holds in progress. The
  assigned tiers read `bd list` and `bd ready`, which leave gates out. The
  claim itself (`bd update --claim`) is a compare-and-swap that sets
  `in_progress`, the assignee and a lease, is idempotent for its holder, and
  refuses a bead another actor holds.
- **A guarded update moves a task between holders.**
  `bd update --if-assignee <holder>` applies only while the assignee still
  reads `<holder>`, checked inside the update's transaction, and a mismatch
  writes nothing and exits 13. An update that changes the holder, or moves the
  bead out of `in_progress`, drops the claim's lease.
  `gc bd release-if-current <id> <holder>` leaves the bead open and assigned to
  nobody.
- **An alias is a reservation.** `gc session new --alias <a>` reserves the
  alias under a city-wide lock, and refuses it while another session that is
  not closed holds it as its alias, its session name or its identity. A closed
  session does not reserve its alias, and a new session under it starts a fresh
  transcript and takes the in-progress work still assigned to the alias.
  `gc session close` releases no claim held under the alias, and
  `gc session list` with no state filter leaves a closed session out.
- **A task in a person's queue starts nothing.** Assigned work wakes only the
  session whose identity it carries, and an unassigned, unrouted bead wakes
  nothing, so a task assigned to `human`, which no session carries, starts no
  session. Core's orphan-sweep counts a bead `gc hook --claim` claimed in a
  manual session as unverifiable and leaves it, and an agent's default
  on_death runs for pool instances only.

*Evidence:* bd 1.3.1 `internal/types/types.go` 1259-1395,
`internal/storage/issueops/dependency_queries.go` 63-136 and 906-937,
`cmd/bd/create_deps.go` 145-153, `cmd/bd/dep.go` 370-411 and 1032-1046,
`internal/storage/issueops/claim.go` 91-352,
`internal/storage/issueops/update_cas.go` 34-59 and
`internal/storage/issueops/aggregate.go` 160-174; Gas City
`internal/config/workquery.go` 528-613 and 780-793, `cmd/gc/cmd_hook_claim.go`
502-512 and 797-910, `cmd/gc/cmd_session.go` 336-351 and 465-480,
`internal/session/names.go` 288-327 and 630-702,
`cmd/gc/build_desired_state.go` 1938-1950, `cmd/gc/assigned_work_scope.go`
382-431, `internal/beads/bdstore_conditional_release.go` 78-110 and core's
`orphan-sweep.sh`; read at upstream `1e05ae624` on 2026-10-20 and 2026-10-22
(specs/tk-0ur8r9p/design.md, "The platform this rides", records each line).
The session list's default filter, `sessionMatchesFiltersInfo` in
`internal/session/info_store.go` (286-289 at upstream `9f807760c` and 287-290
at the fork's `e03752646`), was read on 2026-11-05.

## Where a question surfaces

Gas City surfaces "a human is needed" at two tiers with different maturity:

- **A question inside a live session becomes a pending interaction.** The
  tmux runtime detects Claude Code's permission dialog in the pane, the API
  lists it per session and city-wide, and the dashboard ranks it: an
  attention queue with closed alert kinds (`pending-decision`,
  `run-needs-operator`, `run-thrashing`, `operator-mail`) and a "Needs you"
  section in the agents view, with a reason and a mapped action per row.
- **A human gate has no surface identity of its own.** No supervisor API
  object carries `await_type`, so no dashboard or API object represents a
  gate. A run blocked on a gate shows as "Blocked, awaiting operator", and the
  gate's mail surfaces as an `operator-mail` alert.

*Evidence:* `Tmux.Pending` (`internal/runtime/tmux/interaction.go`),
`humaHandleCityPending` and `humaHandleSessionRespond` (`internal/api`), the
dashboard's `web/shared/src/alert.ts`, `attention/agentNeedsYou.ts` and
`runs/blocked.ts`, and no `AwaitType` in the API or its OpenAPI schema; read at
upstream `1e05ae624` and the fork on 2026-10-19. The dashboard's ranking is in
no upstream doc.

## The `gc-roles` worker contract

The `gc-roles` pack in the gascity-packs registry ships a shared
`gc-role-worker` contract fragment. At the version both gascity refs pin in
`go.mod` (`33d3a430`), after a worker closes a claimed bead that had a
continuation group it continues only for work in that same continuation
group or with the same `gc.root_bead_id`, and otherwise drains. The roles
pack is absent from upstream's published docs.

*Evidence:* `gascity/roles/template-fragments/gc-role-worker.template.md` in
the gascity-packs module at `v0.3.1-0.20260617013242-33d3a430a67d`, read on
2026-10-19.

## A parent cannot be blocked by its own descendant

bd refuses a `blocks` (or `conditional-blocks`) edge from a bead onto its own
descendant, and onto its own ancestor:

```
Error: <parent> cannot be blocked by its descendant <descendant>:
blocked status cascades to descendants, so <descendant> would inherit
the block and never close
```

*Evidence:* `CheckBlockingHierarchyInTx` (`internal/storage/issueops/dependencies.go`)
and `DependencyHierarchyConflictError` (`internal/storage/issueops/errors.go`)
in bd 1.3.1, read on 2026-10-19. bd's docs name the error only in a design
note.

## `gc.session_affinity` gates the continuation backstop

`gc.session_affinity = "require"` is a necessary condition of the
controller's stalled-continuation backstop, which nudges a stalled graph.v2
continuation step back to the session already holding it; anything else
clears the pending nudge. Graph routing sets it only when a formula declares
a continuation group. The keys cleared together with it are
`gc.session_affinity`, `gc.continuation_group`, `gc.stranded`,
`gc.stranded_session` and `gc.stranded_assignee`
(`beadmeta.SessionAffinityMetadataKeys`), so clearing or rewriting the
affinity on a live step on its own silently disables the path that recovers
it. The keys' own doc comment still says nothing reads the affinity.

*Evidence:* `continuationRowCouldBeCandidate` (`cmd/gc/build_desired_state.go`),
the continuation backstop's revalidation (`cmd/gc/idle_nudge.go`),
`internal/graphroute/graphroute.go`, `internal/dispatch/drain.go`; read at
upstream `1e05ae624` and the fork on 2026-10-19.

## How a session ends

### The idle ladder

An agent whose `idle_timeout` is at or below zero is never registered with
the idle tracker, so its idle check answers false and the idle ladder never
runs for it. Named sessions with `mode = "always"` are exempt as well.

"Idle" means the terminal produced no output. For tmux the activity is the
latest `#{window_activity}`, minus the echo of gc's own `send-keys`; for
Claude on a non-ACP transport a content-based idle check can also fire. A
person reading a pane produces neither, so activity cannot tell attention
from abandonment.

When the idle timeout fires, `DecideIdleTimeout` walks its rungs in order.
Upstream's are: an active blocker, a pending interaction, assigned work, the
`min_active_sessions` floor, then stop. The city's fork adds an attachment
rung after the pending interaction: an attached terminal (`IsAttached`)
defers the stop on every tick it stays attached, and so does an attachment
probe that cannot tell. The defer has no cap, so an attached pane is never
idle-stopped; the ladder reaches its later rungs only once the terminal
detaches. Upstream's default reconciler has no such rung; only the opt-in v2
reconciler's stop fence checks attachment.

The assigned-work defer is capped: `assigned_work_defer_limit` (default 3)
consecutive defers on the same anchor bead, after which the next tick stops
the session with reason `assigned_work_exhausted`. At a 30-second patrol that
buys about 90 seconds.

After an idle-timeout or max-age kill the reconciler clears the pane's
scrollback (`ClearScrollback`), best-effort, after the kill; a drain-ack, a
close and other stops do not.

`[daemon] wisp_ttl` is unrelated to any of this: it purges closed wisp
records, never a session.

*Evidence:* `buildIdleTracker` (`cmd/gc/cmd_start.go`), `checkIdle`
(`cmd/gc/idle_tracker.go`), `rawSessionActivity` and `discountedActivity`
(`internal/runtime/tmux/tmux.go`), `DecideIdleTimeout`
(`internal/session/lifecycle_timers.go`), `attachmentHolds`
(`cmd/gc/worker_handle.go`), `defaultAssignedWorkDeferLimit`
(`cmd/gc/assigned_work_defer_tracker.go`), the stop path in
`cmd/gc/session_reconciler.go` and `cmd/gc/reconcile_effect_stop.go`,
`WispTTL` (`internal/config/config.go`) and `cmd/gc/wisp_gc.go`; read at
upstream `1e05ae624` and the fork on 2026-10-19.

### `max_session_age`

Only the legacy reconciler reads `max_session_age`: the tracker's one reader
is its tick, and the v2 reconciler has no max-age arm. There, only an agent with
a positive `max_session_age` is registered with the tracker.
`DecideMaxSessionAge` walks blocker, pending interaction and assigned work, then
stops; it has no attachment rung. So under the legacy reconciler a session whose
only defer is its assigned work restarts on the first tick after that work
closes, whoever is attached.

*Evidence:* `buildMaxSessionAgeTracker` (`cmd/gc/cmd_start.go`) and
`DecideMaxSessionAge` (`internal/session/lifecycle_timers.go`), read at
upstream `1e05ae624` and the fork on 2026-10-19; `shouldRestart`
(`cmd/gc/max_session_age_tracker.go`) and its one caller, in
`reconcileSessionBeadsTracedWithNamedDemand` (`cmd/gc/session_reconciler.go`),
read at upstream `9f807760c` on 2026-11-07.

### A stop the v2 reconciler makes waits while a client is attached

The v2 session reconciler runs each stop of a live runtime through a fence, and
the fence's attach leg holds the stop while a client is attached to the
session, or while the attach probe cannot tell. That covers the stop a
`gc runtime drain-ack` asks for, whether the session acks itself or an operator
acks it with `--operator`, and the idle stop. A held stop backs off, 10 seconds
doubling to five minutes, and goes ahead on the first attempt after the client
detaches. v2 has no forced stop, and its stop-outstanding alert stays quiet
while a client is attached. Only an explicit restart request stops through an
attached client. The legacy reconciler stopped an acked session under one.

A drain-ack's stop leaves the session's record open, with its state `drained`,
which `gc session list` shows as `asleep`. The core reaper's
`gc session prune --state drained` closes such a record, and never one an idle
sleep stopped, whose state reads `asleep` with sleep reason `idle`.

*Evidence:* `stopLegs` (`cmd/gc/reconcile_effect_stop.go`), `fenceDestructive`,
`stopFenced` and `attachLeg` (`cmd/gc/reconcile_session_fence.go`), `armAck`
(`cmd/gc/reconcile_arms_drain.go`), `armStop` (`cmd/gc/reconcile_arms_stop.go`),
`vetoBackoff` (`cmd/gc/allocator_backoff.go`), `escalateStop` and
`stopQuietHold` (`cmd/gc/reconcile_observe_v2.go`),
`v2SignaledStopHeldForAttach` (`cmd/gc/session_reconciler.go`) and
`TestFencedStopNeverKillsAttached` (`cmd/gc/reconcile_effect_stop_test.go`),
read at upstream `9f807760c` on 2026-11-07; `PruneDetailed` and
`pruneStateAllowed` (`internal/session/manager.go`), read there on 2026-11-08.
Probed on this host on 2026-11-08, in a scratch v2 city
([specs/tk-7w7qdls/idle-sleep-probe.md](../../specs/tk-7w7qdls/idle-sleep-probe.md)).

### A drain-ack sets `GC_DRAIN_ACK` in the session's tmux environment

`gc runtime drain-ack` records each ack it lands as `GC_DRAIN_ACK=1` in the
session's metadata, which on the tmux runtime is the session's tmux
environment: `set-environment -t <session> GC_DRAIN_ACK 1`. It does so for the
session's own ack and an operator's `--operator` ack alike, and under both
reconcilers. Under v2 the flag mirrors the ack the session row records, and
under the legacy reconciler the flag is the ack. `gc runtime undrain` removes
it with `set-environment -u`. The legacy reconciler also sets it when it
acknowledges a drain on a session's behalf (*A pool session with no wake
reason is drained*, below). Under v2 that drain code does not run, so there
only a drain-ack sets the flag. A restart starts a fresh tmux session, whose
environment holds no flag.

tmux reads a format variable that names no option or format of its own from
the session's environment, so a reader such as a tab's status tool can read the
flag with a format: `#{GC_DRAIN_ACK}` reads `1` while the flag is set, and
nothing once it is removed. Setting the variable redraws nothing.

*Evidence:* upstream's
[CLI reference for `gc runtime drain-ack`](https://docs.gascity.com/reference/cli#gc-runtime-drain-ack),
which says it "Sets GC_DRAIN_ACK metadata on the session".
`providerDrainOps.setDrainAck` and `providerDrainOps.clearDrain`,
`finishRuntimeDrainAck`, `rowAckedDrainOps` and `persistedAckDrainOps`
(`cmd/gc/cmd_runtime_drain.go`), `Provider.SetMeta` and `Provider.RemoveMeta`
(`internal/runtime/tmux/adapter.go`), `Tmux.SetEnvironment` and
`Tmux.RemoveEnvironment` (`internal/runtime/tmux/tmux.go`),
`setReconcilerDrainAckMetadata` (`cmd/gc/session_wake.go`), its one caller in
`reconcileSessionBeadsTracedWithNamedDemand` (`cmd/gc/session_reconciler.go`),
and the v2 phase split in `cmd/gc/city_runtime_v2.go`, read at upstream
`9ba215cb5` on 2026-11-09, the same at the fork build `cb80c5354`. The tmux
behaviour was probed with tmux 3.8 on this host on 2026-11-09
([specs/tk-7w7qdls/idle-sleep-probe.md](../../specs/tk-7w7qdls/idle-sleep-probe.md#the-done-mark-on-gas-citys-drain-flag)).

### A manual session stays up until it is closed

A session whose `session_origin` is `manual` stays desired: the awake set
keeps it, under the reason `manual`, for as long as it is neither closed nor
drained and its template is still configured, so the `no-wake-reason` drain
never begins for one. `gc session new` creates a manual session, with one
exception: for an unbound named session's own name without `--alias`, it
creates the canonical session, whose origin is `named`
([gascity/agent-types.md](agent-types.md#gc-session-new-and-the-canonical-session)).
That session gets no manual keepalive; the named-session arms decide whether
it stays desired. `gc session new` checks no session count, and the pool's
scale-down drop paths skip manual sessions, so `max_active_sessions` does not
cap them. A hold or quarantine overrides the keep.

A manual session can still be idle-slept. Its idle time is the
`[chat_sessions] idle_timeout` when that is set, which the v2 reconciler refuses
to boot under, and otherwise its agent's `sleep_after_idle`, or a
`[session_sleep]` default for its class. Under v2 that policy sleeps a session
that holds no claimed or assigned work and has no client attached once the
policy's time has passed since the later of its last detach and its last
terminal output. The awake set's own idle sleep spares a manual session younger
than `[chat_sessions] grace_period` (ten minutes by default), but the sleep
policy's pass, which runs after it, has no such rung, so a manual session under
a sleep policy gets no grace: in the probe one slept about two minutes after it
was created. A slept session reads `asleep` with sleep reason `idle`, and stays
asleep only while its recorded sleep-policy fingerprint matches its template's
current one: a change to the policy wakes it. Attaching wakes it with its
conversation, and Gas City hands the agent its prompt again. The core reaper's
drained prune never closes it, so its record stays until something closes it.

*Evidence:* `ComputeAwakeSet` (`cmd/gc/compute_awake_set.go`),
`isManualSessionInfo` (`cmd/gc/session_sleep.go`), `cmdSessionNew` and
`sessionOriginForConfiguredNamed` (`cmd/gc/cmd_session.go`), the drop paths in
`cmd/gc/build_desired_state.go`;
read at upstream `1e05ae624` and the fork on 2026-10-19. Upstream's session
model says manual sessions may soft-exceed the cap. The idle sleep:
`ComputeAwakeSet`'s idle-sleep block and `inManualGracePeriod`
(`cmd/gc/compute_awake_set.go`), `armDetachedAt`
(`cmd/gc/reconcile_arms_heals.go`), `configSleepSuppressed`
(`cmd/gc/allocator_decide.go`), `wakeDemandOverridesSleepSuppression`
(`cmd/gc/session_reconciler.go`), `configWakeSuppressedAt`
(`cmd/gc/session_sleep.go`), `ResolveSessionSleepPolicy`
(`internal/config/session_sleep.go`), `v2LatchRefusals`
(`cmd/gc/reconcile_latch.go`) and `pruneStateAllowed`
(`internal/session/manager.go`), read at upstream `9f807760c` on 2026-11-08,
and run in the scratch city of
[specs/tk-7w7qdls/idle-sleep-probe.md](../../specs/tk-7w7qdls/idle-sleep-probe.md).

### A closed session's folder goes where its agent sets `prune_worker_dir`

On the city's fork, an agent's `prune_worker_dir` decides whether Gas City
removes a session's folder, the `worker_dir` its `work_dir` gives it, when the
session's record closes. Unset, only an unnamed pool seat's folder goes, so a
manual session keeps its folder unless its agent sets the key to true. Gas City
reads the key from the session's template when the record closes, so the key
reaches a session created before it was set, and a template the config no
longer has sets nothing.

The controller's bead event watcher sees each close of a session record,
whether a command, a reconciler or an API call wrote it, and the controller
then removes the folder. So a record that closes while no controller runs keeps
its folder, and so does a record that never closes, such as an idle-slept
manual session's (*A manual session stays up until it is closed*, above). The
removal checks the folder first. Among other checks, the tree must be clean, no
process or other open session may work in it, and no checkout beneath it may
hold uncommitted changes or commits no ref reaches. The fork's config reference
lists most of these under `[daemon] auto_prune_worker_dir`, and that switch set
to false keeps every folder. A folder that fails a check stays, since the
controller tries the removal only at the close.

Upstream has no per-agent key. Its `auto_prune_worker_dir` removes the folder of
a pool-managed session alone.

*Evidence:* the fork's `docs/reference/config.md` (`Agent`'s
`prune_worker_dir` and `DaemonConfig`'s `auto_prune_worker_dir`),
`reclaimClosedSessionWorkerDir`, `reclaimClosedWorkerDir`,
`closedSessionPrunesWorkerDir` and `worktreeLivenessBlocksPrune`
(`cmd/gc/session_worktree_prune.go`) and `CheckNestedWork`
(`internal/worktree/nested.go`), read at the fork's `b144e85f40`, the city's gc
build, on 2026-12-27. The key came in with the fork's `61c1876a72`. Upstream
main at `20c6eb34ad`, read the same day, documents only
`auto_prune_worker_dir`.

### Stopping a session destroys its pane

`gc session close` stops the runtime before it marks the session closed. For
tmux, the stop runs `tmux kill-session` first and then sends SIGTERM, a
two-second grace and SIGKILL to the captured process tree as a fallback;
signals come first only for a close issued from inside the pane. Nothing is
typed into the pane: the interrupt that would send a `C-c` is not on this
path, and the reconciler's drain-ack stop says so in its own comment — it
"calls sp.Stop() for a clean SIGTERM/SIGKILL — no Ctrl-C keystroke injection
into the pane". So the pane and its scrollback go in one step, with whatever
is in its composer. City shutdown is a different path, which upstream's
controller doc says interrupts every session first.

Nothing on the stop or close path refuses a teardown because the pane holds
unsubmitted input. Buffered-input detection (`InputAreaState`) exists only on
a fork integration branch, behind `gc session input-area`.

*Evidence:* `Manager.CloseDetailed` (`internal/session/manager.go`),
`Provider.Stop` (`internal/runtime/tmux/adapter.go`),
`KillSessionWithProcessesExcluding` and `teardownSessionProcessPlan`
(`internal/runtime/tmux/tmux.go`), the drain-ack comment in
`cmd/gc/session_wake.go`; read at upstream `1e05ae624` and the fork on
2026-10-19.

### A pool session with no wake reason is drained

A live session with no wake reason left, and no live claim to veto it, is
drained with reason `no-wake-reason`. After one full tick the reconciler
acknowledges the drain on the agent's behalf — it sets
`GC_DRAIN_ACK_SOURCE=reconciler`, `GC_DRAIN_REASON`, `GC_DRAIN_GENERATION`
and `GC_DRAIN_ACK=1` — and the next tick stops the session with the event
message "drain acknowledged by agent", whether or not the agent ever ran
`gc runtime drain-ack`. Measured on this city on 2026-08-20, the stop came
about 58 seconds after the last wake reason went. A manual session keeps its
`manual` wake reason, so this drain does not reach one.

*Evidence:* the drain in `cmd/gc/session_reconciler.go` and
`setReconcilerDrainAckMetadata` (`cmd/gc/session_wake.go`), read at upstream
`1e05ae624` and the fork on 2026-10-19.

### The controller's backstops and work ladder govern pool seats only

The controller's three backstops are the pool-claim nudge, the continuation
nudge and the execution backstop. They do not govern the same seats:

- The continuation and execution backstops govern a session whose
  `pool_managed` is `"true"`.
- The pool-claim backstop governs those sessions and also a singleton pool
  seat that a configured named session took over. The seat's agent is a pool
  with no namepool whose `max_active_sessions` is one. Gas City's metadata sync
  clears the seat's `pool_managed` and stamps its `session_origin` `"named"`,
  but the seat keeps the runtime name the pool minted for it, and that name is
  what Gas City matches the seat by. The name is the template's base name, a
  hyphen and the seat's own session bead id, or `<name>-pool` on a row minted
  before v1.5.0. An ordinary named session's runtime name never embeds its
  bead id, so a `"named"` row of such a pool's template whose runtime name does
  is a taken-over seat.
- Any other named session, and every manual session, gets none of them.

For a pool session with an empty `nudge` field they split: the pool-claim
backstop sends a default claim nudge and, once its attempts run out, drains the
slot if it is quiet and the trigger is still unclaimed; the continuation
backstop's last step is a no-op; and the execution backstop requests a tracked
drain on an unstarted claim and sends a default nudge on a started one.

`[daemon] work_ladder` (default on), which only the v2 reconciler reads,
replaces the three backstops with a per-seat ladder, and this city runs v2.
The ladder's seats are the open sessions with a runtime name that are
`pool_managed` or are a taken-over singleton pool seat. The ladder paces each
seat except one whose agent sets `lifecycle = "one_shot"`, which runs its
process rather than answering a prompt; on such a seat it only settles a
release or a notice an earlier pass left. No other named session and no manual
session is a ladder seat. With `work_ladder` off, or under the legacy
reconciler, the three backstops run.

*Evidence:* the `governs` methods of `poolClaimBackstop` and
`poolContinuationBackstop` (`cmd/gc/idle_nudge.go`) and of
`poolExecutionBackstop` (`cmd/gc/execution_backstop.go`),
`isCollapsedCanonicalSingletonPoolBead` (`cmd/gc/session_name_lookup.go`),
`PoolSessionName` (`cmd/gc/pool_session_name.go`),
`UsesCanonicalSingletonPoolIdentity` (`internal/config/session_capacity.go`),
`ladderSeat`, `ladderGoverns` and `ladderOneShot`
(`cmd/gc/work_ladder_lane.go`), `workLadder`
(`cmd/gc/reconcile_steps_nudges.go`) and `WorkLadder` and `WorkLadderEnabled`
(`internal/config/config.go`), read at upstream `cf4b41f9bd` and the fork on
2027-01-02; the split for an empty `nudge`, in the three backstops in those
two files and `runNudgeBackstop` (`cmd/gc/nudge_backstop.go`), read at upstream
`1e05ae624` and the fork on 2026-10-19.

### No release frees a claim routed to `human`

Gas City gives an ended session's claims back on several paths: the
retired-session sweep that `gc session close` runs, the close cascade, the
stranded repair and the dead-assignee sweep. Each passes every claim through
one route guard, and a claim whose `gc.routed_to` names no configured agent
stays assigned, whichever of the session's identities its assignee spells.
`human` is a session alias Gas City reserves, and no agent in this city carries
that name, so a bead routed to `human` keeps its assignee after its holder has
gone. A create that rolls back closes its session bead as `failed-create` and
runs none of those releases.

*Evidence:* `releaseRoute` and `releasePolicies` (`cmd/gc/work_release.go`),
the route check in `releaseOrphanedPoolAssignments`
(`cmd/gc/pool_session_name.go`), `unclaimWorkAssignedToRetiredSessionBeadVia`,
`closeBeadPreservingAssignees` and `closeFailedCreateBead`
(`cmd/gc/session_beads.go`), `rollbackPendingCreateClears`
(`cmd/gc/session_lifecycle_parallel.go`) and `ValidateAlias`
(`internal/session/names.go`); read at upstream `ba3ed611d` and the fork
`cc0a776b1` on 2026-10-23.

### A failed start is recorded on the session bead and in a startup-health episode

`gc session new --no-attach` makes a pending create, which the reconciler
starts later. When that start fails, the reconciler's rollback writes
`state=failed-create` and closes the session bead in one write. The bead's
`close_reason` is the canonical text for the state, "session create failed:
aborted before creation_complete", whatever the cause, so the close reason does
not say why the start failed. The session keeps its `alias`, `agent_name` and
`session_name` through that close.

A start that failed on a provider error a person must fix, a model not found or
a quota exceeded, carries the why on the session bead. Its rollback writes the
error's code, `model_not_found` or `quota_exceeded`, to `provider_terminal_error`
beside `session_health=unhealthy`, in the same write as the failed-create close,
and the start accrues no episode.

Any other failed start puts the why in a startup-health episode, which it
accrues before the rollback: a bead of type `startup-health-episode`, keyed by
the session's name in `startup_health_session_name`. Its `startup_health_kind`
is `timeout` when the start hit a deadline and `other` otherwise, and its
`startup_health_last_detail` is the start's error, cut to 500 runes. A deadline
inside a `pre_start` command reads `running pre_start: pre_start[N]: context
deadline exceeded` in the detail. A successful start clears its session name's
episode to a zero count, and Gas City reads an episode only while its bead is
not closed. A manual session's name is its own (`s-<session id>`), so its
episode describes that one session.

Every other rollback records no cause. A pending create rolled back before any
start ran, past its never-started deadline, leaves the failed-create row and no
episode.

*Evidence:* the `rollbackPending` arm of the async start result, which calls
`recordStartupHealthFailure` and then `rollbackPendingCreate`, the
terminal-provider-error arm before it, which calls
`rollbackPendingCreateMarkingTerminal` and records no episode,
`rollbackPendingCreateClears`, which lays the failed-create patch over that
arm's terminal-error patch in one write, and the successful-start clear
(`cmd/gc/session_lifecycle_parallel.go`); the start effect's abandon table,
which does the same (`readStartFailure` and `abandonStep`,
`cmd/gc/reconcile_effect_abandon.go`); `providerTerminalErrorPatch`
(`cmd/gc/session_reconcile.go`); `ProviderTerminalErrorReason`
(`internal/runtime/dialog.go`); `failedCreateClosePatch` and
`closeFailedCreateBeadInTx` (`cmd/gc/session_beads.go`); `ClosePatch` and
`CanonicalCloseReason` (`internal/session/lifecycle_transition.go`);
`RecordStartupFailure`, `startupHealthEpisodeBeads` and
`SaveStartupHealthEpisode` (`internal/session/startup_health.go`). Read at the
fork `e03752646`, the build the city runs, and at upstream `adae2e678` on
2026-10-26; the two agree. On the city's own records that day, a startup
timeout, two setup timeouts and a never-started rollback each read as
described.

## What an attach does to a session that is not running

`gc session attach` attaches to a running session as it stands. While the
city's controller runs, it asks the controller to start a session whose
runtime is not running: it records the wake `gc session wake` records, waits up
to `--wait-timeout`, two minutes by default, for the session to run, and then
attaches through a handle that attaches only to a running runtime and never
starts one. A start the controller makes hands the agent its prompt as its
first message. Under `wake_mode = "fresh"` the start clears the session key
first, so it opens a new conversation, for a session its idle limit put to
sleep too. A wake the controller will not act on, such as one for a suspended
agent, fails the attach with the wake's reason, and so does a start that has
not run within the wait. `--no-start` attaches only to a session already
running and starts nothing.

The attach starts a runtime from its own process for a session no configured
agent runs, which the controller never starts, and for a session while no
controller runs. A session still waiting for the reconciler's start, in a city
registered with the supervisor while the supervisor does not run either, is the
exception: there the attach starts nothing, exits non-zero and says to start
the supervisor. The attach also starts a runtime from its own process when the
runtime stops between the attach's check that it runs and the attach itself. A
session found running is attached through the session's own handle, which
starts a runtime it finds stopped once no stop is pending on the session's
record, and only `--no-start` attaches it through the runtime-only handle.
Between the attach's first check and the attach, Gas City builds the handle and
the command a start would run, each of which reads the session's record, reads
the record once more, and checks again whether the runtime runs. Once that
second check finds the runtime running, the attach starts nothing, so only a
stop that completes in that span makes the attach start the runtime. While a
stop is pending on the record, the attach of a session found running fails and
starts nothing. An agent's drain-ack leaves the record's state as it was and
pokes the controller, so until the controller takes the ack up, the attach
joins the session as it stands. The controller marks the drain-ack's stop
pending as it begins to stop the runtime, and from then, while the runtime
still runs, the attach fails, saying the session is stopping. A start from the
attach's own process resumes the provider's conversation when the session keeps
a session key. A session that a drain-ack ended under `wake_mode = "fresh"`
keeps none, because the controller's patch that finishes the drain-ack's stop
clears it, so the attach starts a new conversation. Either way the attach
renders the agent's prompt, sends it as the start's startup nudge, which the
session receives once its runtime runs, and marks the launch as having
delivered it, so a session the attach starts comes up with its prompt, as one
the controller starts does. Session-start hook context carries a prompt only
for a start that delivered none, such as one on a runtime gc cannot send a
startup prompt to, and `gc prime --hook` primes only a session whose record
reads active, awake, creating or start_pending.

*Evidence:* `newSessionAttachCmd`, `cmdSessionAttachWith`, `sessionAttach.run`
and `attachOnceControllerStarts` (`cmd/gc/cmd_session.go`),
`pendingStartAwaitsSupervisor` (`cmd/gc/control_plane.go`),
`sessionStartAwaitsSupervisor` (`cmd/gc/cmd_supervisor_city.go`),
`preWakePatch` (`cmd/gc/session_wake.go`), `PreWakePatch`,
`AcknowledgeDrainPatch` and `DrainAckStopPendingPatch`
(`internal/session/lifecycle_transition.go`), `runtimeDrainAck`,
`finishRuntimeDrainAck` and `drainAckRowPatch` (`cmd/gc/cmd_runtime_drain.go`),
`armAck` (`cmd/gc/reconcile_arms_drain.go`), `finalizePatch`
(`cmd/gc/reconcile_finalize.go`), `primeHookLiveManagedSession` and
`managedSessionHookPromptAlreadyDelivered` (`cmd/gc/cmd_prime.go`),
`SessionByHandle` and `sessionFromRecord` (`internal/worker/factory.go`),
`resolvedWorkerRuntimeWithConfigAndMetadata` (`cmd/gc/worker_handle.go`),
`startupPromptCity.applyTo` (`cmd/gc/session_startup_prompt.go`),
`planStartupPrompt`, `resumeStartupPromptPlan` and `startupPromptPlan.applyTo`
(`cmd/gc/startup_prompt_delivery.go`), `restartPromptNudge`
(`cmd/gc/session_lifecycle_parallel.go`), `SessionHandle.Attach` and
`startCommand` (`internal/worker/handle_lifecycle.go`), `Manager.Attach`
(`internal/session/manager.go`) and `startRefusal`, `ensureRunningOn` and
`ensureLive` (`internal/session/chat.go`), read at upstream `8b1d799b8` on
2026-11-10 and at upstream `f14384642` on 2026-11-11. The attach took this shape
in `64ba02c02` (#9011, 2026-11-09), and its own start has sent the agent's
prompt since `4a4921a60` (#8465, 2026-10-29). The city's gc on 2026-11-11 is
the fork `36ad5186a`, whose last common commit with upstream is `f14384642`.
The fork's own commits in these files change other session commands, a
nudge's bead reference, a transcript lookup and what a start records about a
task's work directory, and none of the paths this section reads.

## Refresh procedure

Each section's evidence line names what it was read from and when. Before
building on a section, re-read its symbols at current upstream main and in
this city's fork, and update the date with the reading; a fork-only behavior
is re-checked against upstream too. When upstream's docs come to state a
section's fact, replace the section with a line in "What upstream's docs
already say".
