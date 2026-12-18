package recommendation

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// Accept answers a question with the operator's yes to the recommendation its
// bead records, and starts the recommendation's formula on the bead. A
// sitting's sign-off runs it when the operator's ruling takes the
// recommendation (converse-signoff.sh --accept), and the board's Accept runs it
// when the operator clicks, so every start of a recommendation goes through
// this one writer and its lock. It answers that one question and nothing else:
// separate situations on one bead are separate questions.
//
// Every Accept on a bead runs under the bead's acceptance lock, from before its
// live read to its last write. The live read is Read's: Accept starts an
// acceptance only while the recommendation names an open question that holds
// the bead and no other open bead, and, with a formula, only while nothing but
// that question holds the bead and no route or arm is on it. When the caller
// names the question, as the board's Accept names the question its row showed,
// Accept takes the recommendation only while it answers that question
// (Offer.For), since a yes to one question is no yes to another. It records the
// acceptance's input on the question (gc.acceptance: its token, the formula and
// each var), answers it `ruled: accepted: <sentence> accept:<token>`, then reads
// which answer the question took. bd's resolve exits 0 on a gate already closed
// and leaves its answer, so that read settles which answer reached the question
// first, and the first stands: a sitting's ruling, a filer's withdrawal or a
// person's resolve, beside which Accept starts nothing and reopens nothing.
//
// With no formula the answer is the whole act: the work the question held goes
// on by the wait it already has, and Accept clears the recommendation it took.
// With a formula it reads again that nothing but the question it answered holds
// the bead, slings the formula titled `<formula> accept:<token>` with the
// acceptance's vars, lifts the bead's hold:mayor, since an Accept is a
// placement, and clears the recommendation it took last. A recommendation
// recorded meanwhile for another question is that question's, and stays.
// Something else holding the bead by then, or a sling that landed no pour under
// the token, reopens the question from Accept's own answer.
//
// A run that stopped after its answer leaves the acceptance unfinished, and the
// next run finishes it under the same token: when a root under the token
// landed, it lifts the hold and clears the record with no second sling and none
// of the checks that guard a start, and otherwise the start's checks apply and
// it slings the vars the question records, whoever runs it.

// AcceptRequest is one acceptance: the bead, the question the caller named,
// empty when it named the bead, why, the conversation whose sitting's sign-off
// runs it, which it does not warn of, and each var the caller settled for the
// formula, as <key>=<value>.
type AcceptRequest struct {
	Bead, Question, Reason, Conversation string
	Vars                                 []string
}

// Accepted is what an acceptance did: the recommendation it took, its token,
// whether it finished one an earlier run left, and, when that run had already
// poured, the root it found instead of slinging.
type Accepted struct {
	Recommendation Recommendation
	Token          string
	Finished       bool
	Root           string
}

