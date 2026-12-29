package reaction

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/recommendation"
)

// The ruling exit files the human gate itself, under the key first-reaction
// with no quiet window: its message is the question, its title first, then the
// run that filed it. The reason lands in the subject's notes before the gate,
// and the exit then releases the subject held on the gate; a call by hand
// names no run, and a gate that did not file fails the exit before the release.
func TestRulingFilesItsGateThenReleases(t *testing.T) {
	w := newWorld(t)
	code, out, err := w.dispose("tk-sub", "--disposition", "ruling", "--reason", "the trade-off is the operator's",
		"--takeaway", "needs a ruling: which default", "--question", question, "--run", root)
	wantCode(t, code, 0, err, "(RUL) a ruling exit")
	gates := w.lines("GATE ")
	if len(gates) != 1 || !strings.HasPrefix(gates[0], "GATE --subject tk-sub --key first-reaction --message "+question+"\n\n") ||
		strings.Contains(gates[0], "--quiet-window") {
		t.Fatalf("(RULKEY) the gate calls were %q", gates)
	}
	if !strings.Contains(gates[0], "\n\nFiled by a first reaction on tk-sub (ruling, run "+root+"), which waits on it.") {
		t.Errorf("(RULRUN) the gate's message was %q", gates[0])
	}
	if strings.Contains(gates[0], "the trade-off is the operator's") || strings.Contains(gates[0], "needs a ruling") {
		t.Errorf("(RULTEXT) the gate's message carries the reason or the headline, which are not the question: %q", gates[0])
	}
	if g, _ := w.store.Row("tk-gate1"); g.Title != "The nightly check fails on every run" {
		t.Errorf("(RULTEXT) the gate's title is %q, want the question's title", g.Title)
	}
	w.has("UPDATE tk-sub --append-notes ## Why this exit (first reaction, ruling, run "+root+", 2026-11-16T12:00:00Z)\nthe trade-off is the operator's", "(RULREASON) the reason is on the subject's notes")
	w.before("## Why this exit", "GATE --subject", "(RULREASON) before the gate is filed")
	w.has("TAKEAWAY tk-sub needs a ruling: which default --by proactive --release --waiting-on tk-gate1", "(RUL) the subject is released, held on the gate")
	w.hasnt("--route", "(RUL) not routed")
	w.hasnt("--no-wait", "(RUL) and never called settled")
	w.hasnt("CREATE", "(RUL) and files nothing else")
	if out != "tk-sub disposed as ruling (tk-gate1)" {
		t.Errorf("(RUL) the exit reported %q", out)
	}
	w.before("GATE --subject", "TAKEAWAY", "(RULORDER) the gate before the release")

	w = newWorld(t)
	_, _, err = w.dispose("tk-sub", "--disposition", "ruling", "--reason", "the trade-off is the operator's", "--takeaway", "needs a ruling: which default", "--question", question)
	if err != nil || !strings.Contains(w.lines("GATE ")[0], "Filed by a first reaction on tk-sub (ruling), which waits on it.") {
		t.Errorf("(RULRUN) a ruling by hand named a run, or failed: %v %q", err, w.lines("GATE "))
	}
	w.has("## Why this exit (first reaction, ruling, 2026-11-16T12:00:00Z)", "(RULRUN) and its reason's heading names none")

	w = newWorld(t)
	w.gateFails = true
	code, _, err = w.dispose("tk-sub", "--disposition", "ruling", "--reason", "r", "--takeaway", "t", "--question", question, "--run", root)
	wantCode(t, code, 4, err, "(RULGATE) a gate that did not file")
	w.hasnt("TAKEAWAY", "(RULGATE) the subject is not released onto a gate that does not exist")
	errHas(t, err, "re-run this command", "(RULGATE) the failure names the retry")

	w = newWorld(t)
	w.store.BeforeUpdate = func(id string, args []string) error {
		if strings.Contains(strings.Join(args, " "), "## Why this exit") {
			return errors.New("Error updating: the store refused it")
		}
		return nil
	}
	code, _, err = w.dispose("tk-sub", "--disposition", "ruling", "--reason", "r", "--takeaway", "t", "--question", question, "--run", root)
	wantCode(t, code, 4, err, "(RULREASON) a reason the store refuses")
	w.hasnt("GATE ", "(RULREASON) files no gate whose reason is on no record")
	errHas(t, err, "no gate was filed", "(RULREASON) saying so")

	for name, c := range map[string]struct{ takeaway, question, says string }{
		"a takeaway over 140 characters":            {strings.Repeat("needs a ruling ", 12), question, "--takeaway is"},
		"no question":                               {"t", "", "ruling needs --question"},
		"a question's title over 140 characters":    {"t", strings.Repeat("the check fails ", 10) + "\n\nA yes deletes it.", "--question's title"},
		"a question that holds only its title":      {"t", "The nightly check fails on every run", "holds only its title"},
		"a question whose body is only blank lines": {"t", "The nightly check fails on every run\n\n \n", "holds only its title"},
	} {
		w = newWorld(t)
		code, _, err = w.dispose("tk-sub", "--disposition", "ruling", "--reason", "r", "--takeaway", c.takeaway, "--question", c.question, "--run", root)
		wantCode(t, code, 2, err, "(RULCAP) "+name)
		errHas(t, err, c.says, "(RULCAP) "+name+" is named")
		if len(w.log) != 0 {
			t.Errorf("(RULCAP) %s read or wrote %q", name, w.log)
		}
	}

	w = newWorld(t)
	w.subject(func(b *fake.Bead) { b.Metadata = map[string]string{"gc.origin": "operator"} })
	for _, exit := range [][]string{
		{"--disposition", "actionable", "--route", "gc-toolkit/gc-toolkit.polecat"},
		{"--disposition", "blocked", "--waiting-on", "tk-blk1"},
		{"--disposition", "ruling", "--question", question},
	} {
		code, _, err := w.dispose(append([]string{"tk-sub", "--reason", "r", "--takeaway", "t", "--run", root}, exit...)...)
		wantCode(t, code, 0, err, "(ORIGIN) an operator-origin subject takes "+exit[1])
	}
}

