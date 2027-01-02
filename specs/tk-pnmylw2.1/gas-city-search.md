---
name: Gas City search for the town worker pool, its landing and the route reminder's reach
description: The search behind each piece of surface the town worker pool's units add (tk-pnmylw2.1, design.md beside this file), from the pool and its formula to the question that holds a finished change for the operator's yes and the town landing in the live city root, and the record for the one Gas City behavior that design changes, the route reminder's nudge for mail, with the reason Gas City gives, the measurement and the fix at the source. Read it when you build one of those units, or review a change that adds city-scoped surface or lands a change in a city's live root. It cites Gas City at gastownhall/gascity upstream main b463ed37e5, Gas Town at gastownhall/gascity-packs main d2eca32560b1, and the route reminder at the gascity rig's fork main bfa3e9c20c.
---

# Gas City search: the town worker pool, its landing and the route reminder's reach

Gas City is cited by symbol at `gastownhall/gascity` upstream main b463ed37e5
(2026-12-30), and Gas Town at `gastownhall/gascity-packs` main d2eca32560b1
(2026-12-23). The route reminder this city runs is the gascity rig's fork, cited
at its main bfa3e9c20c (2026-12-29). A fork is not evidence of what Gas City
ships, so the fork is cited only for the behavior this city runs.

## What Gas City gives the city

- **City-scoped agents that serve any store.** An agent's `scope` is `city` or
  `rig` (`Agent.Scope` in `internal/config/config.go`), and a city-scoped agent
  may discover and serve work in any store (`AgentIsCrossStoreEligible` in
  `internal/agentutil/resolve.go`). A route to one passes the route guard for a
  bead in any store (`AgentReachesWorkflowStore` there). Its qualified name
  carries no rig (`QualifiedName` in `internal/config/config.go`).
- **The store a bead's work is filed in.** A sling opens the store the bead's
  prefix names (`resolveSlingStoreRoot` in `cmd/gc/cmd_sling.go`).
- **A pour's base branch.** A sling sets a pour's `base_branch` only for a
  formula named `mol-polecat-*` or `mol-scoped-work` (`SlingFormulaUsesBaseBranch`
  in `internal/sling/sling.go`). It takes the bead's `target`, else the default
  branch of the rig the bead's store or the agent belongs to, else the default
  branch of the city root's repository (`SlingFormulaTargetBranch` and
  `SlingFormulaRepoDir` there), and a `--var base_branch` given to the sling
  wins over it (`BuildSlingFormulaVars` there). Core's `mol-polecat-base`
  defaults it to `main`, and its `preflight-tests` and `self-review` read
  `origin/{{base_branch}}`
  (`internal/bootstrap/packs/core/formulas/mol-polecat-base.toml`).
