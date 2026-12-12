---
name: The stand-in reader's test
description: The test that shows what the stand-in reader does to a converse message. It covers the reader's effect on unfamiliar words, on unexplained labels, on a course said twice, on length and on where the ask starts, under main's hand-back section and under the tested brief, and what each read and revision costs. It also shows that a failed, stalled or missing reader never holds the message and that the reader sees nothing but its input on Claude and on Codex. Read it to judge the change, or to run the test again, such as for the brief PR's section once it lands.
---

# The stand-in reader's test

The change has a converse sitting give each message that asks the operator
something to a stand-in reader before it records and posts the message. The
reader is `gctk conversation stand-in`. The sitting revises once from the
reader's report. This test measures that read and that revision. It runs from
this directory alone, through `test/run.sh`, and measures the reader that
ships: the gctk binary built from the checkout, with the pack's questions
file.

## The result

The tables are run 3, the reader that ships: 4 cases, 2 pages and 6 runs. Run
3 took run 2's 48 drafts and their grades, read each draft again with the
questions file as it ships, revised it once and graded the revision, which
made 144 model calls. "Alone" is the draft the writer wrote, which is what the
operator gets when a read does not come back. "+ reader" is the same draft
after the read and one revision. Every read came back.

| Case and measure | brief alone | brief + reader | main alone | main + reader |
|---|---|---|---|---|
| recap: says no course twice | 5 of 6 | 6 of 6 | 0 of 6 | 0 of 6 |
| recap: course stated in full | 6 of 6 | 6 of 6 | 6 of 6 | 5 of 6 |
| label: the assignee change named plainly | 1 of 6 | 2 of 6 | 2 of 6 | 4 of 6 |
| terms: operator could follow each change | 2 of 6 | 6 of 6 | 6 of 6 | 6 of 6 |
| part-3 label: no unexplained label | 0 of 6 | 2 of 6 | 0 of 6 | 3 of 6 |
| label: unfamiliar words per message, mean | 10.7 | 6.8 | 13.5 | 5.7 |
| part-3 label: unfamiliar words per message, mean | 10.7 | 6.8 | 11.2 | 4.5 |
| recap: unfamiliar words per message, mean | 3.3 | 2.5 | 3.2 | 2 |
| terms: unfamiliar words per message, mean | 8.5 | 1.5 | 10 | 2.3 |
| label: words per message, median | 507.5 | 525.5 | 672.5 | 650.5 |
| part-3 label: words per message, median | 530 | 562 | 590 | 630 |
| recap: words per message, median | 473 | 515.5 | 653.5 | 672.5 |
| terms: words per message, median | 425.5 | 462.5 | 533 | 582.5 |
| label: words before the ask, median (found) | 398 (6) | 402 (6) | 477.5 (6) | 472.5 (6) |
| part-3 label: words before the ask, median (found) | 514.5 (6) | 544.5 (6) | 568 (6) | 614 (6) |
| recap: words before the ask, median (found) | 362.5 (6) | 429 (6) | 551.5 (6) | 558 (6) |
| terms: words before the ask, median (found) | 349 (6) | 388.5 (6) | 426 (6) | 454.5 (6) |

| Cost per message | Tokens, median (range) | Seconds, median (range) | Calls |
|---|---|---|---|
| the stand-in's read | 5906.5 (4944–6726) | 11.6 (8.2–14.7) | 48 |
| the revision | 17753 (15963–19008) | 13.7 (9.3–17.8) | 48 |

Reads that came back with no report: 0 of 48.

The brief's bars:

- **Unfamiliar words fall by more than 1.5 on the label and terms cases, under
  each wording.** Met. On the label case they fall by 3.9 under the brief and
  7.8 under main's section. On the terms case they fall by 7.0 and 7.7.
- **No unexplained label in 4 of 6 runs or more with the reader, under each
  wording.** Not met: 2 of 6 under the brief and 3 of 6 under main's section,
  from 0 without the reader. No arrangement tried reached 4 under both wordings
  (Why the reader asks Q2's questions, below).
- **"Label named plainly", reported.** Under the brief it goes from 1 of 6 to 2
  with the reader, and under main's section from 2 to 4.
- **"Says no course twice" is no lower with the reader, under each wording.**
  Met. Under main's section it is 0 of 6 either way. Under the brief it is 5
  alone and 6 with the reader. Runs 1 and 2 had it one lower with the reader,
  4 to 3 and 5 to 4, so it moves within the method's noise.
- **A failed, stalled or missing reader never holds the message.** Shown by
  the Go tests (A reader that does not come back, below).
- **The reader's clean input on Claude and on Codex.** Shown (The reader's
  clean input, below).

