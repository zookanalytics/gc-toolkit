package beadread

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing"
)

func edge(typ, id string) gcbd.Edge { return gcbd.Edge{Type: typ, ID: id} }
func blocks(id string) gcbd.Edge    { return edge(gcbd.EdgeBlocks, id) }
func parent(id string) gcbd.Edge    { return edge(gcbd.EdgeParentChild, id) }

func store(beads ...fake.Bead) *fake.Store {
	s := fake.New()
	for _, b := range beads {
		s.Put(b)
	}
	return s
}

func read(t *testing.T, s *fake.Store, id string, full bool) *Reading {
	t.Helper()
	r, err := Over(ledger.New(s), id, full)
	if err != nil {
		t.Fatalf("read %s: %v", id, err)
	}
	return r
}

func ids[T interface{ ref() Ref }](xs []T) []string {
	var out []string
	for _, x := range xs {
		out = append(out, x.ref().ID)
	}
	return out
}

func (r Ref) ref() Ref     { return r }
func (w Waiter) ref() Ref  { return w.Ref }
func (w Wait) ref() Ref    { return w.Ref }
func (c Child) ref() Ref   { return c.Ref }
func (o Outcome) ref() Ref { return o.Ref }

// The core carries the bead's own fields, its routing, its origin, the record
// an older first reaction left, and the anchor record of a bead that carries a
// merge_result.
func TestTheCoreCarriesTheBeadsFieldsAndRecords(t *testing.T) {
	s := store(
		fake.Bead{ID: "tk-a", Title: "rich anchor", Status: "open", IssueType: "task", Priority: 1,
			Metadata: map[string]string{"task_kind": "rework", "gc.execution_routed_to": "gc-toolkit/gc-toolkit.polecat",
				"gc.origin":         "operator",
				"gc.first_reaction": "ruling", "gc.first_reaction_target": "tk-frt",
				"merge_result": "pull_request_head_changed", "pr_number": "9", "branch": "polecat/tk-a",
				"merged_target": "main"}},
		fake.Bead{ID: "tk-b", Title: "plain", Status: "in_progress", IssueType: "bug", Assignee: "polecat-1",
			Metadata: map[string]string{"gc.routed_to": "gc-toolkit/gc-toolkit.polecat"}},
	)
	got := read(t, s, "tk-a", false).Subject
	want := Subject{ID: "tk-a", Title: "rich anchor", Status: "open", IssueType: "task", Priority: 1, TaskKind: "rework",
		ExecutionRoutedTo: "gc-toolkit/gc-toolkit.polecat", Origin: "operator",
		FirstReaction: "ruling", FirstReactionTarget: "tk-frt",
		Anchor: &Anchor{MergeResult: "pull_request_head_changed", PRNumber: "9", Branch: "polecat/tk-a", MergedTarget: "main"}}
	gotAnchor, wantAnchor := *got.Anchor, *want.Anchor
	got.Anchor, want.Anchor = nil, nil
	if got != want || gotAnchor != wantAnchor {
		t.Errorf("core\n got %+v %+v\nwant %+v %+v", got, gotAnchor, want, wantAnchor)
	}
	plain := read(t, s, "tk-b", false).Subject
	if plain.Anchor != nil || plain.RoutedTo != "gc-toolkit/gc-toolkit.polecat" || plain.Assignee != "polecat-1" {
		t.Errorf("a bead with no merge_result reads %+v", plain)
	}
}

