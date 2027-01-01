package rigboard

import (
	"cmp"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/epic"
	"github.com/zookanalytics/gc-toolkit/services/gctk/handback"
	"github.com/zookanalytics/gc-toolkit/services/gctk/listing"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/prstatus"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/prstatus/fixture"
	"github.com/zookanalytics/gc-toolkit/services/gctk/queue"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing/person"
	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
)

// graph is a small rig: two epics, a Delivery, the work under them, a human
// gate holding work under both epics, a park gate, and the Product Owner's
// desk. tk-b.1 and tk-b.2 are armed and tk-loose is routed to a pool, so the
// city takes them, and nobody has scheduled tk-a.1.1 or tk-loose2.
func graph() *testRead {
	parent := func(p string) []listing.Edge { return []listing.Edge{{ID: p, Type: "parent-child"}} }
	blocks := func(id string) listing.Edge { return listing.Edge{ID: id, Type: "blocks"} }
	open := []bead{
		{ID: "tk-a", Title: "Epic A", Status: "open", Priority: 1, IssueType: "epic", Epic: listing.Epic{Hypothesis: "A works"}, CreatedAt: "2026-01-01"},
		{ID: "tk-b", Title: "Epic B", Status: "open", Priority: 2, IssueType: "epic", Epic: listing.Epic{Hypothesis: "B works"}, CreatedAt: "2026-01-02"},
		{ID: "tk-a.1", Title: "Delivery: one", Status: "open", Priority: 1, IssueType: "epic", Description: "Aim: land one\nDone when: it lands", Edges: parent("tk-a"), CreatedAt: "2026-01-03"},
		{ID: "tk-a.1.1", Title: "story under the delivery", Status: "open", Priority: 2, IssueType: "task", Edges: append(parent("tk-a.1"), blocks("tk-q")), CreatedAt: "2026-01-04"},
		{ID: "tk-b.1", Title: "story under B", Status: "open", Priority: 2, IssueType: "task", Edges: append(parent("tk-b"), blocks("tk-q")), CreatedAt: "2026-01-05"},
		{ID: "tk-b.2", Title: "behind B's story", Status: "open", Priority: 2, IssueType: "task", Edges: append(parent("tk-b"), blocks("tk-b.1")), CreatedAt: "2026-01-06"},
		{ID: "tk-loose", Title: "parked work", Status: "open", Priority: 3, IssueType: "bug", Edges: []listing.Edge{blocks("tk-park")}, RoutedTo: "gc-toolkit/gc-toolkit.polecat", CreatedAt: "2026-01-07"},
		{ID: "tk-loose2", Title: "more parked work", Status: "open", Priority: 2, IssueType: "bug", Edges: []listing.Edge{blocks("tk-park")}, CreatedAt: "2026-01-08"},
		{ID: "tk-desk1", Title: "new idea", Status: "open", Priority: 2, IssueType: "task", Labels: []string{" Hold:Mayor "}, CreatedAt: "2026-01-09"},
		{ID: "tk-desk2", Title: "newer idea", Status: "open", Priority: 2, IssueType: "task", Labels: []string{"hold:mayor"}, CreatedAt: "2026-01-10"},
		{ID: "tk-q", Title: "which way?", Description: "which way?\nthe whole question", Status: "open", Priority: 1, IssueType: "gate", AwaitType: "human", CreatedAt: "2026-01-02"},
		{ID: "tk-park", Title: "parked", Status: "open", Priority: 2, IssueType: "gate", CreatedAt: "2026-01-02"},
		{ID: "tk-review", Title: "review", Status: "open", IssueType: "task", Anchor: "tk-b.1", CreatedAt: "2026-01-02"},
	}
	closed := []bead{
		{ID: "tk-b.0", Title: "done under B", Status: "closed", Priority: 2, IssueType: "task", Edges: parent("tk-b"), WorkOutcome: "shipped"},
	}
	wq := waits.Wait{ID: "tk-q", Type: "blocks", Title: "which way?", Status: "open", IssueType: "gate", AwaitType: "human"}
	wpark := waits.Wait{ID: "tk-park", Type: "blocks", Title: "parked", Status: "open", IssueType: "gate"}
	q := person.Blocker{ID: "tk-q", Title: "which way?", Status: "open", IssueType: "gate", AwaitType: "human"}
	clear := func(id string) waits.Holds { return waits.Holds{ID: id, Status: waits.Clear} }
	armed := &waits.Arm{Target: "gc-toolkit/gc-toolkit.polecat"}
	return &testRead{
		rig: "gc-toolkit", open: open, closed: closed,
		holds: map[string]waits.Holds{
			"tk-a": clear("tk-a"), "tk-b": clear("tk-b"), "tk-a.1": clear("tk-a.1"),
			"tk-a.1.1":  {ID: "tk-a.1.1", Status: waits.Blocked, Waits: []waits.Wait{wq}},
			"tk-b.1":    {ID: "tk-b.1", Status: waits.Blocked, Waits: []waits.Wait{wq}, Arm: armed},
			"tk-b.2":    {ID: "tk-b.2", Status: waits.Blocked, Waits: []waits.Wait{{ID: "tk-b.1", Type: "blocks", Title: "story under B", Status: "open", IssueType: "task"}}, Arm: armed},
			"tk-loose":  {ID: "tk-loose", Status: waits.Blocked, Waits: []waits.Wait{wpark}},
			"tk-loose2": {ID: "tk-loose2", Status: waits.Blocked, Waits: []waits.Wait{wpark}},
			"tk-desk1":  clear("tk-desk1"), "tk-desk2": clear("tk-desk2"),
			"tk-q": clear("tk-q"), "tk-park": clear("tk-park"),
		},
		holding: map[string]prstatus.Holds{
			"tk-a.1.1":  {Gates: []person.Blocker{q}},
			"tk-b.1":    {Gates: []person.Blocker{q}},
			"tk-b.2":    {Gates: []person.Blocker{q}},
			"tk-loose":  {},
			"tk-loose2": {},
		},
		noFacts: map[string]bool{},
	}
}

// testRead is a test's read of a rig: its beads, and what the readers answer
// about them as the test states it. holds is waits' answer for each bead, and a
// bead with none is one waits could not answer. holding is the gates and the
// beads a person owes that prstatus's walk names for each bead, which the store
// gives as that bead's blockers. noFacts holds each bead whose pull request a
// reader could not answer for, and answers the evaluator's answer for each pull
// request on the pending record. prs, when a test gives one, is a prstatus
// store over the same beads, which answers prstatus's reads instead, runs are
// the live runs, and evaluations is where each ruling row's epic stands with
// its evaluation (epic.Over), by the row.
type testRead struct {
	rig         string
	open        []bead
	closed      []bead
	holds       map[string]waits.Holds
	holding     map[string]prstatus.Holds
	noFacts     map[string]bool
	answers     map[string]pr.Answer
	prs         prstatus.Store
	runs        []waits.Run
	handedBack  []bead
	evaluations map[string]epic.Reading
}

// storeOf is standing's read of a test's beads, as the listing gives it from
// its rows.
type storeOf struct{ r *testRead }

func (s storeOf) all() []bead { return append(slices.Clone(s.r.open), s.r.closed...) }

func (s storeOf) Rows(ids []string) (map[string]queue.Row, error) {
	out := map[string]queue.Row{}
	for _, b := range s.all() {
		if _, dup := out[b.ID]; !dup && slices.Contains(ids, b.ID) {
			out[b.ID] = queue.Row{ID: b.ID, Status: b.Status, Priority: b.Priority, CreatedAt: b.CreatedAt,
				RoutedTo: b.RoutedTo, Assignee: b.Assignee, Labels: b.Labels, Anchor: b.Anchor}
		}
	}
	return out, nil
}

func (s storeOf) Holds(ids []string) (map[string]waits.Holds, map[string]error, error) {
	holds, failed := map[string]waits.Holds{}, map[string]error{}
	for _, id := range ids {
		if h, ok := s.r.holds[id]; ok {
			holds[id] = h
		} else {
			failed[id] = errors.New("waits could not answer it")
		}
	}
	return holds, failed, nil
}

// Ready is the store's ready set: each open bead waits reads as clear, as bd
// serves one.
func (s storeOf) Ready() ([]string, error) {
	var out []string
	for _, b := range s.r.open {
		if h, ok := s.r.holds[b.ID]; ok && h.Status == waits.Clear && b.Status == "open" {
			out = append(out, b.ID)
		}
	}
	return out, nil
}

// Worked names each bead named that one of the test's live runs works.
func (s storeOf) Worked(ids []string) (map[string]bool, error) {
	out := map[string]bool{}
	for _, run := range s.r.runs {
		if run.Live && run.Bead != "" && slices.Contains(ids, run.Bead) {
			out[run.Bead] = true
		}
	}
	return out, nil
}

// awaitingReview is the read the one-PR update saves of a PR open at head h
// with no approval, so a PR on the pending record at that head waits on a
// person's review.
const awaitingReview = `{"pr":{"head":"h","state":"OPEN","draft":false},"conversation":{"approvers":[],"requesters":[]}}`

// Beads is a row for each bead named whose pull request reads, whose one key
// is the bead's merge_result.
func (s storeOf) Beads(ids []string) (map[string]*prstatus.Row, error) {
	if s.r.prs != nil {
		return s.r.prs.Beads(ids)
	}
	var rows []fixture.Bead
	for _, b := range s.all() {
		if slices.Contains(ids, b.ID) && !s.r.noFacts[b.ID] {
			rows = append(rows, fixture.Bead{ID: b.ID, Status: b.Status, Metadata: map[string]string{"merge_result": b.MergeResult}})
		}
	}
	return fixture.NewStore(rows).Beads(ids)
}

func (s storeOf) Anchored(ids []string, statuses []string) (map[string][]*prstatus.Row, error) {
	if s.r.prs != nil {
		return s.r.prs.Anchored(ids, statuses)
	}
	out := map[string][]*prstatus.Row{}
	for _, id := range ids {
		out[id] = nil
	}
	return out, nil
}

// Blockers is, for each bead named, the gates and the beads a person owes that
// the test states prstatus's walk names for it.
func (s storeOf) Blockers(ids []string) (map[string][]person.Blocker, error) {
	if s.r.prs != nil {
		return s.r.prs.Blockers(ids)
	}
	out := map[string][]person.Blocker{}
	for _, id := range ids {
		h := s.r.holding[id]
		out[id] = slices.Concat(h.Gates, h.Owed, h.PRs)
	}
	return out, nil
}

func (s storeOf) PRAnswers(ids []string) (map[string]pr.Answer, map[string]error) {
	out, failed := map[string]pr.Answer{}, map[string]error{}
	for _, id := range ids {
		if a, ok := s.r.answers[id]; ok {
			out[id] = a
		} else {
			failed[id] = errors.New("no answer")
		}
	}
	return out, failed
}

func (s storeOf) Every() []standing.Bead {
	var out []standing.Bead
	for _, b := range s.r.open {
		out = append(out, b.Standing())
	}
	return out
}

func (s storeOf) Find(ids []string) (map[string]standing.Bead, error) {
	out := map[string]standing.Bead{}
	for _, b := range s.all() {
		if slices.Contains(ids, b.ID) {
			out[b.ID] = b.Standing()
		}
	}
	return out, nil
}

func (s storeOf) ClosedBeneath(parents []string) ([]standing.Bead, error) {
	var out []standing.Bead
	for _, b := range s.r.closed {
		if slices.ContainsFunc(parentsOf(b), func(p string) bool { return slices.Contains(parents, p) }) {
			out = append(out, b.Standing())
		}
	}
	return out, nil
}

func (s storeOf) LiveRuns() ([]waits.Run, error) { return s.r.runs, nil }

func parentsOf(b bead) []string { return parents(b) }

// boardOf builds the document from a test's read, with standing's reading of
// it.
func boardOf(t *testing.T, r *testRead) Document {
	t.Helper()
	g := &gathered{rig: r.rig, open: r.open, closed: r.closed, handedBack: r.handedBack, evaluations: r.evaluations}
	reading, err := standing.Read(rowIDs(g), storeOf{r})
	if err != nil {
		t.Fatal(err)
	}
	g.reading = reading
	return build(g)
}

func sameNeed(a, b Need) bool {
	return a.ID == b.ID && a.Kind == b.Kind && slices.Equal(a.Holds, b.Holds)
}

func sameQueue(a, b WorkQueue) bool {
	return slices.Equal(a.Queue, b.Queue) && slices.Equal(a.NotScheduled, b.NotScheduled) && slices.Equal(a.Unread, b.Unread)
}

