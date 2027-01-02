---
name: Design — the town worker pool, its landing path and the mechanik's share
description: Use when you approve or build the design of the initiative tk-6u51vln (design child tk-pnmylw2.1, under the City store epic tk-pnmylw2), or when you decide where a change to the town repo goes. It gives what the operator approves on one screen, with what the path gives up and what notices a bad change, the rulings it builds on with where each was given, the town repo's measured load, what the operator sees of a town change and which changes land with no yes, a city-scoped pool whose workers build town-repo changes in trees of their own and put each to the operator as a question on its bead, what their yes, their no and a change that needs a run each do, the landing their yes starts, one signed commit in the live city root pushed in the same step, which a city conversation's edit uses as well, which town work stays the mechanik's and what it does with a turn the city gives it, how work reaches the pool, what each writer says once the pool exists, why mail stops drawing the route reminder's nudge, where the town's pre-push hook build goes, the surface and the units. It was read against the pack at integration/tk-6u51vln 2a8c45b71, Gas City upstream main b463ed37e5, Gas Town at gascity-packs main d2eca32560b1, and the gascity rig's fork at main bfa3e9c20c.
---

# Design: the town worker pool, its landing path and the mechanik's share

This is the design record for tk-pnmylw2.1, the design child of the initiative
tk-6u51vln under the City store epic tk-pnmylw2. The initiative is the
operator's complaint of 2026-11-28: the city routes work to the mechanik, and
the mechanik acts on it with nobody there. One mechanik session ran 21.5 hours
on the city's prompts, and in it the mechanik designed, built and pushed a
655-line Dolt maintenance window in the town repo that nobody had asked for in
that session. No pool works the town repo, so a town-repo change bigger than a
config edit can go to nobody but the mechanik (the row "Edit the town repo" in
[authority-map.md](../../docs/authority-map.md)).

The pack was read at integration/tk-6u51vln 2a8c45b71, which is main at that
commit. Gas City is cited by symbol at `gastownhall/gascity` upstream main
b463ed37e5 (2026-12-30), and Gas Town at `gastownhall/gascity-packs` main
d2eca32560b1 (2026-12-23). The route reminder is cited at the gascity rig's
fork, main bfa3e9c20c (2026-12-29), the version this city runs.
[gas-city-search.md](gas-city-search.md) holds the search behind each piece of
surface the units add, and the record for the one Gas City behavior this design
changes.

## What the operator approves

Today a town-repo change bigger than a config edit goes to the mechanik, and the
city wakes the mechanik for it whether or not you are there. Approving this
design moves that work to a small pool of city workers, and nothing a worker
builds lands before your yes. A worker builds the change in a tree of its own,
then stops and puts it to you as a question on the build's bead, with what it
changes and a link to the whole change. Your yes lands it as the mechanik's
commits land today: one signed commit in the running city's checkout, pushed to
GitHub in the same step, with no pull request, no agent's review and no
refinery. The mechanik keeps only the acts a bead states whole, such as a config
edit. Approving accepts the calls below and starts the build: the implementation
task (tk-pnmylw2.2) files the units of section 12, which land on the effort's
integration branch and reach main through one PR you review.

**What you see of a town change.**

- **While it is built**, nothing asks for you. Its bead is in progress in the
  city store, held by the worker building it.
- **When it is ready**, a question on its bead asks for your yes, on the board's
  page for the city store and in the mayor's sitting. It says what the change
  does and whether it needs a run on the host, and it links the commit on
  GitHub and gives the command that shows it in the city root. None of it is in
  the running city or on the town repo's default branch yet.
- **Once it has landed**, its bead closes with the landed commit recorded, and
  the commit is on the default branch on GitHub. Nothing more reaches you, since
  your yes was the last thing the change needed, unless the landing cannot
  finish. A change that no longer applies comes back to you as a new question.

**What lands with no yes from you.** The mechanik's config edits to
`city.toml`, `pack.toml` and `packs.lock`, each as its signed direct commit, and
the host commands and pack recipes a bead gives it exactly (call 2). You ruled
for this on 2027-01-01 (below). An edit you make yourself lands as you make it.

**What the path gives up.** No agent reviews a town change, so your yes is its
one review. The questions number under one a week from the builds routed today,
and up to about four a week if the builds the mechanik now makes in your turns
come to the pool too (section 1). What notices a bad change once it has landed:

- **A config edit.** The landing refuses a config that does not load, and the
  mechanik runs the same check before its own commits. One that loads but is
  wrong takes effect seconds after it lands and shows where the city uses it,
  and the doctor run puts each check it fails on the board's city page within
  four hours.
- **A setup step.** It acts only when it is run again, and you make that run
  (call 4), so a bad step fails in front of you.
- **Any other file the city runs.** A bad one fails at its next run. The weekly
  Dolt window mails its result to the mechanik, which you read at your next
  turn there, and puts up a desktop notice when the city does not start again.
  A bad compile-turn script fails the next Go build that uses it. A file the
  city only reads, such as the city root's Claude settings, is checked by
  nothing.

A city conversation on a town bead, once tk-pnmylw2.4 lets one be held, is where
you talk a waiting change through when a yes or a no is not enough. A change
made with you there needs no question, since your ruling in the sitting is its
yes, and it lands by the same step.

1. **The pool is the pack's own, in the shape of Gas City's city pools.** Up to
   two city-scoped workers build each town change past the mechanik's share
   (section 3) and put it to you. Other course: the dog, the Dolt maintenance
   pool the city already runs. That adds no agent, but its prompt, which Gas
   City writes, limits it to Dolt formulas, and a build that runs for hours
   would hold one of the two slots its stale-database check takes every four
   hours.
2. **The mechanik keeps only an act that the bead states whole and no other
   agent may do.** Such an act is an edit to `city.toml`, `pack.toml` or
   `packs.lock` worked out from the bead, as its signed direct commit, or a host
   command or pack recipe the bead gives exactly. Every other town change goes
   to the pool, a one-line fix to a setup script included. The line is what the
   act asks of the mechanik. An act stated whole is the "specific item, like
   update city.toml" your 11-28 words let it be asked for, and a script needs
   writing, which is a build. Other course: any town edit the bead states whole
   stays the mechanik's, such as the 25 of the 42 builds in ten weeks that added
   fewer than 40 lines. Each would be written in your standing conversation with
   nobody there, in the running checkout, where the city can run a script before
   it is finished, and it would land with no check and no yes from you.
3. **On a turn the city gives it, the mechanik acts only within its share.** A
   turn you did not type is the city's: a nudge, a reminder, hook output or a
   mail's arrival. On such a turn the mechanik does a handed bead's act when the
   act is its own, sends any other handed bead to its owner, leaves mail for
   you, and stops. Its wake text stops ending "then act accordingly". Other
   course: it acts on whatever it is handed, as now, and an unattended build
   like the one on 11-28 can happen again.
4. **A change that needs a run asks you once.** A change that takes effect only
   once something runs, such as a setup step's re-run or a rebuild of `gc`,
   gives one command for you to run in a terminal on the host. It lands the
   change and then makes the run there, where the run's own prompts reach you,
   so your running it is your yes. A yes on the board cannot make the run,
   because setup steps ask at the terminal and a headless run skips what they
   ask about (section 5). Other course: your yes on the board lands the change,
   and a second question asks you for the run once it has landed. That is two
   acts for each such change, about two a week by the record, with the city
   running the landed change in between.
