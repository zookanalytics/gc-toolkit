// Package record is the one writer of a wait on a bead in another rig's store.
// bd keeps an edge between beads of two id prefixes as one into another store,
// which holds nothing, so such a wait is bd's cross-repository dependency
// instead ([ledger.External]): the waiting bead's store names the other rig's
// store in its config, the bead waited on carries the provides label bd ship
// gives it, and bd holds the waiting bead until that bead closes. A wait within
// one store is a blocks edge, which the ledger's AddBlocker writes, and each
// verb writes it there with the refusals its own act needs.
//
// Every verb that makes a bead wait finds the far bead and holds the wait
// through this package: `gctk bead wait`, `gctk bead park --waiting-on`,
// `gctk bead takeaway --waiting-on` and `gctk reaction dispose --waiting-on`.
// Each write is left out where it is in place already, so a verb run again
// after a stop finishes the wait, and two verbs that make one bead wait on one
// far bead share its dependency.
//
// It asks the runtime for the city's rigs, by whose prefixes an id names the
// store that holds it. No domain asks it but the verbs above.
package record

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// City is Gas City as the writer reaches it: the city's rigs.
type City interface {
	Rigs() ([]gascity.Rig, error)
}

// Writer holds waits from the beads of one store: its ledger, Gas City, the
// opener of another rig's store from that rig's row in the city's rig list,
// and where the lines it says as it writes go. The store a relative project
// entry is read against is the one the ledger reads (ledger.Ledger.DB).
type Writer struct {
	Ledger *ledger.Ledger
	City   City
	Open   func(rig gascity.Rig) *ledger.Ledger
	Log    func(string)
}

// Far is a bead a wait names that another rig's store holds: its id, that
// rig, and its row there, with what the dependency on it is written from.
type Far struct {
	ID, Rig string
	Row     *ledger.Record
	// path is the rig's path, which the dependency's project entry names,
	// entry the entry the waiting bead's store holds for the rig already,
	// empty when it holds none, x the dependency, and ext the ledger over the
	// rig's store.
	path, entry string
	x           ledger.External
	ext         *ledger.Ledger
}

// Landed reports whether the far bead has closed.
func (f Far) Landed() bool { return f.Row.Status() == "closed" }

// Ref is the dependency's reference, external:<rig>:<bead>, which the waiting
// bead carries as its blocker.
func (f Far) Ref() string { return f.x.Ref() }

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

func refuse(format string, args ...any) error {
	return &Refusal{Msg: fmt.Sprintf(format, args...)}
}

func (w *Writer) say(format string, args ...any) {
	if w.Log != nil {
		w.Log(fmt.Sprintf(format, args...))
	}
}

// Find reads on, a bead whose id prefix is not bead's, in the store of the rig
// gascity.StoreRig names for it, and refuses a wait the dependency cannot
// hold: a prefix that names no rig of the city, a rig name the dependency's
// project cannot carry, a bead that rig's store does not hold or that is
// pinned, and an entry in bead's store that names another path for the rig.
func (w *Writer) Find(bead, on string) (Far, error) {
	far := Far{ID: on}
	rigs, err := w.City.Rigs()
	if err != nil {
		return far, fmt.Errorf("%s is not in %s's store, and the city's rigs did not read (%v), so the store that holds it cannot be named", on, bead, err)
	}
	rig, ok := gascity.StoreRig(rigs, on)
	far.Rig = rig.Name
	switch {
	case !ok:
		return far, refuse("%s's prefix names no rig the city has, so no store holds it to wait on", on)
	case rig.Path == "":
		return far, fmt.Errorf("the city names no path for rig %s, so its store cannot be opened to read %s", rig.Name, on)
	case !projectName.MatchString(rig.Name):
		return far, refuse("rig %s's name holds a character the project of bd's cross-repository dependency cannot carry, which takes lowercase letters, digits, - and _ alone, so %s cannot wait on %s by one", rig.Name, bead, on)
	}
	far.ext = w.Open(rig)
	rows, err := far.ext.Find(ledger.ByID(on).WithClosed())
	if err != nil {
		return far, fmt.Errorf("could not read %s in rig %s (%v)", on, rig.Name, err)
	}
	if i := slices.IndexFunc(rows, func(r *ledger.Record) bool { return r.ID == on }); i >= 0 {
		far.Row = rows[i]
	}
	switch {
	case far.Row == nil:
		return far, refuse("rig %s's store holds no bead %s, so there is nothing to wait for", rig.Name, on)
	case far.Row.Status() == "pinned":
		return far, refuse("%s is pinned, a bead that stays open indefinitely, and bd reads a cross-repository dependency as met only once the bead that provides it closes, so a wait on it would never land", on)
	}
	far.path, far.x = rig.Path, ledger.External{Project: rig.Name, Capability: on}
	key := projectKey(rig.Name)
	if far.entry, err = w.Ledger.Config(key); err != nil {
		return far, fmt.Errorf("could not read %s from %s's store (%v)", key, bead, err)
	}
	if far.entry == "" {
		return far, nil
	}
	store := w.Ledger.DB()
	same, err := samePath(far.entry, rig.Path, store)
	switch {
	case err != nil:
		return far, fmt.Errorf("%s's store names rig %s's store at %s (%s), relative to the store %s, and the working directory did not read (%v), so whether that is the rig's path is unknown", bead, rig.Name, far.entry, key, store, err)
	case !same:
		return far, refuse("%s's store names rig %s's store at %s (%s), and the city keeps rig %s at %s, so bd would judge a wait on %s from a store that is not that rig's. Set the entry to the rig's path, then run again: gc bd config set %s %s%s",
			bead, rig.Name, far.entry, key, rig.Name, rig.Path, on, key, rig.Path, w.Ledger.ScopeSuffix())
	}
	return far, nil
}

