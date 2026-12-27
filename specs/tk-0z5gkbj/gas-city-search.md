---
name: Gas City search for reading a run from the run (tk-0z5gkbj)
description: The primitives searched in Gas City for telling what a run is, and what an arm's formula would start, without its formula's name, with what each covers. It backs the first_reaction and validating_closer step marks and gctk's read of a formula's steps through gc formula show. Read it when reviewing that surface, as AGENTS.md asks of a change that adds a metadata key or grows a gctk adapter.
---

# Gas City search for reading a run from the run

gctk's readers tell three kinds of run apart from work: a first reaction, which
reads its bead once and works none of it, a validating closer, which checks its
bead once other work lands, and a review run, which judges a PR. They also tell
whether an arm's formula would start a validating closer. This change reads
each from what the run or the arm carries, so a run of any formula is read
right. It adds two step marks, `first_reaction` and `validating_closer`, and a
read of a formula's steps in gctk's runtime adapter, `City.FormulaSteps`. It
adds no key for a review run. Each need names the primitive searched, at
`gastownhall/gascity` main ed1c7c63551d (2026-12-26).

## Say what a run is, on every path that pours it

**Covered: a step's metadata table.** `stepToBead` in
`internal/molecule/molecule.go` copies every key of a step's `Metadata` onto the
step's bead at the pour, with the formula's vars substituted, so whatever path
pours the formula, a sling, a cook or a person, the run's steps carry what its
formula declares. The pack's `work_gate` mark already composes it. The two new
marks compose it the same way, and `lifecycle/lifecycle.toml` defines them.
The scratch-city acceptance test (`TestCityAcceptance` in
`services/gctk/internal/gascity/acceptance_test.go`) pours each marked formula
with the city's gc and reads the mark on its step's bead. A copy of the tree
with both marks removed from the formula files fails it, on the show and on the
pour.

The other places a formula could say what its run is do not reach the run:

- `Formula.Metadata` (`internal/formula/types.go`) is formula-level metadata
  for inspection, and its own comment says that, unlike step metadata, it is not
  copied into bead metadata.
- `Formula.Type` names workflow, expansion or aspect, which every run gctk
  reads shares. `Formula.Catalog` (`CatalogMetadata`) carries a name and a
  description for the catalog's discovery and reaches no bead.
- A root's metadata beyond Gas City's own stamps comes from the caller: `gc
  formula cook --meta` pairs (`stampFormulaCookRootMetadata` in
  `cmd/gc/cmd_formula.go`). A formula cannot set it, and a sling sets none.
- `gc.kind` reads `workflow` on every root, and `gc.formula_name` names the
  formula, which is the name this change stops reading.

The marks keep nothing in the platform's place: each is a formula's
declaration about its own runs, which Gas City carries as it carries any step
metadata. They are no pack noun, so they take no warrant.

## Tell whether an arm would start a validating closer

**Covered: `gc formula show <name> --json`.** An arm names the formula it
starts, and no run of it exists until the start. `gc formula show` prints each
step of the formula as the city resolves it, with each step's `metadata`
(`formulaShowJSON` and `formulaStepJSON` in `cmd/gc/cmd_formula.go`), for the
rig its `--rig` flag names, or for the city itself under `--city`
(`resolveFormulaScope` there). With neither flag it takes a rig from `GC_RIG`,
which every agent the controller starts carries, or from the directory it runs
in, so the city's own scope needs `--city`. `City.FormulaSteps` runs that
command and decodes the steps' tables, the same tables the pour copies.

A sling resolves the formula for its target agent's rig, or for the city when
the agent is the city's (`SlingFormulaSearchPaths` and `rigNameForAgent` in
`internal/sling/sling.go`, at gastownhall/gascity main 87b5ad1df1a6). An
agent's name carries that rig before its last slash (`QualifiedName` and
`ParseQualifiedName` in `internal/config/config.go`, there), so
`waits.ArmChecks` reads the formula for the rig its arm's target names, or
for the city when the target names none. An arm then reads as a closer's
exactly when the run its target would be poured carries the mark. A target
whose directory is a path rather than a rig's name, which `rigNameForAgent`
also matches, fails the read, so the hold and the placement write nothing.
On 2026-12-27 each of the 193 open arms in the city's seven stores targeted
an agent whose name began with its bead's own rig.

The supervisor API's formula detail, `GET /v0/city/{city}/formulas/{name}`
(`humaHandleFormulaDetail` in `internal/api/huma_handlers_formulas.go`),
answers the same steps with their metadata (`FormulaStepResponse` in
`internal/api/huma_types_formulas.go`). It requires a preview target, a bead or
an agent the preview is for, and answers only while the supervisor runs.
`gc formula show` compiles the formula from the city's files without the
supervisor: the acceptance test reads it in a scratch city started with
`GC_NO_API=1`. The adapter reads the city's agents the same way, through
`gc agent list` (`City.Agents` in `services/gctk/internal/gascity/roster.go`).

## Tell a review run among the beads a PR's bead waits on

**Covered: the root's var stamps.** `stampFormulaVars` in
`internal/molecule/molecule.go` records each non-empty var on the root as
`gc.var.<name>`. A review run's root carries `gc.var.pr_bead`, the bead that
owns the PR it judges, which the review domain already reads a run by
(`ReadRun` in `services/gctk/review/run.go`). `review.Judges` reads a root that
a PR's bead waits on as a review run of that bead when its `pr_bead` var names
the bead. On 2026-12-26 at 07:02Z, the gc-toolkit store held 1052 blocks edges
onto workflow roots. The 854 onto `mol-pr-review` roots all named a root whose
`pr_bead` var is the bead the edge holds, and none of the other 198, onto runs
of `mol-first-reaction`, `mol-polecat-work` and `mol-validate-close` and one
root with no formula name, carried a `pr_bead` var.
