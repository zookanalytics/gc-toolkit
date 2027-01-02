---
name: Gas City search for the deferred-dispatch pass over the city's own store
description: The search AGENTS.md asks for before the pack adds orders/deferred-dispatch-city-store.toml, a city-scoped copy of the deferred-dispatch order. What Gas City ships near the need, read at gastownhall/gascity 3c70df05740c, why the change composes its city scope, and what a run on a scratch city showed the pass can and cannot serve. Read it when checking whether the city store's pass can move onto a Gas City primitive.
---

# Gas City search for the deferred-dispatch pass over the city's own store

## The need

An arm written on a bead in the city's own store never fired, and nothing
reported it. `orders/deferred-dispatch.toml` is rig-scoped, and Gas City runs a
rig-scoped order once for each rig that imports its pack, over that rig's store.
`gc order list` on the live city on 2026-12-31 listed six registrations of
`deferred-dispatch`, one per rig, and none for the city. A pour arm on such a
bead was written with no refusal, and `doctor/check-blocked-work-armed` counts
an arm as a dispatch path, so the bead read as handled. PR #1865 had refused a
hand-off armed there for the same reason.

The need: a bead in the city's own store that waits starts, or is handed over,
once nothing holds it, as a bead in a rig's store does. The decided approach on
tk-as1yzal took the pass over a refusal at the write.

## The surface

- `orders/deferred-dispatch-city-store.toml` runs the rig order's verb,
  `gctk bead start-armed`, at `scope = "city"`, with
  `--db "$GC_STORE_ROOT/.beads"`. gctk names that store to gc bd as the city's,
  because `resolveScope` in `services/gctk/internal/gcbd/gcbd.go` takes
  `$GC_CITY_PATH/.beads` for the city's store, and Gas City sets
  `GC_STORE_ROOT` and `GC_CITY_PATH` to the same folder for this order
  (item 4).
