package pr_test

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gh"
	ghfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gh/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/prstatus"
	"github.com/zookanalytics/gc-toolkit/services/gctk/review"
)

// The red-check and conflict acts (specs/tk-1tfzr71.161/design.md, section 4,
// and section 11's tests for unit 5), on the landing order's world: a PR on the
// record at the head the refinery validated, approved, whose review passed
// there, and whose required checks ran in one GitHub Actions run.

// When GitHub created the suite of the required checks.
const suiteCreated = "2026-11-12T08:30:00Z"

// logOf is where a check's log is read in the tests run.
func logOf(name string) string {
	return "https://github.com/acme/widgets/actions/runs/101/job/" + name
}

// The apps whose check suites a head carries: GitHub Actions, which runs the
// required checks, and an app whose suite opens on every push and never starts
// a check run.
const (
	actions = int64(15368)
	idleApp = int64(1236702)
)

// redWorld is the landing order's world for the acts, with the run's clock, a
// review run's pour, and the PR's checks in the tests run's suite. The base
// requires test and test-macos of GitHub Actions, and the city's token has the
// scopes read:org and repo.
type redWorld struct {
	*land
	at   *clock
	runs *pours
}

func newRed(t *testing.T) *redWorld {
	t.Helper()
	d := newCycle(t)
	d.l.Refinery = boundRefinery
	at := d.timed()
	p := &pours{store: d.store}
	d.l.Runs = p
	w := &redWorld{land: d, at: at, runs: p}
	w.checks(t, "COMPLETED", check("test", "SUCCESS"), check("test-macos", "SUCCESS"))
	w.requires("test", "test-macos")
	w.github.TokenScopes = []string{"read:org", "repo"}
	return w
}

// requires sets the rules GitHub applies to the PR's base: a pull_request rule
// beside rules no merge answers to, and, for each check named, a
// required_status_checks rule that names it as GitHub Actions'.
func (d *redWorld) requires(checks ...string) {
	rules := []gh.BranchRule{{Type: "deletion"}, {Type: "non_fast_forward"}, {Type: "pull_request"}}
	if len(checks) > 0 {
		var req []gh.RequiredCheck
		for _, c := range checks {
			req = append(req, gh.RequiredCheck{Context: c, AppID: actions})
		}
		rules = append(rules, gh.BranchRule{Type: "required_status_checks", Checks: req})
	}
	d.base().Rules = map[string][]gh.BranchRule{"main": rules}
}

// base is the PR's repository as GitHub holds it.
func (d *redWorld) base() *ghfake.Repo {
	if d.github.Repos == nil {
		d.github.Repos = map[string]*ghfake.Repo{}
	}
	if d.github.Repos[repo] == nil {
		d.github.Repos[repo] = &ghfake.Repo{}
	}
	return d.github.Repos[repo]
}

// baseReads is each read the last run made of the checks at the PR's head and
// of its base, whether the city's login may merge past the base's rules among
// them.
func (d *redWorld) baseReads() []string {
	var out []string
	for _, r := range d.github.Reads()[d.reads:] {
		switch r {
		case "CheckSuites", "BranchRules", "BranchProtection", "StatusContexts", "Scopes", "TestMerge", "BranchesHolding",
			"CanBypass":
			out = append(out, r)
		}
	}
	return out
}

// message is the message of the one gate the acts filed.
func (d *redWorld) message(t *testing.T) string {
	t.Helper()
	if len(d.gates.messages) != 1 {
		t.Fatalf("the acts filed %d gates: %v", len(d.gates.messages), d.gates.list())
	}
	return d.gates.messages[0]
}

// check is a required check run of the tests run that completed with
// conclusion, with its log.
func check(name, conclusion string) gh.CheckRun {
	return gh.CheckRun{Name: name, Status: "COMPLETED", Conclusion: conclusion, Required: true, URL: logOf(name)}
}

// checks sets the one suite at the head: its status and its check runs.
func (d *redWorld) checks(t *testing.T, status string, runs ...gh.CheckRun) {
	t.Helper()
	d.pr.Suites[head] = []gh.CheckSuite{{ID: 1, Status: status, CreatedAt: suiteCreated, Runs: runs}}
}

// redOutcome splits a run's outcomes into the act's and the rest. A run that
// made no act gives a zero outcome for it.
func redOutcome(t *testing.T, out []pr.RunOutcome) (pr.RunOutcome, []pr.RunOutcome) {
	t.Helper()
	var red pr.RunOutcome
	var rest []pr.RunOutcome
	for _, o := range out {
		if strings.Contains(o.Detail, "the red checks and conflicts of "+prURL) {
			if red.Action != "" {
				t.Fatalf("two of the act in one run: %+v", out)
			}
			red = o
			continue
		}
		rest = append(rest, o)
	}
	return red, rest
}

// runRed is the PR watch's pass, then a run of the landing order, and returns
// the act's outcome, zero when the run made none.
func (d *redWorld) runRed(t *testing.T) pr.RunOutcome {
	t.Helper()
	d.refresh(t)
	red, _ := redOutcome(t, d.reconcile(t, pr.Options{}))
	return red
}

// redAsks is each red-check or conflict ask filed on the bead's branch, by its
// reason.
func (d *redWorld) redAsks() []string {
	var out []string
	for _, reason := range d.asksFiled() {
		if strings.HasPrefix(reason, "Required check(s) failing") || strings.Contains(reason, "Bring '") {
			out = append(out, reason)
		}
	}
	return out
}

// closeAsks closes each ask on the bead's branch at at, as a review run's
// record closes one it answered, and stops the blocked listing holding the bead
// on it.
func (d *redWorld) closeAsks(t *testing.T, at string) {
	t.Helper()
	var closed []string
	for _, c := range d.store.Creates() {
		b, ok := d.store.Row(c.ID)
		if !ok || b.IssueType != "task" || b.Metadata["branch"] != branch || b.Status == "closed" {
			continue
		}
		b.Status, b.ClosedAt = "closed", at
		d.store.Put(b)
		closed = append(closed, c.ID)
	}
	d.edit(t, func(b *fake.Bead) {
		for i := range b.Edges {
			if slices.Contains(closed, b.Edges[i].ID) {
				b.Edges[i].Status, b.Edges[i].ClosedAt = "closed", at
			}
		}
	})
	d.store.Unlist(closed...)
}

// closeRedAsks closes each red-check ask on the bead's branch at at, as a
// review run's record closes one it ruled, and leaves its other asks open.
func (d *redWorld) closeRedAsks(t *testing.T, at string) {
	t.Helper()
	var closed []string
	for _, c := range d.store.Creates() {
		b, ok := d.store.Row(c.ID)
		if !ok || b.IssueType != "task" || b.Metadata["branch"] != branch || b.Status == "closed" ||
			!strings.HasPrefix(b.Description, "Required check(s) failing") {
			continue
		}
		b.Status, b.ClosedAt = "closed", at
		d.store.Put(b)
		closed = append(closed, c.ID)
	}
	d.edit(t, func(b *fake.Bead) {
		for i := range b.Edges {
			if slices.Contains(closed, b.Edges[i].ID) {
				b.Edges[i].Status, b.Edges[i].ClosedAt = "closed", at
			}
		}
	})
	d.store.Unlist(closed...)
}

// askedAt files a red-check ask at h on the bead, closed at at, as the act
// filed one at an earlier head and the review run closed it there.
func (d *redWorld) askedAt(t *testing.T, id, h, at string) {
	t.Helper()
	reason := "Required check(s) failing on PR#7 at head " + h + ": test. Fix the failing check(s) on '" + branch + "'."
	d.store.Put(fake.Bead{ID: id, Title: "Review ask: " + reason, Status: "closed", ClosedAt: at, IssueType: "task",
		Description: reason, Metadata: map[string]string{"branch": branch}})
	d.edit(t, func(b *fake.Bead) {
		b.Edges = append(b.Edges, gcbd.Edge{Type: gcbd.EdgeBlocks, ID: id, Title: "Review ask", Status: "closed",
			IssueType: "task", ClosedAt: at})
	})
}

// gateOn files an open human gate on the bead under key, which the blocked
// listing holds the bead on.
func (d *redWorld) gateOn(t *testing.T, id, key string) {
	t.Helper()
	d.store.Put(fake.Bead{ID: id, Title: "a gate keyed " + key, Status: "open", IssueType: "gate", AwaitType: "human",
		AwaitID: key, CreatedAt: "2026-11-12T08:50:00Z"})
	d.edit(t, func(b *fake.Bead) {
		b.Edges = append(b.Edges, gcbd.Edge{Type: gcbd.EdgeBlocks, ID: id, Title: "a gate keyed " + key, Status: "open",
			IssueType: "gate", AwaitType: "human"})
	})
	d.store.List(bead, id)
}

// stages is each move between draft and ready the acts asked GitHub for.
func (d *redWorld) stages() []string {
	var out []string
	for _, a := range d.github.Asks() {
		if a.Method == "ConvertToDraft" || a.Method == "MarkReady" {
			out = append(out, a.Method)
		}
	}
	return out
}

