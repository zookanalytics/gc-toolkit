---
name: Design — a bead's notes hold what is decided and where it stands, and the account of the work goes to its comment thread
description: The design record for tk-1tfzr71.266, the design child of initiative tk-1tfzr71.265, read at 1d3132fc3b (the base of integration/tk-1tfzr71.265), beads v1.3.4 and Gas City upstream 7f092064ee, with a census of the 236 beads conversations took up from 2026-11-01 to 2026-11-30T07:32:22Z. It keeps the notes append-only and to decisions, briefs and state; sends worker, review-round, overlap and sitting accounts to the bead's comment thread; has the sign-off write each ruling into the subject's notes; leaves existing notes whole; changes no opening read; and makes census.py the proof. Read it to approve the design at its gate, or to build one of its units.
---

# Design: a bead's notes hold what is decided and where it stands

This is the design record for tk-1tfzr71.266, the design child of the initiative
tk-1tfzr71.265. The pack was read at 1d3132fc3b, the commit
`integration/tk-1tfzr71.265` was cut from, and every pack line number is at
that commit. bd is cited in the beads v1.3.4 module, and Gas City by path at
upstream commit 7f092064ee. The measurements come from `census.py` beside this
doc, and `census-2026-11-30.txt` is its report for the snapshot the design
uses. The initiative's description is the contract. Its questions are the
sitting's, proposed and not ruled line by line, and section 9 says where this
design answers each.

## What the operator approves

Today every agent writes the account of its work into a bead's notes, beside
your rulings and the briefs that tell the next worker what to do. On the 236
beads conversations took up this month, a bead's description and notes have a
median of 18.9k characters, the notes are 87% of that, and two thirds of the
notes are accounts of work done. On 2026-11-30, in conversation tk-ncam0t7, you
answered "Yes as recommended." to the sitting's recommendation, which said:
"The notes become the bead's read-me-first. Today every worker step and review
round appends its log to the notes. It becomes: the logs go to the bead's
comment thread, and the notes hold where the bead stands and what you decided."
Approving this design accepts the six calls below and starts the build
(tk-1tfzr71.267). On today's records it brings that median to between 6.7k and
8.5k characters.

1. **Accounts of work go to the comment thread.** A worker's step logs, a
   review round's account, a sitting's findings, and the overlap notes one
   branch leaves on another's bead go to the bead's comment thread, which bd
   keeps for this and which no opening read prints. Rulings, placements, briefs
   to the next worker, the current state and the one-line state changes that
   scripts write stay in the notes. The subject's copy of a sitting's holding
   line is no longer written (section 2). Cost: anyone who wants to know how
   the work went, you included, reads the comment thread as well. The other
   course keeps the accounts in the notes and has each reader skip them, which
   misses the rulings no heading marks.
2. **The notes stay append-only.** Nothing rewrites them. Cost: a superseded
   state block stays above the newer one, and the notes still grow, to a median
   of about 3.8k to 5.5k characters where they reach 15.6k today. The other
   course rewrites them as the current state, as bd's own skill teaches. bd
   guards no such rewrite, and on 118 of these beads one writer appended within
   five minutes of another, so a rewrite would erase the other writer's note
   (section 3).
3. **The sign-off writes each ruling into the subject's notes.** It already
   writes each ruling into the gates it answers, but 111 of the 113 rulings it
   wrote there appear in neither the subject's notes nor its description in those
   words, and a worker's opening read prints no gate. It will also append the
   ruling to the subject's notes under `## Ruled`. Placements, epic reviews and
   briefs keep the blocks their readers parse. Cost: one more write in the
   sign-off script. The other course leaves the ruling to each sitting's own
   record, which today often puts the operator's words inside its account of
   the work, where moving the account would take them (section 4).
