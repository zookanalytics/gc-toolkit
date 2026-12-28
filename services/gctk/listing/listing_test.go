package listing

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/prstatus"
	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
)

func parent(p string) gcbd.Edge  { return gcbd.Edge{Type: gcbd.EdgeParentChild, ID: p} }
func blocks(id string) gcbd.Edge { return gcbd.Edge{Type: gcbd.EdgeBlocks, ID: id} }

// rig is a small store: an epic with a story, a landed Delivery under it with
// a closed story of its own, a story held by an open human gate, a run that
// works the story, a review child, and a closed bead the gate's question
// waited on.
func rig() *fake.Store {
	s := fake.New()
	for _, b := range []fake.Bead{
		{ID: "tk-e", Title: "Epic", Status: "open", IssueType: "epic", Priority: 1, CreatedAt: "2026-01-01T00:00:00Z",
			Metadata: map[string]string{"epic_hypothesis": "it works", "epic_handle": "the board", "epic_ruling": "continue"}},
		{ID: "tk-e.1", Title: "Delivery: one", Status: "closed", IssueType: "epic", Description: "Aim: land one",
			Edges: []gcbd.Edge{parent("tk-e")}},
		{ID: "tk-e.1.1", Title: "story under the delivery", Status: "closed", IssueType: "task",
			Metadata: map[string]string{"gc.work_outcome": "shipped"}, Edges: []gcbd.Edge{parent("tk-e.1")}},
		{ID: "tk-e.2", Title: "story", Status: "open", IssueType: "task", Priority: 2, Labels: []string{"hold:mayor"},
			Metadata: map[string]string{"merge_result": "pull_request", "pr_number": "12", "pr_url": "https://example.test/pull/12",
				"gc.routed_to": "gc-toolkit/gc-toolkit.polecat"},
			Edges: []gcbd.Edge{parent("tk-e"), blocks("tk-q")}},
		{ID: "tk-q", Title: "which way?", Status: "open", IssueType: "gate", AwaitType: "human", Assignee: "human",
			Description: "which way?\nthe whole question", Edges: []gcbd.Edge{blocks("tk-old")}},
		{ID: "tk-old", Title: "an old answer", Status: "closed", IssueType: "task", ClosedAt: "2026-01-02T00:00:00Z"},
		{ID: "tk-review", Title: "review", Status: "open", IssueType: "task", Metadata: map[string]string{"anchor_bead": "tk-e.2"}},
		{ID: "tk-ask", Title: "routed to a person", Status: "open", IssueType: "task", Metadata: map[string]string{"gc.routed_to": "human"}},
		{ID: "tk-decide", Title: "which rig owns it?", Status: "open", IssueType: "decision"},
		{ID: "tk-root", Title: "mol-polecat-work", Status: "open", IssueType: "task",
			Metadata: map[string]string{"gc.kind": "workflow", "gc.formula_contract": "graph.v2", "gc.input_convoy_id": "tk-cv"}},
		{ID: "tk-step", Title: "Implement the solution", Status: "open", IssueType: "task",
			Metadata: map[string]string{"gc.root_bead_id": "tk-root", "gc.step_ref": "mol-polecat-work.implement"}},
		{ID: "tk-cv", Title: "convoy", Status: "open", IssueType: "convoy", Edges: []gcbd.Edge{{Type: "tracks", ID: "tk-e.2"}}},
		{ID: "tk-wisp-1", Title: "order:reconcile", Status: "open", IssueType: "task", Ephemeral: true},
	} {
		s.Put(b)
	}
	s.List("tk-e.2", "tk-q")
	s.Mark("tk-e.2")
	return s
}

func ids(bs []Bead) []string {
	var out []string
	for _, b := range bs {
		out = append(out, b.ID)
	}
	return out
}

