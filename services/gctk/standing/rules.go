package standing

import (
	"slices"
	"sort"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/conversation"
	"github.com/zookanalytics/gc-toolkit/services/gctk/gate"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/prstatus"
	"github.com/zookanalytics/gc-toolkit/services/gctk/queue"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing/person"
	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
)

// Group is where a bead's work stands, one of the four below. A bead with no
// move of its own, and a bead a reader could not answer, has none.
// docs/bead-standing.md gives each group to a person, beside the label the
// board shows for it (services/helm/internal/rigboard), with what the person
// can do.
type Group string

const (
	// GroupWaitingOnYou: a person owes the bead's next move. The bead is
	// itself an ask ([RuleAsk]), or a human gate or a bead only a person
	// clears holds it ([RuleOwnWait], [RuleFurtherAlong]).
	GroupWaitingOnYou Group = "waiting-on-you"
	// GroupQueued: the city takes the bead as things stand. It is work in
	// flight ([RuleInFlight]), work the city sends ([RuleScheduled]), or a
	// conversation or a decision that waits on the work it sent
	// ([RuleStaying]).
	GroupQueued Group = "queued"
	// GroupNotMoving: nothing moves the bead as things stand. A park holds it
	// ([RuleParked]), its status is one no pool offers ([RuleStatus]), or it
	// is work nothing sends: ready work ([RuleNotScheduled]), work that waits
	// outside the city ([RuleOutside]), work held for the Product Owner
	// ([RuleForProductOwner]), or work the store does not serve as ready
	// ([RuleNotReady]).
	GroupNotMoving Group = "not-moving"
	// GroupClosed: the bead is closed ([RuleClosed]).
	GroupClosed Group = "closed"
)

// Rule is the rule that placed a bead: the first that applies, in the order
// table tries them, which docs/gctk-architecture.md gives as well ("The bead
// stands contract"). The rules below are declared in that order, unread aside.
// Each applies only where none above it did, and says the group it gives.
type Rule string

