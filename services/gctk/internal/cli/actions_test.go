package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/actions"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	gcfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gh"
	ghfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gh/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// pinActionsTrack makes the command pass over city, hub and store until the
// test ends, for one rig whose checkout's origin is owner/repo-a on github.com,
// whose default branch is main and whose default sling target is
// rig-a/polecat.
func pinActionsTrack(t *testing.T, city *gcfake.Runtime, hub *ghfake.GitHub, store *fake.Store) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".beads"), 0o755); err != nil {
		t.Fatal(err)
	}
	city.RigList = []gascity.Rig{{Name: "rig-a", Path: dir, Prefix: "ra", DefaultSlingTarget: "rig-a/polecat"}}
	restore := newActionsTrack
	newActionsTrack = func() *actions.Pass {
		return &actions.Pass{City: city, GitHub: hub, Host: "github.com",
			Store:         func(string) (*ledger.Ledger, error) { return ledger.New(store), nil },
			Walk:          ledger.New(store),
			Origin:        func(string) (string, error) { return "https://github.com/owner/repo-a.git", nil },
			DefaultBranch: func(string) (string, error) { return "main", nil },
			Actor:         "tester",
			Now:           time.Now}
	}
	t.Cleanup(func() { newActionsTrack = restore })
}

// failedRun is a failed run of tests.yml that a push to main started.
var failedRun = gh.WorkflowRun{ID: 7, Number: 7, Attempt: 1, Event: "push", Branch: "main", Commit: strings.Repeat("a", 40),
	HeadRepo: "owner/repo-a", Name: "Tests", Path: ".github/workflows/tests.yml", Conclusion: "failure",
	Created: time.Date(2026, 11, 20, 6, 0, 0, 0, time.UTC), Started: time.Date(2026, 11, 20, 6, 0, 0, 0, time.UTC)}

// The pass prints its outcome as one JSON object and exits 0 once it files the
// tracker, armed in its create.
func TestActionsTrackPrintsItsOutcome(t *testing.T) {
	city, hub, store := &gcfake.Runtime{}, ghfake.New("bot"), fake.New()
	store.IDPrefix = "ra"
	hub.Repos = map[string]*ghfake.Repo{"owner/repo-a": {Runs: []gh.WorkflowRun{failedRun}}}
	pinActionsTrack(t, city, hub, store)
	var out, errb bytes.Buffer
	if code := Run([]string{"actions", "track", "--rig", "rig-a"}, "test", &out, &errb); code != 0 {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	var got actions.Outcome
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || strings.Count(out.String(), "\n") != 1 {
		t.Fatalf("the outcome %q is not one JSON object: %v", out.String(), err)
	}
	if got.Rig != "rig-a" || got.Branch != "main" || len(got.Workflows) != 1 || got.Workflows[0].Did != actions.Filed ||
		got.Workflows[0].Tracker != "ra-1" {
		t.Errorf("the outcome is %+v", got)
	}
	if row, ok := store.Row("ra-1"); !ok || row.Metadata["gc.dispatch_when_ready"] != "rig-a/polecat" || len(city.Slings()) != 0 {
		t.Errorf("the tracker filed = %+v, and the pass slung %+v", row, city.Slings())
	}
}

// A pass that did not complete still prints its outcome, says why on standard
// error and exits 1, and a call that names no rig is a usage error.
func TestActionsTrackFailsAndRefuses(t *testing.T) {
	city, hub, store := &gcfake.Runtime{}, ghfake.New("bot"), fake.New()
	hub.Fail["BranchRuns"] = errors.New("gh: HTTP 502")
	pinActionsTrack(t, city, hub, store)
	var out, errb bytes.Buffer
	if code := Run([]string{"actions", "track", "--rig", "rig-a"}, "test", &out, &errb); code != 1 ||
		!strings.Contains(out.String(), `"failure":"GitHub did not answer`) || !strings.Contains(errb.String(), "gh: HTTP 502") {
		t.Errorf("exit %d, stdout %q, stderr %q", code, out.String(), errb.String())
	}
	for _, args := range [][]string{{"actions", "track"}, {"actions", "track", "--rig", ""}} {
		out.Reset()
		errb.Reset()
		if code := Run(args, "test", &out, &errb); code != 2 || out.Len() != 0 {
			t.Errorf("%q: exit %d, stdout %q, stderr %q", args, code, out.String(), errb.String())
		}
	}
	if len(store.Finds()) != 0 || len(store.Creates()) != 0 {
		t.Errorf("a pass that did not read GitHub read the store %+v and filed %+v", store.Finds(), store.Creates())
	}
}
