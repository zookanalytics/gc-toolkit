---
name: converse-settle
description: Converse's end of a sitting, which records the outcome, sends the work a ruling needs, answers the gates it settles, signs off and closes the conversation (safety-critical).
---

# End the sitting

Each call starts a fresh shell, so set `CONV`, `CONVERSATION` and `SUBJECT`
literally, from the entry's output, at the top of every call below.

The sign-off answers the gates the ruling settles and closes the conversation,
so take it only when nothing important is pending. When the operator still has
something to read or answer, such as a live decision or a routing answer, post
the hand-back, keep the conversation open, and go on (`gc-toolkit.converse-continue`).
That skill answers at once a gate the operator has ruled on. A settled sitting
signs off here rather than waiting for a dismiss. A sitting that stays runs
everything below up to the sign-off, then signs off through `gc-toolkit.converse-stay` in
place of the close.

Whether a sitting that sends work ends here or stays is the operator's choice.
Put it to them with your recommendation, and say when a stay would come back,
in their terms (the prompt's End or stay). A stay comes back for one piece of
work, to discuss the result with the operator whatever it finds. The city has
finished with a PR when only the operator's part is left on it, as
`gc-toolkit.converse-stay`'s When a stay comes back defines.

| The stay is for | It comes back |
|---|---|
| New work that opens its own PR | Once the city has finished with that PR. Work that closes first brings the sitting back at its close. |
| A rework of the PR under discussion | Once the city has finished with the PR again. |
| The conversation's own subject | Once the city has finished with the subject's PR. A subject that closes first brings the sitting back at its close. |
| Work that opens no PR of its own | Once the work closes. |

## Record

Record what the operator decided in the subject's notes, as a decision: what
was decided, why, the question or recommendation it answered, the conversation
it was made in, and what it changes. When they accepted a recommendation, what
was decided is the recommendation as it was put to them. The `gc-toolkit.records` skill
says when their exact words belong in the note. Put `--notify` before
`"$SUBJECT"` when the decision changes what the work on the subject should do:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" bead note "$SUBJECT" "The operator ruled in conversation $CONVERSATION: <what was decided>. <why>. It answered <the question or the recommendation>. <what it changes>."
```

The sitting's account of its work, such as what it found, measured or
proposed, goes in the subject's comment thread:

```bash
gc bd comment "$SUBJECT" --file <a file holding the account>
```

When the notes have grown past a quick read, append a current-state block too.
The newest current-state block is in force, and the prep primes from it:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" bead note "$SUBJECT" "## Current state ($(date -u +%Y-%m-%d))
<where things stand>
Decisions in force: <each decision in force>
Open questions: <each open question, or none>"
```

When the operator judged an epic's contract or its course, the
`gc-toolkit.converse-epic-review` skill's writes record it, each field in its own key.
The record goes on the subject alone. A gate the sitting answers can block a
bead that is not the subject, and that bead reads the answer in the gate's
resolve reason.

## Settle the subject's dispatch path

The hold kept the subject's arm and its pool route, so once its gate is
answered and nothing else holds the subject, an arm sends the subject, and a
pool route has that pool claim it. Settle both before you make the subject's
wait on work you send (Send the work, below), and before any answer to a gate
on the subject, at the sign-off or on a turn's `--answer`. Take the case that
fits the ruling:

- **The ruling lets the subject go on the way the question it answers said a
  yes would**, as a ruling that takes an answer's recommendation does. Accept's
  dry run states that way as `after_yes`
  (`gctk bead accept "$SUBJECT" --dry-run`). Keep the arm and the route, and
  send nothing yourself: once the gate is answered, the arm or the route sends
  the subject.
- **Any other ruling**, including one that takes a recommendation whose yes
  carries the subject on, such as a start. Withdraw the arm and the route. The
  block below disarms the subject and clears a pool route. The disarm runs
  whatever the subject carries: it exits 0 once no arm remains. The block
  prints its `carries no arm and no pool route` line only once each write has
  exited 0. Without that line, make no wait and answer nothing:

```bash
WHY="<the ruling, one line>"
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
ROW=$(gc bd show "$SUBJECT" --json) \
  && ROUTE=$(printf '%s\n' "$ROW" | jq -er --arg s "$SUBJECT" 'if type == "array" and length == 1 and .[0].id == $s then (.[0].metadata["gc.routed_to"] // "") | tostring else error("unread") end') \
  && "$GCTK" bead disarm "$SUBJECT" --reason "$WHY" \
  && { [ -z "$ROUTE" ] || gc bd update "$SUBJECT" --unset-metadata gc.routed_to; } \
  && echo "$SUBJECT carries no arm and no pool route"
```

Withdraw before the wait, and never once it stands: the wait arms the
subject's validating closer, and the disarm would take that arm off too.

## Send the work

When the ruling needs work, file it, make the subject wait on it, and then send
it, in one block before the sign-off, so the subject is checked and closed once
the work lands. The `gc-toolkit.work` skill says which bead carries the work
and what its description holds, and the `gc-toolkit.choose-formula` skill chooses its
formula. Write what was agreed into the order as a list of items. Each item is
a thing the result either covers or does not.

Record a ruling that changes what the work on a bead should do as a note on
that bead, with `--notify` (the `gc-toolkit.records` skill). Add the flag whether or not
that work is running.

The work you send is yours to get right. What the operator says is direction to
reason through: take each point up in the course or say why not. A remark is
not an order to carry out to the letter, and it is not a decision they made.
The operator usually engages and reviews at the big picture, unless they call
out a specific item, and their go means they trust the course. So put first in
the hand-back's decision, each as its concrete result in a short line, what
they would most want to stop: anything the course removes, any change of
scope, and anything it asks of another rig. Send the work once they have
decided, not while they are still thinking it through.

Write the order in your own voice, on the `gc-toolkit.work` skill's filing template (File
new work), with each point the operator raised carried into it. Each item of
what was agreed goes under the part it is: an outcome under Outcome, and a
requirement or a design they approved under Constraints. Quote their words
where their words carry the point, and never write your reading as their
ruling. A reading of yours goes under Open.

