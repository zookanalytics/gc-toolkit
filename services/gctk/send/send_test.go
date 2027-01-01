package send_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/beadlock"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	rtfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/send"
	"github.com/zookanalytics/gc-toolkit/services/gctk/wait"
)

const (
	pool     = "gc-toolkit/gc-toolkit.polecat"
	mechanik = "gc-toolkit.mechanik"
	refinery = "gc-toolkit/gc-toolkit.refinery"
	witness  = "gc-toolkit/gc-toolkit.witness"
)

// world is a send's surroundings: a store, a city whose config gives the
// polecat pool mol-polecat-work as its default formula, and the real arm over
// both, with the acceptance and dispatch locks in the city's own directory.
type world struct {
	t     *testing.T
	store *fake.Store
	rt    *rtfake.Runtime
	arms  *arm.Arms
	s     *send.Sends

	// slingCode is the exit a sling answers, slingLive the live workflows its
	// exit 3 names, and settleFails fails the priority writer.
	slingCode   int
	slingLive   []string
	settleFails bool

	// base is what setup wrote, slung and nudged, which untouched measures the
	// send's own from.
	base [3]int
}

func newWorld(t *testing.T) *world {
	t.Helper()
	t.Setenv("GC_MAX_DISPATCH_SLING_FAILURES", "")
	w := &world{t: t, store: scoped()}
	w.rt = &rtfake.Runtime{Root: t.TempDir(), Formulas: map[string]string{pool: "mol-polecat-work", refinery: "", mechanik: ""},
		Roster: roster(), RigList: rigs()}
	w.rt.OnSling = func(s gascity.Sling) gascity.SlingResult {
		switch w.slingCode {
		case 0:
			return gascity.SlingResult{Result: gascity.Result{Output: "Slung tk-b to " + pool}}
		case 3:
			// gc sling's refusal of a pour that live workflows on the bead block
			// (printSourceWorkflowConflictLines in cmd/gc/cmd_sling.go), whose
			// workflows gascity.City.Sling reads into Live.
			out := "gc sling: source bead " + s.Bead + " already has live workflow(s): " + strings.Join(w.slingLive, ",") + "\n" +
				"gc sling: use --force to override, or gc workflow delete-source " + s.Bead + " --apply to clean up"
			return gascity.SlingResult{Result: gascity.Result{Code: 3, Output: out}, Live: w.slingLive}
		}
		return gascity.SlingResult{Result: gascity.Result{Code: w.slingCode, Output: "gc sling: simulated"}}
	}
	w.rt.OnScript = func(rtfake.Call) gascity.Result {
		if w.settleFails {
			return gascity.Result{Code: 1, Output: "queue-priority: simulated refusal"}
		}
		return gascity.Result{}
	}
	locks, err := arm.LockDir(w.rt)
	if err != nil {
		t.Fatal(err)
	}
	l := ledger.New(w.store)
	w.arms = &arm.Arms{Ledger: l, Runtime: w.rt, Locks: locks, Now: func() time.Time { return time.Date(2026, 12, 31, 3, 0, 0, 0, time.UTC) },
		Actor: "the-test", Wait: 300 * time.Millisecond}
	w.s = &send.Sends{Ledger: l, Runtime: w.rt, Arms: w.arms, Rig: "gc-toolkit", DB: "/rig/.beads", Scripts: "/pack/scripts"}
	return w
}

// roster is the city's roster in the shape gc agent list prints it: the
// mechanik scoped to the city, and the pool, the refinery and the witness in
// the rig.
func roster() []gascity.Agent {
	return []gascity.Agent{
		{QualifiedName: mechanik, Name: "mechanik", Scope: "city"},
		{QualifiedName: pool, Name: "polecat", Dir: "gc-toolkit", Scope: "rig"},
		{QualifiedName: refinery, Name: "refinery", Dir: "gc-toolkit", Scope: "rig"},
		{QualifiedName: witness, Name: "witness", Dir: "gc-toolkit", Scope: "rig"},
	}
}

// rigs is the city's rig list, its HQ among them, whose prefixes name the
// stores a bead's id begins with.
func rigs() []gascity.Rig {
	return []gascity.Rig{{Name: "city", Prefix: "hq", Path: "/city", HQ: true}, {Name: "gc-toolkit", Prefix: "tk", Path: "/rig"}}
}

// put adds an open task.
func (w *world) put(b fake.Bead) {
	if b.Status == "" {
		b.Status = "open"
	}
	if b.IssueType == "" {
		b.IssueType = "task"
	}
	w.store.Put(b)
}