// supersededGate puts on the subject a gate under key, at status, of issue
// type typ, that asks an older reaction's question.
func supersededGate(w *world, status, key, typ string) {
	w.store.Put(fake.Bead{ID: "tk-gate0", Title: "an older reaction asked this", Description: "an older reaction asked this",
		Status: status, IssueType: typ, AwaitType: "human", AwaitID: key})
	w.subject(func(b *fake.Bead) {
		b.Edges = append(b.Edges, gcbd.Edge{Type: gcbd.EdgeBlocks, ID: "tk-gate0", Status: status})
	})
}

// Which gates still ask is the one rule of a human gate: under this key, a gate,
// at any status but closed, in any case. A superseded reaction's gate the rule
// reads as open is withdrawn before the exit files its own, and a read of the
// gates that does not answer stops the exit with no gate withdrawn or filed.
func TestASupersededGateIsWithdrawnFirst(t *testing.T) {
	for _, status := range []string{"open", "pinned", "in_progress"} {
		w := newWorld(t)
		supersededGate(w, status, "first-reaction", "gate")
		code, _, err := w.dispose("tk-sub", "--disposition", "ruling", "--reason", "r", "--takeaway", "needs a ruling: which default", "--question", question, "--run", root)
		wantCode(t, code, 0, err, "(RULRULE) a ruling beside a gate at "+status)
		w.has("GATE --retract --subject tk-sub --key first-reaction", "(RULRULE) a superseded gate at "+status+" is withdrawn")
		w.before("GATE --retract", "GATE --subject tk-sub --key first-reaction --message", "(RULRULE) before the exit files its own")
	}
	for _, c := range []struct{ status, key, typ string }{
		{"closed", "first-reaction", "gate"}, {"CLOSED", "first-reaction", "gate"}, {"Closed", "first-reaction", "gate"},
		{"open", "another-key", "gate"}, {"open", "first-reaction", "task"},
	} {
		w := newWorld(t)
		supersededGate(w, c.status, c.key, c.typ)
		code, _, err := w.dispose("tk-sub", "--disposition", "ruling", "--reason", "r", "--takeaway", "needs a ruling: which default", "--question", question, "--run", root)
		wantCode(t, code, 0, err, "(RULRULE) a ruling beside "+c.typ+" "+c.key+" at "+c.status)
		w.hasnt("--retract", "(RULRULE) "+c.typ+" "+c.key+" at "+c.status+" asks nothing, so nothing is withdrawn")
	}

	w := newWorld(t)
	reads := 0
	w.store.OnFind = func(q gcbd.Query) {
		if !slices.Equal(q.IDs, []string{"tk-sub"}) {
			return
		}
		if reads++; reads == 2 {
			w.store.FindErr = errors.New("gc bd list exited 1: fake refusal")
		}
	}
	code, _, err := w.dispose("tk-sub", "--disposition", "ruling", "--reason", "r", "--takeaway", "needs a ruling: which default", "--question", question, "--run", root)
	wantCode(t, code, 4, err, "(RULREAD) a gate read the store refuses")
	errHas(t, err, "could not read the human gates of tk-sub", "(RULREAD) saying so")
	w.hasnt("GATE ", "(RULREAD) neither withdrawing nor filing a gate")
}