- **Core's direct-commit formula.** `mol-polecat-commit` extends
  `mol-polecat-base` and is "Designed for small installations where merge review
  is unnecessary". Its `workspace-setup` cuts a tree with `git worktree add
  "$GC_DIR/worktrees/$WORK_BEAD_ID" --detach origin/{{base_branch}}` in the
  agent's home, and its `commit-and-push` pushes the tree's `HEAD` to
  `origin/{{base_branch}}`, removes the tree and closes the bead
  (`internal/bootstrap/packs/core/formulas/mol-polecat-commit.toml`).
- **One live run of a formula on a bead.** A sling refuses a second live run of
  the same formula on a bead (`checkLegacySourceWorkflowConflict` in
  `internal/sling/sling_core.go`).
- **The city from the environment first.** gc resolves the city from
  `GC_CITY`, `GC_CITY_PATH` and `GC_CITY_ROOT` before it walks up from the
  working directory (`resolveExplicitCityPathEnv` in `cmd/gc/city_context.go`).
- **A reload when the config changes, and a check that it loads.** The
  controller watches the city's config files and reloads on a change
  (`WatchTargets` in `internal/config/revision.go`), and keeps its old config
  when the reload fails ("keeping old config", in `cmd/gc/city_runtime.go`).
  `gc config show --validate` checks that a city's config loads and exits 0 or 1
  (`cmd/gc/cmd_config.go`).
- **A store's identity, tracked in git.** `.beads/identity.toml` is a scope's
  project id (`ProjectIdentityPath` and `ReadProjectIdentity` in
  `internal/beads/contract/identity.go`), the city root's `.gitignore` keeps it
  tracked (`cityGitignoreEntries` in `cmd/gc/gitignore.go`), and gc refuses to
  overwrite one with another id (`writeProjectIdentityIfNeeded` in
  `cmd/gc/dolt_project_id.go`).
- **City pools.** Gas Town's dog is city-scoped (`scope = "city"`,
  `wake_mode = "fresh"`, `min_active_sessions = 0`, in
  `gastown/agents/dog/agent.toml`), and it executes "infrastructure maintenance
  formulas" (`gastown/agents/dog/prompt.template.md`). The bd pack's dog, which
  this city runs, is city-scoped with at most two sessions
  (`examples/bd/dolt/agents/dog/agent.toml`), and "Your work is limited to Dolt
  operational formulas assigned to this session or routed to the Dolt dog pool"
  (`examples/bd/dolt/agents/dog/prompt.template.md`). The bd pack's
  stale-database order sends its formula to that pool every four hours
  (`examples/bd/dolt/orders/mol-dog-stale-db.toml`).
- **No refresh of a checkout.** A search of `cmd/gc` and `internal/` for a
  fetch, a pull or a fast-forward of a checkout finds only the pack cache's:
  `gc pack fetch` (`cmd/gc/cmd_pack.go`) and the pack release cache
  (`cmd/gc/cmd_pack_release.go`).

## Each piece of surface

### The town pool

Searched for: an agent that builds a change to the city's own repository. Gas
City's city-scoped workers are the dogs. Gas Town's runs maintenance formulas on
the host, and the Dolt dog's prompt, which Gas City writes, limits it to Dolt
formulas, while its two slots serve the stale-database order. Neither builds a
repository change. Gas Town's polecat and refinery are rig-scoped. So the pool
is a Gas City agent declared at city scope in the dogs' shape, running the
pack's town formula, and Gas City needs no change for it.

What Gas City leaves to the pack: a city-scoped agent gets no formula vars.
`FormulaVars` is a field of a rig (`Rig.FormulaVars` in
`internal/config/config.go`), and a sling folds a rig's `formula_vars` into a
pour only for an agent that has a rig (`mergeRigFormulaVars` in
`internal/sling/sling.go`). The design declares no check command for the town
and gives the town's gates in the pool's prompt, which is the formula's own
course when every command is empty. So nothing is built around the gap, and no
fix is owed for it.

### The town formula

Searched for: a core formula that builds a change and lands it on the default
branch with no refinery. Core's `mol-polecat-commit` has that shape, and the
town formula extends `mol-polecat-base` as it does and takes the base's steps
as core ships them. Two of its steps do not fit a town change:

- Its tree is cut from `origin/{{base_branch}}`, and the town's changes land in
  the live root, so the town tree is cut at the root's HEAD (below). The base's
  `preflight-tests` and `self-review` read `origin/{{base_branch}}` as well,
  which in a town tree must be the town repo's default branch. A formula named
  otherwise would get `main` whatever that branch is, so the town formula takes
  the `mol-polecat-` prefix, as `mol-polecat-town`, and a sling then gives a
  city-store bead the town repo's default branch, as above. For a bead in a
  rig's store the sling takes the rig's default branch, as it must for the rig's
  own work, so the town tree refuses a pour whose `base_branch` is not the town
  repo's default branch and names the `--var` that carries it.
- Its `commit-and-push` pushes to the origin and closes the bead with no
  person's yes, and nothing in Gas City then moves the live root to the pushed
  commit (No refresh of a checkout, above), so the running city would lag its
  origin. The town formula replaces that step with the town question (below),
  and the landing the operator's yes starts runs on a one-step formula of the
  pool's, `mol-town-land`.

### The town tree

Searched for: a per-bead tree Gas City cuts for a city-scoped pour. Gas City
makes an agent's home from its `work_dir` and `pre_start` (`Agent.WorkDir` and
`Agent.PreStart` in `internal/config/config.go`), and its per-bead tree,
`gc worktree ensure`, refuses a path inside any registered worktree of the
repository (`rejectRegisteredWorktreeAncestor` in
`internal/worktree/worktree.go`). The city root is the town repo's main
worktree, so every path under it, the agents' homes included, is refused. Core's
direct-commit formula cuts its tree with `git worktree add` in the agent's home.
So the town tree is that `git worktree add`, at the same place, from the live
root's HEAD, in gctk as the tree step's verb, and it overrides core's
placeholder `workspace-setup` as the pack's work formula overrides it (the
warrant "The work formula's overrides" in [warrants.md](../../docs/warrants.md)).

### The town question

Searched for: a Gas City or bd primitive that holds a finished change for a
person's yes before it lands. Gas City's answer for a change that waits on
review is a pull request and a refinery, core's `mol-polecat-work` and Gas
Town's refinery, which the operator ruled out for town changes on 2026-12-31 and
kept out on 2027-01-01. Core's direct-commit formula lands with no yes
(`commit-and-push`, above). bd's human gate asks a person and holds the bead it
blocks until they answer it (the help of `bd gate` in `cmd/bd/gate.go`,
`steveyegge/beads` v1.5.1, the version upstream b463ed37e5 requires). So the
question composes what each gives:

- git's own commit and branch push, which keep the finished change off the
  default branch and readable on the origin;
- bd's human gate on the build's bead, which is the question and holds the bead;
- the pack's arm (`gctk bead arm`) and its deferred-dispatch pass (below),
  which pour `mol-town-land` behind the question once anything answers it, so
  no answer leaves the build with nothing to carry it on;
- the pack's recommendation and Accept (`gctk bead recommend` and
  `gctk bead accept`), whose answer act answers the question on the operator's
  yes and records the acceptance the landing reads, so only that yes lands the
  change and no agent decides that it lands.

It is a pack noun, and its warrant lands in
[warrants.md](../../docs/warrants.md) with unit 2. No formula in Gas City lands
a held change on a person's yes, so `mol-town-land` is the pack's own, one step
that runs the town landing.

### The town landing

Searched for: a Gas City or bd primitive that lands a commit in a city's live
checkout and pushes it. Gas City has none. Core's direct-commit formula pushes
to the origin and leaves the checkout, and nothing in Gas City refreshes a
checkout. What Gas City gives is the reload once the root's config changes, and
the check that a config loads. So the landing is a pack noun that composes:

- git's own moves, `git merge --ff-only --no-overwrite-ignore` and
  `git reset --keep`, which refuse rather than overwrite a change in the root;
- git's `cherry-pick` and `patch-id --stable`, which replay the commit the
  question showed on a root that has moved since and tell whether the replay's
  patch is the one shown;
- Gas City's `gc config show --validate`, on a copy of the city built as the
  pack's checkout reconcile builds one for a rig's incoming tree
  (`assets/scripts/reconcile-rig-checkouts.sh`). The check comes before the root
  moves, because the controller keeps its old config when a reload fails, while
  a command that loads the city's config from the root meets the file that does
  not load;
- bd's close of the bead, once the root and the origin hold the commit, as core's
  direct-commit formula closes its bead after its push.

Its warrant lands in [warrants.md](../../docs/warrants.md) with unit 1. Its exit
is Gas City landing a commit in a city's live root for its direct-commit
formula, which is the operator's send upstream.

### The run a town change needs

Searched for: a Gas City or bd primitive that has a person make a run once a
change is live. Of bd's gate kinds, the human gate is the one that asks a
person. The others resolve by themselves and ask no one: `timer`, `gh:run`,
`gh:pr` and `bead` (the help of `bd gate`, above). A setup step asks before each
disruptive act on a TTY and skips it in a headless run (the town repo's
`setup/README.md`), so the run needs a terminal the operator answers at, and the
search found no primitive of Gas City's or bd's that hands a person a command to
run there. So the question of a change with a run is the human gate assigned to
the operator, as the waits skill assigns an action only a named person can
perform, and the act it asks for is one command, the town landing, which makes
the run once it has landed the change. bd keeps no field for a command a person
must run, and Gas City reads none, so the run's command is a metadata key of
the pack's on the town bead, which only the question and the landing read. bd
closes no bead when its gate is answered, so the landing closes the bead once
the run exits 0.

### A city-scoped pool as a route

Searched for: how Gas City routes to a city-scoped pool. A sling routes to it by
its qualified name, which carries no rig, and the route guard lets a route to a
city-scoped target through for a bead in any store (above). The pack's
placement, wait and first-reaction verbs refuse a route with no rig in it,
because a rig pool's queue is matched by its exact `<rig>/<pool>` name. So the
verbs learn a city-scoped pool's name, and Gas City needs no change.

### The store of town work

Searched for: a store of its own for the town repo. A scope's store is named by
its tracked identity file, and the town repo tracks the city store's. A clone of
the town repo registered as a rig checks out that file, and gc refuses to
overwrite it with another id. So the town repo's store is the city store, and
nothing is added. A town build filed in a rig's store is served where it stands,
since the town pool is city-scoped.

### The deferred-dispatch pass over the city store

Searched for: Gas City pouring a formula on a city-store bead once its wait
clears. The warrant "Deferred dispatch residual" in
[warrants.md](../../docs/warrants.md) records that nothing in Gas City pours on a
ready bead in any store. The city's pass is that pass registered at city scope,
which tk-as1yzal builds on main.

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
