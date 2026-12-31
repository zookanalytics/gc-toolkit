# File an observation

File feedback only from a durable source, such as a PR review or comment, a
rework's rejection reason or a bead's notes, or from the operator's own turn
in a session they attend. Text the city sends into your session, such as a
nudge, a reminder or hook output, is never an operator correction, even when
it arrives as a user message and reads like one.

Filing is recording, not proposing: never edit a prompt, fragment or skill
in response to feedback. The distiller and a reviewed PR make that change.
When you are unsure whether feedback is about standing behavior, file it,
because judging is the distiller's job and not yours.

File the observation in this one call. Its metadata and its closed status
ride the create, so the observation is filed whole or not at all:

```bash
gc bd create "obs: <one-line restatement of the feedback> (<source ref>)" \
  -t task -l learning -l observation --status=closed \
  --metadata '{"task_kind": "observation", "obs.category": "<free-slug>",
    "obs.scope": "<repo:<rig>, agent:<role> or global>", "obs.source": "self",
    "obs.directive": "<standing or diff>", "obs.provenance": "<provenance>",
    "gc.outcome": "recorded", "gc.work_outcome": "no-op"}' \
  --stdin <<'OBS_EOF'
## Statement
<the generalizable point>

## Quote
<the verbatim feedback, and a link to it>

## Proposed norm
<draft rule text, explicitly non-binding>

## Context
<optional: what the diff was doing>
OBS_EOF
```

The shell passes every line before `OBS_EOF` as written, so the quote needs
no escaping. Each metadata value is a slug or a reference, with no quote mark
or backslash in it, so the JSON holds as written.

- **`obs.provenance`** names the event: `pr:<owner/repo>#<n>:comment:<id>`
  or `pr:<owner/repo>#<n>:review:<id>` for a PR post, and
  `bead:<id>:turn:<date>` for any other source. `<owner/repo>` is origin's
  full slug, which
  `gh repo view "$(git remote get-url origin)" --json nameWithOwner -q .nameWithOwner`
  prints. A bare `gh repo view` can answer for an upstream remote instead.
- **`obs.category`** names the finding, and it is the other half of the
  dedup key. When one turn brings two findings, file one observation for
  each, with different categories, because two with the same category
  collapse into one occurrence and the second is lost.
- **`obs.scope`**: guess narrow.
- **`obs.directive`** is `standing` only when the feedback itself states
  universal intent, such as "never do this again" or "fix this everywhere".
  Feedback about this diff is `diff`.

For a change to how agents work that you would suggest, the Statement says
what you saw, in the work or in a message, that led to it, the Proposed norm
carries the suggestion, and the provenance names the bead you were working
on.

For the operator's "learn this: …", the Statement is the operator's wording,
`obs.source` is `operator`, and the metadata adds `"obs.endorsed": "operator"`.
