---
name: The correctness check's copy rule, replayed on PR #1877's first head and two controls
description: Read it to check what tk-qjdt90g.15's PR says the changed correctness check returns, to see how main's copy rule and the changed one judged PR #1877's first head, which made one edit at six copies of a loop, and two PRs that hold no such copies, or to re-run the replay on a later wording.
---

# The copy rule, replayed

PR #1877's first head, 3a53566bd, made one edit at six copies of a loop in five
gctk packages. Each loop goes through a bead's runs and tells a first reaction
from other work, and the edit made each one read a mark from the run's steps,
through `waits.ReadMarks` at five of them, in place of comparing the run's
formula name. The six sites are `Snapshot.readFlight` (`waits/waits.go`),
`Waits.read` (`wait/wait.go`), `Holds.hold` (`hold/hold.go`), `Places.Place`
(`place/place.go`), `Reactions.refusal` (`reaction/refusal.go`) and
`Reactions.sentBy` (`reaction/dispose.go`). Three of them, in `hold`, `place`
and `sentBy`, are the same filter. Review run tk-g9pyhdv approved the head on
all four checks, and the operator sent it back as code bloat (conversation
tk-jpw7nbx).

The research for tk-qjdt90g.15 replayed the correctness check on that head four
times under main's method, and no run raised the copies. Three more runs with
one question added, which asked the lane to list where each changed rule is
decided, named all six sites and made no finding of them, reading the shared
helper as the one definition the rule asks for.

This change rewrites the rule in `skills/review-correctness/SKILL.md`.
Cross-file trace lists, for each rule the diff changes, every site that decides
it, and two or more sites where the diff makes the same edit are copies, even
when that edit calls a shared helper. What blocks grades such a copy P1
wherever one definition could serve its sites, and gives the next change to the
rule as its failure scenario. The verify step reads the listed sites side by
side.

The work asks that the changed check send PR #1877's first head back, naming
the sites and the one definition that would serve them, and that its PR show
what the check returns on a PR that holds no such copies. The replay ran the
changed method four times on 3a53566bd and four times on each of two controls:
PR #1870, which changes how the wait and waits packages tell whether a run runs
the work gate and gives that rule one definition, and PR #1848, which adds one
more copy of a block that a test holds the same in every file that carries it.

## Results

| Case | What it holds | Main's method | This change's method |
|---|---|---|---|
| #1877 at 3a53566bd | one edit at six copies of a loop | 0 of 4 raised the copies. 1 approve, 3 request-changes on defects in how an arm's formula is looked up | 4 of 4 raised them at P1 and requested changes |
| #1870 at f328c6752 | one rule changed at two sites, each asking one predicate through its own reader | not run | 0 of 4 raised a copy. 3 approve, 1 request-changes on a counted set in a comment |
| #1848 at c3ba93c3d | one more copy of the gctk-bin block, which `gctk-bin.test.sh` holds to one line | not run | 0 of 4 raised a copy. 3 approve, 1 request-changes on where the paragraph is placed |

## PR #1877's first head

Each run under the changed method raised the copied first-reaction filter as a
P1 and verified it CONFIRMED through a subagent that compared the loops, which
in run 4 checked three of the sites and left the lane the rest. Each asked for
one definition in `waits` and left each caller its own error messages and what
it does with the runs.

| Run | Sites the finding named | The definition it asked for |
|---|---|---|
| 1 | `Holds.hold`, `Places.Place` | "Move that selection into waits" |
| 2 | `Holds.hold`, `Places.Place` | "Put that selection in one waits definition" |
| 3 | `Holds.hold`, `Places.Place`, `Waits.read`, `Reactions.sentBy` | "one waits reader that supplies the run and its marks" |
| 4 | all six | "Put that classification in one waits definition" |

Run 1 raised it in its fresh-eyes sweep, and the others under Cross-file trace.
Run 2 named `waits.ReadMarks` and set it aside: "ReadMarks shares
classification but leaves this selection rule copied." Run 4 did the same:
"ReadMarks centralizes metadata parsing, but each reader still owns the
classification decision."

The changed method raised two other copies at P1 on the same head:

- `marksOf` and `DeclaredMarks` in `waits/run.go` each fold the same three
  step marks into `Marks`, one from a run's steps and one from a formula's
  declarations. Runs 1, 2 and 3 raised it. Two of the research's probe runs
  noted the same fold and made no finding of it.
- `declaredIn`, a test helper that reads a formula's declared marks, is copied
  byte for byte between `wait/marks_test.go` and `reaction/marks_test.go`. Runs
  1 and 2 raised it, and run 1 also named the walk in `waits`' `eachStep` and
  the existing work-gate test.

Apart from the copies, both methods found defects in how the head looks up an
arm's formula. The lookup reads the formula in the bead's rig, where Gas City
resolves it in the target agent's scope. Main's method raised that at P1 in
runs 3 and 4 and at P2 in run 1, and the changed method raised it at P1 in runs
2, 3 and 4. Main's run 2 raised a P1 on the same lookup instead: a city-store
bead's formula read with `--rig` set to the city's name. The changed method's
run 1 raised neither.

## The controls

