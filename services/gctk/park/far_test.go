package park

import (
	"slices"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	rtfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	waitrecord "github.com/zookanalytics/gc-toolkit/services/gctk/wait/record"
)

// farPark is a park over newStore's beads whose writer reaches a second rig,
// other, whose store holds ot-far. Its human-gate.sh writes what the script's
// create writes, `gc bd gate create --type=human --blocks <subject> --await-id
// <key>`: an open human gate under the key, as bd shows one (issue_type gate,
// await_type human), born with the subject's blocks edge onto it. It counts
// each filing.
type farPark struct {
	store, other *fake.Store
	p            *Parks
	filings      []string
}

func newFarPark(t *testing.T) *farPark {
	t.Helper()
	x := &farPark{store: newStore(), other: fake.New()}
	x.other.Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "open", IssueType: "task"})
	rt := &rtfake.Runtime{RigList: []gascity.Rig{{Name: "gc-toolkit", Prefix: "tk", Path: "/rig"}, {Name: "other", Prefix: "ot", Path: "/other"}}}
	l := ledger.New(x.store)
	rt.OnScript = func(c rtfake.Call) gascity.Result {
		x.filings = append(x.filings, c.Name+" "+strings.Join(c.Args, " "))
		subject, key := c.Args[1], c.Args[3]
		for _, g := range []string{"tk-gate1"} {
			if row, ok := x.store.Row(g); ok && row.Status == "open" {
				return gascity.Result{Output: g}
			}
		}
		x.store.Put(fake.Bead{ID: "tk-gate1", Title: strings.SplitN(c.Args[5], "\n", 2)[0], Status: "open", IssueType: "gate", AwaitType: "human", AwaitID: key})
		if err := l.AddBlocker(subject, "tk-gate1"); err != nil {
			t.Fatalf("the gate's blocks edge: %v", err)
		}
		return gascity.Result{Output: "filed\ntk-gate1"}
	}
	read := func(rig, id string) (*ledger.Record, error) {
		if rig != "other" {
			t.Errorf("read rig %s, want other", rig)
		}
		rows, err := ledger.New(x.other).Find(ledger.ByID(id).WithClosed())
		if err != nil || len(rows) == 0 {
			return nil, err
		}
		return rows[0], nil
	}
	x.p = &Parks{Ledger: l, Waits: &waitrecord.Writer{Ledger: l, City: rt, Read: read}}
	return x
}

// A park on a bead in another rig's store holds the bead and what under it has
// not started behind a human gate in its own store, which a person clears once
// that bead closes, and writes no edge into the other store.
func TestAParkOnABeadInAnotherStoreHoldsThroughAHumanGate(t *testing.T) {
	x := newFarPark(t)
	out, err := x.p.Park(Request{Bead: "tk-epic", WaitingOn: "ot-far"})
	if err != nil {
		t.Fatalf("Park: %v", err)
	}
	if len(x.filings) != 1 || !strings.HasPrefix(x.filings[0], "human-gate.sh --subject tk-epic --key waits-for-ot-far --message Clear once ot-far closes in other, so tk-epic can go on\n") {
		t.Fatalf("filings %q, want one human gate on tk-epic under waits-for-ot-far", x.filings)
	}
	if !strings.Contains(x.filings[0], `"far work", which rig other's store holds`) {
		t.Errorf("the gate %q does not name the far bead's title and rig", x.filings[0])
	}
	if got := blocksOnto(x.store, "tk-epic"); !slices.Equal(got, []string{"tk-gate1"}) {
		t.Errorf("tk-epic waits on %v, want the gate alone, with no edge into the other store", got)
	}
	if out.Blocker != "tk-gate1" || out.Title != "Clear once ot-far closes in other, so tk-epic can go on" {
		t.Errorf("out %+v, want the gate and its title", out)
	}
	if lines := out.Lines("tk-epic"); lines[0] != "park tk-gate1 holds tk-epic: Clear once ot-far closes in other, so tk-epic can go on" ||
		lines[1] != "held, not started: tk-epic tk-c1 tk-c2 tk-g1" {
		t.Errorf("lines %q", lines)
	}
}

// A park run again finds the gate the first run filed, through human-gate.sh's
// one open gate per bead and key, and after the far bead closed through the
// gate it finds on the bead, so it parks behind the same gate and files no
// second.
func TestAParkOnABeadInAnotherStoreRunAgainFindsItsGate(t *testing.T) {
	x := newFarPark(t)
	req := Request{Bead: "tk-c1", WaitingOn: "ot-far"}
	if _, err := x.p.Park(req); err != nil {
		t.Fatalf("Park: %v", err)
	}
	again, err := x.p.Park(req)
	if err != nil || again.Blocker != "tk-gate1" {
		t.Fatalf("Park again = %+v, %v, want the first run's gate", again, err)
	}
	x.other.Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "closed", IssueType: "task"})
	closed, err := x.p.Park(req)
	if err != nil || closed.Blocker != "tk-gate1" || closed.Title != "Clear once ot-far closes in other, so tk-c1 can go on" {
		t.Fatalf("Park after ot-far closed = %+v, %v, want the gate that still holds tk-c1", closed, err)
	}
	if len(x.filings) != 2 {
		t.Errorf("filings %q, want the two runs before ot-far closed, and none after", x.filings)
	}
	if got := blocksOnto(x.store, "tk-c1"); !slices.Equal(got, []string{"tk-gate1"}) {
		t.Errorf("tk-c1 waits on %v, want the one gate", got)
	}
}

// A bead in another store that a park cannot wait on is refused with nothing
// written: one no rig's prefix names, one its rig's store does not hold, one
// that is pinned, and one closed with no gate standing for it.
func TestAParkRefusesABeadInAnotherStoreThatWouldHoldNothing(t *testing.T) {
	for _, tc := range []struct {
		name, on string
		prep     func(*fake.Store)
		want     string
	}{
		{"no rig's prefix", "zz-1", nil, "zz-1's prefix names no rig the city has"},
		{"not in its store", "ot-gone", nil, "rig other's store holds no bead ot-gone"},
		{"pinned", "ot-far", func(s *fake.Store) { s.Put(fake.Bead{ID: "ot-far", Status: "pinned", IssueType: "task"}) }, "ot-far is pinned in rig other"},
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
			if len(x.filings)+len(x.store.Writes())+len(x.store.Creates())+len(x.store.EdgeWrites()) != 0 {
				t.Errorf("a refusal wrote %q %v %v %v", x.filings, x.store.Writes(), x.store.Creates(), x.store.EdgeWrites())
			}
		})
	}
}

// A gate that does not land parks nothing, and the error says so with the
// command to run again, which names the scripts directory human-gate.sh runs
// from.
func TestAParkWhoseGateDoesNotLandSaysNothingHoldsTheBead(t *testing.T) {
	x := newFarPark(t)
	x.p.Waits.City.(*rtfake.Runtime).OnScript = func(rtfake.Call) gascity.Result {
		return gascity.Result{Code: 1, Output: "the store did not answer"}
	}
	_, err := x.p.Park(Request{Bead: "tk-c1", WaitingOn: "ot-far"})
	if err == nil || Refused(err) || !strings.Contains(err.Error(), "tk-c1 is NOT parked") || !strings.Contains(err.Error(), `GCTK_SCRIPTS_DIR="$(gc <binding> scripts-dir)" gctk bead park tk-c1 --waiting-on ot-far`) {
		t.Fatalf("Park = %v, want a failure that says nothing holds tk-c1 and how to run again", err)
	}
}