// The recommend exit files the same gate, whose message is the question and
// names the formula, and records its recommendation only once the gate is
// filed: the question's Accept line as the sentence, its formula, and the gate
// as its question. It needs a formula Gas City resolves and an Accept line of
// one line the board shows, and the ruling exit takes neither.
func TestRecommendRecordsItsRecommendationAfterTheGate(t *testing.T) {
	w := newWorld(t)
	code, _, err := w.dispose("tk-sub", "--disposition", "recommend", "--reason", "retire the PR, supersede its anchor — operator authority",
		"--takeaway", "Accept: retire the PR and supersede its anchor", "--question", question,
		"--sentence", "Retire the PR and\nsupersede its anchor.", "--recommended-formula", "mol-x", "--run", root)
	wantCode(t, code, 0, err, "(RECO) a recommend exit")
	gate := w.lines("GATE ")[0]
	if !strings.HasPrefix(gate, "GATE --subject tk-sub --key first-reaction --message "+question+"\n\nFiled by a first reaction on tk-sub (recommend, run "+root+"), which waits on it.") ||
		!strings.Contains(gate, "It recommends mol-x, the formula Accept runs on tk-sub.") {
		t.Errorf("(RECO) the gate was %q", gate)
	}
	w.has("--waiting-on tk-gate1", "(RECO) the gate holds the subject")
	w.before("## Why this exit (first reaction, recommend, run "+root+", ", "GATE --subject", "(RECO) the reason lands before the gate")
	w.before("GATE --subject", "gc.recommendation=", "(RECO) the recommendation lands once the gate is filed")
	w.before("GATE --subject", "TAKEAWAY", "(RECO) the gate before the release")
	want := recommendation.Recommendation{Sentence: "Retire the PR and supersede its anchor.", Question: "tk-gate1", Act: recommendation.Start("mol-x")}
	if got := recOf(t, w, "tk-sub"); got == nil || !reflect.DeepEqual(*got, want) {
		t.Errorf("(RECO) the subject records %+v, want %+v", got, want)
	}
	w.has("TAKEAWAY tk-sub Accept: retire the PR and supersede its anchor --by proactive", "(RECO) the takeaway is the subject's headline alone")

	w = newWorld(t)
	code, _, err = w.dispose("tk-sub", "--disposition", "recommend", "--reason", "operator authority", "--takeaway", "t", "--question", question, "--sentence", "s", "--run", root)
	wantCode(t, code, 2, err, "(RECO) recommend with no formula")
	errHas(t, err, "is --disposition ruling", "(RECO) naming ruling as the flagless exit")
	for name, c := range map[string]struct{ sentence, says string }{
		"recommend with no Accept line":      {"", "recommend needs --sentence"},
		"an Accept line of only space":       {" \n ", "recommend needs --sentence"},
		"an Accept line over 140 characters": {strings.Repeat("retire it ", 15), "--sentence is 149 characters"},
	} {
		w = newWorld(t)
		code, _, err = w.dispose("tk-sub", "--disposition", "recommend", "--reason", "r", "--takeaway", "t", "--question", question, "--sentence", c.sentence, "--recommended-formula", "mol-x", "--run", root)
		wantCode(t, code, 2, err, "(RECOLINE) "+name)
		errHas(t, err, c.says, "(RECOLINE) "+name+" is named")
		if len(w.log) != 0 {
			t.Errorf("(RECOLINE) %s read or wrote %q", name, w.log)
		}
	}
	w = newWorld(t)
	code, _, err = w.dispose("tk-sub", "--disposition", "ruling", "--reason", "r", "--takeaway", "t", "--question", question, "--sentence", "s", "--run", root)
	wantCode(t, code, 2, err, "(RECOLINE) a ruling refuses --sentence")
	errHas(t, err, "belongs to the recommend exit", "(RECOLINE) pointing at the exit that carries an Accept line")
	for _, exit := range [][]string{
		{"--disposition", "actionable"},
		{"--disposition", "close"},
		{"--disposition", "blocked", "--waiting-on", "tk-blk1"},
	} {
		w := newWorld(t)
		code, _, err := w.dispose(append([]string{"tk-sub", "--reason", "r", "--takeaway", "t", "--question", question, "--run", root}, exit...)...)
		wantCode(t, code, 2, err, "(RECOLINE) "+exit[1]+" refuses --question")
		errHas(t, err, "belongs to the recommend and ruling exits", "(RECOLINE) pointing at the exits that put a question")
	}
	w = newWorld(t)
	code, _, err = w.dispose("tk-sub", "--disposition", "recommend", "--reason", "r", "--takeaway", "t", "--question", question, "--sentence", "s", "--recommended-formula", "mol-typo", "--run", root)
	wantCode(t, code, 2, err, "(RECO) a formula that does not resolve")
	errHas(t, err, "does not resolve to a formula", "(RECO) naming it")
	if got := w.writes(); len(got) != 0 {
		t.Errorf("(RECO) wrote %q for an unresolved formula", got)
	}
	for _, exit := range []string{"ruling", "actionable", "close"} {
		w := newWorld(t)
		code, _, err := w.dispose("tk-sub", "--disposition", exit, "--reason", "r", "--takeaway", "t", "--recommended-formula", "mol-x", "--run", root)
		wantCode(t, code, 2, err, "(RECO) "+exit+" refuses --recommended-formula")
		errHas(t, err, "belongs to the recommend exit", "(RECO) pointing at the exit that carries a recommendation")
	}
	w = newWorld(t)
	code, _, err = w.dispose("tk-sub", "--disposition", "blocked", "--reason", "r", "--takeaway", "t", "--waiting-on", "tk-blk1", "--recommended-formula", "mol-x", "--run", root)
	wantCode(t, code, 2, err, "(RECO) blocked refuses --recommended-formula")

	w = newWorld(t)
	code, _, err = w.dispose("tk-sub", "--disposition", "ruling", "--reason", "r", "--takeaway", "needs a ruling: which default", "--question", question, "--run", root)
	wantCode(t, code, 0, err, "(RECO) a Discuss-only ruling")
	w.hasnt("gc.recommendation", "(RECO) a ruling records no recommendation")
}

