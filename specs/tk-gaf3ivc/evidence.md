---
name: The roles' openers under the system-prompt launch, measured
description: What a scratch city on the city's own gc showed for this branch's converse opener and patrol nudges, the first message, the first calls and a wake of each, and the live census of main's pack it compares with.
---

# The roles' openers under the system-prompt launch, measured

The bead asks for three things from a scratch city running the merged Gas City
change. The first is a fresh converse sitting whose first message is the beacon
plus its opener, and which runs its entry. The second is a patrol start whose
window shows no `gc prime` print-out of the prompt. The third is a wake of each
that types only the opener. All three held on 2026-11-29, between 09:08Z and
09:17Z. The live city's patrols on main's pack, counted below, are the
comparison.

## Setup

- **Gas City.** The installed gc, version 1.4.3 at 210638e33c, which is the
  city's build of its fork. It contains gc-emhlct, the system-prompt launch,
  which upstream Gas City does not ship
  ([gas-city-search.md](gas-city-search.md)). It does not contain gc-sa7ogr,
  so a caller's wake still types the opener.
- **Pack.** This branch at 444a22d364, taken with `git archive` and imported
  twice: at city scope, and into the one rig. The branch's own commits after
  it change only `docs/warrants.md`, a comment in
  `agents/converse-claude-opus/agent.toml`, and the files in this folder. The
  rig is named `gc-toolkit`, so the agents carry their live names. It has the
  bead prefix `zq` and holds a one-commit repository with a local bare origin.
- **City.** It was made with `gc init --template minimal`. It ran its own Gas
  City home, its own supervisor on port 18473 and its own tmux server. Its bd
  stores were backed by Dolt, with `GC_BEADS_PROXIED_IDLE_TIMEOUT=0`. GitHub was
  cut off with an invalid `GH_TOKEN` and an empty `GH_CONFIG_DIR`, and
  `launchctl` and `systemctl` were stubbed.
- **Configuration.** The live city's `[providers]` block was copied unchanged,
  and the live city's `.claude/settings.json` was copied too. The witness and
  the refinery ran on `claude-watch` (Sonnet 5.5, medium effort), as they do
  live. The mechanik and the deacon were suspended, every one of the city's 52
  orders was skipped, and the branch's gctk was built into
  `.gc/services/gctk/bin`.
- **Reconciler.** The supervisor ran Gas City's legacy session reconciler. v2
  needs the sessions and graph stores on a sqlite-beads binding, and `gc init`
  puts them on the work store. The live city runs v2. At 210638e33c both build a
  launch through the same function, `buildPreparedStartWithTranscript` in
  `cmd/gc/session_lifecycle_parallel.go`, which applies the resume plan that
  types the opener. v2 calls it from `cmd/gc/reconcile_effect_start.go`.
- **Claude.** Claude Code 2.1.332 ran on the account `claude-pick` picked with
  `HOME=/Users/gc`, as live sessions do.

The scratch city was torn down after the run. Its transcripts are not
committed; the lines below are quoted from them.

## A fresh converse sitting

The pack's own engage opened it at 09:08:53Z:
`gc-helm.sh engage --new-subject --rig gc-toolkit "Should the scratch rig's
README say that the rig exists only for a launch test?" --model claude-opus
--no-input --no-attach`. That filed subject zq-yk1 and conversation zq-5ig, and
started session ga-wisp-onn on `claude-opus-5-5`.

- **The prompt rode the system prompt.** The first request's system prompt had
  three blocks, of 57, 2,025 and 47,229 characters. The last block holds the
  rendered converse prompt, with the beacon at its line 52 and the entry command
  at its line 100.
- **The first message was the opener alone.** At 09:09:13Z the conversation's
  first message was 155 characters:

  ```text
  [gafprobe] gc-toolkit/gc-toolkit.zq-5ig • 2026-11-29T02:08:04

  Run the entry, converse-entry.sh, before anything else, and act on its ENTRY and NEXT lines.
  ```

- **The hook added only the beacon.** Gas City's SessionStart hook,
  `gc prime --hook --hook-format codex`, returned 140 characters: the beacon as
  `additionalContext`, with no prompt.
- **The first call was the entry.** The sitting ran
  `"$(gc gc-toolkit scripts-dir)/converse-entry.sh"`. The entry answered
  `ENTRY fresh: this sitting has just taken up conversation zq-5ig.` and
  `NEXT=converse-recheck-premise`. The sitting went on through the premise
  check, the prep and the hold. Its first turn ended at 09:15:22Z with the hold
  posted.
- **No call ran `gc prime`.** None of the sitting's 22 tool calls, across both
  of its turns, ran it.

## Patrol starts

**The witness.** The supervisor started it at 09:08:13Z, as the rig's always-on
named session ga-wisp-3yo. Its first message:

```text
[gafprobe] gc-toolkit/gc-toolkit.witness • 2026-11-29T09:08:10

Run the startup wisp reconcile, then patrol the rig.
```