// The edges name the parent with its title, every relates-to link in either
// spelling, every bead that tracks the bead, and the beads that wait on it by
// a blocks or an until edge, the open ones first, AwaitedCap named and all of
// them counted.
func TestTheEdgesNameTheParentLinksTrackersAndWaiters(t *testing.T) {
	beads := []fake.Bead{
		{ID: "tk-epic", Title: "the epic", Status: "open", IssueType: "epic"},
		{ID: "tk-rel", Title: "linked", Status: "open"},
		{ID: "tk-rel2", Title: "linked the old way", Status: "closed"},
		{ID: "tk-a", Title: "subject", Status: "open",
			Edges: []gcbd.Edge{parent("tk-epic"), edge("relates-to", "tk-rel"), edge("related", "tk-rel2")}},
		{ID: "tk-conv", Title: "a conversation", Status: "closed", Edges: []gcbd.Edge{edge("tracks", "tk-a")}},
		{ID: "tk-cv", Title: "input convoy", Status: "open", IssueType: "convoy", Edges: []gcbd.Edge{edge("tracks", "tk-a")}},
		{ID: "tk-w00", Title: "landed waiter", Status: "closed", Edges: []gcbd.Edge{blocks("tk-a")}},
		{ID: "tk-w11", Title: "waits until it closes", Status: "open", Edges: []gcbd.Edge{edge("until", "tk-a")}},
	}
	for i := 1; i <= 10; i++ {
		beads = append(beads, fake.Bead{ID: fmt.Sprintf("tk-w%02d", i), Title: "waiter", Status: "open",
			Edges: []gcbd.Edge{blocks("tk-a")}})
	}
	e := read(t, store(beads...), "tk-a", false).Edges
	if e.Parent == nil || *e.Parent != (Ref{ID: "tk-epic", Title: "the epic", Status: "open"}) {
		t.Errorf("parent %+v; want the epic with its title and status", e.Parent)
	}
	if fmt.Sprint(e.RelatesTo) != fmt.Sprint([]Ref{{"tk-rel", "linked", "open"}, {"tk-rel2", "linked the old way", "closed"}}) {
		t.Errorf("relates-to %+v; want both spellings", e.RelatesTo)
	}
	if got := ids(e.TrackedBy); !slices.Equal(got, []string{"tk-conv", "tk-cv"}) {
		t.Errorf("tracked-by %v; want the conversation and the convoy", got)
	}
	if e.Awaited != 12 || e.AwaitedOpen != 11 {
		t.Errorf("awaited %d, %d open; want 12, 11 open", e.Awaited, e.AwaitedOpen)
	}
	want := []string{"tk-w01", "tk-w02", "tk-w03", "tk-w04", "tk-w05", "tk-w06", "tk-w07", "tk-w08", "tk-w09", "tk-w10"}
	if got := ids(e.AwaitedBy); !slices.Equal(got, want) || len(want) != AwaitedCap {
		t.Errorf("awaited-by named %v; want the first %d open ones in id order", got, AwaitedCap)
	}
	if e.AwaitedBy[0].Edge != "blocks" || e.AwaitedBy[0].Title != "waiter" || e.Unread != "" {
		t.Errorf("a waiter reads %+v, unread %q; want its title and its edge", e.AwaitedBy[0], e.Unread)
	}
	lone := read(t, store(fake.Bead{ID: "tk-lone", Status: "open"}), "tk-lone", false).Edges
	if lone.Parent != nil || len(lone.RelatesTo)+len(lone.TrackedBy)+len(lone.AwaitedBy)+lone.Awaited != 0 {
		t.Errorf("a bead with no edge reads %+v", lone)
	}
}

