package epic

import (
	"fmt"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/record"
)

// A Member is one bead that sits under an epic or a Delivery, as an epic's
// evaluation reads what landed under it (skills/epic-evaluation/SKILL.md, item
// 7).
type Member struct {
	ID, Title, IssueType, Status string
	// ClosedAt is the bead's close time as the store stamps it, "" while it is
	// open.
	ClosedAt string
	// MergedSHA and PRURL are the commit and the PR the bead landed, from its
	// PR record, each "" when the record names none.
	MergedSHA, PRURL string
	// Delivery marks an epic with no hypothesis of its own, whose own members
	// are Under, and OwnEpic an epic with a hypothesis, whose members an
	// evaluation of that epic reads, so Under is empty.
	Delivery, OwnEpic bool
	// Repeat marks a Delivery an earlier node of the walk already reached,
	// whose members are listed there and not again.
	Repeat bool
	Under  []Member
}

// Members reads what sits under id, and under each Delivery beneath it through
// Deliveries, closed ones among them. It reads each node's parent-child edges,
// since bd's --parent listing also returns a bead whose id sits under the
// parent's and that carries no such edge. A read that fails returns its error,
// so an empty answer is a bead with nothing under it.
func Members(l *ledger.Ledger, id string) ([]Member, error) {
	return members(l, id, map[string]bool{id: true})
}

func members(l *ledger.Ledger, id string, walked map[string]bool) ([]Member, error) {
	rows, err := l.Dependents(id, ledger.EdgeParentChild)
	if err != nil {
		return nil, err
	}
	out := make([]Member, 0, len(rows))
	for _, r := range rows {
		rec, err := record.Read(r)
		if err != nil {
			return nil, fmt.Errorf("the PR record of %s did not decode: %w", r.ID, err)
		}
		hyp, _, err := hypothesisKey.Get(r)
		if err != nil {
			return nil, fmt.Errorf("the hypothesis of %s did not decode: %w", r.ID, err)
		}
		m := Member{ID: r.ID, Title: r.Title(), IssueType: r.IssueType(), Status: r.Status(), ClosedAt: r.ClosedAt(),
			MergedSHA: rec.MergedSHA, PRURL: rec.URL}
		if strings.EqualFold(r.IssueType(), "epic") {
			m.OwnEpic, m.Delivery = hyp != "", hyp == ""
		}
		switch {
		case !m.Delivery:
		case walked[r.ID]:
			m.Repeat = true
		default:
			walked[r.ID] = true
			if m.Under, err = members(l, r.ID, walked); err != nil {
				return nil, err
			}
		}
		out = append(out, m)
	}
	return out, nil
}