// waiting puts tk-b, which the open tk-blk holds, as the store's blocked
// listing reads it.
func (w *world) waiting(meta map[string]string) {
	w.put(fake.Bead{ID: "tk-blk", Title: "the base"})
	w.put(fake.Bead{ID: "tk-b", Metadata: meta, Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "tk-blk", Status: "open", Title: "the base"}}})
	w.store.List("tk-b", "tk-blk")
	w.store.Mark("tk-b")
}

// armed arms tk-b through the real arm, so the bead carries what an arm writes,
// and takes the baseline the send's own writes are measured from.
func (w *world) armed(req arm.Request) {
	w.t.Helper()
	req.ID = "tk-b"
	if req.Reason == "" {
		req.Reason = "waits for the base"
	}
	if _, err := w.arms.Arm(req); err != nil {
		w.t.Fatal(err)
	}
	w.base = [3]int{len(w.store.Writes()), len(w.rt.Slings()), len(w.rt.Nudges())}
}

// liveRun pours a live run of formula for bead, its step's marks as a pour
// copies them.
func (w *world) liveRun(bead, root, formula string, stepMeta map[string]string) {
	w.store.Put(fake.Bead{ID: root + "-cv", Status: "open", IssueType: "convoy", Edges: []gcbd.Edge{{Type: "tracks", ID: bead, Status: "open"}}})
	w.store.Put(fake.Bead{ID: root, Status: "in_progress", Metadata: map[string]string{"gc.kind": "workflow", "gc.input_convoy_id": root + "-cv", "gc.formula_name": formula}})
	meta := map[string]string{"gc.root_bead_id": root, "gc.step_ref": formula + ".work"}
	for k, v := range stepMeta {
		meta[k] = v
	}
	w.store.Put(fake.Bead{ID: root + "-step", Status: "open", Metadata: meta})
}

// sourceRoot puts a live workflow root of formula that records bead by its
// gc.source_bead_id alone, which gc sling's conflict check reads
// (listSourceWorkflowRoots in internal/sling/sling_core.go) and the send's
// read of the runs that work a bead does not (waits.WorkOf).
func (w *world) sourceRoot(bead, root, formula string) {
	w.store.Put(fake.Bead{ID: root, Status: "in_progress", Metadata: map[string]string{"gc.kind": "workflow", "gc.source_bead_id": bead, "gc.formula_name": formula}})
}

// failedPour stamps each of ids as Gas City stamps each bead of a pour that
// failed part way (markFailed in internal/molecule).
func (w *world) failedPour(ids ...string) {
	for _, id := range ids {
		row, _ := w.store.Row(id)
		meta := map[string]string{"molecule_failed": "true"}
		for k, v := range row.Metadata {
			meta[k] = v
		}
		row.Metadata = meta
		w.store.Put(row)
	}
}

func (w *world) send(req send.Request) (send.Sent, error) {
	w.t.Helper()
	if req.Bead == "" {
		req.Bead = "tk-b"
	}
	if req.Reason == "" {
		req.Reason = "the test sends it"
	}
	return w.s.Send(req)
}

func (w *world) meta(id, key string) string {
	row, _ := w.store.Row(id)
	return row.Metadata[key]
}

// untouched fails the test when anything was written, slung, run or nudged.
func (w *world) untouched(what string) {
	w.t.Helper()
	writes, slings, nudges := w.store.Writes()[w.base[0]:], w.rt.Slings()[w.base[1]:], w.rt.Nudges()[w.base[2]:]
	if n := len(writes) + len(slings) + len(w.rt.Scripts()) + len(nudges); n != 0 {
		w.t.Errorf("%s: writes %+v, slings %+v, scripts %+v, nudges %+v; want none", what, writes, slings, w.rt.Scripts(), nudges)
	}
}

// A bead nothing holds goes to its pool at once: its priority settles, then
// one sling pours the pool's default formula with the merge strategy and the
// vars the caller named, and nothing is armed. gc sling's output is said.
func TestSendSlingsABeadNothingHolds(t *testing.T) {
	w := newWorld(t)
	w.put(fake.Bead{ID: "tk-b"})
	var said []string
	w.s.Log = func(line string) { said = append(said, line) }
	out, err := w.send(send.Request{To: pool, Merge: "mr", Vars: []string{"base_branch=integration/tk-e"}})
	if err != nil {
		t.Fatal(err)
	}
	if out.Already || out.How != "tk-b is slung to "+pool+" on mol-polecat-work" || out.Report != "" {
		t.Errorf("sent %+v", out)
	}
	want := []gascity.Sling{{Rig: "gc-toolkit", Target: pool, Bead: "tk-b", Formula: "mol-polecat-work", Merge: "mr", Vars: []string{"base_branch=integration/tk-e"}}}
	if got := w.rt.Slings(); !reflect.DeepEqual(got, want) {
		t.Errorf("slings = %+v, want %+v", got, want)
	}
	if got := w.rt.Scripts(); len(got) != 1 || got[0].Name != "queue-priority.sh" || strings.Join(got[0].Args, " ") != "settle tk-b --rig gc-toolkit" {
		t.Errorf("scripts = %+v, want the settle alone", got)
	}
	if len(w.store.Writes()) != 0 || w.meta("tk-b", "gc.dispatch_when_ready") != "" {
		t.Errorf("an at-once send wrote %+v", w.store.Writes())
	}
	if len(said) != 1 || said[0] != "Slung tk-b to "+pool {
		t.Errorf("said %q, want gc sling's output", said)
	}
	if line := out.Line(); line != "send: tk-b is slung to "+pool+" on mol-polecat-work" {
		t.Errorf("line = %q", line)
	}
}

