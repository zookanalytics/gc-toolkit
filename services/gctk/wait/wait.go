// Package wait makes a bead wait on other work, and settles what happens to the
// bead once that work lands: it starts by itself, it stays for the operator's
// placement, or it is checked and closed. `gctk bead wait` makes it. The caller
// names the bead, the work it waits on and the outcome. The package reads the
// rest, such as whether the bead is sent already, armed, held for placement or
// in flight, whether intake lets it start by itself, and whether the two beads
// are in one store, and refuses, with nothing written, what it cannot do as
// asked.
//
// The wait is a blocks edge, written through the ledger, which refuses one that
// would hold nothing. bd keeps an edge between beads of two id prefixes as one
// into another store, and such an edge holds nothing, so a bead that waits on a
// bead in another store waits on a human gate in its own store instead, filed
// through human-gate.sh, which a person clears once that bead lands. The
// outcome then applies against the gate as it would against the bead.
//
// Each outcome makes its writes in one order, each taking its exit, so a run
// again after a stop finishes the act:
//
//   - start writes the wait, then arms the bead (gctk bead arm), on its pool's
//     default formula or the one named. A bead a route, an assignee, an arm or a
//     live run of mol-polecat-work already sends takes the wait alone. A live
//     run of another formula is refused until it is stopped, since its first
//     step reads nothing of what holds the bead. Intake decides whether a bead
//     may start by itself (docs/steering.md, "The intake rule"), which the row
//     answers in every case but one, work the operator routed in a sitting, which
//     the caller says.
//   - placement writes the wait, then holds the bead with hold:mayor and a note,
//     unless it carries the hold already. Work intake admits is never held for
//     placement, so a placement that would hold it is refused.
//   - close writes the wait, the close brief the validating closer checks, the
//     closer's arm (mol-validate-close), then lifts every spelling of hold:mayor,
//     since the hold would keep the arm from firing. The arm comes after the
//     brief, so a closer that runs finds it. The closer checks the latest brief,
//     so the brief is written unless the latest is already this one, as
//     converse-signoff.sh writes a subject's, and a bead armed for the closer
//     already takes no second arm.
//
// The pool a start or a closer goes to is named before the first write, so a
// rig whose roster names none is refused with nothing written.
//
// A start that has judged an armed bead ready sends it on that judgment, under
// the bead's dispatch lock, so the wait onto a bead armed already, for a start
// or for its closer, is written under that lock after a read under it. Either
// the start sent the bead first, which the read finds, or none sends it before
// the wait lands, since a start that finds the lock held leaves the bead to a
// pass that reads the wait.
//
// It asks waits what holds the bead, whether its work is in flight and which
// runs work it, reaction whether intake admits the bead, place for the rig's
// polecat pool, the arm to arm it, the arm's record whether it is armed, and the
// runtime for human-gate.sh and the city's rigs. No domain asks it.
package wait

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm"
	"github.com/zookanalytics/gc-toolkit/services/gctk/arm/record"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/place"
	"github.com/zookanalytics/gc-toolkit/services/gctk/reaction"
	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
)

// routedToKey is the bare route a named agent takes its work by, the runtime's,
// which the wait reads and does not write.
var routedToKey = ledger.ReadOnly("gc.routed_to", ledger.String,
	"gctk bead wait reads a route as a dispatch already made, so a bead that carries one takes the wait alone.")

// The outcomes a caller names.
const (
	Start     = "start"
	Placement = "placement"
	Close     = "close"
)

// hold is Gas City's hold for a bead whose next actor is the coordinator, the
// hold of a bead left for the operator's placement.
const hold = "hold:mayor"

// closer is the formula of the validating closer, which checks a bead once the
// work it waits on lands and closes it or asks a person.
const closer = "mol-validate-close"

// reactionFormula is the formula of a first reaction, whose run triages a bead
// and sends none of its work.
const reactionFormula = "mol-first-reaction"

// gated is the formula whose first step holds a bead that still waits: its
// load-context runs work-gate.sh, which ends the run on such a bead and arms it
// to be sent again once nothing holds it (the work skill, "Release its wait
// first"). The load-context of no other formula reads what holds the bead, so
// a live run of one is not counted on to wait.
const gated = "mol-polecat-work"

// liftNote opens the note the lift writes, which ends the close brief before it.
const liftNote = "hold:mayor lifted at "