The order is the description of a task you file, in this rig's store or
another's, or the brief of a rework the sign-off files (below). In the block
below, the description goes through a quoted heredoc, so what it quotes stays
as written. Once the create has returned the bead's id, the subject waits on
the work, and only then is the work sent. The wait's brief says what the work's
landing settles on the subject, and what to check once it has, and the
subject's validating closer checks the brief then. Last, the comment records
the dispatch as one of the visit's actions, which the comment on the subject's
PR lists:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
DESC=$(cat <<'BLOCK'
<the order, on the `gc-toolkit.work` skill's filing template, with each point the operator raised>
BLOCK
) \
  && WORK=$(gc bd create "<title>" -t task -d "$DESC" --json | jq -er '.id') \
  && GCTK_SCRIPTS_DIR="$CONV" "$GCTK" bead wait "$SUBJECT" --for "$WORK" --then close --brief "<what that work's landing settles here, and what to check once it has>" \
  && GCTK_SCRIPTS_DIR="$CONV" "$GCTK" bead send "$WORK" --to <rig>/<pool> --on <formula> --reason "<the ruling it carries out>" \
  && gc bd comment "$CONVERSATION" "Sent work: <what it will do, in plain words>"
```

The wait prints one line that says what it set up. When the line says the
subject keeps another course, the wait stands alone and no closer checks the
subject: say so in the hand-back. When the wait, the send or the comment stops
or refuses, the work is filed already. Fix what its message names, then run
again by itself each of them that did not land, in the block's order. A wait
run again finishes what an earlier run started.

When the ruling sends several pieces, file each piece and make the subject wait
on it before you send any, in one run of the block: a create and a wait for
each piece, then a send for each, then the comment. Nothing works a piece until
it is sent, so every wait stands before any piece can land. The first wait arms
the closer, which starts once nothing holds the subject, so it cannot start
before the last wait. Every wait takes the same brief, which covers them all,
since the closer checks the newest brief alone.

Record any other act on the subject's universe the same way once the act
lands, in one plain sentence that names no other rig or its beads.

When the sitting stays for work it sends itself, promise that work right after
its send, before the sign-off (`gc-toolkit.converse-stay`, Stay). The stay comes back for
that one piece. Before it stays, tell the operator that each other piece of
work the ruling sends brings no return of its own.

- **Beside the subject, not under it.** Work the subject waits on is a
  dependency. Add `--parent <epic>` only when the work belongs to that epic.
  The subject's parent, as `"$CONV/converse-parent.sh" "$SUBJECT"` prints it,
  applies only when the work serves the same epic.
  It is the subject's own parent, or the nearest open bead above it once that
  parent has closed. Under a Delivery whose aim does not cover the work, the
  work goes under that Delivery's epic.
- **An epic's own decomposition is its member**, created with `--parent "$SUBJECT"`,
  and the epic makes no wait on it, because bd refuses a `blocks` edge from a
  parent to its own descendant, so leave the block's wait out. A sitting that
  stays for it promises it.
- **An epic waits on a dependency the sitting sent by a park**, in place of the
  block's wait, which refuses an epic:
  `"$GCTK" bead park "$SUBJECT" --waiting-on "$WORK"`.
- **Another rig's pool**: run the create as `gc bd --rig <rig> create`. The
  block's wait holds the subject on that work as it does on work in this rig,
  and asks nobody anything. The line the wait prints says how it waits.
- **An epic the ruling files**: create it with the `gc-toolkit.work` skill's epic create,
  then append a note that says whose words each field is:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" bead note <the new epic> "Filed $(date -u +%Y-%m-%d) by $GC_SESSION_NAME in conversation $CONVERSATION. Proposed by this sitting: <each field it wrote, or none>. Stated by the operator: <each field they stated or approved, quoting their words, or none>."
```

