package place

import (
	"errors"
	"fmt"
	"maps"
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
	rx "github.com/zookanalytics/gc-toolkit/services/gctk/reaction"
	"github.com/zookanalytics/gc-toolkit/services/gctk/recommendation"
	"github.com/zookanalytics/gc-toolkit/services/gctk/takeaway"
)

const pool = "gc-toolkit/gc-toolkit.polecat"

// unnamed opens each command a placement handed no scripts directory prints:
// the directory as the skills that teach the placement name it.
const unnamed = `GCTK_SCRIPTS_DIR="$(gc <binding> scripts-dir)" `

// world is a placement's surroundings: a store holding the open epic tk-epic
// and the held bead tk-new, a city whose roster runs the rig's polecat pool,
// and one log of every write, script, sling and arm across them, in order.
type world struct {
	t     *testing.T
	store *fake.Store
	rt    *rtfake.Runtime
	p     *Places

	mu  sync.Mutex
	log []string

	// scriptFails fails the queue-priority.sh verb it names, slingCode is the
	// exit a sling answers, and armErr fails an arm.
	scriptFails string
	slingCode   int
	armErr      error
	arms        []arm.Request
}

func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{t: t, store: fake.New()}
	w.store.Put(fake.Bead{ID: "tk-epic", Title: "the epic", Status: "open", IssueType: "epic", Priority: 1})
	w.store.Put(fake.Bead{ID: "tk-new", Title: "new work", Status: "open", IssueType: "task", Priority: 2, Labels: []string{"hold:mayor"}})
	w.store.OnWrite = func(kind, id string, args []string) {
		w.add(strings.ToUpper(kind) + " " + id + " " + strings.Join(args, " "))
	}
	w.rt = &rtfake.Runtime{
		Root: t.TempDir(),
		Roster: []gascity.Agent{
			{QualifiedName: pool, Name: "polecat", Dir: "gc-toolkit", Scope: "rig"},
			{QualifiedName: "other/gc-toolkit.polecat", Name: "polecat", Dir: "other", Scope: "rig"},
		},
		// The pack's build formula declares no closer's mark and its validating
		// closer declares one on validate-and-resolve, as their files do.
		Steps: map[string][]map[string]string{
			"mol-polecat-work":   {{"gc.kind": "workflow"}, {"work_gate": "true"}, nil},
			"mol-validate-close": {{"gc.kind": "workflow"}, {"gc.continuation_group": "main"}, {"validating_closer": "true"}},
		},
	}
	w.rt.OnScript = func(c rtfake.Call) gascity.Result {
		w.add("SCRIPT " + c.Name + " " + strings.Join(c.Args, " "))
		if len(c.Args) > 0 && c.Args[0] == w.scriptFails {
			return gascity.Result{Code: 1, Output: "queue-priority: simulated refusal"}
		}
		return gascity.Result{}
	}
	w.rt.OnSling = func(s gascity.Sling) gascity.SlingResult {
		line := "SLING " + s.Target + " " + s.Bead + " --rig " + s.Rig
		if s.Formula != "" {
			line += " --on " + s.Formula
		}
		w.add(line)
		if w.slingCode != 0 {
			return gascity.SlingResult{Result: gascity.Result{Code: w.slingCode, Output: "gc sling: simulated"}}
		}
		return gascity.SlingResult{}
	}
	w.p = &Places{
		Ledger:  ledger.New(w.store),
		Runtime: w.rt,
		Rig:     "gc-toolkit",
		DB:      "/rig/.beads",
		Now:     func() time.Time { return time.Date(2026, 11, 20, 6, 0, 0, 0, time.UTC) },
	}
	w.p.Arm = func(req arm.Request) (string, error) {
		w.mu.Lock()
		w.arms = append(w.arms, req)
		w.mu.Unlock()
		w.add("ARM " + req.ID + " --target " + req.Target + " --on " + req.Formula)
		if w.armErr != nil {
			return "", w.armErr
		}
		return "armed " + req.ID, nil
	}
	return w
}

func (w *world) add(line string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.log = append(w.log, strings.TrimSpace(line))
}

func (w *world) lines() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Clone(w.log)
}

// index is the place of the first line that starts with prefix, -1 for none.
func (w *world) index(prefix string) int {
	return slices.IndexFunc(w.lines(), func(l string) bool { return strings.HasPrefix(l, prefix) })
}

func (w *world) row(id string) fake.Bead {
	r, _ := w.store.Row(id)
	return r
}

func parentOf(b fake.Bead) string {
	for _, e := range b.Edges {
		if e.Type == gcbd.EdgeParentChild {
			return e.ID
		}
	}
	return ""
}

func TestPlaceUnderAnEpic(t *testing.T) {
	w := newWorld(t)
	out, err := w.p.Place(Request{Bead: "tk-new", Under: "tk-epic"})
	if err != nil {
		t.Fatalf("Place: %v", err)
	}
	got := w.row("tk-new")
	if parentOf(got) != "tk-epic" || slices.Contains(got.Labels, "hold:mayor") {
		t.Errorf("tk-new = %+v, want its parent tk-epic and its hold lifted", got)
	}
	parent, settle, sling, lift := w.index("UPDATE tk-new --parent"), w.index("SCRIPT queue-priority.sh settle tk-new"),
		w.index("SLING "+pool+" tk-new"), w.index("UPDATE tk-new --remove-label hold:mayor")
	if parent < 0 || settle < parent || sling < settle || lift < sling {
		t.Errorf("order %v, want the parent, then the settle, then the sling, then the lift", w.lines())
	}
	if !strings.Contains(w.lines()[sling], "--rig gc-toolkit") {
		t.Errorf("sling %q runs under no rig", w.lines()[sling])
	}
	if !strings.Contains(w.lines()[settle], "--db /rig/.beads") {
		t.Errorf("settle %q names no store", w.lines()[settle])
	}
	// The lift and its note ride one write.
	if l := w.lines()[lift]; !strings.Contains(l, "--append-notes Placed at 2026-11-20T06:00:00Z under tk-epic at P2: slung to "+pool+". hold:mayor lifted.") {
		t.Errorf("the lift %q carries no note in the same write", l)
	}
	if want := "place: tk-new placed under tk-epic at P2: slung to " + pool + "; hold:mayor lifted"; out.Line(Request{Bead: "tk-new", Under: "tk-epic"}) != want {
		t.Errorf("line = %q, want %q", out.Line(Request{Bead: "tk-new", Under: "tk-epic"}), want)
	}
}

