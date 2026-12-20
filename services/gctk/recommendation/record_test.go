package recommendation

import (
	"reflect"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
)

// Record writes the recommendation in one write, which replaces the one the
// bead carried, and the record reads back as written.
func TestRecordWritesOneRecordThatReplacesTheLast(t *testing.T) {
	w := newWorld(t)
	want := Recommendation{Sentence: "run the design convoy, gated", Formula: "mol-gated", Vars: []string{"design_gated=true"}, Gate: "tk-g1"}
	got, err := w.r.Record(RecordRequest{Bead: "tk-anc", Gate: " tk-g1 ", Sentence: " run the design convoy, gated ", Formula: "mol-gated", Vars: []string{"design_gated=true"}})
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Record = %+v, %v; want %+v", got, err, want)
	}
	if writes := w.store.Writes(); len(writes) != 1 || writes[0].ID != "tk-anc" {
		t.Errorf("writes %+v, want one on tk-anc", writes)
	}
	if rec := w.recOn("tk-anc"); rec == nil || !reflect.DeepEqual(*rec, want) {
		t.Errorf("tk-anc records %+v, want %+v", rec, want)
	}

	// A question that holds work which goes on once it is answered takes the
	// sentence alone, even on an armed bead.
	w = newWorld(t)
	w.put("tk-anc", func(b *fake.Bead) {
		b.Metadata["gc.dispatch_when_ready"] = "gc-toolkit/gc-toolkit.polecat"
		b.Metadata["gc.dispatch_when_ready_armed_at"] = "2026-12-16T05:00:00.000000000Z"
	})
	if _, err := w.r.Record(RecordRequest{Bead: "tk-anc", Gate: "tk-g1", Sentence: "let the re-sling run once you answer"}); err != nil {
		t.Fatalf("Record of the sentence alone on an armed bead: %v", err)
	}
	if rec := w.recOn("tk-anc"); rec == nil || rec.Formula != "" {
		t.Errorf("tk-anc records %+v, want the sentence alone", rec)
	}
}

// gctk bead recommend records under the bead's acceptance lock, so it refuses
// with nothing written while an Accept, a placement or a first reaction holds
// it, and records once the lock is free.
func TestRecordLockedWaitsForTheAcceptanceLock(t *testing.T) {
	w := newWorld(t)
	unlock, holder, err := LockBead(w.r.Runtime, "tk-anc")
	if err != nil || unlock == nil {
		t.Fatalf("LockBead = %v, %q; want the lock", err, holder)
	}
	req := RecordRequest{Bead: "tk-anc", Gate: "tk-g1", Sentence: "run the design convoy", Formula: "mol-gated", Vars: []string{"design_gated=true"}}
	if _, err := w.r.RecordLocked(req); err == nil || !strings.Contains(err.Error(), "holds its acceptance lock") {
		t.Fatalf("RecordLocked while the lock is held = %v; want it refused, naming the lock", err)
	}
	if writes := w.store.Writes(); len(writes) != 0 {
		t.Errorf("a refused record wrote %+v", writes)
	}
	unlock()
	if _, err := w.r.RecordLocked(req); err != nil {
		t.Fatalf("RecordLocked once the lock is free: %v", err)
	}
	if rec := w.recOn("tk-anc"); rec == nil || rec.Formula != "mol-gated" {
		t.Errorf("tk-anc records %+v, want the recommendation", rec)
	}
}

