package session

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/conversation"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/tmux"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing/person"
)

// WaitingOnOption is the tmux session user option that says who a converse
// sitting waits on, for a reader on the terminal's side: the title line each
// converse template sets, and a tab's status tool, which reads it in the query
// that reads the title. It holds WaitingOnOperator or WaitingOnWork, and a
// session holds it only while its conversation's record reads one of them.
const WaitingOnOption = "@waiting_on"

// StayHandbackOption is the tmux session user option Mark keeps for its own
// reading of a stay: the hand-back time its conversation carried when Mark
// first read the stay, "" when it carried none. The sitting records the
// hand-back it posts as it stays before that turn ends, so a hand-back recorded
// later carries another time. A session holds it from Mark's first read of a
// stay until a read that finds no stay, so the next stay starts without it.
const StayHandbackOption = "@stay_handback_at"

// The values WaitingOnOption holds.
const (
	// WaitingOnOperator is a sitting that holds its conversation, in progress
	// under its alias: the sitting and the operator talk, which is the
	// operator's move (docs/human-engagement.md, the stay's stage table). It is
	// also a sitting that stays and has recorded a hand-back since it stayed,
	// which puts something to the operator while the work is out.
	WaitingOnOperator = "operator"
	// WaitingOnWork is a sitting that stays in its conversation for work it
	// sent ([person.Stays]).
	WaitingOnWork = "work"
)

// handbackAtKey is when a conversation's latest hand-back was recorded, which
// gc-helm.sh handback writes with the hand-back.
var handbackAtKey = ledger.ReadOnly("gc.handback_at", ledger.String,
	"When a conversation's latest hand-back was recorded, RFC 3339 UTC, written with it.")

// Sitting is a converse sitting as its conversation's record reads it.
type Sitting struct {
	// Conversation is the conversation the sitting's alias holds, "" when it
	// holds none.
	Conversation string
	// WaitingOn is who the sitting waits on: WaitingOnOperator, WaitingOnWork,
	// or "" when the record reads neither.
	WaitingOn string
	// Handback is when the conversation's latest hand-back was recorded, ""
	// when it carries none.
	Handback string
}

// ReadSitting reads who the sitting whose alias is alias waits on, from the
// conversation that alias holds: the bead assigned to it, open or in progress,
// that reads as a conversation, as the sitting's entry finds it
// (assets/scripts/converse-entry.sh). A conversation in progress is the sitting
// holding it, WaitingOnOperator. An open one whose sitting stays in it, which
// [person.Stays] reads by the conversation's own `blocks` edges, is
// WaitingOnWork. Any other, such as one whose stay's work is back and whose
// sitting has not taken it up again, reads neither, and so does an alias that
// holds no conversation. Each bead a `blocks` edge names is read in l's store,
// so an edge onto a bead in another store, which bd never holds a bead on, is
// no wait. A read that fails, and an alias two conversations are assigned to,
// which names only one (conversation.IsAssignee), are errors.
func ReadSitting(l *ledger.Ledger, alias string) (Sitting, error) {
	if alias == "" {
		return Sitting{}, nil
	}
	rows, err := l.Find(ledger.Assigned(alias).InStatus("open", "in_progress"))
	if err != nil {
		return Sitting{}, err
	}
	var held []*ledger.Record
	var heldEdges []ledger.Edge
	for _, r := range rows {
		edges, err := r.Edges()
		if err != nil {
			return Sitting{}, fmt.Errorf("the edges of %s did not read: %w", r.ID, err)
		}
		if isConversation(r, edges) {
			held, heldEdges = append(held, r), edges
		}
	}
	switch len(held) {
	case 0:
		return Sitting{}, nil
	case 1:
	default:
		ids := make([]string, len(held))
		for i, r := range held {
			ids[i] = r.ID
		}
		return Sitting{}, fmt.Errorf("conversations %s are each assigned to %s, whose alias names one", strings.Join(ids, ", "), alias)
	}
	c := held[0]
	at, _, err := handbackAtKey.Get(c)
	if err != nil {
		return Sitting{}, fmt.Errorf("the hand-back time of %s did not read: %w", c.ID, err)
	}
	sit := Sitting{Conversation: c.ID, Handback: at}
	if c.Status() == "in_progress" {
		sit.WaitingOn = WaitingOnOperator
		return sit, nil
	}
	var far []string
	for _, e := range heldEdges {
		if e.Type == ledger.EdgeBlocks {
			far = append(far, e.ID)
		}
	}
	waits, err := l.Find(ledger.ByID(far...).WithClosed())
	if err != nil {
		return Sitting{}, err
	}
	own := make([]person.Blocker, len(waits))
	for i, r := range waits {
		own[i] = person.Blocker{ID: r.ID, Status: r.Status(), IssueType: r.IssueType(), AwaitType: r.AwaitType()}
	}
	if person.Stays(person.Blocker{ID: c.ID, Status: c.Status(), IssueType: c.IssueType(), Assignee: c.Assignee()}, own) {
		sit.WaitingOn = WaitingOnWork
	}
	return sit, nil
}

