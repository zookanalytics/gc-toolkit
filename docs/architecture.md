---
name: Architecture — how gc-toolkit composes Gas City to deliver its beliefs
description: The 30,000-ft guide to gc-toolkit — the boundary between operator, runtime, pack, and GitHub; how a piece of work moves from filed to landed; what a review reads from the installed pack and what from the rig under review; how humans engage; how lessons compound; the consistency test a new capability must pass to belong; the decisions the architecture rests on; and the debt where what is built falls short of it. Read it to know what the system is, to place a new capability, or to check an existing one.
---

# Architecture

gc-toolkit delivers the beliefs in [foundation.md](foundation.md) by *composing
Gas City* — the multi-agent runtime it runs on — rather than by growing bespoke
machinery beside it. The pack is its workflows: **work, review, merge,
engagement, feedback, patrol**. Every component belongs to one of them or is a
declared shared primitive; nothing exists because an incident once happened.

## Scope

**Mandate.** How gc-toolkit composes Gas City's primitives to deliver
foundation: the system boundary, how work moves end to end, what the installed
pack supplies and what a rig supplies, how humans engage, how lessons compound,
the test that keeps new work grounded, the decisions the architecture rests on,
and the debt where what is built falls short of it.

**Boundaries.** It works at altitude. The anchor lifecycle's states, writers,
and check mechanics are owned by [state-machine.md](state-machine.md); the
runtime semantics of the PR watch and the landing order by
[refinery-merge-cadence.md](refinery-merge-cadence.md); the primitive list and
the invariant→check binding by [component-model.md](component-model.md); the
filing conventions by [file-structure.md](file-structure.md); how work is
structured into epics and when an epic closes by [epics.md](epics.md); how a
pack skill is named and surfaced by [skills.md](skills.md); how pack text
reaches the pack's scripts by [pack-authoring.md](pack-authoring.md); the shape
of `gctk`, the pack's CLI, with its domains, the ledger, its adapters, the one
rule for whether a bead is blocked and the one rule for whose move a bead is by
[gctk-architecture.md](gctk-architecture.md).

## The boundary

Four parties, one data plane. Work's lifecycle transitions, dispositions,
routes and waits, review verdicts and review results are all written on beads.

```mermaid
flowchart LR
  OP([operator])
  subgraph city["Gas City runtime — not this repo"]
    LEDGER[(bead ledger<br/>Dolt)]
    EVT[(event log)]
    POOL[pools + routing]
    ORD[order runner]
  end
  subgraph pack["gc-toolkit pack"]
    FORM[formulas +<br/>agent prompts]
    REF[refinery<br/>the landing writer]
    DISP[bead-rehome.sh<br/>the disposition writer]
    RUN[review run<br/>the result writer]
    DOC[doctor/<br/>invariant checks]
    HELM[helm board<br/>render-only]
  end
  subgraph git["GitHub"]
    BR[branch]
    PR[pull request]
  end

  OP -->|files subject / conversation| LEDGER
  OP -->|reviews / approves| PR
  OP -.->|reads| HELM
  LEDGER --> POOL
  POOL -->|claim| FORM
  FORM -->|push| BR
  FORM -->|hand-off| REF
  REF -->|direct landing| BR
  REF -->|opens as draft / edits| PR
  REF -->|pending record| LEDGER
  FORM -->|disposition| DISP
  DISP -->|successor edge, then checked close| LEDGER
  RUN -->|review result| LEDGER
  RUN -->|repair push| BR
  RUN -->|title + summary| PR
  ORD -->|landing order: one run per head| RUN
  ORD -.->|landing order: a PR's re-read in full before its merge| PR
  ORD -->|landing order: ready, merge request| PR
  ORD -->|landing order: record, then close| LEDGER
  ORD -->|landing order: labels that differ from the store's| PR
  ORD -.->|PR watch: reads each PR the city owns| PR
  ORD -->|PR watch: GitHub read of a PR that moved| LEDGER
  ORD -->|PR watch's net: clears labels no bead owns| PR
  BR --> PR
  PR -->|GitHub merges| BR
  HELM -.->|derives per render| LEDGER
  HELM -.->|order runs| EVT
  DOC -.->|asserts| LEDGER
  DOC -.->|asserts| FORM
```