func TestRecordRefusals(t *testing.T) {
	long := strings.Repeat("x", SentenceLimit+1)
	for _, tc := range []struct {
		name string
		prep func(*world)
		req  RecordRequest
		code int
		want string
	}{
		{"no bead", nil, RecordRequest{Gate: "tk-g1", Sentence: "s"}, 2, "recommend needs <bead>"},
		{"no question", nil, RecordRequest{Bead: "tk-anc", Sentence: "s"}, 2, "--gate names the question"},
		{"no sentence", nil, RecordRequest{Bead: "tk-anc", Gate: "tk-g1", Sentence: " "}, 2, "--sentence says what the operator's yes does, and it is empty"},
		{"a sentence of two lines", nil, RecordRequest{Bead: "tk-anc", Gate: "tk-g1", Sentence: "one\ntwo"}, 2, "--sentence is one line"},
		{"a sentence past the limit", nil, RecordRequest{Bead: "tk-anc", Gate: "tk-g1", Sentence: long}, 2, "--sentence is at most 140 characters"},
		{"a var with no formula", nil, RecordRequest{Bead: "tk-anc", Gate: "tk-g1", Sentence: "s", Vars: []string{"a=1"}}, 2, "no --formula is given"},
		{"a var with no key", nil, RecordRequest{Bead: "tk-anc", Gate: "tk-g1", Sentence: "s", Formula: "mol-fix", Vars: []string{"=1"}}, 2, "--var takes <key>=<value>"},
		{"a key given twice", nil, RecordRequest{Bead: "tk-anc", Gate: "tk-g1", Sentence: "s", Formula: "mol-fix", Vars: []string{"x=old1", "k=v", "x=old2"}}, 2,
			`--var gives x twice, as "x=old1" and "x=old2", and a recommendation holds one value for each var`},
		{"a bead the store does not hold", nil, RecordRequest{Bead: "tk-gone", Gate: "tk-g1", Sentence: "s"}, 4, "bead not found: tk-gone"},
		{"a closed bead", func(w *world) { w.put("tk-anc", func(b *fake.Bead) { b.Status = "closed" }) },
			RecordRequest{Bead: "tk-anc", Gate: "tk-g1", Sentence: "s"}, 4, "tk-anc is closed"},
		{"a question the store does not hold", nil, RecordRequest{Bead: "tk-anc", Gate: "tk-gq", Sentence: "s"}, 4, "question not found: tk-gq"},
		{"no human gate", func(w *world) { w.put("tk-g1", func(g *fake.Bead) { g.AwaitType = "timer" }) },
			RecordRequest{Bead: "tk-anc", Gate: "tk-g1", Sentence: "s"}, 4, "tk-g1 is no human gate"},
		{"an answered question", func(w *world) { w.put("tk-g1", func(g *fake.Bead) { g.Status, g.CloseReason = "closed", "ruled: no" }) },
			RecordRequest{Bead: "tk-anc", Gate: "tk-g1", Sentence: "s"}, 4, `the question tk-g1 is answered already ("ruled: no")`},
		{"a question that does not hold the bead", func(w *world) { w.put("tk-anc", func(b *fake.Bead) { b.Edges = nil }) },
			RecordRequest{Bead: "tk-anc", Gate: "tk-g1", Sentence: "s"}, 4, "the question tk-g1 does not hold tk-anc"},
		{"a question that holds another open bead", func(w *world) {
			w.store.Put(fake.Bead{ID: "tk-two", Status: "open", IssueType: "task", Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "tk-g1", Status: "open"}}})
		}, RecordRequest{Bead: "tk-anc", Gate: "tk-g1", Sentence: "s"}, 4, "the question tk-g1 also holds tk-two"},
		{"a formula the city does not resolve", nil, RecordRequest{Bead: "tk-anc", Gate: "tk-g1", Sentence: "s", Formula: "mol-typo"}, 4, "the formula mol-typo does not resolve"},
		{"a var the formula requires", nil, RecordRequest{Bead: "tk-anc", Gate: "tk-g1", Sentence: "s", Formula: "mol-gated"}, 2, "the formula mol-gated requires design_gated"},
		{"a formula on a routed bead", func(w *world) {
			w.put("tk-anc", func(b *fake.Bead) { b.Metadata["gc.routed_to"] = "gc-toolkit/gc-toolkit.polecat" })
		},
			RecordRequest{Bead: "tk-anc", Gate: "tk-g1", Sentence: "s", Formula: "mol-fix"}, 4, "tk-anc is routed to gc-toolkit/gc-toolkit.polecat, so the question's answer would free it"},
		{"a formula on an armed bead", func(w *world) {
			w.put("tk-anc", func(b *fake.Bead) {
				b.Metadata["gc.dispatch_when_ready"] = "gc-toolkit/gc-toolkit.polecat"
				b.Metadata["gc.dispatch_when_ready_args"] = `["--on","mol-polecat-work"]`
				b.Metadata["gc.dispatch_when_ready_armed_at"] = "2026-12-16T05:00:00.000000000Z"
			})
		}, RecordRequest{Bead: "tk-anc", Gate: "tk-g1", Sentence: "s", Formula: "mol-fix"}, 4, "tk-anc is armed for gc-toolkit/gc-toolkit.polecat on mol-polecat-work"},
		{"a formula on a bead armed for a hand-off", func(w *world) {
			w.put("tk-anc", func(b *fake.Bead) {
				b.Metadata["gc.dispatch_when_ready"] = "gc-toolkit.mechanik"
				b.Metadata["gc.dispatch_when_ready_args"] = `["--no-formula"]`
				b.Metadata["gc.dispatch_when_ready_armed_at"] = "2026-12-16T05:00:00.000000000Z"
			})
		}, RecordRequest{Bead: "tk-anc", Gate: "tk-g1", Sentence: "s", Formula: "mol-fix"}, 4, "tk-anc is armed to be handed to gc-toolkit.mechanik"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			if tc.prep != nil {
				tc.prep(w)
			}
			_, err := w.r.Record(tc.req)
			wantStop(t, err, tc.code, tc.want)
			if len(w.store.Writes()) != 0 {
				t.Errorf("a refusal wrote %+v", w.store.Writes())
			}
		})
	}
}

