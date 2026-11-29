package pr

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/conversation"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/record"
	"github.com/zookanalytics/gc-toolkit/services/gctk/review"
	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
)

// The hand-over to the refinery of a changed head, and of a record a dead
// writer left half written (specs/tk-1tfzr71.165/gas-city-search.md,
// specs/tk-1tfzr71.209/gas-city-search.md,
// specs/tk-1tfzr71.202/gas-city-search.md). A record owes the hand-over while
// it carries the marker, and the hand-over is the write that assigns the bead
// to the refinery and clears the marker. A changed head is held from the
// refinery while a withdrawal is open on the bead or a review run is attached
// to it, and the bead stays assigned to nobody then, since Gas City retires a
// workflow at its next claim once its input bead is assigned to an agent
// outside it (workflowInputMembersSettled).
//
// The refinery can take the bead at its next search once nothing holds it but
// merge holds: a conversation on the PR, or an ask on it, each of which holds
// the PR's merge and not the refinery's take of the head (gctk refinery next).
// Gas City gives the refinery no turn for a bead a merge hold holds. An open
// bead assigned to a session is demand that wakes it only while the store
// reads the bead ready (workBeadHasAwakeDemand), which a merge hold's blocks
// edge keeps it from being, and core's cascade-nudge-on-blocker-close nudges a
// bead's assignee only once no other blocker still holds it (still_held). So
// whenever the refinery can take the bead, the run assigns the bead to the
// refinery, wakes and nudges it, and only then clears the marker, and the
// search the wake starts lists the bead by then. A wake that does not land
// keeps the marker, so the next run wakes the refinery again.
//
// While another wait holds the bead, such as a human gate, the bead is not the
// refinery's to take yet. The run assigns the bead to the refinery, keeps the
// marker and wakes no one. Each later run reads the record in its pass, with
// no lock and no write while that wait holds it, and the first run that finds
// nothing but merge holds holding the bead hands it over. A bead the refinery
// is assigned whose changed head or half-written record carries no marker
// while another wait holds it, such as one the refinery parked behind a gate
// of its own after it took the head, owes the marker (owesMark), so it is
// handed over the same way once that wait closes.
//
// A changed head that an ask a review run can take holds is the run's to
// replace: the landing order pours a run only for a record pending at the PR's
// head (admit), whose head the run checks before it works (review.Step), and
// the refinery's validation of a head the run then replaces is spent for
// nothing. So when the refinery could take such a head, the run records the PR
// pending at that head in place of the wake, and its next run pours the review
// run that takes the ask. A head the review run pushes comes to this hand-over
// once the run ends. A head the run leaves as it was, because it answers its
// asks with no push, merges with no refinery validation, as
// docs/state-machine.md says of a head on the pending record. A run records no
// error for a hand-over it could not finish: the marker stays on the bead, and
// the next run finds the same changed head, or the same half-written record,
// and hands it over (specs/tk-1tfzr71.149/design.md, section 11).

// handover is what holds a bead whose changed head or half-written record the
// run would hand to the refinery. holds are its merge holds, the conversations
// and the asks on its PR, which hold the PR's merge and not the refinery's take
// of the bead. others are the other waits, each of which holds the bead from
// the refinery. asks are the asks on the PR that a review run can take now,
// open with nothing holding them.
type handover struct {
	holds  []hold
	others []string
	asks   []string
}

// takeable reports whether the refinery can take the bead now: nothing holds
// it but merge holds.
func (h handover) takeable() bool { return len(h.others) == 0 }

// heldWhy says why a bead another wait holds waits for its hand-over.
func (h handover) heldWhy() string {
	noun, verb := "wait ", "holds"
	if len(h.others) > 1 {
		noun, verb = "waits ", "hold"
	}
	return noun + strings.Join(h.others, ", ") + " " + verb + " the bead, so the refinery is woken once nothing " +
		"else holds it but conversations and asks"
}

