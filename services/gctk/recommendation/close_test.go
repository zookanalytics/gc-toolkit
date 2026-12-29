package recommendation

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	rtfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// rehome stands in for the disposition writer, bead-rehome.sh, with what the
// real one prints and writes, as recorded from a run of it on the compiled
// fake gc. Its check writes nothing. Its close holds to --if-status and
// --if-assignee, closes the bead, records gc.work_outcome=no-op, appends its
// Disposition note, and writes its edge onto the successor, duplicates under a
// duplicate and supersedes under any other kind, in place of a blocks edge
// onto the successor.
type rehome struct {
	// refuse is why the check refuses, empty when it passes, and broken why the
	// writer does not run, as when GCTK_SCRIPTS_DIR names no scripts directory.
	refuse string
	broken error
	// code is the exit of a close, which writes nothing unless lands, and
	// before runs ahead of the close's own read of the bead.
	code   int
	lands  bool
	before func()
}

var rehomePhrase = map[string]string{
	"re-homed": "re-homed to", "folded": "folded into", "fixed-upstream": "fixed upstream by",
	"duplicate": "duplicate of", "not-needed": "not needed, per",
}

// writer has the world's scripts directory answer bead-rehome.sh as rh says,
// and logs each call.
func (w *world) writer(rh *rehome) {
	w.rt.OnScript = func(c rtfake.Call) gascity.Result {
		if c.Name != "bead-rehome.sh" {
			return gascity.Result{Code: 127, Output: c.Name + ": not found"}
		}
		w.add("SCRIPT bead-rehome.sh " + strings.Join(c.Args, " "))
		if rh.broken != nil {
			return gascity.Result{Err: rh.broken}
		}
		args, check := map[string]string{}, false
		for i := 0; i < len(c.Args); i++ {
			if c.Args[i] == "--check" {
				check = true
				continue
			}
			args[strings.TrimPrefix(c.Args[i], "--")] = c.Args[i+1]
			i++
		}
		origin, succ, kind := args["origin"], args["successor"], args["kind"]
		as := rehomePhrase[kind] + " " + succ + " in rig:gc-toolkit"
		if check {
			if rh.refuse != "" {
				return gascity.Result{Code: 1, Output: "bead-rehome: --check refused: " + rh.refuse}
			}
			return gascity.Result{Output: fmt.Sprintf("bead-rehome: --check: %s is eligible to close as %q", origin, as)}
		}
		if rh.before != nil {
			rh.before()
		}
		b := w.row(origin)
		if b.Status != args["if-status"] || b.Assignee != args["if-assignee"] {
			now := b.Status + " and unassigned"
			if b.Assignee != "" {
				now = b.Status + " under " + b.Assignee
			}
			return gascity.Result{Code: 4, Output: fmt.Sprintf("bead-rehome: %s is %s now, not %s and unassigned as the caller of this close judged it. Nothing written, %s untouched; judge it again as it stands now", origin, now, args["if-status"], origin)}
		}
		if rh.code != 0 && !rh.lands {
			return gascity.Result{Code: rh.code, Output: "bead-rehome: the close of " + origin + " was refused"}
		}
		typ := "supersedes"
		if kind == "duplicate" {
			typ = "duplicates"
		}
		w.put(origin, func(b *fake.Bead) {
			b.Status, b.ClosedAt = "closed", "2026-12-16T06:00:00Z"
			if b.Metadata["gc.work_outcome"] == "" {
				b.Metadata["gc.work_outcome"] = "no-op"
			}
			b.Notes = strings.TrimPrefix(b.Notes+"\n", "\n") + "Disposition 2026-12-16T06:00Z: " + as + " — " + args["note"] + "."
			b.Edges = slices.DeleteFunc(slices.Clone(b.Edges), func(e gcbd.Edge) bool { return e.Type == gcbd.EdgeBlocks && e.ID == succ })
			b.Edges = append(b.Edges, gcbd.Edge{Type: typ, ID: succ, Status: w.row(succ).Status})
		})
		if rh.code != 0 {
			return gascity.Result{Code: rh.code, Output: "bead-rehome: " + origin + " closed, but a waiter's edge did not write"}
		}
		return gascity.Result{Output: fmt.Sprintf("bead-rehome: %s closed in rig:gc-toolkit — %s — %s (%s %s)", origin, as, args["note"], typ, succ)}
	}
}

