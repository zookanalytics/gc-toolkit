---
name: Gas City search — a turn for a named session that has no session
description: The search behind gctk mail notify's visit to a listed agent's configured named session that has no session: how Gas City reads such a session's mail and nudge queue and opens it, where gc prints the address its mailbox answers to, why the pass joins the config's named sessions with the roster for that address, and how often the case occurs in this city. Read it when changing how the pass finds or reaches a named session, or when a review asks why the address is not read from one Gas City list.
---

# Gas City search for tk-63he6lg

Gas City is read at upstream main 5568fd28150e (2026-12-14). A path without a
repository is Gas City's. Every file cited here is unchanged since 796fdf1c36c0,
the commit the Mail wake warrant was last verified at. The city's fork of Gas
City is not evidence here. The samples were read from this city on 2026-12-14
with gc 1.4.3 and wrote nothing.

## Reaching, reading and opening a named session that has no session

**Searched.** How a turn reaches a configured named session that has no open
session row, what its mailbox and its nudge queue answer to before it has one,
and whether reading them opens it.

- A nudge opens it. `gc session nudge` resolves its target through
  `resolveNudgeTargetInStore` (`cmd/gc/cmd_nudge.go`). A verb that delivers
  resolves with `resolveSessionIDMaterializingNamed`
  (`cmd/gc/session_resolve.go`). For a configured named session with no open
  row, `resolveConfiguredNamedSessionID` there reopens its closed bead or
  creates one. Where a controller owns session starts, the create only writes
  the bead, which starts in `start-pending`, and the reconciler starts the
  session (`materializeSessionForTemplateWithOptions` in
  `cmd/gc/session_template_start.go`, and `CreateOptions.BeadOnly` in
  `internal/session/create_options.go`). `--delivery wait-idle` queues the nudge
  for a session that is not running and requests its wake
  (`deliverSessionNudgeLegacy` in `cmd/gc/cmd_nudge.go`).
- Its mailbox answers at its identity and reading it opens nothing.
  `gc mail inbox` resolves through `resolveMailTargetsWithConfigCached`
  (`cmd/gc/cmd_mail.go`), whose session lookup does not materialize. For a
  named session with no session it falls through to
  `configuredMailboxAddressWithConfig`, which answers the session's identity.
  Mail sent without `--notify` lands at that address
  (`resolveMailRecipientIdentityCached` in the same file). Sampled:
  `gc mail inbox gc-toolkit.mayor --json`, for the mayor, which had no session,
  answered `recipients` `["gc-toolkit.mayor"]` and one unread message from
  `gc-toolkit.mechanik`.
- Its nudge queue answers at its identity and reading it writes nothing.
  `gc nudge status` resolves observe-only (`resolveNudgeStatusTarget` in
  `cmd/gc/cmd_nudge.go`). A configured named session with no open row resolves
  to its configured identity with no session id (`observedNamedNudgeTarget`).
  Sampled: `gc nudge status gc-toolkit.mayor --json` exited 0 with `session`
  `gc-toolkit__mayor`, no `session_id` and an empty queue, and the session list
  still held no row for the mayor afterwards.

**Gap.** None. The pass sends its three commands to the named session's
identity, as it sends them to a session's id.

## The address: a read that lists each named session's identity

**Searched.** A Gas City read that lists each configured named session with the
identity its mailbox answers to, and with the agent it runs, before the session
exists.

- The identity is `NamedSession.QualifiedName`, which is
  `[<dir>/][<binding>.]<name or template>` (`internal/config/config.go`).
- `gc config show --json` lists each named session's `Name`, `Template`,
  `Scope`, `Dir` and `Mode`. It omits the binding, because
  `NamedSession.BindingName` is `json:"-"`. Sampled: the witness's entry reads
  `{"Name":"","Template":"witness","Scope":"rig","Dir":"gc-toolkit","Mode":"on_demand"}`.
- `gc agent list --json` lists each agent's `qualified_name`,
  `Agent.QualifiedName`, which is `[<dir>/][<binding>.]<name>`. The agent a
  named session runs is the agent whose qualified name is the session's
  `TemplateQualifiedName`, `[<dir>/][<binding>.]<template>`
  (`FindNamedSessionSpec` in `internal/session/named_config.go`). The roster's
  `suspended` is the agent's effective suspension, its rig's and its city's
  included (`isAgentEffectivelySuspendedWith` in `cmd/gc/cmd_suspend.go`).
- `gc status` prints each named session's identity and status in its text, as a
  column that runs into the status when the identity is long. `gc status --json`
  carries no named sessions (`StatusJSON` in `cmd/gc/cmd_citystatus.go`).
- The supervisor API's status view lists each named session's identity, status
  and mode, with `reserved-unmaterialized` for one that has no session
  (`named_session_details`, `StatusNamedSessionDetail` in
  `internal/api/huma_types_patches.go`). It names no template, so it does not
  say which agent runs each session.
- `gc session list` lists session rows only. Its `--state` filter takes
  `active`, `suspended`, `closed` and `all`, and none of them lists a named
  session that has no row.

**Gap.** No one read gives both a named session's identity and the agent it
runs. The pass joins the config's named sessions with the roster
(`gascity.NamedSession.Address`), two reads gctk already makes. For a named
session with no name of its own, which is every named session the pack
declares, the identity is the qualified name of the agent it runs. For one with
a name of its own, the identity swaps the template at the end of that qualified
name for the name. A roster that names no such agent, or more than one, leaves
the address unknown, and the pass fails its run for a listed agent's session in
that state. The API's status view is not used. It would add an HTTP read to a
pass that otherwise reads gc's CLI, and its identities would still need the
config's templates to tell which listed agent runs each one. Once a Gas City
release wakes a session on its mail as gastownhall/gascity#1966 rules, the pass
retires and this join goes with it.

## How often the case occurs here

- The description of tk-63he6lg gives the closes of the city's witness sessions on
  2026-09-08, 2026-10-18 and 2026-10-27, and two rigs that joined the city in
  that time. It also gives a week of mail events: most witnesses got no mail at
  all, so in a quiet rig the next mail sent with `--notify` can be weeks away.
- On 2026-12-14 between 12:02 and 12:05 UTC, the mechanik closed two
  witnesses' sessions and created new ones. Each witness had no session row for
  under a minute (`bead.closed` and `session.created` in `gc events`, and a
  `gc session list --json` read in that window that held no row for one of
  them).
- On 2026-12-14 the mayor, a named session the mail-notify orders do not list,
  had no session, and its mailbox had held unread mail from the mechanik since
  2026-11-29.
