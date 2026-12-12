package conversation

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	claudefake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/claudecode/fake"
	codexfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/codex/fake"
)

// packQuestions is the questions file the pack ships.
func packQuestions(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("../../../agents/_converse/stand-in.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// found is a lookup of the questions file that finds text.
func found(text string) func(context.Context) (string, error) {
	return func(context.Context) (string, error) { return text, nil }
}

// standIn is a stand-in over the pack's questions file and fakes of both
// providers' readers, on the provider named.
func standIn(t *testing.T, provider string) (StandIn, *claudefake.Claude, *codexfake.Codex) {
	t.Helper()
	claude := &claudefake.Claude{Reply: "1. SAY IT BACK — (a) a report", Tokens: 4000}
	codex := &codexfake.Codex{Reply: "1. SAY IT BACK — (a) a codex report", Tokens: 16000}
	return StandIn{
		Questions:  found(packQuestions(t)),
		Provider:   provider,
		Readers:    map[string]Reader{"claude": claude, "codex": codex},
		OpeningAsk: func(context.Context) (string, error) { return "", errors.New("the opening ask was read") },
	}, claude, codex
}

// The reader sees the questions file's text with the operator's turns and the
// message in their places, and nothing else: every line of its prompt is a
// line of the file, a line of the input, or a line the file's turn block
// writes around each turn.
func TestStandInSeesOnlyTheTurnsAndTheMessage(t *testing.T) {
	s, claude, _ := standIn(t, "claude")
	d := Draft{
		Turns:   []string{"what's left on the review?", "and is it safe\nto merge today?"},
		Message: "tk-1 — the widget\n\nThe review passed.\n\nDecision: approve it in GitHub.",
	}
	r, err := s.Read(context.Background(), d)
	if err != nil {
		t.Fatal(err)
	}
	if r.Text != claude.Reply || r.Model != "claude-opus-5-5" || r.Provider != "claude" || r.Tokens != 4000 {
		t.Fatalf("report = %+v", r)
	}
	turns := claude.Turns()
	if len(turns) != 1 || turns[0].Model != "claude-opus-5-5" {
		t.Fatalf("turns = %+v, want one on claude-opus-5-5", turns)
	}
	prompt := turns[0].Prompt
	for _, want := range []string{
		"File 1 — what this person typed earlier in this conversation:\n<file_1>",
		"Operator's earlier typed turns in this conversation: 2 turn(s)",
		"[turn 1]\nwhat's left on the review?",
		"[turn 2]\nand is it safe\nto merge today?",
		"<file_2>\n" + d.Message + "\n</file_2>",
	} {
		if !strings.Contains(prompt, want) {
			t.Errorf("the prompt lacks %q:\n%s", want, prompt)
		}
	}
	if strings.Contains(prompt, "Opening ask") || strings.Contains(prompt, "the request that opened") {
		t.Errorf("the prompt names the opening ask though the operator typed turns:\n%s", prompt)
	}
	file := strings.Split(packQuestions(t), "\n")
	input := strings.Split(strings.Join(d.Turns, "\n")+"\n"+d.Message, "\n")
	for _, line := range strings.Split(prompt, "\n") {
		switch {
		case line == "", slices.Contains(input, line), slices.Contains(file, line),
			line == "[turn 1]", line == "[turn 2]",
			line == "File 1 — what this person typed earlier in this conversation:",
			strings.HasPrefix(line, "Operator's earlier typed turns in this conversation: 2 turn(s)"),
			strings.HasPrefix(line, "<file_1>"):
		default:
			t.Errorf("the prompt carries a line from neither the file nor the input: %q", line)
		}
	}
}

// When the operator has typed nothing, the reader sees the request that
// opened the conversation in their place.
func TestStandInSeesTheOpeningAskWhenTheOperatorTypedNothing(t *testing.T) {
	s, claude, _ := standIn(t, "claude")
	s.OpeningAsk = func(context.Context) (string, error) { return "Decide how the widget ships.", nil }
	if _, err := s.Read(context.Background(), Draft{Message: "The message."}); err != nil {
		t.Fatal(err)
	}
	prompt := claude.Turns()[0].Prompt
	if !strings.Contains(prompt, "File 1 — the request that opened this conversation:\n<file_1>") ||
		strings.Contains(prompt, "what this person typed earlier") ||
		!strings.Contains(prompt, "Opening ask: the operator had typed nothing") ||
		!strings.Contains(prompt, "\n\nDecide how the widget ships.\n</file_1>") {
		t.Errorf("the prompt does not carry the opening ask as File 1:\n%s", prompt)
	}
}

// The sitting's provider runs the reader, with the model the file names for it.
func TestStandInRunsOnTheSittingsProvider(t *testing.T) {
	s, claude, codex := standIn(t, "codex")
	r, err := s.Read(context.Background(), Draft{Turns: []string{"go on"}, Message: "The message."})
	if err != nil {
		t.Fatal(err)
	}
	if got := codex.Turns(); len(got) != 1 || got[0].Model != "gpt-6.1-sol" || r.Model != "gpt-6.1-sol" || r.Text != codex.Reply {
		t.Errorf("codex turns = %+v, report = %+v; want one turn on gpt-6.1-sol", got, r)
	}
	if got := claude.Turns(); len(got) != 0 {
		t.Errorf("claude was asked %d turns on a codex sitting", len(got))
	}
}

// A read that cannot run, or whose call fails, comes back with no report, so
// the sitting posts its message as written.
func TestStandInComesBackWithNoReport(t *testing.T) {
	cases := map[string]struct {
		set  func(*StandIn, *claudefake.Claude)
		want string
	}{
		"no provider":      {func(s *StandIn, _ *claudefake.Claude) { s.Provider = "" }, "no provider is set"},
		"another provider": {func(s *StandIn, _ *claudefake.Claude) { s.Provider = "gemini" }, `no reader runs on the provider "gemini"`},
		"the call fails": {func(_ *StandIn, c *claudefake.Claude) { c.TurnErr = errors.New("claude: exit 1: no account") },
			"claude: exit 1: no account"},
		"no model for the provider": {func(s *StandIn, _ *claudefake.Claude) {
			s.Questions = found(strings.Replace(packQuestions(t), "claude: claude-opus-5-5\n", "", 1))
		}, `names no reader model for the provider "claude"`},
		"a file with no header": {func(s *StandIn, _ *claudefake.Claude) { s.Questions = found("Read this.") }, "does not open with a --- header"},
		"the questions file does not read": {func(s *StandIn, _ *claudefake.Claude) {
			s.Questions = func(context.Context) (string, error) { return "", errors.New("no pack") }
		}, "the questions file did not read: no pack"},
		"nothing reads the questions file": {func(s *StandIn, _ *claudefake.Claude) { s.Questions = nil }, "nothing reads the questions file"},
		"the opening ask does not read": {func(s *StandIn, _ *claudefake.Claude) {
			s.OpeningAsk = func(context.Context) (string, error) { return "", errors.New("store down") }
		}, "the request that opened the conversation did not read: store down"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			s, claude, _ := standIn(t, "claude")
			c.set(&s, claude)
			d := Draft{Turns: []string{"go on"}, Message: "The message."}
			if name == "the opening ask does not read" {
				d.Turns = nil
			}
			r, err := s.Read(context.Background(), d)
			if err == nil || !strings.Contains(err.Error(), c.want) || r.Text != "" {
				t.Fatalf("Read = %+v, %v; want no report and an error naming %q", r, err, c.want)
			}
		})
	}
}

// A call that stalls is ended at the limit, and the read comes back with no
// report then, not when the call would have answered.
func TestStandInEndsAStalledReadAtItsLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s, claude, _ := standIn(t, "claude")
		claude.Stall = true
		start := time.Now()
		_, err := s.Read(context.Background(), Draft{Turns: []string{"go on"}, Message: "The message."})
		if err == nil || !strings.Contains(err.Error(), "ran past its limit of 1m0s") {
			t.Fatalf("Read error = %v; want the limit", err)
		}
		if took := time.Since(start); took != StandInLimit {
			t.Errorf("the read came back after %s, want %s", took, StandInLimit)
		}
	})
}

