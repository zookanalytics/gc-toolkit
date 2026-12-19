---
name: Gas City search — gctk bead wait
description: The record, for tk-xecm6uv.1, of the Gas City and bd primitives searched before gctk bead wait was built, why none covers making a bead wait on other work with what happens once it lands, the verb's answers from its caller's seat, and the records for the Gas City behaviors the verb accommodates, bd's edge into another store that holds nothing and a run already poured that reads no wait, read at gastownhall/gascity upstream 3c50c8bcfa and beads v1.3.4. Read it when reviewing the verb's surface, or before moving a wait, its arm or its other-store gate onto a native primitive.
---

# Gas City search: gctk bead wait

The verb is `gctk bead wait <bead> --for <bead> --then start|placement|close`.
Its one act is the one the operator answered "go" to on 2026-11-29: the agent
says which bead waits, on what, and what happens once that lands, and the
command finds out the rest. Gas City is read at gastownhall/gascity upstream
`3c50c8bcfa` (committed 2026-11-29T16:51:21Z), and bd at beads `v1.3.4`, the
module Gas City depends on and the version of the city's bd build.

## What the act needs

Making the wait is one native write in every state. What the act needs beyond
it depends on the bead, and each part is what an agent was taught to look up
before it chose a command:

- **start**: the arm's own admission decides (`arm.Arms.Admit`, the checks
  `gctk bead arm` makes, with nothing written). Where it refuses because
  something else already sets where the bead goes, a route, a claim, an arm
  for another target or formula, a PR the bead owns or a status other than
  open, the bead needs nothing more, and neither does a bead a live run of
  `mol-polecat-work` works. The whole wait is made under the bead's dispatch
  lock (the accommodation below). A live run of another formula needs stopping
  first, since that run's first step does not hold a bead that still waits,
  unless the bead owns a PR open on the record, whose merge the wait holds
  while the run, such as the PR's review, goes on. Any other bead the arm
  takes needs a dispatch that waits for its blockers, and only when intake
  admits it (`docs/steering.md`, "The intake rule").
- **placement**: the bead carries `hold:mayor`, with a note that says why. A
  bead the arm its placement sets would refuse has no placement left.
- **close**: on a bead the arm takes, the close brief the validating closer
  checks, the closer's dispatch for once the wait lands, and the lift of every
  spelling of `hold:mayor`, which would keep that dispatch from firing.
- **A bead whose course is set already**: nothing more under start or close,
  since the wait holds what is left of it. The refinery takes up no bead its
  own wait holds (`refinery.Search.Next` in gctk), the landing order merges no
  PR whose bead such a wait holds (`pr.KindWait`), and bd refuses the close of
  a bead a wait holds. A landing the refinery took up before the wait goes on.
- **A bead in another store**: a wait that holds.

## The primitives searched

- **bd's `dep add`** (`cmd/bd/dep.go`, the add command). It writes a `blocks`
  edge in every state of the waiting bead and refuses a wait from a parent onto
  its own descendant. It reads nothing of the outcome: it sends, holds and
  arms nothing. Onto a bead in another store it exits 0 and holds nothing
  (below). The verb writes its edge through it, by the ledger's `AddBlocker`.
- **bd's external references** (`bd dep add <id> external:<project>:<capability>`,
  `cmd/bd/dep.go`). They block a bead until a capability ships in a project
  the store's `external_projects` config names, resolved when bd reads the
  bead. No store in the city configures `external_projects` (each store's
  `.beads/config.yaml`, read 2026-11-29T23:04Z), and a reference names a
  capability, not a bead, so it does not cover a wait on a bead in another
  store as the city is set up. It sends, holds and closes nothing either.
