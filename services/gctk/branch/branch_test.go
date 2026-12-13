package branch_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/branch"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	gfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

const (
	refinery = "rig/gc-toolkit.refinery"
	polecat  = "rig/gc-toolkit.polecat"
)

// world is a rig in miniature: origin, a bare repository; clone, the checkout
// a call runs in; author, a clone that makes the commits each test needs on
// origin; the store; the runtime, whose roster names the rig's refinery and
// polecat pool, and whose branch-push.sh is the pack's own; and each call to
// the disposition writer, the actor it ran as first (rehome).
type world struct {
	t                     *testing.T
	origin, clone, author string
	store                 *fake.Store
	rt                    *gfake.Runtime
	rehomes               [][]string
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func newWorld(t *testing.T) *world {
	t.Helper()
	cfg := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(cfg, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for k, v := range map[string]string{
		"GIT_CONFIG_GLOBAL": cfg, "GIT_CONFIG_NOSYSTEM": "1",
		"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@example.com",
		"GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@example.com",
	} {
		t.Setenv(k, v)
	}
	seed := t.TempDir()
	if err := os.WriteFile(filepath.Join(seed, "a.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, seed, "init", "-q", "-b", "main")
	git(t, seed, "add", "-A")
	git(t, seed, "commit", "-q", "-m", "one")
	root := t.TempDir()
	w := &world{t: t, origin: filepath.Join(root, "origin.git"), clone: filepath.Join(root, "clone"),
		author: filepath.Join(root, "author"), store: fake.New()}
	git(t, root, "clone", "-q", "--bare", seed, w.origin)
	git(t, root, "clone", "-q", w.origin, w.clone)
	git(t, root, "clone", "-q", w.origin, w.author)
	w.store.IDPrefix = "tk"
	pusher, err := filepath.Abs("../../../assets/scripts/branch-push.sh")
	if err != nil {
		t.Fatal(err)
	}
	w.rt = &gfake.Runtime{Roster: []gascity.Agent{
		{QualifiedName: refinery, Name: "refinery", Dir: "rig"},
		{QualifiedName: polecat, Name: "polecat", Dir: "rig"},
		{QualifiedName: "other/gc-toolkit.refinery", Name: "refinery", Dir: "other"},
	}}
	w.rt.OnScript = func(c gfake.Call) gascity.Result {
		if c.Name != "branch-push.sh" {
			return gascity.Result{}
		}
		cmd := exec.Command(pusher, c.Args...)
		out, err := cmd.CombinedOutput()
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return gascity.Result{Code: ee.ExitCode(), Output: string(out)}
		}
		if err != nil {
			return gascity.Result{Code: -1, Err: err}
		}
		return gascity.Result{Output: string(out)}
	}
	return w
}

// commit makes a commit on origin's branch that writes content to file, cut
// from origin's from when origin does not carry branch yet, and returns it.
func (w *world) commit(branch, from, file, content string) string {
	w.t.Helper()
	git(w.t, w.author, "fetch", "-q", "origin")
	start := "origin/" + branch
	if exec.Command("git", "-C", w.author, "rev-parse", "--verify", "-q", start).Run() != nil {
		start = "origin/" + from
	}
	git(w.t, w.author, "checkout", "-q", "-B", branch, start)
	if err := os.WriteFile(filepath.Join(w.author, file), []byte(content), 0o644); err != nil {
		w.t.Fatal(err)
	}
	git(w.t, w.author, "add", "-A")
	git(w.t, w.author, "commit", "-q", "-m", "write "+file+" on "+branch)
	git(w.t, w.author, "push", "-q", "origin", branch)
	return git(w.t, w.author, "rev-parse", "HEAD")
}

// tip is the commit origin's branch names.
func (w *world) tip(branch string) string {
	w.t.Helper()
	return git(w.t, w.origin, "rev-parse", "refs/heads/"+branch)
}

// checkout puts the clone on branch at origin's tip.
func (w *world) checkout(branch string) {
	w.t.Helper()
	git(w.t, w.clone, "fetch", "-q", "origin")
	git(w.t, w.clone, "checkout", "-q", "-B", branch, "origin/"+branch)
}

func (w *world) branches(self ...string) *branch.Branches {
	return &branch.Branches{Ledger: ledger.New(w.store), Runtime: w.rt, Rehome: w.rehome, Dir: w.clone, Rig: "rig", Self: self}
}

// rehome stands in for the pack's disposition writer, bead-rehome.sh, on the
// fake store, and changes what the script's close under re-homed changes, as
// its header states: each open bead that waits on the origin gains a blocks
// edge onto the successor, unless the successor has closed or shipped, then the
// origin gains a supersedes edge onto the successor and closes, with a no-op
// work record and a note. Like the script, it closes nothing when the origin's
// status or assignee is not the one --if-status and --if-assignee name, or when
// the origin is assigned to another than the actor.
func (w *world) rehome(actor string, args ...string) gascity.Result {
	w.rehomes = append(w.rehomes, append([]string{actor}, args...))
	flag := func(name string) string {
		for i := 0; i+1 < len(args); i++ {
			if args[i] == name {
				return args[i+1]
			}
		}
		return ""
	}
	origin, successor := flag("--origin"), flag("--successor")
	o, held := w.store.Row(origin)
	s, sheld := w.store.Row(successor)
	switch {
	case !held || !sheld:
		return gascity.Result{Code: 3, Output: "the origin or the successor does not exist"}
	case o.Status != flag("--if-status") || o.Assignee != flag("--if-assignee"):
		return gascity.Result{Code: 4, Output: origin + " is not as the caller judged it"}
	case o.Assignee != "" && o.Assignee != actor:
		return gascity.Result{Code: 5, Output: origin + " is assigned to " + o.Assignee + ", and the close runs as " + actor}
	}
	if s.Status != "closed" && s.Metadata["gc.work_outcome"] != "shipped" {
		waiters, err := w.store.Dependents(origin, gcbd.EdgeBlocks)
		if err != nil {
			return gascity.Result{Code: 5, Output: err.Error()}
		}
		for _, d := range waiters {
			r := w.row(d.ID)
			if r.Status == "closed" || blockedBy(r, successor) {
				continue
			}
			r.Edges = append(slices.Clone(r.Edges), gcbd.Edge{Type: gcbd.EdgeBlocks, ID: successor, Status: s.Status})
			w.store.Put(r)
		}
	}
	o = w.row(origin)
	o.Edges = append(slices.Clone(o.Edges), gcbd.Edge{Type: "supersedes", ID: successor, Status: s.Status})
	o.Status, o.ClosedAt = "closed", "2026-12-13T00:00:00Z"
	md := map[string]string{}
	for k, v := range o.Metadata {
		md[k] = v
	}
	if md["gc.work_outcome"] == "" {
		md["gc.work_outcome"] = "no-op"
	}
	o.Metadata = md
	o.Notes = strings.TrimSpace(o.Notes + "\nDisposition: re-homed to " + successor + " — " + flag("--note"))
	w.store.Put(o)
	return gascity.Result{}
}

// blockedBy reports whether r waits on id by a blocks edge.
func blockedBy(r fake.Bead, id string) bool {
	return slices.ContainsFunc(r.Edges, func(e gcbd.Edge) bool { return e.Type == gcbd.EdgeBlocks && e.ID == id })
}

func (w *world) row(id string) fake.Bead {
	w.t.Helper()
	r, ok := w.store.Row(id)
	if !ok {
		w.t.Fatalf("the store holds no %s", id)
	}
	return r
}

func (w *world) work(id, branchName string, md map[string]string) {
	m := map[string]string{"branch": branchName}
	for k, v := range md {
		m[k] = v
	}
	w.store.Put(fake.Bead{ID: id, Status: "open", IssueType: "task", Metadata: m})
}

func parents(t *testing.T, dir, commit string) []string {
	t.Helper()
	return strings.Fields(git(t, dir, "rev-list", "--parents", "-n", "1", commit))[1:]
}

// A checkout whose HEAD already holds its target is current: nothing merges.
func TestHereLeavesACheckoutThatHoldsItsTargetAsItIs(t *testing.T) {
	w := newWorld(t)
	head := w.commit("polecat/tk-a", "main", "b.txt", "two\n")
	w.work("tk-a", "polecat/tk-a", nil)
	w.checkout("polecat/tk-a")
	res, err := w.branches().Here("tk-a", "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != branch.Current || res.Target != "main" || git(t, w.clone, "rev-parse", "HEAD") != head {
		t.Fatalf("Here = %+v, want current at %s", res, head)
	}
}

// A checkout that holds nothing its target lacks fast-forwards to the target.
func TestHereFastForwardsACheckoutBehindItsTarget(t *testing.T) {
	w := newWorld(t)
	w.commit("polecat/tk-a", "main", "b.txt", "two\n")
	w.checkout("polecat/tk-a")
	git(t, w.author, "checkout", "-q", "-B", "main", "origin/main")
	git(t, w.author, "merge", "-q", "--ff-only", "origin/polecat/tk-a")
	git(t, w.author, "push", "-q", "origin", "main")
	tip := w.commit("main", "main", "c.txt", "three\n")
	w.work("tk-a", "polecat/tk-a", map[string]string{"target": "main"})
	res, err := w.branches().Here("tk-a", "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != branch.FastForward || res.Head != tip || git(t, w.clone, "rev-parse", "HEAD") != tip {
		t.Fatalf("Here = %+v, want a fast-forward to %s", res, tip)
	}
}

// A branch and a target that both moved take a merge commit whose second
// parent is the target's tip, with the message that names both and the bead.
func TestHereMergesTheTargetIntoADivergedCheckout(t *testing.T) {
	w := newWorld(t)
	ours := w.commit("integration/tk-l", "main", "b.txt", "two\n")
	theirs := w.commit("main", "main", "c.txt", "three\n")
	w.work("tk-l", "integration/tk-l", map[string]string{"target": "main"})
	w.checkout("integration/tk-l")
	res, err := w.branches().Here("tk-l", "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != branch.Merged || res.Tip != theirs {
		t.Fatalf("Here = %+v, want a merge of %s", res, theirs)
	}
	if got := parents(t, w.clone, "HEAD"); !slices.Equal(got, []string{ours, theirs}) {
		t.Fatalf("the merge's parents are %v, want %s then %s", got, ours, theirs)
	}
	if msg := git(t, w.clone, "log", "-1", "--format=%s"); msg != "Merge origin/main into integration/tk-l (tk-l)" {
		t.Fatalf("the merge's message is %q", msg)
	}
	if w.tip("integration/tk-l") != ours {
		t.Fatalf("Here pushed: origin's branch is at %s", w.tip("integration/tk-l"))
	}
}

// A merge that conflicts stays in git's merge state for the caller, with the
// files listed, and a call while it is in progress reads as that conflict.
func TestHereLeavesAConflictInTheCheckoutForItsWorker(t *testing.T) {
	w := newWorld(t)
	w.commit("polecat/tk-a", "main", "a.txt", "ours\n")
	w.commit("main", "main", "a.txt", "theirs\n")
	w.work("tk-a", "polecat/tk-a", nil)
	w.checkout("polecat/tk-a")
	res, err := w.branches().Here("tk-a", "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != branch.Conflict || !slices.Equal(res.Conflicts, []string{"a.txt"}) {
		t.Fatalf("Here = %+v, want a conflict in a.txt", res)
	}
	if exec.Command("git", "-C", w.clone, "rev-parse", "-q", "--verify", "MERGE_HEAD").Run() != nil {
		t.Fatal("the conflicted merge is not in progress in the checkout")
	}
	again, err := w.branches().Here("tk-a", "")
	if err != nil || again.Outcome != branch.Conflict || !slices.Equal(again.Conflicts, []string{"a.txt"}) {
		t.Fatalf("Here again = %+v, %v, want the same conflict", again, err)
	}
}

// --target names the upstream the caller merges, over the bead's own.
func TestHereMergesTheTargetTheCallerNames(t *testing.T) {
	w := newWorld(t)
	w.commit("polecat/tk-a", "main", "b.txt", "two\n")
	base := w.commit("integration/tk-l", "main", "c.txt", "three\n")
	w.work("tk-a", "polecat/tk-a", map[string]string{"target": "main"})
	w.checkout("polecat/tk-a")
	res, err := w.branches().Here("tk-a", "integration/tk-l")
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != branch.Merged || res.Target != "integration/tk-l" || res.Tip != base {
		t.Fatalf("Here = %+v, want a merge of integration/tk-l at %s", res, base)
	}
}

// A bead whose PR is on the record is brought current with the PR's target,
// the one its review run is held to, whatever target the bead records, and a
// rework child's branch with its anchor's PR target, in a detached checkout as
// a review run's worktree is.
func TestHereMergesTheTargetOfThePROnTheRecord(t *testing.T) {
	w := newWorld(t)
	w.commit("polecat/tk-pr", "main", "b.txt", "two\n")
	w.commit("main", "main", "d.txt", "four\n")
	base := w.commit("integration/base", "main", "c.txt", "three\n")
	w.store.Put(fake.Bead{ID: "tk-pr", Status: "blocked", IssueType: "task", Metadata: map[string]string{
		"branch": "polecat/tk-pr", "target": "main", "merge_result": "pull_request_pending", "merged_target": "integration/base"}})
	w.work("tk-child", "polecat/tk-pr", map[string]string{"anchor_bead": "tk-pr", "target": "polecat/tk-pr"})
	for _, bead := range []string{"tk-pr", "tk-child"} {
		w.checkout("polecat/tk-pr")
		git(t, w.clone, "checkout", "-q", "--detach")
		res, err := w.branches().Here(bead, "")
		if err != nil || res.Outcome != branch.Merged || res.Target != "integration/base" || res.Tip != base {
			t.Fatalf("Here(%s) = %+v, %v, want a merge of integration/base at %s", bead, res, err, base)
		}
	}
}

// A checkout on another branch than the bead's, and a bead with no branch, are
// refused, with nothing merged.
func TestHereRefusesACheckoutOfAnotherBranchAndABeadWithNone(t *testing.T) {
	w := newWorld(t)
	w.commit("polecat/tk-a", "main", "b.txt", "two\n")
	w.commit("integration/tk-l", "main", "c.txt", "three\n")
	w.work("tk-l", "integration/tk-l", nil)
	w.store.Put(fake.Bead{ID: "tk-none", Status: "open", IssueType: "task"})
	w.checkout("polecat/tk-a")
	head := git(t, w.clone, "rev-parse", "HEAD")
	var refused *branch.Refusal
	for _, id := range []string{"tk-l", "tk-none"} {
		if _, err := w.branches().Here(id, ""); !errors.As(err, &refused) {
			t.Fatalf("Here(%s) = %v, want a refusal", id, err)
		}
	}
	if git(t, w.clone, "rev-parse", "HEAD") != head {
		t.Fatal("a refused call moved the checkout")
	}
}

// A branch whose PR is on the record goes to the PR's review run as an ask that
// names the target's tip, and a second call finds that ask. A rework child's
// branch goes to its anchor's run.
func TestHandAsksTheReviewRunOfABranchWhosePRIsOnTheRecord(t *testing.T) {
	w := newWorld(t)
	w.commit("polecat/tk-pr", "main", "b.txt", "two\n")
	tip := w.commit("main", "main", "c.txt", "three\n")
	w.store.Put(fake.Bead{ID: "tk-pr", Status: "blocked", IssueType: "task", Metadata: map[string]string{
		"merge_result": "pull_request_pending", "branch": "polecat/tk-pr", "merged_target": "main",
		"pr_url": "https://github.com/acme/widgets/pull/7"}})
	w.work("tk-child", "polecat/tk-pr", map[string]string{"anchor_bead": "tk-pr", "task_kind": "rework"})
	res, err := w.branches().Hand("tk-child")
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != branch.Asked || !res.Filed || res.Bead != "tk-pr" {
		t.Fatalf("Hand = %+v, want an ask filed on tk-pr", res)
	}
	ask := w.row(res.ID)
	if want := "Bring 'polecat/tk-pr' current with 'main' at " + tip + " by merging origin/main in."; ask.Description != want ||
		ask.Metadata["branch"] != "polecat/tk-pr" {
		t.Fatalf("the ask reads %q on %q, want %q", ask.Description, ask.Metadata["branch"], want)
	}
	again, err := w.branches().Hand("tk-pr")
	if err != nil || again.ID != res.ID || again.Filed {
		t.Fatalf("Hand again = %+v, %v, want ask %s found", again, err, res.ID)
	}
}

// An ask is found again only at the target's tip it was asked at. Once the
// target moves, a call files an ask of its own at the new tip, so no caller
// waits on an ask whose run may have merged the earlier tip already.
func TestHandFilesAnAskOfItsOwnOnceTheTargetMoves(t *testing.T) {
	w := newWorld(t)
	w.commit("polecat/tk-pr", "main", "b.txt", "two\n")
	w.store.Put(fake.Bead{ID: "tk-pr", Status: "blocked", IssueType: "task", Metadata: map[string]string{
		"merge_result": "pull_request_pending", "branch": "polecat/tk-pr", "merged_target": "main"}})
	first, err := w.branches().Hand("tk-pr")
	if err != nil || !first.Filed {
		t.Fatalf("Hand = %+v, %v, want an ask filed", first, err)
	}
	moved := w.commit("main", "main", "c.txt", "three\n")
	second, err := w.branches().Hand("tk-pr")
	if err != nil || !second.Filed || second.ID == first.ID || second.Tip != moved ||
		!strings.Contains(w.row(second.ID).Description, " at "+moved+" ") {
		t.Fatalf("Hand once main moved = %+v, %v, want an ask of its own at %s beside open ask %s", second, err, moved, first.ID)
	}
	if again, err := w.branches().Hand("tk-pr"); err != nil || again.Filed || again.ID != second.ID {
		t.Fatalf("Hand again = %+v, %v, want ask %s found", again, err, second.ID)
	}
}

// A branch the rig's refinery holds the bead of goes to the refinery as one
// request, under the bead's parent, and a second call finds it. Another
// worker's branch is refused.
func TestHandRequestsTheRefineryForABranchItHolds(t *testing.T) {
	w := newWorld(t)
	w.store.Put(fake.Bead{ID: "tk-epic", Status: "open", IssueType: "epic"})
	w.store.Put(fake.Bead{ID: "tk-l", Status: "open", IssueType: "task", Assignee: refinery,
		Metadata: map[string]string{"branch": "integration/tk-l", "target": "main"},
		Edges:    []gcbd.Edge{{Type: gcbd.EdgeParentChild, ID: "tk-epic", Status: "open"}}})
	w.work("tk-w", "polecat/tk-w", map[string]string{"gc.execution_routed_to": polecat})
	res, err := w.branches().Hand("tk-l")
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != branch.Requested || !res.Filed {
		t.Fatalf("Hand = %+v, want a request filed", res)
	}
	req := w.row(res.ID)
	parented := slices.ContainsFunc(req.Edges, func(e gcbd.Edge) bool { return e.Type == gcbd.EdgeParentChild && e.ID == "tk-epic" })
	if req.Title != "Bring integration/tk-l current with main" || req.Assignee != refinery ||
		req.Metadata["bring_current"] != "tk-l" || req.Metadata["branch"] != "" || !parented {
		t.Fatalf("the request reads %+v", req)
	}
	again, err := w.branches().Hand("tk-l")
	if err != nil || again.ID != res.ID || again.Filed {
		t.Fatalf("Hand again = %+v, %v, want request %s found", again, err, res.ID)
	}
	var refused *branch.Refusal
	if _, err := w.branches().Hand("tk-w"); !errors.As(err, &refused) {
		t.Fatalf("Hand(tk-w) = %v, want a refusal for another worker's branch", err)
	}
}

// request files a request for the landing bead tk-l on integration/tk-l and
// returns it.
func (w *world) request() string {
	w.t.Helper()
	w.store.Put(fake.Bead{ID: "tk-l", Status: "open", IssueType: "task", Assignee: refinery,
		Metadata: map[string]string{"branch": "integration/tk-l", "target": "main"}})
	res, err := w.branches().Hand("tk-l")
	if err != nil {
		w.t.Fatal(err)
	}
	return res.ID
}

// closedNoOp fails the test unless id closed with a no-op work record.
func (w *world) closedNoOp(id string) {
	w.t.Helper()
	r := w.row(id)
	if r.Status != "closed" || r.Metadata["gc.work_outcome"] != "no-op" || r.Notes == "" {
		w.t.Fatalf("%s reads %+v, want closed with a no-op work record and a note", id, r)
	}
}

// The refinery works its request with no checkout: a branch and a target that
// both moved take a merge commit, pushed under the lease, and the request
// closes.
func TestWorkMergesAndPushesTheBranchAndClosesTheRequest(t *testing.T) {
	w := newWorld(t)
	ours := w.commit("integration/tk-l", "main", "b.txt", "two\n")
	theirs := w.commit("main", "main", "c.txt", "three\n")
	req := w.request()
	res, err := w.branches(refinery).Bring(req)
	if err != nil {
		t.Fatal(err)
	}
	pushed := w.tip("integration/tk-l")
	if res.Outcome != branch.Merged || res.Head != pushed || !slices.Equal(parents(t, w.origin, pushed), []string{ours, theirs}) {
		t.Fatalf("Bring = %+v, origin's branch at %s, want a merge of %s into %s", res, pushed, theirs, ours)
	}
	w.closedNoOp(req)
	if git(t, w.clone, "status", "--porcelain") != "" || git(t, w.clone, "rev-parse", "--abbrev-ref", "HEAD") != "main" {
		t.Fatal("working the request changed the clone's checkout")
	}
}

// A branch that holds nothing its target lacks is fast-forwarded, and one that
// holds its target already closes the request with nothing pushed.
func TestWorkFastForwardsABranchBehindAndClosesOneAlreadyCurrent(t *testing.T) {
	w := newWorld(t)
	git(t, w.author, "push", "-q", "origin", "origin/main:refs/heads/integration/tk-l")
	tip := w.commit("main", "main", "c.txt", "three\n")
	req := w.request()
	res, err := w.branches(refinery).Bring(req)
	if err != nil || res.Outcome != branch.FastForward || w.tip("integration/tk-l") != tip {
		t.Fatalf("Bring = %+v, %v, origin's branch at %s, want a fast-forward to %s", res, err, w.tip("integration/tk-l"), tip)
	}
	w.closedNoOp(req)
	again := w.request()
	res, err = w.branches(refinery).Bring(again)
	if err != nil || res.Outcome != branch.Current || w.tip("integration/tk-l") != tip {
		t.Fatalf("Bring = %+v, %v, want current with nothing pushed", res, err)
	}
	w.closedNoOp(again)
}

// A merge that conflicts pushes nothing and files a task on the branch, which
// the request and the landing bead wait on, settled and slung to the polecat
// pool to land direct. A call that finds the request waiting on that task
// sends it again and files no second one.
func TestWorkSendsAConflictToAPolecatAsATaskTheRequestWaitsOn(t *testing.T) {
	w := newWorld(t)
	ours := w.commit("integration/tk-l", "main", "a.txt", "ours\n")
	w.commit("main", "main", "a.txt", "theirs\n")
	req := w.request()
	res, err := w.branches(refinery).Bring(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.Outcome != branch.Conflict || !res.Filed || !slices.Equal(res.Conflicts, []string{"a.txt"}) || w.tip("integration/tk-l") != ours {
		t.Fatalf("Bring = %+v, want a conflict in a.txt sent as a task, with nothing pushed", res)
	}
	task := w.row(res.ID)
	if task.Title != "Merge origin/main into integration/tk-l and resolve its conflicts" ||
		task.Metadata["target"] != "integration/tk-l" || task.Metadata["merge_strategy"] != "direct" ||
		!strings.Contains(task.Description, "a.txt") {
		t.Fatalf("the task reads %+v", task)
	}
	for _, id := range []string{req, "tk-l"} {
		if !slices.ContainsFunc(w.row(id).Edges, func(e gcbd.Edge) bool { return e.Type == gcbd.EdgeBlocks && e.ID == task.ID }) {
			t.Fatalf("%s does not wait on the task %s", id, task.ID)
		}
		// bd lists and marks a bead blocked once a blocks edge onto an open bead
		// holds it, as the task's create makes it.
		w.store.List(id, task.ID)
		w.store.Mark(id)
	}
	slings := w.rt.Slings()
	want := gascity.Sling{Rig: "rig", Target: polecat, Bead: task.ID, Formula: "mol-polecat-work", Merge: "direct"}
	if len(slings) != 1 || !equalSling(slings[0], want) {
		t.Fatalf("slings = %+v, want %+v", slings, want)
	}
	if !slices.ContainsFunc(w.rt.Scripts(), func(c gfake.Call) bool {
		return c.Name == "queue-priority.sh" && slices.Equal(c.Args, []string{"settle", task.ID})
	}) {
		t.Fatalf("scripts = %+v, want the task settled", w.rt.Scripts())
	}
	again, err := w.branches(refinery).Bring(req)
	if err != nil || again.Outcome != branch.Conflict || again.ID != task.ID || again.Filed {
		t.Fatalf("Bring again = %+v, %v, want the task %s found and sent again", again, err, task.ID)
	}
	if len(w.store.Creates()) != 2 || len(w.rt.Slings()) != 2 {
		t.Fatalf("creates %d, slings %d, want the request and one task, sent twice", len(w.store.Creates()), len(w.rt.Slings()))
	}
}

func equalSling(a, b gascity.Sling) bool {
	return a.Rig == b.Rig && a.Target == b.Target && a.Bead == b.Bead && a.Formula == b.Formula && a.Merge == b.Merge
}

// A request whose bead closed, or whose branch origin no longer carries,
// closes with nothing pushed. One whose bead owns a PR on the record now goes
// to the PR's review run as an ask, and closes.
func TestWorkClosesARequestNothingWaitsOnAndHandsOneWhosePRIsOnTheRecord(t *testing.T) {
	w := newWorld(t)
	req := w.request()
	res, err := w.branches(refinery).Bring(req)
	if err != nil || res.Outcome != branch.Closed {
		t.Fatalf("Bring with no branch on origin = %+v, %v, want closed", res, err)
	}
	w.closedNoOp(req)

	w.commit("integration/tk-l", "main", "b.txt", "two\n")
	req = w.request()
	l := w.row("tk-l")
	l.Status = "closed"
	w.store.Put(l)
	if res, err := w.branches(refinery).Bring(req); err != nil || res.Outcome != branch.Closed {
		t.Fatalf("Bring with its bead closed = %+v, %v, want closed", res, err)
	}
	w.closedNoOp(req)

	req = w.request()
	l = w.row("tk-l")
	l.Assignee = ""
	l.Metadata["merge_result"] = "pull_request_pending"
	l.Metadata["merged_target"] = "main"
	w.store.Put(l)
	res, err = w.branches(refinery).Bring(req)
	if err != nil || res.Outcome != branch.Asked || !strings.HasPrefix(w.row(res.ID).Description, "Bring 'integration/tk-l' current") {
		t.Fatalf("Bring with its PR on the record = %+v, %v, want an ask", res, err)
	}
	w.closedNoOp(req)
}

// A request whose bead the refinery no longer holds, because the bead went to
// a polecat or to nobody after the request was filed, waits on the bead with
// nothing pushed and names who works the branch now, so a bead that waits on
// the request stays held. Once the bead closes, the request closes with
// nothing to bring current.
func TestWorkHoldsARequestWhoseBeadAnotherWorkerHoldsNow(t *testing.T) {
	for name, tc := range map[string]struct{ status, assignee, names string }{
		"a polecat holds it": {"in_progress", polecat, polecat},
		"nobody holds it":    {"open", "", "the run that works tk-l"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			ours := w.commit("polecat/tk-l", "main", "b.txt", "two\n")
			w.commit("main", "main", "c.txt", "three\n")
			w.store.Put(fake.Bead{ID: "tk-l", Status: "open", IssueType: "task", Assignee: refinery,
				Metadata: map[string]string{"branch": "polecat/tk-l", "target": "main"}})
			asked, err := w.branches().Hand("tk-l")
			if err != nil || asked.Outcome != branch.Requested {
				t.Fatalf("Hand = %+v, %v, want a request", asked, err)
			}
			w.store.Put(fake.Bead{ID: "tk-dependent", Status: "open", IssueType: "task",
				Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: asked.ID, Status: "open"}}})
			owner := w.row("tk-l")
			owner.Status, owner.Assignee = tc.status, tc.assignee
			w.store.Put(owner)
			res, err := w.branches(refinery).Bring(asked.ID)
			if err != nil || res.Outcome != branch.Waiting || w.tip("polecat/tk-l") != ours || !strings.Contains(res.Why, tc.names) {
				t.Fatalf("Bring = %+v, %v, origin's branch at %s, want the request waiting on tk-l, naming %q, with %s left at %s",
					res, err, w.tip("polecat/tk-l"), tc.names, "polecat/tk-l", ours)
			}
			if r := w.row(asked.ID); r.Status == "closed" || !blockedBy(r, "tk-l") {
				t.Fatalf("the request reads %+v, want it open and waiting on tk-l", r)
			}
			if !blockedBy(w.row("tk-dependent"), asked.ID) || len(w.rt.Slings()) != 0 || len(w.rehomes) != 0 {
				t.Fatalf("the dependent reads %+v, slings %+v, closes %+v, want it waiting on %s and nothing sent or closed",
					w.row("tk-dependent"), w.rt.Slings(), w.rehomes, asked.ID)
			}
			owner = w.row("tk-l")
			owner.Status, owner.ClosedAt = "closed", "2026-12-13T00:00:00Z"
			w.store.Put(owner)
			if res, err := w.branches(refinery).Bring(asked.ID); err != nil || res.Outcome != branch.Closed || w.tip("polecat/tk-l") != ours {
				t.Fatalf("Bring once tk-l closed = %+v, %v, want the request closed with nothing pushed", res, err)
			}
			w.closedNoOp(asked.ID)
		})
	}
}

// A request whose bead gained a PR on the record closes onto the ask that hands
// the branch to the PR's review run, through the disposition writer acting as
// the request's assignee, guarded on what Work read. A bead that waited on the
// request waits on the ask, so nothing is released before the run brings the
// branch current.
func TestWorkClosesARequestOntoItsAskSoWhatWaitedOnItWaitsOnTheAsk(t *testing.T) {
	w := newWorld(t)
	ours := w.commit("integration/tk-l", "main", "b.txt", "two\n")
	w.commit("main", "main", "c.txt", "three\n")
	req := w.request()
	w.store.Put(fake.Bead{ID: "tk-dependent", Status: "open", IssueType: "task",
		Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: req, Status: "open"}}})
	owner := w.row("tk-l")
	owner.Assignee = ""
	owner.Metadata["merge_result"] = "pull_request_pending"
	owner.Metadata["merged_target"] = "main"
	w.store.Put(owner)
	res, err := w.branches(refinery).Bring(req)
	if err != nil || res.Outcome != branch.Asked || w.tip("integration/tk-l") != ours {
		t.Fatalf("Bring = %+v, %v, want an ask with nothing pushed", res, err)
	}
	want := []string{refinery, "--origin", req, "--successor", res.ID, "--kind", "re-homed"}
	if len(w.rehomes) != 1 || !slices.Equal(w.rehomes[0][:len(want)], want) ||
		!slices.Contains(w.rehomes[0], "--if-assignee") || !slices.Contains(w.rehomes[0], "--if-status") {
		t.Fatalf("disposition writer calls = %+v, want one closing %s onto %s as %s, guarded", w.rehomes, req, res.ID, refinery)
	}
	if !blockedBy(w.row("tk-dependent"), res.ID) {
		t.Fatalf("the dependent reads %+v, want it waiting on the ask %s", w.row("tk-dependent"), res.ID)
	}
	w.closedNoOp(req)
}

