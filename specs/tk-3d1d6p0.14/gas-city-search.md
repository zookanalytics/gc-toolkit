---
name: Gas City search — accepting a question that recommends a close
description: The search for the bd, Gas City and cobra primitives behind what the design for tk-3d1d6p0.14 adds: the act a gc.recommendation record names and gc.acceptance records, with the close act's kind, successor and digest, gctk bead recommend's --act, --kind and --successor and the table of acts its help prints, the offer's after_yes and carries_on, the close gctk bead accept makes on the operator's yes, and the scripts directory the board's Accept hands gctk. It is read at bd v1.4.0, Gas City upstream main 011548c7b8 and a389789c52, and cobra v1.10.2, with the reason Gas City gives for running every formula step in an agent's session, which the design's choice of a close made by Accept rests on. Read it to check what the design composes and why each element it adds exists.
---

# Gas City search: accepting a question that recommends a close

The design ([design.md](design.md)) adds these elements:

- the act a `gc.recommendation` record names, `{sentence, question, act}`,
  and the act `gc.acceptance` records, with the close act's `kind`,
  `successor` and `digest`;
- `--act`, `--kind` and `--successor` on `gctk bead recommend`, which writes the
  record, and the table of acts its help prints;
- `after_yes` and `carries_on` in the offer that `gctk bead accept --dry-run`
  prints;
- the close `gctk bead accept` makes on the operator's yes;
- the scripts directory the board's actuator hands `gctk bead accept`.

