package recommendation

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	rtfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// world is a recommendation's surroundings: a store holding tk-anc, which
// carries hold:mayor and the recommendation that its question tk-g1 put to the
// operator, to start mol-fix; a city whose root holds the acceptance locks, and
// whose rigs, as gc rig list names them, are its own store under the prefix hq
// and the rig gc-toolkit under tk; and one log of every write and sling across
// them, in order. The question is
// filed under a key no first reaction uses, since any asker's question takes
// a recommendation. The store's blocked set follows each write, as bd's does:
// a bead is listed blocked by each open bead its blocks edges are onto, or,
// when none, through a parent the store marks.
type world struct {
	t     *testing.T
	store *fake.Store
	rt    *rtfake.Runtime
	r     *Recommendations

	mu       sync.Mutex
	log      []string
	said     []string
	sessions []gascity.Session
	// tracked are the beads whose blocked listing follows their edges, and
	// parent names the parent each of them is held through, if any.
	tracked []string
	parent  map[string]string

	// slingCode is the exit a sling answers, and pour, when set, is the root the
	// sling pours, which may carry a failure's marks, even when it exits non-zero.
	// required names the vars each formula requires with no default, and a
	// formula it does not hold does not resolve.
	slingCode int
	pour      *fake.Bead
	required  map[string][]string
}

const fixSentence = "start the fix for the flaky suite"

func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{t: t, store: fake.New(), tracked: []string{"tk-anc"}, parent: map[string]string{},
		required: map[string][]string{"mol-fix": nil, "mol-design-convoy": nil, "mol-gated": {"design_gated"}}}
	w.store.CloseTime = "2026-12-16T06:00:00Z"
	w.store.Put(fake.Bead{ID: "tk-anc", Title: "the subject", Status: "open", IssueType: "task", Labels: []string{"hold:mayor"},
		Metadata: map[string]string{"gc.recommendation": recJSON(Recommendation{Sentence: fixSentence, Question: "tk-g1", Act: Start("mol-fix")})},
		Edges:    []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "tk-g1", Status: "open"}}})
	w.store.Put(fake.Bead{ID: "tk-g1", Title: "send the fix?", Status: "open", IssueType: "gate", AwaitType: "human",
		AwaitID: "validate-close", CreatedAt: "2026-12-16T01:00:00Z"})
	w.sync()
	w.store.OnWrite = func(kind, id string, args []string) {
		w.add(strings.ToUpper(kind) + " " + id + " " + strings.Join(args, " "))
		w.sync()
	}
	w.rt = &rtfake.Runtime{Root: t.TempDir(), RigList: []gascity.Rig{
		{Name: "town", Path: "/town", Prefix: "hq", HQ: true},
		{Name: "gc-toolkit", Path: "/town/rigs/gc-toolkit", Prefix: "tk", DefaultSlingTarget: "gc-toolkit/gc-toolkit.polecat"},
	}}
	w.rt.OnSling = func(s gascity.Sling) gascity.SlingResult {
		w.add("SLING " + s.Bead + " --on " + s.Formula + " --title " + s.Title + " --rig " + s.Rig + " vars=" + strings.Join(s.Vars, ","))
		if w.pour != nil {
			root := *w.pour
			root.Title = s.Title
			w.store.Put(root)
		}
		if w.slingCode != 0 {
			return gascity.SlingResult{Result: gascity.Result{Code: w.slingCode, Output: "gc sling: simulated"}}
		}
		return gascity.SlingResult{}
	}
	w.r = &Recommendations{
		Ledger:  ledger.New(w.store),
		Runtime: w.rt,
		Rig:     "gc-toolkit",
		RequiredVars: func(formula string) ([]string, error) {
			need, ok := w.required[formula]
			if !ok {
				return nil, errors.New("formula " + formula + " not found")
			}
			return need, nil
		},
		Now:      func() time.Time { return time.Date(2026, 12, 16, 6, 0, 0, 0, time.UTC) },
		Log:      func(line string) { w.mu.Lock(); w.said = append(w.said, line); w.mu.Unlock() },
		Sessions: func() ([]gascity.Session, error) { return w.sessions, nil },
	}
	return w
}

// sync lists each tracked bead blocked by the open beads its blocks edges are
// onto, as bd's blocked set does, or held through the parent it names when it
// has none of its own, and leaves it out once nothing holds it.
func (w *world) sync() {
	for _, id := range w.tracked {
		b, ok := w.store.Row(id)
		if !ok {
			continue
		}
		var by []string
		for _, e := range b.Edges {
			if far, held := w.store.Row(e.ID); held && e.Type == gcbd.EdgeBlocks && !strings.EqualFold(far.Status, "closed") {
				by = append(by, e.ID)
			}
		}
		switch p := w.parent[id]; {
		case len(by) > 0:
			w.store.List(id, by...)
			w.store.Mark(id)
		case p != "":
			w.store.List(id, p)
			w.store.Unmark(id)
		default:
			w.store.Unlist(id)
			w.store.Unmark(id)
		}
	}
}

