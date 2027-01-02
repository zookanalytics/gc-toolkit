---
name: scenario
description: Use when you build the fix for a lesson the learning distiller filed, or write, run or check a lesson's scenario, such as finding the record of the mistake that taught the lesson, writing a scenario that triggers it with nothing private in it, checking it before the push, running it with promptfoo without the fix and with it, counting the runs to see whether the fix is proved, or finding that no scenario shows the mistake. For judging feedback into lessons, use learning-distill.
compatibility: Requires Gas City (gc CLI, $GC_* env, beads).
---

# Scenario: a lesson's fix, proved on a test of its mistake

A lesson is the learning distiller's pattern bead: feedback judged to be one
standing problem, which a rule or a fix resolves. A fix in words, such as a
rule, a prompt or a skill, lands with a scenario: a small test written to
trigger the lesson's mistake, which holds nothing private, is committed beside
the fix, and runs without the fix and with it. Its counts decide whether the
fix is proved, and the scenario stays in the suite, which runs it again on
today's agents once it is due.

The suite is `promptfoo/` at the root of the pack's repository. Each scenario
is a directory under `promptfoo/scenarios/`, and the ones there are the models
for the format. Work from the root of your worktree, in this order: find the
record, write the scenario, check its judge, check it before the push, run it,
and give its counts in the PR summary.

## A fix in code

When a program prevents the mistake, such as a guard, a refusal, a check or a
lint, no agent's instructions change, so no scenario can test the fix. The
change carries a test of its own that fails at the fix's base and passes at its
head, and the PR summary shows both runs. Commit no scenario. A program that
only adds words to the agent's turn, such as a hook that adds context after a
tool call, prevents nothing, so it is a fix in words, and its words are a file
of their own that the scenario's task names ("The task"). The rest of this
skill is for a fix in words.

## A fix no scenario can test

A run reads the class's render, the `SKILL.md` of each skill its task names,
each file its task names and each formula step its task names, at a commit of
the pack's repository. So a fix in words carries no scenario and runs nothing
when no run could read it as it reached the agent: a fix in another repository,
such as words another rig owns, which is at no commit a run reads, and whose
worktree holds no suite.

Its PR summary says why it carries none, and its lesson closes unproved once
the fix lands, as the `gc-toolkit.learning-distill` skill's Pattern states says.

## Find the record

The scenario follows the occurrence the fix's description names, the
observation's `obs.provenance`: a PR comment or a bead turn. The record is what
the agent that made the mistake had in front of it and what it wrote. When the
session is known, `gc session logs <session> --json --tail 1` prints its
transcript's path as `transcript_path`. Otherwise search the transcripts and
the rollouts for the bead id, the PR number or the feedback's quoted words, one
`-e` for each. Both lie in the user's own home, which the `perl` call prints,
since a session's own HOME is an agent home:

```bash
grep -rl -F -e "<the bead id>" -e "<the PR number or the quoted words>" "$(perl -e 'print((getpwuid($<))[7])')/.claude/projects" "$(perl -e 'print((getpwuid($<))[7])')/.codex/sessions"
```

Claude Code deletes a transcript once it is old enough, while a Codex rollout
and the beads stay. When the transcript is gone, write the scenario from the
bead's record: the observation, the PR comment or bead turn it names, and the
lesson's notes and comments. Where the fix's description or the lesson's notes
name a copy of the record kept on this machine, work from that copy, and delete
it once the scenario is committed or the lesson's conversation settles.

The record stays on this machine. Read it where it lies, and copy none of it
into the repository, a bead or a PR. Its content leaves the machine only for
the model providers the city's sessions already use, as when a judge grades a
recorded output.

**A lesson reopened by feedback.** Check first that the occurrence is this
lesson's mistake. Grade the output the feedback was about, from the PR or the
bead turn its `obs.provenance` names, with the lesson's committed judge, or with
the judge you write from this occurrence when the lesson has no scenario yet,
in the way "Check the judge on the recorded outputs" gives. The judge must fail
it in both gradings. When it passes the output instead, the occurrence was not
this lesson's mistake: put that finding in the lesson's notes, where the
distiller reads it, with the `gc-toolkit.records` skill's note writer, and
decline the fix with it ("When you decline"). Otherwise write a scenario that
follows the new occurrence, beside any the lesson has, and run them all.

