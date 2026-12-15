package review

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/git"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// A step of a review run writes its output once, before it closes, and Gas
// City keeps it as the step's gc.output_json. The write is native. What the
// review domain adds is the check before it: an output the pass rule would
// read as not written, or one that names another iteration, another head or a
// finding no lane raised, would spend an attempt on a step's slip, and a
// triage output whose checks are not an array stops the run, because its
// fan-out cannot read it. So the step's text runs gctk review output, which
// reads what the step wrote and prints it as the store keeps it, or refuses it
// with the reason, and the step writes what it printed.
//
// A correctness lane's approve carries the guidance-edit guard. A change that
// edits its own review guidance, review-checks.toml or a docs/review-*.md, was
// reviewed under that edit, since every reader takes the guidance at the commit
// it judges, so its approve names the edit to the person who approves the
// merge: it is refused until needs_you says what the edit changes about the
// review. Paths that cannot be listed leave the edit unchecked, and needs_you
// then says so, so the approver reads the diff for one.

// OutputRequest is one step's output to check: the step's bead, the text the
// step wrote, the checkouts that can read the reviewed commit, the reader of
// the withdrawal filed on a bead for a head, open or closed, "" when none is,
// which the pr domain answers (pr.WithdrawalFor), and the reader of the
// person's post on the PR at pr that an ask's reason names, "" when it names
// none, which the pr domain answers too (pr.PostNamed).
type OutputRequest struct {
	Step       string
	Raw        []byte
	Repos      []string
	Withdrawal func(bead, head string) (string, error)
	Post       func(reason, pr string) string
}

// Refused is the error of an output the step must write again: why.
type Refused struct{ Why string }

func (e *Refused) Error() string { return e.Why }

func refuse(format string, args ...any) error { return &Refused{Why: fmt.Sprintf(format, args...)} }

// Output checks the output a step wrote and returns it as the store keeps it:
// compact JSON in the shape the step writes, naming the iteration it runs in.
// A read that fails returns the store's error.
func Output(l *ledger.Ledger, req OutputRequest) ([]byte, error) {
	st, err := ReadStep(l, req.Step)
	if err != nil {
		return nil, err
	}
	if st.Output == "" {
		return nil, refuse("%s (%s) is not a step that writes an output: triage, a lane, rule-and-repair and a fresh look do",
			st.ID, st.Ref)
	}
	var head struct {
		Review    *string `json:"review"`
		Iteration int     `json:"iteration"`
	}
	if err := json.Unmarshal(req.Raw, &head); err != nil {
		return nil, refuse("the output is not one JSON object: %v", err)
	}
	if head.Review == nil || *head.Review != st.Output {
		got := "none"
		if head.Review != nil {
			got = fmt.Sprintf("%q", *head.Review)
		}
		return nil, refuse("%s writes a %s output, so its review field reads %q, not %s", st.ID, st.Output, st.Output, got)
	}
	if head.Iteration != 0 && head.Iteration != st.Iteration {
		return nil, refuse("%s runs in iteration %d, and the output names iteration %d", st.ID, st.Iteration, head.Iteration)
	}
	run, n := st.Run, st.Iteration
	var v any
	switch st.Output {
	case OutputTriage:
		v, err = triageOutput(run, n, req)
	case OutputLane:
		v, err = laneOutput(run, n, req)
	case OutputRepair:
		v, err = repairOutput(l, st, req)
	case OutputLook:
		v, err = lookOutput(run, n, req)
	}
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}

// decode reads raw into v in the shape, refusing a field the shape does not
// name, as the run's reader does.
func decode(raw []byte, v any, what string) error {
	if err := strict(string(raw), v); err != nil {
		return refuse("the %s output does not read in its shape (services/gctk/review/run.go): %v", what, err)
	}
	return nil
}

