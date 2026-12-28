---
name: Design — accept a question that recommends a close
description: The design record for tk-3d1d6p0.14, the design child of initiative tk-3d1d6p0.13 under the epic Easy approvals on the board (tk-3d1d6p0). It decides how the operator's yes to a question that recommends closing the bead it holds makes that close from Accept, on the board, through a sitting's sign-off or from the command line. A recommendation names the act a yes makes, answer, start or close, and each act is defined once in gctk's recommendation domain, which every other part asks what a yes does. It covers the acts, the record that names one, the close and its guards, Accept's one order for every act, what the other parts ask the domain, how the close reaches its writer from each caller, what each asker records, the records and the builds from before the change, what it changes in the Accept design (specs/tk-3d1d6p0.3), and the units the implementation child (tk-3d1d6p0.15) builds. Read it to approve the design at its gate, or to build one of its units.
---

# Design: accept a question that recommends a close

This is the design record for tk-3d1d6p0.14, the design child of the initiative
tk-3d1d6p0.13. The pack was read at `integration/tk-3d1d6p0.13` b02b33a46. bd is
cited by symbol at v1.4.0, the version the city runs, and Gas City by symbol at
upstream main 011548c7b8, or at a389789c52 where a section says so. The counts
read the human gates created from 2026-11-21 to 2026-12-25 in every rig's store,
and the recommendations recorded in every store on 2026-12-27.
[gas-city-search.md](gas-city-search.md) holds the search for what the design
adds.

## What the operator approves