Its seven calls began with the patrol-wisp-reconcile block. They went on with
`gc formula show mol-witness-patrol`, the inbox, the refinery queue check and
the next wisp's pour. It ended its turn with `IDLE: no work, exiting turn.` None
of those calls ran `gc prime`. The one `gc prime` in the transcript is the
SessionStart hook, which returned 141 characters: the beacon alone. The system
prompt's last block, 41,336 characters, holds the witness prompt after the
beacon line, and has no Recovery line and no `gc prime` text.

**The refinery.** `gc session wake gc-toolkit/gc-toolkit.refinery` at 09:11:28Z
started session ga-wisp-3sz, with no item waiting. Its first message:

```text
[gafprobe] gc-toolkit/gc-toolkit.refinery • 2026-11-29T09:11:34

Take the one item waiting for you: the steps of mol-refinery-patrol, from validate-identity to end-session.
```

It made six calls: the formula's step list, the validate-identity step,
`refinery-patrol.sh identity`, the inbox, `gc hook --claim --json` and
`gc runtime drain-ack`. With nothing to take, it drained itself. None of the
calls ran `gc prime`. The hook returned 142 characters, and the system prompt's
last block was 34,297 characters.

## A wake of each

**The witness** wakes fresh (`wake_mode = "fresh"`). `gc session suspend
ga-wisp-3yo` at 09:10:22Z stopped its runtime by 09:10:35Z. `gc session wake
ga-wisp-3yo` at 09:10:43Z had it running again by 09:10:53Z. The wake began a new
conversation, whose only typed turn is the opener:

```text
[gafprobe] gc-toolkit/gc-toolkit.witness • 2026-11-29T09:10:48

Run the startup wisp reconcile, then patrol the rig.
```

Its five calls before the next suspend were the wisp reconcile, the formula's
steps and the inbox. None ran `gc prime`.

**The sitting** resumes (`wake_mode = "resume"`). It was suspended at 09:15:30Z,
while it waited on its hold, and its runtime was gone by 09:15:39Z. It was woken
at 09:15:45Z and was running again by 09:15:52Z.

- **The same conversation, with the prompt passed again.** Its process carried
  `--resume 5a4db8f4-28db-4fd8-964e-2b9558d879b8`, which is the same
  conversation. It also carried `--append-system-prompt-file` naming a
  40,804-byte file under `.gc/sessions/s-ga-wisp-onn/`.
- **The wake typed only the opener.** It typed one turn into the resumed
  conversation, at 09:15:54Z. That turn is the same 155 characters as the first
  message.
- **The entry read the restart.** The sitting ran the entry again. The entry
  answered `ENTRY interrupted: a restart came while this sitting held
  conversation zq-5ig, and its hold stands.` and `NEXT=converse-continue`, and
  the turn ended at 09:16:14Z.
- **Two typed turns in all.** The transcript holds exactly two typed turns, and
  both are the opener. Its one other user record is a meta notice of the title
  the sitting gave itself.

## The live city on main's pack

This census covers the live city's patrol transcripts whose conversation began
at or after 2026-11-27T16:44Z. That is when the supervisor moved to the build
with the system-prompt launch. The transcripts were read on 2026-11-29 at about
09:20Z.

| Agent | Starts | Opener names `gc prime` | Ran `gc prime` | System prompt's last block, median |
|---|---|---|---|---|
| witness | 117 | 117 | 114 | 41,542 characters |
| refinery | 35 | 35 | 35 | 34,376 characters |
| deacon | 178 | 178 | 178 | 37,419 characters |

Every start opened with the beacon line, and its system prompt already carried
the role prompt. At 210638e33c, `gc prime` without `--hook` only renders the
prompt and prints it. The provider-session key, the step reminder, the mail and
the nudge poller all run only under `--hook` (`doPrimeWithHookFormatOpts` in
`cmd/gc/cmd_prime.go`, and `primeHookContextSuffix` in
`cmd/gc/prime_auto_handoff_inject.go`). So each of those calls rendered again a
prompt the session already held. Most of the calls cut the output down:

- 48 witness starts ran `gc prime 2>&1 | head -50`, and 26 sent it to
  `/dev/null`.
- Four refinery starts ran a bare `gc prime`.
- The largest result of a call that ran it was 18,014 characters for a refinery
  and 21,102 for the deacon.

This branch leaves the deacon's nudge and Recovery line as they are, because
tk-1tfzr71.174 retires the deacon and carries the change in its notes.

## Not exercised

- **Codex sessions did not run here.** The Codex converse templates keep main's
  empty nudge, and polecat-codex keeps its Recovery line, so a Codex launch is
  main's.
- **Every wake here was a caller's wake** (`gc session wake`). On a gc with
  gc-sa7ogr, such a wake types nothing when no work waits. There the opener is
  typed only at a fresh start, and at a wake Gas City makes for its own reason,
  such as waiting work.
