package epic

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/conversation"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/beadlock"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/listing"
	"github.com/zookanalytics/gc-toolkit/services/gctk/place"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing"
)

// An epic's evaluation is a task that tracks the epic and runs the checklist
// of the evaluation's skill on mol-polecat-report, in the rig's evaluation pool.
// The task is the record that the epic was evaluated: an open one is an
// evaluation under way, and one closed after the epic's last close is an
// evaluation since that close, whose close reason is its proposed ruling.
const (
	// EvaluationKind is an evaluation's task_kind, and the label beside it
	// (lifecycle/lifecycle.toml, task_kind).
	EvaluationKind = "epic-evaluation"
	// evaluationSkill is the skill an evaluation follows, as the city lists it.
	evaluationSkill = "gc-toolkit.epic-evaluation"
	// evaluationFormula is the formula an evaluation runs on.
	evaluationFormula = "mol-polecat-report"
	// evaluationPool is the agent whose rig pool runs an evaluation: the
	// polecat pool on the city's top model (agents/polecat-top/agent.toml),
	// so an evaluation runs on that model and other work keeps its own.
	evaluationPool = "polecat-top"
)

var taskKindKey = ledger.ReadOnly("task_kind", ledger.String,
	"An epic's evaluation is a task whose task_kind is epic-evaluation, with a tracks edge onto its epic: gctk epic "+
		"evaluate writes both in the create that files it, and reads every evaluation of the rig's epics by the key.")

// State is where an epic that waits for a ruling stands with its evaluation.
type State string

const (
	// StateEvaluated: an evaluation closed after the epic's last close, later
	// than any ruling since, and its close reason is the proposed ruling.
	StateEvaluated State = "evaluated"
	// StateRunning: an open evaluation the city carries, in flight or sent.
	StateRunning State = "running"
	// StateUnsent: an open evaluation nothing sends and nothing holds, such as
	// one whose sling failed after its create. A pass sends it.
	StateUnsent State = "unsent"
	// StateStalled: an open evaluation that something holds, or that the
	// city does not carry for another reason, which Why names.
	StateStalled State = "stalled"
	// StateRuled: a ruling recorded after the epic's last close, later than
	// any evaluation since.
	StateRuled State = "ruled"
	// StateParked: a park holds the epic, or each of its Deliveries that waits
	// for the ruling.
	StateParked State = "parked"
	// StateConversation: an open conversation is on the epic, one of its
	// Deliveries or one of its members.
	StateConversation State = "conversation"
	// StateDue: none of the above. A pass files the epic's evaluation and
	// sends it.
	StateDue State = "due"
	// StateUnread: a time the rule compares did not read, so whether the epic
	// is due is not known, and a pass does nothing for it.
	StateUnread State = "unread"
)

// Outcome is what a pass did for an epic.
type Outcome string

const (
	// Filed: the pass filed the epic's evaluation and sent it.
	Filed Outcome = "filed"
	// Sent: the pass sent the epic's unsent evaluation.
	Sent Outcome = "sent"
	// Left: less of the pass's deadline was left than its slowest act took,
	// so the next pass takes the epic.
	Left Outcome = "left"
	// Failed: a write failed, which Why names. The next pass takes the epic
	// again.
	Failed Outcome = "failed"
)

// Reading is where one epic that waits for the operator's ruling stands with
// its evaluation, and what a pass did about it.
type Reading struct {
	Epic  string `json:"epic"`
	Title string `json:"title"`
	// Rows are the beads the shared reader gives the ruling ask: the epic
	// itself, or each of its Deliveries that landed.
	Rows  []string `json:"rows"`
	State State    `json:"state"`
	// Why says what holds an epic that is not due, or what did not read.
	Why string `json:"why,omitempty"`
	// Evaluation is the evaluation the state or the pass names: the open
	// one, the one closed since the last close, or the one the pass filed.
	Evaluation string `json:"evaluation,omitempty"`
	// Proposal is an evaluated epic's proposed ruling, its evaluation's close
	// reason.
	Proposal string `json:"proposal,omitempty"`
	// LastClose is the latest close of a bead under the epic, its Deliveries'
	// members included.
	LastClose string `json:"last_close,omitempty"`
	// Outcome is what the pass did, empty for a read that acts on nothing.
	Outcome Outcome `json:"outcome,omitempty"`
}

