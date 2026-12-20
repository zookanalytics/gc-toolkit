package arm_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	rtfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
)

const (
	mechanik = "gc-toolkit.mechanik"
	refinery = "rig/rig.refinery"
)

// handOffBead is meta for a bead armed to be handed to agent.
func handOffBead(agent string, extra map[string]string) map[string]string {
	m := armedBead("", extra)
	m["gc.dispatch_when_ready"] = agent
	m["gc.dispatch_when_ready_args"] = `["--no-formula"]`
	return m
}

// A hand-off's arm is one write that names the agent and pours nothing, and the
// same hand-off again writes nothing. A pour on a bead armed for a hand-off, or
// a hand-off on one armed for a pour, is refused as a course already set.
func TestArmAHandOff(t *testing.T) {
	w := newWorld(t)
	w.put(fake.Bead{ID: "b"})
	said, err := w.arms.Arm(arm.Request{ID: "b", Target: mechanik, HandOff: true, Reason: "waits for the base"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(said, "armed b to be handed to "+mechanik) {
		t.Errorf("arm said %q", said)
	}
	if len(w.store.Writes()) != 1 {
		t.Fatalf("%d writes, want one", len(w.store.Writes()))
	}
	if args, _ := w.meta("b", "gc.dispatch_when_ready_args"); args != `["--no-formula"]` {
		t.Errorf("args = %q, want the hand-off's", args)
	}
	if n := w.notes("b"); !strings.HasPrefix(n, "deferred-dispatch: hand-off armed by the-test at 2026-11-13T12:00:00.000000000Z, to "+mechanik+": waits for the base.") {
		t.Errorf("note = %q", n)
	}
	said, err = w.arms.Arm(arm.Request{ID: "b", Target: mechanik, HandOff: true, Reason: "again"})
	if err != nil || !strings.Contains(said, "already armed to be handed to "+mechanik) || len(w.store.Writes()) != 1 {
		t.Errorf("the same hand-off again: %q, %v, %d writes; want a success that writes nothing", said, err, len(w.store.Writes()))
	}
	if _, err := w.arms.Arm(arm.Request{ID: "b", Target: pool, Reason: "a pour"}); !arm.Decided(err) || !strings.Contains(err.Error(), "already armed to be handed to "+mechanik) {
		t.Errorf("a pour on a hand-off's arm: %v; want it refused as decided", err)
	}
	w.put(fake.Bead{ID: "p", Metadata: armedBead("mol-x", nil)})
	if _, err := w.arms.Arm(arm.Request{ID: "p", Target: mechanik, HandOff: true, Reason: "a hand-off"}); !arm.Decided(err) || !strings.Contains(err.Error(), "already armed for "+pool+" on mol-x") {
		t.Errorf("a hand-off on a pour's arm: %v; want it refused as decided", err)
	}
}

// A hand-off goes only to an agent that takes a bead handed to it, and pours no
// formula. Each refusal writes nothing.
func TestArmRefusesAHandOffNoAgentTakes(t *testing.T) {
	w := newWorld(t)
	w.put(fake.Bead{ID: "b"})
	for name, req := range map[string]arm.Request{
		"a pool":       {ID: "b", Target: pool, HandOff: true, Reason: "r"},
		"the witness":  {ID: "b", Target: "rig/rig.witness", HandOff: true, Reason: "r"},
		"with formula": {ID: "b", Target: mechanik, Formula: "mol-x", HandOff: true, Reason: "r"},
	} {
		if _, err := w.arms.Arm(req); !arm.Refused(err) {
			t.Errorf("%s: %v; want a refusal", name, err)
		}
	}
	if len(w.store.Writes()) != 0 {
		t.Errorf("the refusals wrote %+v", w.store.Writes())
	}
	for agent, want := range map[string]string{mechanik: arm.FormRoute, refinery: arm.FormAssignee, "gascity/gascity-keeper.keeper": arm.FormAssignee} {
		if got, err := arm.HandOffForm(agent); err != nil || got != want {
			t.Errorf("HandOffForm(%s) = %q, %v; want %q", agent, got, err, want)
		}
	}
}

// While anything holds the bead, the start hands it to nobody: the agent is
// handed nothing it cannot act on, and told nothing.
func TestStartHoldsAHandOffWhileTheBeadWaits(t *testing.T) {
	w := newWorld(t)
	w.put(fake.Bead{ID: "blk", Title: "the base"})
	w.put(fake.Bead{ID: "b", Metadata: handOffBead(mechanik, nil), Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "blk", Status: "open", Title: "the base"}}})
	w.store.List("b", "blk")
	w.store.Mark("b")
	lines, _ := w.run(false)
	act(t, lines, "b", arm.ActHold, "blocked", `blk "the base" holds it`)
	if len(w.rt.Slings()) != 0 || len(w.rt.Nudges()) != 0 || len(w.store.Writes()) != 0 {
		t.Errorf("a held hand-off slung %+v, nudged %+v and wrote %+v; want none", w.rt.Slings(), w.rt.Nudges(), w.store.Writes())
	}
	if !w.armed("b") {
		t.Error("the hold cleared the arm")
	}
}