// The frontier is ready when nothing holds the bead, its closed blockers
// counted and its wait edges into another store listed; it names each wait
// behind what holds it with how far the city carries it, an ancestor's wait
// with the ancestor and a waits-for wait as unjudged.
func TestTheFrontierNamesWhatHoldsTheBeadAndHowEachWaitStands(t *testing.T) {
	s := store(
		fake.Bead{ID: "tk-done", Title: "landed", Status: "closed", ClosedAt: "2026-11-01T00:00:00Z"},
		fake.Bead{ID: "tk-free", Title: "free", Status: "open", Edges: []gcbd.Edge{blocks("tk-done"), blocks("zz-far")}},
		fake.Bead{ID: "tk-hg", Title: "which way?", Status: "open", IssueType: "gate", AwaitType: "human"},
		fake.Bead{ID: "tk-gated", Title: "gated", Status: "open", Edges: []gcbd.Edge{blocks("tk-hg")}},
		fake.Bead{ID: "tk-p", Title: "parked parent", Status: "open", IssueType: "epic", Edges: []gcbd.Edge{blocks("tk-hg")}},
		fake.Bead{ID: "tk-m", Title: "member", Status: "open", Edges: []gcbd.Edge{parent("tk-p")}},
		fake.Bead{ID: "tk-spawner", Title: "spawner", Status: "open"},
		fake.Bead{ID: "tk-w", Title: "waits for a spawner", Status: "open", Edges: []gcbd.Edge{edge("waits-for", "tk-spawner")}},
		fake.Bead{ID: "tk-shut", Title: "closed subject", Status: "closed", Edges: []gcbd.Edge{blocks("tk-hg")}},
	)
	s.List("tk-gated", "tk-hg")
	s.List("tk-p", "tk-hg")
	s.List("tk-m", "tk-p")
	s.List("tk-w", "tk-spawner")
	s.Mark("tk-gated", "tk-p", "tk-m", "tk-w")

	free := read(t, s, "tk-free", false).Frontier
	if free.Verdict != "ready" || free.Holds != "clear" || free.ClosedBlockers != 1 || len(free.Open) != 0 ||
		!slices.Equal(free.Foreign, []string{"zz-far"}) || free.Unread != "" {
		t.Errorf("a bead whose blockers landed reads %+v; want ready, one closed blocker, zz-far foreign", free)
	}
	gated := read(t, s, "tk-gated", false).Frontier
	if gated.Verdict != "stuck" || gated.Holds != "blocked" || len(gated.Open) != 1 ||
		gated.Open[0].Ref != (Ref{"tk-hg", "which way?", "open"}) ||
		gated.Open[0].Advance != (standing.Advance{On: "tk-hg", Why: "question"}) {
		t.Errorf("a bead behind a human gate reads %+v; want stuck on the gate, a question", gated)
	}
	member := read(t, s, "tk-m", false).Frontier
	if member.Holds != "held" || len(member.Open) != 1 || member.Open[0].ID != "tk-hg" || member.Open[0].Ancestor != "tk-p" {
		t.Errorf("a member of a parked parent reads %+v; want held on the parent's gate", member)
	}
	waiter := read(t, s, "tk-w", false).Frontier
	if waiter.Holds != "unjudged" || waiter.Verdict != "stuck" || len(waiter.Open) != 1 || !waiter.Open[0].Unjudged ||
		waiter.Open[0].Advance != (standing.Advance{On: "tk-spawner", Why: "unread"}) || waiter.Unread != "" {
		t.Errorf("a waits-for wait reads %+v; want unjudged, stuck on itself, unread, and no failed read", waiter)
	}
	if shut := read(t, s, "tk-shut", false).Frontier; shut.Verdict != "ready" || shut.Unread != "" {
		t.Errorf("a closed subject reads %+v; want ready", shut)
	}
}

// A read of what holds the bead that does not answer leaves the verdict stuck
// and unread, and the rest of the reading stands.
func TestAnUnreadPartLeavesTheRest(t *testing.T) {
	s := store(fake.Bead{ID: "tk-a", Title: "subject", Status: "open"},
		fake.Bead{ID: "tk-w", Title: "waiter", Status: "open", Edges: []gcbd.Edge{blocks("tk-a")}})
	s.BlockedErr = errors.New("the store is down")
	r := read(t, s, "tk-a", false)
	if r.Frontier.Verdict != "stuck" || r.Frontier.Holds != "unread" || r.Frontier.Unread == "" || !r.Unread() {
		t.Errorf("a failed read of what holds it reads %+v; want stuck and unread", r.Frontier)
	}
	if r.Subject.Title != "subject" || r.Edges.Awaited != 1 {
		t.Errorf("the rest of the reading did not stand: %+v %+v", r.Subject, r.Edges)
	}
	s.BlockedErr, s.DependentsErr = nil, errors.New("the dep list failed")
	r = read(t, s, "tk-a", false)
	if r.Edges.Unread == "" || !r.Unread() || r.Frontier.Verdict != "ready" {
		t.Errorf("a failed read of the beads tied to it reads %+v %+v; want the edges unread and the verdict read", r.Edges, r.Frontier)
	}
	if f := read(t, s, "tk-a", true).Full; len(f.Unread) != 1 || !strings.HasPrefix(f.Unread[0], "the conversations about it did not read") {
		t.Errorf("the full read's unread parts are %q; want the conversations", f.Unread)
	}
}