// Evaluations is the epic domain's evaluation of one rig's epics: which wait
// for the operator's ruling, where each one's evaluation stands, and the pass
// that files and sends each evaluation due.
type Evaluations struct {
	// Ledger reads and writes the rig's store.
	Ledger *ledger.Ledger
	// Runtime is Gas City, which a pass reads the roster from and slings
	// each evaluation through.
	Runtime gascity.Runtime
	// Rig is the rig whose store the ledger reads and whose pool runs the
	// evaluations.
	Rig string
	// Locks is the directory the rig's evaluation lock lives in, the city's
	// .gc/runtime/packs/gc-toolkit (arm.LockDir). A dry run takes no lock.
	Locks string
	// Now is the clock a pass keeps its deadline by, time.Now when nil.
	Now func() time.Time
}

// lockPrefix names the rig's evaluation lock, epic-evaluation-<rig>.lock in
// Locks, taken through beadlock.
const lockPrefix = "epic-evaluation"

// ErrNoRig is a pass in no rig: it has no pool to send an evaluation to.
var ErrNoRig = errors.New("GC_RIG names no rig, so an evaluation has no pool to go to")

func (e *Evaluations) now() time.Time {
	if e.Now != nil {
		return e.Now()
	}
	return time.Now()
}

// Read reads where each epic of the rig that waits for the operator's ruling
// stands with its evaluation, longest waiting first, and writes nothing.
//
// It reads the rig's live beads once through a listing, and asks the shared
// reader the helm board asks (standing) about every live epic and Delivery and
// every open evaluation, so the two agree on which rows wait for a ruling and
// which a park holds. An epic waits for one when the reader gives it, or one of
// its Deliveries, the ruling ask, and a Delivery's row stands for the epic
// above it, the bead a review rules on. Once one does, it reads every
// evaluation, closed ones among them, and the closed members under each such
// epic and each of its Deliveries. A read that fails returns its error and no
// reading.
func (e *Evaluations) Read() ([]Reading, error) {
	ls, err := listing.Over(e.Ledger)
	if err != nil {
		return nil, fmt.Errorf("the rig's beads did not read: %w", err)
	}
	w, asked, err := newWorld(ls)
	if err != nil {
		return nil, err
	}
	reading, err := standing.Read(asked, ls)
	if err != nil {
		return nil, fmt.Errorf("the shared reader did not read the rig's epics: %w", err)
	}
	return w.judgeAll(ls, reading, asked)
}

// Over reads where each epic that waits for the operator's ruling stands with
// its evaluation, as Read does, over a listing of the rig's store and the
// shared reader's answers over it that the caller holds, such as the helm
// board's read, which asks the reader about every row. So the board shows the
// answer the sweep acts on, from its own read of each bead. reading must answer
// every live epic and every open evaluation ls lists, and an error names the
// first it does not. It reads the store only once a row waits for a ruling,
// and it writes nothing.
func Over(ls *listing.Listing, reading *standing.Reading) ([]Reading, error) {
	w, asked, err := newWorld(ls)
	if err != nil {
		return nil, err
	}
	for _, id := range asked {
		if _, ok := reading.Answer(id); !ok {
			return nil, fmt.Errorf("the shared reader was not asked about %s, and the epics' evaluations are read from its answer for every live epic and open evaluation", id)
		}
	}
	return w.judgeAll(ls, reading, asked)
}

// world is one read of the rig's store: the live beads, the shared reader's
// answers, the members under each epic that waits for a ruling, and the
// evaluations.
type world struct {
	beads map[string]listing.Bead
	// children is the live beads whose parent-child edge names each bead, by
	// id.
	children map[string][]string
	reading  *standing.Reading
	// rows is each epic's rows that read the ruling ask.
	rows map[string][]string
	// nodes is each epic's walk: the epic and each Delivery beneath it,
	// through Deliveries.
	nodes map[string][]string
	// closed is each epic's closed members at any node, each once.
	closed map[string][]listing.Bead
	// evaluations is each epic's evaluations, by the tracks edge each
	// carries, and isEvaluation every evaluation's id.
	evaluations  map[string][]*ledger.Record
	isEvaluation map[string]bool
}

