// Package send sends a bead that exists to a pool on a formula, or to a named
// agent, whatever holds it. `gctk bead send` makes it. The caller names the
// bead, where it goes and why, and the send reads what holds the bead and does
// the act that fits, each through the code that already does that act:
//
//   - Nothing holds the bead. A pool's send settles the priority a pour copies
//     once (queue-priority.sh settle) and slings the bead at once, as a
//     placement does. gc sling's exit 3 names the live runs of the formula
//     that work it already. A named agent's send is the arm's hand-off made at
//     once (arm.Arms.HandOverLocked).
//   - A wait holds it. The arm arms it, a pour for a pool (arm.Arms.ArmLocked)
//     and the hand-off's arm for a named agent, so the deferred-dispatch order
//     sends it once nothing does. The line then gives what the city's readers
//     answer for the bead (wait.Report).
//   - Anything else is refused with nothing written, with the reason and the
//     next step: a bead held for placement, whose placement sends it; a bead
//     sent already another way, which a release sends on; a bead at a status
//     other than open; and whatever the arm refuses (arm.Arms.Admit). The
//     witness takes mail and no bead, so a send to it is refused with the mail
//     that reaches it.
//
// The same send made already is a success that writes nothing: a live run of
// the formula on the bead, the bead routed or assigned to the named agent, or
// the same arm. A run whose pour Gas City stamped as failed (arm.FailedPour)
// is not that send. It works none of the bead, so the send names the run's
// cleanup in place of the success. A bead whose work stopped and kept its
// branch is sent again, since nothing sends it now.
//
// The send holds the bead's acceptance lock (recommendation.LockBead) and its
// dispatch lock from its first read to its last write, so it never races a
// placement, an Accept, a first reaction's exit, an arm, a disarm or a start.
//
// It asks place what shows a bead dispatched already (place.Dispatched), the
// arm whether it takes the arm and to make it, waits what holds the bead, wait
// what the city's readers answer once it is armed, and the runtime for the
// sling, the pack's priority writer and the caller's current claim. No domain
// asks it.
package send

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm"
	"github.com/zookanalytics/gc-toolkit/services/gctk/arm/record"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/place"
	"github.com/zookanalytics/gc-toolkit/services/gctk/recommendation"
	"github.com/zookanalytics/gc-toolkit/services/gctk/wait"
	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
)

// Sends is the send over one store: its ledger, the Gas City it slings through
// and runs the pack's scripts through, the arm over the same store, the bead's
// rig, which a sling runs under, the store's .beads directory, which the
// priority writer and each printed command name, the pack's scripts directory,
// and where the lines it says as it goes are written.
type Sends struct {
	Ledger  *ledger.Ledger
	Runtime gascity.Runtime
	// Arms is the arm over the store, which the send asks and arms through while
	// it holds the bead's dispatch lock.
	Arms *arm.Arms
	Rig  string
	DB   string
	// Scripts is the pack's scripts directory, GCTK_SCRIPTS_DIR, which each
	// gctk command the send prints names for its delegates, empty when unnamed.
	Scripts string
	Log     func(string)
}

// Request is one send: the bead, the pool or named agent it goes to, the
// formula a pool pours, empty for the pool's default, the merge strategy and
// vars an at-once sling passes on, and why it is sent.
type Request struct {
	Bead, To, Formula, Merge, Reason string
	Vars                             []string
}

// rootBeadKey is the run a step was poured under, which the caller's current
// claim names when the caller is a step of a run.
var rootBeadKey = ledger.ReadOnly("gc.root_bead_id", ledger.String,
	"A send's caller is part of the run its session's current claim names.")

// Sent is what a send did: whether it was made already, with nothing written,
// in a sentence what it did, in the words of the code that did it, and once it
// armed the bead, what the city's readers answer for it.
type Sent struct {
	Already bool
	How     string
	Report  string
}

// Refusal is a send refused for what it asks or for what the bead is, before
// anything is written.
type Refusal struct{ Msg string }

