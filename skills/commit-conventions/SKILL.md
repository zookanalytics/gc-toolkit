---
name: commit-conventions
description: Use when you are about to write a commit subject, a PR title or a PR's summary, such as choosing its conventional-commit type and scope, naming a branch on the bead title its PR takes, or composing the summary a PR publishes.
compatibility: Requires Gas City (gc CLI, $GC_* env, beads).
---

# Commit conventions

A commit subject and a PR title are one kind of line: `<type>(<scope>): <what
changes>`. The squash merge makes the PR title the commit subject on the target,
so that line is the change's name in the history.

Where a rig sets its own commit rules, its rules come first. Read them before you
choose: `docs/commit-conventions.md` in the repository the change is in, when it has
that page, and any commit rules its `AGENTS.md`, `CLAUDE.md` or `CONTRIBUTING.md`
states or names.

**The type says what the diff does**, never what kind of bead asked for it. A
task can be a `fix`, and a bug's branch can be only a `test`. A title for a whole
branch takes the type of its purpose, so a fix with its test is a `fix`. A
prompt, a formula step or a skill is behavior: changing what an agent does is a
`fix` or a `feat`, not `docs`.

| Type | The diff |
|---|---|
| `fix` | corrects behavior that was wrong |
| `feat` | adds behavior, or changes what a working feature does |
| `refactor` | restructures or removes code and changes no behavior |
| `perf` | does the same work faster or cheaper |
| `test` | adds or corrects tests, and nothing they test |
| `docs` | changes documentation or records, and nothing that runs |
| `build` | changes the toolchain, dependencies or CI |
| `ops` | changes how a deployment runs: infrastructure, backups, recovery |
| `security` | closes a security exposure |
| `style` | changes formatting only |
| `revert` | undoes an earlier commit |
| `chore` | is upkeep no other row describes |

A formula step that lists fewer types does not narrow this table.

**The scope says where in the system the change sits**, and it is yours to decide,
as the type is. Where the rig's rules name scopes, use the one the change is
mostly about, as in `fix(api): ...`. With no list, or for a change that spans the
whole system, write none, as in `fix: ...`, and never coin a name of your own.

**The words name what changes rather than how**, as an imperative phrase that
starts in lowercase, at most 72 characters with the type and scope: `fix: keep an
open PR's title current after a rework`, not `fix: re-read the title in pr-stack's
loop`. The symptom, the reason and the detail go in the body and in the PR summary.
A bead's title is a label filed before the work, so reuse its words only where
they name what the diff does.

A `!` before the colon marks a change that breaks a caller.

## A PR's summary

The refinery publishes the summary recorded on the branch's anchor, the bead its
PR is composed from, as the PR's `## Summary`. You are the one who has read the
diff, so say what changed and why, for a reviewer who was not in the conversation
the work came from.

**The summary opens with a brief the operator can answer in about a minute**,
because they accept or reject a PR from its summary, so the brief comes to
about 200 words in all. They may never have read the work's bead or a plan the
work followed. The brief is in plain words, with any identifier in parentheses,
and says a cost or a risk concretely. Every other detail, such as how the code
does it, how a figure was measured or a second reason, goes below the brief, in
the account or a collapsed section. The figure holds when the labels ask for
more than fits in it: give each label only what bears most on the decision, and
move the rest below. It answers these questions in this order, each under its
own bold label:

- **Problem.** What was wrong or missing, who met it, and what it cost them,
  with the measure the record gives, such as how often or how much. State it
  here, and never point at the bead for it. Take it from the need the work
  bead's description states and from a decided approach's problem line, as the
  build found it.
- **Change.** What approving changes for the people who met the problem. Leave
  how the code does it to the account below.
- **Cost.** What approving costs, such as what the change gives up or risks,
  what it adds that someone must keep running or how far it reaches past the
  problem, so a reader can weigh it against the problem's size. Where the
  branch delivers less than the need asked for, say what is left. Where the
  work had a decided approach, one sentence names the strongest alternative it
  set aside and why that lost, or says that the evidence made none viable.
- **Before merge.** What the merge has to wait for from a person or another
  branch, such as a look a person takes at the open PR's preview, a secret
  someone must store before the merge's own run reads it, or another branch
  that must land first.
- **After merge.** What approving sets in motion, such as a build or a restart
  the merge starts, when the change is live, or work that waits for this PR.

