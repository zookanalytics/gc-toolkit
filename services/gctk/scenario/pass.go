package scenario

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/promptfoo"
	"github.com/zookanalytics/gc-toolkit/services/gctk/observation"
)

// repairKey is the scenario a repair task repairs.
var repairKey = ledger.Declare("scenario_repair", ledger.String,
	"The lesson scenario whose judge a task repairs, on the task gctk scenario run files in the pack's home rig "+
		"when a due scenario's judge fails its proofs. A pass files no second task for the scenario while one is "+
		"open. Written once, when the task is filed, and never cleared.")

// The categories of the observations a pass files.
const (
	// CategoryFailed is a scenario whose check confirmed a failure with the
	// rule, which raises its lesson's mistake again.
	CategoryFailed = "scenario-check-failed"
	// CategoryUnneeded is a rule whose scenarios each failed none of 15 runs
	// without it on a new model, evidence for the retirement pass.
	CategoryUnneeded = "rule-not-needed"
)

// LockFile is the pass's lock, in the city's .gc/runtime/packs/gc-toolkit.
const LockFile = "scenario-pass.lock"

// City is Gas City as a pass reaches it: the mail it sends when nothing else
// would tell the operator.
type City interface {
	SendMail(ctx context.Context, m gascity.MailSend) (gascity.MailSent, error)
}

// Pass is one pass of the scenarios' checks, which the order lesson-scenarios
// runs once a day: it runs what each due scenario's check owes, then applies
// one rule to each scenario's outcome (specs/tk-zlot608.22/design.md, section
// 6).
type Pass struct {
	Suite
	City City
	// Locks is the directory of the pass's lock.
	Locks string
	// CLIs is the version of each CLI a run may start, which each eval's
	// tags name.
	CLIs map[string]string
	// Out takes a line for each thing the pass does.
	Out io.Writer
}

// Outcome is what a pass did.
type Outcome struct {
	// Held names the pass that held the lock, when another did.
	Held string
	// Due is the scenarios that were due.
	Due int
	// Evals is each eval the pass ran, and Graded and Errored its results.
	Evals           []string
	Graded, Errored int
	// Filed is each bead the pass filed.
	Filed []string
	// Mailed is whether the pass mailed the operator.
	Mailed bool
	// Stopped is whether the pass reached its Deadline, and Left each
	// scenario still due then, with why.
	Stopped bool
	Left    map[string]string
}

// ask is one eval a pass runs: the scenarios it runs, at one commit on one
// model, and which runs.
type ask struct {
	kind, side, commit, model string
	repeat                    int
	names                     []string
}

// Deadline bounds a pass's evals, counted from its start. A pass that reaches
// it stops the eval it runs and starts no other, then reads what that eval
// wrote and files, so a check's runs that finished stay in the store and the
// next pass runs what is still owed. The lesson-scenarios order kills a pass at
// its timeout, which the order's suite holds a quarter hour past Deadline, so
// the pass stops its own eval and files before the order's kill could stop it
// part way. The suite's runs take hours only at hundreds of scenarios
// (specs/tk-zlot608.22/design.md, section 6), so a pass that reaches Deadline
// is one whose runs hang to launch.sh's limit, and a shorter value only
// leaves more runs to the next day's pass.
const Deadline = 5*time.Hour + 45*time.Minute

