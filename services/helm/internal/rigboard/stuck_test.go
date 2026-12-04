package rigboard

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm"
	"github.com/zookanalytics/gc-toolkit/services/gctk/session"
)

// stuckNow is when the board's tests read the stuck prompts: an hour and a
// half after the recorded ledger's prompts appeared.
var stuckNow = time.Date(2026, 11, 23, 21, 43, 42, 0, time.UTC)

// pendingAPI answers GET /pending as Gas City's supervisor does
// (humaHandleCityPending): an item for each session it lists waiting at a
// prompt, by the session's id and the prompt's request id. fail fails every
// read, and missing answers 404.
type pendingAPI struct {
	waiting []string
	fail    error
	missing bool
	paths   *[]string
}

func (a pendingAPI) JSON(_ context.Context, out any, path string, _ url.Values) (bool, error) {
	if a.paths != nil {
		*a.paths = append(*a.paths, path)
	}
	switch {
	case a.fail != nil:
		return false, a.fail
	case a.missing, path != "/pending":
		return false, nil
	}
	type item struct {
		SessionID string `json:"session_id"`
		RequestID string `json:"request_id"`
		Kind      string `json:"kind"`
	}
	body := struct {
		Items []item `json:"items"`
		Total int    `json:"total"`
	}{Items: []item{}}
	for _, s := range a.waiting {
		body.Items = append(body.Items, item{SessionID: s, RequestID: "tmux-" + s, Kind: "approval"})
	}
	body.Total = len(body.Items)
	raw, err := json.Marshal(body)
	if err != nil {
		return false, err
	}
	return true, json.Unmarshal(raw, out)
}

// cityWithLedger is a city root whose pack directory holds the ledger a pass
// of the prompt alert writes (services/gctk/session/testdata/stuck-ledger.json,
// which TestTheRecordedLedgerIsWhatAPassWrites holds to a real pass). Its seats
// are s-rev, holding tk-rev-step, s-fix holding tk-fix-step, s-w holding
// tk-w-step and s-d holding tk-d-step, each at one prompt, tmux-<session>.
func cityWithLedger(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "gctk", "session", "testdata", "stuck-ledger.json"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	dir := arm.PackDir(root)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, session.AlertLedgerFile), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// stuckFor reads the stuck prompts of the recorded ledger while Gas City lists
// the sessions named waiting at their prompts.
func stuckFor(t *testing.T, root string, waiting ...string) []session.Prompt {
	t.Helper()
	got, err := ReadStuck(context.Background(), pendingAPI{waiting: waiting}, root, stuckNow)
	if err != nil {
		t.Fatalf("ReadStuck: %v", err)
	}
	return got
}

// ReadStuck asks Gas City which prompts sessions wait at, and names each the
// prompt alert holds open that it lists, with the bead its seat holds and the
// words the board shows. A read that fails, a supervisor that answers 404 and
// a city whose root is not known each give an error and no prompt.
func TestReadStuck(t *testing.T) {
	root := cityWithLedger(t)
	var paths []string
	got, err := ReadStuck(context.Background(), pendingAPI{waiting: []string{"s-w", "s-elsewhere"}, paths: &paths}, root, stuckNow)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(paths, []string{"/pending"}) {
		t.Errorf("asked %v, want /pending alone", paths)
	}
	if len(got) != 1 || got[0].Session != "s-w" || got[0].Bead != "tk-w-step" {
		t.Fatalf("stuck %+v, want s-w's prompt alone", got)
	}
	for _, want := range []string{"Session s-w, agent gc-toolkit.polecat in rig gc-toolkit, holding tk-w-step, has waited 1h30m",
		"Bash: rm -rf build", "gc session attach s-w"} {
		if !strings.Contains(got[0].Words, want) {
			t.Errorf("words %q do not say %q", got[0].Words, want)
		}
	}
	if got := stuckFor(t, root); len(got) != 0 {
		t.Errorf("stuck %+v while Gas City lists no prompt", got)
	}

	for name, c := range map[string]struct {
		api  pendingAPI
		root string
		want string
	}{
		"a read that fails":     {api: pendingAPI{fail: errors.New("GET /pending: status 503")}, root: root, want: "status 503"},
		"a supervisor with 404": {api: pendingAPI{missing: true}, root: root, want: "404"},
		"no city root":          {api: pendingAPI{waiting: []string{"s-w"}}, want: "root is not known"},
	} {
		got, err := ReadStuck(context.Background(), c.api, c.root, stuckNow)
		if err == nil || !strings.Contains(err.Error(), c.want) || got != nil {
			t.Errorf("%s: %+v, %v; want an error saying %q", name, got, err, c.want)
		}
	}
}