// newWorld lists the live beads ls read, with their children, and the open
// evaluations among them, which the listing's rows answer with no read of the
// store. It returns the beads the shared reader is asked about: every live
// epic and Delivery, and every open evaluation.
func newWorld(ls *listing.Listing) (*world, []string, error) {
	w := &world{beads: map[string]listing.Bead{}, children: map[string][]string{}, rows: map[string][]string{}, nodes: map[string][]string{},
		closed: map[string][]listing.Bead{}, evaluations: map[string][]*ledger.Record{}, isEvaluation: map[string]bool{}}
	var asked []string
	for _, b := range ls.Live() {
		w.beads[b.ID] = b
		for _, p := range parentsOf(b) {
			w.children[p] = append(w.children[p], b.ID)
		}
		if strings.EqualFold(b.IssueType, "epic") && standing.Stands(b.Standing()) {
			asked = append(asked, b.ID)
		}
	}
	for _, c := range w.children {
		slices.Sort(c)
	}
	open, err := ls.Select(ledger.Matching(taskKindKey, EvaluationKind))
	if err != nil {
		return nil, nil, fmt.Errorf("the open evaluations did not read: %w", err)
	}
	for _, r := range open {
		w.isEvaluation[r.ID] = true
		asked = append(asked, r.ID)
	}
	return w, asked, nil
}

// judgeAll takes the shared reader's answers for the beads asked, finds each
// epic that waits for a ruling by them, and judges each, longest waiting
// first. Only once one waits does it read every evaluation, closed ones among
// them, and the closed members under each such epic.
func (w *world) judgeAll(ls *listing.Listing, reading *standing.Reading, asked []string) ([]Reading, error) {
	w.reading = reading
	for _, id := range asked {
		k := reading.Kind(id)
		a, ok := reading.Answer(id)
		if !ok || a.Ask != standing.AskRuling || (k != standing.KindEpic && k != standing.KindDelivery) {
			continue
		}
		if epic := RuledOn(id, w.beads, reading); epic != "" {
			w.rows[epic] = append(w.rows[epic], id)
		}
	}
	if len(w.rows) == 0 {
		return []Reading{}, nil
	}
	evals, err := ls.Select(ledger.Matching(taskKindKey, EvaluationKind).WithClosed())
	if err != nil {
		return nil, fmt.Errorf("the evaluations did not read: %w", err)
	}
	for _, r := range evals {
		w.isEvaluation[r.ID] = true
		edges, err := r.Edges()
		if err != nil {
			return nil, fmt.Errorf("the edges of evaluation %s did not decode: %w", r.ID, err)
		}
		for _, edge := range edges {
			if edge.Type == "tracks" {
				w.evaluations[edge.ID] = append(w.evaluations[edge.ID], r)
			}
		}
	}
	if err := w.readMembers(ls); err != nil {
		return nil, err
	}
	return w.readings(), nil
}

// RuledOn is the epic that a ruling asked of a bead, or a review held on it,
// rules on: the bead itself when the reader reads it as an epic, and for a
// Delivery the nearest bead above it that the reader reads as an epic, through
// the parent-child edges of the beads by id, the nearest by the fewest edges
// and then by id. It is "" for any other bead, and for a Delivery with no such
// bead above it. The sweep files a ruling row's evaluation on that epic, and
// the helm board gives a ruling row the reviews held on it.
func RuledOn(id string, beads map[string]listing.Bead, reading *standing.Reading) string {
	switch reading.Kind(id) {
	case standing.KindEpic:
		return id
	case standing.KindDelivery:
	default:
		return ""
	}
	seen := map[string]bool{id: true}
	for next := parentsOf(beads[id]); len(next) > 0; {
		slices.Sort(next)
		var more []string
		for _, cur := range next {
			if seen[cur] {
				continue
			}
			seen[cur] = true
			if reading.Kind(cur) == standing.KindEpic {
				return cur
			}
			more = append(more, parentsOf(beads[cur])...)
		}
		next = more
	}
	return ""
}

// readMembers walks each epic that waits for a ruling down through its
// Deliveries, live and closed, and keeps the closed members at each node, as
// the board reads the closed members of each epic and of each closed epic
// beneath one. The walk stops at a member that is an epic of its own, one
// with a hypothesis, which has its own evaluation. Each epic walks its own
// beads, because a bead with parent-child edges into two epics' walks belongs
// to both, and its close counts under each.
func (w *world) readMembers(ls *listing.Listing) error {
	for _, epic := range sortedKeys(w.rows) {
		kept := map[string]bool{}
		for next := w.node(epic, epic); len(next) > 0; {
			rows, err := ls.ClosedUnder(next)
			if err != nil {
				return fmt.Errorf("the closed members of epic %s did not read: %w", epic, err)
			}
			next = nil
			for _, b := range rows {
				if kept[b.ID] {
					continue
				}
				kept[b.ID] = true
				w.closed[epic] = append(w.closed[epic], b)
				if isDeliveryBead(b) {
					next = append(next, w.node(b.ID, epic)...)
				}
			}
		}
	}
	return nil
}

