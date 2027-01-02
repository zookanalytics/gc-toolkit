package epic

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	rtfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/listing"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing"
)

// The fixture is real gc-toolkit rows, cut from the store by the command its
// about block names: the epic tk-mecvxq2, whose members have all closed, and
// the epic tk-a5mwcic, which has open members and a landed Delivery,
// tk-a5mwcic.2, each with every member; the trial's evaluation of each, closed
// before the last close under its epic and carrying the tracks edge and the
// kind the trial's tasks were given; a park gate; a human gate; and a
// conversation. Each case below changes the rows as the writer it stands for
// writes them.
const fixturePath = "testdata/evaluation.fixture.json"

// The two epics the fixture holds, the Delivery that waits for its ruling
// under the second, and the trial's evaluation of the first.
const (
	doctorEpic = "tk-mecvxq2"
	suiteEpic  = "tk-a5mwcic"
	delivery   = "tk-a5mwcic.2"
	trialEval  = "tk-laxxypo"
)

// thePool is the rig's evaluation pool as the city's roster names it.
const thePool = "gc-toolkit/gc-toolkit.polecat-top"

type fixtureRow struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Status      string            `json:"status"`
	IssueType   string            `json:"issue_type"`
	Priority    int               `json:"priority"`
	Assignee    string            `json:"assignee"`
	AwaitType   string            `json:"await_type"`
	Labels      []string          `json:"labels"`
	CreatedAt   string            `json:"created_at"`
	ClosedAt    string            `json:"closed_at"`
	CloseReason string            `json:"close_reason"`
	Metadata    map[string]string `json:"metadata"`
	Deps        []struct {
		DependsOnID string `json:"depends_on_id"`
		Type        string `json:"type"`
	} `json:"dependencies"`
}

// rigStore is the fixture's store, the runtime a pass slings through, and the
// pass over both.
type rigStore struct {
	t     *testing.T
	store *fake.Store
	rt    *rtfake.Runtime
	e     *Evaluations
}

