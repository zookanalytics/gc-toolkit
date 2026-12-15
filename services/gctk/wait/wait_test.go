package wait

import (
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	rtfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

const pool = "gc-toolkit/gc-toolkit.polecat"

// world is a wait's surroundings: the rig's store, holding the blocker
// tk-blocker, the epic tk-epic with its member tk-member, and the unparented
// bead tk-new; another rig's store, holding ot-far; a city whose roster runs
// the rig's polecat pool; and one log of every write, script and arm, in order.
type world struct {
	t     *testing.T
	store *fake.Store
	other *fake.Store
	rt    *rtfake.Runtime
	w     *Waits

	mu   sync.Mutex
	log  []string
	arms []arm.Request

	armErr error
	gate   string
	// lockErr is the lock's answer, and onLock what changes in the store
	// before the lock is held, as a start holding it would change it.
	lockErr error
	onLock  func()
}

func newWorld(t *testing.T) *world {
	t.Helper()
	x := &world{t: t, store: fake.New(), other: fake.New(), gate: "tk-gate1"}
	x.store.Put(fake.Bead{ID: "tk-blocker", Title: "the blocker", Status: "open", IssueType: "task"})
	x.store.Put(fake.Bead{ID: "tk-epic", Title: "the epic", Status: "open", IssueType: "epic"})
	x.store.Put(fake.Bead{ID: "tk-member", Title: "a member", Status: "open", IssueType: "task",
		Edges: []gcbd.Edge{{Type: gcbd.EdgeParentChild, ID: "tk-epic"}}})
	x.store.Put(fake.Bead{ID: "tk-new", Title: "new work", Status: "open", IssueType: "task"})
	x.other.Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "open", IssueType: "task"})
	x.store.OnWrite = func(kind, id string, args []string) {
		x.add(strings.ToUpper(kind) + " " + id + " " + strings.Join(args, " "))
	}
	x.rt = &rtfake.Runtime{
		Roster: []gascity.Agent{{QualifiedName: pool, Name: "polecat", Dir: "gc-toolkit", Scope: "rig"}},
		RigList: []gascity.Rig{
			{Name: "gc-toolkit", Prefix: "tk", Path: "/rig"},
			{Name: "other", Prefix: "ot", Path: "/other"},
		},
	}
	x.rt.OnScript = func(c rtfake.Call) gascity.Result {
		x.add("SCRIPT " + c.Name + " " + strings.Join(c.Args, " "))
		return gascity.Result{Output: "filed\n" + x.gate}
	}
	x.w = &Waits{
		Ledger:  ledger.New(x.store),
		Runtime: x.rt,
		Rig:     "gc-toolkit",
		DB:      "/rig/.beads",
		Now:     func() time.Time { return time.Date(2026, 11, 29, 22, 0, 0, 0, time.UTC) },
		Elsewhere: func(rig, id string) (*ledger.Record, error) {
			if rig != "other" {
				t.Errorf("Elsewhere read rig %s, want other", rig)
			}
			rows, err := ledger.New(x.other).Find(ledger.ByID(id).WithClosed())
			if err != nil || len(rows) == 0 {
				return nil, err
			}
			return rows[0], nil
		},
	}
	x.w.Arm = func(req arm.Request) (string, error) {
		x.mu.Lock()
		x.arms = append(x.arms, req)
		x.mu.Unlock()
		x.add("ARM " + req.ID + " --target " + req.Target + " --on " + req.Formula)
		if x.armErr != nil {
			return "", x.armErr
		}
		return "armed " + req.ID, nil
	}
	x.w.Locked = func(id string, act func() error) error {
		if x.onLock != nil {
			x.onLock()
		}
		if x.lockErr != nil {
			return x.lockErr
		}
		x.add("LOCK " + id)
		defer x.add("UNLOCK " + id)
		return act()
	}
	return x
}

func (x *world) add(line string) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.log = append(x.log, strings.TrimSpace(line))
}

func (x *world) lines() []string {
	x.mu.Lock()
	defer x.mu.Unlock()
	return slices.Clone(x.log)
}

// index is the place of the first line that starts with prefix, -1 for none.
func (x *world) index(prefix string) int {
	return slices.IndexFunc(x.lines(), func(l string) bool { return strings.HasPrefix(l, prefix) })
}

func (x *world) row(id string) fake.Bead {
	r, _ := x.store.Row(id)
	return r
}

// put changes the row id as change says.
func (x *world) put(id string, change func(*fake.Bead)) {
	r := x.row(id)
	change(&r)
	x.store.Put(r)
}

func waitsOn(b fake.Bead, on string) bool {
	return slices.ContainsFunc(b.Edges, func(e gcbd.Edge) bool { return e.Type == gcbd.EdgeBlocks && e.ID == on })
}

func armed(id, target, formula string) func(*fake.Bead) {
	return func(b *fake.Bead) {
		if b.Metadata == nil {
			b.Metadata = map[string]string{}
		}
		b.Metadata["gc.dispatch_when_ready"] = target
		b.Metadata["gc.dispatch_when_ready_args"] = `["--on","` + formula + `"]`
		b.Metadata["gc.dispatch_when_ready_armed_at"] = "2026-11-29T21:00:00Z"
		b.Metadata["gc.dispatch_when_ready_armed_by"] = "test"
	}
}

// live pours a run of formula on bead whose load-context step is still open, in
// the shape assets/scripts/run-lib.fixture.json records a live run in: an input
// convoy that tracks the bead, the graph.v2 root poured over it, and the step.
func (x *world) live(bead, formula string) {
	x.store.Put(fake.Bead{ID: "tk-cv", Title: "input convoy for " + bead, Status: "open", IssueType: "convoy",
		Metadata: map[string]string{"gc.synthetic": "true"},
		Edges:    []gcbd.Edge{{Type: "tracks", ID: bead}}})
	x.store.Put(fake.Bead{ID: "tk-root", Title: formula, Status: "in_progress", IssueType: "task",
		Metadata: map[string]string{"gc.kind": "workflow", "gc.formula_contract": "graph.v2", "gc.formula_name": formula,
			"gc.input_convoy_id": "tk-cv", "gc.var.convoy_id": "tk-cv", "gc.var.issue": bead, "gc.session_name": "rig__polecat-1"}})
	x.store.Put(fake.Bead{ID: "tk-load", Title: "Load context", Status: "open", IssueType: "task",
		Metadata: map[string]string{"gc.root_bead_id": "tk-root", "gc.step_ref": formula + ".load-context"}})
}

// reacting pours a first reaction on bead in the shape the store records one
// in, sampled from a run of mol-first-reaction: an input convoy that tracks the
// bead, the graph.v2 root poured over it, which names no issue, and its steps,
// react and the runtime's workflow-finalize, with no load-context step. Its
// root sorts before the one live pours.
func (x *world) reacting(bead string) {
	x.store.Put(fake.Bead{ID: "tk-rcv", Title: "input convoy for " + bead, Status: "open", IssueType: "convoy",
		Metadata: map[string]string{"gc.synthetic": "true"},
		Edges:    []gcbd.Edge{{Type: "tracks", ID: bead}}})
	x.store.Put(fake.Bead{ID: "tk-react", Title: reactionFormula, Status: "in_progress", IssueType: "task",
		Metadata: map[string]string{"gc.kind": "workflow", "gc.formula_contract": "graph.v2", "gc.formula_name": reactionFormula,
			"gc.input_convoy_id": "tk-rcv", "gc.var.convoy_id": "tk-rcv"}})
	x.store.Put(fake.Bead{ID: "tk-react1", Title: "React once to the subject and dispose it", Status: "in_progress", IssueType: "task",
		Metadata: map[string]string{"gc.root_bead_id": "tk-react", "gc.step_id": reactionFormula + ".react", "gc.step_ref": reactionFormula + ".react"}})
	x.store.Put(fake.Bead{ID: "tk-react2", Title: "Finalize workflow", Status: "open", IssueType: "task",
		Metadata: map[string]string{"gc.kind": "workflow-finalize", "gc.root_bead_id": "tk-react",
			"gc.step_id": reactionFormula + ".workflow-finalize", "gc.step_ref": reactionFormula + ".workflow-finalize"}})
}

func (x *world) wait(req Request) (Waited, error) { return x.w.Wait(req) }

// bdBlocks has the store record a wait as bd records one: once a blocks edge
// onto an open bead lands, bd lists and marks the waiting bead blocked by it.
func (x *world) bdBlocks() {
	logged := x.store.OnWrite
	x.store.OnWrite = func(kind, id string, args []string) {
		logged(kind, id, args)
		if kind != "dep-add" || len(args) == 0 || !slices.Contains(args, gcbd.EdgeBlocks) {
			return
		}
		if on, ok := x.store.Row(args[0]); ok && on.Status != "closed" {
			x.store.List(id, args[0])
			x.store.Mark(id)
		}
	}
}