// triageOutput checks triage's output. A head ruled material keeps the
// approvals given before it only until the landing order carries out the
// withdrawal triage files for it, so the output stands only once that
// withdrawal is on the bead that owns the PR, open or closed.
func triageOutput(run *Run, n int, req OutputRequest) (*Triage, error) {
	var t Triage
	if err := decode(req.Raw, &t, OutputTriage); err != nil {
		return nil, err
	}
	t.Iteration = n
	if want := run.HeadOf(n); t.Head != want {
		return nil, refuse("iteration %d judges %s, and the output names the head %q", n, want, t.Head)
	}
	seen := map[string]bool{}
	for _, p := range t.Checks {
		switch {
		case !ValidName(p.Check):
			return nil, refuse("a pick names the check %q, which is not a check's name", p.Check)
		case seen[strings.ToLower(p.Check)]:
			return nil, refuse("the check %s is picked twice", p.Check)
		case p.Head != t.Head:
			return nil, refuse("the %s pick names the head %q, not the head triage judged, %s", p.Check, p.Head, t.Head)
		}
		seen[strings.ToLower(p.Check)] = true
	}
	if t.Checks == nil {
		t.Checks = []Pick{}
	}
	if t.Material {
		if req.Withdrawal == nil {
			return nil, errors.New("no reader of withdrawals was given, so a material ruling cannot be checked")
		}
		id, err := req.Withdrawal(run.PRBead, t.Head)
		if err != nil {
			return nil, err
		}
		if id == "" {
			return nil, refuse("triage rules %s material, and no withdrawal for it is filed on %s: withdraw the approvals "+
				"given before it (review-run.sh withdraw), then write the output", t.Head, run.PRBead)
		}
	}
	return &t, nil
}

func laneOutput(run *Run, n int, req OutputRequest) (*Lane, error) {
	var ln Lane
	if err := decode(req.Raw, &ln, OutputLane); err != nil {
		return nil, err
	}
	ln.Iteration = n
	it := run.Iterations[n]
	if it == nil || it.Triage == nil {
		return nil, refuse("triage has written nothing in iteration %d, so no lane runs there", n)
	}
	if !slices.ContainsFunc(it.Triage.Checks, func(p Pick) bool { return strings.EqualFold(p.Check, ln.Check) }) {
		return nil, refuse("triage did not pick %q in iteration %d", ln.Check, n)
	}
	if ln.Head != it.Triage.Head {
		return nil, refuse("the %s lane of iteration %d reviews %s, and the output names the head %q", ln.Check, n, it.Triage.Head, ln.Head)
	}
	if ln.Verdict != VerdictApprove && ln.Verdict != VerdictRequestChanges {
		return nil, refuse("the verdict reads %q, not %s or %s", ln.Verdict, VerdictApprove, VerdictRequestChanges)
	}
	ids := map[string]bool{}
	blocking := 0
	for i := range ln.Findings {
		f := &ln.Findings[i]
		switch {
		case strings.TrimSpace(f.ID) == "":
			return nil, refuse("a finding names no id, so no ruling can answer it")
		case ids[f.ID]:
			return nil, refuse("the finding id %s is used twice", f.ID)
		case strings.TrimSpace(f.Locus) == "" || strings.TrimSpace(f.Message) == "":
			return nil, refuse("finding %s needs its locus and its message", f.ID)
		}
		ids[f.ID] = true
		if why := contract(f, ln.Check); why != "" {
			return nil, refuse("finding %s: %s", f.ID, why)
		}
		if f.Severity != "P2" {
			blocking++
		}
	}
	switch {
	case ln.Verdict == VerdictApprove && blocking > 0:
		return nil, refuse("an approve carries no blocking finding, and this set carries %d: a P0, a P1 or a finding with no grade", blocking)
	case ln.Verdict == VerdictRequestChanges && blocking == 0:
		return nil, refuse("request-changes needs a blocking finding, and this set carries none; when only P2s remain, the lane approves")
	}
	if ln.Findings == nil {
		ln.Findings = []Finding{}
	}
	if why := visual(&ln); why != "" {
		return nil, refuse("%s", why)
	}
	if strings.EqualFold(ln.Check, "correctness") && ln.Verdict == VerdictApprove && strings.TrimSpace(ln.NeedsYou) == "" {
		edits, err := GuidanceEdits(IndexSources{Repos: req.Repos}, run.Target, ln.Head)
		switch {
		case err != nil:
			ln.NeedsYou = fmt.Sprintf("The paths this change touches could not be listed (%v), so whether it edits its own review "+
				"guidance (review-checks.toml, docs/review-*.md) is unchecked; read its diff for such an edit before you approve the merge.", err)
		case len(edits) > 0:
			return nil, refuse("this change edits its own review guidance (%s), and its review ran under that edit, since every "+
				"reader takes the guidance at the commit it judges. A correctness approve names the edit to the person who approves "+
				"the merge: write needs_you saying what the edit changes about the review", strings.Join(edits, ", "))
		}
	}
	return &ln, nil
}

