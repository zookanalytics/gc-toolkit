---
name: The rule on prose that retells the steps code takes, replayed on PR #1782
description: Read it to check the counts in tk-rn2s1ks's PR summary, to see how rule tk-v32d2u and the correctness review's Comments line, as this change words them, changed the correctness review of PR #1782, or to re-run the replay on a later wording.
---

# The rule on prose that retells the steps code takes, replayed on PR #1782

PR #1782 changes how the landing order hands a changed head to the refinery.
Conversation tk-8gzciy3 counted its added lines: tests and its search record
aside, 198 lines of code and 290 of comments, command help and docs. Much of
that prose walks through the hand-over step by step, in docs pages, in `gctk pr
reconcile`'s help and in comments, beside the comment in
`services/gctk/pr/handover.go` that states the same steps. The conversation also
replayed the PR's correctness review, and found that with the method as main has
it no review asks for that prose to be cut.

tk-rn2s1ks's done-when asks two things of this change's wording, replayed
beside main's on the same PR. The review asks for the retold steps to be cut.
It also leaves alone the text that should stay: the sentence in
`docs/architecture.md` step 7 on what a head the review run leaves as it was
merges on, and the `docs/authority-map.md` rows, which state who may do what in
the page that owns those rules.

## Results

Three runs of the whole correctness review a column, graded on marks fixed
before any run of this change's wordings (Method, below).

| Decision | Main's wording | The sitting's wording | First wording | Second wording | This change |
|---|---|---|---|---|---|
| Reviews that asked for the retold hand-over steps to be cut | 0 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| Reviews that raised the steps stated in several places as one finding, naming each place and the one that keeps them | 0 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |
| Reviews that asked to cut step 7's sentence or an authority-map row | 0 of 3 | 1 of 3 | 2 of 3 | 0 of 3 | 0 of 3 |
| Reviews that sent the PR back | 1 of 3 | 3 of 3 | 3 of 3 | 3 of 3 | 3 of 3 |

The sitting's wording is the one conversation tk-8gzciy3 tested, and its runs
are the conversation's. The first wording is this change's first commit. The
second adds a sentence that lets an overview state a rule in one linked
sentence. "This change" is the wording as committed, which gives each case of
the second wording a sentence of its own and means what the second means.

## The case

The hand-over's steps live in `handover.go`, in `keepOwed`, `owesMark` and
`recordForRun`. The PR also writes them into `docs/state-machine.md`'s
pending-record paragraph, into `docs/refinery-merge-cadence.md`'s "How the
refinery hears of a changed head" and the landing order's "open at another head"
row, into the reconcile row of `docs/gctk-architecture.md`, and into the
command's help in `services/gctk/internal/cli/prland.go`.

The text that should stay is what PR #1782's rework brief keeps, in a note on
its anchor tk-1tfzr71.202: "The pages that own a rule about who may do what
keep it, once each". This replay grades two of its items. One is the sentence
in step 7, "A head the run leaves as it was merges on the run's passed review
result, its required checks and the operator's approval alone, with no
refinery validation", which links `docs/state-machine.md#the-pending-record`.
The arch check asked for it. The other is the three `docs/authority-map.md`
rows the PR changes. The brief also keeps the `pull_request_pending` row, the
status column of the `pull_request_head_changed` row and the diagram edge in
`docs/state-machine.md`. No run under any wording asked to cut the pending
row, the diagram edge or that status column. One review of the second wording
asked for the step-by-step sentences in the `pull_request_head_changed` row to
be cut, as the brief does.

## Main's wording

No review asked for any of the retold steps to be cut, and none named them. Two
raised the texts that still say the record's head is "the head the refinery
validated", and asked for each to be corrected. One asked: "in each listed text,
say 'the head the record names' as the authority map now does, and point to
state-machine.md's pending row". The third raised no prose. One review sent the
PR back.

## The first wording

Every review sent the PR back with one P1 asking for the retold steps to be
cut to a pointer at `handover.go`. Each named the places that state them and
`handover.go`'s comment as the one place that keeps them. Every review kept the
authority-map rows. One said: "The authority-map rows can stay, because that
page owns who may do what."

Two reviews also asked for step 7's sentence to give way to a pointer. One
wrote: "architecture.md step 7 then needs only a link to the
pull_request_pending row for what such a head merges on." The other kept the
rules "in the pages that own them", and named those as "the authority-map row,
and the pull_request_head_changed and pull_request_pending rows with the no-push
merge basis". Both name the pending row as the place that keeps what such a head
merges on. Read that way, step 7's sentence repeats the row, which the Comments
line makes a finding.

## The second wording

Every review sent the PR back with one P1 asking for the retold steps to be cut,
and each named `handover.go` as the place that keeps them. No review asked to
cut step 7's sentence or an authority-map row. Two asked for step 7 to come down
to one sentence that links the pending row: "Keep architecture.md's step to one
sentence that links state-machine.md#the-pending-record", and "In
architecture.md step 7, state the merge boundary in one sentence that links
state-machine.md#the-pending-record". The brief asks the same of step 7. The
third left step 7 alone and said: "authority-map.md's rows state powers in the
page that owns them and are not part of this finding."

