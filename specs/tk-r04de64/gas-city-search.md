---
name: Gas City search — a wait on a bead in another rig
description: The record, for tk-r04de64, of the Gas City and bd primitives compared before gctk bead wait made a wait on another rig's bead with bd's cross-repository dependency in place of a human gate, the measurements on stores set up as the city's that chose it and bound it, and the accommodation record for the two Gas City faults that keep bd's bead gate from carrying the wait. Read at beads v1.4.2 (581c4b783230) and gastownhall/gascity upstream fcd6c055e8. Read it when reviewing how a wait across stores is held, or before moving it onto another primitive.
---

# Gas City search: a wait on a bead in another rig

`gctk bead wait <bead> --for <bead in another rig>` makes the bead wait on
bd's cross-repository dependency, `external:<rig>:<bead>`, and files no human
gate. bd is read at beads v1.4.2, commit 581c4b783230, the city's bd. Gas City
is read at gastownhall/gascity upstream main fcd6c055e8, committed
2026-12-31T02:28:26Z.

## The need

A bead in one rig's store must not go on until a bead in another rig's store
closes, and must go on by itself once it does, as a wait inside one store
does: a routed bead is offered to its pool again, and an armed bead is sent at
the next deferred-dispatch pass. Before this change the verb held such a wait
on a human gate in the waiting bead's store, which a person cleared once the
other bead closed, so each such wait cost the operator a turn. The work bead's
Research comment counts them across the city's seven stores: 19 such gates were
filed between 2026-11-09 and 2026-12-19, and 7 of them waited only for the
other bead to close. None of the 7 cleared when that bead closed. Three were
cleared on the operator's ruling 3.5 to 34 hours after it, two were closed as
moot, one still stood 14 days after its bead closed, and one waits on a bead
that is open.

## The primitives compared

1. **bd's cross-repository dependency. Chosen.** beads
   `docs/core-concepts/dependencies.md`, "Cross-Repo Dependencies": configure
   the project's path under `external_projects`, label a bead in that project
   `provides:<capability>`, and `bd dep add <bead> external:<project>:<capability>`
   "blocks until an issue with that label is closed. bd ready, bd blocked, and
   bd dep tree resolve the capability at query time; an unconfigured or
   unavailable project remains blocking." The resolver is
   `internal/storage/externaldeps` (`Store`, `decorateBlocked`), and
   `cmd/bd/storage_chain.go` opens `<project path>/.beads` read-only on each
   read (`openForeignStore`). It needs no route and no sweep, so neither Gas
   City fault below touches it.
2. **bd's bead gate**, `bd gate create --type=bead --await-id <bead>`
   (`evaluateBeadGate` in `cmd/bd/gate.go`). The gate-type table in the same
   docs page reads "Local IDs only. Resolve cross-rig gates manually." In this
   city it never releases by itself, for the two faults in the accommodation
   record, so it would need a pack closer that re-implements the release bd's
   dependency already provides.
3. **A plain `blocks` edge onto the other bead.** bd stores the target as an
   external one (`IsExternalDepTarget`, `internal/storage/issueops`) and holds
   nothing on it.
4. **Gas City's `cross-rig-deps` order.** It keeps the dependents of a closed
   bead whose own id starts with `external:`, and no bead's id does, so it
   matches nothing.
5. **The human gate the verb filed.** It holds, and a person's turn releases
   it.

## Measured on stores set up as the city's

Two scratch stores in server mode on one dolt sql-server, each with the
city's config keys and `BD_ROUTING_MODE=off` and `BEADS_ROUTING_MODE=off`, as
every agent session exports, on 2026-12-31 between 03:36Z and 04:03Z. The work
bead's comment of 03:47Z records them.

- While the bead providing the capability was open, `bd ready` and the pool's
  own query shape (`bd ready --include-ephemeral --metadata-field
  gc.routed_to=<pool> --unassigned --json --limit 20`) left the waiter out, and
  so did `bd ready --brief` and `bd ready --has-metadata-key <key>
  --unassigned`, the forms gctk's deferred start reads. `bd blocked --json`
  listed it with `"blocked_by":["external:<project>:<id>"]`, the stored
  `is_blocked` flag stayed 0, and bd refused the waiter's claim and its close.
- After that bead closed, the next read offered the waiter and listed it under
  nothing. Nothing ran in between.
- `bd show` gives the waiter `dependencies: null`, `bd list` carries the edge
  as `{"depends_on_id":"external:...","type":"blocks"}`, and `bd dep list`
  prints `[]` with a warning on stderr. A second `bd dep add` of the same
  dependency exits 0 and keeps one edge.
