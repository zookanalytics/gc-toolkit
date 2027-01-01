// Package arm is gctk's bead arm: a bead armed to start by itself once nothing
// holds it, on a formula, through a pool, or to be handed to a named agent then
// (docs/deferred-dispatch.md). It holds
// the verbs `gctk bead arm`, `gctk bead disarm` and `gctk bead start-armed`,
// what arm refuses, the dispatch lock they hold on a bead, which a hold for
// placement and a wait on other work take too, and the steps the start takes
// on each armed bead. It
// asks waits what holds a bead, the
// arm's record (arm/record) for its arm, and the PR's record (pr/record) whether
// another path delivered a bead's work.
//
// The arm is the one part of deferred dispatch Gas City cannot express: no
// order or command of its pours a formula on a bead once its blockers close
// (docs/warrants.md, "Deferred dispatch residual").
package arm

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm/record"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	prrecord "github.com/zookanalytics/gc-toolkit/services/gctk/pr/record"
	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
)

// The keys the arm reads and does not write. No domain owns any of them: the
// runtime writes the pour's and the route, so each is declared read-only here
// and its definition stays with Gas City.
var (
	routedToKey = ledger.ReadOnly("gc.routed_to", ledger.String,
		"gctk bead arm refuses a routed bead, which is dispatched already.")
	moleculeFailedKey = ledger.ReadOnly("molecule_failed", ledger.String,
		"Gas City's stamp on each bead of a pour that failed part way (markFailed in internal/molecule). "+
			"The start reads it on a root its token titles or gc sling's exit 3 names, and Accept on a root its token titles: "+
			"one that carries true is an attempt that failed, and any other is the pour that landed.")
)

// Arms is the arm's verbs and its start over one store: the store's ledger,
// the Gas City a start slings through, the directory the dispatch locks live
// in, the clock, and who the records it writes name as their actor.
type Arms struct {
	Ledger  *ledger.Ledger
	Runtime gascity.Runtime
	Locks   string
	Now     func() time.Time
	Actor   string
	// Wait is how long arm and disarm wait for a start that holds the bead's
	// lock, lockWait when zero.
	Wait time.Duration

	formulas map[string]string
}

// LockDir is the directory the dispatch locks live in: the city's
// .gc/runtime/packs/gc-toolkit, where Accept's lock lives too, named from the
// city's root so every caller in the city reaches the same file.
func LockDir(rt gascity.Runtime) (string, error) {
	root, err := rt.CityRoot()
	if err != nil {
		return "", fmt.Errorf("%v, and a lock two callers could name as two files excludes nothing", err)
	}
	return root + "/.gc/runtime/packs/gc-toolkit", nil
}

// Request is one arm: the bead, the pool or agent a start slings it to, the
// formula it pours, empty for the target's default, and why. HandOff arms a
// hand-off in place of a pour: the start hands the bead to the named agent
// Target names, in the form that agent takes a bead (HandOffForm).
type Request struct {
	ID, Target, Formula, Reason string
	HandOff                     bool
}

// errRefused marks an arm refused for what the bead or the request is. A
// refused arm writes nothing.
var errRefused = errors.New("refused")

func refuse(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{errRefused}, args...)...)
}

// Refused reports whether err is an arm refused for what the bead or the
// request is, rather than a read, a lock or a write that failed.
func Refused(err error) bool { return errors.Is(err, errRefused) }

// errDecided marks a refusal whose reason is that something other than this arm
// already sets where the bead goes: a pull request it owns, a dispatch already
// made, an arm for another target or formula, or a status other than open.
var errDecided = errors.New("decided")

// decided is such a refusal. Its text is the refusal's, so a caller that reads
// the text reads it as it reads any other refusal.
type decided struct{ error }

func (d decided) Unwrap() error { return d.error }

func (decided) Is(target error) bool { return target == errDecided }

func refuseDecided(format string, args ...any) error {
	return decided{refuse(format, args...)}
}

// Decided reports whether err is a refusal whose reason is that something other
// than this arm already sets where the bead goes, so the bead keeps that course.
// Every such refusal is also Refused.
func Decided(err error) bool { return errors.Is(err, errDecided) }

// mergeResultOf is the result a pull request's record keeps on r, its anchor,
// and empty on a bead that owns no pull request.
func mergeResultOf(r *ledger.Record) string {
	mr, _, _ := prrecord.Result.Get(r)
	return strings.TrimSpace(mr)
}