It adds no script, order, formula, bead kind, metadata key or state. The acts
are values of the record the pack already keeps, so no noun of the pack's needs
a warrant. Accept's lock keeps its warrant
([warrants.md](../../docs/warrants.md#accepts-lock)), and the close is made
under it. Each section below names a need, the primitives searched for it, and
what they leave. bd is cited by symbol at v1.4.0, the version the city runs, Gas
City by symbol at upstream main 011548c7b8, or at a389789c52 where a section
says so, and cobra at v1.10.2, the version the repository's go.mod pins.

## 1. Making a close on the operator's yes

**Searched.**

- Gas City's formula steps (`docs/reference/specs/formula-spec-v2.md`). Its
  execution model splits the work by bead kind: "The orchestrator executes
  every control bead", and "Agents execute only plain work beads." The control
  kinds are "compiler/orchestrator-owned; authored values are not validated and
  produce unspecified dispatcher behavior". A step's `check`, whose only mode
  is `exec`, runs after the step's first iteration, which the compiler emits
  "as the agent-visible work".
- Gas City's orders (`docs/tutorials/07-orders.md`). An `event` trigger fires
  when a named event hits the event bus, such as `on = "bead.closed"`, and an
  order can run a script.
- bd's `gate resolve` (`gateResolveCmd`, `cmd/bd/gate.go`), which closes the
  gate with its reason, and bd's `human respond` and `human dismiss`
  (`humanRespondCmd`, `humanDismissCmd`, `cmd/bd/human.go`), which close the
  human-needed bead itself, with a comment.
- bd's `close` (`closeCmd`, `cmd/bd/close.go`), whose engine's `is_blocked`
  guard refuses a bead an open blocker holds, and bd's `duplicate` and
  `supersede` (`duplicateCmd`, `supersedeCmd`, `cmd/bd/duplicate.go`), which
  mark a bead as the duplicate of a canonical, or as superseded by its
  replacement, and close it "with a reference to" that bead.
- Gas City's bead close route, `POST /v0/city/{cityName}/bead/{id}/close`
  (`humaHandleBeadClose`, `internal/api/huma_handlers_beads.go`), which closes
  a bead with the reason it is given.

**Covers.** The close itself and its successor's edge: bd's close, duplicate
and supersede, which the pack's disposition writer (`bead-rehome.sh`)
composes, with the evidence checks and the moves of each wait onto the
successor that every close naming a successor goes through
([architecture.md](../../docs/architecture.md)). The design composes the
writer unchanged.

**Leaves.** A close made in the click with no agent, held to the yes it
answers. A formula step is an agent's work, so a formula makes the close only
in a pool session. An order on a gate's close runs after the answer, outside
Accept's lock, and any answer closes a gate, so it would read the answer's
reason to tell a yes from a no, which is the rule the architecture's decision
on what only a yes may do keeps in Accept. bd's question commands close the
question, never the bead it holds. So the close is Accept's, in gctk, under the
lock and token Accept already holds for a start.

## 2. Recording the act a yes makes

**Searched.**

- bd's `duplicates` and `supersedes` edges, which `duplicate` and `supersede`
  write once a close is made. They record a disposition made, not one
  proposed.
- bd's fields on an issue (`Issue`, `internal/types/types.go`) and its
  metadata, which takes any JSON value under any key through
  `bd update --set-metadata`, as the Accept design's search found for the
  record itself ([its section 2](../tk-3d1d6p0.3/gas-city-search.md#2-recording-one-recommendation-on-a-bead)).

**Covers.** The place the act is recorded: the existing `gc.recommendation` key,
whose object names its act.

**Leaves.** Nothing new. An edge cannot stand for a close not made, because a
reader of the disposition chain would read the bead as disposed.

## 3. Knowing the bead is as it was when the close was recorded

**Searched.**

- bd's revision, the issue row's `row_lock`, which `bd show --json` prints as
  `revision` and `--if-revision` compares (`ifRevisionFlagHelp`,
  `cmd/bd/if_revision.go`). Every update writes a fresh random value
  (`freshRowLock`, `internal/storage/issueops/lease.go`, and the `row_lock`
  clause in `internal/storage/issueops/update.go`). A comment, a label and an
  edge write no issue row (`internal/storage/issueops/comments.go`,
  `labels.go`, `dependency_editor.go`).
- bd's `updated_at`, which the same updates set.

**Covers.** A write between a read and a write, which the disposition writer
already holds the close to through `--if-status` and `--if-assignee`.

**Leaves.** A baseline taken when the close is recorded. The record is written
on the bead, so its own write moves the revision and `updated_at`, and a
comment moves neither. So the record carries a digest of the bead's title,
description, notes and comments, which its own write does not change.

## 4. Naming the act, and printing the acts

**Searched.**

- bd's metadata, which takes any JSON value under any key and checks nothing
  (section 2), and bd's gate and `human` commands (section 1), which record a
  question and its answer, and no course a yes would take.
- cobra's generated help, which prints a command's `Long` text (`Command.Long`,
  and `SetHelpTemplate` in `command.go`), and its flag groups
  (`MarkFlagsRequiredTogether`, `MarkFlagsOneRequired` and
  `MarkFlagsMutuallyExclusive` in `flag_groups.go`), which fail a call that
  gives some but not all of a group's flags, none of them, or more than one.

**Covers.** The help, which prints the table as text the command builds from the
definitions when it is made. The record's place, as section 2 found.

**Leaves.** The rule of which flags and keys go with which act. A flag group is
set by which flags a call gives, never by another flag's value, so no group says
that `--kind` goes with `--act close` alone, and bd checks no value it stores.
So each act's definition checks its own flags and keys. What a yes does, and
whether it carries the bead on, are the domain's answers from the act's
definition, which no primitive holds, so the offer carries them as `after_yes`
and `carries_on`.

## 5. The scripts directory the board's Accept needs

Read at Gas City upstream main a389789c52.

**Searched.**

- The environment Gas City gives a service's process (the spawn in
  `internal/workspacesvc/proxy_process.go`): the city's runtime variables
  (`CityRuntimeEnvForRuntimeDir` in `internal/citylayout/runtime.go`, which
  gives `GC_CITY`, `GC_CITY_PATH`, `GC_CITY_RUNTIME_DIR` and
  `GC_CONTROL_DISPATCHER_TRACE_DEFAULT`), and `GC_SERVICE_NAME`,
  `GC_SERVICE_STATE_ROOT`, `GC_SERVICE_SECRETS_DIR`, `GC_SERVICE_RUN_ROOT`,
  `GC_SERVICE_SOCKET`, `GC_SERVICE_URL_PREFIX`, `GC_SERVICE_PUBLIC_URL`,
  `GC_SERVICE_VISIBILITY` and `GC_PUBLISHED_SERVICES_DIR`.
- The pack directory Gas City gives other pack code: an order's `PACK_DIR`
  (`docs/tutorials/07-orders.md`, and `internal/orders/env.go`), and a pack
  command's `GC_PACK_DIR` (`docs/reference/specs/pack-spec.md`).

**Covers.** An order and a pack command, which name their pack's scripts from
those variables, as the pack's orders do for gctk.

**Leaves.** A service's pack directory, which no variable in its environment
names. So the board's launcher finds its pack by its own location, as
`assets/scripts/gc-helm-svc.sh` does for `gc-helm.sh`, and the actuator hands
gctk the directory of the script it resolved.

## The behavior the design does not route through

The design makes the close in Accept rather than in a formula, because Gas City
runs every authored formula step in an agent's session. That is not a fault.
The reason Gas City gives is its execution model's split, quoted in section 1:
the orchestrator alone executes control beads, which a formula does not
author, and "Agents execute only plain work beads". The reason holds in this
city, where every formula the pack ships runs its steps in agent sessions.

What a session costs was measured on 2026-11-15, in sitting tk-9p5oh6j, over
the 30 most recent sessions of each kind: the cheapest ten fix-pool polecat
sessions processed 0.59 million tokens each at the median, in a minute and a
half, and the cheapest ten review-pool sessions 0.26 million. A close the
operator has already ruled on needs no judgment after the yes, so the design
spends no session on it. Gas City needs no change for this, and no upstream bead
is filed.
