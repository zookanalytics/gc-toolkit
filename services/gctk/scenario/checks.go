package scenario

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// The counts a check owes (specs/tk-zlot608.22/design.md, sections 2 and 6).
const (
	// checkRuns is a check's runs with the rule, and confirmingRuns the runs
	// more it owes when one of them failed.
	checkRuns      = 3
	confirmingRuns = 5
	// ruleRuns is a check's runs without the rule at a model change, and
	// ruleMore the runs more it owes when none of them failed.
	ruleRuns = 5
	ruleMore = 10
	// confirmedAt is the failures of the confirming runs that confirm a
	// failure.
	confirmedAt = 2
	// proofRuns and proofMore are a proving run's first runs a side and the
	// runs that take each side to 15.
	proofRuns = 5
	proofMore = 10
)

// Proofs is the verdict a check's proofs came to.
type Proofs int

const (
	// ProofsOwed is proofs no grading has decided, as when each errored.
	ProofsOwed Proofs = iota
	// ProofsHeld is proofs the judge failed and passed as each asks, in both
	// gradings.
	ProofsHeld
	// ProofsVoid is a judge that passed its failing proof or failed its
	// passing one.
	ProofsVoid
)

// Check is one check of a scenario: the runs of one kind at one commit on one
// model, a pass's check and its runs without the rule, or a fix's proving run.
type Check struct {
	Scenario, Commit, Model string
	// Proving is a fix's proving run, which its builder runs.
	Proving bool
	// Began is when its first eval began, and Ended when its last did.
	Began, Ended time.Time
	// Proofs holds its proof results, With its runs with the rule, and
	// Without its runs without it, each as they ran.
	Proofs, With, Without []Run
}

// checkKey is the scenario, commit, model and kind that make runs one check. A
// pass's check at the commit and on the model of an earlier check, due again by
// age or because its class returned to that model, has that check's key, so
// Checks tells the two apart by time and by the checks between them.
type checkKey struct {
	scenario, commit, model string
	proving                 bool
}

// Checks groups the history's runs into checks, oldest first. A proof result
// joins the check of its scenario, kind and commit on its model, and one with
// no model joins each such check. A run of a pass's check that began Clock or
// more after the newest run of its key's check begins a new check of that
// key, so a check due again by age runs the scenario again. So does a run of a
// pass's check that comes after a run of another such check of its scenario,
// as on another model, so a class that returns to the model of an earlier
// check runs the scenario again. A fix's proving run comes due by no clock,
// so its key's runs stay one check. A proving run
// that holds no runs without the fix takes those of the newest earlier proving
// run of its scenario on its model that holds some, since a fix's later attempt
// runs only its side with the fix again. One that holds no proof results takes
// those of the newest earlier proving run of its scenario that holds some,
// since a fix's builder grades the proofs once for each version of the
// scenario. Either is taken only from a proving run whose commit holds the
// scenario's files as its own commit does in co, since runs of other files are
// runs of another version of the scenario.
func (r *History) Checks(co Checkout) []*Check {
	byKey := map[checkKey]*Check{}
	newest := map[string]*Check{} // each scenario's pass's check that took its newest run
	var order []*Check
	get := func(k checkKey, run Run) *Check {
		c := byKey[k]
		if c == nil || !k.proving && (run.Began.Sub(c.Ended) >= Clock || newest[k.scenario] != c) {
			c = &Check{Scenario: k.scenario, Commit: k.commit, Model: k.model, Proving: k.proving, Began: run.Began, Ended: run.Began}
			byKey[k] = c
			order = append(order, c)
		}
		if !k.proving {
			newest[k.scenario] = c
		}
		if run.Began.Before(c.Began) {
			c.Began = run.Began
		}
		if run.Began.After(c.Ended) {
			c.Ended = run.Began
		}
		return c
	}
	runs := slices.Clone(r.Runs)
	sortRuns(runs)
	var unmodelled []Run
	for _, run := range runs {
		k := checkKey{scenario: run.Scenario, commit: run.Commit, model: run.Model, proving: run.Kind == KindProof}
		switch {
		case run.Side == SideProof && run.Model == "":
			unmodelled = append(unmodelled, run)
		case run.Side == SideProof:
			c := get(k, run)
			c.Proofs = append(c.Proofs, run)
		case run.Side == SideWith && (run.Kind == KindCheck || run.Kind == KindProof):
			c := get(k, run)
			c.With = append(c.With, run)
		case run.Side == SideWithout && (run.Kind == KindRule || run.Kind == KindProof):
			c := get(k, run)
			c.Without = append(c.Without, run)
		}
	}
	for _, run := range unmodelled {
		for _, c := range order {
			if c.Scenario == run.Scenario && c.Commit == run.Commit && c.Proving == (run.Kind == KindProof) {
				c.Proofs = append(c.Proofs, run)
			}
		}
	}
	slices.SortStableFunc(order, func(a, b *Check) int { return a.Began.Compare(b.Began) })
	for _, c := range order {
		sortRuns(c.Proofs)
		sortRuns(c.With)
		sortRuns(c.Without)
	}
	for i, c := range order {
		if !c.Proving {
			continue
		}
		for j := i - 1; j >= 0 && (len(c.Without) == 0 || len(c.Proofs) == 0); j-- {
			p := order[j]
			if !p.Proving || p.Scenario != c.Scenario || !sameFiles(co, c.Scenario, p.Commit, c.Commit) {
				continue
			}
			if len(c.Without) == 0 && p.Model == c.Model && len(p.Without) > 0 {
				c.Without = slices.Clone(p.Without)
			}
			if len(c.Proofs) == 0 && len(p.Proofs) > 0 {
				c.Proofs = slices.Clone(p.Proofs)
			}
		}
	}
	return order
}

