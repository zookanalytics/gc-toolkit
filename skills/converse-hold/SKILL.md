---
name: converse-hold
description: Converse's hold, which records what the operator owes, gates what must wait for the answer, and posts the framing (safety-critical).
---

# Hold for the operator

Each call starts a fresh shell, so set `CONV`, `CONVERSATION` and `SUBJECT`
literally, from the entry's output, at the top of every call below.

A hold means the operator owes an answer. The conversation stays claimed, and
this session waits for the operator with its thread. Record the hold before you
post the framing: until the record lands, nothing outside this pane knows the
sitting waits, and a restart reads it as a sitting that never held. Write what
the operator owes as one sentence of at most 130 characters. The headline reads
`holding — <your sentence>`, and the headline's writer refuses a longer
sentence, so what does not fit goes in the notes.

## 1. Record the hold

The conversation's `holding:` line is the record the entry reads after a
restart, so post no framing until the block below has written that line:

```bash
NEED="<the one decision or input needed, at most 130 characters>"
gc bd update "$CONVERSATION" --if-assignee "$GC_ALIAS" --if-status in_progress --append-notes "holding: $NEED" \
  && echo "the hold is recorded"
```

No closing line means the write did not land, so nothing is held. Do NOT post
the framing, and say in the thread what stopped the write rather than
describing the subject as held. It exits 13 when its guard found the
conversation no longer in progress under this sitting, as when the operator
ended it meanwhile.

## 2. Gate what must wait

The gates the conversation replies to stay open and owed until the sign-off
answers them. Nothing is written to them now.

**On an open PR, the merge waits for this conversation.** When the subject is
an open PR's anchor, it depends on this conversation through a `blocks` edge,
which bd lets go once the conversation closes by any route. `gc-helm.sh open`
adds the edge when it files the conversation, and engage adds it before it
starts a sitting, so the hold needs no write of yours. Engage starts no
sitting whose edge the store refused. The edge holds only the subject, so
reviews and reworks go on. When the subject's PR opens while the conversation
is open, a stay for that PR holds its merge (`gc-toolkit.converse-stay`). Without one,
the subject has no edge until engage starts another sitting on the
conversation, and until then the PR merges only once it is approved, as every
PR does.

**A sitting that is helping the PR land lifts the hold**, and so does a sitting
whose conversation has nothing to do with whether the PR should land, because
there the hold works against the operator. Remove the edge and record why, in
one plain sentence that names no other rig, because the PR's visit comment
lists it. Say in the framing that the merge no longer waits:

```bash
WHY="<why the PR's merge need not wait for this conversation, one plain sentence>"
gc bd dep remove "$SUBJECT" "$CONVERSATION" \
  && gc bd comment "$CONVERSATION" "Lifted the hold on the PR's merge: $WHY" \
  && echo "the merge of $SUBJECT no longer waits for this conversation"
```

The lift lasts for this sitting, and engage adds the edge again for the next
sitting. A hold the operator wants to outlast the conversation is a gate of its
own on the anchor (the `gc-toolkit.prs` skill, holding its merge).

**A PR a return holds waits for the operator's settlement.** When a stay's
work is back, the city has already held its PR's merge for the return
(`gc-toolkit.converse-stay`). Lift that hold only on the operator's ruling that settles the
returned work, never because the return found nothing left to ask. A sign-off
that ends the conversation releases it with the close.

**On any other subject, gate only what must wait for the answer**, and only
when no gate the conversation replies to holds it already. Such a bead is a
pre-open anchor whose PR must not open before the operator rules, or the one
member of an epic whose work waits. Without that need, file nothing. A gate
someone else filed asks another question, and its answer releases the bead
whether or not your question is settled, so that gate never stands in for
yours. The block's key names this conversation, so a resumed hold finds the
gate it filed, and the conversation replies to that gate:

```bash
GATE=$("$CONV/human-gate.sh" --subject <the bead that must wait> --key "conversation.$CONVERSATION" --message "$NEED
<what the operator owes, and what waits on it>") \
  && gc bd dep add "$CONVERSATION" "$GATE" --type replies-to \
  && echo "gate $GATE holds what waits, and the conversation replies to it"
```

A gate on a bead with open children pauses every part not yet started, so when
only one member waits, gate that member. No closing line means the wait did
not land: do NOT post the framing.

## 3. Write the headline