// Accept takes the bead's recommendation, as the account above says.
func (r *Recommendations) Accept(req AcceptRequest) (Accepted, error) {
	var out Accepted
	bead := strings.TrimSpace(req.Bead)
	if bead == "" {
		return out, stop(2, "accept needs <bead>")
	}
	if err := CheckVars(req.Vars); err != nil {
		return out, err
	}
	release, holder, err := r.acceptLock(bead)
	switch {
	case errors.Is(err, errLockDir):
		return out, stop(3, "cannot take %s's acceptance lock (%v). Accept refuses without it, because two Accepts on one bead could each start its work. Nothing started", bead, err)
	case err != nil:
		return out, stop(3, "cannot take %s's acceptance lock (%v). Nothing started", bead, err)
	case release == nil:
		return out, stop(4, "another Accept on %s holds its acceptance lock (%s), so this one refuses and writes nothing. Run it again once that one has finished", bead, holder)
	}
	defer release()

	// The live read, under the lock: a board row can be stale and a command
	// can be copied.
	o, err := r.offer(bead)
	if err != nil {
		return out, stop(4, "could not verify %s: %v. Nothing started", bead, err)
	}
	if o.Recommendation == nil {
		return out, stop(2, "%s carries no recommendation, so it is a question to discuss. Discuss it: gc-helm engage %s. Nothing started", bead, bead)
	}
	rec := *o.Recommendation
	out.Recommendation = rec
	if why := otherQuestion(&rec, req.Question); why != "" {
		return out, stop(4, "%s, so Accept does not take %s's recommendation, since a yes to one question is no yes to another. Nothing started", why, bead)
	}
	if rec.Formula == "" && len(req.Vars) > 0 {
		return out, stop(2, "%s's recommendation names no formula, so a --var has nothing to reach. Nothing started", bead)
	}
	vars := merged(rec.Vars, req.Vars)
	switch o.Question {
	case QuestionOpen:
		if !o.Takes {
			return out, stop(4, "%s, so Accept does not take %s's recommendation now. Discuss it: gc-helm engage %s. Nothing started", o.Refused, bead, bead)
		}
		r.warnLive(bead, req.Conversation, []string{rec.Gate})
		if err := r.answer(bead, rec, vars, &out); err != nil {
			return out, err
		}
		if rec.Formula == "" {
			return out, r.clearAfter(bead, rec, out.Token, req.Reason)
		}
	case QuestionAccepted:
		out.Token, out.Finished = o.Token, true
		r.say("%s carries an acceptance an earlier Accept left unfinished (%s); finishing it", bead, out.Token)
		if rec.Formula == "" {
			return out, r.clearAfter(bead, rec, out.Token, req.Reason)
		}
		root, err := r.tokenRoot(out.Token)
		switch {
		case err != nil:
			return out, stop(4, "could not search for a root of acceptance %s on %s (%v), which proves nothing, so nothing is started or written. Run it again once the store answers: gctk bead accept %s", out.Token, bead, err, rec.Gate)
		case root != "":
			out.Root = root
			if len(req.Vars) > 0 {
				r.say("root %s keeps the vars it was poured with, so the --var given here does not reach it", root)
			}
			return out, r.finish(bead, rec, out.Token, req.Reason)
		}
		// No pour under the token landed, so this run starts the formula, with
		// the input the acceptance was made with, read off the question, never
		// this run's own: a finishing run given no var would otherwise undo a
		// var the operator's ruling settled.
		in, err := r.recorded(rec, out.Token, req.Vars, bead)
		if err != nil {
			return out, err
		}
		vars = in.Vars
		if len(vars) > 0 {
			r.say("acceptance %s slings the vars it was accepted with: %s", out.Token, varsSaid(vars))
		}
	default:
		return out, stop(4, "%s, so Accept does not take %s's recommendation. Discuss it: gc-helm engage %s. Nothing started", o.Refused, bead, bead)
	}

	// Nothing but the question may hold the bead now, and no route or arm may
	// be on it. Something that came to hold it since the live read shows here,
	// and the question goes back on the board rather than the work starting
	// ahead of it.
	again, err := r.guardsOf(bead, rec)
	switch {
	case err != nil:
		return out, stop(4, "could not read what holds %s again after its acceptance %s (%v), so nothing is started yet. The next Accept finishes it once the store answers: gctk bead accept %s", bead, out.Token, err, rec.Gate)
	case again.Dispatch != "" || len(again.Holding) > 0:
		why := fmt.Sprintf("%s still waits on %s", bead, strings.Join(again.Holding, " "))
		if again.Dispatch != "" {
			why = fmt.Sprintf("%s is %s now", bead, again.Dispatch)
		}
		back := r.reopen("Accept stood down: "+why, rec.Gate)
		return out, stop(4, "%s, so %s does not start ahead of it.%s Discuss it: gc-helm engage %s", why, rec.Formula, back, bead)
	}

	// Start the recommendation's formula at the bead, titled with the token, so
	// the root it pours names the acceptance that sent it. A graph.v2 formula
	// reads the bead as its input convoy's one tracked member, so the sling
	// carries no var of its own, only each var the acceptance was made with.
	res := r.Runtime.Sling(gascity.Sling{Rig: r.Rig, Bead: bead, Formula: rec.Formula, Title: rec.Formula + " accept:" + out.Token, Vars: vars})
	if res.Code != 0 {
		// A sling can fail after its pour committed, and that pour runs, so the
		// token's root decides whether the start landed.
		root, err := r.tokenRoot(out.Token)
		switch {
		case err != nil:
			return out, stop(4, "gc sling of %s exited %d for %s, and whether it poured could not be read (%v), so nothing more is written. The next Accept finishes acceptance %s once the store answers: gctk bead accept %s", rec.Formula, res.Code, bead, err, out.Token, rec.Gate)
		case root != "":
			r.say("gc sling of %s exited %d for %s, but root %s carries acceptance %s, so the start landed", rec.Formula, res.Code, bead, root, out.Token)
		default:
			back := r.reopen("Accept's sling of "+rec.Formula+" landed no pour, so the question stands", rec.Gate)
			why := fmt.Sprintf("gc sling of %s failed (%s) and landed no pour under acceptance %s", rec.Formula, res.Failure(), out.Token)
			if res.Code == 3 {
				why = rec.Formula + " already runs at " + bead + " from another start, which Gas City's launch lock refused to start twice"
			}
			return out, stop(1, "%s. Nothing is started.%s Try it again, or Discuss it: gc-helm engage %s", why, back, bead)
		}
	}
	return out, r.finish(bead, rec, out.Token, req.Reason)
}

