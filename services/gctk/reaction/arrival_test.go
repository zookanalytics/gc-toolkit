package reaction

import (
	"errors"
	"slices"
	"strings"
	"testing"

	rtfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/recommendation"
	"github.com/zookanalytics/gc-toolkit/services/gctk/takeaway"
)

// holdSubject makes the subject a bead its filer held for placement, with each
// label given, hold:mayor when none is, and puts the reaction's run on it as
// the sling pours it on such a bead (arrive).
func holdSubject(w *world, labels ...string) {
	if len(labels) == 0 {
		labels = []string{"hold:mayor"}
	}
	w.subject(func(b *fake.Bead) { b.Labels = labels })
	arrive(w)
}

// arrive puts the reaction's run on the subject as its sling pours it on a
// bead held for placement: a live root of the formula whose vars, the JSON
// object Gas City writes on a graph.v2 root, carry arrival=held.
func arrive(w *world) {
	w.reaction(root, Formula, "tk-sub", "in_progress")
	r, _ := w.store.Row(root)
	r.Metadata["gc.graphv2_vars.v1"] = `{"arrival":"held","binding_prefix":"gc-toolkit."}`
	w.store.Put(r)
}

// stillHeld fails the test unless the subject still carries its hold, with no
// hold written over it and none lifted.
func stillHeld(w *world, what string) {
	w.t.Helper()
	s, _ := w.store.Row("tk-sub")
	if !slices.Contains(s.Labels, "hold:mayor") {
		w.t.Errorf("%s: the subject's labels are %v; want it still held", what, s.Labels)
	}
	w.hasnt("--add-label hold:mayor", what+": no hold is written over the filer's")
	w.hasnt("--remove-label", what+": the hold is not lifted")
}

// A subject that arrived held stays in the placement queue whatever the exit
// would route, since its placement is the po's and the operator's: an
// actionable exit routes a member, PR-finishing work and a failure's tracker
// nowhere, and a blocked exit arms no --then-route. The exit writes the
// headline, releases nothing and leaves the hold its filer wrote, with no
// intake note, since the hold is the filer's.
func TestAnArrivalStaysHeldForPlacement(t *testing.T) {
	for name, edit := range map[string]func(*fake.Bead){
		"a member":            nil,
		"PR-finishing work":   func(b *fake.Bead) { b.Edges = nil; b.Metadata = map[string]string{"anchor_bead": "tk-anchor"} },
		"a failure's tracker": func(b *fake.Bead) { b.Edges = nil; b.Metadata = map[string]string{"failure_key": "TestReconcile"} },
	} {
		w := newWorld(t)
		holdSubject(w)
		if edit != nil {
			w.subject(edit)
		}
		code, out, err := w.dispose("tk-sub", "--disposition", "actionable", "--reason", "states a done condition", "--takeaway", "ready to build once placed",
			"--route", "gc-toolkit/gc-toolkit.polecat", "--run", root)
		wantCode(t, code, 0, err, "(ARRIVAL) "+name)
		w.has("TAKEAWAY tk-sub ready to build once placed --by proactive --no-wait", "(ARRIVAL) "+name+": its headline, with no route")
		w.hasnt("--release", "(ARRIVAL) "+name+": nothing released")
		w.hasnt("--route", "(ARRIVAL) "+name+": no pool is offered it")
		w.hasnt("## Intake", "(ARRIVAL) "+name+": no intake note")
		stillHeld(w, "(ARRIVAL) "+name)
		w.saidHas("intake leaves tk-sub held for placement instead of gc-toolkit/gc-toolkit.polecat: it arrived held", "(ARRIVAL) "+name+": saying so")
		if out != "tk-sub disposed as actionable (held for placement)" {
			t.Errorf("(ARRIVAL) %s: the exit reported %q", name, out)
		}
	}

	w := newWorld(t)
	holdSubject(w, "learning", " Hold:Mayor")
	code, out, err := w.dispose("tk-sub", "--disposition", "blocked", "--reason", "waits on the migration", "--takeaway", "held: migration first",
		"--waiting-on", "tk-blk1", "--then-route", "gc-toolkit/gc-toolkit.polecat", "--run", root)
	wantCode(t, code, 0, err, "(ARRIVALBLK) a blocked arrival")
	w.has("TAKEAWAY tk-sub held: migration first --by proactive --waiting-on tk-blk1", "(ARRIVALBLK) its wait an edge")
	w.hasnt("--release", "(ARRIVALBLK) nothing released")
	w.hasnt("ARM ", "(ARRIVALBLK) no dispatch armed")
	w.hasnt("--add-label hold:mayor", "(ARRIVALBLK) no hold written")
	w.hasnt("--remove-label", "(ARRIVALBLK) its hold, in any spelling, not lifted")
	if out != "tk-sub disposed as blocked (tk-blk1; held for placement)" {
		t.Errorf("(ARRIVALBLK) the exit reported %q", out)
	}
	w = newWorld(t)
	holdSubject(w)
	code, _, err = w.dispose("tk-sub", "--disposition", "blocked", "--reason", "r", "--takeaway", "t", "--waiting-on", "tk-blk1", "--run", root)
	wantCode(t, code, 0, err, "(ARRIVALBLK) a blocked arrival with no --then-route")
	stillHeld(w, "(ARRIVALBLK) with no --then-route")
	w.hasnt("ARM ", "(ARRIVALBLK) with no --then-route, no dispatch armed")

	// An emergency its check does not confirm leaves the arrival held, with
	// intake's note saying what the check found, which nothing else records.
	w = newWorld(t)
	holdSubject(w)
	w.red()
	w.gh.Repos["zook/repo"].Checks["main"].Runs[1].Conclusion = "success"
	code, _, err = w.dispose("tk-sub", "--disposition", "actionable", "--reason", "r", "--takeaway", "t", "--route", "gc-toolkit/gc-toolkit.polecat",
		"--emergency", "test-macos", "--run", root)
	wantCode(t, code, 0, err, "(ARRIVALEMERGNO) an unconfirmed emergency on an arrival")
	w.has("## Intake (first reaction, 2026-11-16T12:00:00Z)\nLeft held for placement instead of reaching gc-toolkit/gc-toolkit.polecat: --emergency was not confirmed: test-macos is not failing",
		"(ARRIVALEMERGNO) the note says what the check found")
	w.before("TAKEAWAY", "## Intake", "(ARRIVALEMERGNO) after the headline")
	w.hasnt("--priority", "(ARRIVALEMERGNO) at its own priority")
	stillHeld(w, "(ARRIVALEMERGNO)")

	w = newWorld(t)
	holdSubject(w)
	w.red()
	w.gh.Repos["zook/repo"].Checks["main"].Runs[1].Conclusion = "success"
	w.store.BeforeUpdate = func(id string, args []string) error {
		if strings.Contains(strings.Join(args, " "), "## Intake") {
			return errors.New("the store refused it")
		}
		return nil
	}
	code, _, err = w.dispose("tk-sub", "--disposition", "actionable", "--reason", "r", "--takeaway", "t", "--route", "gc-toolkit/gc-toolkit.polecat",
		"--emergency", "test-macos", "--run", root)
	wantCode(t, code, 4, err, "(ARRIVALEMERGNO) a note the store refuses")
	errHas(t, err, "intake's note saying why the emergency was not confirmed did not", "(ARRIVALEMERGNO) naming the note")
}

