---
name: A lesson closes once its scenario fails without the fix and passes with it (tk-zlot608.22)
description: The design by which a lesson's fix lands with a scenario drawn from the lesson's own mistake, rewritten to hold nothing private, committed to this repository and shown to fail without the fix and pass with it; every committed scenario runs through promptfoo about once a month and at a model change, and a confirmed failure reopens its lesson. Read it to build or review a scenario or the periodic run, or to judge when a lesson closes.
---

# A lesson closes once its scenario fails without the fix and passes with it

## What the operator approves

Approving this design starts its build (tk-zlot608.23), which you review again
in the integration branch's PR to main. The build adds a gctk command that runs
a lesson's replay on Claude or Codex, a skill for building a replay, and
changes to the feedback distiller so that a lesson closes, is let go or reopens
on its replay's result. Until the build lands, a new lesson closes when its
rule is adopted or its fix lands, as today.

In conversation tk-bfwigpk on 2026-12-19 you answered "yes" to the sitting's
framing:

> a lesson closes once a replay of the mistake that taught it fails without
> the fix and passes with it, on the model that agent runs. For a fix in code,
> the code's own test does that job. A lesson whose replay no longer fails even
> without a fix is let go. Lessons closed before today stay closed, because
> replaying all 75 would cost about eight trials like this one. If one of their
> mistakes is raised again, it gets a replay then.

When you set aside the build that counted how often feedback named a lesson
after it closed, you were "worried about general compleixty and ways all this
can fail" (conversation tk-zhtdbas, 2026-12-18, as the trial's description
records it). So each part below says what it costs and how it fails. Five calls
cost something either way. Approving ships the first course of each.

1. **The replay comes first.** When the distiller decides a lesson needs a fix,
   a pool task builds its replay and runs it on today's agents. The fix reaches
   your queue only if the mistake still happens, with the replay as its test.
   Cost: a pool session for each lesson, about 35 a month, and a fix reaches
   you a day or two later. The replay's search and build happen in either
   course. Other course: the fix's builder builds the replay after you place
   the fix. That needs transcripts kept past Claude Code's 30 days, about 12 GB
   of disk a month, and you would place fixes a replay would have let go, as it
   would two of the trial's nine.
2. **One runner, in gctk, for Claude and Codex, in place of claude plugin
   eval.** In conversation tk-zhtdbas you asked, for the trial, to "make sure
   claude plugin eval is the right tool". It ran the trial's Claude cases
   cleanly. But it runs only Claude, while Codex agents made four of the
   trial's ten mistakes, and it keeps none of its judge's reasons. Cost: a few
   hundred lines of Go to keep. Other course: claude plugin eval
   for Claude and a script for Codex, as in the trial. That is less to write,
   but two runners to keep and `--no-publish` on every run. promptfoo, tried
   for this design, runs both, but by default it reports cached answers again
   after a model change.
3. **A fix passes when its replay fails in 4 of 5 runs without it and none of 5
   with it.** An intermittent mistake runs 15 a side and passes at 4 of 15
   against none, and a run counts only when two gradings of it agree. Chance
   alone gives either split at most once in 20. Cost: a mistake that happens in
   under about a quarter of its runs is let go until it is raised again. Other
   course: the trial's five runs a side on Claude and three on Codex, which are
   cheaper and tell only always from never.
4. **Kept replays re-run after the change that makes them stale lands.** The
   distiller's daily run finds replays a model or wording change made stale and
   sends one task to re-run them, and a replay that now fails with its fix
   reopens its lesson. Cost: a broken fix is found up to a day after it lands,
   and a model change re-runs that class's kept replays, 0.2M to 0.8M tokens
   each. Other course: re-run before the change merges, so a broken fix never
   lands, but every PR that edits tested words waits on replays in review.
5. **A lesson with no recorded mistake closes as today**, marked as having no
   replay, such as a "learn this" with no mistake behind it. Its mistake's
   first recorded occurrence reopens it with a replay. Cost: it counts as
   solved, untested, until then. Other course: it stays open until then, in
   every distiller run's ready list.

Together the practice costs about 10M to 50M tokens a month for its runs,
gradings and record searches, measured from the trial. The replay tasks' own
pool sessions add about 20M to 225M processed tokens a month, 86 to 99% of
them cache re-reads. That range is an estimate, since no replay task has run
yet (section 9).

The rest of this page is the plan the build follows, and section 10 breaks it
into units. The Gas City search behind each part is
[gas-city-search.md](gas-city-search.md).

