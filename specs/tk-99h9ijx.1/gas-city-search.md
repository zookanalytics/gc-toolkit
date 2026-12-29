---
name: Gas City search for merging an approved PR GitHub reads BLOCKED
description: The Gas City, bd, gascity-packs and GitHub primitives searched for the surface tk-99h9ijx.1 adds to the landing order's red-check act, namely the merge it asks GitHub for when nothing the city checks holds an approved PR GitHub reads BLOCKED, the read of whether the city's login may merge past the base's rules, and the gate that puts GitHub's refusal to a person in GitHub's words. It says what each search found at a named upstream commit, why none covers the need, and which causes the change leaves in place. Read it when reviewing that change, or when the arch check asks for the search.
---

# Gas City search for merging an approved PR GitHub reads BLOCKED

Read on 2026-12-21 at `gastownhall/gascity` main 7d8f39810b57
(2026-12-21T12:34:23Z), `gastownhall/beads` main d021f43ba033
(2026-12-18T07:03:54Z) and `gastownhall/gascity-packs` main 003b0da0707a
(2026-12-11T04:06:11Z). The gate this act files has its own search in
[tk-9q2fryu's record](../tk-9q2fryu/gas-city-search.md), and the record's merge,
which this act's request reuses, in
[tk-1tfzr71.66's record](../tk-1tfzr71.66/gas-city-search.md#the-decision-to-merge-units-2-and-3).

## Asking GitHub to merge a PR it reads BLOCKED

The need: GitHub reports an approved PR `BLOCKED` with no rule named, and that
state can be stale or held by a rule the city does not read. Once nothing the
city checks holds the PR, a merge request is the one read that names GitHub's
reason, since GitHub checks every rule of the base as it merges, so a stale
state lands and a held one is refused in GitHub's words.

- **Gas City's PR monitor** classes every PR GitHub reads `BLOCKED` as
  actionable with the failure kind `blocked` and no cause
  (`classifyPullRequest` in `internal/githubmonitor/monitor.go` 252-280), and
  files a repair bead for it (`ensureGitHubPRRepairBead` in
  `cmd/gc/cmd_github.go` 262). Its one command,
  [gc github pr backfill](https://docs.gascity.com/reference/cli#gc-github-pr-backfill),
  reports PRs that "need repair: failed checks, merge conflicts, blocked
  mergeability, or branches behind their base". No Go source there, tests
  aside, names `mergePullRequest`, `enablePullRequestAutoMerge`,
  `viewerCanMergeAsAdmin` or `gh pr merge`, so Gas City merges no PR and asks
  GitHub for no reason. Not covered.
- **bd's `gh:pr` gate** reads a PR's state and title alone
  (`gh pr view <id> --json state,title` in `checkGHPRWithRunner`,
  `cmd/bd/gate.go` 1516-1566) and resolves once the PR merges. It merges
  nothing and reads no reason a merge is held. Not covered.
- **gascity-packs.** The `gstack` pack's `land-and-deploy` skill runs
  `gh pr merge --auto`, then `gh pr merge --squash` where auto-merge is not
  enabled, and after any non-zero exit reads the PR's state and never calls the
  merge again (`gstack/skills/land-and-deploy/SKILL.md` 1430-1495). An agent
  follows it in a session, so it is no order and decides no record, and its
  auto-merge leaves a permission standing past the decision, which the landing
  order does not grant. No pack's order merges a PR. Not covered.
- **GitHub's own primitive** is what the change composes, through the same
  request the record's merge makes (`askMerge` in
  `services/gctk/pr/landing.go`):
  [`mergePullRequest`](https://docs.github.com/en/graphql/reference/mutations#mergepullrequest)
  with `expectedHeadOid` pinned to the head the one-PR update's re-read
  judged, or `enqueuePullRequest` where the base requires a merge queue. A
  merge GitHub refuses answers with the reason in its errors, as the sample
  `services/gctk/internal/gh/testdata/merge-not-mergeable.json` records:
  `"Pull Request is not mergeable"`, at the path `mergePullRequest`.

## Whether the city's login may merge past the base's rules

The need: a merge request from a login GitHub lets bypass branch protection
lands the PR past the very rule that holds it, so the act asks for no merge
from such a login.

- `MergePullRequestInput` takes `clientMutationId`, `pullRequestId`,
  `commitHeadline`, `commitBody`, `expectedHeadOid`, `mergeMethod` and
  `authorEmail` (GitHub's GraphQL schema, read on 2026-12-21), so no field of
  the request keeps a login that may bypass to the base's rules.
- [`PullRequest.viewerCanMergeAsAdmin`](https://docs.github.com/en/graphql/reference/objects#pullrequest)
  "Indicates whether the viewer can bypass branch protections and merge the
  pull request immediately". The change reads it (`CanBypass` in
  `services/gctk/internal/gh/base.go`), and its answer for the city's login is
  recorded in `services/gctk/internal/gh/testdata/can-bypass.json`. No Gas
  City, bd or pack source reads it. Not covered elsewhere.

## Putting GitHub's refusal to a person

The need: the operator gets a question that quotes GitHub's reason, not a bare
flag.

- Gas City's repair bead carries the monitor's `github.*` keys and the failure
  kind `blocked` (`githubPRRepairVolatileMetadata` in `cmd/gc/cmd_github.go`),
  and no merge's refusal, since the monitor asks for none. Not covered.
- The change files the refusal as the existing `pr-merge-blocked.<n>` gate,
  through the pack's `human-gate.sh`, as the red-check act files each of its
  gates ([tk-9q2fryu's record](../tk-9q2fryu/gas-city-search.md)). It adds no
  gate key and no state.

## What the change leaves in place

The city's event log from 2026-12-14 to 2026-12-21 holds one merge request
GitHub refused, as opposed to one whose answer did not arrive: on 2026-12-20,
the city's token, which lacks GitHub's `workflow` scope, asked to merge a PR
that writes a workflow file, while GitHub read the PR mergeable, and the run
logged GitHub's refusal as a retry.

- **A refusal while GitHub reads the PR `CLEAN` or `UNSTABLE`**, the case the
  record holds, is still a retry of the record's merge, which files nothing
  and exits 2, so the city asks for the merge every minute and asks no person.
  A `pr-merge-blocked` gate is withdrawn once GitHub reads either state, so a
  gate filed from the record's merge would be withdrawn by the next run and
  filed again. The question it needs, one that stays while GitHub reads the PR
  mergeable, is tk-m3qd89w, which waits on this change's `gh.Rejection`.
- **No refusal is remedied by the city.** A refusal a person can meet comes to
  them as the gate's question.
- **A refusal GitHub gives for a race**, such as its base moving during the
  merge, files the gate as any refusal does, and clearing it has the city ask
  again. The record holds none, so it gets a sentence in
  `docs/refinery-merge-cadence.md` and no code. The operator sees it as the
  gate's question.
- **A refusal GitHub answers with no path on its error** is not read as a
  refusal (`rejectionIn` in `services/gctk/internal/gh/gh.go`), so the act
  retries it as a request whose answer did not arrive, and each run's line
  names it. The refusal recorded in `merge-not-mergeable.json` carries its
  path. The workflow-scope refusal in the record was logged from gh's stderr
  alone, so whether it carries one was not recorded.