**A rework's order is its ruling line**, which the sign-off hands the rework
as the operator's ruling (`--rework`, below). So the line names a brief, or
states their decision as Record, above, does: what was decided, why, and the
question or recommendation it answered, and nothing they did not decide. When
the rework needs more than their decision, write the order in the notes of the
PR's anchor, the bead the rework is for: the subject, or the bead
`--pr-anchor` names when the ruling reaches more than one PR (below). A
scaffold is such an order already, because the operator ruled each of its lines
(`gc-toolkit.converse-iterate-document`):

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
NOW=$(date -u +%Y-%m-%dT%H:%M:%SZ) \
  && BRIEF="## Rework brief ($NOW)
$(cat <<'BLOCK'
<the order, on the `gc-toolkit.work` skill's filing template, with each point the operator raised>
BLOCK
)" \
  && "$GCTK" bead note --notify <anchor> "$BRIEF" \
  && echo "the brief is written, headed ## Rework brief ($NOW)"
```

No closing line means the store refused the brief: send no rework. Otherwise
the ruling line names the brief, as `gc-toolkit.converse-iterate-document`'s line names
its scaffold:
`--ruling "Rework PR #<number> to the brief in the notes of <anchor>, the block headed ## Rework brief (<the time the write printed>)"`.

**A follow-up that cannot start until another bead lands waits on it, and
starts by itself once it has** (the `gc-toolkit.waits` skill). Never send it now, and never
leave it for someone to send later. The operator routed it in this sitting, and
nothing on the bead shows that or the pool they chose, so the call says both:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
GCTK_SCRIPTS_DIR="$CONV" "$GCTK" bead wait <follow-up> --for <blocker> --then start --operator-routed --route <rig>/<pool> --reason "<why it waits>"
```

When the blocker is in another rig's store, the same command makes the wait,
and the follow-up starts by itself once the blocker closes. The line the
command prints says how it waits.

## Answer the gates

The sitting answers only the gates its conversation replies to: the gate engage
was pointed at, a gate its hold filed, and any other human gate the operator
rules on within the subject's universe. To answer a gate the conversation does
not reply to yet, add the reply, then name each bead the answer releases, so
that an answer releasing more than the subject is given knowingly. The list
prints `nothing waits on it` when nothing does, so a list that prints nothing
has not answered: run the list again before you answer the gate.

```bash
gc bd dep add "$CONVERSATION" <gate> --type replies-to \
  && gc bd dep list <gate> --direction=up --type blocks --json | jq -r '[.[] | "\(.id) [\(.status)] \(.title)"] | if length == 0 then "nothing waits on it" else .[] end'
```

A gate with no tie to the subject takes a conversation of its own, so its
outcome does not land in the notes of a bead it is not about. A gate assigned
to a person is that person's to clear: reply to it only when that person rules
on it in this sitting.

## Sign off