// closeWorld is a world whose tk-anc carries no recommendation yet, beside
// tk-b2, the bead that carries its work, and the writer rh answers for.
func closeWorld(t *testing.T, rh *rehome) *world {
	w := newWorld(t)
	w.put("tk-anc", func(b *fake.Bead) { delete(b.Metadata, "gc.recommendation") })
	w.store.Put(fake.Bead{ID: "tk-b2", Title: "the canonical", Status: "open", IssueType: "task"})
	w.writer(rh)
	return w
}

const closeSentence = "close it as a duplicate of tk-b2"

// recordClose records the close on tk-anc as gctk bead recommend records it.
func (w *world) recordClose(sentence string, a Act) Recommendation {
	w.t.Helper()
	got, err := w.r.Record(RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: sentence, Act: a})
	if err != nil {
		w.t.Fatalf("Record of %+v = %v; want it recorded", a, err)
	}
	return got.Recommendation
}

// writes are the script calls of bead-rehome.sh that close, not check.
func (w *world) closes() []rtfake.Call {
	return slices.DeleteFunc(w.rt.Scripts(), func(c rtfake.Call) bool { return slices.Contains(c.Args, "--check") })
}

func hasEdge(b fake.Bead, typ, id string) bool {
	return slices.ContainsFunc(b.Edges, func(e gcbd.Edge) bool { return e.Type == typ && e.ID == id })
}

// A close is recorded with the digest of the bead as it stands, after the
// writer's own check of it, and says what a yes does. Under not-needed with
// no successor given, the record names none, the writer's check names the
// question as the evidence, and the line reads "not needed".
func TestRecordCloseRecordsItsDigestAfterTheWritersCheck(t *testing.T) {
	for _, tc := range []struct {
		name, afterYes string
		act            Act
		check          []string
	}{
		{"a duplicate", "tk-anc closes as a duplicate of tk-b2", Close("duplicate", "tk-b2"),
			[]string{"--origin", "tk-anc", "--successor", "tk-b2", "--kind", "duplicate", "--check"}},
		{"not needed, of the question", "tk-anc closes as not needed", Close("not-needed", ""),
			[]string{"--origin", "tk-anc", "--successor", "tk-g1", "--kind", "not-needed", "--check"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := closeWorld(t, &rehome{})
			want := digestOf(w.read("tk-anc"))
			got, err := w.r.Record(RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: tc.act})
			if err != nil || got.AfterYes != tc.afterYes {
				t.Fatalf("Record = %+v, %v; want it recorded, after the yes %q", got, err, tc.afterYes)
			}
			wantAct := tc.act
			wantAct.Digest = want
			if rec := w.recOn("tk-anc"); rec == nil || !reflect.DeepEqual(rec.Act, wantAct) || !reflect.DeepEqual(got.Recommendation.Act, wantAct) {
				t.Errorf("tk-anc records %+v, Record answered %+v; want the act %+v", rec, got.Recommendation, wantAct)
			}
			if s := w.rt.Scripts(); len(s) != 1 || !reflect.DeepEqual(s[0].Args, tc.check) {
				t.Errorf("scripts %+v, want the writer's check %v", s, tc.check)
			}
		})
	}
}