4. **Existing notes stay as they are.** A bead's notes are complete as its
   read-me-first when every decision in force on it is in what its opening read
   prints. Today's notes meet that because the read prints them whole, so no
   bead is rewritten and no date or size applies. Cost: the 21 of these beads
   still open keep their larger reads, a median of 23.3k, until they close. The
   other course moves today's accounts out, which needs a judgment on each of
   the 1,387 lines in them that read like rulings (section 5).
5. **No opening read changes.** A sitting's read (the command tk-xecm6uv.7
   builds), a worker's claim read and the closer's read print the notes whole,
   and they print less. Two reads are added where a reader needs an account: a
   worker taking up a run another session began reads that run's comment thread
   for its plan, and the demo script skill reads the worker's report there.
   Cost: those two instructions. The other course prints the comment thread in
   every opening read, which brings the accounts back (section 6).
6. **The proof is this census, run again after the build.** `census.py`
   rebuilds every write to the notes from bd's own history. Run over what is
   written after the build lands, it passes when those writes hold no account
   of work, and each ruling recorded since, in a gate's answer or a comment, is
   also in the subject's notes or description, which a worker's opening read
   prints. A ruling recorded only on a gate fails it. Cost: one census run, and
   a read of each comment block it lists, by a bead the build files. The other
   course is a lint or a doctor check on every write, which is machinery for
   what a census measures (section 7).

## 1. What the notes hold today

`census.py` takes the beads conversations were about: the `tracks` targets of
each issue whose `gc.handback_at` falls in the window. bd writes an event row
for each update, and an update to the notes carries the whole new field, so
the census rebuilds every write to a subject's notes from those rows. It names
the role of the writing session from `gc session list --state all`. Rows from
one second come back in no set order, so it orders each such group the way the
stored text requires, a subject's first second included. It then sorts each
write by its first heading or first line, and by its writer's role when neither
says. The sort is rough, because a sitting's write often carries the operator's
words inside its account (section 4).

Run over 2026-11-01 to 2026-11-30T07:32:22Z, it rebuilt all 236 subjects, from
282 conversation links, and their 4,678 writes. Every write was an append. A
conversation that hands back again moves its `gc.handback_at`, so a later run
over the same window can count one or two subjects fewer.

| What the write is | Share of notes text | Writes | Written by |
|---|---|---|---|
| A worker's step logs: plans, implement, self-review and submit accounts | 23.6% | 561 | polecats |
| Other accounts by workers | 16.6% | 740 | polecats |
| A sitting's account: findings, measurements, returns, proposals not yet ruled | 16.3% | 538 | sittings |
| Briefs to the next worker | 9.7% | 133 | sittings 76%, polecats 20% |
| Rulings | 7.3% | 219 | sittings 99% |
| A review round's account | 6.1% | 235 | polecats |
| Current-state blocks | 5.2% | 170 | sittings 97% |
| Overlap notes left on another branch's bead | 4.9% | 233 | polecats |
| One-line state changes from scripts and gctk | 3.8% | 979 | the deacon 36%, the refinery 19%, sittings' arms 13% |
| The submit's `Implemented:` summary | 2.4% | 119 | polecats |
| The subject's copy of a sitting's holding line | 1.4% | 478 | sittings |
| Placements | 1.4% | 126 | the mechanik 71%, the po 29% |
| Filings, dispositions and folds | 1.2% | 147 | the po, sittings, polecats |

"Polecats" includes the pool sessions the session list no longer holds, which
the report names `pool?`. Their writes carry polecats' headings, such as Plan,
Implement and Overlap.

| Per subject, in characters | Median | p90 | Largest | Over 40k |
|---|---|---|---|---|
| Description and notes today | 18,851 | 45,451 | 150,368 | 31 |
| Description and notes under this design | 6,720 to 8,508 | 19,259 to 22,469 | 71,032 to 85,057 | 5 to 9 |
| Notes today | 15,633 | 39,678 | 146,607 | 22 |
| Notes under this design | 3,754 to 5,477 | 14,367 to 18,432 | 70,272 to 80,076 | 3 to 7 |

