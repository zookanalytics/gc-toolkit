package scenario

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/promptfoo"
	pffake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/promptfoo/fake"
)

// The recorded evals are promptfoo's own exports, in the adapter's testdata:
// evals of a copy of the suite whose agent and judge are stand-ins that call
// no model, at commit 1111… on claude-opus-5-5, a proving run at commit 2222…,
// and an eval killed part way (internal/promptfoo/promptfoo_test.go).
var (
	commit1 = strings.Repeat("1", 40)
	commit2 = strings.Repeat("2", 40)
)

const opus = "claude-opus-5-5"

func recorded(t *testing.T, names ...string) []promptfoo.Eval {
	t.Helper()
	var out []promptfoo.Eval
	for _, n := range names {
		raw, err := os.ReadFile(filepath.Join("..", "internal", "promptfoo", "testdata", n+".json"))
		if err != nil {
			t.Fatal(err)
		}
		e, err := promptfoo.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, e)
	}
	return out
}

// history reads the evals into a history, as a pass reads the store.
func history(t *testing.T, evals ...promptfoo.Eval) *History {
	t.Helper()
	s := &pffake.Store{}
	s.Put(evals...)
	h, err := ReadHistory(context.Background(), s, time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// trees is a checkout that holds each scenario's files as the tree it maps
// the commit and the scenario's path to, rev + " " + path.
type trees map[string]string

func (trees) Head() (string, error) { return commit2, nil }
func (ts trees) Tree(rev, p string) (string, bool) {
	t, ok := ts[rev+" "+p]
	return t, ok
}

// unchanged is a checkout whose commits hold tk-aaa's files alike.
var unchanged = trees{commit1 + " " + path("tk-aaa"): "tree-aaa", commit2 + " " + path("tk-aaa"): "tree-aaa"}

func check(t *testing.T, checks []*Check, name, commit string) *Check {
	t.Helper()
	for _, c := range checks {
		if c.Scenario == name && c.Commit == commit {
			return c
		}
	}
	t.Fatalf("no check of %s at %s among %d", name, short(commit), len(checks))
	return nil
}

// A check's counts come from the recorded evals: tk-aaa's proofs held, one of
// its 3 runs failed and 2 of its 5 confirming runs did, so it is complete and
// confirmed. tk-ccc's runs errored past promptfoo's retries in one eval, and
// the 2 it still owed ran in another. tk-ddd's eval was killed after 2 runs
// and its next eval's judge errored on 1 of 3, so of its 4 graded runs 1
// failed and it owes the confirming runs that bring it to 8.
func TestAChecksRunsAreCountedFromTheRecordedEvals(t *testing.T) {
	checks := history(t, recorded(t, "proofs", "check-aaa", "confirm-aaa", "check-ccc", "owed-ccc", "killed-ddd", "judge-error")...).Checks(unchanged)

	aaa := check(t, checks, "tk-aaa", commit1)
	if v := aaa.ProofsVerdict(); v != ProofsHeld {
		t.Errorf("tk-aaa's proofs = %v, want held", v)
	}
	if with, without := aaa.Owed(false); with != 0 || without != 0 || !aaa.Complete(false) {
		t.Errorf("tk-aaa owes %d and %d, complete %v; want a complete check", with, without, aaa.Complete(false))
	}
	if fails, ran := aaa.Confirmed(); fails != 2 || !ran {
		t.Errorf("tk-aaa's confirming runs = %d failed, ran %v; want 2", fails, ran)
	}
	if got := aaa.Counts(); got != "1 of 3 failed, then 2 of 5 confirming" {
		t.Errorf("tk-aaa's counts = %q", got)
	}

	ccc := check(t, checks, "tk-ccc", commit1)
	if with, _ := ccc.Owed(false); with != 0 || len(ccc.With) != 5 || len(graded(ccc.With)) != 3 {
		t.Errorf("tk-ccc owes %d of %d runs, %d graded; want none owed after its errored runs ran again", with, len(ccc.With), len(graded(ccc.With)))
	}
	if ccc.ProofsVerdict() != ProofsOwed || ccc.Complete(false) {
		t.Error("tk-ccc's proofs were never graded, and its check reads complete")
	}

	ddd := check(t, checks, "tk-ddd", commit1)
	if with, _ := ddd.Owed(false); with != 4 {
		t.Errorf("tk-ddd owes %d runs, want 4: 1 of its first 3 graded failed, so it owes 8", with)
	}

	// Without the rule, a run whose gradings split counts as a pass, so none
	// of the first 5 failed and the check owes 10 more, which the next eval
	// ran.
	rule := history(t, recorded(t, "proofs", "check-aaa", "confirm-aaa", "rule5-aaa")...).Checks(unchanged)
	if _, without := check(t, rule, "tk-aaa", commit1).Owed(true); without != 10 {
		t.Errorf("after 5 runs without the rule tk-aaa owes %d, want 10", without)
	}
	rule = history(t, recorded(t, "proofs", "check-aaa", "confirm-aaa", "rule5-aaa", "rule10-aaa")...).Checks(unchanged)
	if c := check(t, rule, "tk-aaa", commit1); !c.Complete(true) || count(graded(c.Without), failsWithout) != 0 {
		t.Errorf("tk-aaa after 15 runs without the rule: complete %v, %d failed", c.Complete(true), count(graded(c.Without), failsWithout))
	}
}

// The first 5 runs without the rule decide whether a check owes 10 more, so a
// failure among the 10 does not end what it owes: an eval of the 10 whose
// first run failed and whose other nine errored leaves those nine owed.
func TestTheFirstFiveRunsWithoutTheRuleDecideTheTenMore(t *testing.T) {
	began := time.Date(2026, 12, 29, 9, 58, 13, 0, time.UTC)
	more, err := pffake.Write("eval-mor-"+began.Format("2006-01-02T15:04:05"), began,
		promptfoo.Run{Args: []string{"-c", "promptfooconfig.yaml", "--filter-pattern", "^tk-aaa$", "--filter-providers", "^" + SideWithout + "$",
			"--repeat", "10", "--var", "model=" + opus, "--tag", "commit=" + commit1, "--tag", "kind=" + KindRule, "--tag", "claude=2.1.358"}},
		[]string{"tk-aaa"}, func(_ string, repeat int) pffake.Outcome {
			if repeat == 0 {
				return pffake.Fail
			}
			return pffake.Error
		})
	if err != nil {
		t.Fatal(err)
	}
	c := check(t, history(t, append(recorded(t, "proofs", "check-aaa", "confirm-aaa", "rule5-aaa"), more)...).Checks(unchanged), "tk-aaa", commit1)
	if _, without := c.Owed(true); without != 9 || c.Complete(true) {
		t.Errorf("after 5 runs without the rule that passed, then 1 that failed and 9 that errored, tk-aaa owes %d and reads complete %v; want 9 owed", without, c.Complete(true))
	}
}

// A fix's proving run counts once the criteria give it a result: 4 of 5 runs
// without the fix failed both gradings, and none of 5 with it failed.
func TestAProvingRunCountsOnceTheCriteriaGiveItAResult(t *testing.T) {
	checks := history(t, recorded(t, "proof-proofs", "proof-without", "proof-with")...).Checks(unchanged)
	c := check(t, checks, "tk-aaa", commit2)
	if res, ok := c.Result(); !c.Proving || res != "proved" || !ok || !c.Complete(false) {
		t.Errorf("the proving run = %q, %v, complete %v; want proved", res, ok, c.Complete(false))
	}
	// A later attempt runs only its side with the fix, at another commit, and
	// takes the side without it from the attempt before.
	later := recorded(t, "proof-with")[0]
	later.ID, later.Began, later.Tags = "eval-lat-2026-12-29T11:00:00", later.Began.Add(time.Hour), map[string]string{"commit": commit1, "kind": KindProof}
	attempts := append(recorded(t, "proof-proofs", "proof-without", "proof-with"), later)
	if res, _ := check(t, history(t, attempts...).Checks(unchanged), "tk-aaa", commit1).Result(); res != "proved" {
		t.Errorf("the later attempt = %q, want proved on the side without the fix it took", res)
	}
	// A later attempt at a commit that holds other files of the scenario, or
	// at one the checkout does not hold, runs another version of it as far as
	// the record can tell, so it takes neither the side without the fix nor
	// the proofs of the attempt before.
	for name, co := range map[string]trees{
		"changed files":    {commit1 + " " + path("tk-aaa"): "tree-aaa2", commit2 + " " + path("tk-aaa"): "tree-aaa"},
		"a commit missing": {commit2 + " " + path("tk-aaa"): "tree-aaa"},
	} {
		c := check(t, history(t, attempts...).Checks(co), "tk-aaa", commit1)
		if res, ok := c.Result(); ok || len(c.Without) != 0 || len(c.Proofs) != 0 {
			t.Errorf("a later attempt on %s = %q, %v, with %d runs without the fix and %d proof results; want none taken",
				name, res, ok, len(c.Without), len(c.Proofs))
		}
	}
	half := recorded(t, "proof-with")[0]
	half.Results = half.Results[:3]
	if _, ok := check(t, history(t, append(recorded(t, "proof-proofs", "proof-without"), half)...).Checks(unchanged), "tk-aaa", commit2).Result(); ok {
		t.Error("a proving run with 3 runs with the fix gave a result")
	}
}

// provingRun is a fix's proving run of tk-aaa at commit, as the scenario
// skill runs it: its proofs eval when proofs names their outcomes, then an
// eval of each side, each run as the side's outcomes say.
func provingRun(t *testing.T, commit string, began time.Time, proofs map[string]pffake.Outcome, without, with []pffake.Outcome) []promptfoo.Eval {
	t.Helper()
	var evals []promptfoo.Eval
	tags := []string{"--tag", "commit=" + commit, "--tag", "kind=" + KindProof}
	write := func(args, tests []string, outcome func(test string, repeat int) pffake.Outcome) {
		began = began.Add(time.Minute)
		e, err := pffake.Write(fmt.Sprintf("eval-p%02d-%s", len(evals), began.Format("2006-01-02T15:04:05")), began,
			promptfoo.Run{Args: append(args, tags...)}, tests, outcome)
		if err != nil {
			t.Fatal(err)
		}
		evals = append(evals, e)
	}
	if proofs != nil {
		write([]string{"-c", "proofs.yaml", "--filter-pattern", "^tk-aaa "}, []string{"tk-aaa" + failingProof, "tk-aaa" + passingProof},
			func(test string, _ int) pffake.Outcome { return proofs[test] })
	}
	for side, outcomes := range map[string][]pffake.Outcome{SideWithout: without, SideWith: with} {
		write([]string{"-c", "promptfooconfig.yaml", "--filter-pattern", "^tk-aaa$", "--filter-providers", "^" + side + "$",
			"--repeat", fmt.Sprint(len(outcomes)), "--var", "model=" + opus}, []string{"tk-aaa"},
			func(_ string, repeat int) pffake.Outcome { return outcomes[repeat] })
	}
	return evals
}

// repeated is n runs that each come to o.
func repeated(o pffake.Outcome, n int) []pffake.Outcome { return slices.Repeat([]pffake.Outcome{o}, n) }

// A proving run's counts give no result while its proofs have not held, as
// when its judge passed its failing proof or failed its passing one or no
// proof was graded, and none when either side's first 5 runs split more than
// once. One split in a side's first 5 leaves the result as the counts give it.
func TestAProvingRunGivesNoResultOnAVoidCount(t *testing.T) {
	pass, fail, split := pffake.Pass, pffake.Fail, pffake.Split
	held := map[string]pffake.Outcome{"tk-aaa" + failingProof: pass, "tk-aaa" + passingProof: pass}
	// 4 of 5 runs fail without the fix, and none with it.
	without, with := append(repeated(fail, 4), pass), repeated(pass, 5)
	// 15 runs a side: 6 fail without the fix, its splits past its first 5,
	// and 1 fails with it.
	without15 := append(append(repeated(fail, 6), split, split), repeated(pass, 7)...)
	with15 := append([]pffake.Outcome{fail}, repeated(pass, 14)...)
	for _, c := range []struct {
		name          string
		proofs        map[string]pffake.Outcome
		without, with []pffake.Outcome
		want          string
	}{
		{"its proofs held", held, without, with, "proved"},
		{"15 runs a side, two splits past the first 5", held, without15, with15, "proved"},
		{"one split in the first 5 without the fix", held, append([]pffake.Outcome{split}, repeated(fail, 4)...), with, "proved"},
		{"one split in the first 5 with the fix", held, without15, append([]pffake.Outcome{split}, repeated(pass, 14)...), "proved"},
		{"its judge passed its failing proof", map[string]pffake.Outcome{"tk-aaa" + failingProof: fail, "tk-aaa" + passingProof: pass}, without, with, ""},
		{"its judge failed its passing proof", map[string]pffake.Outcome{"tk-aaa" + failingProof: pass, "tk-aaa" + passingProof: fail}, without, with, ""},
		{"no proof graded", nil, without, with, ""},
		{"two splits in the first 5 without the fix", held, append(append([]pffake.Outcome{split, split}, repeated(fail, 6)...), repeated(pass, 7)...), with15, ""},
		{"two splits in the first 5 with the fix", held, without, append([]pffake.Outcome{split, split}, repeated(pass, 3)...), ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			evals := provingRun(t, commit2, time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC), c.proofs, c.without, c.with)
			pc := check(t, history(t, evals...).Checks(unchanged), "tk-aaa", commit2)
			res, ok := pc.Result()
			if res != c.want || ok != (c.want != "") || pc.Complete(false) != ok {
				t.Errorf("the proving run = %q, %v, complete %v; want %q", res, ok, pc.Complete(false), c.want)
			}
		})
	}
}

