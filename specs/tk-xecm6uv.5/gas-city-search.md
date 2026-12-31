---
name: Gas City search — waits across stores in park, takeaway and dispose
description: The record, for tk-xecm6uv.5, of the Gas City and bd primitives searched before gctk bead park, gctk bead takeaway and gctk reaction dispose came to hold a wait on a bead in another rig's store with bd's cross-repository dependency, through the writer gctk bead wait uses. It records why a human gate and bd's bead gate are not the primitive here, and which acts still refuse such a wait. Read at gastownhall/gascity main 3c70df0574 and gastownhall/beads v1.4.2. Read it when reviewing those flags, or before moving the writer onto another primitive.
---

# Gas City search: waits across stores

Gas City is read at gastownhall/gascity main `3c70df0574` (committed
2026-12-31T00:38:17Z), and bd at gastownhall/beads `v1.4.2` (`581c4b783230`),
the city's bd build. This record extends two others.
[tk-xecm6uv.1's](../tk-xecm6uv.1/gas-city-search.md) holds the search for
`gctk bead wait` and the accommodation of bd's edge into another store.
[tk-r04de64's](../tk-r04de64/gas-city-search.md) compares the primitives for a
wait on a bead in another rig, measures bd's cross-repository dependency on
stores set up as the city's, and holds the accommodation record for the Gas
City faults that keep bd's bead gate from carrying the wait.

## What the change does

`gctk bead wait` holds a wait on a bead in another rig's store by bd's
cross-repository dependency, `external:<rig>:<bead>`. The writes that make it
move into `services/gctk/wait/record`, and three more flags hold such a wait
through that writer instead of refusing it:

- `gctk bead park <bead> --waiting-on <bead>` parks the bead by the dependency.
- `gctk bead takeaway <bead> --waiting-on <bead>` writes the dependency after
  the headline, where it writes a wait edge within one store.
- `gctk reaction dispose <bead> --waiting-on <bead>` writes the dependency
  before the close brief at the close exit, and arms the validating closer for
  when that bead closes, as `gctk bead wait --then close` does. At the blocked
  exit it hands the wait to the takeaway.

The surface grows: each flag took a bead of the waiting bead's store, and now
takes one of another rig's store as well. The change adds no flag, verb,
metadata key or state. The writes are the ones `gctk bead wait` makes: the
waiting store's config entry `external_projects.<rig>`, the labels
`export:<bead>` and `provides:<bead>` on the bead waited on, and the
dependency.

## The primitives searched

- **bd's `dep add`.** An edge onto a bead of another id prefix holds nothing.
  `resolveUnresolvedDepTarget` in `cmd/bd/dep.go` passes a target of another
  prefix through unverified, as "the multi-rig 'add now, route later' shape",
  and the waiting bead's database reads only its own beads for its blocked
  rule. tk-xecm6uv.1's record measures it, and the upstream finding tk-s2m9tee
  carries its fix at the source.
- **bd's cross-repository dependency**
  (`bd dep add <bead> external:<project>:<capability>`). It covers this wait,
  and the writer composes it. bd's `docs/core-concepts/dependencies.md`,
  "Cross-Repo Dependencies", has the store name the other project's path under
  `external_projects` and a bead there carry `provides:<capability>`. The
  dependency "blocks until an issue with that label is closed", and `bd ready`,
  `bd blocked` and `bd dep tree` "resolve the capability at query time".
  `Store.resolveReferences` in `internal/storage/externaldeps/resolver.go`
  opens the other store and counts the dependency met only once that bead is
  closed, with no route and no sweep. The capability can name the bead waited
  on: bd reserves `provides:` labels for `bd ship` (`cmd/bd/label.go`), which
  gives `provides:<id>` to the bead that carries `export:<id>`
  (`cmd/bd/ship.go`). tk-xecm6uv.1's record set it aside because no store
  configures `external_projects` and a reference names a capability rather
  than a bead. Neither stops it, because the writer adds the store's entry and
  ships the bead. tk-r04de64's record measures it holding and releasing on
  stores in server mode set up as the city's are, and what it leaves to watch.
- **A human gate** (`bd gate create --type=human`, which `human-gate.sh`
  files). It holds, since the gate and its blocks edge are both in the waiting
  bead's store, but only a person releases it, once the other bead closes. The
  dependency releases the same wait with no person. Before `gctk bead wait`
  moved onto the dependency, it filed such a gate under the key
  `waits-for-<bead>`. 21 such gates were filed in seven weeks, 18 in November
  2026 and 3 in December. Of the 16 that had closed, 15 were cleared at or
  after their target closed, a median of 34 hours later (0 to 162 hours). Cost
  3 of tk-xecm6uv.5's Research comment holds the census.
- **bd's bead gate**, `bd gate create --type=bead --await-id <bead>`, which
  "Waits for another bead to close" (`cmd/bd/gate.go`). bd documents it for
  one store: its gate table in the same page reads "Local IDs only. Resolve
  cross-rig gates manually." In this city it also cannot release a wait across
  stores, for two Gas City faults: Gas City writes each rig's route prefix
  without the dash bd matches, and core's gate sweep skips bead gates.
  tk-r04de64's accommodation record holds both, with the reason Gas City gives
  for each, the test of that reason here, and the fix at the source, which the
  upstream finding tk-1ddpgb3 carries. Finding F3 of tk-xecm6uv.5's Research
  comment measured the first fault: in scratch stores with bare-prefix routes,
  a bead gate on a target in the other store stayed pending before and after
  its target closed. The dependency needs neither fix, because it uses no route
  and no sweep.

## A wait the dependency holds is a wait on work

The dependency is no human gate, so `takeaway.WorkBlockers` counts it among the
waits the bead's work is on. A later takeaway's `--route` on the bead is
refused until the far bead closes, as for a blocker in the bead's own store,
and so is the first reaction's actionable exit, which reads the same blockers.

## The acts that keep a refusal

Three acts still refuse a wait on a bead in another store, and each refusal
names its next step:

- `bead-rehome.sh`, which also closes a retired PR's bead for the landing
  order (`internal/cli/prland.go`), refuses to close a bead another bead waits
  on while its successor is in another store. It prints, for each waiter, the
  `gctk bead wait` call that holds it on the successor and the removal of its
  edge. Holding the wait there would be a new decision inside a script.
- `gctk review ask` writes its waits in the create that files the ask, so that
  no run takes the ask first, and refuses a wait on a bead its store does not
  hold. It says to file the ask once the other bead has closed.
- `gctk gate create --type gctk:needs-review`, a stay's promise, holds a
  conversation only on work in its own store. It says to end the sitting at the
  hand-off.

`gctk bead arm` refuses a bead that already carries a wait edge into another
store, and names the edge's removal and the `gctk bead wait` call that holds
the wait.
