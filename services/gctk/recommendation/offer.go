package recommendation

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm/record"
	"github.com/zookanalytics/gc-toolkit/services/gctk/conversation"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	prrecord "github.com/zookanalytics/gc-toolkit/services/gctk/pr/record"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing/person"
	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
)

// Where a recommendation's question stands.
const (
	// QuestionOpen is a question still open.
	QuestionOpen = "open"
	// QuestionAccepted is a question Accept's own answer closed, an acceptance
	// that is finished once its act is made and its record is cleared.
	QuestionAccepted = "accepted"
	// QuestionAnswered is a question another answer closed, which leaves the
	// recommendation inert.
	QuestionAnswered = "answered"
	// QuestionGone is a question that no longer asks the bead: one the store
	// does not hold, no human gate, or one that does not block the bead.
	QuestionGone = "gone"
)

// Offer is what Accept does with a bead's recommendation as things stand.
type Offer struct {
	Bead string `json:"bead"`
	// Recommendation is the bead's recommendation, nil when it carries none.
	Recommendation *Recommendation `json:"recommendation"`
	// Question is where the recommendation's question stands, and Token the
	// acceptance whose answer closed it, when Accept's own did.
	Question string `json:"question,omitempty"`
	Token    string `json:"token,omitempty"`
	// Holding names each bead that holds the bead besides its question, which
	// keeps an act that carries the bead on from being made.
	Holding []string `json:"holding"`
	// Dispatch names the route or the arm on the bead, which an act that
	// carries the bead on is refused beside.
	Dispatch string `json:"dispatch,omitempty"`
	// AfterYes says what a yes does, as the act's definition words it: for an
	// answer, what the bead's own wait lets go on, and for a start, the formula
	// it starts on the bead.
	AfterYes string `json:"after_yes,omitempty"`
	// CarriesOn reports whether the yes carries the bead on: Accept makes the
	// bead's next step itself, as a start does, so the bead needs no arm of its
	// own and nothing but its question may hold it at the yes. An answer leaves
	// the next step to the bead's own wait. Every offer carries it, false
	// included, so a reader refuses a dry run that names none as one it could
	// not read.
	CarriesOn bool `json:"carries_on"`
	// Takes reports whether Accept takes the recommendation now, and Refused
	// says why not when it does not.
	Takes   bool   `json:"takes"`
	Refused string `json:"refused,omitempty"`
}

// Snapshot is one read of the beads named, their recommendations' questions,
// the open beads each question holds, what holds each bead and the beads
// those waits are onto, and the open beads that wait on a bead whose
// recommendation closes it. Every Offer asked of it in a pass gets the same
// answer.
type Snapshot struct {
	rows    map[string]*ledger.Record
	waiting map[string][]string
	waiters map[string][]string
	parents map[string][]string
	holds   *waits.Snapshot
	// unread holds why a bead's recommendation does not decode, and failed why
	// its edges do not, each by the bead.
	unread map[string]error
	failed map[string]error
}

// asked is who an offer answers: the questions answering names, which the
// caller answers before Accept runs, and whether the yes is a sitting's, given
// in a conversation on the bead.
type asked struct {
	answering []string
	sitting   bool
}

