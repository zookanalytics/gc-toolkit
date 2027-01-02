package recommendation

import (
	"slices"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing/person"
)

// RecordRequest is one recommendation to record: the bead, the question it
// answers, what the operator's yes does, and the act that yes makes.
type RecordRequest struct {
	Bead, Question, Sentence string
	Act                      Act
}

// Recorded is a recommendation as Record wrote it, and what a yes to it does
// on its bead as the write found the bead.
type Recorded struct {
	Recommendation Recommendation
	AfterYes       string
}

// Record records the recommendation on the bead in one write, which replaces
// any recommendation the bead carried. It refuses a question that is not an
// open human gate blocking the bead and no other open bead, and whatever the
// act's definition refuses when recorded (definition.check), and records the
// act with each key its definition computes, such as a close's digest.
func (r *Recommendations) Record(req RecordRequest) (Recorded, error) {
	rec, err := req.Check()
	if err != nil {
		return Recorded{Recommendation: rec}, err
	}
	return r.record(rec, strings.TrimSpace(req.Bead))
}

// record writes rec on the bead, once its question and its act pass their
// checks.
func (r *Recommendations) record(rec Recommendation, bead string) (Recorded, error) {
	out := Recorded{Recommendation: rec}
	def, err := rec.Act.def()
	if err != nil {
		return out, err
	}
	row, err := r.readBead(bead)
	switch {
	case err != nil:
		return out, stop(4, "could not read %s: the store did not answer (%v). Nothing recorded", bead, err)
	case row == nil:
		return out, stop(4, "bead not found: %s, which its store does not hold. Nothing recorded", bead)
	case row.Status() == "closed":
		return out, stop(4, "%s is closed, so no question of its can take a recommendation. Nothing recorded", bead)
	}
	gate, err := r.readBead(rec.Question)
	switch {
	case err != nil:
		return out, stop(4, "could not read %s: the store did not answer (%v). Nothing recorded", rec.Question, err)
	case gate == nil:
		return out, stop(4, "question not found: %s, which %s's store does not hold. File the question first, then record against the gate it prints. Nothing recorded", rec.Question, bead)
	case !person.IsHumanGate(gate.IssueType(), gate.AwaitType()):
		return out, stop(4, "%s is no human gate, so it asks the operator nothing. Nothing recorded", rec.Question)
	case gate.Status() == "closed":
		return out, stop(4, "the question %s is answered already (%q), so a recommendation on it would never be taken. Nothing recorded", rec.Question, nonBlank(gate.CloseReason(), "no reason"))
	case !blocks(row, rec.Question):
		return out, stop(4, "the question %s does not hold %s, so its answer would not decide %s's next step. Nothing recorded", rec.Question, bead, bead)
	}
	on, err := r.Ledger.Dependents(rec.Question, ledger.EdgeBlocks)
	if err != nil {
		return out, stop(4, "could not read the beads the question %s holds (%v). Nothing recorded", rec.Question, err)
	}
	var others []string
	for _, b := range on {
		if b.ID != bead && b.Status() != "closed" {
			others = append(others, b.ID)
		}
	}
	if len(others) > 0 {
		slices.Sort(others)
		return out, stop(4, "the question %s also holds %s, so a yes would free each of them, and a recommendation is one bead's. Ask about each bead with a question of its own. Nothing recorded", rec.Question, strings.Join(others, " "))
	}
	act, err := def.check(r, row, rec)
	if err != nil {
		return out, err
	}
	rec.Act = act
	w := r.Ledger.Write(bead)
	recommendationKey.Set(w, rec)
	if err := r.Ledger.Commit(w); err != nil {
		return out, stop(4, "the store refused the recommendation on %s (%v). Nothing recorded", bead, err)
	}
	out.Recommendation, out.AfterYes = rec, def.afterYes(row, rec.Act)
	return out, nil
}

// RecordLocked records the recommendation as Record does, holding the bead's
// acceptance lock from its read to its write, so it never lands between an
// Accept's read of the recommendation it took and the write that clears it. It
// refuses, with nothing recorded, while an Accept, a placement, another
// recommendation or a first reaction's exit holds the lock. A caller that holds
// the lock already, such as a first reaction's exit, calls Record.
func (r *Recommendations) RecordLocked(req RecordRequest) (Recorded, error) {
	bead := strings.TrimSpace(req.Bead)
	release, holder, err := r.acceptLock(bead)
	switch {
	case err != nil:
		return Recorded{}, stop(4, "could not take %s's acceptance lock (%v), which a recommendation holds so that an Accept never clears one it did not read. Nothing recorded", bead, err)
	case release == nil:
		return Recorded{}, stop(4, "an Accept, a placement, another recommendation or a first reaction's exit on %s holds its acceptance lock (%s). Nothing recorded; record it again once that one has finished", bead, holder)
	}
	defer release()
	return r.Record(req)
}

