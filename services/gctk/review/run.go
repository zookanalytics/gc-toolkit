package review

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// A review run judges one head of one PR: a workflow root attached to the bead
// that owns the PR, whose vars name that bead, the head and the target
// (Judges). Its loop is a checked template step, one iteration per head
// it judges. In each iteration triage picks the checks the head needs, one lane
// runs each, and rule-and-repair rules every finding and every ask it takes
// and makes the round's fixes as one push. When the run's account calls for one
// (converge.go), a fresh look then reads the whole review and sends it on or
// stops it for a person's answer.
//
// What the run judged is in its steps' outputs, which Gas City keeps on the
// run's beads: each step writes one JSON object as its gc.output_json before it
// closes, in the shapes below. The `review` field names the step that wrote it
// and `iteration` the loop iteration it ran in, the number the runtime counts
// iterations by, from 1. A step's output with no `review` field is not one of
// these and is not read.

// The steps whose outputs a run reads, as an output's `review` field names
// them.
const (
	OutputTriage = "triage"
	OutputLane   = "lane"
	OutputRepair = "repair"
	OutputLook   = "look"
)

// A lane's verdict.
const (
	VerdictApprove        = "approve"
	VerdictRequestChanges = "request-changes"
)

// A ruling of a finding or an ask, by the rule its source carries.
const (
	// RulingMustFix: it holds, and the round fixes it. The ruling names the
	// commit that fixes it, or says the round fixed it in the PR's title or
	// summary, which the bead that owns the PR records and the round's push
	// publishes, or both.
	RulingMustFix = "must-fix"
	// RulingDeclined: its source's own rule shows it does not hold, or does
	// not fix it, as a nit is answered and not fixed. The reason says which.
	RulingDeclined = "declined"
	// RulingDeferred: it holds, and its fix reaches outside the reviewed diff
	// for something the change did not promise, so it goes to a bead of its
	// own, armed to start once the PR lands.
	RulingDeferred = "deferred"
	// RulingAnswered: nothing is left to change, because the head already
	// carries its answer, such as an ask whose fix an earlier head carries or
	// whose check ran at this head.
	RulingAnswered = "answered"
	// RulingQuestion: only a person can answer it, so the round put it to one
	// through a human gate on the bead, which the ruling names.
	RulingQuestion = "question"
)

var rulings = []string{RulingMustFix, RulingDeclined, RulingDeferred, RulingAnswered, RulingQuestion}

// Triage is what the triage step writes: the head it judged, the checks it
// picked for that head, one lane bonded for each, and whether the change it
// judged is material.
type Triage struct {
	Review    string `json:"review"`
	Iteration int    `json:"iteration"`
	Head      string `json:"head"`
	Checks    []Pick `json:"checks"`
	Material  bool   `json:"material"`
}

// Pick is one check triage picked at its head, the item its fan-out bonds a
// lane for.
type Pick struct {
	Check string `json:"check"`
	Head  string `json:"head"`
}

// Lane is what a lane writes: its check, the head it reviewed, its verdict and
// its findings, and the verdict's note for the person who approves the merge,
// "" when the verdict needs nothing from them. A demo lane's verdict also
// carries its visual decision: none, or the modality the verdict rests on, and
// the costlier modality it stands in for when it is a fallback. Beside a
// modality it says where the PR carries the visual, the URL of the comment
// that delivered it, or what stopped the visual the PR does not carry, and it
// lists what the check covered and could not.
type Lane struct {
	Review             string    `json:"review"`
	Iteration          int       `json:"iteration"`
	Check              string    `json:"check"`
	Head               string    `json:"head"`
	Verdict            string    `json:"verdict"`
	Findings           []Finding `json:"findings"`
	NeedsYou           string    `json:"needs_you,omitempty"`
	Visual             string    `json:"visual,omitempty"`
	VisualFallbackFrom string    `json:"visual_fallback_from,omitempty"`
	VisualComment      string    `json:"visual_comment,omitempty"`
	VisualStoppedBy    string    `json:"visual_stopped_by,omitempty"`
	Covered            string    `json:"covered,omitempty"`
}

// Finding is one finding a lane raised, in the finding contract its check's
// method writes, with the id a ruling names it by, unique among its lane's
// findings.
type Finding struct {
	ID              string `json:"id"`
	Locus           string `json:"locus"`
	Message         string `json:"message"`
	Severity        string `json:"severity"`
	Category        string `json:"category"`
	FailureScenario string `json:"failure_scenario"`
	Verification    string `json:"verification,omitempty"`
}

