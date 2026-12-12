package session

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
)

var update = flag.Bool("update", false, "rewrite testdata/stuck-ledger.json from a pass of the prompt alert")

// stuckAt is Stuck over the alert's ledger at d after p0.
func (c *alertCity) stuckAt(t *testing.T, d time.Duration, waiting ...Listed) []Prompt {
	t.Helper()
	got, err := Stuck(c.state, waiting, p0.Add(d))
	if err != nil {
		t.Fatalf("Stuck: %v", err)
	}
	return got
}

// A prompt the alert holds open, which Gas City still lists as waiting, is
// stuck: its words name the agent, how long it has waited, the prompt and the
// command that answers it, and it names the bead the escalation names the seat
// holding.
func TestStuckNamesTheEscalatedPromptGasCityStillLists(t *testing.T) {
	c := newAlertCity(t)
	c.Add(pendingEv(0, "s-1", "tmux-a"), escalationEv(22*time.Minute, "s-1", nudgeRefused))
	noFailures(t, c.pass(23*time.Minute))

	got := c.stuckAt(t, 2*time.Hour+10*time.Minute, Listed{Session: "s-1", Request: "tmux-a"}, Listed{Session: "s-2", Request: "tmux-b"})
	if len(got) != 1 {
		t.Fatalf("stuck %+v, want the one escalated prompt", got)
	}
	p := got[0]
	if p.Session != "s-1" || p.Bead != "tk-cp742aw" || !p.Since.Equal(p0) {
		t.Errorf("prompt %+v", p)
	}
	want := "Session s-1, agent gc-toolkit.polecat in rig gc-toolkit, holding tk-cp742aw, has waited 2h10m at an approval prompt " +
		"since 2026-11-23T20:13:42Z: Bash: rm -rf build. Answer it in the session's terminal: gc session attach s-1"
	if p.Words != want {
		t.Errorf("words\n got %q\nwant %q", p.Words, want)
	}
}

// A prompt Gas City no longer lists is not stuck, whether it was answered
// since the alert's last pass or its session is gone, which may leave no clear
// in the log: the alert's ledger still holds it open, and the board reads its
// row as it would otherwise.
func TestStuckDropsAPromptGasCityNoLongerLists(t *testing.T) {
	c := newAlertCity(t)
	c.Add(pendingEv(0, "s-1", "tmux-a"), escalationEv(22*time.Minute, "s-1", nudgeRefused))
	noFailures(t, c.pass(23*time.Minute))
	if got := c.stuckAt(t, time.Hour); len(got) != 0 {
		t.Errorf("stuck %+v while Gas City lists no prompt", got)
	}
	if got := c.stuckAt(t, time.Hour, Listed{Session: "s-1", Request: "tmux-other"}); len(got) != 0 {
		t.Errorf("stuck %+v while the session waits at another prompt, which the ladder has not escalated", got)
	}
}

// Once the alert's pass reads a prompt's clear, the prompt is not stuck, even
// when the same prompt comes back to its session before the ladder escalates
// it again: the request id of a pane's prompt is a hash of its text.
func TestStuckDropsAPromptWhoseClearThePassRead(t *testing.T) {
	c := newAlertCity(t)
	c.Add(pendingEv(0, "s-1", "tmux-a"), escalationEv(22*time.Minute, "s-1", nudgeRefused))
	noFailures(t, c.pass(23*time.Minute))
	c.Add(clearEv(40*time.Minute, "s-1", "tmux-a", "resolved"))
	noFailures(t, c.pass(41*time.Minute))
	c.Add(pendingEv(50*time.Minute, "s-1", "tmux-a"))
	if got := c.stuckAt(t, 55*time.Minute, Listed{Session: "s-1", Request: "tmux-a"}); len(got) != 0 {
		t.Errorf("stuck %+v after the pass read the clear", got)
	}
}

// A prompt the ladder has not escalated is not stuck, however long Gas City
// lists it: most prompts clear inside Claude Code's own block, and only the
// escalation says one outlasted the ladder's nudges.
func TestStuckLeavesAPromptTheLadderHasNotEscalated(t *testing.T) {
	c := newAlertCity(t)
	c.Add(pendingEv(0, "s-1", "tmux-a"))
	if got := c.stuckAt(t, 20*time.Minute, Listed{Session: "s-1", Request: "tmux-a"}); len(got) != 0 {
		t.Errorf("stuck %+v before any escalation", got)
	}
}

