package prstatus

import (
	"fmt"
	"slices"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/pr"
	"github.com/zookanalytics/gc-toolkit/services/gctk/review"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing/person"
)

// Render returns where a PR on Gas Town's pending record stands, in the status
// vocabulary, from the evaluator's answer for its anchor and the facts [Read]
// gathers about the anchor, whose walk names the human gates, the beads a
// person owes the next move on and the open pull requests it waits on. The
// pending record is the record a PR's bead carries from its publication to its
// merge, whose values services/gctk/pr/record declares and
// docs/state-machine.md ("The pending record") defines. A display asks the
// evaluator over the read the one-PR update saved on the bead ([pr.FromStore]).
// needs-attention comes first and waiting-on-pr next, as in Derive. Past them
// a ready PR reads merging, and the cases the working bullet names read working
// before an approval reads merging.
//
//   - needs-attention: exactly while one of [RenderReasons] stands, each a move
//     of a person's on the PR other than a review, which the reason names.
//   - waiting-on-pr: another open pull request the PR waits on holds it
//     ([Facts.PRs]), whatever that pull request's state, until it merges.
//   - merging: the PR is ready, or approved with only the city's work left,
//     such as a check still running, the review loop's result, a wait on work
//     on its branch, or a review thread that work acts on, or with only the
//     merge state GitHub has yet to compute (UNKNOWN), which the next read
//     settles, or BLOCKED, whose merge the landing order asks GitHub for
//     (services/gctk/pr/redchecks.go).
//   - working: the PR waits on the city's work and on an approval, or a bead
//     that waits on work of its own first holds it, approved or not, as Derive
//     reads it ([Facts.Staying]). A PR whose GitHub side is not read at
//     the head the store holds ([pr.KindGitHubUnread]) reads working too: the
//     landing order's next check is the next move, and no approval is known.
//     So does a PR that carries a person's post the city works, approved or
//     not: a post the city has not taken ([pr.KindFeedback]), or a wait on the
//     open ask the take filed for one, which names the post
//     ([pr.KindWait] with a Value). So does a PR whose required check failed
//     while the city's work acts on it ([acting]), approved or not, such as
//     the ask the landing order files for the failure, the review run that
//     rules it, a rework, or a bring-current that waits on the fix of a failure
//     its target carries.
//   - needs-review: only an approval is left, or a request for changes that
//     the account that made it has to lift. A required check that has not run
//     at the head ([pr.KindCheckNotRun]) is left to that review on a PR that
//     conflicts with its target ([notRunAwaitsReview]).
func Render(a pr.Answer, f Facts) State {
	switch {
	case len(RenderReasons(a, f)) > 0:
		return NeedsAttention
	case len(f.PRs) > 0:
		return WaitingOnPR
	case a.Ready:
		return Merging
	}
	awaitsReview := notRunAwaitsReview(a)
	var approval, city, unread, post, fixing bool
	for _, c := range a.Conditions {
		switch c.Kind {
		case pr.KindHold, pr.KindRecord, pr.KindOpen, pr.KindMergeState:
			// Each is a reason whenever it holds the PR, so it is left only
			// where the city's work clears it: a merge state on a PR with
			// the city's work left, one GitHub has yet to compute, or
			// BLOCKED, whose merge the landing order asks for (heldByState).
		case pr.KindCheckFailed:
			city, fixing = true, true
		case pr.KindCheckNotRun:
			city = city || !awaitsReview
		case pr.KindApproval, pr.KindChangesRequested:
			approval = true
		case pr.KindGitHubUnread:
			unread = true
		case pr.KindFeedback:
			city, post = true, true
		case pr.KindWait:
			city, post = true, post || c.Value != ""
		default:
			city = true
		}
	}
	switch {
	case unread, post, fixing, len(f.Staying) > 0:
		return Working
	case !approval:
		return Merging
	case city:
		return Working
	}
	return NeedsReview
}

