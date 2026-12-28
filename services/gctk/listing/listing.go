// Package listing reads a bead store once for a reader that asks several
// domains about the same beads, the helm board and the landing order's label
// writes among them, and answers that reader from the one read. A Listing is a
// ledger pass (docs/gctk-architecture.md, "The ledger"): it lists every live
// bead in the store, reads each bead beyond them at most once, and every
// question asked of it answers from those rows. It gives each bead as a Bead,
// whose keys it decodes through its declarations, so the reader spells no key
// and parses no value. It answers what holds a bead through waits, and it is
// prstatus's Store and queue's, so a pull request's facts, what a person owes
// and the order work lands in come from the same rows the reader lays out. It
// asks the pr domain's evaluator about a PR on Gas Town's pending record over
// those rows too, with the read the one-PR update saved on the PR's bead
// ([Listing.PRAnswers]), and derives the labels each open PR shows from both
// ([Listing.PRLabels]). It asks the recommendation domain what Accept does with
// each live bead's recommendation over the same rows ([Listing.Offers]).
//
// The package sits outside internal/ so the helm board, which lies outside
// services/gctk, can import it, while the ledger stays internal.
package listing

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/prstatus"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/record"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing/person"
	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
)

// Bead is one bead as a listing read it: its row's own fields, its own edges,
// the keys a reader takes from it, and the domains' answers that are the
// bead's own.
type Bead struct {
	ID          string
	Title       string
	Description string
	// Status is lower-cased. IssueType is as the row writes it.
	Status    string
	IssueType string
	Assignee  string
	AwaitType string
	Priority  int
	Labels    []string
	CreatedAt string
	ClosedAt  string
	// EphemeralPlane is true for a bead the store keeps in its ephemeral
	// plane, a wisp or a row stored with no history, such as a patrol's
	// molecule or an order run's tracking bead, and Template for a template
	// molecule. bd's listing leaves both out unless asked.
	EphemeralPlane bool
	Template       bool
	// Edges is each of its own edges, in the row's order.
	Edges []Edge
	// Anchor is the merge anchor it is a child of, empty on a bead that is no
	// anchor's child.
	Anchor string
	// RoutedTo is the pool or agent it is routed to.
	RoutedTo string
	// WorkOutcome is how its work ended, as the bead reports it.
	WorkOutcome string
	// MergeResult is its lifecycle state as a merge anchor, empty on a bead
	// that is none.
	MergeResult string
	// PRNumber and PRURL name its open pull request.
	PRNumber string
	PRURL    string
	// Epic is its contract and latest ruling, empty on a bead that records
	// none.
	Epic Epic
	// Handback is the latest hand-back a conversation's sitting recorded on
	// it, and HandbackAt when, each empty on a bead that records none.
	Handback   string
	HandbackAt string
	// Run is true for one of a run's own beads, its root or a step poured under
	// it ([waits.IsRootOrStep]).
	Run bool
}

// Edge is one of a bead's own edges: the far bead and the edge's type.
type Edge struct {
	ID   string
	Type string
}

// Epic is an epic's contract and its latest ruling, each as its key holds it.
type Epic struct {
	Handle           string
	Hypothesis       string
	Boundaries       string
	ClosureCondition string
	Indicators       string
	Ruling           string
	RulingReason     string
	RulingAt         string
}

// Listing is one pass's read of a store.
type Listing struct {
	pass *ledger.Ledger
	prs  prstatus.Store
	live []*ledger.Record
	// beads is each bead decoded, by id, and closed each parent's closed beads
	// as readClosedUnder kept them, which the store answers only by a read of
	// its own.
	mu     sync.Mutex
	beads  map[string]Bead
	closed map[string][]Bead
}

// Read lists the store at db, a store's .beads directory, once: every live
// bead it holds. With db empty it reads the store gc routes a read of the
// first of ids to, as [ledger.Open] does, and the store gc resolves when ids
// names none. A read that fails returns its error and no listing. Every read of
// the store the listing makes, then and for each question asked of it later,
// ends when ctx does, and the processes it started end with it.
func Read(ctx context.Context, db string, ids ...string) (*Listing, error) {
	l, err := ledger.OpenContext(ctx, db, ids...)
	if err != nil {
		return nil, err
	}
	return read(l)
}

// Over lists the store l reads through once, as Read does. A caller that
// holds a pass over the store hands it over, such as a run of the landing
// order, and the listing answers from the rows that pass kept.
func Over(l *ledger.Ledger) (*Listing, error) { return read(l) }

