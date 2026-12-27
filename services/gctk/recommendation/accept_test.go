package recommendation

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
)

// Accept answers the question its recommendation names, under any situation
// key, then starts the formula once: the input on the question, the answer
// that names the sentence and the token, the sling under the token, the lift of
// hold:mayor and, last, the clear of the recommendation. A second Accept finds
// no recommendation and starts nothing.
func TestAcceptStartsTheFormulaOnce(t *testing.T) {
	w := newWorld(t)
	out, err := w.accept(AcceptRequest{Reason: "take it"})
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	answer := "ruled: accepted: " + fixSentence + " accept:" + out.Token
	if len(out.Token) != 16 || out.Recommendation.Act.Formula != "mol-fix" || out.Finished {
		t.Fatalf("Accept = %+v, want mol-fix under a 16-digit token", out)
	}
	if g := w.row("tk-g1"); g.Status != "closed" || g.CloseReason != answer {
		t.Errorf("question = %+v, want it closed with the acceptance's answer", g)
	}
	if in := w.acceptanceOn("tk-g1"); in.Token != out.Token || !reflect.DeepEqual(in.Act, Start("mol-fix")) {
		t.Errorf("gc.acceptance = %+v, want the token and the start of mol-fix", in)
	}
	record, resolve := w.index("UPDATE tk-g1 --set-metadata gc.acceptance="), w.index("GATE-RESOLVE tk-g1 --reason "+answer)
	sling := w.index("SLING tk-anc --on mol-fix --title mol-fix accept:" + out.Token + " --rig gc-toolkit vars=")
	lift, clear := w.index("UPDATE tk-anc --remove-label hold:mayor"), w.index("UPDATE tk-anc --unset-metadata gc.recommendation")
	if record != 0 || resolve < record || sling < resolve || lift < sling || clear < lift {
		t.Errorf("order %v, want the record, the answer, the sling, the lift and the clear", w.lines())
	}
	anc := w.row("tk-anc")
	if w.recOn("tk-anc") != nil || slices.Contains(anc.Labels, "hold:mayor") ||
		!strings.Contains(anc.Notes, "Accept started mol-fix (acceptance "+out.Token+"): take it; the recommendation is cleared.") {
		t.Errorf("tk-anc = %+v, want the recommendation cleared, the hold lifted and the note", anc)
	}
	_, err = w.accept(AcceptRequest{})
	wantStop(t, err, 2, "tk-anc carries no recommendation")
	if n := len(w.rt.Slings()); n != 1 {
		t.Errorf("slings = %d, want one across two Accepts", n)
	}
}

// A recommendation with no formula is the operator's yes alone: Accept answers
// the question and clears the record, and starts nothing, lifts nothing and
// leaves the arm that carries the work on once the question is answered.
func TestAcceptOfARecommendationWithNoFormula(t *testing.T) {
	w := newWorld(t)
	w.put("tk-anc", func(b *fake.Bead) {
		b.Metadata["gc.dispatch_when_ready"] = "gc-toolkit/gc-toolkit.polecat"
		b.Metadata["gc.dispatch_when_ready_armed_at"] = "2026-12-16T05:00:00.000000000Z"
	})
	w.recommend(Recommendation{Sentence: "let the re-sling run once you answer", Question: "tk-g1", Act: Answer()})
	w.store.Put(fake.Bead{ID: "tk-other", Title: "another question", Status: "open", IssueType: "gate", AwaitType: "human", AwaitID: "other"})
	w.block("tk-anc", "tk-other")
	out, err := w.accept(AcceptRequest{})
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	if g := w.row("tk-g1"); g.Status != "closed" || g.CloseReason != "ruled: accepted: let the re-sling run once you answer accept:"+out.Token {
		t.Errorf("question = %+v, want the yes", g)
	}
	anc := w.row("tk-anc")
	if len(w.rt.Slings()) != 0 || !slices.Contains(anc.Labels, "hold:mayor") || anc.Metadata["gc.dispatch_when_ready"] == "" {
		t.Errorf("slings %v, tk-anc %+v; want nothing started, the hold and the arm kept", w.rt.Slings(), anc)
	}
	if w.recOn("tk-anc") != nil || !strings.Contains(anc.Notes, "Accept answered tk-g1 with the operator's yes") {
		t.Errorf("tk-anc = %+v, want the record cleared and the note", anc)
	}
	if _, err := w.accept(AcceptRequest{Bead: "tk-anc", Vars: nil}); code(t, err) != 2 {
		t.Errorf("a second Accept = %v, want no recommendation", err)
	}
}