// writes is the log's writes, scripts and arms, without the lock's lines.
func (x *world) writes() []string {
	return slices.DeleteFunc(x.lines(), func(l string) bool {
		return strings.HasPrefix(l, "LOCK ") || strings.HasPrefix(l, "UNLOCK ")
	})
}

// refused runs req and requires a refusal that names want, with nothing
// written and nothing armed.
func (x *world) refused(req Request, want string) {
	x.t.Helper()
	_, err := x.wait(req)
	if !Refused(err) {
		x.t.Fatalf("Wait(%+v) = %v, want a refusal", req, err)
	}
	if !strings.Contains(err.Error(), want) {
		x.t.Errorf("refusal %q does not say %q", err, want)
	}
	if got := x.writes(); len(got) != 0 {
		x.t.Errorf("a refusal wrote %v", got)
	}
}

func TestStartArmsAMemberOnceItsWaitLands(t *testing.T) {
	x := newWorld(t)
	out, err := x.wait(Request{Bead: "tk-member", For: "tk-blocker", Then: Start})
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if !waitsOn(x.row("tk-member"), "tk-blocker") {
		t.Errorf("tk-member = %+v, want a blocks edge onto tk-blocker", x.row("tk-member"))
	}
	edge, armAt := x.index("DEP-ADD tk-member tk-blocker --type blocks"), x.index("ARM tk-member --target "+pool)
	if edge < 0 || armAt < edge {
		t.Errorf("order %v, want the wait, then the arm", x.lines())
	}
	if len(x.arms) != 1 || x.arms[0].Formula != "" || x.arms[0].Reason != "waits for tk-blocker" {
		t.Errorf("arms %+v, want one on the pool's default formula, for its wait", x.arms)
	}
	if want := "wait: tk-member waits on tk-blocker: it starts by itself on " + pool + " once tk-blocker closes"; out.Line(Request{Bead: "tk-member", For: "tk-blocker"}) != want {
		t.Errorf("line %q, want %q", out.Line(Request{Bead: "tk-member", For: "tk-blocker"}), want)
	}
}

func TestStartTakesARouteAFormulaAndAReason(t *testing.T) {
	x := newWorld(t)
	req := Request{Bead: "tk-member", For: "tk-blocker", Then: Start, Route: "gc-toolkit/other", Formula: "mol-x", Reason: "same passages"}
	if _, err := x.wait(req); err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if len(x.arms) != 1 || x.arms[0].Target != "gc-toolkit/other" || x.arms[0].Formula != "mol-x" || x.arms[0].Reason != "waits for tk-blocker: same passages" {
		t.Errorf("arms %+v", x.arms)
	}
}

// Intake admits PR-finishing work and a failure's tracker by their rows, and
// work the operator routed by the caller's word.
func TestStartFollowsIntake(t *testing.T) {
	for name, change := range map[string]func(*fake.Bead){
		"anchor":  func(b *fake.Bead) { b.Metadata = map[string]string{"anchor_bead": "tk-anchor"} },
		"tracker": func(b *fake.Bead) { b.Metadata = map[string]string{"failure_key": "test:TestX"} },
	} {
		t.Run(name, func(t *testing.T) {
			x := newWorld(t)
			x.put("tk-new", change)
			if _, err := x.wait(Request{Bead: "tk-new", For: "tk-blocker", Then: Start}); err != nil {
				t.Fatalf("Wait: %v", err)
			}
			if len(x.arms) != 1 {
				t.Errorf("arms %+v, want one", x.arms)
			}
		})
	}
	t.Run("operator-routed", func(t *testing.T) {
		x := newWorld(t)
		if _, err := x.wait(Request{Bead: "tk-new", For: "tk-blocker", Then: Start, OperatorRouted: true}); err != nil {
			t.Fatalf("Wait: %v", err)
		}
		if len(x.arms) != 1 {
			t.Errorf("arms %+v, want one", x.arms)
		}
	})
	t.Run("left for placement", func(t *testing.T) {
		x := newWorld(t)
		x.refused(Request{Bead: "tk-new", For: "tk-blocker", Then: Start},
			"To hold it for their placement while it waits on tk-blocker, run: gctk bead wait tk-new --for tk-blocker --then placement --db /rig/.beads.")
	})
}

// A start that intake leaves for placement, or that finds the bead held for
// placement, prints the placement to run instead whole, without the flags only
// a start takes, so the caller runs the call it prints, and that call holds the
// bead for placement while it waits.
func TestARefusedStartPrintsThePlacementToRun(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(*world)
		req   Request
		run   string
	}{
		{"left for placement", nil,
			Request{Bead: "tk-new", For: "tk-blocker", Then: Start, Route: "gc-toolkit/other", Formula: "mol-x", Reason: "same passages"},
			"run: gctk bead wait tk-new --for tk-blocker --then placement --reason 'same passages' --db /rig/.beads. Nothing was written"},
		{"held for placement", func(x *world) { x.put("tk-member", func(b *fake.Bead) { b.Labels = []string{"hold:mayor"} }) },
			Request{Bead: "tk-member", For: "tk-blocker", Then: Start, Route: "gc-toolkit/other", Formula: "mol-x", OperatorRouted: true, Reason: "same passages"},
			"run: gctk bead wait tk-member --for tk-blocker --then placement --reason 'same passages' --db /rig/.beads. Their placement then arms it"},
	} {
		t.Run(c.name, func(t *testing.T) {
			x := newWorld(t)
			if c.setup != nil {
				c.setup(x)
			}
			x.refused(c.req, c.run)
			printed := Request{Bead: c.req.Bead, For: c.req.For, Then: Placement, Reason: c.req.Reason}
			if !strings.Contains(c.run, printed.Command()+" --db /rig/.beads") {
				t.Fatalf("the printed call %q is not %q", c.run, printed.Command())
			}
			if _, err := x.wait(printed); err != nil {
				t.Fatalf("the printed placement: %v", err)
			}
			if r := x.row(c.req.Bead); !waitsOn(r, "tk-blocker") || !gascity.HasHold(r.Labels, gascity.HoldMayor) || len(x.arms) != 0 {
				t.Errorf("%s = %+v, arms %+v: want its wait and hold:mayor, and no arm", c.req.Bead, r, x.arms)
			}
		})
	}
}

// A bead a route, an assignee or an arm already sends takes the wait alone,
// and a run again writes nothing.
func TestStartOnWorkSentAlreadyWritesTheWaitAlone(t *testing.T) {
	for name, change := range map[string]func(*fake.Bead){
		"routed":   func(b *fake.Bead) { b.Metadata = map[string]string{"gc.routed_to": "gc-toolkit/gc-toolkit.refinery"} },
		"assigned": func(b *fake.Bead) { b.Assignee = "gc-toolkit/gc-toolkit.mechanik" },
		"armed":    armed("tk-new", pool, "mol-polecat-work"),
	} {
		t.Run(name, func(t *testing.T) {
			x := newWorld(t)
			x.put("tk-new", change)
			out, err := x.wait(Request{Bead: "tk-new", For: "tk-blocker", Then: Start})
			if err != nil {
				t.Fatalf("Wait: %v", err)
			}
			if !waitsOn(x.row("tk-new"), "tk-blocker") || len(x.arms) != 0 {
				t.Errorf("tk-new = %+v, arms %+v: want the wait and no arm", x.row("tk-new"), x.arms)
			}
			if out.Already || !strings.Contains(out.How, "sent already") {
				t.Errorf("out %+v, want it written and said sent already", out)
			}
			again, err := x.wait(Request{Bead: "tk-new", For: "tk-blocker", Then: Start})
			if err != nil || !again.Already {
				t.Errorf("run again = %+v, %v, want it in place already", again, err)
			}
			if n := len(x.store.EdgeWrites()); n != 1 {
				t.Errorf("%d edge writes, want the first run's alone", n)
			}
		})
	}
}

// A placement whose lift did not land leaves a bead armed for its work and
// still held for placement, and the deferred-dispatch start holds an armed bead
// that carries a hold label. A start or a close takes the wait alone there and
// leaves the arm and the hold as they are, and its line says that the
// operator's placement lifts the hold before the bead starts.
func TestAPlacementHoldOnAnArmedBeadWaitsForThePlacement(t *testing.T) {
	sent := "it is sent already (armed for " + pool + " on mol-polecat-work)"
	once := "it starts there once the operator's placement lifts its hold:mayor, which holds that arm, and tk-blocker closes"
	for _, c := range []struct {
		req Request
		how string
	}{
		{Request{Bead: "tk-member", For: "tk-blocker", Then: Start}, sent + ", so " + once},
		{Request{Bead: "tk-member", For: "tk-blocker", Then: Close, Brief: "x"}, sent + " and keeps that course, so no validating closer is set for it: " + once},
	} {
		t.Run(c.req.Then, func(t *testing.T) {
			x := newWorld(t)
			x.put("tk-member", armed("tk-member", pool, "mol-polecat-work"))
			x.put("tk-member", func(b *fake.Bead) { b.Labels = []string{"hold:mayor"} })
			out, err := x.wait(c.req)
			if err != nil {
				t.Fatalf("Wait: %v", err)
			}
			if out.How != c.how {
				t.Errorf("line %q, want %q", out.How, c.how)
			}
			r := x.row("tk-member")
			if !waitsOn(r, "tk-blocker") || !slices.Equal(r.Labels, []string{"hold:mayor"}) || r.Metadata["gc.dispatch_when_ready"] != pool || r.Notes != "" || len(x.arms) != 0 {
				t.Errorf("tk-member = %+v, arms %+v: want its wait, its hold and its arm as they were, and nothing more", r, x.arms)
			}
		})
	}
}

