---
name: Gas City search for tools/mutant.sh and the fake gc's refusal record (tk-32d2zpi)
description: The primitives searched in Gas City for running a test case against the pre-change code or a mutant, and for failing a test run whose fake gc refused a call it does not answer, with what covers each need and why the rest is this repository's tooling. Read it when reviewing tools/mutant.sh, the runner's unsupported-call check or the RUN_TESTS_UNSUPPORTED setting, as AGENTS.md asks of a change that adds a script or grows one with a setting.
---

# Gas City search for tools/mutant.sh and the fake gc's refusal record

This build adds a script, [tools/mutant.sh](../../tools/mutant.sh), a check in
[tools/run-tests.sh](../../tools/run-tests.sh) that fails a run whose fake gc
refused a call it does not answer, and the setting that check and the
[compiled fake gc](../../services/gctk/internal/gcbd/fakegc/doc.go) share,
`RUN_TESTS_UNSUPPORTED`. It adds no order, bead key, state or formula step.
Each need below names the primitive searched, at `gastownhall/gascity` main
fcd6c055e8f4 (2026-12-31), and what covers the need. The script and the runner
are tooling that runs only on this repository, which AGENTS.md's gctk rule
exempts, so they stay in shell.

## Make a tree at a commit, run one case in it, and remove it

**Not covered by Gas City. Covered by git.** Gas City's one tree command,
`gc worktree` (`cmd/gc/cmd_worktree.go`), is "the single transactional owner
for workspace provisioning". It needs a bead, a store reference, an owner and a
generation, and it leaves "the bead's uniquely named branch checked out on an
attached HEAD (never detached)" under the rig's worktree root. That is an
agent's workspace, bound to a bead. A tree made for one run of one case is
bound to no bead, sits at a commit with no branch, and is gone when the run
ends, so `gc worktree` would put a scratch run's tree in the store and the rig's
root. git covers the need: `git worktree add --detach`, `git checkout <rev> --
<path>` and `git rm` for the control, a file's copy and `git add` for a mutant,
`git reset --hard` between edits, and `git worktree remove --force` with
`git worktree prune` at the end.

## Run a case against a mutant

**Not covered.** Upstream holds no mutation tool. A code search for "mutant"
finds release-gate records, plans, and Go tests that build mutated fixtures for
their own assertions, such as `scripts/ci_windows_native_evidence_test.go`. No
command or script there makes a mutant of a file and runs a named test against
it. The release gates prove a test with mutants through a `mutate-one.sh` and a
`fresh-tree-run.sh` that they name and the repository does not ship: no file of
either name is in its tree at that commit. `engdocs/contributors/testing-pyramid-hardening-plan.md` plans "sampled
mutation testing on extracted pure packages" and names no tool.
`internal/reviewquorum/mutations.go` is a review lane's record of the files it
changed, not mutation testing. So the script edits a file of the tree with the
copy it is given, and the repository's own runner and Go run the case.

## Read a case's result only from a run that built and ran it

**Covered by Go and bash, and by this repository's runner.**

- A Go case runs as `go test -json`. Its events carry each test's pass, fail or
  skip, and a package's fail event carries `FailedBuild` when the failure was a
  failed build (`go doc cmd/test2json`, "The FailedBuild field is set for
  Action == "fail" if the test failure was caused by a build failure"). Gas
  City's `scripts/go-test-observable` keeps the same event stream for its own
  gates. It is a script of the Gas City repository, not a gc command a pack can
  call.
- An edit is checked before it runs with `bash -n` for a shell file, and with
  `go build ./...` when it touches Go code or the module files.
- A shell case runs through the tree's own `tools/run-tests.sh --only`, which
  AGENTS.md names as the way a suite runs.

## Fail a run whose fake gc refused a call it does not answer

**Not covered.** Gas City ships no stand-in for the `gc` command that a pack's
tests can run. Its fakes are Go packages for its own tests, such as
`internal/worker/fake`, `internal/worker/fakecmd` and
`test/conversationlane/fakeclaude`. The compiled fake gc is this repository's,
so the record of a call it refused is its own, written to the file
`RUN_TESTS_UNSUPPORTED` names, and the check that reads the record is the
runner's.

## No warrant

The script, the runner's check and the setting keep no state and no mechanism
in the platform's place. Each is tooling for this repository's tests, so none is
a pack noun and [docs/warrants.md](../../docs/warrants.md) takes no entry.
