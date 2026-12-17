package review

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/git"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// The pass rule, the check script of a review run's loop. An iteration passes
// when triage wrote the head it judged, every lane triage bonded wrote its
// verdict at that head, rule-and-repair ruled every finding and every ask it
// took, ruled nothing must-fix and pushed nothing, and every ask open on the
// bead that the run can take is one the round took, with each check it sends
// back run at the head. An ask that something holds counts for nothing, so it
// spends no attempt, and its own edge holds the PR until a later run takes it.
// Each finding or ask the run ruled must-fix at an earlier head must name the
// commit that fixes it or a fix in the PR's title or summary. A finding fixed
// there, which no commit carries and no diff shows, needs its check to have run
// in a later iteration, so its lane judged the summary the round's push
// published. A finding declined by its lane's own rule counts as ruled, and so
// does a question put to a person, so the loop stops there rather than spend
// its attempts on a question only a person can settle.
//
// The rule reads only the store, because a check runs inside the control
// dispatcher with a PATH that has no gh, and the steps' outputs carry the
// heads.

// Verdict is the pass rule's answer for one iteration of a run: whether it
// passed, and each reason it did not, with what the rule read to decide it.
type Verdict struct {
	Run       *Run
	Iteration int
	Asks      []Ask
	Passed    bool
	Reasons   []string
}

// Passed applies the pass rule to iteration n of the run id names, its root or
// any bead poured under it, and with n 0 to the latest iteration any step
// wrote for. A read that fails returns the store's error and no verdict.
func Passed(l *ledger.Ledger, id string, n int) (*Verdict, error) {
	run, err := ReadRun(l, id)
	if err != nil {
		return nil, err
	}
	asks, err := AsksOn(l, run.PRBead)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		n = run.Latest()
	}
	v := &Verdict{Run: run, Iteration: n, Asks: asks}
	v.Reasons = judge(run, n, asks)
	v.Passed = len(v.Reasons) == 0
	return v, nil
}

// judge is each reason iteration n of run does not pass, none when it does.
func judge(run *Run, n int, asks []Ask) []string {
	var why []string
	for _, b := range run.Broken {
		why = append(why, "an output does not read, so its step has not written: "+b)
	}
	it := run.Iterations[n]
	if n < 1 || it == nil {
		return append(why, "no step has written for the iteration, so triage has judged no head")
	}
	if it.Triage == nil || it.Triage.Head == "" {
		return append(why, fmt.Sprintf("triage wrote no head in iteration %d", n))
	}
	head := it.Triage.Head
	for _, p := range it.Triage.Checks {
		if p.Head != head {
			why = append(why, fmt.Sprintf("triage picked %s at %s, not at the head it judged, %s", p.Check, p.Head, head))
			continue
		}
		ln, ok := lane(it, p.Check)
		switch {
		case !ok:
			why = append(why, fmt.Sprintf("the %s lane wrote no verdict in iteration %d", p.Check, n))
		case ln.Head != head:
			why = append(why, fmt.Sprintf("the %s lane reviewed %s, not the head triage judged, %s", p.Check, ln.Head, head))
		case ln.Verdict != VerdictApprove && ln.Verdict != VerdictRequestChanges:
			why = append(why, fmt.Sprintf("the %s lane's verdict reads %q, not %s or %s", p.Check, ln.Verdict, VerdictApprove, VerdictRequestChanges))
		}
	}
	ran := ranIn(it)
	rp := it.Repair
	if rp == nil {
		return append(why, fmt.Sprintf("rule-and-repair wrote no rulings in iteration %d", n))
	}
	if rp.Head != head {
		why = append(why, fmt.Sprintf("rule-and-repair ruled at %s, not at the head triage judged, %s", rp.Head, head))
	}
	for _, r := range rp.Rulings {
		why = append(why, ruled(r, head)...)
	}
	for _, p := range it.Triage.Checks {
		ln, ok := lane(it, p.Check)
		if !ok {
			continue
		}
		for _, f := range ln.Findings {
			if f.ID == "" {
				why = append(why, fmt.Sprintf("a %s finding names no id, so no ruling can answer it", ln.Check))
				continue
			}
			if _, ok := rulingOf(rp.Rulings, func(r Ruling) bool { return r.rulesFinding(ln.Check, f.ID) }); !ok {
				why = append(why, fmt.Sprintf("%s finding %s is not ruled", ln.Check, f.ID))
			}
		}
	}
	if rp.Pushed != "" {
		why = append(why, fmt.Sprintf("the round pushed %s, which triage has not judged", rp.Pushed))
	}
	for _, a := range asks {
		if !a.Takeable() {
			continue
		}
		if _, ok := rulingOf(rp.Rulings, func(r Ruling) bool { return r.Ask == a.ID }); !ok {
			why = append(why, fmt.Sprintf("ask %s is open and nothing holds it, and the round did not take it", a.ID))
		}
		for _, c := range a.Checks {
			if !ran[strings.ToLower(c)] {
				why = append(why, fmt.Sprintf("ask %s sends back %s, which did not run at %s", a.ID, c, head))
			}
		}
	}
	for _, m := range slices.Sorted(maps.Keys(run.Iterations)) {
		earlier := run.Iterations[m]
		if m >= n || earlier.Repair == nil {
			continue
		}
		for _, r := range earlier.Repair.Rulings {
			if r.Ruling != RulingMustFix {
				continue
			}
			if !git.IsObjectID(r.Commit) && !r.Summary {
				why = append(why, fmt.Sprintf("%s was ruled must-fix at %s, in iteration %d, and names no commit that fixes it and no fix in the PR's summary",
					r.Subject(), earlier.Repair.Head, m))
			}
			if r.Summary && r.Ask == "" && !ranSince(run, r.Check, m, n) {
				why = append(why, fmt.Sprintf("%s was fixed in the PR's summary in iteration %d, and %s has not run since, so no lane has judged the fix",
					r.Subject(), m, r.Check))
			}
		}
	}
	return why
}