// unapprove leaves the PR with no review.
func (d *redWorld) unapprove() { d.pr.Reviews = nil }

// evaluate is the evaluator's answer from the read the PR watch last saved on
// the bead.
func (d *redWorld) evaluate(t *testing.T) pr.Answer {
	t.Helper()
	ans, err := pr.FromStore(ledger.New(d.store), bead)
	if err != nil {
		t.Fatalf("FromStore: %v", err)
	}
	return ans
}

// A required check that failed for a code cause gets one ask for the head,
// which names the PR, the head, the failing check with its log and the branch
// to fix, and the review run is poured to take it. A later run at the same
// head files none beside it.
func TestACodeFailureFilesOneAskForItsHead(t *testing.T) {
	d := newRed(t)
	d.checks(t, "COMPLETED", check("test", "FAILURE"), check("test-macos", "SUCCESS"))
	red := d.runRed(t)
	is(t, red, pr.ActAsked)
	want := "Required check(s) failing on PR#7 at head " + head + ": test. Run log(s): " + logOf("test") +
		". Fix the failing check(s) on '" + branch + "'."
	if got := d.redAsks(); !slices.Equal(got, []string{want}) {
		t.Fatalf("the act filed %q, want %q", got, want)
	}
	if red := d.runRed(t); red.Action != "" || d.runs.count() != 1 {
		t.Fatalf("a run with the ask open at the head made %+v and poured %d runs, want no act and the one run", red,
			d.runs.count())
	}
	if got := d.redAsks(); len(got) != 1 {
		t.Fatalf("the acts filed %d asks for one head", len(got))
	}
}

// A closed ask at a head still red there files pr-fix-unmoved in place of a
// second ask.
func TestAHeadStillRedAfterItsAskClosedIsGated(t *testing.T) {
	d := newRed(t)
	d.checks(t, "COMPLETED", check("test", "FAILURE"), check("test-macos", "SUCCESS"))
	is(t, d.runRed(t), pr.ActAsked)
	d.closeAsks(t, "2026-11-12T08:59:00Z")
	is(t, d.runRed(t), pr.ActGated)
	if got := d.gates.list(); !slices.Equal(got, []string{bead + " pr-fix-unmoved.7"}) {
		t.Fatalf("the act filed %v, want the unmoved gate", got)
	}
	if got := d.redAsks(); len(got) != 1 {
		t.Fatalf("the act filed a second ask at the head: %q", got)
	}
}

// A closed ask at a head still red there files no gate while another ask is
// open on the bead, such as one a review run left waiting on the tracker of a
// failure the target carries, and pr-fix-unmoved once that ask closes with the
// head still red.
func TestAHeadStillRedWaitsWhileAnotherAskIsOpen(t *testing.T) {
	d := newRed(t)
	d.checks(t, "COMPLETED", check("test", "FAILURE"), check("test-macos", "SUCCESS"))
	is(t, d.runRed(t), pr.ActAsked)
	d.store.Put(fake.Bead{ID: "tk-tracker", Title: "Pre-existing failure: TestTheCap", Status: "open", IssueType: "bug"})
	if _, ok, err := review.FileAsk(ledger.New(d.store), review.AskRequest{Bead: bead, WaitingOn: []string{"tk-tracker"},
		Reason: "Bring '" + branch + "' current by merging origin/main in once tk-tracker fixes test on 'main'."},
		nil); err != nil || !ok {
		t.Fatalf("the waiting ask did not file: %v", err)
	}
	d.closeRedAsks(t, "2026-11-12T08:59:00Z")
	if red := d.runRed(t); red.Action != "" {
		t.Fatalf("a run with another ask open on the bead made %+v, want no act", red)
	}
	if got := d.gates.list(); len(got) != 0 {
		t.Fatalf("the act filed %v while another ask was open", got)
	}
	d.closeAsks(t, "2026-11-12T09:30:00Z")
	is(t, d.runRed(t), pr.ActGated)
	if got := d.gates.list(); !slices.Equal(got, []string{bead + " pr-fix-unmoved.7"}) {
		t.Fatalf("the act filed %v, want the unmoved gate", got)
	}
}

// Three earlier heads that each drew an ask file pr-fix-capped at a fourth red
// head in place of a fourth ask.
func TestARedHeadAfterThreeAskedHeadsIsGated(t *testing.T) {
	d := newRed(t)
	for i, h := range []string{older, later, rewrite} {
		d.askedAt(t, "tk-asked"+string(rune('a'+i)), h, "2026-11-12T07:00:00Z")
	}
	d.checks(t, "COMPLETED", check("test", "FAILURE"), check("test-macos", "SUCCESS"))
	is(t, d.runRed(t), pr.ActGated)
	if got := d.gates.list(); !slices.Equal(got, []string{bead + " pr-fix-capped.7"}) {
		t.Fatalf("the act filed %v, want the capped gate", got)
	}
	if got := d.redAsks(); len(got) != 0 {
		t.Fatalf("the act filed a fourth ask: %q", got)
	}
}

// Two earlier heads leave the third its ask.
func TestARedHeadAfterTwoAskedHeadsIsAsked(t *testing.T) {
	d := newRed(t)
	d.askedAt(t, "tk-askeda", older, "2026-11-12T07:00:00Z")
	d.askedAt(t, "tk-askedb", later, "2026-11-12T07:00:00Z")
	d.checks(t, "COMPLETED", check("test", "FAILURE"), check("test-macos", "SUCCESS"))
	is(t, d.runRed(t), pr.ActAsked)
}

// A deploy's failed check files a gate, approved or not, and no ask.
func TestADeploysFailureIsGated(t *testing.T) {
	d := newRed(t)
	d.unapprove()
	d.checks(t, "COMPLETED", check("test", "SUCCESS"), check("Vercel Preview Deploy", "FAILURE"))
	is(t, d.runRed(t), pr.ActGated)
	if got := d.gates.list(); !slices.Equal(got, []string{bead + " pr-fix-noncode.7"}) || len(d.redAsks()) != 0 {
		t.Fatalf("the act filed %v and the asks %q, want the noncode gate alone", got, d.redAsks())
	}
}

// A required check that failed for a cause no code change fixes asks a person
// only on an approved PR, through the noncode gate, and files no ask, since the
// city re-runs no check. An unapproved PR waits for its review with no gate.
func TestANoncodeFailureIsGatedOnlyOnAnApprovedPR(t *testing.T) {
	d := newRed(t)
	d.checks(t, "COMPLETED", check("test", "CANCELLED"), check("test-macos", "SUCCESS"))
	is(t, d.runRed(t), pr.ActGated)
	if got := d.gates.list(); !slices.Equal(got, []string{bead + " pr-fix-noncode.7"}) || len(d.redAsks()) != 0 {
		t.Fatalf("on an approved PR the act filed %v and the asks %q, want the noncode gate alone", got, d.redAsks())
	}

	e := newRed(t)
	e.unapprove()
	e.checks(t, "COMPLETED", check("test", "TIMED_OUT"), check("test-macos", "SUCCESS"))
	if red := e.runRed(t); red.Action != "" || len(e.gates.list()) != 0 {
		t.Fatalf("on an unapproved PR the act made %+v and filed %v", red, e.gates.list())
	}
}

