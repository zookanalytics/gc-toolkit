# Warrants

What the pack keeps because Gas City does not ship it, and what upstream change
lets each one go.

A warrant is a dated claim: "Gas City has no primitive for this, as of this
commit." It is not a design rationale. It can be checked, it goes stale, and it
ends.

## The register

Oldest verification first. An entry not verified since its upstream moved is a
claim nobody has checked.

| Warrant | Stands in for | Retires when | Verified |
|---|---|---|---|
| [Suspended store backup](#suspended-store-backup) | a scheduled backup of a suspended rig's store | `mol-dog-backup` backs up such a rig | 2026-10-31 |
| [Main lands only through a PR](#main-lands-only-through-a-pr) | a merge strategy set per target branch | Gas City can set one | 2026-11-20 |
| [Priority following](#priority-following) | a claim priority derived from the bead a bead follows | Gas City or bd ships an inherited priority | 2026-11-27 |
| [Memory note waits](#memory-note-waits) | agent memory kept as beads | bd ships memory as a kind of bead (beads #5877) | 2026-11-27 |
| [Prompt alert](#prompt-alert) | a mail to a person when a pool seat waits at a prompt | Gas City mails its escalation recipient | 2026-11-29 |
| [A merged PR's refused close](#a-merged-prs-refused-close) | an escalation of a verified merge whose close the store refuses | Gas Town's `pr-merge-reconcile` escalates it | 2026-12-12 |
| [Dolt reclaim](#dolt-reclaim) | scheduled garbage collection of a Dolt store below the compaction threshold | the supervisor wires `DOLT_GC` | 2026-12-13 |
| [Approval withdrawal](#approval-withdrawal) | withdrawal of a PR's approvals once a head changes what it does | Gas City dismisses stale approvals | 2026-12-13 |
| [Mail wake](#mail-wake) | a session's turn requested for unread mail, whoever sent it | a release does so (#1966) | 2026-12-14 |
| [Agent home provisioning](#agent-home-provisioning) | a Gas City owner for the worktree an agent's sessions start in | Gas City provisions a tree bound to an agent | 2026-12-15 |
| [Patrol findings](#patrol-findings) | a keyed problem record, one per situation | Gas City ships one | 2026-12-15 |
| [Handled mark](#handled-mark) | a lasting record that a bead has had its first reaction | Gas City keeps a bead's run history | 2026-12-16 |
| [gh write containment](#gh-write-containment) | scoping an agent's writes to the repositories its rig owns | Gas City ships per-agent write scoping | 2026-12-19 |
| [Accept's lock](#accepts-lock) | a launch that pours once per acceptance | a launch can refuse a second root under a caller's key | 2026-12-19 |
| [Requests to bring a branch current](#requests-to-bring-a-branch-current) | a request to the worker of a branch with no PR | Gas City ships such a request | 2026-12-19 |
| [The beacon after a compaction](#the-beacon-after-a-compaction) | Gas City printing a session's beacon again after a compaction | its Claude hooks print it | 2026-12-19 |
| [The stay's gate](#the-stays-gate) | a session wait that survives an attach and a restart | Gas City's session wait keeps its promise | 2026-12-20 |
| [Asks](#asks) | a request held on a PR's bead for the review run that works it | Gas City files such a request with no pool to claim it | 2026-12-26 |
| [The work formula's overrides](#the-work-formulas-overrides) | steps of the upstream polecat formulas that would do what the pack needs | one step at a time | 2026-12-27 |
| [Saved GitHub read](#saved-github-read) | GitHub's facts about a PR, kept on the bead that owns it | Gas City records a PR's reviews, required checks and threads on that bead | 2026-12-27 |
| [Deferred dispatch residual](#deferred-dispatch-residual) | a dispatch that waits for its bead's blockers | Gas City holds a workflow's steps until its input is ready (#8832, #7163) | 2026-12-27 |

## When you touch one

```bash
tools/warrants-touched.sh --base origin/main    # the warrants your branch touches
```

- Touching a covered path: check the claim against upstream as it is now, and
  update Verified.
- The trigger has fired: file the move onto the primitive. Build nothing more
  on the warrant.
- Adding a pack noun: add its entry in the same change.
- Retiring one: remove its entry.

## An entry

| Slot | Holds |
|---|---|
| **Covers** | the paths and keys the warrant justifies; `tools/warrants-touched.sh` reads this line |
| **Stands in for** | the primitive Gas City does not ship, in one sentence |
| **Claim** | what upstream lacks, one line per repository, each citing a doc page or a symbol |
| **Search** | the record of the search behind the claim |
| **Verified** | the date, and the upstream commits read |
| **Retires when** | the trigger |

How a Covers line is written so the tool can read it:
[the tool's own header](../../tools/warrants-touched.sh).

## Dolt reclaim

- **Covers.** `assets/scripts/dolt-reclaim.sh`, `orders/dolt-reclaim.toml`,
  [dolt-reclaim.md](../../docs/dolt-reclaim.md).
- **Stands in for.** Scheduled garbage collection of a managed Dolt store that
  grows on disk below the compaction threshold.
- **Claim.** In `gastownhall/gascity`:
  - Store maintenance runs observe-only, so `DOLT_GC` never runs
    (`engdocs/contributors/dolt-maintenance.md`).
  - Scheduled `gc dolt compact` skips a store below the commit-count threshold
    (`docs/runbooks/dolt-compact.md`).
- **Verified.** 2026-12-13, at `gastownhall/gascity` main 796fdf1c36c0.
- **Retires when.** The supervisor wires `DOLT_GC`, and the maintenance doc
  drops its observe-only note.

## Main lands only through a PR

- **Covers.** The rule in `assets/scripts/refinery-land.sh` that resolves a
  bead which would land `direct` on the default branch to `mr`.
- **Stands in for.** A merge strategy set per target branch.
- **Claim.**
  - `gastownhall/gascity`: a rig carries one strategy, and sling reads no
    target branch (`SlingMergeStrategy` in `internal/sling/sling.go`).
  - `gastownhall/gascity-packs`: the gastown refinery moves a `direct` bead to
    `mr` only when it names an existing PR, whatever its target
    (`gastown/formulas/mol-refinery-patrol.toml`).
- **Verified.** 2026-11-20, at `gastownhall/gascity` main b31d0b119475 and
  `gastownhall/gascity-packs` main aa55b477d4c2.
- **Retires when.** Gas City can set a merge strategy for a target branch.

## Saved GitHub read

- **Covers.** The `pr_github_read` key, and these files under
  `services/gctk/`:
  - its one writer, `pr/refresh.go`
  - its shape, `pr/read.go` and `pr/saved.go`
  - its readers, `pr/landing.go`, `pr/take.go`, `pr/redchecks.go`,
    `pr/labels.go`, `pr/gates.go`, `listing/pr.go`, `standing/standing.go`,
    `internal/cli/prstatus.go`
- **Stands in for.** A record of GitHub's facts about a pull request, kept on
  the bead that owns it.
- **Claim.**
  - `gastownhall/gascity`: the PR monitor reads no review, review thread,
    comment or required flag, and writes to a repair bead, never the bead that
    owns the PR (`pullRequestsQuery` in `internal/githubmonitor/client.go`).
    A webhook rule keeps no state
    ([WebhookRule](https://docs.gascity.com/reference/config#webhookrule)).
  - `gastownhall/gascity-packs`: no pack keeps a PR's reviews, merge state or
    required checks on the bead that owns it
    (`gastown/commands/pr-merge-reconcile/run.sh`).
  - `gastownhall/beads`: `bd github sync` handles issues, their links and labels, and a `gh:pr`
    gate reads a PR's state and title (`cmd/bd/gate.go`).
- **Search.** [tk-1tfzr71.134](../../specs/tk-1tfzr71.134/gas-city-search.md),
  [tk-1tfzr71.149](../../specs/tk-1tfzr71.149/gas-city-search.md),
  [tk-1tfzr71.161](../../specs/tk-1tfzr71.161/gas-city-search.md).
- **Verified.** 2026-12-27, at `gastownhall/gascity` main 8b95cd96fbcf,
  `gastownhall/gascity-packs` main d2eca32560b1 and `gastownhall/beads` main
  eaf5b2b835d5.
- **Retires when.** Gas City records a pull request's reviews, the required
  checks at its head and its review threads where a reader of the PR's own
  bead finds them.

*The other 17 entries are not redrafted in this trial.*
