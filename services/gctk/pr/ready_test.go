package pr_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/feedback"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gh"
	ghfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gh/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/listing"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/prstatus"
	"github.com/zookanalytics/gc-toolkit/services/gctk/review"
)

// Each test starts from a PR the evaluator reads ready, and changes the one
// condition it is about. The store and GitHub are the adapters' fakes, and the
// definition of feedback is a test double that reads every post as feedback
// unless a test names it, since the definition itself is pr-post.sh's and the
// feedback adapter's own tests run it. Every answer is FromStore's, over the
// read the one-PR update made of the fake GitHub in full and saved on the bead,
// as the PR watch's pass and a merge's re-read save it.

const (
	bead   = "tk-1"
	repo   = "acme/widgets"
	prURL  = "https://github.com/acme/widgets/pull/7"
	head   = "1111111111111111111111111111111111111111"
	other  = "2222222222222222222222222222222222222222"
	branch = "polecat/tk-1"
	self   = "zook-bot"
)

// rule is the definition of feedback as a test sets it: every post is feedback
// unless notFeedback names it or the login the read runs as made it carrying
// the city's mark, as gc_city_own reads the city's own post, an inline comment
// a dismissal retired is none, and a post that carries the city's EYES or
// THUMBS_UP is taken.
type rule struct {
	notFeedback map[int64]bool
	awaits      map[string]bool
	err         error
}

// untaken reports whether the post id, which author made with body and which
// carries reactions, is feedback the city has not taken, as the login self
// reads it.
func (r *rule) untaken(self string, id int64, author, body string, reactions []string) bool {
	own := author == self && strings.Contains(body, cityMark)
	return !own && !r.notFeedback[id] && !slices.Contains(reactions, "EYES") && !slices.Contains(reactions, "THUMBS_UP")
}

func (r *rule) Untaken(self, _ string, reviews []feedback.Review, inline, convo []feedback.Comment) (feedback.Untaken, error) {
	var out feedback.Untaken
	for _, v := range reviews {
		if r.untaken(self, v.ID, v.Author, v.Body, v.Reactions) {
			out.Reviews = append(out.Reviews, v.ID)
		}
	}
	for _, c := range inline {
		if (c.Review == nil || c.Review.State != "DISMISSED") && r.untaken(self, c.ID, c.Author, c.Body, c.Reactions) {
			out.Inline = append(out.Inline, c.ID)
		}
	}
	for _, c := range convo {
		if r.untaken(self, c.ID, c.Author, c.Body, c.Reactions) {
			out.Conversation = append(out.Conversation, c.ID)
		}
	}
	return out, r.err
}

// Awaiting names each thread awaits marks, unless the city's THUMBS_UP is on
// one of its comments, which answers it as gc_thread_awaits_answer reads it.
func (r *rule) Awaiting(_, _ string, ts []feedback.Thread) ([]string, error) {
	var out []string
	for _, t := range ts {
		handled := slices.ContainsFunc(t.Comments, func(c feedback.Comment) bool {
			return slices.Contains(c.Reactions, "THUMBS_UP")
		})
		if r.awaits[t.ID] && !handled {
			out = append(out, t.ID)
		}
	}
	return out, r.err
}

// world is one bead on the pending record and its PR on GitHub.
type world struct {
	store    *fake.Store
	github   *ghfake.GitHub
	rule     *rule
	pr       *ghfake.PR
	md       map[string]string
	edges    []gcbd.Edge
	others   []fake.Bead
	assignee string
}

func approve(id int64, login, at string) gh.Review {
	return gh.Review{ID: id, State: "APPROVED", Author: login, AuthorCanPush: true, SubmittedAt: at}
}

func run(name, status, conclusion string) gh.CheckRun {
	return gh.CheckRun{Name: name, Status: status, Conclusion: conclusion, Required: true}
}

func passed(name string) gh.CheckRun { return run(name, "COMPLETED", "SUCCESS") }

// ready is a PR every condition holds for: approved by an account that can
// push, its required checks passed at the head the refinery validated, the
// review loop's result passed there, and nothing else holding it.
func ready() *world {
	p := &ghfake.PR{
		Facts: gh.PullRequest{Number: 7, URL: prURL, State: "OPEN", HeadRefName: branch, HeadRefOid: head,
			BaseRefName: "main", MergeStateStatus: "CLEAN", Repository: repo},
		Reviews: []gh.Review{approve(100, "operator", "2026-11-12T01:00:00Z")},
		Suites: map[string][]gh.CheckSuite{head: {
			{ID: 1, Runs: []gh.CheckRun{passed("test"), passed("test-macos"),
				{Name: "size", Status: "COMPLETED", Conclusion: "FAILURE"}}},
		}},
	}
	g := ghfake.New(self)
	g.Put(p)
	// Each account the tests post as can write to the repository, as GitHub
	// states its permission there, so the take files each one's post as an
	// ask.
	g.Repos = map[string]*ghfake.Repo{repo: {Permissions: map[string]string{self: "write", "operator": "admin",
		"reviewer": "write", "visitor": "write", "maintainer": "write", "another": "write", "passerby": "write"}}}
	s := fake.New()
	s.IDPrefix = "tk"
	return &world{
		store: s, github: g, pr: p,
		rule: &rule{notFeedback: map[int64]bool{}, awaits: map[string]bool{}},
		md: map[string]string{
			"merge_result": "pull_request_pending", "pr_url": prURL, "pr_number": "7", "pr_repo": repo,
			"pr_head_sha": head, "merged_target": "main", "branch": branch,
			"review_results": `[{"head":"` + head + `","target":"main","passed":true}]`,
		},
	}
}

