package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/git"
	"github.com/zookanalytics/gc-toolkit/services/gctk/scenario"
)

// The checkout reads a scenario's tree at a commit, which the due rule
// compares between a check's commit and HEAD, and a commit or a path the
// checkout lacks reads as no tree.
func TestTheScenarioCheckoutReadsATreeAtACommit(t *testing.T) {
	dir := t.TempDir()
	scen := filepath.Join(dir, "promptfoo", "scenarios", "tk-aaa")
	if err := os.MkdirAll(scen, 0o755); err != nil {
		t.Fatal(err)
	}
	gitDo := func(args ...string) {
		t.Helper()
		if _, err := git.Output(dir, append([]string{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false"}, args...)...); err != nil {
			t.Fatal(err)
		}
	}
	commit := func(text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(scen, "task.txt"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		gitDo("add", "-A")
		gitDo("commit", "-q", "-m", text)
	}
	gitDo("init", "-q")
	commit("one")
	c := scenarioCheckout{dir}
	first, err := c.Head()
	if err != nil || len(first) != 40 {
		t.Fatalf("Head = %q, %v", first, err)
	}
	commit("two")
	head, _ := c.Head()
	path := "promptfoo/scenarios/tk-aaa"
	was, ok1 := c.Tree(first, path)
	now, ok2 := c.Tree(head, path)
	if !ok1 || !ok2 || was == now || len(now) != 40 {
		t.Errorf("the scenario's trees = %q %v, %q %v; want two different trees", was, ok1, now, ok2)
	}
	if _, ok := c.Tree(strings.Repeat("3", 40), path); ok {
		t.Error("a commit the checkout lacks read as a tree")
	}
	if _, ok := c.Tree(head, "promptfoo/scenarios/tk-zzz"); ok {
		t.Error("a path the commit lacks read as a tree")
	}
}

// A pass run by the order whose declaration did not write fails, so Gas City
// keeps its output, and one that wrote it exits 0.
func TestARunWhoseDeclarationDidNotWriteFails(t *testing.T) {
	var stderr strings.Builder
	t.Setenv(gascity.OutcomeFile, filepath.Join(t.TempDir(), "missing", "outcome.json"))
	if err := declareScenarioOutcome(&stderr, scenario.Outcome{Held: "pid 7 since 10:00"}); err != exit(1) ||
		!strings.Contains(stderr.String(), "did not take its declaration") {
		t.Errorf("a declaration that did not write = %v, %q; want exit 1 naming the write", err, stderr.String())
	}
	file := filepath.Join(t.TempDir(), "outcome.json")
	t.Setenv(gascity.OutcomeFile, file)
	if err := declareScenarioOutcome(&stderr, scenario.Outcome{Held: "pid 7 since 10:00"}); err != nil {
		t.Errorf("a declaration that wrote = %v", err)
	}
	if b, err := os.ReadFile(file); err != nil || !strings.Contains(string(b), `"outcome":"skipped"`) {
		t.Errorf("the outcome file = %q, %v", b, err)
	}
}

// A pass run by the order declares a skip when another pass held the lock, and
// the scenarios it left due when it reached its deadline, and nothing else.
func TestARunDeclaresASkipOrTheScenariosItLeft(t *testing.T) {
	if o := scenarioOutcome(scenario.Outcome{Held: "pid 7 since 10:00"}); o.Outcome != gascity.Skipped || !strings.Contains(o.Reason, "pid 7") {
		t.Errorf("a held pass declares %+v", o)
	}
	o := scenarioOutcome(scenario.Outcome{Stopped: true, Left: map[string]string{"tk-bbb": "its model changed", "tk-aaa": "a check is not complete"}})
	if o.Outcome != gascity.Partial || !slices.Equal(o.Scopes, []gascity.OutcomeScope{
		{Scope: "tk-aaa", Reason: "a check is not complete"}, {Scope: "tk-bbb", Reason: "its model changed"}}) {
		t.Errorf("a pass that reached its deadline declares %+v", o)
	}
	if o := scenarioOutcome(scenario.Outcome{Due: 2, Graded: 6}); o.Outcome != "" {
		t.Errorf("a pass that ran what was due declares %+v", o)
	}
}
