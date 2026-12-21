---
name: Gas City search for the choice of a formula
description: What Gas City and its upstream packs provide for choosing the formula work is sent on, what the choose-formula change composes from them, and the record of the one Gas City gap it accommodates, a sentence naming core's mol-polecat-report because no core formula carries a catalog line.
---

# Gas City search for the choice of a formula

Every cite is to gastownhall/gascity main 7d8f39810b57 (2026-12-21) unless it
names another commit.

## What Gas City provides

- **A catalog of the formulas to send work on.** `gc formula catalog [--json]
  [--rig <rig>]`, built by `newFormulaCatalogCmd` in `cmd/gc/cmd_formula.go`,
  lists each formula whose own file carries a `[catalog]` table, with the
  table's `name` and `description`. `CatalogMetadata` in
  `internal/formula/types.go` says what the description is for: "Description
  explains when to run the formula." `docs/reference/specs/formula-spec-v2.md`
  documents the table. The command is hidden from `gc formula --help`. It came
  in f3012f1daa (#2767, 2026-05-29).
- **What the catalog reads.** `formulaCatalogEntries` parses each formula's
  own file (`parser.ParseFile(row.Source)`) and lists it only when its
  `Catalog` is set. A table whose name does not match the formula is skipped
  with the warning `formula_catalog_invalid_metadata`. A formula that extends
  another keeps only its own table (`Catalog: formula.Catalog` in the merge in
  `internal/formula/parser.go`), so a table is never inherited.
- **A formula's inputs.** `gc formula show <formula> --rig <rig>` prints the
  description, each variable with its default and the rig's, and the step
  titles. `gc formula list` prints only names, and lists every formula a rig
  can run, including those no agent sends work on.
- **What a send that names no formula runs.** The target's
  `default_sling_formula`, which this city sets under `[agent_defaults]` to
  `mol-polecat-work`. `gc sling <rig>/<pool> <bead> --dry-run` prints the
  formula a send would run, under "Default formula:" when the send names none,
  and ends "No side effects executed (--dry-run)". Measured on tk-57qn1t5 on
  2026-12-21, which it left unchanged.
- **How to send on a formula.** Core's `gc-dispatch` skill gives the sling
  forms, `--on` and `-f`, and nothing on which formula fits.
- **How an upstream pack chooses.** gastownhall/gascity-packs main
  003b0da0707a, the mayor skill's "Formula Discovery": read the catalog first,
  then `gc formula show --json` for the variables. Its catalog lines are one
  sentence each.

## What the change composes

- A `[catalog]` table in each pack formula an agent sends work on:
  `mol-polecat-work`, `mol-polecat-research-first`, `mol-design-convoy` and
  `mol-rig-demo`. The table is Gas City's schema, read by Gas City's command.
  The change adds no script, service, metadata key, bead kind or state.
- No table in the formulas of the `gascity-keeper` sub-pack. Its keeper sends
  work on two of them from its own prompt
  (`packs/gascity-keeper/agents/keeper/prompt.template.md`), which names each
  formula and the variables the send sets, and the other two start from the
  rebase's landing gate or by hand (`docs/fork-patching.md`). No sender chooses
  among them, so a line would offer them to senders they do not fit. The PR
  prep, for one, requires the address of the keeper it hands the bead back to.
- The `choose-formula` skill reads `gc formula catalog` and
  `gc formula show`, and names `default_sling_formula` as what a send that
  names no formula runs. It keeps no list of formulas, so a formula a rig adds
  with a catalog line reaches the choice with no edit to the skill
  ([validation.md](validation.md)).

## The accommodation: core's formulas are not in the catalog

No core formula carries a `[catalog]` table, so the catalog never lists
`mol-polecat-report`, the formula for work whose done is findings with no
change. The skill names it in a sentence of its own.

**The reason Gas City gives.** None. The commit that added the catalog,
f3012f1daa, adds the table, its parser and the hidden command, gives no
formula a table and says nothing about core's. At 7d8f39810b57,
`git grep -l '^\[catalog\]' -- '*.toml'` finds no file.

**How often it matters here.** Over the 30 days to 2026-12-21, the city ran
40 workflows on `mol-polecat-report`, 39 of them in gc-toolkit, against 436 on
`mol-polecat-work` and 5 on `mol-design-convoy`. The count is of workflow
roots by `gc.formula_name`, read with `gc bd --rig <rig> sql` from each rig's
store. `mol-polecat-research-first` landed on main on 2026-12-21, and
`mol-rig-demo` ran no workflow in the window. An agent that read only the
catalog would miss the formula of about one work run in twelve.

**Why the pack does not add the line.** The table has to be in the formula's
own file. A pack formula named `mol-polecat-report` would replace core's
whole, so it would carry a copy of core's body. A formula of another name that
extends it would be an alias, and the research for this bead found a
same-name `extends` circular. The order rules out copying upstream formula
bodies and adding alias formulas.

**The fix at the source.** A `[catalog]` table in core's
`mol-polecat-report.toml`, and in any other core formula meant to be sent
work: about four lines of TOML a file, and no code. It is a missing feature,
not a bug, so it is recorded as the upstream finding tk-61e6cu3 rather than
patched on the fork. tk-4jivqew removes the skill's sentence once the catalog
lists the formula. It waits on the finding and is held for the operator's
placement.