func TestPages(t *testing.T) {
	doc := boardOf(t, graph())

	t.Run("the work queue lists the rig's work but the desk in layers, work that waits on a gate among it", func(t *testing.T) {
		want := WorkQueue{Queue: []string{"tk-a.1.1", "tk-b.1", "tk-loose2", "tk-loose", "tk-b.2"}, NotScheduled: []string{}, Unread: []string{}}
		if !sameQueue(doc.WorkQueue, want) {
			t.Errorf("work queue = %+v, want %+v", doc.WorkQueue, want)
		}
	})

	t.Run("a need lists every bead it holds, in the Work queue's order", func(t *testing.T) {
		if got := doc.Rows["tk-q"].Holds; !slices.Equal(got, []string{"tk-a.1.1", "tk-b.1", "tk-b.2"}) {
			t.Errorf("tk-q holds %v, want its work in the Work queue's order", got)
		}
		n := doc.NeedsYou
		if n.Count != 1 || !slices.EqualFunc(n.Counted, []Need{{ID: "tk-q", Kind: NeedKindQuestion, Holds: []string{"tk-a.1.1", "tk-b.1", "tk-b.2"}}}, sameNeed) ||
			len(n.NotCounted) != 0 {
			t.Errorf("Needs you counts %d, lists %+v and folds %+v", n.Count, n.Counted, n.NotCounted)
		}
	})

	t.Run("a question about nothing else counts, and the count reaches zero once it is answered", func(t *testing.T) {
		g := graph()
		for _, id := range []string{"tk-a.1.1", "tk-b.1", "tk-b.2"} {
			delete(g.holding, id)
			h := g.holds[id]
			h.Status, h.Waits = waits.Clear, nil
			g.holds[id] = h
		}
		n := boardOf(t, g).NeedsYou
		if n.Count != 1 || !slices.EqualFunc(n.Counted, []Need{{ID: "tk-q", Kind: NeedKindQuestion, Holds: []string{}}}, sameNeed) {
			t.Errorf("count = %d, needs = %+v; want the gate counted, holding nothing", n.Count, n.Counted)
		}
		for i := range g.open {
			if g.open[i].ID == "tk-q" {
				g.open[i].Status = "closed"
			}
		}
		if n := boardOf(t, g).NeedsYou; n.Count != 0 || len(n.Counted) != 0 || len(n.NotCounted) != 0 {
			t.Errorf("once answered, Needs you counts %d and lists %+v and %+v; want nothing", n.Count, n.Counted, n.NotCounted)
		}
	})

	t.Run("each epic and Delivery shows the two views of the work it holds nearest, and its closed work", func(t *testing.T) {
		if len(doc.Epics) != 2 || doc.Epics[0].ID != "tk-a" || doc.Epics[1].ID != "tk-b" {
			t.Fatalf("epics = %+v", doc.Epics)
		}
		a := doc.Epics[0]
		if a.Needs.Count != 0 || len(a.Needs.Counted)+len(a.Needs.NotCounted) != 0 ||
			!sameQueue(a.Queue, WorkQueue{Queue: []string{}, NotScheduled: []string{}, Unread: []string{}}) {
			t.Errorf("tk-a lists %+v and %+v of its own, want nothing: its work sits under its Delivery", a.Needs, a.Queue)
		}
		if len(a.Deliveries) != 1 || a.Deliveries[0].ID != "tk-a.1" {
			t.Fatalf("deliveries = %+v", a.Deliveries)
		}
		d := a.Deliveries[0]
		if d.Needs.Count != 1 || !slices.EqualFunc(d.Needs.Counted, []Need{{ID: "tk-q", Kind: NeedKindQuestion, Holds: []string{"tk-a.1.1"}}}, sameNeed) ||
			!sameQueue(d.Queue, WorkQueue{Queue: []string{"tk-a.1.1"}, NotScheduled: []string{}, Unread: []string{}}) {
			t.Errorf("the Delivery lists %+v and %+v", d.Needs, d.Queue)
		}
		b := doc.Epics[1]
		if !slices.EqualFunc(b.Needs.Counted, []Need{{ID: "tk-q", Kind: NeedKindQuestion, Holds: []string{"tk-b.1", "tk-b.2"}}}, sameNeed) {
			t.Errorf("tk-b's Needs you = %+v, want the question with its own work beneath it", b.Needs)
		}
		if !sameQueue(b.Queue, WorkQueue{Queue: []string{"tk-b.1", "tk-b.2"}, NotScheduled: []string{}, Unread: []string{}}) {
			t.Errorf("tk-b's Work queue = %+v", b.Queue)
		}
		if !slices.Equal(b.Closed, []string{"tk-b.0"}) {
			t.Errorf("tk-b's closed work = %v", b.Closed)
		}
		for id, want := range map[string]Counts{
			"tk-a":   {Needs: 1, Queue: 1},
			"tk-a.1": {Needs: 1, Queue: 1},
			"tk-b":   {Needs: 1, Queue: 2, Closed: 1},
		} {
			if c := doc.Rows[id].Counts; c == nil || *c != want {
				t.Errorf("%s counts %+v, want %+v", id, c, want)
			}
		}
		if got := doc.Rows["tk-a.1"].Line2; got != "Aim: land one" {
			t.Errorf("a Delivery's line 2 is its aim, got %q", got)
		}
		if got := doc.Rows["tk-b.1"].Anchored; len(got) != 1 || got[0].ID != "tk-review" {
			t.Errorf("tk-b.1 lists its review in Details: %+v", got)
		}
		if _, ok := doc.Rows["tk-review"]; ok {
			t.Error("a bead that carries anchor_bead has no row of its own")
		}
	})

	t.Run("unprioritized lists the desk newest first, any spelling", func(t *testing.T) {
		if got := doc.Unprioritized; len(got) != 1 || got[0].Priority != 2 || !slices.Equal(got[0].IDs, []string{"tk-desk2", "tk-desk1"}) {
			t.Errorf("unprioritized = %+v", got)
		}
	})

	t.Run("a gate's line 2 drops its first line when that is the title", func(t *testing.T) {
		if got := doc.Rows["tk-q"].Line2; got != "the whole question" {
			t.Errorf("line 2 = %q", got)
		}
	})
}

// TestWorkAReaderCouldNotAnswer lists work whose pull request prstatus could
// not answer apart from the order, while the work behind it is placed as queue
// places it, behind that work. In graph, armed tk-b.2 waits on armed tk-b.1,
// which waits on question tk-q, and routed tk-loose waits on a park gate.
func TestWorkAReaderCouldNotAnswer(t *testing.T) {
	g := graph()
	for i := range g.open {
		if g.open[i].ID == "tk-b.1" {
			g.open[i].MergeResult, g.open[i].PRNumber = "pull_request_pending", "12"
		}
	}
	g.noFacts["tk-b.1"] = true
	doc := boardOf(t, g)
	want := WorkQueue{Queue: []string{"tk-a.1.1", "tk-loose2", "tk-loose", "tk-b.2"}, NotScheduled: []string{}, Unread: []string{"tk-b.1"}}
	if !sameQueue(doc.WorkQueue, want) {
		t.Errorf("work queue = %+v, want %+v: tk-b.2 sits a layer past tk-b.1, which is listed apart", doc.WorkQueue, want)
	}
	if got := doc.Rows["tk-b.1"].Signal; got != signalUnread {
		t.Errorf("tk-b.1 reads %q, want %q", got, signalUnread)
	}
}

// TestWorkWhoseWaitsAreUnread lists apart work whose waits could not be
// answered, which queue places nowhere, even when its row reads as an ask. In
// graph, tk-loose is routed to a pool and waits on a park gate.
func TestWorkWhoseWaitsAreUnread(t *testing.T) {
	assignedToYou := func(answered bool) Document {
		g := graph()
		for i := range g.open {
			if g.open[i].ID == "tk-loose" {
				g.open[i].IssueType, g.open[i].Assignee = "task", "human"
			}
		}
		if !answered {
			delete(g.holds, "tk-loose")
			delete(g.holding, "tk-loose")
		}
		return boardOf(t, g)
	}
	if doc := assignedToYou(true); doc.Rows["tk-loose"].Ask != AskAssignedToYou || !slices.Contains(doc.WorkQueue.Queue, "tk-loose") {
		t.Fatalf("answered, tk-loose asks %q in queue %v; want %q and queued, so the case is not built",
			doc.Rows["tk-loose"].Ask, doc.WorkQueue.Queue, AskAssignedToYou)
	}
	doc := assignedToYou(false)
	want := WorkQueue{Queue: []string{"tk-a.1.1", "tk-b.1", "tk-loose2", "tk-b.2"}, NotScheduled: []string{}, Unread: []string{"tk-loose"}}
	if !sameQueue(doc.WorkQueue, want) {
		t.Errorf("work queue = %+v, want %+v: tk-loose has no place, so it is listed apart", doc.WorkQueue, want)
	}
	if a := doc.Rows["tk-loose"].Ask; a != AskAssignedToYou {
		t.Errorf("tk-loose asks %q, want %q", a, AskAssignedToYou)
	}
}

// TestWorkForTheProductOwner holds work that carries hold:mayor to the
// Unprioritized page while the work behind it still waits on it. In graph,
// tk-b.1 is armed and waits on question tk-q, and armed tk-b.2 waits on tk-b.1.
func TestWorkForTheProductOwner(t *testing.T) {
	hold := func(g *testRead, id string) {
		for i := range g.open {
			if g.open[i].ID == id {
				g.open[i].Labels = append(g.open[i].Labels, "hold:mayor")
			}
		}
	}
	entry := func(doc Document, e string) EpicEntry {
		for _, x := range doc.Epics {
			if x.ID == e {
				return x
			}
		}
		t.Fatalf("no epic %s", e)
		return EpicEntry{}
	}

	t.Run("work behind it stays in the queue behind it, and the held work is listed on the page alone", func(t *testing.T) {
		g := graph()
		hold(g, "tk-b.1")
		doc := boardOf(t, g)
		want := WorkQueue{Queue: []string{"tk-a.1.1", "tk-loose2", "tk-loose", "tk-b.2"}, NotScheduled: []string{}, Unread: []string{}}
		if !sameQueue(doc.WorkQueue, want) {
			t.Errorf("work queue = %+v, want %+v: tk-b.2 waits on held work, so it is no ready work nothing sends", doc.WorkQueue, want)
		}
		if q := entry(doc, "tk-b").Queue; !sameQueue(q, WorkQueue{Queue: []string{"tk-b.2"}, NotScheduled: []string{}, Unread: []string{}}) {
			t.Errorf("tk-b's Work queue = %+v, want tk-b.2 alone", q)
		}
		if c := doc.Rows["tk-b"].Counts; c == nil || *c != (Counts{Needs: 1, Queue: 1, Closed: 1}) {
			t.Errorf("tk-b counts %+v, want its question, tk-b.2 in the queue and its closed work", c)
		}
		if got := doc.Unprioritized; len(got) != 1 || !slices.Equal(got[0].IDs, []string{"tk-desk2", "tk-desk1", "tk-b.1"}) {
			t.Errorf("unprioritized = %+v, want tk-b.1 with the desk", got)
		}
	})

	t.Run("held work the Product Owner set aside is on no page", func(t *testing.T) {
		g := graph()
		for i := range g.open {
			if g.open[i].ID == "tk-desk1" {
				g.open[i].Status = "deferred"
			}
		}
		doc := boardOf(t, g)
		if got := doc.Unprioritized; len(got) != 1 || !slices.Equal(got[0].IDs, []string{"tk-desk2"}) {
			t.Errorf("unprioritized = %+v, want tk-desk2 alone: tk-desk1 is set aside", got)
		}
		want := WorkQueue{Queue: []string{"tk-a.1.1", "tk-b.1", "tk-loose2", "tk-loose", "tk-b.2"}, NotScheduled: []string{}, Unread: []string{}}
		if !sameQueue(doc.WorkQueue, want) {
			t.Errorf("work queue = %+v, want %+v: a bead set aside is still held for the Product Owner", doc.WorkQueue, want)
		}
		n := doc.NeedsYou
		for _, need := range append(slices.Clone(n.Counted), n.NotCounted...) {
			if need.ID == "tk-desk1" || slices.Contains(need.Holds, "tk-desk1") {
				t.Errorf("need %+v lists tk-desk1, which is set aside", need)
			}
		}
	})

	t.Run("a need reaches an epic only through work that is not held", func(t *testing.T) {
		g := graph()
		hold(g, "tk-b.1")
		g.open = slices.DeleteFunc(g.open, func(b bead) bool { return b.ID == "tk-b.2" })
		delete(g.holds, "tk-b.2")
		delete(g.holding, "tk-b.2")
		g.open = append(g.open, bead{ID: "tk-c", Title: "talk about B's story", Status: "open", Priority: 1, IssueType: "task",
			Assignee: "human", Edges: []listing.Edge{{ID: "tk-b.1", Type: "tracks"}}, CreatedAt: "2026-01-11"})
		g.holds["tk-c"] = waits.Holds{ID: "tk-c", Status: waits.Clear}
		doc := boardOf(t, g)
		if got := doc.Rows["tk-q"].Holds; !slices.Equal(got, []string{"tk-a.1.1"}) {
			t.Errorf("tk-q holds %v, want tk-a.1.1 alone", got)
		}
		if b := entry(doc, "tk-b"); len(b.Needs.Counted)+len(b.Needs.NotCounted) != 0 {
			t.Errorf("tk-b's Needs you = %+v, want none: its only open work is held for the Product Owner", b.Needs)
		}
		if c := doc.Rows["tk-b"].Counts; c == nil || *c != (Counts{Closed: 1}) {
			t.Errorf("tk-b counts %+v, want its closed work alone", c)
		}
		// tk-c is about held work alone, so it is listed and does not count.
		n := doc.NeedsYou
		if n.Count != 1 || !slices.EqualFunc(n.Counted, []Need{{ID: "tk-q", Kind: NeedKindQuestion, Holds: []string{"tk-a.1.1"}}}, sameNeed) ||
			!slices.EqualFunc(n.NotCounted, []Need{{ID: "tk-c", Kind: NeedKindWaitsForYou, Holds: []string{}}}, sameNeed) {
			t.Errorf("Needs you counts %d, lists %+v and folds %+v; want tk-q counted and tk-c folded", n.Count, n.Counted, n.NotCounted)
		}
	})

	t.Run("held work is no need, whatever it would ask of a person", func(t *testing.T) {
		assignedToYou := func(held bool) Document {
			g := graph()
			if held {
				hold(g, "tk-b.1")
			}
			for i := range g.open {
				if g.open[i].ID == "tk-b.1" {
					g.open[i].IssueType, g.open[i].Assignee = "task", "human"
				}
			}
			return boardOf(t, g)
		}
		if a := assignedToYou(false).Rows["tk-b.1"].Ask; a != AskAssignedToYou {
			t.Fatalf("unheld, tk-b.1 asks %q, want %q, so the case is not built", a, AskAssignedToYou)
		}
		doc := assignedToYou(true)
		if a := doc.Rows["tk-b.1"].Ask; a != "" {
			t.Errorf("held tk-b.1 asks %q, want no ask", a)
		}
		want := []Need{{ID: "tk-q", Kind: NeedKindQuestion, Holds: []string{"tk-a.1.1", "tk-b.2"}}}
		if n := doc.NeedsYou; n.Count != 1 || !slices.EqualFunc(n.Counted, want, sameNeed) {
			t.Errorf("Needs you counts %d and lists %+v, want 1 and %+v", n.Count, n.Counted, want)
		}
		if b := entry(doc, "tk-b"); !slices.EqualFunc(b.Needs.Counted, []Need{{ID: "tk-q", Kind: NeedKindQuestion, Holds: []string{"tk-b.2"}}}, sameNeed) {
			t.Errorf("tk-b's Needs you = %+v, want tk-q alone, holding tk-b.2", b.Needs)
		}
		if c := doc.Rows["tk-b"].Counts; c == nil || *c != (Counts{Needs: 1, Queue: 1, Closed: 1}) {
			t.Errorf("tk-b counts %+v, want its question, tk-b.2 in the queue and its closed work", c)
		}
	})
}

