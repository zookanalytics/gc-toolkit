---
name: Gas City search for the docs reminder (tk-fig1vfx)
description: The primitives searched in Gas City, bd, Claude Code and promptfoo for putting the docs-prose check in front of a polecat when it saves a Markdown file, and for testing that check in a lesson scenario, with what each covers and why the gaps are a gctk verb, a git read and a task line in the suite's launcher. Read it when reviewing gctk session docs-reminder, its registration in the polecat's overlay, or the <<file:PATH>> task line, as AGENTS.md asks of a change that adds operational surface.
---

# Gas City search for the docs reminder

This change adds one gctk verb, `gctk session docs-reminder`, with one read in
gctk's git adapter (`git.Committable`), and registers the verb in a new
`PostToolUse` group of the polecat's overlay. It grows the scenario suite's
launcher, `promptfoo/launch.sh`, by one task line, `<<file:PATH>>`. It adds no
order, metadata key, bead kind or state. Each need below names the primitive
searched, at `gastownhall/gascity` main fcd6c055e8f4 (2026-12-31), Claude Code
2.1.358 and promptfoo 0.128.0.

## Put the check in front of a polecat when it saves docs prose

The lesson's research found that the check, read in the agent's turn just
after it saved its paragraph, stopped the retelling in each of five runs, while
the same words appended to the rule in the standing prompt left it in five of
five, and no wording tried there passed (the research comment on tk-fig1vfx,
finding F4). So the need is text that reaches the agent at each save of a docs
file it will commit.

**Gas City: not covered.** Gas City sees no tool call an agent makes. Its own
Claude hooks are `SessionStart`, `PreCompact` and `UserPromptSubmit`
([internal/hooks/config/claude.json](https://github.com/gastownhall/gascity/blob/fcd6c055e8f4/internal/hooks/config/claude.json)),
and none of them runs after a tool.

**bd: not covered.** bd holds work, and nothing in it sees a file save.

**Claude Code's path-scoped rules: not covered.** A rule file under
`.claude/rules/` with a `paths` list "loads when Claude uses the Read, Write, or
Edit tool on a matching file", and "Each pattern in `paths` is relative to the
rule's base directory": the directory that holds the rule's `.claude` folder,
or for a user-level rule "the session's primary working directory"
([memory, Path-specific rules](https://code.claude.com/docs/en/memory#path-specific-rules)).
A polecat's session starts in its home, and the files it saves are in its
bead's worktree beside the homes, outside that directory, so a rule staged in
the home matches none of them. A rule committed in a repository would bind
every session that works in it, other classes and people included, and the pack
cannot commit one into another rig's repository. Subdirectory `CLAUDE.md` files,
which load "once Claude reads, writes, or edits another file in that
subdirectory", are a repository's own files in the same way. Four `claude -p`
probe runs on 2.1.358 in a scratch directory never loaded the rule, nor, in the
two that held one, a `CLAUDE.md`, so they measured neither feature, and the
reading above rests on the page.

**Claude Code's `PostToolUse` hook: covers it.** Its `additionalContext` is
"String added to Claude's context alongside the tool result", a matcher of
`Edit|Write` matches "either tool exactly", and the payload carries
`tool_name` and, for `Write` and `Edit`, an absolute `tool_input.file_path`
([hooks](https://code.claude.com/docs/en/hooks)). A probe on 2.1.358 recorded
the payload of a real Write and a real Edit (the verb's test fixtures,
`services/gctk/internal/cli/testdata/`), and the model quoted the hook's text
back after each, as `PostToolUse:Write hook additional context: <text>`. The
verb is the hook's command.

## Run the hook for the polecat alone

**Covered: the polecat's `overlay_dir`.** Gas City copies an agent's overlay
into its working directory at each start
([`OverlayDir` in internal/config/config.go](https://github.com/gastownhall/gascity/blob/fcd6c055e8f4/internal/config/config.go))
and merges a staged `.claude/settings.json` into the one there
([`MergeSettingsJSON` in internal/overlay/merge.go](https://github.com/gastownhall/gascity/blob/fcd6c055e8f4/internal/overlay/merge.go)),
which keys a hook category's entries by their matcher, so an `Edit|Write` group
stands beside the overlay's `Bash` group. The polecat already carries the
work-context overlay, and no other agent does (`pack.toml`).
`services/gctk/cmd/gctk/docs_reminder_wiring_test.go` fails when that changes,
or when another overlay runs the verb. The verb also names its class itself
from `GC_TEMPLATE`, because a person's own session started in a polecat's home
reads the same settings.

## Tell a docs file from a scratch draft

**Covered: `git check-ignore`.** Of the 3,147 Write and Edit calls on Markdown
files in the Claude polecats' transcripts last written from 2026-12-17 to
2026-12-31, 687 saved a file in a bead's worktree. The rest saved drafts in a
temporary directory (1,913), such as accounts, approach details and PR
summaries, memory notes (460) and files under `~/.cache` (87). An account or a
PR summary is meant to say what a change does, which the check asks docs prose
to cut, so the reminder follows only a file a commit can take. Git answers
that for a path with `check-ignore`, which never ignores a tracked file and
fails outside a worktree. `git.Committable` is that one call.

## Test the reminder in a lesson scenario

**promptfoo: not covered.** A scenario's task is the file its `file://` value
names in the checkout the eval runs in (its `test.yaml`), the same on both
sides of a run, while the side without the fix must read the reminder as the
fix's base commit holds it, which is no text at all. So the suite's launcher
fills a task line from the commit the side reads, as it already fills
`<<skill:NAME>>`. The launcher stays a
shell script beside the suite, because the rule that puts new pack code in gctk
leaves out tooling that runs only on this repository (AGENTS.md;
[the practice's design](../tk-zlot608.22/design.md), "What still has to be
written around promptfoo").