// A request that still waits on work whose bead gained a PR on the record is
// refused, so no ask is filed that drops the wait and the request stays open.
func TestWorkLeavesARequestThatStillWaitsWhoseBeadGainedAPR(t *testing.T) {
	w := newWorld(t)
	w.commit("integration/tk-l", "main", "b.txt", "two\n")
	w.store.Put(fake.Bead{ID: "tk-out", Status: "open", IssueType: "task"})
	w.store.Put(fake.Bead{ID: "tk-l", Status: "open", IssueType: "task", Assignee: refinery,
		Metadata: map[string]string{"branch": "integration/tk-l", "target": "main"}})
	req, err := w.branches().Hand("tk-l", "tk-out")
	if err != nil || !req.Filed {
		t.Fatalf("Hand = %+v, %v, want a request that waits on tk-out", req, err)
	}
	w.store.List(req.ID, "tk-out")
	w.store.Mark(req.ID)
	l := w.row("tk-l")
	l.Assignee = ""
	l.Metadata["merge_result"] = "pull_request_pending"
	l.Metadata["merged_target"] = "main"
	w.store.Put(l)
	creates := len(w.store.Creates())
	var refused *branch.Refusal
	if res, err := w.branches(refinery).Bring(req.ID); !errors.As(err, &refused) || !strings.Contains(err.Error(), "tk-out") {
		t.Fatalf("Bring = %+v, %v, want a refusal naming tk-out", res, err)
	}
	if got := w.row(req.ID).Status; got != "open" || len(w.store.Creates()) != creates {
		t.Fatalf("%s reads %s with %d creates, want it open and no ask filed", req.ID, got, len(w.store.Creates())-creates)
	}
}