// stuckRows is a rig's beads in bd's JSON: each map one bead.
func stuckRows(t *testing.T, beads ...map[string]any) []json.RawMessage {
	t.Helper()
	var out []json.RawMessage
	for _, b := range beads {
		raw, err := json.Marshal(b)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, raw)
	}
	return out
}

// edge is one of a bead's dependencies, as bd lists it.
func edge(from, to, typ string) map[string]any {
	return map[string]any{"issue_id": from, "depends_on_id": to, "type": typ}
}

// runRoot, runConvoy and runStep are a graph.v2 run's beads as Gas City pours
// them: the root, which names its formula and the convoy it was poured over,
// the convoy, which tracks the bead the run works, and a step, which names its
// root and is held by the session working it.
func runRoot(id, formula, convoy string) map[string]any {
	md := map[string]any{"gc.kind": "workflow", "gc.formula_contract": "graph.v2", "gc.formula_name": formula}
	if convoy != "" {
		md["gc.input_convoy_id"] = convoy
	}
	return map[string]any{"id": id, "title": formula, "status": "in_progress", "priority": 2, "issue_type": "task",
		"metadata": md, "created_at": "2026-01-03"}
}

func runConvoy(id, tracked string) map[string]any {
	return map[string]any{"id": id, "title": "convoy", "status": "open", "priority": 2, "issue_type": "convoy",
		"dependencies": []map[string]any{edge(id, tracked, "tracks")}, "created_at": "2026-01-03"}
}

func runStep(id, root, ref, holder string) map[string]any {
	return map[string]any{"id": id, "title": ref, "status": "in_progress", "priority": 2, "issue_type": "task",
		"assignee": holder, "metadata": map[string]any{"gc.root_bead_id": root, "gc.step_ref": ref},
		"dependencies": []map[string]any{edge(id, root, "tracks")}, "created_at": "2026-01-03"}
}

// pendingPR is tk-a, which owns PR 7 on Gas Town's pending record
// (pendingRows), approved and its checks passed, with deps among its
// dependencies.
func pendingPR(t *testing.T, deps ...map[string]any) map[string]any {
	t.Helper()
	var a map[string]any
	if err := json.Unmarshal(pendingRows(t, false, savedRead(t, nil))[0], &a); err != nil {
		t.Fatal(err)
	}
	if len(deps) > 0 {
		a["dependencies"] = deps
	}
	return a
}

