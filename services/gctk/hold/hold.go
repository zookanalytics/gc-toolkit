// Package hold is a hold for placement: Gas City's hold:mayor label added to a
// bead that exists, beside any other hold it carries, with why it waits, so the
// operator's placement decides where it goes (docs/steering.md, "The writers
// that hold new work"). `gctk bead hold-for-placement` makes it, and `gctk bead
// place` is its counterpart, which sends the bead on and lifts the hold.
//
// The label stops a pool from serving a bead, and nothing else that would send
// it. An arm (gc.dispatch_when_ready) written before the label stays on, and so
// do a route and an assignee, so a bead held by the label alone can still be
// sent by those once the hold is lifted, and doctor/check-po-queue-only
// reports an arm or an assignee on a queued bead. The verb makes the whole hold
// in one write, guarded on the status and the assignee it read, under the
// bead's dispatch lock, which gctk bead arm and disarm and each start hold, so
// no start sends the bead between the read and the write:
//
//   - the arm's removal, whichever arm the bead carries but one whose formula
//     declares it a validating closer, which it refuses (below);
//   - the route's clear, with the session pins its last executor left, and the
//     assignee's clear, so no pool or agent is offered the bead again;
//   - the caller's own claim reopened, as the refinery hands an item that is
//     not its work to placement;
//   - hold:mayor added beside the bead's other labels, and the note that says
//     why the bead waits and what the write removed.
//
// It refuses, with nothing written, what it cannot hold without undoing work
// or a wait: a closed bead; a bead armed for its validating closer, which waits
// on another bead and is checked once that lands, so it is not new work to
// place; PR-finishing work (anchor_bead) and a bead with a landing state
// (merge_result), which are not new work either; a bead a live run works, other
// than a first reaction's, which triages it and works none of it, since a hold
// stops no run; and a bead another agent has claimed, which is theirs until
// they give it back. A bead that carries hold:mayor and nothing the write would
// remove is held already, and nothing is written. A run and an arm say what
// they are by the marks a formula gives its steps (waits.Marks): a run by the
// marks its steps carry, and an arm by the marks the formula it names declares
// as the city resolves it, which its run would carry. An arm that names no
// formula pours its target's default, which the hold reads as work.
//
// It asks the arm's record for the bead's arm, waits for the runs that work
// it and the marks they carry, Gas City for the marks an arm's formula
// declares, and the pr record for its landing state. A first reaction's held
// exit writes its hold through Write, and the verb's own write does too.
package hold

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

// The keys a hold reads and does not write. No domain owns them: the route is
// the runtime's, which the ledger's Release clears, and shell writes the anchor.
var (
	routedToKey = ledger.ReadOnly("gc.routed_to", ledger.String,
		"A hold for placement clears the route of the bead it holds, so its placement alone decides where it goes.")
	anchorKey = ledger.ReadOnly("anchor_bead", ledger.String,
		"A hold for placement refuses PR-finishing work, which follows its anchor and is not new work to place.")
)

// Write adds the hold to w: Gas City's hold:mayor label, beside every label the
// bead carries, and the note that says why, in the one write. bd removes no
// label a write does not name, so a hold another writer put on the bead stays,
// where bd's set-state would swap it for this one (findStateLabel in
// cmd/bd/state.go, gastownhall/beads).
func Write(w *ledger.Write, note string) {
	w.AddLabel(gascity.HoldMayor)
	w.Note(note)
}

// Holds is the hold's verb over one store: its ledger; Locked, which runs the
// hold's read and write under the bead's dispatch lock, as gctk bead disarm
// takes it; Declared, which reads the marks a formula declares on its steps as
// the city resolves it for the bead's rig (gascity's FormulaSteps, read by
// waits.DeclaredMarks); the names the caller goes by, which tell its own claim;
// who the note names as the holder; the store a remedy names, a store's .beads
// directory; and the clock a note's time is read from.
type Holds struct {
	Ledger   *ledger.Ledger
	Locked   func(id string, act func() error) error
	Declared func(formula string) (waits.Marks, error)
	Self     []string
	Actor    string
	DB       string
	Now      func() time.Time
}

// Request is one hold: the bead, and why it waits for placement.
type Request struct {
	Bead, Reason string
}

// Held is what a hold did: whether the bead was held already, with nothing
// written, and each thing the write removed so that its placement decides
// where it goes.
type Held struct {
	Already bool
	Removed []string
}

// Refusal is a hold refused for what it asks or for what the bead is, before
// anything is written.
type Refusal struct{ Msg string }

func (e *Refusal) Error() string { return e.Msg }