// A live run of mol-polecat-work still at load-context holds a bead that still
// waits, so a start takes the wait alone and a run again writes nothing.
func TestStartOnALivePolecatRunWritesTheWaitAlone(t *testing.T) {
	x := newWorld(t)
	x.live("tk-member", "mol-polecat-work")
	req := Request{Bead: "tk-member", For: "tk-blocker", Then: Start}
	out, err := x.wait(req)
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if !waitsOn(x.row("tk-member"), "tk-blocker") || len(x.arms) != 0 {
		t.Errorf("tk-member = %+v, arms %+v: want the wait and no arm", x.row("tk-member"), x.arms)
	}
	if !strings.Contains(out.How, "sent already (live run tk-root)") {
		t.Errorf("out %+v, want it said sent already by its live run", out)
	}
	if again, err := x.wait(req); err != nil || !again.Already {
		t.Errorf("run again = %+v, %v, want it in place already", again, err)
	}
}

// A first reaction triages the bead and works none of it, so a bead under a
// live one is neither sent nor begun, and each outcome applies as on a bead no
// run works. Beside a polecat's run past load-context, the bead's work has
// begun, and the line names that run.
func TestAFirstReactionBeginsNoWork(t *testing.T) {
	for _, c := range []struct {
		req  Request
		want string
	}{
		{Request{Bead: "tk-member", For: "tk-blocker", Then: Start},
			"it starts by itself on " + pool + " once tk-blocker closes"},
		{Request{Bead: "tk-new", For: "tk-blocker", Then: Placement},
			"it waits for the operator's placement, and their placement arms it while tk-blocker holds it, so it starts once they place it and tk-blocker closes"},
		{Request{Bead: "tk-new", For: "tk-blocker", Then: Close, Brief: "the blocker removes the flag"},
			"the validating closer checks it once tk-blocker closes, and closes it or asks a person"},
	} {
		t.Run(c.req.Then, func(t *testing.T) {
			x := newWorld(t)
			x.reacting(c.req.Bead)
			out, err := x.wait(c.req)
			if err != nil {
				t.Fatalf("Wait: %v", err)
			}
			got := x.row(c.req.Bead)
			if !waitsOn(got, "tk-blocker") || out.How != c.want {
				t.Errorf("%s = %+v, out %+v: want the wait, said %q", c.req.Bead, got, out, c.want)
			}
			switch c.req.Then {
			case Start:
				if len(x.arms) != 1 || x.arms[0].Target != pool || x.arms[0].Formula != "" {
					t.Errorf("arms %+v, want one on the pool's default formula", x.arms)
				}
			case Placement:
				if len(x.arms) != 0 || !slices.Contains(got.Labels, "hold:mayor") {
					t.Errorf("labels %v, arms %+v: want the hold and no arm", got.Labels, x.arms)
				}
			case Close:
				if len(x.arms) != 1 || x.arms[0].Formula != closer || !strings.Contains(got.Notes, "## Close brief (held on tk-blocker, ") {
					t.Errorf("notes %q, arms %+v: want the brief and the closer's arm", got.Notes, x.arms)
				}
			}
		})
	}
	t.Run("beside a polecat's run past load-context", func(t *testing.T) {
		x := newWorld(t)
		x.reacting("tk-new")
		x.live("tk-new", "mol-polecat-work")
		x.put("tk-load", func(b *fake.Bead) { b.Status = "closed" })
		out, err := x.wait(Request{Bead: "tk-new", For: "tk-blocker", Then: Start})
		if err != nil {
			t.Fatalf("Wait: %v", err)
		}
		if want := "its work has begun (workflow tk-root past load-context), and the wait does not stop it: "; !strings.HasPrefix(out.How, want) || len(x.arms) != 0 {
			t.Errorf("out %+v, arms %+v: want the wait alone, said to begin %q", out, x.arms, want)
		}
	})
}

// A live run of any other formula, such as mol-design-convoy, reads nothing of
// what holds the bead at load-context and would go on before the wait lands,
// so the wait refuses it with nothing written, whether or not the run has
// passed load-context. The refusal names both courses: stop the run and run
// again, which starts the stopped run's formula, or file the work again as a
// new bead that waits.
func TestALiveRunThatWouldNotWaitIsRefused(t *testing.T) {
	x := newWorld(t)
	x.live("tk-member", "mol-design-convoy")
	x.refused(Request{Bead: "tk-member", For: "tk-blocker", Then: Start},
		"tk-member has a live run, tk-root on mol-design-convoy, that would not wait for tk-blocker")
	x.refused(Request{Bead: "tk-member", For: "tk-blocker", Then: Start},
		"To stop that run and have tk-member wait, run: gctk bead takeaway tk-member '<why it stops>' --release --no-wait --db /rig/.beads && gctk bead wait tk-member --for tk-blocker --then start --on mol-design-convoy --db /rig/.beads.")
	x.refused(Request{Bead: "tk-member", For: "tk-blocker", Then: Start},
		"To leave that run be, file the work again as a new bead and make the new bead wait: gctk bead wait <the new bead> --for tk-blocker --then start --db /rig/.beads.")
	for _, c := range []struct {
		name, formula string
		past          bool
		req           Request
		again         string
	}{
		{"a start on its own formula", "mol-design-convoy", false, Request{Bead: "tk-member", For: "tk-blocker", Then: Start, Formula: "mol-x"},
			"gctk bead wait tk-member --for tk-blocker --then start --on mol-x --db"},
		{"a start over a closer's run", closer, false, Request{Bead: "tk-member", For: "tk-blocker", Then: Start},
			"gctk bead wait tk-member --for tk-blocker --then start --db"},
		{"a placement", "mol-design-convoy", false, Request{Bead: "tk-new", For: "tk-blocker", Then: Placement},
			"gctk bead wait tk-new --for tk-blocker --then placement --db"},
		{"a close", "mol-design-convoy", false, Request{Bead: "tk-new", For: "tk-blocker", Then: Close, Brief: "x"},
			"gctk bead wait tk-new --for tk-blocker --then close --brief 'x' --db"},
		{"a report run under way", "mol-polecat-report", true, Request{Bead: "tk-member", For: "tk-blocker", Then: Start, OperatorRouted: true, Formula: "mol-polecat-report"},
			"gctk bead wait tk-member --for tk-blocker --then start --on mol-polecat-report --operator-routed --db"},
	} {
		t.Run(c.name, func(t *testing.T) {
			x := newWorld(t)
			x.live(c.req.Bead, c.formula)
			if c.past {
				x.put("tk-load", func(b *fake.Bead) { b.Status = "closed" })
			}
			x.refused(c.req, "--release --no-wait --db /rig/.beads && "+c.again)
			x.refused(c.req, "make the new bead wait: gctk bead wait <the new bead> --for tk-blocker --then "+c.req.Then)
		})
	}
}

// A PR's review reads no wait and goes on, but what is left of its bead's
// course reads one: the landing order merges no PR whose bead a wait of its own
// holds (pr.KindWait). So a bead that owns a PR open on the record takes the
// wait alone under a live run of any formula, the review's among them, whether
// the PR is at the head the refinery validated or at a changed one, and the
// line says the run goes on.
func TestAPRUnderReviewTakesTheWaitAlone(t *testing.T) {
	for name, pr := range map[string]struct{ status, result string }{
		"at the validated head": {"blocked", "pull_request_pending"},
		"at a changed head":     {"open", "pull_request_head_changed"},
	} {
		for _, req := range []Request{
			{Bead: "tk-new", For: "tk-blocker", Then: Start},
			{Bead: "tk-new", For: "tk-blocker", Then: Close, Brief: "the blocker removes the flag"},
		} {
			t.Run(name+", "+req.Then, func(t *testing.T) {
				x := newWorld(t)
				x.put("tk-new", func(b *fake.Bead) {
					b.Status = pr.status
					b.Metadata = map[string]string{"merge_result": pr.result, "branch": "polecat/tk-new"}
				})
				x.live("tk-new", "mol-pr-review")
				before := x.row("tk-new").Notes
				out, err := x.wait(req)
				if err != nil {
					t.Fatalf("Wait: %v", err)
				}
				got := x.row("tk-new")
				if !waitsOn(got, "tk-blocker") || len(x.arms) != 0 || got.Notes != before || got.Status != pr.status {
					t.Errorf("tk-new = %+v, arms %+v: want the wait alone", got, x.arms)
				}
				if root, load := x.row("tk-root"), x.row("tk-load"); root.Status != "in_progress" || load.Status != "open" {
					t.Errorf("the review's root is %s and its step %s, want the run left as it was", root.Status, load.Status)
				}
				want := "its work has begun (carries branch), and the wait does not stop it or its live run tk-root on mol-pr-review, which goes on: until tk-blocker closes, the refinery does not take it up, its PR does not merge and bd refuses its close, though a landing the refinery has taken up already goes on"
				if out.How != want || out.Already {
					t.Errorf("out %+v, want it written and said %q", out, want)
				}
				if again, err := x.wait(req); err != nil || !again.Already {
					t.Errorf("run again = %+v, %v, want it in place already", again, err)
				}
			})
		}
	}
}