// Once GitHub reads the PR CLEAN, each red-check gate open on the bead is
// withdrawn, even while a hold set by hand holds the bead, and a gate under
// another key is left. While GitHub reads it BLOCKED, the merge's rule reading
// every required check passed at the head withdraws a gate for a failing
// check alone.
func TestTheRedCheckGatesAreWithdrawnOnceTheChecksPass(t *testing.T) {
	d := newRed(t)
	d.gateOn(t, "tk-g1", "pr-fix-unmoved.7")
	d.gateOn(t, "tk-g2", "pr-check-unreported.7")
	d.gateOn(t, "tk-g3", "review-run-failed")
	d.gateOn(t, "tk-g4", "pr-merge-blocked.7")
	d.edit(t, func(b *fake.Bead) { b.Metadata["merge_hold"] = "operator: wait" })
	red := d.runRed(t)
	is(t, red, pr.ActWithdrawn)
	why := " GitHub reads the PR CLEAN at head " + head
	want := []string{bead + " pr-fix-unmoved.7" + why, bead + " pr-check-unreported.7" + why,
		bead + " pr-merge-blocked.7" + why}
	if got := d.gates.withdrawals(); !slices.Equal(got, want) {
		t.Fatalf("the act withdrew %q, want %q", got, want)
	}
	if !strings.Contains(red.Detail, "tk-g1") || !strings.Contains(red.Detail, "tk-g2") {
		t.Fatalf("the withdrawal names no gate: %s", red.Detail)
	}

	b := newRed(t)
	b.pr.Facts.MergeStateStatus = "BLOCKED"
	b.gateOn(t, "tk-g1", "pr-fix-unmoved.7")
	b.gateOn(t, "tk-g2", "pr-check-unreported.7")
	is(t, b.runRed(t), pr.ActWithdrawn)
	if got := b.gates.withdrawals(); !slices.Equal(got, []string{bead + " pr-fix-unmoved.7 every required check passes " +
		"at head " + head}) {
		t.Fatalf("on a BLOCKED PR the act withdrew %q, want the unmoved gate alone", got)
	}

	// A required check whose newest result failed keeps the gate it files,
	// whatever GitHub reads, so no run withdraws a gate the next files again.
	c := newRed(t)
	c.gateOn(t, "tk-g1", "pr-fix-noncode.7")
	c.gateOn(t, "tk-g2", "pr-merge-blocked.7")
	c.checks(t, "COMPLETED", check("test", "CANCELLED"), check("test-macos", "SUCCESS"))
	is(t, c.runRed(t), pr.ActWithdrawn)
	if got := c.gates.withdrawals(); !slices.Equal(got, []string{bead + " pr-merge-blocked.7 GitHub reads the PR CLEAN " +
		"at head " + head}) {
		t.Fatalf("beside a failed check the act withdrew %q, want the merge-blocked gate alone", got)
	}

	// While a check still fails, which GitHub reads BLOCKED, nothing is
	// withdrawn.
	e := newRed(t)
	e.pr.Facts.MergeStateStatus = "BLOCKED"
	e.gateOn(t, "tk-g1", "pr-fix-unmoved.7")
	e.checks(t, "COMPLETED", check("test", "FAILURE"), check("test-macos", "SUCCESS"))
	if red := e.runRed(t); red.Action != "" || len(e.gates.withdrawals()) != 0 {
		t.Fatalf("a red head made %+v and withdrew %v", red, e.gates.withdrawals())
	}

	// While the merge's rule still holds a required check, nothing is withdrawn,
	// though its newest result passed: an older suite holds a failure of it, or
	// a run of it still going.
	for name, older := range map[string]gh.CheckRun{
		"failed":  check("test", "FAILURE"),
		"running": {Name: "test", Status: "IN_PROGRESS", Required: true},
	} {
		g := newRed(t)
		g.pr.Facts.MergeStateStatus = "BLOCKED"
		g.gateOn(t, "tk-g1", "pr-fix-noncode.7")
		g.pr.Suites[head] = []gh.CheckSuite{
			{ID: 2, Status: "COMPLETED", CreatedAt: "2026-11-12T08:40:00Z", Runs: []gh.CheckRun{check("test", "SUCCESS")}},
			{ID: 1, Status: "IN_PROGRESS", CreatedAt: suiteCreated, Runs: []gh.CheckRun{older, check("test-macos", "SUCCESS")}},
		}
		if red := g.runRed(t); red.Action != "" || len(g.gates.withdrawals()) != 0 {
			t.Fatalf("an older %s result made %+v and withdrew %v", name, red, g.gates.withdrawals())
		}
	}

	// A withdrawal that does not land is a retry, and the next run withdraws.
	f := newRed(t)
	f.gateOn(t, "tk-g1", "pr-fix-unmoved.7")
	f.gates.withdrawErr = errors.New("human-gate: could not resolve the gate")
	is(t, f.runRed(t), pr.ActRetry)
	f.gates.withdrawErr = nil
	is(t, f.runRed(t), pr.ActWithdrawn)
}

// retract closes the gate id as human-gate.sh --retract resolves one: the gate
// closes, its edge on the bead reads closed, and the blocked listing holds the
// bead on it no more.
func (d *redWorld) retract(t *testing.T, id string) {
	t.Helper()
	g, ok := d.store.Row(id)
	if !ok {
		t.Fatalf("the store holds no gate %s", id)
	}
	g.Status, g.ClosedAt = "closed", "2026-11-12T09:00:00Z"
	d.store.Put(g)
	d.edit(t, func(b *fake.Bead) {
		for i := range b.Edges {
			if b.Edges[i].ID == id {
				b.Edges[i].Status, b.Edges[i].ClosedAt = "closed", g.ClosedAt
			}
		}
	})
	d.store.Unlist(bead)
}

// A gate for a blocked merge, either key, is withdrawn once GitHub reads the
// PR DIRTY, whatever holds the bead, and once the withdrawal has freed the
// bead, the next run asks the PR's review run to bring the branch current. A
// merge state GitHub is still computing withdraws nothing, and a conflict
// withdraws no gate for a check that still fails.
func TestAGateForABlockedMergeIsWithdrawnOnceThePRConflicts(t *testing.T) {
	for _, key := range []string{"pr-merge-blocked.7", "pr-check-unreported.7"} {
		t.Run(key, func(t *testing.T) {
			d := newRed(t)
			d.gateOn(t, "tk-g1", key)
			d.pr.Facts.MergeStateStatus = "DIRTY"
			is(t, d.runRed(t), pr.ActWithdrawn)
			if got := d.gates.withdrawals(); !slices.Equal(got, []string{bead + " " + key + " GitHub reads the PR DIRTY " +
				"at head " + head}) {
				t.Fatalf("the act withdrew %q", got)
			}
			if asks := d.redAsks(); len(asks) != 0 {
				t.Fatalf("the withdrawal's run filed %q", asks)
			}
			d.retract(t, "tk-g1")
			is(t, d.runRed(t), pr.ActAsked)
			if asks := d.redAsks(); len(asks) != 1 || !strings.HasPrefix(asks[0], "PR#7 conflicts with 'main' at head "+head) {
				t.Fatalf("once the gate was withdrawn the act filed %q, want the conflict's ask", asks)
			}
		})
	}

	u := newRed(t)
	u.gateOn(t, "tk-g1", "pr-merge-blocked.7")
	u.pr.Facts.MergeStateStatus = "UNKNOWN"
	if red := u.runRed(t); red.Action != "" || len(u.gates.withdrawals()) != 0 {
		t.Fatalf("a merge state still computing made %+v and withdrew %v", red, u.gates.withdrawals())
	}

	f := newRed(t)
	f.gateOn(t, "tk-g1", "pr-fix-unmoved.7")
	f.pr.Facts.MergeStateStatus = "DIRTY"
	f.checks(t, "COMPLETED", check("test", "FAILURE"), check("test-macos", "SUCCESS"))
	if red := f.runRed(t); red.Action != "" || len(f.gates.withdrawals()) != 0 {
		t.Fatalf("a conflict beside a failed check made %+v and withdrew %v", red, f.gates.withdrawals())
	}
}

// A required check's newest result is the one that stands: a failure in a
// newer suite than a pass asks, and so does one a newer run skipped, while a
// failure a newer run passed files nothing. That failure still holds the merge
// by the rule for required checks, so the PR waits for a person, and the board
// reads it needs-attention.
func TestTheNewestResultOfACheckIsTheOneActedOn(t *testing.T) {
	older := gh.CheckSuite{ID: 1, Status: "COMPLETED", CreatedAt: suiteCreated}
	newer := gh.CheckSuite{ID: 2, Status: "COMPLETED", CreatedAt: "2026-11-12T08:40:00Z"}
	for _, c := range []struct {
		name        string
		first, then string
		want        string
	}{
		{"a failure a newer run passed", "FAILURE", "SUCCESS", ""},
		{"a pass a newer run failed", "SUCCESS", "FAILURE", pr.ActAsked},
		{"a failure a newer run skipped", "FAILURE", "SKIPPED", pr.ActAsked},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := newRed(t)
			a, b := older, newer
			a.Runs = []gh.CheckRun{check("test", c.first), check("test-macos", "SUCCESS")}
			b.Runs = []gh.CheckRun{check("test", c.then)}
			d.pr.Suites[head] = []gh.CheckSuite{b, a}
			if red := d.runRed(t); red.Action != c.want {
				t.Fatalf("the act made %+v, want %q", red, c.want)
			}
			if c.want != "" {
				return
			}
			ans := d.evaluate(t)
			if !slices.ContainsFunc(ans.Conditions, func(c pr.Condition) bool { return c.Kind == pr.KindCheckFailed }) {
				t.Fatalf("the evaluator does not hold the older failure: %+v", ans.Conditions)
			}
			if got := prstatus.Render(ans, prstatus.Facts{}); got != prstatus.NeedsAttention {
				t.Fatalf("the board reads the PR %s, want %s", got, prstatus.NeedsAttention)
			}
		})
	}
}

// stuck leaves the PR approved and passed but BLOCKED, with no run of a check
// the base requires at the head: another workflow's suite completed, and the
// suite of GitHub Actions that would run the required checks has stayed queued
// with no check runs since queued.
func (d *redWorld) stuck(t *testing.T, queued string) {
	t.Helper()
	d.pr.Facts.MergeStateStatus = "BLOCKED"
	d.pr.Suites[head] = []gh.CheckSuite{
		{ID: 1, Status: "COMPLETED", CreatedAt: suiteCreated, AppID: actions, App: "github-actions",
			Runs: []gh.CheckRun{{Name: "size", Status: "COMPLETED", Conclusion: "SUCCESS"}}},
		{ID: 2, Status: "QUEUED", CreatedAt: queued, AppID: actions, App: "github-actions"},
	}
}

