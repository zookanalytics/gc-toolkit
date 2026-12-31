package session

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/conversation"
	"github.com/zookanalytics/gc-toolkit/services/gctk/handback"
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

// The values WaitingOnOption holds.
const (
	// WaitingOnOperator is a sitting that holds its conversation, in progress
	// under its alias: the sitting and the operator talk, which is the
	// operator's move (docs/human-engagement.md, the stay's stage table). It is
	// also a sitting that stays and has recorded a hand-back since the one its
	// stay began with ([person.HandedBackSince]), which puts something to the
	// operator while the work is out.
	WaitingOnOperator = "operator"
	// WaitingOnWork is a sitting that stays in its conversation for work it
	// sent and has recorded no hand-back since the one its stay began with
	// ([person.Stays]).
	WaitingOnWork = "work"
)

// Sitting is a converse sitting as its conversation's record reads it.
type Sitting struct {
	// Conversation is the conversation the sitting's alias holds, "" when it
	// holds none.
	Conversation string
	// WaitingOn is who the sitting waits on: WaitingOnOperator, WaitingOnWork,
	// or "" when the record reads neither.
	WaitingOn string
}

// ReadSitting reads who the sitting whose alias is alias waits on, from the
// conversation that alias holds: the bead assigned to it, open or in progress,
// that reads as a conversation, as the sitting's entry finds it
// (assets/scripts/converse-entry.sh). A conversation in progress is the sitting
// holding it, WaitingOnOperator. An open one whose sitting stays in it reads as
// standing/person reads it for the board, by the conversation's own `blocks`
// edges and the hand-backs its record holds ([handback.Of]): WaitingOnWork
// while its sitting has recorded no hand-back since the one its stay began with
// ([person.Stays]), and WaitingOnOperator once it has ([person.HandedBackSince]).
// Any other, such as one whose stay's work is back and whose sitting has not
// taken it up again, reads neither, and so does an alias that holds no
// conversation. Each bead a `blocks` edge names is read in l's store,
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
	sit := Sitting{Conversation: c.ID}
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
	b := person.Blocker{ID: c.ID, Status: c.Status(), IssueType: c.IssueType(), Assignee: c.Assignee(), Handback: handback.Of(c)}
	switch {
	case person.Stays(b, own):
		sit.WaitingOn = WaitingOnWork
	case person.HandedBackSince(b, own):
		sit.WaitingOn = WaitingOnOperator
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

// markWriteBound is how long Mark's one tmux write may take. The city's tmux
// server answered a read-only round trip in at most half a second at a load
// average of about 29 (specs/tk-tpjra28/gas-city-search.md), so a write still
// unanswered at the bound is a server that does not answer, and it fails with
// the option as it was. Set too low, a loaded server's write fails and the
// option keeps the last turn's value until the next turn ends. Set too high, a
// server that does not answer keeps the hook's gctk running that long.
const markWriteBound = 10 * time.Second

// Mark writes who the sitting whose alias is alias waits on to s, the tmux
// session its pane runs in: WaitingOnOption set to what [ReadSitting] reads in
// the store open gives, and removed when that reads neither or the store does
// not open or answer, so the option never says more than the record. Mark
// writes nothing else to s, so a fresh session, as after a restart, reads at
// its next mark what the record reads. ctx bounds the read of the store alone.
// The write comes after it however it ended, so it has markWriteBound of its
// own, and a read that ran out of time still removes the option. The error is
// the write's.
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
	if sit.WaitingOn == "" {
		return m, s.UnsetOption(wctx, WaitingOnOption)
	}
	return m, s.SetOption(wctx, WaitingOnOption, sit.WaitingOn)
}
