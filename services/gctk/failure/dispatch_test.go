package failure_test

import (
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm"
	"github.com/zookanalytics/gc-toolkit/services/gctk/arm/record"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	rtfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// start runs one pass of the deferred-dispatch order's start over the world's
// store and returns what it did with the tracker id.
func (w *world) start(rt *rtfake.Runtime, id string) arm.Act {
	w.t.Helper()
	a := &arm.Arms{Ledger: ledger.New(w.store), Runtime: rt, Locks: w.t.TempDir(), Now: func() time.Time { return now },
		Actor: "deferred-dispatch"}
	var got arm.Act
	if _, err := a.StartArmed(arm.StartOptions{Rig: "rig"}, func(l arm.Line) {
		if l.ID == id {
			got = l.Start
		}
	}); err != nil {
		w.t.Fatal(err)
	}
	return got
}

// runtime is Gas City as the start reaches it: the pool's pack gives it
// mol-polecat-work, which a sling that names no formula pours, and slings
// answer as sling says.
func runtime(sling func(gascity.Sling) gascity.SlingResult) *rtfake.Runtime {
	return &rtfake.Runtime{PackFormulas: map[string]string{pool: "mol-polecat-work"}, OnSling: sling}
}

func failed(gascity.Sling) gascity.SlingResult {
	return gascity.SlingResult{Result: gascity.Result{Code: 1, Output: "gc sling: the store did not answer"}}
}

// A tracker whose first send fails stays armed with the attempt counted, and a
// later pass of the deferred-dispatch order sends it to the rig's default
// sling target on that agent's default formula, then clears the arm. The
// filing itself slings nothing.
func TestATrackerWhoseSendFailsIsSentByALaterPass(t *testing.T) {
	t.Setenv("GC_MAX_DISPATCH_SLING_FAILURES", "")
	w := newWorld(t)
	id := w.file("TestReconcile", "", "evidence").ID
	w.store.MakeReady(id)

	rt := runtime(failed)
	if got := w.start(rt, id); got.Action != arm.ActFail || got.Case != "sling" {
		t.Fatalf("the first pass = %+v", got)
	}
	if row, _ := w.store.Row(id); row.Metadata["gc.dispatch_when_ready"] != pool || row.Metadata["gc.dispatch_when_ready_fail_count"] != "1" {
		t.Fatalf("after a failed send the tracker carries %v", row.Metadata)
	}

	rt.OnSling = nil
	if got := w.start(rt, id); got.Action != arm.ActStart || got.Formula != "mol-polecat-work" {
		t.Fatalf("the second pass = %+v", got)
	}
	slings := rt.Slings()
	if len(slings) != 2 || slings[1].Target != pool || slings[1].Bead != id || slings[1].Formula != "mol-polecat-work" ||
		!strings.Contains(slings[1].Title, "arm:"+id+"@") {
		t.Errorf("the slings = %+v", slings)
	}
	if row, _ := w.store.Row(id); row.Metadata["gc.dispatch_when_ready"] != "" {
		t.Errorf("a sent tracker is still armed: %v", row.Metadata)
	}
}

// A tracker whose sends keep failing reaches a person through the order's
// existing cap: once its attempts reach the cap, the start asks through a
// human gate on the tracker instead of slinging again, and the arm stays.
func TestATrackerWhoseSendsKeepFailingReachesAPerson(t *testing.T) {
	t.Setenv("GC_MAX_DISPATCH_SLING_FAILURES", "")
	w := newWorld(t)
	id := w.file("TestReconcile", "", "evidence").ID
	w.store.MakeReady(id)
	rt := runtime(failed)
	for i := 1; i <= record.Cap(); i++ {
		if got := w.start(rt, id); got.Action != arm.ActFail {
			t.Fatalf("pass %d = %+v", i, got)
		}
	}
	got := w.start(rt, id)
	if got.Action != arm.ActAsk || got.Case != "cap" {
		t.Fatalf("the pass at the cap = %+v", got)
	}
	if n := len(rt.Slings()); n != record.Cap() {
		t.Errorf("%d slings, want the cap, %d", n, record.Cap())
	}
	scripts := rt.Scripts()
	if len(scripts) != 1 || scripts[0].Name != "human-gate.sh" || scripts[0].Args[1] != id {
		t.Errorf("the ask = %+v", scripts)
	}
	if row, _ := w.store.Row(id); row.Metadata["gc.dispatch_when_ready"] != pool {
		t.Errorf("the ask cleared the arm: %v", row.Metadata)
	}
}

// A filing that stops after its create, as the order's time limit can stop
// it, still leaves the tracker armed: the create carries the stamp and the arm,
// and the filing makes no call of the store after it, so nothing it leaves
// undone is a send.
func TestAFilingStoppedAfterItsCreateLeavesTheTrackerArmed(t *testing.T) {
	w := newWorld(t)
	created, after := false, 0
	w.store.OnWrite = func(kind, _ string, _ []string) {
		if kind == "create" {
			created = true
		}
	}
	w.store.OnFind = func(gcbd.Query) {
		if created {
			after++
		}
	}
	got := w.file("TestReconcile", "", "evidence")
	row, _ := w.store.Row(got.ID)
	if !created || row.Metadata["failure_key"] != "TestReconcile" || row.Metadata["gc.dispatch_when_ready"] != pool {
		t.Errorf("the tracker filed = %+v", row)
	}
	if after != 0 || len(w.store.Writes()) != 0 {
		t.Errorf("the filing called the store after its create: %d reads, and writes %+v", after, w.store.Writes())
	}
}
