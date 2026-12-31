---
name: Design — the town worker pool, its landing path and the mechanik's share
description: Use when you approve or build the design of the initiative tk-6u51vln (design child tk-pnmylw2.1, under the City store epic tk-pnmylw2), or when you decide where a change to the town repo goes. It gives what the operator approves on one screen, the rulings it builds on with where each was given, the town repo's measured load, a city-scoped pool that builds town-repo changes through the pack's PR path, how those changes land and go live, which town work stays the mechanik's and what it does with a turn the city gives it, what each writer says once the pool exists, why mail stops drawing the route reminder's nudge, where the town's pre-push hook build goes, the surface and the units. It was read against the pack at integration/tk-6u51vln 2a8c45b71, Gas City upstream main b463ed37e5, Gas Town at gascity-packs main d2eca32560b1, and the gascity rig's fork at main bfa3e9c20c.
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
design moves that work to a pool of workers whose changes reach you as pull
requests. The mechanik keeps the acts a bead states whole that no other agent
may do, such as a config edit, and it does nothing else with a turn you did not
give it. Approving
accepts the calls below and starts the build: the implementation task
(tk-pnmylw2.2) files the units of section 12 under the City store epic, they
land on the effort's integration branch, and that branch reaches main through
one PR you review.

1. **Town builds take the pack's whole PR path, as a rig's builds do.** A
   city-scoped pool builds each change in its own tree of the town repo and
   opens a PR on the town repo's GitHub origin. The review run checks it, you
   approve it, and a town refinery merges it. This is most of the build, because
   each piece of that path that assumes a rig, from the worker's tree to the
   merge, learns the city root. Each learns it in gctk, so the shell that
   decides for those pieces today moves into Go as it does (section 4). It
   departs from the City store epic's stance that work needing a project stays
   in a rig, since no rig can hold the town repo's work (section 3). Other course: the worker opens the PR,
   and you review and merge it on GitHub yourself. That leaves out the town
   refinery, the review run's city case and the city's PR orders, but no agent
   reviews a change before you, and nothing closes the bead when you merge.
2. **The mechanik keeps only an act that the bead states whole and no other
   agent may do.** Such an act is an edit to `city.toml`, `pack.toml` or
   `packs.lock` that can be worked out from the bead, which stays the
   mechanik's signed direct commit, or a host command or pack recipe the bead
   gives exactly. Every other change to the town repo goes to the pool, a
   one-line change to a setup script included. Other course: any
   town edit the bead states whole stays a direct commit. Of the 42 builds past
   a config edit in the last ten weeks, 25 added fewer than 40 lines, and those
   are the ones it could keep out of your review. But a setup script, which runs
   on the host as you, would then change with no review.
3. **On a turn the city gives it, the mechanik acts only within its share.** A
   turn you did not type is the city's: a nudge, a reminder, hook output or a
   mail's arrival. On such a turn the mechanik does a handed bead's act when the
   act is its own (call 2), sends any other handed bead to its owner, leaves
   mail for you, and stops. Its wake text stops ending "then act accordingly".
   Other course: it acts on whatever it is handed, as now, and an unattended
   build like the one on 11-28 can happen again.
4. **A merged change goes live when the live city root moves to it, and a run
   it needs is put to you.** The checkout reconcile fast-forwards the live city
   root to the merged default branch on its next pass, and leaves the root where
   it is when the merged config would not load. From there the city reads each
   file as it does now. A change that takes effect only once something runs,
   such as a setup step's re-run or a rebuild of `gc`, says so in its PR, and
   once the live city root holds the merge, a gate on its bead asks you to run
   it, with its exact command, so what you run is the merged change. Other
   course:
   the mechanik is handed that run as a host command its bead states, and runs
   it on its own. That asks nothing of you, but it is a mechanik turn with
   nobody there for each such merge, about two a week by the record, where
   setup steps changed 20 times in ten weeks.
5. **The route reminder stops nudging for mail.** As the fork's patch runs it
   here, it counts each mail as a hand-off and nudges the mail's addressee. Of
   the 188 mails since it came back on, 173 were the mail gc writes for a
   session to itself when its context cycles. The fix is a few lines in the
   fork's reminder so that it skips mail, which matches upstream's reminder and
   the course you approved on 2026-12-20 (section 8). A mail then asks for a
   turn when its sender passes `--notify`. The pack's mail wake still gives each
   converse sitting and each witness a turn for mail it has not read, with or
   without `--notify`, as it does now. Other course: keep the reminder as it is,
   with a nudge for nearly every mail, most of them to a session about its own
   mail, and a city turn for the mechanik for each mail it gets.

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
  the mechanik and the operator." Decision 1 of the same notes bears on section
  9: "Work already filed in the wrong store stays where it is; only new work
  changes store."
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

