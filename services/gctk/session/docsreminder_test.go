package session

import (
	"slices"
	"strings"
	"testing"
)

func TestSavesDocsIsAWriteOrAnEditOfMarkdown(t *testing.T) {
	for _, c := range []struct {
		tool, path string
		want       bool
	}{
		{"Write", "/w/services/helm/README.md", true},
		{"Edit", "/w/docs/architecture.md", true},
		{"Edit", "/w/CHANGELOG.MD", true},
		{"Edit", "/w/services/gctk/session/live.go", false},
		{"Write", "/w/src/templates/readme.ts", false},
		{"Write", "/w/promptfoo/scenarios/tk-a1b2c3/task.txt", false},
		{"Read", "/w/docs/architecture.md", false},
		{"NotebookEdit", "/w/notes.md", false},
		{"Write", "", false},
	} {
		if got := SavesDocs(c.tool, c.path); got != c.want {
			t.Errorf("SavesDocs(%s, %s) = %v, want %v", c.tool, c.path, got, c.want)
		}
	}
}

func TestPolecatIsTheClassAGCTemplateNames(t *testing.T) {
	for template, want := range map[string]bool{
		"gc-toolkit/gc-toolkit.polecat":       true,
		"other-rig/gc-toolkit.polecat":        true,
		"gc-toolkit/gc-toolkit.polecat-codex": true,
		"gc-toolkit/gc-toolkit.polecat-top":   true,
		"gc-toolkit/gc-toolkit.polecatx":      false,
		"gc-toolkit/gc-toolkit.refinery":      false,
		"":                                    false,
	} {
		if got := Polecat(template); got != want {
			t.Errorf("Polecat(%q) = %v, want %v", template, got, want)
		}
	}
}

// The reminder is one paragraph that fits a hook's context whole: Claude Code
// hands a longer one to the model as a file path and a preview.
func TestTheDocsReminderIsOneParagraphAHookCarriesWhole(t *testing.T) {
	r := DocsReminder()
	if r == "" || strings.Contains(r, "\n") || len(r) > 10000 {
		t.Errorf("the reminder is %d bytes over %d lines, want one line under 10,000 characters", len(r), strings.Count(r, "\n")+1)
	}
}

// A command names a Markdown file by a word ending in .md, read against the cd
// before it, as a polecat's call starts with a cd into its worktree. The first
// case is the command a polecat ran to rewrite a docs page's sentence.
func TestNamedDocsReadsEachMarkdownWordAgainstTheCdBeforeIt(t *testing.T) {
	const home, wt = "/home/agent", "/work/tk-a1"
	for _, c := range []struct {
		name, command string
		want          []string
	}{
		{"a python3 edit after a cd", "cd " + wt + " && python3 - <<'EOF'\np = \"docs/human-engagement.md\"\ns = open(p).read()\nopen(p, \"w\").write(s)\nEOF", []string{wt + "/docs/human-engagement.md"}},
		{"a perl edit of two files", "cd " + wt + " && perl -0pi -e 's{a}{b}' docs/a.md services/helm/README.md", []string{wt + "/docs/a.md", wt + "/services/helm/README.md"}},
		{"an absolute path", "perl -pi -e 's/a/b/' " + wt + "/docs/a.md", []string{wt + "/docs/a.md"}},
		{"a word read against its own cd", "cd " + wt + " && cat > a.md <<'EOF'\nx\nEOF\ncd docs && sed -i '' 's/a/b/' b.MD", []string{wt + "/a.md", wt + "/docs/b.MD"}},
		{"no cd", "printf 'x' >> notes/today.md", []string{home + "/notes/today.md"}},
		{"a file named twice", "cd " + wt + " && sed -i '' 's/a/b/' docs/a.md && git diff docs/a.md", []string{wt + "/docs/a.md"}},
		{"a word a variable holds", "cd " + wt + " && cat > \"$S/account.md\" <<'EOF'\nx\nEOF", nil},
		{"a word after a cd into a variable", "cd \"$W\" && perl -pi -e 's/a/b/' docs/a.md", nil},
		{"a word after a cd home", "cd ~/notes && printf x > a.md", nil},
		{"no Markdown", "cd " + wt + " && go test ./... && git add docs/a.md.orig", nil},
	} {
		if got := NamedDocs(c.command, home); !slices.Equal(got, c.want) {
			t.Errorf("%s: NamedDocs = %q, want %q", c.name, got, c.want)
		}
	}
}
