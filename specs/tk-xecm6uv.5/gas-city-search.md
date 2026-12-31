---
name: Gas City search — waits across stores in park, takeaway and dispose
description: The record, for tk-xecm6uv.5, of the Gas City and bd primitives searched before gctk bead park, gctk bead takeaway and gctk reaction dispose came to hold a wait on a bead in another rig's store through gctk bead wait's writer. bd's cross-repository dependency covers that wait, the writer files a human gate in its place until it moves onto that dependency, and the PR's merge waits on the move. It also records why bd's bead gate is not the primitive here. Read at gastownhall/gascity main 3c70df0574 and gastownhall/beads v1.4.2. Read it when reviewing those flags, or when moving the writer onto the dependency.
---

# Gas City search: waits across stores

Gas City is read at gastownhall/gascity main `3c70df0574` (committed
2026-12-31T00:38:17Z), and bd at gastownhall/beads `v1.4.2` (`581c4b783230`),
the city's bd build. This record extends
[tk-xecm6uv.1's](../tk-xecm6uv.1/gas-city-search.md), which holds the search
for `gctk bead wait` and the accommodation of bd's edge into another store.

## What the change does

`gctk bead wait` holds a wait on a bead in another rig's store through a human
gate in the waiting bead's own store, filed under the key `waits-for-<bead>`
and found again by that key. Its writer moves into `services/gctk/wait/record`,
and three more flags hold such a wait through it instead of refusing it:

- `gctk bead park <bead> --waiting-on <bead>` parks the bead behind the gate.
- `gctk bead takeaway <bead> --waiting-on <bead>` files the gate after the
  headline, where it writes a wait edge within one store.
- `gctk reaction dispose <bead> --waiting-on <bead>` files the gate before the
  close brief at the close exit, and arms the validating closer against it, as
  `gctk bead wait --then close` does. At the blocked exit it hands the wait to
  the takeaway.

The surface grows: each flag took a bead of the waiting bead's store, and now
takes one of another rig's store as well. The change adds no flag, verb,
metadata key or state. The gate, its key and its title's form are the ones
`gctk bead wait` files.

## The primitives searched

- **bd's `dep add`.** An edge onto a bead of another id prefix holds nothing.
  `resolveUnresolvedDepTarget` in `cmd/bd/dep.go` passes a target of another
  prefix through unverified, as "the multi-rig 'add now, route later' shape",
  and the waiting bead's database reads only its own beads for its blocked
  rule. tk-xecm6uv.1's record measures it, and the upstream finding tk-s2m9tee
  carries its fix at the source.
- **bd's cross-repository dependency**
  (`bd dep add <bead> external:<project>:<capability>`). It covers this wait.
  bd's `docs/core-concepts/dependencies.md`, "Cross-Repo Dependencies", has
  the store name the other project's path under `external_projects` and a
  bead there carry `provides:<capability>`. The dependency "blocks until an
  issue with that label is closed", and `bd ready`, `bd blocked` and
  `bd dep tree` "resolve the capability at query time".
  `Store.resolveReferences` in `internal/storage/externaldeps/resolver.go`
  opens the other store and counts the dependency met only once that bead is
  closed, with no route and no sweep. The capability can name the bead waited
  on: bd reserves `provides:` labels for `bd ship` (`cmd/bd/label.go`), which
  gives `provides:<id>` to the bead that carries `export:<id>`
  (`cmd/bd/ship.go`). tk-xecm6uv.1's record set it aside because no store
  configures `external_projects` and a reference names a capability rather
  than a bead. Neither stops it, because the writer can add the store's entry
  and ship the bead. tk-r04de64 (PR #1919) measures it holding and releasing
  on stores in server mode set up as the city's are, and moves
  `gctk bead wait` onto it.
- **bd's bead gate**, `bd gate create --type=bead --await-id <bead>`, which
  "Waits for another bead to close" (`cmd/bd/gate.go`). bd documents it for
  one store: its gate table in the same page reads "Local IDs only. Resolve
  cross-rig gates manually." In this city it also cannot release a wait across
  stores, for the two Gas City faults below.
- **A human gate** (`bd gate create --type=human`, which `human-gate.sh`
  files). It holds: the gate and its blocks edge are both in the waiting bead's
  store, and a person clears the gate once the other bead closes. The writer
  files it at this head in place of bd's cross-repository dependency, which
  gctk does not read yet. tk-r04de64's PR summary says a gctk built before
  that change misreads the dependency: while it holds, gctk's read of the
  bead fails.

## The merge waits on the move onto the dependency

The human gate stands in for a wait that bd ships, so the change records no
warrant for it ([warrants.md](../../docs/warrants.md)). Moving the writer onto
bd's cross-repository dependency is the work instead, and two beads carry it:

- tk-r04de64 (PR #1919) teaches gctk's store adapter, ledger and waits domain
  to read the dependency, and has `gctk bead wait` write it.
- The review ask tk-3k3vvj8 waits on tk-r04de64 and holds this PR's merge.
  The round that takes it brings this branch current and moves `Writer.Hold`
  onto the same writes, so all four commands hold such a wait with the
  dependency and file no human gate.

Review run tk-9wryclb's arch finding `arch-native-cross-store-wait` raised it.
`services/gctk/wait/record` is the one writer of such a wait, so the move
changes that writer alone.

## bd's bead gate in this city

Two Gas City faults keep bd's bead gate from releasing a wait across stores
here. Neither touches bd's cross-repository dependency, which reads the other
store directly.

**Route prefixes bd never matches.** bd finds a gate's target in another store
only through a prefix route whose prefix ends in a dash. `matchPrefixRoute` in
`cmd/bd/routed.go` (lines 483-494) skips every other route, and
`loadPrefixRoutes` loads each prefix as it is written. Gas City writes each
rig's bare prefix (`generateRoutesFor` in `cmd/gc/rig_beads.go`) and gives no
reason for the spelling. Its claim path relies on it: the comment above
`hookStartedKeyFor` in `cmd/gc/cmd_hook_claim.go` calls bd's fallback on a
local miss "a fallback the routes gascity writes never select". Read in this
city on 2026-12-31, gc-toolkit's `.beads/routes.jsonl` spells each of the
city's seven prefixes bare, such as `{"prefix":"tk","path":"."}`.

**A sweep that skips bead gates.** Core's `gate-sweep` order runs every 30
seconds and checks only timer and gh gates
(`internal/bootstrap/packs/core/orders/gate-sweep.toml`). Its script gives the
reason, in lines 18-20 of
`internal/bootstrap/packs/core/assets/scripts/gate-sweep.sh`: "Bead-type gates
are skipped: in beads v1.0.2, checkBeadGate is hard-coded to fail because
cross-rig routing was removed upstream. Restore `gc bd gate check --type=bead
--escalate` when beads adds it back." The reason does not hold for the city's
bd. `evaluateGates` in v1.4.2's `cmd/bd/gate.go` checks a gate whose await type
is `bead`, and gastownhall/gascity#9723 reports the limitation removed in
beads 1.3.1.

**Measured.** In scratch stores with bare-prefix routes, a bead gate on a
target in the other store stayed pending before and after its target closed,
and the waiting bead stayed out of `bd ready`. Finding F3 of tk-xecm6uv.5's
Research comment records it, with what it does not reach: the city's stores
run in server mode, which a scratch store cannot stand in for, and the
`<rig>:<bead-id>` await form was not tried.

**How often a human gate costs this city.** Every wait across stores is a
human gate a person clears. 21 such gates were filed in seven weeks, 18 in
November 2026 and 3 in December. Of the 16 `waits-for-` gates that had closed,
15 were cleared at or after their target closed, a median of 34 hours later (0
to 162 hours). The same comment's cost 3 holds the census.

**The fix at the source** is Gas City's, in two parts, and the upstream finding
tk-1ddpgb3 carries both:

- #9521, whose fix PR #9523 writes each route prefix with its trailing dash.
  It adds 689 lines and removes 38 in 13 files, at head `4a7806c18ae9`, and has
  been open since 2026-11-27. It changes what bd does on a local miss for every
  reader, the claim path among them.
- #9723, triaged P1 and open since 2026-12-02, with no fix PR found on
  2026-12-31. The fix its script names is one line in `gate-sweep.sh`, the
  restored `gc bd gate check --type=bead --escalate`, which releases a wait
  across stores only once bd can find the target, which is #9523.

The wait across stores needs neither fix, because bd's cross-repository
dependency uses no route and no sweep.

## The acts that keep a refusal

Three acts still refuse a wait on a bead in another store, and each refusal
names its next step:

- `bead-rehome.sh`, which also closes a retired PR's bead for the landing
  order (`internal/cli/prland.go`), refuses to close a bead another bead waits
  on while its successor is in another store. It prints, for each waiter, the
  human gate that holds it and the removal of its edge. Holding the wait there
  would be a new decision inside a script.
- `gctk review ask` writes its waits in the create that files the ask, so that
  no run takes the ask first, and a gate in the ask's store can only come after
  that create. It says to file the ask once the other bead has closed.
- `gctk gate create --type gctk:needs-review`, a stay's promise, holds a
  conversation only on work in its own store. It says to end the sitting at the
  hand-off.

`gctk bead arm` refuses a bead that already carries a wait edge into another
store, and names the edge's removal and the `gctk bead wait` call that holds
the wait.
