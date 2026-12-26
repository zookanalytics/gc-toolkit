package hold

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
)

const pool = "gc-toolkit/gc-toolkit.polecat"

// armed is the arm gctk bead arm writes on a bead for pool, on formula.
func armed(formula string) map[string]string {
	return map[string]string{
		"gc.dispatch_when_ready":          pool,
		"gc.dispatch_when_ready_args":     `["--on","` + formula + `"]`,
		"gc.dispatch_when_ready_armed_by": "a-session",
		"gc.dispatch_when_ready_armed_at": "2026-10-12T22:48:02.000000000Z",
		"gc.dispatch_when_ready_reason":   "waits for unit 1",
	}
}

// world is a hold's surroundings: a store holding the bead tk-new, the
// dispatch lock, which records each bead it was taken for, and the formulas the
// city resolves, each by the metadata tables its steps declare, as Gas City
// shows them. The pack's build formula declares no closer's mark and its
// validating closer declares one on validate-and-resolve, as their files do.
// A formula the city does not resolve fails the read.
type world struct {
	store    *fake.Store
	h        *Holds
	locked   []string
	formulas map[string][]map[string]string
}

func newWorld(t *testing.T, b fake.Bead) *world {
	t.Helper()
	w := &world{store: fake.New(), formulas: map[string][]map[string]string{
		"mol-polecat-work":   {{"gc.kind": "workflow"}, {"work_gate": "true"}, nil},
		"mol-validate-close": {{"gc.kind": "workflow"}, {"gc.continuation_group": "main"}, {"validating_closer": "true"}},
	}}
	if b.ID == "" {
		b.ID = "tk-new"
	}
	if b.IssueType == "" {
		b.IssueType = "task"
	}
	if b.Status == "" {
		b.Status = "open"
	}
	w.store.Put(b)
	w.h = &Holds{
		Ledger: ledger.New(w.store),
		Locked: func(id string, act func() error) error {
			w.locked = append(w.locked, id)
			return act()
		},
		Declared: func(formula string) (waits.Marks, error) {
			steps, ok := w.formulas[formula]
			if !ok {
				return waits.Marks{}, fmt.Errorf("gc formula show %s printed no formula that reads: formula %s not found", formula, formula)
			}
			return waits.DeclaredMarks(steps), nil
		},
		Self:  []string{"gc-toolkit/gc-toolkit.refinery", "lx-refinery"},
		Actor: "gc-toolkit/gc-toolkit.po",
		DB:    "/rig/.beads",
		Now:   func() time.Time { return time.Date(2026, 11, 29, 22, 0, 0, 0, time.UTC) },
	}
	return w
}

func (w *world) row(id string) fake.Bead {
	r, _ := w.store.Row(id)
	return r
}

// carriesArm reports whether the row still carries any key of an arm.
func carriesArm(b fake.Bead) bool {
	for k := range b.Metadata {
		if strings.HasPrefix(k, "gc.dispatch_when_ready") {
			return true
		}
	}
	return false
}

// An armed bead held through the verb is held with no arm, keeps the other
// hold it carried, and has its note, all in the one write under its lock.
func TestHoldRemovesTheArmAndKeepsTheOtherHold(t *testing.T) {
	w := newWorld(t, fake.Bead{Labels: []string{"hold:external"}, Metadata: armed("mol-polecat-work")})
	out, err := w.h.Hold(Request{Bead: "tk-new", Reason: "the operator ruled it waits for the fork's placement"})
	if err != nil || out.Already {
		t.Fatalf("Hold = %+v, %v; want the bead held", out, err)
	}
	got := w.row("tk-new")
	if !slices.Contains(got.Labels, "hold:mayor") || !slices.Contains(got.Labels, "hold:external") {
		t.Errorf("labels %v, want hold:mayor beside hold:external", got.Labels)
	}
	if carriesArm(got) {
		t.Errorf("metadata %v, want no arm left", got.Metadata)
	}
	for _, want := range []string{"## Held for placement (2026-11-29T22:00:00Z, by gc-toolkit/gc-toolkit.po)",
		"the operator ruled it waits for the fork's placement.", "its arm for " + pool + " on mol-polecat-work"} {
		if !strings.Contains(got.Notes, want) {
			t.Errorf("notes %q, want %q", got.Notes, want)
		}
	}
	if n := len(w.store.Writes()); n != 1 {
		t.Errorf("writes %v, want the hold in one write", w.store.Writes())
	} else if args := strings.Join(w.store.Writes()[0].Args, " "); !strings.Contains(args, "--if-status=open") || !strings.Contains(args, "--if-assignee=") {
		t.Errorf("the write %q is not guarded on the status and the assignee it read", args)
	}
	if !slices.Equal(w.locked, []string{"tk-new"}) {
		t.Errorf("locked %v, want the hold made under tk-new's dispatch lock", w.locked)
	}
}

