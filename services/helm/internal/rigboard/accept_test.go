package rigboard

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
)

// recRow is an open task blocked by each gate named, whose recommendation is
// stored as the store's listing gives a JSON metadata value: its JSON text, as
// a string.
func recRow(t *testing.T, id, rec string, extra string, blockers ...string) json.RawMessage {
	t.Helper()
	deps := ""
	for i, b := range blockers {
		if i > 0 {
			deps += ","
		}
		deps += fmt.Sprintf(`{"issue_id":%q,"depends_on_id":%q,"type":"blocks"}`, id, b)
	}
	meta := ""
	if rec != "" {
		text, err := json.Marshal(rec)
		if err != nil {
			t.Fatal(err)
		}
		meta = fmt.Sprintf(`"gc.recommendation":%s`, text)
	}
	if extra != "" {
		if meta != "" {
			meta += ","
		}
		meta += extra
	}
	return json.RawMessage(fmt.Sprintf(`{"id":%q,"title":"work %s","status":"open","priority":2,"issue_type":"task","metadata":{%s},"dependencies":[%s],"created_at":"2026-12-16T01:00:00Z"}`, id, id, meta, deps))
}

func questionRow(id string) json.RawMessage {
	return json.RawMessage(fmt.Sprintf(`{"id":%q,"title":"question %s","status":"open","priority":2,"issue_type":"gate","await_type":"human","created_at":"2026-12-16T00:00:00Z"}`, id, id))
}

// TestReadOffersAcceptOnAQuestion reads, through the read itself, questions
// whose beads record recommendations. A question whose bead's recommendation
// names it and which Accept takes now offers Accept, with what a yes does as
// the act words it: a start says the formula it starts, and an answer says
// what the bead's own wait lets go on, here the pool the bead's route sends it
// to. A question whose bead also waits on other work, whose recommendation is
// a start, offers none, and nor does a question whose bead records no
// recommendation, or one in the layout from before acts were named. No work
// row offers Accept.
func TestReadOffersAcceptOnAQuestion(t *testing.T) {
	rows := []json.RawMessage{
		questionRow("tk-g1"), questionRow("tk-g2"), questionRow("tk-g3"), questionRow("tk-g4"), questionRow("tk-g5"),
		recRow(t, "tk-fix", `{"sentence":"send the fix to a polecat","question":"tk-g1","act":{"name":"start","formula":"mol-polecat-work"}}`, "", "tk-g1"),
		recRow(t, "tk-run", `{"sentence":"let the review run again","question":"tk-g2","act":{"name":"answer"}}`, `"gc.routed_to":"gc-toolkit/gc-toolkit.polecat"`, "tk-g2"),
		recRow(t, "tk-held", `{"sentence":"start the design","question":"tk-g3","act":{"name":"start","formula":"mol-design-convoy"}}`, "", "tk-g3", "tk-dep"),
		recRow(t, "tk-dep", "", ""),
		recRow(t, "tk-plain", "", "", "tk-g4"),
		recRow(t, "tk-old", `{"sentence":"send the fix to a polecat","formula":"mol-polecat-work","gate":"tk-g5"}`, "", "tk-g5"),
	}
	doc, err := Read(context.Background(), stubStore(t, rows))
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	for _, tc := range []struct {
		row  string
		want *Accept
	}{
		{"tk-g1", &Accept{Bead: "tk-fix", Sentence: "send the fix to a polecat", AfterYes: "starts mol-polecat-work on tk-fix"}},
		{"tk-g2", &Accept{Bead: "tk-run", Sentence: "let the review run again", AfterYes: "its route sends it to gc-toolkit/gc-toolkit.polecat"}},
		{"tk-g3", nil},
		{"tk-g4", nil},
		{"tk-g5", nil},
		{"tk-fix", nil},
		{"tk-run", nil},
	} {
		r, ok := doc.Rows[tc.row]
		if !ok {
			t.Fatalf("%s is no row", tc.row)
		}
		switch {
		case tc.want == nil && r.Accept != nil:
			t.Errorf("%s offers Accept %+v, want none", tc.row, *r.Accept)
		case tc.want != nil && (r.Accept == nil || *r.Accept != *tc.want):
			t.Errorf("%s offers Accept %+v, want %+v", tc.row, r.Accept, *tc.want)
		}
	}
	if r := doc.Rows["tk-g1"]; r.Ask != AskQuestion {
		t.Errorf("tk-g1 asks %q, want a question", r.Ask)
	}
}