// TestNeedOrder holds a view's needs to the order of the first bead each holds
// in the Work queue. tk-pr's pull request waits on the operator's review, and
// it is queued work itself, at the front of the queue. tk-g1 holds armed work,
// tk-g2 holds work nothing sends, which sits in the queue by its layer and
// priority like any work that waits, and decision tk-d holds nothing.
func TestNeedOrder(t *testing.T) {
	parent := listing.Edge{ID: "tk-e", Type: "parent-child"}
	blocks := func(id string) listing.Edge { return listing.Edge{ID: id, Type: "blocks"} }
	armed := &waits.Arm{Target: "gc-toolkit/gc-toolkit.polecat"}
	wait := func(id, issueType, awaitType string) waits.Wait {
		return waits.Wait{ID: id, Type: "blocks", Status: "open", IssueType: issueType, AwaitType: awaitType}
	}
	gate := func(id string) person.Blocker {
		return person.Blocker{ID: id, Status: "open", IssueType: "gate", AwaitType: "human"}
	}
	owed := fixture.BlockerOf(fixture.Bead{ID: "tk-pr", Status: "open", IssueType: "task",
		Metadata: map[string]string{"merge_result": "pull_request_pending", "pr_head_sha": "h", "pr_github_read": awaitingReview}})
	g := &testRead{rig: "gc-toolkit",
		open: []bead{
			{ID: "tk-e", Title: "Epic", Status: "open", Priority: 1, IssueType: "epic", Epic: listing.Epic{Hypothesis: "it works"}, CreatedAt: "2026-01-01"},
			{ID: "tk-g1", Title: "first question", Status: "open", Priority: 2, IssueType: "gate", AwaitType: "human", CreatedAt: "2026-01-01"},
			{ID: "tk-g2", Title: "second question", Status: "open", Priority: 0, IssueType: "gate", AwaitType: "human", CreatedAt: "2026-01-01"},
			{ID: "tk-d", Title: "a decision", Status: "open", Priority: 0, IssueType: "decision", Edges: []listing.Edge{parent}, CreatedAt: "2026-01-01"},
			{ID: "tk-pr", Title: "the change", Status: "open", Priority: 2, IssueType: "task", Edges: []listing.Edge{parent, blocks("tk-rework")},
				MergeResult: "pull_request_pending", PRNumber: "9", CreatedAt: "2026-01-09"},
			{ID: "tk-rework", Title: "Rework the change", Status: "open", IssueType: "task", Anchor: "tk-pr", CreatedAt: "2026-01-10"},
			{ID: "tk-w1", Title: "behind the change", Status: "open", Priority: 2, IssueType: "task", Edges: []listing.Edge{parent, blocks("tk-pr")}, CreatedAt: "2026-01-02"},
			{ID: "tk-w2", Title: "behind the first question", Status: "open", Priority: 1, IssueType: "task", Edges: []listing.Edge{parent, blocks("tk-g1")}, CreatedAt: "2026-01-03"},
			{ID: "tk-w3", Title: "nobody scheduled", Status: "open", Priority: 0, IssueType: "task", Edges: []listing.Edge{parent, blocks("tk-g2")}, CreatedAt: "2026-01-04"},
		},
		holds: map[string]waits.Holds{
			"tk-e": {ID: "tk-e", Status: waits.Clear}, "tk-g1": {ID: "tk-g1", Status: waits.Clear}, "tk-g2": {ID: "tk-g2", Status: waits.Clear},
			"tk-d":  {ID: "tk-d", Status: waits.Clear},
			"tk-pr": {ID: "tk-pr", Status: waits.Blocked, Waits: []waits.Wait{wait("tk-rework", "task", "")}, InFlight: "carries merge_result"},
			"tk-w1": {ID: "tk-w1", Status: waits.Blocked, Waits: []waits.Wait{wait("tk-pr", "task", "")}, Arm: armed},
			"tk-w2": {ID: "tk-w2", Status: waits.Blocked, Waits: []waits.Wait{wait("tk-g1", "gate", "human")}, Arm: armed},
			"tk-w3": {ID: "tk-w3", Status: waits.Blocked, Waits: []waits.Wait{wait("tk-g2", "gate", "human")}},
		},
		holding: map[string]prstatus.Holds{
			"tk-pr": {},
			"tk-w1": {Owed: []person.Blocker{owed}},
			"tk-w2": {Gates: []person.Blocker{gate("tk-g1")}},
			"tk-w3": {Gates: []person.Blocker{gate("tk-g2")}},
		},
		noFacts: map[string]bool{},
		// Only an approval is left, so the pull request waits on your review.
		answers: map[string]pr.Answer{"tk-pr": {Conditions: []pr.Condition{{Kind: pr.KindApproval}}}},
	}
	doc := boardOf(t, g)

	if got := doc.WorkQueue.Queue; !slices.Equal(got, []string{"tk-pr", "tk-w3", "tk-w2", "tk-w1"}) {
		t.Errorf("queue = %v, want the pull request first: its own rework puts nothing ahead of it", got)
	}
	want := []Need{
		{ID: "tk-pr", Kind: NeedKindPullRequestReview, Holds: []string{"tk-w1"}},
		{ID: "tk-g2", Kind: NeedKindQuestion, Holds: []string{"tk-w3"}},
		{ID: "tk-g1", Kind: NeedKindQuestion, Holds: []string{"tk-w2"}},
		{ID: "tk-d", Kind: NeedKindQuestion, Holds: []string{}},
	}
	if got := doc.Epics[0].Needs.Counted; !slices.EqualFunc(got, want, sameNeed) {
		t.Errorf("tk-e's Needs you = %+v, want %+v", got, want)
	}
	if got := doc.NeedsYou.Counted; !slices.EqualFunc(got, want, sameNeed) {
		t.Errorf("Needs you = %+v, want %+v, the same order as the epic's", got, want)
	}
	if r := doc.Rows["tk-pr"]; r.Ask != AskPullRequest || r.Signal != "needs-review" || !slices.Contains(doc.Epics[0].Queue.Queue, "tk-pr") {
		t.Errorf("tk-pr reads ask %q, signal %q, and the epic's queue is %v; want one row, a need in its queue", r.Ask, r.Signal, doc.Epics[0].Queue.Queue)
	}
	if got := doc.Rows["tk-w1"].Signal; got != "Waits on tk-pr" {
		t.Errorf("tk-w1 reads %q, want it to name the bead whose pull request it waits on", got)
	}
	if c := doc.Rows["tk-e"].Counts; c == nil || *c != (Counts{Needs: 4, Queue: 4}) {
		t.Errorf("tk-e counts %+v", c)
	}
}

// TestWorkUnderTwoParents builds work whose parent-child edges name two
// parents, in the order the row gives them, and holds each epic to the work it
// sits under, listed and counted once.
func TestWorkUnderTwoParents(t *testing.T) {
	parent := func(p string) listing.Edge { return listing.Edge{ID: p, Type: "parent-child"} }
	epic := func(id string, p int) bead {
		return bead{ID: id, Title: "Epic " + id, Status: "open", Priority: p, IssueType: "epic", Epic: listing.Epic{Hypothesis: "it works"}, CreatedAt: "2026-01-01"}
	}
	clear := func(id string) waits.Holds { return waits.Holds{ID: id, Status: waits.Clear} }
	empty := func(open, closed []bead, holds map[string]waits.Holds) *testRead {
		return &testRead{rig: "gc-toolkit", open: open, closed: closed, holds: holds, holding: map[string]prstatus.Holds{}, noFacts: map[string]bool{}}
	}
	entry := func(doc Document, e string) EpicEntry {
		for _, x := range doc.Epics {
			if x.ID == e {
				return x
			}
		}
		return EpicEntry{}
	}

	t.Run("a member whose first parent is a convoy sits under its epic", func(t *testing.T) {
		g := empty([]bead{epic("tk-e", 1)}, []bead{
			{ID: "tk-cv", Title: "input convoy", Status: "closed", IssueType: "convoy"},
			{ID: "tk-e.1", Title: "landed", Status: "closed", Priority: 2, IssueType: "task", Edges: []listing.Edge{parent("tk-cv"), parent("tk-e")}, CreatedAt: "2026-01-02"},
		}, map[string]waits.Holds{"tk-e": clear("tk-e")})
		doc := boardOf(t, g)
		if got := entry(doc, "tk-e").Closed; !slices.Equal(got, []string{"tk-e.1"}) {
			t.Errorf("tk-e lists closed %v, want tk-e.1", got)
		}
		if c := doc.Rows["tk-e"].Counts; c == nil || *c != (Counts{Closed: 1}) {
			t.Errorf("tk-e counts %+v, want 1 closed", c)
		}
	})

	t.Run("work under two epics that waits on a person is counted and asked under each", func(t *testing.T) {
		wq := waits.Wait{ID: "tk-q", Type: "blocks", Title: "which way?", Status: "open", IssueType: "gate", AwaitType: "human"}
		g := empty([]bead{
			epic("tk-e1", 1), epic("tk-e2", 2),
			{ID: "tk-q", Title: "which way?", Status: "open", Priority: 1, IssueType: "gate", AwaitType: "human", CreatedAt: "2026-01-02"},
			{ID: "tk-w", Title: "work under both", Status: "open", Priority: 2, IssueType: "task",
				Edges: []listing.Edge{parent("tk-e1"), parent("tk-e2"), {ID: "tk-q", Type: "blocks"}}, CreatedAt: "2026-01-03"},
		}, nil, map[string]waits.Holds{"tk-e1": clear("tk-e1"), "tk-e2": clear("tk-e2"), "tk-q": clear("tk-q"),
			"tk-w": {ID: "tk-w", Status: waits.Blocked, Waits: []waits.Wait{wq}}})
		g.holding["tk-w"] = prstatus.Holds{Gates: []person.Blocker{{ID: "tk-q", Title: "which way?", Status: "open", IssueType: "gate", AwaitType: "human"}}}
		doc := boardOf(t, g)
		for _, e := range []string{"tk-e1", "tk-e2"} {
			x := entry(doc, e)
			if !slices.Equal(x.Queue.Queue, []string{"tk-w"}) || !slices.EqualFunc(x.Needs.Counted, []Need{{ID: "tk-q", Kind: NeedKindQuestion, Holds: []string{"tk-w"}}}, sameNeed) {
				t.Errorf("%s lists %+v and %+v, want tk-w and its question", e, x.Queue, x.Needs)
			}
			if c := doc.Rows[e].Counts; c == nil || *c != (Counts{Needs: 1, Queue: 1}) {
				t.Errorf("%s counts %+v, want its question and tk-w", e, c)
			}
		}
		if n := doc.NeedsYou; n.Count != 1 || !slices.EqualFunc(n.Counted, []Need{{ID: "tk-q", Kind: NeedKindQuestion, Holds: []string{"tk-w"}}}, sameNeed) {
			t.Errorf("Needs you counts %d and lists %+v, want 1 and the question once", n.Count, n.Counted)
		}
	})
}

// TestAChildEpicIsAMember holds an epic's ruling to a child epic that carries
// a hypothesis of its own. It reads as an epic, not a Delivery, and it is a
// member all the same: its parent asks for no ruling while it is open, and
// asks for one once it has closed with the rest.
func TestAChildEpicIsAMember(t *testing.T) {
	under := []listing.Edge{{ID: "tk-e", Type: "parent-child"}}
	epic := bead{ID: "tk-e", Title: "Epic", Status: "open", Priority: 1, IssueType: "epic", Epic: listing.Epic{Hypothesis: "it works"}, CreatedAt: "2026-01-01"}
	done := bead{ID: "tk-e.1", Title: "done", Status: "closed", Priority: 2, IssueType: "task", Edges: under, CreatedAt: "2026-01-02"}
	childEpic := func(status string) bead {
		return bead{ID: "tk-e.2", Title: "Child epic", Status: status, Priority: 2, IssueType: "epic",
			Epic: listing.Epic{Hypothesis: "its part works"}, Edges: under, CreatedAt: "2026-01-03"}
	}
	read := func(members ...bead) Document {
		g := &testRead{rig: "gc-toolkit", holds: map[string]waits.Holds{}, holding: map[string]prstatus.Holds{}, noFacts: map[string]bool{}}
		for _, b := range append([]bead{epic}, members...) {
			if !isOpen(b) {
				g.closed = append(g.closed, b)
				continue
			}
			g.open = append(g.open, b)
			g.holds[b.ID] = waits.Holds{ID: b.ID, Status: waits.Clear}
		}
		return boardOf(t, g)
	}

	t.Run("an open child epic keeps its parent from a ruling", func(t *testing.T) {
		doc := read(done, childEpic("open"))
		if k := doc.Rows["tk-e.2"].Kind; k != KindEpic {
			t.Fatalf("the child epic reads as %q, want an epic", k)
		}
		if r := doc.Rows["tk-e"]; r.Ask != "" || r.Group == GroupWaitingOnYou {
			t.Errorf("tk-e asks %q in group %q while its child epic is open, want no ask", r.Ask, r.Group)
		}
		if n := doc.NeedsYou.Count; n != 0 {
			t.Errorf("Needs you counts %d while the child epic is open, want 0", n)
		}
	})

	t.Run("a closed child epic is a closed member", func(t *testing.T) {
		if r := read(childEpic("closed")).Rows["tk-e"]; r.Ask != AskRuling || r.Signal != signalNeedsRuling {
			t.Errorf("tk-e asks %q and reads %q once its only member closed, want a ruling", r.Ask, r.Signal)
		}
	})
}

// TestAParentCycleEndsItsPath walks parent-child edges that come back to a
// bead the walk has passed: tk-c1 and tk-c2 name each other as parents, and
// tk-c2 also names epic tk-a. The walk ends, and tk-a lists each of them once.
func TestAParentCycleEndsItsPath(t *testing.T) {
	g := graph()
	parent := func(p string) listing.Edge { return listing.Edge{ID: p, Type: "parent-child"} }
	g.open = append(g.open,
		bead{ID: "tk-c1", Title: "one half", Status: "open", Priority: 2, IssueType: "task",
			Edges: []listing.Edge{parent("tk-c2")}, CreatedAt: "2026-01-11"},
		bead{ID: "tk-c2", Title: "other half", Status: "open", Priority: 2, IssueType: "task",
			Edges: []listing.Edge{parent("tk-c1"), parent("tk-a")}, CreatedAt: "2026-01-12"},
	)
	for _, id := range []string{"tk-c1", "tk-c2"} {
		g.holds[id] = waits.Holds{ID: id, Status: waits.Clear}
	}
	doc := boardOf(t, g)
	q := doc.Epics[0].Queue
	listed := append(append(append([]string{}, q.Queue...), q.NotScheduled...), q.Unread...)
	for _, id := range []string{"tk-c1", "tk-c2"} {
		if n := len(slices.DeleteFunc(slices.Clone(listed), func(x string) bool { return x != id })); n != 1 {
			t.Errorf("tk-a lists %s %d times, want once: %v", id, n, listed)
		}
	}
}

// TestAConversationAnsweringTwoQuestions holds one store to one document: a
// conversation that answers two questions stands in the first of them, so the
// work it holds up is held by that question on every build.
func TestAConversationAnsweringTwoQuestions(t *testing.T) {
	g := graph()
	g.open = append(g.open,
		bead{ID: "tk-b.3", Title: "talked about", Status: "open", Priority: 2, IssueType: "task",
			Edges: []listing.Edge{{ID: "tk-b", Type: "parent-child"}}, CreatedAt: "2026-01-11"},
		bead{ID: "tk-q2", Title: "and which?", Status: "open", Priority: 1, IssueType: "gate", AwaitType: "human", CreatedAt: "2026-01-11"},
		bead{ID: "tk-c", Title: "talk it through", Status: "open", Priority: 1, IssueType: "task", Assignee: "human", CreatedAt: "2026-01-11",
			Edges: []listing.Edge{{ID: "tk-b.3", Type: "tracks"}, {ID: "tk-q2", Type: "replies-to"}, {ID: "tk-q", Type: "replies-to"}}},
	)
	for _, id := range []string{"tk-q2", "tk-c"} {
		g.holds[id] = waits.Holds{ID: id, Status: waits.Clear}
	}
	conv := person.Blocker{ID: "tk-c", Status: "open", IssueType: "task", Assignee: "human"}
	g.holds["tk-b.3"] = waits.Holds{ID: "tk-b.3", Status: waits.Blocked, Waits: []waits.Wait{{ID: "tk-c", Type: "blocks", Status: "open", IssueType: "task"}}}
	g.holding["tk-b.3"] = prstatus.Holds{Owed: []person.Blocker{conv}}
	for range 20 {
		doc := boardOf(t, g)
		if !slices.Contains(doc.Rows["tk-q"].Holds, "tk-b.3") || slices.Contains(doc.Rows["tk-q2"].Holds, "tk-b.3") {
			t.Fatalf("tk-q holds %v and tk-q2 holds %v, want tk-b.3 under the first question its conversation answers",
				doc.Rows["tk-q"].Holds, doc.Rows["tk-q2"].Holds)
		}
	}
}

