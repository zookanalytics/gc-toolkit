package session

import (
	_ "embed"
	"path/filepath"
	"regexp"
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

// cdWord is a cd that starts a command or follows a separator, with the word
// it enters.
var cdWord = regexp.MustCompile(`(?:^|[;&|(\n])\s*cd\s+("[^"]*"|'[^']*'|[^\s;&|)]+)`)

// shellWord is a run of the characters a path in a command holds, with those
// that make a word a shell expansion, so that such a word stays whole.
var shellWord = regexp.MustCompile(`[A-Za-z0-9_./~${}-]+`)

// NamedDocs is each Markdown file a shell command names, as a clean absolute
// path, in the order the command first names it: each word whose name ends in
// .md, read against the directory the last cd before it enters, or against cwd
// where no cd comes before it. A word the shell would expand, such as one that
// holds a variable, shows no path, and nor does a relative word after a cd into
// such a word. Two paths come out wrong. A word is a run of shellWord's
// characters, so a path that holds any other, such as a quoted space, reads as
// its part after the last one. And a cd inside parentheses still moves the
// words after the closing one, where the shell has left the subshell's
// directory.
func NamedDocs(command, cwd string) []string {
	type entered struct {
		at  int
		dir string
	}
	var cds []entered
	dir := cwd
	for _, m := range cdWord.FindAllStringSubmatchIndex(command, -1) {
		dir = enter(dir, strings.Trim(command[m[2]:m[3]], `"'`))
		cds = append(cds, entered{m[0], dir})
	}
	var docs []string
	seen := map[string]bool{}
	for _, m := range shellWord.FindAllStringIndex(command, -1) {
		word := command[m[0]:m[1]]
		if !strings.EqualFold(filepath.Ext(word), ".md") || strings.ContainsAny(word, "~${}") {
			continue
		}
		base := cwd
		for _, cd := range cds {
			if cd.at < m[0] {
				base = cd.dir
			}
		}
		if !filepath.IsAbs(word) {
			if base == "" {
				continue
			}
			word = filepath.Join(base, word)
		}
		if word = filepath.Clean(word); !seen[word] {
			seen[word] = true
			docs = append(docs, word)
		}
	}
	return docs
}

// enter is the directory a cd into word leaves the shell in from dir, or empty
// where the shell would expand word or dir is not known.
func enter(dir, word string) string {
	switch {
	case strings.ContainsAny(word, "~$`{}"):
		return ""
	case filepath.IsAbs(word):
		return filepath.Clean(word)
	case dir == "":
		return ""
	}
	return filepath.Join(dir, word)
}

// Polecat reports whether template, a session's GC_TEMPLATE, names the polecat
// class, as <rig>/<pack>.polecat and <rig>/<pack>.polecat-<variant> do.
func Polecat(template string) bool {
	base := template[strings.LastIndex(template, ".")+1:]
	return base == "polecat" || strings.HasPrefix(base, "polecat-")
}
