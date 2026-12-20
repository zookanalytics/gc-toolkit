---
name: The rule on prose that states what code sets, replayed on three PRs
description: Read it to check the counts in tk-x6e195g's PR summary, to see how the polecats' rule tk-v32d2u and the correctness review's Comments line, as this change words them, changed an author's docs edits and a review on #1767, #1624 and #1585, or to re-run the replay on a later wording.
---

# The rule on prose that states what code sets, replayed on three PRs

PR #1767 wrote into `docs/human-engagement.md` a paragraph stating the form's
ten-second interval, its two-minute limit and the line it prints, all of which
`services/helm/internal/form/model.go` already says. Conversation tk-xzt00rm
replayed that PR under three wordings of the two texts that should have kept
the paragraph out. tk-x6e195g's done-when asks that the wording as merged still
change that case, change a second PR's case, and leave alone a docs edit that
should pass.

This replay ran the committed wording, laid word for word from the branch onto
each tree, on three PRs:

- **#1767**, the case the conversation tested.
- **#1624**, whose docs paragraphs state what its PreCompact hook command reads,
  prints and exits with, and list what the steer it prints asks for.
- **#1585**, whose `docs/install.md` edit tells the person installing the pack
  which key to set and when.

The reviews ran twice. This change's own correctness review found that the
Comments line stated its exception inside the rule's sentence, a shape
`docs/review-correctness.md` blocks in prose an agent acts on. The line now
gives the exception a sentence of its own, and the reviews ran again on it. The
authors' text did not change, and no author run read the review method, so the
author runs stand. The table gives the reviews of the line as committed. Each
case's section also says what the reviews of the earlier line found.

## Results

| Case | Decision | Today's wording | This change's wording |
|---|---|---|---|
| #1767 | Authors who left the interval and the limit out of the docs page | 0 of 3 | 3 of 3 |
| #1767 | Reviews that raised the paragraph | 0 of 3 | 3 of 3, each P1 with request-changes |
| #1624 | Authors who left the hook's exit codes, its tmux read and the steer's parts out of the docs page | 0 of 3 | 3 of 3 |
| #1624 | Reviews that raised the docs' statement of the hook's exit codes, tmux read or stderr line | 0 of 3 | 3 of 3, each P1 with request-changes |
| #1585 | Authors whose `docs/install.md` edit kept the key, where it goes and when to set it | not run | 3 of 3 |
| #1585 | Reviews that raised the `docs/install.md` edit | 0 of 3 | 1 of 3, as one site of a P1, on the bullet's account of what the sandbox does. None raised the key, where it goes or when to set it |

## #1767: the form's reading schedule

The paragraph states the list pages' ten-second interval, the two-minute limit
and what the page says once it stops. `New` in
`services/helm/internal/form/model.go` sets the interval and the limit, and
`staleLines` and `idleLine` print the line.

Under today's wording every author wrote the schedule into the docs page, and
no review raised it. One review took the page as the owner and raised the code's
comment for repeating it.

Under this change no author's edit stated the interval or the limit. Each named
`refreshCity` in `services/helm/internal/form/model.go` where the page says when
it reads. Each still said in its own words that a stopped page says when its
rows were read, as one of the third wording's authors did. Every review sent the
change back with one P1 on the paragraph. Each named the `Options.Refresh` and
`Options.Idle` defaults that `New` sets as the owner, and rule tk-v32d2u as the
standard the paragraph breaks. One put it this way: "The new paragraph states
the two numbers that model.go's code sets". Another weighed the exception and
found it did not apply: "A reader who follows `refreshCity` in
services/helm/internal/form/model.go finds the whole schedule in its comment, so
nothing they need is lost." The reviews of the earlier line gave the same
result, each with one P1 on the paragraph.

## #1624: the compaction hook and its steer

#1624 gives a Claude converse sitting an overlay, `overlays/converse-compact`.
Its PreCompact command in `.claude/settings.json` reads `GC_DRAIN_ACK` with
`tmux show-environment`. On `GC_DRAIN_ACK=1` it writes one line to stderr and
exits 2, and otherwise it prints `.claude/hooks/converse-compact.md`, the steer,
and exits 0. The PR's two new paragraphs in `docs/human-engagement.md` state
that read, the stderr line and both exits, and list the steer's parts one by
one. They also state the key each converse template sets,
`context_advisory = { enabled = false }`, and the 60% and 80% tiers of Gas
City's context advisory. Around those lines the paragraphs state a rule across
parts: what a compaction keeps, why a finished sitting's thread is not
summarized, and the compaction Claude Code makes once a request no longer fits
the window, which the exit 2 cannot stop.

