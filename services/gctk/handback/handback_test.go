package handback

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/gate"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// held is the alias the conversation tk-c's sitting goes by.
const held = "gc-toolkit/gc-toolkit.tk-c"

// city records each script it is asked to run and answers each with res.
type city struct {
	calls [][]string
	res   gascity.Result
}

func (c *city) Script(name string, args ...string) gascity.Result {
	c.calls = append(c.calls, append([]string{name}, args...))
	return c.res
}

func tracks(id string) gcbd.Edge { return gcbd.Edge{Type: "tracks", ID: id} }

func blocks(id string) gcbd.Edge { return gcbd.Edge{Type: gcbd.EdgeBlocks, ID: id, Status: "open"} }

// newStore holds the conversation tk-c about tk-s, open under its sitting's
// alias and waiting on the stay gate tk-g for the work tk-w.
func newStore() *fake.Store {
	s := fake.New()
	s.IDPrefix = "tk"
	s.Put(fake.Bead{ID: "tk-s", Title: "the subject", Status: "open", IssueType: "task"})
	s.Put(fake.Bead{ID: "tk-w", Title: "the work", Status: "open", IssueType: "task"})
	s.Put(fake.Bead{ID: "tk-g", Title: gate.Title("tk-w"), Status: "open", IssueType: "gate",
		AwaitType: gate.NeedsReview, AwaitID: "tk-w"})
	s.Put(fake.Bead{ID: "tk-c", Title: "the conversation", Status: "open", IssueType: "task", Assignee: held,
		Edges: []gcbd.Edge{tracks("tk-s"), blocks("tk-g")}})
	return s
}

// clock answers each call with the next time, a minute apart from 10:00:00Z.
func clock() func() time.Time {
	t := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	return func() time.Time {
		t = t.Add(time.Minute)
		return t
	}
}

func recorder(s *fake.Store, c *city) *Recorder {
	return &Recorder{Ledger: ledger.New(s), City: c, Now: clock()}
}

func stored(t *testing.T, s *fake.Store) Handback {
	t.Helper()
	recs, err := ledger.New(s).Find(ledger.ByID("tk-c").WithClosed())
	if err != nil || len(recs) != 1 {
		t.Fatalf("read tk-c: %v %v", recs, err)
	}
	return Of(recs[0])
}

func TestSinceStay(t *testing.T) {
	mark := Stay{Gate: "tk-g", At: "2026-12-30T10:01:00Z"}
	for _, c := range []struct {
		name string
		h    Handback
		open []string
		want bool
	}{
		{"no mark", Handback{At: "2026-12-30T10:05:00Z"}, []string{"tk-g"}, false},
		{"the stay's own hand-back is the latest", Handback{At: mark.At, Stay: mark}, []string{"tk-g"}, false},
		{"a later hand-back", Handback{At: "2026-12-30T10:02:00Z", Stay: mark}, []string{"tk-g"}, true},
		{"a later hand-back while the stay waits on more than its gate", Handback{At: "2026-12-30T10:02:00Z", Stay: mark},
			[]string{"tk-w", "tk-g"}, true},
		{"a mark on a gate that has closed", Handback{At: "2026-12-30T10:02:00Z", Stay: mark}, nil, false},
		{"a mark an earlier stay left, on a gate it no longer waits on", Handback{At: "2026-12-30T10:02:00Z", Stay: mark},
			[]string{"tk-g2"}, false},
		{"a second stay moved the mark to its own hand-back",
			Handback{At: "2026-12-30T10:09:00Z", Stay: Stay{Gate: "tk-g", At: "2026-12-30T10:09:00Z"}}, []string{"tk-g"}, false},
		{"a hand-back time that does not parse", Handback{At: "yesterday", Stay: mark}, []string{"tk-g"}, false},
		{"a mark time that does not parse", Handback{At: "2026-12-30T10:02:00Z", Stay: Stay{Gate: "tk-g", At: "x"}},
			[]string{"tk-g"}, false},
	} {
		if got := c.h.SinceStay(c.open); got != c.want {
			t.Errorf("%s: SinceStay(%v) = %v, want %v", c.name, c.open, got, c.want)
		}
	}
}

func TestRecordWritesTheHandBackAndItsTimeInOneWrite(t *testing.T) {
	s, c := newStore(), &city{}
	text := "tk-s — the label\n\nWhere it stands.\n\n**Decision**: the change."
	done, err := recorder(s, c).Record(Request{Conversation: "tk-c", Text: text})
	if err != nil {
		t.Fatal(err)
	}
	if done.At != "2026-12-30T10:01:00Z" || done.Gate != "" || done.Closed {
		t.Errorf("Record = %+v, want a plain hand-back recorded at 10:01:00Z", done)
	}
	writes := s.Writes()
	if len(writes) != 1 || writes[0].ID != "tk-c" {
		t.Fatalf("writes = %+v, want one update of tk-c", writes)
	}
	want := []string{"--set-metadata", "gc.handback=" + text, "--set-metadata", "gc.handback_at=2026-12-30T10:01:00Z"}
	if !slices.Equal(writes[0].Args, want) {
		t.Errorf("the write's args = %q, want %q", writes[0].Args, want)
	}
	if got := stored(t, s); got.Text != text || got.At != done.At || got.Stay != (Stay{}) {
		t.Errorf("the record reads %+v", got)
	}
	if len(c.calls) != 0 {
		t.Errorf("an open conversation's hand-back ran %v", c.calls)
	}
}