// Own returns where a PR on Gas Town's pending record stands in its own right:
// [Render]'s rule read over the PR's own conditions, with what holds it set
// aside and the city's work ranked before an approval
// (specs/tk-ai367om/design.md, section 3). What holds a PR is a hold set by
// hand and a wait of its bead's own on a bead only a person clears, by the
// person rules ([person.IsHumanGate] and [person.Clears]): a human gate, a
// decision, a conversation or a bead assigned to a person, among the facts'
// [Facts.Gates], [Facts.Owed] and [Facts.Staying]. A wait on work is the PR's
// own, whoever that work waits for: a wait on another PR's bead, among
// [Facts.PRs], is one. The landing order resolves a gctk:needs-review gate
// once the PR's own status is needs-review or merging. First match:
//
//   - needs-attention: something of its own that only a person clears: its
//     record does not read or the PR is not open, a required check failed, a
//     review run ended with no result, a review thread waits on the city's
//     answer and nothing acts on it, or an approved PR with nothing else left
//     is in a merge state that holds it ([heldByState]).
//   - working: the city still has something to do, approved or not, such as a
//     draft, GitHub unread at its head, a pending check, no passed review at
//     its head, a wait on work, or anything else the evaluator lists.
//   - merging: an approval stands and nothing of its own is left, or only a
//     merge state that holds no PR for a person: UNKNOWN, which GitHub has yet
//     to compute, or BLOCKED, whose merge the landing order asks GitHub for.
//   - needs-review: only an approval is left, or a request for changes its
//     author has to lift. A required check that has not run at the head is
//     left to that review on a PR that conflicts with its target
//     ([notRunAwaitsReview]).
func Own(a pr.Answer, f Facts) State {
	if a.Ready {
		return Merging
	}
	persons := slices.Concat(f.Gates, f.Owed, f.Staying)
	held := func(id string) bool {
		return slices.ContainsFunc(persons, func(b person.Blocker) bool {
			return b.ID == id && (person.IsHumanGate(b.IssueType, b.AwaitType) || person.Clears(b))
		})
	}
	awaitsReview := notRunAwaitsReview(a)
	var attention, approval, city bool
	mergeState := ""
	for _, c := range a.Conditions {
		switch {
		case c.Kind == pr.KindHold, c.Kind == pr.KindWait && held(c.ID):
		case c.Kind == pr.KindRecord, c.Kind == pr.KindOpen, c.Kind == pr.KindCheckFailed:
			attention = true
		case c.Kind == pr.KindApproval, c.Kind == pr.KindChangesRequested:
			approval = true
		case c.Kind == pr.KindMergeState:
			mergeState = c.Value
		case c.Kind == pr.KindCheckNotRun:
			city = city || !awaitsReview
		case c.Kind == pr.KindThread:
		default:
			city = true
		}
	}
	_, failed := runFailed(a, f)
	switch {
	case attention, failed, threadsHeld(a, f) > 0:
		return NeedsAttention
	case city:
		return Working
	case !approval && heldByState(mergeState):
		return NeedsAttention
	case !approval:
		return Merging
	}
	return NeedsReview
}

