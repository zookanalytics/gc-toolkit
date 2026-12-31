// Package record is the one writer of a wait on a bead in another store. bd
// keeps an edge between beads of two id prefixes as one into another store,
// which holds nothing, so a bead that waits on a bead another rig's store holds
// waits on a human gate in its own store instead, which a person clears once
// that bead closes. A wait within one store is a blocks edge, which the
// ledger's AddBlocker writes, and each verb writes it there with the refusals
// its own act needs.
//
// Every verb that makes a bead wait finds the far bead and holds the wait
// through this package: `gctk bead wait`, `gctk bead park --waiting-on`,
// `gctk bead takeaway --waiting-on` and `gctk reaction dispose --waiting-on`.
// The gate is filed through human-gate.sh under the key waits-for-<bead>, one
// open gate per bead and far bead however often a verb runs, so two verbs that
// make one bead wait on one far bead share its gate. The gate's title says
// what the bead does once the gate clears.
//
// It asks the runtime for the city's rigs, by whose prefixes an id names the
// store that holds it, and for human-gate.sh, and standing's person rule for
// which beads are human gates. No domain asks it but the verbs above.
package record

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing/person"
)

// City is Gas City as the writer reaches it: the city's rigs, and the pack's
// human-gate.sh.
type City interface {
	Rigs() ([]gascity.Rig, error)
	Script(name string, args ...string) gascity.Result
}

// Writer holds waits from the beads of one store: its ledger, Gas City, and
// a reader of a bead in another rig's store, its row, nil when that store does
// not hold it.
type Writer struct {
	Ledger *ledger.Ledger
	City   City
	Read   func(rig, id string) (*ledger.Record, error)
}

// Far is a bead a wait names that another rig's store holds: its id, that
// rig, and its row there.
type Far struct {
	ID, Rig string
	Row     *ledger.Record
}

// Landed reports whether the far bead has closed.
func (f Far) Landed() bool { return f.Row.Status() == "closed" }

// Gate is the human gate that holds a bead in place of its wait on a far bead:
// its id and its title.
type Gate struct{ ID, Title string }

// Refusal is a wait the writer refuses for where the far bead is, before
// anything is written.
type Refusal struct{ Msg string }

func (e *Refusal) Error() string { return e.Msg }

// Refused reports whether err is a wait the writer refused with nothing
// written, rather than a read or a write that failed.
func Refused(err error) bool {
	var r *Refusal
	return errors.As(err, &r)
}

// Elsewhere reports whether on's id prefix puts it in another store than
// bead's. bd tells by the text before an id's first dash whether an edge
// between two beads stays in one store.
func Elsewhere(bead, on string) bool { return prefixOf(on) != prefixOf(bead) }

// Find reads on, a bead whose id prefix is not bead's, in the store of the rig
// that prefix names, the longest rig prefix the id begins with. It refuses a
// prefix that names no rig of the city, and a bead that rig's store does not
// hold, since there is nothing to wait for.
func (w *Writer) Find(bead, on string) (Far, error) {
	far := Far{ID: on}
	rigs, err := w.City.Rigs()
	if err != nil {
		return far, fmt.Errorf("%s is not in %s's store, and the city's rigs did not read (%v), so the store that holds it cannot be named", on, bead, err)
	}
	best := ""
	for _, r := range rigs {
		if r.Prefix != "" && strings.HasPrefix(on, r.Prefix+"-") && len(r.Prefix) > len(best) {
			best, far.Rig = r.Prefix, r.Name
		}
	}
	if far.Rig == "" {
		return far, &Refusal{Msg: on + "'s prefix names no rig the city has, so no store holds it to wait on"}
	}
	row, err := w.Read(far.Rig, on)
	switch {
	case err != nil:
		return far, fmt.Errorf("could not read %s in rig %s (%v)", on, far.Rig, err)
	case row == nil:
		return far, &Refusal{Msg: "rig " + far.Rig + "'s store holds no bead " + on + ", so there is nothing to wait for"}
	}
	far.Row = row
	return far, nil
}

// gateID is the form of the id human-gate.sh prints last.
var gateID = regexp.MustCompile(`^[A-Za-z0-9]+(-[A-Za-z0-9.]+)+$`)

// Hold makes bead wait on far through the human gate in bead's own store, and
// returns it. what says what bead does once the gate clears, such as "can
// start". A far bead that has closed takes no new gate: Hold returns the open
// gate an earlier run filed for it, which still holds the bead until a person
// clears it, or the zero Gate when none stands, having written nothing.
func (w *Writer) Hold(bead string, far Far, what string) (Gate, error) {
	if far.Landed() {
		return w.Filed(bead, far.ID)
	}
	title := "Clear once " + far.ID + " closes in " + far.Rig + ", so " + bead + " " + what
	body := bead + " waits for " + far.ID + " " + fmt.Sprintf("%q", far.Row.Title()) + ", which rig " + far.Rig + "'s store holds. " +
		"bd keeps an edge between two stores as one that holds nothing, so this gate holds " + bead + " instead. " +
		"Clear it once " + far.ID + " closes: gc bd --rig " + far.Rig + " show " + far.ID + "."
	res := w.City.Script("human-gate.sh", "--subject", bead, "--key", Key(far.ID), "--message", title+"\n"+body)
	if f := res.Failure(); f != "" {
		return Gate{}, fmt.Errorf("the human gate that holds %s in place of %s did not land (human-gate.sh: %s)", bead, far.ID, f)
	}
	id := res.Tail()
	if !gateID.MatchString(id) {
		return Gate{}, fmt.Errorf("human-gate.sh exited 0 on %s and named no gate (it printed %q), so whether the gate that holds it in place of %s is filed is unknown", bead, id, far.ID)
	}
	return Gate{ID: id, Title: title}, nil
}

// Key is the situation key of the human gate that holds a bead in place of
// its wait on on.
func Key(on string) string { return "waits-for-" + on }

// Filed is the open human gate an earlier run filed on bead for its wait on
// on, a bead in another store, which holds the bead until a person clears it,
// or the zero Gate when none stands.
func (w *Writer) Filed(bead, on string) (Gate, error) {
	rows, err := w.Ledger.Find(ledger.ByID(bead).WithClosed())
	if err != nil {
		return Gate{}, fmt.Errorf("could not read %s (%v), so whether a human gate filed for %s still holds it cannot be told", bead, err, on)
	}
	var waits []string
	for _, r := range rows {
		if r.ID != bead {
			continue
		}
		edges, err := r.Edges()
		if err != nil {
			return Gate{}, fmt.Errorf("%s's edges did not decode (%v)", bead, err)
		}
		for _, e := range edges {
			if e.Type == ledger.EdgeBlocks {
				waits = append(waits, e.ID)
			}
		}
	}
	if len(waits) == 0 {
		return Gate{}, nil
	}
	gates, err := w.Ledger.Find(ledger.ByID(waits...).WithClosed())
	if err != nil {
		return Gate{}, fmt.Errorf("could not read what %s waits on (%v), so whether a human gate filed for %s still holds it cannot be told", bead, err, on)
	}
	for _, g := range gates {
		if person.IsHumanGate(g.IssueType(), g.AwaitType()) && g.Status() != "closed" && g.AwaitID() == Key(on) {
			return Gate{ID: g.ID, Title: g.Title()}, nil
		}
	}
	return Gate{}, nil
}

// prefixOf is a bead id's prefix, the text before its first dash.
func prefixOf(id string) string {
	p, _, _ := strings.Cut(id, "-")
	return p
}
