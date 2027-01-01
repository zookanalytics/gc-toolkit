package rigboard

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// The fixture's landed Delivery waits for the ruling on its epic, tk-wmwcdlc,
// and the trial's evaluation of the epic closed after the last close under it,
// with its proposed ruling as its close reason. Each case below changes the
// fixture's rows as the writers it stands for wrote them, the trial's real rows
// as the store held them at the moment it names, and reads the board through
// the read itself.
const (
	landedDelivery  = "tk-wmwcdlc.3"
	trialEvaluation = "tk-9ezuqks"
	theReview       = "tk-rawwy6c"
)

// The rows the trial's evaluation run and the review of 2026-12-29 wrote,
// with the fields the fixture keeps.
const (
	// trialConvoy and trialRoot are the run gc sling poured on the trial's
	// evaluation, its input convoy and its graph.v2 root, open as they stood
	// while the run worked the evaluation.
	trialConvoy = `{"id":"tk-cosegop","title":"input convoy for tk-9ezuqks","status":"open","priority":2,"issue_type":"convoy","created_at":"2026-12-29T07:22:30Z","dependencies":[{"issue_id":"tk-cosegop","depends_on_id":"tk-9ezuqks","type":"tracks"}]}`
	trialRoot   = `{"id":"tk-m68285l","title":"mol-polecat-report","status":"in_progress","priority":2,"issue_type":"task","created_at":"2026-12-29T07:22:32Z","metadata":{"gc.formula_contract":"graph.v2","gc.input_convoy_id":"tk-cosegop","gc.kind":"workflow","gc.routed_to":"gc-toolkit/gc-toolkit.polecat"}}`
	// reviewFiled is the review's conversation as it was filed on the landed
	// Delivery, waiting for the operator, and reviewHeld is the same
	// conversation once its sitting held it and filed its two gates, which
	// reviewGates are: one on the landed Delivery and one on unit 6.
	reviewFiled  = `{"id":"tk-rawwy6c","title":"Delivery layer checkpoint and evaluating epics before review","status":"open","priority":2,"issue_type":"task","assignee":"human","created_at":"2026-12-29T07:23:38Z","dependencies":[{"issue_id":"tk-rawwy6c","depends_on_id":"tk-wmwcdlc.3","type":"tracks"}]}`
	reviewHeld   = `{"id":"tk-rawwy6c","title":"Delivery layer checkpoint and evaluating epics before review","status":"in_progress","priority":2,"issue_type":"task","assignee":"gc-toolkit/gc-toolkit.tk-rawwy6c","created_at":"2026-12-29T07:23:38Z","dependencies":[{"issue_id":"tk-rawwy6c","depends_on_id":"tk-l9yhcn3","type":"replies-to"},{"issue_id":"tk-rawwy6c","depends_on_id":"tk-wmwcdlc.3","type":"tracks"},{"issue_id":"tk-rawwy6c","depends_on_id":"tk-zonunvp","type":"replies-to"}]}`
	deliveryGate = `{"id":"tk-zonunvp","title":"Rule on tk-wmwcdlc's Epic Checkpoint: tk-wmwcdlc.3 has landed, and its close waits for the ruling","status":"open","priority":2,"issue_type":"gate","await_type":"human","created_at":"2026-12-29T07:54:54Z"}`
	unitGate     = `{"id":"tk-l9yhcn3","title":"Rule on tk-wmwcdlc's review: tk-wmwcdlc.4 waits for the judgment on its aim","status":"open","priority":2,"issue_type":"gate","await_type":"human","created_at":"2026-12-29T07:55:02Z"}`
	// stallGate is a human gate human-gate.sh files on the evaluation when its
	// polecat is blocked: titled by its message's first line, blocking the bead
	// that waits.
	stallGate = `{"id":"tk-st4ll01","title":"Blocked: the epic's notes did not read. Tried: gc bd show tk-wmwcdlc twice. Need: the store back.","status":"open","priority":2,"issue_type":"gate","await_type":"human","created_at":"2026-12-29T07:40:00Z"}`
)

// fixtureEdit is the fixture's rows with each row edits names changed, as the
// map of its fields, and the rows added after them. An edit that names a row
// the fixture does not hold fails the test.
func fixtureEdit(t *testing.T, edits map[string]func(row map[string]any), added ...string) []json.RawMessage {
	t.Helper()
	var out []json.RawMessage
	changed := map[string]bool{}
	for _, raw := range loadFixture(t) {
		var row map[string]any
		if err := json.Unmarshal(raw, &row); err != nil {
			t.Fatal(err)
		}
		id, _ := row["id"].(string)
		if edit, ok := edits[id]; ok {
			edit(row)
			changed[id] = true
			b, err := json.Marshal(row)
			if err != nil {
				t.Fatal(err)
			}
			raw = b
		}
		out = append(out, raw)
	}
	for id := range edits {
		if !changed[id] {
			t.Fatalf("the fixture holds no %s to change", id)
		}
	}
	for _, a := range added {
		out = append(out, json.RawMessage(a))
	}
	return out
}

// opened is a row as it stood before its close: open, with no close time or
// reason.
func opened(row map[string]any) {
	row["status"] = "open"
	delete(row, "closed_at")
	delete(row, "close_reason")
}

// blockedBy gives a row a blocks edge onto gate, as bd gate create --blocks
// writes one.
func blockedBy(gate string) func(map[string]any) {
	return func(row map[string]any) {
		deps, _ := row["dependencies"].([]any)
		row["dependencies"] = append(deps, map[string]any{"issue_id": row["id"], "depends_on_id": gate, "type": "blocks"})
	}
}