A question that asks you to close the bead it holds, such as a report that
duplicates another, shows no Accept on the board, so even a plain yes to it
costs a conversation. This is the gap behind your question of 2026-12-21 about
why a question that recommended closing an idea had no Accept (gc-jg4qii, the
mechanik's session, 17:34Z). From 2026-11-21 to 2026-12-25 the validating closer
asked 15 questions, and 7 recommended a close. The 4 you answered waited from
3.5 hours to 15 days, and each was carried out as recommended. The other 3 have
waited since 2026-12-20.

With this design, a recommendation names the act your yes makes: answer the
question, start a formula, or close the bead. Each act is defined once, in
gctk's recommendation code, which says what a yes to it does, and the board, a
sitting's sign-off and the doctor ask that code instead of reading the record. A
close records its kind, such as a duplicate, and the bead it names. The board's
row says "After your yes: <the bead> closes as a duplicate of <the other>", and
one click answers the question and makes the close. 6 of the 7 would have
offered Accept. `gctk bead recommend --help` prints a table of the acts and the
flags each takes.

You sent the first draft back (conversation tk-j038eya, 2026-12-27). Your
inclination there was a shape that "gives clear guards, while ensuring it's also
all in one logical place to manage", with "a super simple table" of the kinds of
recommendation and the keys each takes. You then said yes to that sitting's
recommendation to re-cut the design around a named act, defined once, with the
commands kept as `recommend` and `accept`.

Call 1 is ruled. Calls 2 to 6 are the design's until you approve it, and
approving takes each recommendation:

1. **Accept makes the close in code, through acts defined once** (ruled in
   conversation tk-j038eya). It takes the abstraction path, which you said
   "needs to be done cleanly" (the mechanik's session, 2026-12-26T05:32Z),
   rather than a formula that acts as a close, which would cost a pool session
   for each close and leave the bead open until a pool ran it. The build is
   larger than the first draft's. Today's two kinds of yes move onto the
   definitions first, with no change to what either does, and the four parts
   that read the record today ask the code instead (sections 6 and 11).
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
6. **The 8 recommendations recorded today move onto named acts once, after the
   effort reaches main, and nothing keeps a second way to read a record.** Each
   is a start. From gctk's rebuild until the move runs, Accept refuses them and
   writes nothing. Their questions offer Discuss alone, or, on a board not yet
   rebuilt, an Accept whose click is refused, and the doctor says it cannot read
   them rather than asking for an arm. The other course reads a record with a
   formula and no act as a start until the move, which keeps their Accept
   through that window at the cost of a second way to read a record and a bead
   to remove it (section 9).

The Accept design's three decisions stand (section 10). Approving the design's
PR lands it on `integration/tk-3d1d6p0.13` and releases its build
(tk-3d1d6p0.15).

## 1. The acts

A recommendation names the act the operator's yes makes, and each act is one
definition in gctk's recommendation domain (`services/gctk/recommendation`). The
definition holds the whole act, and this table is the definitions:

| | `answer` | `start` | `close` |
|---|---|---|---|
| **A yes** | answers the question, and the work it holds goes on by the wait it already has | answers the question and starts a formula on the bead | answers the question and closes the bead |
| **Its keys, and their flags** | none | `formula` (`--formula`), and `vars` (`--var`), each var of it the recommender chose | `kind` (`--kind`) and `successor` (`--successor`), and `digest`, which the command computes (section 3) |
| **Record it when** | the question already holds work that goes on once it is answered, such as an arm behind it, a merge it holds or a run parked on it | a formula carries the course on, and nothing behind the question does | the course closes the bead the question holds |
| **Refused when recorded** | only by the checks of the question that every act shares | for a formula the city does not resolve or one given without a var it requires, and on a bead with a route or an arm | by each check of section 3 |
| **Accept takes it when** | its question is open and holds the bead and no other open bead | as for `answer`, and nothing but its question holds the bead, and no route or arm is on it | as for `start`, and section 3's checks and the digest still pass (section 5), and so does the writer's check, which runs from the pack's scripts directory (section 7) |
| **After your yes, the board says** | what the bead's own wait lets go on: its arm, its route, its assignee or a merge the question holds, and otherwise that nothing starts | starts `<formula>` on `<bead>` | `<bead>` closes as a duplicate of `<the other>`, or as not needed |
| **The one call that makes it** | none, since the answer is the act | `gc sling` of the formula at the bead, titled `<formula> accept:<token>`, with the acceptance's vars | the disposition writer (`bead-rehome.sh`), held to the status and assignee the live read found |
| **An acceptance left unfinished is finished by** | clearing the record | searching for the root its token titled, slinging the acceptance's vars when none landed, then lifting `hold:mayor` and clearing the record | making the close if section 3's checks still pass, and reopening the question otherwise, then lifting `hold:mayor` and clearing the record |
| **The yes carries the bead on** | no | yes | yes |

`gctk bead recommend` and `gctk bead accept` look an act up by the name the
record carries and run it through its definition. No other code reads an act's
name or keys: each part asks the domain the questions of section 6. A new act,
such as a stand-down, is one more definition, and none of those parts changes
for it. A record whose act is missing or unknown is refused, never read as a yes
that only answers (section 2).

The commands stay `recommend` and `accept`, and no `act` command is added.
Accept reads the act from the record and never from its caller, so a yes can
only make the act its question showed. The record carries no command to run,
such as a `gc sling` line, because Accept could neither check nor describe a
line it cannot read, and the board could not say what a yes to it does.

## 2. The record

`gc.recommendation` on the bead holds one object, `{sentence, question, act}`:

```json
{"sentence": "Let the review run again", "question": "tk-a1",
 "act": {"name": "answer"}}
{"sentence": "Send the fix to a polecat", "question": "tk-a1",
 "act": {"name": "start", "formula": "mol-polecat-work"}}
{"sentence": "Close it as a duplicate of tk-b2", "question": "tk-a1",
 "act": {"name": "close", "kind": "duplicate", "successor": "tk-b2",
         "digest": "<sha256>"}}
```

`sentence` is as today: what the yes does, in one line of at most 140
characters. `question` holds what today's record calls `gate`: the question, an
open human gate that holds the bead and no other open bead, which `--gate`
names. The record names it `question` so that a board or a gctk built before the
change refuses a record in this layout (section 9). `act` carries its act's name
and the keys that act takes, and no others. The domain decodes a record through
its act's definition, and refuses a record with no `act`, a field other than
`sentence`, `question` and `act`, a name no definition holds, a key the act does
not take, and a key it requires that is missing. Every reader gets a refused
record as an error, as it gets a record that does not decode today: Accept
refuses it and writes nothing, the board offers Discuss alone, and the
sign-off's `--accept` stops before its first write.

`gc.acceptance` on the question records `{token, act}`, the act as it was
accepted, with a start's vars merged with those its caller settled. A finish
reads the act from there, never from the record or its caller.

An asker records with `--act` and the act's keys as their flags:

```bash
gctk bead recommend <bead> --gate <gate> --sentence "<what your yes does>" \
  --act answer
gctk bead recommend <bead> --gate <gate> --sentence "<what your yes does>" \
  --act start --formula <name> [--var <key>=<value>]...
gctk bead recommend <bead> --gate <gate> --sentence "<what your yes does>" \
  --act close --kind <kind> [--successor <bead>]
```

The command refuses, before it reads anything, a call with no `--act`, a name no
definition holds, and a flag the named act does not take. `--kind` and
`--successor` are the disposition writer's own flags. cobra's flag groups
constrain flags by which of them are present, never by another flag's value, so
the definition checks its own flags (gas-city-search.md, section 4).

`gctk bead recommend --help` prints the acts as a table built from the
definitions: each act's name, its flags, when to record it and what a yes does.
Each place that teaches recording points at that table rather than restating it
(section 11).

## 3. The close

The close act's keys:

- `kind` is a kind the disposition writer takes: re-homed, folded,
  fixed-upstream, duplicate or not-needed.
- `successor` is the bead the close names. Under not-needed it is the
  evidence that ruled the bead out, and it defaults to the question, which
  carries your answer, as in `stand-down.sh`.
- `digest` is a digest of the bead's title, description, notes and comments when
  the close was recorded (section 5). The command computes it.

Recording a close keeps the checks of the question that every act shares, and
refuses the bead unless:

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

## 4. Accept

Accept takes every act in one order, under the bead's acceptance lock
([warrants.md](../../docs/warrants.md#accepts-lock)):

1. **The live read.** The act's check at the yes, which the board's offer calls
   too. A refusal here writes nothing, and the question stays open.
2. **The acceptance,** recorded on the question with its token and its act.
3. **The answer,** `ruled: accepted: <sentence> accept:<token>`, and the read
   of which answer the question took.
4. **The act's call.** An answer has none. A start slings its formula. A close
   runs the disposition writer, held to the status and the assignee the live
   read found (`--if-status`, `--if-assignee`), with a note that names the
   acceptance and its sentence. The writer's close refuses a bead an open gate
   holds (the header of `bead-rehome.sh`), so the close follows the answer, as
   it does in `stand-down.sh`.
5. **The act's finish,** as section 1 gives it.

A start or a close that does not land reopens the question, and the click's
answer names what refused it. The writer refuses when its evidence fails, when
the bead's status or assignee changes between the live read and the close, and
when another writer holds its store's record lock. Accept runs the writer with a
wait for that lock shorter than the board route's limit on a call
(`PR_RECORD_LOCK_WAIT_SECS` in `bead-rehome.sh`, `DefaultTimeout` in
`services/helm/internal/verbs/actuate.go`), so a held lock refuses the close
rather than ending Accept partway.

An acceptance left unfinished, its question answered under Accept's token and
its bead still open, is finished by the next Accept under that token, which
makes the close if the checks of section 3 still pass and reopens the question
otherwise. The digest does not stop a finish, because your yes was given against
the bead as it then stood. A close that landed before its clear leaves the
record on a closed bead, where it is inert: Accept and the board refuse a closed
bead, and an Accept that names the question finds no open bead behind it
(`Subject` in `services/gctk/recommendation/subject.go`).

The board does not run the writer's check on each render. A close the writer
has come to refuse since the record was written shows Accept until a click
reports the refusal, at once, and leaves the question open for Discuss.

## 5. Each guard and the failure it prevents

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
the sign-off writes anything, names none today, and unit 2 has it name the
conversation too.

## 6. What the other parts ask the domain

The offer, which Accept's live read, its dry run (`gctk bead accept --dry-run`)
and the board's document share, carries the domain's answers:

- **Whether Accept takes the recommendation now** (`takes`, and `refused` when
  it does not), as today.
- **What a yes does** (`after_yes`): the act's line from section 1. It takes the
  place of `lets_go_on`, which said what a yes with no formula lets go on and
  was empty beside a formula.
- **Whether the yes carries the bead on** (`carries_on`): true where Accept
  makes the bead's next step itself, a start or a close, so the bead needs no
  arm of its own and nothing but its question may hold it at the yes. An answer
  leaves the next step to the bead's own wait.

Each part that reads the record today asks one of them instead:

| Part | What it reads today | What it asks instead |
|---|---|---|
| A sitting's sign-off (`assets/scripts/converse-signoff.sh`) | `.recommendation.formula` from Accept's dry run, to refuse `--accept` when the ruling leaves the subject waiting on work, and to say what it took | `carries_on`, to refuse `--accept` beside such a wait, and `after_yes`, to say what the yes did |
| The board's document and row (`services/helm/internal/rigboard/accept.go`, `services/helm/web/src/rigboard/rows.tsx`) | the formula and `lets_go_on`: the row says what a yes lets go on only beside a recommendation with no formula, and the button's title names the formula | `after_yes`: the row says "After your yes: <after_yes>" for every act, and the button's title says the same. The document's `Accept` carries `after_yes` in place of `formula` and `lets_go_on`. |
| gctk's own commands (`services/gctk/internal/cli/bead_recommend.go`) | the formula, to word what `recommend` recorded and what `accept` did | the act's line |
| The doctor check for blocked work with no dispatch path (`doctor/check-blocked-work-armed/run.sh`) | an open question and a formula in Accept's dry run, to pass a bead held by a question under a situation key other than `conversation.*`, `first-reaction` and `validate-close` | an open question and `carries_on`, so a bead whose yes carries it on owes no arm, a start's as today and a close's too |

The first reaction's recommend exit (`services/gctk/reaction/dispose.go`)
records its start through the start act's definition, as it records through the
domain today.

## 7. How the close reaches its writer from each caller

Accept runs the disposition writer through gctk's script call, which runs the
script from the directory `GCTK_SCRIPTS_DIR` names and refuses when it names
none (`City.Script` in `services/gctk/internal/gascity/gascity.go`). Each caller
hands gctk that directory:

| Caller | How gctk gets the pack's scripts directory | The test |
|---|---|---|
| The board's Accept (`services/helm/internal/verbs/actuate.go`) | The actuator runs `gctk bead accept` with `GCTK_SCRIPTS_DIR` set to the directory of the `gc-helm.sh` it resolved, unless the service's own environment names one. The board's launcher names that script as its own sibling in the pack (`GC_HELM_OPEN_TOOL` in `assets/scripts/gc-helm-svc.sh`), and Gas City hands a service no pack directory (gas-city-search.md, section 5). | The actuator's test runs a stub gctk from a service environment with no `GCTK_SCRIPTS_DIR`, and the stub sees the resolved script's directory. |
| A sitting's sign-off (`assets/scripts/converse-signoff.sh`) | The sign-off passes its own directory on its dry run and on Accept, as it does today. | The sign-off suite takes a close through `--accept`, and its Accept runs a stand-in writer from that directory. |
| The command line, from a skill or a formula step | Each block that records a close or runs `gctk bead accept` passes `GCTK_SCRIPTS_DIR="$(gc <binding> scripts-dir)"`, as the work skill's Accept block does today. | A command test runs `gctk bead accept` on a close with no `GCTK_SCRIPTS_DIR`, and it refuses and writes nothing. |

The live read runs the writer's check, so a close with no scripts directory is
refused there, before the acceptance or the answer, by a message that names
`GCTK_SCRIPTS_DIR`. `gctk bead recommend --act close` runs the same check and
refuses the same way. So no caller answers a question it then cannot close. An
answer and a start need no scripts directory, as today.

The writer stays the script every close in the city goes through. Moving it into
gctk would be a domain move of its own, which no bead carries, and the board
needs only the directory.

## 8. Who records a close

| Asker | Where it asks | When it records a close |
|---|---|---|
| The validating closer | Step 2b of `mol-validate-close` | When its ask's one course is a close it may not make itself at 2a, such as a duplicate or a close as not needed that is your call. Its own close at 2a is unchanged. |
| An agent that asks through the waits skill | `human-gate.sh`, under the skill's "Wait on a person" | When its course closes the bead the question holds. A course that stands work down or retires a PR records none. |
| A first reaction | Its exits, in the proactive prompt | Never. A close it proposes is its close exit to the validating closer, including a close whose call is yours, which the closer puts to you with the close recorded. A close is never its recommend, so it no longer recommends `mol-validate-close`. |

Each records the close with `--act close` (section 2). Every other asker records
as the Accept design's section 6 says, naming the act its course takes.

One open question in another rig's store is a first reaction's, filed before
this design, whose record names `mol-validate-close` as the formula a yes starts
on the bead it holds (tk-3d1d6p0.14's notes name both). Its record moves onto a
start of that formula (section 9). Your yes starts the validating closer, which
closes the bead itself when the no-work conclusion holds, and otherwise asks you
again, then with the close recorded, so that second question costs a click.

## 9. The records and the builds from before the change

On 2026-12-27, 8 open beads carried a recommendation, read in every rig's store
and the city's. Each names a formula, `mol-polecat-work` on 7 and
`mol-validate-close` on 1, none is a sentence alone, and none of their questions
is mid-acceptance. One closed bead carries one too.

They move once. The build files a store-only follow-up, armed to start once the
effort's PR reaches main (the landing, tk-3d1d6p0.13), as the Accept design's
one data move was (tk-3d1d6p0.9). It first checks that the city runs the
change's gctk, whose `gctk bead recommend --help` prints the acts, since today's
gctk refuses a record in the new layout. It then rewrites each open bead's
record that names no act onto the act its fields name: a formula onto `start`
with its vars, and a sentence alone onto `answer`, which is what today's Accept
makes of it. It clears the record from each closed bead that carries one. The
follow-up reads the records when it runs, so it carries those recorded after
this count too.

Until the move, the domain refuses a record with no act (section 2). Accept
refuses it and writes nothing, a board built with the change offers Discuss
alone on its question, the sign-off's `--accept` stops before its first write,
and the doctor check says it could not read the offer, without saying to arm
the bead. The domain keeps no second way to read a record. Reading a record
with a formula and no act as a start until the move would keep Accept on those
questions through that window, at the cost of a second reader in the domain
and a bead to remove it.

The parts do not take the change at one moment. The pack's scripts and skills
are read from the checkout as soon as it moves. gctk takes the change at the
next pass of its build order (`orders/gctk-build.toml`), the board at the next
pass of its own (`orders/helm-build.toml`), and a build that fails keeps the
binary that was serving. The board words a row through the recommendation code
built into it, while its click runs the city's gctk (`resolveGctk` in
`services/helm/internal/verbs/actuate.go`). So for a while a part that runs the
code from before the change works beside one that runs the change. No such
pairing makes an act its row does not show. In each, the two parts agree on what
a yes does, or one of them refuses and nothing is written:

| Running | It meets | What happens |
|---|---|---|
| A board built before the change, beside the change's gctk | a record in the new layout | Today's decoder ignores a field it does not know and refuses a record that names no `gate` (`Of` in `services/gctk/recommendation/recommendation.go`), and the board gives a record it refuses no offer (`Offers` in `services/gctk/listing/recommendation.go`). The record names no `gate`, so its question offers Discuss alone. Were the field still `gate`, that board would offer Accept on a start with the line "nothing starts" while its click started the formula. |
| The same board | a record the move has not reached | The board offers Accept, worded as today, and its click runs the change's gctk, which refuses the record and writes nothing. The click's answer says why, and the question stays for Discuss. |
| The change's scripts, beside a gctk built before the change | Accept's dry run, which carries no `carries_on` | The sign-off and the doctor check take a dry run with no `carries_on` as an offer they could not read. The sign-off's `--accept` stops before its first write, and the doctor check says it could not read the offer, without saying to arm the bead. Today's gctk refuses `--act` as a flag it does not know, so a block that records a recommendation fails, and its question stays a conversation. |
| A board built with the change, beside a gctk built before it | a record the move has not reached | The board refuses the record and offers Discuss alone. No record in the new layout exists yet, since only the change's gctk writes one. |

The decoder's refusal of a field, an act or a key it does not take (section 2)
closes the same window at a later change that adds one: a board built before
that change refuses the records that use it.

An acceptance left unfinished across the change records no act, so its finish
refuses it and names the reopen and the Accept that take it again, as a finish
does today when the question records no input for its token (`recorded` in
`services/gctk/recommendation/accept.go`). None is unfinished now.

## 10. What this changes in the Accept design

The Accept design's three decisions stand. Accept acts only on a recorded
recommendation, and every act is recorded, never read from the question's words.
A yes with one change stays a conversation. A sentence alone is still accepted,
as the `answer` act, which its record now names.

- **Section 1** gave the record `{sentence, formula, vars, gate}` and said a
  recommendation names no kind of act. That shape came from conversation
  tk-dix3dhk (closed 2026-12-15), which asked why the design then had four acts.
  The record now names one of three acts, each defined once (sections 1 and 2),
  and a stand-down or a retirement would become acceptable as an act of its own,
  since Accept refuses a formula beside an arm.
- **Section 3's** Accept takes every act in one order, and `gc.acceptance`
  records the act it makes in place of a formula and its vars.
- **Section 4's** refusal of a route or an arm beside a formula is the start's
  check, and the close's checks stand beside it.
- **Section 5's** line beside a recommendation with no formula is said for every
  act, from the act's definition.
- **Section 6's** validating closer, which recorded nothing for a close as not
  needed, records the close.
- **Section 9's** first indicator counts a close accepted from the board as a
  plain yes from the board. Its second counts a close as landed when the bead
  closed under the acceptance's note. The checkpoint still counts the answers
  that stood work down or retired a PR, which tells whether those acts are
  worth building.

## 11. Units

The implementation child, tk-3d1d6p0.15, builds three units, in order. No script
grows past a fix in place, and the deletion schedule names no stage
([built-once-target.md](../../docs/built-once-target.md#the-deletion-schedule)),
so no file the units change is retiring.

1. **The acts, defined once, with today's two.** In
   `services/gctk/recommendation`: the definitions of `answer` and `start`, the
   record and `gc.acceptance` of section 2 with the decoder's refusals,
   `recommend` and `accept` running every act through its definition, and the
   offer's `after_yes` and `carries_on`. `gctk bead recommend` takes `--act`,
   and its help prints the table from the definitions. The first reaction's
   recommend exit records its start through the definition. The parts of section
   6 ask the domain: the sign-off, the board's document and row, with `LetsGoOn`
   and `lets_go_on` renamed `AfterYes` and `after_yes`, the doctor check, and
   gctk's own printouts. Each reader of the record's `gate`, such as the
   sign-off's reads of the dry run, reads `question`. The sign-off and the
   doctor check take a dry run with no `carries_on` as one they could not read
   (section 9), and each one's suite gains a case whose dry run is one today's
   gctk printed. Its PR shows section 9's first row on the code the board runs
   until the effort lands: in a scratch worktree of the default branch,
   `Offers` gives no offer to a record of each act the unit defines, as the
   change's `gctk bead recommend` writes it.
   It changes nothing either act does: each test of what a
   yes to an answer or a start does still passes, with its records and calls in
   the new layout. Each block that records a recommendation passes `--act` and
   points at the help's table: `mol-validate-close` step 2b, the waits skill's
   "Wait on a person" and its `approval.md`, and the review-ruling skill's
   question. It updates the key registry, the Question row of
   docs/bead-standing.md, and each page this lists where the page describes the
   record or what a yes does. It files the follow-up of section 9.

   ```bash
   git grep -n -E 'gc\.recommendation|gc\.acceptance|bead recommend|bead accept|lets_go_on' \
     -- . ':!specs/' ':!generated/'
   ```

2. **The close.** The `close` act's definition in the recommendation domain: its
   keys and the checks of section 3, its check at the yes with the digest, its
   line, its call through the disposition writer and its finish (section 4). The
   sign-off's dry run names its conversation, so a sitting's yes is not held to
   the digest (section 5). The board's actuator hands gctk the pack's scripts
   directory (section 7). Its tests run on the fake gc, and the writer's answers
   they stand in for are taken from its real output. The actuator's test runs
   from a service environment with no `GCTK_SCRIPTS_DIR`. The sign-off suite
   takes a close through `--accept`, and a command test runs `gctk bead accept`
   on a close with no scripts directory (section 7). The doctor check's suite
   gains a bead held by a question under a situation key other than
   `conversation.*`, `first-reaction` and `validate-close`, whose recommendation
   records a close and which the check passes, beside one whose recommendation
   is an answer and which carries no arm, which it reports. Its PR runs unit
   1's check of section 9's first row on a close record too. It updates the
   Close-with-successor row of docs/authority-map.md, which gains Accept on the
   operator's yes as a caller.
3. **The askers' guidance:** step 2b of `mol-validate-close`, the waits skill's
   "Wait on a person", and the proactive prompt's recommend and close exits,
   each as section 8 says, with each pointing at the help's table for what its
   yes does. It removes the Debt entry this design adds to docs/architecture.md.
