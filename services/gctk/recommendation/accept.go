package recommendation

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm"
	"github.com/zookanalytics/gc-toolkit/services/gctk/conversation"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// Accept answers a question with the operator's yes to the recommendation its
// bead records, and makes the act the recommendation names. A sitting's
// sign-off runs it when the operator's ruling takes the recommendation
// (converse-signoff.sh --accept), and the board's Accept runs it when the
// operator clicks, so every yes to a recommendation goes through this one
// writer and its lock. It answers that one question and nothing else: separate
// situations on one bead are separate questions.
//
// Every Accept on a bead runs under the bead's acceptance lock, from before its
// live read to its last write, and takes every act in one order:
//
//  1. The live read (Recommendations.Offer): Accept starts an acceptance only
//     while the recommendation names an open question that holds the bead and
//     no other open bead, and while the act's definition takes it now
//     (definition.takes), and then passes the checks at the yes that read past
//     the store (definition.atYes). When the caller names the question, as the
//     board's Accept names the question its row showed, Accept takes the
//     recommendation only while it answers that question (Offer.For), since a
//     yes to one question is no yes to another.
//  2. The acceptance, recorded on the question (gc.acceptance: its token and
//     the act as accepted).
//  3. The answer, `ruled: accepted: <sentence> accept:<token>`, then the read
//     of which answer the question took. bd's resolve exits 0 on a gate
//     already closed and leaves its answer, so that read settles which answer
//     reached the question first, and the first stands: a sitting's ruling, a
//     filer's withdrawal or a person's resolve, beside which Accept makes no
//     act and reopens nothing.
//  4. The act's call, and then its finish, as its definition makes them
//     (definition.make): an answer has no call, and Accept clears the
//     recommendation it took, while a start or a close reads again that
//     nothing but the question holds the bead and makes its call, a sling of
//     its formula titled `<formula> accept:<token>` or the disposition writer's
//     close held to the status and assignee the live read found, then lifts
//     the bead's hold:mayor, since an Accept is a placement, and clears the
//     recommendation last. A recommendation recorded meanwhile for another
//     question is that question's, and stays. An act whose call does not land
//     reopens the question from Accept's own answer.
//
// A run that stopped after its answer leaves the acceptance unfinished, and the
// next run finishes it under the same token, reading the act from the
// acceptance the question records, never from the recommendation or its caller
// (definition.finish).

// AcceptRequest is one acceptance: the bead, the question the caller named,
// empty when it named the bead, why, the conversation whose sitting's sign-off
// runs it, which it does not warn of and whose yes a close's digest does not
// hold, and each var the caller settled for a start, as <key>=<value>.
type AcceptRequest struct {
	Bead, Question, Reason, Conversation string
	Vars                                 []string
}

// Accepted is what an acceptance did: the recommendation it took, the act as
// accepted, what a yes to it does as the live read found the bead, its token,
// whether it finished one an earlier run left, and, when that run had already
// poured, the root it found instead of slinging.
type Accepted struct {
	Recommendation Recommendation
	Act            Act
	AfterYes       string
	Token          string
	Finished       bool
	Root           string
}

