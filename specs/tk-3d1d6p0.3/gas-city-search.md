---
name: Gas City search — accepting a question's one recommendation
description: The search for the bd and Gas City primitives behind the surface the design for tk-3d1d6p0.3 adds (the gc.recommendation record on a bead, gctk bead recommend, gctk bead accept, and the board's POST /helm/accept), read at bd v1.4.0 and Gas City upstream main 796fdf1c36, with the record of the Gas City fault that Accept's read of what holds a bead works around. Read it to check what the design composes, why each new element exists, and what retires that read.
---

# Gas City search: accepting a question's one recommendation

The design ([design.md](design.md)) adds these elements:

- `gc.recommendation`, a metadata key on a bead;
- `gctk bead recommend`, which writes it;
- `gctk bead accept`, which moves from `gctk reaction accept`;
- `POST /helm/accept`, the board's route to it.

It retires the bead keys `gc.recommended_formula` and
`gc.recommended_formula_dispatched`, and
`converse-invalidate-recommendation.sh`. Each section below names a need, the
primitives searched for it, and what they leave. Section 3 also holds the
record of the fault in `gc sling` that Accept's read of what holds a bead works
around. bd is cited by symbol at v1.4.0, the version the city runs, and Gas
City by symbol at upstream main 796fdf1c36.

## 1. Recording the operator's yes

**Searched.**

- bd's `gate resolve` (`gateResolveCmd`, `cmd/bd/gate.go`) closes a gate with
  `--reason` as its close reason, and its help says it "is equivalent to
  'bd close <gate-id>'". It calls the store's `CloseIssue` with the reason.
- Gas City's `gc bd` passes `gate resolve` through as an allowed write, "closes
  a gate" (`bd_split_allowlist.go`, `cmd/gc`).
- Gas City's supervisor API has no route of its own for a gate. Its bead close
  route, `POST /v0/city/{cityName}/bead/{id}/close`
  (`supervisor_city_routes.go`; handler `humaHandleBeadClose` in
  `huma_handlers_beads.go`, `internal/api`), stamps the reason it is given and
  closes the bead through the store, and `BdStore` forwards the reason to bd's
  close (`internal/beads/bdstore.go`). It refuses a row Gas City owns, such as
  a session or a message (`genericRefused`, `internal/api`), and a task that
  fails the work-record close contract (`Gated`, `internal/workrecord`). A
  human gate, whose type is `gate`, is neither.

**Covers.** The record of the yes: the gate's resolve reason, written by bd's
gate resolve. Accept composes it unchanged.

**Leaves.** None of them knows which answer is the question's recommendation,
or starts the formula a yes to it needs. So `gctk bead accept` stays a verb,
under the defense today's `gctk reaction accept` row gives in
docs/gctk-architecture.md.

## 2. Recording one recommendation on a bead

**Searched.**

- bd's fields on an issue (`Issue`, `internal/types/types.go`). Its text
  fields, description, design, `acceptance_criteria` and notes, hold prose. A
  gate's own fields, `await_type`, `await_id`, `timeout` and `waiters`, say
  what it waits for and whom it tells when it clears.
- bd's metadata, which takes any JSON value under any key through
  `bd update --set-metadata`, and Gas City's `gc bd`, which passes that write
  through.
- Gas City's durable waits (`GET /v0/city/{cityName}/waits` and
  `/wait/{id}`), which its route table files under "Durable session waits
  (session coordination-class)": what a session waits on, not a question a
  bead puts to a person.
- `POST /v0/city/{cityName}/session/{id}/respond`, "Respond to a pending
  interaction", which answers a session's pending prompt, not a bead.

**Leaves.** No field or route holds "the one course recommended for this
question, and the formula a yes to it starts". The pack's own key,
`gc.recommended_formula`, holds a formula's name, with no sentence to show and
no question whose close ends it. So the record is bead metadata,
`gc.recommendation`, which gctk's ledger declares, with gctk its only writer.
`gctk bead recommend` stays a verb because the native metadata write takes any
value and checks nothing. The verb checks that the question is an open human
gate that blocks the bead and no other open bead, that the formula resolves,
that every var it requires with no default is given, and that a bead whose
recommendation has a formula carries no route or arm. Then it writes the
record in one write.

## 3. Starting work on one answer and not another

**Searched.**

- bd's `blocks` edge releases the bead it holds when the gate closes, whatever
  the answer.
- bd's `conditional-blocks` edge ("B runs only if A fails",
  `DepConditionalBlocks`) releases only when the blocker's close reason
  contains one of `FailureCloseKeywords`, such as "rejected", "abandoned" or
  "canceled" (`IsFailureClose`, `internal/types/types.go`). It keys on words in
  the answer, so the wording of a yes could release the wrong work, and it
  answers to a failure, the opposite of a yes.
- bd's `approved-by` and `validates` edges are associations: they hold nothing
  (`AffectsReadyWork`, `internal/types/types.go`).
