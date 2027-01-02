---
name: Commit conventions on gc-toolkit
description: Use when you write a commit subject or a PR title on this repository and have to decide its scope, or a PR summary's account of what a merge here rebuilds and restarts and when it is live.
---

# Commit conventions on gc-toolkit

## Scope

**Mandate.** How commits and PR titles are named on this repository, and what
a PR summary says a merge here starts.

**Boundaries.** This page binds work on this repository only, so the pack's
content never carries it. The rules every rig shares are the
`gc-toolkit.commit-conventions` skill's, and that skill sends an author here.

## A scope is a subsystem the size comment names

Here the scope in a commit subject or a PR title, which the
`gc-toolkit.commit-conventions` skill has you decide, is a subsystem name from
`tools/measure.sh`. Those are the names each PR's size comment prints, so there
is no second list to keep. `shared` and `unplaced` name no area, so neither is
ever a scope.

Read the area off the diff with `tools/measure.sh --pr origin/<target> HEAD`. Its
table has one row for each subsystem the change touches, the most net lines
first. Take the one the change is mostly about, which is usually the first row,
though a rewrite's net lines can place it lower. Write no scope when the table
prints no row, as for a change only to docs, tooling or records, when `shared` or
`unplaced` holds most of the change, or when no one row does.

## What a merge here starts, and when it is live

A merge to main changes nothing the city runs until the city picks it up, in
these ways. The brief's After merge names each of them the branch's own paths
start, read with the commands below, and when the change is live.

- **Pack text** is live once the rig checkout the pack runs from holds the
  merge, which `orders/reconcile-rig-checkouts.toml` moves. A skill or a script
  reaches sessions already running then, because each agent's skills link into
  that checkout. A formula reaches the runs poured after it, since a poured
  step carries its own text, and a prompt or a fragment reaches a session when
  it starts.
- **The gctk and helm binaries** rebuild when the branch changes one of their
  inputs, which the component table in `assets/scripts/gc-build.sh` names. helm
  compiles from `services/gctk` too, so a change there rebuilds both, and a
  helm build restarts the board. Their orders, `orders/gctk-build.toml` and
  `orders/helm-build.toml`, build once the checkout holds the merge, so a
  binary is live after the pack text is. This command exits 1 when the branch
  changes an input:

  ```bash
  git diff --quiet origin/<target>...HEAD -- go.mod go.sum services/gctk services/helm
  ```

  A file under those folders rebuilds the binary whatever it holds, a README or
  a test included. Pack text that calls a new gctk verb fails until gctk
  rebuilds, with exit 2 and `unknown command` from the deployed binary, so a
  brief for such a branch says the verb is live once gctk rebuilds.
- **The running witness and refinery restart** when the checkout takes a change
  to a file their recycle watches, which
  [cycle-recycle.md](cycle-recycle.md#what-it-watches) names. This command
  lists the branch's changes to those files:

  ```bash
  git diff --name-only origin/<target>...HEAD -- template-fragments agents/witness/prompt.template.md agents/refinery/prompt.template.md formulas/mol-refinery-patrol.toml
  ```
