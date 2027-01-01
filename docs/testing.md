---
name: Testing gc-toolkit — where a behavior is tested and what stands in for gc
description: Use when you write or change a gc-toolkit test, decide whether a behavior's test belongs in Go or in a shell suite, put a suite on the compiled fake gc or teach the fake something it lacks, run the fake's contract test against the bd the city runs, check a change against the real gc in a throwaway city, or prove a case fails without its change by running it against the pre-change code or a mutant.
---

# Testing gc-toolkit

A behavior is tested where its code lives. A rule in gctk is tested in Go, in
one process. A rule still in shell is tested in its shell suite, and what stays
in shell is tested at its command line against the compiled fake gc, which
answers gc's command line the way bd and gc do.

## Scope

**Mandate.** How a gc-toolkit test is written: where a behavior's test lives,
what a test at a script's command line covers, what stands in for each outside
system and what holds it to the real one, how a test reads the state it asserts
on, when a check runs the real gc in a throwaway city instead, and how a case is
proved to fail without its change.

**Boundaries.** The repository's two test commands, `make test` and
`make test-affected`, are the [Makefile](../Makefile)'s, and
[tools/test.sh](../tools/test.sh) says what each runs. How the shell suites are
run in parallel, which of them a change selects, their parts and their time
limits are [tools/run-tests.sh](../tools/run-tests.sh)'s header. What a CI
check runs is [.github/workflows/tests.yml](../.github/workflows/tests.yml).
The rules a gctk domain follows as it moves out of shell are
[gctk-architecture.md](gctk-architecture.md#the-rules-a-domain-move-follows),
and which code is retired, with its tests, is
[built-once-target.md](built-once-target.md). What a throwaway city holds, and
how it is built, run and torn down, are
[tools/scratch-city.sh](../tools/scratch-city.sh)'s header and help.

## Where a behavior is tested

1. **A rule in gctk is tested in Go, in one process, against the adapters'
   fakes.** Its test starts no process: no `os/exec`, and no stub `gc` on PATH,
   so a case costs microseconds. An adapter's own tests are the exception,
   because they start the real tool to pin what the adapter's fake stands in
   for, and so are the verbs the
   [Debt section of gctk-architecture.md](gctk-architecture.md#debt) names
   until they stand behind adapters.
2. **A rule still in shell is tested in its shell suite until it moves.** When
   it moves into gctk, its shell cases leave with the shell and its Go test
   takes their place. A suite is not rewritten in Go while its script stays in
   shell: a Go test that runs the script pays the same process starts, and a Go
   test of a Go copy of the rule would test a second copy.
3. **What stays in shell is tested at its command line**, against the compiled
   fake gc. That covers a script no move reaches yet and a bridge a moved
   domain keeps for its callers.

## What a command-line test covers

- the script's arguments: each flag, and the usage errors;
- its exits: one case for each distinct exit path;
- the output its callers read, such as a formula step or a prompt;
- the calls it makes, read from the fake's record of them;
- its use of the host's tools, which is why the shell suites also run on macOS;
- what only the shell process does: traps, signals, locks, time limits and
  cleanup.

A command-line test does not walk a rule's table of cases. That table belongs
to the rule's Go test once the rule moves, and until then it stays in the shell
suite.

## The fakes

What stands in for each outside system in a test:

| Outside system | What stands in for it | What holds it to the real system |
|---|---|---|
| The bead store, and the other gc verbs a script calls | The compiled fake gc, [services/gctk/internal/gcbd/fakegc](../services/gctk/internal/gcbd/fakegc/doc.go), on PATH as `gc` | Its contract test, which runs the same calls against the fake and a scratch store of the bd the city runs |
| GitHub | The recorded responses the harness's gh stub serves | Nothing yet |
| git | Real git in a scratch repository, and in a suite on the shared harness, the harness's git stub | git itself, and nothing yet for the stub |
| The host's processes | gctk's host adapter fake, in Go | The host adapter's own tests, which start real processes |
| Time | The bubble clock of `testing/synctest`, in Go | Go's testing package |

## The compiled fake gc

The fake keeps the store's state in files and keeps bd's rules over it, such as
one dependency per pair of beads, metadata values typed as bd types them, and a
create refused whole when a dependency it names is missing. Its package doc,
[doc.go](../services/gctk/internal/gcbd/fakegc/doc.go), lists the verbs it
answers, the store files, the fault settings, and where it departs from bd.

A shell suite reaches it through the shared harness,
[assets/scripts/test-harness.sh](../assets/scripts/test-harness.sh):

1. Source the harness and call `harness_init`, which puts the fake on PATH as
   `gc`, beneath it the test floor, and exports the settings the fake reads.
2. Set the state the case starts from: rows with `store`, or a row at a time
   with the fixture writers `brow`, `bset` and `bunset`, edges as lines in
   `$STUB_DEPS`, and a fault, such as a failed list or a refused update, as a
   `STUB_*` setting. Another writer's change that lands between two of the
   script's calls is a program the fake runs before the call it names
   (`STUB_HOOK_AT` and `STUB_HOOK`), and another process that runs at each
   moment a write leaves, such as the deferred-dispatch order's pass, is a
   program the fake runs after each write that lands (`STUB_AFTER_WRITE`). A
   script that acts in more than one store, such as two rigs' stores, gets a
   store per rig: `harness_store <path>/.beads` for each rig the rig list
   `STUB_RIGS` names. The fake acts in the store gc would pick for each call,
   and the readers and writers in the store a call naming the bead would act
   in.
3. Run the script under test.
4. Assert on the state that results, through the harness's readers (`meta`,
   `bstatus`, `bassignee`, `bprio`, `bpoured`, `bparents`, `notes`, `bfield`,
   `bedges`, `bonto`, `bedge`, `brecord`, `bcomments` and `bids`), on the calls
   the script made, in `$STUB_GC_LOG`, and on a JSON answer the script printed,
   through `json_get`, `json_get_strs` and `json_get_ids`, which read it in
   bash.

A test sets state and asserts on state and calls. It does not script a canned
answer for each call. A store file the fake cannot read or write ends the call
at exit 3 with a line naming the file, so a failed write never reads as one that
landed.

[tools/run-tests.sh](../tools/run-tests.sh) builds the fake once for a run that
has a suite on the harness, and a suite run by itself builds its own. Either way
it is built from the tree under test.

When a script needs a gc behavior the fake lacks, add it to the fake with a Go
test beside it, and a contract case when bd has a rule for it, rather than a
stub of the suite's own. A call the fake does not answer is refused, and under
tools/run-tests.sh the run that made it fails, whatever the script did with the
refusal ([its header](../tools/run-tests.sh) says why).

## Proving a case fails without its change

A case that pins a change fails without it. Run the case against the commit
with the change taken back out, the control, and against a mutant that breaks
the behavior the case names, with [tools/mutant.sh](../tools/mutant.sh). It
makes its tree with git and reads each case only from a run that built and ran
it. Its header gives its readings and the edits it refuses.

```bash
# The pre-change code: the paths the change edits, put back as the base has them.
tools/mutant.sh --control <a path the change edits> [--control <another>]... \
  'assets/scripts/<name>.test.sh#<text of the case's label>' '<package dir>#<TestName>'
# A mutant: a copy of a file with the behavior broken, made outside the tree.
tools/mutant.sh --mutant <path>=<the edited copy> [--mutant <path>=<another copy>]... <case>...
```

Name the code in `--control`, not the test, so the tree keeps the new case. A
case that cannot build against the pre-change code, such as one that calls a
function the change adds, is proved by a mutant of the commit that keeps the
function and removes the behavior. Make a mutant's copy with a replace that
must match once, such as a Python `str.replace` behind an assertion that the old
text occurs once, so a copy that changed nothing fails where it is made.

Name each case by its label, so that a kill by a neighboring case does not read
as this case's kill, and read the failure lines printed under each kill. When a
label survives, read the case beside the mutant's diff. A mutant the case should
see shows a weak case, and a mutant that changes no behavior is an equivalent
one.

Choose each mutant from the behavior the case names. Where that behavior
includes one of these, a mutant of that part has found a case here too weak to
hold it:

- a write the change keeps, or a guard a design adds;
- a variable slot, or a term of a compound guard, including a term a rewritten
  expression kept;
- one stub call failing alone, or how a list accumulates;
- a guard a port translates into the new form's weaker test;
- a comparison loosened with an exemption, whose mutant takes the opposite
  polarity and exempts the other side.

A case that proves a re-run is safe changes the world between the runs. A port
can be proved against the code it replaces by running both over every live row
and comparing the answers.

## Ways a case here has passed for another reason

Each of these has made a case pass, or a proof read as one, for a reason other
than the behavior the case names. tools/mutant.sh does not fall into the first
two groups, and its header says what it does in their place. The rest are in how
a case, a stand-in or a mutant is written, and each says how to pin it.

**A tree that is not the code it seems to be.**

- A tree copied by hand lacks what the harness needs, such as services/gctk,
  go.mod and go.sum, or a fixture directory such as orders/, so every case fails
  and the run reads as a kill. Without tools/test-floor, tools/run-tests.sh runs
  nothing and exits 2 with no FAIL line, which a count of FAIL lines reads as a
  pass. A suite copied alone keeps a HERE that points at the copy, or misses a
  library it sources.
- `git show <rev>:<file> > <file>` makes a new file without the file's mode, so
  an executable script comes back unexecutable.
- `go test -overlay` applies nothing, and says nothing, when a key spells the
  file's path otherwise than go's working directory does, as `/var/folders` and
  `/private/var/folders` do on macOS. It also misses a build that a test starts
  itself, such as a test that builds gctk.
- An edit made to a file while a loop copies the working tree enters the copies.

**A run that tests nothing.**

- A mutant that changed nothing, or changed a line beside the one meant, reads
  as one that survived.
- A mutant that does not build reads as a survivor where a run counts `--- FAIL`
  lines, and as a kill in a suite whose harness turns a failed build into a
  failed case, as a suite that builds gctk does. A table of mutants read with
  `IFS='|' read` splits a Go condition's `||`, so those mutants do not build.
- A panic in an earlier Go test ends the package's run before the case named
  reports.
- A count of FAIL lines reads a suite that crashed under `set -e` as clean.

**A reading that needs a second look.**

- A mutant inside a block that a copies-identical check fences is killed by that
  check, not by the case under test. The label of the case that killed it shows
  which.
- A rename mutant that appends letters to the old name survives a pin that
  matches a substring. A rename mutant must not contain the old name.
- Unrelated mutants that all fail one shared case show that the case flakes, and
  the flake fakes their kills. Read each mutant's first failure line. A mutant
  whose kill count changes with a random input, such as a shuffled order, needs a
  fixed seed or several runs before its reading means anything.
- Mutants that each drop a whole sentence can all die while a pin misses the
  clause a change rewrote. Make a mutant that puts back only that clause's old
  wording.

**A case or a stand-in that passes for its own reason.**

- A text helper built on `grep -F` reads a needle with a line break as a list of
  patterns, as POSIX defines one, so a needle of two lines passes when either
  line appears. One that opens with a line break, as a needle that pins a line's
  start does, passes on any text. Match a needle with the shared harness's
  `contains`, or its `has` and `hasnt`, rather than a helper of the suite's own.
  A suite that writes its own stubs sources assets/scripts/test-harness.sh for
  them and runs no harness_init.
- A stub that logs its arguments joined, with `"$*"` or `printf ' %s' "$@"`,
  passes a call whose arguments are split or joined wrongly, under a grep of the
  log and under an equality check alike. Log one argument per line, or each in
  brackets with `printf '[%s]' "$@"`, and mark where each here-document body
  starts and ends.
- A stub that parses a flag and drops its value leaves the value unpinned. Log
  the arguments and assert the literal value.
- A stub's setting named like a variable of the code under test is read by that
  code. Give a stub's settings names the code does not use.
- A stub that always answers with both a matching and a non-matching row cannot
  pin the filter that tells them apart. Add a variant that answers only the
  non-matching row.
- A stub that answers a field whether or not the query asks for it cannot catch
  code that stops asking. Answer a field only to a query that names it, as
  GraphQL does.
- A suite that answers its runs through assets/scripts/run-lib.stub.sh never
  calls the reader the script passes it, so a mutant that drops the reader's
  `--db` pin or its `"$@"` passes every case. One case that runs the real
  run-lib.sh through the suite's fake gc reaches the reader.
- A stub that ignores TERM does not kill a mutant that drops `timeout -k`,
  because timeout still returns 124 once the child ends. Only an assertion on the
  time the run took kills it.
- A cost condition, such as a read that runs only while some row exists,
  survives a `true ||` mutant unless a case counts the calls. Log each call's
  arguments and count them.
- A case that reaches a gc verb the compiled fake does not answer passes on the
  fake's refusal when it checks only that the call failed. tools/run-tests.sh
  fails such a run.
- An earlier refusal that depends on the environment, such as one on a GC_RIG a
  session sets and the runner clears, answers the case before the guard under
  test does. Assert the guard's own message.
- A check over every item of an empty list passes, including one whose list came
  from a process substitution that failed. Assert the count of items too, and
  prove it with a mutant that removes every item.
- A case passes on what it set up when it reads an id from the very output under
  test, when its fault stand-in prints part of an answer, or when a case meant to
  see a bead closed never reads the close back and so tests an open bead. Read
  the state back through the harness's readers.
- A case inserted between another case's run and that case's checks changes
  what the checks read. Keep each case's run and its checks together.
- Fixtures that already stand in the order the code is meant to produce, such as
  ids that sort as strings, let a case about order pass without the code's own
  ordering. Give the fixtures in another order.
- A refinery-test-lib.sh fixture prepared over a branch cut from a main that has
  not moved gives a head equal to the branch tip, so an assertion that nothing
  was pushed, or that the head was, holds whatever the code does. Move main
  first and assert that the head is new.
- An absence pin, such as a grep that a config line is not set, owes cases that
  must still pass beside the ones that must fail: a sibling key that shares the
  prefix, and a commented-out line, with spacing variants among the cases that
  must fail.
- A port that turns `raw=$(probe)` into a file read turns `[ -z "$raw" ]` into a
  file test, and a redirect always makes the file, so only `[ -s <file> ]`
  refuses an empty answer.
- `${VAR:-x}` gives an empty input its default, so a case named for an empty
  input tests the default. `${VAR-x}` keeps the empty value, and a mutant that
  only the empty input catches proves it.
- An assertion after the last of several runs, with a reset between them, checks
  only the last run. Assert after each run, and prove it with a mutant that
  breaks an early run.
- A status set inside `$(...)` is lost with the subshell. Set it in the shell
  that reads it.
- Two cases that share a fixture directory name under `$TMP` collide, and on
  macOS's case-insensitive disk so do two names that differ only in case.
- In Go, `strings.Contains(err, root)` passes on any error that quotes a fixture
  id that is a word of the message. Compare the whole message, or a phrase only
  the guard writes.
- The fake gc runs `STUB_HOOK` before any call whose arguments, joined, hold the
  text `STUB_HOOK_AT` names. A hook keyed on a bead id also fires for a call
  that names a longer id beginning with it, such as the id's `-1` successor, and
  a hook meant to land inside one call lands before the next call that names the
  bead. Key a hook on text that only the one call carries.
- In the board's web suite, an assertion about a settled promise needs the
  microtasks flushed first.

## No jq in new test code

New test code starts no jq. The fake gc answers in Go, and a shell test reads
the state it asserts on through the harness's readers, which ask the fake. Test
code that already starts jq, such as the harness's gh stub and many suites,
keeps it until that code is rewritten, and a suite that moves onto the fake
stops starting jq of its own. jq stays in the shipped scripts until their logic
moves into gctk.

## The contract test

`TestContract` runs each bd call the fake models against the fake and against a
scratch store of the bd the city runs, and compares the exit, the answer and the
state each leaves. It needs bd and dolt on PATH, so it runs only when asked:

```bash
cd services/gctk && GCTK_STORE_ACCEPTANCE=1 go test ./internal/gcbd/fakegc -run TestContract -v
```

Run it with every change to the fake, and whenever the bd the city runs
changes. When a bd release changes a rule a case checks, that case fails in the
next run, whatever change that run is for. A case it fails is a difference
between the fake and bd: change the fake to bd's rule, or, where a suite still
depends on the fake's own rule, list the difference in the fake's package doc.

The store-acceptance check
([.github/workflows/store-acceptance.yml](../.github/workflows/store-acceptance.yml))
runs the contract test and the store acceptance cases on GitHub. It pins the
bd and the dolt it installs, so a change that moves the city to another bd or
dolt moves those pins in the same change.

## A check against the real gc

A fake stands in for what a script reads and writes. A behavior that shows
only once gc loads and runs a city needs the real gc. Such behaviors include a
pack's agents and orders as gc reads them, a sling routed to a pool and the
claim that follows it, and a session started, capped or compacted. So does the
difference a change makes to any of these between two refs. Check such a
behavior in a throwaway city, kept apart from the live city, which
[tools/scratch-city.sh](../tools/scratch-city.sh) builds from this checkout or a
ref of it. `tools/scratch-city.sh help` gives its use and what its teardown does
not reach. Remove the city when the check ends, with
`tools/scratch-city.sh rm <name>`.

## A Go test under the race detector and in any order

Both test commands run the Go tests with `go test -race -shuffle=on`, so a Go
test passes with the race detector on and in whatever order its package's tests
run. A test that fails only under the race detector, or only in some order,
shows a defect in the test or in the code it tests, and the fix goes there. A
failing package's output opens with the order's seed, `-test.shuffle <seed>`,
and `go test -race -shuffle=<seed> ./<package>` runs that order again.
`make test` also prints the Go tests' statement coverage, and nothing fails on
the figure.

## A test's time

Each PR's size comment shows what the PR does to the suite's time, beside main's
latest completed run ([suite-time.sh](../.github/workflows/suite-time.sh)), and
nothing in it fails a check or holds a merge. A limit on a test's time only ends
a test that hangs. The shell suites' time limits are in
[tools/run-tests.sh](../tools/run-tests.sh)'s header, and the limit on a case of
the board's web suite is in
[services/helm/web/vitest.config.ts](../services/helm/web/vitest.config.ts).