const (
	// RuleClosed: the bead is closed. Group closed.
	RuleClosed Rule = "closed"
	// RuleAsk: the bead is itself an ask, which the answer's Ask names
	// ([Ask]). Group waiting-on-you.
	RuleAsk Rule = "ask"
	// RuleOwnWait: a human gate, or a bead only a person clears
	// ([person.Clears]), holds the bead through a wait of its own, as
	// prstatus.Holding walks what a person owes, or an open pull request the
	// bead waits on is an ask ([Reading.answerBehindPRs]). Group
	// waiting-on-you.
	RuleOwnWait Rule = "own-wait"
	// RuleFurtherAlong: such a gate, bead or ask holds the bead further along
	// its waits, an ancestor's included, or through an open pull request that
	// stands beneath it. Group waiting-on-you.
	RuleFurtherAlong Rule = "further-along"
	// RuleParked: a gate that asks no one, one that is no human gate and
	// carries no human label, such as a park (docs/steering.md, "A park"),
	// holds the bead through a wait of its own or an ancestor's, as gateHold
	// reads it. Group not-moving.
	RuleParked Rule = "parked"
	// RuleStatus: the bead's status is one no pool offers, such as deferred.
	// Gas Town's pending record, the record a PR's bead carries from its
	// publication to its merge (services/gctk/pr/record declares its values,
	// and docs/state-machine.md, "The pending record", defines them), writes a
	// blocked status on a bead whose pull request it holds. That status is the
	// record's own and holds nothing, so it is not one of these. Group
	// not-moving.
	RuleStatus Rule = "status"
	// RuleStaying: the bead is a conversation its sitting stays in, or a
	// decision a ruling left waiting on the work it sent ([person.Stays]). It
	// is a person's move again once that work closes, and a conversation is
	// one as well once its sitting records a hand-back since the one its stay
	// began with. Group queued.
	RuleStaying Rule = "staying"
	// RuleAnswers: the bead is a conversation that is no ask, which answers a
	// question whose row carries it. No group: it has no move of its own.
	RuleAnswers Rule = "answers"
	// RuleMembers: the bead is an epic or a Delivery that is no ruling, with
	// open members or none at all. No group: it has no move of its own.
	RuleMembers Rule = "members"
	// RuleGate: the bead is a gate that asks no one, one that is no human gate
	// and carries no human label, which holds what waits on it. No group: it
	// has no move of its own.
	RuleGate Rule = "gate"
	// RuleNotScheduled: the work is ready work that nothing sends anywhere, as
	// queue's order lists it (queue.Ordered's NotScheduled): the store's ready
	// set serves it, no dispatch hold holds it, and nothing sends it, whatever
	// stamps its row carries. Group not-moving.
	RuleNotScheduled Rule = "not-scheduled"
	// RuleOutside: the work waits outside the city, as queue's order names it
	// (queue.Place's Outside): hold:external holds it and no live run works
	// it. Group not-moving.
	RuleOutside Rule = "outside"
	// RuleForProductOwner: nothing sends the work, and it is held for the
	// Product Owner's placement, as queue reads that hold
	// (queue.ForProductOwner). Group not-moving.
	RuleForProductOwner Rule = "for-product-owner"
	// RuleInFlight: the bead is work in flight, as waits answers it
	// (docs/steering.md, "In flight"), or work a live run works, from the
	// run's start. Group queued.
	RuleInFlight Rule = "in-flight"
	// RuleScheduled: something sends the work as things stand, as its place in
	// queue's order says (queue.Place's Scheduled). Group queued.
	RuleScheduled Rule = "scheduled"
	// RuleNotReady: any other work, which nothing sends and the store does not
	// serve as ready. The answer names each wait that holds it. Group
	// not-moving.
	RuleNotReady Rule = "not-ready"
	// RuleUnread: a reader could not answer the part a rule needs, so the
	// answer stops at that rule, in no group, and its Why says what it could
	// not answer.
	RuleUnread Rule = "unread"
)

// Ask is what a person owes when a bead is itself the ask, one of those below,
// which askOf reads. docs/bead-standing.md gives each ask to a person,
// beside the words the board shows for it (services/helm/internal/rigboard),
// with what the person can do.
type Ask string

const (
	// AskQuestion: an open human gate, or an open decision that does not wait
	// on work of its own first ([person.Stays]). A decision that waits on the
	// work a ruling sent is no person's move until that work closes.
	AskQuestion Ask = "question"
	// AskConversation: an open conversation that its sitting does not stay
	// in, that replies to no open human gate, and that tracks no open
	// decision that is a question. One that replies to such a gate or tracks
	// such a decision answers that question instead. One its sitting stays
	// in waits for the return of the work it sent, which comes back to the
	// operator once that work closes, so until then it is no person's move,
	// unless its sitting has recorded a hand-back since the one its stay
	// began with ([person.HandedBackSince]). That one is the ask, and its
	// answer names what the stay waits on.
	AskConversation Ask = "conversation"
	// AskPullRequest: a bead whose pull request reads needs-review or
	// needs-attention ([prstatus.NeedsReview], [prstatus.NeedsAttention]). One
	// that reads waiting-on-pr owes nothing itself and is no ask, and
	// [Reading.Beneath] names each ask it stands beneath. One
	// whose needs-attention rests only on the human gates and the beads a person
	// owes that hold it, with no reason of its own beside them
	// ([prstatus.OwnAttention], [prstatus.RenderOwnAttention]), is no ask while
	// it stands beneath the ask of one of them ([Reading.Beneath]). Answering
	// that ask is the person's move on it, so it reads as waiting on them, by
	// the own-wait or the further-along rule.
	AskPullRequest Ask = "pull-request"
	// AskHumanNeeded: any other open bead that carries bd's human label
	// ([gascity.HasHumanLabel]), whatever its route, arm or assignee. bd reads
	// that label as a request for a person, and `bd human list` lists such a
	// bead as human-needed.
	AskHumanNeeded Ask = "human-needed"
	// AskAssignedToYou: any other open bead only a person clears
	// ([person.Clears]), such as one assigned to human.
	AskAssignedToYou Ask = "assigned-to-you"
	// AskRuling: an epic with members and none of them open, or a landed
	// Delivery, which waits for the operator's review of the epic
	// (docs/epics.md, "Reviewing an epic").
	AskRuling Ask = "ruling"
)

