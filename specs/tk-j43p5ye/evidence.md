---
name: A real compaction on the pack's settings (tk-j43p5ye)
description: What a real Claude Code session on a Claude overlay's settings had in its context after /compact, the beacon line and no copy of its prompt, with how the session was run and the transcript records that show it. Read it when reviewing the SessionStart hook the Claude overlays register, or when checking that the beacon still reaches a compacted session.
---

# A real compaction on the pack's settings

On 2026-12-19 at 07:40Z a scratch Claude Code session ran on the settings
this branch gives the gh-origin-guard overlay, and was compacted with
`/compact`. After the compaction its context held the beacon line, and no hook
had added any of its prompt.

## How it ran

- The work dir was a new directory under `/private/tmp`, holding the
  overlay's `.claude/settings.json` from commit 8278e2270, copied as Gas City
  stages an overlay into a work dir that has none.
- gctk was built from the same commit, and `GCTK_BIN` named it.
- The session ran under `env -i` with only `HOME`, `PATH`, `TERM`, `LANG` and
  the user names, plus `GC_AGENT=probe/gc-toolkit.beacon` and `GC_CITY_PATH`
  set to the city's root. That root binds no name in `.gc/site.toml`, so the
  city's name came through `gc config show`, a read of the config. No
  `GC_SESSION_ID` or `GC_ALIAS` was set, and no Gas City `--settings` file was
  passed, so nothing in the session could act as a live agent or write to the
  city's stores. `claude-tab-status`, the profile's own hook, wrote to a
  scratch directory.
- The command was `claude --model haiku --tools '' --strict-mcp-config
  --append-system-prompt-file <prompt>`, on Claude Code 2.1.353 and Haiku 5.5,
  in a private tmux server. The prompt file carried a marker,
  `PROMPT-MARKER-q7w3`, and no beacon. That is the system prompt the fork's
  PR #281 passes.
- The session got one message and its reply, then `/compact`, then two
  questions about its context.

## What the transcript holds

The session's own transcript, kept at
`/Users/gc/.cache/tk-j43p5ye/probe-transcript.jsonl` with the prompt and the
settings file beside it, holds these records in this order. Each quote here
writes the city's name as `<city>`.

1. A `compact_boundary` record, trigger `manual`, at 07:40:53Z.
2. A `hook_success` record for `SessionStart:compact`, running the overlay's
   command, whose standard output is
   `{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"[<city>] probe/gc-toolkit.beacon • 2026-12-19T00:40:51"}}`.
3. A `hook_additional_context` record holding
   `[<city>] probe/gc-toolkit.beacon • 2026-12-19T00:40:51`.
4. The first request after the boundary, which carries the line in a user turn
   as `SessionStart hook additional context: [<city>] probe/gc-toolkit.beacon • 2026-12-19T00:40:51`,
   the framing Claude Code gives Gas City's own startup beacon.

The transcript holds no SessionStart record before the boundary, so no hook of
the overlay's ran at the start. After the boundary, the marker appears in
Claude Code's snapshots of the system prompt, and in the compaction's summary,
which the summarizing model wrote about that system prompt: "The system prompt
carries the marker PROMPT-MARKER-q7w3". No hook's output carries it.

Asked to quote the line, the compacted session answered
`SessionStart hook additional context: [<city>] probe/gc-toolkit.beacon • 2026-12-19T00:40:51`,
and said the marker appears nowhere after the summary but in its system prompt.

## With today's gc

The run used the system prompt #281 passes. Today's gc also puts the beacon at
the head of the system prompt, so a compacted session there sees the hook's
line and the system prompt's line. The hook's output does not depend on the
system prompt, so that case was not run on its own.