// Run makes one pass. A pass that cannot read the store mails the operator
// and returns the error. A pass in which promptfoo did not run an eval, as when
// its configuration does not load, files what the store holds, then mails the
// operator and returns an error. A pass whose every run errored mails the
// operator.
func (p *Pass) Run(ctx context.Context) (Outcome, error) {
	var out Outcome
	release, holder, err := p.lock()
	if err != nil {
		return out, err
	}
	if release == nil {
		out.Held = holder
		p.say("another pass holds the lock: %s", holder)
		return out, nil
	}
	defer release()

	r, err := p.Read(ctx)
	if err != nil {
		var se *StoreError
		if errors.As(err, &se) {
			out.Mailed = p.unreadable(ctx, "ran nothing", err)
		}
		return out, err
	}
	for _, st := range r.States {
		if len(st.Due) > 0 {
			out.Due++
		}
	}
	p.say("%d of %s due", out.Due, plural(len(r.States), "scenario"))

	asked := map[string]bool{} // scenarios whose proofs this pass graded
	stuck := map[string]bool{} // scenarios an eval of this pass graded nothing for
	repairs := map[string]string{}
	var unrun []string // each eval promptfoo did not run, with why
	evals, stop := context.WithTimeout(ctx, Deadline)
	defer stop()
rounds:
	for evals.Err() == nil {
		asks, err := p.asks(r, asked, stuck, repairs)
		if err != nil {
			return out, err
		}
		if len(asks) == 0 {
			break
		}
		for _, a := range asks {
			if err := ctx.Err(); err != nil {
				return out, err
			}
			if evals.Err() != nil {
				break rounds
			}
			before := r.History.seen()
			runErr := p.Store.Eval(evals, promptfoo.Run{Args: p.args(a), Env: []string{"SCENARIO_REF=" + a.commit}})
			if err := r.History.Refresh(ctx, p.Store); err != nil {
				se := &StoreError{err}
				out.Mailed = p.unreadable(ctx, "stopped after an eval, before it filed what its runs found", se)
				return out, se
			}
			fresh := r.History.newRuns(before)
			gradedOf := map[string]int{}
			wrote := map[string]bool{}
			gradedRuns := 0
			for _, run := range fresh {
				wrote[run.Eval] = true
				if run.Errored {
					out.Errored++
				} else {
					out.Graded++
					gradedRuns++
					gradedOf[run.Scenario]++
				}
			}
			for id := range wrote {
				out.Evals = append(out.Evals, id)
			}
			for _, name := range a.names {
				if gradedOf[name] == 0 {
					stuck[name] = true
				}
				if a.kind == KindCheck && a.side == SideProof {
					asked[name] = true
				}
			}
			line := fmt.Sprintf("ran %s of %s at %s on %s: %d graded, %d errored", a.what(), strings.Join(a.names, ", "),
				short(a.commit), a.model, gradedRuns, len(fresh)-gradedRuns)
			if runErr != nil {
				line += fmt.Sprintf(" (%v)", runErr)
				// An eval that the pass's deadline or its caller stopped is
				// not one promptfoo failed to run.
				if evals.Err() == nil {
					unrun = append(unrun, fmt.Sprintf("%s of %s: %v", a.what(), strings.Join(a.names, ", "), runErr))
				}
			}
			p.say("%s", line)
		}
		r.restate(p.Checkout, p.Now())
	}
	if evals.Err() != nil && ctx.Err() == nil {
		r.restate(p.Checkout, p.Now())
		out.Stopped, out.Left = true, map[string]string{}
		for _, st := range r.States {
			if len(st.Due) > 0 {
				out.Left[st.Scenario.Name] = strings.Join(st.Due, "; ")
			}
		}
		p.say("the pass reached its deadline of %s, and the next pass runs what is still owed", Deadline)
	}

	filed, err := p.settle(r, repairs)
	out.Filed = filed
	if err != nil {
		return out, err
	}
	if len(unrun) > 0 {
		out.Mailed = p.mail(ctx, "lesson-scenarios-eval", "Lesson scenarios: promptfoo did not run an eval of today's pass",
			fmt.Sprintf("promptfoo did not run %s of today's pass of the lesson scenarios' checks, so those checks did not "+
				"move: %s\n\nEach check still owes its runs, and the next pass runs them again in a day; "+
				"`gc order run lesson-scenarios` runs them at once.", plural(len(unrun), "eval"), strings.Join(unrun, "; ")))
		return out, fmt.Errorf("promptfoo did not run %s: %s", plural(len(unrun), "eval"), strings.Join(unrun, "; "))
	}
	if len(out.Evals) > 0 && out.Graded == 0 && out.Errored > 0 {
		out.Mailed = p.mail(ctx, "lesson-scenarios-errored", "Lesson scenarios: every run of today's pass errored",
			fmt.Sprintf("Each of the %s that today's pass of the lesson scenarios' checks started errored, so no check moved: "+
				"evals %s. A refused login errors every run. Each check still owes the runs, and the next pass runs them "+
				"again in a day; `gc order run lesson-scenarios` runs them at once.", plural(out.Errored, "run"),
				strings.Join(out.Evals, ", ")))
	}
	return out, nil
}