- No verb, key, bead kind or state is added. The pass, the arm's keys, the
  dispatch lock and the cap on attempts exist already, under the warrant
  "Deferred dispatch residual"
  ([warrants.md](../../docs/warrants.md#deferred-dispatch-residual)), whose
  Covers line names the new order.
- The change removes surface: PR #1865's two refusals of a hand-off on a bead
  in the city's own store, and `arm.InCityStore`, whose only callers they were.

## What Gas City ships

Each item was read at `gastownhall/gascity` main 3c70df05740c (committed
2026-12-31T00:38:17Z), the head GitHub reported for main at 2026-12-31T02:30:58Z.

1. **A pour on a bead once it is ready.** None, in any store. The warrant's
   Evidence holds the search. It was verified again at this commit: #7163 and
   #8832 are open, their fixes PR #9406 and PR #9666 are unmerged, and the
   files it cites are unchanged since its last stamp, a1ee88afd306.
2. **One order that runs over every store, or over the city's store beside each
   rig's.** None. `Order.Scope` takes `city` or `rig` alone, and `Validate` in
   `internal/orders/order.go` refuses any other value. A rig-scoped order
   registers once for each importing rig, stamped with that rig (`ScanAll` in
   `internal/orderdiscovery/discovery.go`), and its store is the rig's
   (`resolveOrderStoreTarget` in `cmd/gc/order_store.go`). So no one order
   reads a rig's store and the city's.
3. **A city-scoped order.** Composed. The comment on `Order.Scope` says
   `"city"` "registers the order exactly once regardless of how many rigs
   import the pack". `ScanAll` promotes a city-scoped order it finds in a pack a
   rig imports once, with no rig, and a city-local order of the same name wins
   over it. Its store is the city's own, with the HQ prefix
   (`resolveOrderStoreTarget`, where the order names no rig). Before this change
   the pack ran 21 of its 30 orders at this scope.
4. **The environment a city-scoped exec gets.** Composed.
   `orderExecEnvWithError` in `cmd/gc/order_store.go` sets
   `BEADS_DIR=<city>/.beads`, `GC_STORE_ROOT=<city>` and `GC_STORE_SCOPE=city`
   at city scope, with `GC_RIG` and `GC_RIG_ROOT` empty. At rig scope it sets
   `GC_STORE_ROOT` to the rig's root. The rig order's `--db
   "$GC_RIG_ROOT/.beads"` would read `/.beads` at city scope, so the new order
   names its store from `GC_STORE_ROOT`. The same function's environment sets
   `GC_CITY_PATH` to the same city folder (`CityRuntimeEnvMapForRuntimeDir` in
   `internal/citylayout/runtime.go`). `gctk bead start-armed` passes `--rig` to
   `gc sling` only when `GC_RIG` is set (`services/gctk/internal/cli/bead.go`),
   so at city scope it slings with no rig.
5. **A check that a target can take the bead.** Gas City's own, at the sling,
   left to fire. A sling of a bead to a rig's agent whose rig prefix is not the
   bead's is refused (`crossRigRefusal` in `internal/sling/sling_core.go`, with
   `CrossRigRouteError` in `internal/sling/sling.go`). A dry run, or a sling
   with `--force`, meets the store check instead
   (`validateBuiltInRouteStoreReachable` in `internal/sling/sling_core.go`, with
   `CrossStoreRouteError`). A city-scoped agent may serve any store
   (`agentIsCrossStoreEligible` in `cmd/gc/assigned_work_scope.go`). So the
   city's pass serves an arm whose target is city-scoped, such as a hand-off to
   the mechanik, which takes a route, or a pour on `bd.dog`. An arm for a rig's
   pool fails at each pass until the cap asks a person.

The change accommodates no behavior of Gas City. A rig-scoped order reading
only its rig's store is what that scope means, and the sling's refusal of a
route across stores is left to fire.

## What a scratch city showed

Run on 2026-12-31 between 02:24Z and 02:28Z with the installed gc (1.4.3, the
fork build b144e85f40) on a scratch city. Two rigs imported the pack at an
earlier commit of this change. Its code and orders are this change's, apart
from one comment, and only docs have changed since. The city ran with its own
home, Gas City home and Dolt root, no API and tmux shimmed, and named its tmux
socket for this session.
Each pass was `gc order run deferred-dispatch-city-store`, which runs the exec
in the environment Gas City builds for the order.

- `gc order list` registered `deferred-dispatch-city-store` once, with no rig,
  and `deferred-dispatch` once for each of the two rigs.
- Control: the deployed gctk, built from main, refused
  `gctk bead wait <city bead> --for <blocker> --then hand-off --to
  gc-toolkit.mechanik` ("is in the city's own store, which no deferred-dispatch
  pass reads") and wrote nothing. The branch's gctk wrote the wait and armed
  the hand-off.
- Pass 1 held the hand-off on its open blocker. Once the blocker closed, pass 2
  routed the bead to the mechanik (`gc.routed_to=gc-toolkit.mechanik`) and
  cleared its arm, and `gc hook gc-toolkit.mechanik` listed it. Its nudge did
  not land, since the scratch city runs no session.
- A pour arm for `gc-toolkit/gc-toolkit.polecat` on `mol-polecat-work` failed
  at passes 1 to 3 with Gas City's "refusing cross-rig route", which adds that
  `--force` does not override it "because the target cannot read the bead's
  store". Each pass counted one attempt and exited 1. Pass 4 filed the human
  gate `deferred-dispatch-sling-failed.<bead>` on the bead.
- A pour arm for `bd.dog` on `mol-do-work` was poured at pass 5, under a root
  titled with the arm's token.
- With no `--on`, `gctk bead arm <city bead> --target
  gc-toolkit/gc-toolkit.polecat` was refused at the write. The scratch city's
  pool inherits its default formula, which gctk reads from `gc sling
  --dry-run`, and the dry run met the store check. In the live city each pool
  names its default formula in its config (`DefaultSlingFormula` in `gc config
  show --json`, read 2026-12-31), so there such an arm is written.

## The check a hand-off there meets

An armed hand-off to a rig's refinery or the keeper takes the assignee form,
which `deliver` in `services/gctk/arm/handoff.go` writes with no Gas City
check. With PR #1865's refusal removed, such a hand-off waiting on a bead in
the city's own store would be assigned, once nothing holds the bead, where
that agent never looks, and nothing would report it. `arm.Arms.checkHandOff`,
which PR #1913 (tk-1vta2w8) put on main, refuses a hand-off whose agent's hook
does not read the bead's store. This change takes it from main. The check runs
when a hand-off is made, in the arm's `admit`, and again before a pass makes
one, in `handOff`, ahead of `deliver`. Tests pin it for a rig's refinery on a
bead in the city's own store at each of those points:
`TestAHandOffRefusesANameTheRosterDoesNotGiveIt` and
`TestStartFailsAHandOffItsAgentWouldNotTake` in `services/gctk/arm`, and
`TestAHandOffInTheCitysOwnStoreRefusesARigsRefinery` in `services/gctk/wait`.
No bead in that store names a refinery or the keeper as its assignee: 0 of its
7,210 beads, against 8 that name the mechanik, read 2026-12-31T02:31:02Z with a
count over its issues table.

## What the change leaves in place

- A pour arm on a bead in the city's own store that names a rig's pool is still
  written, and the cap catches it, since the sling's refusal fires at each
  pass. A bead in a rig's store armed for another rig's pool fails the same way.