// Accept takes a question a person was assigned, and refuses what it does not
// answer without writing anything.
func TestAcceptRefusesWhatItDoesNotAnswer(t *testing.T) {
	for _, tc := range []struct {
		name string
		prep func(*world)
		req  AcceptRequest
		code int
		want string
	}{
		{"no recommendation", func(w *world) { w.put("tk-anc", func(b *fake.Bead) { delete(b.Metadata, "gc.recommendation") }) },
			AcceptRequest{}, 2, "tk-anc carries no recommendation, so it is a question to discuss"},
		{"its question answered otherwise", func(w *world) {
			w.put("tk-g1", func(g *fake.Bead) { g.Status, g.CloseReason = "closed", "ruled: decline it" })
		}, AcceptRequest{}, 4, `its question tk-g1 was answered: "ruled: decline it", and that answer stands`},
		{"its question no longer holds the bead", func(w *world) { w.put("tk-anc", func(b *fake.Bead) { b.Edges = nil }) },
			AcceptRequest{}, 4, "its question tk-g1 no longer holds tk-anc"},
		{"its question holds another open bead", func(w *world) {
			w.store.Put(fake.Bead{ID: "tk-two", Status: "open", IssueType: "task", Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "tk-g1", Status: "open"}}})
		}, AcceptRequest{}, 4, "its question tk-g1 also holds tk-two"},
		{"another question beside it", func(w *world) {
			w.store.Put(fake.Bead{ID: "tk-rev", Title: "review it", Status: "open", IssueType: "gate", AwaitType: "human", AwaitID: "review"})
			w.block("tk-anc", "tk-rev")
		}, AcceptRequest{}, 4, "tk-anc still waits on tk-rev, and mol-fix starts only once nothing but its question holds it"},
		{"work it waits on", func(w *world) {
			w.store.Put(fake.Bead{ID: "tk-work", Title: "the fix it builds on", Status: "open", IssueType: "task"})
			w.block("tk-anc", "tk-work")
		}, AcceptRequest{}, 4, "tk-anc still waits on tk-work"},
		{"a route on the bead", func(w *world) {
			w.put("tk-anc", func(b *fake.Bead) { b.Metadata["gc.routed_to"] = "gc-toolkit/gc-toolkit.polecat" })
		},
			AcceptRequest{}, 4, "tk-anc is routed to gc-toolkit/gc-toolkit.polecat, so a yes would free it to that dispatch beside Accept's own start of mol-fix"},
		{"an arm on the bead", func(w *world) {
			w.put("tk-anc", func(b *fake.Bead) {
				b.Metadata["gc.dispatch_when_ready"] = "gc-toolkit/gc-toolkit.polecat"
				b.Metadata["gc.dispatch_when_ready_armed_at"] = "2026-12-16T05:00:00.000000000Z"
			})
		}, AcceptRequest{}, 4, "tk-anc is armed for gc-toolkit/gc-toolkit.polecat on its default formula"},
		{"a bead the store does not hold", func(w *world) {}, AcceptRequest{Bead: "tk-gone"}, 4, "bead not found: tk-gone"},
		{"a var with no key", func(w *world) {}, AcceptRequest{Vars: []string{"=x"}}, 2, "--var takes <key>=<value>"},
		{"a var for an answer", func(w *world) {
			w.recommend(Recommendation{Sentence: "answer it", Question: "tk-g1", Act: Answer()})
		}, AcceptRequest{Vars: []string{"a=1"}}, 2, "only answers the question, so a --var has nothing to reach"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			tc.prep(w)
			_, err := w.accept(tc.req)
			wantStop(t, err, tc.code, tc.want)
			if w.acted() {
				t.Errorf("a refusal acted: %v", w.lines())
			}
		})
	}
}

// A parent's wait keeps the formula from starting. While the question holds
// the bead, the store names only that wait, so Accept reads the parent's own,
// which holds the bead once the question is answered, and refuses before it
// answers anything.
func TestAcceptBesideAParentsWait(t *testing.T) {
	w := newWorld(t)
	w.store.Put(fake.Bead{ID: "tk-blk", Title: "the epic's input", Status: "open", IssueType: "task"})
	w.store.Put(fake.Bead{ID: "tk-epic", Title: "the epic", Status: "open", IssueType: "epic",
		Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "tk-blk", Status: "open"}}})
	w.tracked, w.parent["tk-anc"] = append(w.tracked, "tk-epic"), "tk-epic"
	w.put("tk-anc", func(b *fake.Bead) {
		b.Edges = append(b.Edges, gcbd.Edge{Type: gcbd.EdgeParentChild, ID: "tk-epic", Status: "open"})
	})
	_, err := w.accept(AcceptRequest{})
	wantStop(t, err, 4, "tk-anc still waits on tk-blk")
	if w.acted() {
		t.Errorf("a refusal acted: %v", w.lines())
	}

	// Once the question is answered another way and Accept's own answer
	// stands, the re-read before the sling finds the bead held through its
	// parent, and the question goes back on the board.
	w = newWorld(t)
	w.store.Put(fake.Bead{ID: "tk-blk", Title: "the epic's input", Status: "open", IssueType: "task"})
	w.store.Put(fake.Bead{ID: "tk-epic", Title: "the epic", Status: "open", IssueType: "epic"})
	w.tracked, w.parent["tk-anc"] = append(w.tracked, "tk-epic"), "tk-epic"
	w.put("tk-anc", func(b *fake.Bead) {
		b.Edges = append(b.Edges, gcbd.Edge{Type: gcbd.EdgeParentChild, ID: "tk-epic", Status: "open"})
	})
	w.store.BeforeResolve = func(id, reason string) error {
		w.block("tk-epic", "tk-blk")
		return nil
	}
	_, err = w.accept(AcceptRequest{})
	wantStop(t, err, 4, "tk-anc still waits on tk-blk, so mol-fix does not start ahead of it")
	if len(w.rt.Slings()) != 0 || w.row("tk-g1").Status != "open" {
		t.Errorf("slings %v, question %+v; want nothing started and the question open again", w.rt.Slings(), w.row("tk-g1"))
	}
}

