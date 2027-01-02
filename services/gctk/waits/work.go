package waits

import (
	"fmt"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm/record"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// A run says what it is to its bead by the marks its formula gives its steps
// (keys.go), which the pour copies onto each step's bead, and an arm by the
// marks the formula it names declares, which its run would carry, so a reader
// names no formula. Which live runs on a bead are its work, and whether its arm
// is a validating closer's, are decided here alone: a command asks WorkOf and
// ArmChecks and acts on the answer, and the flight read tells each run it reads
// as WorkOf does.

// Marks is what a run is, by the marks its formula gives its steps (keys.go),
// each true when a step of the run carries it. WorkGate is a step that runs the
// work gate, which ends the run on a bead that still waits. FirstReaction is a
// first reaction, which reads its bead once and disposes it, and works none of
// it. Closer is a validating closer, which checks its bead once the work the
// bead waited on has landed, and starts no work on it.
type Marks struct {
	WorkGate, FirstReaction, Closer bool
}

// marked reports whether a mark reads true.
func marked(v string) bool { return strings.TrimSpace(v) == "true" }

// DeclaredMarks is the marks a formula's steps declare, given the metadata
// table of each step as Gas City shows the formula it resolves by that name, so
// the marks a run of it carries once poured. It is how a reader tells what an
// arm's run would be before the arm pours it.
func DeclaredMarks(steps []map[string]string) Marks {
	var m Marks
	for _, md := range steps {
		m.WorkGate = m.WorkGate || marked(md[workGateKey.Name()])
		m.FirstReaction = m.FirstReaction || marked(md[firstReactionKey.Name()])
		m.Closer = m.Closer || marked(md[closerKey.Name()])
	}
	return m
}

// Formulas is how the city resolves a formula by name for a rig, or for the
// city itself when the rig is empty: the metadata table each of its steps
// declares, which a pour copies onto the step's bead, as gascity.Runtime's
// FormulaSteps reads it. A formula it does not resolve is an error.
type Formulas interface {
	FormulaSteps(rig, name string) ([]map[string]string, error)
}

// ArmChecks reports whether the arm on row is a validating closer's, which
// checks the bead once the work it waits on has landed and starts no work on
// it: whether the formula the arm names declares the closer's mark on a step,
// as f resolves it for the arm's target, so a run of it carries the mark once
// poured. The scope is the one Gas City's sling resolves the formula in for
// that target (SlingFormulaSearchPaths in internal/sling/sling.go, at
// gastownhall/gascity main 87b5ad1df1a6): the rig the target's directory
// names, as config.ParseQualifiedName splits an agent's name, such as
// gc-toolkit in gc-toolkit/gc-toolkit.polecat, or the city's own for a target
// with no directory, a city agent. A bead with no arm, an arm that names no
// formula, which pours its target's default, and a hand-off, which pours
// nothing, check nothing. A formula f does not resolve, in a scope the city
// names no rig by among them, is an error, since whether the arm checks cannot
// be told.
func ArmChecks(f Formulas, row *ledger.Record) (bool, error) {
	a := record.Of(row)
	if a == nil || a.Formula() == "" {
		return false, nil
	}
	rig := ""
	if i := strings.LastIndex(a.Target, "/"); i >= 0 {
		rig = a.Target[:i]
	}
	steps, err := f.FormulaSteps(rig, a.Formula())
	if err != nil {
		return false, err
	}
	return DeclaredMarks(steps).Closer, nil
}

// Work is the live runs that work one bead, told apart by the marks their
// steps carry, each list in root order. Runs are the bead's work. Reactions are
// its first reactions, which read the bead once and dispose it, and work none
// of it, so a run there neither starts the bead's work nor sends it on.
type Work struct {
	Runs      []WorkRun
	Reactions []Run
}

// WorkRun is a live run that is its bead's work, with the marks its steps
// carry: WorkGate, a step that runs the work gate, which ends the run on a bead
// that still waits, and Closer, a validating closer, which checks its bead once
// the work the bead waited on has landed and starts no work on it. past is
// whether the run has passed load-context, which it has once no open step
// carries a ref ending in .load-context, so a formula with no such step counts
// as started, and gated is whether an open step runs the work gate, which ends
// the run there while something holds its bead.
type WorkRun struct {
	Run
	WorkGate, Closer bool
	past, gated      bool
}

// WorkOf reads the live runs that work bead, from live roots alone as
// LiveRunsOf reads them, and tells them apart by the marks their steps carry
// (Work). own is the run the asking caller is part of, such as a first
// reaction under its own check, which is left out by its root whatever its
// steps carry, since the caller asks about every run but its own. It is empty
// for a caller in no run. A read that fails returns an error that wraps its
// *ledger.ReadError.
func WorkOf(l *ledger.Ledger, bead, own string) (Work, error) {
	up, err := l.Dependents(bead, tracks)
	if err != nil {
		return Work{}, err
	}
	return WorkFrom(l, bead, up, own)
}

// WorkFrom answers WorkOf over up, the beads with a tracks edge onto bead, as
// l.Dependents reads them, which a caller that asks its own question of them
// reads once for both.
func WorkFrom(l *ledger.Ledger, bead string, up []*ledger.Record, own string) (Work, error) {
	runs, err := LiveRunsOf(l, bead, up)
	if err != nil {
		return Work{}, err
	}
	var w Work
	for _, r := range runs {
		if r.Root == own {
			continue
		}
		run, reacts, err := tell(l, r)
		switch {
		case err != nil:
			return Work{}, err
		case reacts:
			w.Reactions = append(w.Reactions, r)
		default:
			w.Runs = append(w.Runs, run)
		}
	}
	return w, nil
}

// Claims is how the city names the bead the calling session claimed last, as
// gascity.Runtime's CurrentClaim reads it from `gc hook current --id-only`:
// empty for a call from no session and from one that has claimed nothing, and
// an error when gc's answer names neither a bead nor none.
type Claims interface {
	CurrentClaim() (string, error)
}

// CallersRun is the run the caller is part of, which WorkOf leaves out as own:
// the root its session's current claim was poured under, which the claim names
// when it is a step of a run, as for a formula's step that asks about its run's
// own subject. A caller with no claim, or whose claim is no step of a run in
// l's store, is in no run here. A claim the city does not read returns its
// error, and a read of the claim's row that fails returns its
// *ledger.ReadError, so a caller whose run cannot be told is never taken for
// one in no run.
func CallersRun(l *ledger.Ledger, c Claims) (string, error) {
	id, err := c.CurrentClaim()
	if err != nil {
		return "", err
	}
	if id == "" {
		return "", nil
	}
	rows, err := l.Find(ledger.ByID(id).WithClosed())
	if err != nil {
		return "", err
	}
	for _, r := range rows {
		if r.ID == id {
			return str(rootBeadKey, r), nil
		}
	}
	return "", nil
}

// tell reads the steps of the live run r once, open and closed, and tells what
// the run is to its bead (tellSteps). A read that fails returns an error that
// names the run and wraps its *ledger.ReadError.
func tell(l *ledger.Ledger, r Run) (run WorkRun, reacts bool, err error) {
	steps, err := l.Find(ledger.Matching(rootBeadKey, r.Root).WithClosed())
	if err != nil {
		return WorkRun{}, false, fmt.Errorf("the steps of %s's run %s did not read: %w", r.Bead, r.Root, err)
	}
	run, reacts = tellSteps(r, steps)
	return run, reacts, nil
}

// tellSteps is what the live run r is to its bead, from its steps, open and
// closed: a first reaction, which works none of it, when a step carries the
// first reaction's mark, and otherwise its work, with the marks its steps carry
// and where it stands. A first reaction's one step closes before the
// dispatcher closes its root, and its run is still a first reaction then.
func tellSteps(r Run, steps []*ledger.Record) (run WorkRun, reacts bool) {
	run = WorkRun{Run: r, past: true}
	for _, st := range steps {
		gate := marked(str(workGateKey, st))
		reacts = reacts || marked(str(firstReactionKey, st))
		run.WorkGate = run.WorkGate || gate
		run.Closer = run.Closer || marked(str(closerKey, st))
		if st.Status() == "closed" {
			continue
		}
		if strings.HasSuffix(str(stepRefKey, st), ".load-context") {
			run.past = false
		}
		run.gated = run.gated || gate
	}
	if reacts {
		return WorkRun{}, true
	}
	return run, false
}

// stepsOf reads the steps of the live runs, open and closed, by root, in two
// reads whatever the number of runs: the live beads that carry a root, which a
// pass that holds every live bead answers from its rows, and the beads with a
// tracks edge onto any of the roots, which Gas City's pour wires from each
// step of a graph.v2 run to its root (internal/molecule/graph_apply.go at
// gastownhall/gascity 3ee2dec663). A step is its root's by the root it
// carries, as tell selects it. A member Gas City adds to a run after its pour,
// such as a loop's iteration, has no tracks edge onto the root, so a closed one
// is left out: a mark on a closed step in a loop body would go unread. A read
// that fails returns an error that wraps its *ledger.ReadError.
func stepsOf(l *ledger.Ledger, runs []Run) (map[string][]*ledger.Record, error) {
	if len(runs) == 0 {
		return nil, nil
	}
	steps := map[string][]*ledger.Record{}
	var roots []string
	for _, r := range runs {
		if _, ok := steps[r.Root]; !ok {
			steps[r.Root] = nil
			roots = append(roots, r.Root)
		}
	}
	open, err := l.Find(ledger.Carrying(rootBeadKey))
	if err != nil {
		return nil, fmt.Errorf("the open steps of the runs %s did not read: %w", strings.Join(roots, ", "), err)
	}
	closed, err := l.DependentsOfEach(roots, tracks)
	if err != nil {
		return nil, fmt.Errorf("the steps of the runs %s did not read: %w", strings.Join(roots, ", "), err)
	}
	seen := map[string]bool{}
	for _, st := range append(open, closed...) {
		root := str(rootBeadKey, st)
		if _, ok := steps[root]; !ok || seen[st.ID] {
			continue
		}
		seen[st.ID] = true
		steps[root] = append(steps[root], st)
	}
	return steps, nil
}
