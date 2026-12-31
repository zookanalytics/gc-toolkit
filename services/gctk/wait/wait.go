// Package wait makes a bead wait on other work, and settles what happens to the
// bead once that work lands: it starts by itself, it stays for the operator's
// placement, or it is checked and closed. `gctk bead wait` makes it. The caller
// names the bead, the work it waits on and the outcome. The outcome goes through
// the code that does that act, which answers for the bead's state: the arm for a
// start and for the validating closer's check, and the placement hold's write
// for a placement. Where that code refuses because something else already sets
// where the bead goes, such as a dispatch made already or a pull request the
// bead owns, the wait is written alone and the line gives that code's reason.
// Any other refusal writes nothing.
//
// The wait is a blocks edge, written through the ledger, which refuses one that
// would hold nothing. bd keeps an edge between beads of two id prefixes as one
// into another store, and such an edge holds nothing, so a bead that waits on a
// bead in another rig's store waits by bd's cross-repository dependency
// instead ([ledger.External]): its store's config names the other rig's store,
// the bead waited on carries the provides label bd ship gives it, and bd holds
// the bead until that bead closes. The outcome then applies as it does on a
// wait in one store.
//
// Wait makes each outcome's writes in one order, each taking its exit, so a run
// again after a stop finishes the act, and the command's help says what each
// outcome writes and refuses. Intake decides whether a bead may start by itself
// (docs/steering.md, "The intake rule"), and whether a bead the arm would take
// is left for the operator's placement.
//
// The whole wait is made under the bead's dispatch lock, from its first read to
// its last write. gctk bead arm, gctk bead disarm and each start take the same
// lock, so none of them reads or writes the bead between the wait's read and
// its writes, and a start that takes the lock after the wait reads the wait.
//
// It asks waits what holds the bead and which live runs are its work, the arm
// whether it takes an arm and to arm it, reaction whether intake admits the
// bead, place for the rig's polecat pool, hold for the write that holds a bead
// for placement, and the runtime for the city's rigs. No domain asks it.
package wait

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm"
	"github.com/zookanalytics/gc-toolkit/services/gctk/hold"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/place"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr"
	prrecord "github.com/zookanalytics/gc-toolkit/services/gctk/pr/record"
	"github.com/zookanalytics/gc-toolkit/services/gctk/reaction"
	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
)

// The outcomes a caller names.
const (
	Start     = "start"
	Placement = "placement"
	Close     = "close"
	HandOff   = "hand-off"
)

// liftNote opens the note the lift writes, which ends the close brief before it.
const liftNote = "hold:mayor lifted at "

// briefHeading is the heading of a close brief held on other work, as this
// verb and converse-signoff.sh write it: the beads it is held on, comma-joined,
// then the time.
var briefHeading = regexp.MustCompile(`^## Close brief \(held on ([^ ]+), [^ ]+\)$`)

// Waits is the verb over one store: its ledger, the Gas City it asks for the
// rigs and the pack's scripts, the arm it asks and arms through, the bead's rig, whose
// polecat pool a start and a closer go to, the store's .beads directory, which a
// remedy names, the opener of another rig's store, the clock a note's time is
// read from, and where the lines it says as it goes are written.
type Waits struct {
	Ledger  *ledger.Ledger
	Runtime gascity.Runtime
	// Admit is the arm's answer for a request, with nothing written
	// (arm.Arms.Admit).
	Admit func(arm.Request) (string, error)
	// Arm arms a bead whose dispatch lock the wait holds, as gctk bead arm does
	// once it holds the lock (arm.Arms.ArmLocked).
	Arm func(arm.Request) (string, error)
	// Locked runs an act while it holds a bead's dispatch lock, as gctk bead arm
	// holds it.
	Locked func(id string, act func() error) error
	// Judge is the act a pass of the deferred-dispatch start would take on the
	// bead's arm, and false when it carries none (arm.Arms.DryStart).
	Judge func(id string) (arm.Act, bool, error)
	Rig   string
	DB    string
	// Scripts is the pack's scripts directory, GCTK_SCRIPTS_DIR, which each
	// command the wait prints names for its delegates, empty when unnamed.
	Scripts string
	// Self is the names this session goes by, its session name, its session id,
	// its agent address and its alias: a run whose live member one of them
	// holds is this session's own.
	Self []string
	// Elsewhere opens another rig's store, from that rig's row in the city's
	// rig list.
	Elsewhere func(rig gascity.Rig) *ledger.Ledger
	Now       func() time.Time
	Log       func(string)
}

// Request is one wait: the bead, the bead it waits on, and what happens once
// that bead lands. Route and Formula send a start elsewhere than the rig's
// polecat pool and its default formula, and To names the agent a hand-off goes
// to. Reason says why the bead waits, Brief what the landing fixes for a close
// and what to check then, and OperatorRouted that the operator routed this work
// in a sitting.
type Request struct {
	Bead, For, Then string
	Route, Formula  string
	To              string
	Reason, Brief   string
	OperatorRouted  bool
}