// Kind is what a bead is, one of the six below, which kindOf reads.
type Kind string

const (
	// KindEpic: a bead whose type is epic, other than a Delivery.
	KindEpic Kind = "epic"
	// KindDelivery: an epic whose parent is an epic and which carries no
	// hypothesis (docs/epics.md, "What a Delivery is as a bead").
	KindDelivery Kind = "delivery"
	// KindWork: a bead that is none of the others, such as a task or a bug.
	KindWork Kind = "work"
	// KindGate: a bead whose type is gate, a human gate or any other.
	KindGate Kind = "gate"
	// KindDecision: a bead whose type is decision.
	KindDecision Kind = "decision"
	// KindConversation: a conversation, a task in the shape conversation.Shape
	// reads.
	KindConversation Kind = "conversation"
)

// Ref names a bead.
type Ref struct {
	ID    string
	Title string
}

// Answer is where a bead stands.
type Answer struct {
	Group Group
	Rule  Rule
	// Ask is what a person owes, for a bead the ask rule placed.
	Ask Ask
	// Names are the beads the rule names: the gate or the bead a person owes,
	// the gate that parks it, the question a conversation answers, or its
	// waits, each once. A conversation's ask names none, unless its sitting
	// stays in it, when it names what the stay waits on.
	Names []Ref
	// Owed is the gate or the bead a person owes that the own-wait or the
	// further-along rule names, as the walk of what holds the bead read it.
	Owed *person.Blocker
	// Why is what a reader could not answer, for an unread answer.
	Why string
}

// kindOf is what a bead is ([Kind]): its own kind, or a Delivery, which takes
// its parent to tell.
func (r *Reading) kindOf(b Bead) Kind {
	k := ownKind(b)
	if k == KindEpic && b.Hypothesis == "" {
		for _, p := range edgesOf(b, "parent-child") {
			if pb, ok := r.beads[p]; ok && issueType(pb) == "epic" {
				return KindDelivery
			}
		}
	}
	return k
}

// ownKind is what a bead is by its own row, an epic and a Delivery alike
// reading as an epic.
func ownKind(b Bead) Kind {
	switch issueType(b) {
	case "gate":
		return KindGate
	case "decision":
		return KindDecision
	case "epic":
		return KindEpic
	}
	if conversation.IsCandidate(issueType(b), b.Assignee, b.ID) {
		if _, _, ok := conversation.Shape(conversationEdges(b)); ok {
			return KindConversation
		}
	}
	return KindWork
}

func (r *Reading) openHumanGate(id string) bool {
	b, ok := r.beads[id]
	return ok && isOpen(b) && person.IsHumanGate(b.IssueType, b.AwaitType)
}

func (r *Reading) openDecision(id string) bool {
	b, ok := r.beads[id]
	return ok && isOpen(b) && r.kinds[id] == KindDecision
}

// answer answers each bead named that the read holds a bead for and has not
// answered.
func (r *Reading) answer(ids []string) {
	for _, id := range ids {
		b, ok := r.beads[id]
		if !ok {
			continue
		}
		if _, done := r.answers[id]; done {
			continue
		}
		r.answers[id] = r.table(b, r.kinds[id], r.ask(id, false), r.stays)
	}
}

