package failure

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/disposition"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// Tracked is the bead that tracks a key. By is that bead, "" when none does.
// Via is the closed tracker whose chain of disposition edges reached By, and ""
// when By is the key's own live tracker. Warning says why a chain that names a
// further bead reached none, and is "" for every other answer.
type Tracked struct {
	By, Via, Warning string
}

// Find reads the bead that tracks key in the store l reads. That is the live
// tracker stamped with the key, in any status a bead still carrying its work
// holds (disposition.Open), since a red persists while someone fixes it, so its
// tracker is usually in progress, or blocked under a hold.
//
// A tracker can close while its failure is still red. The disposition writer,
// bead-rehome.sh, closes a folded, re-homed or duplicate tracker with an edge
// naming the bead that carries its work now, such as a batch that clears a set
// of lint trackers, and that bead carries no stamp of its own. So when no live
// tracker holds the key, the most recently closed one decides, because its
// close is the latest word on the failure, and the bead its chain of
// disposition edges reaches is the key's filing (disposition.Carrier). walk
// reads each bead on the chain from the store that holds it, so a chain into
// another rig's store is followed there. The chain ends with no filing at a
// bead that closed naming no successor, because the failure was fixed there,
// and at a not-needed close, whose edge names the evidence for that ruling
// rather than a bead that carries the failure. A red seen after either is new,
// and it is filed.
//
// A read that fails returns its error, which is never "untracked".
func Find(l, walk *ledger.Ledger, key string) (Tracked, error) {
	live, err := trackers(l, key, disposition.OpenStatuses()...)
	if err != nil {
		return Tracked{}, err
	}
	if len(live) > 0 {
		return Tracked{By: live[0].ID}, nil
	}
	closed, err := Closed(l, key)
	if err != nil || len(closed) == 0 {
		return Tracked{}, err
	}
	last := slices.MaxFunc(closed, func(a, b *ledger.Record) int {
		if c := strings.Compare(a.ClosedAt(), b.ClosedAt()); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	c, err := disposition.Carrier(walk, last.ID)
	if err != nil {
		return Tracked{}, err
	}
	t := Tracked{By: c.By, Warning: c.Warning}
	if c.By != "" && c.By != last.ID {
		t.Via = last.ID
	}
	return t, nil
}

// Closed reads the key's closed trackers, in the order the store lists them.
func Closed(l *ledger.Ledger, key string) ([]*ledger.Record, error) {
	return trackers(l, key, "closed")
}

// ClosedSince reads the key's tracker that closed after since, "" when none
// did. It is the pre-flight's check that a fix has landed since then, so it
// reads the closed trackers alone and follows no chain. A date with no time
// of day is midnight where the caller is, as bd's --closed-after reads one.
func ClosedSince(l *ledger.Ledger, key string, since time.Time) (string, error) {
	closed, err := Closed(l, key)
	if err != nil {
		return "", err
	}
	for _, r := range closed {
		at, err := time.Parse(time.RFC3339Nano, r.ClosedAt())
		if err != nil {
			return "", fmt.Errorf("%s names no time it closed (%q), so whether it closed after %s is unknown", r.ID, r.ClosedAt(), since.Format(time.RFC3339))
		}
		if at.After(since) {
			return r.ID, nil
		}
	}
	return "", nil
}

// trackers reads the beads stamped with key in the statuses named. The stamp
// alone selects them, never a title, and each row is checked again against
// the status it was listed by, so a listing that ignored a filter cannot pass
// another bead off as the tracker.
func trackers(l *ledger.Ledger, key string, statuses ...string) ([]*ledger.Record, error) {
	s := ledger.Matching(stamp, key).InStatus(statuses...)
	if slices.Contains(statuses, "closed") {
		s = s.WithClosed()
	}
	rows, err := l.Find(s)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(rows, func(r *ledger.Record) bool { return !slices.Contains(statuses, r.Status()) }), nil
}