// harness is a city with a suite, a store whose evals the test's script
// answers, a checkout, the home rig's store and a mailbox.
type harness struct {
	t      *testing.T
	dir    string
	store  *pffake.Store
	beads  *fake.Store
	trees  map[string]string // rev + " " + path -> tree
	head   string
	models map[string]string
	now    time.Time
	mails  []gascity.MailSend
	script map[string][]pffake.Outcome // test + "|" + side -> outcomes in order
	locks  string
	names  []string
	evals  int
}

func newHarness(t *testing.T, scenarios map[string]string) *harness {
	h := &harness{
		t: t, dir: t.TempDir(), store: &pffake.Store{}, beads: fake.New(), trees: map[string]string{},
		head: commit2, models: map[string]string{"polecat": opus, "converse-codex-sol": "gpt-6.1-sol"},
		now: time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC), script: map[string][]pffake.Outcome{}, locks: t.TempDir(),
	}
	h.beads.IDPrefix = "tk"
	for name, role := range scenarios {
		h.names = append(h.names, name)
		dir := filepath.Join(h.dir, "scenarios", name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for file, text := range map[string]string{
			"task.txt": "The task of " + name + ".\n", "judge.txt": "Pass an answer that says PASS.\n",
			"proof-fail.txt": "An answer that says <!-- failing -->FAIL<!-- /failing -->.\n", "proof-pass.txt": "An answer that says PASS.\n",
			"test.yaml": fmt.Sprintf("- description: %s\n  vars:\n    task: file://scenarios/%s/task.txt\n    lesson: %s\n    role: %s\n    tools: none\n", name, name, name, role),
			"proofs.yaml": fmt.Sprintf("- description: %s fails its failing proof\n  vars:\n    proof: file://scenarios/%s/proof-fail.txt\n"+
				"- description: %s passes its passing proof\n  vars:\n    proof: file://scenarios/%s/proof-pass.txt\n", name, name, name, name),
		} {
			if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		for _, c := range []string{commit1, commit2} {
			h.trees[c+" "+path(name)] = "tree-" + name
		}
	}
	slices.Sort(h.names)
	h.store.OnEval = h.eval
	return h
}

func (h *harness) Head() (string, error) { return h.head, nil }
func (h *harness) Tree(rev, p string) (string, bool) {
	t, ok := h.trees[rev+" "+p]
	return t, ok
}
func (h *harness) SendMail(_ context.Context, m gascity.MailSend) (gascity.MailSent, error) {
	h.mails = append(h.mails, m)
	return gascity.MailSent{ID: "m-1"}, nil
}

// eval writes what the run would: each repeat of each test its pattern
// matches, as the script says, a pass when it says nothing.
func (h *harness) eval(_ context.Context, r promptfoo.Run) ([]promptfoo.Eval, error) {
	a, err := pffake.Parse(r.Args)
	if err != nil {
		h.t.Fatalf("an eval's arguments: %v", err)
	}
	var tests []string
	for _, n := range h.names {
		if a.Config == "proofs.yaml" {
			tests = append(tests, n+failingProof, n+passingProof)
		} else {
			tests = append(tests, n)
		}
	}
	h.evals++
	h.now = h.now.Add(time.Minute)
	side := strings.Trim(a.Providers, "^$")
	if a.Config == "proofs.yaml" {
		side = SideProof
	}
	e, err := pffake.Write(fmt.Sprintf("eval-t%02d-%s", h.evals, h.now.Format("2006-01-02T15:04:05")), h.now, r, tests,
		func(test string, _ int) pffake.Outcome {
			k := test + "|" + side
			if q := h.script[k]; len(q) > 0 {
				h.script[k] = q[1:]
				return q[0]
			}
			return pffake.Pass
		})
	return []promptfoo.Eval{e}, err
}

func (h *harness) pass(out *bytes.Buffer) *Pass {
	return &Pass{
		Suite: Suite{Dir: h.dir, Store: h.store, Checkout: h, Ledger: ledger.New(h.beads),
			Model: func(c string) (string, error) { return h.models[c], nil }, Now: func() time.Time { return h.now }},
		City: h, Locks: h.locks, CLIs: map[string]string{"claude": "2.1.358"}, Out: out,
	}
}

func (h *harness) run() (Outcome, string) {
	var out bytes.Buffer
	o, err := h.pass(&out).Run(context.Background())
	if err != nil {
		h.t.Fatalf("the pass: %v\n%s", err, out.String())
	}
	return o, out.String()
}

// A first pass grades each scenario's proofs, runs 3 runs of each whose proofs
// held, confirms a failure with 5 more, and files an observation for the one
// confirmed and a repair task for the void judge. A run that errored is owed:
// the pass runs it again once, and when that errors too the next pass runs it,
// while the void scenario waits on its open repair.
func TestAPassRunsWhatEachCheckOwesAndFilesEachOutcomeOnce(t *testing.T) {
	h := newHarness(t, map[string]string{"tk-aaa": "polecat", "tk-bbb": "polecat", "tk-ccc": "polecat"})
	h.script["tk-aaa|with"] = []pffake.Outcome{pffake.Pass, pffake.Fail, pffake.Pass, pffake.Fail, pffake.Split}
	h.script["tk-bbb fails its failing proof|proof"] = []pffake.Outcome{pffake.Fail}
	h.script["tk-ccc|with"] = []pffake.Outcome{pffake.Pass, pffake.Error, pffake.Pass, pffake.Error}

	o, log := h.run()
	if o.Due != 3 || len(o.Filed) != 2 {
		t.Fatalf("the first pass: %+v\n%s", o, log)
	}
	runs := h.store.Runs()
	if len(runs) != 4 {
		t.Fatalf("the first pass ran %d evals, want the proofs, the runs, the confirming runs and the run owed again:\n%s", len(runs), log)
	}
	want := []string{"-c", "promptfooconfig.yaml", "--filter-pattern", "^(tk-aaa|tk-ccc)$", "--filter-providers", "^with$",
		"--repeat", "3", "--var", "model=" + opus, "--tag", "commit=" + commit2, "--tag", "kind=check", "--tag", "claude=2.1.358",
		"--no-progress-bar", "--no-table"}
	if !slices.Equal(runs[1].Args, want) || !slices.Equal(runs[1].Env, []string{"SCENARIO_REF=" + commit2}) {
		t.Errorf("the runs' eval = %q %q, want %q", runs[1].Args, runs[1].Env, want)
	}
	if a, _ := pffake.Parse(runs[2].Args); a.Pattern != "^(tk-aaa)$" || a.Repeat != 5 {
		t.Errorf("the confirming eval = %q, want tk-aaa's 5 runs", runs[2].Args)
	}
	if a, _ := pffake.Parse(runs[3].Args); a.Pattern != "^(tk-ccc)$" || a.Repeat != 1 {
		t.Errorf("the eval of the run owed again = %q, want tk-ccc's 1 run", runs[3].Args)
	}
	obs, _ := h.beads.Row(o.Filed[0])
	if obs.Metadata["obs.provenance"] != "check:tk-aaa@"+commit2+":"+opus || obs.Metadata["obs.category"] != CategoryFailed ||
		!strings.Contains(obs.Description, "failed 1 of its 3 runs, then 2 of 5 confirming runs") || obs.Status != "closed" {
		t.Errorf("the observation = %+v", obs)
	}
	repair, _ := h.beads.Row(o.Filed[1])
	if repair.Metadata["scenario_repair"] != "tk-bbb" || repair.Status != "open" || !strings.Contains(repair.Description, "did not fail its failing proof") {
		t.Errorf("the repair task = %+v", repair)
	}
	if len(h.mails) != 0 {
		t.Errorf("a pass whose runs graded mailed: %+v", h.mails)
	}

	// The next pass runs tk-ccc's errored run, files nothing again, and
	// grades no proofs of tk-bbb while its repair is open.
	o, log = h.run()
	runs = h.store.Runs()[4:]
	if len(runs) != 1 || len(o.Filed) != 0 {
		t.Fatalf("the second pass ran %d evals and filed %q:\n%s", len(runs), o.Filed, log)
	}
	if a, _ := pffake.Parse(runs[0].Args); a.Pattern != "^(tk-ccc)$" || a.Repeat != 1 {
		t.Errorf("the second pass's eval = %q, want tk-ccc's one owed run", runs[0].Args)
	}

	// Once a check is complete and its outcome filed, a pass runs nothing.
	if o, log = h.run(); len(h.store.Runs()) != 5 || len(o.Filed) != 0 || o.Due != 1 {
		t.Errorf("the third pass: %+v\n%s", o, log)
	}

	// A repair closed without a change grades the proofs once more, and a
	// judge still void files a repair again.
	w := ledger.New(h.beads).Write(repair.ID)
	w.Status("closed")
	if err := ledger.New(h.beads).Commit(w); err != nil {
		t.Fatal(err)
	}
	h.script["tk-bbb fails its failing proof|proof"] = []pffake.Outcome{pffake.Fail}
	if o, log = h.run(); len(h.store.Runs()) != 6 || len(o.Filed) != 1 {
		t.Errorf("after the repair closed: %+v\n%s", o, log)
	}
}

// A check due again only by age, at the commit and on the model of the last
// one, runs the scenario again: its proofs and its 3 runs make a check of
// their own, which the month-old runs do not complete.
func TestACheckDueByAgeRunsTheScenarioAgain(t *testing.T) {
	h := newHarness(t, map[string]string{"tk-aaa": "polecat"})
	h.run()
	before := len(h.store.Runs())
	h.now = h.now.Add(Clock + 24*time.Hour)
	o, log := h.run()
	runs := h.store.Runs()[before:]
	if o.Due != 1 || len(runs) != 2 {
		t.Fatalf("the pass a month on: %+v, %d evals, want the proofs and 3 runs:\n%s", o, len(runs), log)
	}
	if a, _ := pffake.Parse(runs[1].Args); a.Providers != "^with$" || a.Repeat != 3 || a.Tags["commit"] != commit2 {
		t.Errorf("the pass a month on ran %q, want 3 runs with the rule at the same commit", runs[1].Args)
	}
	if o, log = h.run(); o.Due != 0 || len(h.store.Runs()) != before+2 {
		t.Errorf("the pass after the month-on check: %+v\n%s", o, log)
	}
}

// A class that returns to the model of an earlier check, at that check's
// commit, runs the scenario again: a check on the other model came between, so
// the return's proofs and its 3 runs make a check of their own, which the
// earlier check's runs do not complete. A return while the check on the other
// model is not complete runs the scenario again too.
func TestAReturnToAnEarlierModelRunsTheScenarioAgain(t *testing.T) {
	for _, tc := range []struct {
		name string
		// with is what the check on the other model's runs with the rule
		// come to, a pass when it says nothing.
		with []pffake.Outcome
	}{
		{name: "after a complete check on the other model"},
		{name: "while the check on the other model is not complete", with: repeated(pffake.Error, checkRuns)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, map[string]string{"tk-aaa": "polecat"})
			h.run()
			h.models["polecat"] = "claude-opus-6"
			h.script["tk-aaa|with"] = tc.with
			h.now = h.now.Add(time.Hour)
			h.run()
			h.models["polecat"] = opus
			h.now = h.now.Add(time.Hour)
			before := len(h.store.Runs())
			o, log := h.run()
			runs := h.store.Runs()[before:]
			if o.Due != 1 || len(runs) != 2 {
				t.Fatalf("the pass on the earlier model: %+v, %d evals, want the proofs and 3 runs:\n%s", o, len(runs), log)
			}
			if a, _ := pffake.Parse(runs[1].Args); a.Providers != "^with$" || a.Repeat != 3 || a.Model != opus || a.Tags["commit"] != commit2 {
				t.Errorf("the pass on the earlier model ran %q, want 3 runs with the rule on it at the same commit", runs[1].Args)
			}
			if o, log = h.run(); o.Due != 0 || len(h.store.Runs()) != before+2 {
				t.Errorf("the pass after the check on the earlier model: %+v\n%s", o, log)
			}
		})
	}
}