func (e *Refusal) Error() string { return e.Msg }

func refuse(format string, args ...any) error {
	return &Refusal{Msg: fmt.Sprintf(format, args...)}
}

// Refused reports whether err is a send refused with nothing written, rather
// than a read, a lock, a write or a sling that failed.
func Refused(err error) bool {
	var r *Refusal
	return errors.As(err, &r)
}

// named reports whether to is a named agent that takes a bead handed to it
// (arm.HandOffForm), rather than a pool that pours a formula on it.
func named(to string) bool {
	_, err := arm.HandOffForm(to)
	return err == nil
}

// witness reports whether to names the witness, which works from its mail.
func witness(to string) bool {
	name := to[strings.LastIndex(to, "/")+1:]
	return name == "witness" || strings.HasSuffix(name, ".witness")
}

// Validate refuses a call for what it asks, before anything is read.
func Validate(req Request) error {
	switch {
	case req.Bead == "":
		return refuse("send needs <bead-id>")
	case req.To == "":
		return refuse("send needs --to, the pool (<rig>/<pool>) or the named agent %s goes to, by the qualified name gc agent list prints. Nothing was written", req.Bead)
	case strings.TrimSpace(req.Reason) == "":
		return refuse("send needs --reason, why %s goes to %s. Nothing was written", req.Bead, req.To)
	case witness(req.To):
		return refuse("%s is the witness, which works from its mail and takes no bead. Send it what it must act on as mail: gc mail send %s --notify -s %s -m %s. Nothing was written",
			req.To, req.To, shQuote("<what it must do>"), shQuote(req.Bead+": <what to do about it>"))
	case named(req.To) && (req.Formula != "" || req.Merge != "" || len(req.Vars) > 0):
		return refuse("%s is a named agent, which takes the bead itself and pours no formula, so a send to it takes no --on, --merge or --var. Nothing was written", req.To)
	case !named(req.To) && !strings.Contains(req.To, "/"):
		return refuse("--to %q is neither a named agent that takes a bead, the mechanik, a refinery or the keeper, nor a rig-qualified pool: a pool's queue is matched by its exact <rig>/<pool> name, so a bare one reaches nobody. Nothing was written", req.To)
	}
	for _, v := range req.Vars {
		if k, _, ok := strings.Cut(v, "="); !ok || strings.TrimSpace(k) == "" {
			return refuse("--var %q is not <key>=<value>. Nothing was written", v)
		}
	}
	return nil
}

// Command is the send as a command line, for a message that names a run again.
func (req Request) Command() string {
	s := "gctk bead send " + req.Bead + " --to " + req.To
	if req.Formula != "" {
		s += " --on " + req.Formula
	}
	if req.Merge != "" {
		s += " --merge " + req.Merge
	}
	for _, v := range req.Vars {
		s += " --var " + shQuote(v)
	}
	return s + " --reason " + shQuote(req.Reason)
}

func (s *Sends) say(format string, args ...any) {
	if s.Log != nil {
		s.Log(fmt.Sprintf(format, args...))
	}
}

// Send sends the bead, under its acceptance lock and its dispatch lock.
func (s *Sends) Send(req Request) (Sent, error) {
	if err := Validate(req); err != nil {
		return Sent{}, err
	}
	again := s.printed(req.Command())
	release, holder, err := recommendation.LockBead(s.Runtime, req.Bead)
	switch {
	case err != nil:
		return Sent{}, fmt.Errorf("could not take %s's acceptance lock (%v), which a send holds so that a placement, an Accept or a first reaction's exit never sends %s beside it. Nothing was written", req.Bead, err, req.Bead)
	case release == nil:
		return Sent{}, refuse("an Accept, a placement, gctk bead recommend or a first reaction's exit on %s holds its acceptance lock (%s), so this send writes nothing. Send it again once that one has finished, which reads what it did: %s", req.Bead, holder, again)
	}
	defer release()
	var out Sent
	held := false
	err = s.Arms.Locked(req.Bead, func() error {
		held = true
		var err error
		out, err = s.send(req, again)
		return err
	})
	if err != nil && !held {
		return Sent{}, fmt.Errorf("%v: %s", err, again)
	}
	return out, err
}

