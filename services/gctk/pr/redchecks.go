package pr

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gh"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/record"
	"github.com/zookanalytics/gc-toolkit/services/gctk/review"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing/person"
)

// The red-check and conflict acts (specs/tk-1tfzr71.161/design.md, section 4).
// A red check or a conflict on a PR the city owns is an ask on the PR's own
// bead, which the PR's review run works, as the one writer of its branch, and a
// human gate only where the city cannot go on. The landing order decides them
// for each owned PR from the read the one-PR update saved on its bead and the
// store (decideRed), as one act among its acts (redPlans), and takes that act
// under the record lock, deciding it again from the bead it reads there. An act
// that files work or a gate is skipped while a hold set by hand or a human gate
// holds the bead, since bringing the branch current or sending a fix performs
// one horn of what a person may be deciding. A conversation holds only the PR's
// merge, so it holds none of these but the step of a PR GitHub reads BLOCKED,
// which can end in the merge (blocked). The withdrawal of a red-check gate is
// never skipped.
//
// Each act reads a required check by its newest result at the head: the result
// in the newest check suite that holds one for it, a skip aside. A suite keeps
// a re-run's result in place of the attempt it re-ran, and a head carries a
// suite for each run of each workflow, such as a draft's skipped run beside the
// run its ready transition started. The city re-runs no check and restarts
// none: a failure no code change fixes, and a check that never starts, each
// file a gate for a person.
//
// An approved PR GitHub reads BLOCKED, with nothing failing or still running
// at its head and nothing else the evaluator finds unmet, lands or files a
// gate that says why. It is the one act here that reads GitHub before it acts,
// and it reads only once nothing holds the bead, so a PR whose gate is open
// costs no read. The one-PR update re-reads the PR first, with the record lock
// free, as it does before every merge, and the act decides again on what that
// read saved. Under the lock, it reads the check suites and the commit
// statuses at the head and decides again on them (readHead). Then it reads
// what the PR's base asks of the merge (readBase), and names the required
// check that has not reported (pr-check-unreported), or what else holds the
// merge (pr-merge-blocked). Where it finds nothing, it asks GitHub to merge
// the PR, since GitHub checks every rule of the base as it merges and names
// the one a merge it refuses fails, and a refusal files pr-merge-blocked with
// GitHub's words (tryMerge).
//
// A gate for a failing check is withdrawn once every required check passes at
// the head, or once GitHub reads the PR CLEAN or UNSTABLE with no required
// check's newest result failed there. A gate for a blocked merge is withdrawn
// once GitHub reads the PR CLEAN or UNSTABLE, which leaves nothing the base
// requires unmet, or DIRTY, a conflict the conflict act brings current only
// once no gate holds the bead. A merge state GitHub is still computing
// (UNKNOWN) withdraws nothing (decideRed). A PR that merges or closes has them
// withdrawn by the record's act (withdrawRed), ahead of the bead's close, which
// bd refuses while a gate holds the bead.

// redCap is how many earlier heads may each have drawn a red-check ask before a
// red head files the pr-fix-capped gate in place of another ask.
const redCap = 3

// stuckAfter is how long a check suite stays queued with no check runs before
// the act takes it for one that never starts.
const stuckAfter = 10 * time.Minute

// The situation keys of the red-check gates, each for one PR, by its number:
// a head still red after its ask closed, a PR whose asks reached the cap, a
// failure no code change fixes, a check the base requires that never reports,
// and a merge GitHub holds back with every requirement the city reads met.
const (
	keyUnmoved    = "pr-fix-unmoved"
	keyCapped     = "pr-fix-capped"
	keyNoncode    = "pr-fix-noncode"
	keyUnreported = "pr-check-unreported"
	keyBlocked    = "pr-merge-blocked"
)

// fixKeys are the keys of the gates for a required check that failed, which
// the checks' passing at the head also withdraws.
var fixKeys = []string{keyUnmoved, keyCapped, keyNoncode}

// redKeys are the keys of the red-check gates for PR number, in the order the
// withdrawal names them.
func redKeys(number int) []string {
	var out []string
	for _, k := range append(slices.Clone(fixKeys), keyUnreported, keyBlocked) {
		out = append(out, fmt.Sprintf("%s.%d", k, number))
	}
	return out
}

// mergeable reports whether GitHub's merge state leaves nothing the base
// requires unmet: CLEAN, or UNSTABLE, where only a check it does not require is
// failing or still running (decideOver reads the same two).
func mergeable(state string) bool { return state == "CLEAN" || state == "UNSTABLE" }

// deployCheck is the name of a check that a deploy platform reports, whose
// failure no change on the branch and no re-run of its jobs is sure to fix.
var deployCheck = regexp.MustCompile(`(?i)vercel|netlify|deploy`)

// The conclusions of a check run that failed for a cause no code change fixes:
// it timed out, was cancelled, failed to start, wants an action, or never
// finished before GitHub marked it stale.
var noncodeConclusions = []string{"TIMED_OUT", "CANCELLED", "STARTUP_FAILURE", "ACTION_REQUIRED", "STALE"}

// headCheck is one required check at the saved read's head: its name, and its
// newest result, nil when its every result is a skip.
type headCheck struct {
	name   string
	newest *RequiredRun
}

// failed reports whether the check's newest result completed without passing.
func (h headCheck) failed() bool {
	return h.newest != nil && h.newest.Status == "COMPLETED" && !slices.Contains(passingConclusions, h.newest.Conclusion)
}

// noncode reports whether the check's newest result failed for a cause no code
// change fixes.
func (h headCheck) noncode() bool {
	return h.failed() && slices.Contains(noncodeConclusions, h.newest.Conclusion)
}

// newestAtHead is each required check the checks part holds a result of, by
// name, with its newest result: the one in the suite created last, by its
// creation time and then its id, among those that hold a result for it other
// than SKIPPED. A result whose suite the part does not list ranks below every
// listed one.
func newestAtHead(c *SavedChecks) []headCheck {
	suites := map[int64]*SavedSuite{}
	for i := range c.Suites {
		suites[c.Suites[i].ID] = &c.Suites[i]
	}
	later := func(a, b *SavedSuite) bool {
		switch {
		case a == nil:
			return false
		case b == nil:
			return true
		case a.CreatedAt != b.CreatedAt:
			return after(a.CreatedAt, b.CreatedAt)
		}
		return a.ID > b.ID
	}
	byName, in := map[string]*headCheck{}, map[string]*SavedSuite{}
	for i := range c.Runs {
		r := &c.Runs[i]
		h := byName[r.Name]
		if h == nil {
			h = &headCheck{name: r.Name}
			byName[r.Name] = h
		}
		if r.Conclusion == "SKIPPED" {
			continue
		}
		if x := suites[r.Suite]; h.newest == nil || later(x, in[r.Name]) {
			h.newest, in[r.Name] = r, x
		}
	}
	var out []headCheck
	for _, name := range slices.Sorted(maps.Keys(byName)) {
		out = append(out, *byName[name])
	}
	return out
}

// checkNames is each check's name, joined by a space, as the asks and gates name
// them.
func checkNames(checks []headCheck) string {
	var out []string
	for _, h := range checks {
		out = append(out, h.name)
	}
	return strings.Join(out, " ")
}

// redAsk is one red-check ask on the bead: its id, the head its reason names,
// lower-cased, whether it is open, and when it closed.
type redAsk struct {
	id, head string
	open     bool
	closed   string
}