// A parent in another store holds nothing here, as an edge into another store
// holds nothing, so its read is passed over and Accept starts the formula.
func TestAcceptBesideAParentInAnotherStore(t *testing.T) {
	w := newWorld(t)
	w.put("tk-anc", func(b *fake.Bead) {
		b.Edges = append(b.Edges, gcbd.Edge{Type: gcbd.EdgeParentChild, ID: "hq-epic", Status: "open"})
	})
	if _, err := w.accept(AcceptRequest{}); err != nil {
		t.Fatalf("Accept beside a parent in another store: %v", err)
	}
	if len(w.rt.Slings()) != 1 {
		t.Errorf("slings %v, want one", w.rt.Slings())
	}
}

// A question its asker assigned to someone is still the operator's to accept:
// the record is its asker's word that a yes settles it.
func TestAcceptTakesAnAssignedQuestion(t *testing.T) {
	w := newWorld(t)
	w.put("tk-g1", func(g *fake.Bead) { g.Assignee = "gc-toolkit.mechanik" })
	if _, err := w.accept(AcceptRequest{}); err != nil {
		t.Fatalf("Accept: %v", err)
	}
	if len(w.rt.Slings()) != 1 {
		t.Errorf("slings %v, want one", w.rt.Slings())
	}
}

// An open conversation that tracks the bead holds the merge of the pull
// request it anchors, which is no hold on the formula: a sitting's sign-off
// runs Accept before it closes its own conversation, and the board's Accept
// warns of a live sitting rather than wait for it.
func TestAcceptBesideAConversationsMergeHold(t *testing.T) {
	for _, tc := range []struct {
		name, own string
		warn      bool
	}{
		{"the sign-off of the conversation that holds it", "tk-conv", false},
		{"the board, while that sitting is live", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			w.store.Put(fake.Bead{ID: "tk-conv", Title: "the PR", Status: "in_progress", IssueType: "task", Assignee: "gc-toolkit/gc-toolkit.tk-conv",
				Edges: []gcbd.Edge{{Type: "tracks", ID: "tk-anc", Status: "open"}, {Type: "replies-to", ID: "tk-g1", Status: "open"}}})
			w.put("tk-anc", func(b *fake.Bead) { b.Metadata["merge_result"] = "pending" })
			w.block("tk-anc", "tk-conv")
			w.sessions = []gascity.Session{{ID: "s-1", Alias: "gc-toolkit/gc-toolkit.tk-conv"}}
			if _, err := w.accept(AcceptRequest{Conversation: tc.own}); err != nil {
				t.Fatalf("Accept: %v", err)
			}
			if len(w.rt.Slings()) != 1 {
				t.Errorf("slings %v, want the formula started beside the merge hold", w.rt.Slings())
			}
			warned := slices.ContainsFunc(w.said, func(s string) bool { return strings.Contains(s, "a live sitting holds conversation tk-conv") })
			if warned != tc.warn {
				t.Errorf("said %v; warned %v, want %v", w.said, warned, tc.warn)
			}
		})
	}

	// A conversation that tracks another bead is work like any other.
	w := newWorld(t)
	w.store.Put(fake.Bead{ID: "tk-conv", Title: "another subject", Status: "open", IssueType: "task", Assignee: "human",
		Edges: []gcbd.Edge{{Type: "tracks", ID: "tk-other", Status: "open"}}})
	w.store.Put(fake.Bead{ID: "tk-other", Status: "open", IssueType: "task"})
	w.block("tk-anc", "tk-conv")
	_, err := w.accept(AcceptRequest{})
	wantStop(t, err, 4, "tk-anc still waits on tk-conv")
}

func TestAcceptOfAStoreThatDoesNotAnswer(t *testing.T) {
	w := newWorld(t)
	w.store.FindErr = &gcbd.ReadError{Reason: "the store did not answer"}
	_, err := w.accept(AcceptRequest{})
	wantStop(t, err, 4, "could not verify tk-anc")
}

// A record the store refuses stops the acceptance before its answer, since a
// finish reads the input off the question.
func TestAcceptWhoseRecordIsRefusedAnswersNothing(t *testing.T) {
	w := newWorld(t)
	w.store.BeforeUpdate = func(id string, args []string) error {
		if id == "tk-g1" {
			return errors.New("bd refused")
		}
		return nil
	}
	_, err := w.accept(AcceptRequest{})
	wantStop(t, err, 4, "could not record acceptance")
	if len(w.store.Resolves()) != 0 || len(w.rt.Slings()) != 0 {
		t.Errorf("lines %v, want no answer and no sling", w.lines())
	}
}