// Once nothing holds it, a bead armed for the refinery is assigned to it in one
// write that clears the arm, and the refinery is nudged.
func TestStartHandsTheRefineryABeadByItsAssignee(t *testing.T) {
	w := newWorld(t)
	w.put(fake.Bead{ID: "b", Metadata: handOffBead(refinery, nil)})
	w.store.MakeReady("b")
	lines, _ := w.run(false)
	act(t, lines, "b", arm.ActStart, "", "handed to "+refinery+" by its assignee")
	if len(w.store.Writes()) != 1 || len(w.rt.Slings()) != 0 {
		t.Errorf("writes %+v, slings %+v; want one write and no sling", w.store.Writes(), w.rt.Slings())
	}
	if row, _ := w.store.Row("b"); row.Assignee != refinery || w.armed("b") {
		t.Errorf("assignee %q, armed %v; want the refinery's, and the arm gone", row.Assignee, w.armed("b"))
	}
	want := []rtfake.Nudge{{Session: refinery, Message: "b is assigned to you and ready"}}
	if got := w.rt.Nudges(); !reflect.DeepEqual(got, want) {
		t.Errorf("nudges = %+v, want %+v", got, want)
	}
}

// Once nothing holds it, a bead armed for the mechanik takes Gas City's route,
// a sling that pours nothing, then the arm clears and the mechanik is nudged.
// A second pass finds no arm.
func TestStartRoutesTheMechanikABead(t *testing.T) {
	w := newWorld(t)
	w.put(fake.Bead{ID: "b", Metadata: handOffBead(mechanik, nil)})
	w.store.MakeReady("b")
	lines, _ := w.run(false)
	act(t, lines, "b", arm.ActStart, "", "handed to "+mechanik+" by its route")
	wantSlings := []gascity.Sling{{Rig: "rig", Target: mechanik, Bead: "b", NoFormula: true}}
	if got := w.rt.Slings(); !reflect.DeepEqual(got, wantSlings) {
		t.Errorf("slings = %+v, want %+v", got, wantSlings)
	}
	if w.armed("b") {
		t.Error("the arm survived the route")
	}
	if got := w.rt.Nudges(); len(got) != 1 || got[0].Session != mechanik || got[0].Message != "b is routed to you and ready" {
		t.Errorf("nudges = %+v", got)
	}
	if lines, _ = w.run(false); len(lines) != 0 || len(w.rt.Slings()) != 1 {
		t.Errorf("a second pass read %d arms and slung %d times; want none and one", len(lines), len(w.rt.Slings()))
	}
}

// A route an earlier pass made before its arm cleared is not made again: the
// pass clears the arm and tells the agent.
func TestStartClearsAHandOffAnEarlierPassRouted(t *testing.T) {
	w := newWorld(t)
	w.put(fake.Bead{ID: "b", Metadata: handOffBead(mechanik, map[string]string{"gc.routed_to": mechanik})})
	w.store.MakeReady("b")
	lines, _ := w.run(false)
	act(t, lines, "b", arm.ActStart, "", "handed to "+mechanik)
	if len(w.rt.Slings()) != 0 || w.armed("b") || len(w.rt.Nudges()) != 1 {
		t.Errorf("slings %+v, armed %v, nudges %+v; want no sling, the arm gone and one nudge", w.rt.Slings(), w.armed("b"), w.rt.Nudges())
	}
}