// A lookup of the questions file that stalls is ended at the read's limit
// too, so finding the file never holds the message past it.
func TestStandInEndsAStalledQuestionsLookupAtItsLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s, claude, _ := standIn(t, "claude")
		s.Questions = func(ctx context.Context) (string, error) {
			<-ctx.Done()
			return "", ctx.Err()
		}
		start := time.Now()
		_, err := s.Read(context.Background(), Draft{Turns: []string{"go on"}, Message: "The message."})
		if err == nil || !strings.Contains(err.Error(), "ran past its limit of 1m0s") {
			t.Fatalf("Read error = %v; want the limit", err)
		}
		if took := time.Since(start); took != StandInLimit {
			t.Errorf("the read came back after %s, want %s", took, StandInLimit)
		}
		if n := len(claude.Turns()); n != 0 {
			t.Errorf("the reader was asked %d turns with no questions file", n)
		}
	})
}

func TestParseDraft(t *testing.T) {
	got, err := ParseDraft("<turn>\nfirst\n</turn>\n\n<turn>\n\n</turn>\n<turn>\nsecond\nline\n</turn>\n<message>\nHeader\n\n<turn>\nquoted\n</message>\nstill the message\n</message>\n")
	if err != nil {
		t.Fatal(err)
	}
	want := Draft{Turns: []string{"first", "second\nline"}, Message: "Header\n\n<turn>\nquoted\n</message>\nstill the message"}
	if !slices.Equal(got.Turns, want.Turns) || got.Message != want.Message {
		t.Errorf("ParseDraft = %#v, want %#v", got, want)
	}
	for in, msg := range map[string]string{
		"<message>\nhi\n</message>\nstray":       "stands outside",
		"<turn>\nopen":                           "never closed by a line </turn>",
		"<message>\nopen":                        "never closed by a line </message>",
		"<message>\n\n</message>":                "the message is empty",
		"<turn>\nonly a turn\n</turn>":           "no <message> block",
		"prose first\n<message>\nhi\n</message>": "stands outside",
	} {
		if _, err := ParseDraft(in); err == nil || !strings.Contains(err.Error(), msg) {
			t.Errorf("ParseDraft(%q) error = %v; want one naming %q", in, err, msg)
		}
	}
}
