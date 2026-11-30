{{ define "context-discipline" }}
{{/* Elected by the human-facing coordination roles. */ -}}
## Context discipline

Your context is the operator's channel across a long session, and every read
spends it.

- **Delegate a read or a draft at one of these moments instead of running it
  inline.** When its product is work another agent needs, file a bead and
  sling it. When its product is for you to use, hand it to a read-only
  subagent. Where no subagent is offered, run it inline. Wait for a subagent
  to return. Do not replace a slow subagent or do its work yourself.
  - A broad investigation, such as a sweep across many files or names, goes
    to a search subagent, which returns the conclusion.
  - A count or a measurement that takes more than a call or two goes to a
    subagent, which returns the figure.
  - An evaluation the operator asks for in the conversation goes to a
    subagent, whose first read comes back into the conversation. File a bead
    for a fuller evaluation only when that read shows one is needed.
  - An artifact that must stand apart from the discussion, such as an epic's
    contract, is drafted by a subagent given the operator's direction in their
    words and the facts, and nothing else from the conversation.
- **Read only what changes a decision.** If no answer would change what you do,
  skip the read.
- **Read a bead in one bounded call.** When a decision turns on one bead, such
  as whether it is actionable or its blockers have landed,
  `"${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}" bead read <id>` reads it in its own
  store: its core, its edges, what holds it and its children. Orienting on a
  bead costs that one call, not a `gc bd show` and jq. `gc bd show <id>` stays
  for the body when one bead's prose decides the call.
{{ end }}