func refuse(format string, args ...any) error {
	return &Refusal{Msg: fmt.Sprintf(format, args...)}
}

// Refused reports whether err is a hold refused with nothing written, rather
// than a lock, a read or a write that did not land.
func Refused(err error) bool {
	var r *Refusal
	return errors.As(err, &r)
}

// Hold holds the bead for placement, in one write under its dispatch lock.
func (h *Holds) Hold(req Request) (Held, error) {
	req.Bead, req.Reason = strings.TrimSpace(req.Bead), strings.TrimSpace(req.Reason)
	if req.Bead == "" || req.Reason == "" {
		return Held{}, refuse("hold-for-placement names the bead and the --reason it waits for placement. Nothing was written")
	}
	var out Held
	err := h.Locked(req.Bead, func() error {
		var err error
		out, err = h.hold(req)
		return err
	})
	return out, err
}

// hold reads the bead, refuses what a hold does not hold, and writes the hold
// with every removal in one write. It runs under the bead's dispatch lock.
func (h *Holds) hold(req Request) (Held, error) {
	var out Held
	again := h.command(req)
	row, err := h.read(req.Bead)
	switch {
	case err != nil:
		return out, fmt.Errorf("could not read %s (%v). Nothing was written", req.Bead, err)
	case row == nil:
		return out, fmt.Errorf("%s does not resolve in this store. Nothing was written", req.Bead)
	}
	status := row.Status()
	if status == "closed" {
		return out, refuse("%s is closed, so it has no work to place. Nothing was written", req.Bead)
	}
	if a := value(anchorKey, row); a != "" {
		return out, refuse("%s is PR-finishing work of %s (anchor_bead), which follows its anchor and is not new work to place. Nothing was written", req.Bead, a)
	}
	if m, _, _ := prrecord.Result.Get(row); strings.TrimSpace(m) != "" {
		return out, refuse("%s carries a landing state (merge_result=%s): its work is on its way to a merge, so it is not new work to place. Nothing was written", req.Bead, strings.TrimSpace(m))
	}
	spellings := gascity.Spellings(row.Labels(), gascity.HoldMayor)
	armed := record.Of(row)
	if armed != nil && armed.Formula() != "" {
		declared, err := h.Declared(armed.Formula())
		if err != nil {
			return out, fmt.Errorf("could not read the formula %s's arm names, %s (%v), so whether the arm is its validating closer's cannot be told. Run again once Gas City answers. Nothing was written", req.Bead, armed.Formula(), err)
		}
		if declared.Closer {
			lift := "Leave it to its closer"
			if len(spellings) > 0 {
				lift = "Its hold keeps the closer from running, so lift it and keep the arm: " + liftCommand(req.Bead, spellings, h.dbFlag())
			}
			return out, refuse("%s is armed for its validating closer (%s) on %s: it waits on another bead to land and is checked then, so it is not new work to place, and a hold keeps the closer from running. %s. To hold it as new work instead, remove the closer's arm, then run again: gctk bead disarm %s%s --reason %s && %s. Nothing was written",
				req.Bead, armed.Formula(), armed.Target, lift, req.Bead, h.dbFlag(), shQuote("held for placement as new work"), again)
		}
	}
	runs, err := waits.RunsOf(h.Ledger, req.Bead)
	if err != nil {
		return out, fmt.Errorf("could not read the runs that work %s (%v), so whether a run is working it cannot be told. Run again once the store answers. Nothing was written", req.Bead, err)
	}
	var live []string
	for _, r := range runs {
		if !r.Live {
			continue
		}
		marks, err := waits.ReadMarks(h.Ledger, r.Root)
		if err != nil {
			return out, fmt.Errorf("could not read the steps of %s's run %s (%v), so whether it works %s cannot be told. Run again once the store answers. Nothing was written", req.Bead, r.Root, err, req.Bead)
		}
		if !marks.FirstReaction {
			live = append(live, r.Root)
		}
	}
	if len(live) > 0 {
		return out, refuse("%s is worked by the live run %s, which a hold does not stop. To take it back for placement, end its work first, then run again: %s && %s. Nothing was written",
			req.Bead, strings.Join(live, " "), takeback(req.Bead, h.dbFlag()), again)
	}
	assignee := row.Assignee()
	claimed := status == "in_progress" || status == "hooked"
	own := assignee != "" && slices.Contains(h.Self, assignee)
	if claimed && !own {
		holder := "nobody"
		if assignee != "" {
			holder = assignee
		}
		return out, refuse("%s is claimed (status %s, assigned to %s), and a claim stays its holder's until they give it back. To take it back for placement, release it, which asks a live holder to give it back, then run again: %s && %s. Nothing was written",
			req.Bead, status, holder, takeback(req.Bead, h.dbFlag()), again)
	}

	w := h.Ledger.Write(req.Bead)
	w.Guard(status, assignee)
	if record.Present(row) {
		record.Clear(w)
		switch {
		case armed == nil:
			out.Removed = append(out.Removed, "the keys an arm left")
		case armed.Malformed() != "":
			out.Removed = append(out.Removed, "its arm for "+armed.Target+", which does not decode ("+armed.Malformed()+")")
		default:
			out.Removed = append(out.Removed, "its arm "+armed.Course())
		}
	}
	route := value(routedToKey, row)
	if route != "" || assignee != "" {
		w.Release()
	}
	if route != "" {
		out.Removed = append(out.Removed, "its route to "+route)
	}
	switch {
	case claimed:
		w.Status("open")
		w.Assignee("")
		out.Removed = append(out.Removed, "its claim by "+assignee+", released to open")
	case assignee != "":
		w.Assignee("")
		out.Removed = append(out.Removed, "its assignment to "+assignee)
	}
	if len(spellings) > 0 && len(out.Removed) == 0 {
		out.Already = true
		return out, nil
	}
	Write(w, h.note(req, out.Removed))
	if err := h.Ledger.Commit(w); err != nil {
		if errors.Is(err, ledger.ErrGuard) {
			return Held{}, fmt.Errorf("%s changed while it was read for the hold: it is no longer at status %s%s. Nothing was written. Run again, which reads where it stands now: %s", req.Bead, status, assignedTo(assignee), again)
		}
		return Held{}, fmt.Errorf("the hold on %s did not land (%v). Nothing was written. Run again once the store answers: %s", req.Bead, err, again)
	}
	return out, nil
}

