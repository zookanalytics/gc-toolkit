package observation

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// roleKey is the role an observation bead carries, which File writes through
// the filing's kind.
var roleKey = ledger.ReadOnly("task_kind", ledger.String,
	"An observation is a bead whose task_kind is observation: gctk observation naming reads every store's observations by the key.")

// City is Gas City as the read reaches it: the rig list, the city's HQ among
// it.
type City interface {
	Rigs() ([]gascity.Rig, error)
}

// Naming reads every store of the city for the observations that name a term.
// A self-report of a post's point can be keyed on a bead rather than on the
// post, and can sit in another store than the post's rig's, so a reader that
// asks whether a point is recorded already reads them all.
type Naming struct {
	City City
	Open ledger.Opener
}

// Hit is one observation that names a term: the term, the rig whose store
// holds it, and its id, provenance, category and title.
type Hit struct {
	Term       string `json:"term"`
	Rig        string `json:"rig"`
	ID         string `json:"id"`
	Provenance string `json:"provenance"`
	Category   string `json:"category"`
	Title      string `json:"title"`
}

// Unread is a store whose observations did not read, and why.
type Unread struct {
	Rig string `json:"rig"`
	Why string `json:"why"`
}

// Result is what a read found: each hit, a term's hits in the order the rig
// list gives the stores, and each store that did not read.
type Result struct {
	Hits   []Hit
	Unread []Unread
}

// Read reads the observations of the HQ's store and each rig's, live and
// closed, and keeps each one whose title, description, notes or a metadata
// value holds a term, compared without case. A store that does not read is
// named in Unread and the others are still read. It returns an error only when
// the rig list does not read, so no store was read. Its reads end when ctx
// does.
func (n *Naming) Read(ctx context.Context, terms []string) (Result, error) {
	rigs, err := n.City.Rigs()
	if err != nil {
		return Result{}, err
	}
	var res Result
	for _, rig := range rigs {
		rows, err := n.observations(ctx, rig)
		if err != nil {
			res.Unread = append(res.Unread, Unread{Rig: rig.Name, Why: err.Error()})
			continue
		}
		for _, term := range terms {
			want := strings.ToLower(term)
			for _, r := range rows {
				if !slices.ContainsFunc(texts(r), func(s string) bool { return strings.Contains(strings.ToLower(s), want) }) {
					continue
				}
				prov, _, _ := provenanceKey.Get(r)
				cat, _, _ := categoryKey.Get(r)
				res.Hits = append(res.Hits, Hit{Term: term, Rig: rig.Name, ID: r.ID, Provenance: prov, Category: cat, Title: r.Title()})
			}
		}
	}
	slices.SortStableFunc(res.Hits, func(a, b Hit) int {
		return slices.Index(terms, a.Term) - slices.Index(terms, b.Term)
	})
	return res, nil
}

// observations reads one rig's observation beads, live and closed.
func (n *Naming) observations(ctx context.Context, rig gascity.Rig) ([]*ledger.Record, error) {
	l, err := n.Open(ctx, rig.Store(), ledger.RigScope(rig.Name, rig.Path, rig.HQ))
	if err != nil {
		return nil, err
	}
	return l.Find(ledger.Matching(roleKey, "observation").WithClosed())
}

// texts is what a term is looked for in: the bead's title, description and
// notes, and each of its metadata values.
func texts(r *ledger.Record) []string {
	out := []string{r.Title(), r.Description(), r.Notes()}
	raw, err := json.Marshal(r.Metadata())
	if err != nil {
		return out
	}
	var meta map[string]string
	if json.Unmarshal(raw, &meta) == nil {
		for _, v := range meta {
			out = append(out, v)
		}
	}
	return out
}
