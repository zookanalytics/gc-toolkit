package record

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	rtfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// world is a writer over a store holding tk-a, in a city whose rigs are
// gc-toolkit (tk) at /rig, other (ot) at /other and other-sub (ot-sub) at
// /sub, whose prefix begins with ot's, each with a store of its own, and one
// log of every write, each store's marked with its rig.
type world struct {
	w      *Writer
	store  *fake.Store
	stores map[string]*fake.Store
	log    []string
}

func newWorld(t *testing.T) *world {
	t.Helper()
	x := &world{store: fake.New(), stores: map[string]*fake.Store{"other": fake.New(), "other-sub": fake.New()}}
	x.store.Put(fake.Bead{ID: "tk-a", Title: "the bead", Status: "open", IssueType: "task"})
	x.stores["other"].Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "open", IssueType: "task"})
	x.stores["other-sub"].Put(fake.Bead{ID: "ot-sub-far", Title: "sub work", Status: "open", IssueType: "task"})
	x.store.OnWrite = func(kind, id string, args []string) {
		x.log = append(x.log, strings.ToUpper(kind)+" "+id+" "+strings.Join(args, " "))
	}
	for rig, s := range x.stores {
		s.OnWrite = func(kind, id string, args []string) {
			x.log = append(x.log, rig+" "+strings.ToUpper(kind)+" "+id+" "+strings.Join(args, " "))
		}
	}
	rt := &rtfake.Runtime{RigList: []gascity.Rig{
		{Name: "gc-toolkit", Prefix: "tk", Path: "/rig"},
		{Name: "other", Prefix: "ot", Path: "/other"},
		{Name: "other-sub", Prefix: "ot-sub", Path: "/sub"},
	}}
	x.w = &Writer{Ledger: ledger.New(x.store), City: rt, Open: func(r gascity.Rig) *ledger.Ledger {
		if r.Path == "" {
			t.Errorf("Open(%+v), want a rig with a path", r)
		}
		return ledger.New(x.stores[r.Name])
	}}
	return x
}

// find is Find of on for tk-a, which must stand.
func (x *world) find(t *testing.T, on string) Far {
	t.Helper()
	far, err := x.w.Find("tk-a", on)
	if err != nil {
		t.Fatalf("Find(%s): %v", on, err)
	}
	return far
}

// Find reads the far bead in the store of the rig with the longest prefix its
// id begins with.
func TestFindReadsTheBeadInTheRigItsPrefixNames(t *testing.T) {
	x := newWorld(t)
	for id, rig := range map[string]string{"ot-far": "other", "ot-sub-far": "other-sub"} {
		far := x.find(t, id)
		if far.Rig != rig || far.Row == nil || far.Row.ID != id || far.Ref() != "external:"+rig+":"+id {
			t.Errorf("Find(%s) = %+v, want its row in rig %s", id, far, rig)
		}
	}
}

// Find refuses, with nothing written, a far bead the dependency cannot hold a
// wait on: one no rig's prefix names, one its rig's store does not hold, one
// that is pinned, one in a rig whose name the dependency cannot carry, and one
// whose rig the waiting store's config names at another path.
func TestFindRefusesAWaitTheDependencyCannotHold(t *testing.T) {
	for name, c := range map[string]struct {
		on   string
		prep func(*world)
		want string
	}{
		"no rig's prefix":  {"zz-1", nil, "zz-1's prefix names no rig the city has"},
		"not in its store": {"ot-gone", nil, "rig other's store holds no bead ot-gone"},
		"pinned": {"ot-far", func(x *world) {
			x.stores["other"].Put(fake.Bead{ID: "ot-far", Status: "pinned", IssueType: "task"})
		}, "ot-far is pinned"},
		"a rig name the dependency cannot carry": {"ot-far", func(x *world) {
			x.w.City.(*rtfake.Runtime).RigList[1].Name = "Other"
			x.stores["Other"] = x.stores["other"]
		}, "rig Other's name holds a character the project of bd's cross-repository dependency cannot carry"},
		"an entry at another path": {"ot-far", func(x *world) {
			if _, err := x.store.SetConfig("external_projects.other", "/elsewhere"); err != nil {
				t.Fatal(err)
			}
			x.log = nil
		}, "tk-a's store names rig other's store at /elsewhere (external_projects.other), and the city keeps rig other at /other, so bd would judge a wait on ot-far from a store that is not that rig's. Set the entry to the rig's path, then run again: gc bd config set external_projects.other /other"},
	} {
		t.Run(name, func(t *testing.T) {
			x := newWorld(t)
			if c.prep != nil {
				c.prep(x)
			}
			_, err := x.w.Find("tk-a", c.on)
			if !Refused(err) || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("Find(%s) = %v, want a refusal naming %q", c.on, err, c.want)
			}
			if len(x.log) != 0 {
				t.Errorf("a refusal wrote %q", x.log)
			}
		})
	}
}

