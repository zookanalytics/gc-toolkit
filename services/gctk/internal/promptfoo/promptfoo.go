// Package promptfoo is the adapter for promptfoo, the eval runner the suite of
// lesson scenarios runs on. It runs promptfoo only through the suite's own
// command, promptfoo/promptfoo.sh, which runs the version the suite pins from
// the install every checkout on the host shares, and it names the store each
// call reads or writes. It reads that store only through promptfoo's own
// commands, `list evals` and `export eval`, never through the tables of its
// database, which promptfoo's migrations change.
package promptfoo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Suite is the suite of scenarios as one checkout holds it, and the store its
// runs write.
type Suite struct {
	// Dir is the suite's directory, which holds promptfoo.sh and the
	// configurations it runs.
	Dir string
	// City is the city's root, which promptfoo.sh takes the install from.
	City string
	// Store is the store, PROMPTFOO_CONFIG_DIR, that each call names.
	Store string
}

// FailedTests is the exit promptfoo gives an eval that ran and holds a test
// that failed or errored, its PROMPTFOO_FAILED_TEST_EXIT_CODE by default.
const FailedTests = 100

// Eval is one eval as `promptfoo export eval` prints it, less what no reader
// here needs: its id, when it was made, the tags it was started with, and
// each result it holds.
type Eval struct {
	ID      string
	Began   time.Time
	Tags    map[string]string
	Results []Result
}

// Result is one result of an eval: one repeat of one test on one provider.
type Result struct {
	// Index is the result's testIdx. Each repeat of a test takes its own.
	Index int
	// Test is the test's description.
	Test string
	// Provider is the label of the provider that ran it.
	Provider string
	// Model is the test's model variable, "" when it has none.
	Model string
	// Success is promptfoo's verdict: every assertion passed.
	Success bool
	// Failure is promptfoo's failureReason: 0 for none, 1 for an assertion
	// that failed, 2 for an error, which neither passes nor fails.
	Failure int
	// Gradings holds each assertion's verdict, in the test's order. A result
	// that errored holds none.
	Gradings []bool
}

// FailureError is the failureReason promptfoo gives a result that errored.
const FailureError = 2

// export is the part of an export's JSON an Eval is read from.
type export struct {
	EvalID string `json:"evalId"`
	Config struct {
		Tags map[string]string `json:"tags"`
	} `json:"config"`
	Results struct {
		Timestamp string `json:"timestamp"`
		Results   []struct {
			TestIdx       int  `json:"testIdx"`
			Success       bool `json:"success"`
			FailureReason int  `json:"failureReason"`
			Provider      struct {
				Label string `json:"label"`
			} `json:"provider"`
			TestCase struct {
				Description string `json:"description"`
			} `json:"testCase"`
			Vars          map[string]json.RawMessage `json:"vars"`
			GradingResult *struct {
				ComponentResults []struct {
					Pass bool `json:"pass"`
				} `json:"componentResults"`
			} `json:"gradingResult"`
		} `json:"results"`
	} `json:"results"`
}

// Parse reads an export of one eval, as `promptfoo export eval` prints it.
func Parse(raw []byte) (Eval, error) {
	var e export
	if err := json.Unmarshal(raw, &e); err != nil {
		return Eval{}, fmt.Errorf("the export does not read as an eval: %w", err)
	}
	if e.EvalID == "" {
		return Eval{}, errors.New("the export names no eval")
	}
	began, err := time.Parse(time.RFC3339Nano, e.Results.Timestamp)
	if err != nil {
		return Eval{}, fmt.Errorf("eval %s's timestamp %q does not read: %w", e.EvalID, e.Results.Timestamp, err)
	}
	out := Eval{ID: e.EvalID, Began: began.UTC(), Tags: e.Config.Tags, Results: make([]Result, 0, len(e.Results.Results))}
	for _, r := range e.Results.Results {
		res := Result{
			Index: r.TestIdx, Test: r.TestCase.Description, Provider: r.Provider.Label,
			Success: r.Success, Failure: r.FailureReason,
		}
		if raw, ok := r.Vars["model"]; ok {
			_ = json.Unmarshal(raw, &res.Model)
		}
		if r.GradingResult != nil {
			for _, c := range r.GradingResult.ComponentResults {
				res.Gradings = append(res.Gradings, c.Pass)
			}
		}
		out.Results = append(out.Results, res)
	}
	return out, nil
}

