package wait

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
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
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr"
	"github.com/zookanalytics/gc-toolkit/services/gctk/reaction"
	"github.com/zookanalytics/gc-toolkit/services/gctk/takeaway"
	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
)

const pool = "gc-toolkit/gc-toolkit.polecat"

// unnamed and named open each command the wait prints: the scripts directory
// it hands the command, as a skill names it when the wait was handed none, and
// as the wait was handed it.
const (
	unnamed = `GCTK_SCRIPTS_DIR="$(gc <binding> scripts-dir)" `
	named   = `GCTK_SCRIPTS_DIR='/pack/scripts' `
)

// world is a wait's surroundings: the rig's store, holding the blocker
// tk-blocker, the epic tk-epic with its member tk-member, and the unparented
// bead tk-new; another rig's store at /other, holding ot-far, whose closed bead
// carrying provides:<id> meets the rig's store's cross-repository dependency
// on <id> as bd's resolver meets it; a city whose roster runs the rig's polecat
// pool, whose default formula is mol-polecat-work; the arm over the rig's
// store, whose admission and writes the wait asks; and one log of every write,
// the other store's marked OTHER, script and arm, in order.
type world struct {
	t     *testing.T
	store *fake.Store
	other *fake.Store
	rt    *rtfake.Runtime
	a     *arm.Arms
	w     *Waits

	mu   sync.Mutex
	log  []string
	arms []arm.Request

	armErr error
	// lockErr is the lock's answer, and onLock what changes in the store
	// before the lock is held, as a start holding it would change it.
	lockErr error
	onLock  func()
}

