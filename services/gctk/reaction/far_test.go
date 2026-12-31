package reaction

import (
	"errors"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
)

// A close whose job ends once a bead in another rig's store lands waits on it
// by bd's cross-repository dependency, written before the brief, and the brief
// is held on that bead. The validating closer is armed for when it closes, as
// gctk bead wait --then close arms it. No gate is filed and nothing is slung
// now (CLOSEFAR).
func TestACloseOnABeadInAnotherStoreWaitsByTheDependency(t *testing.T) {
	w := newWorld(t)
	code, out, err := w.dispose("tk-sub", "--disposition", "close", "--reason", "the far fix retires this code", "--takeaway", "t", "--waiting-on", "ra-far", "--run", root)
	wantCode(t, code, 0, err, "(CLOSEFAR) a close waiting on a bead in another store")
	w.has("DEP-ADD tk-sub external:other:ra-far --type blocks", "(CLOSEFAR) the dependency")
	w.has("OTHER SHIP ra-far ra-far", "(CLOSEFAR) the provides label on the far bead")
	w.has("## Close brief (first reaction, held on ra-far, ", "(CLOSEFAR) a brief held on the far bead")
	w.before("DEP-ADD tk-sub external:other:ra-far", "UPDATE tk-sub --append-notes", "(CLOSEFAR) the dependency before the brief")
	if a := w.lines("ARM "); len(a) != 1 || a[0] != "ARM tk-sub --target gc-toolkit/gc-toolkit.polecat --on mol-validate-close" {
		t.Errorf("(CLOSEFAR) the arms were %q", a)
	}
	w.hasnt("GATE ", "(CLOSEFAR) no gate")
	w.hasnt("SLING", "(CLOSEFAR) nothing slung now")
	if out != "tk-sub disposed as close (gc-toolkit/gc-toolkit.polecat once ra-far closes)" {
		t.Errorf("(CLOSEFAR) the exit reported %q", out)
	}
}

// A bead in another store that has closed already holds nothing, so the close
// takes no wait on it and slings the closer now (CLOSEFARLANDED).
func TestACloseOnABeadInAnotherStoreThatClosedSlingsTheCloserNow(t *testing.T) {
	w := newWorld(t)
	w.other.Put(fake.Bead{ID: "ra-far", Title: "far work", Status: "closed", IssueType: "task"})
	code, _, err := w.dispose("tk-sub", "--disposition", "close", "--reason", "r", "--takeaway", "t", "--waiting-on", "ra-far", "--run", root)
	wantCode(t, code, 0, err, "(CLOSEFARLANDED) a close on a far bead that closed")
	w.hasnt("DEP-ADD", "(CLOSEFARLANDED) no dependency")
	w.hasnt("ARM ", "(CLOSEFARLANDED) no closer armed")
	w.has("SLING gc-toolkit/gc-toolkit.polecat tk-sub --on mol-validate-close", "(CLOSEFARLANDED) the closer slung now")
	if !slicesContainsText(w.said, "ra-far in rig other is closed already, so tk-sub takes no wait on it") {
		t.Errorf("(CLOSEFARLANDED) the landed wait is unsaid: %q", w.said)
	}
}

// A close run again after its arm did not land writes no second dependency and
// arms the closer (CLOSEFARAGAIN).
func TestACloseOnABeadInAnotherStoreRunAgainWritesTheDependencyOnce(t *testing.T) {
	w := newWorld(t)
	args := []string{"tk-sub", "--disposition", "close", "--reason", "r", "--takeaway", "t", "--waiting-on", "ra-far", "--run", root}
	w.armErr = errors.New("the arm did not land")
	if code, _, err := w.dispose(args...); code != 4 {
		t.Fatalf("(CLOSEFARAGAIN) the first run exits %d (%v), want its arm's failure", code, err)
	}
	w.armErr = nil
	code, _, err := w.dispose(args...)
	wantCode(t, code, 0, err, "(CLOSEFARAGAIN) the run again")
	if n := len(w.lines("DEP-ADD tk-sub external:other:ra-far")); n != 1 {
		t.Errorf("(CLOSEFARAGAIN) %d dependency writes, want the first run's alone", n)
	}
	if n := len(w.lines("ARM ")); n != 2 {
		t.Errorf("(CLOSEFARAGAIN) %d arms, want one per run", n)
	}
	w.hasnt("SLING", "(CLOSEFARAGAIN) nothing slung, since the dependency still holds tk-sub")
}