// ask is the ask a bead the read holds is itself ([Reading.askOf]), as
// beneath another ask or not.
func (r *Reading) ask(id string, beneath bool) Ask {
	// Work held for the Product Owner asks nothing of a person, whatever it
	// would ask, such as a review of its pull request: hold:mayor names the
	// Product Owner as its next actor.
	if r.ForProductOwner(id) {
		return ""
	}
	k := r.kinds[id]
	members, open := 0, 0
	if k == KindEpic || k == KindDelivery {
		all, live := r.members(id)
		members, open = len(all), len(live)
	}
	return r.askOf(r.beads[id], k, r.stays, open, members, beneath)
}

// answerBeneath answers again each pull request that is an ask and stands
// beneath another ask ([Reading.Beneath]), as beneath it. One whose
// needs-attention rests only on the human gates and the beads a person owes
// that hold it is then no ask and reads as waiting on them, and any other
// keeps its ask. It runs once every bead is answered, because whether a bead
// stands beneath an ask is read off the answers of the beads that hold it.
// Each pull request is weighed against the answers before the pass, so no
// answer turns on the order the pass meets them. A pull request still stands
// beneath an ask afterwards: one that stood beneath another pull request whose
// ask goes stands beneath that one's holders too ([Reading.Beneath]).
func (r *Reading) answerBeneath() {
	var held []string
	for id, a := range r.answers {
		if a.Rule == RuleAsk && a.Ask == AskPullRequest && len(r.Beneath(id)) > 0 {
			held = append(held, id)
		}
	}
	for _, id := range held {
		if ask := r.ask(id, true); ask != AskPullRequest {
			r.answers[id] = r.table(r.beads[id], r.kinds[id], ask, r.stays)
		}
	}
}

// answerBehindPRs answers again each bead that an open pull request holds,
// through its own waits or further along them, and that stands beneath an ask
// through it ([Reading.Beneath]), by row 3 as the walk of what a person owes
// would, had it looked past the pull request: the move a person owes on that
// ask holds the bead, so it waits on you. It reads own-wait when the first ask
// it stands beneath is one of its own waits, and further-along naming that ask
// otherwise. prstatus.Holding stops at an open pull request, since what holds
// that pull request is no concern of the pull requests that wait on it, so
// whether a person owes the move that holds the bead is read off the answers,
// once every bead is answered. A bead that a gate or a bead a person owes holds
// already reads row 3, and one whose pull requests stand beneath no ask keeps
// its answer, since the city moves them.
func (r *Reading) answerBehindPRs() {
	for id, a := range r.answers {
		switch a.Rule {
		case RuleClosed, RuleUnread, RuleAsk, RuleOwnWait, RuleFurtherAlong:
			continue
		}
		hold, ok := r.Holding(id)
		if !ok || len(hold.PRs) == 0 {
			continue
		}
		asks := r.Beneath(id)
		if len(asks) == 0 {
			continue
		}
		b := r.beads[asks[0]]
		owed := person.Blocker{ID: b.ID, Title: b.Title, Status: b.Status, IssueType: b.IssueType,
			AwaitType: b.AwaitType, Assignee: b.Assignee, Labels: b.Labels}
		ans := Answer{Group: GroupWaitingOnYou, Rule: RuleFurtherAlong, Names: []Ref{{ID: b.ID, Title: b.Title}}, Owed: &owed}
		if h := r.holds[id]; h.Status == waits.Blocked || h.Status == waits.Unjudged {
			if slices.ContainsFunc(h.Waits, func(w waits.Wait) bool { return w.Ancestor == "" && w.ID == b.ID }) {
				ans.Rule = RuleOwnWait
			}
		}
		r.answers[id] = ans
	}
}

