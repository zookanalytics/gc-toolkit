package failure_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/failure"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// now is the clock a filing in these tests arms its tracker at.
var now = time.Date(2026, 12, 16, 7, 0, 0, 0, time.UTC)

// pool is the default sling target of the rig these tests file in.
const pool = "rig/rig.polecat"

// world is one store and a filer over it, whose .beads directory is a real
// one, where the filing takes the store's filing lock.
type world struct {
	t     *testing.T
	store *fake.Store
	filer *failure.Filer
}

func newWorld(t *testing.T) *world {
	t.Helper()
	dir := filepath.Join(t.TempDir(), ".beads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	w := &world{t: t, store: fake.New()}
	w.store.IDPrefix = "tk"
	l := ledger.New(w.store)
	w.filer = &failure.Filer{Ledger: l, Walk: l, Store: dir, Target: func() (string, error) { return pool, nil },
		Actor: "the-test", Now: func() time.Time { return now }, Wait: 300 * time.Millisecond}
	return w
}

// bead puts a bead of status st titled title, stamped with key when key is
// not empty.
func (w *world) bead(id, st, title, key string, edges ...gcbd.Edge) {
	b := fake.Bead{ID: id, Status: st, IssueType: "bug", Title: title, Edges: edges}
	if key != "" {
		b.Metadata = map[string]string{"failure_key": key}
	}
	w.store.Put(b)
}

// closed puts a closed tracker of key, closed at at.
func (w *world) closed(id, key, at string, edges ...gcbd.Edge) {
	w.store.Put(fake.Bead{ID: id, Status: "closed", IssueType: "bug", ClosedAt: at, Edges: edges,
		Metadata: map[string]string{"failure_key": key}})
}

func (w *world) find(key string) failure.Tracked {
	w.t.Helper()
	l := ledger.New(w.store)
	got, err := failure.Find(l, l, key)
	if err != nil {
		w.t.Fatalf("find %s: %v", key, err)
	}
	return got
}

func (w *world) file(key, summary, message string) failure.Filed {
	w.t.Helper()
	got, err := w.filer.File(key, summary, message)
	if err != nil {
		w.t.Fatalf("file %s: %v", key, err)
	}
	return got
}

func said(f failure.Filed) string { return strings.Join(f.Said, "\n") }

func supersedes(id string) gcbd.Edge { return gcbd.Edge{Type: "supersedes", ID: id} }

func duplicates(id string) gcbd.Edge { return gcbd.Edge{Type: "duplicates", ID: id} }

// The key names the failure, never its wording: a test's function cut at its
// first slash, a failure with no test function by its repo-relative path, and
// a lint finding by its linter alone. A name that derives no key is refused.
func TestTheKeyNamesTheFailure(t *testing.T) {
	top := t.TempDir()
	k := failure.Keys{Top: func() (string, bool) { return top, true }}
	for name, tc := range map[string]struct {
		got  func() (string, error)
		want string
	}{
		"a Go subtest suffix is dropped at the first slash": {func() (string, error) { return k.Test("TestReconcile/beads_case") }, "TestReconcile"},
		"a pasted --- FAIL line yields the same function key": {func() (string, error) {
			return k.Test("--- FAIL: TestReconcile/beads_case (0.01s)")
		}, "TestReconcile"},
		"a pytest function is its own key":                      {func() (string, error) { return k.Test("test_widget_rebase") }, "test_widget_rebase"},
		"a target is spelled repo-relative":                     {func() (string, error) { return k.Target("./assets//scripts/pr-facts.test.sh/") }, "assets/scripts/pr-facts.test.sh"},
		"a trailing :line:col is dropped from a target":         {func() (string, error) { return k.Target("internal/api/genclient:12:5") }, "internal/api/genclient"},
		"an absolute path inside the checkout is made relative": {func() (string, error) { return k.Target(top + "/sub/x.sh") }, "sub/x.sh"},
		"a lint key is the linter alone, lower-cased":           {func() (string, error) { return k.Lint("ShellCheck", "assets/x.sh") }, "shellcheck"},
		"--lint with no path keys the linter":                   {func() (string, error) { return k.Lint("shellcheck") }, "shellcheck"},
		"a two-word linter is joined into one word":             {func() (string, error) { return k.Lint("go  vet") }, "go-vet"},
		"a learned-rule finding keys on the rule":               {func() (string, error) { return k.Lint("doc-filing") }, "doc-filing"},
	} {
		got, err := tc.got()
		if err != nil || got != tc.want {
			t.Errorf("%s: got %q, %v; want %q", name, got, err, tc.want)
		}
	}
	for name, refused := range map[string]func() (string, error){
		"a suite path is refused as a test function": func() (string, error) { return k.Test("assets/scripts/x.test.sh") },
		"a word that is no test function is refused": func() (string, error) { return k.Test("flaky") },
		"a placeholder is refused as a lint path":    func() (string, error) { return k.Lint("shellcheck", "<path>") },
		"an unsubstituted placeholder is never a target": func() (string, error) {
			return k.Target("<the failing package>")
		},
		"an absolute path outside the checkout is refused":  func() (string, error) { return k.Target("/elsewhere/x.sh") },
		"a path that climbs out of the checkout is refused": func() (string, error) { return k.Target("a/../../x.sh") },
		"an absolute path with no checkout is refused": func() (string, error) {
			return failure.Keys{}.Target(top + "/sub/x.sh")
		},
	} {
		if got, err := refused(); err == nil {
			t.Errorf("%s: got %q", name, got)
		}
	}
	for key, valid := range map[string]bool{
		"TestReconcile": true, "assets/scripts/x.test.sh": true, "shellcheck": true,
		"SC1087 in gc-helm.sh": false, "SC1087,SC2016": true, "/abs/x.sh": false, "": false, "a\x01b": false,
		"./x.sh": false, "a/": false,
	} {
		if got := k.Valid(key); got != valid {
			t.Errorf("Valid(%q) = %v, want %v", key, got, valid)
		}
	}
}

// A tracker is found by its stamp alone, never by a title: a retitled tracker
// is still found, and a bug whose title holds or mentions the key, or a bead
// stamped with another key, is not the key's tracker.
func TestALookupReadsTheStampAlone(t *testing.T) {
	w := newWorld(t)
	w.bead("tk-fix", "in_progress", "Fix the async window in the reconciler", "TestReconcile")
	w.bead("tk-titled", "open", "Pre-existing failure: TestReconcile", "")
	w.bead("tk-longer", "open", "Pre-existing failure: TestReconcileSessionBeads", "TestReconcileSessionBeads")
	w.bead("tk-mention", "open", "Fix TestFoo flake", "")
	w.bead("tk-other", "open", "Pre-existing failure: TestFoo, and TestBar", "TestBar")
	if got := w.find("TestReconcile"); got.By != "tk-fix" || got.Via != "" {
		t.Errorf("a retitled tracker: %+v", got)
	}
	for _, key := range []string{"TestFoo", "TestReconcileSession", "assets"} {
		if got := w.find(key); got.By != "" {
			t.Errorf("%s: a bead whose title merely holds the key was taken for its tracker: %+v", key, got)
		}
	}
	if got := w.find("TestBar"); got.By != "tk-other" {
		t.Errorf("a bead is its own key's tracker: %+v", got)
	}
	for _, q := range w.store.Finds() {
		if q.TitleContains != "" {
			t.Errorf("the lookup listed by title: %+v", q)
		}
	}
}

// A tracker in any status a bead still carrying its work holds is live, and a
// closed one is not.
func TestEveryStatusOfOpenWorkIsLive(t *testing.T) {
	for _, st := range []string{"open", "in_progress", "blocked", "deferred", "hooked", "pinned"} {
		w := newWorld(t)
		w.bead("tk-live", st, "x", "TestReconcile")
		if got := w.find("TestReconcile"); got.By != "tk-live" {
			t.Errorf("a %s tracker: %+v", st, got)
		}
	}
	w := newWorld(t)
	w.closed("tk-done", "TestReconcile", "2026-12-10T10:00:00Z")
	if got := w.find("TestReconcile"); got.By != "" {
		t.Errorf("a closed tracker with no successor is live: %+v", got)
	}
}

// A listing that ignored a filter cannot pass another bead off as the tracker:
// each row is checked again against the stamp and the status it was listed by.
func TestAListingThatDroppedAFilterPassesNoStrangerOff(t *testing.T) {
	w := newWorld(t)
	w.bead("tk-stranger", "open", "Pre-existing failure: TestReconcile", "TestOther")
	w.closed("tk-closed", "TestReconcile", "2026-12-10T10:00:00Z")
	l := ledger.New(&loose{Store: w.store})
	got, err := failure.Find(l, l, "TestReconcile")
	if err != nil || got.By != "" {
		t.Errorf("a listing that dropped its filters answered %+v, %v", got, err)
	}
}

// loose is a store whose listing drops the stamp and status filters, and
// lists every bead.
type loose struct{ *fake.Store }

func (s *loose) Find(q gcbd.Query) ([]gcbd.Bead, error) {
	if q.Key == "" {
		return s.Store.Find(q)
	}
	return s.Store.Find(gcbd.Query{Every: true, Closed: true})
}

// A lookup that does not read is never "none".
func TestAnUnreadLookupIsNoAnswer(t *testing.T) {
	w := newWorld(t)
	w.store.FindErr = errors.New("dolt: busy")
	l := ledger.New(w.store)
	if _, err := failure.Find(l, l, "TestReconcile"); err == nil {
		t.Error("a lookup that did not read answered")
	}
	if _, err := failure.ClosedSince(l, "TestReconcile", now); err == nil {
		t.Error("a landed-fix check that did not read answered")
	}
}

// When no live tracker holds the key, the most recently closed one decides:
// a tracker folded into a live batch answers with the batch and names the
// closed tracker it came through, one that closed with no successor tracks
// nothing, and a newer close outranks an older one either way. A live tracker
// answers before any closed one's successor, and a not-needed ruling ends the
// chain.
func TestTheMostRecentlyClosedTrackerDecides(t *testing.T) {
	for name, tc := range map[string]struct {
		put      func(w *world)
		by, via  string
		warnings bool
	}{
		"a tracker folded into a live batch": {put: func(w *world) {
			w.closed("tk-folded", "shellcheck", "2026-12-10T10:00:00Z", supersedes("tk-batch"))
			w.bead("tk-batch", "in_progress", "Clear the shellcheck findings", "")
		}, by: "tk-batch", via: "tk-folded"},
		"a duplicate of a live tracker": {put: func(w *world) {
			w.closed("tk-dup", "shellcheck", "2026-12-10T10:00:00Z", duplicates("tk-canon"))
			w.bead("tk-canon", "blocked", "x", "")
		}, by: "tk-canon", via: "tk-dup"},
		"a tracker whose fix landed": {put: func(w *world) {
			w.closed("tk-fixed", "shellcheck", "2026-12-10T10:00:00Z")
		}},
		"an older fold does not outrank a newer fix": {put: func(w *world) {
			w.closed("tk-folded", "shellcheck", "2026-12-09T10:00:00Z", supersedes("tk-batch"))
			w.bead("tk-batch", "open", "x", "")
			w.closed("tk-fixed", "shellcheck", "2026-12-10T10:00:00Z")
		}},
		"a newer fold outranks an older fix": {put: func(w *world) {
			w.closed("tk-fixed", "shellcheck", "2026-12-09T10:00:00Z")
			w.closed("tk-folded", "shellcheck", "2026-12-10T10:00:00Z", supersedes("tk-batch"))
			w.bead("tk-batch", "open", "x", "")
		}, by: "tk-batch", via: "tk-folded"},
		"a live tracker answers before a closed one's successor": {put: func(w *world) {
			w.closed("tk-folded", "shellcheck", "2026-12-10T10:00:00Z", supersedes("tk-batch"))
			w.bead("tk-batch", "open", "x", "")
			w.bead("tk-live", "open", "x", "shellcheck")
		}, by: "tk-live"},
		"a not-needed ruling ends the chain": {put: func(w *world) {
			w.store.Put(fake.Bead{ID: "tk-ruled", Status: "closed", ClosedAt: "2026-12-10T10:00:00Z",
				CloseReason: "not needed, per tk-visit (the check was retired)", Edges: []gcbd.Edge{supersedes("tk-visit")},
				Metadata: map[string]string{"failure_key": "shellcheck"}})
			w.bead("tk-visit", "open", "x", "")
		}},
		"an edge onto a bead the store does not hold": {put: func(w *world) {
			w.closed("tk-folded", "shellcheck", "2026-12-10T10:00:00Z", supersedes("tk-gone"))
		}, warnings: true},
		"another key's closed tracker is not followed": {put: func(w *world) {
			w.closed("tk-folded", "golangci-lint", "2026-12-10T10:00:00Z", supersedes("tk-batch"))
			w.bead("tk-batch", "open", "x", "")
		}},
	} {
		w := newWorld(t)
		tc.put(w)
		got := w.find("shellcheck")
		if got.By != tc.by || got.Via != tc.via || (got.Warning != "") != tc.warnings {
			t.Errorf("%s: %+v, want by %q via %q", name, got, tc.by, tc.via)
		}
	}
}

// The landed-fix check reads the trackers of the key closed after the date it
// is given, by their stamp, and follows no chain.
func TestTheLandedFixCheckReadsTheClosedTrackers(t *testing.T) {
	w := newWorld(t)
	w.closed("tk-folded", "TestReconcile", "2026-12-12T10:00:00Z", supersedes("tk-batch"))
	w.bead("tk-batch", "open", "x", "")
	w.store.Put(fake.Bead{ID: "tk-titled", Status: "closed", Title: "Pre-existing failure: TestFoo", ClosedAt: "2026-12-12T10:00:00Z"})
	l := ledger.New(w.store)
	for key, tc := range map[string]struct {
		since time.Time
		want  string
	}{
		"TestReconcile": {time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC), "tk-folded"},
		"TestFoo":       {time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC), ""},
	} {
		if got, err := failure.ClosedSince(l, key, tc.since); err != nil || got != tc.want {
			t.Errorf("%s: %q, %v; want %q", key, got, err, tc.want)
		}
	}
	if got, _ := failure.ClosedSince(l, "TestReconcile", time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)); got != "" {
		t.Errorf("a tracker closed before the cutoff is a recent fix: %q", got)
	}
}

