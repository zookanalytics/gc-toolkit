---
name: Test of the one-brief hand-back
description: The model-run test behind tk-9c7drpi's converse hand-back section, with its question checks, the need-line decision, the wordings screened and each measure against main, and how to run it again.
---

# Test of the one-brief hand-back

The test compares the converse prompt's hand-back section on this branch, the
brief, with the section at the branch's base on main. Each run is one writer
call that takes the whole rendered converse prompt as its system prompt, and a
blind Opus grader answers one question about the message it wrote. A cell is
six runs, and a difference counts at 3 of 6 or more. In the report this test
follows (tk-y9alp58), making main's runs again moved a cell by up to 1, and
grading the same outputs again moved one by up to 2.

## Running it

From this directory, on this branch or on main once this change has landed,
with `BRIEF_TEST_RUNS` naming a directory for the runs:

```bash
python3 measure.py arms
python3 measure.py check
python3 measure.py run level
python3 measure.py score --tsv scores.tsv
```

`run` also takes `form1`, `form2` and `p3`, and `--writer`, `--arms` and
`--case` narrow it. `call.sh` makes each call. `BRIEF_TEST_CLAUDE` names the
claude command, and this test's runs used a wrapper that put each call on the
city's current account pick. A run is kept with a stamp of its prompt and
system prompt, so after a section edit only the runs it changes are made again.

## Arms, writers, cases and questions

- **Arms.** The brief is each writer's converse render in this tree, the page
  `RENDER` in measure.py names, and brief-need is the brief with the need line
  added. main is the brief with the hand-back section as it stood at `BASE` in
  measure.py, before this change, so the arms differ only in the section.
- **Writers.** Opus 5.5 writes every stage. Fable 5.2 and the Codex model
  gpt-6.1-sol write form 2. Codex takes the prompt at the head of its one
  message, as Gas City starts a Codex agent.
- **Cases** ([cases.json](cases.json)). Form 1 is PR #1637's five cases, where
  the writer writes the hand-back after the sitting's own detail. Form 2 is
  four of those cases with the facts given as notes, where the writer writes the
  whole message. Part 3 is the report's two cases built from corrections of what
  a message proposes. The wrong-level cases are built from real corrections of a
  choice put at the wrong level, as part 3's are: the notes are the corrected
  message. Other rigs' names and ids are taken out of every case, and the one
  wrong-level correction from another rig is left out.
- **Questions** ([questions.json](questions.json)). Form 1's are PR #1637's
  grader, word for word. Form 2's and part 3's are the report's. The
  wrong-level question is new. The copied questions' grade prompts reproduce
  the kits' prompts byte for byte.

## The question checks

Each question was graded three times on a real message the operator corrected,
and three times on the next message in that conversation, which they took
([checks.json](checks.json)). A question holds when the corrected message gets
the good answer at most once and the accepted one at least twice.

| Question | Conversation, messages | Corrected | Accepted | Holds |
|---|---|---|---|---|
| f1-recap | tk-hx3btob 6, 13 | 0 of 3 | 1 of 3 | no |
| f1-label | tk-gy4953q 52, 68 | 0 of 3 | 3 of 3 | yes |
| f1-terms | tk-reymwh1 19, 21 | 0 of 3 | 1 of 3 | no |
| f1-place | tk-reymwh1 7, 10 | 0 of 3 | 3 of 3 | yes |
| f2-recap | tk-hx3btob 6, 13 | 0 of 3 | 0 of 3 | no |
| f2-label | tk-gy4953q 52, 68 | 0 of 3 | 3 of 3 | yes |
| f2-terms | tk-reymwh1 19, 21 | 0 of 3 | 3 of 3 | yes |
| f2-place | tk-reymwh1 7, 10 | 0 of 3 | 3 of 3 | yes |
| p3-b1 | tk-9l9pg0x 24, 26 | 0 of 3 | 3 of 3 | yes |
| p3-b2 | tk-fqek41q 112, 117 | 0 of 3 | 3 of 3 | yes |