// The first answer to reach the question stands: bd's resolve exits 0 on a gate
// already closed, so the read after it tells this answer from another's, and
// Accept starts nothing and reopens nothing.
func TestAcceptBesideAnAnswerThatReachedTheQuestionFirst(t *testing.T) {
	w := newWorld(t)
	w.store.BeforeResolve = func(id, reason string) error {
		g := w.row(id)
		g.Status, g.CloseReason = "closed", "ruled: the sitting decided otherwise"
		w.store.Put(g)
		return nil
	}
	_, err := w.accept(AcceptRequest{})
	wantStop(t, err, 4, `another answer reached tk-anc's question tk-g1 first: "ruled: the sitting decided otherwise"`)
	if len(w.rt.Slings()) != 0 || len(w.store.Reopens()) != 0 {
		t.Errorf("slings %v, reopens %v, want neither", w.rt.Slings(), w.store.Reopens())
	}
	if w.recOn("tk-anc") == nil {
		t.Errorf("the recommendation was cleared beside another answer")
	}
}

// Something that came to hold the bead between the live read and the sling
// keeps the formula from starting, and the question goes back on the board.
func TestAcceptBesideAHoldThatCameAfterItsRead(t *testing.T) {
	w := newWorld(t)
	w.store.BeforeResolve = func(id, reason string) error {
		w.store.Put(fake.Bead{ID: "tk-late", Title: "a late question", Status: "open", IssueType: "gate", AwaitType: "human", AwaitID: "late"})
		w.block("tk-anc", "tk-late")
		return nil
	}
	_, err := w.accept(AcceptRequest{})
	wantStop(t, err, 4, "tk-anc still waits on tk-late, so mol-fix does not start ahead of it. The question tk-g1 is open again")
	if len(w.rt.Slings()) != 0 {
		t.Errorf("slung %v ahead of the late hold", w.rt.Slings())
	}
	if g := w.row("tk-g1"); g.Status != "open" || len(w.store.Reopens()) != 1 {
		t.Errorf("question = %+v, reopens %v; want it open again", g, w.store.Reopens())
	}
}

// askLate files the question tk-late on tk-anc and records a recommendation
// for it with no formula, as an asker that files and recommends while an
// Accept runs does.
func (w *world) askLate() {
	w.store.Put(fake.Bead{ID: "tk-late", Title: "a late question", Status: "open", IssueType: "gate", AwaitType: "human", AwaitID: "late"})
	w.block("tk-anc", "tk-late")
	if _, err := w.r.Record(RecordRequest{Bead: "tk-anc", Question: "tk-late", Sentence: "answer the late question", Act: Answer()}); err != nil {
		w.t.Errorf("Record: %v", err)
	}
}

// A question filed between the live read and the sling holds the bead even
// when its asker records a recommendation for it: the read before the sling
// asks what holds the bead besides the question this Accept answered, not the
// question the bead's record names by then. So the formula does not start,
// the question goes back on the board, and the later recommendation stays for
// its own question.
func TestAcceptBesideAQuestionRecommendedAfterItsRead(t *testing.T) {
	w := newWorld(t)
	w.store.BeforeResolve = func(id, reason string) error {
		w.askLate()
		return nil
	}
	_, err := w.accept(AcceptRequest{})
	wantStop(t, err, 4, "tk-anc still waits on tk-late, so mol-fix does not start ahead of it. The question tk-g1 is open again")
	if len(w.rt.Slings()) != 0 || w.row("tk-g1").Status != "open" || !slices.Contains(w.row("tk-anc").Labels, "hold:mayor") {
		t.Errorf("slings %v, tk-g1 %s, labels %v; want nothing started, tk-g1 open again and the hold kept", w.rt.Slings(), w.row("tk-g1").Status, w.row("tk-anc").Labels)
	}
	if rec := w.recOn("tk-anc"); rec == nil || rec.Question != "tk-late" {
		t.Errorf("tk-anc records %+v, want tk-late's recommendation kept", rec)
	}
}

// A recommendation recorded for another question while an Accept runs is that
// question's: the clear removes only the recommendation this Accept took, so
// the later one stays, and the note says so.
func TestAcceptLeavesARecommendationRecordedAfterItsRead(t *testing.T) {
	w := newWorld(t)
	w.recommend(Recommendation{Sentence: "answer it", Question: "tk-g1", Act: Answer()})
	w.store.BeforeResolve = func(id, reason string) error {
		w.askLate()
		return nil
	}
	out, err := w.accept(AcceptRequest{})
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	if g := w.row("tk-g1"); g.Status != "closed" || g.CloseReason != acceptAnswer("answer it", out.Token) {
		t.Errorf("tk-g1 = %+v, want it answered with the operator's yes", g)
	}
	if rec := w.recOn("tk-anc"); rec == nil || rec.Question != "tk-late" {
		t.Errorf("tk-anc records %+v, want tk-late's recommendation kept", rec)
	}
	if notes := w.row("tk-anc").Notes; !strings.Contains(notes, "the recommendation recorded since, for the question tk-late, stays.") {
		t.Errorf("notes %q, want them to say tk-late's recommendation stays", notes)
	}
}

// The sling carries the recommendation's vars, each var the caller settled in
// the place of the recommendation's var of that key, and the question records
// what the sling carried.
func TestAcceptCarriesItsVars(t *testing.T) {
	w := newWorld(t)
	w.recommend(Recommendation{Sentence: fixSentence, Question: "tk-g1", Act: Start("mol-fix", "design_gated=true", "k=a b=c")})
	out, err := w.accept(AcceptRequest{Vars: []string{"design_gated=false", "x=1"}})
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	want := []string{"design_gated=false", "k=a b=c", "x=1"}
	if s := w.rt.Slings(); len(s) != 1 || !slices.Equal(s[0].Vars, want) {
		t.Errorf("slings = %+v, want the vars %v", s, want)
	}
	if in := w.acceptanceOn("tk-g1"); in.Token != out.Token || !slices.Equal(in.Act.Vars, want) {
		t.Errorf("gc.acceptance = %+v, want the vars under the token", in)
	}
}