// Beneath is each ask a bead stands beneath: the ask that each human gate and
// each bead a person owes that its Holding answer names stands in, other than
// the bead's own, then, for each open pull request that answer names, the ask
// that pull request stands in, or, when it is no ask, each ask it stands
// beneath in turn, each once, in Holding's order. A pull request another one
// holds lists beneath that one's need, or beneath the need that holds it, so a
// need counts every bead it holds up. A conversation that answers a question
// ([Reading.AnsweredBy]) stands in the question's ask: the first open human
// gate it replies to that it answers, or else the decision it tracks while it
// answers that decision and the decision is an ask. Any other ask stands in its
// own. The helm board lists the bead beneath each of them.
func (r *Reading) Beneath(id string) []string {
	var out []string
	r.beneath(id, id, map[string]bool{id: true}, &out)
	return out
}

// beneath adds to out each ask the bead at stands beneath, for [Reading.Beneath]
// of the bead root, walking through each open pull request that holds it and
// stands in no ask. seen is every bead walked, so a cycle of pull requests ends.
func (r *Reading) beneath(root, at string, seen map[string]bool, out *[]string) {
	hold, ok := r.Holding(at)
	if !ok {
		return
	}
	add := func(a string) {
		if a != "" && a != root && !slices.Contains(*out, a) {
			*out = append(*out, a)
		}
	}
	for _, x := range append(slices.Clone(hold.Gates), hold.Owed...) {
		add(r.standsIn(x.ID))
	}
	for _, p := range hold.PRs {
		if seen[p.ID] {
			continue
		}
		seen[p.ID] = true
		if a := r.standsIn(p.ID); a != "" {
			add(a)
			continue
		}
		r.beneath(root, p.ID, seen, out)
	}
}

// standsIn is the ask a bead stands in ([Reading.Beneath]), and "" for a bead
// that stands in none.
func (r *Reading) standsIn(id string) string {
	if r.kinds[id] == KindConversation {
		subject, replies, _ := conversation.Shape(conversationEdges(r.beads[id]))
		for _, g := range replies {
			if r.answeredBy[g] == id {
				return g
			}
		}
		if r.answeredBy[subject] == id && r.answers[subject].Rule == RuleAsk {
			return subject
		}
	}
	if r.answers[id].Rule == RuleAsk {
		return id
	}
	return ""
}

// members are an epic's or a Delivery's members, by id, and the open ones
// among them: the work, the Deliveries and the child epics its children's
// parent-child edges place under it. A child epic with a hypothesis of its own
// reads as an epic, not a Delivery, and while it is open its parent is not
// done.
func (r *Reading) members(id string) (all, open []string) {
	for _, c := range r.children[id] {
		if ck := r.kinds[c]; ck == KindWork || ck == KindDelivery || ck == KindEpic {
			all = append(all, c)
			if isOpen(r.beads[c]) {
				open = append(open, c)
			}
		}
	}
	return all, open
}

// reach is the beads the advance and the frontier of the beads named read,
// which the read holds and has not answered: each wait of a bead the read was
// asked about, which its frontier reads; each bead a queued bead waits on,
// which it advances behind; each open member of an epic or a Delivery the
// members rule placed, which it advances with; each human gate and each bead
// a person owes that holds a bead with an open pull request, with the bead each
// conversation among them tracks, whose answers tell whether the pull request
// stands beneath another ask ([Reading.Beneath]); and each open pull request
// that holds a bead, whose answer and holders tell whether the bead waits on
// you through it ([Reading.answerBehindPRs]). A wait on a bead with no standing
// of its own reaches the bead that speaks for it.
func (r *Reading) reach(ids []string) []string {
	var next []string
	add := func(id string) {
		if t, ok := r.through[id]; ok {
			id = t
		}
		if _, held := r.beads[id]; !held {
			return
		}
		if _, done := r.answers[id]; !done && !slices.Contains(next, id) {
			next = append(next, id)
		}
	}
	for _, id := range ids {
		a, ok := r.answers[id]
		if !ok {
			continue
		}
		if r.asked[id] {
			for _, w := range r.holds[id].Waits {
				add(w.ID)
			}
		}
		switch a.Rule {
		case RuleStaying, RuleInFlight, RuleScheduled:
			for _, n := range a.Names {
				add(n.ID)
			}
		case RuleMembers:
			_, open := r.members(id)
			for _, m := range open {
				add(m)
			}
		}
		// A pull request's holders tell whether it stands beneath another ask,
		// and what stands beneath an open pull request that holds a bead tells
		// whether the bead waits on you through it ([Reading.answerBehindPRs]).
		hold, ok := r.Holding(id)
		if !ok || !hasOpenPullRequest(r.beads[id]) && len(hold.PRs) == 0 {
			continue
		}
		for _, x := range append(slices.Clone(hold.Gates), hold.Owed...) {
			add(x.ID)
			if r.kinds[x.ID] == KindConversation {
				subject, _, _ := conversation.Shape(conversationEdges(r.beads[x.ID]))
				add(subject)
			}
		}
		for _, p := range hold.PRs {
			add(p.ID)
		}
	}
	sort.Strings(next)
	return next
}