// gc sling's exit 3 names a live run of the formula that already works the
// bead, which is the send made. Any other failed sling is an error with nothing
// armed, and a priority that does not settle sends nothing.
func TestSendReadsTheSlingsExit(t *testing.T) {
	w := newWorld(t)
	w.put(fake.Bead{ID: "tk-b"})
	w.sourceRoot("tk-b", "tk-src", "mol-polecat-work")
	w.slingCode, w.slingLive = 3, []string{"tk-src"}
	out, err := w.send(send.Request{To: pool})
	if err != nil || !strings.Contains(out.How, "a live run of mol-polecat-work already works tk-b") {
		t.Errorf("exit 3: %+v, %v; want the live run named", out, err)
	}

	w = newWorld(t)
	w.put(fake.Bead{ID: "tk-b"})
	w.slingCode = 1
	_, err = w.send(send.Request{To: pool})
	if err == nil || send.Refused(err) || !strings.Contains(err.Error(), "nothing is sent and nothing is armed") || !strings.Contains(err.Error(), "gctk bead send tk-b --to "+pool) {
		t.Errorf("exit 1: %v; want an error that names the run again", err)
	}
	if w.meta("tk-b", "gc.dispatch_when_ready") != "" {
		t.Error("a failed sling armed the bead")
	}

	w = newWorld(t)
	w.put(fake.Bead{ID: "tk-b"})
	w.settleFails = true
	_, err = w.send(send.Request{To: pool})
	if err == nil || send.Refused(err) || len(w.rt.Slings()) != 0 {
		t.Errorf("a failed settle: %v, slings %+v; want an error and no sling", err, w.rt.Slings())
	}
}

// A run whose pour Gas City stamped as failed works none of the bead, so it is
// not the send made already. When it is the formula's only run, the send is
// refused with nothing written, naming its cleanup, and a run of the formula
// whose pour landed beside it is the send made already. gc sling's exit 3 that
// names only such a pour sends nothing and arms nothing.
func TestSendDoesNotCountAFailedPourAsSent(t *testing.T) {
	again := "then send it again: GCTK_SCRIPTS_DIR='/pack/scripts' gctk bead send tk-b --to " + pool
	w := newWorld(t)
	w.put(fake.Bead{ID: "tk-b"})
	w.liveRun("tk-b", "tk-run", "mol-polecat-work", nil)
	w.failedPour("tk-run", "tk-run-step")
	_, err := w.send(send.Request{To: pool})
	if !send.Refused(err) || !strings.Contains(err.Error(), "tk-b is not sent: tk-run, the run of mol-polecat-work on tk-b, is a pour Gas City stamped as failed") ||
		!strings.Contains(err.Error(), "Close it (gc workflow delete tk-run --force), "+again) {
		t.Errorf("the formula's only run a failed pour: %v; want a refusal naming its cleanup and the send", err)
	}
	w.untouched("the formula's only run a failed pour")

	w = newWorld(t)
	w.put(fake.Bead{ID: "tk-b"})
	w.liveRun("tk-b", "tk-run", "mol-polecat-work", nil)
	w.failedPour("tk-run", "tk-run-step")
	w.liveRun("tk-b", "tk-run2", "mol-polecat-work", nil)
	out, err := w.send(send.Request{To: pool})
	if err != nil || !out.Already || !strings.Contains(out.How, "a live run of mol-polecat-work, tk-run2, works tk-b already") {
		t.Errorf("a failed pour beside a landed run: %+v, %v; want the landed run named", out, err)
	}
	w.untouched("a failed pour beside a landed run")

	w = newWorld(t)
	w.put(fake.Bead{ID: "tk-b"})
	w.sourceRoot("tk-b", "tk-src", "mol-polecat-work")
	w.failedPour("tk-src")
	w.slingCode, w.slingLive = 3, []string{"tk-src"}
	_, err = w.send(send.Request{To: pool})
	if err == nil || send.Refused(err) || !strings.Contains(err.Error(), "gc sling did not send tk-b: tk-src, the run of mol-polecat-work on tk-b, is a pour Gas City stamped as failed") ||
		!strings.Contains(err.Error(), "Nothing is sent and nothing is armed. Close it (gc workflow delete tk-src --force), "+again) {
		t.Errorf("exit 3 naming only a failed pour: %v; want an error naming its cleanup and the send", err)
	}
	if len(w.rt.Slings()) != 1 || w.meta("tk-b", "gc.dispatch_when_ready") != "" {
		t.Errorf("exit 3 naming only a failed pour: slings %+v, armed for %q; want one sling and no arm", w.rt.Slings(), w.meta("tk-b", "gc.dispatch_when_ready"))
	}
}