// prWaitPath is what a pull request's bead takes in place of an arm.
const prWaitPath = "To hold the PR until other work lands, make its bead wait on that work " +
	"(the waits skill, \"Make a bead wait on other work\"), which holds the PR's merge until that work closes"

// Arm records the arm, under the bead's dispatch lock, in one write that
// carries its note. It refuses a closed bead, a bead that owns a pull request,
// whose arm the start retires (retireCase), one already armed for another
// target or formula, one already dispatched (in progress, or routed), one at a
// status other than open, a target that names no formula to pour, a hand-off
// that would not reach its agent (checkHandOff), and a bead with a wait edge
// into another store, which nothing in the store holds the bead on. An arm
// already on the bead for the same target and formula is a success that writes
// nothing. It returns what it did, and a sentence on what holds the bead now.
func (a *Arms) Arm(req Request) (string, error) {
	req, err := armRequest(req)
	if err != nil {
		return "", err
	}
	release, err := a.lockWaiting(req.ID)
	if err != nil {
		return "", err
	}
	defer release()
	return a.arm(req)
}

// ArmLocked records the arm as Arm does, for a caller that holds the bead's
// dispatch lock already, through Locked, so it takes no lock of its own.
func (a *Arms) ArmLocked(req Request) (string, error) {
	req, err := armRequest(req)
	if err != nil {
		return "", err
	}
	return a.arm(req)
}

// HandOver hands the bead to the named agent req.Target names once the agent can
// act on it, under the bead's dispatch lock: at once when nothing holds the
// bead, as the start would at its next pass, and otherwise by arming the
// hand-off, which the start makes once nothing does. So one verb hands a bead
// to a named agent whatever holds it, and its caller never reads whether the
// bead is ready (docs/gctk-architecture.md, "Writes stay native, and pack logic
// reacts"). It refuses what Arm refuses, and a hand-off made at once that does
// not land is an error with nothing armed. It returns what it did.
func (a *Arms) HandOver(req Request) (string, error) {
	req.HandOff = true
	req, err := armRequest(req)
	if err != nil {
		return "", err
	}
	release, err := a.lockWaiting(req.ID)
	if err != nil {
		return "", err
	}
	defer release()
	return a.handOver(req)
}

// HandOverLocked hands the bead over as HandOver does, for a caller that holds
// the bead's dispatch lock already, through Locked, so it takes no lock of its
// own.
func (a *Arms) HandOverLocked(req Request) (string, error) {
	req.HandOff = true
	req, err := armRequest(req)
	if err != nil {
		return "", err
	}
	return a.handOver(req)
}

// handOver hands the bead over while the caller holds its dispatch lock.
func (a *Arms) handOver(req Request) (string, error) {
	r, err := a.read(req.ID)
	if err != nil {
		return "", err
	}
	_, h, already, err := a.admit(req, r)
	if err != nil || already != "" {
		return already, err
	}
	if _, held := a.heldBack(req, r, h); held {
		return a.write(req, r, "", h)
	}
	done := a.deliver(req.ID, r, req.Target, false, StartOptions{})
	if done.Action != ActStart {
		return "", fmt.Errorf("%s was not handed to %s: %s. Nothing is armed, so run this again once the cause is fixed", req.ID, req.Target, done.Why)
	}
	return req.ID + " was " + done.Why + ".", nil
}

// InCityStore reports whether the city's own store holds id: whether the rig
// whose bead prefix begins id, the longest such prefix when several do, is the
// city's HQ. The deferred-dispatch order is scoped to rigs, and Gas City runs a
// rig-scoped order on each rig that imports it and none on the city's own
// store, so no pass reads an arm there. An id no rig's prefix begins is not
// known to be there.
func InCityStore(rt gascity.Runtime, id string) (bool, error) {
	rigs, err := rt.Rigs()
	if err != nil {
		return false, fmt.Errorf("the city's rigs did not read (%v), so whether a deferred-dispatch pass reads %s's store is unknown", err, id)
	}
	rig, ok := gascity.StoreRig(rigs, id)
	return ok && rig.HQ, nil
}

