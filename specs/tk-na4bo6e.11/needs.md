---
name: Real needs behind the choose-formula skill's description
description: The needs agents stated, in their own words, just before they looked up which formula to send work on, with where each was found and what the agent did next. Records how the choose-formula rows of assets/scripts/skill-needs.test.sh were chosen, and how the skill's description was worded so it wins them without taking the work skill's needs.
---

# Real needs behind the choose-formula skill's description

The `choose-formula` skill takes the choice of a formula over from the `work`
skill. An agent finds a skill by its description, so this one has to win the
needs that send an agent looking for a formula, and leave the needs of `work`,
`waits`, `records` and `prs` to them. `assets/scripts/skill-needs.test.sh`
checks both on needs agents really stated.
[specs/tk-fqw7x2b/hunts.md](../tk-fqw7x2b/hunts.md) records the needs the
check already held and how its scorer works.

## Where the needs came from

The search ran on 2026-12-21 over the city's Claude session transcripts
modified in the 60 days before it. Of 10,266 files, 181 mention a formula. A
script split each agent message in them into sentences and kept each sentence
matching "which formula", "what formula", "right formula" or "formula to" use,
send, route or sling. That gave 20 sentences.

A sentence went into the check when it states the need to choose the formula
some work goes on, in a session working on gc-toolkit, just before the lookup.
Five did. The other fifteen were left out:

- Ten state no such need. Nine, from polecats working on the pack, are about
  formulas as code, such as which formulas have a load-context step or which
  formula suites ran. One narrates this bead's own search.
- Two ask a second question in the same breath: "Two quick checks before I
  answer: what the PR's visit comment publishes from this conversation, and
  which formula new work in this repo takes." and "Before recording the hold,
  I'm checking which formulas a rework and a new piece of work go on, and what
  the PR's status says still holds it." The check needs one skill to win, so
  it leaves out a need that two skills answer, as hunts.md does.
- One reports a finding rather than a need.
- Two came from sessions working on other rigs, whose content stays out of
  this repository.

Hunt 5 of hunts.md, the drawing-board need, already stood in the check as a
need for the work skill's formula choice. It moves to `choose-formula`.

## The needs

| # | Need (verbatim) | Role, session, time (UTC) | What it looked up | What it did |
|---|---|---|---|---|
| h5 | "Since the drawing-board work is a **design** task, let me check which formula routes a design/spec pass while the subagents finish." | converse, tk-hpjrr0, 2026-10-02T16:26:47Z | as hunts.md records | as hunts.md records |
| 1 | "One last lookup (which formula a findings report runs on), then the framing goes up." | converse, tk-fqek41q, 2026-11-17T00:23:58Z | The work skill, then `gc formula list` and `mol-polecat-report`'s description | Recommended one report, and at 00:52Z filed it and slung it on `mol-polecat-report` |
| 2 | "I'm checking which formula should carry the design work before I post my recommendation." | converse, tk-j3x4yo5, 2026-11-25T16:51:52Z | `gc formula list` filtered for design and spec, then `gc formula show mol-design-convoy` | Recommended `mol-design-convoy` in the framing it posted at 16:53:43Z |
| 3 | "First checking which formula fits the comment clean-up, since it changes no repo." | po, 2026-11-27T03:21:15Z | The descriptions and steps of `mol-polecat-work`, `mol-do-work`, `mol-scoped-work` and `mol-polecat-report` | Placed the bead on its own on `mol-polecat-report`, noting "It changes no repository, so it is sent on mol-polecat-report" |
| 4 | "Next I'm checking which formula the fix would go out on, so the framing can name it, and then I'll record the hold and post." | converse, tk-eeqecvz, 2026-12-15T07:08:29Z | The work and waits skills, then the formula list of the rig the fix was for | Named `mol-polecat-work` in its framing, and slung the fix on it at 18:11Z, after the ruling |
| 5 | "Before I write the framing, I'm checking which formula the `work` skill gives an investigation like this." | converse, tk-5fzmgvw, 2026-12-17T07:56:03Z | The work skill's formula section, then `gc formula show mol-polecat-report` | Recommended a check, and on 2026-12-18 at 14:53Z slung it on `mol-polecat-report` |

Four of the five new needs come from converse sessions that chose a formula
in order to name it in a framing or a recommendation, before anything was
sent. The description therefore names the recommendation as well as the send.

The transcripts, under the city's Claude projects directory:

1. `…-converse-claude-fable-gc-toolkit-tk-fqek41q/7bb20dd6-4306-4e09-9023-7a32aefed97a.jsonl`
2. `…-converse-claude-opus-gc-toolkit-tk-j3x4yo5/635aede6-6645-47ed-bf18-842b4374d57d.jsonl`
3. `…-gc-worktrees-gc-toolkit-po/f6c8a4df-1949-45a6-9e46-17f3f935e842.jsonl`
4. `…-converse-claude-opus-gc-toolkit-tk-eeqecvz/27d128f0-2e9b-459e-92f3-5ccf703085e8.jsonl`
5. `…-converse-claude-opus-gc-toolkit-tk-5fzmgvw/0cc7eb9b-3933-478a-bc0b-d96552df7d93.jsonl`

## How the description was worded

The check's scorer weights each word a need shares with a description by one
over the number of descriptions that carry it. A word added to
`choose-formula`'s description halves its weight for every skill that already
carries it, so a wording that wins a formula need can cost `work` one of its
own.

- The first description lost four of the six needs. Hunt 5 went to `work` on
  "route" and "task", need 2 on "carry" and need 5 on "write". Need 3 went to
  `portfolio-sync` on "since".
- "The formula that carries a task you send, route or recommend" won every
  formula need. It tied `work` with `backlog-refinement` on hunts.md's capture
  ("carry out the routing"), and with `commit-conventions` on its hunt 0
  ("Before I route"), because "carry" and "route" lost half their weight for
  `work`.
- "Not for routing or sending the work" put "route" in again. Hunt 0 still
  tied, and need 2 went back to `work`.
- "The formula to route work on, or to name in a recommendation" wins all 25
  needs in the check. Its narrowest wins and losses are need 1, at 0.79
  against `review-look`'s 0.62, and hunts.md's hunt 22, which `prs` wins at
  2.08 against this skill's 1.83.

The check's pins on the text of the formula choice move with it: the skill
reads `gc formula catalog --rig <rig>`, carries no one formula's variables and
sends an agent to no doc, and the work skill no longer says what a send that
names no formula runs.