// offer is the bead's offer, read live.
func (r *Recommendations) offer(bead string) (Offer, error) {
	s, err := Read(r.Ledger, bead)
	if err != nil {
		return Offer{}, fmt.Errorf("the store did not answer (%v)", err)
	}
	return s.Offer(bead)
}

// guardsOf reads live what guards the start of rec's formula on the bead: its
// route or arm, and what holds it besides rec's question. rec is the
// recommendation this Accept took, whatever the bead records by then, so a
// question filed since holds the bead even when its asker recorded a
// recommendation for it.
func (r *Recommendations) guardsOf(bead string, rec Recommendation) (Offer, error) {
	o := Offer{Bead: bead, Holding: []string{}}
	s, err := Read(r.Ledger, bead)
	if err != nil {
		return o, fmt.Errorf("the store did not answer (%v)", err)
	}
	row := s.rows[bead]
	switch {
	case row == nil:
		return o, fmt.Errorf("bead not found: %s, which its store does not hold", bead)
	case s.failed[bead] != nil:
		return o, s.failed[bead]
	}
	return o, s.guards(&o, row, &rec, nil)
}

// recorded is the input the question records for the acceptance under token,
// which a finishing run slings. A record that names another token or formula
// is no record of this acceptance, and vars given now that differ from it are
// refused, since an acceptance starts the input it was accepted with.
func (r *Recommendations) recorded(rec Recommendation, token string, given []string, bead string) (acceptance, error) {
	gate, err := r.readBead(rec.Gate)
	if err != nil || gate == nil {
		return acceptance{}, stop(4, "could not read the question %s on %s again (%v), so the vars acceptance %s was made with cannot be told, and nothing is started or written. Run it again once the store answers: gctk bead accept %s", rec.Gate, bead, err, token, rec.Gate)
	}
	in, ok, _ := acceptanceKey.Get(gate)
	if !ok || in.Token != token || in.Formula != rec.Formula {
		return in, stop(4, "the question %s on %s records no input for acceptance %s, so the vars it was accepted with cannot be told, and nothing is started or written. Reopen the question and Accept again: gc bd reopen %s && gctk bead accept %s", rec.Gate, bead, token, rec.Gate, rec.Gate)
	}
	if len(given) > 0 && !slices.Equal(merged(in.Vars, given), in.Vars) {
		return in, stop(4, "acceptance %s on %s was accepted with %s, and this run was given %s. An acceptance starts the input it was accepted with, so nothing is started or written. Finish it as accepted, with those vars or none: gctk bead accept %s. To start other vars, reopen the question first: gc bd reopen %s", token, bead, varsSaid(in.Vars), varsSaid(given), rec.Gate, rec.Gate)
	}
	return in, nil
}

