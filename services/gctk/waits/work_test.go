package waits

import (
	"errors"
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

// claim is the bead a session claimed last, as gc hook current --id-only
// prints it, empty for a session that names none.
type claim string

func (c claim) CurrentClaim() (string, error) { return string(c), nil }

// unread is a claim the city could not read, as for a session whose bead gc
// cannot load.
type unread struct{}

func (unread) CurrentClaim() (string, error) {
	return "", errors.New(`gc hook current did not read the claim (exit 1: gc hook current: loading session "tk-wisp-s": bead "tk-wisp-s": bead not found: not found: issue tk-wisp-s)`)
}

// The caller's run is the root its session's current claim was poured under,
// whether the step is claimed or closed. The react step here carries the keys
// Gas City pours on one and a proactive session's claim stamps, read from a
// live run's react step with its ids changed. A caller with no claim, whose
// claim is no step, or whose claim the store does not hold is in no run, and a
// claim the city does not read and a read of the claim's row that fails are
// errors.
func TestCallersRunIsTheRootItsClaimWasPouredUnder(t *testing.T) {
	s := fake.New()
	s.Put(fake.Bead{ID: "tk-step", Status: "in_progress", IssueType: "task", Assignee: "tk-wisp-s",
		Title: "React once to the subject and dispose it", Metadata: map[string]string{
			"first_reaction": "true", "gc.claimed_at": "2026-12-31T09:36:16Z", "gc.native_step_dependencies.v1": "[]",
			"gc.root_bead_id": "tk-root", "gc.root_store_ref": "rig:gc-toolkit", "gc.routed_to": "gc-toolkit/gc-toolkit.proactive",
			"gc.session_id": "tk-wisp-s", "gc.session_name": "gc-toolkit__proactive-tk-wisp-s",
			"gc.step_defined_emitted": "2026-12-31T09:35:59Z", "gc.step_id": "mol-first-reaction.react",
			"gc.step_ref": "mol-first-reaction.react"}})
	s.Put(fake.Bead{ID: "tk-closed-step", Status: "closed", IssueType: "task",
		Metadata: map[string]string{"gc.root_bead_id": "tk-root", "gc.step_ref": "mol-first-reaction.react"}})
	s.Put(fake.Bead{ID: "tk-task", Status: "in_progress", IssueType: "task"})
	for c, want := range map[claim]string{"tk-step": "tk-root", "tk-closed-step": "tk-root", "": "", "tk-task": "", "tk-gone": ""} {
		if got, err := CallersRun(ledger.New(s), c); err != nil || got != want {
			t.Errorf("a claim of %q: CallersRun = %q, %v; want %q", c, got, err, want)
		}
	}
	s.FindErr = &gcbd.ReadError{Reason: "the store did not answer"}
	if got, err := CallersRun(ledger.New(s), claim("tk-step")); err == nil || got != "" {
		t.Errorf("a claim whose read fails: CallersRun = %q, %v; want an error", got, err)
	}
	if got, err := CallersRun(ledger.New(s), claim("")); err != nil || got != "" {
		t.Errorf("no claim over a store that fails: CallersRun = %q, %v; want no run and no read", got, err)
	}
	if got, err := CallersRun(ledger.New(fake.New()), unread{}); err == nil || got != "" {
		t.Errorf("a claim the city does not read: CallersRun = %q, %v; want an error, not a caller in no run", got, err)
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

// city is the formulas a test's city resolves, each by the metadata table its
// steps declare as Gas City shows them, by name in every scope, and in rigs a
// rig's own formula of a name, which that rig resolves in its place, and the
// rig and name of each read. A formula it does not hold fails the read, as one
// the city does not resolve.
type city struct {
	steps map[string][]map[string]string
	rigs  map[string]map[string][]map[string]string
	reads []string
}

func (c *city) FormulaSteps(rig, name string) ([]map[string]string, error) {
	c.reads = append(c.reads, rig+" "+name)
	if steps, ok := c.rigs[rig][name]; ok {
		return steps, nil
	}
	steps, ok := c.steps[name]
	if !ok {
		return nil, fmt.Errorf("gc formula show %s printed no formula that reads: formula %s not found", name, name)
	}
	return steps, nil
}

// armedWith is the row of a bead whose arm's sling arguments are args, an arm
// for the rig's polecat pool, or a bead with no arm when args is empty.
func armedWith(t *testing.T, args string) *ledger.Record {
	t.Helper()
	return armedTo(t, "tk-b", "gc-toolkit/gc-toolkit.polecat", args)
}

// armedTo is the row of the bead id whose arm sends it to target with the sling
// arguments args, or of a bead with no arm when args is empty.
func armedTo(t *testing.T, id, target, args string) *ledger.Record {
	t.Helper()
	meta := map[string]string{}
	if args != "" {
		meta = map[string]string{"gc.dispatch_when_ready": target,
			"gc.dispatch_when_ready_args": args, "gc.dispatch_when_ready_armed_at": "2026-12-27T08:00:00.000000000Z"}
	}
	s := fake.New()
	s.Put(fake.Bead{ID: id, Status: "open", Metadata: meta})
	rows, err := ledger.New(s).Find(ledger.ByID(id))
	if err != nil || len(rows) != 1 {
		t.Fatalf("the armed bead did not read: %v, %v", rows, err)
	}
	return rows[0]
}

// An arm is a validating closer's when the formula it names declares the
// closer's mark on a step, as the city resolves it for the arm's target, and
// its formula's name decides nothing: an arm for the pack's closer, for its
// build formula and for a formula from another pack checks with the mark and
// is work without it. The read names the target's rig, so a pack's same-named
// formula in that rig is the one read.
func TestArmChecksByTheMarkItsFormulaDeclares(t *testing.T) {
	for _, formula := range []string{"mol-validate-close", "mol-polecat-work", "mol-check-from-another-pack"} {
		for _, marked := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s declaring the mark %v", formula, marked), func(t *testing.T) {
				steps := []map[string]string{{"gc.kind": "workflow"}, {"gc.continuation_group": "main"}}
				if marked {
					steps[1]["validating_closer"] = "true"
				}
				c := &city{steps: map[string][]map[string]string{formula: steps}}
				checks, err := ArmChecks(c, armedWith(t, `["--on","`+formula+`"]`))
				if err != nil || checks != marked {
					t.Errorf("ArmChecks = %v, %v; want %v", checks, err, marked)
				}
				if !slices.Equal(c.reads, []string{"gc-toolkit " + formula}) {
					t.Errorf("the city was asked %v, want the formula read once for the target's rig", c.reads)
				}
			})
		}
	}
}