// taking is one acceptance on its way: the bead, the recommendation Accept
// took, the act as accepted, its token, why, the vars its caller gave, the
// bead's status and assignee as the read Accept acts on found them, and what
// the acceptance has done so far.
type taking struct {
	bead             string
	rec              Recommendation
	act              Act
	token            string
	reason           string
	given            []string
	status, assignee string
	out              *Accepted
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
		return out, stop(3, "cannot take %s's acceptance lock (%v). Accept refuses without it, because two Accepts on one bead could each make its act. Nothing started", bead, err)
	case err != nil:
		return out, stop(3, "cannot take %s's acceptance lock (%v). Nothing started", bead, err)
	case release == nil:
		return out, stop(4, "another Accept on %s holds its acceptance lock (%s), so this one refuses and writes nothing. Run it again once that one has finished", bead, holder)
	}
	defer release()

	// The live read, under the lock: a board row can be stale and a command
	// can be copied.
	row, o, err := r.live(bead, req.Question, req.Conversation, nil)
	if err != nil {
		return out, stop(4, "could not verify %s: %v. Nothing started", bead, err)
	}
	if o.Recommendation == nil {
		return out, stop(2, "%s carries no recommendation, so it is a question to discuss. Discuss it: gc-helm engage %s. Nothing started", bead, bead)
	}
	rec := *o.Recommendation
	out.Recommendation, out.AfterYes = rec, o.AfterYes
	if why := otherQuestion(&rec, req.Question); why != "" {
		return out, stop(4, "%s, so Accept does not take %s's recommendation, since a yes to one question is no yes to another. Nothing started", why, bead)
	}
	def, err := rec.Act.def()
	if err != nil {
		return out, err
	}
	act, err := def.accepted(bead, rec.Act, req.Vars)
	if err != nil {
		return out, err
	}
	t := &taking{bead: bead, rec: rec, act: act, reason: req.Reason, given: req.Vars, status: row.Status(), assignee: row.Assignee(), out: &out}
	switch o.Question {
	case QuestionOpen:
		if !o.Takes {
			return out, stop(4, "%s, so Accept does not take %s's recommendation now. Discuss it: gc-helm engage %s. Nothing started", o.Refused, bead, bead)
		}
		r.warnLive(bead, req.Conversation, []string{rec.Question})
		if err := r.answer(t); err != nil {
			return out, err
		}
		out.Act = t.act
		return out, def.make(r, t)
	case QuestionAccepted:
		t.token, out.Token, out.Finished = o.Token, o.Token, true
		r.say("%s carries an acceptance an earlier Accept left unfinished (%s); finishing it", bead, t.token)
		in, err := r.recorded(rec, t.token, bead)
		if err != nil {
			return out, err
		}
		fin, err := in.Act.def()
		if err != nil {
			return out, err
		}
		t.act, out.Act = in.Act, in.Act
		return out, fin.finish(r, t)
	}
	return out, stop(4, "%s, so Accept does not take %s's recommendation. Discuss it: gc-helm engage %s. Nothing started", o.Refused, bead, bead)
}

// Offer is what Accept would do now with the bead's recommendation, read live
// as Accept reads it, and writes nothing: the snapshot's offer to a call that
// names question, or the bead when question is empty, with each question
// answering names counted as answered, which then passes the checks at the yes
// that read past the store (definition.atYes) when the act's definition takes
// it. conversation names the conversation whose sitting's sign-off asks, and
// the yes is the sitting's when it is an open conversation that tracks the
// bead or replies to the recommendation's question. `gctk bead accept
// --dry-run` prints it.
func (r *Recommendations) Offer(bead, question, conversation string, answering ...string) (Offer, error) {
	_, o, err := r.live(bead, question, conversation, answering)
	return o, err
}

// live is the bead's row and its offer, read live, as Offer answers it.
func (r *Recommendations) live(bead, question, conversation string, answering []string) (*ledger.Record, Offer, error) {
	s, err := Read(r.Ledger, bead)
	if err != nil {
		return nil, Offer{}, fmt.Errorf("the store did not answer (%v)", err)
	}
	row := s.rows[bead]
	by := asked{answering: answering}
	if row != nil && s.unread[bead] == nil {
		if rec, _ := Of(row); rec != nil {
			if by.sitting, err = r.sittingOn(conversation, bead, rec.Question); err != nil {
				return row, Offer{}, err
			}
		}
	}
	o, err := s.offer(bead, by)
	if err != nil {
		return row, o, err
	}
	o = o.For(question)
	if o.Takes && o.Question == QuestionOpen {
		def, err := o.Recommendation.Act.def()
		if err != nil {
			return row, o, err
		}
		if err := def.atYes(r, row, *o.Recommendation); err != nil {
			o.Takes, o.Refused = false, err.Error()
		}
	}
	return row, o, nil
}

// sittingOn reports whether conversation is an open conversation that tracks
// the bead or replies to its question, whose sitting's yes the operator gave
// having read the bead. An empty conversation is none.
func (r *Recommendations) sittingOn(conv, bead, question string) (bool, error) {
	conv = strings.TrimSpace(conv)
	if conv == "" {
		return false, nil
	}
	c, err := r.readBead(conv)
	switch {
	case err != nil:
		return false, fmt.Errorf("the conversation %s could not be read (%v)", conv, err)
	case c == nil || c.Status() == "closed" || !conversation.IsCandidate(c.IssueType(), c.Assignee(), c.ID):
		return false, nil
	}
	edges, err := c.Edges()
	if err != nil {
		return false, fmt.Errorf("the conversation %s's edges did not decode (%v)", conv, err)
	}
	subject, replies, ok := conversation.Shape(convEdges(edges))
	return ok && (subject == bead || slices.Contains(replies, question)), nil
}

// guardsOf reads live what guards an act of rec that carries the bead on: its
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