// send reads the bead and does the act that fits what holds it, under both of
// its locks.
func (s *Sends) send(req Request, again string) (Sent, error) {
	var out Sent
	row, err := s.read(req.Bead)
	switch {
	case err != nil:
		return out, fmt.Errorf("could not read %s (%v). Nothing was written", req.Bead, err)
	case row == nil:
		return out, fmt.Errorf("%s does not resolve in rig %s. Nothing was written", req.Bead, s.Rig)
	}
	toPool := !named(req.To)
	formula := ""
	if row.Status() != "closed" {
		if err := s.placementHold(req, row); err != nil {
			return out, err
		}
		if toPool {
			// The formula the send pours, which the arm reads as it would for an
			// arm, so a live run of it reads as this send made already.
			if formula, err = s.Arms.FormulaFor(req.Bead, req.To, req.Formula); err != nil {
				return out, s.armSaid(req, err)
			}
		}
		already, err := s.sentAlready(req, row, formula, again)
		if err != nil || already != "" {
			return Sent{Already: already != "", How: already}, err
		}
		if st := row.Status(); st != "open" {
			return out, refuse("%s is %s, a status set on purpose, and a send sends only an open bead. Return it to open, then send it again: %s. Nothing was written", req.Bead, st, again)
		}
	}
	areq := arm.Request{ID: req.Bead, Target: req.To, Formula: formula, Reason: req.Reason, HandOff: !toPool}
	said, err := s.Arms.Admit(areq)
	switch {
	case err != nil:
		return out, s.armSaid(req, err)
	case said != "":
		// The same arm is on the bead already, and the pour it starts carries
		// no more than the arm does.
		disarm := s.printed("gctk bead disarm " + req.Bead + ` --reason "<why>"`)
		if err := unarmed(req, req.Bead+" is armed already for this send", "Disarm it ("+disarm+"), then send it again once nothing holds it, which slings it at once with them"); err != nil {
			return out, err
		}
		return Sent{Already: true, How: said}, nil
	}
	if !toPool {
		return s.handOver(req, areq)
	}
	snap, err := waits.Read(s.Ledger, req.Bead)
	var h waits.Holds
	if err == nil {
		h, err = snap.Holds(req.Bead)
	}
	if err != nil {
		return out, fmt.Errorf("could not read what holds %s (%v), so whether to send it now or arm it to start once nothing holds it cannot be told. Nothing was written. Run again once the store answers: %s", req.Bead, err, again)
	}
	if h.Status != waits.Clear {
		return s.arm(req, areq, h)
	}
	return s.sling(req, formula, again)
}

// placementHold refuses a bead a dispatch hold holds: hold:mayor, whose
// placement is the operator's, in any spelling, or Gas City's hold for a next
// actor outside this city.
func (s *Sends) placementHold(req Request, row *ledger.Record) error {
	if held := gascity.Spellings(row.Labels(), gascity.HoldMayor); len(held) > 0 {
		if named(req.To) {
			return refuse("%s is held for placement (%s): the operator decides where it goes, and Gas City hands a held bead to no agent. Once they rule that it goes to %s, the writer that carries their ruling out lifts the hold, and this send then hands it over: %s. Nothing was written",
				req.Bead, strings.Join(held, ", "), req.To, s.printed(req.Command()))
		}
		placement := "gctk bead place " + req.Bead + " (--under <parent> | --standalone) --route " + req.To
		if req.Formula != "" {
			placement += " --on " + req.Formula
		}
		return refuse("%s is held for placement (%s): the operator decides where it goes and under which parent, and Gas City serves a held bead to no pool. Place it on their ruling, which sends it and lifts the hold: %s. Nothing was written",
			req.Bead, strings.Join(held, ", "), s.printed(placement))
	}
	for _, l := range row.Labels() {
		if gascity.IsDispatchHold(l) {
			return refuse("%s carries %s, Gas City's hold for a next actor outside this city, which serves it to no pool, hook or route while it stands. Send it once that hold is lifted. Nothing was written", req.Bead, strings.TrimSpace(l))
		}
	}
	return nil
}

