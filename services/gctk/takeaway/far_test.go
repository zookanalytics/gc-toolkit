package takeaway

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	waitrecord "github.com/zookanalytics/gc-toolkit/services/gctk/wait/record"
)

// reachOther gives the world a second rig, other at /other, whose store holds
// ot-far and logs its writes marked OTHER, and the writer that holds a wait
// there. The world's store judges a cross-repository dependency on other as
// bd's resolver does, met once the bead that provides it there has closed. It
// returns the other store.
func (w *world) reachOther() *fake.Store {
	other := fake.New()
	other.Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "open", IssueType: "task"})
	other.OnWrite = func(kind, id string, args []string) {
		w.add("OTHER " + strings.ToUpper(kind) + " " + id + " " + strings.Join(args, " "))
	}
	w.store.Met = func(e gcbd.External, path string) bool {
		b, ok := other.Row(e.Capability)
		return e.Project == "other" && path == "/other" && ok && b.Status == "closed" && slices.Contains(b.Labels, e.ProvidesLabel())
	}
	w.rt.RigList = []gascity.Rig{{Name: "gc-toolkit", Prefix: "tk", Path: "/rig"}, {Name: "other", Prefix: "ot", Path: "/other"}}
	w.tk.Waits = &waitrecord.Writer{Ledger: w.tk.Ledger, City: w.rt, Open: func(r gascity.Rig) *ledger.Ledger {
		if r.Name != "other" {
			w.t.Errorf("opened rig %s, want other", r.Name)
		}
		return ledger.New(other)
	}}
	return other
}

// A wait on a bead in another rig's store is bd's cross-repository dependency
// on it, written after the headline where an edge is written, and no edge goes
// onto the bead in the other store (XSTORE).
func TestAWaitInAnotherStoreIsTheDependencyAfterTheHeadline(t *testing.T) {
	w := newWorld(t)
	w.reachOther()
	task(w, "tk-blk1", nil)
	code, out, err := w.take(Request{Bead: "tk-a", Text: "held for the other rig's fix", WaitingOn: []string{"ot-far", "tk-blk1"}})
	if code != 0 {
		t.Fatalf("(XSTORE) exits %d (%v)", code, err)
	}
	w.before("UPDATE tk-a", "DEP-ADD tk-a external:other:ot-far --type blocks", "(XSTORE) the headline comes before the dependency")
	w.before("OTHER SHIP ot-far", "DEP-ADD tk-a external:other:ot-far", "(XSTORE) the provides label comes before the dependency")
	for _, l := range w.lines("DEP-ADD ") {
		if strings.Contains(l, " ot-far") {
			t.Errorf("(XSTORE) an edge went onto the bead in the other store: %q", l)
		}
	}
	if n := len(w.lines("SCRIPT ")); n != 0 {
		t.Errorf("(XSTORE) %d scripts ran, want none: %q", n, w.log)
	}
	if !w.saidAny("waiting-on edge: tk-a depends on external:other:ot-far, bd's cross-repository dependency on ot-far in rig other") {
		t.Errorf("(XSTORE) the dependency is unsaid: %q", w.said)
	}
	has(t, out, "takeaway set on tk-a", "(XSTORE) the line")
}

// A wait in another store that would hold nothing is refused before anything
// is written: an id whose prefix names no rig, and a bead its rig's store does
// not hold (XSTORENONE).
func TestAWaitInAnotherStoreThatWouldHoldNothingIsRefused(t *testing.T) {
	for _, tc := range []struct{ on, want string }{
		{"zz-1", "--waiting-on zz-1's prefix names no rig the city has"},
		{"ot-gone", "--waiting-on rig other's store holds no bead ot-gone"},
	} {
		w := newWorld(t)
		w.reachOther()
		code, _, err := w.take(Request{Bead: "tk-a", Text: "held", WaitingOn: []string{tc.on}})
		if code != 2 || len(w.log) != 0 {
			t.Fatalf("(XSTORENONE) %s exits %d with %q written, want 2 and nothing", tc.on, code, w.log)
		}
		has(t, errText(err), tc.want, "(XSTORENONE) the refusal")
	}
}

