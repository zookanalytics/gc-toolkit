// Package record is Gas Town's pending-through-merge record on the bead that
// owns a pull request (gastown/commands/pr-merge-reconcile/run.sh in
// gascity-packs at 7f86098c04ea), in the pr domain: the record's keys, the
// values its merge_result takes, the writes that set them, and the store's
// record lock that every writer of the record takes. The pr domain's verbs
// decide which write a bead gets. This package says what each write sets, so
// the record's keys are declared and spelled here alone.
//
// Other domains read the record through Read, or through the reading faces of
// the keys whose value is their whole question (Result, PRURL, PRNumber,
// Rejection) and the selection OnTarget, and write none of it.
package record

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// The values merge_result takes on the record, with Gas Town's meanings
// (specs/tk-1tfzr71.66/design.md, section 6).
const (
	// Pending: the PR is open at the head the record names, and the bead waits
	// on its merge, blocked and assigned to nobody. The head is one the
	// refinery validated, or one a review run takes up because an ask on the
	// PR sends work back to its branch: a head the refinery's gate failed, or
	// a changed head the landing order records for that run.
	Pending = "pull_request_pending"
	// HeadChanged: the PR is open at a head the refinery has not validated. The
	// bead is open and keeps the marker until the landing order hands the head
	// on. The order assigns the bead to the refinery once no withdrawal and no
	// review run holds the head, and once nothing else holds the bead but
	// conversations and asks, it wakes the refinery to validate the head, or,
	// when an ask a review run can take holds the head, records it pending for
	// that run (Pending).
	HeadChanged = "pull_request_head_changed"
	// Merged: the PR merged the validated head, and the merge commit is on the
	// target. The bead is closed.
	Merged = "mr_merged"
	// Incomplete: a writer that died between the publication's two writes left
	// the record half written, so the bead goes back to the refinery to be
	// validated again.
	Incomplete = "pull_request_record_incomplete"
	// Invalid: the PR's URL, number, branch or base no longer match the record,
	// or the record cannot be read as one.
	Invalid = "pull_request_reconcile_invalid"
	// ClosedUnmerged: the PR closed without merging.
	ClosedUnmerged = "pull_request_closed_unmerged"
	// MergedUnvalidatedHead: the PR merged a head the refinery did not validate.
	MergedUnvalidatedHead = "pull_request_merged_unvalidated_head"
	// EvidenceContradiction: GitHub's merge facts contradict a recorded merge.
	EvidenceContradiction = "pull_request_merge_evidence_contradiction"
	// LegacyClosed: a closed bead that still carries the marker and records no
	// verified merge, such as one a close that took no lock reached between
	// the publication's two writes.
	LegacyClosed = "pull_request_legacy_closed_unverified"
	// CloseRefused: the PR merged the validated head and the merge commit is on
	// the target, but bd refused to close the bead, such as for an open child or
	// a live blocker. The record keeps the merge's evidence beside it. Gas
	// Town's record has no such value: its run retries the close.
	CloseRefused = "pull_request_merged_close_refused"
)

// OnRecord reports whether a bead whose merge_result is v owns a PR open on the
// record, at the head the refinery validated or at one it has not.
func OnRecord(v string) bool { return v == Pending || v == HeadChanged }

// PRMerged reports whether a bead whose merge_result is v had its PR merge into
// its merged_target, as GitHub reported it: at the validated head, whether bd
// closed the bead or refused the close, or at a head the refinery did not
// validate. Either way the PR's commits are on the target.
func PRMerged(v string) bool { return v == Merged || v == CloseRefused || v == MergedUnvalidatedHead }

// Exception reports whether v is one of the record's exceptions, each of which
// keeps the bead blocked behind a human gate keyed by v.
func Exception(v string) bool {
	switch v {
	case Invalid, ClosedUnmerged, MergedUnvalidatedHead, EvidenceContradiction, LegacyClosed, CloseRefused:
		return true
	}
	return false
}

// Record is the record a bead carries, each value as it is stored, "" where the
// bead carries none. Marked is whether it carries pr_reconcile_pending=true,
// the marker that a reconciliation is still owed.
type Record struct {
	Result                   string
	URL, Number, Repo        string
	Head, Observed           string
	State, CheckedAt         string
	Target                   string
	MergedSHA, MergedAt      string
	ExistingPR               string
	BlockedReason, Rejection string
	Marked                   bool
}

