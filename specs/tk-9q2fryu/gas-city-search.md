---
name: Gas City search for the gate that names what holds an approved PR back
description: The Gas City, bd, gascity-packs and GitHub primitives searched for the surface tk-9q2fryu adds to the landing order's red-check act, namely the reads of what a PR's base asks of its merge, the pr-merge-blocked gate, the withdrawal of a red-check gate once GitHub reads the PR mergeable, its withdrawal before a merged or closed PR's bead closes, and the app a saved check suite keeps. It says what each search found at a named upstream commit and why none covers the need. Read it when reviewing that change, or when the arch check asks for the search.
---

# Gas City search for the gate that names what holds an approved PR back

Read on 2026-11-30 at `gastownhall/gascity` main 88ae6fd2f8d5
(2026-11-30T00:25:06Z), `gastownhall/beads` main 3b9e9716641a
(2026-11-28T12:02:07Z) and `gastownhall/gascity-packs` main 44b9db7168f6
(2026-11-20T11:50:25Z). The red-check act this extends has its own search in
[tk-1tfzr71.161's record](../tk-1tfzr71.161/gas-city-search.md#red-checks-unit-5).

## What the base asks of a merge

The need: when GitHub reads an approved PR BLOCKED with nothing failing or
still running at its head, the checks the base requires, from its rules and its
legacy protection, the commit statuses at the head, and whether the merge would
write a workflow file that the city's token may not write, so the gate says
which of these holds the PR, or that none the city can read does.

- **Gas City's PR monitor** reads each open PR's merge state and its last
  commit's check rollup, with no required flag, no rule and no protection
  (`pullRequestsQuery` in `internal/githubmonitor/client.go`). It classes every
  PR GitHub reads BLOCKED as actionable with the failure kind `blocked` and no
  cause (`classifyPullRequest` in `internal/githubmonitor/monitor.go` 252-268),
  and files a repair bead for it (`ensureGitHubPRRepairBead` in
  `cmd/gc/cmd_github.go` 262). No Go source there reads a branch's rules or
  its protection: tests aside, the one Go line that names either is the comment
  on `StateBlocked` in `monitor.go`, which says GitHub reports such a block, and
  no reference page names `rules/branches`, a ruleset or
  `required_status_checks`. None reads a token's OAuth scopes. Not covered.
- **bd's GitHub gates.** A `gh:pr` gate reads only a PR's state and title, and
  resolves on MERGED, escalates on CLOSED and waits while OPEN
  (`checkGHPRWithRunner` in `cmd/bd/gate.go` 1516-1566). It reads nothing of a
  base. Not covered.
- **GitHub's own reads** are what the change composes, through gh, the
  adapter's one client: the rules from every ruleset that targets a branch
  ([Get rules for a branch](https://docs.github.com/en/rest/repos/rules#get-rules-for-a-branch)),
  the legacy protection's summary on the branch, which an account without the
  admin role its full read needs can make
  ([Get a branch](https://docs.github.com/en/rest/branches/branches#get-a-branch)),
  the token's scopes in the `X-OAuth-Scopes` header
  ([Scopes for OAuth apps](https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/scopes-for-oauth-apps)),
  and in GraphQL a commit's combined status, the PR's `potentialMergeCommit`
  and `Commit.file(path:)` on the branches' tips. The same scopes page says a
  token without `workflow` may write a workflow file only where a file of the
  same path and contents is on another branch, which is the test the gate
  applies.

## The gate's withdrawal once the PR can merge

The need: a gate a person is asked on, withdrawn once GitHub reads the PR
CLEAN or UNSTABLE, which a base that requires no check reaches with no check
run to pass.

- **A `gh:pr` gate** closes on the PR's merge (above), which core's
  `gate-sweep` order checks every 30 seconds
  (`internal/bootstrap/packs/core/orders/gate-sweep.toml`). It is a machine
  wait, not a person's ask, and it reads no merge state, so it closes neither
  when GitHub reads the PR mergeable nor for a person. Not covered.
- **Gas City's PR monitor** reclasses a PR as `clean` once GitHub reads it so
  (`classifyPullRequest`), and its repair bead is a writer of its own that the
  landing order does not file. Not covered.

## The withdrawal before a merged or closed PR's bead closes

The need: a red-check gate on a PR that merged or closed is moot, and the
landing order's close of the PR's bead must not meet it.

- **bd's close policy** refuses an update that would close a bead with a live
  direct blocker, returning `ErrCloseBlocked` unless the caller forces the
  close policy (`Update` on `Lifecycle` in `issueops/issueops.go` 585-590). Its
  reason is that a live blocker holds the bead's work. Here the blocker is a
  red-check gate, a person's ask whose premise the merge or the close ended,
  so the landing order withdraws it (`human-gate.sh --retract`) and closes the
  bead under the policy, forcing nothing. Measured on 2026-11-30, read-only
  over every rig's store: no bead holds a refused close
  (`merge_result=pull_request_merged_close_refused`), and four red-check gates
  are open, three `pr-fix-unmoved` and one `pr-check-unreported`, each on a PR
  still open, so each would have made its PR's landing refuse the close had the
  PR merged with the gate open.

## The app of a saved check suite

The need: which app runs each check suite at the head, so the gate names a
queued suite only where the base names its app for a check that has not
reported.

- **Gas City's PR monitor** reads the check rollup's contexts, with no check
  suite and no app (`pullRequestsQuery`). Not covered. The saved read's own
  record of what it keeps is the
  [Saved GitHub read](../../docs/warrants.md#saved-github-read) warrant.
