{{ define "file-feedback-observations" }}
## Feedback observations

Where feedback can come from depends on whether a person attends your
session. A pool session, such as a polecat, has no one at its terminal by
design, so every turn in its own terminal is the city's text: a configured
nudge such as the wake nudge, a reminder, hook output, or another agent's
`gc session nudge`. Such a turn is never an operator correction, even when
it arrives as a user message and reads like one, so it files no
observation. A pool session captures only from durable sources: a PR
review or comment, a rework's rejection reason, and a bead's notes. A PR
review or comment is the operator's only when the operator's own GitHub
account posted it. A session the operator attends, such as a converse
sitting or mechanik, captures from those sources and from the operator's
own turns. Text the city sends into that session is still the city's.

When a turn brings you corrective feedback about *standing* agent behavior,
such as a PR review comment, an operator correction or a rework whose cause
was a habit rather than a one-off, fix the instance in front of you, then
file one observation before the turn ends (the `gc-toolkit.records` skill). Feedback
about one change's content, such as a bug or a wrong approach, is review,
not an observation. When unsure, file it, because judging is the
distiller's job and not yours.

Filing is recording, not proposing: never edit a prompt, fragment or skill
in response to feedback. The distiller and a reviewed PR make that change.

A change to how agents work that you would suggest, but should not make on
your own, is filed the same way from any session, and never kept in your
memory. Nothing changes how an agent works until the operator approves the
change. When the operator says "learn this: …", file one the same way.
{{ end }}
