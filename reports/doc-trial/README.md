# Documentation standard trial

Two units rewritten to one standard, to see what holds and what breaks. These
are drafts beside the originals. Nothing in the pack was changed.

| Unit | Original | Draft |
|---|---|---|
| `gctk pr reconcile --help` | 3,126 words, `services/gctk/internal/cli/prland.go:78` | 483 words, [gctk-pr-reconcile.help.txt](gctk-pr-reconcile.help.txt) |
| `docs/worktree-reclaim.md` | 1,248 words | 661 words, [worktree-reclaim.md](worktree-reclaim.md) |

## The standard used

1. One sentence first, which lets the reader accept or reject the unit.
2. A working example with its output before any explanation.
3. The contract in fixed slots. For a command: flags, reads, writes, output,
   guarantees, exit. For a page: one table per question the reader arrives with.
4. One job per unit. What belongs to another unit is linked, not restated.
5. The pack's own terms are defined where they are met. Gas City's are not.

## What the command showed

**The help was missing its own contract.** The command prints
`<bead> <action>: <detail>` and has 23 action words
(`services/gctk/pr/landing.go:378-473`). The 3,126-word help names about ten of
them in passing and lists none. `readied`, `disposed`, `requeued`,
`revalidate`, `retry`, `settled`, `resolved`, `assigned`, `moved` and `skipped`
do not appear as actions. The exit rule is also simpler than the help's 90-word
statement of it: exit 2 means at least one line read `retry` or `failed`
(`landing.go:528`). The slots forced both facts out; the prose had hidden them.

**The help is a specification, not a contract.** The command has two flags.
The other 3,000 words say which act each PR state owes, which is the landing
order's design. The same material is in three places:

| Copy | Size |
|---|---|
| `gctk pr reconcile --help` | 3,126 words |
| `docs/refinery-merge-cadence.md`, "The landing order" | 5,518 words |
| the comment at the head of `orders/pr-reconcile.toml` | about 80 lines |

The sentence about a fetch getting a SIGTERM and a kill 5 seconds later is in
all three.

**The design signal.** One command reports 23 outcomes because one run does
about nine jobs: land, ready a draft, pour a review run, return a changed head,
close a retired PR, carry out withdrawals, take feedback, answer red checks,
write labels. Each of those fits the slots on its own (when it applies, what it
writes, what a failure leaves). The whole does not. Whether that is nine
commands, or one command over nine documented acts, is a design question the
help text has been absorbing.

**What the draft could not do.** Its example uses placeholder details, because
no captured run was at hand and a real one needs a live store. A tested example
needs a fixture the help can be generated from.

## What the page showed

**Half the words carried the reader's answers.** The page answers four
questions: what removes a tree, why is mine still there, how do I release it,
how do I restore one. The original answers them in narrative order, so the
reaper's seven conditions come as a list of what must hold, and the reader
inverts it to find their case. The draft is a cause-and-fix table, which is the
shape `pull-request-states.md` already uses.

**What was cut, and where it would go:**

| Cut | Why | Home |
|---|---|---|
| The Scope section | about the page, not the subject | the opening sentence, and links |
| Why the tree sits outside every home | rationale | a design record, or nowhere |
| How the reaper parses a bead id from a directory name, and why a converse sitting's home never matches | Gas City's implementation | upstream |
| "A probe that fails holds its tree" | a hold cause too rare to act on | arguably should stay as a table row |
| Why `prune-branches` skips these branches | rationale | upstream, or nowhere |

**An upstream question.** About a third of the original documents Gas City's
reaper, cited by symbol (`reapClosedBeadWorktrees`). If the reader runs Gas
City, that belongs upstream and this page links to it. I did not check whether
upstream documents the conditions; if it does not, the table stays here until
it does.

**One fact got more prominent.** The reaper deleting ignored files, including a
checkout of another repository, was the fifth paragraph of a section. It is a
data-loss warning and now reads as one.

## Did the standard hold

- **It held for both units**, and the drafts keep every fact a reader acts on,
  to my reading. Both need a check by someone who knows the behavior.
- **It works as a design check.** The command fits the slots only by pointing
  at a specification elsewhere. The page fit with nothing left over.
- **It serves both readers from one page.** Neither draft has agent-only
  apparatus, and neither lost anything an agent needs to act.
- **The saving is not from shorter prose.** It came from giving each fact one
  home. The command draft only works if the landing order's specification has
  one home and the other two copies go.

## Open after the trial

1. Where does a behavior specification live once: the code's comments, a docs
   page, or the order's file? The landing order has all three.
2. Rationale and history have no slot. Do they get a home, or are they left to
   the commit log and the bead?
3. Can examples be generated from tests, so they cannot drift?
