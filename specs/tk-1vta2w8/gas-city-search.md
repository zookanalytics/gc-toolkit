---
name: Gas City search for the hand-off's agent check (tk-1vta2w8)
description: What Gas City provides toward checking the agent a gctk hand-off names, the reasons Gas City gives for refusing a loose spelling and a route into a store the agent does not read, and the dry runs that test both against this city. Read it to review why the arm checks the roster itself and mirrors Gas City's store rule.
---

# Gas City search for the hand-off's agent check

The change makes gctk's hand-off take only an agent named as `gc agent list`
prints it, whose hook reads the bead's store. It checks the name when the
hand-off is made and again before a deferred-dispatch pass makes it
(`arm.Arms.checkHandOff`). The store rule is Gas City's, mirrored in
`gascity.Agent.Reads`, and `reaction.Assignable` applies the same rule. The
change adds no verb, mode, key or state. It accommodates two behaviors of Gas
City, its refusal of a loose spelling in a stored route and its refusal of a
route into a store the agent does not read, so this is the record AGENTS.md
asks of such a change.

Searched in `gastownhall/gascity` main at 3c70df05740c on 2026-12-31, read from
the city's checkout of Gas City as its `upstream/main`. The city runs gc 1.4.3.

## What the check composes

The roster, `gc agent list --json`, which gctk reads already
(`Runtime.Agents`), and the rig list, `gc rig list --json` (`Runtime.Rigs`).
The roster gives each agent's qualified name, its own name, its rig and its
scope. The rig list gives each store's bead prefix. The check is a pure
function over those two reads.

## What was weighed and does not cover the need

- **`gc sling <agent> <bead> --no-formula --no-convoy --dry-run --json`.** It
  runs Gas City's own resolver and its cross-store check, and prints the
  resolved identity as `target` (`slingJSONResult` in `cmd/gc/cmd_sling.go`).
  It does not cover the need for four reasons. It took 3.8 s a call in two
  runs, against 0.22 s for a roster read in three, as the research on this
  bead measured at 2026-12-31T00:22Z. It reads the bead, and was never tried
  on a bead something holds,
  which every armed hand-off is. Its suggestion for the rig-qualified mechanik
  names the polecat pool, an agent the hand-off refuses. And the agent its
  loose forms resolve to depends on the directory it runs in (below). The
  assignee form, a refinery's or the keeper's, makes no sling at all, so for it
  the dry run would only stand in for the write.
- **`gc agent is-foreign <identity>`** (`cmd/gc/cmd_agent_is_foreign.go`). It
  answers whether the city can vouch for an identity, by its roster or its
  session records. It resolves no name, and it vouches for session ids, which
  are no hand-off target.
- **`resolveAgentIdentity`** (`cmd/gc/cmd_agent.go`). It is the resolver
  behind `gc sling`, and no command exposes it alone.
- **`AgentReachesWorkflowStore`** (`internal/agentutil/resolve.go`). It is Gas
  City's rule for which store an agent reads, and no command answers it alone.
  `gc sling`'s preflight applies it, with the cost and limits above. gctk
  mirrors it in `gascity.Agent.Reads`.

## Gas City's reasons, and the test against this city

**A stored route is canonical.** `resolveAgentIdentity` takes a bare name in
the caller's rig, the name as written, then a bare name unique in the city,
and strips no qualifier. Its comment gives the reason: "This context
sensitivity is for interactive CLI input. Persisted routes such as
gc.routed_to must already be canonical and must not be re-resolved here."

**A rig-scoped agent reads its own rig's store.** `AgentReachesWorkflowStore`
answers true for an agent scoped to the city, true for the city's own store
when the agent serves no rig, and otherwise true only for the agent's own
rig's store. Its comment: "City-scoped agents are cross-store eligible: a
city-wide singleton legitimately serves work in ANY store ... Rig-scoped agents
stay single-store". `CrossStoreRouteError` in `internal/sling/sling.go` refuses
such a route because "Cross-store routes silently wedge pools".

Measured on 2026-12-31 from 02:30:20Z to 02:30:34Z, each a `gc sling <agent>
<bead> --no-formula --no-convoy --dry-run --json` run from the gc-toolkit rig's
root with `GC_DIR` unset, on the open bead tk-1vta2w8 and on an open bead in
the city's own store:

| Agent as written | Bead | Exit | Resolved as |
|---|---|---|---|
| `gc-toolkit/gc-toolkit.mechanik` | tk-1vta2w8 | 1 | `target_resolve_failed` |
| `gc-toolkit.mechanik` | tk-1vta2w8 | 0 | `gc-toolkit.mechanik` |
| `mechanik` | tk-1vta2w8 | 0 | `gc-toolkit.mechanik` |
| `gc-toolkit/gc-toolkit.refinery` | tk-1vta2w8 | 0 | `gc-toolkit/gc-toolkit.refinery` |
| `gc-toolkit.refinery` | tk-1vta2w8 | 0 | `gc-toolkit/gc-toolkit.refinery` |
| `gc-toolkit/gc-toolkit.refinery` | the city's bead | 1 | refused: "refusing cross-store route: bead ... lives in city:<city> but target "gc-toolkit/gc-toolkit.refinery" reads rig:gc-toolkit" |
| `gc-toolkit.mechanik` | the city's bead | 0 | `gc-toolkit.mechanik` |

The same dry run of `gc-toolkit.refinery` on tk-1vta2w8 from the city's root
answered `target_resolve_failed`, so that spelling reaches the refinery only
from inside its rig. Both reasons hold here: the rig-qualified mechanik
resolves nowhere, and a rig's refinery takes no bead from the city's store.
Neither behavior is a fault, so no upstream bead is owed.

What gctk keeps beside Gas City's resolver is the refusal of the loose forms
that do resolve, such as the bare `mechanik`. A hand-off stores the name, and
nudges the agent by it, so the name is the canonical one the roster prints,
whatever directory made the hand-off.