// A check the base requires that never reports, once the suite of the app the
// base names for it has stayed queued with no check runs for ten minutes,
// asks a person through the unreported gate, which names the checks and that
// suite, and the act moves the PR between draft and ready no more. A PR that
// is not approved, a suite that started its runs, a required check still
// running and a draft each file none.
func TestARequiredCheckThatNeverReportsIsGated(t *testing.T) {
	d := newRed(t)
	d.stuck(t, "2026-11-12T08:55:00Z")
	if red := d.runRed(t); red.Action != "" || len(d.baseReads()) != 0 {
		t.Fatalf("a suite queued for five minutes made %+v and read %v", red, d.baseReads())
	}
	d.at.advance(6 * time.Minute)
	is(t, d.runRed(t), pr.ActGated)
	if got := d.gates.list(); !slices.Equal(got, []string{bead + " pr-check-unreported.7"}) || len(d.stages()) != 0 {
		t.Fatalf("the act filed %v and asked %v, want the unreported gate alone", got, d.stages())
	}
	msg := d.message(t)
	for _, want := range []string{"the check(s) test test-macos, which the base requires, have no run there",
		"check suite 2 of github-actions", "since 2026-11-12T08:55:00Z", "Start the checks by hand",
		"withdrawn once GitHub reads the PR CLEAN or UNSTABLE, once it reads the PR DIRTY"} {
		if !strings.Contains(msg, want) {
			t.Errorf("the gate's message lacks %q: %s", want, msg)
		}
	}
	if got := d.baseReads(); !slices.Equal(got, []string{"CheckSuites", "StatusContexts", "BranchRules",
		"BranchProtection"}) {
		t.Errorf("the act read %v, want the head's checks and the base's rules and protection alone", got)
	}

	for name, change := range map[string]func(*redWorld){
		"unapproved": func(d *redWorld) { d.unapprove() },
		"a started suite": func(d *redWorld) {
			d.pr.Suites[head][1].Runs = []gh.CheckRun{{Name: "lint", Status: "QUEUED"}}
		},
		"a required check still running": func(d *redWorld) {
			d.pr.Suites[head][0].Runs = []gh.CheckRun{{Name: "test", Status: "IN_PROGRESS", Required: true}}
		},
		"a draft": func(d *redWorld) { d.pr.Facts.IsDraft = true },
	} {
		t.Run(name, func(t *testing.T) {
			e := newRed(t)
			e.stuck(t, "2026-11-12T08:40:00Z")
			change(e)
			if red := e.runRed(t); red.Action != "" || len(e.baseReads()) != 0 {
				t.Fatalf("the act made %+v and read %v", red, e.baseReads())
			}
		})
	}
}

// A required check whose every run at the head was skipped holds the PR by
// the evaluator's rule, which counts a skip as no result, though GitHub counts
// it as passing. A PR GitHub reads BLOCKED that way waits for a run like any
// PR the evaluator holds, so the act reads nothing, files no gate, claims no
// check unreported and asks for no merge, whatever suite of its app sits
// queued.
func TestABlockedPRWhoseRequiredChecksWereSkippedWaitsForARun(t *testing.T) {
	d := newRed(t)
	d.stuck(t, "2026-11-12T08:40:00Z")
	skipped := func(name string) gh.CheckRun {
		return gh.CheckRun{Name: name, Status: "COMPLETED", Conclusion: "SKIPPED", Required: true}
	}
	d.pr.Suites[head][0].Runs = []gh.CheckRun{skipped("test"), skipped("test-macos")}
	if red := d.runRed(t); red.Action != "" || len(d.gates.list()) != 0 || len(d.baseReads()) != 0 || len(d.github.Asks()) != 0 {
		t.Fatalf("the act made %+v, filed %v, read %v and asked %v", red, d.gates.list(), d.baseReads(), asks(d.github))
	}
}

// A check suite of an app no rule names is never given as a gate's cause,
// though it has stayed queued with no check runs: the unreported gate names
// the checks the base requires, and a stuck suite only of the app the base
// names for them.
func TestAnUnrequiredSuiteIsNeverTheCause(t *testing.T) {
	d := newRed(t)
	d.requires("test")
	d.pr.Facts.MergeStateStatus = "BLOCKED"
	d.pr.Suites[head] = []gh.CheckSuite{
		{ID: 7, Status: "QUEUED", CreatedAt: suiteCreated, AppID: idleApp, App: "idle"},
		{ID: 8, Status: "COMPLETED", CreatedAt: suiteCreated, AppID: actions, App: "github-actions",
			Runs: []gh.CheckRun{{Name: "lint", Status: "COMPLETED", Conclusion: "SUCCESS"}}},
	}
	is(t, d.runRed(t), pr.ActGated)
	msg := d.message(t)
	if !strings.Contains(msg, "the check(s) test, which the base requires, have no run there.") ||
		strings.Contains(msg, "check suite") {
		t.Fatalf("the gate blames a suite of an app no rule names: %s", msg)
	}

	e := newRed(t)
	e.requires("test")
	e.pr.Facts.MergeStateStatus = "BLOCKED"
	e.pr.Suites[head] = []gh.CheckSuite{
		{ID: 7, Status: "QUEUED", CreatedAt: suiteCreated, AppID: idleApp, App: "idle"},
		{ID: 9, Status: "QUEUED", CreatedAt: suiteCreated, AppID: actions, App: "github-actions"},
	}
	is(t, e.runRed(t), pr.ActGated)
	if msg := e.message(t); !strings.Contains(msg, "check suite 9 of github-actions") || strings.Contains(msg, "suite 7") {
		t.Fatalf("the gate names the wrong suite: %s", msg)
	}
}

// A check a legacy protection requires is required where the protection
// enforces it, and not where its enforcement is off. A check whose app no rule
// names is never given a suite as its cause, a queued suite with no app of its
// own included, as one saved before the read kept apps.
func TestALegacyProtectionsCheckIsRequiredWhereItIsEnforced(t *testing.T) {
	d := newRed(t)
	d.noChecksRequired()
	d.base().Protection = map[string]*gh.BranchProtection{"main": {Enabled: true, Enforcement: "non_admins",
		Checks: []gh.RequiredCheck{{Context: "build"}}}}
	d.pr.Suites[head] = append(d.pr.Suites[head], gh.CheckSuite{ID: 9, Status: "QUEUED", CreatedAt: suiteCreated})
	is(t, d.runRed(t), pr.ActGated)
	if got := d.gates.list(); !slices.Equal(got, []string{bead + " pr-check-unreported.7"}) {
		t.Fatalf("the act filed %v, want the unreported gate", got)
	}
	if msg := d.message(t); !strings.Contains(msg, "the check(s) build, which the base requires, have no run there.") ||
		strings.Contains(msg, "check suite") {
		t.Fatalf("the gate's message names no legacy check, or a suite of no named app: %s", msg)
	}

	e := newRed(t)
	e.noChecksRequired()
	e.base().Protection = map[string]*gh.BranchProtection{"main": {Enabled: true, Enforcement: "off",
		Checks: []gh.RequiredCheck{{Context: "build"}}}}
	is(t, e.runRed(t), pr.ActRequested)
	if got := e.gates.list(); len(got) != 0 {
		t.Fatalf("a protection that enforces no check drew %v, want the merge asked for", got)
	}
}

// noChecksRequired is a base that requires no check, at a head whose only
// check runs no rule requires, beside a suite of an app that never starts one:
// GitHub reads the approved PR BLOCKED, and the merge GitHub tested writes the
// workflow files the base's tip holds.
func (d *redWorld) noChecksRequired() {
	d.requires()
	d.pr.Facts.MergeStateStatus = "BLOCKED"
	d.pr.ReviewDecision = "APPROVED"
	d.pr.Suites[head] = []gh.CheckSuite{
		{ID: 7, Status: "QUEUED", CreatedAt: suiteCreated, AppID: idleApp, App: "idle"},
		{ID: 8, Status: "COMPLETED", CreatedAt: suiteCreated, AppID: actions, App: "github-actions",
			Runs: []gh.CheckRun{{Name: "check", Status: "COMPLETED", Conclusion: "SUCCESS"},
				{Name: "installed-package", Status: "COMPLETED", Conclusion: "SUCCESS"}}},
	}
	files := func() []gh.TreeFile {
		return []gh.TreeFile{{Path: ".github/workflows/ci.yml", Oid: "ci-on-main"},
			{Path: ".github/workflows/publish.yml", Oid: "publish"}}
	}
	d.pr.TestMerge = &gh.TestMerge{Commit: "test-merge", BaseTip: "main-tip", Files: files(), BaseFiles: files()}
	d.base().Branches = map[string]map[string]string{"main": {".github/workflows/ci.yml": "ci-on-main"}}
}

