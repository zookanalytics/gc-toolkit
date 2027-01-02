package recommendation

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
)

// Record writes the recommendation in one write, which replaces the one the
// bead carried, and the record reads back as written.
func TestRecordWritesOneRecordThatReplacesTheLast(t *testing.T) {
	w := newWorld(t)
	want := Recommendation{Sentence: "run the design convoy, gated", Question: "tk-g1", Act: Start("mol-gated", "design_gated=true")}
	got, err := w.r.Record(RecordRequest{Bead: "tk-anc", Question: " tk-g1 ", Sentence: " run the design convoy, gated ", Act: Start("mol-gated", "design_gated=true")})
	if err != nil || !reflect.DeepEqual(got.Recommendation, want) || got.AfterYes != "starts mol-gated on tk-anc" {
		t.Fatalf("Record = %+v, %v; want %+v", got, err, want)
	}
	if writes := w.store.Writes(); len(writes) != 1 || writes[0].ID != "tk-anc" {
		t.Errorf("writes %+v, want one on tk-anc", writes)
	}
	if rec := w.recOn("tk-anc"); rec == nil || !reflect.DeepEqual(*rec, want) {
		t.Errorf("tk-anc records %+v, want %+v", rec, want)
	}

	// A question that holds work which goes on once it is answered takes an
	// answer, even on an armed bead.
	w = newWorld(t)
	w.put("tk-anc", func(b *fake.Bead) {
		b.Metadata["gc.dispatch_when_ready"] = "gc-toolkit/gc-toolkit.polecat"
		b.Metadata["gc.dispatch_when_ready_armed_at"] = "2026-12-16T05:00:00.000000000Z"
	})
	got, err = w.r.Record(RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "let the re-sling run once you answer", Act: Answer()})
	if err != nil || got.AfterYes != "its arm starts its default formula through gc-toolkit/gc-toolkit.polecat" {
		t.Fatalf("Record of an answer on an armed bead = %+v, %v; want it recorded, saying what the arm lets go on", got, err)
	}
	if rec := w.recOn("tk-anc"); rec == nil || !reflect.DeepEqual(rec.Act, Answer()) {
		t.Errorf("tk-anc records %+v, want an answer", rec)
	}
}