// A bead armed for its validating closer waits on another bead, so the verb
// never removes that arm: it refuses with the reason and the next step, and
// writes nothing, whether or not the bead is held already. The mark the arm's
// formula declares decides and its name does not: an arm for a formula the
// pack does not ship that declares the mark is refused, and an arm for the
// closer's formula as a city resolves it without the mark is work, which the
// hold removes.
func TestHoldRefusesTheValidatingClosersArm(t *testing.T) {
	for _, formula := range []string{"mol-validate-close", "mol-check-from-another-pack"} {
		for _, marked := range []bool{true, false} {
			for _, tc := range []struct {
				name   string
				labels []string
				want   string
			}{
				{"unheld", nil, "Leave it to its closer"},
				{"held", []string{"Hold:Mayor"}, "lift it and keep the arm: gc bd update tk-new --remove-label 'Hold:Mayor' --db /rig/.beads"},
			} {
				t.Run(fmt.Sprintf("%s marked %v, %s", formula, marked, tc.name), func(t *testing.T) {
					w := newWorld(t, fake.Bead{Labels: tc.labels, Metadata: armed(formula)})
					w.formulas[formula] = []map[string]string{{"gc.kind": "workflow"}, {"gc.continuation_group": "main"}}
					if marked {
						w.formulas[formula][1]["validating_closer"] = "true"
					}
					_, err := w.h.Hold(Request{Bead: "tk-new", Reason: "new work"})
					if !marked {
						if err != nil || carriesArm(w.row("tk-new")) {
							t.Fatalf("Hold = %v, row %+v; want it held with no arm", err, w.row("tk-new"))
						}
						return
					}
					if !Refused(err) {
						t.Fatalf("Hold = %v, want a refusal", err)
					}
					for _, want := range []string{"armed for its validating closer (" + formula + ") on " + pool, "not new work to place", tc.want,
						"gctk bead disarm tk-new --db /rig/.beads --reason 'held for placement as new work' && gctk bead hold-for-placement tk-new --db /rig/.beads --reason 'new work'"} {
						if !strings.Contains(err.Error(), want) {
							t.Errorf("refusal %q, want %q", err, want)
						}
					}
					if len(w.store.Writes()) != 0 || !carriesArm(w.row("tk-new")) {
						t.Errorf("a refusal wrote: %v", w.store.Writes())
					}
				})
			}
		}
	}
	t.Run("a formula that does not resolve", func(t *testing.T) {
		w := newWorld(t, fake.Bead{Metadata: armed("mol-gone")})
		_, err := w.h.Hold(Request{Bead: "tk-new", Reason: "new work"})
		if err == nil || Refused(err) || !strings.Contains(err.Error(), "whether the arm is its validating closer's cannot be told") || len(w.store.Writes()) != 0 {
			t.Fatalf("Hold = %v, writes %v; want an error and nothing written", err, w.store.Writes())
		}
	})
}

// A hold written over an older arm, by a label alone, is finished by the
// verb: the arm goes and the label is not doubled. A bead held with nothing
// left to remove is held already, and nothing is written.
func TestHoldOfABeadHeldAlready(t *testing.T) {
	w := newWorld(t, fake.Bead{Labels: []string{"hold:mayor"}, Metadata: armed("mol-polecat-work")})
	out, err := w.h.Hold(Request{Bead: "tk-new", Reason: "held over an older arm"})
	if err != nil || out.Already {
		t.Fatalf("Hold = %+v, %v; want the arm removed", out, err)
	}
	if got := w.row("tk-new"); carriesArm(got) || !slices.Equal(got.Labels, []string{"hold:mayor"}) {
		t.Errorf("row %+v, want no arm and the one hold:mayor", got)
	}

	w = newWorld(t, fake.Bead{Labels: []string{"hold:mayor"}})
	out, err = w.h.Hold(Request{Bead: "tk-new", Reason: "again"})
	if err != nil || !out.Already || len(w.store.Writes()) != 0 {
		t.Fatalf("Hold = %+v, %v, writes %v; want held already, with nothing written", out, err, w.store.Writes())
	}
	if line := out.Line(Request{Bead: "tk-new"}); !strings.Contains(line, "already carries hold:mayor") {
		t.Errorf("line %q, want it to say the bead is held already", line)
	}
}

