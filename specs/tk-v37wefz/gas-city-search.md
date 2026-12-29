---
name: Gas City search for detaching a tab from a sitting that has ended (tk-v37wefz)
description: The primitives searched in Gas City and tmux for detaching an operator's tab from a converse sitting once the sitting has ended, why Gas City's drain-check, session list and events do not tell that a sitting ended, how the watch finds its client, its session and the city's tmux server from Gas City's own records, the hold on a stop while a client is attached and why the change is not an accommodation of it, with this city's census, and why gctk holds the logic. Read it when reviewing gctk session detach-when-ended, the tmux adapter or the watch gc-helm's engage runs, as AGENTS.md asks of a change that adds operational surface.
---

# Gas City search for detaching a tab from a sitting that has ended

This change adds one gctk verb, `gctk session detach-when-ended`, a tmux
adapter in gctk, the terminal a process runs on to the host adapter's process
table, and one read to gctk's runtime adapter, `SessionSocket`. gc-helm's
engage runs the verb beside each attach of its tab to a converse sitting. The
change adds no order, script, metadata key, bead kind or state. The watch stands
in for an attach Gas City does not ship, and its warrant is
[warrants.md](../../docs/warrants.md#the-detach-once-a-sitting-has-ended)'s
*The detach once a sitting has ended*. Each need below
names the primitive searched, at `gastownhall/gascity`
[a389789c52](https://github.com/gastownhall/gascity/tree/a389789c5255f9262bc4fe39695c03d2efab9641)
(2026-12-27), the merge-base of the fork build this city runs, and in gc 1.4.3
and tmux 3.8a as this host runs them.

## The need

A tab attached to a converse sitting holds the sitting's session up after the
sitting has finished, until someone presses a key in it. At
2026-12-28T07:53:41Z the city's tmux server had seven clients on sittings, and
four of them were on sessions that had acknowledged their stop. Their
conversations had closed between 06:28Z and 06:35Z. At 09:32Z the same four
clients were still attached, about three hours after their conversations
closed. Each count is `tmux -L <city> list-clients` with each client's
session and that session's `GC_DRAIN_ACK`. The operator asked for the tab to
leave: "maybe it's possible to have gc-helm.sh know how to disconnect when a
session is completed by default?" (tk-mnqvxga).

## Detach one client from a session

**Gas City: not covered.** `gc session --help` lists attach, close, kill,
list, logs, new, nudge, peek, pin, prune, rename, reset, submit, suspend,
unpin, wait and wake, and no detach. `gc session attach` takes `--no-start` and
`--wait-timeout` alone, and the tmux provider's attach is a plain
`tmux attach-session -t <name>` on the caller's terminal (`Provider.Attach` in
[internal/runtime/tmux/adapter.go](https://github.com/gastownhall/gascity/blob/a389789c5255f9262bc4fe39695c03d2efab9641/internal/runtime/tmux/adapter.go),
`attachCommandArgs` in
[server_socket_probe.go](https://github.com/gastownhall/gascity/blob/a389789c5255f9262bc4fe39695c03d2efab9641/internal/runtime/tmux/server_socket_probe.go)).
`gc runtime drain-ack` writes the acknowledgement and pokes the controller,
and detaches nothing: its help says it "Sets GC_DRAIN_ACK metadata on the
session, then pokes the controller socket", as does
[the CLI reference](https://docs.gascity.com/reference/cli#gc-runtime-drain-ack).
A search of gastownhall/gascity's issues and pull requests for "detach" on
2026-12-28 found none about detaching a client when its session drains.

**tmux: covered, and composed.** `detach-client -t <tty>` detaches the one
client on that terminal and leaves the session's other clients. `list-clients
-F` gives each client's terminal and session, and `#{NAME}` in the format reads
`NAME` from that session's environment, falling back to the server's global
environment, which on the city's server holds neither key the watch reads. The
tmux adapter is these two calls.

## Know that a sitting has ended

The watch ends a sitting by two records: the session's acknowledgement of its
stop, and the conversation's status.

The acknowledgement under the v2 reconciler this city runs is the session row's,
and `GC_DRAIN_ACK` in the session's tmux environment mirrors it once the row's
ack has committed (`rowAckedDrainOps`, and `providerDrainOps.setDrainAck`, which
runs `tmux set-environment -t <session> GC_DRAIN_ACK 1`, in
[cmd/gc/cmd_runtime_drain.go](https://github.com/gastownhall/gascity/blob/a389789c5255f9262bc4fe39695c03d2efab9641/cmd/gc/cmd_runtime_drain.go)).
An ack Gas City refuses writes no mirror. The searched reads of it:

- **`gc runtime drain-check`: not covered.** It answers draining from
  `GC_DRAIN`, which a drain request (`gc runtime drain`) sets, or from the
  session row's state, which reads draining once the controller has begun
  stopping the session (`newRuntimeDrainCheckCmd`'s help and
  `reportRuntimeDrainCheck`, same file). It reads draining for a sitting only
  asked to wind down, so it cannot say the sitting acknowledged.
- **`gc session list --json`: not covered.** A held sitting's row reads
  `{"state":"draining","attached":false}`, the same state as drain-check's,
  and no field for the ack. Its `attached` read false for the held sittings
  above while tmux counted one client on each.
- **Gas City's events: not covered.**
  [internal/events/events.go](https://github.com/gastownhall/gascity/blob/a389789c5255f9262bc4fe39695c03d2efab9641/internal/events/events.go)
  names no event for an acknowledgement: `session.draining` is a drain
  request's, and `session.stopped` comes after the stop.

So the watch reads the mirror, in the same `list-clients` call that finds its
client. The acknowledgement alone is not the sitting's end. An operator's ack
from outside a sitting (`--operator`) is never refused for work the sitting
holds, and a staying sitting may ack its own stop while its conversation stays
open under its alias, so the mark can stand on a sitting whose conversation it
still holds. So the watch also reads the
conversation from its store, and its rule is `conversation.Ended`: closed, or
open and assigned to `human`, the two endings gc-helm's engage prints once an
attach returns.

## Find the sitting's client, its session and the city's server

- **The client** is the one on the terminal the watch runs on, which gc-helm's
  attach shares. A background job's input is `/dev/null`, so the watch reads
  its terminal from the process table (`ps -o tty=`) through the host adapter.
- **The session**: Gas City writes `GC_SESSION_ID` into each session's tmux
  environment when it starts it (`RuntimeEnv` in
  [internal/session/lifecycle.go](https://github.com/gastownhall/gascity/blob/a389789c5255f9262bc4fe39695c03d2efab9641/internal/session/lifecycle.go)),
  and tells its sessions apart by it (`runtimeSessionMatchesBead` in
  [internal/session/manager.go](https://github.com/gastownhall/gascity/blob/a389789c5255f9262bc4fe39695c03d2efab9641/internal/session/manager.go)).
  The watch reads it on its client's row and trusts the mark only on a row that
  names the sitting's session, so it reads no session list.
- **The server**: Gas City runs the city's sessions on `[session] socket`, else
  the city's effective name (`tmuxConfigFromSession` in
  [cmd/gc/providers.go](https://github.com/gastownhall/gascity/blob/a389789c5255f9262bc4fe39695c03d2efab9641/cmd/gc/providers.go),
  `loadedCityName` in
  [cmd/gc/effective_identity.go](https://github.com/gastownhall/gascity/blob/a389789c5255f9262bc4fe39695c03d2efab9641/cmd/gc/effective_identity.go)),
  reached with `-L <name>`, or `-S` for an absolute path (`SocketPath` in
  server_socket_probe.go). The runtime adapter's `SessionSocket` reads it from
  `gc config show --json` and the site binding, as its `CityName` reads the
  name.

## The hold this change leaves as it is

Gas City refuses a stop while any client is attached to the session. This is
the destructive-action fence's attach leg (`stopFenced` and `attachLeg` in
[cmd/gc/reconcile_session_fence.go](https://github.com/gastownhall/gascity/blob/a389789c5255f9262bc4fe39695c03d2efab9641/cmd/gc/reconcile_session_fence.go)),
which `TestFencedStopNeverKillsAttached` in
[cmd/gc/reconcile_effect_stop_test.go](https://github.com/gastownhall/gascity/blob/a389789c5255f9262bc4fe39695c03d2efab9641/cmd/gc/reconcile_effect_stop_test.go)
pins as GUAR-006: an attached client is a terminal a person may be reading, and
a stop would destroy the pane under them. Gas City tries the stop again after
waits that double from 10 seconds to 5 minutes (`vetoBackoff` in
[cmd/gc/allocator_backoff.go](https://github.com/gastownhall/gascity/blob/a389789c5255f9262bc4fe39695c03d2efab9641/cmd/gc/allocator_backoff.go)).

The change does not avoid, mirror or work around that hold, so it is not an
accommodation, and no source fix is owed. The hold's reason holds in this city,
and every client the reason covers keeps holding the stop: a tab on a sitting
still going, a tab the operator moved to another session, and a plain
`gc session attach`. The exception is a tab moved while the watch reads the
conversation, which the watch can detach from the session it moved to
(`Watch.Run` in services/gctk/session/detach.go). That detach stops nothing, so
no pane is destroyed under a reader. What changes is that a tab engage opened
leaves once its sitting has ended and there is nothing left to read, and Gas
City's stop then runs as written. The census above is what the hold costs this
city when no tab leaves.

## Why gctk holds the logic

The watch decides and acts: it reads two records, judges the sitting ended, and
detaches. AGENTS.md puts new pack logic in gctk unless gctk cannot hold it or is
inappropriate for it. gctk holds it with one adapter of its own, for tmux,
which is an outside system with its own server and its own fake. The runtime
adapter already read the city's config, the store adapter reads the
conversation, and the conversation package keeps the assignee rule.

gc-helm.sh grows by one helper, `engage_attach_watched`, which starts the watch
beside the attach and stops it once the attach returns, and by the line engage
prints when the watch could not run. gctk cannot hold that helper without
running the attach itself, which would put the attach behind gctk, so that a
missing or failing gctk breaks it, and which is the wrapper around engage's
attach that the parked epic tk-uipsrmt holds.