// A base that requires no check draws no claim that a required check has not
// reported, whatever suite sits queued at the head: with nothing the city
// checked unmet, the act asks GitHub for the merge, and files no gate. A gate
// open from an earlier act holds the bead while GitHub reads the PR BLOCKED,
// and is withdrawn once GitHub reads it CLEAN.
func TestABaseThatRequiresNoCheckDrawsNoUnreportedClaim(t *testing.T) {
	d := newRed(t)
	d.noChecksRequired()
	is(t, d.runRed(t), pr.ActRequested)
	if got := d.gates.list(); len(got) != 0 {
		t.Fatalf("the act filed %v, want the merge asked for", got)
	}

	e := newRed(t)
	e.noChecksRequired()
	e.gateOn(t, "tk-g1", "pr-merge-blocked.7")
	if red := e.runRed(t); red.Action != "" || len(e.gates.withdrawals()) != 0 || len(e.baseReads()) != 0 {
		t.Fatalf("while GitHub reads the PR BLOCKED the act made %+v, withdrew %v and read %v", red, e.gates.withdrawals(),
			e.baseReads())
	}
	e.pr.Facts.MergeStateStatus = "CLEAN"
	is(t, e.runRed(t), pr.ActWithdrawn)
	if got := e.gates.withdrawals(); !slices.Equal(got, []string{bead + " pr-merge-blocked.7 GitHub reads the PR CLEAN " +
		"at head " + head}) {
		t.Fatalf("the act withdrew %q", got)
	}
}

// notMergeable is GitHub's refusal of a merge in the words GitHub gave one it
// refused (internal/gh/testdata/merge-not-mergeable.json).
func notMergeable() error { return &gh.Rejection{Messages: []string{"Pull Request is not mergeable"}} }

// An approved PR GitHub reads BLOCKED with nothing the city checks holding it
// lands, whether GitHub's state was stale or the rule that held it has been
// met since: the one-PR update re-reads the PR first, as before any merge, and
// the act then asks GitHub to merge it, pinned to the head that read judged
// and under the subject the bead composes to, once GitHub says the city's
// login is held to the base's rules. The next run lands the merge.
func TestABlockedPRNothingHoldsIsMergedAndLands(t *testing.T) {
	d := newRed(t)
	d.noChecksRequired()
	red := d.runRed(t)
	is(t, red, pr.ActRequested)
	asked := d.github.Asks()
	if len(asked) != 1 || asked[0].Method != "MergePullRequest" || asked[0].Head != head ||
		!strings.HasSuffix(asked[0].Headline, "("+bead+") (#7)") {
		t.Fatalf("asked %+v, want one merge pinned to %s under the bead's subject", asked, head)
	}
	reads := d.runReads()
	if reread, bypass := slices.Index(reads, "PullRequestPart+checks"), slices.Index(reads, "CanBypass"); reread < 0 ||
		bypass < reread {
		t.Fatalf("the act read %v, want the one-PR update's re-read before the merge's own reads", reads)
	}
	if got := d.gates.list(); len(got) != 0 || !strings.Contains(red.Detail, "under the subject") {
		t.Fatalf("the act filed %v and said %q", got, red.Detail)
	}
	is(t, d.once(t), pr.ActLanded)
}

// A merge GitHub refuses is a question for a person in GitHub's own words: the
// pr-merge-blocked gate quotes them beside what the city checked, and says
// what a person can do and what the city does once it is cleared. A refusal
// after which the PR reads at another head files no gate, since the next run
// decides on that head, and a request whose answer did not arrive, which may
// still take effect, is a retry that files nothing.
func TestAMergeGitHubRefusesIsAQuestionInGitHubsWords(t *testing.T) {
	d := newRed(t)
	d.noChecksRequired()
	d.github.Fail["MergePullRequest"] = notMergeable()
	is(t, d.runRed(t), pr.ActGated)
	if got := d.gates.list(); !slices.Equal(got, []string{bead + " pr-merge-blocked.7"}) {
		t.Fatalf("the act filed %v, want the merge-blocked gate", got)
	}
	msg := d.message(t)
	for _, want := range []string{"every check the base requires has reported there, but GitHub reads it BLOCKED to the city",
		`so it asked GitHub to merge the PR, and GitHub refused: "Pull Request is not mergeable".`,
		"or merge the PR yourself", "the base's rules and protection, which require no check",
		"GitHub's review decision, APPROVED", "which a branch already holds",
		"withdrawn once GitHub reads the PR CLEAN or UNSTABLE, once it reads the PR DIRTY",
		"asks GitHub to merge the PR, and files the gate again with GitHub's words if GitHub refuses"} {
		if !strings.Contains(msg, want) {
			t.Errorf("the gate's message lacks %q: %s", want, msg)
		}
	}
	for _, not := range []string{"Start the checks", "check suite", "have no run", "deletion", "non_fast_forward",
		"read what GitHub says holds the merge"} {
		if strings.Contains(msg, not) {
			t.Errorf("the gate's message holds %q: %s", not, msg)
		}
	}

	e := newRed(t)
	e.noChecksRequired()
	e.github.OnMerge = func(_ string, p *ghfake.PR, _ string) error {
		p.Facts.HeadRefOid = other
		return &gh.Rejection{Messages: []string{"Head branch was modified. Review and try the merge again."}}
	}
	red := e.runRed(t)
	is(t, red, pr.ActChecked)
	if got := e.gates.list(); len(got) != 0 || !strings.Contains(red.Detail, "reads open at head "+other) {
		t.Fatalf("a refusal of a head pushed over filed %v and said %q", got, red.Detail)
	}

	f := newRed(t)
	f.noChecksRequired()
	f.github.Fail["MergePullRequest"] = errors.New("gh: the call was stopped: context deadline exceeded")
	is(t, f.runRed(t), pr.ActRetry)
	if got := f.gates.list(); len(got) != 0 {
		t.Fatalf("a request whose answer did not arrive filed %v", got)
	}
}

// A city login that may merge a PR past its base's rules asks GitHub for no
// merge of a PR GitHub reads BLOCKED, since GitHub would not hold that merge
// to the rule that holds the PR: the act files pr-merge-blocked, saying so.
func TestALoginThatMayBypassTheRulesAsksForNoMerge(t *testing.T) {
	d := newRed(t)
	d.noChecksRequired()
	d.pr.CanBypass = true
	is(t, d.runRed(t), pr.ActGated)
	if len(d.github.Asks()) != 0 {
		t.Fatalf("a login that may bypass the rules asked %v", asks(d.github))
	}
	if msg := d.message(t); !strings.Contains(msg, "its GitHub login may merge the PR past the base's rules, so it "+
		"asked for no merge") {
		t.Fatalf("the gate's message does not say why no merge was asked: %s", msg)
	}
}

// The merge of a PR GitHub reads BLOCKED waits, with no read of GitHub and no
// gate, for whatever else the evaluator finds unmet, such as a wait on other
// work, and while a stay's gate names the bead, which the record's act
// resolves before any merge.
func TestABlockedPRsMergeWaitsForWhatElseHoldsIt(t *testing.T) {
	for name, change := range map[string]func(*redWorld, *testing.T){
		"a wait on other work": func(d *redWorld, t *testing.T) {
			d.store.Put(fake.Bead{ID: "tk-other", Title: "other work", Status: "open", IssueType: "task"})
			d.edit(t, func(b *fake.Bead) {
				b.Edges = append(b.Edges, gcbd.Edge{Type: gcbd.EdgeBlocks, ID: "tk-other", Title: "other work",
					Status: "open", IssueType: "task"})
			})
			d.store.List(bead, "tk-other")
		},
		"a stay's gate": func(d *redWorld, t *testing.T) {
			d.store.Put(fake.Bead{ID: stayConv, Title: "the conversation", Status: "open", IssueType: "task",
				Assignee: "gc-toolkit/gc-toolkit." + stayConv})
			promise(t, d.land, bead)
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := newRed(t)
			d.noChecksRequired()
			change(d, t)
			red := d.runRed(t)
			if red.Action != "" || len(d.gates.list()) != 0 || len(d.baseReads()) != 0 || len(d.github.Asks()) != 0 {
				t.Fatalf("the act made %+v, filed %v, read %v and asked %v", red, d.gates.list(), d.baseReads(),
					asks(d.github))
			}
		})
	}
}

// Where the base requires a merge queue, the act adds a PR GitHub reads
// BLOCKED to the queue, pinned to its head, and leaves the PR to the queue
// once GitHub holds it there, as the record's act leaves a queued PR: the next
// run reads nothing of GitHub and asks for nothing.
func TestABlockedPRInItsBasesMergeQueueIsLeftToTheQueue(t *testing.T) {
	d := newRed(t)
	d.noChecksRequired()
	d.pr.Facts.MergeQueueEnabled = true
	is(t, d.runRed(t), pr.ActRequested)
	if asked := d.github.Asks(); len(asked) != 1 || asked[0].Method != "EnqueuePullRequest" || asked[0].Head != head {
		t.Fatalf("asked %+v, want one enqueue pinned to %s", asked, head)
	}
	if red := d.runRed(t); red.Action != "" || len(d.github.Asks()) != 1 || len(d.baseReads()) != 0 ||
		len(d.gates.list()) != 0 {
		t.Fatalf("with the PR in the queue, the act made %+v, asked %v, read %v and filed %v", red, asks(d.github),
			d.baseReads(), d.gates.list())
	}
}