The lower figure keeps only what section 2 keeps. The upper figure also keeps
each sitting's account that holds a line reading like a ruling, since this
design records the operator's words in it as a ruling. In the day and a half
before the snapshot, a review round's account was 44.6% of the notes text
written (the census with `--written-after 2026-11-29T00:00:00Z`).

## 2. Where each kind of note goes

A bead's notes take what the next agent to act on it must know first: what is
decided, what it must do, and where the bead stands. The account of the work,
meaning what an agent did, found, measured or tried, goes in the bead's comment
thread. `gc bd comment <bead> --file <file>` adds to it, and
`gc bd comments <bead>` reads it. bd's own skill gives comments that use: "a
**discussion thread** rather than **singular editable fields**", useful for
"Progress updates during work"
(plugins/beads/skills/beads/commands/comments.md:8, :26-27). bd keeps each
comment in a table of its own with its author and its time
(internal/storage/schema/migrations/0004_create_comments.up.sql), and this
store's comment text column holds long text.

### Stays in the notes

- **Rulings.** Written by the sign-off (section 4), by `converse-settle`'s
  Record step (skills/converse-settle/SKILL.md:33-37), and by the mechanik.
  Every opening read that reads the notes prints them (section 6).
- **Placements and the po's marks.** Written by `gctk place`
  (services/gctk/place/place.go), `backlog-refinement`, `portfolio-sync`, the
  `## Epic review, <date>` block of `converse-epic-review`, and the mayor's
  prompt. `portfolio-sync` reads each `## Epic review` block and the last
  `Portfolio sync, po sitting <date>:` note (skills/portfolio-sync/SKILL.md:51-55),
  and a later sitting reads a declined proposal's reason before proposing the
  same again (skills/backlog-refinement/SKILL.md:262-264). The `work` skill
  records on an epic whose words each field is, and a change proposed for the
  epic's next review, which judges it (skills/work/SKILL.md:166-186).
- **Briefs to the next worker.** The rework brief (`converse-settle`,
  `converse-edit`), the close brief (`converse-signoff.sh`,
  `store-only-exit.sh`, `work-submit.sh --store-only`, the `waits` skill's
  held-on brief at skills/waits/SKILL.md:75), the first reaction's card
  (agents/proactive), a scaffold (`converse-iterate-document`), a rework child's
  reason (`refinery-requeue.sh`), the validating closer's
  `Did not close (<time>): <why>`, which it writes "so the operator lands on the
  disagreement" (formulas/mol-validate-close.toml:163, :181), and a
  coordinator's correction. A sitting's ruling names the rework brief by its
  heading (skills/converse-settle/SKILL.md:143), and the review run applies
  such an ask "as ruled" (skills/review-ruling/SKILL.md:259-260). The closer
  tests the latest `## Close brief (` section
  (formulas/mol-validate-close.toml:76-90), and `converse-signoff.sh` parses it
  (:1310-1330). `work-enter.sh` prints the notes
  because "a coordinator may have appended a correction since the claim's read"
  (assets/scripts/work-enter.sh:14-15), and the step treats a requirement there
  as its own to meet (formulas/mol-polecat-work.toml:380-382).
- **The current state.** Written through the records skill and by
  `converse-settle`. Prep primes from the newest block
  (skills/converse-prep/SKILL.md:51-60), and a scaffold is one.