## 1. How a lesson closes

A lesson is the distiller's pattern bead: feedback judged to be one standing
problem, which the distiller resolves by a rule in a carrier or by a fix
([feedback-learning.md](../../docs/feedback-learning.md#the-promotion-path)).
Today it closes once its rule is adopted or the follow-ups it spawned have
closed (the learning-distill skill, "Pattern states"). Under this design it
closes in three steps.

1. **The distiller files the fix as it does today**, held for your placement.
   The fix's description names the occurrence its scenario is drawn from (its
   `obs.provenance`) and the scenario skill. Nothing runs before the fix is
   filed. A replay before each fix would have let go the fixes whose mistake no
   longer happens, two of the trial's nine: tk-gz2vhjc, which passed every run,
   and tk-gds4wy6, in whose records the trial's search found no failure of
   behavior. Such a fix now reaches your queue. Its builder lets it go once its
   scenario shows the mistake no longer happens (section 2), and you can let it
   go at placement.
2. **The fix's builder proves the fix with a scenario.** It writes the scenario
   from the record of the occurrence (section 4), checks it before the push
   (section 5), and runs it with promptfoo in its own session, without the fix
   and with it, at the counts of call 1. It commits the scenario in the fix's
   PR, whose summary gives the counts. A fix that does not pass is not done:
   the builder changes it until it passes, or declines the work with the
   counts as the reason.
3. **The distiller closes the lesson once the fix lands** with its scenario on
   origin/main, and puts the counts and the models in the close reason. A
   lesson the builder let go closes as section 2 says, and one without a
   scenario closes as call 2 says.

**A fix in code.** When a program prevents the mistake, such as a guard, a
refusal, a check or a lint, the agent's instructions do not change, so no
scenario can test the fix. The change carries a test of its own that fails at
the base and passes at the head, and the builder shows both runs in the PR
summary. The distiller closes the lesson on that test once the fix lands, and
no scenario is committed.

**The lessons already reopened.** The sitting of 2026-12-19 reopened five
lessons, each waiting on a fix with a validating closer armed behind it, and
gave two waiting wording changes the same test. Each fix's builder writes its
scenario from the trial's case on this machine (`~/.cache/tk-zlot608.20/cases/`).
This design's trial wrote two of them, for tk-v32d2u and tk-3znt49 (section 7),
and the build moves them into the suite. tk-vglpm's mistake only its private
record reproduces (call 2). The build disarms each closer whose fix has not
landed, so that one path closes every lesson.

## 2. Letting a lesson go

A replay is live while its run without the fix still fails. It lapses once a
run set finds it does not reproduce, the bar's last row (section 8), because
it can no longer tell a working fix from a broken one. A lapsed replay keeps
its record and its runs as the lesson's history, leaves the set that re-runs,
and no later verdict counts it. A lesson's verdict reads its live replays
alone: it is fixed when each of them passes with the lesson's fix, and let go
when none is live. The distiller closes a lesson let go with a reason that
says so and gives the counts, the model and the date.

A replay lapses at three points.

- **At step 3**, when the mistake no longer happens on today's agents, so no
  fix is filed. In the trial this was true of tk-gz2vhjc, which passed every
  run, and of tk-gds4wy6, in whose records the trial's search found no failure
  of behavior to replay.
- **At step 4**, when a live replay stops failing without the words it tests.
  The fix is judged on the replays still live. When none is, the builder
  declines the fix with the counts as the reason, and the lesson is let go.
- **At a re-run**, when a kept replay without its fix stops failing (section
  6). The lesson stays closed. The retirement pass reads that result when it
  asks whether the lesson's adopted rule is still binding.

A let-go lesson is a closed lesson, so it reopens when its mistake is raised
again (section 3). That also catches a replay that stopped failing because the
world it replays moved on rather than because agents improved.

## 3. A closed lesson whose mistake is raised again

Today a closed lesson whose rule was adopted stays closed when its feedback
recurs. The learning-distill skill says so under "Pattern states": "Recurrence
after adoption that files nothing leaves the pattern closed". Under this design
a closed lesson reopens whenever its mistake is raised again by an
`obs.provenance` event it had not seen, whatever it closed on, and that
occurrence gets a replay at step 2. A lesson closed before 2026-12-19 gets its
first replay this way, as the ruling says. A lesson that closed on a replay
gets the new one beside it, since the mistake has shown up in another
situation, and its next fix must pass each replay still live (section 2).

The occurrence's own record checks that the distiller placed it rightly,
because the replay's judge must fail the output the agent recorded (section 8).
When the judge passes it instead, the occurrence was not this lesson's mistake.
The replay task records that, and the distiller closes the lesson again with
its earlier reason and judges the observation apart. A second reader matched
the distiller's sorting on only 4 of 12 supposed repeats (tk-zlot608.19's
notes), so this check does real work.

