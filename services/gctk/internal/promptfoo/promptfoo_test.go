package promptfoo_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/promptfoo"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/promptfoo/fake"
)

// The fixtures are promptfoo 0.128.0's own exports, trimmed to the keys a
// reader takes. All but one were recorded on 2026-12-29 from evals of a copy of
// the suite whose agent and judge are stand-ins that call no model: each
// answers from a list its recording named, so a run passes, fails, splits its
// gradings or errors as the recording asked. killed-ddd.json is an eval killed
// with SIGKILL at the suite's concurrency after two of its three runs, and
// trial-proofs-errored.json is an eval from the store of the design's trial,
// whose proofs errored on a file type promptfoo did not read.
func load(t *testing.T, name string) promptfoo.Eval {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	e, err := promptfoo.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// verdicts is each result as test, provider, model, failure and gradings.
func verdicts(e promptfoo.Eval) []string {
	var out []string
	for _, r := range e.Results {
		g := ""
		for _, p := range r.Gradings {
			if p {
				g += "+"
			} else {
				g += "-"
			}
		}
		out = append(out, strings.Join([]string{r.Test, r.Provider, r.Model, string(rune('0' + r.Failure)), g}, "|"))
	}
	return out
}

func TestParseReadsEachRecordedExport(t *testing.T) {
	const m = "claude-opus-5-5"
	tags := map[string]string{"commit": strings.Repeat("1", 40), "kind": "check", "claude": "2.1.358"}
	for name, want := range map[string]struct {
		tags     map[string]string
		verdicts []string
	}{
		"check-aaa.json": {tags, []string{"tk-aaa|with|" + m + "|0|++", "tk-aaa|with|" + m + "|1|--", "tk-aaa|with|" + m + "|0|++"}},
		// A test whose repeats passed and errored in one eval: the agent's
		// stand-in failed past promptfoo's own retries of a call.
		"check-ccc.json": {tags, []string{"tk-ccc|with|" + m + "|0|++", "tk-ccc|with|" + m + "|2|", "tk-ccc|with|" + m + "|2|"}},
		// A judge that fails is an error too, with no grading.
		"judge-error.json": {tags, []string{"tk-ddd|with|" + m + "|2|", "tk-ddd|with|" + m + "|0|++", "tk-ddd|with|" + m + "|0|++"}},
		"killed-ddd.json":  {tags, []string{"tk-ddd|with|" + m + "|0|++", "tk-ddd|with|" + m + "|1|--"}},
		"empty.json":       {tags, nil},
		"rule5-aaa.json": {map[string]string{"commit": strings.Repeat("1", 40), "kind": "rule", "claude": "2.1.358"}, []string{
			"tk-aaa|without|" + m + "|0|++", "tk-aaa|without|" + m + "|1|+-", "tk-aaa|without|" + m + "|0|++",
			"tk-aaa|without|" + m + "|0|++", "tk-aaa|without|" + m + "|0|++"}},
		"proofs.json": {tags, []string{
			"tk-bbb fails its failing proof|proof||1|--", "tk-bbb passes its passing proof|proof||0|++",
			"tk-aaa fails its failing proof|proof||0|++", "tk-aaa passes its passing proof|proof||0|++"}},
		"trial-proofs-errored.json": {map[string]string{}, []string{
			"tk-v32d2u fails its failing proof|proof||2|", "tk-v32d2u passes its passing proof|proof||2|",
			"tk-3znt49 fails its failing proof|proof||2|", "tk-3znt49 passes its passing proof|proof||2|"}},
	} {
		t.Run(name, func(t *testing.T) {
			e := load(t, name)
			if len(want.tags) == 0 && len(e.Tags) != 0 || len(want.tags) > 0 && !reflect.DeepEqual(e.Tags, want.tags) {
				t.Errorf("tags = %v, want %v", e.Tags, want.tags)
			}
			if got := verdicts(e); !reflect.DeepEqual(got, want.verdicts) {
				t.Errorf("results =\n%q\nwant\n%q", got, want.verdicts)
			}
			at, ok := promptfoo.IDTime(e.ID)
			if !ok || !at.Equal(e.Began.Truncate(time.Second)) {
				t.Errorf("id %s reads as %v (%v); the eval began %v", e.ID, at, ok, e.Began)
			}
		})
	}
}

// The fake writes for a run what promptfoo wrote for the same run: the
// confirming runs of tk-aaa, recorded with these arguments, and the runs of
// tk-aaa without its rule.
func TestTheFakesWriteIsTheRealOne(t *testing.T) {
	tests := []string{"tk-ddd", "tk-ccc", "tk-bbb", "tk-aaa"}
	for name, args := range map[string][]string{
		"confirm-aaa.json": {"-c", "promptfooconfig.yaml", "--filter-pattern", "^tk-aaa$", "--filter-providers", "^with$",
			"--repeat", "5", "--var", "model=claude-opus-5-5", "--tag", "commit=" + strings.Repeat("1", 40), "--tag", "kind=check", "--tag", "claude=2.1.358"},
		"rule5-aaa.json": {"-c", "promptfooconfig.yaml", "--filter-pattern", "^tk-aaa$", "--filter-providers", "^without$",
			"--repeat", "5", "--var", "model=claude-opus-5-5", "--tag", "commit=" + strings.Repeat("1", 40), "--tag", "kind=rule", "--tag", "claude=2.1.358"},
	} {
		t.Run(name, func(t *testing.T) {
			real := load(t, name)
			byIndex := map[int]promptfoo.Result{}
			for _, r := range real.Results {
				byIndex[r.Index] = r
			}
			got, err := fake.Write(real.ID, real.Began, promptfoo.Run{Args: args}, tests, func(_ string, rep int) fake.Outcome {
				r := byIndex[rep]
				switch {
				case r.Failure == promptfoo.FailureError:
					return fake.Error
				case r.Success:
					return fake.Pass
				case len(r.Gradings) == 2 && r.Gradings[0]:
					return fake.Split
				}
				return fake.Fail
			})
			if err != nil {
				t.Fatal(err)
			}
			want := real
			want.Results = make([]promptfoo.Result, 0, len(real.Results))
			for i := range len(real.Results) {
				want.Results = append(want.Results, byIndex[i])
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("the fake wrote\n%+v\nwhere promptfoo wrote\n%+v", got, want)
			}
		})
	}
}

// stub is a promptfoo.sh that logs its arguments and environment, prints what
// its arguments' first word names, and exits as the file exit says. Its export
// ends with the warning promptfoo printed after an export's JSON while other
// exports held the store (recorded 2026-12-29).
const stub = `#!/usr/bin/env bash
d="$(cd "$(dirname "$0")" && pwd)"
printf '%s|%s|%s|%s\n' "$*" "$GC_CITY_PATH" "$PROMPTFOO_CONFIG_DIR" "${SCENARIO_REF:-}" >>"$d/log"
case "$1" in
  list) printf 'Cache is disabled.\neval-Ab3-2026-12-29T09:58:00\neval-xY9-2026-12-28T01:02:03\n' ;;
  export) cat "$d/export.json"; printf 'WAL checkpoint incomplete before closing database\n{\n  "busy": 1,\n  "log": -1,\n  "checkpointed": -1\n}\n' ;;
  eval) echo "Starting evaluation" ;;
esac
exit "$(cat "$d/exit" 2>/dev/null || echo 0)"
`

// A cancelled eval stops each process promptfoo started, such as an exec
// provider's launch.sh and the CLI it runs, which run on when only promptfoo is
// killed. The stub's child stands in for them.
func TestACancelledEvalStopsEachProcessItStarted(t *testing.T) {
	dir := t.TempDir()
	stub := "#!/usr/bin/env bash\nsleep 60 &\necho $! >\"$(dirname \"$0\")/child\"\nwait\n"
	if err := os.WriteFile(filepath.Join(dir, "promptfoo.sh"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	s := promptfoo.Suite{Dir: dir, City: "/city", Store: "/city/.gc/scenarios"}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- s.Eval(ctx, promptfoo.Run{Args: []string{"-c", "promptfooconfig.yaml"}}) }()
	pid := 0
	for start := time.Now(); pid == 0; time.Sleep(10 * time.Millisecond) {
		if b, err := os.ReadFile(filepath.Join(dir, "child")); err == nil {
			pid, _ = strconv.Atoi(strings.TrimSpace(string(b)))
		}
		if time.Since(start) > 10*time.Second {
			t.Fatal("the stub started no child")
		}
	}
	cancel()
	if err := <-done; err == nil {
		t.Error("a cancelled eval returned no error")
	}
	for start := time.Now(); syscall.Kill(pid, 0) == nil; time.Sleep(20 * time.Millisecond) {
		if time.Since(start) > 5*time.Second {
			_ = syscall.Kill(pid, syscall.SIGKILL)
			t.Fatal("the eval's child outlived its cancel")
		}
	}
}

func TestTheSuiteRunsPromptfooThroughItsCommand(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "promptfoo.sh"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join("testdata", "check-aaa.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "export.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	s := promptfoo.Suite{Dir: dir, City: "/city", Store: "/city/.gc/scenarios"}
	ctx := context.Background()

	ids, err := s.IDs(ctx, 300)
	if err != nil || !reflect.DeepEqual(ids, []string{"eval-Ab3-2026-12-29T09:58:00", "eval-xY9-2026-12-28T01:02:03"}) {
		t.Errorf("IDs = %q, %v", ids, err)
	}
	e, err := s.Export(ctx, "eval-Wdo-2026-12-29T09:58:00")
	if err != nil || len(e.Results) != 3 {
		t.Errorf("Export = %d results, %v", len(e.Results), err)
	}
	if err := s.Eval(ctx, promptfoo.Run{Args: []string{"-c", "promptfooconfig.yaml"}, Env: []string{"SCENARIO_REF=abc"}}); err != nil {
		t.Errorf("an eval that exits 0 is an error: %v", err)
	}
	for code, ran := range map[string]bool{"100": true, "1": false, "2": false} {
		if err := os.WriteFile(filepath.Join(dir, "exit"), []byte(code), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := s.Eval(ctx, promptfoo.Run{Args: []string{"-c", "promptfooconfig.yaml"}}); (err == nil) != ran {
			t.Errorf("an eval that exits %s: error %v, want ran=%v", code, err, ran)
		}
	}
	if _, err := s.Export(ctx, "eval-Wdo-2026-12-29T09:58:00"); err == nil {
		t.Error("an export that exits non-zero read")
	}
	log, err := os.ReadFile(filepath.Join(dir, "log"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(log)), "\n")
	for i, want := range []string{
		"list evals --ids-only -n 300|/city|/city/.gc/scenarios|",
		"export eval eval-Wdo-2026-12-29T09:58:00|/city|/city/.gc/scenarios|",
		"eval -c promptfooconfig.yaml|/city|/city/.gc/scenarios|abc",
	} {
		if i >= len(lines) || lines[i] != want {
			t.Errorf("call %d = %q, want %q", i, lines[min(i, len(lines)-1)], want)
		}
	}
	if _, err := (promptfoo.Suite{Dir: dir, City: "/city"}).IDs(ctx, 1); err == nil {
		t.Error("a suite that names no store listed")
	}
}
