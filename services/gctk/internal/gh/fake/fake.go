// Package fake is the gh adapter's in-memory fake: the PRs a test sets,
// each with its reviews, the check suites at each commit, its review threads
// and its conversation, answered through the reads the adapter's Client makes
// (docs/gctk-architecture.md, "The adapters"). A domain's tests run on it, so
// every rule about a PR is tested in Go without GitHub. It holds none of
// GitHub's rules: what a test sets is what each read returns.
package fake

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gh"
)

// PR is one pull request's state on GitHub. Title and Body are its text, which
// PullRequestText reads and EditPullRequest sets. Suites holds the check suites
// at each commit, by its oid. ReviewDecision is what the net's read and the
// read of the conversation give. The rest is what the cheap question reads
// beside what it counts from the rest: its labels, when GitHub last changed it,
// its base's tip, and its head's check rollup state and the commit statuses
// there, counted by state. Requested is each account a review request asked to
// review it. TestMerge is the merge GitHub tested for it, nil for none.
// CanBypass is whether the account the reads run as can merge it past its
// base's rules.
type PR struct {
	Facts          gh.PullRequest
	Title, Body    string
	Reviews        []gh.Review
	Suites         map[string][]gh.CheckSuite
	Threads        []gh.Thread
	Comments       []gh.IssueComment
	Labels         []string
	UpdatedAt      string
	BaseTip        string
	ReviewDecision string
	Rollup         string
	Statuses       map[string]int
	Requested      []string
	TestMerge      *gh.TestMerge
	CanBypass      bool
}

// GitHub is an in-memory GitHub. Self is the login the reads run as. Fail
// fails a read or a request by its method's name, such as "Reviews", with its
// error. SignsFail fails the cheap question for the PRs it numbers, each with
// its error, and FullFail the net's read. LabeledPage sets the size of a page
// of the search for labeled PRs. OnRead, when set, runs as a read of
// a PR starts, so a test can change GitHub or another writer's state while a
// read is in flight. OnMerge, when set, answers a merge request or an enqueue
// in place of the default, which refuses a request whose head is not the PR's
// and otherwise merges the PR, or adds it to the queue. OnDismiss, when set,
// answers a dismissal in place of the default, which dismisses the review.
// OnReact, when set, runs as a reaction is asked, and an error it returns
// fails that reaction, which then leaves nothing on the post.
type GitHub struct {
	Self      string
	PRs       map[string]*PR
	Fail      map[string]error
	OnRead    func(method string, p *PR)
	OnMerge   func(method string, p *PR, head string) error
	OnDismiss func(p *PR, review int64) error
	OnReact   func(subject, content string) error
	SignsFail map[int]error
	FullFail  map[int]error
	// LabeledPage is how many PRs a page of the search holds,
	// gh.LabeledBatch when it is 0.
	LabeledPage int
	// Repos is each repository's default branch and the checks at each ref,
	// by its owner/name.
	Repos map[string]*Repo
	// TokenScopes are the OAuth scopes of the token the reads run with, which
	// GitHub lists unless ScopesUnlisted is set.
	TokenScopes    []string
	ScopesUnlisted bool

	mu       sync.Mutex
	reads    []string
	asks     []Ask
	signs    [][]int
	full     [][]int
	searched []string
}

// Searched returns the cursor each page of the search for labeled PRs started
// from, in order, "" for a first page.
func (g *GitHub) Searched() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return slices.Clone(g.searched)
}

// Labeled answers a page of the search for the PRs in repo that carry any of
// the labels named, newest first: LabeledPage of them from the cursor after,
// which the page before gave as the position it ended at. It records one read,
// "Labeled", for each page.
func (g *GitHub) Labeled(repo string, names []string, after string) (gh.LabeledPage, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.reads = append(g.reads, "Labeled")
	g.searched = append(g.searched, after)
	if err := g.Fail["Labeled"]; err != nil {
		return gh.LabeledPage{}, err
	}
	var found []*PR
	for _, p := range g.PRs {
		if strings.EqualFold(p.Facts.Repository, repo) && slices.ContainsFunc(p.Labels, func(l string) bool {
			return slices.Contains(names, l)
		}) {
			found = append(found, p)
		}
	}
	slices.SortFunc(found, func(a, b *PR) int { return b.Facts.Number - a.Facts.Number })
	from := 0
	if after != "" {
		n, err := strconv.Atoi(strings.TrimPrefix(after, "cursor:"))
		if err != nil || !strings.HasPrefix(after, "cursor:") || n < 0 || n > len(found) {
			return gh.LabeledPage{}, fmt.Errorf("github: %q is no cursor of the search", after)
		}
		from = n
	}
	size := g.LabeledPage
	if size <= 0 {
		size = gh.LabeledBatch
	}
	var page gh.LabeledPage
	end := min(from+size, len(found))
	for _, p := range found[from:end] {
		page.PRs = append(page.PRs, gh.LabeledPR{Number: p.Facts.Number, State: p.Facts.State})
	}
	if end < len(found) {
		page.Next = "cursor:" + strconv.Itoa(end)
	}
	return page, nil
}

