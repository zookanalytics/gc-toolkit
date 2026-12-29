package gcbd

import (
	"slices"
	"strings"
	"testing"
)

// A bead's thread is read in one `gc bd comments --json`, each comment's text
// in bd's order. bd answers a thread with no comment with an empty array, and
// an id it cannot resolve with an error object and exit 1.
func TestReadCommentsReadsTheThread(t *testing.T) {
	log := stubWriter(t)
	t.Setenv("STUB_REPLY", `[{"id":"c-0001","issue_id":"tk-1","author":"gc-toolkit.polecat","text":"## Implement\nthe first","created_at":"2026-12-19T07:00:00Z"},
{"id":"c-0002","issue_id":"tk-1","author":"gc-toolkit.polecat","text":"the second","created_at":"2026-12-19T08:00:00Z"}]`)
	got, err := New().In("/rig/.beads").ReadComments("tk-1")
	if err != nil || !slices.Equal(got, []string{"## Implement\nthe first", "the second"}) {
		t.Fatalf("ReadComments = %q, %v", got, err)
	}
	if got, want := ranArgs(t, log), "bd --db /rig/.beads comments tk-1 --json"; got != want {
		t.Fatalf("the read ran %q, want %q", got, want)
	}
	for _, empty := range []string{`[]`, `null`} {
		t.Setenv("STUB_REPLY", empty)
		if got, err := New().ReadComments("tk-1"); err != nil || len(got) != 0 {
			t.Errorf("the reply %s read as %q, %v", empty, got, err)
		}
	}
	for _, reply := range []string{`[{"id":"x"}]`, ``, `{"text":"one"}`} {
		t.Setenv("STUB_REPLY", reply)
		if got, err := New().ReadComments("tk-1"); err == nil {
			t.Errorf("the reply %q read as %q", reply, got)
		}
	}
	t.Setenv("STUB_REPLY", `{"error":"resolving tk-1: no issue found matching \"tk-1\"","schema_version":1}`)
	t.Setenv("STUB_EXIT", "1")
	_, err = New().ReadComments("tk-1")
	if err == nil || !strings.Contains(err.Error(), "no issue found") {
		t.Errorf("an id bd cannot resolve read as %v", err)
	}
}