// A merge that would write a workflow file no branch holds, with a token that
// lacks GitHub's workflow scope, is named as what holds the PR. A branch that
// holds the file, a token with the scope and a token whose scopes GitHub does
// not list each name no such cause.
func TestAWorkflowFileTheTokenMayNotWriteIsNamed(t *testing.T) {
	d := newRed(t)
	d.noChecksRequired()
	d.pr.TestMerge.Files[0].Oid = "ci-merged"
	is(t, d.runRed(t), pr.ActGated)
	msg := d.message(t)
	for _, want := range []string{"What holds it: the city's GitHub token lacks the workflow scope (it has read:org, repo), " +
		"and the merge would write .github/workflows/ci.yml with contents no branch holds",
		"To land it, merge the PR yourself, which no OAuth scope limits, or give the city's login the workflow scope."} {
		if !strings.Contains(msg, want) {
			t.Errorf("the gate's message lacks %q: %s", want, msg)
		}
	}
	if strings.Contains(msg, "publish.yml") || strings.Contains(msg, "Start the checks") {
		t.Errorf("the gate names a file the merge leaves as it is, or a restart: %s", msg)
	}
	if got := d.baseReads(); !slices.Equal(got, []string{"CheckSuites", "StatusContexts", "BranchRules",
		"BranchProtection", "Scopes", "TestMerge", "BranchesHolding"}) {
		t.Errorf("the act read %v", got)
	}

	for name, c := range map[string]struct {
		change func(*redWorld)
		says   string
		reads  []string
	}{
		"a branch holds it": {func(d *redWorld) {
			d.base().Branches["polecat/tk-1"] = map[string]string{".github/workflows/ci.yml": "ci-merged"}
		},
			"which a branch already holds", []string{"CheckSuites", "StatusContexts", "BranchRules", "BranchProtection",
				"Scopes", "TestMerge", "BranchesHolding", "CanBypass"}},
		"the token has the scope": {func(d *redWorld) { d.github.TokenScopes = []string{"repo", "workflow"} },
			"the token's scopes, which include workflow", []string{"CheckSuites", "StatusContexts", "BranchRules",
				"BranchProtection", "Scopes", "CanBypass"}},
		"GitHub lists no scopes": {func(d *redWorld) { d.github.ScopesUnlisted = true },
			"which GitHub does not list", []string{"CheckSuites", "StatusContexts", "BranchRules", "BranchProtection",
				"Scopes", "CanBypass"}},
	} {
		t.Run(name, func(t *testing.T) {
			e := newRed(t)
			e.noChecksRequired()
			e.pr.TestMerge.Files[0].Oid = "ci-merged"
			c.change(e)
			e.github.Fail["MergePullRequest"] = notMergeable()
			is(t, e.runRed(t), pr.ActGated)
			msg := e.message(t)
			if strings.Contains(msg, "lacks the workflow scope") || !strings.Contains(msg, c.says) {
				t.Fatalf("the gate's message names the scope as the cause, or lacks %q: %s", c.says, msg)
			}
			if got := e.baseReads(); !slices.Equal(got, c.reads) {
				t.Errorf("the act read %v, want %v", got, c.reads)
			}
		})
	}
}

// Every cause the act finds holding an approved PR is named with what a person
// can do: a review decision other than an approval, threads a rule requires
// resolved, and a required commit status that failed, as the act read the
// statuses with the checks at the head. Threads no rule requires resolved name
// no cause, and a status that reports a required check is no check that has
// not reported.
func TestEachCauseHoldingTheMergeIsNamed(t *testing.T) {
	d := newRed(t)
	d.noChecksRequired()
	d.pr.ReviewDecision = "REVIEW_REQUIRED"
	d.base().Rules["main"][2].ThreadResolution = true
	unresolved := func() []gh.Thread {
		return []gh.Thread{{ID: "PRRT_1", Comments: []gh.Comment{{ID: 1, NodeID: "c1", Author: "operator",
			Body: "one question", CreatedAt: "2026-11-12T01:00:00Z", UpdatedAt: "2026-11-12T01:00:00Z",
			ViewerReactions: []string{"EYES"}}}}}
	}
	d.pr.Threads = unresolved()
	is(t, d.runRed(t), pr.ActGated)
	msg := d.message(t)
	for _, want := range []string{"GitHub's review decision is REVIEW_REQUIRED, though the city counts an approval",
		"a rule requires every review thread resolved, and 1 are not", "give the review GitHub asks for on the PR's page",
		"resolve the threads"} {
		if !strings.Contains(msg, want) {
			t.Errorf("the gate's message lacks %q: %s", want, msg)
		}
	}

	e := newRed(t)
	e.noChecksRequired()
	e.base().Rules["main"] = append(e.base().Rules["main"], gh.BranchRule{Type: "required_status_checks",
		Checks: []gh.RequiredCheck{{Context: "ci/status"}}})
	e.pr.Statuses = map[string]int{"FAILURE": 1}
	e.base().Statuses = map[string][]gh.StatusContext{head: {{Context: "ci/status", State: "FAILURE"}}}
	is(t, e.runRed(t), pr.ActGated)
	if got := e.gates.list(); !slices.Equal(got, []string{bead + " pr-merge-blocked.7"}) {
		t.Fatalf("a status that reported drew %v, want the merge-blocked gate", got)
	}
	if msg := e.message(t); !strings.Contains(msg, "the commit status ci/status, which the base requires, reads FAILURE") {
		t.Fatalf("the gate's message names no failed status: %s", msg)
	}

	f := newRed(t)
	f.noChecksRequired()
	f.pr.ReviewDecision = "CHANGES_REQUESTED"
	f.pr.Threads = unresolved()
	is(t, f.runRed(t), pr.ActGated)
	msg = f.message(t)
	if !strings.Contains(msg, "GitHub's review decision is CHANGES_REQUESTED, though the city counts an approval") ||
		strings.Contains(msg, "resolve the threads") || strings.Contains(msg, "review thread") {
		t.Fatalf("the gate's message names no review decision, or threads no rule requires resolved: %s", msg)
	}
}

// A PR GitHub holds back waits, with no read of its base, while anything at its
// head can still report, a commit status pending there included, while the
// city owes it work, as an open ask on the bead, a post the city has not taken
// or a thread awaiting the city's answer, and while no review result passed at
// its head.
func TestABlockedPRWaitsWhileItsHeadOrTheCityCanStillMoveIt(t *testing.T) {
	for name, change := range map[string]func(*redWorld, *testing.T){
		"a suite still running": func(d *redWorld, _ *testing.T) {
			d.pr.Suites[head][1] = gh.CheckSuite{ID: 8, Status: "IN_PROGRESS", CreatedAt: suiteCreated, AppID: actions,
				Runs: []gh.CheckRun{{Name: "check", Status: "IN_PROGRESS"}}}
		},
		"a status still pending": func(d *redWorld, _ *testing.T) { d.pr.Statuses = map[string]int{"PENDING": 1} },
		"an open ask": func(d *redWorld, t *testing.T) {
			if _, ok, err := review.FileAsk(ledger.New(d.store), review.AskRequest{Bead: bead,
				Reason: "Answer the operator's question on '" + branch + "'."}, nil); err != nil || !ok {
				t.Fatalf("the ask did not file: %v", err)
			}
		},
		"a post the city has not taken": func(d *redWorld, _ *testing.T) {
			d.pr.Comments = []gh.IssueComment{{ID: 90, NodeID: "IC_90", Author: "operator", Body: "one more thing",
				CreatedAt: "2026-11-12T02:00:00Z", UpdatedAt: "2026-11-12T02:00:00Z"}}
		},
		"a thread awaiting the city's answer": func(d *redWorld, _ *testing.T) {
			d.pr.Threads = []gh.Thread{{ID: "PRRT_1", Comments: []gh.Comment{{ID: 1, NodeID: "c1", Author: "operator",
				Body: "one question", CreatedAt: "2026-11-12T01:00:00Z", UpdatedAt: "2026-11-12T01:00:00Z",
				ViewerReactions: []string{"EYES"}}}}}
			d.rule.awaits["PRRT_1"] = true
		},
		"no review result passed at the head": func(d *redWorld, t *testing.T) {
			d.edit(t, func(b *fake.Bead) { delete(b.Metadata, "review_results") })
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := newRed(t)
			d.noChecksRequired()
			change(d, t)
			if red := d.runRed(t); red.Action != "" || len(d.gates.list()) != 0 || len(d.baseReads()) != 0 {
				t.Fatalf("the act made %+v, filed %v and read %v", red, d.gates.list(), d.baseReads())
			}
		})
	}
}