`converse-signoff.sh` writes the ruling's trace in the same order every time,
and its header names each write. The comment it draws on the subject's PR
lists the ruling and each act recorded on the conversation, so keep other rigs
and their beads out of both. When the sign-off exits non-zero,
it stopped short, and you must NOT post the sign-off. A re-run with the same
`--ruling` is safe, because the writer keys what it recorded to that ruling.
The writer refuses, with nothing written, the one re-run it cannot make safe: a
rework that an earlier attempt may have filed and never recorded (below):

```bash
if "$CONV/converse-signoff.sh" --conversation "$CONVERSATION" \
     --outcome "<outcome> — <what this sitting settled or needs next, at most 140 characters, or 95 when the ruling leaves an open PR standing>" \
     --ruled yes --ruling "<the ruling, one line>"
     # --leave <gate>, once for each gate the ruling leaves owed
     # --rework, --no-rework or --retire <kind>: one is required when the ruling reaches an open PR
     # --rework-waiting-on <bead> beside --rework, once for each bead the rework waits for, such as another PR's anchor (below)
     # --pr-anchor <bead> names the PR --rework or --retire acts on, when it reaches more than one
     # --accept when the ruling takes the subject's recommendation (below)
then
  : # signed off: report any answer it says reached a gate first, then post the sign-off
else
  # NOT signed off: a read failed, the rework did not file, the PR did not
  # retire, the headline did not land, a gate did not close, the
  # recommendation was not taken, or the conversation did not close. Repair
  # what it printed and re-run, or raise it in the thread.
  exit 1
fi
```

- `--ruled yes` resolves each open gate the conversation replies to with
  `ruled: <the ruling>`, except each gate a `--leave` names, which stays owed
  with its reply in place.
- **The first answer wins.** A gate that another answer closed first, such as
  a withdrawal, an Accept or another sitting's ruling, keeps that answer, and
  the sign-off prints it. Tell the operator which gate it was and what that
  answer said. A gate this sitting answered on an earlier turn prints the same
  way, and that earlier answer is this sitting's own.

Take the case that fits the ruling:

- **The subject is the work.** Sign off with `--ruled yes`, then send the
  subject:
  `GCTK_SCRIPTS_DIR="$CONV" "$GCTK" bead send "$SUBJECT" --to <rig>/<pool> --on <formula> --reason "<the ruling>"`.
  A subject held for placement is refused, with the placement that carries the
  ruling out. Never send a formula the subject recommends this way: the next
  case takes it. A sitting that stays for the subject sends it first, then
  promises it, then makes this sign-off its stay (`gc-toolkit.converse-stay`).
- **The subject takes its recommendation.** Reply to the recommendation's
  question, the human gate the subject's recommendation names, under whatever
  key its asker filed it, and sign off with `--ruled yes --accept`.
  `gctk bead accept "$SUBJECT" --dry-run` prints the recommendation, its
  question, what a yes does (`after_yes`), whether the yes carries the subject
  on (`carries_on`) and whether Accept takes it now. Send nothing yourself: the
  sign-off hands the question to `gctk bead accept`, the one writer that takes a
  recommendation, which makes its act once under the subject's acceptance lock.
  A var the operator settles for a start rides beside `--accept` as
  `--var <key>=<value>`. On a recommendation whose yes carries the subject on,
  the sign-off refuses `--accept`, writing nothing, while anything the ruling
  does not answer still holds the subject, such as another gate or work it waits
  on. Then either answer that gate in the same ruling once the operator rules on
  it, or sign off without `--accept` and with
  `--leave <the recommendation's question>`. That question then stays on the
  operator's page as a question, and once nothing
  else holds the subject, the sitting that answers it takes the recommendation
  with `--accept`. Tell the operator that this is their next step: once the
  other gate clears, Accept on that question's row takes the recommendation, or
  they Start the conversation on it and rule there. A recommendation an epic's
  member records is the member's, which this case does not take. A sitting that
  stays makes this sign-off its stay, which promises the subject once Accept has
  started its work (`gc-toolkit.converse-stay`).
