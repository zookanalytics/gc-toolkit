// Package prstatus is the one definition of what holds a PR and where the PR
// stands. Every reader asks it: the PR's labels through the landing order's
// listing and through `gctk pr status`, gc-helm.sh engage through that verb,
// and the helm board (services/helm), which imports the package. [Read] gathers
// what the city records about each anchor through a [Store], which holds no rule
// of its own: the command and the board's listing both read through the one
// Store over the ledger ([Over]), each over its own pass. [Derive], [Held] and
// [Reasons] decide from the [Facts] it gathers. No reader decides any of it for
// itself, and no reader gathers any of it but the stuck prompts that hold up
// the city's work on a PR ([Facts.Prompts]), which only the board reads. So the
// readers agree but while such a prompt waits, when the board reads the PR as
// needing attention and its labels do not.
//
// Where the PR stands is the anchor's status: vocabulary — working, merging,
// needs-review, waiting-on-pr, needs-attention — which says whose move comes
// next on an open PR. A resolved PR has none: the label writer takes both label
// families off a PR that merged or closed, where GitHub's own state takes over.
//
// What holds an open PR is what the city will not clear on its own: an open
// human gate on the PR or behind a bead it waits on, review feedback the city has
// not answered, a bead a person owes the next move on, among the PR's blockers
// or behind a bead it waits on, a hold set by hand, or a fault of the PR's own
// that nothing of the city's moves, such as a required check that failed with
// no work of the city's on it. [Holding] reads the gates and the beads a person
// owes through the PR's `blocks` edges. [Reasons] and [RenderReasons] name each
// thing that holds the PR, and the PR reads needs-attention exactly while one
// stands, so needs-attention always names what it needs. [Held] names their
// kinds as values of the `held:` label family, and more than one can stand.
//
// Another open pull request the PR waits on, on its own blockers or behind a bead
// it waits on, is no reason: it holds the PR until it merges, whatever its own
// state, so the PR reads waiting-on-pr, and what holds that pull request is its
// own concern ([Holds.PRs]).
//
// The facts are state the city records: the anchor's holds
// (merge_hold/rebase_hold), the open human gates, the beads a person owes the
// next move on and the open pull requests that its `blocks` edges reach, the
// anchor's landing state
// (merge_result), the review runs attached to it, its in-flight set, any
// live bead carrying anchor_bead, and the stuck prompts a reader hands in. The
// rule reads none of GitHub's state itself:
// the working -> needs-review flip rests on that live work, which closes as it
// hands back.
//
// Gas Town's pending record is the record a PR's bead carries from its
// publication to its merge, whose values services/gctk/pr/record declares and
// docs/state-machine.md ("The pending record") defines. A PR on that record
// ([pr.OnRecord]) stands where the pr domain's evaluator says, in the same
// vocabulary: [Render], [RenderHeld] and
// [RenderReasons] read its answer beside the facts [Read] gathers. `gctk pr
// status`, and through it the labels and engage, and the rig board
// (services/helm/internal/rigboard) ask the evaluator over the read the one-PR
// update saved on the PR's bead and the store as it stands
// ([pr.FromStore]), so none of them reads GitHub, and a change in the city
// shows at its next read. Until the PR watch's next pass reads a PR whose saved
// read is absent, or is not of the PR at the head the store holds, the
// evaluator's answer carries one condition, [pr.KindGitHubUnread], in place of
// GitHub's, and [Render] decides where the PR stands.
//
// The evaluator reads GitHub's merge state, its draft flag and each required
// check, so it tells a required check still running from a wedge, which GitHub
// reports alike as BLOCKED. [Derive], [Held] and [Reasons] read the facts
// alone: for a bead off the record, such as the one engage asks what holds or
// one whose record a writer left half written.
package prstatus

import (
	"fmt"
	"slices"

	"github.com/zookanalytics/gc-toolkit/services/gctk/session"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing/person"
)

// State is a PR anchor's status value: one label of the mutually-exclusive
// `status:` group. docs/pull-request-states.md ("The labels on a pull
// request") gives each value to a person, with what the person can do.
type State string