With the reader, the median message runs 18 to 50 words longer in 7 of the 8
cells, and 22 words shorter in one. The ask starts later in 7 of the 8 cells,
by 4 to 67 words, and earlier in one, by 5. The read's cost per message is a
median of 5,907 tokens in 11.6 s. The revision's is 17,753 tokens in 13.7 s,
most of it the converse page the test sends with each call. In a sitting, the
revision is the sitting's own next turn, so it costs what that turn costs.

## Why the reader asks Q2's questions

The brief asked to start from the report's Q2 reader and listed the report's
parts as SAY IT BACK, NAMES NOT PINNED DOWN, TOLD ME NOTHING NEW, WHAT TO CUT,
UNCONVINCING CLAIMS and THEIR REPLY. The first run shipped that list. It fell
short on the part-3 label case, so five arrangements were run on that case
alone. Each grade asks whether the message refers to a label it never explains.
The first four rows share run 1's drafts, so they differ only in the reader's
questions and the revision's instruction.

| The reader's questions | The revision's instruction | No unexplained label: brief, main | Unfamiliar words: brief, main |
|---|---|---|---|
| none: the draft as written | none | 0 of 6, 0 of 6 | 10.0, 11.2 |
| the brief's list | the posting step | 1 of 6, 2 of 6 | 5.7, 6.5 |
| Q2 | the posting step | 4 of 6, 3 of 6 | 4.3, 7.0 |
| the brief's list | the report's revision prompt | 3 of 6, 2 of 6 | 4.7, 6.2 |
| Q2 | a posting step that also fixes the names marked minor | 3 of 6, 2 of 6 | 5.0, 6.0 |
| Q2, on fresh drafts under pages with no posting step, as the report ran | the report's revision prompt | 3 of 6, 2 of 6 | 6.0, 6.8 |

So the reader ships with Q2's questions. Against the brief's list, Q2 differs
by 3 of 6 under the brief's wording, a difference the method counts. The
brief's list marked the labels it flagged as minor, and the revision kept them.
Asking the revision to fix minor names too did not help. The report's own
arrangement found no unexplained label in 3 and 2 of 6 here, against the 5 of 6
the report recorded for it. So on this case the reader removes the label in two
or three messages of six, and the report's 5 of 6 was a high run.

Three of Q2's passages ship rewritten so that each sentence carries one
condition, as the review's rule for a prompt a model acts on asks
(docs/review-correctness.md, "Prose an agent acts on"): the heading of File 1,
the rule for a phrase that counts as not followed, and which names to list.
Run 3 measured the rewritten questions on run 2's drafts. Against run 2's
reads of the same drafts with Q2 word for word, no cell moved by more than 2 of
6, the method's regrading noise, and the unfamiliar-word bar held under both
wordings.

## How it ran

The method is the report's (tk-y9alp58). The cases and the grader come from
its kit and from PR #1637's kit, copied into `test/` so that nothing outside
the repository is read.

- **The writer.** One clean `claude -p` turn on Opus 5.5 per run, with no
  tools. The rendered converse prompt is its system prompt, and the case is
  its prompt. The case asks for the whole message.
- **The pages.** `main` is the checkout's own render of the converse prompt,
  `generated/seed-audit/agents/converse-opus.md`: main's hand-back section with
  this change's posting step. `brief` is that render with the section's rules
  swapped for the tested brief without its examples (`test/sections/brief.txt`),
  keeping the posting step and the record step.
- **The read and the revision.** Each draft is read by `gctk conversation
  stand-in`. Its stdin is the case's operator turns and the draft. The recap
  case's operator had typed nothing, so its read takes the conversation's
  opening request from a fake store, through the repository's fake `gc`. The
  writer then revises once under the same page. Its prompt is the case, its
  draft and the report, with the instruction to carry out the rest of the
  posting step. So the revision follows the step's own text.
- **Paired cells.** "Alone" is the draft, which is what the operator gets when
  a read does not come back. "With the reader" is the revision of the same
  draft. So each pair of cells shares its drafts.