// Waited is what a wait did: whether everything it asks was in place already,
// with nothing written, in a sentence what this run did beyond the wait, in the
// words of the code that did it, the rig whose store holds the bead it waits on
// when the wait is a cross-repository dependency, which a bead closed already
// takes none of, what of the bead it waits on shows it landed, and what the
// city's readers answer for the bead once the wait is written.
type Waited struct {
	Already bool
	How     string
	Rig     string
	Landed  string
	Report  string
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

// Validate refuses a call for what it asks, before anything is read.
func Validate(req Request) error {
	switch {
	case req.Bead == "" || req.For == "":
		return refuse("wait needs <bead> and --for <bead it waits on>")
	case req.For == req.Bead:
		return refuse("%s cannot wait on itself. Nothing was written", req.Bead)
	case req.Then != Start && req.Then != Placement && req.Then != Close && req.Then != HandOff:
		return refuse("--then %q is not an outcome: name start, for %s to start by itself once %s lands, placement, for it to wait for the operator's placement as well, close, for it to be checked and closed then, or hand-off with --to <agent>, for it to be handed to that named agent then. Nothing was written", req.Then, req.Bead, req.For)
	case req.Then == HandOff && strings.TrimSpace(req.To) == "":
		return refuse("--then hand-off needs --to <agent>, the named agent %s is handed to once %s lands, by the qualified name gc agent list prints. Nothing was written", req.Bead, req.For)
	case req.Then != HandOff && req.To != "":
		return refuse("--to names the agent a hand-off goes to, and --then %s hands nothing over. Nothing was written", req.Then)
	case req.Then == Close && req.brief() == "":
		return refuse("--then close needs --brief \"<what %s's landing fixes here, and what to check once it has>\", which the validating closer checks before it closes %s. Nothing was written", req.For, req.Bead)
	case req.Then == Close && briefEnd(req.brief()) != "":
		return refuse("--brief holds a line that opens %q, which in the bead's notes reads as the start of the note after the brief, so the validating closer and a run again would read the brief as ending there. Write that line another way, such as a ### heading in place of a ## one. Nothing was written", briefEnd(req.brief()))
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

// brief is the close brief as the bead's notes keep it, the text Validate
// checks and the close writes.
func (req Request) brief() string { return strings.TrimSpace(req.Brief) }

// Command is the wait as gctk's command line, which a message prints through
// printed.
func (req Request) Command() string {
	s := "gctk bead wait " + req.Bead + " --for " + req.For + " --then " + req.Then
	if req.Route != "" {
		s += " --route " + req.Route
	}
	if req.Formula != "" {
		s += " --on " + req.Formula
	}
	if req.To != "" {
		s += " --to " + req.To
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

// state is what the wait read of the bead before its first write: its row, the
// type of the edge it has onto the bead it waits on, if any, the first live run
// in root order that works it and runs the work gate (waits.WorkRun), each
// live run the wait does not stop on a bead that owns a PR open on the record,
// by its root and formula, and whether it carries an arm, as gctk bead holds
// reads one.
type state struct {
	row    *ledger.Record
	edge   string
	run    waits.Run
	goesOn []string
	armed  bool
}

// plan is what the outcome writes after the wait, as the code that does each
// act answered for the bead: the arm to write and its target, the same arm's
// sentence when it stands already, the reason the bead keeps its course when
// that code refuses for one, which leaves the wait alone, the placement hold,
// and the spellings of hold:mayor the bead carries.
type plan struct {
	pool    string
	arm     bool
	already string
	alone   string
	hold    bool
	held    []string
}

// blocker is the bead waited on: its row, and whether it has landed. For a
// bead in another rig's store it also names that rig, the ledger over its
// store, the rig's path, which the dependency's project entry names, the
// dependency, and the entry the bead's own store holds for the rig already,
// empty when it holds none.
type blocker struct {
	row    *ledger.Record
	landed bool
	rig    string
	ext    *ledger.Ledger
	path   string
	x      ledger.External
	entry  string
}

func (w *Waits) say(format string, args ...any) {
	if w.Log != nil {
		w.Log(fmt.Sprintf(format, args...))
	}
}

// Wait makes the bead wait, and sets what happens once the wait lands, under
// the bead's dispatch lock.
func (w *Waits) Wait(req Request) (Waited, error) {
	if err := Validate(req); err != nil {
		return Waited{}, err
	}
	again := w.printed(req.Command())
	var out Waited
	held := false
	err := w.Locked(req.Bead, func() error {
		held = true
		var err error
		out, err = w.wait(req, again)
		return err
	})
	if err != nil && !held {
		return Waited{}, fmt.Errorf("%v: %s", err, again)
	}
	return out, err
}

// wait reads the bead, asks the code that does the outcome's act for its answer,
// refuses what it cannot do as asked, and makes the wait and its outcome. It
// runs under the bead's dispatch lock.
func (w *Waits) wait(req Request, again string) (Waited, error) {
	var out Waited
	st, err := w.read(req)
	if err != nil {
		return out, err
	}
	b, err := w.blocker(req, st)
	if err != nil {
		return out, err
	}
	pl, err := w.plan(req, st, again)
	if err != nil {
		return out, err
	}
	wrote := false
	on, err := w.write(req, st, b, again, &wrote)
	if err != nil {
		return out, err
	}
	if !b.landed {
		out.Rig = b.rig
	}
	out.Landed = landedOf(req, b)
	switch {
	case pl.alone != "":
		out.How = "it keeps its course, since " + pl.alone + goesOn(st)
	case req.Then == HandOff && pl.already != "":
		out.How = pl.already
	case req.Then == HandOff:
		said, err := w.Arm(arm.Request{ID: req.Bead, Target: pl.pool, HandOff: true, Reason: "waits for " + req.For + clause(req.Reason)})
		if err != nil {
			return out, fmt.Errorf("%s waits on %s, but the arm that hands it to %s did not land (%s), so it would never be handed over. Run again once the cause is fixed: %s", req.Bead, on, pl.pool, strings.TrimPrefix(err.Error(), "refused: "), again)
		}
		wrote = true
		out.How = "it is set to be handed to " + pl.pool + " once nothing holds it: " + firstSentence(said)
	case req.Then == Start && pl.already != "":
		out.How = pl.already
	case req.Then == Start:
		said, err := w.Arm(arm.Request{ID: req.Bead, Target: pl.pool, Formula: req.Formula, Reason: "waits for " + req.For + clause(req.Reason)})
		if err != nil {
			return out, fmt.Errorf("%s waits on %s, but the arm that starts it did not land (%s), so it would never start by itself. Run again once the cause is fixed: %s", req.Bead, on, strings.TrimPrefix(err.Error(), "refused: "), again)
		}
		wrote = true
		out.How = "it is set to start by itself: " + firstSentence(said)
	case req.Then == Placement && pl.hold:
		wr := w.Ledger.Write(req.Bead)
		hold.Write(wr, "Held for placement at "+w.stamp()+": waits for "+req.For+clause(req.Reason)+".")
		if err := w.Ledger.Commit(wr); err != nil {
			return out, fmt.Errorf("%s waits on %s, but the hold:mayor that leaves it for the operator's placement did not land (%v). Run again once the cause is fixed: %s", req.Bead, on, err, again)
		}
		wrote = true
		out.How = "it is held for the operator's placement (" + gascity.HoldMayor + ")"
	case req.Then == Placement:
		out.How = "it carries " + strings.Join(pl.held, ", ") + " already, which it keeps"
	case req.Then == Close:
		body := req.brief()
		if !briefed(st.row.Notes(), on, body) {
			wr := w.Ledger.Write(req.Bead)
			wr.Note("## Close brief (held on " + on + ", " + w.stamp() + ")\n" + body)
			if err := w.Ledger.Commit(wr); err != nil {
				return out, fmt.Errorf("%s waits on %s, but the close brief the validating closer checks did not land (%v), so no closer is armed. Run again once the cause is fixed: %s", req.Bead, on, err, again)
			}
			wrote = true
		}
		said := pl.already
		if pl.arm {
			if said, err = w.Arm(arm.Request{ID: req.Bead, Target: pl.pool, Formula: reaction.Closer, Reason: "waits for " + req.For + "; the validating closer checks it once that lands"}); err != nil {
				return out, fmt.Errorf("%s waits on %s and carries its close brief, but the validating closer's arm did not land (%s), so nothing would check it. Run again once the cause is fixed: %s", req.Bead, on, strings.TrimPrefix(err.Error(), "refused: "), again)
			}
			wrote = true
		}
		lifted, err := w.lift(req.Bead)
		if err != nil {
			return out, fmt.Errorf("%s waits on %s with its validating closer armed, but the lift of its hold:mayor did not land (%v), and while the hold stays the closer does not run. Run again to finish: %s", req.Bead, on, err, again)
		}
		wrote = wrote || lifted
		out.How = "its close brief is in its notes, and its validating closer is set: " + firstSentence(said)
		if lifted {
			out.How += ", and its hold:mayor is lifted"
		}
	}
	out.Already = !wrote
	out.Report = w.report(req.Bead)
	return out, nil
}

// write writes the wait: an edge onto the bead in this store, or the
// cross-repository dependency on a bead in another rig's, which needs none once
// that bead has landed. It returns what the bead waits on.
func (w *Waits) write(req Request, st state, b blocker, again string, wrote *bool) (string, error) {
	switch {
	case b.rig != "" && b.landed:
		w.say("%s in rig %s is closed already, so %s takes no wait on it", req.For, b.rig, req.Bead)
	case b.rig != "":
		if err := w.external(req, st, b, again, wrote); err != nil {
			return "", err
		}
	case st.edge != ledger.EdgeBlocks:
		// bd keeps one edge per pair of beads, so a relates-to link between the
		// two goes before the wait, as a placement removes one before a parent.
		if st.edge == ledger.EdgeRelatesTo {
			if err := w.Ledger.Unrelate(req.Bead, req.For); err != nil {
				return "", fmt.Errorf("the removal of %s's relates-to link to %s did not land (%v), and bd refuses a wait beside it. Nothing else was written. Run again: %s", req.Bead, req.For, err, again)
			}
			*wrote = true
		}
		if err := w.Ledger.AddBlocker(req.Bead, req.For); err != nil {
			return "", fmt.Errorf("the wait of %s on %s did not land (%v), so nothing more was written. Run again once the cause is fixed: %s", req.Bead, req.For, err, again)
		}
		*wrote = true
		w.say("%s waits on %s", req.Bead, req.For)
	}
	return req.For, nil
}

// external writes a wait on a bead in another rig's store as bd's
// cross-repository dependency, which holds the bead until that bead closes.
// Each of its writes is left out where it is in place already, in this order:
// the bead's store names the rig's store at the rig's path, the bead waited on
// carries the export label bd ship finds it by, then the provides label bd ship
// gives it, and the bead carries the dependency.
func (w *Waits) external(req Request, st state, b blocker, again string, wrote *bool) error {
	key := projectKey(b.rig)
	if b.entry == "" {
		if err := w.Ledger.SetConfig(key, b.path); err != nil {
			return fmt.Errorf("%s's store did not take %s (%v), the entry by which bd finds rig %s's store, so nothing more was written. Run again once the cause is fixed: %s", req.Bead, key, err, b.rig, again)
		}
		*wrote = true
		w.say("%s's store names rig %s's store at %s (%s)", req.Bead, b.rig, b.path, key)
	}
	labels := b.row.Labels()
	if !slices.Contains(labels, b.x.ProvidesLabel()) {
		if !slices.Contains(labels, b.x.ExportLabel()) {
			wr := b.ext.Write(req.For)
			wr.AddLabel(b.x.ExportLabel())
			if err := b.ext.Commit(wr); err != nil {
				return fmt.Errorf("the label %s on %s in rig %s's store did not land (%v), so %s does not wait on it yet. Run again once the cause is fixed: %s", b.x.ExportLabel(), req.For, b.rig, err, req.Bead, again)
			}
			*wrote = true
		}
		if err := b.ext.Ship(req.For); err != nil {
			return fmt.Errorf("bd ship did not give %s the label %s in rig %s's store (%v), so %s does not wait on it yet. Run again once the cause is fixed: %s", req.For, b.x.ProvidesLabel(), b.rig, err, req.Bead, again)
		}
		*wrote = true
		w.say("%s carries %s in rig %s's store, so bd reads a wait on it as met once it closes", req.For, b.x.ProvidesLabel(), b.rig)
	}
	edges, err := st.row.Edges()
	if err != nil {
		return fmt.Errorf("%s's edges did not decode (%v). Run again once the cause is fixed: %s", req.Bead, err, again)
	}
	if slices.ContainsFunc(edges, func(e ledger.Edge) bool { return e.ID == b.x.Ref() && e.Type == ledger.EdgeBlocks }) {
		return nil
	}
	if err := w.Ledger.AddExternal(req.Bead, b.x); err != nil {
		return fmt.Errorf("the wait of %s on %s did not land (%v). Run again once the cause is fixed: %s", req.Bead, b.x.Ref(), err, again)
	}
	*wrote = true
	w.say("%s waits on %s, bd's cross-repository dependency on %s in rig %s", req.Bead, b.x.Ref(), req.For, b.rig)
	return nil
}

// projectKey is the config key of rig's entry among bd's external projects.
func projectKey(rig string) string { return "external_projects." + rig }

// read reads the bead, its waits and the runs that work it, and refuses a bead
// this wait cannot hold as asked, whatever its outcome.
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
		h, err = snap.Holds(req.Bead)
	}
	if err != nil {
		return st, fmt.Errorf("could not read what holds %s (%v). Nothing was written", req.Bead, err)
	}
	st.armed = h.Arm != nil
	if len(h.Foreign) > 0 {
		f := h.Foreign[0].ID
		return st, refuse("%s carries a wait edge onto %s, which its store does not hold, so that edge holds nothing and would read as a wait while nothing holds it. Remove it, then run again: gc bd dep remove %s %s%s. Nothing was written", req.Bead, f, req.Bead, f, w.Ledger.ScopeSuffix())
	}
	if row.Status() == "pinned" {
		return st, refuse("%s is pinned, a bead that stays open indefinitely, and bd holds no pinned bead on a wait, so a wait on it would hold nothing. Nothing was written", req.Bead)
	}
	work, err := waits.WorkOf(w.Ledger, req.Bead, "")
	if err != nil {
		return st, fmt.Errorf("could not read the runs that work %s (%v), so whether one would go on past the wait cannot be told. Nothing was written", req.Bead, err)
	}
	result, _, err := prrecord.Result.Get(row)
	if err != nil {
		return st, fmt.Errorf("%s's merge_result did not decode (%v), so whether it owns an open PR cannot be told. Nothing was written", req.Bead, err)
	}
	// A live run that is the bead's work and has no step that runs the work gate
	// goes on past the wait. A first reaction is none of its work, so the outcome
	// named applies as on a bead no run works. The wait still holds what is left
	// of the bead's course when that respects a wait: a PR open on the record,
	// which the landing order does not merge while a wait of the bead's own
	// stands (pr.KindWait).
	openPR := prrecord.OnRecord(strings.TrimSpace(result))
	for _, r := range work.Runs {
		if r.WorkGate {
			if st.run.Root == "" {
				st.run = r.Run
			}
			continue
		}
		if openPR {
			st.goesOn = append(st.goesOn, r.Root+onFormula(r.Formula))
			continue
		}
		holders, err := waits.RunHolders(w.Ledger, r.Root)
		if err != nil {
			return st, fmt.Errorf("could not read who works %s's run %s (%v), so which way on to give cannot be told. Nothing was written", req.Bead, r.Root, err)
		}
		fresh := req
		fresh.Bead = "<the new bead>"
		why := fmt.Sprintf("%s has a live run, %s%s, that would not wait for %s: no step of it carries work_gate, the mark of the step that ends a run on a bead that still waits, and %s owns no PR open on the record, whose merge the wait would hold",
			req.Bead, r.Root, onFormula(r.Formula), req.For, req.Bead)
		if slices.ContainsFunc(holders, func(h string) bool { return slices.Contains(w.Self, h) }) {
			return st, refuse("%s. This session holds a step of that run, so that run is its own to finish. To have the work wait, file it again as a new bead and make the new bead wait: %s. Nothing was written",
				why, w.printed(retry(fresh, r.Formula, r.Closer)))
		}
		return st, refuse("%s. To stop that run and have %s wait, run: %s && %s. To leave that run be, file the work again as a new bead and make the new bead wait: %s. Nothing was written",
			why, req.Bead, w.stop(req.Bead), w.printed(retry(req, r.Formula, r.Closer)), w.printed(retry(fresh, r.Formula, r.Closer)))
	}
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
		// bd counts a blocks edge as a reason to hold a bead only while the bead it
		// names is neither closed nor pinned (blockingReasonSQL in
		// internal/storage/issueops/blocked_consistency.go, beads v1.4.0), so a
		// wait on a pinned bead holds nothing.
		if row.Status() == "pinned" {
			return b, refuse("%s is pinned, a bead that stays open indefinitely, and bd holds no bead on a wait onto a pinned bead, so a wait on it would hold nothing while it reads as one. Nothing was written", req.For)
		}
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
			return b, refuse("%s already has a %s edge onto %s, and bd keeps one edge per pair of beads. Remove it, then run again: gc bd dep remove %s %s%s. Nothing was written", req.Bead, st.edge, req.For, req.Bead, req.For, w.Ledger.ScopeSuffix())
		}
		return b, nil
	}
	rigs, err := w.Runtime.Rigs()
	if err != nil {
		return b, fmt.Errorf("%s is not in %s's store, and the city's rigs did not read (%v), so the store that holds it cannot be named. Nothing was written", req.For, req.Bead, err)
	}
	var rig gascity.Rig
	for _, r := range rigs {
		if r.Prefix != "" && strings.HasPrefix(req.For, r.Prefix+"-") && len(r.Prefix) > len(rig.Prefix) {
			rig = r
		}
	}
	b.rig = rig.Name
	switch {
	case rig.Name == "":
		return b, refuse("%s's prefix names no rig the city has, so no store holds it to wait on. Nothing was written", req.For)
	case rig.Path == "":
		return b, fmt.Errorf("the city names no path for rig %s, so its store cannot be opened to read %s. Nothing was written", rig.Name, req.For)
	case !projectName.MatchString(rig.Name):
		return b, refuse("rig %s's name holds a character the project of bd's cross-repository dependency cannot carry, which takes lowercase letters, digits, - and _ alone, so %s cannot wait on %s by one. Nothing was written", rig.Name, req.Bead, req.For)
	}
	b.ext = w.Elsewhere(rig)
	rows, err := b.ext.Find(ledger.ByID(req.For).WithClosed())
	if err != nil {
		return b, fmt.Errorf("could not read %s in rig %s (%v). Nothing was written", req.For, rig.Name, err)
	}
	if i := slices.IndexFunc(rows, func(r *ledger.Record) bool { return r.ID == req.For }); i >= 0 {
		b.row = rows[i]
	}
	switch {
	case b.row == nil:
		return b, refuse("rig %s's store holds no bead %s, so there is nothing to wait for. Nothing was written", rig.Name, req.For)
	case b.row.Status() == "pinned":
		return b, refuse("%s is pinned, a bead that stays open indefinitely, and bd reads a cross-repository dependency as met only once the bead that provides it closes, so a wait on it would never land. Nothing was written", req.For)
	}
	b.landed = b.row.Status() == "closed"
	b.path, b.x = rig.Path, ledger.External{Project: rig.Name, Capability: req.For}
	key := projectKey(rig.Name)
	if b.entry, err = w.Ledger.Config(key); err != nil {
		return b, fmt.Errorf("could not read %s from %s's store (%v). Nothing was written", key, req.Bead, err)
	}
	if b.entry == "" {
		return b, nil
	}
	same, err := samePath(b.entry, rig.Path, w.DB)
	switch {
	case err != nil:
		return b, fmt.Errorf("%s's store names rig %s's store at %s (%s), relative to the store %s, and the working directory did not read (%v), so whether that is the rig's path is unknown. Nothing was written", req.Bead, rig.Name, b.entry, key, w.DB, err)
	case !same:
		return b, refuse("%s's store names rig %s's store at %s (%s), and the city keeps rig %s at %s, so bd would judge a wait on %s from a store that is not that rig's. Set the entry to the rig's path, then run again: gc bd config set %s %s%s. Nothing was written",
			req.Bead, rig.Name, b.entry, key, rig.Name, rig.Path, req.For, key, rig.Path, w.Ledger.ScopeSuffix())
	}
	return b, nil
}

// projectName is the form of a rig name the project of a cross-repository
// dependency carries: bd splits the reference at its colons, its config keys
// split at a dot and read without case, so a name with a colon, a dot or a
// capital letter names no entry bd finds.
var projectName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

// samePath reports whether entry, a project's entry in the config of the store
// at store, a .beads directory, names the directory path. bd reads a relative
// entry from the directory that holds the store (ResolveExternalProjectPath in
// beads v1.4.2's internal/config/config.go). A store named relative to the
// working directory, as --db takes one, is read from that directory, and the
// error is the working directory's when it cannot be read.
func samePath(entry, path, store string) (bool, error) {
	if !filepath.IsAbs(entry) {
		entry = filepath.Join(filepath.Dir(store), entry)
	}
	entry, err := filepath.Abs(entry)
	if err != nil {
		return false, err
	}
	return entry == filepath.Clean(path), nil
}

// plan asks the code that does the outcome's act what it would do with the
// bead, before any write, and refuses what that code refuses for any reason but
// a course set already. A start and the validating closer's check go through
// the arm. A placement leaves a bead that carries hold:mayor as it is, and for
// any other asks the arm whether it would take an arm at all, since the
// operator's placement arms a bead a wait holds (place.Place). Intake then
// decides whether work the arm would take may start by itself or is left for
// the operator to place.
func (w *Waits) plan(req Request, st state, again string) (plan, error) {
	var pl plan
	// An epic takes no outcome: its members are its work, so the start never
	// sends one, on a closer's arm too, and the operator steers an epic by a park
	// and closes it at its review.
	if st.row.IssueType() == "epic" {
		return pl, refuse("%s is an epic, whose members are its work, so no pool works it and nothing would send it: it never starts by itself, no validating closer checks it, the operator steers it by a park rather than a placement (docs/steering.md, A park), and it closes only on their ruling at its review (docs/epics.md, How an epic closes). To have its work wait for %s, park it, which holds each of its members that has not started until %s lands: %s. Nothing was written",
			req.Bead, req.For, req.For, w.printed("gctk bead park "+req.Bead+" --waiting-on "+req.For))
	}
	pl.held = gascity.Spellings(st.row.Labels(), gascity.HoldMayor)
	// A live run that runs the work gate sends the bead already, and its gate
	// holds a bead that still waits.
	if st.run.Root != "" {
		why := "its live run " + st.run.Root + " works it on " + st.run.Formula
		if req.Then == Placement {
			return pl, refuse("no placement is left for the operator on %s, since %s. Nothing was written", req.Bead, why)
		}
		pl.alone = why
		return pl, nil
	}
	if req.Then == Placement && len(pl.held) > 0 {
		return pl, nil
	}
	// A start and the validating closer go to a pool, which only an arm this
	// wait writes needs. When the pool cannot be named, the arm is asked about an
	// arm to any target, whose refusal for a course set already leaves the wait
	// alone. A bead that carries an arm is not asked so, since only the pool
	// tells the arm it carries from the one asked for.
	target, formula := "", ""
	var unnamed error
	switch req.Then {
	case Start:
		p, err := w.pool(req.Route)
		if err != nil {
			unnamed = fmt.Errorf("%v, so %s cannot be set to start by itself. Nothing was written. Name its pool with --route <rig>/<pool> and run again: %s", err, req.Bead, again)
		}
		target, formula = p, req.Formula
	case Close:
		p, err := w.pool("")
		if err != nil {
			unnamed = fmt.Errorf("%v, so no validating closer can check %s. Nothing was written. Run again once the roster names one polecat pool for rig %s: %s. A bead whose rig runs none, such as one in the city's own store, waits on a human gate that names %s instead (the waits skill, Wait on a person)", err, req.Bead, w.Rig, again, req.For)
		}
		target, formula = p, reaction.Closer
	case HandOff:
		target = strings.TrimSpace(req.To)
		city, err := arm.InCityStore(w.Runtime, req.Bead)
		if err != nil {
			return pl, fmt.Errorf("%v. Nothing was written", err)
		}
		if city {
			return pl, refuse("%s is in the city's own store, which no deferred-dispatch pass reads, so a hand-off set to wait for %s would never be made. Nothing was written. "+
				"File the work in a rig's store instead (gc bd --rig <rig> create) and make that bead wait: that rig's deferred-dispatch pass makes its hand-off once %s lands", req.Bead, req.For, req.For)
		}
	}
	if unnamed != nil && st.armed {
		return pl, unnamed
	}
	said, err := w.Admit(arm.Request{ID: req.Bead, Target: target, Formula: formula, HandOff: req.Then == HandOff})
	switch {
	case arm.Decided(err) && req.Then != Placement:
		pl.alone = "the arm refuses " + map[string]string{Start: "a start", Close: "its validating closer", HandOff: "a hand-off"}[req.Then] + ": " + strings.TrimPrefix(err.Error(), "refused: ")
		return pl, nil
	case arm.Decided(err):
		return pl, refuse("no placement is left for the operator on %s, since the arm their placement sets is refused: %s. Nothing was written", req.Bead, strings.TrimPrefix(err.Error(), "refused: "))
	case arm.Refused(err):
		return pl, refuse("%s. Nothing was written", strings.TrimPrefix(err.Error(), "refused: "))
	case err != nil:
		return pl, fmt.Errorf("could not ask the arm about %s (%v). Nothing was written", req.Bead, err)
	case unnamed != nil:
		return pl, unnamed
	}
	pl.pool, pl.already = target, said
	switch {
	case req.Then == Close, req.Then == HandOff:
		// A hand-off is the named agent's own work, which intake does not read
		// (docs/steering.md, "The intake rule").
		pl.arm = said == ""
		return pl, nil
	case said != "":
		return pl, nil
	}
	kind, why, err := reaction.Admitted(st.row)
	if err != nil {
		return pl, fmt.Errorf("could not read %s's parent (%v), so intake cannot decide. Nothing was written", req.Bead, err)
	}
	switch {
	case req.Then == Start && kind == "" && !req.OperatorRouted:
		return pl, refuse("intake leaves %s for the operator to place: it has no parent epic, no anchor_bead and no failure_key, and only a sitting where the operator routed it passes --operator-routed. To hold it for their placement while it waits on %s, run: %s. Nothing was written", req.Bead, req.For, w.printed(placementOf(req)))
	case req.Then == Placement && kind != "":
		return pl, refuse("intake admits %s, %s, so it is not left for the operator to place, and no writer holds such work for placement. Run --then start to have it start by itself once %s lands. Nothing was written", req.Bead, why, req.For)
	}
	pl.arm, pl.hold = req.Then == Start, req.Then == Placement
	return pl, nil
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
// note, in one write, and reports whether it wrote. A bead that carries none is
// not written.
func (w *Waits) lift(bead string) (bool, error) {
	row, err := w.find(bead)
	if err != nil {
		return false, err
	}
	if row == nil {
		return false, fmt.Errorf("%s does not resolve", bead)
	}
	spellings := gascity.Spellings(row.Labels(), gascity.HoldMayor)
	if len(spellings) == 0 {
		return false, nil
	}
	wr := w.Ledger.Write(bead)
	for _, s := range spellings {
		wr.RemoveLabel(s)
	}
	wr.Note(liftNote + w.stamp() + ": it waits on the landing that ends its job, and its validating closer checks it then.")
	return true, w.Ledger.Commit(wr)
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
		if endsBrief(lines[i]) != "" {
			end = i
			break
		}
	}
	return strings.TrimSpace(strings.Join(lines[at+1:end], "\n")) == strings.TrimSpace(body)
}

// briefBounds open the lines that end a close brief in the bead's notes: a
// heading, which starts the next note, and the notes the arm and the lift
// write after it.
var briefBounds = []string{"## ", "deferred-dispatch: ", liftNote}

// endsBrief is the bound a line of the notes opens with, empty for none.
func endsBrief(line string) string {
	for _, b := range briefBounds {
		if strings.HasPrefix(line, b) {
			return b
		}
	}
	return ""
}

// briefEnd is the bound the first line of a brief that would end it opens
// with, empty when no line of it would.
func briefEnd(brief string) string {
	for _, l := range strings.Split(brief, "\n") {
		if b := endsBrief(l); b != "" {
			return strings.TrimSpace(b)
		}
	}
	return ""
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

// dbFlag is gctk's own --db a remedy's gctk command names, empty when the
// store is unnamed.
func (w *Waits) dbFlag() string {
	if w.DB == "" {
		return ""
	}
	return " --db " + w.DB
}

// printed is cmd, a gctk command a message gives its caller to run, as the
// caller runs it: in a fresh shell, so with the scripts directory the wait was
// handed, from which the command's delegates run, such as run-cancel.sh for a
// release, and with the store the wait names.
func (w *Waits) printed(cmd string) string {
	dir := `"$(gc <binding> scripts-dir)"`
	if w.Scripts != "" {
		dir = shQuote(w.Scripts)
	}
	return "GCTK_SCRIPTS_DIR=" + dir + " " + cmd + w.dbFlag()
}

// stop is the command that stops the work on bead, its runs and its claim,
// and leaves it open and unrouted.
func (w *Waits) stop(bead string) string {
	return w.printed("gctk bead takeaway " + bead + " '<why it stops>' --release --no-wait")
}

// retry is req as the command to run once the live run on formula has
// stopped, or on the new bead that carries its work. A start that names no
// formula of its own takes that run's, so the work stopped is the work that
// starts, unless checks says the run's steps mark it a validating closer,
// which starts no work.
func retry(req Request, formula string, checks bool) string {
	if req.Then == Start && req.Formula == "" && !checks {
		req.Formula = formula
	}
	return req.Command()
}

// placementOf is a refused start as the placement to run instead, without the
// flags only a start takes, which Validate refuses on a placement.
func placementOf(req Request) string {
	req.Then, req.Route, req.Formula, req.OperatorRouted = Placement, "", "", false
	return req.Command()
}

// goesOn names the live runs on a bead with a PR open on the record that the
// wait stops none of, such as the PR's review.
func goesOn(st state) string {
	switch len(st.goesOn) {
	case 0:
		return ""
	case 1:
		return ". Its live run " + st.goesOn[0] + " goes on, since this command stops no run"
	}
	return ". Its live runs " + strings.Join(st.goesOn, ", ") + " go on, since this command stops no run"
}

// landedOf says what of the bead waited on shows that it has landed: that it
// has closed, and, for a bead in another store, which store. It is empty while
// that bead is open.
func landedOf(req Request, b blocker) string {
	switch {
	case !b.landed:
		return ""
	case b.rig != "":
		return req.For + " has closed in rig " + b.rig + ", so " + req.Bead + " takes no wait on it"
	}
	return req.For + " has closed already"
}

// report is what the city's readers answer for the bead once the wait is
// written (Report).
func (w *Waits) report(bead string) string { return Report(w.Ledger, w.Judge, bead) }

// Report is what the city's readers answer for bead now: what gctk bead holds
// reads of it, the act a pass of the deferred-dispatch start would take on an
// arm it carries (gctk bead start-armed --dry-run), which judge answers
// (arm.Arms.DryStart), the conditions the landing order reads on the merge of
// a PR open on the record from the bead's own waits, and each dispatch hold
// Gas City reads on it. A reader that cannot answer is said so, since what the
// caller wrote stands whatever the readers say.
func Report(l *ledger.Ledger, judge func(id string) (arm.Act, bool, error), bead string) string {
	rows, err := l.Find(ledger.ByID(bead).WithClosed())
	var row *ledger.Record
	for _, r := range rows {
		if r.ID == bead {
			row = r
		}
	}
	if err != nil || row == nil {
		return fmt.Sprintf("its row could not be read again (%v)", err)
	}
	var parts []string
	var h waits.Holds
	snap, err := waits.Read(l, bead)
	if err == nil {
		h, err = snap.Holds(bead)
	}
	if err != nil {
		parts = append(parts, "gctk bead holds could not read it ("+err.Error()+")")
	} else {
		parts = append(parts, "gctk bead holds reads it "+holdsLine(h))
	}
	if judge != nil {
		act, armed, err := judge(bead)
		switch {
		case err != nil:
			parts = append(parts, "the deferred-dispatch start's dry run could not read it ("+err.Error()+")")
		case armed:
			parts = append(parts, "the deferred-dispatch start's dry run "+actLine(act))
		}
	}
	if result, _, _ := prrecord.Result.Get(row); prrecord.OnRecord(strings.TrimSpace(result)) {
		conds, err := pr.OwnWaits(l, bead)
		switch {
		case err != nil:
			parts = append(parts, "the landing order's read of its PR's waits did not answer ("+err.Error()+")")
		case len(conds) == 0:
			parts = append(parts, "the landing order reads no wait of its own on its PR's merge")
		default:
			var ds []string
			for _, c := range conds {
				ds = append(ds, c.Detail)
			}
			parts = append(parts, "the landing order holds its PR's merge on its own waits: "+strings.Join(ds, "; "))
		}
	}
	for _, label := range row.Labels() {
		if gascity.IsDispatchHold(label) {
			parts = append(parts, "it carries "+strings.TrimSpace(label)+", a dispatch hold, and Gas City serves a bead that carries one to no hook, pool or route")
		}
	}
	return strings.Join(parts, "; ")
}

// holdsLine is gctk bead holds' answer in words: its status with every wait
// behind it, whether the bead is in flight, and its arm.
func holdsLine(h waits.Holds) string {
	var s string
	switch h.Status {
	case waits.Clear:
		s = "clear, with no wait that holds it"
	case waits.Blocked:
		s = "blocked by " + waitList(h.Waits)
	case waits.Held:
		s = "held by " + waitList(h.Waits)
	default:
		s = string(h.Status) + ", by " + waitList(h.Waits)
	}
	if h.InFlight != "" {
		s += ", in flight (" + h.InFlight + ")"
	}
	if h.Arm != nil {
		s += ", armed " + h.Arm.Course()
	}
	return s
}

// waitList names each wait: the bead waited on, the edge's type and that
// bead's status, and the ancestor whose wait it is.
func waitList(ws []waits.Wait) string {
	var out []string
	for _, x := range ws {
		s := x.ID + " (" + x.Type + ", " + x.Status + ")"
		if x.Ancestor != "" {
			s += " on its ancestor " + x.Ancestor
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		return "a wait it names no bead for"
	}
	return strings.Join(out, " and ")
}

// actLine is the start's act on an arm in words, with the start's own reason.
func actLine(a arm.Act) string {
	verb := map[string]string{
		arm.ActStart: "would send it", arm.ActHold: "holds it", arm.ActRetire: "retires its arm",
		arm.ActSent: "retires its arm, as its work is sent", arm.ActAsk: "asks a person", arm.ActLeave: "leaves it",
		arm.ActWithdrawn: "finds no arm", arm.ActFail: "fails",
	}[a.Action]
	if verb == "" {
		verb = a.Action
	}
	return verb + ": " + a.Why
}

// firstSentence is text up to the end of its first sentence, which for the
// arm's answer is the arm it wrote or found, leaving what it says holds the
// bead to the readers the line reports.
func firstSentence(text string) string {
	s, _, _ := strings.Cut(text, ". ")
	return strings.TrimSuffix(s, ".")
}

// Line is what a wait says it did, in one line: what the bead waits on, what
// this run did beyond the wait, and what the city's readers answer for the bead
// once the wait is written.
func (out Waited) Line(req Request) string {
	on := req.For
	if out.Rig != "" {
		on += " in rig " + out.Rig + "'s store, by bd's cross-repository dependency " + (ledger.External{Project: out.Rig, Capability: req.For}).Ref()
	}
	line := "wait: " + req.Bead + " waits on " + on
	if out.Landed != "" {
		line += " (" + out.Landed + ")"
	}
	line += ": " + out.How
	if out.Already {
		line += ". It was in place already, so nothing was written"
	}
	if out.Report != "" {
		line += ". Now " + out.Report
	}
	return line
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
