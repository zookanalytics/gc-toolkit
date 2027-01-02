---
name: Design record — the shell test files under Go's test tool, and tools/run-tests.sh retired
description: Use when you build, review or check the move of gc-toolkit's *.test.sh files from tools/run-tests.sh to Go's test tool (tk-a5mwcic.10, its build tk-a5mwcic.12), or when you need to know which of the bash runner's behaviors the Go harness keeps, which it drops and why.
---

# The shell test files under Go's test tool

This is the design that tk-a5mwcic.10 asks for. Its description holds the
need, the evidence and the operator's rulings. Facts about the runner come from
tools/run-tests.sh at main d44e7d142. Facts about Go come from go1.27.5, the
toolchain go.mod names, and from a probe this bead ran in a scratch module
(*What the probe showed*, below).

## What the operator approves

Approving this design's PR accepts the calls below and starts the build,
tk-a5mwcic.12, which follows the plan after this section. Until then each call
is the design's. The operator's rulings that shaped it are quoted in
tk-a5mwcic.10 from conversation tk-v89u3nn: retire the custom runner for Go's
test tool ("why are we not getting rid of our customer runner"), keep and
replay no logs ("This isn't hte place to replay things"), count no skips from
output ("that seems overly platform specific"), and keep the scope to
gc-toolkit's own test files.

What lands: `go test ./tools/shelltest -args <file>...` runs any set of shell
test files, and `-v` shows each file's whole output as it runs. A failed file
prints its whole output without `-v`. `make test`, `make test-affected` and CI
run the files this way, and tools/run-tests.sh, with its 1,589-line test, is
deleted.

The calls, each with its other course:

1. **The serial retry goes.** The runner re-runs a failed file by itself, and
   the file passes if that run passes. In CI, none of the 44 test jobs from
   2027-01-01T02:19Z to 2027-01-02T06:22Z re-ran a file. On the host, 11 of the
   581 session transcripts that show a runner summary show a rescue, by four
   suites that stay: doctor-parallel-reads, doctor-budget, review-workspace and
   demo-engine-lib. Without the retry, such a file fails the run, and the agent
   sees it fail. Each of those four suites is made to pass under load in the
   build (unit 6), so the cause is fixed where it arises.
   *Other course:* keep a retry in the harness. Go's testing package cannot
   turn a failed test into a pass. A retry would need a parallel pass that
   records failures without failing, then a serial pass under other test names.
   Then `-json` readers, CI's suite time and tools/mutant.sh would each see two
   results for one file. The flaky suites would stay flaky.
   *Cost of this course:* until unit 6 lands, a host run of one of those four
   suites under load can fail where today it passes, in about one host run in
   fifty by the transcripts' count.
2. **The affected subset moves into Go, in the harness.** It carries the fix
   tk-a5mwcic.4 asks for.
   *Other course:* drop it, so every self-review runs every file. That costs
   each polecat the full run's minutes at every self-review.
   *Or:* keep the subset's roughly 400 lines of bash as a lister that feeds the
   harness. That keeps a bash rule engine beside a Go harness, and
   tk-a5mwcic.4's fix would still be built in bash.
3. **CI reads each file's time from `go test -json`.** suite-time.sh's reader
   changes to read Go's test events.
   *Other course:* the harness writes today's seconds file, and suite-time.sh
   stays as it is. That keeps a file format that only this repository reads,
   in place of the one Go already writes.
   *Cost of this course:* a pull request whose head and main's latest run use
   different formats shows no suite-time comparison. That holds for the
   landing PR and for a branch that has not merged main since the landing.
4. **The harness lives in `tools/shelltest`, in the repository's one Go
   module.** It is a Go package beside the rest of the repository's tooling.
   *Other course:* put it in gctk. gctk is the pack's runtime, and every rig
   runs it, while this harness runs only on this repository. AGENTS.md's Go
   rule already exempts "its test runner".
5. **The runner's names go with it.** The declarations `# run-tests-parts:`
   and `# run-tests-scope: tree` become `# shelltest-parts:` and
   `# shelltest-scope: tree`. The `RUN_TESTS_*` variables become
   `SHELLTEST_*`. That is a mechanical edit of 46 files, besides the runner and its test.
   *Other course:* keep the old names. That costs no edit, but every suite
   header and the shared harness would keep naming a tool that no longer
   exists.