// heldBack is the act the start would hold r on were it armed as req asks, and
// whether it holds one: the start's judgment over h, what admit found holding
// r, and bd's ready read under the pool's serve rule, with the arm req would
// write counted as present.
func (a *Arms) heldBack(req Request, r *ledger.Record, h waits.Holds) (Act, bool) {
	h.Arm = &record.Arm{Target: req.Target}
	ready, err := a.Ledger.ReadyByPriority(serveRule)
	listed := slices.ContainsFunc(ready, func(x *ledger.Record) bool { return x.ID == r.ID })
	return a.judge(r, nil, h, nil, err, listed)
}

// Admit is Arm's answer for req with nothing written: empty when Arm would
// write the arm, Arm's sentence when the same arm stands already, and Arm's
// refusal otherwise. With no Target it answers for an arm to any target, so an
// arm the bead carries already is a refusal, and the checks that turn on the
// target, its formula's, are not made. A caller that holds the bead's dispatch
// lock, through Locked, gets an answer no other arm, disarm or start changes
// before its own writes.
func (a *Arms) Admit(req Request) (string, error) {
	req.ID, req.Target, req.Formula = strings.TrimSpace(req.ID), strings.TrimSpace(req.Target), strings.TrimSpace(req.Formula)
	r, err := a.read(req.ID)
	if err != nil {
		return "", err
	}
	_, _, already, err := a.admit(req, r)
	return already, err
}

// armRequest is req trimmed, and refused when it names no target, or names a
// formula for a hand-off, which pours none.
func armRequest(req Request) (Request, error) {
	req.ID, req.Target, req.Formula = strings.TrimSpace(req.ID), strings.TrimSpace(req.Target), strings.TrimSpace(req.Formula)
	if req.Target == "" {
		return req, refuse("an arm names the pool or agent a start slings the bead to, and none was named")
	}
	if req.HandOff && req.Formula != "" {
		return req, refuse("a hand-off pours no formula, so it takes no %s: hand %s to the agent, or arm a pour on that formula", req.Formula, req.ID)
	}
	return req, nil
}

// arm records the arm while the caller holds the bead's dispatch lock.
func (a *Arms) arm(req Request) (string, error) {
	r, err := a.read(req.ID)
	if err != nil {
		return "", err
	}
	formula, h, already, err := a.admit(req, r)
	if err != nil || already != "" {
		return already, err
	}
	return a.write(req, r, formula, h)
}

// write records the arm admit admitted on r, pouring formula, in one write with
// its note, while the caller holds the bead's dispatch lock. h is what holds r.
// It refuses a hand-off on a bead in the city's own store, which no pass reads.
func (a *Arms) write(req Request, r *ledger.Record, formula string, h waits.Holds) (string, error) {
	if req.HandOff {
		city, err := InCityStore(a.Runtime, req.ID)
		if err != nil {
			return "", fmt.Errorf("%v, and nothing was written", err)
		}
		if city {
			return "", refuse("%s is in the city's own store, which no deferred-dispatch pass reads, so a hand-off armed on it would never be made, and nothing was written. "+
				"A bead there is handed over only when nothing holds it at the call. To have its hand-off wait, file the work in a rig's store instead "+
				"(gc bd --rig <rig> create): that rig's deferred-dispatch pass makes the hand-off once nothing holds the bead", req.ID)
		}
	}
	at := record.ArmedAt(a.Now())
	w := a.Ledger.Write(req.ID)
	if req.HandOff {
		record.SetHandOff(w, req.Target, req.Reason, a.Actor, at)
		w.Note(fmt.Sprintf("deferred-dispatch: hand-off armed by %s at %s, to %s%s. The deferred-dispatch order hands this bead over once nothing holds it, and no agent keeps it in context.",
			a.Actor, at, req.Target, reasonClause(req.Reason)))
	} else {
		record.Set(w, req.Target, formula, req.Reason, a.Actor, at)
		w.Note(fmt.Sprintf("deferred-dispatch: dispatch armed by %s at %s, for %s on %s%s. The deferred-dispatch order starts it once nothing holds this bead, and no agent keeps it in context.",
			a.Actor, at, req.Target, formula, reasonClause(req.Reason)))
	}
	if err := a.Ledger.Commit(w); err != nil {
		return "", fmt.Errorf("the arm on %s was not written: %w", req.ID, err)
	}
	if req.HandOff {
		return fmt.Sprintf("armed %s to be handed to %s. %s", req.ID, req.Target, holdsNow(r, h)), nil
	}
	return fmt.Sprintf("armed %s for %s on %s. %s", req.ID, req.Target, formula, holdsNow(r, h)), nil
}

