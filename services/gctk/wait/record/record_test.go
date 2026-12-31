package record

import (
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	rtfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// writer is a writer over a store holding tk-a, in a city whose rigs are
// gc-toolkit (tk), ot and ot-sub, whose prefix begins with ot's, each with a
// store of its own. Its human-gate.sh answers as the script does, with the
// gate's id as its last line, and records each call.
func writer(t *testing.T) (*Writer, *fake.Store, map[string]*fake.Store, *[]rtfake.Call) {
	t.Helper()
	s := fake.New()
	s.Put(fake.Bead{ID: "tk-a", Title: "the bead", Status: "open", IssueType: "task"})
	stores := map[string]*fake.Store{"ot": fake.New(), "ot-sub": fake.New()}
	stores["ot"].Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "open", IssueType: "task"})
	stores["ot-sub"].Put(fake.Bead{ID: "ot-sub-far", Title: "sub work", Status: "open", IssueType: "task"})
	var calls []rtfake.Call
	rt := &rtfake.Runtime{RigList: []gascity.Rig{{Name: "gc-toolkit", Prefix: "tk"}, {Name: "ot", Prefix: "ot"}, {Name: "ot-sub", Prefix: "ot-sub"}}}
	rt.OnScript = func(c rtfake.Call) gascity.Result {
		calls = append(calls, c)
		return gascity.Result{Output: "a note on stderr\ntk-gate1\n"}
	}
	read := func(rig, id string) (*ledger.Record, error) {
		rows, err := ledger.New(stores[rig]).Find(ledger.ByID(id).WithClosed())
		if err != nil || len(rows) == 0 {
			return nil, err
		}
		return rows[0], nil
	}
	return &Writer{Ledger: ledger.New(s), City: rt, Read: read}, s, stores, &calls
}

// An id's prefix, the text before its first dash, says whether it is in
// another store than a bead's.
func TestElsewhereComparesTheIdsPrefixes(t *testing.T) {
	for _, tc := range []struct {
		bead, on string
		want     bool
	}{{"tk-a", "tk-b", false}, {"tk-a", "ot-far", true}, {"tk-a.1", "tk-b", false}, {"tk-a", "tkx-b", true}} {
		if got := Elsewhere(tc.bead, tc.on); got != tc.want {
			t.Errorf("Elsewhere(%s, %s) = %v, want %v", tc.bead, tc.on, got, tc.want)
		}
	}
}

// Find reads the far bead in the store of the rig with the longest prefix its
// id begins with, and refuses one no rig's prefix names or that store does not
// hold.
func TestFindReadsTheBeadInTheRigItsPrefixNames(t *testing.T) {
	w, _, _, _ := writer(t)
	for id, rig := range map[string]string{"ot-far": "ot", "ot-sub-far": "ot-sub"} {
		far, err := w.Find("tk-a", id)
		if err != nil || far.Rig != rig || far.Row == nil || far.Row.ID != id {
			t.Errorf("Find(%s) = %+v, %v, want its row in rig %s", id, far, err, rig)
		}
	}
	for id, want := range map[string]string{"zz-1": "zz-1's prefix names no rig the city has", "ot-gone": "rig ot's store holds no bead ot-gone"} {
		if _, err := w.Find("tk-a", id); !Refused(err) || !strings.Contains(err.Error(), want) {
			t.Errorf("Find(%s) = %v, want a refusal naming %q", id, err, want)
		}
	}
}