// bd refuses a parent-child edge beside a relates-to link on the same pair, so
// the link goes first.
func TestPlaceRemovesARelatesToLinkBeforeTheParent(t *testing.T) {
	w := newWorld(t)
	w.store.Put(fake.Bead{ID: "tk-new", Status: "open", IssueType: "task", Labels: []string{"hold:mayor"},
		Edges: []gcbd.Edge{{Type: gcbd.EdgeRelatesTo, ID: "tk-epic", Status: "open"}}})
	w.store.Put(fake.Bead{ID: "tk-epic", Status: "open", IssueType: "epic",
		Edges: []gcbd.Edge{{Type: gcbd.EdgeRelatesTo, ID: "tk-new", Status: "open"}}})
	if _, err := w.p.Place(Request{Bead: "tk-new", Under: "tk-epic"}); err != nil {
		t.Fatalf("Place: %v", err)
	}
	unrelate, parent := w.index("UNRELATE tk-new tk-epic"), w.index("UPDATE tk-new --parent tk-epic")
	if unrelate < 0 || parent < unrelate {
		t.Errorf("order %v, want the link removed before the parent is set", w.lines())
	}
}

func TestPlaceWithAShiftARouteAndAFormula(t *testing.T) {
	w := newWorld(t)
	req := Request{Bead: "tk-new", Under: "tk-epic", Shift: "+1", Route: "gc-toolkit/gc-toolkit.other", Formula: "mol-x"}
	if _, err := w.p.Place(req); err != nil {
		t.Fatalf("Place: %v", err)
	}
	move, settle := w.index("SCRIPT queue-priority.sh move tk-new --shift +1 --db /rig/.beads"), w.index("SCRIPT queue-priority.sh settle")
	if move < 0 || settle < move {
		t.Errorf("order %v, want the shift moved before the settle", w.lines())
	}
	if w.index("SLING gc-toolkit/gc-toolkit.other tk-new --rig gc-toolkit --on mol-x") < 0 {
		t.Errorf("lines %v, want the bead slung to the route on the formula", w.lines())
	}
}

func TestPlaceStandalone(t *testing.T) {
	w := newWorld(t)
	out, err := w.p.Place(Request{Bead: "tk-new", Standalone: true})
	if err != nil || parentOf(w.row("tk-new")) != "" || w.index("UPDATE tk-new --parent") >= 0 {
		t.Fatalf("Place = %+v, %v, lines %v; want no parent written", out, err, w.lines())
	}
	if !strings.Contains(out.Line(Request{Bead: "tk-new", Standalone: true}), "placed with no parent") {
		t.Errorf("line %q", out.Line(Request{Bead: "tk-new", Standalone: true}))
	}
}

// Gas City reads its hold trimmed and in any case, and bd removes a label by
// its exact text, so the lift removes each spelling the bead carries.
func TestPlaceLiftsEverySpellingOfTheHold(t *testing.T) {
	w := newWorld(t)
	w.store.Put(fake.Bead{ID: "tk-new", Status: "open", IssueType: "task", Labels: []string{"Hold:Mayor ", "hold:mayor", "keep"}})
	if _, err := w.p.Place(Request{Bead: "tk-new", Standalone: true}); err != nil {
		t.Fatalf("Place: %v", err)
	}
	if got := w.row("tk-new").Labels; !slices.Equal(got, []string{"keep"}) {
		t.Errorf("labels = %v, want each spelling of the hold lifted and the rest kept", got)
	}
}

// A bead the Product Owner set aside, held at bd's deferred status, returns to
// open in its own write, as bd undefer returns it, before anything else
// places it.
func TestPlaceReturnsABeadSetAsideToOpen(t *testing.T) {
	w := newWorld(t)
	w.store.Put(fake.Bead{ID: "tk-new", Title: "an idea", Status: "deferred", IssueType: "task", Priority: 2, Labels: []string{"hold:mayor"}})
	if _, err := w.p.Place(Request{Bead: "tk-new", Under: "tk-epic"}); err != nil {
		t.Fatalf("Place: %v", err)
	}
	got := w.row("tk-new")
	if got.Status != "open" || parentOf(got) != "tk-epic" || slices.Contains(got.Labels, "hold:mayor") {
		t.Errorf("tk-new = %+v, want it open, under tk-epic and its hold lifted", got)
	}
	undefer, parent, sling := w.index("UPDATE tk-new --defer="), w.index("UPDATE tk-new --parent"), w.index("SLING "+pool+" tk-new")
	if undefer < 0 || w.lines()[undefer] != "UPDATE tk-new --defer=" || parent < undefer || sling < parent {
		t.Errorf("order %v, want the undefer alone in its write, then the parent, then the sling", w.lines())
	}
}