// A request is the refinery's to work: another session's call refuses it, and
// so does the call of a session the request was reassigned to, while the
// refinery still holds the bead whose branch it is. Neither changes anything.
func TestBringRefusesARequestTheCallerDoesNotHold(t *testing.T) {
	w := newWorld(t)
	ours := w.commit("integration/tk-l", "main", "b.txt", "two\n")
	w.commit("main", "main", "c.txt", "three\n")
	req := w.request()
	var refused *branch.Refusal
	if _, err := w.branches("rig/gc-toolkit.polecat-1").Bring(req); !errors.As(err, &refused) {
		t.Fatalf("Bring = %v, want a refusal", err)
	}
	r := w.row(req)
	r.Assignee = "rig/gc-toolkit.polecat-1"
	w.store.Put(r)
	if _, err := w.branches("rig/gc-toolkit.polecat-1").Bring(req); !errors.As(err, &refused) {
		t.Fatalf("Bring by the session the request was reassigned to = %v, want a refusal", err)
	}
	if w.row(req).Status != "open" || w.tip("integration/tk-l") != ours {
		t.Fatalf("a refused call changed %s, or moved integration/tk-l from %s to %s", req, ours, w.tip("integration/tk-l"))
	}
}

// An ask or a request filed --waiting-on a bead waits on it by its own blocks
// edge, written in its create. One that waits on exactly the beads a call names
// is found again, and a call that names other beads files one of its own and
// writes no wait onto the one that stands, which its worker may have taken. A
// bead the store does not hold is refused, with nothing filed.
func TestHandFilesEachWaitInTheCreateOfItsOwnAskOrRequest(t *testing.T) {
	w := newWorld(t)
	w.commit("main", "main", "c.txt", "three\n")
	for _, id := range []string{"tk-out1", "tk-out2"} {
		w.store.Put(fake.Bead{ID: id, Status: "open", IssueType: "task"})
	}
	w.store.Put(fake.Bead{ID: "tk-l", Status: "open", IssueType: "task", Assignee: refinery,
		Metadata: map[string]string{"branch": "integration/tk-l", "target": "main"}})
	waits := func(id string) []string {
		var far []string
		for _, e := range w.row(id).Edges {
			if e.Type == gcbd.EdgeBlocks {
				far = append(far, e.ID)
			}
		}
		return far
	}
	req, err := w.branches().Hand("tk-l", "tk-out1")
	if err != nil || !req.Filed || !slices.Equal(waits(req.ID), []string{"tk-out1"}) {
		t.Fatalf("Hand = %+v, %v, want a request that waits on tk-out1", req, err)
	}
	if again, err := w.branches().Hand("tk-l", "tk-out1"); err != nil || again.ID != req.ID || again.Filed {
		t.Fatalf("Hand again = %+v, %v, want request %s found", again, err, req.ID)
	}
	other, err := w.branches().Hand("tk-l", "tk-out2")
	if err != nil || !other.Filed || other.ID == req.ID || !slices.Equal(waits(other.ID), []string{"tk-out2"}) {
		t.Fatalf("Hand with tk-out2 = %+v, %v, want a request of its own that waits on tk-out2", other, err)
	}
	if got := waits(req.ID); !slices.Equal(got, []string{"tk-out1"}) {
		t.Fatalf("request %s waits on %v, want tk-out1 alone: a wait was written after its create", req.ID, got)
	}

	w.store.Put(fake.Bead{ID: "tk-pr", Status: "blocked", IssueType: "task", Metadata: map[string]string{
		"merge_result": "pull_request_pending", "branch": "polecat/tk-pr", "merged_target": "main"}})
	ask, err := w.branches().Hand("tk-pr", "tk-out1")
	if err != nil || ask.Outcome != branch.Asked || !ask.Filed || !slices.Equal(waits(ask.ID), []string{"tk-out1"}) ||
		!strings.HasSuffix(w.row(ask.ID).Description, " It waits on tk-out1, which close before a run takes it.") {
		t.Fatalf("Hand = %+v, %v, want an ask that waits on tk-out1 and says so", ask, err)
	}
	now, err := w.branches().Hand("tk-pr")
	if err != nil || !now.Filed || now.ID == ask.ID || len(waits(now.ID)) != 0 {
		t.Fatalf("Hand with no wait = %+v, %v, want an ask of its own that waits on nothing", now, err)
	}
	if got := waits(ask.ID); !slices.Equal(got, []string{"tk-out1"}) {
		t.Fatalf("ask %s waits on %v, want tk-out1 alone: a wait was written after its create", ask.ID, got)
	}
	if again, err := w.branches().Hand("tk-pr", "tk-out1"); err != nil || again.ID != ask.ID || again.Filed {
		t.Fatalf("Hand again = %+v, %v, want ask %s found", again, err, ask.ID)
	}
	if edges := w.store.EdgeWrites(); len(edges) != 0 {
		t.Fatalf("edge writes = %+v, want none: every wait rides a create", edges)
	}

	creates := len(w.store.Creates())
	var refused *branch.Refusal
	if _, err := w.branches().Hand("tk-l", "tk-gone"); !errors.As(err, &refused) || len(w.store.Creates()) != creates {
		t.Fatalf("Hand waiting on a bead the store does not hold = %v, want a refusal with nothing filed", err)
	}
}