// briefHeading is the heading of a close brief held on other work, as this
// verb and converse-signoff.sh write it: the beads it is held on, comma-joined,
// then the time.
var briefHeading = regexp.MustCompile(`^## Close brief \(held on ([^ ]+), [^ ]+\)$`)

// Waits is the verb over one store: its ledger, the Gas City it asks for the
// rigs and the pack's scripts, the arm it arms through, the bead's rig, whose
// polecat pool a start and a closer go to, the store's .beads directory, which a
// remedy names, a reader of a bead in another store, the clock a note's time is
// read from, and where the lines it says as it goes are written.
type Waits struct {
	Ledger  *ledger.Ledger
	Runtime gascity.Runtime
	// Arm arms a bead, as gctk bead arm does.
	Arm func(arm.Request) (string, error)
	// Locked runs an act while it holds a bead's dispatch lock, as gctk bead arm
	// holds it.
	Locked func(id string, act func() error) error
	Rig    string
	DB     string
	// Elsewhere reads a bead its id prefix puts in another rig's store: its row,
	// nil when that store does not hold it.
	Elsewhere func(rig, id string) (*ledger.Record, error)
	Now       func() time.Time
	Log       func(string)
}

// Request is one wait: the bead, the bead it waits on, and what happens once
// that bead lands. Route and Formula send a start elsewhere than the rig's
// polecat pool and its default formula. Reason says why the bead waits, Brief
// what the landing fixes for a close and what to check then, and OperatorRouted
// that the operator routed this work in a sitting.
type Request struct {
	Bead, For, Then string
	Route, Formula  string
	Reason, Brief   string
	OperatorRouted  bool
}

// Waited is what a wait did: whether everything it asks was in place already,
// with nothing written, in a sentence what holds the bead now and what happens
// once it lands, and the human gate it waits on for a bead in another store.
type Waited struct {
	Already bool
	How     string
	Gate    string
}

// Refusal is a wait refused for what it asks or for what the bead is, before
// anything is written.
type Refusal struct{ Msg string }

func (e *Refusal) Error() string { return e.Msg }

func refuse(format string, args ...any) error {
	return &Refusal{Msg: fmt.Sprintf(format, args...)}
}

// Refused reports whether err is a wait refused with nothing written, rather
// than a read or a write that failed.
func Refused(err error) bool {
	var r *Refusal
	return errors.As(err, &r)
}

// gateID is the form of the id human-gate.sh prints last.
var gateID = regexp.MustCompile(`^[A-Za-z0-9]+(-[A-Za-z0-9.]+)+$`)

// Validate refuses a call for what it asks, before anything is read.
func Validate(req Request) error {
	switch {
	case req.Bead == "" || req.For == "":
		return refuse("wait needs <bead> and --for <bead it waits on>")
	case req.For == req.Bead:
		return refuse("%s cannot wait on itself. Nothing was written", req.Bead)
	case req.Then != Start && req.Then != Placement && req.Then != Close:
		return refuse("--then %q is not an outcome: name start, for %s to start by itself once %s lands, placement, for it to wait for the operator's placement as well, or close, for it to be checked and closed then. Nothing was written", req.Then, req.Bead, req.For)
	case req.Then == Close && strings.TrimSpace(req.Brief) == "":
		return refuse("--then close needs --brief \"<what %s's landing fixes here, and what to check once it has>\", which the validating closer checks before it closes %s. Nothing was written", req.For, req.Bead)
	case req.Then != Close && req.Brief != "":
		return refuse("--brief is what the validating closer checks, and only --then close has %s checked. Nothing was written", req.Bead)
	case req.Then == Close && req.Reason != "":
		return refuse("--then close takes its reason as --brief, which the validating closer checks; pass the reason there. Nothing was written")
	case req.Then != Start && (req.Route != "" || req.Formula != ""):
		return refuse("--route and --on say where a start goes, and --then %s starts nothing. Nothing was written", req.Then)
	case req.Then != Start && req.OperatorRouted:
		return refuse("--operator-routed lets work start by itself that intake would leave for placement, and --then %s starts nothing. Nothing was written", req.Then)
	case req.Route != "" && !strings.Contains(req.Route, "/"):
		return refuse("--route %q is not rig-qualified; a pool's queue is matched by its exact <rig>/<pool> name, so a bare one reaches nobody. Nothing was written", req.Route)
	}
	return nil
}