// A start is recorded only on a rig's bead, since Accept's sling names no
// target agent and gc sling takes the target from the rig whose prefix the
// bead carries. On a bead in the city's own store it is refused with nothing
// written, and the refusal names the answer and the close, which both record
// on that bead. On a rig's bead it records, and its Accept slings under that
// rig.
func TestRecordAStartOnlyOnARigsBead(t *testing.T) {
	cityStore := func(w *world) {
		w.rt.RigList = []gascity.Rig{{Name: "town", Path: "/town", Prefix: "tk", HQ: true}}
	}
	for _, tc := range []struct {
		name string
		act  Act
	}{
		{"an answer", Answer()},
		{"a close", Close("duplicate", "tk-b2")},
	} {
		t.Run(tc.name+" on a city-store bead records", func(t *testing.T) {
			w := closeWorld(t, &rehome{})
			cityStore(w)
			if _, err := w.r.Record(RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: tc.act}); err != nil {
				t.Fatalf("Record of %+v on a city-store bead = %v; want it recorded", tc.act, err)
			}
			if rec := w.recOn("tk-anc"); rec == nil || rec.Act.Name != tc.act.Name {
				t.Errorf("tk-anc records %+v, want the %s", rec, tc.act.Name)
			}
		})
	}

	t.Run("a start on a city-store bead is refused", func(t *testing.T) {
		w := closeWorld(t, &rehome{})
		cityStore(w)
		_, err := w.r.Record(RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: Start("mol-fix")})
		wantStop(t, err, 4, "tk-anc is in the city's own store")
		if !strings.Contains(err.Error(), "Record --act answer or --act close instead. Nothing recorded") {
			t.Errorf("refusal %q names no answer or close to record instead", err)
		}
		if writes := w.store.Writes(); len(writes) != 0 {
			t.Errorf("a refused start wrote %+v", writes)
		}
		if rec := w.recOn("tk-anc"); rec != nil {
			t.Errorf("tk-anc records %+v after a refused start, want nothing", rec)
		}
	})

	t.Run("a start on a rig's bead records and its Accept slings under the rig", func(t *testing.T) {
		w := newWorld(t)
		w.put("tk-anc", func(b *fake.Bead) { delete(b.Metadata, "gc.recommendation") })
		if _, err := w.r.Record(RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: fixSentence, Act: Start("mol-fix")}); err != nil {
			t.Fatalf("Record of a start on a rig's bead = %v; want it recorded", err)
		}
		out, err := w.accept(AcceptRequest{Reason: "take it"})
		if err != nil {
			t.Fatalf("Accept: %v", err)
		}
		if w.index("SLING tk-anc --on mol-fix --title mol-fix accept:"+out.Token+" --rig gc-toolkit vars=") < 0 {
			t.Errorf("log %v, want the start slung under gc-toolkit", w.lines())
		}
	})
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
	req := RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "run the design convoy", Act: Start("mol-gated", "design_gated=true")}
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
	if rec := w.recOn("tk-anc"); rec == nil || rec.Act.Formula != "mol-gated" {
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
		{"no bead", nil, RecordRequest{Question: "tk-g1", Sentence: "s", Act: Answer()}, 2, "recommend needs <bead>"},
		{"no question", nil, RecordRequest{Bead: "tk-anc", Sentence: "s", Act: Answer()}, 2, "--gate names the question"},
		{"no sentence", nil, RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: " ", Act: Answer()}, 2, "--sentence says what the operator's yes does, and it is empty"},
		{"a sentence of two lines", nil, RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "one\ntwo", Act: Answer()}, 2, "--sentence is one line"},
		{"a sentence past the limit", nil, RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: long, Act: Answer()}, 2, "--sentence is at most 140 characters"},
		{"no act", nil, RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s"}, 2, `the act "" is none of the acts: answer, start`},
		{"an act no definition holds", nil, RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: Act{Name: "stand-down"}}, 2, `the act "stand-down" is none of the acts`},
		{"a start with no formula", nil, RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: Act{Name: "start", Vars: []string{"a=1"}}}, 2, "--act start needs --formula <name>"},
		{"a var with no key", nil, RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: Start("mol-fix", "=1")}, 2, "--var takes <key>=<value>"},
		{"a key given twice", nil, RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: Start("mol-fix", "x=old1", "k=v", "x=old2")}, 2,
			`--var gives x twice, as "x=old1" and "x=old2", and a recommendation holds one value for each var`},
		{"a bead the store does not hold", nil, RecordRequest{Bead: "tk-gone", Question: "tk-g1", Sentence: "s", Act: Answer()}, 4, "bead not found: tk-gone"},
		{"a closed bead", func(w *world) { w.put("tk-anc", func(b *fake.Bead) { b.Status = "closed" }) },
			RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: Answer()}, 4, "tk-anc is closed"},
		{"a question the store does not hold", nil, RecordRequest{Bead: "tk-anc", Question: "tk-gq", Sentence: "s", Act: Answer()}, 4, "question not found: tk-gq"},
		{"no human gate", func(w *world) { w.put("tk-g1", func(g *fake.Bead) { g.AwaitType = "timer" }) },
			RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: Answer()}, 4, "tk-g1 is no human gate"},
		{"an answered question", func(w *world) { w.put("tk-g1", func(g *fake.Bead) { g.Status, g.CloseReason = "closed", "ruled: no" }) },
			RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: Answer()}, 4, `the question tk-g1 is answered already ("ruled: no")`},
		{"a question that does not hold the bead", func(w *world) { w.put("tk-anc", func(b *fake.Bead) { b.Edges = nil }) },
			RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: Answer()}, 4, "the question tk-g1 does not hold tk-anc"},
		{"a question that holds another open bead", func(w *world) {
			w.store.Put(fake.Bead{ID: "tk-two", Status: "open", IssueType: "task", Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "tk-g1", Status: "open"}}})
		}, RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: Answer()}, 4, "the question tk-g1 also holds tk-two"},
		{"a start on a bead no rig's prefix begins", func(w *world) { w.rt.RigList = w.rt.RigList[:1] },
			RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: Start("mol-fix")}, 4, "tk-anc carries no prefix of a rig the city names"},
		{"a start when the rigs do not read", func(w *world) { w.rt.RigsErr = errors.New("gc rig list timed out") },
			RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: Start("mol-fix")}, 4, "the city's rigs did not read (gc rig list timed out)"},
		{"a formula the city does not resolve", nil, RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: Start("mol-typo")}, 4, "the formula mol-typo does not resolve"},
		{"a var the formula requires", nil, RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: Start("mol-gated")}, 2, "the formula mol-gated requires design_gated"},
		{"a formula on a routed bead", func(w *world) {
			w.put("tk-anc", func(b *fake.Bead) { b.Metadata["gc.routed_to"] = "gc-toolkit/gc-toolkit.polecat" })
		},
			RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: Start("mol-fix")}, 4, "tk-anc is routed to gc-toolkit/gc-toolkit.polecat, so the question's answer would free it"},
		{"a formula on an armed bead", func(w *world) {
			w.put("tk-anc", func(b *fake.Bead) {
				b.Metadata["gc.dispatch_when_ready"] = "gc-toolkit/gc-toolkit.polecat"
				b.Metadata["gc.dispatch_when_ready_args"] = `["--on","mol-polecat-work"]`
				b.Metadata["gc.dispatch_when_ready_armed_at"] = "2026-12-16T05:00:00.000000000Z"
			})
		}, RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: Start("mol-fix")}, 4, "tk-anc is armed for gc-toolkit/gc-toolkit.polecat on mol-polecat-work"},
		{"a formula on a bead armed for a hand-off", func(w *world) {
			w.put("tk-anc", func(b *fake.Bead) {
				b.Metadata["gc.dispatch_when_ready"] = "gc-toolkit.mechanik"
				b.Metadata["gc.dispatch_when_ready_args"] = `["--no-formula"]`
				b.Metadata["gc.dispatch_when_ready_armed_at"] = "2026-12-16T05:00:00.000000000Z"
			})
		}, RecordRequest{Bead: "tk-anc", Question: "tk-g1", Sentence: "s", Act: Start("mol-fix")}, 4, "tk-anc is armed to be handed to gc-toolkit.mechanik"},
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

// What a yes to an answer does is read from the bead, as what the bead's own
// wait lets go on: the formula its arm starts, the pool its route sends it to,
// the agent it is assigned to, the merge of the pull request it anchors, or
// nothing. An answer leaves the bead's next step to that wait.
func TestOfferSaysWhatAYesToAnAnswerLetsGoOn(t *testing.T) {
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
			w.recommend(Recommendation{Sentence: "answer it", Question: "tk-g1", Act: Answer()})
			s, err := Read(w.r.Ledger, "tk-anc")
			if err != nil {
				t.Fatal(err)
			}
			o, err := s.Offer("tk-anc")
			if err != nil || !o.Takes || o.AfterYes != tc.want || o.CarriesOn {
				t.Errorf("Offer = %+v, %v; want it taken, letting go on %q, and not carrying the bead on", o, err, tc.want)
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