**Legend.** Solid = writes state. Dashed = reads without writing. Each write
path that matters has one writer. The refinery writes a rig's landings and the
town landing a town build's, the landing order writes merges, and the PR
watch's one-PR update writes the GitHub read each PR's status is derived from.
`bead-rehome.sh` writes dispositions, the closes that name a successor. A PR's
review run writes the PR's review result, for the last head the run judged.
Everything else reads.

**The PRs the city lands.** A PR another account opened, such as a person's,
Dependabot's or one from a fork, stays outside the city's landing, even when it
is open from a work bead's branch.

**Whose posts become work.** A post on a pull request becomes work for the
city's agents, a review run's ask or the feedback miner's observation, only
when its author can write to the repository. A post by anyone else becomes no
agent's work. On a PR the city opened, a person's post goes to the operator as
a question instead, and an app's post goes nowhere.
[refinery-merge-cadence.md](refinery-merge-cadence.md#the-landing-order) holds
how the landing order takes a post, and
[feedback-learning.md](feedback-learning.md) how the miner captures one.

**A gascity fork's rebase.** The gascity-keeper sub-pack rebases a city's
gascity fork onto upstream, and the operator lands each rebase with a
force-push onto the fork's `main`. No agent force-pushes that branch, the
refinery included. The sub-pack's landing check then writes the landing on the
rebase bead. [fork-patching.md](fork-patching.md#agent-driven-rebase) holds the
procedure.

**A bead's notes and its comment thread.** A bead's notes hold what is decided
on it, what its work must do and where it stands, and its comment thread holds
the account of the work, such as what an agent did, found or measured on it, as
the [`gc-toolkit.records`](../skills/records/SKILL.md) skill sets out.

**Beside the ledger.** The pack also keeps files of its own. Some hold a run's
progress, such as a paced cadence arm's cursor or the job directory of the
refinery's merge gate. `gctk rig`'s check records differ, because a later call
takes a record's result in place of running the check. A record holds the
result of one of a rig's checks, such as its tests or its lint, at one commit.
[`services/gctk/README.md`](../services/gctk/README.md#rig) states which checks
are recorded and where the records live.

- **Writer.** Only `gctk rig` writes a record, from a run it made itself, in a
  checkout holding nothing HEAD does not.
- **Authority.** A record answers a later `gctk rig` call that declares the
  same run: the same command line and, for a test run, the same scope. That
  call takes the recorded result without running the check, unless it forces a
  run. A full-suite test pass also answers for every commit with the same tree.
- **Lifetime.** Every worktree of a rig clone shares the records, and they
  outlive any one worktree. A re-clone loses them, and the loss costs one run
  of each check.
- **What a record is not.** A record is evidence about a commit. It is neither
  workflow state nor a review's verdict or result, and each of those stays on
  beads, written by its own writer. Nor is it a judgment of whose failure a fail
  is: a caller that finds a recorded fail red on the base too marks that
  judgment on a bead, apart from the record.
  `--publish-bead` copies a record onto a bead's `rig_check.<check>` key for
  whoever reads that bead. The record, not the copy, answers `gctk rig`.

The memory intake's lists differ too, because a list is the one record of what
an agent memory note waits on. A list holds the notes of one memory directory
that the feedback distiller's judge kept, with the bead each waits on or the
day it comes due again, and beside it the intake keeps the text of each note it
removed. `gctk memory` is their one writer, and it reads the beads a note waits
on without writing them
([feedback-learning.md](feedback-learning.md#the-memory-intake)).

**A lesson's scenarios.** A scenario is a small test written to trigger the
mistake that taught a lesson, following a recorded occurrence of it
([How lessons compound](#how-lessons-compound)). Scenarios are committed to this
repository, which is public, so a scenario holds no other rig's name or
content, none of the operator's words but a public PR's, no text from the bead
store and no secret. The record a scenario follows, such as an agent's
transcript or rollout, stays on the machine that holds it, and none of it is
copied into a repository.

## How work moves

One pipeline, from a filed bead to a landed change. Each step names its
performer; the full transition table with writers is
[state-machine.md](state-machine.md).

1. **File.** Something — a formula step, an event, the operator — files a bead.
2. **Route.** `gc sling` routes it to a pool. When blockers must close first,
   `gctk bead arm` arms it instead, and the deferred-dispatch order slings it
   once nothing holds it. Routed, unclaimed work is *demand*: the runtime spawns
   a session to meet it, with no operator keystroke. New work is routed only
   once it may enter a pool: a member of an epic, PR-finishing work, a failure's
   tracker, an emergency, or the operator's own move. Other new work waits,
   held, until the po's backlog refinement places it with the operator
   ([steering.md](steering.md)).
3. **Claim.** A polecat claims via `gc hook --claim`; the runtime writes
   assignee and claim in one step. It takes the ready bead with the most urgent
   priority first, and the pack computes that priority from what the bead
   follows ([steering.md](steering.md#priority)).
4. **Implement.** The polecat works in a per-bead worktree on a
   `polecat/<bead>` branch, driven by `mol-polecat-work`.
5. **Hand off.** Push, verify the push landed, then one atomic `gc bd update`
   carries the handoff — target, refinery assignee, cleared route (branch was
   stamped at workspace-setup). All-or-nothing: a dead session mid-handoff
   leaves either the pre-handoff state (Gas City's release, by the controller
   or core's orphan sweep, frees the dead session's claim and keeps the route
   the bead carries, so the pool offers the work again) or the complete
   post-handoff state, never a half. The bead carries no landing record yet,
   and the refinery writes its first.
6. **Land.** The refinery takes each bead handed to it through Gas Town's
   refinery flow. A `direct` bead lands on its target with no PR. For an `mr`
   bead the refinery opens the PR as a draft, or updates the PR the bead owns,
   and puts the PR on Gas Town's pending record
   ([state-machine.md](state-machine.md#the-pending-record)).
7. **Review.** For each head the refinery validates without a passed review
   result, the landing order pours a review run. The run records the PR's
   review result, which the evaluator reads. While it works, the run is the
   one worker on the PR's branch, and it brings the PR's title and summary to
   what the bead that owns the PR records. A converse sitting the operator
   rules edit the
   branch with them can push while a run works it. Work that needs the branch
   changed, such as
   a person's comment or a conflict with the target, is filed as an ask, and
   only the PR's review run takes it. A run puts a question to a person in one
   place, a human gate on the PR's bead, which the person answers on the board
   as any gate. A comment's ask filed while the question is open is taken
   like any other, and the landing order pours a run for it while the gate
   still holds the bead. When the comment settles the question, that run
   resolves the gate. Each city writer returns the PR to draft before it
   pushes.
   The landing order marks the PR ready once a run has passed at the head the
   refinery validated. When a run rules a head's change material, the landing
   order dismisses each approval given on a commit that does not contain that
   head.
8. **Merge.** Before the landing order has GitHub merge a PR on the pending
   record at the head the refinery validated, the one-PR update re-reads the
   PR in full, and the order merges it only once the evaluator reads it ready
   on that read. It closes the bead once the merge commit is on the target
   ([refinery-merge-cadence.md](refinery-merge-cadence.md#the-landing-order)).
9. **Close propagates.** `closed` is the one signal waiting parties key on
   ([lifecycle-composition.md](lifecycle-composition.md)). A landing closes a
   bead as *landed and verified*. A disposition closes one that did not land, through
   `bead-rehome.sh`, and names in bd's own `duplicates` or `supersedes` edge the
   bead that carries its work now, or under `not-needed` the evidence that ruled
   it out ([state-machine.md](state-machine.md#disposition)). A duplicate closes
   at once. A disposition that moves a bead's work to a successor keeps the
   waits for that work until the successor delivers. A `not-needed` close ends
   the waits on its bead, since nothing carries its work. The polecat that
   builds a work bead never closes it, except as the duplicate of another bead,
   through `bead-rehome.sh`.

An integration effort's beads take this pipeline through the handoff, and then
the refinery lands each one directly on the effort's integration branch, which
the bead carries as its own `target`, with no PR of its own. A bead the operator
asks to review on its own is a stage, with a PR into the branch. One landing
bead carries the branch to main through the effort's one PR. It waits by
`blocks` edges on the effort's beads and on its summary task, which writes the
PR's summary from the finished branch. Once they have closed, it is handed to
the refinery and takes steps 6 to 9 like any bead bound for main.

A town build, a change to the town repo past the mechanik's share, takes steps
1 to 3 with the town pool, a pool of the city, as its pool. In place of steps 4
to 8, its worker puts the finished change to the operator as a question on the
bead, and nothing of it lands before their yes. Their yes lands it through the
town landing, with no PR, review or refinery, and the landing closes the bead as
landed and verified. A change that takes effect only once a person runs
something, such as a setup step's re-run, asks the operator instead to run one
command on the host, which lands the change and then makes the run. The town
landing and the mechanik's own commits both put town changes in the live city
root, the checkout of the town repo the city runs from, and push them from it to
the town repo's origin, so the town repo's default branch has one history, which
the root holds first and its origin takes in the same step.

A converse sitting can take steps 4 and 5 itself, on the operator's ruling in
the sitting, for a change whose next step is the operator's reaction. On a PR
on the pending record it can edit and push the PR's branch instead, while its
conversation holds the PR's merge, and the head it left takes steps 6 to 8 as
any other head does.

External facts the pack does not write — GitHub closing or retargeting a PR, a
`gc` build that moves the text the seed audit renders — are handled by these
reactive paths: the landing order records PR events and files a human gate, a
pack order runs `gc doctor` and records each run, which the board shows,
`queue-priority.sh reconcile` settles queued work after a raw priority or parent
edit no writer saw, and `seed-audit-reaudit.sh`, which a landing on the default
branch calls, slings the one re-render of the default branch's
`generated/seed-audit`. See [authority-map.md](authority-map.md). There is no
healer category: writers complete their own transitions, so nothing
reconstructs pack-written state after the fact.

A session dying is Gas City's to recover. Its controller and core's orphan
sweep release the dead session's claim, and the session that next claims the
work resumes in the worktree the bead records. The controller also recovers a
pool seat that holds work and either goes quiet or is refused by its provider
for a rate limit. It does not act on a pool seat that keeps printing while its
work stands still, and a pack order files a finding on that seat. No pack order
releases a dead session's claim, and no part of the pack kills a stuck session.

## What the pack supplies and what a rig supplies

The city installs the pack once, and every rig runs the same copy. Each rig
imports the gc-toolkit checkout `rigs/gc-toolkit`, the installed pack. What runs
is that checkout's working tree, which the `reconcile-rig-checkouts` order keeps
fast-forwarded to `main`
([pack-authoring.md](pack-authoring.md#a-landed-pack-change-is-confirmed-on-the-deployed-checkout)).
The pack supplies how work is done, such as its formulas, scripts, skills and
agent prompts. A rig supplies the repository the work changes, along with any
review guidance the rig keeps in it. The city store's project is the city
root's own repository, the town repo.

gc-toolkit is a rig as well. A rule that binds only work on its own repository
is the rig's, so it lives in the root [`AGENTS.md`](../AGENTS.md), which every
session that works in a gc-toolkit worktree loads, or in one of the rig's docs
or checks. It is never written into the pack content every rig runs.

A review is where the two meet. It takes its values from the part that starts
it, and reads every other piece either from the installed pack, as that
checkout stands when the piece is read, or from the rig at the reviewed commit.
The reviewed commit is the head a check judges. It is fixed when the check
starts, and nothing moves it afterwards.

| What the reviewer uses | Where it comes from | Which version |
|---|---|---|
| The review's steps | The pack's formulas. Each rig's `.beads/formulas` entry for one is a link Gas City makes into the installed pack. | The installed pack when each formula is poured. A poured formula keeps its step text. |
| The review's values: the bead that owns the PR, its branch and target, and each check with the head it judges | The landing order, which starts the review, and the review itself, which starts each check | Fixed when the review starts, and for each check when that check starts |
| The check's method, the skill `gc-toolkit.review-<check>` | The reviewer's skill catalog, which links each pack skill into the installed pack. The formula names the skill under `binding_prefix`, the binding the rig runs the pack under, which the landing order passes when it starts the review and the review passes on to each check it starts. | The installed pack when the reviewer loads it |
| The specialist stance, the skill `gc-toolkit.specialist-stance`, held by arch, demo, pm and a check of the rig's own | The reviewer's skill catalog | The installed pack when the reviewer loads it |
| The architecture-document standard, the skill `gc-toolkit.architecture-document`, which the arch method holds the rig's architecture document to | The reviewer's skill catalog | The installed pack when the reviewer loads it |
| The pack's scripts, and the pack's check index | The installed pack's script directory, which every caller reaches through `gc <binding> scripts-dir`: a formula step with the `binding_prefix` it is poured with, and a skill with the binding its catalog shows. `gctk review checks` reads the `review-checks.toml` at the installed pack's root. | The installed pack when the script runs |
| The rig's check index rows | The rig's `review-checks.toml`, laid over the pack's rows | The reviewed commit |
| The rig's guidance for the check | The rig's `docs/review-<check>.md`, which the formula prints | The reviewed commit |
| The diff, and the docs a check stewards, such as `docs/architecture.md` for arch and `docs/product-goals.md` for pm | The review's worktree ([review-workspace.md](review-workspace.md)) | The reviewed commit |

The header of [`review-checks.toml`](../review-checks.toml) states how the
pack's check index and a rig's are layered. `gctk review checks` resolves both
for every reader of the index, not only the review, and every reader takes the
rig's rows at the commit it judges. [skills.md](skills.md) states how a pack
skill is named and surfaced, and `gc skill list` prints the file each catalog
entry points at. The method-load paragraph of the formula a check runs states
which skill the check loads, and what its reviewer does when the catalog has
none.

- **A rig supplies no skill to a review.** The review names the method and the
  stance under the pack's binding, and the catalog answers both from the
  installed pack. Skills a rig's repository carries for its own agents can
  appear in a reviewer's skill list, and no review step names one. A check that
  a rig's index declares, and that the pack ships no skill for, is judged
  against the purpose its row states, with the specialist stance held.
- **A rig's guidance is read at the reviewed commit, not from the rig's
  default branch,** so a branch is judged against the guidance it carries. A
  guidance fix merged on the default branch reaches an open PR when that PR
  next merges its base. So a correctness approve of a branch that edits its own
  guidance, `review-checks.toml` or a `docs/review-*.md`, names the edit to the
  person who approves the merge.
- **When gc-toolkit reviews itself, the pack and the rig are the same files at
  two commits.** A branch that edits a check's method, the specialist stance, a
  review formula or a script the review calls is reviewed under the installed
  copy, not its own. A branch that edits `review-checks.toml` or a
  `docs/review-<check>.md` is reviewed under its own edit, because that
  guidance is read at the reviewed commit. The index's rows at that commit are
  laid over the installed copy's.
- **Only a skill's catalog name reaches its installed copy.** A path such as
  `skills/<name>/SKILL.md` resolves against whatever tree the agent stands in:
  another rig's checkout, or in gc-toolkit a reviewer's home worktree or the
  branch under review. None of them is the installed pack. So pack text names
  a skill it tells an agent to load as `gc-toolkit.<name>`, and a path in its
  place is a defect.
- **The pack's scripts are the installed pack's wherever the pack comes
  from.** `gc <binding> scripts-dir` prints the script directory of the pack
  the city imports in its root `pack.toml`, so a city that imports the pack
  from a URL runs the same scripts as one that imports a rig checkout, and no
  step reads a script from the tree it stands in. gc registers the command for
  that city-level import only, so a city imports the pack there as well as in
  its rigs
  ([pack-authoring.md](pack-authoring.md#step-text-and-skills-reach-pack-scripts-at-runtime)).

## How humans engage

The human surface is subject / human gate / conversation / takeaway on native
primitives ([human-engagement.md](human-engagement.md) is the reference).

- **The seats the operator sits with.** Each owns only what a ruling gave it,
  and a new ownership is the operator's ruling
  ([authority-map.md](authority-map.md)).
  - **The po**, the operator's prioritization partner, is one for each rig: a
    session of the rig the operator opens for a sitting, which starts fresh
    each time ([human-engagement.md](human-engagement.md#a-po-sitting)). Its
    backlog refinement works the rig's queue of new work no epic holds, and its
    portfolio sync works the rig's epics, their parks and their priorities, and
    brings back the ideas set aside that it would now place or close. It owns
    the queue's writes, and each placement, set-aside, park and priority move
    the operator agrees to in a sitting. Here the po
    works the platform's coordination hold, `hold:mayor`: Gas City's dispatcher
    reads only its two fixed hold values, whose names are not roles.
  - **Mechanik**, the operator's standing conversation, owns how the city works
    and each act on the live city that a bead states whole and no other agent
    may do, such as a config edit to the town repo worked out from the bead. On
    a turn the operator did not give it, it does only such an act.
  - **The mayor**, one for the city, shows the operator what needs them across
    it and moves each matter they pick to its home: a session of the city the
    operator opens for a sitting as they open a po
    ([human-engagement.md](human-engagement.md#a-mayor-sitting)). It reads the
    operator's mailbox, Gas City's `human`, and each rig's open questions as the
    board counts them. It owns each archive it makes in a sitting and each
    handoff it writes there: a conversation for a decision, the rig's po for a
    priority or new work, an existing writer for work a ruling already
    authorized, the owner's record for an owned matter, and a conversation
    about the missing home for a matter no role owns. It owns no matter past
    its handoff. It implements nothing, places nothing and sets no priority,
    and what `hold:mayor` holds stays the po's. No escalation or fallback
    of the city's names it, so the mail still goes to `human`.
  - **A converse sitting** holds one bead's conversation, below. The patrols,
    the pools and the refinery keep what they own.
- **A subject is the bead a human gate or a conversation is about.** Its notes
  carry the durable outcome of every conversation about it, and the resolve
  reasons of the gates it waits on carry their answers, so whoever works it
  next inherits what was decided. The record is the durable thing; sessions are
  disposable.
- **A human gate is a wait for a person.** Two channels carry a signal, and
  which applies depends on who can answer it. Mail is the agent-to-agent
  pathway: a worker mails the witness, the mail wakes it, and it unblocks what
  it can and promotes what needs a person. A human gate is the human
  engagement: Gas City's native gate (`await_type=human`) on the bead that
  waits, which any pack, formula or person files natively or through
  `human-gate.sh`. The helper files nothing
  while an open gate under the call's situation key already blocks the bead,
  though two writers in the same instant can each file one, because bd keeps
  no idempotency at create. Each gate blocks that
  bead, so the bead leaves `bd ready` and the pool's offer, and bd refuses its
  close, until the gate is resolved with a person's answer as its reason,
  headed `ruled:`, `moot:` or `benign:`
  ([component-model.md](component-model.md#4-where-each-component-sits) has the
  helper's contract). A situation that needs a person is a human gate, not
  mail to the po. A patrol files a human gate on the bead a
  situation is about, or a finding (`patrol-finding.sh`), rather than mail,
  because a patrol sits at the top of the agent tier and has no peer to mail.
  Every reader finds a bead's human gates the one way, through the bead's
  `blocks` edges (`bd_human_gates` in `assets/scripts/bd-lib.sh`), and takes a
  cleared gate's answer from its resolve reason, so a gate holds what it blocks
  whoever filed it. The board folds each open gate onto the row of every bead
  it blocks. An agent that recommends one course on a question records it on
  the bead the question holds, with the act a yes makes, and the board offers
  Accept from that record alone, never from the question's words.
- **A conversation is a task about one subject.** It tracks its subject,
  replies to each human gate it answers through bd's `replies-to` edge, and
  blocks nothing but an open PR's anchor, whose merge it holds until it closes
  or its sitting lifts the hold, and the change its sitting makes, which it
  holds until the hand-off.
  It waits in the operator's queue, assigned to `human`, until
  the operator engages it. `gc-helm.sh open` files one, and so do the
  operator's intake, `operator-intake.sh`, and a caller asking about a bead with
  open children, which a gate on the bead would pause. `gc-helm engage` takes
  the bead's conversation, or files one, and spawns a manual `converse-<model>`
  session under an alias that names it: the sitting. The sitting claims its
  conversation, holds for the operator, answers each gate the operator rules on
  through its conversation's reply, and signs off by resolving those gates and
  closing the conversation, which ends its session. When a ruling sends work,
  the sitting and the operator choose whether it ends at that hand-off or stays
  until the work returns
  ([human-engagement.md](human-engagement.md#a-sitting-that-stays-for-the-return)).
  A stay comes back at the operator's next decision about its work, never
  after it. For work with no PR, the return is due when the work closes. For
  work on a PR, whether it opens one or reworks the PR under discussion, the
  next decision is the approval. The sitting comes back through its own task:
  its conversation waits while the work is out, and Gas City sleeps the sitting
  and wakes it with its thread when the return is due. Once the city has
  finished with the PR and only the operator's part is left, the landing order
  puts the conversation's hold on the PR's merge and releases the
  conversation. A sitting stays for one piece of work at a time, and its
  return outlasts a visit to the sitting and a fresh context for it. On each
  return the sitting discusses with the operator how the result compares with
  what was agreed, and waits for them to settle it. The PR does not merge until
  they do. Settling releases the hold, and leaving the terminal neither
  approves the work nor cancels the return. The board shows a conversation its
  sitting stays in, and the pull request whose merge it holds, as waiting on
  that work, not as asks of the operator. A hand-back the sitting records after
  the one its stay began with makes both the operator's move
  ([human-engagement.md](human-engagement.md#a-sitting-that-stays-for-the-return)).
  The return passes and fails nothing:
  the work's own checks give the verdicts, and the subject closes as it would
  after a hand-off, such as through the validating closer its wait armed
  (`mol-validate-close`,
  [component-model.md](component-model.md#4-where-each-component-sits)). A
  sitting cut short hands the conversation back to the queue, and the next
  engagement resumes it from the record.
- **A takeaway records what a sitting concluded**, and a `blocks` edge onto the
  work the subject waits for, never the prose, is what makes the wait
  machine-answerable ([lifecycle-composition.md](lifecycle-composition.md)).
- **A park decides when work runs.** A park gives a bead a `blocks` edge onto
  a gate of its own, titled with why it is parked and what releases it. bd's
  cascade keeps the routed work under the bead out of every pool's
  offer, work already in flight finishes, and closing the gate releases the
  park. [steering.md](steering.md) says what a park holds and what it does not.
- **A priority decides the order work runs in.** A bead's priority is the
  priority of the bead it follows plus its own shift, so work under an epic
  queues at the epic's priority. A PR's finishing work, which never has a
  parent, runs one level sooner than its anchor, and at P0 once the PR is
  approved. Setting an epic's priority, or a member's shift, re-ranks the work
  that follows it, workflows already poured included
  ([steering.md](steering.md#priority)).
- **The board is render-only.** `services/helm` (helm-svc) derives every row
  per render through gctk's shared readers over the ledger, and from Gas City's
  event log, which holds doctor's runs and each monitor order's last good run.
  It reads no store of its own. Its city page counts the messages waiting in
  Gas City's `human` mailbox and lists none, since the mayor works through them
  with the operator. The write verbs are gctk commands, which skills,
  prompts and the board's write routes call. The po's backlog refinement
  works the queue
  ([steering.md](steering.md#the-queue-the-po-works)). Everything
  works without the board: it spends no state, so it can never be wrong for
  longer than one render.

The discipline throughout is *agents earn every interaction*: prep done before
the operator arrives, the choice framed, every surface branded so the operator
lands on the question rather than re-orienting.

## How lessons compound

The feedback workflow ([feedback-learning.md](feedback-learning.md)) turns
corrective feedback and agents' own suggestions for how agents work into
standing behavior, so attention is never spent twice:

1. **Capture.** Working agents self-report observation beads when a turn
   brings corrective feedback, and file their own suggestions as observations
   too; the `feedback-miner` order sweeps merged PRs'
   review comments, recording review posts from outside the city and
   what self-report missed in the city's own; "learn this: …" is the
   operator fast path. Agents' memory notes are a second intake: a note
   holds what should change the next agent's behavior, and an observation
   holds what is to be evaluated. The distiller judges notes beside
   observations onto the same patterns, and a note leaves memory once its
   pattern's fix has landed or the distiller finds nothing worth keeping in
   it.
2. **Distill.** The `feedback-distiller` order clusters observations into
   patterns and promotes recurring ones as ordinary PRs against the pack —
   prompt edits, lint rules under `tools/lint-learned.d/`, doc changes.
   A fix in code another rig of the city owns is filed as that rig's work, and
   one in a project outside the city is recorded as an upstream finding, whose
   report only the operator sends ([outbound-sends.md](outbound-sends.md)).
3. **Land.** Promotions ride the same work→review→merge pipeline as
   everything else, in the pack or in the repository that owns the code.
4. **Prove.** A lesson is real when a scenario written to trigger the mistake
   that taught it fails without its fix and passes with it, on the model the
   agent that made the mistake runs, not when its change is remembered or
   merged. A fix in code proves itself by its own test. The distiller closes a
   lesson on that proof, or as unproved when its scenario shows the mistake too
   rarely to prove the fix, and reopens it when its scenario fails again on
   today's agents or its mistake is raised again. A scenario in which the
   mistake does not show closes nothing, and when its builder cannot write a
   better one, the lesson goes to the operator as a conversation. The
   scenarios of a lesson closed on that proof also give the retirement pass
   evidence of whether its rule is still needed, which retires nothing by
   itself.

Doctor is the same idea applied to structure: its checks assert invariants
from [component-model.md](component-model.md) §3 against the live ledger and
guard pack structure, so a property that stops holding fails a named check
instead of waiting to be rediscovered.

## The consistency test

A proposed capability must trace a straight line from a belief in
[foundation.md](foundation.md), through a primitive in
[component-model.md](component-model.md) §1, to one of the six workflows
above. [component-model.md](component-model.md) §4 indexes where every
existing component sits. Concretely
([component-model.md](component-model.md) §5):

- **Adding a component** — it must answer §1's "cost of not having it" column.
  If it cannot, it is a repair pass for a writer that should be fixed instead.
- **Adding a state** — declare it in `lifecycle/lifecycle.toml` and name its
  writer, or it does not exist.
- **Adding a metadata key** — it is state; register it in `lifecycle.toml`.
- **Adding an invariant** — name its doctor check in the same PR.

Before any of these, a capability that adds operational surface shows that Gas
City does not already ship it. It names the Gas City primitive it looked for
and why none covers the need, citing Gas City's own documentation, and a pack
noun has its warrant in [warrants.md](warrants.md). The arch check's divergence
lens holds a change to this ([review-arch.md](review-arch.md)).

If a capability fits none of the workflows, that is the signal, and it points
one of two ways: the capability is miscast and should be recast onto the
primitives, or the model must move deliberately — and because architecture
derives from foundation, sometimes the belief upstream is what has to move
first. Either way the change is a decision on the record, not a drift.

## Decisions

- **The operator's approval is the one permission to merge a PR the city
  opens.**
- **The pack keeps no landing state of its own beside Gas Town's pending
  record.**
- **No display reads GitHub.** The board, a PR's status label and
  `gctk pr status` derive a PR's status by the evaluator's one rule from the
  GitHub read the one-PR update saved on the PR's bead and the store as it is
  at the read. Every reader of GitHub draws on one API allowance.
- **GitHub's data on the city's PRs serves the city in two loops: learning
  what changed, the saved read the city shows and works from, and what an act
  reads before it acts.** The PR
  watch, the first loop, learns which PRs the city owns changed and keeps each
  one's GitHub read saved on its bead. The landing order, the second loop,
  decides each record on that saved read and the store's record of what the
  city did, and never reads GitHub to learn whether a record has work. The
  evaluator's answer is computed at each read and stored nowhere.
- **A check failing on a rig's default branch becomes work.**
- **The merge checks GitHub before it acts,** since a merge made in error
  puts work on the target, which no run takes back. Every other act reads of
  GitHub only what it changes, but the gate of an approved PR GitHub holds
  back, which reads what the PR's base asks of the merge, since the saved read
  holds only the PR's own side.
- **A review, a hold or a change of base that arrives after the merge's re-read
  is not part of the landing order's decision to merge,** even when GitHub
  carries out the merge request after it.
- **The landing order is the one path that admits work on a pending record.**
- **An approval stands across a push until triage reads the change as
  material.**
- **No city push rewrites or overwrites a PR's commits,** so the PR keeps the
  commits its approval and its threads were given on.
- **No machine checks a landing's transitions,** and the doctor checks the
  beads after they are written.
- **After the hand-off, a sitting's change takes every step a polecat's
  takes,** as the head a sitting pushes onto an open PR takes every step any
  head takes, and the sitting is not one of their checks.
- **A copy of a rig's UI that a session runs from a change's tree serves
  fixture data,** never the live city's. The city's configuration, never a
  rig's own tree, names each rig whose app reads the city. For such a rig, the
  live city is kept out of reach of the rig's start command that runs the copy,
  but not of an app the command starts through the host's simulator service,
  such as an iOS app, so the command keeps that app on fixture data. Any other
  rig's start command reaches what the rig's tests reach, the live city
  included.
- **What only a yes may do, Accept does, never the gate's close.** Any answer
  closes a gate, so a recommendation whose yes lets the waiting work go on only
  answers the question, and that work's own wait carries it on.

## Debt

Each entry is a place where what is built falls short of the sections above,
why a reader must know it, and the work that retires it.

- **`gc-helm.sh` still carries the conversation verbs.** open, engage,
  attach and dismiss run as shell, and gctk reaches open and the read-only
  resolve through the script. tk-ssm8qns.15 moves them into gctk. Its handback
  verb only hands a sitting's hand-back to `gctk conversation handback`, for a
  sitting whose prompt was rendered while the verb was the writer, and
  tk-k7ci43w removes it once no such sitting is open.
- **No pool builds the town repo yet.** A town-repo change past a config edit
  still goes to the mechanik, whose prompt and writers hand it every town edit,
  and its wake text still has it act on whatever it finds on a turn the
  operator did not give it. Armed work in the city store never starts. A reader
  routing town work must know the pool is not there yet. The initiative
  tk-6u51vln builds the town pool and its landing and moves the writers and the
  mechanik's prompt, and tk-as1yzal builds the city store's pass.
