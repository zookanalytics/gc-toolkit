package ledger

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
)

// Selection is the beads one Find reads: the beads named, the beads that carry a
// declared key, the beads whose key holds one value, the beads the store lists
// under a parent, the beads whose title holds a text, the beads of one issue
// type, the beads assigned to one assignee, or every bead. It reads live beads
// alone unless WithClosed widens it, and InStatus and Listed narrow it. A key's
// selection matches its current spelling, not its legacy aliases.
type Selection struct {
	q    gcbd.Query
	none bool
	err  error
	// keep is the test a row the store selects must pass as well, nil when
	// every row the store selects is the selection's.
	keep func(*Record) bool
}

// ByID selects the beads named.
func ByID(ids ...string) Selection {
	return Selection{q: gcbd.Query{IDs: slices.Clone(ids)}, none: len(ids) == 0}
}

// Every selects every bead the store holds.
func Every() Selection { return Selection{q: gcbd.Query{Every: true}} }

// Under selects the beads the store lists under parent. The store's filter can
// return a bead whose own parent-child edge names another parent, so a domain
// keeps a child by its record's Parents.
func Under(parent string) Selection {
	return Selection{q: gcbd.Query{Parent: parent}, none: parent == ""}
}

// Titled selects the beads whose title holds text.
func Titled(text string) Selection {
	return Selection{q: gcbd.Query{TitleContains: text}, none: text == ""}
}

// Typed selects the beads whose issue type is typ, as the store's listing
// matches it.
func Typed(typ string) Selection {
	return Selection{q: gcbd.Query{Type: typ}, none: typ == ""}
}

// Carrying selects the beads that carry k: those that hold a value of k, as
// Get reads one. The store selects a bead whose row has the key, and a row has
// a key it holds as a JSON null or a blank text, which Get reads as no value,
// or as a false, which a String key reads as no value, so Find leaves out each
// such row.
func Carrying[T any](k Key[T]) Selection {
	return Selection{q: gcbd.Query{HasKey: k.decl.name}, keep: k.held}
}

// Matching selects the beads whose k holds v, as Get reads it. The store
// compares the key's stored text, so it also selects a row whose key Get reads
// as no value, such as a String key's JSON false for "false", and Find keeps
// only the rows whose Get reads v. A v whose text is blank selects nothing,
// since a key holds no value as a blank text.
func Matching[T any](k Key[T], v T) Selection {
	text, err := k.codec.Encode(v)
	if err != nil {
		return Selection{err: fmt.Errorf("%s does not encode as %s: %w", k.decl.name, k.decl.typ, err)}
	}
	if strings.TrimSpace(text) == "" {
		return Selection{none: true}
	}
	return Selection{q: gcbd.Query{Key: k.decl.name, Value: text}, keep: func(r *Record) bool {
		got, held, err := k.Get(r)
		return held && err == nil && reflect.DeepEqual(got, v)
	}}
}

// Assigned selects the beads assigned to who, as the store's listing matches an
// assignee: exactly.
func Assigned(who string) Selection {
	return Selection{q: gcbd.Query{Assignee: who}, none: who == ""}
}

// WithClosed widens s to closed beads as well as live ones.
func (s Selection) WithClosed() Selection {
	s.q.Closed = true
	return s
}

// InStatus narrows s to the beads whose status is one of statuses.
func (s Selection) InStatus(statuses ...string) Selection {
	s.q.Statuses = slices.Clone(statuses)
	s.none = s.none || len(statuses) == 0
	return s
}

// Listed narrows s to the beads bd's listing shows when asked for nothing more,
// so the store leaves out the rows it hides unless asked
// ([Record.ListedByDefault]): wisps, templates, gates and infrastructure beads.
func (s Selection) Listed() Selection {
	s.q.Listed = true
	return s
}

