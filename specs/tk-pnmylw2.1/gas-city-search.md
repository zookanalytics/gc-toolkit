---
name: Gas City search for the town worker pool and the route reminder's reach
description: The search behind each piece of surface the town worker pool's units add (tk-pnmylw2.1, design.md beside this file), and the record for the one Gas City behavior that design changes, the route reminder's nudge for mail, with the reason Gas City gives, the measurement and the fix at the source. Read it when you build one of those units, or review a change that adds city-scoped surface to the PR path. It cites Gas City at gastownhall/gascity upstream main b463ed37e5, Gas Town at gastownhall/gascity-packs main d2eca32560b1, and the route reminder at the gascity rig's fork main bfa3e9c20c.
---

# Gas City search: the town worker pool and the route reminder's reach

Gas City is cited by symbol at `gastownhall/gascity` upstream main b463ed37e5
(2026-12-30), and Gas Town at `gastownhall/gascity-packs` main d2eca32560b1
(2026-12-23). The route reminder this city runs is the gascity rig's fork, cited
at its main bfa3e9c20c (2026-12-29). A fork is not evidence of what Gas City
ships, so the fork is cited only for the behavior this city runs.

## What Gas City gives the city

- **City-scoped agents that serve any store.** An agent's `scope` is `city` or
  `rig` (`Agent.Scope` in `internal/config/config.go`), and a city-scoped agent
  may take work from any store (`AgentIsCrossStoreEligible` in
  `internal/agentutil/resolve.go`).
- **The store a bead's work is filed in.** A sling opens the store the bead's
  prefix names (`resolveSlingStoreRoot` in `cmd/gc/cmd_sling.go`).
- **The city root as a city-scoped pour's repository.** A sling resolves a
  pour's base branch from the bead's `metadata.target`, then the bead's rig, then
  the agent's rig, and else by probing the default branch of the repository at
  the city path (`SlingFormulaTargetBranch` and `SlingFormulaRepoDir` in
  `internal/sling/sling.go`).
- **Orders at city scope.** An order registers once for the city when its scope
  is `city`, and once per rig otherwise (`Order.Scope` and `IsCityScoped` in
  `internal/orders/order.go`).
- **The city from the environment first.** gc resolves the city from
  `GC_CITY`, `GC_CITY_PATH` and `GC_CITY_ROOT` before it walks up from the
  working directory (`resolveExplicitCityPathEnv` in `cmd/gc/city_context.go`).
- **A reload when the config changes.** The controller watches the city's config
  files and reloads on a change (`WatchTargets` in `internal/config/revision.go`,
  and the config watcher in `cmd/gc/city_runtime.go`).
- **A store's identity, tracked in git.** `.beads/identity.toml` is a scope's
  project id (`ProjectIdentityPath` and `ReadProjectIdentity` in
  `internal/beads/contract/identity.go`), the city root's `.gitignore` keeps it
  tracked (`cityGitignoreEntries` in `cmd/gc/gitignore.go`), and gc refuses to
  overwrite one with another id (`writeProjectIdentityIfNeeded` in
  `cmd/gc/dolt_project_id.go`).
- **Gas Town's city pool.** The dog is city-scoped (`scope = "city"`,
  `wake_mode = "fresh"`, `min_active_sessions = 0`, in
  `gastown/agents/dog/agent.toml`), and it executes "infrastructure maintenance
  formulas" (`gastown/agents/dog/prompt.template.md`). Gas Town's refinery is
  rig-scoped (`scope = "rig"`, in `gastown/agents/refinery/agent.toml`).

## Each piece of surface

### The town pool

Searched for: an agent that builds a change to the city's own repository and
delivers it as a pull request. Gas City's city-scoped worker is the dog, which
runs maintenance formulas on the host and has no pull request. Gas Town's
polecat and refinery are rig-scoped. So the pool is a Gas City agent declared at
city scope, running the pack's own work formula, and Gas City needs no change
for it.

What Gas City leaves to the pack: a city-scoped agent gets no formula vars.
`FormulaVars` is a field of a rig (`Rig.FormulaVars` in
`internal/config/config.go`), and a sling folds a rig's `formula_vars` into a
pour only for an agent that has a rig (`mergeRigFormulaVars` in
`internal/sling/sling.go`). The design declares no check command for the town
and gives the town's gates in the pool's prompt, which is the formula's own
course when every command is empty. So nothing is built around the gap, and no
fix is owed for it.

### The town's per-bead tree

Searched for: a per-bead tree that Gas City cuts for a city-scoped pour. Gas City
makes an agent's home from its `work_dir` and `pre_start` (`Agent.WorkDir` and
`Agent.PreStart` in `internal/config/config.go`) and reads the city path as a
city-scoped pour's repository (above). It cuts no tree for a bead, for a rig or
for the city, and the pack's workspace step cuts a rig's. So the tree is that
step's city case.

### The store of town work

Searched for: a store of its own for the town repo. A scope's store is named by
its tracked identity file, and the town repo tracks the city store's. A clone of
the town repo registered as a rig checks out that file, and gc refuses to
overwrite it with another id. So the town repo's store is the city store, and
nothing is added.

### The town refinery and the city's PR orders

Searched for: a merge flow for the city. A rig carries `DefaultBranch` and
`DefaultMergeStrategy` (`Rig` in `internal/config/config.go`), the city carries
neither, and `SlingMergeStrategy` in `internal/sling/sling.go` reads only a
rig's. Gas Town's refinery is rig-scoped. So the city's landing is the pack's
refinery and its PR orders, the PR watch's poll and hourly net and the landing
order, declared at city scope, which `IsCityScoped` registers once. These run the pack's existing landing nouns, so they add none.
The units that add them re-verify the warrants those nouns carry, such as the
saved GitHub read, the land lock, and the rule that the default branch lands
only through a PR ([warrants.md](../../docs/warrants.md)).

