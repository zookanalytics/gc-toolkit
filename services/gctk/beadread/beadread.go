// Package beadread answers `gctk bead read`: one bead's working context, read
// from its store in one pass, for an agent orienting on it. A Reading holds the
// bead's core, the store that answered, the beads it is tied to, what holds it
// with how far the city carries each wait, and its children when it has any.
// With full it also holds what a sitting opens on: the bead's description, its
// notes, its own human gates with their answers, the conversations about it
// with their outcomes, and, while its pull request is open, where that PR
// stands.
//
// Each question goes to the domain that owns it, through one listing of the
// store: what holds a bead to waits, where a bead and each wait stand to
// standing, a PR's state to the pr domain and the anchor's record to pr/record.
// The package holds only the rules of the reading itself: which edges it names
// and how many, which children it counts, and which reads leave the verdict
// stuck and unread.
package beadread

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/listing"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/prstatus"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/record"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing"
	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
)

// The keys the core reads that no domain owns, each declared read-only. A key
// the pack still writes is defined in lifecycle/lifecycle.toml, and a retired
// key's declaration is its definition.
var (
	taskKindKey = ledger.ReadOnly("task_kind", ledger.String,
		"A bead's role (lifecycle/lifecycle.toml), which gctk bead read shows in the bead's core.")
	routedToKey = ledger.ReadOnly("gc.routed_to", ledger.String,
		"The pool or agent a bead is routed to, which gctk bead read shows in the bead's core.")
	executionRoutedKey = ledger.ReadOnly("gc.execution_routed_to", ledger.String,
		"The route Gas City's sling stamps on a work bead whose workflow it started. gctk bead read shows it "+
			"as provenance, not a live route.")
	originKey = ledger.ReadOnly("gc.origin", ledger.String,
		"operator on a topic a person commissioned, which gctk bead read shows in the bead's core.")
	firstReactionKey = ledger.ReadOnly("gc.first_reaction", ledger.String,
		"RETIRED: the exit an older first reaction recorded on its subject. Nothing writes it, and gctk bead "+
			"read shows it on a bead that still carries it.")
	firstReactionTargetKey = ledger.ReadOnly("gc.first_reaction_target", ledger.String,
		"RETIRED: the target an older first reaction named on its subject. Nothing writes it, and gctk bead "+
			"read shows it beside gc.first_reaction.")
)

// The edge types the reading names that the store's blocked rule does not
// read: a conversation or a convoy tracks the bead it is about, a bead that
// waits on another until it closes carries an until edge, and related is the
// older spelling of relates-to.
const (
	edgeTracks  = "tracks"
	edgeUntil   = "until"
	edgeRelated = "related"
)

// AwaitedCap is how many of the beads that wait on a bead the reading names,
// the open ones first. It counts the rest, since a gate can hold a hundred
// parked beads and the edges are part of every read.
const AwaitedCap = 10

// Reading is one bead's working context.
type Reading struct {
	Subject Subject
	// Store is the store the read answered from, its .beads directory.
	Store    string
	Edges    Edges
	Frontier Frontier
	// Children is the bead's direct children, nil when it has none.
	Children *Children
	// Full is what a sitting opens on, nil unless the read was asked for it.
	Full *Full
}

// Subject is the bead's core: its own fields, its routing, its origin, the
// retired first-reaction record an older reaction left on it, and its anchor
// record when it carries one.
type Subject struct {
	ID, Title, Status, IssueType, Assignee string
	Priority                               int
	TaskKind, RoutedTo, ExecutionRoutedTo  string
	Origin                                 string
	FirstReaction, FirstReactionTarget     string
	// Anchor is nil on a bead that carries no merge_result.
	Anchor *Anchor
}

// Anchor is the part of a merge anchor's record the core shows.
type Anchor struct {
	MergeResult, PRNumber, Branch, MergedTarget string
}

// Ref names a bead: its id, title and status, the last two empty for a bead
// the store does not hold.
type Ref struct {
	ID, Title, Status string
}

// Edges is the beads the bead is tied to, which hold nothing: its parent, its
// relates-to links, the beads that track it, and the beads that wait on it.
type Edges struct {
	// Parent is nil for a bead with no parent.
	Parent    *Ref
	RelatesTo []Ref
	// TrackedBy is every bead that tracks it: a conversation about it, a
	// convoy that carries it.
	TrackedBy []Ref
	// AwaitedBy is at most AwaitedCap of the beads with a blocks or an until
	// edge onto it, the open ones first, each set in id order. Awaited counts
	// them all, and AwaitedOpen the open ones.
	AwaitedBy            []Waiter
	Awaited, AwaitedOpen int
	// Unread says why a read of the beads that track it or wait on it did not
	// answer, "" when both did.
	Unread string
}

