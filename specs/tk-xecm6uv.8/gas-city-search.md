---
name: Gas City search for a session title's pull request (tk-xecm6uv.8)
description: The primitives searched in Gas City for titling a session from its subject's pull request, and for reading the subject's record, with what each covers and why gctk session title reads the record itself, and the record of the Gas City routing its pinned read accommodates. Read it when reviewing the verb's surface or its read, as AGENTS.md asks of a change that grows a gctk verb or accommodates Gas City.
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
`gctk bead read` reads its bead at every converse sitting. The pin steps
around how Gas City routes an unpinned list, so it is an accommodation, and
the rest of this section is its record.

### The behavior

An unpinned `gc bd list --id <subject>` reaches the subject's store through
the bead-ID auto-detect in `resolveBdScopeTarget` (`cmd/gc/cmd_bd.go`). For
each argument that carries a store's prefix, the probe, `bdBeadExists`, opens
that store and looks the bead up. It answers false when the store does not
open or its read fails, as it does when the bead is not there. The chain then
picks the store that `-C`, `GC_RIG`, the working directory or the city names,
and the list answers there, empty, at exit 0, with
`gc bd: answering from the <store> store` on stderr. So a subject whose store
does not open would read as a bead its store does not hold, and the verb
would report "its store holds no such bead" for an outage. An argument that
starts with `-` is no candidate (`bdScopeProbeCandidates`), so the form
`--id=<subject>` never reaches the probe, and it answers from the fallback
store whichever store holds the subject. A by-id read skips
the probe and routes by its subject's prefix: "a subject absent from that
store is answered by bd there ('not found'), rather than by whichever store
cwd or GC_RIG named" (`bdSubjectPrefixTarget`, `cmd/gc/bd_subject_route.go`).
`list` is not one of those reads: the by-id reads are `show`, `dep list` and
`dep tree` (`bdByIDReadSubjects`, `cmd/gc/cmd_bd_by_id.go`).

The routed open names the subject's store before it reads, so a store that
does not answer fails the read, and the verb says the subject did not read.

### The reasons Gas City gives

Each is read at fcd6c055e8f4.

- The probe "exists to tell bead ids from id-shaped tokens that are not ids
  (a flag value, free text)" (`bdSubjectPrefixTarget`'s doc comment).
- `list` stays out of the prefix route: "SELECTORS stay out by construction:
  list, query and search QUOTE ids rather than address them"
  (`bdByIDReadSubjects`'s doc comment).
- The stderr line is there so that "a zero-row result is distinguishable from
  a true empty (gastownhall/gascity#5170)" (the disclosure in `doBd`,
  `cmd/gc/cmd_bd.go`). It is text for a person, and a caller that reads the
  list's rows sees an empty answer.
- Gas City gives no reason for reading a store that does not open as one
  without the bead. `bdBeadExists`'s doc comment says only that it "is called
  only to decide which store a bd invocation is scoped to". It has answered
  false for a store that does not open since gastownhall/gascity#790
  (9799dce95f) added it.

### The reasons tested in this city

Counted on 2026-12-31 between 11:35Z and 11:50Z. Codex transcripts were not
searched.

- **A subject's id names one store.** `gc rig list --json` lists the city's
  store and six rigs' stores. Each has a prefix of its own, and each is bound
  to a folder. So the store that holds a subject is the one its prefix names,
  and the probe can only pick that store or the fallback. The value of `--id`
  is an id by the flag's meaning, so the token the probe exists to tell apart
  does not arise at this read, and the probe's one effect on it is the
  fallback.
- **The two forms of `--id` route apart.** At 11:48Z, the city's gc, run
  from the city's folder with no rig named in the environment, answered
  `gc bd list --id tk-xecm6uv.8 --all --json` from the bead's rig store with
  its one row. It answered `gc bd list --id=tk-xecm6uv.8 --all --json` from
  the city store with no row, at exit 0.
- **Tokens that are not ids do not pick the store, as the probe's reason
  says.** The Claude transcripts that hold gc's disclosure line number 5,075
  under `/Users/gc/.claude/projects`, this session's left out. The census paired
  each unpinned `gc bd list`, `ready` or `search` call in them with the
  disclosure its result printed, wherever the counts of calls and lines
  matched. That left out the calls that dropped gc's stderr. 155 calls,
  from 2026-12-04 to 2026-12-31, carried a token with a store's prefix. In
  142 of them the token named the session's own store, as its working
  directory names it, so no probe ran. In 2 the token's prefix named another
  store, and both tokens were identities, not beads, which gc did not route
  by. 11 came from sessions whose store the census could not tell. No call
  named a bead in another store, so the record holds no case of the fault.
- **A subject's store at a sitting opens.** That is the fault's precondition
  at this read. Converse sittings read their subject at prep with the same
  routed read, `gctk bead read "$SUBJECT" --full`. The read ran 121 times in
  110 transcripts from 2026-12-13 to 2026-12-31, each run paired with its
  result, and no result shows a failed read ("gctk bead read: could not read"
  or "did not resolve to a bead").

So the probe's reason holds for the tokens it is about, and it does not bear
on the value of `--id`. The fault, a store that does not open read as one
without the bead, has not fired at this read in the record. It is a fault all
the same, because a fallback answers empty where an error is owed, and the
inline form of `--id` meets the same empty answer with every store open.

### The fix at the source

gastownhall/gascity#8743, "fix(cli): route selector reads by registered prefix
in their filter values", has been open since 2026-11-02, from an outside
contributor, with no review as of 2026-12-31. When every store-naming value in
a selector's arguments names the same single bound store, `--id` among them,
the read routes there by prefix, as `show` does, and the walk reads the
inline form too. `gc bd list --id <subject>` would then answer from the
subject's store in either form, and a store that does not open would fail the
read. Its diff is 163 lines of code in three files
(`cmd/gc/bd_subject_route.go` +133, `cmd/gc/cmd_bd.go` +11,
`internal/bdflags/bdflags.go` +19) and 259 lines of tests, beside a changelog
entry and a line of docs. It leaves `bdBeadExists` as it is, so a probe on any
other path still reads a store that does not open as one without the bead.

The upstream finding tk-rnaqo5t carries it, deferred and labelled
`upstream-finding`. The fork carries no patch for it, by the test in
docs/fork-patching.md. A fix of the fork's own would diverge from #8743, a fix
upstream already has in flight. Carrying #8743 would route selectors by
prefix, where upstream keeps them off the prefix route on purpose ("SELECTORS
stay out by construction"), before upstream has ruled on the change. Nothing
here waits on either, because the pin keeps this verb's read off the probe.
Once #8743 reaches the city's gc, an unpinned `gc bd list --id <subject>`
would answer from the subject's store, as the pinned read does.

### The fork's `gc bd where`

The open asks `gc bd where --json <id>`, which in the city's gc routes by the
id's prefix, ahead of the existence probe, and refuses an id whose prefix no
single store owns. The city runs a fork of Gas City, and that form of
`gc bd where` is the fork's (`cmd/gc/bd_where.go`), a file upstream does not
have at fcd6c055e8f4. On upstream's gc, `where` is not one of the by-id reads,
so the id would pick the store only through the same probe. Every routed open
in gctk asks it, `gctk bead read`'s among them, so this verb adds no new
dependence on it.