// put writes the world's bead with md as its metadata, and the other beads.
func (w *world) put(md map[string]string) {
	w.store.Put(fake.Bead{ID: bead, Title: "the work", Status: "blocked", Assignee: w.assignee, Metadata: md, Edges: w.edges})
	for _, b := range w.others {
		w.store.Put(b)
	}
}

// saveRead is read, GitHub's side of a PR at one head, in the four parts of the
// saved read, each read at the read's instant with no signs.
func saveRead(read *pr.GitHubRead) *pr.SavedRead {
	return &pr.SavedRead{
		PR: &pr.SavedPR{ReadAt: read.ReadAt, URL: read.URL, Number: read.Number, Repository: read.Repository,
			HeadBranch: read.HeadBranch, Base: read.Base, Head: read.Head, State: read.State, Draft: read.Draft,
			MergeState: read.MergeState},
		Checks: &pr.SavedChecks{ReadAt: read.ReadAt, Head: read.Head, Runs: read.Checks},
		Conversation: &pr.SavedConversation{ReadAt: read.ReadAt, Since: read.Since, Approvers: read.Approvers,
			Requesters: read.Requesters, Untaken: read.Untaken, Awaiting: read.Awaiting, Unresolved: []string{}},
		Labels: &pr.SavedLabels{ReadAt: read.ReadAt, Names: []string{}},
	}
}

// fromStore asks FromStore over the world's bead carrying md, and fails if it
// reads GitHub.
func (w *world) fromStore(t *testing.T, md map[string]string) pr.Answer {
	t.Helper()
	w.put(md)
	before := len(w.github.Reads())
	ans, err := pr.FromStore(ledger.New(w.store), bead)
	if err != nil {
		t.Fatalf("FromStore: %v", err)
	}
	if reads := w.github.Reads()[before:]; len(reads) > 0 {
		t.Fatalf("FromStore read GitHub: %v", reads)
	}
	return ans
}

// answer is FromStore's answer over the world once the one-PR update has read
// its PR in full and saved it on the bead. A bead that owns no PR at the URL,
// as a record that names another, gets no read saved.
func (w *world) answer(t *testing.T) pr.Answer {
	t.Helper()
	w.put(w.md)
	watch := pr.Watcher{Ledger: ledger.New(w.store), Dir: t.TempDir(), GitHub: func(string) pr.Watch { return w.github },
		Feedback: func() (pr.Feedback, error) { return w.rule, nil }, Wait: 5 * time.Second}
	if done, err := watch.Reread(prURL); err != nil && done.Action != pr.ActUnowned {
		t.Fatalf("the one-PR update's read: %v", err)
	}
	row, _ := w.store.Row(bead)
	return w.fromStore(t, row.Metadata)
}

func kinds(a pr.Answer) []pr.Kind {
	var out []pr.Kind
	for _, c := range a.Conditions {
		out = append(out, c.Kind)
	}
	return out
}

// only fails unless the answer is not ready, for exactly the kinds named.
func only(t *testing.T, a pr.Answer, want ...pr.Kind) {
	t.Helper()
	if a.Ready || !reflect.DeepEqual(kinds(a), want) {
		t.Fatalf("ready=%v conditions=%+v, want not ready for %v", a.Ready, a.Conditions, want)
	}
}

func isReady(t *testing.T, a pr.Answer) {
	t.Helper()
	if !a.Ready || len(a.Conditions) != 0 {
		t.Fatalf("ready=%v conditions=%+v, want ready", a.Ready, a.Conditions)
	}
	if a.Head != head || a.Target != "main" {
		t.Fatalf("judged head %q target %q, want %q into main", a.Head, a.Target, head)
	}
}

