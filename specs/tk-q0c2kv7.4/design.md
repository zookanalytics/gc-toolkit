---
name: Closed runs leave the rig stores
description: How the pack's readers of closed run history stop needing Gas City to keep every run, and which Gas City retention route the city turns on once they do (bd-1.0.5 compatibility), measured on copies of the rig stores. Records the design decided on tk-q0c2kv7.4.
---

# Closed runs leave the rig stores

## What the operator approves

Each rig store keeps every closed run. In this rig's store they are 69% of all
bead rows, and the read behind the store's timeouts costs about 2 CPU-seconds
a call. Without them it costs about a quarter of a second. Approving this
design accepts the four calls below and releases the build (tk-q0c2kv7.5),
which changes the readers. Two mechanik beads follow it: the switch
(tk-q0c2kv7.7) and the delete of the rows already there (tk-q0c2kv7.8).

1. **The route is bd-1.0.5 compatibility**, one line in city.toml:
   `[beads] bd_compatibility = "bd-1.0.5"`. New runs are written without Dolt
   history, and Gas City's reaper purges a closed run row 7 days after it
   closed, unless an open bead depends on it. Review runs keep their blocks
   edge to their PR's bead. bd's `list` hides rows written that way unless
   it is asked to show them, so the build adds that flag where the pack lists
   runs without it. *Other course: split storage.* Its collector
   deletes a closed run 8 hours after the run's root was created. The split
   needs the city stopped, and it refuses this city while open work waits on
   an open run. It also refuses the cook that attaches a review run to its
   PR's bead, so review attachment would need a new design first.
2. **A review run's history lasts on its root.** The landing order copies
   each step's output onto the run's root once the step has closed, and the
   run's ending once the run has ended. The root lasts while the run is open
   and, after that, while the PR's bead is open. So the run's own steps, the
   landing order's breaker, the fresh look and the dismissal note still read
   the run once the purge has taken its steps. *Other course: the copy on the
   PR's bead.* That works under either route, but every read of that bead
   then carries every run's history.
3. **When a dispatch's earlier pour can no longer be proven, a person
   decides.** Once an attempt of Accept or deferred dispatch is older than the
   shortest time Gas City keeps a closed run, a pour its token search misses
   may have been removed, so the attempt goes to a person. *Other course: pour
   again.* That risks starting the accepted or armed work twice.
4. **The rows already there go once, by Gas City's own delete.** About a week
   after the switch, the mechanik runs `bd delete --force` over each closed run
   the purge's own rules would take. *Other course: leave them.* The store
   then keeps today's size and read cost, because the purge never reaches rows
   written before the switch.