// A bead a wait holds is armed through the arm, which the deferred-dispatch
// order sends once nothing does, and the line gives what the city's readers
// answer for it after the write, the wait's report. An arm carries no merge
// strategy or vars, so a send that names them is refused with nothing written,
// on a bead the same arm is on already as on one it would arm.
func TestSendArmsABeadAWaitHolds(t *testing.T) {
	w := newWorld(t)
	w.waiting(nil)
	out, err := w.send(send.Request{To: pool})
	if err != nil {
		t.Fatal(err)
	}
	if out.Already || !strings.HasPrefix(out.How, "tk-b waits, so the arm sets it to start by itself: armed tk-b for "+pool+" on mol-polecat-work") {
		t.Errorf("how = %q", out.How)
	}
	if got := w.meta("tk-b", "gc.dispatch_when_ready"); got != pool {
		t.Errorf("armed for %q, want the pool", got)
	}
	if got := w.meta("tk-b", "gc.dispatch_when_ready_args"); got != `["--on","mol-polecat-work"]` {
		t.Errorf("arm args = %q", got)
	}
	if len(w.rt.Slings()) != 0 || len(w.rt.Scripts()) != 0 {
		t.Errorf("an armed send slung %+v and ran %+v", w.rt.Slings(), w.rt.Scripts())
	}
	if want := wait.Report(w.s.Ledger, w.arms.DryStart, "tk-b"); out.Report != want {
		t.Errorf("report = %q, want what the readers answer after the write, %q", out.Report, want)
	}
	for _, part := range []string{"gctk bead holds reads it blocked by tk-blk (blocks, open)", "the deferred-dispatch start's dry run holds it"} {
		if !strings.Contains(out.Report, part) {
			t.Errorf("report %q lacks %q", out.Report, part)
		}
	}

	w = newWorld(t)
	w.waiting(nil)
	for name, req := range map[string]send.Request{
		"a merge strategy": {To: pool, Merge: "mr"},
		"a var":            {To: pool, Vars: []string{"base_branch=main"}},
	} {
		if _, err := w.send(req); !send.Refused(err) || !strings.Contains(err.Error(), "an arm carries no --merge or --var") {
			t.Errorf("%s on a waiting bead: %v; want a refusal", name, err)
		}
	}
	w.untouched("a refused arm")

	// The same arm on the bead already carries neither either, so the send
	// refuses them rather than answer that it was made already, and the arm
	// stays as it was.
	w = newWorld(t)
	w.waiting(nil)
	w.armed(arm.Request{Target: pool})
	for name, req := range map[string]send.Request{
		"a merge strategy": {To: pool, Merge: "mr"},
		"a var":            {To: pool, Vars: []string{"base_branch=main"}},
	} {
		_, err := w.send(req)
		if !send.Refused(err) {
			t.Errorf("%s on a bead armed already: %v; want a refusal", name, err)
			continue
		}
		for _, part := range []string{"tk-b is armed already for this send", "an arm carries no --merge or --var", "gctk bead disarm tk-b"} {
			if !strings.Contains(err.Error(), part) {
				t.Errorf("%s on a bead armed already: %q lacks %q", name, err, part)
			}
		}
	}
	if got := w.meta("tk-b", "gc.dispatch_when_ready_args"); got != `["--on","mol-polecat-work"]` {
		t.Errorf("the arm's args = %q, want them kept", got)
	}
	w.untouched("a refused send on an arm already there")
}