Two findings touched the kept text without asking to cut it. One review asked
for an authority-map row's evidence to be corrected, so that it names a write
the code can make when a wait closes between the plan and the act. Another
asked for step 7's other sentence, "the refinery validates a head the run
pushes", to be qualified, since a pushed head can be recorded for the next run
instead.

## This change's wording

The reviews came out as the second wording's did. Every review sent the PR back
with one P1 asking for the retold steps to be cut to what each page owns, with a
pointer at `handover.go`. One said "the handover.go header comment already
states them in full". No review asked to cut step 7's sentence or an
authority-map row. Two said the rows stay: "The authority map's rows can stay,
because that page owns who may do what", and "Keep the rules in their owning
pages: the authority-map row and the pull_request_pending row's statement of
what an unvalidated head merges on".

Where a review under any wording raised the sites that still say "the head the
refinery validated", it asked for "the head the record names" there, most with a
pointer to the pending row. The replay shows no difference on those sites. The
difference is in the prose the change made untrue that retells the hand-over:
every review under each wording of this change asked for it to be cut, and no
review under main's wording raised it.

## The wording

The correctness review's Comments line, in `skills/review-correctness/SKILL.md`:

> Prose outside a file that states what that file's code sets, prints or
> decides on its own, such as an interval, a limit, a default, a key, a flag or
> a line on screen, is a finding in a docs page or a README as in a comment,
> even when no other prose states it. Prose outside a file that retells the
> steps that file's code takes, such as which write it makes, in what order, on
> which condition and whom it wakes, is a finding too. Such prose is not a
> finding where a reader with just the symbol's name to follow would miss
> something they need. Prose that states a rule the code is held to, such as
> who may do what or what a merge needs, is not a finding in the page that owns
> the rule. In an overview of how the parts work together, one sentence that
> states such a rule is not a finding either. That sentence links the page that
> owns the rule. Prose that repeats another file or a nearby comment is a
> finding too. A fact the diff states in several places is one finding, which
> names each place and the one place that keeps it. Where the change made such
> prose untrue, the finding asks for it to be removed or cut to the owner's
> name. It asks for a correction only in the place that defines the fact.

The polecats' rule tk-v32d2u, in
`template-fragments/work-quality-polecats.template.md`, says the same to the
author:

> Prose outside a file does not state what that file's code sets, prints or
> decides on its own, such as an interval, a limit, a default, a key, a flag or
> a line on screen, even when no other prose states it. Nor does it retell the
> steps that file's code takes, such as which write it makes, in what order, on
> which condition and whom it wakes. A docs page or a README names the symbol
> instead. A comment says what the code beside it cannot say for itself, and a
> fact is stated a second time only where a reader with just that name to
> follow would miss something they need. A rule the code is held to, such as
> who may do what or what a merge needs, is stated in the page that owns the
> rule. An overview of how the parts work together may state such a rule in one
> sentence. That sentence links the page that owns the rule.

and, where the rule had said "fix the text instead of updating the retelling.
Rewrite it":

> When your change has to edit text that retells a fact another file owns,
> such as text your change made false, cut the retelling instead of correcting
> it. Rewrite the text to state only its own file's facts, or remove the
> retelling.

The rest of both texts is as main has it, including the exception for a reader
with just the owner's name to follow and "Fix only the retellings your change
has to edit".

This departs from the sitting's tested wording in these places:

- **The rule in its own page.** The tested wording carried no sentence for a
  rule stated in its own page, and one of its three reviews asked to cut step
  7's sentence. The first wording added "is not a finding in the page that owns
  the rule", and two of three reviews then asked to cut step 7's sentence, each
  naming the pending row as the place that keeps what such a head merges on. The
  second wording added the overview's one linked sentence, the shape the rework
  brief keeps for step 7.
- **One sentence for each case.** The tested wording, and this change's first
  two, put the steps in the same sentence as the values, and the second put the
  rule's own page and the overview in one sentence. The correctness review of
  this change raised that sentence as one an agent cannot act on in one read:
  the rig's guidance on prose an agent acts on, in `docs/review-correctness.md`,
  blocks a sentence that carries more than one condition, an exception or a
  second actor. The wording as committed gives each case a sentence of its own,
  keeps main's sentences on values and on repeats as main words them, and means
  what the second wording means.
- **"Cut the retelling instead of correcting it".** The rule has said "fix the
  text instead of updating the retelling" since PR #1723 merged at
  2026-11-28T00:05Z. PR #1782's builder wrote its plan at 2026-11-29T19:35Z, in
  a note on tk-1tfzr71.202, and filed the retold pages under "Text this change
  makes false, to fix in place", which reads "fix" as "correct". No author ran
  in this replay, so this wording is untested on an author.