The operator ruled once on a case of the same kind. In conversation tk-wt0t3kr
(2026-11-30T07:36:27Z, answering gate tk-ds8z6ut on PR #1762), they chose "A.
Keep one of the four keys, gc.takeaway_at, written with every headline, as the
sweep's mark" over "B. Keep the run-history design and patch each case",
saying: "I think this is reasonable. Not 100% convinced, but I think it's good
enough to move forward." That ruling covers that sweep only. Calls 2 and 3
apply the same choice, a lasting record over run history, to the readers here,
and approving this design is what makes them rulings.

## The evidence this design builds on

tk-b97lj65's report, in that bead's comment thread, holds the cause. Gas City's
collector reads only the graph store, which on an unsplit city is the city's
own store, so it never reaches a rig store. The report also holds the counts,
what a delete cascades to, and each reader by file and line. This design
measures only what the report leaves open. The measurements are under "Which
route, measured on copies", and their scripts and logs are in
`~/.cache/tk-q0c2kv7.4/` on the host.

## What each reader reads instead

The nine readers below need a closed run to last. The completeness check at
the branch's base (c4ffa4db8) used the self-review's method. It read every
`WithClosed` selection in `services/gctk`, 73 call sites, and every
`Matching(rootBeadKey)` site. It read the shell callers of run-lib's run
listing (`work-gate.sh`, `work-lib.sh` and `queue-priority.sh`), all of which
keep only live runs, and the prompt and skill text that names a molecule or
root. The nine are the whole list. The one `WithClosed` site added since the
report, in `session/detach.go`, reads a conversation bead, not a run.

| Reader | Reads today | Reads after the change | Record missing |
|---|---|---|---|
| Accept's `tokenRoot` (`recommendation/accept.go`), from `startAct.make` and `startAct.finish` | the root titled `accept:<token>`, closed runs included | the same search, and the acceptance's time, which Accept writes into its `gc.acceptance` record just before the sling | if no root is found and the acceptance is older than the bound below, or carries no time, Accept asks a person and does not sling again |
| Deferred dispatch's token lookup (`arm/start.go`) | the root titled with the arm's token, once `Attempts() > 0` | the same search, done before the hold check, and the attempt's time, which the arm writes with its count just before the sling | the same as Accept: an attempt older than the bound, or with no time, goes to a person, as the arm's cap does |
| `failedRuns` in the landing order (`pr/admit.go`) | each closed run's ending, read from the run's steps | the ending copied onto the run's root; the steps only for a run with no copy | a run with neither a copy nor steps is not counted as failed, so it cannot trip the two-failures breaker |
| `ReadLook` (`review/look.go`) | each earlier run's account, from `Converge` over its steps, and how a closed one ended, from `Ended` | the account `Converge` makes from the step outputs copied onto the root, and the ending copied there | the earlier run is listed with no account and no ending |
| `rulingsByAsk` (`pr/answer.go`) | the rulings in each run's steps | the rulings in the repair outputs copied onto each root | the run's rulings are left out of the dismissal note |
| `runFailed` in the PR status (`pr/prstatus/render.go`) | each run's root, for its status, head, target and close time (`runsOf` in `pr/prstatus/read.go`), beside the review result the PR's bead holds | the same, unchanged, since a run's root lasts while the PR's bead is open | — |
| The review-workspace reap (`assets/scripts/review-workspace.sh`, `bead_state`) | the run root's state; a workspace whose root is gone waits for the idle rule | the same, unchanged | — |
| The keeper's stalled-rebase lookup (`packs/gascity-keeper/agents/keeper/prompt.template.md`) | the ralph control bead found from `metadata.current_wisp` | the same, plus a sentence for a run that no longer resolves: no control bead is left to stamp, so the keeper records the abort on the bead it works | — |
| The gc-demo-script skill's molecule lookup (`skills/gc-demo-script/SKILL.md`) | `bd show` of the bead's `molecule_id` | the same, plus a sentence for a run that no longer resolves: the script is drawn from the bead's own record | — |

**The bound for the dispatch readers.** What triggers the action is this: a
missing root proves there was no pour only while every pour the attempt could
have made is still in the store. A pour made at the attempt's time stays at
least as long as Gas City keeps a closed run. That is `wisp_ttl` from the root's
creation in the store the collector reads (8h in this city). It is 168h from the
close in every store the reaper purges once bd-1.0.5 is on (`PURGE_AGE` in
Gas City's `reaper.sh`). The readers use the shorter of the two, `wisp_ttl`, in
every store. If the bound is longer than Gas City's real retention, a removed
pour gets poured again, which is the failure the bound prevents. If it is
shorter, a person is asked about an attempt that a search could still have
settled. No note in the six rig stores records an arm retired by a found
earlier pour ("an earlier attempt's pour … landed, so the arm retires"). The
question this design adds is therefore expected rarely. It can arise only
after a failed write or a crash between a pour and the clear that follows it.

Doing the lookup before the hold check closes a gap in deferred dispatch. Today
a hold that appears after a successful pour hides the pour from the lookup
until the hold clears, and by then the pour's root can be gone. A pour that
landed means the arm's work is done, whatever holds the bead.

**The review record.** The landing order reads each open PR's review runs
through the PR's blocks edges. On each pass, it copies onto each run's root
the output of every step that has closed since its last copy. That is the
step's `gc.output_json`, as `review.ReadRun` reads it from the step. On the
first pass that finds the run ended, it also copies the run's ending, which is
the `Ended` result. The readers need the outputs themselves. `Converge` makes
the account from the triage and repair outputs, and `rulingsByAsk` reads each
ask's rulings from the repair outputs. A copy of the `Converge` result would
not serve them, because its rounds keep each round's head, its must-fix count,
whether it went on and the findings that came back, but no ruling. Across the
20 review runs that had closed last in this rig's store on 2026-12-29, the
steps' outputs came to 0.4 to 45.8 KB a run, 8.9 KB on average. A pass comes
minutes after a step closes, far inside the 7 days a closed step stays. The copy is one key on the
root, declared in gctk's review domain. `review.ReadRun` reads each step's
output from the copy when the copy holds it, and from the step when it does
not, so a run with no copy is read from its steps, as today. A step's output
enters the copy once, after the step has closed and its output can no longer
change, so a reader never sees a copied output change. The copy is written
with `--set-metadata`, which bd resolves against the root's row inside the
write's own transaction. So the write keeps a key that Gas City sets on a live
root at the same moment, such as its outcome when the run closes
(`ResolveMergeOps` in bd 1.4.2's `internal/storage/issueops/update.go`). Once
a PR's bead has closed, the landing order copies nothing more for its runs,
because no reader of the copy reads a closed PR's runs.

Copying each step as it closes also keeps the history of a run that stays
open past 7 days, whose early rounds' steps the purge takes while the run is
still live. In this rig's store, none of 888 mol-pr-review runs had a step
closed more than 7 days before the run ended. But nothing would notice the
loss if one did, because `review.ReadRun`, `Converge` and the fresh look's
account of the rounds each pass over an iteration they find no output for.
With its first round gone, a run's account would not force the question it
owes when its must-fix findings have not fallen over two rounds, and the
look's output check would take a `continue` that names no rule. The output
check's record of earlier declines (`earlierDeclines`) and the dismissal note
would miss that round's rulings too. With the copy, a live run reads every
round it ran. The copy misses a step only if the landing order makes no pass
in the 7 days after the step closed. In that week the order also lands no PR
and pours no review run in the rig, so the stop shows on every open PR long
before a step's output is lost.

**The reap needs no change.** It takes a review's workspace on its next pass
after the run's root reads closed. The purge takes a closed root no sooner
than 7 days after its close, so a root is gone before the reap has seen it
closed only through the one-time delete. The reap's idle rule (`IDLE_AFTER`
in the script) then takes that workspace once it has sat unchanged that long.
Treating a gone root as ended would take it sooner, and would drop the idle
rule's guard for a workspace still in use.

**lifecycle.toml's gc.formula_name entry.** After the change, the landing order
reads `gc.formula_name` to tell a review run from other roots attached to a
PR's bead by a blocks edge, whether the run is live or ended. The entry is
rewritten to say that. It also says an ended review run stays readable while
the PR's bead is open, because bd's purge skips a closed row an open bead
depends on.

**Reads of live runs under bd-1.0.5.** Under bd-1.0.5, new run rows are
written without history, and bd 1.4.2 keeps such rows in its wisps plane
(`IsWisp` in its `internal/storage/issueops/helpers.go`). `bd list` hides that
plane unless it is given `--include-ephemeral` or `--include-infra`, whatever
else it filters on (`cmd/bd/list.go`). A probe on the copy found the same for
`bd list --id` and `bd list --parent`. `gc bd list` adds `--include-infra`
only to a list filtered on the molecule or wisp type (`rewriteBdWispTierArgs`
in Gas City's `cmd/gc/bd_wisp_tier.go` at c406dbf782). `bd ready` does return
no-history rows, because it hides only rows marked ephemeral
(`internal/storage/domain/db/ready_work_union.go` in bd 1.4.2), and `bd show`
and `bd dep list` reach them too.

gctk's ledger passes both flags on every selection except `Listed()`, whose
one caller, `reaction/sweep.go`, lists queued work beads. `run-lib.sh` passes
`--include-ephemeral` on each of its reads. Three places list runs with
neither flag, and each would miss every run poured after the switch:

- `doctor/check-root-advancing/run.sh` lists the open roots, the open steps
  and each root's closed steps. It would judge no new run and report each
  store healthy, so a stranded run would go unreported.
- `assets/scripts/run-cancel.sh`, on a run that has already ended, lists the
  members still open so that it can close them. It would find none, report
  that the run had already ended, and leave those members open.
- Step 5 of mol-polecat-work's self-review (`formulas/mol-polecat-work.toml`)
  has the agent list the loop's control bead to learn whether its attempt is
  the last. The list would answer nothing, so an agent on its last attempt
  could close a red iteration that it should decline.

Nothing else would notice any of the three, so the build adds
`--include-ephemeral` to each, the plane flag alone, as `run-lib.sh` passes
it. The census read every `bd list` call that names a run key, an id or a
parent in the pack's scripts, doctor checks, orders, formulas, prompts and
skills. The others select conversations, gates or work beads, whose storage
bd-1.0.5 does not change.

## Runs that closed before the change

A run poured before the switch keeps its storage, the history-backed table,
and the reaper's purge never reaches that table. Such a run stays readable
until the one-time delete removes it. Each reader treats it as follows:

- The breaker, the fresh look and the dismissal note find no copy on an
  earlier run's root unless the landing order read the run after the build
  went live. They read the run's steps, as today, and the PR status reads the
  run's root, as it always does. The one-time delete keeps every run an open
  bead depends on, which covers a PR's review runs while the PR's bead is
  open. So a run that a reader still needs keeps its steps.
- The dispatch readers apply the bound to every attempt. The one-time delete
  takes only runs whose root closed more than 168h before it runs, so it
  removes no root sooner than the bound allows. An attempt recorded before the
  build carries no time and counts as older than the bound.
- The reap reads a run as it does today, and its idle rule takes the
  workspace of a removed run. The keeper and the demo-script skill read a run
  that still resolves as today, and a removed run the way their new sentence
  says.

Turning the route on waits for one thing: the readers must be live. That means
the effort's PR (tk-q0c2kv7.2) has merged, the city's gctk is built from a
main that contains it, and the city's gc-toolkit checkout (`rigs/gc-toolkit`)
contains it too, since the city imports the pack's scripts, doctor checks and
formulas from that checkout. It does not wait for the PRs open at the build. Their
runs were poured before the switch, so the purge never reaches them, and the
one-time delete keeps the runs an open bead depends on.

## Which route, measured on copies

**How the copies were made.** Each rig store's Dolt directory was cloned with
APFS `cp -cR` between 08:27 and 08:33Z on 2026-12-29, while the live server
ran. Each clone was served by a private dolt 2.9.1 sql-server on
127.0.0.1:34999, or opened offline, and never through the live server.
`gc storage snapshot` could not make the copies, because its work and rig
copies need the city stopped. A whole-city copy was ruled out because the
rigs' `.beads` port files point at the live server. The cutoffs are the clone
time minus each route's retention. For the collector that is 8h, by the root's
creation. For the purge it is 168h, by each row's own close, skipping a row an
open bead depends on through parent-child, tracks or blocks. Each delete ran
in batches of 500 ids. After each delete the copy was flattened, by a soft
reset to its `gc-compact-base` tag and one commit, and collected with
`dolt gc --full`.

**This rig's store** has 112,793 bead rows. The collector's rule takes 77,466
of them (69%), in 10,071 runs, and touches 135,880 of 174,392 dependency rows.
The purge's rule takes 76,141 rows. No run in any store had to be skipped for an open member, and each delete left
no row of a deleted run behind. In this rig's store, no dependency pointed at a
missing bead afterward.

| Copy of this rig's store | Bead rows | Size on disk |
|---|---|---|
| As is, 6,145 commits | 112,793 | 888.6 MiB |
| Flattened and collected | 112,793 | 457.1 MiB |
| Collector's rule (split), flattened and collected | 35,327 | 134.5 MiB |
| Purge's rule (bd-1.0.5), closed input convoys also removed, flattened and collected | 23,633 | 140.8 MiB |

The read that times out is bd's one-id fetch of tk-ix3vsfk, from that bead's
replay. Its server CPU time was measured across five calls per copy, together
with `bd list --json --limit 50`, one copy after another under the same host
load (1-minute load 12 to 14):

| Copy | One-id fetch, CPU-s | List of 50, CPU-s |
|---|---|---|
| Every row, flattened | 1.76–2.24 | 2.07–2.41 |
| Purge's rule, convoys removed, flattened | 0.22–0.28 | 0.25–0.28 |
| Collector's rule, convoys removed | 0.17–0.21 | 0.17–0.22 |

Both routes cut the read by 88% to 91%. The purge's rule keeps a week of closed
runs, and the collector's rule keeps 8 hours, so the purge's copy keeps about
1,300 more rows, under 4% of what remains. It reads 0.03 to 0.11 CPU-s slower
per call than the collector's, a small part of the cut either way. Across the six rig stores, closed runs are 109,725 rows. The
stores take 2.04 GiB as is, 849 MiB flattened and collected, and 372 MiB once
the collector's rule has also run. From flattened to deleted and flattened, the gascity store falls by 20%, from
234.0 MiB to 187.5 MiB, and each of the four other rig stores by 60% to 72%.

**What else bd-1.0.5 changes.** A closed step of a run that is still open goes
7 days after the step closed. A probe on the copy confirmed this. Its runs
were an open root with a closed step, a closed root that an open bead blocks
on, and a closed root with nothing waiting, each closed 10 days before. The
reaper's purge took the step and the unwatched root, and it skipped the root
the open bead blocks on. `doctor/check-root-advancing` reads closed steps of an
open root, and it counts a run as started only once it reads one. A run still
stranded 7 days after its last step closed therefore drops out of the check's
report, after the check has reported it for that week. In this rig's
store, 16 of 10,044 runs had a step closed more than 7 days before the run
ended, and no run open at the copy had one, so this design builds nothing for
it. The second change is the list behavior described above. Run rows also stop
adding Dolt history, because their table is ignored by Dolt's commits.

**What else the split changes.** `gc storage preflight --split` ran on the live
city from 08:12:41 to 08:25:58Z on 2026-12-29. It is read-only and wrote
nothing, and it exited 1, meaning the split would refuse. It would move
graph, sessions, messaging, orders and nudges into a SQLite store at
`.gc/store`, and copy 8,923 infrastructure beads into it. It would drop three
cross-store tracks edges in the city's store and record them. Its block is the
rig scopes check: four open beads were each blocked by an open graph row,
three in this store and one in another rig's, and "a work store cannot hold a
cross-store gate". Beyond the preflight, a split city refuses
`gc formula cook --attach` onto a bead in the work store. That is how the
landing order pours a review run onto its PR's bead
(`services/gctk/internal/cli/prland.go`, the `Cook` call). Gas City's split
runbook also has `gc bd ready` and `gc bd list --ready` refused on a split
city.

**Recommendation: bd-1.0.5.** It is one line, it keeps the review attachment
working, and its purge never takes a closed row an open bead depends on. That
skip is what lets a review run's root carry the run's copied history. What the
split would cost instead:

- A new design for review attachment.
- A drain of open runs, or removal of their edges, before a stopped-city
  window.
- An audit of the pack's ready reads.
- The review record moved onto the PR's bead, since the collector deletes a
  closed root whatever depends on it.

## The split and the review run's blocks edge

The split is not the route, so nothing here is built. If it were chosen, the
rig import would refuse while any open bead is blocked by an open graph row,
and no flag lifts that check. The preflight's own fix is to finish or cancel
the run, or to remove the edge with `gc bd dep remove`. That means draining
every live review run before the window. After the split, a review run poured
onto its PR's bead is refused at the cook, and a dependency edge between the
stores is never written. So the blocks edge could not exist for a run poured
after the split, and the landing order would need a way other than that edge
to hold a PR while its review runs. Gas City tracks the cross-store
membership edge that would allow the attachment as ga-2orlf. At c406dbf782 it
has not landed. This was not measured beyond the preflight, because the route
does not need it.

## What removes the rows already there

The mechanik runs the one-time delete (tk-q0c2kv7.8) about a week after the
switch (tk-q0c2kv7.7). By then, most runs that were live at the switch have
closed and passed 168h. Rows still kept at the delete stay in the store, and
nothing later removes them. That leftover is fixed at the delete and does not
grow, because every run poured after the switch is in the purged table. In
this rig's store, 7 closed run rows older than a week had an open bead
depending on them at the copy.

The delete takes each closed run, which is its root, every bead whose
`gc.root_bead_id` names the root, and their parent-child children, when all of
these hold:

- its root closed more than 168h before the delete;
- every member is closed;
- no open bead depends on the root or a member through parent-child, tracks
  or blocks.

These are the purge's own skips, applied to the history-backed table the purge
does not read. Each run goes in one `gc --rig <rig> bd delete <ids> --force`,
which is the call Gas City's collector makes for a run it removes. It drops
the run's dependency rows in both directions, its events, labels and comments.
It rewrites text references to the deleted ids in directly connected beads as
`[deleted:<id>]`, and it leaves any dependent outside the run without its edge.

The copies show the delete is safe. A batched delete of the collector's set
on this rig's store took 75 seconds. It left no row of a deleted run behind
and no dependency pointing at a missing bead. On the purge's copy, one
`bd delete --force` of 500 run ids took 18 seconds. It left no dangling
dependency and rewrote text references in 2 beads. Its ids were the first 500
of the set, which cut runs apart, so its 428 orphaned dependents are siblings
inside those runs, a case a whole-run call does not have. A single delete of
all 77,466 rows crashed dolt 2.9.1 with an index-out-of-range panic in its
foreign-key cascade, and the delete rolled back. The delete therefore never
takes more than 500 ids in one statement. The store shrinks at the next
flatten and collection in the weekly Dolt window.

## The input convoys

Input convoys need no retention of their own. After the collector's rule ran,
this rig's store held 13,515 closed input convoys and 171 open ones. 13,019 of
the closed ones track a closed bead. Removing them did not move the read
measurably: with convoys kept, the purge's copy read at 0.19 to 0.30 CPU-s,
against 0.22 to 0.28 with them removed. New ones arrive more slowly than
before. The store's synthetic convoys by month of creation were 2,081 in
September, 6,633 in October, 3,182 in November and 650 in December up to the
29th. At December's rate, 13,000 more take about a year and a half. If they
did start to cost, the read's CPU time and the store's size would show it.
The readers of a convoy read a live bead's convoy: run-lib's lookup of a run
by its input convoy, the work gate's convoy comparison, and the queue
priority's write. Nothing reads a closed one. Gas City's docs at c406dbf782
give no reason for keeping a closed input convoy, and no route removes one.
The one-time delete leaves them.

## Order and who does each part

1. The build (tk-q0c2kv7.5, a polecat) changes the readers in gctk and the
   text the table names, and lands on integration/tk-q0c2kv7.2. Its parts:
   - **The review record.** The landing order copies each closed step's
     output onto its run's root, and the ending once the run has ended.
     `review.ReadRun` reads a step's output from the copy when the copy holds
     it, and from the step otherwise. The
     readers of the copy treat a run with neither copy nor steps as the table
     says. Tests build their fixtures from real review run beads. The copy's
     warrant lands in `docs/warrants.md`, as "The Gas City search" says.
   - **The dispatch readers.** Accept records its acceptance's time. The arm
     records its attempt's time and does its lookup before its hold check.
     Both apply the bound. The warrants "Accept's lock" and "Deferred dispatch
     residual" in `docs/warrants.md` gain the retention the bound rests on,
     and their Verified lines are stamped again.
   - **The live-run lists.** The list reads named under "Reads of live runs
     under bd-1.0.5", in the doctor check, `run-cancel.sh` and the self-review
     step, gain `--include-ephemeral`. The step's edit touches the warrant
     "The work formula's overrides", whose Verified line is stamped again.
   - **The small readers.** The keeper prompt and the gc-demo-script skill
     each get their sentence. The `gc.formula_name` entry in
     `lifecycle/lifecycle.toml` is rewritten.
2. The effort's PR (tk-q0c2kv7.2) carries the build to main.
3. The mechanik makes the city.toml edit (tk-q0c2kv7.7). It is blocked by
   tk-q0c2kv7.2, and its hand-off to the mechanik is armed behind that block.
   The edit is the mechanik's under docs/authority-map.md, "Edit the town
   repo". Before editing, the mechanik confirms that the city's gctk and its
   gc-toolkit checkout both carry the build.
4. The mechanik runs the one-time delete (tk-q0c2kv7.8). It is blocked by
   tk-q0c2kv7.7 and runs about a week after that edit lands.

The split needs no bead, because it is not the route. Nothing goes upstream:
the re-check below found no fault.

## The Gas City search

This design accommodates Gas City's retention and adds two records the readers
keep: the review copy on a run's root, and the time in the acceptance and in
the arm's attempt. Before choosing them, it looked for each primitive below at
upstream c406dbf782, committed 2026-12-29T07:12:48Z.

- **A retention route that reaches rig stores.** `BDCompatibility` in
  `internal/config/config.go` documents bd-1.0.4 and bd-1.0.5. Under bd-1.0.5,
  `defaultBeadStorage` in `cmd/gc/bead_policy_store.go` gives the workflow
  policy no-history storage. `isWorkflowPolicyMetadata` gives that policy to a
  root (`gc.kind=workflow` or the graph.v2 contract) and to a step (a
  `gc.root_bead_id`). The reaper's `reap_scope_purge` in
  `internal/bootstrap/packs/core/assets/scripts/reaper.sh` purges the wisps
  plane at `PURGE_AGE`, 168h by default, in the city's scope and in each rig's
  scope. bd 1.4.2's `bd purge --help` states the skips the probe confirmed.
  This is the route the design turns on.
- **A narrower route, for runs alone.** `compatibleBeadPolicyStorage` refuses
  any storage but history for the workflow policy under bd-1.0.4, so
  `[beads.policies.workflow] storage = "no_history"` is not available without
  bd-1.0.5. `BeadPolicyConfig.DeleteAfterClose` is honored only by
  order-tracking retention. Its one caller is
  `orderTrackingRetentionPolicyForConfig` in `cmd/gc/order_dispatch.go`, so no
  per-policy delete exists for workflow beads.
- **A delete for the rows already there.** The collector deletes a run's
  ownership closure with one `bd delete … --force` (`cmd/gc/wisp_gc.go`, at
  the closure delete), but it reads only the graph store. It ages a run by
  its root's `CreatedAt`, and it ignores blocks and waits-for edges.
  `bd purge` reads only the wisps plane and ephemeral rows. `bd prune` selects
  closed beads by age or id pattern, and has no way to select runs from work
  beads that share their id shape. So the one-time delete applies the purge's
  skips and calls `bd delete --force` per run, as the collector does.
- **A lasting record of a review run.** bd 1.4.2's `bd mol squash` collects a
  molecule's ephemeral children (`Ephemeral=true`) into a text digest.
  bd-1.0.5 writes steps with no history, not as ephemeral rows, and the
  readers need each step's structured output, not a digest, so squash does
  not cover it. Gas City's keys on a run (`gc.outcome` and `gc.final_disposition` on its
  loop bead, and `gc.output_json` on each step) live on the steps that the
  purge removes. Only the root lasts, and only while an open bead depends on
  it.
- **A list that shows no-history rows.** `gc bd list` widens only a list
  filtered on the molecule or wisp type, so that every other list returns
  what it returned before (`rewriteBdWispTierArgs` in
  `cmd/gc/bd_wisp_tier.go`, and the passthrough's help in `cmd/gc/cmd_bd.go`).
  bd's own way to show the plane is `--include-ephemeral`, which the build
  passes where the pack lists runs.
- **An idempotent sling.** `gc sling --json` prints the root it poured, as
  `workflow_id` or `molecule_id` (`slingJSONResult` in `cmd/gc/cmd_sling.go`).
  It prints that only for a sling that succeeds, because an error returns
  before `writeSlingJSONResult` runs. Recording the id would be one more write
  after the pour. The token search answers only an attempt in which no write
  after the pour landed. In such an attempt, Accept or the arm stopped after
  the pour, or its write after the sling failed, or the sling poured and then
  exited non-zero, so it printed no id. The returned id settles none of those
  cases. Gas City's launch check refuses a second launch of a formula at a
  bead only while a root an earlier launch poured is live.
  `checkLegacySourceWorkflowConflict` in `internal/sling/sling_core.go` reads
  the live roots, and its convoy lookup, `liveConvoyTrackedWorkflowRoots` in
  `internal/sling/sling_attachment.go`, skips a root whose status is terminal.
  No `gc sling` flag names a caller's key, or an earlier root by its title.
  Once the earlier run has closed, a second launch pours again. So the token
  search stays, and the bound decides when its answer is trusted. This checks
  the evidence of the warrants "Accept's lock" and "Deferred dispatch
  residual" again at this commit, and the build stamps their Verified lines.
- **The split.** `cmd/gc/formula_cook_attach_class.go` refuses `--attach`
  onto a work-resident bead on a split city, naming ga-2orlf.
  `cmd/gc/bd_split_judges.go` states that "a dependency edge across stores is
  never written". The preflight's rig scopes block is the runbook's
  rig-scopes row in `docs/runbooks/split-storage-classes.md`.

The reason Gas City gives for its behavior holds here. The bd_compatibility
doc says bd-1.0.4 "keeps claimable work history-backed and avoids bd
ready/list flags that are unavailable or incomplete in bd 1.0.4". This city
runs bd 1.4.2, whose list and purge flags the probe exercised. The collector's
reach is the graph store by design, and an unsplit city's graph store is the
city's own. The behavior has no fault, so no bead goes upstream.

The review copy is a pack noun. It is a record the pack keeps because Gas
City's retention removes the run's own, as the Handled mark is
(`docs/warrants.md`, "Handled mark"). The build lands its warrant in
`docs/warrants.md`. The warrant stands in for a lasting record of a run's
step outputs and its ending. Its evidence is the lasting-record bullet above.
It retires when Gas City keeps a run's step outputs and its outcome past its
steps, such as on the root or in a structured digest that covers no-history
steps. The times add no noun. They
extend the pour-once launch that the warrants "Accept's lock" and "Deferred
dispatch residual" stand in for. Each of those warrants gains Gas City's
retention as the reason its token search is trusted only within the bound.
