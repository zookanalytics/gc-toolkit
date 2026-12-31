package gcbd

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/gcbdtest"
)

// The adapter's acceptance test runs the bd the city runs against a scratch
// store (gcbdtest), so it pins the answer that bd gives for each kind of wait,
// each gate included, and the beads it marks blocked
// (docs/gctk-architecture.md, "The adapters"). It runs only when
// GCTK_STORE_ACCEPTANCE=1 asks for it:
//
//	GCTK_STORE_ACCEPTANCE=1 go test ./internal/gcbd -run TestStoreAcceptance -v
//
// Each case builds its beads, then compares the adapter's answer with what the
// store does.

func TestStoreAcceptance(t *testing.T) {
	if !gcbdtest.Asked() {
		t.Skip("the store acceptance test runs the city's bd on a scratch store; GCTK_STORE_ACCEPTANCE=1 runs it")
	}
	s := gcbdtest.New(t, "pb")

	// A bead with a blocks edge onto an open bead.
	own, blocker := s.Create("own"), s.Create("blocker")
	s.Edge(own, blocker, EdgeBlocks, "")
	// A bead held only through its blocked parent.
	parent, parentBlocker, child := s.Create("parent"), s.Create("parent's blocker"), s.Create("child")
	s.Edge(parent, parentBlocker, EdgeBlocks, "")
	s.Edge(child, parent, EdgeParentChild, "")
	// A parentless bead on an all-children gate whose spawner closed and then
	// gained a child that is still open.
	spawner, waiter := s.Create("spawner"), s.Create("waiter")
	s.Edge(waiter, spawner, EdgeWaitsFor, "")
	s.Run("close", spawner)
	s.Edge(s.Create("spawner's child"), spawner, EdgeParentChild, "")
	// The same gate on a bead whose parent is not blocked.
	openParent, parented := s.Create("open parent"), s.Create("parented waiter")
	s.Edge(parented, openParent, EdgeParentChild, "")
	s.Edge(parented, spawner, EdgeWaitsFor, "")
	// An any-children gate one closed child has opened, on a bead held only
	// through its blocked parent.
	anySpawner, closedChild, openChild := s.Create("any spawner"), s.Create("closed child"), s.Create("open child")
	s.Edge(closedChild, anySpawner, EdgeParentChild, "")
	s.Edge(openChild, anySpawner, EdgeParentChild, "")
	s.Run("close", closedChild)
	anyWaiter := s.Create("any waiter")
	s.Edge(anyWaiter, parent, EdgeParentChild, "")
	s.Edge(anyWaiter, anySpawner, EdgeWaitsFor, `{"gate":"any-children"}`)
	// An also_blocks edge on an open spawner with no open child.
	alsoSpawner, alsoWaiter := s.Create("also spawner"), s.Create("also waiter")
	s.Edge(alsoWaiter, alsoSpawner, EdgeWaitsFor, `{"also_blocks":"true"}`)
	// Two beads with two parents each, a blocked one and one that holds nothing.
	// bd's listing names the parent its own query for a bead's parents returns
	// last, so the blocked parent is that one under the first bead, and the
	// other one under the second.
	type twoParented struct{ id, blocked, free, names string }
	var twoParents []twoParented
	for _, blockedLast := range []bool{true, false} {
		kid := s.Create("two parents")
		s.Edge(kid, s.Create("a parent"), EdgeParentChild, "")
		s.Edge(kid, s.Create("another parent"), EdgeParentChild, "")
		rows := s.ParentRows(kid)
		if len(rows) != 2 {
			t.Fatalf("bd's parent query for %s returned %v, want its two parents", kid, rows)
		}
		x := twoParented{id: kid, blocked: rows[1], free: rows[0], names: rows[1]}
		if !blockedLast {
			x.blocked, x.free = rows[0], rows[1]
		}
		s.Edge(x.blocked, s.Create("a parent's blocker"), EdgeBlocks, "")
		twoParents = append(twoParents, x)
	}

	// What the store itself answers.
	listed, ready := s.Listing(), s.Ready()
	for _, tc := range []struct {
		name, id string
		listed   []string // nil: the listing leaves the bead out
	}{
		{"a blocks edge names its blocker", own, []string{blocker}},
		{"a bead held through its parent names the parent", child, []string{parent}},
		{"a parentless waiter on a closed spawner's gate is left out", waiter, nil},
		{"the same gate under an open parent names that parent", parented, []string{openParent}},
		{"an opened any-children gate under a blocked parent names the open spawner", anyWaiter, []string{anySpawner}},
		{"an also_blocks edge names its open spawner", alsoWaiter, []string{alsoSpawner}},
	} {
		if got, ok := listed[tc.id]; !slices.Equal(got, tc.listed) || ok != (tc.listed != nil) {
			t.Errorf("bd blocked: %s: got %v (listed %v), want %v", tc.name, got, ok, tc.listed)
		}
		if slices.Contains(ready, tc.id) {
			t.Errorf("bd ready offers %s (%s)", tc.id, tc.name)
		}
	}
	for _, x := range twoParents {
		if got := listed[x.id]; !slices.Equal(got, []string{x.names}) {
			t.Errorf("bd blocked: a bead with two parents, %s blocked and %s holding nothing: got %v, want %s, the parent its query returns last", x.blocked, x.free, got, x.names)
		}
		if slices.Contains(ready, x.id) {
			t.Errorf("bd ready offers %s, which its blocked parent %s holds", x.id, x.blocked)
		}
	}

	// What the adapter answers, through the same gc bd seam the city's reads
	// take: a gc on PATH that hands bd its arguments.
	s.Enter(t, "")
	c := &Client{bin: "gc"}
	ids := []string{own, child, waiter, parented, anyWaiter, alsoWaiter, parent}
	for _, x := range twoParents {
		ids = append(ids, x.id, x.blocked)
	}
	rows, err := c.Rows(ids)
	if err != nil {
		t.Fatal(err)
	}
	set, err := c.Blocked()
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]*Bead{}
	for i := range rows {
		byID[rows[i].ID] = &rows[i]
	}
	if b, err := set.Answer(byID[own]); err != nil || !slices.Equal(b.On, []string{blocker}) {
		t.Errorf("adapter: a blocks edge = %+v, %v; want blocked on %s", b, err, blocker)
	}
	if b, err := set.Answer(byID[child]); err != nil || b.Through != parent {
		t.Errorf("adapter: held through a parent = %+v, %v; want held through %s", b, err, parent)
	}
	for _, x := range twoParents {
		if b, err := set.Answer(byID[x.id]); err != nil || b.Through != x.blocked {
			t.Errorf("adapter: a bead with two parents = %+v, %v; want held through %s, its blocked parent", b, err, x.blocked)
		}
		if set.marked[x.free] {
			t.Errorf("the marks read names %s, a parent that holds nothing", x.free)
		}
	}
	for _, id := range []string{waiter, parented, anyWaiter, alsoWaiter} {
		_, err := set.Answer(byID[id])
		var wf *WaitsForError
		var re *ReadError
		if !errors.As(err, &wf) || errors.As(err, &re) {
			t.Errorf("adapter: %s = %v; want the waits-for error and not a read error", id, err)
		}
	}
	// The marks read names every bead a case holds, the one the listing leaves
	// out among them.
	for _, id := range ids {
		if !set.marked[id] {
			t.Errorf("the marks read does not name %s", id)
		}
	}
	// bd's show leaves out a bead the store does not hold and exits 0 beside one
	// it holds, and fails when it holds none named, so the adapter's row read
	// fails either way, naming the bead in the first case and bd's error in the
	// second.
	if out, err := s.Try("show", own, "pb-gone", "--json"); err != nil || strings.Contains(out, `"id": "pb-gone"`) {
		t.Errorf("bd show of a held bead beside one it does not hold = %v: %s; want exit 0 and no row for pb-gone", err, out)
	}
	var re *ReadError
	if _, err := c.Rows([]string{own, "pb-gone"}); !errors.As(err, &re) || re.ID != "pb-gone" {
		t.Errorf("adapter: rows with a bead the store does not hold = %v; want a read error naming pb-gone", err)
	}
	if _, err := c.Rows([]string{"pb-gone"}); !errors.As(err, &re) || !strings.Contains(err.Error(), "no issues found") {
		t.Errorf("adapter: rows of only a bead the store does not hold = %v; want a read error carrying bd's error", err)
	}

	// bd's close rule: a blocker of a bead's own refuses the close, and a bead
	// held only through its parent closes.
	if _, err := s.Try("close", own); err == nil {
		t.Errorf("bd closed %s, which an open blocker of its own holds", own)
	}
	if out, err := s.Try("close", child); err != nil {
		t.Errorf("bd refused to close %s, held only through its parent: %s", child, out)
	}

	// The adapter's edge is bd's blocks edge, which leaves the bead's status as
	// it stands. bd refuses an edge onto an id of its own prefix it does not
	// hold, and adds one onto an id of another prefix, which its show leaves
	// out.
	waits, run := s.Create("the bead"), s.Create("the run")
	s.Run("update", waits, "--status=blocked")
	if out, err := c.AddEdge(waits, run, EdgeBlocks); err != nil {
		t.Fatalf("adapter: the edge from %s onto %s = %v: %s", waits, run, err, out)
	}
	waiting, err := c.Rows([]string{waits})
	if err != nil {
		t.Fatal(err)
	}
	edges, err := waiting[0].Edges()
	if err != nil || len(edges) != 1 || edges[0].ID != run || edges[0].Type != EdgeBlocks || waiting[0].StatusLower() != "blocked" {
		t.Errorf("adapter: the bead stands %s with edges %+v (%v), want blocked with one blocks edge onto %s", waiting[0].StatusLower(), edges, err, run)
	}
	if _, err := c.AddEdge(waits, "pb-gone", EdgeBlocks); err == nil {
		t.Error("adapter: bd added an edge onto an id of its own prefix it does not hold")
	}
	if out, err := c.AddEdge(waits, "zz-gone", EdgeBlocks); err != nil || strings.Contains(s.Run("show", waits, "--json"), "zz-gone") {
		t.Errorf("adapter: an edge onto an id of another prefix = %v: %s; want exit 0 and no edge a show names", err, out)
	}

	// One update names several beads, and gives each the priority.
	second := s.Create("the run's step")
	if out, err := c.Update(run, second, "--priority=1"); err != nil {
		t.Fatalf("adapter: the priority of %s and %s = %v: %s", run, second, err, out)
	}
	if rows, err := c.Rows([]string{run, second}); err != nil || len(rows) != 2 || rows[0].PriorityInt() != 1 || rows[1].PriorityInt() != 1 {
		t.Errorf("adapter: the beads read %+v (%v), want both at P1", rows, err)
	}
}