- `gc sling` refuses a second launch of a formula at a bead only while the
  first root is live, and no flag checks an earlier root by a caller's key
  ([the search for today's Accept](../tk-1tfzr71.226/gas-city-search.md#accept-gc-slings-launch-lock)).
- `gc sling` reads a bead's dependencies before it launches only to refuse a
  cycle (`DetectCycle`, which `preflight` in `internal/sling/sling_core.go`
  calls), and launches on a bead that still waits.
- bd's blocked set says what holds a bead out of `bd ready`, its own waits
  and a wait it inherits through a parent alike, and bd's `blocked` lists it
  (`blockedCmd`, `cmd/bd/ready.go`). gctk's waits domain reads that listing
  through `gc bd blocked` and computes no wait itself (`gctk bead holds`).

**Leaves.** Nothing starts work on one answer of a gate and not on another. So
`gctk bead accept` slings the formula itself, and only once the gate took its
own answer, under the lock today's Accept holds
([warrants.md](../../docs/warrants.md#accepts-lock)). Because the sling
launches on a bead that waits, Accept slings only while nothing but its
question holds the bead, by bd's blocked set as the waits domain reads it. A
recommendation with no formula composes the wait the bead already has, a
`blocks` edge and what it releases, and adds nothing. The line the board shows
beside such a recommendation reads that wait from the bead, its arm, its route
or the PR it anchors, and writes nothing.

### The fault Accept's read works around

Accept reads what holds the bead before it slings only because `gc sling`
launches a formula on a bead that still waits. That is a fault in Gas City, so
the read accommodates it, and this is its record.

**The behavior.** `gc sling <target> <bead> --on <formula>` pours a graph.v2
workflow at once and reads none of the bead's waits.
`validateExistingBeadInQuerier` (`internal/sling/sling_core.go`) checks only
that the bead exists, and `preflight` reads the bead's edges only for
`DetectCycle`. So the workflow's first step is ready while the bead still
waits. Upstream main at 576a36ba703e (2026-12-15) changes nothing in
`internal/sling` since 796fdf1c36, and the city's gc build, 4c5fb30a5f, makes
the same two checks.

**Gas City's reason.** It gives none. Upstream tracks the behavior as an open
P1 bug, gastownhall/gascity#7163, "a formula slung onto a blocked bead runs
before its blockers close" (read 2026-12-15).

**How often it would reach Accept here.** Today's Accept has started a formula
on three beads, all in October 2026, and nothing but its question held any of
them at the start: every other edge on those beads was written later. This
design has more askers record a formula, so the count reads the questions the
design's other counts read: the 192 human gates created from 2026-11-13 up to
2026-12-13 in every rig's store and the city's, which make 194 gate-bead
pairs, since two of the gates each hold two beads. For each gate and each bead
it holds, the count takes what else held the bead when the gate was answered,
or when the count ran for a gate still open, by the rule bd's blocked set
applies (`shouldBeBlockedIDsUnionCoreSQL` in
`internal/storage/issueops/blocked_consistency.go`, bd v1.4.0). That is a
`blocks` edge written by then onto a bead not yet closed, and a parent held the
same way. It reads each store's `issues` and `dependencies` tables through
`gc bd sql`, on 2026-12-15 from 08:43Z to 09:00Z, and sorts each wait by who
wrote its edge and when.

- 62 gate-bead pairs were held at the answer only by what the conversation
  that gave the answer wrote: the conversation itself, which holds an open
  PR's merge through the anchor's `blocks` edge onto it, and the waits its
  sign-off added. A yes given from the board meets none of them.
- 30 pairs, on 29 questions, were held by a wait a yes from the board would
  meet: an ask that holds a PR's merge, such as a review's (15), work the bead
  waits on (7), a conversation already holding a PR's merge when the question
  was filed (6), and another question (4). None was held through a parent.
- A first reaction filed 11 of the questions and the validating closer 14, and
  each records a formula when one course settles its question. One of the 25
  was answered while work its bead waits on was still open (tk-v8giogw): the
  closer had made the bead wait on that work before it asked, and the answer
  kept the bead waiting.

So the fault has not reached an Accept yet. Without the read, it would reach
one wherever a formula is recorded on a bead that waits, which the window
shows on one of those 25 questions, and on 30 of the 194 pairs across every
asker.

**The fix at the source.** Upstream's open PR #9406, "fix(sling): hold a graph
workflow slung onto a blocked bead with --on", copies the bead's own blocking
edges onto every bead the workflow creates, so the run waits, poured and with
its vars, until the blockers close. At its head 4b44c124550f it changes 28
files, +3,143 and -156 lines: +855 and -149 in 18 files of code and build
rules, and +2,288 and -7 in 10 files of tests. By its own account it copies no
hold the bead takes only from a blocked parent, and a blocker added after the
launch holds only the bead. It was open and unmerged on 2026-12-15.

**The bead that carries it.** tk-zhc0s0z, the upstream finding the
`gc-toolkit.external-issue` skill files for a Gas City fault, deferred under
the `upstream-finding` label. It records #7163, #9406 and the pack's other
workarounds for the fault, and its notes record this design's.

**Why the fork carries no patch.** docs/fork-patching.md admits a local patch
only when the fix is small and surgical and does not diverge from a fix
upstream already has in flight. #9406 is in flight and is not small, so the
fault waits for upstream's fix to arrive through a sync.

**When the fix lands.** A run Accept slings onto a bead that waits on work
then waits with its vars, and its root still bears the token, so Accept could
start such a recommendation at once instead of waiting for the work to land.
A parent's wait would still hold the formula back, since #9406 copies no hold
a parent gives, and so would another question, whose close frees what it holds
whatever its answer.

## 4. The board's door for the write

**Searched.** The supervisor API serves the board's reads, and its bead close
route of section 1 could answer a question whose recommendation has no
formula.

**Leaves.** The route cannot read the recommendation, start its formula or
tell its own answer from another. So the board's Accept calls the one verb
every caller uses, through a write route beside `/helm/open` and
`/helm/engage`, which run their verbs the same way. The route is the board's
own code, in its service.