// node adds id to epic's walk, with each live Delivery beneath it, through
// live Deliveries, and returns the nodes it added.
func (w *world) node(id, epic string) []string {
	var added []string
	for next := []string{id}; len(next) > 0; {
		var more []string
		for _, cur := range next {
			if slices.Contains(w.nodes[epic], cur) {
				continue
			}
			w.nodes[epic] = append(w.nodes[epic], cur)
			added = append(added, cur)
			for _, c := range w.children[cur] {
				if isDeliveryBead(w.beads[c]) {
					more = append(more, c)
				}
			}
		}
		next = more
	}
	return added
}

// readings is where each epic that waits for a ruling stands, longest waiting
// first.
func (w *world) readings() []Reading {
	out := make([]Reading, 0, len(w.rows))
	for _, epic := range sortedKeys(w.rows) {
		rows := w.rows[epic]
		slices.Sort(rows)
		out = append(out, w.judge(epic, rows))
	}
	slices.SortFunc(out, func(a, b Reading) int {
		return cmp.Or(cmp.Compare(a.LastClose, b.LastClose), cmp.Compare(a.Epic, b.Epic))
	})
	return out
}

// judge is where epic stands, by the first of these that holds: an open
// evaluation, which is running, unsent or stalled; an evaluation or a ruling
// since the last close, the later of the two; a park on every row; an open
// conversation on the epic, a Delivery or a member; and otherwise due.
func (w *world) judge(epic string, rows []string) Reading {
	r := Reading{Epic: epic, Title: w.beads[epic].Title, Rows: rows}
	last, why := w.lastClose(epic)
	if why != "" {
		r.State, r.Why = StateUnread, why
		return r
	}
	r.LastClose = last.UTC().Format(time.RFC3339)
	if open := w.openEvaluation(epic); open != "" {
		r.Evaluation = open
		a, _ := w.reading.Answer(open)
		switch {
		case a.Group == standing.GroupQueued:
			r.State = StateRunning
		case a.Rule == standing.RuleNotScheduled:
			r.State, r.Why = StateUnsent, "nothing sends the open evaluation "+open+" and nothing holds it"
		default:
			r.State, r.Why = StateStalled, "the open evaluation "+open+" is not carried: "+answerWords(a)
		}
		return r
	}
	evaluated, at, reason, why := w.evaluatedSince(epic, last)
	if why != "" {
		r.State, r.Why = StateUnread, why
		return r
	}
	ruledAt, why := w.ruledSince(epic, last)
	if why != "" {
		r.State, r.Why = StateUnread, why
		return r
	}
	switch {
	case !ruledAt.IsZero() && (evaluated == "" || ruledAt.After(at)):
		b := w.beads[epic]
		r.State, r.Why = StateRuled, fmt.Sprintf("ruled %s at %s, after its last close", b.Epic.Ruling, b.Epic.RulingAt)
		return r
	case evaluated != "":
		r.State, r.Evaluation, r.Proposal = StateEvaluated, evaluated, reason
		return r
	}
	if park := w.park(rows); park != "" {
		r.State, r.Why = StateParked, park
		return r
	}
	if on := w.conversations(epic); len(on) > 0 {
		r.State, r.Why = StateConversation, "an open conversation is on it: "+strings.Join(on, "; ")
		return r
	}
	r.State = StateDue
	return r
}

// lastClose is the latest close among epic's closed members, and why it did
// not read when one member's close time does not.
func (w *world) lastClose(epic string) (time.Time, string) {
	var last time.Time
	for _, b := range w.closed[epic] {
		at, err := time.Parse(time.RFC3339, b.ClosedAt)
		if err != nil {
			return time.Time{}, fmt.Sprintf("the close time of %s, %q, does not read", b.ID, b.ClosedAt)
		}
		if at.After(last) {
			last = at
		}
	}
	return last, ""
}

