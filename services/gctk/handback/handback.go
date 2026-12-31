// Package handback is a conversation's record of the hand-backs its converse
// sitting posts to the operator: the latest one whole, when it was recorded,
// and the mark of the hand-back the sitting's stay began with. It owns the
// three keys that hold them, their one writer ([Recorder.Record], which
// `gctk conversation handback` runs), their read ([Of], [Read]), and the one
// rule over them: whether a staying conversation's sitting has recorded a
// hand-back since the one its stay began with ([Handback.SinceStay]), which
// standing/person reads for whether the operator owes the conversation a move.
//
// The writer finds the stay's gate through the gate package, which reads a
// conversation's shape from the conversation package, so the record sits in a
// package of its own beside them. It sits outside internal/, as they do, so the
// helm board can import it.
package handback

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/conversation"
	"github.com/zookanalytics/gc-toolkit/services/gctk/gate"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

var (
	textKey = ledger.Declare("gc.handback", ledger.String,
		"On a conversation, the latest hand-back its converse sitting posted, whole. gctk conversation handback "+
			"writes it, each record replacing the one before, and prints it for the scripts that show it.")
	atKey = ledger.Declare("gc.handback_at", ledger.String,
		"When a conversation's latest hand-back was recorded, RFC 3339 UTC to the second, written with it.")
	stayKey = ledger.Declare("gc.stay_handback", ledger.JSON[Stay](),
		"On a conversation, the mark of the hand-back its sitting's stay began with: the stay's gate, and when that "+
			"hand-back was recorded. gctk conversation handback --stay writes it with that hand-back. A conversation "+
			"that holds none, or one on a gate it no longer waits on, has recorded no hand-back since its stay's own.",
		ledger.Warrant("the-stays-hand-back"))
)

// Stay is the mark of the hand-back a stay began with: the stay's gate, and
// when that hand-back was recorded.
type Stay struct {
	Gate string `json:"gate"`
	At   string `json:"at"`
}

// Handback is what a conversation records of its sitting's hand-backs: the
// latest, whole, when it was recorded, and the mark of the one its latest stay
// began with, zero when it records none.
type Handback struct {
	Text string
	At   string
	Stay Stay
}

// Of is the hand-back r records, zero for a nil record. A mark that does not
// decode reads as none, the reading of a stay with no message of its own
// recorded yet.
func Of(r *ledger.Record) Handback {
	if r == nil {
		return Handback{}
	}
	h := Handback{Text: text(textKey, r), At: text(atKey, r)}
	if s, ok, err := stayKey.Get(r); ok && err == nil {
		h.Stay = s
	}
	return h
}

// text is a String key's value on r, empty when r does not hold it. A String
// key's stored text always decodes.
func text(k ledger.Key[string], r *ledger.Record) string {
	v, _, _ := k.Get(r)
	return v
}

// SinceStay reports whether a conversation its sitting stays in has recorded a
// hand-back since the one its stay began with: its mark names one of the beads
// it waits on now (open), and its latest hand-back was recorded after the
// mark's. With no mark, with a mark on a bead it no longer waits on, which an
// earlier stay left, or with a time that does not parse, it reads false, so the
// conversation reads as a stay whose sitting has said nothing since. Whether
// the conversation stays at all is [conversation.Staying]'s to say.
func (h Handback) SinceStay(open []string) bool {
	if h.Stay.Gate == "" || !slices.Contains(open, h.Stay.Gate) {
		return false
	}
	at, err := time.Parse(time.RFC3339, h.At)
	if err != nil {
		return false
	}
	mark, err := time.Parse(time.RFC3339, h.Stay.At)
	return err == nil && at.After(mark)
}

// Recorded selects every live bead that records a hand-back.
func Recorded() ledger.Selection { return ledger.Carrying(textKey) }

// Read is the hand-back each bead named records, read in one listing of the
// store l reads, closed beads included. A bead the store holds no row for is an
// error that names it.
func Read(l *ledger.Ledger, ids ...string) (map[string]Handback, error) {
	rows, err := l.Find(ledger.ByID(ids...).WithClosed())
	if err != nil {
		return nil, err
	}
	out := make(map[string]Handback, len(ids))
	for _, r := range rows {
		out[r.ID] = Of(r)
	}
	for _, id := range ids {
		if _, ok := out[id]; !ok {
			return nil, fmt.Errorf("the store holds no %s", id)
		}
	}
	return out, nil
}

// City runs one of the pack's scripts, by its file name, and returns what it
// answered.
type City interface {
	Script(name string, args ...string) gascity.Result
}

// Recorder records a sitting's hand-backs on its conversation, over the store
// Ledger reads. City runs the pack's pr-sitting-comment.sh, and Now is the
// clock a record is stamped from.
type Recorder struct {
	Ledger *ledger.Ledger
	City   City
	Now    func() time.Time
}

// Request is one hand-back to record: the conversation, the text as the
// sitting posts it, and whether it is the hand-back the sitting's stay begins
// with, which only the sitting knows.
type Request struct {
	Conversation string
	Text         string
	Stay         bool
}

