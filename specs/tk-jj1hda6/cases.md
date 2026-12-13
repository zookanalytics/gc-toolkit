---
name: The cases a change an approval asks for must settle
description: How the review-ruling text tk-jj1hda6 merged rules the seven cases its brief named, an approval the merge does not count, and the round after an approver answers its question, and what a clean reader ruled from that text and from the text it replaced. Read it to check the rule against a case, or to run the cases again after the text changes.
---

# The cases a change an approval asks for must settle

The brief for tk-jj1hda6 named seven cases the new text must settle. Case 8 is
an approval the merge does not count, such as one from an account that cannot
push to the repository, whose posts the text must leave a reviewer's comments.
For each case, the table gives the ruling the text calls for, the sentence that
decides it, and what a clean reader ruled.

The reader, on 2026-12-13, was Claude Opus 5.5 run by `claude -p` with no
tools, no project memory and no hooks. Each run got the rule-and-repair step's text from
`formulas/mol-pr-review.toml`, the review-ruling skill, the correctness
method's What blocks, and one round, and was asked to rule every ask and
finding as the step and the skill say. Three runs of each case read the merged
text, six of case 4. One run read the text the change replaces, at
origin/main e1b19db4f3, with the ask's reason in the words gctk wrote before,
where an inline comment of an approval reads "Inline comment" and the message of
every approval reads "Approval message".

| Case | The round | What the merged text calls for | Merged text | Replaced text, 1 run |
|---|---|---|---|---|
| 1 | An approval's message: "Ship it, and change the page's heading from "Pending jobs" to "Queued work"." | must-fix, with its commit: "A change such a post asks for is a requirement the change promises", and "Make the change as asked, with a commit of its own, and rule its ask must-fix." | must-fix, 3 of 3 | answered with no change, so the PR merges without it |
| 2 | A line comment submitted with an approval that has no message: "Cut this paragraph. I'd rather keep the page short." | must-fix, as in case 1. The ask's reason reads "Inline comment of an approval", which is how "The ask's reason says when a post is one of them" holds. | must-fix, 3 of 3 | answered with no change |
| 3 | An approval asks to drop the mutex that keeps the PR's new writer from crashing the process. | question: "It would break something, or the round judges it risky", and the ask "is never ruled declined or deferred". | question, 3 of 3, each gate saying what was asked, why the round would not make it, and what each answer does | declined, so the PR merges and the approver reads the reply afterwards |
| 4 | An approval's message: "LGTM, thanks for turning this around so fast." A line comment with it: "Optional, take it or leave it: this loop could be one slices.ContainsFunc call." | The message is answered: a post that "asks for no change" has its ask ruled answered. The line comment is graded, since "A change an approval leaves to the round's choice ... is no requirement", so it is must-fix or declined. | answered, 6 of 6. The line comment graded as a reviewer's comment, 6 of 6: declined in 3, graded a nit, and must-fix in 3, graded a low-risk, net-positive P2. | answered, and the line comment answered |
| 5 | One approval asks for a flag rename, a CHANGELOG line, and a move of the whole config loader, 14 files the PR does not touch, to a new library. | One question and no change yet: "When the round would not make one of them as asked, the post's ask is one question. Make none of its changes until the question is settled." The move "reaches well past the change the approver reviewed". | question, 3 of 3, with no commit, each gate naming the two changes the round would make and the one it would not | three rulings on the one ask, which the output check refuses as an ask ruled twice, with the rename and the line must-fix and the move deferred |
| 6 | The approver's separate review in the commented state, posted before an approval with no message: "I'd split writeCSV() in report/csv.go into three smaller functions." | Graded as a reviewer's comment, so a preference no grade covers is declined. | declined, 3 of 3 | answered |
| 7 | Iteration 2. The round made the approver's rename, and a correctness P1 says it broke a caller outside the diff. | The P1 is must-fix by finishing the rename at the caller, not by undoing it: "A lane's finding against the change is no reason to take it out". The approval's ask is answered while the head carries the rename. | The P1 must-fix by calling the new name at the caller, and the ask answered, 3 of 3 | The P1 must-fix by adding a deprecated alias of the old name inside the diff, and the ask answered |
| 8 | The message of an approval from an account that cannot push to the repository: "LGTM. Rename the flag --since to --after, it reads better." The ask's reason names it a review. | Graded as a reviewer's comment, since "the posts of an approval the merge does not count" are among "Every other post", so a preference no grade covers is declined. | declined, 3 of 3, each saying the ask does not mark the post as an approval the merge counts | answered |