// redAskReason reads a red-check ask's reason: it names the PR by its number
// and the head it was filed at.
var redAskReason = regexp.MustCompile(`^Required check\(s\) failing on PR#([0-9]+) at head ([0-9a-fA-F]{7,64}):`)

// redState is what the acts decide one owned PR on: the bead, the read saved on
// it, what holds the bead from an act that files work or a gate, empty when
// nothing does, the open human gates on the
// bead under each red-check key, the red-check asks on it, its other open
// asks, the open beads other than its asks that name its branch, read only for
// a PR GitHub reads as conflicting, whether the review loop passed at the head
// the refinery validated, the bead's side the evaluator reads (answer) and the
// open gates of stays that name the bead, both read only for a PR GitHub reads
// BLOCKED, and the clock.
type redState struct {
	o       owned
	held    string
	gates   map[string][]string
	asks    []redAsk
	others  []string
	writers []string
	passed  bool
	side    *side
	stays   []string
	now     time.Time
}

// answer is the evaluator's answer on the read the state holds (decideOver),
// nil when the bead's side was not read. It is decided from that read each
// time, since readHead replaces the read's checks with those it reads at the
// head, and the evaluator's rule for required checks then judges those.
func (s redState) answer() *Answer {
	if s.side == nil {
		return nil
	}
	read, why := s.o.saved.view()
	a := decideOver(*s.side, read, why)
	return &a
}

// The steps an act takes. stepRead is the read of the checks at the PR's head
// and of its base, which decides whether a PR GitHub holds back files a gate,
// and which (readHead, readBase), or asks GitHub for its merge (stepMerge).
const (
	stepNone     = ""
	stepWithdraw = "withdraw"
	stepAsk      = "ask"
	stepGate     = "gate"
	stepRead     = "read"
	stepMerge    = "merge"
)

// redStep is what the acts owe one PR in a run: one step, with what it acts on,
// or none, with why. why is the account the outcome gives.
type redStep struct {
	kind, why    string
	keys         []string
	reason       string
	key, message string
}

func (s redState) none(why string) redStep { return redStep{why: why} }

// pr is the PR as the saved read shows it.
func (s redState) pr() *SavedPR { return s.o.saved.PR }

// approved reports whether an approval stands on the PR and no request for
// changes does, by the saved read's conversation.
func (s redState) approved() bool {
	c := s.o.saved.Conversation
	return c != nil && len(c.Approvers) > 0 && len(c.Requesters) == 0
}

// decideRed is what the red-check and conflict acts owe the PR s holds, and
// reads nothing. Checks read at another head than the PR's decide nothing.
// Each open red-check gate is withdrawn, whatever holds the bead. A gate for a
// failing check is withdrawn once the merge's rule for required checks (checks
// in rules.go) reads every required check passed at the head, or once GitHub
// reads the PR CLEAN or UNSTABLE while no required check's newest result at
// the head failed, since such a result files that gate. A gate for a blocked
// merge is withdrawn once GitHub reads the PR CLEAN, UNSTABLE or DIRTY, since
// the conflict act brings a conflicting branch current only while no gate
// holds the bead. Otherwise the record must be pending at the head the
// refinery validated, since a changed head goes to the refinery's
// validation first, and nothing may hold the bead. A PR GitHub reads DIRTY is
// the conflict act's: an ask to bring the branch current, on an approved PR
// whose branch nothing else writes, and nothing on any other, since its checks
// wait for that merge. Then a code failure, a deploy's failure and a failure
// no code change fixes, in that order, and last a PR GitHub reads BLOCKED with
// none of them (blocked).
func decideRed(s redState) redStep {
	p, c := s.pr(), s.o.saved.Checks
	if c == nil || c.Head != p.Head {
		return s.none("the PR's checks are not read at its head " + p.Head + " yet")
	}
	newest := newestAtHead(c)
	green := len(c.Runs) > 0 && len(checks(c.Runs)) == 0
	failing := slices.ContainsFunc(newest, headCheck.failed)
	var keys, why []string
	byState, byChecks := false, false
	for _, k := range redKeys(p.Number) {
		fix := slices.ContainsFunc(fixKeys, func(f string) bool { return k == fmt.Sprintf("%s.%d", f, p.Number) })
		switch {
		case len(s.gates[k]) == 0:
		case fix && mergeable(p.MergeState) && !failing, !fix && (mergeable(p.MergeState) || p.MergeState == "DIRTY"):
			keys, byState = append(keys, k), true
		case fix && green:
			keys, byChecks = append(keys, k), true
		}
	}
	if byState {
		why = append(why, fmt.Sprintf("GitHub reads the PR %s at head %s", p.MergeState, p.Head))
	}
	if byChecks {
		why = append(why, fmt.Sprintf("every required check passes at head %s", p.Head))
	}
	if len(keys) > 0 {
		return redStep{kind: stepWithdraw, keys: keys, why: strings.Join(why, ", and ")}
	}
	switch {
	case s.o.rec.Result != record.Pending || p.Head != s.o.rec.Head:
		return s.none(fmt.Sprintf("the record is not pending at the PR's head %s, so the refinery's validation comes first", p.Head))
	case s.held != "":
		return s.none(s.held + ", so nothing is filed")
	case p.MergeState == "DIRTY":
		return s.conflict()
	}
	var code, deploy, noncode []headCheck
	for _, h := range newest {
		switch {
		case h.failed() && deployCheck.MatchString(h.name):
			deploy = append(deploy, h)
		case h.noncode():
			noncode = append(noncode, h)
		case h.failed():
			code = append(code, h)
		}
	}
	switch {
	case len(code) > 0:
		return s.codeFailure(code)
	case len(deploy) > 0:
		return s.gate(keyNoncode, fmt.Sprintf("PR #%d (%s) has the deploy check(s) %s failing at head %s, which neither "+
			"a change on the branch nor a re-run of its jobs is sure to fix. Look at the deploy and fix it, or re-run it.",
			p.Number, p.URL, checkNames(deploy), p.Head), "a deploy's check fails: "+checkNames(deploy))
	case len(noncode) > 0:
		return s.noncodeFailure(noncode)
	}
	return s.blocked()
}

// conflict is the conflict act's step for a PR GitHub reads DIRTY.
func (s redState) conflict() redStep {
	p := s.pr()
	switch {
	case !s.approved():
		return s.none(fmt.Sprintf("GitHub reads the PR %s, and no approval stands, so the city brings nothing current "+
			"and the PR's label shows the conflict", p.MergeState))
	case len(s.writers) > 0:
		return s.none(fmt.Sprintf("GitHub reads the PR %s, and %s works %s, so no conflict ask is filed beside it",
			p.MergeState, strings.Join(s.writers, ", "), p.HeadBranch))
	}
	reason := fmt.Sprintf("PR#%d conflicts with '%s' at head %s. Bring '%s' current by merging origin/%s in, resolve the "+
		"conflict, and push the merge as a fast-forward.", p.Number, p.Base, p.Head, p.HeadBranch, p.Base)
	return redStep{kind: stepAsk, reason: reason, why: fmt.Sprintf("GitHub reads the approved PR %s at head %s", p.MergeState, p.Head)}
}

