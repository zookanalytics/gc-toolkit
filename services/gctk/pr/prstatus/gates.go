package prstatus

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/record"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing/person"
)

// machineGates are the keys of the human gates a review run's failure files:
// the landing order's, once the last two runs at a PR's head ended without a
// result, and a run's own, once its loop exhausted its attempts
// (specs/tk-1tfzr71.108/design.md, section 7). Each asks a person to look at
// the city's own machinery, not to rule on the PR.
var machineGates = []string{"review-run-failed", "review-loop-exhausted"}

// IsMachineGate reports whether a blocker is a human gate a review run's
// failure filed ([machineGates]). It holds the PR as any gate does, and reads
// as the machine's fault, never as a person's hold or a ruling owed.
func IsMachineGate(b person.Blocker) bool {
	return person.IsHumanGate(b.IssueType, b.AwaitType) && slices.Contains(machineGates, b.AwaitID)
}

// openPR reports whether a bead the walk reached owns an open pull request: an
// open bead whose merge_result is on Gas Town's pending record
// ([record.OnRecord]). Such a pull request holds whatever waits on it until it
// merges, whatever its own state, and what holds it is its own concern. A merge
// anchor whose pull request is not open is walked as any other bead, so the
// question the city files on a pull request that closed unmerged holds what
// waits on it.
func openPR(b person.Blocker) bool {
	return b.Open() && record.OnRecord(keyText(record.Result, b.Record))
}

// ReadBlockers answers the `blocks` edges of each bead it is given: for each id,
// that bead's blockers, open and closed, and no edge of another type. It returns
// an error when any of those beads did not read, because a bead whose edges
// nothing read proves nothing about what holds it.
type ReadBlockers func(ids []string) (map[string][]person.Blocker, error)

// walkDepth and walkBeads bound each root's walk, the same whatever else the call
// walks. A walk reads once per level, so walkDepth bounds its reads, and walkBeads
// bounds what those reads name. specs/tk-1tfzr71.34/gas-city-search.md measures
// both against the stores' `blocks` graphs.
const (
	walkDepth = 16
	walkBeads = 256
)

// ErrWalkBound reports a walk that ran past its bound, which leaves what holds
// the root past it unread. A caller treats it as a read that did not resolve.
var ErrWalkBound = errors.New("the blocks edges run past the walk's bound")

// Holds is what the walk from one bead finds holding it, each nearest first:
// what only a person moves, the beads that hold it while they wait on work of
// their own first ([person.Stays]), and the open pull requests it waits on.
type Holds struct {
	// Gates is every open human gate the walk reaches, in the order it reaches
	// them.
	Gates []person.Blocker
	// Owed is every other open bead the walk reaches that a person owes the next
	// move on, a blocker a person has to clear ([person.Clears]) that owns no
	// open pull request, such as a decision or a conversation that holds a pull
	// request's merge.
	Owed []person.Blocker
	// PRs is every open pull request the walk reaches ([openPR]), on the
	// bead's own blockers or behind a bead it waits on, such as a review ask or
	// the tracker of a failure its target carries. Each holds the bead until it
	// merges, whatever its own state, so the walk does not look past it: what
	// holds that pull request is its own concern, and a gate or a bead a person
	// owes behind it is in none of these lists.
	PRs []person.Blocker
	// Staying is every bead the walk reaches that [person.Clears] reads as a
	// person's and that waits on work of its own first ([person.Stays]): a
	// conversation its sitting stays in, or a decision a ruling left waiting on
	// the work it sent. Until that work closes no person owes a move on it, so
	// it is in neither Gates nor Owed. It still holds what waits on it, such as
	// a pull request's merge, and the walk follows its edges as any other's, so
	// what holds that work counts on its own. Once the work closes, the same
	// bead is among Owed.
	Staying []person.Blocker
}

