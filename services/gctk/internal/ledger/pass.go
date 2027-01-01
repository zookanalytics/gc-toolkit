package ledger

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
)

// Pass returns a ledger that reads the store once: every read of a bead
// through it answers with the row it kept the first time it read that bead,
// whatever selects the bead. Once it has read every live bead (Every), it
// answers a selection of live beads, and the live beads with an edge onto a
// bead (LiveDependents), from the rows it holds without reading the store, and
// it answers a selection it has read from the store before from
// those rows too, so every question asked through it in one pass answers from
// one read, two domains that ask one selection among them. It reads the
// store's blocked set once, and the dependents of the same many beads once. It
// takes no write, because a write would leave its rows stale.
//
// What the rows it holds cannot answer it reads first: a bead named that it
// has not read, a selection it has not read before, unless it holds every live
// bead and the selection reaches no closed one, and the beads the store lists
// under a parent, which only the store answers. Reads run without holding the
// pass, so two at once can read one bead, and the row kept first answers both.
func (l *Ledger) Pass() *Ledger {
	return &Ledger{store: &pass{store: l.store, rows: map[string]*gcbd.Bead{}, absent: map[string]bool{},
		dependents: map[string][]gcbd.Bead{}}}
}

// pass is the store a Pass reads through.
type pass struct {
	store gcbd.Store

	mu sync.Mutex
	// rows is every row the pass kept, by id, and order their ids in the order
	// it kept them.
	rows  map[string]*gcbd.Bead
	order []string
	// absent is the ids a read of closed and live beads found the store does
	// not hold.
	absent map[string]bool
	// listed is true once the pass holds every live bead's row.
	listed bool
	// read is each selection that names no bead and no parent the pass has read
	// from the store, whose rows it keeps.
	read    []gcbd.Query
	blocked *gcbd.BlockedSet
	// dependents is each dependents read of many beads the pass has made, by
	// its type and ids.
	dependents map[string][]gcbd.Bead
}

var _ gcbd.Store = (*pass)(nil)

// errPassWrite refuses a write through a pass.
var errPassWrite = errors.New("ledger: a pass reads the store and takes no write")

func (p *pass) Rows(ids []string) ([]gcbd.Bead, error) {
	return nil, &gcbd.ReadError{Reason: "a pass answers from the rows it read, and reads no row afresh"}
}

func (p *pass) Update(id string, args ...string) (string, error) { return "", errPassWrite }

func (p *pass) Comment(id, text string) (string, error) { return "", errPassWrite }

func (p *pass) AddEdge(id, target, typ string) (string, error) { return "", errPassWrite }

func (p *pass) Unrelate(id, other string) (string, error) { return "", errPassWrite }

func (p *pass) SetConfig(key, value string) (string, error) { return "", errPassWrite }

func (p *pass) Ship(capability string) (string, error) { return "", errPassWrite }

func (p *pass) ResolveGate(id, reason string) (string, error) { return "", errPassWrite }

func (p *pass) Reopen(id, reason string) (string, error) { return "", errPassWrite }

func (p *pass) Create(title string, args ...string) (string, error) { return "", errPassWrite }

func (p *pass) CreateGate(typ, awaitID, blocks, title string) (string, error) {
	return "", errPassWrite
}

// Ready reads the store's ready set afresh each time it is asked: readiness is
// the store's answer at the moment it is read, and no row the pass keeps
// answers it.
func (p *pass) Ready(q gcbd.ReadyQuery) ([]gcbd.Bead, error) { return p.store.Ready(q) }

// ReadyIDs reads the store's ready set afresh each time it is asked, as Ready
// does.
func (p *pass) ReadyIDs() ([]string, error) { return p.store.ReadyIDs() }

// Dependents reads the store afresh each time it is asked: its rows carry no
// edges, so the pass keeps none of them in place of a listing's row.
func (p *pass) Dependents(id, typ string) ([]gcbd.Bead, error) { return p.store.Dependents(id, typ) }