// asks is each eval the due scenarios' checks owe now. A check whose proofs
// no grading decided grades them first. A void check, whose judge failed its
// proofs, waits while its repair task is open, and otherwise grades its
// proofs again once a pass. A check whose proofs held runs what it owes with
// the rule and without it. A scenario an eval of this pass graded nothing for
// waits for the next pass.
func (p *Pass) asks(r *Reading, asked, stuck map[string]bool, repairs map[string]string) ([]ask, error) {
	type group struct {
		kind, side, commit, model string
		repeat                    int
	}
	byGroup := map[group][]string{}
	var order []group
	add := func(g group, name string) {
		if _, ok := byGroup[g]; !ok {
			order = append(order, g)
		}
		byGroup[g] = append(byGroup[g], name)
	}
	for _, st := range r.States {
		name := st.Scenario.Name
		if len(st.Due) == 0 || stuck[name] {
			continue
		}
		w := st.Work(r.Head)
		proofs := group{kind: KindCheck, side: SideProof, commit: w.Commit, model: w.Model, repeat: 1}
		switch w.ProofsVerdict() {
		case ProofsOwed:
			if !asked[name] {
				add(proofs, name)
			}
		case ProofsVoid:
			id, err := p.repair(name, repairs)
			if err != nil {
				return nil, err
			}
			if id == "" && !asked[name] {
				add(proofs, name)
			}
		case ProofsHeld:
			with, without := w.Owed(st.Rule)
			if with > 0 {
				add(group{kind: KindCheck, side: SideWith, commit: w.Commit, model: w.Model, repeat: with}, name)
			}
			if without > 0 {
				add(group{kind: KindRule, side: SideWithout, commit: w.Commit, model: w.Model, repeat: without}, name)
			}
		}
	}
	asks := make([]ask, 0, len(order))
	for _, g := range order {
		asks = append(asks, ask{kind: g.kind, side: g.side, commit: g.commit, model: g.model, repeat: g.repeat, names: byGroup[g]})
	}
	return asks, nil
}

// what names an ask's runs, as a line says it.
func (a ask) what() string {
	switch {
	case a.side == SideProof:
		return "the proofs"
	case a.side == SideWithout:
		return fmt.Sprintf("%s without the rule", plural(a.repeat, "run"))
	}
	return fmt.Sprintf("%s with the rule", plural(a.repeat, "run"))
}

// args is an ask's eval: the scenarios its pattern matches, the side, the
// repeat count, the model and the tags.
func (p *Pass) args(a ask) []string {
	names := make([]string, len(a.names))
	for i, n := range a.names {
		names[i] = regexp.QuoteMeta(n)
	}
	match := "(" + strings.Join(names, "|") + ")"
	var args []string
	if a.side == SideProof {
		args = []string{"-c", "proofs.yaml", "--filter-pattern", "^" + match + " (fails its failing|passes its passing) proof$"}
	} else {
		args = []string{"-c", "promptfooconfig.yaml", "--filter-pattern", "^" + match + "$",
			"--filter-providers", "^" + a.side + "$", "--repeat", fmt.Sprint(a.repeat)}
	}
	args = append(args, "--var", "model="+a.model, "--tag", "commit="+a.commit, "--tag", "kind="+a.kind)
	clis := make([]string, 0, len(p.CLIs))
	for cli := range p.CLIs {
		clis = append(clis, cli)
	}
	slices.Sort(clis)
	for _, cli := range clis {
		args = append(args, "--tag", cli+"="+p.CLIs[cli])
	}
	return append(args, "--no-progress-bar", "--no-table")
}