// Repair is what rule-and-repair writes: the head it ruled at, a ruling for
// each finding and each ask it took, and the head its push made, "" when it
// pushed nothing. Look is the fresh look the round calls for, one item naming
// the head it judged or none, which the output check fills from the run's
// account and the step's fan-out bonds, so the round's own ruler never writes
// it.
type Repair struct {
	Review    string    `json:"review"`
	Iteration int       `json:"iteration"`
	Head      string    `json:"head"`
	Rulings   []Ruling  `json:"rulings"`
	Pushed    string    `json:"pushed,omitempty"`
	Look      []LookDue `json:"look"`
}

// LookDue is the fresh look a round calls for: the head the round judged.
type LookDue struct {
	Head string `json:"head"`
}

// Ruling is how the round ruled one finding, named by its lane's check and its
// id, or one ask, named by its bead: the ruling, its reason, the commit that
// fixes a must-fix point, whether the round fixed it in the PR's title or
// summary, and the gate a question went to. Settles is the gate of a question
// a person's post settles, which only the ruling of that post's ask names, and
// Moot says the post makes the question moot rather than answering it. The
// round's post closes that gate with the post as its answer. Restates names the
// finding of an earlier round of the run that a lane's finding raises again
// after the round that ruled it must-fix fixed it, so the finding has come
// back.
type Ruling struct {
	Check    string      `json:"check,omitempty"`
	Finding  string      `json:"finding,omitempty"`
	Ask      string      `json:"ask,omitempty"`
	Ruling   string      `json:"ruling"`
	Reason   string      `json:"reason,omitempty"`
	Commit   string      `json:"commit,omitempty"`
	Summary  bool        `json:"summary,omitempty"`
	Gate     string      `json:"gate,omitempty"`
	Settles  string      `json:"settles,omitempty"`
	Moot     bool        `json:"moot,omitempty"`
	Restates *FindingRef `json:"restates,omitempty"`
}

// FindingRef names one lane's finding in a round of the run: the iteration,
// the lane's check and the finding's id.
type FindingRef struct {
	Iteration int    `json:"iteration"`
	Check     string `json:"check"`
	Finding   string `json:"finding"`
}

// String is the finding as the account names it.
func (f FindingRef) String() string {
	return fmt.Sprintf("%s finding %s of round %d", f.Check, f.Finding, f.Iteration)
}

// The fresh look's verdict: the review goes on to its next round, or stops for
// a person's answer.
const (
	LookContinue = "continue"
	LookStop     = "stop"
)

// LookQuestionKey keys the human gate a fresh look that stops the review files
// on the bead that owns the PR. It is a question's key, so the gate reads as a
// ruling a person owes on the PR, and a person's post on the PR filed after it
// is ruled by the run it pours, which can settle it.
const LookQuestionKey = QuestionKey + "not-converging"

// Look is what a fresh look writes: the head its round judged, its verdict,
// its reading of why the findings keep coming, which says whether the trouble
// points to the PR's approach being wrong overall, and for a stop its
// recommendation and the one question it puts to a person. Rules names each
// commit, among the rules that changed on the PR's target, that the reading
// gives as the cause of the counts, which a look sends a run on by when the
// account forces a question. Gate is the question's gate, which the look's
// record files and fills in.
type Look struct {
	Review         string   `json:"review"`
	Iteration      int      `json:"iteration"`
	Head           string   `json:"head"`
	Verdict        string   `json:"verdict"`
	Reading        string   `json:"reading"`
	Recommendation string   `json:"recommendation,omitempty"`
	Question       string   `json:"question,omitempty"`
	Rules          []string `json:"rules,omitempty"`
	Gate           string   `json:"gate,omitempty"`
}

// QuestionKey opens the key of each human gate a review run puts a question to
// a person through, review-question-<slug>, on the bead that owns the PR.
const QuestionKey = "review-question-"

