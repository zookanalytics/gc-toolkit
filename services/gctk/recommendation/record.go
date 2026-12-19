package recommendation

import (
	"slices"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing/person"
)

// RecordRequest is one recommendation to record: the bead, the question it
// answers, what the operator's yes does, and the formula that yes starts, with
// each var of it the recommender chose as <key>=<value>.
type RecordRequest struct {
	Bead, Gate, Sentence, Formula string
	Vars                          []string
}

// Record records the recommendation on the bead in one write, which replaces
// any recommendation the bead carried. It refuses a question that is not an
// open human gate blocking the bead and no other open bead, a formula the city
// does not resolve or given without a var it requires that has no default, and
// a formula on a bead that carries a route or an arm, whose dispatch the
// question's answer would free beside Accept's own start.
func (r *Recommendations) Record(req RecordRequest) (Recommendation, error) {
	rec, err := req.Check()
	if err != nil {
		return rec, err
	}
	bead := strings.TrimSpace(req.Bead)
	row, err := r.readBead(bead)
	switch {
	case err != nil:
		return rec, stop(4, "could not read %s: the store did not answer (%v). Nothing recorded", bead, err)
	case row == nil:
		return rec, stop(4, "bead not found: %s, which its store does not hold. Nothing recorded", bead)
	case row.Status() == "closed":
		return rec, stop(4, "%s is closed, so no question of its can take a recommendation. Nothing recorded", bead)
	}
	gate, err := r.readBead(rec.Gate)
	switch {
	case err != nil:
		return rec, stop(4, "could not read %s: the store did not answer (%v). Nothing recorded", rec.Gate, err)
	case gate == nil:
		return rec, stop(4, "question not found: %s, which %s's store does not hold. File the question first, then record against the gate it prints. Nothing recorded", rec.Gate, bead)
	case !person.IsHumanGate(gate.IssueType(), gate.AwaitType()):
		return rec, stop(4, "%s is no human gate, so it asks the operator nothing. Nothing recorded", rec.Gate)
	case gate.Status() == "closed":
		return rec, stop(4, "the question %s is answered already (%q), so a recommendation on it would never be taken. Nothing recorded", rec.Gate, nonBlank(gate.CloseReason(), "no reason"))
	case !blocks(row, rec.Gate):
		return rec, stop(4, "the question %s does not hold %s, so its answer would not decide %s's next step. Nothing recorded", rec.Gate, bead, bead)
	}
	on, err := r.Ledger.Dependents(rec.Gate, ledger.EdgeBlocks)
	if err != nil {
		return rec, stop(4, "could not read the beads the question %s holds (%v). Nothing recorded", rec.Gate, err)
	}
	var others []string
	for _, b := range on {
		if b.ID != bead && b.Status() != "closed" {
			others = append(others, b.ID)
		}
	}
	if len(others) > 0 {
		slices.Sort(others)
		return rec, stop(4, "the question %s also holds %s, so a yes would free each of them, and a recommendation is one bead's. Ask about each bead with a question of its own. Nothing recorded", rec.Gate, strings.Join(others, " "))
	}
	if rec.Formula != "" {
		if err := r.checkFormula(rec); err != nil {
			return rec, err
		}
		if d := DispatchOn(row); d != "" {
			return rec, stop(4, "%s is %s, so the question's answer would free it to that dispatch beside Accept's own start of %s. Record the sentence alone, since that dispatch already carries the work once the operator answers, or remove the dispatch first. Nothing recorded", bead, d, rec.Formula)
		}
	}
	w := r.Ledger.Write(bead)
	recommendationKey.Set(w, rec)
	if err := r.Ledger.Commit(w); err != nil {
		return rec, stop(4, "the store refused the recommendation on %s (%v). Nothing recorded", bead, err)
	}
	return rec, nil
}

// RecordLocked records the recommendation as Record does, holding the bead's
// acceptance lock from its read to its write, so it never lands between an
// Accept's read of the recommendation it took and the write that clears it. It
// refuses, with nothing recorded, while an Accept, a placement, another
// recommendation or a first reaction's exit holds the lock. A caller that holds
// the lock already, such as a first reaction's exit, calls Record.
func (r *Recommendations) RecordLocked(req RecordRequest) (Recommendation, error) {
	bead := strings.TrimSpace(req.Bead)
	release, holder, err := r.acceptLock(bead)
	switch {
	case err != nil:
		return Recommendation{}, stop(4, "could not take %s's acceptance lock (%v), which a recommendation holds so that an Accept never clears one it did not read. Nothing recorded", bead, err)
	case release == nil:
		return Recommendation{}, stop(4, "an Accept, a placement, another recommendation or a first reaction's exit on %s holds its acceptance lock (%s). Nothing recorded; record it again once that one has finished", bead, holder)
	}
	defer release()
	return r.Record(req)
}

// Check refuses, with exit 2 and before anything is read, a request that names
// no bead or no question, a sentence that is not one line of at most
// SentenceLimit characters, and a var that is not <key>=<value>, names no
// formula or gives a key a second time, and returns the recommendation it asks
// for.
func (req RecordRequest) Check() (Recommendation, error) {
	rec := Recommendation{Sentence: strings.TrimSpace(req.Sentence), Formula: strings.TrimSpace(req.Formula),
		Vars: req.Vars, Gate: strings.TrimSpace(req.Gate)}
	switch {
	case strings.TrimSpace(req.Bead) == "":
		return rec, stop(2, "recommend needs <bead>")
	case rec.Gate == "":
		return rec, stop(2, "--gate names the question the recommendation answers, and it is empty")
	case len(rec.Vars) > 0 && rec.Formula == "":
		return rec, stop(2, "--var is a var of the formula a yes starts, and no --formula is given")
	}
	if err := checkSentence(rec.Sentence); err != nil {
		return rec, err
	}
	if err := CheckVars(rec.Vars); err != nil {
		return rec, err
	}
	return rec, onceEach(rec.Vars)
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

// checkFormula refuses a formula the city does not resolve, since Accept slings
// that exact name, and one given without a var it requires that has no
// default.
func (r *Recommendations) checkFormula(rec Recommendation) error {
	if r.RequiredVars == nil {
		return stop(4, "no way to read the formula %s, so whether the city resolves it cannot be told. Nothing recorded", rec.Formula)
	}
	need, err := r.RequiredVars(rec.Formula)
	if err != nil {
		return stop(4, "the formula %s does not resolve (%v), and Accept slings that exact name. Nothing recorded", rec.Formula, err)
	}
	var missing []string
	for _, n := range need {
		if !slices.ContainsFunc(rec.Vars, func(v string) bool { return strings.HasPrefix(v, n+"=") }) {
			missing = append(missing, n)
		}
	}
	if len(missing) > 0 {
		return stop(2, "the formula %s requires %s, with no default, so give each with --var <key>=<value>. Nothing recorded", rec.Formula, strings.Join(missing, ", "))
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