// sameFiles reports whether commits a and b hold the same files of scenario
// name in co, and false when either does not resolve there.
func sameFiles(co Checkout, name, a, b string) bool {
	ta, ok := co.Tree(a, path(name))
	if !ok {
		return false
	}
	tb, ok := co.Tree(b, path(name))
	return ok && ta == tb
}

// graded is the runs a grading decided, as they ran.
func graded(runs []Run) []Run {
	var out []Run
	for _, r := range runs {
		if !r.Errored {
			out = append(out, r)
		}
	}
	return out
}

// failsWith is a run with the rule or the fix that failed: either grading
// failed it.
func failsWith(r Run) bool { return !r.Passed }

// failsWithout is a run without the rule or the fix that failed: both
// gradings failed it, so a run that splits counts as a pass.
func failsWithout(r Run) bool { return !slices.Contains(r.Gradings, true) }

// splits is a run one grading passed and the other failed.
func splits(r Run) bool {
	return slices.Contains(r.Gradings, true) && slices.Contains(r.Gradings, false)
}

func count(runs []Run, fails func(Run) bool) int {
	n := 0
	for _, r := range runs {
		if fails(r) {
			n++
		}
	}
	return n
}

// ProofsVerdict is the verdict of the newest eval that decided c's proofs. An
// eval decides them once a grading failed a proof, which voids the judge, or
// once both proofs were graded and passed.
func (c *Check) ProofsVerdict() Proofs {
	byEval := map[string][]Run{}
	var evals []string
	for _, r := range c.Proofs {
		if _, ok := byEval[r.Eval]; !ok {
			evals = append(evals, r.Eval)
		}
		byEval[r.Eval] = append(byEval[r.Eval], r)
	}
	for i := len(evals) - 1; i >= 0; i-- {
		held := map[string]bool{}
		void := false
		for _, r := range byEval[evals[i]] {
			switch {
			case r.Errored:
			case !r.Passed:
				void = true
			default:
				held[r.Proof] = true
			}
		}
		if void {
			return ProofsVoid
		}
		if held["failing"] && held["passing"] {
			return ProofsHeld
		}
	}
	return ProofsOwed
}

// Owed is the runs a pass's check still owes: with the rule, then without it
// when rule says the check owes those (a check at a model change whose lesson
// closed proved).
func (c *Check) Owed(rule bool) (with, without int) {
	g := graded(c.With)
	switch {
	case len(g) < checkRuns:
		with = checkRuns - len(g)
	case count(g[:checkRuns], failsWith) > 0 && len(g) < checkRuns+confirmingRuns:
		with = checkRuns + confirmingRuns - len(g)
	}
	if rule {
		w := graded(c.Without)
		switch {
		case len(w) < ruleRuns:
			without = ruleRuns - len(w)
		case count(w[:ruleRuns], failsWithout) == 0 && len(w) < ruleRuns+ruleMore:
			without = ruleRuns + ruleMore - len(w)
		}
	}
	return with, without
}

