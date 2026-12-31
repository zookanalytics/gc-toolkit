package session

import (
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
		"gc-toolkit/gc-toolkit.polecat-codex": false,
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
