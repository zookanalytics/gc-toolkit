---
name: waits
description: Use when something must not go yet because it has to wait for other work to land, or for a person to decide or act, such as making a bead wait on another (blocked by, depends on), a bead that is done or moot once that work lands and is checked then instead of coming back to triage, asking a person for an answer, an approval, an action or a conversation (filing a human gate and wiring the bead that waits to it, a blocker only a person can clear, its resolution), arming a deferred dispatch so work starts once its wait clears, or removing an edge or disarming. To send work that is free to go, use work; to hold a pull request's merge, use prs.
compatibility: Requires Gas City (gc CLI, $GC_* env, beads).
---

# Waits: when work can go

Use this skill when work must not go yet: it waits for other work to land, or
for a person to answer or act. Make every wait with these commands. A note, a
label of your own or a stamp such as `triage.hold` holds nothing, so never
record a wait that way.

Each command's `--help` carries its flags. The gctk commands run the gctk the
city builds, as each example's first lines name it. The scripts are the
gc-toolkit pack's own. `gc <binding> scripts-dir` prints their directory in the
pack as gc loaded it, so each example calls the pack's copy inside the command
itself, and runs in a fresh shell. `gctk bead wait` and `gctk bead park` take
that directory as `GCTK_SCRIPTS_DIR`, and each of their examples passes it.
Keep it in a call you write yourself. `<binding>` is the name the city imports
the pack under, which gc puts in front of this skill's name: `gc-toolkit` in
`gc-toolkit.waits`. `gc skill list` prints it in this skill's FROM column.

## Make a bead wait on other work

When a bead should not go until another bead lands, name the bead, the bead it
waits on, and what should happen to it once that one lands:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
GCTK_SCRIPTS_DIR="$(gc <binding> scripts-dir)" "$GCTK" bead wait <bead> --for <the bead it waits on> --then start --on <formula> --reason "<why it waits>"
```

`--then` says what happens once that bead lands:

- **`start`**: the bead starts by itself, on its rig's polecat pool or the pool
  `--route <rig>/<pool>` names, and on the formula `--on <formula>` names, which
  the `choose-formula` skill chooses. The work skill's intake rule ("Send it now
  only when it is one of these", in File new work) decides whether a bead may
  start by itself. The command applies that rule. When the operator routed this
  work in a sitting, add `--operator-routed`. The command refuses a bead the
  rule leaves for the operator, and prints the `placement` call to run for it
  instead.
- **`placement`**: the bead joins the operator's placement queue as well. The
  command refuses work the rule lets start by itself, such as an epic's member.
  Use `start` for such work. A bead held for placement starts once both of
  these hold:
  - the operator has placed it;
  - the bead it waits on has landed.
- **`close`**: the bead's whole job ends once that bead lands. It takes
  `--brief` in place of `--reason` (the next section).
- **`hand-off`**: the bead goes to the named agent `--to <qualified-name>`
  names once that bead lands, in the form the agent takes work, and the agent
  is nudged then, so it is handed nothing it cannot act on yet (the work
  skill, "Send a bead to a pool or a named agent"). It is the agent's own
  work, so the intake rule does not apply.

The command prints one line saying what it set up, then what holds the bead now
and what the city's dispatch would do with it, as the city's own readers
answer. A bead already sent to a pool, claimed or owning a PR keeps that
course: the command writes the wait alone, and its line says why. When the run
it was sent on would not wait, such as a design convoy's (`mol-design-convoy`)
or a report's (`mol-polecat-report`), the command refuses, and its refusal
prints both ways on: the stop and the command to run again, or the work filed
again as a new bead that waits. When the command cannot do what you asked, it
says why, and writes nothing. After a failure, fix what it names and run it
again: it finishes what the first run started, and changes nothing once the
wait is in place.

- **The bead it waits on is in another rig.** The same command makes the wait,
  and nobody is asked anything: the bead goes on by itself once that bead
  closes, as it does on a bead in its own rig. The printed line says how it
  waits.
- **Never make work wait on its own member or its parent.** The command
  refuses a wait between a parent and its member. File work a bead depends on
  beside the bead, never under it (the work skill).
- **An epic's work waits by a park.** The command refuses an epic. It prints
  the park that holds each of its members that has not started until the
  other bead lands:
  `GCTK_SCRIPTS_DIR="$(gc <binding> scripts-dir)" "$GCTK" bead park <epic> --waiting-on <the bead it waits on>`.
- **A bead whose recommendation's yes carries it on**, such as a start, takes
  no `--then start` and no `--then close`: Accept makes the bead's next step
  once the operator says yes, and refuses that yes beside either.
  `gctk bead accept <bead> --dry-run` prints the bead's recommendation and its
  `carries_on`.
- **A pull request waits too.** When a PR must not merge until other work
  lands, make its anchor wait with the same command and `--then start`: a
  review running on it goes on, and the PR merges once that work lands. Its
  status and assignee stay as its PR's record keeps them, and nothing checks,
  once that work lands, whether it made the PR unnecessary. When a follow-up
  needs the PR on main, make the follow-up wait on the anchor, never the anchor
  on the follow-up.
- **Work that has started goes on.** The same command makes it wait. The wait
  holds what is left of it: its PR does not merge and it does not close until
  the other bead lands. To stop that work until then instead, stop it
  first (the work skill, "Stop or redirect work already sent"), then run the
  command.
- **What a bead waits on now** is what `"$GCTK" bead holds <bead>` prints, which
  names each wait that still holds it, a parent's among them. Read that, not
  the bead's own rows.

## Have a bead checked and closed once other work lands

When a bead's whole job ends once another bead lands, so that nothing should be
left to do on it then, have it checked and closed at that point:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
GCTK_SCRIPTS_DIR="$(gc <binding> scripts-dir)" "$GCTK" bead wait <bead> --for <the bead whose landing ends its job> --then close --brief "<what that landing fixes here, and what to check once it has>"
```