// Read reads one snapshot of what Accept does with each bead's recommendation.
// A bead whose read fails gets its error from Offer, and a store that does not
// answer fails the snapshot. Over a pass that holds every live bead, such as a
// listing's, it reads the open beads each question holds from those rows
// (ledger.LiveDependents), so a board that asks it of every question costs no
// read for each.
func Read(l *ledger.Ledger, ids ...string) (*Snapshot, error) {
	ids = slices.Compact(slices.Sorted(slices.Values(ids)))
	s := &Snapshot{rows: map[string]*ledger.Record{}, waiting: map[string][]string{}, waiters: map[string][]string{}, parents: map[string][]string{}, unread: map[string]error{}, failed: map[string]error{}}
	beads, err := l.Find(ledger.ByID(ids...).WithClosed())
	if err != nil {
		return nil, err
	}
	var gates, closing []string
	for _, row := range beads {
		if !slices.Contains(ids, row.ID) {
			continue
		}
		s.rows[row.ID] = row
		rec, err := Of(row)
		switch {
		case err != nil:
			s.unread[row.ID] = err
			continue
		case rec == nil:
			continue
		case !slices.Contains(gates, rec.Question):
			gates = append(gates, rec.Question)
		}
		if def, err := rec.Act.def(); err == nil && def.readsWaiters(rec.Act) {
			closing = append(closing, row.ID)
		}
	}
	for _, id := range closing {
		on, err := l.LiveDependents(id, ledger.EdgeBlocks)
		if err != nil {
			return nil, err
		}
		for _, b := range on {
			s.waiters[id] = append(s.waiters[id], b.ID)
		}
	}
	if err := s.readMore(l, gates); err != nil {
		return nil, err
	}
	for _, g := range gates {
		if row := s.rows[g]; row == nil || row.Status() == "closed" {
			continue
		}
		on, err := l.LiveDependents(g, ledger.EdgeBlocks)
		if err != nil {
			return nil, err
		}
		for _, b := range on {
			s.waiting[g] = append(s.waiting[g], b.ID)
		}
	}
	// What holds each bead, and each of its parents: while its question holds
	// a bead, the store names only that wait, and a parent's wait holds it once
	// the question is answered.
	var held, asked []string
	for _, id := range ids {
		row := s.rows[id]
		if row == nil {
			continue
		}
		held = append(held, id)
		asked = append(asked, id)
		parents, err := row.Parents()
		if err != nil {
			s.failed[id] = fmt.Errorf("%s's edges did not decode: %v", id, err)
			continue
		}
		s.parents[id] = parents
		asked = append(asked, parents...)
	}
	if len(held) == 0 {
		return s, nil
	}
	if s.holds, err = waits.ReadFrom(l, beads, asked...); err != nil {
		return nil, err
	}
	var far []string
	for _, id := range held {
		for _, b := range append([]string{id}, s.parents[id]...) {
			h, err := s.holds.Holds(b)
			if err != nil {
				continue
			}
			for _, w := range h.Waits {
				far = append(far, w.ID)
			}
		}
	}
	return s, s.readMore(l, far)
}

// readMore adds the rows of the beads named that the snapshot does not hold.
func (s *Snapshot) readMore(l *ledger.Ledger, ids []string) error {
	var want []string
	for _, id := range ids {
		if _, ok := s.rows[id]; !ok && !slices.Contains(want, id) {
			want = append(want, id)
		}
	}
	if len(want) == 0 {
		return nil
	}
	rows, err := l.Find(ledger.ByID(want...).WithClosed())
	if err != nil {
		return err
	}
	for _, row := range rows {
		if slices.Contains(want, row.ID) {
			s.rows[row.ID] = row
		}
	}
	return nil
}

// Offer answers what Accept does with the bead's recommendation now. answering
// names questions the caller answers before Accept runs, such as a sitting's
// sign-off answers the questions its ruling answers, which the answer does not
// count as holding the bead. A bead the snapshot did not read is an error.
func (s *Snapshot) Offer(id string, answering ...string) (Offer, error) {
	return s.offer(id, asked{answering: answering})
}