// A pass whose every run errored mails the operator once, and one that cannot
// read the store, at its start or after an eval, mails and fails.
func TestAPassMailsOnlyWhenNothingElseWouldTell(t *testing.T) {
	h := newHarness(t, map[string]string{"tk-aaa": "polecat"})
	h.script["tk-aaa fails its failing proof|proof"] = []pffake.Outcome{pffake.Error}
	h.script["tk-aaa passes its passing proof|proof"] = []pffake.Outcome{pffake.Error}
	o, log := h.run()
	if !o.Mailed || len(h.mails) != 1 || h.mails[0].To != "human" || h.mails[0].Dedup != "lesson-scenarios-errored" {
		t.Fatalf("a pass whose every run errored: %+v, mails %+v\n%s", o, h.mails, log)
	}
	if len(h.store.Runs()) != 1 {
		t.Errorf("a pass whose proofs errored ran %d evals, want it to wait for the next pass", len(h.store.Runs()))
	}

	h.store.ListErr = errors.New("database is locked")
	var out bytes.Buffer
	if _, err := h.pass(&out).Run(context.Background()); err == nil || len(h.mails) != 2 || h.mails[1].Dedup != "lesson-scenarios-store" {
		t.Errorf("a pass that could not read the store: %v, mails %+v", err, h.mails)
	}

	after := newHarness(t, map[string]string{"tk-aaa": "polecat"})
	after.store.OnEval = func(ctx context.Context, r promptfoo.Run) ([]promptfoo.Eval, error) {
		after.store.ListErr = errors.New("database is locked")
		return after.eval(ctx, r)
	}
	if _, err := after.pass(&out).Run(context.Background()); err == nil || len(after.mails) != 1 || after.mails[0].Dedup != "lesson-scenarios-store" {
		t.Errorf("a pass that could not read the store after an eval: %v, mails %+v", err, after.mails)
	}
}