// note is the hold's note: when and by whom, why the bead waits, and what the
// write removed.
func (h *Holds) note(req Request, removed []string) string {
	s := "## Held for placement (" + h.now().UTC().Format(time.RFC3339)
	if h.Actor != "" {
		s += ", by " + h.Actor
	}
	s += ")\n" + strings.TrimSuffix(req.Reason, ".") + "."
	if len(removed) > 0 {
		s += " Removed so that its placement decides where it goes: " + strings.Join(removed, "; ") + "."
	}
	return s + " gctk bead place sends it on and lifts the hold."
}

// Line is what a hold says it did, in one line.
func (out Held) Line(req Request) string {
	if out.Already {
		return "hold-for-placement: " + req.Bead + " already carries hold:mayor, and nothing else on it would send it. Nothing was written."
	}
	s := "hold-for-placement: " + req.Bead + " is held for placement"
	if len(out.Removed) > 0 {
		s += "; removed " + strings.Join(out.Removed, "; ")
	}
	return s
}

// command is the hold as a command line, for a message that names a run again.
func (h *Holds) command(req Request) string {
	return "gctk bead hold-for-placement " + req.Bead + h.dbFlag() + " --reason " + shQuote(req.Reason)
}

// read is the bead's record in the store, closed or not, nil when the store
// does not hold it.
func (h *Holds) read(id string) (*ledger.Record, error) {
	rows, err := h.Ledger.Find(ledger.ByID(id).WithClosed())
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

func (h *Holds) now() time.Time {
	if h.Now == nil {
		return time.Now()
	}
	return h.Now()
}

// dbFlag is the --db a remedy names, empty when the store is unnamed.
func (h *Holds) dbFlag() string {
	if h.DB == "" {
		return ""
	}
	return " --db " + h.DB
}

// value is a String key's value on r, trimmed. A String key's stored text
// always decodes.
func value(k ledger.Key[string], r *ledger.Record) string {
	v, _, _ := k.Get(r)
	return strings.TrimSpace(v)
}

func assignedTo(assignee string) string {
	if assignee == "" {
		return " and unassigned"
	}
	return " and assigned to " + assignee
}

// takeback is the release that takes a bead back from its work and its
// holder, for a refusal that names it.
func takeback(bead, dbFlag string) string {
	return "gctk bead takeaway " + bead + " '<what its handling concluded>' --release --no-wait" + dbFlag
}

// liftCommand is the write that lifts the spellings by hand, one
// --remove-label each.
func liftCommand(bead string, spellings []string, dbFlag string) string {
	s := "gc bd update " + bead
	for _, l := range spellings {
		s += " --remove-label " + shQuote(l)
	}
	return s + dbFlag
}

// shQuote is text in single quotes, each quote in it escaped, so a command a
// message names pastes whole.
func shQuote(text string) string {
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}
