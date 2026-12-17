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
the hand-back, keep the conversation open, and go on (`converse-continue`).
That skill answers at once a gate the operator has ruled on. A settled sitting
signs off here rather than waiting for a dismiss. A sitting that stays runs
everything below up to the sign-off, then signs off through `converse-stay` in
place of the close.

Whether a sitting that sends work ends here or stays is the operator's choice.
Put it to them with your recommendation, and say when a stay would come back,
in their terms (the prompt's End or stay). A stay comes back for one piece of
work, to discuss the result with the operator whatever it finds. The city has
finished with a PR when only the operator's part is left on it, as
`converse-stay`'s When a stay comes back defines.

| The stay is for | It comes back |
|---|---|
| New work that opens its own PR | Once the city has finished with that PR. Work that closes first brings the sitting back at its close. |
| A rework of the PR under discussion | Once the city has finished with the PR again. |
| The conversation's own subject | Once the city has finished with the subject's PR. A subject that closes first brings the sitting back at its close. |
| Work that opens no PR of its own | Once the work closes. |

In the city's own store a stay comes back only once its work closes. For new
work that opens its own PR, that is after the merge, so recommend ending at the
hand-off there. `converse-stay` gives the read that tells the stores apart.

## Record

Record what the operator decided in the subject's notes, as a decision: what
was decided, why, the question or recommendation it answered, the conversation
it was made in, and what it changes. When they accepted a recommendation, what
was decided is the recommendation as it was put to them. The `records` skill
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
`converse-epic-review` skill's writes record it, each field in its own key.
The record goes on the subject alone. A gate the sitting answers can block a
bead that is not the subject, and that bead reads the answer in the gate's
resolve reason.

## Send the work

When the ruling needs work, file the work and send it before the sign-off, then
name it in the sign-off's `--waiting-on`, with a `--close-brief` when the
sign-off arms the subject's validating closer (Sign off, below). The `work`
skill says which bead carries the work and how to choose its formula. Write
what was agreed into the order as a list of items. Each item is a thing the
result either covers or does not.

Record a ruling that changes what the work on a bead should do as a note on
that bead, with `--notify` (the `records` skill). Add the flag whether or not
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

Write the order in your own voice: what needs doing, why, and what done looks
like, with each point the operator raised carried into it. Quote their words
where their words carry the point, and never write your reading as their
ruling.

The order is the description of a task you file, in this rig's store or
another's, or the brief of a rework the sign-off files (below). In the block
below, the description goes through a quoted heredoc, so what it quotes stays
as written, and the sling runs only once the create has returned the bead's id.
The comment then records the dispatch as one of the visit's actions, which the
comment on the subject's PR lists:

```bash
DESC=$(cat <<'BLOCK'
<what needs doing, why, and what done looks like, with each point the operator raised>
BLOCK
) \
  && WORK=$(gc bd create "<title>" -t task -d "$DESC" --json | jq -er '.id') \
  && gc sling <rig>/<pool> "$WORK" --on <formula> \
  && gc bd comment "$CONVERSATION" "Sent work: <what it will do, in plain words>"
```

Record any other act on the subject's universe the same way once the act
lands, in one plain sentence that names no other rig or its beads.

When the sitting stays for work it sends itself, promise that work right after
its send, before the sign-off (`converse-stay`, Stay). The stay comes back for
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
  and it gets no `--waiting-on`, because bd refuses a `blocks` edge from a
  parent to its own descendant. A sitting that stays for it promises it. In
  the city's own store, where no promise is made, it names the member in the
  stay's `--waiting-on`, where it is the conversation's wait alone
  (`converse-stay`).
- **Another rig's pool**: run the create as `gc bd --rig <rig> create`.
- **An epic the ruling files**: create it with the `work` skill's epic create,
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
PR's anchor, the bead that carries its `merge_result`. A scaffold is such an
order already, because the operator ruled each of its lines
(`converse-iterate-document`):

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
NOW=$(date -u +%Y-%m-%dT%H:%M:%SZ) \
  && BRIEF="## Rework brief ($NOW)
$(cat <<'BLOCK'
<what needs doing, why, and what done looks like, with each point the operator raised>
BLOCK
)" \
  && "$GCTK" bead note --notify <anchor> "$BRIEF" \
  && echo "the brief is written, headed ## Rework brief ($NOW)"
```

No closing line means the store refused the brief: send no rework. Otherwise
the ruling line names the brief, as `converse-iterate-document`'s line names
its scaffold:
`--ruling "Rework PR #<number> to the brief in the notes of <anchor>, the block headed ## Rework brief (<the time the write printed>)"`.

**A follow-up that cannot start until another bead lands is armed** (the
`waits` skill). Never send it now, and never leave it for someone to send
later. The follow-up waits on the blocker, and the arm sends it once the
blocker closes. A `dep add` onto a bead in another store exits 0 and holds
nothing, so the block writes the edge only when both ids carry one prefix, the
text before the first `-`, and runs the arm only once the edge's write exits 0.
Each call names the follow-up's rig:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
[ "$(echo <follow-up> | cut -d- -f1)" = "$(echo <blocker> | cut -d- -f1)" ] \
  && gc bd --rig <rig> dep add <follow-up> <blocker> --type=blocks \
  && "$GCTK" bead arm <follow-up> --target <rig>/<pool> --reason "waits for <blocker>"
```

When the blocker is in another store, make the follow-up wait on a human gate
in the follow-up's own store that names the blocker, and arm the follow-up on
that gate. The operator clears the gate once the blocker lands. The message's
first line is the gate's title, cut at 140 characters:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$CONV/human-gate.sh" --subject <follow-up> --key waits-for-<blocker> --message "Clear once <what the blocker delivers> lands, so <what the follow-up does> can start
<follow-up> waits for <blocker> in <its rig>. Clear this gate once <blocker> closes." \
  && "$GCTK" bead arm <follow-up> --target <rig>/<pool> --reason "waits for <blocker>, through its human gate"
```

## Answer the gates

The sitting answers only the gates its conversation replies to: the gate engage
was pointed at, a gate its hold filed, and any other human gate the operator
rules on within the subject's universe. To answer a gate the conversation does
not reply to yet, add the reply, then name each bead the answer releases, so
that an answer releasing more than the subject is given knowingly:

```bash
gc bd dep add "$CONVERSATION" <gate> --type replies-to \
  && gc bd dep list <gate> --direction=up --type blocks --json | jq -r '.[] | "\(.id) [\(.status)] \(.title)"'
```

A gate with no tie to the subject takes a conversation of its own, so its
outcome does not land in the notes of a bead it is not about. A gate assigned
to a person is that person's to clear: reply to it only when that person rules
on it in this sitting.

## Settle the subject's dispatch path

Before any answer to a gate on the subject, at the sign-off or on a turn's
`--answer`, settle the subject's arm and route. The hold kept both, so once the
gate is answered and nothing else holds the subject, an arm sends the subject,
and a pool route has that pool claim it. Read them:

```bash
ROW=$(gc bd show "$SUBJECT" --json) \
  && printf '%s\n' "$ROW" | jq -er --arg s "$SUBJECT" 'if type == "array" and length == 1 and .[0].id == $s then (.[0].metadata // {}) | "arm: \(.["gc.dispatch_when_ready"] // "none") \(.["gc.dispatch_when_ready_args"] // "") route: \(.["gc.routed_to"] // "none")" else error("unread") end'
```

Then take the case that fits the ruling:

- **The ruling sends the subject where its arm or route already sends it, by
  the same method**, as a ruling that takes a recommendation with no formula
  does. Keep the arm and the route, and send nothing yourself: once the gate
  is answered, the arm or the route sends the subject.
- **Any other ruling**, including one that takes a recommendation with a
  formula. Withdraw the arm and the route before the answer. The block below
  disarms the subject and clears a pool route. The disarm runs whatever the
  read shows: it exits 0 once no arm remains, so an arm written after the read
  is removed too. The block prints its `carries no arm and no pool route` line
  only once each write has exited 0. Without that line, answer nothing:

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
     --ruled yes --ruling "<the ruling, one line>" --no-wait
     # --leave <gate>, once for each gate the ruling leaves owed
     # --waiting-on <bead> [--waiting-on <bead> ...] in place of --no-wait
     # --close-brief "<what that work's landing settles here, and what to check once it has>" beside a --waiting-on on work, unless the sign-off arms no closer for the subject (below)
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
- What the subject waits on is yours to state:
  - a `--waiting-on` for each bead this sitting routed work into, with a
    `--close-brief` beside work when the sign-off arms a closer (below), or
    for the gate still holding the subject;
  - `--no-wait` when nothing waits;
  - neither flag when the subject is parked for a person.

  The brief is the claim the subject's validating closer tests once the work
  lands: what the landing settles on the subject, and what to check. The
  sign-off arms that closer only when nothing else sends the subject on once
  its wait clears. It arms none for an epic, whose members carry it, for the
  anchor of a PR (the subject carries a `merge_result`), which the refinery
  closes on its merge, and for a subject that is assigned, at a status other
  than open, or still routed or armed for another dispatch. The subject's row
  shows which (`gc bd show "$SUBJECT"`). There, leave the brief out: the
  sign-off refuses it with nothing written, and says why it arms no closer. A
  subject in the city's own store has no pool to run its closer, so the
  sign-off refuses a wait on work for that subject: wait on a human gate that
  names the work instead (the `waits` skill). A wait the store refuses stops
  the sign-off before any gate is answered, and the message gives the command
  that wires the wait: run it, or leave that wait out when the store refuses
  it again, then run the sign-off again.
- **The first answer wins.** A gate that another answer closed first, such as
  a withdrawal, an Accept or another sitting's ruling, keeps that answer, and
  the sign-off prints it. Tell the operator which gate it was and what that
  answer said. A gate this sitting answered on an earlier turn prints the same
  way, and that earlier answer is this sitting's own.

Take the case that fits the ruling:

- **The subject is the work.** Sign off with `--ruled yes --no-wait`, then send
  the subject: `gc sling <rig>/<pool> "$SUBJECT" --on <formula>`. Never send a
  formula the subject recommends this way: the next case takes it. A sitting
  that stays for the subject sends it first, then promises it, then makes this
  sign-off its stay (`converse-stay`).
- **The subject takes its recommendation.** Reply to the recommendation's
  question, the human gate the subject's recommendation names, under whatever
  key its asker filed it, and sign off with `--ruled yes --no-wait --accept`.
  `gctk bead accept "$SUBJECT" --dry-run` prints the recommendation, its
  question and whether Accept takes it now. Send nothing yourself: the
  sign-off hands the question to `gctk bead accept`, the one writer that
  starts a recommendation, which starts its formula once under the subject's
  acceptance lock. A recommendation that names no formula is the operator's
  yes alone, and the work its question held goes on by its own wait. A var the
  operator settles rides beside `--accept` as `--var <key>=<value>`. On a
  recommendation that names a formula, the sign-off refuses `--accept`,
  writing nothing, while anything the ruling does not answer still holds the
  subject, such as another gate or work it waits on, and when the ruling
  itself leaves the subject waiting on work. Then either answer that gate in
  the same ruling once the operator rules on it, or sign off without
  `--accept` and with `--leave <the recommendation's question>`. That question
  then stays on the operator's page as a question, and once nothing else holds
  the subject, the sitting that answers it takes the recommendation with
  `--accept`. Tell the operator that this is their next step: once the other
  gate clears, Accept on that question's row takes the recommendation, or they
  Start the conversation on it and rule there. A recommendation an epic's
  member records is the member's, which this case does not take. A sitting
  that stays makes this sign-off its stay, which promises the subject once
  Accept has started its work (`converse-stay`).
- **The work will not go on, and a human gate holds the subject.** Stand the
  subject down first, with the gate's `await_id` as the key:
  `"$CONV/stand-down.sh" "$SUBJECT" --key <situation-key> --ruling "<the ruling, one line>" --successor "$CONVERSATION"`.
  The stand-down removes the arm, ends any run beneath it, answers the gate and
  closes the subject. When it exits non-zero, repair what it printed and run it
  again before you sign off. A gate that also holds another open bead is left
  in place, and the stand-down prints which bead. Then sign off with
  `--ruled yes --no-wait`, and add `--leave <gate>` for that gate unless the
  ruling settles the other bead too. An open PR is retired instead (below).
- **New work carries the ruling.** Send the work (Send the work, above), then
  sign off with `--ruled yes --waiting-on <the work> --close-brief "<…>"`,
  without the brief for a subject the sign-off arms no closer for (above). A
  sitting that stays promises the work after its send, then makes this
  sign-off its stay (`converse-stay`).
- **New work decomposes an epic subject.** Sign off with
  `--ruled yes --no-wait`, or with a `--waiting-on` for only the dependencies
  the sitting also sent. An epic takes no `--close-brief`, because its members
  carry the brief. A sitting that stays promises the member and signs off the
  same way. In the city's own store, it names the member in the stay's
  `--waiting-on`, in place of `--no-wait`: the sign-off makes it the
  conversation's wait alone, and the epic's headline waits only on the
  dependencies the sitting also sent, or on nothing (`converse-stay`).
- **The subject needs no work.** Sign off first, because an open gate on the
  subject holds its close. Then close the subject through the disposition
  writer (the `work` skill), with this conversation as the evidence. The
  writer runs only once the no-op record lands:

  ```bash
  gc bd update "$SUBJECT" --set-metadata gc.work_outcome=no-op \
    && "$CONV/bead-rehome.sh" --origin "$SUBJECT" --successor "$CONVERSATION" --kind not-needed --note "<the sitting's reason, one sentence>"
  ```

  A gate the sitting did not answer makes the writer exit 5 with nothing
  closed: run it again once that gate clears. When another bead carries the
  work, name that bead as the successor, under `--kind duplicate`, `folded`,
  `re-homed` or `fixed-upstream`. What waits on the subject then comes to wait
  on that bead, and the `work` skill's close says what to do first with a bead
  that does not need that work, or when that bead is in another rig's store.
  An open PR, or a branch whose PR is not open yet, does not stop the ruling: an
  open PR is retired instead (below). An epic ruled close is the
  `converse-epic-review` skill's to close.

**A ruling that reaches an open PR** (`merge_result` `pull_request_pending` or
`pull_request_head_changed`) says what it does to that
PR. A ruling reaches the subject's PR, the PR whose merge this conversation
holds, and any PR that a gate the ruling answers releases. Pass one of these:

- `--rework` when the PR's branch must change and you do not make the change
  yourself (the `prs` skill), with `--check <check>` once for each check the
  ruling sends back, and the PR's review run takes the ruling as an ask. When
  the PR goes back only once other work lands, add `--rework-waiting-on <bead>`
  once for each bead it waits for, such as the anchor of the PR that must land
  first. The ask carries that wait from the create that files it, so the run
  takes the ask only once each bead has closed. Give the wait in the sign-off,
  never as an edge written after it, because the landing order can start the
  run in between. The sign-off's `--waiting-on` is the subject's wait, which
  holds no ask. The sign-off stops with nothing filed for a bead of another id
  prefix than the PR's anchor or one its store does not hold, whose edge would
  hold nothing. A re-run that names a wait the ruling's ask was filed without
  stops and names that ask, since a run may already have taken it;
- `--no-rework` when the PR stands as it is, as it does once you have pushed
  the change the ruling asked for onto its branch yourself (`converse-edit`);
- `--retire <kind>` when the PR will not land: `not-needed`, with this
  conversation as the evidence, or `duplicate`, `folded`, `re-homed` or
  `fixed-upstream`, with `--successor <bead>`. Under those four kinds the
  anchor's close, made once the PR reads closed, moves what waits on the anchor
  onto the successor. A successor in another rig's store holds no wait from this
  one, so before the sign-off judge each bead that waits on the anchor, as the
  `work` skill's close says, or the anchor's close is refused and it stays open.

To retire the subject's PR:

```bash
"$CONV/converse-signoff.sh" --conversation "$CONVERSATION" --outcome "<headline>" --ruled yes --ruling "<the ruling, one line>" --no-wait --retire not-needed
```

Given none of the three, the sign-off refuses and writes nothing, because a
rework never filed leaves the stale PR reading ready, and a gate answered
before the PR closes lets an approved PR merge. When the ruling reaches more
than one PR, `--pr-anchor <bead>` names the PR the rework or retirement acts
on, and each other PR stands. The rework or retirement runs first, in that
PR's own rig. One that does not complete stops the sign-off with nothing
answered, so the conversation still holds the merge.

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
`converse-stay` says how the comparison carries on through a compaction.