// A close replaces a record in a layout no act defines, as any record replaces
// the bead's last: what holds the bead is read apart from its record.
func TestRecordCloseReplacesARecordThatDoesNotRead(t *testing.T) {
	w := closeWorld(t, &rehome{})
	w.put("tk-anc", func(b *fake.Bead) {
		b.Metadata["gc.recommendation"] = `{"sentence":"s","formula":"mol-fix","gate":"tk-g1"}`
	})
	if _, err := w.r.Record(RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: Close("duplicate", "tk-b2")}); err != nil {
		t.Fatalf("Record over a record that does not read = %v; want the close recorded", err)
	}
	if rec := w.recOn("tk-anc"); rec == nil || rec.Act.Name != "close" {
		t.Errorf("tk-anc records %+v, want the close", rec)
	}
}

// A close is recorded only on a bead nothing else would carry on, by the
// no-work test a sitting's own close applies, with no route or arm, held by
// nothing but its question, and under not-needed holding no open bead, and
// only while the writer's own check passes and can run. A refused close
// writes nothing, and one the store refuses does not reach the writer.
func TestRecordRefusesACloseOnABeadSomethingElseCarries(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  func(*world)
		rh   rehome
		act  Act
		want string
	}{
		{"assigned", func(w *world) {
			w.put("tk-anc", func(b *fake.Bead) { b.Status, b.Assignee = "in_progress", "gc-toolkit/gc-toolkit.polecat-2" })
		}, rehome{}, Close("duplicate", "tk-b2"), "tk-anc is assigned to gc-toolkit/gc-toolkit.polecat-2"},
		{"a step", func(w *world) {
			w.put("tk-anc", func(b *fake.Bead) { b.Metadata["gc.step_ref"] = "mol-polecat-work.implement" })
		}, rehome{}, Close("duplicate", "tk-b2"), "tk-anc is a step, which its own run closes"},
		{"a workflow root", func(w *world) {
			w.put("tk-anc", func(b *fake.Bead) { b.Metadata["gc.kind"] = "workflow" })
		}, rehome{}, Close("not-needed", ""), "tk-anc is a workflow root, which its own run closes"},
		{"a pull request not merged", func(w *world) {
			w.put("tk-anc", func(b *fake.Bead) {
				b.Metadata["merge_result"], b.Metadata["gc.work_outcome"] = "pull_request_pending", "no-op"
			})
		}, rehome{}, Close("duplicate", "tk-b2"), "tk-anc records merge_result pull_request_pending, a pull request whose merge has not landed"},
		{"an outcome of work", func(w *world) {
			w.put("tk-anc", func(b *fake.Bead) { b.Metadata["gc.work_outcome"] = "pushed" })
		}, rehome{}, Close("folded", "tk-b2"), "tk-anc records gc.work_outcome=pushed, so it did work of its own"},
		{"a branch and no outcome", func(w *world) {
			w.put("tk-anc", func(b *fake.Bead) { b.Metadata["branch"] = "polecat/tk-anc" })
		}, rehome{}, Close("duplicate", "tk-b2"), "tk-anc records branch and no gc.work_outcome, so it may hold work of its own"},
		{"a route", func(w *world) {
			w.put("tk-anc", func(b *fake.Bead) { b.Metadata["gc.routed_to"] = "gc-toolkit/gc-toolkit.polecat" })
		}, rehome{}, Close("duplicate", "tk-b2"), "so the question's answer would free it to that dispatch beside Accept's own close"},
		{"another wait", func(w *world) {
			w.store.Put(fake.Bead{ID: "tk-x", Status: "open", IssueType: "task"})
			w.block("tk-anc", "tk-x")
		}, rehome{}, Close("duplicate", "tk-b2"), "tk-anc still waits on tk-x, and the close is made only once nothing but its question holds it"},
		{"not needed, holding an open bead", func(w *world) {
			w.store.Put(fake.Bead{ID: "tk-w1", Status: "open", IssueType: "task", Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "tk-anc", Status: "open"}}})
		}, rehome{}, Close("not-needed", ""), "tk-anc holds tk-w1, which a close as not needed would free without the work they wait for"},
		{"the writer's check refuses", nil,
			rehome{refuse: "a duplicate close needs tk-anc to have done no work: it records no work_outcome but carries work-product metadata (branch/work_dir/pr/merge_result). Stamp gc.work_outcome=no-op if it truly pushed nothing"},
			Close("duplicate", "tk-b2"), "bead-rehome.sh refuses to close tk-anc as a duplicate of tk-b2 (exit 1: bead-rehome: --check refused: a duplicate close needs tk-anc to have done no work"},
		{"the writer cannot run", nil,
			rehome{broken: errors.New("GCTK_SCRIPTS_DIR is not set, so the pack's scripts cannot be found")},
			Close("duplicate", "tk-b2"), "bead-rehome.sh could not check the close of tk-anc (GCTK_SCRIPTS_DIR is not set"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rh := tc.rh
			w := closeWorld(t, &rh)
			if tc.set != nil {
				tc.set(w)
			}
			before := len(w.store.Writes())
			_, err := w.r.Record(RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: tc.act})
			wantStop(t, err, 4, tc.want)
			if !strings.Contains(err.Error(), "Nothing recorded") {
				t.Errorf("refusal %q does not say nothing was recorded", err)
			}
			if writes := w.store.Writes(); len(writes) != before || w.recOn("tk-anc") != nil {
				t.Errorf("a refused close wrote %+v", writes[before:])
			}
		})
	}

	// gc.work_outcome=no-op answers the keys work leaves, as the writer's own
	// evidence of no work does.
	w := closeWorld(t, &rehome{})
	w.put("tk-anc", func(b *fake.Bead) { b.Metadata["branch"], b.Metadata["gc.work_outcome"] = "polecat/tk-anc", "no-op" })
	if _, err := w.r.Record(RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: Close("duplicate", "tk-b2")}); err != nil {
		t.Fatalf("Record on a bead that records no-op = %v; want it recorded", err)
	}
}