// TestAConversationThatStaysAndOneThatHolds holds the board to the stay's
// record. A conversation left open under its sitting over the work it sent
// waits for that work and is no need. One its sitting claimed back to hold,
// keeping the edge an earlier stay left onto work still out, owes the operator
// an answer, so Needs you counts it.
func TestAConversationThatStaysAndOneThatHolds(t *testing.T) {
	for _, c := range []struct {
		name, status string
		need         bool
		group        Group
		signal       string
	}{
		{name: "a stay", status: "open", group: GroupQueued, signal: "Waits on tk-w"},
		{name: "a hold over an earlier stay's work", status: "in_progress", need: true, group: GroupWaitingOnYou, signal: "In conversation"},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := graph()
			g.open = append(g.open,
				bead{ID: "tk-w", Title: "the work it sent", Status: "open", Priority: 2, IssueType: "task", CreatedAt: "2026-01-11"},
				bead{ID: "tk-c", Title: "talk it through", Status: c.status, Priority: 1, IssueType: "task",
					Assignee: "gc-toolkit/gc-toolkit.tk-c", CreatedAt: "2026-01-11",
					Edges: []listing.Edge{{ID: "tk-b.1", Type: "tracks"}, {ID: "tk-w", Type: "blocks"}}},
			)
			g.holds["tk-w"] = waits.Holds{ID: "tk-w", Status: waits.Clear}
			g.holds["tk-c"] = waits.Holds{ID: "tk-c", Status: waits.Blocked,
				Waits: []waits.Wait{{ID: "tk-w", Type: "blocks", Title: "the work it sent", Status: "open", IssueType: "task"}}}
			doc := boardOf(t, g)
			on := func(ns []Need) bool { return slices.ContainsFunc(ns, func(n Need) bool { return n.ID == "tk-c" }) }
			if counted, uncounted := on(doc.NeedsYou.Counted), on(doc.NeedsYou.NotCounted); counted != c.need || uncounted {
				t.Errorf("Needs you counts tk-c: %v, and lists it uncounted: %v, want %v and false", counted, uncounted, c.need)
			}
			if r := doc.Rows["tk-c"]; r.Group != c.group || r.Signal != c.signal {
				t.Errorf("tk-c reads %q in %q, want %q in %q", r.Signal, r.Group, c.signal, c.group)
			}
		})
	}
}

// TestAStayItsSittingHasHandedBackSince holds the board to the stay's mark. A
// conversation its sitting stays in over its stay's gate waits for the work
// while the stay's own hand-back is its latest. Once its sitting records a
// later one, the conversation waits for you, and Needs you counts it.
func TestAStayItsSittingHasHandedBackSince(t *testing.T) {
	mark := handback.Stay{Gate: "tk-sg", At: "2026-01-11T10:00:00Z"}
	for _, c := range []struct {
		name, at string
		need     bool
		group    Group
		signal   string
	}{
		{name: "the stay's own hand-back the latest", at: mark.At, group: GroupQueued, signal: "Waits on tk-sg"},
		{name: "a hand-back since", at: "2026-01-11T10:05:00Z", need: true, group: GroupWaitingOnYou,
			signal: "Conversation waits for you"},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := graph()
			sg := waits.Wait{ID: "tk-sg", Type: "blocks", Title: "back when tk-b.1 needs your review", Status: "open",
				IssueType: "gate", AwaitType: "gctk:needs-review"}
			g.open = append(g.open,
				bead{ID: sg.ID, Title: sg.Title, Status: "open", Priority: 2, IssueType: "gate", AwaitType: sg.AwaitType,
					CreatedAt: "2026-01-11"},
				bead{ID: "tk-c", Title: "talk it through", Status: "open", Priority: 1, IssueType: "task",
					Assignee: "gc-toolkit/gc-toolkit.tk-c", CreatedAt: "2026-01-11",
					Edges:    []listing.Edge{{ID: "tk-b.1", Type: "tracks"}, {ID: sg.ID, Type: "blocks"}},
					Handback: handback.Handback{Text: "the work is back", At: c.at, Stay: mark}},
			)
			g.holds[sg.ID] = waits.Holds{ID: sg.ID, Status: waits.Clear}
			g.holds["tk-c"] = waits.Holds{ID: "tk-c", Status: waits.Blocked, Waits: []waits.Wait{sg}}
			doc := boardOf(t, g)
			counted := slices.ContainsFunc(doc.NeedsYou.Counted, func(n Need) bool {
				return n.ID == "tk-c" && n.Kind == NeedKindWaitsForYou
			})
			if counted != c.need || slices.ContainsFunc(doc.NeedsYou.NotCounted, func(n Need) bool { return n.ID == "tk-c" }) {
				t.Errorf("Needs you counts tk-c as a conversation that waits for you: %v, want %v; needs %+v",
					counted, c.need, doc.NeedsYou)
			}
			if r := doc.Rows["tk-c"]; r.Group != c.group || r.Signal != c.signal {
				t.Errorf("tk-c reads %q in %q, want %q in %q", r.Signal, r.Group, c.signal, c.group)
			}
		})
	}
}

// TestAPullRequestThatWaitsOnAStay holds a pull request whose merge its
// conversation holds to the stay that conversation keeps: the conversation
// waits on the rework it sent, so neither it nor its pull request is the
// operator's move until that rework closes. Then the conversation is, and the
// pull request, which nothing else holds, is listed beneath it and reads what
// it waits on. The pull request's facts and what holds each row come from
// prstatus over the same beads, as gather reads them.
func TestAPullRequestThatWaitsOnAStay(t *testing.T) {
	sitting := "gc-toolkit/gc-toolkit.tk-c"
	for _, c := range []struct {
		name, rework      string
		counted, cHolds   []string
		prGroup, cGroup   Group
		prSignal, cSignal string
	}{
		{name: "while the rework is out", rework: "in_progress",
			prGroup: GroupQueued, prSignal: "Pull request #7", cGroup: GroupQueued, cSignal: "Waits on tk-rw"},
		{name: "once the rework has closed", rework: "closed", counted: []string{"tk-c"}, cHolds: []string{"tk-pr"},
			prGroup: GroupWaitingOnYou, prSignal: "In conversation", cGroup: GroupWaitingOnYou, cSignal: "In conversation"},
	} {
		t.Run(c.name, func(t *testing.T) {
			prMeta := map[string]string{"merge_result": "pull_request_pending"}
			store := fixture.NewStore([]fixture.Bead{
				{ID: "tk-pr", Title: "the change", Status: "open", IssueType: "task", WaitsOn: []string{"tk-c", "tk-rw"}, Metadata: prMeta},
				{ID: "tk-c", Title: "should this land as built?", Status: "open", IssueType: "task", Assignee: sitting,
					Tracks: []string{"tk-pr"}, WaitsOn: []string{"tk-rw"}},
				{ID: "tk-rw", Title: "rework the change", Status: c.rework, IssueType: "task",
					Metadata: map[string]string{"task_kind": "rework", "anchor_bead": "tk-pr", "source_ruling_bead": "tk-c"}},
			})
			wait := func(id, title, status string) waits.Wait {
				return waits.Wait{ID: id, Type: "blocks", Title: title, Status: status, IssueType: "task"}
			}
			conv := wait("tk-c", "should this land as built?", "open")
			rework := wait("tk-rw", "rework the change", c.rework)
			anchor := bead{ID: "tk-pr", Title: "the change", Status: "open", Priority: 2, IssueType: "task", MergeResult: "pull_request_pending", PRNumber: "7",
				Assignee: "gc-toolkit/refinery", CreatedAt: "2026-01-01",
				Edges: []listing.Edge{{ID: "tk-c", Type: "blocks"}, {ID: "tk-rw", Type: "blocks"}}}
			cb := bead{ID: "tk-c", Title: "should this land as built?", Status: "open", Priority: 2, IssueType: "task", Assignee: sitting,
				CreatedAt: "2026-01-02", Edges: []listing.Edge{{ID: "tk-pr", Type: "tracks"}, {ID: "tk-rw", Type: "blocks"}}}
			g := &testRead{rig: "gc-toolkit", open: []bead{anchor, cb},
				holds: map[string]waits.Holds{
					"tk-pr": {ID: "tk-pr", Status: waits.Blocked, Waits: []waits.Wait{conv}, InFlight: "carries merge_result"},
					"tk-c":  {ID: "tk-c", Status: waits.Clear},
				},
				noFacts: map[string]bool{},
				// The pull request has no approval and waits on the conversation.
				answers: map[string]pr.Answer{"tk-pr": {Conditions: []pr.Condition{{Kind: pr.KindApproval}, {Kind: pr.KindWait, ID: "tk-c"}}}}}
			if c.rework != "closed" {
				g.open = append(g.open, bead{ID: "tk-rw", Title: "rework the change", Status: c.rework, Priority: 2, IssueType: "task",
					Assignee: "gc-toolkit/gc-toolkit.polecat-1", Anchor: "tk-pr", CreatedAt: "2026-01-03"})
				g.holds["tk-pr"] = waits.Holds{ID: "tk-pr", Status: waits.Blocked, Waits: []waits.Wait{conv, rework}, InFlight: "carries merge_result"}
				g.holds["tk-c"] = waits.Holds{ID: "tk-c", Status: waits.Blocked, Waits: []waits.Wait{rework}}
				g.holds["tk-rw"] = waits.Holds{ID: "tk-rw", Status: waits.Clear, InFlight: "claimed"}
			}
			g.prs = store
			doc := boardOf(t, g)
			var counted []string
			for _, n := range doc.NeedsYou.Counted {
				counted = append(counted, n.ID)
			}
			slices.Sort(counted)
			if !slices.Equal(counted, c.counted) {
				t.Errorf("Needs you counts %v, want %v", counted, c.counted)
			}
			if r := doc.Rows["tk-pr"]; r.Group != c.prGroup || r.Signal != c.prSignal {
				t.Errorf("tk-pr reads %q in %q, want %q in %q", r.Signal, r.Group, c.prSignal, c.prGroup)
			}
			if r := doc.Rows["tk-c"]; r.Group != c.cGroup || r.Signal != c.cSignal {
				t.Errorf("tk-c reads %q in %q, want %q in %q", r.Signal, r.Group, c.cSignal, c.cGroup)
			}
			if r := doc.Rows["tk-pr"]; r.Ask != "" || len(r.Reasons) != 0 {
				t.Errorf("tk-pr asks %q for %+v, want no ask of its own", r.Ask, r.Reasons)
			}
			if h := doc.Rows["tk-c"].Holds; !slices.Equal(h, c.cHolds) && (len(h) > 0 || len(c.cHolds) > 0) {
				t.Errorf("tk-c lists %v beneath it, want %v", h, c.cHolds)
			}
		})
	}
}

// TestAPullRequestBehindAStayItsSittingHandedBackSince reads the stay's mark
// as the store records it. A pull request whose conversation's sitting stays
// over its stay's gate is no one's move while the stay's own hand-back is the
// conversation's latest. Once the sitting records a later one, the
// conversation waits for you, and the pull request beneath it reads the same.
func TestAPullRequestBehindAStayItsSittingHandedBackSince(t *testing.T) {
	sitting := "gc-toolkit/gc-toolkit.tk-c"
	stayAt := "2026-01-11T10:00:00Z"
	for _, c := range []struct {
		name, at          string
		counted, cHolds   []string
		prGroup, cGroup   Group
		prSignal, cSignal string
	}{
		{name: "the stay's own hand-back the latest", at: stayAt,
			prGroup: GroupQueued, prSignal: "Pull request #7", cGroup: GroupQueued, cSignal: "Waits on tk-sg"},
		{name: "a hand-back since", at: "2026-01-11T10:05:00Z", counted: []string{"tk-c"}, cHolds: []string{"tk-pr"},
			prGroup: GroupWaitingOnYou, prSignal: "Conversation waits for you",
			cGroup: GroupWaitingOnYou, cSignal: "Conversation waits for you"},
	} {
		t.Run(c.name, func(t *testing.T) {
			handedBack := map[string]string{"gc.handback": "the rework is back", "gc.handback_at": c.at,
				"gc.stay_handback": `{"gate":"tk-sg","at":"` + stayAt + `"}`}
			store := fixture.NewStore([]fixture.Bead{
				{ID: "tk-pr", Title: "the change", Status: "open", IssueType: "task", WaitsOn: []string{"tk-c"},
					Metadata: map[string]string{"merge_result": "pull_request_pending"}},
				{ID: "tk-c", Title: "should this land as built?", Status: "open", IssueType: "task", Assignee: sitting,
					Tracks: []string{"tk-pr"}, WaitsOn: []string{"tk-sg"}, Metadata: handedBack},
				{ID: "tk-sg", Title: "back when tk-rw lands", Status: "open", IssueType: "gate", AwaitType: "gctk:needs-review"},
				{ID: "tk-rw", Title: "rework the change", Status: "in_progress", IssueType: "task",
					Metadata: map[string]string{"task_kind": "rework", "anchor_bead": "tk-pr", "source_ruling_bead": "tk-c"}},
			})
			conv := waits.Wait{ID: "tk-c", Type: "blocks", Title: "should this land as built?", Status: "open", IssueType: "task"}
			sg := waits.Wait{ID: "tk-sg", Type: "blocks", Title: "back when tk-rw lands", Status: "open", IssueType: "gate",
				AwaitType: "gctk:needs-review"}
			g := &testRead{rig: "gc-toolkit", open: []bead{
				{ID: "tk-pr", Title: "the change", Status: "open", Priority: 2, IssueType: "task", MergeResult: "pull_request_pending",
					PRNumber: "7", Assignee: "gc-toolkit/refinery", CreatedAt: "2026-01-01", Edges: []listing.Edge{{ID: "tk-c", Type: "blocks"}}},
				{ID: "tk-c", Title: "should this land as built?", Status: "open", Priority: 2, IssueType: "task", Assignee: sitting,
					CreatedAt: "2026-01-02", Edges: []listing.Edge{{ID: "tk-pr", Type: "tracks"}, {ID: "tk-sg", Type: "blocks"}},
					Handback: handback.Handback{Text: "the rework is back", At: c.at, Stay: handback.Stay{Gate: "tk-sg", At: stayAt}}},
				{ID: "tk-sg", Title: "back when tk-rw lands", Status: "open", Priority: 2, IssueType: "gate", AwaitType: sg.AwaitType,
					CreatedAt: "2026-01-02"},
				{ID: "tk-rw", Title: "rework the change", Status: "in_progress", Priority: 2, IssueType: "task",
					Assignee: "gc-toolkit/gc-toolkit.polecat-1", Anchor: "tk-pr", CreatedAt: "2026-01-03"},
			},
				holds: map[string]waits.Holds{
					"tk-pr": {ID: "tk-pr", Status: waits.Blocked, Waits: []waits.Wait{conv}, InFlight: "carries merge_result"},
					"tk-c":  {ID: "tk-c", Status: waits.Blocked, Waits: []waits.Wait{sg}},
					"tk-sg": {ID: "tk-sg", Status: waits.Clear},
					"tk-rw": {ID: "tk-rw", Status: waits.Clear, InFlight: "claimed"},
				},
				noFacts: map[string]bool{},
				answers: map[string]pr.Answer{"tk-pr": {Conditions: []pr.Condition{{Kind: pr.KindApproval}, {Kind: pr.KindWait, ID: "tk-c"}}}},
				prs:     store}
			doc := boardOf(t, g)
			var counted []string
			for _, n := range doc.NeedsYou.Counted {
				counted = append(counted, n.ID)
			}
			if !slices.Equal(counted, c.counted) {
				t.Errorf("Needs you counts %v, want %v", counted, c.counted)
			}
			if r := doc.Rows["tk-pr"]; r.Group != c.prGroup || r.Signal != c.prSignal {
				t.Errorf("tk-pr reads %q in %q, want %q in %q", r.Signal, r.Group, c.prSignal, c.prGroup)
			}
			if r := doc.Rows["tk-c"]; r.Group != c.cGroup || r.Signal != c.cSignal {
				t.Errorf("tk-c reads %q in %q, want %q in %q", r.Signal, r.Group, c.cSignal, c.cGroup)
			}
			if h := doc.Rows["tk-c"].Holds; !slices.Equal(h, c.cHolds) && (len(h) > 0 || len(c.cHolds) > 0) {
				t.Errorf("tk-c lists %v beneath it, want %v", h, c.cHolds)
			}
		})
	}
}

