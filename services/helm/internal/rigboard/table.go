package rigboard

import (
	"cmp"
	"slices"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/conversation"
	"github.com/zookanalytics/gc-toolkit/services/gctk/epic"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/prstatus"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing/person"
	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
)

// The board's words for where a row's bead stands. standing answers the bead's
// group, the rule that placed it, its ask and the beads that rule names, and
// this file is the only place the row's words for that answer are chosen:
//
//   - closed: "Closed", with how it closed.
//   - ask: the ask's words. A question reads "Question", or the words of the
//     conversation that answers it. A conversation reads whether it waits for
//     you or a sitting holds it. A pull request reads where it stands, a
//     ruling what it waits for, or, while it does not count on its own, what
//     carries it: the words of the conversation that reviews its epic, or
//     "Evaluation running", with that bead as its note. A bead that carries
//     bd's human label reads "Human-needed", and any other bead only a person
//     clears "Assigned to you".
//   - own-wait: "Waits on your answer" for a human gate or a decision, the
//     conversation's words for a conversation, and otherwise "Waits on <id>"
//     naming each of its waits, so a bead behind another bead's pull request
//     names that bead and never takes its words.
//   - further-along: "Waits on <id>", naming each of its waits, with line 3
//     naming the gate or the bead a person owes.
//   - parked: "Held by a gate", with the gate's title.
//   - status: "Deferred", or the store's word for any other status.
//   - staying: "Waits on <id>", naming each wait.
//   - answers: the conversation's words. members and gate: nothing.
//   - in-flight: "Pull request #<n>", with where it stands, "waiting on #<m>"
//     naming each pull request that holds it while it reads waiting-on-pr, or
//     "In flight", with its assignee.
//   - scheduled: "Queued" when nothing holds it, and "Waits on <id>" naming
//     each wait when one does.
//   - not-scheduled: "Not scheduled", whatever stamps its row carries, so the
//     row and the Work queue's list of ready work nothing sends give one
//     answer.
//   - outside: "Waits outside the city".
//   - for-product-owner: "Waits for the Product Owner".
//   - not-ready: "Waits on <id>" naming each wait, or "Not ready" when it waits
//     on nothing waits names.
//   - unread: "unread", in no group.

// Group is the label the board shows for where a row's work stands, one for
// each of standing's groups, which [standing.Group] defines. A row no group
// holds, such as a gate, or a bead a reader could not answer, carries none.
// docs/bead-standing.md gives each label to a person.
type Group string

const (
	GroupWaitingOnYou Group = "Waiting on you"
	GroupQueued       Group = "Queued"
	GroupNotMoving    Group = "Not moving"
	GroupClosed       Group = "Closed"
)

// groupOf is a standing group's label.
func groupOf(g standing.Group) Group {
	switch g {
	case standing.GroupWaitingOnYou:
		return GroupWaitingOnYou
	case standing.GroupQueued:
		return GroupQueued
	case standing.GroupNotMoving:
		return GroupNotMoving
	case standing.GroupClosed:
		return GroupClosed
	}
	return ""
}

// Ask is the kind of thing a person owes a move on, for a row that is an
// ask, one for each of standing's asks, which [standing.Ask] defines.
// docs/bead-standing.md gives each to a person.
type Ask string

const (
	AskQuestion      Ask = "Question"
	AskConversation  Ask = "Conversation"
	AskPullRequest   Ask = "Pull request"
	AskHumanNeeded   Ask = "Human-needed"
	AskAssignedToYou Ask = "Assigned to you"
	AskRuling        Ask = "Ruling"
)

// NeedKind is the kind of need a row is, the kinds a Needs you view counts and
// filters its needs by. It is the row's ask, in the ask's own words, except
// that a pull request's kind says whether it needs your review or your
// attention, so the view groups its pull requests by their status, a
// conversation's kind says whether it waits for you or a sitting holds it, and
// a question a sitting is talking over is in conversation too, since your
// attention is already on it.
type NeedKind string

const (
	NeedKindPullRequestReview    NeedKind = "Pull request needs review"
	NeedKindPullRequestAttention NeedKind = "Pull request needs attention"
	NeedKindQuestion             NeedKind = "Question"
	NeedKindWaitsForYou          NeedKind = "Conversation waits for you"
	NeedKindInConversation       NeedKind = "In conversation"
	NeedKindRuling               NeedKind = "Ruling"
	NeedKindHumanNeeded          NeedKind = "Human-needed"
	NeedKindAssignedToYou        NeedKind = "Assigned to you"
)

// verdict is a row's words for its standing.
type verdict struct {
	rule   standing.Rule
	group  Group
	signal string
	note   string
	line3  []Ref
}

// askAnswer is what makes a row an ask, the words its signal reads, and the
// kind of need it is.
type askAnswer struct {
	kind  Ask
	words string
	need  NeedKind
	// review and running are, for a ruling, the open conversation that reviews
	// its epic and its epic's evaluation while the city runs it, the beads
	// that can carry it (rulingAsk, foldRulings).
	review, running string
}