// The prefix the adapter reads is the one bd's create mints an id from, in a
// store whose config.yaml names another prefix, which bd's where names instead.
func TestStoreAcceptanceTheCreatesPrefix(t *testing.T) {
	if !gcbdtest.Asked() {
		t.Skip("the store acceptance test runs the city's bd on a scratch store; GCTK_STORE_ACCEPTANCE=1 runs it")
	}
	s := gcbdtest.New(t, "pb")
	yaml, err := os.OpenFile(filepath.Join(s.DB(), "config.yaml"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := yaml.WriteString("issue-prefix: rb\n"); err != nil {
		t.Fatal(err)
	}
	if err := yaml.Close(); err != nil {
		t.Fatal(err)
	}
	var where struct {
		Prefix string `json:"prefix"`
	}
	if err := json.Unmarshal([]byte(s.Run("where", "--json")), &where); err != nil || where.Prefix != "rb" {
		t.Fatalf("bd where names the prefix %q (%v); want rb, the one config.yaml names", where.Prefix, err)
	}
	minted := s.Create("minted")
	if !strings.HasPrefix(minted, "pb-") {
		t.Fatalf("bd's create minted %s; want an id of the store's setting pb", minted)
	}

	s.Enter(t, "")
	if p, err := (&Client{bin: "gc"}).In(s.DB()).Prefix(); err != nil || p != "pb" {
		t.Errorf("adapter: Prefix() = %q, %v; want pb, the prefix of %s", p, err, minted)
	}
}

// The listing's narrowing, as the bounded reads take it: an assignee matches
// one name exactly, the statuses named are each read, and Listed leaves out the
// wisp the listing hides unless asked.
func TestStoreAcceptanceNarrowsTheListing(t *testing.T) {
	if !gcbdtest.Asked() {
		t.Skip("the store acceptance test runs the city's bd on a scratch store; GCTK_STORE_ACCEPTANCE=1 runs it")
	}
	s := gcbdtest.New(t, "pn")
	queued := s.Create("queued", "--assignee", "rig/refinery")
	claimed := s.Create("claimed", "--assignee", "rig/refinery", "--status", "in_progress")
	near := s.Create("near", "--assignee", "rig/refinery-2")
	wisp := s.Create("wisp", "--assignee", "rig/refinery", "--ephemeral")
	blocked := s.Create("blocked", "--assignee", "rig/refinery", "--status", "blocked")
	s.Enter(t, "")
	c := &Client{bin: "gc"}
	for _, tc := range []struct {
		name string
		q    Query
		want []string
	}{
		{"one assignee's open beads that the listing shows", Query{Assignee: "rig/refinery", Statuses: []string{"open"}, Listed: true}, []string{queued}},
		{"the open and in-progress beads that the listing shows", Query{Every: true, Statuses: []string{"open", "in_progress"}, Listed: true}, []string{claimed, near, queued}},
		{"one assignee's open beads in every plane", Query{Assignee: "rig/refinery", Statuses: []string{"open"}}, []string{queued, wisp}},
	} {
		rows, err := c.Find(tc.q)
		var got []string
		for _, r := range rows {
			got = append(got, r.ID)
		}
		slices.Sort(got)
		want := slices.Sorted(slices.Values(tc.want))
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("%s = %v, %v; want %v (blocked %s)", tc.name, got, err, want, blocked)
		}
	}
}

// The adapter's comment lands in bd's comment thread whole, a text that opens
// with a dash included.
func TestStoreAcceptanceTheCommentLandsWhole(t *testing.T) {
	if !gcbdtest.Asked() {
		t.Skip("the store acceptance test runs the city's bd on a scratch store; GCTK_STORE_ACCEPTANCE=1 runs it")
	}
	s := gcbdtest.New(t, "pc")
	id := s.Create("commented")
	s.Enter(t, "")
	text := "- found x\n- measured y"
	if out, err := (&Client{bin: "gc"}).Comment(id, text); err != nil {
		t.Fatalf("adapter: Comment = %v: %s", err, out)
	}
	var thread []struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal([]byte(s.Run("comments", id, "--json")), &thread); err != nil || len(thread) != 1 || thread[0].Text != text {
		t.Errorf("bd's thread holds %+v (%v); want the one comment %q", thread, err, text)
	}
}

// A cross-repository dependency, as the adapter writes and reads it
// ([External]): the store's config takes the other store's entry, bd takes the
// same dependency twice as one edge, a list row carries it and a show row
// leaves it out, and the blocked listing names its reference among the bead's
// blockers while it is unmet, with no blocked mark. The harness's stores run in
// proxied-server mode, from which bd opens no other store, so there the
// dependency stays unmet whatever the other store holds, and bd ship refuses.
func TestStoreAcceptanceACrossRepositoryDependency(t *testing.T) {
	if !gcbdtest.Asked() {
		t.Skip("the store acceptance test runs the city's bd on a scratch store; GCTK_STORE_ACCEPTANCE=1 runs it")
	}
	s, o := gcbdtest.New(t, "pd"), gcbdtest.New(t, "pe")
	far, waiter := o.Create("far"), s.Create("waiter")
	s.Enter(t, "")
	c := &Client{bin: "gc"}
	const key = "external_projects.pe"
	if v, err := c.Config(key); err != nil || v != "" {
		t.Fatalf("Config(%s) before any write = %q, %v; want empty", key, v, err)
	}
	if out, err := c.SetConfig(key, o.Dir); err != nil {
		t.Fatalf("SetConfig: %v: %s", err, out)
	}
	if v, err := c.Config(key); err != nil || v != o.Dir {
		t.Fatalf("Config(%s) = %q, %v; want %s", key, v, err, o.Dir)
	}
	x := External{Project: "pe", Capability: far}
	for range 2 {
		if out, err := c.AddEdge(waiter, x.Ref(), EdgeBlocks); err != nil {
			t.Fatalf("AddEdge(%s): %v: %s", x.Ref(), err, out)
		}
	}
	listed, err := c.Find(Query{IDs: []string{waiter}})
	if err != nil || len(listed) != 1 {
		t.Fatalf("Find(%s) = %v, %v", waiter, listed, err)
	}
	if edges, err := listed[0].Edges(); err != nil || len(edges) != 1 || edges[0].ID != x.Ref() || edges[0].Type != EdgeBlocks {
		t.Errorf("the list row's edges = %+v, %v; want the one dependency on %s", edges, err, x.Ref())
	}
	shown, err := c.Rows([]string{waiter})
	if err != nil || len(shown) != 1 {
		t.Fatalf("Rows(%s) = %v, %v", waiter, shown, err)
	}
	if edges, err := shown[0].Edges(); err != nil || len(edges) != 0 {
		t.Errorf("the show row's edges = %+v, %v; want none, as bd's show leaves the dependency out", edges, err)
	}
	set, err := c.Blocked()
	if err != nil {
		t.Fatal(err)
	}
	if !set.Lists(waiter, x.Ref()) || set.marked[waiter] {
		t.Errorf("the blocked set = %+v; want %s listed as held by %s, with no mark", set, waiter, x.Ref())
	}
	if ready, err := c.ReadyIDs(); err != nil || slices.Contains(ready, waiter) {
		t.Errorf("ReadyIDs() = %v, %v; want %s held out", ready, err, waiter)
	}
}

// A member held through its blocked epic that carries a cross-repository
// dependency: bd's blocked listing names the epic, then the dependency, and the
// store's answer holds the member on the dependency, its own wait.
func TestStoreAcceptanceAMemberHeldThroughItsEpicIsHeldOnItsDependency(t *testing.T) {
	if !gcbdtest.Asked() {
		t.Skip("the store acceptance test runs the city's bd on a scratch store; GCTK_STORE_ACCEPTANCE=1 runs it")
	}
	s, o := gcbdtest.New(t, "pf"), gcbdtest.New(t, "pg")
	far := o.Create("far")
	blocker, epic := s.Create("blocker"), s.Create("epic", "--type", "epic")
	member := s.Create("member", "--parent", epic)
	s.Edge(epic, blocker, EdgeBlocks, "")
	s.Enter(t, "")
	c := &Client{bin: "gc"}
	if out, err := c.SetConfig("external_projects.pg", o.Dir); err != nil {
		t.Fatalf("SetConfig: %v: %s", err, out)
	}
	x := External{Project: "pg", Capability: far}
	if out, err := c.AddEdge(member, x.Ref(), EdgeBlocks); err != nil {
		t.Fatalf("AddEdge(%s): %v: %s", x.Ref(), err, out)
	}
	listed, err := c.Find(Query{IDs: []string{member}})
	if err != nil || len(listed) != 1 {
		t.Fatalf("Find(%s) = %v, %v", member, listed, err)
	}
	set, err := c.Blocked()
	if err != nil {
		t.Fatal(err)
	}
	if !set.Lists(member, epic) || !set.Lists(member, x.Ref()) {
		t.Errorf("the blocked set = %+v; want %s listed as held by %s and by %s", set, member, epic, x.Ref())
	}
	if b, err := set.Answer(&listed[0]); err != nil || !b.Blocked || !slices.Equal(b.On, []string{x.Ref()}) || b.Through != "" {
		t.Errorf("the answer for %s = %+v, %v; want blocked on %s alone", member, b, err, x.Ref())
	}
}
