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
// origin; the store; and the runtime, whose rig list names the rig whose prefix
// begins the store's ids with clone as its checkout, whose roster names that
// rig's refinery and polecat pool, and whose branch-push.sh is the pack's own.
type world struct {
	t                     *testing.T
	origin, clone, author string
	store                 *fake.Store
	rt                    *gfake.Runtime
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
	}, RigList: []gascity.Rig{{Name: "rig", Prefix: "tk", Path: w.clone}}}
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
	return &branch.Branches{Ledger: ledger.New(w.store), Runtime: w.rt, Dir: w.clone, Self: self}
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

// A branch whose mergeOptions ask for no commit or a squash still takes the
// merge commit, so a checkout that reads merged holds its target.
func TestHereCommitsTheMergeWhateverTheBranchsMergeOptionsSay(t *testing.T) {
	for _, option := range []string{"--no-commit", "--squash"} {
		t.Run(option, func(t *testing.T) {
			w := newWorld(t)
			ours := w.commit("integration/tk-l", "main", "b.txt", "two\n")
			theirs := w.commit("main", "main", "c.txt", "three\n")
			w.work("tk-l", "integration/tk-l", map[string]string{"target": "main"})
			w.checkout("integration/tk-l")
			git(t, w.clone, "config", "branch.integration/tk-l.mergeOptions", option)
			res, err := w.branches().Here("tk-l", "")
			if err != nil || res.Outcome != branch.Merged {
				t.Fatalf("Here = %+v, %v, want merged", res, err)
			}
			if got := parents(t, w.clone, "HEAD"); !slices.Equal(got, []string{ours, theirs}) || res.Head != git(t, w.clone, "rev-parse", "HEAD") {
				t.Fatalf("HEAD's parents are %v and Here read %s, want a merge commit of %s and %s", got, res.Head, ours, theirs)
			}
		})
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

// A branch the rig's refinery holds the bead of goes to the refinery as a
// request, under the bead's parent, and a second call files a request of its
// own. Another worker's branch is refused.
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
	if err != nil || again.ID == res.ID || !again.Filed || w.row(again.ID).Metadata["bring_current"] != "tk-l" {
		t.Fatalf("Hand again = %+v, %v, want a request of its own beside %s", again, err, res.ID)
	}
	var refused *branch.Refusal
	if _, err := w.branches().Hand("tk-w"); !errors.As(err, &refused) {
		t.Fatalf("Hand(tk-w) = %v, want a refusal for another worker's branch", err)
	}
}

// While an integration effort's beads are open, its landing bead waits armed
// to be handed to the refinery, with no assignee, and the refinery still works
// its branch: a request is filed for it, and the refinery works the request.
func TestTheRefineryHoldsALandingBeadArmedToBeHandedToIt(t *testing.T) {
	w := newWorld(t)
	ours := w.commit("integration/tk-l", "main", "b.txt", "two\n")
	theirs := w.commit("main", "main", "c.txt", "three\n")
	w.store.Put(fake.Bead{ID: "tk-l", Status: "open", IssueType: "task",
		Metadata: map[string]string{"branch": "integration/tk-l", "target": "main",
			"gc.dispatch_when_ready": refinery, "gc.dispatch_when_ready_args": `["--no-formula"]`,
			"gc.dispatch_when_ready_armed_at": "2026-12-19T00:00:00.000000000Z"}})
	asked, err := w.branches().Hand("tk-l")
	if err != nil || asked.Outcome != branch.Requested || !asked.Filed || w.row(asked.ID).Assignee != refinery {
		t.Fatalf("Hand = %+v, %v, want a request filed for the refinery", asked, err)
	}
	res, err := w.branches(refinery).Bring(asked.ID)
	if err != nil {
		t.Fatal(err)
	}
	pushed := w.tip("integration/tk-l")
	if res.Outcome != branch.Merged || !slices.Equal(parents(t, w.origin, pushed), []string{ours, theirs}) {
		t.Fatalf("Bring = %+v, origin's branch at %s, want a merge of %s into %s", res, pushed, theirs, ours)
	}
	w.closedNoOp(asked.ID)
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

// A request whose bead is in a state Work does not settle stops: nothing is
// pushed, closed, filed or waited on, so the request keeps the status and the
// waits it had, and what waits on it stays held until an agent settles it.
func TestWorkStopsARequestWhoseBeadItDoesNotSettle(t *testing.T) {
	for name, tc := range map[string]struct {
		reading string
		absent  bool
		change  func(l *fake.Bead)
	}{
		"its bead closed": {reading: "tk-l is closed", change: func(l *fake.Bead) {
			l.Status, l.ClosedAt = "closed", "2026-12-13T00:00:00Z"
		}},
		"its bead records no branch": {reading: "tk-l records no branch", change: func(l *fake.Bead) {
			delete(l.Metadata, "branch")
		}},
		"its bead owns a PR on the record": {reading: "tk-l owns a PR on the record", change: func(l *fake.Bead) {
			l.Assignee = ""
			l.Metadata["merge_result"], l.Metadata["merged_target"] = "pull_request_pending", "main"
		}},
		"a polecat holds its bead": {reading: "the rig's refinery does not hold tk-l: " + polecat + " works", change: func(l *fake.Bead) {
			l.Status, l.Assignee = "in_progress", polecat
		}},
		"nobody holds its bead": {reading: "the rig's refinery does not hold tk-l: the run that works tk-l works", change: func(l *fake.Bead) {
			l.Assignee = ""
		}},
		"origin carries no branch": {reading: "origin carries no integration/tk-l", absent: true, change: func(*fake.Bead) {}},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			ours := ""
			if !tc.absent {
				ours = w.commit("integration/tk-l", "main", "b.txt", "two\n")
			}
			w.commit("main", "main", "c.txt", "three\n")
			w.store.Put(fake.Bead{ID: "tk-out", Status: "closed", IssueType: "task", ClosedAt: "2026-12-12T00:00:00Z"})
			w.store.Put(fake.Bead{ID: "tk-l", Status: "open", IssueType: "task", Assignee: refinery,
				Metadata: map[string]string{"branch": "integration/tk-l", "target": "main"}})
			asked, err := w.branches().Hand("tk-l", "tk-out")
			if err != nil || asked.Outcome != branch.Requested {
				t.Fatalf("Hand = %+v, %v, want a request", asked, err)
			}
			w.store.Put(fake.Bead{ID: "tk-dependent", Status: "open", IssueType: "task",
				Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: asked.ID, Status: "open"}}})
			req := w.row(asked.ID)
			req.Status = "in_progress"
			w.store.Put(req)
			l := w.row("tk-l")
			tc.change(&l)
			w.store.Put(l)
			creates, edges := len(w.store.Creates()), len(w.store.EdgeWrites())
			res, err := w.branches(refinery).Bring(asked.ID)
			var stopped *branch.Stop
			if !errors.As(err, &stopped) || !strings.Contains(err.Error(), tc.reading) ||
				!strings.HasSuffix(err.Error(), "until an agent settles both") {
				t.Fatalf("Bring = %+v, %v, want a stop naming %q and what an agent settles", res, err, tc.reading)
			}
			after := w.row(asked.ID)
			if after.Status != "in_progress" || !slices.Equal(after.Edges, req.Edges) || after.Metadata["gc.work_outcome"] != "" {
				t.Fatalf("the request reads %+v, want it as it was: %+v", after, req)
			}
			if len(w.store.Creates()) != creates || len(w.store.EdgeWrites()) != edges || len(w.rt.Slings()) != 0 {
				t.Fatalf("creates %+v, edge writes %+v, slings %+v, want nothing filed, waited on or sent",
					w.store.Creates()[creates:], w.store.EdgeWrites()[edges:], w.rt.Slings())
			}
			if !tc.absent && w.tip("integration/tk-l") != ours {
				t.Fatalf("origin's integration/tk-l moved from %s to %s", ours, w.tip("integration/tk-l"))
			}
			if !blockedBy(w.row("tk-dependent"), asked.ID) {
				t.Fatalf("the dependent reads %+v, want it still waiting on %s", w.row("tk-dependent"), asked.ID)
			}
		})
	}
}