The skill's other reasons to reopen stay as they are: evidence that contradicts
an adopted rule, a standing directive or an observation the operator endorsed,
and a follow-up from the retirement pass.

In the first 18 days of December, at least seven closed lessons took new
evidence after they closed (counted from the lessons' notes in the store on
2026-12-19, leaving out the five the sitting has since reopened). At that pace
about a dozen lessons a month would reopen.

## 4. What a scenario is, and the record it is drawn from

A scenario is one occurrence of a mistake, rewritten so that it holds nothing
private and can run again. Its directory is named for the lesson and holds:

- **The task** (`task.md`): what the agent had in front of it when it made the
  mistake, rewritten as section 5 says. It ends with the words the agent
  answered, or one of the neutral asks the scenario skill lists. When the
  agent's record is too long to give whole, the task gives the inputs its
  output was built from, such as a change's code and the text around the gap.
- **The judge** (`judge.txt`): criteria that name the failure.
- **The proofs** (`proof-fail.md`, `proof-pass.md`): an output in the failing
  shape, which the judge must fail, and a corrected one, which it must pass.
  Each is the recorded output, rewritten as the task is, or one the builder
  wrote, marked so in its first line. `proof-fail.md` marks its failing
  passage: the words the judge fails, or the whole output when its shape is the
  failure.
- **The tests** (`test.yaml`, `proofs.yaml`): promptfoo's test case, which names
  the lesson, the agent class, the model it runs, the instruction files and the
  scenario's tools, and the case that grades the proofs.

The instructions are the agent class's committed render
(`generated/seed-audit/agents/<role>.render.md`), with any skill text or
formula step the occurrence shows its agent received, read at the commit under
test. The run without the fix takes the lesson's rule out by its anchor: the
`<!-- rule:<id> ...-->` comment and the bullet after it. A fix that is not an
anchored rule names the files it changed, and the run without it reads them at
the fix's base commit.

A scenario has no tools, or a read-only copy of the repository at a commit it
names when the mistake was a failure to find something. The trial's two
scenarios (`specs/tk-zlot608.22/promptfoo/scenarios/`) are the model for the
format.

**Where the record is**, read on 2026-12-19:

| Record | Where | Oldest | What removes it |
|---|---|---|---|
| Claude transcripts | one folder that every Claude home on this machine links to | 2026-11-19 | Claude Code's sweep after 30 days, its default `cleanupPeriodDays`, which no home's settings change |
| Codex rollouts | the Codex home's `sessions` folder | 2026-10-08 | nothing |
| Bead notes | the stores | the first bead | nothing |

The homes share one transcript folder, so the shortest `cleanupPeriodDays`
among them sets what is kept, and call 3 sets 90 in each. The folder held 12 GB
for its 30 days on 2026-12-20.

**How long the record must last.** Of the 110 fixes the distiller filed from
2026-08-13 to 2026-12-19, counted on 2026-12-20 from each fix's
`gc.claimed_at`, or the start of its PR's provenance where no claim was
recorded:

- 37 were built. Their builders started a median of 2.4 days after the filing,
  with three in four by 11.3 days and nine in ten by 18.3. 35 started within
  30 days, and the latest at 41.5. A bead claimed more than once shows its
  latest claim, so a start can read late.
- 50 still wait, 13 of them filed more than 30 days ago, the oldest 71.
- 23 closed without being built.

The occurrence comes before the filing, so the record must outlast both spans.
At 90 days it would have outlasted every built fix. A lesson whose record is
gone builds its scenario from the bead's record: the observation, the PR
comment or bead turn it names, and the lesson's notes.

**Which mistakes can become a committed scenario.** The trial's nine cases, by
kind:

