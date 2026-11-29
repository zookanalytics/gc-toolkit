package refinery

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/conversation"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/record"
	"github.com/zookanalytics/gc-toolkit/services/gctk/review"
	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
)

// The refinery's search, `gctk refinery next`, is the work query a refinery
// session claims its one item through (`gc hook --claim`, with the query set as
// the agent's work_query). Gas City starts a refinery session for work assigned
// to it that is ready, or in progress, so every item the search leaves stops
// being that demand, or a session would start, find nothing and stop, and the
// next would start for the same item.
//
// It reads the beads assigned to the refinery, open or in progress, that bd's
// listing shows, and takes one. A patrol wisp assigned to the refinery, which
// bd's listing hides, is one the refinery kept before it took one item per
// session; Gas City counts it as demand, so the search closes it ([patrolTitle]).
//
//   - A bead in progress is a claim a session left, which the hook adopts, so it
//     is taken first, unless something holds it or another bead works its
//     branch, as below. One it leaves goes back to open, so the wait, and not
//     the claim, decides when it is taken. Of several it can take, the ones it
//     does not take go back to open too, still the refinery's, since a drain
//     releases to nobody a claim its session did not start.
//   - A bead something holds waits until its waits land (waits.Holds). A
//     conversation or an ask on the bead's PR holds its merge and nothing else,
//     so a bead they hold is taken as if they were not there.
//   - A bead with no branch is taken as it is: an effort's hand-off to bring its
//     branch current, or anything else assigned to the refinery, whose session
//     reads it and acts or hands it back.
//   - One writer per branch: a bead is left while another open bead works on
//     its branch, and is made to wait on that bead, so it is no demand until
//     that bead closes. The beads that are no writer are the bead itself, the
//     anchor it names, its PR's asks, the beads that wait here too, and a bead
//     that waits on it, itself or through a bead it waits on, and that nobody
//     writes now ([Search.writing]). A writer that waits on the bead, by either
//     way, cannot be waited on, since bd refuses the edge as a cycle, so the
//     bead waits on the live runs that work the writer instead, whose ends end
//     its writing. A bead that gets no wait on its writers is deferred
//     ([deferFor]): a writer only a session's claim works, with no run, leaves
//     no bead to wait on, and bd can refuse an edge for its own reasons. The
//     deferred bead is no demand until bd wakes it, when the session it starts
//     looks again.
//
// Among the beads it can take, the order is: in progress, then a rework child
// handed back before its anchor, then the highest priority, then the oldest.

// patrolTitle is the title of the patrol wisp a refinery kept assigned to
// itself before it took one item per session. Gas City counts an open molecule
// root assigned to a session as its demand, so a wisp left from then would
// start sessions that take nothing, and the search closes it. Nothing pours one
// now, so the clause goes once no store holds one open.
const patrolTitle = "mol-refinery-patrol"

// deferFor is how long the search defers a bead it leaves for its branch's
// writers when no wait on them lands. bd leaves a deferred bead out of its
// ready set, which Gas City reads for demand, and returns it to open on its
// first ready read after the date.
const deferFor = "+1h"

// anchorKey and taskKindKey are the keys a rework child carries: the bead
// that owns the PR it reworks, and its kind.
var (
	anchorKey = ledger.ReadOnly("anchor_bead", ledger.String,
		"The refinery's search takes a rework child before the anchor it names, and the anchor is no writer of "+
			"the child's branch.")
	taskKindKey = ledger.ReadOnly("task_kind", ledger.String,
		"The refinery's search takes a rework child, task_kind rework, before its anchor.")
)

