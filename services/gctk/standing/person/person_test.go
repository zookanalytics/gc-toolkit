package person

import (
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/handback"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

func task(id string) Blocker { return Blocker{ID: id, Status: "open", IssueType: "task"} }

func decision(id string) Blocker {
	return Blocker{ID: id, Title: "decide " + id, Status: "open", IssueType: "decision"}
}

// keyed is b with the record a store's read gives of it, carrying md.
func keyed(b Blocker, md map[string]string) Blocker {
	s := fake.New()
	s.Put(fake.Bead{ID: b.ID, Status: b.Status, IssueType: b.IssueType, Metadata: md})
	recs, err := ledger.New(s).Find(ledger.ByID(b.ID).WithClosed())
	if err != nil || len(recs) != 1 {
		panic("the store's fake did not serve " + b.ID)
	}
	b.Record = recs[0]
	return b
}

func closed(b Blocker) Blocker {
	b.Status = "closed"
	return b
}

// A bead is a human gate only when it is a gate whose await type is human: a
// gate of another await type, or of none, as park's gate declares, is not one,
// and neither is a task. The issue type reads in any case.
func TestIsHumanGate(t *testing.T) {
	for _, tc := range []struct {
		issueType, awaitType string
		want                 bool
	}{
		{"gate", "human", true},
		{"Gate", "human", true},
		{"gate", "", false},
		{"gate", "timer", false},
		{"task", "human", false},
	} {
		if got := IsHumanGate(tc.issueType, tc.awaitType); got != tc.want {
			t.Errorf("IsHumanGate(%q, %q) = %v, want %v", tc.issueType, tc.awaitType, got, tc.want)
		}
	}
}

// Only a person clears a live decision, a bead in the operator's queue and a
// live bead that carries bd's human label, whatever its route or assignee, and
// never a human gate, which the human-gate rule counts on its own.
func TestClears(t *testing.T) {
	for _, tc := range []struct {
		name string
		b    Blocker
		want bool
	}{
		{"a decision", Blocker{ID: "d", Status: "open", IssueType: "decision"}, true},
		{"a decision in any case", Blocker{ID: "d", Status: "open", IssueType: "Decision"}, true},
		{"a decision in progress", Blocker{ID: "d", Status: "IN_PROGRESS", IssueType: "decision"}, true},
		{"a decision with no status", Blocker{ID: "d", IssueType: "decision"}, true},
		{"closed", Blocker{ID: "d", Status: "closed", IssueType: "decision"}, false},
		{"closed in any case", Blocker{ID: "d", Status: "Closed", IssueType: "decision"}, false},
		{"a task", Blocker{ID: "d", Status: "open", IssueType: "task"}, false},
		{"routed to a pool", keyed(Blocker{ID: "d", Status: "open"}, map[string]string{"gc.routed_to": "gc-toolkit/gc-toolkit.polecat"}), false},
		{"routed to human", keyed(Blocker{ID: "d", Status: "open", IssueType: "task"}, map[string]string{"gc.routed_to": "human"}), false},
		{"a human gate", Blocker{ID: "g", Status: "open", IssueType: "gate", AwaitType: "human"}, false},
		{"a timer gate", Blocker{ID: "g", Status: "open", IssueType: "gate", AwaitType: "timer"}, false},
		{"a bug in your queue", Blocker{ID: "b", Status: "open", IssueType: "bug", Assignee: "human"}, true},
		{"an epic in your queue", Blocker{ID: "e", Status: "open", IssueType: "epic", Assignee: "human"}, true},
		{"a human gate in your queue", Blocker{ID: "g", Status: "open", IssueType: "gate", AwaitType: "human", Assignee: "human"}, false},
		{"closed in your queue", Blocker{ID: "b", Status: "closed", IssueType: "bug", Assignee: "human"}, false},
		{"assigned to an agent", Blocker{ID: "b", Status: "open", IssueType: "bug", Assignee: "gc-toolkit.mechanik"}, false},
		{"labeled human", Blocker{ID: "b", Status: "open", IssueType: "bug", Labels: []string{"human"}}, true},
		{"labeled human and routed to a pool", keyed(Blocker{ID: "b", Status: "open", IssueType: "task", Labels: []string{"later", "human"}},
			map[string]string{"gc.routed_to": "gc-toolkit/gc-toolkit.polecat"}), true},
		{"labeled human and assigned to an agent", Blocker{ID: "b", Status: "open", IssueType: "bug", Assignee: "gc-toolkit.mechanik",
			Labels: []string{"human"}}, true},
		{"labeled Human, which is not bd's label", Blocker{ID: "b", Status: "open", IssueType: "bug", Labels: []string{"Human"}}, false},
		{"closed and labeled human", Blocker{ID: "b", Status: "closed", IssueType: "bug", Labels: []string{"human"}}, false},
		{"a human gate labeled human", Blocker{ID: "g", Status: "open", IssueType: "gate", AwaitType: "human", Labels: []string{"human"}}, false},
		{"a merge anchor waiting on a review", keyed(Blocker{ID: "b", Title: "pr b", Status: "open", IssueType: "task"},
			map[string]string{"merge_result": "pull_request_pending"}), false},
	} {
		if got := Clears(tc.b); got != tc.want {
			t.Errorf("%s: Clears(%+v) = %v, want %v", tc.name, tc.b, got, tc.want)
		}
	}
}

// Stays reads a bead by its own row and its own edges alone: a closed decision
// stays for nothing, and a task that is no conversation never stays.
func TestStays(t *testing.T) {
	for _, tc := range []struct {
		name string
		b    Blocker
		own  []Blocker
		want bool
	}{
		{"an open decision with open work", decision("d"), []Blocker{task("w")}, true},
		{"a decision of any case", Blocker{ID: "d", Status: "open", IssueType: "Decision"}, []Blocker{task("w")}, true},
		{"a closed decision", closed(decision("d")), []Blocker{task("w")}, false},
		{"a decision with no edge", decision("d"), nil, false},
		{"a decision whose gate is of any case", decision("d"), []Blocker{{ID: "g", Status: "open", IssueType: "Gate"}}, false},
		{"a task that is no conversation", task("t"), []Blocker{task("w")}, false},
	} {
		if got := Stays(tc.b, tc.own); got != tc.want {
			t.Errorf("%s: Stays = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// staying is the conversation c, open under its sitting's alias, as its stay
// leaves it, with the hand-back h recorded on it.
func staying(h handback.Handback) Blocker {
	return Blocker{ID: "c", Status: "open", IssueType: "task", Assignee: "gc-toolkit/gc-toolkit.c", Handback: h}
}

// A conversation its sitting stays in is the operator's move once its sitting
// has recorded a hand-back since the one its stay began with, and stays
// otherwise: with the stay's own hand-back the latest, with no mark at all, and
// with a mark an earlier stay left on a gate it no longer waits on.
func TestAStayWithALaterHandBackIsAPersonsMove(t *testing.T) {
	mark := handback.Stay{Gate: "g", At: "2026-12-30T10:00:00Z"}
	gate := Blocker{ID: "g", Status: "open", IssueType: "gate", AwaitType: "gctk:needs-review"}
	for _, tc := range []struct {
		name   string
		b      Blocker
		own    []Blocker
		stays  bool
		handed bool
	}{
		{"the stay's own hand-back is the latest", staying(handback.Handback{At: mark.At, Stay: mark}), []Blocker{gate}, true, false},
		{"a hand-back since the stay's", staying(handback.Handback{At: "2026-12-30T10:05:00Z", Stay: mark}), []Blocker{gate}, false, true},
		{"no mark", staying(handback.Handback{At: "2026-12-30T10:05:00Z"}), []Blocker{gate}, true, false},
		{"a mark an earlier stay left", staying(handback.Handback{At: "2026-12-30T10:05:00Z", Stay: handback.Stay{Gate: "g0", At: mark.At}}),
			[]Blocker{gate}, true, false},
		{"its stay's gate has closed", staying(handback.Handback{At: "2026-12-30T10:05:00Z", Stay: mark}), []Blocker{closed(gate)}, false, false},
		{"a sitting that holds it in progress", func() Blocker {
			b := staying(handback.Handback{At: "2026-12-30T10:05:00Z", Stay: mark})
			b.Status = "in_progress"
			return b
		}(), []Blocker{gate}, false, false},
	} {
		if got := Stays(tc.b, tc.own); got != tc.stays {
			t.Errorf("%s: Stays = %v, want %v", tc.name, got, tc.stays)
		}
		if got := HandedBackSince(tc.b, tc.own); got != tc.handed {
			t.Errorf("%s: HandedBackSince = %v, want %v", tc.name, got, tc.handed)
		}
		if tc.handed && !Clears(tc.b) {
			t.Errorf("%s: a conversation the operator owes a move on does not read as a person's", tc.name)
		}
	}
}