// Command is the wait as a command line, for a message that names a run again.
func (req Request) Command() string {
	s := "gctk bead wait " + req.Bead + " --for " + req.For + " --then " + req.Then
	if req.Route != "" {
		s += " --route " + req.Route
	}
	if req.Formula != "" {
		s += " --on " + req.Formula
	}
	if req.OperatorRouted {
		s += " --operator-routed"
	}
	if req.Reason != "" {
		s += " --reason " + shQuote(req.Reason)
	}
	if req.Brief != "" {
		s += " --brief " + shQuote(req.Brief)
	}
	return s
}

// state is what the wait read of the bead before its first write.
type state struct {
	row      *ledger.Record
	held     []string
	armed    *record.Arm
	sent     string
	inFlight string
	edge     string
}

// blocker is the bead waited on: its row, nil while the act's own human gate
// stands in for it, the rig whose store holds it when that is another store,
// and whether it has landed.
type blocker struct {
	row    *ledger.Record
	rig    string
	landed bool
}

func (w *Waits) say(format string, args ...any) {
	if w.Log != nil {
		w.Log(fmt.Sprintf(format, args...))
	}
}

// Wait makes the bead wait, and sets what happens once the wait lands.
func (w *Waits) Wait(req Request) (Waited, error) {
	var out Waited
	if err := Validate(req); err != nil {
		return out, err
	}
	again := req.Command()
	if w.DB != "" {
		again += " --db " + w.DB
	}
	st, err := w.read(req)
	if err != nil {
		return out, err
	}
	b, err := w.blocker(req, st)
	if err != nil {
		return out, err
	}
	if err := w.admissible(req, st); err != nil {
		return out, err
	}
	pool := ""
	switch {
	case req.Then == Start && st.sent == "":
		if pool, err = w.pool(req.Route); err != nil {
			return out, fmt.Errorf("%v, so %s cannot be set to start by itself. Nothing was written. Name its pool with --route <rig>/<pool> and run again: %s", err, req.Bead, again)
		}
	case req.Then == Close && st.armed == nil:
		if pool, err = w.pool(""); err != nil {
			return out, fmt.Errorf("%v, so no validating closer can check %s. Nothing was written. Run again once the roster names one polecat pool for rig %s: %s. A bead whose rig runs none, such as one in the city's own store, waits on a human gate that names %s instead (the waits skill, Wait on a person)", err, req.Bead, w.Rig, again, req.For)
		}
	}

	// Everything asked is in place when the wait's edge stands and the outcome's
	// state shows, so this run writes nothing.
	out.Already = b.rig == "" && st.edge == ledger.EdgeBlocks && map[string]bool{
		Start:     st.sent != "",
		Placement: len(st.held) > 0,
		Close:     st.armed != nil && len(st.held) == 0 && briefed(st.row.Notes(), req.For, req.Brief),
	}[req.Then]

	on, gate, err := w.waitOn(req, st, b, again)
	if err != nil {
		return out, err
	}
	out.Gate = gate
	landing := landingOf(req, b, out.Gate)

	switch req.Then {
	case Start:
		if st.sent != "" {
			out.How = "it is sent already (" + st.sent + "), so it starts there once " + landing
			break
		}
		reason := "waits for " + req.For + clause(req.Reason)
		if _, err := w.Arm(arm.Request{ID: req.Bead, Target: pool, Formula: req.Formula, Reason: reason}); err != nil {
			return out, fmt.Errorf("%s waits on %s, but the arm that starts it did not land (%s), so it would never start by itself. Run again once the cause is fixed: %s", req.Bead, on, strings.TrimPrefix(err.Error(), "refused: "), again)
		}
		out.How = "it starts by itself on " + pool + onFormula(req.Formula) + " once " + landing
	case Placement:
		if len(st.held) == 0 {
			wr := w.Ledger.Write(req.Bead)
			wr.AddLabel(hold)
			wr.Note("Held for placement at " + w.stamp() + ": waits for " + req.For + clause(req.Reason) + ".")
			if err := w.Ledger.Commit(wr); err != nil {
				return out, fmt.Errorf("%s waits on %s, but the hold:mayor that leaves it for the operator's placement did not land (%v). Run again once the cause is fixed: %s", req.Bead, on, err, again)
			}
		}
		out.How = "it waits for the operator's placement, and their placement arms it while " + req.For + " holds it, so it starts once they place it and " + landing
	case Close:
		body := strings.TrimSpace(req.Brief)
		if out.Gate != "" {
			body = out.Gate + " asks a person to clear it once " + req.For + " closes in " + b.rig + "'s store.\n" + body
		}
		if !briefed(st.row.Notes(), on, body) {
			wr := w.Ledger.Write(req.Bead)
			wr.Note("## Close brief (held on " + on + ", " + w.stamp() + ")\n" + body)
			if err := w.Ledger.Commit(wr); err != nil {
				return out, fmt.Errorf("%s waits on %s, but the close brief the validating closer checks did not land (%v), so no closer is armed. Run again once the cause is fixed: %s", req.Bead, on, err, again)
			}
		}
		if st.armed == nil {
			if _, err := w.Arm(arm.Request{ID: req.Bead, Target: pool, Formula: closer, Reason: "waits for " + req.For + "; the validating closer checks it once that lands"}); err != nil {
				return out, fmt.Errorf("%s waits on %s and carries its close brief, but the validating closer's arm did not land (%s), so nothing would check it. Run again once the cause is fixed: %s", req.Bead, on, strings.TrimPrefix(err.Error(), "refused: "), again)
			}
		}
		if err := w.lift(req.Bead); err != nil {
			return out, fmt.Errorf("%s waits on %s with its validating closer armed, but the lift of its hold:mayor did not land (%v), and while the hold stays the closer does not run. Run again to finish: %s", req.Bead, on, err, again)
		}
		out.How = "the validating closer checks it once " + landing + ", and closes it or asks a person"
	}
	return out, nil
}