// Words the board writes that another document already gives.
const (
	signalUnread = "unread"
	// docs/epics.md, "How a Delivery ends", gives a landed Delivery's row.
	signalLandedDelivery = "landed — waits for its Epic Checkpoint"
	signalNeedsRuling    = "Needs a ruling"
	// skills/portfolio-sync/SKILL.md, section 3, gives an epic whose
	// evaluation runs the same words at the po's sync.
	signalEvaluationRunning = "Evaluation running"
)

// conversationKind is whether a conversation waits in the operator's queue or a
// sitting holds it, read off its assignee as conversation.IsAssignee reads one.
func conversationKind(assignee string) NeedKind {
	if strings.TrimSpace(assignee) == "human" {
		return NeedKindWaitsForYou
	}
	return NeedKindInConversation
}

// conversationAsk is a conversation's ask. One whose sitting stays in it names
// what its stay waits on (standing.AskConversation), and such a conversation
// waits for you whatever its assignee, since its sitting has handed back to you
// since the stay began and holds no conversation with you now. Any other reads
// its kind off its assignee.
func conversationAsk(assignee string, a standing.Answer) *askAnswer {
	need := conversationKind(assignee)
	if len(a.Names) > 0 {
		need = NeedKindWaitsForYou
	}
	return &askAnswer{kind: AskConversation, words: string(need), need: need}
}

// conversationWords is what a conversation's row says: its kind, in words.
func conversationWords(assignee string) string { return string(conversationKind(assignee)) }

// askWords is a row's ask in the board's words, nil for a row that is no ask.
func (bt *built) askWords(id string, a standing.Answer) *askAnswer {
	if a.Rule != standing.RuleAsk {
		return nil
	}
	ix := bt.ix
	b := ix.beads[id]
	switch a.Ask {
	case standing.AskQuestion:
		conv := ix.answeredBy[id]
		return questionAsk(conv, ix.beads[conv].Assignee)
	case standing.AskConversation:
		return conversationAsk(b.Assignee, a)
	case standing.AskPullRequest:
		st := ""
		if p := ix.g.reading.PullRequest(id); p != nil {
			st = string(p.State())
		}
		need := NeedKindPullRequestReview
		if st == string(prstatus.NeedsAttention) {
			need = NeedKindPullRequestAttention
		}
		return &askAnswer{kind: AskPullRequest, words: st, need: need}
	case standing.AskHumanNeeded:
		return &askAnswer{kind: AskHumanNeeded, words: string(AskHumanNeeded), need: NeedKindHumanNeeded}
	case standing.AskAssignedToYou:
		return &askAnswer{kind: AskAssignedToYou, words: string(AskAssignedToYou), need: NeedKindAssignedToYou}
	case standing.AskRuling:
		return bt.rulingAsk(id)
	}
	return nil
}

// rulingAsk is a ruling's ask: what it waits for, or what carries it, the
// open conversation that reviews its epic or its epic's evaluation while the
// city runs it, which foldRulings reads. The sweep reads an evaluation as
// running only while its own row is in the queued group (epic.StateRunning),
// so an evaluation that stalls or fails carries the ruling no longer. The row
// reads the review's words, as the review's own row reads them when it is an
// ask, or else "Evaluation running", with that bead as its note.
func (bt *built) rulingAsk(id string) *askAnswer {
	ix := bt.ix
	a := &askAnswer{kind: AskRuling, words: signalNeedsRuling, need: NeedKindRuling}
	if ix.kinds[id] == KindDelivery {
		a.words = signalLandedDelivery
	}
	if ev, ok := ix.g.evaluations[id]; ok && ev.State == epic.StateRunning {
		a.words, a.running = signalEvaluationRunning, ev.Evaluation
	}
	if c := ix.reviewOf(id); c != "" {
		assignee := ix.beads[c].Assignee
		a.words, a.review = conversationWords(assignee), c
		if ca, ok := ix.g.reading.Answer(c); ok && ca.Rule == standing.RuleAsk && ca.Ask == standing.AskConversation {
			a.words = conversationAsk(assignee, ca).words
		}
	}
	return a
}

// note is the bead that carries a ruling, which the row's note names: its
// review, or else its running evaluation.
func (a *askAnswer) note() string { return cmp.Or(a.review, a.running) }

// questionAsk is a question's ask: "Question", or its conversation's words when
// one answers it, a conversation that replies to a gate or tracks a decision.
// It is in conversation once a sitting holds that conversation, and a question
// otherwise.
func questionAsk(answeredBy, assignee string) *askAnswer {
	if answeredBy == "" {
		return &askAnswer{kind: AskQuestion, words: string(AskQuestion), need: NeedKindQuestion}
	}
	a := &askAnswer{kind: AskQuestion, words: conversationWords(assignee), need: NeedKindQuestion}
	if conversationKind(assignee) == NeedKindInConversation {
		a.need = NeedKindInConversation
	}
	return a
}