5. **The route reminder stops nudging for mail.** As the fork's patch runs it
   here, it counts each mail as a hand-off and nudges the mail's addressee. Of
   the 188 mails since it came back on, 173 were the mail gc writes for a
   session to itself when its context cycles. The fix is a few lines in the
   fork's reminder so that it skips mail, which matches upstream's reminder and
   the course you approved on 2026-12-20 (section 8). A mail then asks for a
   turn when its sender passes `--notify`, and the pack's mail wake still gives
   each converse sitting and each witness a turn for mail it has not read. Other
   course: keep a nudge for nearly every mail, most of them to a session about
   its own mail, and a city turn for the mechanik for each mail it gets.
6. **You read a waiting change on GitHub.** The worker pushes its commit to the
   town repo's origin as a branch of its own, and the question links the commit.
   The landing deletes the branch, and the default branch takes nothing before
   your yes. Other course: the commit stays only in the city root, where
   `git show` in a terminal or the mayor's sitting shows it. GitHub then holds
   nothing of it before your yes, but the question carries no link to open from
   the board. A change you turn down leaves its branch behind either way.
7. **Only your yes lands a change, and every other answer comes back to you.**
   The landing waits behind the question, as other work the pack holds for a
   ruling does, so whatever answers the question starts it, and it lands the
   change only on the question's Accept, on the board or taken by the mayor's
   sitting. A stand-down drops the change, which closes its bead with nothing
   landed. Any other answer, given on the board, in a sitting or from a
   terminal, is taken as what to change: it sends the change back to a worker,
   which rebuilds it to the answer and asks again, or asks again with the same
   change when the answer asks for none. So no answer leaves the build without
   a question or a close you can see (section 4). Other course: only the Accept
   starts the landing, and nothing waits behind the question. An answer given
   any other way then lands nothing and starts nothing, so the bead waits open
   with its change kept and no question on the board, and nothing notices it
   until a first reaction reads the city store.

## The rulings it builds on

Each is the operator's, quoted where they gave it. The one they stated as a
preference is checked against the town repo's measured load in section 1.

- **A town worker pool builds town-repo changes bigger than a config edit.** In
  the mayor's sitting, the mayor put the question "Who builds town-repo changes
  bigger than a config edit" with three options. The second read "A town worker
  pool going through PR review: a one-time setup, then a review of each build",
  and the mayor wrote "I lean toward 2" (its message at 2026-12-27T17:23:43Z,
  transcript 9cc1294e). The operator answered "Preference towards using a worker
  pool for the town" at 2026-12-28T04:23:19Z, the evening of 2026-12-27 MST. The
  mayor recorded the answer as option 2 on gate tk-is2a4ha.
