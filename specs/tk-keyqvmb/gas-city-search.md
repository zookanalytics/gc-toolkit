---
name: Gas City search for the refinery's doctor warning and sling refusal (tk-keyqvmb)
description: Why the pack accepts Gas City's scale-check-work-query-correspondence warning on the refineries instead of setting the scale_check it asks for, the Gas City primitives searched for that and for refusing a sling to a refinery, the scratch-city run and census behind each, and the upstream finding. Read it when you change the refinery's work_query, scale_check, default_sling_formula or sling_query, the acceptance in doctor/accepted.toml, or the wiring test's rule for a work_query with no scale_check.
---

# Gas City search for the refinery's doctor warning and sling refusal

This change accepts Gas City's `scale-check-work-query-correspondence` warning
in `doctor/accepted.toml`. The pack's wiring test,
`assets/scripts/pool-demand-wiring.test.sh`, holds the pack's own agents to the
pair the check asks for, the refinery excepted. The change also gives the
refinery an empty `default_sling_formula` and a refusing `sling_query`. It adds
no script, order, bead key or state. Each need below names the primitive
searched, by symbol at `gastownhall/gascity` main fcd6c055e8f4 (2026-12-31). The
fork build this city runs, b144e85f408a (gc 1.4.3), has the doctor check, the
lint rule and `internal/config/session_capacity.go` unchanged from that commit.

## The doctor's warning on the refineries

Gas City's doctor warns on all six refineries, the only agents it names. Each
is a named on-demand session with `max_active_sessions = 1`, and each overrides
`work_query` with `gctk refinery next`, which lists only the beads assigned to
it, and leaves `scale_check` at Gas City's default. Gas City gives its reason in
`ScaleCheckWorkQueryCorrespondenceCheck` (internal/doctor/checks_work_query_scale_check.go):
"overriding only one lets the reconciler's spawn decision (ScaleCheck) and the
worker's claim decision (WorkQuery) silently diverge".

The reason holds here. Gas City counts the beads routed to the refinery as its
demand, and the refinery takes none of them. In the scratch-city run below, one
hand-written route on main's shape started a session of the refinery's template
ten times in 90 s, and each session's hook read came back empty.

It rarely happens here. A census on 2026-12-31 by
`gc.routed_to=<rig>/gc-toolkit.refinery`, over every rig store and the city
store, found 293 beads ever routed to their rig's refinery, all closed. 25 are
closed with no assignee, so at most 25 reached a refinery by route alone. The
newest of those was filed 2026-09-27, and one stayed open two months before it
closed. One run was poured onto a refinery, on 2026-09-16, and its finalize step
closed two minutes later.

### The remedy the check names, and why the pack cannot take it

The check's remedy reads: "keep scale_check counting the routed work the claim
path can serve — do not narrow scale_check to the override alone, which strands
routed work outside it". The refinery's claim path serves no routed work, so
that count is zero. `scale_check = "echo 0"` alone would not hold, because Gas
City merges a cold pool's custom check with its own routed count by max()
(`mergeCollectedDemand`, cmd/gc/build_desired_state.go). With
`scale_check_authoritative = true` the check becomes "the last word on new
demand, its zeros included" (`ScaleCheckAuthoritative`,
internal/config/config.go). In the scratch city those two keys did what the
check asks: the doctor check passed, a route woke nothing, and an assigned bead
woke the named session.

`gc lint` refuses them. `agentIsNamedSessionSingleton` (cmd/gc/cmd_lint.go)
counts a cap-1 agent as a named singleton only while it has no `scale_check`,
and `lintNamedSessionPoolConflicts` then reports the refinery's
`[[named_session]]` in pack.toml: `named_session "refinery" targets
pool-controlled agent "refinery"; remove pool settings from named-session
templates or remove [[named_session]] for pool agents`. The runtime makes the
same split. `SupportsInstanceExpansion` (internal/config/session_capacity.go)
says "Pool agents (MinActiveSessions or ScaleCheck set) keep pool controller
semantics", and 47 call sites outside its tests, across the controller, the
CLI and the API, branch on it. The identity
stays canonical either way (`UsesCanonicalSingletonPoolIdentity`). The lint's
other remedy, removing the refinery's `[[named_session]]`, would change how
every rig's refinery is addressed and woken, and the bead's scope does not
reach it.

The `scale_check` would also have turned off Gas City's event-backed demand
cache for the whole city (`demandSnapshotDemandSourcesEventBacked`,
cmd/gc/city_runtime.go), because no agent the city runs sets one today. The
bead's research and approach put that at about 23 more demand rebuilds an hour.