// DependentsOfEach reads the store the first time it is asked of the same ids
// and type, and answers with that read every time after. It keeps the rows
// apart from the rows it answers Find with, since they carry no edges.
func (p *pass) DependentsOfEach(ids []string, typ string) ([]gcbd.Bead, error) {
	key := strings.Join(append([]string{typ}, ids...), "\x00")
	p.mu.Lock()
	rows, ok := p.dependents[key]
	p.mu.Unlock()
	if ok {
		return slices.Clone(rows), nil
	}
	rows, err := p.store.DependentsOfEach(ids, typ)
	if err != nil {
		return nil, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if kept, ok := p.dependents[key]; ok {
		return slices.Clone(kept), nil
	}
	p.dependents[key] = rows
	return slices.Clone(rows), nil
}

func (p *pass) ReadComments(id string) ([]string, error) { return p.store.ReadComments(id) }

// liveDependents is each live row with an edge of type typ onto id, in the
// order the pass kept them, once the pass holds every live bead's row. It
// reports false while the pass does not, and for a live row whose edges do
// not decode, since the rows cannot then say whether it waits on id.
func (p *pass) liveDependents(id, typ string) ([]gcbd.Bead, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.listed {
		return nil, false
	}
	var out []gcbd.Bead
	for _, rid := range p.order {
		r := p.rows[rid]
		if !live(r) {
			continue
		}
		edges, err := r.Edges()
		if err != nil {
			return nil, false
		}
		if slices.ContainsFunc(edges, func(e gcbd.Edge) bool { return e.Type == typ && e.ID == id }) {
			out = append(out, *r)
		}
	}
	return out, true
}

// Blocked reads the store's blocked set the first time it is asked, and answers
// with that read every time after.
func (p *pass) Blocked() (*gcbd.BlockedSet, error) {
	p.mu.Lock()
	b := p.blocked
	p.mu.Unlock()
	if b != nil {
		return b, nil
	}
	b, err := p.store.Blocked()
	if err != nil {
		return nil, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.blocked == nil {
		p.blocked = b
	}
	return p.blocked, nil
}

// Prefix asks the store, since no row the pass keeps answers it.
func (p *pass) Prefix() (string, error) { return p.store.Prefix() }

// Config asks the store, since no row the pass keeps answers it.
func (p *pass) Config(key string) (string, error) { return p.store.Config(key) }

// Find answers q from the rows the pass holds, once it has read what those
// rows cannot answer.
func (p *pass) Find(q gcbd.Query) ([]gcbd.Bead, error) {
	if q.Parent != "" {
		rows, err := p.store.Find(q)
		if err != nil {
			return nil, err
		}
		p.mu.Lock()
		defer p.mu.Unlock()
		var out []gcbd.Bead
		for _, r := range p.keep(rows) {
			if q.Closed || live(r) {
				out = append(out, *r)
			}
		}
		return out, nil
	}
	p.mu.Lock()
	ask, need := p.ask(q)
	p.mu.Unlock()
	if need {
		rows, err := p.store.Find(ask)
		if err != nil {
			return nil, err
		}
		p.mu.Lock()
		p.keep(rows)
		if ask.Closed {
			for _, id := range ask.IDs {
				if p.rows[id] == nil {
					p.absent[id] = true
				}
			}
		}
		if everyLive(q) {
			p.listed = true
		}
		if len(ask.IDs) == 0 {
			p.read = append(p.read, ask)
		}
		p.mu.Unlock()
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	var out []gcbd.Bead
	for _, id := range p.order {
		if r := p.rows[id]; selected(q, r) {
			out = append(out, *r)
		}
	}
	return out, nil
}

// ask is the read q needs before the rows the pass holds answer it, and
// whether it needs one: none once the pass holds every live bead and q selects
// live beads alone, none for a selection it has read before, and of the beads
// q names, only the ones it has not read.
func (p *pass) ask(q gcbd.Query) (gcbd.Query, bool) {
	if p.listed && !q.Closed {
		return q, false
	}
	if len(q.IDs) == 0 {
		return q, !slices.ContainsFunc(p.read, func(r gcbd.Query) bool { return reflect.DeepEqual(r, q) })
	}
	ask := q
	ask.IDs = nil
	for _, id := range q.IDs {
		if p.rows[id] == nil && !p.absent[id] && !slices.Contains(ask.IDs, id) {
			ask.IDs = append(ask.IDs, id)
		}
	}
	return ask, len(ask.IDs) > 0
}

// keep adds each row the pass has not kept before, and returns, for each row
// given, the row the pass holds for that bead.
func (p *pass) keep(rows []gcbd.Bead) []*gcbd.Bead {
	out := make([]*gcbd.Bead, 0, len(rows))
	for i := range rows {
		id := rows[i].ID
		if p.rows[id] == nil {
			r := rows[i]
			p.rows[id] = &r
			p.order = append(p.order, id)
			delete(p.absent, id)
		}
		out = append(out, p.rows[id])
	}
	return out
}

// live reports whether a row is live: any status but closed.
func live(r *gcbd.Bead) bool { return r.StatusLower() != "closed" }

// everyLive reports whether q reads every live bead and narrows the read by
// nothing, so its rows answer any later selection of live beads.
func everyLive(q gcbd.Query) bool {
	return q.Every && !q.Closed && !q.Listed && len(q.IDs) == 0 && len(q.Statuses) == 0 &&
		q.HasKey == "" && q.Key == "" && q.Parent == "" && q.TitleContains == "" && q.Type == "" && q.Assignee == ""
}

// selected reports whether q selects r: its status, the ids named, the key it
// carries, the text that key holds, the text its title holds, its issue type,
// its assignee, and whether the listing shows it unless asked, as the store's
// listing selects them. A key selects by its current spelling and its stored
// text, the store's own terms ([gcbd.Bead.HasKey], [gcbd.Bead.KeyText]), so a
// pass and the store select the same rows, and Find then keeps each row whose
// key reads as the selection asks, through the key's declaration.
func selected(q gcbd.Query, r *gcbd.Bead) bool {
	if !q.Closed && !live(r) {
		return false
	}
	if len(q.Statuses) > 0 && !slices.Contains(q.Statuses, r.StatusLower()) {
		return false
	}
	if q.Listed && !r.ListedByDefault() {
		return false
	}
	if q.Assignee != "" && r.AssigneeString() != q.Assignee {
		return false
	}
	if len(q.IDs) > 0 && !slices.Contains(q.IDs, r.ID) {
		return false
	}
	if q.TitleContains != "" && !strings.Contains(r.Title, q.TitleContains) {
		return false
	}
	if q.Type != "" && r.IssueTypeString() != q.Type {
		return false
	}
	if q.HasKey != "" && !r.HasKey(q.HasKey) {
		return false
	}
	if q.Key != "" && (!r.HasKey(q.Key) || r.KeyText(q.Key) != q.Value) {
		return false
	}
	return true
}
