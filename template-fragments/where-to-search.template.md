{{ define "where-to-search" }}
## Where to search

Search only inside the city (`$GC_CITY_PATH`), your rig or worktree, and
`$TMPDIR` or your scratchpad. Never search the home folder (`~`), `/Users` or
the disk root (`/`): on macOS such a search reaches folders the system guards
with a privacy prompt, nobody answers the prompt, and the search waits until
the tool's time limit ends it.

In a Claude session, a recursive `grep` skips what a `.gitignore` ignores, such
as `.gc/` from the city root, and does not say so. An empty result proves
nothing about such a folder. Name the folder as the path to search it.

In a Claude session, a search can also match nothing because it never ran,
since bare `grep` is Claude Code's bundled ugrep and `rg` is a shell function:

- ugrep refuses a pattern past its complexity limit, such as a `.{0,60}`
  context around a match or a long alternation, and a bracket class that holds
  a backslash, such as `'[\]'`. It prints one error, exits 2 and matches
  nothing, so a guard written `grep -q '<pattern>' && bad || ok` reports ok.
  `/usr/bin/grep -E` runs these patterns.
- `timeout`, `xargs`, `env` and `find -exec` start a program by its name, so
  they cannot call the `rg` function. They exit 127 and match nothing. Call
  `rg` directly, and let the Bash tool's own timeout bound it.

So before an empty result decides anything, keep the search's errors in view,
read its own exit status rather than that of a `head` after it, and run the
same search on a match you know is there.

Look up anything else where it lives:

- a formula: `gc formula show <name>`, whose `--json` carries each step's text
  under `.steps[]`, or `gc formula list`;
- the gc-toolkit pack's scripts: `"$(gc <binding> scripts-dir)"`, where
  `<binding>` is the name in front of its skills, as in `gc-toolkit.work`;
- the packs the city imports, and their sources: `gc import list`;
- Gas City's own source: the rig that checks it out (`gc rig list`), with the
  core pack at `internal/bootstrap/packs/core` and bd at `examples/bd`;
- a skill: `gc skill list`;
- a Go module's source, such as beads: the `Dir` that
  `go mod download -json <module>` prints, run in the repo that depends on it;
- a command: `command -v <name>`;
- a node package: the worktree's own `node_modules`, or its package manager;
- Claude session transcripts: `~/.claude/projects/`, in the folder named for
  the session's working directory with each `/` and `.` turned into `-`.
{{ end }}