- **One-line state changes from scripts and gctk.** `gctk bead arm`'s armed and
  cleared lines (services/gctk/arm/arm.go:138, :231), the refinery's scripts,
  `bead-rehome.sh`'s disposition, `run-cancel.sh`, `work-gate.sh`,
  `work-setup.sh`, `hand-back.sh`, `self-review-check.sh`, `patrol-finding.sh`,
  `mol-rig-demo`'s `rig-demo:` lines (formulas/mol-rig-demo.toml:169-325), a
  recheck's `<moot or benign> (conversation <id>): <why>`
  (skills/converse-recheck-premise/SKILL.md:105), and the submit's one
  `Implemented:` line (formulas/mol-polecat-work.toml:620).
  Scripts parse several: the closer reads the `deferred-dispatch: dispatch
  armed` line when no brief stands, `converse-signoff.sh` ends a brief's body
  at a `deferred-dispatch: ` line, `bead-rehome.sh` (:996-1000) and gctk
  (services/gctk/disposition/disposition.go:85-87) read the disposition,
  `self-review-check.sh` reads its own exhaustion line (:204-213), and
  `gc-demo-script` reads `Implemented:` (skills/gc-demo-script/SKILL.md:117-122).
  `patrol-finding.sh` already caps its recurrence lines at 65,536 bytes of notes
  (assets/scripts/patrol-finding.sh:220). The submit's line is the shape Gas
  City's core worker gives its one note, "Done: <brief summary of what you
  did>" (internal/bootstrap/packs/core/formulas/mol-do-work.toml:128).

A conversation's own notes are state lines of this kind too: its `holding:` and
`staying:` lines, `## Return hand-over`, `change in flight:` and
`Gate <g> also holds`. Its scripts parse them (assets/scripts/converse-entry.sh:150,
assets/scripts/converse-signoff.sh:1183-1189, assets/scripts/gc-helm.sh:991-993),
and they stay. So do an upstream finding's notes, which wait for the operator,
who decides what to do upstream "when they choose to look"
(skills/external-issue/SKILL.md:9-14): the evidence the `external-issue` skill
adds to an open finding (:49), and its warning on a work bead that a finding
may not be recorded (:99).

### Goes to the comment thread

- **A worker's step logs and other accounts** (40.2%). Polecats write most of
  them by habit, and two pack texts ask for one. The scratch-reclaim fragment
  says "what a reader of the bead needs, such as a plan, goes in its notes"
  (template-fragments/scratch-reclaim.template.md:21-22). The validating closer
  appends what it checked as it closes a bead
  (formulas/mol-validate-close.toml:151), and its close reason keeps the
  verdict, `validated <done, or no work>: <one line>` (:155-157). The plan's
  reader is a session that takes over a run. Of the 827 November runs whose
  load-context and implement steps both record the session that held them, 101
  ran implement in another session than load-context, and that session's claim
  read printed whatever plan the notes held
  (assets/scripts/claim-context.sh:108). The demo script skill reads the
  report's "Quality", "Tests" and "Out of scope". After the build, both read
  the comment thread (section 6). Nothing reads the closer's account.
- **A review round's account** (6.1%). Polecats at rule-and-repair write it by
  habit: no formula or skill asks for it. No reader looks for it. The next
  round reads the PR's bead for the requirements it states
  (skills/review-ruling/SKILL.md:125-131), which are its description and its
  briefs, and the ruling on an ask lives on the ask.
- **Overlap notes** (4.9%). Polecats write them by habit on another branch's
  bead, and that bead's next worker reads them in its whole-notes read. They go
  to that bead's comment thread. A note that tells that bead's next worker what
  to do is a brief, and stays.
- **A sitting's account** (16.3%). Written under `converse-settle`'s Record step,
  which asks for "what was decided or found" (skills/records/SKILL.md:16-17),
  under `converse-stay`'s return, and under `converse-iterate-document`. The
  next sitting reads it in its whole read. It goes to the subject's comment
  thread, and the operator's words in it are recorded as a ruling (section 4).

### No longer written

- **The subject's copy of a sitting's holding line** (1.4%), written by
  skills/converse-hold/SKILL.md:27 as `Conversation <id> holding: <need>`. No
  reader reads that copy. `converse-entry.sh` and `converse-signoff.sh` read the
  conversation's own `holding:` line, which line 26 writes and which stays. The
  conversation, its gate and a sitting's opening read carry the hold.

### Not changed