- **The pool's changes land directly, with no pull request.** The operator opened
  conversation tk-pt2zy9s on 2026-12-30 on this design with: "Biggest issue is
  changes then lag and we need a sync. The counter is we get uncommitted changes
  and lagging pushes or even changes that haven't really been reviewed. The risk
  is low. The problem is that nothing easily works city routed items, and I'm
  torn on whether two pool works + refinery + an approval is going to be better
  or just wapping one issue for another (heavyweight process for something
  that's generall lightweight)". At 2026-12-31T06:29Z the sitting proposed, in
  five points of its own, to keep the pool and drop its PR line: a city worker
  pool builds each town change past a config edit; the worker builds in its own
  tree and lands "one signed commit into the running checkout, pushed in the same
  step"; a change that needs a run on the host comes to the operator as a
  question with the exact command; no agent reviews and nobody approves a town
  change before it is live, and the worker checks that a config loads before it
  lands; and the rest of the design stays. The operator answered at 06:35Z: "I
  was leaning towards yes to the summary, but what if converse just did the work
  of the pool? Do we really need pool workersat the city? A converse can update a
  repo, so thye'd act much like mechanik making hcanges. But if we need research
  stuff and a real pool, yes to the summary with a pool, but no refinery, etc."
  The sitting then corrected its count of the pool's work to under one routed
  build a week and put to them a pool or city conversations alone. They answered
  "pool" at 07:04:47Z. The rework brief in the notes of tk-pnmylw2.1 records the
  ruling (2026-12-31T07:06:28Z).
- **Nothing a pool worker builds lands before the operator's yes.** In the same
  conversation on 2027-01-01 the operator said: "I'm torn on the zero visiblity
  from me into what's happening. I feel like we replace take voer the
  itneractive session with, background agents I can't even see that they are
  doing work or made changes." Then: "Should they surface to mayor or mechanik
  that work is ready. So it's still me reviewing or doing something before we
  commit anything". The sitting recommended, in points of its own, that a worker
  stop when its change is ready and put it to the operator as a question on the
  build's own bead, with what it changes and a way to read the whole change;
  that their yes land it as designed, in one step, with no pull request, agents'
  review, refinery or sync; that the question reach them on the board and
  through the mayor's sitting; that config edits stay the mechanik's and land
  with no yes, as now; and that the design make the yes and a needed run one
  act where it can. The operator answered "yes, send it back". The rework brief
  in the notes of tk-pnmylw2.1 records the ruling (2027-01-01T18:32:59Z). It
  changes the ruling of 2026-12-31 in one respect: the operator approves each
  change the pool builds before it lands.
- **A conversation can be held at the city level.** The operator in the same
  conversation at 06:35Z: "yes to conversations can be at the city level."
  tk-pnmylw2.4 carries that work, and section 4 gives it the landing.
- **The mechanik is handed at most an item only it can do.** The operator in the
  mechanik session of 2026-11-28 at 15:58 MST, quoted in the body of
  tk-6u51vln: "At most, you should be asked to do some specific item, like
  update city.toml, which is outside the reach of other agents." In the same
  session: "Almost all the time, if you're idle and I'm not saying something,
  mechanik should be idle too."
- **A hand-off wakes its agent with one nudge, and a hand-off written before the
  agent can act is fixed where it is written.** The operator in conversation
  gc-woukr6 at 2026-12-19T19:26:04Z: "Removing of the nudge-on-route, hte issue
  is the non-actionable nudges, which means something is routed it can't act
  on, not that it shouldn'get a nudge". tk-1s0bbzn records the ruling the
  sitting drew from it. At 21:36:40Z the operator asked "no nudges to pool
  members, isn't there the ability to nudge an in process discussion, like a
  mail or sme critical update". The sitting answered that "Mail with `--notify`
  (`gc mail send <session> --notify`) asks the recipient for a turn" and "The
  sender decides whether it's critical", and its course said "Whoever makes a
  change that matters tells the session, by mail or a direct nudge." Those
  sentences are the sitting's. The operator approved the course with "yes" at
  2026-12-20T00:16:52Z.
- **The design starts from Gas City's own answer for city work.** Decision 3 in
  the notes of the epic tk-pnmylw2, ruled by the operator in conversation
  tk-tv74pev on 2026-12-15 with a "yes" to the sitting's proposed answers: "Who
  acts on city work that needs an agent is settled by this epic's design,
  against the measured load (about 30 items a month by the drafter's sort of
  the 30 days to 2026-12-14), starting from Gas City's own answer: a city-scoped
  worker pool, as the dog in Gas City's Gas Town example, rather than loading
  the mechanik and the operator." Decision 1 of the same notes bears on sections
  3 and 9: "Work already filed in the wrong store stays where it is; only new
  work changes store."
- **The City store epic's stance.** The operator accepted it in the same
  conversation, "Yes, I think I agree. This is epic-level work, and proceed is
  recommended." It reads, in part: "The city store is not a rig. It has no
  project, so work that needs one, such as polecat work, review, landing and
  pull requests, stays in a rig." and "The stance holds in any city that runs
  the pack, so none of it relies on a particular rig being there." Section 3
  says where this design departs from it and why.

An earlier statement bears on call 2. The operator in conversation tk-8nri3k3
on 2026-11-16 at 17:01Z, as tk-rl8gz4b.38 quotes it: "Beads shoudln't be ahnded
straigth to the mechanik, that gets to the issue where an interactive agent
suddenly gets random context that distracts it." and "These agents shoudl get
notified if it's directly related tot heir active work. At least that's my
desire, but if we need a place for certain items to go, we can discuss if this
is a hard line or a broad try if able." They gave it as a desire. The 11-28
words are their later and narrower statement, and call 2 is the place for
certain items to go that the 11-16 words leave room for.

## 1. The load the pool serves

The town repo's default branch took 93 commits from 2026-10-22 to 2026-12-29,
read on 2026-12-30 with `git log` on its origin. All but one were the city
agents' own. The one was the operator's squash of a PR.

- 51 touched only `city.toml`, `pack.toml` or `packs.lock`, about five a week.
- 42 touched other files, about four a week, and each was a build of its own.
  28 changed files under `setup/`, 20 of them a setup step. The other 14
  changed files such as the script that builds `gc`, the compile-turn script
  and the city root's Claude settings.
- 17 of those 42 added 40 lines or more, about one and a half a week. Each was a
  host script: setup steps, the compile-turn script, and the Dolt window and its
  prune. The largest was the Dolt window of 2026-11-28, at 655 lines.
- The rate held from 2026-12-01: 12 config-only commits and 9 others.

The pool takes the builds that writers hand on, a smaller share. The sitting of
tk-pt2zy9s read the 50 beads assigned to the mechanik in the gc-toolkit store
since 2026-10-22, and by its reading of their titles about seven were builds
past a config edit, among them the Dolt window and the
schedule that deletes old event rows. The record does not say how many of the
42 commits came from those beads and how many from the operator's own turns in
the mechanik's conversation. So the pool takes under one routed build a week,
and a build can run for hours.

The preference for a pool holds against this load once its path is light. At
under one build a week, a city conversation could make each change with the
operator there, which the operator asked about. A pool keeps a long build out of
a sitting: a conversation, a placement or a first reaction sends it to a worker,
which builds it with nobody waiting on it and asks the operator only once it is
ready. The pool keeps no session while no build waits, so it costs nothing
between builds. The operator ruled that a build lands with no pull request,
review run or refinery, and only on their yes, so at this load a build costs a
worker's session, one question to the operator and a short landing session.

## 2. How a town build goes

1. A writer files the build in the city store and sends it to the town pool, or
   arms it to start once its wait clears. A town build already filed in a rig's
   store goes from where it stands. Section 7 says how each writer does it.
2. A town worker claims it and cuts a tree of the town repo at the live city
   root's HEAD. It builds the change there, runs the town's checks and its
   self-review, and records on the bead the exact command of any run the change
   needs.
3. The worker puts the change to the operator with the town question: one
   signed commit whose config loads, kept on a branch of its own in the city
   root's repository and on the town repo's origin, and a question on the bead
   that says what it changes and links it. The worker's session then ends.
   Nothing of the change is in the live root or on the default branch.
4. The operator answers. For a change with no run, their yes is the question's
   Accept. A change with a run gives them one command to run on the host, which
   lands it and then makes the run. A stand-down drops the change. Whatever
   else answers the question, the landing armed behind it starts and sends the
   change back to be rebuilt to that answer and asked again.
5. The town landing puts the change the question showed on the live city root
   as one signed commit whose config loads, and pushes it to the town repo's
   origin in the same step.
6. The city takes the change once the root holds it. The controller reloads a
   changed config, and each other file is read at its next use.
7. The bead closes as landed, once any run it needs has been made.

## 3. The pool

### Where it is declared and what it runs

The pool is declared in the pack, as a city-scoped agent beside the mechanik and
the mayor, so every city that runs the pack has it, and it costs nothing until a
bead is routed to it. Its shape is that of Gas City's city pools, the dogs:
`scope = "city"`, `wake_mode = "fresh"`, `min_active_sessions = 0` and a home
under `.gc/agents/` (Gas Town's `gastown/agents/dog/agent.toml`, and the Dolt
pool's `examples/bd/dolt/agents/dog/agent.toml` in Gas City, which this city
runs). It differs from them in what it runs: the town formula, which is its
default formula, so a route to the pool that names no formula pours it, and the
landing formula of section 4, which the operator's yes pours.

Its prompt composes the pack's shared fragments, such as where to search and how
to file feedback, with a town doctrine of its own: the worker builds only in its
tree, never edits the live city root, puts each change to the operator with
the town question, and lands only through the landing. It
does not carry the polecat's doctrine, which is written for `mol-polecat-work`,
whose end is a pull request and a refinery. This design calls the pool the town
pool, and the units name its agent.

### Why not the dog

The city already runs a city-scoped pool, the dog, which Gas City's bd pack
declares for Dolt maintenance. Its prompt says "Your work is limited to Dolt
operational formulas assigned to this session or routed to the Dolt dog pool",
and that for its pool `drain` "means there is no Dolt maintenance work right
now — exit without inventing other work"
(`examples/bd/dolt/agents/dog/prompt.template.md`). That prompt fits the dog's
work and is not the pack's to change, and a town build needs a prompt that
tells it how to build and land a town change. The dog's two slots also serve the
bd pack's stale-database formula, which its order sends to the pool every four
hours (`examples/bd/dolt/orders/mol-dog-stale-db.toml`), and a town build can
hold a slot for hours. So the town pool is the pack's own, in the dog's shape.

### Its cap

Two. With no review on the pool, a slot is held only by a build or by the short
landing session that the operator's yes starts (section 4), and the criterion
is that neither waits hours behind a long build. The record puts that need at two. Of the 21 days that had
commits past a config edit, 10 had one, 7 had two and 4 had three to six, and
that counts commits, of which one build can make several, across every build
and not only the routed share of under one a week. Once two sessions run, the
next build waits for a slot. A cap of one would make a second build or a
landing wait for the first build to be ready, hours at worst. A cap above two
costs little, since the pool keeps no session while nothing waits, but the
record shows no need for it, and changes the operator approves land one after
the other through the same step (section 4) whatever the cap.

### Its tree

A worker keeps its build out of the live root's working files by building in a
tree of its own: a linked worktree of the city root's repository, at
`worktrees/<bead>` in the worker's home, detached at the live root's HEAD. That
is where core's direct-commit formula, `mol-polecat-commit`, cuts its tree, in
the agent's home. A linked worktree has its own working files and index and
shares the repository's commits, so nothing the worker edits reaches the root's
files, and the root needs no fetch to take the worker's commit. The city reads
its config and scripts from the root's own files, so a change in a tree is in
nothing the city runs until the landing moves the root.

The tree is cut at the root's HEAD, where changes land (section 4), rather than
at `origin/<base_branch>`, where core's formula cuts its own. Gas City's
per-bead tree, `gc worktree ensure`, cannot cut one anywhere under the city
root: it refuses a path inside any registered worktree of the repository, and
the city root is the town repo's main worktree
(`rejectRegisteredWorktreeAncestor` in `internal/worktree/worktree.go`).

A town tree carries one risk, which unit 2 tests. It checks out the town repo's
tracked `.beads/identity.toml`, the city store's identity. A bead write made
from inside the tree must reach the city store, never a store bd would find by
walking up from the tree. `gc` resolves the city from the session's environment
before its working directory (`cmd/gc/city_context.go`), so the test is of
anything that runs bare `bd` there.

### Its formula

The town formula, `mol-polecat-town`, extends core's `mol-polecat-base`, as
core's direct-commit formula `mol-polecat-commit` does, and has that formula's
shape: no feature branch and no refinery. Where that formula's last step lands
the change, the town formula's puts it to the operator, and the landing their
yes starts is a formula of its own (below). It takes core's `load-context`, `preflight-tests`, `implement` and
`self-review` steps as core ships them, and has two of its own:

- its tree step checks the pour's base (below), cuts the tree above and records
  it on the bead;
- its last step puts the change to the operator with the town question
  (section 4), then removes the tree and drains.

The landing is a second formula of the pool's, `mol-town-land`, which the
operator's yes pours on the bead. Its one step runs the town landing for the
bead and drains. It extends nothing, since it builds nothing and reads no base
branch.

Core's `preflight-tests` re-fetches `origin/{{base_branch}}` and resets the tree
to it before it files a failure, and its `self-review` reads the change as the
diff and log from `origin/{{base_branch}}` to the tree's HEAD. In a town tree
that ref must be the town repo's default branch, which follows the live root,
since every change to it is pushed from the root (section 4). So the formula's
name takes core's `mol-polecat-` prefix, for which a sling sets `base_branch`
itself (`SlingFormulaUsesBaseBranch` and `SlingFormulaTargetBranch` in
`internal/sling/sling.go`). For a city-store bead slung to a city-scoped agent,
neither of which names a rig, it takes the default branch of the city root's
repository, the town repo's. For a bead in a rig's store it takes that rig's
default branch, as it must for the rig's own work, and decision 1 keeps a town
build already filed there in its store. The tree step therefore refuses a pour
whose `base_branch` is not the town repo's default branch, and its refusal
gives the sling that carries that branch,
`gc sling <town pool> <bead> --var base_branch=<branch>`, since a var given to
the sling wins over the one it sets (`BuildSlingFormulaVars` there). Here the
town repo and every rig default to `main`, read on 2026-12-31, so no town build
in this city meets the refusal.

Core's direct-commit formula pushes the tree's commit to origin and closes the
bead (`commit-and-push` in `mol-polecat-commit.toml`). That lands the change
with no person's yes, and it would leave the running city behind its origin
until something moved the root. So the town formula replaces that step rather
than taking it. A bead slung twice on one of the pool's formulas meets Gas
City's refusal of a second live run of one formula on a bead
(`checkLegacySourceWorkflowConflict` in `internal/sling/sling_core.go`), and the
landing refuses a bead whose landing it has recorded.

### Its checks

`mol-polecat-base` takes its check commands from formula vars, which a city
declares per rig. Gas City folds a rig's `formula_vars` into a pour only for an
agent that has a rig (`mergeRigFormulaVars` in `internal/sling/sling.go`), so a
town pour gets none. With every command empty, core's steps have the worker run
the quality gates in the repository's `CLAUDE.md` or `AGENTS.md`. The town repo
cannot keep such a file at its root, because every agent home in the city is
under that root, and a Claude session loads each `CLAUDE.md` above its working
directory. So the town doctrine gives the town's gates and their commands:

- the config-load check, which the landing also runs (section 4): Gas City's own
  `gc config show --validate`, run on a copy of the city with the tree as its
  root. It is the one check every town repo needs, since every town repo holds
  its city's config.
- `shellcheck` on each shell script the change touches.

A city that wants a town check of its own has no slot to declare it in, and
this design adds none.

### Its store

New town work is filed in the city store. The town repo tracks the city store's
identity, `.beads/identity.toml`, which Gas City keeps tracked at the city root
(`cityGitignoreEntries` in `cmd/gc/gitignore.go`), so the city store is the town
repo's store as a rig's store is its repository's, and the City store epic files
the city's own work there. A town build already filed in a rig's store goes to
the pool where it stands, as decision 1 keeps filed work in its store. A
city-scoped agent serves work in any store (`AgentIsCrossStoreEligible` in
`internal/agentutil/resolve.go`), and nothing on the town path reads a bead's
store to find its repository, since the tree is cut from the live root.

### The epic's line

The City store epic's stance keeps work that needs a project in a rig. A town
build needs the town repo, which no rig can hold:

- A clone of the town repo registered as a rig would check out the city store's
  identity file. gc reads a scope's project id from that file first and refuses
  to overwrite it with another (`writeProjectIdentityIfNeeded` in
  `cmd/gc/dolt_project_id.go`), so the clone's store would carry the city
  store's id or be refused one of its own.
- An existing rig's pool would rely on that rig being in the city, which the
  stance rules out.

So the design keeps the rest of the stance and states the one case it cannot
place: where the city root is a repository, its builds go to the town pool. Of
the stance's examples, a town build takes polecat work and a landing of its own,
and no review or pull request. A city whose root is no repository has no town
builds, and a worker handed one fails closed at its tree with that reason.

### Armed town work

No deferred-dispatch pass reads the city store, so a city-store bead armed to
start once its wait clears is never started, and the arm and wait verbs refuse a
city-store hand-off (`services/gctk/arm/arm.go`, `services/gctk/wait/wait.go`).
The town pool needs armed work to start, as a rig's pool does, for a build a
writer arms to start once its wait clears (section 7). tk-as1yzal builds that
pass on main: a city-scoped
copy of the rig's deferred-dispatch order that runs the same gctk pass on the
city store, with the verbs' refusal of a city-store hand-off taken out (the
approach its notes record on 2026-12-31). So the units build none of it, and the
effort's branch takes the pass once it is brought current with main after
tk-as1yzal lands (unit 4).

