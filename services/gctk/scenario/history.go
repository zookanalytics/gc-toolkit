package scenario

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/promptfoo"
)

// The record of the checks is promptfoo's store, which promptfoo writes and
// nothing else does. Each run of a scenario tags its eval with the commit
// whose instructions it took and the run's kind, and gives the eval the model
// it asked for as the test's model variable, so each result names its
// scenario, side, commit, model and verdict. A pass and the list read the
// record from the store each time, and keep none of their own.

// The kinds of run an eval's kind tag names.
const (
	// KindCheck is a pass's check: its proofs and its runs with the rule.
	KindCheck = "check"
	// KindRule is a check's runs without the lesson's rule, at a model change.
	KindRule = "rule"
	// KindProof is a fix's proving run, which the fix's builder runs.
	KindProof = "proof"
)

// The sides a result's provider label names.
const (
	SideWith    = "with"
	SideWithout = "without"
	SideProof   = "proof"
)

// The two proofs a scenario's proofs.yaml names, by the end of each test's
// description.
const (
	failingProof = " fails its failing proof"
	passingProof = " passes its passing proof"
)

// Window is how far back a read takes the store: two of the 30-day spans the
// list's figure compares, which hold every scenario's last check while each
// is checked once its last is 30 days old.
const Window = 60 * 24 * time.Hour

// exportsAtOnce bounds the exports a read runs at once. Each export starts
// promptfoo, which takes about two seconds before it reads.
const exportsAtOnce = 8

// Store is promptfoo's store of the suite's runs, as gctk reaches it.
type Store interface {
	IDs(ctx context.Context, n int) ([]string, error)
	Export(ctx context.Context, id string) (promptfoo.Eval, error)
	Eval(ctx context.Context, r promptfoo.Run) error
}

// Run is one result of a run of a scenario.
type Run struct {
	// Eval is the eval that holds the result, and Began when the eval
	// began. A result keeps no time of its own.
	Eval  string
	Began time.Time
	// Index is the result's testIdx within its eval.
	Index int
	// Scenario is the scenario the result's test runs.
	Scenario string
	// Kind and Commit are the eval's tags, and Model the test's model
	// variable.
	Kind, Commit, Model string
	// Side is the provider's label: with, without or proof.
	Side string
	// Proof is which proof a proof result graded: failing or passing.
	Proof string
	// Errored is a result promptfoo recorded as an error, which no grading
	// graded, and Passed one whose every grading passed.
	Errored, Passed bool
	// Gradings is each grading's verdict.
	Gradings []bool
	// CLIs is the version of each CLI the eval's tags name, by CLI.
	CLIs map[string]string
}

// History is every result of a run of a scenario that the store holds from
// Since, and the evals it was read from.
type History struct {
	Since time.Time
	Runs  []Run
	evals map[string]bool
}

// ReadHistory reads every eval the store holds from since. promptfoo lists the
// newest evals first, so the read asks for twice as many each time until the
// list ends or its oldest eval began before since, and exports each eval that
// began from since, its id's time deciding, and each whose id does not say.
func ReadHistory(ctx context.Context, s Store, since time.Time) (*History, error) {
	r := &History{Since: since, evals: map[string]bool{}}
	return r, r.read(ctx, s, 256)
}

// Refresh reads the evals the store holds that the record does not, newest
// first, the ones a pass's own runs wrote among them.
func (r *History) Refresh(ctx context.Context, s Store) error { return r.read(ctx, s, 32) }

func (r *History) read(ctx context.Context, s Store, n int) error {
	var fresh []string
	for {
		ids, err := s.IDs(ctx, n)
		if err != nil {
			return err
		}
		fresh = fresh[:0]
		reached := len(ids) < n
		for _, id := range ids {
			at, ok := promptfoo.IDTime(id)
			if ok && at.Before(r.Since) || r.evals[id] {
				reached = true
				continue
			}
			fresh = append(fresh, id)
		}
		if reached {
			break
		}
		n *= 2
	}
	evals := make([]promptfoo.Eval, len(fresh))
	errs := make([]error, len(fresh))
	var wg sync.WaitGroup
	slots := make(chan struct{}, exportsAtOnce)
	for i, id := range fresh {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			evals[i], errs[i] = s.Export(ctx, id)
		}()
	}
	wg.Wait()
	for i, e := range evals {
		if errs[i] != nil {
			return errs[i]
		}
		r.evals[fresh[i]] = true
		if e.Began.Before(r.Since) {
			continue
		}
		r.Runs = append(r.Runs, runs(e)...)
	}
	return nil
}

// runs is each result of e as a run of a scenario. An eval without a kind or a
// commit tag is no run of a check, such as an eval a scenario's builder ran by
// hand, and gives none.
func runs(e promptfoo.Eval) []Run {
	kind, commit := e.Tags["kind"], e.Tags["commit"]
	if kind == "" || commit == "" {
		return nil
	}
	clis := map[string]string{}
	for _, cli := range []string{"claude", "codex"} {
		if v := e.Tags[cli]; v != "" {
			clis[cli] = v
		}
	}
	out := make([]Run, 0, len(e.Results))
	for _, res := range e.Results {
		run := Run{
			Eval: e.ID, Began: e.Began, Index: res.Index, Scenario: res.Test,
			Kind: kind, Commit: commit, Model: res.Model, Side: res.Provider,
			Errored: res.Failure == promptfoo.FailureError, Passed: res.Success,
			Gradings: res.Gradings, CLIs: clis,
		}
		if run.Side == SideProof {
			switch {
			case strings.HasSuffix(res.Test, failingProof):
				run.Scenario, run.Proof = strings.TrimSuffix(res.Test, failingProof), "failing"
			case strings.HasSuffix(res.Test, passingProof):
				run.Scenario, run.Proof = strings.TrimSuffix(res.Test, passingProof), "passing"
			default:
				continue
			}
		}
		// A result whose gradings promptfoo did not record in full graded
		// nothing, so it is owed again as an error is.
		if !run.Errored && len(run.Gradings) < 2 {
			run.Errored = true
		}
		out = append(out, run)
	}
	return out
}

// newRuns is each run of r from an eval not in before.
func (r *History) newRuns(before map[string]bool) []Run {
	var out []Run
	for _, run := range r.Runs {
		if !before[run.Eval] {
			out = append(out, run)
		}
	}
	return out
}

// seen is the evals r was read from.
func (r *History) seen() map[string]bool {
	out := make(map[string]bool, len(r.evals))
	for id := range r.evals {
		out[id] = true
	}
	return out
}

// sortRuns orders runs as they ran: by their eval's start, then their index.
func sortRuns(runs []Run) {
	slices.SortStableFunc(runs, func(a, b Run) int {
		if c := a.Began.Compare(b.Began); c != 0 {
			return c
		}
		if c := strings.Compare(a.Eval, b.Eval); c != 0 {
			return c
		}
		return a.Index - b.Index
	})
}

// short is a commit's first seven characters, as a line names it.
func short(commit string) string {
	if len(commit) > 7 {
		return commit[:7]
	}
	return commit
}

// day is a time as a line names its date.
func day(t time.Time) string { return t.UTC().Format("2006-01-02") }

// plural is n and noun, with noun's plural for any count but one.
func plural(n int, noun string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", noun)
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
