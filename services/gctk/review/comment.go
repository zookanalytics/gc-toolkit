package review

import (
	"fmt"
	"slices"
	"strings"
)

// The head's comment is where every lane's verdict at a head reaches the PR,
// the place the operator decides from: one comment for each head a run
// judged, carrying the run's account of its rounds in one line (Account.Line),
// the fresh look's verdict once a look at the round wrote one, each lane's
// verdict, approvals included, each finding the lane raised and how the round
// ruled it, and each ask the round took. Each point's answer says what the
// head carries for it: the commit that fixes it and the head that carries the
// commit, that the PR's summary carries its fix, or that the head carries no
// change for it. The comment opens with its mark, which names the run and the
// head, so a retry finds the comment and edits it rather than posting a second,
// and the look's post edits the round's comment to add its verdict.
//
// GitHub refuses a comment over 65,536 characters, which no retry of the post
// gets past, so the post cuts a comment longer than commentLimit (Fit), and
// `gctk review comment` prints it whole.

// commentLimit is the most bytes the head's comment takes. A character is
// never fewer than one byte, and the writer of the city's posts adds the
// city's mark after the comment.
const commentLimit = 60000

// Mark is the line that opens the comment of the run root at head.
func Mark(root, head string) string {
	return fmt.Sprintf("<!-- gc:review-run %s %s -->", root, head)
}