// A live run on a bead whose PR is no longer open on the record, such as one
// that closed unmerged, is refused as on a bead with no PR: nothing left of the
// bead's course would hold for the wait.
func TestALiveRunOnABeadWithNoOpenPRIsRefused(t *testing.T) {
	x := newWorld(t)
	x.put("tk-new", func(b *fake.Bead) {
		b.Status = "blocked"
		b.Metadata = map[string]string{"merge_result": "pull_request_closed_unmerged", "branch": "polecat/tk-new"}
	})
	x.live("tk-new", "mol-pr-review")
	x.refused(Request{Bead: "tk-new", For: "tk-blocker", Then: Start},
		"tk-new has a live run, tk-root on mol-pr-review, that would not wait for tk-blocker: only mol-polecat-work's first step holds a bead that still waits, and tk-new owns no PR open on the record, whose merge the wait would hold.")
}

// The whole wait is made under the bead's dispatch lock, armed or not: the lock
// is taken before the first read and released after the last write.
func TestTheWholeWaitIsMadeUnderTheBeadsLock(t *testing.T) {
	for name, c := range map[string]struct {
		formula string
		req     Request
	}{
		"an unarmed start": {"", Request{Bead: "tk-member", For: "tk-blocker", Then: Start}},
		"a start":          {"mol-polecat-work", Request{Bead: "tk-member", For: "tk-blocker", Then: Start}},
		"a closer's":       {closer, Request{Bead: "tk-member", For: "tk-blocker", Then: Close, Brief: "x"}},
		"a placement":      {"", Request{Bead: "tk-new", For: "tk-blocker", Then: Placement}},
		"a close":          {"", Request{Bead: "tk-new", For: "tk-blocker", Then: Close, Brief: "x"}},
	} {
		t.Run(name, func(t *testing.T) {
			x := newWorld(t)
			if c.formula != "" {
				x.put(c.req.Bead, armed(c.req.Bead, pool, c.formula))
			}
			x.store.OnFind = func(gcbd.Query) { x.add("FIND") }
			if _, err := x.wait(c.req); err != nil {
				t.Fatalf("Wait: %v", err)
			}
			got := x.lines()
			lock, unlock := x.index("LOCK "+c.req.Bead), x.index("UNLOCK "+c.req.Bead)
			if lock != 0 || unlock != len(got)-1 {
				t.Errorf("log %v: want the lock taken before the first read and released after the last write", got)
			}
		})
	}
}

// A start that holds the lock when the wait asks for it may send the bead on
// its earlier judgment. The wait's read, under the lock, finds the run it
// poured: a run that would not wait is refused, and a run of mol-polecat-work
// takes the wait alone. A lock the wait cannot take writes nothing.
func TestTheReadUnderTheLockFindsAStartThatSentTheBead(t *testing.T) {
	sent := func(x *world, formula string) func() {
		return func() {
			x.put("tk-member", func(b *fake.Bead) {
				for k := range b.Metadata {
					if strings.HasPrefix(k, "gc.dispatch_when_ready") {
						delete(b.Metadata, k)
					}
				}
			})
			x.live("tk-member", formula)
		}
	}
	req := Request{Bead: "tk-member", For: "tk-blocker", Then: Start}

	x := newWorld(t)
	x.put("tk-member", armed("tk-member", pool, "mol-design-convoy"))
	x.onLock = sent(x, "mol-design-convoy")
	x.refused(req, "tk-member has a live run, tk-root on mol-design-convoy, that would not wait for tk-blocker")

	x = newWorld(t)
	x.put("tk-member", armed("tk-member", pool, "mol-polecat-work"))
	x.onLock = sent(x, "mol-polecat-work")
	out, err := x.wait(req)
	if err != nil || !strings.Contains(out.How, "sent already (live run tk-root)") || len(x.arms) != 0 {
		t.Errorf("Wait = %+v, %v, arms %+v: want the wait alone on the run the start poured", out, err, x.arms)
	}

	x = newWorld(t)
	x.put("tk-member", armed("tk-member", pool, "mol-design-convoy"))
	x.lockErr = errors.New("tk-member's dispatch lock is held by pid 7, so a start is sending it; nothing was written, and the call can run again once it finishes")
	if _, err := x.wait(req); err == nil || !strings.Contains(err.Error(), "held by pid 7") || !strings.Contains(err.Error(), "finishes: gctk bead wait tk-member --for tk-blocker --then start") {
		t.Errorf("Wait = %v, want the lock's holder and the run again", err)
	}
	if got := x.writes(); len(got) != 0 {
		t.Errorf("a lock not taken wrote %v", got)
	}
}

// The wait takes the dispatch lock the start takes: a pass that runs while the
// wait holds it leaves the bead, which nothing sends before its wait lands.
func TestAPassWhileTheWaitHoldsTheLockLeavesTheBead(t *testing.T) {
	x := newWorld(t)
	x.put("tk-member", armed("tk-member", pool, "mol-design-convoy"))
	x.store.MakeReady("tk-member")
	a := &arm.Arms{Ledger: x.w.Ledger, Runtime: x.rt, Locks: t.TempDir(), Now: time.Now, Actor: "test", Wait: 50 * time.Millisecond}
	var act arm.Act
	x.w.Locked = func(id string, write func() error) error {
		return a.Locked(id, func() error {
			_, _ = a.StartArmed(arm.StartOptions{}, func(l arm.Line) {
				if l.ID == id {
					act = l.Start
				}
			})
			return write()
		})
	}
	if _, err := x.wait(Request{Bead: "tk-member", For: "tk-blocker", Then: Start}); err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if act.Action != arm.ActLeave || act.Case != "locked" || len(x.rt.Slings()) != 0 {
		t.Errorf("the pass did %+v and slung %v, want the bead left locked", act, x.rt.Slings())
	}
	if !waitsOn(x.row("tk-member"), "tk-blocker") {
		t.Errorf("tk-member = %+v, want its wait", x.row("tk-member"))
	}
}

// A start that takes the lock as soon as a close wait releases it, on a bead
// armed for its closer whose new blocker has closed already, sends the closer
// with the wait's brief in the bead's notes.
func TestAStartAfterACloseWaitReadsItsNewBrief(t *testing.T) {
	x := newWorld(t)
	x.put("tk-new", armed("tk-new", pool, closer))
	x.put("tk-new", func(b *fake.Bead) { b.Notes = "## Close brief (held on tk-old, 2026-11-29T20:00:00Z)\nold check" })
	x.put("tk-blocker", func(b *fake.Bead) { b.Status = "closed"; b.ClosedAt = "2026-11-29T21:00:00Z" })
	x.store.MakeReady("tk-new")
	a := &arm.Arms{Ledger: x.w.Ledger, Runtime: x.rt, Locks: t.TempDir(), Actor: "test", Now: time.Now, Wait: 50 * time.Millisecond}
	seen := ""
	x.rt.OnSling = func(s gascity.Sling) gascity.SlingResult {
		seen = x.row(s.Bead).Notes
		return gascity.SlingResult{}
	}
	x.w.Locked = func(id string, act func() error) error {
		if err := a.Locked(id, act); err != nil {
			return err
		}
		_, err := a.StartArmed(arm.StartOptions{}, func(arm.Line) {})
		return err
	}
	if _, err := x.wait(Request{Bead: "tk-new", For: "tk-blocker", Then: Close, Brief: "new check"}); err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if len(x.rt.Slings()) != 1 || !strings.HasSuffix(seen, "## Close brief (held on tk-blocker, 2026-11-29T22:00:00Z)\nnew check") {
		t.Errorf("slings %v, the closer read %q: want it sent once, with the wait's brief as the latest", x.rt.Slings(), seen)
	}
}