// A dry run says to whom and how a pass would hand the bead, and writes, slings
// and nudges nothing. A failed route keeps the arm, and a nudge that does not
// land leaves the hand-off made and says so.
func TestStartHandOffDryRunAndFailures(t *testing.T) {
	w := newWorld(t)
	w.put(fake.Bead{ID: "b", Metadata: handOffBead(mechanik, nil)})
	w.store.MakeReady("b")
	lines, _ := w.run(true)
	act(t, lines, "b", arm.ActStart, "", "a pass hands it to "+mechanik+" by its route")
	if len(w.rt.Slings()) != 0 || len(w.rt.Nudges()) != 0 || len(w.store.Writes()) != 0 {
		t.Errorf("a dry run slung %+v, nudged %+v and wrote %+v", w.rt.Slings(), w.rt.Nudges(), w.store.Writes())
	}
	w.rt.OnSling = func(gascity.Sling) gascity.SlingResult {
		return gascity.SlingResult{Result: gascity.Result{Code: 1, Output: "no such agent"}}
	}
	lines, _ = w.run(false)
	act(t, lines, "b", arm.ActFail, "sling", "stays armed")
	if !w.armed("b") || len(w.rt.Nudges()) != 0 {
		t.Errorf("a failed route: armed %v, nudges %+v; want the arm kept and no nudge", w.armed("b"), w.rt.Nudges())
	}
	w.put(fake.Bead{ID: "r", Metadata: handOffBead(refinery, nil)})
	w.store.MakeReady("r")
	w.rt.OnNudge = func(rtfake.Nudge) gascity.Result { return gascity.Result{Code: 1, Output: "no session"} }
	lines, _ = w.run(false)
	act(t, lines, "r", arm.ActStart, "", "did not reach it")
	if row, _ := w.store.Row("r"); row.Assignee != refinery || w.armed("r") {
		t.Errorf("a nudge that did not land undid the hand-off: assignee %q, armed %v", row.Assignee, w.armed("r"))
	}
}

// A bead nothing holds is handed over at once and carries no arm: the mechanik
// takes Gas City's route, the refinery its assignee in one write, and each is
// nudged.
func TestHandOverABeadNothingHolds(t *testing.T) {
	w := newWorld(t)
	w.put(fake.Bead{ID: "m"})
	w.put(fake.Bead{ID: "r"})
	w.store.MakeReady("m", "r")
	said, err := w.arms.HandOver(arm.Request{ID: "m", Target: mechanik, Reason: "its edit is ready"})
	if err != nil || said != "m was handed to "+mechanik+" by its route at once, since nothing holds it." {
		t.Fatalf("a ready bead to the mechanik: %q, %v", said, err)
	}
	wantSlings := []gascity.Sling{{Target: mechanik, Bead: "m", NoFormula: true}}
	if got := w.rt.Slings(); !reflect.DeepEqual(got, wantSlings) {
		t.Errorf("slings = %+v, want %+v", got, wantSlings)
	}
	if w.armed("m") || len(w.store.Writes()) != 0 {
		t.Errorf("the route armed %v and wrote %+v; want no arm and no write beside the sling", w.armed("m"), w.store.Writes())
	}
	said, err = w.arms.HandOver(arm.Request{ID: "r", Target: refinery, Reason: "its request is ready"})
	if err != nil || said != "r was handed to "+refinery+" by its assignee at once, since nothing holds it." {
		t.Fatalf("a ready bead to the refinery: %q, %v", said, err)
	}
	if row, _ := w.store.Row("r"); row.Assignee != refinery || w.armed("r") || len(w.store.Writes()) != 1 {
		t.Errorf("assignee %q, armed %v, writes %+v; want the refinery's in one write, and no arm", row.Assignee, w.armed("r"), w.store.Writes())
	}
	want := []rtfake.Nudge{{Session: mechanik, Message: "m is routed to you and ready"}, {Session: refinery, Message: "r is assigned to you and ready"}}
	if got := w.rt.Nudges(); !reflect.DeepEqual(got, want) {
		t.Errorf("nudges = %+v, want %+v", got, want)
	}
}

// A bead something holds takes the hand-off's arm, and its agent is handed and
// told nothing until the start finds nothing holding it. The same hand-off
// again writes nothing, and an agent that takes no hand-off is refused.
func TestHandOverArmsABeadSomethingHolds(t *testing.T) {
	w := newWorld(t)
	w.put(fake.Bead{ID: "blk", Title: "the base"})
	w.put(fake.Bead{ID: "b", Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "blk", Status: "open", Title: "the base"}}})
	w.store.List("b", "blk")
	w.store.Mark("b")
	said, err := w.arms.HandOver(arm.Request{ID: "b", Target: mechanik, Reason: "waits for the base"})
	if err != nil || !strings.HasPrefix(said, "armed b to be handed to "+mechanik+".") {
		t.Fatalf("a held bead to the mechanik: %q, %v", said, err)
	}
	if args, _ := w.meta("b", "gc.dispatch_when_ready_args"); args != `["--no-formula"]` {
		t.Errorf("args = %q, want the hand-off's", args)
	}
	if len(w.rt.Slings()) != 0 || len(w.rt.Nudges()) != 0 || len(w.store.Writes()) != 1 {
		t.Errorf("slings %+v, nudges %+v, writes %+v; want the arm's one write and nothing sent", w.rt.Slings(), w.rt.Nudges(), w.store.Writes())
	}
	said, err = w.arms.HandOver(arm.Request{ID: "b", Target: mechanik, Reason: "again"})
	if err != nil || !strings.Contains(said, "already armed to be handed to "+mechanik) || len(w.store.Writes()) != 1 {
		t.Errorf("the same hand-off again: %q, %v, %d writes; want a success that writes nothing", said, err, len(w.store.Writes()))
	}
	w.put(fake.Bead{ID: "c"})
	w.store.MakeReady("c")
	if _, err := w.arms.HandOver(arm.Request{ID: "c", Target: "rig/rig.witness", Reason: "r"}); !arm.Refused(err) || len(w.rt.Slings()) != 0 || len(w.store.Writes()) != 1 {
		t.Errorf("a hand-off to the witness: %v; want a refusal that sends and writes nothing", err)
	}
}