// A send refuses, with nothing written, a bead held for placement in any
// spelling, naming the placement that carries the operator's ruling out, and
// a bead Gas City's other dispatch hold holds, naming that hold.
func TestSendRefusesAHeldBead(t *testing.T) {
	for name, c := range map[string]struct {
		label, to, formula string
		want               []string
	}{
		"held, to a pool": {"Hold:Mayor", pool, "", []string{"held for placement (Hold:Mayor)",
			"GCTK_SCRIPTS_DIR='/pack/scripts' gctk bead place tk-b (--under <parent> | --standalone) --route " + pool + " --db /rig/.beads."}},
		"held, to a pool on a formula": {"hold:mayor", pool, "mol-x", []string{"--route " + pool + " --on mol-x --db /rig/.beads."}},
		"held, to a pool with none":    {"hold:mayor", "gc-toolkit/gc-toolkit.po", "", []string{"held for placement (hold:mayor)"}},
		"held, to a named agent":       {"hold:mayor", mechanik, "", []string{"held for placement (hold:mayor)", "Gas City hands a held bead to no agent"}},
		"held for outside":             {"hold:external", pool, "", []string{"carries hold:external"}},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.rt.Formulas["gc-toolkit/gc-toolkit.po"] = ""
			w.put(fake.Bead{ID: "tk-b", Labels: []string{c.label}})
			w.store.MakeReady("tk-b")
			_, err := w.send(send.Request{To: c.to, Formula: c.formula})
			if !send.Refused(err) {
				t.Fatalf("err = %v, want a refusal", err)
			}
			for _, part := range c.want {
				if !strings.Contains(err.Error(), part) {
					t.Errorf("refusal %q lacks %q", err, part)
				}
			}
			w.untouched(name)
		})
	}
}

// A bead sent already another way is refused with nothing written, naming
// what sends it and the release that sends it on. A first reaction's run is
// none of its work, and work that stopped with its branch kept is sent again.
func TestSendRefusesABeadSentAnotherWay(t *testing.T) {
	for name, c := range map[string]struct {
		bead fake.Bead
		run  string
		want string
	}{
		"assigned":           {bead: fake.Bead{ID: "tk-b", Assignee: "someone"}, want: "sent already (assigned to someone)"},
		"routed":             {bead: fake.Bead{ID: "tk-b", Metadata: map[string]string{"gc.routed_to": "gc-toolkit/gc-toolkit.other"}}, want: "sent already (routed to gc-toolkit/gc-toolkit.other)"},
		"in progress":        {bead: fake.Bead{ID: "tk-b", Status: "in_progress"}, want: "sent already (in progress)"},
		"another formula":    {bead: fake.Bead{ID: "tk-b"}, run: "mol-polecat-research-first", want: "sent already (live run tk-run)"},
		"an arm and a route": {bead: fake.Bead{ID: "tk-b", Metadata: map[string]string{"gc.routed_to": "x/y", "gc.dispatch_when_ready": pool}}, want: "routed to x/y, armed for " + pool},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.put(c.bead)
			if c.run != "" {
				w.liveRun("tk-b", "tk-run", c.run, nil)
			}
			_, err := w.send(send.Request{To: pool})
			if !send.Refused(err) || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v, want a refusal naming %q", err, c.want)
			}
			if !strings.Contains(err.Error(), `gctk bead takeaway tk-b "<where it goes now, and why>" --release --no-wait --db /rig/.beads && GCTK_SCRIPTS_DIR='/pack/scripts' gctk bead send tk-b --to `+pool) {
				t.Errorf("refusal %q does not name the release and the send", err)
			}
			w.untouched(name)
		})
	}

	w := newWorld(t)
	w.put(fake.Bead{ID: "tk-b", Metadata: map[string]string{"merge_result": "pull_request_pending"}})
	if _, err := w.send(send.Request{To: pool}); !send.Refused(err) || !strings.Contains(err.Error(), "owns a pull request (merge_result=pull_request_pending)") || !strings.Contains(err.Error(), "the prs skill") {
		t.Errorf("a bead that owns a PR: %v; want a refusal that names the prs skill", err)
	}
	w.untouched("a bead that owns a PR")

	w = newWorld(t)
	w.put(fake.Bead{ID: "tk-b"})
	w.liveRun("tk-b", "tk-react", "mol-first-reaction", map[string]string{"first_reaction": "true"})
	if out, err := w.send(send.Request{To: pool}); err != nil || out.Already || len(w.rt.Slings()) != 1 {
		t.Errorf("under a first reaction: %+v, %v, slings %+v; want one sling", out, err, w.rt.Slings())
	}

	w = newWorld(t)
	w.put(fake.Bead{ID: "tk-b", Metadata: map[string]string{"branch": "polecat/tk-b", "work_dir": "/wt/tk-b"}})
	if out, err := w.send(send.Request{To: pool}); err != nil || out.Already || len(w.rt.Slings()) != 1 {
		t.Errorf("stopped work with its branch: %+v, %v, slings %+v; want one sling", out, err, w.rt.Slings())
	}
}

