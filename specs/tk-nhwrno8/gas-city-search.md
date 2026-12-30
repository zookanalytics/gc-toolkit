---
name: Gas City search for naming gc bd's store by --rig and --city (tk-nhwrno8)
description: The Gas City and bd primitives searched for each need of the pack's move off the store flags gc bd refuses, with what each covers, and the record AGENTS.md asks of a change that accommodates a Gas City behavior, for the refusal and for the refusal of text that opens with a dash. Read it when reviewing the change, or before a change that names a store for gc bd.
---

# Gas City search for naming gc bd's store by --rig and --city

Gas City's gc bd refuses a call that names a store, workspace or service by one
of bd's root flags. This change moves every call the pack makes, and every
command it tells a person or an agent to type, to the selectors gc bd takes. It
makes its test fakes refuse those flags as gc does. It adds no
script, service, order, key or state, so it lands no warrant. The scripts whose
store option named a path, run-cancel.sh, queue-priority.sh and
notification-wisp-reap.sh, take a selector in its place.

Upstream is read at `gastownhall/gascity` main e8bf95e309 (2026-12-30), which
holds the refusal from 409386182e (#10365, 2026-12-28) on. The city's synced
build, bfa3e9c20c, contains that commit, and the build the city runs,
b144e85f40, does not. bd is `steveyegge/beads` v1.4.2, which both builds run
here. Measurements come from the research on this bead, its `## Research`
comment, by its finding numbers (F1 to F7), or from this change's own checks
where they are named so.

## The refusal

**The behavior.** gc bd refuses each of bd's root flags that selects another
store, workspace or service, before `--` and in any spelling: `-C/--directory`,
`--db`, `--database`, `--global`, `--scope` and `-R/--remote`
(`bdOtherServiceRefusal` and `bdStoreFlags` in
`cmd/gc/bd_qualified_operand.go`). It exits 1 and writes nothing, and no
setting turns it off. A command that declares its own flag of that name keeps
it (`bdLocalFlagPaths`).

**The reason Gas City gives.** "gc bd always works on the city's own store, so
each is refused on every city in every spelling, unless the resolved command
declares its own flag of that name" (the comment on `bdStoreFlags`). The
refusal names the selector to use instead: "use `gc bd --rig <rig>` to pick a
scope" (`bdStoreFlagRefusalMsg`).

**Tested here.** Every store the pack named by path is one of this city's
stores, a rig's or the city's own. Gas City's selectors reach each of them (the
next section), so the reason holds here, and the behavior is no fault. The
research measured the refusal on the synced build, in a scratch city with a
fresh store and this city's bd: it refused every store-flag spelling with
"Nothing was written", and gctk at the base failed every pinned call (its
"The problem" section).

The operator's ruling binds the work to the refusing build with no fork patch:
"my plan is to take upstreams rule, so we need to adjust our usage as
necessary" (conversation tk-uink462, 2026-12-29, as the order quotes it).

## Name a rig's store, and the city's own

**Covered: gc bd's `--rig <name>` and `--city <path>`.** gc reads both before
`--` (`extractBdScopeFlags` in `cmd/gc/cmd_bd.go`). `--rig` pins the named
rig's store, and an explicit `--city` pins the city's own: "a deliberate city
scope must never be silently downgraded to a rig store by bead-prefix /
GC_RIG-env / cwd auto-detection" (`resolveBdScopeTarget`). Neither then routes
by prefix, as `--db` did not. `gc help bd` gives both: "Use --rig <name> to pin
a specific rig store, or --city <path> to pin the city (HQ) store" (the bd
command's long help in `cmd/gc/cmd_bd.go`). `--rig` names no store for the
city: `rigByName` (`cmd/gc/cmd_rig_endpoint.go`) reads the city's rigs, which
hold no row for the city, so `gc bd --rig <the city's own name>` exits 1 with
`rig "<name>" not found`. `extractBdScopeFlags` and `resolveBdScopeTarget` read
the same at b144e85f40, and F1 measured both selectors on both builds, for
reads and writes.

## Turn a store's path into its selector