// A listing reads every live bead once, each with its row's fields, its edges
// and the keys a reader takes from it, decoded through the declarations, and
// with the domains' answers that are the bead's own.
func TestListingDecodesEachLiveBead(t *testing.T) {
	ls, err := read(ledger.New(rig()))
	if err != nil {
		t.Fatal(err)
	}
	live := ls.Live()
	want := []string{"tk-ask", "tk-cv", "tk-decide", "tk-e", "tk-e.2", "tk-q", "tk-review", "tk-root", "tk-step", "tk-wisp-1"}
	if !slices.Equal(ids(live), want) {
		t.Fatalf("live = %v, want %v", ids(live), want)
	}
	by := map[string]Bead{}
	for _, b := range live {
		by[b.ID] = b
	}
	story := by["tk-e.2"]
	if story.MergeResult != "pull_request" || story.PRNumber != "12" || story.PRURL != "https://example.test/pull/12" ||
		story.RoutedTo != "gc-toolkit/gc-toolkit.polecat" || story.Priority != 2 || !slices.Equal(story.Labels, []string{"hold:mayor"}) ||
		!slices.Equal(story.Edges, []Edge{{ID: "tk-e", Type: "parent-child"}, {ID: "tk-q", Type: "blocks"}}) || story.Run {
		t.Errorf("the story reads %+v", story)
	}
	if e := by["tk-e"].Epic; e.Hypothesis != "it works" || e.Handle != "the board" || e.Ruling != "continue" {
		t.Errorf("the epic's contract reads %+v", e)
	}
	if by["tk-review"].Anchor != "tk-e.2" {
		t.Errorf("the review's anchor reads %q", by["tk-review"].Anchor)
	}
	if !by["tk-root"].Run || !by["tk-step"].Run || by["tk-cv"].Run {
		t.Errorf("a run's own beads read root %v, step %v, convoy %v", by["tk-root"].Run, by["tk-step"].Run, by["tk-cv"].Run)
	}
	if !by["tk-wisp-1"].EphemeralPlane || by["tk-e.2"].EphemeralPlane {
		t.Errorf("the ephemeral plane reads %v for the wisp and %v for the story", by["tk-wisp-1"].EphemeralPlane, by["tk-e.2"].EphemeralPlane)
	}
	if q := by["tk-q"]; q.AwaitType != "human" || q.Assignee != "human" || q.Description != "which way?\nthe whole question" {
		t.Errorf("the gate reads %+v", q)
	}
}