// A filing files one P1 bug titled with the key, with the evidence as its body,
// and the key and the arm in the create itself: the stamp, and the rig's
// default sling target with who armed it, when and why, and no formula, so each
// start pours the target's default. It makes no other write and slings
// nothing, since the filer reaches no runtime.
func TestAFilingFilesOneArmedTracker(t *testing.T) {
	w := newWorld(t)
	evidence := "SC1087 at line 120: `$x[1]` reads as $x then [1]"
	got := w.file("shellcheck", "", evidence)
	if got.ID != "tk-1" || !got.New || got.Via != "" ||
		said(got) != "filed tk-1 armed for "+pool+", so the deferred-dispatch order sends it to be fixed" {
		t.Errorf("the filing = %+v", got)
	}
	row, _ := w.store.Row("tk-1")
	if row.Title != "Pre-existing failure: shellcheck" || row.IssueType != "bug" || row.Priority != 1 || row.Status != "open" {
		t.Errorf("the tracker = %+v", row)
	}
	if !strings.HasPrefix(row.Description, evidence+"\n\n## Tracking\n\n") ||
		!strings.Contains(row.Description, "`failure_key` metadata, `shellcheck`") {
		t.Errorf("the body = %q", row.Description)
	}
	want := map[string]string{
		"failure_key":                     "shellcheck",
		"gc.dispatch_when_ready":          pool,
		"gc.dispatch_when_ready_armed_by": "the-test",
		"gc.dispatch_when_ready_armed_at": "2026-12-16T07:00:00.000000000Z",
		"gc.dispatch_when_ready_reason":   "the tracker of a failure already red on a base branch, which goes to be fixed when it is filed",
	}
	if len(row.Metadata) != len(want) {
		t.Errorf("the tracker carries %v, want %v", row.Metadata, want)
	}
	for k, v := range want {
		if row.Metadata[k] != v {
			t.Errorf("%s = %q, want %q", k, row.Metadata[k], v)
		}
	}
	if n := len(w.store.Creates()); n != 1 {
		t.Errorf("%d creates", n)
	}
	if writes := w.store.Writes(); len(writes) != 0 {
		t.Errorf("the filing wrote after its create: %+v", writes)
	}
}

