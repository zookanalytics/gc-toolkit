---
name: Named singletons with and without a cap of 1, measured
description: What a scratch city on the city's own gc showed for the witness, the mechanik and the keeper before and after this branch's max_active_sessions = 1, and the Gas City code that makes the always-mode mechanik differ from the on-demand two.
---

# Named singletons with and without a cap of 1, measured

The bead asks that each named singleton, once capped, still start under its
named identity, and that its nudges, mail and hook still reach it. That held
for the witness, the mechanik and the keeper on 2026-12-14, between 12:17Z and
12:39Z. The same run showed what a missing cap does on today's Gas City. A bead
routed to the on-demand witness or keeper starts a numbered pool session in the
named session's directory. A bead routed to the always-mode mechanik starts
nothing, because Gas City adds no routed pool demand for a named session whose
mode is `always`.

## Setup

- **Gas City.** The installed gc, version 1.4.3 at 4c5fb30a5f, the city's
  build of its fork.
- **Pack.** origin/main at 683db406cd for the before case, and this branch at
  77c6bed665 for the after case, each taken with `git archive`. The pack was
  imported at city scope and into one rig, `probe` (bead prefix `zq`), with
  `packs/gascity-keeper` imported into the same rig. The after case copied the
  branch's three `agent.toml` files over the before case's in place, and the
  supervisor reloaded the config on its own.
- **City.** Made with `gc init --template minimal`, with its own Gas City
  home, home directory, supervisor port and tmux socket, and bd's proxied idle
  timeout at 0. All 52 orders were skipped. Each of the three agents was
  patched to a stand-in `start_command`: a script that logs its environment and
  each line typed into its pane, and that runs `gc hook --json` and
  `gc mail inbox --json` from inside the session for a line holding `PROBE`.
- **Reconciler.** Legacy. v2 refused to boot on the scratch city's bd-owned
  store ("v2 refuses to boot without conditional writes"), while the live city
  runs v2 on gc's native Dolt connection. Both reconcilers take routed-demand
  targets from `buildDesiredState` and desired pool sessions from
  `computePoolDesiredStatesParkedAt`, the code this run exercises. v2's
  allocator plan, with its `name-occupied` refusal, was not exercised.

## Before: main, with no cap

`gc agent list --json` read pool `{"min":0,"max":-1}` for the mechanik, the
witness and the keeper, as in the live city.

| Agent | Mode | Routed bead | What started |
|---|---|---|---|
| mechanik | always | hq-gd4 in the city store, zq-krp in the rig store | Nothing. The trace recorded `pool_desired.compute` as `no_demand` with `scale_check` 0, and the named mechanik's hook offered hq-gd4. |
| witness | on_demand | zq-548, routed while the named witness ran | A pool session, `gc-toolkit__witness-hq-wisp-t13`, with no alias and the instance name `gc-toolkit.witness-1`, in the named witness's tree. Its pre_start failed on every tick, because `worktree-setup.sh --sync` found the named witness's branch checked out there. Each failure added to a patrol finding (zq-4t5, and zq-6mu for its replacement), and Gas City filed a startup-health bead (hq-73c). |
| keeper | on_demand | zq-cr0, routed while no keeper ran | A pool session, `gascity-keeper__keeper-hq-wisp-swa`, with no alias, the beacon name `probe/gascity-keeper.keeper-1`, and its session id as both its `GC_AGENT` and its only mail recipient, in the named keeper's directory. Its hook offered zq-cr0. A nudge to the keeper's name then started the named keeper in the same directory, and its hook offered the same bead. |

In this case too, the mechanik and the witness each received a nudge and the
turn a `--notify` mail requests, and the witness and the keeper started under
their named identities when a `--notify` mail or a nudge to their name woke
them.

## After: this branch, with a cap of 1

- `gc agent list --json` read pool `{"min":0,"max":1}` for all three.
- The reload did not restart the running mechanik. Its stand-in kept pid
  47116, its session kept `started_config_hash` `v7:6370fc0e…`, and the
  supervisor logged no drift.
- At 12:33:03Z, zq-d7x was routed to the sleeping witness, zq-2fo to the
  sleeping keeper and hq-thb to the mechanik. Within seconds the named
  witness (`probe--gc-toolkit__witness`, the same session bead as before) and
  the named keeper (`probe--gascity-keeper__keeper`) woke, each under its alias
  and in its own directory. No pool session of any of the three templates was
  created after the cap went in. The four pool rows the session list holds
  were created between 12:26Z and 12:29Z, in the before case.
- A second bead, zq-ysk, routed to the running witness at 12:37:24Z, started
  nothing, and the named witness's hook offered both of its beads.
- From inside each named session, the hook offered its routed bead. A nudge
  reached each, and a `--notify` mail reached each as a turn, with the message
  in its inbox.

## Why the mechanik differs

The branch of `buildDesiredState` (`cmd/gc/build_desired_state.go`) for an
agent that backs a named session adds the routed-work probe only when the mode
is not `always`, and its comment gives the reason: pool demand for an
always-mode named session "is redundant and creates {name}-N phantoms". For an
`on_demand` mode it clamps the demand to one session (`namedOnDemandTemplates`).
The branch has been upstream since 92cf6dbb28 (#3687), and it is present at
upstream e660e7e8ef and in the city's build at 4c5fb30a5f.

The witness's mode was `always` until the patrols' second landing (#1765)
changed it to `on_demand` on 2026-12-14. So the witness's exposure began with
that landing, and a cap held to every named session whatever its mode would
have covered it. The branch caps the mechanik for the same reason. Its cap
changes nothing the mechanik runs while its mode is `always`, and costs no
restart, as the after case shows.