// Comment is the whole comment for iteration n of the run: its head's checks,
// their findings and the round's rulings, and the asks the round took, with
// asks naming the ones on the bead. It is "" when the iteration has nothing to
// answer: no lane ran there and the round took no ask.
func Comment(run *Run, n int, asks []Ask) string {
	it := run.Iterations[n]
	if it == nil || it.Triage == nil || it.Repair == nil {
		return ""
	}
	round, pushed := it.Repair.Rulings, it.Repair.Pushed
	var askRulings []Ruling
	for _, r := range round {
		if r.Ask != "" {
			askRulings = append(askRulings, r)
		}
	}
	if len(it.Lanes) == 0 && len(askRulings) == 0 {
		return ""
	}
	head := it.Triage.Head
	var b strings.Builder
	fmt.Fprintln(&b, Mark(run.Root, head))
	fmt.Fprintf(&b, "**Review at `%s`**: %s\n\n", short(head), summary(it))
	if line := Converge(run, n).Line(); line != "" {
		fmt.Fprintf(&b, "%s\n\n", line)
	}
	if it.Look != nil {
		fmt.Fprintf(&b, "%s\n\n", lookLine(it.Look))
	}
	for _, ln := range it.Lanes {
		if ln.NeedsYou != "" {
			fmt.Fprintf(&b, "**Needs you (%s):** %s\n\n", ln.Check, oneLine(ln.NeedsYou))
		}
	}
	for _, ln := range it.Lanes {
		if ln.Visual != "" {
			fmt.Fprintf(&b, "%s Visual: %s\n\n", ln.Check, visualLine(ln))
		}
		if ln.Covered != "" {
			fmt.Fprintf(&b, "<details><summary>%s: what the check covered</summary>\n\n%s\n\n</details>\n\n", ln.Check, ln.Covered)
		}
	}
	if len(it.Lanes) > 0 {
		fmt.Fprintln(&b, "| Check | Verdict | Findings | Ruled |")
		fmt.Fprintln(&b, "|---|---|---|---|")
		for _, ln := range it.Lanes {
			g := grades(ln)
			if g == "" {
				g = "none"
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", ln.Check, ln.Verdict, g, tally(ln, round))
		}
		fmt.Fprintln(&b)
	}
	for _, ln := range it.Lanes {
		if len(ln.Findings) == 0 {
			continue
		}
		fmt.Fprintf(&b, "<details><summary>%s: %s, %s</summary>\n\n", ln.Check, ln.Verdict, grades(ln))
		for _, f := range bySeverity(ln.Findings) {
			grade := f.Severity
			if grade == "" {
				grade = "ungraded"
			}
			fmt.Fprintf(&b, "- **%s** (%s, `%s`): %s\n", f.ID, grade, f.Locus, oneLine(f.Message))
			r, ok := rulingOf(round, func(r Ruling) bool { return r.rulesFinding(ln.Check, f.ID) })
			fmt.Fprintf(&b, "  - %s\n", answer(r, ok, pushed, "    "))
		}
		fmt.Fprintln(&b, "\n</details>")
		fmt.Fprintln(&b)
	}
	if len(askRulings) > 0 {
		fmt.Fprintln(&b, "**Asks the round took**")
		fmt.Fprintln(&b)
		for _, r := range askRulings {
			what := r.Ask
			for _, a := range asks {
				if a.ID == r.Ask && a.Reason != "" {
					what = fmt.Sprintf("%s (%s)", oneLine(a.Reason), r.Ask)
				}
			}
			fmt.Fprintf(&b, "- %s: %s\n", what, apart(settles(r.Statement(pushed), r), r, "  "))
		}
		fmt.Fprintln(&b)
	}
	fmt.Fprintf(&b, "<sub>Review run %s, iteration %d, into %s.</sub>\n", run.Root, n, run.Target)
	return b.String()
}

// Fit is body, the comment of iteration n of the run root, as the post puts it
// on the PR: whole when it fits within commentLimit, and otherwise cut at the
// last line that ends within it, under its mark a line that says so and names
// the call that prints it whole.
func Fit(body, root string, n int) string {
	if len(body) <= commentLimit {
		return body
	}
	mark, rest, _ := strings.Cut(body, "\n")
	note := fmt.Sprintf("**This comment is cut at the size GitHub allows.** `gctk review comment %s --iteration %d` "+
		"prints it whole.\n\n", root, n)
	rest = strings.ToValidUTF8(rest[:commentLimit-len(mark)-1-len(note)], "")
	if i := strings.LastIndexByte(rest, '\n'); i >= 0 {
		rest = rest[:i+1]
	}
	return mark + "\n" + note + rest
}

// summary is the comment's first sentence: each lane's verdict, and what the
// round did, with the points fixed in the PR's summary alone counted apart
// from the ones a commit fixes.
func summary(it *Iteration) string {
	var lanes []string
	for _, ln := range it.Lanes {
		v := "approved"
		if ln.Verdict == VerdictRequestChanges {
			v = "requested changes"
		}
		lanes = append(lanes, ln.Check+" "+v)
	}
	ran := "no check ran at this head"
	if len(lanes) > 0 {
		ran = strings.Join(lanes, ", ")
	}
	count := map[string]int{}
	inSummary := 0
	for _, r := range it.Repair.Rulings {
		if r.Ruling == RulingMustFix && r.Commit == "" && r.Summary {
			inSummary++
			continue
		}
		count[r.Ruling]++
	}
	var did []string
	if c := count[RulingMustFix]; c > 0 {
		switch {
		case it.Repair.Pushed != "":
			did = append(did, fmt.Sprintf("fixed %d in `%s`", c, short(it.Repair.Pushed)))
		default:
			did = append(did, fmt.Sprintf("ruled %d must-fix", c))
		}
	}
	if inSummary > 0 {
		did = append(did, fmt.Sprintf("fixed %d in the PR's summary", inSummary))
	}
	for _, k := range []struct{ ruling, word string }{
		{RulingDeclined, "declined"}, {RulingDeferred, "deferred"}, {RulingAnswered, "answered"}, {RulingQuestion, "put to you"},
	} {
		if c := count[k.ruling]; c > 0 {
			did = append(did, fmt.Sprintf("%s %d", k.word, c))
		}
	}
	if len(did) == 0 {
		return ran + "."
	}
	return ran + ". The round " + strings.Join(did, ", ") + "."
}

// bySeverity is the findings, the most severe first, in the lane's order
// within a grade, an ungraded one after the P2s.
func bySeverity(fs []Finding) []Finding {
	out := slices.Clone(fs)
	slices.SortStableFunc(out, func(a, b Finding) int { return rank(a.Severity) - rank(b.Severity) })
	return out
}

func rank(grade string) int {
	if i := slices.Index([]string{"P0", "P1", "P2"}, strings.ToUpper(grade)); i >= 0 {
		return i
	}
	return 3
}

// grades is a lane's findings counted per grade, as in "1 P1, 2 P2".
func grades(ln Lane) string {
	count := map[string]int{}
	for _, f := range ln.Findings {
		g := strings.ToUpper(f.Severity)
		if g == "" {
			g = "ungraded"
		}
		count[g]++
	}
	var out []string
	for _, g := range []string{"P0", "P1", "P2", "ungraded"} {
		if count[g] > 0 {
			out = append(out, fmt.Sprintf("%d %s", count[g], g))
		}
	}
	return strings.Join(out, ", ")
}

// tally is a lane's findings by how the round ruled them.
func tally(ln Lane, round []Ruling) string {
	if len(ln.Findings) == 0 {
		return "none"
	}
	count := map[string]int{}
	for _, f := range ln.Findings {
		r, ok := rulingOf(round, func(r Ruling) bool { return r.rulesFinding(ln.Check, f.ID) })
		if !ok {
			count["unruled"]++
			continue
		}
		count[r.Ruling]++
	}
	var out []string
	for _, k := range []string{RulingMustFix, RulingDeclined, RulingDeferred, RulingAnswered, RulingQuestion, "unruled"} {
		if count[k] > 0 {
			out = append(out, fmt.Sprintf("%d %s", count[k], k))
		}
	}
	return strings.Join(out, ", ")
}

// answer is one point's answer under its finding: the city's statement of its
// ruling, where pushed is the head the round pushed, and its reason on the next
// line, under indent.
func answer(r Ruling, ok bool, pushed, indent string) string {
	if !ok {
		return "Not ruled."
	}
	return apart(r.Statement(pushed), r, indent)
}

// apart is the city's words for a ruling with the ruling agent's reason on the
// next line, under indent, which keeps the line in the same item of a list.
// GitHub renders a line break in a comment as a break, in a list item too, so
// the reason reads apart from the city's words and never as the rest of their
// sentence.
func apart(city string, r Ruling, indent string) string {
	if r.ReasonLine() == "" {
		return city
	}
	return city + "\n" + indent + r.ReasonLine()
}

// settles is the city's statement of an ask's ruling with what the ruling says
// of the question the ask's post settles, the statement as it is when the post
// settles none.
func settles(statement string, r Ruling) string {
	switch {
	case r.Settles == "":
		return statement
	case r.Moot:
		return fmt.Sprintf("%s The post makes the question at %s moot.", Punctuated(statement), r.Settles)
	}
	return fmt.Sprintf("%s The post settles the question at %s.", Punctuated(statement), r.Settles)
}

// Punctuated is s with a full stop at its end when it ends with no mark that
// ends a sentence, so a sentence can follow it.
func Punctuated(s string) string {
	s = strings.TrimRight(s, " ")
	if s == "" || strings.ContainsAny(s[len(s)-1:], ".!?") {
		return s
	}
	return s + "."
}

// visualLine says what visual a demo verdict rests on and where the PR
// carries it: its modality, linked to the comment that delivered it, or, for a
// visual the verdict found warranted and the PR does not carry, that none was
// delivered and what stopped it. A repo-artifact reads author-committed, since
// a committed visual is what an author recorded and not a capture of the
// reviewed commit, and a fallback names the modality it stands in for and what
// stopped that one. A visual with neither a comment nor a stop, which a lane
// output stored before the write required one can hold, reads that its
// delivery is not recorded, so the line claims no delivery its record lacks.
func visualLine(ln Lane) string {
	if ln.VisualComment == "" && ln.VisualStoppedBy != "" {
		return fmt.Sprintf("%s warranted, none delivered: %s", ln.Visual, oneLine(ln.VisualStoppedBy))
	}
	modality := ln.Visual
	if ln.VisualComment != "" {
		modality = fmt.Sprintf("[%s](%s)", ln.Visual, ln.VisualComment)
	}
	var notes []string
	if ln.Visual == "repo-artifact" {
		notes = append(notes, "author-committed")
	}
	if ln.VisualFallbackFrom != "" {
		note := "fallback from " + ln.VisualFallbackFrom
		if ln.VisualStoppedBy != "" {
			note += ": " + oneLine(ln.VisualStoppedBy)
		}
		notes = append(notes, note)
	}
	if ln.Visual != "none" && ln.VisualComment == "" {
		notes = append(notes, "delivery not recorded")
	}
	if len(notes) == 0 {
		return modality
	}
	return fmt.Sprintf("%s (%s)", modality, strings.Join(notes, "; "))
}

// lookLine is the fresh look's verdict as the round's comment carries it: the
// review goes on, with the look's reading and each rule it names as the cause,
// or it stops at the gate that puts its question to a person, with the
// question, the recommendation and the reading.
func lookLine(lk *Look) string {
	if lk.Verdict == LookStop {
		at := ""
		if lk.Gate != "" {
			at = " at " + lk.Gate
		}
		return fmt.Sprintf("**Fresh look:** the review stops for your answer%s. %s Recommendation: %s Why the findings keep coming: %s",
			at, Punctuated(oneLine(lk.Question)), Punctuated(oneLine(lk.Recommendation)), Punctuated(oneLine(lk.Reading)))
	}
	line := "**Fresh look:** the review goes on. " + Punctuated(oneLine(lk.Reading))
	if len(lk.Rules) > 0 {
		var rules []string
		for _, c := range lk.Rules {
			rules = append(rules, "`"+short(c)+"`")
		}
		line += " Rules that changed on its target account for the counts: " + strings.Join(rules, ", ") + "."
	}
	return line
}

// short is a commit's first twelve characters.
func short(oid string) string {
	if len(oid) > 12 {
		return oid[:12]
	}
	return oid
}