func TestAcceptFinishesAnAcceptanceLeftUnfinished(t *testing.T) {
	w := newWorld(t)
	w.stopAfterAnswer(token, Start("mol-fix", "design_gated=false"))
	out, err := w.accept(AcceptRequest{})
	if err != nil || out.Token != token || !out.Finished || out.Root != "" {
		t.Fatalf("Accept = %+v, %v; want the acceptance finished under its token", out, err)
	}
	if s := w.rt.Slings(); len(s) != 1 || s[0].Title != "mol-fix accept:"+token || !slices.Equal(s[0].Vars, []string{"design_gated=false"}) {
		t.Errorf("slings = %+v, want one sling under the token with the recorded vars", s)
	}
	if len(w.store.Resolves()) != 0 {
		t.Errorf("a finish answered the question again: %v", w.store.Resolves())
	}
	if a := w.row("tk-anc"); w.recOn("tk-anc") != nil || slices.Contains(a.Labels, "hold:mayor") {
		t.Errorf("tk-anc = %+v, want the recommendation cleared and the hold lifted", a)
	}
}

// A finish whose sling poured already lifts the hold and clears the record and
// starts nothing, whatever holds the bead by then: the checks that guard a
// start do not guard its finish.
func TestAcceptFinishesWithoutASecondPour(t *testing.T) {
	w := newWorld(t)
	w.stopAfterAnswer(token, Start("mol-fix"))
	w.store.Put(fake.Bead{ID: "tk-root", Title: "mol-fix accept:" + token, Status: "closed", IssueType: "molecule"})
	w.store.Put(fake.Bead{ID: "tk-rev", Title: "a later question", Status: "open", IssueType: "gate", AwaitType: "human", AwaitID: "review"})
	w.block("tk-anc", "tk-rev")
	w.put("tk-anc", func(b *fake.Bead) { b.Metadata["gc.routed_to"] = "gc-toolkit/gc-toolkit.polecat" })
	out, err := w.accept(AcceptRequest{Vars: []string{"x=1"}})
	if err != nil || out.Root != "tk-root" {
		t.Fatalf("Accept = %+v, %v; want the earlier pour found", out, err)
	}
	if len(w.rt.Slings()) != 0 {
		t.Errorf("slung %v beside a root that carries the token", w.rt.Slings())
	}
	if a := w.row("tk-anc"); w.recOn("tk-anc") != nil || slices.Contains(a.Labels, "hold:mayor") {
		t.Errorf("tk-anc = %+v, want the record cleared and the hold lifted", a)
	}
	if !slices.ContainsFunc(w.said, func(s string) bool { return strings.Contains(s, "keeps the vars it was poured with") }) {
		t.Errorf("said %v, want a word that the --var does not reach the poured root", w.said)
	}
}

// An acceptance with no formula that stopped before its clear is finished by
// the clear alone.
func TestAcceptFinishesAYesThatNamesNoFormula(t *testing.T) {
	w := newWorld(t)
	w.recommend(Recommendation{Sentence: fixSentence, Question: "tk-g1", Act: Answer()})
	w.stopAfterAnswer(token, Answer())
	out, err := w.accept(AcceptRequest{})
	if err != nil || !out.Finished {
		t.Fatalf("Accept = %+v, %v; want the acceptance finished", out, err)
	}
	if len(w.rt.Slings()) != 0 || w.recOn("tk-anc") != nil || len(w.store.Resolves()) != 0 {
		t.Errorf("slings %v, resolves %v; want only the clear", w.rt.Slings(), w.store.Resolves())
	}
}

// A root a gate-typed pour titled with the token counts, which a listing that
// leaves gates out would miss.
func TestAcceptFindsAGateTypedRoot(t *testing.T) {
	w := newWorld(t)
	w.stopAfterAnswer(token, Start("mol-fix"))
	w.store.Put(fake.Bead{ID: "tk-root", Title: "mol-fix accept:" + token, Status: "open", IssueType: "gate"})
	if out, err := w.accept(AcceptRequest{}); err != nil || out.Root != "tk-root" {
		t.Fatalf("Accept = %+v, %v; want the gate-typed root found", out, err)
	}
	for _, q := range w.store.Finds() {
		if q.TitleContains != "" && q.Listed {
			t.Errorf("the token search %+v reads only what bd lists unasked, which leaves gates out", q)
		}
	}
}

