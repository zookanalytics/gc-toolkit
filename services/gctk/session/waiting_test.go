package session

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/handback"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	tmuxfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/tmux/fake"
)

// The rows below take their fields from a city's store, read on 2026-12-28:
// a conversation a sitting held, in progress under its qualified alias, with
// the one tracks edge onto its subject and a blocks edge onto the gate of each
// earlier stay, every one closed, and those gates, of the stay's type, each
// awaiting the subject. The ids are replaced. The staying cases make the stay's
// own writes on that row (assets/scripts/converse-signoff.sh --stay): a gate
// filed with a blocks edge from the conversation, then the conversation left
// open under its alias. A hand-back is the write `gctk conversation handback`
// makes on the conversation, gc.handback and gc.handback_at in one update, its
// time as the city's store holds one. The hand-back a stay begins with is that
// write with --stay, whose update also carries the mark naming the stay's gate
// with the same time (handback.Recorder.Record).
const (
	sitAlias = "gc-toolkit/gc-toolkit.tk-c1"
	stayType = "gctk:needs-review"
	stayedAt = "2026-12-28T07:35:10Z"
	laterAt  = "2026-12-28T08:41:52Z"
)

func convRow(status string, gates ...string) fake.Bead {
	edges := []gcbd.Edge{{Type: "tracks", ID: "tk-s1"}}
	for _, g := range gates {
		edges = append(edges, gcbd.Edge{Type: "blocks", ID: g})
	}
	return fake.Bead{ID: "tk-c1", Title: "the subject's conversation", Status: status, IssueType: "task",
		Assignee: sitAlias, Edges: edges}
}

// withHandback is b with a hand-back recorded at at, which replaces the text
// and the time of the one before and leaves the stay's mark as it was.
func withHandback(b fake.Bead, at string) fake.Bead {
	md := maps.Clone(b.Metadata)
	if md == nil {
		md = map[string]string{}
	}
	md["gc.handback"] = "tk-s1 — the hand-back recorded at " + at
	md["gc.handback_at"] = at
	b.Metadata = md
	return b
}

// withStayHandback is b with the hand-back its stay on stayGate began with,
// recorded at at, and the mark that names it.
func withStayHandback(b fake.Bead, stayGate, at string) fake.Bead {
	b = withHandback(b, at)
	mark, err := json.Marshal(handback.Stay{Gate: stayGate, At: at})
	if err != nil {
		panic(err)
	}
	b.Metadata["gc.stay_handback"] = string(mark)
	return b
}

func gate(id, status string) fake.Bead {
	b := fake.Bead{ID: id, Title: "Back when the work is done", Status: status, IssueType: "gate",
		AwaitType: stayType, AwaitID: "tk-s1"}
	if status == "closed" {
		b.ClosedAt = "2026-12-28T06:56:21Z"
	}
	return b
}

// store holds the subject, two closed gates of earlier stays, and the rows
// given.
func store(rows ...fake.Bead) *fake.Store {
	s := fake.New()
	s.Put(fake.Bead{ID: "tk-s1", Title: "the subject", Status: "in_progress", IssueType: "task"})
	s.Put(gate("tk-g1", "closed"))
	s.Put(gate("tk-g2", "closed"))
	for _, r := range rows {
		s.Put(r)
	}
	return s
}

