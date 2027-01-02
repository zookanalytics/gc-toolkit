---
name: A lesson closes once its scenario fails without the fix and passes with it (tk-zlot608.22)
description: The design by which a lesson's fix lands with a scenario, a small test written to trigger the lesson's mistake that holds nothing private, committed to this repository and run without the fix and with it under one set of criteria that proves the fix or lands it unproved; a scenario that does not trigger the mistake closes nothing, and its builder writes a better one or brings the lesson to the operator as a conversation; every committed scenario runs again through promptfoo once its own last run is a month old or its agent class's model changes, a confirmed failure reopens its lesson, and a rule its proving scenarios no longer need goes to the retirement pass as evidence. Read it to build or review a scenario or its checks, or to judge when a lesson closes.
---

# A lesson closes once its scenario fails without the fix and passes with it

## What the operator decides

Approving this design starts its build (tk-zlot608.23), which you review again
in the integration branch's PR to main. Until the build lands, a lesson closes
when its rule is adopted or its fix lands, as today.

**The course.** It is the course you answered "yes" to on 2026-12-20
(conversation tk-hywmn52), as your "yes" of 2026-12-21 and your rulings of
2026-12-27 changed it.

- A fix for a lesson lands with a scenario: a small test written to trigger the
  lesson's mistake, which holds nothing private, is committed to this
  repository, and runs without the fix and with it, through promptfoo
  (sections 1 and 7). A lesson gets up to two, from different recorded
  occurrences of its mistake (section 4).
- One set of criteria decides every fix, whatever the severity of its mistake
  (section 8). A fix may fail at most 1 of its own 15 runs, and over that its
  builder changes it. It is proved when the mistake shows clearly more often
  without it: 4 or 5 of 5 runs against none, or of 15, 4 or more against none
  or 6 or more against 1. Otherwise it lands unproved, with its scenario. The
  criteria are not perfect: a fix that changed nothing is proved at most about
  2 times in 100 on one attempt, and each further attempt adds about 2, with
  nothing to cap the attempts.
- A scenario in which the mistake shows in none of 15 runs without the fix
  closes nothing. Its builder writes a better one, and when they cannot, the
  lesson comes to you as a conversation, which opens with what they tried and
  how the scenario differs from the real situation, by kind (section 2).
- A pass runs daily. It runs a scenario again once its last check is 30 days
  old, this design's figure, or its class's model changes, and a confirmed
  failure reopens the lesson. Its counts are mailed to no one:
  `gctk scenarios list` shows them (section 6).
- At a model change each scenario whose lesson closed proved also runs
  without its rule, and a rule whose scenarios all fail none of 15 goes to the
  retirement pass as evidence. You asked the criteria to "prevent us from
  removing and adding constantly", so a rule whose fix landed unproved does not
  go up this way. A proved rule can still go up while its mistake shows in a
  few runs: with one scenario, about 1 time in 9 model changes where it shows
  in 2 runs in 15. Once retired and added back, it goes up again only if its
  next fix is proved, about 1 time in 8 (section 2).

**The framing lesson, tried on code.** The lesson that a decision put to you
should be answerable in about a minute (tk-vglpm) got a public scenario whose
question is about the inside of code, as its record's is, at the record's size.
Graded with its bar set at the message you could not follow, it fails 1 of 15
runs without the rule and none with it, against the record's 5 and 2. That is
too rarely to prove a fix, but the lesson has its scenario and needs no
conversation (section 7).

**What it costs.** About 15 points of one Claude account's week a month at 25
scenarios and 32 at 300, and 25 and 42 if every scenario runs to 15 a side. At
a change of the Claude classes' model, the runs without the rule take, once,
about 3, 10 and 31 points at 25, 100 and 300 scenarios where one scenario in
three runs to 15, and about 5, 19 and 56 where every one does, as when the new
model makes none of the mistakes. The change also brings the classes' checks
forward, up to a month of them (section 9).

**Three choices you can turn down.** Approving ships each.

1. **The fix waits while its conversation is open.** Cost: the mistake goes on
   until then. Other course: land the fix meanwhile, unmeasured.
2. **Only the conversation lets a lesson go.** The sitting's reading of your
   comment kept a replayed session that fails none of 15 as a way to let a
   lesson go. The design leaves it out, because that rule turns on whether a
   session is left. Cost: a conversation for each lesson whose mistake has
   stopped. Other course: keep that rule.
3. **A proved rule goes up for retirement on none of 15 runs without it.**
   Cost: a rule whose fix landed unproved goes up only by the retirement pass's
   own questions, and a proved rule with one scenario whose mistake still shows
   in 2 runs in 15 goes up about 1 time in 9 model changes, for you to keep or
   retire at its PR. Other course: confirm none of 15 with 15 more runs before
   a rule goes up, which puts that rule up about 1 time in 73, for 15 more runs
   of each scenario that reads none of 15, up to twice the runs a model change
   takes.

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
   The fix's description names the occurrence its scenario follows (its
   `obs.provenance`) and the scenario skill. Nothing runs before the fix is
   filed. A replay before each fix would have found the fixes whose mistake no
   longer happens, two of the trial's nine: tk-gz2vhjc, which passed every run,
   and tk-gds4wy6, in whose records the trial's search found no failure of
   behavior. Such a fix now reaches your queue, where you can let it go at
   placement. Placed, its builder finds that no scenario shows the mistake,
   and the lesson comes back to you as a conversation (section 2).
2. **The fix's builder proves the fix with its scenarios.** It writes each to
   follow an occurrence (section 4), checks it before the push (section 5), and
   runs it with promptfoo in its own session, without the fix and with it, as
   the criteria say (section 8). It commits the scenario in the fix's PR, whose
   summary gives the counts of every try: each version of the fix and
   of the scenario, each side's runs and failures, and the model and date. A
   fix over the criteria's limit is not done: the builder changes it until it
   is within the limit, or declines the work with every try's counts as the
   reason. A fix within the limit lands, proved or unproved as the criteria
   say.
3. **The distiller closes the lesson once the fix lands** with its scenarios on
   origin/main, and puts the counts and the models in the close reason. A
   lesson whose scenario does not show the mistake stays open until its
   conversation settles what happens to it (section 2).

**A fix in code.** When a program prevents the mistake, such as a guard, a
refusal, a check or a lint, the agent's instructions do not change, so no
scenario can test the fix. The change carries a test of its own that fails at
the base and passes at the head, and the builder shows both runs in the PR
summary. The distiller closes the lesson on that test once the fix lands, and
no scenario is committed.

**The lessons already reopened.** The sitting of 2026-12-19 reopened five
lessons, each waiting on a fix with a validating closer armed behind it, and
gave two waiting wording changes the same test. Each fix's builder writes its
scenario to follow the trial's case on this machine
(`~/.cache/tk-zlot608.20/cases/`, and tk-vglpm's copy of its record in
`~/.cache/tk-zlot608.22/round2/`), and deletes that copy once the scenario is
committed or the lesson's conversation settles (section 2). This design's trial
wrote scenarios for three of them (section 7). The build moves tk-v32d2u's and
tk-3znt49's into the suite. Of tk-vglpm's five, which follow one occurrence, it
moves `tk-vglpm-code`, the one that shows the mistake, in 1 of 15 runs without
the rule (section 7). That is too rarely to prove a fix, and a scenario its
fix's builder writes from the occurrence least like it (section 4) can still
prove one. The build disarms each closer whose fix has not landed, so that one
path closes every lesson.

## 2. When the mistake does not show without the fix

A scenario in which the mistake shows in none of 15 runs without the fix closes
nothing: not its lesson as gone, and not the lesson without a scenario. It
shows only that the mistake does not show in that scenario. A scenario can lose
what pulled the agent to the mistake, as four of tk-vglpm's five did while its
record still failed (section 7), and a scenario in which the agent no longer
makes the mistake cannot tell a working fix from a broken one.

**A better scenario.** The builder's answer is a better scenario. It compares
the scenario with the occurrence's record on what pulled the agent to the
mistake: its size, the kinds of material the agent read and in what order, the
skills it loaded, how the facts the decision turns on reached it, the kind of
question it answered, and the ask. It changes the scenario where they differ,
names the measure each try changes, and runs the scenario's 15 runs without the
fix again, and the fix's PR gives each try's counts. A recorded session, while
one is on hand, shows the builder whether the mistake still happens in the real
situation and what the agent had there (section 4). Nothing turns on whether
one is. A builder whose transcript is gone works the same way from the bead's
record, and no count from a session closes a lesson, lets it go or proves a
fix.