const (
	// Working: a PR the city is changing, approved or not, as [Render] decides.
	// Live work is anchored to it, or it is a draft the city marks ready once
	// its review loop passes. No human input is needed.
	Working State = "working"
	// Merging: an approved PR with no known blocker. The city has it and
	// believes its next state is merged: required checks may still be running,
	// a merge-in rework or other city work may be in flight, or it waits for the
	// landing order's merge.
	Merging State = "merging"
	// NeedsReview: an unapproved PR with nothing in flight and nothing holding
	// it. The only thing left before it lands is a human's review verdict on its
	// settled head.
	NeedsReview State = "needs-review"
	// WaitingOnPR: another open pull request holds the PR ([Facts.PRs]), and
	// nothing else that a person has to act on does. It moves once that pull
	// request merges, whatever that pull request's state, so the move is on
	// that pull request and none is owed on this one.
	WaitingOnPR State = "waiting-on-pr"
	// NeedsAttention: something holds the PR that the city will not clear on its
	// own and that a person acts on, other than a review: each of its [Reasons]
	// or [RenderReasons], which name every one of them.
	NeedsAttention State = "needs-attention"
)

// Hold is a held: value, one thing that holds an open PR which the city will
// not clear on its own. Each value is a `held:` label of its own, beside the one
// status value, so more than one can stand at once. docs/pull-request-states.md
// gives each value to a person, with what the person can do.
type Hold string

const (
	// HeldGate: an open human gate holds the anchor ([Facts.Gates]). Only a
	// person clears it.
	HeldGate Hold = "gate"
	// HeldReview: review feedback the city has not answered holds the PR, on any
	// base, approved or not, and nothing in flight acts on it, so answering or
	// resolving it falls to a person: the review threads the evaluator finds
	// waiting on the city's answer, by the rule [RenderReasons] states.
	HeldReview Hold = "review"
	// HeldBlocked: a blocker holds the PR that no automated actor will clear:
	// a bead a person owes the next move on that the PR waits on, on its own
	// blockers or behind a bead it waits on ([Facts.Owed]), a hold set by hand,
	// or a fault of the PR's own that nothing of the city's moves, such as a
	// required check that failed with no work of the city's on it, a merge state
	// only a person moves, or a PR that is not open or not the one its record
	// names. Live work that waits on such a bead is not the city changing the
	// PR. A blocker the city is changing or landing is no hold.
	HeldBlocked Hold = "blocked"
)