// An arm tried while a wait is being made on the same bead waits for its lock,
// so it cannot land between the wait's read and its writes: the bead the wait
// holds for placement carries no arm.
func TestAnArmTriedWhileAWaitIsMadeWaitsForIt(t *testing.T) {
	x := newWorld(t)
	a := &arm.Arms{Ledger: x.w.Ledger, Runtime: x.rt, Locks: t.TempDir(), Actor: "test", Now: time.Now, Wait: 50 * time.Millisecond}
	x.w.Locked = a.Locked
	var armErr error
	tried := false
	// The wait reads the bead it waits on once it has read the bead itself.
	x.store.OnFind = func(q gcbd.Query) {
		if tried || !slices.Equal(q.IDs, []string{"tk-blocker"}) {
			return
		}
		tried = true
		_, armErr = a.Arm(arm.Request{ID: "tk-new", Target: pool, Formula: "mol-design-convoy", Reason: "another caller"})
	}
	if _, err := x.wait(Request{Bead: "tk-new", For: "tk-blocker", Then: Placement}); err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if !tried || armErr == nil || !strings.Contains(armErr.Error(), "dispatch lock is held") {
		t.Errorf("tried %v, the arm = %v: want it refused while the wait held the lock", tried, armErr)
	}
	got := x.row("tk-new")
	if _, armed := got.Metadata["gc.dispatch_when_ready"]; armed || !slices.Contains(got.Labels, "hold:mayor") {
		t.Errorf("tk-new = %+v, want it held for placement with no arm", got)
	}
}

// A dispatch pass that judged an armed bead ready before the wait was written,
// and takes the bead's lock after the wait has released it, reads what holds
// the bead again under the lock, so it sends nothing and the arm stays.
func TestAPassThatJudgedTheBeadReadyBeforeItsWaitSendsNothing(t *testing.T) {
	x := newWorld(t)
	x.bdBlocks()
	x.put("tk-member", armed("tk-member", pool, "mol-design-convoy"))
	x.store.MakeReady("tk-member")
	a := &arm.Arms{Ledger: x.w.Ledger, Runtime: x.rt, Locks: t.TempDir(), Actor: "test", Wait: 50 * time.Millisecond}
	x.w.Locked = a.Locked
	// The pass reads the clock as it begins, then again before each start,
	// once it has read what holds every armed bead, so the wait lands between
	// that read and the start's lock.
	reads := 0
	a.Now = func() time.Time {
		if reads++; reads == 2 {
			if _, err := x.wait(Request{Bead: "tk-member", For: "tk-blocker", Then: Start}); err != nil {
				t.Fatalf("Wait: %v", err)
			}
		}
		return time.Now()
	}
	var act arm.Act
	if _, err := a.StartArmed(arm.StartOptions{}, func(l arm.Line) { act = l.Start }); err != nil {
		t.Fatalf("StartArmed: %v", err)
	}
	if !waitsOn(x.row("tk-member"), "tk-blocker") {
		t.Fatalf("tk-member = %+v, want its wait", x.row("tk-member"))
	}
	if len(x.rt.Slings()) != 0 || act.Action != arm.ActHold || !strings.Contains(act.Why, "which a read after this pass listed it found") {
		t.Errorf("the pass did %+v and slung %v, want the bead held by the read under its lock", act, x.rt.Slings())
	}
	if _, ok := x.row("tk-member").Metadata["gc.dispatch_when_ready"]; !ok {
		t.Errorf("tk-member = %+v, want its arm kept", x.row("tk-member"))
	}
}

func TestPlacementHoldsTheBeadWithItsWait(t *testing.T) {
	x := newWorld(t)
	out, err := x.wait(Request{Bead: "tk-new", For: "tk-blocker", Then: Placement, Reason: "it needs the blocker's API"})
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	got := x.row("tk-new")
	if !waitsOn(got, "tk-blocker") || !slices.Contains(got.Labels, "hold:mayor") {
		t.Errorf("tk-new = %+v, want its wait and hold:mayor", got)
	}
	edge, hold := x.index("DEP-ADD tk-new"), x.index("UPDATE tk-new --add-label hold:mayor")
	if edge < 0 || hold < edge {
		t.Errorf("order %v, want the wait, then the hold", x.lines())
	}
	if l := x.lines()[hold]; !strings.Contains(l, "--append-notes Held for placement at 2026-11-29T22:00:00Z: waits for tk-blocker: it needs the blocker's API.") {
		t.Errorf("the hold %q carries no note in the same write", l)
	}
	if len(x.arms) != 0 || !strings.Contains(out.How, "operator's placement") {
		t.Errorf("arms %+v, out %+v", x.arms, out)
	}
}

// Work intake admits is never held for placement, so a placement that would hold
// it is refused, and one that finds it held already takes the wait alone.
func TestPlacementRefusesWorkIntakeAdmits(t *testing.T) {
	for name, c := range map[string]struct {
		bead   string
		change func(*fake.Bead)
		saying string
	}{
		"member":  {"tk-member", nil, "intake admits tk-member, a member of tk-epic"},
		"anchor":  {"tk-new", func(b *fake.Bead) { b.Metadata = map[string]string{"anchor_bead": "tk-anchor"} }, "PR-finishing work of tk-anchor"},
		"tracker": {"tk-new", func(b *fake.Bead) { b.Metadata = map[string]string{"failure_key": "test:TestX"} }, "the tracker of test:TestX"},
	} {
		t.Run(name, func(t *testing.T) {
			x := newWorld(t)
			if c.change != nil {
				x.put(c.bead, c.change)
			}
			x.refused(Request{Bead: c.bead, For: "tk-blocker", Then: Placement}, c.saying)
		})
	}
	t.Run("held already", func(t *testing.T) {
		x := newWorld(t)
		x.put("tk-member", func(b *fake.Bead) { b.Labels = []string{"hold:mayor"} })
		if _, err := x.wait(Request{Bead: "tk-member", For: "tk-blocker", Then: Placement}); err != nil {
			t.Fatalf("Wait: %v", err)
		}
		if !waitsOn(x.row("tk-member"), "tk-blocker") || x.index("UPDATE") >= 0 {
			t.Errorf("writes %v, want the wait alone", x.lines())
		}
	})
}

func TestPlacementKeepsAHoldInAnySpelling(t *testing.T) {
	x := newWorld(t)
	x.put("tk-new", func(b *fake.Bead) { b.Labels = []string{"Hold:Mayor"} })
	if _, err := x.wait(Request{Bead: "tk-new", For: "tk-blocker", Then: Placement}); err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if x.index("UPDATE") >= 0 {
		t.Errorf("writes %v, want the wait alone", x.lines())
	}
}

func TestCloseWritesTheWaitTheBriefTheCloserAndTheLift(t *testing.T) {
	x := newWorld(t)
	x.put("tk-new", func(b *fake.Bead) { b.Labels = []string{"hold:mayor", "Hold:Mayor"} })
	req := Request{Bead: "tk-new", For: "tk-blocker", Then: Close, Brief: "the blocker removes the flag; check it is gone"}
	out, err := x.wait(req)
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	brief, edge, armAt, lift := x.index("UPDATE tk-new --append-notes ## Close brief (held on tk-blocker, 2026-11-29T22:00:00Z)"),
		x.index("DEP-ADD tk-new tk-blocker"), x.index("ARM tk-new --target "+pool+" --on mol-validate-close"), x.index("UPDATE tk-new --remove-label")
	if edge < 0 || brief < edge || armAt < brief || lift < armAt {
		t.Errorf("order %v, want the wait, the brief, the closer's arm, then the lift", x.lines())
	}
	if l := x.lines()[lift]; !strings.Contains(l, "--remove-label hold:mayor") || !strings.Contains(l, "--remove-label Hold:Mayor") {
		t.Errorf("the lift %q leaves a spelling of the hold", l)
	}
	if !strings.Contains(x.lines()[brief], "the blocker removes the flag; check it is gone") {
		t.Errorf("the brief %q leaves out the caller's text", x.lines()[brief])
	}
	if !strings.Contains(out.How, "validating closer checks it once tk-blocker closes") {
		t.Errorf("out %+v", out)
	}
	// A run again after the arm landed writes no second brief.
	x.put("tk-new", armed("tk-new", pool, "mol-validate-close"))
	again, err := x.wait(req)
	if err != nil || !again.Already {
		t.Errorf("run again = %+v, %v, want it in place already", again, err)
	}
	if n := len(x.arms); n != 1 {
		t.Errorf("%d arms, want the first run's alone", n)
	}
}