// repairOutput checks rule-and-repair's output: a ruling for every finding a
// lane raised and every ask the round can take, each standing by checkRuling,
// and each finding that restates an earlier one by checkRestates. A ruling that
// settles a question rules an ask that carries a person's post on the PR, since
// the question is answered with that post. The gate a ruling names, in gate or
// settles, is kept trimmed, so the round's post and the run's record read the
// gate the check read. The output's look is the fresh look the run's account
// calls for once the round's rulings are in it (Converge), whatever the step
// wrote there.
func repairOutput(l *ledger.Ledger, st *Step, req OutputRequest) (*Repair, error) {
	run, n := st.Run, st.Iteration
	var rp Repair
	if err := decode(req.Raw, &rp, OutputRepair); err != nil {
		return nil, err
	}
	rp.Iteration = n
	for i := range rp.Rulings {
		r := &rp.Rulings[i]
		r.Gate, r.Settles = strings.TrimSpace(r.Gate), strings.TrimSpace(r.Settles)
	}
	it := run.Iterations[n]
	if it == nil || it.Triage == nil {
		return nil, refuse("triage has written nothing in iteration %d, so there is nothing to rule", n)
	}
	if rp.Head != it.Triage.Head {
		return nil, refuse("iteration %d judged %s, and the output names the head %q", n, it.Triage.Head, rp.Head)
	}
	asks, err := AsksOn(l, run.PRBead)
	if err != nil {
		return nil, err
	}
	declined := earlierDeclines(run, n)
	subjects := map[subject]bool{}
	for _, r := range rp.Rulings {
		if err := checkRuling(r, it, asks, declined); err != nil {
			return nil, err
		}
		if err := checkRestates(r, run, n); err != nil {
			return nil, err
		}
		if subjects[r.subject()] {
			return nil, refuse("%s is ruled twice", r.Subject())
		}
		subjects[r.subject()] = true
		if r.Ask != "" && strings.TrimSpace(r.Settles) != "" {
			if req.Post == nil {
				return nil, errors.New("no reader of the posts an ask names was given, so a settled question cannot be checked")
			}
			i := slices.IndexFunc(asks, func(a Ask) bool { return a.ID == r.Ask })
			if req.Post(asks[i].Reason, st.PR()) == "" {
				return nil, refuse("%s settles the question at %s, and it carries no person's post on the PR to answer "+
					"the question with", r.Subject(), r.Settles)
			}
		}
	}
	for _, ln := range it.Lanes {
		for _, f := range ln.Findings {
			if !subjects[Ruling{Check: ln.Check, Finding: f.ID}.subject()] {
				return nil, refuse("%s finding %s is not ruled", ln.Check, f.ID)
			}
		}
	}
	for _, a := range asks {
		if a.Takeable() && !subjects[Ruling{Ask: a.ID}.subject()] {
			return nil, refuse("ask %s is open and nothing holds it, so the round rules it", a.ID)
		}
	}
	if err := checkSettles(l, run.PRBead, rp.Rulings); err != nil {
		return nil, err
	}
	if rp.Pushed != "" && !git.IsObjectID(rp.Pushed) {
		return nil, refuse("the push %q is not a full object name", rp.Pushed)
	}
	if rp.Rulings == nil {
		rp.Rulings = []Ruling{}
	}
	rp.Look = []LookDue{}
	ruled := *run
	ruled.Iterations = maps.Clone(run.Iterations)
	round := *it
	round.Repair = &rp
	ruled.Iterations[n] = &round
	if Converge(&ruled, n).Due {
		rp.Look = []LookDue{{Head: rp.Head}}
	}
	return &rp, nil
}