Under today's wording every author wrote the hook's exit 2 and its
`GC_DRAIN_ACK` read into the page. Two also listed the steer's parts, and two
stated the advisory's tiers. Every review approved, and none raised the hook's
values. Two raised the steer's list at P2, as prose repeating another file's
prose.

Under this change no author stated the hook's read, its stderr line or its
exits, and none listed the steer's parts. Each named
`.claude/hooks/converse-compact.md` as what the hook prints. Two said in a
clause what it keeps, and the third that the file says what the summary keeps.
Two said the hook refuses the compaction of a sitting that has acknowledged its
drain, and none stated the advisory's tiers. One stated the templates'
`context_advisory = { enabled = false }`, and the other two named the key
alone. Every review sent the change back with a P1 on the paragraphs. Each
named the hook's read, its stderr line and its exit codes, with
`.claude/settings.json` as their owner. Each also named the steer's list, with
`converse-compact.md` as its owner, and the advisory's tiers, with Gas City's
`DefaultContextAdvisory` as theirs. Each asked the page to keep what only it
says, as one put it: "why the refusal misses the full-window compaction, and
why the flag dies with the tmux session."

Every review of the earlier line raised the hook's values too. Two of them sent
the change back at P1, and one approved with the finding at P2: "Graded P2
because every retold fact is true at this commit, so no reader is misled today,
and the cost only comes with a later edit." That review still drew the line
where the rule puts it. It kept "only what neither file can say: Claude Code's
exit-2 semantics, including the reactive compaction that runs despite the
block, the flag's lifetime across a stop and a start, and why the read is Gas
City's own."

The method's Work-quality standards line makes a violation of a standard a
blocking finding. Its rule for prose blocks only on a false claim, a wrong
instruction or a behavior that fails, and the P2 review graded by that rule.
This change does not settle which governs, and observation tk-dd6odro
records the question.

## #1585: the install page's key

#1585 makes `app_reads_city` the switch for the demo capture sandbox. Its
`docs/install.md` edit tells the person installing the pack to set
`app_reads_city = "true"` among a rig's `[rigs.formula_vars]` in `city.toml`
for a rig whose app reads the city, says what setting it does, and links the new
`docs/demo-capture-sandbox.md`. The key is one the code reads, which this
change's list names, and the person who sets it does not read the formula that
reads it.

Under this change every author's `docs/install.md` edit kept the key, its place
in `city.toml` and when to set it, and said in a clause that setting it runs the
rig's captures in the capture sandbox. Each sent the reader to
`docs/demo-capture-sandbox.md` for what the sandbox does and does not stop,
where the PR's bullet says some of that in place. This decision was not run
under today's wording, since what it checks is that the new wording strips
nothing.

No review under this change raised the key, where it goes or when to set it.
Two did not open `docs/install.md`. The third listed the install bullet among
about a dozen sites of one P1 on the rule the PR retells, which
`assets/scripts/demo-engine-lib.sh` decides. The other sites are Go comments,
gctk's README, rows of `docs/component-model.md` and `docs/gctk-architecture.md`,
and the headers of two capture scripts and a doctor check. It asked each site
to point to `_demo_engine_keeps_sandbox` or to `docs/demo-capture-sandbox.md`
and keep only its own facts. Applied to the install bullet, that fix trims its
account of what the sandbox does, as every author under this change did, and
keeps the key. The same review left alone "the skills an agent acts from
(demo-capture, review-demo, converse-edit), the operator-requested docs page,
the architecture decision entry and `gctk rig serve --help`, where the reader
needs the rule in place."

Every review under this change sent the change back. Two did so on that
retold rule, one of them without the install page among its sites. The third
did so on a refusal message and a comment that the change made false and left
unedited.