// A mark reads only from the value true, and a step with no table declares
// none.
func TestArmChecksReadsTheMarkFromTrueAlone(t *testing.T) {
	for _, tc := range []struct {
		name  string
		steps []map[string]string
		want  bool
	}{
		{"no steps", nil, false},
		{"a step with no table", []map[string]string{nil}, false},
		{"the mark padded", []map[string]string{{"validating_closer": " true "}}, true},
		{"another value", []map[string]string{{"validating_closer": "yes"}}, false},
		{"another mark", []map[string]string{{"work_gate": "true", "first_reaction": "true"}}, false},
	} {
		c := &city{steps: map[string][]map[string]string{"mol-x": tc.steps}}
		if checks, err := ArmChecks(c, armedWith(t, `["--on","mol-x"]`)); err != nil || checks != tc.want {
			t.Errorf("%s: ArmChecks = %v, %v; want %v", tc.name, checks, err, tc.want)
		}
	}
}

// A bead with no arm, an arm that names no formula, which pours its target's
// default, a hand-off, which pours nothing, and an arm whose record does not
// decode check nothing, and the city is not asked. A formula the city does not
// resolve leaves whether the arm checks untold, so it is an error.
func TestArmChecksAsksTheCityOnlyForAFormulaTheArmNames(t *testing.T) {
	for _, args := range []string{"", "[]", `["--no-formula"]`, `["--on"]`} {
		c := &city{}
		if checks, err := ArmChecks(c, armedWith(t, args)); err != nil || checks || len(c.reads) != 0 {
			t.Errorf("arm args %q: ArmChecks = %v, %v, reads %v; want no check and no read", args, checks, err, c.reads)
		}
	}
	if checks, err := ArmChecks(&city{}, armedWith(t, `["--on","mol-gone"]`)); err == nil || checks {
		t.Errorf("ArmChecks on a formula the city does not resolve = %v, %v; want an error", checks, err)
	}
}

// An arm's formula is the one Gas City's sling resolves for the arm's target,
// whatever store holds the bead: a rig agent's rig, the part of its name before
// the last slash, or the city itself for a city agent, whose name has none. So
// where a rig gives a formula's name a formula of its own, an arm reads the
// formula its target's run would be poured from, and a bead in the city's own
// store reads its arm as a rig's bead does.
func TestArmChecksReadsTheFormulaItsTargetResolves(t *testing.T) {
	for _, tc := range []struct {
		bead, target, scope string
		checks              bool
	}{
		{"tk-b", "gc-toolkit/gc-toolkit.polecat", "gc-toolkit", false},
		{"tk-b", "rig-a/gc-toolkit.polecat", "rig-a", true},
		{"tk-b", "gc-toolkit.mechanik", "", true},
		{"hq-b", "gc-toolkit.mechanik", "", true},
		{"hq-b", "gc-toolkit/gc-toolkit.polecat", "gc-toolkit", false},
	} {
		c := &city{
			steps: map[string][]map[string]string{"mol-check": {{"gc.kind": "workflow"}, {"validating_closer": "true"}}},
			rigs:  map[string]map[string][]map[string]string{"gc-toolkit": {"mol-check": {{"gc.kind": "workflow"}}}},
		}
		checks, err := ArmChecks(c, armedTo(t, tc.bead, tc.target, `["--on","mol-check"]`))
		if err != nil || checks != tc.checks {
			t.Errorf("%s armed for %s: ArmChecks = %v, %v; want %v", tc.bead, tc.target, checks, err, tc.checks)
		}
		if !slices.Equal(c.reads, []string{tc.scope + " mol-check"}) {
			t.Errorf("%s armed for %s: the city was asked %q, want the formula read once for %q", tc.bead, tc.target, c.reads, tc.scope)
		}
	}
}