// checkRestates is why a ruling's restates does not stand, nil when it names
// none or stands: only a lane's finding restates one, and it names a finding a
// lane raised in an earlier round of the run, which that round ruled must-fix,
// so it came back after a fix.
func checkRestates(r Ruling, run *Run, n int) error {
	ref := r.Restates
	switch {
	case ref == nil:
		return nil
	case r.Ask != "":
		return refuse("%s names a finding it restates, and only a lane's finding restates one", r.Subject())
	case ref.Iteration < 1 || ref.Iteration >= n:
		return refuse("%s restates %s, and only a finding of an earlier round, from 1 to %d, comes back", r.Subject(), ref, n-1)
	}
	earlier := run.Iterations[ref.Iteration]
	if earlier == nil {
		return refuse("%s restates %s, and round %d wrote nothing", r.Subject(), ref, ref.Iteration)
	}
	ln, ok := lane(earlier, ref.Check)
	if !ok || !slices.ContainsFunc(ln.Findings, func(f Finding) bool { return f.ID == ref.Finding }) {
		return refuse("%s restates %s, which no lane of that round raised", r.Subject(), ref)
	}
	if earlier.Repair == nil {
		return refuse("%s restates %s, which that round never ruled", r.Subject(), ref)
	}
	was, ok := rulingOf(earlier.Repair.Rulings, func(e Ruling) bool { return e.rulesFinding(ref.Check, ref.Finding) })
	switch {
	case !ok:
		return refuse("%s restates %s, which that round left unruled, so no fix of it came before", r.Subject(), ref)
	case was.Ruling != RulingMustFix:
		return refuse("%s restates %s, which that round ruled %s, not must-fix, so no fix of it came before", r.Subject(), ref,
			was.Ruling)
	}
	return nil
}

// lookOutput checks a fresh look's output: the round's own look, which its
// repair called for, at the head the round judged, with a verdict of continue
// or stop and its reading. A stop carries its recommendation and its question.
// A continue goes against the account's call only by naming each commit, a
// full object name, that the reading gives as the cause, which the record
// holds to the rules that changed on the PR's target (RecordLook), and never at
// the run's last round. The gate is the record's to fill in, so the look writes
// none.
func lookOutput(run *Run, n int, req OutputRequest) (*Look, error) {
	var lk Look
	if err := decode(req.Raw, &lk, OutputLook); err != nil {
		return nil, err
	}
	lk.Iteration = n
	it := run.Iterations[n]
	if it == nil || it.Triage == nil || it.Repair == nil || len(it.Repair.Look) == 0 {
		return nil, refuse("round %d's repair called for no fresh look, so none runs there", n)
	}
	if lk.Head != it.Triage.Head {
		return nil, refuse("round %d judged %s, and the output names the head %q", n, it.Triage.Head, lk.Head)
	}
	acct := Converge(run, n)
	lk.Reading, lk.Recommendation, lk.Question = strings.TrimSpace(lk.Reading), strings.TrimSpace(lk.Recommendation),
		strings.TrimSpace(lk.Question)
	switch {
	case lk.Verdict != LookContinue && lk.Verdict != LookStop:
		return nil, refuse("the verdict reads %q, not %s or %s", lk.Verdict, LookContinue, LookStop)
	case lk.Reading == "":
		return nil, refuse("a look writes its reading: why the findings keep coming, and whether that points to the PR's " +
			"approach being wrong overall")
	case lk.Gate != "":
		return nil, refuse("the look names the gate %s, which its record files and fills in", lk.Gate)
	case lk.Verdict == LookStop && (lk.Question == "" || lk.Recommendation == ""):
		return nil, refuse("a stop puts one question to a person, with its recommendation, and this one carries %s",
			missing(lk.Question, lk.Recommendation))
	case lk.Verdict == LookContinue && acct.Last:
		return nil, refuse("round %d is the run's last by its bound, so the look stops the review for a person's answer", n)
	case lk.Verdict == LookContinue && acct.Forced != "" && len(lk.Rules) == 0:
		return nil, refuse("the account forces a question, as %s, so a look sends the review on only by naming the rules "+
			"that changed on its target that caused the counts", acct.Forced)
	}
	for _, c := range lk.Rules {
		if !git.IsObjectID(c) {
			return nil, refuse("the rule %q is not a full object name", c)
		}
	}
	return &lk, nil
}