// The record decides who a sitting waits on. A conversation in progress under
// the sitting's alias is the sitting holding it, whatever its gates, so it
// waits on the operator. One left open while a gate of its own is open is a
// stay, so it waits on work, until the sitting records a hand-back after the
// one its stay began with, and then it waits on the operator. A stay with no
// mark of its hand-back, or with an earlier stay's mark, reads as one whose
// sitting has said nothing since. Any other reads neither: a stay whose gates
// have all closed and which the sitting has not taken up again, an edge onto a
// bead the store does not hold, a bead assigned to the alias that is no
// conversation, and an alias that holds none, whether its conversation was
// handed to the operator's queue or closed.
func TestReadSitting(t *testing.T) {
	notConv := convRow("in_progress")
	notConv.Edges = nil
	otherID := convRow("in_progress")
	otherID.ID = "tk-c2"
	handed := convRow("open")
	handed.Assignee = "human"
	fallback := convRow("in_progress", "tk-g1")
	fallback.Assignee = "gc-toolkit/gc-toolkit.c-tk-c1"
	for name, tc := range map[string]struct {
		alias string
		rows  []fake.Bead
		want  Sitting
	}{
		"held, its earlier stays' gates closed": {sitAlias, []fake.Bead{convRow("in_progress", "tk-g1", "tk-g2")}, Sitting{Conversation: "tk-c1", WaitingOn: WaitingOnOperator}},
		"held, by the c- fallback alias":        {"gc-toolkit/gc-toolkit.c-tk-c1", []fake.Bead{fallback}, Sitting{Conversation: "tk-c1", WaitingOn: WaitingOnOperator}},
		"held while a stay's gate is open, as when a stay stopped before its last write": {sitAlias,
			[]fake.Bead{convRow("in_progress", "tk-g1", "tk-g3"), gate("tk-g3", "open")}, Sitting{Conversation: "tk-c1", WaitingOn: WaitingOnOperator}},
		"staying":                   {sitAlias, []fake.Bead{convRow("open", "tk-g1", "tk-g2", "tk-g3"), gate("tk-g3", "open")}, Sitting{Conversation: "tk-c1", WaitingOn: WaitingOnWork}},
		"staying on its first gate": {sitAlias, []fake.Bead{convRow("open", "tk-g3"), gate("tk-g3", "open")}, Sitting{Conversation: "tk-c1", WaitingOn: WaitingOnWork}},
		"staying, with its stay's own hand-back": {sitAlias, []fake.Bead{withStayHandback(convRow("open", "tk-g3"), "tk-g3", stayedAt), gate("tk-g3", "open")},
			Sitting{Conversation: "tk-c1", WaitingOn: WaitingOnWork}},
		"staying, with a hand-back since its stay's own": {sitAlias,
			[]fake.Bead{withHandback(withStayHandback(convRow("open", "tk-g3"), "tk-g3", stayedAt), laterAt), gate("tk-g3", "open")},
			Sitting{Conversation: "tk-c1", WaitingOn: WaitingOnOperator}},
		"staying, with a hand-back and no mark of its stay's own": {sitAlias, []fake.Bead{withHandback(convRow("open", "tk-g3"), laterAt), gate("tk-g3", "open")},
			Sitting{Conversation: "tk-c1", WaitingOn: WaitingOnWork}},
		"staying, with an earlier stay's mark and a hand-back since": {sitAlias,
			[]fake.Bead{withHandback(withStayHandback(convRow("open", "tk-g1", "tk-g3"), "tk-g1", stayedAt), laterAt), gate("tk-g3", "open")},
			Sitting{Conversation: "tk-c1", WaitingOn: WaitingOnWork}},
		"its stay's work back, with a hand-back since its stay's own": {sitAlias,
			[]fake.Bead{withHandback(withStayHandback(convRow("open", "tk-g3"), "tk-g3", stayedAt), laterAt), gate("tk-g3", "closed")},
			Sitting{Conversation: "tk-c1"}},
		"its stay's work back, not taken up yet": {sitAlias, []fake.Bead{convRow("open", "tk-g1", "tk-g2", "tk-g3"), gate("tk-g3", "closed")},
			Sitting{Conversation: "tk-c1"}},
		"open with an edge onto a bead the store does not hold": {sitAlias, []fake.Bead{convRow("open", "xx-g9")}, Sitting{Conversation: "tk-c1"}},
		"open with no edge of its own":                          {sitAlias, []fake.Bead{convRow("open")}, Sitting{Conversation: "tk-c1"}},
		"a bead with no subject assigned to the alias":          {sitAlias, []fake.Bead{notConv}, Sitting{}},
		"a conversation whose id the alias does not name":       {sitAlias, []fake.Bead{otherID}, Sitting{}},
		"handed back to the operator's queue":                   {sitAlias, []fake.Bead{handed}, Sitting{}},
		"closed":                                                {sitAlias, []fake.Bead{convRow("closed", "tk-g1")}, Sitting{}},
		"no alias":                                              {"", []fake.Bead{convRow("in_progress")}, Sitting{}},
	} {
		got, err := ReadSitting(ledger.New(store(tc.rows...)), tc.alias)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%s: ReadSitting = %+v, want %+v", name, got, tc.want)
		}
	}
}

