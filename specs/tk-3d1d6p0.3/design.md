---
name: Design — accept a question's one recommendation from the board
description: The design record for tk-3d1d6p0.3, the design child of initiative tk-3d1d6p0.2 under the epic Easy approvals on the board (tk-3d1d6p0). It decides the recommendation any agent records on a bead (one sentence, and the formula a yes starts), what ends one, the Accept that answers its question and starts that formula from the board, the guidance that tells each agent that asks when to record one, which questions that code files alone get a first reaction, the failure each guard prevents, the epic's two open questions, how its indicators are read, and the units the implementation child (tk-3d1d6p0.4) builds. Read it to approve the design at its gate, or to build one of its units.
---

# Design: accept a question's one recommendation from the board

This is the design record for tk-3d1d6p0.3, the design child of the initiative
tk-3d1d6p0.2. The pack was read at main c1dcffeefe. bd is cited by symbol at
v1.4.0, the version the city runs, and Gas City by symbol at upstream main
796fdf1c36. The counts read the human gates created from 2026-11-13 to
2026-12-13 in every rig's store and the city's, 192 in all.
[gas-city-search.md](gas-city-search.md) holds the search for the surface the
design adds.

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
conversation. When the review run's rounds run out, a first reaction, the run
the proactive pool makes, reads the review and records "restart the review"
where one more run would settle it.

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
   names.
4. **Guidance:** each agent that asks you something is told, in its own
   skill, prompt or step, when to record a recommendation and when to record
   none.
5. **A first reaction on the question the review run files when its rounds
   run out**, the one source that code files alone that gets one (decision 2).

Each guard Accept keeps names the failure it prevents (section 4).

These decisions are yours, and approving as written takes each
recommendation:

1. **Accept acts only on a recorded recommendation, never on the question's
   words.** Recommended. Nothing starts on a misreading of prose. The cost is
   reach: a question whose asker records nothing stays a conversation. The
   other way reads the recommendation from the text, which changes no asker,
   and Accept could act on a misreading.
2. **A first reaction runs on each question the review run files when its
   rounds run out.** It records "restart the review" where the rounds show
   that one more run would settle it, and nothing otherwise. Recommended. The
   review run filed 39 such questions from 2026-11-13 to 2026-12-13, about 1.3
   a day, and one first reaction costs about 2.8M tokens on Opus, 111K of them
   not read from cache. Of the 32 you answered, 8 took a plain restart. The
   other way keeps these questions conversations, as today.
3. **A yes with one change stays a conversation** (22 of the 83 answers the
   epic counted). Recommended. A change alters what the yes starts, which
   someone must write and you must see. The other way is an Accept with a
   note, which the epic's checkpoint can size before anything is built for it.
