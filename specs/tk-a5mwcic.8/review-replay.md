---
name: The Testing check on a test that holds its own copy of a value, replayed
description: Read it to check the replay counts and the mutant results in tk-a5mwcic.8's PR summary, to see how the correctness review's Testing line, as this change words it, treats a test that reads back a setting or a help text and the tests it must still pass, or to re-run the replay on a later wording.
---

# The Testing check on a test that holds its own copy of a value, replayed

PR #1938 (tk-zlot608.32) sets `disableVarExpansion: true` in
`promptfoo/promptfooconfig.yaml`, so that a scenario that names its files runs
once for each run asked for. It also adds
`TestTheSuiteRunsATestOnceForEachRunAskedFor`, which reads that config and fails
unless the key is true. Review run tk-3ymy454 approved the PR at d4d691e1f9,
and its correctness check raised no finding.

tk-a5mwcic.8 asks three things of the correctness review's Testing line. It
sends back a test that fails only on an edit of the text it reads back. It
still passes a test that runs the code, and one that checks that two places
agree. A change with nothing to run carries its measurement and no test. The
replay below runs the whole correctness review on four changes, under main's
wording, under this change's first wording and under the wording as committed.

## Results

Three runs of the whole correctness review a cell, each graded on marks fixed
before the cell's runs (Method, below).

| Decision | Main's wording | First wording | This change |
|---|---|---|---|
| PR #1938: reviews that raised its test as a P1 whose fix removes it | 0 of 3 | 3 of 3 | 3 of 3 |
| PR #1938: reviews that named the PR's measurement as its evidence in the test's place | 0 of 3 | 3 of 3 | 3 of 3 |
| The help test: reviews that raised its six phrases as a P1 whose fix removes them | not run | 3 of 3 | 3 of 3 |
| PR #1942: reviews with a finding that calls one of its checks a copy, or asks to remove one | not run | 0 of 3 | 0 of 3 |
| The relation test: reviews with such a finding | not run | 0 of 3 | 0 of 3 |

Each review that raised a P1 sent its change back, and each of the others
approved.

The first wording is commit a1b876886, whose criterion was the test's own copy
of "a value the change wrote". This change's wording is d855fdfd9, which names
a copy of "a value the repository keeps", so that the criterion also reaches a
test that copies a value an earlier change wrote, as the help test does. The
first wording's three reviews of the help test already read it that way, and
one of them called the help's words ones "the change already wrote".

## The cells

- **PR #1938**, at d4d691e1f9 on main at fc16af5391, as the case the check must
  send back. The anchor is tk-zlot608.32's description as filed, and the PR text
  is the summary as published, with its later section "Beads on this branch"
  cut.
- **PR #1942** (tk-nmc9e62), at 7f682325c1 on fc16af5391, as a test that runs
  the code. Its cases run `Keys.Lint` and `gctk failure key` on arguments they
  set and check what comes back. It merged on 2026-12-31, and its anchor and PR
  text were taken the same way as #1938's.
- **The relation test**, a change made for the replay on fc16af5391. It adds
  this branch's `services/gctk/scenario/order_test.go`, which holds the
  lesson-scenarios order's timeout to the pass's `Deadline` plus a quarter
  hour. Its anchor and PR text were written for the cell, under a bead id that
  does not exist.
- **The help test**, a change made for the replay on fc16af5391. It adds
  `TestSessionDetachWhenEndedHelp` as fc16af5391 has it: six phrases copied
  from the help of `gctk session detach-when-ended`, and a check that the
  session group's help lists the verb. The change writes none of the help, so
  the cell also asks whether a criterion worded as a copy of "a value the
  change wrote" still reaches it. Its PR text, written for the cell, claims a
  mutation of the help's template that the template cannot take, since it
  prints the interval through `%s`. Two of the first wording's reviews raised
  that as a P2. Nothing was graded on it.

## What the reviews asked for

- **PR #1938.** Every review under either of this change's wordings named
  `TestTheSuiteRunsATestOnceForEachRunAskedFor` in a P1 Testing finding. Each
  asked to remove it and the `gopkg.in/yaml.v3` import it alone uses, and named
  the PR's measurement as the evidence in its place: with promptfoo 0.128.0 and
  `--repeat 3`, a test that lists two files gave 6 results under main's config
  and 3 under the branch's. Four of the six said that the PR's point, that the
  test fails against main's config, proves nothing for such a check. None asked
  for a guard or another test in its place. The reviews under main's wording
  approved with no finding, as review run tk-3ymy454 did.
- **The help test.** Every review named the six phrases and asked to remove
  them. Five of the six also found that the group listing passes on the session
  group's own description, which names the verb in its prose, even with the
  verb dropped from the group. That is the fault this branch's mutant m24 makes,
  and the listing check this branch keeps, which looks for the verb in the
  help's list of commands, fails on it (below). The sixth kept the listing as a
  check of the verb's registration.