// recorded is the acceptance the question records under token, which a
// finishing run reads its act from. A record that does not decode, or names
// another token, is no record of this acceptance.
func (r *Recommendations) recorded(rec Recommendation, token, bead string) (acceptance, error) {
	gate, err := r.readBead(rec.Question)
	if err != nil || gate == nil {
		return acceptance{}, stop(4, "could not read the question %s on %s again (%v), so the act acceptance %s was made with cannot be told, and nothing is made or written. Run it again once the store answers: gctk bead accept %s", rec.Question, bead, err, token, rec.Question)
	}
	in, ok, err := acceptanceKey.Get(gate)
	if err != nil || !ok || in.Token != token {
		return acceptance{}, stop(4, "the question %s on %s records no input for acceptance %s, so the act it was accepted with cannot be told, and nothing is made or written. Reopen the question and Accept again: gc bd reopen %s && gctk bead accept %s", rec.Question, bead, token, rec.Question, rec.Question)
	}
	return in, nil
}

// answer records an acceptance on an open question and answers it: the
// acceptance on the question first, then the answer that names its token, then
// the read of which answer the question took. A question that took another's
// answer, or did not close, stops the acceptance.
func (r *Recommendations) answer(t *taking) error {
	token, err := newToken()
	if err != nil {
		return stop(4, "could not make an acceptance token (%v). Nothing started", err)
	}
	t.token, t.out.Token = token, token
	gate, bead := t.rec.Question, t.bead
	said := acceptAnswer(t.rec.Sentence, token)
	w := r.Ledger.Write(gate)
	acceptanceKey.Set(w, acceptance{Token: token, Act: t.act})
	if err := r.Ledger.Commit(w); err != nil {
		return stop(4, "could not record acceptance %s on %s's question %s (%v), so nothing is answered or started. Run it again once the store answers: gctk bead accept %s", token, bead, gate, err, gate)
	}
	if err := r.Ledger.ResolveGate(gate, said); err != nil {
		r.say("the answer on %s did not land (%v); the read that follows says where the question stands", gate, err)
	}
	// bd answers a gate already closed with the same line and exit 0, so only a
	// read of the question tells this answer from one that reached it first.
	row, err := r.readBead(gate)
	switch {
	case err != nil:
		return stop(4, "answered %s's question %s, but which answer it took could not be read (%v), so nothing is started yet. The next Accept finishes this acceptance (%s) once the store answers: gctk bead accept %s", bead, gate, err, token, gate)
	case row == nil || row.Status() != "closed":
		return stop(4, "the question %s on %s did not close on its answer, so Accept starts nothing. Run it again, or resolve it by hand", gate, bead)
	case row.CloseReason() != said:
		return stop(4, "another answer reached %s's question %s first: %q. The first answer stands, so Accept starts nothing", bead, gate, row.CloseReason())
	}
	return nil
}

// landed lifts the bead's hold:mayor once the act it carries the bead on with
// is made, since an Accept is a placement, and then clears the recommendation
// with note. did says what was made, for a message. The lift comes first, so a
// run that stops between the two leaves an acceptance the next Accept
// finishes, lift included.
func (r *Recommendations) landed(t *taking, note, did string) error {
	if err := r.liftHold(t.bead); err != nil {
		return stop(4, "%s (acceptance %s), but the write that lifts its hold:mayor did not land (%v), so the bead still waits in the placement queue. The next Accept finishes the lift and the clear without a second start: gctk bead accept %s", did, t.token, err, t.rec.Question)
	}
	if err := r.spend(t.bead, t.rec, note); err != nil {
		return stop(4, "%s (acceptance %s), but the clear of its recommendation did not land (%v). The next Accept finishes the clear without a second start: gctk bead accept %s", did, t.token, err, t.rec.Question)
	}
	return nil
}

// clearAfter clears a recommendation whose yes only answers the question once
// Accept's answer stands: the work its question held goes on by the wait it
// already has.
func (r *Recommendations) clearAfter(t *taking) error {
	did := fmt.Sprintf("Accept answered %s with the operator's yes (acceptance %s)%s: %s", t.rec.Question, t.token, reasonOf(t.reason), t.rec.Sentence)
	if err := r.spend(t.bead, t.rec, did); err != nil {
		return stop(4, "answered %s's question %s with the operator's yes (acceptance %s), but the clear of its recommendation did not land (%v). The next Accept finishes the clear: gctk bead accept %s", t.bead, t.rec.Question, t.token, err, t.rec.Question)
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
	if now != nil && now.Question != rec.Question {
		w.Note(did + "; the recommendation recorded since, for the question " + now.Question + ", stays.")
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
