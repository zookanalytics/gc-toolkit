package distiller

import (
	"errors"
	"reflect"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// runStore is a home rig's store holding the root of distiller run tk-run and
// the root of another run, tk-old.
func runStore() *fake.Store {
	s := fake.New()
	for _, id := range []string{"tk-run", "tk-old"} {
		s.Put(fake.Bead{ID: id, Title: Formula, Status: "open", IssueType: "task",
			Metadata: map[string]string{"gc.kind": workflowKind, "gc.formula_name": Formula}})
	}
	return s
}

// pattern puts a pattern bead in s and appends each note to its notes, as the
// judge step's `gctk bead note` appends one (gc bd update --append-notes).
func pattern(t *testing.T, s *fake.Store, id, status string, notes ...string) {
	t.Helper()
	s.Put(fake.Bead{ID: id, Title: "pattern: " + id, Status: status, IssueType: "task",
		Metadata: map[string]string{"task_kind": patternKind}})
	for _, n := range notes {
		if _, err := s.Update(id, "--append-notes", n); err != nil {
			t.Fatal(err)
		}
	}
}

const (
	heldByRun = "## Judgment (2027-01-02T09:00:00Z, distiller run tk-run)\n**Outcome.** hold: one voice\n**Proposal.** none\n**Members.**\n- tk-o1 --rig=tools pr:x#1:review:2"
	dropped   = "## Judgment (2027-01-02T09:30:00Z, distiller run tk-run)\n**Outcome.** hold: the cap dropped it\n**Proposal.** none\n**Members.**\n- tk-o2 --rig=tools pr:x#2:review:3\n"
	byOldRun  = "## Judgment (2026-12-01T09:00:00Z, distiller run tk-old)\n**Outcome.** discard: not a pattern"
	reopened  = "## Reopened (2027-01-02T09:10:00Z)\nReopened by tk-o3 from --rig=tools: pr:x#3:review:4."
)

// Each pattern that holds a section of the run gives its last one, closed
// patterns among them, and a section ends where the notes open the next, so
// neither another run's judgment nor a note of another kind is read as one.
func TestJudgmentsGivesEachPatternsLastSectionOfTheRun(t *testing.T) {
	s := runStore()
	pattern(t, s, "tk-p1", "open", byOldRun, heldByRun, reopened, dropped)
	pattern(t, s, "tk-p2", "closed", heldByRun, byOldRun)
	pattern(t, s, "tk-p3", "deferred", byOldRun)
	s.Put(fake.Bead{ID: "tk-x", Title: "not a pattern", Status: "open", IssueType: "task", Notes: heldByRun})

	got, err := Judgments(ledger.New(s), "tk-run")
	if err != nil {
		t.Fatal(err)
	}
	want := []Judgment{
		{Pattern: "tk-p1", Status: "open", Section: dropped[:len(dropped)-1], Sections: 2},
		{Pattern: "tk-p2", Status: "closed", Section: heldByRun, Sections: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("judgments:\n got %#v\nwant %#v", got, want)
	}
}

// A root that names no run, no bead at all or a step of a run, reads no
// pattern and says why.
func TestJudgmentsRefusesARootThatIsNoRun(t *testing.T) {
	s := runStore()
	s.Put(fake.Bead{ID: "tk-step", Title: "judge-and-cluster", Status: "closed", IssueType: "task",
		Metadata: map[string]string{"gc.root_bead_id": "tk-run"}})
	for _, root := range []string{"tk-none", "tk-step"} {
		_, err := Judgments(ledger.New(s), root)
		var nr *NotARun
		if !errors.As(err, &nr) || nr.Root != root {
			t.Errorf("root %s: err %v, want a *NotARun naming it", root, err)
		}
	}
	for _, q := range s.Finds() {
		if q.Key == "task_kind" {
			t.Fatalf("a refused root read the patterns: %#v", q)
		}
	}
}

// The root of a run of another formula reads no judgment, even where a pattern
// holds the distiller run's, since no judge step names it.
func TestJudgmentsOfAnotherFormulasRunAreNone(t *testing.T) {
	s := runStore()
	s.Put(fake.Bead{ID: "tk-work", Title: "mol-polecat-work", Status: "open", IssueType: "task",
		Metadata: map[string]string{"gc.kind": workflowKind, "gc.formula_name": "mol-polecat-work"}})
	pattern(t, s, "tk-p1", "open", heldByRun)
	got, err := Judgments(ledger.New(s), "tk-work")
	if err != nil || len(got) != 0 {
		t.Fatalf("judgments %#v, err %v, want none", got, err)
	}
}

// A read of the patterns that fails is the read's error, never an empty run.
func TestJudgmentsFailsWhenThePatternReadFails(t *testing.T) {
	s := runStore()
	pattern(t, s, "tk-p1", "open", heldByRun)
	lost := &gcbd.ReadError{Reason: "the store did not answer"}
	s.OnFind = func(q gcbd.Query) {
		if q.Key == "task_kind" {
			s.FindErr = lost
		}
	}
	got, err := Judgments(ledger.New(s), "tk-run")
	if !errors.Is(err, lost) || got != nil {
		t.Fatalf("judgments %#v, err %v, want the read's error", got, err)
	}
}