Waiting has a cost too. About ten sessions a month need a passing file's output
and run the file outside the runner to get it (tk-lunsdid's research). Three
runner fixes, tk-a5mwcic.4, tk-2sf5p2i and tk-hs8dn2d, wait on this bead, and so
does tk-a5mwcic.7.

## The open questions, settled

### The runner's four additions

| Addition | Where it goes | Why |
|---|---|---|
| Silence timeout | Into the harness | No standard tool ends a run that has gone quiet while sparing one that is only slow. Go's `-timeout` ends the whole test binary by length. |
| The floor under the stubs | Into the harness | The floor is the directory tools/test-floor, which stays. The harness puts it on each file's PATH, as the runner does. |
| Serial retry | Goes | Call 1. |
| Affected subset | Into the harness, in Go | Call 2. |

### Go's test cache

Go's test cache must not hold a shell file's result, because Go cannot see the
files a shell test reads. Go records the files the test binary itself opens, and
only those inside the module ("Tests that open files within the package's module
... only match future runs in which the files ... are unchanged", `go help
testflag`). A child process's reads are not recorded.

The harness needs no extra setting for this. `go test` caches a result only when
every argument passed to the test binary is a cacheable `-test.*` flag
(cmd/go/internal/test/test.go, the loop that sets `c.disableCache`). Every run
of the shell files passes the binary a file path, `-all` or `-affected BASE`, so
no such run is ever cached. A bare `go test ./tools/shelltest`, or the `./...`
the go kind runs, names no file. It runs only the harness's own Go tests, and
`TestShell` skips. The probe showed both: a run that named a file ran again in
full, and the bare run read `(cached)`.

### The three runner fixes that wait on tk-a5mwcic.10

- **tk-a5mwcic.4** (the subset misses the fake-gc suites when only the fake
  changes): carried into the build. The Go subset treats a change to any
  package the fake gc is compiled from (`go list -deps`) as reaching every
  suite that sources assets/scripts/test-harness.sh (unit 2).
- **tk-2sf5p2i** (a descendant that ignores TERM outlives a timeout): gone with
  the bash runner, and the harness is built so the fault cannot return. After a
  file's process exits, or once its silence runs out, the harness sends the
  file's process group TERM, and then sends KILL while the group still exists.
  It checks for the group, not for the file's own process. A Go test starts a
  child that ignores TERM and checks that the child is gone (unit 1). The probe
  ran this case, and no child was left.
- **tk-hs8dn2d** (nothing checks that a tree-scanning suite declares its
  scope): survives. The Go subset still reads the declaration, and the bead's
  options add a rule on how a suite is written, which the bead leaves to the
  operator. After the landing, its validate-close check finds the fault still
  there and returns it as its own work, aimed at the harness.

tk-a5mwcic.7 (tools/mutant.sh reads a shell case only from a failed run's
truncated dump) stays its own bead. Its need becomes simple once this lands,
because `-json` carries every file's whole output, passing or failing. This
build changes mutant.sh only to run the harness (unit 3). tk-k4v8k4c, the
learning pattern about hidden passing output, is answered by `-v`.

### Where the harness lives

`tools/shelltest`, a package of the module github.com/zookanalytics/gc-toolkit
(call 4). It holds the selection (every file, named files, or the affected
subset), the run of one file, and the Go tests of both. `TestShell`, in
`shelltest_test.go`, is the one test that runs the repository's real shell
files.

### AGENTS.md, docs/testing.md and tools/mutant.sh

AGENTS.md's runner rule becomes:

> Run one `*.test.sh` suite as `go test ./tools/shelltest -timeout 0 -args <suite>`,
> with `-v` before `-args` to see its whole output when it passes, never as
> `bash <suite>`.

The rule's tools/mutant.sh sentence stays as it is. `-timeout 0` is there
because Go's default, 10 minutes, ends the whole binary by length. The harness's
silence timeout is what ends a hung file.

docs/testing.md names the harness's package doc where it names the runner's
header today: in its Boundaries, in *The compiled fake gc*, in the bullets of
*Ways a case here has passed* that name the runner, and in *A test's time*.
docs/review-correctness.md and services/gctk/README.md change their commands
to the new form.

tools/mutant.sh runs a suite as
`go test ./tools/shelltest -json -timeout 0 -args <suite>`. It reads the suite's
verdict from the pass or fail event of `TestShell/<suite>`, and a case's kill
from the failure lines in that subtest's output events, with the same markers as
today. For a suite that declares parts, it reads every `TestShell/<suite>[<part>]`
subtest instead: the suite fails when any part fails, and a kill is read from
the output of each part that failed, as it reads each part's log today. Its
*unread* reading goes, because the output is never truncated. Its *not run*
reading becomes a run with no event for the suite's subtest or any of its parts.

## How the harness runs a file

Each selected file, or each part a file declares, is a parallel subtest of
`TestShell` named by its path, such as
`TestShell/assets/scripts/epic.test.sh`, or
`TestShell/tools/lint-learned.d.test.sh[<part>]`. `TestShell` starts its
subtests largest file first, so the slowest files start first, as the runner
orders them today. Go's `-parallel` sets how many run at once.

What each run gets, and where each piece comes from in the runner:

| Behavior | In the harness | Reason it stays |
|---|---|---|
| Own process group; the group ended after the file exits | `SysProcAttr.Setpgid`. TERM to the group, then KILL while the group exists | A left-behind child cannot outlive its file, and tk-2sf5p2i stays fixed. |
| Output | A pipe the harness owns. It copies the output to `t.Output()` and the silence tracker as the output arrives | `-v` streams it, and a failed file prints it whole. The harness keeps no file. |
| Silence timeout | A file that writes nothing for the limit gets a line saying so, then the group kill. It fails as a timeout | A hung file ends, and a slow one keeps running. |
| The test binary gone | A watcher process joins the file's process group and ends the group once the test binary's process is gone, as the runner's guard does once the runner is gone | A killed test binary, such as one Go's `-timeout` ends or an interrupt stops, leaves no file running. `Setpgid` alone ends nothing then, and a timer inside the binary stops with it. |
| Verdict | The file's own exit status, after the group is ended | A child holding the pipe open does not change the file's result (*What the probe showed*). |
| Shell reports "command not found" | The file fails with status 127. The harness scans lines as they pass and keeps nothing | A call to an undefined helper checks nothing and exits 0. This reads the shell's message, not the file's output format. |
| Calls the fake gc refused | `SHELLTEST_UNSUPPORTED` names a file for each run, and a run that left calls in it fails | The reason is in services/gctk/internal/gcbd/fakegc's doc. |
| The compiled fake gc | Built once in `TestMain` from the tree under test, and named in `SHELLTEST_FAKE_GC` | Each file that sources the harness would build it again. Go's build cache makes the build cheap, so the harness builds it whenever it runs a file. |
| The test floor | tools/test-floor at the front of PATH | A call that would reach the real gc is refused. |
| Caller's `GC_*` and `BEADS_*` | Cleared. `GC_BIN` is handed on as `SHELLTEST_GC_BIN` | No script under test finds the live city. |
| `ZDOTDIR`, `TMPDIR`, git signing | An empty `ZDOTDIR`, the physical temp path, commit and tag signing off | The reasons are in tools/run-tests.sh's header today, and they move to the package doc. |
| Priority | Each file starts under `nice -n 10` | The host's agents keep the CPU first. ionice goes, since the only Linux host is CI, which serves nothing else. |
| Parts | `# shelltest-parts:` in the opening comment block gives one subtest per part, with `SHELLTEST_PART` and `SHELLTEST_PARTS` set | A long file spreads over several cores and stays one file. |
| bash 5.1 or later | Checked once in `TestMain` | The suites need it. |

Go's testing package already covers the rest of the runner: parallel runs
(`-parallel`), a narrower pick within the files a run selects (`-run`), a
quiet default, a passing test's output on request (`-v`), and results as JSON
(`-json`). The runner's `--list` goes, since no caller uses it, and so does
`-q`, since Go's default is quiet.

The harness reads each file's exit status, the fake's file of refused calls,
and the shell's "command not found" message. It counts no checks, reads no skip
line, and keeps no log. A file's skip lines and tallies stay in its output,
which `-v` shows.

### The test binary's arguments

After `-args`:

- one or more paths of `*.test.sh` files: run those files and nothing else.
  A relative path is read from the repository root. This replaces `--only`.
- `-all`: every tracked `*.test.sh`.
- `-affected BASE`: the affected subset of the change since BASE.
- `-silence DURATION`: the silence limit, 15 minutes by default as today.
  `0` turns it off.

With none of the first three, `TestShell` skips. The files a run selects come
from these arguments alone, and `-run` only narrows them. So
`go test ./tools/shelltest -run TestShell/assets/scripts/epic.test.sh` selects
no file and skips, while
`go test ./tools/shelltest -timeout 0 -run 'TestShell/assets/scripts/epic' -args -all`
runs every tracked file whose path matches. To run one file, name it after
`-args`.

The silence limit ends a file that has hung. The value measures the longest
stretch a sound file goes without writing. The runner's 900 seconds has ended
no sound file in the CI record above, so the value stays. Set too low, it ends
a sound file that is quiet for a long time, and that file reads as a timeout.
Set too high, it holds a hung file longer before CI's job limit ends it.

### The affected subset, in Go

The rules stay the ones tools/run-tests.sh's header lists, with the scope line
renamed. The Go port uses Go's own package data where the bash reads it through
`go list` today. The port adds one rule, for tk-a5mwcic.4: a change to a file
the fake gc is compiled from reaches every suite that sources
assets/scripts/test-harness.sh. The subset's cases in tools/run-tests.test.sh
become Go table tests over scratch git repositories that real git builds.

### What the probe showed

In a scratch module, a probe of about 100 lines of Go ran bash files as
parallel subtests. It showed:

- A run that named a file after `-args` ran again in full each time. The same
  package with no arguments read `(cached)` on its second run.
- A passing file's output showed with `-v` and was hidden without it. A failing
  file's whole output printed without `-v`.
- A file that exited 0 and left a child holding its output open made `Wait`
  return `exec.ErrWaitDelay` once `WaitDelay` ran out, not the file's status.
  So the harness judges the file by its process state, and owns the pipe itself
  rather than relying on `WaitDelay`.
- A child that ignored TERM was gone after the group KILL, and `pgrep` found no
  process left.

The probe is not committed. The build's unit 1 turns each of these findings
into a Go test of the harness.

## The build, tk-a5mwcic.12, in units

1. **The harness.** `tools/shelltest`: selecting the files, running one file
   as the tables above describe, and building the fake gc once, with a Go test
   for each behavior in the table. One of those tests starts a child that
   ignores TERM. Another kills the test binary while a file is silent and
   checks that the file's group ends.
2. **The affected subset in Go,** with tk-a5mwcic.4's rule and the table tests
   that take over from tools/run-tests.test.sh's subset cases.
3. **The callers.** tools/test.sh's shell kind runs
   `go test ./tools/shelltest -timeout 0 -args -all` or `-affected BASE`.
   tools/test.sh passes `-parallel` as half the cores, which the runner
   defaults to today, unless the caller gives its own. The Makefile's
   `RUN_TESTS_FLAGS` becomes `SHELLTEST_FLAGS`. tests.yml's two suite jobs pass
   `-parallel` with every core, and `-json` to a file that the job prints as
   text and uploads. suite-time.sh reads that file, and its test moves with it.
   tools/mutant.sh runs the harness as above. The renames in call 5 happen
   here, and the comments that name the runner change with them, in
   test-harness.sh, fakegc's doc and tools/test-floor/refuse.sh. The Go tests
   that quote `pkill -f 'tools/run-tests.sh'` as a sample command, and the
   board and epic fixtures that record text naming it, stay as they are,
   because they are data.
4. **Parity, then the deletion.** On one tree, run the old runner and the
   harness over every file, and over the affected subset of one base. Compare
   each file's verdict and record the comparison in the build's PR. Any
   difference has to be explained, and the only expected one is call 1's
   retry. Then delete tools/run-tests.sh and tools/run-tests.test.sh.
5. **The docs.** AGENTS.md's runner rule, docs/testing.md,
   docs/review-correctness.md and services/gctk/README.md, as above.
6. **The suites the record shows failing under load:** doctor-parallel-reads,
   doctor-budget, review-workspace and demo-engine-lib. Each is made to pass
   under a loaded host. Its timing assumption is found and removed, not given
   more time. This unit is needed only if call 1 stands.

## Constraints kept

- The harness keeps and replays no logs, and reads no file's output format to
  count checks or skips (*How the harness runs a file*).
- The scope is gc-toolkit's own test files. Other rigs' tests are untouched.
- Each shell suite stays shell (docs/testing.md, rule 2). The harness runs
  them and rewrites none of them.
- No test reaches the live city. The floor, the cleared variables and the fake
  gc move into the harness unchanged.
- `make test`, the affected run and CI give the same verdict on the same tree,
  with the one difference call 1 names, and unit 4 checks it before the
  deletion.
- CI still shows each file's time (call 3), which tk-a5mwcic.2 relies on.