// openEvaluation is epic's open evaluation, the first by id when it has
// several, "" when it has none.
func (w *world) openEvaluation(epic string) string {
	var open []string
	for _, r := range w.evaluations[epic] {
		if r.Status() != "closed" {
			open = append(open, r.ID)
		}
	}
	slices.Sort(open)
	if len(open) == 0 {
		return ""
	}
	return open[0]
}

// evaluatedSince is epic's latest evaluation closed after last, with its
// close time and its close reason, "" when none closed after it, and why it
// did not read when one evaluation's close time does not.
func (w *world) evaluatedSince(epic string, last time.Time) (id string, at time.Time, reason, why string) {
	for _, r := range w.evaluations[epic] {
		if r.Status() != "closed" {
			continue
		}
		closed, err := time.Parse(time.RFC3339, r.ClosedAt())
		if err != nil {
			return "", time.Time{}, "", fmt.Sprintf("the close time of evaluation %s, %q, does not read", r.ID, r.ClosedAt())
		}
		if closed.After(last) && (id == "" || closed.After(at)) {
			id, at, reason = r.ID, closed, r.CloseReason()
		}
	}
	return id, at, reason, ""
}

// ruledSince is the time of the ruling recorded on epic when it came after
// last, zero when none did, and why it did not read when the recorded time
// does not.
func (w *world) ruledSince(epic string, last time.Time) (time.Time, string) {
	text := w.beads[epic].Epic.RulingAt
	if text == "" {
		return time.Time{}, ""
	}
	at, err := time.Parse(time.RFC3339, text)
	if err != nil {
		return time.Time{}, fmt.Sprintf("the time of its last ruling, %q, does not read", text)
	}
	if !at.After(last) {
		return time.Time{}, ""
	}
	return at, ""
}

// park is the park that holds every row, in words, "" when a row no park
// holds waits for the ruling. A park holds a row when the reader finds one on
// the row or on a bead above it, as the board reads a parked row.
func (w *world) park(rows []string) string {
	var parks []string
	for _, row := range rows {
		ref, ok := w.parkOn(row)
		if !ok {
			return ""
		}
		parks = append(parks, fmt.Sprintf("%s parks %s (%s)", ref.ID, row, ref.Title))
	}
	return strings.Join(parks, "; ")
}

func (w *world) parkOn(id string) (standing.Ref, bool) {
	seen := map[string]bool{}
	for next := []string{id}; len(next) > 0; {
		var more []string
		for _, cur := range next {
			if seen[cur] {
				continue
			}
			seen[cur] = true
			if ref, ok := w.reading.Parked(cur); ok {
				return ref, true
			}
			more = append(more, parentsOf(w.beads[cur])...)
		}
		slices.Sort(more)
		next = more
	}
	return standing.Ref{}, false
}

// conversations are the open conversations on epic, in words: each that
// tracks the epic, one of its Deliveries or one of its members, each that
// stays on one of them by the blocks edge a stay writes onto each bead it
// sent, and each that answers a question that holds one of them, the open
// human gate it replies to or the decision it tracks.
func (w *world) conversations(epic string) []string {
	on := map[string]bool{}
	for _, n := range w.nodes[epic] {
		on[n] = true
		for _, c := range w.children[n] {
			on[c] = true
		}
	}
	for _, b := range w.closed[epic] {
		on[b.ID] = true
	}
	var out []string
	add := func(line string) {
		if !slices.Contains(out, line) {
			out = append(out, line)
		}
	}
	for _, id := range sortedKeys(w.beads) {
		b := w.beads[id]
		if w.isEvaluation[id] || w.reading.Kind(id) != standing.KindConversation || b.Status == "closed" {
			continue
		}
		subject, _, _ := conversation.Shape(conversationEdges(b))
		if on[subject] {
			add(fmt.Sprintf("%s tracks %s", id, subject))
		}
		for _, e := range b.Edges {
			if e.Type == "blocks" && on[e.ID] {
				add(fmt.Sprintf("%s stays on %s", id, e.ID))
			}
		}
	}
	for _, id := range sortedKeys(on) {
		b, live := w.beads[id]
		if !live || b.Status == "closed" {
			continue
		}
		for _, e := range b.Edges {
			if c := w.reading.AnsweredBy(e.ID); e.Type == "blocks" && c != "" {
				add(fmt.Sprintf("%s answers %s, which holds %s", c, e.ID, id))
			}
		}
	}
	return out
}