// A queued bead that waits on another bead takes its first reaction while it
// waits, and the reaction keeps both: the wait stays an open edge and the hold
// stays the filer's, and no exit sends the bead's work anywhere. The actionable
// exit lands its headline and routes nothing, and the blocked exit, naming the
// wait the bead already has, arms nothing (WAITINGARRIVAL).
func TestAWaitingArrivalKeepsItsWait(t *testing.T) {
	waiting := func() *world {
		w := newWorld(t)
		holdSubject(w)
		w.subject(func(b *fake.Bead) { b.Edges = append(b.Edges, gcbd.Edge{Type: gcbd.EdgeBlocks, ID: "tk-blk1"}) })
		return w
	}
	stillWaits := func(w *world, what string) {
		t.Helper()
		s, _ := w.store.Row("tk-sub")
		blk, _ := w.store.Row("tk-blk1")
		if !slices.ContainsFunc(s.Edges, func(e gcbd.Edge) bool { return e.Type == gcbd.EdgeBlocks && e.ID == "tk-blk1" }) ||
			strings.EqualFold(blk.Status, "closed") {
			t.Errorf("%s: the subject's edges are %v and its blocker is %s; want it still waiting on tk-blk1", what, s.Edges, blk.Status)
		}
		stillHeld(w, what)
		w.hasnt("SLING", what+": nothing is slung at it")
		w.hasnt("ARM ", what+": no dispatch is armed")
		w.hasnt("--route", what+": no pool is offered it")
		w.hasnt("--release", what+": nothing is released")
	}

	w := waiting()
	code, out, err := w.dispose("tk-sub", "--disposition", "actionable", "--reason", "states a done condition",
		"--takeaway", "ready to build once tk-blk1 lands", "--route", "gc-toolkit/gc-toolkit.polecat", "--run", root)
	wantCode(t, code, 0, err, "(WAITINGARRIVAL) actionable")
	w.has("TAKEAWAY tk-sub ready to build once tk-blk1 lands --by proactive --no-wait", "(WAITINGARRIVAL) actionable: its headline lands")
	stillWaits(w, "(WAITINGARRIVAL) actionable")
	if out != "tk-sub disposed as actionable (held for placement)" {
		t.Errorf("(WAITINGARRIVAL) actionable: the exit reported %q", out)
	}

	w = waiting()
	code, out, err = w.dispose("tk-sub", "--disposition", "blocked", "--reason", "waits on tk-blk1", "--takeaway", "held: tk-blk1 first",
		"--waiting-on", "tk-blk1", "--then-route", "gc-toolkit/gc-toolkit.polecat", "--run", root)
	wantCode(t, code, 0, err, "(WAITINGARRIVAL) blocked")
	w.has("TAKEAWAY tk-sub held: tk-blk1 first --by proactive --waiting-on tk-blk1", "(WAITINGARRIVAL) blocked: its headline names the wait")
	stillWaits(w, "(WAITINGARRIVAL) blocked")
	if out != "tk-sub disposed as blocked (tk-blk1; held for placement)" {
		t.Errorf("(WAITINGARRIVAL) blocked: the exit reported %q", out)
	}
}

