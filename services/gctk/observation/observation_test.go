package observation

import (
	"slices"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

func sample() Observation {
	return Observation{
		Title:     "tk-aaa's scenario failed 2 of 5 confirming runs (check:tk-aaa@1111111:claude-opus-5-5)",
		Statement: "The lesson tk-aaa's mistake came back in its scenario's check.",
		Quote:     "Scenario tk-aaa failed 1 of 3 runs, then 2 of 5 confirming runs.",
		Category:  "scenario-failed-again", Scope: "agent:polecat", Source: "check", Directive: "standing",
		Provenance: "check:tk-aaa@1111111111111111111111111111111111111111:claude-opus-5-5",
	}
}

// An observation lands as the contract says: closed, with its role, both
// labels, its sections and every key, in one create.
func TestAnObservationLandsClosedWithItsRoleLabelsAndKeys(t *testing.T) {
	s := fake.New()
	s.IDPrefix = "tk"
	l := ledger.New(s)
	id, filed, err := File(l, sample())
	if err != nil || !filed {
		t.Fatalf("File = %s, %v, %v", id, filed, err)
	}
	row, _ := s.Row(id)
	if row.Status != "closed" || row.IssueType != "task" || !strings.HasPrefix(row.Title, "obs: tk-aaa's scenario") {
		t.Errorf("the observation reads %+v", row)
	}
	if !slices.Contains(row.Labels, "learning") || !slices.Contains(row.Labels, "observation") {
		t.Errorf("labels = %q, want learning and observation", row.Labels)
	}
	for k, v := range map[string]string{
		"task_kind": "observation", "obs.category": "scenario-failed-again", "obs.scope": "agent:polecat",
		"obs.source": "check", "obs.directive": "standing", "gc.outcome": "recorded", "gc.work_outcome": "no-op",
		"obs.provenance": "check:tk-aaa@1111111111111111111111111111111111111111:claude-opus-5-5",
	} {
		if row.Metadata[k] != v {
			t.Errorf("%s = %q, want %q", k, row.Metadata[k], v)
		}
	}
	if !strings.Contains(row.Description, "## Statement\n") || !strings.Contains(row.Description, "## Quote\n") ||
		strings.Contains(row.Description, "## Proposed norm") {
		t.Errorf("description = %q", row.Description)
	}
	if len(s.Creates()) != 1 || len(s.Writes()) != 0 {
		t.Errorf("creates %d, writes %d; want one create and no write", len(s.Creates()), len(s.Writes()))
	}
}

// A second filing of one event's finding files nothing and names the first,
// and the same event's other finding files its own.
func TestAnObservationIsFiledOncePerEventAndFinding(t *testing.T) {
	s := fake.New()
	s.IDPrefix = "tk"
	l := ledger.New(s)
	first, _, err := File(l, sample())
	if err != nil {
		t.Fatal(err)
	}
	again, filed, err := File(l, sample())
	if err != nil || filed || again != first {
		t.Errorf("the second filing = %s, %v, %v; want %s, not filed", again, filed, err, first)
	}
	other := sample()
	other.Category = "rule-unneeded"
	if id, filed, err := File(l, other); err != nil || !filed || id == first {
		t.Errorf("another finding of the event = %s, %v, %v; want a filing of its own", id, filed, err)
	}
	if n := len(s.Creates()); n != 2 {
		t.Errorf("creates = %d, want 2", n)
	}
}

func TestAnObservationMissingAKeyFilesNothing(t *testing.T) {
	s := fake.New()
	o := sample()
	o.Provenance = ""
	if _, _, err := File(ledger.New(s), o); err == nil || len(s.Creates()) != 0 {
		t.Errorf("an observation with no provenance filed: %v, %d creates", err, len(s.Creates()))
	}
}
