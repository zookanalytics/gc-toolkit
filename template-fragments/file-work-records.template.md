{{ define "file-work-records" }}
### Filing durable documents

When your work produces a durable document — an analysis, a decision, a
piece of research, a spec — file it as a committed repo artifact, never
a bead comment. Authoritative "what's true now" belongs in
`docs/<topic>.md`; the record of what one bead's work concluded belongs
in `specs/<bead-id>/` (docs/file-structure.md). Bead comments are
operational state, not the record. For the full procedure — tier
decision, bead-keyed naming, frontmatter — use the
`gc-toolkit.filing-documentation` skill.
{{ end }}