// repair is the open task that repairs the scenario's judge, "" when none is
// open, read once a pass.
func (p *Pass) repair(name string, repairs map[string]string) (string, error) {
	if id, ok := repairs[name]; ok {
		return id, nil
	}
	rows, err := p.Ledger.Find(ledger.Matching(repairKey, name))
	if err != nil {
		return "", fmt.Errorf("the repair tasks of %s did not read: %w", name, err)
	}
	repairs[name] = ""
	for _, r := range rows {
		if r.Status() != "closed" {
			repairs[name] = r.ID
			break
		}
	}
	return repairs[name], nil
}

// settle applies one rule to each scenario's outcome: an observation for a
// confirmed failure, a repair task for a void judge unless one is open, and
// an observation for a rule whose scenarios each failed none of 15 runs
// without it on a new model, when its lesson closed proved. Each finds its
// bead first, so a pass that ended before it settled is settled by the next.
func (p *Pass) settle(r *Reading, repairs map[string]string) ([]string, error) {
	var filed []string
	note := func(id, title string) {
		filed = append(filed, id)
		p.say("filed %s: %s", id, title)
	}
	byLesson := map[string][]*State{}
	var lessons []string
	for _, st := range r.States {
		sc := st.Scenario
		if _, ok := byLesson[sc.Lesson]; !ok {
			lessons = append(lessons, sc.Lesson)
		}
		byLesson[sc.Lesson] = append(byLesson[sc.Lesson], st)
		if c := st.Last; c != nil && !c.Proving {
			if fails, ran := c.Confirmed(); ran && fails >= confirmedAt {
				o := failedObservation(sc, c, fails)
				id, isNew, err := observation.File(p.Ledger, o)
				if err != nil {
					return filed, err
				}
				if isNew {
					note(id, o.Title)
				}
			}
		}
		if st.Open != nil && st.Resume && st.Open.ProofsVerdict() == ProofsVoid {
			open, err := p.repair(sc.Name, repairs)
			if err != nil || open != "" {
				if err != nil {
					return filed, err
				}
				continue
			}
			f := p.Ledger.File(fmt.Sprintf("fix(scenario): repair the judge of scenario %s, which failed its proofs", sc.Name), "task")
			f.Description(repairBody(sc, st.Open))
			repairKey.Set(f, sc.Name)
			id, err := p.Ledger.Create(f)
			if err != nil {
				return filed, fmt.Errorf("the repair task of %s did not file: %w", sc.Name, err)
			}
			repairs[sc.Name] = id
			note(id, "repair the judge of scenario "+sc.Name)
		}
	}
	for _, lesson := range lessons {
		if !r.Lessons[lesson].proved() {
			continue
		}
		sts := byLesson[lesson]
		unneeded := true
		for _, st := range sts {
			c := st.Last
			if c == nil || c.Proving || c.Model != st.Model {
				unneeded = false
				break
			}
			w := graded(c.Without)
			if len(w) < ruleRuns+ruleMore || count(w[:ruleRuns+ruleMore], failsWithout) > 0 {
				unneeded = false
				break
			}
		}
		if !unneeded {
			continue
		}
		o := unneededObservation(lesson, sts)
		id, isNew, err := observation.File(p.Ledger, o)
		if err != nil {
			return filed, err
		}
		if isNew {
			note(id, o.Title)
		}
	}
	return filed, nil
}

