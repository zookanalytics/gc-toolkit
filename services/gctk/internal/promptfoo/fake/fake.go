// Package fake is the promptfoo adapter's fake: a store of evals in memory,
// which answers a list and an export as promptfoo's own commands do, and which
// writes for each eval a domain runs the eval its test says that run wrote, so
// a domain's rules about the store are tested with no promptfoo
// (docs/gctk-architecture.md, "The adapters").
package fake

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/promptfoo"
)

// Store is an in-memory store of evals, safe for concurrent use.
type Store struct {
	mu    sync.Mutex
	evals []promptfoo.Eval
	runs  []promptfoo.Run
	lists []int
	reads []string

	// OnEval answers an eval a domain runs, under the context the domain ran
	// it with: the evals it wrote, and the error its exit gives. Nil writes
	// nothing and exits 0.
	OnEval func(ctx context.Context, r promptfoo.Run) ([]promptfoo.Eval, error)
	// ListErr fails every list, and ExportErr every export.
	ListErr, ExportErr error
}

// Put adds evals to the store, as runs before the test's would have.
func (s *Store) Put(evals ...promptfoo.Eval) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.evals = append(s.evals, evals...)
}

// IDs lists the ids of the newest n evals, newest first, as `promptfoo list
// evals --ids-only -n <n>` does.
func (s *Store) IDs(_ context.Context, n int) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lists = append(s.lists, n)
	if s.ListErr != nil {
		return nil, s.ListErr
	}
	evals := slices.Clone(s.evals)
	slices.SortStableFunc(evals, func(a, b promptfoo.Eval) int { return b.Began.Compare(a.Began) })
	var ids []string
	for i, e := range evals {
		if i == n {
			break
		}
		ids = append(ids, e.ID)
	}
	return ids, nil
}

// Export reads one eval, and an id the store does not hold is an error, as
// promptfoo's export of one exits 1.
func (s *Store) Export(_ context.Context, id string) (promptfoo.Eval, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reads = append(s.reads, id)
	if s.ExportErr != nil {
		return promptfoo.Eval{}, s.ExportErr
	}
	for _, e := range s.evals {
		if e.ID == id {
			return e, nil
		}
	}
	return promptfoo.Eval{}, fmt.Errorf("no eval found with ID %s", id)
}

// Eval records the run and writes what OnEval says it wrote.
func (s *Store) Eval(ctx context.Context, r promptfoo.Run) error {
	s.mu.Lock()
	s.runs = append(s.runs, promptfoo.Run{Args: slices.Clone(r.Args), Env: slices.Clone(r.Env)})
	on := s.OnEval
	s.mu.Unlock()
	if on == nil {
		return nil
	}
	evals, err := on(ctx, r)
	s.Put(evals...)
	return err
}

// Runs is each eval a domain ran, in order.
func (s *Store) Runs() []promptfoo.Run {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.runs)
}

// Lists is the count each list asked for, in order, and Reads each eval id an
// export asked for.
func (s *Store) Lists() []int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.lists)
}

// Reads is each eval id an export asked for, in order.
func (s *Store) Reads() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.reads)
}

// Outcome is what one run of a test came to.
type Outcome int

const (
	// Pass is a run both gradings passed.
	Pass Outcome = iota
	// Fail is a run both gradings failed.
	Fail
	// Split is a run the first grading passed and the second failed.
	Split
	// Error is a run that errored, which no grading graded.
	Error
)

// Arguments is what an eval's arguments ask of promptfoo: the configuration,
// the pattern a test's description matches, the provider label it keeps, the
// repeat count, the model variable and the tags.
type Arguments struct {
	Config, Pattern, Providers, Model string
	Repeat                            int
	Tags                              map[string]string
}

// Parse reads an eval's arguments, and refuses one it does not know, so a test
// learns of an argument the fake would not act on.
func Parse(args []string) (Arguments, error) {
	a := Arguments{Repeat: 1, Tags: map[string]string{}}
	for i := 0; i < len(args); i++ {
		flag := args[i]
		switch flag {
		case "--no-progress-bar", "--no-table":
			continue
		}
		if i+1 >= len(args) {
			return a, fmt.Errorf("%s needs a value", flag)
		}
		i++
		v := args[i]
		switch flag {
		case "-c":
			a.Config = v
		case "--filter-pattern":
			a.Pattern = v
		case "--filter-providers":
			a.Providers = v
		case "--repeat":
			n, err := strconv.Atoi(v)
			if err != nil || n < 1 {
				return a, fmt.Errorf("--repeat %q is no count", v)
			}
			a.Repeat = n
		case "--var":
			name, value, _ := strings.Cut(v, "=")
			if name != "model" {
				return a, fmt.Errorf("--var %s is not the model", v)
			}
			a.Model = value
		case "--tag":
			name, value, ok := strings.Cut(v, "=")
			if !ok {
				return a, fmt.Errorf("--tag %q names no value", v)
			}
			a.Tags[name] = value
		default:
			return a, fmt.Errorf("the fake knows no %s", flag)
		}
	}
	if a.Config == "" {
		return a, errors.New("no configuration")
	}
	return a, nil
}

// Write is the eval a run writes, as promptfoo writes it: one result for each
// repeat of each test the pattern matches, on the provider the run keeps, each
// with the run's model and its own testIdx, under the run's tags. tests are the
// descriptions of the configuration's tests, and outcome says what each repeat
// came to. A proof test runs once on the provider labeled proof and its model
// variable is empty, since proofs.yaml takes no --var model.
func Write(id string, began time.Time, r promptfoo.Run, tests []string, outcome func(test string, repeat int) Outcome) (promptfoo.Eval, error) {
	a, err := Parse(r.Args)
	if err != nil {
		return promptfoo.Eval{}, err
	}
	pattern, err := regexp.Compile(a.Pattern)
	if err != nil {
		return promptfoo.Eval{}, err
	}
	provider := strings.TrimSuffix(strings.TrimPrefix(a.Providers, "^"), "$")
	if a.Config == "proofs.yaml" {
		provider = "proof"
	}
	e := promptfoo.Eval{ID: id, Began: began, Tags: a.Tags}
	idx := 0
	for _, test := range tests {
		if a.Pattern != "" && !pattern.MatchString(test) {
			continue
		}
		for rep := 0; rep < a.Repeat; rep++ {
			res := promptfoo.Result{Index: idx, Test: test, Provider: provider, Model: a.Model}
			switch outcome(test, rep) {
			case Pass:
				res.Success, res.Gradings = true, []bool{true, true}
			case Fail:
				res.Failure, res.Gradings = 1, []bool{false, false}
			case Split:
				res.Failure, res.Gradings = 1, []bool{true, false}
			case Error:
				res.Failure = promptfoo.FailureError
			}
			e.Results = append(e.Results, res)
			idx++
		}
	}
	return e, nil
}