// An arrival's actionable exit makes its own send, a confirmed emergency's route
// or the refinery's assignee, and refuses it before its first write when the
// bead's work is on a blocker, as the takeaway refuses any other subject's send.
// The refusal names the blocked exit, which sends the bead once its blocker
// closes. A human gate leaves the send honest, and a blocker read that does not
// answer refuses too, with nothing written. The reaction's takeaway is the real
// one (BLOCKEDSEND, GATEDSEND, BLOCKEDSENDREAD).
func TestAnArrivalsSendOntoWorkOnABlockerIsRefused(t *testing.T) {
	sends := map[string][]string{
		"an emergency's route":    {"--route", "gc-toolkit/gc-toolkit.polecat", "--emergency", "test-macos"},
		"the refinery's hand-off": {"--assign", "gc-toolkit/gc-toolkit.refinery"},
	}
	remedy := map[string]string{
		"an emergency's route":    `--disposition blocked --waiting-on tk-blk1 --then-route gc-toolkit/gc-toolkit.polecat --emergency "test-macos"`,
		"the refinery's hand-off": "--disposition blocked --waiting-on tk-blk1 --then-assign gc-toolkit/gc-toolkit.refinery",
	}
	// blockedBy is an arrival on a red main that waits on blocker, with the
	// real takeaway.
	blockedBy := func(blocker fake.Bead) *world {
		w := newWorld(t)
		holdSubject(w)
		w.put(blocker)
		w.subject(func(b *fake.Bead) {
			b.Edges = append(b.Edges, gcbd.Edge{Type: gcbd.EdgeBlocks, ID: blocker.ID, Title: blocker.Title, Status: blocker.Status,
				IssueType: blocker.IssueType, AwaitType: blocker.AwaitType})
		})
		w.red()
		tk := &takeaway.Takeaways{Ledger: w.r.Ledger, City: struct {
			*rtfake.Runtime
			*rtfake.Roster
		}{w.rt, &rtfake.Roster{}}, Scripts: "/pack/scripts", Now: w.r.Now,
			Disarm: func(string, string) (string, error) { return "nothing armed", nil }}
		w.r.Takeaway = tk.Take
		w.reset()
		return w
	}
	exit := func(send []string) []string {
		return append([]string{"tk-sub", "--disposition", "actionable", "--reason", "r", "--takeaway", "t", "--run", root}, send...)
	}
	work := fake.Bead{ID: "tk-blk1", Title: "the blocker", Status: "open", IssueType: "task"}
	for name, send := range sends {
		w := blockedBy(work)
		code, _, err := w.dispose(exit(send)...)
		wantCode(t, code, 2, err, "(BLOCKEDSEND) "+name)
		errHas(t, err, "which is blocked by tk-blk1", "(BLOCKEDSEND) "+name+": naming the blocker")
		errHas(t, err, remedy[name], "(BLOCKEDSEND) "+name+": and the blocked exit")
		if ws := w.writes(); len(ws) != 0 {
			t.Errorf("(BLOCKEDSEND) %s: wrote %q; want nothing", name, ws)
		}
		if s, _ := w.store.Row("tk-sub"); s.Assignee != "" || !slices.Contains(s.Labels, "hold:mayor") {
			t.Errorf("(BLOCKEDSEND) %s: the subject reads assigned to %q under %v; want it unassigned and still held", name, s.Assignee, s.Labels)
		}

		w = blockedBy(fake.Bead{ID: "tk-hgate", Title: "a ruling", Status: "open", IssueType: "gate", AwaitType: "human"})
		code, _, err = w.dispose(exit(send)...)
		wantCode(t, code, 0, err, "(GATEDSEND) "+name+" onto a bead only a human gate holds")
		w.has("UPDATE tk-sub --remove-label hold:mayor", "(GATEDSEND) "+name+": the hold is lifted")
		if name == "an emergency's route" {
			w.has("SLING gc-toolkit/gc-toolkit.polecat tk-sub", "(GATEDSEND) the emergency is slung")
		} else if s, _ := w.store.Row("tk-sub"); s.Assignee != "gc-toolkit/gc-toolkit.refinery" {
			t.Errorf("(GATEDSEND) the subject reads assigned to %q; want the refinery", s.Assignee)
		}

		w = blockedBy(work)
		w.store.BlockedErr = errors.New("the store did not answer")
		code, _, err = w.dispose(exit(send)...)
		wantCode(t, code, 4, err, "(BLOCKEDSENDREAD) "+name)
		errHas(t, err, "whether its work is on a blocker", "(BLOCKEDSENDREAD) "+name+": naming the read")
		errHas(t, err, "nothing was written", "(BLOCKEDSENDREAD) "+name+": and that nothing was written")
		if ws := w.writes(); len(ws) != 0 {
			t.Errorf("(BLOCKEDSENDREAD) %s: wrote %q; want nothing", name, ws)
		}
	}
}

