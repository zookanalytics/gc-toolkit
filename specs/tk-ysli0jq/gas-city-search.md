---
name: Gas City search for the scratch-city script (tk-ysli0jq)
description: The Gas City and bd primitives searched for each need of tools/scratch-city.sh, the throwaway city a check runs the real gc in, with what each covers and the gap the script fills, and the record for each Gas City behavior the script works around. Read it when reviewing the script, as AGENTS.md asks of a change that adds a script or accommodates Gas City.
---

# Gas City search for the scratch-city script

The build adds one script, `tools/scratch-city.sh`, which runs only on this
repository, with the verbs `new`, `start`, `run`, `list`, `stop` and `rm`, and
its suite. It adds no order, bead kind, metadata key, state or pack noun, so it
lands no warrant. Each need below names the primitive searched in
`gastownhall/gascity` at main `fcd6c055e8f4` (2026-12-31) and at `b144e85f40`,
the build this host runs (gc 1.4.3), with bd 1.4.2 and dolt 2.9.1. Every
measurement was taken on this host (macOS) on 2026-12-31, on scratch cities
under `/private/tmp/scratch-city-502`, with the live city's processes and
launchd units listed before and after.

## Build a city that is not started

**Covered: `gc init --no-start` and `gc rig add`.** `gc init --no-start
--template minimal --storage single` writes a city without registering it
(`cmd/gc/cmd_init.go`), and `gc rig add <dir> --include <binding>=<pack>`
adds a rig that imports the pack under test. The script adds only what a
check needs around them: a pack import at the city's level, a rig repository
with an origin of its own, and gctk built into the city where the pack's
scripts look for it. Measured: `gc init --no-start` made no launchctl call and
wrote no `supervisor.toml`, and it started one bd proxy and its Dolt for the
city's store. `gc rig add` started a second pair for the rig's store.

`--storage single` keeps every class on the work ledger, as the live city
does: the live city has no `.gc/store`. The default, `split`, puts the
infrastructure classes in SQLite under `.gc/store` (`gc init --help`).

## A supervisor port and registry of the city's own

**Covered: `GC_HOME` with `GC_ISOLATED=1`.** Under an explicit `GC_HOME`,
`GC_ISOLATED=1` makes gc seed the home's `supervisor.toml` with a free port the
first time it loads that file (`internal/supervisor/config.go`,
`seedIsolatedSupervisorConfig`), so no gc call in a scratch city reaches port
8372, the live supervisor's. Measured: the seeded ports were 25082, 28556 and
29832, and the live supervisor (`/Users/gc/.local/bin/gc supervisor run`) kept
its pid through every run.

## Start the city with no service unit

**Covered: `gc start` under an isolated HOME.** With a HOME other than the
account's, `GC_SUPERVISOR_ISOLATED_HOME=1` and an explicit `GC_HOME`,
`ensureSupervisorRunning` starts a bare supervisor and installs no platform
unit: "An isolated run gets a bare supervisor: a platform unit would run under
the real HOME, not the one this run isolates" (`cmd/gc/cmd_supervisor_lifecycle.go`,
`ensureSupervisorRunning` and `supervisorIsolatedHome`). Measured: `gc start`
registered the city in the city's own `cities.toml`, forked a supervisor that
outlived the calling shell (ppid 1, its own process group) and returned once
the city ran, in 4 seconds. It called no launchctl, and no unit appeared in
the account's `~/Library/LaunchAgents` or the city's. A second `gc start`
returned 0 at once, under the same supervisor. `gc supervisor status` exits 0
while the supervisor runs and 1 once it does not, which is how `list` and the
teardown tell a started city from a built one.

## Keep the caller's session, city and store out

**Not covered by a gc command.** Gas City's acceptance harness builds the
environment a throwaway city needs, in Go (`test/acceptance/helpers/env.go`,
`NewEnv`): an allowlist of the caller's variables, its own HOME, `GC_HOME`,
`TMPDIR`, `TMUX_TMPDIR`, `XDG_RUNTIME_DIR` and seeded `DOLT_ROOT_PATH`,
`BD_DOLT_SHARED_SERVER=false`, and launchctl and systemctl shims that exit 1
(`installServiceManagerShims`). A shell script cannot call a test helper, so the
script builds the same environment under `env -i`. It passes no credential
variable, because the one process that needs a login, an agent `--model`
names, finds it under the account's HOME.

The city's tmux socket is named for the city (`[session] socket`), and the
caller's `TMUX` never reaches it. A gc whose `TMUX` names a server with the
city's socket name pins its calls to that server
(`internal/runtime/tmux/server_socket_probe.go`, `pinnedServerSocket`), and
`gc stop` ended the scratch city's tmux server in every run.

## Agents that run no model, and one that runs its provider

**Covered: `[[patches.agent]]`.** An agent patch sets an agent's
`start_command` and its `env` (`internal/config/patch.go`, `AgentPatch`), so
the script patches each provider-backed agent onto a stand-in that logs what is
typed into its pane, and gives an agent `--model` names
`env = { HOME = "<account home>" }`, where its provider finds its login.
Measured: with the city under its own HOME, the mechanik patched this way
started with `HOME=/Users/gc`, and the city's own gc calls kept the city's
HOME. `gc config show --json` lists each agent with its rig, its name and its
own start command, which is what the patches are written from. A patch naming
an agent the city lacks fails the config load, so the script refuses an
unknown `--model` before it writes one.