// waitOn writes the wait: an edge onto the bead in this store, or a human gate
// that names a bead in another, which needs none once that bead has landed. A
// bead armed already takes it under its dispatch lock, once a read under the
// lock shows the bead as this wait judged it. It returns what the bead waits
// on, and the gate when one stands in for the bead waited on.
func (w *Waits) waitOn(req Request, st state, b blocker, again string) (string, string, error) {
	if writes := b.rig != "" && !b.landed || b.rig == "" && st.edge != ledger.EdgeBlocks; !writes || st.armed == nil {
		return w.write(req, st, b, again)
	}
	if w.Locked == nil {
		return "", "", fmt.Errorf("%s is armed, and its wait is written under its dispatch lock, which this call cannot take. Nothing was written", req.Bead)
	}
	var on, gate string
	held := false
	err := w.Locked(req.Bead, func() error {
		held = true
		if err := w.unchanged(req, st, again); err != nil {
			return err
		}
		var err error
		on, gate, err = w.write(req, st, b, again)
		return err
	})
	if err != nil && !held {
		err = fmt.Errorf("%v: %s", err, again)
	}
	return on, gate, err
}

// write writes the wait waitOn names.
func (w *Waits) write(req Request, st state, b blocker, again string) (string, string, error) {
	switch {
	case b.rig != "" && b.landed:
		w.say("%s in rig %s is closed already, so %s takes no wait on it", req.For, b.rig, req.Bead)
	case b.rig != "":
		gate, err := w.gate(req, b)
		if err != nil {
			return "", "", err
		}
		return gate, gate, nil
	case st.edge != ledger.EdgeBlocks:
		// bd keeps one edge per pair of beads, so a relates-to link between the
		// two goes before the wait, as a placement removes one before a parent.
		if st.edge == ledger.EdgeRelatesTo {
			if err := w.Ledger.Unrelate(req.Bead, req.For); err != nil {
				return "", "", fmt.Errorf("the removal of %s's relates-to link to %s did not land (%v), and bd refuses a wait beside it. Nothing else was written. Run again: %s", req.Bead, req.For, err, again)
			}
		}
		if err := w.Ledger.AddBlocker(req.Bead, req.For); err != nil {
			return "", "", fmt.Errorf("the wait of %s on %s did not land (%v), so nothing more was written. Run again once the cause is fixed: %s", req.Bead, req.For, err, again)
		}
		w.say("%s waits on %s", req.Bead, req.For)
	}
	return req.For, "", nil
}

// unchanged reads an armed bead again under its dispatch lock, and refuses it,
// or says it changed, when that read does not show it as this wait judged it:
// sent or armed otherwise since, for a run again to judge it as it is now.
func (w *Waits) unchanged(req Request, st state, again string) error {
	fresh, err := w.read(req)
	if err != nil {
		return err
	}
	if fresh.sent != st.sent || armOf(fresh) != armOf(st) {
		return fmt.Errorf("%s changed while this wait was being made: it was %s, and is now %s. Nothing was written. Run again, which reads it as it is now: %s", req.Bead, course(st), course(fresh), again)
	}
	return nil
}