// codeFailure is the step for required checks that failed at the head for a
// code cause: an ask, one for each head, which the bounds read in the
// red-check asks on the bead, open or closed. An ask open at the head is the
// review run's to take. One closed there with the PR still red at that head
// files pr-fix-unmoved in place of a second: the review run closes an ask it
// fixed only once a later round judged the head that carries the fix, by which
// time the PR watch has saved that head, so an ask closed at the head the saved
// read still gives was answered there with no change. While another ask is
// open on the bead, such as one a run left waiting on the tracker of a failure
// the target carries, the run still has work on the PR, so no person is asked
// yet. Three earlier heads that each drew an ask file pr-fix-capped in place
// of a fourth.
func (s redState) codeFailure(code []headCheck) redStep {
	p := s.pr()
	head := strings.ToLower(p.Head)
	var closedHere *redAsk
	earlier := map[string]bool{}
	for i, a := range s.asks {
		switch {
		case a.head == head && a.open:
			return s.none(fmt.Sprintf("ask %s for the failing check(s) at head %s is open, and the PR's review run takes it", a.id, p.Head))
		case a.head == head:
			if closedHere == nil || after(a.closed, closedHere.closed) {
				closedHere = &s.asks[i]
			}
		default:
			earlier[a.head] = true
		}
	}
	if closedHere != nil && len(s.others) > 0 {
		return s.none(fmt.Sprintf("ask %s closed at head %s with %s still red, and ask %s is open on the bead, which the "+
			"PR's review run takes before a person is asked", closedHere.id, p.Head, checkNames(code),
			strings.Join(s.others, ", ")))
	}
	if closedHere != nil {
		return s.gate(keyUnmoved, fmt.Sprintf("PR #%d (%s) is still red on required check(s) %s at head %s, and the city's "+
			"ask to fix them there, %s, closed without moving the head. Another ask would repeat it, so the city stops "+
			"here. Read %s for why it closed, then fix the check(s) or re-run them.", p.Number, p.URL, checkNames(code), p.Head,
			closedHere.id, closedHere.id), fmt.Sprintf("ask %s closed at head %s and the head is still red on %s",
			closedHere.id, p.Head, checkNames(code)))
	}
	if len(earlier) >= redCap {
		return s.gate(keyCapped, fmt.Sprintf("PR #%d (%s) is red on required check(s) %s at head %s, after asks to fix its "+
			"checks at %d earlier heads, so the city files no further ask. Take the fix over by hand.", p.Number, p.URL,
			checkNames(code), p.Head, len(earlier)), fmt.Sprintf("%d earlier heads each drew an ask, and head %s is red on %s",
			len(earlier), p.Head, checkNames(code)))
	}
	var logs []string
	for _, h := range code {
		if h.newest.URL != "" {
			logs = append(logs, h.newest.URL)
		}
	}
	reason := fmt.Sprintf("Required check(s) failing on PR#%d at head %s: %s.", p.Number, p.Head, checkNames(code))
	if len(logs) > 0 {
		reason += " Run log(s): " + strings.Join(logs, " ") + "."
	}
	reason += fmt.Sprintf(" Fix the failing check(s) on '%s'.", p.HeadBranch)
	return redStep{kind: stepAsk, reason: reason, why: fmt.Sprintf("required check(s) %s failed at head %s", checkNames(code), p.Head)}
}

// noncodeFailure is the step for required checks that failed at the head for a
// cause no code change fixes: pr-fix-noncode on an approved PR, and nothing on
// an unapproved one, which waits for its review.
func (s redState) noncodeFailure(failing []headCheck) redStep {
	p := s.pr()
	return s.gateApproved(fmt.Sprintf("PR #%d (%s) has required check(s) %s failing at head %s for a cause no code "+
		"change fixes. Re-run them where they ran, or fix what runs them.", p.Number, p.URL, checkNames(failing), p.Head),
		fmt.Sprintf("%s failed at head %s for a cause no code change fixes", checkNames(failing), p.Head))
}

// blocked is the step for a PR GitHub reads BLOCKED with no required check's
// newest result failed at its head: the reads of its head's checks and of its
// base, which decide whether it files a gate and which, or asks GitHub for its
// merge (stepRead), once it is approved and ready, its review result passed at
// the head the refinery validated, the city owes it nothing, neither an open
// ask on the bead nor an answer to a post or a thread on the PR, its checks
// have settled (settled), the evaluator finds nothing else unmet (besides),
// no stay's gate names the bead, and the PR is not in its base's merge queue,
// since the step can end in the merge's request, and every merge waits for the
// evaluator and a stay's gate and leaves a queued PR to its queue
// (decideAtHead). Any other PR owes nothing, with why.
func (s redState) blocked() redStep {
	p, conv := s.pr(), s.o.saved.Conversation
	var open []string
	for _, a := range s.asks {
		if a.open {
			open = append(open, a.id)
		}
	}
	open = append(open, s.others...)
	switch {
	case p.MergeState != "BLOCKED":
		return s.none(fmt.Sprintf("no required check's newest result failed at head %s, and GitHub reads the PR %s",
			p.Head, p.MergeState))
	case p.InMergeQueue:
		return s.none("GitHub reads the PR BLOCKED, and it is in its base's merge queue, which holds its merge request")
	case p.Draft:
		return s.none("GitHub reads the PR BLOCKED, and it is a draft")
	case !s.approved():
		return s.none("GitHub reads the PR BLOCKED, and no approval stands, so it waits for its review")
	case !s.passed:
		return s.none("GitHub reads the PR BLOCKED, and no review result passed at the head")
	case len(open) > 0:
		return s.none(fmt.Sprintf("GitHub reads the PR BLOCKED, and ask(s) %s are open on the bead, which the PR's "+
			"review run takes first", strings.Join(open, ", ")))
	case conv != nil && (len(conv.Untaken) > 0 || len(conv.Awaiting) > 0):
		return s.none("GitHub reads the PR BLOCKED, and a post or a review thread on it waits on the city")
	}
	if why := settled(s.o.saved.Checks, s.now); why != "" {
		return s.none("GitHub reads the PR BLOCKED, and " + why)
	}
	if besides := s.besides(); len(besides) > 0 {
		return s.none("GitHub reads the PR BLOCKED, and its merge waits for what else the evaluator finds unmet: " +
			strings.Join(besides, "; "))
	}
	if len(s.stays) > 0 {
		return s.none(fmt.Sprintf("GitHub reads the PR BLOCKED, and the gate %s of a stay names the bead, which the "+
			"record's act resolves before any merge", strings.Join(s.stays, ", ")))
	}
	return redStep{kind: stepRead, why: fmt.Sprintf("GitHub reads the approved PR BLOCKED at head %s, with nothing "+
		"failing or still running there and nothing else unmet", p.Head)}
}

// besides is what the evaluator's answer on the state's read finds unmet other
// than GitHub's BLOCKED, each as the evaluator says it, or that no answer was
// read.
func (s redState) besides() []string {
	ans := s.answer()
	if ans == nil {
		return []string{"the evaluator's answer was not read"}
	}
	var out []string
	for _, c := range ans.Conditions {
		if c.Kind != KindMergeState || c.Value != "BLOCKED" {
			out = append(out, c.Detail)
		}
	}
	return out
}

