---
name: Where a bead stands and whose move it is
description: Read it when a bead on the helm board, or in an agent's report about it, reads Waiting on you, Queued or Not moving, or names what you owe on it, and you want to know what the word means, whose move it is, and what you can do.
---

# Where a bead stands and whose move it is

Each bead the city tracks stands somewhere: you owe its next move, the city
moves it, or nothing moves it as things stand. The helm board's rig page shows
this as the group each row sits in, and as the words on the row. Agents give
you the same answer when they report on a bead, such as the Product Owner's
epic snapshot or a sitting's preparation, because one rule answers for all of
them. That rule is the `standing` package in gctk, and `gctk bead stands`
prints its answer for the beads you name.

This page explains the words: each group, and each ask, which is the kind of
thing you owe when a bead is itself what waits on you.

## Scope

**Mandate.** What a person reading the board, or an agent's report about a
bead, sees of where the bead stands: each group and each ask, what it means,
whose move it is, and what you can do.

**Boundaries.** The rule that places a bead, part by part in the order the
parts are tried, is
[gctk-architecture.md](gctk-architecture.md#the-bead-stands-contract). A pull
request's own status words are
[pull-request-states.md](pull-request-states.md). How the board draws, orders
and counts its rows is the
[helm README](../services/helm/README.md#the-rig-board-get-mounthelmrigsrig).

## The groups

| The board shows | `gctk bead stands` prints | What it means | What you can do |
|---|---|---|---|
| Waiting on you | `waiting-on-you` | You owe the bead's next move. Either the bead is itself an ask, [below](#the-asks), or a question or a bead only you can clear holds it, through one of its own waits or further along them. The row reads the ask, "Waits on your answer", or "Waits on" and the beads it waits on. | Act on the ask, or on what holds the bead, which the row names. |
| Queued | `queued` | The city moves it as things stand. It is work in flight, and the row reads "In flight", or "Pull request #n" with that pull request's status. It is work a pool or an agent takes, and the row reads "Queued", or "Waits on" the work ahead of it. Or it is a conversation whose sitting waits for the work it sent, or a decision your ruling left waiting on the work it sent, and it is yours again once that work closes. | Nothing. |
| Not moving | `not-moving` | Nothing moves it as things stand. A park holds it, and the row reads "Held by a gate". Its status is one no pool takes, such as "Deferred". Or it is work nothing sends, because no pool, agent, arm or live run takes it. Such work reads "Not scheduled" when the store serves it as ready and no hold keeps it from dispatch, "Waits outside the city" when `hold:external` holds it, and "Waits for the Product Owner" when it is held for the Product Owner's placement. Any other such work reads "Waits on" the beads it waits on, or "Not ready" when it waits on none. | Decide whether it should move. You can release its park ([steering.md](steering.md#releasing-a-park)), set its status back to open, or send the work to a pool or an agent. |
| Closed | `closed` | The bead is closed. | Nothing. |

Some beads sit in no group, because they have no move of their own. A
conversation that answers a question is carried on the question's row. An epic
or a Delivery with open members moves as its members do, and one with no
members has nothing to move yet. A gate that asks no one, such as a park, holds
the beads that wait on it. A bead the board could not read reads "unread", in
no group.

## The asks

A bead that waits on you is often itself what you owe: an ask. It reads under
Waiting on you, and the board's Needs you view counts it by its kind.

| The board shows | `gctk bead stands` prints | What it means | What you can do |
|---|---|---|---|
| Question | `question` | A question the city asked you, or a decision that waits on your ruling. A decision your ruling left waiting on the work it sent is not a question again until that work closes. When a conversation answers the question, the row reads that conversation's words. | Answer it. Start the conversation from its row, or rejoin the one that answers it. |
| Conversation waits for you, or In conversation | `conversation` | An open conversation. It waits in your queue for you to take it up, or a sitting holds it with you. A conversation that answers a question reads on the question's row instead. One whose sitting waits for the work it sent is not an ask until that work closes. | Rejoin the conversation from its row. |
| Pull request, with its status | `pull-request` | The bead's pull request reads `needs-review` or `needs-attention` ([pull-request-states.md](pull-request-states.md#the-labels-on-a-pull-request)). One that needs your attention only for a question, a conversation or another ask that holds it is not an ask of its own, and neither is one that another open pull request holds, [below](#where-a-beads-words-meet-its-pull-requests). | Review it, or clear what stops it, as [pull-request-states.md](pull-request-states.md#the-labels-on-a-pull-request) says. |
| Stuck prompt, reading Needs attention | Nothing: it reads no stuck prompt, so it gives the bead's standing without one | Work whose session waits at a prompt Gas City escalated, as the prompt alert's mail names it, so the work moves again only once someone answers the prompt. The row's reasons name the prompt and the session. A prompt that holds up a pull request's review or rework makes the pull request read `needs-attention` on the board instead, with the prompt among its reasons. Once the prompt is answered or its session is gone, the board's next read gives the row as it was. | Answer the prompt in the session's terminal: `gc session attach <session>`, as the row names it. |
| Human-needed | `human-needed` | Any other bead that carries bd's `human` label, which marks a bead that needs a person, whatever it is routed, armed or assigned to. `bd human list` lists it too. | Act on it, or open a conversation about it with Discuss, in the row's Details. |
| Assigned to you | `assigned-to-you` | Any other bead only you can clear, such as a task in your queue, one assigned to `human`. | Act on it, or open a conversation about it with Discuss, in the row's Details. |
| Needs a ruling, or landed — waits for its Epic Checkpoint | `ruling` | An epic whose members have all closed, or a Delivery whose Stories have all closed. Each waits for your review of the epic. | Call the epic's review ([epics.md](epics.md#reviewing-an-epic)). Discuss, in the row's Details, opens a conversation about it. |

Work held for the Product Owner, which carries `hold:mayor`, asks nothing of
you, whatever it would ask, such as a review of its pull request. It waits for
you and the Product Owner to place it
([steering.md](steering.md#the-queue-the-po-works)).

## Where a bead's words meet its pull request's

A pull request has a status of its own, which its `status:` label and the
board show
([pull-request-states.md](pull-request-states.md#the-labels-on-a-pull-request)).
A bead whose pull request reads `needs-review`, or `needs-attention` for a
reason of its own, such as a failed check or a hold, is itself the ask,
`pull-request`, so it reads under Waiting on you, and its row shows that
status. One whose pull request reads `needs-attention` only because a
question, a conversation or another ask holds it is not an ask of its own,
since the move you owe is that ask's. It reads under Waiting on you as waiting
on it, and the board lists it beneath that ask with its number, reading
"Waits on your answer", the conversation's words, or "Waits on" and the bead
it waits on. `gctk bead stands` answers it the same way, `own-wait` or
`further-along`, naming what it waits on. Its `status:` label still reads
`needs-attention`, and its Details on the board shows that status. A bead
whose pull request reads `working` or `merging` is work in flight, so it reads
under Queued as "Pull request #n" with that status, unless a park holds it.

A bead whose pull request reads `waiting-on-pr` owes nothing itself, because
another open pull request holds it, so it is never an ask. While a person owes
the move that holds that other pull request, its own ask or one it stands
beneath, the bead reads under Waiting on you as waiting on that ask, and the
board lists it beneath that ask's need. While the city moves the other pull
request, the bead reads under Queued as "Pull request #n". Either way its row
says "waiting on #m", with a link to the pull request it waits on.

## Where the words are defined

- `services/gctk/standing` declares each group, ask and rule, and each kind of
  bead the rules tell apart, with its meaning beside it, in `rules.go`. Its
  `advance.go` declares how far the city carries a bead: `ready`, `advancing`
  or `stuck`, the words `bead-context.sh` prints, which
  [bead-store-resolution.md](bead-store-resolution.md#reading-a-beads-whole-context)
  explains.
- `gctk bead stands <bead>...` prints the answer for each bead named, and its
  help gives the output's fields.
- The board's own words for each group and each ask are in
  `services/helm/internal/rigboard/table.go`.
- The rule that places a bead, part by part in the order the parts are tried,
  is [gctk-architecture.md](gctk-architecture.md#the-bead-stands-contract).
- A pull request's status words are declared in `services/gctk/pr/prstatus`, as
  `State` and, for the `held:` labels, `Hold`.
  [pull-request-states.md](pull-request-states.md) explains them.