// owedHandOver is what the record s read owes for a changed head or a
// half-written record that no open withdrawal and no attached review run
// holds. While another wait holds a bead the refinery is assigned that keeps
// its marker, the record owes nothing this run, which then takes no lock for
// it. Otherwise it owes the hand-over (handOverRead), on this decision's read
// of what holds the bead. said is what a wake tells the refinery, and action
// and detail are what the hand-over reports.
func (u *run) owedHandOver(s state, said news, action, detail string) plan {
	h, err := u.handoverOf(s.reads, s)
	if err == nil && !h.takeable() && s.assignee == u.Refinery && s.rec.Marked {
		return none(s, ActChecked, detail+"; "+h.heldWhy())
	}
	return doing(func(ctx context.Context, _ carriedOut) RunOutcome {
		return u.handOverRead(ctx, s, h, err, said, action, detail)
	})
}

// handOver hands a changed head that no open withdrawal and no attached review
// run holds to the refinery, once it has read what holds the bead
// (handOverRead). action and detail are what the run did with the record before
// the hand-over, which its outcome reports. The wake is stopped once ctx, the
// act's, ends.
func (u *run) handOver(ctx context.Context, s state, action, detail string) RunOutcome {
	h, err := u.handoverOf(u.Ledger, s)
	return u.handOverRead(ctx, s, h, err, headChanged, action, detail)
}

// handOverRead hands what the bead s read carries for the refinery to it, on h,
// the read of what holds the bead, which failed with unread. A read that failed
// keeps the marker, for the next run to read it again. While another wait holds
// the bead, the bead is assigned to the refinery and keeps the marker, and no
// one is woken (keepOwed). A changed head that an ask a review run can take
// holds, at the head the saved read shows the PR open at, is recorded pending
// for that run (recordForRun). Otherwise the refinery is woken and nudged with
// said before the marker clears (wakeAndSettle).
func (u *run) handOverRead(ctx context.Context, s state, h handover, unread error, said news, action, detail string) RunOutcome {
	switch {
	case unread != nil:
		return u.handOverLater(s, detail, "what holds the bead did not read, so the next run reads it again: "+unread.Error())
	case !h.takeable():
		return u.keepOwed(s, detail, h)
	case said == headChanged && len(h.asks) > 0:
		if at, ok := savedOpenHead(s); ok && at == s.rec.Observed {
			if out, ok := u.recordForRun(s, at, detail, h); ok {
				return out
			}
		}
	}
	return u.wakeAndSettle(ctx, s, said, h.holds, action, detail)
}

// revalidate sends a record a dead writer left half written back to the
// refinery for its full validation, and requests no merge. The write that sends
// it back keeps the marker, and it assigns the bead to the refinery unless the
// read of what holds the bead failed. Whenever the refinery can take the bead, the
// refinery is then woken and nudged before the marker clears (wakeAndSettle),
// so a wake that does not land leaves the next run to wake it again. While
// another wait holds the bead, the run wakes no one, and a later run hands the
// record over once that wait closes. A read of what holds the bead that fails
// keeps the bead's assignee, for the next run to read it again. The wake is
// stopped once ctx, the act's, ends.
func (u *run) revalidate(ctx context.Context, s state) RunOutcome {
	detail := "the record was half written: the bead goes back to the refinery, and no merge is requested"
	h, unread := u.handoverOf(u.Ledger, s)
	to := u.Refinery
	if unread != nil {
		to = ""
	}
	w := u.Ledger.Write(s.id)
	record.Revalidate(w, "Interrupted PR handoff record is incomplete; full refinery validation is required", to)
	done := u.commit(s, w, RunOutcome{Bead: s.id, Action: ActRevalidate, Detail: detail})
	if done.Action != ActRevalidate {
		return done
	}
	if unread != nil {
		return u.handOverLater(s, detail, "what holds the bead did not read, so the next run reads it again: "+unread.Error())
	}
	s.status, s.assignee = "open", u.Refinery
	if !h.takeable() {
		return RunOutcome{Bead: s.id, Action: ActRevalidate, Detail: detail + "; the bead is assigned to the refinery and " +
			"keeps the marker, and " + h.heldWhy()}
	}
	return u.wakeAndSettle(ctx, s, recordIncomplete, h.holds, ActRevalidate, detail)
}

