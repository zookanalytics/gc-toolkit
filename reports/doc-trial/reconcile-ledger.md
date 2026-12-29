# Ledger: the old help of `gctk pr reconcile`

The old `prReconcileLong` (`services/gctk/internal/cli/prland.go`, 3,141 words)
was replaced by a contract of 499 words. This table accounts for each of its 26
paragraphs and bullet items: where its facts are stated outside the help, and
what was moved.

How it was checked: each paragraph was read against the doc comments of
`services/gctk/pr` (every top-level comment of `landing.go`, `handover.go`,
`withdraw.go`, `admit.go`, `gates.go`, `take.go`, `labels.go`, `writers.go`,
`feedback.go` and `redchecks.go`, and the adapters at the foot of `prland.go`)
and against "The landing order" in `docs/refinery-merge-cadence.md`. No code
path was run to confirm a comment says what the code does. Where a symbol is
named, the fact is in its doc comment unless "body" is said.

Columns: **a** is a doc comment in `services/gctk/pr` or beside it, **b** is the
docs page's heading under "The landing order".

| # | Paragraph (words) | a: code comments | b: docs page | Covered | Moved |
|---|---|---|---|---|---|
| 1 | "One run of the landing order over the store's…" (182) | `Reconcile`, `plan`, `seenPR`, `disposing`, `mayWork`, the comment heading `landing.go` | opening paragraphs; "The PR watch" for the poll's minute and the compare's hour | fully | none |
| 2 | "open at the head the refinery validated…" (99) | `decideAtHead`, `readyBar`, `admit` | table, row 1 | fully. A PR in its base's merge queue owing nothing is in `decideAtHead` only | none |
| 3 | "named by an open stay's gate…" (90) | the comment heading `gates.go`, `decideGates`, `returnStay`, `askMerge` (its body says why the gates are listed again) | not in this section | fully, in code only | none |
| 4 | "ready on the saved read: the one act checked…" (102) | `rereadAndDecide`, `rereadThen`, `merge`, `Watcher.Reread` | "The merge checks GitHub before it acts"; table, row 1 | fully | none |
| 5 | "open at another head…" (113) | `decideHeadChanged`, `sendBack`, `settle`, `record.HeadChanged` | table, row 2 | fully | none |
| 6 | "merged at the validated head…" (20) | `decideMerged`, `land`, `record.Merged` | table, row 3 | fully | none |
| 7 | "closed unmerged, merged at another head…" (27) | `except`, `gate`, `seenPR`, the `record` package's result constants | table, row 4 | fully | none |
| 8 | "Each run also resolves each open stay's gate…" (22) | `gateCloses`, `resolveClosed` | not in this section | fully, in code only | none |
| 9 | "Every act but the merge and the gate for…" (323) | the comment heading `landing.go`, `Options`, `pourReserve`, `Dispositions`, `one`, `lockWait`; `FetchBranch` in `services/gctk/internal/git/git.go` for the SIGTERM to git's group and the kill 5 seconds later | "So a run reads the store six times…" | fully. The list of acts that read nothing of GitHub first is in the docs page only | none |
| 10 | "Before any of these, while the saved read shows…" (243) | `withCarry`, `carry`, `carryOne`, `withoutHead`, `readUnrouted`, `withdrawRefusedKey`, `decideRequeued` | "Withdrawals come first" | fully | none |
| 11 | "A changed head that no withdrawal and no review…" (126) | the comment heading `handover.go`, `owedHandOver`, `keepOwed`, `wakeAndSettle`, `revalidate`, `record.Incomplete`; `wakes` in `prland.go` for the two `gc session` calls | "How the refinery hears of a changed head", which points at `handover.go` | fully, in code; the docs page only points | none |
| 12 | "A PR a ruling retired is decided apart…" (325) | `decideDisposed`, `decideRetired`, `dispose`, `askOnRefusal`, `refreshGates`, `Dispositions`, `HeldClose`, `RefusedClose`, `Disposal.GateKey`; `dispositions` in `prland.go` | table, row 5, without the refused close's gate | fully | none |
| 13 | "The review run is mol-pr-review, poured…" (156) | `admit`, `reviewFormula`, `reviewVars` (the var names are in its body), `heldBy`, `writers`, `failedRuns`, `runFailed`, `runFailedKey` | "The review run" | fully | none |
| 14 | "The run writes none of GitHub's side itself…" (33) | the comment heading `landing.go`, the comment heading `refresh.go`, `githubReadKey` | "…A run writes none of GitHub's side itself…" | fully | none |
| 15 | "It keeps each PR's status: and held: labels…" (190) | the comment heading `labels.go`, `labelPlans`, `writeLabels`, `putLabels`, `ensureLabels` | "The labels" | fully | none |
| 16 | "Each post on an owned PR that is feedback…" (279) | the comment heading `take.go`, `takePlans`, `untakenOn`, `take`, `takeLocked`, `refreshReserve`, `Post.reason` | "A person's post", "Whose posts count" | fully | none |
| 17 | "A red check or a conflict on such a…" (171) | the comment heading `redchecks.go`, `decideRed`, `redOn`, `newestAtHead`, `redKeys`, `withdrawRed`, `exceptingMoot` | "A red check or a conflict" | fully | none |
| 18 | "an approved PR GitHub reads DIRTY…" (28) | `decideRed`, `conflict` | same, bullet 3 | fully | none |
| 19 | "a required check that failed for a code…" (39) | `codeFailure`, `redCap` | same, bullet 4 | fully | none |
| 20 | "a deploy's failed check: pr-fix-noncode" (6) | `deployCheck`, `decideRed` | same, bullet 4 | fully | none |
| 21 | "a check that timed out, was cancelled…" (34) | `noncodeConclusions`, `noncodeFailure` | same, bullet 5 | fully | none |
| 22 | "an approved PR whose review passed, which GitHub…" (114) | `blocked`, `settled`, `stuckAfter`, `diagnose`, `unreported`, `holding`, `tryMerge`, `refused`, `bypassing` | same, bullet 6 | fully | none |
| 23 | "It takes its place among the acts in the…" (41) | `red`, `redLocked` | "Each gate's message says…" | partly: `Reconcile`'s comment named label writes and takes among the shuffled acts, and not the red-check acts or the gate resolves | one clause into `Reconcile`'s comment, naming `redPlans` and `gateCloses` |
| 24 | "A PR that lands on the rig's default branch…" (85) | `audit`, `Audit`; `seedAudit`, `carriesSeedAudit` in `prland.go` | "The seed audit after a landing" | fully | none |
| 25 | "It acts only on a bead it reads under…" (177) | `state`, `disposing`, `owesMark`, `mayWork`, `untakenOn`, `redOn`; the `ActAssigned` entry of `Actions`; `prReconcile` for the line's format | "What a run acts on", "Reading what a run did" | fully | none |
| 26 | "exit: 0 each record, each PR's labels and…" (116) | `Reconcile` (the tally in its body), the `ActRetry` entry of `Actions` | "Reading what a run did" | partly: no comment said that the exit turns on the two actions alone, for every kind of outcome | the rule into `Reconcile`'s comment; the three exit codes into a new comment on `prReconcile` |

