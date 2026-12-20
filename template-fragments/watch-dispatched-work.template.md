{{ define "watch-dispatched-work" }}
## Addressing: pools versus named agents

A **pool** (polecat, polecat-codex, proactive) takes a sling, which pours a
workflow its members claim:

```
gc sling <rig>/<pool> <bead> --on <formula>
```

A **named agent** (mechanik, witness, refinery, keeper) takes its work
in the form it finds it by, at the name `gc agent list` prints. The mechanik
claims through its hook, so it takes a route, and a nudge when the bead is
ready now, because a route alone gives a running agent no turn:

```
gc sling <qualified-name> <bead> --no-formula --no-convoy
gc session nudge <qualified-name> "<bead> is routed to you and ready"
```

The refinery and the keeper list the beads assigned to them, so they take the
assignee in place of the route. The witness takes mail. A bead that still waits
is handed over only once its wait lands, so no agent is handed work it cannot
act on yet. The `work` skill gives each agent's command.

`<binding>` is the name the city imports the gc-toolkit pack under, which gc puts
in front of its skills: `gc-toolkit` in `gc-toolkit.work`. A script called through
`gc <binding> scripts-dir` is that pack's own copy, whichever pack the calling
agent comes from.

A converse sitting is neither a pool nor a named agent: a conversation waits in
the operator's queue, assigned to `human`, and `gc-helm engage` spawns the sitting
when the operator engages it from the board. The `work` skill has the rest of
sending work.

## Dispatched work is file-and-forget

The default after `gc sling` is file-and-forget: the bead is the contract, and
nothing here reads it again. A follow-up that is BLOCKED on another bead waits on
it, and starts by itself once it lands (the `waits` skill):

```
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
GCTK_SCRIPTS_DIR="$(gc <binding> scripts-dir)" "$GCTK" bead wait <bead> --for <blocker> --then start --route <rig>/<pool> --reason "<why it waits>"
```

When the work skill's intake rule leaves the follow-up for the operator to
place, the command refuses and prints the call to run instead: the call above
with `--then placement` in place of `--then start --route <rig>/<pool>`, which
has the follow-up wait for their placement.

A blocked follow-up never takes a watcher. A watch held in your context is a
dispatch invisible to everyone else and gone when the session ends.

The one sanctioned watch: a human is in THIS conversation right now, waiting on
the outcome. Then spawn exactly one bounded terminal-status watch — it reports
closed or not-closed, and you do not read the work product:

```
Monitor(
  command: '"$(gc <binding> scripts-dir)/gc-bd-watch.sh" <bead>',
  description: "watching <bead>",
  persistent: true,
)
```

`persistent: true` is load-bearing (beads outlive Monitor's default
300s timeout), and one watcher per bead — never a second subscription
via `Bash(run_in_background: true)`. `gc-bd-watch.sh` wraps `gc events`
and exits at a terminal status; act on `"type":"status_change"`, read
`.to` (`blocked` needs intervention, not just `closed`). No human
waiting means no watcher — not even "to report back later"; the record
carries the outcome.
{{ end }}