// The operator's yes closes the bead as the row said: Accept answers the
// question, then has the writer close the bead held to the status and
// assignee its live read found, then lifts hold:mayor and clears the record.
func TestAcceptMakesTheClose(t *testing.T) {
	w := closeWorld(t, &rehome{})
	rec := w.recordClose(closeSentence, Close("duplicate", "tk-b2"))
	out, err := w.accept(AcceptRequest{Question: "tk-g1", Reason: "the operator's yes"})
	if err != nil || out.Token == "" || out.AfterYes != "tk-anc closes as a duplicate of tk-b2" || !reflect.DeepEqual(out.Act, rec.Act) {
		t.Fatalf("Accept = %+v, %v; want the close made", out, err)
	}
	b := w.row("tk-anc")
	if b.Status != "closed" || !hasEdge(b, "duplicates", "tk-b2") || b.Metadata["gc.work_outcome"] != "no-op" {
		t.Errorf("tk-anc = %+v; want it closed as a duplicate of tk-b2", b)
	}
	if slices.Contains(b.Labels, "hold:mayor") || w.recOn("tk-anc") != nil {
		t.Errorf("tk-anc keeps %v and %+v; want its hold lifted and its record cleared", b.Labels, w.recOn("tk-anc"))
	}
	note := "Accept closed it on the operator's yes (acceptance " + out.Token + "): " + closeSentence + ": the operator's yes"
	want := []string{"--origin", "tk-anc", "--successor", "tk-b2", "--kind", "duplicate", "--note", note, "--if-status", "open", "--if-assignee", ""}
	if c := w.closes(); len(c) != 1 || !reflect.DeepEqual(c[0].Args, want) {
		t.Errorf("closes %+v, want one, %q", c, want)
	}
	answer, closed, lift := w.index("GATE-RESOLVE tk-g1"), w.index("SCRIPT bead-rehome.sh --origin tk-anc --successor tk-b2 --kind duplicate --note"), w.index("UPDATE tk-anc --remove-label hold:mayor")
	if answer < 0 || closed < answer || lift < closed {
		t.Errorf("log %v; want the answer, then the close, then the lift", w.lines())
	}
	if !strings.Contains(w.row("tk-anc").Notes, "Accept closed it as a duplicate of tk-b2 (acceptance "+out.Token+")") {
		t.Errorf("tk-anc's notes %q do not say what the acceptance did", w.row("tk-anc").Notes)
	}
}