// A recommendation's formula is Accept's to start, so a subject a route or an
// arm would send on once its question is answered takes no recommend exit, and
// the refusal writes nothing, the gate included.
func TestRecommendRefusesASubjectAnotherDispatchSendsOn(t *testing.T) {
	for name, meta := range map[string]map[string]string{
		"a routed subject": {"gc.routed_to": "gc-toolkit/gc-toolkit.polecat"},
		"an armed subject": {"gc.dispatch_when_ready": "gc-toolkit/gc-toolkit.polecat", "gc.dispatch_when_ready_armed_at": "2026-11-16T11:00:00.000000000Z"},
	} {
		w := newWorld(t)
		w.subject(func(b *fake.Bead) { b.Metadata = meta })
		code, _, err := w.dispose("tk-sub", "--disposition", "recommend", "--reason", "r", "--takeaway", "t", "--question", question, "--sentence", "s", "--recommended-formula", "mol-x", "--run", root)
		wantCode(t, code, 2, err, "(RECODISPATCH) "+name)
		errHas(t, err, "Take the ruling exit", "(RECODISPATCH) "+name+" names the exit that fits")
		if got := w.writes(); len(got) != 0 {
			t.Errorf("(RECODISPATCH) %s wrote %q", name, got)
		}
		w.hasnt("GATE ", "(RECODISPATCH) "+name+" files no gate")
	}
}