### The fault, and its fix at the source

The doctor check warns on a configuration whose one named remedy Gas City's own
lint refuses, so no configuration of a cap-1 named singleton that claims through
its own `work_query` passes both. The fix at the source is a few lines in
`ScaleCheckWorkQueryCorrespondenceCheck.Run` and its test: skip a template that
`agentIsNamedSessionSingleton` describes and a `[[named_session]]` targets, or
name a remedy such a template can take. Which one Gas City wants is its design
call, so it is an upstream finding, tk-szr9a1w, and the fork carries no patch.

### What the acceptance hides

`gctk doctor run` accepts a check by its name, whole, so the entry hides the
warning for every agent the city runs. The wiring test covers the agents under
the pack's `agents/`: an agent that sets a `work_query` and no `scale_check`
passes only when it is a cap-1 named-session template, the shape the lint
refuses a `scale_check` on. An agent of another pack that diverges the same way
goes unreported until the acceptance is removed. tk-hfhyapt removes it once
the city's gc stops warning on the refineries, and it waits on tk-szr9a1w.

## Refuse a sling to the refinery

**Covered for a plain sling: `sling_query` with an empty
`default_sling_formula`.** `SlingQuery` is "the command template to route a
bead to this session config" (internal/config/config.go). Gas City runs a
custom one in place of writing `gc.routed_to` (`cliBeadRouter.Route`,
cmd/gc/cmd_sling.go) and returns its failure, with its output, to the caller.
The sling core calls the router from `finalizeInStore`
(internal/sling/sling_core.go). The city's `[agent_defaults]` sets
`default_sling_formula = "mol-polecat-work"`, a graph.v2 formula, and a sling
that takes a default formula pours it, so a plain `gc sling` to the refinery
would pour a run and never reach `sling_query`. The empty
`default_sling_formula` sends it to `sling_query`, as agents/mayor/agent.toml
and agents/po/agent.toml already do. `gc lint` reads neither key as a pool
setting.

**Not covered: a graph.v2 pour by `--on`.** `doStartGraphWorkflow`
(internal/sling/sling_core.go) launches a graph run, and its own comment says
"Graph launches never pass through finalize()". It routes each step by its
binding (`graphroute.ApplyGraphRouteBinding`, internal/graphroute/graphroute.go)
and stamps the work bead (`restampWorkBeadRouting`). No `sling_query` runs, and
no Gas City check refuses the pour, so `gc sling <refinery> <bead> --on <a
graph formula>` routes the run's steps to the refinery. Every pack formula is
graph.v2. This is Gas City's design for graph routing, not a fault.

## Report a route to the refinery

**Not covered.** Gas City's `pool-idle-routed-work`
(`poolIdleRoutedWorkCheck.Run`, cmd/gc/doctor_pool_idle_routed_work_check.go)
reports routed, unclaimed work only beside a live instance of the same template
that holds no trigger bead. No pack check reads a route to a refinery:
`doctor/check-root-advancing` counts a routed frontier as reachable, and the
helm board reads no route. tk-7zsg628 asks for such a route to be reported.

## The scratch-city run

The run on 2026-12-31 used an isolated city with its own supervisor, tmux socket
and store, on the installed gc and bd 1.4.2. It ran the legacy reconciler,
because v2 refuses to boot on the store `gc init` makes there. The live city
runs v2, which builds demand with the same `buildDesiredState`. The probe
refinery was a named on-demand session in a rig, with a cap of 1 and a
work_query that lists the beads assigned to it. Its stand-in provider logged
each start, read `gc hook`, and acked a drain.

1. **Main's shape.** `gc doctor --check scale-check-work-query-correspondence`
   warned. A route written by hand on one bead started a session of the
   template ten times in 90 s.
2. **The tried keys,** `scale_check = "echo 0"` and
   `scale_check_authoritative = true`, with this change's
   `default_sling_formula` and `sling_query`. The doctor check passed. With the
   same route still open, no session started in the two minutes after the
   supervisor reloaded the config. A bead assigned to the refinery started the
   named session within 10 s, and its hook read returned that bead. A plain
   `gc sling` to the refinery exited 1 with the sling_query's message and left
   the bead untouched. `gc session wake` started the named session.
3. **A pour by `--on`, under the tried keys.** `gc sling <refinery> <bead> --on
   <a two-step graph formula>` exited 0, and the run's steps sat open,
   unassigned and routed to the refinery. A run cancel through the supervisor
   API closed the root and its steps, and left the work bead open with
   `gc.execution_routed_to` naming the refinery.
