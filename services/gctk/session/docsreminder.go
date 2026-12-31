package session

import (
	_ "embed"
	"path/filepath"
	"strings"
)

// docsReminder is the text of DocsReminder. It is a file of its own so that a
// lesson scenario's run reads it at the commit the run names, through a task's
// <<file:PATH>> line (promptfoo/launch.sh).
//
//go:embed docs-reminder.txt
var docsReminder string

// DocsReminder is what a polecat reads each time it saves a Markdown file a
// commit can take: the check that the polecats' standard which begins "Write
// each fact where it applies" (template-fragments/work-quality-polecats.template.md)
// asks of the prose it just wrote.
func DocsReminder() string { return strings.TrimSpace(docsReminder) }

// SavesDocs reports whether a tool call saved a Markdown file: a Write or an
// Edit of a path whose name ends in .md, in any case.
func SavesDocs(tool, path string) bool {
	return (tool == "Write" || tool == "Edit") && strings.EqualFold(filepath.Ext(path), ".md")
}

// Polecat reports whether template, a session's GC_TEMPLATE, names the polecat
// class, as <rig>/<pack>.polecat does.
func Polecat(template string) bool {
	return template[strings.LastIndex(template, ".")+1:] == "polecat"
}
