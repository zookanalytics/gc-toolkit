---
name: Design — a conversation on a bead in the city's own store
description: Use when you approve or build the design of the initiative tk-pnmylw2.4 (design child tk-pnmylw2.5, under the City store epic tk-pnmylw2), or when you decide whether a city-store bead or gate can be talked through in a converse sitting and how such a sitting changes the town repo. It gives what the operator approves on one screen, the rulings it builds on with where each was given, the three Gas City points as measured, the September reason weighed again, the staging with what each stage changes, the landing a city conversation's edit uses, the line beside the mechanik, what happens to a conversation opened before the build lands, and the units. It was read against the pack at integration/tk-pnmylw2.4 90f3d879d, the town pool design at PR 1907's head 0d358d40c, and Gas City upstream main 7432008e6e.
---

# Design: a conversation on a bead in the city's own store

This is the design record for tk-pnmylw2.5, the design child of the initiative
tk-pnmylw2.4 under the City store epic tk-pnmylw2. Today a conversation on a bead
or a human gate in the city's own store can be filed but never held: engage
refuses it because every converse template is declared for a rig
(`sitting_refusal` in `assets/scripts/gc-helm.sh`). Two such conversations were
filed in November, and neither was held (the first reaction's notes on
tk-r6tspis).

The pack was read at integration/tk-pnmylw2.4 90f3d879d, which is main at that
commit, and the town pool design at the head of PR 1907, 0d358d40c
(`specs/tk-pnmylw2.1/design.md` on `polecat/tk-pnmylw2.1`). Gas City is cited
by symbol at upstream main 7432008e6e in
[gas-city-search.md](gas-city-search.md). [measurements.md](measurements.md)
holds the scratch-city run behind section 1.

## What the operator approves

Approving this design lets you hold a conversation on a city-store bead or
gate as you hold one on a rig's. The same four converse templates serve the
city: no agent is added, and a city sitting starts only when you open one. The
first stage is built now on this effort's branch and reaches main through its
one PR. A city sitting then claims the conversation, discusses and rules with
you, holds, records its hand-backs and signs off. It makes no edit. The second
stage lets a city sitting change the town repo with you. It is filed as its own
bead (tk-pnmylw2.8), held for placement, and it waits for the town pool effort to land, since its edits land by
that effort's landing. Approving accepts the calls below and starts the build:
the implementation task (tk-pnmylw2.6) files the units of section 8.

1. **The four converse templates serve the city and every rig.** They drop
   their rig scope, so Gas City makes a city instance of each beside the rig
   instances, and the template picks each scope's home. Measured in a scratch
   city. The cost is that a template's bare name no longer resolves from a rig,
   so engage spawns a sitting by its full name, as it already can from the
   roster it reads, and runs the spawn from the subject's root, so that a city
   sitting engaged from a rig checkout is the city's and not the rig's. Other
   course: four city templates of their own. That is
   four more declarations to keep in step, and a second naming rule in
   engage's model menu.
2. **The first stage ships without edits.** It needs nothing else to land
   first, and it answers every conversation filed on a city item. Other course:
   build edits in the same stage. The whole build would then wait for the town
   pool effort, whose design you have not approved yet, and the sittings it would
   unlock do not need an edit to rule.
3. **A city sitting's edit is put to you as a town question, and your yes in
   the sitting accepts it.** The sitting builds the change in a town tree, puts
   it with the town pool's question, and takes your yes with the same Accept
   the board offers, so the town landing lands it. This departs from the town
   design's line "A change made with you there needs no question, since your
   ruling in the sitting is its yes". Other course: the landing reads the
   sitting's ruling as a second kind of yes and runs in the sitting. That saves
   one question and a short landing session for each change, and gives the
   landing a second way to decide it may land.
4. **A city sitting sends a config edit to the mechanik.** An edit to
   `city.toml`, `pack.toml` or `packs.lock` that the sitting rules is handed to
   the mechanik as a bead that states it whole, and lands as its signed direct
   commit. Other course: the sitting makes it with you through the landing,
   which checks that the config loads. Config would then have two writers, and
   your ruling that config edits stay the mechanik's would hold only for the
   pool.