The record does not say which builds the mechanik made with the operator in the
conversation. It does not need to, since the 11-28 session was one build made
alone.

The preference holds against this load. Builds past a config edit have come
about four a week for ten weeks, and each one is either the operator's time in
the mechanik's conversation (the mayor's option 1), a build nobody watches
(option 3), or a PR the operator reviews (option 2). The setup option 2 asks
for is agent work, done once. What tells against the lean is the small builds:
25 of the 42 added fewer than 40 lines, and for one of those a PR's review can
cost about what doing it with the mechanik would. Call 2's other course is the
one that would keep those out of review.

## 2. How a town build goes

1. A writer files the build in the city store and routes it to the town pool on
   `mol-polecat-work`, or arms it to start once its wait clears. Section 7 says
   which writers do this.
2. A town worker claims it, cuts a tree of the town repo from its origin's
   default branch, builds the change, runs the town's checks and its
   self-review, pushes its branch to the town repo's origin, and hands the bead
   to the town refinery.
3. The town refinery opens the PR as a draft and puts it on the pending record,
   and the landing order starts the review run on it.
4. The operator reviews the PR and approves it.
5. The town refinery merges it, and the bead closes. A bead whose change needs
   a run stays open.
6. On its next pass the checkout reconcile fast-forwards the live city root to
   the merge, once the merged config loads, and Gas City reloads the config the
   move changed. Once the root holds the merge, the landing order files the
   gate for a change's run on its bead. The change goes live when the operator
   answers it, and the bead closes then.

## 3. The pool

### Where it is declared and what it runs

The pool is declared in the pack, as a city-scoped agent beside the mechanik and
the mayor, so every city that runs the pack has it, and it costs nothing until a
bead is routed to it. Its shape is the dog's, Gas City's city-scoped worker in
Gas Town (`gastown/agents/dog/agent.toml`): `scope = "city"`,
`wake_mode = "fresh"` and `min_active_sessions = 0`. It differs from the dog in
what it runs. The dog executes "infrastructure maintenance formulas"
(`gastown/agents/dog/prompt.template.md`), and the town pool runs the pack's
work formula, `mol-polecat-work`, whose end is a pull request. Its prompt is the
polecat's, with a fragment for the town repo. This design calls the pool the
town pool, and the units name its agent.

Its cap is two workers, and it bounds what runs at once. The 42 builds past a
config edit fell on 21 days, about two a day on a day that had any, and each
worker has its own tree, so two workers keep a day's builds from waiting on
each other. A third build
waits for a free slot, which costs it time and nothing else, and a cap set too
high costs nothing until work arrives.

### Its tree

Each bead gets its own worktree of the city root's repository, cut from the
freshly fetched default branch of the town repo's origin, beside the rigs' trees
under `.gc/worktrees/`. A worker's home is never the live city root either, so no
git command a worker runs reaches the root's checkout.

Gas City already reads the city root as the repository of a city-scoped pour.
A sling resolves a pour's base branch from the bead's rig, then the agent's
rig, and else from the default branch of the city path's own repository
(`SlingFormulaRepoDir` and `SlingFormulaTargetBranch` in
`internal/sling/sling.go`). So a town bead's pour gets the town repo's default
branch with no change.

A town tree carries one risk, which unit 2 tests. It checks out the town repo's
tracked `.beads/identity.toml`, the city store's identity. A bead write made
from inside the tree must reach the city store, never a store bd would find by
walking up from the tree. `gc` resolves the city from the session's environment
before its working directory (`cmd/gc/city_context.go`), so the test is of
anything that runs bare `bd` there.

### Its checks

`mol-polecat-work` takes its check commands from formula vars, which a city
declares per rig. Gas City folds a rig's `formula_vars` into a pour only for an
agent that has a rig (`mergeRigFormulaVars` in `internal/sling/sling.go`), so a
town pour gets none. With every command empty, the formula has the worker run
the quality gates in the repository's `CLAUDE.md` or `AGENTS.md`. The town repo
cannot keep such a file at its root, because every agent home in the city is
under that root, and a Claude session loads each `CLAUDE.md` above its working
directory. So the town
fragment gives the town's gates and their commands:

