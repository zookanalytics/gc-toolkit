// Package ledger is the one module that turns bead rows into typed records and
// back (docs/gctk-architecture.md, "The ledger"). Nothing outside it parses a
// metadata value or spells a key's name.
//
// A domain declares each key it owns in its own package, with Declare, as an
// unexported Key that names the key, its codec and its legacy aliases, and reads
// and writes the key only through that value, so the compiler refuses any other
// package that tries. A key no domain owns yet stays in
// lifecycle/lifecycle.toml, and a domain that must read one declares it
// ReadOnly. services/gctk/key-registry.json lists every declaration, generated
// from them, and a test fails when it is stale.
//
// A verb's change of state is one Write, which Commit makes as one `gc bd
// update` carrying every key the act sets, and the title when the act gives
// the bead one, so the act lands whole or not at all.
// The update's exit decides whether the write landed: a write that exits
// non-zero has failed, and nothing reads a write back to confirm it. A new
// bead is one Filing, which Create makes as one `gc bd create` carrying its
// keys and its edges. A Snapshot is one pass's read of the beads a question
// needs.
//
// The ledger is the one package above the store adapter that reaches the
// store, through gcbd.Store.
package ledger

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
)

// Ledger reads and writes beads through a store.
type Ledger struct {
	store gcbd.Store
}

// New returns a ledger over store: the city's gcbd.Client, or a fake.
func New(store gcbd.Store) *Ledger { return &Ledger{store: store} }

// Open returns a ledger over the city's store at db, a store's .beads
// directory, through the store adapter pinned there. With db empty it pins the
// adapter to the store gc routes a read of the first of ids to
// ([gcbd.Client.Route]), so every read the ledger makes answers from that one
// store: gc routes an unpinned read that names a bead to the store holding
// that bead, and one that names none to the store it resolves here. A store gc
// names none of returns the adapter's *ReadError.
func Open(db string, ids ...string) (*Ledger, error) {
	return open(gcbd.New(), db, ids...)
}

// OpenContext is Open for a reader with a deadline: every call the ledger makes
// to the store ends when ctx does, the processes it started killed with it
// ([gcbd.Client.WithContext]), and a read it ends returns the adapter's
// *ReadError.
func OpenContext(ctx context.Context, db string, ids ...string) (*Ledger, error) {
	return open(gcbd.New().WithContext(ctx), db, ids...)
}

// RigScope is the scope flag of a rig's store, from the rig's row in gc rig
// list: its name, its path, and hq, which marks the city's own row
// ([gcbd.RigScope]).
func RigScope(name, path string, hq bool) string { return gcbd.RigScope(name, path, hq) }

// OpenScope is Open for a caller that holds the store's scope flag,
// --rig=<name> or --city=<dir>, as one that found the store by its rig's name
// or read the city's rig list does: the ledger reads the store at db, whose
// calls name it by flag, and no lookup runs ([gcbd.Client.InScope]).
func OpenScope(db, flag string) *Ledger { return New(gcbd.New().InScope(db, flag)) }

// OpenScopeContext is OpenScope for a reader with a deadline, as OpenContext is
// for Open, the helm board among them.
func OpenScopeContext(ctx context.Context, db, flag string) *Ledger {
	return New(gcbd.New().WithContext(ctx).InScope(db, flag))
}

// Within returns the ledger with every call it makes to the store ended once
// ctx ends, as OpenContext's are, when the store is the city's client. Any
// other store, such as a test's fake, answers as it does.
func (l *Ledger) Within(ctx context.Context) *Ledger {
	if c, ok := l.store.(*gcbd.Client); ok {
		return New(c.WithContext(ctx))
	}
	return l
}