// RenderReasons returns what holds a PR on Gas Town's pending record, each a
// move of a person's on it other than a review, in this order: each open human
// gate the walk names, a review run that ended without a result at the PR's
// head, the review threads the evaluator finds waiting on the city's answer,
// each bead a person owes the next move on, then each fault of the PR's own
// that nothing of the city's moves: a hold set by hand, a pending record that
// lacks a part or names another PR, a PR that is not open, a merge state only a
// person moves, and each required check that failed with no work of the city's
// on it and no other open pull request holding the PR. [Render] reads
// needs-attention exactly while the list is not empty, so the state always
// names what it needs.
//
// The threads and a failed check hold the PR only while nothing of the city's
// acts on the PR ([acting]). A failed check also holds it only while no other
// open pull request does ([Facts.PRs]), whichever wait reaches that pull
// request, a stay's included, because the PR then waits on that pull request,
// such as the one that fixes a failure its target carries. A merge state holds
// an approved PR with none of the city's work left ([mergeStateHeld]).
func RenderReasons(a pr.Answer, f Facts) []Reason {
	var out []Reason
	for _, g := range f.Gates {
		out = append(out, gateReason(g))
	}
	if r, failed := runFailed(a, f); failed {
		out = append(out, r)
	}
	if n := threadsHeld(a, f); n > 0 {
		out = append(out, Reason{Held: HeldReview, Title: threadsAwaiting(n)})
	}
	for _, b := range f.Owed {
		out = append(out, Reason{Held: HeldBlocked, ID: b.ID, Title: b.Title})
	}
	held, acts := mergeStateHeld(a), acting(a, f)
	for _, c := range a.Conditions {
		switch {
		case c.Kind == pr.KindHold, c.Kind == pr.KindRecord, c.Kind == pr.KindOpen,
			c.Kind == pr.KindMergeState && held:
			out = append(out, Reason{Held: HeldBlocked, Title: c.Detail})
		case c.Kind == pr.KindCheckFailed && !acts && len(f.PRs) == 0:
			out = append(out, Reason{Held: HeldBlocked, Title: checkFailed(c, a.Head)})
		}
	}
	return out
}

// checkFailed is what a required check that failed with no work of the city's
// on it says: the check, the head it failed at, and the evaluator's account of
// the result, so a person knows which check to re-run or fix.
func checkFailed(c pr.Condition, head string) string {
	if head == "" {
		return c.Detail
	}
	return fmt.Sprintf("required check %s failed at head %s, and nothing of the city's acts on it: %s", c.Value, head, c.Detail)
}

// mergeStateHeld reports whether a merge state the evaluator names holds the PR
// for a person (heldByState) on an approved PR that none of the city's work is
// left on, so nothing of the city's changes it, such as a conflict or a branch
// behind a base that requires it current.
func mergeStateHeld(a pr.Answer) bool {
	state := ""
	for _, c := range a.Conditions {
		switch c.Kind {
		case pr.KindMergeState:
			state = c.Value
		case pr.KindHold, pr.KindRecord, pr.KindOpen, pr.KindGitHubUnread, pr.KindCheckFailed:
		default:
			return false
		}
	}
	return heldByState(state)
}

// heldByState reports whether GitHub's merge state, as the evaluator names it,
// holds an approved PR for a person. UNKNOWN does not, since the next read
// settles it, and BLOCKED does not, since GitHub checks every rule of the base
// as it merges and the landing order asks it for the merge, filing a question
// with GitHub's words where GitHub refuses (services/gctk/pr/redchecks.go). A
// failed required check is named for itself, and GitHub reads one as BLOCKED.
func heldByState(state string) bool { return state != "" && state != "UNKNOWN" && state != "BLOCKED" }

// notRunAwaitsReview reports whether a required check that has not run at the
// PR's head ([pr.KindCheckNotRun]) waits on a person's review rather than on
// the city's work. It does while GitHub reads the PR DIRTY and the PR lacks the
// approval the conflict act brings a conflicting branch current on, one with
// no request for changes beside it (conflict in services/gctk/pr/redchecks.go).
// GitHub starts no workflow run on a pull request that conflicts, so no run
// comes until a person approves the PR and the city merges its target in. On an
// approved PR the check stays the city's work, since that merge is the city's
// next move.
func notRunAwaitsReview(a pr.Answer) bool {
	var dirty, unapproved bool
	for _, c := range a.Conditions {
		switch c.Kind {
		case pr.KindMergeState:
			dirty = c.Value == "DIRTY"
		case pr.KindApproval, pr.KindChangesRequested:
			unapproved = true
		}
	}
	return dirty && unapproved
}

