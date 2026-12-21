// Package waits answers what holds a bead, from one snapshot of the store
// (docs/gctk-architecture.md, "The bead holds contract"). The answer is the
// store's: waits reads the store's blocked set with the blockers it names on
// each bead and the close times of the waits that have landed, and computes no
// wait itself. It never walks the dependency graph and never judges a gate, so a
// change in the store's rule reaches every caller at once.
//
// What it adds over the store's answer is the rule that applies by where the
// work is. Work that has not started is held while the store keeps it out of bd
// ready for a wait, its own or a parent-child ancestor's. Work in flight is held
// only by its own waits, the ones bd refuses its close for, because a wait gates
// claims, not running work. Whether a bead is in flight is steering.md's test
// (In flight), held here in one definition as adopted debt: a bead's execution
// state lives at once in its status, its metadata stamps and the position of a
// workflow poured for it, and the test goes once that state has one home.
//
// The package sits outside internal/ so the helm board, which lies outside
// services/gctk, can import it.
package waits

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm/record"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	prrecord "github.com/zookanalytics/gc-toolkit/services/gctk/pr/record"
)

// Status is what holds a bead, in one word.
type Status string

const (
	// Blocked is a bead a wait of its own holds.
	Blocked Status = "blocked"
	// Held is a bead whose work has not started, which only an ancestor's wait
	// holds.
	Held Status = "held"
	// Unjudged is a bead with a waits-for edge of its own. The bd the city runs
	// judges such an edge by its spawner's status rather than by its gate, so the
	// store cannot say whether it holds, and the answer stands until bd judges
	// the gate. A caller that acts holds such a bead.
	Unjudged Status = "unjudged"
	// Clear is a bead nothing holds.
	Clear Status = "clear"
)

// Wait is one wait: the bead waited on, the type of the edge onto it, and that
// bead's title, status, issue type and await type, which tell a gate a person
// answers from work. Ancestor names the ancestor whose wait it is, and is empty
// for a wait of the bead's own. A waits-for wait is unjudged.
type Wait struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Title     string `json:"title"`
	Status    string `json:"status"`
	IssueType string `json:"issue_type,omitempty"`
	AwaitType string `json:"await_type,omitempty"`
	Ancestor  string `json:"ancestor,omitempty"`
}

// Unjudged reports whether the wait is one the store cannot judge yet, a
// waits-for wait ([Unjudged]).
func (w Wait) Unjudged() bool { return w.Type == ledger.EdgeWaitsFor }

// Foreign is one of a bead's wait edges onto a bead its store does not hold, an
// edge into another store, which holds nothing.
type Foreign struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

// Arm is the arm on a bead armed to start by itself, as the arm's record
// decodes it (record.Arm): the pool or agent a sling goes to, the formula it
// pours, why and by whom it was armed and when, and the attempts made on it.
type Arm = record.Arm

// Holds is what holds one bead. Waits are the waits behind its status: its own
// for a blocked or an unjudged bead, and for a held bead the waits of the
// ancestor the store's answers lead to, parent by parent. Pending are its own
// waits that have not landed. LastLanded is when the last wait that applies to
// it landed, by the rule for where its work is: its own waits, and for work that
// has not started the waits of each live ancestor too, since they hold that work
// as its own do. InFlight is why the bead is in flight, empty when it is not. Arm
// is nil when the bead carries none, and Foreign lists its wait edges into
// another store.
type Holds struct {
	ID         string    `json:"id"`
	Status     Status    `json:"status"`
	Waits      []Wait    `json:"waits"`
	Pending    []Wait    `json:"pending"`
	LastLanded string    `json:"last_landed"`
	InFlight   string    `json:"in_flight"`
	Arm        *Arm      `json:"arm"`
	Foreign    []Foreign `json:"foreign"`
}

// waitTypes are the edge types the store's blocked rule reads as a wait of the
// bead's own.
var waitTypes = []string{ledger.EdgeBlocks, ledger.EdgeConditionalBlocks, ledger.EdgeWaitsFor}

func isWait(e ledger.Edge) bool { return slices.Contains(waitTypes, e.Type) }

// notHeld is why Holds answers a bead the store does not hold.
const notHeld = "the store holds no such bead"

// NotHeld reports whether err is Holds' answer for a bead the store does not
// hold, such as one in another store, rather than a read that failed.
func NotHeld(err error) bool {
	var re *ledger.ReadError
	return errors.As(err, &re) && re.Reason == notHeld
}