// The close is held to the status the live read found, whatever it is, such as
// blocked, which a bead whose pull request record set it keeps.
func TestAcceptHoldsTheCloseToTheStatusItRead(t *testing.T) {
	w := closeWorld(t, &rehome{})
	w.put("tk-anc", func(b *fake.Bead) { b.Status = "blocked" })
	w.recordClose(closeSentence, Close("duplicate", "tk-b2"))
	if _, err := w.accept(AcceptRequest{Question: "tk-g1"}); err != nil {
		t.Fatalf("Accept on a blocked bead = %v; want the close made", err)
	}
	if c := w.closes(); len(c) != 1 || c[0].Args[9] != "blocked" || w.row("tk-anc").Status != "closed" {
		t.Errorf("closes %+v; want one held to blocked, which closed tk-anc", c)
	}
}

// A close as not needed with no successor recorded names the question as its
// evidence, as stand-down.sh's does, and the writer's edge onto the question
// takes the place of the blocks edge it dropped.
func TestAcceptClosesAsNotNeededOntoTheQuestion(t *testing.T) {
	w := closeWorld(t, &rehome{})
	w.recordClose("it is not needed", Close("not-needed", ""))
	if _, err := w.accept(AcceptRequest{Question: "tk-g1"}); err != nil {
		t.Fatalf("Accept = %v; want the close made", err)
	}
	b := w.row("tk-anc")
	if b.Status != "closed" || !hasEdge(b, "supersedes", "tk-g1") || hasEdge(b, gcbd.EdgeBlocks, "tk-g1") || w.recOn("tk-anc") != nil {
		t.Errorf("tk-anc = %+v; want it closed as not needed per tk-g1, its record cleared", b)
	}
	if c := w.closes(); len(c) != 1 || c[0].Args[3] != "tk-g1" {
		t.Errorf("closes %+v, want one naming tk-g1", c)
	}
}