// The read is the listing of the beads assigned to the alias, open or in
// progress, and, for an open conversation alone, one listing of the beads its
// blocks edges name, closed ones among them. No alias reads nothing.
func TestReadSittingReads(t *testing.T) {
	for name, tc := range map[string]struct {
		alias string
		rows  []fake.Bead
		want  []gcbd.Query
	}{
		"held": {sitAlias, []fake.Bead{convRow("in_progress", "tk-g1", "tk-g2")},
			[]gcbd.Query{{Assignee: sitAlias, Statuses: []string{"open", "in_progress"}}}},
		"open": {sitAlias, []fake.Bead{convRow("open", "tk-g1", "tk-g3"), gate("tk-g3", "open")},
			[]gcbd.Query{{Assignee: sitAlias, Statuses: []string{"open", "in_progress"}}, {IDs: []string{"tk-g1", "tk-g3"}, Closed: true}}},
		"none":     {sitAlias, nil, []gcbd.Query{{Assignee: sitAlias, Statuses: []string{"open", "in_progress"}}}},
		"no alias": {"", []fake.Bead{convRow("in_progress")}, nil},
	} {
		s := store(tc.rows...)
		if _, err := ReadSitting(ledger.New(s), tc.alias); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := s.Finds(); !slices.EqualFunc(got, tc.want, sameQuery) {
			t.Errorf("%s: the reads were %+v, want %+v", name, got, tc.want)
		}
	}
}

func sameQuery(a, b gcbd.Query) bool {
	return slices.Equal(a.IDs, b.IDs) && a.Assignee == b.Assignee && slices.Equal(a.Statuses, b.Statuses) &&
		a.Closed == b.Closed && a.Listed == b.Listed && a.Every == b.Every && a.Type == b.Type
}

// A read that fails, of the alias's beads or of a conversation's waits, is no
// answer, and neither is an alias that two conversations read as assigned to.
func TestReadSittingErrors(t *testing.T) {
	s := store(convRow("in_progress"))
	s.FindErr = &gcbd.ReadError{Reason: "the store did not answer"}
	if _, err := ReadSitting(ledger.New(s), sitAlias); err == nil {
		t.Error("a listing that fails gave an answer")
	}

	s = store(convRow("open", "tk-g3"), gate("tk-g3", "open"))
	s.OnFind = func(q gcbd.Query) {
		if len(q.IDs) > 0 {
			s.FindErr = &gcbd.ReadError{Reason: "the store did not answer"}
		}
	}
	if _, err := ReadSitting(ledger.New(s), sitAlias); err == nil {
		t.Error("a read of the conversation's waits that fails gave an answer")
	}

	twin := convRow("in_progress")
	twin.ID = "c-tk-c1"
	twin.Assignee = "gc-toolkit/gc-toolkit.c-tk-c1"
	both := convRow("in_progress")
	both.Assignee = twin.Assignee
	_, err := ReadSitting(ledger.New(store(both, twin)), twin.Assignee)
	if err == nil || !strings.Contains(err.Error(), "c-tk-c1, tk-c1 are each assigned to") {
		t.Errorf("two conversations under one alias gave %v, want an error naming both", err)
	}
}