// Waiter is a bead that waits on the subject, by the edge type it waits with.
type Waiter struct {
	Ref
	Edge string
}

// Frontier is what holds the bead and how far the city carries each wait.
type Frontier struct {
	// Verdict is ready when nothing holds the bead, advancing when every wait
	// behind what holds it advances, and stuck when one does not or a read
	// did not answer.
	Verdict string
	// Holds is waits' status for the bead, or unread when it did not answer.
	Holds string
	// Unread says why the verdict, or where a wait behind it stands, could not
	// be read, "" when both could.
	Unread string
	// Open is each wait behind what holds the bead, in waits' order.
	Open []Wait
	// ClosedBlockers counts the bead's own blocks edges onto closed beads.
	ClosedBlockers int
	// Foreign is each of its wait edges into another store, which hold
	// nothing.
	Foreign []string
}

// Wait is one wait behind what holds the bead.
type Wait struct {
	Ref
	// Ancestor names the ancestor whose wait it is, "" for the bead's own.
	Ancestor string
	// Unjudged is true for a waits-for wait, which the store cannot judge yet.
	Unjudged bool
	Advance  standing.Advance
}

// Children is the bead's direct children in every status, a bd set-state
// event left out: the open ones named with how far the city carries each, and
// the closed ones counted.
type Children struct {
	Total, Open, Closed, Advancing, Stuck int
	OpenNamed                             []Child
	// Unread says why the children, or where the open ones stand, did not
	// read, "" when both did.
	Unread string
}

// Child is one open child.
type Child struct {
	Ref
	Advance standing.Advance
}

// Full is what a sitting opens on.
type Full struct {
	Description, Notes string
	// Gates is each human gate the bead's own blocks edges name, with the
	// person's answer once the gate closed.
	Gates []Outcome
	// Conversations is each bead that tracks the bead and is not a convoy,
	// with its outcome once it closed.
	Conversations []Outcome
	// PR is where the bead's pull request stands, nil while it has none open.
	PR *PRStanding
	// Unread says why a part of it did not read, one line each.
	Unread []string
}

// Outcome is a bead and its close reason, "" while it is open.
type Outcome struct {
	Ref
	Answer string
}

// PRStanding is a PR's state as gctk pr status prints it: its status, and each
// condition not met as "<kind>: <detail>".
type PRStanding struct {
	Status     string
	Conditions []string
}

// NotHeldError is the error of a read of a bead the store does not hold.
type NotHeldError struct{ ID, Store string }

func (e *NotHeldError) Error() string {
	if e.Store == "" {
		return e.ID + " did not resolve to a bead in the store it routes to"
	}
	return e.ID + " did not resolve to a bead in " + e.Store
}

// Unread reports whether any part of the reading did not answer.
func (r *Reading) Unread() bool {
	return r.Edges.Unread != "" || r.Frontier.Unread != "" || (r.Children != nil && r.Children.Unread != "") ||
		(r.Full != nil && len(r.Full.Unread) > 0)
}

// Read reads bead id's context from the store at db, a store's .beads
// directory, or, with db empty, from the store gc routes a read of id to.
// Every read of the store ends when ctx does. With full it adds what a sitting
// opens on. A bead the store does not hold returns a *NotHeldError, and a read
// that fails before the bead is read returns its error. Once the bead is read,
// a part that does not read leaves the rest, and says why it is unread.
func Read(ctx context.Context, db, id string, full bool) (*Reading, error) {
	if db == "" {
		routed, err := ledger.Route(id)
		if err != nil {
			return nil, err
		}
		db = routed
	}
	l, err := ledger.OpenContext(ctx, db, id)
	if err != nil {
		return nil, err
	}
	r, err := Over(l, id, full)
	var nh *NotHeldError
	if errors.As(err, &nh) {
		nh.Store = db
	}
	if r != nil {
		r.Store = db
	}
	return r, err
}

// Over reads bead id's context through l, as Read does, for a caller that holds
// the ledger, such as a test over a fake store. Its Store is empty.
func Over(l *ledger.Ledger, id string, full bool) (*Reading, error) {
	pass := l.Pass()
	ls, err := listing.Over(pass)
	if err != nil {
		return nil, err
	}
	found, err := pass.Find(ledger.ByID(id).WithClosed())
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(found, func(r *ledger.Record) bool { return r.ID == id })
	if i < 0 {
		return nil, &NotHeldError{ID: id}
	}
	subj := found[i]
	rd := &reader{id: id, pass: pass, ls: ls, subj: subj}
	if err := rd.core(); err != nil {
		return nil, err
	}
	rd.edges()
	rd.children()
	rd.frontier()
	if full {
		rd.full()
	}
	return &rd.out, nil
}