// A yes the digest would refuse writes nothing: once the bead's title,
// description, notes or comments change after the close was recorded, the
// board's offer and Accept refuse it. A sitting's yes, given in an open
// conversation on the bead, is taken all the same, and a conversation on
// another bead, or one closed, gives no sitting's yes.
func TestAcceptRefusesACloseTheBeadChangedSince(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*world)
	}{
		{"a note", func(w *world) { w.put("tk-anc", func(b *fake.Bead) { b.Notes = "found it is still needed" }) }},
		{"a comment", func(w *world) {
			if _, err := w.store.Comment("tk-anc", "the sibling is not a duplicate"); err != nil {
				w.t.Fatal(err)
			}
		}},
		{"its title", func(w *world) { w.put("tk-anc", func(b *fake.Bead) { b.Title = "the subject, widened" }) }},
		{"its description", func(w *world) { w.put("tk-anc", func(b *fake.Bead) { b.Description = "more" }) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := closeWorld(t, &rehome{})
			w.recordClose(closeSentence, Close("duplicate", "tk-b2"))
			tc.edit(w)
			s, err := Read(w.r.Ledger, "tk-anc")
			if err != nil {
				t.Fatal(err)
			}
			if o, err := s.Offer("tk-anc"); err != nil || o.Takes || !strings.Contains(o.Refused, "tk-anc has changed since the close was recorded") {
				t.Fatalf("the board's offer = %+v, %v; want it refused for the change", o, err)
			}
			before := len(w.store.Writes())
			_, err = w.accept(AcceptRequest{Question: "tk-g1"})
			wantStop(t, err, 4, "tk-anc has changed since the close was recorded")
			if len(w.store.Writes()) != before || len(w.store.Resolves()) != 0 || len(w.closes()) != 0 {
				t.Errorf("a refused yes wrote: %v", w.lines()[before:])
			}
		})
	}

	sitting := func(w *world, conv fake.Bead) {
		w.recordClose(closeSentence, Close("duplicate", "tk-b2"))
		w.put("tk-anc", func(b *fake.Bead) { b.Notes = "## Ruled: close it as a duplicate" })
		w.store.Put(conv)
	}
	for _, tc := range []struct {
		name  string
		conv  fake.Bead
		takes bool
	}{
		{"a sitting tracking the bead", fake.Bead{ID: "tk-conv", Status: "in_progress", IssueType: "task", Assignee: "gc-toolkit/gc-toolkit.tk-conv",
			Edges: []gcbd.Edge{{Type: "tracks", ID: "tk-anc", Status: "open"}}}, true},
		{"a sitting replying to the question", fake.Bead{ID: "tk-conv", Status: "in_progress", IssueType: "task", Assignee: "gc-toolkit/gc-toolkit.tk-conv",
			Edges: []gcbd.Edge{{Type: "tracks", ID: "tk-other", Status: "open"}, {Type: "replies-to", ID: "tk-g1", Status: "open"}}}, true},
		{"a conversation on another bead", fake.Bead{ID: "tk-conv", Status: "in_progress", IssueType: "task", Assignee: "gc-toolkit/gc-toolkit.tk-conv",
			Edges: []gcbd.Edge{{Type: "tracks", ID: "tk-other", Status: "open"}}}, false},
		{"a closed conversation", fake.Bead{ID: "tk-conv", Status: "closed", IssueType: "task", Assignee: "gc-toolkit/gc-toolkit.tk-conv",
			Edges: []gcbd.Edge{{Type: "tracks", ID: "tk-anc", Status: "open"}}}, false},
		{"a bead that is no conversation", fake.Bead{ID: "tk-conv", Status: "open", IssueType: "bug",
			Edges: []gcbd.Edge{{Type: "tracks", ID: "tk-anc", Status: "open"}}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := closeWorld(t, &rehome{})
			sitting(w, tc.conv)
			o, err := w.r.Offer("tk-anc", "tk-g1", "tk-conv")
			if err != nil || o.Takes != tc.takes {
				t.Fatalf("the sign-off's dry run = %+v, %v; want takes %v", o, err, tc.takes)
			}
			_, err = w.accept(AcceptRequest{Question: "tk-g1", Conversation: "tk-conv"})
			if closed := w.row("tk-anc").Status == "closed"; (err == nil) != tc.takes || closed != tc.takes {
				t.Fatalf("Accept from tk-conv = %v, tk-anc closed %v; want taken %v", err, closed, tc.takes)
			}
		})
	}
}

// The writer's own check runs at the yes, in Accept's live read and its dry
// run, and its refusal is Accept's, before anything is written. The board's
// offer, read from the store alone, does not run it.
func TestAcceptRunsTheWritersCheckAtTheYes(t *testing.T) {
	rh := &rehome{}
	w := closeWorld(t, rh)
	w.recordClose(closeSentence, Close("duplicate", "tk-b2"))
	rh.refuse = "tk-anc is in_progress under someone, who is judging it"
	s, err := Read(w.r.Ledger, "tk-anc")
	if err != nil {
		t.Fatal(err)
	}
	if o, err := s.Offer("tk-anc"); err != nil || !o.Takes {
		t.Fatalf("the board's offer = %+v, %v; want it taken, with no script run", o, err)
	}
	if n := len(w.rt.Scripts()); n != 1 {
		t.Errorf("the board's offer ran %d scripts beside the record's check", n-1)
	}
	if o, err := w.r.Offer("tk-anc", "tk-g1", ""); err != nil || o.Takes || !strings.Contains(o.Refused, "bead-rehome.sh refuses to close tk-anc as a duplicate of tk-b2") {
		t.Fatalf("the dry run = %+v, %v; want the writer's refusal", o, err)
	}
	before := len(w.store.Writes())
	_, err = w.accept(AcceptRequest{Question: "tk-g1"})
	wantStop(t, err, 4, "bead-rehome.sh refuses to close tk-anc as a duplicate of tk-b2 (exit 1: bead-rehome: --check refused: tk-anc is in_progress under someone")
	if len(w.store.Writes()) != before || len(w.store.Resolves()) != 0 || len(w.closes()) != 0 {
		t.Errorf("a refused yes wrote: %v", w.lines()[before:])
	}
}