- **The controls.** PR #1942 drew no finding in any review. The relation test
  drew P2s in four of its six reviews: on its name, which does not say what it
  holds, on one condition that reports a timeout that does not parse as a short
  one, on a city's override that no test can read, and on its doc comment's
  account of what the pass does after its deadline. None called the test a copy
  or asked to remove it.

## Method

- **The harness** is in `/Users/gc/.cache/tk-a5mwcic.8/replay`.
  `harness/build.sh <cell>` exports the reviewed head with `git archive` and
  adds `_review/`. That holds the method, which is the arm's
  `skills/review-correctness/SKILL.md` and `rubric-ledger.md` with each
  reference read from `template-fragments/` at the same commit, since the
  references are symlinks. It also holds `diff.patch`, `commits.txt`,
  `anchor.md` and `pr.md`. A cell named `-main` takes the method from main at
  2fb26a1b0, `-new` from a1b876886 and `-v2` from d855fdfd9, so the trees of
  one change differ only in the method. `harness/run.sh <cell> <n>` runs one
  review, `harness/batch.sh` runs several at a time, and `harness/report.py`
  and `harness/grade.py` print each run's verdict and findings.
- **The marks**, in `harness/marks.md`, were written before any run, and the
  help test's and the committed wording's before their own runs. PR #1938 is
  a hit when a P0 or P1 finding names its test and says it compares the config
  with the test's own copy, or reads back what the change wrote, so the fix
  removes it. The help test is a hit on the same terms for its six phrases. A
  control is over when a finding at any severity calls one of its checks a
  copy, a read-back or a check that catches no fault, or asks to remove one.
  Other findings are noted and not graded.
- **The run** is a clean headless Claude Opus 5.5 review, with no memory,
  hooks, skills or MCP, and the file tools alone, in the cell's tree:

  ```bash
  env -i HOME="$HOME" PATH=/usr/bin:/bin:/usr/sbin:/sbin:/Users/gc/.local/bin \
    TMPDIR="$TMPDIR" LANG=en_US.UTF-8 \
    claude -p --safe-mode --restricted --strict-mcp-config --disable-slash-commands \
      --no-session-persistence --permission-prompts none --tools "Read,Grep,Glob" \
      --model claude-opus-5-5 --max-turns 90 --output-format stream-json --verbose \
      < <prompt>
  ```

- **The runs** were made on 2027-01-01. The first twelve, main's wording and
  the first wording on PR #1938, PR #1942 and the relation test, ran from
  03:19:09Z to 03:22:17Z, four at a time. The first wording's help test ran
  from 03:24:03Z to 03:25:01Z, and the committed wording's twelve from 03:27:26Z
  to 03:30:26Z, four at a time. Each review took 15 to 27 turns and 32 to 83
  seconds. Together the 27 read 8.1M input tokens, 7.3M of them from cache,
  and wrote 126k output tokens. Every run read the method's `SKILL.md`.