// Sweep files the evaluation of each epic due and sends it to the rig's
// evaluation pool on mol-polecat-report, sends each unsent evaluation, and passes
// each epic that waits for a ruling to emit with what it came to, longest
// waiting first. It returns a summary line.
//
// It resolves the pool from the roster before its first write, so a roster
// that does not read, or a rig with no one evaluation pool, fails the pass before
// anything is filed. It starts no act once less of its deadline is left than
// its slowest act took, each figure taken in whole seconds as its upper bound,
// as the first reaction's sweep keeps its deadline, and the next pass takes
// the rest. A dry run reads, writes nothing, and passes each epic to emit with
// its state alone.
//
// A create and a sling are two writes. A create that fails may have filed the
// evaluation, and a sling that fails after a create leaves it open with
// nothing sending it, so in either case the next pass finds the evaluation and
// sends it. An evaluation follows nothing, with no parent and no anchor, so
// its priority is the one its filing gives it, and no settle runs before its
// sling (docs/steering.md, "Priority").
//
// A pass that writes takes the rig's evaluation lock without waiting before
// it reads the store, and holds it to its last write. Gas City's dispatcher
// keeps only the order's own passes apart, and a pass that gc order run or a
// caller starts passes no such gate. So of passes that overlap, the one that
// holds the lock reads, files and sends, and each other files and sends
// nothing, and the read made under the lock finds each evaluation an earlier
// holder filed. The pass is the one pack writer of an evaluation, so every
// writer of one takes that lock. The kernel releases it when its holder ends,
// however it ends, and the gc sling the holder runs does not carry it.
func (e *Evaluations) Sweep(dryRun bool, deadline time.Duration, emit func(Reading)) (string, error) {
	start := e.now()
	if e.Rig == "" && !dryRun {
		return "", ErrNoRig
	}
	if !dryRun {
		release, holder, err := beadlock.Take(e.Locks, lockPrefix, e.Rig, os.Getpid())
		if err != nil {
			return "", fmt.Errorf("rig %s's evaluation lock could not be taken (%v). The pass files and sends nothing", e.Rig, err)
		}
		if release == nil {
			return fmt.Sprintf("another pass holds rig %s's evaluation lock (%s), so that pass files and sends what is due, and this one filed and sent nothing", e.Rig, holder), nil
		}
		defer release()
	}
	readings, err := e.Read()
	if err != nil {
		return "", err
	}
	due, unsent := 0, 0
	for _, r := range readings {
		switch r.State {
		case StateDue:
			due++
		case StateUnsent:
			unsent++
		}
	}
	if dryRun {
		for _, r := range readings {
			emit(r)
		}
		return fmt.Sprintf("%d epic(s) wait for a ruling: %d due an evaluation and %d with one unsent; --dry-run filed and sent none", len(readings), due, unsent), nil
	}
	var pool string
	if due+unsent > 0 {
		if pool, err = place.Pool(e.Runtime, e.Rig, evaluationPool); err != nil {
			return "", fmt.Errorf("rig %s's evaluation pool, %s, is not known (%v). The pass files and sends nothing, and reads the roster again on its next run", e.Rig, evaluationPool, err)
		}
	}
	filed, sent, left, failed := 0, 0, 0, 0
	limit, slowest := int(deadline/time.Second), 0
	for _, r := range readings {
		if r.State != StateDue && r.State != StateUnsent {
			emit(r)
			continue
		}
		if limit-upper(e.now().Sub(start)) < slowest {
			left++
			r.Outcome = Left
			emit(r)
			continue
		}
		t0 := e.now()
		if r.State == StateDue {
			r = e.file(r, pool)
		} else {
			r = e.send(r, pool)
		}
		slowest = max(slowest, upper(e.now().Sub(t0)))
		switch r.Outcome {
		case Filed:
			filed++
		case Sent:
			sent++
		default:
			failed++
		}
		emit(r)
	}
	summary := fmt.Sprintf("%d epic(s) wait for a ruling: filed and sent %d evaluation(s), sent %d unsent", len(readings), filed, sent)
	if failed > 0 {
		summary += fmt.Sprintf(", %d failed", failed)
	}
	if left > 0 {
		summary += fmt.Sprintf("; %d left for the next pass, since less of the pass's %ds (%s) was left than its slowest act took", left, limit, DeadlineVar)
	}
	return summary, nil
}