// missing names what a stop lacks of its question and its recommendation.
func missing(question, recommendation string) string {
	switch {
	case question == "" && recommendation == "":
		return "neither"
	case question == "":
		return "no question"
	}
	return "no recommendation"
}

// contract is why a lane's finding breaks the finding contract, "" when it
// keeps it, with its grade written upper-case: a grade is P0, P1 or P2, and
// every correctness finding carries one; a graded finding names its category
// and its failure scenario; a P0 or a P1 carries a verification that opens
// CONFIRMED or PLAUSIBLE and then the evidence; and a candidate whose
// verification is REFUTED is no finding at any grade. A P2 does not block, and
// a finding with no grade does.
func contract(f *Finding, check string) string {
	f.Severity = strings.ToUpper(strings.TrimSpace(f.Severity))
	verification := strings.TrimSpace(f.Verification)
	switch g := f.Severity; {
	case g != "" && g != "P0" && g != "P1" && g != "P2":
		return fmt.Sprintf("its severity reads %q, not P0, P1 or P2", g)
	case g == "" && strings.EqualFold(check, "correctness"):
		return "it has no severity, and every correctness finding is graded"
	case g != "" && (strings.TrimSpace(f.Category) == "" || strings.TrimSpace(f.FailureScenario) == ""):
		return "a graded finding names its category and its failure_scenario"
	case refutedVerification.MatchString(verification):
		return "its verification is REFUTED, and a refuted candidate is not a finding: leave it out, and keep its refutation in the trail"
	case (g == "P0" || g == "P1") && !confirmedVerification.MatchString(verification):
		return fmt.Sprintf("a %s carries a verification that opens CONFIRMED or PLAUSIBLE and then the evidence", g)
	}
	return ""
}