// A hold someone lifts while the reaction reads the bead stays lifted: the exit
// knows the bead arrived held from its run's root, not from the bead's labels
// at the exit, so it lands its headline and its own wait or question, writes no
// hold, and releases nothing.
func TestAHoldLiftedWhileTheReactionReadsStaysLifted(t *testing.T) {
	for name, exit := range map[string][]string{
		"actionable": {"--disposition", "actionable", "--route", "gc-toolkit/gc-toolkit.polecat"},
		"blocked":    {"--disposition", "blocked", "--waiting-on", "tk-blk1", "--then-route", "gc-toolkit/gc-toolkit.polecat"},
		"ruling":     {"--disposition", "ruling", "--question", question},
	} {
		w := newWorld(t)
		holdSubject(w)
		w.subject(func(b *fake.Bead) { b.Labels = nil })
		code, _, err := w.dispose(append([]string{"tk-sub", "--reason", "r", "--takeaway", "t", "--run", root}, exit...)...)
		wantCode(t, code, 0, err, "(LIFTED) "+name)
		w.has("TAKEAWAY tk-sub t --by proactive", "(LIFTED) "+name+": its headline lands")
		w.hasnt("--release", "(LIFTED) "+name+": nothing released")
		w.hasnt("--add-label hold:mayor", "(LIFTED) "+name+": no hold written back")
		w.hasnt("ARM ", "(LIFTED) "+name+": no dispatch armed")
		w.hasnt("SLING", "(LIFTED) "+name+": nothing slung")
		if s, _ := w.store.Row("tk-sub"); len(s.Labels) != 0 {
			t.Errorf("(LIFTED) %s: the subject carries %v; want the hold still lifted", name, s.Labels)
		}
	}

	// With no arrival on its run, the same subject is new work, which intake
	// holds for placement.
	w := newWorld(t)
	w.reaction(root, Formula, "tk-sub", "in_progress")
	w.subject(func(b *fake.Bead) { b.Edges = nil })
	code, _, err := w.dispose("tk-sub", "--disposition", "actionable", "--reason", "r", "--takeaway", "t", "--route", "gc-toolkit/gc-toolkit.polecat", "--run", root)
	wantCode(t, code, 0, err, "(LIFTED) a run that records no arrival")
	w.has("--add-label hold:mayor", "(LIFTED) a run that records no arrival: intake holds it")
}

// A confirmed emergency is the one arrival a pool takes: the actionable exit
// writes P0 and its headline, lifts the hold and slings the bead to the pool,
// and the blocked exit lifts the hold before it arms the dispatch, since the
// deferred-dispatch pass fires no arm on a held bead.
func TestAnArrivalsEmergencyLeavesTheQueue(t *testing.T) {
	w := newWorld(t)
	holdSubject(w)
	w.red()
	code, out, err := w.dispose("tk-sub", "--disposition", "actionable", "--reason", "test-macos fails on main", "--takeaway", "fix red main",
		"--route", "gc-toolkit/gc-toolkit.polecat", "--emergency", "test-macos", "--run", root)
	wantCode(t, code, 0, err, "(ARRIVALEMERG) a confirmed emergency on an arrival")
	w.has("--priority 0", "(ARRIVALEMERG) written P0")
	w.has("TAKEAWAY tk-sub fix red main --by proactive --no-wait", "(ARRIVALEMERG) its headline, with no release")
	w.before("--priority 0", "UPDATE tk-sub --remove-label hold:mayor", "(ARRIVALEMERG) P0 before the lift")
	w.before("TAKEAWAY", "UPDATE tk-sub --remove-label hold:mayor", "(ARRIVALEMERG) the headline before the lift")
	w.before("UPDATE tk-sub --remove-label hold:mayor", "SLING gc-toolkit/gc-toolkit.polecat tk-sub", "(ARRIVALEMERG) the lift before the sling")
	w.hasnt("--release", "(ARRIVALEMERG) nothing released")
	w.hasnt("--add-label hold:mayor", "(ARRIVALEMERG) no hold written")
	if out != "tk-sub disposed as actionable (gc-toolkit/gc-toolkit.polecat at P0)" {
		t.Errorf("(ARRIVALEMERG) the exit reported %q", out)
	}

	w = newWorld(t)
	holdSubject(w, "hold:mayor", "HOLD:MAYOR ")
	w.red()
	code, out, err = w.dispose("tk-sub", "--disposition", "blocked", "--reason", "r", "--takeaway", "t", "--waiting-on", "tk-blk1",
		"--then-route", "gc-toolkit/gc-toolkit.polecat", "--emergency", "test-macos", "--run", root)
	wantCode(t, code, 0, err, "(ARRIVALEMERGBLK) a blocked emergency on an arrival")
	w.has("UPDATE tk-sub --remove-label hold:mayor --remove-label HOLD:MAYOR ", "(ARRIVALEMERGBLK) every spelling lifted in one write")
	w.before("TAKEAWAY", "--remove-label", "(ARRIVALEMERGBLK) after the headline")
	w.before("--remove-label", "ARM tk-sub --target gc-toolkit/gc-toolkit.polecat", "(ARRIVALEMERGBLK) before the arm")
	if s, _ := w.store.Row("tk-sub"); len(s.Labels) != 0 {
		t.Errorf("(ARRIVALEMERGBLK) the subject still carries %v", s.Labels)
	}
	if out != "tk-sub disposed as blocked (tk-blk1; armed at P0)" {
		t.Errorf("(ARRIVALEMERGBLK) the exit reported %q", out)
	}
}

