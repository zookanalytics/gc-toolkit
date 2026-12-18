---
name: Gas City search for filing a failure's tracker armed
description: The search AGENTS.md asks for before the failure tracker's writer moves into gctk as gctk failure key, find and file, and files each tracker armed for its rig's default sling target in the create itself. What Gas City and bd ship near that need, read at named upstream commits, and why the change composes the pack's arm rather than a sling. Read it when checking whether the tracker's send can move onto a Gas City primitive.
---

# Gas City search for filing a failure's tracker armed

A tracker is the bead the pack files for a failure already red on a base
branch, keyed by the `failure_key` stamp in its create. Until this change the
writer, `assets/scripts/preexisting-failure.sh file`, created the tracker and
then sent it with a `gc sling` that named no target. This change files the
tracker already armed, so the deferred-dispatch order sends it, and moves the
writer into gctk, because the arm's keys have one writer there
(`services/gctk/arm/record`).

## The need

The create and the sling were two acts. When the sling failed, or a time limit
stopped the filing between them, the tracker stayed open with nobody on it, and
every later lookup of its key found it live, so nothing filed or sent it again.
The operator answered "yes" on 2026-12-15, in conversation tk-4km4h6z on gate
tk-e5nsxa9, to this recommendation as put to them: "The follow-up files each bug
already marked for its pool, so the city's scheduled sender, which already
starts marked work, sends it, retries every 5 minutes and asks a person after
three failures."

The need: the tracker's creation and its hand-off are one write, a send that
fails is made again, a send that keeps failing reaches a person, and a filing
stopped after its create still leaves the tracker to be sent.

## The surface

- `gctk failure key`, `gctk failure find` and `gctk failure file`, in
  `services/gctk/failure`, are the writer's three verbs moved into gctk, with
  its arguments, answers and exits. `file` writes the arm in the create, and
  slings nothing.
- `failure_key` moves from shell to the failure package, its one writer. The
  actions and reaction domains read it through that package.
- `assets/scripts/preexisting-failure.sh` stays as a pass-through to
  `gctk failure` for step text poured before the change. tk-1k2o42l removes it.
- The runtime adapter's rig reads `default_sling_target` from
  `gc rig list --json`, the target the arm names.

The change adds no key, bead kind, order or lifecycle state. The arm's keys,
the deferred-dispatch order and its cap on attempts exist already, under the
warrant for the deferred dispatch residual
([warrants.md](../../docs/warrants.md#deferred-dispatch-residual)).

## What Gas City and bd ship

1. **A create that dispatches.** None fits. `gc sling <target> "<text>"` and
   its `--stdin` form create a task from text and route it in one call, and
   `gc sling` takes no metadata: its flags are `--formula`, `--nudge`,
   `--force`, `--title`, `--var`, `--merge`, `--no-convoy`, `--owned`,
   `--reassign`, `--on`, `--dry-run`, `--no-formula`, `--stdin`,
   `--scope-kind`, `--scope-ref` and `--json` (`newSlingCmd` in
   `cmd/gc/cmd_sling.go`, `gastownhall/gascity` 70e9d041ee). The `failure_key`
   stamp cannot ride that create, and the next gate's lookup, which reads only
   the stamp, would file a second tracker. `bd create` files a bead and routes
   nothing.
2. **A sling made again after it fails.** None. `gc sling` reports a failure
   through its exit and leaves what follows to its caller:
   `SlingResult.PartialFailure` in `internal/sling/sling_child_outcome.go` at
   the same commit says a caller needs the per-child outcomes "to know what is
   left to do". The `retry-eval` and `retry-run` kinds in `cmd/gc/cmd_sling.go`
   are steps of a poured formula's retry loop, not a retry of the sling. The
   core pack's orders that follow a bead's state nudge and pour nothing
   (`cascade-nudge-on-blocker-close.sh` and `nudge-on-route.sh` under
   `internal/bootstrap/packs/core/assets/scripts`, unchanged since the warrant
   last read them).
3. **A launch kept for later.** None upstream, which is the deferred dispatch
   residual's warrant. The pack's arm records the launch on the bead, and the
   deferred-dispatch order's start slings it, counts each attempt, makes a
   failed one again on its next pass and asks a person at
   `GC_MAX_DISPATCH_SLING_FAILURES`. This change composes that arm: the filing
   writes it in the tracker's create.
4. **An order on the create.** Not used. A Gas City order can fire on
   `bead.created`, and could sling each new tracker. The pack owns the writer,
   and a writer the pack owns settles in its own act
   ([gctk-architecture.md](../../docs/gctk-architecture.md#writes-stay-native-and-pack-logic-reacts)),
   as the search for the tracker's first send found
   ([specs/tk-jmxx0vm](../tk-jmxx0vm/gas-city-search.md)). Such an order's
   sling could also fail, and nothing would make it again.
5. **The rig's default sling target.** Composed. `gc rig list --json` prints
   each rig's `default_sling_target` (`RigListItem` in `cmd/gc/cmd_rig.go` at
   70e9d041ee), the agent `inferSling1ArgTarget` in `cmd/gc/cmd_sling.go` sends
   a targetless sling of the rig's bead to, on that agent's default formula. The
   arm names that target and no formula, so each start pours the target's
   default, as the targetless sling did. `default_sling_targets`, a list a
   targetless sling picks from at random, is set by no rig in this city, so the
   filing reads the single target, and a rig that names none gets no tracker.

## What the change leaves in place

- **The send waits for a pass.** A tracker is sent on the deferred-dispatch
  order's next pass in its rig, at most its five-minute interval after the
  filing, where the sling sent it at once. The order runs in every rig.
- **A rig that names no default sling target.** Its filing files nothing and
  exits 1, since nothing could send the tracker. Every rig in the city names
  one, and the city's own store has held no tracker (census 2026-12-16: no bead
  there carries `failure_key`).
- **The arm's retirement.** The deferred dispatch residual retires once Gas City
  holds a poured workflow until its input bead is ready, and the arm then
  becomes a plain sling at arm time. A tracker's arm is there for the start's
  retry, which a plain sling would drop, so the warrant names that use, and
  its retirement keeps it until Gas City makes a failed dispatch again by
  itself.