// visual is why a lane's visual decision does not stand, "" when it does,
// with each modality written lower-case. The demo check records its decision
// on every verdict: none when the change needs no visual, which leaves the
// check nothing to block on and so goes with an approve only, else the
// modality the verdict rests on. That modality names where the PR carries it,
// the URL of the comment that delivered it, or, when the PR does not carry it,
// what stopped it, so the head's comment never names a visual the PR lacks. A
// fallback is a visual delivered in place of the modality that fits, which
// could not be produced here: screenshot or video, costlier than the one
// delivered, from repo-artifact to screenshot to video. It names its comment
// and what stopped the one that fits. No other check records a visual or what
// it covered.
func visual(ln *Lane) string {
	ln.Visual = strings.ToLower(strings.TrimSpace(ln.Visual))
	ln.VisualFallbackFrom = strings.ToLower(strings.TrimSpace(ln.VisualFallbackFrom))
	ln.VisualComment = strings.TrimSpace(ln.VisualComment)
	ln.VisualStoppedBy = strings.TrimSpace(ln.VisualStoppedBy)
	ln.Covered = strings.TrimSpace(ln.Covered)
	if !strings.EqualFold(ln.Check, "demo") {
		if ln.Visual != "" || ln.VisualFallbackFrom != "" || ln.VisualComment != "" || ln.VisualStoppedBy != "" || ln.Covered != "" {
			return fmt.Sprintf("only the demo check records a visual decision and what it covered, and this lane is %s", ln.Check)
		}
		return ""
	}
	cost := map[string]int{"repo-artifact": 1, "screenshot": 2, "video": 3}
	fallback := ln.VisualFallbackFrom != ""
	switch {
	case ln.Visual == "":
		return "the demo check records its visual decision on every verdict: none, repo-artifact, screenshot or video"
	case ln.Visual != "none" && cost[ln.Visual] == 0:
		return fmt.Sprintf("the visual reads %q, not none, repo-artifact, screenshot or video", ln.Visual)
	case ln.Visual == "none" && ln.Verdict != VerdictApprove:
		return "a visual of none says the change needs no visual, which leaves the demo check nothing to block on, so it goes with an approve only"
	case fallback && ln.VisualFallbackFrom != "screenshot" && ln.VisualFallbackFrom != "video":
		return fmt.Sprintf("the visual fallback reads %q, not screenshot or video, the modality that fits", ln.VisualFallbackFrom)
	case fallback && ln.Visual == "none":
		return "a fallback names the modality a delivered visual stands in for, and a visual of none delivers none"
	case fallback && cost[ln.Visual] >= cost[ln.VisualFallbackFrom]:
		return fmt.Sprintf("a fallback is cheaper than the modality it stands in for, so %s cannot be a fallback from %s", ln.Visual, ln.VisualFallbackFrom)
	case ln.Visual == "none" && (ln.VisualComment != "" || ln.VisualStoppedBy != ""):
		return "a visual of none says the change needs no visual, so no comment carries one and nothing stopped one: drop visual_comment and visual_stopped_by"
	case ln.Visual == "none":
		return ""
	case ln.VisualComment != "" && !prComment.MatchString(ln.VisualComment):
		return fmt.Sprintf("visual_comment reads %q, not the URL of a pull request's comment, which a delivery prints", ln.VisualComment)
	case fallback && ln.VisualComment == "":
		return "a fallback is a visual delivered in place of the one that fits, so it names the comment that carries it, visual_comment"
	case fallback && ln.VisualStoppedBy == "":
		return fmt.Sprintf("a fallback says what stopped the %s that fits, visual_stopped_by", ln.VisualFallbackFrom)
	case ln.VisualComment == "" && ln.VisualStoppedBy == "":
		return fmt.Sprintf("a visual of %s says where the PR carries it, visual_comment, the URL of the comment its delivery printed, "+
			"or, when the PR does not carry it, what stopped it, visual_stopped_by", ln.Visual)
	case !fallback && ln.VisualComment != "" && ln.VisualStoppedBy != "":
		return "visual_stopped_by says what stopped the modality that fits, and a delivered visual that is no fallback is that modality: " +
			"name what it could not show in covered"
	}
	return ""
}

// prComment is the URL of a pull request's comment, as GitHub gives it for
// the comment a delivery posts.
var prComment = regexp.MustCompile(`^https://[^/\s]+/[^/\s]+/[^/\s]+/pull/[0-9]+#issuecomment-[0-9]+$`)

var (
	refutedVerification   = regexp.MustCompile(`(?i)^REFUTED([^[:alnum:]]|$)`)
	confirmedVerification = regexp.MustCompile(`(?i)^(CONFIRMED|PLAUSIBLE)[^[:alnum:]]+[^[:space:]]`)
)