// askOf is whether a bead is itself an ask, and which ([Ask] says when each
// applies): what the shared readers count as a person's move, and a ruling. A
// gate, a decision and a conversation are each answered by their kind alone. A
// gate is a question when it is a human gate, human-needed when it is any other
// gate that carries bd's human label, which [person.Clears] reads as a
// person's, and otherwise never an ask. An epic or a Delivery is tried as a
// ruling first. Any other bead, and an epic or a Delivery that is no ruling, is
// tried as a pull request, then as a bead only a person clears: human-needed
// when it carries bd's human label, and otherwise assigned to you. beneath
// reports whether the bead stands beneath another ask ([Reading.Beneath]),
// where a pull request that needs attention for no reason of its own is no
// ask.
func (r *Reading) askOf(b Bead, k Kind, stays map[string]bool, membersOpen, members int, beneath bool) Ask {
	if !isOpen(b) {
		return ""
	}
	switch k {
	case KindGate:
		switch {
		case person.IsHumanGate(b.IssueType, b.AwaitType):
			return AskQuestion
		case gascity.HasHumanLabel(b.Labels):
			return AskHumanNeeded
		}
		return ""
	case KindDecision:
		if stays[b.ID] {
			return ""
		}
		return AskQuestion
	case KindConversation:
		if stays[b.ID] {
			return ""
		}
		if _, ok := r.questionOf(b, stays); ok {
			return ""
		}
		return AskConversation
	case KindEpic, KindDelivery:
		if members > 0 && membersOpen == 0 {
			return AskRuling
		}
	}
	if p := r.PullRequest(b.ID); p != nil {
		switch st := p.State(); {
		case st == prstatus.NeedsReview, st == prstatus.NeedsAttention && (!beneath || p.ownAttention()):
			return AskPullRequest
		}
	}
	if person.Clears(person.Blocker{ID: b.ID, Status: b.Status, IssueType: b.IssueType, AwaitType: b.AwaitType,
		Assignee: b.Assignee, Labels: b.Labels}) {
		if gascity.HasHumanLabel(b.Labels) {
			return AskHumanNeeded
		}
		return AskAssignedToYou
	}
	return ""
}

// questionOf is the question an open conversation answers: the first open
// human gate it replies to, or the open decision it tracks while that decision
// asks, one that does not stay.
func (r *Reading) questionOf(b Bead, stays map[string]bool) (Ref, bool) {
	for _, g := range edgesOf(b, "replies-to") {
		if r.openHumanGate(g) {
			return Ref{ID: g, Title: r.beads[g].Title}, true
		}
	}
	if subject, _, ok := conversation.Shape(conversationEdges(b)); ok && r.openDecision(subject) && !stays[subject] {
		return Ref{ID: subject, Title: r.beads[subject].Title}, true
	}
	return Ref{}, false
}

