---
name: Design — accept a question's one recommendation from the board
description: The design record for tk-3d1d6p0.3, the design child of initiative tk-3d1d6p0.2 under the epic Easy approvals on the board (tk-3d1d6p0). It decides the recommendation any agent records on a bead (one sentence, and the formula a yes starts), what ends one, the Accept that answers its question and starts that formula from the board, the guidance that tells each agent that asks when to record one, why each question that code files alone stays a conversation, the failure each guard prevents, the epic's two open questions, how its indicators are read, and the units the implementation child (tk-3d1d6p0.4) builds. Read it to approve the design at its gate, or to build one of its units.
---

# Design: accept a question's one recommendation from the board

This is the design record for tk-3d1d6p0.3, the design child of the initiative
tk-3d1d6p0.2. The pack was read at main c1dcffeefe. bd is cited by symbol at
v1.4.0, the version the city runs, and Gas City by symbol at upstream main
796fdf1c36. The counts read the human gates created from 2026-11-13 to
2026-12-13 in every rig's store and the city's, 192 in all.
[gas-city-search.md](gas-city-search.md) holds the search for the surface the
design adds, and the record of the Gas City fault that Accept's read of what
holds a bead works around.

## What the operator approves

Today every question that waits on you is answered in a conversation, even a
plain yes. One kind of question can be accepted: a first reaction's
recommendation of a formula, and only a sitting's sign-off or a command typed
by hand takes it, because the board has had no Accept since the old board
went. Only a first reaction can record a recommendation, and none of the
questions that the review run, the merge path or the patrols file carries one.

With this design, any agent that asks you something with one course records
it on the bead: one sentence that says what your yes does, and the formula
your yes starts. Where the question already holds work that goes on once you
answer, such as a review that runs again or a confirmation, the agent records
the sentence alone. The board shows that sentence with an Accept button beside
Start the conversation, and one click answers the question with your yes and
starts the formula. A question with several options, or none, keeps only the
conversation. A first reaction, the run the proactive pool makes on arriving
work, is one of the agents that record a recommendation, at its recommend
exit, and no question that code files with no agent present gets one.

What the design adds, each part with its reason:

1. **A recommendation on the bead, `gc.recommendation`:** the sentence, the
   formula, any var of the formula that the recommender chose, and the
   question it answers. It takes the place of `gc.recommended_formula`, which
   holds only a formula's name. The board needs the sentence to show you what
   your yes does, and naming the question ends a recommendation when its
   question is answered another way. 33 closed beads still carry the old key,
   because every path that answers a question had to remember to clear it.
2. **`gctk bead recommend`**, the one command any agent records with. Today
   only a first reaction's exit records a recommendation, and that exit also
   disposes of the bead.
3. **Accept on the board:** a button and its route, `POST /helm/accept`. It
   runs today's Accept, which moves out of the first reaction's domain as
   `gctk bead accept` and takes the question that any bead's recommendation
   names. Beside a recommendation with no formula, the row also says what
   your yes lets go on, because nothing reads the sentence (decision 3).
4. **Guidance:** each agent that asks you something is told, in its own
   skill, prompt or step, when to record a recommendation and when to record
   none.

Each guard Accept keeps names the failure it prevents (section 4).

These decisions are yours, and approving as written takes each
recommendation:

1. **Accept acts only on a recorded recommendation, never on the question's
   words.** Recommended. Nothing starts on a misreading of prose. The cost is
   reach: a question whose asker records nothing stays a conversation. The
   other way reads the recommendation from the text, which changes no asker,
   and Accept could act on a misreading.
2. **A yes with one change stays a conversation** (22 of the 83 answers the
   epic counted). Recommended. A change alters what the yes starts, which
   someone must write and you must see. The other way is an Accept with a
   note, which the epic's checkpoint can size before anything is built for it.