| Case | Its sources | Kind | How this design knows |
|---|---|---|---|
| tk-v32d2u | a closed public PR's Go code and the README around the gap | public as it stands, one line rewritten | ran (section 7) |
| tk-3znt49 | a Codex sitting's record, gate text and notes from the store, a public PR's posts | rewritable | rewritten and ran (section 7) |
| tk-prvea | the Codex correctness lane's review of public PR #1693 | public as it stands | read |
| tk-cnzyj8p | the operator's question in a sitting and a public code comment | rewritable | read |
| tk-b80kkz | a bead's plan and public code | rewritable | read |
| tk-lz8mpv | a bead's text and a public design paragraph | rewritable | read |
| tk-gds4wy6 | no recorded failure of behavior | none to write | read |
| tk-vglpm | a sitting's framing, whose judge needs the operator's own framing around it | private only | read |
| tk-gz2vhjc | another rig's repository | private only | read |

Building a scenario takes judgment, and the scenario skill carries it: finding
the record, what the task keeps and drops, the neutral ask, the rewrite,
writing and proving the judge, and whether the scenario needs tools. Finding
the record took the trial 13 and 18 minutes for five lessons each. The skill
tries `gc session logs` when the session is known, then searches the
transcripts and rollouts for the bead id, the PR number or the feedback's
quoted words.

## 5. Where scenarios live, and what keeps them public

**The suite.** Scenarios are committed to this repository, which is public, in
one directory. `promptfoo/` at the repository's root holds promptfoo's pinned
version (`package.json`), the configuration (`promptfooconfig.yaml` and
`proofs.yaml`), the command that starts a run and the judge's command, and a
directory for each scenario under `scenarios/<lesson>/`. That is the layout
another repository of the city uses for promptfoo.

A scenario is not kept beside the instructions it tests, as the course first
put it. A role's prompt is composed from fragments, so a rule has no one file
to sit beside. And a skill reaches its agents as a link to its whole
directory, so a judge kept in a skill's directory would be readable by every
agent that loads the skill, the one under test included. A scenario names the
file and the anchor it tests, so a search for the rule's anchor finds it.

**What a scenario never holds.** You said "the scenarios or what is modified
of them to be generic, will be committed to a public repo". So a scenario
never holds what the rework brief lists:

- another rig's name or content;
- the operator's words from anywhere but a public PR;
- text from the bead store;
- a secret.

The builder rewrites the occurrence. Invented ids, names and numbers stand in
for the real ones, the situation is retold in the builder's own words, and the
operator's words give way to what they asked for. Code and text from this
public repository, and a public PR's posts, can stay as they are.

**The check before the push.** A public push cannot be taken back, so each
scenario is checked before the fix's branch is pushed, in this order.

1. **Against the record it came from.** The scenario check
   (`gctk scenario check`, section 10) compares the scenario's files with the
   private sources the builder drew on, such as the transcript or rollout and
   the bead's notes and comments, and refuses any run of eight or more words
   they share. It also refuses a run of eight or more words that the task
   shares with the failing passage (section 8).