// ranIn is each check whose lane wrote its verdict in it at the head its triage
// judged, as triage picked it there, by its name in lower case.
func ranIn(it *Iteration) map[string]bool {
	ran := map[string]bool{}
	if it == nil || it.Triage == nil || it.Triage.Head == "" {
		return ran
	}
	head := it.Triage.Head
	for _, p := range it.Triage.Checks {
		ln, ok := lane(it, p.Check)
		if ok && p.Head == head && ln.Head == head && (ln.Verdict == VerdictApprove || ln.Verdict == VerdictRequestChanges) {
			ran[strings.ToLower(p.Check)] = true
		}
	}
	return ran
}

// ranSince reports whether check ran in an iteration of the run after m, up to
// n.
func ranSince(run *Run, check string, m, n int) bool {
	for k := m + 1; k <= n; k++ {
		if ranIn(run.Iterations[k])[strings.ToLower(check)] {
			return true
		}
	}
	return false
}

// ruled is why one ruling at head does not count as ruled, or as ruled and
// passing: a ruling outside the set, a must-fix, and a question that names no
// gate.
func ruled(r Ruling, head string) []string {
	switch {
	case r.Ask == "" && (r.Check == "" || r.Finding == ""):
		return []string{fmt.Sprintf("a ruling names neither an ask nor a lane's finding (it reads %q)", r.Ruling)}
	case !slices.Contains(rulings, r.Ruling):
		return []string{fmt.Sprintf("%s is ruled %q, which is not a ruling (%s)", r.Subject(), r.Ruling, strings.Join(rulings, ", "))}
	case r.Ruling == RulingMustFix:
		return []string{fmt.Sprintf("%s was ruled must-fix at %s", r.Subject(), head)}
	case r.Ruling == RulingQuestion && r.Gate == "":
		return []string{fmt.Sprintf("%s was put to a person and names no gate", r.Subject())}
	}
	return nil
}

// lane is the iteration's lane for check, compared without case.
func lane(it *Iteration, check string) (Lane, bool) {
	for _, ln := range it.Lanes {
		if strings.EqualFold(ln.Check, check) {
			return ln, true
		}
	}
	return Lane{}, false
}

// rulingOf is the first of a round's rulings that match accepts.
func rulingOf(round []Ruling, match func(Ruling) bool) (Ruling, bool) {
	for _, r := range round {
		if match(r) {
			return r, true
		}
	}
	return Ruling{}, false
}