// Item is the row the search prints for the item it takes, as `gc hook
// --claim` reads a work query's row. It carries no blocked_by, since the search
// takes a bead past a conversation or an ask that holds only its PR's merge.
type Item struct {
	ID        string            `json:"id"`
	Title     string            `json:"title"`
	Status    string            `json:"status"`
	Assignee  string            `json:"assignee"`
	IssueType string            `json:"issue_type"`
	Priority  int               `json:"priority"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// Left is a bead the search left: why, and what it wrote so the bead is no
// demand for a session while it waits, "" when it wrote nothing.
type Left struct {
	ID    string
	Why   string
	Wrote string
}

// Answer is one search: the item taken, nil when there is none, each bead it
// left, and each write it meant to make and could not. A wait on a writer that
// did not land leaves its bead deferred, and any other write that did not land
// leaves its bead demand for the next session.
type Answer struct {
	Take     *Item
	Left     []Left
	Failures []string
}

// Search is the refinery's search over the store a refinery session works in.
// Refinery is the assignee a hand-off to the refinery writes ($GC_AGENT). Self
// is every name the searching session goes by. Sessions reads the session
// list, which the search asks only for a bead that waits on the one it would
// take and is in progress under another name.
type Search struct {
	Ledger   *ledger.Ledger
	Refinery string
	Self     []string
	Sessions func() ([]gascity.Session, error)
}

// candidate is a bead the search weighs: its record, what holds it, and the
// branch its work is on.
type candidate struct {
	r      *ledger.Record
	holds  waits.Holds
	branch string
	asks   []string
	rank   int
}

// Next reads the store once for the refinery's beads and returns the one item
// to take. A read that fails returns its error and takes nothing.
func (s *Search) Next() (Answer, error) {
	if strings.TrimSpace(s.Refinery) == "" {
		return Answer{}, errors.New("the refinery's identity is empty, and an empty assignee is no filter")
	}
	l := s.Ledger
	all, err := l.Find(ledger.Assigned(s.Refinery).InStatus("open", "in_progress"))
	if err != nil {
		return Answer{}, fmt.Errorf("the beads assigned to %s did not list: %w", s.Refinery, err)
	}
	var ans Answer
	var rows []*ledger.Record
	for _, r := range all {
		if st := r.Status(); r.Assignee() != s.Refinery || (st != "open" && st != "in_progress") {
			continue
		}
		switch {
		case r.ListedByDefault():
			rows = append(rows, r)
		case r.IssueType() == "molecule" && r.Title() == patrolTitle:
			s.closeWisp(r, &ans)
		}
	}
	if len(rows) == 0 {
		return ans, nil
	}
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	snap, err := waits.Read(l, ids...)
	if err != nil {
		return Answer{}, fmt.Errorf("what holds the beads assigned to %s did not read: %w", s.Refinery, err)
	}
	cands := make([]*candidate, len(rows))
	onBranch := map[string][]*ledger.Record{}
	for i, r := range rows {
		h, err := snap.Holds(r.ID)
		if err != nil {
			return Answer{}, fmt.Errorf("what holds %s did not read: %w", r.ID, err)
		}
		branch, _, err := record.Branch.Get(r)
		if err != nil {
			return Answer{}, err
		}
		c := &candidate{r: r, holds: h, branch: branch}
		if branch != "" {
			if _, read := onBranch[branch]; !read {
				on, err := l.Find(record.OnBranch(branch))
				if err != nil {
					return Answer{}, fmt.Errorf("the open beads on %s did not list: %w", branch, err)
				}
				onBranch[branch] = on
			}
			for _, o := range onBranch[branch] {
				if o.ID != r.ID && review.IsAsk(o, branch) {
					c.asks = append(c.asks, o.ID)
				}
			}
		}
		cands[i] = c
	}
	convs, err := s.conversations(cands)
	if err != nil {
		return Answer{}, err
	}

	var clear []*candidate
	for _, c := range cands {
		other := c.otherWaits(convs)
		if c.holds.Status == waits.Clear || (len(c.holds.Waits) > 0 && len(other) == 0) {
			clear = append(clear, c)
			continue
		}
		left := Left{ID: c.r.ID, Why: "something holds it (" + waitsText(c.holds, other) + ")"}
		if s.reopen(c.r, &ans) {
			left.Wrote = "back to open, so what holds it decides when it is taken"
		}
		ans.Left = append(ans.Left, left)
	}

	waiting := make(map[string]bool, len(rows))
	for _, r := range rows {
		waiting[r.ID] = true
	}
	var takeable []*candidate
	for _, c := range clear {
		writers, err := s.writers(c, onBranch[c.branch], waiting)
		if err != nil {
			return Answer{}, err
		}
		if len(writers) == 0 {
			kind, _, err := taskKindKey.Get(c.r)
			if err != nil {
				return Answer{}, err
			}
			anchor, _, err := anchorKey.Get(c.r)
			if err != nil {
				return Answer{}, err
			}
			switch {
			case c.r.Status() == "in_progress":
				c.rank = 0
			case kind == "rework" && anchor != "":
				c.rank = 1
			default:
				c.rank = 2
			}
			takeable = append(takeable, c)
			continue
		}
		ids := make([]string, len(writers))
		for i, w := range writers {
			ids[i] = w.id
		}
		left := Left{ID: c.r.ID, Why: strings.Join(ids, ", ") + " works its branch"}
		var landed []string
		for _, w := range writers {
			for _, on := range w.waitOn {
				if err := l.AddBlocker(c.r.ID, on); err != nil {
					ans.Failures = append(ans.Failures, fmt.Sprintf("%s does not wait on %s, for %s, which works its branch: %v", c.r.ID, on, w.id, err))
					continue
				}
				landed = append(landed, on)
			}
		}
		if len(landed) == 0 {
			if s.deferBead(c.r, &ans) {
				left.Wrote = "deferred " + deferFor + ", when the session it starts looks again"
			}
			ans.Left = append(ans.Left, left)
			continue
		}
		left.Wrote = "waits on " + strings.Join(landed, ", ")
		if s.reopen(c.r, &ans) {
			left.Wrote += ", and back to open"
		}
		ans.Left = append(ans.Left, left)
	}
	if len(takeable) == 0 {
		return ans, nil
	}
	slices.SortStableFunc(takeable, func(a, b *candidate) int {
		return cmp.Or(cmp.Compare(a.rank, b.rank), cmp.Compare(a.r.Priority(), b.r.Priority()),
			cmp.Compare(a.r.CreatedAt(), b.r.CreatedAt()), cmp.Compare(a.r.ID, b.r.ID))
	})
	ans.Take = item(takeable[0].r)
	for _, c := range takeable[1:] {
		if s.reopen(c.r, &ans) {
			ans.Left = append(ans.Left, Left{ID: c.r.ID, Why: "the search takes one item, and " + takeable[0].r.ID + " comes first",
				Wrote: "back to open, so the next session takes it"})
		}
	}
	return ans, nil
}

// deferBead defers r for deferFor, guarded on the status and assignee the
// search read, and reports whether it wrote. A write that fails is recorded on
// ans, and r stays demand for the next session.
func (s *Search) deferBead(r *ledger.Record, ans *Answer) bool {
	w := s.Ledger.Write(r.ID)
	w.Defer(deferFor)
	w.Guard(r.Status(), s.Refinery)
	if err := s.Ledger.Commit(w); err != nil {
		ans.Failures = append(ans.Failures, fmt.Sprintf("%s, which waits on none of the beads that work its branch, "+
			"was not deferred, so it stays demand: %v", r.ID, err))
		return false
	}
	return true
}

// closeWisp closes r, a patrol wisp assigned to the refinery, guarded on the
// status and assignee the search read, and records it on ans as left. A close
// that fails is recorded on ans, and the wisp stays demand for the next session.
func (s *Search) closeWisp(r *ledger.Record, ans *Answer) {
	left := Left{ID: r.ID, Why: "a patrol wisp, which the refinery keeps no more"}
	w := s.Ledger.Write(r.ID)
	w.Status("closed")
	w.Guard(r.Status(), s.Refinery)
	if err := s.Ledger.Commit(w); err != nil {
		ans.Failures = append(ans.Failures, fmt.Sprintf("%s, a patrol wisp, did not close: %v", r.ID, err))
	} else {
		left.Wrote = "closed"
	}
	ans.Left = append(ans.Left, left)
}

// reopen puts r back to open when it is a claim a session left in progress,
// guarded on that claim, and reports whether it wrote. Gas City counts work in
// progress under a session as its demand whatever waits on it, so a claim the
// search leaves stays demand until it is open. A write that fails is recorded
// on ans.
func (s *Search) reopen(r *ledger.Record, ans *Answer) bool {
	if r.Status() != "in_progress" {
		return false
	}
	w := s.Ledger.Write(r.ID)
	w.Status("open")
	w.Guard("in_progress", s.Refinery)
	if err := s.Ledger.Commit(w); err != nil {
		ans.Failures = append(ans.Failures, fmt.Sprintf("%s, left in progress, did not go back to open: %v", r.ID, err))
		return false
	}
	return true
}

// conversations reads the beads that hold the candidates and returns the ids
// of the conversations among them: a conversation holds its PR's merge and
// nothing else.
func (s *Search) conversations(cands []*candidate) (map[string]bool, error) {
	var waited []string
	for _, c := range cands {
		if c.holds.Status == waits.Clear {
			continue
		}
		for _, w := range c.holds.Waits {
			if w.ID != "" && !slices.Contains(waited, w.ID) {
				waited = append(waited, w.ID)
			}
		}
	}
	convs := map[string]bool{}
	if len(waited) == 0 {
		return convs, nil
	}
	rows, err := s.Ledger.Find(ledger.ByID(waited...).WithClosed())
	if err != nil {
		return nil, fmt.Errorf("the beads that hold the beads did not list: %w", err)
	}
	for _, r := range rows {
		if !conversation.IsCandidate(r.IssueType(), r.Assignee(), r.ID) {
			continue
		}
		edges, err := r.Edges()
		if err != nil {
			return nil, err
		}
		own := make([]conversation.Edge, 0, len(edges))
		for _, e := range edges {
			own = append(own, conversation.Edge{Type: e.Type, DependsOnID: e.ID})
		}
		if _, _, ok := conversation.Shape(own); ok {
			convs[r.ID] = true
		}
	}
	return convs, nil
}

// otherWaits is each wait behind c's status that is neither a conversation nor
// an ask on c's PR.
func (c *candidate) otherWaits(convs map[string]bool) []string {
	var out []string
	for _, w := range c.holds.Waits {
		if !convs[w.ID] && !slices.Contains(c.asks, w.ID) {
			out = append(out, w.ID)
		}
	}
	return out
}

// writer is another open bead that works a bead's branch, and the beads the
// bead waits on for it: the writer itself, or, for a writer that waits on the
// bead, itself or through a bead it waits on, the roots of the live runs that
// work it, none when only a session's claim writes it.
type writer struct {
	id     string
	waitOn []string
}

// writers is each other open bead on c's branch that works it: all but c, the
// anchor c names, c's asks and the beads that wait here too, and but a bead
// that waits on c, itself or through a bead it waits on, and that nobody writes
// now.
func (s *Search) writers(c *candidate, on []*ledger.Record, waiting map[string]bool) ([]writer, error) {
	if c.branch == "" {
		return nil, nil
	}
	anchor, _, err := anchorKey.Get(c.r)
	if err != nil {
		return nil, err
	}
	var out []writer
	for _, o := range on {
		if o.ID == c.r.ID || o.ID == anchor || waiting[o.ID] || slices.Contains(c.asks, o.ID) ||
			slices.ContainsFunc(out, func(w writer) bool { return w.id == o.ID }) {
			continue
		}
		branch, _, err := record.Branch.Get(o)
		if err != nil {
			return nil, err
		}
		if branch != c.branch {
			continue
		}
		waitsOn, err := s.waitsOn(o.ID, c.r.ID)
		if err != nil {
			return nil, err
		}
		if !waitsOn {
			out = append(out, writer{id: o.ID, waitOn: []string{o.ID}})
			continue
		}
		roots, writing, err := s.writing(o)
		if err != nil {
			return nil, err
		}
		if writing {
			out = append(out, writer{id: o.ID, waitOn: roots})
		}
	}
	return out, nil
}

// waitsOn reports whether what holds id leads to bead: it names bead, or it
// names a bead whose own holds lead there, read one level at a time. A bead
// the store does not hold holds nothing, so a chain ends there.
func (s *Search) waitsOn(id, bead string) (bool, error) {
	seen := map[string]bool{id: true}
	for level := []string{id}; len(level) > 0; {
		snap, err := waits.Read(s.Ledger, level...)
		if err != nil {
			return false, fmt.Errorf("what holds %s did not read: %w", id, err)
		}
		var next []string
		for _, at := range level {
			h, err := snap.Holds(at)
			if waits.NotHeld(err) {
				continue
			}
			if err != nil {
				return false, fmt.Errorf("what holds %s did not read: %w", at, err)
			}
			for _, w := range h.Waits {
				if w.ID == bead {
					return true, nil
				}
				if !seen[w.ID] {
					seen[w.ID] = true
					next = append(next, w.ID)
				}
			}
		}
		level = next
	}
	return false, nil
}

// writing reports whether someone writes r's branch now, with the roots of the
// live runs that work r: a live run works r, or a listed session other than
// this one holds its in_progress claim, which is the test work-setup.sh waits
// behind a sibling by (work_writing, work-lib.sh). A bead open under a live
// name is handed off, not written, and a session list that cannot be read
// proves nobody gone.
func (s *Search) writing(r *ledger.Record) ([]string, bool, error) {
	up, err := s.Ledger.Dependents(r.ID, "tracks")
	if err != nil {
		return nil, false, fmt.Errorf("the runs that work %s did not read: %w", r.ID, err)
	}
	runs, err := waits.LiveRunsOf(s.Ledger, r.ID, up)
	if err != nil {
		return nil, false, fmt.Errorf("the runs that work %s did not read: %w", r.ID, err)
	}
	if len(runs) > 0 {
		roots := make([]string, len(runs))
		for i, run := range runs {
			roots[i] = run.Root
		}
		return roots, true, nil
	}
	owner := r.Assignee()
	if r.Status() != "in_progress" || owner == "" || slices.Contains(s.Self, owner) {
		return nil, false, nil
	}
	if s.Sessions == nil {
		return nil, true, nil
	}
	sessions, err := s.Sessions()
	if err != nil {
		return nil, true, nil
	}
	return nil, slices.ContainsFunc(sessions, func(se gascity.Session) bool {
		return se.Alias == owner || strings.HasSuffix(se.Alias, owner) || se.SessionName == owner || se.ID == owner
	}), nil
}

// waitsText names what holds a bead: the waits that are no conversation and no
// ask, else its status.
func waitsText(h waits.Holds, other []string) string {
	if len(other) > 0 {
		return strings.Join(other, ", ")
	}
	return string(h.Status)
}

// item is r as the search prints it.
func item(r *ledger.Record) *Item {
	return &Item{ID: r.ID, Title: r.Title(), Status: r.Status(), Assignee: r.Assignee(), IssueType: r.IssueType(),
		Priority: r.Priority(), Metadata: r.Rendered()}
}