func TestAcceptFinishRefusals(t *testing.T) {
	for _, tc := range []struct {
		name   string
		prep   func(*world)
		vars   []string
		want   string
		reopen bool
	}{
		{"vars that differ from the acceptance's", func(w *world) { w.stopAfterAnswer(token, Start("mol-fix", "a=1")) },
			[]string{"a=2"}, "was accepted with --var a=1, and this run was given --var a=2", false},
		{"no recorded input", func(w *world) {
			w.stopAfterAnswer(token, Start("mol-fix"))
			w.put("tk-g1", func(g *fake.Bead) { g.Metadata = nil })
		}, nil, "records no input for acceptance " + token, false},
		{"a hold that came after the stop", func(w *world) {
			w.stopAfterAnswer(token, Start("mol-fix"))
			w.store.Put(fake.Bead{ID: "tk-late", Title: "late", Status: "open", IssueType: "gate", AwaitType: "human", AwaitID: "late"})
			w.block("tk-anc", "tk-late")
		}, nil, "tk-anc still waits on tk-late", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			tc.prep(w)
			_, err := w.accept(AcceptRequest{Vars: tc.vars})
			wantStop(t, err, 4, tc.want)
			if len(w.rt.Slings()) != 0 {
				t.Errorf("slung %v", w.rt.Slings())
			}
			if reopened := w.row("tk-g1").Status == "open"; reopened != tc.reopen {
				t.Errorf("question open = %v, want %v", reopened, tc.reopen)
			}
		})
	}
}

// A root under the token that Gas City stamped as failed, open or closed, is an
// attempt that failed and no start, so the finish slings again. Any other root
// is the start, one Gas City still fences among them, so the finish records it
// and slings nothing.
func TestAcceptFinishReadsARootByItsFailureStamp(t *testing.T) {
	for _, tc := range []struct {
		name   string
		root   fake.Bead
		slings int
	}{
		{"an open root that failed part way", fake.Bead{Status: "open", IssueType: "molecule", Metadata: map[string]string{"molecule_failed": "true"}}, 1},
		{"a closed root that failed part way", fake.Bead{Status: "closed", IssueType: "molecule", Metadata: map[string]string{"molecule_failed": "true"}}, 1},
		{"an open root still fenced", fake.Bead{Status: "open", IssueType: "gate", Metadata: map[string]string{"gc.instantiating": "true"}}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			w.stopAfterAnswer(token, Start("mol-fix"))
			root := tc.root
			root.ID, root.Title = "tk-root", "mol-fix accept:"+token
			w.store.Put(root)
			out, err := w.accept(AcceptRequest{})
			if err != nil || len(w.rt.Slings()) != tc.slings {
				t.Fatalf("Accept = %+v, %v, slings %v; want %d sling(s)", out, err, w.rt.Slings(), tc.slings)
			}
			if wantRoot := map[int]string{0: "tk-root", 1: ""}[tc.slings]; out.Root != wantRoot {
				t.Errorf("root = %q, want %q", out.Root, wantRoot)
			}
			if w.recOn("tk-anc") != nil {
				t.Errorf("the recommendation was not cleared")
			}
		})
	}
}

// A sling can fail after its pour committed, and that pour runs, so the
// token's root decides whether the start landed.
func TestAcceptReadsTheTokenRootAfterAFailedSling(t *testing.T) {
	for _, tc := range []struct {
		name   string
		code   int
		pour   *fake.Bead
		exit   int
		want   string
		reopen bool
	}{
		{"a pour that committed", 1, &fake.Bead{ID: "tk-root", Status: "open", IssueType: "molecule"}, 0, "", false},
		{"a pour still fenced", 1, &fake.Bead{ID: "tk-root", Status: "open", IssueType: "gate",
			Metadata: map[string]string{"gc.instantiating": "true"}}, 0, "", false},
		{"no pour", 1, nil, 1, "landed no pour under acceptance", true},
		{"a pour that failed part way", 1, &fake.Bead{ID: "tk-root", Status: "open", IssueType: "molecule",
			Metadata: map[string]string{"molecule_failed": "true"}}, 1, "landed no pour under acceptance", true},
		{"Gas City's launch lock", 3, nil, 1, "which Gas City's launch lock refused to start twice", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			w.slingCode, w.pour = tc.code, tc.pour
			_, err := w.accept(AcceptRequest{})
			if tc.exit == 0 {
				if err != nil {
					t.Fatalf("Accept: %v", err)
				}
				if w.recOn("tk-anc") != nil {
					t.Errorf("the recommendation was not cleared")
				}
				return
			}
			wantStop(t, err, tc.exit, tc.want)
			if got := w.row("tk-g1").Status == "open"; got != tc.reopen {
				t.Errorf("question open = %v, want %v", got, tc.reopen)
			}
			if w.recOn("tk-anc") == nil {
				t.Errorf("the recommendation was cleared though nothing started")
			}
		})
	}
}

// A stop after the sling leaves the hold on and the record in place, and the
// next Accept finishes the lift and the clear without a second start.
func TestAcceptStoppedAfterItsSlingIsFinishedWithoutASecondOne(t *testing.T) {
	w := newWorld(t)
	w.pour = &fake.Bead{ID: "tk-root", Status: "open", IssueType: "molecule"}
	w.store.BeforeUpdate = func(id string, args []string) error {
		if id == "tk-anc" && slices.Contains(args, "--remove-label") {
			return errors.New("bd refused")
		}
		return nil
	}
	_, err := w.accept(AcceptRequest{})
	wantStop(t, err, 4, "the write that lifts its hold:mayor did not land")
	if !slices.Contains(w.row("tk-anc").Labels, "hold:mayor") || w.recOn("tk-anc") == nil {
		t.Fatalf("a stopped Accept lifted the hold or cleared the record")
	}
	w.store.BeforeUpdate = nil
	out, err := w.accept(AcceptRequest{})
	if err != nil || out.Root != "tk-root" || len(w.rt.Slings()) != 1 || slices.Contains(w.row("tk-anc").Labels, "hold:mayor") {
		t.Fatalf("finish = %+v, %v, slings %v; want the lift and the clear with one sling in all", out, err, w.rt.Slings())
	}
}

