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

A search that finds nothing shows an absence only when it read the whole set
with a pattern that matches every form the target takes. Before you write that
nothing exists, or that something is the only one or every one, check the
search against each of these:

- It read every row. A `--limit` caps what a listing returns, so a
  `gc bd list` census takes `--limit 0`, and a `| head` hides what follows its
  cut. Its filters left in every row the claim covers: closed rows need
  `--all`, gates need `--include-gates`, and a grep needs every folder the
  claim names.
- Its pattern matches every form. A Go method carries its receiver
  (`func (s *T) name(`), and the target can also be a constant, a string
  literal or a line the text wraps.
- It finds a known match. Run the same search for something you know is
  there, and trust its silence only once it finds that.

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