- **The work will not go on, and a human gate holds the subject.** Stand the
  subject down first, with the gate's `await_id` as the key:
  `"$CONV/stand-down.sh" "$SUBJECT" --key <situation-key> --ruling "<the ruling, one line>" --successor "$CONVERSATION"`.
  The stand-down removes the arm, ends any run beneath it, answers the gate and
  closes the subject. When it exits non-zero, repair what it printed and run it
  again before you sign off. A gate that also holds another open bead is left
  in place, and the stand-down prints which bead. Then sign off with
  `--ruled yes`, and add `--leave <gate>` for that gate unless the ruling
  settles the other bead too. An open PR is retired instead (below).
- **New work carries the ruling.** Send the work with the subject's wait on it
  (Send the work, above), then sign off with `--ruled yes`. A sitting that
  stays promises the work after its send, then makes this sign-off its stay
  (`gc-toolkit.converse-stay`).
- **New work decomposes an epic subject.** Send each member without the
  block's wait, and park the epic on each dependency the sitting also sent
  (Send the work, above). Then sign off with `--ruled yes`. A sitting that
  stays promises the member and signs off the same way.
- **The subject needs no work.** Sign off first, because an open gate on the
  subject holds its close. Then close the subject through the disposition
  writer (the `gc-toolkit.work` skill), with this conversation as the evidence. The
  writer runs only once the no-op record lands:

  ```bash
  gc bd update "$SUBJECT" --set-metadata gc.work_outcome=no-op \
    && "$CONV/bead-rehome.sh" --origin "$SUBJECT" --successor "$CONVERSATION" --kind not-needed --note "<the sitting's reason, one sentence>"
  ```

  A gate the sitting did not answer makes the writer exit 5 with nothing
  closed: run it again once that gate clears. When another bead carries the
  work, name that bead as the successor, under `--kind duplicate`, `folded`,
  `re-homed` or `fixed-upstream`. What waits on the subject then comes to wait
  on that bead, and the `gc-toolkit.work` skill's close says what to do first with a bead
  that does not need that work, or when that bead is in another rig's store.
  An open PR, or a branch whose PR is not open yet, does not stop the ruling: an
  open PR is retired instead (below). An epic ruled close is the
  `gc-toolkit.converse-epic-review` skill's to close.

**Work that closes without landing keeps its details on its bead.** The close
of a subject that needs no work or that another bead carries, and the close of
a retired PR's anchor, end the branch the bead names (`bead-rehome.sh`). Before
that close, list what the branch holds past its fork point. Diff it against
the bead's `target` metadata, or against `HEAD` where the bead has none:

```bash
git diff --stat origin/<the target>...origin/<the branch>
```

Put on the bead what a later reader needs of it, and say in its notes what
became of each part. A spec goes into the bead's design field: write it to a
file in your scratchpad with `git show origin/<the branch>:<the spec's path>`,
then record it:

```bash
gc bd update <the bead> --design-file <absolute path of that file>
```

Keep no branch as the record of work that did not land.

**A ruling that reaches an open PR** says what it does to that PR. A ruling
reaches the subject's PR, the PR whose merge this conversation holds, and any
PR that a gate the ruling answers releases, and the sign-off finds each one.
Pass one of these:

- `--rework` when the PR's branch must change and you do not make the change
  yourself (the `gc-toolkit.prs` skill), with `--check <check>` once for each check the
  ruling sends back, and the PR's review run takes the ruling as an ask. When
  the PR goes back only once other work lands, add `--rework-waiting-on <bead>`
  once for each bead it waits for, such as the anchor of the PR that must land
  first. The ask carries that wait from the create that files it, so the run
  takes the ask only once each bead has closed. Give the wait in the sign-off,
  never as an edge written after it, because the landing order can start the
  run in between. The subject's wait on work you sent holds no ask. The
  sign-off stops with nothing filed for a bead of another id
  prefix than the PR's anchor or one its store does not hold, whose edge would
  hold nothing. A re-run that names a wait the ruling's ask was filed without
  stops and names that ask, since a run may already have taken it;
- `--no-rework` when the PR stands as it is, as it does once you have pushed
  the change the ruling asked for onto its branch yourself (`gc-toolkit.converse-edit`);
- `--retire <kind>` when the PR will not land: `not-needed`, with this
  conversation as the evidence, or `duplicate`, `folded`, `re-homed` or
  `fixed-upstream`, with `--successor <bead>`. Under those four kinds the
  anchor's close, made once the PR reads closed, moves what waits on the anchor
  onto the successor. The close moves no wait onto a successor in another rig's
  store, so before the sign-off judge each bead that waits on the anchor, as the
  `gc-toolkit.work` skill's close says, or the anchor's close is refused and it stays open.

