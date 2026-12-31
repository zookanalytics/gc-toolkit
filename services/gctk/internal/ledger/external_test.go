package ledger

import (
	"slices"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
)

// A cross-repository dependency stays on the bead's record, which the store
// holds no row for, with its capability as its title and the status bd's
// blocked listing gives it: open while the listing names it, closed once it
// does not, and unread on a closed bead, which the listing never names. The
// store's answer holds the bead on it while it is open, and the snapshot reads
// no bead for its reference.
func TestASnapshotKeepsACrossRepositoryDependency(t *testing.T) {
	const ref = "external:other:ot-far"
	s := fake.New()
	s.Put(fake.Bead{ID: "waiter", Status: "open", Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: ref}}})
	if _, err := s.SetConfig("external_projects.other", "/other"); err != nil {
		t.Fatal(err)
	}
	met := false
	s.Met = func(x gcbd.External, path string) bool { return met && x.Capability == "ot-far" && path == "/other" }
	edge := func() gcbd.Edge {
		t.Helper()
		snap, err := New(s).Read("waiter")
		if err != nil {
			t.Fatal(err)
		}
		r, _ := snap.Record("waiter")
		edges, err := r.Edges()
		if err != nil || len(edges) != 1 {
			t.Fatalf("waiter's edges = %+v, %v", edges, err)
		}
		return edges[0]
	}
	snap, err := New(s).Read("waiter")
	if err != nil {
		t.Fatal(err)
	}
	if b, err := snap.Blocking("waiter"); err != nil || !b.Blocked || !slices.Equal(b.On, []string{ref}) {
		t.Errorf("waiter = %+v, %v; want blocked on %s", b, err, ref)
	}
	if e := edge(); e.ID != ref || e.Type != gcbd.EdgeBlocks || e.Status != "open" || e.Title != "ot-far" {
		t.Errorf("the unmet edge = %+v, want %s open, titled ot-far", e, ref)
	}
	for _, q := range s.Finds() {
		if slices.Contains(q.IDs, ref) {
			t.Errorf("the snapshot read %s as a bead: %+v", ref, q)
		}
	}
	met = true
	snap, err = New(s).Read("waiter")
	if err != nil {
		t.Fatal(err)
	}
	if b, err := snap.Blocking("waiter"); err != nil || b.Blocked {
		t.Errorf("waiter once met = %+v, %v; want clear", b, err)
	}
	if e := edge(); e.Status != "closed" {
		t.Errorf("the met edge = %+v, want closed", e)
	}
	met = false
	s.Put(fake.Bead{ID: "waiter", Status: "closed", Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: ref}}})
	if e := edge(); e.Status != "" {
		t.Errorf("the edge of a closed bead = %+v, want its status unread", e)
	}
}