// A close the writer refuses opens the question again from Accept's own
// answer and leaves the record, as a claim that landed after Accept's live
// read refuses it. A close the writer exits non-zero on after it landed is
// taken as landed.
func TestAcceptCloseThatDoesNotLandOpensTheQuestionAgain(t *testing.T) {
	rh := &rehome{}
	w := closeWorld(t, rh)
	w.recordClose(closeSentence, Close("duplicate", "tk-b2"))
	rh.before = func() {
		w.put("tk-anc", func(b *fake.Bead) { b.Status, b.Assignee = "in_progress", "gc-toolkit/gc-toolkit.polecat-2" })
	}
	_, err := w.accept(AcceptRequest{Question: "tk-g1"})
	wantStop(t, err, 4, "bead-rehome.sh refused to close tk-anc as a duplicate of tk-b2 (exit 4: bead-rehome: tk-anc is in_progress under gc-toolkit/gc-toolkit.polecat-2 now, not open and unassigned")
	if !strings.Contains(err.Error(), "The question tk-g1 is open again") {
		t.Errorf("refusal %q does not say the question is open again", err)
	}
	if r := w.store.Reopens(); len(r) != 1 || r[0].ID != "tk-g1" {
		t.Errorf("reopens %+v, want tk-g1", r)
	}
	if w.row("tk-anc").Status == "closed" || w.recOn("tk-anc") == nil || !slices.Contains(w.row("tk-anc").Labels, "hold:mayor") {
		t.Errorf("tk-anc = %+v; want it open, its record and hold kept", w.row("tk-anc"))
	}

	rh = &rehome{code: 4, lands: true}
	w = closeWorld(t, rh)
	w.recordClose(closeSentence, Close("duplicate", "tk-b2"))
	if _, err := w.accept(AcceptRequest{Question: "tk-g1"}); err != nil {
		t.Fatalf("Accept over a close that landed with a non-zero exit = %v; want it taken", err)
	}
	if w.recOn("tk-anc") != nil || len(w.store.Reopens()) != 0 || !slices.ContainsFunc(w.said, func(l string) bool { return strings.Contains(l, "so the close landed") }) {
		t.Errorf("record %+v, reopens %+v, said %q; want the record cleared, nothing reopened, and the landing said", w.recOn("tk-anc"), w.store.Reopens(), w.said)
	}
}

