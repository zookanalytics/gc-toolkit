package scenario

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// Clock is the age at which a scenario's last check makes it due again.
const Clock = 30 * 24 * time.Hour

// Unproved is the label the feedback distiller gives a lesson that closed on
// a fix its scenarios did not prove.
const Unproved = "lesson:unproved"

// taskKindKey is the bead's role, which names a lesson as a feedback pattern.
var taskKindKey = ledger.ReadOnly("task_kind", ledger.String,
	"A lesson is a bead whose task_kind is feedback-pattern: gctk scenario run reads whether each scenario's "+
		"lesson closed proved, and gctk scenario list counts the lessons closed unproved.")

// Checkout is the pack's checkout, as the suite reads it.
type Checkout interface {
	// Head is the commit the checkout holds.
	Head() (string, error)
	// Tree is the tree of path at rev, and false when either does not
	// resolve.
	Tree(rev, path string) (string, bool)
}

// Lesson is what the store says of a lesson: whether it is closed, and
// whether it closed unproved.
type Lesson struct {
	Closed, Unproved bool
}

// Suite is the suite of scenarios in the pack's checkout, with what a pass and
// the list read beside it.
type Suite struct {
	// Dir is the suite's directory in the checkout, promptfoo/ at its root.
	Dir string
	// Store is promptfoo's store of the suite's runs.
	Store Store
	// Checkout is the pack's checkout.
	Checkout Checkout
	// Model is the model Gas City resolves for an agent class now.
	Model func(class string) (string, error)
	// Ledger is the store of the pack's home rig, which holds the lessons.
	Ledger *ledger.Ledger
	// Now is the time the pass or the list reads at.
	Now func() time.Time
}

// State is one scenario's place in its checks.
type State struct {
	Scenario *Scenario
	// Model is the model its class runs now.
	Model string
	// Last is its newest complete check, nil when it has none.
	Last *Check
	// Open is a pass's check begun after Last that is not complete, nil
	// when there is none.
	Open *Check
	// Due is why the scenario is due, empty when it is not.
	Due []string
	// Rule is whether a check on Model owes runs without the rule: its class
	// runs another model than its last check ran, it tests an anchored rule,
	// and its lesson closed proved.
	Rule bool
	// Resume is whether a pass finishes Open, whose files and model are the
	// scenario's now, rather than starting a check anew.
	Resume bool
	// complete is whether each check of the scenario is complete.
	complete map[*Check]bool
}

// Reading is what one read of the suite found.
type Reading struct {
	Head    string
	History *History
	States  []*State
	// Lessons is each scenario's lesson as the store holds it.
	Lessons map[string]Lesson

	scenarios []*Scenario
	models    map[string]string
}

// restate reads each scenario's state again from the history, as a pass does
// after each eval it runs.
func (r *Reading) restate(co Checkout, now time.Time) {
	r.States = states(r.scenarios, r.History.Checks(co), r.models, r.Lessons, co, r.Head, now)
}

// Read reads the suite: its scenarios, the record since Window ago, each
// class's model and each scenario's lesson, and each scenario's state.
func (s *Suite) Read(ctx context.Context) (*Reading, error) {
	scenarios, err := s.scenarios()
	if err != nil {
		return nil, err
	}
	head, err := s.Checkout.Head()
	if err != nil {
		return nil, fmt.Errorf("the checkout's commit did not read: %w", err)
	}
	now := s.Now()
	rec, err := ReadHistory(ctx, s.Store, now.Add(-Window))
	if err != nil {
		return nil, &StoreError{err}
	}
	models := map[string]string{}
	var ids []string
	for _, sc := range scenarios {
		if _, ok := models[sc.Role]; !ok {
			if models[sc.Role], err = s.Model(sc.Role); err != nil {
				return nil, fmt.Errorf("the model of %s did not resolve: %w", sc.Role, err)
			}
		}
		if !slices.Contains(ids, sc.Lesson) {
			ids = append(ids, sc.Lesson)
		}
	}
	lessons, err := s.lessons(ids)
	if err != nil {
		return nil, err
	}
	r := &Reading{Head: head, History: rec, Lessons: lessons, scenarios: scenarios, models: models}
	r.restate(s.Checkout, now)
	return r, nil
}

// StoreError is a read of the store that failed.
type StoreError struct{ Err error }

func (e *StoreError) Error() string {
	return "the store of the scenarios' runs did not read: " + e.Err.Error()
}
func (e *StoreError) Unwrap() error { return e.Err }

