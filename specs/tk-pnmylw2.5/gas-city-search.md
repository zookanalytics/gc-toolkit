---
name: Gas City search for a converse sitting in the city scope
description: The search behind the surface the design of tk-pnmylw2.5 (design.md beside this file) changes so a conversation on a bead in the city's own store can be held — the converse templates' city instance, the spawn by qualified name, the acceptance's sling with no rig, and the stay and closer it leaves out — with the Gas City primitive each composes, cited at gastownhall/gascity upstream main 7432008e6e. Read it when you build one of its units, or review a change that lets a pack agent serve the city scope.
---

# Gas City search: a converse sitting in the city scope

Gas City is cited by symbol at `gastownhall/gascity` upstream main 7432008e6e
(2027-01-01). [measurements.md](measurements.md) holds the scratch-city run
that showed each behavior below on the gc this city runs.

## What Gas City gives

- **An agent with no scope.** `Agent.Scope` is `city`, `rig` or omitted, and
  an omitted scope is "an unscoped agent instantiated in both city and rig
  expansion contexts" (`internal/config/config.go`). The pack's expansion keeps
  an unscoped agent in both (`filterAgentsByScope` in
  `internal/config/pack.go`), and a city import stamps it onto each rig that
  does not bind the pack itself (`expandCityImportedAgentsForRigs` there).
- **Rig variables that are empty in the city.** `work_dir` is a Go
  `text/template` (`ExpandTemplateStrict` in `internal/workdir/workdir.go`), and
  so is each session setup command, whose `Rig` and `RigRoot` are "empty for
  city-scoped" (`SessionSetupContext` and `expandSessionSetup` in
  `cmd/gc/pool.go`). A template can therefore test `.Rig`.
- **How `gc session new` resolves a template.** A name with a `/` or a `.`
  matches a qualified name exactly, after the current rig's
  `<rig>/<binding>.<name>`. A bare name matches the agents of that name whose
  `Dir` is empty or the current rig, and succeeds only when exactly one matches
  (`resolveSessionTemplate` in `cmd/gc/cmd_session.go`). So from a rig, a bare
  name that both a city and a rig instance carry resolves to nothing.
- **Which rig is current.** `cmdSessionNew` passes `currentRigContext` the
  resolver, and it takes the rig that encloses `GC_DIR`, else the rig that
  encloses the working directory, else none (`currentRigContext` in
  `cmd/gc/cmd_agent.go`). No rig encloses the city root, so a `GC_DIR` at the
  city root leaves the working directory to decide. Run in a rig's checkout,
  the city instance's qualified name then resolves to that rig's instance
  first, as [measurements.md](measurements.md) section 3 recorded.
- **A manual session's claim.** A session's default work query takes work
  assigned to its alias, in the store its scope reads, with no query of the
  template's own, as the converse templates already rely on
  (`agents/converse-claude-opus/agent.toml` documents it). Measured for a city
  instance in [measurements.md](measurements.md), section 2.
- **A sling with no rig.** `gc sling` discovers the rig from the working
  directory unless `--rig` names one, and a city-scoped target needs none
  (`gc sling --help`). `gc sling --rig <city>`, where `<city>` is the name
  `gc rig list` gives the city root, is refused:
  `rig "<city>" is not registered in any city`, read on the live city on
  2027-01-01 with `--dry-run`.

## The surface and what each composes

| Surface the design changes | The primitive it composes | Why the primitive is enough, or what it leaves |
|---|---|---|
| The four converse templates lose `scope = "rig"`, and their `work_dir` and `pre_start` test `.Rig` | the unscoped agent and the template variables above | It is enough. Gas City makes the city instance, and the home each scope needs is chosen in the template. No agent is added |
| Engage spawns a sitting by the template's qualified name, read from the roster it already reads | `resolveSessionTemplate` | The name is not enough on its own. A bare name stops resolving from a rig once the templates are unscoped, so the spawn names the instance exactly, and the roster, `gc agent list --json`, already gives each instance's qualified name. From a rig's checkout a city instance's qualified name still resolves to the rig's instance, so the spawn runs with its working directory at the subject's root, where `currentRigContext` finds the subject's rig or, at the city root, none |
| The converse capability test matches the city instance for the city root | the roster's empty `dir` for a city instance | It is enough. It is the same roster read, with the city root's instance matched by its empty `dir` |
| The acceptance's sling on a city-store bead names no rig | `gc sling`'s discovery, and no `--rig` for a city-scoped target | It is enough. gctk's acceptance passes the rig whose prefix begins the bead's id (`acceptOn` in `services/gctk/internal/cli/bead_recommend.go`, `rigOf` in `bead_steer.go`), and `gc rig list` counts the city root among the rigs, so the sling names a rig gc refuses |

The design adds no agent, state, metadata key, bead kind or mechanism, so it
names no pack noun and lands no warrant.

## What the design leaves out, and why no primitive is needed

- **A stay on city-store work.** A stay is the pack's return of a sitting once
  its work is due (`services/gctk/gate`), and it refuses city-store work because
  the landing order reads no city store. The design builds no return for the
  city. The town question of the town pool design (tk-pnmylw2.1) is a Gas City
  human gate on the build's bead, which reaches the operator on the board, so a
  town build already comes back to them without a stay.
- **A validating closer on a city-store subject.** `gctk bead wait --then close`
  refuses a subject whose store runs no polecat pool, and names Gas City's human
  gate as the wait instead (`services/gctk/wait/wait.go`). The design takes that
  gate. It is Gas City's own wait for a person (`await_type=human`), and no
  primitive of Gas City checks a bead once other work lands.