// A hand-off of a named agent's own work takes an arrival out of the queue, since
// Gas City serves a held bead to no hook and the deferred-dispatch pass fires no
// arm on one: after its headline the exit lifts the hold, then writes the
// refinery's assignee or slings the mechanik's route, or on the blocked exit
// arms the hand-off for when its wait lifts. A lift the store refuses stops the
// exit before the hand-off.
func TestAnArrivalsHandOffLiftsItsHold(t *testing.T) {
	w := newWorld(t)
	holdSubject(w)
	code, _, err := w.dispose("tk-sub", "--disposition", "actionable", "--reason", "a city.toml edit", "--takeaway", "city.toml edit for mechanik",
		"--assign", "gc-toolkit.mechanik", "--run", root)
	wantCode(t, code, 0, err, "(ARRIVALHANDOFF) an arrival handed to the mechanik")
	w.has("UPDATE tk-sub --remove-label hold:mayor", "(ARRIVALHANDOFF) the hold is lifted")
	w.before("TAKEAWAY", "--remove-label", "(ARRIVALHANDOFF) after the headline")
	w.hasnt("--release", "(ARRIVALHANDOFF) nothing released")
	w.before("--remove-label", "SLING gc-toolkit.mechanik tk-sub --no-formula", "(ARRIVALHANDOFF) before the hand-off")
	w.saidHas("lifted hold:mayor from tk-sub for the hand-off to gc-toolkit.mechanik", "(ARRIVALHANDOFF) saying so")

	w = newWorld(t)
	holdSubject(w)
	code, _, err = w.dispose("tk-sub", "--disposition", "blocked", "--reason", "r", "--takeaway", "t", "--waiting-on", "tk-blk1",
		"--then-assign", "gc-toolkit.mechanik", "--run", root)
	wantCode(t, code, 0, err, "(ARRIVALHANDOFF) a blocked arrival handed to the mechanik")
	w.before("--remove-label", "ARM tk-sub --target gc-toolkit.mechanik --hand-off", "(ARRIVALHANDOFF) blocked: lifted before the hand-off's arm")
	w.hasnt("SLING", "(ARRIVALHANDOFF) blocked: nothing routed while the hand-off is armed")
	w.saidHas("lifted hold:mayor from tk-sub for the hand-off to gc-toolkit.mechanik armed for when its wait lifts", "(ARRIVALHANDOFF) blocked: saying so")

	w = newWorld(t)
	holdSubject(w)
	code, _, err = w.dispose("tk-sub", "--disposition", "actionable", "--reason", "r", "--takeaway", "t", "--assign", "gc-toolkit/gc-toolkit.refinery", "--run", root)
	wantCode(t, code, 0, err, "(ARRIVALHANDOFF) an arrival handed to the refinery")
	w.hasnt("--release", "(ARRIVALHANDOFF) refinery: nothing released")
	w.before("TAKEAWAY", "UPDATE tk-sub --remove-label hold:mayor", "(ARRIVALHANDOFF) refinery: the lift after the headline")
	w.before("UPDATE tk-sub --remove-label hold:mayor", "UPDATE tk-sub --if-status=open --if-assignee= --assignee=gc-toolkit/gc-toolkit.refinery", "(ARRIVALHANDOFF) refinery: the guarded assignee after the lift")

	w = newWorld(t)
	holdSubject(w)
	w.store.BeforeUpdate = func(id string, args []string) error {
		if slices.Contains(args, "--remove-label") {
			return errors.New("the store refused it")
		}
		return nil
	}
	code, _, err = w.dispose("tk-sub", "--disposition", "actionable", "--reason", "r", "--takeaway", "t", "--assign", "gc-toolkit.mechanik", "--run", root)
	wantCode(t, code, 4, err, "(ARRIVALLIFT) a lift the store refuses")
	errHas(t, err, "hold:mayor was not lifted for the hand-off to gc-toolkit.mechanik (", "(ARRIVALLIFT) naming the lift")
	errHas(t, err, "a re-run resumes rather than refusing", "(ARRIVALLIFT) and the re-run")
	w.hasnt("SLING ", "(ARRIVALLIFT) no hand-off")

	// The re-offered worker of the same run meets a held subject that carries
	// the run's headline and its card, which its check passes, and the re-run
	// finishes the exit.
	w.subject(func(b *fake.Bead) { b.Notes = "# First reaction · run " + root + " · a city.toml edit" })
	w.store.BeforeUpdate = nil
	if code, said := w.check("tk-sub", root); code != 0 {
		t.Fatalf("(ARRIVALREOFFER) the re-offered check exits %d saying %q", code, said)
	}
	w.reset()
	code, _, err = w.dispose("tk-sub", "--disposition", "actionable", "--reason", "r", "--takeaway", "t", "--assign", "gc-toolkit.mechanik", "--run", root)
	wantCode(t, code, 0, err, "(ARRIVALREOFFER) the re-run")
	w.before("--remove-label", "SLING gc-toolkit.mechanik tk-sub --no-formula", "(ARRIVALREOFFER) the re-run lifts the hold, then hands it over")
}

