---
name: Gas City search for the docs reminder (tk-fig1vfx)
description: The primitives searched in Gas City, bd, Claude Code and promptfoo for putting the docs-prose check in front of a polecat when it saves a Markdown file, and for testing that check in a lesson scenario, with what each covers and why the gaps are a gctk verb, a git read, a read of the session's transcript and a task line in the suite's launcher. Read it when reviewing gctk session docs-reminder, its registration in the polecat's overlay, or the <<file:PATH>> task line, as AGENTS.md asks of a change that adds operational surface.
---

# Gas City search for the docs reminder

This change adds one gctk verb, `gctk session docs-reminder`, with one read in
gctk's git adapter (`git.Committable`) and one in its Claude Code adapter
(`claudecode.CallStarted`), and registers the verb in a new `PostToolUse` group
of the polecat's overlay. It grows the scenario suite's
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

## Hear a save a Bash command makes

In the 1,097 Claude polecats' transcripts last written from 2026-12-17 to
2026-12-31, a session wrote a given Markdown file in a worktree through Write
or Edit in 362 cases, counting each session and file once. In about 286 more
it wrote the file only through Bash, such as a `python3` or `perl` edit, by a
reading of each command's literal paths that was right in 10 of a sample of
12. PR #1880's occurrence is one: its agent rewrote the docs page's sentence
with a `python3` script. A hook on Write and Edit alone would miss about two
docs files in five.

**Claude Code's record of a Bash command's changes: not covered.** "When a Bash
command changes files in a Git repository, Claude Code can record what
changed", in the PostToolUse payload's `tool_response.bashEditDiff`, whose
`changedFiles` are "Absolute paths of the files the command changed"
([hooks](https://code.claude.com/docs/en/hooks)). Probes on 2.1.358 found it
for a command that changed the repository the session started in, without the
file Git ignores. For a polecat's case, an edit in another worktree of its
home's repository, the payload carried no `bashEditDiff`, in bypassPermissions
mode with `bashEditDiffEnabled` set, with and without `--add-dir` for that
worktree.

**Claude Code's `FileChanged` hook: not covered.** Its matcher is "literal
filenames to watch", as `.envrc|.env` is
([hooks](https://code.claude.com/docs/en/hooks)), while a polecat's docs are any
Markdown file of a worktree.

**Covered: the transcript's start line and the file's time.** As it starts a
call, Claude Code writes a `call-started` line with the call's `toolUseId` and
`timestamp` to the session's transcript, which the payload's `transcript_path`
names. The hooks page does not describe the transcript, so the line was
measured. A probe's hook found it for a `python3` edit and none for a `cat`.
This session's 63 Bash calls without one included no command that wrote,
by a check of each. The 200 newest polecat transcripts carry it, and across
their 15,455 calls Claude Code wrote at most 151 KB, a median of 7.9 KB,
between a call's start line and its result, so `claudecode.CallStarted` reads
the transcript's last MiB. The payload's `duration_ms` dates the start too, but
the hook began 24 to 246 ms after its call ended in the probe, late enough to
miss a page a command writes at once. A command names the page it writes: a
polecat's call that works in its worktree starts with a cd into it, as its
prompt's directory discipline asks, and a page named through a variable stays
out of the reading (`session.NamedDocs`). The verb counts a page as saved when
its time is not before the call's start, and prints nothing when the line is
missing. Claude Code runs PostToolUse only "After a tool call succeeds"
([hooks](https://code.claude.com/docs/en/hooks)), and a probe's `python3` edit
followed by `false` got no reminder. In the transcripts above, 4 of the 675
Bash calls that wrote a repository's Markdown exited non-zero.

## Run the hook for the polecat alone

**Covered: the polecat's `overlay_dir`.** Gas City copies an agent's overlay
into its working directory at each start
([`OverlayDir` in internal/config/config.go](https://github.com/gastownhall/gascity/blob/fcd6c055e8f4/internal/config/config.go))
and merges a staged `.claude/settings.json` into the one there
([`MergeSettingsJSON` in internal/overlay/merge.go](https://github.com/gastownhall/gascity/blob/fcd6c055e8f4/internal/overlay/merge.go)),
which keys a hook category's entries by their matcher, so a `Bash|Edit|Write`
group stands beside the overlay's `Bash` group. The polecat already carries the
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
