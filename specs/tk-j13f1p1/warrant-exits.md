---
name: Warrant exits with no upstream item
description: The disposition proposed for each warrant whose trigger names no upstream item, from the pass that made every trigger in docs/warrants.md name the upstream item it waits on or say upstream has none. Each row gives what the pack does itself, what it uses from Gas City, what it waits on, the near misses read and set aside, and the disposition, read at upstream's heads on 2026-12-31.
---

# Warrant exits with no upstream item

Every trigger in [warrants.md](../../docs/warrants.md) names the upstream item
it waits on, with whether upstream ships it, is building it or has only
proposed it and whose word stands behind it, or it says upstream has none. This
record holds a row for each entry that says none, in whole or in part, and for
the one warrant the pass dropped. The reads were made on 2026-12-31 at
`gastownhall/gascity` main fcd6c055e8f4, `gastownhall/beads` main 1be6f10b5bcd
and `gastownhall/gascity-packs` main d2eca32560b1.

Each disposition is proposed until the operator merges the change that adds
this record, and a review comment on that change can change a row.

- **Keep, saying none.** The warrant stays, because it still marks a place
  where the pack goes beyond Gas City, and its trigger says upstream has no
  item.
- **Drop the warrant.** Upstream's own words put the mechanism outside Gas City,
  so the pack keeps it as logic of its own, which needs no warrant.

A near miss is an upstream item that was read and does not cover the need. A
local upstream finding is a bead in this rig that records the gap for upstream,
and sending it upstream is the operator's call. No row recommends testing a
move onto a near miss, so the pass files no test bead.

## The work formula's overrides: preflight-tests and self-review

- **The pack's part.** `gctk rig` runs the rig's checks and keeps each result
  against the commit it ran at, in the rig clone's git common directory, so the
  polecats that start from one base share one run. `self-review` loops over
  those records and asks a person through a human gate when a check stays red.
- **From Gas City.** The steps of core's polecat base, which the formula
  overrides.
- **What it waits on.** A record of a check per commit in Gas City. Upstream has
  no item for it.
- **Near miss.** bd's provenance log (`bd provenance record`, in bd 1.4.2)
  appends an event that binds an issue to a git SHA. It needs an issue to bind
  the event to and lives in the store, while the pack's record is keyed to the
  commit alone and is read without a store.
- **Disposition.** Keep, saying none.

## The work formula's overrides: submit-and-exit

- **The pack's part.** The step holds the anchor and the store-only exit, and
  once the handoff is written it removes the run's worktree with its local
  branch.
- **From Gas City.** Core's own variants remove their trees the same way.
- **What it waits on.** The retirement of the merge and work nouns it holds,
  which is the pack's own work.
- **Disposition.** Keep, naming the pack's own work.

## Suspended store backup

- **The pack's part.** An order backs up each suspended rig whose store
  inherits the city's endpoint (`orders/suspended-store-backup.toml`).
- **From Gas City.** `mol-dog-backup` backs up every rig it does not leave
  cold. Since Gas City 1.6.0 it backs up a suspended rig that is not a proxied
  server once, when the rig's last backup predates its suspension.
- **What it waits on.** A backup that keeps up with the writes a suspended
  rig's store takes. Upstream has no item for it, and the rule Gas City 1.6.0
  states leaves a suspended rig cold on purpose, so upstream is unlikely to add
  one.
- **Note.** No rig of the city was suspended on 2026-12-31, so the order backed
  up nothing that day.
- **Local upstream finding, the operator's to send.** tk-beh02q5: Gas City's
  backup order skips a suspended rig that shares the city's database server, so
  that rig's writes reach no backup. It was written before Gas City 1.6.0's one
  catch-up backup, so its account of the order needs that change before it is
  sent.
- **Disposition.** Keep, saying none.

## Priority following

- **The pack's part.** An order keeps each bead's claim priority derived from
  the bead it follows, such as its epic, and the operator's priority move
  shifts it (`orders/queue-priority.toml`).
- **From Gas City.** Ready work in canonical order by each bead's own priority,
  in Gas City and in bd.