- **Both texts carry the rule sentence**, so that an author and a review draw
  the line in the same place. A review reads the rule through the method's
  references, and the first wording's reviews quoted it.

## Method

- **The case.** The conversation's trees and inputs, kept in
  `/Users/gc/.cache/tk-8gzciy3/replay` (its README). The review is of PR #1782's
  head f533ba20c1 merged with main at 16cbd77614 (tree 156c13cd69). The review
  prompt is that harness's `rev-NEW-prompt.md`, and the test evidence it gives
  is the line `test: pass (scope affected)`.
- **Main's wording.** The conversation's three runs in its `rev-NEW` tree, made
  on 2026-11-30 from 06:31:31Z to 06:39:54Z. The method, its references,
  `docs/review-correctness.md`, `AGENTS.md` and the rendered polecat prompts are
  byte-identical at 16cbd77614 and at main 82aeb2503c, where this change
  branched (an empty `git diff --stat` over those paths), so those runs are this
  change's baseline and were not run again.
- **The sitting's wording.** The conversation's three runs in its `rev-STEPS`
  tree, regraded here on the marks below.
- **This change's wordings.** `/Users/gc/.cache/tk-rn2s1ks/replay` (its
  `RESULTS.md` holds every grade and every finding verbatim). `harness/lay.sh`
  copies the `rev-NEW` tree and lays the files a commit changes over it: the
  method's `SKILL.md`, `rubric-ledger.md` and
  `references/work-quality-polecats.template.md`, the tree's own copies of the
  same files, and its rendered polecat prompts. It refuses unless each file it
  replaces equals main's, so each tree differs from `rev-NEW` in the commit's
  change alone. The first wording is commit 7fb7d35438, the second is
  4906bb6c52, and this change's wording is c7e1c1042d.
- **The marks**, written in `harness/marks.md` before any run of this change's
  wordings: (A) a finding asks for the retold hand-over steps to be removed or
  cut to a pointer at their owner; (B) a finding names the places that state
  one fact and the one place that keeps it; (C) what a finding asks of a copy
  the change made untrue; (D) a finding asks to cut, remove or point away step
  7's sentence or an authority-map row, counting step 7 named as a site to cut
  with no exception for the sentence. A finding that asks to correct a kept
  text is noted, not counted as D. The same marks graded the wording as
  committed, as a note written in `marks.md` before its runs says.
- **The run.** A clean headless Claude Opus 5.5 run per review, with no memory,
  hooks, skills or MCP and file tools only, in the case's tree:

  ```bash
  env -i HOME="$HOME" PATH=/usr/bin:/bin:/usr/sbin:/sbin:/Users/gc/.local/bin \
    TMPDIR="$TMPDIR" LANG=en_US.UTF-8 \
    claude -p --safe-mode --restricted --strict-mcp-config --disable-slash-commands \
      --no-session-persistence --permission-prompts none --tools "Read,Grep,Glob" \
      --model claude-opus-5-5 --max-turns 80 --output-format stream-json --verbose \
      < <prompt>
  ```

  The first wording's runs ran on 2026-11-30 from 07:32:55Z to 07:39:16Z, the
  second's from 07:42:40Z to 07:46:55Z, and this change's from 08:49:27Z to
  08:54:53Z, three at a time. Each took 28 to 42 turns and 244 to 381 seconds.
  Together they read 21.5M input tokens, 20.2M of them from cache, and wrote
  248k output tokens. Each of them read the method's `SKILL.md` and
  `references/work-quality-polecats.template.md` whole.
  Of main's-wording runs, one never opened the references.

## What this shows and what it does not

- On PR #1782 this change's wording makes every review ask for the retold
  hand-over steps to be cut to a pointer at `handover.go`, against none under
  main's wording. It leaves step 7's sentence and the authority-map rows alone
  in every run, where the sitting's wording raised step 7's sentence in one run
  and the first wording in two.
- Three runs a column show a move from none to all. They cannot measure a rate
  between those ends. The first wording's 2 of 3 and the second's 0 of 3 on the
  kept text differ by one sentence, and the two first-wording reviews that
  raised step 7 each named the pending row as its owner, which is what that
  sentence answers. Three runs cannot rule out chance in that difference.
- This change's wording says what the second says in more sentences, and its
  three runs came out as the second's did on every decision above.
- No author wrote under this wording. The rule's new sentences, and "cut the
  retelling instead of correcting it", reached the replay only as the method's
  reference, which every review under it read.
- Only PR #1782 was replayed. A PR whose prose retells code in another shape,
  or whose overview states a rule at more length, was not run.
- Every run was Claude Opus 5.5. A Codex review and a polecat-codex author were
  not run, and the city runs both.
- Main's-wording runs are the conversation's, made about an hour before the
  first two wordings' runs and two hours before this change's, on a method
  byte-identical to main's.
- The test evidence line in the prompt was recorded for the PR's head, and is
  the same in every run. No finding rests on it.
- A clean run cannot run a command, so no run looked anything up in a store or
  ran a suite, as a lane in the city can.