4. **A confirmation is accepted with its sentence alone** (10 more in the
   epic's count). Recommended. Your yes answers it, and the work it holds goes
   on by the wait it already has. The other way keeps a confirmation in a
   conversation, as today.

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
  blocks the bead.

Any agent records one with one command:

```bash
gctk bead recommend <bead> --gate <gate> --sentence "<what your yes does>" \
  [--formula <name> [--var <key>=<value>]...]
```

It checks that the gate is an open human gate that blocks the bead, that the
formula resolves (`gc formula show`), since Accept slings that exact name, and
that every var the formula requires with no default is given. It refuses a
formula on a bead that carries a route or an arm (section 4). It writes the
record in one write, which replaces any record the bead carried. An asker
files its question first, through `human-gate.sh` or the native gate create,
and records against the gate that call prints.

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
sitting's sign-off names its subject. Under the bead's acceptance lock, Accept
does four things in order:

1. It reads the bead and its recommendation live. It goes on only while the
   recommendation names an open question that blocks the bead, or a question
   that its own earlier answer closed with the formula not yet started, which
   it then finishes. With a formula, it also needs no other open question on
   the bead and no route or arm on it.
2. It records the acceptance on the question (`gc.acceptance`: its token, the
   formula and each var) and answers the question through bd's gate resolve:

   ```text
   ruled: accepted: <sentence> accept:<token>
   ```

   Then it reads which answer the question took, so that an answer that
   reached it first stands, and Accept does nothing more.
3. With a formula, it reads again that no other open question blocks the
   bead, and slings the formula titled `<formula> accept:<token>`, with the
   recommendation's vars and any var its caller settled. It lifts the bead's
   `hold:mayor`, since an Accept is a placement, and reopens the question when
   the sling poured nothing.
4. It clears the recommendation, once the formula is started, or once its
   answer stands when there is no formula.

With no formula, Accept writes nothing after its answer but the clear, and the
work the question held goes on by the wait it already has. A run that stopped
after its answer leaves the acceptance unfinished, and the next Accept
finishes it under the same token, as today.

It changes from today's Accept in these ways. It takes the question the
recommendation names, under any situation key, where today it takes only the
gate under `first-reaction`. It takes a recommendation with no formula. Its
answer names the sentence. It slings the recommendation's vars. It refuses a
formula on a bead with a route or an arm, where today it removes the arm
before it answers. It takes an assigned question, which today it refuses. It
clears `gc.recommendation` and writes no record of its dispatch on the bead.
A sitting's sign-off keeps taking a recommendation with `--accept`.

## 4. Each guard and the failure it prevents

| Guard | The failure it prevents | Why once is too many | What would notice it |
|---|---|---|---|
| The acceptance lock, from the live read to the last write ([warrants.md](../../docs/warrants.md#accepts-lock)) | Two Accepts on one bead, such as a second click or the board and a sitting at once, each start the formula. gc sling refuses the second only while the first run is live. | The second run repeats the work on one bead, a second branch and a second PR. | Nothing, until both runs reach review. |
| The token, and the read of which answer the question took | bd's gate resolve exits 0 on a gate already closed and keeps its first answer, so Accept would start its formula after a sitting ruled the other way. | The work starts against your own ruling. | Nothing. The question reads your ruling while the run goes. |
| No other open question on the bead, read before the answer and again before the sling | A sling reads no `blocks` edge, so the formula starts while another question on the bead waits for you. | The work goes ahead of a decision you have not made, which may be to stop it. | Nothing. That question's answer lands on work already running. |
| No route or arm on a bead whose recommendation has a formula | The answer frees the bead to its route's pool or to its arm, and that dispatch and Accept's sling both start work on it. A polecat that declines arms its bead's re-sling behind its question (`await-ruling.sh`). | Two runs on one bead write over each other. | Nothing. Each run reads as the bead's dispatch. |

Today's Accept removes the arm before it answers. This design refuses instead,
because removing the arm leaves the work stopped when another answer reaches
the question first, and because the arm is the wait that already carries the
work on: the asker of an armed bead records the sentence alone, and your yes
releases the arm.

Accept takes no dispatch hold and holds no dispatch lock across its answer.
Both would keep a route's pool and an arm off the bead between the answer and
the sling, and a bead whose recommendation has a formula carries neither.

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
conversation with the recommendation's sentence. The rule is one function in
gctk's recommendation domain, which Accept's live read and the board's
document both call. A click posts the question to a third write route,
`POST /helm/accept`, beside `/helm/open` and `/helm/engage`. The route runs
`gctk bead accept <gate>` and drops the rig's cached document, as a write
does. The side panel shows Accept's answer as it shows an engage's: what was
accepted and what started, or why nothing did. The row then reads as the
answer left it. Discuss opens a conversation as today. The board's design as
a whole is the Board UI design epic's (tk-yhquh93), so this is one button and
its answer.

## 6. Who records a recommendation

Guidance reaches only an agent that is present when its question is filed. Of
the 192 questions in the window, code filed 74 with no agent present, named
agents filed 81, and 37 came from agents' own situation keys or from filers
that main has since removed. The first table names each agent that asks and
where its guidance lives. The second names each source that code files alone,
and chooses for it between a first reaction on the question and a conversation
as today.

### The agents that ask

| Agent | Where it asks | Its guidance | When it records one, and when none |
|---|---|---|---|
| A first reaction (`mol-first-reaction`, the proactive pool) | Its recommend exit (`gctk reaction dispose --disposition recommend`) | The recommend exit in the proactive prompt (`agents/proactive/prompt.template.md`) | It records the formula when it knows the action and judges that the action needs your trigger. A question with no one course is its ruling exit, which records none. |
| The validating closer | Step 2b of `mol-validate-close`, when it cannot confirm a close | That step | It records the course when one stands out and a formula carries it, such as a fix sent to a polecat. A close as not needed has no formula, so that question records none. |
| A polecat, or another pool worker, that declines its run or asks | `decline.sh`, which arms the work's re-sling behind the question, and `work-setup.sh`'s question on a conflict | The polecat doctrine's "Blocked work and human gates" (`template-fragments/polecat-doctrine.template.md`) | It records the sentence alone when your yes is all the work needs to go on as armed. It records none when something must be repaired or chosen first, which is what each decline its formula files by itself asks. |
| An agent that asks through the waits skill, such as one carrying out the prs or work skill | `human-gate.sh` or `await-ruling.sh` | The waits skill's "Wait on a person" | It records the course when its message gives one and a yes settles it. It records none when no one course stands out, which already makes the question a conversation. |
| A review run's rule-and-repair | `review-run.sh question` | The review-ruling skill's "A question only a person can answer" | It records the course when one answer settles the question, and none when the question offers answers to choose among. |
| A review run's fresh look | `review-question-not-converging`, filed by its record | The review-look skill | None. The look stops a review that should come to a person. |
| The refinery | Its parks (`refinery_park` in `assets/scripts/refinery-lib.sh`), which its patrol's steps run | None needed | None. A park asks a person to repair a record or a branch the refinery cannot, and the 3 parks on an invalid PR in the window were each answered by ending the work, which no formula carries. |
| A sitting | The hold step's gate for your answer, and a wait on another store | The converse-hold skill | None. A sitting asks you in its conversation, and its sign-off carries out your ruling. It takes a recommendation another agent recorded with `--accept`. |

The witness files its questions from `mol-witness-patrol`, 12 in the window,
and the deacon from its prompt. tk-1tfzr71.174 retires both files, so they get
no new guidance.

### Questions that code files alone

| Source | Filer | Questions | Choice | Reason |
|---|---|---|---|---|
| The review loop's check, at its last attempt (`review-loop-exhausted`) | `Record` in `services/gctk/review/result.go`, through the check Gas City runs on `mol-pr-review` | 39 | A first reaction | Of the 32 answered, 8 took a plain restart, 5 a restart with written instructions, 14 a rework to a brief and 4 a retirement. A restart needs no formula: once the question is answered, the landing order pours a fresh run, since no passed result stands at the head (`admit` in `services/gctk/pr/admit.go`). Whether one more run would settle the review takes a read of its rounds, which the review-look skill's criterion gives. |
| A review run that ended twice without a result (`review-run-failed`) | `admit` in `services/gctk/pr/admit.go`, run by `orders/pr-reconcile.toml` | 22 | A conversation | 21 of the 22 came from one fault, which PR #1568 fixed, and were answered together once it landed. A re-run before such a fault is fixed fails again, so no yes stands out. |
| The red checks (`pr-fix-unmoved`, `pr-fix-capped`, `pr-fix-noncode`, `pr-check-unreported`, `pr-merge-blocked`) | `services/gctk/pr/redchecks.go`, run by `orders/pr-reconcile.toml` | 6 | A conversation | Few, and each answer needed a person: 3 were moot or answered by a merge made by hand, and 3 went back to take main in, with instructions a sitting wrote. |
| The landing order's exceptions (`pr-dispose-failed.<N>`, and each landing exception under its record's state, such as `pull_request_merged_close_refused`) | `services/gctk/pr/landing.go`, run by `orders/pr-reconcile.toml` | 3 | A conversation | Each asks a person to clear what the order cannot. The 3 were answered after two merges made by hand and one stand-down, which no formula carries. |
| A dismissal GitHub refused (`approval-withdraw-refused`), an arm at its cap (`deferred-dispatch-sling-failed.<N>`) and a stalled rig checkout (`reconcile-diverged-<rig>`) | `services/gctk/pr/withdraw.go`, `services/gctk/arm/start.go` and `assets/scripts/reconcile-rig-checkouts.sh`, each run by an order | 0 | A conversation | None was filed in the window. |
| The liveness sweep (`liveness-sweep`, `landed-fix-wedge`, `triage-recurrence`) | `assets/scripts/liveness-sweep.sh`, run by `orders/liveness-sweep.toml` | 4 | A conversation | tk-1tfzr71.174 retires both files, which get no new work. |

A first reaction on a question runs as follows. Today a first reaction is
refused on a bead that waits on a person's answer, because that answer decides
what happens to the bead (`refusal` in `services/gctk/reaction/refusal.go`),
and the sweep passes over a bead with a PR or a branch (`workMarkers` in
`services/gctk/reaction/sweep.go`). So the loop's check slings the reaction
itself once it has filed the question, as `patrol-finding.sh` slings one on a
finding, and names the question. The reaction's check passes over that one
question. Its one exit records a recommendation for it, or records none and
leaves the question as it stands. It disposes of nothing, so the refusal's
reason holds: your answer still decides what happens to the bead.

tk-qy1fm8q (PR #1699, open) makes the sweep take every arrival in the
placement queue. A bead with an open question is not ready, so the sweep never
takes it, and a question's first reaction comes only from its filer. PR #1699
also changes `refusal.go`, `sweep.go` and `accept_lock.go`, and has a placement
and a first reaction's exit take the bead's acceptance lock. Whichever of
PR #1699 and unit 1 lands second takes the lock from where the other left it.

## 7. What becomes of today's Accept

It grows into the general one. `gctk reaction accept <bead>` becomes
`gctk gate accept <gate>`, moving from the reaction domain to a gate domain by
the rules a domain move follows (docs/gctk-architecture.md). It keeps what
makes it safe:

- its lock, held from the live read to the last write (docs/warrants.md,
  Accept's lock);
- its token, which titles the pour and names the answer;
- its record of what was accepted, `gc.acceptance` on the gate, which now holds
  the accepted record's `rev` and its act, with any var a sitting's ruling
  settled, and whether Accept put the dispatch hold on the bead;
- the read that lets the first answer stand;
- its refusal while another human gate blocks the bead, which it makes before
  its answer and again before it runs the act, a run that finishes an earlier
  acceptance included, and the reopen of its own gate when the second read
  finds a gate filed since;
- the reopen when a sling pours nothing, and the finishing of an acceptance an
  earlier run left.

It changes in these ways. It reads the recommendation from the question, not
from the bead. It takes any question whose asker recorded one, and only the
version of its record that the caller read. It carries out four acts where it
carried out one. For every act but `proceed`, it puts Gas City's dispatch hold
on the bead before it answers, where today it only lifts one after its sling,
and it removes the bead's arm only once the gate took its own answer, holding
the dispatch lock across the answer, where today its first write removes the
arm. For `proceed` it takes no hold and no lock, and leaves the arm. It
refuses while a conversation other than the caller's is open on the question,
where today it only warns.

So the first reaction's recommendation moves from `gc.recommended_formula` on
the bead to its gate's record. The bead keys `gc.recommended_formula` and
`gc.recommended_formula_dispatched` retire, with their lifecycle entries and
their readers:

- The sign-off's `--accept` names the gate its ruling answers and the `rev` its
  sitting put to you, and leaves the refusals to Accept.
- `converse-invalidate-recommendation.sh` retires. It strips a recommendation
  so that no Accept runs during the sitting, and under this design no Accept
  runs while the sitting's conversation is open. The sitting answers the gate
  when it rules, and a sitting that ends with no ruling leaves the
  recommendation standing, which is right, since nothing was decided.

The gate domain declares `gc.recommendation` and takes over `gc.acceptance`
from the reaction domain, so each key's name appears once in gctk. Unit 1
changes every other place that spells the two retiring keys or the old verb.
A grep of their spellings outside `specs/` at e1b19db4f3 finds these:

- the scripts `converse-signoff.sh`, and `dispatch-path.sh` in a comment;
- the skills `converse-settle` and `work`, and `skill-needs.test.sh`, which
  pins the work skill's calls;
- gctk's `key-registry.json`, its README and its CLI wiring;
- the rig board's test data;
- the docs authority-map, component-model, deferred-dispatch, design-convoy,
  gctk-architecture, human-engagement, install, steering and warrants.

Unit 1 also changes every reader of Accept's answer, whose form moves from
`ruled: accepted <formula> accept:<token>` to section 2's. Accept's own check
of the answer moves with the verb. When Accept exits non-zero, the sign-off's
`take_recommendation` greps the gate's answer for the old form to tell
Accept's answer from one that reached the gate first. Left as it is, it would
read an acceptance Accept left unfinished as another answer, and close the
conversation where it now stops for the run that finishes the acceptance.
docs/human-engagement.md states the old form, and the sign-off's tests pin it.

Three open beads still carry `gc.recommended_formula`, two in gc-toolkit's
store and one in gascity's (read on 2026-12-13). Two of them wait on no gate,
so nothing reads them and nothing moves for them. The third, tk-azudp1e, waits
on its open first-reaction gate. So unit 1, when it lands, moves each such
recommendation whose gate is still open onto that gate, through
`gctk gate recommend` with `sling` and the bead's formula, before the bead
keys retire. The move takes
over tk-ssm8qns.23, which would have moved the key's shell reads into the
reaction domain. The implementation child has it wait on unit 1, armed to the
validating closer, which closes it once unit 1 lands.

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
already names what runs next.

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
would make acceptable.

## 10. The boundaries, read against every file the units change

No unit changes a file `tools/deletion-plan.tsv` lists. The liveness sweep and
the witness's and deacon's patrol formulas, which file some of the questions
section 6 names, are files tk-1tfzr71.174 retires, so the design gives them no
new guidance and no first reaction. Against the epic's boundaries:

- **Whether a question reaches you, and what stands out (tk-99h9ijx).** No
  unit changes which questions reach you or their order. The first reaction
  of decision 2 records a recommendation and answers nothing.
- **The board's design as a whole (tk-yhquh93).** Unit 2 adds one button and
  its answer.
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
| 1 | The recommendation domain: `gc.recommendation`, `gctk bead recommend` with its checks, the rule the board shares, and `gctk bead accept`, moved from `gctk reaction accept` with its lock, its token and the guards of section 4. It takes the question the recommendation names, a recommendation with no formula, and the recommendation's vars. The first reaction's recommend exit records through it. `gc.recommended_formula`, `gc.recommended_formula_dispatched` and `converse-invalidate-recommendation.sh` retire, the sign-off's `--accept` runs the new verb, and the data moves once (section 7). | nothing |
| 2 | The board's Accept: the sentence on a row Accept would take, the button, `POST /helm/accept`, the panel's answer, and the Question row of docs/bead-standing.md. | unit 1 |
| 3 | The guidance of section 6: the waits skill says when an agent records a recommendation and gives the command, and the validating closer's step 2b, the polecat doctrine's paragraph on declining, the review-ruling skill's question, the proactive prompt's recommend exit and the converse-hold skill each say when theirs records one or none. | unit 1 |
| 4 | The first reaction on the review loop's exhausted question, built only if you take decision 2: the reaction's question mode, whose check passes over the question it names and whose one exit records a recommendation or none, and the loop's check, which slings it once it files the question. | unit 1 |