5. **A city sitting ends at its hand-off, and never stays.** A town build it
   sends comes back to you as the town question on the board. A city subject
   that is done once other work lands waits on a human gate that names that
   work, as the wait verb already says, and not on a validating closer. Other
   course: build a stay's return and a closer for city-store work. The city
   store took 8 work items in the 30 days to 2027-01-01, so a stay would be
   rare, and the town question already brings a build back.

**What happens before the first stage lands.** A conversation opened on a city
item still waits in your queue, and engage still refuses it. Once the first
stage lands, engage takes it up. None has been filed since 2026-11-29. You
retired the refusal at open (PR 1909) on 2026-12-31 (below).

## The rulings it builds on

Each is the operator's, quoted where they gave it.

- **Conversations can be held at the city level.** In conversation tk-pt2zy9s,
  at 2026-12-31T06:35:28Z: "retire PR 1909. And yes to conversations can be at
  the city level." In the same turn: "A converse can update a repo, so thye'd
  act much like mechanik making hcanges. But if we need research stuff and a
  real pool, yes to the summary with a pool, but no refinery, etc." The first
  reaction's notes on tk-pnmylw2.4 quote the turn from the sitting's
  transcript.
- **Town builds go to a pool.** The sitting then put a pool or city
  conversations alone to the operator, and they answered "pool" at
  2026-12-31T07:04:47Z (the town pool design's "The rulings it builds on", and
  the rework brief of 2026-12-31T07:06:28Z in the notes of tk-pnmylw2.1). That is the reply tk-pnmylw2.4 asked for. A city sitting
  therefore carries only the changes made with the operator there, and a build
  that needs no reaction from them goes to the town pool.
- **Nothing a pool worker builds lands before the operator's yes, and config
  edits stay the mechanik's.** In the same conversation on 2027-01-01, the
  operator answered "yes, send it back" to the sitting's points, among them
  that "config edits stay the mechanik's and land with no yes from them, as
  now" (the rework brief of 2027-01-01T18:32:59Z in the notes of tk-pnmylw2.1,
  Evidence point 3, in the sitting's words). Call 4 applies that ruling to a
  city sitting, which is this design's reading of it.
- **The City store epic serves the city store as it serves a rig's.** Its
  contract, which the operator agreed to file on 2026-12-15, owns "the pack's
  other ways of moving work along, such as a first reaction, placement, a
  conversation and a start once a wait clears, serving the city store as they
  serve a rig's" (the description of tk-pnmylw2.4 quotes it).

## 1. The three Gas City points, as measured

[measurements.md](measurements.md) has the run, on the gc this city runs.

1. **`gc session new` resolves a city-scoped converse template from the city
   root.** A `scope = "city"` template started there with the alias
   `gc-toolkit.<conversation>` and a home under `.gc/agents/`, and the converse
   prompt rendered whole with no `GC_RIG`. The pack's rig-scoped templates do
   not resolve there by their bare names, which is engage's refusal today.
2. **That session's hook claims a conversation filed in the city store.** Bound
   as engage binds one, its assignee set to the alias, the conversation was
   claimed by `gc hook --claim` through the default work query. It read
   `in_progress` under the sitting with its session recorded.
3. **One template can serve both scopes.** A template with no scope has an
   instance in the city and one in each rig. In the city its `{{.Rig}}` and
   `{{.RigRoot}}` are empty, so a `work_dir` and a `pre_start` that test `.Rig`
   give each scope its own home, as the run showed. From a rig, the bare name
   then matches both instances and resolves to none, so a spawn from a rig names
   the instance by its qualified name. The name alone does not pick the city
   instance from a rig: run in the rig's checkout, the city instance's
   qualified name `gc-toolkit.converse-probe-both` resolved to the rig's
   instance. So a city instance is spawned from the city root.

## 2. The September reason