Writers in code the deletion plan retires take no new work: `signoff.sh`,
`finding.sh`, `review-outcome.sh`, `review-sweep.sh`, `scaffolding-sweep.sh`,
`gate-ensure.sh`, `bring-current-guard.sh`, `approval-withdraw.sh`,
`mol-review.toml`, `mol-review-quorum-signoff.toml` and `mol-validate.toml` go
with tk-1tfzr71.122 (tools/deletion-plan.tsv), and their notes go with them.
The gascity-keeper pack keeps its notes on its own beads, which only its keeper
reads.

## 3. How the notes are kept

bd gives two writes. `--notes` replaces the field: "Additional notes (replaces
existing notes; use --append-notes to append)" (cmd/bd/update.go:983).
`--append-notes` joins its text to the field with a newline, inside the
update's own transaction and from the row read there
(internal/storage/issueops/update.go:965-987), so two appends both land. bd
offers guards for the assignee and the status (`--if-assignee`, `--if-status`)
and none for the notes. A rewrite composed from an earlier read therefore
replaces whatever another writer appended in between.

bd's agent skill teaches the rewrite: "Notes field is the "read me first" guide
for resuming work." and "Current state only (overwrite previous notes, not
append)" (plugins/beads/skills/beads/resources/WORKFLOWS.md:333, :368). That
skill gives its version as 0.60.0 and calls `bd prime` the canonical guide
(plugins/beads/skills/beads/SKILL.md:10, :110), and `bd prime` says of notes
only "Add supplementary notes", so this design weighs the skill as guidance and
not as a contract. Gas City's core worker appends its one note
(internal/bootstrap/packs/core/formulas/mol-do-work.toml:128-129).

The census found no write that rewrote the notes among 4,678. On the same bead,
a writer appended within five minutes of a different writer 212 times, on 118
beads, and within a minute 24 times, on 21 beads. An agent that reads the
notes, composes the current state and writes it back takes minutes, so a
rewrite would often erase another writer's note.

The design keeps the notes append-only, as the records skill and the learned
lint `tools/lint-learned.d/bd-notes-replace.sh` already require. Three things
keep a ruling safe under it: nothing removes text from the notes, the sign-off
writes each ruling into the subject's notes (section 4), and every opening read
that reads the notes prints them whole (section 6). The notes grow by
decisions, briefs and state changes, which on today's records is the median of
3.8k to 5.5k characters in section 1. A superseded current-state block stays,
and the records skill already says the newest one is in force.

## 4. How a ruling is recorded

Rulings are written today at a sitting's end, in a rework brief, in the po's
and the mayor's placements, in an epic review, and by a filer who quotes the
operator in a description. Sittings write 99% of the rulings the census
classed. A filer's quote sits in the description, which every opening read
prints whole. A placement goes through `gctk place` or the po's skills, and an
epic review through its own block, and their readers parse those blocks
(section 2). The sitting is the writer whose ruling can end up where an opening
read does not print it.

Every ruling a sitting records passes through `converse-signoff.sh`: a turn
that rules gives `--ruled yes --ruling "<one line>"`, whether it signs off or
answers a gate on a turn that does not (`--answer`). The script writes
`ruled: <ruling>` into each gate the conversation replies to
(assets/scripts/converse-signoff.sh:25-26, :636), and a `Ruled: <ruling>`
comment onto the conversation whether or not the ruling answered a gate
(:1416). It writes nothing about the ruling into the subject's notes. The
sitting's Record step then appends its own "<the decision>. <why>. <what
changed>." (skills/converse-settle/SKILL.md:33-37).

Two measurements say that is not enough. On 73 of the census's 236 subjects,
113 gates were answered `ruled: ` with a ruling of twelve characters or more,
and the first 60 characters of only 2 of those rulings appear in the subject's
notes or description. A worker's opening read prints the work bead's
metadata, notes and description, and neither a gate nor the conversation. And
in a random sample of 24 of the lines in sittings' accounts that read like
rulings, 13 were the operator's ruling or the sitting's record of one, such as
"The operator ruled in conversation tk-z6503bn, …: "Yes, do the rework."",
written inside an account that no heading marks as a ruling.