## 4. The question and the landing

### The question

The town formula's last step is one gctk verb, `gctk town ask <bead>`, run in
the tree that holds the bead's change. It does this, in order:

1. **It makes the change one commit.** It makes the tree's change, the worker's
   commits and any edit left, one commit on the commit the tree was cut at,
   with the message the worker gives it, signed by the worker's session. It checks the signature and that the commit's config
   loads, as the landing does (below), so a change that could not land is not
   put to the operator.
2. **It keeps the commit where the operator can read it.** It keeps the commit
   as the branch `town/<bead>` in the city root's repository, which the tree
   shares, and pushes that branch to the town repo's origin (call 6). No step
   before the landing touches the live root's files or the origin's default
   branch.
3. **It records the shown change.** It records the commit's id on the bead as
   the change the question shows.
4. **It files the question.** The question is a human gate on the bead, whose
   message the worker writes to the approval template of the waits skill
   (`skills/waits/approval.md`). It says what the change does in plain words,
   what a yes costs, such as the run the change needs, what a yes does and what
   a no leaves. It gives the commit's link on GitHub, the files it changes with
   their line counts, and the command that shows it in the city root,
   `git -C <city root> show <commit>`. It says what a stand-down does and that
   any other answer is taken as what to change (below).
5. **It releases the bead.** It returns the bead to open and clears its route
   and its worker's claim. The question filed in step 4 already holds the bead,
   so no pool offers it, and the bead waits on nothing but its question. The
   release comes before the arm, whose admission refuses a bead already
   dispatched (`Arms.admit` in `services/gctk/arm/arm.go`).
6. **It arms the landing behind the question.** It arms `mol-town-land` on the
   town pool to start once the question is answered, with `gctk bead arm`, so
   the deferred-dispatch pass over the bead's store pours it whatever answers
   the question (unit 4).
7. **It records the yes.** For a change with no run, it records the question's
   Accept as an answer,
   `gctk bead recommend <bead> --gate <question> --act answer --sentence "<what a yes lands>"`,
   since the armed landing already carries the work once the question is
   answered, and the recommendation refuses a start on an armed bead
   (`services/gctk/recommendation/act.go`). For a change with a run, it records
   no Accept. The question is then an action only the operator can perform,
   assigned to them as the waits skill's "Wait on a person" assigns one, and it
   gives the one command that lands the change and then makes the run (below
   and section 5).