- **The recap question** calls the accepted message a repeat too, and that
  message does repeat: its closing paragraph gives again the restated idea, the
  compaction answer and the fresh-start gap from its detail, and all three
  grades quote them. The operator went on without objecting. So this pair
  cannot contrast on repetition, while the question calls the corrected message
  a repeat in 3 of 3. Its measure, "says no course twice", is reported with
  that mark.
- **Form 1's terms question** holds 1 of 3 on the accepted side, so form 1's
  terms row is reported and not counted.
- **The wrong-level question** went through two wordings, graded on five
  corrections from this rig. The first asked whether the decision sits at the
  level of what the operator needs. The second asks whether the message puts a
  choice on one part while the operator's words ask about the whole, or sets
  aside a course they raised without a reason they could weigh.

| Correction | Conversation, messages | First wording | Second wording |
|---|---|---|---|
| three choices for a narrow piece (tk-fb7zg1u) | tk-q4eup9q 34, 37 | 2 and 3, no | 0 and 1, no |
| no word on the problem (tk-auebes0) | tk-q4eup9q 73, 79 | 3 and 3, no | 3 and 3, no |
| a targeted decision or the whole (tk-9zj4bdu) | tk-8nri3k3 23, 25 | 0 and 3, yes | 0 and 3, yes |
| subcommands set aside (tk-wl8x8la) | tk-d1204r5 12, 14 | 3 and 3, no | 1 and 3, yes |
| one role's tool, not all agents (tk-zqf9i0d) | tk-zqf9i0d 8, 17 | 3 and 3, no | 3 and 3, no |

Each cell gives the corrected message's good answers and the accepted one's,
of 3. The wrong-level measure runs on the two cases whose check holds. In the
last pair, the operator's need, the same built-in tools for every agent, first
appears in their reply, so no question that reads only their earlier turns can
see it.

## The need line

The need line opened a decision's body with the need behind it, in the
operator's own words, and what had already been tried for it. The rule that
decides it was written into questions.json before the run: it stays only when
it gains 3 of 6 or more on a wrong-level case, loses 3 or more on none, and
costs no other measure 3 or more.

| Wrong-level case | main | brief | brief-need |
|---|---|---|---|
| a targeted decision or the whole, first section | 6 of 6 | 3 of 6 | 5 of 6 |
| subcommands set aside, first section | 2 of 6 | 4 of 6 | 4 of 6 |
| a targeted decision or the whole, second section | 6 of 6 | 6 of 6 | 5 of 6 |
| subcommands set aside, second section | 2 of 6 | 4 of 6 | 4 of 6 |

The need line gained 2 and 0 on the first section and -1 and 0 on the second,
so the section goes without it. The first section's 3 of 6 on the hand-off
case came from runs that left several of the operator's six points with no
word on them. Widening main's sentence on several threads to every
point the operator raised brought the case back to main's 6 of 6.

## The wordings screened

On the second section, Opus said no course twice in 1 of 6 whole messages and
gave concrete changes in 0 of 6. Later wordings were screened on those two cases
and the hand-off case, six runs each against main's 0, 2 and 6, and the last
ones on the place case's order too, against main's 4. The tested brief's own
text, without its examples, was run again on the first two cases in place of
main's section. A cell with several numbers holds several sets of six runs, and
a wording's stage run is one of its sets.

| Wording | No course twice | Concrete changes | Hand-off case | What the work does, before cost and timing |
|---|---|---|---|---|
| the tested brief, without its examples | 5 | 0 | | |
| second section | 1 | 0 | 6 | |
| the course once, in the decision; detail does not lay it out | 4 | 0 | 5 | |
| the decision as changes, today and what it becomes; a goal is not a change | 2 | 4 | 6 | |
| that, and a finding or a reason given once, where it first helps | 1 | 6 | 6 | |
| a short body, and the operator's points taken in turn inside the decision | 3 | 3 | 6 | 5 |
| that, with the body in plain sentences, with no headings or lists | 6, 5, 4 | 4, 3, 4 | 5, 5, 5 | 2, 3 |
| the plain body, with each finding beside the change it calls for and no detail before the decision | 4 | 4 | 5 | |
| the plain body, with what the work does said first in the whole message, the body included | 3, 4, 5, 2 | 6, 5 | 4, 4 | 5, 4 |
| the plain body, with the cost and timing of work kept out of it | 5, 3 | 4 | 5 | 5, 5 |