func TestReadyAnswersWithTheHeadAndTargetItJudged(t *testing.T) {
	a := ready().answer(t)
	isReady(t, a)
	raw, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"conditions":[]`) {
		t.Fatalf("a ready answer encodes as %s, want its conditions an empty array", raw)
	}
}

func TestApproval(t *testing.T) {
	cases := []struct {
		name    string
		reviews []gh.Review
		want    []pr.Kind
	}{
		{"an approval from the city's account counts like any other account's",
			[]gh.Review{approve(100, self, "2026-11-12T01:00:00Z")}, nil},
		{"an approval from an account that cannot push counts for nothing",
			[]gh.Review{{ID: 100, State: "APPROVED", Author: "visitor", SubmittedAt: "2026-11-12T01:00:00Z"}},
			[]pr.Kind{pr.KindApproval}},
		{"a request for changes from an account that cannot push holds nothing",
			[]gh.Review{approve(100, "operator", "2026-11-12T01:00:00Z"),
				{ID: 101, State: "CHANGES_REQUESTED", Author: "visitor", SubmittedAt: "2026-11-12T02:00:00Z"}},
			nil},
		{"an approval followed by a review that only comments still counts",
			[]gh.Review{approve(100, "operator", "2026-11-12T01:00:00Z"),
				{ID: 101, State: "COMMENTED", Author: "operator", AuthorCanPush: true, SubmittedAt: "2026-11-12T02:00:00Z"}},
			nil},
		{"a dismissed approval counts for nothing",
			[]gh.Review{{ID: 100, State: "DISMISSED", Author: "operator", AuthorCanPush: true, SubmittedAt: "2026-11-12T01:00:00Z"}},
			[]pr.Kind{pr.KindApproval}},
		{"a request for changes after the same account's approval stands",
			[]gh.Review{approve(100, "operator", "2026-11-12T01:00:00Z"),
				{ID: 101, State: "CHANGES_REQUESTED", Author: "operator", AuthorCanPush: true, SubmittedAt: "2026-11-12T02:00:00Z"}},
			[]pr.Kind{pr.KindApproval, pr.KindChangesRequested}},
		{"an approval given before the same account's request for changes that was dismissed does not stand",
			[]gh.Review{approve(100, "operator", "2026-11-12T01:00:00Z"),
				{ID: 101, State: "DISMISSED", Author: "operator", AuthorCanPush: true, SubmittedAt: "2026-11-12T02:00:00Z"}},
			[]pr.Kind{pr.KindApproval}},
		{"…and an approval given after the dismissed request counts",
			[]gh.Review{approve(100, "operator", "2026-11-12T01:00:00Z"),
				{ID: 101, State: "DISMISSED", Author: "operator", AuthorCanPush: true, SubmittedAt: "2026-11-12T02:00:00Z"},
				approve(102, "operator", "2026-11-12T03:00:00Z")},
			nil},
		{"a dismissed request for changes holds nothing",
			[]gh.Review{approve(100, "maintainer", "2026-11-12T01:00:00Z"),
				{ID: 101, State: "DISMISSED", Author: "operator", AuthorCanPush: true, SubmittedAt: "2026-11-12T02:00:00Z"}},
			nil},
		{"a request for changes stays superseded once the same account's later approval is dismissed",
			[]gh.Review{{ID: 100, State: "CHANGES_REQUESTED", Author: "operator", AuthorCanPush: true, SubmittedAt: "2026-11-12T01:00:00Z"},
				{ID: 101, State: "DISMISSED", Author: "operator", AuthorCanPush: true, SubmittedAt: "2026-11-12T02:00:00Z"}},
			[]pr.Kind{pr.KindApproval}},
		{"an approval after the same account's request for changes lifts it",
			[]gh.Review{{ID: 100, State: "CHANGES_REQUESTED", Author: "operator", AuthorCanPush: true, SubmittedAt: "2026-11-12T01:00:00Z"},
				approve(101, "operator", "2026-11-12T02:00:00Z")},
			nil},
		{"one account's request for changes holds the PR beside another's approval",
			[]gh.Review{approve(100, "operator", "2026-11-12T01:00:00Z"),
				{ID: 101, State: "CHANGES_REQUESTED", Author: "maintainer", AuthorCanPush: true, SubmittedAt: "2026-11-12T02:00:00Z"}},
			[]pr.Kind{pr.KindChangesRequested}},
		{"no review at all leaves no approval",
			nil, []pr.Kind{pr.KindApproval}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := ready()
			w.pr.Reviews = c.reviews
			a := w.answer(t)
			if c.want == nil {
				isReady(t, a)
				return
			}
			only(t, a, c.want...)
		})
	}
}

// A review result counts only at the PR's live head and target, and the answer
// carries the one it found there, passed or not, which prstatus reads to tell a
// closed run that recorded a result from one that ended without one.
func TestReviewResultCountsOnlyAtTheLiveHeadAndTarget(t *testing.T) {
	carries := func(t *testing.T, a pr.Answer, want *review.Result) {
		t.Helper()
		if !reflect.DeepEqual(a.ReviewResult, want) {
			t.Fatalf("the answer carries the review result %+v, want %+v", a.ReviewResult, want)
		}
	}
	cases := map[string]struct {
		results string
		want    *review.Result
	}{
		"a result for another head": {`[{"head":"` + other + `","target":"main","passed":true}]`, nil},
		"a result for another base": {`[{"head":"` + head + `","target":"release","passed":true}]`, nil},
		"a result that did not pass": {`[{"head":"` + head + `","target":"main","passed":false,"run":"tk-run1"}]`,
			&review.Result{Head: head, Target: "main", Run: "tk-run1"}},
		"no result": {``, nil},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			w := ready()
			if c.results == "" {
				delete(w.md, "review_results")
			} else {
				w.md["review_results"] = c.results
			}
			a := w.answer(t)
			only(t, a, pr.KindReview)
			carries(t, a, c.want)
		})
	}
	t.Run("a branch taken back to a head the loop judged finds that head's result again", func(t *testing.T) {
		w := ready()
		w.md["review_results"] = `[{"head":"` + head + `","target":"main","passed":true},{"head":"` + other + `","target":"main","passed":false}]`
		a := w.answer(t)
		isReady(t, a)
		carries(t, a, &review.Result{Head: head, Target: "main", Passed: true})
	})
	t.Run("an answer that judged no head carries no result", func(t *testing.T) {
		const failed = `[{"head":"` + head + `","target":"main","passed":false,"run":"tk-run1"}]`
		w := ready()
		w.md["review_results"] = failed
		a := w.fromStore(t, w.md)
		only(t, a, pr.KindGitHubUnread)
		carries(t, a, nil)
		w = ready()
		w.md["review_results"] = failed
		delete(w.md, "branch")
		a = w.answer(t)
		only(t, a, pr.KindRecord)
		carries(t, a, nil)
	})
}

// The head the store holds for a PR open at a head the refinery has not
// validated is the one the landing order found there, so a read at that head
// is GitHub's side of the PR, and holds it for its head.
func TestHeadOtherThanTheValidatedOne(t *testing.T) {
	w := ready()
	w.pr.Facts.HeadRefOid = other
	w.pr.Suites[other] = w.pr.Suites[head]
	w.md["review_results"] = `[{"head":"` + other + `","target":"main","passed":true}]`
	w.md["merge_result"] = "pull_request_head_changed"
	w.md["observed_pr_head_sha"] = other
	a := w.answer(t)
	only(t, a, pr.KindHead)
	if a.Head != other {
		t.Fatalf("judged head %q, want the live head %q", a.Head, other)
	}
}

// On a pending record the store holds the validated head, so GitHub's side of
// a PR found at another head is not read at the store's head: the rule names
// that alone, judges no head, and keeps the store's conditions.
func TestAPendingRecordsPRFoundAtAnotherHeadReadsAsUnread(t *testing.T) {
	w := ready()
	w.pr.Facts.HeadRefOid = other
	w.md["merge_hold"] = "true"
	a := w.answer(t)
	only(t, a, pr.KindGitHubUnread, pr.KindHold)
	if a.Head != "" || a.Target != "" {
		t.Fatalf("judged head %q into %q, want none for a side of GitHub's that is unread", a.Head, a.Target)
	}
	if d := a.Conditions[0].Detail; !strings.Contains(d, head) || !strings.Contains(d, other) {
		t.Fatalf("the condition %q names neither the head the store holds nor the one read", d)
	}
}

func TestEachMergeState(t *testing.T) {
	for _, state := range []string{"BEHIND", "BLOCKED", "DIRTY", "DRAFT", "HAS_HOOKS", "UNKNOWN"} {
		t.Run(state, func(t *testing.T) {
			w := ready()
			w.pr.Facts.MergeStateStatus = state
			a := w.answer(t)
			only(t, a, pr.KindMergeState)
			if a.Conditions[0].Value != state {
				t.Fatalf("value %q, want %q", a.Conditions[0].Value, state)
			}
		})
	}
	t.Run("CLEAN", func(t *testing.T) { isReady(t, ready().answer(t)) })
	// UNSTABLE says a check the base does not require is not passing. Each
	// required check is the evaluator's own read, so that is what holds.
	t.Run("UNSTABLE, every required check passed", func(t *testing.T) {
		w := ready()
		w.pr.Facts.MergeStateStatus = "UNSTABLE"
		isReady(t, w.answer(t))
	})
	t.Run("UNSTABLE, a required check failed", func(t *testing.T) {
		w := ready()
		w.pr.Facts.MergeStateStatus = "UNSTABLE"
		w.pr.Suites[head] = []gh.CheckSuite{{ID: 1, Runs: []gh.CheckRun{run("test", "COMPLETED", "FAILURE"), passed("test-macos")}}}
		only(t, w.answer(t), pr.KindCheckFailed)
	})
}

func TestRequiredChecks(t *testing.T) {
	skip := func(name string) gh.CheckRun { return run(name, "COMPLETED", "SKIPPED") }
	suite := func(id int64, runs ...gh.CheckRun) gh.CheckSuite {
		return gh.CheckSuite{ID: id, Runs: append(runs, passed("test-macos"))}
	}
	cases := []struct {
		name   string
		suites []gh.CheckSuite
		want   []pr.Kind
	}{
		// A suite's creation time is not read, so the order in which GitHub
		// created the suites changes nothing: only the results they hold do.
		{"only skips, from a suite created before the last ready-for-review event",
			[]gh.CheckSuite{suite(1, skip("test"))}, []pr.Kind{pr.KindCheckNotRun}},
		{"only skips, from suites created before the ready event and after it",
			[]gh.CheckSuite{suite(1, skip("test")), suite(2, skip("test"))}, []pr.Kind{pr.KindCheckNotRun}},
		{"only skips, from suites created in the same second as the ready event",
			[]gh.CheckSuite{suite(1, skip("test")), suite(2, skip("test")), suite(3, skip("test"))}, []pr.Kind{pr.KindCheckNotRun}},
		{"only skips until a run reports, which passes the check",
			[]gh.CheckSuite{suite(1, skip("test")), suite(2, passed("test"))}, nil},
		{"a ready run a draft push's later run cancelled holds the PR",
			[]gh.CheckSuite{suite(1, run("test", "COMPLETED", "CANCELLED")), suite(2, skip("test"))}, []pr.Kind{pr.KindCheckNotRun}},
		{"until a re-run of the cancelled run reports, in its own suite",
			[]gh.CheckSuite{suite(1, passed("test")), suite(2, skip("test"))}, nil},
		{"a failed result beside a passed one holds the PR",
			[]gh.CheckSuite{suite(1, passed("test")), suite(2, run("test", "COMPLETED", "FAILURE"))}, []pr.Kind{pr.KindCheckFailed}},
		{"a result a draft's run produced by running counts",
			[]gh.CheckSuite{suite(1, passed("test"))}, nil},
		{"a re-run's result stands over the attempt it re-ran",
			[]gh.CheckSuite{suite(1, passed("test"))}, nil},
		{"a neutral result counts",
			[]gh.CheckSuite{suite(1, run("test", "COMPLETED", "NEUTRAL"))}, nil},
		{"a run still going holds the PR",
			[]gh.CheckSuite{suite(1, run("test", "IN_PROGRESS", ""))}, []pr.Kind{pr.KindCheckPending}},
		{"a check the PR does not require holds nothing",
			[]gh.CheckSuite{suite(1, passed("test"), gh.CheckRun{Name: "lint", Status: "COMPLETED", Conclusion: "FAILURE"})}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := ready()
			w.pr.Suites[head] = c.suites
			a := w.answer(t)
			if c.want == nil {
				isReady(t, a)
				return
			}
			only(t, a, c.want...)
		})
	}
	t.Run("a passing required commit status is left to the merge state", func(t *testing.T) {
		// A required commit status has no check suite, so the merge state
		// carries it: CLEAN once it passes.
		w := ready()
		w.pr.Suites[head] = []gh.CheckSuite{suite(1, passed("test"))}
		isReady(t, w.answer(t))
	})
}

// notRunAtReady is the check suites GitHub held at the head of one of this
// repository's PRs, as its checks query answered and the gh adapter decodes
// them. The head was pushed while the PR was a draft, so the jobs a draft
// skips, the required lint, test and test-macos among them, skipped there. The
// PR conflicted with its target when it was marked ready, so GitHub started no
// other run at the head, and the claude app's suite never started a check run.
func notRunAtReady() []gh.CheckSuite {
	const runs = "https://github.com/zookanalytics/gc-toolkit/actions/runs/"
	skipped := func(name string, required bool, url string) gh.CheckRun {
		return gh.CheckRun{Name: name, Status: "COMPLETED", Conclusion: "SKIPPED", Required: required, URL: runs + url}
	}
	return []gh.CheckSuite{
		{ID: 125146207180, Status: "QUEUED", CreatedAt: "2026-11-29T12:40:29Z", AppID: 1236702, App: "claude"},
		{ID: 125146225507, Status: "COMPLETED", CreatedAt: "2026-11-29T12:40:33Z", AppID: 15368, App: "github-actions",
			Runs: []gh.CheckRun{skipped("test-macos", true, "46263512888/job/141348233561"),
				skipped("test", true, "46263512888/job/141348278300")}},
		{ID: 125146225558, Status: "COMPLETED", CreatedAt: "2026-11-29T12:40:33Z", AppID: 15368, App: "github-actions",
			Runs: []gh.CheckRun{{Name: "Start the size check", Status: "COMPLETED", Conclusion: "SUCCESS",
				URL: runs + "46263512905/job/141348232411"}}},
		{ID: 125146225632, Status: "COMPLETED", CreatedAt: "2026-11-29T12:40:33Z", AppID: 15368, App: "github-actions",
			Runs: []gh.CheckRun{skipped("lint", true, "46263512934/job/141348233715")}},
		{ID: 125146225836, Status: "COMPLETED", CreatedAt: "2026-11-29T12:40:33Z", AppID: 15368, App: "github-actions",
			Runs: []gh.CheckRun{skipped("govulncheck", false, "46263513028/job/141348234537")}},
	}
}

// A PR whose review passed while it conflicted with its target holds only the
// skips of its draft at its head, since GitHub starts no run on a PR that
// conflicts. With no approval standing it waits on a person's review, as its
// label and its own status say, because the city brings a conflicting branch
// current, which runs its checks, only once a person approves it. Approved,
// that bring-current is the city's move, so it reads merging on its label and
// working in its own right. One GitHub reads as mergeable is the city's too.
func TestAReviewedPRThatConflictsAndHasNotRunItsChecksWaitsOnItsReview(t *testing.T) {
	notRun := []pr.Kind{pr.KindCheckNotRun, pr.KindCheckNotRun, pr.KindCheckNotRun}
	for _, c := range []struct {
		name       string
		reviews    []gh.Review
		mergeState string
		kinds      []pr.Kind
		label      []string
		own        prstatus.State
	}{
		{"unapproved", nil, "DIRTY",
			slices.Concat([]pr.Kind{pr.KindMergeState}, notRun, []pr.Kind{pr.KindApproval}),
			[]string{"status: needs-review"}, prstatus.NeedsReview},
		{"its request for changes standing", []gh.Review{{ID: 101, State: "CHANGES_REQUESTED", Author: "operator",
			AuthorCanPush: true, SubmittedAt: "2026-11-30T01:00:00Z"}}, "DIRTY",
			slices.Concat([]pr.Kind{pr.KindMergeState}, notRun, []pr.Kind{pr.KindApproval, pr.KindChangesRequested}),
			[]string{"status: needs-review"}, prstatus.NeedsReview},
		{"approved", []gh.Review{approve(100, "operator", "2026-11-30T01:00:00Z")}, "DIRTY",
			slices.Concat([]pr.Kind{pr.KindMergeState}, notRun),
			[]string{"status: merging"}, prstatus.Working},
		{"unapproved and mergeable", nil, "BLOCKED",
			slices.Concat([]pr.Kind{pr.KindMergeState}, notRun, []pr.Kind{pr.KindApproval}),
			[]string{"status: working"}, prstatus.Working},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := ready()
			w.pr.Reviews = c.reviews
			w.pr.Facts.MergeStateStatus = c.mergeState
			w.pr.Suites[head] = notRunAtReady()
			only(t, w.answer(t), c.kinds...)
			ls, err := listing.Over(ledger.New(w.store))
			if err != nil {
				t.Fatal(err)
			}
			labels, failed := ls.PRLabels([]string{bead})
			if err := failed[bead]; err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(labels[bead], c.label) {
				t.Errorf("the PR is labeled %v, want %v", labels[bead], c.label)
			}
			own, failed := ls.PROwn([]string{bead})
			if err := failed[bead]; err != nil {
				t.Fatal(err)
			}
			if own[bead] != c.own {
				t.Errorf("the PR reads %s in its own right, want %s", own[bead], c.own)
			}
		})
	}
}

func TestOpenDraftAndTheRecordsIdentity(t *testing.T) {
	cases := []struct {
		name   string
		change func(*world)
		want   []pr.Kind
	}{
		{"a merged PR", func(w *world) { w.pr.Facts.State = "MERGED" }, []pr.Kind{pr.KindOpen}},
		{"a closed PR", func(w *world) { w.pr.Facts.State = "CLOSED" }, []pr.Kind{pr.KindOpen}},
		{"a draft", func(w *world) { w.pr.Facts.IsDraft = true }, []pr.Kind{pr.KindDraft}},
		{"another base", func(w *world) {
			w.pr.Facts.BaseRefName = "release"
			w.md["review_results"] = `[{"head":"` + head + `","target":"release","passed":true}]`
		}, []pr.Kind{pr.KindRecord}},
		{"another head branch", func(w *world) { w.pr.Facts.HeadRefName = "polecat/tk-2" }, []pr.Kind{pr.KindRecord}},
		{"another URL", func(w *world) { w.pr.Facts.URL = "https://github.com/acme/other/pull/7" }, []pr.Kind{pr.KindRecord}},
		{"the repository in another case", func(w *world) { w.pr.Facts.Repository = "Acme/Widgets" }, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := ready()
			c.change(w)
			a := w.answer(t)
			if c.want == nil {
				isReady(t, a)
				return
			}
			only(t, a, c.want...)
		})
	}
}

func TestAnIncompleteRecordIsNotReady(t *testing.T) {
	for _, key := range []string{"pr_head_sha", "merged_target", "pr_url", "pr_number", "pr_repo", "branch", "merge_result"} {
		t.Run(key, func(t *testing.T) {
			w := ready()
			delete(w.md, key)
			only(t, w.answer(t), pr.KindRecord)
		})
	}
	t.Run("a URL that names another number", func(t *testing.T) {
		w := ready()
		w.md["pr_url"] = "https://github.com/acme/widgets/pull/8"
		only(t, w.answer(t), pr.KindRecord)
	})
	// The landing order reads such a head as a record that no longer names its
	// PR, and the evaluator shares its reading of a whole record.
	t.Run("a validated head that is no full commit id", func(t *testing.T) {
		w := ready()
		w.md["pr_head_sha"] = "abc1234"
		only(t, w.answer(t), pr.KindRecord)
	})
}

func TestTheBeadsOwnWaitsAndHolds(t *testing.T) {
	t.Run("a wait of the bead's own holds the PR", func(t *testing.T) {
		w := ready()
		w.others = []fake.Bead{{ID: "tk-fix", Title: "fix the review's point", Status: "open"}}
		w.edges = []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "tk-fix", Status: "open"}}
		w.store.List(bead, "tk-fix")
		w.store.Mark(bead)
		a := w.answer(t)
		only(t, a, pr.KindWait)
		if a.Conditions[0].ID != "tk-fix" {
			t.Fatalf("the wait names %q, want tk-fix", a.Conditions[0].ID)
		}
	})
	t.Run("a wait that landed holds nothing", func(t *testing.T) {
		w := ready()
		w.others = []fake.Bead{{ID: "tk-fix", Status: "closed", ClosedAt: "2026-11-12T01:00:00Z"}}
		w.edges = []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "tk-fix", Status: "closed"}}
		isReady(t, w.answer(t))
	})
	t.Run("an open bead whose anchor_bead names the bead holds the PR only through its edge", func(t *testing.T) {
		child := fake.Bead{ID: "tk-child", Title: "rework", Status: "open", Metadata: map[string]string{"anchor_bead": bead}}
		w := ready()
		w.others = []fake.Bead{child}
		isReady(t, w.answer(t))

		w = ready()
		w.others = []fake.Bead{child}
		w.edges = []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "tk-child", Status: "open"}}
		w.store.List(bead, "tk-child")
		w.store.Mark(bead)
		a := w.answer(t)
		only(t, a, pr.KindWait)
		if a.Conditions[0].ID != "tk-child" {
			t.Fatalf("the wait names %q, want tk-child", a.Conditions[0].ID)
		}
	})
	for _, key := range []string{"merge_hold", "rebase_hold"} {
		t.Run(key, func(t *testing.T) {
			w := ready()
			w.md[key] = "true"
			only(t, w.answer(t), pr.KindHold)
			w = ready()
			w.md[key] = "false"
			isReady(t, w.answer(t))
		})
	}
	t.Run("the blocked status the record writes is no wait", func(t *testing.T) {
		isReady(t, ready().answer(t))
	})
	t.Run("a bead someone is assigned is theirs while they work it", func(t *testing.T) {
		w := ready()
		w.assignee = "rig/gc-toolkit.polecat-1"
		a := w.answer(t)
		only(t, a, pr.KindAssigned)
		if c := a.Conditions[0]; c.Value != w.assignee || !strings.Contains(c.Detail, w.assignee) {
			t.Fatalf("the condition %+v does not name who works the bead", c)
		}
	})
}

// A failed required check whose one wait is a bead that waits on work of its
// own first reads waiting-on-pr while that work is another open PR, such as
// the PR that fixes main: a decision a ruling left waiting on the work it sent,
// or a conversation whose sitting stays for it. The walk counts the bead as
// staying and the PR behind it as the PR's wait, so no reason names the check.
func TestAFailedCheckWhoseStayWaitsOnAnOpenPRWaitsOnIt(t *testing.T) {
	work := gcbd.Edge{Type: gcbd.EdgeBlocks, ID: "tk-fix", Status: "open"}
	for _, c := range []struct {
		name string
		stay fake.Bead
	}{
		{"a decision", fake.Bead{ID: "tk-stay", Title: "decide the fix", Status: "open", IssueType: "decision",
			Edges: []gcbd.Edge{work}}},
		{"a conversation", fake.Bead{ID: "tk-stay", Title: "talk the fix through", Status: "open", IssueType: "task",
			Assignee: "rig/gc-toolkit.tk-stay", Edges: []gcbd.Edge{work, {Type: "tracks", ID: bead, Status: "blocked"}}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := ready()
			w.pr.Suites[head][0].Runs[0].Conclusion = "FAILURE"
			w.pr.Facts.MergeStateStatus = "BLOCKED"
			w.edges = []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: c.stay.ID, Status: "open"}}
			w.others = []fake.Bead{c.stay, {ID: "tk-fix", Title: "the PR that fixes main", Status: "blocked",
				IssueType: "task", Metadata: map[string]string{"merge_result": "pull_request_pending"}}}
			w.store.List(bead, c.stay.ID)
			w.store.Mark(bead)
			a := w.answer(t)
			if !slices.ContainsFunc(a.Conditions, func(c pr.Condition) bool { return c.Kind == pr.KindCheckFailed }) {
				t.Fatalf("the evaluator does not name the failed check: %+v", a.Conditions)
			}
			facts, err := prstatus.Read([]string{bead}, prstatus.Over(ledger.New(w.store)))
			if err != nil {
				t.Fatalf("Read: %v", err)
			}
			f := facts[bead]
			if len(f.Staying) != 1 || f.Staying[0].ID != c.stay.ID || len(f.PRs) != 1 || f.PRs[0].ID != "tk-fix" {
				t.Fatalf("the walk read %+v, want %s staying and tk-fix as the PR it waits on", f, c.stay.ID)
			}
			if got := prstatus.Render(a, f); got != prstatus.WaitingOnPR {
				t.Fatalf("the PR reads %s with reasons %+v, want %s", got, prstatus.RenderReasons(a, f), prstatus.WaitingOnPR)
			}
		})
	}
}

// A review thread that waits on the city's answer holds the PR beside a wait
// on another open PR, whatever that PR's state, such as waiting on a review or
// approved with work of its own in flight. That PR's work answers no thread of
// this PR's, so the PR reads needs-attention, held: review, and not
// waiting-on-pr.
func TestAReviewThreadBesideAWaitOnAnotherOpenPRHoldsThePR(t *testing.T) {
	const awaiting = `{"pr":{"head":"h","state":"OPEN","draft":false},"conversation":{"approvers":[],"requesters":[]}}`
	const approved = `{"pr":{"head":"h","state":"OPEN","draft":false},"conversation":{"approvers":["operator"],"requesters":[]}}`
	for _, c := range []struct {
		name  string
		read  string
		edges []gcbd.Edge
	}{
		{"one that waits on a review", awaiting, nil},
		{"one approved with work of its own in flight", approved,
			[]gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "tk-b-rework", Status: "open"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := ready()
			w.pr.Threads = []gh.Thread{{ID: "T1", Comments: []gh.Comment{{ID: 303, URL: prURL + "#discussion_r303",
				Author: "operator", Body: "please fix this", CreatedAt: "2026-11-12T02:00:00Z", ViewerReactions: []string{"EYES"}}}}}
			w.rule.awaits["T1"] = true
			w.edges = []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "tk-b", Status: "blocked"}}
			w.others = []fake.Bead{
				{ID: "tk-b", Title: "another PR", Status: "blocked", IssueType: "task", Edges: c.edges,
					Metadata: map[string]string{"merge_result": "pull_request_pending", "pr_head_sha": "h", "pr_github_read": c.read}},
				{ID: "tk-b-rework", Title: "the other PR's rework", Status: "open", IssueType: "task"},
			}
			w.store.List(bead, "tk-b")
			w.store.Mark(bead)
			a := w.answer(t)
			if !slices.ContainsFunc(a.Conditions, func(c pr.Condition) bool { return c.Kind == pr.KindThread }) {
				t.Fatalf("the evaluator does not name the thread: %+v", a.Conditions)
			}
			facts, err := prstatus.Read([]string{bead}, prstatus.Over(ledger.New(w.store)))
			if err != nil {
				t.Fatalf("Read: %v", err)
			}
			f := facts[bead]
			if len(f.PRs) != 1 || f.PRs[0].ID != "tk-b" || len(f.Owed) != 0 {
				t.Fatalf("the walk read %+v, want tk-b as the PR it waits on and nothing owed", f)
			}
			if got, held := prstatus.Render(a, f), prstatus.RenderHeld(a, f); got != prstatus.NeedsAttention ||
				!slices.Contains(held, prstatus.HeldReview) {
				t.Fatalf("the PR reads %s held %v with reasons %+v, want needs-attention held: review",
					got, held, prstatus.RenderReasons(a, f))
			}
		})
	}
}

// Each post that is feedback the city has not taken holds the PR, by its URL:
// a review whose message is not blank, an approval's included, an inline
// comment and a conversation comment. The city's EYES or THUMBS_UP on a post
// takes it, whatever its id, so a review submitted late, below the ids of the
// posts the city has taken, still holds the PR.
func TestEachPostTheCityHasNotTakenHoldsThePR(t *testing.T) {
	commented := func(id int64, at string, reacted ...string) gh.Review {
		return gh.Review{ID: id, URL: fmt.Sprintf("%s#pullrequestreview-%d", prURL, id), State: "COMMENTED",
			Author: "operator", AuthorCanPush: true, Body: "rename this", SubmittedAt: at, ViewerReactions: reacted}
	}
	thread := func(id string, comments ...gh.Comment) gh.Thread {
		return gh.Thread{ID: id, Comments: comments}
	}
	comment := func(id int64, reacted ...string) gh.Comment {
		return gh.Comment{ID: id, URL: fmt.Sprintf("%s#discussion_r%d", prURL, id), Author: "operator", Body: "and this",
			CreatedAt: "2026-11-12T02:00:00Z", ViewerReactions: reacted,
			Review: &gh.CommentReview{ID: 200, State: "COMMENTED", SubmittedAt: "2026-11-12T02:00:00Z"}}
	}
	t.Run("a review the city has not taken holds the PR", func(t *testing.T) {
		w := ready()
		w.pr.Reviews = append(w.pr.Reviews, commented(200, "2026-11-12T02:00:00Z"))
		a := w.answer(t)
		only(t, a, pr.KindFeedback)
		if c := a.Conditions[0]; !strings.Contains(c.Detail, "review 200") || c.Value != prURL+"#pullrequestreview-200" {
			t.Fatalf("the condition %+v names no review 200 by its URL", c)
		}
	})
	for _, mark := range []string{"EYES", "THUMBS_UP"} {
		t.Run("one that carries the city's "+mark+" holds nothing", func(t *testing.T) {
			w := ready()
			w.pr.Reviews = append(w.pr.Reviews, commented(200, "2026-11-12T02:00:00Z", mark))
			w.pr.Threads = []gh.Thread{thread("T1", comment(260, mark))}
			w.pr.Comments = []gh.IssueComment{{ID: 5, Author: "operator", Body: "one more thing", ViewerReactions: []string{mark}}}
			isReady(t, w.answer(t))
		})
	}
	t.Run("a review submitted late, below the ids the city has taken, holds the PR", func(t *testing.T) {
		w := ready()
		w.pr.Reviews = append(w.pr.Reviews, commented(150, "2026-11-12T04:00:00Z"), commented(200, "2026-11-12T02:00:00Z", "EYES"))
		w.pr.Threads = []gh.Thread{thread("T1", comment(260, "EYES"))}
		a := w.answer(t)
		only(t, a, pr.KindFeedback)
		if !strings.Contains(a.Conditions[0].Detail, "review 150") {
			t.Fatalf("detail %q names no review 150", a.Conditions[0].Detail)
		}
	})
	t.Run("beside posts the definition reads as no feedback, which hold nothing", func(t *testing.T) {
		w := ready()
		approvalMessage := approve(300, "operator", "2026-11-12T03:00:00Z")
		approvalMessage.Body = "ship it, and rename X"
		empty := gh.Review{ID: 301, State: "COMMENTED", Author: "operator", AuthorCanPush: true, Body: " \n", SubmittedAt: "2026-11-12T03:00:00Z"}
		dismissed := gh.Review{ID: 305, State: "DISMISSED", Author: "operator", AuthorCanPush: true, Body: "an old request",
			SubmittedAt: "2026-11-12T02:30:00Z"}
		cityOwn := commented(302, "2026-11-12T03:00:00Z")
		w.pr.Reviews = append(w.pr.Reviews, approvalMessage, empty, dismissed, cityOwn)
		w.pr.Threads = []gh.Thread{thread("T1", comment(303))}
		w.pr.Comments = []gh.IssueComment{{ID: 304, Author: "vercel", Body: "[vc]: #deployed"}}
		w.rule.notFeedback[300] = true
		w.rule.notFeedback[302] = true
		w.rule.notFeedback[303] = true
		w.rule.notFeedback[304] = true
		isReady(t, w.answer(t))
		// The same posts as feedback hold it, each but the review with no
		// message and the dismissed review's: the intake counts a review's
		// message when the review comments, requests changes or approves.
		w = ready()
		w.pr.Reviews = append(w.pr.Reviews, approvalMessage, empty, dismissed, cityOwn)
		w.pr.Threads = []gh.Thread{thread("T1", comment(303))}
		w.pr.Comments = []gh.IssueComment{{ID: 304, Author: "vercel", Body: "[vc]: #deployed"}}
		a := w.answer(t)
		only(t, a, pr.KindFeedback, pr.KindFeedback, pr.KindFeedback, pr.KindFeedback)
		var named []string
		for _, c := range a.Conditions {
			named = append(named, c.Detail)
		}
		for i, want := range []string{"review 300", "review 302", "inline comment 303", "conversation comment 304"} {
			if !strings.Contains(named[i], want) {
				t.Fatalf("the conditions name %q, want %s at %d", named, want, i)
			}
		}
	})
	t.Run("an inline comment a dismissal retired holds nothing", func(t *testing.T) {
		w := ready()
		retired := comment(270)
		retired.Review = &gh.CommentReview{ID: 201, State: "DISMISSED", SubmittedAt: "2026-11-12T02:00:00Z"}
		w.pr.Threads = []gh.Thread{{ID: "T1", Resolved: true, Comments: []gh.Comment{comment(260, "EYES"), retired}}}
		isReady(t, w.answer(t))
	})
	t.Run("a review thread waiting on the city's answer holds the PR", func(t *testing.T) {
		w := ready()
		w.pr.Threads = []gh.Thread{thread("T1", comment(303, "EYES")), thread("T2", comment(304, "EYES"))}
		w.rule.awaits["T2"] = true
		a := w.answer(t)
		only(t, a, pr.KindThread)
		if a.Conditions[0].Value != "T2" {
			t.Fatalf("the thread condition names %q, want T2", a.Conditions[0].Value)
		}
	})
}

func TestAReadThatFailsAnswersNothing(t *testing.T) {
	t.Run("review results that do not decode", func(t *testing.T) {
		w := ready()
		w.md["review_results"] = "{not json"
		w.store.Put(fake.Bead{ID: bead, Status: "blocked", Metadata: w.md})
		if _, err := pr.FromStore(ledger.New(w.store), bead); err == nil {
			t.Fatal("answered over the store on review results that did not decode")
		}
	})
	t.Run("a bead the store does not hold", func(t *testing.T) {
		w := ready()
		if _, err := pr.FromStore(ledger.New(w.store), bead); err == nil {
			t.Fatal("answered over the store for a bead the store does not hold")
		}
	})
}

func TestOnRecord(t *testing.T) {
	for v, want := range map[string]bool{
		"pull_request_pending": true, "pull_request_head_changed": true,
		"pull_request": false, "pre_open_gate": false, "mr_merged": false, "": false,
	} {
		if got := pr.OnRecord(v); got != want {
			t.Errorf("OnRecord(%q) = %v, want %v", v, got, want)
		}
	}
}