The worker then removes its tree and drains. The kept branch holds the change
while the question waits, and no session is held for it.

### Where the operator sees it

The question is a human gate on the build's bead, so it is on the board's page
for the bead's store, in that page's Needs you list, and the mayor's sitting
reads it as one of the needs `helm-svc board --json` prints
([human-engagement.md](../../docs/human-engagement.md), "A mayor sitting"). New
town work is filed in the city store, so its question is on the city store's
page. A town build already filed in a rig's store, such as gc-fsgf5l (section
9), puts its question on that rig's page. The board was read on 2027-01-01 with
no question on the city store's page, so unit 3 proves a town question shows
there. The mayor's sitting takes a yes with
`gctk bead accept <bead>`, which the work skill names as the one writer that
takes a recommendation and which the board's Accept runs too. No second place
is added. The rework brief records that the sitting offered the mechanik as
one, and the operator did not take it up.

### What the answer does

Every answer to the question frees the landing armed behind it, except a
stand-down, which removes the arm first. The landing reads which answer the
question took before it does anything else (The landing, step 1, below), so the
arm starts a landing only the Accept lets land.

- **A yes** on a change with no run is the question's Accept. It answers the
  question and records the acceptance on it, and the deferred-dispatch pass
  pours the armed `mol-town-land` on the town pool. A town worker claims the
  landing and runs it. Unit 3 proves that the arm pours on the town pool, for a
  bead in the city store or a rig's.
- **A yes on a change with a run** is the operator running the question's one
  command in a terminal on the host (section 5). The landing removes the arm
  before it does anything else, with `gctk bead disarm`.
- **A no that drops the change** is a stand-down,
  `stand-down.sh <bead> --key <the question's key> --ruling "<why>"`, which
  removes the arm, answers the question and closes the bead with nothing
  landed.
- **Any other answer** is taken as what to change, whether the operator gives
  it on the board, a sitting writes it for them or it is resolved by hand. The
  armed landing pours, finds the answer is not the Accept, lands nothing, and
  sends the bead back to the town pool with the answer in the bead's notes as
  what to change. The new worker cuts its tree at the root's HEAD, takes the
  kept commit as its start, makes the changes and asks again with a new
  question. When the answer asks for no change, such as a yes typed by hand or
  a change with a run answered on the board, the worker puts the same change to
  the operator again. So every answer ends with the change landed, dropped or
  put to them again.

### What lands

What lands is the commit the question showed. The landing reads the commit's id
from the bead, never the branch, so a later push to `town/<bead>` lands nothing.
The tree is gone once the question is put, so only the root can have moved
since.

- **The root has not moved.** When the root's HEAD is still the commit's parent,
  the landing moves the root to the shown commit itself.
- **The root has moved**, as it does at each of the mechanik's config edits,
  about five a week (section 1). The landing replays the shown commit on the
  root's HEAD, and lands the replay only when its patch is the one shown, by
  `git patch-id --stable`, and its config loads.
- **The change is no longer the one shown.** A change that no longer applies,
  whose patch the replay changes, or whose config no longer loads on the new
  HEAD is not the change the operator said yes to. The landing sends the bead
  back to the town pool with why, and the new worker rebuilds it on the new HEAD
  and asks again.

Two changes waiting at once are each cut at the root's HEAD of their time, so
the second to land is replayed on the first, and it is asked again only when
the two meet.

### The landing

The landing is one gctk verb, `gctk town land <bead>`. A town worker runs it
from `mol-town-land` once the operator's Accept has poured that formula, and the
operator runs it in a terminal for a change with a run. It works in a linked
worktree of its own at the root's HEAD, as the town tree is cut. Its path has
no pull request, no review run, no refinery and no merge on GitHub. A city
conversation's edit runs the same call once tk-pnmylw2.4 lets a conversation be
held on a city bead, so that work builds no second path. This design designs no
conversation.

It does this, in order:

1. **It reads the answer and the live root.** From `mol-town-land`, it goes on
   only when the question's answer is its Accept, the answer that names the
   token of the acceptance Accept records on the question (`gc.acceptance` in
   `services/gctk/recommendation/recommendation.go`). It sends the bead back with
   any other answer (What the answer does, above), and so a change with a run,
   whose question holds no Accept, always goes back from a city session. For a
   change with a run, it goes on only in a shell that no city session owns,
   since the operator runs that command themselves, and it first removes the
   arm behind the question. It fetches the origin, and goes on only while the root is on the
   default branch with no uncommitted change to a tracked file, and the
   origin's default branch is the root's HEAD or a commit the root already
   holds, as it is in the seconds between the mechanik's commit and its push.
2. **It makes the shown change one commit on the root's HEAD.** The commit is
   the shown commit itself, or its replay on the root's HEAD (What lands,
   above), signed by whoever runs the landing. It checks the signature, since
   the town repo's origin checks none.
3. **It checks that the config loads.** It runs `gc config show --validate` on a
   copy of the city that holds the commit's tree, beside links to the root's
   untracked entries, such as the rig checkouts, and a copy of `.gc/site.toml`,
   as the checkout reconcile builds its copy for a rig's incoming tree. It
   refuses the commit when its config does not load, or when the check cannot
   run, whether or not the root's own config loads. A commit that fixes a root
   whose config does not load passes, because its own config loads.
4. **It moves the live root to the commit.** It fast-forwards the root with
   `git merge --ff-only --no-overwrite-ignore`, as the checkout reconcile moves
   a rig's checkout, so git refuses rather than overwrite a change in the root.
   Git also refuses when the root has moved since step 1, and the landing then
   starts again from step 1 on the new HEAD.
5. **It pushes the root.** It pushes the root's default branch to the origin.
   A push can fail after the origin took it, when its answer is lost, so when
   the push still fails after it tries again, the landing reads the origin's
   default branch. When that branch holds the landed commit, the push took, and
   the landing goes on. When it does not, the commit did not reach the origin,
   and the landing moves the root back to the commit it held before the
   landing, with `git reset --keep`, so the root is where it was. The root
   keeps the landing instead when the origin cannot be read, since moving it
   back then could leave the origin ahead of it. It keeps it too when something
   was committed on the landed commit since, or when git refuses the reset over
   a change in the root. In each such case the landing files a gate that names
   the commits the origin may lack, which the next push from the root carries
   once the origin takes one. Once the push has taken, it deletes the branch
   `town/<bead>` on the origin and in the root.
6. **It records the landing.** It records the landed commit on the bead. For a
   change with no run, it closes the bead as landed. For a change with a run, it
   makes the run (section 5).

A refusal at step 2 or 3 sends the bead back to be rebuilt and asked again
(What lands, above). A refusal at step 1 over the root or the origin is the
landing's to wait out or put to a person (One place where changes land, below).
In the operator's terminal the landing prints each refusal and files the same
gate or hand-back, so the board shows where the change stands.

The root moves first and the push follows because the mechanik commits in the
root too. Moving the root first lets git order the two writers: a landing the
root moved under is refused and made again on the new HEAD, and a mechanik
commit made after the landing sits on the landed commit. Pushing first could
leave the origin holding a commit the root then could not take, beside a
mechanik commit the origin would refuse, and the default branch would have two
histories.

### One place where changes land

