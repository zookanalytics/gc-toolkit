---
name: Gas City search for run-tests.sh's bare-name --only
description: The search the arch check asks for before tools/run-tests.sh's --only takes a suite's bare name. What Gas City, bd and git ship for choosing one test suite of a repository by name, read at named upstream commits, and why the change composes git's file listing instead. Read it when checking whether the runner's suite selection can move onto a Gas City or bd primitive.
---

# Gas City search for run-tests.sh's bare-name --only

`tools/run-tests.sh --only` runs the suites it is given. This change lets it
take a suite's bare name, `<name>` or `<name>.test.sh`, and run the one tracked
`*.test.sh` with that file name. That is a new mode of a script under `tools/`,
so the arch check asks what the platform already ships for it
([review-arch.md](../../docs/review-arch.md#the-checks), check 1).

The need is to turn a file name into the one path in this repository that
carries it, and to refuse a name that several paths or none carry.

## Gas City

Read in Gas City's CLI reference, `docs/reference/cli.md` at upstream
gastownhall/gascity `cf4b41f9bd54e1444b2fe86a52aa160fe59bab63`. It has no
command that lists, selects or runs a repository's test suites. The commands
whose names come nearest each do something else:

- `gc converge test-gate` and `gc converge test-trigger` dry-run a convergence
  bead's gate or trigger condition.
- `gc lint` validates a pack's `pack.toml` and its prompt templates.
- `gc runtime conformance` runs Gas City's own Runtime Provider Protocol suite
  against a runtime executable.
- `gc doctor` and the pack doctor checks it runs report on a city's health.

None of them takes a suite name, so none covers the need.

## bd

Read in bd's CLI reference, `docs/CLI_REFERENCE.md` at github.com/steveyegge/beads
v1.5.1, the version Gas City's `go.mod` pins at the commit above. bd tracks
issues. `bd lint` checks issues for missing sections, and `bd dolt test` checks
the connection to the Dolt server. No command reads a repository's files.

## git

git lists the tracked files a pathspec matches, with `git ls-files`
([git-ls-files](https://git-scm.com/docs/git-ls-files)). The change composes it:
the runner reads `git ls-files '*.test.sh'` and keeps the paths whose file name
equals the name given. A pathspec glob such as `'*/<name>.test.sh'` would also
match, but a name carrying a glob character would then match paths it does not
name, so the file name is compared exactly instead. git does not refuse a name
that matches several files. That refusal is the gap the runner's lines fill.