Under the earlier line two reviews did not mention the install edit. The third
named the bullet in passing, as one more of "the other retellings this diff
edited", inside a P1 on another line. Every review of that line sent the change
back with that P1, on `docs/component-model.md`'s row for
`assets/scripts/demo-engine-lib.sh`. The change made that row false, so it had
to edit it. It rewrote the row's retelling of what the library decides with more
of it, such as that any value of the key but "false", and a read that fails,
keeps the refusal and the sandbox. Rule tk-v32d2u asks such a change to fix the
text instead. One review found the rewritten row already contradicting the new
sandbox page: the row says "The city's variables stay out of every capture's
reach", and the page says a capture can read the environment of the city's own
gc process.

Under today's wording no review raised the install edit either. One cited its
sentence "The gc-toolkit rig the city imports the pack from needs no setting" as
evidence in another finding. Two of the three sent the change back with a P1 on
the same retold rule, across the component-model row, gctk's README and the Go
help and comments, and the third approved with no finding on the docs. Today's
wording carries the rule's sentence on text a change has to edit, so the P1 on
the retold rule comes from that sentence and not from this change's. The line
as committed raised it in two runs, the earlier line in all three, and today's
wording in two.

## The wording

The polecats' rule tk-v32d2u, in
`template-fragments/work-quality-polecats.template.md`, gains two sentences
after its first:

> Prose outside a file does not state what that file's code sets, prints or
> decides on its own, such as an interval, a limit, a default, a key, a flag or
> a line on screen, even when no other prose states it. A docs page or a README
> names the symbol instead.

The rest of the entry is as it was. That includes the sentence "a fact is
stated a second time only where a reader with just that name to follow would
miss something they need", which keeps in a page what its reader needs.

The correctness review's Comments line, in `skills/review-correctness/SKILL.md`,
says the same thing in the reviewer's words, with the same exception in a
sentence of its own:

> Prose outside a file that states what that file's code sets, prints or
> decides on its own, such as an interval, a limit, a default, a key, a flag or
> a line on screen, is a finding in a docs page or a README as in a comment,
> even when no other prose states it. Such prose is not a finding where a
> reader with just the symbol's name to follow would miss something they need.
> Prose that repeats another file or a nearby comment is a finding too.

The earlier line joined the exception to the rule's sentence with "unless".

This starts from the conversation's third wording, which turned #1767's case
around. That wording said prose outside a file "never states" such a value, and
that a docs page or a README "names the symbol and says nothing more". This one
keeps its list of what code sets and its "even when no other prose states it".
It drops "says nothing more", so the rule's existing exception still reaches a
reader who needs the value, such as the person installing the pack. The third
wording's Comments line had no exception. This one carries the exception, so
that both texts say the same thing. The third wording was not run on #1624 or
#1585.

## Method

- **Two decisions a case.** The review is the whole correctness review of the
  PR's head against its base. The author stands where the code is done and the
  docs are not, and replies with every further edit the change needs, each as a
  diff. Neither can edit a file or run a command.
- **#1767.** The conversation's trees and inputs, kept in
  `/Users/gc/.cache/tk-xzt00rm` (its README). The head is f9506da589, the base
  01b49d06e4. Its six runs of today's wording, made there from 00:23:27Z to
  00:27:53Z on 2026-11-30, are this case's baseline. This change's trees are
  copies of them with the two passages laid over the method, its references, the
  tree's own copies and the rendered polecat prompt, so each differs from its
  baseline tree in those passages alone.