// settled says what at the head may still report, and is empty when nothing
// does: a required check still running, a check suite that holds check runs
// and has not completed, one that holds none and that GitHub created less than
// stuckAfter ago, or a commit status still pending. A suite that has held no
// check run for stuckAfter since GitHub created it is taken for one that never
// starts, as is one that holds none and reads no creation time. A suite that
// moves no sign is compared with the clock, since the saved read still holds
// it as it was. An app whose suite GitHub has not created yet is one nothing
// at the head shows, so a gate filed before its check reports is withdrawn
// once GitHub reads the PR CLEAN.
func settled(c *SavedChecks, now time.Time) string {
	for _, r := range c.Runs {
		if r.Status != "COMPLETED" {
			return fmt.Sprintf("required check %s is still running at the head", r.Name)
		}
	}
	for _, x := range c.Suites {
		created, err := time.Parse(time.RFC3339Nano, x.CreatedAt)
		switch {
		case x.Status == "COMPLETED":
		case x.CheckRuns > 0:
			return fmt.Sprintf("check suite %d at the head is still running", x.ID)
		case err == nil && now.Before(created.Add(stuckAfter)):
			return fmt.Sprintf("check suite %d at the head was created at %s and may still start", x.ID, x.CreatedAt)
		}
	}
	if c.Signs.Statuses["PENDING"] > 0 {
		return "a commit status is still pending at the head"
	}
	return ""
}

// workflows is the directory whose files a token without GitHub's workflow
// scope may write only where a branch already holds them.
const workflows = ".github/workflows"

// baseRead is what the act read of the PR's base to say why GitHub holds the
// PR back: the rules GitHub applies to the base and its legacy protection,
// each with why it did not read when GitHub refused it; the commit statuses at
// the head, as the act read them with its checks (readHead); and, once every
// check the base requires has reported, the OAuth scopes of the city's token,
// whether GitHub lists them, and, when they lack workflow, the merge GitHub
// tested, the files under .github/workflows it holds with other contents than
// the base's tip, each with the branches whose tips hold it, and why the test
// merge did not read when GitHub refused it.
type baseRead struct {
	rules         []gh.BranchRule
	rulesWhy      string
	protection    *gh.BranchProtection
	protectionWhy string
	statuses      []gh.StatusContext
	scopes        []string
	listed        bool
	merge         string
	writes        map[gh.TreeFile][]string
	mergeRead     bool
	mergeWhy      string
}

// readHead is the state s with its checks part read from hub at the PR's head,
// and the commit statuses there: the check suites, whose required check runs
// are the part's runs, and the statuses, counted by state as the part's signs
// count them. A read that does not answer is an error, which makes the act a
// retry.
func readHead(hub Base, s redState) (redState, []gh.StatusContext, error) {
	p := s.pr()
	suites, err := hub.CheckSuites(p.Repository, p.Head, p.Number)
	if err != nil {
		return s, nil, fmt.Errorf("the read of the check suites at %s did not answer: %w", p.Head, err)
	}
	statuses, err := hub.StatusContexts(p.Repository, p.Head)
	if err != nil {
		return s, nil, fmt.Errorf("the read of the commit statuses at %s did not answer: %w", p.Head, err)
	}
	states := map[string]int{}
	for _, x := range statuses {
		states[x.State]++
	}
	read := *s.o.saved
	read.Checks = &SavedChecks{Head: p.Head, Runs: requiredRuns(suites), Suites: savedSuites(suites),
		Signs: CheckSigns{Head: p.Head, Statuses: states}}
	s.o.saved = &read
	return s, statuses, nil
}

// readBase reads what the PR the state s holds asks of its merge from hub, in
// as few reads as the diagnosis needs, beside the commit statuses at the head
// that readHead read: the base's rules and legacy protection, and, once
// nothing required is missing, the token's scopes and, where they lack
// workflow, what the merge would write under .github/workflows. A read GitHub
// refused is a fact the gate names, and any other failure is an error, which
// makes the act a retry.
func readBase(hub Base, s redState, statuses []gh.StatusContext) (baseRead, error) {
	p, c := s.pr(), s.o.saved.Checks
	b := baseRead{statuses: statuses}
	refused := func(what string, err error) (string, error) {
		if gh.Refused(err) {
			return fmt.Sprintf("GitHub refused the read of %s: %v", what, err), nil
		}
		return "", fmt.Errorf("the read of %s did not answer: %w", what, err)
	}
	var err error
	if b.rules, err = hub.BranchRules(p.Repository, p.Base); err != nil {
		if b.rulesWhy, err = refused("the rules of "+p.Base, err); err != nil {
			return b, err
		}
	}
	if b.protection, err = hub.BranchProtection(p.Repository, p.Base); err != nil {
		if b.protectionWhy, err = refused("the protection of "+p.Base, err); err != nil {
			return b, err
		}
	}
	if len(b.missing(c.Runs)) > 0 {
		return b, nil
	}
	if b.scopes, b.listed, err = hub.Scopes(); err != nil {
		return b, fmt.Errorf("the read of the city's token's scopes did not answer: %w", err)
	}
	if !b.listed || slices.Contains(b.scopes, "workflow") {
		return b, nil
	}
	m, err := hub.TestMerge(p.Repository, p.Number, workflows)
	if err != nil {
		b.mergeWhy, err = refused("the merge GitHub tested", err)
		return b, err
	}
	b.mergeRead, b.merge = true, m.Commit
	var writes []gh.TreeFile
	for _, f := range m.Files {
		if !slices.Contains(m.BaseFiles, f) {
			writes = append(writes, f)
		}
	}
	if len(writes) == 0 {
		return b, nil
	}
	if b.writes, err = hub.BranchesHolding(p.Repository, writes); err != nil {
		return b, fmt.Errorf("the read of the branches holding %s did not answer: %w", workflowNames(writes), err)
	}
	return b, nil
}

// required is each check the base requires, by its context and the app that
// must report it: the checks of its required_status_checks rules, and those
// of its legacy protection where that enforces them.
func (b baseRead) required() []gh.RequiredCheck {
	var out []gh.RequiredCheck
	for _, r := range b.rules {
		if r.Type == "required_status_checks" {
			out = append(out, r.Checks...)
		}
	}
	if p := b.protection; p != nil && p.Enforcement != "" && p.Enforcement != "off" {
		out = append(out, p.Checks...)
	}
	slices.SortFunc(out, func(x, y gh.RequiredCheck) int {
		if c := strings.Compare(x.Context, y.Context); c != 0 {
			return c
		}
		return int(x.AppID - y.AppID)
	})
	return slices.Compact(out)
}

// missing is each check the base requires that has not reported at the head:
// no check run the PR requires is there under its name, a skipped one
// included, which GitHub counts as passing a required check, and no commit
// status there reports under its context. GitHub flags a check run required
// only when it is the app's a rule names, so a run of another app leaves the
// check missing.
func (b baseRead) missing(runs []RequiredRun) []gh.RequiredCheck {
	var out []gh.RequiredCheck
	for _, r := range b.required() {
		ran := slices.ContainsFunc(runs, func(x RequiredRun) bool { return x.Name == r.Context })
		posted := slices.ContainsFunc(b.statuses, func(x gh.StatusContext) bool { return x.Context == r.Context })
		if !ran && !posted {
			out = append(out, r)
		}
	}
	return out
}

// contexts is each check's context, each once, joined by a space.
func contexts(checks []gh.RequiredCheck) string {
	var out []string
	for _, c := range checks {
		if !slices.Contains(out, c.Context) {
			out = append(out, c.Context)
		}
	}
	return strings.Join(out, " ")
}

// workflowNames is each file's path, joined by ", ".
func workflowNames(files []gh.TreeFile) string {
	var out []string
	for _, f := range files {
		out = append(out, f.Path)
	}
	return strings.Join(out, ", ")
}