Every change to the town repo's default branch is made in the live root and
pushed from it, by the mechanik's direct commit or by the landing. So the origin
is never ahead of the root except by a write made outside the city. The root is
ahead of the origin only between a commit and its push, inside the landing and
inside the mechanik's commit and push, or while the origin takes no push, which
the landing's gate names (step 5). No pass brings one to the other, and the
checkout reconcile still leaves the city root as it is
(`assets/scripts/reconcile-rig-checkouts.sh` lists only rigs that are not the
city's own). A waiting change's branch, `town/<bead>`, is a branch of its own on
the origin, and the default branch takes nothing from it but what the landing
puts on the root.

The landing finds the root not ready in two cases:

- **The root has an uncommitted change.** Someone is making an edit there, most
  often the mechanik, and the landing tries again over a few minutes. When the
  change is still there, the landing files a gate that names its files. A change
  left uncommitted in the live root is live and on no record, which is one of
  the things the operator named ("we get uncommitted changes").
- **The origin holds a commit the root does not.** That is a write made outside
  the city, such as the PR the operator squashed on GitHub, the one such commit
  in ten weeks. The landing refuses and files a gate that names the commits, for
  a person to bring the root up to them. The mechanik's push meets
  the same refusal from GitHub at once.

### What signs the commit

A commit is signed by the agents' signing key, which the session's home git
config names. Each agent home's `.gitconfig` is a link to the host account's
own, read for every home on 2027-01-01, so a landing the operator runs in a
terminal on the host signs with the same key, and one that cannot sign is
refused before the root moves. The mechanik's commits are signed the same way: the last twelve
on the town repo's default branch, read on 2026-12-31, each carry a good
signature. The town repo's origin requires none, since its default branch is
unprotected and it has no rulesets, read the same day. So the landing checks the
signature itself, and the authority map's "lands as one signed commit" holds for
a landed commit as for the mechanik's.

## 5. When a landed change takes effect

The city reads each file from the root as it does now, so a change takes effect
as soon as the root holds it:

- `city.toml`, `pack.toml` and `packs.lock` at the controller's reload, which
  Gas City starts when a watched config file changes (`WatchTargets`);
- a script the city runs from the root, such as the Dolt window, at its next
  run;
- a setup step only when it is re-run. The town repo's setup README says every
  step is idempotent and safe to re-run, but nothing re-runs one on its own;
- the script that builds `gc`, at the next build of `gc`.

### A change that needs a run

A change that takes effect only once something runs records the run's exact
command on its bead before its question is put. Its question asks the operator
for one act: to run `gctk town land <bead>`, with gctk's full path, in a
terminal on the host. That command lands the change as section 4 says and then
makes the run in the same terminal, so what runs is the landed change and the
run's own prompts reach the operator. Their running it is their yes, since the
question holds no Accept a worker could act on, and a landing in any city
session sends this change back rather than land it (section 4, step 1).

A yes on the board cannot make the run. Setup steps ask before each disruptive
act on a TTY, such as building `gc` and `bd` or restarting the supervisor, and
a headless run "does none of them and logs what it left undone", as the town
repo's setup README says. A town worker has no terminal the operator answers
at. So the one act is the command, and the board shows the question with the
command to run, with no Accept beside it.

Once the run exits 0, the landing answers the question and closes the bead as
landed and run. When the run fails, the bead and its question stay open with a
note of the run's exit and its last lines. The same command again makes only
the run, since the bead records its landing. No closer is armed and no second
question is asked.

## 6. The mechanik's share and the city's turns

### Its share

The operator's 11-28 words bound it: "At most, you should be asked to do some
specific item, like update city.toml, which is outside the reach of other
agents." The mechanik's share is such a specific item, an act the bead states
whole:

- an edit to the live root's `city.toml`, `pack.toml` or `packs.lock` that can
  be worked out from the bead, made as one signed commit on the town repo's
  default branch once `gc config show --validate` passes on the root, a held
  fast-forward's fix included (section 7), and pushed;
- a host command or a recipe of the pack's that the bead gives exactly, such as
  a one-off run against the Dolt stores that a design names, or standing up an
  integration effort, whose recipe (`skills/work/integration-effort.md`)
  pushes from a rig's checkout, which no worker or sitting may do.

Once the town pool exists, a worker can make a config edit too, through the
landing, so "outside the reach of other agents" no longer draws the line by
itself. Neither does review, since no agent reviews either path. The line is
what the act asks of the mechanik. An act stated whole takes a moment of its
turn and leaves nothing to work out, which is the specific item the 11-28 words
allow. Work that needs working out, such as writing or fixing a script, is a
build, and a build in the mechanik's session is what the initiative removes. It
runs in the operator's standing conversation with nobody there when they are
away, and it is made in the running checkout, where the city can run a script
before it is finished. A worker builds in a tree of its own, in a session that
is no one's conversation, and puts a checked commit to the operator, whose yes
lands it in one step.

Keeping config edits with the mechanik, and reading the 11-28 words as covering
host commands and recipes as well, is this design's reading of those words,
which name city.toml as an example. Keeping config edits out of the pool follows
the question the operator answered on 12-27, which set "a config edit" apart
from the builds it asked about. That a config edit lands with no yes from the
operator, as now, is the operator's ruling of 2027-01-01: their "yes, send it
back" answered the sitting's point that config edits stay the mechanik's and
land with no yes.

A writer applies the share from the bead. When the bead's remedy is one of these
acts and nothing in it needs working out, the bead goes to the mechanik. When
the remedy needs working out, or touches any other file of the town repo, it
goes to the town pool. A change to the pack goes to the pack's rig, and a policy
call over the city's config stays the operator's ruling.

### What it does with a turn the city gives it

The mechanik tells the city's turns from the operator's by their text, as the
pack's feedback rule already has every attended session do: "Text the city sends
into that session is still the city's"
(`template-fragments/file-feedback-observations.template.md`). On a city turn
the mechanik:

1. reads its hook with `gc hook`;
2. does the act of each handed bead within its share, and records it on the
   bead;
3. sends each other handed bead to its owner by the work skill's writer, with a
   note on the bead that names who handed it and why its act is not the
   mechanik's, so the writer can be fixed where it is written;
4. leaves mail for the operator's next turn, and ends its turn.

It starts no design, no build and no investigation on a city turn, and answers
no mail. The operator's next turn picks up whatever waits. The wake text in
`agents/mechanik/agent.toml` says the turn is the city's and gives these four
moves, and the prompt carries the rule whole.

## 7. The writers

### How work reaches the pool

- **From a conversation.** A sitting that rules a town build files it in the
  city store, or takes its subject when the subject is the build, and sends it
  by the work skill's "Send a bead to a pool on a formula", with the pool's
  qualified name: `gc sling <town pool> <bead>` pours the town formula. A build
  that must wait is armed to start once its wait clears.
- **From a placement.** A sitting that places a held town build, such as the
  po's, does it with `gctk bead place --route <town pool>`, which sends it, or
  arms it while a park or a blocker holds it.
- **From a first reaction.** Its actionable exit routes a town build to the
  town pool with `--route <town pool>`, and its blocked exit arms the route with
  `--then-route`, from the store the bead stands in.

A city-scoped agent's qualified name has no rig in it (`QualifiedName` in
`internal/config/config.go`). The placement and the wait verb refuse a route
with no rig in it, because "a pool's queue is matched by its exact <rig>/<pool>
name, so a bare one reaches nobody" (`services/gctk/place/place.go`,
`services/gctk/wait/wait.go`), and the first reaction's exit refuses one for the
same reason (`services/gctk/reaction/dispose.go`). Unit 6 teaches the three a
city-scoped pool's name.

### What each surface says

Each surface that sends a town build to the mechanik, and what it says once the
pool exists. The units change each one, except the rows that say unchanged.