// A bead a wait holds, a parent's park among them, is armed rather than slung,
// so the wait keeps holding it.
func TestPlaceArmsABeadAWaitHolds(t *testing.T) {
	for _, tc := range []struct {
		name string
		prep func(*fake.Store)
		why  string
	}{
		{"a park on its epic", func(s *fake.Store) {
			s.Put(fake.Bead{ID: "tk-park", Title: "parked", Status: "open", IssueType: "gate"})
			s.Put(fake.Bead{ID: "tk-epic", Status: "open", IssueType: "epic", Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "tk-park", Status: "open", Title: "parked"}}})
			s.List("tk-epic", "tk-park")
			s.Mark("tk-epic")
			s.List("tk-new", "tk-epic")
			s.Mark("tk-new")
		}, `tk-park "parked" on ancestor tk-epic`},
		{"a blocker of its own", func(s *fake.Store) {
			s.Put(fake.Bead{ID: "tk-blk", Title: "first", Status: "open", IssueType: "task"})
			s.Put(fake.Bead{ID: "tk-new", Status: "open", IssueType: "task", Labels: []string{"hold:mayor"},
				Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "tk-blk", Status: "open", Title: "first"}}})
			s.List("tk-new", "tk-blk")
			s.Mark("tk-new")
		}, `tk-blk "first"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			tc.prep(w.store)
			out, err := w.p.Place(Request{Bead: "tk-new", Under: "tk-epic"})
			if err != nil {
				t.Fatalf("Place: %v", err)
			}
			if w.index("SLING") >= 0 || len(w.arms) != 1 || w.arms[0].Target != pool || !strings.Contains(w.arms[0].Reason, tc.why) {
				t.Fatalf("lines %v, arms %+v; want one arm for %s naming %s, and no sling", w.lines(), w.arms, pool, tc.why)
			}
			if !strings.Contains(out.How, "armed for "+pool+", held by "+tc.why) {
				t.Errorf("how = %q", out.How)
			}
			if slices.Contains(w.row("tk-new").Labels, "hold:mayor") {
				t.Errorf("the hold stayed on an armed placement")
			}
		})
	}
}

func TestPlaceRefusesWhatItDoesNotPlace(t *testing.T) {
	for _, tc := range []struct {
		name string
		req  Request
		prep func(*fake.Store)
		want string
	}{
		{"both placements", Request{Bead: "tk-new", Under: "tk-epic", Standalone: true}, nil, "two placements"},
		{"neither placement", Request{Bead: "tk-new"}, nil, "--under <parent>"},
		{"a shift with no parent", Request{Bead: "tk-new", Standalone: true, Shift: "+1"}, nil, "--shift ranks a member"},
		{"a shift that is no number", Request{Bead: "tk-new", Under: "tk-epic", Shift: "up"}, nil, "not a signed integer"},
		{"a bare route", Request{Bead: "tk-new", Standalone: true, Route: "polecat"}, nil, "not rig-qualified"},
		{"its own parent", Request{Bead: "tk-new", Under: "tk-new"}, nil, "its own parent"},
		{"a closed bead", Request{Bead: "tk-new", Standalone: true}, func(s *fake.Store) {
			s.Put(fake.Bead{ID: "tk-new", Status: "closed", IssueType: "task", Labels: []string{"hold:mayor"}})
		}, "is closed"},
		{"PR-finishing work", Request{Bead: "tk-new", Under: "tk-epic"}, func(s *fake.Store) {
			s.Put(fake.Bead{ID: "tk-new", Status: "open", IssueType: "task", Labels: []string{"hold:mayor"}, Metadata: map[string]string{"anchor_bead": "tk-anc"}})
		}, "PR-finishing work of tk-anc"},
		{"no hold and no dispatch", Request{Bead: "tk-new", Standalone: true}, func(s *fake.Store) {
			s.Put(fake.Bead{ID: "tk-new", Status: "open", IssueType: "task"})
		}, "Hold it first, then place it: " + unnamed + `gctk bead hold-for-placement tk-new --reason "<why it waits for placement>" --db /rig/.beads.`},
		{"hold:external beside", Request{Bead: "tk-new", Standalone: true}, func(s *fake.Store) {
			s.Put(fake.Bead{ID: "tk-new", Status: "open", IssueType: "task", Labels: []string{"hold:mayor", " Hold:External"}})
		}, "also carries Hold:External"},
		{"a status set on purpose", Request{Bead: "tk-new", Standalone: true}, func(s *fake.Store) {
			s.Put(fake.Bead{ID: "tk-new", Status: "blocked", IssueType: "task", Labels: []string{"hold:mayor"}})
		}, "is blocked"},
		{"standalone with a parent", Request{Bead: "tk-new", Standalone: true}, func(s *fake.Store) {
			s.Put(fake.Bead{ID: "tk-new", Status: "open", IssueType: "task", Labels: []string{"hold:mayor"},
				Edges: []gcbd.Edge{{Type: gcbd.EdgeParentChild, ID: "tk-epic", Status: "open"}}})
		}, "--under tk-epic"},
		{"a closed parent", Request{Bead: "tk-new", Under: "tk-epic"}, func(s *fake.Store) {
			s.Put(fake.Bead{ID: "tk-epic", Status: "closed", IssueType: "epic"})
		}, "tk-epic is closed"},
		{"armed for another pool", Request{Bead: "tk-new", Under: "tk-epic"}, func(s *fake.Store) {
			s.Put(fake.Bead{ID: "tk-new", Status: "open", IssueType: "task", Labels: []string{"hold:mayor"},
				Metadata: map[string]string{"gc.dispatch_when_ready": "gc-toolkit/gc-toolkit.other", "gc.dispatch_when_ready_armed_at": "t"}})
		}, "Disarm it, then run again: " + unnamed + "gctk bead disarm tk-new --reason 'placed to " + pool + "' --db /rig/.beads && " + unnamed + "gctk bead place tk-new --under tk-epic --db /rig/.beads."},
		{"armed for its validating closer", Request{Bead: "tk-new", Under: "tk-epic"}, func(s *fake.Store) {
			s.Put(fake.Bead{ID: "tk-new", Status: "open", IssueType: "task", Labels: []string{"hold:mayor"},
				Metadata: map[string]string{"gc.dispatch_when_ready": "gc-toolkit/gc-toolkit.other", "gc.dispatch_when_ready_armed_at": "t",
					"gc.dispatch_when_ready_args": `["--on","mol-validate-close"]`}})
		}, "Lift its hold and keep the arm: gc bd update tk-new --remove-label 'hold:mayor' --db /rig/.beads"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			if tc.prep != nil {
				tc.prep(w.store)
			}
			_, err := w.p.Place(tc.req)
			if !Refused(err) || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Place = %v, want a refusal naming %q", err, tc.want)
			}
			if len(w.store.Writes())+len(w.rt.Slings())+len(w.arms)+len(w.rt.Scripts()) != 0 {
				t.Errorf("a refusal acted: %v", w.lines())
			}
		})
	}
}

// A bead with no hold that a dispatch already shows is placed already, and
// nothing is written.
func TestPlaceOfABeadPlacedAlready(t *testing.T) {
	for _, tc := range []struct {
		name string
		bead fake.Bead
		want string
	}{
		{"assigned", fake.Bead{Assignee: "polecat-1"}, "assigned to polecat-1"},
		{"routed", fake.Bead{Metadata: map[string]string{"gc.routed_to": pool}}, "routed to " + pool},
		{"armed", fake.Bead{Metadata: map[string]string{"gc.dispatch_when_ready": pool, "gc.dispatch_when_ready_armed_at": "t"}}, "armed for " + pool},
		{"landing", fake.Bead{Metadata: map[string]string{"merge_result": "pull_request"}}, "merge_result=pull_request"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			b := tc.bead
			b.ID, b.Status, b.IssueType = "tk-new", "open", "task"
			w.store.Put(b)
			out, err := w.p.Place(Request{Bead: "tk-new", Under: "tk-epic"})
			if err != nil || !out.Already || !strings.Contains(out.How, tc.want) {
				t.Fatalf("Place = %+v, %v; want placed already, naming %q", out, err, tc.want)
			}
			if len(w.store.Writes())+len(w.rt.Slings()) != 0 {
				t.Errorf("a placed bead was written: %v", w.lines())
			}
		})
	}
}

// liveRun pours a live run of formula for bead. A first reaction's run records
// its subject's arrival held, as the sling records it on a held bead.
func liveRun(s *fake.Store, bead, root, formula string) {
	s.Put(fake.Bead{ID: root + "-cv", Status: "open", IssueType: "convoy", Edges: []gcbd.Edge{{Type: "tracks", ID: bead, Status: "open"}}})
	meta := map[string]string{"gc.kind": "workflow", "gc.input_convoy_id": root + "-cv", "gc.formula_name": formula}
	if formula == "mol-first-reaction" {
		meta["gc.graphv2_vars.v1"] = `{"arrival":"held","binding_prefix":"gc-toolkit."}`
	}
	s.Put(fake.Bead{ID: root, Status: "in_progress", Metadata: meta})
}

// A run and an arm say what they are by the marks a formula gives its steps,
// and their formula's name decides nothing. A live run whose step carries the
// first reaction's mark is no dispatch, so the placement slings the bead, and
// a run without it is the dispatch, so the placement sends nothing more. An
// arm for another pool whose formula declares the closer's mark, as the city
// resolves it, is a wait's check, which the placement refuses to replace with
// the lift that lets it run, and one whose formula declares none is another
// course, which it refuses with the disarm. Each pairs a formula the pack ships
// with one it does not. A formula the city does not resolve leaves whether the
// arm is a closer's untold, and nothing is written.
func TestPlaceReadsRunsAndArmsByTheirMarks(t *testing.T) {
	for _, formula := range []string{"mol-first-reaction", "mol-triage-from-another-pack"} {
		for _, marked := range []bool{true, false} {
			t.Run(fmt.Sprintf("a live run of %s marked %v", formula, marked), func(t *testing.T) {
				w := newWorld(t)
				liveRun(w.store, "tk-new", "tk-r1", formula)
				step := map[string]string{"gc.root_bead_id": "tk-r1", "gc.step_ref": formula + ".react"}
				if marked {
					step["first_reaction"] = "true"
				}
				w.store.Put(fake.Bead{ID: "tk-r1.react", Status: "in_progress", Metadata: step})
				out, err := w.p.Place(Request{Bead: "tk-new", Under: "tk-epic"})
				if err != nil {
					t.Fatalf("Place: %v", err)
				}
				if marked != (len(w.rt.Slings()) == 1) || marked == strings.Contains(out.How, "live run tk-r1") {
					t.Errorf("Place = %+v, slings %v; want a sling %v", out, w.rt.Slings(), marked)
				}
			})
		}
	}
	for _, formula := range []string{"mol-validate-close", "mol-check-from-another-pack"} {
		for _, marked := range []bool{true, false} {
			t.Run(fmt.Sprintf("an arm for %s declaring the closer's mark %v", formula, marked), func(t *testing.T) {
				w := newWorld(t)
				w.rt.Steps[formula] = []map[string]string{{"gc.kind": "workflow"}, {"gc.continuation_group": "main"}}
				if marked {
					w.rt.Steps[formula][1]["validating_closer"] = "true"
				}
				w.store.Put(fake.Bead{ID: "tk-new", Status: "open", IssueType: "task", Labels: []string{"hold:mayor"},
					Metadata: map[string]string{"gc.dispatch_when_ready": "gc-toolkit/gc-toolkit.other", "gc.dispatch_when_ready_armed_at": "t",
						"gc.dispatch_when_ready_args": `["--on","` + formula + `"]`}})
				_, err := w.p.Place(Request{Bead: "tk-new", Under: "tk-epic"})
				want := "is already armed for gc-toolkit/gc-toolkit.other on " + formula + ", and this placement would send it to " + pool
				if marked {
					want = "is armed for its validating closer (" + formula + ") on gc-toolkit/gc-toolkit.other"
				}
				if !Refused(err) || !strings.Contains(err.Error(), want) {
					t.Fatalf("Place = %v, want a refusal naming %q", err, want)
				}
				if len(w.store.Writes())+len(w.rt.Slings())+len(w.arms) != 0 {
					t.Errorf("a refusal acted: %v", w.lines())
				}
			})
		}
	}
	t.Run("an arm for a formula that does not resolve", func(t *testing.T) {
		w := newWorld(t)
		w.store.Put(fake.Bead{ID: "tk-new", Status: "open", IssueType: "task", Labels: []string{"hold:mayor"},
			Metadata: map[string]string{"gc.dispatch_when_ready": "gc-toolkit/gc-toolkit.other", "gc.dispatch_when_ready_armed_at": "t",
				"gc.dispatch_when_ready_args": `["--on","mol-gone"]`}})
		_, err := w.p.Place(Request{Bead: "tk-new", Under: "tk-epic"})
		if err == nil || Refused(err) || !strings.Contains(err.Error(), "whether the arm is its validating closer's cannot be told") {
			t.Fatalf("Place = %v, want an error that names what it could not tell", err)
		}
		if len(w.store.Writes())+len(w.rt.Slings())+len(w.arms) != 0 {
			t.Errorf("an error acted: %v", w.lines())
		}
	})
}

// A held bead with a live run is dispatched already: the next placement lifts
// its hold and dispatches nothing more.
func TestPlaceReadsALiveRunAsTheDispatch(t *testing.T) {
	w := newWorld(t)
	liveRun(w.store, "tk-new", "tk-r1", "mol-polecat-work")
	out, err := w.p.Place(Request{Bead: "tk-new", Under: "tk-epic"})
	if err != nil || !strings.Contains(out.How, "already dispatched (live run tk-r1)") || len(w.rt.Slings()) != 0 {
		t.Fatalf("Place = %+v, %v, slings %v; want the live run read as the dispatch", out, err, w.rt.Slings())
	}
	if slices.Contains(w.row("tk-new").Labels, "hold:mayor") {
		t.Errorf("the hold stayed on")
	}
}

// A dispatch that fails, and each write before it, leaves the hold on, so the
// bead stays in the queue, and names the run that finishes it.
func TestPlaceStoppedPartWayKeepsTheHold(t *testing.T) {
	for _, tc := range []struct {
		name string
		prep func(*world)
		want string
	}{
		{"the route's clear", func(w *world) {
			w.store.Put(fake.Bead{ID: "tk-new", Status: "open", IssueType: "task", Labels: []string{"hold:mayor"}, Metadata: map[string]string{"gc.routed_to": "x/y"}})
			w.store.BeforeUpdate = func(id string, args []string) error { return errors.New("bd refused") }
		}, "--unset-metadata gc.routed_to && " + unnamed + "gctk bead place tk-new --under tk-epic --db /rig/.beads"},
		{"the return from set aside", func(w *world) {
			w.store.Put(fake.Bead{ID: "tk-new", Status: "deferred", IssueType: "task", Labels: []string{"hold:mayor"}})
			w.store.BeforeUpdate = func(id string, args []string) error { return errors.New("bd refused") }
		}, "the write that returns it to open did not land"},
		{"the link's removal", func(w *world) {
			w.store.Put(fake.Bead{ID: "tk-new", Status: "open", IssueType: "task", Labels: []string{"hold:mayor"},
				Edges: []gcbd.Edge{{Type: gcbd.EdgeRelatesTo, ID: "tk-epic", Status: "open"}}})
			w.store.UnrelateErr = errors.New("bd refused")
		}, "relates-to link to tk-epic did not land"},
		{"the parent", func(w *world) {
			w.store.BeforeUpdate = func(id string, args []string) error { return errors.New("bd refused") }
		}, "did not take tk-epic as its parent"},
		{"the shift", func(w *world) { w.scriptFails = "move" }, "the shift +1 on tk-new did not land"},
		{"the settle", func(w *world) { w.scriptFails = "settle" }, "did not settle at its priority"},
		{"the sling", func(w *world) { w.slingCode = 1 }, "gc sling did not send tk-new"},
		{"the arm", func(w *world) {
			w.store.Put(fake.Bead{ID: "tk-blk", Status: "open", IssueType: "task"})
			w.store.Put(fake.Bead{ID: "tk-new", Status: "open", IssueType: "task", Labels: []string{"hold:mayor"},
				Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "tk-blk", Status: "open"}}})
			w.store.List("tk-new", "tk-blk")
			w.store.Mark("tk-new")
			w.armErr = errors.New("simulated")
		}, "the arm did not land"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			tc.prep(w)
			shift, flag := "", ""
			if tc.name == "the shift" {
				shift, flag = "+1", " --shift +1"
			}
			_, err := w.p.Place(Request{Bead: "tk-new", Under: "tk-epic", Shift: shift})
			again := unnamed + "gctk bead place tk-new --under tk-epic" + flag + " --db /rig/.beads"
			if err == nil || Refused(err) || !strings.Contains(err.Error(), tc.want) || !strings.HasSuffix(err.Error(), again) {
				t.Fatalf("Place = %v, want a stop naming %q that ends in the run that finishes it, %q", err, tc.want, again)
			}
			if !slices.Contains(w.row("tk-new").Labels, "hold:mayor") {
				t.Errorf("a stop at %s lifted the hold", tc.name)
			}
		})
	}
}

// A stop at the lift names the lift by hand, which dispatches nothing, since
// another placement could dispatch the bead again once its run has ended.
func TestPlaceStoppedAtTheLiftNamesTheLiftByHand(t *testing.T) {
	w := newWorld(t)
	w.store.BeforeUpdate = func(id string, args []string) error {
		if slices.Contains(args, "--remove-label") {
			return errors.New("bd refused")
		}
		return nil
	}
	_, err := w.p.Place(Request{Bead: "tk-new", Standalone: true})
	if err == nil || !strings.Contains(err.Error(), "gc bd update tk-new --remove-label 'hold:mayor' --append-notes 'Placed at") || !strings.Contains(err.Error(), "--db /rig/.beads") {
		t.Fatalf("Place = %v, want the lift by hand named", err)
	}
	if len(w.rt.Slings()) != 1 {
		t.Errorf("slings = %v, want the one dispatch", w.rt.Slings())
	}
}

// An arm the bead carries for where this placement sends it is the dispatch an
// earlier placement made: a second run keeps it and finishes the lift.
func TestPlaceKeepsAnArmForTheSamePlacement(t *testing.T) {
	for _, tc := range []struct {
		name, args, formula string
		judged              bool
	}{
		{"the same formula", `["--on","mol-x"]`, "mol-x", false},
		{"the pool's default, which the arm verb judges", `["--on","mol-polecat-work"]`, "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			w.store.Put(fake.Bead{ID: "tk-new", Status: "open", IssueType: "task", Labels: []string{"hold:mayor"},
				Metadata: map[string]string{"gc.dispatch_when_ready": pool, "gc.dispatch_when_ready_armed_at": "t", "gc.dispatch_when_ready_args": tc.args}})
			out, err := w.p.Place(Request{Bead: "tk-new", Under: "tk-epic", Formula: tc.formula})
			if err != nil || !strings.HasPrefix(out.How, "already armed for "+pool) || len(w.rt.Slings()) != 0 {
				t.Fatalf("Place = %+v, %v, slings %v; want the arm kept and nothing slung", out, err, w.rt.Slings())
			}
			if got := len(w.arms) == 1; got != tc.judged {
				t.Errorf("arms %+v; the arm verb judged it: %v, want %v", w.arms, got, tc.judged)
			}
			if slices.Contains(w.row("tk-new").Labels, "hold:mayor") {
				t.Errorf("the hold stayed on")
			}
		})
	}
}

// An arm whose record does not decode reads as naming no formula, as an arm for
// the pool's default does, so the arm verb judges it, and its refusal stops the
// placement with the hold on and nothing written or slung.
func TestPlaceSendsAnArmTheStartCannotReadToTheArmVerb(t *testing.T) {
	w := newWorld(t)
	w.store.Put(fake.Bead{ID: "tk-new", Status: "open", IssueType: "task", Labels: []string{"hold:mayor"},
		Metadata: map[string]string{"gc.dispatch_when_ready": pool, "gc.dispatch_when_ready_armed_at": "t", "gc.dispatch_when_ready_args": `["--var","x=y"]`}})
	w.armErr = errors.New("refused: tk-new carries an arm the start cannot read (its sling arguments name no formula alone). Disarm it, then arm it again")
	_, err := w.p.Place(Request{Bead: "tk-new", Standalone: true})
	if !Refused(err) || !strings.Contains(err.Error(), "cannot read") || !strings.Contains(err.Error(), unnamed+"gctk bead disarm tk-new --reason") {
		t.Fatalf("Place = %v, want the arm verb's refusal and the disarm named", err)
	}
	if len(w.arms) != 1 || len(w.store.Writes())+len(w.rt.Slings())+len(w.rt.Scripts()) != 0 {
		t.Errorf("arms %+v, log %v; want the arm verb asked once and nothing written, slung or run", w.arms, w.lines())
	}
	if !slices.Contains(w.row("tk-new").Labels, "hold:mayor") {
		t.Errorf("the hold was lifted")
	}
}

// gc sling's exit 3 says a live run of the formula already works the bead, and
// the placement finishes its lift.
func TestPlaceTakesALiveRunsRefusalAsTheDispatch(t *testing.T) {
	w := newWorld(t)
	w.slingCode = 3
	out, err := w.p.Place(Request{Bead: "tk-new", Under: "tk-epic", Formula: "mol-x"})
	if err != nil || out.How != "a live run of mol-x already works it, and gc sling refused to start another" {
		t.Fatalf("Place = %+v, %v", out, err)
	}
	if slices.Contains(w.row("tk-new").Labels, "hold:mayor") {
		t.Errorf("the hold stayed on")
	}
}

func TestPlaceNamesTheRigsPolecatPool(t *testing.T) {
	w := newWorld(t)
	w.rt.Roster = nil
	_, err := w.p.Place(Request{Bead: "tk-new", Standalone: true})
	if err == nil || !strings.Contains(err.Error(), "could not name the polecat pool of rig gc-toolkit") {
		t.Fatalf("Place = %v, want no pool named", err)
	}
	w = newWorld(t)
	w.rt.RosterErr = fmt.Errorf("gc agent list did not answer")
	if _, err := w.p.Place(Request{Bead: "tk-new", Standalone: true}); err == nil || len(w.store.Writes()) != 0 {
		t.Fatalf("Place over an unread roster = %v, writes %v; want nothing written", err, w.store.Writes())
	}
}

// A placement holds the bead's acceptance lock from its read to its last
// write, as a first reaction's exit does, and refuses with nothing written
// while another holds it, naming the placement to run again.
func TestPlaceTakesTheAcceptanceLock(t *testing.T) {
	w := newWorld(t)
	unlock, holder, err := recommendation.LockBead(w.rt, "tk-new")
	if err != nil || unlock == nil {
		t.Fatalf("LockBead = %v, %q; want the lock", err, holder)
	}
	before := len(w.store.Writes())
	_, err = w.p.Place(Request{Bead: "tk-new", Under: "tk-epic"})
	if !Refused(err) || !strings.Contains(err.Error(), "holds its acceptance lock") ||
		!strings.Contains(err.Error(), "gctk bead place tk-new --under tk-epic") {
		t.Fatalf("a placement while the lock is held: %v; want it refused, naming the lock and the placement to run again", err)
	}
	if len(w.store.Writes()) != before || len(w.rt.Slings()) != 0 {
		t.Errorf("a placement refused for the lock wrote %v and slung %v", w.store.Writes()[before:], w.rt.Slings())
	}
	unlock()
	if _, err := w.p.Place(Request{Bead: "tk-new", Under: "tk-epic"}); err != nil || len(w.rt.Slings()) != 1 {
		t.Fatalf("once the lock is free: %v, slings %v; want it slung", err, w.rt.Slings())
	}
}

// reactionCity is the city a reaction's takeaway reaches in a test.
type reactionCity struct {
	*rtfake.Runtime
	*rtfake.Roster
}

// reactions is a first reaction's verb over the world's store and city, with
// the real takeaway, as the reaction's session runs it. A disarm the takeaway
// makes goes in the world's log.
func (w *world) reactions() *rx.Reactions {
	tk := &takeaway.Takeaways{Ledger: w.p.Ledger, City: reactionCity{w.rt, &rtfake.Roster{}}, Scripts: "/pack/scripts",
		Self: []string{"reaction-session"}, Now: w.p.Now}
	tk.Disarm = func(id, reason string) (string, error) {
		w.add("DISARM " + id)
		return "", nil
	}
	return &rx.Reactions{Ledger: w.p.Ledger, Runtime: w.rt, Rig: "gc-toolkit", Takeaway: tk.Take}
}

// reacting puts a first reaction's live run on tk-new as its sling pours it on
// a held bead, with the run's step claimed by the reaction's session and
// carrying the first reaction's mark.
func (w *world) reacting() {
	liveRun(w.store, "tk-new", "tk-react", "mol-first-reaction")
	w.store.Put(fake.Bead{ID: "tk-react-step", Status: "in_progress", Assignee: "reaction-session",
		Metadata: map[string]string{"gc.root_bead_id": "tk-react", "gc.step_ref": "mol-first-reaction.react", "first_reaction": "true"}})
}

// A placement and a first reaction's exit both hold the bead's acceptance
// lock, so the two never both send the bead on. A close exit made while a
// placement holds the lock refuses with nothing written, where it would
// otherwise sling the validating closer beside the placement's build. Run
// again once the placement has sent the bead on, it lands its headline alone,
// keeps the placement's lift of the hold and ends no run.
func TestAReactionExitLeavesAPlacementThatRacedIt(t *testing.T) {
	w := newWorld(t)
	paused, resume := make(chan struct{}), make(chan struct{})
	script := w.rt.OnScript
	w.rt.OnScript = func(c rtfake.Call) gascity.Result {
		if c.Name == "queue-priority.sh" && len(c.Args) > 0 && c.Args[0] == "settle" {
			close(paused)
			<-resume
		}
		return script(c)
	}
	sling := w.rt.OnSling
	w.rt.OnSling = func(s gascity.Sling) gascity.SlingResult {
		root, formula := "tk-build", "mol-polecat-work"
		if s.Formula == "mol-validate-close" {
			root, formula = "tk-closer", s.Formula
		}
		liveRun(w.store, s.Bead, root, formula)
		return sling(s)
	}
	placed := make(chan error, 1)
	go func() {
		_, err := w.p.Place(Request{Bead: "tk-new", Under: "tk-epic"})
		placed <- err
	}()
	<-paused
	r := w.reactions()
	w.reacting()
	if refused, err := r.Check("tk-new", "tk-react"); err != nil || refused != nil {
		t.Fatalf("the reaction's check: %v, %v; want it to react", refused, err)
	}
	exit := &rx.Dispose{Bead: "tk-new", Disposition: rx.Close, Route: pool, Run: "tk-react",
		Takeaway: "done already", Reason: "fixed on main"}
	if _, err := r.Dispose(exit); err == nil || !strings.Contains(err.Error(), "holds its acceptance lock") {
		t.Errorf("the exit while the placement runs: %v; want it refused for the lock", err)
	}
	close(resume)
	if err := <-placed; err != nil {
		t.Fatalf("the placement: %v", err)
	}
	if _, err := r.Dispose(exit); err != nil {
		t.Fatalf("the exit once the placement has finished: %v", err)
	}
	for _, c := range w.rt.Scripts() {
		if c.Name == "run-cancel.sh" {
			t.Fatalf("the exit ended a run: run-cancel.sh %s", strings.Join(c.Args, " "))
		}
	}
	if s := w.rt.Slings(); len(s) != 1 || s[0].Formula == "mol-validate-close" {
		t.Errorf("slings %+v; want the placement's build alone, with no closer beside it", s)
	}
	row := w.row("tk-new")
	if slices.Contains(row.Labels, "hold:mayor") || row.Metadata["gc.takeaway_at"] == "" || !strings.Contains(row.Notes, "done already") ||
		strings.Contains(row.Notes, "Close brief") {
		t.Errorf("after the exit: labels %v, headline's time %q, notes %q; want the placement's lift kept and the headline landed alone",
			row.Labels, row.Metadata["gc.takeaway_at"], row.Notes)
	}
}

// A placement made while a first reaction's run is live on the bead goes
// through as one made with none: it slings the bead's build, or arms it behind
// an open blocker, and lifts the hold. The reaction then leaves the bead as
// placed. The check of a run that had not started reading refuses the bead
// the build or the arm now sends, and the exit of a run that had started lands
// its headline alone, whichever exit it takes. An exit on a bead that is no
// longer open writes nothing (TestAnExitWritesOnlyToAnOpenSubject, in the
// reaction package).
func TestAPlacementDuringAFirstReactionGoesThrough(t *testing.T) {
	for _, placed := range []struct {
		name         string
		prep         func(*world)
		slings, arms int
		refusal      int
		refusedFor   string
	}{
		{"slung", func(w *world) {
			sling := w.rt.OnSling
			w.rt.OnSling = func(s gascity.Sling) gascity.SlingResult {
				liveRun(w.store, s.Bead, "tk-build", "mol-polecat-work")
				return sling(s)
			}
		}, 1, 0, rx.Driven, "a live workflow already works it (tk-build"},
		{"armed behind an open blocker", func(w *world) {
			w.store.Put(fake.Bead{ID: "tk-blk", Title: "first", Status: "open", IssueType: "task"})
			w.store.Put(fake.Bead{ID: "tk-new", Title: "new work", Status: "open", IssueType: "task", Priority: 2, Labels: []string{"hold:mayor"},
				Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "tk-blk", Status: "open", Title: "first"}}})
			w.store.List("tk-new", "tk-blk")
			w.store.Mark("tk-new")
			armIt := w.p.Arm
			w.p.Arm = func(req arm.Request) (string, error) {
				b := w.row(req.ID)
				meta := maps.Clone(b.Metadata)
				if meta == nil {
					meta = map[string]string{}
				}
				meta["gc.dispatch_when_ready"] = req.Target
				meta["gc.dispatch_when_ready_args"] = "[]"
				meta["gc.dispatch_when_ready_armed_by"] = "gc-toolkit/gc-toolkit.po"
				meta["gc.dispatch_when_ready_armed_at"] = "2026-11-20T06:00:00Z"
				b.Metadata = meta
				w.store.Put(b)
				return armIt(req)
			}
		}, 0, 1, rx.Decided, "an arm to " + pool},
	} {
		for _, exit := range []rx.Dispose{
			{Disposition: rx.Actionable, Route: pool},
			{Disposition: rx.Blocked, WaitingOn: []string{"tk-epic"}},
			{Disposition: rx.Close, Route: pool},
			{Disposition: rx.Ruling},
			{Disposition: rx.Recommend, RecommendedFormula: "mol-x"},
		} {
			t.Run(placed.name+"/"+exit.Disposition, func(t *testing.T) {
				w := newWorld(t)
				placed.prep(w)
				w.reacting()
				if _, err := w.p.Place(Request{Bead: "tk-new", Standalone: true}); err != nil {
					t.Fatalf("a placement while a first reaction's run is live: %v; want it placed", err)
				}
				slings, arms := len(w.rt.Slings()), len(w.arms)
				if slings != placed.slings || arms != placed.arms || slices.Contains(w.row("tk-new").Labels, "hold:mayor") {
					t.Fatalf("after the placement: slings %+v, arms %+v, labels %v; want it %s with its hold lifted",
						w.rt.Slings(), w.arms, w.row("tk-new").Labels, placed.name)
				}

				r := w.reactions()
				if refused, err := r.Check("tk-new", "tk-react"); err != nil || refused == nil || refused.Code != placed.refusal ||
					!strings.Contains(refused.Why, placed.refusedFor) {
					t.Errorf("the check of a run that had not started reading: %+v, %v; want refusal %d for %q", refused, err, placed.refusal, placed.refusedFor)
				}

				before, edges := len(w.lines()), w.row("tk-new").Edges
				exit.Bead, exit.Run, exit.Takeaway, exit.Reason = "tk-new", "tk-react", "reaction exit", "fixture"
				if _, err := r.Dispose(&exit); err != nil {
					t.Fatalf("the %s exit of a run that had started reading: %v", exit.Disposition, err)
				}
				row := w.row("tk-new")
				if row.Metadata["gc.takeaway_at"] == "" || !strings.Contains(row.Notes, "reaction exit") {
					t.Errorf("the %s exit: notes %q; want its headline", exit.Disposition, row.Notes)
				}
				if got := w.lines()[before:]; len(got) != 1 || !strings.HasPrefix(got[0], "UPDATE tk-new ") {
					t.Errorf("the %s exit wrote %q; want its headline's one update alone", exit.Disposition, got)
				}
				if len(w.rt.Slings()) != slings || len(w.arms) != arms || slices.Contains(row.Labels, "hold:mayor") ||
					!slices.Equal(row.Edges, edges) || strings.Contains(row.Notes, "Close brief") {
					t.Errorf("after the %s exit: slings %+v, arms %+v, labels %v, edges %v; want the placement as it was",
						exit.Disposition, w.rt.Slings(), w.arms, row.Labels, row.Edges)
				}
				for _, c := range w.rt.Scripts() {
					if c.Name == "run-cancel.sh" || c.Name == "human-gate.sh" {
						t.Errorf("the %s exit ran %s %s", exit.Disposition, c.Name, strings.Join(c.Args, " "))
					}
				}
			})
		}
	}
}

// A caller runs a command a placement prints in a fresh shell, so each gctk
// call in it gets the scripts directory the placement was handed and the store
// it names, whatever that shell holds.
func TestEachPrintedCommandRunsInAFreshShell(t *testing.T) {
	const scripts = "/pack/the pack's scripts"
	armedFor := func(target, args string) func(*world) {
		return func(w *world) {
			meta := map[string]string{"gc.dispatch_when_ready": target, "gc.dispatch_when_ready_armed_at": "t"}
			if args != "" {
				meta["gc.dispatch_when_ready_args"] = args
			}
			w.store.Put(fake.Bead{ID: "tk-new", Status: "open", IssueType: "task", Labels: []string{"hold:mayor"}, Metadata: meta})
		}
	}
	for _, c := range []struct {
		name        string
		setup       func(*world)
		req         Request
		from, until string
		calls       [][]string
	}{
		{"a run again", func(w *world) { w.scriptFails = "settle" },
			Request{Bead: "tk-new", Under: "tk-epic", Shift: "+1", Route: "gc-toolkit/gc-toolkit.other", Formula: "mol-x"},
			"Run again once it can settle: ", "", [][]string{
				{"bead", "place", "tk-new", "--under", "tk-epic", "--shift", "+1", "--route", "gc-toolkit/gc-toolkit.other", "--on", "mol-x", "--db", "/rig/.beads"}}},
		{"the route's clear by hand and the run again", func(w *world) {
			w.store.Put(fake.Bead{ID: "tk-new", Status: "open", IssueType: "task", Labels: []string{"hold:mayor"}, Metadata: map[string]string{"gc.routed_to": "x/y"}})
			w.store.BeforeUpdate = func(string, []string) error { return errors.New("bd refused") }
		}, Request{Bead: "tk-new", Standalone: true},
			"Clear it by hand, then run again: ", "", [][]string{
				{"bead", "place", "tk-new", "--standalone", "--db", "/rig/.beads"}}},
		{"the hold to make first", func(w *world) {
			w.store.Put(fake.Bead{ID: "tk-new", Status: "open", IssueType: "task"})
		}, Request{Bead: "tk-new", Standalone: true},
			"Hold it first, then place it: ", ". Nothing was written", [][]string{
				{"bead", "hold-for-placement", "tk-new", "--reason", "<why it waits for placement>", "--db", "/rig/.beads"}}},
		{"the disarm and the run again", armedFor("gc-toolkit/gc-toolkit.other", ""), Request{Bead: "tk-new", Under: "tk-epic"},
			"Disarm it, then run again: ", ". Nothing was written", [][]string{
				{"bead", "disarm", "tk-new", "--reason", "placed to " + pool, "--db", "/rig/.beads"},
				{"bead", "place", "tk-new", "--under", "tk-epic", "--db", "/rig/.beads"}}},
		{"the closer's disarm and the run again", armedFor("gc-toolkit/gc-toolkit.other", `["--on","mol-validate-close"]`), Request{Bead: "tk-new", Under: "tk-epic"},
			"disarm it, then run again: ", ". Nothing was written", [][]string{
				{"bead", "disarm", "tk-new", "--reason", "placed as work instead of waiting for its validating closer", "--db", "/rig/.beads"},
				{"bead", "place", "tk-new", "--under", "tk-epic", "--db", "/rig/.beads"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newWorld(t)
			w.p.Scripts = scripts
			c.setup(w)
			_, err := w.p.Place(c.req)
			if err == nil {
				t.Fatalf("Place(%+v) succeeded, want a message that prints a command", c.req)
			}
			_, command, ok := strings.Cut(err.Error(), c.from)
			if !ok {
				t.Fatalf("%q prints nothing after %q", err, c.from)
			}
			if c.until != "" {
				command, _, _ = strings.Cut(command, c.until)
			}
			got := runInAFreshShell(t, command)
			if len(got) != len(c.calls) {
				t.Fatalf("%q made the gctk calls %q, want %q", command, got, c.calls)
			}
			for i, call := range got {
				if call[0] != scripts || !slices.Equal(call[1:], c.calls[i]) {
					t.Errorf("%q made the gctk call %q, want %q with the scripts directory %q", command, call, c.calls[i], scripts)
				}
			}
		})
	}
}

// runInAFreshShell runs command in /bin/sh with nothing in its environment but
// a PATH whose gctk and gc are stand-ins, and returns each gctk call it made:
// the scripts directory the call got, then its arguments. The gc stand-in
// exits 0, as a write by hand that lands.
func runInAFreshShell(t *testing.T, command string) [][]string {
	t.Helper()
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	for name, stub := range map[string]string{
		"gctk": "#!/bin/sh\n" +
			"[ -n \"${GCTK_SCRIPTS_DIR:-}\" ] || { echo 'GCTK_SCRIPTS_DIR names no pack scripts directory' >&2; exit 4; }\n" +
			"{ printf '%s\\0' \"$GCTK_SCRIPTS_DIR\" \"$@\"; printf '\\n'; } >>\"$CALLS\"\n",
		"gc": "#!/bin/sh\nexit 0\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(stub), 0o755); err != nil {
			t.Fatal(err)
		}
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