// Hold writes the dependency in order, the waiting store's entry for the rig,
// the export label and bd ship's provides label on the far bead, then the
// dependency on the bead, and a Hold again writes none of them a second time.
func TestHoldWritesTheDependencyOnce(t *testing.T) {
	x := newWorld(t)
	wrote, err := x.w.Hold("tk-a", x.find(t, "ot-far"))
	if err != nil || !wrote {
		t.Fatalf("Hold = %v, %v, want the writes made", wrote, err)
	}
	want := []string{
		"CONFIG-SET external_projects.other /other",
		"other UPDATE ot-far --add-label export:ot-far",
		"other SHIP ot-far ot-far",
		"DEP-ADD tk-a external:other:ot-far --type blocks",
	}
	if !slices.Equal(x.log, want) {
		t.Fatalf("writes %q, want %q", x.log, want)
	}
	x.log = nil
	again, err := x.w.Hold("tk-a", x.find(t, "ot-far"))
	if err != nil || again || len(x.log) != 0 {
		t.Errorf("Hold again = %v, %v, writes %q, want nothing written", again, err, x.log)
	}
}

// The dependency holds the bead while the far bead is open and lets it go once
// that bead closes, as bd's blocked listing reads it.
func TestTheDependencyHoldsTheBeadUntilTheFarBeadCloses(t *testing.T) {
	x := newWorld(t)
	x.store.Met = func(e gcbd.External, path string) bool {
		b, ok := x.stores[e.Project].Row(e.Capability)
		return path == "/"+e.Project && ok && b.Status == "closed" && slices.Contains(b.Labels, e.ProvidesLabel())
	}
	if _, err := x.w.Hold("tk-a", x.find(t, "ot-far")); err != nil {
		t.Fatal(err)
	}
	blocked := func() bool {
		set, err := x.store.Blocked()
		if err != nil {
			t.Fatal(err)
		}
		return set.Lists("tk-a", "external:other:ot-far")
	}
	if !blocked() {
		t.Fatal("tk-a is not held by external:other:ot-far while ot-far is open")
	}
	far, _ := x.stores["other"].Row("ot-far")
	far.Status = "closed"
	x.stores["other"].Put(far)
	if blocked() {
		t.Error("tk-a is still held once ot-far closed")
	}
}

// A far bead that has closed takes no wait, and Hold writes nothing.
func TestHoldOnAFarBeadThatClosedWritesNothing(t *testing.T) {
	x := newWorld(t)
	x.stores["other"].Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "closed", IssueType: "task"})
	wrote, err := x.w.Hold("tk-a", x.find(t, "ot-far"))
	if err != nil || wrote || len(x.log) != 0 {
		t.Errorf("Hold = %v, %v, writes %q, want nothing written", wrote, err, x.log)
	}
}

// A write that does not land stops Hold there, with an error that is no
// refusal and says what did not land.
func TestHoldStopsAtAWriteThatDoesNotLand(t *testing.T) {
	x := newWorld(t)
	x.stores["other"].ShipErr = errors.New("bd ship refused")
	_, err := x.w.Hold("tk-a", x.find(t, "ot-far"))
	if err == nil || Refused(err) || !strings.Contains(err.Error(), "bd ship did not give ot-far the label provides:ot-far in rig other's store") {
		t.Fatalf("Hold = %v, want the ship's failure", err)
	}
	if slices.ContainsFunc(x.log, func(l string) bool { return strings.HasPrefix(l, "DEP-ADD") }) {
		t.Errorf("writes %q, want nothing after the ship", x.log)
	}
}

// samePath reads an entry as bd reads it, from the directory that holds the
// store, whether the store is named absolute or relative to the working
// directory.
func TestAnEntryIsReadFromTheDirectoryThatHoldsTheStore(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "rig"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(root, "rig"))
	other := filepath.Join(root, "other")
	for _, c := range []struct {
		store, entry string
		want         bool
	}{
		{filepath.Join(root, "rig", ".beads"), "../other", true},
		{filepath.Join(root, "rig", ".beads"), other, true},
		{filepath.Join(root, "rig", ".beads"), "../elsewhere", false},
		{".beads", "../other", true},
		{"../rig/.beads", "../other", true},
		{".beads", other, true},
		{".beads", "other", false},
	} {
		if got, err := samePath(c.entry, other, c.store); err != nil || got != c.want {
			t.Errorf("samePath(%q, %q, %q) = %v, %v; want %v", c.entry, other, c.store, got, err, c.want)
		}
	}
}

// Find reads a relative entry against the store its ledger reads, the one gc
// routes the bead to when the call names no store, and never against the
// working directory. From a worktree under the rig, ../other names the rig's
// path only from the store's directory, and ../../other only from the
// worktree.
func TestFindReadsARelativeEntryFromTheLedgersStore(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	worktree := filepath.Join(root, "rig", "worktree")
	if err := os.MkdirAll(worktree, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(worktree)
	for _, c := range []struct {
		entry string
		holds bool
	}{
		{"../other", true},
		{"../../other", false},
	} {
		x := newWorld(t)
		x.store.Dir = filepath.Join(root, "rig", ".beads")
		x.w.City.(*rtfake.Runtime).RigList[1].Path = filepath.Join(root, "other")
		if _, err := x.store.SetConfig("external_projects.other", c.entry); err != nil {
			t.Fatal(err)
		}
		_, err := x.w.Find("tk-a", "ot-far")
		switch {
		case c.holds && err != nil:
			t.Errorf("Find with the entry %s: %v, want it read from %s", c.entry, err, x.store.Dir)
		case !c.holds && !Refused(err):
			t.Errorf("Find with the entry %s: %v, want a refusal of a path that is not the rig's", c.entry, err)
		}
	}
}