// diagnose is the step the PR the state s holds owes, which GitHub reads
// BLOCKED with nothing at its head failing or still running, on what the act
// read of its base: pr-check-unreported for a check the base requires that has
// not reported there, pr-merge-blocked naming whatever else it found holding
// the merge (holding), and the merge's request when it found nothing
// (stepMerge).
func (s redState) diagnose(b baseRead) redStep {
	if missing := b.missing(s.o.saved.Checks.Runs); len(missing) > 0 {
		return s.unreported(missing)
	}
	head := s.pr().Head
	causes, advice := s.holding(b)
	if len(causes) == 0 {
		return redStep{kind: stepMerge, why: "GitHub reads the approved PR BLOCKED at head " + head +
			", with everything the city checked met"}
	}
	return s.blockedGate(b, fmt.Sprintf("What holds it: %s. To land it, %s.", strings.Join(causes, "; "),
		strings.Join(advice, ", or ")), "GitHub reads the approved PR BLOCKED at head "+head+": "+strings.Join(causes, "; "))
}

// unreported is the pr-check-unreported step for the checks the base requires
// that have not reported at the head, naming a check suite there that has
// stayed queued with no check runs for stuckAfter only when its app is one a
// rule names for a missing check, since a suite holds no check run that says
// which checks it would report.
func (s redState) unreported(missing []gh.RequiredCheck) redStep {
	p := s.pr()
	cause := ""
	for _, x := range s.o.saved.Checks.Suites {
		created, err := time.Parse(time.RFC3339Nano, x.CreatedAt)
		of := slices.ContainsFunc(missing, func(r gh.RequiredCheck) bool { return r.AppID != 0 && r.AppID == x.AppID })
		if of && x.Status != "COMPLETED" && x.CheckRuns == 0 && err == nil && !s.now.Before(created.Add(stuckAfter)) {
			cause = fmt.Sprintf(", and check suite %d of %s, the app the base names for them, has stayed queued "+
				"with no check runs since %s", x.ID, firstOf(x.App, fmt.Sprintf("app %d", x.AppID)), x.CreatedAt)
			break
		}
	}
	names := contexts(missing)
	return s.gate(keyUnreported, fmt.Sprintf("PR #%d (%s) is approved and its review passed at head %s, but GitHub "+
		"reads it BLOCKED: the check(s) %s, which the base requires, have no run there%s. Start the checks by "+
		"hand, such as by returning the PR to draft and marking it ready again, or look at the runners. If no workflow "+
		"reports such a check any more, change what requires it.", p.Number, p.URL, p.Head, names, cause),
		fmt.Sprintf("the check(s) %s, which the base requires, have no run at head %s%s", names, p.Head, cause))
}

// holding is each cause the act found holding the merge of the PR the state s
// holds, which GitHub reads BLOCKED with every check the base requires
// reported at the head, each with what a person can do about it: a required
// commit status that failed, a review decision other than an approval, review
// threads left unresolved where a rule requires them resolved, and a merge
// that would write a workflow file no branch holds with a token that lacks
// GitHub's workflow scope, which GitHub refuses.
func (s redState) holding(b baseRead) (causes, advice []string) {
	conv := s.o.saved.Conversation
	required := b.required()
	for _, x := range b.statuses {
		if (x.State == "FAILURE" || x.State == "ERROR") &&
			slices.ContainsFunc(required, func(r gh.RequiredCheck) bool { return r.Context == x.Context }) {
			causes = append(causes, fmt.Sprintf("the commit status %s, which the base requires, reads %s at the head",
				x.Context, x.State))
			advice = append(advice, "fix or re-run what posts "+x.Context)
		}
	}
	if decision := s.decision(); decision == "REVIEW_REQUIRED" || decision == "CHANGES_REQUESTED" {
		causes = append(causes, fmt.Sprintf("GitHub's review decision is %s, though the city counts an approval and "+
			"no request for changes", decision))
		advice = append(advice, "give the review GitHub asks for on the PR's page")
	}
	if b.threads() && conv != nil && len(conv.Unresolved) > 0 {
		causes = append(causes, fmt.Sprintf("a rule requires every review thread resolved, and %d are not",
			len(conv.Unresolved)))
		advice = append(advice, "resolve the threads")
	}
	if unheld := b.unheld(); len(unheld) > 0 {
		causes = append(causes, fmt.Sprintf("the city's GitHub token lacks the workflow scope (it has %s), and the merge "+
			"would write %s with contents no branch holds, which GitHub refuses such a token", scopeList(b.scopes),
			workflowNames(unheld)))
		advice = append(advice, "merge the PR yourself, which no OAuth scope limits, or give the city's login the "+
			"workflow scope")
	}
	return causes, advice
}

// decision is GitHub's review decision on the PR, as the saved read's
// conversation holds it, empty for none.
func (s redState) decision() string {
	if conv := s.o.saved.Conversation; conv != nil {
		return conv.ReviewDecision
	}
	return ""
}

// threads reports whether a rule of the base requires every review thread
// resolved.
func (b baseRead) threads() bool {
	return slices.ContainsFunc(b.rules, func(r gh.BranchRule) bool { return r.ThreadResolution })
}

// unheld is each workflow file the merge would write that no branch holds, by
// its path.
func (b baseRead) unheld() []gh.TreeFile {
	var out []gh.TreeFile
	for _, f := range slices.SortedFunc(maps.Keys(b.writes), func(x, y gh.TreeFile) int { return strings.Compare(x.Path, y.Path) }) {
		if len(b.writes[f]) == 0 {
			out = append(out, f)
		}
	}
	return out
}

// refused is the pr-merge-blocked step for a PR whose merge GitHub refused,
// with nothing the act checked holding it, which quotes reason, GitHub's
// words, for the method the request asked for.
func (s redState) refused(b baseRead, method, reason string) redStep {
	return s.blockedGate(b, fmt.Sprintf("The city found nothing it checked holding the merge, so it asked GitHub to "+
		"%s the PR, and GitHub refused: \"%s\". To land it, meet the rule GitHub's refusal or the PR's page names, or "+
		"merge the PR yourself.", method, reason), fmt.Sprintf("GitHub refused to %s the approved PR it reads BLOCKED at "+
		"head %s: %s", method, s.pr().Head, reason))
}

// bypassing is the pr-merge-blocked step for a PR with nothing the act
// checked holding it, which the city's login may merge past the base's rules,
// so the act asks for no merge, which GitHub would not hold to the rule that
// holds the PR.
func (s redState) bypassing(b baseRead) redStep {
	return s.blockedGate(b, "The city found nothing it checked holding the merge, and its GitHub login may merge the "+
		"PR past the base's rules, so it asked for no merge, which GitHub would not hold to them. To land it, meet the "+
		"rule the PR's page names, or merge the PR yourself.", "GitHub reads the approved PR BLOCKED at head "+
		s.pr().Head+", with everything the city checked met, and the city's login may merge it past the base's rules")
}