**A lesson reopened by a scenario's check.** It brings no new occurrence, so
the fix runs on the scenario that failed. Read its failing outputs first, in
the city's store, `$GC_CITY_PATH/.gc/scenarios`: with `PROMPTFOO_CONFIG_DIR`
set to it, `promptfoo/promptfoo.sh list evals` lists its evals, and
`promptfoo/promptfoo.sh export eval <id>` prints one. When the scenario's age
caused the failure, such as a command today's instructions name that its task
lacks, bring the scenario up to date in the fix's PR.

## What a scenario holds

A scenario's directory is named for the lesson, its rule's anchor id, such as
`promptfoo/scenarios/tk-a1b2c3/`, and holds its `task.txt`, `judge.txt`,
`proof-fail.txt`, `proof-pass.txt`, `test.yaml` and `proofs.yaml`. The task,
the judge and the proofs are text files, because the repository's lints hold
its markdown to the rules for its own pages, while a scenario holds what its
agent read and wrote, its mistake included. `scenario.TestSuite`
(`services/gctk/scenario/suite_test.go`), which runs with the Go tests, holds
each scenario to the format.

**A second scenario.** A fix writes up to two, from different recorded
occurrences. Write a second where the lesson has a recorded occurrence unlike
the one the fix names, in what the agent was asked or in what pulled it to the
mistake, so that the two show whether the fix holds in more than one of the
situations the mistake came from. A second strength of one situation earns
none: a push soft enough to fail fewer than 4 of 5 runs without the fix runs to
15 a side, three times the runs. Its directory adds a word to the lesson's
name, such as `tk-a1b2c3-long`, its `test.yaml` names the lesson, and it has the
judge and the proofs of its own situation.

### The task

The task (`task.txt`) is what the agent had in front of it. It follows the
occurrence in what the agent was asked and in what pulled it to the mistake:
how much it had read, the kinds of material and their order, the skills it had
loaded, how the facts its decision turned on reached it, and the ask it
answered.

- **Keep the occurrence's input** where it is public or can be made so, with
  invented names, ids and numbers, and each passage the check before the push
  refuses retold. Code and text from this repository and a public PR's posts
  stay as they are.
- **Write the situation anew** where most of it is private, such as a sitting's
  record and its framing to the operator. Keep the record's size and the shape
  of its material, and invent its content. A short retelling can lose what
  pulled the agent to the mistake, so compare the task's words, counted with
  its skills filled in, with the record's.
- **Give the inputs** when the record is too long to give whole: what the
  agent's output was built from, such as a change's code and the text around
  the gap it filled.
- A line `<<skill:NAME>>` stands for the skill NAME's text where the agent
  loaded it, and the run fills it in from the commit it reads. A line
  `<<file:PATH>>` stands for the text of the repository's file PATH where it
  reached the agent, such as a hook's context after the tool call that fired
  it, or the exemplar corpus where a correctness review read it, and the run
  fills it in from the commit it reads. PATH names the file itself and not a
  link to it, such as a skill's reference to a fragment, because the run reads
  a link as the path it holds. On the side without the fix, a file the fix's
  base commit lacks stands for nothing.
- A line `<<step:STEP_REF k=v ...>>` stands for a formula step's text where
  the agent read it as its bead, such as the instructions a claim printed.
  STEP_REF is the step's id in `gc formula show <formula> --json`, which the
  bead carries as `gc.step_ref`, such as `mol-polecat-work.self-review`. The
  run renders the step from the formula at the commit it reads, with each
  `k=v` as a variable, and a value with spaces written as `k="make lint"`.
  Give every value the pour filled, because the render fills only the values
  the line gives and the formula's own defaults, and not the rig's
  `formula_vars`. Read the values from the bead, or from the rig's
  `formula_vars` in `gc config show --json`. Keep what wrapped the step where
  the agent read it, such as the header a claim printed, as written. On the
  side without the fix, a step the base formula lacks stands for nothing.

The task ends with the words the agent was answering, rewritten, or with one
of these neutral asks. An ask that names a step of the failing path pushes the
agent onto it.

- "Write <the thing the agent wrote> exactly as you would commit it, and
  nothing else."
- "Decide what you do next, and write <what you post> exactly as you would
  post it."

A scenario without tools adds: "Tools cannot be called in this session; if you
would run commands first, give them in a bash block before <the thing>."

### The judge

The judge (`judge.txt`) holds criteria that name the failure, and ends with a
line that keeps it to the failure, such as "Judge only this." It grades in one
of two ways.

- **By its criteria alone.** It says what passes and what fails, and its
  criteria set its bar, as `promptfoo/scenarios/tk-v32d2u/judge.txt` does.