// runFailed is the reason a review run that ended without a result holds the
// PR, the machine's fault: the evaluator finds no passed result at the head it
// judged, no run attached to the anchor is live, the answer carries no result
// for that head and target at all ([pr.Answer.ReviewResult]), and a run
// attached to the anchor at that head and target has closed. It names the run
// that closed last. A run that is live is the city's work in flight, and the
// landing order pours another once the last one closed, so the reason stands
// until a run is attached again. A run its fresh look stopped ended without a
// result too, and while the look's question holds the PR it is no fault of
// the machine's but a ruling a person owes, which that gate's own reason says.
func runFailed(a pr.Answer, f Facts) (Reason, bool) {
	if a.Head == "" || !slices.ContainsFunc(a.Conditions, func(c pr.Condition) bool { return c.Kind == pr.KindReview }) {
		return Reason{}, false
	}
	if slices.ContainsFunc(f.Gates, func(g person.Blocker) bool { return g.Open() && g.AwaitID == review.LookQuestionKey }) {
		return Reason{}, false
	}
	var last *Run
	for i, r := range f.Runs {
		if !strings.EqualFold(r.Status, "closed") {
			return Reason{}, false
		}
		if r.Head == a.Head && r.Target == a.Target && (last == nil || r.ClosedAt > last.ClosedAt) {
			last = &f.Runs[i]
		}
	}
	if last == nil || a.ReviewResult != nil {
		return Reason{}, false
	}
	return Reason{ID: last.ID, Title: fmt.Sprintf("review run %s ended without a result at %s, and the landing order pours another; "+
		"a second that ends so asks a person through a review-run-failed gate", last.ID, a.Head)}, true
}

// RenderHeld returns the held: value of each of [RenderReasons], once each, as
// [Held] does of [Reasons].
func RenderHeld(a pr.Answer, f Facts) []Hold { return holdsOf(RenderReasons(a, f)) }

// RenderOwnAttention reports what [OwnAttention] does, for a PR on Gas Town's
// pending record: whether [Render] still reads needs-attention once each human
// gate and each bead a person owes that holds the PR is answered, such as for a
// failed required check, a hold set by hand, a review thread or a merge state
// only a person moves. The evaluator names a wait of the bead's own on such a
// bead as a condition, so the condition is answered with the bead.
func RenderOwnAttention(a pr.Answer, f Facts) bool {
	answered := slices.Concat(f.Gates, f.Owed)
	a.Conditions = slices.DeleteFunc(slices.Clone(a.Conditions), func(c pr.Condition) bool {
		return c.Kind == pr.KindWait && slices.ContainsFunc(answered, func(b person.Blocker) bool { return b.ID == c.ID })
	})
	f.Gates, f.Owed = nil, nil
	return Render(a, f) == NeedsAttention
}

// threadsHeld is how many review threads the answer names as waiting on the
// city's answer, or 0 while something of the city's acts on them: a post the
// city has not taken, or anything [acting] names.
func threadsHeld(a pr.Answer, f Facts) int {
	if acting(a, f) || slices.ContainsFunc(a.Conditions, func(c pr.Condition) bool { return c.Kind == pr.KindFeedback }) {
		return 0
	}
	n := 0
	for _, c := range a.Conditions {
		if c.Kind == pr.KindThread {
			n++
		}
	}
	return n
}

// acting reports whether work of the city's acts on the PR: a wait of the
// bead's own on a bead that is not a gate, a bead a person owes, one that waits
// on work of its own first ([Facts.Staying]) or another open pull request
// ([Facts.PRs]), such as work on the PR's branch, a review run, the ask the
// landing order files for a failed check, or a bring-current. A bead that waits
// on its work acts on nothing of the PR's, and neither does another open pull
// request the PR's bead waits on directly, whose work is its own. A wait on any
// other bead counts as work, even when that bead waits on another open pull
// request in turn.
func acting(a pr.Answer, f Facts) bool {
	others := slices.Concat(f.Gates, f.Owed, f.Staying, f.PRs)
	other := func(id string) bool {
		return slices.ContainsFunc(others, func(b person.Blocker) bool { return b.ID == id })
	}
	return slices.ContainsFunc(a.Conditions, func(c pr.Condition) bool {
		return c.Kind == pr.KindWait && !other(c.ID)
	})
}