func newRigStore(t *testing.T) *rigStore {
	t.Helper()
	raw, err := os.ReadFile(filepath.FromSlash(fixturePath))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Rows []fixtureRow `json:"rows"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("%s: %v", fixturePath, err)
	}
	s := fake.New()
	s.IDPrefix = "tk"
	for _, r := range f.Rows {
		b := fake.Bead{ID: r.ID, Title: r.Title, Status: r.Status, IssueType: r.IssueType, Priority: r.Priority,
			Assignee: r.Assignee, AwaitType: r.AwaitType, Labels: r.Labels, CreatedAt: r.CreatedAt, ClosedAt: r.ClosedAt,
			CloseReason: r.CloseReason, Metadata: map[string]string{}}
		for k, v := range r.Metadata {
			b.Metadata[k] = v
		}
		for _, d := range r.Deps {
			b.Edges = append(b.Edges, gcbd.Edge{Type: d.Type, ID: d.DependsOnID})
		}
		s.Put(b)
	}
	rt := &rtfake.Runtime{Roster: []gascity.Agent{
		{QualifiedName: "another/gc-toolkit.polecat-top", Name: "polecat-top", Dir: "another", Scope: "rig"},
		{QualifiedName: "gc-toolkit/gc-toolkit.polecat", Name: "polecat", Dir: "gc-toolkit", Scope: "rig"},
		{QualifiedName: thePool, Name: "polecat-top", Dir: "gc-toolkit", Scope: "rig"},
		{QualifiedName: "gc-toolkit/gc-toolkit.refinery", Name: "refinery", Dir: "gc-toolkit", Scope: "rig"},
	}}
	return &rigStore{t: t, store: s, rt: rt, e: &Evaluations{Ledger: ledger.New(s), Runtime: rt, Rig: "gc-toolkit", Locks: t.TempDir()}}
}

// edit changes one row of the store.
func (w *rigStore) edit(id string, f func(*fake.Bead)) {
	w.t.Helper()
	b, ok := w.store.Row(id)
	if !ok {
		w.t.Fatalf("the fixture holds no %s", id)
	}
	f(&b)
	w.store.Put(b)
}

// edge gives id an edge of typ onto far, as bd's dep add writes one.
func (w *rigStore) edge(id, typ, far string) {
	w.edit(id, func(b *fake.Bead) { b.Edges = append(b.Edges, gcbd.Edge{Type: typ, ID: far}) })
}

// holdOn makes id wait on gate by its blocks edge, as a park or a human gate
// writes it, and has the store's blocked listing name id held by gate and
// mark it blocked, as bd's blocked rule does once the edge lands. bd's rule
// follows parent-child edges too, so each bead named in beneath is listed held
// by id and marked as well.
func (w *rigStore) holdOn(id, gate string, beneath ...string) {
	w.edge(id, gcbd.EdgeBlocks, gate)
	w.store.List(id, gate)
	w.store.Mark(id)
	for _, c := range beneath {
		w.store.List(c, id)
		w.store.Mark(c)
	}
}

// sweep runs one pass, with a deadline no act reaches, and returns each
// epic's line by its epic.
func (w *rigStore) sweep(dryRun bool) (map[string]Reading, string) {
	w.t.Helper()
	lines := map[string]Reading{}
	summary, err := w.e.Sweep(dryRun, time.Hour, func(r Reading) { lines[r.Epic] = r })
	if err != nil {
		w.t.Fatalf("the pass failed: %v", err)
	}
	return lines, summary
}

// evaluationsFiled is the epic each create filed an evaluation of, by the
// tracks edge in its --deps, in the order filed.
func (w *rigStore) evaluationsFiled() []string {
	var out []string
	for _, c := range w.store.Creates() {
		for i, a := range c.Args {
			if a == "--deps" && i+1 < len(c.Args) {
				for _, d := range strings.Split(c.Args[i+1], ",") {
					if far, ok := strings.CutPrefix(d, "tracks:"); ok {
						out = append(out, far)
					}
				}
			}
		}
	}
	return out
}

// slung is the bead each sling sent, in order.
func (w *rigStore) slung() []string {
	var out []string
	for _, s := range w.rt.Slings() {
		out = append(out, s.Bead)
	}
	return out
}

// Each epic that waits for a ruling and that nothing has judged since its last
// close gets one evaluation: a task in the epic's store, filed in one create
// with its tracks edge onto the epic, its kind and the kind's label, and sent
// to the rig's polecat pool on mol-polecat-report. The trial's evaluation of
// each epic closed before a member under it closed, so it is stale. A Delivery
// that waits for its ruling stands for the epic above it, and the evaluation
// tracks that epic.
func TestAnEpicDueGetsOneEvaluationSentToThePool(t *testing.T) {
	w := newRigStore(t)
	lines, summary := w.sweep(false)
	if got := w.evaluationsFiled(); !slices.Equal(got, []string{suiteEpic, doctorEpic}) && !slices.Equal(got, []string{doctorEpic, suiteEpic}) {
		t.Fatalf("the pass filed evaluations of %v; want one of %s and one of %s", got, doctorEpic, suiteEpic)
	}
	for _, epic := range []string{doctorEpic, suiteEpic} {
		l := lines[epic]
		if l.State != StateDue || l.Outcome != Filed || l.Evaluation == "" {
			t.Errorf("%s: %+v; want due, filed, with the evaluation named", epic, l)
		}
	}
	if got := lines[suiteEpic].Rows; !slices.Equal(got, []string{delivery}) {
		t.Errorf("the rows that stand for %s are %v; want its Delivery %s alone", suiteEpic, got, delivery)
	}
	for _, c := range w.store.Creates() {
		row, _ := w.store.Row(c.ID)
		if row.IssueType != "task" || row.Metadata["task_kind"] != EvaluationKind || !slices.Contains(row.Labels, EvaluationKind) {
			t.Errorf("the evaluation %s is a %s with task_kind %q and labels %v; want a task with the kind and its label", c.ID, row.IssueType, row.Metadata["task_kind"], row.Labels)
		}
		if len(row.Edges) != 1 || row.Edges[0].Type != "tracks" {
			t.Errorf("the evaluation %s carries the edges %+v; want its tracks edge alone", c.ID, row.Edges)
		}
	}
	for _, s := range w.rt.Slings() {
		if s.Target != thePool || s.Formula != "mol-polecat-report" || s.Rig != "gc-toolkit" || s.Merge != "" || s.NoFormula {
			t.Errorf("the sling of %s is %+v; want the rig's polecat-top pool on mol-polecat-report", s.Bead, s)
		}
	}
	if len(w.rt.Slings()) != 2 || len(w.store.Writes()) != 0 {
		t.Errorf("the pass slung %v and wrote %+v; want the two evaluations slung and no update", w.slung(), w.store.Writes())
	}
	if !strings.Contains(summary, "filed and sent 2 evaluation(s)") {
		t.Errorf("the summary is %q", summary)
	}
}

// Two passes that overlap file each evaluation once. The second starts while
// the first is between its read and its last write, in the sling of the first
// evaluation it filed, as a pass that gc order run or a caller starts can
// overlap the order's own. It finds the rig's evaluation lock held, files and
// sends nothing and names the pass that holds it, and the first files and
// sends each evaluation due.
func TestOverlappingPassesFileEachEvaluationOnce(t *testing.T) {
	w := newRigStore(t)
	second := &Evaluations{Ledger: w.e.Ledger, Runtime: w.rt, Rig: w.e.Rig, Locks: w.e.Locks}
	var lines []Reading
	summary, ran := "", false
	w.rt.OnSling = func(gascity.Sling) gascity.SlingResult {
		if !ran {
			ran = true
			var err error
			if summary, err = second.Sweep(false, time.Hour, func(r Reading) { lines = append(lines, r) }); err != nil {
				t.Errorf("the second pass failed: %v", err)
			}
		}
		return gascity.SlingResult{}
	}
	w.sweep(false)
	if !ran {
		t.Fatal("the first pass slung nothing, so no second pass overlapped it")
	}
	if !strings.Contains(summary, "another pass holds rig gc-toolkit's evaluation lock (pid ") || len(lines) != 0 {
		t.Errorf("the second pass said %q and printed %+v; want that another pass holds the lock, naming it, and no line", summary, lines)
	}
	if got := w.evaluationsFiled(); len(got) != 2 || !slices.Contains(got, doctorEpic) || !slices.Contains(got, suiteEpic) {
		t.Errorf("the passes filed evaluations of %v; want one of %s and one of %s", got, doctorEpic, suiteEpic)
	}
	if got := w.slung(); len(got) != 2 {
		t.Errorf("the passes slung %v; want each of the two evaluations once", got)
	}
}

// The description names the epic and the evaluation's skill and nothing
// else, the whole of it, so every evaluation asks for the reads the skill
// holds and none of its own.
func TestTheEvaluationsDescriptionNamesTheEpicAndTheSkillAlone(t *testing.T) {
	const want = "Evaluate epic tk-mecvxq2 by the gc-toolkit.epic-evaluation skill."
	if got := EvaluationBrief(doctorEpic); got != want {
		t.Errorf("EvaluationBrief = %q; want %q", got, want)
	}
	w := newRigStore(t)
	w.sweep(false)
	for _, c := range w.store.Creates() {
		row, _ := w.store.Row(c.ID)
		if !slices.ContainsFunc(row.Edges, func(e gcbd.Edge) bool { return e.ID == doctorEpic }) {
			continue
		}
		if row.Description != want {
			t.Errorf("the evaluation of %s was filed with the description %q; want %q", doctorEpic, row.Description, want)
		}
		epicRow, _ := w.store.Row(doctorEpic)
		if want := "Evaluate epic tk-mecvxq2: " + strings.TrimPrefix(epicRow.Title, "Epic: "); row.Title != want {
			t.Errorf("the evaluation's title is %q; want %q", row.Title, want)
		}
		return
	}
	t.Fatalf("the pass filed no evaluation of %s", doctorEpic)
}

// A park holds an epic when the reader finds it on the epic's row or on a
// bead above it, as `gctk bead park` writes one: a gate with no await type,
// which the parked bead waits on by its blocks edge. The parked epic gets no
// evaluation, and the other still does.
func TestAParkedEpicGetsNoEvaluation(t *testing.T) {
	for name, c := range map[string]struct {
		parked  string
		beneath []string
	}{"on its own row": {doctorEpic, nil}, "on the epic above the Delivery": {suiteEpic, []string{delivery}}} {
		parked := c.parked
		t.Run(name, func(t *testing.T) {
			w := newRigStore(t)
			w.holdOn(parked, "tk-610rh6k", c.beneath...)
			lines, _ := w.sweep(false)
			if slices.Contains(w.evaluationsFiled(), parked) {
				t.Fatalf("the pass filed an evaluation of %s, which a park holds", parked)
			}
			if l := lines[parked]; l.State != StateParked || !strings.Contains(l.Why, "tk-610rh6k") {
				t.Errorf("%s: %+v; want parked, naming the park", parked, l)
			}
			if len(w.evaluationsFiled()) != 1 {
				t.Errorf("the pass filed %v; want the other epic's evaluation", w.evaluationsFiled())
			}
		})
	}
}

// An open evaluation holds off the next, whatever carries it. One a live run
// works, in the shape gc sling pours mol-polecat-report (sampled from the
// trial's run of tk-laxxypo: an input convoy that tracks the task, and a
// graph.v2 root that names the convoy), is running, and the pass sends
// nothing. One that nothing sends and nothing holds, as a sling that failed
// after the create leaves it, is unsent, and the pass sends it and files no
// other.
func TestAnEpicWithAnOpenEvaluationGetsNoOther(t *testing.T) {
	t.Run("a live run works it", func(t *testing.T) {
		w := newRigStore(t)
		w.fileOpenEvaluation("tk-open", doctorEpic)
		running(w.store, "tk-open", "tk-root", "tk-convoy")
		lines, _ := w.sweep(false)
		if slices.Contains(w.evaluationsFiled(), doctorEpic) || slices.Contains(w.slung(), "tk-open") {
			t.Fatalf("the pass filed %v and slung %v; want nothing more for %s", w.evaluationsFiled(), w.slung(), doctorEpic)
		}
		if l := lines[doctorEpic]; l.State != StateRunning || l.Evaluation != "tk-open" || l.Outcome != "" {
			t.Errorf("%s: %+v; want running, naming tk-open", doctorEpic, l)
		}
	})
	t.Run("nothing sends it", func(t *testing.T) {
		w := newRigStore(t)
		w.fileOpenEvaluation("tk-open", doctorEpic)
		w.store.MakeReady("tk-open")
		lines, _ := w.sweep(false)
		if slices.Contains(w.evaluationsFiled(), doctorEpic) {
			t.Fatalf("the pass filed another evaluation of %s beside the open one", doctorEpic)
		}
		if l := lines[doctorEpic]; l.State != StateUnsent || l.Outcome != Sent || l.Evaluation != "tk-open" {
			t.Errorf("%s: %+v; want unsent, then sent", doctorEpic, l)
		}
		if got := w.slung(); !slices.Contains(got, "tk-open") {
			t.Errorf("the pass slung %v; want tk-open among them", got)
		}
	})
	t.Run("a human gate holds it", func(t *testing.T) {
		w := newRigStore(t)
		w.fileOpenEvaluation("tk-open", doctorEpic)
		w.holdOn("tk-open", "tk-drd7vx1")
		lines, _ := w.sweep(false)
		if slices.Contains(w.evaluationsFiled(), doctorEpic) || slices.Contains(w.slung(), "tk-open") {
			t.Fatalf("the pass filed %v and slung %v; want nothing for the held evaluation", w.evaluationsFiled(), w.slung())
		}
		if l := lines[doctorEpic]; l.State != StateStalled || !strings.Contains(l.Why, "tk-open") {
			t.Errorf("%s: %+v; want stalled, naming the evaluation", doctorEpic, l)
		}
	})
}

// fileOpenEvaluation files an open evaluation of epic, as a pass's create files
// one.
func (w *rigStore) fileOpenEvaluation(id, epic string) {
	w.store.Put(fake.Bead{ID: id, Title: EvaluationTitle(epic, ""), Status: "open", IssueType: "task",
		Description: EvaluationBrief(epic), Labels: []string{EvaluationKind}, CreatedAt: "2027-01-01T01:00:00Z",
		Metadata: map[string]string{"task_kind": EvaluationKind}, Edges: []gcbd.Edge{{Type: "tracks", ID: epic}}})
}

// running pours a live run of mol-polecat-report on bead, in the shape the
// trial's run of tk-laxxypo recorded: its input convoy, which tracks the bead,
// and its graph.v2 root, which names the convoy.
func running(s *fake.Store, bead, root, convoy string) {
	s.Put(fake.Bead{ID: convoy, Title: "input convoy for " + bead, Status: "open", IssueType: "convoy",
		Edges: []gcbd.Edge{{Type: "tracks", ID: bead}}})
	s.Put(fake.Bead{ID: root, Title: "mol-polecat-report", Status: "in_progress", IssueType: "task", Metadata: map[string]string{
		"gc.kind": "workflow", "gc.formula_contract": "graph.v2", "gc.formula_name": "mol-polecat-report",
		"gc.input_convoy_id": convoy, "gc.var.convoy_id": convoy}})
}

// An evaluation closed after the epic's last close judges it, as write-report
// closes one with its proposed ruling as the reason: the epic reads evaluated,
// with that reason as its proposal, and gets no other. The trial's evaluation
// closed before the last close, so it does not.
func TestAnEpicEvaluatedSinceItsLastCloseGetsNoOther(t *testing.T) {
	w := newRigStore(t)
	w.edit(trialEval, func(b *fake.Bead) { b.ClosedAt = "2027-01-01T01:00:00Z" })
	eval, _ := w.store.Row(trialEval)
	lines, _ := w.sweep(false)
	if slices.Contains(w.evaluationsFiled(), doctorEpic) {
		t.Fatalf("the pass filed an evaluation of %s, evaluated since its last close", doctorEpic)
	}
	l := lines[doctorEpic]
	if l.State != StateEvaluated || l.Evaluation != trialEval || l.Proposal != eval.CloseReason || l.Proposal == "" {
		t.Errorf("%s: %+v; want evaluated by %s, with its close reason as the proposal", doctorEpic, l, trialEval)
	}
	if l.LastClose != "2026-12-31T22:36:05Z" {
		t.Errorf("the last close under %s reads %q; want its last member's close", doctorEpic, l.LastClose)
	}
}

// A ruling recorded after the epic's last close judges it, as a review's
// ruling write stamps epic_ruling_at, so the epic reads ruled and gets no
// evaluation. One recorded before it does not.
func TestAnEpicRuledSinceItsLastCloseGetsNoEvaluation(t *testing.T) {
	w := newRigStore(t)
	w.edit(doctorEpic, func(b *fake.Bead) {
		b.Metadata["epic_ruling"] = "continue"
		b.Metadata["epic_ruling_at"] = "2027-01-01T02:00:00Z"
	})
	lines, _ := w.sweep(false)
	if slices.Contains(w.evaluationsFiled(), doctorEpic) {
		t.Fatalf("the pass filed an evaluation of %s, ruled since its last close", doctorEpic)
	}
	if l := lines[doctorEpic]; l.State != StateRuled || !strings.Contains(l.Why, "continue") {
		t.Errorf("%s: %+v; want ruled", doctorEpic, l)
	}

	w = newRigStore(t)
	w.edit(doctorEpic, func(b *fake.Bead) { b.Metadata["epic_ruling_at"] = "2026-12-30T00:00:00Z" })
	w.sweep(false)
	if !slices.Contains(w.evaluationsFiled(), doctorEpic) {
		t.Errorf("a ruling before the last close held off the evaluation of %s", doctorEpic)
	}
}

// Of an evaluation and a ruling both since the last close, the later judges
// the epic: a ruling after the evaluation answered it, and an evaluation after
// the ruling proposes the next one.
func TestTheLaterOfAnEvaluationAndARulingJudgesTheEpic(t *testing.T) {
	for _, c := range []struct {
		ruled, evaluated string
		want             State
	}{
		{"2027-01-01T03:00:00Z", "2027-01-01T01:00:00Z", StateRuled},
		{"2027-01-01T01:00:00Z", "2027-01-01T03:00:00Z", StateEvaluated},
	} {
		w := newRigStore(t)
		w.edit(doctorEpic, func(b *fake.Bead) { b.Metadata["epic_ruling_at"] = c.ruled })
		w.edit(trialEval, func(b *fake.Bead) { b.ClosedAt = c.evaluated })
		lines, _ := w.sweep(true)
		if got := lines[doctorEpic].State; got != c.want {
			t.Errorf("ruled at %s and evaluated at %s reads %s; want %s", c.ruled, c.evaluated, got, c.want)
		}
	}
}

// A bead can sit in the walks of two epics that wait for a ruling, by a
// parent-child edge into each, as bd's dep add writes a second one. A close
// under it is then a close under each epic, so an evaluation of either that
// closed before it is stale, and the pass evaluates that epic again. The bead
// is a closed member with an edge onto each epic, or a Delivery with an edge
// onto each, whose member closes after the other epic's evaluation. For the
// Delivery, the doctor epic gets one of its own, filed as bd's create files
// one under it, with one of the epic's members under it too, so that a row of
// the doctor epic's own waits for the ruling while the shared Delivery's row
// stands for the suite's epic.
func TestABeadUnderTwoEpicsClosesUnderEach(t *testing.T) {
	const (
		suiteEval = "tk-6x82jy8"
		evaluated = "2027-01-01T02:00:00Z"
		closed    = "2027-01-01T03:00:00Z"
	)
	for _, c := range []struct {
		name, epic string
		write      func(w *rigStore)
	}{
		{"a member under each epic", suiteEpic, func(w *rigStore) {
			w.edge("tk-keyqvmb", gcbd.EdgeParentChild, suiteEpic)
			w.edit("tk-keyqvmb", func(b *fake.Bead) { b.ClosedAt = closed })
			w.edit(suiteEval, func(b *fake.Bead) { b.ClosedAt = evaluated })
		}},
		{"a Delivery under each epic", doctorEpic, func(w *rigStore) {
			own, err := w.store.Create("Delivery: the doctor epic's own", "--type", "epic", "--parent", doctorEpic)
			if err != nil {
				w.t.Fatal(err)
			}
			w.edge("tk-mecvxq2.4", gcbd.EdgeParentChild, own)
			w.edge(delivery, gcbd.EdgeParentChild, doctorEpic)
			w.edit("tk-a5mwcic.2.7", func(b *fake.Bead) { b.ClosedAt = closed })
			w.edit(trialEval, func(b *fake.Bead) { b.ClosedAt = evaluated })
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newRigStore(t)
			c.write(w)
			lines, _ := w.sweep(false)
			if got := lines[c.epic].LastClose; got != closed {
				t.Errorf("the last close under %s reads %q; want %s, the close under the bead it shares", c.epic, got, closed)
			}
			if !slices.Contains(w.evaluationsFiled(), c.epic) {
				t.Errorf("the pass filed no evaluation of %s, evaluated before that close: %+v", c.epic, lines[c.epic])
			}
		})
	}
}

// An open conversation on the epic, one of its Deliveries or one of their
// members keeps the epic from its evaluation: one that tracks it, as the helm
// files a conversation on a bead (a task assigned to human with its tracks
// edge), one whose sitting stays on it by the blocks edge a stay writes onto
// each bead it sent, and one that answers a human gate that holds it, by its
// replies-to edge. The conversation row is a real one, reopened and pointed at
// the bead.
func TestAnEpicWithAnOpenConversationGetsNoEvaluation(t *testing.T) {
	const conv = "tk-wsdlsff"
	for _, c := range []struct {
		name, epic string
		write      func(w *rigStore)
	}{
		{"it tracks the epic", doctorEpic, func(w *rigStore) { w.edge(conv, "tracks", doctorEpic) }},
		{"it tracks a closed member", doctorEpic, func(w *rigStore) { w.edge(conv, "tracks", "tk-keyqvmb") }},
		{"it tracks the Delivery", suiteEpic, func(w *rigStore) { w.edge(conv, "tracks", delivery) }},
		{"it tracks an open member of the epic above the Delivery", suiteEpic, func(w *rigStore) { w.edge(conv, "tracks", "tk-a5mwcic.7") }},
		{"it stays on a member", suiteEpic, func(w *rigStore) {
			w.edge(conv, "tracks", "tk-3jg8dk7")
			w.edge(conv, gcbd.EdgeBlocks, "tk-a5mwcic.5")
		}},
		{"it answers a human gate that holds the epic", doctorEpic, func(w *rigStore) {
			w.edge(conv, "tracks", "tk-3jg8dk7")
			w.edge(conv, "replies-to", "tk-drd7vx1")
			w.holdOn(doctorEpic, "tk-drd7vx1")
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newRigStore(t)
			w.edit(conv, func(b *fake.Bead) { b.Status, b.ClosedAt, b.Assignee = "open", "", "human" })
			c.write(w)
			lines, _ := w.sweep(false)
			if slices.Contains(w.evaluationsFiled(), c.epic) {
				t.Fatalf("the pass filed an evaluation of %s, which an open conversation is on", c.epic)
			}
			if l := lines[c.epic]; l.State != StateConversation || !strings.Contains(l.Why, conv) {
				t.Errorf("%s: %+v; want conversation, naming %s", c.epic, l, conv)
			}
		})
	}
}

// A closed conversation holds nothing: the fixture's conversation, closed as
// it was read, leaves both epics due.
func TestAClosedConversationHoldsNoEvaluation(t *testing.T) {
	w := newRigStore(t)
	w.edge("tk-wsdlsff", "tracks", doctorEpic)
	lines, _ := w.sweep(true)
	if l := lines[doctorEpic]; l.State != StateDue {
		t.Errorf("%s: %+v; want due", doctorEpic, l)
	}
}

// A dry run reads each epic that waits for a ruling with its state, the read a
// portfolio sync takes, and files, slings and writes nothing, in no rig too.
func TestADryRunWritesNothing(t *testing.T) {
	w := newRigStore(t)
	w.e.Rig = ""
	w.edit(trialEval, func(b *fake.Bead) { b.ClosedAt = "2027-01-01T01:00:00Z" })
	lines, summary := w.sweep(true)
	if len(w.store.Creates()) != 0 || len(w.rt.Slings()) != 0 || len(w.store.Writes()) != 0 || len(w.rt.Asks()) != 0 {
		t.Fatalf("a dry run filed %d, slung %d and wrote %d", len(w.store.Creates()), len(w.rt.Slings()), len(w.store.Writes()))
	}
	if lines[doctorEpic].State != StateEvaluated || lines[suiteEpic].State != StateDue || lines[suiteEpic].Outcome != "" {
		t.Errorf("the dry run read %+v", lines)
	}
	if !strings.Contains(summary, "2 epic(s) wait for a ruling: 1 due an evaluation") {
		t.Errorf("the summary is %q", summary)
	}
}

// A pass in no rig fails before it reads, and a roster that does not read, or
// one that names no polecat-top in the rig, fails it before its first write,
// the rig's polecat pool beside it included.
func TestAPassWithNoPoolFilesNothing(t *testing.T) {
	w := newRigStore(t)
	w.e.Rig = ""
	if _, err := w.e.Sweep(false, time.Hour, func(Reading) {}); !errors.Is(err, ErrNoRig) {
		t.Errorf("a pass in no rig answered %v", err)
	}
	for name, set := range map[string]func(*rtfake.Runtime){
		"the roster does not read":  func(rt *rtfake.Runtime) { rt.RosterErr = errors.New("gc is down") },
		"no polecat-top in the rig": func(rt *rtfake.Runtime) { rt.Roster = rt.Roster[:2] },
	} {
		w := newRigStore(t)
		set(w.rt)
		_, err := w.e.Sweep(false, time.Hour, func(Reading) {})
		if err == nil || !strings.Contains(err.Error(), "files and sends nothing") {
			t.Errorf("%s: the pass answered %v", name, err)
		}
		if len(w.store.Creates()) != 0 || len(w.rt.Slings()) != 0 {
			t.Errorf("%s: the pass filed %d and slung %d", name, len(w.store.Creates()), len(w.rt.Slings()))
		}
	}
}

// A sling that fails after the create leaves the evaluation open with nothing
// sending it, and the next pass sends it and files no other. bd serves a new
// task with no wait as ready, so the store is told so once the create lands.
func TestAFailedSlingIsSentByTheNextPass(t *testing.T) {
	w := newRigStore(t)
	w.rt.OnSling = func(gascity.Sling) gascity.SlingResult {
		return gascity.SlingResult{Result: gascity.Result{Code: 1, Output: "the pool is not configured"}}
	}
	lines, summary := w.sweep(false)
	if l := lines[doctorEpic]; l.Outcome != Failed || !strings.Contains(l.Why, "the next pass sends it") || l.Evaluation == "" {
		t.Fatalf("%s: %+v; want failed, naming the filed evaluation", doctorEpic, l)
	}
	if !strings.Contains(summary, "2 failed") {
		t.Errorf("the summary is %q", summary)
	}
	for _, c := range w.store.Creates() {
		w.store.MakeReady(c.ID)
	}
	filed := len(w.store.Creates())
	w.rt.OnSling = nil
	lines, _ = w.sweep(false)
	if len(w.store.Creates()) != filed {
		t.Errorf("the next pass filed %d more", len(w.store.Creates())-filed)
	}
	if l := lines[doctorEpic]; l.State != StateUnsent || l.Outcome != Sent {
		t.Errorf("%s on the next pass: %+v; want unsent, then sent", doctorEpic, l)
	}
}

// A sling that finds a live run already working the evaluation has sent it.
func TestASlingThatFindsALiveRunHasSent(t *testing.T) {
	w := newRigStore(t)
	w.rt.OnSling = func(s gascity.Sling) gascity.SlingResult {
		return gascity.SlingResult{Result: gascity.Result{Code: 3}, Live: []string{"tk-root"}}
	}
	lines, _ := w.sweep(false)
	if l := lines[doctorEpic]; l.Outcome != Filed {
		t.Errorf("%s: %+v; want filed", doctorEpic, l)
	}
}

// A create that fails files nothing the pass knows of, and the pass goes on to
// the next epic.
func TestAFailedCreateFailsItsEpicAlone(t *testing.T) {
	w := newRigStore(t)
	w.store.CreateErr = errors.New("the store is locked")
	lines, _ := w.sweep(false)
	for _, epic := range []string{doctorEpic, suiteEpic} {
		if l := lines[epic]; l.Outcome != Failed || !strings.Contains(l.Why, "create failed") {
			t.Errorf("%s: %+v; want failed at its create", epic, l)
		}
	}
	if len(w.rt.Slings()) != 0 {
		t.Errorf("the pass slung %v after failed creates", w.slung())
	}
}

// The pass starts no act once less of its deadline is left than its slowest
// act took, each figure taken in whole seconds as its upper bound, and leaves
// the rest for the next pass, naming the deadline it kept. Each sling here
// takes five seconds and the pass has eight.
func TestThePassStopsBeforeItsDeadline(t *testing.T) {
	w := newRigStore(t)
	clock := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	w.e.Now = func() time.Time { return clock }
	w.rt.OnSling = func(gascity.Sling) gascity.SlingResult {
		clock = clock.Add(5 * time.Second)
		return gascity.SlingResult{}
	}
	var lines []Reading
	summary, err := w.e.Sweep(false, 8*time.Second, func(r Reading) { lines = append(lines, r) })
	if err != nil {
		t.Fatal(err)
	}
	if len(w.store.Creates()) != 1 || len(w.rt.Slings()) != 1 {
		t.Fatalf("the pass filed %d and slung %d; want one of each", len(w.store.Creates()), len(w.rt.Slings()))
	}
	var left []string
	for _, l := range lines {
		if l.Outcome == Left {
			left = append(left, l.Epic)
		}
	}
	if len(left) != 1 || !strings.Contains(summary, "1 left for the next pass") || !strings.Contains(summary, "8s ("+DeadlineVar+")") {
		t.Errorf("the pass left %v: %q", left, summary)
	}
}

// A deadline is written as Gas City writes an order's timeout, a duration
// above zero.
func TestADeadlineReadsAsAnOrdersTimeout(t *testing.T) {
	for text, want := range map[string]time.Duration{"300s": 300 * time.Second, "5m": 5 * time.Minute, "1h": time.Hour} {
		if got, err := Deadline(text); err != nil || got != want {
			t.Errorf("Deadline(%q) = %v, %v; want %v", text, got, err, want)
		}
	}
	if got, err := Deadline(DeadlineDefault); err != nil || got != 300*time.Second {
		t.Errorf("the default deadline %q reads as %v, %v", DeadlineDefault, got, err)
	}
	for _, text := range []string{"", "soon", "300", "-5s", "0s"} {
		if _, err := Deadline(text); err == nil || !strings.Contains(err.Error(), DeadlineVar) {
			t.Errorf("Deadline(%q) = %v; want it refused, naming %s", text, err, DeadlineVar)
		}
	}
}

// An epic with an open member waits on that member, not on a ruling, so it is
// no row of the pass however long its members wait: the epic above the landed
// Delivery stands only through the Delivery.
func TestAnEpicWithOpenWorkIsNoRow(t *testing.T) {
	w := newRigStore(t)
	w.edit(delivery, func(b *fake.Bead) { b.Status = "closed"; b.ClosedAt = "2026-11-28T20:00:00Z" })
	lines, _ := w.sweep(true)
	if _, ok := lines[suiteEpic]; ok {
		t.Errorf("%s, with open members and no Delivery waiting for a ruling, read %+v", suiteEpic, lines[suiteEpic])
	}
	if _, ok := lines[doctorEpic]; !ok {
		t.Errorf("%s no longer reads", doctorEpic)
	}
}

// Over reads each epic as Read does, from a listing and the shared reader's
// answers over it that its caller holds, as the helm board holds them once it
// has asked about every row: here one epic's evaluation runs and the other's
// closed since its last close. Over refuses a reading that was not asked about
// an open evaluation, naming it. Where no epic waits for a ruling, as once a
// member of each reopens, it reads nothing from the store.
func TestOverReadsEachEpicAsReadDoes(t *testing.T) {
	const suiteEval = "tk-6x82jy8"
	over := func(w *rigStore, skip string) ([]Reading, int, error) {
		t.Helper()
		ls, err := listing.Over(w.e.Ledger)
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, b := range ls.Live() {
			if b.ID != skip {
				ids = append(ids, b.ID)
			}
		}
		reading, err := standing.Read(ids, ls)
		if err != nil {
			t.Fatal(err)
		}
		before := len(w.store.Finds())
		got, err := Over(ls, reading)
		return got, len(w.store.Finds()) - before, err
	}

	w := newRigStore(t)
	w.fileOpenEvaluation("tk-open", doctorEpic)
	running(w.store, "tk-open", "tk-root", "tk-convoy")
	w.edit(suiteEval, func(b *fake.Bead) { b.ClosedAt = "2027-01-01T01:00:00Z" })
	want, err := w.e.Read()
	if err != nil {
		t.Fatal(err)
	}
	got, _, err := over(w, "")
	if err != nil {
		t.Fatalf("Over: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Over read %+v; want Read's %+v", got, want)
	}
	states := map[string]Reading{}
	for _, r := range got {
		states[r.Epic] = r
	}
	if r := states[doctorEpic]; r.State != StateRunning || r.Evaluation != "tk-open" {
		t.Errorf("%s: %+v; want running, naming tk-open", doctorEpic, r)
	}
	if r := states[suiteEpic]; r.State != StateEvaluated || r.Evaluation != suiteEval || r.Proposal == "" {
		t.Errorf("%s: %+v; want evaluated by %s, with its proposal", suiteEpic, r, suiteEval)
	}
	if _, _, err := over(w, "tk-open"); err == nil || !strings.Contains(err.Error(), "tk-open") {
		t.Errorf("Over over a reading not asked about tk-open returned %v; want it refused, naming tk-open", err)
	}

	w = newRigStore(t)
	w.edit("tk-keyqvmb", func(b *fake.Bead) { b.Status, b.ClosedAt = "open", "" })
	w.edit("tk-h5lunbg", func(b *fake.Bead) { b.Status, b.ClosedAt = "open", "" })
	got, reads, err := over(w, "")
	if err != nil || len(got) != 0 || reads != 0 {
		t.Errorf("with no epic waiting for a ruling Over read %+v in %d store reads (%v); want none, and no read", got, reads, err)
	}
}