// The same send made already is a success that writes nothing: a live run of
// the formula, the same arm, and the bead routed or assigned to the named agent.
func TestSendMadeAlreadyWritesNothing(t *testing.T) {
	for name, c := range map[string]struct {
		bead fake.Bead
		run  string
		arm  *arm.Request
		to   string
		want string
	}{
		"a live run of the formula": {bead: fake.Bead{ID: "tk-b"}, run: "mol-polecat-work", to: pool, want: "a live run of mol-polecat-work, tk-run, works tk-b already"},
		"the same arm":              {bead: fake.Bead{ID: "tk-b"}, arm: &arm.Request{Target: pool}, to: pool, want: "already armed for " + pool + " on mol-polecat-work"},
		"routed to the mechanik":    {bead: fake.Bead{ID: "tk-b", Metadata: map[string]string{"gc.routed_to": mechanik}}, to: mechanik, want: "tk-b is routed to " + mechanik + " already"},
		"assigned to the refinery":  {bead: fake.Bead{ID: "tk-b", Status: "in_progress", Assignee: refinery}, to: refinery, want: "tk-b is assigned to " + refinery + " already"},
		"armed to be handed over":   {bead: fake.Bead{ID: "tk-b"}, arm: &arm.Request{Target: mechanik, HandOff: true}, to: mechanik, want: "already armed to be handed to " + mechanik},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.put(c.bead)
			if c.run != "" {
				w.liveRun("tk-b", "tk-run", c.run, nil)
			}
			if c.arm != nil {
				w.armed(*c.arm)
			}
			out, err := w.send(send.Request{To: c.to})
			if err != nil || !out.Already || !strings.Contains(out.How, c.want) {
				t.Fatalf("sent %+v, %v; want made already: %q", out, err, c.want)
			}
			if !strings.HasSuffix(out.Line(), ", so nothing was written") {
				t.Errorf("line = %q", out.Line())
			}
			w.untouched(name)
		})
	}
}

// What the arm refuses, the send passes on with nothing written: a closed
// bead, an arm for another course, and a pool with no formula to pour. A bead
// at a status set on purpose is refused, naming its return to open.
func TestSendPassesTheArmsRefusalOn(t *testing.T) {
	for name, c := range map[string]struct {
		bead fake.Bead
		arm  *arm.Request
		req  send.Request
		want string
	}{
		"closed":         {bead: fake.Bead{ID: "tk-b", Status: "closed"}, req: send.Request{To: pool}, want: "tk-b is closed, so no dispatch is owed"},
		"another arm":    {bead: fake.Bead{ID: "tk-b"}, arm: &arm.Request{Target: pool, Formula: "mol-x"}, req: send.Request{To: pool}, want: "already armed for " + pool + " on mol-x. Disarm it first"},
		"no formula":     {bead: fake.Bead{ID: "tk-b"}, req: send.Request{To: "gc-toolkit/gc-toolkit.po"}, want: "names no formula to pour"},
		"set aside":      {bead: fake.Bead{ID: "tk-b", Status: "deferred"}, req: send.Request{To: pool}, want: "tk-b is deferred, a status set on purpose"},
		"pinned":         {bead: fake.Bead{ID: "tk-b", Status: "pinned"}, req: send.Request{To: mechanik}, want: "tk-b is pinned, a status set on purpose"},
		"a foreign wait": {bead: fake.Bead{ID: "tk-b", Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "xx-1"}}}, req: send.Request{To: pool}, want: "wait edge onto xx-1"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.rt.Formulas["gc-toolkit/gc-toolkit.po"] = ""
			w.put(c.bead)
			if c.arm != nil {
				w.armed(*c.arm)
			}
			_, err := w.send(c.req)
			if !send.Refused(err) || !strings.Contains(err.Error(), c.want) || !strings.HasSuffix(err.Error(), "Nothing was written") {
				t.Fatalf("err = %v, want a refusal naming %q", err, c.want)
			}
			w.untouched(name)
		})
	}
}