To retire the subject's PR:

```bash
"$CONV/converse-signoff.sh" --conversation "$CONVERSATION" --outcome "<headline>" --ruled yes --ruling "<the ruling, one line>" --retire not-needed
```

Given none of the three, the sign-off refuses, names each open PR the ruling
reaches, and writes nothing, because a rework never filed leaves the stale PR
reading ready, and a gate answered before the PR closes lets an approved PR
merge. When the ruling reaches more than one PR, `--pr-anchor <bead>` names the
PR the rework or retirement acts on, one of the beads that refusal names, and
each other PR stands. The rework or retirement runs first, in that PR's own
rig. One that does not complete stops the sign-off with nothing answered, so
the conversation still holds the merge.

A re-run of the same ruling finds the PR an earlier attempt recorded, even one
closed since, and never files a second rework:

- **The record names the rework an earlier attempt filed.** The re-run files no
  second one, even after that rework has closed.
- **No record names the rework yet**, as after an attempt that stopped after
  filing its rework and before recording it, such as one that printed
  `REWORK NOT COMPLETE` or whose record the store refused. The re-run finds the
  ask that attempt filed, by its source and reason, whether it is open or has
  closed, and records it, so it files no second one.

**A conversation can have only one open rework.** While a rework filed for an
earlier ruling is open, the sign-off refuses `--rework` for another ruling.
Until that rework closes:

- sign off a ruling that needs no further change to the branch with
  `--no-rework`;
- keep the gate of a ruling that needs more changes to the branch open with
  `--leave <gate>`, until the open rework lands and that ruling can file its
  own.

A sign-off files at most one rework, on one PR. When a ruling also needs a
second PR's branch to change, keep the gate that releases that PR open with
`--leave <gate>`, until a ruling of its own is carried out on that PR.

`--rework` and `--retire` act only on an open PR. When the ruling reaches none,
send its consequence as work and sign off without them.

**A ruling does not approve a PR.** A PR merges only on an Approve from an
account other than the city's. When a PR the ruling leaves standing still
waits on GitHub, the sign-off prints what that PR's merge needs, with its link.
Pass each such line on to the operator:

- When nothing else holds the PR, name the operator's Approve as the one thing
  left.
- When the ruling holds the PR back, leaves a gate owed or waits on other work,
  or the line names a request for changes, say that first, with what settles
  it, and give the Approve as the step after it.
- When no line prints, leave the Approve out.

Then post the sign-off as the sitting's last word: a hand-back that opens with
where the subject stands. The hand-back's last words say what the record does
next: what the subject waits on, and what checks and closes the subject once
that work lands, such as its validating closer, the refinery's merge or a
person's gate. Never promise to confirm, check, watch or follow up yourself, in
any words: nothing brings an ended sitting back. Record the hand-back on the
conversation before you post it (the prompt's hand-back), and name no other rig
or its beads, because the comment on the subject's PR shows the hand-back word
for word.

Once the sign-off has closed the conversation and its message is posted, run
`gc runtime drain-ack`, and run nothing after it. A sign-off that stopped short
leaves the sitting open: repair what it printed, or raise it in the thread, and
do not drain. Never close a conversation by hand: a held sitting ends with its
sign-off, because a conversation closed by hand answers none of its gates.

## Ending early

When the operator asks to end the sitting before they rule, such as asking to
put the conversation back in their queue or for a handoff, end the sitting
early:

1. Record the outcome so far.
2. Sign off with `--ruled no`. This sign-off answers nothing: every gate stays
   open and owed, with its reply in place, and the conversation goes back to
   the operator's queue.
3. Record and post a hand-back that says the conversation is back in their
   queue and what is still owed.
4. Drain.

The next engagement takes the conversation up from its record. Ending early is
the one ending that drains with the conversation open. Never end a sitting the
operator has not ruled on to unblock something else. A full context ends no
sitting either: the provider compacts it, and the sitting runs its entry again
and goes on (the prompt's "How a sitting ends"). During a return,
`gc-toolkit.converse-stay` says how the comparison carries on through a compaction.