**Not covered.** gctk, the scripts and the doctor checks resolve a store as a
path, and a selector needs the rig's name. `gc bd where --json` passes bd's own
`where` answer through, which carries `path`, `redirected_from`, `prefix` and
`database_path`, and no rig name (`WhereResult` in bd's `cmd/bd/where.go`). Two
reads carry the names (F6). `gc rig list --json` holds each rig's name, path
and prefix, with an `hq` flag on the city's own row. `gc config show --json`
holds the rigs with no row for the city. So gctk reads the rig list once per
process (`gascity.City.Rigs`), and each script and check takes the flag from
the rig row it already reads (`rig-map.sh`). Gas City sets `GC_RIG` and
`GC_RIG_ROOT` in a rig's sessions (`cmd/gc/template_resolve.go`) and in a
rig-scoped order's run (`cmd/gc/order_store.go`). gctk names those stores, and
the city's from `GC_CITY_PATH`, without reading the list
(`gcbd.Client.resolveScope`).

## Find a refused flag before a call runs

**Not covered.** gc lint's `bd-unknown-flag` check (`lintPrompt` in
`cmd/gc/cmd_lint.go`, over `bdflags.ScanUnknownFlags`) reads prompt templates
only, and it reports a flag bd does not know. bd knows each refused flag. The
refusal acts only when gc bd runs. So two shared test fakes refuse the flags as
gc does: the fake gc in `services/gctk/internal/gcbd/fakegc`, which the shared
test harness installs, and `assets/scripts/gc-bd.stub.sh`, which a suite's own
gc stub can hand bd to. A refused call fails a test that runs it through either.
A suite whose own gc stub answers bd itself refuses nothing. A refused flag in
the pack's text, in a script line no test runs, or in a script only such suites
run meets no check before merge. The new gc refuses it at its first use: it
exits 1, names the flag and writes nothing.

## The refusal of text that opens with a dash

This is the record AGENTS.md asks of an accommodation, for the one sentence the
`gc-toolkit.records` skill gains.

**The behavior.** When the bd gc runs matches none of the inventories gc pins
exactly, gc refuses with a conservative scan of the argv
(`bdStoreFlagFallbackScan`, which `bdOtherServiceRefusal` falls back to). The
scan reads any argument before `--` that opens with a single dash and holds a
capital C or R as a store flag's shorthand (`bdStoreFlagToken`). So a note, a
description, a title or a reason passed as an argument of its own, such as
`--append-notes "- Check it"`, is refused. `--append-notes="- Check it"` passes,
and so does text with no capital C or R.

**The reason Gas City gives.** "Over-refusing is safe: a value that only looks
like a short-flag cluster with C or R is refused too" (the comment on
`bdStoreFlagFallbackScan`). Without an inventory, "Either way bd would reject
such an argv, but gc's own guards read ids from it first, so it is refused here
rather than passed on" (the comment on `bdOtherServiceRefusal`).

**Tested against this city.** The research measured it (F3, F4):

- The synced gc admitted this city's bd 1.4.2 as a subset. After the first call
  that needed it, the scratch city's `.gc/cache/bd-inventory.json` held
  `"match":"subset"` and `"admitted_inventory":"bd-1.4.2"`, with 11
  differences, each about the five `federation` subcommands. So the scan
  applies here. The live city runs the same bd, and only the deploy measures its
  verdict.
- On the synced gc, `update --append-notes "- Rework the test"`,
  `--description "- Rework ..."`, `--title "- Rework title"` and
  `close --reason "- Rework reason"` exited 1 with the `-R/--remote` message,
  and `--append-notes "- Check the cases"` with the `-C/--directory` one.
  `--append-notes "- lowercase only"` and
  `--append-notes="- Rework the test, one token"` passed. Each passed on the
  installed gc.
- How often the shape occurs: the order's record counted the 30 days before the
  research. Of the 15,604 `gc bd` writes and the 8,734 gctk calls whose text it
  could see, none passed text that opens with a dash and holds a capital C or
  R. One gctk argument opened with a dash and held neither. It could not see the
  text of 669 writes.

**Where the reason does not hold.** The over-refusal falls on legitimate text,
so here it is a fault. Its source is this city's bd build, which is built
without CGO and so lacks the `federation` subcommands of the pinned tree, and gc
admits it as a subset (F3). A bd that matches its pinned
tree exactly, such as a CGO build, removes the scan at its source. No bead
carries that fix: on the sitting's recommendation of one sentence and no other
work for this refusal, the operator answered "yes" (conversation tk-uink462,
2026-12-30T03:24Z, as the research quotes it). The refusal exits 1 at the call,
names the flag it refused, and writes nothing, so the caller sees it at once.

**Gas City's own record.** The fork's sync notes say of the inventory check
"It refuses nothing on a non-split city"
(`engdocs/contributors/upstream-sync-2026-12-29.md` line 457 at bfa3e9c20c),
which the scratch city contradicts (F3). That file is in the fork's checkout,
which this work writes nothing in.