// A bead armed for its closer that comes to wait on more work takes that work's
// brief as its latest, since the closer checks the latest, and no second arm.
func TestASecondCloseWaitWritesItsOwnBrief(t *testing.T) {
	x := newWorld(t)
	x.store.Put(fake.Bead{ID: "tk-second", Title: "more work", Status: "open", IssueType: "task"})
	if _, err := x.wait(Request{Bead: "tk-new", For: "tk-blocker", Then: Close, Brief: "the blocker removes the flag"}); err != nil {
		t.Fatalf("first wait: %v", err)
	}
	x.put("tk-new", armed("tk-new", pool, "mol-validate-close"))
	out, err := x.wait(Request{Bead: "tk-new", For: "tk-second", Then: Close, Brief: "the second removes the other flag"})
	if err != nil || out.Already {
		t.Fatalf("second wait = %+v, %v, want it written", out, err)
	}
	notes := x.row("tk-new").Notes
	if !strings.HasSuffix(notes, "## Close brief (held on tk-second, 2026-11-29T22:00:00Z)\nthe second removes the other flag") {
		t.Errorf("notes %q, want the second wait's brief as the latest", notes)
	}
	if !waitsOn(x.row("tk-new"), "tk-second") || len(x.arms) != 1 {
		t.Errorf("tk-new = %+v, arms %+v, want the second wait and the first run's arm alone", x.row("tk-new"), x.arms)
	}
}

// A stop at the closer's arm is finished by a run again, which finds its brief
// the latest and writes it no second time.
func TestARunAgainAfterAStopAtTheCloserWritesNoSecondBrief(t *testing.T) {
	x := newWorld(t)
	x.armErr = errors.New("refused: simulated")
	req := Request{Bead: "tk-new", For: "tk-blocker", Then: Close, Brief: "the blocker removes the flag"}
	if _, err := x.wait(req); err == nil || Refused(err) {
		t.Fatalf("Wait = %v, want a failed arm", err)
	}
	x.armErr = nil
	if _, err := x.wait(req); err != nil {
		t.Fatalf("run again: %v", err)
	}
	if n := strings.Count(x.row("tk-new").Notes, "## Close brief ("); n != 1 || len(x.arms) != 2 {
		t.Errorf("%d briefs and arms %+v, want one brief and the arm tried twice", n, x.arms)
	}
}

// A rig whose roster names no polecat pool, such as the city's own, gives a
// start with no route and a closer nowhere to go, so the wait writes nothing.
func TestNoPolecatPoolWritesNothing(t *testing.T) {
	for _, req := range []Request{
		{Bead: "tk-member", For: "tk-blocker", Then: Start},
		{Bead: "tk-new", For: "tk-blocker", Then: Close, Brief: "the blocker removes the flag"},
	} {
		t.Run(req.Then, func(t *testing.T) {
			x := newWorld(t)
			x.rt.Roster = nil
			_, err := x.wait(req)
			if err == nil || Refused(err) || !strings.Contains(err.Error(), "Nothing was written") {
				t.Fatalf("Wait = %v, want a failure that wrote nothing", err)
			}
			if got := x.writes(); len(got) != 0 {
				t.Errorf("wrote %v", got)
			}
		})
	}
}

// A stop after the wait, before the arm, is finished by a run again, which
// writes the wait no second time.
func TestARunAgainFinishesAStopAtTheArm(t *testing.T) {
	x := newWorld(t)
	x.armErr = errors.New("refused: simulated")
	req := Request{Bead: "tk-member", For: "tk-blocker", Then: Start}
	if _, err := x.wait(req); err == nil || Refused(err) || !strings.Contains(err.Error(), "Run again once the cause is fixed: gctk bead wait tk-member --for tk-blocker --then start --db /rig/.beads") {
		t.Fatalf("Wait = %v, want a failed arm that names the run again", err)
	}
	x.armErr = nil
	if _, err := x.wait(req); err != nil {
		t.Fatalf("run again: %v", err)
	}
	if n := len(x.store.EdgeWrites()); n != 1 || len(x.arms) != 2 {
		t.Errorf("%d edge writes and arms %+v, want one wait and the arm tried twice", n, x.arms)
	}
}

// A bead in another store is waited on through a human gate in the bead's own
// store, and the outcome applies against the gate.
func TestABlockerInAnotherStoreWaitsThroughAHumanGate(t *testing.T) {
	x := newWorld(t)
	out, err := x.wait(Request{Bead: "tk-member", For: "ot-far", Then: Start})
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	gate, armAt := x.index("SCRIPT human-gate.sh --subject tk-member --key waits-for-ot-far --message Clear once ot-far closes in other, so tk-member can start"), x.index("ARM tk-member")
	if gate < 0 || armAt < gate {
		t.Errorf("order %v, want the gate, then the arm", x.lines())
	}
	if !strings.Contains(x.lines()[gate], `"far work", which rig other's store holds`) {
		t.Errorf("the gate %q does not name the far bead's title and rig", x.lines()[gate])
	}
	if len(x.store.EdgeWrites()) != 0 {
		t.Errorf("edge writes %v, want none into another store", x.store.EdgeWrites())
	}
	if out.Gate != "tk-gate1" || !strings.Contains(out.Line(Request{Bead: "tk-member", For: "ot-far"}), "tk-gate1, the human gate that stands in for ot-far") {
		t.Errorf("out %+v", out)
	}
}

func TestCloseOnABlockerInAnotherStoreBriefsTheGate(t *testing.T) {
	x := newWorld(t)
	if _, err := x.wait(Request{Bead: "tk-new", For: "ot-far", Then: Close, Brief: "the far fix lands"}); err != nil {
		t.Fatalf("Wait: %v", err)
	}
	brief := x.index("UPDATE tk-new --append-notes ## Close brief (held on tk-gate1, 2026-11-29T22:00:00Z)")
	if brief < 0 || !strings.Contains(x.lines()[brief], "tk-gate1 asks a person to clear it once ot-far closes in other's store.") {
		t.Errorf("writes %v, want a brief held on the gate that names the far bead", x.lines())
	}
}

// Work that has begun keeps its course under start and close: the wait is
// written alone, with no arm, brief, hold or lift, and the line says what the
// wait holds of it and that its work goes on. A run again writes nothing.
func TestWorkThatHasBegunTakesTheWaitAlone(t *testing.T) {
	for name, c := range map[string]struct {
		change func(*world)
		why    string
	}{
		"claimed": {func(x *world) {
			x.put("tk-new", func(b *fake.Bead) { b.Status = "in_progress"; b.Assignee = "rig/polecat-1" })
		}, "status in_progress"},
		"hooked": {func(x *world) { x.put("tk-new", func(b *fake.Bead) { b.Status = "hooked" }) }, "status hooked"},
		"on a branch": {func(x *world) {
			x.put("tk-new", func(b *fake.Bead) { b.Metadata = map[string]string{"branch": "polecat/tk-new"} })
		}, "carries branch"},
		"a PR's anchor": {func(x *world) {
			x.put("tk-new", func(b *fake.Bead) {
				b.Status = "blocked"
				b.Metadata = map[string]string{"merge_result": "pull_request_pending", "branch": "polecat/tk-new"}
			})
		}, "carries branch"},
		"sent back": {func(x *world) {
			x.put("tk-new", func(b *fake.Bead) { b.Metadata = map[string]string{"rejection_reason": "conflicts"} })
		}, "carries rejection_reason"},
		"a polecat's run past load-context": {func(x *world) {
			x.live("tk-new", "mol-polecat-work")
			x.put("tk-load", func(b *fake.Bead) { b.Status = "closed" })
		}, "workflow tk-root past load-context"},
	} {
		for _, req := range []Request{
			{Bead: "tk-new", For: "tk-blocker", Then: Start},
			{Bead: "tk-new", For: "tk-blocker", Then: Close, Brief: "the blocker removes the flag"},
		} {
			t.Run(name+", "+req.Then, func(t *testing.T) {
				x := newWorld(t)
				x.put("tk-new", func(b *fake.Bead) { b.Labels = []string{"hold:mayor"} })
				c.change(x)
				before := x.row("tk-new").Notes
				out, err := x.wait(req)
				if err != nil {
					t.Fatalf("Wait: %v", err)
				}
				got := x.row("tk-new")
				if !waitsOn(got, "tk-blocker") || len(x.arms) != 0 || got.Notes != before || !slices.Contains(got.Labels, "hold:mayor") {
					t.Errorf("tk-new = %+v, arms %+v: want the wait alone", got, x.arms)
				}
				want := "its work has begun (" + c.why + "), and the wait does not stop it: until tk-blocker closes, the refinery does not take it up, its PR does not merge and bd refuses its close, though a landing the refinery has taken up already goes on"
				if out.How != want || out.Already {
					t.Errorf("out %+v, want it written and said %q", out, want)
				}
				if again, err := x.wait(req); err != nil || !again.Already {
					t.Errorf("run again = %+v, %v, want it in place already", again, err)
				}
				if n := len(x.store.EdgeWrites()); n != 1 {
					t.Errorf("%d edge writes, want the first run's alone", n)
				}
			})
		}
	}
}

