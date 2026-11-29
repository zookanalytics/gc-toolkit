---
name: Gas City search for naming each of gc's writes in a rig's local excludes
description: Use when you judge which paths worktree-setup.sh hides from git in a rig's exclude file, such as a file gc starts writing into a home, a skill sink, or the block each run rewrites, or when you re-verify the agent home provisioning warrant's differences from Gas Town's copy in what it excludes.
---

# Gas City search for naming each of gc's writes in a rig's local excludes

Read on 2026-11-23 at `gastownhall/gascity` main dfd5200c3ee3,
`gastownhall/gascity-packs` main 44b9db7168f6 and `gastownhall/gastown` main
94cc82289d2e. The change it records narrows the block
`assets/scripts/worktree-setup.sh` keeps in each rig's `.git/info/exclude`. The
block named whole provider directories, and it now names each path gc and the
pack write.

## What the search looked for

- **A Gas City rule that hides what gc writes into a work dir or a rig
  checkout.** None. gc adds ignore lines only to a scope root's tracked
  `.gitignore`. `ensureGitignoreEntries` (`cmd/gc/gitignore.go`) appends
  `cityGitignoreEntries` at `gc init`, `rigGitignoreEntries` at `gc rig add` and
  on the API's rig path, and each MCP target's entry through
  `ensureMCPGitignoreBestEffort` (`cmd/gc/mcp_integration.go`). No Go file
  outside the test environment names `info/exclude`.
  [gastownhall/gascity#6736](https://github.com/gastownhall/gascity/issues/6736),
  open, proposes that gc keep a delimited block of its own in the exclude file,
  for its machine-local `.beads` files and `.gc/`. It names neither the skill
  links nor the provider files.
- **A record of what gc wrote into a work dir.** The skill materializer keeps an
  ownership manifest in each sink, naming each link it put there
  (`ownershipManifestFile`, `internal/materialize/skills.go`). The sinks are
  `vendorSinks` in the same file: `.claude/skills`, `.agents/skills` for codex
  and pi, `.gemini/skills`, `.opencode/skills` and `.mimocode/skills`. The
  script reads the manifest in every sink. `InstalledWorkDirPaths`
  (`internal/hooks/hooks.go`) lists the files the hook installer writes for a
  set of providers, but its only caller is the desired-state build
  (`cmd/gc/build_desired_state.go`), and no command prints it.
- **What gc writes under a provider's directory in a home.** For claude, the
  hook installer writes nothing into the work dir (`workDirOverlayProvider`,
  `internal/hooks/hooks.go`). A claude home's `.claude/` holds the pack's
  overlays, which overlay staging (`StageProviderOverlayDir`,
  `internal/runtime/staging.go`) writes into the work dir, merging
  `.claude/settings.json` (`mergeablePaths`, `internal/overlay/merge.go`), and
  the skill links. For codex, the installer writes the one file under the core
  pack's `overlay/per-provider/codex/`, which is `.codex/hooks.json`.
- **Gas Town's copy.** `install_local_excludes` in
  `gastown/assets/scripts/worktree-setup.sh`, last changed on 2026-10-03
  (f709abe5d0c6), appends `.claude/`, `.codex/`, `.agents/skills/`, `.gemini/`
  and `.opencode/` whole, and never removes a line. Gas Town's own rig setup
  ignores all of `.claude/` (`gasTownIgnorePatterns`, `internal/rig/overlay.go`
  in `gastownhall/gastown`), and its comment gives the reason: Cursor creates
  files under `.claude/` in a worktree at runtime. No agent in this city runs
  Cursor.

## What the city showed

A read-only census ran the changed script's list over every checkout of the
city's six rigs on 2026-11-23 at about 11:40Z. That is 772 checkouts: the
agents' homes, the rig checkouts and the per-bead trees. It compared what
`git ls-files --others` lists today with what it lists under the new block,
once every manifest has been read.

- No home's start fails under the new list. In no linked worktree does the
  sync's check find an untracked file it does not find today.
- One entry newly shows, in one rig checkout: an untracked `rigs/` directory
  the unanchored `.codex/` line hid. It holds a copy of the Codex hooks file
  gc installs in a Codex home, written on 2026-11-07, and two empty bd gate
  locks the rig's `.gitignore` hides. Gas City writes that copy when a Codex
  session starts in a rig checkout, because its session start doubles the
  hook path (gastownhall/gascity#8005), so another such start writes it
  again. The upstream finding tk-spvfg9c records that fault. The directory
  was removed on 2026-11-23 at 12:02Z (tk-ivssetu).
  Nothing the pack runs reads a rig checkout's untracked files, except the
  report a stalled reconcile files.
- 1,143 entries are newly hidden. Each is a link gc made under `.claude/skills/`,
  or the ownership manifest naming those links, in a checkout of the one rig
  whose `.gitignore` re-includes that directory, where they show today. An
  exact name in the exclude file hides a file the re-include does not name
  itself.
- In this repository's own checkouts, every entry under `.claude/skills/` is a
  link its sink's manifest names, or the manifest. So the `.gitignore` line the
  change drops hides nothing a manifest misses.

## How the change differs from Gas Town's copy

Each row is a difference this change adds, in the form of the table in
[specs/tk-1tfzr71.10/gas-city-search.md](../tk-1tfzr71.10/gas-city-search.md#how-this-copy-differs-from-gas-towns).

| This script | Gas Town's | Why | Ends when |
|---|---|---|---|
| Names each file gc and the pack write under a provider's directory, and each skill link and manifest in every sink | Excludes `.claude/`, `.codex/`, `.agents/skills/`, `.gemini/` and `.opencode/` whole | A rig commits commands, skills, agents and prompts there, and a whole-directory line hides a new one from `git status` and `git add -A` | Gas City hides what it writes into a work dir, as gastownhall/gascity#6736 proposes for its other files |
| Rewrites its block on each run, between a start and an end marker, and keeps what a person writes outside it | Appends each line it lacks | A line the list drops must leave every rig's exclude file | Gas Town's script keeps the same block |
| Excludes `/worktrees/` at a home's root, and none of `.logs/`, `__pycache__/`, `state.json` or copilot's files | Excludes `worktrees/` at any depth, and those paths | The per-bead trees sit at a home's root, and nothing in this city writes the others into a home or a rig checkout | A writer of one of them appears |

## The fix at the source

Gas City states no reason for writing files into a checkout without hiding
them, so this record measures how often they occur here. On 2026-11-29 at
04:01Z the city's 146 agent homes and 16 per-bead trees held 156 sink manifests
naming 6,078 skill links, 144 copies of `.claude/settings.json`, 17 of
`.codex/hooks.json` and 54 hook scripts under `.claude/hooks/`. Each of the six
rig checkouts held three filled sinks. gc writes these files into each
checkout, and the block this script keeps is what hides them.

The fix is in Gas City: gc would name each path it writes into a checkout in a
block of its own in that checkout's exclude file, which
`git rev-parse --git-path info/exclude` finds, and rewrite the block whole each
time, as gastownhall/gascity#6736 proposes for its `.beads` files and `.gc/`.
The paths come from what gc already knows. Each sink's manifest names its
links. Overlay staging and `stageCopyFiles` (`internal/runtime/staging.go`)
compute the relative path of each file they write. `InstalledWorkDirPaths`
(`internal/hooks/hooks.go`) lists the hook files. A rig's homes share one
exclude file, so the block would name what gc writes into any checkout of that
repository, taken from gc's desired state for the rig's agents. That is about
five files, `cmd/gc/gitignore.go`, `internal/runtime/staging.go`,
`internal/materialize/skills.go`, `cmd/gc/skill_supervisor.go` and the session
start that calls them, and a few hundred lines with tests. The size is an
estimate from reading the code at `gastownhall/gascity` main aa76ef5838d3,
where the code this record cites is as it was at dfd5200c3ee3, and not from a
build.

The upstream finding tk-s7x4ieu carries the fix, set aside for the operator's
review. When Gas City hides what it writes, this script no longer needs to name
gc's writes, and the table's first row ends.

## Not built

A line for a provider no agent in this city runs. A home of such a provider
holds files of its own, such as gemini's `.gemini/settings.json`, so its first
start fails and is reported, naming the directory, until `GC_WRITES` names
them.
