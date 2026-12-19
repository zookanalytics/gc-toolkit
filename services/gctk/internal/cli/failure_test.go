package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// pinFailure makes find and file read and write store, a store kept at a real
// .beads directory of rig-a, whose default sling target is target, until the
// test ends. A nil store is one that cannot be named.
func pinFailure(t *testing.T, store *fake.Store, target string) {
	t.Helper()
	dir := t.TempDir()
	beads := filepath.Join(dir, ".beads")
	if err := os.MkdirAll(beads, 0o755); err != nil {
		t.Fatal(err)
	}
	restoreStore, restoreRigs := failureStore, failureRigs
	failureStore = func() (string, *ledger.Ledger, *ledger.Ledger, error) {
		if store == nil {
			return "", nil, nil, errors.New("gc bd where named no store")
		}
		l := ledger.New(store)
		return beads, l, l, nil
	}
	failureRigs = func() ([]gascity.Rig, error) {
		return []gascity.Rig{{Name: "rig-a", Path: dir, Prefix: "ra", DefaultSlingTarget: target}}, nil
	}
	t.Cleanup(func() { failureStore, failureRigs = restoreStore, restoreRigs })
}

func runFailure(args ...string) (code int, out, errs string) {
	var o, e bytes.Buffer
	code = Run(append([]string{"failure"}, args...), "test", &o, &e)
	return code, o.String(), e.String()
}

// key prints the failure's key from exactly one way of naming it, and refuses
// any other call as usage.
func TestFailureKeyPrintsTheKey(t *testing.T) {
	for want, args := range map[string][]string{
		"TestReconcile\n": {"key", "--test", "--- FAIL: TestReconcile/beads_case (0.01s)"},
		"assets/x.sh\n":   {"key", "--target", "./assets/x.sh:12"},
		"shellcheck\n":    {"key", "--lint", "ShellCheck", "assets/x.sh"},
	} {
		if code, out, errs := runFailure(args...); code != 0 || out != want {
			t.Errorf("%q: exit %d, %q, %q", args, code, out, errs)
		}
	}
	for _, args := range [][]string{
		{"key"}, {"key", "--test", "TestA", "--target", "x"}, {"key", "--target", "x", "y"},
		{"key", "--test", "flaky"}, {"key", "--lint", "shellcheck", "<path>"},
	} {
		if code, out, _ := runFailure(args...); code != 2 || out != "" {
			t.Errorf("%q: exit %d, %q", args, code, out)
		}
	}
}

// find prints the bead that tracks the key, names on stderr the closed tracker
// a chain came through, prints nothing when none tracks it, and exits 1 when
// the store does not read, which is never "none".
func TestFailureFindAnswersFromTheStore(t *testing.T) {
	store := fake.New()
	store.Put(fake.Bead{ID: "ra-folded", Status: "closed", ClosedAt: "2026-12-10T10:00:00Z",
		Metadata: map[string]string{"failure_key": "shellcheck"}, Edges: supersededBy("ra-batch")})
	store.Put(fake.Bead{ID: "ra-batch", Status: "open"})
	pinFailure(t, store, "rig-a/polecat")
	if code, out, errs := runFailure("find", "shellcheck"); code != 0 || out != "ra-batch\n" ||
		!strings.Contains(errs, "its closed tracker ra-folded moved the failure to ra-batch") {
		t.Errorf("a fold: exit %d, %q, %q", code, out, errs)
	}
	if code, out, _ := runFailure("find", "TestReconcile"); code != 0 || out != "" {
		t.Errorf("an untracked key: exit %d, %q", code, out)
	}
	if code, out, _ := runFailure("find", "shellcheck", "--closed-after", "2026-12-01"); code != 0 || out != "ra-folded\n" {
		t.Errorf("the landed-fix check: exit %d, %q", code, out)
	}
	for _, args := range [][]string{{"find", "SC1087 in x"}, {"find", "shellcheck", "--closed-after", "last week"}} {
		if code, out, _ := runFailure(args...); code != 2 || out != "" {
			t.Errorf("%q: exit %d, %q", args, code, out)
		}
	}
	store.FindErr = errors.New("dolt: busy")
	if code, out, errs := runFailure("find", "shellcheck"); code != 1 || out != "" || !strings.Contains(errs, "not proof the tracker is missing") {
		t.Errorf("an unread store: exit %d, %q, %q", code, out, errs)
	}
}

func supersededBy(id string) []gcbd.Edge { return []gcbd.Edge{{Type: "supersedes", ID: id}} }

// file prints the tracker it filed, armed for its rig's default sling target,
// or the bead that tracks the key already. It refuses a call that gives no
// evidence before it names a store, and a rig that names no default sling
// target gets no tracker.
func TestFailureFileFilesTheTrackerArmed(t *testing.T) {
	store := fake.New()
	store.IDPrefix = "ra"
	pinFailure(t, store, "rig-a/polecat")
	code, out, errs := runFailure("file", "TestReconcile", "--summary", "misses the window", "--message", "the log")
	if row, _ := store.Row("ra-1"); code != 0 || out != "ra-1\n" || !strings.Contains(errs, "filed ra-1 armed for rig-a/polecat") ||
		row.Metadata["gc.dispatch_when_ready"] != "rig-a/polecat" || row.Title != "Pre-existing failure: TestReconcile — misses the window" {
		t.Errorf("exit %d, %q, %q, the tracker %+v", code, out, errs, row)
	}
	if code, out, errs := runFailure("file", "TestReconcile", "--message", "again"); code != 0 || out != "ra-1\n" ||
		!strings.Contains(errs, "already tracked as ra-1") {
		t.Errorf("a second filing: exit %d, %q, %q", code, out, errs)
	}

	pinFailure(t, nil, "")
	for _, args := range [][]string{
		{"file", "TestReconcile"}, {"file", "TestReconcile", "--message", " "},
		{"file", "TestReconcile", "--message", "the log", "--summary", "<a few words>"}, {"file", "not a key", "--message", "x"},
	} {
		if code, out, errs := runFailure(args...); code != 2 || out != "" || strings.Contains(errs, "store could not be named") {
			t.Errorf("%q: exit %d, %q, %q", args, code, out, errs)
		}
	}

	store = fake.New()
	pinFailure(t, store, "")
	if code, out, errs := runFailure("file", "TestReconcile", "--message", "the log"); code != 1 || out != "" ||
		!strings.Contains(errs, "rig rig-a names no default_sling_target") || len(store.Creates()) != 0 {
		t.Errorf("a rig with no default sling target: exit %d, %q, %q", code, out, errs)
	}
}