// A run again writes none of the dependency's writes a second time, and once
// the far bead has closed a wait on it takes none (XSTOREAGAIN).
func TestAWaitInAnotherStoreRunAgainWritesNothingNew(t *testing.T) {
	w := newWorld(t)
	w.reachOther()
	req := Request{Bead: "tk-a", Text: "held", WaitingOn: []string{"ot-far"}}
	for range 2 {
		if code, _, err := w.take(req); code != 0 {
			t.Fatalf("(XSTOREAGAIN) exits %d (%v)", code, err)
		}
	}
	all := strings.Join(w.log, "\n")
	for _, write := range []string{"CONFIG-SET external_projects.other", "OTHER UPDATE ot-far --add-label export:ot-far", "OTHER SHIP ot-far", "DEP-ADD tk-a external:other:ot-far"} {
		if n := strings.Count(all, write); n != 1 {
			t.Errorf("(XSTOREAGAIN) %q written %d times, want once: %q", write, n, w.log)
		}
	}
	w = newWorld(t)
	other := w.reachOther()
	other.Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "closed", IssueType: "task"})
	if code, _, err := w.take(req); code != 0 || len(w.lines("DEP-ADD ")) != 0 || !w.saidAny("--waiting-on ot-far in rig other is closed already, so tk-a takes no wait on it") {
		t.Errorf("(XSTOREAGAIN) a closed far bead exits %d (%v), writes %q and says %q", code, err, w.log, w.said)
	}
}

// A dependency that does not land never costs the headline, and fails the verb
// with the repair: the takeaway run again, which a bead in flight takes as
// well, as tk-a is with its live run. Run again once the cause is gone, it
// makes the wait (XSTOREFAIL).
func TestADependencyThatDoesNotLandFailsTheVerbAfterTheHeadline(t *testing.T) {
	w := newWorld(t)
	other := w.reachOther()
	other.ShipErr = errors.New("bd ship refused")
	req := Request{Bead: "tk-a", Text: "held", WaitingOn: []string{"ot-far"}}
	code, _, err := w.take(req)
	if code != 4 || w.row("tk-a").Notes != Note("host", stamp, "held") {
		t.Fatalf("(XSTOREFAIL) exits %d with notes %q, want 4 and the headline", code, w.row("tk-a").Notes)
	}
	if !w.saidAny("could not hold tk-a on ot-far in rig other") || !w.saidAny("Once the cause is fixed, run this takeaway again") {
		t.Errorf("(XSTOREFAIL) the failed wait and its repair are unsaid: %q", w.said)
	}
	has(t, errText(err), "a --waiting-on wait on tk-a did not land", "(XSTOREFAIL) the error")
	other.ShipErr = nil
	if code, _, err := w.take(req); code != 0 || len(w.lines("DEP-ADD tk-a external:other:ot-far")) != 1 {
		t.Errorf("(XSTOREFAIL) the takeaway run again exits %d (%v) and writes %q, want the dependency", code, err, w.log)
	}
}

// A route counts a wait in another store that has not closed as work on a
// blocker, so the route is refused before anything is written (XSTOREROUTE).
func TestARouteOntoAWaitInAnotherStoreIsRefused(t *testing.T) {
	w := newWorld(t)
	w.reachOther()
	code, _, err := w.take(Request{Bead: "tk-a", Text: "send it once the far fix lands", WaitingOn: []string{"ot-far"}, Release: true, Route: pool})
	if code != 2 || len(w.lines("UPDATE ")) != 0 || len(w.lines("DEP-ADD ")) != 0 {
		t.Fatalf("(XSTOREROUTE) exits %d (%v) and writes %q, want 2 and nothing", code, err, w.log)
	}
	has(t, errText(err), "whose --waiting-on names ot-far", "(XSTOREROUTE) the refusal")
}

// A later call that routes the bead and names no wait still reads the wait on
// a bead in another store as work on a blocker, since the bead carries the
// dependency, so the route is refused with nothing written (XSTORELATER).
func TestALaterRouteOnABeadThatWaitsInAnotherStoreIsRefused(t *testing.T) {
	w := newWorld(t)
	w.reachOther()
	if code, _, err := w.take(Request{Bead: "tk-a", Text: "held for the other rig's fix", WaitingOn: []string{"ot-far"}}); code != 0 {
		t.Fatalf("(XSTORELATER) the first call exits %d (%v)", code, err)
	}
	w.log = nil
	code, _, err := w.take(Request{Bead: "tk-a", Text: "send it on", Release: true, Route: pool})
	if code != 2 || len(w.log) != 0 {
		t.Fatalf("(XSTORELATER) the route exits %d (%v) and writes %q, want 2 and nothing", code, err, w.log)
	}
	has(t, errText(err), "--route "+pool+" on tk-a, which is blocked by external:other:ot-far", "(XSTORELATER) the refusal")
}
