---
name: Gas City search for reading live runs' steps together (tk-q0c2kv7.3)
description: The bd and Gas City primitives searched for reading the steps of many live runs in one read, what the chosen one covers, and the bd read cost the change works around, with its source fix. Read it when reviewing gctk's many-id dependents read or waits' stepsOf, as AGENTS.md asks of a change that grows the store adapter or accommodates Gas City.
---

# Gas City search for reading live runs' steps together

waits' readFlight tells each live run of a bead whose own row does not settle
it, and the board reaches it on each rebuild. It read each run's steps with its
own `bd list --all --metadata-field gc.root_bead_id=<root>`, one after another.
This change reads every such run's steps in two reads whatever the number of
runs. It grows gctk's store adapter by one read shape, a dependents read of
many ids (`gcbd.Store.DependentsOfEach`), and adds no script, service, order,
key or state. The searches below were made at bd 1.4.2, the city's bd on
2027-01-01, and Gas City upstream main 3ee2dec663 (committed
2027-01-01T08:32:12Z).

## Read the steps of many runs in one read

**Covered: `bd dep list <id>... --direction=up --type tracks --json`.** bd's
help for dep list says "Multiple IDs can be provided for batch dep listing"
(`cmd/bd/dep.go`, `depListCmd`, beads v1.4.2). Gas City's pour wires a tracks
edge from each non-root step of a graph.v2 run to its root, in the block of
`internal/molecule/graph_apply.go` commented "Connect non-root steps to the
root via a non-blocking "tracks" dependency, so the workflow's beads stay
reachable from the root in the dependency graph". So the beads that track a
run's root are its steps, with each row's status and whole metadata, the step
marks among them.

Searched and not covering the need:

- `bd list --metadata-field`. It is repeatable, but bd ANDs the values
  (`bd list --help`), so one list read cannot select the steps of several roots.
- `bd list --has-metadata-key gc.root_bead_id --all`. It selects every step of
  every run ever poured, closed ones included, and grows with the store.
- `gc bd sql`. A read through SQL works, but the operator questioned the board
  reading the store through SQL on PR #1887, and the dep list read makes it
  unneeded.

Two gaps the edge leaves, and how the change meets them:

- The edge is not wired to a single-step workflow's finalizer (the same block's
  `singleStep` skip), nor to a member Gas City adds to a run after its pour,
  such as a review loop's iteration. The change reads open steps from the live
  beads that carry a root instead, which a pass holding every live bead answers
  from its rows. Only a closed such member is left out. A census of a copy of
  the tk store on 2027-01-01 found 800 steps with no tracks edge onto their
  root, all closed, and none carrying `first_reaction`, `work_gate` or
  `validating_closer`. A formula that put a mark inside a loop body would
  break that. `stepsOf`'s comment in services/gctk/waits/work.go names it.
- For an id it cannot resolve among many, bd on the city's server store skips
  it with a stderr warning and exits 0, measured live on 2027-01-01 with a
  made-up id beside a live root, and a proxied server refuses the whole read
  (`runDepListProxiedServer` in `cmd/bd/dep_proxied_server.go`). The fake gc
  follows the city's answer, and its contract test pins the batched read of ids
  that all resolve, because its scratch store runs a proxied server.

## The bd behavior the change works around

Each per-run list read cost the Dolt server about 1.0 to 1.2 CPU-seconds on a
copy of the tk store on 2027-01-01, whatever it returned (2 to 9 rows). In beads
v1.4.2, `bd list --json` reaches `issueops.SearchIssuesWithCountsInTx`
(`internal/storage/issueops/search_counts.go`, through
`internal/storage/uow/issue_reader.go`), whose `runSearchQueryInTx` calls
`sqlbuild.SearchCountsSQL` (`internal/storage/sqlbuild/counts.go`) with no ids.
In that predicate form the labels, dependencies and comments subqueries carry no
id bound, so each `GROUP BY` runs over its whole table on every read
(tk-lugqf56). The reason bd gives is `SearchCountsSQL`'s comment: it filters the
main table inside a derived subquery so that "the joins now drive off the
already-narrowed set". That does not hold on this store, since a read of 2 rows
costs what a read of 9 does.

The fix at the source is upstream beads PR #8535 (merged as 5bf9bd7da9), which
answers a list ids-first so that every aggregate subquery is bounded by the
page's ids. Its production change is four query files, +328 and -72 lines:
`internal/storage/domain/db/issue_search_counts.go`,
`internal/storage/issueops/ready_work_counts.go`,
`internal/storage/issueops/search_counts.go` and
`internal/storage/sqlbuild/counts.go`. The whole PR is +3,581 and -86, the rest
being tests, a conformance contract, benchmarks and build files. No release
carries it. Bringing it to the city is Gas City's and waits in the gascity rig as
gc-2a9zzf.

Measured on that copy, three rounds each, at a host load of 160 to 235:

| read | server CPU-s | wall s |
| --- | --- | --- |
| the four per-run list reads, one after another | 3.95 to 4.65 | 5.1 to 17.7 |
| one dep list over the same four roots | 0.13 to 0.16 | 0.28 to 0.58 |

For each of the four roots, the batched read returned the ids the per-run read
returned. The source fix makes each small list read cheap, but would not change
how many reads a rebuild makes, and this change stands on the dep list read
whether or not it lands.