// A send to the mechanik routes it at once when nothing holds it, and to a
// refinery assigns it, through the arm's hand-off, which sends the agent no
// reminder of its own. While a wait holds the bead, the hand-off is armed, and
// the line gives what the readers answer.
func TestSendHandsANamedAgentTheBead(t *testing.T) {
	w := newWorld(t)
	w.put(fake.Bead{ID: "tk-b"})
	w.store.MakeReady("tk-b")
	out, err := w.send(send.Request{To: mechanik})
	if err != nil || out.Already || out.How != "tk-b was handed to "+mechanik+" by its route at once, since nothing holds it" || out.Report != "" {
		t.Fatalf("to the mechanik: %+v, %v", out, err)
	}
	if want := []gascity.Sling{{Target: mechanik, Bead: "tk-b", NoFormula: true}}; !reflect.DeepEqual(w.rt.Slings(), want) {
		t.Errorf("slings = %+v, want %+v", w.rt.Slings(), want)
	}
	if len(w.rt.Nudges()) != 0 || len(w.rt.Scripts()) != 0 {
		t.Errorf("nudges %+v, scripts %+v; want no nudge and no settle", w.rt.Nudges(), w.rt.Scripts())
	}

	w = newWorld(t)
	w.put(fake.Bead{ID: "tk-b"})
	w.store.MakeReady("tk-b")
	out, err = w.send(send.Request{To: refinery})
	if err != nil || !strings.Contains(out.How, "handed to "+refinery+" by its assignee at once") {
		t.Fatalf("to the refinery: %+v, %v", out, err)
	}
	if row, _ := w.store.Row("tk-b"); row.Assignee != refinery || len(w.rt.Slings()) != 0 {
		t.Errorf("assignee %q, slings %+v; want the refinery's assignee and no sling", row.Assignee, w.rt.Slings())
	}

	w = newWorld(t)
	w.waiting(nil)
	out, err = w.send(send.Request{To: mechanik})
	if err != nil || !strings.HasPrefix(out.How, "tk-b waits, so the arm sets it to be handed over: armed tk-b to be handed to "+mechanik) {
		t.Fatalf("a waiting bead to the mechanik: %+v, %v", out, err)
	}
	if got := w.meta("tk-b", "gc.dispatch_when_ready_args"); got != `["--no-formula"]` || len(w.rt.Slings())+len(w.rt.Nudges()) != 0 {
		t.Errorf("arm args %q, slings %+v, nudges %+v; want the hand-off armed and nothing sent", got, w.rt.Slings(), w.rt.Nudges())
	}
	if want := wait.Report(w.s.Ledger, w.arms.DryStart, "tk-b"); out.Report != want || !strings.Contains(out.Report, "blocked by tk-blk") {
		t.Errorf("report = %q, want %q", out.Report, want)
	}
}

// A send to a named agent checks the agent against the city's roster, as every
// hand-off is checked (arm.Arms.checkHandOff), whether nothing holds the bead
// or a wait does. A name gc agent list does not print is refused, naming the
// agent of that role whose hook reads the bead's store, and a roster that does
// not read fails the send. Either way nothing is written, slung or nudged.
func TestSendChecksTheNamedAgentAgainstTheRoster(t *testing.T) {
	for _, held := range []bool{false, true} {
		what := "nothing holds it"
		w := newWorld(t)
		if held {
			what = "a wait holds it"
			w.waiting(nil)
		} else {
			w.put(fake.Bead{ID: "tk-b"})
			w.store.MakeReady("tk-b")
		}
		_, err := w.send(send.Request{To: "gc-toolkit/gc-toolkit.mechanik"})
		if !send.Refused(err) || !strings.Contains(err.Error(), "no agent in this city is registered as gc-toolkit/gc-toolkit.mechanik") ||
			!strings.Contains(err.Error(), "is "+mechanik+": name that one") {
			t.Errorf("%s, a name the roster lacks: %v; want a refusal that names %s", what, err, mechanik)
		}
		w.untouched(what + ", a name the roster lacks")

		w.rt.RosterErr = errors.New("gc did not answer")
		_, err = w.send(send.Request{To: refinery})
		if err == nil || send.Refused(err) || !strings.Contains(err.Error(), "the city's roster did not read") {
			t.Errorf("%s, a roster that does not read: %v; want an error that is no refusal", what, err)
		}
		w.untouched(what + ", a roster that does not read")
	}
}

// What the caller asks is checked before anything is read: the witness takes
// mail, so its send is refused with the mail that reaches it, and a named agent
// pours no formula.
func TestValidate(t *testing.T) {
	for name, c := range map[string]struct {
		req  send.Request
		want string
	}{
		"no bead":                 {send.Request{To: pool, Reason: "r"}, "send needs <bead-id>"},
		"no target":               {send.Request{Bead: "tk-b", Reason: "r"}, "send needs --to"},
		"no reason":               {send.Request{Bead: "tk-b", To: pool}, "send needs --reason"},
		"the witness":             {send.Request{Bead: "tk-b", To: witness, Reason: "r"}, "gc mail send " + witness + " --notify -s '<what it must do>' -m 'tk-b: <what to do about it>'"},
		"a formula for an agent":  {send.Request{Bead: "tk-b", To: mechanik, Formula: "mol-x", Reason: "r"}, "takes no --on, --merge or --var"},
		"a merge for an agent":    {send.Request{Bead: "tk-b", To: refinery, Merge: "mr", Reason: "r"}, "takes no --on, --merge or --var"},
		"a var with no key value": {send.Request{Bead: "tk-b", To: pool, Vars: []string{"base_branch"}, Reason: "r"}, `--var "base_branch" is not <key>=<value>`},
		"a bare pool":             {send.Request{Bead: "tk-b", To: "polecat", Reason: "r"}, `--to "polecat" is neither a named agent`},
	} {
		if err := send.Validate(c.req); !send.Refused(err) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v; want a refusal naming %q", name, err, c.want)
		}
	}
	if err := send.Validate(send.Request{Bead: "tk-b", To: pool, Formula: "mol-x", Merge: "mr", Vars: []string{"k=v"}, Reason: "r"}); err != nil {
		t.Errorf("a full pool send: %v", err)
	}
}