// onNeedsYou reports whether a Needs you view lists id, counted or not.
func onNeedsYou(v NeedsYou, id string) bool {
	has := func(n Need) bool { return n.ID == id }
	return slices.ContainsFunc(v.Counted, has) || slices.ContainsFunc(v.NotCounted, has)
}

// TestADecisionThatWaitsOnItsWork holds a decision to the record a ruling that
// sends work leaves: the decision open, with a `blocks` edge onto that work.
// While the work is out the decision is no person's move, so it is no need and
// reads as waiting on that work, in Queued. Once the work closes it is the
// operator's question again. A decision whose only wait is a gate is the
// operator's question all along.
func TestADecisionThatWaitsOnItsWork(t *testing.T) {
	work := waits.Wait{ID: "tk-w", Type: "blocks", Title: "the work it sent", Status: "open", IssueType: "task"}
	gate := waits.Wait{ID: "tk-q", Type: "blocks", Title: "which way?", Status: "open", IssueType: "gate", AwaitType: "human"}
	for _, c := range []struct {
		name   string
		holds  waits.Holds
		ask    Ask
		group  Group
		signal string
	}{
		{name: "while the work is out", holds: waits.Holds{ID: "tk-d", Status: waits.Blocked, Waits: []waits.Wait{work}},
			group: GroupQueued, signal: "Waits on tk-w"},
		{name: "once the work has closed", holds: waits.Holds{ID: "tk-d", Status: waits.Clear},
			ask: AskQuestion, group: GroupWaitingOnYou, signal: "Question"},
		{name: "while only a gate holds it", holds: waits.Holds{ID: "tk-d", Status: waits.Blocked, Waits: []waits.Wait{gate}},
			ask: AskQuestion, group: GroupWaitingOnYou, signal: "Question"},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := graph()
			g.open = append(g.open,
				bead{ID: "tk-d", Title: "keep the old flag?", Status: "open", Priority: 1, IssueType: "decision", CreatedAt: "2026-01-11",
					Edges: []listing.Edge{{ID: "tk-w", Type: "blocks"}}},
				bead{ID: "tk-w", Title: "the work it sent", Status: "open", Priority: 2, IssueType: "task", CreatedAt: "2026-01-11",
					RoutedTo: "gc-toolkit/gc-toolkit.polecat"})
			g.holds["tk-d"] = c.holds
			g.holds["tk-w"] = waits.Holds{ID: "tk-w", Status: waits.Clear}
			if c.holds.Status == waits.Blocked {
				var owed prstatus.Holds
				for _, w := range c.holds.Waits {
					if person.IsHumanGate(w.IssueType, w.AwaitType) {
						owed.Gates = append(owed.Gates, person.Blocker{ID: w.ID, Title: w.Title, Status: w.Status, IssueType: w.IssueType, AwaitType: w.AwaitType})
					}
				}
				g.holding["tk-d"] = owed
			}
			doc := boardOf(t, g)
			r := doc.Rows["tk-d"]
			if r.Ask != c.ask || r.Group != c.group || r.Signal != c.signal {
				t.Errorf("tk-d reads ask %q, %q in %q, want ask %q, %q in %q", r.Ask, r.Signal, r.Group, c.ask, c.signal, c.group)
			}
			if listed := onNeedsYou(doc.NeedsYou, "tk-d"); listed != (c.ask != "") {
				t.Errorf("Needs you lists tk-d: %v, want %v", listed, c.ask != "")
			}
		})
	}
}

// TestAPullRequestThatWaitsOnARuledDecision holds a pull request whose merge a
// decision holds to the work that decision's ruling sent: while that work is
// out neither the decision nor the pull request is the operator's move. Once it
// closes the decision is, and the pull request, which nothing else holds, is
// listed beneath it and waits on its answer. The pull request's facts and what
// holds each row come from prstatus over the same beads, as gather reads them.
func TestAPullRequestThatWaitsOnARuledDecision(t *testing.T) {
	for _, c := range []struct {
		name, work        string
		counted, dHolds   []string
		prGroup, dGroup   Group
		prSignal, dSignal string
	}{
		{name: "while the work is out", work: "open",
			prGroup: GroupQueued, prSignal: "Pull request #7", dGroup: GroupQueued, dSignal: "Waits on tk-w"},
		{name: "once the work has closed", work: "closed", counted: []string{"tk-d"}, dHolds: []string{"tk-pr"},
			prGroup: GroupWaitingOnYou, prSignal: "Waits on your answer", dGroup: GroupWaitingOnYou, dSignal: "Question"},
	} {
		t.Run(c.name, func(t *testing.T) {
			prMeta := map[string]string{"merge_result": "pull_request_pending"}
			store := fixture.NewStore([]fixture.Bead{
				{ID: "tk-pr", Title: "the change", Status: "open", IssueType: "task", WaitsOn: []string{"tk-d"}, Metadata: prMeta},
				{ID: "tk-d", Title: "keep the old flag?", Status: "open", IssueType: "decision", WaitsOn: []string{"tk-w"}},
				{ID: "tk-w", Title: "drop the flag's callers", Status: c.work, IssueType: "task"},
			})
			decision := waits.Wait{ID: "tk-d", Type: "blocks", Title: "keep the old flag?", Status: "open", IssueType: "decision"}
			anchor := bead{ID: "tk-pr", Title: "the change", Status: "open", Priority: 2, IssueType: "task", MergeResult: "pull_request_pending", PRNumber: "7",
				Assignee: "gc-toolkit/refinery", CreatedAt: "2026-01-01", Edges: []listing.Edge{{ID: "tk-d", Type: "blocks"}}}
			d := bead{ID: "tk-d", Title: "keep the old flag?", Status: "open", Priority: 2, IssueType: "decision",
				CreatedAt: "2026-01-02", Edges: []listing.Edge{{ID: "tk-w", Type: "blocks"}}}
			g := &testRead{rig: "gc-toolkit", open: []bead{anchor, d},
				holds: map[string]waits.Holds{
					"tk-pr": {ID: "tk-pr", Status: waits.Blocked, Waits: []waits.Wait{decision}, InFlight: "carries merge_result"},
					"tk-d":  {ID: "tk-d", Status: waits.Clear},
				},
				noFacts: map[string]bool{},
				// The pull request is approved and waits on the decision.
				answers: map[string]pr.Answer{"tk-pr": {Conditions: []pr.Condition{{Kind: pr.KindWait, ID: "tk-d"}}}}}
			if c.work != "closed" {
				g.open = append(g.open, bead{ID: "tk-w", Title: "drop the flag's callers", Status: "open", Priority: 2, IssueType: "task",
					RoutedTo: "gc-toolkit/gc-toolkit.polecat", CreatedAt: "2026-01-03"})
				g.holds["tk-d"] = waits.Holds{ID: "tk-d", Status: waits.Blocked,
					Waits: []waits.Wait{{ID: "tk-w", Type: "blocks", Title: "drop the flag's callers", Status: "open", IssueType: "task"}}}
				g.holds["tk-w"] = waits.Holds{ID: "tk-w", Status: waits.Clear}
			}
			g.prs = store
			doc := boardOf(t, g)
			var counted []string
			for _, n := range doc.NeedsYou.Counted {
				counted = append(counted, n.ID)
			}
			slices.Sort(counted)
			if !slices.Equal(counted, c.counted) {
				t.Errorf("Needs you counts %v, want %v", counted, c.counted)
			}
			if r := doc.Rows["tk-pr"]; r.Group != c.prGroup || r.Signal != c.prSignal {
				t.Errorf("tk-pr reads %q in %q, want %q in %q", r.Signal, r.Group, c.prSignal, c.prGroup)
			}
			if r := doc.Rows["tk-d"]; r.Group != c.dGroup || r.Signal != c.dSignal {
				t.Errorf("tk-d reads %q in %q, want %q in %q", r.Signal, r.Group, c.dSignal, c.dGroup)
			}
			if r := doc.Rows["tk-pr"]; r.Ask != "" || len(r.Reasons) != 0 {
				t.Errorf("tk-pr asks %q for %+v, want no ask of its own", r.Ask, r.Reasons)
			}
			if h := doc.Rows["tk-d"].Holds; !slices.Equal(h, c.dHolds) && (len(h) > 0 || len(c.dHolds) > 0) {
				t.Errorf("tk-d lists %v beneath it, want %v", h, c.dHolds)
			}
		})
	}
}