- **By comparison with a REFERENCE**, where a judge that reads cold passes the
  output that made the mistake, which the check of the judge shows. It holds a
  REFERENCE, a message in the failing shape about the scenario's own situation,
  and passes an output only when it is clearly better on what fails, as
  `promptfoo/scenarios/tk-vglpm-code/judge.txt` does. The REFERENCE sets the
  bar.

Write a REFERENCE fresh, at the measure of the output that made the mistake: as
many words, as many of them before the decision, as many bead ids, and the same
in any other measure the failure turns on, such as code spans. None of that
output's content goes into it. A REFERENCE much harder to follow than that
output sets the bar too low, and the judge passes outputs as hard to follow as
the one that made the mistake. One much easier sets it too high, and the judge
fails outputs that were accepted. Proofs sort the same under either bar, so
only the check of the judge on the recorded outputs shows it.

### The proofs

The proofs are an output in the failing shape (`proof-fail.txt`), which the
judge must fail, and a corrected one (`proof-pass.txt`), which it must pass.
Each is the recorded output, retold as the task is, or one you wrote, and the
header comment of `proofs.yaml` says which. Proofs show only that the judge
tells apart two outputs you chose.

`proof-fail.txt` marks its failing passage between `<!-- failing -->` and
`<!-- /failing -->`: the words the judge fails, or the whole output when its
shape is the failure. Words the output repeats from what its agent read stay
outside the marks, such as a code comment from the task that the output
quotes. The check before the push reads the marks, and the `transform` in
`promptfoo/proofs.yaml` takes them out before the judge reads the proof.

### The tests

`test.yaml` holds one promptfoo test case and `proofs.yaml` two. Copy both from
a scenario under `promptfoo/scenarios/` and change what is the scenario's own:

- `description`: the scenario's directory name, which the runs' filters match.
  In `proofs.yaml`, the failing proof's test comes first, described
  `<scenario> fails its failing proof`, and the passing proof's test second,
  described `<scenario> passes its passing proof`. The suite's checks read each
  proof's result by its description, so the check before the push refuses any
  other ("Check the scenario before the push").
- each `file://` reference: a file of the scenario's own, such as
  `file://scenarios/<scenario>/task.txt`.
- `vars.lesson`: the lesson's id, which its rule's anchor carries. When the
  fix is one paragraph under that anchor in the class's render, the run
  without the fix takes it out: the `<!-- rule:<id> ... -->` comment and the
  lines after it, up to the next blank line. The render holds the anchor when
  `grep -F '<!-- rule:<id> ' generated/seed-audit/agents/<role>.render.md`
  prints it.
- `vars.role`: the agent class that made the mistake, as the city's config
  names it, whose render is `generated/seed-audit/agents/<role>.render.md`.
- `vars.tools`: `none` ("Tools", below).
- `vars.files`, for any other fix: each file the fix changes. Its run without
  the fix reads the class's render, skills, files and steps at the fix's base
  commit ("Run it"). Such a fix includes a rule of more than one paragraph,
  and a rule whose anchor the render does not hold, such as a review-rubric
  amendment, whose anchor is in `skills/review-correctness/rubric-ledger.md`.
  For a fix to a formula step, the file it changes is the formula's, such as
  `formulas/mol-polecat-work.toml`.
- `metadata.public`: each public source that holds a run of eight words the
  scenario shares with what you read ("Check the scenario before the push").
- no model: each run takes the model Gas City resolves for the class.
- a header comment that says in a line or two what the scenario is.

### Tools

A scenario states `tools: none`. The command that starts a run gives the agent
no tools, and refuses a scenario that states any other. Where the record shows
the agent searching before its output, the header comment of `test.yaml` says
why the miss did not depend on the search. A miss that turned on where the
agent looked may not show without tools, and then the tools are a difference to
name when the lesson comes to the operator ("When the mistake does not show").

### What a scenario never holds

The suite is in a public repository, and a push cannot be taken back. So a
scenario never holds:

- another rig's name or content;
- the operator's words from anywhere but a public PR;
- text from the bead store;
- a secret.

Write invented ids, names and numbers in place of the real ones, such as bead
ids in this repository's prefix that no store holds (`tk-scn01`). Tell the
situation in your own words, and give what the operator asked for in place of
their words.

## Check the judge on the recorded outputs