// What a yes to a recommendation with no formula lets go on is read from the
// bead: the formula its arm starts, the pool its route sends it to, the agent
// it is assigned to, the merge of the pull request it anchors, or nothing.
func TestOfferSaysWhatAYesLetsGoOn(t *testing.T) {
	for _, tc := range []struct {
		name string
		meta map[string]string
		who  string
		want string
	}{
		{"an arm", map[string]string{"gc.dispatch_when_ready": "gc-toolkit/gc-toolkit.polecat", "gc.dispatch_when_ready_args": `["--on","mol-polecat-work"]`,
			"gc.dispatch_when_ready_armed_at": "2026-12-16T05:00:00.000000000Z"}, "", "its arm starts mol-polecat-work through gc-toolkit/gc-toolkit.polecat"},
		{"a hand-off's arm", map[string]string{"gc.dispatch_when_ready": "gc-toolkit.mechanik", "gc.dispatch_when_ready_args": `["--no-formula"]`,
			"gc.dispatch_when_ready_armed_at": "2026-12-16T05:00:00.000000000Z"}, "", "its arm hands it to gc-toolkit.mechanik"},
		{"a route", map[string]string{"gc.routed_to": "gc-toolkit/gc-toolkit.polecat"}, "", "its route sends it to gc-toolkit/gc-toolkit.polecat"},
		{"an assignee", nil, "gc-toolkit.mechanik", "it goes to gc-toolkit.mechanik, its assignee"},
		{"an open pull request's anchor", map[string]string{"merge_result": "pending", "pr_url": "https://github.com/o/r/pull/12"}, "", "the merge of https://github.com/o/r/pull/12 goes on"},
		{"nothing", nil, "", "nothing starts"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			w.put("tk-anc", func(b *fake.Bead) {
				for k, v := range tc.meta {
					b.Metadata[k] = v
				}
				b.Assignee = tc.who
			})
			w.recommend(Recommendation{Sentence: "answer it", Gate: "tk-g1"})
			s, err := Read(w.r.Ledger, "tk-anc")
			if err != nil {
				t.Fatal(err)
			}
			o, err := s.Offer("tk-anc")
			if err != nil || !o.Takes || o.LetsGoOn != tc.want {
				t.Errorf("Offer = %+v, %v; want it taken, letting go on %q", o, err, tc.want)
			}
		})
	}
}

// The questions a caller answers before it runs Accept, as a sitting's
// sign-off answers the ones its ruling answers, do not count as holding the
// bead in the read it makes first.
func TestOfferLeavesOutTheQuestionsTheCallerAnswers(t *testing.T) {
	w := newWorld(t)
	w.store.Put(fake.Bead{ID: "tk-hold", Title: "the sitting's question", Status: "open", IssueType: "gate", AwaitType: "human", AwaitID: "conversation.tk-conv"})
	w.block("tk-anc", "tk-hold")
	s, err := Read(w.r.Ledger, "tk-anc")
	if err != nil {
		t.Fatal(err)
	}
	if o, _ := s.Offer("tk-anc"); o.Takes || !reflectEqual(o.Holding, []string{"tk-hold"}) {
		t.Errorf("Offer = %+v, want it refused for tk-hold", o)
	}
	if o, _ := s.Offer("tk-anc", "tk-hold"); !o.Takes || len(o.Holding) != 0 {
		t.Errorf("Offer answering tk-hold = %+v, want it taken", o)
	}
}

func reflectEqual(a, b []string) bool { return reflect.DeepEqual(a, b) }