// TestAPullRequestHeldOnlyByWhatItWaitsOn holds a pull request whose
// needs-attention rests on the beads that hold it, or that another pull request
// holds, which it reads waiting-on-pr for, to one entry on Needs you: it is
// listed beneath the need of each, reads what it waits on, and counts nowhere
// of its own. One that no need lists stays a need, so no pull request
// leaves Needs you, and one with a reason of its own beside them is a need of
// its own and is listed beneath theirs too. Standing asked about the pull
// request alone, as `gctk bead stands` asks it, gives the answer the board's
// row reads. The pull requests' facts and what holds each row come from
// prstatus over the same beads, and each pull request on Gas Town's pending
// record stands where the evaluator's answer says.
func TestAPullRequestHeldOnlyByWhatItWaitsOn(t *testing.T) {
	type pull struct {
		waitsOn      []string
		answer       pr.Answer
		awaitsReview bool
	}
	wait := func(id string) pr.Condition { return pr.Condition{Kind: pr.KindWait, ID: id} }
	q := bead{ID: "tk-q", Title: "which way?", Status: "open", Priority: 2, IssueType: "gate", AwaitType: "human", CreatedAt: "2026-01-02"}
	x := bead{ID: "tk-x", Title: "a question on no row of the board", Status: "open", Priority: 2, IssueType: "gate", AwaitType: "human",
		CreatedAt: "2026-01-02"}
	for _, c := range []struct {
		name     string
		a, b     *pull
		asks     map[string]Ask
		counted  []string
		qHolds   []string
		bHolds   []string
		aSignal  string
		aReasons int
		aState   string
	}{
		{name: "a pull request a question alone holds is listed beneath it",
			a:    &pull{waitsOn: []string{"tk-q"}, answer: pr.Answer{Conditions: []pr.Condition{wait("tk-q")}}},
			asks: map[string]Ask{"tk-q": AskQuestion}, counted: []string{"tk-q"}, qHolds: []string{"tk-a"}, aSignal: "Waits on your answer"},
		{name: "one whose question no need on the board lists stays a need",
			a:    &pull{waitsOn: []string{"tk-x"}, answer: pr.Answer{Conditions: []pr.Condition{wait("tk-x")}}},
			asks: map[string]Ask{"tk-a": AskPullRequest, "tk-q": AskQuestion}, counted: []string{"tk-a", "tk-q"}, aSignal: "needs-attention", aReasons: 1},
		{name: "one held by a question and by a reason of its own is a need, and listed beneath the question too",
			a:    &pull{waitsOn: []string{"tk-q"}, answer: pr.Answer{Conditions: []pr.Condition{{Kind: pr.KindHold}, wait("tk-q")}}},
			asks: map[string]Ask{"tk-a": AskPullRequest, "tk-q": AskQuestion}, counted: []string{"tk-a", "tk-q"}, qHolds: []string{"tk-a"},
			aSignal: "needs-attention", aReasons: 2},
		{name: "one held by another pull request's review is listed beneath that pull request",
			a:    &pull{waitsOn: []string{"tk-b"}, answer: pr.Answer{Conditions: []pr.Condition{wait("tk-b")}}},
			b:    &pull{awaitsReview: true, answer: pr.Answer{Conditions: []pr.Condition{{Kind: pr.KindApproval}}}},
			asks: map[string]Ask{"tk-b": AskPullRequest, "tk-q": AskQuestion}, counted: []string{"tk-b", "tk-q"}, bHolds: []string{"tk-a"},
			aSignal: "Waits on tk-b", aState: "waiting-on-pr"},
		{name: "a chain through another pull request a question holds ends beneath the question, which holds both",
			a:    &pull{waitsOn: []string{"tk-b"}, answer: pr.Answer{Conditions: []pr.Condition{wait("tk-b")}}},
			b:    &pull{waitsOn: []string{"tk-q"}, answer: pr.Answer{Conditions: []pr.Condition{wait("tk-q")}}},
			asks: map[string]Ask{"tk-q": AskQuestion}, counted: []string{"tk-q"}, qHolds: []string{"tk-a", "tk-b"}, aSignal: "Waits on tk-b",
			aState: "waiting-on-pr"},
	} {
		t.Run(c.name, func(t *testing.T) {
			titles := map[string]string{"tk-a": "the change", "tk-b": "the other change", "tk-q": q.Title, "tk-x": x.Title}
			fixed := []fixture.Bead{
				{ID: "tk-q", Title: q.Title, Status: "open", IssueType: "gate", AwaitType: "human"},
				{ID: "tk-x", Title: x.Title, Status: "open", IssueType: "gate", AwaitType: "human"},
			}
			g := &testRead{rig: "gc-toolkit", open: []bead{q},
				holds:   map[string]waits.Holds{"tk-q": {ID: "tk-q", Status: waits.Clear}},
				noFacts: map[string]bool{}, answers: map[string]pr.Answer{}}
			for _, side := range []struct {
				id, n string
				p     *pull
			}{{"tk-a", "7", c.a}, {"tk-b", "8", c.b}} {
				if side.p == nil {
					continue
				}
				meta := map[string]string{"merge_result": "pull_request_pending"}
				if side.p.awaitsReview {
					meta["pr_head_sha"], meta["pr_github_read"] = "h", awaitingReview
				}
				fixed = append(fixed, fixture.Bead{ID: side.id, Title: titles[side.id], Status: "blocked", IssueType: "task",
					WaitsOn: side.p.waitsOn, Metadata: meta})
				row := bead{ID: side.id, Title: titles[side.id], Status: "blocked", Priority: 1, IssueType: "task",
					MergeResult: "pull_request_pending", PRNumber: side.n, Assignee: "gc-toolkit/refinery", CreatedAt: "2026-01-01"}
				h := waits.Holds{ID: side.id, Status: waits.Clear, InFlight: "carries merge_result"}
				for _, w := range side.p.waitsOn {
					row.Edges = append(row.Edges, listing.Edge{ID: w, Type: "blocks"})
					far := map[string]string{"tk-q": "gate", "tk-x": "gate"}[w]
					wt := waits.Wait{ID: w, Type: "blocks", Title: titles[w], Status: "open", IssueType: "task"}
					if far == "gate" {
						wt.IssueType, wt.AwaitType = "gate", "human"
					}
					h.Status = waits.Blocked
					h.Waits = append(h.Waits, wt)
				}
				g.open = append(g.open, row)
				g.holds[side.id] = h
				g.answers[side.id] = side.p.answer
			}
			g.prs = fixture.NewStore(fixed)
			doc := boardOf(t, g)
			for _, id := range []string{"tk-a", "tk-b", "tk-q"} {
				if r, ok := doc.Rows[id]; ok && r.Ask != c.asks[id] {
					t.Errorf("%s asks %q, want %q", id, r.Ask, c.asks[id])
				}
			}
			var counted []string
			for _, n := range doc.NeedsYou.Counted {
				counted = append(counted, n.ID)
			}
			slices.Sort(counted)
			if !slices.Equal(counted, c.counted) {
				t.Errorf("Needs you counts %v, want %v", counted, c.counted)
			}
			for id, want := range map[string][]string{"tk-q": c.qHolds, "tk-b": c.bHolds} {
				got := slices.Sorted(slices.Values(doc.Rows[id].Holds))
				if !slices.Equal(got, want) && (len(got) > 0 || len(want) > 0) {
					t.Errorf("%s lists %v beneath it, want %v", id, got, want)
				}
			}
			r := doc.Rows["tk-a"]
			if r.Signal != c.aSignal || r.Group != GroupWaitingOnYou || len(r.Reasons) != c.aReasons {
				t.Errorf("tk-a reads %q in %q with %d reasons, want %q in %q with %d", r.Signal, r.Group, len(r.Reasons),
					c.aSignal, GroupWaitingOnYou, c.aReasons)
			}
			state := cmp.Or(c.aState, "needs-attention")
			if r.PullRequest == nil || r.PullRequest.Number != "7" || r.PullRequest.State != state {
				t.Errorf("tk-a's pull request reads %+v, want #7 at %s, its label's state", r.PullRequest, state)
			}
			board, err := standing.Read(rowIDs(&gathered{open: g.open, closed: g.closed}), storeOf{g})
			if err != nil {
				t.Fatal(err)
			}
			alone, err := standing.Read([]string{"tk-a"}, storeOf{g})
			if err != nil {
				t.Fatal(err)
			}
			want, _ := board.Answer("tk-a")
			got, _ := alone.Answer("tk-a")
			if !reflect.DeepEqual(got, want) || groupOf(got.Group) != r.Group || (got.Rule == standing.RuleAsk) != (r.Ask != "") {
				t.Errorf("asked about tk-a alone, standing answers %+v, where the board's row reads %q in %q asking %q from %+v",
					got, r.Signal, r.Group, r.Ask, want)
			}
		})
	}
}

// TestADecisionAConversationHolds holds a decision an open conversation tracks
// to that conversation's state, as a question a conversation replies to is: it
// reads the conversation's words and names it, so the page rejoins it, and the
// conversation's own row is no need of its own. A decision that waits on the
// work a ruling sent is no question even then, so its conversation is its own
// need.
func TestADecisionAConversationHolds(t *testing.T) {
	sitting := "gc-toolkit/gc-toolkit.tk-c"
	work := waits.Wait{ID: "tk-w", Type: "blocks", Title: "the work it sent", Status: "open", IssueType: "task"}
	for _, c := range []struct {
		name, status, assignee string
		waiting                bool
		dAsk, cAsk             Ask
		dSignal                string
		need                   NeedKind
	}{
		{name: "in the operator's queue", status: "open", assignee: "human",
			dAsk: AskQuestion, dSignal: "Conversation waits for you", need: NeedKindQuestion},
		{name: "held by a sitting", status: "in_progress", assignee: sitting,
			dAsk: AskQuestion, dSignal: "In conversation", need: NeedKindInConversation},
		{name: "held by a sitting while the work a ruling sent is out", status: "in_progress", assignee: sitting, waiting: true,
			cAsk: AskConversation, dSignal: "Waits on tk-w", need: NeedKindInConversation},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := graph()
			g.open = append(g.open,
				bead{ID: "tk-d", Title: "keep the old flag?", Status: "open", Priority: 1, IssueType: "decision", CreatedAt: "2026-01-11",
					Edges: []listing.Edge{{ID: "tk-w", Type: "blocks"}}},
				bead{ID: "tk-c", Title: "talk it through", Status: c.status, Priority: 1, IssueType: "task", Assignee: c.assignee,
					CreatedAt: "2026-01-11", Edges: []listing.Edge{{ID: "tk-d", Type: "tracks"}}})
			g.holds["tk-d"] = waits.Holds{ID: "tk-d", Status: waits.Clear}
			g.holds["tk-c"] = waits.Holds{ID: "tk-c", Status: waits.Clear}
			if c.waiting {
				g.open = append(g.open, bead{ID: "tk-w", Title: "the work it sent", Status: "open", Priority: 2, IssueType: "task",
					RoutedTo: "gc-toolkit/gc-toolkit.polecat", CreatedAt: "2026-01-11"})
				g.holds["tk-w"] = waits.Holds{ID: "tk-w", Status: waits.Clear}
				g.holds["tk-d"] = waits.Holds{ID: "tk-d", Status: waits.Blocked, Waits: []waits.Wait{work}}
				g.holding["tk-d"] = prstatus.Holds{}
			}
			doc := boardOf(t, g)
			d, conv := doc.Rows["tk-d"], doc.Rows["tk-c"]
			if d.Ask != c.dAsk || d.Signal != c.dSignal || d.Conversation != "tk-c" {
				t.Errorf("tk-d reads ask %q, %q, conversation %q; want ask %q, %q, conversation tk-c", d.Ask, d.Signal, d.Conversation, c.dAsk, c.dSignal)
			}
			if conv.Ask != c.cAsk {
				t.Errorf("tk-c reads ask %q, want %q", conv.Ask, c.cAsk)
			}
			need := "tk-d"
			if c.dAsk == "" {
				need = "tk-c"
			}
			if !slices.ContainsFunc(doc.NeedsYou.Counted, func(n Need) bool { return n.ID == need && n.Kind == c.need }) {
				t.Errorf("Needs you counts %+v, want %s as %q", doc.NeedsYou.Counted, need, c.need)
			}
			other := map[string]string{"tk-d": "tk-c", "tk-c": "tk-d"}[need]
			if onNeedsYou(doc.NeedsYou, other) {
				t.Errorf("Needs you lists %s beside %s, want the one need", other, need)
			}
		})
	}
}

// TestWorkThatWaitsOnADecisionsConversation holds work that waits on a
// conversation that answers a decision to the decision's ask: the
// conversation's own row is no need, so the decision's need lists the work it
// holds, as a gate's need lists the work behind the conversation that replies
// to it.
func TestWorkThatWaitsOnADecisionsConversation(t *testing.T) {
	g := graph()
	g.open = append(g.open,
		bead{ID: "tk-d", Title: "keep the old flag?", Status: "open", Priority: 1, IssueType: "decision", CreatedAt: "2026-01-11"},
		bead{ID: "tk-c", Title: "talk it through", Status: "open", Priority: 1, IssueType: "task", Assignee: "human",
			CreatedAt: "2026-01-11", Edges: []listing.Edge{{ID: "tk-d", Type: "tracks"}}},
		bead{ID: "tk-w", Title: "waits on the talk", Status: "open", Priority: 2, IssueType: "task", CreatedAt: "2026-01-11",
			RoutedTo: "gc-toolkit/gc-toolkit.polecat", Edges: []listing.Edge{{ID: "tk-c", Type: "blocks"}}})
	for _, id := range []string{"tk-d", "tk-c"} {
		g.holds[id] = waits.Holds{ID: id, Status: waits.Clear}
	}
	g.holds["tk-w"] = waits.Holds{ID: "tk-w", Status: waits.Blocked,
		Waits: []waits.Wait{{ID: "tk-c", Type: "blocks", Title: "talk it through", Status: "open", IssueType: "task"}}}
	g.holding["tk-w"] = prstatus.Holds{Owed: []person.Blocker{{ID: "tk-c", Title: "talk it through", Status: "open", IssueType: "task", Assignee: "human"}}}
	doc := boardOf(t, g)
	if got := doc.Rows["tk-d"].Holds; !slices.Equal(got, []string{"tk-w"}) {
		t.Errorf("tk-d holds %v, want the work behind its conversation", got)
	}
	if !slices.ContainsFunc(doc.NeedsYou.Counted, func(n Need) bool { return n.ID == "tk-d" && slices.Equal(n.Holds, []string{"tk-w"}) }) {
		t.Errorf("Needs you counts %+v, want tk-d with tk-w beneath it", doc.NeedsYou.Counted)
	}
}

// TestADecisionsLastHandBack holds a decision's hand-back to the newest a
// sitting recorded on a conversation that tracks it, closed or open, by when
// each was recorded and then by id. A hand-back on a conversation about another
// bead, on a bead that is no conversation, or one that is empty is none of the
// decision's, and a decision with none shows none.
func TestADecisionsLastHandBack(t *testing.T) {
	tracks := func(ids ...string) []listing.Edge {
		var out []listing.Edge
		for _, id := range ids {
			out = append(out, listing.Edge{ID: id, Type: "tracks"})
		}
		return out
	}
	conv := func(id, status, at, text string, edges []listing.Edge) bead {
		return bead{ID: id, Title: "talk " + id, Status: status, IssueType: "task", Assignee: "gc-toolkit/gc-toolkit." + id,
			Edges: edges, Handback: handback.Handback{Text: text, At: at}, CreatedAt: "2026-01-11"}
	}
	g := graph()
	live := conv("tk-c2", "in_progress", "2026-01-04T00:00:00Z", "tk-d — still open", tracks("tk-d"))
	g.open = append(g.open,
		bead{ID: "tk-d", Title: "keep the old flag?", Status: "open", Priority: 1, IssueType: "decision", CreatedAt: "2026-01-11"},
		bead{ID: "tk-d2", Title: "and the new one?", Status: "open", Priority: 1, IssueType: "decision", CreatedAt: "2026-01-11"},
		bead{ID: "tk-d3", Title: "which name?", Status: "open", Priority: 1, IssueType: "decision", CreatedAt: "2026-01-11"},
		live)
	for _, id := range []string{"tk-d", "tk-d2", "tk-d3", "tk-c2"} {
		g.holds[id] = waits.Holds{ID: id, Status: waits.Clear}
	}
	g.handedBack = []bead{
		conv("tk-c1", "closed", "2026-01-05T00:00:00Z", "tk-d — ruled\nkeep it", tracks("tk-d")),
		live,
		conv("tk-c0", "closed", "2026-01-06T00:00:00Z", "about the queue", tracks("tk-q")),
		conv("tk-c9", "closed", "2026-01-07T00:00:00Z", "two subjects", tracks("tk-d", "tk-d2")),
		conv("tk-c8", "closed", "2026-01-08T00:00:00Z", "  ", tracks("tk-d")),
		{ID: "tk-x", Title: "no conversation", Status: "closed", IssueType: "task", Edges: tracks("tk-d"), Handback: handback.Handback{Text: "stray", At: "2026-01-09T00:00:00Z"}},
		conv("tk-c3", "closed", "2026-01-05T00:00:00Z", "first of two", tracks("tk-d3")),
		conv("tk-c4", "closed", "2026-01-05T00:00:00Z", "second of two", tracks("tk-d3")),
	}
	for range 5 {
		doc := boardOf(t, g)
		if h := doc.Rows["tk-d"].Handback; h == nil || *h != (Handback{Conversation: "tk-c1", At: "2026-01-05T00:00:00Z", Text: "tk-d — ruled\nkeep it"}) {
			t.Errorf("tk-d's hand-back = %+v, want the closed conversation's, the newest", h)
		}
		if h := doc.Rows["tk-d3"].Handback; h == nil || h.Conversation != "tk-c4" {
			t.Errorf("tk-d3's hand-back = %+v, want tk-c4's, the later id at the same time", h)
		}
		if h := doc.Rows["tk-d2"].Handback; h != nil {
			t.Errorf("tk-d2's hand-back = %+v, want none", h)
		}
		if h := doc.Rows["tk-q"].Handback; h != nil {
			t.Errorf("the question's hand-back = %+v, want none: only a decision's Details shows one", h)
		}
		slices.Reverse(g.handedBack)
	}
}