// Read reads the record r carries. A value that does not decode is an error.
func Read(r *ledger.Record) (Record, error) {
	var err error
	get := func(k ledger.Key[string]) string {
		v, _, e := k.Get(r)
		if e != nil && err == nil {
			err = e
		}
		return strings.TrimSpace(v)
	}
	rec := Record{
		Result: get(mergeResultKey), URL: get(prURLKey), Number: get(prNumberKey), Repo: get(prRepoKey),
		Head: get(prHeadKey), Observed: get(observedHeadKey), State: get(prStateKey), CheckedAt: get(checkedAtKey),
		Target: get(mergedTargetKey), MergedSHA: get(mergedSHAKey), MergedAt: get(mergedAtKey),
		ExistingPR: get(existingPRKey), BlockedReason: get(blockedReasonKey), Rejection: get(rejectionReasonKey),
		Marked: get(pendingKey) == "true",
	}
	return rec, err
}

// Marked selects the beads that carry the marker, closed ones among them,
// whatever value it holds: a reader keeps the ones whose record reads Marked.
func Marked() ledger.Selection { return ledger.Carrying(pendingKey).WithClosed() }

// NamingPR selects the live beads that name a PR: those that carry pr_url, and
// those that carry existing_pr. A reader keeps the ones that own the PR they
// name.
func NamingPR() []ledger.Selection {
	return []ledger.Selection{ledger.Carrying(prURLKey), ledger.Carrying(existingPRKey)}
}

// Refreshed records on a bead on the record what the one-PR update saved of
// its PR: the PR's state as GitHub gave it, lower-cased, and when it saved it.
func Refreshed(w *ledger.Write, state, now string) {
	prStateKey.Set(w, state)
	checkedAtKey.Set(w, now)
}

// The writes. Each sets what one act of the record sets, and the verb that
// makes it adds the guard on what it read.

// Arm is the first of a publication's two writes, made while the bead is still
// open: the marker, and the PR the refinery may reuse, so a writer that dies
// before the second write leaves an open bead that names its PR, never a
// blocked bead with half a record.
func Arm(w *ledger.Write, prURL string) {
	pendingKey.Set(w, "true")
	existingPRKey.Set(w, prURL)
}

// Publication is the PR a publication records: its URL, number and repository,
// the head the refinery validated, and the branch it is to merge into.
type Publication struct {
	URL, Repo, Head, Target string
	Number                  int
}

// Publish is the publication's second write, the whole record in one write: the
// bead blocked and assigned to nobody, since the refinery's work on it ends
// here, merge_result pending, the PR's identity, the validated head and the
// target, with the marker set again in case a recovery cleared it between the
// two writes, and the evidence of an earlier round cleared.
func Publish(w *ledger.Write, p Publication) {
	w.Status("blocked")
	w.Assignee("")
	pendingKey.Set(w, "true")
	mergeResultKey.Set(w, Pending)
	prURLKey.Set(w, p.URL)
	prNumberKey.Set(w, strconv.Itoa(p.Number))
	prHeadKey.Set(w, p.Head)
	prRepoKey.Set(w, p.Repo)
	mergedTargetKey.Set(w, p.Target)
	blockedReasonKey.Set(w, "Awaiting verified merge of "+p.URL)
	for _, k := range []ledger.Key[string]{rejectionReasonKey, mergedSHAKey, mergedAtKey, existingPRKey,
		observedHeadKey} {
		k.Clear(w)
	}
}

// Block finishes a publication whose second write landed and whose bead is
// still open: the bead moves to blocked and to nobody, as Publish leaves it.
func Block(w *ledger.Write) {
	w.Status("blocked")
	w.Assignee("")
}

// Requeue records a PR open at a head the refinery has not validated: the bead
// open, merge_result head changed, the head found, and why, keeping the
// validated head. With to naming the refinery, the same write assigns the bead
// to it, and with to empty the bead stays assigned to nobody, as while a
// withdrawal still open on the bead or a review run attached to it holds the
// head from the refinery. The marker stays either way, unlike Gas Town's
// requeue (requeue_changed_open_head), which clears it in the same write: the
// landing order reads the record again until it has woken the refinery for a
// head the refinery can take, and then hands the head over (Settle).
func Requeue(w *ledger.Write, prURL, observed, reason, to string) {
	w.Status("open")
	mergeResultKey.Set(w, HeadChanged)
	existingPRKey.Set(w, prURL)
	observedHeadKey.Set(w, observed)
	rejectionReasonKey.Set(w, reason)
	blockedReasonKey.Clear(w)
	if to != "" {
		w.Assignee(to)
	}
}

// Mark sets the marker on a bead whose record has none, so the landing order
// reads the record again: a withdrawal filed on a bead the order requeued
// waits for the order to carry it out, and a changed head or a half-written
// record that another wait holds waits for the order to wake the refinery.
func Mark(w *ledger.Write) { pendingKey.Set(w, "true") }