// Find reads the beads s selects, in one pass, each as a Record. It reads the
// store's listing, whose rows carry each edge a bead has, with the far bead's id
// and the edge's type alone, so the Edges of a Record Find returns hold every
// edge, an edge into another store included, with an empty Status and ClosedAt.
// A bead ByID names that the store does not hold is left out. A read that fails
// returns its *ReadError, and ByID with no ids reads nothing.
func (l *Ledger) Find(s Selection) ([]*Record, error) {
	if s.err != nil {
		return nil, s.err
	}
	if s.none {
		return nil, nil
	}
	rows, err := l.store.Find(s.q)
	if err != nil {
		return nil, err
	}
	out := records(rows)
	if s.keep != nil {
		out = slices.DeleteFunc(out, func(r *Record) bool { return !s.keep(r) })
	}
	return out, nil
}

// ServeRule is a pool's serve rule as bd's ready read takes it: unassigned
// beads alone when Unassigned is set, and none of the issue types or labels it
// leaves out, each compared exactly.
type ServeRule struct {
	Unassigned    bool
	ExcludeTypes  []string
	ExcludeLabels []string
}

// Ready reads the beads that carry k, as Carrying selects them, that the store
// reports ready under rule, by bd's own readiness, in the order the store gives
// them. Each record's edges are the listing's, as Find's are. A read that fails
// returns its *ReadError.
func Ready[T any](l *Ledger, k Key[T], rule ServeRule) ([]*Record, error) {
	rows, err := l.store.Ready(gcbd.ReadyQuery{HasKey: k.decl.name, Unassigned: rule.Unassigned,
		ExcludeTypes: slices.Clone(rule.ExcludeTypes), ExcludeLabels: slices.Clone(rule.ExcludeLabels)})
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(records(rows), func(r *Record) bool { return !k.held(r) }), nil
}

// ReadyByPriority reads every bead the store reports ready under rule, by bd's
// own readiness, highest priority first by bd's priority sort. Each record's
// edges are the listing's, as Find's are. A read that fails returns its
// *ReadError.
func (l *Ledger) ReadyByPriority(rule ServeRule) ([]*Record, error) {
	rows, err := l.store.Ready(gcbd.ReadyQuery{Every: true, Unassigned: rule.Unassigned, ByPriority: true,
		ExcludeTypes: slices.Clone(rule.ExcludeTypes), ExcludeLabels: slices.Clone(rule.ExcludeLabels)})
	if err != nil {
		return nil, err
	}
	return records(rows), nil
}

// Dependents reads the beads that have an edge of type typ onto id. Each
// record carries the dependent's own fields, its keys among them, and no
// edges, since the store's dependents read prints none. A read that fails
// returns its *ReadError, and so does an id the store does not hold.
func (l *Ledger) Dependents(id, typ string) ([]*Record, error) {
	rows, err := l.store.Dependents(id, typ)
	if err != nil {
		return nil, err
	}
	return records(rows), nil
}

// IDBatch is how many ids one read of the store names, so a reader that splits
// its own read of many beads into reads of IDBatch ids makes one store call for
// each.
const IDBatch = gcbd.IDBatch

// ClosedChildIDs reads the id of each closed bead with a parent-child edge onto
// one of parents, by the parent its edge names, each parent's ids in id order,
// and leaves out a parent with no closed bead under it. It reads ids alone, so
// a reader reads the beads' records through Find. A read that fails returns its
// *ReadError.
func (l *Ledger) ClosedChildIDs(parents ...string) (map[string][]string, error) {
	return l.store.ClosedChildIDs(parents)
}

// LiveDependents reads the live beads that have an edge of type typ onto id:
// Dependents's beads, less the closed ones. Through a pass that holds every
// live bead's row it answers from those rows, whose edges name every edge a
// bead has, and reads nothing, so a reader that asks it of many beads in one
// pass costs no read for each.
func (l *Ledger) LiveDependents(id, typ string) ([]*Record, error) {
	if p, ok := l.store.(*pass); ok {
		if rows, held := p.liveDependents(id, typ); held {
			return records(rows), nil
		}
	}
	rows, err := l.store.Dependents(id, typ)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(records(rows), func(r *Record) bool { return r.Status() == "closed" }), nil
}

func records(rows []gcbd.Bead) []*Record {
	out := make([]*Record, len(rows))
	for i := range rows {
		out[i] = &Record{ID: rows[i].ID, row: &rows[i]}
	}
	return out
}