// answer records an acceptance on an open question and answers it: its input
// on the question first, then the answer that names its token, then the read
// of which answer the question took. A question that took another's answer, or
// did not close, stops the acceptance, and one that took this run's answer
// opens again.
func (r *Recommendations) answer(bead string, rec Recommendation, vars []string, out *Accepted) error {
	token, err := newToken()
	if err != nil {
		return stop(4, "could not make an acceptance token (%v). Nothing started", err)
	}
	out.Token = token
	said := acceptAnswer(rec.Sentence, token)
	w := r.Ledger.Write(rec.Gate)
	acceptanceKey.Set(w, acceptance{Token: token, Formula: rec.Formula, Vars: append([]string{}, vars...)})
	if err := r.Ledger.Commit(w); err != nil {
		return stop(4, "could not record acceptance %s's input (%s) on %s's question %s (%v), so nothing is answered or started. Run it again once the store answers: gctk bead accept %s", token, varsSaid(vars), bead, rec.Gate, err, rec.Gate)
	}
	if err := r.Ledger.ResolveGate(rec.Gate, said); err != nil {
		r.say("the answer on %s did not land (%v); the read that follows says where the question stands", rec.Gate, err)
	}
	// bd answers a gate already closed with the same line and exit 0, so only a
	// read of the question tells this answer from one that reached it first.
	row, err := r.readBead(rec.Gate)
	switch {
	case err != nil:
		return stop(4, "answered %s's question %s, but which answer it took could not be read (%v), so nothing is started yet. The next Accept finishes this acceptance (%s) once the store answers: gctk bead accept %s", bead, rec.Gate, err, token, rec.Gate)
	case row == nil || row.Status() != "closed":
		return stop(4, "the question %s on %s did not close on its answer, so Accept starts nothing. Run it again, or resolve it by hand", rec.Gate, bead)
	case row.CloseReason() != said:
		return stop(4, "another answer reached %s's question %s first: %q. The first answer stands, so Accept starts nothing", bead, rec.Gate, row.CloseReason())
	}
	return nil
}

// finish lifts the bead's hold:mayor once its formula has started, since an
// Accept is a placement, and then clears the recommendation. The lift comes
// first, so a run that stops between the two leaves an acceptance the next
// Accept finishes, lift included.
func (r *Recommendations) finish(bead string, rec Recommendation, token, reason string) error {
	if err := r.liftHold(bead); err != nil {
		return stop(4, "started %s at %s (acceptance %s), but the write that lifts its hold:mayor did not land (%v), so the bead still waits in the placement queue. The next Accept finishes the lift and the clear without a second start: gctk bead accept %s", rec.Formula, bead, token, err, rec.Gate)
	}
	did := fmt.Sprintf("Accept started %s (acceptance %s)%s", rec.Formula, token, reasonOf(reason))
	if err := r.spend(bead, rec, did); err != nil {
		return stop(4, "started %s at %s (acceptance %s), but the clear of its recommendation did not land (%v). The next Accept finishes the clear without a second start: gctk bead accept %s", rec.Formula, bead, token, err, rec.Gate)
	}
	return nil
}

// clearAfter clears a recommendation with no formula once Accept's answer
// stands: the work its question held goes on by the wait it already has.
func (r *Recommendations) clearAfter(bead string, rec Recommendation, token, reason string) error {
	did := fmt.Sprintf("Accept answered %s with the operator's yes (acceptance %s)%s: %s", rec.Gate, token, reasonOf(reason), rec.Sentence)
	if err := r.spend(bead, rec, did); err != nil {
		return stop(4, "answered %s's question %s with the operator's yes (acceptance %s), but the clear of its recommendation did not land (%v). The next Accept finishes the clear: gctk bead accept %s", bead, rec.Gate, token, err, rec.Gate)
	}
	return nil
}

