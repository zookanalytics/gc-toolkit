---
name: Gas City search for what the supervisor's bead row leaves out (tk-kivj0my)
description: What tk-kivj0my read in Gas City and measured on the supervisor's bead routes for a row's update time, template flag, priority and dependencies, beyond specs/tk-ivqez0f/gas-city-search.md, with the reason Gas City gives for each and the fix at the source where the behavior is a fault. Read it before moving a gctk bead read onto the supervisor's copy.
---

# Gas City search for what the supervisor's bead row leaves out

The doc comment on `gcbd.ShowCached` (services/gctk/internal/gcbd/gcbd.go) is
the contract for a read that takes the supervisor's cached copy. It lists what
the row leaves out or recasts, of the fields gctk's `Bead` decodes, and
docs/review-correctness.md ("Reads through the supervisor API") sends a review of
a cached read to it.
[specs/tk-ivqez0f/gas-city-search.md](../tk-ivqez0f/gas-city-search.md) records
the row's notes, close time, await fields, status and metadata. This record
holds the rest of the list: the update time, the template flag, the priority and
the dependencies.

Gas City was read at `gastownhall/gascity` main aa76ef5838 (2026-11-28T19:39Z).
The city's gc is built from 210638e33c (`go version -m`), and each symbol below
reads the same there. The city's supervisor reads its stores through Gas City's
native Dolt store, as its status reports (`.beads` is `NativeDoltStore`). The
live reads were made on 2026-11-28 between 20:44Z and 20:49Z, with `curl`
against the supervisor's `/v0/city/<city>/bead/<id>` and
`/v0/city/<city>/beads?rig=gc-toolkit&limit=1000`, set beside
`gc bd show <id> --json`.

## What was searched

| Primitive | What it gives | The reason Gas City gives |
|---|---|---|
| `beadFromNativeIssue` (`internal/beads/native_dolt_store.go:3395`), the native store's conversion of a stored issue into the row | The created time and never the update time. No native-store file under `internal/beads` sets `UpdatedAt`, where BdStore (`bdstore.go:1274`), the doltlite read store (`doltlite_read_store.go:1568`) and MemStore (`memstore.go:187`) each fill it. The beads library's issue carries the time (`types.Issue.UpdatedAt` in `github.com/steveyegge/beads` v1.3.4) | None. `beads.Bead` says only "UpdatedAt is zero for legacy beads; UpdatedBefore falls back to CreatedAt" (`beads.go:134`), and a native row is not a legacy bead. It is a fault, as the last section says |
| `beads.Bead` (`internal/beads/beads.go:127`), the row `humaHandleBeadGet` serves (`internal/api/huma_handlers_beads.go:751`, which answers `IndexOutput[beads.Bead]`) | No template flag among its fields | None. `beads.Bead` declares no template field, so none of Gas City's stores fills one, and its doc says nothing of templates. Gas City's listing keeps template rows: `nativeListReadRequest` (`internal/beads/native_dolt_store_read_roles.go:81`) sets `IncludeTemplates: true`, and its comment says the include flags lift bd's type and plane suppressions "in the same spirit" as `AllFlag`, which keeps rows a default filter would drop. So a template can reach the row with no field that marks it a template |
| `nativePriorityFromIssue` (`native_dolt_store.go:3445`) | nil for a priority of 2, so the row leaves the priority out (`json:"priority,omitempty"`) | "Upstream beads stores omitted priority as P2. Gas City's Store surface represents that unset/default state as nil, matching BdStore's sparse JSON decode semantics for callers that distinguish unset from explicit." It holds for Gas City's readers. gctk's `PriorityInt` reads a row with no priority as 0, so a cached read of a priority-2 bead reads priority 0 |
| `Dep` (`beads.go:1044`), which `beadFromNativeIssue` fills (`native_dolt_store.go:3428`) | Each dependency as `issue_id`, `depends_on_id` and `type`, which names the far bead by id alone | Its model: "Dep represents a dependency relationship between two beads. The IssueID depends on (is blocked by) DependsOnID." (`beads.go:1041`). `GET /v0/city/{city}/bead/{id}/deps` (`humaHandleBeadDeps`, `huma_handlers_beads.go:774`) lists a bead's children, not the far beads of its edges. A `gc bd show` row carries each far bead's own row with the edge's `dependency_type`, which `gcbd.Client.Blockers` reads |

## Measured

- Update time. The list route returned 964 rows at 20:48:30Z, and none carried
  `updated_at`. The single-bead rows of tk-kivj0my, tk-npkp7mk.7 and tk-byxozcw
  carried none, where `gc bd show` gave each one a time, such as
  2026-11-28T20:41:26Z for tk-kivj0my.
- Template flag. None of the 964 rows carried `is_template`. No bead in the
  gc-toolkit store is a template (`gc bd sql "select id from issues where
  is_template = 1 limit 3"` gave 0 rows), so no read here meets this gap today.
- Priority. 261 of the 964 rows carried a priority. tk-kivj0my and tk-byxozcw,
  at priority 2 in the store, carried none, and tk-npkp7mk.7, at priority 1,
  carried 1.
- Dependencies. tk-npkp7mk.7's row gave its first edge as
  `{"issue_id":"tk-npkp7mk.7","depends_on_id":"tk-rm4rhqm","type":"blocks"}`,
  where `gc bd show` gave the far bead's id, its status (closed), its issue type
  and the edge's `dependency_type`.
- The keys of the 964 rows, taken together, were assignee, created_at,
  defer_until, dependencies, description, ephemeral, id, is_blocked,
  issue_type, labels, metadata, parent, priority, status and title.

## The fault and its fix

The native store's missing update time is a fault: Gas City gives no reason for
it, and its other stores fill the field. It reaches Gas City's own queries as
well as the cached row. `ListQuery.Matches` tests `UpdatedBefore` against
`beadUpdatedReferenceTime` (`internal/beads/query.go:368`), which falls back to
the created time, so an `UpdatedBefore` query, such as wisp GC's
(`cmd/gc/wisp_gc.go:906`), judges a bead the native store read by when it was
created. The
fix at the source sets `UpdatedAt: issue.UpdatedAt` in `beadFromNativeIssue`,
truncated to the second as BdStore's is, with a test that a native row carries
its update time. It is about one line and a test. It is filed as held work in
the store of the rig that builds the city's gc, for the operator to place, and
the PR summary names the bead.

The priority and the dependencies are Gas City's row as it is designed, for the
reasons the table cites, so they have no fix at the source. Gas City gives no
reason for leaving out the template flag. No bead in this store is a template, so
the gap fires 0 times here, and nothing is filed at the source for it. gctk reads
any of these fields through `gcbd.Show`.