// keepOwed leaves the hand-over owed on a bead another wait holds, h says
// which: the bead assigned to the refinery, so core's cascade nudge reaches it
// once nothing else holds the bead, and the marker kept, so a later run hands
// it over once only merge holds remain. A bead that is both already writes
// nothing.
func (u *run) keepOwed(s state, detail string, h handover) RunOutcome {
	if s.assignee == u.Refinery && s.rec.Marked {
		return RunOutcome{Bead: s.id, Action: ActChecked, Detail: detail + "; " + h.heldWhy()}
	}
	action := ActRequeued
	if s.rec.Result == record.Incomplete {
		action = ActRevalidate
	}
	w := u.Ledger.Write(s.id)
	if s.assignee != u.Refinery {
		w.Assignee(u.Refinery)
	}
	if !s.rec.Marked {
		record.Mark(w)
	}
	return u.commit(s, w, RunOutcome{Bead: s.id, Action: action,
		Detail: detail + "; the bead is assigned to the refinery and keeps the marker, and " + h.heldWhy()})
}

// recordForRun records the PR pending at head, the head it is open at, in place
// of the refinery's wake, for the review run that takes the asks h names: the
// bead blocked and assigned to nobody with the marker, as a publication leaves
// it (record.Publish), so the order's next run pours that run (admit). A head
// the run pushes gets the hand-over a changed head gets once the run ends, and
// a head it leaves as it was merges with no refinery validation. It reports
// false, and writes nothing, when the record does not name its PR whole, and
// the caller hands the head to the refinery instead.
func (u *run) recordForRun(s state, head, detail string, h handover) (RunOutcome, bool) {
	n, err := strconv.Atoi(s.rec.Number)
	p := record.Publication{URL: firstOf(s.rec.URL, s.rec.ExistingPR), Repo: s.rec.Repo, Number: n, Head: head, Target: s.rec.Target}
	if err != nil || p.Valid() != nil {
		return RunOutcome{}, false
	}
	noun, verb, them := "ask ", "is", "it"
	if len(h.asks) > 1 {
		noun, verb, them = "asks ", "are", "them"
	}
	w := u.Ledger.Write(s.id)
	record.Publish(w, p)
	return u.commit(s, w, RunOutcome{Bead: s.id, Action: ActRequeued, Detail: fmt.Sprintf("%s; %s%s %s open for "+
		"the review run that takes %s, so the PR is recorded pending at %s for that run in place of the refinery's "+
		"wake, and the refinery validates only a head that run pushes", detail, noun,
		strings.Join(h.asks, ", "), verb, them, head)}), true
}

// savedOpenHead is the head the read the PR watch saved on the bead s read
// shows the record's PR open at, and false when that read is missing, names
// another PR or shows it closed or merged.
func savedOpenHead(s state) (string, bool) {
	_, _, number, _ := record.ParseURL(firstOf(s.rec.URL, s.rec.ExistingPR))
	saved, _, err := githubReadKey.Get(s.row)
	if err != nil || saved == nil || saved.PR == nil || !strings.EqualFold(saved.PR.Repository, s.rec.Repo) ||
		saved.PR.Number != number || saved.PR.State != "OPEN" || !record.IsObjectID(saved.PR.Head) {
		return "", false
	}
	return saved.PR.Head, true
}

// news is what a hand-over's wake tells the refinery: what came of the PR's
// record, and what is the refinery's to do about it.
type news struct{ what, owed string }

var (
	// headChanged is a PR's head the refinery has not validated.
	headChanged = news{what: "PR head changed", owed: "the new head is yours to validate"}
	// recordIncomplete is a record a dead writer left half written.
	recordIncomplete = news{what: "PR record incomplete", owed: "its full validation is yours"}
)