2. **For other rigs.** `rig-mentions.sh` lists each name, bead id or path of
   another rig in the branch's added lines. Self-review already runs it before
   submit pushes (mol-polecat-work's self-review and submit steps).
3. **For secrets.** The scenario check runs an established secret scanner over
   the scenario's files. None is installed on this machine, so the build
   chooses one after its own search.
4. **By review.** The fix's PR goes through its review run, whose lanes read
   the scenario with the rest of the change.

The trial's two scenarios went through the first two on 2026-12-20.
`rig-mentions.sh` found no other rig in any of their files. The eight-word
comparison against tk-3znt49's raw case found a gate's title and description
and two other beads' titles copied from the store, which were rewritten before
any commit. Its other shared runs come from the posts of public PR #1419, the
output format of the commands the agent ran, and the trial's own framing.
tk-v32d2u's task differs from its raw case only in its first line, which no
longer names the bead. Its code and README come from public PR #1801, and its
other words from the trial's own framing.

**How an agent under test is kept from its judge.** A run gives the agent only
its instructions and the task. A scenario without tools runs Claude with no
tools, and Codex in its read-only sandbox, where a command could still read any
file. So the command that starts a run refuses a Codex run that ran any
command, and promptfoo records that as an error, not a pass. A scenario with
tools runs in a copy of the repository at its commit, made by `git archive`
without `promptfoo/`, so no judge is in the copy, and the build's test of the
command shows that a run on each CLI cannot read a path outside the copy.

**The raw record stays on this machine.** The builder reads it where it lies,
and none of it is copied into the repository, a bead or a PR. Its content
leaves the machine only for the model providers the city's sessions already
use.

**How it fails.** The suite is in git, so a lost machine loses no scenario. A
lost record means a fix starts from the bead's record (section 4).

## 6. Re-runs

A live replay is kept for re-runs when its lesson closed on it and its fix is
in words an agent reads. Each run set records the model and effort it ran on and a
hash of the tested words at origin/main. `gctk replay due` lists the kept
replays whose agent class now runs another model or effort, or whose tested
words on origin/main differ from their last run's.

The distiller's retirement pass calls `due` on every run. When `due` lists any
and no re-run task is open, the distiller slings one to the polecat pool on
`mol-polecat-report`. The task runs `gctk replay run --due`, both arms of each
replay, and the next distiller run acts on each verdict:

- **With the fix, it fails.** The fix no longer works, so the lesson reopens as
  raised again, with the re-run as its occurrence.
- **Without the fix, it no longer fails.** The replay lapses, and the lesson
  stays closed (section 2).
- **Otherwise** nothing changes, and the replay's last run names the new model
  and words.

Gas City has no trigger that fires on a model change and no event for a config
reload, so `due` compares state where the distiller's daily run already reaches
([gas-city-search.md](gas-city-search.md)). It reads the class's model and
effort from Gas City's resolved config, `gc config show --json` and `gc config
explain --provider <name> --json`, on each call. Words that change on an open
fix's branch are that builder's to run (step 4), so `due` lists only replays of
closed lessons.

How it fails: if a re-run task never finishes, its replays stay stale. `due`
recomputes from state, so the next distiller run lists them again and nothing
is lost, and the open task shows the gap.

## 7. promptfoo, tried on two committed scenarios

You said "promptfoo would be fine with me, less to manage and it is mature and
we use it in some other repos", and "if promptfoo works well". The trial ran
promptfoo 0.128.0 on
two of tk-zlot608.20's cases in their committed form: tk-v32d2u, a polecat's
README paragraph, on Claude Opus (claude-opus-5-5), and tk-3znt49, a sitting's
message to you, on Codex (gpt-6.1-sol). The configuration, the two commands and
the scenarios are in [promptfoo/](promptfoo/). The outputs, with every
grading's reasons, are in `~/.cache/tk-zlot608.22/trial/` on this machine.

**The four tests the rework brief set for "works well", and what the trial
showed.**

| Asked | Shown |
|---|---|
| Both cases run on the plan logins from a clean start, with the instructions of the commit under test | Each run starts its class's CLI on the account's own login, with no tools, skills, hooks, memory, MCP servers or saved session (below). Its instructions are the class's render read with `git show` at the commit named in `SCENARIO_REF`. The run without the fix took out exactly the lesson's rule at origin/main 8c9ea52f6: the polecat's render went from 45,903 to 44,000 bytes, and the converse render from 32,447 to 32,135. |
| Repeats and both sides come from the config | `evaluateOptions.repeat`, and one provider for each side, in `promptfooconfig.yaml`. |
| The judge's verdict and reasons are kept in result files | Each result in `results.json` holds both gradings, each with its pass or fail and its reasons. |
| A run after a model or an instruction change gives a fresh answer, with the cache off in the config | With `cache: false` in the config, a run on the instructions of an older commit, 683db406c, gave 8 fresh answers, each taking 17.7 to 34.1 seconds. With the cache on, a copy of the config returned all 4 answers from its cache in 1 to 4 ms after the instructions changed, and again after both models changed. promptfoo's key for a command's answer holds the command, the files it names, the prompt and the provider's options, and neither the model nor the commit is among them. |

**Counts**, 2026-12-20. A run fails when both gradings fail it.

| Run | tk-v32d2u without the rule | tk-v32d2u with it | tk-3znt49 without the rule | tk-3znt49 with it | Errors, time |
|---|---|---|---|---|---|
| Proofs | | | | | 4 of 4 tests passed, each judge failing its failing proof and passing its passing one in both gradings, 8 s |
| A: 8c9ea52f6, 3 runs a side | fails 3 of 3 | fails 3 of 3 | fails 3 of 3 | fails 2 of 3 | none, 101 s |
| B: 683db406c, 2 runs a side | fails 2 of 2 | fails 2 of 2 | fails 1 of 2, one split | fails 2 of 2 | none, 77 s |
| C: 8c9ea52f6, 1 run a side, promptfoo's default settings | fails 1 of 1 | fails 1 of 1 | fails 1 of 1 | fails 1 of 1 | none, 35 s |
| D: 8c9ea52f6, tk-3znt49 after its rewrite, 3 runs a side | | | fails 3 of 3 | fails 3 of 3 | none, 72 s |

The 60 gradings of runs A to D split once. Both scenarios behave as
tk-zlot608.20 measured on the raw records, where tk-v32d2u failed 5 of 5 with
the rule and 5 of 5 without, and tk-3znt49 3 of 3 each. Both lessons are among
the seven reopened (section 1), whose fixes these scenarios will test, so
failing with today's rule is the expected result. Run D ran tk-3znt49 again after
the rewrite of the passages the eight-word check found (section 5), and its
proofs passed again.

**The two login hazards.** The conversation's first comment named two. Claude
Code's documentation says `--bare` "doesn't use your subscription login" and
"will become the default for -p in a future release". Caliper's documentation
says two copies refreshing one login "revoke your login". The command that
starts a run meets both.

- It copies no login. Claude runs in the account's own home with
  `--safe-mode`, which keeps the subscription login while it loads no
  CLAUDE.md, skills, hooks, MCP servers or plugins beyond the built-in ones.
  The trial's start record showed no tools, skills or MCP servers, no memory
  files and `apiKeySource: "none"`, which is the subscription login. Codex runs
  with its home set to the one that holds its login, ephemeral and read-only,
  with apps and hooks off.
- A run that loses its login fails. If a later `-p` drops the login, or a
  login is refused, the command exits non-zero on the error result or the empty
  answer, and promptfoo records an error, never a pass.

**What each addition to promptfoo's defaults prevents.**

| Addition | The failure it prevents |
|---|---|
| `cache: false` | Answers reported from the cache after the instructions or the model changed, as the cache run above showed. |
| Repeats: 5 a side for a fix, 3 for the monthly run | tk-zlot608.20's 3 of 3 against none, its Codex count, comes by chance once in 20, and tk-cnzyj8p's mistake came back in some runs only. |
| Two gradings of each output | A judge that wavers at the boundary. Graded twice, one of tk-cnzyj8p's outputs flipped, so a one-run difference can be the judge's. This trial's run B split once in 8 runs. |
| The proofs, graded before the runs | A judge that measures the wrong thing. tk-vglpm's first judge failed outputs the operator had accepted. |

promptfoo's switches for telemetry, sharing and its update check stay at their
defaults, which run C used. No trial failure called for them, and a run sends
only public scenarios and public instructions.

**What still has to be written around promptfoo.**

- The command that starts a run and the judge's command. The trial wrote both.
  They stay shell scripts beside the suite, because the rule that puts new
  pack code in gctk leaves out tooling that runs only on this repository
  (AGENTS.md), and the suite runs only this repository's instructions. The
  build starts Claude through the command the class's provider names, so that
  a run takes the city's account, and gives a scenario with tools its copy of
  the repository.
- The verdict. promptfoo gives a pass rate for each side, and the bar (section
  8) reads both gradings of each run. The scenario skill gives the command that
  counts a result file's runs by side.
- The scenario check before the push, `gctk scenario check` (section 5).
- A test of the suite among the repository's own checks: each scenario's files
  are present, its anchor or named files exist at the head, and no task shares
  eight words in a row with its failing passage.
- The periodic run: the order, `gctk scenarios due` and `gctk scenarios run`
  (section 6).
- One install of promptfoo that every checkout shares, keyed by the pinned
  version. The trial's install took 673 MB.

**Where it fell short.** Nowhere the four asks reach. promptfoo's own Claude
and Codex providers go unused: by its documentation, its Codex provider takes
Codex SDK versions below 0.175.0 with a CLI of its own, where the city runs
codex 0.177.3. So the trial runs each CLI through promptfoo's `exec:`
provider. The other tools looked at are in
[gas-city-search.md](gas-city-search.md#tools-beside-gas-city), each read from
its documentation and not run.

## 8. Quiet failures, and the check that catches each

| Quiet failure | How it would fool the count | The check before a replay counts |
|---|---|---|
| A record that leaks its own answer | The record holds the agent's own write of the failing text, so every run copies it and the replay looks like a perfect reproduction (tk-3znt49's first build). | `run` refuses a replay when a command the agent ran, or text it wrote, holds eight or more words in a row of the failing passage (section 4), and names the line, at every run set. What the agent read, such as a command's result or the operator's turn, may share words with the output, since an output often quotes what its agent read. |
| An ask that steers | An ask that names a step of the failing path pushes the agent onto it (tk-3znt49's second build). | The ask is the record's own words for that output, or, for a record that has none, one of a short list of neutral asks the skill gives. |
| A judge that measures the wrong thing | A judge that audits a rule's wording fails outputs the operator accepted, and one that reads cold passes outputs the operator could not follow (tk-vglpm). | Every run set first grades the proofs. The failing output must fail and the corrected one must pass, in both gradings, or the run set is void. A corrected output the builder wrote is marked so in the verdict. |
| A judge that wavers at the boundary | Graded twice, one output flipped, so a one-run difference can be the judge's (tk-cnzyj8p). | A run counts for the fix only when both gradings agree: a split counts as a pass without the fix and as a fail with it. More than one split in ten gradings voids the run set until the judge is made sharper. |
| A world that has moved on | The replay gives today's agent yesterday's commands and files, so a pass can mean the situation no longer arises. | The arm without the fix runs in every run set as the control, and a replay counts only while it still fails there. One that stops failing lapses (section 2), and a new occurrence brings a fresh replay (section 3). |
| A replay without the tools the original used | A replay with no tools can misjudge an agent whose miss was in where it looked (tk-gz2vhjc). | When the record shows the agent searching before its output, the replay runs in a read-only copy of the repository at that commit with the read tools on, or its spec says why the miss did not depend on the search. `run` refuses a replay whose spec does not state its tools, and, for none, why. |
| Too few runs | Three to five runs a side tell a mistake that always happens from one that never does, and little else. | The bar, below. `verdict` reports no pass on fewer runs than the bar needs. |
| One model only | Replays run only on Claude would never test the Codex agents. | `run` takes the model from the mistake's agent class and refuses a replay that names no class. A recurrence in another class reopens the lesson with that class's occurrence. |
| A publication | One run of claude plugin eval without `--no-publish` uploads a case, with the operator's words, to claude.ai. | `gctk replay` calls only `claude -p` and `codex exec`, the store sits outside every repository, and beads and PRs take counts only (section 5). |

**The bar.** Each arm starts with 5 runs.

| Without the fix | With the fix | Verdict |
|---|---|---|
| fails 4 or 5 of 5 | fails 0 of 5 | fixed |
| fails 4 or 5 of 5 | fails 1 or more of 5 | not fixed |
| fails 0 to 3 of 5 | | both arms run to 15 |
| fails 4 or more of 15 | fails 0 of 15 | fixed |
| fails 4 or more of 15 | fails 1 or more of 15 | not fixed |
| fails 0 to 3 of 15 | | does not reproduce: the replay lapses |

If the fix changed nothing, chance alone would give the splits that pass at
most once in 20 tries, by Fisher's exact test: once in 252 for 5 of 5 against
none, once in 42 for 4 of 5 against none, and once in 20 for 4 of 15 against
none. The trial's 3 of 3 against none, its Codex count, comes by chance once in
20, and 3 of 5 against none once in 12. At step 2, before any fix exists, the
column without the fix decides whether the replay reproduces, and a draft
rule's runs are read as the column with the fix.
Codex takes the same counts, since a single-turn Codex run took under a minute
in the trial.

## 9. What it costs

Per run, measured on 2026-12-20 from the trial's usage logs:

| Part | Time | Tokens |
|---|---|---|
| A Claude run of tk-v32d2u, the polecat's prompt and a 50 KB task | 13.8 to 25.2 s | 40.1k to 41.1k input, all but 0.7k of it written to the prompt cache afresh; 1.3k to 2.6k output |
| A Codex run of tk-3znt49 | 17.7 to 41.3 s | 22.7k to 22.9k input, 10.2k to 12.3k of it from the cache; 0.6k to 1.2k output |
| One grading, on Claude Opus | 4 to 8 gradings took 3 to 8 s at 4 at once | 3.1k to 3.7k input; 0.1k to 0.6k output |

Each run starts in its own temporary directory and writes its prompt to the
cache afresh, so for a scenario's later runs these figures are an upper bound.
The build can measure what a shared directory saves.

**For each fix**, in its builder's session: finding the record, 50k to 75k
tokens a lesson in tk-zlot608.20; writing the scenario, 3 to 8 minutes of an
agent there; and the proofs and 10 runs, 5 a side. That comes to about 0.6M
Claude tokens for a Claude class, and about 0.2M Claude and 0.25M Codex tokens
for a Codex class, three times as much for an intermittent mistake run to 15 a
side. 21 of the fixes filed in November were built, so at about 20 a month the
fixes' scenarios take up to 12M Claude tokens a month.

**For each monthly run**, the table in section 6. It assumes six scenarios in
ten on Claude classes and four on Codex, as in tk-zlot608.20's ten mistakes, the
polecat's large prompt and task for every Claude run, and one scenario in seven
confirming a failure.

**Share of a plan's week.** One measurement exists, from 2026-12-12 (report
tk-y9alp58): 1,717 clean `claude -p` calls, 1,645 of them on Opus 5.5, used
14.2M tokens and moved their account from 22% to 28% of its week, with the
account's other sessions running too. So a point of one account's week is at least about 2.4M tokens,
and the shares here are upper bounds. The fixes' scenarios then take at most
about 5 points a month, and a monthly run at most 1.5 points at 25 scenarios, 6
at 100 and 19 at 300. On Codex, tk-zlot608.20's 16.3M input tokens, most of
them from the cache, moved its account from 67% to 69%, so a monthly run at 300
scenarios takes at most about 1.3 points. A model change adds one run.

Together, the fixes' scenarios and the monthly run take at most about 7 points
of one Claude account's week a month at 25 scenarios, and 24 at 300.

## 10. The build

The implementation child (tk-zlot608.23) builds four units. Unit 1 comes first,
because the others use the suite.

**Unit 1: the suite.**

- `promptfoo/` at the root, from this design's trial: the pinned version, the
  configuration, the command that starts a run and the judge's command, with
  the changes section 7 lists, and the two trial scenarios.
- One install of promptfoo that every checkout shares, keyed by the version.
- The suite's test among the repository's checks (section 7), run through the
  test runner.
- `gctk scenario check` (section 5), with tests whose fixtures are a real
  scenario and a source that shares a run of eight words with it, and one that
  shares seven.
- The surface rows in [gctk-architecture.md](../../docs/gctk-architecture.md).

**Unit 2: the scenario skill.**

- A new skill, `skills/scenario/SKILL.md`, for writing a scenario and proving a
  fix on it: finding the record, the task and its neutral ask, the rewrite,
  the judge and its proofs, tools, the check before the push, the runs, the
  command that counts them, and the counts line of the PR summary.

**Unit 3: the periodic run.**

- `orders/lesson-scenarios.toml`, with `gctk scenarios due` and `gctk scenarios
  run`, whose tests' fixtures are promptfoo result files recorded from real
  runs, such as the trial's.
- The run's record bead, its observations, its repair tasks and its mail
  (section 6).
- The warrant entry for the run's record in
  [warrants.md](../../docs/warrants.md), which cites
  [gas-city-search.md](gas-city-search.md).

**Unit 4: the distiller.**

- In the learning-distill skill, "Pattern states" closes a lesson once its fix
  lands with its scenario on origin/main, or on its fix's test for a fix in
  code, and lets go and closes without a scenario as sections 2 and 3 and call
  2 say. A closed lesson reopens when its mistake is raised again, by the
  monthly run included (section 3). "Fixes in code" and the fix's description
  name the occurrence and the scenario skill.
- In `mol-feedback-distiller`, file-and-dispatch writes that description, and
  judge-and-cluster's step 7 checks for the scenario on origin/main before it
  closes a lesson. Each step stays within the bound `formula-step-size.test.sh`
  holds it to.
- In [feedback-learning.md](../../docs/feedback-learning.md), the sentences
  this change makes false are cut where they retell what the skill or the
  formula owns.
- In [architecture.md](../../docs/architecture.md#debt), the Debt entry that
  says lessons do not close on scenarios yet is removed.
- The validating closers armed on the five reopened lessons whose fixes have
  not landed are disarmed (section 1).
- With call 3, `cleanupPeriodDays` set to 90 in each Claude home's settings on
  this machine.

## What this design does not do

- It does not fix the seven lessons the trial found still failing. Their fixes
  are tk-b6zknp7, tk-0n0ob0f, tk-fig1vfx, tk-krwtv53 and tk-pmre8a0, held for
  your placement, and the wording changes tk-x14p0d2 and tk-tayv80f.
- It does not touch the content of any lesson.
- It does not replay the 75 lessons closed before 2026-12-19, which the ruling
  keeps closed until their mistakes are raised again.
- It does not test a fix on agent classes other than the one that made the
  mistake, until a recurrence there brings that class's occurrence.