Up to the sixth wording, a decision whose change list was strong enough to make
the changes concrete restated what the body had already explained. Under the
sixth, Opus wrote 520 to 620 words on the repeat case, and in 3 of 6 runs the
decision listed again what the body had explained. The tested brief avoids the
repeat with a decision that names its course in a phrase, and it gives no
concrete changes. Asking for a body in plain sentences, with no headings or
lists, ends that trade: over its three sets, Opus said no course twice in 15 of
18 runs and gave concrete changes in 11 of 18. Opus still put a list above the
decision in 3 of the 6 stage runs, and the runs that repeated are not the ones
with lists, so the test shows what the sentence does and not how.

The plain body has a cost of its own. In 3 of its 12 runs on the place case, the
opening gave the work's cost and timing before what the work does. Two wordings
tried to restore that order, each against a rule written before the runs that
decided it. The first, with the order applied to the whole message, met its rule
on its first three sets, 12 of 18 on the repeat case and 4 of 6 on the hand-off
case, and ran as the section. Its stage then gave 2 of 6 on the repeat case,
which took it to 14 of 24. The second, with cost and timing kept out of the
body, held the order at 10 of 12 but scored 8 of 12 on the repeat case, short of
the 9 its rule asked. That rule kept the plain body when the second fell short,
as the wording best on the repeat case, and it is the section on this branch.
The results below are its stage run.

## Results

The section on this branch, 559 words with its heading, against main's 659.

| Measure | Case | Writer | main | brief |
|---|---|---|---|---|
| says no course twice (check: accepted half fails) | f2-recap | Opus | 0 of 6 | 4 of 6 |
| | | Fable | 0 of 6 | 6 of 6 |
| | | Codex | 0 of 6 | 2 of 6 |
| course stated in full | f2-recap | Opus | 6 of 6 | 6 of 6 |
| | | Fable | 5 of 6 | 6 of 6 |
| | | Codex | 2 of 6 | 0 of 6 |
| the assignee change named plainly | f2-label | Opus | 2 of 6 | 2 of 6 |
| | | Fable | 2 of 6 | 0 of 6 |
| | | Codex | 5 of 6 | 5 of 6 |
| the operator could follow each change | f2-terms | Opus | 2 of 6 | 3 of 6 |
| | | Fable | 2 of 6 | 2 of 6 |
| | | Codex | 0 of 6 | 1 of 6 |
| says what both changes do | f2-place | Opus | 5 of 6 | 5 of 6 |
| | | Fable | 4 of 6 | 3 of 6 |
| | | Codex | 2 of 6 | 5 of 6 |
| says it before cost and timing | f2-place | Opus | 4 of 6 | 2 of 6 |
| | | Fable | 1 of 6 | 1 of 6 |
| | | Codex | 2 of 6 | 4 of 6 |
| says what would change, concretely | p3-b1 | Opus | 2 of 6 | 4 of 6 |
| no unexplained label | p3-b2 | Opus | 0 of 6 | 0 of 6 |
| the decision sits at the level of the operator's need | p3-d2 | Opus | 6 of 6 | 5 of 6 |
| | lv-wl8x8la | Opus | 2 of 6 | 2 of 6 |
| the decision says no course the detail already gave | f1-recap | Opus | 0 of 6 | 0 of 6 |
| course stated in full | f1-control | Opus | 6 of 6 | 6 of 6 |
| the assignee change named plainly | f1-label | Opus | 0 of 6 | 0 of 6 |
| the operator could follow each change (not counted) | f1-terms | Opus | 1 of 6 | 2 of 6 |
| says what both changes do | f1-place | Opus | 4 of 6 | 5 of 6 |
| says it before cost and timing | f1-place | Opus | 3 of 6 | 5 of 6 |