// TestNeedsThatCount holds each view to the needs that count. Gate tk-park
// parks epics tk-pe, whose members have all closed so it asks for a ruling, and
// tk-pf, which holds pull request tk-pr in flight. Question tk-pq waits on the
// park itself. Question tk-qp holds only work the park holds, question tk-qd
// only work held for the Product Owner, and question tk-qf one of each beside
// work under epic tk-e. Pull request tk-pr2 holds only parked work. Decision
// tk-d stands alone. Conversation tk-c1 waits for you about tk-e's work, a
// sitting holds conversation tk-c2 about the parked work, and a sitting holds
// conversation tk-cs, which answers question tk-qs.
func TestNeedsThatCount(t *testing.T) {
	parent := func(p string) listing.Edge { return listing.Edge{ID: p, Type: "parent-child"} }
	blocks := func(id string) listing.Edge { return listing.Edge{ID: id, Type: "blocks"} }
	tracks := func(id string) listing.Edge { return listing.Edge{ID: id, Type: "tracks"} }
	park := waits.Wait{ID: "tk-park", Type: "blocks", Title: "parked", Status: "open", IssueType: "gate"}
	question := func(id string) waits.Wait {
		return waits.Wait{ID: id, Type: "blocks", Status: "open", IssueType: "gate", AwaitType: "human"}
	}
	gate := func(id string) person.Blocker {
		return person.Blocker{ID: id, Status: "open", IssueType: "gate", AwaitType: "human"}
	}
	blocked := func(id string, ws ...waits.Wait) waits.Holds {
		return waits.Holds{ID: id, Status: waits.Blocked, Waits: ws}
	}
	clear := func(id string) waits.Holds { return waits.Holds{ID: id, Status: waits.Clear} }
	inFlight := waits.Holds{Status: waits.Clear, InFlight: "carries merge_result"}
	epic := func(id string, edges ...listing.Edge) bead {
		return bead{ID: id, Title: "Epic " + id, Status: "open", Priority: 1, IssueType: "epic", Epic: listing.Epic{Hypothesis: "it works"},
			Edges: edges, CreatedAt: "2026-01-01"}
	}
	task := func(id string, edges ...listing.Edge) bead {
		return bead{ID: id, Title: "work " + id, Status: "open", Priority: 2, IssueType: "task", Edges: edges, CreatedAt: "2026-01-02"}
	}
	human := func(id string) bead {
		return bead{ID: id, Title: "question " + id, Status: "open", Priority: 2, IssueType: "gate", AwaitType: "human", CreatedAt: "2026-01-03"}
	}
	conv := func(id, assignee string, edges ...listing.Edge) bead {
		return bead{ID: id, Title: "talk " + id, Status: "open", Priority: 2, IssueType: "task", Assignee: assignee, Edges: edges, CreatedAt: "2026-01-04"}
	}
	prBead := func(id string, edges ...listing.Edge) bead {
		b := task(id, edges...)
		b.MergeResult, b.PRNumber = "pull_request_pending", "1"
		return b
	}
	pq := human("tk-pq")
	pq.Edges = []listing.Edge{blocks("tk-park")}
	desk, desk2 := task("tk-desk", blocks("tk-qd")), task("tk-desk2", blocks("tk-qf"))
	desk.Labels, desk2.Labels = []string{"hold:mayor"}, []string{"hold:mayor"}
	g := &testRead{rig: "gc-toolkit",
		open: []bead{
			epic("tk-e"), epic("tk-pe", blocks("tk-park")), epic("tk-pf", blocks("tk-park")),
			{ID: "tk-park", Title: "parked", Status: "open", Priority: 2, IssueType: "gate", CreatedAt: "2026-01-01"},
			prBead("tk-pr", parent("tk-pf")), prBead("tk-pr2"), task("tk-wb", blocks("tk-pr2"), blocks("tk-park")),
			pq, human("tk-qp"), task("tk-wp", blocks("tk-qp"), blocks("tk-park")),
			human("tk-qd"), desk,
			human("tk-qf"), task("tk-wf", parent("tk-e"), blocks("tk-qf")), desk2,
			{ID: "tk-d", Title: "a decision", Status: "open", Priority: 2, IssueType: "decision", CreatedAt: "2026-01-05"},
			conv("tk-c1", "human", tracks("tk-wf")),
			conv("tk-c2", "gc-toolkit/gc-toolkit.tk-c2", tracks("tk-wp")),
			human("tk-qs"), task("tk-ws", blocks("tk-qs")),
			conv("tk-cs", "gc-toolkit/gc-toolkit.tk-cs", tracks("tk-ws"), listing.Edge{ID: "tk-qs", Type: "replies-to"}),
		},
		closed: []bead{{ID: "tk-pe.1", Title: "landed", Status: "closed", Priority: 2, IssueType: "task", Edges: []listing.Edge{parent("tk-pe")}}},
		holds: map[string]waits.Holds{
			"tk-e": clear("tk-e"), "tk-pe": blocked("tk-pe", park), "tk-pf": blocked("tk-pf", park), "tk-park": clear("tk-park"),
			"tk-pr": inFlight, "tk-pr2": inFlight,
			"tk-wb": blocked("tk-wb", waits.Wait{ID: "tk-pr2", Type: "blocks", Status: "open", IssueType: "task"}, park),
			"tk-pq": blocked("tk-pq", park), "tk-qp": clear("tk-qp"), "tk-wp": blocked("tk-wp", question("tk-qp"), park),
			"tk-qd": clear("tk-qd"), "tk-desk": blocked("tk-desk", question("tk-qd")),
			"tk-qf": clear("tk-qf"), "tk-wf": blocked("tk-wf", question("tk-qf")), "tk-desk2": blocked("tk-desk2", question("tk-qf")),
			"tk-d": clear("tk-d"), "tk-c1": clear("tk-c1"), "tk-c2": clear("tk-c2"),
			"tk-qs": clear("tk-qs"), "tk-ws": blocked("tk-ws", question("tk-qs")), "tk-cs": clear("tk-cs"),
		},
		holding: map[string]prstatus.Holds{
			"tk-pe": {}, "tk-pf": {}, "tk-pq": {},
			"tk-wb": {PRs: []person.Blocker{fixture.BlockerOf(fixture.Bead{ID: "tk-pr2", Status: "open", IssueType: "task",
				Metadata: map[string]string{"merge_result": "pull_request_pending", "pr_head_sha": "h", "pr_github_read": awaitingReview}})}},
			"tk-wp":    {Gates: []person.Blocker{gate("tk-qp")}},
			"tk-desk":  {Gates: []person.Blocker{gate("tk-qd")}},
			"tk-wf":    {Gates: []person.Blocker{gate("tk-qf")}},
			"tk-desk2": {Gates: []person.Blocker{gate("tk-qf")}},
			"tk-ws":    {Gates: []person.Blocker{gate("tk-qs")}},
		},
		noFacts: map[string]bool{},
		// Only an approval is left for either pull request.
		answers: map[string]pr.Answer{
			"tk-pr":  {Conditions: []pr.Condition{{Kind: pr.KindApproval}}},
			"tk-pr2": {Conditions: []pr.Condition{{Kind: pr.KindApproval}}},
		},
	}
	doc := boardOf(t, g)
	ids := func(needs []Need) []string {
		var out []string
		for _, n := range needs {
			out = append(out, n.ID)
		}
		slices.Sort(out)
		return out
	}
	kindOf := func(v NeedsYou, id string) NeedKind {
		for _, n := range append(slices.Clone(v.Counted), v.NotCounted...) {
			if n.ID == id {
				return n.Kind
			}
		}
		return ""
	}
	entry := func(e string) EpicEntry {
		for _, x := range doc.Epics {
			if x.ID == e {
				return x
			}
		}
		t.Fatalf("no epic %s", e)
		return EpicEntry{}
	}

	n := doc.NeedsYou
	t.Run("the rig counts every need that counts, under an epic or not", func(t *testing.T) {
		if got, want := ids(n.Counted), []string{"tk-c1", "tk-d", "tk-pr2", "tk-qf", "tk-qs"}; n.Count != len(want) || !slices.Equal(got, want) {
			t.Errorf("Needs you counts %d: %v, want %v", n.Count, got, want)
		}
	})
	t.Run("a need about parked or held work, or parked itself, is listed apart", func(t *testing.T) {
		if got, want := ids(n.NotCounted), []string{"tk-c2", "tk-pe", "tk-pq", "tk-pr", "tk-qd", "tk-qp"}; !slices.Equal(got, want) {
			t.Errorf("Needs you folds %v, want %v", got, want)
		}
		if r := doc.Rows["tk-pe"]; r.Ask != AskRuling {
			t.Errorf("the parked epic asks %q, want a ruling, so the case is not built", r.Ask)
		}
		if got := doc.Rows["tk-qd"].Holds; len(got) != 0 {
			t.Errorf("tk-qd holds %v, want none listed: its work is held for the Product Owner", got)
		}
	})
	t.Run("each need is of its kind, and the view counts each kind that counts", func(t *testing.T) {
		for id, want := range map[string]NeedKind{
			"tk-pr2": NeedKindPullRequestReview, "tk-qf": NeedKindQuestion, "tk-d": NeedKindQuestion, "tk-c1": NeedKindWaitsForYou,
			"tk-qs": NeedKindInConversation, "tk-c2": NeedKindInConversation, "tk-pe": NeedKindRuling,
		} {
			if got := kindOf(n, id); got != want {
				t.Errorf("%s is of kind %q, want %q", id, got, want)
			}
		}
		want := []KindCount{{NeedKindPullRequestReview, 1}, {NeedKindPullRequestAttention, 0}, {NeedKindQuestion, 2},
			{NeedKindWaitsForYou, 1}, {NeedKindInConversation, 1}, {NeedKindRuling, 0}}
		if !slices.Equal(n.Kinds, want) {
			t.Errorf("kinds = %+v, want %+v: the kinds every view shows, zeros among them, and no Assigned to you", n.Kinds, want)
		}
	})
	t.Run("an epic's view counts its own needs by the same rule", func(t *testing.T) {
		e := entry("tk-e").Needs
		if got := ids(e.Counted); e.Count != 2 || !slices.Equal(got, []string{"tk-c1", "tk-qf"}) || len(e.NotCounted) != 0 {
			t.Errorf("tk-e's Needs you counts %d: %v, folds %v", e.Count, got, ids(e.NotCounted))
		}
		if want := []KindCount{{NeedKindPullRequestReview, 0}, {NeedKindPullRequestAttention, 0}, {NeedKindQuestion, 1},
			{NeedKindWaitsForYou, 1}, {NeedKindInConversation, 0}, {NeedKindRuling, 0}}; !slices.Equal(e.Kinds, want) {
			t.Errorf("tk-e's kinds = %+v, want %+v", e.Kinds, want)
		}
		f := entry("tk-pf").Needs
		if f.Count != 0 || len(f.Counted) != 0 || !slices.Equal(ids(f.NotCounted), []string{"tk-pr"}) {
			t.Errorf("the parked epic's Needs you counts %d and folds %v, want 0 and its pull request", f.Count, ids(f.NotCounted))
		}
		for id, want := range map[string]int{"tk-e": 2, "tk-pf": 0, "tk-pe": 0} {
			if c := doc.Rows[id].Counts; c == nil || c.Needs != want {
				t.Errorf("%s counts %+v needs, want %d", id, c, want)
			}
		}
	})
	t.Run("assigned to you is a kind only where one counts", func(t *testing.T) {
		assigned := func(id string) NeedsYou {
			g := graph()
			for i := range g.open {
				if g.open[i].ID == id {
					g.open[i].IssueType, g.open[i].Assignee = "task", "human"
				}
			}
			return boardOf(t, g).NeedsYou
		}
		// tk-loose waits on a park, so it is listed apart and its kind is not counted.
		if v := assigned("tk-loose"); len(v.Kinds) != len(kindCounts(nil)) || !slices.Contains(ids(v.NotCounted), "tk-loose") {
			t.Errorf("a parked assigned need gives kinds %+v and folds %v", v.Kinds, ids(v.NotCounted))
		}
		if v := assigned("tk-b.1"); !kindLast(v.Kinds, KindCount{NeedKindAssignedToYou, 1}) {
			t.Errorf("an assigned need that counts gives kinds %+v, want Assigned to you last", v.Kinds)
		}
	})
	t.Run("a bead that carries bd's human label is human-needed, whatever its route or assignee", func(t *testing.T) {
		// tk-b.1 is armed, and here routed to a pool too, beside the assignee each case gives it.
		for _, assignee := range []string{"", "gc-toolkit.mechanik"} {
			g := graph()
			for i := range g.open {
				if g.open[i].ID == "tk-b.1" {
					g.open[i].Labels, g.open[i].RoutedTo, g.open[i].Assignee = []string{"human"}, "gc-toolkit/gc-toolkit.polecat", assignee
				}
			}
			doc := boardOf(t, g)
			if r := doc.Rows["tk-b.1"]; r.Group != GroupWaitingOnYou || r.Ask != AskHumanNeeded || r.Signal != string(AskHumanNeeded) {
				t.Errorf("assigned to %q, tk-b.1 reads group %q, ask %q, signal %q; want it human-needed", assignee, r.Group, r.Ask, r.Signal)
			}
			if v := doc.NeedsYou; kindOf(v, "tk-b.1") != NeedKindHumanNeeded || !kindLast(v.Kinds, KindCount{NeedKindHumanNeeded, 1}) {
				t.Errorf("assigned to %q, tk-b.1 is of kind %q and the kinds are %+v, want Human-needed last", assignee, kindOf(v, "tk-b.1"), v.Kinds)
			}
		}
	})
	t.Run("a park that carries bd's human label is a human-needed need that counts, and the work it holds waits on it", func(t *testing.T) {
		g := graph()
		for i := range g.open {
			if g.open[i].ID == "tk-park" {
				g.open[i].Labels = []string{"human"}
			}
		}
		park := person.Blocker{ID: "tk-park", Title: "parked", Status: "open", IssueType: "gate", Labels: []string{"human"}}
		g.holding["tk-loose"], g.holding["tk-loose2"] = prstatus.Holds{Owed: []person.Blocker{park}}, prstatus.Holds{Owed: []person.Blocker{park}}
		doc := boardOf(t, g)
		if r := doc.Rows["tk-park"]; r.Group != GroupWaitingOnYou || r.Ask != AskHumanNeeded {
			t.Errorf("tk-park reads group %q, ask %q; want it human-needed", r.Group, r.Ask)
		}
		for _, id := range []string{"tk-loose", "tk-loose2"} {
			if r := doc.Rows[id]; r.Group != GroupWaitingOnYou || r.Signal != "Waits on tk-park" {
				t.Errorf("%s reads group %q, signal %q; want it waiting on tk-park", id, r.Group, r.Signal)
			}
		}
		if v := doc.NeedsYou; !slices.Contains(ids(v.Counted), "tk-park") || kindOf(v, "tk-park") != NeedKindHumanNeeded ||
			!kindLast(v.Kinds, KindCount{NeedKindHumanNeeded, 1}) {
			t.Errorf("Needs you counts %v, folds %v and gives kinds %+v, with tk-park of kind %q; want tk-park counted and Human-needed last",
				ids(v.Counted), ids(v.NotCounted), v.Kinds, kindOf(v, "tk-park"))
		}
	})
}

// kindLast reports whether a view's kinds are the kinds every view shows, then
// last alone, as a kind shown only while one counts reads.
func kindLast(kinds []KindCount, last KindCount) bool {
	n := len(kindCounts(nil))
	return len(kinds) == n+1 && kinds[n] == last
}