The design puts the ruling into the subject's notes at the one point every
sitting's ruling passes. In the same run that answers the gates, the sign-off
appends:

```
## Ruled (<UTC time>, conversation <id>)
<the ruling, as the gates' answers carry it after `ruled: `>
```

It writes into the subject's own store, as it writes the close brief, and a
refused write stops the sign-off as a refused close brief does. The Record step
keeps writing the operator's words and what they change as one block in the
notes, and the sitting's account of its work goes to the comment thread
(section 8, unit 2). Any other session that records the operator's words, such
as the mechanik's, uses the records skill's block for a decision, which the
build adds.

`converse-signoff.sh` is not in the deletion plan. The change adds a write to
the step that already records the ruling, and no verb, mode or key, which
AGENTS.md treats as a fix in place.

**How this sits with PR #1657.** That PR adds `gctk bead note <bead> "<note>"`,
one command for every note an agent writes, whose `--notify` tells whoever
works the bead when the note changes their work. It is a draft whose review
run ran out of attempts, and a gate holds it (tk-n31dr90). The two compose, and
this design neither waits for nor extends it. #1657 changes how an agent writes
a note, and this design changes which notes are written. If #1657 lands first,
the records skill's blocks name `gctk bead note` for a note and
`gc bd comment` for an account. If this design lands first, #1657's next bring
current moves the notes instructions that remain and leaves the comment lines
alone. #1657 changes no script's own write, so the sign-off's `## Ruled` write is
outside it either way.

## 5. Beads that exist already

The criterion: a bead's notes are complete as its read-me-first when every
decision in force on it is in what its opening read prints. Today's notes meet
it as they stand, because each opening read that reads them prints them whole:
PR #1759 has a sitting read the description and the notes whole, and the
command tk-xecm6uv.7 builds prints the notes field as a unit. Size does not
enter the criterion, so the design sets no date and no size.

Moving the accounts out of today's notes would rewrite each bead, which is the
rewrite section 3 declines, and it would need a judgment on each of the 1,387
lines that read like rulings in the text that would move (section 4's sample
found that about half are). bd offers nothing for it either: `bd admin compact`
compacts old closed issues only (cmd/bd/compact.go:41).

Existing notes therefore stay as they are, and stop growing with accounts once
the build lands. The cost falls on beads still open. Of the 236 subjects, 215
are closed, and the 21 still open have a median of 23.3k characters of
description and notes. Across the store, 692 open beads hold 3.43M characters
of notes, and 37 of them hold more than 20k.

## 6. What each role reads first

A read-only sweep of the pack found which roles' opening read prints a bead's
notes:

- **Whole.** A polecat, in every formula run, through
  `assets/scripts/claim-context.sh:108`, and again through `work-enter.sh` when
  it takes up a step mid-run. The first reaction, through the same claim read.
  The validating closer, through the claim read and
  `formulas/mol-validate-close.toml:71`. A sitting, through prep's reads of the
  conversation and the subject (skills/converse-prep/SKILL.md:51-60), which the
  command tk-xecm6uv.7 builds replaces with one call that prints the notes
  field whole. The keeper of the gascity-keeper pack, on its own beads. The
  review bead and the validator of the retiring review path.
- **In part.** A sitting's entry reads only the newest `holding:` or
  `staying:` line of the conversation (assets/scripts/converse-entry.sh:150)
  before prep's reads. The po in backlog refinement reads the first 1,500
  characters (skills/backlog-refinement/SKILL.md:198-199).
- **None.** A review run's triage, lanes and rule-and-repair, the refinery, the
  witness, the mayor, the po at its opening, the mechanik, the deacon and the
  doctor checks. Rule-and-repair reads the PR's bead whole later, when it rules
  whether the change meets a requirement the bead states
  (skills/review-ruling/SKILL.md:125-131).