// A newer first reaction leaves no superseded Accept: its exit withdraws the
// earlier first-reaction gate before it files its own, so the earlier
// recommendation's question is answered and the record inert, and a recommend
// records its own after the gate, which replaces the earlier record. A record
// the store refuses stops the exit after its gate is filed and before the
// release, and says so.
func TestANewerReactionLeavesNoSupersededAccept(t *testing.T) {
	earlier := func(w *world) {
		w.store.Put(fake.Bead{ID: "tk-gold", Title: "recommend: execute via mol-old", Status: "open", IssueType: "gate", AwaitType: "human", AwaitID: GateKey})
		w.subject(func(b *fake.Bead) {
			b.Edges = append(b.Edges, gcbd.Edge{Type: gcbd.EdgeBlocks, ID: "tk-gold", Status: "open"})
		})
		w.sync()
		w.rt.Resolves = append(w.rt.Resolves, "mol-old")
		if _, err := w.r.Recommend(recommendation.RecordRequest{Bead: "tk-sub", Question: "tk-gold", Sentence: "recommend: execute via mol-old", Act: recommendation.Start("mol-old")}); err != nil {
			t.Fatal(err)
		}
		w.reset()
	}
	w := newWorld(t)
	earlier(w)
	code, _, err := w.dispose("tk-sub", "--disposition", "ruling", "--reason", "on reflection this is a plain discussion", "--takeaway", "needs a ruling: which default", "--question", question, "--run", root)
	wantCode(t, code, 0, err, "(RECO) a ruling over an earlier recommendation")
	if g, _ := w.store.Row("tk-gold"); g.Status != "closed" {
		t.Errorf("(RECO) the earlier recommendation's question is %s, want withdrawn", g.Status)
	}
	w.hasnt("gc.recommendation", "(RECO) the ruling writes no recommendation")

	w = newWorld(t)
	earlier(w)
	code, _, err = w.dispose("tk-sub", "--disposition", "recommend", "--reason", "the newer mol is the right execution", "--takeaway", "t", "--question", question, "--sentence", "s", "--recommended-formula", "mol-x", "--run", root)
	wantCode(t, code, 0, err, "(RECO) a re-recommend over an earlier recommendation")
	w.before("--retract", "gc.recommendation=", "(RECOORDER) the earlier question is withdrawn before the new record")
	if got := recOf(t, w, "tk-sub"); got == nil || got.Act.Formula != "mol-x" || got.Question != "tk-gate1" {
		t.Errorf("(RECOORDER) the subject records %+v, want mol-x on tk-gate1", got)
	}

	w = newWorld(t)
	w.store.BeforeUpdate = func(id string, args []string) error {
		if strings.Contains(strings.Join(args, " "), "gc.recommendation=") {
			return errors.New("Error updating: the store refused it")
		}
		return nil
	}
	code, _, err = w.dispose("tk-sub", "--disposition", "recommend", "--reason", "operator authority", "--takeaway", "t", "--question", question, "--sentence", "s", "--recommended-formula", "mol-x", "--run", root)
	wantCode(t, code, 4, err, "(RECOGUARD) a recommendation the store refuses")
	w.hasnt("TAKEAWAY", "(RECOGUARD) the release is withheld")
	errHas(t, err, "the gate tk-gate1 is filed", "(RECOGUARD) saying the gate is filed")
	errHas(t, err, "did not land", "(RECOGUARD) and that the recommendation did not")
}