// The children are every direct child in any status, a set-state event left
// out, each open one named with how far the city carries it; a bead with no
// children has none.
func TestTheChildrenCountEveryStatusAndLeaveOutEvents(t *testing.T) {
	s := store(
		fake.Bead{ID: "tk-e", Title: "epic", Status: "open", IssueType: "epic"},
		fake.Bead{ID: "tk-e.1", Title: "routed", Status: "open", Edges: []gcbd.Edge{parent("tk-e")},
			Metadata: map[string]string{"gc.routed_to": "gc-toolkit/gc-toolkit.polecat"}},
		fake.Bead{ID: "tk-e.2", Title: "done", Status: "closed", Edges: []gcbd.Edge{parent("tk-e")}},
		fake.Bead{ID: "tk-e.3", Title: "pinned", Status: "pinned", Edges: []gcbd.Edge{parent("tk-e")}},
		fake.Bead{ID: "tk-ev", Title: "state change", Status: "closed", IssueType: "event", Edges: []gcbd.Edge{parent("tk-e")}},
		fake.Bead{ID: "tk-wisp", Title: "patrol", Status: "open", Ephemeral: true, Edges: []gcbd.Edge{parent("tk-e")}},
	)
	c := read(t, s, "tk-e", false).Children
	if c == nil || c.Total != 3 || c.Open != 2 || c.Closed != 1 || c.Advancing+c.Stuck != 2 || c.Unread != "" {
		t.Fatalf("children %+v; want three, two open and one closed, no event and no wisp", c)
	}
	if got := ids(c.OpenNamed); !slices.Equal(got, []string{"tk-e.1", "tk-e.3"}) {
		t.Errorf("open children %v; want the routed and the pinned child", got)
	}
	for _, ch := range c.OpenNamed {
		if !ch.Advance.Advancing && ch.Advance.On == "" {
			t.Errorf("open child %s carries no advance: %+v", ch.ID, ch.Advance)
		}
	}
	if none := read(t, s, "tk-e.1", false).Children; none != nil {
		t.Errorf("a bead with no children reads %+v; want none", none)
	}
}

// A read of where the open children stand that does not answer leaves each
// one stuck and unread, and the children say why, so the reading is unread
// even when nothing holds the subject. Their counts and the subject's verdict
// stand.
func TestChildrenWhoseStandingDoesNotReadSayWhy(t *testing.T) {
	s := store(fake.Bead{ID: "tk-e", Title: "epic", Status: "open", IssueType: "epic"},
		fake.Bead{ID: "tk-e.1", Title: "child", Status: "open", Edges: []gcbd.Edge{parent("tk-e")}})
	s.ReadyErr = errors.New("the ready read failed")
	r := read(t, s, "tk-e", false)
	c := r.Children
	if c == nil || !strings.Contains(c.Unread, "the ready read failed") || !r.Unread() {
		t.Fatalf("children %+v, reading unread %v; want the children to say why and the reading unread", c, r.Unread())
	}
	if c.Total != 1 || c.Open != 1 || c.Stuck != 1 || c.OpenNamed[0].Advance.Why != "unread" {
		t.Errorf("children %+v; want the open child counted and stuck, unread", c)
	}
	if r.Frontier.Verdict != "ready" || r.Frontier.Unread != "" {
		t.Errorf("the subject reads %+v; want ready, since nothing holds it", r.Frontier)
	}
	s.ReadyErr = nil
	if r := read(t, s, "tk-e", false); r.Children.Unread != "" || r.Unread() {
		t.Errorf("once the read answers, children %+v; want nothing unread", r.Children)
	}
}

// childrenFail is a store whose read of a bead's children fails.
type childrenFail struct{ *fake.Store }