// A hand-off that landed on an arrival stands when the agent's wake-up does not
// go out, and the exit's error names the nudge to send rather than a re-run,
// since a re-run finds the hand-off and lands its headline alone: a nudge that
// did not reach the agent, and a readiness read that does not answer.
func TestAnArrivalsMissedWakeUpNamesTheNudge(t *testing.T) {
	w := newWorld(t)
	holdSubject(w)
	w.nudgeFails = true
	args := []string{"tk-sub", "--disposition", "actionable", "--reason", "r", "--takeaway", "t", "--assign", "gc-toolkit/gc-toolkit.refinery", "--run", root}
	code, _, err := w.dispose(args...)
	wantCode(t, code, 4, err, "(ARRIVALWAKE) a nudge that did not reach the refinery")
	errHas(t, err, `The headline and the assignee stand. Once the cause clears, nudge the agent: gc session nudge gc-toolkit/gc-toolkit.refinery "tk-sub is assigned to you and ready"`, "(ARRIVALWAKE) naming the nudge to send")
	if err != nil && strings.Contains(err.Error(), "re-run") {
		t.Errorf("(ARRIVALWAKE) the error %q names a re-run, which finds the hand-off and sends no nudge", err)
	}
	w.has("--assignee=gc-toolkit/gc-toolkit.refinery", "(ARRIVALWAKE) the assignment lands")

	// The re-run finds the hand-off, lands the headline alone and sends no
	// nudge, which is why the error names the nudge instead.
	w.nudgeFails = false
	w.reset()
	code, _, err = w.dispose(args...)
	wantCode(t, code, 0, err, "(ARRIVALWAKE) a re-run once the hand-off landed")
	w.saidHas("its headline landed alone", "(ARRIVALWAKE) the re-run lands the headline alone")
	w.hasnt("NUDGE", "(ARRIVALWAKE) the re-run sends no nudge")

	w = newWorld(t)
	holdSubject(w)
	w.store.ReadyErr = errors.New("gc bd ready exited 1: fake refusal")
	code, _, err = w.dispose("tk-sub", "--disposition", "actionable", "--reason", "r", "--takeaway", "t", "--assign", "gc-toolkit.mechanik", "--run", root)
	wantCode(t, code, 4, err, "(ARRIVALWAKE) a readiness read that does not answer")
	errHas(t, err, `The headline and the route stand. Once the store answers, nudge the agent if gc bd ready --limit 0 lists tk-sub: gc session nudge gc-toolkit.mechanik "tk-sub is routed to you and ready"`, "(ARRIVALWAKE) naming the read and the nudge")
	if err != nil && strings.Contains(err.Error(), "re-run") {
		t.Errorf("(ARRIVALWAKE) the error %q names a re-run, which finds the hand-off and sends no nudge", err)
	}
	w.has("SLING gc-toolkit.mechanik tk-sub --no-formula", "(ARRIVALWAKE) the route lands")
	w.hasnt("NUDGE", "(ARRIVALWAKE) with no nudge")
}

// The close exit hands an arrival to its validating closer, its next actor, so
// it lifts the hold before the closer is sent: before the sling of a closer
// that runs now, and after the holds and before the arm of one that waits,
// since the deferred-dispatch pass fires no arm on a held bead.
func TestAnArrivalsCloseLiftsItsHold(t *testing.T) {
	w := newWorld(t)
	holdSubject(w)
	code, _, err := w.dispose("tk-sub", "--disposition", "close", "--reason", "already fixed", "--takeaway", "close: fixed in #123", "--run", root)
	wantCode(t, code, 0, err, "(ARRIVALCLOSE) an arrival's close")
	w.before("TAKEAWAY", "--remove-label hold:mayor", "(ARRIVALCLOSE) after the headline")
	w.before("--remove-label hold:mayor", "SLING gc-toolkit/gc-toolkit.polecat tk-sub --on mol-validate-close", "(ARRIVALCLOSE) before the closer")

	w = newWorld(t)
	holdSubject(w)
	code, _, err = w.dispose("tk-sub", "--disposition", "close", "--reason", "its code retires", "--takeaway", "close once tk-blk1 lands",
		"--waiting-on", "tk-blk1", "--run", root)
	wantCode(t, code, 0, err, "(ARRIVALCLOSEWAIT) an arrival's close that waits")
	w.before("DEP-ADD", "--remove-label hold:mayor", "(ARRIVALCLOSEWAIT) after the hold on the bead it waits for")
	w.before("--remove-label hold:mayor", "ARM tk-sub --target gc-toolkit/gc-toolkit.polecat --on mol-validate-close", "(ARRIVALCLOSEWAIT) before the arm")

	w = newWorld(t)
	code, _, err = w.dispose("tk-sub", "--disposition", "close", "--reason", "r", "--takeaway", "t", "--run", root)
	wantCode(t, code, 0, err, "(CLOSE) a close of a bead that did not arrive held")
	w.hasnt("--remove-label", "(CLOSE) lifts nothing")
}

