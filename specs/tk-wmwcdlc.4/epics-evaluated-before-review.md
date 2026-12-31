---
name: An epic evaluated before its review
description: The design of the flow in which an epic whose work has all closed reaches the operator's queue already evaluated, with one proposed ruling, which epic tk-wmwcdlc builds. It settles which epics are due an evaluation, the checklist an evaluation answers, what runs it and where it is recorded, how a review starts from it, how the po shows it, which board changes the flow needs and which epic owns each, and whether an evaluation earns its place, and it lists the units that build it. Read it to review the design or to build one of its units.
---

# An epic evaluated before its review

## What approving this does

An epic whose work has all closed waits on the helm board under "Needs a
ruling" until someone starts its review, and the review then gathers its
evidence from nothing. On 2026-12-30, 11 such rows counted under Needs you, 2 to
48 days after their last work closed, and 7 of them had nothing evaluated behind
them (facts 1 and 2).

Approving this design accepts the flow below as the plan its units follow. This
change builds none of it. A bead under Epic Checkpoints & Features
(tk-wmwcdlc.11) files the units once the design is on main. In the flow, an
hourly sweep in each rig has a pool agent evaluate each epic whose work has all
closed, unless a park holds it or a conversation on it is open. The evaluation
answers one checklist item by item, from what landed and how each of the epic's
own checks reads now to one proposed ruling with its reason, and it changes
nothing else. The review starts
from it, and the ruling stays yours. Once built, the flow costs one scheduled
order and one gctk command to keep running, and about three pool sessions a week
across the city, each of 20 to 30 minutes.

The calls approving accepts, each with its other course:

1. **A schedule starts each evaluation, not a person.** The other course
   evaluates only when the po or a sitting asks. That leaves the start with
   someone's attention, and each of the five reviews of landed work since
   November started that way, 3 to 48 days after the last close (fact 4).
2. **An epic not yet evaluated still counts under Needs you.** Holding it out of
   your queue until its evaluation exists, as step 3 of the flow put to you on
   2026-12-29 said ("Only then does it enter your queue"), would hide an epic
   whenever a rig's sweep is off or an evaluation fails. Your own words asked
   for evaluated epics to be "already in the queue and analyzed", which this
   keeps (section 5).
3. **No evaluation while a conversation on the epic is open, and no age
   limit.** In the record, an open conversation is what tells a lull that ends
   within a day from a wait for your ruling (fact 3). Evaluating every epic as
   soon as its work closes would run about five evaluations a week instead of
   three, one for each lull a conversation was about to end (section 1).
4. **The review rules from the evaluation.** It reads again only what changed
   since the evaluation, puts each of the evaluation's proposals to you, and
   records which evaluation it ruled from. A review that re-reads everything
   keeps today's preparation, and the hypothesis you approved could never show
   its signal, a review that does not gather the evidence again (section 3).
5. **The evaluation is kept on the epic's bead, not in a committed document.**
   Its account goes in the epic's comment thread and its proposal in the epic's
   notes, and the review's record stays the lasting one. A committed document
   for each would cost a branch and a PR about three times a week (section 2).
6. **A skill holds the evaluation's checklist, and Gas City's report formula
   runs it.** Each evaluation is a task slung on `mol-polecat-report`, as the
   trial's were. Its checks are the items of one checklist in the
   `epic-evaluation` skill, in working order, and every evaluation answers them
   one for one. The task names only its epic and the skill. The other course is
   a formula of the pack's own whose steps hold the checks. A review that starts
   with no evaluation makes the same reads, and a review sitting follows a skill
   and runs no formula's steps, so the review skill would keep a copy of the
   checks, and each would be changed in two places (section 2).