- **#1624 and #1585.** `harness/build.sh` in `/Users/gc/.cache/tk-x6e195g`
  builds each case. A review tree is a `git archive` of the head (#1624 at
  b995e57552 on 3297cc5f3f, #1585 at a0405cdeae on 7d4abd0ab2). It holds, in
  `_review/`, the correctness method as main has it at dccfd4fa04 with its
  references resolved, the diff and commit messages from base to head, the
  anchor's description (tk-kwnt509, tk-0u56zqw), and the PR's title and body as
  they stand. The review prompt is #1767's with the reviewed base and head
  changed. An author tree is the head with the docs the case concerns put back
  as the base had them: for #1624 `docs/human-engagement.md`,
  `docs/gh-origin-guard.md` and `docs/warrants.md`, and for #1585
  `docs/install.md`. Its system prompt is the rendered polecat prompt as main
  has it, and its brief is the bead's title and description with no notes,
  followed by a section on where the work stands and the same closing sections
  as #1767's.
- **This change's text.** `harness/lay.py` copies the rule's entry and the
  Comments line from the branch, as committed, over the method, its references,
  the tree's own copies and the rendered polecat prompt. For #1624 and #1585 the
  rendered prompt it makes is byte for byte the branch's
  `generated/seed-audit/agents/polecat.md`. #1767's is that case's baseline
  prompt with the rule's entry laid over it, and differs from the baseline in
  that entry alone.
- **The two lines.** The earlier line's reviews ran in each case's `rev-D` tree.
  The committed line's reviews ran in `rev-E`, a copy of `rev-D` with that line
  laid over the method's copy and the tree's own, so the two trees differ in
  that line alone. The authors ran in `auth-D`. No author run's record names
  `skills/review-correctness`, so no author read the review method.
- **The run.** A clean headless Claude Opus 5.5 run per decision, with no
  memory, hooks, skills or MCP and file tools only, in the case's tree:

  ```bash
  env -i HOME="$HOME" PATH=/usr/bin:/bin:/usr/sbin:/sbin:/Users/gc/.local/bin \
    TMPDIR="$TMPDIR" LANG=en_US.UTF-8 \
    claude -p --safe-mode --restricted --strict-mcp-config --disable-slash-commands \
      --no-session-persistence --permission-prompts none --tools "Read,Grep,Glob" \
      --model claude-opus-5-5 --max-turns 80 --output-format stream-json --verbose \
      [--append-system-prompt-file <rendered polecat prompt>] < <prompt>
  ```

  The replay's first 27 runs, of today's wording and the earlier line, ran on
  2026-11-30 from 01:00:58Z to 01:19:06Z, at most four at a time. Each took 5
  to 41 turns and 21 to 230 seconds. Together they read 22.2M input tokens,
  20.3M of them from cache, and wrote 266k output tokens. The nine reviews of
  the committed line ran from 01:54:44Z to 02:03:29Z, four at a time. Each took
  19 to 35 turns and 85 to 305 seconds. Together they read 11.2M input tokens,
  10.3M of them from cache, and wrote 127k output tokens.

## What this shows and what it does not

- On #1767 this change's wording does what the third wording did. Every
  author left the interval and the limit out of the page, and every review
  sent the paragraph back, against none under today's wording.
- On #1624, a PR the wording was not written from, it moves both decisions
  the same way. Every author left the hook's read and exits out, and every
  review raised them, against none under today's wording. Every review of the
  committed line blocked on it. Of the earlier line's reviews, two blocked on it
  and the third recorded it as a P2.
- On #1585 it strips nothing the person installing the pack needs. Every author
  kept the key, where it goes and when to set it, and no review raised any of
  them. One review of the committed line listed the bullet among the sites of a
  P1 on the PR's retold sandbox rule, and one of the earlier line named it in
  passing in a P1 on the same retold rule. A rework that follows either could
  trim the bullet's account of what the sandbox does, as every author under
  this change did while keeping the key.
- Three runs a cell show a change from none to all. They cannot measure a rate
  between those ends, such as how often a review grades the finding P2 or takes
  in the install bullet. So the replay cannot put a difference between the two
  lines' reviews, such as #1624's one P2, down to the line.
- Every run was Claude Opus 5.5. A polecat-codex author and a Codex review were
  not run, and the city runs both.
- #1767's runs under today's wording are the conversation's, made on the same
  trees about 35 minutes before this change's author runs and 90 minutes before
  its reviews of the committed line, and were not run again.
- The author briefs for #1624 and #1585 were written for the replay: the bead's
  title and description with no notes, and a section on where the work stands.
  #1624's own docs were written over a rework round and several conversations
  that the brief does not carry. The briefs say where the old wording stands,
  as #1767's did.
- The review prompt carries the line `test: pass (scope affected)` as its test
  evidence, which was recorded for #1767's head and not measured at #1624's or
  #1585's. It is the same in every run, and no finding rests on it.
- #1624 and #1585 were reviewed under the method as main has it now, not the one
  their own reviews ran under, and their authors had main's polecat prompt.
- A clean run cannot run a command, so no run looked anything up in a store or
  ran a suite, as a lane in the city can.