// Two requests for one branch that both meet the same conflict send it to one
// polecat: the second waits on the task the first filed, which the bead waits
// on, and files none of its own.
func TestWorkSendsAConflictAnotherRequestFiledToNoSecondPolecat(t *testing.T) {
	w := newWorld(t)
	w.commit("integration/tk-l", "main", "a.txt", "ours\n")
	w.commit("main", "main", "a.txt", "theirs\n")
	first := w.request()
	w.store.Put(fake.Bead{ID: "tk-out", Status: "closed", IssueType: "task", ClosedAt: "2026-12-12T00:00:00Z"})
	second, err := w.branches().Hand("tk-l", "tk-out")
	if err != nil || !second.Filed || second.ID == first {
		t.Fatalf("Hand = %+v, %v, want a second request", second, err)
	}
	res, err := w.branches(refinery).Bring(first)
	if err != nil || res.Outcome != branch.Conflict || !res.Filed {
		t.Fatalf("Bring = %+v, %v, want the conflict sent as a task", res, err)
	}
	task := res.ID
	for _, id := range []string{first, "tk-l"} {
		w.store.List(id, task)
		w.store.Mark(id)
	}
	again, err := w.branches(refinery).Bring(second.ID)
	if err != nil || again.Outcome != branch.Conflict || again.ID != task || again.Filed {
		t.Fatalf("Bring the second = %+v, %v, want it to wait on %s, filing nothing", again, err, task)
	}
	if !slices.ContainsFunc(w.row(second.ID).Edges, func(e gcbd.Edge) bool { return e.Type == gcbd.EdgeBlocks && e.ID == task }) {
		t.Fatalf("%s does not wait on %s", second.ID, task)
	}
	if len(w.store.Creates()) != 3 {
		t.Fatalf("creates %d, want the two requests and one task", len(w.store.Creates()))
	}
	slings := w.rt.Slings()
	if len(slings) != 2 || slings[0].Bead != task || slings[1].Bead != task {
		t.Fatalf("slings = %+v, want %s sent twice", slings, task)
	}
}