// wakeAndSettle hands what the bead s read carries for the refinery, which it
// can take now, to the refinery. It first assigns the bead to the refinery
// with the marker kept, unless it is assigned already, then wakes and nudges
// the refinery with said, so the bead is the refinery's when the wake reaches
// it, and then clears the marker (settle). holds are the merge holds on the
// bead, none when nothing holds it. A wake that does not land keeps the
// marker, so the next run wakes the refinery again.
func (u *run) wakeAndSettle(ctx context.Context, s state, said news, holds []hold, action, detail string) RunOutcome {
	if s.assignee != u.Refinery {
		w := u.Ledger.Write(s.id)
		w.Assignee(u.Refinery)
		w.Guard(s.status, s.assignee)
		switch err := u.Ledger.Commit(w); {
		case errors.Is(err, ledger.ErrGuard):
			return RunOutcome{Bead: s.id, Action: ActMoved,
				Detail: detail + "; the bead moved before it was assigned to the refinery, so the next run reads it as it stands"}
		case err != nil:
			return RunOutcome{Bead: s.id, Action: ActFailed, Detail: detail + "; the bead's assignment to the refinery did not land: " + err.Error()}
		}
		s.assignee = u.Refinery
	}
	if err := u.wakeRefinery(ctx, s, said, holds); err != nil {
		return u.handOverLater(s, detail, fmt.Sprintf("%s, and the refinery's wake did not land, so the next run wakes it: %v",
			whatHolds(holds), err))
	}
	return u.settle(s, action, detail+"; "+whatHolds(holds)+", so the refinery was woken and nudged")
}

// settle hands what the bead s read carries for the refinery to it in one
// write, which assigns the bead to it and clears the marker (Settle).
func (u *run) settle(s state, action, detail string) RunOutcome {
	w := u.Ledger.Write(s.id)
	record.Settle(w, u.Refinery)
	w.Guard(s.status, s.assignee)
	switch err := u.Ledger.Commit(w); {
	case err == nil:
		return RunOutcome{Bead: s.id, Action: action, Detail: detail + "; the bead is assigned to the refinery and the marker is cleared"}
	case errors.Is(err, ledger.ErrGuard):
		return RunOutcome{Bead: s.id, Action: ActMoved,
			Detail: detail + "; the bead moved before it was handed to the refinery, so the next run reads it as it stands"}
	default:
		return RunOutcome{Bead: s.id, Action: ActFailed, Detail: detail + "; the hand-over to the refinery did not land: " + err.Error()}
	}
}

// handOverLater leaves the marker on a bead whose changed head or half-written
// record the run could not hand over, and writes nothing, so the next run finds
// the marker and hands the bead over.
func (u *run) handOverLater(s state, detail, why string) RunOutcome {
	return RunOutcome{Bead: s.id, Action: ActRetry, Detail: detail + "; " + why}
}

// hold is a merge hold on a PR's bead: a wait that holds the PR's merge and not
// the refinery's take of its head, a conversation or an ask on the PR.
type hold struct {
	id, kind string
}

// handoverOf reads what holds the bead s read, through l: the merge holds, the
// other waits, and, when nothing else holds the bead, the asks a review run can
// take. l is the run's pass when its plan decides the record, and the act's
// ledger when the act hands the bead over, so the read sees what the act
// carried out before it, such as a withdrawal it closed. What holds the bead is
// the store's answer through waits, as the evaluator reads it (ownWaits), and
// each wait's row says what the wait is. A wait whose row is closed holds
// nothing, as bd reads a closed blocker. A conversation has the shape
// conversation.sh gives the scripts, and an ask is review.IsAsk's on the bead's
// branch with the status open, as refinery-lib.sh's refinery_ask reads one: the
// two waits the refinery's search, gctk refinery next, takes a bead past. Any
// other wait, an ancestor's among them, holds the bead from the refinery.
func (u *run) handoverOf(l *ledger.Ledger, s state) (handover, error) {
	var h handover
	snap, err := waits.Read(l, s.id)
	if err != nil {
		return h, err
	}
	held, err := snap.Holds(s.id)
	if err != nil {
		return h, err
	}
	if held.Status == waits.Clear || len(held.Waits) == 0 {
		return h, nil
	}
	var ids []string
	for _, w := range held.Waits {
		if w.Ancestor != "" || w.Type != ledger.EdgeBlocks {
			h.others = append(h.others, w.ID)
			continue
		}
		ids = append(ids, w.ID)
	}
	var rows []*ledger.Record
	if len(ids) > 0 {
		if rows, err = l.Find(ledger.ByID(ids...).WithClosed()); err != nil {
			return handover{}, err
		}
	}
	for _, id := range ids {
		i := slices.IndexFunc(rows, func(r *ledger.Record) bool { return r.ID == id })
		switch {
		case i < 0:
			h.others = append(h.others, id)
		case rows[i].Status() == "closed":
		case isConversation(rows[i]):
			h.holds = append(h.holds, hold{id: id, kind: "conversation"})
		case rows[i].Status() == "open" && review.IsAsk(rows[i], s.branch):
			h.holds = append(h.holds, hold{id: id, kind: "ask"})
		default:
			h.others = append(h.others, id)
		}
	}
	slices.SortFunc(h.holds, func(a, b hold) int { return strings.Compare(a.id, b.id) })
	h.holds = slices.CompactFunc(h.holds, func(a, b hold) bool { return a.id == b.id })
	h.others = slices.Compact(slices.Sorted(slices.Values(h.others)))
	if !h.takeable() {
		return h, nil
	}
	asks, err := review.AsksIn(l, s.row, s.blockers)
	if err != nil {
		return handover{}, err
	}
	for _, a := range asks {
		if a.Takeable() {
			h.asks = append(h.asks, a.ID)
		}
	}
	return h, nil
}