// put replaces the bead's row with one whose fields f sets, and keeps the
// blocked set in step.
func (w *world) put(id string, f func(*fake.Bead)) {
	b, _ := w.store.Row(id)
	f(&b)
	w.store.Put(b)
	w.sync()
}

// block has the bead wait on far by a blocks edge.
func (w *world) block(id, far string) {
	w.put(id, func(b *fake.Bead) {
		b.Edges = append(slices.Clone(b.Edges), gcbd.Edge{Type: gcbd.EdgeBlocks, ID: far, Status: "open"})
	})
}

// recommend replaces tk-anc's recommendation.
func (w *world) recommend(rec Recommendation) {
	w.put("tk-anc", func(b *fake.Bead) { b.Metadata["gc.recommendation"] = recJSON(rec) })
}

func recJSON(rec Recommendation) string {
	raw, err := json.Marshal(rec)
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func (w *world) add(line string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.log = append(w.log, strings.TrimSpace(line))
}

func (w *world) lines() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Clone(w.log)
}

func (w *world) index(prefix string) int {
	return slices.IndexFunc(w.lines(), func(l string) bool { return strings.HasPrefix(l, prefix) })
}

func (w *world) row(id string) fake.Bead {
	r, _ := w.store.Row(id)
	return r
}

// recOn is the recommendation the bead records now, nil for none.
func (w *world) recOn(id string) *Recommendation {
	w.t.Helper()
	rows, err := w.r.Ledger.Find(ledger.ByID(id).WithClosed())
	if err != nil || len(rows) != 1 {
		w.t.Fatalf("could not read %s: %v", id, err)
	}
	rec, err := Of(rows[0])
	if err != nil {
		w.t.Fatalf("%s's recommendation does not read: %v", id, err)
	}
	return rec
}

func (w *world) accept(req AcceptRequest) (Accepted, error) {
	if req.Bead == "" {
		req.Bead = "tk-anc"
	}
	return w.r.Accept(req)
}

// acted reports whether anything was written or slung.
func (w *world) acted() bool {
	return len(w.rt.Slings()) != 0 || len(w.store.Resolves()) != 0 || len(w.store.Writes()) != 0 || len(w.store.Reopens()) != 0
}

// code is the exit an error gives, 0 for none.
func code(t *testing.T, err error) int {
	t.Helper()
	if err == nil {
		return 0
	}
	var u *Refused
	if !errors.As(err, &u) {
		t.Fatalf("error %v is no Refused", err)
	}
	return u.Code
}

// wantStop asserts the call stopped with code c and a message naming want.
func wantStop(t *testing.T, err error, c int, want string) {
	t.Helper()
	if got := code(t, err); got != c || !strings.Contains(err.Error(), want) {
		t.Fatalf("got %v (exit %d), want exit %d naming %q", err, got, c, want)
	}
}

// acceptanceOn is the acceptance the question records.
func (w *world) acceptanceOn(gate string) acceptance {
	w.t.Helper()
	var in acceptance
	if raw := w.row(gate).Metadata["gc.acceptance"]; raw != "" {
		if err := json.Unmarshal([]byte(raw), &in); err != nil {
			w.t.Fatalf("gc.acceptance on %s = %q: %v", gate, raw, err)
		}
	}
	return in
}

// stopAfterAnswer leaves the world as an Accept of the act that stopped right
// after its answer leaves it: the acceptance recorded and the question closed
// under the token.
func (w *world) stopAfterAnswer(token string, act Act) {
	raw, _ := json.Marshal(acceptance{Token: token, Act: act})
	w.put("tk-g1", func(g *fake.Bead) {
		g.Status, g.CloseReason, g.ClosedAt = "closed", acceptAnswer(fixSentence, token), "2026-12-16T05:00:00Z"
		g.Metadata = map[string]string{"gc.acceptance": string(raw)}
	})
	w.put("tk-anc", func(b *fake.Bead) {
		for i := range b.Edges {
			if b.Edges[i].ID == "tk-g1" {
				b.Edges[i].Status = "closed"
			}
		}
	})
}

const token = "0123456789abcdef"

func (w *world) String() string { return fmt.Sprint(w.lines()) }