// failedObservation is the observation a confirmed failure files, which
// raises its lesson's mistake again.
func failedObservation(sc *Scenario, c *Check, fails int) observation.Observation {
	first := graded(c.With)[:checkRuns]
	counts := fmt.Sprintf("failed %d of its %d runs, then %d of %d confirming runs", count(first, failsWith), checkRuns, fails, confirmingRuns)
	return observation.Observation{
		Title: fmt.Sprintf("lesson %s's mistake came back in scenario %s, which %s on %s (check:%s@%s)",
			sc.Lesson, sc.Name, counts, c.Model, sc.Name, short(c.Commit)),
		Statement: fmt.Sprintf("Lesson %s's mistake shows again in its scenario %s, with the lesson's rule in the "+
			"agent's instructions: on %s, at commit %s, the scenario %s.", sc.Lesson, sc.Name, c.Model, c.Commit, counts),
		Quote: fmt.Sprintf("Scenario promptfoo/scenarios/%s on the agent class %s (%s), commit %s: %s. Evals %s.",
			sc.Name, sc.Role, c.Model, c.Commit, counts, strings.Join(evalIDs(c.With), ", ")),
		Norm:       fmt.Sprintf("Reopen lesson %s as raised again, and have its next fix read the failing outputs first.", sc.Lesson),
		Category:   CategoryFailed,
		Scope:      "agent:" + sc.Role,
		Source:     "check",
		Directive:  "standing",
		Provenance: fmt.Sprintf("check:%s@%s:%s", sc.Name, c.Commit, c.Model),
	}
}

// unneededObservation is the observation a rule's checks without it file
// when each scenario failed none of 15 runs.
func unneededObservation(lesson string, sts []*State) observation.Observation {
	var names, models, evals []string
	role := ""
	for _, st := range sts {
		names = append(names, st.Scenario.Name)
		if !slices.Contains(models, st.Model) {
			models = append(models, st.Model)
		}
		evals = append(evals, evalIDs(st.Last.Without)...)
		role = st.Scenario.Role
	}
	model := strings.Join(models, ", ")
	return observation.Observation{
		Title: fmt.Sprintf("lesson %s's rule was not needed in its scenarios on %s (check:%s:without-rule:%s)",
			lesson, model, lesson, model),
		Statement: fmt.Sprintf("On %s, each scenario of lesson %s failed none of 15 runs without its rule: %s. The "+
			"new model no longer makes the mistake in them, which is evidence for the retirement pass's question "+
			"of whether the rule still binds. It retires nothing by itself.", model, lesson, strings.Join(names, ", ")),
		Quote:      fmt.Sprintf("Scenarios %s, each 0 of 15 runs failed without the rule on %s. Evals %s.", strings.Join(names, ", "), model, strings.Join(unique(evals), ", ")),
		Category:   CategoryUnneeded,
		Scope:      "agent:" + role,
		Source:     "check",
		Directive:  "standing",
		Provenance: fmt.Sprintf("check:%s:without-rule:%s", lesson, model),
	}
}

// repairBody is the description of a void scenario's repair task.
func repairBody(sc *Scenario, c *Check) string {
	var wrong []string
	for _, r := range c.Proofs {
		if !r.Errored && !r.Passed {
			wrong = append(wrong, fmt.Sprintf("in eval %s its judge did not %s its %s proof", r.Eval,
				map[string]string{"failing": "fail", "passing": "pass"}[r.Proof], r.Proof))
		}
	}
	return fmt.Sprintf(`The judge of the lesson scenario promptfoo/scenarios/%s, which tests lesson %s on the agent class %s, failed its proofs at commit %s: %s.

A check grades a due scenario's proofs before its runs, and a judge that does not fail its failing proof and pass its passing one in both gradings leaves the scenario's check void, so no run counts. Repair the judge (judge.txt), or the proof it misreads, as the gc-toolkit.scenario skill says a judge and its proofs are written, and grade the proofs again before the push:

    cd promptfoo && PROMPTFOO_CONFIG_DIR="$GC_CITY_PATH/.gc/scenarios" ./promptfoo.sh eval -c proofs.yaml --filter-pattern '^%s ' --var model=%s

The repair changes the scenario's files, so the next pass of gctk scenario run checks the scenario again once the repair lands.`,
		sc.Name, sc.Lesson, sc.Role, c.Commit, strings.Join(unique(wrong), "; "), regexp.QuoteMeta(sc.Name), c.Model)
}