// draftedChecks are the check suites at the head of a PR a review round
// returned to draft: its required checks lint, test and test-macos ran there
// and were skipped, beside a run no rule requires that passed, one it skipped,
// and a suite of an app that never starts a check run.
func draftedChecks() []gh.CheckSuite {
	skipped := func(name string, required bool) gh.CheckRun {
		return gh.CheckRun{Name: name, Status: "COMPLETED", Conclusion: "SKIPPED", Required: required}
	}
	return []gh.CheckSuite{
		{ID: 132969425288, Status: "QUEUED", CreatedAt: "2026-11-12T08:35:33Z", AppID: idleApp, App: "claude"},
		{ID: 132969444437, Status: "COMPLETED", CreatedAt: "2026-11-12T08:35:37Z", AppID: actions, App: "github-actions",
			Runs: []gh.CheckRun{{Name: "Start the size check", Status: "COMPLETED", Conclusion: "SUCCESS"}}},
		{ID: 132969444500, Status: "COMPLETED", CreatedAt: "2026-11-12T08:35:37Z", AppID: actions, App: "github-actions",
			Runs: []gh.CheckRun{skipped("test", true), skipped("test-macos", true)}},
		{ID: 132969444528, Status: "COMPLETED", CreatedAt: "2026-11-12T08:35:37Z", AppID: actions, App: "github-actions",
			Runs: []gh.CheckRun{skipped("lint", true)}},
		{ID: 132969444531, Status: "COMPLETED", CreatedAt: "2026-11-12T08:35:37Z", AppID: actions, App: "github-actions",
			Runs: []gh.CheckRun{skipped("govulncheck", false)}},
	}
}

// readiedChecks are the suites the PR's ready transition starts at the same
// head, each of its runs in status: lint, test and test-macos run again, and
// govulncheck, which no rule requires, has passed.
func readiedChecks(status string) []gh.CheckSuite {
	run := func(name string) gh.CheckRun {
		r := gh.CheckRun{Name: name, Status: status, Required: true}
		if status == "COMPLETED" {
			r.Conclusion = "SUCCESS"
		}
		return r
	}
	return []gh.CheckSuite{
		{ID: 132976092346, Status: "COMPLETED", CreatedAt: "2026-11-12T08:58:26Z", AppID: actions, App: "github-actions",
			Runs: []gh.CheckRun{{Name: "govulncheck", Status: "COMPLETED", Conclusion: "SUCCESS"}}},
		{ID: 132976092352, Status: status, CreatedAt: "2026-11-12T08:58:26Z", AppID: actions, App: "github-actions",
			Runs: []gh.CheckRun{run("test"), run("test-macos")}},
		{ID: 132976092766, Status: status, CreatedAt: "2026-11-12T08:58:26Z", AppID: actions, App: "github-actions",
			Runs: []gh.CheckRun{run("lint")}},
	}
}

// readyBehindItsChecks leaves the PR watch's saved read as it stands once a
// ready transition reaches the PR part before the checks part. The PR is a
// draft whose required checks were skipped at its head, and the watch saves
// it. Then it is marked ready, which GitHub reads BLOCKED, and now sets what
// GitHub holds at the head by then. The watch's next update finds GitHub's
// signs still showing the draft and its checks, so it reads the PR part alone
// and saves the ready PR beside the draft's checks.
func (d *redWorld) readyBehindItsChecks(t *testing.T, now func()) {
	t.Helper()
	d.requires("lint", "test", "test-macos")
	d.pr.Facts.IsDraft = true
	d.pr.Suites[head] = draftedChecks()
	d.refresh(t)
	d.github.OnRead = func(method string, p *ghfake.PR) {
		if method == "PullRequestPart" {
			p.Facts.IsDraft, p.Facts.MergeStateStatus = false, "BLOCKED"
			now()
		}
	}
	d.refresh(t)
	d.github.OnRead = nil
	var saved pr.SavedRead
	if err := json.Unmarshal([]byte(d.savedMD(t)["pr_github_read"]), &saved); err != nil {
		t.Fatalf("the saved read does not decode: %v", err)
	}
	if saved.PR.MergeState != "BLOCKED" || saved.PR.Draft || slices.ContainsFunc(saved.Checks.Runs,
		func(r pr.RequiredRun) bool { return r.Conclusion != "SKIPPED" }) {
		t.Fatalf("the saved read is not the ready PR beside the draft's checks: %+v %+v", *saved.PR, saved.Checks.Runs)
	}
}

// A PR GitHub reads BLOCKED once it is marked ready, whose saved read still
// holds the draft's skipped checks, waits for its checks by the evaluator's
// rule, so the act files no gate and reads nothing of GitHub. Once the PR
// watch saves the running checks, the act owes nothing while they run, so when
// GitHub then reads the PR DIRTY, nothing holds the bead and the act asks the
// PR's review run to bring the branch current.
func TestABlockedPRWaitsForTheChecksItsReadyTransitionStarts(t *testing.T) {
	d := newRed(t)
	d.readyBehindItsChecks(t, func() { d.pr.Suites[head] = append(draftedChecks(), readiedChecks("IN_PROGRESS")...) })
	red, _ := redOutcome(t, d.reconcile(t, pr.Options{}))
	if red.Action != "" || len(d.gates.list()) != 0 || len(d.runReads()) != 0 {
		t.Fatalf("the act made %+v, filed %v and read %v", red, d.gates.list(), d.runReads())
	}

	if red := d.runRed(t); red.Action != "" || len(d.baseReads()) != 0 {
		t.Fatalf("with the running checks saved, the act made %+v and read %v", red, d.baseReads())
	}
	d.pr.Suites[head] = append(draftedChecks(), readiedChecks("COMPLETED")...)
	d.pr.Facts.MergeStateStatus = "DIRTY"
	is(t, d.runRed(t), pr.ActAsked)
	if asks := d.redAsks(); len(asks) != 1 || !strings.HasPrefix(asks[0], "PR#7 conflicts with 'main'") ||
		len(d.gates.list()) != 0 {
		t.Fatalf("the act filed %q and the gates %v, want the conflict's ask alone", asks, d.gates.list())
	}
}

// Whatever the checks read at the head under the record lock show that the
// one-PR update's re-read does not hold, such as a commit status still pending
// that the read counted before it posted, a required check that failed once
// the re-read was saved, or a check the base came to require whose one result
// there is a skip, which the evaluator's rule counts as no result, the act
// files nothing and asks for no merge in the run that reads them, and the next
// run decides again.
func TestTheChecksReadAtTheHeadHoldBackTheGate(t *testing.T) {
	for name, c := range map[string]struct {
		now  func(*redWorld)
		says string
	}{
		"a commit status still pending": {func(d *redWorld) {
			d.base().Statuses = map[string][]gh.StatusContext{head: {{Context: "preview", State: "PENDING"}}}
		}, "a commit status is still pending at the head"},
		"a required check failed": {func(d *redWorld) {
			d.pr.Suites[head] = append(d.pr.Suites[head], gh.CheckSuite{ID: 132976092766, Status: "COMPLETED",
				CreatedAt: "2026-11-12T08:58:26Z", AppID: actions, App: "github-actions",
				Runs: []gh.CheckRun{check("test", "FAILURE")}})
		}, "required check(s) test failed at head " + head},
		"a newly required check skipped": {func(d *redWorld) {
			d.requires("test", "test-macos", "lint")
			d.pr.Suites[head] = append(d.pr.Suites[head], gh.CheckSuite{ID: 132976092766, Status: "COMPLETED",
				CreatedAt: "2026-11-12T08:58:26Z", AppID: actions, App: "github-actions",
				Runs: []gh.CheckRun{check("lint", "SKIPPED")}})
		}, "required check lint has only skipped or cancelled results at the head, so it waits for a run"},
	} {
		t.Run(name, func(t *testing.T) {
			d := newRed(t)
			d.pr.Facts.MergeStateStatus = "BLOCKED"
			d.refresh(t)
			d.github.OnRead = func(method string, _ *ghfake.PR) {
				if method == "Conversation" {
					c.now(d)
				}
			}
			red, _ := redOutcome(t, d.reconcile(t, pr.Options{}))
			is(t, red, pr.ActChecked)
			if !strings.Contains(red.Detail, c.says) || len(d.gates.list()) != 0 || len(d.redAsks()) != 0 ||
				len(d.github.Asks()) != 0 {
				t.Fatalf("the act made %+v, filed %v, asked %q and requested %v", red, d.gates.list(), d.redAsks(),
					asks(d.github))
			}
			if got := d.baseReads(); !slices.Equal(got, []string{"CheckSuites", "StatusContexts"}) {
				t.Fatalf("the act read %v, want the head's checks alone", got)
			}
		})
	}
}

// A read of the base GitHub refused is a fact the gate names, and the gate
// claims nothing that read would have shown, such as which checks the base
// requires. With nothing else found holding the merge, the act asks GitHub for
// it, and the gate it files on GitHub's refusal names the refused read beside
// GitHub's words. A read GitHub did not answer is a retry that files nothing.
func TestARefusedReadOfTheBaseIsNamedAndOneUnansweredIsARetry(t *testing.T) {
	d := newRed(t)
	d.noChecksRequired()
	d.github.Fail["BranchRules"] = errors.New("gh: Upgrade to GitHub Pro or make this repository public to enable this " +
		"feature. (HTTP 403)")
	d.github.Fail["MergePullRequest"] = notMergeable()
	is(t, d.runRed(t), pr.ActGated)
	msg := d.message(t)
	if !strings.Contains(msg, "GitHub refused the read of the rules of main: gh: Upgrade to GitHub Pro") ||
		strings.Contains(msg, "which require no check") || strings.Contains(msg, "every check the base requires") {
		t.Fatalf("the gate's message does not name the refused read, or claims what the base requires: %s", msg)
	}

	e := newRed(t)
	e.noChecksRequired()
	e.github.Fail["BranchProtection"] = errors.New("gh: HTTP 502")
	is(t, e.runRed(t), pr.ActRetry)
	if got := e.gates.list(); len(got) != 0 {
		t.Fatalf("a read that did not answer filed %v", got)
	}
}