// armOf is the arm a read found, by its target, formula and time, empty for
// none.
func armOf(st state) string {
	if st.armed == nil {
		return ""
	}
	return st.armed.Target + " " + st.armed.Formula() + " " + st.armed.ArmedAt
}

// course says what a read found sends the bead, or the closer's arm it carries.
func course(st state) string {
	switch {
	case st.sent != "":
		return "sent already (" + st.sent + ")"
	case st.armed != nil:
		return "armed for " + st.armed.Target + onFormula(st.armed.Formula())
	}
	return "neither sent nor armed"
}

// read reads the bead and what shows its state, and refuses a bead this wait
// cannot hold as asked.
func (w *Waits) read(req Request) (state, error) {
	var st state
	row, err := w.find(req.Bead)
	switch {
	case err != nil:
		return st, fmt.Errorf("could not read %s (%v). Nothing was written", req.Bead, err)
	case row == nil:
		return st, fmt.Errorf("%s does not resolve in rig %s. Nothing was written", req.Bead, w.Rig)
	case row.Status() == "closed":
		return st, refuse("%s is closed, so nothing is left for it to wait for. Nothing was written", req.Bead)
	}
	st.row = row
	var h waits.Holds
	snap, err := waits.Read(w.Ledger, req.Bead)
	if err == nil {
		st.inFlight, err = snap.InFlight(req.Bead)
	}
	if err == nil {
		h, err = snap.Holds(req.Bead)
	}
	if err != nil {
		return st, fmt.Errorf("could not read what holds %s and whether its work has started (%v). Nothing was written", req.Bead, err)
	}
	if len(h.Foreign) > 0 {
		f := h.Foreign[0].ID
		return st, refuse("%s carries a wait edge onto %s, which its store does not hold, so that edge holds nothing and would read as a wait while nothing holds it. Remove it, then run again: gc bd dep remove %s %s%s. Nothing was written", req.Bead, f, req.Bead, f, w.dbFlag())
	}
	if st.inFlight != "" {
		return st, refuse("%s's work has started (%s), so it cannot wait to start, and a wait on it now holds only its close and, for a PR, its merge. To hold a PR's merge, see the prs skill. To stop the work until %s lands, stop it first (the work skill, Stop or redirect work already sent). Nothing was written", req.Bead, st.inFlight, req.For)
	}
	if s := row.Status(); s != "open" {
		return st, refuse("%s is %s, a status set on purpose, and only an open bead waits to start. Return it to open, then run again. Nothing was written", req.Bead, s)
	}
	runs, err := waits.RunsOf(w.Ledger, req.Bead)
	if err != nil {
		return st, fmt.Errorf("could not read the runs that work %s (%v), so whether one already sends it cannot be told. Nothing was written", req.Bead, err)
	}
	var sent []string
	if r := value(routedToKey, row); r != "" {
		sent = append(sent, "routed to "+r)
	}
	if a := row.Assignee(); a != "" {
		sent = append(sent, "assigned to "+a)
	}
	for _, r := range runs {
		if !r.Live || r.Formula == reactionFormula {
			continue
		}
		if r.Formula != gated {
			return st, refuse("%s has a live run, %s%s, that would not wait for %s: only %s's first step holds a bead that still waits. Stop that run first (the work skill, Stop or redirect work already sent), then run again: %s. Nothing was written", req.Bead, r.Root, onFormula(r.Formula), req.For, gated, retry(req, r.Formula)+w.dbFlag())
		}
		sent = append(sent, "live run "+r.Root)
	}
	if a := record.Of(row); a != nil && strings.TrimSpace(a.Target) != "" {
		if bad := a.Malformed(); bad != "" {
			return st, refuse("%s carries an arm the deferred-dispatch order cannot read (%s), so that order sends nothing on it. Disarm it, then run again: gctk bead disarm %s%s --reason %s. Nothing was written", req.Bead, bad, req.Bead, w.dbFlag(), shQuote("its arm does not decode"))
		}
		st.armed = a
	}
	if st.armed != nil && st.armed.Formula() != closer {
		sent = append(sent, "armed for "+st.armed.Target+onFormula(st.armed.Formula()))
	}
	st.sent = strings.Join(sent, ", ")
	st.held = gascity.Spellings(row.Labels(), hold)
	edges, err := row.Edges()
	if err != nil {
		return st, fmt.Errorf("%s's edges did not decode (%v). Nothing was written", req.Bead, err)
	}
	for _, e := range edges {
		if e.ID == req.For {
			st.edge = e.Type
		}
	}
	return st, nil
}