// isConversation reports whether r is an open conversation: a task whose
// assignee is one a conversation carries, with the one tracks edge that names
// its subject (conversation.IsCandidate and conversation.Shape).
func isConversation(r *ledger.Record) bool {
	if r.Status() == "closed" || !conversation.IsCandidate(strings.ToLower(r.IssueType()), r.Assignee(), r.ID) {
		return false
	}
	edges, err := r.Edges()
	if err != nil {
		return false
	}
	own := make([]conversation.Edge, 0, len(edges))
	for _, e := range edges {
		own = append(own, conversation.Edge{Type: e.Type, DependsOnID: e.ID})
	}
	_, _, ok := conversation.Shape(own)
	return ok
}

// wakeRefinery wakes the refinery and nudges it to take the bead s read, telling
// it said, naming the merge holds that hold the PR's merge when there are any,
// stopped once ctx ends.
func (u *run) wakeRefinery(ctx context.Context, s state, said news, holds []hold) error {
	if u.Wake == nil {
		return errors.New("nothing wakes a session here")
	}
	while := ""
	if len(holds) > 0 {
		while = fmt.Sprintf(" while %s %s its merge", holdNames(holds), holdVerb(holds))
	}
	return u.Wake.Wake(ctx, u.Refinery, fmt.Sprintf("%s on %s (%s)%s: %s. Run 'gc prime' to check merge "+
		"queue and begin processing.", said.what, s.id, firstOf(s.rec.URL, s.rec.ExistingPR, "its PR"), while, said.owed))
}

// whatHolds says what holds a bead the refinery can take: only its merge holds,
// or nothing.
func whatHolds(holds []hold) string {
	if len(holds) == 0 {
		return "nothing holds the bead"
	}
	return fmt.Sprintf("only %s %s the bead", holdNames(holds), holdVerb(holds))
}

// holdNames names the merge holds, each by its kind and id.
func holdNames(holds []hold) string {
	var names []string
	for _, h := range holds {
		names = append(names, h.kind+" "+h.id)
	}
	switch len(names) {
	case 1:
		return names[0]
	case 2:
		return names[0] + " and " + names[1]
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// holdVerb is "hold" for more than one merge hold, else "holds".
func holdVerb(holds []hold) string {
	if len(holds) > 1 {
		return "hold"
	}
	return "holds"
}

// onRuns is the account of a changed head that a review run attached to the
// bead s read still holds from the refinery.
func onRuns(s state) string {
	noun, which := "review run ", "that run ends"
	if len(s.runs) > 1 {
		noun, which = "review runs ", "those runs end"
	}
	return "its changed head waits on " + noun + strings.Join(s.runs, ", ") +
		", attached to the bead, and the landing order hands the head to the refinery once " + which
}
