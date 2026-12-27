package recommendation

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// A record decodes through its act's definition, and every other layout is
// refused: a record with no act, a field other than sentence, question and
// act, an act no definition holds, a key the act does not take, and a key it
// requires that is missing. A record in the layout from before acts were named
// is refused with them.
func TestOfRefusesARecordItsActsDoNotDefine(t *testing.T) {
	for _, tc := range []struct{ name, raw, want string }{
		{"the layout before acts", `{"sentence":"s","formula":"mol-fix","gate":"tk-g1"}`, "names no act"},
		{"no act", `{"sentence":"s","question":"tk-g1"}`, "names no act"},
		{"a field it does not take", `{"sentence":"s","question":"tk-g1","act":{"name":"answer"},"gate":"tk-g1"}`, `carries "gate"`},
		{"an act with no name", `{"sentence":"s","question":"tk-g1","act":{}}`, "its act names no act"},
		{"an act no definition holds", `{"sentence":"s","question":"tk-g1","act":{"name":"stand-down"}}`, `its act "stand-down" is none of the acts`},
		{"a key the act does not take", `{"sentence":"s","question":"tk-g1","act":{"name":"answer","formula":"mol-fix"}}`, `the act answer takes no key "formula"`},
		{"a key the act requires, missing", `{"sentence":"s","question":"tk-g1","act":{"name":"start","vars":["a=1"]}}`, `the act start lacks its key "formula"`},
		{"a close with no digest", `{"sentence":"s","question":"tk-g1","act":{"name":"close","kind":"duplicate","successor":"tk-b2"}}`, `the act close lacks its key "digest"`},
		{"no question", `{"sentence":"s","act":{"name":"answer"}}`, "names no question"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			w.put("tk-anc", func(b *fake.Bead) { b.Metadata["gc.recommendation"] = tc.raw })
			rows, err := w.r.Ledger.Find(ledger.ByID("tk-anc").WithClosed())
			if err != nil || len(rows) != 1 {
				t.Fatalf("could not read tk-anc: %v", err)
			}
			if rec, err := Of(rows[0]); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Of = %+v, %v; want it refused, naming %q", rec, err, tc.want)
			}
			_, err = w.accept(AcceptRequest{})
			wantStop(t, err, 4, "could not verify tk-anc")
			if w.acted() {
				t.Errorf("Accept of a refused record acted: %v", w.lines())
			}
		})
	}
}

// Each act's record reads back as it was written, carrying only its own keys.
func TestEachActsRecordReadsBack(t *testing.T) {
	for _, tc := range []struct {
		act  Act
		want string
	}{
		{Answer(), `{"name":"answer"}`},
		{Start("mol-fix"), `{"name":"start","formula":"mol-fix"}`},
		{Start("mol-fix", "a=1", "b=2"), `{"name":"start","formula":"mol-fix","vars":["a=1","b=2"]}`},
		{digested(Close("duplicate", "tk-b2")), `{"name":"close","kind":"duplicate","successor":"tk-b2","digest":"d1"}`},
		{digested(Close("not-needed", "")), `{"name":"close","kind":"not-needed","digest":"d1"}`},
	} {
		t.Run(tc.act.Name, func(t *testing.T) {
			rec := Recommendation{Sentence: "s", Question: "tk-g1", Act: tc.act}
			raw, err := json.Marshal(rec)
			if err != nil {
				t.Fatal(err)
			}
			if want := `{"sentence":"s","question":"tk-g1","act":` + tc.want + `}`; string(raw) != want {
				t.Errorf("record = %s, want %s", raw, want)
			}
			var back Recommendation
			if err := json.Unmarshal(raw, &back); err != nil || !reflect.DeepEqual(back, rec) {
				t.Errorf("read back %+v, %v; want %+v", back, err, rec)
			}
		})
	}
}

func digested(a Act) Act { a.Digest = "d1"; return a }

// An acceptance from before acts were named records no act, so a finish of it
// refuses and names the reopen and the Accept that take it again, and makes
// nothing.
func TestAcceptFinishRefusesAnAcceptanceWithNoAct(t *testing.T) {
	w := newWorld(t)
	w.stopAfterAnswer(token, Start("mol-fix"))
	w.put("tk-g1", func(g *fake.Bead) {
		g.Metadata = map[string]string{"gc.acceptance": `{"token":"` + token + `","formula":"mol-fix","vars":[]}`}
	})
	_, err := w.accept(AcceptRequest{})
	wantStop(t, err, 4, "records no input for acceptance "+token+", so the act it was accepted with cannot be told")
	if !strings.Contains(err.Error(), "gc bd reopen tk-g1 && gctk bead accept tk-g1") {
		t.Errorf("refusal %q names no reopen and Accept", err)
	}
	if w.acted() {
		t.Errorf("a refused finish acted: %v", w.lines())
	}
}

// A finish reads the act from the acceptance the question records, never from
// the recommendation: a start's acceptance is finished as a start even when
// the bead's record reads as an answer.
func TestAcceptFinishReadsTheActFromTheAcceptance(t *testing.T) {
	w := newWorld(t)
	w.recommend(Recommendation{Sentence: fixSentence, Question: "tk-g1", Act: Answer()})
	w.stopAfterAnswer(token, Start("mol-fix", "x=1"))
	out, err := w.accept(AcceptRequest{})
	if err != nil || !out.Finished || !reflect.DeepEqual(out.Act, Start("mol-fix", "x=1")) {
		t.Fatalf("Accept = %+v, %v; want the start the acceptance records, finished", out, err)
	}
	if s := w.rt.Slings(); len(s) != 1 || s[0].Formula != "mol-fix" || !reflect.DeepEqual(s[0].Vars, []string{"x=1"}) {
		t.Errorf("slings %+v, want the acceptance's start of mol-fix with its var", s)
	}
}