// A stuck prompt reads on the row of the work it holds up, through the read
// itself: the row needs attention and its reasons name the prompt in its own
// words, which carry the agent, how long it has waited, the prompt and the
// command that answers it. A pull request's row reads needs-attention, whether
// the prompt holds up its review or its rework, and counts with the pull
// requests that need attention. Work with no pull request reads "Needs
// attention" and counts as a stuck prompt. A prompt that holds up no row's work
// changes nothing, and once Gas City no longer lists a prompt, which takes no
// write, the next read gives the board it gives with no prompt at all.
func TestAStuckPromptNamesTheWorkItHoldsUp(t *testing.T) {
	root := cityWithLedger(t)
	work := map[string]any{"id": "tk-w", "title": "work with no PR", "status": "in_progress", "priority": 2,
		"issue_type": "task", "assignee": "s-w", "created_at": "2026-01-01"}
	workRun := []map[string]any{runRoot("tk-w-root", "mol-polecat-work", "tk-w-cv"), runConvoy("tk-w-cv", "tk-w"),
		runStep("tk-w-step", "tk-w-root", "mol-polecat-work.implement", "s-w")}
	review := []map[string]any{pendingPR(t, edge("tk-a", "tk-rev-root", "blocks")),
		runRoot("tk-rev-root", "mol-pr-review", "tk-rev-cv"), runConvoy("tk-rev-cv", "tk-a"),
		runStep("tk-rev-step", "tk-rev-root", "review-loop.iteration.1.rule-and-repair", "s-rev")}
	rework := []map[string]any{pendingPR(t),
		{"id": "tk-fix", "title": "rework the PR", "status": "in_progress", "priority": 2, "issue_type": "task",
			"assignee": "s-fix", "metadata": map[string]any{"anchor_bead": "tk-a", "branch": "polecat/tk-a"},
			"created_at": "2026-01-02"},
		runRoot("tk-fix-root", "mol-polecat-work", "tk-fix-cv"), runConvoy("tk-fix-cv", "tk-fix"),
		runStep("tk-fix-step", "tk-fix-root", "mol-polecat-work.implement", "s-fix")}
	distiller := []map[string]any{runRoot("tk-d-root", "mol-feedback-distiller", ""),
		runStep("tk-d-step", "tk-d-root", "mol-feedback-distiller.distill", "s-d")}

	cases := []struct {
		name    string
		beads   []map[string]any
		waiting []string
		row     string
		ask     Ask
		signal  string
		need    NeedKind
	}{
		{name: "a PR in review", beads: review, waiting: []string{"s-rev"}, row: "tk-a", ask: AskPullRequest,
			signal: "needs-attention", need: NeedKindPullRequestAttention},
		{name: "a PR in rework", beads: rework, waiting: []string{"s-fix"}, row: "tk-a", ask: AskPullRequest,
			signal: "needs-attention", need: NeedKindPullRequestAttention},
		{name: "work with no PR", beads: append([]map[string]any{work}, workRun...), waiting: []string{"s-w"}, row: "tk-w",
			ask: AskStuckPrompt, signal: "Needs attention", need: NeedKindStuckPrompt},
		{name: "a prompt that holds up no row's work", beads: append(append([]map[string]any{work}, workRun...), distiller...),
			waiting: []string{"s-d"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rig := stubStore(t, stuckRows(t, c.beads...))
			read := func(prompts []session.Prompt) Document {
				t.Helper()
				doc, err := Read(context.Background(), rig, func(context.Context) []session.Prompt { return prompts })
				if err != nil {
					t.Fatalf("Read: %v", err)
				}
				return doc
			}
			none := read(nil)
			prompts := stuckFor(t, root, c.waiting...)
			if len(prompts) != 1 {
				t.Fatalf("stuck %+v, want the one prompt Gas City lists", prompts)
			}
			doc := read(prompts)
			if c.row == "" {
				if !reflect.DeepEqual(doc, none) {
					t.Errorf("the prompt changed the board:\n got %+v\nwant %+v", doc, none)
				}
				return
			}
			before := none.Rows[c.row]
			if before.Ask != "" || before.Group == GroupWaitingOnYou {
				t.Fatalf("with no prompt %s reads %+v, an ask already", c.row, before)
			}
			r := doc.Rows[c.row]
			want := []Reason{{Title: prompts[0].Words}}
			if r.Ask != c.ask || r.Signal != c.signal || r.Group != GroupWaitingOnYou || !reflect.DeepEqual(r.Reasons, want) {
				t.Errorf("%s reads ask %q, signal %q, group %q, reasons %+v; want %q, %q, %q, %+v",
					c.row, r.Ask, r.Signal, r.Group, r.Reasons, c.ask, c.signal, GroupWaitingOnYou, want)
			}
			if !slices.ContainsFunc(doc.NeedsYou.Counted, func(n Need) bool { return n.ID == c.row && n.Kind == c.need }) {
				t.Errorf("Needs you counts %+v, want %s as %q", doc.NeedsYou.Counted, c.row, c.need)
			}
			if i := slices.IndexFunc(doc.NeedsYou.Kinds, func(k KindCount) bool { return k.Kind == c.need }); i < 0 || doc.NeedsYou.Kinds[i].Count != 1 {
				t.Errorf("kinds %+v, want one %q", doc.NeedsYou.Kinds, c.need)
			}
			if slices.ContainsFunc(none.NeedsYou.Kinds, func(k KindCount) bool { return k.Kind == NeedKindStuckPrompt }) {
				t.Errorf("with no prompt the kinds %+v hold a stuck prompt", none.NeedsYou.Kinds)
			}
			if !slices.Contains(doc.WorkQueue.Queue, c.row) || !slices.Contains(none.WorkQueue.Queue, c.row) {
				t.Errorf("%s leaves the Work queue: %v, %v", c.row, none.WorkQueue.Queue, doc.WorkQueue.Queue)
			}
			cleared := read(stuckFor(t, root))
			if !reflect.DeepEqual(cleared, none) {
				t.Errorf("once Gas City lists no prompt, the board is not the one with none:\n got %+v\nwant %+v", cleared.Rows[c.row], none.Rows[c.row])
			}
		})
	}
}
