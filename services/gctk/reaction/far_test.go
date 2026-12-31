package reaction

import (
	"errors"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
)

// A close whose job ends once a bead in another rig's store lands waits on a
// human gate in the subject's own store, filed before the brief so the brief
// names it, and the validating closer is armed against the gate, as gctk bead
// wait --then close arms it. No edge goes into the other store, and nothing is
// slung now (CLOSEFAR).
func TestACloseOnABeadInAnotherStoreWaitsOnAHumanGate(t *testing.T) {
	w := newWorld(t)
	code, out, err := w.dispose("tk-sub", "--disposition", "close", "--reason", "the far fix retires this code", "--takeaway", "t", "--waiting-on", "ra-far", "--run", root)
	wantCode(t, code, 0, err, "(CLOSEFAR) a close waiting on a bead in another store")
	w.has("GATE --subject tk-sub --key waits-for-ra-far --message Clear once ra-far closes in other, so tk-sub is checked and closed", "(CLOSEFAR) the gate")
	w.has(`"far work", which rig other's store holds`, "(CLOSEFAR) the gate names the far bead")
	w.has("## Close brief (first reaction, held on tk-gate1, ", "(CLOSEFAR) a brief held on the gate")
	w.has("tk-gate1 asks a person to clear it once ra-far closes in other's store.\nthe far fix retires this code", "(CLOSEFAR) a brief naming what the gate waits for")
	w.before("GATE ", "UPDATE tk-sub", "(CLOSEFAR) the gate before the brief")
	if a := w.lines("ARM "); len(a) != 1 || a[0] != "ARM tk-sub --target gc-toolkit/gc-toolkit.polecat --on mol-validate-close" {
		t.Errorf("(CLOSEFAR) the arms were %q", a)
	}
	w.hasnt("DEP-ADD tk-sub ra-far", "(CLOSEFAR) no edge into the other store")
	w.hasnt("SLING", "(CLOSEFAR) nothing slung now")
	if out != "tk-sub disposed as close (gc-toolkit/gc-toolkit.polecat once ra-far closes)" {
		t.Errorf("(CLOSEFAR) the exit reported %q", out)
	}
}

// A bead in another store that has closed already, with no gate standing for
// it, holds nothing, so the close takes no wait on it and slings the closer now
// (CLOSEFARLANDED).
func TestACloseOnABeadInAnotherStoreThatClosedSlingsTheCloserNow(t *testing.T) {
	w := newWorld(t)
	w.other.Put(fake.Bead{ID: "ra-far", Title: "far work", Status: "closed", IssueType: "task"})
	code, _, err := w.dispose("tk-sub", "--disposition", "close", "--reason", "r", "--takeaway", "t", "--waiting-on", "ra-far", "--run", root)
	wantCode(t, code, 0, err, "(CLOSEFARLANDED) a close on a far bead that closed")
	w.hasnt("GATE ", "(CLOSEFARLANDED) no gate")
	w.hasnt("ARM ", "(CLOSEFARLANDED) no closer armed")
	w.has("SLING gc-toolkit/gc-toolkit.polecat tk-sub --on mol-validate-close", "(CLOSEFARLANDED) the closer slung now")
	if !slicesContainsText(w.said, "ra-far in rig other is closed already, so tk-sub takes no wait on it") {
		t.Errorf("(CLOSEFARLANDED) the landed wait is unsaid: %q", w.said)
	}
}

// A close run again after its far bead closed finds the gate the first run
// filed, which still holds the subject, and arms the closer against it with no
// second gate (CLOSEFARAGAIN).
func TestACloseOnABeadInAnotherStoreRunAgainFindsItsGate(t *testing.T) {
	w := newWorld(t)
	args := []string{"tk-sub", "--disposition", "close", "--reason", "r", "--takeaway", "t", "--waiting-on", "ra-far", "--run", root}
	w.armErr = errors.New("the arm did not land")
	if code, _, err := w.dispose(args...); code != 4 {
		t.Fatalf("(CLOSEFARAGAIN) the first run exits %d (%v), want its arm's failure", code, err)
	}
	w.other.Put(fake.Bead{ID: "ra-far", Title: "far work", Status: "closed", IssueType: "task"})
	w.armErr = nil
	code, _, err := w.dispose(args...)
	wantCode(t, code, 0, err, "(CLOSEFARAGAIN) the run again")
	if n := len(w.lines("GATE ")); n != 1 {
		t.Errorf("(CLOSEFARAGAIN) %d gates filed, want the first run's alone", n)
	}
	if n := len(w.lines("ARM ")); n != 2 {
		t.Errorf("(CLOSEFARAGAIN) %d arms, want one per run", n)
	}
	w.hasnt("SLING", "(CLOSEFARAGAIN) nothing slung, since the gate still holds tk-sub")
}

// A gate that does not land writes nothing to the subject: no brief, no
// headline and no closer (CLOSEFARFAIL).
func TestACloseWhoseGateDoesNotLandWritesNothingToTheSubject(t *testing.T) {
	w := newWorld(t)
	w.gateFails = true
	code, _, err := w.dispose("tk-sub", "--disposition", "close", "--reason", "r", "--takeaway", "t", "--waiting-on", "ra-far", "--run", root)
	wantCode(t, code, 4, err, "(CLOSEFARFAIL) a gate that did not land")
	errHas(t, err, "no close brief was written and no closer dispatched", "(CLOSEFARFAIL) saying so")
	w.hasnt("UPDATE tk-sub", "(CLOSEFARFAIL) no brief")
	w.hasnt("TAKEAWAY ", "(CLOSEFARFAIL) no headline")
	w.hasnt("ARM ", "(CLOSEFARFAIL) no closer")
}

// A blocked exit's wait on a bead in another store goes to the takeaway, whose
// writer holds it by a human gate after the headline, and its dispatch is
// armed for when that gate clears (BLKFAR).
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

func slicesContainsText(lines []string, text string) bool {
	for _, l := range lines {
		if strings.Contains(l, text) {
			return true
		}
	}
	return false
}