// scopeFlag is the gc flag that names the store the ledger reads, --rig=<name>
// for a rig's and --city=<dir> for the city's own. It is empty when the store
// names none: a client pinned to no store, a pin no rig's store or the city's
// is (gcbd.Client.ScopeFlag), and a test's fake that sets none. A domain reads
// it through ScopeSuffix or ScopeArgs.
func (l *Ledger) scopeFlag() string {
	if s, ok := l.store.(interface{ ScopeFlag() string }); ok {
		return s.ScopeFlag()
	}
	return ""
}

// DB is the store the ledger reads, a store's .beads directory: the one its
// caller named, or the one gc routed the first bead Open named to when its
// caller named none ([gcbd.Client.DB]). It is empty when the store names none,
// as for a ledger pinned to no store and a test's fake that sets none.
func (l *Ledger) DB() string {
	if s, ok := l.store.(interface{ DB() string }); ok {
		return s.DB()
	}
	return ""
}

// ScopeSuffix is the ledger's scope flag as a gc bd command a domain prints
// takes it, to act in the same store: a space and the flag, such as
// " --rig=<name>", and empty when the store names no flag.
func (l *Ledger) ScopeSuffix() string {
	if f := l.scopeFlag(); f != "" {
		return " " + f
	}
	return ""
}

// ScopeArgs is the ledger's scope flag as a pack script takes it, the flag and
// its value as two arguments, such as --rig <name>, and none when the store
// names no flag.
func (l *Ledger) ScopeArgs() []string {
	flag, value, ok := strings.Cut(l.scopeFlag(), "=")
	if !ok {
		return nil
	}
	return []string{flag, value}
}

// Unpinned returns a ledger over the city's store adapter pinned to no store,
// so each call it makes answers from the store it is routed to: one that names
// a bead from the store that holds the bead, a find of several beads from the
// store gc routes each to ([gcbd.Client.Find]), and one that names none from
// the store gc resolves here.
func Unpinned() *Ledger { return New(gcbd.New()) }

// Route is the store Open pins to when db is empty, a .beads directory: the
// store gc routes a read of the first of ids to ([gcbd.Client.Route]).
func Route(ids ...string) (string, error) { return gcbd.New().Route(ids...) }

// RigStore is the store of the rig called name, its .beads directory, and
// whether gc names one for that name ([gcbd.Client.RigStore]).
func RigStore(name string) (path string, ok bool, err error) { return gcbd.New().RigStore(name) }

// InRig reports whether a rig's store holds id, and not the city's own
// ([gcbd.Client.InRig]).
func InRig(id string) (rig, ok bool, err error) { return gcbd.New().InRig(id) }

func open(c *gcbd.Client, db string, ids ...string) (*Ledger, error) {
	if db == "" {
		routed, err := c.Route(ids...)
		if err != nil {
			return nil, err
		}
		db = routed
	}
	return New(c.In(db)), nil
}

// ErrGuard is the error of a write whose guard no longer held: the bead had
// left the status or the assignee the write was guarded on, so bd wrote
// nothing (gcbd.ErrGuard). A domain tells it from any other failure with
// errors.Is.
var ErrGuard = gcbd.ErrGuard

// Write is one act on one bead: every key it sets or clears, the title it gives
// the bead, the status it moves the bead to, the agent it assigns the bead to,
// the labels it adds and removes, the note it appends and the guard it lands
// under, made in one update.
type Write struct {
	id          string
	title       string
	sets        []string // key=value, in the order set
	unsets      []string
	labelsOn    []string
	labelsOff   []string
	status      string
	deferUntil  string
	undefer     bool
	assignee    *string
	note        string
	prio        *int
	description *string
	parent      *string
	guard       *guard
	err         error
}

// guard is the status and assignee a write lands under.
type guard struct{ status, assignee string }

// Write starts an act on the bead.
func (l *Ledger) Write(id string) *Write {
	return &Write{id: id}
}

func (w *Write) fail(err error) {
	if w.err == nil {
		w.err = err
	}
}

func (w *Write) set(name, text string) {
	w.sets = append(w.sets, name+"="+text)
}

