package hold_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm"
	"github.com/zookanalytics/gc-toolkit/services/gctk/hold"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	rtfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/gcbdtest"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// The hold's store acceptance cases run the verb and the bd the city runs
// against a scratch store (gcbdtest), so they pin what bd makes of the hold's
// one write, which the fake store only stands in for. They run only when
// GCTK_STORE_ACCEPTANCE=1 asks for them:
//
//	GCTK_STORE_ACCEPTANCE=1 go test ./hold -run TestStoreAcceptance -v

// row is the part of `bd show --json` a hold changes.
type row struct {
	Status   string         `json:"status"`
	Assignee string         `json:"assignee"`
	Labels   []string       `json:"labels"`
	Notes    string         `json:"notes"`
	Metadata map[string]any `json:"metadata"`
}

func show(t *testing.T, s *gcbdtest.Store, id string) row {
	t.Helper()
	var rows []row
	if err := json.Unmarshal([]byte(s.Run("show", id, "--json")), &rows); err != nil || len(rows) != 1 {
		t.Fatalf("bd show %s: %v", id, err)
	}
	return rows[0]
}

func holds(t *testing.T, s *gcbdtest.Store, self ...string) *hold.Holds {
	t.Helper()
	l, err := ledger.Open(s.DB())
	if err != nil {
		t.Fatal(err)
	}
	a := &arm.Arms{Ledger: l, Runtime: gascity.New(), Locks: t.TempDir(), Now: time.Now, Actor: "acceptance", Wait: time.Second}
	city := &rtfake.Runtime{Steps: map[string][]map[string]string{"mol-polecat-work": {{"work_gate": "true"}, nil}}}
	return &hold.Holds{Ledger: l, Locked: a.Locked, Formulas: city, Rig: "ha", Self: self, Actor: "acceptance", DB: s.DB(), Now: time.Now}
}

func TestStoreAcceptance(t *testing.T) {
	if !gcbdtest.Asked() {
		t.Skip("the store acceptance cases run the city's bd on a scratch store; GCTK_STORE_ACCEPTANCE=1 runs them")
	}
	s := gcbdtest.New(t, "ha")
	s.Enter(t, "")

	// An open bead with an arm older than any hold, a route, an assignee and
	// another hold, all on it at once.
	id := s.Create("new work", "--labels", "hold:external", "--assignee", "gc-toolkit/gc-toolkit.po")
	s.Run("update", id,
		"--set-metadata", "gc.dispatch_when_ready=ha/ha.polecat",
		"--set-metadata", `gc.dispatch_when_ready_args=["--on","mol-polecat-work"]`,
		"--set-metadata", "gc.dispatch_when_ready_armed_at=2026-10-12T22:48:02.000000000Z",
		"--set-metadata", "gc.dispatch_when_ready_armed_by=a-visit",
		"--set-metadata", "gc.dispatch_when_ready_reason=waits for unit 1",
		"--set-metadata", "gc.routed_to=gc-toolkit/gc-toolkit.po")
	out, err := holds(t, s).Hold(hold.Request{Bead: id, Reason: "the operator ruled it waits for placement"})
	if err != nil || out.Already {
		t.Fatalf("Hold = %+v, %v; want the bead held", out, err)
	}
	got := show(t, s, id)
	if !slices.Contains(got.Labels, "hold:mayor") || !slices.Contains(got.Labels, "hold:external") {
		t.Errorf("labels %v, want hold:mayor beside hold:external", got.Labels)
	}
	for k, v := range got.Metadata {
		if strings.HasPrefix(k, "gc.dispatch_when_ready") || (k == "gc.routed_to" && v != "") {
			t.Errorf("metadata %v still carries %s", got.Metadata, k)
		}
	}
	if got.Assignee != "" || got.Status != "open" || !strings.Contains(got.Notes, "the operator ruled it waits for placement.") {
		t.Errorf("row %+v, want it open and unassigned, with the reason in its notes", got)
	}

	// The caller's own claim is released to open in the hold's write.
	claimed := s.Create("not the refinery's work", "--assignee", "ha-refinery")
	s.Run("update", claimed, "--status", "in_progress")
	if _, err := holds(t, s, "ha-refinery").Hold(hold.Request{Bead: claimed, Reason: "the item carries no branch"}); err != nil {
		t.Fatalf("Hold of the caller's own claim: %v", err)
	}
	if got := show(t, s, claimed); got.Status != "open" || got.Assignee != "" || !slices.Contains(got.Labels, "hold:mayor") {
		t.Errorf("row %+v, want it reopened, unassigned and held", got)
	}
}