// Explain is the account --explain prints of the iteration the verdict
// judged: its head and picks, each lane's verdict and findings, each ruling,
// the push, each finding an earlier round of the run ruled must-fix, which a
// finding of this round can restate, the asks on the bead, and the verdict with
// its reasons.
func (v *Verdict) Explain() string {
	var b strings.Builder
	run := v.Run
	fmt.Fprintf(&b, "run %s on %s, first head %s, into %s\n", run.Root, run.PRBead, run.Head, run.Target)
	it := run.Iterations[v.Iteration]
	if it == nil {
		fmt.Fprintf(&b, "iteration %d: nothing written\n", v.Iteration)
	} else {
		fmt.Fprintf(&b, "iteration %d\n", it.N)
		if t := it.Triage; t != nil {
			var picks []string
			for _, p := range t.Checks {
				picks = append(picks, p.Check)
			}
			fmt.Fprintf(&b, "  triage: head %s, material %t, picked %s\n", t.Head, t.Material, orNone(picks))
		} else {
			fmt.Fprintln(&b, "  triage: nothing written")
		}
		for _, ln := range it.Lanes {
			fmt.Fprintf(&b, "  lane %s at %s: %s, %d finding(s)\n", ln.Check, ln.Head, ln.Verdict, len(ln.Findings))
			if ln.NeedsYou != "" {
				fmt.Fprintf(&b, "    needs you: %s\n", oneLine(ln.NeedsYou))
			}
			for _, f := range ln.Findings {
				fmt.Fprintf(&b, "    %s %s %s: %s\n", f.ID, f.Severity, f.Locus, oneLine(f.Message))
			}
		}
		if rp := it.Repair; rp != nil {
			fmt.Fprintf(&b, "  rule-and-repair at %s: %d ruling(s), pushed %s\n", rp.Head, len(rp.Rulings), orNone([]string{rp.Pushed}))
			for _, r := range rp.Rulings {
				explainRuling(&b, r)
			}
		} else {
			fmt.Fprintln(&b, "  rule-and-repair: nothing written")
		}
	}
	explainEarlier(&b, run, v.Iteration)
	for _, a := range v.Asks {
		if !a.Open() {
			continue
		}
		fmt.Fprintf(&b, "ask %s (%s, holds %s), checks %s: %s\n", a.ID, a.Status, a.Holds, orNone(a.Checks), oneLine(a.Reason))
	}
	if v.Passed {
		fmt.Fprintf(&b, "passed: iteration %d\n", v.Iteration)
	} else {
		fmt.Fprintf(&b, "not yet: iteration %d\n", v.Iteration)
		for _, r := range v.Reasons {
			fmt.Fprintf(&b, "  - %s\n", r)
		}
	}
	return b.String()
}

// explainEarlier writes each lane finding a round of the run before n ruled
// must-fix, as a ruling's restates names it, under a line that says what a
// finding that restates one is for.
func explainEarlier(b *strings.Builder, run *Run, n int) {
	var lines []string
	for m := 1; m < n; m++ {
		it := run.Iterations[m]
		if it == nil || it.Repair == nil {
			continue
		}
		for _, ln := range it.Lanes {
			for _, f := range ln.Findings {
				r, ok := rulingOf(it.Repair.Rulings, func(r Ruling) bool { return r.rulesFinding(ln.Check, f.ID) })
				if ok && r.Ruling == RulingMustFix {
					lines = append(lines, fmt.Sprintf("  round %d %s %s at %s: %s\n", m, ln.Check, f.ID, f.Locus, oneLine(f.Message)))
				}
			}
		}
	}
	if len(lines) == 0 {
		return
	}
	fmt.Fprintln(b, "earlier rounds' must-fix findings, which a finding that raises one again names in its ruling's restates:")
	for _, l := range lines {
		b.WriteString(l)
	}
}

// explainRuling writes one ruling's lines of the account: what it rules, the
// ruling, its commit, its gate, the earlier finding it restates and the
// question it settles, then on a line of its own the ruling agent's reason, so
// the city's words never open the agent's sentence.
func explainRuling(b *strings.Builder, r Ruling) {
	fmt.Fprintf(b, "    %s: %s", r.Subject(), r.Ruling)
	if r.Commit != "" {
		fmt.Fprintf(b, " by %s", r.Commit)
	}
	switch {
	case r.Summary && r.Commit != "":
		fmt.Fprint(b, " and in the PR's summary")
	case r.Summary:
		fmt.Fprint(b, " in the PR's summary")
	}
	if r.Gate != "" {
		fmt.Fprintf(b, " through %s", r.Gate)
	}
	if r.Restates != nil {
		fmt.Fprintf(b, ", back after a fix of %s", r.Restates)
	}
	switch {
	case r.Settles != "" && r.Moot:
		fmt.Fprintf(b, ", making the question at %s moot", r.Settles)
	case r.Settles != "":
		fmt.Fprintf(b, ", settling the question at %s", r.Settles)
	}
	fmt.Fprintln(b)
	if reason := r.ReasonLine(); reason != "" {
		fmt.Fprintf(b, "      %s\n", reason)
	}
}

func orNone(list []string) string {
	var kept []string
	for _, s := range list {
		if s != "" {
			kept = append(kept, s)
		}
	}
	if len(kept) == 0 {
		return "none"
	}
	return strings.Join(kept, ", ")
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