- **`gc sling`** (`cmd/gc/cmd_sling.go`, and `validateExistingBeadInQuerier` in
  `internal/sling/sling_core.go`). It pours at once, and no flag of it waits
  for a bead's blockers. Upstream tracks that gap as open P1 bugs, #7163, whose
  fix is the open PR #9406, and #8832, whose fix was the open PR #8834, all four
  open on 2026-11-29. #8834 closed unmerged on 2026-12-17, and the open PR
  #9666 supersedes it (the fix at the source, below). Until one lands, the
  pack's arm stands in for that
  dispatch ([warrants.md](../../docs/warrants.md#deferred-dispatch-residual)),
  and the verb's `start` and `close` arm through it.
- **`gc session wait --on-beads <ids>`** (`newSessionWaitCmd` in
  `cmd/gc/cmd_wait.go`). It registers a dependency wait for a session and
  delivers a note to that session once the watched beads close. It holds no
  bead and starts no work, and it needs a session kept to hear the note, which
  is what deferred dispatch exists to avoid.
- **The core pack's `cascade-nudge-on-blocker-close` order**
  (`internal/bootstrap/packs/core/assets/scripts/cascade-nudge-on-blocker-close.sh`).
  It nudges the assignees of a closed bead's dependents and pours nothing.
- **Gas City's hold labels.** `hold:mayor` is a label, written and removed
  with `gc bd update --add-label` and `--remove-label`, and Gas City reads it in
  any spelling while bd removes only the exact text. No native write both makes
  a wait and holds the bead or lifts its hold, as the placement's search found
  ([the search](../tk-1tfzr71.226/gas-city-search.md#place-gc-sling-and-the-deferred-dispatch-arm)).
- **A check once a bead lands.** Nothing in Gas City or bd checks a bead against
  a brief once the work it waits on lands. The validating closer,
  `mol-validate-close`, is the pack's, and the verb arms it.

None covers the act. The verb composes them in one order, each write taking its
exit: the edge through the ledger, then the arm through the arm's own write,
the placement's label and note through the hold's write, the close brief and
the lift through bd, and the gate through `human-gate.sh`.

## The caller's seat

The verb's caller is an agent making a bead wait, taught by the waits skill and
the skills and fragment that send it there. The other commands it could run for
the same act are `gc bd dep add`, `gctk bead arm`, `gc bd update` with
`--add-label hold:mayor`, `--append-notes` for a close brief or
`--remove-label` for each spelling of the hold, and `human-gate.sh` for a bead
in another store.

1. **What the caller must know to choose it and use it:** that the bead waits
   on another and what should happen once that lands, and the facts only it
   holds: that the operator routed the work in a sitting, the close brief, why
   the bead waits, and where a start goes when not to the rig's polecat pool on
   its default formula. Each is a flag.
2. **What the command finds out itself:** what the code that does the
   outcome's act answers for the bead, the arm for a start or the validating
   closer's check, which says whether something else already sets where it
   goes, whether a live run of `mol-polecat-work` works it or a run of another
   formula would go on past the wait, whether it carries `hold:mayor` in any
   spelling, whether it is the other's parent or member, an epic, which nothing
   sends and whose work waits by a park, or linked to it by another edge,
   whether intake admits it by its row, and whether the two beads are in one
   store. Once the wait is written, the command reports what the city's
   readers answer for the bead: `gctk bead holds`, the deferred-dispatch
   start's dry run for an armed bead, the landing order's own waits on a PR
   open on the record, and the dispatch holds it carries.

Other verbs make a wait inside an act of their own, and each is its caller's one
command for that act: a park (`gctk bead park --waiting-on`), a headline
(`gctk bead takeaway --waiting-on`), a first reaction's exit
(`gctk reaction dispose --waiting-on`) and a sitting's sign-off
(`converse-signoff.sh --waiting-on --close-brief`). The waits skill teaches
`gctk bead wait` alone for this act, with `gc bd dep remove` as the release,
and so do converse-edit for a sitting's subject, whatever its state, and the
integration-effort recipe for a summary task that a bead joining late must
hold.

## The name

Gas City's word for a dependency wait is `wait`: `gc session wait` registers
one for a session. `gctk bead wait` is the same meaning for a bead, under the
`bead` noun, and no bd command is named `wait`. The bead waited on is
`--for`, because `--on` names the formula a bead pours on `gctk bead arm`,
`gctk bead place` and `gc sling`, which `--then start` also takes.

## The accommodation: an edge into another store

bd's `dep add` onto a bead in another store exits 0, prints that the dependency
was added, and holds nothing. The verb refuses to write such an edge and waits
on a human gate in the bead's own store instead, which asks a person to clear it
once the other bead closes, so this is an accommodation of a Gas City behavior.

**bd's reason.** The add resolves the target through bd's prefix routing, and
when that fails and the two ids' prefixes differ it keeps the raw id
(`toID = dependsOnArg` in the add command), where the same failure with one
prefix is refused as `resolving dependency ID`. Either way the edge is written
in the waiting bead's database, whose blocked rule reads only its own beads.
The comment on `warnDroppedDepEdges` in the same file records the same gap for
`bd link` across databases (bd-mtla) and answers it with a stderr notice on
`bd dep list`, not on the add. bd gives no reason for the edge to hold.

**Measured here, 2026-11-29**, with the city's bd, `bd version 1.3.4
(7ef2fd05e+patched)`, on scratch stores set up as the city's are:

- Every store of the city carries a `.beads/routes.jsonl` that maps each
  rig's prefix to its store. With that routing between two scratch stores,
  `bd dep add zz-4of yy-8rd --type blocks`, `yy-8rd` an open bead of the other
  store, exited 0 and printed `✓ Added dependency: zz-4of (...) depends on
  yy-8rd (blocks)`. Then `bd ready --json` listed `zz-4of`, `bd blocked --json`
  did not, and `bd show zz-4of --json` did not name `yy-8rd`.
- With no route to the other prefix, `bd dep add zz-54m ot-far1 --type blocks`
  did the same.
- At 23:01Z the city's seven stores held 1,381 live beads and no live
  `blocks`, `conditional-blocks` or `waits-for` edge across two id prefixes,
  read from each store's listing, which carries every edge (one store alone
  carries 867 live wait edges). The pack's writers refuse such an edge before
  bd sees it: the ledger's `AddBlocker`, `gctk bead arm` and, before this
  change, the waits skill's prefix test.
- 16 human gates under a `waits-for-<bead>` key had been filed across the rigs'
  stores, open or closed, the gates a wait on a bead in another store files.

**The fix at the source** is for bd's add to refuse a target its database does
not hold, unless it is an `external:` reference, with the error the one-prefix
case already gives, about ten lines in `cmd/bd/dep.go` and a test. It is filed
as upstream finding tk-s2m9tee. It would make the wrong edge fail loudly, and
the verb's gate would still be the way a bead waits on one in another store,
since a wait that holds across two stores would need bd's blocked rule to read
other databases. bd is no rig's software in this city, so the fault is bounded
where it arises, in the pack's one edge writer, and the gate a person clears is
what the city does for such a wait today.

## The accommodation: a run already poured

Gas City does not hold a poured workflow's steps until its input bead is ready,
so a wait written onto a bead whose run is already poured holds that run only
where the run's own formula reads the wait. `mol-polecat-work` does: its
load-context runs `work-gate.sh`, which ends the run on a bead a wait holds and
arms the bead to be sent again once nothing holds it. The verb takes a live run
of that formula as a start that waits. A live run of any other formula goes on
past the wait, which then holds only what is left of the bead's course that
reads a wait. On a bead that owns a PR open on the record, that is the PR's
merge, which the landing order does not make while a wait of the bead's own
stands (`OwnWaits` in `services/gctk/pr/pr.go`), so the verb takes the wait
alone there, and the run, such as the PR's review, goes on. On any other bead
it refuses the run with nothing written, and names both ways on: the stop and
the command to run again, or the work filed again as a new bead that waits. So
this is an accommodation of a Gas City behavior.

A run about to be poured does not meet it. The deferred-dispatch start reads
what holds an armed bead once more under the bead's dispatch lock, and sends
the bead only when nothing holds it then, so a wait written before the start
takes the lock holds the bead. The verb makes its whole wait under that lock,
from its first read of the bead to its last write, so a start that held the
lock first has sent the bead, and the wait's read finds its run, and no start
sends the bead between that read and the wait's last write
(`docs/deferred-dispatch.md`, "The dispatch lock and the time bound"). The lock
is the arm's own, and it retires with the arm.

**Gas City's reason.** It gives none. Upstream tracks the behavior as two open
P1 bugs: gastownhall/gascity#8832, native execution admission loses current
input readiness, whose fix is the open PR #9666, and #7163, a formula slung
onto a blocked bead runs before its blockers close, whose fix is the open PR
#9406. They are the gap the Deferred dispatch residual warrant in
`docs/warrants.md` records, read open and unmerged at gastownhall/gascity main
12c515e49aa5 on 2026-12-19. PR #9406 copies the bead's blocking edges onto its
workflow at the launch, and its Limitations section says "a blocker added to B
later holds only B", which is this case.

**Which formulas read the wait**, read from each formula's step text with
`gc formula show <name> --json`: of the formulas `gc formula list` names, only
`mol-polecat-work`'s load-context runs `work-gate.sh` or `gctk bead holds`. A
live run of a formula with no load-context step is refused as any other live
run that would not wait, except a first reaction's (`mol-first-reaction`),
which triages the bead and works none of it, so the verb passes over it.

**How often the fault fires here**, measured on 2026-12-14 from 02:24Z to
02:50Z over the six rig stores `gc rig list` names. The city's own store holds
no workflow root. The census read three things:

- Every workflow root, live or closed, with `gc bd --db <store> list
  --metadata-field gc.kind=workflow --all --include-ephemeral --limit 0
  --json`: 13,943 roots, poured from 2026-04-29 to 2026-12-14.
- The bead each root works, named as `waits.RunsOf` names it: its input
  convoy's one tracked member, else its `gc.var.issue`.
- Every edge on those beads, with the edge's own creation time, from
  `gc bd dep list <ids> --json`, and each blocker's status, close time, type
  and creation time, from `gc bd show <ids> --json`.

A wait is a `blocks`, `waits-for` or `conditional-blocks` edge onto a bead of
the same store. A run was poured onto a held bead when such an edge is older
than its root and its blocker was still open at the pour. A run met a late
wait when such an edge was written while its root was live, onto a blocker
open at that moment. A wait on other work is one whose blocker is none of
these: a human gate, a convoy, the run's own root or one of its steps, or a
bead created after the run began, such as the run's own review ask, child or
finding.

The census read the runs of every formula but `mol-polecat-work` and
`mol-first-reaction`: 9,128 of the roots, 8,002 of them with a bead the census
could name. The refusal covers the runs among them whose bead owns no PR open
on the record. Among those 8,002:

- **No run was poured onto a bead that a wait on other work held.** 322
  review runs (`mol-pr-review`) were poured onto an anchor already held. Each
  anchor was held by the PR's own review ask (316 runs), a review finding or a
  conversation on the PR. A review run is poured to take up its asks, and a
  conversation holds the PR's merge, not its review. One run of the retired
  `mol-review`, on 2026-10-25, was poured onto a bead a visit record held.
- **No run went on past a late wait on other work.** Such a wait was written
  during 10 runs, 12 edges in all. On four validating-closer runs
  (`mol-validate-close`), the run's own session wrote the wait, and the run
  closed within two minutes. On a fifth, mechanik wrote it, and the run was
  cancelled 94 seconds later. Each of those five beads closed only after its
  blocker had, or is open still beside it. On five review runs, from
  2026-11-20 to 11-22, the blocker was a review finding filed minutes before
  the run, and it closed when the run did.

So the fault has not fired on a run the refusal covers. It does fire on polecat
work, the one formula whose first step reads the wait: 22 of 3,690 polecat runs
with a named bead were poured onto a bead that a wait on earlier work held.

A review run's input convoy tracks the PR's anchor, and the anchor owns a PR
open on the record, so the verb takes a wait on the anchor alone while its
review runs: the review goes on, and the PR does not merge until the work it
waits on lands. The census found no wait on other work written onto an anchor
during its review, apart from the review's own findings.

The record cannot reconstruct three things:

- An edge removed since it was written leaves no row, so a wait that was
  written and then removed is not counted.
- 1,126 of the covered roots name no bead. 853 are runs of formulas that work
  none, such as the feedback miner's, and 149 name no formula. 119 review runs
  carry neither an input convoy nor an issue, and the input convoy of 2 more
  review runs and 3 design convoys tracks no bead.
- A root a store purged is not counted.

**The fix at the source** is those two upstream PRs, and the upstream finding
tk-zhc0s0z carries them. Their sizes, read with `gh api` on 2026-12-19, with
both PRs open and unmerged:

- #9666, at 1439a13b1c95, supersedes #8834, which closed unmerged on
  2026-12-17 at 4bae2f222c0b. It adds one read-only predicate,
  `readywork.InputAdmission`, which withholds a native workflow's step from
  ready reads, controller demand, the ready API and `gc hook --claim` while an
  open member of the workflow's input is held, an unreleased prerequisite
  among the holds, so it holds a run past a wait written after the pour. It
  changes 34 files, 4,012 lines added and 132 removed. Of those, 1,659 added
  and 124 removed are Go in 19 files under `cmd/gc`, `internal/readywork`,
  `internal/api` and `internal/convoy`. Tests add 2,336 lines and remove 8 in
  11 files, and the other 4 files are Bazel build files and a test resource
  count. Its Known limits say plain `gc hook`, without `--claim`, still lists
  a held step.
- #9406, at 4b44c124550f, holds a graph workflow slung onto a bead that is
  already blocked. It changes 28 files, 3,143 lines added and 156 removed. Of
  those, 840 added and 148 removed are Go in 13 files under `internal/sling`,
  `internal/dispatch`, `internal/graphv2`, `internal/molecule` and `cmd/gc`.
  Tests add 2,288 lines in 10 files, and 5 files are Bazel build files.

Once Gas City holds a poured workflow's steps until its input bead is ready, a
wait holds any live run, and the verb takes the wait alone on a bead any live
run sends, as the warrant's Retires when says. The pack-side gate that finding
keeps as an idea, `work-gate.sh` in `mol-design-convoy`'s load-context, is not
built, and the refusal leaves it unbuilt: the verb makes no wait that such a
run would pass.