// Snapshot is one pass's read of what holds the beads named: the ledger's
// snapshot of them and their ancestors with the store's blocked set, the
// listing's view of each one's edges, and the runs that tell whether each is in
// flight and which of its live runs are still at load-context. Every question
// asked of it in a pass gets the same answer.
type Snapshot struct {
	ls      *ledger.Snapshot
	missing map[string]error
	foreign map[string][]Foreign
	flight  map[string]string
	loading map[string]string
	unheld  map[string]Run
}

// ReadStore reads one snapshot of what holds each bead named, as Read does,
// from the city's store at db, a store's .beads directory, or, when db is
// empty, from the store gc routes a read of the first bead to
// ([ledger.Open]). Every read names that one store, so a bead's edge
// into another store is never read as one its store holds. It is the entry for
// a reader the ledger is internal to, the helm board among them, which names
// each rig's store.
func ReadStore(db string, ids ...string) (*Snapshot, error) {
	l, err := ledger.Open(db, ids...)
	if err != nil {
		return nil, err
	}
	return Read(l, ids...)
}

// Read reads one snapshot of what holds each bead named. A bead the store does
// not hold gets its error from Holds, and every other bead is answered. A read
// that fails fails the snapshot with its *ledger.ReadError.
func Read(l *ledger.Ledger, ids ...string) (*Snapshot, error) { return ReadFrom(l, nil, ids...) }

// ReadFrom reads one snapshot as Read does, over listed, rows the caller read
// in the same pass by ledger.ByID(...).WithClosed(), so a bead named among them
// is not listed again. It lists the beads named that listed does not hold.
func ReadFrom(l *ledger.Ledger, listed []*ledger.Record, ids ...string) (*Snapshot, error) {
	ids = slices.Compact(slices.Sorted(slices.Values(ids)))
	s := &Snapshot{missing: map[string]error{}, foreign: map[string][]Foreign{}, flight: map[string]string{},
		loading: map[string]string{}, unheld: map[string]Run{}}
	var unlisted []string
	for _, id := range ids {
		if !slices.ContainsFunc(listed, func(r *ledger.Record) bool { return r.ID == id }) {
			unlisted = append(unlisted, id)
		}
	}
	more, err := l.Find(ledger.ByID(unlisted...).WithClosed())
	if err != nil {
		return nil, err
	}
	listed = append(slices.Clone(listed), more...)
	edges := make(map[string][]ledger.Edge, len(ids))
	for _, r := range listed {
		if !slices.Contains(ids, r.ID) {
			continue
		}
		e, err := r.Edges()
		if err != nil {
			return nil, &ledger.ReadError{ID: r.ID, Reason: "its edges did not decode: " + err.Error()}
		}
		edges[r.ID] = e
	}
	var held []string
	for _, id := range ids {
		if _, ok := edges[id]; !ok {
			s.missing[id] = &ledger.ReadError{ID: id, Reason: notHeld}
			continue
		}
		held = append(held, id)
	}
	if len(held) == 0 {
		return s, nil
	}
	if s.ls, err = l.ReadFrom(listed, held...); err != nil {
		return nil, err
	}
	if err := s.readForeign(l, held, edges); err != nil {
		return nil, err
	}
	if err := s.readFlight(l, held); err != nil {
		return nil, err
	}
	return s, nil
}

// readForeign finds each bead's wait edges into another store. A snapshot's
// record leaves out an edge whose far bead the store does not hold, and the
// listing keeps every edge, so an edge the listing has and the record lacks is a
// candidate, and one more read of the candidates' far beads names the ones the
// store does not hold.
func (s *Snapshot) readForeign(l *ledger.Ledger, ids []string, listed map[string][]ledger.Edge) error {
	shown := make(map[string][]ledger.Edge, len(ids))
	var far []string
	for _, id := range ids {
		r, _ := s.ls.Record(id)
		e, err := r.Edges()
		if err != nil {
			return &ledger.ReadError{ID: id, Reason: "its edges did not decode: " + err.Error()}
		}
		shown[id] = e
		for _, c := range candidates(listed[id], e) {
			far = append(far, c.ID)
		}
	}
	rows, err := l.Find(ledger.ByID(far...).WithClosed())
	if err != nil {
		return err
	}
	held := map[string]bool{}
	for _, r := range rows {
		held[r.ID] = true
	}
	for _, id := range ids {
		if f := foreignOf(listed[id], shown[id], held); len(f) > 0 {
			s.foreign[id] = f
		}
	}
	return nil
}