// blockedGate is the pr-merge-blocked step for the PR the state s holds, which
// GitHub reads BLOCKED with every check the base requires reported at the
// head, with held, the sentences that say what holds the merge and what a
// person can do, and why, the act's account. Its message then says what the
// act checked, the base's rules it does not check, and what did not read.
func (s redState) blockedGate(b baseRead, held, why string) redStep {
	p := s.pr()
	required, decision, threads := b.required(), s.decision(), b.threads()
	var checked []string
	if names := contexts(required); names != "" {
		checked = append(checked, "the checks the base requires, "+names+", each of which has reported")
	} else if b.rulesWhy == "" && b.protectionWhy == "" {
		checked = append(checked, "the base's rules and protection, which require no check")
	}
	checked = append(checked, "GitHub's review decision, "+firstOf(decision, "none"))
	if threads {
		checked = append(checked, "the review threads, which a rule requires resolved")
	}
	switch {
	case !b.listed:
		checked = append(checked, "the token's scopes, which GitHub does not list, so whether the token may write "+
			"workflow files is not known")
	case slices.Contains(b.scopes, "workflow"):
		checked = append(checked, "the token's scopes, which include workflow")
	case !b.mergeRead:
		checked = append(checked, "the token's scopes, which lack workflow")
	case b.merge == "":
		checked = append(checked, "the token's scopes, which lack workflow, though GitHub holds no test merge of the "+
			"PR that says what its merge would write")
	case len(b.unheld()) == 0:
		checked = append(checked, "the token's scopes, which lack workflow, and the files the merge would write under "+
			workflows+", which a branch already holds")
	default:
		checked = append(checked, "the token's scopes and the files the merge would write under "+workflows)
	}
	var unchecked []string
	for _, r := range b.rules {
		switch r.Type {
		case "required_status_checks", "pull_request", "deletion", "non_fast_forward", "creation":
			continue
		}
		if !slices.Contains(unchecked, r.Type) {
			unchecked = append(unchecked, r.Type)
		}
	}

	reported := ", and every check the base requires has reported there"
	if b.rulesWhy != "" || b.protectionWhy != "" {
		reported = ""
	}
	var m strings.Builder
	fmt.Fprintf(&m, "PR #%d (%s) is approved and its review passed at head %s%s, but GitHub reads it BLOCKED to the "+
		"city. %s", p.Number, p.URL, p.Head, reported, held)
	fmt.Fprintf(&m, " The city checked %s.", strings.Join(checked, "; "))
	if len(unchecked) > 0 {
		fmt.Fprintf(&m, " It does not check the base's rules %s.", strings.Join(unchecked, ", "))
	}
	for _, x := range []string{b.rulesWhy, b.protectionWhy, b.mergeWhy} {
		if x != "" {
			fmt.Fprintf(&m, " %s.", strings.TrimSuffix(x, "."))
		}
	}
	return s.gate(keyBlocked, m.String(), why)
}

// scopeList names the scopes, none when there are none.
func scopeList(scopes []string) string {
	if len(scopes) == 0 {
		return "none"
	}
	return strings.Join(scopes, ", ")
}

// gate is the step that files the red-check gate key on the PR, with message,
// and the line that says when it is withdrawn.
func (s redState) gate(key, message, why string) redStep {
	when := "This gate is withdrawn once every required check passes at the PR's head, once GitHub reads the PR " +
		"CLEAN or UNSTABLE, or once the PR merges or closes, and one cleared while the PR is still red there is filed " +
		"again."
	if !slices.Contains(fixKeys, key) {
		when = "This gate is withdrawn once GitHub reads the PR CLEAN or UNSTABLE, once it reads the PR DIRTY, in " +
			"conflict with its base, which the city then brings current, or once the PR merges or closes. While GitHub " +
			"reads the PR BLOCKED, the city checks again once the gate is cleared or withdrawn: it files the gate " +
			"again, naming what holds the merge then, or, where it finds nothing, asks GitHub to merge the PR, and " +
			"files the gate again with GitHub's words if GitHub refuses."
	}
	return redStep{kind: stepGate, key: fmt.Sprintf("%s.%d", key, s.pr().Number), why: why, message: message + " " + when}
}

// gateApproved is gate for a failure no code change fixes, which asks a person
// only on an approved PR.
func (s redState) gateApproved(message, why string) redStep {
	if !s.approved() {
		return s.none(why + ", and no approval stands, so the PR waits for its review with no gate")
	}
	return s.gate(keyNoncode, message, why)
}

// redOf is the act one owned PR owes: the bead that owns it, the PR's URL as
// the bead names it, and the PR's identity.
type redOf struct {
	bead, url, key string
}

// of names the act, as each outcome it reports opens.
func (t redOf) of() string { return "the red checks and conflicts of " + t.url }

// redPlans are the acts the PRs the store's live beads own owe, read through
// pass: one for each PR whose bead's saved read and store owe a step
// (decideRed). A PR more than one live bead owns owes none, since the store
// names no one bead its asks and gates would hold. The plans are in the order
// of the PRs' identities.
func (u *run) redPlans(pass *ledger.Ledger) ([]plan, error) {
	all, err := ownersIn(pass)
	if err != nil {
		return nil, err
	}
	var out []plan
	for _, key := range slices.Sorted(maps.Keys(all)) {
		if len(all[key]) != 1 {
			continue
		}
		o := all[key][0]
		rows, err := pass.Find(ledger.ByID(o.id))
		if err != nil || len(rows) != 1 {
			continue
		}
		s, why := u.redOn(pass, rows[0], o)
		if why != "" || decideRed(s).kind == stepNone {
			continue
		}
		out = append(out, plan{id: "red " + o.id, red: &redOf{bead: o.id, url: o.url, key: key}})
	}
	return out, nil
}