Once that bead lands, a validating closer checks your brief against what
landed. When the landing did the job, the closer closes the bead. When it did
not, the closer puts the bead to a person. Write the brief for that check: what
the landing should fix here, and how to tell that it did.

A bead held for the operator's placement leaves their queue. A bead already
sent to a pool, one whose work has begun and one that owns a PR keep their
course: the command writes the wait alone, with no closer, and its line says
why.

- A first reaction makes this wait with its close exit's `--waiting-on <bead>`,
  in place of this command.
- A converse sign-off makes it with `--waiting-on <work> --close-brief "<…>"`
  (the converse-settle step), in place of this command.

## Wait on a person

When a person owes an answer, an approval or an action before a bead goes, file
a human gate on the bead. The bead goes nowhere until a person clears the gate.
The operator sees the gate on the bead's row of the board and answers it there
or in a sitting.

Use the helper in either of these cases:

- One open gate per bead and situation matters, however often you meet the
  situation.
- A recurring detector keeps a quiet period after a `moot` or `benign` answer.

`"$(gc <binding> scripts-dir)/human-gate.sh" --subject <bead> --key <situation-key> --message "<what is owed>"`.
The message's first line is the gate's title, and the whole message its
description. `--quiet-window <seconds>` keeps that period, and only a call site
that finds one lasting condition again on every pass declares it. When the
situation clears by itself, the same call with `--retract` resolves your own
gate as moot. A one-off wait needs no helper, and the native call files the same
gate:
`gc bd gate create --type=human --blocks <bead> --await-id <situation-key> --title "<what is owed, at most 140 characters>" --reason "<the detail>"`.

- **What it blocks is your choice.** A gate on a bead with open children
  pauses every part of it that has not started, and a child added later
  waits too. When only one member waits, file the gate on that member.
- **Work whose PR has not opened.** A gate on it holds the PR's opening as
  well as its merge. A check of the open PR is never such a gate. An action
  only its merge waits for is never such a gate either. The prs skill's "Hold
  its merge" says where each goes.
- **An action only a named person can perform**, when work waits on it, is
  such a gate assigned to that person after the create:
  `gc bd update <gate> --assignee <person>`. It is theirs to perform and
  clear. Work a person owes that nothing waits on is an ordinary bead
  assigned to them.
- **A situation with no bead of its own** is a patrol finding
  (`"$(gc <binding> scripts-dir)/patrol-finding.sh"`), because a wisp or a
  session cannot wait and the helper refuses one. A first reaction puts the
  finding to a person as a human gate when it needs one.
- **Work you decline on a ruling** waits on the gate and is sent again once
  the gate is cleared:
  `"$(gc <binding> scripts-dir)/await-ruling.sh" <work-bead> --key <situation-key> --formula <formula>`
  makes the work wait on the gate and start again once it clears. Clearing the
  gate is the ruling to proceed. A ruling not to proceed is a stand-down
  (below).
- **Work that should start by itself once the gate clears** takes the gate as
  what it waits on: `gctk bead wait <bead> --for <gate> --then start`, as in
  Make a bead wait on other work.

