---
name: Design — accept a question that recommends a close
description: The design record for tk-3d1d6p0.14, the design child of initiative tk-3d1d6p0.13 under the epic Easy approvals on the board (tk-3d1d6p0). It decides how the operator's yes to a question that recommends closing the bead it holds makes that close from Accept, on the board or through a sitting's sign-off. It covers the approach, the close a recommendation records, Accept's close and the guards that keep a yes from letting held work go on, the re-check at the yes, what each asker records, what becomes of the questions already open, what it changes in the Accept design (specs/tk-3d1d6p0.3), and the units the implementation child (tk-3d1d6p0.15) builds. Read it to approve the design at its gate, or to build one of its units.
---

# Design: accept a question that recommends a close

This is the design record for tk-3d1d6p0.14, the design child of the initiative
tk-3d1d6p0.13. The pack was read at `integration/tk-3d1d6p0.13` b02b33a46. bd
is cited by symbol at v1.4.0, the version the city runs, and Gas City by symbol
at upstream main 011548c7b8. The counts read the human gates created from
2026-11-21 to 2026-12-25 in every rig's store.
[gas-city-search.md](gas-city-search.md) holds the search for what the design
adds.

## What the operator approves

A question that asks you to close the bead it holds, such as a report that
duplicates another, shows no Accept on the board, so even a plain yes to it
costs a conversation. A yes to a recommendation can start a formula or let the
work its question holds go on, and neither closes the bead. This is the gap
behind your question of 2026-12-21 about why a question that recommended
closing an idea had no Accept (gc-jg4qii, the mechanik's session, 17:34Z).
From 2026-11-21 to 2026-12-25 the validating closer asked 15 questions, and 7
recommended a close. The 4 you answered waited from 3.5 hours to 15 days, and
each was carried out as recommended. The other 3 have waited since 2026-12-20.

With this design, the asker records the close: its kind, such as a duplicate,
and the bead it names. The board's row says "After your yes: <the bead> closes
as a duplicate of <the other>", and one click answers the question and makes
the close through the disposition writer (`bead-rehome.sh`), which makes every
such close today. 6 of the 7 would have offered Accept.

These calls are the design's until you approve it, and approving takes each
recommendation:

1. **Accept makes the close itself.** You framed the choice as "whether this is
   just a formula that acts as a close, or we need to figure out how to
   abstract it cleanly", and said the abstraction "needs to be done cleanly"
   (the mechanik's session, 2026-12-26T05:32Z). Recommended: a recommendation
   names its act, a formula to start or a close to make, and Accept makes
   either one under the guards it has today. It ships code in gctk's
   recommendation domain and no new script, metadata key, formula or agent
   step, and the close lands in your click (section 1). A formula that acts as
   a close leaves Accept as it is, but Gas City runs every formula step in an
   agent's session. Each close then costs a pool session, the bead stays open
   until a pool runs it, a close the writer refuses comes back later as a new
   question, and a pool worker gains a step that closes a bead under any kind.
2. **Closes only, on a bead nothing else would carry on.** The bead passes the
   no-work test a sitting's own close applies, carries no arm or route, and
   under a not-needed close has nothing waiting on it. None of the 7 failed
   these. Standing work down and retiring a PR stay conversations. Covering
   them puts a PR's close on GitHub into a click, for answers that never came
   as one course an asker could record: each of the 12 such answers in the
   window answered a choice among courses, a question code filed, or a course a
   sitting proposed.
3. **Accept re-checks the bead at your yes, and a bead changed since the close
   was recorded goes back to a conversation.** No agent reads the bead between
   your yes and the close, and a question can wait 15 days. The cost is a
   digest of the bead in the record, and none of the 7 changed while it
   waited. Without it, a note left during the wait saying the bead is still
   needed reaches no one, and nothing would notice the close.
4. **The questions already open stay as they were asked.** The 3 waiting closes
   keep their conversation. The one open question whose first reaction named
   `mol-validate-close` as the formula a yes starts keeps it: your yes there
   still starts the validating closer, which closes the bead or asks you again
   with the close recorded. Giving the 3 an Accept takes a follow-up armed on
   this work's landing on main, and three recommendations written from another
   agent's prose.
5. **The validating closer and an agent asking through the waits skill record a
   close, and a first reaction records none.** A first reaction sends a close
   to the validating closer, which makes it or asks you with it recorded.
   Letting a first reaction ask you skips the closer's check, and brings you
   closes the closer would have made without you.

The Accept design's three decisions stand (section 7). Approving the design's
PR lands it on `integration/tk-3d1d6p0.13` and releases its build,
tk-3d1d6p0.15.

## 1. The approach

### A recommendation names its act (recommended)

A recommendation names the act a yes makes. `formula` starts a formula, as
today, and `close` makes a close. Accept makes either act under its guards of
today, and the act decides only which writer it calls: `gc sling` for a start,
the disposition writer for a close. What keeps it clean:

- **One record, at most one act.** A record names a formula, a close, or
  neither. One that names neither is a sentence alone, whose yes only answers
  the question.
- **One Accept.** The acceptance lock, the token, the answer before the act,
  the read of which answer the question took, the reopen when the act does not
  land, the finish of an acceptance left unfinished, and the clear last are
  the same for both acts.
- **One reader.** Accept's live read and the board's row both take the offer
  from the one function in gctk's recommendation domain, so the board offers a
  close only where Accept would take it.
- **Nothing else learns the acts.** Each asker records through
  `gctk bead recommend`, and the board and a sitting's sign-off call Accept.
- **No new script, metadata key, bead kind, formula, order or agent step.**
  Accept runs the disposition writer unchanged, through the runtime's script
  call, as gctk runs `human-gate.sh`.

An act is never a command the record carries. A new act is code in the
recommendation domain, composed from the writer that already makes it, with
its own guards. A stand-down or a PR's retirement would be one, if the epic's
checkpoint finds such answers worth it (section 7).

It asks a close act in gctk's recommendation domain, two flags on
`gctk bead recommend`, a line on the board, and guidance in the three askers'
steps and prompt (section 8). It serves the foundation's "Code does what needs
no judgment": your yes is the judgment, and a close needs none after it.

### A formula that acts as a close

One new formula, whose one step runs the disposition writer with the kind and
successor its vars carry. A recommendation names that formula and its vars,
and Accept, the record's shape and the board stay as they are. It revisits
nothing in the Accept design, whose section 1 named a formula as how a
stopping yes would become acceptable.

It asks an agent for each close. Gas City's orchestrator runs only control
beads, which a formula cannot author, and every authored step is an agent's
work (gas-city-search.md, section 1). The cheapest polecat sessions measured
in this city cost about 0.6 million tokens and a minute and a half each
(sitting tk-9p5oh6j, 2026-11-15). The bead stays open, its question answered,
until a pool in its rig claims the step, and later when that pool is
suspended. A close the writer refuses at run time is a decline, which files a
second question for the same yes. A pool worker gains a step that closes a
bead under any kind, where the authority map lets a polecat close one only as
a duplicate (the Close-with-successor row of docs/authority-map.md). It also
cannot carry a stand-down later: Accept refuses a formula on a bead with an
arm, and a declined run's work is armed behind its question.

## 2. The close a recommendation records

The record, `gc.recommendation`, gains `close`, which no record with `formula`
or `vars` carries:

- `kind` is a kind the disposition writer takes: re-homed, folded,
  fixed-upstream, duplicate or not-needed.
- `successor` is the bead the close names. Under not-needed it is the
  evidence that ruled the bead out, and it defaults to the question, which
  carries your answer, as in `stand-down.sh`.
- `digest` is a digest of the bead's title, description, notes and comments
  when the close was recorded (section 4).

An asker records it with the command it records with today:

```bash
gctk bead recommend <bead> --gate <gate> --sentence "<what your yes does>" \
  --close <kind> [--successor <bead>]
```

The command keeps its checks of the question and its refusal of a formula
beside a route or an arm. For a close it refuses `--formula` and `--var`, and
it refuses the bead unless:

- it passes the no-work test a sitting's own close applies (the
  Close-with-successor row of docs/authority-map.md): no PR record that has not
  merged, no work it recorded, no assignee, and not a step or a workflow root;
- it carries no arm and no route;
- nothing but its question holds it, as `gctk bead holds` reads it, since the
  writer's close refuses a bead a live blocker holds;
- under not-needed, no open bead waits on it;
- the disposition writer's own check passes (`bead-rehome.sh --check`), which
  reads the kind's evidence and the bead's waiters and writes nothing.

A refusal names what refused, and the asker's question stays a conversation.
Of the 7 closes in the window, the writer's check would have refused one,
ss-y6ytl, which a `tracks` edge joined to the bead it duplicated, since bd keeps
one edge per pair of beads. Its sitting removed that edge by hand before the
close.

## 3. Accept's close

Accept takes a close in the order it takes a start, under the bead's
acceptance lock ([warrants.md](../../docs/warrants.md#accepts-lock)):

1. **The live read.** The offer refuses by the checks of section 2 and by the
   digest (section 4), and Accept runs the writer's check. A refusal here
   writes nothing, and the question stays open.
2. **The acceptance,** recorded on the question with its token and the close.
3. **The answer,** `ruled: accepted: <sentence> accept:<token>`, and the read
   of which answer the question took.
4. **The close,** by the disposition writer, held to the status and the
   assignee the live read found (`--if-status`, `--if-assignee`), with a note
   that names the acceptance and its sentence. The writer's close refuses a
   bead an open gate holds (the header of `bead-rehome.sh`), so the close
   follows the answer, as it does in `stand-down.sh`.
5. **The finish,** as for a start: the lift of `hold:mayor`, then the clear of
   the record.

A close that does not land reopens the question, and the click's answer names
what refused it. The writer refuses when its evidence fails, when the bead's
status or assignee changes between the live read and the close, and when
another writer holds its store's record lock. Accept runs the writer with a
wait for that lock shorter than the board route's limit on a call
(`PR_RECORD_LOCK_WAIT_SECS` in `bead-rehome.sh`, `DefaultTimeout` in
`services/helm/internal/verbs/actuate.go`), so a held lock refuses the close
rather than ending Accept partway.

An acceptance left unfinished, its question answered under Accept's token and
its bead still open, is finished by the next Accept under that token, which
makes the close if the checks of section 2 still pass and reopens the question
otherwise. The digest does not stop a finish, because your yes was given
against the bead as it then stood. A bead the close already reached is only
finished.

The board does not run the writer's check on each render. A close the writer
has come to refuse since the record was written shows Accept until a click
reports the refusal, at once, and leaves the question open for Discuss.

## 4. Each guard and the failure it prevents

The guards Accept keeps for a start stand for a close (the Accept design's
section 4). These are the close's own.

| Guard | The failure it prevents | Why once is too many | What would notice it |
|---|---|---|---|
| No arm and no route, read at the record and again under the lock | The answer frees the bead to its arm or its route's pool, which starts work on it beside the close. A declined run arms its re-sling behind its question (`await-ruling.sh`). | A run starts on a bead you closed, and may push a branch and open a PR for it. | Nothing until that run fails or its PR reaches review. |
| The no-work test | A close leaves the bead's PR open, or closes work an agent holds. The writer does not bar its judgment kinds on a PR that has not merged. | The landing order records a PR's end only on a bead that is not closed, so the PR stays open with nothing to land or retire it, and a merge by hand lands work you closed. | Nothing in the city. The doctor check for a closed anchor accepts a disposition as its end (`doctor/check-closed-implies-landed`). |
| Under not-needed, nothing waiting on the bead | The close ends the waits on the bead, since nothing carries its work, and each bead that waited goes ready without it. Under the other kinds the writer moves each wait onto the successor. | Work starts without the input it waited for. | Nothing. The waiting bead reads ready. |
| The digest, on the board | The bead changed after the close was recorded, such as a note that it is still needed, and your yes closes it on the reasons the question gave. | The bead closes against what it now says, and no agent reads it between your yes and the close. | Nothing. |
| The close held to the live read's status and assignee, after the answer and under the lock | A claim or a placement lands between the answer and the close. Placement and a first reaction's exit take the same lock (`place/place.go`, `reaction/dispose.go` in `services/gctk`) and refuse while Accept holds it, and the writer refuses a claim. | The close lands under an agent's claim. | Accept's answer names the refusal, and the question is back on the board. |

A sitting's sign-off takes a close that the digest refuses on the board, since
you gave that yes in the conversation, having read the bead. The sign-off names
its conversation to Accept today (`--conversation` in
`assets/scripts/converse-signoff.sh`). Its dry run, which reads the offer before
the sign-off writes anything, names none today, and unit 1 has it name the
conversation too.

## 5. The board

The row's line after your yes, which today says what a sentence alone lets go
on, says the close: "<the bead> closes as a duplicate of <the other>", or
"<the bead> closes as not needed" under not-needed. Accept's button title says
the same. The line comes from the offer, as it does today, and its field,
`LetsGoOn` in the offer and `lets_go_on` on the board's document, is renamed
`AfterYes` and `after_yes`, for what it now says.

## 6. Who records a close

| Asker | Where it asks | When it records a close |
|---|---|---|
| The validating closer | Step 2b of `mol-validate-close` | When its ask's one course is a close it may not make itself at 2a, such as a duplicate or a close as not needed that is your call. Its own close at 2a is unchanged. |
| An agent that asks through the waits skill | `human-gate.sh`, under the skill's "Wait on a person" | When its course closes the bead the question holds. A course that stands work down or retires a PR records none. |
| A first reaction | Its exits, in the proactive prompt | Never. A close it proposes is its close exit to the validating closer, including a close whose call is yours, which the closer puts to you with the close recorded. A close is never its recommend, so it no longer recommends `mol-validate-close`. |

Every other asker records as the Accept design's section 6 says.

One open question in another rig's store is a first reaction's, filed before
this design, whose record names `mol-validate-close` as the formula a yes
starts on the bead it holds (tk-3d1d6p0.14's notes name both). It stays as
recorded. Your yes starts the validating closer, which closes the bead itself
when the no-work conclusion holds, and otherwise asks you again, then with the
close recorded, so that second question costs a click.

## 7. What this changes in the Accept design

The Accept design's three decisions stand. Accept acts only on a recorded
recommendation, and a close is recorded, never read from the question's words.
A yes with one change stays a conversation. A sentence alone is still
accepted.

- **Section 1** said a recommendation names no kind of act, and that a formula
  is how a yes that stops work would become acceptable. A recommendation now
  names its act, a start or a close. A stand-down or a retirement would become
  acceptable as an act of its own, since Accept refuses a formula beside an
  arm.
- **Section 4's** refusal of a route or an arm beside a formula extends to a
  close, with the no-work test and the waits a not-needed close ends.
- **Section 6's** validating closer, which recorded nothing for a close as not
  needed, records the close.
- **Section 9's** first indicator counts a close accepted from the board as a
  plain yes from the board. Its second counts a close as landed when the bead
  closed under the acceptance's note. The checkpoint still counts the answers
  that stood work down or retired a PR, which tells whether those acts are
  worth building.

## 8. Units

The implementation child, tk-3d1d6p0.15, builds three units. No script grows,
and the deletion schedule names no stage
([built-once-target.md](../../docs/built-once-target.md#the-deletion-schedule)),
so no file the units change is retiring.

1. **The close act,** in `services/gctk/recommendation` and gctk's bead
   commands: the record's `close`; `--close` and `--successor` on
   `gctk bead recommend`, with the checks of section 2; Accept's close, its
   reopen and its finish; the offer's refusals, digest and line after your yes.
   Its tests run on the fake gc, and the writer's answers they stand in for are
   taken from its real output. It updates the Accept section of
   docs/human-engagement.md and three rows of the authority map:
   Close-with-successor, which gains Accept on the operator's yes as a caller,
   Record a recommendation, and Take a recommendation. The sign-off's dry run
   names its conversation.
2. **The board,** in `services/helm`: the line after your yes and the button's
   title, from the offer, with the field renamed. It updates the Question row
   of docs/bead-standing.md, which says what Accept does from the row.
3. **Guidance:** step 2b of `mol-validate-close`, the waits skill's "Wait on a
   person", and the proactive prompt's recommend and close exits, each as
   section 6 says. It removes the Debt entry this design adds to
   docs/architecture.md.