// reader is one read's state.
type reader struct {
	id   string
	pass *ledger.Ledger
	ls   *listing.Listing
	subj *ledger.Record
	out  Reading
	// own is the subject's own edges, far each bead they name that the store
	// holds, and trackers each bead that tracks it.
	own         []ledger.Edge
	far         map[string]*ledger.Record
	farErr      error
	trackers    []*ledger.Record
	trackersErr error
}

// text is a String key's value on r, "" when r does not hold it. A String
// key's stored text always decodes.
func text(k ledger.Key[string], r *ledger.Record) string {
	v, _, _ := k.Get(r)
	return v
}

func view(v ledger.View[string], r *ledger.Record) string {
	s, _, _ := v.Get(r)
	return s
}

func (rd *reader) core() error {
	r := rd.subj
	edges, err := r.Edges()
	if err != nil {
		return &ledger.ReadError{ID: r.ID, Reason: "its edges did not decode: " + err.Error()}
	}
	rd.own = edges
	s := Subject{ID: r.ID, Title: r.Title(), Status: r.Status(), IssueType: r.IssueType(), Assignee: r.Assignee(),
		Priority: r.Priority(), TaskKind: text(taskKindKey, r), RoutedTo: text(routedToKey, r),
		ExecutionRoutedTo: text(executionRoutedKey, r), Origin: text(originKey, r),
		FirstReaction: text(firstReactionKey, r), FirstReactionTarget: text(firstReactionTargetKey, r)}
	rec, err := record.Read(r)
	if err != nil {
		return err
	}
	if rec.Result != "" {
		s.Anchor = &Anchor{MergeResult: rec.Result, PRNumber: rec.Number, Branch: view(record.Branch, r),
			MergedTarget: rec.Target}
	}
	rd.out.Subject = s
	// The beads the subject's own edges name, read at once, closed ones among
	// them: its parents, its links and what it waits on.
	var ids []string
	for _, e := range edges {
		ids = append(ids, e.ID)
	}
	rd.far = map[string]*ledger.Record{}
	if len(ids) > 0 {
		recs, err := rd.pass.Find(ledger.ByID(ids...).WithClosed())
		if err != nil {
			rd.farErr = err
		}
		for _, f := range recs {
			rd.far[f.ID] = f
		}
	}
	return nil
}

// ref names the bead id from what the store holds of it.
func (rd *reader) ref(id string) Ref {
	if f, ok := rd.far[id]; ok {
		return Ref{ID: id, Title: f.Title(), Status: f.Status()}
	}
	return Ref{ID: id}
}

func (rd *reader) edges() {
	e := &rd.out.Edges
	var unread []string
	if rd.farErr != nil {
		unread = append(unread, "the beads its own edges name did not read: "+rd.farErr.Error())
	}
	parents, _ := rd.subj.Parents()
	if len(parents) > 0 {
		p := rd.ref(parents[0])
		e.Parent = &p
	}
	for _, own := range rd.own {
		if own.Type == ledger.EdgeRelatesTo || own.Type == edgeRelated {
			e.RelatesTo = append(e.RelatesTo, rd.ref(own.ID))
		}
	}
	trackers, err := rd.pass.Dependents(rd.id, edgeTracks)
	if err != nil {
		unread = append(unread, "the beads that track it did not read: "+err.Error())
	}
	rd.trackers, rd.trackersErr = trackers, err
	for _, t := range trackers {
		e.TrackedBy = append(e.TrackedBy, Ref{ID: t.ID, Title: t.Title(), Status: t.Status()})
	}
	var waiters []Waiter
	for _, typ := range []string{ledger.EdgeBlocks, edgeUntil} {
		recs, err := rd.pass.Dependents(rd.id, typ)
		if err != nil {
			unread = append(unread, fmt.Sprintf("the beads that wait on it by %s did not read: %v", typ, err))
			continue
		}
		for _, w := range recs {
			if !slices.ContainsFunc(waiters, func(x Waiter) bool { return x.ID == w.ID }) {
				waiters = append(waiters, Waiter{Ref: Ref{ID: w.ID, Title: w.Title(), Status: w.Status()}, Edge: typ})
			}
		}
	}
	slices.SortFunc(waiters, func(a, b Waiter) int {
		return cmp.Or(cmp.Compare(boolRank(a.Status == "closed"), boolRank(b.Status == "closed")), cmp.Compare(a.ID, b.ID))
	})
	e.Awaited = len(waiters)
	for _, w := range waiters {
		if w.Status != "closed" {
			e.AwaitedOpen++
		}
	}
	e.AwaitedBy = waiters[:min(len(waiters), AwaitedCap)]
	e.Unread = strings.Join(unread, "; ")
}