// A bead at a status set on purpose, such as deferred, keeps it under start and
// close: the wait is written alone, and the line says what it holds.
func TestABeadAtAStatusSetOnPurposeTakesTheWaitAlone(t *testing.T) {
	for _, req := range []Request{
		{Bead: "tk-member", For: "tk-blocker", Then: Start},
		{Bead: "tk-member", For: "tk-blocker", Then: Close, Brief: "x"},
	} {
		t.Run(req.Then, func(t *testing.T) {
			x := newWorld(t)
			x.put("tk-member", func(b *fake.Bead) { b.Status = "deferred" })
			out, err := x.wait(req)
			if err != nil {
				t.Fatalf("Wait: %v", err)
			}
			if !waitsOn(x.row("tk-member"), "tk-blocker") || len(x.arms) != 0 || x.row("tk-member").Notes != "" {
				t.Errorf("tk-member = %+v, arms %+v: want the wait alone", x.row("tk-member"), x.arms)
			}
			if want := "it is deferred, a status set on purpose, which it keeps, so nothing more is set on it: until tk-blocker closes, bd refuses its close, and the wait holds it once it is open again"; out.How != want {
				t.Errorf("out %+v, want %q", out, want)
			}
		})
	}
}

// A close on a bead a route, an assignee, an arm for work or a polecat's live
// run sends already keeps that course: the wait is written alone, with no brief
// and no validating closer, and the line names where it starts.
func TestCloseOnABeadSentAlreadyWritesTheWaitAlone(t *testing.T) {
	for name, c := range map[string]struct {
		change func(*world)
		sent   string
	}{
		"routed": {func(x *world) {
			x.put("tk-new", func(b *fake.Bead) { b.Metadata = map[string]string{"gc.routed_to": "gc-toolkit/gc-toolkit.refinery"} })
		}, "routed to gc-toolkit/gc-toolkit.refinery"},
		"assigned":   {func(x *world) { x.put("tk-new", func(b *fake.Bead) { b.Assignee = "gc-toolkit/gc-toolkit.mechanik" }) }, "assigned to gc-toolkit/gc-toolkit.mechanik"},
		"armed":      {func(x *world) { x.put("tk-new", armed("tk-new", pool, "mol-polecat-work")) }, "armed for " + pool + " on mol-polecat-work"},
		"a live run": {func(x *world) { x.live("tk-new", "mol-polecat-work") }, "live run tk-root"},
	} {
		t.Run(name, func(t *testing.T) {
			x := newWorld(t)
			c.change(x)
			req := Request{Bead: "tk-new", For: "tk-blocker", Then: Close, Brief: "the blocker removes the flag"}
			out, err := x.wait(req)
			if err != nil {
				t.Fatalf("Wait: %v", err)
			}
			if !waitsOn(x.row("tk-new"), "tk-blocker") || len(x.arms) != 0 || strings.Contains(x.row("tk-new").Notes, "## Close brief") {
				t.Errorf("tk-new = %+v, arms %+v: want the wait alone", x.row("tk-new"), x.arms)
			}
			if want := "it is sent already (" + c.sent + ") and keeps that course, so no validating closer is set for it: it starts there once tk-blocker closes"; out.How != want {
				t.Errorf("out %+v, want %q", out, want)
			}
			if again, err := x.wait(req); err != nil || !again.Already {
				t.Errorf("run again = %+v, %v, want it in place already", again, err)
			}
		})
	}
}

// Work that has begun and waits on a bead in another store waits through the
// human gate, and the line names the gate as what it waits for.
func TestWorkThatHasBegunWaitsOnAnotherStoreThroughAHumanGate(t *testing.T) {
	x := newWorld(t)
	x.put("tk-new", func(b *fake.Bead) { b.Status = "in_progress" })
	out, err := x.wait(Request{Bead: "tk-new", For: "ot-far", Then: Close, Brief: "x"})
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if x.index("SCRIPT human-gate.sh --subject tk-new --key waits-for-ot-far") < 0 || len(x.arms) != 0 || x.row("tk-new").Notes != "" {
		t.Errorf("writes %v, arms %+v: want the gate alone", x.lines(), x.arms)
	}
	if !strings.Contains(out.How, "until a person clears tk-gate1, which they do once ot-far closes in rig other, the refinery does not take it up") {
		t.Errorf("out %+v", out)
	}
}

func TestRefusals(t *testing.T) {
	for _, c := range []struct {
		name   string
		setup  func(*world)
		req    Request
		saying string
	}{
		{"self", nil, Request{Bead: "tk-new", For: "tk-new", Then: Start}, "cannot wait on itself"},
		{"outcome", nil, Request{Bead: "tk-new", For: "tk-blocker", Then: "later"}, "is not an outcome"},
		{"close without a brief", nil, Request{Bead: "tk-new", For: "tk-blocker", Then: Close}, "--then close needs --brief"},
		{"a brief without close", nil, Request{Bead: "tk-new", For: "tk-blocker", Then: Start, Brief: "x"}, "only --then close"},
		{"a route without start", nil, Request{Bead: "tk-new", For: "tk-blocker", Then: Placement, Route: "gc-toolkit/x"}, "starts nothing"},
		{"a bare route", nil, Request{Bead: "tk-member", For: "tk-blocker", Then: Start, Route: "polecat"}, "not rig-qualified"},
		{"closed", func(x *world) { x.put("tk-new", func(b *fake.Bead) { b.Status = "closed" }) },
			Request{Bead: "tk-new", For: "tk-blocker", Then: Placement}, "is closed"},
		{"pinned", func(x *world) { x.put("tk-new", func(b *fake.Bead) { b.Status = "pinned" }) },
			Request{Bead: "tk-new", For: "tk-blocker", Then: Start}, "bd holds no pinned bead on a wait"},
		{"deferred, then placement", func(x *world) { x.put("tk-new", func(b *fake.Bead) { b.Status = "deferred" }) },
			Request{Bead: "tk-new", For: "tk-blocker", Then: Placement}, "tk-new is deferred, a status set on purpose, so it is not waiting for the operator's placement. Run --then start"},
		{"begun, then placement", func(x *world) { x.put("tk-new", func(b *fake.Bead) { b.Status = "in_progress" }) },
			Request{Bead: "tk-new", For: "tk-blocker", Then: Placement}, "tk-new's work has begun (status in_progress), so no placement is left for the operator. Run --then start to have it wait on tk-blocker while its work goes on, or stop that work first, then run again: gctk bead takeaway tk-new '<why it stops>' --release --no-wait --db /rig/.beads && gctk bead wait tk-new --for tk-blocker --then placement --db /rig/.beads"},
		{"no such blocker", nil, Request{Bead: "tk-new", For: "tk-nothing", Then: Placement}, "holds no bead tk-nothing"},
		{"its parent", nil, Request{Bead: "tk-member", For: "tk-epic", Then: Start}, "is tk-member's parent"},
		{"its member", nil, Request{Bead: "tk-epic", For: "tk-member", Then: Placement}, "is a member of tk-epic"},
		{"another edge", func(x *world) {
			x.put("tk-new", func(b *fake.Bead) { b.Edges = []gcbd.Edge{{Type: "tracks", ID: "tk-blocker"}} })
		}, Request{Bead: "tk-new", For: "tk-blocker", Then: Placement}, "gc bd dep remove tk-new tk-blocker --db /rig/.beads"},
		{"held, then start", func(x *world) { x.put("tk-member", func(b *fake.Bead) { b.Labels = []string{"hold:mayor"} }) },
			Request{Bead: "tk-member", For: "tk-blocker", Then: Start}, "held for the operator's placement"},
		{"armed for the closer, then start", func(x *world) { x.put("tk-member", armed("tk-member", pool, "mol-validate-close")) },
			Request{Bead: "tk-member", For: "tk-blocker", Then: Start}, "gctk bead disarm tk-member --db /rig/.beads"},
		{"armed for the closer, then placement", func(x *world) { x.put("tk-new", armed("tk-new", pool, "mol-validate-close")) },
			Request{Bead: "tk-new", For: "tk-blocker", Then: Placement}, "disarm it, then run again: gctk bead disarm tk-new --db /rig/.beads --reason 'waits for the operator'\\''s placement instead' && gctk bead wait tk-new --for tk-blocker --then placement --db /rig/.beads"},
		{"sent, then placement", func(x *world) {
			x.put("tk-new", func(b *fake.Bead) { b.Metadata = map[string]string{"gc.routed_to": "gc-toolkit/x"} })
		}, Request{Bead: "tk-new", For: "tk-blocker", Then: Placement}, "sent already (routed to gc-toolkit/x), so no placement is left for the operator. Run --then start to have it wait on tk-blocker there, or stop it first, then run again: gctk bead takeaway tk-new '<why it stops>' --release --no-wait --db /rig/.beads && gctk bead wait tk-new --for tk-blocker --then placement --db /rig/.beads"},
		{"an arm that does not decode, then start", func(x *world) {
			x.put("tk-member", armed("tk-member", pool, "mol-polecat-work"))
			x.put("tk-member", func(b *fake.Bead) { b.Metadata["gc.dispatch_when_ready_args"] = "not-json" })
		}, Request{Bead: "tk-member", For: "tk-blocker", Then: Start}, "an arm the deferred-dispatch order cannot read (its sling arguments \"not-json\" do not decode"},
		{"a closer's arm with no arm time, then close", func(x *world) {
			x.put("tk-new", armed("tk-new", pool, "mol-validate-close"))
			x.put("tk-new", func(b *fake.Bead) { delete(b.Metadata, "gc.dispatch_when_ready_armed_at") })
		}, Request{Bead: "tk-new", For: "tk-blocker", Then: Close, Brief: "x"}, "it records no arm time, which the token on its pours is made from), so that order sends nothing on it. Disarm it, then run again: gctk bead disarm tk-new --db /rig/.beads"},
		{"a far prefix no rig has", nil, Request{Bead: "tk-new", For: "zz-far", Then: Placement}, "names no rig the city has"},
		{"a far bead its store lacks", nil, Request{Bead: "tk-new", For: "ot-none", Then: Placement}, "rig other's store holds no bead ot-none"},
	} {
		t.Run(c.name, func(t *testing.T) {
			x := newWorld(t)
			if c.setup != nil {
				c.setup(x)
			}
			x.refused(c.req, c.saying)
		})
	}
}