// checkRuling is why one ruling of iteration it's round does not stand: a
// subject no lane raised and no ask the round can take, a ruling outside the
// set, a commit that is not a full object name, a must-fix that names neither
// a fixing commit nor a fix in the PR's summary, a commit or a fix in the
// summary on a ruling that changes nothing, a question with no gate, a reason
// that opens with the lead the head's comment prints in front of it, and a fix
// for an ask an earlier round of the run declined, which a later ruling of its
// own overrules only through an ask that carries it.
func checkRuling(r Ruling, it *Iteration, asks []Ask, declined map[string]string) error {
	switch {
	case r.Ask != "" && (r.Check != "" || r.Finding != ""):
		return refuse("a ruling names the ask %s and a lane's finding at once", r.Ask)
	case r.Ask != "":
		if !slices.ContainsFunc(asks, func(a Ask) bool { return a.ID == r.Ask && a.Takeable() }) {
			return refuse("%s is not an ask the round can take: open on the bead, with nothing holding it", r.Subject())
		}
	case r.Check == "" || r.Finding == "":
		return refuse("a ruling names neither an ask nor a lane's check and finding")
	default:
		ln, ok := lane(it, r.Check)
		if !ok || !slices.ContainsFunc(ln.Findings, func(f Finding) bool { return r.rulesFinding(ln.Check, f.ID) }) {
			return refuse("no lane of this iteration raised %s", r.Subject())
		}
	}
	if !slices.Contains(rulings, r.Ruling) {
		return refuse("%s is ruled %q, which is not a ruling (%s)", r.Subject(), r.Ruling, strings.Join(rulings, ", "))
	}
	switch {
	case r.Commit != "" && !git.IsObjectID(r.Commit):
		return refuse("%s names the commit %q, which is not a full object name", r.Subject(), r.Commit)
	case r.Ruling == RulingMustFix && r.Commit == "" && !r.Summary:
		return refuse("%s is ruled must-fix and names no commit that fixes it and no fix in the PR's summary", r.Subject())
	case r.Ruling != RulingMustFix && r.Commit != "":
		return refuse("%s is ruled %s, which changes no code, and names the commit %s", r.Subject(), r.Ruling, r.Commit)
	case r.Ruling != RulingMustFix && r.Summary:
		return refuse("%s is ruled %s, which changes nothing, and says the round fixed it in the PR's summary", r.Subject(), r.Ruling)
	case r.Ruling == RulingQuestion && strings.TrimSpace(r.Gate) == "":
		return refuse("%s is put to a person and names no gate", r.Subject())
	case r.Ruling != RulingQuestion && r.Gate != "":
		return refuse("%s is ruled %s and names the gate %s, which only a question goes to", r.Subject(), r.Ruling, r.Gate)
	case strings.TrimSpace(r.Reason) == "":
		return refuse("%s is ruled %s with no reason", r.Subject(), r.Ruling)
	case opensWith(r.Reason, lead(r)):
		return refuse("%s is ruled %s, and its reason opens with %q, which the head's comment prints in front of it: "+
			"open the reason with the answer itself", r.Subject(), r.Ruling, lead(r))
	}
	if was, ok := declined[r.Ask]; ok && r.Ask != "" && r.Ruling == RulingMustFix {
		return refuse("an earlier round of this run ruled %s %s, so no repair changes code for it; a ruling that overrules that "+
			"comes as an ask of its own, which the round rules must-fix", r.Subject(), was)
	}
	return nil
}