// read lists every live bead through a pass over l.
func read(l *ledger.Ledger) (*Listing, error) {
	ls := &Listing{pass: l.Pass(), beads: map[string]Bead{}, closed: map[string][]Bead{}}
	ls.prs = prstatus.Over(ls.pass)
	live, err := ls.pass.Find(ledger.Every())
	if err != nil {
		return nil, err
	}
	ls.live = live
	for _, r := range live {
		if _, err := ls.bead(r); err != nil {
			return nil, err
		}
	}
	return ls, nil
}

// Live is every live bead the listing read, in the order the store listed
// them.
func (ls *Listing) Live() []Bead {
	out := make([]Bead, 0, len(ls.live))
	for _, r := range ls.live {
		b, _ := ls.bead(r) // read decoded every live bead
		out = append(out, b)
	}
	return out
}

// bead is r decoded, once.
func (ls *Listing) bead(r *ledger.Record) (Bead, error) {
	ls.mu.Lock()
	b, ok := ls.beads[r.ID]
	ls.mu.Unlock()
	if ok {
		return b, nil
	}
	b, err := beadOf(r)
	if err != nil {
		return Bead{}, err
	}
	ls.mu.Lock()
	ls.beads[r.ID] = b
	ls.mu.Unlock()
	return b, nil
}

func beadOf(r *ledger.Record) (Bead, error) {
	edges, err := r.Edges()
	if err != nil {
		return Bead{}, &ledger.ReadError{ID: r.ID, Reason: "its edges did not decode: " + err.Error()}
	}
	b := Bead{ID: r.ID, Title: r.Title(), Description: r.Description(), Status: r.Status(), IssueType: r.IssueType(),
		Assignee: r.Assignee(), AwaitType: r.AwaitType(), Priority: r.Priority(), Labels: r.Labels(),
		CreatedAt: r.CreatedAt(), ClosedAt: r.ClosedAt(), EphemeralPlane: r.EphemeralPlane(), Template: r.Template(),
		Anchor: text(anchorKey, r), RoutedTo: text(routedToKey, r), WorkOutcome: text(workOutcomeKey, r),
		MergeResult: text(record.Result, r), PRNumber: text(record.PRNumber, r), PRURL: text(record.PRURL, r),
		Epic: Epic{
			Handle: text(epicHandleKey, r), Hypothesis: text(epicHypothesisKey, r), Boundaries: text(epicBoundariesKey, r),
			ClosureCondition: text(epicClosureKey, r), Indicators: text(epicIndicatorsKey, r), Ruling: text(epicRulingKey, r),
			RulingReason: text(epicRulingReasonKey, r), RulingAt: text(epicRulingAtKey, r),
		},
		Handback: text(handbackKey, r), HandbackAt: text(handbackAtKey, r),
		Run: waits.IsRootOrStep(r)}
	for _, e := range edges {
		b.Edges = append(b.Edges, Edge{ID: e.ID, Type: e.Type})
	}
	return b, nil
}

// text is a String key's value on r as the row holds it, empty when r does not
// carry it. A String key's stored text always decodes.
func text(k interface {
	Get(*ledger.Record) (string, bool, error)
}, r *ledger.Record) string {
	v, _, _ := k.Get(r)
	return v
}

// closedReadLimit bounds how many reads of closed beads' rows run at once.
const closedReadLimit = 6

// ClosedUnder reads the closed beads under each parent named, in the order of
// the parents' ids, and under each parent in the order of their own ids. A
// bead counts under a parent by its own parent-child edge and its own closed
// status, as its row reads them. It asks the store which closed beads have an
// edge onto each parent it has not read before, then reads the rows of the
// ones the listing does not hold, ledger.IDBatch ids to a read and at most
// closedReadLimit reads at once. A parent it has read before answers from that
// read, one with no closed bead under it among them. A read that fails fails
// the whole read.
func (ls *Listing) ClosedUnder(parents []string) ([]Bead, error) {
	parents = slices.Compact(slices.Sorted(slices.Values(parents)))
	ls.mu.Lock()
	var unread []string
	for _, p := range parents {
		if _, ok := ls.closed[p]; !ok {
			unread = append(unread, p)
		}
	}
	ls.mu.Unlock()
	if len(unread) > 0 {
		if err := ls.readClosedUnder(unread); err != nil {
			return nil, err
		}
	}
	ls.mu.Lock()
	defer ls.mu.Unlock()
	var out []Bead
	for _, p := range parents {
		out = append(out, ls.closed[p]...)
	}
	return out, nil
}