- the config-load check: Gas City's own `gc config show --validate`, run on a
  copy of the city with the change's tree as its root, as the checkout reconcile
  already checks a rig's incoming tree before it moves that rig's checkout. It
  is the one check every town repo needs, since every town repo holds its
  city's config.
- `shellcheck` on each shell script the change touches.

A city that wants a town check of its own has no slot to declare it in, and
this design adds none. The review run reads each diff, and the live root's hold
catches a config that does not load (section 5).

### Its store

Town work lives in the city store. The town repo tracks the city store's
identity, `.beads/identity.toml`, which Gas City keeps tracked at the city root
(`cityGitignoreEntries` in `cmd/gc/gitignore.go`), so the city store is the town
repo's store as a rig's store is its repository's. The PR path pairs each
store with one checkout, a rig's store with the rig's checkout, and a PR's
record names that checkout's origin (`pr_repo` in
`services/gctk/pr/record/keys.go`). A town build filed in a rig's store would
be checked against the rig's repository.

### The epic's line

The City store epic's stance keeps work that needs a project in a rig. The town
repo is a project that no rig can hold:

- A clone of the town repo registered as a rig would check out the city store's
  identity file. gc reads a scope's project id from that file first and refuses
  to overwrite it with another (`writeProjectIdentityIfNeeded` in
  `cmd/gc/dolt_project_id.go`), so the clone's store would carry the city
  store's id or be refused one of its own.
- An existing rig's pool would rely on that rig being in the city, which the
  stance rules out, and that rig's PR path checks each PR against the rig's own
  origin.

So the design keeps the rest of the stance and states the one case it cannot
place: where the city root is a repository, that repository is the city store's
project. A city whose root is no repository has no town builds, and a worker
handed one fails closed at its tree with that reason.

### Armed town work

No deferred-dispatch pass reads the city store, so a city-store bead armed to
start once its wait clears is never started, and the arm and wait verbs refuse a
city-store hand-off (`services/gctk/arm/arm.go`, `services/gctk/wait/wait.go`).
The town pool needs armed work to start, as a rig's pool does. tk-as1yzal
builds that pass on main: a city-scoped copy of the rig's deferred-dispatch
order that runs the same gctk pass on the city store, with the verbs' refusal of
a city-store hand-off taken out (the approach its notes record on 2026-12-31).
So the units build none of it, and the effort's branch takes the pass once it is
brought current with main after tk-as1yzal lands (unit 4).

## 4. The landing path

A town build lands as a rig's does, with the city root where a rig's checkout
stands. Each piece below assumes a rig today, and each learns the city case by
one rule: a city-store bead's checkout is the city root, its store is the city
store, its origin is the city root's origin and its landing agent is the town
refinery. Unit 1 builds that rule once, in gctk, and each piece reads it.

| Piece | What it assumes today | What it does for a town bead |
|---|---|---|
| The worker's tree (`assets/scripts/work-setup.sh`) | it refuses to run with no rig, and finds the repository through `assets/scripts/rig-root.sh` | cuts the tree from the city root's repository |
| The hand-off (`assets/scripts/work-submit.sh`) | its landing agent is `<rig>/<binding>refinery` | hands the bead to the town refinery |
| The gh guard (`assets/scripts/gh-origin-guard.sh`) | a city-scoped session may write to any rig's origin and no other | the town pool and the town refinery may write to the town repo's origin, and to no other |
| The refinery (`agents/refinery`, `assets/scripts/refinery-lib.sh`) | it is rig-scoped, and its gate reads the rig's formula vars | a city-scoped town refinery lands town beads, and its gate runs the config-load check on the merge result |
| The review run (`services/gctk/pr/admit.go`, `assets/scripts/review-run.sh`) | the landing agent is a rig's, and lanes and repair go to the rig's pools | lanes and repair run on the town pool |
| The PR watch, its minute's poll and its hourly net (`orders/pr-poll.toml`, `orders/pr-compare.toml`), and the landing order (`orders/pr-reconcile.toml`) | rig-scoped, reading the rig's store and checkout | city-scoped twins of all three read the city store with the city root as checkout |
| Deferred dispatch (`orders/deferred-dispatch.toml`) | rig-scoped | a city-scoped twin, as section 3 says |

