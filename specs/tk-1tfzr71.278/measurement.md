---
name: Built-once target — the re-measure at f65a4b1794
description: The derivations behind docs/built-once-target.md at its baseline, main f65a4b1794, where stage 3 of the deletion schedule completed. It holds the baseline table, what moved since the 25cda8ace baseline, what the schedule and the shadow machinery hold at the baseline, and the counts behind what has no place in the built-once shape. Read it to check or re-derive a number the doc states.
---

# The re-measure at f65a4b1794

Stage 3 of the deletion schedule, the two lanes of migrations, completed when
tk-1tfzr71.25 landed on main as f65a4b1794 (#1838, 2026-12-14). Main had moved
on when this was measured, and no commit after f65a4b1794 up to 372a410458
changes the doc, `tools/measure.sh` or `tools/deletion-plan.tsv`. The doc's
rule is that a change completing a stage re-measures the baseline, and
tk-1tfzr71.278 carried it. Every number here was taken at f65a4b1794 unless its
row names another commit, and where a command names `$C`, it is f65a4b1794.
`tools/measure.sh` produced the tables, and each other count comes from the
command shown with it, run from the repository root.

The measurements before this one are in
[the stage-2 record](../tk-1tfzr71.95/measurement.md), at 25cda8ace, the
baseline this one replaces, and in [the first record](../tk-11l1ejh/measurement.md).
[What this record does not take again](#what-this-record-does-not-take-again)
names the doc's numbers that still come from there.

## The baseline table

```
$ tools/measure.sh f65a4b1794
lines at f65a4b1794

kind          lines
code         113421
flow           8958
text          11601
test         146356
docs          18871
tooling       17136
record       118331
generated      5370

subsystem      code     flow     text     test    total
gctk          63817      745        0    63713   128275
engagement    10921      479     4320    19295    35015
shared        10330      248        0    22539    33117
board         12439       57        0    15319    27815
review         3502      829     2830     6302    13463
work           2803     1336       18     6146    10303
merge          3247      495      101     4008     7851
doctor         2574       40        0     2775     5389
keeper         1059     1853      524     1598     5034
feedback       1051      998      688     1941     4678
patrol         1465      351       99     2720     4635
doctrine          0        0     3021        0     3021
config          129     1456        0        0     1585
unplaced         84       71        0        0      155
```

Runtime is code, flow and text: 133,980 lines. Pack weight adds tests: 280,336.
The doc's "human engagement" is the `engagement` row, the name component-model
§4 gives that workflow. The doc's rows, before it rounds them to 0.1k:

| Row | Runtime | Tests |
|---|---:|---:|
| work | 4,157 | 6,146 |
| review | 7,161 | 6,302 |
| merge | 3,843 | 4,008 |
| human engagement | 15,720 | 19,295 |
| board | 12,496 | 15,319 |
| patrol | 1,915 | 2,720 |
| doctor | 2,614 | 2,775 |
| shared glue | 10,578 | 22,539 |
| gctk | 64,562 | 63,713 |
| feedback | 2,737 | 1,941 |
| config | 1,585 | 0 |
| doctrine | 3,021 | 0 |
| keeper sub-pack | 3,436 | 1,598 |
| **total** | **133,980** | **146,356** |

The `unplaced` row is three paths that no `pre` or `post` rule in `measure.sh`
matches and no §4 row names as its path: the root's `Makefile` (43 lines) and `go.mod` (41),
which the tool counts as code, and `formulas/mol-first-reaction.toml` (71),
which it counts as flow. §4 describes that formula inside its row for `gctk
reaction`, whose path is `services/gctk`. The doc's table has no row for these
paths, so its rows sum to 133,825 of runtime and its total counts all 133,980.

```
git diff --numstat "$(git hash-object -t tree /dev/null)" $C -- Makefile go.mod formulas/mol-first-reaction.toml
```

Beside the pack are docs (18,871 lines), tooling (17,136), the record (118,331)
and generated files (5,370).

Component-model §4 has a row for 79 of the 98 runtime scripts under
`assets/scripts/`, which are the paths there that the tool counts as code. The
other 19, 3,909 lines, are placed by the `post` rules in `measure.sh`. The
largest are `bd-lib.sh` (535), `refinery-test-lib.sh` (495),
`self-review-check.sh` (449), `converse-entry.sh` (412) and
`learning-recurrence.sh` (265). Run at 25cda8ace, the same commands give the
stage-2 record's 114 of 140, with the other 26 at 6,381 lines.

```
s4() { git show $C:docs/component-model.md | awk -F'|' '/^## 4\./ {on = 1; next} /^### / {on = 0}
  on && $2 ~ /^ `[^`]+`/ {p = $2; sub(/^ `/, "", p); sub(/`.*/, "", p); print p}' | sort -u; }
code() { git ls-tree -r $C -- assets/scripts/ | awk -F'\t' '$1 ~ /^100/ {print $2}' \
  | grep -v -E '\.test\.(sh|ts|tsx)$|\.stub\.sh$|/testdata/|/fixture/|\.fixture\.json$|^assets/scripts/test-harness\.sh$|(^|/)README\.md$|\.toml$|\.json$' | sort; }
comm -12 <(s4) <(code) | wc -l; code | wc -l; comm -13 <(s4) <(code)
```

The gctk row is all of `services/gctk/`, because the `pre` rule that places it
comes before §4. §4 places each gctk verb it names in the workflow the verb
serves, such as `gctk pr` in merge, `gctk reaction` and `gctk mail` in
engagement, `gctk review` in review and `gctk memory` in feedback. By top-level
package, the row's five largest parts are:

| Package | Runtime | Tests |
|---|---:|---:|
| `internal/` | 29,210 | 21,750 |
| `pr/` | 11,593 | 16,235 |
| `review/` | 3,887 | 3,173 |
| `reaction/` | 2,647 | 3,956 |
| `memory/` | 2,393 | 2,122 |

```
git diff --numstat "$(git hash-object -t tree /dev/null)" $C -- services/gctk/ | awk -F'\t' '
  $1 == "-" || $3 ~ /\/dist\/|\/gen\/|(^|\/)package-lock\.json$|(^|\/)go\.sum$|(^|\/)\.gitkeep$|(^|\/)(README|PROVENANCE)\.md$/ { next }
  { split($3, p, "/"); d = (p[4] == "") ? "(top)" : p[3]
    if ($3 ~ /\.test\.(sh|ts|tsx)$|_test\.go$|\/testdata\/|\/fixture\/|\.fixture\.json$|\.stub\.sh$|(^|\/)vitest\.config\.ts$/) T[d] += $1; else R[d] += $1; D[d] = 1 }
  END { for (d in D) print d, R[d] + 0, T[d] + 0 }' | sort -k2,2nr
```

The command prints every package, and its rows sum to the gctk row's 64,562
and 63,713.

## What moved since 25cda8ace

```
$ tools/measure.sh 25cda8ace f65a4b1794
net lines from 25cda8aced to f65a4b1794

kind          lines
code          14307
flow          -4626
text           2125
test         -15365
docs            -35
tooling        1156
record        30995
generated     -1579

subsystem      code     flow     text     test    total
gctk          52559      481        0    53148   106188
doctrine          0        0      443        0      443
feedback        -89      115      297       19      342
unplaced         84       71        0        0      155
keeper          312     -219     -489      517      121
config            1    -1318        0        0    -1317
work          -1178       16        1    -2491    -3652
shared        -1605       32        0    -4069    -5642
engagement    -2718       37     1541    -5550    -6690
review        -4117    -1095      669    -5472   -10015
doctor        -4917       15        0    -6522   -11424
board         -8545        0        0   -11109   -19654
patrol        -5333    -1778     -241   -13159   -20511
merge        -10147     -983      -96   -20677   -31903
```

Pack weight fell by 3,559 lines, or 1.3%: runtime rose by 11,806 and tests fell
by 15,365. gctk grew by 106,188 lines, and merge, patrol, board, doctor and
review fell by 93,507 between them. The distance to the built-once estimate
fell from 220,395 to 216,836.

Two things make a row of this table differ from the difference of the two
records' baseline tables:

- The tool's rules changed. The rules that placed seven paths deleted between
  the two commits went with them, so the tool at f65a4b1794, run at 25cda8ace,
  places those paths by the rules that come after. `agents/dog/` (86 lines)
  falls from patrol to engagement, and `file-warrant.sh` with its test (362
  lines, patrol), `pr-status-label.sh` with its test (907, merge) and
  `takeaway-settled-pairing.test.sh` (138, engagement) fall to shared. Every
  kind and every other row is as the stage-2 record printed it.
- This table places a path present at both commits by §4 at f65a4b1794. §4
  moved six such paths from work to shared in between: `rig-checks.sh`,
  `work-lib.sh`, `work-setup.sh` and `work-submit.sh`, with the last two's
  tests, 2,812 lines at 25cda8ace. This table's work and shared rows show
  those paths' own changes, and not the move.

So work falls here by 3,652 where the two records' work rows differ by 6,464,
and shared falls by 5,642 where they differ by 1,423.

Stage 3's landings, net lines by `measure.sh <commit>^ <commit>`, in the order
they reached main. A bead belongs to stage 3 when the doc's stage 3 table named
it at any first-parent commit from 25cda8ace to f65a4b1794. Thirteen beads did:
tk-1tfzr71.16 to .25, .70, .122 and .174.

| Commit | Bead | Runtime | Tests | Pack |
|---|---|---:|---:|---:|
| 653da3c4fe | tk-1tfzr71.16 | +1,171 | +8 | +1,179 |
| f216398248 | tk-1tfzr71.20 | +5,324 | +1,981 | +7,305 |
| a80f4e1efa | tk-1tfzr71.17 | +66 | −42 | +24 |
| bf246ca871 | tk-1tfzr71.18 | −1,770 | −2,925 | −4,695 |
| 713e3a7337 | tk-1tfzr71.22 | +7,254 | +4,528 | +11,782 |
| 8a92419bdd | tk-1tfzr71.19 | +3,358 | +3,622 | +6,980 |
| eaeed3f7b9 | tk-1tfzr71.70 | −5,657 | −7,081 | −12,738 |
| 3297cc5f3f | tk-1tfzr71.24 | −8,807 | −16,129 | −24,936 |
| aa6f8f4974 | tk-1tfzr71.21 | −4,564 | −6,806 | −11,370 |
| 84490b34cc | tk-1tfzr71.122 | −11,100 | −12,264 | −23,364 |
| 683db406cd | tk-1tfzr71.174 | −5,518 | −11,125 | −16,643 |
| f65a4b1794 | tk-1tfzr71.25 | −728 | −276 | −1,004 |

tk-1tfzr71.23 landed nothing of its own. Its design run found its Done already
true. In conversation tk-xi7oemg on 2026-11-29, the operator approved retiring
its design PR (#1748) and sending what was left as one ordinary task.
tk-1tfzr71.23 closed with tk-1tfzr71.264 in its place, and tk-1tfzr71.264
landed the leftovers as 4db0a703e7 (+3 lines). The stage 3 table never named
tk-1tfzr71.264, so its commit counts below with the others.

Together the twelve landings net −67,480: runtime −20,971 and tests −46,509.
The other 269 first-parent commits since 25cda8ace net +63,921: runtime +32,777
and tests +31,144. Of all 281, 197 grew the pack, 46 shrank it and 38 left it as
it was. The five that grew it most, outside the stage:

| Commit | Change | Runtime | Tests | Pack |
|---|---|---:|---:|---:|
| 07030763d8 | feat(gctk): ask GitHub which PRs moved and act only on what changed | +4,215 | +4,404 | +8,619 |
| 51f073f248 | feat(engagement): let a sitting edit a change live and hand it to review | +2,819 | +2,734 | +5,553 |
| e72ad828db | feat(gctk): add gctk memory so the distiller judges agent memory notes | +2,886 | +2,463 | +5,349 |
| 508a9324c7 | refactor(engagement): move the first reaction's scripts into gctk | +2,111 | +2,021 | +4,132 |
| c1dcffeefe | feat(engagement): bring a stay back when its work is ready for approval | +1,444 | +1,439 | +2,883 |

The per-commit nets come from this loop, whose sum equals the table above:

```
for c in $(git rev-list --first-parent --reverse 25cda8ace..$C); do
  echo "$c $(tools/measure.sh "$c^" "$c" | awk '$1 == "code" || $1 == "flow" || $1 == "text" {r += $2} $1 == "test" {t = $2} /^subsystem/ {exit} END {print r, t, r + t}')"
done
```

## What the schedule holds at the baseline

`tools/deletion-plan.tsv` holds its header and no row, so the plan names no
whole file to retire, and the stage 3 table holds only tk-1tfzr71.24's row,
which its landing (3297cc5f3f) left in place.

```
git show $C:tools/deletion-plan.tsv | grep -v -c '^#'
```

The page's own items had two rows. P4's carrier, tk-1tfzr71.19, closed on
2026-11-19, and P4 waited on its place in its lane, which went with the lanes.
No open bead carries the step-text blocks' removal or their tests'. On
2026-12-14 the open beads' titles, descriptions and notes were searched for
each block's marker, each extracting test's name, "step text",
"block-extraction" and "rule 2". The one bead that names such a test,
tk-xecm6uv.1, names `mol-design-convoy-arm.test.sh` as a suite that pins the
waits skill's text it rewrites. P5's rule for a Go port is the doc's gctk
section's own trade sentence, and its carrier is a note on tk-ssm8qns. So the
doc drops the stage 3 table and both items, and its schedule holds only the
paragraph that says no stage is scheduled.

## What has no place in the built-once shape

**Shadow machinery.** The doc's one row of shadow machinery was the
hand-stamped routes in code other members retire, and the rescues that repair
them. tk-1tfzr71.15's change (dbe0344573) wrote it, and its summary names the
four places where hand-written routes stayed: the first reaction's
(tk-1tfzr71.17), the warrant's (.18), the orphan sweep's (.19) and the wedged
review's gate (.22). tk-1tfzr71.17 and .18 narrowed the row as they landed
(a80f4e1efa, bf246ca871), and .19 and .22 landed without narrowing it. At $C
the orphan sweep's script, `orphan-dispose.sh`, is gone, no runtime text names
a wedged review, and the one runtime text that says "rescue" is a comment in
`gc-helm.sh` about an idle claim. At 25cda8ace the word also named the re-route
of a stranded rework child, in `pr-facts.sh` and `pre-open-rebase.sh`, and both
files are gone. `lifecycle.sh` still accepts `--route`, and nothing passes it.
So the row's machinery is gone, and the doc drops the row and its section.

```
git cat-file -e $C:assets/scripts/orphan-dispose.sh
git grep -n -i wedged $C -- assets/scripts formulas services doctor orders ':!*.test.sh' ':!*_test.go'
git grep -n -i rescue $C -- assets/scripts formulas services doctor orders agents skills template-fragments lifecycle ':!*.test.sh' ':!*_test.go'
git grep -n -E 'lifecycle(\.sh"?| transition)[^|;&]*--route' $C -- . ':!specs' ':!generated' ':!*.test.sh' ':!*_test.go'
```

**Copied boilerplate.** The script-dir loop has 3 copies in 3 files: the hooks
of the `cycle-recycle` and `work-context` overlays, and
`pack-self-location.test.sh`. tk-rzic0sg, which carries it, is open.

```
git grep -c -E 'for c in "\$\{GC_(PACK_DIR|RIG_ROOT):-\}"' $C -- . ':!specs' ':!generated'
```

**The counts.**

| Count | Result | Command |
|---|---|---|
| comment share, runtime shell scripts under `assets/scripts/` | 11,610 of 33,062 lines (35%), not counting a file's first-line shebang as a comment | lines matching `^[[:space:]]*#`, over the code-kind paths there less `demo-screenshot.mjs` |
| comment share, Go outside tests | 14,176 of 71,822 (20%) | lines matching `^[[:space:]]*//`, over the tracked `*.go` files that are not `*_test.go` |
| comment share, the key registry | 615 of 705 (87%) | lines matching `^[[:space:]]*#` in `lifecycle/lifecycle.toml` |
| comment share, orders | 582 of 804 (72%) | lines matching `^[[:space:]]*#` in `orders/*.toml` |
| shell inside formula code fences | 839 lines of 3,528 | lines between column-0 fence markers in `formulas/*.toml` |
| tests whose subject is formula step text | 7 files, 2,457 lines, and no script test | [below](#tests-whose-subject-is-formula-step-text) |
| "legacy" naming the pack's own legacy shapes in runtime code | 8 mentions in 4 files | [below](#legacy-in-runtime-code) |
| commits on the Gas City fork's main that upstream main lacks | 69, with the rig's `origin/main` at 4c5fb30a5f and `upstream/main` at 7f676b7640, each its remote's main by `git ls-remote` on 2026-12-14 | `git -C rigs/gascity rev-list --count upstream/main..origin/main` |

Run at 25cda8ace, the comment-share and fence commands give the results the
stage-2 record gives, and so do the earlier records' step-text and "legacy"
counts, which the two sections below take before they narrow them. The
fork's command runs in the city's root, where `rigs/gascity` is the fork's
checkout, and names no commit of this repository. The percentages round to
the nearest whole percent. Go's share fell from 29% to 20% because Go outside
tests grew by 44,053 lines, 6,185 of them comments.

### Tests whose subject is formula step text

The earlier records counted each `*.test.sh` outside `tools/` whose text holds
both `formulas/` and `# >>>`, split by whether an `X.sh` sits beside
`X.test.sh`. At $C that finds 10 files with no script of their own, 4,911
lines, and no script test. At 25cda8ace it found 41 files of 13,114 lines, and
9 script tests. Three of the ten read no block of formula step text to run it
or to pin its text:

- `skill-needs.test.sh` (2,187 lines) checks the pack skills' descriptions.
- `gctk-bin.test.sh` (64) holds the copies of the gctk-bin block to one
  definition, one of the tests that hold two copies equal.
- `formula-marker-coverage.test.sh` (203) checks that a test names every
  marked block.

The doc counts the other seven, each of which extracts a marked block from a
formula by its markers: `distiller-cadence-gate.test.sh` (153),
`distiller-file-for-placement.test.sh` (123),
`distiller-pending-scratch.test.sh` (221), `formula-git-rig.test.sh` (379),
`mol-design-convoy-arm.test.sh` (948), `mol-rig-demo-capture-arm.test.sh` (480)
and `mol-validate-close-ask.test.sh` (153), 2,457 lines in all.

```
for f in $(git ls-tree -r --name-only $C | grep -E '\.test\.sh$' | grep -v '^tools/'); do
  b=$(git show "$C:$f"); case "$b" in *formulas/*) ;; *) continue ;; esac
  case "$b" in *'# >>>'*) ;; *) continue ;; esac
  git cat-file -e "$C:${f%.test.sh}.sh" 2>/dev/null && echo "script test $f" || echo "$(printf '%s\n' "$b" | wc -l) $f"
done
```

### "Legacy" in runtime code

`git grep -c -i legacy $C -- assets/scripts doctor formulas services`, keeping
the paths `measure.sh` counts as runtime, finds the word 28 times in 15 files.
At 25cda8ace it found 23 times in 12. Twenty of the 28 are another system's
word:

- GitHub's legacy branch protection, 8 times: `services/gctk/internal/gh/base.go`
  (3), `services/gctk/internal/gh/fake/fake.go` (1), `services/gctk/pr/redchecks.go`
  (3) and the comment at line 105 of `services/gctk/pr/landing.go`.
- Gas City's names, 3 times: `deliverMailNotifyLegacy` and
  `deliverSessionNudgeLegacy` in `services/gctk/internal/gascity/mail.go`, and
  the `city.toml` place Gas City warns is legacy, in
  `services/gctk/internal/gcbd/gcbd.go`.
- Gas Town's record state `pull_request_legacy_closed_unverified`, 9 times:
  `assets/scripts/pr-dispose.sh`, `assets/scripts/stand-down.sh`, line 27 of
  `doctor/check-state-space/run.sh`, `services/gctk/key-registry.json`, line
  1285 of `services/gctk/pr/landing.go`, `services/gctk/pr/record/keys.go` and
  `services/gctk/pr/record/record.go` (3). Gas Town's
  `gastown/commands/pr-merge-reconcile/run.sh` in gastownhall/gascity-packs
  names the state, and the pack's record writes Gas Town's states.

The other 8, in 4 files, name the pack's own legacy shapes:
`assets/scripts/run-lib.sh` (3) reads a run root that records an issue in place
of an input convoy, `doctor/check-state-space/run.sh` (3) reports the keys of
legacy demands, and the ledger in `services/gctk/internal/ledger/` (`find.go`
and `ledger.go`, 1 each) reads a key's legacy aliases. The doc gives this
count, with the issue-keyed run root as its example. The example it gave
before, PR bodies older than the managed region, has no reader at $C. At
25cda8ace, `pr-stack.sh` left a markerless body for `pr-open.sh` to adopt, and
both scripts are gone. gctk's `pr` package leaves a published body that has no
summary region as it stands.

## What this record does not take again

- The built-once estimates. The doc's estimate column, its 64k and the 15% of a
  runtime file it allows for comments stand as
  [section 2 of the first record](../tk-11l1ejh/measurement.md#2-how-each-estimate-was-derived)
  derived them at b09345315. Cutting an estimate again is a judgment about what
  survives, not a measurement, and tk-1tfzr71.278 asks for the baseline.