func (w *Write) unset(name string) {
	if !slices.Contains(w.unsets, name) {
		w.unsets = append(w.unsets, name)
	}
}

// Title gives the bead title in the same write. The title is the row's own
// field, which no key declares, so the act that sets it says what it means.
func (w *Write) Title(title string) { w.title = title }

// Status moves the bead to status in the same write. A move into closed is bd's
// checked close, which bd refuses while a live blocker or an open child holds
// the bead.
func (w *Write) Status(status string) { w.status = status }

// Defer moves the bead to bd's deferred status until the date given, such as
// +1h, in the same write, the date riding with the status. bd leaves a
// deferred bead out of its ready set and returns it to open on the first ready
// read after that date.
func (w *Write) Defer(until string) { w.status, w.deferUntil = "deferred", until }

// Undefer returns the bead from bd's deferred status to open and clears the
// date a deferral set, in the same write, as bd undefer does. bd's update
// takes it as --defer with no date, which moves only a deferred bead to open
// and leaves any other status as it is. A move to open alone keeps the date,
// and bd leaves a bead whose date has not passed out of its ready set.
func (w *Write) Undefer() { w.undefer = true }

// Assignee assigns the bead to assignee in the same write, "" for nobody. Gas
// City reads an assignee as the delivery of the bead to that session as its
// work, so an act that hands the bead to an agent assigns it, and an act that
// ends the agent's work assigns it to nobody.
func (w *Write) Assignee(assignee string) { w.assignee = &assignee }

// Note appends text to the bead's notes in the same write, so the act and its
// record land together or not at all. A later Note replaces an earlier one.
func (w *Write) Note(text string) { w.note = text }

// Priority moves the bead to priority p, 0 the highest, in the same write. The
// priority is the row's own field, which no key declares, so the act that sets
// it says what it means.
func (w *Write) Priority(p int) { w.prio = &p }

// WorkRecord gives the bead the runtime's work record in the same write: its
// outcome, which reads shipped for work that landed and no-op for none, and,
// unless commit is empty, the commit that carries the work and, unless branch
// is empty, the branch that commit is on. The keys are Gas City's
// (gc.work_outcome, gc.work_commit and gc.work_branch, lifecycle/lifecycle.toml,
// [metadata.runtime_owned]), whose work-record gate reads them as a plain task
// bead closes, so no domain declares them, and the act that closes such a bead
// sets them here. Under GC_WORK_RECORD_ENFORCE the gate refuses a close that
// names no outcome, and a shipped one that names no commit or no branch, or a
// commit the branch does not reach.
func (w *Write) WorkRecord(outcome, commit, branch string) {
	w.set("gc.work_outcome", outcome)
	if commit != "" {
		w.set("gc.work_commit", commit)
		if branch != "" {
			w.set("gc.work_branch", branch)
		}
	}
}

// AddLabel adds label to the bead in the same write. bd removes no label a
// write does not name (ApplyLabelPatch in internal/storage/issueops/aggregate.go,
// gastownhall/beads), so a label another writer put on the bead stays. A label
// is the row's own field, which no key declares, so the act that adds one says
// what it means.
func (w *Write) AddLabel(label string) {
	if !slices.Contains(w.labelsOn, label) {
		w.labelsOn = append(w.labelsOn, label)
	}
}

// RemoveLabel removes label from the bead in the same write, by its exact text,
// as bd removes one. A label is the row's own field, which no key declares, so
// the act that removes one says what it means.
func (w *Write) RemoveLabel(label string) {
	if !slices.Contains(w.labelsOff, label) {
		w.labelsOff = append(w.labelsOff, label)
	}
}

// Description gives the bead text as its description in the same write. The
// description is the row's own field, which no key declares, so the act that
// sets it says what it means.
func (w *Write) Description(text string) { w.description = &text }

// Parent makes parent the bead's one parent in the same write, through bd's
// parent-child edge, which bd refuses when parent sits under the bead. The edge
// is the store's own, which no key declares, so the act that sets it says what
// it means.
func (w *Write) Parent(parent string) { w.parent = &parent }