// candidates are the wait edges the listing has that the record lacks.
func candidates(listed, shown []ledger.Edge) []ledger.Edge {
	var out []ledger.Edge
	for _, e := range listed {
		if isWait(e) && !slices.ContainsFunc(shown, func(x ledger.Edge) bool { return x.ID == e.ID && x.Type == e.Type }) {
			out = append(out, e)
		}
	}
	return out
}

// foreignOf is the candidates whose far bead the store does not hold, held
// naming the far beads it does. A candidate whose far bead the store holds is
// not one into another store. A write between the reads made them disagree,
// such as the edge's removal after the listing read it or the far bead's
// creation after the snapshot left the edge out.
func foreignOf(listed, shown []ledger.Edge, held map[string]bool) []Foreign {
	var out []Foreign
	for _, e := range candidates(listed, shown) {
		if !held[e.ID] {
			out = append(out, Foreign{ID: e.ID, Type: e.Type})
		}
	}
	return out
}

// holdingFormulas is the formulas whose first step holds a bead that still
// waits: the load-context of each runs work-gate.sh, which ends the run on such
// a bead and arms it to be sent again once nothing holds it (the work skill,
// "Release its wait first"). TestHoldingFormulasRunTheWorkGate holds it to the
// pack's formulas. The load-context of no other formula reads what holds the
// bead, so no wait holds a live run of one.
var holdingFormulas = []string{"mol-polecat-work", "mol-polecat-research-first"}

// IsHoldingFormula reports whether formula's first step holds a bead that still
// waits.
func IsHoldingFormula(formula string) bool {
	return slices.Contains(holdingFormulas, formula)
}

// HoldingFormulas is the formulas whose first step holds a bead that still
// waits, in the order a message names them.
func HoldingFormulas() []string { return slices.Clone(holdingFormulas) }

// reaction is the formula of a first reaction, whose run triages the bead and
// works none of it.
const reaction = "mol-first-reaction"

// readFlight decides, for each bead, whether it is in flight. Its own row
// settles most beads, and only the beads it does not settle need the runs read,
// which also name the first live run of each still at load-context on a holding
// formula and the first on any other formula. A first reaction's run
// neither puts its bead in flight nor is named as a run at load-context, since
// it begins none of the bead's work.
func (s *Snapshot) readFlight(l *ledger.Ledger, ids []string) error {
	var unsettled []string
	for _, id := range ids {
		r, _ := s.ls.Record(id)
		why, err := rowFlight(r)
		if err != nil {
			return err
		}
		if why == "" {
			unsettled = append(unsettled, id)
			continue
		}
		s.flight[id] = why
	}
	if len(unsettled) == 0 {
		return nil
	}
	runs, err := LiveRuns(l)
	if err != nil {
		return err
	}
	for _, r := range runs {
		if r.Bead == "" || r.Formula == reaction || !slices.Contains(unsettled, r.Bead) || s.flight[r.Bead] != "" {
			continue
		}
		past, err := pastLoadContext(l, r.Root)
		if err != nil {
			return err
		}
		switch {
		case past:
			s.flight[r.Bead] = "workflow " + r.Root + " past load-context"
		case !IsHoldingFormula(r.Formula):
			if _, ok := s.unheld[r.Bead]; !ok {
				s.unheld[r.Bead] = r
			}
		case s.loading[r.Bead] == "":
			s.loading[r.Bead] = r.Root
		}
	}
	return nil
}

// rowFlight is why the bead's own row shows it in flight: a claim status,
// in_progress or hooked, or a key that the work's start writes. It is empty when
// the row shows neither.
func rowFlight(r *ledger.Record) (string, error) {
	if st := r.Status(); st == "in_progress" || st == "hooked" {
		return "status " + st, nil
	}
	for _, k := range []interface {
		Get(*ledger.Record) (string, bool, error)
		Name() string
	}{prrecord.Branch, prrecord.Result, prrecord.Rejection} {
		v, _, err := k.Get(r)
		if err != nil {
			return "", err
		}
		if v != "" {
			return "carries " + k.Name(), nil
		}
	}
	return "", nil
}