| Surface | What it says now | What it says once the pool exists |
|---|---|---|
| [authority-map.md](../../docs/authority-map.md), "Edit the town repo" | the mechanik edits all of the town repo by direct commit, and "no pool works the town repo" | the mechanik's share, by direct signed commit, and every other town change by the town pool, put to the operator and landed through the landing on their yes, each made in the live root and pushed from it |
| authority-map.md, "Close a work bead (anchor)" | it names the direct landing's script, the landing order, the disposition writer and a human, and a work bead may not "be closed by its own polecat" | it also names the town landing, once the root and the origin hold the landed commit and any run the change needs has exited 0. Its may-not names the town landing as the close a worker's own session or the operator's terminal makes, because the landing checks the operator's yes, the root and the origin before it closes, as core's direct-commit formula closes its own bead |
| authority-map.md, the row that moves a live `rigs/*` checkout | it sends a held fast-forward's bead to the mechanik, because the edit that clears the hold is a town edit | unchanged: that edit is a config edit, within the mechanik's share |
| [architecture.md](../../docs/architecture.md), the mechanik in How humans engage | it "owns how the city works and every edit to the town repo" | this design's change to the page states the share, and its Debt entry says the pool is not built yet, which unit 6 removes |
| `skills/work/SKILL.md`, "Send a bead to a named agent" | the mechanik is a named agent that takes work by route | the mechanik is handed only its share. A town build goes to the town pool, as "Send a bead to a pool on a formula" sends a rig's |
| `skills/work/SKILL.md`, "Stand up an integration effort" | an effort that is no design convoy goes to the mechanik, which runs `integration-effort.md` | unchanged: the recipe is an act no other agent may do, so it is within the mechanik's share (section 6) |
| `agents/mechanik/prompt.template.md` | its outputs are "`city.toml` edits and the beads that carry structural work to polecats" | its share, the rule for a city turn, and the town pool for every other town change |
| `agents/mechanik/agent.toml` | the wake text ends "then act accordingly" | the wake text of section 6 |
| `agents/proactive/prompt.template.md` | "A town-repo edit (`city.toml`, `packs.lock`) is mechanik's direct edit", handed with `--assign` or armed with `--then-assign` | the mechanik's share is handed to it as now. Any other town build is routed to the town pool with `--route`, or armed with `--then-route` |
| `specs/tk-1tfzr71.158/design.md` section 12, `specs/tk-1tfzr71.98/design.md` section 6 | they give the mechanik town changes, and say a named agent hears of ready work by route and nudge | unchanged: a spec records its moment ([file-structure.md](../../docs/file-structure.md)) |

A held fast-forward's fix is a config edit, so the reconcile's hand-off to the
mechanik stays, as the table's row for it says, and the fix takes the
mechanik's check on the root before its commit, as every config edit does
(section 6). A fix that can load only once the rig has moved, such as an entry
renamed to an agent only the incoming tree defines, fails that check. The
mechanik then commits nothing, and it writes why in a note on the reconcile's
bead and leaves it, as that bead asks when no edit that passes can be worked
out from it. The reconcile's next pass then puts the hold to a person, as the
bead says (`assets/scripts/reconcile-rig-checkouts.sh`). No such fix has been
needed: read on 2026-12-30, none of the 23 beads the reconcile has filed was a
held fast-forward, the last filed on 2026-11-17.

## 8. Mail and the route reminder

Upstream's route reminder nudges a bead's `gc.routed_to` target and reads no
assignee (`internal/bootstrap/packs/core/assets/scripts/nudge-on-route.sh` at
upstream b463ed37e5). A mail sets an assignee and no route, so upstream never
nudges for one. The fork's patch, PR 311 on the gascity fork, which the
operator approved with "I'll accept, approving" in conversation gc-woukr6 on
2026-12-21 (the gascity bead gc-pn2gms records it), counts "a bead's assignee or
route coming to name a target it named neither of before". It skips a session
that wrote the event handing the bead to it, "because that session already
knows". A mail is a bead created with its recipient as assignee, so the patch
nudges each mail's addressee.

The record since the reminder came back on, at 2026-12-28T04:30Z:

- 188 mails were filed in the city store from 2026-12-28T04:48:27Z to
  2026-12-30T23:11:52Z.
- 173 of them were the context-cycle mail gc writes for a session to itself, all
  labelled `gc:auto-handoff`. All 19 created in the three hours to
  2026-12-30T23:29Z arrived as a `bead.created` with the actor
  `cache-reconcile`, so the patch's self check, which compares the target with
  the event's actor, cannot see one as the session's own. This design's own
  session was nudged for its own context-cycle mail of 22:56Z, which had no
  body.
- The other 15 went to people (7), to witnesses (7), which the pack's mail wake
  already wakes, and to the mechanik (1). The mechanik's nudge for that one is
  the 2026-12-28 case of pattern tk-b237zdv: a mail sent without `--notify` at
  11:05:26Z, and the nudge 30 seconds later.

The reminder should not nudge for mail at all. A mail is no hand-off of work.
The course the operator approved on 2026-12-20 gives a mail's turn to its
sender: "Mail with `--notify` ... asks the recipient for a turn", and "The
sender decides whether it's critical". The pack's mail wake, the mail-notify
orders (`orders/mail-notify-on-send.toml` and its siblings), is the exception,
and this design keeps it: it gives each converse sitting and each witness a
turn for mail it has not read, whether or not its sender passed `--notify`. The
fix is in the fork's patch, where the reminder reads
each bead's events: it skips a bead whose type is `message`. It is a few lines
and one test case in the gascity rig, a fix to the fork's own patch that
restores upstream's behavior for mail, which is the kind of patch
[fork-patching.md](../../docs/fork-patching.md) lets the fork carry.
gc-uk39mn carries it, filed deferred in the gascity store with this design, and
unit 8 opens it once this design is approved. Upstream's issue 1966 is still
open. Its maintainers' design decision there, of 2026-06-28, has coordinator
sessions wake on mail with a debounce. That is the reconciler waking a session,
which no release builds yet, and not the route reminder's nudge, so the fix
does not undo it.

## 9. The town's pre-push hook build

gc-fsgf5l, in the gascity store and held for placement, would replace the town
repo's passthrough `setup/files/githooks-agent/pre-push` with a hook that runs
the beads chain and the ownership guard and answers the Go suite from the pushed
head's recorded test run. It is a town build past a config edit, so it goes to
the town pool. It also waits on tk-z8hp4gh, which declares the gascity rig's
check commands, and no blocks edge holds across stores.

Decision 1 keeps filed work in its store, and the town pool serves a bead in any
store (section 3), so gc-fsgf5l stays where it is, held, until tk-z8hp4gh has
landed. Then the sitting that places it sends it to the town pool with
`gctk bead place --route <town pool>`. Unit 9 writes this into gc-fsgf5l's
notes, and its first live build is the town path's first proof in the running
city.

## 10. What it leaves out

- **The city's other work.** A host fault, a Dolt problem or a failing doctor
  check that changes no repository is the City store epic's other work, and so
  are filing the city's findings in the city store, its placement and its first
  reaction. The town pool takes town builds. It can take other city work later
  on another formula, as the dog takes Dolt formulas.
- **A conversation on a city bead.** Holding one is tk-pnmylw2.4's. This design
  gives it the landing and designs no conversation.
- **Where work waits that only an interactive agent can do.** tk-rl8gz4b.38 asks
  that for every such seat. This design settles the mechanik's part, what may
  be handed to it and what it does on a city turn, and unit 7 notes that on
  tk-rl8gz4b.38. The other seats stay that bead's.