// The offer says what a yes does, as the act's definition words it, and
// whether the yes carries the bead on.
func TestOfferAsksTheActWhatAYesDoes(t *testing.T) {
	for _, tc := range []struct {
		name      string
		act       Act
		afterYes  string
		carriesOn bool
	}{
		{"an answer", Answer(), "nothing starts", false},
		{"a start", Start("mol-fix"), "starts mol-fix on tk-anc", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(t)
			w.recommend(Recommendation{Sentence: "s", Question: "tk-g1", Act: tc.act})
			s, err := Read(w.r.Ledger, "tk-anc")
			if err != nil {
				t.Fatal(err)
			}
			o, err := s.Offer("tk-anc")
			if err != nil || !o.Takes || o.AfterYes != tc.afterYes || o.CarriesOn != tc.carriesOn {
				t.Fatalf("Offer = %+v, %v; want it taken, after the yes %q, carrying on %v", o, err, tc.afterYes, tc.carriesOn)
			}
			raw, _ := json.Marshal(o)
			if !strings.Contains(string(raw), `"carries_on":`) {
				t.Errorf("offer %s carries no carries_on, which a reader takes as an offer it could not read", raw)
			}
		})
	}
}

// An act is built from its name and the flags an asker gave, and the build
// refuses, before anything is read, no name, a name no definition holds, a
// flag the act does not take and a key it requires that no flag gives.
func TestActFrom(t *testing.T) {
	for _, tc := range []struct {
		name  string
		act   string
		given map[string][]string
		want  Act
		stop  string
	}{
		{"an answer", "answer", nil, Answer(), ""},
		{"a start", "start", map[string][]string{"formula": {"mol-fix"}, "var": {"a=1", "b=2"}}, Start("mol-fix", "a=1", "b=2"), ""},
		{"a close", "close", map[string][]string{"kind": {"duplicate"}, "successor": {"tk-b2"}}, Close("duplicate", "tk-b2"), ""},
		{"a close as not needed, of the question", "close", map[string][]string{"kind": {"not-needed"}}, Close("not-needed", ""), ""},
		{"no act", " ", nil, Act{}, "--act names the act the operator's yes makes, and it is empty: one of answer, start, close"},
		{"an act no definition holds", "stand-down", nil, Act{}, "--act stand-down is none of the acts: answer, start, close"},
		{"a flag the act does not take", "answer", map[string][]string{"formula": {"mol-fix"}}, Act{}, "--act answer takes no flag, not --formula"},
		{"a var on an answer", "answer", map[string][]string{"var": {"a=1"}}, Act{}, "--act answer takes no flag, not --var"},
		{"a start with no formula", "start", map[string][]string{"var": {"a=1"}}, Act{}, "--act start needs --formula <name>"},
		{"a malformed var", "start", map[string][]string{"formula": {"mol-fix"}, "var": {"=1"}}, Act{}, "--var takes <key>=<value>"},
		{"a close with no kind", "close", map[string][]string{"successor": {"tk-b2"}}, Act{}, "--act close needs --kind <kind>"},
		{"a kind the writer does not make", "close", map[string][]string{"kind": {"stood-down"}}, Act{}, `--kind "stood-down" is none of the kinds bead-rehome.sh closes a bead as: re-homed, folded, fixed-upstream, duplicate or not-needed`},
		{"a duplicate of no bead", "close", map[string][]string{"kind": {"duplicate"}}, Act{}, "--act close --kind duplicate needs --successor <bead>"},
		{"a successor that is no bead", "close", map[string][]string{"kind": {"folded"}, "successor": {"tk b2"}}, Act{}, `--successor "tk b2" is no bead id`},
		{"a formula on a close", "close", map[string][]string{"kind": {"duplicate"}, "successor": {"tk-b2"}, "formula": {"mol-fix"}}, Act{}, "--act close takes --kind and --successor, not --formula"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ActFrom(tc.act, tc.given)
			if tc.stop != "" {
				wantStop(t, err, 2, tc.stop)
				return
			}
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ActFrom = %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
}

// The help's table is built from the definitions: every act, with each flag
// its keys are recorded with, when to record it and what a yes does.
func TestActsAreTheDefinitions(t *testing.T) {
	var names []string
	for _, h := range Acts() {
		names = append(names, h.Name)
		def, ok := definitionOf(h.Name)
		if !ok || h.When != def.when() || h.Yes != def.yes() || h.When == "" || h.Yes == "" {
			t.Errorf("act %+v does not give its definition's when and yes", h)
		}
	}
	if !reflect.DeepEqual(names, ActNames()) {
		t.Errorf("acts %v, want %v", names, ActNames())
	}
	start := Acts()[1]
	if want := []string{"--formula <name>, required", "--var <key>=<value>, repeatable"}; !reflect.DeepEqual(start.Flags, want) {
		t.Errorf("start's flags %v, want %v", start.Flags, want)
	}
	if close, want := Acts()[2], []string{"--kind <kind>, required", "--successor <bead>"}; !reflect.DeepEqual(close.Flags, want) {
		t.Errorf("close's flags %v, want %v: its digest is the command's, with no flag", close.Flags, want)
	}
	var flags []string
	for _, f := range ActFlags() {
		flags = append(flags, f.Name)
	}
	if want := []string{"formula", "var", "kind", "successor"}; !reflect.DeepEqual(flags, want) {
		t.Errorf("flags %v, want %v", flags, want)
	}
}