func (s childrenFail) Find(q gcbd.Query) ([]gcbd.Bead, error) {
	if q.Parent != "" {
		return nil, errors.New("the children read failed")
	}
	return s.Store.Find(q)
}

// A read of the children that does not answer leaves them unread and says why,
// so the reading is unread while the subject's verdict stands.
func TestChildrenThatDoNotReadSayWhy(t *testing.T) {
	s := store(fake.Bead{ID: "tk-e", Title: "epic", Status: "open", IssueType: "epic"},
		fake.Bead{ID: "tk-e.1", Title: "child", Status: "open", Edges: []gcbd.Edge{parent("tk-e")}})
	r, err := Over(ledger.New(childrenFail{s}), "tk-e", false)
	if err != nil {
		t.Fatalf("read tk-e: %v", err)
	}
	if c := r.Children; c == nil || !strings.Contains(c.Unread, "the children read failed") || !r.Unread() {
		t.Fatalf("children %+v, reading unread %v; want the children to say why and the reading unread", c, r.Unread())
	}
	if r.Frontier.Verdict != "ready" || r.Frontier.Unread != "" {
		t.Errorf("the subject reads %+v; want ready, since nothing holds it", r.Frontier)
	}
}

// A child or a wait that is stuck where standing could not read one bead says
// why, so the reading is unread while the rest of standing answered. A wait the
// store cannot judge yet is stuck, unread, and is no failed read.
func TestABeadWhoseStandingDoesNotReadSaysWhy(t *testing.T) {
	s := store(
		fake.Bead{ID: "tk-e", Title: "parent", Status: "open", IssueType: "task"},
		fake.Bead{ID: "tk-e.1", Title: "child", Status: "open", Edges: []gcbd.Edge{parent("tk-e")}},
		fake.Bead{ID: "tk-spawner", Title: "spawner", Status: "open"},
		fake.Bead{ID: "tk-e.2", Title: "waits for a spawner", Status: "open",
			Edges:    []gcbd.Edge{parent("tk-e"), edge("waits-for", "tk-spawner")},
			Metadata: map[string]string{"gc.routed_to": "gc-toolkit/gc-toolkit.polecat"}},
		fake.Bead{ID: "tk-w", Title: "wait", Status: "open"},
		fake.Bead{ID: "tk-s", Title: "subject", Status: "open", Edges: []gcbd.Edge{blocks("tk-w")}},
	)
	// A bead the store marks blocked that its blocked listing leaves out is one
	// whose holds do not read.
	s.List("tk-e.2", "tk-spawner")
	s.List("tk-s", "tk-w")
	s.Mark("tk-e.1", "tk-e.2", "tk-s", "tk-w")

	r := read(t, s, "tk-e", false)
	c := r.Children
	if c == nil || !strings.HasPrefix(c.Unread, "where tk-e.1 stands did not read: ") || strings.Contains(c.Unread, "tk-spawner") ||
		!r.Unread() {
		t.Fatalf("children %+v, reading unread %v; want tk-e.1's failed read named alone and the reading unread", c, r.Unread())
	}
	if c.OpenNamed[1].Advance != (standing.Advance{On: "tk-spawner", Why: "unread"}) {
		t.Errorf("the child behind a waits-for wait reads %+v; want it stuck on the spawner, unread", c.OpenNamed[1])
	}
	if r.Frontier.Verdict != "ready" || r.Frontier.Unread != "" {
		t.Errorf("the subject reads %+v; want ready, since nothing holds it", r.Frontier)
	}

	r = read(t, s, "tk-s", false)
	f := r.Frontier
	if f.Verdict != "stuck" || len(f.Open) != 1 || f.Open[0].Advance != (standing.Advance{On: "tk-w", Why: "unread"}) ||
		!strings.HasPrefix(f.Unread, "where tk-w stands did not read: ") || !r.Unread() {
		t.Errorf("a subject behind a wait whose holds did not read reads %+v; want stuck on it and the wait's failed read named", f)
	}
}