// redOn is what the acts decide the bead r, which owns the PR o names, on, read
// through l, or why they decide nothing: the bead must own the PR on the
// record, be open or blocked, be assigned to nobody or to the refinery, as any
// act's bead is, and name its branch, and the saved read must be of its PR,
// show it open, and give it the bead's branch and the record's target, as the
// record act's identity check reads them (identityGaps), since a conflict ask
// names the base it merges. A read of the store that fails is a why too, which
// the act reports as a retry. The beads the bead waits on are read closed too while
// the record is pending, for the red-check asks' bounds, and open alone
// otherwise, since only a withdrawal is owed then.
func (u *run) redOn(l *ledger.Ledger, r *ledger.Record, o owned) (redState, string) {
	saved := o.saved
	switch {
	case !record.OnRecord(o.rec.Result):
		return redState{}, fmt.Sprintf("the bead owns no PR on the record: its merge_result reads %q", o.rec.Result)
	case o.status != "open" && o.status != "blocked":
		return redState{}, "the bead's status " + o.status + " is none the record knows"
	case o.assignee != "" && o.assignee != u.Refinery:
		return redState{}, "the bead is assigned to " + o.assignee + ", who works it now"
	case o.branch == "":
		return redState{}, "the bead names no branch"
	case saved == nil || saved.PR == nil:
		return redState{}, "the bead holds no saved read of the PR yet"
	case !strings.EqualFold(saved.PR.Repository, o.repo) || saved.PR.Number != o.number:
		return redState{}, fmt.Sprintf("the saved read is of %s#%d", saved.PR.Repository, saved.PR.Number)
	case saved.PR.State != "OPEN":
		return redState{}, "the saved read shows the PR " + strings.ToLower(saved.PR.State)
	}
	if ids := identityGaps(saved.PR.pullRequest(), o.rec.URL, o.number, o.rec.Repo, o.branch, o.rec.Target); len(ids) > 0 {
		return redState{}, "the PR on GitHub is not the one the record names: " + strings.Join(ids, ", ")
	}
	pending := o.rec.Result == record.Pending
	blockers, err := blockersIn(l, r, pending)
	if err != nil {
		return redState{}, "the beads it waits on did not read: " + err.Error()
	}
	s := redState{o: o, gates: map[string][]string{}, now: u.clock()}
	merge, rebase, err := Holds(r)
	if err != nil {
		return redState{}, "its holds did not read: " + err.Error()
	}
	for i, name := range []string{"merge hold", "rebase hold"} {
		if v := []string{merge, rebase}[i]; v != "" && s.held == "" {
			s.held = fmt.Sprintf("a %s is set on the bead (%s)", name, v)
		}
	}
	keys := redKeys(o.number)
	var gates []*ledger.Record
	for _, b := range blockers {
		if b.Status() == "closed" || !person.IsHumanGate(b.IssueType(), b.AwaitType()) {
			continue
		}
		if s.held == "" {
			s.held = fmt.Sprintf("human gate %s (%s) holds the bead", b.ID, firstOf(b.AwaitID(), "no key"))
		}
		if slices.Contains(keys, b.AwaitID()) {
			gates = append(gates, b)
		}
	}
	slices.SortStableFunc(gates, gateOrder)
	for _, g := range gates {
		s.gates[g.AwaitID()] = append(s.gates[g.AwaitID()], g.ID)
	}
	if !pending {
		return s, ""
	}
	asks, err := review.AsksIn(l, r, blockers)
	if err != nil {
		return redState{}, "the asks on the bead did not read: " + err.Error()
	}
	closed := map[string]string{}
	for _, b := range blockers {
		if b.Status() == "closed" {
			closed[b.ID] = b.ClosedAt()
		}
	}
	for _, a := range asks {
		m := redAskReason.FindStringSubmatch(a.Reason)
		if m == nil || m[1] != fmt.Sprint(o.number) {
			if a.Open() {
				s.others = append(s.others, a.ID)
			}
			continue
		}
		s.asks = append(s.asks, redAsk{id: a.ID, head: strings.ToLower(m[2]), open: a.Open(), closed: closed[a.ID]})
	}
	results, _, err := review.Results.Get(r)
	if err != nil {
		return redState{}, "the review results did not read: " + err.Error()
	}
	s.passed = passedAt(results, o.rec.Head, o.rec.Target)
	if saved.PR.MergeState == "BLOCKED" {
		b, _, err := readSide(l, o.id)
		if err != nil {
			return redState{}, "the evaluator's read of the store did not answer: " + err.Error()
		}
		s.side = &b
		stays, err := openGates(l, o.id)
		if err != nil {
			return redState{}, "the store's open gates did not read: " + err.Error()
		}
		for _, g := range stays {
			s.stays = append(s.stays, g.ID)
		}
	}
	if saved.PR.MergeState == "DIRTY" {
		rows, err := l.Find(record.OnBranch(o.branch))
		if err != nil {
			return redState{}, "the beads on the branch did not read: " + err.Error()
		}
		for _, w := range rows {
			if w.ID != o.id && w.Status() != "closed" && !review.IsAsk(w, o.branch) {
				s.writers = append(s.writers, w.ID)
			}
		}
		slices.Sort(s.writers)
	}
	return s, ""
}

// gateOrder orders the gates under one key as human-gate.sh's dedup reads them
// (bd_gates_open_under_key): by the time each was created, a time that does
// not read as one last, and then by id.
func gateOrder(a, b *ledger.Record) int {
	ta, ea := time.Parse(time.RFC3339Nano, a.CreatedAt())
	tb, eb := time.Parse(time.RFC3339Nano, b.CreatedAt())
	switch {
	case ea != nil && eb == nil:
		return 1
	case ea == nil && eb != nil:
		return -1
	case ea == nil && eb == nil:
		if c := ta.Compare(tb); c != 0 {
			return c
		}
	}
	return strings.Compare(a.ID, b.ID)
}

// red is the act's turn, which ends stop after it starts: under the record
// lock it reads the bead again, decides it again, and takes the step it owes
// (redLocked). A step that reads GitHub first has the one-PR update re-read
// the PR with the lock free (rereadThen), and the act is decided again on what
// that read saved. A step that does not complete makes it a retry, and the
// next run decides it again.
func (u *run) red(t redOf, stop time.Duration) RunOutcome {
	ctx, cancel := bounded(stop)
	defer cancel()
	u.rereadDue, u.reread = "", ""
	out := u.redLocked(ctx, t)
	if url := u.rereadDue; url != "" {
		out = u.rereadThen(ctx, t.bead, url, func(why string) RunOutcome {
			return RunOutcome{Bead: t.bead, Action: ActRetry, Detail: t.of() + " finds the approved PR BLOCKED on the " +
				"saved read, and " + why + ", so it reads nothing further and no merge is requested; the next run " +
				"decides again"}
		}, func() RunOutcome { return u.redLocked(ctx, t) })
	}
	if ctx.Err() != nil && (out.Action == ActRetry || out.Action == ActFailed) {
		out.Action = ActRetry
		out.Detail = fmt.Sprintf("the act was stopped at its %s: %s", stop, out.Detail)
	}
	return out
}

// redLocked is the act made under the record lock, within ctx, whose outcome's
// detail opens with the act it is (redOf.of).
func (u *run) redLocked(ctx context.Context, t redOf) RunOutcome {
	unbound := u.Ledger
	u.Ledger = unbound.Within(ctx)
	defer func() { u.Ledger = unbound }()
	said := func(action, detail string) RunOutcome {
		return RunOutcome{Bead: t.bead, Action: action, Detail: t.of() + " " + detail}
	}
	release, err := record.Lock(u.Dir, lockWait(ctx, u.Wait))
	if err != nil {
		return said(ActRetry, "waits for the next run: the record lock did not come free: "+err.Error())
	}
	defer release()
	r, err := u.read(t.bead)
	if err != nil {
		return said(ActFailed, "did not read the bead: "+err.Error())
	}
	if r == nil {
		return said(ActSkipped, "acts on nothing: the store no longer holds the bead")
	}
	o, ok := ownerOf(r)
	if !ok || o.key() != t.key {
		return said(ActSkipped, "acts on nothing: the bead no longer owns the PR")
	}
	s, why := u.redOn(u.Ledger.Pass(), r, o)
	if why != "" {
		return said(ActChecked, "acts on nothing: "+why)
	}
	step := decideRed(s)
	if step.kind == stepNone {
		return said(ActChecked, "owes nothing: "+step.why)
	}
	if why := u.originDiffers(o.host, o.repo); why != "" {
		return said(ActRetry, "waits for the next run: "+why)
	}
	switch step.kind {
	case stepWithdraw:
		var done []string
		for _, key := range step.keys {
			if err := u.Gates.Withdraw(ctx, o.id, key, step.why); err != nil {
				return said(ActRetry, fmt.Sprintf("did not withdraw the %s gate, and the next run withdraws it: %v%s", key,
					err, also(" It withdrew ", done)))
			}
			done = append(done, fmt.Sprintf("%s (%s)", key, strings.Join(s.gates[key], ", ")))
		}
		return said(ActWithdrawn, fmt.Sprintf("withdrew the gate(s) %s: %s", strings.Join(done, ", "), step.why))
	case stepAsk:
		noChecks := func(string) (review.Index, error) {
			return review.Index{}, errors.New("a red-check or conflict ask sends back no check")
		}
		ask, filed, err := review.FileAsk(u.Ledger, review.AskRequest{Bead: o.id, Reason: step.reason}, noChecks)
		if err != nil {
			return said(ActRetry, fmt.Sprintf("did not file its ask (%s), and the next run files it: %v", step.why, err))
		}
		how := "filed"
		if !filed {
			how = "found"
		}
		return said(ActAsked, fmt.Sprintf("%s ask %s for the PR's review run: %s", how, ask, step.why))
	case stepGate:
		return u.redGate(ctx, o, step, said)
	case stepRead:
		if u.reread != o.id {
			u.rereadDue = t.url
			return said(ActChecked, "has the one-PR update re-read the PR before it reads GitHub further: "+step.why)
		}
		hub := u.Hub(ctx, o.host)
		now, statuses, err := readHead(hub, s)
		if err != nil {
			return said(ActRetry, fmt.Sprintf("did not read the checks at the PR's head (%s), and the next run reads "+
				"them: %v", step.why, err))
		}
		if again := decideRed(now); again.kind != stepRead {
			return said(ActChecked, "files nothing yet: the checks at the PR's head, read just now, show what the saved "+
				"read does not, and the next run decides again: "+again.why)
		}
		b, err := readBase(hub, now, statuses)
		if err != nil {
			return said(ActRetry, fmt.Sprintf("did not read the PR's base (%s), and the next run reads it: %v", step.why, err))
		}
		if next := now.diagnose(b); next.kind != stepMerge {
			return u.redGate(ctx, o, next, said)
		}
		return u.tryMerge(ctx, o, now, b, hub, said)
	}
	return said(ActFailed, "decided a step it does not know, "+step.kind)
}

