---
name: Warrants
description: The warrants in force. Each records something the pack keeps because Gas City does not ship the primitive it stands in for, with the upstream evidence, when that was last verified, the trigger that retires it, and the paths and keys it covers. Read it before adding a pack noun, and whenever a change touches a path an entry covers.
---

# Warrants

A pack noun needs a warrant ([foundation.md](foundation.md#boundaries)): a dated
record that names the Gas City primitive it stands in for and the trigger that
retires it. Other pack surface that stands in for a missing primitive, such as
a scheduled job doing what platform maintenance would, rests on the same dated
claim and is recorded the same way. This page holds every warrant in force.

## Scope

**Mandate.** The warrants in force: each claim that Gas City cannot express
something the pack needs, the pack surface the claim justifies, the upstream
evidence for it and when that was last verified, and the trigger that retires
it.

**Boundaries.** The rule and the tests that decide what needs a warrant are
[foundation.md](foundation.md#boundaries), and the arch check holds a change to
them ([review-arch.md](review-arch.md)). A pack noun missing from this page has
no warrant.

## An entry

- **Covers.** The paths and keys the warrant justifies.
  `tools/warrants-touched.sh` builds the list of warrants a branch touches from
  this line, and reads these forms:
  - A path in backticks from the top of the repository, or a link to a page in
    `docs/`. A change to the file, or to anything under a directory, touches the
    warrant.
  - A name in backticks followed by `key`, `keys`, `name`, `names` or `file`,
    and each name listed before it. A changed line that names it whole touches
    the warrant, in any file other than a markdown file, a test or `specs/`.
  - The `x` block of a path, a `# >>> x` fence in that file, or the `[x]` table
    of a TOML file. A change inside it touches the warrant, and a change
    elsewhere in the file does not.

  A file named for another part of it, such as a verb or a function, is listed
  on any change to it, and is touched only when the change reaches that part.
  The list prints the Covers line, so the author can read which part it names.
- **Stands in for.** The primitive Gas City does not ship.
- **Evidence.** Where upstream shows the primitive missing: a page of Gas City's
  or bd's documentation, or a symbol and file at a named upstream commit. Never
  one of this pack's pages in `docs/gascity/`, and never a fork.
- **Verified.** The date of the last verification and the upstream commits it
  read.
- **Retires when.** The trigger, and the upstream item it waits on: an issue, a
  pull request, or a page or symbol at a named commit. The line says whether
  upstream ships the item, is building it in an open pull request or has only
  proposed it, and whose word stands behind it, such as a maintainer's ruling,
  a maintainer's pull request or a proposal no maintainer has answered. When
  upstream has no such item, the line says so. A part of the trigger that only
  the pack's own work fires names that work instead. When the trigger fires,
  moving the pack onto the primitive is scheduled work.

## Keeping it true

- A change that adds a pack noun adds its entry.
- A change that touches a covered path re-verifies the entry against Gas City's
  current upstream documentation and updates Verified. When the trigger has
  fired, the change files the move onto the primitive instead of building
  further on the noun. `tools/lint.sh` prints the list at the polecat's
  self-review, with each entry's Verified date and whether the branch has
  updated it, and `tools/warrants-touched.sh --base origin/<base>` prints it at
  any time. The list judges nothing, and the arch check judges the
  re-verification.
- A change that retires a noun removes its entry.

## The work formula's overrides

- **Covers.** `formulas/mol-polecat-work.toml`, `assets/scripts/work-gate.sh`,
  `assets/scripts/work-setup.sh`, `assets/scripts/work-enter.sh`,
  `assets/scripts/rig-checks.sh`, `assets/scripts/work-submit.sh`,
  `assets/scripts/work-lib.sh`, `assets/scripts/decline.sh`.
- **Stands in for.** Steps of core's polecat base and Gas Town's polecat formula
  that would do what the pack needs. The formula overrides five steps and inherits
  `implement`. Each override differs for a reason of its own:
  - `load-context` refuses a bead that is finished, parked, held by a wait as
    `gctk bead holds` answers, or in another live run, and ends the run by
    cancelling it with what releases the work on the work bead. Upstream's has no
    such gate. `gc sling` keeps one live run of a formula on a bead, and the gate
    reads the same record for what gets past it, a forced relaunch, so it adds no
    key and writes nothing to let a run through. The step carries the
    `work_gate` mark, which `lifecycle/lifecycle.toml` defines.
  - `workspace-setup` cuts the tree at `.gc/worktrees/<rig>/<bead>`, beside the
    agents' homes, where Gas City's claim cuts a bead's tree. Core's variants cut
    it in the agent's home, and Gas Town's under
    `.gc/worktrees/<rig>/artifacts/worktrees/`. The claim's own tree is the
    claimed bead's, and this formula's claims take its steps, which share one
    tree. A run's steps are claimed by
    different sessions, so the tree outlives the session that cuts it, and Gas
    City can remove a closed pool session's home with everything under it. The tree
    is recorded as `work_dir`, which Gas City's closed-bead reaper reads, where
    Gas Town's records `artifact_dir`, which no Gas City reader reads. It waits
    behind a sibling: when another bead on the branch is in flight in the tree
    that holds it, the work waits on that bead through a blocks edge and a
    re-sling armed for when it closes.
  - `preflight-tests` runs the checks through `gctk rig`, so every polecat starting
    from one base shares one recorded run, keys a tracker on a stamp, and has the
    tracker it files sent to the rig's polecat pool. Core's runs each command raw
    per polecat, matches trackers by title and routes the one it files nowhere.
  - `self-review` is a bounded check loop over those records, whose last attempt
    asks a person through a human gate when a check is still red, where Gas
    Town's is one inline step.
  - `submit-and-exit` holds the anchor and the store-only exit, which are nouns of
    the merge and work subsystems. Once the handoff is
    written it removes the run's worktree with its local branch, as core's own
    variants remove theirs. Gas Town's detaches the tree and deletes the branch, so
    once a squash merge deletes origin's branch the tree sits on commits no ref
    reaches, and the controller's reaper never removes it.
- **Evidence.** In `gastownhall/gascity`:
  - `internal/bootstrap/packs/core/formulas/mol-polecat-base.toml`: its
    `load-context` has no duplicate-dispatch gate, its `preflight-tests` runs
    `{{test_command}}` raw and files its tracker with a `gc bd create` that
    routes it nowhere, and its `workspace-setup` is a placeholder each
    variant overrides with a tree of its own. `mol-polecat-commit.toml` and
    `mol-scoped-work.toml` cut theirs with `git worktree add` at
    `$GC_DIR/worktrees/<bead>`, in the agent's home, and remove them with
    `git worktree remove` once the work is pushed. #9483, a maintainer's open
    pull request, extends the closed-bead reaper to trees under
    `<rig>/worktrees/` and "ships with the companion formula migration to
    `gc worktree ensure` / `gc worktree cleanup`".
  - `cmd/gc/session_worktree_prune.go`, `pruneAgentHomeWorktreeIfSafe`: once a
    pool session's bead closes, it removes the session's home with
    `WorktreeRemove(workerDir, true)`, a forced removal, after gates that read the
    home itself, its uncommitted work and its unpushed commits, so a tree nested
    in the home goes with it. `auto_prune_worker_dir` turns it off, and it is on
    when unset.
  - `cmd/gc/cmd_hook_worktree.go`: `gc hook --claim --worktree` cuts the claimed
    bead's tree at `<city>/.gc/worktrees/<rig>/<bead>` through
    `gc worktree ensure` ([gc hook](https://docs.gascity.com/reference/cli#gc-hook)).
    The search is
    [specs/tk-1nio71o/gas-city-search.md](../specs/tk-1nio71o/gas-city-search.md).
  - `cmd/gc/bead_worktree_reaper.go`, `scanBorrowVetoReferences`: the reaper keeps
    a tree that a bead outside the terminal states names in `gc.work_dir` or
    `work_dir`.
  - `internal/worktree/worktree.go`, the owner `gc worktree` runs: `Cleanup`
    removes a tree only when its HEAD is merged into the base given, and
    `verifyProvenance` requires that base to be the one the tree was made from, so
    `gc worktree cleanup` cannot remove a tree at the handoff, before the merge.
    `rejectRegisteredWorktreeAncestor` refuses a path inside a registered worktree,
    so `gc worktree ensure` cannot make a tree inside an agent's home. The search
    is [specs/tk-1tfzr71.43/gas-city-search.md](../specs/tk-1tfzr71.43/gas-city-search.md).
  - `internal/formula/parser.go`, `mergeSteps`: a child step replaces its parent's
    whole. The only metadata an inherited step gains without an override is
    what a formula-level `[[scope]]` declaration stamps, its scope keys and
    `gc.on_fail` (`applyScopeDecls` in `internal/formula/scope_decl.go`, and
    section 3.5 of `docs/reference/specs/formula-spec-v2.md`), so a step that
    needs `gc.continuation_group` must be overridden. The base declares none.
  - `internal/sling/sling_core.go`, `checkLegacySourceWorkflowConflict`, and
    `internal/sling/sling_attachment.go`, `liveConvoyTrackedWorkflowRoots`: a second
    live root of one formula on one bead is refused, unless `--force` skips the
    lookup, under the lock `withGraphV2SourceWorkflowLock` takes.
  - `gc worktree` binds a tree to one bead, with that bead's uniquely named
    branch checked out
    ([gc worktree](https://docs.gascity.com/reference/cli#gc-worktree)), and
    `Ensure` in `internal/worktree/worktree.go` adds the tree with git and rolls
    back when git refuses it. Nothing waits for another bead's tree that holds
    the branch, or settles which bead's run owns it. The open design inventory
    #5188 lists ownership and affinity, a task bound to one canonical worktree,
    among the guarantees worktree enforcement gives, and asks how a setup
    prevents task and branch ownership races, and #6442 proposes keying a
    session's worktree to its bound work bead through native provisioning and
    reaping.
  In `gastownhall/gascity-packs`, `gastown/formulas/mol-polecat-work.toml` overrides
  `workspace-setup`, `self-review` and `submit-and-exit`, cuts its tree at
  `.gc/worktrees/<rig>/artifacts/worktrees/<bead>` and records it as
  `artifact_dir`, and at the handoff detaches the tree and deletes its branch.
- **Verified.** 2026-12-31, at `gastownhall/gascity` main fcd6c055e8f4, with
  #5188, #6344, #6442, #9483, #9630 and #9778 open, and
  `gastownhall/gascity-packs` main d2eca32560b1.
- **Retires when.** A step at a time.
  - `load-context` retires once core's gate refuses finished, parked and held
    work and ends a run by cancelling it. Upstream is building parts of the
    refusal and nothing of the cancel. gastownhall/gascity#6344, a
    contributor's open pull request that no maintainer has reviewed, has core's
    `load-context` refuse finished work. #9778 and #9630, which upstream's
    factory opened and which each wait on a maintainer's approval, keep a
    formula launch from pouring onto held work.
  - `workspace-setup` retires in two parts:
    - Its cut of the tree retires once the work formulas Gas City ships, core's
      `mol-polecat-commit` and `mol-scoped-work`, make and remove their trees
      through `gc worktree`. The formula then does the same.
      gastownhall/gascity#9483, a maintainer's open pull request that no one
      has reviewed, says it ships with that migration, and no pull request
      upstream makes the migration.
    - Its sibling wait retires once both of these hold:
      - Gas City binds a piece of work to one worktree
        (gastownhall/gascity#5188, and the per-bead worktrees #6442 proposes).
      - Gas City settles which run owns the work's branch
        (gastownhall/gascity#5188).

      Issues #5188 and #6442 are contributors' proposals that no maintainer has
      answered.
  - `preflight-tests` and `self-review` retire once Gas City ships a record of a
    check per commit. Upstream has no item for it.
  - `submit-and-exit` retires once the merge and work nouns it holds retire,
    which is the pack's own work.

## Dolt reclaim

- **Covers.** `assets/scripts/dolt-reclaim.sh`, `orders/dolt-reclaim.toml`,
  [dolt-reclaim.md](dolt-reclaim.md).
- **Stands in for.** A scheduled garbage collection of a managed Dolt store that
  grows on disk below the compaction threshold, which the supervisor's store
  maintenance (`[maintenance.dolt]`) would run as `CALL DOLT_GC()`.
- **Evidence.** In `gastownhall/gascity`:
  - The supervisor runs store maintenance in observe-only mode. The Dolt
    operations connection and the backup runner are not wired, so neither the
    pre-GC snapshot nor `DOLT_GC` runs
    (`engdocs/contributors/dolt-maintenance.md`).
  - Scheduled `gc dolt compact` skips a store below the commit-count threshold
    (`docs/runbooks/dolt-compact.md`). A store stranded below it is reclaimed
    only by an operator, either with `gc dolt compact --gc-only --only-db`
    against the live server, which skips a store any session is connected to,
    or with the offline `dolt gc` procedure, which stops the city first
    (`docs/troubleshooting/dolt-bloat-recovery.md`).
- **Verified.** 2026-12-31, at `gastownhall/gascity` main fcd6c055e8f4.
- **Retires when.** The supervisor wires `DOLT_GC`, and the maintenance doc
  drops its observe-only note. Upstream has proposed it only on that page,
  which says "Production wiring of the snapshot and GC factories will land in a
  follow-up" (`engdocs/contributors/dolt-maintenance.md`). A maintainer
  reported that the docs said the supervisor runs `CALL DOLT_GC`, which
  production does not wire (gastownhall/gascity#7995), and the report closed
  with a fix to the docs (#8440). No issue or pull request wires the
  factories.

## Suspended store backup

- **Covers.** `assets/scripts/suspended-store-backup.sh`,
  `orders/suspended-store-backup.toml`.
- **Stands in for.** A scheduled backup of a suspended rig's store that inherits
  the city's endpoint, which Gas City's `mol-dog-backup` order would run if its
  rig filter read the endpoint origin as well as the suspension.
- **Evidence.** In `gastownhall/gascity`:
  - `mol-dog-backup.sh` in the dolt pack it bundles
    (`examples/bd/dolt/assets/scripts/`) backs up a suspended rig once, when the
    rig's last sync predates its suspension and its store is not a proxied
    server (`suspended_backup_needs_sync`), and leaves it cold after that. It
    reads no endpoint origin, so a write that reaches a suspended rig after that
    sync is never backed up. Gas City 1.6.0 states the rule: "gc's background
    work no longer starts reads or writes against the bead store of a suspended
    rig, or of any scope of a suspended city, apart from one catch-up backup of
    a non-proxied rig suspended after its last backup" (`CHANGELOG.md`). The
    script's comment gives its reason, that a bd call would restart the rig's
    retired proxy. An `inherited_city` rig has no rig-local Dolt
    (`docs/runbooks/managed-city-endpoints.md`), and the design page says a rig
    sharing the city's proxy root is not stopped on its own and that deliberate
    touches still reach a suspended rig
    (`engdocs/design/beads-proxied-local-default.md`, "Suspension is quiescence").
  - Nothing changes that filter from outside the script. `GC_BACKUP_DATABASES`
    narrows among the scopes the order already chose. An `OrderOverride` sets an
    order's scheduling fields and exec env, not its exec
    (`docs/reference/config.md`). A city's local order of the same name replaces
    the pack's entirely (`docs/tutorials/07-orders.md`, "Order layering"), which
    would carry a copy of the whole backup.
  - A rig-scoped order cannot do it, because the controller skips an order that
    targets a suspended rig (`orderRigSuspended` in `cmd/gc/order_dispatch.go`).
  - `gc dolt sync` pushes committed branches to a database's remotes, not to its
    backup (the dolt pack's `commands/sync/run.sh`). The supervisor's store
    maintenance snapshots only the city's store, and its backup runner is not
    wired (`engdocs/contributors/dolt-maintenance.md`).
  - gastownhall/gascity#8642 added that one catch-up for the writes a rig takes
    before its suspension, and no issue or pull request covers the writes after
    it. No pack in `gastownhall/gascity-packs` runs a backup of its own: its one
    mention of `mol-dog-backup` is Gas Town's patrol reporting that the order
    may have failed.
  - No command gives a read of a rig's endpoint origin. `gc rig list --json` and
    `gc rig status --json` leave it out (`RigListItem` in `cmd/gc/cmd_rig.go`,
    `RigStatusRig` in `cmd/gc/cmd_status.go`). A writer's dry run prints it only
    as preview text: `gc rig set-endpoint --dry-run`, whose `--json` form has no
    field for it (`printRigEndpointDryRun` in `cmd/gc/cmd_rig_endpoint.go`,
    `rigEndpointJSON` in `cmd/gc/management_json.go`), and the `use-managed` and
    `use-external` verbs of `gc beads city` (`printCityEndpointDryRun` in
    `cmd/gc/cmd_beads_city.go`). A doctor warning about a split store names it in
    passing (`activeBDStore` in `internal/doctor/checks.go`). So the script
    carries a copy of `beads_config_value` from the bd pack
    (`examples/bd/assets/scripts/gc-beads-bd.sh`). The dolt pack and
    `schemas/wisps-composite-index/common.sh` carry the same function because
    they ship independently, and a test holds the copies equal
    (`cmd/gc/gc_beads_bd_config_value_test.go`). That test does not reach this
    copy.

  In `gastownhall/beads`, auto-backup stays off on a shared server, and its
  documentation says to run `bd backup` explicitly there
  (`docs/cli-reference/backup.md`), which this pass does. Only `bd backup sync`
  writes `.beads/dolt-backup-state.json` (`updateDoltBackupState` in
  `cmd/bd/backup_dolt.go`), the file Gas City's `scanDoltBackupFreshness` and
  `BulkDeleteSafe` judge (`internal/doctor/checks_bd_backup_freshness.go`).
  `bd config get` reads a `gc.*` key from the store and not from the file
  (`IsYamlOnlyKey` in `internal/config/yaml_config.go`), so it cannot report the
  origin either.
- **Verified.** 2026-12-31, at `gastownhall/gascity` main fcd6c055e8f4,
  `gastownhall/gascity-packs` main d2eca32560b1 and `gastownhall/beads` main
  1be6f10b5bcd.
- **Retires when.** `mol-dog-backup` keeps backing up a suspended rig whose
  store inherits the city's endpoint while the store takes writes. Upstream has
  no item for it, and the rule Gas City 1.6.0 states leaves a suspended rig
  cold after its one catch-up.

## Priority following

- **Covers.** `assets/scripts/queue-priority.sh`, whose `move` is the
  operator's priority move, `assets/scripts/priority-lib.sh`,
  `orders/queue-priority.toml`, the `priority_shift` key, and
  [steering.md](steering.md#priority).
- **Stands in for.** A claim priority derived from the bead a bead follows, such
  as its epic.
- **Evidence.** Gas City offers ready work in canonical ready order: priority,
  then `created_at`, then id (`gc ready` in `docs/reference/cli.md`, and the
  routed-queue policy in `engdocs/architecture/dispatch.md`). The priority is
  the bead's own field (`readySortPriority` in `internal/beads/query.go`). bd's
  `ready` sorts by the bead's own priority by default (`--sort` in bd's
  `docs/cli-reference/ready.md`). No `--sort` choice of `gc ready`, or of bd's
  `ready`, `list`, `query` or `search`, orders by a parent's priority. Gas City
  and bd copy a priority from another bead only when they create a bead: a
  sling pours its workflow at the priority of the bead it is slung on
  (`BeadPriorityOverride` in `internal/sling/sling.go`), a cook attached to a
  bead makes its whole sub-workflow at that bead's priority and takes none of
  its own (`newFormulaCookCmd` in `cmd/gc/cmd_formula.go`, whose flags name no
  priority and whose graph.v2 arm instantiates at the attach bead's priority,
  as `Attach` in `internal/molecule/molecule.go` does for a v1 formula), a
  fragment a running workflow adds takes its root's (`InstantiateFragment` in
  `internal/molecule/molecule.go`), and `bd swarm` creates its molecule at its
  epic's priority (bd's `cmd/bd/swarm.go`). Nothing updates the copy when the
  source's priority changes. Neither one's documentation describes a priority
  that follows another bead's.
- **Verified.** 2026-12-31, at `gastownhall/gascity` main fcd6c055e8f4
  (`readySortPriority` in `internal/beads/query.go`, `BeadPriorityOverride` in
  `internal/sling/sling.go`, `Attach` and `InstantiateFragment` in
  `internal/molecule/molecule.go`, `newFormulaCookCmd` in
  `cmd/gc/cmd_formula.go`, and `gc ready`'s `--sort` in `cmd/gc/cmd_ready.go`,
  which takes oldest or newest), and at bd 1.4.2 and `gastownhall/beads` main
  1be6f10b5bcd (`BuildReadyWorkOrder` in `internal/storage/sqlbuild/ready.go`
  orders the priority policy by the bead's own priority, and `ready`'s `--sort`
  takes priority, hybrid or oldest).
- **Retires when.** Gas City or bd ships an inherited or derived claim priority,
  or a work query can order by a parent's priority. Upstream has no item for
  it.

## gh write containment

- **Covers.** `assets/scripts/gh-origin-guard.sh`,
  `assets/scripts/gh-origin-guard-codex.sh`, `overlays/gh-origin-guard/`,
  [gh-origin-guard.md](gh-origin-guard.md), and the guard's wiring, which
  carries the `gh-origin-guard` or `gh-origin-guard-codex` name: the overlay
  stanzas in pack.toml, the hook in the work-context, cycle-recycle and
  converse-compact overlays, and each Codex agent's `pre_start`.
- **Stands in for.** Scoping an agent's outbound writes to the repositories its
  rig owns.
- **Evidence.**
  - Gas City's trust model covers which commands run and which secrets reach
    them, and nothing in it scopes where an agent's `gh` writes go
    (`docs/reference/trust-boundaries.md`).
  - Its configuration gives an agent explicit `env`, which can carry a token,
    and no field of an agent or a rig limits where it writes (`Agent` and `Rig`
    in `docs/reference/config.md`). Its documentation describes no per-agent
    write scope.
  - In `gastownhall/gascity-packs`, the `github` pack's `comment-issue`,
    `push-branch` and `create-pr` commands write as a GitHub App installation,
    so GitHub holds those writes to the installation's repositories. It scopes
    no agent's own `gh`.
- **Verified.** 2026-12-31, at `gastownhall/gascity` main fcd6c055e8f4 and
  `gastownhall/gascity-packs` main d2eca32560b1. The config reference's
  `[github]` table declares pull-request monitors, whose `authors` allow-list
  scopes the pull requests a monitor acts on, and scopes no agent's writes.
  GitHub's *Managing your personal access tokens* page was read on 2026-11-20.
- **Retires when.** Gas City ships per-agent write scoping. A GitHub
  fine-grained token covers only part of the origin rule. GitHub refuses it a
  write outside its one owner's selected repositories, so a stranger's
  repository is held out on GitHub's side. It cannot reach a second owner's
  repositories, or one where its account is an outside collaborator, yet a
  rig's origin can sit under another owner's account and a city-scope agent
  owns every rig's origin. A token the rigs share also leaves each rig's agents
  free to write to the others' repositories, which the guard refuses. Upstream
  has no item for it.

## Accept's lock

- **Covers.** The acceptance lock of `gctk bead accept`,
  `services/gctk/recommendation/lock.go`: one `flock` file per bead,
  `accept-<bead>.lock`, under the city's `.gc/runtime/packs/gc-toolkit`, held
  from Accept's live read to its last write. A placement (`gctk bead place`)
  and a first reaction's exit (`gctk reaction dispose`) hold it the same way,
  through `LockBead`, and `gctk bead recommend` holds it from its read to its
  record.
- **Stands in for.** A launch that pours once per acceptance across a finished
  run: a `gc sling` that refuses a second root under a caller's key whatever
  the first root's status. For a placement and an exit, a lock a caller holds
  on a bead across the several writes of one decision, which keeps the two
  from both sending the bead on.
- **Evidence.** In `gastownhall/gascity`, a graph.v2 `gc sling <bead> --on
  <formula>` launches under a per-bead lock and refuses a second launch of the
  formula at the bead, exiting 3, only while a root an earlier launch poured is
  live (`withGraphV2SourceWorkflowLock` in `internal/sling/sling_core.go`, and
  `checkLegacySourceWorkflowConflict` there, which reads the live roots; the
  terminal-root skip of `liveConvoyTrackedWorkflowRoots` in
  `internal/sling/sling_attachment.go`). Once that root has closed, the next
  launch pours again. A launch of another formula beside a live root goes
  ahead, since that check's lookup of convoy-tracked roots is scoped to the
  formula launched (#5420), and a run of the city's gc in an isolated city
  showed it (tk-qy1fm8q's comment thread, 2026-12-18). No `gc sling` flag
  checks an earlier root by its title or by a key, and `--scope-kind` with
  `--scope-ref` names a logical workflow scope, not a caller's key
  (`cmd/gc/cmd_sling.go`). Gas City's per-bead lock, `sourceworkflow.WithLock`
  in `internal/sourceworkflow/sourceworkflow.go`, is taken inside one command,
  such as one launch, and released when it returns, so a placement's writes
  from its read to its hold's lift, and an exit's from its read to its last
  write, run outside it. Gas City keys a pour to an earlier one that has closed
  only inside a workflow. `molecule.Attach` returns the sub-DAG already poured
  under a caller's idempotency key on the same workflow root, closed or not,
  unless it failed (`findExistingAttach` in `internal/molecule/molecule.go`),
  and the control dispatcher keys its retries this way
  (`internal/dispatch/control.go`). A launch from a bead does not reach it.
  `gc formula cook --attach` pours a graph.v2 formula through
  `molecule.Instantiate` under the per-bead lock and reuses only a live
  workflow (`newFormulaCookCmd` in `cmd/gc/cmd_formula.go`), and the pack's
  formulas are all graph.v2.
- **Verified.** 2026-12-31, at `gastownhall/gascity` main fcd6c055e8f4.
- **Retires when.** A Gas City launch can refuse a second root under a caller's
  key whatever the first root's status, and a caller can hold a bead's lock
  across several writes. Upstream has no item for either.

## The land lock

- **Covers.** The land lock of `gctk refinery land`,
  `services/gctk/refinery/land.go`: one lock file per bead, `land-<bead>.lock`,
  under the city's `.gc/runtime/packs/gc-toolkit`, taken without waiting and
  held by the process that runs the bead's land, so a second land of the bead
  starts nothing.
- **Stands in for.** A lock a caller holds on a bead across one command, which
  refuses a second holder at once instead of waiting for the first.
- **Evidence.** In `gastownhall/gascity`, the per-bead lock
  `sourceworkflow.WithLock` in `internal/sourceworkflow/sourceworkflow.go`
  "Guarantees at-most-one concurrent graph-workflow launch or recovery per
  (scopeRef, sourceBeadID) across processes". gc takes it inside its own
  launches (`internal/sling/sling_core.go`, `cmd/gc/cmd_convoy_dispatch.go`,
  `cmd/gc/cmd_formula.go`), it waits for its holder, and no gc command runs a
  caller's command under it (`docs/reference/cli.md`). In
  `gastownhall/gascity-packs`, the gastown refinery's merge-push step lands
  inline and holds nothing for the bead
  (`gastown/formulas/mol-refinery-patrol.toml`, step `merge-push`). The search
  is [specs/tk-a8bm08l/gas-city-search.md](../specs/tk-a8bm08l/gas-city-search.md).
- **Verified.** 2026-12-31, at `gastownhall/gascity` main fcd6c055e8f4 and
  `gastownhall/gascity-packs` 66897e7132c9, the version that commit's `go.mod`
  pins.
- **Retires when.** A gc command can run a caller's command under a bead's
  lock and refuse a second holder at once, or no land outlives the tool call
  that starts it, so no session judges whether its land still runs. Upstream
  has no item for the first, and the second is the pack's own work.

## A merged PR's refused close

- **Covers.** The `pull_request_merged_close_refused` name, the exception the
  landing order records when bd refuses to close a bead whose merge it
  verified. Its writers: `Refuse` in `services/gctk/pr/record/record.go`, and
  `refused`, `refusedMessage` and `closeRefused` in
  `services/gctk/pr/landing.go`.
- **Stands in for.** An escalation, on the bead's own pending record, of a
  merge the reconcile verified but whose close the store refuses.
- **Evidence.**
  - In `gastownhall/gascity-packs`, Gas Town's reconcile writes `mr_merged` on
    the still-blocked bead, and when `bd_close` fails it prints "merge verified
    but bead close failed; pending marker retained for retry" and returns, so
    its next run tries the close again. Its record has no value for the case,
    and it escalates nothing (`gastown/commands/pr-merge-reconcile/run.sh`
    709-723). Its escalations elsewhere in that file are mail to the mayor
    (`mail_mayor` at 40, called at 302, 404, 423 and 699).
  - In `gastownhall/beads`, an update that would close a bead with an open
    child or a live direct blocker returns `CloseOpenChildrenError` or
    `ErrCloseBlocked` to its caller unless it forces the close policy
    (`issueops/issueops.go` 585-590). bd's human gate
    (`bd gate create --type human`, `cmd/bd/gate.go` 1952) is the primitive the
    exception's gate composes.
  - A search of `gastownhall/gascity` and `gastownhall/beads` for a refused
    close finds no record of one kept on the bead for a person. What it finds
    in Gas City handles a refusal inside the closes Gas City makes itself, such
    as the autoclose sweep's retry of a convoy, wisp or molecule autoclose
    (`cmd/gc/autoclose_sweep.go` 21-22).
- **Verified.** 2026-12-31, at `gastownhall/gascity-packs` main d2eca32560b1,
  `gastownhall/beads` main 1be6f10b5bcd and `gastownhall/gascity` main
  fcd6c055e8f4.
- **Retires when.** Gas Town's `pr-merge-reconcile` escalates a close it cannot
  make. The exception then moves onto what Gas Town records. Upstream has no
  item for it, and none of the open pull requests on that reconcile changes its
  failed close.

## Saved GitHub read

- **Covers.** The `pr_github_read` key, declared as `githubReadKey` in
  `services/gctk/pr/read.go`, in the four parts `SavedRead` declares in
  `services/gctk/pr/saved.go`. Its one writer is the one-PR update, `update`
  and `save` in `services/gctk/pr/refresh.go`, which `Poll` there runs for each
  PR whose cheap signs moved (`gctk pr poll`, from `orders/pr-poll.toml`),
  `Compare` runs for each PR whose full read differs from it (`gctk pr compare`,
  from `orders/pr-compare.toml`), and `Refresh` runs for one PR
  (`gctk pr refresh`). Its readers are `FromStore` in
  `services/gctk/pr/read.go`, which `prStatus` in
  `services/gctk/internal/cli/prstatus.go` calls for `gctk pr status`, and
  `PRAnswers` in `services/gctk/listing/pr.go` calls from `Read` in
  `services/gctk/standing/standing.go`, which the rig board's read and
  `gctk bead stands` ask, the landing order, which finds
  and does its work from it and the store (`plan`, `seenPR` and
  `decideAtHead` in `services/gctk/pr/landing.go`, through `Reconcile` for
  `gctk pr reconcile`, from `orders/pr-reconcile.toml`), decides a merge on
  what the one-PR update saves once it has re-read the PR in full
  (`rereadAndDecide` there, and `red` in `services/gctk/pr/redchecks.go` for
  an approved PR GitHub reads `BLOCKED`, each through `rereadThen` in
  `services/gctk/pr/landing.go` and `Reread` in `services/gctk/pr/refresh.go`),
  takes each post the conversation keeps untaken (`takePlans`,
  `untakenOn` and `take` in `services/gctk/pr/take.go`, which has the update
  read the conversation again through `RefreshConversation` in `refresh.go`),
  decides each owned PR's red checks and conflict from its checks, its merge
  state and its conversation (`redPlans`, `redOn` and `decideRed` in
  `services/gctk/pr/redchecks.go`), compares each owned PR's saved labels with
  the ones the store derives (`labelPlans` in `services/gctk/pr/labels.go`),
  and reads a PR's own status for a stay's gate (`decideGates` in
  `services/gctk/pr/gates.go`, through `PROwn` in
  `services/gctk/listing/pr.go`), and the PR watch itself, which compares a
  PR's signs with the ones each part keeps (`moved` in
  `services/gctk/pr/saved.go`), and the net's full read with each part's facts
  (`differs` there).
- **Stands in for.** A record of GitHub's facts about a pull request, kept on
  the bead that owns it, from which a display derives the PR's status in place
  of reading GitHub, from which the landing order finds and does its work, and
  against which a pass of the PR watch tells
  whether the PR moved or differs from it. The facts are the PR's node id, state, draft flag, head and merge
  state, its merge commit and time once it merged, the required checks at that
  head, each with the check suite that holds its result and its log, each check
  suite there, with its status, its creation time, how many check runs it
  holds and the app that runs it, the standing approvals, each with the commit it was given on, and
  requests for changes, each post that is feedback the city has not taken,
  with what its ask names it by, the review threads waiting on the city's
  answer and those unresolved, and the PR's labels, in four parts that each
  keep the instant their read was sent and the cheap signs read with it.
- **Evidence.**
  - In `gastownhall/gascity`, the `gc` binary's PR readiness monitor lists each
    open PR's number, title, URL, author, draft flag, merge state, base and head
    refs, head commit and the last commit's check rollup (`pullRequestsQuery`
    in `internal/githubmonitor/client.go`). It reads no review, review thread
    or comment, and no check's required flag. It writes what it finds as
    `github.*` keys on a repair bead it files for a PR it finds actionable
    (`ensureGitHubPRRepairBead` and `githubPRRepairVolatileMetadata` in
    `cmd/gc/cmd_github.go`), never on the bead that owns the PR. Only
    [gc github pr backfill](https://docs.gascity.com/reference/cli#gc-github-pr-backfill)
    runs it, and a monitor's
    [GitHubPRMonitor](https://docs.gascity.com/reference/config#githubprmonitor)
    entry declares a poll interval and a webhook secret, which no code outside
    the configuration package reads. No Go source there, tests aside, reads a
    pull request's reviews or review threads. The monitor's check rollup gives
    each check's name, status, conclusion and log, and no check suite, no
    suite's creation time and no suite's app.
  - A webhook rule hands one verified provider event to an order or a
    conversation and keeps no state of its own
    ([WebhookRule](https://docs.gascity.com/reference/config#webhookrule) in
    the configuration reference).
  - In `gastownhall/gascity-packs`, Gas Town's `pr-merge-reconcile` reads a
    PR's URL, number, state, head and base refs, head commit, merge time and
    merge commit (`gh pr view` in `gastown/commands/pr-merge-reconcile/run.sh`
    180-181), and writes only its record's own keys, such as `pr_state`,
    `observed_pr_head_sha` and `pr_reconcile_error`. No pack keeps GitHub's
    reviews or merge state for a PR on a bead, or its checks on the bead that
    owns the PR: the `pr-review` pack's `mol-pr-ci-diagnose` notes counts of a
    PR's checks from `gh pr checks` on its own run's root, with no required
    flag and no head (`pr-review/formulas/mol-pr-ci-diagnose.formula.toml`).
    The review keys packs write are about the reviews their own runs make or
    ask for, such as the `gascity` pack's `gc.github.review_outcome`.
  - In `gastownhall/beads`, `bd github sync` reads and writes issues, their
    sub-issues and blocking links, and their labels through bd's GitHub client
    (`internal/github/client.go`), and a `gh:pr` gate reads only a PR's state
    and title (`checkGHPRWithRunner` in `cmd/bd/gate.go`).
  - The search is [specs/tk-1tfzr71.134/gas-city-search.md](../specs/tk-1tfzr71.134/gas-city-search.md),
    the search for the parts, their signs and their one writer is
    [specs/tk-1tfzr71.149/gas-city-search.md](../specs/tk-1tfzr71.149/gas-city-search.md#the-one-pr-update-saves-githubs-side-on-the-bead-unit-1),
    read at `gastownhall/gascity` main 9a4b1e718, and the search for the
    untaken posts the conversation keeps is
    [specs/tk-1tfzr71.161/gas-city-search.md](../specs/tk-1tfzr71.161/gas-city-search.md#the-saved-reads-untaken-posts-unit-2),
    and for the check suites the checks keep, its
    [red checks](../specs/tk-1tfzr71.161/gas-city-search.md#red-checks-unit-5).
- **Verified.** 2027-01-01, at `gastownhall/gascity` main 920375bbb5a2,
  `gastownhall/gascity-packs` main d2eca32560b1, and `gastownhall/beads` main
  1be6f10b5bcd.
- **Retires when.** Gas City records the facts the rule reads, namely a pull
  request's reviews, the required checks at its head and its review threads,
  where a reader of the PR's own bead finds them, for example once its PR
  monitor reads them and writes them on the bead that owns the PR, once Gas
  Town's pending record carries them, or once a webhook receiver keeps them
  from GitHub's events. The saved read then moves onto that record. Upstream
  has no item for any of these.

## Approval withdrawal

- **Covers.** The `withdraw_head` key, declared in `services/gctk/pr/keys.go`,
  on the task a withdrawal is. Its writer: `Withdraw` in
  `services/gctk/pr/withdraw.go`, which the `withdraw` verb of
  `services/gctk/internal/cli/prcycle.go` runs. Its carrier is the landing
  order: `withdrawalsIn`, `approvalsIn`, `withCarry`, `carry`, `carryOne`,
  `readUnrouted` and `withoutHead` in the same file, which the order's run in
  `services/gctk/pr/landing.go` calls on each act that decides the record of a
  PR no ruling retired, on the act's own read of the PR's reviews and the
  history the rig's clone holds once the act fetches the PR's branch. It
  dismisses an approval only once the act's own reads of the PR's reviews and
  review threads show neither the approval's message nor an inline comment it
  carries as feedback the city has not taken (`unrouted` in
  `services/gctk/pr/feedback.go`), and closes a withdrawal once its read of the
  reviews after the dismissals shows none standing on a commit without the
  head. Once a ruling has retired the PR and
  the read the PR watch saved shows it closed, `decideRetired` in
  `landing.go` closes each withdrawal still open, since no approval it
  withdraws can merge a closed PR. Its reader for the review run:
  `WithdrawalFor` in `withdraw.go`, which the `output` verb of
  `services/gctk/internal/cli/reviewrun.go` reads to refuse a triage output
  that rules its head material before the withdrawal for that head is filed.
- **Stands in for.** A withdrawal of a pull request's approvals once a head
  changes what the PR does: an operation that dismisses each approval given on
  a commit without that head, and holds the PR's bead from merging until a read
  of the PR's reviews shows none standing.
- **Evidence.**
  - In `gastownhall/gascity`, no code dismisses a GitHub review or reads one.
    The PR readiness monitor reads each open PR's author, draft
    flag, merge state, branches, head and check rollup (`pullRequestsQuery` in
    `internal/githubmonitor/client.go`). A search of the repository for a
    dismissal finds a session's startup dialogs, mail and a dashboard note,
    and no review.
  - A dismissal can wait on the take, and GitHub can refuse it or not answer,
    so the withdrawal must last until a later pass carries it out. Gas City
    keeps no such wait for a write to an outside service: a failed order is not
    retried ("No retry on dispatch failure" in
    `engdocs/architecture/orders.md`), and `[steps.retry]` retries a step's
    attempt within its run (section 3.2 of
    `docs/reference/specs/formula-spec-v2.md`).
  - In `gastownhall/gascity-packs`, no pack dismisses a review. The
    `pr-review` pack posts one kind, a review that requests changes, from its
    `mol-adopt-pr` and `mol-pr-merge-only` formulas. Gas Town's
    refinery patrol and its `pr-merge-reconcile` read a PR through the pulls
    API and none of its reviews (`gastown/formulas/mol-refinery-patrol.toml`
    and `gastown/commands/pr-merge-reconcile/run.sh`) at packs main, and the
    patrol does the same at the pin Gas City bundles, which carries no
    `pr-merge-reconcile`. The approvals the `gascity` and `gastown` packs
    record are review workflows' verdicts on beads
    (`gascity/assets/scripts/checks/implementation-review-approved.sh` and
    `gastown/assets/scripts/checks/adopt-pr-review-approved.sh`), not GitHub
    reviews.
  - The search is the draft cycle and the withdrawal in
    [specs/tk-1tfzr71.108/gas-city-search.md](../specs/tk-1tfzr71.108/gas-city-search.md).
- **Verified.** 2026-12-31, at `gastownhall/gascity` main fcd6c055e8f4, with
  the `gastown` pack it bundles at 66897e7132c9, and `gastownhall/gascity-packs`
  main d2eca32560b1.
- **Retires when.** Gas City dismisses a pull request's approvals given before
  a head, or keeps a write to GitHub that a later pass carries out. The
  withdrawal then moves onto that operation. Upstream has no item for either.

## Asks

- **Covers.** The `review_checks` key, declared in
  `services/gctk/review/keys.go`, on the task an ask is. Its writer: `FileAsk`
  in `services/gctk/review/ask.go`, which the `ask` verb of
  `services/gctk/internal/cli/review.go` runs. Its readers, which know an ask
  by its shape: `isAsk`, `IsAsk`, `AsksOn` and `AsksIn` in the same file,
  `writers` in `services/gctk/pr/admit.go`, which leaves an ask out of a
  branch's other writers, and `refinery_ask` in
  `assets/scripts/refinery-lib.sh`, which applies the same rule to the beads
  the refinery reads. Its close: `Record` in
  `services/gctk/review/result.go`, which the loop's check runs through the
  `passed` verb's `--record`.
- **Stands in for.** A request held on a pull request's bead for the review run
  that works it: a change on the PR's branch, or a check at its next head, that
  no pool claims, so the run stays the branch's one writer, with the checks a
  later run must run.
- **Evidence.**
  - In `gastownhall/gascity`, the one request the PR monitor files on a pull
    request is its repair bead, which it routes and hands a workflow as it
    files it (`ensureGitHubPRRepairBead` and `attachGitHubPRRepairWorkflow` in
    `cmd/gc/cmd_github.go`, with `gc.routed_to` set in
    `githubPRRepairMetadata`), so a pool works it as a writer of its own.
  - In `gastownhall/gascity-packs`, a change a branch needs goes to a pool as
    well. Gas Town's refinery reopens a rejected work bead with its
    `rejection_reason` and routes it to the polecat pool
    (`gastown/formulas/mol-refinery-patrol.toml`, at packs main and at the pin
    Gas City bundles), and the `pr-review` pack's `mol-pr-iterate` is slung to
    a polecat to address one piece of a PR's feedback
    (`pr-review/formulas/mol-pr-iterate.formula.toml`).
  - A search of both repositories finds no record on a bead of the checks a
    later review must run.
  - The rest of an ask is native: a task bead, a blocks edge onto the PR's
    bead filed in the same create, the `branch` key the record declares, a
    discovered-from edge to the bead it came from, a blocks edge of its own
    onto each bead it waits on, filed in that create through bd's
    `--deps blocked-by` (`parseDepSpec` and `canonicalDependencyType` in
    `cmd/bd/create_deps.go`, at `gastownhall/beads` v1.3.4, 7ef2fd05eb0c),
    and no route or assignee.
    Gas City's sling stamps `gc.execution_routed_to` on a work bead whose
    workflow it started, clears its `gc.routed_to` and `gc.run_target`, and
    leaves the bead unassigned while the workflow's steps are claimed
    (`restampWorkBeadRouting` in `internal/sling/sling_core.go`, read at
    `gastownhall/gascity` main 6cf1cccd640d), so an ask carries neither route,
    and never the role key `task_kind` that a rework child carries. The search
    is asks in
    [specs/tk-1tfzr71.108/gas-city-search.md](../specs/tk-1tfzr71.108/gas-city-search.md).
- **Verified.** 2026-12-31, at `gastownhall/gascity` main fcd6c055e8f4, with
  the `gastown` pack it bundles at 66897e7132c9, `gastownhall/gascity-packs`
  main d2eca32560b1, and `gastownhall/beads` v1.4.2 (581c4b783230), the bd
  the city runs.
- **Retires when.** Gas City files a request for a pull request's branch that
  the run already attached to the PR's bead works, with no pool to claim it,
  such as a PR monitor that hands its repair to that run. The ask then moves
  onto that request. Upstream has no item for it.

## Requests to bring a branch current

- **Covers.** The `bring_current` key, declared in
  `services/gctk/branch/branch.go`, on the task a request is. Its writer:
  `Branches.request` in the same file, which the `bring-current` verb of
  `services/gctk/internal/cli/branch.go` runs for a branch whose bead the rig's
  refinery holds with no PR on the record. Its reader and its close:
  `Branches.Work` in `services/gctk/branch/work.go`, which the same verb runs
  for the refinery on a request assigned to it.
- **Stands in for.** A request held for the worker of a branch that has no PR,
  the rig's refinery, to bring the branch current with its target, which work
  waits on by a blocks edge and which closes only once the branch holds the
  target.
- **Evidence.**
  - In `gastownhall/gascity`, nothing brings a branch current. `gc convoy land`
    closes a convoy whose children are closed and runs no git
    (`doConvoyLandJSON` in `cmd/gc/cmd_convoy.go`). The merge strategy `local`
    "leaves the work on its branch with no merge and no request"
    (`MergeStrategyLocal` in `internal/beadmeta/keys.go`): it names how a work
    bead lands, so a request that carried `branch` would read to the refinery
    as work to land, and the request names its bead in a key of its own.
  - In `gastownhall/gascity-packs`, Gas Town's refinery brings a branch current
    only as its `rebase` step lands the branch, which it skips when the target
    is already in the branch, and it stops on `local` with "Local-only merge
    handoff is not implemented" (`gastown/formulas/mol-refinery-patrol.toml`).
    It takes no request to bring a branch current.
  - The rest of a request is native: a task assigned to the refinery, under
    the parent of the bead whose branch it is, with a blocks edge of its own
    onto each bead it waits on, filed in its create, and a conflict's task
    slung with `gc sling --merge direct`. While a bead it waits on is open, the
    request is filed armed to be handed to the refinery once that lands, which
    the deferred dispatch residual below stands in for. The search is
    [specs/tk-1tfzr71.243/gas-city-search.md](../specs/tk-1tfzr71.243/gas-city-search.md).
- **Verified.** 2026-12-31, at `gastownhall/gascity` main fcd6c055e8f4 and
  `gastownhall/gascity-packs` main d2eca32560b1.
- **Retires when.** Gas City ships a way to ask the worker of a branch to bring
  it current with its target, which work can wait on and which closes once the
  branch holds the target, such as a refinery step that merges the target into
  an integration branch on request. The request then moves onto it. Upstream
  has no item for it.

## Agent home provisioning

- **Covers.** `assets/scripts/worktree-setup.sh`.
- **Stands in for.** A Gas City owner for the worktree an agent's sessions start
  in, which `gc worktree ensure` would be if it provisioned a tree for an agent
  rather than for a bead.
- **Evidence.**
  - In `gastownhall/gascity`, `gc worktree ensure` requires `--bead`,
    `--store-ref` and `--generation`. Its postcondition is "the bead's uniquely
    named branch checked out on an attached HEAD", on a path that is a direct
    child of `--root`
    ([gc worktree](https://docs.gascity.com/reference/cli#gc-worktree)). A home
    serves many beads and outlives each of them. `Ensure` in
    `internal/worktree/worktree.go` verifies an existing tree and never moves it,
    and it writes no bead redirect and no excludes, so a home would still need
    this script for all of that.
  - Nothing else provisions one. `work_dir` and `pre_start` are the agent's own
    config ([Agent](https://docs.gascity.com/reference/config#agent)), and the
    daemon's `auto_prune_worker_dir` and `auto_reap_closed_bead_worktrees` only
    remove trees. No formula in the core pack calls `gc worktree`:
    `mol-polecat-commit` and `mol-scoped-work` cut their per-bead trees with
    `git worktree add`.
  - A maintainer ruled that two implicit pool agents sharing one working tree
    is a core bug, and that the runtime gives each agent its own worktree
    (gastownhall/gascity#1181, 2026-06-28). #8188, open, builds it for the
    provider agents a city does not declare. With `implicit_agent_isolation`
    in `[workspace]` set to `worktree`, each such agent gets a `work_dir` and a
    `pre_start` that runs a core `worktree-setup.sh`, whose `--sync` fetches
    and rebases an existing tree. A declared agent keeps the `work_dir` and
    `pre_start` its own config gives it.
  - In `gastownhall/gascity-packs`, Gas Town's own polecat and refinery provision
    their homes the same way: `pre_start` runs
    `gastown/assets/scripts/worktree-setup.sh`, from which this script descends.
    This pack imports no pack it could call that copy from.
  - Nothing in Gas City brings a home to the default tip at each start. The
    agent-home cleanup (`cleanupClosedBeadAgentHomeWorktrees` in
    `cmd/gc/agent_home_worktree_cleanup.go`) moves a home only when it carries
    the worker-dir prune's `.worktree-stale` marker, sits on a branch that names
    a closed bead and has no uncommitted work.
  - Nothing in Gas City hides from git what it writes into a home or a rig
    checkout. It adds ignore lines only to a scope root's tracked `.gitignore`
    (`ensureGitignoreEntries` in `cmd/gc/gitignore.go`). Of what it writes into
    a work dir, it records only the skill links, in the ownership manifest it
    keeps in each sink (`ownershipManifestFile` in
    `internal/materialize/skills.go`), which the script reads to name each
    link. [gastownhall/gascity#6736](https://github.com/gastownhall/gascity/issues/6736),
    open, proposes a block of gc's own in the exclude file, for its `.beads`
    files and `.gc/`.
  - Nothing in Gas City removes a file it staged into a work dir. Its overlay
    staging copies an overlay in and deletes nothing
    (`StageProviderOverlayDir` in `internal/runtime/staging.go`), so a file a
    pack drops from an overlay stays in every home it was staged into.
  - Nothing in Gas City brings a failed `pre_start` to a person. The command's
    output goes into the start's error, which the controller and reconciler log
    ([Agent](https://docs.gascity.com/reference/config#agent), `pre_start`). Five
    failed wakes in a row hold the session for five minutes
    (`defaultMaxWakeAttempts` and `defaultQuarantineDuration` in
    `cmd/gc/session_types.go`), and a failed pending create also counts toward
    a startup-health episode (`recordStartupHealthFailure` in
    `cmd/gc/session_lifecycle_parallel.go`). An episode that reaches that count
    records one `session.startup_health_alert` event and one reconciler log line,
    both without the error (`emitStartupHealthAlert` in
    `cmd/gc/startup_health_backoff.go`), and nothing in Gas City acts on that
    event. The doctor check that lists episodes leaves the error out too
    (`startupHealthEpisodesCheck` in `cmd/gc/doctor_startup_health.go`), and
    `session.quarantined` has no emitter (`cmd/gc/cmd_analyze_reliability.go`).
    So the script reports a home it cannot sync through `patrol-finding.sh`, one
    report per home, which the next clean start clears.
  - The search, and each way this script differs from Gas Town's and why, are
    in its records:
    [specs/tk-1tfzr71.10/gas-city-search.md](../specs/tk-1tfzr71.10/gas-city-search.md);
    [specs/tk-4eq5v82/gas-city-search.md](../specs/tk-4eq5v82/gas-city-search.md)
    for the cut of an existing per-target branch at the default tip when a home
    is made again;
    [specs/tk-eu1f6tm/gas-city-search.md](../specs/tk-eu1f6tm/gas-city-search.md)
    for when the script fetches, its retry of the add and its signal traps;
    [specs/tk-p0fbvug/gas-city-search.md](../specs/tk-p0fbvug/gas-city-search.md)
    for the move of a home whose HEAD is a tip the default branch had before a
    rewrite; and
    [specs/tk-rdimhd9/gas-city-search.md](../specs/tk-rdimhd9/gas-city-search.md)
    for which of gc's writes its excludes name.
- **Verified.** 2026-12-31, at `gastownhall/gascity` main fcd6c055e8f4, with
  #1181, #6736 and #8188 open, and `gastownhall/gascity-packs` main
  d2eca32560b1.
- **Retires when.** Gas City provisions a tree bound to an agent, with a sync to
  the default branch, or Gas Town's agents stop running a script of their own at
  `pre_start`. Upstream is building the first only for the agents a city does
  not declare, and the pack's agents are declared. A maintainer ruled for it
  (gastownhall/gascity#1181), and #8188, which upstream's factory opened and no
  maintainer has reviewed, builds it. Upstream has no item for the second.

## Deferred dispatch residual

- **Covers.** `orders/deferred-dispatch.toml`,
  `orders/deferred-dispatch-city-store.toml`, `services/gctk/arm`, whose
  verbs `gctk bead arm`, `gctk bead disarm` and `gctk bead start-armed` every
  caller of the arm runs, which holds the dispatch lock those verbs take on each
  armed bead and the title token `arm:<bead>@<armed at>` its start pours under,
  `services/gctk/wait`, whose `gctk bead wait` arms the bead whose wait it
  writes for a start, a validating closer or a hand-off, and makes its whole
  wait under that bead's dispatch lock, `services/gctk/send`, whose
  `gctk bead send` arms a bead it sends while a wait holds it, and makes its
  whole send under that bead's dispatch lock, the `gc.dispatch_when_ready`
  keys, and [deferred-dispatch.md](deferred-dispatch.md).
- **Stands in for.** A dispatch that waits for its bead's blockers, pouring the
  bead's formula once nothing holds it, exactly once. It also stands in for a
  dispatch that outlives a sling that fails, made again on a later pass until
  a cap asks a person: `gctk failure file` arms each failure tracker it files in
  the create, so its send is never a separate act that can fail unseen.
  And it stands in for a hand-off that waits for its bead's blockers: a bead
  armed by `gctk bead send` to a named agent, or by `gctk bead wait --then
  hand-off`, is routed or assigned to the named agent it names once nothing
  holds it, so no agent is handed a bead it cannot act on yet.
- **Evidence.** In `gastownhall/gascity`, nothing pours a formula on a bead once
  it is ready:
  - No core order or script calls `gc sling`. The bundled `core` pack's
    `cascade-nudge-on-blocker-close` order runs on `bead.closed`, re-reads the
    closes with `gc events --since`, and nudges each dependent no other blocker
    still holds with `gc session nudge`, and `nudge-on-route` nudges a routed
    bead's target. Neither pours
    (`internal/bootstrap/packs/core/assets/scripts/cascade-nudge-on-blocker-close.sh`,
    `nudge-on-route.sh`).
  - `gc sling` pours at once. Nothing in `internal/sling` reads a bead's
    readiness before the pour, and `validateExistingBeadInQuerier`
    (`internal/sling/sling_core.go`) checks only that the bead exists.
  - Its launch check refuses a second pour of a formula only while the first
    run is live (`checkLegacySourceWorkflowConflict` in
    `internal/sling/sling_core.go`, and its exit 3 in `cmd/gc/cmd_sling.go`), and
    nothing reports a run that has finished, so the start titles each pour with
    its token and searches it after an earlier attempt.
  - Upstream tracks the gap as open P1 bugs, which contributors filed
    and no maintainer has answered. In #7163, a formula slung onto a blocked
    bead runs before its blockers close, and the open PR #9406 fixes it. In
    #8832, native execution admission loses current input readiness, and the
    open PR #9666 fixes it. In #9535, a graph.v2 `--on` workflow's entry step
    is ready while its input's gate is open, and the open PR #9618 fixes it.
    Upstream's factory opened those PRs, and each waits on a maintainer's
    approval. A maintainer's review of #5679 says that a default formula's new
    workflow "starts even if the bead is blocked", and that #9406 "would make
    it wait" (2026-12-23).
  - Nothing makes a sling that failed again. `gc sling` reports the failure
    through its exit and leaves what is left to do to its caller
    (`SlingResult.PartialFailure` in `internal/sling/sling_child_outcome.go`),
    and the `retry-eval` and `retry-run` kinds in `cmd/gc/cmd_sling.go` are the
    steps of a poured formula's retry loop. The search is
    [specs/tk-m6nnuoq/gas-city-search.md](../specs/tk-m6nnuoq/gas-city-search.md).
  - Nothing hands a named agent a bead once it is ready. `gc sling` routes at
    once, and its `--nudge` nudges right after (`cmd/gc/cmd_sling.go`). Core's
    `nudge-on-route` and `cascade-nudge-on-blocker-close` nudge an agent of a
    bead handed to it already, and hand nothing over. The search is
    [specs/tk-1s0bbzn/early-hand-offs.md](../specs/tk-1s0bbzn/early-hand-offs.md).
- **Verified.** 2027-01-01, at `gastownhall/gascity` main 920375bbb5a2, with
  #7163, #8832, #9535, PR #9406, PR #9618 and PR #9666 open and unmerged.
- **Retires when.** Gas City holds a poured workflow's steps until its input
  bead is ready (gastownhall/gascity#7163, #8832 and #9535). Upstream is
  building it in PRs #9406, #9666 and #9618, which its factory opened and which
  wait on a maintainer's approval, and a maintainer's review names #9406 as the
  change that makes such a workflow wait. The arm then becomes a plain
  `gc sling <pool> <bead> --on <formula>` at arm time, and the order, the
  dispatch lock, the title token and the cap retire. `gctk bead send` then
  slings a bead for a pool whatever holds it, as it does now while nothing
  holds the bead, and its refusal of `--merge` and `--var` on a bead that
  waits goes with the arm. `gctk bead wait` then
  slings in place of its arm, takes the wait alone on a bead any live run
  sends, since the wait then holds that run, and its outcomes stay as its
  callers name them. A failure tracker's arm stays until Gas City also makes a
  failed dispatch again by itself, since a plain sling at filing leaves a sling
  that fails unseen. A hand-off's arm stays until Gas City makes a route or an
  assignment wait until its bead is ready, and then becomes that write at arm
  time. Upstream has no item for either of these arms.

## Patrol findings

- **Covers.** `assets/scripts/patrol-finding.sh`, the one writer of a patrol
  finding, and the finding's keys in the `[metadata.patrol_findings]` table of
  `lifecycle/lifecycle.toml`.
- **Stands in for.** A keyed problem record: one record per situation a patrol
  or an order observes, which a report of the same situation finds again by
  its key and counts as a recurrence, and which stays until the problem is
  resolved.
- **Evidence.** In `gastownhall/gascity`, nothing keeps current state for a
  problem key its caller names:
  - `gc mail send --dedup` suppresses a send while an unarchived message with
    the same key is in the same mailbox, and once that message is archived the
    next send alerts again (`newMailSendCmd`'s `--dedup` in
    `cmd/gc/cmd_mail.go`).
  - Core's `escalate.sh` keys an incident only to throttle its mail: with
    `--incident-key` an unchanged incident is not sent again inside a reminder
    window, `--resolve-incident` forgets it, and the state it keeps under
    `.gc/incidents` is best-effort
    (`internal/bootstrap/packs/core/assets/scripts/escalate.sh`).
  - `gc event emit` appends one event to the city's log and keeps no state per
    key (`cmd/gc/cmd_event_emit.go`).
  - Gas City's episode records each cover one problem of its own.
    `internal/beadstall` persists one episode per continuous stall of an
    `in_progress` bead, on a tracking bead keyed to the stalled one. It sends
    no alert and publishes no event, and nothing outside its tests calls its
    detection. #10049, a maintainer's open pull request, would file one routed
    episode bead for a scheduled GitHub workflow that stays red. Neither keeps
    a record for a situation its caller names.
  - A doctor result needs no such record, because the doctor order records
    each run as one event, whose newest is what doctor found last
    ([the search](../specs/tk-1tfzr71.158/gas-city-search.md#the-doctor-order-gctk-doctor-run-and-its-event)).
    So this entry covers the patrol finding alone.
- **Verified.** 2026-12-31, at `gastownhall/gascity` main fcd6c055e8f4, with
  #10049 open.
- **Retires when.** Gas City ships a keyed problem record: one record per key,
  which a recurrence finds and updates and which stays until it is resolved.
  Upstream has no item for it.

## Memory note waits

- **Covers.** `services/gctk/memory`, and the state it keeps for each memory
  directory under the city's `.gc/runtime/packs/gc-toolkit/memory-intake`: the
  list of the notes the distiller kept, each with the bead it waits on or the
  date it is next due, and the text of each note it removed. It also covers the
  folder in each memory directory that holds each file the intake displaced.
- **Stands in for.** Agent memory kept as beads. A memory that is a bead has
  its versions, its writer and its links to work in the ledger, and bd keeps
  the text of one that is deleted. Claude Code keeps memory as files, so the
  pack keeps those records itself.
- **Evidence.**
  - In `gastownhall/gascity`, nothing reads or empties an agent's memory. No
    file outside the tests names `MEMORY.md`, auto memory or
    `CLAUDE_CODE_DISABLE_AUTO_MEMORY`, and the audit of Gas Town's commits
    defers agent memory (`engdocs/archive/analysis/gastown-upstream-audit.md`,
    "22g. Agent memory").
  - In `gastownhall/beads`, a wait holds only an issue. `bd defer --until`
    snoozes an issue (`cmd/bd/defer.go`), and a dependency joins an issue to a
    bd id or an `external:<project>:<capability>` reference (`cmd/bd/dep.go`).
    A note is a file, which neither can hold. bd's own memory plane,
    `bd remember` (`rememberCmd` in `cmd/bd/memory.go`), keeps a key and a
    value that `bd prime` injects into every session, with no wait. #8984, a
    beads maintainer's open pull request, records each `bd remember` and
    `bd forget` in bd's events journal with the value before and after, and
    gives a memory no wait and no link to work.
  - In `gastownhall/beads`, the Memory Beads proposal (issue #5877, open, at
    its Revision 4 of 2026-09-22) would keep agent memory as beads. It is a
    proposal with no implementation in bd: no memory type is in
    `internal/types/types.go`, and the graph CLI specification read beside it
    (issue #6703) is a draft whose memory commands run only in a preview built
    from `versioned-beads/beads`. It would replace what the pack keeps. A
    memory would be a bead of its own kind, outside readiness and closure
    (R1), and deleting one would keep its history (R5). A compact listing
    would find a memory and a recall would read the whole of one, with who
    changed it and when (R6, R7, R12), and `bd prime` would load no memory
    body (R8). A reference could name one exact version of a memory (R18), and
    a link could join a memory to work and carry metadata (R17). It would not
    replace the judging: a link never blocks readiness (R17), and bd leaves
    judging whether a memory is true, current or useful to tools outside it
    (R30), so the distiller would still judge each memory and decide when the
    work it waits on is done. A beads maintainer reviewed the proposal in its
    thread as "the right shape" and asked for amendments. Its first phase,
    issue #6537, builds the memory type on bd's graph store. The commit that
    removed the graph plan's documents, which a beads maintainer wrote, records
    that graph mode is "not coming upstream (maintainer ruling, 2026-11-07)"
    (6f544dd72d7a).
  - Claude Code keeps memory files out of its retention sweep: "`MEMORY.md`
    and topic files stay until you or Claude edits or deletes them"
    ([memory](https://code.claude.com/docs/en/memory), "Storage location"). It
    turns memory off only whole, for a session, a project or every project of a
    user ("Enable or disable auto memory").
  - The search is
    [specs/tk-zlot608.8/gas-city-search.md](../specs/tk-zlot608.8/gas-city-search.md).
- **Verified.** 2026-12-31, at `gastownhall/gascity` main fcd6c055e8f4 and
  `gastownhall/beads` main 1be6f10b5bcd, with the Memory Beads proposal at its
  Revision 4 and #8984 open. Claude Code's memory page as read on 2026-11-27.
- **Retires when.** bd ships memory as a kind of bead with links to work (the
  Memory Beads proposal, `gastownhall/beads` issue #5877). The move is then
  the city's Claude agents keeping their memory there in place of Claude
  Code's directory, with the judge's decisions on those beads and their links,
  and the list, the kept text and the read of Claude Code's directories
  retire. Upstream has only proposed it, in a contributor's proposal that a
  beads maintainer reviewed as the right shape. Its first phase is planned on
  the graph store a maintainer's ruling keeps out of bd.

## Mail wake

- **Covers.** `orders/mail-notify-on-send.toml`,
  `orders/mail-notify-on-reply.toml`, `orders/mail-notify-reconcile.toml` and
  `services/gctk/mail`, the pass they run, with the notify ledger and its lock
  that the pass keeps under the city's `.gc/runtime/packs/gc-toolkit`.
- **Stands in for.** A session's turn requested for its unread mail whoever
  sent it, as `--notify` requests one when the sender asks. The notify ledger
  stands in for the replay of a keyed `gc session nudge`, which Gas City gives
  only where its op journal records the nudge.
- **Evidence.** In `gastownhall/gascity`, only the sender can request the
  recipient's turn, and a keyed nudge is kept from being sent twice only where
  the op journal records it:
  - `gc mail send --notify` and `gc mail reply --notify` request it, one
    message at a time (`newMailSendCmd` and `newMailReplyCmd` in
    `cmd/gc/cmd_mail.go`).
  - The API's send and reply, which the dashboard uses, take no notify option
    (`humaHandleMailSend` and `humaHandleMailReply` in
    `internal/api/huma_handlers_mail.go`).
  - `gc mail check --inject` shows unread mail only in a turn something else
    starts (`cmdMailCheckWithFormat` in `cmd/gc/cmd_mail.go`).
  - `gc session nudge --key` answers a rerun under the same key with the first
    run's outcome only "while the op journal records this command"
    (`sessionNudgeKeyUsage` in `cmd/gc/cmd_session.go`). With no `[ops]` gate
    set, the journal records only over a SQLite sessions store, and over a
    store bd serves it records under no gate until bd's writes take
    `--if-revision` (`OpsConfig` in `internal/config/ops.go`). A city `gc init`
    makes keeps its sessions in a SQLite store by default, while an upgrade
    leaves an older city's sessions in its work ledger ("Your city's storage
    stays as it was" in `docs/getting-started/upgrading.md`). There a keyed
    nudge runs unrecorded, and a rerun nudges again (`newCLIOp` in
    `cmd/gc/op_record.go`).
  - Issue #1966, a design issue that is open, carries the maintainer ruling of
    2026-06-28 that coordinator sessions "wake on mail with a debounce", and no
    code implements it.
  - A configured named session that has no session answers at its identity.
    `gc mail inbox` reads its mailbox and `gc nudge status` its queue without
    opening it (`configuredMailboxAddressWithConfig` in `cmd/gc/cmd_mail.go`,
    `observedNamedNudgeTarget` in `cmd/gc/cmd_nudge.go`). `gc session nudge`
    opens it, reopening its closed session or creating one
    (`resolveSessionIDMaterializingNamed` in `cmd/gc/session_resolve.go`).
  - The searches are
    [specs/tk-qpnzxnj/gas-city-search.md](../specs/tk-qpnzxnj/gas-city-search.md)
    and, for a named session that has no session,
    [specs/tk-63he6lg/gas-city-search.md](../specs/tk-63he6lg/gas-city-search.md).
- **Verified.** 2027-01-01, at `gastownhall/gascity` main 920375bbb5a2, with
  #1966 open.
- **Retires when.** A Gas City release requests a session's turn for its unread
  mail whoever sent it, as #1966 rules. The orders and the verb then retire,
  and each agent they list is woken by Gas City. Upstream has only the
  maintainer's ruling on #1966 for it, and no pull request builds it. Before
  that, once the city keeps its sessions in a store the op journal records, the
  notify ledger's move onto a keyed nudge is due. Gas City ships that store, the
  SQLite one `gc storage split` moves a city's sessions onto
  (`docs/runbooks/split-storage-classes.md`).

## Prompt alert

- **Covers.** `orders/prompt-alert-on-escalation.toml`,
  `orders/prompt-alert-on-clear.toml`, `services/gctk/session/alert.go` and
  `services/gctk/session/alert_ledger.go`, the pass the orders run, with the
  alert ledger and its lock that the pass keeps under the city's
  `.gc/runtime/packs/gc-toolkit`.
- **Stands in for.** A mail to a person, once, when Gas City's work ladder
  escalates a pool seat that waits at a prompt, and a note once the prompt
  clears. The alert ledger stands in for a send kept to one per key after its
  message is archived, and for the incident state of core's escalation hook,
  which no pack outside the gascity repository can reach.
- **Evidence.** In `gastownhall/gascity`, a stuck prompt reaches no one who is
  not already looking, and no send a pack can make is kept to one per key once
  its message is archived:
  - The work ladder records `work.escalated` with reason `nudge_refused` when a
    pool seat cannot take its nudges at a pending interaction, at the third
    refusal and about hourly after (`(*ladderPass).nudge` in
    `cmd/gc/work_ladder_lane.go`, `refusalAlerts` in
    `internal/workladder/decide.go`). Its one reader in Gas City, the
    claims-stall guard, reads it only with reason `trigger_unanswered`
    (`(*claimStallGuard).observe` in `cmd/gc/claim_stall_guard.go`).
  - The controller records `session.pending` and `session.pending_cleared`
    once per transition, and the API lists the pending interactions for a
    client to show (docs/reference/api.md, "Pending Interactions"). No order or
    script of core reads either.
  - `gc mail send --dedup` suppresses a send only while the earlier message
    with the key is unarchived, and leaves a longer cadence to the sender's own
    last-sent state (`newMailSendCmd` in `cmd/gc/cmd_mail.go`).
  - Core's `escalate.sh` keeps an unchanged incident quiet for a day, but its
    callers find it in their own directory or in the `.gc/system/packs` tree
    Gas City prunes (`pruneRetiredSystemPacks` in
    `cmd/gc/embed_builtin_packs.go`), and an exec order's env names only its
    own pack's directory (`orderExecEnvWithError` in `cmd/gc/order_store.go`).
  - Core mails a person for another stall. Its `notify-on-claims-stalled` and
    `notify-on-claims-resumed` orders mail `$GC_ESCALATION_RECIPIENT`, `human`
    when unset, through core's own `escalate.sh` when an agent's seats stop
    claiming their work, and send a note once they claim again. A stall's
    incident is keyed to its episode, so while the stall lasts `escalate.sh`
    mails it again only as a reminder of an unchanged incident
    (`internal/bootstrap/packs/core/assets/scripts/notify-claims-stall.sh`).
    `[session] escalation_to` names an address for the stalled `in_progress`
    bead alarm (`docs/reference/config.md`), and nothing outside the tests reads
    it (`EscalationRecipient` in `internal/config/config.go`).
  - The published packs, at `gastownhall/gascity-packs` main d2eca32560b1,
    mention none of the three events.
  - The search is
    [specs/tk-npkp7mk.7/gas-city-search.md](../specs/tk-npkp7mk.7/gas-city-search.md).
- **Verified.** 2026-12-31, at `gastownhall/gascity` main fcd6c055e8f4 and
  `gastownhall/gascity-packs` main d2eca32560b1.
- **Retires when.** Gas City mails its escalation recipient when its work
  ladder escalates a seat at a prompt, and when that prompt clears. The orders
  and the verb then retire. Before that, once a pack's exec order can run
  core's escalation hook, the escalation recipient's mail is due to move onto
  it, as its entry in the re-implementation register of
  [gctk-architecture.md](gctk-architecture.md#the-re-implementation-register)
  says. Upstream has no item for either.

## Handled mark

- **Covers.** The `gc.takeaway_at` key, declared as `atKey` in
  `services/gctk/takeaway/takeaway.go`, which `update` there stamps in each
  headline's update, and the first reaction's sweep, which passes over a bead
  that carries it (`isCandidate` in `services/gctk/reaction/sweep.go`).
- **Stands in for.** A lasting record on a bead that it has had its first
  reaction or a ruling, which the first reaction's sweep reads so that it never
  offers a handled bead again.
- **Evidence.** In `gastownhall/gascity`, the record of a run is its root, and
  Gas City collects a closed root:
  - `wispGCRootSelectors` in `cmd/gc/wisp_gc.go` names graph.v2 and workflow
    roots, the shape a first reaction's run takes. `(*memoryWispGC).runGC`
    there passes each closed root older than the city's TTL to
    `purgeExpiredBeadClosuresWith`, and `deleteExpiredBeadClosureFrom` deletes
    the root's ownership closure.
  - The reason Gas City gives is that a run's beads are ephemeral: `wisp_ttl` is
    "how long a closed wisp (an ephemeral v1 formula-run bead) survives before
    being purged" (`docs/reference/config.md`), and the collector "performs
    mechanical garbage collection of closed molecules that have exceeded their
    TTL" (`wispGC` in `cmd/gc/wisp_gc.go`). This city sets `wisp_ttl = "8h"`
    and `wisp_gc_interval = "30m"` in its `city.toml`.
  - Tested against this city at 2026-11-30T08:18Z: the gc-toolkit store held
    9,349 closed workflow roots, 9,329 of them closed more than 8 hours
    earlier, the oldest on 2026-04-30 (`gc bd list --status closed
    --metadata-field gc.kind=workflow`). The collector keeps them here past
    that age. It sweeps one store a pass, `Graph` (`tickWispGC` in
    `cmd/gc/city_runtime.go`), which is the city's own work store on a city
    that has not split its storage, as this one has not, and there a rig's
    runs stay in the rig's own store (`Graph` and `GraphFor` in
    `internal/storeref/stores.go`). The reaper's purge reaches only closed
    no-history rows (`internal/bootstrap/packs/core/assets/scripts/reaper.sh`),
    and under the default bd compatibility, which this city keeps, Gas City
    writes a run history-backed (`defaultBeadStorage` in
    `cmd/gc/bead_policy_store.go`). The mark relies on neither the purge nor
    this keeping, because it is a key on the bead itself.
  - Gas City's own reads of whether a bead needs a person derive it at each
    read and store no mark that it was handled: the dashboard's Needs you
    selector (`internal/api/dashboardspa/web/frontend/src/attention/beadsNeedingAttention.ts`),
    and `gc beads state`, the classifier that #3304 proposes (`Classify` in
    `internal/beads/state/classify.go` at the PR's head 736dce61f521), which
    is open.
- **Verified.** 2026-12-31, at `gastownhall/gascity` main fcd6c055e8f4, with
  #3304 at its head 736dce61f521.
- **Retires when.** Gas City keeps a lasting record of the runs a bead has had,
  such as a closed root its collector keeps or a run history on the bead, or
  the first reaction no longer needs a mark that a bead was handled. The sweep
  then reads that record, or nothing, and the key retires onto the notes with
  the rest of the headline. Upstream has no item for the first, and the second
  is the pack's own work.

## The stay's gate

- **Covers.** `services/gctk/gate`, the gate type `gctk:needs-review` it
  defines, with the rule that the city closes a gate of it, the gate's filing
  and its resolve. The verb that files it, `gctk gate create`
  (`services/gctk/internal/cli/gate.go`), and its closer, the stay's step of
  the landing order (`services/gctk/pr/gates.go`).
- **Stands in for.** Gas City's session wait, `gc session wait <session>
  --on-beads <ids> --note <text>`, as the promise that brings a staying
  sitting back to its conversation once the work it sent comes back.
- **Evidence.**
  - The session wait cannot hold the promise. An attach that starts a sleeping
    session cancels its waits. While the city's controller runs, such an
    attach makes the wake `gc session wake` makes
    (`attachOnceControllerStarts` in `cmd/gc/cmd_session.go`), and that wake
    is the operator's override: it clears every blocker and cancels the
    session's open waits (`EvWake` in `internal/session/disposition.go`, and
    `wakeSessionFromBead`, which `Store.WakeSession` calls, in
    `internal/session/wait_store.go`). A visit to a staying sitting that
    sleeps is such an attach, and asks for no override. A fresh restart cancels
    each wait registered before it as continuation-stale
    (`WaitInfo.ContinuationStale` in `internal/session/waits.go`), so that a
    wait armed for one conversation never reaches another, the thread a
    restart opens. A sitting's promise belongs to its task, which its alias
    keeps through a restart. A ready wait does not wake a session that slept
    at the end of its idle window, since the idle latch lets through an
    attach, assigned work, an explicit wake, routed demand, pool demand on a
    non-interactive session and the min-active floor, and no ready wait
    (`wakeDemandOverridesSleepSuppression` in `cmd/gc/session_reconciler.go`),
    with no reason given for leaving it out. How often each would have cost a
    stay in this city, and the fix at the source for each, are in the search
    below.
  - No gate resolves when a PR is left with only a person's part. bd's own
    check evaluates `gh:run`, `gh:pr`, `timer` and `bead` gates, a `gh:pr` gate
    only at the PR's merge (`evaluateGates` and `checkGHPR` in
    `cmd/bd/gate.go`), and stores any other type unchecked (`buildGateIssue`).
    Gas City's core sweep checks only timer and `gh` gates
    (`internal/bootstrap/packs/core/assets/scripts/gate-sweep.sh`).
  - The rest of the gate is native: a bd gate, filed with `bd gate create`,
    whose await id names the work and whose blocked bead is the conversation,
    which Gas City reads as ready work once the gate closes. The search is
    [specs/tk-ai367om/gas-city-search.md](../specs/tk-ai367om/gas-city-search.md).
- **Verified.** 2026-12-31, at `gastownhall/gascity` main fcd6c055e8f4 and
  `gastownhall/beads` v1.4.2 (581c4b783230), the bd the city runs.
- **Retires when.** Gas City's session wait keeps its promise through an
  attach and a fresh restart, and wakes a session that slept at the end of its
  idle window; or bd or Gas City ships a gate that resolves when a PR is left
  with only a person's part. The stay then moves onto that primitive. Upstream
  has no item for either.

## The stay's hand-back

- **Covers.** `services/gctk/handback`, with the `gc.handback`,
  `gc.handback_at` and `gc.stay_handback` keys it declares, and the verb that
  records and prints them, `gctk conversation handback`
  (`services/gctk/internal/cli/conversation.go`).
- **Stands in for.** Two records Gas City does not keep: which text of a
  converse sitting's transcript is the hand-back it posted to the operator, and
  which hand-back a stay began with, so that one recorded after it says the
  staying sitting has spoken to the operator since.
- **Evidence.**
  - Gas City reads a session's transcript after the session ends: `gc session
    logs` resolves a closed session (`resolveSessionLogContext` in
    `cmd/gc/session_logs_resolve.go`), and so does the API's transcript
    (`humaHandleSessionTranscript` in `internal/api`). Nothing on an entry says
    which text is a hand-back. The structured format marks only the provider's
    own asks (`SessionStructuredInteraction` in
    `internal/api/session_structured_types.go`), and a hand-back is prose at the
    end of a turn. The search is
    [specs/tk-6sn8yea/gas-city-search.md](../specs/tk-6sn8yea/gas-city-search.md).
  - Nothing in Gas City or bd records which message a stay began with, or whom
    a session's last message waits on. The dashboard's needs-you for an agent
    is a pending interaction, a prompt the provider raises
    (`AgentNeedsYouReason` in
    `internal/api/dashboardspa/web/shared/src/agents/needsYou.ts`), which a
    hand-back does not raise. Its waiting-on-human row for a bead
    (`waitingHumanRow` and `waitingHoldText` in
    `internal/api/dashboardspa/web/frontend/src/attention/beadsNeedingAttention.ts`)
    reads keys that no non-test Go in Gas City writes, and says that a bead
    waits on a person now, not which message began a stay. bd's `human` label
    (`HumanLabel` in `internal/beadmeta/hold_labels.go`) marks a bead waiting on
    a person's decision, and `bd human respond` and `bd human dismiss` close the
    bead they act on (their help in bd 1.4.2), which on a conversation would
    close it outside its sitting's sign-off. External messaging's
    `LastMessageID` (`internal/extmsg/types.go`) is the last message on a
    binding to an external provider's conversation, and no sitting has one. The
    search is
    [specs/tk-tnvts1x/gas-city-search.md](../specs/tk-tnvts1x/gas-city-search.md).
  - The one record Gas City reads of an agent's ask to a person is
    `gc.awaiting_human`, which the asking agent writes on a claimed work bead.
    It "names the session (its ID) whose claim asked a person and is waiting on
    their decision: an approval asked by mail", and while it names the seat
    that holds the claim, the work ladder neither recycles nor releases that
    seat (`AwaitingHumanMetadataKey` in `internal/beadmeta/keys.go`). It says
    that a seat waits on a person, and records no message, so it cannot tell
    the message a stay began with from a later one.
  - The rest is native: bd's update of the conversation's metadata, which bd
    names its extension point for an orchestrator's data, and the stay's gate,
    which [The stay's gate](#the-stays-gate) covers.
- **Verified.** 2026-12-31, at `gastownhall/gascity` main fcd6c055e8f4 and
  `gastownhall/beads` v1.4.2 (581c4b783230), the bd the city runs.
- **Retires when.** Gas City or bd records a session's message to a person as
  such, with whom it waits on, so that the message a stay began with and a
  later one can be told apart from that record. The hand-back's record then
  moves onto it, and the domain goes. Upstream has no item for it.

## The beacon after a compaction

- **Covers.** `services/gctk/session/beacon.go`,
  `services/gctk/internal/cli/session_beacon.go`, `CityName` in
  `services/gctk/internal/gascity/gascity.go`, and the hook each Claude overlay
  registers, which carries the `session beacon` name.
- **Stands in for.** Gas City printing a session's beacon, the line its
  SessionStart hook opens the context with, again once a compaction has
  summarized that line away.
- **Evidence.** In `gastownhall/gascity`:
  - Its Claude hooks run `gc prime --hook` at SessionStart on the `startup`
    source alone (`internal/hooks/config/claude.json`), while Claude Code runs
    a SessionStart hook matched on `compact` after each compaction (the
    *Hooks reference* and the *Hooks guide*'s "Re-inject context after
    compaction", https://code.claude.com/docs/en/hooks-guide). #797 left
    `compact` out because the PreCompact hook then restarted the session, and
    since 7b3b913a6b that hook runs `gc handoff --auto`, which restarts nothing
    (`cmd/gc/cmd_handoff.go`).
  - `gc prime --hook` is the one command that prints the beacon
    (`prependHookBeacon` in `cmd/gc/cmd_prime.go`). The other callers of
    `FormatBeaconAt` build a launch's prompt and the doctor's prompt budget.
    On its SessionStart path prime also takes and archives the auto-handoff
    mail (`primeHookContextSuffix` in `cmd/gc/prime_auto_handoff_inject.go`),
    adds the unread mail and the step reminder, and prints nothing for a
    session outside the states its live-session proof accepts
    (`primeHookLiveManagedSession`).
  - The search is
    [specs/tk-j43p5ye/gas-city-search.md](../specs/tk-j43p5ye/gas-city-search.md).
- **Verified.** 2026-12-31, at `gastownhall/gascity` main fcd6c055e8f4, with
  Claude Code's hooks reference and guide as read on 2026-12-28.
- **Retires when.** Gas City's Claude hooks print the beacon after a
  compaction. The verb and the overlays' hook then retire. Upstream has no item
  for it.

## The detach once a sitting has ended

- **Covers.** `services/gctk/session/detach.go`,
  `services/gctk/internal/cli/session_detach.go`,
  `services/gctk/internal/tmux/`, and the `engage_attach_watched` name, the
  helper gc-helm's engage runs the watch beside each attach with.
- **Stands in for.** A Gas City attach that leaves its session once the session
  has acknowledged its stop. Gas City holds that stop while a client is
  attached, so with no such attach a tab holds a finished sitting up until a
  person detaches it.
- **Evidence.** In `gastownhall/gascity`:
  - `gc session` has no verb that detaches a client, and `gc session attach`
    takes `--no-start` and `--wait-timeout` alone. The tmux provider's attach is
    a plain `tmux attach-session` on the caller's terminal (`Provider.Attach` in
    `internal/runtime/tmux/adapter.go`, `attachCommandArgs` in
    `internal/runtime/tmux/server_socket_probe.go`).
  - `gc runtime drain-ack` writes the acknowledgement, mirrors it to
    `GC_DRAIN_ACK` in the session's tmux environment and pokes the controller,
    and detaches nothing (`setDrainAck` and `finishRuntimeDrainAck` in
    `cmd/gc/cmd_runtime_drain.go`).
  - The stop waits while a client is attached (`stopFenced` and `attachLeg` in
    `cmd/gc/reconcile_session_fence.go`, pinned as GUAR-006).
  - The search is
    [specs/tk-v37wefz/gas-city-search.md](../specs/tk-v37wefz/gas-city-search.md).
- **Verified.** 2027-01-02, at `gastownhall/gascity` main cf4b41f9bd54.
- **Retires when.** Gas City's attach leaves a session once the session has
  acknowledged its stop, or `gc session` detaches one client. Engage then runs
  that form, and the watch, its verb and the tmux adapter's client listing and
  detach retire. Upstream has no item for either.

## Who a sitting waits on

- **Covers.** `services/gctk/session/waiting.go`,
  `services/gctk/internal/cli/session_waiting.go`, `services/gctk/internal/tmux`,
  the `@waiting_on` name, and the Stop hook the Claude converse sittings'
  overlay registers, which carries the `session waiting-on` name.
- **Stands in for.** Gas City publishing who a session waits on, where a reader
  on the terminal's side, such as a tab's status tool, reads it.
- **Evidence.** In `gastownhall/gascity`:
  - Program status carries a program's own report, whose root states are idle,
    working, done, blocked and error, with block kinds permission, question and
    auth (`ProgramState` and `ProgramBlockKind` in
    `internal/runtime/program_status.go`). It has no state for a session that
    waits on work, and the pack cannot add one, since the state is the
    program's claim. The city switch, `[session] program_status`, is off by
    default (`docs/reference/config.md`), and this city leaves it off.
  - Session metadata reaches the session's tmux environment through
    `Provider.SetMeta` (`internal/runtime/tmux/adapter.go`), and the commands
    that write it are `gc runtime`'s, which write only lifecycle keys
    (`docs/reference/cli.md`, "gc runtime"). No command writes a key a pack
    names.
  - A registered wait, from `gc session wait --on-beads` or listed by
    `gc wait list`, is kept in the store and published to nothing in tmux
    (`docs/reference/cli.md`).
  - What the mark publishes is the pack's own reading of the pack's
    conversation, its hand-backs, the mark of the one its stay began with and
    the stay's gate, which the board reads by the same rule
    ([The stay's hand-back](#the-stays-hand-back)) and no Gas City noun
    carries, so the hook that writes it copies no Gas City field and is no
    converter.
  - The search is
    [specs/tk-tpjra28/gas-city-search.md](../specs/tk-tpjra28/gas-city-search.md).
- **Verified.** 2027-01-02, at `gastownhall/gascity` main cf4b41f9bd54.
- **Retires when.** Gas City's program status, or a session key a pack may
  write, carries who a session waits on. The verb, the overlay's Stop hook and
  the tmux adapter's calls on a pane's own session then retire, and a tab's
  status tool reads Gas City's value. Upstream has no item
  for either.

## The town landing

- **Covers.** `gctk town land`, `services/gctk/town/`: the landing of a town
  change on the live city root and the town repo's origin, and the
  `town.shown`, `town.run` and `town.landed` keys it reads and writes on a
  town bead.
- **Stands in for.** A landing of a commit in a city's live checkout: the
  checkout moved to the commit and the origin pushed, in an order that the
  checkout's own writers cannot race, once a person's yes lets the commit land.
- **Evidence.** In `gastownhall/gascity`, core's direct-commit formula,
  `mol-polecat-commit`, pushes its tree's `HEAD` to the origin with
  `git push origin HEAD:{{base_branch}}` and closes the bead, and leaves every
  checkout as it was
  (`internal/bootstrap/packs/core/formulas/mol-polecat-commit.toml`). No code
  in `cmd/gc` or `internal/` fast-forwards or pulls a checkout: `PullRebase` in
  `internal/git/git.go` has no caller outside its tests. What Gas City gives is
  the controller's reload when a watched config file changes
  (`WatchTargets` in `internal/config/revision.go`) and the check that a city's
  config loads, `gc config show --validate` (`cmd/gc/cmd_config.go`), which the
  landing composes. The search is
  [specs/tk-pnmylw2.1/gas-city-search.md](../specs/tk-pnmylw2.1/gas-city-search.md),
  "The town landing".
- **Verified.** 2027-01-02, at `gastownhall/gascity` main cf4b41f9bd.
- **Retires when.** Gas City lands a commit in a city's live root for its
  direct-commit formula, which is the operator's send upstream. Upstream has no
  item for it.