// A run that stopped after its answer leaves an acceptance the next Accept
// finishes: with the close when the bead is still open and the checks still
// pass, whatever the digest reads, and with the lift and the clear alone when
// the close landed before them, which a retry naming the question or the
// closed bead reaches. A finish whose checks no longer pass opens the question
// again.
func TestAcceptFinishesAClose(t *testing.T) {
	t.Run("the answer landed and the close did not", func(t *testing.T) {
		w := closeWorld(t, &rehome{})
		rec := w.recordClose(closeSentence, Close("duplicate", "tk-b2"))
		w.stopAfterAnswer(token, rec.Act)
		w.put("tk-anc", func(b *fake.Bead) { b.Notes = "a note since" })
		out, err := w.accept(AcceptRequest{})
		if err != nil || !out.Finished || w.row("tk-anc").Status != "closed" || w.recOn("tk-anc") != nil {
			t.Fatalf("Accept = %+v, %v, tk-anc %+v; want the close finished and the record cleared", out, err, w.row("tk-anc"))
		}
		if c := w.closes(); len(c) != 1 || !strings.Contains(c[0].Args[7], "(acceptance "+token+")") {
			t.Errorf("closes %+v, want one under acceptance %s", c, token)
		}
	})
	for _, tc := range []struct {
		name  string
		act   Act
		edges []gcbd.Edge
	}{
		{"the close landed and the clear did not", Close("duplicate", "tk-b2"),
			[]gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "tk-g1", Status: "closed"}, {Type: "duplicates", ID: "tk-b2", Status: "open"}}},
		{"a close as not needed landed, its question's edge replaced", Close("not-needed", ""),
			[]gcbd.Edge{{Type: "supersedes", ID: "tk-g1", Status: "closed"}}},
	} {
		// A stopped Accept's message names the question, and a retry may name
		// the closed bead.
		for _, ref := range []string{"tk-g1", "tk-anc"} {
			t.Run(tc.name+", retried naming "+ref, func(t *testing.T) {
				w := closeWorld(t, &rehome{})
				rec := w.recordClose(closeSentence, tc.act)
				w.stopAfterAnswer(token, rec.Act)
				w.put("tk-anc", func(b *fake.Bead) { b.Status, b.ClosedAt, b.Edges = "closed", "2026-12-16T05:30:00Z", tc.edges })
				bead, question, err := w.r.Subject(ref)
				if err != nil || bead != "tk-anc" {
					t.Fatalf("Subject(%s) = %q, %q, %v; want tk-anc", ref, bead, question, err)
				}
				out, err := w.accept(AcceptRequest{Bead: bead, Question: question})
				if err != nil || !out.Finished {
					t.Fatalf("Accept = %+v, %v; want the acceptance finished", out, err)
				}
				b := w.row("tk-anc")
				if len(w.closes()) != 0 || slices.Contains(b.Labels, "hold:mayor") || w.recOn("tk-anc") != nil {
					t.Errorf("closes %+v, tk-anc %+v; want no second close, the hold lifted and the record cleared", w.closes(), b)
				}
				if again, err := w.accept(AcceptRequest{Bead: "tk-anc"}); code(t, err) != 2 || again.Act.Name != "" {
					t.Errorf("a third Accept = %+v, %v; want it refused for no recommendation", again, err)
				}
				_, _, err = w.r.Subject("tk-g1")
				wantStop(t, err, 4, "nothing waits on gate tk-g1")
			})
		}
	}
	t.Run("the bead was claimed meanwhile", func(t *testing.T) {
		w := closeWorld(t, &rehome{})
		rec := w.recordClose(closeSentence, Close("duplicate", "tk-b2"))
		w.stopAfterAnswer(token, rec.Act)
		w.put("tk-anc", func(b *fake.Bead) { b.Status, b.Assignee = "in_progress", "gc-toolkit/gc-toolkit.polecat-2" })
		_, err := w.accept(AcceptRequest{})
		wantStop(t, err, 4, "tk-anc is assigned to gc-toolkit/gc-toolkit.polecat-2, so acceptance "+token+" does not close it")
		if len(w.closes()) != 0 || len(w.store.Reopens()) != 1 || w.recOn("tk-anc") == nil {
			t.Errorf("closes %+v, reopens %+v; want no close, the question open again and the record kept", w.closes(), w.store.Reopens())
		}
	})
}

// read is the bead's record as the store answers it.
func (w *world) read(id string) *ledger.Record {
	w.t.Helper()
	rows, err := w.r.Ledger.Find(ledger.ByID(id).WithClosed())
	if err != nil || len(rows) != 1 {
		w.t.Fatalf("could not read %s: %v", id, err)
	}
	return rows[0]
}
