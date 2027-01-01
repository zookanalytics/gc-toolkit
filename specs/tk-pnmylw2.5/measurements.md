---
name: Measurements — a converse template in the city scope, in a scratch city
description: The scratch-city run of 2027-01-01 behind the design of tk-pnmylw2.5 (design.md beside this file), which answered the three Gas City points nobody had run — whether gc session new resolves a city-scoped converse template from the city root, whether that session's hook claims a conversation filed in the city store, and whether one template can serve both the city and a rig — with each command and what it printed. Read it when you build the city sitting or doubt one of those three facts.
---

# Measurements: a converse template in the city scope

Run on 2027-01-01 between 19:31Z and 19:37Z with `tools/scratch-city.sh` at
integration/tk-pnmylw2.4 90f3d879d, on the gc this city runs (`gc version`
1.4.3). The city was `cconv`, with one rig, `probe`, and the pack was this
tree's `git archive HEAD` with two probe templates added under `agents/`. Every
agent ran the script's stand-in, which logs its session's `GC_*` variables and
each line typed into it and runs no model. The city was removed at the end, and
`scratch-city.sh list` then showed nothing running.

The two probe templates, beside the pack's own four `scope = "rig"` converse
templates:

- `converse-probe-city`: `scope = "city"`,
  `work_dir = ".gc/agents/converse-probe-city/{{.AgentBase}}"`, no `pre_start`,
  and the converse fields of `agents/converse-claude-opus/agent.toml` otherwise.
- `converse-probe-both`: no `scope`, the converse prompt, and first a rig-only
  `work_dir` and a `pre_start` that logs `{{.Rig}}`, `{{.RigRoot}}` and
  `{{.WorkDir}}`; then, rewritten while the city ran,
  `work_dir = "{{if .Rig}}.gc/worktrees/{{.Rig}}/converse-probe-both/{{.AgentBase}}{{else}}.gc/agents/converse-probe-both/{{.AgentBase}}{{end}}"`
  and a `pre_start` that logs `RIGSCOPE` or `CITYSCOPE` by the same test.

## The roster

`gc agent list --json`, filtered to names holding `converse`, as
`dir | name | qualified name | scope`:

```
 | converse-probe-both | gc-toolkit.converse-probe-both |
 | converse-probe-city | gc-toolkit.converse-probe-city | city
probe | converse-claude-fable | probe/gc-toolkit.converse-claude-fable | rig
probe | converse-claude-opus | probe/gc-toolkit.converse-claude-opus | rig
probe | converse-codex-astra | probe/gc-toolkit.converse-codex-astra | rig
probe | converse-codex-sol | probe/gc-toolkit.converse-codex-sol | rig
probe | converse-probe-both | probe/gc-toolkit.converse-probe-both |
```

An unscoped template has an instance in the city, with an empty `dir`, and one
in each rig. A city instance's qualified name is the binding and the name, with
no rig.

## 1. `gc session new` from the city root

Two beads were filed in the city store with `gc bd create` from the city root:
`sc-kpv`, the subject, and `sc-b7r`, the conversation.

| Template, run from the city root | Result |
|---|---|
| `converse-claude-opus` (the pack's, `scope = "rig"`) | refused: `agent "converse-claude-opus" not found in city.toml` |
| `converse-probe-city --alias sc-b7r` | `ok`, alias `gc-toolkit.sc-b7r`, template `gc-toolkit.converse-probe-city`, work_dir `<city>/.gc/agents/converse-probe-city/gc-toolkit.sc-b7r` |
| `converse-probe-both --alias c-city-both` (bare) | `ok`, template `gc-toolkit.converse-probe-both`, work_dir `<city>/.gc/worktrees/converse-probe-both/gc-toolkit.c-city-both` |
| `probe/gc-toolkit.converse-claude-opus --alias c-root-opus` | `ok`, the rig's instance, work_dir under `.gc/worktrees/probe/` |

So a city-scoped converse template resolves from the city root, and a rig's
template resolves from there only by its qualified name. The reconciler started
the session: the stand-in logged `cwd=<city>/.gc/agents/converse-probe-city/gc-toolkit.sc-b7r`,
`GC_ALIAS=gc-toolkit.sc-b7r`, `GC_TEMPLATE=gc-toolkit.converse-probe-city`, no
`GC_RIG`, and then the converse prompt typed in whole, starting
`# converse` and `You host one conversation with the operator about one bead`.

## 2. The city sitting's hook claims a city-store conversation

The conversation was bound as engage binds one,
`gc bd update sc-b7r --assignee gc-toolkit.sc-b7r`. Then `gc hook --claim --json`
ran in the session's work_dir with the variables the stand-in logged for it and
`GC_CITY_PATH`:

```
{"schema_version":"1","ok":true,"command":"hook","action":"work","reason":"ready_assignment","bead_id":"sc-b7r","assignee":"gc-toolkit.sc-b7r"}
```

`gc bd show sc-b7r` then read `status in_progress`, `assignee gc-toolkit.sc-b7r`,
`gc.session_id sc-wisp-28i`. The claim also printed `recording sc-b7r as started
on session sc-wisp-28i: no instance token to fence the write by; delivering it
anyway`, because the call ran outside the session's own process and so had no
instance token. A sitting's own claim runs in its process. The claim went
through the default work query, as a rig sitting's does, and read the city store
with no store flag.

## 3. One template serving both scopes

- **A bare name from a rig is ambiguous.**
  `gc session new converse-probe-both --alias c-rig-both` run in the rig's
  checkout was refused, `agent "converse-probe-both" not found in city.toml`,
  since the name matched both the city instance and the rig's. From the same
  checkout, `probe/gc-toolkit.converse-probe-both` and
  `gc-toolkit.converse-probe-both` each resolved to the rig's instance, with
  alias `probe/gc-toolkit.<alias>` and work_dir under `.gc/worktrees/probe/`.
- **The rig's variables are empty in the city.** The first `pre_start` logged
  `PRESTART rig=[] rigroot=[] workdir=[<city>/.gc/worktrees/converse-probe-both/gc-toolkit.c-city-both]`
  for the city instance, and `rig=[probe] rigroot=[<scratch>/rigs/probe]` for the
  rig's. The rig sitting's `worktree-setup.sh {{.RigRoot}} ...` would therefore
  get an empty rig root in the city.
- **A template conditional chooses the scope's home.** With the rewritten
  template, the city reloaded its config with no restart, and
  `gc-toolkit.converse-probe-both` started from the city root with work_dir
  `<city>/.gc/agents/converse-probe-both/gc-toolkit.c-city-cond` and logged
  `PRESTART2 CITYSCOPE`. From the rig it started with work_dir
  `<city>/.gc/worktrees/probe/converse-probe-both/gc-toolkit.c-rig-cond` and
  logged `PRESTART2 RIGSCOPE rigroot=[<scratch>/rigs/probe]`.

So one unscoped template serves the city and every rig, as long as its
`work_dir` and `pre_start` test `.Rig` and every spawn from a rig names it by
its qualified name. A spawn of the city instance runs from the city root,
since from a rig's checkout its qualified name resolved to the rig's instance.

## What this run did not show

- A model-driven sitting: no model ran, so nothing here shows the converse
  prompt's own calls, such as the entry, a hold or a sign-off, working in the
  city. The build's scratch-city proof runs them.
- Gas City's mail wake for a city sitting (`services/gctk/mail/notify.go`,
  which names agents by name or by binding and name).