## Skip every order

**Covered: `[orders] skip`.** The skip list matches an order's name
(`internal/orders/scanner.go`), and `gc order list --json` gives the names, a
rig's orders with a scoped name of `<name>:rig:<rig>`. Measured: 46 orders
without a rig and 54 with one, and none listed once skipped.

## Tear the city down, and show that nothing is left

**Covered in part: `gc stop`, `gc supervisor stop --wait` and `bd dolt
stop`.** `gc stop <city>` ended the city's sessions, its tmux server and each
store's proxy and Dolt, and unregistered the city, on a started city in 6
seconds and on a city never started in 2. `gc supervisor stop --wait` ended the
supervisor at once. `bd dolt stop` in each store found nothing left to stop.
Gas City's own stops ended every process both times, so the leaks in the record
of hand-built cities came from teardowns that never ran.

**Not covered: a check that a teardown left nothing.** No gc or bd command
lists the processes that name a city's directory or proves none survives.
Gas City sweeps a leaked isolated supervisor unit at the next install or
uninstall once the unit's `GC_HOME` is gone
(`cmd/gc/cmd_supervisor_stale_services.go`,
`sweepStaleIsolatedSupervisorServices`), which reaches neither a process nor a
unit whose `GC_HOME` still exists. So after Gas City's stops the script lists
each process of the user whose command line or environment names the city,
kills each by pid, and exits 1 while one survives. That sweep also ends what a
check started in the city itself, such as a command it left running through
`run`, which Gas City does not know about. The kill is SIGKILL, because a bd
proxy and its Dolt both still ran 10 seconds after a SIGTERM. The script also
removes a launchd unit that names the city, because a session given the
account's HOME runs its own gc calls under it, where `gc start` and `gc
register` install a unit for the city's `GC_HOME` (`ensureSupervisorRunning`
regenerates the service file on every call where a service manager exists),
and the city cannot stop that session from making one.

## The accommodation: the legacy session reconciler

The script sets `session_reconciler = "legacy"`, where the live city runs
`"v2"`, because v2 refuses to boot on a scratch city's store.

1. **Gas City's reason.** v2 boots only on stores whose writes it can fence:
   "v2 never writes blind" (`cmd/gc/city_runtime_v2.go`,
   `v2CapabilityRefusal`). Measured on a scratch city set to
   `session_reconciler = "v2"`, `gc start` exited 1 with: "v2 refuses to boot
   without conditional writes (C0.7): sessions store (CachingStore,
   conditional_writes=auto): conditional writer true, atomic conditional
   closer false; graph store (CachingStore, conditional_writes=auto):
   conditional writer true, atomic conditional closer false; v2 never writes
   blind: put the class on a store that fences (SQLite or native Dolt), or set
   session_reconciler = "legacy"". The scratch city's store is bd's, served
   through bd's proxy, and has no atomic conditional closer. The live city's
   store is on the shared Dolt server, and v2 boots there. The same scratch
   city on `legacy` was ready 6 seconds after its supervisor started.
2. **Not a fault.** The refusal keeps v2 from closing what it cannot fence,
   and its reason holds for the scratch city's store, so no fix at the source
   is owed. The cost stays with a check: a scratch city runs the legacy
   reconciler, so a check of v2's own behavior needs a store that fences, such
   as the SQLite store of `--storage split`, where session beads live in
   SQLite and not on bd as the live city's do. The script's header states the
   choice, and the hand-built city that measured the named singletons' cap ran
   `legacy` too.

## The accommodation: Claude Code's trust dialog, answered by hand

The script's help tells a check with `--model` how to answer Claude Code's
folder-trust dialog when gc leaves it unanswered.

1. **Gas City's reason.** Gas City gives none, because it means to answer the
   dialog itself: `acceptWorkspaceTrustDialog` moves the cursor off "No, exit"
   onto the trust row before it confirms (`internal/runtime/dialog.go` at
   `b144e85f40`). Measured in the build's one real Claude turn, the proof run
   on tk-ysli0jq on 2026-12-31, with Claude Code 2.1.358 and gc `b144e85f40`:
   the mechanik's pane showed the dialog with "No, exit" preselected and stayed
   on it for 120 seconds, and Down, then Enter, answered it.
2. **A fault, fixed at the source.** Claude Code 2.1.358 heads the dialog
   "Trust this folder?" where it showed "Quick safety check", and the installed
   build's scan, anchored on the trust row, misses the cursor row above it, so
   it sends no key (by the fix's own summary). Upstream fixed it in
   `workspaceTrustConfirmKeys` alone, in `cbae7e8b40` (gastownhall/gascity
   #10441, merged 2026-12-30). Neither the installed build nor the fork's main
   at `bfa3e9c20c` holds it, so it reaches this city with the fork's next
   upstream sync, and nothing is owed upstream. The help's sentence names the
   case where gc leaves the dialog, so it stays true once the fix lands and
   needs no removal.