// SignsAsked returns the PRs each cheap question asked about, in order.
func (g *GitHub) SignsAsked() [][]int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return slices.Clone(g.signs)
}

// FullAsked returns the PRs each of the net's reads asked about, in order.
func (g *GitHub) FullAsked() [][]int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return slices.Clone(g.full)
}

// Repo is one repository's default branch, the checks at each ref, the
// deployments of each environment, newest first, by the environment's name, and
// the labels it holds; the rules GitHub applies to each branch and its legacy
// protection, by the branch's name; the commit statuses at each commit, by its
// oid; by each branch's name, the contents its tip holds at each path; its
// workflow runs, newest first, with the jobs of each run's latest attempt, by
// the run's id; and the permission GitHub states each account holds on it, by
// the account's login.
type Repo struct {
	DefaultBranch string
	Checks        map[string]*gh.HeadChecks
	Deployments   map[string][]gh.Deployment
	Labels        []gh.Label
	Rules         map[string][]gh.BranchRule
	Protection    map[string]*gh.BranchProtection
	Statuses      map[string][]gh.StatusContext
	Branches      map[string]map[string]string
	Runs          []gh.WorkflowRun
	Jobs          map[int64][]gh.Job
	Permissions   map[string]string
}

// Ask is one request a test's code made of GitHub: "MergePullRequest" or
// "EnqueuePullRequest" with the PR's node id and the head it was pinned to, and
// a merge's commit headline, "MarkReady" or "ConvertToDraft" with the PR's node
// id, "DismissReview" with the review's id and the dismissal's message,
// "AddReaction" with the post's node id and the reaction as its message,
// "ResolveThread" with the thread's node id, "RequestReview" with the login
// asked, "EditPullRequest" with the PR's node id and what it sets, title,
// body or both, as its message, "CreateLabel" or "EditLabel" with the
// repository, owner/name, and the label's name, or "AddLabels" or
// "RemoveLabel" with the PR, as owner/name#number, and the labels it names,
// joined by ", ".
type Ask struct {
	Method, ID, Head, Headline, Message string
}

// Asks returns the merge requests made, in order.
func (g *GitHub) Asks() []Ask {
	g.mu.Lock()
	defer g.mu.Unlock()
	return slices.Clone(g.asks)
}

// New returns a GitHub that reads as self and holds no PR.
func New(self string) *GitHub {
	return &GitHub{Self: self, PRs: map[string]*PR{}, Fail: map[string]error{}, SignsFail: map[int]error{},
		FullFail: map[int]error{}}
}

// Put adds p under its repository and number.
func (g *GitHub) Put(p *PR) { g.PRs[key(p.Facts.Repository, p.Facts.Number)] = p }

// Reads returns the reads made, in order, each as its method's name.
func (g *GitHub) Reads() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return slices.Clone(g.reads)
}

func key(repo string, number int) string {
	return fmt.Sprintf("%s#%d", strings.ToLower(repo), number)
}

func (g *GitHub) pr(read, repo string, number int) (*PR, error) {
	g.mu.Lock()
	g.reads = append(g.reads, read)
	err := g.Fail[read]
	p, ok := g.PRs[key(repo, number)]
	g.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("github: %s holds no pull request %d", repo, number)
	}
	if g.OnRead != nil {
		g.OnRead(read, p)
	}
	return p, nil
}

// byID finds the PR whose node id is id.
func (g *GitHub) byID(id string) *PR {
	for _, p := range g.PRs {
		if p.Facts.ID == id {
			return p
		}
	}
	return nil
}