Write what is owed to the template in `approval.md`, beside this file: an
approval when one course stands out, and a choice when none does. A choice is
for a conversation: once the gate is filed,
`"$(gc <binding> scripts-dir)/gc-helm.sh" open <gate>` opens one on it, whose
answer resolves the gate. In a sitting, the hold step files the gate a wait for
the operator's answer needs.

When one course stands out and the operator's yes settles the question, record
it on the bead the gate holds once the gate is filed, so the board offers
Accept beside the question. The sentence is the approval's Accept line, and
`--act` names the act the course takes, with that act's own flags:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
GCTK_SCRIPTS_DIR="$(gc <binding> scripts-dir)" "$GCTK" bead recommend <bead> --gate <gate> --sentence "<what a yes does>" --act <act> [<its flags>]
```

`"$GCTK" bead recommend --help` prints the acts as a table: each act's flags,
when to record it and what a yes to it does. Choose a start's formula with the
`choose-formula` skill. A course that closes the bead the gate holds, such as
closing it as a duplicate of another, records `--act close`. Record it after
every other write to the bead, since the board's Accept refuses a close once
the bead has changed. Record none when the course stops work instead, such as
standing it down or retiring a PR: no act carries it, and a yes that only
answers would free what the gate holds. Record none when no one course stands
out either. A record the command refuses says why, and the question stays a
conversation.

## Ask the operator for a conversation

When a bead needs a conversation with the operator, open one:
`"$(gc <binding> scripts-dir)/gc-helm.sh" open <bead> --reason "<what this conversation is about>" --body "<the ask the sitting reads>"`.
The conversation waits in the operator's queue until they take it up in a
sitting.

When a conversation already waits for the bead, `open` adds your concern to it
and opens no second one. Calling `open` again with the same concern adds
nothing.

A conversation on an open PR holds the PR's merge until the conversation
closes. Other work that must wait for what the operator decides needs a human
gate of its own (above).

## Release a wait

- **Work waiting on work** needs nothing: the wait ends when the bead it waits
  on closes. To drop a wait that no longer applies,
  `gc bd dep remove <waiting-bead> <blocker>`, with the blocker as
  `"$GCTK" bead holds <waiting-bead>` names it.
- **A bead checked once other work lands** needs nothing: the closer checks it
  once that work closes. To keep it as work instead, stop it from starting by
  itself (below), then drop its wait: `gc bd dep remove <bead> <blocker>`, with
  the blocker as `"$GCTK" bead holds <bead>` names it.
- **A wait a person owed** is released by the answer:
  `gc bd gate resolve <gate> --reason "ruled: <the answer>"`. The reason opens
  with `ruled:` when the person decided, approved or acted, `moot:` when the
  premise no longer holds, and `benign:` when it holds but needs nobody. In a
  sitting, the sign-off's `--ruled yes` resolves the gates its conversation
  replies to (the converse-settle step), and its `--answer` resolves the gates
  a ruling settles on a turn that does not sign off (the converse-continue
  step).
- **A wait a person owed, when they rule the work will not go on:**
  `"$(gc <binding> scripts-dir)/stand-down.sh" <bead> --key <situation-key> --ruling "<the ruling, one sentence>"`,
  with the gate's `await_id` as the key. It stops the work from starting,
  ends any run on the bead, answers the gate with the ruling and closes the
  bead. A gate assigned to the person who owes its action (above) needs nothing
  from you first: the stand-down takes it back from them, because the ruling
  answers what it asked. Never answer the gate first and close the bead
  afterwards: work behind the gate starts as soon as it clears, and an open
  gate keeps the bead from closing. A gate that also holds another open bead
  takes no answer here, so pass
  `--successor <the bead that records the ruling>`: this bead leaves the gate, and
  the gate goes on asking about the other one. Never remove that wait yourself
  first, because work off its gate starts too. It refuses an open PR (retire
  it, the prs skill) and a bead anything else holds, writing nothing but the
  take-back of an assigned gate.
- **Work that should no longer start by itself** is stopped by one command,
  which exits 0 once it will not:
```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" bead disarm <bead> --reason "<why>"
```
- **A park** (`gctk bead park`) is released by closing its gate,
  `gc bd close <gate>`, or for one bead by `gc bd dep remove <bead> <gate>`
  (`docs/steering.md`).

Release a bead's wait before you send it (the work skill): a worker builds
nothing that still waits.