Commit ed5464ca3 (#883, 2026-09-30) made engage refuse a city-store bead. Its
summary says "Per operator ruling via converse tk-evszjm (2026-09-29):
HQ/city-store beads are deliberately not converse-engageable — refuse cleanly
rather than build cross-store visit tracking or a city-scoped converse agent."
The gate that sitting answered, tk-5jf9gj, closed with "HQ/city-store beads are
not converse-engageable; engage refuses cleanly, and no rig-workable bead may
sit in the HQ store". Those are the sitting's words. The operator's own are not
on the record read.

Its ground was a cost that no longer applies:

- **Cross-store tracking.** The first reaction on that ruling's subject
  (tk-6d8uo0) found that "a converse sitting adopts its visit through its own
  rig-scoped `gc hook --claim`, so the sitting must be spawned in the same store
  the visit lives in", and the YES course it priced filed visits in gc-toolkit
  tracking a city subject across stores. A city instance claims in the city
  store (section 1, point 2), so the conversation is filed beside its subject,
  as in a rig, and nothing tracks across stores.
- **A city-scoped converse agent.** Gas City makes one from the same templates
  (section 1, point 3), so no agent is added, and a sitting runs only while the
  operator holds one, as every converse sitting does.
- **No rig-workable bead in the city store.** The City store epic, agreed on
  2026-12-15, files the city's own work there, and the operator ruled on
  2026-12-31 that conversations can be held at the city level.

## 3. The staging

### The first stage: a city sitting that discusses and rules

It needs nothing else to land first. It changes:

- **The converse agent declarations** (`agents/converse-*/agent.toml`). Each
  drops `scope = "rig"`. Its `work_dir` keeps the rig worktree for a rig and
  takes `.gc/agents/<template>/{{.AgentBase}}` in the city, and its
  `worktree-setup.sh` pre-start runs only for a rig. The Codex templates keep
  their `gh-origin-guard-codex.sh` pre-start in both. The field comments on
  `converse-claude-opus` say why the city home is a plain folder (below).
- **The converse capability test** (`assets/scripts/converse-capability.sh`).
  It answers for the city root by the city instance, whose `dir` in the roster
  is empty, and for a rig as now. Its header's line that the city root carries
  no converse goes.
- **Engage** (`assets/scripts/gc-helm.sh`). It spawns a sitting by the
  instance's qualified name, which the roster it already reads gives, with the
  spawn's working directory at the subject's root, the city root for a city
  subject. Today the spawn sets `GC_DIR` to that root and keeps the caller's
  working directory. Gas City reads the current rig from `GC_DIR` only when a
  rig encloses it, and otherwise from the working directory
  (gas-city-search.md), so an engage of a city subject run from a rig checkout
  would start the rig's instance, whose claim reads the rig's store and never
  takes the conversation. It drops the refusal and the hint that say converse templates are rig-scoped. Its
  engage test's refusal case becomes a city-store subject that engages, beside
  a roster with no city instance, which still refuses. `open` changes nothing.
- **The acceptance's start** (`startAct` in
  `services/gctk/recommendation/act.go`). Recording a start on a bead in the
  city store is refused, and the refusal names the answer or the close to
  record instead. A start is the one act whose Accept slings, and no target
  exists for it on a city-store bead. Its sling names no target agent, so
  `gc sling` infers one from the rig whose prefix the bead carries, and the
  city store is no rig. `--rig` with the city root's name is refused too
  (gas-city-search.md). Today such a start is recorded, and its Accept fails at
  the sling and reopens the question, whether a sitting or the board takes it.
  The cause is left in place: the city runs no agent that takes a formula
  start, so no target can be named. The second stage reads whether the town
  pool becomes that target.
- **The sitting's skills.** `converse-settle` says that a city subject done once
  other work lands waits on a human gate that names that work, since
  `gctk bead wait --then close` refuses a store that runs no polecat pool
  (`services/gctk/wait/wait.go`), and that a city sitting ends at its hand-off.
  `converse-edit` says a city conversation makes no edit in this stage, and that
  a town change it rules goes where the authority map's row "Edit the town repo"
  sends one.
- **The reference page** ([human-engagement.md](../../docs/human-engagement.md)).
  It says a conversation can be held on a city-store bead or gate, where that
  sitting's home is, and that it ends at its hand-off.

It leaves these unchanged, each with its reason:

- **The stay refusal** (`services/gctk/gate`). It stays, because a city sitting
  never stays (call 5).
- **The closer-wait refusal.** The bead names it in `converse-signoff.sh`. Since
  #1916 that script takes no flag that makes the subject wait on a closer, and
  its one wait flag, `--rework-waiting-on`, is a PR rework's. The refusal is the
  wait verb's, which stays and already names the human gate to use instead.
- **New topics on the board.** The board's form offers rigs only. The need is
  a conversation on an existing city item, which the mayor and the mechanik
  file. `open --new-subject` is not left as it is: it takes any row of
  `gc rig list` that the converse capability test passes, the city's included,
  so once that test answers for the city, `open --new-subject --rig <the city>`
  files a new city subject and its conversation in the city store. The first
  stage keeps that, since a sitting can then hold what it files, and unit 2
  proves it.