// A live run beside the reaction's own whose steps carry the first reaction's
// mark is no dispatch, whatever its formula, so the exit goes on as on an
// arrival nothing sent on, which stays held for placement.
func TestAnExitPassesOverAFirstReactionsRunOfAnyFormula(t *testing.T) {
	w := newWorld(t)
	holdSubject(w)
	w.reaction("tk-other-react", "mol-triage-from-another-pack", "tk-sub", "in_progress")
	code, _, err := w.dispose("tk-sub", "--disposition", "actionable", "--reason", "states a done condition", "--takeaway", "ready to build",
		"--route", "gc-toolkit/gc-toolkit.polecat", "--run", root)
	wantCode(t, code, 0, err, "(SENT-ON-MARK)")
	w.saidHas("intake leaves tk-sub held for placement instead of gc-toolkit/gc-toolkit.polecat: it arrived held", "(SENT-ON-MARK) the exit goes on as on an arrival nothing sent on")
	for _, l := range w.said {
		if strings.Contains(l, "was sent on while this reaction read it") {
			t.Errorf("(SENT-ON-MARK) the exit read a first reaction's run as a dispatch: %q", l)
		}
	}
}

// The exiting reaction's own run sent nothing on, whatever its steps carry,
// so the exit of a run poured before its formula gave the first reaction's
// mark goes on as on an arrival nothing sent on.
func TestAnExitPassesOverItsOwnRunWithNoMark(t *testing.T) {
	w := newWorld(t)
	w.subject(func(b *fake.Bead) { b.Labels = []string{"hold:mayor"} })
	w.run(root, Formula, "tk-sub", "in_progress")
	r, _ := w.store.Row(root)
	r.Metadata["gc.graphv2_vars.v1"] = `{"arrival":"held","binding_prefix":"gc-toolkit."}`
	w.store.Put(r)
	code, _, err := w.dispose("tk-sub", "--disposition", "actionable", "--reason", "states a done condition", "--takeaway", "ready to build",
		"--route", "gc-toolkit/gc-toolkit.polecat", "--run", root)
	wantCode(t, code, 0, err, "(OWN-NO-MARK)")
	w.saidHas("intake leaves tk-sub held for placement instead of gc-toolkit/gc-toolkit.polecat: it arrived held", "(OWN-NO-MARK) the exit goes on as on an arrival nothing sent on")
	for _, l := range w.said {
		if strings.Contains(l, "was sent on while this reaction read it") {
			t.Errorf("(OWN-NO-MARK) the exit read its own run as a dispatch: %q", l)
		}
	}
}

// A subject a placement or an Accept sent on while its first reaction ran
// carries a dispatch the check took it without: a live run that is no first
// reaction, a route, an arm or an assignee. The exit then lands the headline
// alone, since a release would end that run, remove that arm and park the
// bead, and it writes no hold, route or arm of its own. The reaction's own run
// is no such dispatch. A run is a first reaction by its steps' mark, so a run
// of the reaction's formula poured without it is one.
func TestAnExitLeavesADispatchMadeWhileItRan(t *testing.T) {
	arm := map[string]string{"gc.dispatch_when_ready": "gc-toolkit/gc-toolkit.polecat", "gc.dispatch_when_ready_args": "[]",
		"gc.dispatch_when_ready_armed_by": "gc-toolkit/gc-toolkit.mechanik", "gc.dispatch_when_ready_armed_at": "2026-10-01T00:00:00Z"}
	for name, c := range map[string]struct {
		sendOn func(*world)
		sent   string
	}{
		"a placement's build": {func(w *world) {
			w.subject(func(b *fake.Bead) {
				b.Labels = nil
				b.Metadata = map[string]string{"gc.routed_to": "gc-toolkit/gc-toolkit.polecat"}
			})
			w.run("tk-build", "mol-polecat-work", "tk-sub", "in_progress")
		}, "gc.routed_to=gc-toolkit/gc-toolkit.polecat, live run tk-build"},
		"a placement's arm": {func(w *world) {
			w.subject(func(b *fake.Bead) { b.Labels = nil; b.Metadata = arm })
		}, "an arm to gc-toolkit/gc-toolkit.polecat"},
		"an Accept's build, hold kept": {func(w *world) {
			w.run("tk-accepted", "mol-x", "tk-sub", "in_progress")
		}, "live run tk-accepted"},
		"an assignee": {func(w *world) {
			w.subject(func(b *fake.Bead) { b.Assignee = "gc-toolkit.mechanik" })
		}, "assigned to gc-toolkit.mechanik"},
		"a run of the reaction's formula with no mark": {func(w *world) {
			w.run("tk-unmarked", Formula, "tk-sub", "in_progress")
		}, "live run tk-unmarked"},
	} {
		w := newWorld(t)
		holdSubject(w)
		c.sendOn(w)
		code, _, err := w.dispose("tk-sub", "--disposition", "actionable", "--reason", "states a done condition", "--takeaway", "ready to build",
			"--route", "gc-toolkit/gc-toolkit.polecat", "--run", root)
		wantCode(t, code, 0, err, "(SENT-ON) "+name)
		w.has("TAKEAWAY tk-sub ready to build --by proactive", "(SENT-ON) "+name+": the headline lands")
		w.hasnt("--release", "(SENT-ON) "+name+": nothing is released")
		w.hasnt("ARM ", "(SENT-ON) "+name+": nothing is armed")
		w.hasnt("--add-label hold:mayor", "(SENT-ON) "+name+": no hold is written")
		w.hasnt("SLING", "(SENT-ON) "+name+": nothing is routed")
		w.saidHas("tk-sub was sent on while this reaction read it ("+c.sent+"): its headline landed alone", "(SENT-ON) "+name+": saying what sent it")
	}
}