// offer is the offer to the caller by names, as Offer answers it.
func (s *Snapshot) offer(id string, by asked) (Offer, error) {
	answering := by.answering
	o := Offer{Bead: id, Holding: []string{}}
	row := s.rows[id]
	if row == nil {
		return o, fmt.Errorf("bead not found: %s, which its store does not hold", id)
	}
	if err := cmp.Or(s.unread[id], s.failed[id]); err != nil {
		return o, err
	}
	rec, _ := Of(row)
	if rec == nil {
		o.Refused = id + " carries no recommendation, so it is a question to discuss"
		return o, nil
	}
	def, err := rec.Act.def()
	if err != nil {
		return o, err
	}
	o.Recommendation = rec
	o.AfterYes, o.CarriesOn = def.afterYes(row, rec.Act), def.carriesOn()
	gate := s.rows[rec.Question]
	switch {
	case gate == nil:
		o.Question, o.Refused = QuestionGone, fmt.Sprintf("its question %s is not in %s's store", rec.Question, id)
		return o, nil
	case !person.IsHumanGate(gate.IssueType(), gate.AwaitType()):
		o.Question, o.Refused = QuestionGone, fmt.Sprintf("its question %s is no human gate", rec.Question)
		return o, nil
	case !blocks(row, rec.Question) && !closedOnto(row, rec.Question):
		o.Question, o.Refused = QuestionGone, fmt.Sprintf("its question %s no longer holds %s", rec.Question, id)
		return o, nil
	case gate.Status() == "closed":
		token, ok := AcceptToken(gate.CloseReason())
		if !ok {
			o.Question = QuestionAnswered
			o.Refused = fmt.Sprintf("its question %s was answered: %q, and that answer stands", rec.Question, nonBlank(gate.CloseReason(), "no reason"))
			return o, nil
		}
		// An acceptance an earlier Accept did not finish. Accept finishes it
		// under its token, as the act's definition finishes one, which for an
		// act that carries the bead on meets the checks that guard it unless
		// its token proves it landed: the dispatch and the holds below. A
		// closed bead has nothing left to guard, and its finish clears the
		// record.
		o.Question, o.Token, o.Takes = QuestionAccepted, token, true
		if o.CarriesOn && row.Status() != "closed" {
			if err := s.guards(&o, row, rec, answering); err != nil {
				return o, err
			}
		}
		return o, nil
	}
	o.Question = QuestionOpen
	if row.Status() == "closed" {
		o.Refused = id + " is closed"
		return o, nil
	}
	if others := slices.DeleteFunc(slices.Clone(s.waiting[rec.Question]), func(b string) bool { return b == id }); len(others) > 0 {
		o.Refused = fmt.Sprintf("its question %s also holds %s, so a yes would free each of them while the recommendation is %s's alone", rec.Question, strings.Join(others, " "), id)
		return o, nil
	}
	return o, def.takes(s, &o, row, rec, by)
}

// carryOn takes an act that carries the bead on only while no route or arm is
// on the bead and nothing but its question, and the questions answering names,
// holds it. beside names Accept's own move, which a dispatch would race, and
// moves says what waits for the question alone.
func (s *Snapshot) carryOn(o *Offer, row *ledger.Record, rec *Recommendation, answering []string, beside, moves string) error {
	if err := s.guards(o, row, rec, answering); err != nil {
		return err
	}
	switch {
	case o.Dispatch != "":
		o.Refused = fmt.Sprintf("%s is %s, so a yes would free it to that dispatch beside %s", row.ID, o.Dispatch, beside)
	case len(o.Holding) > 0:
		o.Refused = fmt.Sprintf("%s still waits on %s, and %s only once nothing but its question holds it", row.ID, strings.Join(o.Holding, " "), moves)
	default:
		o.Takes = true
	}
	return nil
}

// For is the offer to an acceptance that names question, as the board's Accept
// names the question its row showed: a recommendation that answers another
// question is not taken, since a yes to one question is no yes to another. An
// empty question is a call that names the bead, and leaves the offer as read.
func (o Offer) For(question string) Offer {
	if why := otherQuestion(o.Recommendation, question); why != "" {
		o.Takes, o.Refused = false, why
	}
	return o
}

// otherQuestion says that rec answers another question than the one an
// acceptance names, and is empty when rec answers that one, when there is no
// rec, or when the acceptance names no question.
func otherQuestion(rec *Recommendation, question string) string {
	question = strings.TrimSpace(question)
	if question == "" || rec == nil || rec.Question == question {
		return ""
	}
	return fmt.Sprintf("its recommendation answers the question %s, not %s, which the call names", rec.Question, question)
}

// guards reads what guards an act that carries the bead on: its route or arm,
// and what holds it besides its question.
func (s *Snapshot) guards(o *Offer, row *ledger.Record, rec *Recommendation, answering []string) error {
	o.Dispatch = DispatchOn(row)
	holding, err := s.holding(row.ID, rec.Question, answering)
	if err != nil {
		return err
	}
	o.Holding = holding
	return nil
}