## What else changed home

The 23 action words had a doc comment each on their constants in
`services/gctk/pr/landing.go`. Each now has one entry in `Actions` there: the
line the help prints, and above it a comment that says only what the line
leaves out. The constants carry no comment of their own. Three entries say more
than the old comments did, each read from the code that reports the action:
`excepted` is also a close the disposition writer refuses and two review runs
that ended without a result (`askOnRefusal`, `runFailed`), `skipped` is also a
bead the store no longer holds or that no longer owns the PR (`one`,
`takeLocked`, `redLocked`), and `moved` is also a bead that moved during a
merge's reads (`askMerge`).

## Totals

- Fully covered elsewhere already: 24 of 26.
- Partly covered: 2 (rows 23 and 26).
- Not covered at all: 0.
- Moved into doc comments: about 105 words (`Reconcile` about 60,
  `prReconcile` about 45). The new help's own comment and the `Actions`
  entries are not counted, since they restate nothing the old help held alone.

Of the 24, three are stated in code comments and not in the docs page's
section (rows 3, 8 and 11), and for parts of rows 9 and 12 the reverse or the
same holds as the rows say. Nothing was found in the docs page only that the
help also held, other than the list in row 9.

## Not certain

- Row 9: the 5-second kill is `fetchStopGrace` in `services/gctk/internal/git`,
  outside `services/gctk/pr`. It was left there.
- Row 13: the old help's "the record's PR bead, head, target and branch as its
  vars" is stated only by the assignment in `admit`'s body and by the docs
  page. No doc comment names the four.
- Coverage was judged by reading. A paragraph is marked fully covered when each
  of its sentences was matched to a comment or to the docs page, and a sentence
  that differs only in wording was taken as the same fact. A second reader
  could split a row finer and find a clause this pass took as implied.
- `reports/doc-trial/gctk-pr-reconcile.help.txt` is the earlier draft and no
  longer matches the help as built.