- **Operator intake** (`operator-intake.sh`). It slings a first reaction to the
  subject's rig's proactive pool, and the city runs none, so an intake on a city
  item still takes its fallback, a conversation in the queue, which the first
  stage now lets a sitting hold.
- **An epic review.** It hands off to the epic's rig's po, and the city has no
  po, so an epic stays a rig's.

**The city sitting's home.** It is a plain folder under `.gc/agents/` in the
city root, with no worktree. The town repo ignores `.gc/`, so nothing the
sitting writes there reaches the town repo. Its git and gh calls resolve to the
town repo, which is the repository of its subject, as a rig sitting's resolve to
its rig. That folder is inside the live city root, where the running city reads
its files, so the sitting makes no write outside its home, the live root's
`.git` included. The converse prompt's existing rule, a change only under the
`converse-edit` skill, covers it, and the skill's city line above says this
stage makes none. A worktree per sitting was set aside: a sitting that only
discusses needs no tree, and the second stage cuts one only for an edit.

### The second stage: a city sitting changes the town repo with the operator

It is tk-pnmylw2.8, filed with this design under the City store epic. It waits
on the town pool effort (tk-6u51vln) landing on main, because its edits land by
that effort's landing, and on this effort (tk-pnmylw2.4), so that it starts
only once this design is approved and built. It changes only the skills a
sitting reads:

- **`converse-edit`**, a city section. A change the operator rules in a city
  sitting is filed in the city store, or is the subject when the subject is the
  change, and the conversation holds it as it holds a rig change. The sitting
  cuts a town tree with the town pool's tree verb, edits there with the
  operator, and runs the town question, `gctk town ask`, which makes the change
  one signed commit and puts it to the operator on its bead. Their yes in the
  sitting is the question's Accept, `gctk bead accept <change>`, and the
  landing armed behind the question lands it (call 3). A change that needs a
  run gives the operator the town question's one command to run in a terminal
  on the host, as any town change does.
- **`converse-settle`**, a city line. A config edit the sitting rules is handed
  to the mechanik as a bead that states it whole (call 4). A build that needs
  no reaction from the operator goes to the town pool, as the town design's
  "How work reaches the pool" sends one from a conversation.

When it starts, it reads the town pool's verbs as built. Where a verb does not
take a call from a sitting's tree, the stage changes that verb, which is then
pack code in gctk. The town design's tree step checks a pour's base, and a
sitting has no pour, so the tree verb is the one to read first. It also reads
whether the town pool takes a formula start on a city-store bead as its target,
and where it does, the stage lifts the first stage's refusal of a city start.

## 4. The landing path

A city conversation's edit lands by the town landing, `gctk town land`, unit 1
of the town pool design (its section 4), and by no second path. The sitting puts
the change as a town question and accepts it (call 3), so the landing reads the
same Accept for a sitting's change as for a pool worker's. Nothing in either
stage commits in the live root, pushes the town repo or fast-forwards it.

While that landing is unbuilt, the second stage waits, and the first stage's
sittings send each ruled town change where the row "Edit the town repo" of
[authority-map.md](../../docs/authority-map.md) sends one. Today that is the
mechanik, and once the town pool effort lands it is the mechanik for its share
and the town pool for every other build.

## 5. Beside the mechanik

The mechanik is the operator's standing conversation about how the city works.
It keeps the acts the town design's call 2 gives it, its signed direct commits
among them, and it takes no city conversation's subject. A city sitting holds
one conversation on one city item, starts only when the operator opens it, and
ends at its sign-off. The two meet at three points:

- **A config edit.** A city sitting hands it to the mechanik (call 4), so the
  mechanik stays the only writer that commits in the live root.
- **Another town change.** Once the town pool effort lands, a city sitting
  makes it with the operator through the landing (the second stage), or sends
  it to the town pool, and hands no build to the mechanik, which takes none
  under the town design's call 2. Until then the authority map's row sends it
  to the mechanik (section 4).