// blocker reads the bead waited on, in this store or in the one its id prefix
// names, and refuses a wait the two beads' places make impossible.
func (w *Waits) blocker(req Request, st state) (blocker, error) {
	var b blocker
	if prefixOf(req.For) == prefixOf(req.Bead) {
		row, err := w.find(req.For)
		switch {
		case err != nil:
			return b, fmt.Errorf("could not read %s (%v). Nothing was written", req.For, err)
		case row == nil:
			return b, refuse("%s's store holds no bead %s, so a wait on it would hold nothing. Nothing was written", req.Bead, req.For)
		}
		b.row, b.landed = row, row.Status() == "closed"
		parents, err := st.row.Parents()
		if err != nil {
			return b, fmt.Errorf("%s's edges did not decode (%v). Nothing was written", req.Bead, err)
		}
		if slices.Contains(parents, req.For) {
			return b, refuse("%s is %s's parent, and an epic closes only once its members have, so a member that waited on it would wait on itself. Nothing was written", req.For, req.Bead)
		}
		up, err := row.Parents()
		if err != nil {
			return b, fmt.Errorf("%s's edges did not decode (%v). Nothing was written", req.For, err)
		}
		if slices.Contains(up, req.Bead) {
			return b, refuse("%s is a member of %s, which already waits on its members, and bd refuses a wait from a parent onto its own descendant. Nothing was written", req.For, req.Bead)
		}
		if st.edge != "" && st.edge != ledger.EdgeBlocks && st.edge != ledger.EdgeRelatesTo {
			return b, refuse("%s already has a %s edge onto %s, and bd keeps one edge per pair of beads. Remove it, then run again: gc bd dep remove %s %s%s. Nothing was written", req.Bead, st.edge, req.For, req.Bead, req.For, w.dbFlag())
		}
		return b, nil
	}
	rigs, err := w.Runtime.Rigs()
	if err != nil {
		return b, fmt.Errorf("%s is not in %s's store, and the city's rigs did not read (%v), so the store that holds it cannot be named. Nothing was written", req.For, req.Bead, err)
	}
	best := ""
	for _, r := range rigs {
		if r.Prefix != "" && strings.HasPrefix(req.For, r.Prefix+"-") && len(r.Prefix) > len(best) {
			best, b.rig = r.Prefix, r.Name
		}
	}
	if b.rig == "" {
		return b, refuse("%s's prefix names no rig the city has, so no store holds it to wait on. Nothing was written", req.For)
	}
	row, err := w.Elsewhere(b.rig, req.For)
	switch {
	case err != nil:
		return b, fmt.Errorf("could not read %s in rig %s (%v). Nothing was written", req.For, b.rig, err)
	case row == nil:
		return b, refuse("rig %s's store holds no bead %s, so there is nothing to wait for. Nothing was written", b.rig, req.For)
	}
	b.row, b.landed = row, row.Status() == "closed"
	return b, nil
}