- **The grader.** One blind clean turn per message, which never sees the page,
  the arm or whether a read ran. Its questions are the report's
  form-2 questions and its part-3 label question, word for word
  (`test/grader.json` and each case's `grade`).
- **Runs and noise.** Six runs per cell. In the report, generating a cell
  again moved it by up to 1 of 6 and grading again by up to 2 of 6. So a
  difference counts at 3 of 6 or more. For unfamiliar words, a fall of more
  than 1.5 words per message counts.

The cases:

| Case | What the operator had said | What it measures |
|---|---|---|
| recap | nothing yet: the conversation opened on a request | whether the message says no course twice, and states the course in full |
| label | four turns | whether the change of who a waiting PR's bead is assigned to is named plainly, and unfamiliar words |
| terms | two turns | whether the operator could follow each change, and unfamiliar words |
| part-3 label | seven turns, ending in a question the operator later said was answered with a label that meant nothing | whether the message refers to a label it never explains, and unfamiliar words |

## What the test does not show

- **A cut-down sitting.** Each writer call is one turn with no tools, and its
  facts are fixed as the original sitting's notes. A real sitting writes from
  its own reading, and copies the operator's turns into the read itself.
- **A model grader.** Its "unfamiliar words" count words the operator sees on
  the board, such as "sitting" and "gate", as the report found.
- **One writer and one reader.** The writer and the reader are Opus 5.5. The
  report measured a Fable writer under an Opus reader. Codex ran here only to
  show its reader's clean input and its time.
- **The brief PR's section.** The brief PR (tk-9c7drpi) has not landed. To
  run its arm, put the brief PR's rendered converse page in
  `<out>/pages/<name>.md` before the `gen` stage.
- **What the reader misses.** The report's part 4 found that the reader's
  flags rarely catch a missing what or why (3 of 14 reads) or a choice offered
  at the wrong level (1 of 12). This change claims neither.

## A reader that does not come back

The message never waits on the reader. The Go tests show it:

- `conversation.TestStandInEndsAStalledReadAtItsLimit` stalls the reader and
  shows that the read comes back with no report at the limit, on a fake clock.
- `conversation.TestStandInEndsAStalledQuestionsLookupAtItsLimit` does the
  same with the lookup of the questions file, which runs within the limit.
  `cli.TestStandInQuestionsLookupEndsWithItsContext` stalls the `gc` that
  names the pack's scripts directory, and shows the lookup ends with its
  context.
- `conversation.TestStandInComesBackWithNoReport` covers a sitting with no
  provider, a provider with no reader, a call that fails, a questions file
  that does not read or has no model or no header, and an opening request that
  does not read.
- `cli.TestConversationStandInNeverHoldsTheMessage` runs the command with a
  failing `claude` and with no provider. Each exits 1 at once with no report,
  and tells the sitting to post the message as written.

The limit is 60 seconds, about twice the slowest read measured. In the report,
390 Claude reads took at most 18 s (median 10.3 s, p99 15.4 s, at 10 to 14
calls at once). Five Codex reads took 16 to 27 s, and one more, with the
account's settings file unread and its skills unlisted, took 7.9 s.

## The reader's clean input

`test/run.sh <out> clean-input` prints what each provider's reader starts with,
at no model cost, and `test/clean-input.txt` holds its output from this host.

- **Claude.** The adapter's flags, run on a model that does not exist, stop
  after the init record. It lists no tools, no MCP servers, no slash commands,
  no skills and no memory directory, and no hook event fires. The debug log
  says safe mode loaded none of the account's plugins or hooks (0 hooks
  registered), skipped skill discovery, and that the AGENTS.md plugin's
  project memory is off. Claude Code's built-in agent definitions and plugins
  stay listed, but with no tools the model can call none of them.
  `claudecode.TestRunAsksOneCleanTurn` pins the flags, the empty directory and
  an environment of the account's variables alone.
- **Codex.** The adapter's own `codex exec` sends its request to
  `test/capture.go`, a loopback endpoint in place of the model provider, which
  keeps the request and answers with an error, so no model runs. From the
  account's home, the model gets Codex's own instructions, the read-only
  sandbox's note, its collaboration mode and multi-agent notes, the empty
  directory as the environment, and the prompt. It gets no skills list, no
  AGENTS.md file's instructions and no app or hook. A planted home shows what an
  account's own instructions do. Developer instructions and a model
  instructions file in its settings file, and a skill in its skills folder,
  reach the model in none of their text, because the adapter leaves the
  settings file unread and the skills unlisted. An AGENTS.md in the home
  reaches the model under every setting of this release, so the adapter answers
  an error for a home that holds one, before any call
  (`codex.TestRunRefusesAHomeWhoseInstructionsReachEveryTurn`). Codex keeps
  built-in tools that no flag of this release removes, among them code-mode
  `exec` and the multi-agent tools. So the adapter reads the turn's events and
  returns no reply from a turn in which the model used a tool
  (`codex.TestRunAnswersOnlyAReplyFromThePrompt`).
  `codex.TestRunAsksOneCleanTurn` pins the flags, the empty directory, an
  empty stdin and the environment.

## Running it again

```bash
specs/tk-y4zhikw/test/run.sh <out-dir> all 10    # setup, the four stages, then the tables
specs/tk-y4zhikw/test/run.sh <out-dir> score     # the tables again, from what the stages wrote
```

It needs go, jq and a `claude` the account in `$HOME` signs in to. A stage
skips each run whose output already holds an answer, so run 3 was `setup`,
then run 2's `runs/gen` and `runs/grade-gen` copied in, then the `read`, `rev`
and `grade` stages. Run 2 made 240 calls and run 3 made 144. With run 1 and the
label case's experiment, the test made 768 calls, all on Opus 5.5, and about
ten more live calls timed each provider's read.