// Unroute removes the bead's route, gc.routed_to, in the same write, so no
// pool's queue offers it. The key is Gas City's (lifecycle/lifecycle.toml,
// [metadata.runtime_owned]), which gc sling writes and no domain declares, so
// the act that takes a route away clears it here.
func (w *Write) Unroute() { w.unset("gc.routed_to") }

// Release takes the bead back from the pool and the session it was last sent
// to, in the same write: its route, gc.routed_to, is set empty, and the route a
// pour stamps, gc.execution_routed_to, and the session pins its last executor
// left, gc.session_name and gc.session_id, are removed. The keys are Gas City's
// (lifecycle/lifecycle.toml, [metadata.runtime_owned]), which no domain
// declares, so the act that releases a bead clears them here. A route left
// behind offers the bead to its pool again, and a session pin left behind is
// the owner Gas City's orphan recovery resolves the bead to.
func (w *Write) Release() {
	w.set("gc.routed_to", "")
	for _, pin := range []string{"gc.execution_routed_to", "gc.session_name", "gc.session_id"} {
		w.unset(pin)
	}
}

// StepOutput gives a workflow step its structured output in the same write,
// one JSON object as text. The key is Gas City's (gc.output_json,
// formula-spec-v2.md, section 3.4), which a step writes before it closes and
// the runtime reads for the step's fan-out, so no domain declares it, and the
// act that records a step's output sets it here.
func (w *Write) StepOutput(raw string) { w.set("gc.output_json", raw) }

// FailureRecord gives a workflow step Gas City's record of a failure in the
// same write: its class, hard or transient, and its reason. The keys are Gas
// City's (gc.failure_class and gc.failure_reason, lifecycle/lifecycle.toml,
// [metadata.runtime_owned]), which the runtime reads once the step closes with
// gc.outcome fail, so no domain declares them, and the act that ends a step
// failed sets them before its close. A hard class on a member of a checked
// step's iteration ends that loop there without running its check
// (formula-spec-v2.md, section 3.1).
func (w *Write) FailureRecord(class, reason string) {
	w.set("gc.failure_class", class)
	w.set("gc.failure_reason", reason)
}

// Guard makes the write land only while the bead still has status and assignee,
// "" for unassigned, which bd checks in the write's own transaction. A write
// whose guard no longer holds writes nothing, and Commit returns an error that
// is ErrGuard.
func (w *Write) Guard(status, assignee string) { w.guard = &guard{status: status, assignee: assignee} }

// args is the update's arguments: the guard, the status, the undefer, the
// assignee, the title, the priority, the description, the parent, every set,
// every removal, every label added, every label removed, then the note.
func (w *Write) args() []string {
	var args []string
	if w.guard != nil {
		args = append(args, "--if-status="+w.guard.status, "--if-assignee="+w.guard.assignee)
	}
	if w.status != "" {
		args = append(args, "--status="+w.status)
		if w.deferUntil != "" {
			args = append(args, "--defer="+w.deferUntil)
		}
	}
	if w.undefer {
		args = append(args, "--defer=")
	}
	if w.assignee != nil {
		args = append(args, "--assignee="+*w.assignee)
	}
	if w.title != "" {
		args = append(args, "--title", w.title)
	}
	if w.prio != nil {
		args = append(args, "--priority", strconv.Itoa(*w.prio))
	}
	if w.description != nil {
		args = append(args, "--description", *w.description)
	}
	if w.parent != nil {
		args = append(args, "--parent", *w.parent)
	}
	for _, s := range w.sets {
		args = append(args, "--set-metadata", s)
	}
	for _, u := range w.unsets {
		args = append(args, "--unset-metadata", u)
	}
	for _, l := range w.labelsOn {
		args = append(args, "--add-label", l)
	}
	for _, l := range w.labelsOff {
		args = append(args, "--remove-label", l)
	}
	if w.note != "" {
		args = append(args, "--append-notes", w.note)
	}
	return args
}