// callersRun is the run the caller is part of, which is none of the bead's
// earlier dispatch: the root its session's current claim was poured under, as
// for a formula's step that hands its run's own subject on. A caller with no
// claim, or whose claim is no step of a run in this store, is in no run here.
// The runtime names no claim where gc's answer does not read either
// (gascity.Runtime.CurrentClaim), which leaves the caller's own run counted
// among the bead's dispatch, so such a send refuses rather than sends the bead
// twice.
func (s *Sends) callersRun() (string, error) {
	id := s.Runtime.CurrentClaim()
	if id == "" {
		return "", nil
	}
	row, err := s.read(id)
	if err != nil || row == nil {
		return "", err
	}
	v, _, _ := rootBeadKey.Get(row)
	return strings.TrimSpace(v), nil
}

// sentAlready reads what shows the bead sent already, as a placement reads an
// earlier dispatch (place.Dispatched), leaving out the caller's own run
// (callersRun), with its status in progress beside it.
// The same send made already is its sentence, with nothing more to do. A run
// of the formula whose pour Gas City stamped as failed is not that send, and
// when it is the formula's only run, the send is refused with its cleanup. An
// arm alone is left to the arm, whose answer for the same arm is a success and
// for another a refusal. Any other sign of a send is a refusal that names it
// and the release that sends the bead on.
func (s *Sends) sentAlready(req Request, row *ledger.Record, formula, again string) (string, error) {
	own, err := s.callersRun()
	if err != nil {
		return "", fmt.Errorf("could not read the claim this send's session holds (%v), so whether the run it is part of is one that works %s cannot be told. Nothing was written. Run again once the store answers: %s", err, req.Bead, again)
	}
	d, err := place.Dispatched(s.Ledger, row, own)
	if err != nil {
		return "", fmt.Errorf("could not read the runs that work %s (%v), so whether an earlier send already started one cannot be told. Nothing was written. Run again once the store answers: %s", req.Bead, err, again)
	}
	if !named(req.To) {
		var roots []string
		for _, r := range d.Runs {
			if r.Formula == formula {
				roots = append(roots, r.Root)
			}
		}
		failed, err := s.failedPours(roots)
		if err != nil {
			return "", fmt.Errorf("could not read the runs of %s that work %s (%v), so whether one of them is this send made already cannot be told. Nothing was written. Run again once the store answers: %s", formula, req.Bead, err, again)
		}
		for _, root := range roots {
			if !slices.Contains(failed, root) {
				return fmt.Sprintf("a live run of %s, %s, works %s already", formula, root, req.Bead), nil
			}
		}
		if len(failed) > 0 {
			why, cleanup := failedPour(req.Bead, formula, failed)
			return "", refuse("%s is not sent: %s. Close it (%s), then send it again: %s. Nothing was written", req.Bead, why, cleanup, again)
		}
	} else {
		switch req.To {
		case d.Route:
			return fmt.Sprintf("%s is routed to %s already", req.Bead, req.To), nil
		case d.Assignee:
			return fmt.Sprintf("%s is assigned to %s already", req.Bead, req.To), nil
		}
	}
	if d.MergeResult != "" {
		return "", refuse("%s owns a pull request (merge_result=%s), so its work is sent already and lands through that pull request. Send more work on its branch as an ask on the pull request (the prs skill). Nothing was written", req.Bead, d.MergeResult)
	}
	shown := d.Shown()
	if row.Status() == "in_progress" {
		shown = append(shown, "in progress")
	}
	if d.Arm != nil && len(shown) == 1 {
		return "", nil
	}
	if len(shown) == 0 {
		return "", nil
	}
	release := s.printed("gctk bead takeaway " + req.Bead + ` "<where it goes now, and why>" --release --no-wait`)
	return "", refuse("%s is sent already (%s), and a second send would start a second worker on it. To send it to %s instead, release it, then send it: %s && %s. Nothing was written",
		req.Bead, strings.Join(shown, ", "), req.To, release, again)
}

