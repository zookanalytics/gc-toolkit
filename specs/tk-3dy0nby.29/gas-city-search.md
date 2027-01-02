---
name: Gas City search for the observations that name a term (tk-3dy0nby.29)
description: The primitives searched in Gas City and bd for finding, across every store of a city, the observations whose text or metadata names a post's id, a bead id or a phrase, with what each covers and why the gap is gctk observation naming. Read it when reviewing the verb's surface, as AGENTS.md asks of a change that adds a gctk verb.
---

# Gas City search for the observations that name a term

This change adds one gctk verb, `gctk observation naming <term>...`, in the
`observation` domain package, which the feedback miner's mine-and-file step
calls before it files a post's point. It adds no order, no state and no key: it
declares `task_kind` read-only, as other domains do. Each need names the
primitive searched, at `gastownhall/gascity` main cf4b41f9bd (2027-01-02) and at
bd's module `github.com/steveyegge/beads` v1.5.1, the version Gas City's
`go.mod` names there. The city runs bd 1.4.2, whose `search` takes the same
flags.

## Match a term in an observation's title, text or metadata

**Not covered, by `bd search`.** `bd search [query]` matches a query against
the title and the id (`cmd/bd/search.go`, the command's `Long`: "Text queries
search titles. Use --desc-contains for description search."). The description
is a separate filter, `--desc-contains`, so one call cannot match a term in
either field. Metadata is matched only whole, as an exact `--metadata-field
key=value` or a key's presence with `--has-metadata-key`, so no call finds an
`obs.provenance` that holds a post's id inside a key such as
`pr:<repo>#<n>:comment:<id>`, or a bead id inside `bead:<id>:turn:<date>`. The
notes are not searched at all. An observation of a point can carry the id a
reader has in any of these places: a sitting's capture names its sitting in the
provenance and the title, and a fix's capture can name the post only inside its
quote's URL.

**Not covered, by `bd list`.** `bd list` takes `--title-contains`,
`--desc-contains` and `--notes-contains`, each a filter that narrows the
others, so a term in any one field takes a call for each field, and it matches
metadata as `search` does, whole or by presence. It does read every observation
whole with `-l observation --all --json --limit 0`, which is the read the verb
makes, and leaves the matching to the caller.

## Read every store of the city

**Not covered, by `gc bd`.** `gc bd` runs one bd command in one store: the rig
`--rig` names, the city's with `--city`, or the one its arguments route to
(`newBdCmd` in `cmd/gc/cmd_bd.go`, its `Long`). A reader of every store makes
one call for each, with the rig list from `gc rig list --json`.

**Not covered, by `gc ready`.** `gc ready` federates every store of the city
("List ready (claimable) work across every store in the city", `cmd/gc/cmd_ready.go`),
and only for bd's ready frontier, which leaves out every closed bead. Every
observation is filed closed.

## What the verb composes

The rig list (`gc rig list --json`) and one listing of each store's observation
beads through the ledger, with the matching and the report of a store that did
not read in `Naming.Read` (`services/gctk/observation/naming.go`). Before it,
the miner's step held this in shell: a loop over the rig list, a `gc bd list`
per store and a `jq` filter, which the step-text rule keeps out of a formula
step ([pack-authoring.md](../../docs/pack-authoring.md#step-text-calls-a-tested-script)).