// Filing is the filing of one new bead: its title, its type, its priority, its
// description, its assignee and parent, its labels, whether it lands closed,
// every key it carries, the beads it blocks, the beads it waits on and the bead
// it was found from, made in one create, so the bead lands with its labels, its
// keys and its edges or not at all.
type Filing struct {
	title, typ, description string
	assignee, parent        string
	prio                    *int
	labels                  []string
	keys                    map[string]string
	closed                  bool
	blocks, blockedBy       []string
	from, tracks            string
	err                     error
}

// File starts the filing of a bead titled title, of type issueType.
func (l *Ledger) File(title, issueType string) *Filing {
	return &Filing{title: title, typ: issueType, keys: map[string]string{}}
}

// Description gives the new bead its description.
func (f *Filing) Description(text string) { f.description = text }

// Priority gives the new bead priority p, 0 the highest, in the create itself.
// A filing that names none takes the store's default.
func (f *Filing) Priority(p int) { f.prio = &p }

// Assignee assigns the new bead to who in the create itself.
func (f *Filing) Assignee(who string) { f.assignee = who }

// Parent files the new bead under parent, by its parent-child edge, in the
// create itself.
func (f *Filing) Parent(parent string) { f.parent = parent }

// Label gives the new bead label in the create itself. A label is the row's own
// field, which no key declares, so the act that adds one says what it means.
// bd's --labels splits its value at each comma, so a label carries none.
func (f *Filing) Label(label string) {
	if !slices.Contains(f.labels, label) {
		f.labels = append(f.labels, label)
	}
}

// Blocks makes the new bead block each bead named, by a blocks edge from that
// bead onto it, written in the create itself. Create refuses the filing when
// such an edge would hold nothing.
func (f *Filing) Blocks(ids ...string) { f.blocks = append(f.blocks, ids...) }

// BlockedBy makes the new bead wait on each bead named, by its own blocks edge
// onto that bead, written in the create itself, so no read finds the new bead
// without its wait. Create refuses the filing when such an edge would hold
// nothing.
func (f *Filing) BlockedBy(ids ...string) { f.blockedBy = append(f.blockedBy, ids...) }

// From records the bead the new one was found from, by the new bead's own
// discovered-from edge onto it, which is no wait and holds nothing.
func (f *Filing) From(id string) { f.from = id }

// Tracks ties the new bead to the bead it is about, by the new bead's own
// tracks edge onto it, which is no wait and holds nothing.
func (f *Filing) Tracks(id string) { f.tracks = id }

// Kind gives the new bead its role: task_kind, and the label of the same name
// that every writer of a kind sets beside it (lifecycle/lifecycle.toml,
// [metadata.gates]). Shell writes each kind and several domains read the key,
// so no domain declares it, and the filing that gives a new bead its role sets
// it here.
func (f *Filing) Kind(kind string) {
	f.set("task_kind", kind)
	f.Label(kind)
}

// Closed files the bead closed, a record that lands done, with Gas City's
// outcome and the runtime's work record (gc.outcome and gc.work_outcome,
// lifecycle/lifecycle.toml, [metadata.runtime_owned]), which no domain
// declares, as Write.WorkRecord sets the record on a close.
func (f *Filing) Closed(outcome, workOutcome string) {
	f.closed = true
	f.set("gc.outcome", outcome)
	f.set("gc.work_outcome", workOutcome)
}

func (f *Filing) set(name, text string) { f.keys[name] = text }

func (f *Filing) fail(err error) {
	if f.err == nil {
		f.err = err
	}
}