// Every Accept on a bead runs under its acceptance lock, and one that finds
// the lock held refuses and writes nothing.
func TestAcceptRefusesWhileAnotherHoldsTheLock(t *testing.T) {
	w := newWorld(t)
	release, _, err := w.r.acceptLock("tk-anc")
	if err != nil || release == nil {
		t.Fatalf("acceptLock = %v", err)
	}
	_, err = w.accept(AcceptRequest{})
	wantStop(t, err, 4, "another Accept on tk-anc holds its acceptance lock (pid ")
	if len(w.lines()) != 0 {
		t.Errorf("a refused Accept acted: %v", w.lines())
	}
	release()
	if _, err := w.accept(AcceptRequest{}); err != nil {
		t.Fatalf("Accept once the lock is released: %v", err)
	}
}

// Two Accepts at once on one bead start its formula once: the second finds the
// first one's lock while it slings.
func TestAcceptRacingAnotherStartsOnce(t *testing.T) {
	w := newWorld(t)
	var second error
	first := w.rt.OnSling
	w.rt.OnSling = func(s gascity.Sling) gascity.SlingResult {
		_, second = w.accept(AcceptRequest{})
		return first(s)
	}
	if _, err := w.accept(AcceptRequest{}); err != nil {
		t.Fatalf("first Accept: %v", err)
	}
	wantStop(t, second, 4, "holds its acceptance lock")
	if n := len(w.rt.Slings()); n != 1 {
		t.Errorf("slings = %d, want one", n)
	}
}

func TestAcceptWithNoCityRoot(t *testing.T) {
	w := newWorld(t)
	w.rt.RootErr = errors.New("no city root is named")
	_, err := w.accept(AcceptRequest{})
	wantStop(t, err, 3, "cannot take tk-anc's acceptance lock")
}

// A live sitting that holds a conversation replying to the recommendation's
// question is warned of, and Accept answers the question anyway. The
// conversation the call names is the caller's own and is not.
func TestAcceptWarnsOfALiveSitting(t *testing.T) {
	for _, tc := range []struct {
		name, own string
		warn      bool
	}{
		{"another sitting's", "", true},
		{"the caller's own", "tk-conv", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			w.store.Put(fake.Bead{ID: "tk-conv", Status: "in_progress", IssueType: "task", Assignee: "gc-toolkit/gc-toolkit.tk-conv",
				Edges: []gcbd.Edge{{Type: "tracks", ID: "tk-other", Status: "open"}, {Type: "replies-to", ID: "tk-g1", Status: "open"}}})
			w.store.Put(fake.Bead{ID: "tk-other", Status: "open", IssueType: "task"})
			w.sessions = []gascity.Session{{ID: "s-1", Alias: "gc-toolkit/gc-toolkit.tk-conv"}}
			if _, err := w.accept(AcceptRequest{Conversation: tc.own}); err != nil {
				t.Fatalf("Accept: %v", err)
			}
			warned := slices.ContainsFunc(w.said, func(s string) bool { return strings.Contains(s, "a live sitting holds conversation tk-conv") })
			if warned != tc.warn {
				t.Errorf("said %v; warned %v, want %v", w.said, warned, tc.warn)
			}
		})
	}
}

// Subject names the bead an acceptance is about, and the question the call
// names when it names one.
func TestAcceptSubject(t *testing.T) {
	for _, tc := range []struct {
		name, ref, want, question, stop string
		prep                            func(*world)
	}{
		{"a bead", "tk-anc", "tk-anc", "", "", nil},
		{"the recommendation's question", "tk-g1", "tk-anc", "tk-g1", "", nil},
		{"a question several beads wait on", "tk-g1", "", "", "gate tk-g1 holds 2 open beads (tk-anc tk-two), so a yes would free each of them", func(w *world) {
			w.store.Put(fake.Bead{ID: "tk-two", Status: "open", IssueType: "task", Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "tk-g1"}}})
		}},
		{"a question nothing waits on", "tk-g1", "", "", "nothing waits on gate tk-g1", func(w *world) {
			w.put("tk-anc", func(b *fake.Bead) { b.Status = "closed" })
		}},
		{"an answered question whose closed bead's recommendation names it", "tk-g1", "tk-anc", "tk-g1", "", func(w *world) {
			w.put("tk-g1", func(g *fake.Bead) { g.Status = "closed" })
			w.put("tk-anc", func(b *fake.Bead) { b.Status = "closed" })
		}},
		{"an answered question whose closed bead carries no recommendation", "tk-g1", "", "", "nothing waits on gate tk-g1 (it was about tk-anc, now closed)", func(w *world) {
			w.put("tk-g1", func(g *fake.Bead) { g.Status = "closed" })
			w.put("tk-anc", func(b *fake.Bead) { b.Status = "closed"; delete(b.Metadata, "gc.recommendation") })
		}},
		{"a conversation", "tk-conv", "tk-anc", "", "", func(w *world) {
			w.store.Put(fake.Bead{ID: "tk-conv", Status: "open", IssueType: "task", Assignee: "human",
				Edges: []gcbd.Edge{{Type: "tracks", ID: "tk-anc", Status: "open"}}})
		}},
		{"a closed bead names itself, not the bead its disposition names", "tk-old", "tk-old", "", "", func(w *world) {
			w.store.Put(fake.Bead{ID: "tk-old", Status: "closed", IssueType: "task",
				Edges: []gcbd.Edge{{Type: "duplicates", ID: "tk-new", Status: "open"}}})
			w.store.Put(fake.Bead{ID: "tk-new", Status: "open", IssueType: "task"})
		}},
		{"a bead the store does not hold", "tk-gone", "", "", "bead not found: tk-gone", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			if tc.prep != nil {
				tc.prep(w)
			}
			got, question, err := w.r.Subject(tc.ref)
			if tc.stop != "" {
				wantStop(t, err, 4, tc.stop)
				return
			}
			if err != nil || got != tc.want || question != tc.question {
				t.Fatalf("Subject(%s) = %q, %q, %v; want %q, %q", tc.ref, got, question, err, tc.want, tc.question)
			}
		})
	}
}