// verdictOf is a row's words for its standing.
func (bt *built) verdictOf(id string, a standing.Answer) verdict {
	b := bt.ix.beads[id]
	v := verdict{rule: a.Rule, group: groupOf(a.Group)}
	h, _ := bt.ix.g.reading.Holds(id)
	waitRefs := refsOf(h.Waits)
	switch a.Rule {
	case standing.RuleClosed:
		v.signal, v.note = "Closed", b.WorkOutcome
	case standing.RuleUnread:
		v.signal = signalUnread
	case standing.RuleAsk:
		if ask := bt.asks[id]; ask != nil {
			v.signal, v.note = ask.words, ask.note()
		}
	case standing.RuleOwnWait:
		v.signal = ownWaitWords(a.Owed, waitRefs)
		if ask := bt.asks[a.Owed.ID]; ask != nil && ask.kind == AskConversation {
			v.signal = ask.words
		}
	case standing.RuleFurtherAlong:
		first := a.Names[0]
		v.line3 = []Ref{{ID: first.ID, Title: first.Title}}
		v.signal = "Waits on " + first.ID
		if len(waitRefs) > 0 {
			v.signal = "Waits on " + joinIDs(waitRefs)
		}
	case standing.RuleParked:
		v.signal, v.note = "Held by a gate", a.Names[0].Title
	case standing.RuleStatus:
		v.signal = status(b)
		if v.signal == "deferred" {
			v.signal = "Deferred"
		}
	case standing.RuleStaying:
		v.signal = "Waits on " + joinIDs(waitRefs)
	case standing.RuleAnswers:
		v.signal = conversationWords(b.Assignee)
	case standing.RuleInFlight:
		if p := bt.ix.g.reading.PullRequest(id); p != nil && b.PRNumber != "" {
			v.signal, v.note = "Pull request #"+b.PRNumber, stateWords(pullRequestOf(b, p, bt.ix.beads))
		} else {
			v.signal, v.note = "In flight", b.Assignee
		}
	case standing.RuleScheduled:
		v.signal = "Queued"
		if h.Status != waits.Clear {
			v.signal = "Waits on " + joinIDs(waitRefs)
		}
	case standing.RuleNotScheduled:
		v.signal = "Not scheduled"
	case standing.RuleOutside:
		v.signal = "Waits outside the city"
	case standing.RuleForProductOwner:
		v.signal = "Waits for the Product Owner"
	case standing.RuleNotReady:
		v.signal = "Not ready"
		if len(waitRefs) > 0 {
			v.signal = "Waits on " + joinIDs(waitRefs)
		}
	}
	return v
}

// ownWaitWords is the words of a row a gate or a bead a person owes holds
// through one of its own waits.
func ownWaitWords(o *person.Blocker, waitRefs []Ref) string {
	switch {
	case person.IsHumanGate(o.IssueType, o.AwaitType):
		return "Waits on your answer"
	case conversation.IsCandidate(strings.ToLower(o.IssueType), o.Assignee, o.ID):
		return conversationWords(o.Assignee)
	case strings.EqualFold(strings.TrimSpace(o.IssueType), "decision"):
		return "Waits on your answer"
	}
	return "Waits on " + joinIDs(waitRefs)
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

func joinIDs(refs []Ref) string {
	ids := make([]string, len(refs))
	for i, r := range refs {
		ids[i] = r.ID
	}
	return strings.Join(ids, ", ")
}

// pullRequestOf is a bead's pull request in the pack's words, nil when it
// records none: while it reads waiting-on-pr, with each open pull request that
// holds it, by the number and the link its bead among beads records.
func pullRequestOf(b bead, p *standing.PR, beads map[string]bead) *PullRequest {
	n := b.PRNumber
	if n == "" {
		return nil
	}
	out := &PullRequest{Number: n, URL: b.PRURL}
	if p != nil {
		st := p.State()
		out.State = string(st)
		for _, h := range p.Held() {
			out.Held = append(out.Held, string(h))
		}
		if st == prstatus.WaitingOnPR {
			for _, w := range p.WaitingOn() {
				far := beads[w.ID]
				out.WaitingOn = append(out.WaitingOn, PullRequestRef{ID: w.ID, Number: far.PRNumber, URL: far.PRURL})
			}
		}
	}
	return out
}

// stateWords is where a pull request stands in the board's words: "waiting on
// #<m>" naming each pull request that holds it while it reads waiting-on-pr, by
// its bead where its bead records no number, and its status otherwise.
func stateWords(p *PullRequest) string {
	switch {
	case p == nil:
		return ""
	case len(p.WaitingOn) == 0:
		return p.State
	}
	var names []string
	for _, w := range p.WaitingOn {
		if w.Number != "" {
			names = append(names, "#"+w.Number)
		} else {
			names = append(names, w.ID)
		}
	}
	return "waiting on " + strings.Join(names, ", ")
}

// reasonsOf is what holds a pull request, in the pack's words.
func reasonsOf(p *standing.PR) []Reason {
	if p == nil {
		return nil
	}
	var out []Reason
	for _, r := range p.Reasons() {
		out = append(out, Reason{Held: string(r.Held), ID: r.ID, Title: r.Title})
	}
	return out
}
