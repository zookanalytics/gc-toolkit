---
name: Gas City search for a session title's pull request (tk-xecm6uv.8)
description: The primitives searched in Gas City for titling a session from its subject's pull request, and for reading the subject's record, with what each covers and why gctk session title reads the record itself. Read it when reviewing the verb's surface, as AGENTS.md asks of a change that grows a gctk verb.
---

# Gas City search for a session title's pull request

This change grows one gctk verb, `gctk session title`. Given `--subject`, it
reads the subject's record for the number of the pull request the record
names, and it drops `--pr`, through which its caller passed that number. A
subject that does not read is a second reason for its exit 1. It adds no verb,
order, key or state: the key it reads, `pr_number`, is declared by
`services/gctk/pr/record`, which gives other domains its reading face,
`PRNumber`.

Each need names the primitive searched at `gastownhall/gascity` main
fcd6c055e8f4, committed 2026-12-31T02:28:26Z, read from that commit on
2026-12-31.

## Title a session from its subject's pull request

**Not covered.**

- `gc session rename <session-id-or-alias> <title>` takes exactly two
  arguments, and its one flag is `--json` (`newSessionRenameCmd`,
  `cmd/gc/cmd_session.go`). It writes the title it is given and reads no bead
  to make one.
- The session record holds a `Title` and no field for a subject or a pull
  request (`session.Info`, `internal/session/manager.go`). No Go file outside
  a test names a title template, and neither `internal/session` nor the
  `gc session` commands name a subject.
- The one title Gas City composes from a pull request's number is a run's lane
  on the dashboard. `displayTitle` (`internal/runproj/summary.go`) returns
  "PR #<n>: <title>" from `pr_review.pr_number` and `pr_review.github_title`
  for the run projection that `internal/api/dashboardbff` serves. It titles no
  session, and it reads the `pr_review.*` keys. Those are the only lines of
  Go outside a test that name `pr_number`, so Gas City does not read
  `pr_number`, the key of Gas Town's pull request record.

So the verb keeps composing the title, and it now finds the number itself
rather than taking it from its caller.

## Read the subject's record from the subject's own store

**Covered, by `gc bd list`, pinned to the subject's store.** The verb reads
through the ledger's routed open, which pins its reads to the store the city's
gc names for the subject's id, and then lists the subject by id, as
`gctk bead read` reads its bead at every converse sitting.

An unpinned `gc bd list --id <subject>` reaches the subject's store too,
through the existence probe in `resolveBdScopeTarget` (`cmd/gc/cmd_bd.go`).
The probe, `bdBeadExists`, answers false when the candidate store does not
open or its read fails. The chain then picks the store that `GC_RIG`, the
working directory or the city names, and the list answers there, empty, at
exit 0. So a subject whose store fails the probe would read as a bead its
store does not hold. A by-id read skips the probe and routes by its
subject's prefix: "a subject absent from that store is answered by bd there
('not found'), rather than by whichever store cwd or GC_RIG named"
(`bdSubjectPrefixTarget`, `cmd/gc/bd_subject_route.go`). `list` is not one
of those reads: the by-id reads are `show`, `dep list` and `dep tree`
(`bdByIDReadSubjects`, `cmd/gc/cmd_bd_by_id.go`).

The routed open names the subject's store before it reads, so a store that
does not answer fails the read, and the verb says so. The open asks
`gc bd where --json <id>`, which in the city's gc routes by the id's prefix,
ahead of the existence probe, and refuses an id whose prefix no single store
owns. The city runs a fork of Gas City, and that form of `gc bd where` is the
fork's (`cmd/gc/bd_where.go`), a file upstream does not have at fcd6c055e8f4.
Every routed open in gctk asks it, `gctk bead read`'s among them, so this verb
adds no new dependence on it.