// MergePullRequest records the request and answers it: by OnMerge when set,
// else by rejecting a head that is not the PR's, as GitHub does, and otherwise
// merging the PR, with a merge commit named after its head.
func (g *GitHub) MergePullRequest(id, head, headline string) error {
	return g.ask(Ask{Method: "MergePullRequest", ID: id, Head: head, Headline: headline}, func(p *PR) {
		p.Facts.State, p.Facts.MergedAt = "MERGED", "2026-11-12T08:00:00Z"
		p.Facts.MergeCommit = "e" + head[1:]
	})
}

// EnqueuePullRequest records the request and answers it as MergePullRequest
// does, adding the PR to the queue where that one merges it.
func (g *GitHub) EnqueuePullRequest(id, head string) error {
	return g.ask(Ask{Method: "EnqueuePullRequest", ID: id, Head: head}, func(p *PR) { p.Facts.InMergeQueue = true })
}

func (g *GitHub) ask(a Ask, take func(*PR)) error {
	g.mu.Lock()
	g.asks = append(g.asks, a)
	err := g.Fail[a.Method]
	p := g.byID(a.ID)
	g.mu.Unlock()
	if err != nil {
		return err
	}
	if p == nil {
		return fmt.Errorf("github: no pull request has the node id %s", a.ID)
	}
	if g.OnMerge != nil {
		return g.OnMerge(a.Method, p, a.Head)
	}
	if p.Facts.HeadRefOid != a.Head {
		return &gh.Rejection{Messages: []string{"Head branch was modified. Review and try the merge again."}}
	}
	take(p)
	return nil
}

// PullRequest returns the PR's facts.
func (g *GitHub) PullRequest(repo string, number int) (*gh.PullRequest, error) {
	p, err := g.pr("PullRequest", repo, number)
	if err != nil {
		return nil, err
	}
	f := p.Facts
	return &f, nil
}

// PullRequestText returns the PR's title and body, with its facts.
func (g *GitHub) PullRequestText(repo string, number int) (*gh.Text, error) {
	p, err := g.pr("PullRequestText", repo, number)
	if err != nil {
		return nil, err
	}
	return &gh.Text{PullRequest: p.Facts, Title: p.Title, Body: p.Body}, nil
}

// EditPullRequest records the request and sets each of the PR's title and body
// it is given, leaving the other as it stands.
func (g *GitHub) EditPullRequest(id string, title, body *string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	var set []string
	if title != nil {
		set = append(set, "title")
	}
	if body != nil {
		set = append(set, "body")
	}
	g.asks = append(g.asks, Ask{Method: "EditPullRequest", ID: id, Message: strings.Join(set, " and ")})
	if err := g.Fail["EditPullRequest"]; err != nil {
		return err
	}
	p := g.byID(id)
	if p == nil {
		return fmt.Errorf("github: no pull request has the node id %s", id)
	}
	if title != nil {
		p.Title = *title
	}
	if body != nil {
		p.Body = *body
	}
	return nil
}

// Reviews returns the PR's reviews.
func (g *GitHub) Reviews(repo string, number int) ([]gh.Review, error) {
	p, err := g.pr("Reviews", repo, number)
	if err != nil {
		return nil, err
	}
	return slices.Clone(p.Reviews), nil
}

// CheckSuites returns the check suites at oid.
func (g *GitHub) CheckSuites(repo, oid string, number int) ([]gh.CheckSuite, error) {
	p, err := g.pr("CheckSuites", repo, number)
	if err != nil {
		return nil, err
	}
	return slices.Clone(p.Suites[oid]), nil
}

// ReviewThreads returns the PR's review threads.
func (g *GitHub) ReviewThreads(repo string, number int) ([]gh.Thread, error) {
	p, err := g.pr("ReviewThreads", repo, number)
	if err != nil {
		return nil, err
	}
	return slices.Clone(p.Threads), nil
}

// IssueComments returns the comments on the PR's conversation.
func (g *GitHub) IssueComments(repo string, number int) ([]gh.IssueComment, error) {
	p, err := g.pr("IssueComments", repo, number)
	if err != nil {
		return nil, err
	}
	return slices.Clone(p.Comments), nil
}

// MarkReady records the request and marks the PR ready.
func (g *GitHub) MarkReady(id string) error {
	return g.stage("MarkReady", id, false)
}