// A request that still waits on an open bead other than a conflict's task is
// refused, with nothing written, and stays open.
func TestWorkRefusesARequestThatStillWaits(t *testing.T) {
	w := newWorld(t)
	w.commit("integration/tk-l", "main", "b.txt", "two\n")
	w.store.Put(fake.Bead{ID: "tk-out", Status: "open", IssueType: "task"})
	w.store.Put(fake.Bead{ID: "tk-l", Status: "open", IssueType: "task", Assignee: refinery,
		Metadata: map[string]string{"branch": "integration/tk-l", "target": "main"}})
	req, err := w.branches().Hand("tk-l", "tk-out")
	if err != nil || !req.Filed {
		t.Fatalf("Hand = %+v, %v, want a request that waits on tk-out", req, err)
	}
	// A request that waits is armed to be handed to the refinery once its wait
	// lands, and assigned to nobody until then. One handed over by hand before
	// then is still refused.
	if r := w.row(req.ID); r.Assignee != "" || r.Metadata["gc.dispatch_when_ready"] != refinery || r.Metadata["gc.dispatch_when_ready_args"] != `["--no-formula"]` {
		t.Fatalf("request %s reads assignee %q and arm %q %q, want nobody's, armed to be handed to %s", req.ID, r.Assignee,
			r.Metadata["gc.dispatch_when_ready"], r.Metadata["gc.dispatch_when_ready_args"], refinery)
	}
	assigned := w.row(req.ID)
	assigned.Assignee = refinery
	w.store.Put(assigned)
	w.store.List(req.ID, "tk-out")
	w.store.Mark(req.ID)
	creates := len(w.store.Creates())
	var refused *branch.Refusal
	if res, err := w.branches(refinery).Bring(req.ID); !errors.As(err, &refused) || !strings.Contains(err.Error(), "tk-out") {
		t.Fatalf("Bring = %+v, %v, want a refusal naming tk-out", res, err)
	}
	if got := w.row(req.ID).Status; got != "open" || len(w.store.Creates()) != creates {
		t.Fatalf("%s reads %s with %d creates, want it as it was and nothing filed", req.ID, got, len(w.store.Creates())-creates)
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
// edge, written in its create. An ask that waits on exactly the beads a call
// names is found again, and a call that names other beads files one of its own
// and writes no wait onto the one that stands, which its run may have taken. A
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
	second, err := w.branches().Hand("tk-l")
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

// A caller is never handed a request that read the target before it asked. A
// second caller that asks while the first request is pushing an older tip gets
// a request of its own, which stays open once the first closes, and closes
// only once the branch holds the tip the second caller asked at.
func TestHandFilesARequestOfItsOwnForACallerThatAsksLater(t *testing.T) {
	w := newWorld(t)
	w.commit("integration/tk-l", "main", "b.txt", "two\n")
	w.commit("main", "main", "c.txt", "three\n")
	first := w.request()
	push := w.rt.OnScript
	var second branch.Result
	latest := ""
	w.rt.OnScript = func(c gfake.Call) gascity.Result {
		if c.Name == "branch-push.sh" && latest == "" {
			latest = w.commit("main", "main", "d.txt", "four\n")
			var err error
			if second, err = w.branches().Hand("tk-l"); err != nil {
				t.Errorf("Hand while %s pushes = %v", first, err)
			}
		}
		return push(c)
	}
	res, err := w.branches(refinery).Bring(first)
	if err != nil || res.Outcome != branch.Merged {
		t.Fatalf("Bring = %+v, %v, want the merge pushed", res, err)
	}
	w.closedNoOp(first)
	if !second.Filed || second.ID == first || w.row(second.ID).Status == "closed" {
		t.Fatalf("the second caller got %+v, want a request of its own, open while %s closed", second, first)
	}
	if w.holds("integration/tk-l", latest) {
		t.Fatalf("integration/tk-l holds %s already, so the case shows nothing", latest)
	}
	again, err := w.branches(refinery).Bring(second.ID)
	if err != nil || again.Outcome != branch.Merged || again.Tip != latest || !w.holds("integration/tk-l", latest) {
		t.Fatalf("Bring the second = %+v, %v, want integration/tk-l to hold main at %s", again, err, latest)
	}
	w.closedNoOp(second.ID)
}

// holds reports whether origin's branch holds commit.
func (w *world) holds(branch, commit string) bool {
	return exec.Command("git", "-C", w.origin, "merge-base", "--is-ancestor", commit, "refs/heads/"+branch).Run() == nil
}

// An ask found closed answers the call only when the branch holds the tip it
// names. One that closed with the branch behind, such as one its run declined,
// is refused, naming it, with nothing filed, and once the branch holds that tip
// the call reads current.
func TestHandRefusesAClosedAskWhoseTipTheBranchLacks(t *testing.T) {
	w := newWorld(t)
	w.commit("polecat/tk-pr", "main", "b.txt", "two\n")
	tip := w.commit("main", "main", "c.txt", "three\n")
	w.store.Put(fake.Bead{ID: "tk-pr", Status: "blocked", IssueType: "task", Metadata: map[string]string{
		"merge_result": "pull_request_pending", "branch": "polecat/tk-pr", "merged_target": "main"}})
	asked, err := w.branches().Hand("tk-pr")
	if err != nil || !asked.Filed {
		t.Fatalf("Hand = %+v, %v, want an ask filed", asked, err)
	}
	a := w.row(asked.ID)
	a.Status, a.ClosedAt = "closed", "2026-12-13T00:00:00Z"
	a.Metadata["gc.work_outcome"] = "no-op"
	w.store.Put(a)
	creates := len(w.store.Creates())
	var refused *branch.Refusal
	if res, err := w.branches().Hand("tk-pr"); !errors.As(err, &refused) || !strings.Contains(err.Error(), asked.ID) {
		t.Fatalf("Hand with %s closed and the branch behind = %+v, %v, want a refusal naming it", asked.ID, res, err)
	}
	git(t, w.author, "fetch", "-q", "origin")
	git(t, w.author, "checkout", "-q", "-B", "polecat/tk-pr", "origin/polecat/tk-pr")
	git(t, w.author, "merge", "-q", "--no-edit", "origin/main")
	git(t, w.author, "push", "-q", "origin", "polecat/tk-pr")
	res, err := w.branches().Hand("tk-pr")
	if err != nil || res.Outcome != branch.Current || res.ID != asked.ID || res.Filed || res.Tip != tip {
		t.Fatalf("Hand once the branch holds %s = %+v, %v, want current on %s", tip, res, err, asked.ID)
	}
	if len(w.store.Creates()) != creates {
		t.Fatalf("creates %+v, want none", w.store.Creates()[creates:])
	}
}

// The rig a call acts in is the one whose prefix begins the bead's id, so a
// caller with no GC_RIG, or one that names another rig, files the request to
// the refinery of the bead's rig.
func TestHandFilesARequestToTheRefineryOfTheBeadsRig(t *testing.T) {
	w := newWorld(t)
	other := filepath.Join(t.TempDir(), "other")
	git(t, w.author, "clone", "-q", w.origin, other)
	w.rt.RigList = append(w.rt.RigList, gascity.Rig{Name: "other", Prefix: "ot", Path: other})
	w.store.Put(fake.Bead{ID: "ot-l", Status: "open", IssueType: "task", Assignee: "other/gc-toolkit.refinery",
		Metadata: map[string]string{"branch": "integration/ot-l", "target": "main"}})
	for _, rig := range []string{"", "rig"} {
		t.Setenv("GC_RIG", rig)
		b := w.branches()
		b.Dir = other
		res, err := b.Hand("ot-l")
		if err != nil || res.Outcome != branch.Requested || w.row(res.ID).Assignee != "other/gc-toolkit.refinery" {
			t.Fatalf("Hand with GC_RIG %q = %+v, %v, want a request to rig other's refinery", rig, res, err)
		}
	}
}

// A call that hands a branch or works a request reads the branch and its
// target from the checkout's origin, so a checkout of another repository is
// refused, with nothing filed or pushed, though its origin carries a branch of
// the target's name.
func TestBringRefusesACheckoutOfAnotherRepository(t *testing.T) {
	w := newWorld(t)
	ours := w.commit("integration/tk-l", "main", "b.txt", "two\n")
	w.commit("main", "main", "c.txt", "three\n")
	w.store.Put(fake.Bead{ID: "tk-pr", Status: "blocked", IssueType: "task", Metadata: map[string]string{
		"merge_result": "pull_request_pending", "branch": "polecat/tk-pr", "merged_target": "main"}})
	req := w.request()
	creates := len(w.store.Creates())
	elsewhere := t.TempDir()
	git(t, elsewhere, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(elsewhere, "x.txt"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, elsewhere, "add", "-A")
	git(t, elsewhere, "commit", "-q", "-m", "x")
	git(t, elsewhere, "remote", "add", "origin", elsewhere)
	var refused *branch.Refusal
	for name, call := range map[string]func(*branch.Branches) (branch.Result, error){
		"an ask":      func(b *branch.Branches) (branch.Result, error) { return b.Hand("tk-pr") },
		"a request":   func(b *branch.Branches) (branch.Result, error) { return b.Hand("tk-l") },
		"working one": func(b *branch.Branches) (branch.Result, error) { return b.Bring(req) },
	} {
		b := w.branches(refinery)
		b.Dir = elsewhere
		if res, err := call(b); !errors.As(err, &refused) || !strings.Contains(err.Error(), "no checkout of rig rig") {
			t.Fatalf("%s from another repository = %+v, %v, want a refusal", name, res, err)
		}
	}
	if len(w.store.Creates()) != creates || w.row(req).Status != "open" || w.tip("integration/tk-l") != ours {
		t.Fatalf("a refused call filed %+v, left %s %s or moved integration/tk-l", w.store.Creates()[creates:], req, w.row(req).Status)
	}
}