func newWorld(t *testing.T) *world {
	t.Helper()
	x := &world{t: t, store: scoped(), other: fake.New()}
	x.store.Put(fake.Bead{ID: "tk-blocker", Title: "the blocker", Status: "open", IssueType: "task"})
	x.store.Put(fake.Bead{ID: "tk-epic", Title: "the epic", Status: "open", IssueType: "epic"})
	x.store.Put(fake.Bead{ID: "tk-member", Title: "a member", Status: "open", IssueType: "task",
		Edges: []gcbd.Edge{{Type: gcbd.EdgeParentChild, ID: "tk-epic"}}})
	x.store.Put(fake.Bead{ID: "tk-new", Title: "new work", Status: "open", IssueType: "task"})
	x.other.Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "open", IssueType: "task"})
	x.store.OnWrite = func(kind, id string, args []string) {
		x.add(strings.ToUpper(kind) + " " + id + " " + strings.Join(args, " "))
	}
	x.other.OnWrite = func(kind, id string, args []string) {
		x.add("OTHER " + strings.ToUpper(kind) + " " + id + " " + strings.Join(args, " "))
	}
	x.store.Met = func(e gcbd.External, path string) bool {
		if e.Project != "other" || path != "/other" {
			return false
		}
		b, ok := x.other.Row(e.Capability)
		return ok && b.Status == "closed" && slices.Contains(b.Labels, e.ProvidesLabel())
	}
	x.rt = &rtfake.Runtime{
		Roster: []gascity.Agent{{QualifiedName: pool, Name: "polecat", Dir: "gc-toolkit", Scope: "rig"}, {QualifiedName: "gc-toolkit.mechanik", Name: "mechanik", Scope: "city"}},
		RigList: []gascity.Rig{
			{Name: "gc-toolkit", Prefix: "tk", Path: "/rig"},
			{Name: "other", Prefix: "ot", Path: "/other"},
		},
		Formulas: map[string]string{pool: "mol-polecat-work", "gc-toolkit/other": "mol-other"},
	}
	x.rt.OnScript = func(c rtfake.Call) gascity.Result {
		x.add("SCRIPT " + c.Name + " " + strings.Join(c.Args, " "))
		return gascity.Result{}
	}
	now := func() time.Time { return time.Date(2026, 11, 29, 22, 0, 0, 0, time.UTC) }
	x.a = &arm.Arms{Ledger: ledger.New(x.store), Runtime: x.rt, Locks: t.TempDir(), Now: now, Actor: "the-test"}
	x.w = &Waits{
		Ledger:  ledger.New(x.store),
		Runtime: x.rt,
		Admit:   x.a.Admit,
		Judge:   x.a.DryStart,
		Rig:     "gc-toolkit",
		DB:      "/rig/.beads",
		Now:     now,
		Elsewhere: func(r gascity.Rig) *ledger.Ledger {
			if r.Name != "other" || r.Store() != "/other/.beads" {
				t.Errorf("Elsewhere opened rig %s at %s, want other at /other/.beads", r.Name, r.Store())
			}
			return ledger.New(x.other)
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
		return x.a.ArmLocked(req)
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
// The step carries the work gate's mark, work_gate, when gated says its formula
// gives it one, as the pour copies a step's metadata table onto its bead.
func (x *world) live(bead, formula string, gated bool) {
	x.store.Put(fake.Bead{ID: "tk-cv", Title: "input convoy for " + bead, Status: "open", IssueType: "convoy",
		Metadata: map[string]string{"gc.synthetic": "true"},
		Edges:    []gcbd.Edge{{Type: "tracks", ID: bead}}})
	x.store.Put(fake.Bead{ID: "tk-root", Title: formula, Status: "in_progress", IssueType: "task",
		Metadata: map[string]string{"gc.kind": "workflow", "gc.formula_contract": "graph.v2", "gc.formula_name": formula,
			"gc.input_convoy_id": "tk-cv", "gc.var.convoy_id": "tk-cv", "gc.var.issue": bead, "gc.session_name": "rig__polecat-1"}})
	load := map[string]string{"gc.root_bead_id": "tk-root", "gc.step_ref": formula + ".load-context"}
	if gated {
		load["work_gate"] = "true"
	}
	x.store.Put(fake.Bead{ID: "tk-load", Title: "Load context", Status: "open", IssueType: "task", Metadata: load})
}

// reacting pours a first reaction on bead in the shape the store records one
// in, sampled from a run of mol-first-reaction: an input convoy that tracks the
// bead, the graph.v2 root poured over it, which names no issue, and its steps,
// react, which carries the first reaction's mark, and the runtime's
// workflow-finalize, with no load-context step. Its root sorts before the one
// live pours.
func (x *world) reacting(bead string) {
	const formula = "mol-first-reaction"
	x.store.Put(fake.Bead{ID: "tk-rcv", Title: "input convoy for " + bead, Status: "open", IssueType: "convoy",
		Metadata: map[string]string{"gc.synthetic": "true"},
		Edges:    []gcbd.Edge{{Type: "tracks", ID: bead}}})
	x.store.Put(fake.Bead{ID: "tk-react", Title: formula, Status: "in_progress", IssueType: "task",
		Metadata: map[string]string{"gc.kind": "workflow", "gc.formula_contract": "graph.v2", "gc.formula_name": formula,
			"gc.input_convoy_id": "tk-rcv", "gc.var.convoy_id": "tk-rcv"}})
	x.store.Put(fake.Bead{ID: "tk-react1", Title: "React once to the subject and dispose it", Status: "in_progress", IssueType: "task",
		Metadata: map[string]string{"gc.root_bead_id": "tk-react", "gc.step_id": formula + ".react", "gc.step_ref": formula + ".react",
			"first_reaction": "true"}})
	x.store.Put(fake.Bead{ID: "tk-react2", Title: "Finalize workflow", Status: "open", IssueType: "task",
		Metadata: map[string]string{"gc.kind": "workflow-finalize", "gc.root_bead_id": "tk-react",
			"gc.step_id": formula + ".workflow-finalize", "gc.step_ref": formula + ".workflow-finalize"}})
}

func (x *world) wait(req Request) (Waited, error) { return x.w.Wait(req) }

// bdBlocks has the store record a wait as bd records one: once a blocks edge
// onto an open bead lands, bd lists and marks the waiting bead blocked by it,
// beside each open bead it waits on already.
func (x *world) bdBlocks() {
	logged := x.store.OnWrite
	listed := map[string][]string{}
	x.store.OnWrite = func(kind, id string, args []string) {
		logged(kind, id, args)
		if kind != "dep-add" || len(args) == 0 || !slices.Contains(args, gcbd.EdgeBlocks) {
			return
		}
		if on, ok := x.store.Row(args[0]); ok && on.Status != "closed" {
			listed[id] = append(listed[id], args[0])
			x.store.List(id, listed[id]...)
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
	if want := "armed tk-member for " + pool + " on mol-polecat-work"; !strings.Contains(out.Line(Request{Bead: "tk-member", For: "tk-blocker"}), want) {
		t.Errorf("line %q, want the arm's own answer, %q", out.Line(Request{Bead: "tk-member", For: "tk-blocker"}), want)
	}
	if got := x.row("tk-member").Metadata["gc.dispatch_when_ready"]; got != pool {
		t.Errorf("tk-member is armed for %q, want %s", got, pool)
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
			"To hold it for their placement while it waits on tk-blocker, run: "+unnamed+"gctk bead wait tk-new --for tk-blocker --then placement --db /rig/.beads.")
	})
}

// A start that intake leaves for placement prints the placement to run instead
// whole, without the flags only a start takes, so the caller runs the call it
// prints, and that call holds the bead for placement while it waits.
func TestARefusedStartPrintsThePlacementToRun(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(*world)
		req   Request
		run   string
	}{
		{"left for placement", nil,
			Request{Bead: "tk-new", For: "tk-blocker", Then: Start, Route: "gc-toolkit/other", Formula: "mol-x", Reason: "same passages"},
			"run: " + unnamed + "gctk bead wait tk-new --for tk-blocker --then placement --reason 'same passages' --db /rig/.beads. Nothing was written"},
	} {
		t.Run(c.name, func(t *testing.T) {
			x := newWorld(t)
			if c.setup != nil {
				c.setup(x)
			}
			x.refused(c.req, c.run)
			printed := Request{Bead: c.req.Bead, For: c.req.For, Then: Placement, Reason: c.req.Reason}
			if !strings.Contains(c.run, unnamed+printed.Command()+" --db /rig/.beads") {
				t.Fatalf("the printed call %q is not %q", c.run, unnamed+printed.Command())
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

// A bead a route, a claim or an arm already sends keeps that course: the arm
// refuses another arm, or its own arm stands, so the wait is written alone, the
// line gives the arm's answer, and a run again writes nothing.
func TestStartOnWorkSentAlreadyWritesTheWaitAlone(t *testing.T) {
	for name, c := range map[string]struct {
		change func(*fake.Bead)
		says   string
	}{
		"routed": {func(b *fake.Bead) { b.Metadata = map[string]string{"gc.routed_to": "gc-toolkit/gc-toolkit.refinery"} },
			`the arm refuses a start: tk-new is dispatched already (status open, routed to "gc-toolkit/gc-toolkit.refinery")`},
		"claimed": {func(b *fake.Bead) { b.Status, b.Assignee = "in_progress", "gc-toolkit/polecat-1" },
			"the arm refuses a start: tk-new is dispatched already (status in_progress"},
		"armed": {armed("tk-new", pool, "mol-polecat-work"),
			"tk-new is already armed for " + pool + " on mol-polecat-work, so nothing was written"},
		"armed for its closer": {armed("tk-new", pool, reaction.Closer),
			"the arm refuses a start: tk-new is already armed for " + pool + " on " + reaction.Closer + ". Disarm it first if you mean to change where it goes"},
	} {
		t.Run(name, func(t *testing.T) {
			x := newWorld(t)
			x.put("tk-new", c.change)
			out, err := x.wait(Request{Bead: "tk-new", For: "tk-blocker", Then: Start})
			if err != nil {
				t.Fatalf("Wait: %v", err)
			}
			if !waitsOn(x.row("tk-new"), "tk-blocker") || len(x.arms) != 0 {
				t.Errorf("tk-new = %+v, arms %+v: want the wait and no arm", x.row("tk-new"), x.arms)
			}
			if out.Already || !strings.Contains(out.How, c.says) {
				t.Errorf("out %+v, want it written and said %q", out, c.says)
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
// still held for placement, which its placement run again finishes
// (place.Place). Start, placement and close give it one answer: each writes the
// wait, refuses nothing, and leaves the arm and the hold as they are. Start gets
// the arm's answer that the same arm stands, close the arm's refusal of a
// closer beside the arm for its work, and placement keeps the hold it carries.
func TestAPlacementHoldOnAnArmedBeadGetsOneAnswer(t *testing.T) {
	for _, c := range []struct {
		req  Request
		says string
	}{
		{Request{Bead: "tk-member", For: "tk-blocker", Then: Start}, "tk-member is already armed for " + pool + " on mol-polecat-work, so nothing was written"},
		{Request{Bead: "tk-member", For: "tk-blocker", Then: Placement}, "it carries hold:mayor already"},
		{Request{Bead: "tk-member", For: "tk-blocker", Then: Close, Brief: "x"}, "the arm refuses its validating closer: tk-member is already armed for " + pool + " on mol-polecat-work"},
	} {
		t.Run(c.req.Then, func(t *testing.T) {
			x := newWorld(t)
			x.put("tk-member", armed("tk-member", pool, "mol-polecat-work"))
			x.put("tk-member", func(b *fake.Bead) { b.Labels = []string{"hold:mayor"} })
			out, err := x.wait(c.req)
			if err != nil {
				t.Fatalf("Wait: %v", err)
			}
			if !strings.Contains(out.How, c.says) {
				t.Errorf("line %q, want it to say %q", out.How, c.says)
			}
			r := x.row("tk-member")
			if !waitsOn(r, "tk-blocker") || !slices.Equal(r.Labels, []string{"hold:mayor"}) || r.Metadata["gc.dispatch_when_ready"] != pool || r.Notes != "" || len(x.arms) != 0 {
				t.Errorf("tk-member = %+v, arms %+v: want its wait, its hold and its arm as they were, and nothing more", r, x.arms)
			}
		})
	}
}

// runFormulas is the formulas the tests of a live run pour it on: the pack's
// two build formulas, its design convoy and a formula the pack does not ship.
// A run's own steps say whether it takes a wait, so the tests give each run
// the work gate's mark or not whatever its formula's name.
var runFormulas = []string{"mol-polecat-work", "mol-polecat-research-first", "mol-design-convoy", "mol-from-another-pack"}

// A live run with a step that carries the work gate's mark sends the bead
// already, and its gate holds a bead that still waits, so a start takes the
// wait alone, at load-context or past it, whatever the run's formula, and a run
// again writes nothing.
func TestStartOnALiveRunThatRunsTheWorkGateWritesTheWaitAlone(t *testing.T) {
	for _, formula := range runFormulas {
		for _, past := range []bool{false, true} {
			name := formula + " at load-context"
			if past {
				name = formula + " past load-context"
			}
			t.Run(name, func(t *testing.T) {
				x := newWorld(t)
				x.live("tk-member", formula, true)
				if past {
					x.put("tk-load", func(b *fake.Bead) { b.Status = "closed" })
				}
				req := Request{Bead: "tk-member", For: "tk-blocker", Then: Start}
				out, err := x.wait(req)
				if err != nil {
					t.Fatalf("Wait: %v", err)
				}
				if !waitsOn(x.row("tk-member"), "tk-blocker") || len(x.arms) != 0 {
					t.Errorf("tk-member = %+v, arms %+v: want the wait and no arm", x.row("tk-member"), x.arms)
				}
				if want := "its live run tk-root works it on " + formula; !strings.Contains(out.How, want) {
					t.Errorf("out %+v, want it said sent already by its live run: %q", out, want)
				}
				if again, err := x.wait(req); err != nil || !again.Already {
					t.Errorf("run again = %+v, %v, want it in place already", again, err)
				}
			})
		}
	}
}

// A live run with no step that carries the work gate's mark would not wait, so
// on a bead that owns no PR open on the record a start is refused and nothing
// is written, whatever the run's formula: a run of the pack's build formula
// poured without the mark is refused as a design convoy's is.
func TestStartOnALiveRunWithNoWorkGateIsRefused(t *testing.T) {
	for _, formula := range runFormulas {
		t.Run(formula, func(t *testing.T) {
			x := newWorld(t)
			x.live("tk-member", formula, false)
			x.refused(Request{Bead: "tk-member", For: "tk-blocker", Then: Start},
				"tk-member has a live run, tk-root on "+formula+", that would not wait for tk-blocker: no step of it carries work_gate")
		})
	}
}

// A first reaction triages the bead and works none of it, so a bead under a
// live one is neither sent nor begun, and each outcome applies as on a bead no
// run works. Beside a polecat's live run, that run sends the bead, and the line
// names it. waits tells a first reaction from work (waits.WorkOf), and its
// tests cross the formulas with the mark.
func TestAFirstReactionBeginsNoWork(t *testing.T) {
	for _, c := range []struct {
		req  Request
		want string
	}{
		{Request{Bead: "tk-member", For: "tk-blocker", Then: Start},
			"armed tk-member for " + pool + " on mol-polecat-work"},
		{Request{Bead: "tk-new", For: "tk-blocker", Then: Placement},
			"it is held for the operator's placement (hold:mayor)"},
		{Request{Bead: "tk-new", For: "tk-blocker", Then: Close, Brief: "the blocker removes the flag"},
			"armed tk-new for " + pool + " on " + reaction.Closer},
	} {
		t.Run(c.req.Then, func(t *testing.T) {
			x := newWorld(t)
			x.reacting(c.req.Bead)
			out, err := x.wait(c.req)
			if err != nil {
				t.Fatalf("Wait: %v", err)
			}
			got := x.row(c.req.Bead)
			if !waitsOn(got, "tk-blocker") || !strings.Contains(out.How, c.want) {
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
				if len(x.arms) != 1 || x.arms[0].Formula != reaction.Closer || !strings.Contains(got.Notes, "## Close brief (held on tk-blocker, ") {
					t.Errorf("notes %q, arms %+v: want the brief and the closer's arm", got.Notes, x.arms)
				}
			}
		})
	}
	t.Run("beside a polecat's run past load-context", func(t *testing.T) {
		x := newWorld(t)
		x.reacting("tk-new")
		x.live("tk-new", "mol-polecat-work", true)
		x.put("tk-load", func(b *fake.Bead) { b.Status = "closed" })
		out, err := x.wait(Request{Bead: "tk-new", For: "tk-blocker", Then: Start})
		if err != nil {
			t.Fatalf("Wait: %v", err)
		}
		if want := "its live run tk-root works it on mol-polecat-work"; !strings.Contains(out.How, want) || len(x.arms) != 0 {
			t.Errorf("out %+v, arms %+v: want the wait alone, said %q", out, x.arms, want)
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
	x.w.Scripts = "/pack/scripts"
	x.live("tk-member", "mol-design-convoy", false)
	x.refused(Request{Bead: "tk-member", For: "tk-blocker", Then: Start},
		"tk-member has a live run, tk-root on mol-design-convoy, that would not wait for tk-blocker")
	x.refused(Request{Bead: "tk-member", For: "tk-blocker", Then: Start},
		"To stop that run and have tk-member wait, run: "+named+"gctk bead takeaway tk-member '<why it stops>' --release --no-wait --db /rig/.beads && "+named+"gctk bead wait tk-member --for tk-blocker --then start --on mol-design-convoy --db /rig/.beads.")
	x.refused(Request{Bead: "tk-member", For: "tk-blocker", Then: Start},
		"To leave that run be, file the work again as a new bead and make the new bead wait: "+named+"gctk bead wait <the new bead> --for tk-blocker --then start --on mol-design-convoy --db /rig/.beads.")
	for _, c := range []struct {
		name, formula string
		past          bool
		req           Request
		again         string
	}{
		{"a start on its own formula", "mol-design-convoy", false, Request{Bead: "tk-member", For: "tk-blocker", Then: Start, Formula: "mol-x"},
			"gctk bead wait tk-member --for tk-blocker --then start --on mol-x --db"},
		{"a start over a validating closer's run", reaction.Closer, false, Request{Bead: "tk-member", For: "tk-blocker", Then: Start},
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
			x.live(c.req.Bead, c.formula, false)
			if strings.HasPrefix(c.name, "a start over a validating closer's run") {
				x.put("tk-load", func(b *fake.Bead) { b.Metadata["validating_closer"] = "true" })
			}
			if c.past {
				x.put("tk-load", func(b *fake.Bead) { b.Status = "closed" })
			}
			x.refused(c.req, "--release --no-wait --db /rig/.beads && "+unnamed+c.again)
			x.refused(c.req, "make the new bead wait: "+unnamed+"gctk bead wait <the new bead> --for tk-blocker --then "+c.req.Then)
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
				x.live("tk-new", "mol-pr-review", false)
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
				for _, want := range []string{"owns a pull request (merge_result=" + pr.result + ")", ". Its live run tk-root on mol-pr-review goes on, since this command stops no run"} {
					if !strings.Contains(out.How, want) || out.Already {
						t.Errorf("out %+v, want it written and said %q", out, want)
					}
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
	x.live("tk-new", "mol-pr-review", false)
	x.refused(Request{Bead: "tk-new", For: "tk-blocker", Then: Start},
		"tk-new has a live run, tk-root on mol-pr-review, that would not wait for tk-blocker: no step of it carries work_gate, the mark of the step that ends a run on a bead that still waits, and tk-new owns no PR open on the record, whose merge the wait would hold.")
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
		"a closer's":       {reaction.Closer, Request{Bead: "tk-member", For: "tk-blocker", Then: Close, Brief: "x"}},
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
// poured: a run with no step that runs the work gate is refused, and a run with
// one takes the wait alone. A lock the wait cannot take writes nothing.
func TestTheReadUnderTheLockFindsAStartThatSentTheBead(t *testing.T) {
	sent := func(x *world, formula string, gated bool) func() {
		return func() {
			x.put("tk-member", func(b *fake.Bead) {
				for k := range b.Metadata {
					if strings.HasPrefix(k, "gc.dispatch_when_ready") {
						delete(b.Metadata, k)
					}
				}
			})
			x.live("tk-member", formula, gated)
		}
	}
	req := Request{Bead: "tk-member", For: "tk-blocker", Then: Start}

	x := newWorld(t)
	x.put("tk-member", armed("tk-member", pool, "mol-design-convoy"))
	x.onLock = sent(x, "mol-design-convoy", false)
	x.refused(req, "tk-member has a live run, tk-root on mol-design-convoy, that would not wait for tk-blocker")

	x = newWorld(t)
	x.put("tk-member", armed("tk-member", pool, "mol-polecat-work"))
	x.onLock = sent(x, "mol-polecat-work", true)
	out, err := x.wait(req)
	if err != nil || !strings.Contains(out.How, "its live run tk-root works it on mol-polecat-work") || len(x.arms) != 0 {
		t.Errorf("Wait = %+v, %v, arms %+v: want the wait alone on the run the start poured", out, err, x.arms)
	}

	x = newWorld(t)
	x.put("tk-member", armed("tk-member", pool, "mol-design-convoy"))
	x.lockErr = errors.New("tk-member's dispatch lock is held by pid 7, so a start is sending it; nothing was written, and the call can run again once it finishes")
	if _, err := x.wait(req); err == nil || !strings.Contains(err.Error(), "held by pid 7") || !strings.Contains(err.Error(), "finishes: "+unnamed+"gctk bead wait tk-member --for tk-blocker --then start") {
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
	x.put("tk-new", armed("tk-new", pool, reaction.Closer))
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
	if !strings.Contains(out.How, "its validating closer is set: armed tk-new for "+pool+" on mol-validate-close, and its hold:mayor is lifted") {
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
// start with no route and a closer nowhere to go, so a wait that would arm one
// writes nothing. So does a wait on a bead that carries an arm, since only the
// pool tells that arm from the one asked for.
func TestNoPolecatPoolWritesNothing(t *testing.T) {
	for name, req := range map[string]Request{
		"start":               {Bead: "tk-member", For: "tk-blocker", Then: Start},
		"close":               {Bead: "tk-new", For: "tk-blocker", Then: Close, Brief: "the blocker removes the flag"},
		"start, armed":        {Bead: "tk-armed", For: "tk-blocker", Then: Start},
		"close, armed for it": {Bead: "tk-armed", For: "tk-blocker", Then: Close, Brief: "the blocker removes the flag"},
	} {
		t.Run(name, func(t *testing.T) {
			x := newWorld(t)
			x.store.Put(fake.Bead{ID: "tk-armed", Title: "armed work", Status: "open", IssueType: "task"})
			x.put("tk-armed", armed("tk-armed", pool, reaction.Closer))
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

// A wait the bead takes alone writes no arm, so it needs no polecat pool: a
// bead whose course is set already, such as a PR it owns or a dispatch made
// already, and a bead a live run of mol-polecat-work works take the wait in a
// rig whose roster names none.
func TestAWaitTakenAloneNeedsNoPolecatPool(t *testing.T) {
	for name, c := range map[string]struct {
		setup func(*world)
		says  string
	}{
		"a PR it owns": {func(x *world) {
			x.put("tk-new", func(b *fake.Bead) { b.Metadata = map[string]string{"merge_result": "pull_request_pending"} })
		}, "tk-new owns a pull request (merge_result=pull_request_pending)"},
		"a dispatch made already": {func(x *world) {
			x.put("tk-new", func(b *fake.Bead) { b.Metadata = map[string]string{"gc.routed_to": "gc-toolkit/gc-toolkit.refinery"} })
		}, "tk-new is dispatched already"},
		"a live polecat run": {func(x *world) { x.live("tk-new", "mol-polecat-work", true) }, "its live run tk-root works it on mol-polecat-work"},
	} {
		for _, req := range []Request{
			{Bead: "tk-new", For: "tk-blocker", Then: Start},
			{Bead: "tk-new", For: "tk-blocker", Then: Close, Brief: "the blocker removes the flag"},
		} {
			t.Run(name+", "+req.Then, func(t *testing.T) {
				x := newWorld(t)
				x.rt.Roster = nil
				c.setup(x)
				out, err := x.wait(req)
				if err != nil {
					t.Fatalf("Wait: %v", err)
				}
				if r := x.row("tk-new"); !waitsOn(r, "tk-blocker") || r.Notes != "" || len(x.arms) != 0 {
					t.Errorf("tk-new = %+v, arms %+v: want the wait alone", r, x.arms)
				}
				if !strings.Contains(out.How, c.says) {
					t.Errorf("line %q, want it to say %q", out.How, c.says)
				}
			})
		}
	}
}

// A stop after the wait, before the arm, is finished by a run again, which
// writes the wait no second time.
func TestARunAgainFinishesAStopAtTheArm(t *testing.T) {
	x := newWorld(t)
	x.armErr = errors.New("refused: simulated")
	req := Request{Bead: "tk-member", For: "tk-blocker", Then: Start}
	if _, err := x.wait(req); err == nil || Refused(err) || !strings.Contains(err.Error(), "Run again once the cause is fixed: "+unnamed+"gctk bead wait tk-member --for tk-blocker --then start --db /rig/.beads") {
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

// A bead in another rig's store is waited on by bd's cross-repository
// dependency: the bead's store names the rig's store at its path, the bead
// waited on takes the export label and then the provides label bd ship gives
// it, and the bead takes the dependency, each before the outcome's arm. bd
// holds the bead while that bead is open and lets it go once it closes, with
// nothing written in between.
func TestABlockerInAnotherStoreWaitsByBdsCrossRepositoryDependency(t *testing.T) {
	x := newWorld(t)
	x.bdBlocks()
	req := Request{Bead: "tk-member", For: "ot-far", Then: Start}
	out, err := x.wait(req)
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	order := []string{
		"CONFIG-SET external_projects.other /other",
		"OTHER UPDATE ot-far --add-label export:ot-far",
		"OTHER SHIP ot-far ot-far",
		"DEP-ADD tk-member external:other:ot-far --type blocks",
		"ARM tk-member",
	}
	last := -1
	for _, w := range order {
		at := x.index(w)
		if at <= last {
			t.Fatalf("writes %v, want %q after the write before it", x.lines(), w)
		}
		last = at
	}
	if x.index("SCRIPT") >= 0 {
		t.Errorf("writes %v, want no script, since no human gate stands in for the bead", x.lines())
	}
	if far, _ := x.other.Row("ot-far"); !slices.Contains(far.Labels, "provides:ot-far") {
		t.Errorf("ot-far = %+v, want it to carry provides:ot-far", far)
	}
	line := out.Line(req)
	for _, want := range []string{
		"wait: tk-member waits on ot-far in rig other's store, by bd's cross-repository dependency external:other:ot-far: it is set to start by itself",
		"gctk bead holds reads it blocked by external:other:ot-far (blocks, open)",
	} {
		if !strings.Contains(line, want) {
			t.Errorf("line %q does not say %q", line, want)
		}
	}
	x.other.Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "closed", IssueType: "task", Labels: []string{"export:ot-far", "provides:ot-far"}})
	snap, err := waits.Read(ledger.New(x.store), "tk-member")
	if err != nil {
		t.Fatal(err)
	}
	h, err := snap.Holds("tk-member")
	if err != nil || h.Status != waits.Clear || len(h.Pending) != 0 || len(h.Foreign) != 0 {
		t.Errorf("once ot-far closed, holds = %+v, %v; want clear, with no wait and nothing foreign", h, err)
	}
}

// A member held through its blocked epic waits on a bead in another rig's store
// as any bead does. bd's listing names the epic, then the dependency, which is
// the member's own wait, so the start's arm lands and gctk bead holds reads the
// member blocked by the dependency.
func TestAMemberHeldThroughItsEpicWaitsOnAnotherStoreAndArms(t *testing.T) {
	x := newWorld(t)
	x.put("tk-epic", func(b *fake.Bead) { b.Edges = []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "tk-blocker"}} })
	x.store.List("tk-epic", "tk-blocker")
	x.store.List("tk-member", "tk-epic")
	x.store.Mark("tk-epic", "tk-member")
	req := Request{Bead: "tk-member", For: "ot-far", Then: Start}
	out, err := x.wait(req)
	if err != nil {
		t.Fatalf("Wait: %v; writes %v", err, x.lines())
	}
	if got := x.row("tk-member").Metadata["gc.dispatch_when_ready"]; got != pool {
		t.Errorf("tk-member is armed for %q, want %s; writes %v", got, pool, x.lines())
	}
	if line := out.Line(req); !strings.Contains(line, "gctk bead holds reads it blocked by external:other:ot-far (blocks, open)") {
		t.Errorf("line %q, want gctk bead holds to read the member blocked by the dependency", line)
	}
}

// A close waiting on a bead in another rig's store holds its brief on that
// bead, which the validating closer reads.
func TestCloseOnABlockerInAnotherStoreHoldsTheBriefOnThatBead(t *testing.T) {
	x := newWorld(t)
	if _, err := x.wait(Request{Bead: "tk-new", For: "ot-far", Then: Close, Brief: "the far fix lands"}); err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if notes := x.row("tk-new").Notes; !strings.Contains(notes, "## Close brief (held on ot-far, 2026-11-29T22:00:00Z)\nthe far fix lands") {
		t.Errorf("notes %q, want the brief held on ot-far", notes)
	}
	if x.index("DEP-ADD tk-new external:other:ot-far --type blocks") < 0 {
		t.Errorf("writes %v, want the dependency", x.lines())
	}
}

// configure sets key in the rig's store's config as it stood before the wait,
// with the write left out of the log.
func (x *world) configure(key, value string) {
	if _, err := x.store.SetConfig(key, value); err != nil {
		x.t.Fatal(err)
	}
	x.mu.Lock()
	x.log = nil
	x.mu.Unlock()
}

// What is in place already is not written again: an entry for the rig that
// names its path, relative to the store as bd reads it, the provides label on
// the bead waited on, and the dependency on the bead.
func TestTheDependencysWritesInPlaceAlreadyAreNotMadeAgain(t *testing.T) {
	x := newWorld(t)
	x.configure("external_projects.other", "../other")
	x.other.Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "open", IssueType: "task", Labels: []string{"export:ot-far", "provides:ot-far"}})
	x.put("tk-member", func(b *fake.Bead) {
		b.Edges = append(b.Edges, gcbd.Edge{Type: gcbd.EdgeBlocks, ID: "external:other:ot-far"})
	})
	x.store.MakeReady()
	if _, err := x.wait(Request{Bead: "tk-member", For: "ot-far", Then: Start}); err != nil {
		t.Fatalf("Wait: %v", err)
	}
	for _, w := range []string{"CONFIG-SET", "OTHER", "DEP-ADD"} {
		if x.index(w) >= 0 {
			t.Errorf("writes %v, want no %s write", x.lines(), w)
		}
	}
	if len(x.arms) != 1 {
		t.Errorf("arms %+v, want the start's arm", x.arms)
	}
}

// A store named relative to the working directory, as --db takes one, reads a
// relative entry from the directory that holds it, as bd does, so an entry that
// names the rig's path is in place, and the dependency is written beside it.
func TestARelativeStoreTakesARelativeEntryThatNamesTheRigsPath(t *testing.T) {
	x := newWorld(t)
	t.Chdir("/")
	x.w.DB = "rig/.beads"
	x.configure("external_projects.other", "../other")
	if _, err := x.wait(Request{Bead: "tk-member", For: "ot-far", Then: Start}); err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if x.index("CONFIG-SET") >= 0 || x.index("DEP-ADD tk-member external:other:ot-far") < 0 {
		t.Errorf("writes %v, want the dependency and no config write", x.lines())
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

// A run again after a stop at the arm writes none of the dependency's writes a
// second time, and tries the arm again.
func TestARunAgainAfterAStopMakesTheDependencyOnce(t *testing.T) {
	x := newWorld(t)
	x.bdBlocks()
	req := Request{Bead: "tk-member", For: "ot-far", Then: Start}
	x.armErr = errors.New("the arm did not land")
	if _, err := x.wait(req); err == nil {
		t.Fatal("the first run's arm landed, want its failure")
	}
	x.armErr = nil
	if _, err := x.wait(req); err != nil {
		t.Fatalf("Wait again: %v", err)
	}
	all := strings.Join(x.lines(), "\n")
	for _, w := range []string{"CONFIG-SET external_projects.other", "OTHER UPDATE ot-far --add-label export:ot-far", "OTHER SHIP ot-far", "DEP-ADD tk-member external:other:ot-far"} {
		if n := strings.Count(all, w); n != 1 {
			t.Errorf("%q written %d times, want once: %v", w, n, x.lines())
		}
	}
	if len(x.arms) != 2 {
		t.Errorf("arms %+v, want the arm tried by each run", x.arms)
	}
}

// A write of the dependency's that does not land stops the wait there, and the
// error says what did not land and gives the command to run again.
func TestADependencyWriteThatDoesNotLandStopsTheWait(t *testing.T) {
	x := newWorld(t)
	x.other.ShipErr = errors.New("bd ship refused")
	_, err := x.wait(Request{Bead: "tk-member", For: "ot-far", Then: Start})
	if err == nil || Refused(err) || !strings.Contains(err.Error(), "bd ship did not give ot-far the label provides:ot-far in rig other's store (ledger: the ship of ot-far did not land: bd ship refused)") ||
		!strings.Contains(err.Error(), "gctk bead wait tk-member --for ot-far --then start") {
		t.Fatalf("Wait = %v, want the ship's failure with the run again", err)
	}
	if x.index("DEP-ADD") >= 0 || len(x.arms) != 0 {
		t.Errorf("writes %v, arms %+v: want nothing after the ship", x.lines(), x.arms)
	}
}

// Work that has begun keeps its course under start and close: the arm refuses
// a start or a closer on a bead claimed, hooked or owning a PR, and a polecat's
// live run sends it. The wait is written alone, with no arm, brief, hold or
// lift, and the line gives the reason. A run again writes nothing.
func TestWorkThatHasBegunTakesTheWaitAlone(t *testing.T) {
	for name, c := range map[string]struct {
		change func(*world)
		why    string
	}{
		"claimed": {func(x *world) {
			x.put("tk-new", func(b *fake.Bead) { b.Status = "in_progress"; b.Assignee = "rig/polecat-1" })
		}, "dispatched already (status in_progress"},
		"hooked": {func(x *world) { x.put("tk-new", func(b *fake.Bead) { b.Status = "hooked" }) }, "is at status hooked"},
		"a PR's anchor": {func(x *world) {
			x.put("tk-new", func(b *fake.Bead) {
				b.Status = "blocked"
				b.Metadata = map[string]string{"merge_result": "pull_request_pending", "branch": "polecat/tk-new"}
			})
		}, "owns a pull request (merge_result=pull_request_pending)"},
		"a polecat's run past load-context": {func(x *world) {
			x.live("tk-new", "mol-polecat-work", true)
			x.put("tk-load", func(b *fake.Bead) { b.Status = "closed" })
		}, "its live run tk-root works it on mol-polecat-work"},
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
				if !strings.Contains(out.How, "it keeps its course, since ") || !strings.Contains(out.How, c.why) || out.Already {
					t.Errorf("out %+v, want it written and said %q", out, c.why)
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
			if want := "tk-member is at status deferred, and the start sends an open bead alone"; !strings.Contains(out.How, want) {
				t.Errorf("out %+v, want %q", out, want)
			}
		})
	}
}

// A close on a bead a route, an arm for work or a polecat's live run sends
// already keeps that course: the wait is written alone, with no brief and no
// validating closer, and the line gives the reason.
func TestCloseOnABeadSentAlreadyWritesTheWaitAlone(t *testing.T) {
	for name, c := range map[string]struct {
		change func(*world)
		sent   string
	}{
		"routed": {func(x *world) {
			x.put("tk-new", func(b *fake.Bead) { b.Metadata = map[string]string{"gc.routed_to": "gc-toolkit/gc-toolkit.refinery"} })
		}, `the arm refuses its validating closer: tk-new is dispatched already (status open, routed to "gc-toolkit/gc-toolkit.refinery")`},
		"armed":      {func(x *world) { x.put("tk-new", armed("tk-new", pool, "mol-polecat-work")) }, "the arm refuses its validating closer: tk-new is already armed for " + pool + " on mol-polecat-work"},
		"a live run": {func(x *world) { x.live("tk-new", "mol-polecat-work", true) }, "its live run tk-root works it on mol-polecat-work"},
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
			if !strings.Contains(out.How, c.sent) {
				t.Errorf("out %+v, want %q", out, c.sent)
			}
			if again, err := x.wait(req); err != nil || !again.Already {
				t.Errorf("run again = %+v, %v, want it in place already", again, err)
			}
		})
	}
}

// Work that has begun and waits on a bead in another rig's store takes the
// dependency alone, and the line names the bead it waits on.
func TestWorkThatHasBegunWaitsOnAnotherStoreByTheDependencyAlone(t *testing.T) {
	x := newWorld(t)
	x.put("tk-new", func(b *fake.Bead) { b.Status = "in_progress" })
	req := Request{Bead: "tk-new", For: "ot-far", Then: Close, Brief: "x"}
	out, err := x.wait(req)
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if x.index("DEP-ADD tk-new external:other:ot-far --type blocks") < 0 || len(x.arms) != 0 || x.row("tk-new").Notes != "" {
		t.Errorf("writes %v, arms %+v: want the dependency alone", x.lines(), x.arms)
	}
	if line := out.Line(req); !strings.Contains(line, "tk-new waits on ot-far in rig other's store, by bd's cross-repository dependency external:other:ot-far") || !strings.Contains(out.How, "dispatched already (status in_progress") {
		t.Errorf("out %+v, line %q", out, line)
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
			Request{Bead: "tk-new", For: "tk-blocker", Then: Placement}, "no placement is left for the operator on tk-new, since the arm their placement sets is refused: tk-new is at status deferred"},
		{"begun, then placement", func(x *world) { x.put("tk-new", func(b *fake.Bead) { b.Status = "in_progress" }) },
			Request{Bead: "tk-new", For: "tk-blocker", Then: Placement}, "no placement is left for the operator on tk-new, since the arm their placement sets is refused: tk-new is dispatched already (status in_progress"},
		{"no such blocker", nil, Request{Bead: "tk-new", For: "tk-nothing", Then: Placement}, "holds no bead tk-nothing"},
		{"no such blocker in the other store", nil, Request{Bead: "tk-new", For: "ot-nothing", Then: Placement}, "rig other's store holds no bead ot-nothing"},
		{"a pinned blocker in the other store", func(x *world) {
			x.other.Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "pinned", IssueType: "task"})
		}, Request{Bead: "tk-new", For: "ot-far", Then: Placement}, "ot-far is pinned"},
		{"an entry for the other rig at another path", func(x *world) { x.configure("external_projects.other", "/elsewhere") },
			Request{Bead: "tk-new", For: "ot-far", Then: Placement}, "tk-new's store names rig other's store at /elsewhere (external_projects.other), and the city keeps rig other at /other"},
		{"a rig name the dependency cannot carry", func(x *world) { x.rt.RigList[1].Name = "Other" },
			Request{Bead: "tk-new", For: "ot-far", Then: Placement}, "rig Other's name holds a character"},
		{"its parent", nil, Request{Bead: "tk-member", For: "tk-epic", Then: Start}, "is tk-member's parent"},
		{"its member", nil, Request{Bead: "tk-epic", For: "tk-member", Then: Placement}, "is a member of tk-epic"},
		{"another edge", func(x *world) {
			x.put("tk-new", func(b *fake.Bead) { b.Edges = []gcbd.Edge{{Type: "tracks", ID: "tk-blocker"}} })
		}, Request{Bead: "tk-new", For: "tk-blocker", Then: Placement}, "gc bd dep remove tk-new tk-blocker --rig=gc-toolkit"},
		{"armed for the closer, then placement", func(x *world) { x.put("tk-new", armed("tk-new", pool, "mol-validate-close")) },
			Request{Bead: "tk-new", For: "tk-blocker", Then: Placement}, "no placement is left for the operator on tk-new, since the arm their placement sets is refused: tk-new is already armed for " + pool + " on mol-validate-close"},
		{"sent, then placement", func(x *world) {
			x.put("tk-new", func(b *fake.Bead) { b.Metadata = map[string]string{"gc.routed_to": "gc-toolkit/x"} })
		}, Request{Bead: "tk-new", For: "tk-blocker", Then: Placement}, `no placement is left for the operator on tk-new, since the arm their placement sets is refused: tk-new is dispatched already (status open, routed to "gc-toolkit/x")`},
		{"a polecat's live run, then placement", func(x *world) { x.live("tk-new", "mol-polecat-work", true) },
			Request{Bead: "tk-new", For: "tk-blocker", Then: Placement}, "no placement is left for the operator on tk-new, since its live run tk-root works it on mol-polecat-work"},
		{"a live research run, then placement", func(x *world) { x.live("tk-new", "mol-polecat-research-first", true) },
			Request{Bead: "tk-new", For: "tk-blocker", Then: Placement}, "no placement is left for the operator on tk-new, since its live run tk-root works it on mol-polecat-research-first"},
		{"a live run of another pack's formula that runs the work gate, then placement", func(x *world) { x.live("tk-new", "mol-from-another-pack", true) },
			Request{Bead: "tk-new", For: "tk-blocker", Then: Placement}, "no placement is left for the operator on tk-new, since its live run tk-root works it on mol-from-another-pack"},
		{"an arm that does not decode, then start", func(x *world) {
			x.put("tk-member", armed("tk-member", pool, "mol-polecat-work"))
			x.put("tk-member", func(b *fake.Bead) { b.Metadata["gc.dispatch_when_ready_args"] = "not-json" })
		}, Request{Bead: "tk-member", For: "tk-blocker", Then: Start}, "tk-member carries an arm the start cannot read (its sling arguments \"not-json\" do not decode"},
		{"a closer's arm with no arm time, then close", func(x *world) {
			x.put("tk-new", armed("tk-new", pool, "mol-validate-close"))
			x.put("tk-new", func(b *fake.Bead) { delete(b.Metadata, "gc.dispatch_when_ready_armed_at") })
		}, Request{Bead: "tk-new", For: "tk-blocker", Then: Close, Brief: "x"}, "tk-new carries an arm the start cannot read (it records no arm time, which the token on its pours is made from). Disarm it, then arm it again"},
		{"a route with no formula to pour, then start", func(x *world) { x.rt.Formulas["gc-toolkit/raw"] = "" },
			Request{Bead: "tk-member", For: "tk-blocker", Then: Start, Route: "gc-toolkit/raw"}, "gc-toolkit/raw names no formula to pour, so an arm has nothing to start: name one with --on"},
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

// A cross-repository dependency the bead carries is a wait of its own, which
// holds the bead, so a wait on another bead is made beside it.
func TestACrossRepositoryDependencyIsNoForeignEdge(t *testing.T) {
	x := newWorld(t)
	x.configure("external_projects.other", "/other")
	x.put("tk-new", func(b *fake.Bead) {
		b.Edges = append(b.Edges, gcbd.Edge{Type: gcbd.EdgeBlocks, ID: "external:other:ot-far"})
	})
	out, err := x.wait(Request{Bead: "tk-new", For: "tk-blocker", Then: Placement})
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if !waitsOn(x.row("tk-new"), "tk-blocker") || !strings.Contains(out.Report, "external:other:ot-far (blocks, open)") {
		t.Errorf("tk-new = %+v, report %q: want the wait beside the dependency, which holds it", x.row("tk-new"), out.Report)
	}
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
	x.put("tk-blocker", func(b *fake.Bead) { b.Status, b.ClosedAt = "closed", "2026-11-29T21:00:00Z" })
	out, err := x.wait(Request{Bead: "tk-member", For: "tk-blocker", Then: Start})
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if line := out.Line(Request{Bead: "tk-member", For: "tk-blocker"}); !strings.Contains(line, "waits on tk-blocker (tk-blocker has closed already)") || !strings.Contains(line, "gctk bead holds reads it clear") {
		t.Errorf("line %q", line)
	}
}

// A bead in another rig's store that has landed already holds nothing to wait
// on, so the wait writes nothing of the dependency, and the outcome applies at
// once.
func TestABlockerInAnotherStoreClosedAlreadyTakesNoWait(t *testing.T) {
	x := newWorld(t)
	x.other.Put(fake.Bead{ID: "ot-far", Title: "far work", Status: "closed", IssueType: "task"})
	req := Request{Bead: "tk-member", For: "ot-far", Then: Start}
	out, err := x.wait(req)
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	for _, w := range []string{"CONFIG-SET", "OTHER", "DEP-ADD"} {
		if x.index(w) >= 0 {
			t.Errorf("writes %v, want no %s write", x.lines(), w)
		}
	}
	if line := out.Line(req); len(x.arms) != 1 || !strings.Contains(line, "wait: tk-member waits on ot-far (ot-far has closed in rig other, so tk-member takes no wait on it)") {
		t.Errorf("arms %+v, line %q", x.arms, line)
	}
}

// A close run again after the bead in another rig's store closed keeps the
// brief the first run held on that bead, and writes no second one.
func TestACloseRunAgainAfterTheOtherStoresBeadClosedKeepsItsBrief(t *testing.T) {
	x := newWorld(t)
	x.bdBlocks()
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
	if n := strings.Count(x.row("tk-new").Notes, "## Close brief (held on ot-far, "); n != 1 {
		t.Errorf("notes %q, want the one brief held on ot-far", x.row("tk-new").Notes)
	}
	if len(x.arms) != 2 || x.arms[1].Formula != reaction.Closer || !strings.Contains(out.Landed, "ot-far has closed in rig other") {
		t.Errorf("out %+v, arms %+v, want the closer's arm tried by each run", out, x.arms)
	}
}

// Work stopped with gctk bead takeaway --release is open, unassigned and
// unrouted, with its run ended, and keeps its branch and any rejection_reason.
// The arm takes such a bead, so a start arms it to start again once the other
// work lands, and a close arms its validating closer.
func TestStoppedWorkStartsAgain(t *testing.T) {
	for name, meta := range map[string]map[string]string{
		"on a branch": {"branch": "polecat/tk-member"},
		"sent back":   {"branch": "polecat/tk-member", "rejection_reason": "conflicts"},
	} {
		for _, req := range []Request{
			{Bead: "tk-member", For: "tk-blocker", Then: Start},
			{Bead: "tk-member", For: "tk-blocker", Then: Close, Brief: "the blocker removes the flag"},
		} {
			t.Run(name+", "+req.Then, func(t *testing.T) {
				x := newWorld(t)
				x.put("tk-member", func(b *fake.Bead) { b.Metadata = meta })
				if _, err := x.wait(req); err != nil {
					t.Fatalf("Wait: %v", err)
				}
				want := map[string]string{Start: "mol-polecat-work", Close: reaction.Closer}[req.Then]
				r := x.row("tk-member")
				if !waitsOn(r, "tk-blocker") || r.Metadata["gc.dispatch_when_ready"] != pool || !strings.Contains(r.Metadata["gc.dispatch_when_ready_args"], want) || r.Metadata["branch"] != "polecat/tk-member" {
					t.Errorf("tk-member = %+v: want its wait, an arm on %s, and its branch kept", r, want)
				}
			})
		}
	}
}

// The arm takes a bead assigned to an agent, and its start sends no assigned
// bead. So a start or a close on one arms it as gctk bead arm does, and the
// line gives the start's answer that the assignee holds it.
func TestAnAssignedBeadIsArmedAsTheArmArmsOne(t *testing.T) {
	for _, req := range []Request{
		{Bead: "tk-member", For: "tk-blocker", Then: Start},
		{Bead: "tk-member", For: "tk-blocker", Then: Close, Brief: "x"},
	} {
		t.Run(req.Then, func(t *testing.T) {
			x := newWorld(t)
			x.put("tk-member", func(b *fake.Bead) { b.Assignee = "gc-toolkit/gc-toolkit.mechanik" })
			out, err := x.wait(req)
			if err != nil {
				t.Fatalf("Wait: %v", err)
			}
			if r := x.row("tk-member"); !waitsOn(r, "tk-blocker") || r.Metadata["gc.dispatch_when_ready"] != pool {
				t.Errorf("tk-member = %+v: want its wait and its arm", r)
			}
			if want := "the deferred-dispatch start's dry run holds it: it is assigned to gc-toolkit/gc-toolkit.mechanik, and the start sends no assigned bead"; !strings.Contains(out.Report, want) {
				t.Errorf("out %+v, want the start's answer, %q", out, want)
			}
		})
	}
}

// A bead held for the operator's placement that intake lets start by itself is
// armed as gctk bead arm arms one, and the line names the hold that holds it,
// as the start's dry run and the bead's labels read.
func TestAStartOnAHeldBeadIsArmed(t *testing.T) {
	x := newWorld(t)
	x.put("tk-member", func(b *fake.Bead) { b.Labels = []string{"hold:mayor"} })
	out, err := x.wait(Request{Bead: "tk-member", For: "tk-blocker", Then: Start})
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if r := x.row("tk-member"); !waitsOn(r, "tk-blocker") || r.Metadata["gc.dispatch_when_ready"] != pool || !slices.Equal(r.Labels, []string{"hold:mayor"}) {
		t.Errorf("tk-member = %+v: want its wait, its arm and its hold", r)
	}
	for _, want := range []string{"the deferred-dispatch start's dry run holds it: its hold:mayor label holds it", "it carries hold:mayor, a dispatch hold"} {
		if !strings.Contains(out.Report, want) {
			t.Errorf("out %+v, want the readers' answer, %q", out, want)
		}
	}
}

// Each outcome meets each refusal the arm makes. A refusal whose reason is a
// course set already leaves a start or a close with the wait alone, and gives
// the arm's reason, while a placement finds no placement left and writes
// nothing. Any other refusal writes nothing under every outcome, and gives the
// arm's reason with no remedy of the wait's own.
func TestEachOutcomeMeetsEachRefusalOfTheArm(t *testing.T) {
	for _, c := range []struct {
		name    string
		bead    func(*fake.Bead)
		decided bool
		says    string
	}{
		{"a PR's bead", func(b *fake.Bead) { b.Metadata = map[string]string{"merge_result": "pull_request_head_changed"} }, true, "owns a pull request (merge_result=pull_request_head_changed)"},
		{"a dispatch made already", func(b *fake.Bead) { b.Metadata = map[string]string{"gc.routed_to": "gc-toolkit/x"} }, true, "is dispatched already"},
		{"a claim", func(b *fake.Bead) { b.Status = "in_progress" }, true, "is dispatched already (status in_progress"},
		{"a status set on purpose", func(b *fake.Bead) { b.Status = "deferred" }, true, "is at status deferred"},
		{"an arm for another formula", armed("tk-member", pool, "mol-other"), true, "is already armed for " + pool + " on mol-other"},
		{"an arm that does not decode", func(b *fake.Bead) {
			armed("tk-member", pool, "mol-polecat-work")(b)
			b.Metadata["gc.dispatch_when_ready_args"] = "not-json"
		}, false, "carries an arm the start cannot read"},
	} {
		for _, req := range []Request{
			{Bead: "tk-member", For: "tk-blocker", Then: Start},
			{Bead: "tk-member", For: "tk-blocker", Then: Placement},
			{Bead: "tk-member", For: "tk-blocker", Then: Close, Brief: "x"},
		} {
			t.Run(c.name+", "+req.Then, func(t *testing.T) {
				x := newWorld(t)
				x.put("tk-member", c.bead)
				before := x.row("tk-member")
				if !c.decided || req.Then == Placement {
					x.refused(req, c.says)
					return
				}
				out, err := x.wait(req)
				if err != nil {
					t.Fatalf("Wait: %v", err)
				}
				r := x.row("tk-member")
				if !waitsOn(r, "tk-blocker") || r.Notes != before.Notes || len(x.arms) != 0 || !strings.Contains(out.How, "it keeps its course, since the arm refuses ") || !strings.Contains(out.How, c.says) {
					t.Errorf("tk-member = %+v, arms %+v, out %+v: want the wait alone and the arm's reason, %q", r, x.arms, out, c.says)
				}
			})
		}
	}
}

// A bead whose PR merged while bd refused its close carries a merge_result that
// no longer names an open PR. The arm refuses it, so the wait is written alone,
// and nothing in the line says its PR does not merge.
func TestABeadWhosePRMergedIsNotToldItsPRDoesNotMerge(t *testing.T) {
	x := newWorld(t)
	x.put("tk-member", func(b *fake.Bead) {
		b.Metadata = map[string]string{"merge_result": "pull_request_merged_close_refused", "branch": "polecat/tk-member"}
	})
	out, err := x.wait(Request{Bead: "tk-member", For: "tk-blocker", Then: Start})
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	line := out.Line(Request{Bead: "tk-member", For: "tk-blocker"})
	if !waitsOn(x.row("tk-member"), "tk-blocker") || len(x.arms) != 0 || strings.Contains(line, "does not merge") || !strings.Contains(line, "merge_result=pull_request_merged_close_refused") {
		t.Errorf("line %q, arms %+v: want the wait alone with the arm's reason, and no word that its PR does not merge", line, x.arms)
	}
}

// The line after the write says what the city's readers answer for the bead,
// and nothing they do not: gctk bead holds names every wait that holds it, an
// earlier one beside the new, and the start's dry run gives its own act on the
// arm. Each claim equals what those readers return for the bead then.
func TestTheLineIsWhatTheReadersAnswer(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(*world)
		req   Request
	}{
		{"a start beside an earlier wait", func(x *world) {
			x.store.Put(fake.Bead{ID: "tk-first", Title: "earlier work", Status: "open", IssueType: "task"})
			if err := x.w.Ledger.AddBlocker("tk-member", "tk-first"); err != nil {
				x.t.Fatal(err)
			}
		}, Request{Bead: "tk-member", For: "tk-blocker", Then: Start}},
		{"a close", nil, Request{Bead: "tk-new", For: "tk-blocker", Then: Close, Brief: "x"}},
		{"a placement", nil, Request{Bead: "tk-new", For: "tk-blocker", Then: Placement}},
		{"a route beside hold:mayor", func(x *world) {
			x.put("tk-member", func(b *fake.Bead) {
				b.Labels = []string{"hold:mayor"}
				b.Metadata = map[string]string{"gc.routed_to": "gc-toolkit/x"}
			})
		}, Request{Bead: "tk-member", For: "tk-blocker", Then: Start}},
		{"a polecat's live run beside hold:mayor", func(x *world) {
			x.put("tk-member", func(b *fake.Bead) { b.Labels = []string{"hold:mayor"} })
			x.live("tk-member", "mol-polecat-work", true)
		}, Request{Bead: "tk-member", For: "tk-blocker", Then: Close, Brief: "x"}},
		{"a PR under review", func(x *world) {
			x.put("tk-new", func(b *fake.Bead) {
				b.Status = "blocked"
				b.Metadata = map[string]string{"merge_result": "pull_request_pending", "branch": "polecat/tk-new"}
			})
			x.live("tk-new", "mol-pr-review", false)
		}, Request{Bead: "tk-new", For: "tk-blocker", Then: Start}},
	} {
		t.Run(c.name, func(t *testing.T) {
			x := newWorld(t)
			x.bdBlocks()
			if c.setup != nil {
				c.setup(x)
			}
			out, err := x.wait(c.req)
			if err != nil {
				t.Fatalf("Wait: %v", err)
			}
			snap, err := waits.Read(x.w.Ledger, c.req.Bead)
			if err != nil {
				t.Fatal(err)
			}
			h, err := snap.Holds(c.req.Bead)
			if err != nil {
				t.Fatal(err)
			}
			want := []string{"gctk bead holds reads it " + holdsLine(h)}
			for _, w := range h.Waits {
				want = append(want, w.ID+" ("+w.Type+", "+w.Status+")")
			}
			if act, armed, err := x.a.DryStart(c.req.Bead); err != nil {
				t.Fatal(err)
			} else if armed {
				want = append(want, "the deferred-dispatch start's dry run "+actLine(act))
			}
			r := x.row(c.req.Bead)
			for _, l := range r.Labels {
				if gascity.IsDispatchHold(l) {
					want = append(want, "it carries "+l+", a dispatch hold")
				}
			}
			if r.Metadata["merge_result"] == "pull_request_pending" {
				conds, err := pr.OwnWaits(x.w.Ledger, c.req.Bead)
				if err != nil || len(conds) == 0 {
					t.Fatalf("the landing order's own waits = %+v, %v", conds, err)
				}
				for _, cond := range conds {
					want = append(want, cond.Detail)
				}
				want = append(want, "Its live run tk-root on mol-pr-review goes on")
			}
			if c.name == "a start beside an earlier wait" {
				want = append(want, "tk-first (blocks, open)", "tk-blocker (blocks, open)")
			}
			line := out.Line(c.req)
			for _, w := range want {
				if !strings.Contains(line, w) {
					t.Errorf("line %q leaves out what the readers answer, %q", line, w)
				}
			}
			for _, forecast := range []string{"once tk-blocker closes", "starts there", "closes it or asks a person", "does not merge", "does not take it up"} {
				if strings.Contains(line, forecast) {
					t.Errorf("line %q forecasts %q, which no reader answers", line, forecast)
				}
			}
		})
	}
}

// The live-run refusal's ways on run as printed. Its stop names the scripts
// directory gctk bead takeaway --release ends the run through, and refuses
// without, and its retry and its new bead's wait keep the stopped run's
// formula. Run in turn, the stop ends the run and the retry makes the wait. A
// session that holds a step of the run is offered the new bead alone, since
// that run is its own to finish.
func TestTheLiveRunRefusalsWaysOnRunAsPrinted(t *testing.T) {
	x := newWorld(t)
	x.w.Scripts = "/pack/scripts"
	x.live("tk-member", "mol-design-convoy", false)
	x.rt.OnScript = func(c rtfake.Call) gascity.Result {
		x.add("SCRIPT " + c.Name + " " + strings.Join(c.Args, " "))
		if c.Name == "run-cancel.sh" {
			x.put("tk-root", func(b *fake.Bead) { b.Status = "closed" })
			x.put("tk-load", func(b *fake.Bead) { b.Status = "closed" })
		}
		return gascity.Result{}
	}
	req := Request{Bead: "tk-member", For: "tk-blocker", Then: Start}
	_, err := x.wait(req)
	if !Refused(err) {
		t.Fatalf("Wait = %v, want the live run refused", err)
	}
	msg := err.Error()
	stop := named + "gctk bead takeaway tk-member '<why it stops>' --release --no-wait --db /rig/.beads"
	retried := Request{Bead: "tk-member", For: "tk-blocker", Then: Start, Formula: "mol-design-convoy"}
	renewed := Request{Bead: "<the new bead>", For: "tk-blocker", Then: Start, Formula: "mol-design-convoy"}
	for _, want := range []string{stop + " && " + named + retried.Command() + " --db /rig/.beads.", "make the new bead wait: " + named + renewed.Command() + " --db /rig/.beads."} {
		if !strings.Contains(msg, want) {
			t.Fatalf("refusal %q does not print %q", msg, want)
		}
	}
	tk := &takeaway.Takeaways{Ledger: x.w.Ledger, City: struct {
		*rtfake.Runtime
		*rtfake.Roster
	}{x.rt, &rtfake.Roster{}}, Disarm: x.a.Disarm, DB: "/rig/.beads", Now: x.w.Now}
	if _, err := tk.Take(takeaway.Request{Bead: "tk-member", Text: "it waits on tk-blocker", Release: true, NoWait: true}); !takeaway.Refused(err) {
		t.Fatalf("a release with no scripts directory = %v, want the refusal the printed stop's directory answers", err)
	}
	tk.Scripts = "/pack/scripts"
	if _, err := tk.Take(takeaway.Request{Bead: "tk-member", Text: "it waits on tk-blocker", Release: true, NoWait: true}); err != nil {
		t.Fatalf("the printed stop: %v", err)
	}
	if _, err := x.wait(retried); err != nil {
		t.Fatalf("the printed retry: %v", err)
	}
	if r := x.row("tk-member"); !waitsOn(r, "tk-blocker") || !strings.Contains(r.Metadata["gc.dispatch_when_ready_args"], "mol-design-convoy") {
		t.Errorf("tk-member = %+v: want its wait and an arm on the stopped run's formula", r)
	}
	x.store.Put(fake.Bead{ID: "tk-again", Title: "the work again", Status: "open", IssueType: "task",
		Edges: []gcbd.Edge{{Type: gcbd.EdgeParentChild, ID: "tk-epic"}}})
	renewed.Bead = "tk-again"
	if _, err := x.wait(renewed); err != nil {
		t.Fatalf("the printed new bead's wait: %v", err)
	}

	own := newWorld(t)
	own.w.Scripts = "/pack/scripts"
	own.live("tk-member", "mol-design-convoy", false)
	own.put("tk-load", func(b *fake.Bead) { b.Status, b.Assignee = "in_progress", "rig__polecat-1" })
	own.w.Self = []string{"rig__polecat-1"}
	_, err = own.wait(req)
	if !Refused(err) || strings.Contains(err.Error(), "takeaway") || !strings.Contains(err.Error(), "This session holds a step of that run, so that run is its own to finish") || !strings.Contains(err.Error(), "gctk bead wait <the new bead> --for tk-blocker --then start --on mol-design-convoy --db /rig/.beads") {
		t.Errorf("Wait from the run's own session = %v, want the new bead alone", err)
	}
}

// A validating closer that holds its subject on an answer already asked, such
// as a twin's open gate, writes the wait from its own run's judging step. Its
// run, in the shape the store records one (load-context closed, and
// validate-and-resolve, which carries the closer's mark, in progress under the
// session), starts no work and ends at that step, so the close applies: the
// wait, the brief and the closer armed for the answer. The same run under
// another session is still refused.
func TestAClosersOwnRunTakesTheCloseItWrites(t *testing.T) {
	closer := func(x *world) {
		x.live("tk-member", reaction.Closer, false)
		x.put("tk-load", func(b *fake.Bead) { b.Status, b.Assignee = "closed", "rig__polecat-1" })
		x.store.Put(fake.Bead{ID: "tk-judge", Title: "Validate the no-work conclusion, then close or ask the operator", Status: "in_progress", IssueType: "task",
			Assignee: "rig__polecat-1", Metadata: map[string]string{"gc.root_bead_id": "tk-root",
				"gc.step_ref": reaction.Closer + ".validate-and-resolve", "validating_closer": "true"}})
	}
	req := Request{Bead: "tk-member", For: "tk-twin-gate", Then: Close, Brief: "the twin's gate asks this bead's question"}

	x := newWorld(t)
	closer(x)
	x.store.Put(fake.Bead{ID: "tk-twin-gate", Title: "the twin's question", Status: "open", IssueType: "gate"})
	x.w.Self = []string{"rig__polecat-1"}
	if _, err := x.wait(req); err != nil {
		t.Fatalf("Wait from the closer's own session: %v", err)
	}
	if x.index("DEP-ADD tk-member tk-twin-gate") < 0 || x.index("UPDATE tk-member --append-notes ## Close brief (held on tk-twin-gate") < 0 || x.index("ARM tk-member --target "+pool+" --on mol-validate-close") < 0 {
		t.Errorf("writes %v, want the wait, the brief and the closer's arm", x.lines())
	}

	other := newWorld(t)
	closer(other)
	other.store.Put(fake.Bead{ID: "tk-twin-gate", Title: "the twin's question", Status: "open", IssueType: "gate"})
	if _, err := other.wait(req); !Refused(err) {
		t.Errorf("Wait from another session = %v, want the live closer refused", err)
	}
}

// Each command the wait prints runs as printed in a fresh shell, as a caller
// runs it, with no GCTK_SCRIPTS_DIR of its own. Each gctk call it makes gets
// the scripts directory the wait was handed, from which run-cancel.sh ends a
// released run, and gets the arguments the wait means. A stand-in gctk on PATH
// records each call and refuses one with no scripts directory, as gctk's
// runtime refuses to run a script without one.
func TestEachPrintedCommandRunsInAFreshShell(t *testing.T) {
	designRun := func(x *world) { x.live("tk-member", "mol-design-convoy", false) }
	for _, c := range []struct {
		name        string
		setup       func(*world)
		req         Request
		from, until string
		calls       [][]string
	}{
		{"the stop and the run again", designRun, Request{Bead: "tk-member", For: "ot-far", Then: Start},
			"To stop that run and have tk-member wait, run: ", ". To leave that run be", [][]string{
				{"bead", "takeaway", "tk-member", "<why it stops>", "--release", "--no-wait", "--db", "/rig/.beads"},
				{"bead", "wait", "tk-member", "--for", "ot-far", "--then", "start", "--on", "mol-design-convoy", "--db", "/rig/.beads"}}},
		{"the new bead", designRun, Request{Bead: "tk-member", For: "ot-far", Then: Start},
			"make the new bead wait: ", ". Nothing was written", [][]string{
				{"bead", "wait", "tk-again", "--for", "ot-far", "--then", "start", "--on", "mol-design-convoy", "--db", "/rig/.beads"}}},
		{"the placement", nil, Request{Bead: "tk-new", For: "ot-far", Then: Start, Reason: "it's the same passages"},
			"while it waits on ot-far, run: ", ". Nothing was written", [][]string{
				{"bead", "wait", "tk-new", "--for", "ot-far", "--then", "placement", "--reason", "it's the same passages", "--db", "/rig/.beads"}}},
		{"the park", nil, Request{Bead: "tk-epic", For: "tk-blocker", Then: Start},
			"until tk-blocker lands: ", ". Nothing was written", [][]string{
				{"bead", "park", "tk-epic", "--waiting-on", "tk-blocker", "--db", "/rig/.beads"}}},
		{"a run again", func(x *world) { x.store.SetConfigErr = errors.New("the store did not answer") },
			Request{Bead: "tk-member", For: "ot-far", Then: Start},
			"Run again once the cause is fixed: ", "", [][]string{
				{"bead", "wait", "tk-member", "--for", "ot-far", "--then", "start", "--db", "/rig/.beads"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			x := newWorld(t)
			x.w.Scripts = "/pack/scripts"
			if c.setup != nil {
				c.setup(x)
			}
			_, err := x.wait(c.req)
			if err == nil {
				t.Fatalf("Wait(%+v) succeeded, want a message that prints a command", c.req)
			}
			_, command, ok := strings.Cut(err.Error(), c.from)
			if !ok {
				t.Fatalf("%q prints nothing after %q", err, c.from)
			}
			if c.until != "" {
				command, _, _ = strings.Cut(command, c.until)
			}
			command = strings.ReplaceAll(command, "<the new bead>", "tk-again")
			got := runInAFreshShell(t, command)
			if len(got) != len(c.calls) {
				t.Fatalf("%q made the gctk calls %q, want %q", command, got, c.calls)
			}
			for i, call := range got {
				if call[0] != "/pack/scripts" || !slices.Equal(call[1:], c.calls[i]) {
					t.Errorf("%q made the gctk call %q, want %q with the scripts directory /pack/scripts", command, call, c.calls[i])
				}
			}
		})
	}
}

// runInAFreshShell runs command in /bin/sh with nothing in its environment but
// a PATH whose gctk is a stand-in, and returns each gctk call it made: the
// scripts directory the call got, then its arguments.
func runInAFreshShell(t *testing.T, command string) [][]string {
	t.Helper()
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	stub := "#!/bin/sh\n" +
		"[ -n \"${GCTK_SCRIPTS_DIR:-}\" ] || { echo 'GCTK_SCRIPTS_DIR names no pack scripts directory' >&2; exit 4; }\n" +
		"{ printf '%s\\0' \"$GCTK_SCRIPTS_DIR\" \"$@\"; printf '\\n'; } >>\"$CALLS\"\n"
	if err := os.WriteFile(filepath.Join(dir, "gctk"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("/bin/sh", "-c", command)
	cmd.Env = []string{"PATH=" + dir + ":/usr/bin:/bin", "CALLS=" + calls}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%q in a fresh shell: %v\n%s", command, err, out)
	}
	data, err := os.ReadFile(calls)
	if err != nil {
		t.Fatalf("%q made no gctk call: %v", command, err)
	}
	var got [][]string
	for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		got = append(got, strings.Split(strings.TrimSuffix(line, "\x00"), "\x00"))
	}
	return got
}

// bd holds no bead on a wait onto a pinned bead, so the wait refuses a pinned
// bead to wait on under every outcome, with nothing written. The start's own
// readiness read shows why: a bead whose only wait is onto a pinned bead reads
// ready, and a pass would send it at once.
func TestAPinnedBeadToWaitOnIsRefused(t *testing.T) {
	for _, req := range []Request{
		{Bead: "tk-member", For: "tk-blocker", Then: Start},
		{Bead: "tk-new", For: "tk-blocker", Then: Placement},
		{Bead: "tk-new", For: "tk-blocker", Then: Close, Brief: "x"},
	} {
		t.Run(req.Then, func(t *testing.T) {
			x := newWorld(t)
			x.put("tk-blocker", func(b *fake.Bead) { b.Status = "pinned" })
			x.refused(req, "tk-blocker is pinned, a bead that stays open indefinitely, and bd holds no bead on a wait onto a pinned bead")
		})
	}
	x := newWorld(t)
	x.put("tk-blocker", func(b *fake.Bead) { b.Status = "pinned" })
	x.put("tk-member", armed("tk-member", pool, "mol-polecat-work"))
	x.put("tk-member", func(b *fake.Bead) {
		b.Edges = append(b.Edges, gcbd.Edge{Type: gcbd.EdgeBlocks, ID: "tk-blocker", Status: "pinned"})
	})
	x.store.MakeReady("tk-member")
	act, ok, err := x.a.DryStart("tk-member")
	if err != nil || !ok || act.Action != arm.ActStart {
		t.Errorf("the start's dry run on a bead whose wait is onto a pinned bead = %+v, %v, %v; want it sent at once", act, ok, err)
	}
}

// A close brief runs in the bead's notes to the next line that opens a heading,
// an arm's note or a lift's, so a brief that holds such a line would read as
// ending there, to the closer and to a run again that looks for it. The wait
// refuses one, a line that opens one once the notes trim the brief's ends
// included, and a brief with a deeper heading is one brief however often it
// runs.
func TestABriefIsOneNoteInTheBeadsNotes(t *testing.T) {
	for _, brief := range []string{"Fix removes flag\n## Checks\nConfirm removal", "x\ndeferred-dispatch: y", "x\nhold:mayor lifted at now",
		"  ## Checks\nConfirm removal", "\n## Checks\nConfirm removal"} {
		x := newWorld(t)
		x.refused(Request{Bead: "tk-new", For: "tk-blocker", Then: Close, Brief: brief}, "--brief holds a line that opens")
	}
	x := newWorld(t)
	req := Request{Bead: "tk-new", For: "tk-blocker", Then: Close, Brief: "Fix removes flag\n### Checks\nConfirm removal"}
	if _, err := x.wait(req); err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if _, err := x.wait(req); err != nil {
		t.Fatalf("Wait again: %v", err)
	}
	if n := strings.Count(x.row("tk-new").Notes, "## Close brief ("); n != 1 {
		t.Errorf("an identical run again wrote %d briefs, want one", n)
	}
}

// A hand-off arms the bead to be handed to the named agent once its wait lands,
// after the wait is written, with no formula. It is the agent's own work, so a
// bead intake would leave for placement is handed over all the same.
func TestHandOffArmsTheAgentsHandOffOnceItsWaitLands(t *testing.T) {
	x := newWorld(t)
	out, err := x.wait(Request{Bead: "tk-new", For: "tk-blocker", Then: HandOff, To: "gc-toolkit.mechanik", Reason: "the town edit follows the merge"})
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if !waitsOn(x.row("tk-new"), "tk-blocker") {
		t.Errorf("tk-new = %+v, want a blocks edge onto tk-blocker", x.row("tk-new"))
	}
	edge, armAt := x.index("DEP-ADD tk-new tk-blocker --type blocks"), x.index("ARM tk-new --target gc-toolkit.mechanik")
	if edge < 0 || armAt < edge {
		t.Errorf("order %v, want the wait, then the arm", x.lines())
	}
	if len(x.arms) != 1 || !x.arms[0].HandOff || x.arms[0].Formula != "" || x.arms[0].Reason != "waits for tk-blocker: the town edit follows the merge" {
		t.Errorf("arms %+v, want one hand-off, for its wait", x.arms)
	}
	if got := x.row("tk-new").Metadata["gc.dispatch_when_ready_args"]; got != `["--no-formula"]` {
		t.Errorf("tk-new's arm args %q, want a hand-off's", got)
	}
	if line := out.Line(Request{Bead: "tk-new", For: "tk-blocker"}); !strings.Contains(line, "it is set to be handed to gc-toolkit.mechanik once nothing holds it: armed tk-new to be handed to gc-toolkit.mechanik.") ||
		!strings.Contains(line, ", armed to be handed to gc-toolkit.mechanik") || strings.Contains(line, "default formula") {
		t.Errorf("line %q, want the hand-off and the arm gctk bead holds reads each named as a hand-off", line)
	}
	if again, err := x.wait(Request{Bead: "tk-new", For: "tk-blocker", Then: HandOff, To: "gc-toolkit.mechanik"}); err != nil || !again.Already {
		t.Errorf("a run again: %+v, %v; want everything in place with nothing written", again, err)
	}
}

// A hand-off names its agent, which must take a bead handed to it, by the name
// gc agent list prints, and the other outcomes take no --to.
func TestHandOffRefusals(t *testing.T) {
	x := newWorld(t)
	x.refused(Request{Bead: "tk-new", For: "tk-blocker", Then: HandOff}, "--then hand-off needs --to <agent>")
	x.refused(Request{Bead: "tk-new", For: "tk-blocker", Then: Start, To: "gc-toolkit.mechanik"}, "--to names the agent a hand-off goes to, and --then start hands nothing over")
	x.refused(Request{Bead: "tk-new", For: "tk-blocker", Then: HandOff, To: pool}, pool+" takes no bead handed to it")
	x.refused(Request{Bead: "tk-new", For: "tk-blocker", Then: HandOff, To: "gc-toolkit/gc-toolkit.mechanik"},
		"no agent in this city is registered as gc-toolkit/gc-toolkit.mechanik, so a bead handed to it would reach nobody. A hand-off names its agent as gc agent list prints it, and the mechanik whose hook reads tk-new's store is gc-toolkit.mechanik: name that one. Nothing was written")
	x.refused(Request{Bead: "tk-new", For: "tk-blocker", Then: HandOff, To: "gc-toolkit.mechanik", Formula: "mol-x"}, "--route and --on say where a start goes")
}

// The city's own store has a deferred-dispatch pass of its own
// (orders/deferred-dispatch-city-store.toml), so a hand-off set on a bead there
// is armed once its wait is written, as on a rig's.
func TestHandOffInTheCitysOwnStore(t *testing.T) {
	x := newWorld(t)
	x.rt.RigList = append(x.rt.RigList, gascity.Rig{Name: "city", Prefix: "hq", Path: "/city", HQ: true})
	x.store.Put(fake.Bead{ID: "hq-blocker", Title: "the blocker", Status: "open", IssueType: "task"})
	x.store.Put(fake.Bead{ID: "hq-new", Title: "new work", Status: "open", IssueType: "task"})
	x.w.Rig, x.w.DB = "city", "/city/.beads"
	if _, err := x.wait(Request{Bead: "hq-new", For: "hq-blocker", Then: HandOff, To: "gc-toolkit.mechanik"}); err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if !waitsOn(x.row("hq-new"), "hq-blocker") || len(x.arms) != 1 || !x.arms[0].HandOff {
		t.Errorf("hq-new = %+v, arms %+v; want its wait onto hq-blocker and one hand-off armed", x.row("hq-new"), x.arms)
	}
	if got := x.row("hq-new").Metadata["gc.dispatch_when_ready"]; got != "gc-toolkit.mechanik" {
		t.Errorf("hq-new's arm names %q, want the mechanik", got)
	}
}

// A hand-off goes only to an agent whose hook reads the bead's store, so on a
// bead in the city's own store a hand-off to a rig's refinery, whose hook reads
// its rig's store alone, is refused with nothing written and nothing armed.
func TestAHandOffInTheCitysOwnStoreRefusesARigsRefinery(t *testing.T) {
	x := newWorld(t)
	refinery := "gc-toolkit/gc-toolkit.refinery"
	x.rt.Roster = append(x.rt.Roster, gascity.Agent{QualifiedName: refinery, Name: "refinery", Dir: "gc-toolkit", Scope: "rig"})
	x.rt.RigList = append(x.rt.RigList, gascity.Rig{Name: "city", Prefix: "hq", Path: "/city", HQ: true})
	x.store.Put(fake.Bead{ID: "hq-blocker", Title: "the blocker", Status: "open", IssueType: "task"})
	x.store.Put(fake.Bead{ID: "hq-new", Title: "new work", Status: "open", IssueType: "task"})
	x.w.Rig, x.w.DB = "city", "/city/.beads"
	x.refused(Request{Bead: "hq-new", For: "hq-blocker", Then: HandOff, To: refinery},
		refinery+"'s hook reads rig gc-toolkit's store alone, and hq-new lives in another store, so a bead handed to it would never be offered to it. No refinery the roster names has a hook that reads hq-new's store")
	if len(x.arms) != 0 {
		t.Errorf("arms %+v, want none", x.arms)
	}
}

// scoped is an empty store a gc bd command names by the flag the city's store
// for /rig/.beads takes, the rig's name.
func scoped() *fake.Store {
	s := fake.New()
	s.Scope = "--rig=gc-toolkit"
	return s
}
