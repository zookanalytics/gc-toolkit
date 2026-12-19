---
name: Gas City search for whose posts count (tk-lt8buwq)
description: The primitives searched in Gas City, bd and GitHub for each need of the rule that a post on a pull request is work only when its author can write to the repository, with what each covers and why the gaps are a gh read, a gate key and the verb gctk pr writers. Read it when reviewing that surface, as AGENTS.md asks of a change that adds a service command.
---

# Gas City search for whose posts count

This change adds one verb, `gctk pr writers`, a read in gctk's GitHub adapter
of an account's permission on a repository, the key prefix `cannot-write-` of
the human gates the landing order's take files, and the class `cannot-write` in
the feedback miner's sweep. It adds no noun, no order, no metadata key and no
bead kind. Each need names the primitive searched, at `gastownhall/gascity` main
2fce15038bd8, `gastownhall/gascity-packs` main 003b0da0707a and
`gastownhall/beads` main d021f43ba033, read on 2026-12-19, and GitHub's
documentation read the same day.

## Know whether a post's author can write to the repository

**Not covered by Gas City or bd. GitHub states it.** No Go source in Gas City
reads a post's author's permission or association with a repository: a search
of its tree for `collaborators/`, `authorAssociation`,
`authorCanPushToRepository` and a permission read finds none. Its PR monitor
filters which pull requests it evaluates by the pull request's own author,
against a list the city configures (`EvaluatePullRequestsWithAllowedAuthors` in
`internal/githubmonitor/monitor.go`, `GitHubPRMonitor.Authors` in
`internal/config/github_pr_monitor.go`). It reads no review, thread or comment
(docs/warrants.md, "Saved GitHub read"), and a configured list names no
permission GitHub grants. In bd, `bd github sync`'s client
(`internal/github/client.go`) and the `gh:pr` gate (`checkGHPRWithRunner` in
`cmd/bd/gate.go`) read no author's standing.

GitHub states it two ways. A review carries `authorCanPushToRepository`, and so
does the review that carries each inline comment, since an inline comment's
review is its own author's. A conversation comment carries only
`authorAssociation`, and an association names no permission: an organization's
member reads as `MEMBER` whatever access the organization grants
([Setting base permissions for an organization](https://docs.github.com/en/organizations/managing-user-access-to-your-organizations-repositories/managing-repository-roles/setting-base-permissions-for-an-organization)).
The REST read of an account's permission states it for any author
([Get repository permissions for a user](https://docs.github.com/en/rest/collaborators/collaborators#get-repository-permissions-for-a-user)):
admin, write, read or none, where a maintainer's reads as write. Measured on
this repository on 2026-12-19, it answers write for the city's account, admin
for the operator's, read for a stranger's, none for an app's, and 404 for a
login that names no account. So the take reads it through gh, once for each
author of the posts it takes, and the review thread's rule reads the flag on
each inline comment's review, which costs no read.

## Tell an app's post from a person's

**GitHub states it.** GitHub types an app's account `Bot`: `author.__typename`
on a GraphQL node, `user.type` on a REST row. The definition of feedback reads
that type, so no primitive is needed.

## Ask the operator about a post the city does not take

**Covered: bd's gate, through the pack's human gate.** bd's human gate blocks a
bead until a person resolves it (`bd gate create`, `cmd/bd/gate.go`), and the landing
order already files its human gates through `human-gate.sh`, which keeps one
open gate per bead and key. The take files the operator's question the same
way, so the change adds only the key's prefix.

## Give the feedback miner the take's rule

**Not covered.** Gas City's `gc github` command has one subcommand,
`gc github pr backfill` (`cmd/gc/cmd_github.go`), which reads no account's
standing. The miner is a script, and a fix in place gives a script no read of
its own (AGENTS.md), so the rule the take applies, `pr.Writers` in
`services/gctk/pr/writers.go`, is a gctk verb the miner calls once a sweep. The
native call beneath it is `gh api repos/<repo>/collaborators/<login>/permission`.
The verb adds the reading of its answer that both callers share: admin or write
can write, and a login that names no account cannot.