// Statement is the city's statement of the ruling as the PR shows it, what the
// head carries for the point it rules, where pushed is the head the round
// pushed, "" when it pushed nothing: a must-fix point's commit and the head
// that carries it, or that the PR's summary carries its fix, that any other
// point gets no change, and the gate a question went to. The ruling agent's
// reason is no part of it, so a place that shows the ruling can give the
// reason a line of its own, where the city's words never open its sentence.
func (r Ruling) Statement(pushed string) string {
	switch r.Ruling {
	case RulingMustFix:
		also := ""
		if r.Summary {
			also = ", and in the PR's summary"
		}
		switch {
		case r.Commit == "" && r.Summary:
			return "Fixed in the PR's summary."
		case pushed != "":
			return fmt.Sprintf("Fixed by `%s`, which `%s` carries%s.", short(r.Commit), short(pushed), also)
		default:
			return fmt.Sprintf("Fixed by `%s`%s.", short(r.Commit), also)
		}
	case RulingDeclined:
		return "Declined, and the head carries no change for it."
	case RulingDeferred:
		return "Deferred to work of its own once this PR lands."
	case RulingAnswered:
		return "Answered."
	case RulingQuestion:
		if r.Gate == "" {
			return "A question for you."
		}
		return fmt.Sprintf("Put to you through %s.", r.Gate)
	}
	return fmt.Sprintf("Ruled %s.", r.Ruling)
}

// ReasonLine is the ruling agent's reason as one line, as each place that shows
// the ruling prints it on a line of its own.
func (r Ruling) ReasonLine() string { return oneLine(r.Reason) }

// Subject is what the ruling rules, as the account names it.
func (r Ruling) Subject() string {
	if r.Ask != "" {
		return "ask " + r.Ask
	}
	return r.Check + " finding " + r.Finding
}

// subject is what a ruling rules, as the round's output, the pass rule and the
// head's comment match a ruling to it: an ask by its bead's id, or a lane's
// finding by the lane's check, whose name compares without case as a lane's
// check matches triage's pick, and by the finding's id exactly as the lane
// wrote it.
type subject struct{ ask, check, finding string }

func (r Ruling) subject() subject {
	if r.Ask != "" {
		return subject{ask: r.Ask}
	}
	return subject{check: strings.ToLower(r.Check), finding: r.Finding}
}

// rulesFinding reports whether the ruling rules the finding id of check's lane.
func (r Ruling) rulesFinding(check, id string) bool {
	return r.subject() == Ruling{Check: check, Finding: id}.subject()
}

// Run is a review run as the store holds it: its root, the vars it was poured
// with, the loop's bound among them (0 when the var does not read as a count),
// the control bead of its loop, and the outputs its steps wrote, by iteration.
// Broken names each output that names a step of the review and does not read
// as one, which the pass rule reads as not written.
type Run struct {
	Root, PRBead, Head, Target string
	MaxAttempts                int
	Loop                       *ledger.Record
	Iterations                 map[int]*Iteration
	Broken                     []string
}

// Iteration is what one iteration's steps wrote.
type Iteration struct {
	N      int
	Triage *Triage
	Lanes  []Lane
	Repair *Repair
	Look   *Look
}

// NotARun is the error of a bead that is neither a review run's root nor a
// bead poured under one.
type NotARun struct{ ID, Why string }

func (e *NotARun) Error() string { return e.ID + " is not a review run: " + e.Why }

// Judges reports whether root is the root of a review run that judges the PR
// bead owns: a workflow root whose pr_bead var names bead, the var ReadRun
// reads a run's PR from. It reads no formula's name, so a review run of any
// formula that takes the var is one.
func Judges(root *ledger.Record, bead string) bool {
	return root != nil && bead != "" && str(kindKey, root) == "workflow" && str(prBeadVar, root) == bead
}

// ReadRun reads the review run id names: its root, or any bead poured under
// it, such as the iteration its loop's check runs for. A read that fails
// returns the store's error.
func ReadRun(l *ledger.Ledger, id string) (*Run, error) {
	root, err := one(l, id)
	if err != nil {
		return nil, err
	}
	if up := str(rootBeadKey, root); up != "" && up != root.ID {
		if root, err = one(l, up); err != nil {
			return nil, err
		}
	}
	run := &Run{Root: root.ID, PRBead: str(prBeadVar, root), Head: str(headVar, root),
		Target: str(targetVar, root), Iterations: map[int]*Iteration{}}
	if n, err := strconv.Atoi(str(maxAttemptsVar, root)); err == nil && n > 0 {
		run.MaxAttempts = n
	}
	if run.PRBead == "" {
		return nil, &NotARun{ID: id, Why: fmt.Sprintf("its root %s names no pr_bead var", root.ID)}
	}
	members, err := l.Find(ledger.Matching(rootBeadKey, root.ID).WithClosed())
	if err != nil {
		return nil, err
	}
	slices.SortFunc(members, func(a, b *ledger.Record) int { return strings.Compare(a.ID, b.ID) })
	for _, m := range members {
		kind := str(kindKey, m)
		if strings.EqualFold(kind, "ralph") {
			if run.Loop != nil {
				return nil, &NotARun{ID: id, Why: fmt.Sprintf("its root %s has two loops, %s and %s", root.ID, run.Loop.ID, m.ID)}
			}
			run.Loop = m
		}
		if raw := str(outputKey, m); raw != "" && worked(kind) {
			if why := run.add(raw); why != "" {
				run.Broken = append(run.Broken, m.ID+": "+why)
			}
		}
	}
	return run, nil
}