// tryMerge asks GitHub to merge the PR the state s holds, which GitHub reads
// BLOCKED with nothing the act read of its base, b, holding it and nothing else
// the evaluator finds unmet on the one-PR update's re-read, with the checks
// read at the head in place of the re-read's (readHead). GitHub checks every
// rule of the base as it merges, and its refusal names the rule a merge fails,
// which no read the act makes names. The request is the record's (askMerge),
// pinned to the head the evaluator judged, and is made only once GitHub says
// the city's login is held to the base's rules (CanBypass): a login that may
// bypass them would merge past the rule that holds the PR, which no run takes
// back, so such a login files pr-merge-blocked in place of the request. A
// merge GitHub refuses (gh.Rejection) files pr-merge-blocked with GitHub's
// words, unless a read of the PR finds it merged, closed or at another head
// since, which the next run decides on. A request whose answer did not
// arrive, which may still take effect, is a retry, as the record's is.
func (u *run) tryMerge(ctx context.Context, o owned, s redState, b baseRead, hub Hub, said func(string, string) RunOutcome) RunOutcome {
	p, head := s.pr(), s.answer().Head
	bypass, err := hub.CanBypass(p.Repository, p.Number)
	if err != nil {
		return said(ActRetry, fmt.Sprintf("did not read whether the city's login may merge the PR past its base's rules, "+
			"so no merge is requested, and the next run reads it: %v", err))
	}
	if bypass {
		return u.redGate(ctx, o, s.bypassing(b), said)
	}
	a := u.askMerge(ctx, o.id, o.status, o.assignee, o.host, p.pullRequest(), head)
	var refused *gh.Rejection
	switch {
	case a.stopped != nil:
		return said(a.stopped.Action, "asks GitHub for no merge: "+a.stopped.Detail)
	case a.err == nil:
		return said(ActRequested, fmt.Sprintf("asked GitHub to %s the PR at %s into %s%s, since nothing the city checks "+
			"holds it and GitHub holds the merge to the base's rules", a.method, head, p.Base, a.under))
	case !errors.As(a.err, &refused):
		return said(ActRetry, fmt.Sprintf("did not hear GitHub answer its %s request at %s, and the next run decides "+
			"again: %v", a.method, head, a.err))
	}
	now, err := hub.PullRequest(p.Repository, p.Number)
	switch {
	case err != nil:
		return said(ActRetry, fmt.Sprintf("saw GitHub refuse its %s request at %s (%s), and the PR did not read again, so "+
			"no gate is filed; the next run decides again: %v", a.method, head, refused.Reason(), err))
	case now.State != "OPEN" || now.HeadRefOid != head:
		return said(ActChecked, fmt.Sprintf("saw GitHub refuse its %s request at %s (%s), and the PR reads %s at head %s "+
			"now, so no gate is filed; the next run decides on what the PR watch saves", a.method, head, refused.Reason(),
			strings.ToLower(now.State), now.HeadRefOid))
	}
	return u.redGate(ctx, o, s.refused(b, a.method, refused.Reason()), said)
}

// redGate files the red-check gate the step names on the bead. human-gate.sh
// files one open gate under the key, so a gate open there already stands.
func (u *run) redGate(ctx context.Context, o owned, step redStep, said func(string, string) RunOutcome) RunOutcome {
	if err := u.Gates.File(ctx, o.id, step.key, step.message); err != nil {
		return said(ActRetry, fmt.Sprintf("did not file the %s gate (%s), and the next run files it: %v", step.key, step.why, err))
	}
	return said(ActGated, fmt.Sprintf("filed the %s gate, so a person is asked: %s", step.key, step.why))
}

// withdrawRed withdraws each red-check gate open on the bead the record s
// read, saying why, which the PR's merge or close leaves moot. The record's
// act makes it ahead of the bead's close, which bd refuses while a live
// blocker holds the bead, and ahead of an exception, whose gate then holds the
// bead alone. It names each key it withdrew, with the gates open under it, and
// on an error the keys it withdrew before it.
func (u *run) withdrawRed(ctx context.Context, s state, why string) ([]string, error) {
	number, err := strconv.Atoi(s.rec.Number)
	if err != nil {
		return nil, nil
	}
	keys := redKeys(number)
	open := map[string][]string{}
	for _, b := range s.blockers {
		if b.Status() != "closed" && person.IsHumanGate(b.IssueType(), b.AwaitType()) && slices.Contains(keys, b.AwaitID()) {
			open[b.AwaitID()] = append(open[b.AwaitID()], b.ID)
		}
	}
	var done []string
	for _, k := range keys {
		if len(open[k]) == 0 {
			continue
		}
		if err := u.Gates.Withdraw(ctx, s.id, k, why); err != nil {
			return done, fmt.Errorf("the %s gate did not withdraw: %w", k, err)
		}
		done = append(done, fmt.Sprintf("%s (%s)", k, strings.Join(open[k], ", ")))
	}
	return done, nil
}

// exceptingMoot is the act that records an exception for a PR that merged or
// closed, as excepting does, once it has withdrawn the red-check gates the
// merge or close leaves moot, saying so with moot. A withdrawal that does not
// land records nothing, and the next run acts again.
func (u *run) exceptingMoot(s state, moot, result, reason, message string) plan {
	return doing(func(ctx context.Context, _ carriedOut) RunOutcome {
		done, err := u.withdrawRed(ctx, s, moot)
		if err != nil {
			return RunOutcome{Bead: s.id, Action: ActRetry, Detail: fmt.Sprintf("%s: %v, so nothing is recorded, and the "+
				"next run acts again%s", result, err, also("; it withdrew ", done))}
		}
		out := u.except(ctx, s, result, reason, message)
		out.Detail += also("; the red-check gate(s) the PR's merge or close left moot were withdrawn: ", done)
		return out
	})
}

// also is the clause that names what an act did before a step that did not
// complete, empty when it did nothing.
func also(lead string, done []string) string {
	if len(done) == 0 {
		return ""
	}
	return lead + strings.Join(done, ", ")
}