// Settle hands an open bead's changed head, or its half-written record, to the
// refinery once the landing order has woken it: the bead assigned to it, and
// the marker cleared, the write Gas Town's recovery of an interrupted requeue
// makes.
func Settle(w *ledger.Write, refinery string) {
	w.Assignee(refinery)
	for _, k := range []ledger.Key[string]{pendingKey, blockedReasonKey} {
		k.Clear(w)
	}
}

// Revalidate sends a half-written record back to the refinery for its full
// validation: the bead open, merge_result incomplete, why, and the partial
// evidence cleared, keeping the PR the refinery may reuse so it opens no second
// one. With to naming the refinery, the same write assigns the bead to it, and
// with to empty the bead keeps its assignee. The marker stays either way: the
// landing order reads the record again until it has woken the refinery for a
// record the refinery can take, and then hands the record over (Settle).
func Revalidate(w *ledger.Write, reason, to string) {
	w.Status("open")
	mergeResultKey.Set(w, Incomplete)
	rejectionReasonKey.Set(w, reason)
	for _, k := range []ledger.Key[string]{prURLKey, prNumberKey, prHeadKey, prRepoKey, mergedSHAKey,
		mergedTargetKey, mergedAtKey, observedHeadKey, blockedReasonKey} {
		k.Clear(w)
	}
	if to != "" {
		w.Assignee(to)
	}
}

// Except records one of the exceptions: the bead blocked, merge_result the
// exception, and why. The marker stays until the verb has filed the human gate
// keyed by the exception and cleared it (Unmark), so a run that stops between
// the two leaves the gate for the next run to file.
func Except(w *ledger.Write, result, reason string) {
	w.Status("blocked")
	mergeResultKey.Set(w, result)
	blockedReasonKey.Set(w, reason)
}

// Refuse records a verified merge whose close bd refused, CloseRefused: the
// exception, with the merge's evidence beside it, so the person who clears what
// held the close finds the landing recorded and closes the bead as landed. The
// evidence includes the work record, so that close carries one whichever
// command the person makes it with.
func Refuse(w *ledger.Write, l Landing, reason string) {
	Except(w, CloseRefused, reason)
	evidence(w, l)
}

// Landing is a merge the landing order verified: the merge commit, the target
// it was found on, and when GitHub says the PR merged.
type Landing struct {
	MergedSHA, Target, MergedAt string
}

// Land records the verified merge and closes the bead in one write, the marker
// cleared as the close lands, since the pack runs no artifact cleanup after the
// close. note rides the close as its reason, which bd's update does not set.
func Land(w *ledger.Write, l Landing, note string) {
	w.Status("closed")
	mergeResultKey.Set(w, Merged)
	evidence(w, l)
	for _, k := range []ledger.Key[string]{rejectionReasonKey, blockedReasonKey, pendingKey} {
		k.Clear(w)
	}
	w.Note(note)
}

// evidence records the verified merge l: the merge commit, the target it is on
// and when GitHub says the PR merged, with the work record that names the work
// shipped in that commit on the target (ledger.Write.WorkRecord). The record is
// written whole, since workspace-setup stamps gc.work_branch with the branch the
// work was cut on, which does not reach a squash merge's commit.
func evidence(w *ledger.Write, l Landing) {
	mergedSHAKey.Set(w, l.MergedSHA)
	mergedTargetKey.Set(w, l.Target)
	mergedAtKey.Set(w, l.MergedAt)
	w.WorkRecord("shipped", l.MergedSHA, l.Target)
}

// Unmark clears the marker and nothing else, on a bead whose record needs no
// further run: one whose exception's human gate has filed, and one closed on a
// verified merge.
func Unmark(w *ledger.Write) { pendingKey.Clear(w) }

// Valid reports whether p names a PR the record can hold: a URL on a host,
// whose repository and number it names, a head that is a full object name, and
// a target.
func (p Publication) Valid() error {
	host, repo, number, ok := ParseURL(p.URL)
	switch {
	case !ok:
		return fmt.Errorf("%q is not a pull request's URL (https://<host>/<owner>/<repo>/pull/<number>)", p.URL)
	case host == "" || !strings.EqualFold(repo, p.Repo) || number != p.Number:
		return fmt.Errorf("the URL %s does not name %s#%d", p.URL, p.Repo, p.Number)
	case !IsObjectID(p.Head):
		return fmt.Errorf("%q is not a full commit id", p.Head)
	case p.Target == "":
		return fmt.Errorf("the publication names no target")
	}
	return nil
}