// holding is each bead that holds the bead besides its question and the
// questions answering names, by what waits answers for it and, while its own
// waits hold it and its work has not started, for each of its parents, whose
// waits hold it once its own are answered. A wait onto an open conversation
// that tracks the bead holds nothing here: a conversation blocks nothing but
// the merge of an open pull request's anchor, and Accept warns of a live
// sitting rather than wait for it.
func (s *Snapshot) holding(id, gate string, answering []string) ([]string, error) {
	h, err := s.holds.Holds(id)
	if err != nil {
		return nil, err
	}
	all := h.Waits
	if h.Status != waits.Held && h.InFlight == "" {
		for _, p := range s.parents[id] {
			hp, err := s.holds.Holds(p)
			switch {
			case waits.NotHeld(err):
				continue // a parent in another store, whose waits hold nothing here
			case err != nil:
				return nil, err
			}
			all = append(all, hp.Waits...)
		}
	}
	out := []string{}
	for _, w := range all {
		if w.ID == gate || slices.Contains(answering, w.ID) || slices.Contains(out, w.ID) {
			continue
		}
		if w.Ancestor == "" && s.mergeHold(w.ID, id) {
			continue
		}
		out = append(out, w.ID)
	}
	return out, nil
}

// mergeHold reports whether far is an open conversation that tracks bead.
func (s *Snapshot) mergeHold(far, bead string) bool {
	c := s.rows[far]
	if c == nil || c.Status() == "closed" || !conversation.IsCandidate(c.IssueType(), c.Assignee(), c.ID) {
		return false
	}
	edges, err := c.Edges()
	if err != nil {
		return false
	}
	subject, _, ok := conversation.Shape(convEdges(edges))
	return ok && subject == bead
}

// blocks reports whether the bead waits on gate by a blocks edge of its own.
func blocks(row *ledger.Record, gate string) bool {
	edges, err := row.Edges()
	if err != nil {
		return false
	}
	return slices.ContainsFunc(edges, func(e ledger.Edge) bool { return e.Type == ledger.EdgeBlocks && e.ID == gate })
}

// closedOnto reports whether the bead is closed with the question as its
// evidence, by the supersedes edge the disposition writer leaves in place of
// the bead's blocks edge onto it, as a close as not needed of the question
// leaves it.
func closedOnto(row *ledger.Record, gate string) bool {
	if row.Status() != "closed" {
		return false
	}
	edges, err := row.Edges()
	if err != nil {
		return false
	}
	return slices.ContainsFunc(edges, func(e ledger.Edge) bool { return e.Type == "supersedes" && e.ID == gate })
}

// DispatchOn names the route or the arm on the bead, which an act that carries
// the bead on is refused beside, empty for neither.
func DispatchOn(row *ledger.Record) string {
	var out []string
	if to, _, _ := routedToKey.Get(row); strings.TrimSpace(to) != "" {
		out = append(out, "routed to "+strings.TrimSpace(to))
	}
	if a := record.Of(row); a != nil {
		out = append(out, "armed "+a.Course())
	}
	return strings.Join(out, " and ")
}

// letsGoOn says what a yes that only answers the question lets go on once the
// question no longer holds the bead: the formula its arm slings, the pool its
// route sends it to, the agent it is assigned to, or the pull request whose
// merge the question holds, and otherwise that nothing starts.
func letsGoOn(row *ledger.Record) string {
	var out []string
	switch a := record.Of(row); {
	case a != nil && a.HandOff():
		out = append(out, "its arm hands it to "+nonBlank(a.Target, "no target"))
	case a != nil:
		out = append(out, "its arm starts "+nonBlank(a.Formula(), "its default formula")+" through "+nonBlank(a.Target, "no target"))
	}
	if to, _, _ := routedToKey.Get(row); strings.TrimSpace(to) != "" {
		out = append(out, "its route sends it to "+strings.TrimSpace(to))
	}
	if who := strings.TrimSpace(row.Assignee()); who != "" && who != "human" {
		out = append(out, "it goes to "+who+", its assignee")
	}
	if pr, err := prrecord.Read(row); err == nil && pr.Result != "" && !prrecord.PRMerged(pr.Result) {
		switch {
		case pr.URL != "":
			out = append(out, "the merge of "+pr.URL+" goes on")
		case pr.Number != "":
			out = append(out, "the merge of PR #"+pr.Number+" goes on")
		}
	}
	if len(out) == 0 {
		return "nothing starts"
	}
	return strings.Join(out, "; ")
}