- **The deletion schedule.** No code this design changes is on
  [built-once-target.md](../../docs/built-once-target.md#the-deletion-schedule)'s
  schedule.
- **An offer upstream.** Whether the fork's reminder fix, or a landing in a
  city's live root for core's direct-commit formula, goes to Gas City upstream
  is the operator's send.

## 11. The surface

The units add:

- a city-scoped agent, the town pool, with its prompt;
- the town formula, `mol-polecat-town`, a cluster of formula steps over core's
  `mol-polecat-base`, and the landing formula, `mol-town-land`, of one step;
- in gctk, the town tree, which checks the pour's base, cuts a bead's tree at
  the live root's HEAD and records it on the bead; the town question,
  `gctk town ask`, which commits the change, keeps it on its branch, files the
  question, releases the bead, arms the landing behind it and records its yes; and the town landing, `gctk town land`;
- a branch on the town repo's origin for each waiting change, `town/<bead>`,
  which the landing deletes;
- records on a town bead of the change its question shows and of the run its
  change needs, which only the question and the landing read;
- in gctk, a city-scoped pool's name as a route of the first reaction's exit,
  the placement and the wait verb, and as the pool the question's arm names,
  where it does not reach the pool already;
- in the gascity rig, the reminder's skip of mail.

The city-scoped deferred-dispatch pass is tk-as1yzal's, on main (section 3).

The search behind each is in [gas-city-search.md](gas-city-search.md). The town
landing is a pack noun, a mechanism the pack keeps where Gas City has none, so
unit 1 lands its warrant in [warrants.md](../../docs/warrants.md). The town
question is a pack noun too, a hold of a finished change for a person's yes, so
unit 2 lands its warrant there. The town tree is the town formula's override of
core's placeholder tree step, so unit 2 adds it to the warrant "The work
formula's overrides" there.

## 12. The units

tk-pnmylw2.2 files each unit as a bead under tk-pnmylw2 in the gc-toolkit store,
with `target` integration/tk-6u51vln, blocking tk-6u51vln and tk-pnmylw2.3,
except unit 4, which is tk-as1yzal and lands on main, and unit 8, which is
gc-uk39mn in the gascity store. Each unit's change is its smallest form that
runs, proved by its tests or by a scratch city.

| Unit | What it delivers | What proves it | Waits on |
|---|---|---|---|
| 1. The town landing | `gctk town land` of section 4 in gctk, with its warrant: the read of the yes and the live root, the shown commit or its replay as one signed commit, the config-load check on a copy of the city, the fast-forward, the push, the read of the origin when the push fails and the rollback of a commit the origin does not hold, the deletion of the waiting branch, and the landing's record and close | tests on a scratch origin and live checkout in which a landing of an accepted question ends with the shown commit in the checkout and on the origin, its branch deleted and its bead closed; a checkout that moved since the question lands a replay whose patch is the one shown, and a replay whose patch differs, that no longer applies or whose config does not load sends the bead back with nothing moved; a question answered other than by its Accept, and a change with a run landed from a city session, send the bead back with nothing moved; a commit the checkout took under the landing is landed on; an uncommitted change in the checkout is waited for and then refused with its files named; an origin ahead of the checkout is refused; a config that does not load moves nothing, whether or not the checkout's own config loads; a push the origin did not take leaves the checkout where it was, a push the origin took but whose answer was lost goes on to the close, and a push whose outcome cannot be read or whose rollback git refuses leaves the landing in the checkout behind a gate that names the commits; and an unsigned commit and a bead already landed are refused | |
| 2. The town pool builds a change and asks | the city-scoped agent with its prompt and the town's gates of section 3, the town formula, `mol-polecat-town`, with its tree step and its question step, the town tree in gctk, with its check of the pour's base, added to the warrant of the work formula's overrides, and `gctk town ask` of section 4, with its warrant | tests of `gctk town ask` in which a change ends as one signed commit on its branch in the checkout and on the origin, with the checkout's files and the origin's default branch unchanged, a question on its bead written to the approval template with the commit's link, the bead returned to open with its route and claim cleared while the question holds it, and only then the landing armed on the town pool behind the question, so the arm's admission takes it, the Accept recorded as an answer for a change with no run and the question assigned to the operator with the command for a change with a run; a change whose config does not load asks nothing; and a scratch city in which a city-store bead and a rig-store bead, each slung to the pool, end with a question and nothing landed, a bead write from a town tree reaches the city store, a city-store bead slung bare in a city whose town repo defaults to a branch other than `main` pours with `base_branch` at that branch and its self-review reads its change from it, and a rig-store bead whose rig defaults to another branch is refused at its tree with the sling that names the town's branch | 1, 4 |
| 3. The operator's answer lands the change or sends it back | `mol-town-land`, poured on the town pool by the question's arm once the question is answered, for a bead in the city store or a rig's, the run a change needs made by the landing in the operator's terminal (section 5), and what a stand-down and any other answer do in the question's message | a scratch city in which a town question shows on the board's page for the city store, its Accept frees `mol-town-land` on the town pool and the bead ends landed and closed, a stand-down removes the arm and closes the bead with nothing landed, an answer given on the board lands nothing and ends in a new question on the bead with the change rebuilt to it, and an answer that asks for no change ends in a new question with the same change; and tests in which a landing whose bead records a run makes the run after the root holds the change, closes the bead and answers the question on exit 0, leaves both open with a note on a failed run, and makes only the run when called again | 1, 2 |
| 4. Armed city-store work starts | tk-as1yzal: the city-scoped deferred-dispatch pass, and arm and wait verbs that accept a city-store hand-off, on main. tk-pnmylw2.2 files the request that brings the effort's branch current with main once tk-as1yzal lands, by the effort skill's "Bring the effort's branch current" with `--waiting-on tk-as1yzal`, and unit 6 waits on that request | tk-as1yzal's own proof, and the branch holding its change once the request closes | |
| 5. The mechanik keeps its share and leaves the city's turns alone | the mechanik's prompt and wake text of section 6, with the config check on the root before each config commit, a held fast-forward's fix included (section 7) | a scenario in which the mechanik, on a city turn, is handed a town build and a config edit, and makes the edit and sends the build on | |
| 6. Every writer sends a town build to the town pool | the authority map's rows, the work skill and the first reaction's routing of section 7, the first reaction's exit, the placement and the wait verb taking a city-scoped pool's name, and the architecture page's Debt entry removed | tests of the three verbs in which a town build is routed, placed and armed to the town pool by its name, the first reaction's dispose tests for a town build in the city store and one in a rig's store, and `make lint` | 2, 3, 4, 5 |
| 7. tk-rl8gz4b.38 takes the mechanik's part as settled | a note on tk-rl8gz4b.38 naming sections 6 and 7 | the note | approval |
| 8. Mail draws no route reminder | gc-uk39mn in the gascity store: the fork's reminder skips a message bead | the fork's script test: a mail created assigned to a session draws no nudge, and a bead handed to a session still draws one | approval |
| 9. gc-fsgf5l knows where it goes | the placement of section 9, in gc-fsgf5l's notes | the note | approval |

Units 7, 8 and 9 are acts of tk-pnmylw2.2 itself and change nothing on the
branch: two notes, and gc-uk39mn opened and routed to the gascity rig's polecat
pool on `mol-polecat-work`, which the operator's approval of call 5 sends. Unit
8's change lands through the gascity rig's own PR to its default branch, and
the city runs it once its `gc` is rebuilt.

Once the effort lands, the first town build the pool takes, gc-fsgf5l's or the
next one filed, is the proof that the whole path runs in the live city: its
question reaches the operator, and their answer lands it or sends it back.