// Hold makes bead wait on far by bd's cross-repository dependency, and reports
// whether it wrote anything. A far bead that has closed takes no wait. Each of
// its writes is left out where it is in place already, in this order: bead's
// store names the rig's store at the rig's path, the far bead carries the
// export label bd ship finds it by, then the provides label bd ship gives it,
// and bead carries the dependency. A write that does not land stops it there,
// and its error says what landed.
func (w *Writer) Hold(bead string, far Far) (bool, error) {
	if far.Landed() {
		w.say("%s in rig %s is closed already, so %s takes no wait on it", far.ID, far.Rig, bead)
		return false, nil
	}
	wrote := false
	key := projectKey(far.Rig)
	if far.entry == "" {
		if err := w.Ledger.SetConfig(key, far.path); err != nil {
			return wrote, fmt.Errorf("%s's store did not take %s (%v), the entry by which bd finds rig %s's store, so nothing more was written", bead, key, err, far.Rig)
		}
		wrote = true
		w.say("%s's store names rig %s's store at %s (%s)", bead, far.Rig, far.path, key)
	}
	labels := far.Row.Labels()
	if !slices.Contains(labels, far.x.ProvidesLabel()) {
		if !slices.Contains(labels, far.x.ExportLabel()) {
			wr := far.ext.Write(far.ID)
			wr.AddLabel(far.x.ExportLabel())
			if err := far.ext.Commit(wr); err != nil {
				return wrote, fmt.Errorf("the label %s on %s in rig %s's store did not land (%v), so %s does not wait on it yet", far.x.ExportLabel(), far.ID, far.Rig, err, bead)
			}
			wrote = true
		}
		if err := far.ext.Ship(far.ID); err != nil {
			return wrote, fmt.Errorf("bd ship did not give %s the label %s in rig %s's store (%v), so %s does not wait on it yet", far.ID, far.x.ProvidesLabel(), far.Rig, err, bead)
		}
		wrote = true
		w.say("%s carries %s in rig %s's store, so bd reads a wait on it as met once it closes", far.ID, far.x.ProvidesLabel(), far.Rig)
	}
	held, err := w.carries(bead, far.x.Ref())
	switch {
	case err != nil:
		return wrote, err
	case held:
		return wrote, nil
	}
	if err := w.Ledger.AddExternal(bead, far.x); err != nil {
		return wrote, fmt.Errorf("the wait of %s on %s did not land (%v)", bead, far.x.Ref(), err)
	}
	w.say("%s waits on %s, bd's cross-repository dependency on %s in rig %s", bead, far.x.Ref(), far.ID, far.Rig)
	return true, nil
}

// carries reports whether bead carries a blocks edge onto ref already.
func (w *Writer) carries(bead, ref string) (bool, error) {
	rows, err := w.Ledger.Find(ledger.ByID(bead).WithClosed())
	if err != nil {
		return false, fmt.Errorf("could not read %s (%v), so whether it carries %s already cannot be told", bead, err, ref)
	}
	for _, r := range rows {
		if r.ID != bead {
			continue
		}
		edges, err := r.Edges()
		if err != nil {
			return false, fmt.Errorf("%s's edges did not decode (%v)", bead, err)
		}
		return slices.ContainsFunc(edges, func(e ledger.Edge) bool { return e.ID == ref && e.Type == ledger.EdgeBlocks }), nil
	}
	return false, fmt.Errorf("%s does not resolve in its store, so it cannot carry %s", bead, ref)
}

// projectKey is the config key of rig's entry among bd's external projects.
func projectKey(rig string) string { return "external_projects." + rig }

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