3. **A recommendation with no formula is accepted.** Its asker records the
   sentence alone where the question already holds work that goes on once you
   answer, such as a re-sling armed behind it, a merge it holds or a pool
   that claims the bead, and your yes only answers the question. Two askers
   record one (section 6): an agent that asks through the waits skill with
   such work behind its question, and a review run's rule-and-repair, whose
   run waits on its question. A confirmation (10 more in the epic's count) is
   such a question, whoever asks it. Recommended: each of these questions then
   costs a click. Neither the record's checks nor Accept read the sentence, so
   a sentence that reads as stopping work, recorded against the rule that
   such a question stays a conversation, would let the work go on instead. So
   the board shows beside a recommendation with no formula what your yes lets
   go on, and you see the two disagree before you click (sections 4 and 5). The other way accepts
   only a recommendation with a formula. Then neither asker records one. Each
   question the waits skill puts to you with work behind it, and each
   confirmation, stays a conversation while its work waits, and so does each
   question a review run puts to you, while the run waits on it, as today.

Approving the design's PR lands it on `integration/tk-3d1d6p0.2` and releases
its build, tk-3d1d6p0.4.

## 1. The recommendation

A recommendation is a record on the bead it is about, `gc.recommendation`, a
JSON object:

- `sentence` is what your yes does, one line of at most 140 characters. The
  board shows it beside Accept, and Accept's answer names it.
- `formula` is the formula your yes starts on the bead, which Accept slings.
  It is empty when the question already holds work that goes on once it is
  answered, such as a review the landing order pours again or a run parked on
  the question. Then your yes is the whole act.
- `vars` holds each var of the formula that the recommender chose, as
  `<key>=<value>`, such as `design_gated` for `mol-design-convoy`. A formula's
  input is the bead it runs on, with the brief in the bead's notes, so most
  recommendations carry none.
- `gate` is the question the recommendation answers: an open human gate that
  blocks the bead and no other open bead.

Any agent records one with one command:

```bash
gctk bead recommend <bead> --gate <gate> --sentence "<what your yes does>" \
  [--formula <name> [--var <key>=<value>]...]
```

It checks that the gate is an open human gate that blocks the bead and no
other open bead, that the formula resolves (`gc formula show`), since Accept
slings that exact name, and that every var the formula requires with no
default is given. It refuses a formula on a bead that carries a route or an
arm (section 4). It writes the record in one write, which replaces any record
the bead carried. An asker files its question first, through `human-gate.sh`
or the native gate create, and records against the gate that call prints.

The first reaction's recommend exit records through this command, with its
takeaway as the sentence and its `first-reaction` gate as the question, so the
reaction domain writes no recommendation of its own.

A recommendation names no kind of act. A yes that would stand work down or
retire a PR has no formula today, so its question stays a conversation. A
formula is how such a yes would become acceptable, and the checkpoint counts
those answers to tell whether one is worth building (section 9).

## 2. What ends a recommendation

A recommendation stands while the question it names is open. It ends in one of
three ways:

- **Your yes.** Accept clears the record once its own answer stands and its
  formula is started (section 3).
- **Another answer to its question.** A sitting's ruling, a person's resolve
  and the filer's withdrawal each close the gate. Accept and the board act on
  a recommendation only while its gate is open, or closed by Accept's own
  answer, so the record is inert once another answer closes the gate, whoever
  gave it, and nothing has to clear it.
- **The bead moving on by another path.** A bead that closes leaves its
  question holding no open bead, and Accept refuses such a question, as today
  (`Subject` in `services/gctk/reaction/accept_subject.go`). A bead given a
  route or an arm while its question is open takes no formula from Accept
  (section 4). A new question on the bead takes a new recommendation, which
  replaces the record.

So a recommendation acts only through its own open question, and it never
outlives the decision it was made for. A record whose question closed another
way stays on the bead, inert, until the bead's next recommendation replaces
it. The old key relied on each path that answers a question to clear it: 33
closed beads in three rigs' stores still carry it, beside 3 beads that record
Accept's dispatch, and of the 3 open beads that carry it, one has an open
question (read 2026-12-14). Section 7 says what unit 1 does with them.

## 3. Accept

Accept is today's `gctk reaction accept`, which moves with the recommendation
into a domain of its own as `gctk bead accept` (section 7). Its caller names
the question, or the bead: the board names the question its row showed, and a
sitting's sign-off names its subject. A question that holds more than one open
bead is refused, whichever of the two the caller names, since its answer would
free every bead it holds while the formula starts on one. No open question
held more than one open bead in any rig's store on 2026-12-14. Under the
bead's acceptance lock, Accept does four things in order:

1. It reads the bead and its recommendation live. It starts an acceptance
   only while the recommendation names an open question that blocks the bead,
   and with a formula, only while nothing but that question holds the bead
   and no route or arm is on it. What holds a bead is the store's answer, its
   blocked set, which gctk's waits domain reads (`gctk bead holds`): the
   bead's own waits, and a wait it inherits through a parent. So another
   question on the bead, work the bead waits on and a parent's wait each keep
   the formula from starting until they clear. A question that Accept's own
   earlier answer closed is an acceptance left unfinished, which Accept
   finishes under the token that answer names. When a root titled with the
   token landed, the formula was started: Accept lifts the bead's
   `hold:mayor` and clears the record, with no second sling and none of the
   checks above, which guard a start and not its finish. When none landed,
   the formula was not started: the checks above apply as to any start, and
   step 3 slings the vars the question records under the token.
2. It records the acceptance on the question (`gc.acceptance`: its token, the
   formula and each var) and answers the question through bd's gate resolve:

   ```text
   ruled: accepted: <sentence> accept:<token>
   ```

   Then it reads which answer the question took, so that an answer that
   reached it first stands, and Accept does nothing more.
3. With a formula, it reads again that nothing but its question holds the
   bead, and slings the formula titled `<formula> accept:<token>`, with the
   recommendation's vars and any var its caller settled. It lifts the bead's
   `hold:mayor`, since an Accept is a placement. It reopens the question when
   that read finds something else holding the bead, as today's Accept does
   for a question filed in the meantime, or when the sling poured nothing.
4. It clears the recommendation, once the formula is started, or once its
   answer stands when there is no formula.

With no formula, Accept writes nothing after its answer but the clear, and the
work the question held goes on by the wait it already has. A run that stopped
after its answer leaves the acceptance unfinished, and the next Accept
finishes it as step 1 says, as today (`tokenRoot` and the `Finished` branch in
`services/gctk/reaction/accept.go`).

It changes from today's Accept in these ways. It takes the question the
recommendation names, under any situation key, where today it takes only the
gate under `first-reaction`. It takes a recommendation with no formula. Its
answer names the sentence. It slings the recommendation's vars. It refuses a
formula on a bead with a route or an arm, where today it removes the arm
before it answers. It refuses a formula while anything but its question holds
the bead, where today it reads only the other questions on the bead. It takes
an assigned question, which today it refuses. It refuses a question that holds
more than one open bead when the call names the bead too, where today
`Subject` refuses it only when the call names the question, and tells the
caller to name the bead instead. It finishes a start its token proves whatever
else holds the bead, where today another open question holds even that finish.
It clears `gc.recommendation` and writes no record of its dispatch on the bead.
A sitting's sign-off keeps taking a recommendation with `--accept`.

## 4. Each guard and the failure it prevents

| Guard | The failure it prevents | Why once is too many | What would notice it |
|---|---|---|---|
| The acceptance lock, from the live read to the last write ([warrants.md](../../docs/warrants.md#accepts-lock)) | Two Accepts on one bead, such as a second click or the board and a sitting at once, each start the formula. gc sling refuses the second only while the first run is live. | The second run repeats the work on one bead, a second branch and a second PR. | Nothing, until both runs reach review. |
| The token, and the read of which answer the question took | bd's gate resolve exits 0 on a gate already closed and keeps its first answer, so Accept would start its formula after a sitting ruled the other way. | The work starts against your own ruling. | Nothing. The question reads your ruling while the run goes. |
| Nothing but its question holding the bead, read before the answer and again before the sling | gc sling checks a bead's edges only for a cycle, a fault upstream tracks, whose fix is in flight ([its record](gas-city-search.md#the-fault-accepts-read-works-around)), so the formula would start while another question on the bead waits for you, or before the work the bead or a parent waits on lands. A design convoy's first step does not check, so it would cut its branch and file its children ahead of their input (the work skill's "Release its wait first"). | The work goes ahead of a decision you have not made, which may be to stop it, or runs without the input it waits on. | Nothing. That question's answer, or the work the bead waited on, lands on work already running. |
| No route or arm on a bead whose recommendation has a formula | The answer frees the bead to its route's pool or to its arm, and that dispatch and Accept's sling both start work on it. A polecat that declines arms its bead's re-sling behind its question (`await-ruling.sh`). | Two runs on one bead write over each other. | Nothing. Each run reads as the bead's dispatch. |
| Beside a recommendation with no formula, the board's line on what your yes lets go on (section 5) | An asker records the sentence alone for a course that stops work, such as "retire this PR", which no formula carries, against section 1's rule that such a question stays a conversation. `gctk bead recommend` reads no sentence, so the record stands and Accept shows. Your yes then answers the question and starts nothing, and the question's close frees what it held: the arm re-slings the work, the pool claims the bead, or the PR's merge is no longer held by it. | The work you meant to stop goes on. An approved PR whose review has passed has its merge requested at the landing order's next pass, a minute later, and a merge is not undone. | Nothing before the work goes on. Accept's answer names the sentence and that nothing started. |

A recommendation with a formula stands while something else holds the bead,
and Accept takes it once nothing else does, so the board offers its Accept
from then on. Accept does not arm the formula behind those waits instead. An
arm carries no var (`Request` in `services/gctk/arm/arm.go`) and titles its
root with its own token, so the vars you accepted would be lost, and no later
Accept could find the start its token proves.

Today's Accept removes the arm before it answers. This design refuses instead,
because removing the arm leaves the work stopped when another answer reaches
the question first, and because the arm is the wait that already carries the
work on: an asker whose bead is armed records the sentence alone, when it
records one, and your yes releases the arm.

Accept takes no dispatch hold and holds no dispatch lock across its answer.
Both would keep a route's pool and an arm off the bead between the answer and
the sling, and a bead whose recommendation has a formula carries neither.

The order of Accept's own writes is the order today's Accept runs in
(`services/gctk/reaction/accept.go`), kept for starting a formula, and each
rule in it prevents a failure of its own. Accept has started a formula on
three beads (section 7), too few to show how often any of these happens, so
each row says why one is too many.

| Rule | The failure it prevents | Why once is too many | What would notice it |
|---|---|---|---|
| The acceptance, with its token, formula and vars, recorded on the question before the answer | An Accept that stops after its answer and before its sling leaves your yes on the question with nothing started. The Accept that finishes it, which may be one typed by hand with no var, would sling without the vars a sitting's `--var` settled, since only the question records them. | The work runs on inputs you did not accept, such as a design convoy without the gate a sitting's `design_gated` asked for. | Nothing. The run keeps the vars it was poured with. |
| The question reopened when the read before the sling finds something else holding the bead, or when the sling poured nothing | Your yes stays on the question with nothing started, and the question leaves the board, which shows only an open question. | The work you accepted never starts, and the record waits for an Accept that no row offers. | Your click's answer names the hold or the failed sling, once. Nothing after it. |
| The clear last, after the sling and the lift of `hold:mayor` | An Accept that stops after an early clear leaves its yes on the question and the sling or the lift undone, and no later Accept can finish them, since Accept finds an acceptance only through the record. | The work you accepted never starts, or runs while the placement queue still holds it. | Nothing for the sling. The po's queue still lists the held bead. |
| An unfinished acceptance finished under its own token | The next Accept after one that stopped either refuses, since the question reads answered, or starts the formula again under a new token when the first pour landed. | The first leaves the work you accepted stopped. The second puts two runs on one bead, a second branch and a second PR. | Nothing for the stop. For two runs, nothing until both reach review. |

Three guards are left out:

- **Today's refusal of an assigned question.** The record is its asker's word
  that a yes settles the question. One of the 192 questions was assigned, to
  an agent, for a wait on another store.
- **A version number on the record that the click must name.** The board
  names the question its row showed, and Accept takes only a recommendation
  recorded for that question. What is left is a recommendation recorded again
  for the same question between the board's render and your click, which
  needs an asker that records twice for one question. Accept's answer in the
  side panel names the sentence it accepted, so you see such a case at once.
- **A refusal while a conversation is open on the question.** Accept warns
  when a live sitting holds one, as today, and that sitting finds the question
  answered when it signs off. You are the one who clicks, in both places.

## 5. The board

On a question row whose bead's recommendation names that question, and which
Accept would take by section 3's live read, Accept sits beside Start the
conversation with the recommendation's sentence. Beside a recommendation with
no formula, the row also says what your yes lets go on, read from the bead:
the formula its arm re-slings, the pool its route sends it to, or the PR whose
merge the question holds, and otherwise that nothing starts. The rule is one
function in gctk's recommendation domain, which Accept's live read and the
board's document both call. A click posts the question to a third write route,
`POST /helm/accept`, beside `/helm/open` and `/helm/engage`. The route runs
`gctk bead accept <gate>` and drops the rig's cached document, as a write
does. The side panel shows Accept's answer as it shows an engage's: what was
accepted and what started, or why nothing did. The row then reads as the
answer left it. Discuss opens a conversation as today. The board's design as
a whole is the Board UI design epic's (tk-yhquh93), so this is one button, the
line beside a recommendation with no formula, and the button's answer.

## 6. Who records a recommendation

Guidance reaches only an agent that is present when its question is filed. Of
the 192 questions in the window, code filed 74 with no agent present, named
agents filed 81, and 37 came from agents' own situation keys or from filers
that main has since removed. The first table names each agent that asks and
where its guidance lives. The second names each source that code files alone,
and why its questions stay conversations, as today.

### The agents that ask

| Agent | Where it asks | Its guidance | When it records one, and when none |
|---|---|---|---|
| A first reaction (`mol-first-reaction`, the proactive pool) | Its recommend exit (`gctk reaction dispose --disposition recommend`) | The recommend exit in the proactive prompt (`agents/proactive/prompt.template.md`) | It records the formula when it knows the action and judges that the action needs your trigger. A question with no one course is its ruling exit, which records none. |
| The validating closer | Step 2b of `mol-validate-close`, when it cannot confirm a close | That step | It records the course when one stands out and a formula carries it, such as a fix sent to a polecat. A close as not needed has no formula, so that question records none. |
| A polecat, or another pool worker, that declines its run or asks | `decline.sh`, which arms the work's re-sling behind the question, and `work-setup.sh`'s question on a conflict | None needed | None. A decline asks you to repair, choose or stand down first. Of the 7 questions a decline armed in the window, 6 were answered, none with a plain yes: 2 stood the work down, and 4 set another course or changed the one put to them. A conflict asks you to choose. |
| An agent that asks through the waits skill, such as one carrying out the prs or work skill | `human-gate.sh` or `await-ruling.sh` | The waits skill's "Wait on a person" | It records the course when its message gives one and a yes settles it, as the sentence alone when work behind the question goes on once you answer. It records none when no one course stands out, which already makes the question a conversation, or when the course stops work, which no formula carries. |
| A review run's rule-and-repair | `review-run.sh question` | The review-ruling skill's "A question only a person can answer" | It records the sentence alone when one answer settles the question, since the run goes on once you answer. It records none when the question offers answers to choose among, or when its course stops work. |
| A review run's fresh look | `review-question-not-converging`, filed by its record | The review-look skill | None. The look stops a review that should come to a person. |
| The refinery | Its parks (`refinery_park` in `assets/scripts/refinery-lib.sh`), which its patrol's steps run | None needed | None. A park asks a person to repair a record or a branch the refinery cannot, and the 3 parks on an invalid PR in the window were each answered by ending the work, which no formula carries. |
| A sitting | The hold step's gate for your answer, and a wait on another store | The converse-hold skill | None. A sitting asks you in its conversation, and its sign-off carries out your ruling. It takes a recommendation another agent recorded with `--accept`. |

The witness files its questions from `mol-witness-patrol`, 12 in the window,
and the deacon from its prompt. tk-1tfzr71.174 retires both files, so they get
no new guidance.

### Questions that code files alone

| Source | Filer | Questions | Choice | Reason |
|---|---|---|---|---|
| The review loop's check, at its last attempt (`review-loop-exhausted`) | `Record` in `services/gctk/review/result.go`, through the check Gas City runs on `mol-pr-review` | 39, every one under the three-round limit | A conversation | A review now stops only at round 30 (`[vars.max_attempts]` in `formulas/mol-pr-review.toml`) and goes on while its must-fix findings fall, so this question comes only from a review still unfinished at round 30. The paragraph below gives the counts before and since. |
| A review run that ended twice without a result (`review-run-failed`) | `admit` in `services/gctk/pr/admit.go`, run by `orders/pr-reconcile.toml` | 22 | A conversation | 21 of the 22 came from one fault, which PR #1568 fixed, and were answered together once it landed. A re-run before such a fault is fixed fails again, so no yes stands out. |
| The red checks (`pr-fix-unmoved`, `pr-fix-capped`, `pr-fix-noncode`, `pr-check-unreported`, `pr-merge-blocked`) | `services/gctk/pr/redchecks.go`, run by `orders/pr-reconcile.toml` | 6 | A conversation | Few, and each answer needed a person: 3 were moot or answered by a merge made by hand, and 3 went back to take main in, with instructions a sitting wrote. |
| The landing order's exceptions (`pr-dispose-failed.<N>`, and each landing exception under its record's state, such as `pull_request_merged_close_refused`) | `services/gctk/pr/landing.go`, run by `orders/pr-reconcile.toml` | 3 | A conversation | Each asks a person to clear what the order cannot. The 3 were answered after two merges made by hand and one stand-down, which no formula carries. |
| A dismissal GitHub refused (`approval-withdraw-refused`), an arm at its cap (`deferred-dispatch-sling-failed.<N>`) and a stalled rig checkout (`reconcile-diverged-<rig>`) | `services/gctk/pr/withdraw.go`, `services/gctk/arm/start.go` and `assets/scripts/reconcile-rig-checkouts.sh`, each run by an order | 0 | A conversation | None was filed in the window. |
| The liveness sweep (`liveness-sweep`, `landed-fix-wedge`, `triage-recurrence`) | `assets/scripts/liveness-sweep.sh`, run by `orders/liveness-sweep.toml` | 4 | A conversation | tk-1tfzr71.174 retires both files, which get no new work. |

All 39 of the window's exhausted questions were filed while a review stopped
after three rounds. PR #1751 (tk-vdyedm5), merged on 2026-12-14T00:08Z, raised
the limit to 30 rounds. A run now goes on while its must-fix findings fall,
and one that is not converging is stopped under
`review-question-not-converging` (`services/gctk/internal/cli/reviewlook.go`),
whose fresh look records none. Its design replays its rule on 14 of the old
stops: the rule forces that question on 5 of the 6 found not converging and on
none of the 8 found converging (`specs/tk-vdyedm5/design.md`, "The rule
replayed on the record"). From the merge to 2026-12-15T06:50Z, 44 review runs
started under the new limit, all in this rig's store. 39 ended, 5 were still
running, and none filed either question. The one exhausted question filed
since (tk-6xt61zx) came from a run started under the old limit. A day sizes
nothing by itself, so section 9 names the count that would bring a first
reaction on this question back. Of the 39, 35 were answered by 2026-12-15: 8
with a plain restart, 5 with a restart and written instructions, 17 with a
rework to a brief, 4 with a retirement, and 1 with a fresh review once a
sitting had rewritten the design itself.

tk-qy1fm8q (PR #1699, open) makes the sweep take every arrival in the
placement queue. A bead with an open question is not ready, so the sweep never
takes it, and since no filer starts one, no question gets a first reaction.
PR #1699 also changes `dispose.go`, whose recommend exit unit 1 changes to
record through the recommendation domain, and `accept_lock.go`, and has a
placement and a first reaction's exit take the bead's acceptance lock.
Whichever of PR #1699 and unit 1 lands second takes the lock from where the
other left it.

## 7. What becomes of today's Accept

It grows into this one. A recommendation is any agent's and outlives the first
reaction that may have recorded it, so its key, its write and Accept leave the
reaction domain, which keeps the first reaction's own work. A recommendation
domain in gctk declares `gc.recommendation` and takes over `gc.acceptance`
from the reaction domain. It holds `gctk bead recommend`, the rule section 5
shares, and Accept, which moves from the reaction domain with its acceptance
lock by the rules a domain move follows (docs/gctk-architecture.md). The
reaction domain's recommend exit calls the recommendation domain's write.

The bead keys `gc.recommended_formula` and `gc.recommended_formula_dispatched`
retire, with their lifecycle entries and their readers:

- The sign-off's `--accept` takes the recommendation through the question the
  subject's recommendation names, which its ruling must answer, under any
  situation key. It runs `gctk bead accept`, and `take_recommendation` reads
  Accept's new answer when Accept exits non-zero, to tell Accept's answer from
  one that reached the question first.
- `converse-invalidate-recommendation.sh` retires. It strips a recommendation
  a sitting rejected, and under this design the sitting's ruling closes the
  question, which ends the recommendation.

Unit 1 changes every other place that spells the two retiring keys or the old
verb. A grep of their spellings outside `specs/` at c1dcffeefe finds these:

- the scripts `converse-signoff.sh` and its test,
  `converse-invalidate-recommendation.sh` and its test, and `dispatch-path.sh`
  in a comment;
- the skills `converse-settle` and `work`, and `skill-needs.test.sh`, which
  pins the work skill's calls;
- gctk's reaction domain and its tests, `key-registry.json`, its README, its
  CLI wiring, and `lifecycle/lifecycle.toml`;
- the rig board's test data;
- the docs authority-map, component-model, deferred-dispatch, design-convoy,
  gctk-architecture, human-engagement, install, steering and warrants.

The data moves once, in unit 1. 36 beads carry `gc.recommended_formula`, 3 of
them open, and 3 carry `gc.recommended_formula_dispatched` (read
2026-12-14). tk-azudp1e's recommendation has an open `first-reaction` question
(tk-lmd7cwy), so it moves onto `gc.recommendation` naming that question, with
the question's title as its sentence. The other two open beads, tk-20rfkt and
one in another rig's store, have no question asking theirs, and unit 1 clears
both keys from every bead that carries them.

tk-ssm8qns.23 would move the old key's shell reads into the reaction domain,
and unit 1 retires those reads. The implementation child has it wait on unit
1, armed to the validating closer, which closes it once unit 1 lands.

## 8. The epic's open questions

A yes with one change (22 of 83) stays a conversation. Accept starts the
recommendation as recorded, and a change alters what it starts, which an agent
must write and you must see, so Discuss opens the conversation where that
happens. The checkpoint counts how many of those changes were small enough to
have been an Accept with a note, before anything is built for them.

The confirmations (10) are accepted. A confirmation asks you to confirm
something you did, and the work waiting on it goes on once you answer: a run
parked on the question, a merge it holds, an arm behind it, or a bead its pool
claims once it is ready. So its asker records the sentence alone, and Accept
is your confirmation. No formula is involved, because the work's own wait
already names what runs next, as decision 3 puts it for every recommendation
with no formula.

## 9. How the indicators are read

Both read the gates in every rig's store and the city's at the epic's
checkpoint, over a window that starts when the board's Accept lands.

- **Your plain yeses given from the board.** The numerator is the gates
  answered in Accept's form (`ruled: accepted: ... accept:<token>`) that no
  conversation replies to. The denominator is every plain yes: that numerator;
  the gates answered in Accept's form that a conversation replies to, which a
  sitting's `--accept` gave; and the plain yeses a sitting gave to a
  recommendation no asker recorded, which only its hand-back shows and which
  are read as the 2026-11-18 baseline read them. Beside the share, the
  checkpoint gives how many questions reached you with a recommendation, which
  bounds how far the board can go (decision 1).
- **Accepted questions whose work went ahead with nothing more from you.** Of
  the gates answered in Accept's form, the share whose acceptance landed, with
  no new human gate or conversation on the same bead in the seven days after
  the answer. An acceptance with a formula landed when a root titled with its
  token is not a failed pour, and one with no formula landed when its answer
  stood. A question Accept put back on the board counts against the share.

The checkpoint also counts two kinds of answer this design leaves to a
conversation: the yeses with one change small enough for an Accept with a
note, and the answers that stood work down or retired a PR, which a formula
would make acceptable. For each source that code files alone (section 6), it
counts the questions that source filed once the board's Accept landed and how
many of them a plain yes answered, which would bring a first reaction on that
source's questions back.

## 10. The boundaries, read against every file the units change

No unit changes a file `tools/deletion-plan.tsv` lists. The liveness sweep and
the witness's and deacon's patrol formulas, which file some of the questions
section 6 names, are files tk-1tfzr71.174 retires, so the design gives them no
new guidance. Against the epic's boundaries:

- **Whether a question reaches you, and what stands out (tk-99h9ijx).** No
  unit changes which questions reach you or their order.
- **The board's design as a whole (tk-yhquh93).** Unit 2 adds one button, the
  line beside a recommendation with no formula, and the button's answer.
- **The wording every question follows (tk-tem3f2a).** No unit changes how a
  question is worded. The guidance of unit 3 adds the record of the course
  that the wording already states.
- **The board's second data plane and its old contract (tk-1tfzr71.24,
  tk-1tfzr71.25, tk-1tfzr71.70).** That retirement has landed. Unit 2 changes
  the board that replaced it: `services/helm/internal/rigboard`, the rig page
  under `services/helm/web/src/rigboard`, and the write routes in
  `services/helm/internal/server` and `services/helm/internal/verbs`. It adds a
  field to the rig document in Go, whose TypeScript tygo generates
  (`document.gen.ts`). Its route's request and answer are mirrored by hand
  beside the page's fetch, as `/helm/engage`'s are
  (`services/helm/web/src/actuate/client.ts`), which no scheduled bead
  retires.

No unit crosses a line of the boundaries. The units add no script, and one
script goes: `converse-invalidate-recommendation.sh`. The sign-off takes a fix
in place, in the command its `--accept` runs and the answer it reads. Each new
rule is Go in gctk, apart from the board's own code in its service.

## 11. Units

Each unit lands on `integration/tk-3d1d6p0.2` and changes, in the same change,
the living docs its change makes true, such as the ones section 7 lists for
unit 1. This design's own change states the target in docs/architecture.md,
with a Debt entry that unit 2 removes.

| Unit | What it builds | Waits on |
|---|---|---|
| 1 | The recommendation domain: `gc.recommendation`, `gctk bead recommend` with its checks, the rule the board shares, which also reads what a yes to a recommendation with no formula lets go on, and `gctk bead accept`, moved from `gctk reaction accept` with its lock, its token and the guards of section 4, whose read of what holds the bead comes from the waits domain. It takes the question the recommendation names, a recommendation with no formula, and the recommendation's vars. The first reaction's recommend exit records through it. `gc.recommended_formula`, `gc.recommended_formula_dispatched` and `converse-invalidate-recommendation.sh` retire, the sign-off's `--accept` runs the new verb, and the data moves once (section 7). | nothing |
| 2 | The board's Accept: the sentence on a row Accept would take, with what your yes lets go on beside a recommendation with no formula, the button, `POST /helm/accept`, the panel's answer, and the Question row of docs/bead-standing.md. | unit 1 |
| 3 | The guidance of section 6: the waits skill says when an agent records a recommendation, that a course which stops work records none, and gives the command, and the validating closer's step 2b, the review-ruling skill's question, the proactive prompt's recommend exit and the converse-hold skill each say when theirs records one or none. | unit 1 |