// idForm is an eval's id as promptfoo makes it: three characters, then the
// time the eval was made, in UTC to the second.
var idForm = regexp.MustCompile(`^eval-[A-Za-z0-9]{3}-(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})$`)

// IDTime is the time an eval's id says it was made, and false for an id not in
// promptfoo's form.
func IDTime(id string) (time.Time, bool) {
	m := idForm.FindStringSubmatch(id)
	if m == nil {
		return time.Time{}, false
	}
	t, err := time.Parse("2006-01-02T15:04:05", m[1])
	if err != nil {
		return time.Time{}, false
	}
	return t.UTC(), true
}

// IDs lists the ids of the newest n evals in the store, newest first, as one
// `promptfoo list evals --ids-only -n <n>`. promptfoo lists 100 when no count
// is named, so a reader that wants every eval since a time asks again with a
// larger count until the list reaches past it.
func (s Suite) IDs(ctx context.Context, n int) ([]string, error) {
	out, err := s.run(ctx, nil, "list", "evals", "--ids-only", "-n", strconv.Itoa(n))
	if err != nil {
		return nil, fmt.Errorf("promptfoo list evals did not read the store %s: %w", s.Store, err)
	}
	var ids []string
	for _, line := range strings.Split(out, "\n") {
		if line = strings.TrimSpace(line); strings.HasPrefix(line, "eval-") && !strings.ContainsAny(line, " \t") {
			ids = append(ids, line)
		}
	}
	return ids, nil
}

// Export reads one eval from the store, as one `promptfoo export eval <id>`,
// which prints the eval's JSON on its standard output. It reads the first JSON
// value printed there, since promptfoo prints a warning after it on the same
// stream when another process holds the store's database as it closes, such
// as "WAL checkpoint incomplete before closing database" and the checkpoint's
// result, which several exports at once give.
func (s Suite) Export(ctx context.Context, id string) (Eval, error) {
	out, err := s.run(ctx, nil, "export", "eval", id)
	if err != nil {
		return Eval{}, fmt.Errorf("promptfoo export eval %s did not read: %w", id, err)
	}
	var first json.RawMessage
	if i := strings.IndexByte(out, '{'); i < 0 || json.NewDecoder(strings.NewReader(out[i:])).Decode(&first) != nil {
		return Eval{}, fmt.Errorf("promptfoo export eval %s printed no JSON object", id)
	}
	e, err := Parse(first)
	if err != nil {
		return Eval{}, fmt.Errorf("promptfoo export eval %s: %w", id, err)
	}
	return e, nil
}

// Run is one eval to run: its arguments after `eval`, and the environment it
// adds to gctk's own, such as the commit whose instructions its runs take.
type Run struct {
	Args []string
	Env  []string
}

// Eval runs one eval, as `promptfoo eval <args>` from the suite's directory.
// promptfoo writes each result to the store as it finishes, so an eval that
// ends early keeps the results it had. An eval that ran exits 0, or
// FailedTests when a test failed or errored, and any other exit is an error.
func (s Suite) Eval(ctx context.Context, r Run) error {
	if _, err := s.run(ctx, r.Env, append([]string{"eval"}, r.Args...)...); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && ee.ExitCode() == FailedTests {
			return nil
		}
		return fmt.Errorf("promptfoo eval did not run: %w", err)
	}
	return nil
}

// run runs promptfoo.sh with args from the suite's directory, with the city
// and the store named and env added, and returns its standard output.
func (s Suite) run(ctx context.Context, env []string, args ...string) (string, error) {
	if s.Dir == "" || s.City == "" || s.Store == "" {
		return "", errors.New("the suite names no directory, no city or no store")
	}
	cmd := exec.CommandContext(ctx, filepath.Join(s.Dir, "promptfoo.sh"), args...)
	cmd.Dir = s.Dir
	cmd.Env = append(os.Environ(), "GC_CITY_PATH="+s.City, "PROMPTFOO_CONFIG_DIR="+s.Store,
		"PROMPTFOO_DISABLE_TELEMETRY=1", "PROMPTFOO_DISABLE_UPDATE=1")
	cmd.Env = append(cmd.Env, env...)
	// A cancel kills promptfoo's whole process group, since the exec providers
	// it starts, and the CLIs they run, run on when only promptfoo is killed.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 10 * time.Second
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		if len(msg) > 400 {
			msg = msg[len(msg)-400:]
		}
		if msg != "" {
			return stdout.String(), fmt.Errorf("%w: %s", err, msg)
		}
		return stdout.String(), err
	}
	return stdout.String(), nil
}