func boolRank(b bool) int {
	if b {
		return 1
	}
	return 0
}

// children reads the subject's direct children in every status, as bd's plain
// listing shows them. The event bd set-state files under a bead records a
// change, not work, so it is no child.
func (rd *reader) children() {
	recs, err := rd.pass.Find(ledger.Under(rd.id).WithClosed().Listed())
	if err != nil {
		rd.out.Children = &Children{Unread: "its children did not read: " + err.Error()}
		return
	}
	c := &Children{}
	for _, r := range recs {
		ps, err := r.Parents()
		if err != nil || !slices.Contains(ps, rd.id) || r.IssueType() == "event" {
			continue
		}
		c.Total++
		if r.Status() == "closed" {
			c.Closed++
			continue
		}
		c.OpenNamed = append(c.OpenNamed, Child{Ref: Ref{ID: r.ID, Title: r.Title(), Status: r.Status()}})
	}
	c.Open = len(c.OpenNamed)
	if c.Total > 0 {
		rd.out.Children = c
	}
}

// frontier reads what holds the subject, through waits, and where the subject
// and each open child stand, through standing, from the one listing. It is
// ready when waits answers that nothing holds the subject, a closed subject
// among them. Otherwise it is the subject's frontier as standing reads it. A
// read of what holds it that does not answer, or a held subject standing does
// not answer, is stuck, and says why, and a wait or a child with no answer is
// stuck on itself, unread. A wait or a child stuck on a bead whose standing did
// not read leaves its part unread, and the part names that bead and why.
func (rd *reader) frontier() {
	f := &rd.out.Frontier
	for _, e := range rd.own {
		if far, ok := rd.far[e.ID]; ok && e.Type == ledger.EdgeBlocks && far.Status() == "closed" {
			f.ClosedBlockers++
		}
	}
	asked := []string{rd.id}
	if rd.out.Children != nil {
		for _, c := range rd.out.Children.OpenNamed {
			asked = append(asked, c.ID)
		}
	}
	st, standsErr := standing.Read(asked, rd.ls)
	advance := func(id string) standing.Advance {
		if standsErr == nil {
			if a, ok := st.Advance(id); ok {
				return a
			}
		}
		return standing.Advance{On: id, Why: "unread"}
	}
	if c := rd.out.Children; c != nil {
		var unread []string
		if c.Unread != "" {
			unread = append(unread, c.Unread)
		}
		if standsErr != nil && len(c.OpenNamed) > 0 {
			unread = append(unread, "where its open children stand did not read: "+standsErr.Error())
		}
		for i := range c.OpenNamed {
			c.OpenNamed[i].Advance = advance(c.OpenNamed[i].ID)
			unread = failedRead(unread, st, c.OpenNamed[i].Advance)
			if c.OpenNamed[i].Advance.Advancing {
				c.Advancing++
			} else {
				c.Stuck++
			}
		}
		c.Unread = strings.Join(unread, "; ")
	}
	held, failed, err := rd.ls.Holds([]string{rd.id})
	h, ok := held[rd.id]
	switch {
	case err != nil:
		f.Holds, f.Unread = "unread", "what holds it did not read: "+err.Error()
	case failed[rd.id] != nil:
		f.Holds, f.Unread = "unread", "what holds it did not read: "+failed[rd.id].Error()
	case !ok:
		f.Holds, f.Unread = "unread", "what holds it gave no answer"
	default:
		f.Holds = string(h.Status)
	}
	if !ok {
		f.Verdict = string(standing.VerdictStuck)
		return
	}
	for _, fw := range h.Foreign {
		f.Foreign = append(f.Foreign, fw.ID)
	}
	var waited map[string]standing.Advance
	sf, framed := standing.Frontier{}, false
	if standsErr == nil {
		sf, framed = st.Frontier(rd.id)
	}
	if framed {
		waited = map[string]standing.Advance{}
		for _, w := range sf.Waits {
			waited[w.ID] = w.Advance
		}
	}
	var unreadWaits []string
	for _, w := range h.Waits {
		a, ok := waited[w.ID]
		if !ok {
			a = standing.Advance{On: w.ID, Why: "unread"}
		}
		unreadWaits = failedRead(unreadWaits, st, a)
		f.Open = append(f.Open, Wait{Ref: Ref{ID: w.ID, Title: w.Title, Status: cmp.Or(w.Status, "unknown")},
			Ancestor: w.Ancestor, Unjudged: w.Unjudged(), Advance: a})
	}
	switch {
	case h.Status == waits.Clear:
		f.Verdict = string(standing.VerdictReady)
	case standsErr != nil:
		f.Verdict, f.Unread = string(standing.VerdictStuck), "where it stands did not read: "+standsErr.Error()
	case !framed:
		why := cmp.Or(st.Unanswered(rd.id), "the read of where it stands gave no frontier")
		f.Verdict, f.Unread = string(standing.VerdictStuck), why
	default:
		f.Verdict, f.Unread = string(sf.Verdict), strings.Join(unreadWaits, "; ")
	}
}