Leave out a label that has nothing under it, except Problem. A small change's
brief can be two sentences, and the first is still the problem.

**The brief compares the branch with the PR's target branch and with the need,
never with a plan the operator did not read**, such as a decided approach, an
earlier round of review or an earlier state of the branch, because a difference
from one of those tells them nothing. Say what the branch does. Cost's sentence
on the alternative a decided approach set aside is no such comparison, since it
names a way the branch was not built and why. A design the operator approved in
a PR of its own is a plan they read, so a departure from it that changes what
approving costs goes under Cost as a departure from that design. Any other
departure that changes what approving costs goes under Cost as the cost it is.

A branch that asks the operator to decide something more, such as a design
doc's decision for them or a call the branch made for them that costs something
either way, puts that decision straight after Problem: the stake, every option
and what it costs, which option the branch takes, and what happens if they do
not decide. A decided approach is no such decision, because approving accepts
it, so what its calls cost goes under Cost.

**What the merge rebuilds, restarts or deploys is read from the branch's own
paths**, at every stamp, a restamp as much as the first. The three-dot form
lists only what the branch changed, and leaves out what the target took after
the branch's base:

```bash
git diff --name-only origin/<target>...HEAD
```

The repository says what a merge of those paths starts and when it is live, in
the page of its own commit rules this skill opens by naming. Where it has none,
read the workflows it runs on a push to its default branch, under
`.github/workflows/`. After merge names each build, restart and deploy the
branch's paths start, and when the change reaches the people it is for, or says
that the merge starts none of them. A brief that leaves them out tells the
operator that nothing restarts.

**What approving sets in motion is read from the anchor**, at every stamp, a
restamp as much as the first. Work that waits for the PR depends on its anchor:

```bash
gc bd dep list <anchor> --direction=up --type blocks --json
```

A dependent that is armed can start once the anchor lands, and so can one with
a run already poured on it. `gctk bead holds <dependent>` names its arm and the
waits that still hold it (the `gc-toolkit.waits` skill, "Make a bead wait on other work").
The brief names each dependent that starts and what it does.

Each thing a person must do or decide before the merge goes where the `gc-toolkit.prs`
skill's "Hold its merge" puts it.

**The account of the diff follows the brief**, and says how the branch makes
the change: the behavior now, in the code's own terms, and the shape of the
change, in a short paragraph or a few bullets of markdown. It tells neither the
problem nor the change a second time. Anything that would take the open text
past one screen goes in a collapsed section below it.

**A plan the work followed goes in the first collapsed section below the
account.** When the work bead's notes carry a `## Decided approach` note, the
brief already gives its problem, its change and its cost as the build left
them. Under the summary line `The approach, and where the build left it`, give
why the approach was chosen, with the alternative that lost, and then each
thing the build changed from the approach and each call it made that the
approach left open, with why. When there is neither, say that the branch
builds the approach as decided. A design the operator approved in a PR of its
own gets a section of the same kind, which names each place the build left the
design and each call the build made that the design left open.

**The summary describes the branch, not the pass that writes it.** On a rework or
a rebase the PR publishes the whole branch, so an account of only the fix you just
made describes something no reviewer is looking at. Every stamp owes the same
brief, a restamp as much as the first composition, and a summary stamped earlier
stands only if it opens with one. Rewrite the brief to the branch's current state
instead of extending it, put a new qualification under the label it qualifies,
and put the round's mechanics in the account.

**A restamp after the operator approved** says under Before merge whether the
PR then needs their approval again. `gh pr view <pr> --json reviewDecision`
reads `APPROVED` once they approved. A restamp whose round pushes no commit,
such as one that corrects only the summary, leaves the head they approved, so
their approval stands and the PR then merges with nothing more from them. A
round that pushes commits can lose that approval in two ways. GitHub drops it
where the `pull_request` rule of
`gh api repos/<owner>/<repo>/rules/branches/<target>` reads `true` for
`dismiss_stale_reviews_on_push` or for `require_last_push_approval`, and Before
merge then says the PR waits for their approval of the pushed head. Where both
read `false`, GitHub keeps the approval, but the review of the pushed head
withdraws it when its triage rules the commits material (the
`gc-toolkit.review-triage` skill, "Whether the change is material"). Before
merge then says the PR merges with nothing more from them unless that review
rules the pushed commits material, and that it then waits for their approval of
the pushed head.