// unarmed refuses, with nothing written, a pool's send that names --merge or
// --var where the bead goes by an arm, which carries neither to the pour it
// starts: the arm this send would make or the same arm on the bead already, as
// why says. next is how the caller sends the bead with them.
func unarmed(req Request, why, next string) error {
	if req.Merge == "" && len(req.Vars) == 0 {
		return nil
	}
	return refuse("%s, and an arm carries no --merge or --var to the pour it starts. %s. Nothing was written", why, next)
}

// arm arms a pool's send on a bead a wait holds, through the arm, and reports
// what the city's readers answer for it then.
func (s *Sends) arm(req Request, areq arm.Request, h waits.Holds) (Sent, error) {
	if err := unarmed(req, fmt.Sprintf("%s waits (gctk bead holds reads it %s), so this send would arm it", req.Bead, h.Status), "Send it again once nothing holds it, which slings it at once with them"); err != nil {
		return Sent{}, err
	}
	said, err := s.Arms.ArmLocked(areq)
	if err != nil {
		return Sent{}, s.armSaid(req, err)
	}
	return Sent{How: req.Bead + " waits, so the arm sets it to start by itself: " + firstSentence(said), Report: wait.Report(s.Ledger, s.Arms.DryStart, req.Bead)}, nil
}

// handOver hands the bead to the named agent through the arm's hand-off, at
// once when nothing holds it and armed otherwise, and once it is armed reports
// what the city's readers answer for it.
func (s *Sends) handOver(req Request, areq arm.Request) (Sent, error) {
	said, err := s.Arms.HandOverLocked(areq)
	if err != nil {
		return Sent{}, s.armSaid(req, err)
	}
	row, err := s.read(req.Bead)
	if err != nil || row == nil || !record.Present(row) {
		return Sent{How: strings.TrimSuffix(said, ".")}, nil
	}
	return Sent{How: req.Bead + " waits, so the arm sets it to be handed over: " + firstSentence(said), Report: wait.Report(s.Ledger, s.Arms.DryStart, req.Bead)}, nil
}

// sling sends a bead nothing holds to its pool at once: it settles the
// priority the pour copies once, then slings, as a placement's dispatch does.
func (s *Sends) sling(req Request, formula, again string) (Sent, error) {
	res := s.Runtime.Script("queue-priority.sh", append([]string{"settle", req.Bead}, s.Ledger.ScopeArgs()...)...)
	s.output(res.Output)
	if res.Code != 0 {
		return Sent{}, fmt.Errorf("%s did not settle at its priority (queue-priority.sh settle: %s). A pour copies the priority once, so nothing was sent. Run again once it can settle: %s", req.Bead, res.Failure(), again)
	}
	sl := s.Runtime.Sling(gascity.Sling{Rig: s.Rig, Target: req.To, Bead: req.Bead, Formula: formula, Merge: req.Merge, Vars: req.Vars})
	s.output(sl.Output)
	switch sl.Code {
	case 0:
		return Sent{How: req.Bead + " is slung to " + req.To + " on " + formula}, nil
	case 3:
		failed, err := s.failedPours(sl.Live)
		switch {
		case err != nil:
			return Sent{}, fmt.Errorf("gc sling named %s as live on %s, and they did not read (%v), so whether one of them works it cannot be told. Nothing is sent and nothing is armed. Run again once the store answers: %s", strings.Join(sl.Live, ", "), req.Bead, err, again)
		case len(failed) == 0 || len(failed) < len(sl.Live):
			return Sent{How: "a live run of " + formula + " already works " + req.Bead + ", and gc sling refused to start another"}, nil
		}
		why, cleanup := failedPour(req.Bead, formula, failed)
		return Sent{}, fmt.Errorf("gc sling did not send %s: %s. Nothing is sent and nothing is armed. Close it (%s), then send it again: %s", req.Bead, why, cleanup, again)
	}
	return Sent{}, fmt.Errorf("gc sling did not send %s (%s), so nothing is sent and nothing is armed. Run again once the cause is fixed: %s", req.Bead, sl.Failure(), again)
}