// An eval promptfoo did not run, as when its configuration does not load,
// writes no result, so the pass mails the operator and fails once it has
// filed what the store holds.
func TestAPassInWhichAnEvalDidNotRunMailsAndFails(t *testing.T) {
	h := newHarness(t, map[string]string{"tk-aaa": "polecat"})
	h.store.OnEval = func(context.Context, promptfoo.Run) ([]promptfoo.Eval, error) {
		return nil, errors.New("promptfoo eval did not run: exit status 1: the configuration did not load")
	}
	var log bytes.Buffer
	o, err := h.pass(&log).Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "the proofs of tk-aaa: promptfoo eval did not run") || !o.Mailed ||
		len(h.mails) != 1 || h.mails[0].Dedup != "lesson-scenarios-eval" {
		t.Errorf("a pass whose eval did not run: %+v, %v, mails %+v\n%s", o, err, h.mails, log.String())
	}
}

// At a model change a scenario whose lesson closed proved runs without its
// rule, 5 runs and 10 more when none failed, and the rule whose scenarios each
// failed none of 15 files its observation for the retirement pass. A check
// begun at an earlier commit is finished at that commit, while its files are
// the scenario's now.
func TestAModelChangeRunsTheRuleChecksAndAnOpenCheckFinishesAtItsCommit(t *testing.T) {
	h := newHarness(t, map[string]string{"tk-aaa": "polecat"})
	h.beads.Put(fake.Bead{ID: "tk-aaa", Status: "closed", Labels: []string{"feedback-pattern"}, Metadata: map[string]string{"task_kind": "feedback-pattern"}})
	h.store.Put(recorded(t, "proofs", "check-aaa", "confirm-aaa")...)
	h.models["polecat"] = "claude-opus-6"
	h.now = time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

	o, log := h.run()
	runs := h.store.Runs()
	if len(runs) != 4 {
		t.Fatalf("the pass at a model change ran %d evals, want proofs, 3 runs, 5 without the rule, 10 more:\n%s", len(runs), log)
	}
	if a, _ := pffake.Parse(runs[2].Args); a.Providers != "^without$" || a.Repeat != 5 || a.Tags["kind"] != KindRule || a.Model != "claude-opus-6" {
		t.Errorf("the first runs without the rule = %q", runs[2].Args)
	}
	if a, _ := pffake.Parse(runs[3].Args); a.Repeat != 10 {
		t.Errorf("the next runs without the rule = %q, want 10", runs[3].Args)
	}
	if len(o.Filed) != 1 {
		t.Fatalf("filed %q, want the rule's observation:\n%s", o.Filed, log)
	}
	if obs, _ := h.beads.Row(o.Filed[0]); obs.Metadata["obs.category"] != CategoryUnneeded ||
		obs.Metadata["obs.provenance"] != "check:tk-aaa:without-rule:claude-opus-6" {
		t.Errorf("the rule's observation = %+v", obs)
	}

	// A check begun at commit 1 that errored part way is finished at commit 1
	// once the checkout moves on, while the scenario's files are the same.
	h2 := newHarness(t, map[string]string{"tk-ccc": "polecat"})
	h2.store.Put(recorded(t, "check-ccc")...)
	proofs, err := pffake.Write("eval-pr1-2026-12-29T10:13:00", time.Date(2026, 12, 29, 10, 13, 0, 0, time.UTC),
		promptfoo.Run{Args: []string{"-c", "proofs.yaml", "--filter-pattern", "^(tk-ccc) ", "--var", "model=" + opus, "--tag", "commit=" + commit1, "--tag", "kind=check"}},
		[]string{"tk-ccc" + failingProof, "tk-ccc" + passingProof}, func(string, int) pffake.Outcome { return pffake.Pass })
	if err != nil {
		t.Fatal(err)
	}
	h2.store.Put(proofs)
	if _, log := h2.run(); len(h2.store.Runs()) != 1 {
		t.Fatalf("the resumed check ran %d evals:\n%s", len(h2.store.Runs()), log)
	}
	r := h2.store.Runs()[0]
	if a, _ := pffake.Parse(r.Args); a.Tags["commit"] != commit1 || a.Repeat != 2 || !slices.Equal(r.Env, []string{"SCENARIO_REF=" + commit1}) {
		t.Errorf("the resumed check's eval = %q %q, want its 2 owed runs at commit 1", r.Args, r.Env)
	}
}