A rig's review sends its lanes to the rig's Codex pool and its repair to the
rig's polecat pool (`review_target` and `repair_target` in
`services/gctk/pr/admit.go`), so a model other than the builder's reviews the
change. The city has no Codex pool, so a town PR's lanes run on the town pool,
the model that built it, and the operator's review is the one by another
reader. Triage picks the checks from the diff as it does for a rig's PR. The town repo
keeps no architecture page, so the arch check reviews a town change against
nothing of its own.

The operator's approval is the one permission to merge a PR the city opens
([architecture.md](../../docs/architecture.md#decisions)), and a town PR is one.
The town repo's default branch then has two writers: the town refinery's merge
of an approved PR, and the mechanik's signed direct commit within its share
(section 6). The repository has no branch protection, and this design adds none,
because protection that required a PR would refuse the mechanik's direct
commits. The refinery's rule that a landing on the default branch goes by PR
(`assets/scripts/refinery-land.sh`) holds for the town refinery as it does for a
rig's.

[AGENTS.md](../../AGENTS.md#new-pack-code-is-written-in-go-in-gctk) has new
pack logic written in Go, in gctk. It counts a reader that several scripts
move onto, and a new decision inside one script, as the script's growth, never
as a fix in place. So each piece learns the city case in gctk, by
[the rules a domain move follows](../../docs/gctk-architecture.md#the-rules-a-domain-move-follows).
The intent the city case extends moves into gctk whole, with its rig case.
Every caller moves onto the gctk verb, and the shell it replaces is deleted.
Unit 1 moves the question each piece now answers for itself, which checkout,
store, origin and landing agent a bead's work has. Each caller of
`assets/scripts/rig-root.sh`, which prints the path a step names its repository
by, moves onto it, and so does the landing agent `work-submit.sh` names for
itself. `rig-root.sh` is deleted. A piece whose city case needs a decision past
that question moves that decision whole in its own unit: the gh guard's owned
set in unit 2, the gate's read of a landing's check commands in unit 3, and the
checkout reconcile in unit 5.

## 5. When a merged change takes effect

The merge changes the town repo's default branch on GitHub, and the live city
root is a checkout of that branch. The checkout reconcile keeps each rig's live
checkout fast-forwarded to its default branch, and it takes the city root too.
On its next pass it fetches the town repo and fast-forwards the root, once a
copy of the city with the merged tree as its root passes the config-load check.

- When the merged config does not load, the root stays where it is, and the
  held fast-forward's bead goes to the town pool. Its fix is a town PR, or a
  bead in the rig whose change broke the load.
- When the root has a change of its own, such as an edit the mechanik is making
  or a commit it has not pushed yet, the reconcile leaves it, and its next pass
  tries again.
- When a town merge reaches the origin before the root has moved to it, git
  refuses the push of the mechanik's direct commit, and that refusal is the
  notice, at once. The mechanik then takes its commit and its edit off the
  root, has the reconcile move the root through its check, and makes the edit
  again on the moved root. A pull by hand would move the root past that check,
  so unit 6 puts this in the mechanik's prompt.

Gas City brings no checkout up to its remote, the city root's or a rig's
([gas-city-search.md](gas-city-search.md#the-live-city-roots-fast-forward)), so
this is the pack's reconcile, which unit 5 moves into gctk whole as it takes
the city root (section 4).

From the moved root the city reads each file as it does now:

- `city.toml`, `pack.toml` and `packs.lock` at the controller's reload, which
  Gas City starts when a watched config file changes (`WatchTargets` in
  `internal/config/revision.go`);
- a script the city runs from the root, such as the Dolt window, at its next
  run;
- a setup step only when it is re-run. The town repo's setup README says every
  step is idempotent and safe to re-run, but nothing re-runs one on its own;
- the script that builds `gc`, at the next build of `gc`.

Each town PR's summary says which of these its change needs. When it needs a
run, the worker records the run's exact command on its bead when it submits,
and files no gate. A human gate on the bead before its PR merges would hold that
PR, because the review run's admission and the landing order's merge each wait
on the bead's own human gates (`heldBy` in `services/gctk/pr/admit.go`,
`OwnWaits` in `services/gctk/pr/pr.go`). So the bead stays open past its merge.
The landing order files the run's gate on it, with that command, only once the
live city root, the checkout the order runs in, holds the merge commit, and the
bead closes once the operator answers the gate. So the command a gate gives
runs the merged change. While the reconcile has not yet moved the root, or
holds it, the bead stays open with no gate, and a held root's own bead says
why. The open bead is what notices a merged change that is not live yet, and
its gate stays open on the board until the operator answers it (call 4).

## 6. The mechanik's share and the city's turns

### Its share

The operator's 11-28 words bound it: "At most, you should be asked to do some
specific item, like update city.toml, which is outside the reach of other
agents." Once the town pool exists, every change to the town repo is within a
worker's reach through a PR. What stays outside it is an act on the live city
itself, and the mechanik's share is such an act when the bead states it whole:

- an edit to the live root's `city.toml`, `pack.toml` or `packs.lock` that can
  be worked out from the bead, made as one signed commit on the town repo's
  default branch and pushed;
- a host command or a recipe of the pack's that the bead gives exactly, such as
  a one-off run against the Dolt stores that a design names, or standing up an
  integration effort, whose recipe (`skills/work/integration-effort.md`)
  pushes from a rig's checkout, which no worker or sitting may do.

Reading "outside the reach of other agents" as covering these acts as well as
config edits is this design's reading of the 11-28 words, which name city.toml
as an example. Keeping config edits out of the pool follows the question the
operator answered, which set "a config edit" apart from the builds it asked
about.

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

Each surface that sends a town build to the mechanik, and what it says once the
pool exists. The units change each one, except the two specs at the end.

| Surface | What it says now | What it says once the pool exists |
|---|---|---|
| [authority-map.md](../../docs/authority-map.md), "Edit the town repo" | the mechanik edits all of the town repo by direct commit, and "no pool works the town repo" | the mechanik's share, by direct signed commit, and a town build, by the town pool through a PR the operator approves and the town refinery lands |
| authority-map.md, the row that moves a live `rigs/*` checkout | it sends a held fast-forward's bead to the mechanik | it moves the live city root too, files its beads in the city store, and sends a held fast-forward's bead to the town pool |
| [architecture.md](../../docs/architecture.md), the mechanik in How humans engage | it "owns how the city works and every edit to the town repo" | this design's own change states the share (below) |
| `skills/work/SKILL.md`, "Send a bead to a named agent" | the mechanik is a named agent that takes work by route | the mechanik is handed only its share. A town build is filed in the city store and goes to the town pool on `mol-polecat-work`, as "Send a bead to a pool on a formula" sends a rig's |
| `skills/work/SKILL.md`, "Stand up an integration effort" | an effort that is no design convoy goes to the mechanik, which runs `integration-effort.md` | unchanged: the recipe is an act no other agent may do, so it is within the mechanik's share (section 6) |
| `agents/mechanik/prompt.template.md` | its outputs are "`city.toml` edits and the beads that carry structural work to polecats" | its share, the rule for a city turn, and the town pool for every other town change |
| `agents/mechanik/agent.toml` | the wake text ends "then act accordingly" | the wake text of section 6 |
| `agents/proactive/prompt.template.md` | "A town-repo edit (`city.toml`, `packs.lock`) is mechanik's direct edit", handed with `--assign` or armed with `--then-assign` | the mechanik's share is handed to it as now. Any other town build is routed to the town pool on `mol-polecat-work`, as a new city-store bead when the finding is in a rig's store |
| the checkout reconcile, `assets/scripts/reconcile-rig-checkouts.sh` until unit 5 moves it into gctk | it files its beads in a rig's store, and routes a held fast-forward's bead to the mechanik and nudges it | it files its beads in the city store, and sends a held fast-forward's bead to the town pool |
| `specs/tk-1tfzr71.158/design.md` section 12, `specs/tk-1tfzr71.98/design.md` section 6 | they give the mechanik town changes, and say a named agent hears of ready work by route and nudge | unchanged: a spec records its moment ([file-structure.md](../../docs/file-structure.md)) |

A first reaction that finds a town build on a bead in a rig's store cannot
route that bead to the town pool, whose path would read the rig's repository
for it, and a first reaction is no caller of Close-with-successor
(authority-map.md). So it files the build in the city store for the town pool,
and disposes its subject as `close` with that bead as the successor, which the
validating closer closes it onto. Unit 7 gives the exit the city store as the
place to file the build. The epic's own work, which files the city's findings in
the city store, makes this case rare.

The checkout reconcile files its beads in the city store once unit 5 moves it,
a held fast-forward's bead among them. The town pool's path reads a bead's
repository from its store (section 3), so a held fast-forward's bead left in a
rig's store would have its town build cut from that rig's repository. Today the
reconcile files its beads in the store `RECONCILE_BEAD_RIG` names, `gc-toolkit`
by default (`assets/scripts/reconcile-rig-checkouts.sh`). Read on 2026-12-30,
each of the 23 beads it has filed there is closed, the last on 2026-11-17, and
none was a held fast-forward. So unit 5 builds only the city store's place, and
nothing for a bead left in a rig's store. Were one open there when unit 5
lands, its gate would stay on the board until a person answered it, and while
its stall stood, the moved reconcile would file the stall again in the city
store.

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
unit 9 opens it once this design is approved. Upstream's issue 1966 is still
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

Decision 1 keeps filed work in its store, because moving it before the city
store serves work would strand it. Once the town pool and the city's pass run,
that reason no longer holds for a town build. So gc-fsgf5l stays where it is,
held, until tk-z8hp4gh has landed. Then the sitting that places it files its
build as a city-store bead for the town pool, and closes gc-fsgf5l onto that
bead with `bead-rehome.sh --kind re-homed`. Unit 10 writes this into gc-fsgf5l's
notes, and its first live build is the town path's first proof in the running
city.

## 10. What it leaves out

- **The city's other work.** A host fault, a Dolt problem or a failing doctor
  check that changes no repository is the City store epic's other work, and so
  are filing the city's findings in the city store, its placement and its first
  reaction. The town pool takes town builds. It can take other city work later
  on another formula, as the dog does.
- **Where work waits that only an interactive agent can do.** tk-rl8gz4b.38 asks
  that for every such seat. This design settles the mechanik's part, what may
  be handed to it and what it does on a city turn, and unit 8 notes that on
  tk-rl8gz4b.38. The other seats stay that bead's.
- **The landing order's early assignment of a landing bead** (tk-ljrvzz7),
  which is held for placement and unchanged here.
- **A rig's other orders.** The town path twins only the orders that start its
  work and land it: deferred dispatch, the PR watch's two passes and the
  landing order. So
  the feedback miner does not mine a town PR's review threads
  (`orders/feedback-miner.toml` reads a rig's PRs), and no pass settles the
  town pool's queue priorities as `orders/queue-priority.toml` settles a rig
  pool's.
- **The deletion schedule.** No code this design changes is on
  [built-once-target.md](../../docs/built-once-target.md#the-deletion-schedule)'s
  schedule.
- **An offer upstream.** Whether the fork's reminder fix, or a city scope for
  the PR path, goes to Gas City upstream is the operator's send.

## 11. The surface

The units add:

- a city-scoped agent, the town pool;
- a city-scoped agent, the town refinery;
- city-scoped twins of the PR watch's two passes, its poll and its net, and
  the landing order;
- in gctk, the rule that resolves a bead to its checkout, store, origin and
  landing agent, and the city root as one more checkout the checkout reconcile
  keeps current;
- a record on a town bead of the run its change needs, from which the landing
  order files the run's gate;
- a fragment of the polecat's prompt for the town repo, which is prompt text
  and no surface;
- in the gascity rig, the reminder's skip of mail.

The units also move into gctk the shell section 4 names: `rig-root.sh`'s
question, the gh guard's owned set, the gate's read of a landing's check
commands and the checkout reconcile. Each verb takes over the question its
shell answers today, and the shell goes with the move.

The city-scoped deferred-dispatch pass is tk-as1yzal's, on main (section 3).

The search behind each is in [gas-city-search.md](gas-city-search.md). None is
a pack noun of its own: each order and agent runs the pack's existing nouns at
city scope. The units that extend a warranted noun, the saved GitHub read among
them, re-verify its warrant and name the city order in its Covers line
([warrants.md](../../docs/warrants.md)).

## 12. The units

tk-pnmylw2.2 files each unit as a bead under tk-pnmylw2 in the gc-toolkit store,
with `target` integration/tk-6u51vln, blocking tk-6u51vln and tk-pnmylw2.3,
except unit 4, which is tk-as1yzal and lands on main, and unit 9, which is
gc-uk39mn in the gascity store. Each unit's change is its smallest form that
runs, proved by its tests or by a scratch city.

| Unit | What it delivers | What proves it | Waits on |
|---|---|---|---|
| 1. A city-store bead resolves to the city root | the rule of section 4 in gctk, moved whole as section 4 says: each caller of `rig-root.sh`, and `work-submit.sh`'s landing agent, moved onto it, and `rig-root.sh` deleted; and a record of what Gas City sets for a city-scoped session and a city-scoped order (`GC_RIG`, `GC_RIG_ROOT`, `GC_CITY_PATH`, the working directory, and the store a bare `bd` reaches from a town tree) | tests that resolve a rig-store bead and a city-store bead, each caller's own tests passing on the moved question, and the record on the unit's bead | |
| 2. The town pool builds a town change in its own tree | the city-scoped agent, its prompt fragment with the gates of section 3 and the run rule of section 5, the worker's tree and hand-off for a town bead, and the gh guard's owned set, moved into gctk whole, for the town pool and the town refinery | a scratch city in which a city-store bead slung to the pool ends with a branch on a test origin and the bead handed to the town refinery, and a bead write from a town tree that reaches the city store | 1 |
| 3. The town refinery lands an approved town PR | the city-scoped refinery, the city-scoped PR watch, its poll and its net, and the landing order, the review run's town case with its lanes on the town pool, the gate for the run a town bead records, filed once the live city root holds its merge, with the bead's close once that gate is answered, and the gate's read of a landing's check commands, moved into gctk whole, which gives a town landing the config-load check | tests in which an approved town PR merges and its bead closes, a town PR whose bead records a run is admitted and merges with no gate in its way and gets the run's gate only once the live root holds its merge, with none while the root is behind it, an edit to a town PR's post that moves none of the poll's signs reaches the PR's saved read through the city's net, and a PR whose merged config does not load is held at the gate | 1, 2 |
| 4. Armed city-store work starts | tk-as1yzal: the city-scoped deferred-dispatch pass, and arm and wait verbs that accept a city-store hand-off, on main. tk-pnmylw2.2 files the request that brings the effort's branch current with main once tk-as1yzal lands, by the effort skill's "Bring the effort's branch current" with `--waiting-on tk-as1yzal`, and unit 7 waits on that request | tk-as1yzal's own proof, and the branch holding its change once the request closes | |
| 5. The live city root follows the town repo | the checkout reconcile moved into gctk whole, with the city root as one more checkout: fetch, the config-load check, the fast-forward or the hold, and its beads filed in the city store, a held one sent to the town pool. `reconcile-rig-checkouts.sh` is deleted | tests in which a rig's checkout reconciles as it does today, a merged change reaches the root, a merged config that does not load leaves the root and files the held bead in the city store for the town pool, a pass that finds that bead open there updates it and files no second one, and a root with a change of its own is left | 1 |
| 6. The mechanik keeps its share and leaves the city's turns alone | the mechanik's prompt and wake text of section 6, and section 5's course for a refused push | a scenario in which the mechanik, on a city turn, is handed a town build and a config edit, and makes the edit and sends the build on | |
| 7. Every writer sends a town build to the town pool | the authority map's rows, the work skill, the first reaction's routing and the reconcile's hand-off of section 7, and the architecture page's Debt entry removed | the first reaction's dispose tests: a town build in the city store routed to the town pool, and one found in a rig's store filed in the city store with its subject closed onto it; and `make lint` | 2, 3, 4, 5, 6 |
| 8. tk-rl8gz4b.38 takes the mechanik's part as settled | a note on tk-rl8gz4b.38 naming sections 6 and 7 | the note | approval |
| 9. Mail draws no route reminder | gc-uk39mn in the gascity store: the fork's reminder skips a message bead | the fork's script test: a mail created assigned to a session draws no nudge, and a bead handed to a session still draws one | approval |
| 10. gc-fsgf5l knows where it goes | the placement of section 9, in gc-fsgf5l's notes | the note | approval |

Units 8, 9 and 10 are acts of tk-pnmylw2.2 itself and change nothing on the
branch: two notes, and gc-uk39mn opened and routed to the gascity rig's polecat
pool on `mol-polecat-work`, which the operator's approval of call 5 sends. Unit
9's change lands through the gascity rig's own PR to its default branch, and
the city runs it once its `gc` is rebuilt.

Once the effort lands, the first town build the pool takes, gc-fsgf5l's or the
next one filed, is the proof that the whole path runs in the live city.