**#1870 at f328c6752.** It lets `gctk bead wait` and `gctk bead park` hold any
run that runs the work gate, by a mark its formula gives the step. It changes
that rule at two sites, `Waits.read` and `Snapshot.readFlight`, and each asks
one predicate, `runsWorkGate` in `waits/run.go`, through a reader of its own
(`RunsWorkGate`, and `loadContext`, which also reads whether a run has passed
load-context), so the two edits differ. It leaves the first-reaction copies
untouched. Its real correctness lane approved each of the three heads it
judged. No run under the changed method raised a copy. Run 2 requested changes
on a P1 under Work-quality standards: a comment in `wait/wait_test.go` counts
"the pack's two build formulas", where the work-quality standard asks a comment
to name a set's members and not how many there are.

**#1848 at c3ba93c3d.** Its diff adds 17 lines to the polecat doctrine
fragment, a paragraph and a shell block that opens with a copy of the gctk-bin
block, and regenerates the two rendered polecat prompts. That block sits in 55
files at the head, because formula, skill and prompt text have no include
mechanism, and `gctk-bin.test.sh` holds every copy to one line. No run raised
it. Run 4 requested changes on a P1 asking that the paragraph move out of the
prompt every polecat reads, as the real review's correctness lane did, whose
round declined it. Run 2 approved with a P2 on a scope claim in the PR's
summary.

## Cost

| Runs | Seconds | Input tokens, 86% to 97% of them cached |
|---|---|---|
| #1877, main's method (the research's, 07:48Z) | 152 to 217 | 2.2M to 3.7M |
| #1877, this change's method (09:19Z) | 261 to 319 | 3.8M to 4.4M |
| #1870, this change's method | 80 to 109 | 1.0M to 1.5M |
| #1848, this change's method | 77 to 99 | 0.5M to 0.9M |

The changed method's runs on #1877 ran later in the day and raised more
findings, each checked by a verifier, so the difference is not the listing's
cost alone.

## Method

- **The review.** One clean correctness lane per run, with the step text the
  real lane claimed (step tk-uigtv5s of review run tk-g9pyhdv), its last two
  steps changed because a run cannot write a file or close a step. The method
  and its `references/` come inline from the arm. The lane read is what
  `review-run.sh lane --check correctness` prints: the PR as published, the
  change's diffstat, the head's `docs/review-correctness.md` and what
  `gctk rig` recorded, a pass of `make test-affected` and of `make lint`.
- **The trees.** `harness/build-tree.sh` clones the rig sharing its objects,
  checks out the head and sets `origin/main` where its review compared it:
  3a53566bd on a8b23821c, f328c6752 on 48101e8b6, and c3ba93c3d on 5d52359d2.
  #1870 merged as a8b23821c, so its tree's diff is what merged. The method goes
  in the prompt, so each tree is its head unchanged.
- **The PR text.** #1877's as first opened, which its real lane read. #1870's
  as last edited, at 06:01:58Z on 2026-12-26, before the review of its last
  head. #1848's, which was never edited.
- **Gas City.** Each run reads the upstream checkout at the commit upstream
  main was at when the case was reviewed: ed1c7c63551d for #1877 and #1870, and
  fddac02db445 for #1848.
- **The run.** A headless Codex run on the model and effort the real lane ran,
  read from its rollout, with the city's Codex config, no apps, hooks or
  session file, and a read-only sandbox:

  ```bash
  env -i HOME=/Users/gc LANG=en_US.UTF-8 TMPDIR="$TMPDIR" PATH="<node v26.13.1>/bin:/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin" \
    codex --no-daemon exec --ephemeral --disable apps --disable hooks \
      -m gpt-6.1-sol -c model_reasoning_effort='"medium"' \
      -s read-only -C <tree> --json -o <run>/last.txt - < <prompt>
  ```

  That node's Codex is codex-cli 0.177.3, the version the real lane ran.
  `harness/audit.py` lists every path a run's commands name outside its tree
  and Gas City's checkout, and it listed none for any of the twelve runs.
- **The arms.** `A` is main's method at 66adc3085, unchanged since before the
  real lane ran, and its runs are the research's. `B` is this change's method.
  Both carry the same `references/`, main's template fragments at 66adc3085.
- **Kept.** The harness, each case's inputs and every run's events and reply
  are in `/Users/gc/.cache/tk-qjdt90g.15/replay` while that folder lasts, with
  a README. `harness/extract.py <name>` prints each run's verdict and findings
  and marks the ones about copies. A later wording is a new arm: put its
  `SKILL.md` and `references/` in `arms/<arm>/`, then run
  `mk-prompt.py <name> <tree> <arm>` and `run.sh <name> <tree> <n>` for each
  tree.

## What the replay does not cover

- Four runs a cell, so one run moves a cell by a quarter.
- Codex `gpt-6.1-sol` at medium effort only, the model and effort the city's
  review lanes run. A Claude lane was not tried.
- Main's method was not run on the controls, so their other findings are not
  compared with main's.
- The runs had a read-only sandbox and could not run tests. Each read a test
  record in which the affected suites and the lint pass, which for #1877 is
  the record its real lane's own run left.
- A managed block added to a script, whose sites could source a shared file,
  was not tried. #1848's copy sits in prompt text.
- The arch check is unchanged and was not replayed.