- `bd label add <id> provides:<id>` is refused ("'provides:' labels are
  reserved for cross-project capabilities"). `bd label add <id> export:<id>`
  then `bd ship <id> --force --json` adds it to the bead while it is open
  (`"status":"shipped"`, then `"already_shipped"`), and the resolver still
  counts it only once that bead closes. `bd ship` with no exported bead exits 1.
- `bd config set external_projects.<rig> <path>` writes the store's
  config.yaml, and `bd config get` of an absent entry answers `""` with exit 0,
  through `gc bd --db <store>` as well.
- One project's dependencies added about 24 ms to the pool's query: the median
  of 10 runs was 77 ms with the dependency against 53 ms without.
- Gas City's `EnsureCanonicalConfig` (`internal/beads/contract/files.go`), run
  on a scratch config through a copy of upstream, kept an `external_projects`
  block on both its paths, the parsed-YAML edit and the malformed-file
  fallback.

On a pair in proxied-server mode, the mode gctk's store acceptance harness
starts, the dependency held and never released: bd warns `external project
"<project>" is unavailable; its capability dependencies remain blocking`, and
`bd ship` answers "ship is not supported in proxied-server mode".

In the city, read at 2026-12-31T04:29Z, every store's `metadata.json` names
`"dolt_mode": "server"`, all seven of them, and every rig's
`.beads/config.yaml` is git-ignored in its checkout (`git check-ignore`). The
city has no `[storage]` section, so `gc bd` hands bd its arguments unchanged: a
read-only `gc bd ship --dry-run` on gc-toolkit's store reached bd before 03:47Z.
A split city would refuse `ship` ("not vetted",
`cmd/gc/bd_split_allowlist.go`).

## What the dependency leaves to watch

- bd judges it only while it can open the other store at the entry's path. A
  store in proxied-server mode, or a rig moved off its path, leaves the bead
  held, and each bd read of the waiting store warns that the project is
  unavailable. The verb's help says so.
- bd's stored blocked flag ignores it, so a reader that takes that flag alone
  reads the bead as free. gctk reads the blocked listing, which applies the
  policy, and Gas City's pool reads `bd ready`.
- The store's answer gives no time for its landing, so `gctk bead holds`'s
  last-landed time leaves it out (docs/gctk-architecture.md, "The `bead holds`
  contract").
- One provides label serves every waiter on that bead, and removing a wait
  leaves the labels on the bead waited on, where they meet nothing else.

## Accommodation record

The change goes around bd's bead gate, which two Gas City behaviors keep from
carrying a wait across stores.

1. **Gas City's reasons, tested here.**
   - Gas City writes each rig's route prefix bare (`generateRoutesFor`,
     `cmd/gc/rig_beads.go`), and bd selects a route only by a prefix that ends
     in a dash (`matchPrefixRoute`, `cmd/bd/routed.go`). Gas City's claim path
     relies on that: "gascity writes never select (writeAllRoutes spells a bare
     prefix; bd matches an id's hyphenated one)" (`cmd/gc/cmd_hook_claim.go`).
     Tested on scratch stores with the city's bare routes: a bead gate on the
     other store's bead stayed pending after that bead closed. From
     gc-toolkit's store, raw `bd show` of another rig's bead answers not found
     while `gc bd show` finds it.
   - Core's gate sweep checks only timer and gh gates. Its reason,
     `gate-sweep.sh` lines 18-20, "in beads v1.0.2, checkBeadGate is hard-coded
     to fail because cross-rig routing was removed upstream", does not hold on
     bd 1.4.2: with dashed routes, `bd gate check --type=bead` resolved the gate
     once its bead closed.
   The work bead's Research comment, posted 2026-12-31 at 01:30Z, holds both
   measurements.
2. **The fix at the source, and the bead that carries it.**
   - The bare prefixes: gastownhall/gascity#8125 and #9521. Their fix, PR
     #9523, touches 13 files at +689/-38 and changes what bd does on a local
     miss for every bd command in a city.
   - The sweep's skip: gastownhall/gascity#9723, which has no PR. Read at
     upstream fcd6c055e8, its fix adds one check to `sweep_scope` in
     `internal/bootstrap/packs/core/assets/scripts/gate-sweep.sh`,
     `scope_bd gate check --type=bead --escalate`, whose failure is handled as
     the timer check's is there. bd 1.4.2 fails a bead check only when a read of
     a gate or of its bead fails, or a resolved gate does not close, and it
     leaves a gate whose bead it cannot find pending (`evaluateBeadGate` and
     `inspectBeadGate`, `cmd/bd/gate.go`). So on Gas City's bare routes the new
     check fails no sweep, and a gate on another store's bead stays pending
     until #9523 lands. The text that names what the sweep checks changes with
     it: the script's header (lines 18-20) and the comment on `sweep_scope`, the
     description in `orders/gate-sweep.toml`, and the order's row in the core
     pack's `README.md`. In `examples/gastown/maintenance_scripts_test.go`,
     `TestGateSweepSkipsBeadAndUnsupportedGateTypes` goes on refusing the
     condition type and expects the bead check, `gateSweepChecks` takes the bead
     check, so the sweep of each store is held to it, and a case beside
     `TestGateSweepPropagatesTimerGateBdFailures` holds its failure to the timer
     check's handling. `cmd/gc/testdata/gc_bd_shipped_invocations.jsonl` already
     lists the bead check, from the header's comment, and is regenerated for the
     lines that move. The estimate is about 45 lines added and 15 removed, in
     five files.

   The upstream finding tk-1ddpgb3 records both faults and both fixes for the
   operator, who sends upstream findings (docs/outbound-sends.md). The
   dependency needs neither fix, so nothing here waits on them.

## Why gctk holds it

The logic grows `gctk bead wait`, which gctk already holds, and the reads and
writes it adds are the store adapter's (`gcbd.External`, `Client.Config`,
`Client.SetConfig`, `Client.Ship`) and the ledger's (`AddExternal`).
