---
name: Gas City search for accepting the census-owner-liveness warning
description: The record AGENTS.md asks of a change that accommodates Gas City, for tk-jeo36kf's census-owner-liveness entry in doctor/accepted.toml. It covers what was searched for, the reason Gas City gives for the check, that reason tested against this city's ledger and stores, what the entry hides, and the fix at the source with the finding that carries it. Read it to judge the entry, or to take the entry out once Gas City checks only a city's own owners.
---

# Gas City search for accepting the census-owner-liveness warning

Gas City is read at upstream main 3c70df0574 (2026-12-31T00:38Z). A path with no
repository named is Gas City's. The check's file,
`cmd/gc/doctor_census_owner_liveness.go`, has not changed since 5fc73ff70b added
it (Gas City's PR 4348, 2026-07-18). The gc the city runs, built at the fork's
commit b144e85f40 (2026-12-27), carries the same file.

## The behavior the entry accommodates

The `census-owner-liveness` check (`censusOwnerLivenessCheck`) reads
`test/test-resources.toml` in the city and in each rig that is not suspended
and has a path (`Run`). For each `owner_bead` the ledger's rows name, it opens
the bead store of that city or rig and looks the bead up, and it reports a bead
the store does not find as a dangling owner (`scanScope`). It reports at
warning, never at error, and it never changes the ledger. Its fix hint is
"re-point the ledger row's owner_bead through council review (see TESTING.md),
or fix bead store access and rerun gc doctor".

The entry names the check, and `gctk doctor run` accepts a failing result by
its name whatever it says (`measure` in this repository's
`services/gctk/doctor/doctor.go`). The
check gives one result for the city and every rig together, so the entry
accepts all of it.

## Searched

- **A setting that quiets the check.** `DoctorConfig`
  (`internal/config/config.go`) holds the worktree size lines,
  `nested_worktree_prune` and local checks (`[[doctor.check]]`), which add a
  check and quiet none. Not covered.
- **A flag.** `gc doctor` takes `--fix`, `--verbose`, `--json`,
  `--check-timeout` and `--check` (`newDoctorCmd` in `cmd/gc/cmd_doctor.go`),
  and none of them mutes a check. Not covered.
- **The check's own skip.** `Run` passes over a rig that is suspended or has no
  path. Suspending the gascity rig would stop its work and hide each of its
  other checks. Not covered.
- **The ledger.** Clearing or re-pointing the rows' `owner_bead` on the fork
  would make the fork carry a change to upstream's file through every sync,
  and would rewrite upstream's correct rows. Not taken.

So the city accepts the warning in the pack's accepted file, as it does for
the file's other entries
([tk-1tfzr71.158's search](../tk-1tfzr71.158/gas-city-search.md#doctoracceptedtoml)).

## The reason Gas City gives, tested here

Gas City gives its reason in the commit that added the check, 5fc73ff70b (PR
4348). The check "reads resource-census `owner_bead` references, and reports
dangling bead IDs as advisory warnings", so that it "can surface ledger drift
without making `gc doctor --json` fail by itself". Its doc comment says it
detects ledger rows "whose owner_bead no longer resolves in the scope's bead
store". So a dangling owner stands for a bead that was in that store and went
away, and the reason holds where the ledger's owners were filed in the store the
check reads.

That does not hold for this city. Measured on 2026-12-31:

- **Every owner is upstream's.** The gascity rig's checkout, at the fork's main
  bfa3e9c20c (2026-12-30T01:39Z), carries `test/test-resources.toml` with no
  difference from upstream main's (`git diff upstream/main HEAD`). Its 63 rows
  that name an owner name 8 beads, and all 8 carry the prefix `ga`
  (`grep -o 'owner_bead *= *"[^"]*"'`, counted by id and by prefix). The
  city's 7 stores use other prefixes (`gc rig list --json`), the gascity rig's
  being `gc`. So no store here holds one of the 8: they are beads in upstream's
  own store.
- **The check reads all 8 as dangling.** `gc doctor --json --check
  census-owner-liveness` at 01:34Z reported "found 8 dangling owner_bead
  reference(s) in resource-census ledgers", at warning, all 8 in the gascity
  rig.
- **Every run warned.** The doctor order records each run as a
  `gc-toolkit.doctor.ran` event. All 43 completed runs the event log keeps,
  from 2026-12-23T18:12Z to 2026-12-30T22:34Z
  (`gc events --type gc-toolkit.doctor.ran --since 480h`), list the check
  failing. The newest gives its first failure as 2026-12-12T06:20:36Z and its
  streak as 146 runs, so it has failed in every run since then.
- **The ids move with upstream.** The 5 owners the check named on 2026-07-27,
  in gc-ddvrx's description, are none of today's 8. Upstream re-points its
  rows: 2068171b4a (PR 6262, 2026-09-11) moved the rows off "nine deleted or
  unsuitable historical owner beads" so that `gc doctor` "can resolve a real
  owner instead of escalating a dangling reference", which is the check's
  reason holding where the owners live. Each sync brings such changes here, so
  no fixed set of ids could be accepted in place of the check.
- **Only the gascity rig has a ledger.** No `test/test-resources.toml` exists
  in the city's directory or in any other rig's.

## What the entry hides

The entry accepts the check's whole result, so it also hides what the check
would report as a live problem here.

- **A missing owner of the city's own.** That needs a ledger row whose owner is
  one of this city's beads. The fork keeps upstream's ledger as it is. Its rows
  equal upstream main's today, and its sync record of 2026-10-15 says the fork
  adds no `[[medium]]` or `[[reviewed_hermetic_body]]` rows
  (`engdocs/contributors/upstream-sync-2026-10-15.md`, "Regenerated
  artifacts", in the gascity rig). No other scope has a ledger. So no such row
  exists today, and every owner the check has named here was upstream's: 5 on
  2026-07-27 (gc-ddvrx's description), 8 on 2026-08-10 (its commit) and 8 now.
  A fork PR that adds such a row shows it in that PR's census
  growth report, which the fork's CI writes for each pull request to main and
  which labels any added policy row POLICY-ROW, `owner_bead` included
  (`TESTING.md` and `.github/workflows/census-growth.yml` at the fork's main,
  whose newest run was on 2026-12-30). While the entry stands, nothing reports
  that owner going missing afterwards. One missing owner leaves a test-debt row
  whose owner does not resolve, and no work or data is lost.
- **A scope the check cannot read.** The check reports a scope as skipped, in
  the same result, when its ledger does not load, its store does not open, or
  looking an owner up fails for a reason other than the bead being absent
  (`scanScope`). `rig:<rig>:beads` (`RigBeadsCheck` in
  `internal/doctor/checks.go`) opens each rig's store and pings it, and
  reports a store that does not open or does not answer on its own, under a
  name the entry does not accept. The other two skips stop the check reading
  a ledger's owners, which matters only for an owner of the city's own, the
  case above.

## The fix at the source

Gas City would judge only an `owner_bead` in a namespace the city owns: the
city's HQ prefix and each rig's effective prefix, with an id matching when it
begins with one of them and a dash. The city's fork carried that fix from
2026-08-10 (gc-ddvrx, fork commit dde42f218). It was 94 lines added and 9
removed in the check, and 275 lines added in its tests.

The fork's upstream sync of 2026-12-11 stopped carrying it. Its record lists
gc-ddvrx under "Shed on the operator's ruling (2026-12-11)", a table of commits
"the operator chose to stop carrying", and gives its residual risk as "the
check goes yellow on the gascity rig until gc-toolkit's `doctor/accepted.toml`
accepts it" (`engdocs/contributors/upstream-sync-2026-12-11.md` in the gascity
rig). So on that ruling the fork carries no fix, and the city answers the
warning in its own configuration with this entry.

Gas City's tracker holds no report of it. Searches on 2026-12-31
(`gh search issues --repo gastownhall/gascity --include-prs`) for
"census-owner-liveness" and for "owner_bead fork" found none. The upstream
finding tk-50x2t4m carries the fix, in the operator's list of upstream
findings, and whether it goes upstream is the operator's call. The entry comes
out once a Gas City build that holds the fix runs here.