// A filing whose key a bead already tracks files and arms nothing and answers
// with that bead: the live tracker, which may be a twin another gate filed
// since its caller looked, or the live bead a fold moved a closed tracker's
// failure to. It never asks for a target it does not need. An unstamped bug
// titled with the key does not stop a filing, and nor does a tracker whose fix
// landed, since a red that outlives a fix is new.
func TestAFilingFindsBeforeItFiles(t *testing.T) {
	w := newWorld(t)
	first := w.file("TestReconcile", "", "evidence")
	w.filer.Target = func() (string, error) { t.Error("a filing that found the tracker asked for a target"); return "", nil }
	again := w.file("TestReconcile", "", "more evidence")
	if again.ID != first.ID || again.New || !strings.Contains(said(again), "'TestReconcile' is already tracked as tk-1; filed nothing") {
		t.Errorf("a second filing = %+v", again)
	}
	w.closed("tk-folded", "shellcheck", "2026-12-10T10:00:00Z", supersedes("tk-batch"))
	w.bead("tk-batch", "open", "x", "")
	folded := w.file("shellcheck", "", "evidence")
	if folded.ID != "tk-batch" || folded.Via != "tk-folded" ||
		!strings.Contains(said(folded), "tracked by tk-batch, the live bead its closed tracker tk-folded moved the failure to") {
		t.Errorf("a fold = %+v", folded)
	}
	if n := len(w.store.Creates()); n != 1 {
		t.Errorf("%d creates, want 1", n)
	}

	w = newWorld(t)
	w.bead("tk-titled", "open", "Pre-existing failure: TestReconcile", "")
	w.closed("tk-fixed", "TestReconcile", "2026-12-10T10:00:00Z")
	if got := w.file("TestReconcile", "", "evidence"); !got.New || got.ID == "tk-titled" {
		t.Errorf("a filing beside an unstamped bug and a landed fix = %+v", got)
	}
}