// scenarios loads each scenario of the suite, by its directory's name.
func (s *Suite) scenarios() ([]*Scenario, error) {
	dir := filepath.Join(s.Dir, "scenarios")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("the suite's scenarios did not read: %w", err)
	}
	var out []*Scenario
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		sc, err := Load(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		out = append(out, sc)
	}
	return out, nil
}

// lessons reads each lesson by id from the home rig's store.
func (s *Suite) lessons(ids []string) (map[string]Lesson, error) {
	out := map[string]Lesson{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.Ledger.Find(ledger.ByID(ids...).WithClosed())
	if err != nil {
		return nil, fmt.Errorf("the scenarios' lessons did not read: %w", err)
	}
	for _, r := range rows {
		out[r.ID] = Lesson{Closed: r.Status() == "closed", Unproved: slices.Contains(r.Labels(), Unproved)}
	}
	return out, nil
}

// UnprovedLessons counts the lessons closed unproved.
func (s *Suite) UnprovedLessons() (int, error) {
	rows, err := s.Ledger.Find(ledger.Matching(taskKindKey, "feedback-pattern").WithClosed().InStatus("closed"))
	if err != nil {
		return 0, fmt.Errorf("the lessons did not read: %w", err)
	}
	n := 0
	for _, r := range rows {
		if slices.Contains(r.Labels(), Unproved) {
			n++
		}
	}
	return n, nil
}

// proved is a lesson that closed on a fix its scenarios proved.
func (l Lesson) proved() bool { return l.Closed && !l.Unproved }

// path is a scenario's directory in the checkout.
func path(name string) string { return "promptfoo/scenarios/" + name }

// states is each scenario's state, from its checks oldest first. A check owes
// runs without the rule when its model is not its scenario's last complete
// check's, the scenario tests an anchored rule and the lesson closed proved. A
// scenario of a fix that names its files runs without the fix at the fix's
// base commit, which no pass has, so its checks run with the fix alone.
func states(scenarios []*Scenario, checks []*Check, models map[string]string, lessons map[string]Lesson,
	co Checkout, head string, now time.Time) []*State {
	var out []*State
	for _, sc := range scenarios {
		st := &State{Scenario: sc, Model: models[sc.Role], complete: map[*Check]bool{}}
		ruled := sc.Anchored() && lessons[sc.Lesson].proved()
		for _, c := range checks {
			if c.Scenario != sc.Name {
				continue
			}
			rule := !c.Proving && ruled && st.Last != nil && st.Last.Model != c.Model
			if st.complete[c] = c.Complete(rule); st.complete[c] {
				st.Last = c
			}
		}
		for i := len(checks) - 1; i >= 0; i-- {
			c := checks[i]
			if c == st.Last {
				break
			}
			if c.Scenario == sc.Name && !c.Proving && !st.complete[c] {
				st.Open = c
				break
			}
		}
		st.Rule = ruled && st.Last != nil && st.Last.Model != st.Model
		tree, _ := co.Tree(head, path(sc.Name))
		if st.Open != nil {
			t, ok := co.Tree(st.Open.Commit, path(sc.Name))
			st.Resume = ok && t == tree && st.Open.Model == st.Model
		}
		switch {
		case st.Last == nil:
			st.Due = append(st.Due, "it has no complete check")
		default:
			if age := now.Sub(st.Last.Ended); age >= Clock {
				st.Due = append(st.Due, fmt.Sprintf("its last check is %d days old", int(age.Hours()/24)))
			}
			if st.Last.Model != st.Model {
				st.Due = append(st.Due, fmt.Sprintf("its class runs %s now, where its last check ran %s", st.Model, st.Last.Model))
			}
			if t, ok := co.Tree(st.Last.Commit, path(sc.Name)); !ok {
				st.Due = append(st.Due, fmt.Sprintf("its last check's commit %s is not in the checkout", short(st.Last.Commit)))
			} else if t != tree {
				st.Due = append(st.Due, "its files changed since its last check")
			}
		}
		if st.Open != nil {
			st.Due = append(st.Due, fmt.Sprintf("a check begun %s is not complete", day(st.Open.Began)))
		}
		out = append(out, st)
	}
	return out
}

// Work is the check a pass works on for a due scenario: Open when it resumes
// it, else a check begun anew at head on the scenario's model.
func (st *State) Work(head string) *Check {
	if st.Resume {
		return st.Open
	}
	return &Check{Scenario: st.Scenario.Name, Commit: head, Model: st.Model}
}
