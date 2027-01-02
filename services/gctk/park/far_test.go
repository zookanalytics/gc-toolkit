package park

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	rtfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	waitrecord "github.com/zookanalytics/gc-toolkit/services/gctk/wait/record"
)

// farPark is a park over newStore's beads whose writer reaches a second rig,
// other at /other, whose store holds ot-far. The park's store judges a
// cross-repository dependency on other as bd's resolver does, met once the
// bead that provides it there has closed.
type farPark struct {
	store, other *fake.Store
	p            *Parks
}

func newFarPark(t *testing.T) *farPark {
	t.Helper()
	x := &farPark{store: newStore(), other: fake.New()}
	x.other.Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "open", IssueType: "task"})
	x.store.Met = func(e gcbd.External, path string) bool {
		b, ok := x.other.Row(e.Capability)
		return e.Project == "other" && path == "/other" && ok && b.Status == "closed" && slices.Contains(b.Labels, e.ProvidesLabel())
	}
	rt := &rtfake.Runtime{RigList: []gascity.Rig{{Name: "gc-toolkit", Prefix: "tk", Path: "/rig"}, {Name: "other", Prefix: "ot", Path: "/other"}}}
	l := ledger.New(x.store)
	open := func(r gascity.Rig) *ledger.Ledger {
		if r.Name != "other" {
			t.Errorf("opened rig %s, want other", r.Name)
		}
		return ledger.New(x.other)
	}
	x.p = &Parks{Ledger: l, Waits: &waitrecord.Writer{Ledger: l, City: rt, Open: open}}
	return x
}

// A park on a bead in another rig's store holds the bead and what under it has
// not started by bd's cross-repository dependency on that bead, which the park
// names as its blocker, and lets them go once that bead closes. It files no
// gate.
func TestAParkOnABeadInAnotherStoreHoldsByTheDependency(t *testing.T) {
	x := newFarPark(t)
	out, err := x.p.Park(Request{Bead: "tk-epic", WaitingOn: "ot-far"})
	if err != nil {
		t.Fatalf("Park: %v", err)
	}
	if got := blocksOnto(x.store, "tk-epic"); !slices.Equal(got, []string{"external:other:ot-far"}) {
		t.Errorf("tk-epic waits on %v, want the dependency alone", got)
	}
	if far, _ := x.other.Row("ot-far"); !slices.Contains(far.Labels, "provides:ot-far") {
		t.Errorf("ot-far = %+v, want it to carry provides:ot-far", far)
	}
	if len(x.store.Creates()) != 0 {
		t.Errorf("creates %v, want no gate", x.store.Creates())
	}
	if out.Blocker != "external:other:ot-far" || out.Title != "far work" {
		t.Errorf("out %+v, want the dependency and the far bead's title", out)
	}
	if lines := out.Lines("tk-epic"); lines[0] != "park external:other:ot-far holds tk-epic: far work" ||
		lines[1] != "held, not started: tk-epic tk-c1 tk-c2 tk-g1" {
		t.Errorf("lines %q", lines)
	}
	blocked := func() bool {
		set, err := x.store.Blocked()
		if err != nil {
			t.Fatal(err)
		}
		return set.Lists("tk-epic", "external:other:ot-far")
	}
	if !blocked() {
		t.Fatal("tk-epic is not held while ot-far is open")
	}
	far, _ := x.other.Row("ot-far")
	far.Status = "closed"
	x.other.Put(far)
	if blocked() {
		t.Error("tk-epic is still held once ot-far closed")
	}
}

// A park run again writes nothing a second time, and parks behind the same
// dependency.
func TestAParkOnABeadInAnotherStoreRunAgainWritesNothingNew(t *testing.T) {
	x := newFarPark(t)
	req := Request{Bead: "tk-c1", WaitingOn: "ot-far"}
	if _, err := x.p.Park(req); err != nil {
		t.Fatalf("Park: %v", err)
	}
	edges, writes := len(x.store.EdgeWrites()), len(x.other.Writes())
	again, err := x.p.Park(req)
	if err != nil || again.Blocker != "external:other:ot-far" {
		t.Fatalf("Park again = %+v, %v, want the same dependency", again, err)
	}
	if len(x.store.EdgeWrites()) != edges || len(x.other.Writes()) != writes {
		t.Errorf("a park again wrote %v %v", x.store.EdgeWrites()[edges:], x.other.Writes()[writes:])
	}
}

// A bead in another store that a park cannot wait on is refused with nothing
// written: one no rig's prefix names, one its rig's store does not hold, one
// that is pinned, and one that has closed.
func TestAParkRefusesABeadInAnotherStoreThatWouldHoldNothing(t *testing.T) {
	for _, tc := range []struct {
		name, on string
		prep     func(*fake.Store)
		want     string
	}{
		{"no rig's prefix", "zz-1", nil, "zz-1's prefix names no rig the city has"},
		{"not in its store", "ot-gone", nil, "rig other's store holds no bead ot-gone"},
		{"pinned", "ot-far", func(s *fake.Store) { s.Put(fake.Bead{ID: "ot-far", Status: "pinned", IssueType: "task"}) }, "ot-far is pinned"},
		{"closed", "ot-far", func(s *fake.Store) { s.Put(fake.Bead{ID: "ot-far", Status: "closed", IssueType: "task"}) }, "ot-far is closed in rig other, so a park on it holds nothing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newFarPark(t)
			if tc.prep != nil {
				tc.prep(x.other)
			}
			_, err := x.p.Park(Request{Bead: "tk-c1", WaitingOn: tc.on})
			if !Refused(err) || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Park = %v, want a refusal naming %q", err, tc.want)
			}
			if len(x.store.Writes())+len(x.store.Creates())+len(x.store.EdgeWrites())+len(x.other.Writes()) != 0 {
				t.Errorf("a refusal wrote %v %v %v %v", x.store.Writes(), x.store.Creates(), x.store.EdgeWrites(), x.other.Writes())
			}
		})
	}
}

// A write of the dependency's that does not land parks nothing, and the error
// says so with the command to run again.
func TestAParkWhoseDependencyDoesNotLandSaysNothingHoldsTheBead(t *testing.T) {
	x := newFarPark(t)
	x.other.ShipErr = errors.New("bd ship refused")
	_, err := x.p.Park(Request{Bead: "tk-c1", WaitingOn: "ot-far"})
	if err == nil || Refused(err) || !strings.Contains(err.Error(), "tk-c1 is NOT parked") || !strings.Contains(err.Error(), "gctk bead park tk-c1 --waiting-on ot-far") {
		t.Fatalf("Park = %v, want a failure that says nothing holds tk-c1 and how to run again", err)
	}
	if got := blocksOnto(x.store, "tk-c1"); len(got) != 0 {
		t.Errorf("tk-c1 waits on %v, want nothing", got)
	}
}