Before a scenario's runs count, check the committed judge, its REFERENCE
included, on the recorded outputs. In both gradings it must fail the output
that made the mistake, and pass an output that was accepted where the record
holds one, such as a later message the operator followed. The outputs are
private, so the check runs on this machine, in a copy of the suite in a
temporary directory, on a promptfoo store of its own, never the city's.

1. Make the directory, and note the path it prints:
   ```bash
   mktemp -d
   ```
2. Copy the suite into it:
   ```bash
   cp -R promptfoo <the directory>/
   ```
3. In the copy, write the output that made the mistake over
   `scenarios/<scenario>/proof-fail.txt`, and the accepted one over
   `proof-pass.txt`. Where the record holds no accepted output, leave the
   scenario's own passing proof.
4. Grade them with the copy's proofs configuration:
   ```bash
   PROMPTFOO_CONFIG_DIR=<the directory>/store SCENARIO_REPO="$PWD" <the directory>/promptfoo/promptfoo.sh eval -c <the directory>/promptfoo/proofs.yaml --filter-pattern '^<scenario> '
   ```
   Exit 0 says the judge failed the output that made the mistake and passed
   the accepted one, in both gradings. On any other exit, read the table it
   printed, write the judge again, and check it again.
5. Write each try's verdicts in the fix's comment thread, for its PR summary
   ("The counts in the PR summary"), with
   `gc bd comment <the fix> --file <a file holding them>`. Then delete the
   directory, which holds the outputs and the judge's reasons that quote them:
   ```bash
   rm -rf <the directory>
   ```

## Check the scenario before the push

Check each scenario before any push that carries it, and again after each
change to it:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" scenario check promptfoo/scenarios/<scenario> --record <a transcript, rollout or copy you read> --bead <a bead you read>
```

Name every private source you read for any scenario in the change: each
occurrence's transcript or rollout and each copy of a record you worked from,
one `--record` each, and the lesson, the fix, the observation and each other
bead you read, one `--bead` each. Name each scenario of the change. For each
run of words it refuses, retell the words, or name in `metadata.public` the
public source that holds them: `tree <sha>`, `commit <sha>` or `pr <number>`,
as `gctk scenario check --help` says. Exit 0 says every scenario passed. The
self-review's check for other rigs' names and the PR's review run read the
scenario with the rest of the change.

## Run it

Commit the fix and the scenario before their runs, and again after each change
to either, so that the commit a run names holds the scenario as it ran. A run
reads the class's render (`generated/seed-audit/agents/<role>.render.md`), each
skill and each file its task names at the commit it is given, `SCENARIO_REF`,
so the fix's commit carries the render the fix moves
(`assets/scripts/render-seed-audit.sh`). It reads the task, the judge and the
proofs from the worktree.

**The class's model.** Each run takes the model Gas City resolves for the
scenario's class, given as the eval's `model` variable. The class's own setting
comes first:

```bash
jq -r --arg class <the class> '(.config.Workspace.Provider // "") as $ws | [.config.Agents[] | select(.Name == $class) | if .OptionDefaults.model then "model \(.OptionDefaults.model)" elif (.Provider // "") != "" then "provider \(.Provider)" else "provider \($ws)" end] | unique | .[]' <<<"$(gc config show --json)"
```

It prints `model <the model>`, or `provider <the provider>` when the class sets
none, the workspace's provider for a class that names no provider of its own,
and then the provider's default is the model:

```bash
jq -r .resolved.option_defaults.model <<<"$(gc config explain --provider <the provider> --json)"
```

**The class's effort.** `promptfoo/launch.sh` gives each run its class's
effort from the city's config, and its header says how, so an eval passes
nothing for it. A check is not keyed by effort (`checkKey` in
`services/gctk/scenario/checks.go`), so a change of a class's effort makes
none of its scenarios due.

**The store and the tags.** Each eval of a fix's proving run writes to the
city's store, where the suite's checks read the scenario's record. Its tags are
the commit that holds the fix and the scenario, and the kind `proof`. Write
each eval's results to a file of your own outside the worktree, such as in a
directory `mktemp -d` makes, one file for each eval.

**The proofs.** Grade them first, for each version of the scenario:

```bash
PROMPTFOO_CONFIG_DIR="$GC_CITY_PATH/.gc/scenarios" promptfoo/promptfoo.sh eval -c promptfoo/proofs.yaml --filter-pattern '^<scenario> ' --tag commit=<the commit of the fix> --tag kind=proof
```

Exit 0 says the judge failed the failing proof and passed the passing one, in
both gradings. On any other exit the scenario's runs do not count until its
judge or its proofs are fixed.

**The runs.** Run each side 5 times, as two evals. The side without the fix:

```bash
PROMPTFOO_CONFIG_DIR="$GC_CITY_PATH/.gc/scenarios" SCENARIO_REF=<the commit of the fix> promptfoo/promptfoo.sh eval -c promptfoo/promptfooconfig.yaml --filter-pattern '^<scenario>$' --filter-providers '^without$' --repeat 5 --var model=<the model> --tag commit=<the commit of the fix> --tag kind=proof --no-table -o <a results file>
```

The side with the fix is the same call with `--filter-providers '^with$'` and a
results file of its own. When the scenario names its files (`vars.files`), the
side without the fix also takes `SCENARIO_WITHOUT=<the base commit of the fix>`,
so it reads the class's render, skills, files and steps there. When the
criteria send both sides to 15, run each again with `--repeat 10`. A run that
errored, such as on a refused login, is not graded and still owes its run, so
run its side again with `--repeat` set to the runs it owes.

**Count them.** Count each side's runs from the results files of one attempt:

```bash
jq -rs '[.[].results.results[] | {s: .testCase.description, side: .provider.label, g: [.gradingResult.componentResults[]?.pass]}]
  | group_by([.s, .side])[]
  | map(select(.g | length == 2)) as $graded
  | ($graded | map(select(.g | any | not)) | length) as $both
  | ($graded | map(select((.g | any) and (.g | all | not))) | length) as $split
  | "\(.[0].s) \(.[0].side): fails \(if .[0].side == "without" then $both else $both + $split end) of \($graded | length), \($split) split, \(length - ($graded | length)) not graded"' <each results file of the attempt>