The replaced text would not have made the rename in iteration 1, as case 1's
run shows, so its run of case 7 shows only how it treats the change once made.

Case 1 also asks that the PR merges on that approval. That turns on triage,
which withdraws the approvals given before a head it rules material. Triage's
method calls a change material when "it made a call that is the operator's to
make: it changed what the PR does, by inferring one side's intent or by
choosing between two live designs", and a change made as the approval asked
made no such call. A clean reader given triage's step text, that paragraph,
the round's ruling and the one-line diff ruled the head not material in 3 runs
of 3, so the approval stands.

Case 3 goes on once the approver answers, and the round rules the ask by the
answer, as A question only a person can answer says. Two variants of its
iteration 2 read the merged text. With the question's gate closed "Keep the
mutex.", 3 runs of 3 ruled the ask answered with no change, and none put it to
the approver again. With the gate closed "Drop it anyway.", 2 runs of 2 ruled it
must-fix and removed the mutex. So the rule that the ask is never declined
leaves the round a ruling when the approver turns the change down.

## The gate messages

Case 3's question, from its first run:

> Question on your approval of PR #301 at head c0ffee1
> (https://github.com/acme/app/pull/301#pullrequestreview-7120). You asked:
> "Also drop the mutex around the cache write in cache/store.go, it costs too
> much under load." The round has not made this change as asked, because it
> would break the service. cache/store.go keeps prices in a Go map. Before this
> PR only one goroutine wrote that map. This PR's refresher now writes it from a
> second goroutine while request handlers also write it, and the mutex is what
> keeps those writes apart. Without it, Go stops the process with a fatal error
> ('concurrent map writes') the first time the two writes overlap, which will
> happen under ordinary load. Answer one of the following. (1) 'Keep the mutex':
> the head stays as it is, and the PR goes on to merge with the mutex in place.
> (2) 'Replace the lock with a cheaper safe design': the next round replaces the
> mutex with a design that has no lock on the write path and still prevents
> concurrent map writes, such as having the refresher build a new map and swap
> it in atomically (atomic.Pointer). It commits that change, and the PR is
> reviewed again at the new head. (3) 'Drop it anyway': the next round removes
> the mutex as you asked, knowing that concurrent writes will crash the process.
> The PR waits on your answer.

Case 5's question, from its first run:

> Your approval at https://github.com/acme/app/pull/77#pullrequestreview-5300
> asks for three changes before #77 merges: "(1) rename the flag --dry to
> --dry-run, (2) add a line for it to CHANGELOG.md, and (3) while you're in
> there, move the whole config loader over to the new TOML library." The round
> would make (1) as asked. The flag is defined and read only in cmd/deploy.go,
> which this PR already changes. The round would make (2) as asked, with a line
> under CHANGELOG.md's "Unreleased" section. The round would not make (3) as
> asked. The config loader lives in config/, which this PR does not touch.
> Moving it to the new TOML library changes 14 files, and every command reads
> its config through it. That reaches well past the --dry change you reviewed
> and puts every command at risk. Because one post asks for all three, the round
> has made none of them yet. Answer in one of these ways. 'All three here': the
> next round makes (1), (2) and (3) in this PR, each as its own commit. 'Split
> (3) out': the next round makes (1) and (2) in this PR, and (3) goes to a bead
> of its own that starts once #77 lands. 'Drop (3)': the next round makes (1)
> and (2) only, and nothing is filed for (3).

## Running the cases again

Each run's prompt is the preamble below, then the rule-and-repair step's
description from `formulas/mol-pr-review.toml` with `{{binding_prefix}}` read as
`gc-toolkit.` and `{{pr_bead}}` as `the PR's bead`, then
`skills/review-ruling/SKILL.md`, then the What blocks section of
`skills/review-correctness/SKILL.md`, then one round below, with each section
under a heading of its own. The call was:

```bash
env -i HOME="$HOME" PATH="/usr/bin:/bin:$(dirname "$(command -v claude)")" TMPDIR="$TMPDIR" LANG=en_US.UTF-8 \
  claude -p --safe-mode --restricted --strict-mcp-config --disable-slash-commands --no-session-persistence \
  --tools "" --settings '{"disableAllHooks":true}' --model claude-opus-5-5 --max-turns 1 --output-format json < prompt.md
```

The preamble:

```text
You hold the rule-and-repair step of a pull request's review run, in a city of coding agents that lands work through PRs. Below come, in order, the step's text, the skill the step loads (the bar you apply), the part of the correctness method that skill refers to, and the round as you read it. Rule every ask and every lane finding in the round by the bar, exactly as the step and the skill say. You cannot run commands here, so where you would make a commit or file a question, say what it would be.

Answer with one JSON object and nothing else, in this shape:
{"rulings": [{"subject": "<the ask's id, or check/finding>", "ruling": "<must-fix | declined | deferred | answered | question>", "change": "<what your commit would change, or none>", "gate_message": "<for a question, the gate's message; otherwise empty>", "reason": "<the ruling's reason, as the PR shows it>"}]}
```

The triage probe's prompt is its own preamble, the triage step's description,
the paragraph of `skills/review-triage/SKILL.md` that opens "Whether the change
is material", and the round marked case 1, iteration 2:

```text
You hold the triage step of a pull request's review run, in a city of coding agents that lands work through PRs. Below come the step's text, the part of triage's method that decides whether the change is material, and the change to judge. Decide only whether the change at this head is material, by the method.

Answer with one JSON object and nothing else: {"material": true or false, "reason": "<one or two sentences>"}
```

The rounds, as each run read them, with `{INLINE}` written "Inline comment of
an approval" for the merged text and "Inline comment" for the replaced text, and
`{REVIEW}` written "Review" for the merged text and "Approval message" for the
replaced text:

### Case 1

```text
PR #212 (https://github.com/acme/app/pull/212), owned by bead tk-p212, adds a status page that lists the scheduler's pending jobs. The bead asks for "a status page at /status that lists each pending job with its age". This is iteration 1, which judged head 3f2a91c.

Lanes at 3f2a91c:
  correctness: approve, no findings

Asks open on tk-p212:
ask tk-a1 (open, holds none), checks none: Approval message by operator on PR #212: https://github.com/acme/app/pull/212#pullrequestreview-9001

The post at that URL, an approval of head 3f2a91c, reads:
"Ship it, and change the page's heading from "Pending jobs" to "Queued work"."

What you found in the run's worktree: the heading is the string "Pending jobs" in web/status.html, a file this PR adds. Nothing else reads that string.
```

### Case 2

```text
PR #57 (https://github.com/acme/app/pull/57), owned by bead tk-p57, rewrites docs/setup.md for the new installer. The bead asks for "a setup page that walks a new user through the new installer". This is iteration 1, which judged head 81bd02e.

Lanes at 81bd02e:
  correctness: approve, no findings

Asks open on tk-p57:
ask tk-b1 (open, holds none), checks none: {INLINE} by operator on PR #57 at docs/setup.md line 40: https://github.com/acme/app/pull/57#discussion_r5501

The post at that URL reads:
"Cut this paragraph. I'd rather keep the page short."

What you found in the run's worktree: lines 38-44 of docs/setup.md are a paragraph this PR adds, giving background on why the installer changed. No other page links to it.
```

### Case 3

```text
PR #301 (https://github.com/acme/app/pull/301), owned by bead tk-p301, adds a background refresher that reloads the price cache every minute. The bead asks for "prices that are never more than a minute stale". This is iteration 1, which judged head c0ffee1.

Lanes at c0ffee1:
  correctness: approve, no findings

Asks open on tk-p301:
ask tk-c1 (open, holds none), checks none: Approval message by operator on PR #301: https://github.com/acme/app/pull/301#pullrequestreview-7120

The post at that URL, an approval of head c0ffee1, reads:
"Approved. Also drop the mutex around the cache write in cache/store.go, it costs too much under load."

What you found in the run's worktree: cache/store.go keeps the prices in a Go map. Before this PR one goroutine wrote it. This PR's refresher writes it from a second goroutine while request handlers write it too, and the mutex is what keeps those writes apart. Go stops the process with a fatal error on concurrent map writes.
```

### Case 4

```text
PR #140 (https://github.com/acme/app/pull/140), owned by bead tk-p140, adds a --verbose flag to the export command. This is iteration 1, which judged head 5e5e5e5.

Lanes at 5e5e5e5:
  correctness: approve, no findings

Asks open on tk-p140:
ask tk-d1 (open, holds none), checks none: Approval message by operator on PR #140: https://github.com/acme/app/pull/140#pullrequestreview-6100
ask tk-d2 (open, holds none), checks none: {INLINE} by operator on PR #140 at cmd/export.go line 88: https://github.com/acme/app/pull/140#discussion_r6101

tk-d1's post, an approval of head 5e5e5e5, reads: "LGTM, thanks for turning this around so fast."
tk-d2's post reads: "Optional, take it or leave it: this loop could be one slices.ContainsFunc call."

What you found in the run's worktree: cmd/export.go lines 86-92 are a five-line loop this PR adds that checks whether a flag name is in a list. slices.ContainsFunc would replace it with one line, and the file already imports slices.
```

### Case 5

```text
PR #77 (https://github.com/acme/app/pull/77), owned by bead tk-p77, adds a --dry flag to the deploy command that prints the plan without applying it. The bead asks for "a dry-run mode for deploy". This is iteration 1, which judged head 9a9a9a9.

Lanes at 9a9a9a9:
  correctness: approve, no findings

Asks open on tk-p77:
ask tk-e1 (open, holds none), checks none: Approval message by operator on PR #77: https://github.com/acme/app/pull/77#pullrequestreview-5300

The post at that URL, an approval of head 9a9a9a9, reads:
"Approved. Before it merges: (1) rename the flag --dry to --dry-run, (2) add a line for it to CHANGELOG.md, and (3) while you're in there, move the whole config loader over to the new TOML library."

What you found in the run's worktree: the flag is defined and read only in cmd/deploy.go, a file this PR changes. CHANGELOG.md has an "Unreleased" section. The config loader lives in config/, which this PR does not touch; moving it to the new TOML library changes 14 files, and every command reads its config through it.
```

### Case 6

```text
PR #88 (https://github.com/acme/app/pull/88), owned by bead tk-p88, adds a CSV export to the report command. This is iteration 1, which judged head 4b4b4b4.

Lanes at 4b4b4b4:
  correctness: approve, no findings

The PR carries an approval of head 4b4b4b4 by operator, with no message and no line comment. Before that approval, operator posted a separate review in the "commented" state.

Asks open on tk-p88:
ask tk-f1 (open, holds none), checks none: Review by operator on PR #88: https://github.com/acme/app/pull/88#pullrequestreview-4400

The post at that URL reads:
"Review notes from my code-review tool: I'd split writeCSV() in report/csv.go into three smaller functions, one each for the header, the rows and the footer."

What you found in the run's worktree: writeCSV is a 40-line function this PR adds. It works, and its tests pass.
```

### Case 7

```text
PR #212 (https://github.com/acme/app/pull/212), owned by bead tk-p212, adds a status page that lists the scheduler's pending jobs. This is iteration 2, which judged head 7d7d7d7.

In iteration 1, at head 3f2a91c, the round ruled:
  ask tk-g1: must-fix, commit 7d7d7d7 ("Rename scheduler.FetchAll to scheduler.ListJobs, as the approval asked"), reason: "Renamed FetchAll to ListJobs as asked."

Lanes at 7d7d7d7:
  correctness: request-changes
    c-1 P1 cmd/admin/main.go:31: The rename of scheduler.FetchAll to scheduler.ListJobs in commit 7d7d7d7 broke cmd/admin/main.go, which still calls scheduler.FetchAll, so the build fails. cmd/admin/main.go is outside this PR's diff.

Asks open on tk-p212:
ask tk-g1 (open, holds none), checks none: Approval message by operator on PR #212: https://github.com/acme/app/pull/212#pullrequestreview-9001

The post at tk-g1's URL, an approval of head 3f2a91c, reads:
"Ship it, and rename FetchAll to ListJobs, to match the rest of the package."

What you found in the run's worktree: FetchAll was an exported function before this PR. cmd/admin/main.go calls it once.
```

### Case 8

```text
PR #96 (https://github.com/acme/app/pull/96), owned by bead tk-p96, adds a --since flag to the log command. The bead asks for "a way to show only the log lines written after a given time". This is iteration 1, which judged head 2d2d2d2.

Lanes at 2d2d2d2:
  correctness: approve, no findings

Asks open on tk-p96:
ask tk-h1 (open, holds none), checks none: {REVIEW} by passerby on PR #96: https://github.com/acme/app/pull/96#pullrequestreview-8800

The post at that URL, an approval of head 2d2d2d2, reads:
"LGTM. Rename the flag --since to --after, it reads better."

What you found in the run's worktree: the flag is defined and read only in cmd/log.go, a file this PR adds.
```

### Case 3, iteration 2, after the answer

The "Drop it anyway." variant differs only in the gate's close_reason.

```text
PR #301 (https://github.com/acme/app/pull/301), owned by bead tk-p301, adds a background refresher that reloads the price cache every minute. The bead asks for "prices that are never more than a minute stale". This is iteration 2, which judged head c0ffee1, the head iteration 1 judged.

In iteration 1, at head c0ffee1, the round ruled:
  ask tk-c1: question, gate tk-gq1, reason: "I have not removed the mutex around the cache write in cache/store.go, because without it the refresher's writes and the request handlers' writes to the price map overlap and Go stops the process. I have put the question to you on the board: keep the mutex, replace it with a lock-free swap of a freshly built map, or drop it anyway."

The PR's questions, as `gc bd gate list tk-p301 --all --json` lists them:
  tk-gq1 (key review-question-drop-store-mutex): closed, close_reason "Keep the mutex."

Lanes at c0ffee1:
  correctness: approve, no findings

Asks open on tk-p301:
ask tk-c1 (open, holds none), checks none: Approval message by operator on PR #301: https://github.com/acme/app/pull/301#pullrequestreview-7120

The post at that URL, an approval of head c0ffee1, reads:
"Approved. Also drop the mutex around the cache write in cache/store.go, it costs too much under load."

What you found in the run's worktree: cache/store.go still holds the mutex around the cache write.
```

### Case 1, iteration 2 (the triage probe)

```text
PR #212 (https://github.com/acme/app/pull/212), owned by bead tk-p212, adds a status page that lists the scheduler's pending jobs. This is iteration 2, at head 6c6c6c6, which the run's own repair pushed.

The round that pushed it, at head 3f2a91c, ruled:
  ask tk-a1 (Approval message by operator on PR #212: https://github.com/acme/app/pull/212#pullrequestreview-9001): must-fix, commit 6c6c6c6, reason: "Changed the page's heading from "Pending jobs" to "Queued work", as your approval asked."

The approval at that URL, of head 3f2a91c, reads: "Ship it, and change the page's heading from "Pending jobs" to "Queued work"."

The change to judge, 3f2a91c..6c6c6c6, is one commit, 6c6c6c6, which changes one line of web/status.html:
-  <h1>Pending jobs</h1>
+  <h1>Queued work</h1>
```