- **The live root.** Both run in homes inside it. The mechanik commits there,
  and a city sitting writes nothing there. The landing orders a landing against
  a mechanik commit (the town design's "One place where changes land").

A matter about how the city works as a whole, with no item of its own, stays
the mechanik's conversation. A city sitting has a subject.

## 6. No conversation that no sitting can hold

Once the first stage lands, every conversation filed on a city-store bead or
gate can be held, since engage takes it up as it takes one on a rig's. That ends
what tk-r6tspis asked for by refusing the open: the open stays, and the
conversation it files can now be held.

A conversation filed before then waits in the operator's queue, and engage
refuses it with its current message until the build lands. The record puts that
case at two in November and none since 2026-11-29, and the operator retired the
refusal at open on 2026-12-31. Nothing is built for the interval. The operator's
queue shows each one, and the engage test's city case proves the build takes it.

## 7. The belief it serves, and the search

It serves **Decisions have a home** ([foundation.md](../../docs/foundation.md)):
a decision about a city item gets the conversation, the subject's notes and the
hand-backs a rig's item gets, instead of a queue entry no sitting can hold or a
turn in the mechanik's standing conversation.

The first stage adds no agent, state, metadata key or bead kind, and no pack
noun, so it lands no warrant. It grows existing surface: the converse templates'
city instance, engage's spawn name, the capability test's city answer and the
acceptance's refusal of a city start. [gas-city-search.md](gas-city-search.md) names the Gas City
primitive each composes. The changes to `gc-helm.sh` and
`converse-capability.sh` are fixes in place. Each corrects what one function
decides for the city root, with the roster it already reads, and adds no verb,
mode, key or read. The acceptance's refusal is in gctk, where that code is. The
move of engage into gctk (tk-ssm8qns.15, open with no branch, read 2027-01-01)
carries the city case once it starts, and unit 5 notes that on it.

No code either stage changes is on the deletion schedule
([built-once-target.md](../../docs/built-once-target.md#the-deletion-schedule)
schedules no stage).

## 8. The units

tk-pnmylw2.6 files each unit as a bead under tk-pnmylw2 in the gc-toolkit store,
with `target` integration/tk-pnmylw2.4, blocking tk-pnmylw2.4 and the summary
task tk-pnmylw2.7. Units 1 to 4 are the first stage.

| Unit | What it delivers | What proves it | Waits on |
|---|---|---|---|
| 1. The converse templates serve the city | the four `agents/converse-*/agent.toml` with no scope, a `work_dir` and a `pre_start` that test `.Rig`, and the field comments on `converse-claude-opus` | a scratch city in which `gc agent list` shows a city and a rig instance of each, a city instance started from the city root has its home under `.gc/agents/` with no worktree, and a rig instance started by its qualified name from a rig has its rig worktree as now; and the suites that read the templates, such as `pool-nudge-wiring.test.sh` | |
| 2. Engage holds a city-store conversation | `converse-capability.sh`'s city answer, engage's spawn by qualified name, the refusal and hint gone, their tests, and the Debt entry of `docs/architecture.md` that says no sitting holds a city-store conversation removed | `gc-helm-engage.test.sh` and `converse-capability.test.sh` cases in which a city-store bead, a city-store gate and a queued city-store conversation engage, a roster with no city instance still refuses, a rig engage spawns by its qualified name, and `open --new-subject --rig <the city>` files its subject and conversation in the city store; and a scratch city in which `gc-helm engage` on a city-store bead, run once from the city root and once from a rig's checkout, files the conversation in the city store, starts the city instance's template under an alias with no rig, and the sitting's claim takes it, and the mail wake reaches that sitting | 1 |
| 3. A start is not recorded on a city-store bead | `startAct`'s refusal of a start on a bead in the city store, naming the answer or the close to record instead | a gctk test in which `gctk bead recommend --act start` on a city-store bead is refused and records nothing, an answer and a close on the same bead record, and a start on a rig's bead records and its Accept slings under its rig as now | |
| 4. A city sitting rules and ends at its hand-off | the `converse-settle` and `converse-edit` lines of section 3, and the reference page | a scratch city in which a model-driven city sitting claims, holds, records a hand-back and signs off on a city-store subject, with its ruling in the subject's notes; and `make lint` | 2, 3 |
| 5. The gctk move of engage knows the city case | a note on tk-ssm8qns.15 that names units 1 and 2 | the note | |

Unit 5 is an act of tk-pnmylw2.6 and changes nothing on the branch. The second
stage is tk-pnmylw2.8, outside this effort (section 3).
