package waits

import (
	"fmt"
	"slices"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// step is one step a pour puts under its root: its id within the formula, its
// status, and the metadata its formula gives it beside the run link.
type step struct {
	id, status string
	meta       map[string]string
}

// pour puts a run of formula on bead in the shape the store records a graph.v2
// run in: an input convoy that tracks the bead, the root poured over it at
// status root, which names the formula, and steps under the root.
func pour(s *fake.Store, bead, root, status, formula string, steps ...step) {
	s.Put(fake.Bead{ID: root + "-cv", Status: "open", IssueType: "convoy",
		Edges: []gcbd.Edge{{Type: tracks, ID: bead, Status: "open"}}})
	s.Put(fake.Bead{ID: root, Status: status, Metadata: map[string]string{"gc.kind": "workflow",
		"gc.formula_contract": "graph.v2", "gc.formula_name": formula, "gc.input_convoy_id": root + "-cv"}})
	for _, st := range steps {
		meta := map[string]string{"gc.root_bead_id": root, "gc.step_ref": formula + "." + st.id}
		for k, v := range st.meta {
			meta[k] = v
		}
		s.Put(fake.Bead{ID: root + "." + st.id, Status: st.status, Metadata: meta})
	}
}

// told is the roots of w's reactions and of its work, each in order.
func told(w Work) (reactions, work []string) {
	for _, r := range w.Reactions {
		reactions = append(reactions, r.Root)
	}
	for _, r := range w.Runs {
		work = append(work, r.Root)
	}
	return reactions, work
}

// A first reaction works none of its bead, and its run says so by the mark its
// formula gives a step, first_reaction, which the pour copies onto the step's
// bead. The mark decides and the formula's name does not: a run of the pack's
// first reaction, of its build formula and of a formula from another pack is a
// reaction with the mark and the bead's work without it. A first reaction's one
// step closes before the dispatcher closes its root, and its run is still a
// reaction then.
func TestWorkOfTellsAFirstReactionByItsMark(t *testing.T) {
	for _, formula := range []string{"mol-first-reaction", "mol-polecat-work", "mol-triage-from-another-pack"} {
		for _, marked := range []bool{true, false} {
			for _, status := range []string{"in_progress", "closed"} {
				t.Run(fmt.Sprintf("%s marked %v, its step %s", formula, marked, status), func(t *testing.T) {
					s := fake.New()
					s.Put(fake.Bead{ID: "tk-b", Status: "open"})
					meta := map[string]string{}
					if marked {
						meta["first_reaction"] = "true"
					}
					pour(s, "tk-b", "tk-r1", "in_progress", formula, step{"react", status, meta})
					w, err := WorkOf(ledger.New(s), "tk-b", "")
					if err != nil {
						t.Fatal(err)
					}
					reactions, runs := told(w)
					if marked && (!slices.Equal(reactions, []string{"tk-r1"}) || len(runs) != 0) {
						t.Errorf("WorkOf = reactions %v, work %v; want the run a reaction and no work", reactions, runs)
					}
					if !marked && (len(reactions) != 0 || !slices.Equal(runs, []string{"tk-r1"}) || w.Runs[0].Formula != formula) {
						t.Errorf("WorkOf = reactions %v, work %+v; want the run of %s the bead's work", reactions, w.Runs, formula)
					}
				})
			}
		}
	}
}

// The asking caller is none of what it asks about, so its own run is left out
// by its root whatever its steps carry, such as a first reaction poured before
// the marks were, under its own check, and every other run is told as before.
func TestWorkOfLeavesOutTheAskersOwnRun(t *testing.T) {
	for _, marked := range []bool{true, false} {
		t.Run(fmt.Sprintf("its own run marked %v", marked), func(t *testing.T) {
			s := fake.New()
			s.Put(fake.Bead{ID: "tk-b", Status: "open"})
			meta := map[string]string{}
			if marked {
				meta["first_reaction"] = "true"
			}
			pour(s, "tk-b", "tk-own", "in_progress", "mol-first-reaction", step{"react", "in_progress", meta})
			pour(s, "tk-b", "tk-other", "in_progress", "mol-first-reaction", step{"react", "in_progress", map[string]string{"first_reaction": "true"}})
			pour(s, "tk-b", "tk-work", "in_progress", "mol-polecat-work", step{"implement", "in_progress", nil})
			w, err := WorkOf(ledger.New(s), "tk-b", "tk-own")
			if err != nil {
				t.Fatal(err)
			}
			if r, k := told(w); !slices.Equal(r, []string{"tk-other"}) || !slices.Equal(k, []string{"tk-work"}) {
				t.Errorf("WorkOf = reactions %v, work %v; want reactions [tk-other] and work [tk-work]", r, k)
			}
		})
	}
}

// WorkOf reads the live runs that work the bead alone: a closed root is no run
// on it, and neither is a live run of another bead.
func TestWorkOfReadsTheBeadsLiveRunsAlone(t *testing.T) {
	s := fake.New()
	s.Put(fake.Bead{ID: "tk-b", Status: "open"})
	s.Put(fake.Bead{ID: "tk-c", Status: "open"})
	pour(s, "tk-b", "tk-done", "closed", "mol-polecat-work", step{"implement", "closed", nil})
	pour(s, "tk-c", "tk-elsewhere", "in_progress", "mol-polecat-work", step{"implement", "in_progress", nil})
	pour(s, "tk-b", "tk-live", "open", "mol-polecat-work", step{"implement", "open", nil})
	w, err := WorkOf(ledger.New(s), "tk-b", "")
	if err != nil {
		t.Fatal(err)
	}
	if r, k := told(w); !slices.Equal(k, []string{"tk-live"}) || len(r) != 0 {
		t.Errorf("WorkOf = reactions %v, work %v; want work [tk-live] alone", r, k)
	}
	s.FindErr = fmt.Errorf("the store did not answer")
	if _, err := WorkOf(ledger.New(s), "tk-b", ""); err == nil {
		t.Error("WorkOf over a store that does not answer = no error, want the read's")
	}
}

// A run that is its bead's work carries the marks its steps carry, open or
// closed, so a run past its gate still runs the work gate and a closer whose
// check step has closed is still a closer. A mark reads only from the value
// true, and the mark decides whatever the formula's name.
func TestWorkOfCarriesTheMarksOfEachRunsSteps(t *testing.T) {
	for _, formula := range []string{"mol-polecat-work", "mol-validate-close", "mol-from-another-pack"} {
		for _, key := range []string{"work_gate", "validating_closer"} {
			t.Run(formula+" marked "+key, func(t *testing.T) {
				s := fake.New()
				s.Put(fake.Bead{ID: "tk-b", Status: "open"})
				mark := map[string]string{key: "true"}
				pour(s, "tk-b", "tk-r1", "in_progress", formula, step{"load-context", "open", mark})
				pour(s, "tk-b", "tk-r2", "in_progress", formula, step{"load-context", "closed", mark}, step{"implement", "open", nil})
				pour(s, "tk-b", "tk-r3", "in_progress", formula, step{"load-context", "open", nil})
				pour(s, "tk-b", "tk-r4", "in_progress", formula, step{"load-context", "open", map[string]string{key: "false"}})
				w, err := WorkOf(ledger.New(s), "tk-b", "")
				if err != nil {
					t.Fatal(err)
				}
				want := map[string]bool{"tk-r1": true, "tk-r2": true, "tk-r3": false, "tk-r4": false}
				if len(w.Runs) != len(want) {
					t.Fatalf("WorkOf = %+v, want each of %d runs its work", w, len(want))
				}
				for _, r := range w.Runs {
					got := map[string]bool{"work_gate": r.WorkGate, "validating_closer": r.Closer}
					for k, v := range got {
						if v != (k == key && want[r.Root]) {
							t.Errorf("%s reads %s %v, want %v", r.Root, k, v, k == key && want[r.Root])
						}
					}
				}
			})
		}
	}
}

// A live run has passed load-context once none of its open steps is at
// load-context, so a formula with no such step counts as started, and a run
// still there is held by its gate only while an open step runs it.
func TestWorkOfReadsWhereEachRunStands(t *testing.T) {
	s := fake.New()
	s.Put(fake.Bead{ID: "tk-b", Status: "open"})
	gate := map[string]string{"work_gate": "true"}
	pour(s, "tk-b", "tk-gated", "in_progress", "mol-polecat-work", step{"load-context", "in_progress", gate})
	pour(s, "tk-b", "tk-ungated", "in_progress", "mol-polecat-work", step{"load-context", "in_progress", nil})
	pour(s, "tk-b", "tk-passed", "in_progress", "mol-polecat-work", step{"load-context", "closed", gate}, step{"implement", "open", nil})
	pour(s, "tk-b", "tk-none", "in_progress", "mol-polecat-work", step{"implement", "open", nil})
	w, err := WorkOf(ledger.New(s), "tk-b", "")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][2]bool{"tk-gated": {false, true}, "tk-ungated": {false, false}, "tk-passed": {true, false}, "tk-none": {true, false}}
	for _, r := range w.Runs {
		if got := [2]bool{r.past, r.gated}; got != want[r.Root] {
			t.Errorf("%s reads past %v, gated %v; want past %v, gated %v", r.Root, got[0], got[1], want[r.Root][0], want[r.Root][1])
		}
	}
	if len(w.Runs) != len(want) {
		t.Errorf("WorkOf = %+v, want each of %d runs its work", w, len(want))
	}
}

// A formula declares a mark in a step's metadata table, so the marks Gas City
// shows on its steps are the marks a run of it carries once poured. A mark
// reads only from the value true, and a step with no table declares none.
func TestDeclaredMarksReadTheStepsATableGives(t *testing.T) {
	for _, tc := range []struct {
		name  string
		steps []map[string]string
		want  Marks
	}{
		{"no steps", nil, Marks{}},
		{"a step with no table", []map[string]string{nil}, Marks{}},
		{"a closer's step", []map[string]string{{"gc.continuation_group": "main"}, {"validating_closer": "true"}}, Marks{Closer: true}},
		{"a first reaction's step", []map[string]string{{"first_reaction": " true "}}, Marks{FirstReaction: true}},
		{"a gated load-context", []map[string]string{{"work_gate": "true"}, {}}, Marks{WorkGate: true}},
		{"another value", []map[string]string{{"validating_closer": "yes", "first_reaction": "false"}}, Marks{}},
	} {
		if got := DeclaredMarks(tc.steps); got != tc.want {
			t.Errorf("%s: DeclaredMarks = %+v, want %+v", tc.name, got, tc.want)
		}
	}
}