7. **Three things the Delivery-layer design (PR #1352) named as possible for
   this unit are dropped**: a formula that starts a checkpoint when a Delivery
   lands, one command that makes a ruling's writes, and any reminder based on
   how long something has waited. The formula would reach 1 of the 12 rows
   waiting now, the records show no cost the command would remove, and
   reminders sent by mail go unread here (section 6).

## Facts this design rests on

Each was read on 2026-12-29 or 2026-12-30 UTC, at gc-toolkit main `e740062c9`
and in the city's stores. The counts come from the research for this unit,
which is in this bead's comment thread (tk-wmwcdlc.4) with how each count was
made. A fact this design read again says so.

1. **The ruling ask.** The board's shared reader gives an epic or a Delivery
   the ruling ask once it has members and none is open (`askOf` and `AskRuling`
   in `services/gctk/standing/rules.go`). Its table places an ask before a
   park, and the board leaves a parked bead out of the needs it counts
   (`parked` in `services/helm/internal/rigboard/build.go`, through
   `Reading.Parked`). bd's own list, `bd epic status --eligible-only`, named the
   same 12 epics in the six rig stores when this design ran it again at
   2026-12-30T01:02Z: 8 in gc-toolkit and 2 in each of two other rigs. One of
   the 12 is parked.
2. **The waits.** At a board read at 2026-12-30T00:11:45Z, 11 ruling rows
   counted under Needs you, 2.0 to 48.2 days after their last member closed.
   4 carried an evaluation from the trial (fact 5), and 7 carried none.
3. **How an epic enters and leaves the state.** A census of every epic's
   parent-child members in the six rig stores found 37 spells since 2026-11-08
   in which every member of an epic was closed. 11 ended in the epic's close, 7
   of those within an hour of the last member's close, each on the day of a
   review of that epic. 11 are still open. 15 ended when new work was filed
   under the epic, 8 of them within a day, and in each of those 8 the
   conversation that filed the next work was already open when the spell began.
   The other 7 lasted 2.2 to 13.3 days, and their next work came from a
   conversation opened later (5), the po (1) or the mechanik (1). The census
   reads a member's join time as its creation, because bd keeps 7 days of
   events, and 9 of the 15 spells fall in two epics.
4. **Reviews start only when someone starts them.** Five reviews of landed work
   were held since 2026-11-08, 2.8 to 48.2 days after the last close. Each was
   started by the operator, by a po proposal the operator then called, or by
   another sitting. Another rig's po named two epics due a review on
   2026-12-28, and neither had been reviewed by 2026-12-30.
5. **The trial.** On 2026-12-29 five task beads, each with no parent and no
   edge to its epic, were slung on `mol-polecat-report`, one per epic
   (tk-hhkw2i0, tk-6x82jy8, tk-laxxypo, tk-qapy8cx and tk-9ezuqks). The
   sitting that filed each task wrote its description, of 709 to 806 words,
   which sent the run to `converse-epic-review`'s "Read the contract and the
   evidence" and asked for parts of its own, such as whether the epic looks
   done or only waits for its next work. Each wrote
   its evaluation in its epic's comment thread, its proposed ruling in the
   epic's notes in the work skill's form for a proposal to the next review, and
   a report on the trial in its own thread. Each closed with its proposed
   ruling in its close reason. By their reports, each took one session of about
   20 to 30 minutes, and one made about 300 GitHub API calls. Self-review
   posted a correction in three of the five before the run closed. In
   tk-laxxypo's run, self-review found a read the skill lists left undone, the
   landed members' PR texts. The five evaluations set out their answers under headings
   and in orders of their own. Each framed
   the judgment calls it made, such as a sampling rule, as the operator's to
   confirm.
6. **No review has yet ruled from an evaluation.** The four epics evaluated
   ahead of any review (tk-2qjtqpn, tk-a5mwcic with its Delivery tk-a5mwcic.2,
   tk-mecvxq2 and tk-npkp7mk) carried no review block and no ruling when this
   design read them at 2026-12-30T00:48Z. The fifth evaluation, of this epic,
   landed after its review had posted its framing and repeats that framing's
   wording. That review did not put the evaluation's proposed handle to the
   operator, and its record says "That proposal was not put to the operator, so
   it is not taken."
7. **What the review records say.** 48 review blocks (`## Epic review, <date>`)
   sit in the rig stores' epic notes. Their Mechanical lines name the member
   census, the contract and its history, other epics' boundaries, the merged
   changes, re-running the checks and the writes. Their Judgment lines name
   whether the thing is an epic at all, whether the evidence meets the words of
   a check or of the hypothesis, the contract's wording, and where leftover
   work goes. 4 Mechanical lines name the writes, and none records a write that
   failed or was redone. 44 of the 48 are from November, many of them from a
   cleanup that closed epics lacking a hypothesis.
8. **What a review reads today.** `converse-epic-review`'s "Read the contract
   and the evidence" has the sitting read the work itself at the prep, and
   names no evaluation. Its record, write 1, has no line for one.
   `converse-prep` primes from `gctk bead read --full`, which prints the
   subject's notes, its description and the beads that track it
   (`tracked-by`), and not its comment thread. On 2026-12-29 the review of this
   epic took 31 minutes from its filing to its framing, after its Delivery had
   waited 48 days for anyone to file it.
9. **A held sitting keeps running.** "A sitting the operator walks away from
   before any sign-off keeps running, holding its conversation", and "Sittings
   are opened by hand, never spawned by demand"
   (`agents/converse-claude-opus/agent.toml`).
10. **What Gas City tells an order.** An exec order is told neither the event
    that fired it nor a bead, and the pack already runs a sweep that slings on a
    cooldown order in each rig (`orders/proactive-scan-sling.toml`).
    [gas-city-search.md](gas-city-search.md) gives the upstream sources.
11. **A reminder by mail goes unread here.** The city disables
    `renudge-stale-human-gates`, because re-mailing each open gate about hourly
    "only floods" the mailbox the operator does not read: "2041 unread, 1853 of
    them these reminders across 45 gates" (the city's `city.toml`).
12. **Deliveries are a small share of the rows.** One of the 12 ruling rows is
    a Delivery (tk-a5mwcic.2), and 3 of the 37 spells were.
13. **What runs an evaluation, and what runs a review.** `mol-polecat-report`
    is a formula of Gas City's core pack
    (`internal/bootstrap/packs/core/formulas/mol-polecat-report.toml`, at the
    upstream commit [gas-city-search.md](gas-city-search.md) reads), and none
    of the pack's own formulas evaluates an epic. Its steps investigate with no
    file changed, check the findings ("Does the investigation answer every
    question in the issue description?") and write the report. They name no
    skill, so a run learns of a skill from its task's description. A review
    sitting runs no formula. Its conversation task carries none, and its prompt
    has it load a skill for each action it takes, `converse-epic-review` to
    review an epic (`agents/_converse/prompt.template.md`). Read on 2026-12-30,
    at gc-toolkit main `578f45c93`.

## 1. Which epics are due an evaluation

An epic is due an evaluation when all three of these hold:

1. **Its next move is the operator's ruling.** The shared reader gives the
   epic, or one of its Deliveries, the ruling ask, and no park holds it
   (fact 1). The sweep takes that answer from the reader the board takes it
   from, so the two agree on the set row by row. For a landed Delivery, the
   evaluation is of its epic, the bead a review rules on.
2. **Nothing has judged it since its last close.** No evaluation of the epic is
   open, none closed after the latest close of a bead under the epic, its
   Deliveries' Stories included, and no ruling was recorded on the epic after
   that close (`epic_ruling_at`).
3. **No conversation on it is open.** No open conversation tracks the epic, one
   of its Deliveries or one of its members. None stays on one of them, by the
   blocks edge a stay writes onto each bead it sent, and none answers an open
   human gate that holds one of them. The shared reader already reads each of
   those edges (`conversation.Shape`, and `answeredBy` in
   `services/gctk/standing/standing.go`).

The third test comes from the criterion that warrants an evaluation: the epic's
next move is the ruling because nobody is about to file its next work. Fact 3
is the evidence. The test needs no cutoff, and a wrong call costs little either
way. An open conversation that files nothing delays the evaluation only until
it closes, and the next pass takes the epic. A conversation that no edge links
to the epic, such as one about another bead that files the epic's next work,
costs one evaluation that the new work makes stale. The test also keeps the
sweep off an epic whose review is under way, because the review's conversation
tracks the epic or its Delivery.

The sweep does not try to tell a finished epic from one that waits. The
evaluation says which of three cases the record shows, and proposes the ruling
that fits it:

- **Done**: close, with its outcome.
- **Waiting for next work that nobody is filing**: continue or shift, naming
  that work.
- **Waiting on an event outside the city**: continue, with a park until that
  event, as the park on the one parked epic among the 12 does (fact 1). The two
  epics that fact 4's po named are the other cases on record, each waiting on
  people outside the city.

An epic with open work that does not move is not due, since its next move is
not a ruling. The po names a stalled epic at its portfolio sync
(`skills/portfolio-sync/SKILL.md`, section 3), as it does now.

A ruling that leaves an epic with no open work and no park makes it read as the
ruling ask again at once. The second test keeps the sweep from evaluating it
again, because the ruling came after its last close, but its row still counts
under Needs you. So the review parks such an epic with what releases it, a
lever it already has ([steering.md](../../docs/steering.md#a-park)), and the
review skill says so in one sentence. No unparked case is among today's 12
rows, so this earns that sentence and no work of its own, and the epic's row on
the board shows a miss at the operator's next visit.

**The interval.** The sweep runs on a cooldown order, which needs an interval.
Its value comes from what the hypothesis measures, a ruling within days of the
last close. An evaluation takes about half an hour (fact 5), so with an
interval of one hour an evaluation is on the record within about 90 minutes of
the epic coming due when a pool slot is free. Each interval's end only starts
the next pass, and a pass that finds nothing due files nothing. A longer value
delays each evaluation by up to one interval, and a review started in that
window starts without one. A shorter value adds reads of the rig's store and
files nothing more, because a repeat pass finds the evaluation open. The
proactive scan already reads each rig's store on a shorter interval
(`orders/proactive-scan-sling.toml`).

## 2. The evaluation

**How it is filed.** The sweep files one task bead for each epic due, in the
epic's own store, and slings it to the rig's polecat pool on
`mol-polecat-report`, as the trial did. The task carries:

- a `tracks` edge onto the epic it evaluates, which ties the two together for
  the sweep, the review and the board;
- the role key `task_kind=epic-evaluation` with its matching label, the field
  the pack decides a bead's kind from (`lifecycle/lifecycle.toml`,
  `task_kind`), so that a reader tells an evaluation from a conversation, which
  also tracks the bead it is about;
- a description that names the epic and the evaluation's skill (unit 2) and
  nothing else.

The skill holds every check, and the rule that the evaluation changes nothing
else. Each trial task's description asked for parts of its own beside the
skill's reads (fact 5), and a part asked for in one description reaches that
one evaluation and is missing from the skill that a person reads and changes.
So the sweep's command writes every description the same way, and a test holds
it to the epic and the skill (unit 3).

The task is the record that the epic was evaluated. An open one is a running
evaluation, and one closed after the epic's last close is an evaluation since
that close. No key on the epic marks it, so "No status marks an epic as
reviewed" ([epics.md](../../docs/epics.md#reviewing-an-epic)) stays true. A
pass also slings an open evaluation that no live run works and nothing holds,
so an evaluation whose sling failed after its create goes on at the next pass.
[gas-city-search.md](gas-city-search.md) holds the search behind the edge, the
kind and the two writes.

**The checklist.** The evaluation's skill holds one checklist. Its items are in
working order, and each says what to read or run and what the evaluation
records for it. Every evaluation answers the items one for one, in their order,
and answers an item it could not read or run with "could not run this" and
why. The reads are a review's reads, the work itself and never a worker's
account of it. The last items are the evaluation's conclusions, which hold what
a review frames for the operator, as the trial's evaluations did (fact 5). The
items the skill starts with:

| # | Read or run | The evaluation records |
|---|---|---|
| 1 | The epic's contract keys and its notes, newest last: the filer's note on whose words each field is, each review's block with the commits its measures ran at, and each proposal recorded since | Each field as it reads, and whose words it is |
| 2 | The contract's fields: the handle, the hypothesis and the boundaries, then the closure condition and the indicators | Each field that is missing, or none |
| 3 | Each field, asking whether it would still read true if a different design landed | Each field that states a design instead of the outcome the epic seeks, or none |
| 4 | The hypothesis's signal, asking whether it could still come out wrong once the work lands, and whether it can be read soon after | What the test found |
| 5 | The boundaries of every epic not yet closed, this one included | Each boundary that takes in ground another epic owns, or none |
| 6 | Each boundary line, asking whether anyone who reads the hypothesis would mistake that work for the epic's own | Each line for work nobody would mistake for the epic's own, or none |
| 7 | The work under the epic, then each Delivery's Stories | What landed, with the commit and the PR each Story landed |
| 8 | Each landed Story's merged change, its closed bead and its PR's text | What each changed |
| 9 | Each check in the closure condition, run again | Its result, its method and the commit it ran at |
| 10 | Each measured criterion, by one method, at the latest landing's commit and at the last review's, or at main's head while nothing has landed | Both values, crediting the landed work only with its share of a change the city's other work also moved |
| 11 | Each graded criterion | Each, for the operator to grade, or that it has no way to be graded |
| 12 | The leading indicators, and the backstop that no capability is deleted to move a measure | Each as read |
| 13 | Each Delivery landed by now: its `Aim:` line, against what its landing showed | Each aim, and what its landing showed |
| 14 | The epic's other open work: each open Delivery, each member under the epic itself, and each PR in flight under either | Each, and where it stands |
| 15 | Each proposal recorded since the last review, against the answers to items 7 to 14 | Each proposal, and anything the evidence contradicts |
| 16 | The answers above | Which of the three cases holds (section 1), and what told it so |
| 17 | The answers above | One proposed ruling, with its reason and what each ruling would cost |
| 18 | The answers above | Each change to the contract it proposes, quoted whole |
| 19 | The answers above | Each judgment the operator owes, as a question |
| 20 | The answers above | What the contract lacked |

Items 1 to 15 are the reads of `converse-epic-review`'s "Read the contract and
the evidence" today, one item each, and items 16 to 20 are the evaluation's
own. The evaluation changes nothing else: no contract key, no ruling key, no
close, no filing, no gate, no priority and no park.

Nothing automated checks an evaluation against the checklist. An item skipped
is an answer missing from its place, and two readers can see it. The run's
self-review step can see it before the run closes, as self-review found a read
left undone in one of the trial's five runs (fact 5). The review that starts
from the evaluation can see it next (section 3).

**Where it is recorded.**

- The evaluation, the checklist's items answered in order, goes in the epic's
  comment thread, as an account of work (the `records` skill).
- The proposed ruling goes in the epic's notes, in the work skill's form for a
  proposal to the epic's next review, which a review already reads among the
  proposals recorded since the last review.
- The run's report goes in the task's own comment thread, and the task closes
  with the proposed ruling, in one line, as its close reason, as
  `mol-polecat-report`'s write-report step closes it with the verdict.

An evaluation is operational state for the next review. It is read at one
commit, and that review's block in the epic's notes supersedes it as the
lasting record of the ruling. So it is not a durable document in the sense of
the polecat prompt's "Filing durable documents".

**Its independence.** The evaluator built none of the work it reads, and it
proposes and never rules. "The worker that built the work never judges it"
(`converse-epic-review`) keeps a builder's account of its own work out of the
evidence. It does not keep a review from starting from an evaluator's reads,
and the review skill says so (unit 1).

**Where its procedure lives.** The operator asked of this design, in
conversation tk-s2gm620 on 2026-12-30: "Do we have a formula that runs to do
the evaluation or will it just be a custom skill or something else? If we think
of that step as a checklist, what's ensuring that it's something we can easily
update, modify and understand." A skill holds the checklist, and Gas City's
`mol-polecat-report` runs each evaluation, as it ran the trial's.

- **One home.** The evaluation's reads are a review's reads, so one file owns
  them. Each read of `converse-epic-review`'s "Read the contract and the
  evidence" becomes an item of the `epic-evaluation` skill's checklist, which
  also says where each answer goes and that the evaluation changes nothing
  else. `converse-epic-review` names the checklist for a review that starts
  with no evaluation, and for what changed since one. No other file holds a
  check, not the review skill, the task's description or a formula's steps, so
  a change to a check is a change to its item in that one file. Once the flow
  runs, the evaluator works the checklist for every epic and a review for few,
  so the items sit where they are acted on. Left in the review skill, they
  would have the evaluator follow a skill written for a sitting that gates,
  rules and writes.
- **One form.** Each item says what to read or run and what the evaluation
  records for it, and every evaluation answers the items one for one, so an
  item added, changed or removed shows in the next evaluation's answers.
- **A skill, not a formula of the pack's own.** A review that starts with no
  evaluation makes the same reads, and a review sitting follows a skill and
  runs no formula's steps (fact 13). A formula whose steps held the checks
  would leave the review skill a copy of its own to keep. `mol-polecat-report`
  gives the run its other steps: it investigates with no file changed, checks
  its findings against its task and writes the report (fact 13). Its steps name
  no skill, so the task's description is what sends the run to the checklist.
- **The move.** The section's shell blocks move unedited, and its prose is
  rewritten as the items. `tools/lint-step-text.sh` weighs a skill by its shell
  blocks and not by its prose, and a block moved unedited from one skill to
  another weighs nothing, so the move adds no procedure to a skill.

## 3. The review that starts from it

`converse-epic-review` changes in three ways (unit 1):

- **It starts from an evaluation recorded since the epic's last close.** The
  prime shows the evaluation task among the beads that track the epic, its
  proposal is in the epic's notes, and the evaluation is in the epic's comment
  thread. The sitting reads again only what changed since the evaluation's
  commit, such as a member closed or a PR landed after it, and any check whose
  reading it doubts. With no evaluation, the sitting makes the reads itself, as
  it does now.
- **It puts each of the evaluation's proposals to the operator**, quoted as the
  evaluator's proposal, so a yes covers only the words quoted. The 2026-12-29
  review left one of them unasked, and so untaken (fact 6).
- **Its record names the evaluation.** The review's block gains one line,
  `Evaluation: <the evaluation it ruled from and what it read again, or none>`.
  The closure condition reads "whether the sitting ruled from the evaluation"
  from the record, and no line holds that today (fact 8).

The unit also states the change in `docs/epics.md`'s "Reviewing an epic".

## 4. The po

`portfolio-sync` section 3, "Name the epics due a review", lists each epic
whose work has all closed with one of three readings: its evaluation's proposed
ruling and reason, `evaluation running`, or `not evaluated` with why, such as
the park, the open conversation or the ruling since its last close that holds
it back. It gives the command that
starts the review, as it does now. It reads the three from a read-only listing
of the sweep's own command, so the po and the sweep agree on the set, and the
po evaluates nothing. The operator asked for that in conversation tk-zv5m86m on
2026-12-28: "I think the PO should surface, but they shoudl already be in the
queue and analyzed so we have rich background on status, when it's in the
needs ruling state."

## 5. The board

These changes belong to What needs you (tk-99h9ijx), whose ground is what the
board marks as needing the operator, as this epic's boundaries and those of
Board UI design (tk-yhquh93) say. How each one looks is Board UI design's,
which has been parked since 2026-11-13, so until it comes forward each change
renders in the place the page already gives a row.

1. **The proposed ruling shows on the ruling row.** The row shows its latest
   evaluation's close reason, the proposed ruling in one line. Today a ruling
   row's second line is the epic's hypothesis or the Delivery's aim (`line2` in
   `services/helm/internal/rigboard/build.go`).
2. **A ruling row whose evaluation is under way counts as the city's move.** It
   counts under Needs you again as soon as the evaluation's own row leaves the
   queued group, which holds work in flight and work the city sends
   (`GroupQueued` in `services/gctk/standing/rules.go`), so an evaluation that
   stalls or fails puts the row back in front of the operator.
3. **While a review of the epic is open, the epic's ruling ask folds into the
   review's**, so one decision counts once. On 2026-12-29 the Delivery under
   review kept its ruling row beside the review's own ask.

A ruling row with no evaluation, and none under way, counts under Needs you as
it does now. That keeps the contract's backstop, "no epic leaves the board or
closes unreviewed to shorten a wait", and keeps an epic in front of the
operator while its rig's sweep is off. Here the design departs from step 3 of
the five steps proposed in tk-wmwcdlc's notes, "Only then does it enter your
queue". The operator's words asked for evaluated epics to be "already in the
queue and analyzed", and did not ask that an epic stay out of the queue until
it is.

## 6. What the design leaves out

- **A formula that files the checkpoint when a Delivery lands.** The
  Delivery-layer design (`specs/tk-wmwcdlc.1/deliveries-and-epic-checkpoints.md`,
  unit 6) named it as plausible. A landed Delivery's row is one of the ruling
  rows the sweep reads, so the sweep covers it, and a trigger on a Delivery's
  landing alone would reach 1 of the 12 rows waiting now (fact 12).
- **A verb that makes the ruling's writes.** The same design named it as
  plausible too. The records show no cost from the writes that a verb would
  remove (fact 7). The costs they show are the wait before a review and the
  reads in it.
- **A reminder based on how long something has waited.** The same design
  allowed a nudge on the age of a Delivery that has not landed, and this unit's
  bead asked whether any such nudge belongs in the flow. None is added. A
  Delivery that stalls is the po's to name at its sync, as a stalled epic is
  (section 1). For an epic that waits for its ruling, the board row shows the
  wait, a reminder by mail goes unread here (fact 11), and the epic's indicator
  "Epics whose work has all closed that wait with no evaluation, and for how
  long" is the read that notices an evaluation that never comes.
- **The sweep starting the review sitting itself.** A review already produces
  an evaluation and a recommendation at its hold. But a held sitting keeps
  running for the days the operator takes to rule, and sittings are opened by
  hand (fact 9), so the 11 rows counted on 2026-12-30 would each be a running
  sitting. An evaluation task ends its session when it is done.
- **An order that fires on each close.** Gas City tells an event order no bead,
  so it would read the store on every close in the rig and need a second order
  for the closes it missed ([gas-city-search.md](gas-city-search.md)). The
  hypothesis asks for a ruling within days, so a schedule loses nothing.

## 7. Whether an evaluation earns its place

It earns its place on what the record shows, and the claim it rests on is
untested.

In its favour, the review records put the member census, the contract's
history, re-running the checks and the writes on the mechanical side, and
whether the evidence meets the words of a check or of the hypothesis on the
judgment side (fact 7). The trial's evaluations did the mechanical part and
framed the judgment part as questions, each in one pool session of 20 to 30
minutes, and self-review caught an error in three of the five before anyone
read them (fact 5). That cost is small beside waits of 2 to 48 days, and it
moves the preparation, 31 minutes in the one timed review (fact 8), ahead of
the operator's attention.

Untested: whether a sitting rules from an evaluation. None of the four epics
evaluated ahead of a review has been reviewed, and the fifth evaluation repeats
its review's wording (fact 6).

What would tell against it:

- reviews of those four epics that gather the evidence again, or change a
  proposal for a reason the evaluation already had;
- waits that stay at weeks once the flow runs, which the closure condition's
  days measure;
- evaluations that go stale before their review, because work lands between
  the two, so that the review reads most of the evidence again.

The first reading is the first review of each of the four epics. Unit 1 goes
first, so that their records carry the line that shows it.

## Implementation units

A bead under the epic (tk-wmwcdlc.11) files each unit under Epic Checkpoints &
Features (tk-wmwcdlc) once this design is on main. Each is one reviewable
change, pack-side, and none needs a Gas City change. Each updates the central
documents its change makes stale, and a unit that adds operational surface
records its Gas City search, which [gas-city-search.md](gas-city-search.md)
starts.

| # | Unit | Section | Needs | Done when |
|---|---|---|---|---|
| 1 | **A review starts from an evaluation.** `converse-epic-review` starts from an evaluation recorded since the epic's last close, reads again only what changed since its commit, puts each of its proposals to the operator, and says that an evaluator's reads may stand because it built none of the work. A ruling that leaves the epic with no open work and no park parks it, with what releases it. The record gains the `Evaluation:` line. `docs/epics.md`'s "Reviewing an epic" states the change. | 3 | none | The skill suites pass, and the record's template carries the line. |
| 2 | **The evaluation.** The `epic-evaluation` skill holds the checklist (section 2): items in working order, each saying what to read or run and what the evaluation records for it, with each read of `converse-epic-review`'s "Read the contract and the evidence" as an item and that section's shell blocks moved unedited. It says that every evaluation answers the items one for one, "could not run this" included, where each answer goes and that the evaluation changes nothing else, and the review skill names it. `lifecycle/lifecycle.toml` adds `epic-evaluation` to `task_kind`'s vocabulary. | 2 | 1 | The skill and lint suites pass. Each of the skill's items says what to read or run and what the evaluation records for it, and the skill says that every evaluation answers them one for one, "could not run this" included. Each read of today's section is an item, the phrases `assets/scripts/epic.test.sh` pins in that section are pinned in the new skill, and no read is held in both skills. |
| 3 | **The sweep.** A command in gctk's epic domain, beside `create` and `unweighed`, files and slings the evaluation of each epic due in one rig's store (section 1), slings an open one no run works, and gives a read-only listing of each epic with the ruling ask and its evaluation's state. A cooldown order in each rig runs it hourly, with an exec line that names gctk, on the pattern of `orders/proactive-scan-sling.toml`, and the command keeps the deadline inside its order's timeout that `gctk reaction sweep` keeps (`Reactions.Sweep` in `services/gctk/reaction/sweep.go`). The command writes the task's description, which names the epic and the skill and nothing else. Before the order first runs, the trial's five tasks (fact 5) gain the edge and the kind, so the first pass counts each as the evaluation it is. | 1, 2 | 2 | Its tests, with fixtures built from real bd output, file one evaluation for an epic due and none for an epic that is parked, has an open evaluation, has one closed or a ruling recorded since its last close, or has an open conversation on it or on a member. A test compares the whole description the command writes with one that names the epic and the skill and nothing else. The order shows once per rig in `gc order list`. |
| 4 | **The po lists evaluations.** `portfolio-sync` section 3 lists each epic whose work has all closed with its reading from the sweep's listing. | 4 | 3 | The skill suites pass. |
| 5 | **The board.** The three changes in section 5, filed under What needs you (tk-99h9ijx). | 5 | 3 | Board fixtures show a ruling row with its proposal, count a row whose evaluation is under way as the city's move and one whose evaluation stalled under Needs you, and count an open review and its ruling row once. |

## What waiting costs

Until the units land:

- **Each ruling row waits with nothing behind it until someone notices it.**
  Spells start at about five a week across the city (fact 3), and each counts
  under Needs you with nothing evaluated.
- **A review still gathers its evidence from nothing**, and the four trial
  evaluations go stale as work lands after the commits they read.
- **A review held before unit 1 lands records nothing about whether it ruled
  from an evaluation**, so the first reviews of the four evaluated epics would
  give the hypothesis's signal no reading.
- **The po still names reviews due with nothing evaluated behind them**, as one
  rig's po did at its sync of 2026-12-28 (fact 4).

## Risks

- **An evaluation goes stale** when work lands between it and the review. The
  review reads again what changed since the evaluation's commit, and a close
  after the evaluation makes the epic due again.
- **A proposal can anchor the review.** The operator may take an agent's
  framing without testing it. The review puts each proposal to the operator as
  the evaluator's, quoted, and the epic's indicator "evaluations whose proposal
  the operator changed, and why" shows how often the two differ.
- **The conversation test misses a link that no edge carries.** One evaluation
  is then spent on an epic whose next work is about to be filed. The census
  holds one such case (fact 3).
- **The first pass files at once.** Each of the 7 rows with nothing evaluated
  on 2026-12-30 that has no conversation open would get an evaluation on the
  sweep's first pass, 4 of the 7 in gc-toolkit. Each rig's polecat pool queues
  them, at no cost beyond the sessions.
- **An evaluation that never finishes holds off the next one.** While no run
  works it and nothing holds it, the next pass slings it again. While a gate
  holds it, the epic's row counts under Needs you (section 5), so the operator
  meets it at their next visit to the board.
