package takeaway

import (
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	rtfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	waitrecord "github.com/zookanalytics/gc-toolkit/services/gctk/wait/record"
)

// reachOther gives the world a second rig, other, whose store holds ot-far,
// and the writer that holds a wait there. Its human-gate.sh writes what the
// script's create writes, `gc bd gate create --type=human --blocks <subject>
// --await-id <key>`: an open human gate under the key, as bd shows one
// (issue_type gate, await_type human), born with the subject's blocks edge
// onto it, or the open gate it filed already for that subject and key. Every
// other script runs as the world runs it. It returns the other store.
func (w *world) reachOther() *fake.Store {
	other := fake.New()
	other.Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "open", IssueType: "task"})
	w.rt.RigList = []gascity.Rig{{Name: "gc-toolkit", Prefix: "tk", Path: "/rig"}, {Name: "other", Prefix: "ot", Path: "/other"}}
	scripts := w.rt.OnScript
	w.rt.OnScript = func(c rtfake.Call) gascity.Result {
		if c.Name != "human-gate.sh" {
			return scripts(c)
		}
		w.add("SCRIPT " + c.Name + " " + strings.Join(c.Args, " "))
		subject, key := c.Args[1], c.Args[3]
		if g, ok := w.store.Row("tk-gate1"); ok && g.Status == "open" && g.AwaitID == key {
			return gascity.Result{Output: "tk-gate1"}
		}
		w.put(fake.Bead{ID: "tk-gate1", Title: strings.SplitN(c.Args[5], "\n", 2)[0], Status: "open", IssueType: "gate", AwaitType: "human", AwaitID: key})
		if err := w.tk.Ledger.AddBlocker(subject, "tk-gate1"); err != nil {
			w.t.Fatalf("the gate's blocks edge: %v", err)
		}
		return gascity.Result{Output: "filed\ntk-gate1"}
	}
	w.tk.Waits = &waitrecord.Writer{Ledger: w.tk.Ledger, City: w.rt, Read: func(rig, id string) (*ledger.Record, error) {
		if rig != "other" {
			w.t.Errorf("read rig %s, want other", rig)
		}
		rows, err := ledger.New(other).Find(ledger.ByID(id).WithClosed())
		if err != nil || len(rows) == 0 {
			return nil, err
		}
		return rows[0], nil
	}}
	return other
}