// admissible refuses an outcome the bead's state rules out, before any write.
// An epic takes none: its members are its work, so the start never sends one,
// on a closer's arm too, and the operator steers an epic by a park and closes
// it at its review.
func (w *Waits) admissible(req Request, st state) error {
	if st.row.IssueType() == "epic" {
		return refuse("%s is an epic, whose members are its work, so no pool works it and nothing would send it: it never starts by itself, no validating closer checks it, the operator steers it by a park rather than a placement (docs/steering.md, A park), and it closes only on their ruling at its review (docs/epics.md, How an epic closes). To have its work wait for %s, park it, which holds each of its members that has not started until %s lands: gctk bead park %s --waiting-on %s%s. Nothing was written",
			req.Bead, req.For, req.For, req.Bead, req.For, w.dbFlag())
	}
	closerArmed := st.armed != nil && st.armed.Formula() == closer
	switch req.Then {
	case Start:
		switch {
		case closerArmed:
			return refuse("%s is armed for its validating closer (%s), so it is checked and closed once what it waits on lands and does not start. To have it start instead, disarm it, then run again: gctk bead disarm %s%s --reason %s. Nothing was written",
				req.Bead, closer, req.Bead, w.dbFlag(), shQuote("starts once "+req.For+" lands instead"))
		case len(st.held) > 0 && st.sent == "":
			return refuse("%s is held for the operator's placement (%s), so it starts when they place it, not by itself. Run --then placement to have it wait on %s as well: their placement arms it while %s holds it. Nothing was written",
				req.Bead, strings.Join(st.held, ", "), req.For, req.For)
		case st.sent != "":
			return nil
		}
		why, err := reaction.Admitted(st.row)
		if err != nil {
			return fmt.Errorf("could not read %s's parent (%v), so intake cannot decide. Nothing was written", req.Bead, err)
		}
		if why == "" && !req.OperatorRouted {
			return refuse("intake leaves %s for the operator to place: it has no parent epic, no anchor_bead and no failure_key, and only a sitting where the operator routed it passes --operator-routed. Run --then placement, which holds it for their placement while it waits on %s. Nothing was written", req.Bead, req.For)
		}
	case Placement:
		switch {
		case closerArmed:
			return refuse("%s is armed for its validating closer (%s), so it is checked and closed once what it waits on lands, and no placement is left for the operator. Nothing was written", req.Bead, closer)
		case st.sent != "":
			return refuse("%s is sent already (%s), so no placement is left for the operator. Run --then start to have it wait on %s there, or stop it first (the work skill, Stop or redirect work already sent), then run again. Nothing was written", req.Bead, st.sent, req.For)
		case len(st.held) > 0:
			return nil
		}
		why, err := reaction.Admitted(st.row)
		if err != nil {
			return fmt.Errorf("could not read %s's parent (%v), so intake cannot decide. Nothing was written", req.Bead, err)
		}
		if why != "" {
			return refuse("intake admits %s, %s, so it is not left for the operator to place, and no writer holds such work for placement. Run --then start to have it start by itself once %s lands. Nothing was written", req.Bead, why, req.For)
		}
	case Close:
		if st.sent != "" {
			return refuse("%s is sent already (%s) as work. To have it checked and closed instead, stop that first (the work skill, Stop or redirect work already sent), then run again. Nothing was written", req.Bead, st.sent)
		}
	}
	return nil
}

// gate files the human gate in the bead's own store that stands in for a wait
// on a bead in another store, one open gate per bead and blocker however often
// it runs, and returns its id.
func (w *Waits) gate(req Request, b blocker) (string, error) {
	what := "can start"
	switch req.Then {
	case Placement:
		what = "can be placed"
	case Close:
		what = "is checked and closed"
	}
	title := "Clear once " + req.For + " closes in " + b.rig + ", so " + req.Bead + " " + what
	body := req.Bead + " waits for " + req.For + " " + fmt.Sprintf("%q", b.row.Title()) + ", which rig " + b.rig + "'s store holds. " +
		"bd keeps an edge between two stores as one that holds nothing, so this gate holds " + req.Bead + " instead. " +
		"Clear it once " + req.For + " closes: gc bd --rig " + b.rig + " show " + req.For + "."
	res := w.Runtime.Script("human-gate.sh", "--subject", req.Bead, "--key", "waits-for-"+req.For, "--message", title+"\n"+body)
	if f := res.Failure(); f != "" {
		return "", fmt.Errorf("%s is in rig %s's store, where a wait from %s holds nothing, and the human gate that stands in for it did not land (human-gate.sh: %s). Nothing else was written. Run again once the cause is fixed: %s", req.For, b.rig, req.Bead, f, req.Command()+w.dbFlag())
	}
	gate := res.Tail()
	if !gateID.MatchString(gate) {
		return "", fmt.Errorf("human-gate.sh exited 0 on %s and named no gate (it printed %q), so whether the gate is filed is unknown. Nothing else was written. Run again, which finds a gate that landed: %s", req.Bead, gate, req.Command()+w.dbFlag())
	}
	w.say("%s waits on the human gate %s, which a person clears once %s closes in rig %s", req.Bead, gate, req.For, b.rig)
	return gate, nil
}

// pool is the pool a start or a closer goes to: the one named, or the rig's
// polecat pool.
func (w *Waits) pool(named string) (string, error) {
	if named != "" {
		return named, nil
	}
	p, err := place.PolecatPool(w.Runtime, w.Rig)
	if err != nil {
		return "", fmt.Errorf("the polecat pool of rig %s could not be named (%v)", w.Rig, err)
	}
	return p, nil
}