// failedPours is the roots among ids that Gas City stamped as a pour that
// failed part way (arm.FailedPour), in id order. A root the store does not hold
// is not one of them, since nothing shows its pour failed.
func (s *Sends) failedPours(ids []string) ([]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := s.Ledger.Find(ledger.ByID(ids...).WithClosed())
	if err != nil {
		return nil, err
	}
	var out []string
	for _, r := range rows {
		if arm.FailedPour(r) {
			out = append(out, r.ID)
		}
	}
	slices.Sort(out)
	return out, nil
}

// failedPour is why roots, runs of formula on bead whose pour Gas City stamped
// as failed, keep a send from sending it, and the cleanup that closes them.
// gc sling counts such a run as live until it closes, and its refusal names
// this cleanup for it (sourceWorkflowConflictCleanup in cmd/gc/cmd_sling.go at
// gastownhall/gascity fcd6c055e8f4).
func failedPour(bead, formula string, roots []string) (why, cleanup string) {
	var cmds []string
	for _, root := range roots {
		cmds = append(cmds, "gc workflow delete "+root+" --force")
	}
	why = fmt.Sprintf("%s, the run of %s on %s, is a pour Gas City stamped as failed. It works none of %s, and gc sling pours %s on %s again only once it closes", strings.Join(roots, ", "), formula, bead, bead, formula, bead)
	return why, strings.Join(cmds, " && ")
}

// armSaid is the arm's answer passed on: a refusal stays one, with nothing
// written, and any other error says the arm did not answer.
func (s *Sends) armSaid(req Request, err error) error {
	if arm.Refused(err) {
		return refuse("%s. Nothing was written", strings.TrimPrefix(err.Error(), "refused: "))
	}
	return fmt.Errorf("the arm did not answer for %s (%v). Nothing was written", req.Bead, err)
}

// output says each line a command printed.
func (s *Sends) output(text string) {
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			s.say("%s", line)
		}
	}
}

// read is the bead's record in the store, closed or not, nil when the store
// does not hold it.
func (s *Sends) read(id string) (*ledger.Record, error) {
	rows, err := s.Ledger.Find(ledger.ByID(id).WithClosed())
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

// printed is cmd, a gctk command a message gives its caller to run, as the
// caller runs it: in a fresh shell, with the scripts directory the send was
// handed, from which the command's delegates run, and with the store the send
// names. A send handed no directory names it as the skills that teach the send
// do.
func (s *Sends) printed(cmd string) string {
	dir := `"$(gc <binding> scripts-dir)"`
	if s.Scripts != "" {
		dir = shQuote(s.Scripts)
	}
	db := ""
	if s.DB != "" {
		db = " --db " + s.DB
	}
	return "GCTK_SCRIPTS_DIR=" + dir + " " + cmd + db
}

// firstSentence is text up to the end of its first sentence, which for the
// arm's answer is the arm it wrote or found, leaving what it says holds the
// bead to the readers the line reports.
func firstSentence(text string) string {
	s, _, _ := strings.Cut(text, ". ")
	return strings.TrimSuffix(s, ".")
}

// shQuote is text in single quotes, each quote in it escaped, so a command a
// message names pastes whole.
func shQuote(text string) string {
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}

// Line is what a send says it did, in one line: what it did, or what had made
// it already, and once it armed the bead, what the city's readers answer for it.
func (out Sent) Line() string {
	line := "send: " + out.How
	if out.Already {
		line += ", so nothing was written"
	}
	if out.Report != "" {
		line += ". Now " + out.Report
	}
	return line
}
