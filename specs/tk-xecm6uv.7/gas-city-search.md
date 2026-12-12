---
name: Gas City search for a bead's whole read (tk-xecm6uv.7)
description: The primitives searched in Gas City and bd for reading one bead's working context in one call, with what each covers and why the gap is gctk bead read. Read it when reviewing the verb's surface, as AGENTS.md asks of a change that adds a gctk verb.
---

# Gas City search for a bead's whole read

This change adds one gctk verb, `gctk bead read <bead> [--full] [--db <path>]`,
and the domain package `beadread` that carries it. It adds no order and no
state. It declares read-only the keys its core shows that no domain owns,
`task_kind`, `gc.routed_to`, `gc.execution_routed_to` and `gc.origin`, and the
retired `gc.first_reaction` and `gc.first_reaction_target` a bead can still
carry. It moves `assets/scripts/bead-context.sh` into gctk and deletes it. Each need names the primitive searched, at
`gastownhall/gascity` main 7f092064ee (2026-11-30) and at bd's module
`github.com/steveyegge/beads` v1.3.4, the version Gas City's `go.mod` names
there and the city runs (`gc bd version` prints 1.3.4).

## Read a bead's own fields, text and edges

**Covered, by `bd show`.** `bd show <id> --json` prints the bead's fields, its
description and notes, and its dependencies with each far bead's title,
status, type and close reason. It is the read the verb's rows come from,
through `gc bd list --id` in the store adapter, which carries the same fields.

**Not covered: a bounded read.** `bd show --help` names no field selection:
its flags are `--long`, `--brief-deps`, `--include-dependents`,
`--include-comments`, `--children`, `--refs`, `--short`, `--thread`,
`--current`, `--as-of` and `--watch`. beads documents JSON through jq as the
supported way to take one part of a bead and declines a first-class helper
for it, in the case it rules on, execution hints: "Do not add a first-class
helper such as `bd show <id> --execution` ... the JSON/JQ snippet remains the
supported access path" (`docs/core-concepts/metadata.md`, lines 52-54). So a
caller that wants a bead's core without its text, or its text and gates in one
shape, writes a jq program, as the converse prep's opening read did twice.

**Not covered: what is tied to the bead from outside.** The beads that track
the bead or wait on it are edges onto it, which `bd show --json` returns only
as counts unless asked: "Use --include-dependents / --include-comments to
populate the slices" (`internal/types/types.go`, lines 1159-1162). With
`--include-dependents` it prints every dependent whole, with no bound and no
order, so a gate that parks a hundred beads prints a hundred rows. The verb
reads them with `bd dep list --direction=up --type <type>`, one type at a
time, names the open ones first and counts the rest.

**Not covered in Gas City.** Gas City reads no bead's notes or context:
"beads.Bead has no notes field and beads.UpdateOpts has no notes write: notes
are outside gc's object model entirely" (`cmd/gc/cmd_bd_by_id.go`, lines
472-473). `gc bd show` hands the whole command to bd.

## What holds the bead, and how far each wait advances

**Not covered.** `bd blocked`, `bd ready` and the store's blocked mark answer
whether a bead is blocked, and disagree on work in flight and on a
`waits-for` edge. That gap is the defense of `gctk bead holds` and
`gctk bead stands` (docs/gctk-architecture.md, the surface table), and the verb
asks those two domains, through one listing of the store, rather than reading
bd's answers itself.

## Where the bead's open pull request stands

**Not covered.** Gas City records a PR on the bead (Gas Town's pending record)
and reads GitHub only in its merge reconcile. `gctk pr status` answers where
the PR stands from the record and the read the one-PR update saved, and the
verb asks the same pr domain, through the same listing.

## The verb's name

`read` is no verb of bd's or Gas City's. bd names its read `show`, with the
alias `view`. `bd context` prints a store's backend identity ("Show effective
backend identity and repository context", `bd --help`), and `gc context` manages
named remote cities ("Manage named remote cities (~/.gc/contexts.toml)",
`cmd/gc/cmd_context.go`), so the verb does not take that word.