// A summary joins the title after the key on one line, and a long one is cut
// at a word, after the whole key, so the title fits its bound.
func TestTheTitleCarriesTheKeyWhole(t *testing.T) {
	w := newWorld(t)
	row := func(f failure.Filed) fake.Bead { r, _ := w.store.Row(f.ID); return r }
	if got := row(w.file("TestReconcile", " misses the\nasync   window ", "evidence")).Title; got != "Pre-existing failure: TestReconcile — misses the async window" {
		t.Errorf("the title = %q", got)
	}
	long := strings.Repeat("word ", 80)
	got := row(w.file("TestLong", long, "evidence")).Title
	if !strings.HasPrefix(got, "Pre-existing failure: TestLong — word") || !strings.HasSuffix(got, "word…") ||
		len([]rune(got)) > failure.TitleMax {
		t.Errorf("a long summary's title = %q (%d characters)", got, len([]rune(got)))
	}
}

// A filing refuses what its caller passed before it reads anything: a key the
// key verb did not derive, no evidence, or a summary still carrying its
// placeholder.
func TestAFilingRefusesWhatItsCallerPassed(t *testing.T) {
	w := newWorld(t)
	w.store.FindErr = errors.New("nothing may be read")
	for name, args := range map[string][3]string{
		"a hand-typed key":        {"SC1087 in gc-helm.sh", "", "evidence"},
		"no evidence":             {"TestReconcile", "", "  \n "},
		"a summary's placeholder": {"TestReconcile", "<short description>", "evidence"},
	} {
		if _, err := w.filer.File(args[0], args[1], args[2]); !errors.Is(err, failure.ErrUsage) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if len(w.store.Finds()) != 0 || len(w.store.Creates()) != 0 {
		t.Errorf("a refused filing read %+v and filed %+v", w.store.Finds(), w.store.Creates())
	}
}

// Two filers that meet one red at once file one tracker: the lookup and the
// create run under the store's filing lock, so the second waits for the
// first, then finds its tracker.
func TestTwoFilersFileOneTracker(t *testing.T) {
	w := newWorld(t)
	w.filer.Wait = 10 * time.Second
	second := *w.filer
	var held failure.Filed
	done := make(chan struct{})
	w.store.OnFind = func(gcbd.Query) {
		w.store.OnFind = nil
		go func() {
			defer close(done)
			var err error
			if held, err = second.File("TestReconcile", "", "evidence"); err != nil {
				t.Errorf("the second filer: %v", err)
			}
		}()
		select {
		case <-done:
			t.Error("the second filer did not wait for the first one's lock")
		case <-time.After(300 * time.Millisecond):
		}
	}
	first := w.file("TestReconcile", "", "evidence")
	<-done
	if n := len(w.store.Creates()); n != 1 || held.ID != first.ID || held.New {
		t.Errorf("%d creates; the first filed %+v and the second %+v", n, first, held)
	}
}

// A filing whose lock cannot be taken, whose lookup does not read, or whose
// create files nothing files nothing and fails. A create that answers no id
// but filed the tracker is answered by the tracker its stamp finds, armed. A
// rig that names no default sling target gets no tracker, since nothing could
// send it.
func TestAFilingThatCannotFinishFilesNothing(t *testing.T) {
	w := newWorld(t)
	w.filer.Store = filepath.Join(t.TempDir(), "no-such-store")
	if _, err := w.filer.File("TestReconcile", "", "evidence"); err == nil || !strings.Contains(err.Error(), "could not take the store's filing lock") {
		t.Errorf("a store with no directory: %v", err)
	}

	w = newWorld(t)
	other := *w.filer
	other.Wait = 10 * time.Second
	w.store.OnFind = func(gcbd.Query) {
		w.store.OnFind = nil
		if _, err := w.filer.File("TestOther", "", "evidence"); err == nil || !strings.Contains(err.Error(), "another filer held") {
			t.Errorf("a lock held past the wait: %v", err)
		}
	}
	if _, err := other.File("TestReconcile", "", "evidence"); err != nil {
		t.Fatal(err)
	}

	w = newWorld(t)
	w.store.FindErr = errors.New("dolt: busy")
	if _, err := w.filer.File("TestReconcile", "", "evidence"); err == nil || !strings.Contains(err.Error(), "not proof the tracker is missing") {
		t.Errorf("an unread lookup: %v", err)
	}

	w = newWorld(t)
	w.store.CreateErr = errors.New("bd create: refused")
	if _, err := w.filer.File("TestReconcile", "", "evidence"); err == nil || !strings.Contains(err.Error(), "the create filed nothing") {
		t.Errorf("a refused create: %v", err)
	}

	w = newWorld(t)
	l := ledger.New(&noID{Store: w.store})
	w.filer.Ledger, w.filer.Walk = l, l
	got := w.file("TestReconcile", "", "evidence")
	if row, _ := w.store.Row(got.ID); got.ID != "tk-1" || !got.New || !strings.Contains(said(got), "answered with no id") ||
		row.Metadata["gc.dispatch_when_ready"] != pool {
		t.Errorf("a create that answered no id = %+v, its tracker %+v", got, row)
	}

	w = newWorld(t)
	w.filer.Target = func() (string, error) { return "", nil }
	if _, err := w.filer.File("TestReconcile", "", "evidence"); err == nil || !strings.Contains(err.Error(), "names no default sling target") {
		t.Errorf("a rig with no default sling target: %v", err)
	}
	if n := len(w.store.Creates()); n != 0 {
		t.Errorf("a rig with no target got %d trackers", n)
	}
}

// noID is a store whose create files the bead and answers with no id, as bd's
// can.
type noID struct{ *fake.Store }

func (s *noID) Create(title string, args ...string) (string, error) {
	if _, err := s.Store.Create(title, args...); err != nil {
		return "", err
	}
	return "", errors.New("bd's create exited 0 and its reply named no bead, so whether it filed one is unknown")
}