// A ledger that is not there holds no stuck prompt, and one that does not read
// is an error, since reading past it would name no prompt.
func TestStuckReadsTheLedgerOrSaysWhyNot(t *testing.T) {
	dir := t.TempDir()
	got, err := Stuck(dir, []Listed{{Session: "s-1", Request: "tmux-a"}}, p0)
	if err != nil || len(got) != 0 {
		t.Fatalf("no ledger: %+v, %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(dir, AlertLedgerFile), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Stuck(dir, nil, p0); err == nil || !strings.Contains(err.Error(), AlertLedgerFile) {
		t.Errorf("a ledger that does not read: %v", err)
	}
}

// A question's words carry its header, the question and its options, and a
// command longer than LineCap is cut, saying so.
func TestStuckWordsAQuestionAndCutALongCommand(t *testing.T) {
	c := newAlertCity(t)
	question := gascity.Event{Type: pendingType, Ts: p0, Actor: "controller", Subject: "s-1", Payload: json.RawMessage(
		`{"session_id":"s-1","template":"gc-toolkit/gc-toolkit.polecat","request_id":"q-1","kind":"question","prompt":"Which branch?","options":["main","polecat/tk-1"],"metadata":{"header":"Branch"}}`)}
	long := strings.Repeat("x", LineCap+10)
	approval := gascity.Event{Type: pendingType, Ts: p0, Actor: "controller", Subject: "s-2", Payload: json.RawMessage(fmt.Sprintf(
		`{"session_id":"s-2","template":"gc-toolkit/gc-toolkit.polecat","request_id":"tmux-b","kind":"approval","prompt":"Bash","metadata":{"tool_name":"Bash","command":%q}}`, long))}
	c.Add(question, approval, escalationEv(22*time.Minute, "s-1", nudgeRefused), escalationEv(22*time.Minute, "s-2", nudgeRefused))
	noFailures(t, c.pass(23*time.Minute))
	got := c.stuckAt(t, time.Hour, Listed{Session: "s-1", Request: "q-1"}, Listed{Session: "s-2", Request: "tmux-b"})
	if len(got) != 2 {
		t.Fatalf("stuck %+v", got)
	}
	words := map[string]string{got[0].Session: got[0].Words, got[1].Session: got[1].Words}
	if want := "at a question since 2026-11-23T20:13:42Z: Branch: Which branch? (options: main; polecat/tk-1). Answer it"; !strings.Contains(words["s-1"], want) {
		t.Errorf("the question's words %q do not say %q", words["s-1"], want)
	}
	if want := fmt.Sprintf("Bash: %s… (cut at %d characters). Answer it", strings.Repeat("x", LineCap), LineCap); !strings.Contains(words["s-2"], want) {
		t.Errorf("the long command's words %q do not say %q", words["s-2"], want)
	}
}

// escalationOn is escalationEv for a seat that holds bead.
func escalationOn(at time.Duration, session, bead string) gascity.Event {
	ev := escalationEv(at, session, nudgeRefused)
	ev.Subject = bead
	ev.Payload = json.RawMessage(strings.Replace(string(ev.Payload), `"bead_id":"tk-cp742aw"`, fmt.Sprintf(`"bead_id":%q`, bead), 1))
	return ev
}

// The helm board's tests read the ledger a pass of the prompt alert writes,
// recorded in testdata/stuck-ledger.json, so this test fails when a pass would
// write another. Its seats wait at one prompt each and hold the beads the
// board's tests name: a review run's step, a rework's step, an implement step,
// and a step of a run that works no bead. `go test ./services/gctk/session -run
// TestTheRecordedLedgerIsWhatAPassWrites -update` records it again.
func TestTheRecordedLedgerIsWhatAPassWrites(t *testing.T) {
	c := newAlertCity(t)
	for _, seat := range []struct{ session, bead string }{
		{"s-rev", "tk-rev-step"}, {"s-fix", "tk-fix-step"}, {"s-w", "tk-w-step"}, {"s-d", "tk-d-step"},
	} {
		c.Add(pendingEv(0, seat.session, "tmux-"+seat.session), escalationOn(22*time.Minute, seat.session, seat.bead))
	}
	noFailures(t, c.pass(23*time.Minute))
	got, err := os.ReadFile(filepath.Join(c.state, AlertLedgerFile))
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "stuck-ledger.json")
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("a pass writes another ledger than %s records; run the test with -update and read the diff:\n%s", golden, got)
	}
}