- **What it waits on.** An inherited or derived claim priority, or a work query
  that orders by a parent's priority. Upstream has no item for it.
- **Near miss.** beads #8918, an outside contributor's open issue, proposes a
  `bd ready` sort by how much work waits behind an issue. It ranks an issue by
  its dependents, not by the priority of the bead it follows.
- **Disposition.** Keep, saying none.

## gh write containment

- **The pack's part.** A guard on each agent's `gh` refuses a write to a
  repository outside the origins of the agent's rig, and a city-scope agent's
  guard allows every rig's origin.
- **From Gas City.** Nothing scopes an agent's own writes.
- **What it waits on.** Per-agent write scoping. Upstream has no item for it.
- **Near miss.** A maintainer ruled on 2026-06-28 for a per-rig list of
  commands Gas City refuses (gascity #2648) and for a hardened container
  runtime for agents (#705), and nothing implements either. A list of commands
  names no repository that a write goes to.
- **Disposition.** Keep, saying none.

## Accept's lock

- **The pack's part.** A lock file per bead, which Accept holds from its live
  read to its last write, and which a placement and a first reaction's exit
  hold across their writes.
- **From Gas City.** `gc sling`'s per-bead launch lock, and its refusal of a
  second launch of a formula while the first root is live.
- **What it waits on.** A launch that refuses a second root under a caller's
  key whatever the first root's status, and a lock a caller holds across
  several writes. Upstream has no item for either.
- **Near miss.** `molecule.Attach` returns the sub-DAG already poured under a
  caller's idempotency key on the same workflow root, closed or not, unless it
  failed (`findExistingAttach`). It works inside a workflow, and a launch from
  a bead never reaches it, since `gc formula cook --attach` pours a graph.v2
  formula through `molecule.Instantiate`. bd's `--if-revision` (beads #7203,
  merged) guards one write at a time.
- **Disposition.** Keep, saying none.

## The land lock

- **The pack's part.** `gctk refinery land` runs the land under a lock file per
  bead, taken without waiting, and refuses a second land of the bead.
- **From Gas City.** Its per-bead lock, which guards its own launches inside one
  command.
- **What it waits on.** A gc command that runs a caller's command under a bead's
  lock and refuses a second holder at once, for which upstream has no item. Or
  a land that never outlives the tool call that starts it, which is the pack's
  own work.
- **Disposition.** Keep, saying none and naming the pack's own work.

## A merged PR's refused close

- **The pack's part.** When bd refuses to close a bead whose merge the landing
  order verified, the order records the `pull_request_merged_close_refused`
  exception with a gate for a person.
- **From Gas City.** bd's human gate, which the exception's gate composes. Gas
  Town's reconcile tries the close again on its next run and escalates nothing.
- **What it waits on.** Gas Town's reconcile escalating a close it cannot make.
  Upstream has no item for it, and no open pull request on the reconcile
  changes its failed close.
- **Local upstream finding, the operator's to send.** tk-xspid8r: Gas Town's
  reconcile closes a merged PR's bead with no work record, so in a city that
  enforces Gas City's work-record gate the close is refused on every run and
  nobody is told. Its fix writes a work record on the close. That removes one
  cause of a refused close, and it does not ask the reconcile to escalate a
  close it cannot make.
- **Disposition.** Keep, saying none.

## Saved GitHub read

- **The pack's part.** The PR watch saves GitHub's facts about each pull
  request, such as its reviews, required checks, review threads and labels, on
  the bead that owns it, and the displays and the landing order read them
  there.
- **From Gas City.** The PR readiness monitor, which reads each open PR's check
  rollup and writes keys on a repair bead, and bd's `gh:pr` gate, which reads a
  PR's state and title.
- **What it waits on.** A record of a PR's reviews, required checks and review
  threads where a reader of the PR's own bead finds them. Upstream has no item
  for it.
- **Disposition.** Keep, saying none.

## Approval withdrawal

- **The pack's part.** Once a head changes what a PR does, the landing order
  dismisses each approval given on a commit without that head, and holds the
  merge until none stands.
- **From Gas City.** Nothing. No code there reads or dismisses a review, and a
  failed order is not retried.
- **What it waits on.** A dismissal of the approvals given before a head, or a
  write to GitHub that Gas City keeps until a later pass carries it out.
  Upstream has no item for either.
- **Near miss.** gascity-packs #469 and #470, a maintainer's open pull requests,
  record the GitHub writes the review and pipeline formulas would make as
  commands for a named publisher to run later. They dismiss no review, and they
  hand a write to a publisher instead of keeping it until a later pass carries
  it out.
- **Disposition.** Keep, saying none.

## Asks

- **The pack's part.** An ask is a task on a PR's bead for the review run that
  works it, which no pool claims, and it carries the checks a later run must
  run.
- **From Gas City.** A task bead, the blocks and discovered-from edges bd files
  in its create, and no route.
- **What it waits on.** A request for a PR's branch that the run already
  attached to the PR's bead works. Upstream has no item for it.
- **Near miss.** Since gascity #3559, merged, the PR monitor nudges the worker
  already assigned to a PR's repair bead with the refreshed failures. The
  repair still goes to the repair bead's own worker, not to the run on the PR's
  bead.
- **Disposition.** Keep, saying none.

## Requests to bring a branch current

- **The pack's part.** A task assigned to the refinery asks it to bring a
  branch that has no PR current with its target, and closes once the branch
  holds the target. Work waits on it by a blocks edge.
- **From Gas City.** Nothing brings a branch current. Gas Town's refinery
  rebases a branch only as it lands it.
- **What it waits on.** A way to ask a branch's worker to bring it current.
  Upstream has no item for it.
- **Near miss.** gascity #8709, an outside contributor's issue that no
  maintainer has answered, reports PRs left behind their base under strict
  branch protection. It concerns a PR's branch, and the request is for a branch
  with no PR.
- **Disposition.** Keep, saying none.

## Agent home provisioning

- **The pack's part.** `worktree-setup.sh`, which each agent's `pre_start` runs,
  makes or syncs the agent's home at the default branch's tip, writes its bead
  redirect and its excludes, removes the files gc no longer stages, and reports
  a home it cannot sync.
- **From Gas City.** `work_dir` and `pre_start` in an agent's config, and
  `gc worktree ensure`, which makes a tree for a bead.
- **What it waits on.** The first half is a tree bound to an agent, with a sync
  to the default branch. Upstream is building it only for the agents a city
  does not declare. A maintainer ruled for it (gascity #1181), and #8188, which
  upstream's factory opened and no maintainer has reviewed, builds it. The
  pack's agents are declared, so this half fires only once upstream extends it
  to declared agents. The second half, Gas Town's agents no longer running a
  script of their own at `pre_start`, has no upstream item.
- **Disposition.** Keep, with the first half naming #1181 and #8188 and the
  second saying none.

## Deferred dispatch residual: the failure tracker's and the hand-off's arms

- **The pack's part.** A failure tracker is armed in its create, so the order
  slings it again on a later pass until a cap asks a person. A hand-off's arm
  routes or assigns a bead to the named agent it names once nothing holds it.
- **From Gas City.** `gc sling`, which reports a failed sling through its exit
  and routes a bead at once.
- **What it waits on.** Gas City making a failed dispatch again by itself, and
  a route or an assignment that waits until its bead is ready. Upstream has no
  item for either.
- **Near miss.** bd 1.5 refuses `--claim` on a bead with an open blocker (beads
  #8360), and Gas City reads that refusal as a claim not won (gascity #10319).
  That keeps a handed bead from being claimed early, and does not make the
  hand-off wait. gascity #5679, a contributor's open pull request, has
  `gc sling` refuse to route a blocked bead, and a maintainer's review of
  2026-12-23 asked for that refusal only where the agent claims the bead
  itself. A refusal leaves the hand-off to be slung again once the bead is
  ready, which is what the arm does now.
- **Disposition.** Keep, saying none for the two arms. The entry's main arm
  names #9406, #9666 and #9618.

## Patrol findings

- **The pack's part.** `patrol-finding.sh` keeps one finding per situation key,
  finds it again when the situation recurs and counts the recurrence, and
  keeps it until the problem is resolved.
- **From Gas City.** `gc mail send --dedup`, core's `escalate.sh` incident keys
  and `gc event emit`, none of which keeps state per key until a problem is
  resolved.
- **What it waits on.** A keyed problem record. Upstream has no item for it.
- **Near miss.** `internal/beadstall`, shipped with no caller outside its tests,
  keeps one episode per stalled `in_progress` bead, and gascity #10049, a
  maintainer's open pull request, would file one routed episode bead per
  scheduled workflow that stays red. Each covers one problem of Gas City's own,
  and neither keeps a record for a situation its caller names.
- **Disposition.** Keep, saying none.

## Prompt alert

- **The pack's part.** Two orders mail a person once when Gas City's work
  ladder escalates a seat that waits at a prompt, and send a note once the
  prompt clears, with a ledger that keeps the mail to one per key.
- **From Gas City.** The work ladder's `work.escalated` event with reason
  `nudge_refused`, and mail.
- **What it waits on.** Gas City mailing its escalation recipient for that
  escalation and its clear, or a pack's exec order that can run core's
  escalation hook. Upstream has no item for either.
- **Near miss.** Core's `notify-on-claims-stalled` and
  `notify-on-claims-resumed` orders mail `$GC_ESCALATION_RECIPIENT` through
  core's own `escalate.sh` when an agent's seats stop claiming their work and
  once they claim again. While the stall lasts, `escalate.sh` mails it again
  only as a reminder of an unchanged incident. The orders do not fire for a
  seat at a prompt, whose escalation the claims-stall guard does not read.
  `[session] escalation_to` names an address for a stalled-bead alarm that
  nothing reads yet.
- **Local upstream findings, the operator's to send.** tk-6521737: a pack
  outside the gascity repository cannot run core's `escalate.sh`, and its
  override search walks the pruned `.gc/system/packs` tree. tk-d908yso: prompt
  detection reads Claude Code's dialogs off the screen, so each rewording
  silences it and lets a nudge approve a prompt.
- **Disposition.** Keep, saying none.

## Handled mark

- **The pack's part.** Each headline's update stamps `gc.takeaway_at` on the
  bead, and the first reaction's sweep passes over a bead that carries it.
- **From Gas City.** A run's root as the record of a run, which Gas City holds
  to be ephemeral. In this city a rig's closed roots outlast Gas City's
  collector and the reaper's purge, by no promise Gas City makes, and the
  warrant's evidence ([Handled mark](../../docs/warrants.md#handled-mark)) says
  why.
- **What it waits on.** A lasting record of the runs a bead has had, for which
  upstream has no item. Or a first reaction that no longer needs a mark, which
  is the pack's own work.
- **Near miss.** gascity #3304, a contributor's open pull request on which a
  maintainer asked for three small changes on 2026-12-23, adds
  `gc beads state`, a classifier that derives at each read whether a bead needs
  a person. Whether the sweep could read that in place of the mark is untested,
  and a test waits on the pull request landing.
- **Disposition.** Keep, saying none and naming the pack's own work.

## The stay's gate

- **The pack's part.** A gate of the pack's own type keeps a converse sitting's
  stay until the pull request it stays for is left with only a person's part,
  and the landing order's stay step closes it.
- **From Gas City.** Its session wait, and bd's gates.
- **What it waits on.** A session wait that keeps its promise through an attach
  and a fresh restart and wakes a session that slept, or a gate that resolves
  when a PR is left with only a person's part. Upstream has no item for either.
- **Near miss.** gascity #9323, which upstream's factory opened and which has
  conflicts, keeps an open named session's waits across continuation resets. A
  converse sitting is a manual session that `gc-helm engage` opens, not a
  configured named session, so the change would not cover one.
- **Disposition.** Keep, saying none.

## The stay's hand-back

- **The pack's part.** It records which text of a sitting's transcript is the
  hand-back the sitting posted, and which hand-back a stay began with.
- **From Gas City.** A session's transcript after the session ends, and bd's
  metadata update.
- **What it waits on.** A record of a session's message to a person, with whom
  it waits on. Upstream has no item for it.
- **Near miss.** `gc.awaiting_human` names, on a claimed work bead, the session
  whose claim asked a person, and keeps the work ladder from recycling that
  seat. It records no message, so it cannot tell the message a stay began with
  from a later one. The warrant "Who a sitting waits on", which PR #1891
  (tk-tpjra28) adds, does not cite it yet, and tk-tpjra28 carries a note saying
  so.
- **Disposition.** Keep, saying none.

## The beacon after a compaction

- **The pack's part.** A hook in each Claude overlay prints the session's beacon
  again after a compaction.
- **From Gas City.** `gc prime --hook`, the one command that prints the beacon,
  which its Claude hooks run at a session's start.
- **What it waits on.** Gas City's Claude hooks printing the beacon after a
  compaction. Upstream has no item for it.
- **Local upstream finding, the operator's to send.** tk-6kcn7au: Claude's
  SessionStart hook leaves compaction out, on a premise its PreCompact handoff
  no longer meets. The entry's trigger named it until this pass, and a living
  page carries no pack bead id.
- **Disposition.** Keep, saying none.

## The detach once a sitting has ended

- **The pack's part.** A watch beside each attach detaches the client once the
  session has acknowledged its stop.
- **From Gas City.** A plain tmux attach, the drain acknowledgement, and a stop
  that waits while a client is attached.
- **What it waits on.** An attach that leaves a session once it has
  acknowledged its stop, or a verb that detaches one client. Upstream has no
  item for either.
- **Disposition.** Keep, saying none.

## Who a sitting waits on

- **The pack's part.** A Stop hook in the Claude converse sittings' overlay
  reads the sitting's conversation and its stay, and marks the sitting's tmux
  session with whether it waits on the operator or on work.
- **From Gas City.** The store reads through `gc bd`, the agent overlay that
  carries the hook, and `session_live`, which re-applies the converse
  templates' title line to a running sitting.
- **What it waits on.** Program status, or a session key a pack may write,
  that carries who a session waits on. Upstream has no item for either.
- **Near misses.**
  - gascity #8576, an open design pull request, proposes program status as
    the agent-state source. Its design publishes the program's own report to
    pane options that only its tap writes, and gives a pack no state to write.
  - gascity #9220, an open pull request, shows open human gates in the
    dashboard's "Needs you" queue. It reads gates for the dashboard, and
    publishes nothing a reader on the terminal's side reads.
  - `gc.awaiting_human` (`AwaitingHumanMetadataKey` in
    `internal/beadmeta/keys.go`), on a claimed work bead, names the session
    whose claim asked a person by mail and waits on their decision. It records
    a wait on a person and none on work, and it publishes nothing to tmux.
- **Disposition.** Keep, saying none.

## Main lands only through a PR, dropped

- **The pack's part.** The refinery's land resolves a bead that would land
  `direct` on the rig's default branch to `mr`, so the default branch takes
  work only through a PR (`assets/scripts/refinery-land.sh`).
- **From Gas City.** One merge strategy per rig, which `gc sling` stamps on a
  bead when its caller passes no `--merge`.
- **Upstream's word.** A maintainer closed gascity #2732, which picked the
  merge strategy from the target branch, unmerged on 2026-05-30, and wrote:
  "The intended mechanism is for sling to set the merge strategy so we don't
  hide too much complexity in the refinery. I appreciate the contribution, but
  I believe the right fix is to instead update your workflows to use the
  correct merge strategy based on your integration branch vs. main targets."
  Gas City expresses the choice through the caller's `--merge`, so no primitive
  is missing.
- **Disposition.** Drop the warrant. The refinery's rule stays as the pack's
  own logic, and the two comments that pointed at the entry, in
  `refinery-land.sh` and in the merge strategy variable of
  `mol-refinery-patrol.toml`, no longer point at it.
- **Note.** The ruling puts the choice in the caller's sling, and the pack makes
  it at land time. Moving it is a design change nobody has proposed, and the
  pass files nothing for it.