// evalIDs is each eval runs came from, once.
func evalIDs(runs []Run) []string {
	ids := make([]string, len(runs))
	for i, r := range runs {
		ids[i] = r.Eval
	}
	return unique(ids)
}

// unique is each of xs once, in its first place.
func unique(xs []string) []string {
	var out []string
	for _, x := range xs {
		if !slices.Contains(out, x) {
			out = append(out, x)
		}
	}
	return out
}

// unreadable mails the operator that the pass could not read the store, with
// what the pass did, and says whether it sent or found the mail.
func (p *Pass) unreadable(ctx context.Context, did string, err error) bool {
	return p.mail(ctx, "lesson-scenarios-store", "Lesson scenarios: the pass could not read the store",
		fmt.Sprintf("Today's pass of the lesson scenarios' checks %s: %v\n\nThe next pass tries again in a day. "+
			"`gc order run lesson-scenarios` tries at once.", did, err))
}

// mail sends the operator a message, once while an earlier one with its key
// is live, and says whether it sent or found one.
func (p *Pass) mail(ctx context.Context, key, subject, body string) bool {
	sent, err := p.City.SendMail(ctx, gascity.MailSend{To: "human", Subject: subject, Body: body, Dedup: key})
	if err != nil {
		p.say("the mail to the operator did not send: %v", err)
		return false
	}
	if sent.Already {
		p.say("the operator's mailbox holds this pass's mail already: %s", subject)
	} else {
		p.say("mailed the operator: %s", subject)
	}
	return true
}

func (p *Pass) say(format string, a ...any) {
	if p.Out != nil {
		fmt.Fprintf(p.Out, format+"\n", a...)
	}
}

// The pass's lock is one flock(2) on LockFile in Locks, taken without waiting
// before the pass reads the store and held to its end. So of passes that
// overlap, the order's and one run by hand, one runs and files, and each
// other ends at once. The kernel releases the lock when its holder ends,
// however it ends, and Go opens the file close-on-exec, so no eval the pass
// starts carries it.
func (p *Pass) lock() (func(), string, error) {
	if p.Locks == "" {
		return nil, "", errors.New("no directory for the pass's lock was named")
	}
	if err := os.MkdirAll(p.Locks, 0o755); err != nil {
		return nil, "", fmt.Errorf("the directory of the pass's lock, %s, could not be made: %w", p.Locks, err)
	}
	path := filepath.Join(p.Locks, LockFile)
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, "", fmt.Errorf("the pass's lock %s could not be opened: %w", path, err)
	}
	fd := int(f.Fd())
	for {
		err = syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB)
		if !errors.Is(err, syscall.EINTR) {
			break
		}
	}
	switch {
	case errors.Is(err, syscall.EWOULDBLOCK):
		_ = f.Close()
		holder := "a pass that has not named itself yet"
		if raw, rerr := os.ReadFile(path); rerr == nil && strings.TrimSpace(string(raw)) != "" {
			holder = strings.TrimSpace(string(raw))
		}
		return nil, holder, nil
	case err != nil:
		_ = f.Close()
		return nil, "", fmt.Errorf("the pass's lock %s could not be taken: %w", path, err)
	}
	_ = f.Truncate(0)
	_, _ = f.WriteAt([]byte(fmt.Sprintf("pid %d since %s\n", os.Getpid(), time.Now().UTC().Format(time.RFC3339))), 0)
	return func() {
		_ = f.Truncate(0)
		_ = syscall.Flock(fd, syscall.LOCK_UN)
		_ = f.Close()
	}, "", nil
}