// admit is what Arm does with req on r before it writes: the formula the arm
// pours and what holds the bead when it would write one, Arm's sentence when the
// same arm stands already, or Arm's refusal. With no Target it skips the checks
// that turn on the target, and refuses any arm the bead carries.
func (a *Arms) admit(req Request, r *ledger.Record) (string, waits.Holds, string, error) {
	var h waits.Holds
	status := r.Status()
	if status == "closed" {
		return "", h, "", refuse("%s is closed, so no dispatch is owed", req.ID)
	}
	if mr := mergeResultOf(r); mr != "" {
		return "", h, "", refuseDecided("%s owns a pull request (merge_result=%s), and the start retires any arm on a bead that carries one, "+
			"so this arm could never fire. %s", req.ID, mr, prWaitPath)
	}
	if have := record.Of(r); have != nil {
		already, err := a.armedAlready(req, have)
		return "", h, already, err
	}
	routed, _, _ := routedToKey.Get(r)
	if status == "in_progress" || strings.TrimSpace(routed) != "" {
		return "", h, "", refuseDecided("%s is dispatched already (status %s, routed to %q). Disarm and arm again only if you mean to dispatch it again", req.ID, status, routed)
	}
	if status != "open" {
		return "", h, "", refuseDecided("%s is at status %s, and the start sends an open bead alone, so this arm could never fire. Return it to open, then arm it", req.ID, status)
	}
	formula := ""
	switch {
	case req.Target != "" && req.HandOff:
		if err := a.checkHandOff(req.ID, req.Target); err != nil {
			if !Refused(err) {
				err = fmt.Errorf("%v, and nothing was written", err)
			}
			return "", h, "", err
		}
	case req.Target != "":
		f, err := a.formulaFor(req.ID, req.Target, req.Formula)
		if err != nil {
			return "", h, "", err
		}
		formula = f
	}
	snap, err := waits.Read(a.Ledger, req.ID)
	if err == nil {
		h, err = snap.Holds(req.ID)
	}
	if err != nil {
		return "", h, "", fmt.Errorf("could not read what holds %s, so whether a wait of its own reaches into another store is unknown, and nothing was written: %w", req.ID, err)
	}
	if len(h.Foreign) > 0 {
		return "", h, "", refuse("%s", foreignRefusal(req, h.Foreign, a.Ledger.ScopeSuffix()))
	}
	return formula, h, "", nil
}

// armedAlready answers an arm on a bead that carries one: a success when it is
// the same arm, and a refusal otherwise. An arm for no target in particular is
// refused whatever the bead carries.
func (a *Arms) armedAlready(req Request, have *record.Arm) (string, error) {
	if have.Malformed() != "" {
		return "", refuse("%s carries an arm the start cannot read (%s). Disarm it, then arm it again", req.ID, have.Malformed())
	}
	if req.Target == "" {
		return "", refuseDecided("%s is already armed %s. Disarm it first if you mean to change where it goes", req.ID, have.Course())
	}
	if req.HandOff || have.HandOff() {
		if req.HandOff && have.HandOff() && have.Target == req.Target {
			return fmt.Sprintf("%s is already armed to be handed to %s, so nothing was written", req.ID, req.Target), nil
		}
		return "", refuseDecided("%s is already armed %s. Disarm it first if you mean to change where it goes", req.ID, have.Course())
	}
	want, err := a.formulaFor(req.ID, req.Target, req.Formula)
	if err != nil {
		return "", err
	}
	// An arm that names no formula pours its target's default at each start.
	had := have.Formula()
	if had == "" {
		had, _ = a.defaultFormula(gascity.Sling{Target: have.Target, Bead: req.ID})
	}
	if have.Target == req.Target && had != "" && had == want {
		return fmt.Sprintf("%s is already armed for %s on %s, so nothing was written", req.ID, req.Target, want), nil
	}
	return "", refuseDecided("%s is already armed %s. Disarm it first if you mean to change where it goes", req.ID, have.Course())
}

// FormulaFor is the formula an arm of bead id for target pours, as Arm reads
// it: named, or else the target's default, which a target with none refuses.
func (a *Arms) FormulaFor(id, target, named string) (string, error) {
	return a.formulaFor(strings.TrimSpace(id), strings.TrimSpace(target), strings.TrimSpace(named))
}

