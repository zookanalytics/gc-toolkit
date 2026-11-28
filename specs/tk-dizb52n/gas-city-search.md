---
name: Gas City and Claude Code search for the unattended sessions' skills (tk-dizb52n)
description: The primitives searched in Gas City and Claude Code to keep the skills no role here calls out of the pack's unattended Claude sessions, with what each covers, why the switches ride an overlay's .claude/settings.local.json, why the bd pack's dog is out of the pack's reach, and the measurement that keeps the refinery's Agent tool. Read it when reviewing the overlays' settings files or the unattended-skills wiring test, as AGENTS.md asks of a change that adds operational surface.
---

# Gas City and Claude Code search for the unattended sessions' skills

This change adds `.claude/settings.local.json` to the overlays the pack's
unattended Claude roles take (`overlays/work-context`, `overlays/cycle-recycle`
and a new `overlays/proactive`), moves the proactive pool to the new overlay,
and adds `assets/scripts/unattended-skills-wiring.test.sh`. It adds no script
the pack runs, and no order, formula step, bead key or state. Each need names the primitive searched,
at `gastownhall/gascity` main aa76ef5838 (2026-11-28), Claude Code 2.1.332, and
Claude Code's documentation read on 2026-11-28. The probes were run on
2026-11-28 in scratch workspaces under `/Users/gc/.cache/tk-dizb52n/`.

## Turn off the account's synced skills and plugins

**Covered: `syncClaudeAiSkills` and `syncClaudeAiPlugins`, set to `false`.**
Claude Code honors a `false` "from any managed source, `--settings`,
`~/.claude/settings.json`, or `.claude/settings.local.json`", and "a `false` in
`.claude/settings.json` is ignored"
([settings](https://code.claude.com/docs/en/settings.md#exceptions-to-managed-settings-precedence),
"Exceptions to managed settings precedence"). In a local file the synced skills
"are blocked and hidden for sessions in that workspace or invocation only
(nothing is moved)", and the plugins likewise (the 2.1.332 settings schema's
descriptions of both keys). No environment variable turns either off: the
2.1.332 binary reads `CLAUDE_CODE_SYNC_SKILLS` only as a switch that turns
syncing on.

## Turn off the skills bundled with Claude Code