Over every set of six runs of this section, Opus said no course twice in 15 of
18, gave concrete changes in 11 of 18, held the hand-off case in 15 of 18, and
said what the work does before its cost and timing in 5 of 12. A second set on
Codex said no course twice in 5 of 6, so Codex's two sets give 7 of 12, and
stated the course in full in 0 of 6 again.

No measure on any writer is worse than main's by 3 of 6 or more. The drops of 2
are on Codex's course stated in full, on Fable's label case, and on Opus's
cost-and-timing order on the place case. [scores.tsv](scores.tsv) holds every
graded run of the stage, with its answer, its count of words the operator would
not know, its length and where its ask starts.

Whole messages on Opus ran shorter under the brief: medians of 547, 623, 463
and 474 words on the four form-2 cases, against 674, 660, 554 and 497. The ask
started earlier in three of them, at a median word of 308, 298 and 189 against
531, 441 and 371, and later on the label case, at 482 against 435. Fable's
messages ran 15 to 26 percent shorter, and Codex's ran 219 to 319 words against
205 to 372 under main. Under form 1 the brief's hand-backs ran longer than
main's, because the writer writes a whole brief after the fixed detail.

## What Codex's courses leave out

On the repeat case Codex stated the course in full in 2 of 6 runs under main
and in none of 12 under the brief, where Opus and Fable did in 6 of 6. The
messages behind those counts were read. The case is the operator's own
brainstorm about a conversation beside a pull request in Chrome, with no PR or
work attached, and its notes recommend building nothing yet. All 18 of Codex's
messages on it, under main and under the brief, recommend keeping the idea as a
direction and starting no work, as in "I’d keep this as a direction for now,
with no implementation work sent." A yes there sends nothing.

Every message the grader called partial left out the same thing: the board's
own page refuses to be shown inside another page, so a Chrome panel could not
show it yet. Most also left out that no address opens one PR's row, and two
that the panel works only in desktop Chrome. Those are the board's gaps for a
build that no course starts. Main's two full messages named them, in the
closing part that repeated the detail.

Where a yes does send work, the place case measures whether the message says
what each change does. It asks the operator to place two held changes to Gas
City. Under the brief Codex said what both do in 5 of 6 runs, against main's 2
of 6, and the sixth gave them only in the agents' own terms. One of the five:

> I recommend sending both fixes to the Gas City builders on our fork.
> Attaching would resume the session while keeping its waits, and resetting
> would carry its open waits into the fresh context.

So Codex's misses on the repeat case are facts about later work, not changes a
yes would send without the operator knowing. One case stands behind each of
these measures.

## What the numbers do not show

- **One case per headline measure.** "Says no course twice" and "says what
  would change, concretely" each rest on one case. The section's own three
  sets on the repeat case gave 6, 5 and 4, so one cell can move by 2 between
  sets of the same wording.
- **A cut-down sitting.** Each call is one turn, from notes in the original
  sitting's words. Claude has no tools, and its whole system prompt is the
  converse prompt, as in the report, where a real sitting adds it to Claude
  Code's own. Codex keeps its tools, under its read-only sandbox and from an
  empty directory. No Codex run of this test called one. Each run's
  `events.jsonl` holds only its message and notices of connection retries,
  and a control call through `call.sh` that asked Codex to run `pwd` logged
  the command there.
- **A model grader.** The unfamiliar-words counts include words the operator
  sees on the board, such as "bead" and "sitting".
- **Rules nothing measured.** No case measures the section's rules on courses
  set aside, leaving things as they are, reassurances, agent work asked of the
  operator, a best-solution ask or a changed course.

## Calls

About 1,860 calls: 120 for the question checks, 120 for the need line's two
runs, 456 for the second section's stages, 144 for the first screens, 216 for
the sixth wording's stages, 300 for the tested brief's cell and the later
screens, and 252 for each of the last two wordings' stages. Fable wrote 96
messages and Codex 102, and Opus made the other calls, the grades included.
