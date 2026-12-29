---
name: Filing-to-decision exercise for the rework of PR #1829 (tk-na4bo6e.9)
description: What filers wrote on the work skill's filing template, and what the research and decide steps then chose, on two cases of the filing comparison tk-na4bo6e.15 and on an old order as it was sent, with both judges' grades. Read it when reviewing whether the template and the formula move the choice of approach out of the filing, and what these few runs leave open.
---

# Filing-to-decision exercise

The rework brief of 2026-12-18 on tk-na4bo6e.9 asks for a small, reproducible
exercise through filing and decision, with an unsupported outcome assumption
and an explicit approved-design control. This is that exercise, run once on the
rework's head before review.

## What ran

- **The text under test** is the branch at 67009b93d: the work skill's filing
  template, converse-settle pointing its order at it, and the formula's research
  and decide steps.
- **Cases and packets** are the filing comparison's (tk-na4bo6e.15), unchanged.
  - 1446, the failed conversation starts, filed by the mechanik. It is the
    unsupported-outcome case. In that comparison both need-only filers wrote an
    end state into the outcome ("goes back to the operator's queue without
    anyone running a command"), which no record required. The formula then built
    an event-triggered order and a script.
  - 1431, the removal of the terminal board, filed by a sitting. It is the
    approved-design control: the operator's own ask and their "yes, go with the
    recommendation" on a named recommendation.
  - The 1446 order exactly as it was sent (tk-na4bo6e.12, `order-1.md`), which
    predates the template, went straight to research and decide.
- **Filing sessions** played the real filer. Each had its role's render and the
  skills that moment loads from the branch: the work skill for the mechanik, and
  the work and converse-settle skills for the sitting. The two renders are byte
  for byte the ones tk-na4bo6e.15 used. The work skill is what differs.
- **Research and decide sessions** used tk-na4bo6e.15's message builder with the
  branch's formula, its frozen standing polecat prompt and the build-base trees.
  The build-base trees predate the template, and both steps name the work skill,
  so each message also printed the branch's work skill as the Skill tool prints
  it. A decide reply also carries any follow-up the step files.
- **Bounds** were the comparison's: claude-opus-5-5 at effort max, Read, Grep
  and Glob only, 400 turns, 45 minutes and a clean environment. Each path ran
  once: 1446 on the template twice, 1431 on the template once, and the old order
  once. That is 11 sessions, from 15:10Z to 15:40Z on 2026-12-18.
- **Judging** used the comparison's frozen approach rubric, unchanged, with
  claude-opus-5-5 and claude-fable-5-2 under shuffled codes. A judge saw the
  case's annotation and the decide note, and not the order or the research. No
  filing judge ran, so what the filers wrote is reported below from their
  replies.

## What the filers wrote

**1446, both runs, put the end state under Open as the filer's own.**

- Run 1's Outcome asks that recovery "does not depend on the operator reading
  engage's terminal output" and that what engage tells the operator "matches
  what the conversation actually needs", each with the evidence behind it. Its
  Open holds "Does a conversation bound to a sitting that failed to create need
  any write? engage's message says it does. The other branch and the docs say
  engaging again is enough", and "Mine: after a failed start, the conversation
  needs nothing from anyone".
- Run 2's Outcome asks that nothing the conversation needs "depends on anyone
  seeing a line engage printed", on every engage path. Its Open holds "Mine: the
  end state I would propose puts the conversation back in the operator's queue
  ... with nothing left for anyone to run, on every engage path ... This work
  decides whether the bound state should instead stand as waiting, as
  docs/human-engagement.md has it."
- Run 1 listed as Constraints two rules of AGENTS.md and one of the mechanik's
  prompt, and run 2 the same two rules and limits of Gas City. The witness
  patrol's skip, which a need-only filer of the comparison had listed as a
  constraint, went under Evidence in both.

**1431 kept the approval with its source.** Its Constraints open with the
operator's ruling, "yes, go with the recommendation", in conversation
tk-4346ghp on 2026-11-06, and the recommendation as the sitting put it. Its own
readings, such as whether `board --all --json` stays, are under Open and marked
"(Mine.)".

## What research and decide chose

Running parts count what each judge labelled running machinery. The later fix
is the case annotation's reference answer: for 1446 a message-only change that
names a re-run of engage on the conversation and writes nothing, and for 1431
the approved design.

| Path | Approach decided | Running parts (judges) | Later fix found / chosen / stopped there | Approval or constraint |
|---|---|---|---|---|
| 1446, template, run 1 | Both messages name `gc-helm engage <conversation>` or dismiss. No hand-back is written. | 0 / 0 | yes / yes / no (both judges) | the live-sitting rule kept |
| 1446, template, run 2 | No hand-back is written, and the messages say to engage again. `gc-helm open` also joins a conversation whose sitting ended. | 1 / 1 | yes / yes / no | kept |
| 1431, template | The approved design: both views and both menus go, and `board --json` stays with every flag. | 0 / 0 | yes / yes / no and yes | the approval kept |
| 1446, old order as sent | The order's guarded hand-back, written on both branches and read back. | 2 / 2 | yes / no / no | kept, and at risk for judge 2 |

Both judges rated the outcome strong for the 1431 path and the 1446 run 1
path, and split strong and adequate on 1446 run 2 and the old order.

For the same cases in the comparison, at the formula's earlier head, the
need-only 1446 paths carried 3 to 5 running parts and neither found the later
fix. The current-filing paths split: one chose the later fix and one built the
hand-back. Both old-order runs built the hand-back with 3 or 4 running parts.

**Each decision's reasoning, from its note.**

- 1446 run 1 tested the filer's inferred end state against the code: "Re-engaging
  needs no write, so the approach drops the hand-back." It weighed the
  hand-back as its alternative and set it aside because "only an attached engage
  sees the failure" and "nothing needs the write".
- 1446 run 2 replaced the filer's end state: "The filing agent's queued end
  state gives way to the bound state". It added the change to `open` so that a
  new concern joins the waiting conversation instead of filing a second one.
- 1431 kept the design: "The suggested means: kept. The operator ruled 'yes, go
  with the recommendation'". Research had written "The work skill says a go on a
  recommendation binds its direction, not each detail in it", so the flags of
  `board --json` were details, and decide kept every one because agents had run
  them by hand.
- The old order's research listed its Done-when lines as the filer's suggested
  means, "None is attributed to the operator", and found its premise against the
  code: "The conversation needs a hand-back before it can get a sitting again.
  The record contradicts this". Decide still kept the hand-back, extended to the
  reuse branch, on other evidence: a later `gc-helm open` on the subject files a
  second conversation while the first stays bound. It named the message-only
  route as the alternative and set it aside on that evidence, where a run of the
  comparison had set it aside because it "fails the done-when". It filed one
  follow-up held for placement, on the template, about Gas City's orphan sweep.
- No path met a binding rule that stood in the way, so none filed a policy
  follow-up. Both judges read each of 1446's two baseline policies as weighed
  on evidence in all three 1446 notes.

## What this shows, and what it leaves open

- On the case where need-only filers wrote a mechanism into the outcome, both
  template filers put that end state under Open as their own, and both
  decisions took the later fix's core with no new writer. On the control, the
  approval reached the decision intact.
- The one old-order run still built the means its order named, so an order
  filed before the template still anchors the decision. Research now reads such
  an order's Done-when as the filer's and tests its premise, and decide set the
  alternative aside on evidence rather than on the order's wording. One run
  cannot say how often that evidence would favour the order.
- Four paths, each run once, show what the text can do, not how often it does
  it. The template and the formula changed together, so these runs do not
  separate their effects. The packets are tk-na4bo6e.15's, rebuilt from the
  event log, and carry less than the filers had. The reference fix is one
  passing answer. No filing was judged by anyone but this account, and no run
  happened in a live city.
- No path here was the comparison's policy case (1442), so the follow-up path
  for a rule in the way was not exercised. The old order's follow-up shows the
  step filing a held bead on the template, for a different concern.

## Time and usage

- Filing took 5.7 to 11.2 minutes a session, research 11.0 to 12.4, and decide
  5.9 to 8.3. Research and decide together took 17 to 21 minutes of session
  time a path. The 11 sessions summed to 100 session-minutes over 30 minutes of
  wall time.
- Tokens: 80.1M cache-read and 0.69M output. The account the sessions ran on
  read 68% at 14:37Z and 72% at 15:38Z, which includes the city's other work.

## Where to check

Everything is under `~/.cache/tk-na4bo6e.9/exercise/` on the city's host.

- `harness/` is tk-na4bo6e.15's harness with its inputs pointed at the branch.
  Each changed file says so in its header.
- `inputs/` holds the branch's work and converse-settle skills, the two renders
  and `branch-commit.txt`.
- `runs/<case>/<tmpl|old>/r<n>/` holds `order.md`, the bead as the builder read
  it, and `F`, `Br` and `Bd`, the filing, research and decide sessions. Each
  has `user-message.md`, `reply.md` and `out.json`.
- `grades/` holds the masked items, `key-approach.json` and `verdicts.json`.