The subject's headline says what the operator owes. The writer leaves the
subject's waits, route and lifecycle state as they are:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" bead takeaway "$SUBJECT" "holding — $NEED" --by converse
```

When the writer refuses, the board cannot show the hold: do NOT post the
framing, fix what the writer names, and run it again. Never park a live
conversation: the writer's `--release` belongs only to a ruling that stops the
work and keeps the bead (the `gc-toolkit.work` skill).

## 4. Post the framing

A sitting records no recommendation, on its own gate or any other: the
operator answers in this conversation, and the sign-off carries out the
ruling. A recommendation another agent recorded on the subject is one the
operator can take here, and the sign-off's `--accept` takes it when they rule
to, as `gc-toolkit.converse-settle` says.

When you judge that a recommendation the subject carries is no longer the
right course, say so in the framing. The operator's ruling answers the
recommendation's question like any gate they rule on, and an answer that is not
Accept's ends the recommendation, which Accept then refuses. Never edit a
recommendation, because Accept starts whatever formula the subject's record
names.

**On an open PR, say where each of its open review points lands.** Before you
recommend a ruling on an open PR, list each point its reviews raised that is
still open: a review comment of the operator's that the branch has not
answered, and a finding of the city's review that its round put to a person or
deferred to a later fix. The PR's conversation holds both, with the city's
review comment saying how its round ruled each finding. Read it with
`"$CONV/converse-pr-conversation.sh" "$SUBJECT"`, unless you read it while you
prepared. The Pull request section of the subject's full read, which you ran
while you prepared, names each thing that still holds the PR on a line of its
own, such as a question a person owes or a review thread that waits on the
city's answer. Run it again, because the PR may have moved since:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" bead read "$SUBJECT" --full
```

The recommendation says where each point lands. A point lands on the PR's
branch, before approval, when the operator's review asked for it, when the PR's
change caused it, or when the PR's stated purpose covers it. Sharing a file, a
screen or a record entry with the PR does not make a point the PR's. A
follow-up carries only a point outside that scope, or one the operator rules
separable.

**A course that changes how the city works says why it works that way now.**
When your recommendation changes a rule's text, a mechanism or whom code hands
something to, the framing says what the rule or the mechanism was made for and
how often the failure it answers happened, and each cost the drafted work
turned up. On an open PR it says how the course stands with the PR's review
findings and the rulings on its overlapping PRs. Where the framing calls an
idea untried or new here, it says what the store search found. Where a read
turned up nothing, the framing says so. These are the reads
`gc-toolkit.converse-prep` makes before such a recommendation forms, so a
framing that lacks one makes that read before it posts.

Post the framing as a hand-back whose decision leads with your recommendation,
and record it on the conversation first (the prompt's hand-back). When the
recommendation sends work, the decision says what the work does, with the
formula it goes on as a reference beside those words, chosen as the `gc-toolkit.work`
skill says. The decision also says whether you recommend
that the sitting end at its hand-off or stay for the work's return, and why
(the prompt's End or stay). It names the one piece of work a stay would be
for, and says when the stay would come back, in the operator's terms, that it
comes back to discuss the result whatever it finds, and that other work the
ruling sends brings no return of its own. The city has finished with a PR
when only the operator's part is left on it, as `gc-toolkit.converse-stay`'s When a stay
comes back defines.

| The stay is for | It comes back |
|---|---|
| New work that opens its own PR | Once the city has finished with that PR. Work that closes first brings the sitting back at its close. |
| A rework of the PR under discussion | Once the city has finished with the PR again. |
| The conversation's own subject | Once the city has finished with the subject's PR. A subject that closes first brings the sitting back at its close. |
| Work that opens no PR of its own | Once the work closes. |

Then offer the close-out as the last line, the only thing below the hand-back.
The close-out is the switch that ends the sitting, put where the operator
already reads. Offering it is not a request to use it, and it does not stand in
for the decision above it, so its reason names only the sitting's topic and
that it closed without a ruling, and every course stays in the decision:

```
! <the resolved gc-helm.sh path> dismiss --reason "<the sitting's topic>: closed without a ruling"
```

Write the resolved path, not the variable, because the leading `!` runs the
rest of the line in the operator's own prompt. `dismiss` infers this sitting's
conversation and closes it with a reason that answers no gate: every gate the
conversation replies to stays open and owed, and an open PR's merge the
conversation held is free once the close lands.

Then wait for the operator. When they reply, carry out what they rule: a turn
that leaves the conversation open (`gc-toolkit.converse-continue`), or the end
(`gc-toolkit.converse-settle`), whose sign-off becomes a stay when they agreed to one
(`gc-toolkit.converse-stay`).