// A wait on a bead in another rig's store is held by a human gate in the
// bead's own store, filed after the headline where an edge is written, and no
// edge goes into the other store (XSTORE).
func TestAWaitInAnotherStoreIsHeldByAHumanGateAfterTheHeadline(t *testing.T) {
	w := newWorld(t)
	w.reachOther()
	task(w, "tk-blk1", nil)
	code, out, err := w.take(Request{Bead: "tk-a", Text: "held for the other rig's fix", WaitingOn: []string{"ot-far", "tk-blk1"}})
	if code != 0 {
		t.Fatalf("(XSTORE) exits %d (%v)", code, err)
	}
	gates := w.lines("SCRIPT human-gate.sh ")
	if len(gates) != 1 || !strings.HasPrefix(gates[0], "SCRIPT human-gate.sh --subject tk-a --key waits-for-ot-far --message Clear once ot-far closes in other, so tk-a can go on\n") {
		t.Fatalf("(XSTORE) the gates filed are %q, want one on tk-a under waits-for-ot-far", gates)
	}
	has(t, gates[0], `"far work", which rig other's store holds`, "(XSTORE) the gate names the far bead")
	w.before("UPDATE tk-a", "SCRIPT human-gate.sh", "(XSTORE) the headline comes before the gate")
	for _, l := range w.lines("DEP-ADD ") {
		if strings.Contains(l, "ot-far") {
			t.Errorf("(XSTORE) an edge went into the other store: %q", l)
		}
	}
	if !w.saidAny("waiting-on gate: tk-a waits on the human gate tk-gate1, which a person clears once ot-far closes in rig other") {
		t.Errorf("(XSTORE) the gate is unsaid: %q", w.said)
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

// A run again finds the gate the first run filed, and once the far bead has
// closed it files none: it names the gate that still holds the bead, or, with
// none standing, says the bead takes no wait (XSTOREAGAIN).
func TestAWaitInAnotherStoreRunAgainFindsItsGate(t *testing.T) {
	w := newWorld(t)
	other := w.reachOther()
	req := Request{Bead: "tk-a", Text: "held", WaitingOn: []string{"ot-far"}}
	for range 2 {
		if code, _, err := w.take(req); code != 0 {
			t.Fatalf("(XSTOREAGAIN) exits %d (%v)", code, err)
		}
	}
	other.Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "closed", IssueType: "task"})
	if code, _, err := w.take(req); code != 0 {
		t.Fatalf("(XSTOREAGAIN) after ot-far closed exits %d (%v)", code, err)
	}
	if n := len(w.lines("SCRIPT human-gate.sh ")); n != 2 {
		t.Errorf("(XSTOREAGAIN) %d filings, want one per run before ot-far closed", n)
	}
	if !w.saidAny("tk-a still waits on tk-gate1, the human gate an earlier run filed for it") {
		t.Errorf("(XSTOREAGAIN) the standing gate is unsaid: %q", w.said)
	}
	w = newWorld(t)
	other = w.reachOther()
	other.Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "closed", IssueType: "task"})
	if code, _, err := w.take(req); code != 0 || len(w.lines("SCRIPT human-gate.sh ")) != 0 || !w.saidAny("--waiting-on ot-far in rig other is closed already, so tk-a takes no wait on it") {
		t.Errorf("(XSTOREAGAIN) a closed far bead with no gate exits %d (%v), files %q and says %q", code, err, w.lines("SCRIPT human-gate.sh "), w.said)
	}
}

// A gate that does not land never costs the headline, and fails the verb with
// the gate to file by hand (XSTOREFAIL).
func TestAGateThatDoesNotLandFailsTheVerbAfterTheHeadline(t *testing.T) {
	w := newWorld(t)
	w.reachOther()
	w.rt.OnScript = func(rtfake.Call) gascity.Result { return gascity.Result{Code: 1, Output: "the store did not answer"} }
	code, _, err := w.take(Request{Bead: "tk-a", Text: "held", WaitingOn: []string{"ot-far"}})
	if code != 4 || w.row("tk-a").Notes != Note("host", stamp, "held") {
		t.Fatalf("(XSTOREFAIL) exits %d with notes %q, want 4 and the headline", code, w.row("tk-a").Notes)
	}
	if !w.saidAny("could not hold tk-a on ot-far in rig other") || !w.saidAny("/pack/scripts/human-gate.sh --subject tk-a --key waits-for-ot-far") {
		t.Errorf("(XSTOREFAIL) the failed gate and its repair are unsaid: %q", w.said)
	}
	has(t, errText(err), "a --waiting-on wait on tk-a did not land", "(XSTOREFAIL) the error")
}

// A route counts a wait in another store that has not closed as work on a
// blocker, since its gate stands in for that bead's work, so the route is
// refused before anything is written (XSTOREROUTE).
func TestARouteOntoAWaitInAnotherStoreIsRefused(t *testing.T) {
	w := newWorld(t)
	w.reachOther()
	code, _, err := w.take(Request{Bead: "tk-a", Text: "send it once the far fix lands", WaitingOn: []string{"ot-far"}, Release: true, Route: pool})
	if code != 2 || len(w.lines("UPDATE ")) != 0 || len(w.lines("SCRIPT human-gate.sh ")) != 0 {
		t.Fatalf("(XSTOREROUTE) exits %d (%v) and writes %q, want 2 and nothing", code, err, w.log)
	}
	has(t, errText(err), "whose --waiting-on names ot-far", "(XSTOREROUTE) the refusal")
}