// Done is what a record did: when the hand-back was recorded, the stay's gate
// its mark names, empty for a hand-back that begins no stay, whether the
// conversation reads closed once the hand-back is on it, which makes the
// hand-back its visit's conclusion, and, for a closed conversation, why the
// visit's comment was not drawn again, empty when it was.
type Done struct {
	At     string
	Gate   string
	Closed bool
	Redraw string
}

// Refusal is a record refused before anything was written.
type Refusal struct{ Msg string }

func (e *Refusal) Error() string { return e.Msg }

func refuse(format string, args ...any) error { return &Refusal{Msg: fmt.Sprintf(format, args...)} }

// Refused reports whether err is a record refused before anything was
// written, rather than a read or a write that did not land.
func Refused(err error) bool {
	var r *Refusal
	return errors.As(err, &r)
}

// Record puts req's hand-back on its conversation in one write, the text and
// its time, which replace the ones before. A stay's hand-back carries in the
// same write the mark that names the open gctk:needs-review gate the
// conversation waits on, with the hand-back's time. It refuses, writing
// nothing, a hand-back with no words, a bead that is no conversation, and a
// stay's hand-back on a conversation that waits on no open stay gate, or on
// more than one. A bead the store holds no row for is a read that did not
// answer, as a bead the store cannot find is to the shell's readers of a bead
// named. Once the conversation reads closed, the
// hand-back is the visit's conclusion, so the comment that shows the visit on
// its subject's PR is drawn again, which never fails the record.
func (r *Recorder) Record(req Request) (Done, error) {
	conv := strings.TrimSpace(req.Conversation)
	switch {
	case conv == "":
		return Done{}, refuse("name the conversation the hand-back is recorded on")
	case strings.TrimSpace(req.Text) == "":
		return Done{}, refuse("the hand-back has no words, so nothing was recorded on %s; give the hand-back as it is posted", conv)
	}
	c, err := r.find(conv)
	if err != nil {
		return Done{}, err
	}
	if ok, err := isConversation(c); err != nil {
		return Done{}, err
	} else if !ok {
		return Done{}, refuse("%s is no conversation, and a hand-back is recorded on the conversation its sitting holds", conv)
	}
	var stayGate string
	if req.Stay {
		if stayGate, err = r.stayGate(c); err != nil {
			return Done{}, err
		}
	}
	done := Done{At: r.Now().UTC().Format(time.RFC3339), Gate: stayGate}
	w := r.Ledger.Write(conv)
	textKey.Set(w, req.Text)
	atKey.Set(w, done.At)
	if stayGate != "" {
		stayKey.Set(w, Stay{Gate: stayGate, At: done.At})
	}
	if err := r.Ledger.Commit(w); err != nil {
		return Done{}, fmt.Errorf("the store refused the hand-back on %s: %w", conv, err)
	}
	if after, err := r.find(conv); err == nil && after.Status() == "closed" {
		done.Closed = true
		done.Redraw = r.City.Script("pr-sitting-comment.sh", "refresh", "--sitting", conv).Failure()
	}
	return done, nil
}

// find is the conversation's record, closed or live, with every edge.
func (r *Recorder) find(conv string) (*ledger.Record, error) {
	rows, err := r.Ledger.Find(ledger.ByID(conv).WithClosed())
	if err != nil {
		return nil, fmt.Errorf("%s did not read: %w", conv, err)
	}
	for _, row := range rows {
		if row.ID == conv {
			return row, nil
		}
	}
	return nil, fmt.Errorf("the store holds no %s", conv)
}

// stayGate is the one open gctk:needs-review gate conversation c waits on,
// which its stay's promise filed.
func (r *Recorder) stayGate(c *ledger.Record) (string, error) {
	open, err := gate.WaitedOn(r.Ledger, c)
	if err != nil {
		return "", err
	}
	var ids []string
	for _, g := range open {
		if g.Type == gate.NeedsReview {
			ids = append(ids, g.ID)
		}
	}
	switch len(ids) {
	case 0:
		return "", refuse("%s waits on no open %s gate, so this hand-back begins no stay; record it once the stay's call has stayed, "+
			"or without --stay", c.ID, gate.NeedsReview)
	case 1:
		return ids[0], nil
	}
	return "", refuse("%s waits on more than one open %s gate (%s), and a stay waits for one piece at a time",
		c.ID, gate.NeedsReview, strings.Join(ids, ", "))
}

// isConversation reports whether c is a conversation: a task whose assignee
// one carries, with exactly one tracks edge ([conversation.Shape]), its issue
// type read in any case as the readers of a conversation read it.
func isConversation(c *ledger.Record) (bool, error) {
	if !conversation.IsCandidate(strings.ToLower(c.IssueType()), c.Assignee(), c.ID) {
		return false, nil
	}
	edges, err := c.Edges()
	if err != nil {
		return false, fmt.Errorf("%s's edges did not read: %w", c.ID, err)
	}
	shape := make([]conversation.Edge, 0, len(edges))
	for _, e := range edges {
		shape = append(shape, conversation.Edge{Type: e.Type, DependsOnID: e.ID})
	}
	_, _, ok := conversation.Shape(shape)
	return ok, nil
}