### The deferred-dispatch pass over the city store

Searched for: Gas City pouring a formula on a city-store bead once its wait
clears. The warrant "Deferred dispatch residual" in
[warrants.md](../../docs/warrants.md) records that nothing in Gas City pours on a
ready bead in any store. The city's pass is that pass registered at city scope,
and its unit names the city order in the warrant's Covers line.

### The live city root's fast-forward

Searched for: Gas City bringing a checkout up to its remote, the city root's or
a rig's. A search of `cmd/gc` and `internal/` for a fetch, a pull or a
fast-forward of a checkout finds only the pack cache's: `gc pack fetch`
(`cmd/gc/cmd_pack.go`) and the pack release cache
(`cmd/gc/cmd_pack_release.go`). What Gas City does give is the reload once the
root's config files change (`WatchTargets`). So the root's fast-forward is the
pack's checkout reconcile, given the city root as one more checkout, and the
reload is Gas City's.

### The run a merged town change needs

Searched for: a Gas City or bd primitive that asks a person to act once a
merged change is live. Of bd's gate kinds, the human gate is the one that asks a
person, and it asks from the moment it is filed. The others resolve by
themselves and ask no one: `timer`, `gh:run`, `gh:pr` and `bead` (the help of
`bd gate` in `cmd/bd/gate.go`, `steveyegge/beads` v1.5.1, the version upstream
b463ed37e5 requires). A `gh:pr` gate can wait for a PR's merge, but no person is
asked when it resolves. A human gate filed on the town bead before its PR merges
would hold that PR, since the pack's review admission and its merge each wait
on the bead's own human gates, and none of the gate kinds waits for the live
city root to hold a commit. So the town bead records the run its change needs,
and the landing order files the human gate from that record once the live city
root holds the PR's merge.

## The route reminder's reach for mail

This is the one Gas City behavior the design changes. The change is made at the
source, in the fork's own patch, and the pack accommodates nothing.

### The behavior

Gas City's route reminder is core's `nudge-on-route` order. Upstream's script
nudges a bead's `gc.routed_to` target and reads no assignee
(`internal/bootstrap/packs/core/assets/scripts/nudge-on-route.sh` at upstream
b463ed37e5), and its order runs on `bead.updated`
(`internal/bootstrap/packs/core/orders/nudge-on-route.toml`). A mail is a bead
of type `message` created with its recipient as assignee and no route, so
upstream never nudges for one.

The fork's patch, PR 311 on the gascity fork, which the operator approved with
"I'll accept, approving" in conversation gc-woukr6 on 2026-12-21 (the gascity
bead gc-pn2gms records it), counts "a bead's assignee or metadata.gc.routed_to
coming to name a target it named neither of before", and its order runs on
`bead.created,bead.updated` (the same files at fork main bfa3e9c20c). It reads
no bead type, so each mail counts as a hand-off to its addressee.

### The reason it gives

Upstream's script gives its reason in its header: without its nudge, "a bead
whose metadata.gc.routed_to is newly set or changed sits unclaimed against any
worker that is not currently in an active turn cycle", because `gc sling` does
not nudge a warm idle worker (Gas City issue 1129, closed by design). The
reason is about work to claim. The fork's patch keeps it, widens a hand-off to
an assignee, and adds a skip for "a target that wrote the event handing the
bead to it", which its description gives as "because that session already
knows". For mail, Gas City's own answer is the sender's: `gc
mail send --notify` asks for the recipient's turn, one message at a time
(`newMailSendCmd` in `cmd/gc/cmd_mail.go`).

### The measurement

Counted on 2026-12-30 from the city store's beads of type `message` created
since the reminder came back on here at about 2026-12-28T04:30Z, and from gc's
event log:

- 188 mails were created from 2026-12-28T04:48:27Z to 2026-12-30T23:11:52Z.
- 173 of them were the context-cycle mail gc writes for a session to itself,
  each labelled `gc:auto-handoff`, titled "context cycle", and addressed to its
  own sender by session id or alias.
- The other 15 went to people (7), to witnesses (7) and to the mechanik (1).
- Every context-cycle mail created in the three hours to 2026-12-30T23:29Z, 19
  of them, arrived as a `bead.created` event whose actor is `cache-reconcile`,
  not the session. The patch's skip compares the target with the event's actor,
  so it never sees one of these as the session's own.
- Two nudges are on record: the mechanik was nudged at 2026-12-28T11:05:56Z, 30
  seconds after a mail sent to it without `--notify` (pattern tk-b237zdv), and
  this design's own session was nudged for its own context-cycle mail of
  2026-12-30T22:56:00Z, which had no body.

So the reason does not hold for mail here. A mail is no work to claim, a
session already knows the mail it writes to itself, and the sender of any other
mail asks for the recipient's turn with `--notify` when it needs one.

### The fix at the source

The fork's reminder skips a bead of type `message` where it reads each bead's
events. Its size is a few lines in `nudge-on-route.sh` and one case in the
script's test (`internal/bootstrap/packs/core/nudge_on_route_script_test.go`):
a mail created assigned to a session draws no nudge, and a bead handed to a
session still draws one. It restores upstream's behavior for mail, so it
undoes no upstream choice. gc-uk39mn in the gascity store carries it, filed
deferred until the operator approves this design's call 5. Upstream's issue
1966 is still open, and its maintainers' design decision there, of 2026-06-28,
has coordinator sessions wake on mail with a debounce. That is the reconciler
waking a session, which no release builds yet, and not the route reminder's
nudge, so the fix does not undo it. Whether the fork's choice is offered there
is the operator's send.