// Over a store that keeps the gates, two recommends with one question and two
// formulas leave one open gate, which names the second formula, as the subject
// does; the same recommend run again keeps its gate and notes its reason once;
// and a gate whose title the helper cut to fit bd, or a question whose title
// spans lines, is kept by a re-run.
func TestAGateExitRunTwiceKeepsOneGate(t *testing.T) {
	w := newWorld(t)
	w.rt.Resolves = append(w.rt.Resolves, "mol-fix-a", "mol-fix-b")
	w.gateID = "tk-g1"
	code, _, err := w.dispose("tk-sub", "--run", "tk-root-a", "--disposition", "recommend", "--reason", "the suite's own fixture is the cause", "--takeaway", "t", "--question", question, "--sentence", "Fix the flaky suite.", "--recommended-formula", "mol-fix-a")
	wantCode(t, code, 0, err, "(RECO2) the first recommend")
	w.gateID = "tk-g2"
	code, _, err = w.dispose("tk-sub", "--run", "tk-root-b", "--disposition", "recommend", "--reason", "the cause is the order of the suite's cases", "--takeaway", "t", "--question", question, "--sentence", "Fix the flaky suite.", "--recommended-formula", "mol-fix-b")
	wantCode(t, code, 0, err, "(RECO2) a second recommend with another formula")
	if g, _ := w.store.Row("tk-g1"); g.Status != "closed" {
		t.Errorf("(RECO2) the first gate is %s, want withdrawn", g.Status)
	}
	g2, _ := w.store.Row("tk-g2")
	if g2.Status != "open" || !strings.Contains(g2.Description, "mol-fix-b") || strings.Contains(g2.Description, "mol-fix-a") ||
		strings.Contains(g2.Description, "the cause is the order of the suite's cases") {
		t.Errorf("(RECO2) the open gate is %+v", g2)
	}
	w.has("## Why this exit (first reaction, recommend, run tk-root-b, 2026-11-16T12:00:00Z)\nthe cause is the order of the suite's cases", "(RECO2) the second reason is on the subject's notes")
	if got := recOf(t, w, "tk-sub"); got == nil || got.Act.Formula != "mol-fix-b" || got.Question != "tk-g2" {
		t.Errorf("(RECO2) the subject records %+v, want mol-fix-b on tk-g2", got)
	}
	w.reset()
	code, out, err := w.dispose("tk-sub", "--run", "tk-root-b", "--disposition", "recommend", "--reason", "the cause is the order of the suite's cases", "--takeaway", "t", "--question", question, "--sentence", "Fix the flaky suite.", "--recommended-formula", "mol-fix-b")
	wantCode(t, code, 0, err, "(RECOAGAIN) the same recommend again")
	w.hasnt("--retract", "(RECOAGAIN) withdrawing nothing")
	w.hasnt("## Why this exit", "(RECOAGAIN) and noting no second reason beside the gate that stands")
	if out != "tk-sub disposed as recommend (tk-g2)" {
		t.Errorf("(RECOAGAIN) the exit reported %q", out)
	}
	if !slices.Contains(strings.Fields(g2.Description), "tk-root-b),") {
		t.Errorf("(RECOCHECK) the gate's message does not name its run among its words: %q", g2.Description)
	}

	cjk := strings.Repeat("問", 134) + "\n\nA yes answers it."
	w = newWorld(t)
	message := gateMessage(&Dispose{Bead: "tk-sub", Disposition: Ruling, Run: root, Reason: "r", Question: cjk})
	w.store.Put(fake.Bead{ID: "tk-gcut", Title: strings.Repeat("問", 130) + "…", Description: message, Status: "open", IssueType: "gate", AwaitType: "human", AwaitID: GateKey})
	w.subject(func(b *fake.Bead) {
		b.Edges = append(b.Edges, gcbd.Edge{Type: gcbd.EdgeBlocks, ID: "tk-gcut", Status: "open"})
	})
	code, _, err = w.dispose("tk-sub", "--run", root, "--disposition", "ruling", "--reason", "r", "--takeaway", "t", "--question", cjk)
	wantCode(t, code, 0, err, "(RULTITLE) a ruling whose gate's title the helper cut")
	w.hasnt("--retract", "(RULTITLE) withdrawing nothing, since the gate's whole brief is this exit's")

	wrapped := "needs a ruling:\nwhich default\n\nA yes keeps the first default."
	w = newWorld(t)
	code, _, err = w.dispose("tk-sub", "--run", root, "--disposition", "ruling", "--reason", "r", "--takeaway", "t", "--question", wrapped)
	wantCode(t, code, 0, err, "(RULTITLE) a question whose title spans lines")
	if g, _ := w.store.Row("tk-gate1"); g.Title != "needs a ruling: which default" {
		t.Errorf("(RULTITLE) the gate's title is %q, want the one line the board shows", g.Title)
	}
	w.reset()
	code, _, err = w.dispose("tk-sub", "--run", root, "--disposition", "ruling", "--reason", "r", "--takeaway", "t", "--question", wrapped)
	wantCode(t, code, 0, err, "(RULTITLE) the re-run")
	w.hasnt("--retract", "(RULTITLE) a re-run finds the gate it filed and withdraws nothing")
}

// recOf is the recommendation the bead records, read through its owner.
func recOf(t *testing.T, w *world, id string) *recommendation.Recommendation {
	t.Helper()
	rows, err := ledger.New(w.store).Find(ledger.ByID(id))
	if err != nil || len(rows) != 1 {
		t.Fatalf("could not read %s: %v", id, err)
	}
	rec, err := recommendation.Of(rows[0])
	if err != nil {
		t.Fatalf("%s's recommendation does not read: %v", id, err)
	}
	return rec
}
