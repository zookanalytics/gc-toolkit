---
name: Gas City search for mol-polecat-research-first (tk-na4bo6e.9)
description: The primitives searched in Gas City and gascity-packs for a builder formula that researches and decides before the build, with what each covers, why the formula hands the build to mol-polecat-work by a sling instead of extending it, why upstream's staged builder chain was not taken, and why the filing template uses none of bd's description sections. Read it when reviewing the formula's steps, as AGENTS.md asks of a change that adds a cluster of formula steps.
---

# Gas City search for mol-polecat-research-first

This change adds one formula, `formulas/mol-polecat-research-first.toml`, with
three steps (`load-context`, `research`, `decide`) and no script, key, order or
bead kind. Each need below names the primitive searched, at
`gastownhall/gascity` main 796fdf1c36c0 (2026-12-13) and
`gastownhall/gascity-packs` 003b0da0707a (2026-12-11).

It adds no entry to [warrants.md](../../docs/warrants.md). A formula needs no
warrant ([foundation.md](../../docs/foundation.md#boundaries), rule 1). This one
keeps no state or mechanism in Gas City's place: its research is a comment and
its decision a note, and its gate is the pack's, under a warrant this change
does not touch.

## Put two steps before mol-polecat-work's build without copying it

**Not covered by `extends`, advice or expansion.** Gas City names every step of
a composed formula after the composing formula, not the one that declared it:
`toRecipeWithGraph` flattens the steps under `f.Formula`
(`flattenSteps(f.Steps, f.Formula, ...)`, internal/formula/compile.go). So a
formula that extends mol-polecat-work renames each inherited step from
`mol-polecat-work.<step>` to `<child>.<step>`. mol-polecat-work's own step text
passes those names to `assets/scripts/claim-close.sh`, which closes a step only
when its `gc.step_ref` matches exactly. work-gate.sh, work-setup.sh and
work-submit.sh default `--step` and `--formula` to mol-polecat-work's names. A
child formula would have to override load-context, workspace-setup,
preflight-tests and submit-and-exit, a copy of the standard flow, or the
standard formula's steps would have to change, which this change does not do.

The insertion itself has no clean form either. `mergeSteps`
(internal/formula/parser.go) replaces a parent step whole, so giving
`implement` a new `needs` means restating core's implement text. An advice rule
inserts steps before a target, but `adviceStepToStep`
(internal/formula/advice.go) gives the first inserted step no `needs`, so the
research would start at pour, beside the gate it must follow. An expansion
(`compose.expand`, internal/formula/expand.go) wires the dependencies, but it
needs a second formula file and still renames every inherited step.

Upstream's own extensible variants show the convention that would make
mol-polecat-work extensible: core's mol-polecat-commit and mol-polecat-report
check their step by `endswith(".<step>")`. mol-polecat-work's steps do not.

## Run the build as the standard formula, unchanged, after the decision

**Covered: `gc sling`.** `checkLegacySourceWorkflowConflict`
(internal/sling/sling_core.go) refuses only a second live run of the same
formula on a bead: "distinct formulas concurrently targeting one bead are
legitimate" (#5420). So the decide step slings the bead to its pool with no
formula named while its own run closes, and the pool's default formula,
mol-polecat-work in every polecat pool of the city, builds it. The sling merges
the rig's `formula_vars` and resolves `base_branch` from the bead's target
(`buildSlingFormulaVars`, internal/sling/sling.go), so the build is an ordinary
dispatch. The decide step passes this run's `base_branch` and the bead's
`merge_strategy`, because a sling with no `--merge` stamps the rig's default
strategy (`SlingMergeStrategy`), which in a rig that sets one would replace a
stage's `mr`.

**Considered: `drain`**, Gas City's canonical way to run a formula over a
convoy's members (engdocs/drain-fanout.md), which upstream's build-basic uses
for its implementation. A drain would hand the build every var this run was
poured with. A sling stores on a run's root every var it pours the run with,
the rig's `formula_vars` and `base_branch` among them, whether or not the
formula declares them (`buildSlingFormulaVars` and `stampGraphV2RootMetadata`,
internal/sling/sling.go). A drain item takes those vars, and its own formula's
defaults fill in the rest (`ensureDrainItemRoot`, internal/dispatch/drain.go,
and `EffectiveRecipeRuntimeVars`, internal/graphv2/invocation.go). The decide
step's sling carries only what the paragraph above names, beside the rig's
`formula_vars` the sling adds itself, so a var a caller passes on the send to
this formula reaches the build only when it is `base_branch`. This formula
declares no var but `base_branch` and `binding_prefix`, and the sling sets
`binding_prefix` for the build as well.

A drain also changes how long this run lives. A drain step closes only once
every item's run has closed (`completeDrain`, internal/dispatch/drain.go), so
this run would stay live through the whole build. No formula in this pack runs
a drain, so the standard flow's scripts and readers have not met a drained run.
The sling starts the build as a run this one does not wait on, as the pack's
design convoy starts its builds (formulas/mol-design-convoy.toml), at the cost
of one command in the decide step.

## Hold the research to the gate the build's first step makes

**Covered by the pack's gate, under its warrant.** Gas City keeps one live run
of a formula on a bead and nothing more, so the pack's load-context gate,
`assets/scripts/work-gate.sh`, refuses a bead that is finished, parked, held by
a wait or in another live run ([warrants.md](../../docs/warrants.md#the-work-formulas-overrides)).
This formula calls it with its own step and formula names. The warrant's
trigger for the gate has not fired: core's load-context in
`internal/bootstrap/packs/core/formulas/mol-polecat-base.toml` at 796fdf1c36c0
still refuses nothing. The formula's first step is
named `load-context` because gctk reads a run as not started only while an open
step's ref ends in `.load-context` (`pastLoadContext`,
services/gctk/waits/run.go), which is what lets a park on an ancestor hold the
research as it holds a build.

## Run each step in a session of its own

**Not covered.** A continuation group binds a run's steps to one session
(core's graph-worker prompt, "Continuation Group — Session Affinity"), and
`gc.session_affinity` is "an advisory marker no routing path reads"
(cmd/gc/pool_session_name.go). Nothing gives a step a fresh session. The
research and decide steps each end their session with `gc runtime drain-ack`
once they close, as the standard flow's implement does, so the decide step and
the build each start in a session that did not run the step before them.

## Upstream's staged builder chain

**Read, not taken.** gascity-packs publishes `build-basic`, which extends
`build-base`, beside `planning-base`. The pack's requirements mark it
`Status | Pilot` (gascity/REQUIREMENTS.md). Its requirements stage asks for user
stories and its plan stage for the current system
(gascity/assets/workflows/build-basic/requirements.md and plan.md). No stage asks
what to reuse, what established practice applies or what the work costs to keep
running, and its plan review weighs public interfaces as a risk rather than
asking how the work fits the surfaces beside them (plan-review.md). It runs
requirements, plan, plan review, decomposition, a drained implementation, a
review loop, finalize and publish, routes its stages to role agents of its own
through `gc.run_target`, such as `gc.requirements-planner`, `gc.design-author`
and `gc.publisher`, and publishes its own PR. This rig trialed it in August and
kept the idea of a session per stage
([build-factory-trial-reactions.md](../2026-08-fresh-start/build-factory-trial-reactions.md),
"Recommendation: ADAPT"). This formula keeps that idea in two steps and builds
through the pool's own formula.

## Where the findings and the decision live

**Covered: bd's comments and notes.** The research findings are one comment on
the work bead, and the decided approach is one note on it, where the
[records skill](../../skills/records/SKILL.md) puts an account of the work and
a decision. No key or state is added.

## A template for what a filed bead's description holds

**Searched in bd, not used.** The filing template is prose in the work skill's
File new work, and it adds no key, state or check. bd keeps its own notion of a
description's sections: `IssueType.RequiredSections` in
`internal/types/types.go` of `github.com/steveyegge/beads` at v1.3.4, which
`bd lint` and `bd create --validate` check as markdown headings. For a task its
one section is `## Acceptance Criteria`, "Define criteria to verify
completion", and for a bug `## Steps to Reproduce` as well. `bd lint --help` in
bd 1.4.0 (98652e20e), the version the city runs, lists the same sections and
says a built-in requirement is never relaxed, only added to through
`lint.sections.<type>`. A check on those headings would ask every task for
criteria its filer sets, the shape the template replaces with outcomes that
carry their source, so the template uses none of them and turns on no bd check.