func TestRecordReplacesTheHandBackBefore(t *testing.T) {
	s := newStore()
	r := recorder(s, &city{})
	for _, text := range []string{"first", "second"} {
		if _, err := r.Record(Request{Conversation: "tk-c", Text: text}); err != nil {
			t.Fatal(err)
		}
	}
	if got := stored(t, s); got.Text != "second" || got.At != "2026-12-30T10:02:00Z" {
		t.Errorf("the record reads %+v, want the second hand-back at 10:02:00Z", got)
	}
}

func TestAStaysHandBackMarksItsGateInTheSameWrite(t *testing.T) {
	s := newStore()
	done, err := recorder(s, &city{}).Record(Request{Conversation: "tk-c", Text: "staying", Stay: true})
	if err != nil {
		t.Fatal(err)
	}
	if done.Gate != "tk-g" {
		t.Errorf("Record = %+v, want the mark on tk-g", done)
	}
	writes := s.Writes()
	if len(writes) != 1 {
		t.Fatalf("writes = %+v, want one", writes)
	}
	var mark string
	for i, a := range writes[0].Args {
		if a == "--set-metadata" && strings.HasPrefix(writes[0].Args[i+1], "gc.stay_handback=") {
			mark = strings.TrimPrefix(writes[0].Args[i+1], "gc.stay_handback=")
		}
	}
	var got Stay
	if err := json.Unmarshal([]byte(mark), &got); err != nil || got != (Stay{Gate: "tk-g", At: done.At}) {
		t.Errorf("the write's mark = %q (%v), want tk-g at %s", mark, err, done.At)
	}
	h := stored(t, s)
	if h.Stay != (Stay{Gate: "tk-g", At: done.At}) || h.At != done.At {
		t.Errorf("the record reads %+v", h)
	}
	if h.SinceStay([]string{"tk-g"}) {
		t.Error("the stay's own hand-back reads as one since the stay's")
	}
}