// At a model change a scenario of a fix that names its files, whose lesson
// closed proved, runs with the fix alone: its run without the fix reads the
// files at the fix's base commit, which no pass has.
func TestAModelChangeRunsNoRuleCheckOfAFixThatNamesItsFiles(t *testing.T) {
	h := newHarness(t, map[string]string{"tk-aaa": "polecat"})
	test := filepath.Join(h.dir, "scenarios", "tk-aaa", "test.yaml")
	raw, err := os.ReadFile(test)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(test, append(raw, "    files:\n      - skills/scenario/SKILL.md\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	h.beads.Put(fake.Bead{ID: "tk-aaa", Status: "closed", Labels: []string{"feedback-pattern"}, Metadata: map[string]string{"task_kind": "feedback-pattern"}})
	h.store.Put(recorded(t, "proofs", "check-aaa", "confirm-aaa")...)
	h.models["polecat"] = "claude-opus-6"
	h.now = time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

	o, log := h.run()
	if runs := h.store.Runs(); len(runs) != 2 || o.Due != 1 || len(o.Filed) != 0 {
		t.Fatalf("the pass at a model change ran %d evals and filed %q, want the proofs and 3 runs with the fix:\n%s", len(runs), o.Filed, log)
	}
	if o, log = h.run(); o.Due != 0 || len(h.store.Runs()) != 2 {
		t.Errorf("the pass after the check on the new model: %+v\n%s", o, log)
	}
}

// A pass reads only the evals of its window, each once, and a second pass
// that overlaps the first ends at once.
func TestAPassReadsItsWindowOnceAndOverlappingPassesExclude(t *testing.T) {
	h := newHarness(t, map[string]string{"tk-aaa": "polecat"})
	old := recorded(t, "check-aaa")[0]
	old.ID, old.Began = "eval-old-2026-10-01T00:00:00", time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	h.store.Put(append(recorded(t, "proofs", "check-aaa", "confirm-aaa"), old)...)
	h.now = time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	o, log := h.run()
	if slices.Contains(h.store.Reads(), old.ID) || len(h.store.Reads()) != 3 {
		t.Errorf("the pass exported %q, want the 3 evals of its window", h.store.Reads())
	}
	if o.Due != 0 || len(h.store.Runs()) != 0 || len(o.Filed) != 1 {
		t.Errorf("a pass over a complete, confirmed check: %+v\n%s", o, log)
	}

	p := h.pass(&bytes.Buffer{})
	release, _, err := p.lock()
	if err != nil || release == nil {
		t.Fatalf("lock = %v", err)
	}
	defer release()
	reads := len(h.store.Reads())
	if o, err := h.pass(&bytes.Buffer{}).Run(context.Background()); err != nil || o.Held == "" || len(h.store.Reads()) != reads {
		t.Errorf("an overlapping pass: %+v, %v", o, err)
	}
}

// The list prints each scenario's last check and why it is due, the suite's
// figure, and the lessons closed unproved.
func TestTheListPrintsEachScenarioAndTheSuitesFigure(t *testing.T) {
	h := newHarness(t, map[string]string{"tk-aaa": "polecat", "tk-ccc": "polecat"})
	h.store.Put(recorded(t, "proofs", "check-aaa", "confirm-aaa", "check-ccc")...)
	h.beads.Put(fake.Bead{ID: "tk-x", Status: "closed", Labels: []string{Unproved}, Metadata: map[string]string{"task_kind": "feedback-pattern"}})
	var out bytes.Buffer
	p := h.pass(nil)
	if err := p.List(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"tk-aaa: lesson tk-aaa, class polecat on " + opus,
		"  last check: 2026-12-29, commit 1111111, " + opus + ", check: 1 of 3 failed, then 2 of 5 confirming",
		"  due: no, its last check is due again on 2027-01-28",
		"tk-ccc: lesson tk-ccc, class polecat on " + opus,
		"  last check: none",
		"  open check: begun 2026-12-29, commit 1111111, " + opus + ": proofs not graded, 0 of 1 failed, 2 runs errored",
		"  due: it has no complete check; a check begun 2026-12-29 is not complete",
		"  last 30 days: 3 of 8 runs failed (37.5%); commits 1111111; models " + opus + "; CLIs claude 2.1.358",
		"  30 days before: no complete check",
		"Lessons closed unproved: 1",
	} {
		if !strings.Contains(out.String(), want+"\n") {
			t.Errorf("the list lacks %q:\n%s", want, out.String())
		}
	}
}

// A pass that reaches its deadline stops the eval it runs and starts no other,
// then files from what the store holds: the run the stopped eval finished
// counts, the pass names what it left due, and the next pass runs the 2 runs
// still owed. The pass runs in a synctest bubble, so its deadline passes on the
// bubble's clock.
func TestAPassStopsItsEvalsAtItsDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t, map[string]string{"tk-aaa": "polecat"})
		h.store.OnEval = func(ctx context.Context, r promptfoo.Run) ([]promptfoo.Eval, error) {
			if a, _ := pffake.Parse(r.Args); a.Config == "proofs.yaml" {
				return h.eval(ctx, r)
			}
			<-ctx.Done()
			args := slices.Clone(r.Args)
			args[slices.Index(args, "--repeat")+1] = "1"
			h.script["tk-aaa|with"] = []pffake.Outcome{pffake.Fail}
			evals, err := h.eval(ctx, promptfoo.Run{Args: args, Env: r.Env})
			if err != nil {
				return nil, err
			}
			return evals, ctx.Err()
		}
		began := time.Now()
		o, log := h.run()
		if took := time.Since(began); !o.Stopped || took != Deadline || len(h.store.Runs()) != 2 || len(o.Filed) != 0 || o.Graded != 3 {
			t.Fatalf("a pass at its deadline: %+v after %s, %d evals\n%s", o, took, len(h.store.Runs()), log)
		}
		if o.Left["tk-aaa"] != "it has no complete check; a check begun 2026-12-29 is not complete" {
			t.Errorf("the pass left %q", o.Left)
		}
		h.store.OnEval = h.eval
		h.run()
		if a, _ := pffake.Parse(h.store.Runs()[2].Args); a.Repeat != 2 || a.Tags["commit"] != commit2 {
			t.Errorf("the next pass's eval = %q, want the check's 2 owed runs", h.store.Runs()[2].Args)
		}
	})
}