// isConversation reports whether a bead reads as a conversation by its row and
// its own edges: a candidate by its row ([conversation.IsCandidate]) whose edges
// give it one subject ([conversation.Shape]).
func isConversation(r *ledger.Record, edges []ledger.Edge) bool {
	if !conversation.IsCandidate(strings.ToLower(r.IssueType()), r.Assignee(), r.ID) {
		return false
	}
	own := make([]conversation.Edge, len(edges))
	for i, e := range edges {
		own[i] = conversation.Edge{Type: e.Type, DependsOnID: e.ID}
	}
	_, _, ok := conversation.Shape(own)
	return ok
}

// Marked is what Mark wrote: the sitting as it read, whose WaitingOn is the
// value Mark wrote, "" when it removed the option, and the read's error when
// the read failed.
type Marked struct {
	Sitting
	ReadErr error
}

// markWriteBound is how long Mark's tmux calls may take together, a read of
// StayHandbackOption and two writes at most. The city's tmux server answered a
// read-only round trip in at most half a second at a load average of about 29
// (specs/tk-tpjra28/gas-city-search.md), so a call still unanswered at the
// bound is a server that does not answer, and it fails with the options as they
// were. Set too low, a loaded server's write fails and the option keeps the
// last turn's value until the next turn ends. Set too high, a server that does
// not answer keeps the hook's gctk running that long.
const markWriteBound = 10 * time.Second

// Mark writes who the sitting whose alias is alias waits on to s, the tmux
// session its pane runs in: WaitingOnOption set to what [ReadSitting] reads in
// the store open gives, and removed when that reads neither or the store does
// not open or answer, so the option never says more than the record. A stay
// reads WaitingOnWork until its conversation carries a hand-back recorded after
// the one StayHandbackOption holds, which Mark sets as it first reads the stay,
// and WaitingOnOperator from then until the stay ends. Mark removes
// StayHandbackOption whenever the record reads no stay. A read that fails says
// nothing of the stay, so it leaves StayHandbackOption, and a hand-back recorded
// since the stay still reads WaitingOnOperator once the store answers again.
// When no read succeeds between one stay's end and the next stay's start, the
// next stay keeps the earlier one's time and reads WaitingOnOperator. Where Mark
// cannot tell, it errs toward the operator, since work while the operator is
// owed is the worse error. ctx bounds the read of the store alone. The tmux
// calls come after it however it ended, so they have markWriteBound of their
// own, and a read that ran out of time still removes the option. The error is
// the first tmux call's that failed.
func Mark(ctx context.Context, open func(context.Context) (*ledger.Ledger, error), alias string, s tmux.Session) (Marked, error) {
	sit, err := func() (Sitting, error) {
		l, err := open(ctx)
		if err != nil {
			return Sitting{}, err
		}
		return ReadSitting(l, alias)
	}()
	if err != nil {
		sit = Sitting{}
	}
	m := Marked{Sitting: sit, ReadErr: err}
	wctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), markWriteBound)
	defer cancel()
	if m.ReadErr != nil {
		return m, s.UnsetOption(wctx, WaitingOnOption)
	}
	if sit.WaitingOn != WaitingOnWork {
		if sit.WaitingOn == "" {
			err = s.UnsetOption(wctx, WaitingOnOption)
		} else {
			err = s.SetOption(wctx, WaitingOnOption, sit.WaitingOn)
		}
		if err != nil {
			return m, err
		}
		return m, s.UnsetOption(wctx, StayHandbackOption)
	}
	stayed, held, err := s.ShowOption(wctx, StayHandbackOption)
	if err != nil {
		return m, err
	}
	if !held {
		if err := s.SetOption(wctx, StayHandbackOption, sit.Handback); err != nil {
			return m, err
		}
		stayed = sit.Handback
	}
	if sit.Handback != stayed {
		m.WaitingOn = WaitingOnOperator
	}
	return m, s.SetOption(wctx, WaitingOnOption, m.WaitingOn)
}