func TestALaterHandBackKeepsTheMarkAndASecondStayMovesIt(t *testing.T) {
	s := newStore()
	r := recorder(s, &city{})
	if _, err := r.Record(Request{Conversation: "tk-c", Text: "staying", Stay: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Record(Request{Conversation: "tk-c", Text: "a decision for you"}); err != nil {
		t.Fatal(err)
	}
	h := stored(t, s)
	if h.Stay.At != "2026-12-30T10:01:00Z" || !h.SinceStay([]string{"tk-g"}) {
		t.Errorf("after a later hand-back the record reads %+v, want the stay's mark kept and a hand-back since", h)
	}
	if _, err := r.Record(Request{Conversation: "tk-c", Text: "staying again", Stay: true}); err != nil {
		t.Fatal(err)
	}
	h = stored(t, s)
	if h.Stay != (Stay{Gate: "tk-g", At: "2026-12-30T10:03:00Z"}) || h.SinceStay([]string{"tk-g"}) {
		t.Errorf("after a second stay on the gate it keeps, the record reads %+v, want the mark on its hand-back", h)
	}
}

func TestRecordRefusesWritingNothing(t *testing.T) {
	for _, c := range []struct {
		name string
		edit func(*fake.Store)
		req  Request
		want string
	}{
		{"a hand-back with no words", nil, Request{Conversation: "tk-c", Text: " \n\t"}, "no words"},
		{"no conversation named", nil, Request{Text: "x"}, "name the conversation"},
		{"a bead that is no conversation", nil, Request{Conversation: "tk-w", Text: "x"}, "no conversation"},
		{"a conversation with no subject", func(s *fake.Store) {
			s.Put(fake.Bead{ID: "tk-c", Status: "open", IssueType: "task", Assignee: held, Edges: []gcbd.Edge{blocks("tk-g")}})
		}, Request{Conversation: "tk-c", Text: "x"}, "no conversation"},
		{"a stay's hand-back with no stay gate", func(s *fake.Store) {
			s.Put(fake.Bead{ID: "tk-c", Status: "open", IssueType: "task", Assignee: held, Edges: []gcbd.Edge{tracks("tk-s")}})
		}, Request{Conversation: "tk-c", Text: "x", Stay: true}, "waits on no open gctk:needs-review gate"},
		{"a stay's hand-back whose gate has closed", func(s *fake.Store) {
			s.Put(fake.Bead{ID: "tk-g", Status: "closed", IssueType: "gate", AwaitType: gate.NeedsReview, AwaitID: "tk-w"})
		}, Request{Conversation: "tk-c", Text: "x", Stay: true}, "waits on no open"},
		{"a stay's hand-back on a conversation with two stay gates", func(s *fake.Store) {
			s.Put(fake.Bead{ID: "tk-g2", Status: "open", IssueType: "gate", AwaitType: gate.NeedsReview, AwaitID: "tk-s"})
			s.Put(fake.Bead{ID: "tk-c", Status: "open", IssueType: "task", Assignee: held,
				Edges: []gcbd.Edge{tracks("tk-s"), blocks("tk-g"), blocks("tk-g2")}})
		}, Request{Conversation: "tk-c", Text: "x", Stay: true}, "more than one"},
	} {
		s := newStore()
		if c.edit != nil {
			c.edit(s)
		}
		_, err := recorder(s, &city{}).Record(c.req)
		if !Refused(err) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: Record = %v, want a refusal that says %q", c.name, err, c.want)
		}
		if w := s.Writes(); len(w) != 0 {
			t.Errorf("%s: a refused record wrote %+v", c.name, w)
		}
	}
}

// A bead the store holds no row for did not read, and nothing is written.
func TestABeadTheStoreDoesNotHoldIsNoRefusal(t *testing.T) {
	s := newStore()
	_, err := recorder(s, &city{}).Record(Request{Conversation: "tk-none", Text: "x"})
	if err == nil || Refused(err) || !strings.Contains(err.Error(), "holds no tk-none") {
		t.Errorf("Record = %v, want a read that names tk-none as missing", err)
	}
	if w := s.Writes(); len(w) != 0 {
		t.Errorf("a record on a missing bead wrote %+v", w)
	}
}

func TestAStoreThatRefusesTheWriteIsNoRefusal(t *testing.T) {
	s := newStore()
	s.UpdateErr = errors.New("the server went away")
	_, err := recorder(s, &city{}).Record(Request{Conversation: "tk-c", Text: "x"})
	if err == nil || Refused(err) {
		t.Errorf("Record = %v, want a write that did not land", err)
	}
}

func TestAHandBackOnAClosedConversationDrawsTheVisitsCommentAgain(t *testing.T) {
	s := newStore()
	s.Put(fake.Bead{ID: "tk-c", Status: "closed", IssueType: "task", Assignee: held, Edges: []gcbd.Edge{tracks("tk-s")}})
	c := &city{}
	done, err := recorder(s, c).Record(Request{Conversation: "tk-c", Text: "the conclusion"})
	if err != nil {
		t.Fatal(err)
	}
	if !done.Closed || done.Redraw != "" {
		t.Errorf("Record = %+v, want a closed conversation's conclusion drawn", done)
	}
	if want := [][]string{{"pr-sitting-comment.sh", "refresh", "--sitting", "tk-c"}}; len(c.calls) != 1 || !slices.Equal(c.calls[0], want[0]) {
		t.Errorf("scripts run = %v, want %v", c.calls, want)
	}
	c.res = gascity.Result{Code: 1, Output: "gh did not answer"}
	done, err = recorder(s, c).Record(Request{Conversation: "tk-c", Text: "the conclusion, again"})
	if err != nil || done.Redraw == "" || stored(t, s).Text != "the conclusion, again" {
		t.Errorf("a redraw that failed: Record = %+v, %v, want the hand-back recorded and the failure said", done, err)
	}
}

func TestReadAnswersEachBeadNamed(t *testing.T) {
	s := newStore()
	s.Put(fake.Bead{ID: "tk-c2", Status: "closed", IssueType: "task", Assignee: "human",
		Metadata: map[string]string{"gc.handback": "the last words", "gc.handback_at": "2026-12-29T09:00:00Z",
			"gc.stay_handback": `{"gate":"tk-g9","at":"2026-12-29T08:00:00Z"}`}})
	got, err := Read(ledger.New(s), "tk-c", "tk-c2")
	if err != nil {
		t.Fatal(err)
	}
	if got["tk-c"] != (Handback{}) {
		t.Errorf("a conversation with no hand-back reads %+v", got["tk-c"])
	}
	want := Handback{Text: "the last words", At: "2026-12-29T09:00:00Z", Stay: Stay{Gate: "tk-g9", At: "2026-12-29T08:00:00Z"}}
	if got["tk-c2"] != want {
		t.Errorf("tk-c2 reads %+v, want %+v", got["tk-c2"], want)
	}
	if _, err := Read(ledger.New(s), "tk-c", "tk-none"); err == nil || !strings.Contains(err.Error(), "holds no tk-none") {
		t.Errorf("Read of a bead the store does not hold = %v, want an error that names it", err)
	}
}

func TestAMarkThatDoesNotDecodeReadsAsNone(t *testing.T) {
	s := newStore()
	s.Put(fake.Bead{ID: "tk-c", Status: "open", IssueType: "task", Assignee: held,
		Metadata: map[string]string{"gc.handback": "x", "gc.handback_at": "2026-12-30T10:00:00Z", "gc.stay_handback": "tk-g"}})
	if got := stored(t, s); got.Text != "x" || got.Stay != (Stay{}) {
		t.Errorf("Of = %+v, want the text with no mark", got)
	}
}
