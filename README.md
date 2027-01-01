# gc-toolkit

A pack for [Gas City](https://github.com/gastownhall/gascity), the multi-agent
runtime. gc-toolkit gets work done by relentlessly focusing on high-bandwidth
human interaction: agents do the cheap work before they interrupt, the surface
makes judgment easier rather than transferring work back to the operator, and
every lesson compounds into the pack so attention is never spent twice
([docs/foundation.md](docs/foundation.md) is the charter).

The pack is its workflows. Every component belongs to one of six:

| Workflow | What it does | Entry points |
|---|---|---|
| **work** | a filed bead becomes a pushed branch | `mol-polecat-work`, `mol-polecat-research-first`, `lifecycle/lifecycle.toml`, `assets/scripts/lifecycle.sh` |
| **review** | a PR's head is judged by the checks it needs | `formulas/mol-pr-review.toml`, `formulas/mol-pr-review-lane.toml`, gctk's review domain |
| **merge** | a validated, approved head becomes a landed PR | the refinery and the landing order, `orders/pr-reconcile.toml` ([docs/refinery-merge-cadence.md](docs/refinery-merge-cadence.md)) |
| **engagement** | a human decision is asked for on the bead that waits for it, and settled in a sitting | `assets/scripts/human-gate.sh`, `gc-helm engage`, converse, the helm board |
| **feedback** | corrective lessons become standing pack behavior | feedback miner/distiller orders ([docs/feedback-learning.md](docs/feedback-learning.md)) |
| **patrol** | drift between recorded and true state is repaired | the witness's mail, the seat-progress and refinery-queue orders, `doctor/` |

## Roster

All agents are native to this pack — no gastown import.

| Agent | Kind | Job |
|---|---|---|
| `polecat` | worker pool | claims routed work beads, implements, hands off |
| `polecat-codex` | worker pool (codex provider) | a polecat; a review run's triage and lanes run on this pool |
| `refinery` | patrol | merge judgment: rejection, blocked/refused calls; the landing order runs as an order |
| `witness` | on-demand singleton | the rig's mail triage: answers HELP and records each NOTICE, woken by its mail |
| `converse-claude-opus`, `converse-claude-fable`, `converse-codex-sol`, `converse-codex-astra` | conversation sitting | one per engaged conversation: `gc-helm engage` starts it on a conversation about a board row's bead, and it holds that conversation |
| `mechanik` | named session | city-scoped structural engineer: formulas, prompts, conventions |
| `proactive` | optional | always-on first-reaction pass (2-slot pool) |

## Usage

Import gc-toolkit from a rig in your `city.toml`:

```toml
[[rigs]]
name = "my-rig"
prefix = "mr"

[rigs.imports.gc-toolkit]
source = "rigs/gc-toolkit"
```

gc-toolkit provides a `mechanik` named-session template. Declare it once at
the city level:

```toml
[[named_session]]
template = "mechanik"
```

Then:

```bash
gc start
gc session attach mechanik
```

See [docs/install.md](docs/install.md) for the full install reference — remote
imports, the opt-in `gascity-keeper` sub-pack, the helm `[[service]]` stanza,
and `gc doctor` verification of the structural checks.

## Developing this pack

The repository's commands, run from its root:

- `make test` runs every test, and prints the Go tests' coverage.
- `make test-affected` runs the tests the change since `origin/main` can affect.
- `make build` compiles every Go package.
- `make lint` runs the repository's lint over the change since `origin/main`.

The [Makefile](Makefile) says what each one runs, and `BASE=<ref>` reads the
change against another ref.

Run `assets/scripts/render-seed-audit.sh --install-hook` once per clone. It
wires `assets/hooks/pre-commit`, which regenerates `generated/seed-audit/` —
the rendered standing prompt of every agent and compiled recipe of every
formula, against a synthetic city — whenever a commit touches a renderer
input (`agents/`, `template-fragments/`, `formulas/`, `packs/`, `pack.toml`,
or the renderer itself). The commit carries only the renders its change moves:
text the `gc` binary moved lands through the default branch's re-audit, a pull
request of its own. Nothing under `generated/` is hand-edited.
`render-seed-audit.sh --check` verifies the artifact by re-rendering it, and
the merge gate re-renders every merge before it lands.
`render-seed-audit.sh --sizes [<base-rev>]` prints each
render's byte and token counts.

## Docs

- [docs/foundation.md](docs/foundation.md) — beliefs and operating discipline (the charter)
- [docs/architecture.md](docs/architecture.md) — how the workflows compose Gas City's primitives, and the consistency test for new work
- [docs/warrants.md](docs/warrants.md) — the warrants in force: what the pack keeps because Gas City lacks the primitive, the upstream evidence and when it was verified, and the trigger that retires each
- [docs/pull-request-states.md](docs/pull-request-states.md) — what a pull request's labels and its bead's merge state mean, whose move it is, and what you can do
- [docs/bead-standing.md](docs/bead-standing.md) — where a bead stands and whose move it is: what each group and each ask on the helm board, and in an agent's report, means, and what you can do
- [docs/state-machine.md](docs/state-machine.md) — the anchor state machine: every state, every transition, every writer
- [docs/component-model.md](docs/component-model.md) — the primitives, and every invariant bound to its doctor check
- [docs/epics.md](docs/epics.md) — what an epic is, the contract it carries, how it is reviewed and when it closes, and the Delivery it may land through
- [docs/epic-stewardship.md](docs/epic-stewardship.md) — how an epic is held open until its hypothesis is ruled closed, what closes a Delivery, and the checkpoint machinery that is direction
- [docs/steering.md](docs/steering.md) — how the operator steers the city's work: the intake rule that holds new work for placement, and the park, which holds work under a bead that has not started while work in flight finishes
- [docs/install.md](docs/install.md) — wiring gc-toolkit into a city
- [docs/human-engagement.md](docs/human-engagement.md) — how the pack engages a person: the subject, its human gates and conversations, converse sittings, Accept and the helm board
- [docs/pack-authoring.md](docs/pack-authoring.md) — the pack's own conventions for its formulas, scripts, skills and agents on top of Gas City
- [docs/gascity/](docs/gascity/README.md) — Gas City itself: the pages that state Gas City behavior only, cited and dated, and the index of canonical Gas City documentation
- [docs/scratch-reclaim.md](docs/scratch-reclaim.md) — bounding agent scratch retention under the per-uid tmpfs quota
- [docs/worktree-ownership.md](docs/worktree-ownership.md) — each kind of worktree of a rig's repository, what makes it and what removes it
- [docs/worktree-reclaim.md](docs/worktree-reclaim.md) — what removes a per-bead worktree and its branch, what stays, and how to release or restore a tree
- [docs/review-workspace.md](docs/review-workspace.md) — the directory a review works in, and its removal when the review ends
- [docs/review-correctness.md](docs/review-correctness.md) — what the gates run on each surface this repository ships and the defects a correctness review of it hunts there, which the review formula prints for each correctness review at the commit it reviews
- [docs/review-arch.md](docs/review-arch.md) — the divergence lens the arch check applies on this rig: when it applies, its checks, Gas City's own documentation as the evidence, and where the pack's warrants live, which the review formula prints for each arch review at the commit it reviews
- [docs/review-triage.md](docs/review-triage.md) — the changes that make a specialist check mandatory on this rig, which the review formula prints for each triage review at the commit it reviews
- [docs/bead-store-resolution.md](docs/bead-store-resolution.md) — which store answers for a bead id, and the proof a destructive gate owes before reading absence
- [docs/outbound-sends.md](docs/outbound-sends.md) — a GitHub write to a repo the rig does not own is the operator's send; an agent records the problem as an upstream finding, set aside with nothing drafted and nothing asked, and the operator takes findings up from one list when ready
- [docs/not-for-review.md](docs/not-for-review.md) — the pull-request comments the city never reads as review feedback: the no-review mark, and the third-party markers a rig declares
- [docs/built-once-target.md](docs/built-once-target.md) — the shape the pack would have if built once and where its weight is, subsystem by subsystem beside its measured size, the removals in the order they land, and the rules every change follows
- [docs/testing.md](docs/testing.md) — where a behavior is tested, what stands in for gc and each other outside system in a test, the contract test that holds the compiled fake gc to the bd the city runs, when a check runs the real gc in a throwaway city, and how a case is proved to fail without its change

## Related

- [gascity](https://github.com/gastownhall/gascity) — the runtime gc-toolkit is built on
- [gascity-packs](https://github.com/gastownhall/gascity-packs) — community packs

## License

[MIT](LICENSE)