// The send holds the bead's acceptance lock and its dispatch lock: one another
// call holds refuses or fails with nothing written, and names the run again.
func TestSendWaitsForNoOtherCallOnTheBead(t *testing.T) {
	w := newWorld(t)
	w.put(fake.Bead{ID: "tk-b"})
	dir, err := arm.LockDir(w.rt)
	if err != nil {
		t.Fatal(err)
	}
	release, _, err := beadlock.Take(dir, "accept", "tk-b", 1)
	if err != nil || release == nil {
		t.Fatalf("could not take the acceptance lock: %v", err)
	}
	if _, err := w.send(send.Request{To: pool}); !send.Refused(err) || !strings.Contains(err.Error(), "holds its acceptance lock") {
		t.Errorf("under an acceptance lock: %v; want a refusal", err)
	}
	release()
	release, _, err = beadlock.Take(dir, "dispatch", "tk-b", 1)
	if err != nil || release == nil {
		t.Fatalf("could not take the dispatch lock: %v", err)
	}
	defer release()
	if _, err := w.send(send.Request{To: pool}); err == nil || send.Refused(err) || !strings.Contains(err.Error(), "dispatch lock is held") || !strings.Contains(err.Error(), "gctk bead send tk-b") {
		t.Errorf("under a dispatch lock: %v; want an error that names the run again", err)
	}
	w.untouched("a locked send")
}

// A formula that hands its own subject on from a step of its run sends it from
// that run, which is none of the subject's earlier dispatch: the send reads past
// the run its session's current claim was poured under and arms the hand-off
// while the subject waits. A send from no run, from a step of another run, or
// with a claim this store does not hold reads the live run as a send made
// already, with nothing written. A claim gc does not read stops the send, with
// nothing written, since whether the live run is the caller's own cannot be
// told.
func TestSendReadsPastTheCallersOwnRun(t *testing.T) {
	for name, claim := range map[string]string{
		"no claim":                  "",
		"a claim of another run":    "tk-other-step",
		"a claim that is no step":   "tk-blk",
		"a claim outside the store": "tk-gone",
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.waiting(nil)
			w.liveRun("tk-b", "tk-conv", "mol-design-convoy", nil)
			w.put(fake.Bead{ID: "tk-other-step", Metadata: map[string]string{"gc.root_bead_id": "tk-other"}})
			w.rt.Claim = claim
			_, err := w.send(send.Request{To: refinery})
			if !send.Refused(err) || !strings.Contains(err.Error(), "sent already (live run tk-conv)") {
				t.Fatalf("%v; want the live run read as a send made already", err)
			}
			w.untouched(name)
		})
	}
	t.Run("a claim gc does not read", func(t *testing.T) {
		w := newWorld(t)
		w.waiting(nil)
		w.liveRun("tk-b", "tk-conv", "mol-design-convoy", nil)
		w.rt.ClaimErr = errors.New(`gc hook current did not read the claim (exit 1: gc hook current: loading session "tk-wisp-s": bead "tk-wisp-s": bead not found: not found: issue tk-wisp-s)`)
		_, err := w.send(send.Request{To: refinery})
		if err == nil || send.Refused(err) || !strings.Contains(err.Error(), "could not read the claim this send's session holds") {
			t.Fatalf("%v; want an error that names the claim's read, not a refusal", err)
		}
		w.untouched("a claim gc does not read")
	})

	w := newWorld(t)
	w.waiting(nil)
	w.liveRun("tk-b", "tk-conv", "mol-design-convoy", nil)
	w.rt.Claim = "tk-conv-step"
	out, err := w.send(send.Request{To: refinery})
	if err != nil || !strings.HasPrefix(out.How, "tk-b waits, so the arm sets it to be handed over: armed tk-b to be handed to "+refinery) {
		t.Fatalf("a send from the run's own step: %+v, %v; want the hand-off armed", out, err)
	}
	if got := w.meta("tk-b", "gc.dispatch_when_ready"); got != refinery {
		t.Errorf("armed for %q, want the refinery", got)
	}
}

// scoped is an empty store a gc bd command names by the flag the city's store
// for /rig/.beads takes, the rig's name.
func scoped() *fake.Store {
	s := fake.New()
	s.Scope = "--rig=gc-toolkit"
	return s
}