// An Accept that names a question takes only a recommendation recorded for
// that question. One recorded for another question on the bead between the
// board's read and the click, here a sentence alone, which Accept would
// otherwise take while the question the click named is still open, is refused
// before any write: neither question is answered and nothing starts. The dry
// run says the same.
func TestAcceptTakesOnlyTheRecommendationOfTheQuestionItNames(t *testing.T) {
	w := newWorld(t)
	w.store.Put(fake.Bead{ID: "tk-g2", Title: "another question", Status: "open", IssueType: "gate", AwaitType: "human", AwaitID: "another-key"})
	w.block("tk-anc", "tk-g2")
	if _, err := w.r.Record(RecordRequest{Bead: "tk-anc", Question: "tk-g2", Sentence: "answer the second question", Act: Answer()}); err != nil {
		t.Fatalf("Record: %v", err)
	}
	recorded := len(w.store.Writes())
	bead, question, err := w.r.Subject("tk-g1")
	if err != nil || bead != "tk-anc" || question != "tk-g1" {
		t.Fatalf("Subject(tk-g1) = %q, %q, %v", bead, question, err)
	}
	s, err := Read(w.r.Ledger, bead)
	if err != nil {
		t.Fatal(err)
	}
	if o, _ := s.Offer(bead); !o.Takes || o.Recommendation.Question != "tk-g2" {
		t.Fatalf("Offer = %+v, want tk-g2's recommendation taken by a call that names the bead", o)
	}
	if o, _ := s.Offer(bead); o.For(question).Takes || !strings.Contains(o.For(question).Refused, "answers the question tk-g2, not tk-g1") {
		t.Errorf("Offer.For(tk-g1) = %+v, want it refused for answering tk-g2", o.For(question))
	}
	_, err = w.accept(AcceptRequest{Bead: bead, Question: question})
	wantStop(t, err, 4, "its recommendation answers the question tk-g2, not tk-g1")
	if len(w.store.Writes()) != recorded || len(w.store.Resolves()) != 0 || len(w.rt.Slings()) != 0 {
		t.Errorf("the refusal acted: %v", w.lines())
	}
	if w.row("tk-g1").Status != "open" || w.row("tk-g2").Status != "open" || w.recOn("tk-anc").Question != "tk-g2" {
		t.Errorf("tk-g1 %s, tk-g2 %s, recommendation %+v; want both open and tk-g2's recommendation kept", w.row("tk-g1").Status, w.row("tk-g2").Status, w.recOn("tk-anc"))
	}
	if _, err := w.accept(AcceptRequest{Bead: bead, Question: "tk-g2"}); err != nil || w.row("tk-g2").Status != "closed" || w.row("tk-g1").Status != "open" {
		t.Errorf("Accept naming tk-g2 = %v; tk-g2 %s, tk-g1 %s, want tk-g2 answered alone", err, w.row("tk-g2").Status, w.row("tk-g1").Status)
	}
}

// A question several open beads wait on is refused when the call names the
// bead too, since its answer would free each of them while the formula starts
// on one.
func TestAcceptOfAQuestionSeveralBeadsWaitOn(t *testing.T) {
	w := newWorld(t)
	w.store.Put(fake.Bead{ID: "tk-two", Status: "open", IssueType: "task", Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "tk-g1", Status: "open"}}})
	_, err := w.accept(AcceptRequest{})
	wantStop(t, err, 4, "its question tk-g1 also holds tk-two")
	if w.acted() {
		t.Errorf("a refusal acted: %v", w.lines())
	}
}

func TestIsPRReference(t *testing.T) {
	for ref, want := range map[string]bool{"1563": true, "https://github.com/o/r/pull/12": true, "tk-anc": false, "12a": false} {
		if got := IsPRReference(ref); got != want {
			t.Errorf("IsPRReference(%q) = %v, want %v", ref, got, want)
		}
	}
}