// Facts is the state the city records about the anchor. [Read] gathers it.
type Facts struct {
	// MergeHold is the merge hold a person set, an operator freeze or another
	// hold on the merge, as pr.Holds reads it: its text, "" when none is set.
	MergeHold string
	// RebaseHold is the rebase hold a person set, as pr.Holds reads it: its
	// text, "" when none is set.
	RebaseHold string
	// Gates are the open human gates that hold the anchor, on the anchor itself
	// or behind a bead it waits on, nearest first, as [Holding] reads them
	// ([Holds.Gates]). Only a person clears a human gate. While one stands the
	// merge is refused: the landing order's evaluator holds a PR's merge on each
	// open wait of its bead, the gate on the anchor or the open blocker the gate
	// holds. So a gate reads as a hold, as merge_hold and rebase_hold do,
	// whatever work is in flight. A conversation is no human gate, so it is
	// never among them: one that holds the anchor's merge is among Owed.
	Gates []person.Blocker
	// Owed are the beads other than human gates that a person owes the next move
	// on, on the anchor's own blockers or behind a bead it waits on, nearest
	// first, as [Holding] reads them ([Holds.Owed]): a decision, or a
	// conversation that holds the PR's merge until it closes. No automated actor
	// will move any of them, so each holds the PR.
	Owed []person.Blocker
	// PRs are the open pull requests the PR waits on, on the anchor's own
	// blockers or behind a bead it waits on, such as the PR a rework builds on
	// or the one that fixes a failure its target carries, nearest first, as
	// [Holding] reads them ([Holds.PRs]). Each holds the PR until it merges,
	// whatever its own state, so the PR reads waiting-on-pr while one does and
	// nothing else a person acts on holds it.
	PRs []person.Blocker
	// Staying are the beads a person would owe that the PR waits on, on its own
	// blockers or behind a bead it waits on, while each waits on work of its own
	// first, as [Holding] reads them ([Holds.Staying]): a conversation whose
	// sitting stays for the work it sent, or a decision a ruling left waiting on
	// the work it sent. Each holds the merge until that work closes, so the PR
	// waits on that work first and is no person's move yet, approved or not.
	// Once the work closes, the bead is among Owed.
	Staying []person.Blocker
	// InFlightCount is the size of the anchor's in-flight set: every bead
	// carrying anchor_bead, any task_kind, at one of [InFlightStatuses].
	// Non-zero means the city is acting on the PR.
	InFlightCount int
	// MergeResult is metadata.merge_result, the anchor's landing state. A value
	// pr.OnRecord names is a PR on Gas Town's pending record, which the pr
	// domain's evaluator answers for and [Render] renders.
	MergeResult string
	// Runs are the review runs attached to the anchor, open and closed: the
	// roots of mol-pr-review its own `blocks` edges name.
	Runs []Run
	// Prompts are the stuck prompts ([session.Stuck]) that hold up work the
	// city does on the PR, such as its review or its rework. Each is a
	// person's move, since that work moves again only once a person answers
	// it. [Read] gathers none: they come from Gas City's live list of the
	// prompts sessions wait at, which standing reads for the helm board and
	// hands in. The PR's labels and `gctk pr status` read no such list, so
	// they read the PR as though no prompt held it up.
	Prompts []session.Prompt
}

// Run is a review run attached to an anchor, as its root reads: its id, its
// status, the head and the target it was poured at, and when it closed.
type Run struct {
	ID, Status, Head, Target, ClosedAt string
}

// reviewFormula is the formula of a review run.
const reviewFormula = "mol-pr-review"

// runsOf is the review runs among an anchor's blockers.
func runsOf(blockers []person.Blocker) []Run {
	var out []Run
	for _, b := range blockers {
		if keyText(kindKey, b.Record) != "workflow" || keyText(formulaNameKey, b.Record) != reviewFormula {
			continue
		}
		out = append(out, Run{ID: b.ID, Status: b.Status, Head: keyText(runHeadVar, b.Record),
			Target: keyText(runTargetVar, b.Record), ClosedAt: b.ClosedAt})
	}
	return out
}

// InFlightStatuses are the statuses at which a bead carrying anchor_bead is in
// its anchor's in-flight set, whatever its task_kind: bd-lib.sh's anchor
// statuses (_BD_ANCHOR_STATUSES) less closed. [Read] asks its [Store] for the set
// over them.
var InFlightStatuses = []string{"open", "in_progress", "blocked", "deferred", "hooked", "pinned"}

// Derive returns the state the anchor projects from the facts alone, which
// hold no approval: only the evaluator's answer for a PR on the pending record
// reads one ([Render]). Precedence: needs-attention > waiting-on-pr > working
// > needs-review. The PR reads needs-attention exactly while one of its
// [Reasons] stands, whatever else does. Another open pull request it waits on
// comes next, since nothing moves the PR until that one merges. A bead among
// [Facts.Staying] holds the merge until the work it waits on closes, so the PR
// is working while one does. Live city work comes before the review verdict it
// leads to, and the verdict is what remains when neither stands.
func Derive(f Facts) State {
	switch {
	case len(Reasons(f)) > 0:
		return NeedsAttention
	case len(f.PRs) > 0:
		return WaitingOnPR
	case len(f.Staying) > 0, f.InFlightCount > 0:
		return Working
	}
	return NeedsReview
}