// A PR that merges is landed with each red-check gate on its bead withdrawn
// first, since bd refuses to close a bead a live gate holds, one that closes
// unmerged has them withdrawn beside its exception's gate, and one a ruling
// retired has them withdrawn before the disposition writer closes its bead.
func TestAMergedOrClosedPRsRedCheckGatesAreWithdrawnFirst(t *testing.T) {
	d := newRed(t)
	d.gateOn(t, "tk-g1", "pr-check-unreported.7")
	d.store.BeforeUpdate = func(_ string, args []string) error {
		if slices.Contains(args, "--status=closed") && len(d.gates.withdrawals()) == 0 {
			return errors.New("exit status 1: Error: cannot close blocked issue: " + bead + " is blocked by [tk-g1]")
		}
		return nil
	}
	mergedOnGitHub(d.land, head)
	out := d.once(t)
	is(t, out, pr.ActLanded)
	if got := d.gates.withdrawals(); !slices.Equal(got, []string{bead + " pr-check-unreported.7 PR #7 merged to main at " +
		merged[:8]}) {
		t.Fatalf("the landing withdrew %q", got)
	}
	if !strings.Contains(out.Detail, "pr-check-unreported.7 (tk-g1)") || d.row(t).Status != "closed" {
		t.Fatalf("the landing left the bead %s: %s", d.row(t).Status, out.Detail)
	}

	e := newRed(t)
	e.gateOn(t, "tk-g1", "pr-merge-blocked.7")
	e.pr.Facts.State = "CLOSED"
	is(t, e.once(t), pr.ActExcepted)
	if got := e.gates.withdrawals(); !slices.Equal(got, []string{bead + " pr-merge-blocked.7 PR #7 closed without merging"}) {
		t.Fatalf("the close withdrew %q", got)
	}

	f := newRed(t)
	f.gateOn(t, "tk-g1", "pr-check-unreported.7")
	f.gates.withdrawErr = errors.New("human-gate: could not resolve the gate")
	mergedOnGitHub(f.land, head)
	is(t, f.once(t), pr.ActRetry)
	if b := f.row(t); b.Status != "blocked" || b.Metadata["merge_result"] != "pull_request_pending" {
		t.Fatalf("a withdrawal that did not land left the bead %s at %s", b.Status, b.Metadata["merge_result"])
	}

	g := newRed(t)
	r := &rehome{store: g.store}
	g.l.Dispositions = r
	g.edit(t, func(b *fake.Bead) {
		b.Metadata["gc.pr_close_disposition_kind"] = "not-needed"
		b.Metadata["gc.pr_close_disposition_successor"] = conversation
	})
	g.gateOn(t, "tk-g1", "pr-merge-blocked.7")
	g.pr.Facts.State = "CLOSED"
	is(t, g.once(t), pr.ActDisposed)
	if got := g.gates.withdrawals(); len(got) != 1 || len(r.asked()) != 1 ||
		!strings.HasPrefix(got[0], bead+" pr-merge-blocked.7 PR #7 closed under the disposition a ruling recorded") {
		t.Fatalf("a retired PR's close withdrew %q and asked the writer %v", got, r.asked())
	}
}

// A PR GitHub reads DIRTY gets an ask to bring its branch current once it is
// approved and nothing holds it, a conversation on the PR included, and none
// while it is unapproved, a hold or a human gate holds it, another bead works
// its branch, or GitHub gives it another base or head branch than the record
// names, whichever act the run takes first. A branch behind its target is no
// conflict: GitHub reads it BEHIND, and nothing is filed.
func TestAConflictIsAskedOnlyOnAnApprovedPRThatNothingHolds(t *testing.T) {
	conflicts := "PR#7 conflicts with 'main' at head " + head + ". Bring '" + branch + "' current by merging " +
		"origin/main in, resolve the conflict, and push the merge as a fast-forward."
	for _, c := range []struct {
		name  string
		setup func(*redWorld, *testing.T)
		want  string
	}{
		{"approved", func(*redWorld, *testing.T) {}, conflicts},
		{"approved, with a conversation open on the PR", func(d *redWorld, t *testing.T) {
			(&admitting{land: d.land, runs: d.runs}).conversation(t, "open", "", "")
		}, conflicts},
		{"behind a target that requires a current branch", func(d *redWorld, _ *testing.T) {
			d.pr.Facts.MergeStateStatus = "BEHIND"
		}, ""},
		{"unapproved", func(d *redWorld, _ *testing.T) { d.unapprove() }, ""},
		{"held by a rebase hold", func(d *redWorld, t *testing.T) {
			d.edit(t, func(b *fake.Bead) { b.Metadata["rebase_hold"] = "true" })
		}, ""},
		{"held by a human gate", func(d *redWorld, t *testing.T) { d.gateOn(t, "tk-g1", "review-run-failed") }, ""},
		{"with a rework child on its branch", func(d *redWorld, _ *testing.T) {
			d.store.Put(fake.Bead{ID: "tk-rework", Title: "rework", Status: "open", IssueType: "task",
				Metadata: map[string]string{"branch": branch, "task_kind": "rework", "gc.routed_to": "rig/polecat"}})
		}, ""},
		{"retargeted to another base", func(d *redWorld, _ *testing.T) {
			d.pr.Facts.BaseRefName = "develop"
			d.l.Shuffle = redFirst
		}, ""},
		{"on another head branch", func(d *redWorld, _ *testing.T) {
			d.pr.Facts.HeadRefName = "polecat/other"
			d.l.Shuffle = redFirst
		}, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := newRed(t)
			d.pr.Facts.MergeStateStatus = "DIRTY"
			c.setup(d, t)
			red := d.runRed(t)
			got := d.redAsks()
			if c.want == "" {
				if red.Action != "" || len(got) != 0 {
					t.Fatalf("the act made %+v and filed %q, want nothing", red, got)
				}
				return
			}
			is(t, red, pr.ActAsked)
			if !slices.Equal(got, []string{c.want}) {
				t.Fatalf("the act filed %q, want %q", got, c.want)
			}
		})
	}
}

// redFirst orders a run's acts with the red-check and conflict act first.
func redFirst(ids []string) {
	for i, id := range ids {
		if id == "red "+bead {
			ids[0], ids[i] = ids[i], ids[0]
			return
		}
	}
}

// A hold set by hand or a human gate keeps the act from filing an ask for a
// red check, and a conflicting PR's red checks wait for the merge that brings
// it current.
func TestAHeldOrConflictingPRGetsNoRedCheckAsk(t *testing.T) {
	for name, setup := range map[string]func(*redWorld, *testing.T){
		"a merge hold": func(d *redWorld, t *testing.T) {
			d.edit(t, func(b *fake.Bead) { b.Metadata["merge_hold"] = "operator" })
		},
		"a human gate": func(d *redWorld, t *testing.T) { d.gateOn(t, "tk-g1", "pr-fix-capped.7") },
		"an unapproved conflict": func(d *redWorld, _ *testing.T) {
			d.pr.Facts.MergeStateStatus = "DIRTY"
			d.unapprove()
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := newRed(t)
			d.pr.Facts.MergeStateStatus = "BLOCKED"
			d.checks(t, "COMPLETED", check("test", "FAILURE"), check("test-macos", "SUCCESS"))
			setup(d, t)
			if red := d.runRed(t); red.Action != "" || len(d.redAsks()) != 0 {
				t.Fatalf("the act made %+v and filed %q", red, d.redAsks())
			}
		})
	}
}

// A changed head waits for the refinery's validation: its red checks get no
// ask, and the red-check gates on it are still withdrawn once its checks pass.
func TestAChangedHeadGetsOnlyTheWithdrawal(t *testing.T) {
	d := newRed(t)
	d.edit(t, func(b *fake.Bead) {
		b.Status, b.Assignee = "open", boundRefinery
		b.Metadata["merge_result"] = "pull_request_head_changed"
		b.Metadata["observed_pr_head_sha"] = other
		delete(b.Metadata, "pr_reconcile_pending")
	})
	d.pr.Facts.HeadRefOid = other
	d.pr.Suites[other] = []gh.CheckSuite{{ID: 3, Status: "COMPLETED", CreatedAt: suiteCreated,
		Runs: []gh.CheckRun{check("test", "FAILURE")}}}
	d.refresh(t)
	red, _ := redOutcome(t, d.reconcile(t, pr.Options{}))
	if red.Action != "" || len(d.redAsks()) != 0 {
		t.Fatalf("a changed head made %+v and filed %q", red, d.redAsks())
	}
	d.gateOn(t, "tk-g1", "pr-fix-unmoved.7")
	d.pr.Suites[other][0].Runs = []gh.CheckRun{check("test", "SUCCESS")}
	d.refresh(t)
	red, _ = redOutcome(t, d.reconcile(t, pr.Options{}))
	is(t, red, pr.ActWithdrawn)
}