// checkSettles is why the round's rulings do not stand on the questions they
// settle: moot with no gate, a gate settled by a finding's ruling or by a
// question's, a gate two rulings settle, one the round also puts a question
// to, and one that is not an open human gate on the bead that owns the PR
// under a question's key. A read that fails returns the store's error.
func checkSettles(l *ledger.Ledger, bead string, rs []Ruling) error {
	asked := map[string]bool{}
	for _, r := range rs {
		if r.Ruling == RulingQuestion {
			asked[strings.TrimSpace(r.Gate)] = true
		}
	}
	settled := map[string]string{}
	var owner *ledger.Record
	for _, r := range rs {
		gate := strings.TrimSpace(r.Settles)
		switch {
		case gate == "" && r.Moot:
			return refuse("%s is ruled moot and names no gate whose question it makes moot", r.Subject())
		case gate == "":
			continue
		case r.Ask == "":
			return refuse("%s names the gate %s it settles, and only the ruling of an ask for a person's post settles one",
				r.Subject(), gate)
		case r.Ruling == RulingQuestion:
			return refuse("%s is put to a person and names the gate %s it settles, and a question settles none", r.Subject(), gate)
		case settled[gate] != "":
			return refuse("%s and %s both settle the gate %s, which one post answers", settled[gate], r.Subject(), gate)
		case asked[gate]:
			return refuse("%s settles the gate %s, which the round puts a question to", r.Subject(), gate)
		}
		settled[gate] = r.Subject()
		if owner == nil {
			o, err := one(l, bead)
			if err != nil {
				return err
			}
			owner = o
		}
		why, err := openQuestion(l, owner, gate)
		if err != nil {
			return err
		}
		if why != "" {
			return refuse("%s settles %s, which %s", r.Subject(), gate, why)
		}
	}
	return nil
}

// openQuestion says why gate is not a question a review run put to a person
// that holds owner, the bead that owns the PR, and is empty when it is: an
// open human gate under a key QuestionKey opens, with owner's blocks edge onto
// it. A read that fails returns the store's error.
func openQuestion(l *ledger.Ledger, owner *ledger.Record, gate string) (string, error) {
	rows, err := l.Find(ledger.ByID(gate).WithClosed())
	if err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return "the store does not hold", nil
	}
	g := rows[0]
	switch {
	case !strings.EqualFold(g.IssueType(), "gate") || g.AwaitType() != "human":
		return "is no human gate", nil
	case !strings.HasPrefix(g.AwaitID(), QuestionKey):
		return fmt.Sprintf("is keyed %q, which is no question's key (%s<slug>)", g.AwaitID(), QuestionKey), nil
	case g.Status() == "closed":
		return "is closed already", nil
	}
	edges, err := owner.Edges()
	if err != nil {
		return "", &ledger.ReadError{ID: owner.ID, Reason: "its edges did not decode: " + err.Error()}
	}
	if !slices.ContainsFunc(edges, func(e ledger.Edge) bool { return e.Type == ledger.EdgeBlocks && e.ID == gate }) {
		return "does not hold " + owner.ID, nil
	}
	return "", nil
}

// opensWith says whether text opens with the words, word for word, with
// letter case and the punctuation around each word set aside, so "Fixed in
// <commit>." opens with "Fixed" and "Answered, with no change" with
// "Answered".
func opensWith(text, words string) bool {
	got, want := strings.Fields(text), strings.Fields(words)
	if len(want) == 0 || len(got) < len(want) {
		return false
	}
	for i, w := range want {
		if !strings.EqualFold(strings.TrimFunc(got[i], notLetterOrDigit), w) {
			return false
		}
	}
	return true
}

func notLetterOrDigit(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }

// earlierDeclines is each ask an earlier round of the run ruled declined or
// deferred, with that ruling.
func earlierDeclines(run *Run, n int) map[string]string {
	out := map[string]string{}
	for _, m := range slices.Sorted(maps.Keys(run.Iterations)) {
		rp := run.Iterations[m].Repair
		if m >= n || rp == nil {
			continue
		}
		for _, r := range rp.Rulings {
			if r.Ask != "" && (r.Ruling == RulingDeclined || r.Ruling == RulingDeferred) {
				out[r.Ask] = r.Ruling
			}
		}
	}
	return out
}