// Hold files the human gate under the far bead's key, titled with what the
// bead does once it clears and naming the far bead's title and rig, and
// returns the id human-gate.sh printed last.
func TestHoldFilesTheGateUnderTheFarBeadsKey(t *testing.T) {
	w, _, _, calls := writer(t)
	far, err := w.Find("tk-a", "ot-far")
	if err != nil {
		t.Fatal(err)
	}
	gate, err := w.Hold("tk-a", far, "can start")
	if err != nil || gate.ID != "tk-gate1" || gate.Title != "Clear once ot-far closes in ot, so tk-a can start" {
		t.Fatalf("Hold = %+v, %v", gate, err)
	}
	if len(*calls) != 1 {
		t.Fatalf("calls %+v, want one human-gate.sh", *calls)
	}
	c := (*calls)[0]
	if c.Name != "human-gate.sh" || strings.Join(c.Args[:4], " ") != "--subject tk-a --key waits-for-ot-far" ||
		!strings.HasPrefix(c.Args[5], gate.Title+"\n") || !strings.Contains(c.Args[5], `"far work", which rig ot's store holds`) ||
		!strings.Contains(c.Args[5], "gc bd --rig ot show ot-far") {
		t.Errorf("human-gate.sh %q", c.Args)
	}
}

// Once the far bead has closed, Hold files no gate: it finds the open human
// gate under the far bead's key that the bead waits on, passing over a closed
// one and one under another key, or names none.
func TestHoldOnAFarBeadThatClosedFindsTheGateFiledBefore(t *testing.T) {
	w, s, stores, calls := writer(t)
	stores["ot"].Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "closed", IssueType: "task"})
	far, err := w.Find("tk-a", "ot-far")
	if err != nil {
		t.Fatal(err)
	}
	if gate, err := w.Hold("tk-a", far, "can start"); err != nil || gate != (Gate{}) {
		t.Fatalf("Hold with no gate = %+v, %v, want none", gate, err)
	}
	s.Put(fake.Bead{ID: "tk-old", Title: "an old gate", Status: "closed", IssueType: "gate", AwaitType: "human", AwaitID: "waits-for-ot-far"})
	s.Put(fake.Bead{ID: "tk-else", Title: "another key", Status: "open", IssueType: "gate", AwaitType: "human", AwaitID: "waits-for-ot-else"})
	s.Put(fake.Bead{ID: "tk-g2", Title: "Clear once ot-far closes in ot, so tk-a can go on", Status: "open", IssueType: "gate", AwaitType: "human", AwaitID: "waits-for-ot-far"})
	s.Put(fake.Bead{ID: "tk-a", Title: "the bead", Status: "open", IssueType: "task", Edges: []gcbd.Edge{
		{Type: gcbd.EdgeBlocks, ID: "tk-old"}, {Type: gcbd.EdgeBlocks, ID: "tk-else"}, {Type: gcbd.EdgeBlocks, ID: "tk-g2"}}})
	gate, err := w.Hold("tk-a", far, "can start")
	if err != nil || gate.ID != "tk-g2" || gate.Title != "Clear once ot-far closes in ot, so tk-a can go on" {
		t.Errorf("Hold = %+v, %v, want the open gate under the key, with its own title", gate, err)
	}
	if len(*calls) != 0 {
		t.Errorf("calls %+v, want no gate filed for a far bead that closed", *calls)
	}
}

// A human-gate.sh that fails, or exits 0 naming no gate, is an error that
// says whether the gate is filed.
func TestHoldSaysWhenTheGateDidNotLand(t *testing.T) {
	w, _, _, _ := writer(t)
	far, err := w.Find("tk-a", "ot-far")
	if err != nil {
		t.Fatal(err)
	}
	rt := w.City.(*rtfake.Runtime)
	rt.OnScript = func(rtfake.Call) gascity.Result { return gascity.Result{Code: 1, Output: "the store did not answer"} }
	if _, err := w.Hold("tk-a", far, "can start"); err == nil || Refused(err) || !strings.Contains(err.Error(), "did not land (human-gate.sh: exit 1") {
		t.Errorf("Hold = %v, want the failure", err)
	}
	rt.OnScript = func(rtfake.Call) gascity.Result { return gascity.Result{Output: "no id here"} }
	if _, err := w.Hold("tk-a", far, "can start"); err == nil || !strings.Contains(err.Error(), "named no gate") {
		t.Errorf("Hold = %v, want a gate that is not known to be filed", err)
	}
}