// worked reports whether a bead of the gc.kind kind is a step a worker closes,
// whose output is that step's own: one that carries no kind, or reads task.
// Gas City copies an iteration's output onto the beads that settle it, the
// iteration's scope bead and, once its check passes, the loop's control bead,
// and a copy is no step's output.
func worked(kind string) bool { return kind == "" || strings.EqualFold(kind, "task") }

// one is the bead id names, closed or not.
func one(l *ledger.Ledger, id string) (*ledger.Record, error) {
	rows, err := l.Find(ledger.ByID(id).WithClosed())
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, &ledger.ReadError{ID: id, Reason: "the store holds no such bead"}
	}
	return rows[0], nil
}

// str is a String key's value on r, trimmed, "" when r does not carry it. A
// String key's stored text always decodes.
func str(k ledger.Key[string], r *ledger.Record) string {
	v, _, _ := k.Get(r)
	return strings.TrimSpace(v)
}

// view is a String key's value on r read through its owner's face, trimmed,
// "" when r does not carry it.
func view(k ledger.View[string], r *ledger.Record) string {
	v, _, _ := k.Get(r)
	return strings.TrimSpace(v)
}

// add files one step's output under its iteration, or says why it does not
// read. An output with no `review` field is another step's, and adds nothing.
func (run *Run) add(raw string) string {
	var head struct {
		Review    *string `json:"review"`
		Iteration int     `json:"iteration"`
	}
	if err := json.Unmarshal([]byte(raw), &head); err != nil {
		return "its output is not one JSON object: " + err.Error()
	}
	if head.Review == nil {
		return ""
	}
	if head.Iteration < 1 {
		return fmt.Sprintf("its %s output names no iteration", *head.Review)
	}
	it := run.Iterations[head.Iteration]
	if it == nil {
		it = &Iteration{N: head.Iteration}
		run.Iterations[head.Iteration] = it
	}
	switch *head.Review {
	case OutputTriage:
		var t Triage
		if err := strict(raw, &t); err != nil {
			return "its triage output does not read: " + err.Error()
		}
		if it.Triage != nil {
			return fmt.Sprintf("iteration %d has a second triage output", head.Iteration)
		}
		it.Triage = &t
	case OutputLane:
		var ln Lane
		if err := strict(raw, &ln); err != nil {
			return "its lane output does not read: " + err.Error()
		}
		for _, prior := range it.Lanes {
			if strings.EqualFold(prior.Check, ln.Check) {
				return fmt.Sprintf("iteration %d has a second %s lane", head.Iteration, ln.Check)
			}
		}
		it.Lanes = append(it.Lanes, ln)
	case OutputRepair:
		var rp Repair
		if err := strict(raw, &rp); err != nil {
			return "its repair output does not read: " + err.Error()
		}
		if it.Repair != nil {
			return fmt.Sprintf("iteration %d has a second repair output", head.Iteration)
		}
		it.Repair = &rp
	case OutputLook:
		var lk Look
		if err := strict(raw, &lk); err != nil {
			return "its look output does not read: " + err.Error()
		}
		if it.Look != nil {
			return fmt.Sprintf("iteration %d has a second look output", head.Iteration)
		}
		it.Look = &lk
	default:
		return fmt.Sprintf("its output names the step %q, which is not triage, lane, repair or look", *head.Review)
	}
	return ""
}

// strict decodes raw into v, refusing a field the shape does not name, so a
// step that misspells one is read as not having written it.
func strict(raw string, v any) error {
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// Last is the number of the run's last iteration whose triage wrote a head,
// the last head the run judged, and 0 when it judged none.
func (run *Run) Last() int {
	last := 0
	for n, it := range run.Iterations {
		if it.Triage != nil && it.Triage.Head != "" && n > last {
			last = n
		}
	}
	return last
}

// Latest is the number of the run's latest iteration any step wrote for.
func (run *Run) Latest() int {
	latest := 0
	for n := range run.Iterations {
		latest = max(latest, n)
	}
	return latest
}