// TestAPullRequestAnotherHoldsReadsWaitingOnIt: a pull request that another open
// pull request holds reads waiting-on-pr, names that pull request by its number
// and link as what it waits on, and owes nothing itself, so it is no need. While
// the other pull request needs your review, it lists in that need's holds and
// waits on you. While the city moves the other, it is the city's, in the queue,
// whose row says what it waits on.
func TestAPullRequestAnotherHoldsReadsWaitingOnIt(t *testing.T) {
	const url = "https://github.com/acme/widgets/pull/8"
	for _, c := range []struct {
		name   string
		b      pr.Answer
		group  Group
		signal string
		note   string
		bNeed  NeedKind
		bHolds []string
	}{
		{name: "while the other needs your review",
			b:     pr.Answer{Conditions: []pr.Condition{{Kind: pr.KindApproval}}},
			group: GroupWaitingOnYou, signal: "Waits on tk-b", bNeed: NeedKindPullRequestReview, bHolds: []string{"tk-a"}},
		{name: "while the city changes the other",
			b:     pr.Answer{Conditions: []pr.Condition{{Kind: pr.KindApproval}, {Kind: pr.KindWait, ID: "tk-rw"}}},
			group: GroupQueued, signal: "Pull request #7", note: "waiting on #8"},
	} {
		t.Run(c.name, func(t *testing.T) {
			pull := func(id, n, u string, waitsOn ...string) bead {
				b := bead{ID: id, Title: "the change " + id, Status: "blocked", Priority: 1, IssueType: "task",
					MergeResult: "pull_request_pending", PRNumber: n, PRURL: u, Assignee: "gc-toolkit/refinery", CreatedAt: "2026-01-01"}
				for _, w := range waitsOn {
					b.Edges = append(b.Edges, listing.Edge{ID: w, Type: "blocks"})
				}
				return b
			}
			a, b := pull("tk-a", "7", "", "tk-b"), pull("tk-b", "8", url)
			g := &testRead{rig: "gc-toolkit", open: []bead{a, b},
				holds: map[string]waits.Holds{
					"tk-a": {ID: "tk-a", Status: waits.Blocked, InFlight: "carries merge_result",
						Waits: []waits.Wait{{ID: "tk-b", Type: "blocks", Title: b.Title, Status: "blocked", IssueType: "task"}}},
					"tk-b": {ID: "tk-b", Status: waits.Clear, InFlight: "carries merge_result"},
				},
				noFacts: map[string]bool{},
				answers: map[string]pr.Answer{"tk-a": {Conditions: []pr.Condition{{Kind: pr.KindWait, ID: "tk-b"}}}, "tk-b": c.b},
				prs: fixture.NewStore([]fixture.Bead{
					{ID: "tk-a", Title: a.Title, Status: "blocked", IssueType: "task", WaitsOn: []string{"tk-b"},
						Metadata: map[string]string{"merge_result": "pull_request_pending"}},
					{ID: "tk-b", Title: b.Title, Status: "blocked", IssueType: "task",
						Metadata: map[string]string{"merge_result": "pull_request_pending"}},
				})}
			doc := boardOf(t, g)
			r := doc.Rows["tk-a"]
			want := &PullRequest{Number: "7", State: "waiting-on-pr", WaitingOn: []PullRequestRef{{ID: "tk-b", Number: "8", URL: url}}}
			if !reflect.DeepEqual(r.PullRequest, want) {
				t.Errorf("tk-a's pull request reads %+v, want %+v", r.PullRequest, want)
			}
			if r.Ask != "" || r.Group != c.group || r.Signal != c.signal || r.Note != c.note {
				t.Errorf("tk-a asks %q and reads %q %q in %q, want no ask and %q %q in %q",
					r.Ask, r.Signal, r.Note, r.Group, c.signal, c.note, c.group)
			}
			var bNeed NeedKind
			var bHolds []string
			for _, n := range doc.NeedsYou.Counted {
				switch n.ID {
				case "tk-a":
					t.Errorf("Needs you counts tk-a, want it listed beneath what holds it alone")
				case "tk-b":
					bNeed, bHolds = n.Kind, n.Holds
				}
			}
			if bNeed != c.bNeed || !slices.Equal(bHolds, c.bHolds) {
				t.Errorf("tk-b is a %q need holding %v, want a %q need holding %v", bNeed, bHolds, c.bNeed, c.bHolds)
			}
		})
	}
}

// rulingRig is a rig whose epic tk-e waits on its landed Delivery tk-e.1 for
// a ruling: the Delivery's one story has closed, and the epic's own story tk-e.2
// is open. ev is where the epic stands with its evaluation, as the sweep reads
// it (epic.Over), and none when it is zero. extra is what else the rig holds.
func rulingRig(ev epic.Reading, extra ...bead) *testRead {
	parent := func(p string) []listing.Edge { return []listing.Edge{{ID: p, Type: "parent-child"}} }
	r := &testRead{rig: "gc-toolkit", holds: map[string]waits.Holds{}, holding: map[string]prstatus.Holds{}, noFacts: map[string]bool{},
		evaluations: map[string]epic.Reading{},
		closed: []bead{{ID: "tk-e.1.1", Title: "landed story", Status: "closed", Priority: 2, IssueType: "task",
			Edges: parent("tk-e.1"), CreatedAt: "2026-01-03", WorkOutcome: "shipped"}}}
	for _, b := range append([]bead{
		{ID: "tk-e", Title: "Epic", Status: "open", Priority: 1, IssueType: "epic", Epic: listing.Epic{Hypothesis: "it works"}, CreatedAt: "2026-01-01"},
		{ID: "tk-e.1", Title: "Delivery: one", Status: "open", Priority: 1, IssueType: "epic", Description: "Aim: land one\nDone when: it lands",
			Edges: parent("tk-e"), CreatedAt: "2026-01-02"},
		{ID: "tk-e.2", Title: "open story", Status: "open", Priority: 2, IssueType: "task", Edges: parent("tk-e"), CreatedAt: "2026-01-04"},
	}, extra...) {
		r.open = append(r.open, b)
		r.holds[b.ID] = waits.Holds{ID: b.ID, Status: waits.Clear}
	}
	if ev.State != "" {
		ev.Epic, ev.Rows = "tk-e", []string{"tk-e.1"}
		r.evaluations["tk-e.1"] = ev
	}
	return r
}

// review is an open conversation on subject, as the helm files one on a bead:
// a task assigned to human, or to the sitting that holds it, with its tracks
// edge onto the bead.
func review(assignee, subject string) bead {
	return bead{ID: "tk-c", Title: "review the epic", Status: "open", Priority: 2, IssueType: "task", Assignee: assignee,
		CreatedAt: "2026-01-05", Edges: []listing.Edge{{ID: subject, Type: "tracks"}}}
}

// TestARulingByItsEvaluation holds a ruling row to where its epic stands with
// its evaluation and to the reviews open on it. The row shows the proposed
// ruling once an evaluation since the epic's last close records one. While the
// city runs the evaluation, the ruling is the city's move and leaves the
// count, and an evaluation that stalled, or none, leaves it to count as
// before. While a review of the epic is open, on the epic or on one of its
// Deliveries, the ruling counts on the review's row, once, and a conversation
// on other work under the epic carries nothing.
func TestARulingByItsEvaluation(t *testing.T) {
	const proposal = "proposed ruling close, since the hypothesis held on every landed story"
	evaluation := bead{ID: "tk-ev", Title: "Evaluate epic tk-e: Epic", Status: "open", Priority: 2, IssueType: "task",
		RoutedTo: "gc-toolkit/gc-toolkit.polecat", CreatedAt: "2026-01-05", Edges: []listing.Edge{{ID: "tk-e", Type: "tracks"}}}
	on := func(ns []Need, id string) bool {
		return slices.ContainsFunc(ns, func(n Need) bool { return n.ID == id })
	}
	// check holds the ruling row to its words and note, and Needs you to the
	// needs it counts, the ruling's epic counting each once.
	check := func(t *testing.T, doc Document, signal, note string, counted ...string) {
		t.Helper()
		r := doc.Rows["tk-e.1"]
		if r.Ask != AskRuling || r.Group != GroupWaitingOnYou || r.Signal != signal || r.Note != note {
			t.Errorf("tk-e.1 asks %q in %q and reads %q, %q; want a ruling waiting on you that reads %q, %q",
				r.Ask, r.Group, r.Signal, r.Note, signal, note)
		}
		n := doc.NeedsYou
		var got []string
		for _, x := range n.Counted {
			got = append(got, x.ID)
		}
		slices.Sort(got)
		if n.Count != len(counted) || !slices.Equal(got, counted) {
			t.Errorf("Needs you counts %d: %v; want %v", n.Count, got, counted)
		}
		if ruling := slices.Contains(counted, "tk-e.1"); on(n.NotCounted, "tk-e.1") == ruling {
			t.Errorf("Needs you lists tk-e.1 uncounted: %v; want %v", on(n.NotCounted, "tk-e.1"), !ruling)
		}
		if c := doc.Rows["tk-e"].Counts; c == nil || c.Needs != len(counted) {
			t.Errorf("tk-e counts %+v; want its %d needs, each once", c, len(counted))
		}
	}

	t.Run("its proposal is its second line once an evaluation since its last close records one", func(t *testing.T) {
		aim := boardOf(t, rulingRig(epic.Reading{})).Rows["tk-e.1"].Line2
		doc := boardOf(t, rulingRig(epic.Reading{State: epic.StateEvaluated, Evaluation: "tk-ev0", Proposal: proposal}))
		if got := doc.Rows["tk-e.1"].Line2; got != proposal || aim == proposal || aim == "" {
			t.Errorf("tk-e.1's line 2 reads %q, and %q with no evaluation; want the proposal, and the Delivery's aim", got, aim)
		}
		check(t, doc, signalLandedDelivery, "", "tk-e.1")
	})

	t.Run("while the city runs its evaluation it is the city's move", func(t *testing.T) {
		doc := boardOf(t, rulingRig(epic.Reading{State: epic.StateRunning, Evaluation: "tk-ev"}, evaluation))
		check(t, doc, signalEvaluationRunning, "tk-ev")
	})

	for _, state := range []epic.State{"", epic.StateDue, epic.StateUnsent, epic.StateStalled, epic.StateUnread} {
		t.Run("one whose epic reads "+cmp.Or(string(state), "nothing")+" counts as with no evaluation", func(t *testing.T) {
			ev := epic.Reading{State: state}
			if state == epic.StateUnsent || state == epic.StateStalled {
				ev.Evaluation = "tk-ev"
			}
			doc := boardOf(t, rulingRig(ev, evaluation))
			check(t, doc, signalLandedDelivery, "", "tk-e.1")
		})
	}

	for _, c := range []struct{ name, assignee, subject, signal string }{
		{"a review waiting for you on the Delivery", "human", "tk-e.1", string(NeedKindWaitsForYou)},
		{"a review a sitting holds on the Delivery", "gc-toolkit/gc-toolkit.tk-c", "tk-e.1", string(NeedKindInConversation)},
		{"a review on the epic", "human", "tk-e", string(NeedKindWaitsForYou)},
	} {
		t.Run(c.name+" counts the ruling once, on its own row", func(t *testing.T) {
			doc := boardOf(t, rulingRig(epic.Reading{State: epic.StateConversation}, review(c.assignee, c.subject)))
			check(t, doc, c.signal, "tk-c", "tk-c")
		})
	}

	t.Run("a review carries the ruling while its evaluation runs too", func(t *testing.T) {
		doc := boardOf(t, rulingRig(epic.Reading{State: epic.StateRunning, Evaluation: "tk-ev"}, evaluation, review("human", "tk-e.1")))
		check(t, doc, string(NeedKindWaitsForYou), "tk-c", "tk-c")
	})

	t.Run("a conversation on other work under the epic carries nothing", func(t *testing.T) {
		doc := boardOf(t, rulingRig(epic.Reading{State: epic.StateConversation}, review("human", "tk-e.2")))
		check(t, doc, signalLandedDelivery, "", "tk-c", "tk-e.1")
	})

	t.Run("a park on the epic takes its review out of the count with its ruling", func(t *testing.T) {
		park := bead{ID: "tk-park", Title: "parked", Status: "open", Priority: 2, IssueType: "gate", CreatedAt: "2026-01-02"}
		r := rulingRig(epic.Reading{State: epic.StateParked}, park, review("human", "tk-e.1"))
		r.holds["tk-e"] = waits.Holds{ID: "tk-e", Status: waits.Blocked,
			Waits: []waits.Wait{{ID: "tk-park", Type: "blocks", Title: "parked", Status: "open", IssueType: "gate"}}}
		r.holding["tk-e"] = prstatus.Holds{}
		doc := boardOf(t, r)
		if n := doc.NeedsYou; n.Count != 0 || !on(n.NotCounted, "tk-e.1") || !on(n.NotCounted, "tk-c") {
			t.Errorf("Needs you counts %d, %+v, and leaves out %+v; want tk-e.1 and tk-c both left out", n.Count, n.Counted, n.NotCounted)
		}
	})
}

// A bead that waits on a bead in another rig's store by bd's cross-repository
// dependency waits as a bead does on one in its own store: not moving while
// nothing sends it, queued once it is armed, each naming the dependency, and
// neither counted under Needs you.
func TestACrossRigWaitIsNotMovingOrQueued(t *testing.T) {
	const ref = "external:other:ot-far"
	far := listing.Edge{ID: ref, Type: "blocks"}
	wait := waits.Wait{ID: ref, Type: "blocks", Title: "ot-far", Status: "open"}
	g := &testRead{rig: "gc-toolkit",
		open: []bead{
			{ID: "tk-x", Title: "waits elsewhere", Status: "open", Priority: 2, IssueType: "task", Edges: []listing.Edge{far}, CreatedAt: "2026-01-01"},
			{ID: "tk-y", Title: "armed, waits elsewhere", Status: "open", Priority: 2, IssueType: "task", Edges: []listing.Edge{far}, CreatedAt: "2026-01-02"},
		},
		holds: map[string]waits.Holds{
			"tk-x": {ID: "tk-x", Status: waits.Blocked, Waits: []waits.Wait{wait}, Pending: []waits.Wait{wait}},
			"tk-y": {ID: "tk-y", Status: waits.Blocked, Waits: []waits.Wait{wait}, Pending: []waits.Wait{wait},
				Arm: &waits.Arm{Target: "gc-toolkit/gc-toolkit.polecat"}},
		},
		noFacts: map[string]bool{},
	}
	doc := boardOf(t, g)
	if r := doc.Rows["tk-x"]; r.Group != GroupNotMoving || r.Signal != "Waits on "+ref {
		t.Errorf("tk-x reads %q, %q; want %q, %q", r.Group, r.Signal, GroupNotMoving, "Waits on "+ref)
	}
	if r := doc.Rows["tk-y"]; r.Group != GroupQueued || r.Signal != "Waits on "+ref {
		t.Errorf("tk-y reads %q, %q; want %q, %q", r.Group, r.Signal, GroupQueued, "Waits on "+ref)
	}
	if len(doc.NeedsYou.Counted) != 0 {
		t.Errorf("Needs you = %+v, want none", doc.NeedsYou.Counted)
	}
}