// A route and an assignment on a bead that is not claimed are removed in the
// hold's write, with the session pins, so no pool or agent is offered it again.
func TestHoldClearsARouteAndAnAssignment(t *testing.T) {
	w := newWorld(t, fake.Bead{Assignee: "gc-toolkit/gc-toolkit.po", Metadata: map[string]string{
		"gc.routed_to": "gc-toolkit/gc-toolkit.po", "gc.session_name": "po-1", "gc.session_id": "lx-po"}})
	out, err := w.h.Hold(Request{Bead: "tk-new", Reason: "the po takes no assigned work"})
	if err != nil {
		t.Fatalf("Hold: %v", err)
	}
	got := w.row("tk-new")
	if got.Assignee != "" || got.Metadata["gc.routed_to"] != "" || got.Metadata["gc.session_name"] != "" || got.Status != "open" {
		t.Errorf("row %+v, want it open, unassigned, unrouted and unpinned", got)
	}
	if !slices.Contains(got.Labels, "hold:mayor") || !strings.Contains(got.Notes, "its route to gc-toolkit/gc-toolkit.po; its assignment to gc-toolkit/gc-toolkit.po") {
		t.Errorf("row %+v, want it held, with the route and the assignment named in its note", got)
	}
	if len(out.Removed) != 2 {
		t.Errorf("removed %v, want the route and the assignment", out.Removed)
	}
}

// The caller's own claim, such as an item the refinery took that is not its
// work, is released to open in the hold's write. Another agent's claim is
// theirs, and the verb refuses it with the release that takes it back.
func TestHoldOfAClaimedBead(t *testing.T) {
	w := newWorld(t, fake.Bead{Status: "in_progress", Assignee: "gc-toolkit/gc-toolkit.refinery"})
	out, err := w.h.Hold(Request{Bead: "tk-new", Reason: "the refinery cannot act on an item with no branch"})
	if err != nil {
		t.Fatalf("Hold of the caller's own claim: %v", err)
	}
	if got := w.row("tk-new"); got.Status != "open" || got.Assignee != "" || !slices.Contains(got.Labels, "hold:mayor") {
		t.Errorf("row %+v, want it reopened, unassigned and held", got)
	}
	if !slices.Contains(out.Removed, "its claim by gc-toolkit/gc-toolkit.refinery, released to open") {
		t.Errorf("removed %v, want the claim named", out.Removed)
	}

	w = newWorld(t, fake.Bead{Status: "in_progress", Assignee: "polecat-7"})
	_, err = w.h.Hold(Request{Bead: "tk-new", Reason: "x"})
	if !Refused(err) || !strings.Contains(err.Error(), "assigned to polecat-7") ||
		!strings.Contains(err.Error(), "gctk bead takeaway tk-new '<what its handling concluded>' --release --no-wait --db /rig/.beads && gctk bead hold-for-placement tk-new") {
		t.Fatalf("Hold of another's claim = %v, want a refusal naming the release", err)
	}
	if len(w.store.Writes()) != 0 {
		t.Errorf("a refusal wrote: %v", w.store.Writes())
	}
}

// liveRun pours a live run of formula for bead, whose step carries the first
// reaction's mark when reacts says its formula gives it.
func liveRun(s *fake.Store, bead, root, formula string, reacts bool) {
	s.Put(fake.Bead{ID: root + "-cv", Status: "open", IssueType: "convoy", Edges: []gcbd.Edge{{Type: "tracks", ID: bead, Status: "open"}}})
	s.Put(fake.Bead{ID: root, Status: "in_progress", Metadata: map[string]string{
		"gc.kind": "workflow", "gc.input_convoy_id": root + "-cv", "gc.formula_name": formula}})
	step := map[string]string{"gc.root_bead_id": root, "gc.step_ref": formula + ".react"}
	if reacts {
		step["first_reaction"] = "true"
	}
	s.Put(fake.Bead{ID: root + ".react", Status: "in_progress", Metadata: step})
}