// args is the create's arguments: the type, the priority, the description, the
// assignee, the parent, the labels as one --labels list, a closed status, the
// keys as one JSON object, then the beads the new one blocks, the beads it waits
// on, the bead it was found from and the bead it tracks, as one --deps list.
func (f *Filing) args() ([]string, error) {
	args := []string{"-t", f.typ}
	if f.prio != nil {
		args = append(args, "--priority", strconv.Itoa(*f.prio))
	}
	if f.description != "" {
		args = append(args, "--description", f.description)
	}
	if f.assignee != "" {
		args = append(args, "--assignee", f.assignee)
	}
	if f.parent != "" {
		args = append(args, "--parent", f.parent)
	}
	if len(f.labels) > 0 {
		args = append(args, "--labels", strings.Join(f.labels, ","))
	}
	if f.closed {
		args = append(args, "--status", "closed")
	}
	if len(f.keys) > 0 {
		raw, err := json.Marshal(f.keys)
		if err != nil {
			return nil, err
		}
		args = append(args, "--metadata", string(raw))
	}
	deps := make([]string, 0, len(f.blocks)+len(f.blockedBy)+2)
	for _, id := range f.blocks {
		deps = append(deps, "blocks:"+id)
	}
	for _, id := range f.blockedBy {
		deps = append(deps, "blocked-by:"+id)
	}
	if f.from != "" {
		deps = append(deps, "discovered-from:"+f.from)
	}
	if f.tracks != "" {
		deps = append(deps, "tracks:"+f.tracks)
	}
	if len(deps) > 0 {
		args = append(args, "--deps", strings.Join(deps, ","))
	}
	return args, nil
}

// Create files f as one create and returns the new bead's id. A filing a Set
// refused, or one with no title or type, files nothing. So does a filing whose
// wait edge would hold nothing, the edge from a bead it blocks or the edge onto
// a bead it waits on, and its error is a *NotHeld. For a filing with such
// edges, Create first reads the prefix the store gives a bead it files, then
// every bead the edges name in one read, and a read that fails files nothing
// and returns its error. A create the store failed may still have filed the
// bead, as gcbd.Store.Create says, so its error says that whether it did is
// unknown, and the caller finds the bead before it files again.
func (l *Ledger) Create(f *Filing) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	if strings.TrimSpace(f.title) == "" || f.typ == "" {
		return "", errors.New("ledger: a filing names no title or no type")
	}
	args, err := f.args()
	if err != nil {
		return "", fmt.Errorf("ledger: the filing of %q did not encode: %w", f.title, err)
	}
	var far []string
	for _, id := range slices.Concat(f.blocks, f.blockedBy) {
		if !slices.Contains(far, id) {
			far = append(far, id)
		}
	}
	if len(far) > 0 {
		prefix, err := l.store.Prefix()
		if err != nil {
			return "", fmt.Errorf("ledger: the filing of %q files nothing: %w", f.title, err)
		}
		if err := l.holds(prefix, far); err != nil {
			return "", fmt.Errorf("ledger: the filing of %q files nothing: %w", f.title, err)
		}
	}
	id, err := l.store.Create(f.title, args...)
	if err != nil {
		return "", fmt.Errorf("ledger: the filing of %q may not have landed: %w", f.title, err)
	}
	return id, nil
}

// ErrNotHeld is the error of a wait edge the ledger refused, with nothing
// written, because the edge would hold nothing. A *NotHeld says why.
var ErrNotHeld = errors.New("the edge would hold nothing")

// NotHeld is a wait edge the ledger refused, with nothing written, because it
// would hold nothing, and its message names the beads at the edge's far end
// and why. Either they do not carry the id prefix of the bead at the edge's
// other end, and bd keeps an edge between beads of two prefixes as one into
// another store, which holds nothing even when this store holds both
// (IsExternalDepTarget), or the store does not hold them, and an edge onto a
// bead its store does not hold holds nothing. It is ErrNotHeld.
type NotHeld struct {
	ids     []string
	prefix  string
	foreign bool
}