// TestFixtureRulingByItsEvaluation reads the landed Delivery's ruling row at
// each moment of the trial's evaluation and of the review that followed it.
// With the evaluation closed, the row shows its proposal and counts. While the
// trial's run worked the evaluation, the ruling was the city's move. An
// evaluation a human gate holds, or whose run ended without closing it, puts
// the ruling back in the count. While the review was open, the ruling counted
// on the review's row, and once the review's sitting filed its gate on the
// Delivery, on that gate's row, so the decision counts once.
func TestFixtureRulingByItsEvaluation(t *testing.T) {
	reasons := map[string]string{}
	for _, raw := range loadFixture(t) {
		var row struct {
			ID          string `json:"id"`
			CloseReason string `json:"close_reason"`
		}
		if err := json.Unmarshal(raw, &row); err != nil {
			t.Fatal(err)
		}
		reasons[row.ID] = row.CloseReason
	}
	proposal := reasons[trialEvaluation]
	if !strings.Contains(proposal, "proposed ruling") {
		t.Fatalf("the trial's evaluation closed with %q; want its proposed ruling", proposal)
	}
	everyCounted := []string{"tk-1zzdah6", "tk-2pvj50q", "tk-q4dd6mk", "tk-toahupq", "tk-ucjq40f"}
	for _, c := range []struct {
		name         string
		edits        map[string]func(map[string]any)
		added        []string
		signal, note string
		proposal     bool
		counted      []string
		epicNeeds    int
	}{
		{name: "evaluated", signal: signalLandedDelivery, proposal: true,
			counted: append(slices.Clone(everyCounted), landedDelivery), epicNeeds: 1},
		{name: "while the trial's run worked the evaluation", edits: map[string]func(map[string]any){trialEvaluation: opened},
			added: []string{trialConvoy, trialRoot}, signal: signalEvaluationRunning, note: trialEvaluation,
			counted: everyCounted, epicNeeds: 0},
		{name: "once a human gate holds the evaluation",
			edits: map[string]func(map[string]any){trialEvaluation: func(row map[string]any) { opened(row); blockedBy("tk-st4ll01")(row) }},
			added: []string{stallGate}, signal: signalLandedDelivery,
			counted: append(slices.Clone(everyCounted), landedDelivery, "tk-st4ll01"), epicNeeds: 1},
		{name: "once the evaluation's run ended without closing it", edits: map[string]func(map[string]any){trialEvaluation: opened},
			added: []string{strings.Replace(trialConvoy, `"open"`, `"closed","closed_at":"2026-12-29T08:53:37Z"`, 1),
				strings.Replace(trialRoot, `"in_progress"`, `"closed","closed_at":"2026-12-29T08:54:05Z"`, 1)},
			signal: signalLandedDelivery, counted: append(slices.Clone(everyCounted), landedDelivery), epicNeeds: 1},
		{name: "while the review waited for the operator", added: []string{reviewFiled},
			signal: string(NeedKindWaitsForYou), note: theReview, proposal: true,
			counted: append(slices.Clone(everyCounted), theReview), epicNeeds: 1},
		{name: "once the review's sitting filed its gates",
			edits: map[string]func(map[string]any){landedDelivery: blockedBy("tk-zonunvp"), "tk-wmwcdlc.4": blockedBy("tk-l9yhcn3")},
			added: []string{reviewHeld, deliveryGate, unitGate}, signal: string(NeedKindInConversation), note: theReview, proposal: true,
			counted: append(slices.Clone(everyCounted), "tk-l9yhcn3", "tk-zonunvp"), epicNeeds: 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc, err := Read(context.Background(), stubStore(t, fixtureEdit(t, c.edits, c.added...)))
			if err != nil {
				t.Fatalf("Read: %v", err)
			}
			r := doc.Rows[landedDelivery]
			if r.Ask != AskRuling || r.Signal != c.signal || r.Note != c.note {
				t.Errorf("%s asks %q and reads %q, %q; want a ruling that reads %q, %q", landedDelivery, r.Ask, r.Signal, r.Note, c.signal, c.note)
			}
			if shows := r.Line2 == proposal; shows != c.proposal || (!shows && !strings.HasPrefix(r.Line2, "Aim:")) {
				t.Errorf("%s's line 2 reads %q; want the proposal: %v, else its aim", landedDelivery, r.Line2, c.proposal)
			}
			n := doc.NeedsYou
			var got []string
			for _, x := range n.Counted {
				got = append(got, x.ID)
			}
			slices.Sort(got)
			slices.Sort(c.counted)
			if n.Count != len(c.counted) || !slices.Equal(got, c.counted) {
				t.Errorf("Needs you counts %d: %v; want %v", n.Count, got, c.counted)
			}
			ruling := slices.Contains(c.counted, landedDelivery)
			if folded := slices.ContainsFunc(n.NotCounted, func(x Need) bool { return x.ID == landedDelivery }); folded == ruling {
				t.Errorf("Needs you leaves %s out: %v; want %v", landedDelivery, folded, !ruling)
			}
			if e := doc.Rows["tk-wmwcdlc"].Counts; e == nil || e.Needs != c.epicNeeds {
				t.Errorf("tk-wmwcdlc counts %+v; want %d needs", e, c.epicNeeds)
			}
		})
	}
}