// The closed beads under a parent are the ones whose own edge names it, the
// work outcome among their keys, and a closed epic's beads read the same way.
// A bead with two parents counts under each, and a parent with no closed bead
// under it answers none. The listing asks the store once which closed beads
// sit under the parents, and reads their rows by id.
func TestListingReadsTheClosedBeadsUnderAParent(t *testing.T) {
	s := rig()
	s.Put(fake.Bead{ID: "tk-stray", Title: "elsewhere", Status: "closed", IssueType: "task", Edges: []gcbd.Edge{parent("tk-other")}})
	s.Put(fake.Bead{ID: "tk-both", Title: "under two", Status: "closed", IssueType: "task", Edges: []gcbd.Edge{parent("tk-e.1"), parent("tk-f")}})
	s.Put(fake.Bead{ID: "tk-f", Title: "Another epic", Status: "open", IssueType: "epic"})
	s.Put(fake.Bead{ID: "tk-g", Title: "An epic with no closed bead", Status: "open", IssueType: "epic"})
	ls, err := read(ledger.New(s))
	if err != nil {
		t.Fatal(err)
	}
	listed := len(s.Finds())
	closed, err := ls.ClosedUnder([]string{"tk-g", "tk-f", "tk-e", "tk-e.1"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"tk-e.1", "tk-both", "tk-e.1.1", "tk-both"}; !slices.Equal(ids(closed), want) {
		t.Fatalf("closed = %v, want %v: the Delivery under tk-e, then tk-e.1's two beads, then tk-f's", ids(closed), want)
	}
	if closed[2].WorkOutcome != "shipped" || closed[0].Description != "Aim: land one" {
		t.Errorf("closed = %+v", closed)
	}
	if reads := s.ChildReads(); len(reads) != 1 || !slices.Equal(reads[0], []string{"tk-e", "tk-e.1", "tk-f", "tk-g"}) {
		t.Errorf("the store was asked for the closed beads under %v, want one read for every parent", reads)
	}
	for _, q := range s.Finds()[listed:] {
		if q.Parent != "" || len(q.IDs) == 0 || !q.Closed {
			t.Errorf("the listing read %+v, want only reads of closed and live beads by id", q)
		}
	}
	// Each parent asked answers from that read from then on, the one with no
	// closed bead under it among them.
	finds := len(s.Finds())
	again, err := ls.ClosedUnder([]string{"tk-g", "tk-e.1"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"tk-both", "tk-e.1.1"}; !slices.Equal(ids(again), want) {
		t.Errorf("asked again, closed = %v, want %v", ids(again), want)
	}
	if len(s.ChildReads()) != 1 || len(s.Finds()) != finds {
		t.Errorf("asked again, the store took %d children reads and %d finds more", len(s.ChildReads())-1, len(s.Finds())-finds)
	}
}

// The store's answer and the rows are two reads, so the row decides: a bead
// that reopened, or whose edge moved to another parent, after the store named
// it is not a closed bead under the parent.
func TestListingKeepsAClosedBeadByItsRow(t *testing.T) {
	s := rig()
	s.Put(fake.Bead{ID: "tk-moved", Title: "moved", Status: "closed", IssueType: "task", Edges: []gcbd.Edge{parent("tk-e")}})
	s.Put(fake.Bead{ID: "tk-reopened", Title: "reopened", Status: "closed", IssueType: "task", Edges: []gcbd.Edge{parent("tk-e")}})
	ls, err := read(ledger.New(s))
	if err != nil {
		t.Fatal(err)
	}
	named := false
	s.OnFind = func(q gcbd.Query) {
		if named || len(q.IDs) == 0 {
			return
		}
		named = true
		s.Put(fake.Bead{ID: "tk-moved", Title: "moved", Status: "closed", IssueType: "task", Edges: []gcbd.Edge{parent("tk-other")}})
		s.Put(fake.Bead{ID: "tk-reopened", Title: "reopened", Status: "open", IssueType: "task", Edges: []gcbd.Edge{parent("tk-e")}})
	}
	closed, err := ls.ClosedUnder([]string{"tk-e"})
	if err != nil {
		t.Fatal(err)
	}
	if !named {
		t.Fatal("the listing read no row by id")
	}
	if want := []string{"tk-e.1"}; !slices.Equal(ids(closed), want) {
		t.Errorf("closed = %v, want %v, the beads whose rows still read closed under tk-e", ids(closed), want)
	}
}

// Many closed beads are read ledger.IDBatch to a read, and a read that fails
// fails the whole read.
func TestListingReadsClosedBeadsInBatches(t *testing.T) {
	s := rig()
	for i := range ledger.IDBatch + 1 {
		s.Put(fake.Bead{ID: fmt.Sprintf("tk-e.c%03d", i), Title: "closed", Status: "closed", IssueType: "task", Edges: []gcbd.Edge{parent("tk-e")}})
	}
	ls, err := read(ledger.New(s))
	if err != nil {
		t.Fatal(err)
	}
	listed := len(s.Finds())
	closed, err := ls.ClosedUnder([]string{"tk-e"})
	if err != nil {
		t.Fatal(err)
	}
	if len(closed) != ledger.IDBatch+2 {
		t.Errorf("read %d closed beads, want %d", len(closed), ledger.IDBatch+2)
	}
	var sizes []int
	for _, q := range s.Finds()[listed:] {
		sizes = append(sizes, len(q.IDs))
	}
	slices.Sort(sizes)
	if want := []int{2, ledger.IDBatch}; !slices.Equal(sizes, want) {
		t.Errorf("the rows were read in reads of %v ids, want %v", sizes, want)
	}

	failing := rig()
	failing.Put(fake.Bead{ID: "tk-e.c", Title: "closed", Status: "closed", IssueType: "task", Edges: []gcbd.Edge{parent("tk-e")}})
	ls, err = read(ledger.New(failing))
	if err != nil {
		t.Fatal(err)
	}
	failing.FindErr = &gcbd.ReadError{Reason: "the store is down"}
	if got, err := ls.ClosedUnder([]string{"tk-e"}); err == nil {
		t.Errorf("a failed row read answered %v", ids(got))
	}
	failing.FindErr = nil
	failing.ChildrenErr = &gcbd.ReadError{Reason: "the store is down"}
	if got, err := ls.ClosedUnder([]string{"tk-e"}); err == nil {
		t.Errorf("a failed children read answered %v", ids(got))
	}
}

// The beads that record a hand-back are read in one read of the store that
// reaches closed beads, each with its hand-back and when it was recorded, a
// live one among them as the listing decoded it. A read that fails is an
// error, not an empty answer, on a listing that had not read them.
func TestListingReadsTheHandBacks(t *testing.T) {
	s := rig()
	tracks := func(id string) gcbd.Edge { return gcbd.Edge{Type: "tracks", ID: id} }
	s.Put(fake.Bead{ID: "tk-c1", Title: "talk it over", Status: "closed", IssueType: "task", Assignee: "gc-toolkit/gc-toolkit.tk-c1",
		Edges:    []gcbd.Edge{tracks("tk-decide")},
		Metadata: map[string]string{"gc.handback": "tk-decide — ruled\nkeep it", "gc.handback_at": "2026-01-03T00:00:00Z"}})
	s.Put(fake.Bead{ID: "tk-c2", Title: "talk it over again", Status: "in_progress", IssueType: "task", Assignee: "gc-toolkit/gc-toolkit.tk-c2",
		Edges:    []gcbd.Edge{tracks("tk-decide")},
		Metadata: map[string]string{"gc.handback": "tk-decide — still open", "gc.handback_at": "2026-01-04T00:00:00Z"}})
	ls, err := read(ledger.New(s))
	if err != nil {
		t.Fatal(err)
	}
	unread, err := read(ledger.New(s))
	if err != nil {
		t.Fatal(err)
	}
	before := len(s.Finds())
	got, err := ls.HandedBack()
	if err != nil {
		t.Fatal(err)
	}
	slices.SortFunc(got, func(a, b Bead) int { return strings.Compare(a.ID, b.ID) })
	if !slices.Equal(ids(got), []string{"tk-c1", "tk-c2"}) {
		t.Fatalf("handed back = %v, want both conversations, the closed one among them", ids(got))
	}
	if got[0].Handback != "tk-decide — ruled\nkeep it" || got[0].HandbackAt != "2026-01-03T00:00:00Z" || got[1].HandbackAt != "2026-01-04T00:00:00Z" {
		t.Errorf("handed back = %+v", got)
	}
	if finds := s.Finds()[before:]; len(finds) != 1 || finds[0].HasKey != "gc.handback" || !finds[0].Closed {
		t.Errorf("finds = %+v, want one read of every bead carrying gc.handback, closed ones included", finds)
	}
	for _, b := range ls.Live() {
		if b.ID == "tk-c2" && b.Handback != "tk-decide — still open" {
			t.Errorf("the live conversation reads %+v", b)
		}
	}
	s.FindErr = errors.New("the store is down")
	if _, err := unread.HandedBack(); err == nil {
		t.Error("a failed read answered with no hand-backs")
	}
}

// What holds a bead and what prstatus reads come from the listing's rows: a
// write that lands after the listing changes none of them, and the store is
// read again only for the beads the listing does not hold.
func TestListingAnswersTheDomainsFromItsRows(t *testing.T) {
	s := rig()
	ls, err := read(ledger.New(s))
	if err != nil {
		t.Fatal(err)
	}
	listed := len(s.Finds())
	s.Put(fake.Bead{ID: "tk-q", Title: "which way?", Status: "closed", IssueType: "gate", AwaitType: "human"})
	s.Put(fake.Bead{ID: "tk-e.2", Title: "story", Status: "open", IssueType: "task"})

	holds, failed, err := ls.Holds([]string{"tk-e.2", "tk-ask"})
	if err != nil || len(failed) != 0 {
		t.Fatalf("Holds = %v, %v", failed, err)
	}
	if h := holds["tk-e.2"]; h.Status != waits.Blocked || len(h.Waits) != 1 || h.Waits[0].ID != "tk-q" || h.Waits[0].Status != "open" {
		t.Errorf("the story's holds = %+v; want blocked on the open gate the listing read", h)
	}
	if h := holds["tk-e.2"]; h.InFlight != "carries merge_result" {
		t.Errorf("the story is in flight for %q, want the merge_result the listing read", h.InFlight)
	}
	if holds["tk-ask"].Status != waits.Clear {
		t.Errorf("the routed task's holds = %+v", holds["tk-ask"])
	}

	held, err := prstatus.Holding([]string{"tk-e.2"}, ls.Blockers)
	if err != nil {
		t.Fatal(err)
	}
	if g := held["tk-e.2"].Gates; len(g) != 1 || g[0].ID != "tk-q" {
		t.Errorf("Holding = %+v; want the gate the listing read open", held)
	}
	facts, err := prstatus.Read([]string{"tk-e.2"}, ls)
	if err != nil {
		t.Fatal(err)
	}
	if f := facts["tk-e.2"]; f.InFlightCount != 1 || len(f.Gates) != 1 {
		t.Errorf("facts = %+v; want the review in flight and the gate", f)
	}
	for _, q := range s.Finds()[listed:] {
		for _, id := range q.IDs {
			if slices.Contains([]string{"tk-e.2", "tk-q", "tk-ask", "tk-review"}, id) {
				t.Errorf("a question read %s again, which the listing holds: %+v", id, q)
			}
		}
		if q.HasKey != "" || q.Key != "" || q.Every {
			t.Errorf("a question read the store by a key or whole: %+v", q)
		}
	}
}