// A dependency that does not land writes nothing to the subject: no brief, no
// headline and no closer (CLOSEFARFAIL).
func TestACloseWhoseDependencyDoesNotLandWritesNothingToTheSubject(t *testing.T) {
	w := newWorld(t)
	w.other.ShipErr = errors.New("bd ship refused")
	code, _, err := w.dispose("tk-sub", "--disposition", "close", "--reason", "r", "--takeaway", "t", "--waiting-on", "ra-far", "--run", root)
	wantCode(t, code, 4, err, "(CLOSEFARFAIL) a dependency that did not land")
	errHas(t, err, "No close brief was written and no closer dispatched", "(CLOSEFARFAIL) saying so")
	w.hasnt("UPDATE tk-sub", "(CLOSEFARFAIL) no brief")
	w.hasnt("DEP-ADD", "(CLOSEFARFAIL) no dependency")
	w.hasnt("TAKEAWAY ", "(CLOSEFARFAIL) no headline")
	w.hasnt("ARM ", "(CLOSEFARFAIL) no closer")
}

// A blocked exit's wait on a bead in another store goes to the takeaway, whose
// writer holds it by bd's cross-repository dependency after the headline, and
// its dispatch is armed for when that bead closes (BLKFAR).
func TestABlockedExitOnABeadInAnotherStoreWaitsThroughTheTakeaway(t *testing.T) {
	w := newWorld(t)
	code, out, err := w.dispose("tk-sub", "--disposition", "blocked", "--reason", "r", "--takeaway", "t", "--waiting-on", "ra-far", "--waiting-on", "tk-blk1",
		"--then-route", "gc-toolkit/gc-toolkit.polecat", "--run", root)
	wantCode(t, code, 0, err, "(BLKFAR) a blocked exit waiting on a bead in another store")
	w.has("TAKEAWAY tk-sub t --by proactive --release --waiting-on tk-blk1 --waiting-on ra-far", "(BLKFAR) the takeaway names both waits")
	w.has("ARM tk-sub --target gc-toolkit/gc-toolkit.polecat", "(BLKFAR) the dispatch armed")
	if out != "tk-sub disposed as blocked (tk-blk1,ra-far)" {
		t.Errorf("(BLKFAR) the exit reported %q", out)
	}
}

// An arrival's actionable exit refuses its send onto a bead whose work is on a
// bead in another rig's store, which bd's cross-repository dependency holds,
// as it refuses a send onto a blocker in the subject's own store, with nothing
// written. The refusal names the blocked exit by the bead --waiting-on takes,
// and that exit lands (BLOCKEDSENDFAR).
func TestAnArrivalsSendOntoWorkInAnotherStoreIsRefused(t *testing.T) {
	blocked := map[string][]string{
		"an emergency's route":    {"--then-route", "gc-toolkit/gc-toolkit.polecat", "--emergency", "test-macos"},
		"the refinery's hand-off": {"--then-assign", "gc-toolkit/gc-toolkit.refinery"},
	}
	for name, send := range map[string][]string{
		"an emergency's route":    {"--route", "gc-toolkit/gc-toolkit.polecat", "--emergency", "test-macos"},
		"the refinery's hand-off": {"--assign", "gc-toolkit/gc-toolkit.refinery"},
	} {
		w := newWorld(t)
		holdSubject(w)
		w.red()
		far, err := w.r.Waits.Find("tk-sub", "ra-far")
		if err == nil {
			_, err = w.r.Waits.Hold("tk-sub", far)
		}
		if err != nil {
			t.Fatalf("(BLOCKEDSENDFAR) %s: the wait on ra-far did not land: %v", name, err)
		}
		w.reset()
		code, _, err := w.dispose(append([]string{"tk-sub", "--disposition", "actionable", "--reason", "r", "--takeaway", "t", "--run", root}, send...)...)
		wantCode(t, code, 2, err, "(BLOCKEDSENDFAR) "+name)
		errHas(t, err, "which is blocked by external:other:ra-far", "(BLOCKEDSENDFAR) "+name+": naming the dependency")
		errHas(t, err, "--disposition blocked --waiting-on ra-far "+blocked[name][0], "(BLOCKEDSENDFAR) "+name+": and the blocked exit, by the bead it waits on")
		if ws := w.writes(); len(ws) != 0 {
			t.Errorf("(BLOCKEDSENDFAR) %s: wrote %q; want nothing", name, ws)
		}
		code, _, err = w.dispose(append([]string{"tk-sub", "--disposition", "blocked", "--reason", "r", "--takeaway", "t", "--waiting-on", "ra-far", "--run", root}, blocked[name]...)...)
		wantCode(t, code, 0, err, "(BLOCKEDSENDFAR) "+name+": the blocked exit the refusal names")
	}
}

func slicesContainsText(lines []string, text string) bool {
	for _, l := range lines {
		if strings.Contains(l, text) {
			return true
		}
	}
	return false
}
