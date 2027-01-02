---
name: Scratch-city run — engage holds a conversation on a city-store bead
description: The scratch-city run of 2027-01-02 behind tk-pnmylw2.10 (unit 2 of the design in specs/tk-pnmylw2.5/design.md), in which gc-helm engage on a city-store bead, run from the city root and from a rig's checkout, filed the conversation in the city store, started the converse template's city instance under an alias with no rig, the sitting's claim took the conversation, and the mail-notify order's wake reached the sitting. It also records the fault the first run from the rig's checkout hit, a conversation filed in the rig's store, and the open fix it led to. Read it when you review that unit or doubt that a city sitting can be engaged from a rig's checkout.
---

# Scratch-city run: engage on a city-store bead

Run on 2027-01-02 between 09:00Z and 09:10Z with `tools/scratch-city.sh` on the
gc this city runs (`gc version` 1.4.3). The city was `cce`, with the store
prefix `sc`, and one rig, `probe`, with the prefix `pr`. The pack was this
branch's working tree at 104166d18, then with the `open_pin` fix below, and
gctk was built from it. Every agent ran the script's stand-in, which logs its
session's `GC_*` variables and each line typed into it and runs no model. Every
order but `mail-notify-on-send` was skipped. `gc-helm.sh` ran from this tree by
its path, through `scratch-city.sh run`.

## The roster

`gc agent list --json`, filtered to the converse templates, as
`dir | qualified name`:

```
 | gc-toolkit.converse-claude-fable
 | gc-toolkit.converse-claude-opus
 | gc-toolkit.converse-codex-astra
 | gc-toolkit.converse-codex-sol
probe | probe/gc-toolkit.converse-claude-fable
probe | probe/gc-toolkit.converse-claude-opus
probe | probe/gc-toolkit.converse-codex-astra
probe | probe/gc-toolkit.converse-codex-sol
```

## Engage from the city root

`gc-helm.sh engage sc-xko --no-input --no-attach --reason ...`, run in the city
root, filed conversation `sc-l1x` in the city store and printed
`alias=gc-toolkit.sc-l1x` and
`work_dir=<city>/.gc/agents/converse-claude-opus/gc-toolkit.sc-l1x`.

## Engage from a rig's checkout

The first run, `engage sc-n5d` in `rigs/probe`, started the city instance
(`alias=gc-toolkit.pr-we4`) but filed the conversation as `pr-we4`, in the rig's
store. `open` pins the store by `BEADS_DIR` and `GC_RIG`, and `gc bd where`, run
in the rig's checkout, showed why that does not reach the city store:

| Run in `rigs/probe` with | Store `gc bd where` answered |
|---|---|
| `BEADS_DIR=<city>/.beads GC_RIG=cce` | the rig's, warning `GC_RIG="cce" does not name a bound rig in this city; ignoring it` |
| `BEADS_DIR=<city>/.beads` | the rig's |
| `GC_RIG=cce` | the rig's, with the same warning |
| `--city=<city>` with both variables | the city's |
| both variables, run in the city root | the city's |

So gc bd takes a create's store from `GC_RIG` only when it names a bound rig,
and otherwise from the working directory. It ignores `BEADS_DIR`. The claim of
that sitting, run as below, answered `{"action":"drain","reason":"no_work"}`.

`open_pin` in `gc-helm.sh` now runs `open` in the city root for a city-store
subject. The second run, `engage sc-7pa` in `rigs/probe`, filed conversation
`sc-31v` in the city store, with `alias=gc-toolkit.sc-31v` and its home under
`<city>/.gc/agents/converse-claude-opus/`.

## The city sittings

`gc session list --json` showed both sittings with template
`gc-toolkit.converse-claude-opus`, no rig, and their homes under `.gc/agents/`.
Each stand-in logged its `cwd` as that home and these variables, with no
`GC_RIG`:

```
GC_AGENT=gc-toolkit.sc-l1x
GC_ALIAS=gc-toolkit.sc-l1x
GC_DIR=<city>/.gc/agents/converse-claude-opus/gc-toolkit.sc-l1x
GC_SESSION_ID=sc-wisp-69f
GC_SESSION_NAME=s-sc-wisp-69f
GC_TEMPLATE=gc-toolkit.converse-claude-opus
```

Then the converse prompt was typed in whole.

## The claim

`gc hook --claim --json`, run in each sitting's home with the variables its
stand-in logged:

```
{"schema_version":"1","ok":true,"command":"hook","action":"work","reason":"ready_assignment","bead_id":"sc-l1x","assignee":"gc-toolkit.sc-l1x"}
{"schema_version":"1","ok":true,"command":"hook","action":"work","reason":"ready_assignment","bead_id":"sc-31v","assignee":"gc-toolkit.sc-31v"}
```

`gc bd show` then read each `in_progress`, assigned to its sitting's alias, with
`gc.session_id` its session. The claim also printed `no instance token to
fence the write by; delivering it anyway`, because it ran outside the session's
own process.

## The mail wake

`gc mail send gc-toolkit.sc-l1x -s "Proof: mail wake" -m ...`, with no
`--notify`, at 09:04:09Z. `gc events` recorded `order.fired` for
`mail-notify-on-send` at 09:04:13Z, a `nudge` operation on `s-sc-wisp-69f`
from 09:04:16Z to 09:04:47Z that succeeded, and `order.completed` at 09:04:47Z.
At 09:04:47Z the city sitting's stand-in logged the reminder typed in:

```
typed: - [session] You have mail from human
```

Later nudge operations on the same session failed with `nudge delivery
unconfirmed: submit Enter delivered to tmux but not confirmed (busy state never
observed)`. The stand-in runs no model, so it never shows a busy state.

## A rig's subject and a new city subject

`engage pr-msi`, a bead in the rig's store, run in the city root, started
`alias=probe/gc-toolkit.pr-6nu` with its home under `.gc/worktrees/probe/`.
`open --new-subject --rig cce --reason ... --json`, run in `rigs/probe`, filed
subject `sc-5vf` and conversation `sc-lp0`, both in the city store.

## What this run did not show

No model ran, so it does not show a sitting's own calls, such as its entry, a
hold or a sign-off, in the city. Unit 4 of the design runs them.