// An epic's members are its work, so the start never sends an epic, on a
// closer's arm too, and each outcome is refused with nothing written: work the
// operator routed, a Delivery intake admits as a member, and an epic held for
// placement included. The refusal names the park that holds its members.
func TestAnEpicTakesNoOutcome(t *testing.T) {
	for _, c := range []struct {
		name string
		held bool
		req  Request
	}{
		{"start, routed by the operator", false, Request{Bead: "tk-epic", For: "tk-blocker", Then: Start, OperatorRouted: true}},
		{"start, on a Delivery", false, Request{Bead: "tk-delivery", For: "tk-blocker", Then: Start}},
		{"placement", false, Request{Bead: "tk-epic", For: "tk-blocker", Then: Placement}},
		{"close, held for placement", true, Request{Bead: "tk-epic", For: "tk-blocker", Then: Close, Brief: "x"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			x := newWorld(t)
			x.store.Put(fake.Bead{ID: "tk-delivery", Title: "a Delivery", Status: "open", IssueType: "epic",
				Edges: []gcbd.Edge{{Type: gcbd.EdgeParentChild, ID: "tk-epic"}}})
			if c.held {
				x.put(c.req.Bead, func(b *fake.Bead) { b.Labels = []string{"hold:mayor"} })
			}
			x.refused(c.req, c.req.Bead+" is an epic, whose members are its work")
			x.refused(c.req, "gctk bead park "+c.req.Bead+" --waiting-on tk-blocker --db /rig/.beads")
		})
	}
}

// A wait edge the bead already carries into another store holds nothing, and
// the arm refuses such a bead, so the wait refuses it before its first write.
func TestAWaitEdgeIntoAnotherStoreIsRefusedFirst(t *testing.T) {
	x := newWorld(t)
	x.put("tk-member", func(b *fake.Bead) { b.Edges = append(b.Edges, gcbd.Edge{Type: gcbd.EdgeBlocks, ID: "ot-far"}) })
	x.refused(Request{Bead: "tk-member", For: "tk-blocker", Then: Start}, "gc bd dep remove tk-member ot-far")
}

// A relates-to link between the two goes before the wait, since bd keeps one
// edge per pair of beads.
func TestARelatesToLinkMakesWayForTheWait(t *testing.T) {
	x := newWorld(t)
	x.put("tk-new", func(b *fake.Bead) { b.Edges = []gcbd.Edge{{Type: gcbd.EdgeRelatesTo, ID: "tk-blocker"}} })
	if _, err := x.wait(Request{Bead: "tk-new", For: "tk-blocker", Then: Placement}); err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if !waitsOn(x.row("tk-new"), "tk-blocker") {
		t.Errorf("tk-new = %+v, want the wait in place of the link", x.row("tk-new"))
	}
}

// A blocker that has landed already holds nothing, so the outcome applies at
// once and the line says so.
func TestABlockerClosedAlreadyIsSaid(t *testing.T) {
	x := newWorld(t)
	x.put("tk-blocker", func(b *fake.Bead) { b.Status = "closed" })
	out, err := x.wait(Request{Bead: "tk-member", For: "tk-blocker", Then: Start})
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if !strings.Contains(out.How, "tk-blocker, closed already, no longer holds it") {
		t.Errorf("out %+v", out)
	}
}

// A bead in another store that has landed already holds nothing to wait on, so
// no gate asks a person to clear one, and the outcome applies at once.
func TestABlockerInAnotherStoreClosedAlreadyTakesNoGate(t *testing.T) {
	x := newWorld(t)
	x.other.Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "closed", IssueType: "task"})
	out, err := x.wait(Request{Bead: "tk-member", For: "ot-far", Then: Start})
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if x.index("SCRIPT human-gate.sh") >= 0 || len(x.store.EdgeWrites()) != 0 {
		t.Errorf("writes %v, want no gate and no edge", x.lines())
	}
	if len(x.arms) != 1 || out.Gate != "" || !strings.Contains(out.How, "ot-far, closed already, no longer holds it") {
		t.Errorf("arms %+v, out %+v", x.arms, out)
	}
}

// fileGates has the runtime's human-gate.sh write what its create writes, `gc bd
// gate create --type=human --blocks <subject> --await-id <key>`: an open human
// gate under the key, and the subject's blocks edge onto it.
func (x *world) fileGates() {
	x.rt.OnScript = func(c rtfake.Call) gascity.Result {
		x.add("SCRIPT " + c.Name + " " + strings.Join(c.Args, " "))
		x.store.Put(fake.Bead{ID: x.gate, Title: "Clear once ot-far closes", Status: "open", IssueType: "gate", AwaitType: "human", AwaitID: "waits-for-ot-far"})
		if err := x.w.Ledger.AddBlocker(c.Args[1], x.gate); err != nil {
			x.t.Fatalf("the gate's blocks edge: %v", err)
		}
		return gascity.Result{Output: "filed\n" + x.gate}
	}
}

// A run again after the bead in another store closed finds the gate an earlier
// run filed, which still holds the bead, and names it, so its line does not say
// nothing holds the bead.
func TestARunAgainAfterTheOtherStoresBeadClosedNamesTheGateFiledBefore(t *testing.T) {
	x := newWorld(t)
	x.bdBlocks()
	x.fileGates()
	req := Request{Bead: "tk-member", For: "ot-far", Then: Start}
	x.armErr = errors.New("the arm did not land")
	if _, err := x.wait(req); err == nil {
		t.Fatal("the first run's arm landed, want its failure")
	}
	x.other.Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "closed", IssueType: "task"})
	x.armErr = nil
	out, err := x.wait(req)
	if err != nil {
		t.Fatalf("Wait again: %v", err)
	}
	if out.Gate != x.gate || !strings.Contains(out.How, "once a person clears tk-gate1, which they can do now, since ot-far has closed in rig other") {
		t.Errorf("out %+v, want the gate the first run filed, which a person can clear now", out)
	}
	if n := strings.Count(strings.Join(x.lines(), "\n"), "SCRIPT human-gate.sh"); n != 1 || len(x.arms) != 2 {
		t.Errorf("gate filings %d, arms %+v, want one filing and an arm tried by each run", n, x.arms)
	}
}

// A close run again after the bead in another store closed keeps the brief the
// first run held on the gate, and writes no second one.
func TestACloseRunAgainAfterTheOtherStoresBeadClosedKeepsItsBrief(t *testing.T) {
	x := newWorld(t)
	x.bdBlocks()
	x.fileGates()
	req := Request{Bead: "tk-new", For: "ot-far", Then: Close, Brief: "the far fix lands"}
	x.armErr = errors.New("the arm did not land")
	if _, err := x.wait(req); err == nil {
		t.Fatal("the first run's arm landed, want its failure")
	}
	x.other.Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "closed", IssueType: "task"})
	x.armErr = nil
	out, err := x.wait(req)
	if err != nil {
		t.Fatalf("Wait again: %v", err)
	}
	if n := strings.Count(x.row("tk-new").Notes, "## Close brief (held on tk-gate1, "); n != 1 || strings.Contains(x.row("tk-new").Notes, "held on ot-far") {
		t.Errorf("notes %q, want the one brief held on the gate", x.row("tk-new").Notes)
	}
	if out.Gate != x.gate || len(x.arms) != 2 || x.arms[1].Formula != closer {
		t.Errorf("out %+v, arms %+v, want the gate and the closer's arm tried by each run", out, x.arms)
	}
}