// formulaFor is the formula an arm of bead id for target pours: named, or else
// the target's default, which a target with none refuses.
func (a *Arms) formulaFor(id, target, named string) (string, error) {
	if named != "" {
		return named, nil
	}
	f, err := a.defaultFormula(gascity.Sling{Target: target, Bead: id})
	if err != nil {
		return "", refuse("%s's default formula could not be read (%v), so name one with --on", target, err)
	}
	if f == "" {
		return "", refuse("%s names no formula to pour, so an arm has nothing to start: name one with --on", target)
	}
	return f, nil
}

// defaultFormula reads the default formula sling s pours, once per Arms for
// each rig and target it reads. An answer that did not read is asked again for
// the next bead, since the dry run that resolves a pack's default reads the
// bead too.
func (a *Arms) defaultFormula(s gascity.Sling) (string, error) {
	key := s.Rig + " " + s.Target
	if f, ok := a.formulas[key]; ok {
		return f, nil
	}
	f, err := a.Runtime.DefaultFormula(s)
	if err != nil {
		return "", err
	}
	if a.formulas == nil {
		a.formulas = map[string]string{}
	}
	a.formulas[key] = f
	return f, nil
}

// Disarm removes the arm, under the bead's dispatch lock, in one write that
// carries its note. A start already sending the bead finishes before the lock
// is taken, so once Disarm returns no start has the bead in flight and none
// will send it. A bead with no arm left is a success that writes nothing.
func (a *Arms) Disarm(id, reason string) (string, error) {
	id = strings.TrimSpace(id)
	release, err := a.lockWaiting(id)
	if err != nil {
		return "", err
	}
	defer release()
	r, err := a.read(id)
	if err != nil {
		return "", err
	}
	if !record.Present(r) {
		return fmt.Sprintf("%s carries no arm, so nothing was written", id), nil
	}
	if err := a.clear(id, reason); err != nil {
		return "", err
	}
	return "disarmed " + id, nil
}

// clear removes the whole arm in one write, with the note a cleared arm leaves.
func (a *Arms) clear(id, why string) error {
	w := a.Ledger.Write(id)
	record.Clear(w)
	w.Note(fmt.Sprintf("deferred-dispatch: dispatch record cleared at %s: %s", a.Now().UTC().Format(time.RFC3339), why))
	if err := a.Ledger.Commit(w); err != nil {
		return fmt.Errorf("the arm on %s was not cleared: %w", id, err)
	}
	return nil
}

// read reads the bead from the store as it stands now. A bead the store does
// not hold is an error that says so.
func (a *Arms) read(id string) (*ledger.Record, error) {
	rows, err := a.Ledger.Find(ledger.ByID(id).WithClosed())
	if err != nil {
		return nil, fmt.Errorf("could not read %s: %w", id, err)
	}
	for _, r := range rows {
		if r.ID == id {
			return r, nil
		}
	}
	return nil, fmt.Errorf("%s does not resolve in this store", id)
}

// holdsNow says what holds an armed bead now, as the start reads it.
func holdsNow(r *ledger.Record, h waits.Holds) string {
	if l := holdLabel(r.Labels()); l != "" {
		return fmt.Sprintf("Its %s label holds it, so the start sends it once that label is lifted and nothing else holds it.", l)
	}
	if as := r.Assignee(); as != "" {
		return fmt.Sprintf("It is assigned to %s, and the start sends no assigned bead: clear the assignee, or disarm it.", as)
	}
	switch h.Status {
	case waits.Clear:
		return "Nothing holds it now, so the next pass of the deferred-dispatch order sends it."
	case waits.Unjudged:
		return fmt.Sprintf("Its waits-for edge onto %s holds it until the store can judge the edge.", waitIDs(h.Waits))
	}
	return fmt.Sprintf("%s holds it, so the start sends it once nothing holds it.", describeWaits(h.Waits))
}

// holdLabel is the label on a bead that holds it from any pool: Gas City's
// human label or one of its dispatch holds, each compared as Gas City compares
// it (gascity.IsHumanLabel, gascity.IsDispatchHold). It is empty when none
// does.
func holdLabel(labels []string) string {
	for _, l := range labels {
		if gascity.IsHumanLabel(l) || gascity.IsDispatchHold(l) {
			return strings.TrimSpace(l)
		}
	}
	return ""
}