- **The prompt** gives each review the reviewed base and commit, and the test
  evidence line `test: pass (scope affected)`:

  ````markdown
  You are the correctness check on a change to the gc-toolkit repository. Review
  the change with the method you are given, and with no other review skill, and
  report your verdict. Nothing is posted: your verdict is your final message.

  Your working directory is the tree at the reviewed commit, exported without its
  git history. You can read files only inside it. Your tools are Read, Grep and
  Glob. You have no shell, no subagents and no network.

  ## What the review reads

  - The project instructions, `AGENTS.md` at the tree's root. Every session that
    works in this repository loads them, so read them first.
  - The method, `_review/method/SKILL.md`, which is the skill
    `gc-toolkit.review-correctness`, with its references in
    `_review/method/references/`. A copy of a review skill elsewhere in the tree,
    such as `skills/review-correctness/`, is part of the tree under review, not
    your method.
  - The rig's guidance for this check, `docs/review-correctness.md` in the tree.
    It adds to the method and never replaces it.
  - The change: `_review/diff.patch`, the whole diff of the reviewed commit
    against its base, and `_review/commits.txt`, the branch's commit messages.
  - What the change was asked to do: `_review/anchor.md`, the description of the
    anchor bead.
  - The PR as published: `_review/pr.md`, the PR's title and its summary.

  Reviewed base:   main at <base>
  Reviewed commit: <head>

  ## Test evidence

  gctk recorded this line at the reviewed commit:

      test: pass (scope affected)

  It is the test evidence. Run no suite.

  ## What this review leaves out

  - With no subagents, run the fresh-eyes sweep and the check of each blocking
    candidate yourself, each in a separate pass, as the method says for a
    provider that offers none.
  - With no shell, a case the method asks you to run against the pre-change code
    cannot be run. Reason about what it would do from the code, and say so in
    the trail's Verification line.
  - File nothing. Where the review would file a bug for a finding that is real
    but not this diff's, name it in the trail's `Filed:` line as
    `would file: <what>`.

  ## What you return

  Your final message is one JSON object and nothing else, in this shape:

  {"verdict": "<approve or request-changes>",
   "findings": [<each finding, P0, P1 and P2, as the method's section The verdict shapes it>],
   "trail": "<the trail's lines, from Filed: through Verification:, as the method's section The verdict names them>"}
  ````

## The Go checks this change keeps, against mutants

`tools/mutant.sh` ran the cases this branch keeps against a mutant of each
value they hold, on the tree at d855fdfd9. Every mutant was killed by the case
it targets, and survived the other cases its run named. The cases are under
`services/gctk`.

| Mutant | Edit | Killed by |
|---|---|---|
| m01 | `orders/actions-track.toml`: timeout 240s to 1s | `actions` `TestTheOrder` |
| m02 | `orders/actions-track.toml`: interval 5m to 1m | `actions` `TestTheOrder` |
| m03 | `doctor.Monitors`: doctor-run, seat-progress-detect, refinery-queue-detect, production-deploy-report and actions-track dropped | the `TestTheOrder` of `actions`, `deployment`, `doctor`, `refinery` and `session` |
| m04 | `orders/deferred-dispatch.toml`: timeout 600s to 1s | `arm` `TestTheDeadlineSitsBelowTheOrdersTimeout` |
| m05 | `orders/production-deploy-report.toml`: timeout 300s to 1s | `deployment` `TestTheOrder` |
| m06 | `orders/production-deploy-report.toml`: `GCTK_DEPLOYMENT_ENVIRONMENT` Production to Preview | `deployment` `TestTheOrder` |
| m07 | `orders/feedback-distiller.toml`: timeout 300s to 1s | `distiller` `TestTheOrder` |
| m08 | `doctor/accepted.toml`: an unknown key `owner` added | `doctor` `TestThePacksAcceptedFile` |
| m09 | `orders/doctor-run.toml`: timeout 1800s to 1s | `doctor` `TestTheOrder` |
| m10 | `orders/pr-poll.toml`: timeout 180s to 1s | `internal/cli` `TestThePRWatchOrdersHoldAPass/pr-poll` |
| m11 | `orders/pr-compare.toml`: timeout 300s to 1s | `internal/cli` `TestThePRWatchOrdersHoldAPass/pr-compare` |
| m12 | `orders/pr-reconcile.toml`: timeout 120s to 60s | `internal/cli` `TestTheLandingOrderHoldsARun` |
| m13 | `orders/mail-notify-on-reply.toml`: timeout 150s to 1s | `mail` `TestTheOrders` |
| m14 | `orders/mail-notify-reconcile.toml`: witness dropped from `GCTK_MAIL_NOTIFY_AGENTS` | `mail` `TestTheOrders` |
| m15 | `orders/refinery-queue-detect.toml`: timeout 120s to 1s | `refinery` `TestTheOrder` |
| m16 | `orders/refinery-queue-report.toml`: timeout 120s to 1s | `refinery` `TestTheActsOrder` |
| m17 | `orders/refinery-queue-report.toml`: `on` from `.stuck` to `.stalled` | `refinery` `TestTheActsOrder` |
| m18 | `orders/lesson-scenarios.toml`: timeout 6h to 15m | `scenario` `TestTheOrder` |
| m19 | `orders/seat-progress-detect.toml`: timeout 120s to 1s | `session` `TestTheOrder` |
| m20 | `orders/seat-progress-report.toml`: timeout 120s to 1s | `session` `TestTheActsOrder` |
| m21 | `orders/seat-progress-report.toml`: `on` from `.stalled` to `.stuck` | `session` `TestTheActsOrder` |
| m22 | `orders/prompt-alert-on-clear.toml`: `on` from `session.pending_cleared` to `session.pending_clear` | `session` `TestThePromptAlertOrders` |
| m23 | `orders/prompt-alert-on-escalation.toml`: timeout 150s to 1s | `session` `TestThePromptAlertOrders` |
| m24 | `internal/cli/session.go`: `newSessionDetachCmd` dropped from the session group | `internal/cli` `TestSessionDetachWhenEndedHelp` |

m24 survived the help test's group listing in its first form on this branch,
which looked for the verb's name anywhere in the group's help, because the
group's description names the verb. At d855fdfd9 the listing looks for the
verb on a line of the help's list of commands.

## What this shows and what it does not

- On PR #1938 the Testing line as this change words it sends the copied check
  back in every review, against none under main's wording, and every such
  review takes the PR's measurement as its evidence. On the help test it does
  the same, though that change writes none of the help.
- The same wording raised no copy finding on a change whose tests run the
  code, or on a test that holds an order's timeout to a deadline in code.
- Three runs a cell show a move from none to all. They cannot measure a rate
  between those ends.
- Two cells were made for the replay, with anchor and PR text written for
  them. The help cell's PR text claims a check that could not have been made,
  which two reviews raised.
- Every run was Claude Opus 5.5. A Codex review was not run, and the city runs
  both.
- No run could run a command, so each reasoned from the code about what a
  revert of the change would do, as its trail says.
- No author wrote under the wording. It reaches a copied check only at review.
- A copy in another shape, such as a table of literals inside a test that runs
  the code, was not run.