// InFlight is why the bead is in flight, by steering.md's test, empty when it
// is not: someone has claimed it, it carries branch, merge_result or
// rejection_reason, or a live workflow poured for it has passed load-context.
func (s *Snapshot) InFlight(id string) (string, error) {
	if err := s.missing[id]; err != nil {
		return "", err
	}
	if _, ok := s.record(id); !ok {
		return "", &ledger.ReadError{ID: id, Reason: "the snapshot did not read it"}
	}
	return s.flight[id], nil
}

// AtLoadContext is the root of a live workflow poured for the bead on a
// holding formula that has not passed load-context, the first in root order,
// empty when none has or when the bead is in flight. Load-context's gate has
// not let such a run through, so a wait that holds the bead now is one that
// gate reads before the work starts. UnheldRun names a run of any other
// formula.
func (s *Snapshot) AtLoadContext(id string) (string, error) {
	if err := s.missing[id]; err != nil {
		return "", err
	}
	if _, ok := s.record(id); !ok {
		return "", &ledger.ReadError{ID: id, Reason: "the snapshot did not read it"}
	}
	if s.flight[id] != "" {
		return "", nil
	}
	return s.loading[id], nil
}

// UnheldRun is the first live run, in root order, poured for the bead on any
// other formula than a holding one that has not passed load-context, the zero
// Run when none has or when the bead is in flight. No wait holds such a run:
// its load-context reads none, so its work goes on whatever holds the bead.
func (s *Snapshot) UnheldRun(id string) (Run, error) {
	if err := s.missing[id]; err != nil {
		return Run{}, err
	}
	if _, ok := s.record(id); !ok {
		return Run{}, &ledger.ReadError{ID: id, Reason: "the snapshot did not read it"}
	}
	if s.flight[id] != "" {
		return Run{}, nil
	}
	return s.unheld[id], nil
}

func (s *Snapshot) record(id string) (*ledger.Record, bool) {
	if s.ls == nil {
		return nil, false
	}
	return s.ls.Record(id)
}

// Holds answers what holds the bead. A read that could not answer returns its
// *ledger.ReadError and no status, and so does a bead the store marks blocked
// that its blocked listing left out. A bead with a waits-for edge of its own
// reads Unjudged, which is not a failed read.
func (s *Snapshot) Holds(id string) (Holds, error) {
	if err := s.missing[id]; err != nil {
		return Holds{}, err
	}
	r, ok := s.record(id)
	if !ok {
		return Holds{}, &ledger.ReadError{ID: id, Reason: "the snapshot did not read it"}
	}
	own, err := r.Edges()
	if err != nil {
		return Holds{}, &ledger.ReadError{ID: id, Reason: "its edges did not decode: " + err.Error()}
	}
	h := Holds{ID: id, Waits: []Wait{}, Pending: []Wait{}, InFlight: s.flight[id], Arm: record.Of(r), Foreign: []Foreign{}}
	if h.LastLanded, err = s.lastLanded(r, own, h.InFlight == ""); err != nil {
		return Holds{}, err
	}
	if f := s.foreign[id]; f != nil {
		h.Foreign = f
	}
	ans, err := s.ls.Blocking(id)
	var wf *ledger.WaitsForError
	switch {
	case errors.As(err, &wf):
		h.Status = Unjudged
		h.Waits = waitsOn(own, append(slices.Clone(wf.Spawners), wf.Blocks...), "")
		h.Pending = h.Waits
	case err != nil:
		return Holds{}, err
	case !ans.Blocked:
		h.Status = Clear
	case len(ans.On) > 0:
		h.Status = Blocked
		h.Waits = waitsOn(own, ans.On, "")
		h.Pending = h.Waits
	case h.InFlight != "":
		h.Status = Clear
	default:
		h.Status = Held
		if h.Waits, err = s.inherited(id, ans.Through); err != nil {
			return Holds{}, err
		}
	}
	return h, nil
}