// Complete is a check whose every run has a result both gradings graded: for
// a pass's check, its proofs held and it owes no run, and for a proving run,
// the criteria give it a result.
func (c *Check) Complete(rule bool) bool {
	if c.Proving {
		_, ok := c.Result()
		return ok
	}
	with, without := c.Owed(rule)
	return c.ProofsVerdict() == ProofsHeld && with == 0 && without == 0
}

// Result is the result the criteria give a proving run, and false while they
// give none (specs/tk-zlot608.22/design.md, section 8). A run with the fix
// fails when either grading fails it, and one without when both do. They give
// none while its proofs have not held, and none when either side's first 5
// runs split more than once, since either voids the scenario's count until its
// judge is fixed.
func (c *Check) Result() (string, bool) {
	with, without := graded(c.With), graded(c.Without)
	first := with[:min(len(with), proofRuns)]
	if c.ProofsVerdict() != ProofsHeld || count(first, splits) > 1 || count(without[:min(len(without), proofRuns)], splits) > 1 {
		return "", false
	}
	if count(first, failsWith) >= 2 {
		return "over the limit", true
	}
	if len(with) >= proofRuns+proofMore && count(with[:proofRuns+proofMore], failsWith) >= 2 {
		return "over the limit", true
	}
	if len(with) >= proofRuns && len(without) >= proofRuns &&
		count(first, failsWith) == 0 && count(without[:proofRuns], failsWithout) >= 4 {
		return "proved", true
	}
	if len(with) < proofRuns+proofMore || len(without) < proofRuns+proofMore {
		return "", false
	}
	fw, fo := count(with[:proofRuns+proofMore], failsWith), count(without[:proofRuns+proofMore], failsWithout)
	switch {
	case fo == 0:
		return "not shown", true
	case fo >= 4 && fw == 0, fo >= 6 && fw == 1:
		return "proved", true
	}
	return "unproved", true
}

// Confirmed is the failures of a pass's check's confirming runs, and whether
// it ran them all: a check whose first runs all passed ran none.
func (c *Check) Confirmed() (fails int, ran bool) {
	g := graded(c.With)
	if len(g) < checkRuns+confirmingRuns || count(g[:checkRuns], failsWith) == 0 {
		return 0, false
	}
	return count(g[checkRuns:checkRuns+confirmingRuns], failsWith), true
}

// Counts says what a check's runs came to, as the list prints it.
func (c *Check) Counts() string {
	with, without := graded(c.With), graded(c.Without)
	if c.Proving {
		s := fmt.Sprintf("with the fix %d of %d failed, without it %d of %d", count(with, failsWith), len(with),
			count(without, failsWithout), len(without))
		if res, ok := c.Result(); ok {
			s += ": " + res
		}
		return s
	}
	var parts []string
	switch v := c.ProofsVerdict(); {
	case v == ProofsVoid:
		return "its judge failed its proofs"
	case v == ProofsOwed:
		parts = append(parts, "proofs not graded")
	}
	first := with[:min(len(with), checkRuns)]
	parts = append(parts, fmt.Sprintf("%d of %d failed", count(first, failsWith), len(first)))
	if len(with) > checkRuns {
		more := with[checkRuns:min(len(with), checkRuns+confirmingRuns)]
		s := fmt.Sprintf("then %d of %d confirming", count(more, failsWith), len(more))
		if fails, ran := c.Confirmed(); ran && fails < confirmedAt {
			s += ", not confirmed"
		}
		parts = append(parts, s)
	}
	if len(without) > 0 {
		parts = append(parts, fmt.Sprintf("without the rule %d of %d failed", count(without, failsWithout), len(without)))
	}
	if errs := len(c.With) + len(c.Without) - len(with) - len(without); errs > 0 {
		parts = append(parts, plural(errs, "run")+" errored")
	}
	return strings.Join(parts, ", ")
}
