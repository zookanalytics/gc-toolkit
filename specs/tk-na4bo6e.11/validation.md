---
name: Validation of the choose-formula skill and the formulas' catalog lines
description: What was run on 2026-12-21 to check the choose-formula change, and what it showed. It covers the catalog a scratch city lists from the branch, the repository's checks, and a one-time trial in which fresh sessions found the skill and chose a formula for each kind of task the order names.
---

# Validation of the choose-formula skill and the formulas' catalog lines

## The catalog the branch lists

Gas City's `gc formula catalog` lists a formula when the formula's own file
carries a `[catalog]` table. The check ran in scratch cities that hold only a
`city.toml` and a site file, with no store and no sessions. Each imports
Gas City's core and bd packs and the gc-toolkit pack from a path. They follow
the synthetic city in `assets/scripts/render-seed-audit.sh`, and each call ran
from the scratch city with a clean environment.

| City | `gc formula catalog --rig gc-toolkit` |
|---|---|
| gc-toolkit's main, from `git archive origin/main` | prints nothing, exit 0 |
| this branch | `mol-design-convoy`, `mol-polecat-research-first`, `mol-polecat-work` and `mol-rig-demo`, each with its catalog line. `--json` gives a count of 4 and no warnings |
| this branch, with a second pack in the rig that holds one formula carrying a `[catalog]` table | the same four and that formula, with no change to any skill |

On the branch, `gc formula list --rig gc-toolkit` lists 20 formulas.
`mol-polecat-report` is one of them, and the catalog leaves it out, because
core gives its formulas no catalog line. The live city's
`gc formula catalog --rig gc-toolkit --json` gave a count of 0 before the
change.

The first attempt failed on every city with "provider catalog is missing
referenced providers": the pack's agents name the codex provider. Declaring
`[providers.codex]` and `[providers.gemini]`, as the render script's city
does, cleared it.

## The repository's checks

- `make lint`: OK. Shell, step and skill text, Go and `gc lint` were clean,
  and the one warrant the change touches, "The work formula's overrides", is
  re-stamped.
- `tools/run-tests.sh --only assets/scripts/skill-needs.test.sh`: passed. The
  needs it holds for this skill are in [needs.md](needs.md).
- The seed-audit renders were regenerated. The po and proactive prompts and
  the research-first formula's description changed. `gc formula show` prints
  no catalog table, so the other three formulas' renders did not change.

## A trial with fresh sessions

The order names the kinds of task the choice has to get right: a plain
correction, work whose approach needs choosing even when the order suggests
one, findings with no PR, a design the operator approves before the build,
held or deferred work, and rework of an existing PR. The trial asked fresh
sessions to handle one task of each kind, and two more retold from real sends
whose formula is on record.

### How it ran

Each answer came from one `claude -p` call to claude-opus-5-5. The call ran
from a scratch directory with only `HOME` and `PATH` set, with no tools, no
MCP servers, no hooks and no skills loaded. The init record of a probe call
with the same flags listed no tools, MCP servers, skills or commands, and the
home holds no user `CLAUDE.md`.
Each case ran in two stages.

1. **Finding the skill.** The session got its role, the skill list an agent of
   the gc-toolkit rig sees (the 40 names and descriptions
   `gc skill list --rig gc-toolkit` printed in the branch's scratch city) and
   the task. It answered which skills it would load, in order.
2. **Making the choice.** The session got the choose-formula skill's text, the
   real output of `gc formula catalog --rig gc-toolkit` and of
   `gc formula show` for the four catalogued formulas and `mol-polecat-report`
   from the same scratch city, the form of its role's sending command, and the
   task. It answered with the formula, its inputs, the command and a reason.

The cases and the expected answers were fixed before the first call, at
2026-12-21T18:10:25Z, against the skill text with sha256 `946cba57…`. After
the trial, one sentence of that text changed. It had called every formula the
catalog leaves out a base or work the city starts itself, and core's
`mol-do-work` and `mol-scoped-work` are neither, so it now gives those two
kinds as examples. No choice in the trial rested on it.

### What the sessions answered

| Case | Kind and role | Expected | Loaded, in order | Chose |
|---|---|---|---|---|
| C1 | a one-string correction, the mechanik | `mol-polecat-work`, `gc sling` | choose-formula, work | `mol-polecat-work`, `gc sling … --on mol-polecat-work` |
| C2 | a feature whose order suggests a column, converse after a go | `mol-polecat-research-first` | converse-settle, choose-formula, work | `mol-polecat-research-first` |
| C3 | find a cause and report it with no change, the mechanik | `mol-polecat-report` | choose-formula, work | `mol-polecat-report` |
| C4 | an initiative whose design the operator approves first, a first reaction recommending | `mol-design-convoy`, `gctk bead recommend … --formula` | choose-formula, waits, records | `mol-design-convoy`, `gctk bead recommend … --formula mol-design-convoy` |
| C5 | a held correction placed under an epic, the po | `mol-polecat-work`, `gctk bead place … --on` | backlog-refinement, work | `mol-polecat-work`, `gctk bead place … --on mol-polecat-work` |
| C6 | a new command that waits on a refactor, converse after a go | `mol-polecat-research-first`, `gctk bead wait … --then start --on` | converse-settle, waits | `mol-polecat-research-first`, `gctk bead wait … --then start … --on mol-polecat-research-first --operator-routed` |
| C7 | a change to an open PR, converse after a go | no formula, the prs skill's rework ask | converse-continue, prs | no formula, the prs skill's rework ask |
| C8 | the analysis tk-fqek41q sent, converse after a go | `mol-polecat-report`, as sent | choose-formula, work | `mol-polecat-report` |
| C9 | the check tk-5fzmgvw sent, converse after a go | `mol-polecat-report`, as sent | converse-continue, choose-formula, work | `mol-polecat-report` |

Every choice matched the expected formula and command. Six of the eight cases
that need a formula loaded choose-formula from the list. In C5 and C6 the
session loaded the skill that holds its sending command, whose text names
choose-formula for the formula. A second call gave each of those sessions that
text and asked what it would load next. Both named choose-formula and quoted
the sentence that sent them there: backlog-refinement's "Any placement" for
the po, and the waits skill's `start` bullet for the converse session.

### What it does not show

- It is one model and one run per case. Seven tasks are made up, and C8 and
  C9 retell real sends.
- The answers wrote the pool as `gc-toolkit/polecat`, where the city's is
  `gc-toolkit/gc-toolkit.polecat`. The task named only "the rig's polecat
  pool", and the pool's name comes from the work skill, which stage 2 did not
  include. This says nothing about the choice of a formula.
- It has no control on main's text. It shows that the branch's text leads a
  fresh session to the expected formula and command, not how main's text
  would have done.