// spend clears rec, the recommendation this Accept took, in one write with a
// note that says what the acceptance did. A recommendation the bead records by
// then for another question is that question's, which this Accept did not
// answer, so it stays, and the note says so. Every writer of a recommendation
// holds the acceptance lock this Accept holds (RecordLocked, and a first
// reaction's exit), so none lands between this read and the write.
func (r *Recommendations) spend(bead string, rec Recommendation, did string) error {
	row, err := r.readBead(bead)
	if err != nil {
		return err
	}
	if row == nil {
		return fmt.Errorf("%s does not resolve", bead)
	}
	now, err := Of(row)
	if err != nil {
		return err
	}
	w := r.Ledger.Write(bead)
	if now != nil && now.Gate != rec.Gate {
		w.Note(did + "; the recommendation recorded since, for the question " + now.Gate + ", stays.")
		return r.Ledger.Commit(w)
	}
	recommendationKey.Clear(w)
	w.Note(did + "; the recommendation is cleared.")
	return r.Ledger.Commit(w)
}

// merged is vars with each of over in its place: a var over names replaces the
// one of vars with the same key, and any other is added, in order.
func merged(vars, over []string) []string {
	out := slices.Clone(vars)
	for _, v := range over {
		key, _, _ := strings.Cut(v, "=")
		if i := slices.IndexFunc(out, func(x string) bool { k, _, _ := strings.Cut(x, "="); return k == key }); i >= 0 {
			out[i] = v
			continue
		}
		out = append(out, v)
	}
	return out
}

// tokenRoot searches for the root a sling under the token poured, and names
// the one whose pour landed, or none: a listing of the beads whose title holds
// accept:<token>, closed ones and gate-typed ones among them, since only a
// sling under that acceptance titles a root with its token. A root, open or
// closed, is the start unless Gas City stamped it as a pour that failed, which
// is no start, as deferred dispatch's start reads one (arm.FailedPour).
func (r *Recommendations) tokenRoot(token string) (string, error) {
	rows, err := r.Ledger.Find(ledger.Titled("accept:" + token).WithClosed())
	if err != nil {
		return "", err
	}
	slices.SortFunc(rows, func(a, b *ledger.Record) int { return strings.Compare(a.ID, b.ID) })
	for _, row := range rows {
		if !strings.Contains(row.Title(), "accept:"+token) {
			continue
		}
		if up, _, _ := rootBeadKey.Get(row); up != "" {
			continue
		}
		if !arm.FailedPour(row) {
			return row.ID, nil
		}
	}
	return "", nil
}

// reopen puts the question back on the board, open and owed, from Accept's own
// answer, and says so, or says that its reopen did not land.
func (r *Recommendations) reopen(why, gate string) string {
	if err := r.Ledger.Reopen(gate, why); err != nil {
		return " The reopen of " + gate + " did not land, so it reads answered while nothing is started. Reopen it by hand: gc bd reopen " + gate + "."
	}
	return " The question " + gate + " is open again, back on the board."
}

// liftHold removes every spelling of hold:mayor the bead carries now, as
// LiftHold does.
func (r *Recommendations) liftHold(bead string) error {
	_, err := LiftHold(r.Ledger, bead)
	return err
}

// LiftHold removes every spelling of hold:mayor the bead carries now, in one
// write, and names the spellings it removed. A bead that carries none is not
// written.
func LiftHold(l *ledger.Ledger, bead string) ([]string, error) {
	rows, err := l.Find(ledger.ByID(bead).WithClosed())
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(rows, func(row *ledger.Record) bool { return row.ID == bead })
	if i < 0 {
		return nil, fmt.Errorf("%s does not resolve", bead)
	}
	spellings := gascity.Spellings(rows[i].Labels(), "hold:mayor")
	if len(spellings) == 0 {
		return nil, nil
	}
	w := l.Write(bead)
	for _, s := range spellings {
		w.RemoveLabel(s)
	}
	if err := l.Commit(w); err != nil {
		return nil, err
	}
	return spellings, nil
}