// An exit that stopped after its headline releases the acceptance lock, so
// another writer can send its subject on before the exit is run again, such as
// by arming it behind a wait. The re-run then lands the headline alone.
func TestAReRunLeavesADispatchMadeAfterItsHeadline(t *testing.T) {
	for name, c := range map[string]struct {
		sendOn func(*fake.Bead)
		sent   string
	}{
		"a placement's arm": {func(b *fake.Bead) {
			b.Labels = nil
			b.Metadata["gc.dispatch_when_ready"] = "gc-toolkit/gc-toolkit.polecat"
			b.Metadata["gc.dispatch_when_ready_args"] = "[]"
			b.Metadata["gc.dispatch_when_ready_armed_by"] = "gc-toolkit/gc-toolkit.po"
			b.Metadata["gc.dispatch_when_ready_armed_at"] = "2026-11-16T11:00:00Z"
		}, "an arm to gc-toolkit/gc-toolkit.polecat"},
		"a route to a pool": {func(b *fake.Bead) { b.Labels = nil; b.Metadata["gc.routed_to"] = "gc-toolkit/gc-toolkit.polecat" },
			"gc.routed_to=gc-toolkit/gc-toolkit.polecat"},
		"another agent's assignee": {func(b *fake.Bead) { b.Labels = nil; b.Assignee = "gc-toolkit/gc-toolkit.refinery" },
			"assigned to gc-toolkit/gc-toolkit.refinery"},
	} {
		w := newWorld(t)
		holdSubject(w)
		w.store.BeforeUpdate = func(id string, args []string) error {
			if slices.Contains(args, "--remove-label") {
				return errors.New("the store refused it")
			}
			return nil
		}
		args := []string{"tk-sub", "--disposition", "actionable", "--reason", "a city.toml edit", "--takeaway", "city.toml edit for mechanik",
			"--assign", "gc-toolkit.mechanik", "--run", root}
		code, _, err := w.dispose(args...)
		wantCode(t, code, 4, err, "(RERUN) "+name+": a lift the store refuses")
		// The world's takeaway logs the headline the real one writes.
		w.subject(func(b *fake.Bead) {
			b.Metadata = map[string]string{"gc.takeaway_at": "2026-11-16T12:00:00Z"}
		})
		w.store.BeforeUpdate = nil
		w.subject(c.sendOn)
		w.reset()
		code, _, err = w.dispose(args...)
		wantCode(t, code, 0, err, "(RERUN) "+name)
		w.has("TAKEAWAY tk-sub city.toml edit for mechanik --by proactive", "(RERUN) "+name+": the headline lands")
		w.hasnt("--release", "(RERUN) "+name+": nothing is released")
		w.hasnt("SLING", "(RERUN) "+name+": no hand-off")
		w.saidHas("tk-sub was sent on while this reaction read it ("+c.sent+"): its headline landed alone", "(RERUN) "+name+": saying what sent it")
	}
}

// An exit holds the subject's acceptance lock, which a placement and an
// Accept hold too, and refuses with nothing read or written while one of them
// holds it.
func TestAnExitWaitsForTheAcceptanceLock(t *testing.T) {
	w := newWorld(t)
	holdSubject(w)
	unlock, holder, err := recommendation.LockBead(w.rt, "tk-sub")
	if err != nil || unlock == nil {
		t.Fatalf("LockBead = %v, %q; want the lock", err, holder)
	}
	before := len(w.writes())
	code, _, err := w.dispose("tk-sub", "--disposition", "actionable", "--reason", "states a done condition", "--takeaway", "ready to build",
		"--route", "gc-toolkit/gc-toolkit.polecat", "--run", root)
	if code == 0 || err == nil || !strings.Contains(err.Error(), "holds its acceptance lock") || !strings.Contains(err.Error(), "wrote nothing") {
		t.Fatalf("an exit while the lock is held: code %d, %v; want it refused, naming the lock", code, err)
	}
	if got := w.writes()[before:]; len(got) != 0 {
		t.Errorf("an exit refused for the lock read or wrote %v", got)
	}
	unlock()
	code, _, err = w.dispose("tk-sub", "--disposition", "actionable", "--reason", "states a done condition", "--takeaway", "ready to build",
		"--route", "gc-toolkit/gc-toolkit.polecat", "--run", root)
	wantCode(t, code, 0, err, "(LOCK) once the lock is free")
}