// table answers one bead, whose ask askOf read. The first rule that applies
// answers, tried in this order ([Rule] says when each applies and the group it
// gives):
//
//  1. closed
//  2. ask
//  3. own-wait, or further-along
//  4. parked
//  5. status
//  6. staying
//  7. answers, members or gate, by the bead's kind
//  8. not-scheduled, outside or for-product-owner, by the work's place in
//     queue's order
//  9. in-flight
//  10. scheduled
//  11. not-ready
//
// A bead a reader could not answer reads unread at the rule that needs the
// answer.
func (r *Reading) table(b Bead, k Kind, ask Ask, stays map[string]bool) Answer {
	if !isOpen(b) {
		return Answer{Group: GroupClosed, Rule: RuleClosed}
	}
	if r.noFacts[b.ID] {
		return Answer{Rule: RuleUnread, Why: "its pull request did not read"}
	}
	if ask != "" {
		a := Answer{Group: GroupWaitingOnYou, Rule: RuleAsk, Ask: ask}
		if ask == AskConversation && r.spoke[b.ID] {
			a.Names = refsOf(r.holds[b.ID].Waits)
		}
		return a
	}
	h, ok := r.holds[b.ID]
	if !ok {
		why := "waits did not answer what holds it"
		if err := r.unread[b.ID]; err != nil {
			why = "waits could not answer what holds it: " + err.Error()
		}
		return Answer{Rule: RuleUnread, Why: why}
	}
	if root := rootOf(b.ID, h); root != "" {
		if hold, ok := r.holding[root]; ok {
			if len(hold.Gates) > 0 || len(hold.Owed) > 0 {
				return holdingAnswer(h, hold)
			}
		} else if r.unwalked[root] {
			return Answer{Rule: RuleUnread, Why: "the walk of what a person owes for it ran past its bound"}
		}
	}
	if w := r.gateHold(h); w != nil {
		return Answer{Group: GroupNotMoving, Rule: RuleParked, Names: []Ref{{ID: w.ID, Title: w.Title}}}
	}
	switch st := status(b); {
	case st == "open", st == "in_progress", st == "hooked":
	case st == "blocked" && pr.OnRecord(b.MergeResult):
	default:
		return Answer{Group: GroupNotMoving, Rule: RuleStatus}
	}
	if (k == KindConversation || k == KindDecision) && stays[b.ID] {
		return Answer{Group: GroupQueued, Rule: RuleStaying, Names: refsOf(h.Waits)}
	}
	switch k {
	case KindConversation:
		a := Answer{Rule: RuleAnswers}
		if q, ok := r.questionOf(b, stays); ok {
			a.Names = []Ref{q}
		}
		return a
	case KindEpic, KindDelivery:
		return Answer{Rule: RuleMembers}
	case KindGate, KindDecision:
		// A decision that reaches here waits on work of its own, which the
		// staying row answered above, so only a gate that is no human gate does.
		return Answer{Rule: RuleGate}
	}
	place, placed := r.places[b.ID]
	if placed && r.unsent[b.ID] {
		return Answer{Group: GroupNotMoving, Rule: RuleNotScheduled}
	}
	if placed && place.Outside {
		return Answer{Group: GroupNotMoving, Rule: RuleOutside}
	}
	if placed && !place.Scheduled && queue.ForProductOwner(b.Labels) {
		return Answer{Group: GroupNotMoving, Rule: RuleForProductOwner}
	}
	// waits counts a run in flight only once it has passed load-context, which
	// answers whether an ancestor's wait still holds work that has not
	// started. A bead a live run works is the city's from the run's start.
	if h.InFlight != "" || r.worked[b.ID] != "" {
		return Answer{Group: GroupQueued, Rule: RuleInFlight, Names: refsOf(h.Waits)}
	}
	if !placed {
		return Answer{Rule: RuleUnread, Why: "queue placed it nowhere"}
	}
	if place.Scheduled {
		return Answer{Group: GroupQueued, Rule: RuleScheduled, Names: refsOf(h.Waits)}
	}
	return Answer{Group: GroupNotMoving, Rule: RuleNotReady, Names: refsOf(h.Waits)}
}