// Check refuses, with exit 2 and before anything is read, a request that names
// no bead or no question, a sentence that is not one line of at most
// SentenceLimit characters, and an act no definition holds or whose keys its
// definition refuses as given (definition.validate), and returns the
// recommendation it asks for.
func (req RecordRequest) Check() (Recommendation, error) {
	rec := Recommendation{Sentence: strings.TrimSpace(req.Sentence), Question: strings.TrimSpace(req.Question), Act: req.Act}
	switch {
	case strings.TrimSpace(req.Bead) == "":
		return rec, stop(2, "recommend needs <bead>")
	case rec.Question == "":
		return rec, stop(2, "--gate names the question the recommendation answers, and it is empty")
	}
	if err := checkSentence(rec.Sentence); err != nil {
		return rec, err
	}
	_, err := rec.Act.def()
	return rec, err
}

// onceEach refuses, with exit 2, a key that vars gives twice. Accept puts a
// var its caller settles in the place of the recommendation's var of that key,
// and a run takes the last value given for a var, so a second value of the key
// would run in the settled one's place.
func onceEach(vars []string) error {
	seen := make(map[string]string, len(vars))
	for _, v := range vars {
		key, _, _ := strings.Cut(v, "=")
		if first, ok := seen[key]; ok {
			return stop(2, "--var gives %s twice, as %q and %q, and a recommendation holds one value for each var", key, first, v)
		}
		seen[key] = v
	}
	return nil
}

// checkRig refuses a start on a bead in the city's own store, or in a store no
// rig the city names holds, since Accept's sling names no target agent and gc
// sling takes the target from the rig whose prefix the bead carries, which the
// city's own store is not (inferSling1ArgTarget in cmd/gc/cmd_sling.go, at
// gastownhall/gascity 7432008e6e). The cause stays in place: the city runs no
// agent that takes a formula start, so there is no target to name.
func (r *Recommendations) checkRig(bead string, a Act) error {
	rigs, err := r.Runtime.Rigs()
	if err != nil {
		return stop(4, "the city's rigs did not read (%v), so whether a rig holds %s, whose rig Accept's start of %s slings under, cannot be told. Nothing recorded", err, bead, a.Formula)
	}
	rig, ok := gascity.StoreRig(rigs, bead)
	switch {
	case !ok:
		return stop(4, "%s carries no prefix of a rig the city names, so Accept's start of %s would sling it with no rig to take its target from. Record --act answer or --act close instead. Nothing recorded", bead, a.Formula)
	case rig.HQ:
		return stop(4, "%s is in the city's own store, which is no rig, so Accept's start of %s would sling it with no target: gc sling takes a start's target from the bead's rig, and the city runs no agent that takes a formula start. Record --act answer or --act close instead. Nothing recorded", bead, a.Formula)
	}
	return nil
}

// checkFormula refuses a start's formula the city does not resolve, since
// Accept slings that exact name, and one given without a var it requires that
// has no default.
func (r *Recommendations) checkFormula(a Act) error {
	if r.RequiredVars == nil {
		return stop(4, "no way to read the formula %s, so whether the city resolves it cannot be told. Nothing recorded", a.Formula)
	}
	need, err := r.RequiredVars(a.Formula)
	if err != nil {
		return stop(4, "the formula %s does not resolve (%v), and Accept slings that exact name. Nothing recorded", a.Formula, err)
	}
	var missing []string
	for _, n := range need {
		if !slices.ContainsFunc(a.Vars, func(v string) bool { return strings.HasPrefix(v, n+"=") }) {
			missing = append(missing, n)
		}
	}
	if len(missing) > 0 {
		return stop(2, "the formula %s requires %s, with no default, so give each with --var <key>=<value>. Nothing recorded", a.Formula, strings.Join(missing, ", "))
	}
	return nil
}

// reasonOf is the reason a call gives, as a note's tail.
func reasonOf(reason string) string {
	if strings.TrimSpace(reason) == "" {
		return ""
	}
	return ": " + strings.TrimSpace(reason)
}