// A hold stops no run, so a bead a live run works is refused. A first
// reaction's run triages the bead and works none of it, so it holds nothing
// back. The first reaction's mark on the run's steps decides and the formula's
// name does not: a run of a formula the pack does not ship that carries it
// holds nothing back, and a run of mol-first-reaction poured without it works
// the bead.
func TestHoldOfABeadALiveRunWorks(t *testing.T) {
	for _, formula := range []string{"mol-polecat-work", "mol-first-reaction", "mol-triage-from-another-pack"} {
		for _, reacts := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s marked %v", formula, reacts), func(t *testing.T) {
				w := newWorld(t, fake.Bead{})
				liveRun(w.store, "tk-new", "tk-r1", formula, reacts)
				_, err := w.h.Hold(Request{Bead: "tk-new", Reason: "x"})
				if reacts {
					if err != nil || !slices.Contains(w.row("tk-new").Labels, "hold:mayor") {
						t.Fatalf("Hold of a bead a first reaction runs on: %v, row %+v; want it held", err, w.row("tk-new"))
					}
					return
				}
				if !Refused(err) || !strings.Contains(err.Error(), "worked by the live run tk-r1") || len(w.store.Writes()) != 0 {
					t.Fatalf("Hold = %v, writes %v; want a refusal naming the run", err, w.store.Writes())
				}
			})
		}
	}
}

// What is not new work to place is refused, with nothing written.
func TestHoldRefusesWhatIsNotNewWork(t *testing.T) {
	for _, tc := range []struct {
		name string
		bead fake.Bead
		want string
	}{
		{"closed", fake.Bead{Status: "closed"}, "is closed"},
		{"PR-finishing", fake.Bead{Metadata: map[string]string{"anchor_bead": "tk-pr"}}, "PR-finishing work of tk-pr"},
		{"landing", fake.Bead{Status: "blocked", Metadata: map[string]string{"merge_result": "pull_request_pending"}}, "merge_result=pull_request_pending"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t, tc.bead)
			_, err := w.h.Hold(Request{Bead: "tk-new", Reason: "x"})
			if !Refused(err) || !strings.Contains(err.Error(), tc.want) || len(w.store.Writes()) != 0 {
				t.Fatalf("Hold = %v, writes %v; want a refusal naming %q", err, w.store.Writes(), tc.want)
			}
		})
	}
	w := newWorld(t, fake.Bead{})
	if _, err := w.h.Hold(Request{Bead: "tk-new"}); !Refused(err) || !strings.Contains(err.Error(), "--reason") {
		t.Fatalf("a hold with no reason = %v, want a refusal", err)
	}
}

// A bead that changed between the read and the write takes nothing: the guard
// refuses the write, and the error names the run again.
func TestHoldOfABeadThatChanged(t *testing.T) {
	w := newWorld(t, fake.Bead{Metadata: armed("mol-polecat-work")})
	w.store.BeforeUpdate = func(id string, _ []string) error {
		w.store.Put(fake.Bead{ID: id, Status: "in_progress", IssueType: "task", Assignee: "polecat-7"})
		return nil
	}
	_, err := w.h.Hold(Request{Bead: "tk-new", Reason: "x"})
	if err == nil || Refused(err) || !strings.Contains(err.Error(), "changed while it was read") ||
		!strings.Contains(err.Error(), "gctk bead hold-for-placement tk-new --db /rig/.beads --reason 'x'") {
		t.Fatalf("Hold = %v, want the guard's refusal named, with the run again", err)
	}
	if slices.Contains(w.row("tk-new").Labels, "hold:mayor") {
		t.Errorf("a refused guard wrote the hold")
	}
}

// A lock that cannot be taken stops the hold before its read.
func TestHoldStopsWhenTheLockIsHeld(t *testing.T) {
	w := newWorld(t, fake.Bead{Metadata: armed("mol-polecat-work")})
	w.h.Locked = func(string, func() error) error { return errors.New("tk-new's dispatch lock is held by pid 7") }
	if _, err := w.h.Hold(Request{Bead: "tk-new", Reason: "x"}); err == nil || Refused(err) || len(w.store.Writes()) != 0 {
		t.Fatalf("Hold = %v, writes %v; want the lock's error and nothing written", err, w.store.Writes())
	}
}