// ConvertToDraft records the request and returns the PR to draft.
func (g *GitHub) ConvertToDraft(id string) error {
	return g.stage("ConvertToDraft", id, true)
}

func (g *GitHub) stage(method, id string, draft bool) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.asks = append(g.asks, Ask{Method: method, ID: id})
	if err := g.Fail[method]; err != nil {
		return err
	}
	p := g.byID(id)
	if p == nil {
		return fmt.Errorf("github: no pull request has the node id %s", id)
	}
	p.Facts.IsDraft = draft
	return nil
}

// DismissReview records the dismissal and answers it: by OnDismiss when set,
// else by dismissing the review, which GitHub refuses for a review the PR does
// not hold and for one that neither approves nor requests changes.
func (g *GitHub) DismissReview(repo string, number int, id int64, message string) error {
	g.mu.Lock()
	g.asks = append(g.asks, Ask{Method: "DismissReview", ID: fmt.Sprint(id), Message: message})
	err := g.Fail["DismissReview"]
	p, ok := g.PRs[key(repo, number)]
	g.mu.Unlock()
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("gh: gh: Not Found (HTTP 404)")
	}
	if g.OnDismiss != nil {
		return g.OnDismiss(p, id)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	for i, v := range p.Reviews {
		if v.ID != id {
			continue
		}
		if v.State != "APPROVED" && v.State != "CHANGES_REQUESTED" {
			return fmt.Errorf("gh: gh: Can not dismiss a %s pull request review (HTTP 422)", strings.ToLower(v.State))
		}
		p.Reviews[i].State = "DISMISSED"
		return nil
	}
	return fmt.Errorf("gh: gh: Not Found (HTTP 404)")
}