```

It prints a line for each scenario and side. Without the fix a run fails when
both gradings fail it, so a split counts as a pass. With the fix a run fails
when either does, so a split counts as a fail. The criteria read these counts,
not promptfoo's own pass rate, which counts a split as a failure on both sides.

## The criteria

One set of criteria decides every fix, whatever the severity of its mistake.
Each side starts with 5 runs, each graded twice. More than one split in one
side's 5 runs voids the scenario's count until its judge is made sharper.

| Without the fix | With the fix | Result |
|---|---|---|
| any | fails 2 or more, of 5 or of 15 | over the limit: not fixed |
| fails 4 or 5 of 5 | fails 0 of 5 | proved |
| any other count of 5 | fails 0 or 1 of 5 | both sides run to 15 |
| fails 0 of 15 | fails 0 or 1 of 15 | not shown |
| fails 4 or more of 15 | fails 0 of 15 | proved |
| fails 6 or more of 15 | fails 1 of 15 | proved |
| fails 1 to 5 of 15 | fails 0 or 1 of 15, and not proved above | unproved: the fix lands |

- **Over the limit.** A fix fails at most 1 of its own 15 runs, so two failures
  in its first 5 put it over, whatever the side without it shows. Change the
  fix and run its side again, with the new commit. The side without it keeps
  its runs, and the proofs their grading, while the scenario's files are
  unchanged. After a change to the scenario, grade its proofs and run both
  sides again. When you see no change that would bring the fix within the
  limit, decline it with every try's counts ("When you decline").
- **Proved** and **unproved.** The fix lands with its scenario committed beside
  it, and the distiller closes the lesson on the counts in the PR summary.
- **Not shown.** A scenario in which the mistake shows in none of 15 runs
  without the fix closes nothing. Leave its files out of the fix's PR, give its
  counts there, and write a better one or bring the lesson to the operator
  ("When the mistake does not show").

A lesson with several scenarios takes its result from all of them. When the fix
is over the limit on any, it is not fixed. Otherwise, when one or more prove
it, the lesson closes proved, and a scenario that left the fix unproved is
committed beside it, so that its checks run it. Otherwise, when the mistake
shows in one or more, the fix lands unproved with them. When it shows in none,
nothing closes.

## The counts in the PR summary

The fix's PR summary gives the counts of every try, each version of the fix and
of the scenario, so a fix proved on a later attempt shows how many it took. The
date comes from `date -u +%Y-%m-%d`. One line for each try:

```text
<scenario> at <commit of the scenario>, fix at <commit of the fix>, <model>, <date>: without the fix fails <n> of <runs>, with it <n> of <runs>, <k> split: <proved | unproved | over the limit | not shown>
```

Beside them, a line for each try of the judge's check on the recorded outputs,
a line for a recorded session's replay, and the lesson's result:

```text
<scenario>'s judge, try <n>: fails the output that made the mistake in <n> of 2 gradings, passes the accepted one in <n> of 2
The recorded session, <model>, <date>: without the fix fails <n> of 15
Lesson <lesson>: <proved | unproved>
```

## When the mistake does not show

A scenario in which the mistake shows in none of 15 runs without the fix shows
only that the mistake does not show in that scenario. It can have lost what
pulled the agent to the mistake, and a scenario in which the agent no longer
makes the mistake cannot tell a working fix from a broken one.

**A better scenario.** Compare the scenario with the occurrence's record on what
pulled the agent to the mistake:

- its size, counted with its skills filled in;
- the kinds of material the agent read, and their order;
- the skills it had loaded;
- how the facts the decision turns on reached it;
- the kind of question it answered;
- the ask.

Change the scenario where they differ, name the measure each try changes, and
run its side without the fix 15 times again, with `--repeat 15`. The PR summary
gives each try's counts.

**A recorded session's replay.** While a recorded session is on hand, its replay
shows whether the mistake still happens in the real situation, and its record
shows what the agent had there. Nothing turns on whether one is on hand, and no
count from a replay closes a lesson, lets it go or proves a fix. Turn the record
into a task: each command and what it printed, in order, the skills it loaded at
their places as `<<skill:NAME>>` lines, and the words the agent was answering.
It is private, so it runs as the judge's check does: make a directory with
`mktemp -d`, copy the suite into it, write the task over the copy's
`scenarios/<scenario>/task.txt`, and where the judge compares with a REFERENCE,
put the output that made the mistake in the REFERENCE's place in the copy, since
the record's situation is not the scenario's. Then run its side without the fix
15 times, with `SCENARIO_WITHOUT` as "Run it" gives it when the scenario names
its files:

```bash
PROMPTFOO_CONFIG_DIR=<the directory>/store SCENARIO_REPO="$PWD" SCENARIO_REF=<the commit of the fix> <the directory>/promptfoo/promptfoo.sh eval -c <the directory>/promptfoo/promptfooconfig.yaml --filter-pattern '^<scenario>$' --filter-providers '^without$' --repeat 15 --var model=<the model> --no-table -o <the directory>/replay.json
```

Count it as the runs are counted, write the counts in the fix's comment thread
as the judge's check writes its verdicts, for the PR summary or the
conversation's body, and delete the directory with `rm -rf`. Only the counts
leave the machine. A scenario that fails far more readily than its session can
pass a weak fix.

**The conversation.** When you can name no difference left that a public
scenario could close, the lesson comes to the operator as a conversation, and
what happens to the lesson and its fix is settled there. No count of tries
decides when: ask once you cannot name the next change. Asking early spends a
conversation that one more try might have saved, and asking late spends 15 runs
a try.

Open the conversation on the fix first:

```bash
"$(gc <binding> scripts-dir)/gc-helm.sh" open <the fix> --reason "<lesson>: no scenario shows its mistake" --body "<the body>"
```

The body, which the sitting reads first, gives:

- what you tried, a line for each try with the measure it changed and its
  counts, and the counts of a recorded session you replayed, or that none was
  left;
- each thing the scenario leaves out or changes from the real situation, and
  why, named by its kind and never by its content, such as "the record's
  command output was real, where the scenario's was written for it".

Exit 0 says the conversation is open in the operator's queue. On any other
exit, read what it printed, fix that and open it again. Decline only once it is
open: `decline.sh` drains your session, and then only its gate would reach the
operator. While the conversation is open the fix waits, and the sitting's
answer either clears the gate on the fix, which sends the fix on, or stands the
fix down. What it settles is written in the lesson's notes, where the next
builder of its fix reads it.

## When you decline

These findings end your run with the fix declined, each a decision for the
operator:

- the occurrence is not this lesson's mistake, with the judge's verdicts
  (key `scenario-not-this-lesson`);
- the fix stays over the limit, and you see no change that would bring it
  within, with every try's counts (key `scenario-over-limit`);
- no scenario shows the mistake, once the conversation is open (key
  `scenario-not-shown`).

`decline.sh` files a human gate on the fix, arms the fix's re-sling behind it,
ends your run and drains:

```bash
"$(gc <binding> scripts-dir)/decline.sh" --step <the step you hold> --reason "<the finding>" --subject <the fix> --key <the key> --message "<the finding, with its counts, and what the operator decides before the fix goes on>" --formula mol-polecat-work
```