// readClosedUnder reads the closed beads under each parent named and keeps
// them by parent. The store's answer and the rows are two reads, so a bead the
// answer names can have reopened, lost its edge or gone by the time its row is
// read, and its row decides.
func (ls *Listing) readClosedUnder(parents []string) error {
	children, err := ls.pass.ClosedChildIDs(parents...)
	if err != nil {
		return fmt.Errorf("list the closed beads under %s: %w", strings.Join(parents, ", "), err)
	}
	var ids []string
	for _, kids := range children {
		ids = append(ids, kids...)
	}
	rows, err := ls.rowsOf(slices.Compact(slices.Sorted(slices.Values(ids))))
	if err != nil {
		return fmt.Errorf("read the closed beads under %s: %w", strings.Join(parents, ", "), err)
	}
	kept := make(map[string][]Bead, len(parents))
	for _, p := range parents {
		out := []Bead{}
		for _, id := range children[p] {
			if b, ok := rows[id]; ok && b.Status == "closed" && slices.Contains(edgesOf(b, ledger.EdgeParentChild), p) {
				out = append(out, b)
			}
		}
		kept[p] = out
	}
	ls.mu.Lock()
	defer ls.mu.Unlock()
	for p, out := range kept {
		ls.closed[p] = out
	}
	return nil
}

// rowsOf is each bead named the store holds, closed or live, decoded. A bead
// the listing has decoded answers from that, and the rest are read through the
// pass, ledger.IDBatch ids to a read and at most closedReadLimit reads at once.
func (ls *Listing) rowsOf(ids []string) (map[string]Bead, error) {
	out := make(map[string]Bead, len(ids))
	var unread []string
	ls.mu.Lock()
	for _, id := range ids {
		if b, ok := ls.beads[id]; ok {
			out[id] = b
		} else {
			unread = append(unread, id)
		}
	}
	ls.mu.Unlock()
	batches := slices.Collect(slices.Chunk(unread, ledger.IDBatch))
	read := make([]map[string]*ledger.Record, len(batches))
	errs := make([]error, len(batches))
	sem := make(chan struct{}, closedReadLimit)
	var wg sync.WaitGroup
	for i, batch := range batches {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			read[i], errs[i] = ls.byID(batch)
		}()
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	for _, recs := range read {
		for id, r := range recs {
			b, err := ls.bead(r)
			if err != nil {
				return nil, err
			}
			out[id] = b
		}
	}
	return out, nil
}

// edgesOf is the far bead of each of b's edges of type typ.
func edgesOf(b Bead, typ string) []string {
	var out []string
	for _, e := range b.Edges {
		if e.Type == typ {
			out = append(out, e.ID)
		}
	}
	return out
}

// HandedBack reads every bead in the store that records a hand-back, closed or
// live: the conversations whose sittings posted one, a sitting that ended at
// its hand-off among them, since its conversation has closed. It is one read of
// the store, and a read that fails returns its error.
func (ls *Listing) HandedBack() ([]Bead, error) {
	recs, err := ls.pass.Find(ledger.Carrying(handbackKey).WithClosed())
	if err != nil {
		return nil, fmt.Errorf("list the beads that record a hand-back: %w", err)
	}
	out := make([]Bead, 0, len(recs))
	for _, r := range recs {
		b, err := ls.bead(r)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, nil
}

// Holds answers what holds each bead named, through waits, from the listing's
// rows: the answer for each bead it could answer, and the error for each it
// could not. A read that fails returns its error. It implements queue.Store.
func (ls *Listing) Holds(ids []string) (map[string]waits.Holds, map[string]error, error) {
	snap, err := waits.Read(ls.pass, ids...)
	if err != nil {
		return nil, nil, err
	}
	holds, failed := map[string]waits.Holds{}, map[string]error{}
	for _, id := range ids {
		h, err := snap.Holds(id)
		if err != nil {
			failed[id] = err
			continue
		}
		holds[id] = h
	}
	return holds, failed, nil
}

var _ prstatus.Store = (*Listing)(nil)

// Beads, Anchored and Blockers implement prstatus.Store through the one Store
// over the ledger, over the listing's pass ([prstatus.Over]), so the listing
// answers what `gctk pr status` reads, from the rows it lists.
func (ls *Listing) Beads(ids []string) (map[string]*prstatus.Row, error) { return ls.prs.Beads(ids) }

func (ls *Listing) Anchored(ids []string, statuses []string) (map[string][]*prstatus.Row, error) {
	return ls.prs.Anchored(ids, statuses)
}

func (ls *Listing) Blockers(ids []string) (map[string][]person.Blocker, error) {
	return ls.prs.Blockers(ids)
}

// byID is each bead named the store holds, closed or live, as the pass read it.
func (ls *Listing) byID(ids []string) (map[string]*ledger.Record, error) {
	recs, err := ls.pass.Find(ledger.ByID(ids...).WithClosed())
	if err != nil {
		return nil, err
	}
	out := make(map[string]*ledger.Record, len(recs))
	for _, r := range recs {
		out[r.ID] = r
	}
	return out, nil
}
