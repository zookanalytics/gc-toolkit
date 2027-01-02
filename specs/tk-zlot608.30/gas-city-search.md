---
name: Gas City search for a scenario's formula step (tk-zlot608.30)
description: What Gas City provides toward filling a lesson scenario's task with a formula step as it stood at one side's commit, with upstream citations and the measurements behind them. Read it to review the <<step:...>> line launch.sh fills, the gc formula show call it makes with GC_FORMULA_REF, and the fake gc's answer to that call.
---

# Gas City search for a scenario's formula step

A lesson scenario's run fills its task from the pack's repository at the
commit its side reads. A formula step the agent read reached it as its bead's
text, poured from the formula with the run's values in place of its variables.
A fix that changes such a step needs each side to read the step as Gas City
would have poured it at that side's commit. This is the search behind the
`<<step:STEP_REF k=v ...>>` line `promptfoo/launch.sh` fills.

Searched in `gastownhall/gascity` at e38ce9cc55 (committed
2026-10-05T01:22:03Z), the commit the city imports (`gc import list`), with
gc 1.4.3 on this machine. The research this build follows is the `## Research`
comment on tk-zlot608.30, whose findings F1 and F2 this page carries.

## What the need found

**A render of a formula's steps at a commit.** Gas City has one.
`GC_FORMULA_REF`, added by gastownhall/gascity PR #2537 ("feat(formula): opt-in
ref-stable formula resolution via GC_FORMULA_REF (#2030)", merged
2026-05-24), makes formula resolution read each search-path layer at a git
ref. `SourceFromEnv` in `internal/formula/source.go` returns a
`gitRepoAwareFallback` around a `GitRefSource` for any value other than empty,
`working-tree` or `HEAD`. A layer inside a git repository is read strictly at
the ref, through `git cat-file` and `git ls-tree`, and a file the ref lacks is
absent. A layer outside any repository is read from the filesystem.
`formula.Compile` (`internal/formula/compile.go`, line 54) and fragment
loading (`internal/formula/fragment.go`, line 26) parse through it, and
`gc formula show` compiles through `formula.CompileWithoutRuntimeVarValidation`
(`cmd/gc/cmd_formula.go`, `newFormulaShowCmd`). So one env var on one existing
command renders a step from a commit, with the formula's extends, fragments
and variables resolved by Gas City and nothing reimplemented here.

The variable is documented in source comments and in the env-read golden
(`internal/testenv/testdata/gc_env_read_baseline.golden`). A code search of
the repository's `docs/` on 2027-01-01 found no mention of it.

## Measured here

- 2027-01-01, in the live city: `GC_FORMULA_REF=<full sha> gc formula show
  mol-validate-close --json` rendered the step text at each of 11f03b185 and
  3009859ab, and the two differ exactly by that range's edit to the formula's
  step text, while the rig checkout stood at 8c04c2fe6. The ref, not the
  checkout, decides the text (research F1). Each call took about 0.1 s.
- 2027-01-01: two steps of mol-polecat-research-first, poured that day, are
  byte-identical to `gc formula show mol-polecat-research-first --var
  convoy_id=<its convoy> --json` (research F2). Three mol-polecat-work steps
  of the run that built this change (workspace-setup, preflight-tests and
  implement) are byte-identical to their render at origin/main with
  `--var convoy_id=<its convoy> --var lint_command="make lint"`.
- 2027-01-01: `gc formula show` for a formula in no search path, and for a
  commit no layer holds, both print
  `{"schema_version":"1","ok":false,"error":{"code":"command_failed","message":"loading formula \"<name>\": formula \"<name>\" not found in search paths","exit_code":1}}`
  on stdout, nothing on stderr, and exit 1.

## Where the primitive stops, and what the launcher does there

- **`HEAD` reads the working tree.** `SourceFromEnv` treats `HEAD` as no ref.
  `launch.sh` resolves the side's commit to a full sha before it sets the
  variable.
- **Rig `formula_vars` are not substituted in `--json`.** Even with
  `--rig gc-toolkit`, `{{test_command}}` stayed a placeholder in
  preflight-tests (research F2). The line carries every value the pour filled,
  and the scenario skill's "The task" tells the author so.
- **A missing formula and a missing commit look the same.** gc gives one
  refusal for both, so `launch.sh` refuses the run when gc cannot render the
  formula, on either side. Only a step the base formula lacks, inside a
  formula gc rendered, stands for nothing on the side without the fix.
- **Layers outside a git repository read the filesystem.** The core pack's
  formulas sit in gc's cache under `~/.gc/cache/repos`, outside any
  repository, so a step the core pack owns reads at the running gc's version
  on both sides. Such a step is not in this repository, so no fix here
  changes it.
- **The commit must be in the rig's repository.** The rig's layer is read in
  the rig checkout's repository. A polecat worktree shares its object store,
  so a fix's unpushed commit resolves there. A commit held only in a copy
  outside it renders as not found, and the run refuses.

## What was set aside

- A throwaway city that imports the commit renders the same text (prototyped
  at about 0.4 s in the research), and adds a third city builder to keep
  running where one env var on an existing call does the job.
- Parsing the formula's TOML in the launcher would reimplement Gas City's
  compile (extends, inherited core steps, check-loop iterations and
  substitution) and drift from it.

## What a test here cannot see

`promptfoo/launch.test.sh` runs on the compiled fake gc, whose
`gc formula show` answers from a file per commit (`Call.formulaShow` in
`services/gctk/internal/gcbd/fakegc`). An upstream removal or rename of
`GC_FORMULA_REF` would leave that suite passing. A scenario run on the live gc
would then fill each side from the working tree, so both sides would read the
same step, as they did before this change.