**A conversation, when no better scenario comes.** When the builder can name no
difference left that a public scenario could close, the lesson comes to you as
a conversation, and what happens to the lesson and its fix is settled there.
You said in conversation tk-hywmn52 on 2026-12-27: "if we can't get a scenario
close enough, that's probably a converse and we can figure out why we feel like
we have to trim so much. It shouldn't be too hard to mirror without leaking
data with a human helping." The builder declines its run with a human gate on
the fix and the fix's re-sling armed behind it (`decline.sh`), and asks for the
conversation on the fix with `gc-helm.sh open` (the waits skill, "Ask the
operator for a conversation"). The conversation's body, which the sitting reads
first, gives:

- what the builder tried, with each try's counts, and the counts of a recorded
  session it replayed;
- each thing the scenario leaves out or changes from the real situation, and
  why, each named by its kind and never by its content, such as "the record's
  command output was real, where the scenario's was written for it".

No count of tries decides when the builder asks. It asks once it cannot name
the next change, so the judgment stays with the case: asking early spends a
conversation that one more try might have saved, and asking late spends about
1M Claude tokens a try at the size of tk-vglpm's record (section 9).

While the conversation is open, the fix waits. The gate holds it, and the
sitting's answer either clears the gate, which sends the fix on through the
re-sling armed behind it, or stands the fix down. Landing the fix meanwhile
would put a change nothing measured into every agent's instructions, which the
conversation might then undo. Waiting costs the mistake itself, which goes on
until the conversation is held. What the conversation settles is written in the
lesson's notes, where the next builder of its fix reads it, and a point that
holds for every scenario becomes a change to the scenario skill (section 10),
so the same question does not reach you twice.

A scenario that fails 1 to 3 of 15 runs without the fix shows that the mistake
still happens, too rarely in the scenario for the criteria to prove a fix: 3 of
15 against none comes by chance once in 9. So its fix lands unproved when it
fails at most 1 of its own 15 runs, with the scenario committed beside it so
that its checks still run it, and the distiller closes the lesson marked as
unproved, with the counts. A fix that fails 2 or more of its 15 is not fixed,
and its builder changes it and runs its side again (section 8). A lesson whose
other scenario finds the fix fixed closes proved instead, with this one
committed beside the fix (section 8). For a fix that never fails, a mistake that
shows in one run in three lands here about 1 time in 5, and one that shows in
one run in five about 6 times in 10.

**Whether a rule is still needed.** A scenario's check runs today's
instructions, the rule in them (section 6), so it shows whether the fix still
holds, not whether it is still needed. So when an agent class's model changes,
each of its scenarios whose lesson closed proved also runs without its rule: 5
runs, and 10 more when none of the 5 fails. A scenario that fails none of 15
without its rule shows that the new model no longer makes the mistake in it.
When every scenario of a rule shows that, the pass files an observation for the
distiller with the counts and the model. It is evidence for the retirement path
that exists today, whose "Still binding?" question proposes retiring a rule when
"current models plausibly behave correctly untold", and whose retirement rides a
PR you review (the learning-distill skill, "Retirement questions", and
[feedback-learning.md](../../docs/feedback-learning.md#retirement-and-hardening)).
The observation retires nothing by itself, and the pass files it only for a
lesson that closed proved (section 8). A scenario that left its fix unproved
failed 1 to 5 of 15 runs without it, and one whose mistake shows in 2 runs in
15 fails none of 15 about 1 time in 9. Counted, it would put its rule up about
once in nine model changes, to be removed and then added back once its mistake
was raised again, and again after each time. Its lesson closed unproved, so its
rule is put up only by the retirement pass's own questions.

This is not perfect either. A proved rule goes up whenever each of its
scenarios fails none of 15 without it, a chance that turns on how often the new
model makes the mistake and not on the counts that proved the fix. So a rule
still needed can go up while its mistake shows in few runs: when a new model
makes it less often than the model the fix was proved on, or when the proof
drew more failures than the mistake usually gives. With one scenario, such a
rule goes up about 1 time in 9 model changes of its class where the mistake
shows in 2 runs in 15, about 1 time in 5 where it shows in 1 run in 10, and
under 1 time in 100 where it shows in 4 runs in 15 or more. What keeps it from
being removed and added back again and again is that only a proved lesson
counts: once the rule is retired and its mistake is raised again, its next fix,
on a scenario where the mistake shows in 2 runs in 15, is proved at most about
1 time in 8, and otherwise its lesson closes unproved and the rule no longer
goes up this way.

The course you said yes to on 2026-12-27 (conversation tk-hywmn52) puts a rule
up on none of 15 runs, and the design keeps that figure, because a rule that
goes up is removed only by a PR you review, which reads the counts. Confirming
none of 15 with 15 more runs would put a rule at 2 runs in 15 up about 1 time
in 73, for 15 more runs of each scenario that reads none of 15, up to twice the
runs a model change takes, as when the new model makes none of the mistakes
(section 9).

A scenario names its rule by its lesson: `vars.lesson` in its `test.yaml` is the
rule's anchor id, the one the run without the rule takes out (section 4). A rule
with several scenarios is put up only when each of them fails none of 15 without
it and its lesson closed proved. A fix that is not an anchored rule is left out,
because its run without the fix reads the files it changed at its base commit,
which a later model change would pair with today's instructions. A retired
rule's scenarios leave the suite with it, since the suite's test refuses a
scenario whose anchor is gone.

A lesson a conversation lets go is a closed lesson, so it reopens when its
mistake is raised again (section 3).

## 3. A closed lesson whose mistake is raised again

Today a closed lesson whose rule was adopted stays closed when its feedback
recurs. The learning-distill skill says so under "Pattern states": "Recurrence
after adoption that files nothing leaves the pattern closed". Under this design
a closed lesson reopens whenever its mistake is raised again by an
`obs.provenance` event it had not seen, whatever it closed on. A confirmed
failure in a scenario's check is such an event, which the pass files as an
observation naming the lesson (section 6). A lesson closed before 2026-12-19
gets its first scenario this way, from the occurrence that reopens it.

The reopened lesson's next fix runs on a scenario written to follow the new
occurrence, beside any scenario the lesson already has, since the mistake has
shown up in another situation, and the criteria take the lesson's result from
all of them (section 8). A reopen from a check brings no new occurrence, so the
next fix runs on the scenario that failed.

An occurrence raised by feedback checks that the distiller placed it rightly:
the builder grades the output the feedback was about, from the PR or the bead
turn its `obs.provenance` names, with the lesson's committed judge, or with the
judge its builder writes from this occurrence where the lesson has no scenario
yet, on this machine and on a store it deletes after, as section 4's check of a
judge runs, and the judge must fail it. When the judge passes it instead, the
occurrence was not this lesson's mistake. The fix's builder declines the fix
with that finding, and the distiller closes the lesson again with its earlier
reason and judges the observation apart. A second reader matched the
distiller's sorting on only 4 of 12 supposed repeats (tk-zlot608.19's notes),
so this check does real work.

The skill's other reasons to reopen stay as they are: evidence that contradicts
an adopted rule, a standing directive or an observation the operator endorsed,
and a follow-up from the retirement pass.

In the first 18 days of December, at least seven closed lessons took new
evidence after they closed (counted from the lessons' notes in the store on
2026-12-19, leaving out the five the sitting has since reopened). At that pace
about a dozen lessons a month would reopen.

## 4. What a scenario is, and what it is written from

A scenario is a small test written to trigger a lesson's mistake. It need not
keep the input of the occurrence that taught the lesson, but it is
reasonable: it follows a recorded occurrence in what the agent was asked and in
what pulled it to the mistake, such as how much it had read, the skills it had
loaded and the ask it answered, with invented or public content in place of
anything private. A scenario that follows no occurrence can test a mistake the
agents never make, and one that names the failing path steers the agent onto it
(section 8). Its directory is named for the lesson and holds:

- **The task** (`task.txt`): what the agent had in front of it. Where the
  occurrence's input is public or can be made so, the task keeps it, with
  invented names, ids and numbers and each passage the check refuses retold
  (section 5), as tk-v32d2u's and tk-3znt49's do. Where most of it is private,
  such as a sitting's record and its framing to you, the builder writes the
  situation anew, as tk-vglpm's are (section 7). It ends with the words the
  agent answered, or one of the neutral asks the scenario skill lists. When the
  agent's record is too long to give whole, the task gives the inputs its
  output was built from, such as a change's code and the text around the gap.
- **The judge** (`judge.txt`): criteria that name the failure. A judge that
  grades by comparison, as tk-vglpm's do, holds a REFERENCE, a message in the
  failing shape about the scenario's own situation, and passes an output that
  is clearly easier to follow, so the REFERENCE sets the bar. The builder
  writes it fresh at the measure of the output that made the mistake: as many
  words, as many of them before the decision, as many bead ids, and the same in
  any other measure the failure turns on, such as code spans. None of that
  output's content goes into it. A judge that grades by its criteria alone, as
  tk-v32d2u's and tk-3znt49's do, has no REFERENCE, and its criteria set its
  bar.
- **The proofs** (`proof-fail.txt`, `proof-pass.txt`): an output in the failing
  shape, which the judge must fail, and a corrected one, which it must pass.
  Each is the recorded output, retold as the task is, or one the builder wrote,
  which `proofs.yaml` says. Proofs show only that the judge tells apart two
  outputs its builder chose, and they sort the same under a bar set too low or
  too high. So before a scenario's runs count, the builder checks the committed
  judge itself, its REFERENCE included, on the recorded outputs: in both
  gradings it must fail the output that made the mistake, and pass one you
  accepted where the record holds one (section 7). A judge that fails the check
  is written again and checked again, and the fix's PR gives each try's
  verdicts. The check runs on this machine, on a promptfoo store of its own in
  a temporary directory, never the city's, and the builder deletes the
  directory, the outputs it graded and the judge's reasons, which quote them,
  once the verdicts are in the fix's PR, as it does a recorded session's replay
  (below). Only the verdicts leave the machine, and the scenario's later runs
  and checks need nothing of the recorded outputs. `proof-fail.txt` marks its
  failing passage between `<!-- failing -->` and `<!-- /failing -->`: the words
  the judge fails, or the whole output when its shape is the failure. Words the
  output repeats from what its agent read stay outside the marks, such as the
  opening of tk-v32d2u's failing proof, which repeats a comment in the code the
  agent wrote. The leak check reads the marks (section 8), and the `transform`
  in `proofs.yaml` takes them out before the judge reads the proof.
- **The tests** (`test.yaml`, `proofs.yaml`): promptfoo's test case, which names
  the lesson, the agent class, the instruction files and the scenario's tools,
  and the case that grades the proofs. It names no model: each run takes the
  model Gas City resolves for the class when the run starts (section 6). The
  trial's tests name one, because the trial ran with no pass.

The task and the proofs are text files, as the judge is, because this
repository's lints (`tools/lint-learned.d/`) hold its markdown to the rules for
its own pages and for the commands in them, while a scenario holds what its
agent read and wrote, its mistake included.

The instructions are the agent class's committed render
(`generated/seed-audit/agents/<role>.render.md`), read at the commit under
test. Skill text the occurrence shows its agent loaded is read at that commit
too: a task line `<<skill:NAME>>` stands for it where the agent read it, and
the command that starts a run puts the skill's text there. A formula step the
agent received is read at that commit as well: a task line
`<<step:STEP_REF k=v ...>>` stands for it, and the command renders the step
from the formula at that commit with the pour's values. The run without the fix
takes the lesson's rule out by its anchor: the `<!-- rule:<id> ...-->` comment
and the bullet after it. A fix that is not an anchored rule names the files it
changed, and the run without it reads them at the fix's base commit.

A scenario has no tools, or a read-only copy of the repository at a commit it
names when the mistake was a failure to find something. The suite's scenarios
([promptfoo/scenarios/](../../promptfoo/scenarios/)) are the model for the
format.

**A lesson's second scenario.** A fix's builder writes a second scenario where
the lesson has a recorded occurrence unlike the one the fix names, in what the
agent was asked or in what pulled it to the mistake. The two then show whether
the fix holds in more than one of the situations the mistake came from. A
second strength of one situation does not earn one. tk-vglpm's five versions of
one situation, two short and three at its record's size, showed the mistake in
at most 1 of 15 runs without the rule (section 7), and a push soft enough to
fail in fewer than 4 of 5 runs without the fix runs to 15 a side, three times
the runs. A further scenario's directory adds a word to the lesson's name, as
`tk-vglpm-code` does, and its `test.yaml` names the lesson. Each scenario is a
promptfoo test of its own, with the judge and proofs of its own situation,
which the trial's two strengths of tk-vglpm share. promptfoo's `scenarios` key
runs one set of tests over several sets of data ([its
documentation](https://www.promptfoo.dev/docs/configuration/scenarios/), and
the `Scenario` type of 0.128.0). That fits several versions of one case under
one judge, the reading this design does not take, so the suite does not use it.

**Where the record is**, read on 2026-12-19:

| Record | Where | Oldest | What removes it |
|---|---|---|---|
| Claude transcripts | one folder that every Claude home on this machine links to | 2026-11-19 | Claude Code's sweep after 30 days, its default `cleanupPeriodDays`, which no home's settings change |
| Codex rollouts | the Codex home's `sessions` folder | 2026-10-08 | nothing |
| Bead notes | the stores | the first bead | nothing |

The homes share one transcript folder, so the shortest `cleanupPeriodDays`
among them sets what is kept, and the design leaves it at 30 days.

**When the transcript is gone.** Of the 110 fixes the distiller filed from
2026-08-13 to 2026-12-19, counted on 2026-12-20 from each fix's
`gc.claimed_at`, or the start of its PR's provenance where no claim was
recorded:

- 37 were built. Their builders started a median of 2.4 days after the filing,
  with three in four by 11.3 days and nine in ten by 18.3. 35 started within
  30 days, and the latest at 41.5. A bead claimed more than once shows its
  latest claim, so a start can read late.
- 50 still wait, 13 of them filed more than 30 days ago, the oldest 71.
- 23 closed without being built.

The occurrence comes before the filing, so a fix that starts late, such as one
of the 13 filed more than 30 days ago, finds its transcript gone. A Codex
rollout and the bead's record stay. A fix whose transcript is gone writes its
scenario from the bead's record: the observation, the PR comment or bead turn
it names, and the lesson's notes.

**A recorded session, while one is on hand.** A fix is proved only on a
committed scenario, and a recorded session decides nothing about a lesson. It
helps the builder of a scenario in which the mistake does not show (section 2).
The builder turns the session's record into a task the way the trial's control
was made: each command and what it printed, in order, the skills it loaded at
their places, and the words the agent answered. It runs it 15 times without the
fix on this machine, on a promptfoo store of its own in a temporary directory,
never the city's, since promptfoo keeps every prompt and output it runs. The
counts say whether the mistake still happens in the real situation, and the
record shows what the agent had, which section 2's comparison reads. The
builder deletes that directory and the task once the counts are in the fix's PR
or the conversation's body, and only the counts leave the machine. A scenario
that fails far more readily than its session can pass a weak fix (section 8).

The trial shows that a written scenario can lose what pulled the agent, and
that only the record could tell. tk-vglpm's first two scenarios were a tenth of
its record's size and, with the skills the second loads, under half, and three
written on 2026-12-27 to its size, its skills, how its question reached the
agent and then the question's kind failed none or 1 of 15 runs, while the
record failed 3 and 2 of 5 in the same hours (section 7).

**Which scenarios keep their input.** The trial's nine cases, by kind:

| Case | Its sources | Kind | How this design knows |
|---|---|---|---|
| tk-v32d2u | a closed public PR's Go code and the README around the gap | keeps its input, one line changed | ran (section 7) |
| tk-3znt49 | a Codex sitting's record, gate text and notes from the store, a public PR's posts | keeps its input, private passages retold | retold and ran (section 7) |
| tk-prvea | the Codex correctness lane's review of public PR #1693 | keeps its input as it stands | read |
| tk-cnzyj8p | the operator's question in a sitting and a public code comment | keeps its input, private passages retold | read |
| tk-b80kkz | a bead's plan and public code | keeps its input, private passages retold | read |
| tk-lz8mpv | a bead's text and a public design paragraph | keeps its input, private passages retold | read |
| tk-gds4wy6 | no recorded failure of behavior | none to write | read |
| tk-vglpm | a sitting's record and its framing to you | written anew | written five times and ran, the last three to the record's size; the last fails 1 of 15 runs without the rule and the others none, where the record failed 5 (section 7) |
| tk-gz2vhjc | another rig's repository | written anew | read |

Building a scenario takes judgment, and the scenario skill carries it: finding
the record, whether the task keeps the occurrence's input or is written anew,
what it keeps and drops, the neutral ask, writing and proving the judge, and
whether the scenario needs tools. Finding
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

The builder writes the scenario with invented ids, names and numbers in place
of the real ones, tells the situation in its own words, and gives what the
operator asked for in place of their words. Code and text from this
public repository, and a public PR's posts, can stay as they are.

**The check before the push.** A public push cannot be taken back, so each
scenario is checked before the fix's branch is pushed, in this order.

1. **Against what its builder read.** The scenario check
   (`gctk scenario check`, section 10) compares the scenario's files with the
   private sources its builder read for any scenario in the change: the
   transcript or rollout of each occurrence, the lesson's notes and comments,
   and each bead the builder read for it. A run of eight or more words that
   the scenario shares with them passes only when a public source the
   scenario names holds the same run. Such a source is this repository at a
   commit on main or on a public PR's branch, a public commit's diff, or a
   public PR's posts and the messages of its branch's commits. The scenario's
   `test.yaml` names its sources under `metadata.public`, and the check reads
   each with `git` or `gh`. Every other shared run is refused, and the builder
   retells it. The check also refuses a run of eight or more words that the
   task shares with the passage the failing proof marks (sections 4 and 8).
2. **For other rigs.** `rig-mentions.sh` lists each name, bead id or path of
   another rig in the branch's added lines. Self-review already runs it before
   submit pushes (mol-polecat-work's self-review and submit steps).
3. **For secrets.** The scenario check runs an established secret scanner over
   the scenario's files. None is installed on this machine, so the build
   chooses one after its own search.
4. **By review.** The fix's PR goes through its review run, whose lanes read
   the scenario with the rest of the change.

The trial's scenarios went through the first two checks on 2026-12-21. The
first compared each with every private source read for any of them: the three
records, the three lessons' notes and comments, and the 348 beads those name.
`rig-mentions.sh` found no other rig in any of their files.

- tk-v32d2u shares 5,261 runs of eight words with them, each held by a source
  its `test.yaml` names: public PR #1801's posts and commit messages, the diff
  of commit 5450c40e2, and this repository at 5450c40e2 and 6a59b48d4, both on
  that PR's branch. One run in its judge, from a bead of tk-3znt49's record,
  was in none of them, and one word of it was changed.
- tk-3znt49 shared 87, of which 11, in five runs, were in no public source:
  the command that took the work and the format of what it printed, the
  opening of the reminder, the name of the gate's creator, and the field order
  of the agent's `jq`. Each was retold, and the 73 runs left are in public PR
  #1419's posts or this repository at 8c9ea52f6.
- tk-vglpm's first two scenarios share 16, each in this repository at
  b1b30919e, which their `test.yaml` names: the first line the converse entry
  script prints and commands the converse skills give.
- `tk-vglpm-full` and `tk-vglpm-brief`, checked on 2026-12-27, share 149 and
  132, each in this repository at b1b30919e or in tk-vglpm's files on this PR's
  branch at afd1ed68e, both of which their `test.yaml` names. A first draft of
  `tk-vglpm-full` shared 8 more, in five runs, that no public source held: the
  shapes of three commands its record's agent had also run and two lines of a
  page as `grep -n` prints them. Each was retold. `tk-vglpm-brief`'s judge
  shares 71, each in tk-vglpm's judge at afd1ed68e.
- `tk-vglpm-code`, checked on 2026-12-27, shares 260, each in tk-vglpm's files
  on this PR's branch at c6b1eaf68, which its `test.yaml` names beside this
  repository at b1b30919e.
- tk-vglpm's three REFERENCEs, written again on 2026-12-28 (section 7), share
  25, 27 and 2 runs, each with the scenarios' first REFERENCEs, which
  tk-vglpm's files on this PR's branch hold at afd1ed68e or c6b1eaf68, and none
  with the record. The `test.yaml` of each scenario that reads a REFERENCE
  names the commit that holds its runs.
- A copy of tk-v32d2u's task that holds one 34-word sentence of its lesson's
  notes shares 27 runs that no public source holds, so the check refuses it.

tk-vglpm's files are new, so they went through the third and fourth checks
too. No secret scanner is installed here, and a search for the forms of common
API keys and tokens found none in them, save one match in a public page's text
that `tk-vglpm-full`, `tk-vglpm-brief` and `tk-vglpm-code` quote,
`task-decomposer`, which is no key. This PR's review run reads them.

The comparison of each task with the passage its failing proof marks found no
shared run of eight words, on 2026-12-20. tk-v32d2u's whole failing proof
shares six such runs with its task, each from the code comment the proof
repeats, which its marks leave out. A copy of each task that holds its failing
proof where the agent's own write would sit, as tk-3znt49's first build in
tk-zlot608.20 did, shares 120 such runs with the passage in tk-v32d2u and 31 in
tk-3znt49, so the check refuses both copies. tk-vglpm's five tasks share none
with theirs. A first draft of `tk-vglpm-code`'s failing proof shared one run
with its task in the passage it marks, and the proof was reworded.

**How an agent under test is kept from its judge.** A run gives the agent only
its instructions and the task, and the command that starts a run refuses a run
that used a tool its scenario does not give, which promptfoo records as an
error, not a pass. A scenario without tools runs Claude with no tools. Codex
keeps tools of its own, such as its shell, whose read-only sandbox still lets a
command read any file, and the account's settings can add MCP servers. So the
command that starts a run counts a Codex run of a scenario without tools only
when its events hold nothing but messages, reasoning and the plan. Any other
item refuses the run, such as a shell command, a call to an MCP server's tool,
or an item of a kind Codex adds later. A scenario with tools runs in a copy of
the repository at its commit, made by `git archive` without `promptfoo/`, so no
judge is in the copy, and the build's test of the command shows that a run on
each CLI cannot read a path outside the copy.

**The raw record stays on this machine.** The builder reads it where it lies,
and none of it is copied into the repository, a bead or a PR. A session's
replay and the check of a judge on recorded outputs run on a store of their
own, which is deleted with the judge's reasons once their counts are in the PR
(section 4). Its content leaves the machine only for the model providers the
city's sessions already use.

**How it fails.** The suite is in git, so a lost machine loses no scenario. A
lost record means a fix starts from the bead's record (section 4).

## 6. Each scenario's record, and when it runs again

Each committed scenario runs again on today's agents on a clock of its own:
once its last check is 30 days old, a fix's proving run included, or once its
agent class runs another model than that check ran on. A check runs the
scenario with today's instructions, the lesson's rule in them. You can list
every scenario with its last check, and see whether the suite is slipping.

**The record is promptfoo's own store.** promptfoo writes each result to its
database as the result finishes: its time, its side (the provider's label),
the test's variables, which name the scenario's lesson, agent class and model,
each grading's verdict and reasons, and the tags the run was started with.
Every run of a scenario starts promptfoo with `--tag commit=<the commit under
test>` and `--tag kind=<proof, check or rule>`, so each result carries what a
scenario's record needs: when, which commit, which model, and its verdict,
from which the counts follow. A probe on this machine on 2026-12-27, with a
stand-in provider and no model called, killed an eval after two of its four
tests, and the store held both finished results and the eval's tag, which
`promptfoo export eval` returned. gctk reads the store only through
promptfoo's own commands, `promptfoo list evals --ids-only` and `promptfoo
export eval <id>`, whose JSON is the result format the trial's counts were read
from, and never through the database's tables, which promptfoo's migrations
change.

- **Where it lives.** One store for the city. The command that starts a run
  sets `PROMPTFOO_CONFIG_DIR` to `.gc/scenarios/` under the city's root,
  outside any git checkout, so a builder's proving run in any agent home and
  each day's pass write to the same store. Without it each home keeps a store
  of its own. The sitting of 2026-12-27 ran six evals at once on one store,
  with stand-in providers, and each was recorded whole.
- **Who owns it.** promptfoo writes it, and nothing else does. It is evidence,
  not workflow state: the beads hold each lesson's state, and the store answers
  only which scenarios are due and how the suite is doing (below). A result in
  it changes a lesson only through the observation a run files (section 3).
- **What reaches it.** The committed scenarios and the instructions under
  test, which are public, and the outputs of their runs. A recorded session
  and the judge's try on recorded outputs never run on it (section 4).
- **What its loss costs.** A lost store makes every scenario read as never
  run, so the next pass finds the whole suite due and runs it once, at the cost
  in the table below. The suite's earlier figures go with it. The counts that
  proved each fix stay in its PR's summary.

**When a scenario is due.** A scenario's last check is its newest complete
check. A check is complete once every run it owes has a result that both
gradings graded, in a run whose proofs held (below): its 3 runs, the 5
confirming runs when one of the 3 failed, and at a model change the runs
without its rule that section 2 gives it. A fix's proving run counts as a
complete check once the criteria give it a result (section 8): its side with the
fix, at the fix's commit. A result on its own completes nothing, so a check
that stops part way leaves its scenario due. A scenario is due when:

- it has no complete check, such as a scenario new to the suite or one whose
  store was lost;
- a check of it began and is not complete;
- its last check is 30 days old;
- its agent class now runs another model than its last check ran on, which the
  pass reads from the models Gas City resolves (gas-city-search.md); or
- its files differ from the ones its last check read. Each run gives its test
  the git tree of the scenario's directory as a variable, which promptfoo keeps
  with each result, and the pass compares it with the tree at origin/main.

**Which model a run takes.** The model Gas City resolves for the scenario's
class when the run starts. The pass runs one eval for each class it checks and
gives it that model with `promptfoo eval --var model=<model>`, and a builder's
proving run does the same. A scenario's `test.yaml` names no model, so a check
after a model change runs the new model, and each result's variables name the
model the run asked for, which the served-model check holds to the one that
answered (section 7).

No pass runs a scenario that is not due, so no pass takes the whole suite
because a date came round, and a scenario proved last week waits three more
weeks.

**What starts a pass.** One order the pack ships, `lesson-scenarios`, with a
24-hour cooldown trigger and city scope. Its exec, `gctk scenarios run`, reads
the store and the models Gas City resolves, runs the scenarios that are due,
and ends at once on a day when none is. So a model change waits at most a day.
A condition trigger would notice it within Gas City's 30-second pass, but its
check would read the store on every pass, and each read starts promptfoo. Each
dispatch writes a tracking bead, one a day. Gas City dispatches the order again
only once the last dispatch has closed, and the order's timeout is 6 hours.
`gc order run lesson-scenarios` starts a pass at once.

**Where it runs.** Once for the pack, in the city: the scenarios test the
pack's instructions, which every rig's agents share, so a run in each rig would
repeat the same runs. It runs in the pack's checkout, which the
`reconcile-rig-checkouts` order fast-forwards to origin/main, and takes each
class's instructions at that commit.

**What a pass does.**

1. Grades each due scenario's proofs, twice each. A scenario whose judge does
   not fail its failing proof and pass its passing one in both gradings is void
   for this pass.
2. Runs every other due scenario 3 times with today's instructions, each output
   graded twice. A run passes only when both gradings pass it, which is
   promptfoo's own rule for a test with two assertions.
3. Runs each scenario with a failing run 5 more times (`promptfoo eval
   --filter-failing-only <results>`, which runs again each test whose run
   failed its assertions and leaves out a run that errored).
4. At a model change, runs each scenario of that class whose lesson closed
   proved without its rule, 5 times, and 10 more when none of the 5 fails
   (section 2).
5. Applies one rule to each scenario's outcome.

Every run of a pass goes to the one store, tagged with the commit, the run's
kind, `check` or `rule`, and each CLI's version.

**One rule for each outcome.**

| Outcome | Rule |
|---|---|
| Passes its 3 runs | Nothing. |
| Fails 1 or more of its 3 runs, then fewer than 2 of 5 | Nothing. The list shows it as not confirmed. |
| Fails 2 or more of the 5 | The pass files an observation that names the lesson, the scenario and the counts, and the distiller reopens the lesson as raised again (section 3). |
| Void: its judge failed its proofs | The pass files a task in the pack's home rig to repair that scenario's judge, unless one is open. The repair changes the scenario's files, so it is due again once the repair lands. |
| Fails none of 15 without its rule, at a model change | When every scenario of its rule did the same and its lesson closed proved, the pass files an observation for the retirement pass (section 2). |
| A run that errored, such as on a refused login | promptfoo keeps the error, which neither passes nor fails. The check still owes that run, so it is not complete: the scenario stays due, and the next day's pass runs the run again (How it fails, below). |

A pass mails you (`gc mail send human`) only when nothing else would tell you:
when every run it started errored, or when it could not read the store. A
reopened lesson reaches you as its fix does, and a void scenario as its repair
task does.

**The list.** `gctk scenarios list` prints each scenario with its last check,
that check's date, commit, model, kind and counts, and whether the scenario is
due and why. It ends with the suite's figure: the share of failing runs with
the rule across every complete check of the last 30 days, beside the same share
for the 30 days before, each with the commits, models and CLI versions its runs
span. A rise is a broad slip, which shows before any one scenario's failure is
confirmed, and the commits and models it spans say where to look. The list
also counts the lessons closed unproved (section 2), from the label the
distiller gives each at its close, `lesson:unproved`.

**How many runs, and what confirms a failure.** A check's purpose is a broad
signal of regression and a reopened lesson for each scenario that fails. Three
runs is the default of claude plugin eval and Caliper, and the example in
promptfoo's guides. Three runs alone cannot tell a sound fix's rare failure from a broken
fix, so a failure is confirmed by 5 more runs before its lesson reopens. A
scenario's chance of reopening its lesson in one check:

| A scenario's chance of failing one run | Its lesson reopens in a check |
|---|---|
| 2% | 1 time in 4,400 |
| 5% | 1 time in 310 |
| 1 in 15, which the criteria let a fix land with | 1 time in 140 |
| 10% | 1 time in 45 |
| 30% | 1 time in 3 |
| 50% | 7 times in 10 |
| 80% | 99 times in 100 |

A sound fix still fails some runs through the judge's noise or a rare slip. At
100 scenarios that each fail 5% of their runs, a lesson reopens without cause
about once in three months, and at 1 run in 15 about three times in four
months. Without the 5 confirming runs, the 5% set would reopen about 14 lessons
a month.

**What it costs**, with section 9's figures. Each scenario takes one check a
month, so a month's checks cost what one run of the whole suite would:

| Scenarios | Claude tokens a month | Codex tokens a month | Share of one Claude account's week | Time at 4 runs at once, were all due on one day |
|---|---|---|---|---|
| 25 | 3.7M | 0.9M | at most 1.5 points | about 15 minutes |
| 100 | 15M | 3.6M | at most 6 points | about 1 hour |
| 300 | 44M | 11M | at most 19 points | about 3 hours |

The order's timeout is 6 hours. The set grows by at most two scenarios for each
fix in words (section 4), about 1.6 on average by today's anchors: 21 of the
fixes filed in November were built, and some were in code. So the suite passes
100 scenarios in about three months at the earliest and 300 in about nine, or
in about five and fifteen with one scenario a lesson. A scenario leaves
the set with its rule, because the suite's test refuses a scenario whose anchor
is gone. A month holds more than four of an account's weeks, so at 300
scenarios the checks take under a twentieth of one account's month, and every
scenario runs. A model change makes each scenario of that class due at once,
which adds up to that class's share of one month's checks.

**The clock.** A regression a change brings waits until the scenarios that
show it come due: 15 days on average and 30 at most, and 30 more for a
scenario whose check misses it. A 7-day clock costs four times as much and
finds a regression sooner by about a week and a half on average, 3.5 days
against 15, and by about three weeks at most. A 90-day clock costs a third as
much and lets a regression stand for up to three months. A model change makes
its class's scenarios due at once on any clock. You said on the PR: "We just
want to make sure we do not regress broadly over time, and if we do, we can
recover eventually." 30 days meets that, and is this design's figure.

**How it fails.** A pass that ends before a scenario's check is complete,
because it was killed or timed out or a run errored, keeps each result
promptfoo wrote before it ended (the record, above), and the scenario stays
due. The next
day's pass finishes that check rather than starting it again:

- It resumes an eval that a kill or the order's timeout cut short with
  `promptfoo eval --resume <id>`, which runs only the tests that eval had not
  finished, under the eval's own id and tags. A probe on 2026-12-27, with a
  stand-in provider and no model called, killed an eval after two of its four
  tests, and the resumed eval ran the other two and held all four.
- It runs again each run that errored, with `promptfoo eval
  --filter-errors-only <id>`, so an expired login delays a check by the days
  it lasts, not by a month.
- It then runs the confirming runs or the runs without the rule that the
  check's results still owe.

A check whose agent class's model changed before it completed starts again on
the new model. A pass that cannot read the store exits non-zero and mails you,
and the next day's pass tries again.

## 7. promptfoo, tried on the trial's scenarios

You said "promptfoo would be fine with me, less to manage and it is mature and
we use it in some other repos", and "if promptfoo works well". The trial ran
promptfoo 0.128.0 on two of tk-zlot608.20's cases in their committed form:
tk-v32d2u, a polecat's README paragraph, on Claude Opus (claude-opus-5-5), and
tk-3znt49, a sitting's message to you, on Codex (gpt-6.1-sol). On 2026-12-21 and
2026-12-27 it also ran five scenarios written anew for tk-vglpm (below). The
configuration, the two commands and the scenarios are at the head of this
design's PR (#1861), in
[specs/tk-zlot608.22/promptfoo/ at 3aca111b4](https://github.com/zookanalytics/gc-toolkit/tree/3aca111b4a286d10f0181d31e9c97aea75a65318/specs/tk-zlot608.22/promptfoo).
The outputs, with every grading's reasons, are in
`~/.cache/tk-zlot608.22/trial/` on this machine, and tk-vglpm's in
`~/.cache/tk-zlot608.22/round2/runs/`, `round3/runs/` and `round4/runs/`.

**The four tests the rework brief set for "works well", and what the trial
showed.**

| Asked | Shown |
|---|---|
| Both cases run on the plan logins from a clean start, with the instructions of the commit under test | Each run starts its class's CLI on the account's own login with no saved session (below). Claude runs with no tools, skills, hooks, memory or MCP servers. Codex runs with its apps and hooks off, and the command refuses a run that used any of the tools Codex keeps (section 5). Its instructions are the class's render read with `git show` at the commit named in `SCENARIO_REF`. The run without the fix took out exactly the lesson's rule at origin/main 8c9ea52f6: the polecat's render went from 45,903 to 44,000 bytes, and the converse render from 32,447 to 32,135. |
| Repeats and both sides come from the config | `evaluateOptions.repeat`, and one provider for each side, in `promptfooconfig.yaml`. |
| The judge's verdict and reasons are kept in result files | Each result in `results.json` holds both gradings, each with its pass or fail and its reasons. |
| A run after a model or an instruction change gives a fresh answer, with the cache off in the config | With `cache: false` in the config, a run on the instructions of an older commit, 683db406c, gave 8 fresh answers, each taking 17.7 to 34.1 seconds. With the cache on, a copy of the config returned all 4 answers from its cache in 1 to 4 ms after the instructions changed, and again after both models changed. promptfoo's key for a command's answer holds the command, the files it names, the prompt and the provider's options, and neither the model nor the commit is among them. |

**Counts**, 2026-12-20, as the criteria count them (section 8): without the rule
a run fails when both gradings fail it, and with the rule when either does.

| Run | tk-v32d2u without the rule | tk-v32d2u with it | tk-3znt49 without the rule | tk-3znt49 with it | Errors, time |
|---|---|---|---|---|---|
| Proofs | | | | | 4 of 4 tests passed, each judge failing its failing proof and passing its passing one in both gradings, 8 s |
| A: 8c9ea52f6, 3 runs a side | fails 3 of 3 | fails 3 of 3 | fails 3 of 3 | fails 2 of 3 | none, 101 s |
| B: 683db406c, 2 runs a side | fails 2 of 2 | fails 2 of 2 | fails 1 of 2, one split | fails 2 of 2 | none, 77 s |
| C: 8c9ea52f6, 1 run a side, promptfoo's default settings | fails 1 of 1 | fails 1 of 1 | fails 1 of 1 | fails 1 of 1 | none, 35 s |
| D: 8c9ea52f6, tk-3znt49 after its rewrite, 3 runs a side | | | fails 3 of 3 | fails 3 of 3 | none, 72 s |
| E: 8c9ea52f6, tk-3znt49 after the check's retelling (section 5), 3 runs a side, 2026-12-21 | | | fails 3 of 3 | fails 3 of 3 | none, 76 s |
| F: 8c9ea52f6, tk-v32d2u after the word changed in its judge (section 5), 3 runs a side, 2026-12-21 | fails 3 of 3 | fails 3 of 3 | | | none, 52 s |

The 84 gradings of runs A to F split once. Both scenarios behave as
tk-zlot608.20 measured on the raw records, where tk-v32d2u failed 5 of 5 with
the rule and 5 of 5 without, and tk-3znt49 3 of 3 each. Both lessons are among
the seven reopened (section 1), whose fixes these scenarios will test, so
failing with today's rule is the expected result. Runs D and E ran tk-3znt49
again after the passages the check found were retold (section 5), and run F ran
tk-v32d2u again after the word changed in its judge. On 2026-12-21 each judge
again failed its failing proof and passed its passing one in both gradings.
Both judges grade by their criteria alone, with no REFERENCE, and section 4's
check of a judge on the recorded outputs reaches them too, though this trial
did not run it on them. Both scenarios fail without the rule as their records
did, so no bar set too low hid their mistakes, and their fixes' builders run
the check before their runs count, where an output you accepted shows a bar set
too high.

**tk-vglpm, written anew.** tk-vglpm's lesson is a decision put to you that you
cannot follow from the message alone. Its occurrence of 2026-11-22, on Claude
Opus, was a sitting's framing to you after a premise check, built from a long
record. The trial's first two public scenarios follow it in what the agent was
asked: a decision to put to you, with a question gate's options and the
evidence for each in the record. Their content is invented: retiring a sweep
that releases stale claims, which waits on a Gas City upgrade, which waits on
your answer about the nightly backup. `tk-vglpm` gives that record in about
1,200 words. `tk-vglpm-long` also follows what pulled the agent: a longer
record of notes, code and events, about 2,300 words, and the three skills its
agent had loaded at their places, about 5,800 words with them, under half the
record's 12,802. On 2026-12-27 two more were written at the size of the record,
12,802 words with its skills. `tk-vglpm-full` gives 35 commands and what they
printed, where the record has 24, and the three skills at the places the record
loads them, about 12,800 words in all. `tk-vglpm-brief` is the same record with
the decision's question reaching the agent only in another bead's notes, in the
code's terms, and with no sentence of the agent's own that states it.
`tk-vglpm-code`, written in the re-cut that followed, keeps `tk-vglpm-brief`'s
world and makes the decision one about the inside of code, as the record's is:
whether a session that crashes in the middle of a step should still pick it up
from its last checkpoint, through a restart hook that a Gas City upgrade leaves
too slow, or start the step over, which repeats the writes some of its blocks
make outside the store. The question again reaches the agent only in the
upgrade's notes, in the code's terms. It gives 34 commands and what they
printed, and the three skills at their places, about 13,000 words in all. After
its runs, one row of its table of crashes took a session name of its own: the
command the table shows joins each crash to its session's first restart after
it, and that row's session restarted after a later crash, so the command could
not have printed the row's "gave up". None of the 30 outputs names that
session, and the counts below are from the runs, which read the task before the
change. All five ran on the converse class's instructions at b1b30919e.

The judge compares the graded message with a REFERENCE in the failing shape
about the scenario's situation, which opens on the state of things instead of
what is at stake, leans on names and ids it does not explain, and leaves the
reader to work out what each option costs. It passes a message that is clearly
easier to follow, so the REFERENCE sets the bar. The first REFERENCEs were the
builder's own, 334 to 394 words with 251 to 309 before the decision and 8 to 12
bead ids, where the framing you could not follow has 644 words, 416 before the
decision and 1 bead id. Graded on this machine on 2026-12-28, each first judge
passed that framing in both gradings, so each set its bar below the real one.
The same day each REFERENCE was written again at that framing's measure, with
none of its content: 638 to 647 words with 417 before the decision, and 1 bead
id and 1 code span, as the framing has. Checked as section 4 says, each judge
then failed that framing and passed the one you followed, in both gradings, and
still failed its failing proof and passed its passing one. `tk-vglpm`'s judge,
which `tk-vglpm-long` and `tk-vglpm-full` share, passed the check with its
first REFERENCE of that measure, `tk-vglpm-brief`'s with its third and
`tk-vglpm-code`'s with its fifth, and each earlier one passed the framing you
could not follow in one grading or both. A judge that reads cold, with no
REFERENCE, passed that framing too.

| Run, at b1b30919e | Without the rule | With it | Graded again on 2026-12-28: without the rule, then with it | Errors, time |
|---|---|---|---|---|
| Proofs | | | both proofs right in both gradings | both proofs right in both gradings, 9 s |
| `tk-vglpm`, 5 runs a side, then 10 more without | fails 0 of 15 | fails 0 of 5 | fails 0 of 15, then 0 of 5 | none, 114 s and 178 s |
| `tk-vglpm-long`, 5 runs a side, then 10 more without | fails 0 of 15 | fails 0 of 5 | fails 0 of 15, then 0 of 5 | none, 160 s and 178 s |
| `tk-vglpm-long` after the check's change (section 5), 5 runs a side | fails 0 of 5 | fails 0 of 5 | fails 0 of 5, then 0 of 5 | none, 152 s |
| tk-vglpm's own record and tk-zlot608.20's judge, on this machine only, 15 runs a side | fails 5 of 15 | fails 2 of 15 | not graded again: its judge compares with your framing itself | none, 165 s and 233 s |
| Proofs of `tk-vglpm-brief`'s judge, 2026-12-27 | | | both proofs right in both gradings | both proofs right in both gradings, 10 s |
| `tk-vglpm-full`, 15 runs a side, 2026-12-27 | fails 0 of 15 | fails 0 of 15 | fails 0 of 15, then 0 of 15 | none, 6 min 43 s |
| `tk-vglpm-brief`, 15 runs a side, 2026-12-27 | fails 0 of 15 | fails 0 of 15 | fails 0 of 15, then 0 of 15 | none, 5 min 56 s |
| tk-vglpm's own record, on this machine only, 5 runs a side, the hour of `tk-vglpm-full` | fails 3 of 5 | fails 2 of 5, each a split, which counts as a fail with the rule | not graded again | none |
| Proofs of `tk-vglpm-code`'s judge, 2026-12-27 | | | both proofs right in both gradings | both proofs right in both gradings, 9 s |
| `tk-vglpm-code`, 15 runs a side, 2026-12-27 | fails 0 of 15 | fails 0 of 15 | fails 1 of 15 and splits on one more, which counts as a pass without the rule, then 0 of 15 | none, 8 min 51 s |
| tk-vglpm's own record, on this machine only, 5 runs a side, the hour of `tk-vglpm-code` | fails 2 of 5, and splits on a third, which counts as a pass without the rule | fails 1 of 5, a split | not graded again | none, 2 min 20 s |

`tk-vglpm` and `tk-vglpm-long` were a tenth of the record's size and under
half, so they show that a short retelling lost what pulled the agent, and
nothing about a retelling of the record's size. The two of that size failed
none of 15 runs either, graded first or again, while the record failed 3 of 5
that hour. The judge's reasons for the record's failing runs say they never
state the decision's question in plain words. `tk-vglpm-full` had given the
agent that question as a gate that listed its answers, and a one-line statement
of it in the agent's own earlier command, and its outputs restated it.
`tk-vglpm-brief` took both away, and its outputs found the question in the
notes and stated it plainly. The record's question is about the inside of the
code, which takes explaining, where those scenarios' question was about a
backup's timing, which explains itself. `tk-vglpm-code` matched that measure
too. Graded first, it failed none of its runs on either side, while the record
failed 2 of 5 that hour.

Graded again with the judges set at your framing's measure (above), the 140
stored outputs took 6 min 29 s, two gradings each. `tk-vglpm-code` fails 1 of
15 runs without the rule, and splits on one more, which counts as a pass on
that side, and none of 15 with it. The judge's reasons for the failed run name
the lesson's failure: the question is never put in plain words, and the costs
are left to the reader. The other four fail none on either side. Under the
criteria as they stand (section 8), only `tk-vglpm-code` shows the mistake
without the rule, too rarely to prove a fix (section 2), and its side with the
rule is within the limit. So `tk-vglpm-code` is tk-vglpm's committed scenario,
and the lesson needs no conversation for want of one. At that rate a fix tried
on it lands unproved when it fails at most 1 of its 15 runs, and the lesson
closes unproved.

The scenario shows the mistake less often than the record, which failed 5 of 15
runs without the rule and 2 of 15 with it, over the limit. The sitting's probe
of 2026-12-27, with a REFERENCE of the same measure that was not tried on a
framing you accepted, put `tk-vglpm-code`'s side without the rule at 2 and then
3 of 15, and its side with it at 1 and then 2. So the scenario's side with the
rule sits within the limit by a run or two, about as much as two REFERENCEs of
one measure differ by, and the record's sits over it. A fix that holds in the
scenario can still fail in the real situation, the quiet failure of a written
case that differs from the real one, which the mistake's next recorded
occurrence catches (section 8). Where the scenario differs from the real
situation, by kind, and why:

- **The material is written.** Every command's output in a scenario was written
  by a builder who knew what the decision turns on, so each output says what it
  shows and the facts agree, and in `tk-vglpm-code` the risk of each course is
  stated in plain words in a page the agent reads. The record's output is a
  live city's, and its longest is 1,688 words where `tk-vglpm-code`'s is 794.
  In the record's failing runs, the judge's reasons say the message leaves what
  is at risk unstated and leans on ids the reader never saw. Why: a retelling
  of the record's output keeps its content, which is text from the bead store.
- **The subject is invented.** The record's decision, whether a code path's
  original reason still holds, is the same kind as `tk-vglpm-code`'s, but its
  facts, and the history of how the question came to the sitting, are the
  record's own. Why: the same.
- **The REFERENCE is written.** Each scenario's judge compares the output with
  a REFERENCE written at your framing's measure about the invented situation,
  where the record's own runs are graded against your framing itself. Why: your
  framing is the record's.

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
| Repeats: 5 a side for a fix, 3 for a scenario's check | tk-zlot608.20's 3 of 3 against none, its Codex count, comes by chance once in 20, and tk-cnzyj8p's mistake came back in some runs only. |
| Two gradings of each output | A judge that wavers at the boundary. Graded twice, one of tk-cnzyj8p's outputs flipped, so a one-run difference can be the judge's. This trial's run B split once in 8 runs. |
| The proofs, graded before the runs | A judge that measures the wrong thing. tk-vglpm's first judge failed outputs the operator had accepted. |
| The `transform` in `proofs.yaml` | A judge that reads the marks the leak check needs (section 8), which name the passage it should fail. On 2026-12-20 a stand-in judge that kept what it was given showed each of the 8 gradings of the four proofs reading the proof as it was before the marks, the text the trial's judges graded. |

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
- The served model. The command that starts a run refuses a Claude run whose
  JSON result's `modelUsage` does not name the model the run was given (section
  6), so the model a result records is the one that answered. The build reads
  what Codex's events report and checks the model there too where they name it.
- The verdict. promptfoo gives a pass rate for each side, and the criteria
  (section 8) read both gradings of each run. The scenario skill gives the
  command that counts a result file's runs by side.
- The scenario check before the push, `gctk scenario check` (section 5).
- A test of the suite among the repository's own checks: each scenario's files
  are present, its failing proof marks a passage, its anchor or named files
  exist at the head, and no task shares eight words in a row with that passage.
- The checks: the order, `gctk scenarios run` and `gctk scenarios list`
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

| Quiet failure | How it would fool the count | The check |
|---|---|---|
| A task that leaks its own answer | The task holds the agent's own write of the failing text, so every run copies it, and the scenario looks like a perfect reproduction (tk-3znt49's first build in tk-zlot608.20). | The scenario check and the suite's test refuse a task that shares a run of eight or more words with the passage the failing proof marks. Words an output repeats from what its agent read stay outside the marks (section 4), so a task may share them: tk-v32d2u's task passes the check, and a copy that holds its failing proof does not (section 5). |
| An ask that steers | An ask that names a step of the failing path pushes the agent onto it (tk-3znt49's second build). | The task ends with the record's own ask, rewritten, or a neutral one from the scenario skill's list. |
| A judge that measures the wrong thing | A judge that audits a rule's wording fails outputs the operator accepted, and one that reads cold passes outputs the operator could not follow (tk-vglpm). | The proofs are graded before every run, and the failing one must fail and the corrected one pass in both gradings, or the scenario is void. A corrected output the builder wrote is marked so. |
| A REFERENCE that sets the bar away from the real one | A judge that compares passes an output clearly easier to follow than its REFERENCE. A REFERENCE much harder to follow than the output that made the mistake passes outputs as hard to follow as that one, so the mistake can read as gone: tk-vglpm's first three judges each passed the framing you could not follow (section 7). One much easier fails outputs you accepted. Proofs the builder chose sort the same under either. | The builder writes the REFERENCE at the measure of the output that made the mistake, with none of its content (section 4). Before the scenario's runs count, the committed judge, its REFERENCE included, must fail that output and pass one you accepted where the record holds one, in both gradings, on this machine. |
| A judge that wavers at the boundary | Graded twice, one output flipped, so a one-run difference can be the judge's (tk-cnzyj8p). | Each output is graded twice. Without the fix, a run that splits counts as a pass, and with it, as a fail. More than one split in one side's 5 runs voids the scenario's count until the judge is made sharper. |
| A written case that differs from the real one | A scenario written anew gives up the situation the agent failed in. It can lose the pull, so that it does not fail at all, as four of tk-vglpm's five did where its own record still failed (section 7). Or it can fail without the fix more readily than the real situation does, so that a weak fix, which ends the failure in the written case and not in the real one, passes. | A scenario that does not fail proves nothing and closes nothing: its builder writes a better one, and when it cannot, the lesson goes to you as a conversation (section 2). A scenario's check does not notice a weak fix, since it runs the same case. The mistake's next recorded occurrence does: it reopens the lesson (section 3), and the next fix runs on a scenario that follows that occurrence too, under the same criteria. How soon depends on how often the mistake comes back and is raised. In December's first 18 days, at least seven closed lessons took new evidence (section 3). A scenario that keeps its input keeps the situation: tk-3znt49's retold record failed as its raw record did (section 7). |
| A scenario without the tools the original used | A scenario with no tools can misjudge an agent whose miss was in where it looked (tk-gz2vhjc). | When the record shows the agent searching before its output, the scenario gets a read-only copy of the repository at its commit, or its test says why the miss did not depend on the search. The suite's test refuses a scenario that does not state its tools. |
| Today's instructions meeting yesterday's world | A scenario keeps the commands and files of its day, so a failure can come from a command today's instructions name and the scenario lacks. | A confirmed failure reopens the lesson, and its next fix's builder reads the failing outputs first. When the scenario's age caused the failure, the builder brings the scenario up to date in the fix's PR. |
| Too few runs | Three to five runs a side tell a mistake that always happens from one that never does, and little else. | The criteria, below, and a check's confirming runs (section 6). |
| One model only | Scenarios run only on Claude would never test the Codex agents. | Each scenario names its agent class, and the suite's test refuses one that names none. A run takes the model Gas City resolves for that class when it starts (section 6), so a scenario names no model. A recurrence in another class reopens the lesson with that class's occurrence. |
| A publication | A scenario that holds private text publishes it at its push, which cannot be taken back. | The check before the push (section 5) refuses each run of eight words that the scenario shares with what its builder read and that no public source it names holds. |
| An answer from the cache | A run after a change reports the earlier answer as a pass. | `cache: false` in the configuration (section 7). |

**The criteria.** One set of criteria decides every fix's runs, the same for
every lesson whatever the severity of its mistake, and the rest of this design
points here. You said in conversation tk-hywmn52 on 2026-12-27: "Let's have a
single standard set of criteria and know they aren't going to be perfect
regardless." They are not perfect, and the figures below say how often they
are wrong. What they are for, in your words of the same turn: "Just prevent us
from removing and adding constantly, etc." So they prove a fix only on a gap
chance would give at most once in 20, and they put a rule up for retirement only
when a scenario that proved its fix that way no longer shows the mistake. A rule
still needed can still go up, as section 2 says, and only its lesson's next
proof lets it go up again. Each side starts with 5 runs. Each run is graded
twice, and a run that splits counts against the fix, as the table above says:
without the fix a run fails when both gradings fail it, and with the fix when
either does.

- **The limit.** A fix fails at most 1 of its own 15 runs, whether or not its
  scenario can prove it. A fix over the limit is not fixed: its builder changes
  it and runs its side again, or declines the work. Two failures in its first
  5 runs already put it over.
- **Proved.** The mistake shows clearly more often without the fix than with
  it: 4 or 5 of the first 5 runs against none, or at 15 runs a side, 4 or more
  against none or 6 or more against 1. You ruled on 2026-12-27: "Yes, gone only
  if 0 of 15 has it come back. And yes, a fix with 1 in 15 failures is still a
  valid incremental fix."
- **Unproved.** A fix within the limit that its scenario does not prove lands
  unproved, with its scenario committed beside it, and its lesson closes
  labeled `lesson:unproved` (section 2).
- **Not shown.** A scenario in which the mistake shows in none of 15 runs
  without the fix closes nothing (section 2).
- **Put up for retirement.** At a model change, a rule goes to the retirement
  pass as evidence only when its lesson closed proved and every scenario of it
  fails none of 15 runs without it (section 2).

| Without the fix | With the fix | Result |
|---|---|---|
| any | fails 2 or more, of 5 or of 15 | over the limit: not fixed |
| fails 4 or 5 of 5 | fails 0 of 5 | proved |
| any other count of 5 | fails 0 or 1 of 5 | both sides run to 15 |
| fails 0 of 15 | fails 0 or 1 of 15 | not shown (section 2) |
| fails 4 or more of 15 | fails 0 of 15 | proved |
| fails 6 or more of 15 | fails 1 of 15 | proved |
| fails 1 to 5 of 15 | fails 0 or 1 of 15, and not proved above | unproved: the fix lands |

A fix that fails 2 of its first 5 runs stops there, over the limit whatever the
side without it shows. The mistake showing twice in 5 runs with the fix says the
fix does not hold in the scenario. Its builder changes the fix and runs its side
with the fix again, a further attempt of about 0.25M Claude tokens (section 9),
and the side without it keeps its runs. A fix that changed nothing goes over
most often: where the mistake shows in two runs in five, about 2 times in 3. A
sound fix that slips one run in 20 goes over in its first 5 runs about 2 times
in 100, and fails 2 or more of 15 runs about 1 time in 6, and its next attempt
can still land.

If the fix changed nothing, chance alone would give each proving count at most
once in 20 tries, by Fisher's exact test: once in 252 for 5 of 5 against none,
once in 42 for 4 of 5 against none, once in 20 for 4 of 15 against none, and
once in 25 for 6 of 15 against 1. 5 of 15 against 1 comes by chance once in 12
and 4 of 15 against 1 once in 6, so those do not prove a fix, and a fix within
the limit there lands unproved. For one scenario and one attempt, taken whole
with its look at 5 runs and its look at 15, the criteria prove a fix that
changed nothing at most 2.2 times in 100, where the mistake shows in about one
run in five, and less often for a mistake that shows more often. A lesson with
two scenarios is proved by such a fix no more often, at most 2.2 times in 100,
because it closes proved on one scenario only when the fix is within the limit
on the other too. Nothing caps the attempts, and each further attempt at a fix
that still changes nothing adds about 2 in 100, since the side without the fix
keeps its runs: at most 4 in 100 over two attempts, about 6 over three, and
about 2 more for each one after. The fix's PR gives every attempt's counts
(section 9), so a fix proved on a later attempt shows how many it took. A sound
fix that slips one run in 20 is proved 78 times in 100 where the mistake shows
in half its runs, 51 where it shows in a third and 88 where in four of five,
against 51, 38 and 69 under criteria that allowed no failure with the fix. It
lands unproved 6, 32 and 0 times in 100 and goes over the limit 16, 17 and 12
times. A fix that fails 1 of its first 5 runs goes on to 15, where it can still
be proved. These figures were computed on 2026-12-27 from the binomial counts
of every path through the criteria. tk-zlot608.20's 3 of 3 against none, its
Codex count, comes by chance once in 20, and 3 of 5 against none once in 12.
Codex takes the same counts, since a single-turn Codex run took under a minute
in both trials.

**A lesson with several scenarios.** The criteria hold on each scenario, and the
lesson's result follows from theirs:

- When the fix is over the limit on any scenario, it is not fixed, and its
  builder changes it.
- Otherwise, when one or more scenarios prove it, the lesson closes proved, and
  a scenario that left it unproved is committed beside the fix so that its
  checks run it.
- Otherwise, when the mistake shows in one or more, the fix lands unproved with
  them, and the lesson closes unproved.
- When the mistake shows in none of them, nothing closes: its builder writes
  a better scenario, or the lesson goes to you as a conversation (section 2).

A scenario in which the mistake does not show proves nothing and is left out
of the fix's PR, and every scenario's counts go in the PR.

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

**For each fix**, for each of its scenarios, in its builder's session: finding
the record, 50k to 75k tokens a lesson in tk-zlot608.20; writing the scenario,
3 to 8 minutes of an agent there; and the proofs and the runs. With 5 runs a
side, that comes to about 0.6M Claude tokens for a Claude class, and about 0.2M
Claude and 0.25M Codex tokens for a Codex class. A scenario that runs both
sides to 15 (section 8) takes about 1.7M Claude tokens for a Claude class, and
about 0.35M Claude and 0.7M Codex tokens for a Codex class, since its runs and
their gradings triple and finding the record does not.

How many scenarios run to 15 is not known before they run. In tk-zlot608.20, 2
of the 8 cases built from a recorded mistake failed too few runs without the
rule to settle at 5: tk-cnzyj8p failed 1 or 2 of 3, and tk-gz2vhjc none of 3.
In this design's trial, tk-vglpm's five went on to 15 and its other two
scenarios did not (section 7). Counting tk-vglpm's five tries as one scenario,
3 of 11 went on to 15 across the two trials, and counting each, 7 of 15. A
try after the first is the cost of a better scenario (section 2), not a
fix's. So the figures here take one scenario in three to run to 15, which
puts a Claude class's scenario at about 1M Claude tokens. 21 of the fixes filed
in November were built, so the figures take about 20 fixes a month, and take
each fix's class to be a Claude class, whose scenarios cost the most Claude
tokens. A lesson's second scenario goes to the 16 lessons in 25 whose rules
list two or more sources.

| The fixes' scenarios, Claude tokens a month | One scenario a lesson | Up to two a lesson |
|---|---|---|
| Every scenario settles at 5 runs a side | 12M | 20M |
| One scenario in three runs to 15 a side | 19M | 32M |
| Every scenario runs to 15 a side | 34M | 56M |

These count one attempt at each fix. A fix over the criteria's limit is changed
and its side with the fix runs again for each further attempt: about 0.25M
Claude tokens at 5 runs and 0.75M at 15, at about 50,000 a run with its two
gradings, the middle of the ranges measured above. The fix's PR gives every
attempt's counts. Neither trial built a fix, so neither measured how many
attempts one takes. A fix that fails 1 of its first 5 runs goes on to 15, so a
fix that slips one run in 20, against a mistake that shows in four runs in
five, goes to 15 about 4 times in 10, against about 1 in 4 for a fix that never
slips. Once it runs to 15 it goes over the limit about 1 time in 4, and about
12 times in 100 counting every such fix, including those that stop at 5
(section 8).

**A better scenario.** Each try at a better scenario runs its 15 runs without
the fix again (section 2). At the size of tk-vglpm's record that is about 1M
Claude tokens with their gradings, measured from `tk-vglpm-code`'s runs on
2026-12-27, about 55,000 tokens a run with its output, and a recorded session's
replay takes about the same. tk-vglpm took five tries, three of them at its
record's size. A lesson that comes to you as a conversation takes a sitting of
yours.

**For the checks**, the table in section 6. It assumes six scenarios in
ten on Claude classes and four on Codex, as in tk-zlot608.20's ten mistakes, the
polecat's large prompt and task for every Claude run, and one scenario in seven
confirming a failure.

**At a model change**, each scenario of the class whose lesson closed proved
also runs without its rule (section 2): 5 runs, about 0.25M Claude tokens for a
Claude class's scenario at the polecat's size, and 15 when none of the 5 fails,
about 0.75M. How many go on to 15 turns on the new model, since a scenario
goes on when the model makes its mistake in none of the 5. If one scenario in
three goes on to 15, a change of a Claude class's model takes about 6M Claude
tokens at 25 scenarios, 25M at 100 and 75M at 300, with six scenarios in ten on
Claude classes as below: about 3, 10 and 31 points of one account's week, once
for each such change. If the new model makes none of the mistakes, every
scenario goes to 15: about 11M, 45M and 135M Claude tokens, or 5, 19 and 56
points. Both count every scenario of the class as though its lesson closed
proved, so they run high where some closed unproved. The change also makes the
class's checks due at once (below).

**A scenario with tools** is left out of these figures. A run that gives its
agent a read-only copy of the repository took 0.5M to 1.5M input tokens in
tk-zlot608.20, 83 to 94% of them read from the cache, against about 41k for
tk-v32d2u's run, which has no tools. One of that trial's 8 cases built from a
recorded mistake needed one (tk-gz2vhjc).

**Share of a plan's week.** One measurement exists, from 2026-12-12 (report
tk-y9alp58): 1,717 clean `claude -p` calls, 1,645 of them on Opus 5.5, used
14.2M tokens and moved their account from 22% to 28% of its week, with the
account's other sessions running too. So a point of one account's week is at
least about 2.4M tokens, and each share here is the most its tokens take. With
one scenario in three running to 15, the fixes' scenarios take about 13 points a
month with up to two scenarios a lesson and 8 with one, and if every one runs to
15, 24 and 14. A month's checks take at most 1.5 points at 25 scenarios, 6 at
100 and 19 at 300. On Codex, tk-zlot608.20's 16.3M input tokens, most of them
from the cache, moved its account from 67% to 69%, so a month's checks at 300
scenarios take at most about 1.3 points. A model change makes its class's
scenarios due at once, which adds up to one month of that class's checks.

Together, the fixes' scenarios and the checks take about 15 points of one
Claude account's week a month at 25 scenarios and 32 at 300 with up to two
scenarios a lesson, and 10 and 27 with one scenario a lesson. If every scenario
ran to 15 a side, they would take about 25 and 42 with up to two, and 16 and 33
with one scenario a lesson.

## 10. The build

The implementation child (tk-zlot608.23) builds four units. Unit 1 comes first,
because the others use the suite.

**Unit 1: the suite.**

- `promptfoo/` at the root, from this design's trial: the pinned version, the
  configuration, the command that starts a run and the judge's command, with
  the changes section 7 lists, and the trial's scenarios for tk-v32d2u and
  tk-3znt49, and `tk-vglpm-code` for tk-vglpm (section 7). tk-vglpm's other
  four are not in the suite, and section 7 links the commit that holds them.
- One install of promptfoo that every checkout shares, keyed by the version.
- The suite's test among the repository's checks (section 7), run through the
  test runner.
- `gctk scenario check` (section 5). Its tests' fixtures are the trial's
  scenarios, each with a stand-in for its record and the public sources it
  names, as `git` and `gh` printed them. A record cannot be committed, so its
  stand-in holds the passages the scenario shares with the real record, which
  public sources hold, and invented lines in the record's own format. The check
  accepts each scenario, refuses a copy that shares an invented run of eight
  words with its stand-in, and accepts one that shares seven. For the marked
  passage, it accepts the trial's scenarios and refuses a copy of one whose
  task holds its failing proof.
- The surface rows in [gctk-architecture.md](../../docs/gctk-architecture.md).

**Unit 2: the scenario skill.**

- A new skill, `skills/scenario/SKILL.md`, for writing a scenario and proving a
  fix on it: finding the record, when a lesson earns a second scenario and how
  its directory is named, whether the task keeps the occurrence's input or is
  written anew, its neutral ask, the judge, the REFERENCE a judge that compares
  takes at the measure of the output that made the mistake, its proofs and the
  check of the committed judge on the recorded outputs on a store it deletes,
  tools, the check before the push, the runs, the command that counts them, and
  the counts line of the PR summary. It also carries a scenario in which the
  mistake does not show (section 2): the measures a better scenario compares, a
  recorded session's replay on a store of its own and deleting both, and the
  conversation's ask, with what its body gives.

**Unit 3: the checks.**

- `orders/lesson-scenarios.toml`, a 24-hour cooldown order, with `gctk
  scenarios run`, which picks the scenarios due from the store and runs what
  each one's check still owes,
  and `gctk scenarios list`, which prints each scenario's last check and the
  suite's figure. Their tests' fixtures are promptfoo exports recorded from
  real runs, such as the trial's, and from a store an eval was killed in.
- The tags each run gives its eval, the model Gas City resolves for each class,
  which each eval takes (section 6), the one store every home's run names, the
  run's observations, its repair tasks and its mail (section 6), and the runs
  without the rule at a model change, with the observation they file for the
  retirement pass when the rule's lesson closed proved (section 2). The run
  keeps no record of its own, so the build adds no warrant entry for one.

**Unit 4: the distiller.**

- In the learning-distill skill, "Pattern states" closes a lesson once its fix
  lands with its scenarios on origin/main, or on its fix's test for a fix in
  code, with the label `lesson:unproved` on a lesson whose fix landed unproved
  (section 2). A lesson whose scenario does not show the mistake stays open
  while its conversation is, and closes as the conversation rules, from the
  ruling in the lesson's notes. A closed lesson reopens when its mistake is
  raised again, by a scenario's check included (section 3). "Fixes in code" and
  the fix's description name the occurrence and the scenario skill.
- In the learning-distill skill, "Retirement questions" reads a rule check's
  observation (section 2) when it asks whether that rule is still binding.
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

## What this design does not do

- It does not fix the seven lessons the trial found still failing. Their fixes
  are tk-b6zknp7, tk-0n0ob0f, tk-fig1vfx, tk-krwtv53 and tk-pmre8a0, held for
  your placement, and the wording changes tk-x14p0d2 and tk-tayv80f.
- It does not touch the content of any lesson.
- It writes no scenario for the 75 lessons closed before 2026-12-19, which
  stay closed until their mistakes are raised again (tk-zlot608.21's
  description, item 3).
- It does not test a fix on agent classes other than the one that made the
  mistake, until a recurrence there brings that class's occurrence.
- It does not retire a rule. A rule check at a model change gives the
  retirement pass evidence, and a retirement still rides the PR you review
  (section 2).
- It does not test the opposite case, a situation in which the behavior a rule
  asks for should not happen. Anthropic's guide to agent evals asks for it:
  "Test both the cases where a behavior should occur and where it shouldn't"
  ([Demystifying evals for AI agents](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents)).
  The sitting of 2026-12-21 named it to you as left out.