// Mark sets the option to what the record reads, and removes it when the record
// reads neither or the read fails, whatever the session held before, so the
// option never says more than the record. A stay reads work until its sitting
// records a hand-back after the one the stay began with, and operator from then
// on, its title losing the lead a stay gives it. Mark writes nothing else, so a
// fresh session, as after a restart, reads the same.
func TestMark(t *testing.T) {
	ctx := context.Background()
	stayGate := gate("tk-g3", "open")
	staying := withStayHandback(convRow("open", "tk-g3"), "tk-g3", stayedAt)
	later := withHandback(staying, laterAt)
	for name, tc := range map[string]struct {
		rows    []fake.Bead
		before  map[string]string
		want    string
		readErr bool
	}{
		"held":                   {[]fake.Bead{convRow("in_progress")}, nil, WaitingOnOperator, false},
		"staying, after holding": {[]fake.Bead{staying, stayGate}, map[string]string{WaitingOnOption: WaitingOnOperator}, WaitingOnWork, false},
		"staying, with a hand-back since its stay's own": {[]fake.Bead{later, stayGate},
			map[string]string{WaitingOnOption: WaitingOnWork}, WaitingOnOperator, false},
		"staying, with a hand-back since its stay's own, on a fresh session as after a restart": {[]fake.Bead{later, stayGate},
			nil, WaitingOnOperator, false},
		"staying, on a fresh session as after a restart": {[]fake.Bead{staying, stayGate}, nil, WaitingOnWork, false},
		"back, after staying": {[]fake.Bead{later, gate("tk-g3", "closed")},
			map[string]string{WaitingOnOption: WaitingOnOperator}, "", false},
		"taken up again, after staying": {[]fake.Bead{withHandback(convRow("in_progress", "tk-g3"), laterAt), gate("tk-g3", "closed")},
			map[string]string{WaitingOnOption: WaitingOnWork}, WaitingOnOperator, false},
		"closed, after holding":     {[]fake.Bead{convRow("closed")}, map[string]string{WaitingOnOption: WaitingOnOperator}, "", false},
		"a read that fails":         {nil, map[string]string{WaitingOnOption: WaitingOnWork}, "", true},
		"another option left alone": {[]fake.Bead{convRow("in_progress")}, map[string]string{"@other": "x"}, WaitingOnOperator, false},
	} {
		s := store(tc.rows...)
		if tc.readErr {
			s.FindErr = &gcbd.ReadError{Reason: "the store did not answer"}
		}
		sess := tmuxfake.New(tc.before)
		m, err := Mark(ctx, opener(s, nil), sitAlias, sess)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		got, held := sess.Option(WaitingOnOption)
		if got != tc.want || held != (tc.want != "") || m.WaitingOn != tc.want {
			t.Errorf("%s: the option reads %q (held %v) and Mark says %q, want %q", name, got, held, m.WaitingOn, tc.want)
		}
		if (m.ReadErr != nil) != tc.readErr {
			t.Errorf("%s: the read's error is %v, want one: %v", name, m.ReadErr, tc.readErr)
		}
		if v, _ := sess.Option("@other"); tc.before["@other"] != "" && v != tc.before["@other"] {
			t.Errorf("%s: @other reads %q, want it left as %q", name, v, tc.before["@other"])
		}
		if sess.Writes() != 1 {
			t.Errorf("%s: Mark asked for %d writes, want 1", name, sess.Writes())
		}
	}

	sess := tmuxfake.New(map[string]string{WaitingOnOption: WaitingOnWork})
	m, err := Mark(ctx, opener(store(convRow("in_progress")), &gcbd.ReadError{Reason: "gc bd where named no store"}), sitAlias, sess)
	if _, held := sess.Option(WaitingOnOption); err != nil || held || m.ReadErr == nil {
		t.Errorf("a store that does not open gave %+v, %v, the option held %v; want it removed and the read's error", m, err, held)
	}

	// The write has a bound of its own, so a read that ran out of time still
	// removes the option.
	late, cancel := context.WithDeadline(ctx, time.Now().Add(-time.Second))
	defer cancel()
	sess = tmuxfake.New(map[string]string{WaitingOnOption: WaitingOnWork})
	m, err = Mark(late, opener(store(staying, stayGate), late.Err()), sitAlias, sess)
	if _, held := sess.Option(WaitingOnOption); err != nil || held || m.ReadErr == nil {
		t.Errorf("a read that ran out of time gave %+v, %v, the option held %v; want it removed and the read's error", m, err, held)
	}

	// A read after one that failed reads what the record reads, as any other
	// does.
	s := store(later, stayGate)
	sess = tmuxfake.New(map[string]string{WaitingOnOption: WaitingOnOperator})
	m, err = Mark(ctx, opener(s, &gcbd.ReadError{Reason: "the store did not answer"}), sitAlias, sess)
	if err != nil || m.ReadErr == nil {
		t.Errorf("a read that fails, after a hand-back since the stay, gave %+v, %v; want the read's error", m, err)
	}
	m, err = Mark(ctx, opener(s, nil), sitAlias, sess)
	if got, _ := sess.Option(WaitingOnOption); err != nil || got != WaitingOnOperator || m.WaitingOn != WaitingOnOperator {
		t.Errorf("the read after one that failed, with a hand-back since the stay, gave %+v, %v, the option %q; want %q",
			m, err, got, WaitingOnOperator)
	}

	sess = tmuxfake.New(nil)
	sess.Err = errors.New("tmux set-option failed: no server running")
	m, err = Mark(ctx, opener(store(convRow("in_progress")), nil), sitAlias, sess)
	if err == nil || m.WaitingOn != WaitingOnOperator || sess.Writes() != 1 {
		t.Errorf("a write that fails gave %+v, %v after %d writes; want what was read, the write's error, and no write after it", m, err, sess.Writes())
	}
}

// opener opens s, or fails with err when it is set.
func opener(s *fake.Store, err error) func(context.Context) (*ledger.Ledger, error) {
	return func(context.Context) (*ledger.Ledger, error) {
		if err != nil {
			return nil, err
		}
		return ledger.New(s), nil
	}
}
