package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// runStandIn runs `gctk conversation stand-in` on stdin with a claude stub on
// PATH that runs body, the pack's scripts directory and the provider named.
func runStandIn(t *testing.T, provider, body, stdin string) (string, string, int) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "claude"), []byte("#!/bin/sh\ncat >/dev/null\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	scripts, err := filepath.Abs("../../../../assets/scripts")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GCTK_SCRIPTS_DIR", scripts)
	t.Setenv("GC_PROVIDER", provider)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = r
	t.Cleanup(func() { os.Stdin = old })
	if _, err := w.WriteString(stdin); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Run([]string{"conversation", "stand-in", "tk-c"}, "test", &stdout, &stderr)
	return stdout.String(), stderr.String(), code
}

const draft = "<turn>\nis the widget ready?\n</turn>\n<message>\ntk-1 — the widget\n\nIt is ready.\n</message>\n"

func TestConversationStandInPrintsTheReport(t *testing.T) {
	out, errText, code := runStandIn(t, "claude",
		`printf '%s\n' '{"type":"result","subtype":"success","is_error":false,"result":"1. SAY IT BACK","usage":{"input_tokens":10,"output_tokens":5}}'`, draft)
	if code != 0 || out != "1. SAY IT BACK\n" || !strings.Contains(errText, "read by claude-opus-5-5 on claude") {
		t.Fatalf("exit %d, stdout %q, stderr %q; want the report", code, out, errText)
	}
}

// A reader that fails, or a sitting with no provider, prints no report and
// exits 1 at once, telling the sitting to post the message as written.
func TestConversationStandInNeverHoldsTheMessage(t *testing.T) {
	for name, c := range map[string]struct{ provider, body string }{
		"the reader fails": {"claude", `echo 'Not logged in' >&2; exit 1`},
		"no provider":      {"", `exit 0`},
	} {
		t.Run(name, func(t *testing.T) {
			out, errText, code := runStandIn(t, c.provider, c.body, draft)
			if code != 1 || out != "" || !strings.Contains(errText, "no read:") || !strings.Contains(errText, "post the message as you wrote it") {
				t.Fatalf("exit %d, stdout %q, stderr %q; want exit 1 with no report", code, out, errText)
			}
		})
	}
}

func TestConversationStandInRefusesADraftItCannotRead(t *testing.T) {
	_, errText, code := runStandIn(t, "claude", `exit 0`, "the message, with no blocks\n")
	if code != 2 || !strings.Contains(errText, "stands outside a <turn> or <message> block") {
		t.Fatalf("exit %d, stderr %q; want a usage refusal", code, errText)
	}
}

// A `gc` lookup of the questions file that stalls ends once its context does,
// so the read's limit holds while the file is found.
func TestStandInQuestionsLookupEndsWithItsContext(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "gc"), []byte("#!/bin/sh\nsleep 10\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GCTK_SCRIPTS_DIR", "")
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	if q, err := standInQuestions(ctx); err == nil {
		t.Fatalf("a stalled lookup found the questions file: %q", q)
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("the lookup came back after %s, long past its context's end", took)
	}
}
