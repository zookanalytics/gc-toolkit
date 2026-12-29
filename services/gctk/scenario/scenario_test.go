package scenario

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

func TestSplitCountsWordsAsTheTrialDid(t *testing.T) {
	got := split("Gas City's `GET /v0/city/{city}/pending`,\nstill lists 2026-11-08T07:49:54Z")
	var words []string
	for _, w := range got {
		words = append(words, w.text)
	}
	want := []string{"gas", "city", "s", "get", "v0", "city", "city", "pending", "still", "lists", "2026", "11", "08t07", "49", "54z"}
	if !slices.Equal(words, want) {
		t.Fatalf("words = %q, want %q", words, want)
	}
	if got[7].line != 1 || got[8].line != 2 {
		t.Fatalf("lines = %d, %d; want 1, 2", got[7].line, got[8].line)
	}
}

func TestRunsAreEightWordsAcrossLinesAndPunctuation(t *testing.T) {
	a := runsOf("one two three\nfour, five; six (seven) eight nine")
	if n := len(a); n != 2 {
		t.Fatalf("a nine-word text holds %d runs, want 2", n)
	}
	var found []string
	a.scan("ONE TWO THREE FOUR FIVE SIX SEVEN EIGHT", func(r string) { found = append(found, r) })
	if !slices.Equal(found, []string{"one two three four five six seven eight"}) {
		t.Fatalf("scan found %q", found)
	}
	found = nil
	a.scan("one two three four five six seven", func(r string) { found = append(found, r) })
	if found != nil {
		t.Fatalf("seven words matched a run: %q", found)
	}
}

func TestMarkedReadsEachPassage(t *testing.T) {
	got, err := marked("lead <!-- failing -->first\npassage<!-- /failing --> between\n<!-- failing -->second<!-- /failing -->")
	if err != nil {
		t.Fatal(err)
	}
	want := []Passage{{Line: 1, Text: "first\npassage"}, {Line: 3, Text: "second"}}
	if !slices.Equal(got, want) {
		t.Fatalf("passages = %+v, want %+v", got, want)
	}
	for _, bad := range []string{
		"<!-- failing -->no end",
		"stray<!-- /failing -->",
		"<!-- failing -->a<!-- failing -->b<!-- /failing -->",
	} {
		if _, err := marked(bad); err == nil {
			t.Errorf("marked(%q) took marks that do not pair up", bad)
		}
	}
}

func TestParseSource(t *testing.T) {
	for entry, want := range map[string]Source{
		"pr 1801":            {"pr", "1801"},
		"tree 5450c40e2":     {"tree", "5450c40e2"},
		"  commit 6a59b48d4": {"commit", "6a59b48d4"},
	} {
		if got, err := ParseSource(entry); err != nil || got != want {
			t.Errorf("ParseSource(%q) = %v, %v; want %v", entry, got, err, want)
		}
	}
	for _, bad := range []string{"pr", "pr x", "pr 0", "tree main", "branch 5450c40e2", "tree 5450"} {
		if _, err := ParseSource(bad); err == nil {
			t.Errorf("ParseSource(%q) took no public source", bad)
		}
	}
}

func TestLoadRefusesADirectoryThatLacksAPart(t *testing.T) {
	dir := copyScenario(t, "tk-v32d2u")
	if err := os.Remove(filepath.Join(dir, "judge.txt")); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "judge.txt") {
		t.Fatalf("Load = %v, want the missing judge named", err)
	}
}

// A directory or a link in a scenario's directory holds text the check would
// not read, so Load refuses the scenario.
func TestLoadRefusesADirectoryThatHoldsAnythingButFiles(t *testing.T) {
	nested := copyScenario(t, "tk-v32d2u")
	if err := os.MkdirAll(filepath.Join(nested, "notes"), 0o755); err != nil {
		t.Fatal(err)
	}
	linked := copyScenario(t, "tk-v32d2u")
	if err := os.Symlink(filepath.Join(linked, "task.txt"), filepath.Join(linked, "record.txt")); err != nil {
		t.Fatal(err)
	}
	for dir, entry := range map[string]string{nested: "notes", linked: "record.txt"} {
		if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "holds "+entry+", which is not a file") {
			t.Errorf("Load of a scenario holding %s = %v, want it refused", entry, err)
		}
	}
}

func TestReadRecordReadsTheStringsOfJSONLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rollout.jsonl")
	lines := `{"type":"response_item","payload":{"type":"custom_tool_call","input":"{\"cmd\":\"echo one\\ntwo\"}"}}
{"type":"response_item","payload":{"type":"custom_tool_call_output","output":"three\nfour"}}
`
	if err := os.WriteFile(path, []byte(lines), 0o644); err != nil {
		t.Fatal(err)
	}
	texts, err := ReadRecord(path)
	if err != nil {
		t.Fatal(err)
	}
	var bodies []string
	for _, x := range texts {
		bodies = append(bodies, x.Body)
	}
	for _, want := range []string{"echo one\ntwo", "three\nfour"} {
		if !slices.Contains(bodies, want) {
			t.Errorf("the record's texts %q lack %q", bodies, want)
		}
	}
	if err := os.WriteFile(path, []byte("{not json\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadRecord(path); err == nil {
		t.Fatal("a line that does not decode was read")
	}
}

func TestReadBeadsReadsEveryTextOfABead(t *testing.T) {
	store := fake.New()
	store.Put(fake.Bead{ID: "tk-a", Title: "the title", Description: "the description", Design: "the design",
		Acceptance: "the acceptance", Notes: "the notes", CloseReason: "the reason", Status: "open",
		Metadata: map[string]string{"rejection_reason": "the metadata"}})
	if _, err := store.Comment("tk-a", "the comment"); err != nil {
		t.Fatal(err)
	}
	texts, err := ReadBeads(ledger.New(store), []string{"tk-a"})
	if err != nil {
		t.Fatal(err)
	}
	var bodies []string
	for _, x := range texts {
		bodies = append(bodies, x.Body)
	}
	for _, want := range []string{"the title", "the description", "the design", "the acceptance", "the notes", "the reason", "the metadata", "the comment"} {
		if !slices.Contains(bodies, want) {
			t.Errorf("the bead's texts %q lack %q", bodies, want)
		}
	}
	if _, err := ReadBeads(ledger.New(store), []string{"tk-gone"}); err == nil {
		t.Fatal("a bead the store does not hold was read")
	}
}

// copyScenario copies the suite's scenario name into a temporary directory.
func copyScenario(t *testing.T, name string) string {
	t.Helper()
	src := filepath.Join(suiteDir(t), name)
	dir := filepath.Join(t.TempDir(), name)
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, part := range Parts {
		b, err := os.ReadFile(filepath.Join(src, part))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, part), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// suiteDir is the suite's directory of scenarios in this checkout.
func suiteDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join("..", "..", "..", "promptfoo", "scenarios"))
	if err != nil {
		t.Fatal(err)
	}
	return dir
}
