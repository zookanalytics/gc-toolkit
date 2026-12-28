---
name: Gas City search for reading the closed beads under many parents at once
description: The search AGENTS.md asks for before gctk's store adapter gains a read naming the closed beads under each of many parents, which the rig board's gather uses in place of one bd list --parent per open epic. What Gas City and bd offer for that read, read at named upstream commits, the bd behavior it works around with its measurement here, and the fix at the source. Read it when checking whether the read can move onto a Gas City or bd primitive, or when bd's list cost changes.
---

# Gas City search for reading the closed beads under many parents at once

gctk's store adapter gains one read, `ClosedChildIDs`
(`services/gctk/internal/gcbd/children.go`). It names the id of each closed bead
with a parent-child edge onto one of the parents asked, by parent, in one
`gc bd sql --json` query for every `IDBatch` parents. `listing.ClosedUnder`
reads those ids, then reads the beads' rows by id in batches, and keeps a row
only while the row itself still reads closed under that parent. The rig board's
gather reads the closed members of every open epic and Delivery through it,
which before took one `bd list --parent <epic>` per epic. The read writes
nothing and adds no key, no bead kind and no state to the store.

## The need

The closed members of each open epic and Delivery in a rig, every one of them,
since the Epics page lists each closed member and counts them. In the
gc-toolkit rig's store that is 28 open epics and about 600 closed members.

## Where the search looked

Each was read on 2026-12-28:

- bd as `github.com/steveyegge/beads` `v1.4.2` (`581c4b783`), the version the
  host's bd reports.
- Gas City at `gastownhall/gascity` `7a0748883a`, upstream main.

## What each offers

- **bd's listing names one parent.** `bd list --parent` is a single string
  (`cmd/bd/list.go`, the `listCmd.Flags().String("parent", ...)` line), and the
  filter it builds matches one id (`internal/storage/sqlbuild/filter.go`, the
  `filter.ParentID` clause). No other filter names several parents.
  `bd children <id>` is `bd list --parent <id> --status all`.
- **Gas City's bead API names no parent, or one.** `GET /v0/city/{city}/beads`
  (`humaHandleBeadList`, `internal/api/huma_handlers_beads.go`) filters by
  status, type, label, assignee and rig (`BeadListInput`,
  `internal/api/huma_types_beads.go`). Its handler says "all=true reads bypass
  the CachingStore (closed history lives only in the backing store) and are
  O(full history) per rig — seconds on a large city".
  `GET /v0/city/{city}/bead/{id}/deps` (`humaHandleBeadDeps`) lists one bead's
  children per request.
- **bd's SQL read covers what its filters do not.** `bd sql --json` answers a
  query against the store. gctk's adapter already reads through it for the
  blocked marks (`marksQuery`, `services/gctk/internal/gcbd/blocked.go`)
  and the last writes (`lastWritesQuery`, `writes.go`). The new query uses bd's
  own expression for an edge's target, `DepTargetExpr`
  (`internal/storage/sqlbuild/sqlbuild.go`), over both of bd's planes, the
  `issues` and `dependencies` tables and the `wisps` and `wisp_dependencies`
  tables, the pairs `IssuesFilterTables` and `WispsFilterTables` name. The
  query reads bd's tables by name, so a bd release that changes them breaks
  it. fakegc's contract case runs it against the city's bd, a run
  [docs/testing.md](../../docs/testing.md#the-contract-test) asks for whenever
  that bd changes, and the store acceptance test runs it against the same bd
  when asked.

The read composes bd's SQL read, since neither bd's listing nor Gas City's API
names several parents.

## The behavior this works around

Each `bd list` read costs the store work that grows with its whole labels,
dependencies and comments tables, whatever the read returns:
`SearchCountsSQL` (`internal/storage/sqlbuild/counts.go`) joins aggregates of
those tables, and its `deps_json` aggregate builds a JSON object for every
dependency row in the store. bd gives no reason for it. Upstream treats it as a
fault: gastownhall/beads issues #6701, #7291 and #7635 describe it, and PR #8535
reads ids first, up to 200 ids, on main. No beads release carries that PR
(tk-lugqf56).

Measured here, by the research run before this change (tk-i2fa7yz): every bd
call of one rebuild of the gc-toolkit rig's board, replayed one at a time with
bd 1.4.2 against a private Dolt server over a copy of the store, at host load 21
to 27, cost the server 67.0 CPU-seconds. The 28 `--parent` reads were 54.4 of
them (81%). Each cost about 2 CPU-seconds whatever it returned: the median was
1.96, a one-row epic cost 2.2 and an epic with 312 closed members 2.55. The
board rebuilds each time its cached document expires (`server.RigBoardTTL`)
while a page polls, so the cost recurred on each expiry.

This change, measured the same way on a copy of the store taken
2026-12-28T06:19Z, in three pairs interleaved at host loads from 70 to 410: a
rebuild makes 14 bd calls instead of 37, and its calls, replayed one at a time,
cost the server 29.8 to 31.4 CPU-seconds against 81.6 to 90.3 before. The
children query cost 0.7 and the four reads of the 605 rows it named about 8,
where the 28 `--parent` reads cost 60.3 to 62.7. Every board document built
before and after the change was the same.

## The fix at the source

- Upstream: beads PR #8535, merged to main on 2026-12-10 (`5bf9bd7da9`). v1.4.0
  to v1.4.2 sit on a line that diverged before it. The finding is tk-lugqf56.
- In the city: gc-2a9zzf (gascity rig, P1, open, held for placement) carries
  PR #8535's read as a beads patch in the tree the city builds bd and gc from.
  Its size is one patch to that tree.

With that fix, each `--parent` read would be cheap, but the board would still
spawn one bd process per open epic on each rebuild, so this change stands either
way.