// AddReaction records the reaction and answers it: with OnReact's error when it
// returns one, else by leaving content among the reactions Self left on the
// review, inline comment or conversation comment whose node id is subject,
// once, as GitHub keeps one reaction of each content for each account. A node
// id no post holds is an error, as GitHub answers one that resolves to nothing.
func (g *GitHub) AddReaction(subject, content string) error {
	g.mu.Lock()
	g.asks = append(g.asks, Ask{Method: "AddReaction", ID: subject, Message: content})
	err := g.Fail["AddReaction"]
	g.mu.Unlock()
	if err != nil {
		return err
	}
	if g.OnReact != nil {
		if err := g.OnReact(subject, content); err != nil {
			return err
		}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	add := func(have []string) []string {
		if slices.Contains(have, content) {
			return have
		}
		return append(slices.Clone(have), content)
	}
	for _, p := range g.PRs {
		for i, v := range p.Reviews {
			if v.NodeID == subject {
				p.Reviews[i].ViewerReactions = add(v.ViewerReactions)
				return nil
			}
		}
		for i, t := range p.Threads {
			for j, c := range t.Comments {
				if c.NodeID == subject {
					p.Threads[i].Comments = slices.Clone(t.Comments)
					p.Threads[i].Comments[j].ViewerReactions = add(c.ViewerReactions)
					return nil
				}
			}
		}
		for i, c := range p.Comments {
			if c.NodeID == subject {
				p.Comments[i].ViewerReactions = add(c.ViewerReactions)
				return nil
			}
		}
	}
	return fmt.Errorf("github: Could not resolve to a node with the global id of '%s'", subject)
}

// ResolveThread records the resolution and answers it: with Fail's error for
// it when set, else by marking resolved the review thread whose node id is id.
// A node id no thread holds is an error, as GitHub answers one that resolves to
// nothing.
func (g *GitHub) ResolveThread(id string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.asks = append(g.asks, Ask{Method: "ResolveThread", ID: id})
	if err := g.Fail["ResolveThread"]; err != nil {
		return err
	}
	for _, p := range g.PRs {
		for i, t := range p.Threads {
			if t.ID == id {
				p.Threads[i].Resolved = true
				return nil
			}
		}
	}
	return fmt.Errorf("github: Could not resolve to a node with the global id of '%s'", id)
}

// RequestReview records the request and adds login to the PR's requested
// reviewers, once, as GitHub keeps one request for each account.
func (g *GitHub) RequestReview(repo string, number int, login string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.asks = append(g.asks, Ask{Method: "RequestReview", ID: login})
	if err := g.Fail["RequestReview"]; err != nil {
		return err
	}
	p, ok := g.PRs[key(repo, number)]
	if !ok {
		return fmt.Errorf("gh: gh: Not Found (HTTP 404)")
	}
	if !slices.Contains(p.Requested, login) {
		p.Requested = append(p.Requested, login)
	}
	return nil
}

// Permission returns the permission the repository's Permissions holds for
// login, and "" for a login it holds none for, as GitHub answers a login that
// names no account. It records one read, "Permission", and fails for a
// repository the fake holds none of, or as Fail["Permission"] says.
func (g *GitHub) Permission(repo, login string) (string, error) {
	r, err := g.repo("Permission", repo)
	if err != nil {
		return "", err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return r.Permissions[login], nil
}

// Login returns Self.
func (g *GitHub) Login() (string, error) {
	g.mu.Lock()
	g.reads = append(g.reads, "Login")
	err := g.Fail["Login"]
	g.mu.Unlock()
	if err != nil {
		return "", err
	}
	if g.Self == "" {
		return "", fmt.Errorf("github: gh named no account it acts as")
	}
	return g.Self, nil
}

// Signs answers the cheap question for each PR numbered in repo from the PR's
// state: its facts, the comments and the inline comments counted together, the
// reviews and the dismissed among them, its labels sorted, and the check runs
// at its head counted by their conclusion, or by their status while one runs.
// It records one read, "Signs", for the whole question, and a PR it holds no
// such PR for, or one SignsFail numbers, fails alone.
func (g *GitHub) Signs(repo string, numbers []int) (map[int]gh.Signs, map[int]error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.reads = append(g.reads, "Signs")
	g.signs = append(g.signs, slices.Sorted(slices.Values(numbers)))
	read, failed := map[int]gh.Signs{}, map[int]error{}
	for _, n := range numbers {
		if err := g.Fail["Signs"]; err != nil {
			failed[n] = err
			continue
		}
		if err := g.SignsFail[n]; err != nil {
			failed[n] = err
			continue
		}
		p, ok := g.PRs[key(repo, n)]
		if !ok {
			failed[n] = fmt.Errorf("github: %s holds no pull request %d", repo, n)
			continue
		}
		read[n] = p.signs()
	}
	return read, failed
}

func (p *PR) signs() gh.Signs {
	s := gh.Signs{Number: p.Facts.Number, State: p.Facts.State, IsDraft: p.Facts.IsDraft,
		HeadRefOid: p.Facts.HeadRefOid, BaseRefName: p.Facts.BaseRefName, BaseTip: p.BaseTip,
		UpdatedAt: p.UpdatedAt, Comments: len(p.Comments), Reviews: len(p.Reviews), Rollup: p.Rollup,
		CheckRuns: map[string]int{}, Statuses: map[string]int{}}
	for _, t := range p.Threads {
		s.Comments += len(t.Comments)
	}
	for _, v := range p.Reviews {
		if v.State == "DISMISSED" {
			s.Dismissed++
		}
	}
	if len(p.Labels) > 0 {
		s.Labels = slices.Sorted(slices.Values(p.Labels))
	}
	for _, suite := range p.Suites[p.Facts.HeadRefOid] {
		for _, r := range suite.Runs {
			state := r.Status
			if r.Status == "COMPLETED" {
				state = r.Conclusion
			}
			s.CheckRuns[state]++
			s.Contexts++
		}
	}
	for state, n := range p.Statuses {
		if n > 0 {
			s.Statuses[state] = n
			s.Contexts += n
		}
	}
	return s
}

// FullRead answers the net's read for each PR numbered in repo from the PR's
// state: its signs, as Signs answers them, its merge state, review decision and
// merge-queue flags, the time each review, inline comment and conversation
// comment last changed, the threads that are not resolved, and every check run
// in the check suites at its head, listed by name: GitHub's check rollup lists
// them in an order of its own, not suite by suite. It records one read,
// "FullRead", for the whole read, and a PR it holds no such PR for, or one
// FullFail numbers, fails alone.
func (g *GitHub) FullRead(repo string, numbers []int) (map[int]gh.Full, map[int]error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.reads = append(g.reads, "FullRead")
	g.full = append(g.full, slices.Sorted(slices.Values(numbers)))
	read, failed := map[int]gh.Full{}, map[int]error{}
	for _, n := range numbers {
		if err := g.Fail["FullRead"]; err != nil {
			failed[n] = err
			continue
		}
		if err := g.FullFail[n]; err != nil {
			failed[n] = err
			continue
		}
		p, ok := g.PRs[key(repo, n)]
		if !ok {
			failed[n] = fmt.Errorf("github: %s holds no pull request %d", repo, n)
			continue
		}
		f := gh.Full{Signs: p.signs(), MergeStateStatus: p.Facts.MergeStateStatus, ReviewDecision: p.ReviewDecision,
			InMergeQueue: p.Facts.InMergeQueue, MergeQueueEnabled: p.Facts.MergeQueueEnabled, Posts: []string{},
			Unresolved: []string{}, ViewerReactions: []string{}, ChecksAt: p.Facts.HeadRefOid, Checks: []gh.CheckRun{}}
		for _, v := range p.Reviews {
			f.Posts = append(f.Posts, v.UpdatedAt)
		}
		for _, t := range p.Threads {
			if !t.Resolved {
				f.Unresolved = append(f.Unresolved, t.ID)
			}
			for _, c := range t.Comments {
				f.Posts = append(f.Posts, c.UpdatedAt)
				for _, r := range c.ViewerReactions {
					f.ViewerReactions = append(f.ViewerReactions, strconv.FormatInt(c.ID, 10)+" "+r)
				}
			}
		}
		for _, c := range p.Comments {
			f.Posts = append(f.Posts, c.UpdatedAt)
		}
		slices.Sort(f.Unresolved)
		slices.Sort(f.ViewerReactions)
		for _, s := range p.Suites[p.Facts.HeadRefOid] {
			f.Checks = append(f.Checks, s.Runs...)
		}
		slices.SortStableFunc(f.Checks, func(a, b gh.CheckRun) int { return strings.Compare(a.Name, b.Name) })
		read[n] = f
	}
	return read, failed
}

// PullRequestPart returns the PR's facts and, with checks, the check suites at
// its head. It records "PullRequestPart", or "PullRequestPart+checks".
func (g *GitHub) PullRequestPart(repo string, number int, checks bool) (*gh.PRPart, error) {
	read := "PullRequestPart"
	if checks {
		read += "+checks"
	}
	p, err := g.pr(read, repo, number)
	if err != nil {
		return nil, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	out := &gh.PRPart{PullRequest: p.Facts}
	if checks {
		out.ChecksAt = p.Facts.HeadRefOid
		out.Suites = slices.Clone(p.Suites[p.Facts.HeadRefOid])
		if out.Suites == nil {
			out.Suites = []gh.CheckSuite{}
		}
	}
	return out, nil
}

// Conversation returns the PR's reviews, threads, conversation comments and
// review decision.
func (g *GitHub) Conversation(repo string, number int) (*gh.Conversation, error) {
	p, err := g.pr("Conversation", repo, number)
	if err != nil {
		return nil, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return &gh.Conversation{Reviews: slices.Clone(p.Reviews), Threads: slices.Clone(p.Threads),
		Comments: slices.Clone(p.Comments), ReviewDecision: p.ReviewDecision}, nil
}

// DefaultBranch answers the repository's default branch, failing as
// Fail["DefaultBranch"] says, and for a repository Repos does not hold.
func (g *GitHub) DefaultBranch(repo string) (string, error) {
	r, err := g.repo("DefaultBranch", repo)
	if err != nil {
		return "", err
	}
	if r.DefaultBranch == "" {
		return "", fmt.Errorf("github: %s named no default branch", repo)
	}
	return r.DefaultBranch, nil
}

// HeadChecks answers the checks Repos holds at ref, failing as
// Fail["HeadChecks"] says, and for a ref it holds none at.
func (g *GitHub) HeadChecks(repo, ref string) (*gh.HeadChecks, error) {
	r, err := g.repo("HeadChecks", repo)
	if err != nil {
		return nil, err
	}
	h, ok := r.Checks[ref]
	if !ok {
		return nil, fmt.Errorf("github: no checks at %s in %s", ref, repo)
	}
	out := *h
	out.Runs, out.Statuses = slices.Clone(h.Runs), slices.Clone(h.Statuses)
	return &out, nil
}

// Deployments answers the newest n of the deployments Repos holds for
// environment, as the read's window takes them, failing as
// Fail["Deployments"] says. An environment it holds none for has none.
func (g *GitHub) Deployments(repo, environment string, n int) ([]gh.Deployment, error) {
	r, err := g.repo("Deployments", repo)
	if err != nil {
		return nil, err
	}
	d := r.Deployments[environment]
	return slices.Clone(d[:min(n, len(d))]), nil
}

// BranchRules answers the rules Repos holds for branch, none for a branch it
// holds none for, failing as Fail["BranchRules"] says.
func (g *GitHub) BranchRules(repo, branch string) ([]gh.BranchRule, error) {
	r, err := g.repo("BranchRules", repo)
	if err != nil {
		return nil, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]gh.BranchRule{}, r.Rules[branch]...), nil
}

// BranchProtection answers the protection Repos holds for branch, none for a
// branch it holds none for, failing as Fail["BranchProtection"] says.
func (g *GitHub) BranchProtection(repo, branch string) (*gh.BranchProtection, error) {
	r, err := g.repo("BranchProtection", repo)
	if err != nil {
		return nil, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	out := gh.BranchProtection{}
	if p := r.Protection[branch]; p != nil {
		out = *p
		out.Checks = slices.Clone(p.Checks)
	}
	return &out, nil
}

// Scopes answers TokenScopes, listed unless ScopesUnlisted is set, failing as
// Fail["Scopes"] says.
func (g *GitHub) Scopes() ([]string, bool, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.reads = append(g.reads, "Scopes")
	if err := g.Fail["Scopes"]; err != nil {
		return nil, false, err
	}
	if g.ScopesUnlisted {
		return nil, false, nil
	}
	return append([]string{}, g.TokenScopes...), true, nil
}

// StatusContexts answers the commit statuses Repos holds at oid, failing as
// Fail["StatusContexts"] says.
func (g *GitHub) StatusContexts(repo, oid string) ([]gh.StatusContext, error) {
	r, err := g.repo("StatusContexts", repo)
	if err != nil {
		return nil, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]gh.StatusContext{}, r.Statuses[oid]...), nil
}

// CanBypass answers the PR's CanBypass, failing as Fail["CanBypass"] says.
func (g *GitHub) CanBypass(repo string, number int) (bool, error) {
	p, err := g.pr("CanBypass", repo, number)
	if err != nil {
		return false, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return p.CanBypass, nil
}

// TestMerge answers the PR's TestMerge, whatever directory it is asked for,
// and no test merge at the PR's base tip when it holds none, failing as
// Fail["TestMerge"] says.
func (g *GitHub) TestMerge(repo string, number int, _ string) (*gh.TestMerge, error) {
	p, err := g.pr("TestMerge", repo, number)
	if err != nil {
		return nil, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if p.TestMerge == nil {
		return &gh.TestMerge{BaseTip: p.BaseTip, Files: []gh.TreeFile{}, BaseFiles: []gh.TreeFile{}}, nil
	}
	out := *p.TestMerge
	out.Files, out.BaseFiles = slices.Clone(out.Files), slices.Clone(out.BaseFiles)
	return &out, nil
}

// BranchesHolding answers, for each file, the branches Repos holds whose tip
// holds it at its path with its contents, by the branch's name, failing as
// Fail["BranchesHolding"] says.
func (g *GitHub) BranchesHolding(repo string, files []gh.TreeFile) (map[gh.TreeFile][]string, error) {
	r, err := g.repo("BranchesHolding", repo)
	if err != nil {
		return nil, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	out := map[gh.TreeFile][]string{}
	names := slices.Sorted(maps.Keys(r.Branches))
	for _, f := range files {
		out[f] = nil
		for _, b := range names {
			if r.Branches[b][f.Path] == f.Oid {
				out[f] = append(out[f], b)
			}
		}
	}
	return out, nil
}

// BranchRuns answers the newest n of the runs Repos holds, as the read's window
// takes them, whatever branch it names and whatever event started them, so a
// test can hand its code the runs GitHub's filters would let through, failing
// as Fail["BranchRuns"] says.
func (g *GitHub) BranchRuns(repo, branch string, n int) ([]gh.WorkflowRun, error) {
	r, err := g.repo("BranchRuns", repo)
	if err != nil {
		return nil, err
	}
	return slices.Clone(r.Runs[:min(n, len(r.Runs))]), nil
}

// RunJobs answers the jobs Repos holds for run, failing as Fail["RunJobs"]
// says. A run it holds no jobs for has none.
func (g *GitHub) RunJobs(repo string, run int64) ([]gh.Job, error) {
	r, err := g.repo("RunJobs", repo)
	if err != nil {
		return nil, err
	}
	return slices.Clone(r.Jobs[run]), nil
}

func (g *GitHub) repo(read, repo string) (*Repo, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.reads = append(g.reads, read)
	if err := g.Fail[read]; err != nil {
		return nil, err
	}
	r, ok := g.Repos[strings.ToLower(repo)]
	if !ok {
		return nil, fmt.Errorf("github: no repository %s", repo)
	}
	return r, nil
}

// PullRequestLabels returns the labels the PR carries, failing as
// Fail["PullRequestLabels"] says.
func (g *GitHub) PullRequestLabels(repo string, number int) ([]string, error) {
	p, err := g.pr("PullRequestLabels", repo, number)
	if err != nil {
		return nil, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return slices.Clone(p.Labels), nil
}

// RepoLabels returns the labels Repos holds for repo, none for a repository
// it holds nothing for, failing as Fail["RepoLabels"] says.
func (g *GitHub) RepoLabels(repo string) ([]gh.Label, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.reads = append(g.reads, "RepoLabels")
	if err := g.Fail["RepoLabels"]; err != nil {
		return nil, err
	}
	if r := g.Repos[strings.ToLower(repo)]; r != nil {
		return slices.Clone(r.Labels), nil
	}
	return nil, nil
}

// CreateLabel records the request and adds l to the labels Repos holds for
// repo, in place of one of its name.
func (g *GitHub) CreateLabel(repo string, l gh.Label) error {
	return g.label(Ask{Method: "CreateLabel", ID: repo, Message: l.Name}, func() error {
		r := g.repoOf(repo)
		r.Labels = append(slices.DeleteFunc(r.Labels, func(x gh.Label) bool { return x.Name == l.Name }), l)
		return nil
	})
}

// EditLabel records the request and sets the description of the label of l's
// name that Repos holds for repo, refusing one it does not hold.
func (g *GitHub) EditLabel(repo string, l gh.Label) error {
	return g.label(Ask{Method: "EditLabel", ID: repo, Message: l.Name}, func() error {
		r := g.repoOf(repo)
		i := slices.IndexFunc(r.Labels, func(x gh.Label) bool { return x.Name == l.Name })
		if i < 0 {
			return fmt.Errorf("github: %s holds no label %q (HTTP 404)", repo, l.Name)
		}
		r.Labels[i].Description = l.Description
		return nil
	})
}

// AddLabels records the request and adds each label named that the PR lacks.
func (g *GitHub) AddLabels(repo string, number int, names []string) error {
	return g.label(Ask{Method: "AddLabels", ID: key(repo, number), Message: strings.Join(names, ", ")}, func() error {
		p, ok := g.PRs[key(repo, number)]
		if !ok {
			return fmt.Errorf("github: %s holds no pull request %d", repo, number)
		}
		for _, n := range names {
			if !slices.Contains(p.Labels, n) {
				p.Labels = append(p.Labels, n)
			}
		}
		return nil
	})
}

// RemoveLabel records the request and takes the label named off the PR,
// refusing one it does not carry.
func (g *GitHub) RemoveLabel(repo string, number int, name string) error {
	return g.label(Ask{Method: "RemoveLabel", ID: key(repo, number), Message: name}, func() error {
		p, ok := g.PRs[key(repo, number)]
		if !ok {
			return fmt.Errorf("github: %s holds no pull request %d", repo, number)
		}
		if !slices.Contains(p.Labels, name) {
			return fmt.Errorf("github: Label does not exist (HTTP 404)")
		}
		p.Labels = slices.DeleteFunc(p.Labels, func(l string) bool { return l == name })
		return nil
	})
}

// label records a, then fails it as Fail names its method, or carries it out
// through do.
func (g *GitHub) label(a Ask, do func() error) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.asks = append(g.asks, a)
	if err := g.Fail[a.Method]; err != nil {
		return err
	}
	return do()
}

// repoOf is the Repo the fake holds for repo, added when it holds none.
func (g *GitHub) repoOf(repo string) *Repo {
	if g.Repos == nil {
		g.Repos = map[string]*Repo{}
	}
	r := g.Repos[strings.ToLower(repo)]
	if r == nil {
		r = &Repo{}
		g.Repos[strings.ToLower(repo)] = r
	}
	return r
}