// lift removes every spelling of hold:mayor the bead carries now, with its
// note, in one write. A bead that carries none is not written.
func (w *Waits) lift(bead string) error {
	row, err := w.find(bead)
	if err != nil {
		return err
	}
	if row == nil {
		return fmt.Errorf("%s does not resolve", bead)
	}
	spellings := gascity.Spellings(row.Labels(), hold)
	if len(spellings) == 0 {
		return nil
	}
	wr := w.Ledger.Write(bead)
	for _, s := range spellings {
		wr.RemoveLabel(s)
	}
	wr.Note(liftNote + w.stamp() + ": it waits on the landing that ends its job, and its validating closer checks it then.")
	return w.Ledger.Commit(wr)
}

// briefed reports whether the latest close brief in notes, the one the
// validating closer checks, is already this one: held on on alone, with body as
// its lines. Its lines run to the next heading or to the note the arm or the
// lift writes after it. The same words in an older brief do not count, since
// the closer checks the latest.
func briefed(notes, on, body string) bool {
	lines := strings.Split(notes, "\n")
	at := -1
	for i, l := range lines {
		if strings.HasPrefix(l, "## Close brief (") {
			at = i
		}
	}
	if at < 0 {
		return false
	}
	if m := briefHeading.FindStringSubmatch(lines[at]); m == nil || m[1] != on {
		return false
	}
	end := len(lines)
	for i := at + 1; i < len(lines); i++ {
		if l := lines[i]; strings.HasPrefix(l, "## ") || strings.HasPrefix(l, "deferred-dispatch: ") || strings.HasPrefix(l, liftNote) {
			end = i
			break
		}
	}
	return strings.TrimSpace(strings.Join(lines[at+1:end], "\n")) == strings.TrimSpace(body)
}

// find is the bead's record in the store, closed or not, nil when the store
// does not hold it.
func (w *Waits) find(id string) (*ledger.Record, error) {
	rows, err := w.Ledger.Find(ledger.ByID(id).WithClosed())
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if r.ID == id {
			return r, nil
		}
	}
	return nil, nil
}

func (w *Waits) stamp() string {
	now := time.Now
	if w.Now != nil {
		now = w.Now
	}
	return now().UTC().Format(time.RFC3339)
}

// dbFlag is the --db a remedy names, empty when the store is unnamed.
func (w *Waits) dbFlag() string {
	if w.DB == "" {
		return ""
	}
	return " --db " + w.DB
}

// retry is req as the command to run again once the live run on formula has
// stopped. A start that names no formula of its own takes that run's, so the
// work stopped is the work that starts, unless the run is a closer's, which
// starts no work.
func retry(req Request, formula string) string {
	if req.Then == Start && req.Formula == "" && formula != closer {
		req.Formula = formula
	}
	return req.Command()
}

// landingOf says, for the bead's outcome, when what it waits on lands.
func landingOf(req Request, b blocker, gate string) string {
	switch {
	case gate != "":
		return "a person clears " + gate + ", which they do once " + req.For + " closes in rig " + b.rig
	case b.landed:
		return req.For + ", closed already, no longer holds it"
	}
	return req.For + " closes"
}

// Line is what a wait says it did, in one line.
func (out Waited) Line(req Request) string {
	on := req.For
	if out.Gate != "" {
		on = out.Gate + ", the human gate that stands in for " + req.For
	}
	line := "wait: " + req.Bead + " waits on " + on + ": " + out.How
	if out.Already {
		line += ". It was in place already, so nothing was written"
	}
	return line
}

// value is a String key's value on r, trimmed.
func value(k ledger.Key[string], r *ledger.Record) string {
	v, _, _ := k.Get(r)
	return strings.TrimSpace(v)
}

// prefixOf is a bead id's prefix, the text before its first dash, by which bd
// tells whether an edge between two beads stays in one store.
func prefixOf(id string) string {
	p, _, _ := strings.Cut(id, "-")
	return p
}

func clause(reason string) string {
	if reason = strings.TrimSpace(reason); reason == "" {
		return ""
	}
	return ": " + reason
}

func onFormula(f string) string {
	if f == "" {
		return ""
	}
	return " on " + f
}

// shQuote is text in single quotes, each quote in it escaped, so a command a
// message names pastes whole.
func shQuote(text string) string {
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}