// serveRule is the pool's serve rule over armed beads, the flags Gas City
// renders for a pool's routed demand (PoolDemandServeRulesForQuery in
// internal/config/workquery.go): unassigned beads, no epic, and none of its
// hold labels or its human label.
var serveRule = ledger.ServeRule{
	Unassigned:    true,
	ExcludeTypes:  []string{"epic"},
	ExcludeLabels: append(gascity.DispatchHoldLabels(), gascity.HumanLabel),
}

func describeWaits(ws []waits.Wait) string {
	if len(ws) == 0 {
		return "A wait"
	}
	w := ws[0]
	s := w.ID
	if w.Title != "" {
		s += fmt.Sprintf(" %q", w.Title)
	}
	if w.Ancestor != "" {
		s += " on its ancestor " + w.Ancestor
	}
	if len(ws) > 1 {
		s += fmt.Sprintf(" (and %d more)", len(ws)-1)
	}
	return s
}

func waitIDs(ws []waits.Wait) string {
	var ids []string
	for _, w := range ws {
		ids = append(ids, w.ID)
	}
	return strings.Join(ids, ", ")
}

func foreignIDs(fs []waits.Foreign) string {
	var ids []string
	for _, f := range fs {
		ids = append(ids, f.ID)
	}
	return strings.Join(ids, ", ")
}

// foreignRefusal is the refusal of req's arm on a bead with wait edges onto fs,
// beads its store does not hold, with the commands that hold every one of those
// waits by bd's cross-repository dependency before the arm is made. Every edge
// is removed first, since gctk bead wait refuses a bead that still carries one.
// One takeaway then holds the wait on each far bead but the last and arms
// nothing, and gctk bead wait holds the last and makes the arm behind them all.
// The takeaway takes every bead the arm admits, while a park refuses one in
// flight, such as a bead that carries a branch. scope is the store's flag for
// the removals.
func foreignRefusal(req Request, fs []waits.Foreign, scope string) string {
	then, what := waitOutcome(req)
	last := fs[len(fs)-1].ID
	wait := fmt.Sprintf("GCTK_SCRIPTS_DIR=\"$(gc <binding> scripts-dir)\" gctk bead wait %s --for %s %s", req.ID, last, then)
	if len(fs) == 1 {
		return fmt.Sprintf("%s has a wait edge onto %s, which its store does not hold, so the store holds nothing on it and the start would send %s while that bead is still open. Remove the edge (gc bd dep remove %s %s%s), then make the wait with %s, which holds it by bd's cross-repository dependency on that bead and arms this %s behind it", req.ID, last, req.ID, req.ID, last, scope, wait, what)
	}
	var removes []string
	hold := "gctk bead takeaway " + req.ID + " '<what it needs now>'"
	for i, f := range fs {
		removes = append(removes, fmt.Sprintf("gc bd dep remove %s %s%s", req.ID, f.ID, scope))
		if i < len(fs)-1 {
			hold += " --waiting-on " + f.ID
		}
	}
	return fmt.Sprintf("%s has wait edges onto %s, which its store does not hold, so the store holds nothing on them and the start would send %s while they are still open. Remove every edge first, since gctk bead wait refuses a bead that still carries one (%s). Then hold the wait on each of them but the last with a takeaway, whose headline says what %s needs now and which holds each wait by bd's cross-repository dependency and arms nothing (%s), and make the last with %s, which holds it the same way and arms this %s behind them all", req.ID, foreignIDs(fs), req.ID, strings.Join(removes, "; "), req.ID, hold, wait, what)
}

// waitOutcome is the outcome gctk bead wait takes to arm what req asks for
// behind the wait, and what that arm is: the hand-off to req's agent, or the
// start for its target on the formula it names.
func waitOutcome(req Request) (then, what string) {
	if req.HandOff {
		return "--then hand-off --to " + req.Target, "hand-off"
	}
	then = "--then start"
	if req.Target != "" {
		then += " --route " + req.Target
	}
	if req.Formula != "" {
		then += " --on " + req.Formula
	}
	return then, "start"
}

func reasonClause(reason string) string {
	if reason = strings.TrimSpace(reason); reason == "" {
		return ""
	}
	return ": " + reason
}