// inherited follows the store's answer up from the parent a bead is held
// through to the ancestor whose own waits hold it, and returns those waits,
// each naming that ancestor. An ancestor with a waits-for edge of its own is the
// one, with its waits unjudged. An ancestor the store could not answer, or one
// its listing does not hold, leaves the bead's answer unread.
func (s *Snapshot) inherited(id, through string) ([]Wait, error) {
	seen := map[string]bool{id: true}
	for cur := through; ; {
		if seen[cur] {
			return nil, &ledger.ReadError{ID: id, Reason: fmt.Sprintf("the store holds it through %s, whose ancestry comes back to itself", cur)}
		}
		seen[cur] = true
		r, ok := s.record(cur)
		if !ok {
			return nil, &ledger.ReadError{ID: id, Reason: "the snapshot did not read its ancestor " + cur}
		}
		edges, err := r.Edges()
		if err != nil {
			return nil, &ledger.ReadError{ID: id, Reason: fmt.Sprintf("the edges of its ancestor %s did not decode: %v", cur, err)}
		}
		ans, err := s.ls.Blocking(cur)
		var wf *ledger.WaitsForError
		switch {
		case errors.As(err, &wf):
			return waitsOn(edges, append(slices.Clone(wf.Spawners), wf.Blocks...), cur), nil
		case err != nil:
			return nil, &ledger.ReadError{ID: id, Reason: fmt.Sprintf("the store holds it through %s, which it could not answer: %v", cur, err)}
		case !ans.Blocked:
			return nil, &ledger.ReadError{ID: id, Reason: fmt.Sprintf("the store holds it through %s, which its blocked listing does not hold", cur)}
		case len(ans.On) > 0:
			return waitsOn(edges, ans.On, cur), nil
		}
		cur = ans.Through
	}
}

// waitsOn is the wait edges among edges onto the beads ids names, in the order
// named, each naming ancestor, the bead whose edges they are, unless that is the
// bead asked about.
func waitsOn(edges []ledger.Edge, ids []string, ancestor string) []Wait {
	out := []Wait{}
	for _, id := range ids {
		for _, e := range edges {
			if e.ID == id && isWait(e) {
				out = append(out, Wait{ID: e.ID, Type: e.Type, Title: e.Title, Status: e.Status,
					IssueType: e.IssueType, AwaitType: e.AwaitType, Ancestor: ancestor})
			}
		}
	}
	return out
}

// lastLanded is when the last wait that applies to the bead landed: the latest
// close time among its own blocks and conditional-blocks edges onto a closed
// bead and, for work that has not started, among those of each live ancestor on
// every line its parent-child edges lead up. A closed or pinned ancestor ends
// its own line, since its waits hold nothing below it, and so does one the
// snapshot did not read. It is empty when none has closed. A waits-for edge
// lands when its gate opens, which no close time records, so its spawner's
// close is no landing.
func (s *Snapshot) lastLanded(r *ledger.Record, own []ledger.Edge, unstarted bool) (string, error) {
	last, text, err := landedAmong(r.ID, own, time.Time{}, "")
	if err != nil || !unstarted {
		return text, err
	}
	seen := map[string]bool{r.ID: true}
	queue, err := r.Parents()
	if err != nil {
		return "", &ledger.ReadError{ID: r.ID, Reason: "its edges did not decode: " + err.Error()}
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if seen[cur] {
			continue
		}
		seen[cur] = true
		a, ok := s.record(cur)
		if !ok {
			continue
		}
		if st := a.Status(); st == "closed" || st == "pinned" {
			continue
		}
		edges, err := a.Edges()
		if err != nil {
			return "", &ledger.ReadError{ID: cur, Reason: "its edges did not decode: " + err.Error()}
		}
		if last, text, err = landedAmong(cur, edges, last, text); err != nil {
			return "", err
		}
		parents, err := a.Parents()
		if err != nil {
			return "", &ledger.ReadError{ID: cur, Reason: "its edges did not decode: " + err.Error()}
		}
		queue = append(queue, parents...)
	}
	return text, nil
}

// landedAmong is the later of last, whose stored text is text, and the latest
// close among edges' blocks and conditional-blocks waits onto a closed bead.
func landedAmong(id string, edges []ledger.Edge, last time.Time, text string) (time.Time, string, error) {
	for _, e := range edges {
		if (e.Type != ledger.EdgeBlocks && e.Type != ledger.EdgeConditionalBlocks) || e.Status != "closed" {
			continue
		}
		at, err := time.Parse(time.RFC3339Nano, e.ClosedAt)
		if err != nil {
			return last, "", &ledger.ReadError{ID: id, Reason: fmt.Sprintf("the close time of %s, %q, does not read as a time", e.ID, e.ClosedAt)}
		}
		if text == "" || at.After(last) {
			last, text = at, e.ClosedAt
		}
	}
	return last, text, nil
}
