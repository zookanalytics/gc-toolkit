package cli

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	gcfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr"
)

// The record's two commands run through the store stub the bead holds tests
// use, which answers `bd where`, `bd list` and `config show`, and has no answer
// for an update, so a command that writes where it must not fails here. The
// domain's rules are pr's own tests, on the fakes.

const validated = "1111111111111111111111111111111111111111"

// ghSearchStub answers the net's search for the city's labels with a page that
// holds no PR, and refuses every other call, so no command these tests run
// reaches GitHub.
const ghSearchStub = `#!/bin/sh
case "$*" in
  *"search(type:ISSUE"*) echo '{"data":{"search":{"pageInfo":{"hasNextPage":false,"endCursor":null},"nodes":[]}}}' ;;
  *) echo "gh stub: no answer for: $*" >&2; exit 1 ;;
esac
`

// rigStore stands, in landingCmd's args, for the rig's own store: the .beads
// directory under the rig's clone, which an order names as $GC_RIG_ROOT/.beads.
const rigStore = "<the rig's store>"

// landingCmd runs gctk with args over store, in a clone whose origin is origin,
// or a clone with no origin when origin is empty, with gh's only answer the
// search ghSearchStub gives. The clone is the rig gc-toolkit's, as GC_RIG and
// GC_RIG_ROOT name it in a rig's session, and its store stands for rigStore.
func landingCmd(t *testing.T, store, origin string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	bin := t.TempDir()
	for name, stub := range map[string]string{"gc": storeStub, "gh": ghSearchStub} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(stub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("STUB_STORE", store)
	rig := t.TempDir()
	setup := [][]string{{"init", "-q"}}
	if origin != "" {
		setup = append(setup, []string{"remote", "add", "origin", origin})
	}
	for _, a := range setup {
		if out, err := exec.Command("git", append([]string{"-C", rig}, a...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", a, err, out)
		}
	}
	t.Setenv("GC_RIG", "gc-toolkit")
	t.Setenv("GC_RIG_ROOT", rig)
	db := filepath.Join(rig, ".beads")
	if err := os.MkdirAll(db, 0o755); err != nil {
		t.Fatal(err)
	}
	args = slices.Clone(args)
	for i, a := range args {
		if a == rigStore {
			args[i] = db
		}
	}
	var out, errbuf bytes.Buffer
	code = Run(args, "", &out, &errbuf)
	return out.String(), errbuf.String(), code
}

func TestPRReconcileWithNoPendingRecordSaysSo(t *testing.T) {
	out, errs, code := landingCmd(t, `[{"id":"st-1","status":"open"}]`, "git@github.com:acme/widgets.git",
		"pr", "reconcile", "--refinery", "rig/refinery", "--db", rigStore)
	if code != 0 || strings.TrimSpace(out) != "No pending pull-request merges." {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, errs)
	}
}

// A run decides only the records whose PR moved, whose bead changed or whose
// hour is up, so it takes no count of records and no budget: its bounds are its
// own.
func TestPRReconcileUsage(t *testing.T) {
	for _, args := range [][]string{
		{"pr", "reconcile"},
		{"pr", "reconcile", "--refinery", "rig/refinery", "--count", "5"},
		{"pr", "reconcile", "--refinery", "rig/refinery", "--budget", "4m"},
		{"pr", "reconcile", "--refinery", "rig/refinery", "extra"},
	} {
		if _, _, code := landingCmd(t, `[]`, "git@github.com:acme/widgets.git", args...); code != 1 {
			t.Errorf("%v exited %d, want the usage exit 1", args, code)
		}
	}
}

func TestPRRecordUsage(t *testing.T) {
	pr := "https://github.com/acme/widgets/pull/7"
	for _, args := range [][]string{
		{"pr", "record", "st-1", "--pr", "https://github.com/acme/widgets/issues/7", "--head", validated, "--target", "main", "--refinery", "r"},
		{"pr", "record", "st-1", "--pr", pr, "--head", "1111111", "--target", "main", "--refinery", "r"},
		{"pr", "record", "st-1", "--pr", pr, "--head", validated, "--target", "main"},
		{"pr", "record", "st-1", "--pr", pr, "--head", validated, "--target", "bad..name", "--refinery", "r"},
		{"pr", "record", "--pr", pr, "--head", validated, "--target", "main", "--refinery", "r"},
	} {
		if _, _, code := landingCmd(t, `[]`, "git@github.com:acme/widgets.git", args...); code != 1 {
			t.Errorf("%v exited %d, want the usage exit 1", args, code)
		}
	}
}

// A bead that is closed, or that the refinery does not hold, gets no write: the
// stub answers no update, so a write would exit 2.
func TestPRRecordWritesNothingOnABeadThatIsNotTheRefinerys(t *testing.T) {
	for name, store := range map[string]string{
		"closed":           `[{"id":"st-1","status":"closed","assignee":"rig/refinery"}]`,
		"another assignee": `[{"id":"st-1","status":"open","assignee":"someone"}]`,
	} {
		t.Run(name, func(t *testing.T) {
			_, errs, code := landingCmd(t, store, "https://github.com/acme/widgets.git",
				"pr", "record", "st-1", "--pr", "https://github.com/acme/widgets/pull/7", "--head", validated,
				"--target", "main", "--refinery", "rig/refinery", "--db", rigStore)
			if code != 3 || !strings.Contains(errs, "nothing written") {
				t.Fatalf("exit %d, stderr %q, want the refusal exit 3", code, errs)
			}
		})
	}
}

func TestPRRecordRefusesAPROutsideTheRigsOrigin(t *testing.T) {
	_, errs, code := landingCmd(t, `[{"id":"st-1","status":"open","assignee":"rig/refinery"}]`,
		"git@github.com:acme/other.git",
		"pr", "record", "st-1", "--pr", "https://github.com/acme/widgets/pull/7", "--head", validated,
		"--target", "main", "--refinery", "rig/refinery", "--db", rigStore)
	if code != 1 || !strings.Contains(errs, "is not the rig's origin") {
		t.Fatalf("exit %d, stderr %q, want exit 1 naming the origin", code, errs)
	}
}

// An origin that does not read is a read that did not answer, exit 2, never
// the refusal of a PR outside the rig's repository.
func TestPRRecordWhoseOriginDoesNotReadWritesNothingAndExits2(t *testing.T) {
	_, errs, code := landingCmd(t, `[{"id":"st-1","status":"open","assignee":"rig/refinery"}]`, "",
		"pr", "record", "st-1", "--pr", "https://github.com/acme/widgets/pull/7", "--head", validated,
		"--target", "main", "--refinery", "rig/refinery", "--db", rigStore)
	if code != 2 || !strings.Contains(errs, "origin did not read") {
		t.Fatalf("exit %d, stderr %q, want exit 2 naming the origin's read", code, errs)
	}
}

// A run of the landing order loads the definition of feedback in the clone it
// reads, $GC_RIG_ROOT, so it reads that rig's declaration, whatever directory
// gctk runs in: the test runs in this checkout, which does not declare the
// prefix.
func TestLandingLoadsTheDefinitionInItsClone(t *testing.T) {
	packScripts(t)
	t.Setenv("GC_RIG_ROOT", declaringRig(t, declared))
	l, err := landing(filepath.Join(t.TempDir(), ".beads"), "rig/refinery")
	if err != nil {
		t.Fatal(err)
	}
	f, err := l.Feedback()
	if err != nil {
		t.Fatal(err)
	}
	if !readsDeclared(t, f) {
		t.Fatal("the definition did not read the declaration of the clone at $GC_RIG_ROOT")
	}
}

// stopsWithItsAct fails unless call, given a context that ends in a moment,
// returns an error saying it was stopped well before the stub it runs, which
// sleeps, would have ended.
func stopsWithItsAct(t *testing.T, call func(context.Context) error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := call(ctx)
	if took := time.Since(start); took > 5*time.Second {
		t.Fatalf("a stopped call took %s", took.Round(time.Millisecond))
	}
	if err == nil || !strings.Contains(err.Error(), "was stopped") {
		t.Fatalf("a stopped call answered %v", err)
	}
}

// The landing order files its human gates through the runtime adapter: the
// pack's human-gate.sh, from GCTK_SCRIPTS_DIR, gets the bead, the key and the
// whole message, and a gate the script does not file is an error carrying the
// script's own words. A filing is stopped with the act that makes it.
func TestLandingFilesItsGatesThroughTheRuntime(t *testing.T) {
	scripts := t.TempDir()
	log := filepath.Join(scripts, "calls")
	stub := "#!/bin/sh\n[ -z \"${STUB_SLEEP:-}\" ] || exec sleep \"$STUB_SLEEP\"\nfor a in \"$@\"; do printf '%s\\n' \"$a\"; done >> '" + log + "'\n" +
		"[ \"${STUB_EXIT:-0}\" = 0 ] || echo 'human-gate.sh: the store refused it' >&2\nexit \"${STUB_EXIT:-0}\"\n"
	if err := os.WriteFile(filepath.Join(scripts, "human-gate.sh"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GCTK_SCRIPTS_DIR", scripts)
	l, err := landing(filepath.Join(t.TempDir(), ".beads"), "rig/refinery")
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Gates.File(context.Background(), "tk-1", "pull_request_closed_unmerged", "Pull request closed.\nMore."); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(log); string(raw) != "--subject\ntk-1\n--key\npull_request_closed_unmerged\n--message\nPull request closed.\nMore.\n" {
		t.Fatalf("human-gate.sh got %q", raw)
	}
	t.Setenv("STUB_EXIT", "1")
	if err := l.Gates.File(context.Background(), "tk-1", "k", "m"); err == nil || !strings.Contains(err.Error(), "the store refused it") {
		t.Fatalf("a gate the script refused read as %v", err)
	}
	t.Setenv("STUB_SLEEP", "30")
	stopsWithItsAct(t, func(ctx context.Context) error { return l.Gates.File(ctx, "tk-1", "k", "m") })
}

// The refinery's wake and its nudge are each stopped with the act that makes
// them: gc on PATH here sleeps.
func TestTheRefinerysWakeIsStoppedWithItsAct(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "gc"), []byte("#!/bin/sh\nexec sleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	stopsWithItsAct(t, func(ctx context.Context) error {
		return wakes{rt: gascity.New()}.Wake(ctx, "rig/gc-toolkit.refinery", "m")
	})
}

// The refinery's wake is gc session wake, then gc session nudge, through the
// runtime. The nudge goes whether or not the wake landed, since a session that
// is up gets its turn from the nudge alone, and the error names each call that
// did not exit 0.
func TestTheRefinerysWakeWakesThenNudgesThroughTheRuntime(t *testing.T) {
	l, err := landing(filepath.Join(t.TempDir(), ".beads"), "rig/gc-toolkit.refinery")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := l.Wake.(wakes); !ok {
		t.Fatalf("the landing order wakes through %T, not the runtime", l.Wake)
	}
	rt := &gcfake.Runtime{}
	w := wakes{rt: rt}
	if err := w.Wake(context.Background(), "rig/gc-toolkit.refinery", "PR head changed on tk-1. Check the merge queue and begin processing."); err != nil {
		t.Fatal(err)
	}
	if got := rt.Wakes(); !slices.Equal(got, []string{"rig/gc-toolkit.refinery"}) {
		t.Fatalf("woke %q", got)
	}
	want := gcfake.Nudge{Session: "rig/gc-toolkit.refinery", Message: "PR head changed on tk-1. Check the merge queue and begin processing."}
	if got := rt.Nudges(); !slices.Equal(got, []gcfake.Nudge{want}) {
		t.Fatalf("nudged %+v", got)
	}

	rt = &gcfake.Runtime{OnWake: func(string) gascity.Result {
		return gascity.Result{Code: 1, Output: "gc session wake: session not found"}
	}}
	err = wakes{rt: rt}.Wake(context.Background(), "rig/gc-toolkit.refinery", "m")
	if err == nil || !strings.Contains(err.Error(), "gc session wake rig/gc-toolkit.refinery: exit 1: gc session wake: session not found") ||
		strings.Contains(err.Error(), "nudge") || len(rt.Nudges()) != 1 {
		t.Fatalf("a wake that did not land answered %v, with nudges %+v", err, rt.Nudges())
	}
	rt = &gcfake.Runtime{OnNudge: func(gcfake.Nudge) gascity.Result {
		return gascity.Result{Code: 1, Output: "gc session nudge: no such session"}
	}}
	if err := (wakes{rt: rt}).Wake(context.Background(), "rig/gc-toolkit.refinery", "m"); err == nil || !strings.Contains(err.Error(), "gc session nudge rig/gc-toolkit.refinery") {
		t.Fatalf("a nudge that did not land answered %v", err)
	}
}

// The landing order pours a review run through the runtime adapter's cook,
// attached to the bead that owns the PR, with its vars, and answers with the
// root the cook named. A cook that did not exit 0, or that named no root, is an
// error that says why.
func TestAReviewRunIsPouredAttachedToItsBeadThroughTheRuntime(t *testing.T) {
	l, err := landing(filepath.Join(t.TempDir(), ".beads"), "rig/gc-toolkit.refinery")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := l.Runs.(runs); !ok {
		t.Fatalf("the landing order pours through %T, not the runtime", l.Runs)
	}
	rt := &gcfake.Runtime{}
	vars := map[string]string{"pr_bead": "tk-1", "head": validated, "target": "main"}
	root, err := runs{rt: rt}.Pour("mol-pr-review", "tk-1", vars)
	if err != nil || root != "cooked-1" {
		t.Fatalf("the pour answered %q, %v", root, err)
	}
	if got := rt.Cooks(); len(got) != 1 || got[0].Formula != "mol-pr-review" || got[0].Bead != "tk-1" || !maps.Equal(got[0].Vars, vars) {
		t.Fatalf("cooked %+v, want mol-pr-review attached to tk-1 with its vars", got)
	}

	rt = &gcfake.Runtime{OnCook: func(gascity.Cook) gascity.CookResult {
		return gascity.CookResult{Result: gascity.Result{Code: 1, Output: "gc formula cook: attach bead tk-1: not found"}}
	}}
	if _, err := (runs{rt: rt}).Pour("mol-pr-review", "tk-1", vars); err == nil ||
		!strings.Contains(err.Error(), "gc formula cook mol-pr-review --attach tk-1: exit 1") {
		t.Fatalf("a cook that did not exit 0 answered %v", err)
	}
	rt = &gcfake.Runtime{OnCook: func(gascity.Cook) gascity.CookResult {
		return gascity.CookResult{Result: gascity.Result{Output: "Root: tk-other"}}
	}}
	if _, err := (runs{rt: rt}).Pour("mol-pr-review", "tk-1", vars); err == nil || !strings.Contains(err.Error(), "named no root") {
		t.Fatalf("a cook that named no root answered %v", err)
	}
}

// The landing order settles a review run's priority through the pack's
// priority writer: queue-priority.sh settle on the run's root, in the store the
// order acts on, which it names as the script takes it, by the rig's name. A
// settle that did not exit 0 is an error that says why.
func TestAReviewRunsPriorityIsSettledThroughThePriorityWriter(t *testing.T) {
	root := t.TempDir()
	db := filepath.Join(root, ".beads")
	t.Setenv("GC_RIG", "gc-toolkit")
	t.Setenv("GC_RIG_ROOT", root)
	l, err := landing(db, "rig/gc-toolkit.refinery")
	if err != nil {
		t.Fatal(err)
	}
	r, ok := l.Runs.(runs)
	if !ok || r.store == nil {
		t.Fatalf("the landing order settles through %+v, not the runtime in the store at %s", l.Runs, db)
	}
	rt := &gcfake.Runtime{}
	if err := (runs{rt: rt, store: r.store}).Rank(context.Background(), "tk-root"); err != nil {
		t.Fatalf("the settle answered %v", err)
	}
	want := []gcfake.Call{{Name: "queue-priority.sh", Args: []string{"settle", "tk-root", "--rig", "gc-toolkit"}}}
	if got := rt.Scripts(); !slices.EqualFunc(got, want, func(a, b gcfake.Call) bool {
		return a.Name == b.Name && slices.Equal(a.Args, b.Args)
	}) {
		t.Fatalf("ran %+v, want %+v", got, want)
	}
	rt = &gcfake.Runtime{OnScript: func(gcfake.Call) gascity.Result {
		return gascity.Result{Code: 1, Output: "queue-priority.sh: settle: could not take the priority lock"}
	}}
	if err := (runs{rt: rt, store: r.store}).Rank(context.Background(), "tk-root"); err == nil ||
		!strings.Contains(err.Error(), "queue-priority.sh settle tk-root: exit 1") {
		t.Fatalf("a settle that did not exit 0 answered %v", err)
	}
}

// The landing order closes a bead whose PR a ruling retired through the
// runtime adapter: the pack's bead-rehome.sh, from GCTK_SCRIPTS_DIR, gets the
// bead, the disposition, the note and the run's judgment of the bead, a waiting
// bead's empty assignee among it, and the key of the gate a refusal files, and
// runs as the refinery. Its exits 4 and 5 are a close held for now, its exits
// 3, 6 and 7 a close refused until a person acts, and any other failure is an
// error carrying the script's own words.
func TestLandingClosesADisposedBeadThroughThePacksWriterAsTheRefinery(t *testing.T) {
	scripts := t.TempDir()
	log := filepath.Join(scripts, "calls")
	stub := "#!/bin/sh\n[ -z \"${STUB_SLEEP:-}\" ] || exec sleep \"$STUB_SLEEP\"\n" +
		"printf 'actor=%s\\n' \"$BEADS_ACTOR\" >> '" + log + "'\n" +
		"for a in \"$@\"; do printf '%s\\n' \"$a\"; done >> '" + log + "'\n" +
		"[ \"${STUB_EXIT:-0}\" = 0 ] || echo 'bead-rehome: the close is held by tk-conv' >&2\nexit \"${STUB_EXIT:-0}\"\n"
	if err := os.WriteFile(filepath.Join(scripts, "bead-rehome.sh"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GCTK_SCRIPTS_DIR", scripts)
	l, err := landing(filepath.Join(t.TempDir(), ".beads"), "rig/gc-toolkit.refinery")
	if err != nil {
		t.Fatal(err)
	}
	x := pr.Disposal{Bead: "tk-1", Status: "blocked", Assignee: "", Note: "PR #7 closed", Number: 7,
		Disposition: pr.Disposition{Kind: "not-needed", Successor: "tk-conv", Store: "rig:rig"}}
	if err := l.Dispositions.Close(x); err != nil {
		t.Fatal(err)
	}
	want := "actor=rig/gc-toolkit.refinery\n--origin\ntk-1\n--successor\ntk-conv\n--kind\nnot-needed\n--note\nPR #7 closed\n" +
		"--successor-store\nrig:rig\n--if-status\nblocked\n--if-assignee\n\n--if-ruled\n--except-key\npr-dispose-failed.7\n"
	if raw, _ := os.ReadFile(log); string(raw) != want {
		t.Fatalf("bead-rehome.sh got %q, want %q", raw, want)
	}
	for _, code := range []string{"4", "5"} {
		t.Setenv("STUB_EXIT", code)
		var held *pr.HeldClose
		if err := l.Dispositions.Close(x); !errors.As(err, &held) || !strings.Contains(held.Why, "held by tk-conv") {
			t.Fatalf("exit %s read as %v", code, err)
		}
	}
	for _, code := range []string{"3", "6", "7"} {
		t.Setenv("STUB_EXIT", code)
		var refused *pr.RefusedClose
		if err := l.Dispositions.Close(x); !errors.As(err, &refused) || !strings.Contains(refused.Why, "held by tk-conv") {
			t.Fatalf("exit %s read as %v", code, err)
		}
	}
	t.Setenv("STUB_EXIT", "2")
	var held *pr.HeldClose
	var refused *pr.RefusedClose
	if err := l.Dispositions.Close(x); err == nil || errors.As(err, &held) || errors.As(err, &refused) || !strings.Contains(err.Error(), "exit 2") {
		t.Fatalf("exit 2 read as %v", err)
	}
}

// auditClone is a clone at $GC_RIG_ROOT that carries a rendered seed audit
// beside its pack.toml, with stubs of the pack's render-seed-audit.sh and
// seed-audit-reaudit.sh in GCTK_SCRIPTS_DIR that log their arguments to
// calls.render and calls.reaudit. The writer's stub also writes where it ran,
// and the default branch it reads there as the writer does, to where.reaudit.
// The render stub writes the pages STUB_PAGES names to its --base-stale-out
// file, and each exits STUB_EXIT with its reason last.
func auditClone(t *testing.T) (clone, scripts string) {
	t.Helper()
	clone = t.TempDir()
	if err := os.MkdirAll(filepath.Join(clone, "generated", "seed-audit"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"pack.toml", "generated/seed-audit/INDEX.md"} {
		if err := os.WriteFile(filepath.Join(clone, p), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	scripts = t.TempDir()
	stubs := map[string]string{
		"render-seed-audit.sh": "#!/bin/sh\nfor a in \"$@\"; do printf '%s\\n' \"$a\"; done >> '" + scripts + "/calls.render'\n" +
			"out=''; prev=''\nfor a in \"$@\"; do [ \"$prev\" = --base-stale-out ] && out=\"$a\"; prev=\"$a\"; done\n" +
			"[ \"${STUB_EXIT:-0}\" = 0 ] || { echo 'render-seed-audit: gc is not on PATH' >&2; exit \"$STUB_EXIT\"; }\n" +
			": > \"$out\"\nfor p in $STUB_PAGES; do printf '%s\\n' \"$p\" >> \"$out\"; done\n" +
			"echo 'the merge makes no render stale'\n",
		"seed-audit-reaudit.sh": "#!/bin/sh\nfor a in \"$@\"; do printf '%s\\n' \"$a\"; done >> '" + scripts + "/calls.reaudit'\n" +
			"{ pwd -P; git symbolic-ref -q --short refs/remotes/origin/HEAD; } > '" + scripts + "/where.reaudit' 2>/dev/null\n" +
			"echo \"seed-audit-reaudit: filed main's re-audit re-1\" >&2\n" +
			"[ \"${STUB_EXIT:-0}\" = 0 ] || { echo 'seed-audit-reaudit: the dedup query failed' >&2; exit \"$STUB_EXIT\"; }\n" +
			"echo 're-1 gc-toolkit/gc-toolkit.polecat filed'\n",
	}
	for name, body := range stubs {
		if err := os.WriteFile(filepath.Join(scripts, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GC_RIG_ROOT", clone)
	t.Setenv("GCTK_SCRIPTS_DIR", scripts)
	return clone, scripts
}

// Only a clone that carries a rendered seed audit beside its pack.toml has an
// audit a landing can leave stale.
func TestLandingKeepsASeedAuditOnlyWhereTheCloneCarriesOne(t *testing.T) {
	clone, _ := auditClone(t)
	l, err := landing(filepath.Join(t.TempDir(), ".beads"), "rig/refinery")
	if err != nil {
		t.Fatal(err)
	}
	if l.Audit == nil {
		t.Fatal("a clone carrying generated/seed-audit/INDEX.md has no audit")
	}
	for _, p := range []string{"generated/seed-audit/INDEX.md", "pack.toml"} {
		if err := os.Remove(filepath.Join(clone, p)); err != nil {
			t.Fatal(err)
		}
		if l, err := landing(filepath.Join(t.TempDir(), ".beads"), "rig/refinery"); err != nil || l.Audit != nil {
			t.Fatalf("a clone without %s has an audit (%v)", p, err)
		}
	}
}

// The audit checks a commit by the pack's render-seed-audit.sh, run in the
// clone on the merge of the commit into itself, and reads the stale pages from
// the file the script names them in. A check the script does not complete is an
// error carrying its own words.
func TestTheSeedAuditChecksACommitThroughThePacksRenderer(t *testing.T) {
	clone, scripts := auditClone(t)
	l, err := landing(filepath.Join(t.TempDir(), ".beads"), "rig/refinery")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("STUB_PAGES", "agents/claude.render.md formulas/mol-polecat-base.render.md")
	pages, err := l.Audit.Stale(validated)
	if err != nil || strings.Join(pages, ",") != "agents/claude.render.md,formulas/mol-polecat-base.render.md" {
		t.Fatalf("Stale = %v, %v, want the two pages the script named", pages, err)
	}
	raw, _ := os.ReadFile(filepath.Join(scripts, "calls.render"))
	args := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if len(args) != 7 || strings.Join(args[:6], " ") != "--root "+clone+" --check-merge "+validated+" "+validated+" --base-stale-out" {
		t.Fatalf("render-seed-audit.sh got %q", args)
	}
	if _, err := os.Stat(args[6]); !os.IsNotExist(err) {
		t.Errorf("the stale pages' file %s outlived the check (%v)", args[6], err)
	}
	t.Setenv("STUB_PAGES", "")
	if pages, err := l.Audit.Stale(validated); err != nil || len(pages) != 0 {
		t.Fatalf("a current audit read as %v, %v", pages, err)
	}
	t.Setenv("STUB_EXIT", "2")
	if _, err := l.Audit.Stale(validated); err == nil || !strings.Contains(err.Error(), "exit 2: render-seed-audit: gc is not on PATH") {
		t.Fatalf("a check the script did not complete read as %v", err)
	}
}

// The audit hands the stale pages to the pack's seed-audit-reaudit.sh, with the
// branch and who found them, and answers with the line the writer ends on. A
// writer that exits other than 0 is an error carrying its own words.
func TestTheSeedAuditHandsItsPagesToThePacksWriter(t *testing.T) {
	_, scripts := auditClone(t)
	l, err := landing(filepath.Join(t.TempDir(), ".beads"), "rig/refinery")
	if err != nil {
		t.Fatal(err)
	}
	answer, err := l.Audit.Reaudit("main", "The landing order, checking main,", []string{"agents/claude.render.md", "formulas/mol-x.render.md"})
	if err != nil || answer != "re-1 gc-toolkit/gc-toolkit.polecat filed" {
		t.Fatalf("Reaudit = %q, %v, want the writer's last line", answer, err)
	}
	raw, _ := os.ReadFile(filepath.Join(scripts, "calls.reaudit"))
	if want := "--base\nmain\n--seen-by\nThe landing order, checking main,\n--page\nagents/claude.render.md\n--page\nformulas/mol-x.render.md\n"; string(raw) != want {
		t.Fatalf("seed-audit-reaudit.sh got %q, want %q", raw, want)
	}
	t.Setenv("STUB_EXIT", "2")
	if _, err := l.Audit.Reaudit("main", "x,", []string{"agents/claude.render.md"}); err == nil ||
		!strings.Contains(err.Error(), "exit 2: seed-audit-reaudit: the dedup query failed") {
		t.Fatalf("a writer that dispatched nothing read as %v", err)
	}
}

// originHead makes dir a checkout whose origin/HEAD names branch, the default
// branch a clone of a repository whose default is branch reads.
func originHead(t *testing.T, dir, branch string) {
	t.Helper()
	for _, a := range [][]string{{"init", "-q"}, {"symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/" + branch}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, a...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", a, err, out)
		}
	}
}

// The writer runs in the clone, because it reads the default branch from
// origin/HEAD where it runs, and $GC_RIG_ROOT can name a clone other than the
// working directory. A clone whose default is trunk, reached from a checkout
// whose default is main, is the one the writer reads.
func TestTheSeedAuditsWriterRunsInTheClone(t *testing.T) {
	clone, scripts := auditClone(t)
	originHead(t, clone, "trunk")
	here := t.TempDir()
	originHead(t, here, "main")
	t.Chdir(here)
	l, err := landing(filepath.Join(t.TempDir(), ".beads"), "rig/refinery")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Audit.Reaudit("trunk", "The landing order, checking trunk,", []string{"agents/claude.render.md"}); err != nil {
		t.Fatal(err)
	}
	resolved, err := filepath.EvalSymlinks(clone)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(scripts, "where.reaudit"))
	if want := resolved + "\norigin/trunk\n"; string(raw) != want {
		t.Fatalf("the writer ran where it read %q, want the clone and its default, %q", raw, want)
	}
}