// Holding returns, for each root, what holds it ([Holds]): every open human
// gate, and every other bead a person owes the next move on, reached from the
// root through `blocks` edges whose blocker is open, and beside them every bead
// it reaches that waits on work of its own first, and every open pull request
// it reaches. A PR's anchor is held by a gate on a rework it waits on as it is
// by a gate on itself, and by another open pull request that rework waits on,
// whatever that pull request's state. The walk stops at an open pull request,
// so a gate on it holds that pull request and not the beads that wait on it.
//
// It reads only the edges read returns. A conversation tracks its bead and
// blocks nothing but an open PR's anchor, whose merge it holds, so it counts
// only there. A decision or a conversation counts as a bead a person owes, or
// as staying while it waits on work of its own first ([person.Stays]), which only its
// own edges tell, a level further on. So what the walk reaches is decided once
// it has read every edge it reached, in the order it reached each. An edge onto
// a closed blocker is not followed, so nothing behind it holds anything. A bead
// that holds the root but waits on another is followed too, so what it waits on
// is named beside it.
//
// Each root walks for itself and the walks share their reads: one read per level
// names the beads no walk has read yet, and each bead is read once, however many
// edges reach it. So a cycle ends, a caller holding many anchors pays per level
// rather than per anchor, and a root's answer is the same alone or beside others.
//
// A root whose walk runs past its bound has no answer, because what holds it
// past the bound is unknown: the map leaves it out, and the error wraps
// [ErrWalkBound] and names it, while the other roots still answer. A read that
// fails returns nothing and its error, because a bead no read reached proves
// nothing about any root.
//
// This is the one reader of what holds a bead through its edges. [Read] gathers
// [Facts.Gates], [Facts.Owed] and [Facts.PRs] through it, so the PR's status:
// and held: labels, the helm board's PR row and what gc-helm.sh engage offers
// all read its answer.
func Holding(roots []string, read ReadBlockers) (map[string]Holds, error) {
	var walks []*holdWalk
	named := make(map[string]bool, len(roots))
	for _, r := range roots {
		if !named[r] {
			named[r] = true
			walks = append(walks, &holdWalk{root: r, seen: map[string]bool{r: true}, level: []string{r}})
		}
	}
	holds := make(map[string]Holds, len(walks))
	edges := make(map[string][]person.Blocker)
	var past []string
	for depth := 0; len(walks) > 0; depth++ {
		var unread []string
		walks = slices.DeleteFunc(walks, func(w *holdWalk) bool {
			if depth == walkDepth || len(w.seen) > walkBeads {
				past = append(past, w.root)
				return true
			}
			for _, id := range w.level {
				if _, ok := edges[id]; !ok {
					edges[id] = nil
					unread = append(unread, id)
				}
			}
			return false
		})
		if len(unread) > 0 {
			rows, err := read(unread)
			if err != nil {
				return nil, err
			}
			for _, id := range unread {
				edges[id] = rows[id]
			}
		}
		walks = slices.DeleteFunc(walks, func(w *holdWalk) bool {
			w.step(edges)
			if len(w.level) > 0 {
				return false
			}
			w.settle(edges)
			holds[w.root] = w.holds
			return true
		})
	}
	if len(past) > 0 {
		return holds, fmt.Errorf("%w: %s", ErrWalkBound, strings.Join(past, " "))
	}
	return holds, nil
}

// holdWalk is one root's walk: the beads it has reached, the level it follows
// next, the beads a person may owe a move on in the order it found them, and
// what it has found holding the root.
type holdWalk struct {
	root  string
	seen  map[string]bool
	level []string
	found []person.Blocker
	holds Holds
}

// step follows the level's open edges to the next level, now that edges holds
// them, keeping each open human gate and each open pull request and finding
// each blocker a person has to clear, once each. An open pull request is not
// followed further.
func (w *holdWalk) step(edges map[string][]person.Blocker) {
	var next []string
	for _, id := range w.level {
		for _, b := range edges[id] {
			if !b.Open() || w.seen[b.ID] {
				continue
			}
			w.seen[b.ID] = true
			switch {
			case person.IsHumanGate(b.IssueType, b.AwaitType):
				w.holds.Gates = append(w.holds.Gates, b)
			case openPR(b):
				w.holds.PRs = append(w.holds.PRs, b)
				continue
			case person.Clears(b):
				w.found = append(w.found, b)
			}
			next = append(next, b.ID)
		}
	}
	w.level = next
}

// settle decides each blocker a person has to clear that the walk found, in the
// order it found them, once the walk has read the edges of every bead it
// reached: it is owed, unless it waits on work of its own first
// ([person.Stays]), which is staying instead. That turns on the blocker's own
// edges, which the walk reads a level after it reached the blocker, so it has
// read them all once it ends.
func (w *holdWalk) settle(edges map[string][]person.Blocker) {
	for _, b := range w.found {
		if person.Stays(b, edges[b.ID]) {
			w.holds.Staying = append(w.holds.Staying, b)
			continue
		}
		w.holds.Owed = append(w.holds.Owed, b)
	}
}