// holdingAnswer is row 3: what Holding names for the bead, through one of its
// own waits or further along. Holding lists the gates and the beads a person
// owes each nearest first, and the gates come first, as prstatus.Reasons
// orders them.
func holdingAnswer(h waits.Holds, hold prstatus.Holds) Answer {
	own := map[string]bool{}
	if h.Status == waits.Blocked || h.Status == waits.Unjudged {
		for _, w := range h.Waits {
			if w.Ancestor == "" {
				own[w.ID] = true
			}
		}
	}
	for _, list := range [][]person.Blocker{hold.Gates, hold.Owed} {
		for i, x := range list {
			if own[x.ID] {
				return Answer{Group: GroupWaitingOnYou, Rule: RuleOwnWait, Names: []Ref{{ID: x.ID, Title: x.Title}},
					Owed: &list[i]}
			}
		}
	}
	first := hold.Owed
	if len(hold.Gates) > 0 {
		first = hold.Gates
	}
	return Answer{Group: GroupWaitingOnYou, Rule: RuleFurtherAlong, Names: []Ref{{ID: first[0].ID, Title: first[0].Title}},
		Owed: &first[0]}
}

// gateHold is the first wait behind a bead's status, its own or an ancestor's,
// on a gate that asks no one, and nil when none is: a park
// (docs/steering.md, "A park"), whose gate gctk bead park files with no await
// type. A gate of a type bd closes by itself, such as a timer, reads as one
// too. A gate asks a person when it is a human gate or carries bd's human
// label, which the read takes from the gate's own bead, since a wait carries
// no labels. A gate the city closes ([gate.CityCloses]), a stay's, is none: a
// conversation that waits on it stays.
func (r *Reading) gateHold(h waits.Holds) *waits.Wait {
	for i, w := range h.Waits {
		if strings.EqualFold(w.IssueType, "gate") && !person.IsHumanGate(w.IssueType, w.AwaitType) &&
			!gascity.HasHumanLabel(r.beads[w.ID].Labels) && !gate.CityCloses(w.IssueType, w.AwaitType) {
			return &h.Waits[i]
		}
	}
	return nil
}

// staying reports whether a conversation or a decision waits on work of its own
// first ([person.Stays]): a conversation its sitting stays in and has recorded
// no hand-back in since the one its stay began with, or a decision a ruling left
// waiting on the work it sent. prstatus reads a bead a pull request waits on by
// the same rule, so the bead's standing and its pull request's agree on whether
// the operator owes a move.
func staying(b Bead, h waits.Holds) bool { return person.Stays(blockers(b, h)) }

// handedBackSince reports whether a conversation its sitting stays in has
// recorded a hand-back since the one its stay began with
// ([person.HandedBackSince]), which makes it an ask that names what its stay
// waits on.
func handedBackSince(b Bead, h waits.Holds) bool { return person.HandedBackSince(blockers(b, h)) }

// blockers is b as the rules about one bead read it, and its own waits, which
// are the ones waits names behind a blocked status, each the bead's own.
func blockers(b Bead, h waits.Holds) (person.Blocker, []person.Blocker) {
	var own []person.Blocker
	if h.Status == waits.Blocked {
		for _, w := range h.Waits {
			own = append(own, person.Blocker{ID: w.ID, Title: w.Title, Status: w.Status, IssueType: w.IssueType,
				AwaitType: w.AwaitType})
		}
	}
	return person.Blocker{ID: b.ID, Title: b.Title, Status: b.Status, IssueType: b.IssueType,
		AwaitType: b.AwaitType, Assignee: b.Assignee, Handback: b.Handback}, own
}

// refsOf names each wait once.
func refsOf(ws []waits.Wait) []Ref {
	var out []Ref
	for _, w := range ws {
		if !slices.ContainsFunc(out, func(r Ref) bool { return r.ID == w.ID }) {
			out = append(out, Ref{ID: w.ID, Title: w.Title})
		}
	}
	return out
}
