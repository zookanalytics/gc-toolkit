---
name: Gas City search for the lesson scenarios' checks (tk-zlot608.26)
description: What Gas City and bd provide toward the surface the checks add beyond the design's own search, with upstream citations. It covers the model of a class whose agents name none, the outcome an exec order declares, one pass at a time, the stamp on a judge's repair task and an observation filed once. It adds the promptfoo behaviors measured that changed how a check runs. Read it to review gctk scenario run, gctk scenario list and the lesson-scenarios order.
---

# Gas City search for the lesson scenarios' checks

The design's search ([../tk-zlot608.22/gas-city-search.md](../tk-zlot608.22/gas-city-search.md))
covers the `lesson-scenarios` order, its trigger and its timeout, the model an
agent's own option defaults name, and the one store every run writes to. The
build adds a read of a provider's model, the outcome a pass declares to the
order, a lock, the `scenario_repair` key on a judge's repair task, and a filing
of observations from gctk. This is the search behind each.

Searched in `gastownhall/gascity` main at 853f0cccdb92 (2026-12-29), read from
the `upstream` remote of the city's checkout of Gas City, and in the help of the
bd the city runs.

## What each need found

**The model of a class whose agents name none.** No agent of the `polecat`
class names a model, so its runs take its provider's. `gc config show --json`
carries each provider as the city declares it, before Gas City merges the
builtin profile it inherits from: on 2026-12-29 `claude-rc` named no model
there. `gc config explain --provider <name> --json` prints the merged spec, and
its `resolved.option_defaults` names the model a session starts with
(`newConfigExplainCmd` and the JSON keys in `cmd/gc/cmd_config.go`). There
`claude-rc` resolves `claude-opus-5-5` through its builtin ancestor `claude`.
`promptfoo/launch.sh` starts a run on that same key, so gctk reads it the same
way, once for each provider (`ClassModel` in `services/gctk/internal/gascity`).

**Say that a pass left work.** Gas City logs an exec order's output only when
it exits non-zero (`dispatchExec` in `cmd/gc/order_dispatch.go`), so what an
exit-0 run printed is gone. An exec order declares the work it did not do in the
per-run file Gas City names in `GC_ORDER_OUTCOME_FILE`: `skipped` when nothing
it exists to do ran, and `partial` when some of it did, with each scope left and
why (`ExecOutcomeFileEnv` and `DecodeExecOutcome` in
`internal/orders/exec_outcome.go`). Gas City records it as an `order.skipped`
event (`recordOrderOutcome` in `cmd/gc/order_outcome.go`, with
`OrderSkippedPayload` in `internal/events/order_payloads.go`). A pass
declares through that file, as the pack's `queue-priority.sh` does: a skip when
another pass holds its lock, and each scenario it left due when it reached its
deadline.

**One pass at a time.** Gas City dispatches an order again only once its last
dispatch has closed (the design's search). `gc order run <name>` runs an exec
order's script directly, past its trigger ("Execute an order manually, bypassing
its trigger conditions", `newOrderRunCmd` in `cmd/gc/cmd_order.go`), and a
person can run `gctk scenario run` too. Either can start a pass while the
order's pass runs, and both would run what the store says a check owes. Neither
Gas City nor bd locks a command's run, so a pass holds a flock in the city's
`.gc/runtime/packs/gc-toolkit`, as `gctk distiller start` and `gctk mail notify`
hold theirs. A pass that finds it held ends at once.

**Find the open repair of a scenario's judge.** A pass files one task to repair
a judge that failed its proofs, unless one is open. bd's listing matches a
metadata value (`--metadata-field`), which gctk's ledger selects by a declared
key, so the task carries `scenario_repair=<scenario>`, as a failure's tracker
carries `failure_key`. bd's `--external-ref` names an issue in another tracker
("'gh-9', 'jira-ABC', Linear URL", `bd create --help`), not a key a pass looks a
bead up by. A title matches by its words, and anyone can edit it.

**File an observation once.** An observation is filed once for each provenance
and category ([feedback-learning.md](../../docs/feedback-learning.md#the-observation-bead)).
bd holds no unique constraint on a metadata value, so a filing reads the store
for a bead with the same provenance and category before it creates one, as the
shell's filers do. The pass's lock keeps two passes from both missing the
other's filing.

## Tools beside Gas City

promptfoo runs each eval and keeps its results. The design finished a check
with promptfoo's own reruns, and measurement on stand-in stores against
promptfoo 0.128.0 on 2026-12-29 refused them:

- `promptfoo eval --resume <id>` ran every scenario's unfinished tests, because
  the eval keeps its provider filter and not its `--filter-pattern`.
- `--filter-failing-only` and `--filter-errors-only` ran the picked tests on
  every provider unless `--filter-providers` was given again, and a filter that
  matched nothing still wrote an empty eval.

So each run a check owes is a new eval of the scenarios and the side that owe
it, with `--repeat` set to the count owed, which counts a killed eval's
finished results the same way. An eval killed at concurrency 1 lost every
result, since grading waits for the end there, and at the suite's concurrency
of 4 the results finished before the kill stayed. promptfoo retries an exec
provider's error 3 times before it records the run as errored. `promptfoo
export eval` printed "WAL checkpoint incomplete before closing database" on
stdout after the eval's JSON when other exports held the store's database, so
the adapter reads the first JSON value printed.