**Covered: `disableBundledSkills`.** It turns off "the skills and workflows
included with Claude Code", and skills from plugins, `.claude/skills/` and
`.claude/commands/` are unaffected
([settings reference](https://code.claude.com/docs/en/settings-reference#disablebundledskills),
[environment variables](https://code.claude.com/docs/en/env-vars#variables)).
So the pack's skills and Gas City's core skills, which Gas City stages into
`.claude/skills/`, stay.

## Turn off the built-in plugin that carries plugin-authoring

**Covered: `enabledPlugins`.** It maps `plugin-name@marketplace-name` to a
boolean and is read from any settings file
([settings reference](https://code.claude.com/docs/en/settings-reference.md#enabledplugins)).
The documentation names no `@builtin` marketplace, so the key rests on the
probe below: the session reports the plugin as
`cc-plugin-plugin-authoring@builtin`, and `false` removed its skill from the
listing.

## Apply the switches to the unattended roles only

- **Not covered: the city's settings.** The city's `.claude/settings.json` is
  merged into `.gc/settings.json`, which every city session starts with, so it
  reaches the attended sittings too.
- **Not covered: a city pack's `overlay/`.** Its "contents are copied to each
  agent's workdir" (`PackOverlayDirs`, internal/config/config.go), attended
  agents included.
- **Not covered: an agent's `env` alone.** `Agent.Env` could carry
  `CLAUDE_CODE_DISABLE_BUNDLED_SKILLS=1`, but no variable turns off the
  account's sync, above.
- **Covered: an agent's `overlay_dir`.** Gas City stages every file of the
  agent's overlay into its work dir at each start (`StageSessionWorkDir`,
  internal/runtime/staging.go). It JSON-merges only the paths `mergeablePaths`
  lists, `.claude/settings.json` among them, and copies any other file over its
  old copy (`copyDirRecursive` and `copyOrMergeFile`,
  internal/overlay/overlay.go). It deletes no file. A home that is a rig
  worktree excludes `.claude/` from git (`GC_WRITES` in
  assets/scripts/worktree-setup.sh), and no rig in the city tracks
  `.claude/settings.local.json` (`git ls-files`, each rig, 2026-11-28).
- **Not used: Gas City's `agents/<name>/overlay/` convention**
  (`applyAgentConventionDefaults`, internal/config/agent_discovery.go). It does
  what `overlay_dir` does, and the pack's wiring and its gh guard test read
  overlays from `pack.toml`'s `[[patches.agent]]` stanzas, so the proactive
  pool's overlay joins those.

A local settings file loads only in a trusted folder: the trust dialog of a new
folder reads "Trusting this folder loads .claude/settings.local.json". Every
account profile the city runs on trusts the city root
(`projects["/Users/gc/Code/loomington"].hasTrustDialogAccepted` in each
profile's `.claude.json`), which covers the agent homes beneath it, and Gas City
answers a trust dialog at start (`acceptWorkspaceTrustDialog`,
internal/runtime/dialog.go).

## Reach the bd pack's dog

**Not covered by the pack.** A pack's `[[patches.agent]]` matches only the
pack's own agents (`applyPackAgentPatches`, internal/config/pack.go: "agent %q
not found in pack"), and the dog comes from the bd pack the city imports
(`examples/bd/dolt/agents/dog`). The city's own config can patch it, and
tk-rvqbawp, held for placement, carries that.

## Take the Agent tool from the refinery

**Covered, and not built.** `--disallowedTools` removes a bare-named tool
([CLI reference](https://code.claude.com/docs/en/cli-reference#cli-flags)), and
an agent's `args` would carry it for the refinery alone: `mergeAgentOverrides`
(internal/config/resolve.go) puts an agent's args in place of its provider's,
and the claude and claude-watch providers set none. The probe shows the agent
listing goes with the tool. It also shows a cost the report did not price: the
tool list is part of the prefix Claude Code caches for every session, so a
refinery without the Agent tool no longer reads the prefix the city's other
claude-watch sessions keep warm. tk-dsuqm4c, which waits on PR #1719's
landing, carries the decision.

## The probes

Claude Code 2.1.332 under the polecats' account profile, with the city's
settings less their hooks, a positional prompt, and Haiku. The first two rows
are one turn each in a hand-started tmux session, and the skill listing is the
first call's `skill_listing` attachment.

| Workspace | Skill listing | First call: read, written new |
|---|---|---|
| no local file | 34 skills, 19,714 characters: 14 synced, 20 bundled or built-in | 8,716, 12,377 |
| the four switches, with the pack's skills staged | 38 skills, 8,315 characters: the pack's 31 and Gas City's 7 | 8,716, 8,560 |

- With the two sync switches and `disableBundledSkills` only, the listing was
  `plugin-authoring` alone (275 characters), and the first call wrote 5,823
  new tokens against 12,377. The tools, the system blocks and every other
  start attachment were the same, so the 6,554 tokens are the listing's.
- No dialog showed at start other than a new folder's trust dialog, and
  Claude Code left the local file as written.
- Under the account profile that carries the synced `cowork-plugin-management`
  plugin, a print-mode probe listed that plugin's 2 skills without the file and
  none with it.
- The refinery's flag, in the same trusted folder: the first call carried no
  `agent_listing_delta` attachment and 10 tools. When no start with the same
  tool list had run in the hour before, it read 0 and wrote 14,081 new tokens,
  where a start with the Agent tool read 8,716 and wrote 8,560. Repeated within
  the hour, it read 10,291 and wrote 3,787, against 11,877 and 5,403 with the
  tool. The cut saves about 1.6K new tokens a start when the prefix is warm and
  costs about 5.5K when it is cold, so it pays once about 77% of refinery starts
  come within an hour of another start without the tool.
