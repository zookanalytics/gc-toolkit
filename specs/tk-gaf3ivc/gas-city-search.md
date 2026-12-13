---
name: The Gas City search behind the roles' openers
description: What upstream Gas City does with a Claude role's prompt at a start, a wake and a compaction, the reasons it gives, what this city measured against them, and the fix at the source this branch leans on, which only the city's fork carries.
---

# The Gas City search behind the roles' openers

This branch fits the pack's Claude roles to the launch the city's gc makes. It
drops the text that has an agent run `gc prime`, and it gives the Claude
converse sittings an opener. That launch is the system-prompt launch gc-emhlct
added to the city's fork of Gas City. Upstream Gas City does not ship it. So
the branch accommodates a behavior of Gas City, and AGENTS.md asks it to show
the search, Gas City's reasons tested here, and the fix at the source.

Upstream was read at `gastownhall/gascity` main `20dfdcfb68ef`
(2026-11-29T08:16Z), on 2026-11-29. The city's gc is the fork's build
`210638e33c`.

## What upstream does with a Claude role's prompt

- **A fresh start makes the prompt the first turn.** `planStartupPrompt`
  (`cmd/gc/startup_prompt_delivery.go`) runs `promptDelivery`
  (`cmd/gc/prompt_delivery.go`). For the `arg` prompt mode, which the built-in
  Claude profile sets (`internal/worker/builtin/profiles.go`), it passes the
  rendered prompt as the argv suffix and keeps the agent's nudge as it is. The
  tmux runtime types that nudge once the session runs ("Step 6: Send nudge
  text if configured", `internal/runtime/tmux/adapter.go`), so a non-empty
  nudge is a second turn.
- **A wake types the prompt again.** `resumeStartupPromptPlan` sends
  `restartPromptNudge(prompt, hintNudge)`, the whole prompt with the nudge,
  into the resumed conversation. The reason is in the comment on
  `startupPromptResumeLaunch`: "an argv prompt behind a resume command would be
  submitted to the continued conversation as a new turn".
- **A compaction leaves only the summary's paraphrase.** Claude's SessionStart
  hook runs `gc prime --hook` for the `startup` source alone, and PreCompact
  runs `gc handoff --auto`, which sends mail (`internal/hooks/config/claude.json`).
  The startup-only matcher came with 5036068b9e (#797), "scope SessionStart hook
  to startup matcher to stop prompt re-injection on resume". At a start, too,
  the hook prints no prompt for a managed session whose launch delivered it
  (`managedSessionHookPromptAlreadyDelivered` and `writePrimePromptWithFormat`
  in `cmd/gc/cmd_prime.go`), because "Managed sessions receive the rendered
  startup prompt through the launch payload or nudge path. SessionStart hooks
  add context only." Beyond about 10,000 characters, Claude Code stops inlining
  the hook's output (`hookInlinePromptLimit`).

On this launch, the line the pack's prompts carried, telling the agent to run
`gc prime` after a compaction, was its only way back to the whole prompt.

## The primitives searched for

The need is a launch that keeps a Claude role's instructions through a
compaction and a wake, so that a wake types a short opener and no agent prints
its prompt again.

- **A system-prompt channel on the provider.** Upstream has none. `git grep` at
  `20dfdcfb68ef` finds no `system_prompt_file_flag`, `startupOpener` or
  `system_prompt_session_key` in `cmd`, `internal`, `docs` or `engdocs`.
- **`prompt_mode = "flag"` with Claude Code's `--append-system-prompt`.** It
  puts a fresh start's prompt in the system prompt and leaves the first turn to
  the nudge. A wake passes no flag, because `resumeStartupPromptPlan` sets only
  the nudge, so the wake types the whole prompt again. Claude Code records a
  conversation's system prompt at its first request and, after a compaction,
  renders it from the flags of the launch that makes the next request. A
  compaction after such a wake therefore leaves the system prompt without the
  instructions. That was probed on Claude Code 2.1.330 in conversation
  gc-bxl07x, 2026-11-21, and is recorded on gc-90r2ef.
- **herdr's file.** The herdr runtime passes `--append-system-prompt-file` for a
  Claude session, then types "Your Gas City instructions for this session are
  in <path>. Read that file and follow it now"
  (`internal/runtime/herdr/claude_text.go`). That reads the whole prompt into
  the window at each start. This city's sessions run on tmux.
- **Upstream's open work.** PR #6628 stops the resume replay for providers whose
  staged hook puts the role in every generation's system prompt, opencode and
  mimocode, for issue #6627. It is open and covers no Claude launch. A search
  of upstream's pull requests on 2026-11-29 for `append-system-prompt-file` and
  `system_prompt_file_flag` found no proposal of a system-prompt launch for
  Claude on tmux.

## The reasons, tested in this city

The resume reason holds on upstream's launch: an argv prompt behind a resume
would be a new turn. The startup-only matcher's reason is a resume, whose replay
already types the prompt. A compaction has no replay, and nothing else delivers
the prompt there, so for a compaction the behavior is a fault. This city meets
it:

- **Compactions.** In the Claude transcripts modified from 2026-11-08 to
  2026-11-22, 69 of 6,890 sessions compacted, 59 of them among 231 converse
  sittings. That was counted in conversation gc-bxl07x, 2026-11-22, and is
  recorded on gc-90r2ef. Of the 25 converse sittings started since the launch
  reached the city (2026-11-27T16:44Z), 9 compacted, counted on 2026-11-29 for
  this branch.
- **Prompt size.** The same window's fresh-start first messages had medians of
  38,906 characters for the polecat, 32,973 for the witness, 27,924 for the
  refinery and 39,762 for a converse sitting. Each is over the hook's
  10,000-character inline limit, so the hook could not carry them either.
- **Wakes.** 14 wakes typed the prompt again in those two weeks. A converse
  sitting's replay had a median of about 46,700 characters, and each copy rode a
  median of 23 later requests (gc-90r2ef).
- **The patrols' re-prints.** On main's pack since the launch reached the city,
  114 of 117 witness starts, 35 of 35 refinery starts and 178 of 178 deacon
  starts ran `gc prime`, each printing a prompt the session already held
  ([evidence.md](evidence.md#the-live-city-on-mains-pack)).

## The fix at the source

The fix is the system-prompt launch, gc-emhlct in the gascity rig, which owns
the city's fork. It merged into the fork's main as 2149a5729
(zookanalytics/gascity PR #256, 64 files, 2,360 lines added and 118 removed) on
2026-11-26, and the city's gc, `210638e33c`, contains it. Every Claude launch on
tmux and herdr passes the rendered prompt with `--append-system-prompt-file`.
The first message is the beacon line, a blank line and the agent's nudge
(`startupOpener`), and a wake types only that opener when the session's
`system_prompt_session_key` names the conversation it resumes. The design, its
measurements and its rulings are on gc-90r2ef (conversation gc-bxl07x).
Upstream's main does not contain it, and no upstream pull request offers it.

## What this branch costs on upstream's launch

The branch's text is right while the city's gc carries gc-emhlct. On upstream
Gas City at `20dfdcfb68ef`:

- A Claude converse sitting would run its entry twice at a fresh start. Its
  prompt, which opens with the entry, is its first turn, and the opener is
  typed after it. The Codex sittings keep an empty nudge for that reason.
- A compacted Claude role would keep only the summary's paraphrase of its
  prompt, with no line telling it to run `gc prime`.
- The witness and refinery nudges and the formula steps lose nothing. A fresh
  start's prompt is in argv, and a wake types it again.

The foundation says the pack uses Gas City as shipped
([foundation.md](../../docs/foundation.md#boundaries)), and this branch leans on
a launch only the city's fork ships. The operator ruled the launch be built
("I'm good with the recommendation", conversation gc-bxl07x, 2026-11-22,
recorded on gc-90r2ef). They then cleared the gate this branch waited on,
tk-2o9uoc3, whose text names the dependency: "A toolkit change that leans on a
gc the city does not run yet breaks the roles it changes." Its close reason
reads "ruled: clear it (operator, mayor sitting 2026-11-28)". That the clearance
accepts the dependency for this branch is this record's reading, not the
operator's words, so the PR's summary puts the dependency in front of the merge
decision.