// failedRead adds to unread a line naming the bead adv is stuck on and why,
// when adv stops there because standing could not read that bead, once for each
// bead. A wait the store cannot judge yet leaves adv stuck, unread, on a bead
// standing did read, and adds nothing. st is nil when standing did not read at
// all, which its caller reports as a whole.
func failedRead(unread []string, st *standing.Reading, adv standing.Advance) []string {
	if st == nil || adv.Advancing || adv.Why != string(standing.RuleUnread) {
		return unread
	}
	a, ok := st.Answer(adv.On)
	if !ok || a.Rule != standing.RuleUnread {
		return unread
	}
	line := "where " + adv.On + " stands did not read: " + a.Why
	if slices.Contains(unread, line) {
		return unread
	}
	return append(unread, line)
}

// full reads what a sitting opens on.
func (rd *reader) full() {
	fu := &Full{Description: rd.subj.Description(), Notes: rd.subj.Notes()}
	if rd.farErr != nil {
		fu.Unread = append(fu.Unread, "its gates did not read: "+rd.farErr.Error())
	}
	for _, e := range rd.own {
		g, ok := rd.far[e.ID]
		if e.Type != ledger.EdgeBlocks || !ok || g.IssueType() != "gate" || g.AwaitType() != "human" {
			continue
		}
		if slices.ContainsFunc(fu.Gates, func(o Outcome) bool { return o.ID == g.ID }) {
			continue
		}
		fu.Gates = append(fu.Gates, Outcome{Ref: Ref{ID: g.ID, Title: g.Title(), Status: g.Status()}, Answer: g.CloseReason()})
	}
	if rd.trackersErr != nil {
		fu.Unread = append(fu.Unread, "the conversations about it did not read: "+rd.trackersErr.Error())
	}
	for _, t := range rd.trackers {
		if t.IssueType() == "convoy" {
			continue
		}
		fu.Conversations = append(fu.Conversations,
			Outcome{Ref: Ref{ID: t.ID, Title: t.Title(), Status: t.Status()}, Answer: t.CloseReason()})
	}
	if a := rd.out.Subject.Anchor; a != nil && record.OnRecord(a.MergeResult) {
		ps, err := rd.prStanding()
		if err != nil {
			fu.Unread = append(fu.Unread, "where its pull request stands did not read: "+err.Error())
		}
		fu.PR = ps
	}
	rd.out.Full = fu
}

// prStanding is where the subject's open PR stands, as gctk pr status derives
// it: the evaluator's answer over the listing's pass, rendered beside the facts
// prstatus reads.
func (rd *reader) prStanding() (*PRStanding, error) {
	facts, err := prstatus.Read([]string{rd.id}, rd.ls)
	if err != nil {
		return nil, err
	}
	f, ok := facts[rd.id]
	if !ok {
		return nil, errors.New("prstatus read gave no facts for it")
	}
	answers, failed := rd.ls.PRAnswers([]string{rd.id})
	if err := failed[rd.id]; err != nil {
		return nil, err
	}
	a, ok := answers[rd.id]
	if !ok {
		return nil, errors.New("the evaluator gave no answer for it")
	}
	ps := &PRStanding{Status: string(prstatus.Render(a, f))}
	for _, c := range a.Conditions {
		ps.Conditions = append(ps.Conditions, conditionLine(c))
	}
	return ps, nil
}

func conditionLine(c pr.Condition) string { return fmt.Sprintf("%s: %s", c.Kind, c.Detail) }