// file files r's evaluation and sends it.
func (e *Evaluations) file(r Reading, pool string) Reading {
	f := e.Ledger.File(EvaluationTitle(r.Epic, r.Title), "task")
	f.Kind(EvaluationKind)
	f.Tracks(r.Epic)
	f.Description(EvaluationBrief(r.Epic))
	id, err := e.Ledger.Create(f)
	if err != nil {
		r.Outcome, r.Why = Failed, fmt.Sprintf("the evaluation's create failed (%v); the next pass finds it if it landed, and files it otherwise", err)
		return r
	}
	r.Evaluation = id
	if why := e.sling(id, pool); why != "" {
		r.Outcome, r.Why = Failed, fmt.Sprintf("filed %s, and %s; the next pass sends it", id, why)
		return r
	}
	r.Outcome = Filed
	return r
}

// send sends r's unsent evaluation.
func (e *Evaluations) send(r Reading, pool string) Reading {
	if why := e.sling(r.Evaluation, pool); why != "" {
		r.Outcome, r.Why = Failed, why+"; the next pass sends it again"
		return r
	}
	r.Outcome = Sent
	return r
}

// sling slings evaluation to pool on mol-polecat-report, and says why it
// failed, "" when it was sent. A sling gc refuses because a live workflow
// already works the evaluation has sent it.
func (e *Evaluations) sling(evaluation, pool string) string {
	res := e.Runtime.Sling(gascity.Sling{Rig: e.Rig, Target: pool, Bead: evaluation, Formula: evaluationFormula})
	if res.Err == nil && (res.Code == 0 || res.Code == 3) {
		return ""
	}
	return fmt.Sprintf("its sling to %s failed: %s", pool, res.Failure())
}

// EvaluationTitle is the title of epic's evaluation, the epic's own title
// after it without the "Epic: " an epic's title starts with.
func EvaluationTitle(epic, title string) string {
	return "Evaluate epic " + epic + ": " + strings.TrimPrefix(title, "Epic: ")
}

// EvaluationBrief is the description of epic's evaluation, which names the
// epic and the evaluation's skill and nothing else. The skill holds every
// check and the rule that an evaluation changes nothing else, so every
// evaluation asks for the same reads.
func EvaluationBrief(epic string) string {
	return "Evaluate epic " + epic + " by the " + evaluationSkill + " skill."
}

// DeadlineVar is the variable that names a pass's deadline, and
// DeadlineDefault the deadline when it names none, the timeout of the order
// that runs the pass (orders/epic-evaluation.toml).
const (
	DeadlineVar     = "GC_EPIC_EVALUATION_TIMEOUT"
	DeadlineDefault = "300s"
)

// Deadline reads a pass's deadline as Gas City reads an order's timeout, a
// Go duration such as 300s or 5m, which must be above zero.
func Deadline(text string) (time.Duration, error) {
	d, err := time.ParseDuration(text)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("%s must be a duration above zero, such as 300s or 5m (got %q)", DeadlineVar, text)
	}
	return d, nil
}

// upper is d in whole seconds, rounded up past any part of a second, the
// upper bound the deadline takes each figure as.
func upper(d time.Duration) int { return int(d/time.Second) + 1 }

// answerWords is the shared reader's answer in words: its rule, and the beads
// it names.
func answerWords(a standing.Answer) string {
	words := string(a.Rule)
	if a.Rule == "" {
		words = "the shared reader did not answer for it"
	}
	var names []string
	for _, n := range a.Names {
		names = append(names, n.ID)
	}
	if len(names) > 0 {
		words += " (" + strings.Join(names, ", ") + ")"
	}
	if a.Why != "" {
		words += ": " + a.Why
	}
	return words
}

// isDeliveryBead reports whether a member is a Delivery the walk goes through:
// an epic with no hypothesis of its own. One with a hypothesis is an epic of
// its own.
func isDeliveryBead(b listing.Bead) bool {
	return strings.EqualFold(b.IssueType, "epic") && strings.TrimSpace(b.Epic.Hypothesis) == ""
}

func parentsOf(b listing.Bead) []string {
	var out []string
	for _, e := range b.Edges {
		if e.Type == "parent-child" {
			out = append(out, e.ID)
		}
	}
	return out
}

func conversationEdges(b listing.Bead) []conversation.Edge {
	out := make([]conversation.Edge, 0, len(b.Edges))
	for _, e := range b.Edges {
		out = append(out, conversation.Edge{Type: e.Type, DependsOnID: e.ID})
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