// The full read adds the bead's text whole, its own human gates with their
// answers, and the conversations about it with their outcomes, a convoy left
// out; a bead with no PR open reads none.
func TestTheFullReadAddsTheTextGatesAndConversations(t *testing.T) {
	s := store(
		fake.Bead{ID: "tk-g1", Title: "which way?", Status: "closed", IssueType: "gate", AwaitType: "human",
			CloseReason: "ruled: the left one"},
		fake.Bead{ID: "tk-g2", Title: "a timer", Status: "open", IssueType: "gate", AwaitType: "timer"},
		fake.Bead{ID: "tk-g3", Title: "still asking", Status: "open", IssueType: "gate", AwaitType: "human"},
		fake.Bead{ID: "tk-work", Title: "work it waits on", Status: "closed"},
		fake.Bead{ID: "tk-s", Title: "subject", Status: "open", Description: "the ask\nwhole",
			Notes: "## Current state\nruled: go", Edges: []gcbd.Edge{blocks("tk-g1"), blocks("tk-g2"), blocks("tk-g3"), blocks("tk-work")}},
		fake.Bead{ID: "tk-conv", Title: "what to do", Status: "closed", IssueType: "task", CloseReason: "ruled — go",
			Edges: []gcbd.Edge{edge("tracks", "tk-s")}},
		fake.Bead{ID: "tk-cv", Title: "input convoy", Status: "open", IssueType: "convoy", Edges: []gcbd.Edge{edge("tracks", "tk-s")}},
	)
	if r := read(t, s, "tk-s", false); r.Full != nil {
		t.Errorf("a bounded read carries the full part: %+v", r.Full)
	}
	f := read(t, s, "tk-s", true).Full
	if f == nil || f.Description != "the ask\nwhole" || f.Notes != "## Current state\nruled: go" || len(f.Unread) != 0 {
		t.Fatalf("full %+v; want the description and notes whole", f)
	}
	wantGates := []Outcome{{Ref{"tk-g1", "which way?", "closed"}, "ruled: the left one"}, {Ref{"tk-g3", "still asking", "open"}, ""}}
	if fmt.Sprint(f.Gates) != fmt.Sprint(wantGates) {
		t.Errorf("gates %+v; want the human gates with their answers", f.Gates)
	}
	if fmt.Sprint(f.Conversations) != fmt.Sprint([]Outcome{{Ref{"tk-conv", "what to do", "closed"}, "ruled — go"}}) {
		t.Errorf("conversations %+v; want the conversation with its outcome and no convoy", f.Conversations)
	}
	if f.PR != nil {
		t.Errorf("a bead with no PR reads one: %+v", f.PR)
	}
}

// A bead the store does not hold is not held, and nothing else reads.
func TestABeadTheStoreDoesNotHoldIsNotHeld(t *testing.T) {
	_, err := Over(ledger.New(store(fake.Bead{ID: "tk-a", Status: "open"})), "tk-nope", false)
	var nh *NotHeldError
	if !errors.As(err, &nh) || nh.ID != "tk-nope" {
		t.Errorf("err %v; want a NotHeldError for tk-nope", err)
	}
}

// While its record shows the PR open, the full read adds where the PR stands,
// as gctk pr status derives it: here the evaluator's answer for a PR whose
// GitHub side no read saved on the bead.
func TestTheFullReadAddsWhereAnOpenPRStands(t *testing.T) {
	s := store(fake.Bead{ID: "tk-pr", Title: "anchor", Status: "open", Metadata: map[string]string{
		"merge_result": "pull_request_pending", "pr_number": "12", "pr_url": "https://github.com/o/r/pull/12",
		"pr_repo": "o/r", "pr_head_sha": "0123456789abcdef0123456789abcdef01234567", "branch": "polecat/tk-pr",
		"merged_target": "main"}})
	f := read(t, s, "tk-pr", true).Full
	if f.PR == nil || f.PR.Status != "working" || len(f.PR.Conditions) != 1 ||
		!strings.HasPrefix(f.PR.Conditions[0], "github-unread: ") || len(f.Unread) != 0 {
		t.Errorf("an open PR reads %+v, unread %q; want working, GitHub's side unread", f.PR, f.Unread)
	}
}
