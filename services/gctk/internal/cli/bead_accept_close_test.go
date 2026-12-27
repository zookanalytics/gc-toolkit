package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// closeCity is a scratch city for gctk bead recommend and gctk bead accept on
// a close: the compiled fake gc on PATH, serving the store of a rig whose
// prefix is tk, holding tk-anc under hold:mayor, its open question tk-g1 and
// tk-b2, the bead that carries its work, and this checkout's scripts, whose
// bead-rehome.sh makes the close.
type closeCity struct {
	t          *testing.T
	db, log    string
	scriptsDir string
}

func newCloseCity(t *testing.T) *closeCity {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	build := exec.Command("go", "build", "-o", filepath.Join(bin, "gc"), "../gcbd/fakegc")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("the fake gc did not build: %v\n%s", err, out)
	}
	scripts, err := filepath.Abs("../../../../assets/scripts")
	if err != nil {
		t.Fatal(err)
	}
	c := &closeCity{t: t, db: filepath.Join(dir, "rig", ".beads"), log: filepath.Join(dir, "gc.log"), scriptsDir: scripts}
	for _, d := range []string{c.db, filepath.Join(dir, "city", ".gc")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	rows := `[` +
		`{"id":"tk-anc","title":"the subject","status":"open","issue_type":"task","priority":2,"labels":["hold:mayor"],"created_at":"2026-12-16T00:00:00Z"},` +
		`{"id":"tk-g1","title":"close the subject?","status":"open","issue_type":"gate","await_type":"human","await_id":"validate-close","priority":2,"created_at":"2026-12-16T01:00:00Z"},` +
		`{"id":"tk-b2","title":"the canonical","status":"open","issue_type":"task","priority":2,"created_at":"2026-12-15T00:00:00Z"}]`
	for name, body := range map[string]string{"beads.json": rows, "deps.txt": "tk-g1|blocks|tk-anc\n", "kv.txt": "", "comments.json": "[]"} {
		if err := os.WriteFile(filepath.Join(c.db, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rigs := filepath.Join(dir, "rigs.json")
	if err := os.WriteFile(rigs, []byte(`{"rigs":[{"name":"gc-toolkit","prefix":"tk","path":"`+filepath.Dir(c.db)+`","hq":true}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, kv := range os.Environ() {
		if name, _, _ := strings.Cut(kv, "="); strings.HasPrefix(name, "GC_") || strings.HasPrefix(name, "BEADS_") || strings.HasPrefix(name, "STUB_") {
			t.Setenv(name, "")
			if err := os.Unsetenv(name); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GC_CITY_PATH", filepath.Join(dir, "city"))
	t.Setenv("STUB_RIGS", rigs)
	t.Setenv("STUB_STORE", filepath.Join(c.db, "beads.json"))
	t.Setenv("STUB_DEPS", filepath.Join(c.db, "deps.txt"))
	t.Setenv("STUB_KV", filepath.Join(c.db, "kv.txt"))
	t.Setenv("STUB_COMMENTS", filepath.Join(c.db, "comments.json"))
	t.Setenv("STUB_GC_LOG", c.log)
	t.Setenv("STUB_ENFORCE_BLOCKS", "1")
	t.Setenv("GCTK_SCRIPTS_DIR", scripts)
	return c
}

// run runs gctk with args and answers its exit and what it printed.
func (c *closeCity) run(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := Run(args, "test", &out, &errb)
	return code, out.String(), errb.String()
}

// row is the bead's row in the store.
func (c *closeCity) row(id string) map[string]any {
	c.t.Helper()
	raw, err := os.ReadFile(filepath.Join(c.db, "beads.json"))
	if err != nil {
		c.t.Fatal(err)
	}
	var rows []map[string]any
	if err := json.Unmarshal(raw, &rows); err != nil {
		c.t.Fatal(err)
	}
	for _, r := range rows {
		if r["id"] == id {
			return r
		}
	}
	c.t.Fatalf("the store holds no %s", id)
	return nil
}

func (c *closeCity) meta(id, key string) string {
	m, _ := c.row(id)["metadata"].(map[string]any)
	v, _ := m[key].(string)
	return v
}

func (c *closeCity) labels(id string) []string {
	var out []string
	l, _ := c.row(id)["labels"].([]any)
	for _, v := range l {
		out = append(out, v.(string))
	}
	return out
}

// calls is every call the fake gc logged since the mark.
func (c *closeCity) calls(mark int) []string {
	raw, _ := os.ReadFile(c.log)
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if mark > len(lines) {
		return nil
	}
	return lines[mark:]
}

func (c *closeCity) record() {
	c.t.Helper()
	if code, _, errb := c.run("bead", "recommend", "tk-anc", "--gate", "tk-g1", "--act", "close", "--kind", "duplicate", "--successor", "tk-b2",
		"--sentence", "close it as a duplicate of tk-b2"); code != 0 {
		c.t.Fatalf("gctk bead recommend of the close exited %d: %s", code, errb)
	}
}

// An Accept whose close landed before its record was cleared is finished by
// the next one, which names the question, as the stopped Accept's message
// does, or the closed bead: the question names the closed bead whose
// recommendation still names it, the bead names itself, not the bead its
// disposition names, and the finish lifts the hold and clears the record with
// no second close.
func TestBeadAcceptFinishesACloseThatLandedBeforeItsClear(t *testing.T) {
	const printed = "the command the stopped Accept names"
	for _, retry := range []string{printed, "tk-anc"} {
		t.Run(retry, func(t *testing.T) {
			c := newCloseCity(t)
			c.record()
			t.Setenv("STUB_UPDATE_FAIL_ON", "--remove-label hold:mayor")
			code, _, errb := c.run("bead", "accept", "tk-g1")
			if code != 4 || !strings.Contains(errb, "the write that lifts its hold:mayor did not land") {
				t.Fatalf("the first Accept exited %d: %s; want 4, its lift refused after the close", code, errb)
			}
			if c.row("tk-anc")["status"] != "closed" || c.meta("tk-anc", "gc.recommendation") == "" {
				t.Fatalf("tk-anc = %v; want it closed by the writer, its record kept", c.row("tk-anc"))
			}
			deps, _ := os.ReadFile(filepath.Join(c.db, "deps.txt"))
			if !strings.Contains(string(deps), "tk-anc|duplicates|tk-b2") {
				t.Fatalf("edges %q, want the writer's duplicates edge onto tk-b2", deps)
			}
			args := []string{"bead", "accept", retry}
			if retry == printed {
				_, named, ok := strings.Cut(errb, "The next Accept finishes the lift and the clear without making its act again: ")
				if !ok || !strings.HasPrefix(named, "gctk bead accept ") {
					t.Fatalf("the first Accept named no retry: %s", errb)
				}
				args = strings.Fields(strings.TrimPrefix(named, "gctk "))
			}

			t.Setenv("STUB_UPDATE_FAIL_ON", "")
			mark := len(c.calls(0))
			code, out, errb := c.run(args...)
			if code != 0 {
				t.Fatalf("the retry gctk %s exited %d: %s%s; want the acceptance finished", strings.Join(args, " "), code, out, errb)
			}
			if c.meta("tk-anc", "gc.recommendation") != "" || slices.Contains(c.labels("tk-anc"), "hold:mayor") || c.row("tk-anc")["status"] != "closed" {
				t.Errorf("tk-anc = %v; want it closed, its record cleared and its hold lifted", c.row("tk-anc"))
			}
			for _, call := range c.calls(mark) {
				if strings.Contains(call, "close tk-anc") || strings.Contains(call, "tk-b2") && strings.Contains(call, "dep") {
					t.Errorf("the retry made a second close: %s", call)
				}
			}
		})
	}
}

// A close is made only by the writer in the pack's scripts directory, so an
// Accept that cannot reach it refuses before it writes anything.
func TestBeadAcceptOfACloseNeedsTheScriptsDirectory(t *testing.T) {
	c := newCloseCity(t)
	c.record()
	before, _ := os.ReadFile(filepath.Join(c.db, "beads.json"))
	deps, _ := os.ReadFile(filepath.Join(c.db, "deps.txt"))
	t.Setenv("GCTK_SCRIPTS_DIR", "")
	code, _, errb := c.run("bead", "accept", "tk-g1")
	if code != 4 || !strings.Contains(errb, "bead-rehome.sh could not check the close of tk-anc") || !strings.Contains(errb, "GCTK_SCRIPTS_DIR") {
		t.Fatalf("Accept with no scripts directory exited %d: %s; want 4, naming GCTK_SCRIPTS_DIR", code, errb)
	}
	after, _ := os.ReadFile(filepath.Join(c.db, "beads.json"))
	depsAfter, _ := os.ReadFile(filepath.Join(c.db, "deps.txt"))
	if !bytes.Equal(before, after) || !bytes.Equal(deps, depsAfter) {
		t.Errorf("a refused Accept wrote the store:\n%s\n%s", after, depsAfter)
	}
	code, out, errb := c.run("bead", "accept", "tk-g1", "--dry-run")
	if code != 0 || !strings.Contains(out, `"takes":false`) || !strings.Contains(out, "GCTK_SCRIPTS_DIR") {
		t.Errorf("the dry run exited %d: %s%s; want the offer refused, naming GCTK_SCRIPTS_DIR", code, out, errb)
	}
}