func (e *NotHeld) Error() string {
	ids := strings.Join(e.ids, " or ")
	if e.foreign {
		return ids + " does not carry the id prefix " + e.prefix + ", and bd keeps an edge between beads of two id " +
			"prefixes as one into another store, which holds nothing even when this store holds the bead"
	}
	return "the store holds no bead " + ids + ", and an edge onto a bead the store does not hold holds nothing"
}

// Unwrap makes a *NotHeld ErrNotHeld.
func (e *NotHeld) Unwrap() error { return ErrNotHeld }

// Foreign is each bead at the edge's far end that the ledger refused for
// carrying another id prefix than the bead at its other end, or nil when it
// refused beads the store does not hold.
func (e *NotHeld) Foreign() []string {
	if !e.foreign {
		return nil
	}
	return slices.Clone(e.ids)
}

// Elsewhere reports whether bd keeps an edge between the beads a and b as one
// into another store, which holds nothing: their ids carry two prefixes
// (prefixOf).
func Elsewhere(a, b string) bool { return prefixOf(a) != prefixOf(b) }

// holds is nil when an edge between a bead of id prefix prefix and each bead
// of ids would hold: each carries prefix, and the store holds it, read in one
// Find. Otherwise it is the *NotHeld that names the beads that do not, those
// of another prefix ahead of any read. A read that fails returns its error.
func (l *Ledger) holds(prefix string, ids []string) error {
	var foreign []string
	for _, id := range ids {
		if Elsewhere(id, prefix+"-") {
			foreign = append(foreign, id)
		}
	}
	if len(foreign) > 0 {
		return &NotHeld{ids: foreign, prefix: prefix, foreign: true}
	}
	rows, err := l.Find(ByID(ids...).WithClosed())
	if err != nil {
		return err
	}
	var missing []string
	for _, id := range ids {
		if !slices.ContainsFunc(rows, func(r *Record) bool { return r.ID == id }) {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 {
		return &NotHeld{ids: missing}
	}
	return nil
}

// prefixOf is the prefix by which bd tells whether an edge between two beads
// stays in one store: the bead id up to its first dash, the dash included, or
// "" for an id with none (ExtractPrefix). So a store prefix that holds a dash,
// such as a-b, mints ids that bd reads by its first part, a-.
func prefixOf(id string) string {
	if i := strings.Index(id, "-"); i >= 0 {
		return id[:i+1]
	}
	return ""
}

// AddBlocker makes blocker hold the bead id, by a blocks edge from id onto it,
// once blocker carries id's prefix and a read finds it in the store. It refuses
// with a *NotHeld, which is ErrNotHeld, when the edge would hold nothing. A
// read that fails returns its *ReadError, and an edge write that exits
// non-zero has failed.
func (l *Ledger) AddBlocker(id, blocker string) error {
	if err := l.holds(strings.TrimSuffix(prefixOf(id), "-"), []string{blocker}); err != nil {
		if errors.Is(err, ErrNotHeld) {
			return fmt.Errorf("ledger: no edge from %s onto %s: %w", id, blocker, err)
		}
		return err
	}
	if out, err := l.store.AddEdge(id, blocker, EdgeBlocks); err != nil {
		if out = strings.TrimSpace(out); out != "" {
			return fmt.Errorf("ledger: the edge from %s onto %s did not land (%w): %s", id, blocker, err, out)
		}
		return fmt.Errorf("ledger: the edge from %s onto %s did not land: %w", id, blocker, err)
	}
	return nil
}

// Commit makes w as one update, whose exit decides whether it landed. A write a
// Set refused, a write that changes nothing and an update that exits non-zero
// all fail, and nothing reads the write back. A write its guard refused fails
// with an error that is ErrGuard.
func (l *Ledger) Commit(w *Write) error {
	if w.err != nil {
		return w.err
	}
	if len(w.sets)+len(w.unsets)+len(w.labelsOn)+len(w.labelsOff) == 0 && w.status == "" && !w.undefer && w.assignee == nil && w.title == "" && w.note == "" && w.prio == nil &&
		w.description == nil && w.parent == nil {
		return fmt.Errorf("ledger: a write to %s carries no key", w.id)
	}
	if out, err := l.store.Update(w.id, w.args()...); err != nil {
		if out = strings.TrimSpace(out); out != "" {
			return fmt.Errorf("ledger: the write to %s did not land (%w): %s", w.id, err, out)
		}
		return fmt.Errorf("ledger: the write to %s did not land: %w", w.id, err)
	}
	return nil
}

// Comment adds text to the comment thread of the bead id, as one `gc bd
// comment`, whose exit decides whether it landed. bd stamps the comment with
// its author and its time. A blank text fails before any write, as bd refuses
// one. What a bead's comment thread holds, and what its notes hold, is
// docs/architecture.md's, under "A bead's notes and its comment thread".
func (l *Ledger) Comment(id, text string) error {
	if strings.TrimSpace(text) == "" {
		return fmt.Errorf("ledger: a comment on %s carries no text", id)
	}
	if out, err := l.store.Comment(id, text); err != nil {
		return landed("the comment on "+id, out, err)
	}
	return nil
}

// Unrelate removes the relates-to link between id and other, in both
// directions, as one `gc bd dep unrelate`. The write's exit decides whether it
// landed.
func (l *Ledger) Unrelate(id, other string) error {
	if out, err := l.store.Unrelate(id, other); err != nil {
		return landed(fmt.Sprintf("the removal of the link between %s and %s", id, other), out, err)
	}
	return nil
}

// ResolveGate closes the gate id with reason as its answer, as one `gc bd gate
// resolve`. bd closes a gate already closed without changing it and exits 0
// either way, so a caller that must know whose answer the gate holds reads the
// gate after this write: that read settles a race between two answers, and
// does not confirm the write. A write that exits non-zero has failed.
func (l *Ledger) ResolveGate(id, reason string) error {
	if out, err := l.store.ResolveGate(id, reason); err != nil {
		return landed("the answer on "+id, out, err)
	}
	return nil
}

// CreateGate files a gate of type typ titled title, whose await id is awaitID
// and which blocks the bead blocks, as one `gc bd gate create`, and returns the
// gate's id. bd writes the gate and then the blocked bead's edge onto it, so a
// create that stops between the two leaves a gate that nothing waits on, and an
// error may still have filed the gate.
func (l *Ledger) CreateGate(typ, awaitID, blocks, title string) (string, error) {
	id, err := l.store.CreateGate(typ, awaitID, blocks, title)
	if err != nil {
		return "", fmt.Errorf("ledger: the %s gate on %s for %s did not file: %w", typ, awaitID, blocks, err)
	}
	return id, nil
}

// Reopen opens the closed bead id again with reason, as one `gc bd reopen`,
// which clears its close and its reason, so what the bead blocked waits on it
// again. The write's exit decides whether it landed.
func (l *Ledger) Reopen(id, reason string) error {
	if out, err := l.store.Reopen(id, reason); err != nil {
		return landed("the reopen of "+id, out, err)
	}
	return nil
}

// landed is the error of a write named what that did not land, with what the
// store said.
func landed(what, out string, err error) error {
	if out = strings.TrimSpace(out); out != "" {
		return fmt.Errorf("ledger: %s did not land (%w): %s", what, err, out)
	}
	return fmt.Errorf("ledger: %s did not land: %w", what, err)
}

// ReadyIDs is the id of every bead the store reports ready. A read that fails
// returns its *ReadError.
func (l *Ledger) ReadyIDs() ([]string, error) { return l.store.ReadyIDs() }

// Comments reads the text of each comment on the bead's comment thread, in the
// order the store keeps them. A read that fails returns its *gcbd.ReadError, and
// so does a bead the store does not hold.
func (l *Ledger) Comments(id string) ([]string, error) { return l.store.ReadComments(id) }