// A hand-off made at once that does not land is an error, and leaves nothing
// armed, so the caller runs it again.
func TestHandOverThatDoesNotLandArmsNothing(t *testing.T) {
	w := newWorld(t)
	w.put(fake.Bead{ID: "b"})
	w.store.MakeReady("b")
	w.rt.OnSling = func(gascity.Sling) gascity.SlingResult {
		return gascity.SlingResult{Result: gascity.Result{Code: 1, Output: "no such agent"}}
	}
	_, err := w.arms.HandOver(arm.Request{ID: "b", Target: mechanik, Reason: "r"})
	if err == nil || !strings.Contains(err.Error(), "b was not handed to "+mechanik+": gc sling did not route it") || !strings.Contains(err.Error(), "Nothing is armed") {
		t.Fatalf("a route that does not land: %v; want an error that says nothing is armed", err)
	}
	if w.armed("b") || len(w.store.Writes()) != 0 || len(w.rt.Nudges()) != 0 {
		t.Errorf("armed %v, writes %+v, nudges %+v; want none", w.armed("b"), w.store.Writes(), w.rt.Nudges())
	}
}

// No deferred-dispatch pass reads the city's own store, so no hand-off is armed
// there: a bead something holds is refused with nothing written, an armed
// hand-off is refused, and a bead nothing holds is handed over at once. A rig's
// bead is armed as ever, and an unread rig list arms nothing.
func TestHandOverInTheCitysOwnStore(t *testing.T) {
	w := newWorld(t)
	w.rt.RigList = []gascity.Rig{{Name: "city", Prefix: "hq", Path: "/city", HQ: true}, {Name: "rig", Prefix: "rg", Path: "/rig"}}
	w.put(fake.Bead{ID: "hq-blk", Title: "the base"})
	w.put(fake.Bead{ID: "rg-blk", Title: "the base"})
	w.put(fake.Bead{ID: "hq-held", Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "hq-blk", Status: "open", Title: "the base"}}})
	w.put(fake.Bead{ID: "rg-held", Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "rg-blk", Status: "open", Title: "the base"}}})
	w.put(fake.Bead{ID: "hq-ready"})
	w.store.MakeReady("hq-ready")
	_, err := w.arms.HandOver(arm.Request{ID: "hq-held", Target: mechanik, Reason: "r"})
	if !arm.Refused(err) || !strings.Contains(err.Error(), "hq-held is in the city's own store, which no deferred-dispatch pass reads") || !strings.Contains(err.Error(), "gc bd --rig <rig> create") {
		t.Fatalf("a held bead in the city's store: %v; want a refusal that names a rig's store", err)
	}
	if _, err := w.arms.Arm(arm.Request{ID: "hq-ready", Target: mechanik, HandOff: true, Reason: "r"}); !arm.Refused(err) {
		t.Errorf("a hand-off armed on a bead in the city's store: %v; want a refusal", err)
	}
	if len(w.store.Writes()) != 0 || len(w.rt.Slings()) != 0 {
		t.Fatalf("the refusals wrote %+v and slung %+v", w.store.Writes(), w.rt.Slings())
	}
	if said, err := w.arms.HandOver(arm.Request{ID: "hq-ready", Target: mechanik, Reason: "r"}); err != nil || !strings.HasPrefix(said, "hq-ready was handed to "+mechanik+" by its route at once") {
		t.Errorf("a ready bead in the city's store: %q, %v; want it handed over at once", said, err)
	}
	if said, err := w.arms.HandOver(arm.Request{ID: "rg-held", Target: mechanik, Reason: "r"}); err != nil || !w.armed("rg-held") {
		t.Errorf("a held bead in a rig's store: %q, %v; want it armed", said, err)
	}
	w.rt.RigsErr = errors.New("gc did not answer")
	w.put(fake.Bead{ID: "rg-held2", Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "rg-blk", Status: "open", Title: "the base"}}})
	if _, err := w.arms.HandOver(arm.Request{ID: "rg-held2", Target: mechanik, Reason: "r"}); err == nil || !strings.Contains(err.Error(), "nothing was written") || w.armed("rg-held2") {
		t.Errorf("an unread rig list: %v, armed %v; want an error and no arm", err, w.armed("rg-held2"))
	}
}