// Held returns what holds the PR, in the order gate, blocked, and nothing when
// the PR is not held: the held: value of each of its [Reasons], once each. A
// value stands only while its condition does, so the first derivation after
// the condition clears leaves it out.
func Held(f Facts) []Hold { return holdsOf(Reasons(f)) }

// OwnAttention reports whether the PR reads needs-attention for a reason of its
// own: one [Derive] still reads once each human gate and each bead a person owes
// the next move on that holds it is answered, such as a merge or rebase hold,
// or a stuck prompt ([Facts.Prompts]). A PR whose needs-attention rests on
// those beads alone has none, and answering them is the person's move on it.
func OwnAttention(f Facts) bool {
	f.Gates, f.Owed = nil, nil
	return Derive(f) == NeedsAttention
}

// holdsOf is the held: value of each reason, once each, in their order. A
// reason that is the machine's fault stands for none.
func holdsOf(reasons []Reason) []Hold {
	var held []Hold
	for _, r := range reasons {
		if r.Held != "" && !slices.Contains(held, r.Held) {
			held = append(held, r.Held)
		}
	}
	return held
}

// Reason is one thing that holds an open PR: the held: value it stands for, and
// what it is. A human gate or a bead a person owes the next move on is a bead,
// which ID names and Title quotes, and engaging that bead is how a person acts
// on it. A hold set by hand, review threads, a fault of the PR's own and a
// stuck prompt are the PR's, so ID is empty and Title says what holds the PR.
// Held is empty for the machine's own fault, which no held: label names: a
// review run that ended without a result at the PR's head, or a gate a review
// run's failure filed ([IsMachineGate]). It reads needs-attention, as the
// city's machinery failing rather than a person's hold or a ruling owed. Held
// is empty for a stuck prompt too, which is the city's work waiting on a
// person's answer, and no label writer is handed one ([Facts.Prompts]).
type Reason struct {
	Held  Hold   `json:"held"`
	ID    string `json:"id"`
	Title string `json:"title"`
}

// gateReason is the reason a human gate holds the PR: a person's hold, or the
// machine's fault for a gate a review run's failure filed.
func gateReason(g person.Blocker) Reason {
	if IsMachineGate(g) {
		return Reason{ID: g.ID, Title: g.Title}
	}
	return Reason{Held: HeldGate, ID: g.ID, Title: g.Title}
}

// Reasons returns each thing that holds the PR, in the order of the held:
// values they stand for: each open human gate, nearest first, then each stuck
// prompt, oldest first, then each bead a person owes the next move on, nearest
// first, then each hold set by hand. Nothing holds a PR whose list is empty,
// and [Derive] reads needs-attention exactly while it is not.
func Reasons(f Facts) []Reason {
	var out []Reason
	for _, g := range f.Gates {
		out = append(out, gateReason(g))
	}
	out = append(out, promptReasons(f.Prompts)...)
	for _, b := range f.Owed {
		out = append(out, Reason{Held: HeldBlocked, ID: b.ID, Title: b.Title})
	}
	for _, h := range []struct{ name, value string }{{"merge hold", f.MergeHold}, {"rebase hold", f.RebaseHold}} {
		if h.value != "" {
			out = append(out, handHold(h.name, h.value))
		}
	}
	return out
}

// promptReasons is the reason each stuck prompt holds the PR, in its words.
func promptReasons(prompts []session.Prompt) []Reason {
	var out []Reason
	for _, p := range prompts {
		out = append(out, Reason{Title: p.Words})
	}
	return out
}

// handHold is the reason a hold set by hand holds the PR: name says which, and
// value is what the bead holds, in the words the pr evaluator's hold condition
// uses, so the PR reads alike on and off the pending record.
func handHold(name, value string) Reason {
	return Reason{Held: HeldBlocked, Title: fmt.Sprintf("a %s is set on the bead (%s)", name, value)}
}

// threadsAwaiting says how many review threads wait on the city's answer.
func threadsAwaiting(n int) string {
	if n == 1 {
		return "1 review thread waits on the city's answer"
	}
	return fmt.Sprintf("%d review threads wait on the city's answer", n)
}