None of these reads changes: each prints the same field, which holds less.
tk-xecm6uv.7's command needs no change. Two readers that need an account get
one instruction each: a polecat that takes up a run another session began
reads that run's comment thread, and the demo script skill reads the comment
thread for the worker's report. A sitting reads the comment thread when the
operator's question asks how the work went, as prep on main reads a PR's
comments only when the question is about them (skills/converse-prep/SKILL.md at
82aeb2503c, from PR #1759).

## 7. The proof

The proof is `census.py`, run again with `--written-after` set to the time the
build's change reaches the city's checkout, once the beads conversations take
up have been written to since by each kind of writer section 2 moves: a
worker's step, a review round and a sitting's account. That is when the run can
show where those writers now write. `--comments` adds the comments made since.

A ruling holds across a handoff when the next reader's opening read prints it.
A worker's and a closer's opening reads print the subject's notes and
description and no gate's answer (sections 4 and 6), and a sitting's read
prints the notes and the description too. So the proof checks each ruling
recorded after that time against the subject's description and notes, and a
ruling recorded only on a gate or in a comment fails it. The census takes
every ruling the sign-off recorded, whatever its length, from the gates it
answered and from the `Ruled: ` comment it leaves on the conversation, which
carries a ruling that answered no gate as well (section 4). A ruling is in the
description or notes when they hold all of its lines whole, as lines of their
own, as the sign-off's `## Ruled` entry holds them.

It passes when three things hold:

- the writes made after that time hold none of the classes section 2 moves, so
  the report lists each of them at 0%;
- `rulings-outside.json` is empty. It lists, in full, each ruling the sign-off
  recorded after that time that the description and notes do not hold whole;
  and
- no block that `comment-ruling-blocks.json` lists holds a ruling that the
  description and notes lack.

A block is a paragraph of a comment with the headings above it. A heading stays
above every paragraph after it until a heading of its level or a higher one, so
each paragraph of a `## Ruling` section is a block under that heading. The
census lists a block when a line in it reads like a ruling and a line in it is
not a whole line of the description or notes. It checks a heading only when no
paragraph stands under it, so a heading the notes share, such as `## Ruling`,
does not stand for the decision under it. A comment can restate a ruling the
notes hold in other words, so whether a listed block's ruling is in the notes
is a judgment: the run reads each listed block and records its judgment beside
the report.

The run also reports the sizes in section 1's form, for comparing with the
baseline in `census-2026-11-30.txt`. `census.py` is this design's record of how
it measured the notes, run by hand from this folder, and nothing in the pack
calls it, so it is not pack code for gctk. A writer that still puts an account
in the notes shows as its class, with the role that wrote it, which names the
instruction or the habit to fix. The build files the run as a bead that waits
on this effort's landing (section 8, unit 4).

## 8. The build

tk-1tfzr71.267 builds four units, in this order. Each changes text an agent
acts on, except the sign-off's write. Before a prompt or a formula step grows,
the build checks its render against the size check that bounds it.

1. **The rule, where agents read it.** `skills/records/SKILL.md` splits "Record
   an outcome on a bead" in two: record a decision in the notes, which names
   who decided and where with the operator's words quoted, and record an
   account of the work in the comment thread with `gc bd comment`. Its
   current-state block and its "Never pass `--notes`" stay.
   `template-fragments/scratch-reclaim.template.md:21-22` sends a plan for a
   later session to the comment thread. `template-fragments/memory-notes.template.md:16`
   says a bead's notes hold what is decided and where it stands, and its
   comment thread the account of the work.
   `template-fragments/polecat-doctrine.template.md` keeps its append rule
   (:271) and tells a polecat that takes up a run another session began to read
   that run's comment thread (`gc bd comments <work-bead>`).
   `skills/gc-demo-script/SKILL.md:117-122` reads the worker's report from the
   notes' `Implemented:` line and the comment thread.
   `formulas/mol-validate-close.toml` writes what the closer checked (:151) with
   `gc bd comment` and keeps its `Did not close` note (:181).
2. **Sittings.** `assets/scripts/converse-signoff.sh` writes the `## Ruled`
   entry (section 4), with its cases in the sign-off's suite.
   `skills/converse-settle/SKILL.md`'s Record step records the operator's words
   as a decision and the sitting's account in the comment thread.
   `skills/converse-hold/SKILL.md:27` stops writing the subject's copy of the
   holding line. `converse-stay`, `converse-iterate-document` and `converse-edit`
   put a return's comparison and a sitting's findings in the subject's comment
   thread, and keep their briefs, scaffolds and conversation lines where their
   readers parse them. `converse-prep` lists the comment thread among the reads
   the operator's question can call for. tk-xecm6uv.7 rewrites prep's opening
   as well, so whichever lands second merges the other's lines.
3. **The po, the mayor and the first reaction.** `backlog-refinement`,
   `portfolio-sync`, `agents/po`, `agents/mayor` and `agents/proactive` are read
   against section 2. Their placements, declines, epic-review marks and the
   card stay, and an account any of them asks for goes to the comment thread.
4. **The proof.** A bead, filed by the build, that waits on this effort's
   landing bead and then runs section 7's census. At section 1's volumes each
   kind of writer that section 2 moves writes within a day or two of the
   landing. A run that finds a kind with no writes yet reports it as not yet
   measured, and the bead runs again once it has some. It records the report
   and its judgment of each listed comment block on the initiative, and files a
   bead for each writer they name.

No script beyond the sign-off changes, and no gctk code. The one-line state
changes scripts write stay in the notes (section 2), so the volume the design
moves is agents' prose, and the units change the text agents act on.

## 9. Where this answers the initiative

| The initiative asks | Answered in |
|---|---|
| 1. Class by class, where each note goes, with its writers and readers | Call 1, sections 1 and 2 |
| 2. Append or rewrite, and what keeps a ruling safe | Call 2, section 3 |
| 3. One way of recording a ruling, and how it sits with PR #1657 | Call 3, section 4 |
| 4. Beads that exist already, from the criterion | Call 4, section 5 |
| 5. The opening reads, and which roles read the notes whole | Call 5, section 6 |
| 6. The proof, with the sizes beside today's | Call 6, sections 1 and 7 |
| Sized to the problem: remove writes before adding machinery | Section 8: one script write, no new command, no new state |

The initiative's "Done looks like" asks that the census show no recorded ruling
outside the opening read. On today's records it cannot, because today's writers
mix rulings into accounts, and section 5 keeps those notes whole for that
reason. The proof judges the writes made after the build.

## 10. The Gas City search

AGENTS.md asks a change that adds operational surface to show its Gas City
search. This design adds one write to an existing script and no command, key,
bead kind or state. The primitives it searched, at beads v1.3.4 and Gas City
upstream 7f092064ee:

- **bd's comments**, composed: the thread for an account of work (section 2).
- **bd's `decision` type**, "Architecture decision record (ADR)"
  (cmd/bd/types.go:25), whose skill records one decision as one bead
  (plugins/beads/skills/beads/commands/decision.md). Not used for rulings: this
  store's 119 decision beads are questions put to a person, each titled
  "decision: <question>?", and a bead per ruling would add an edge to every
  subject for a record the notes already hold and every opening read prints.
- **bd's `--notes` rewrite** and **`bd admin compact`**: section 3 declines the
  rewrite, and compaction reaches closed issues only (section 5).
- **Gas City's object model** has no notes: "notes are outside gc's object model
  entirely" (cmd/gc/cmd_bd_by_id.go:472-473). Its core worker appends one "Done:"
  note to the work bead and none to a step bead
  (internal/bootstrap/packs/core/formulas/mol-do-work.toml:128-129, :172-175),
  and its base polecat formula asks for no plan on the bead. This design's
  notes follow that shape: one summary at the hand-off, and no step's log.
