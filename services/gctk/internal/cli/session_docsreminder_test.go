package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/claudecode"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/git"
	"github.com/zookanalytics/gc-toolkit/services/gctk/session"
)

// savePayload is a PostToolUse payload Claude Code 2.1.358 sent after a real
// Write or Edit (testdata/posttooluse-*.json, its host paths replaced), with
// the saved file's path set to path.
func savePayload(t *testing.T, tool, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "posttooluse-"+strings.ToLower(tool)+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	payload["tool_input"].(map[string]any)["file_path"] = path
	out, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// The transcript claudecode's test reads, whose start line dates the call the
// Bash payload records, and the id of a later call it holds no start for.
var (
	bashTranscript = filepath.Join("..", "claudecode", "testdata", "transcript.jsonl")
	bashBegan      = time.Date(2026, 12, 31, 13, 4, 58, 954_000_000, time.UTC)
)

const readOnlyCall = "toolu_014SyCzKJiJ8Udat2gZm7eSa"

// bashPayload is the PostToolUse payload Claude Code 2.1.358 sent after a
// polecat-shaped session's python3 edit of a page in a worktree outside its home
// (testdata/posttooluse-bash.json, its host paths replaced), with the command
// set to command and the transcript to the recorded one, and the call's id set
// to id where id is not empty.
func bashPayload(t *testing.T, command, id string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "posttooluse-bash.json"))
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	transcript, err := filepath.Abs(bashTranscript)
	if err != nil {
		t.Fatal(err)
	}
	payload["tool_input"].(map[string]any)["command"] = command
	payload["transcript_path"] = transcript
	if id != "" {
		payload["tool_use_id"] = id
	}
	out, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A polecat's Write or Edit of a Markdown file in a worktree, untracked or
// tracked, prints the reminder as a PostToolUse hook's context, and so does its
// Bash command that names such a file and changed it after the call began. A
// save of any other file, of a Markdown file git ignores or that sits in no
// worktree, a Bash command that left the file it names as it was or that Claude
// Code recorded no start for, a call by another class, or a payload that is no
// tool call prints nothing.
func TestTheDocsReminderFollowsAPolecatsSaveOfDocsACommitCanTake(t *testing.T) {
	dir := t.TempDir()
	if _, err := git.Output(dir, "init", "-q"); err != nil {
		t.Fatal(err)
	}
	elsewhere := t.TempDir()
	for path, text := range map[string]string{
		filepath.Join(dir, ".gitignore"):                  "build/\n",
		filepath.Join(dir, "docs", "board.md"):            "a page\n",
		filepath.Join(dir, "build", "out.md"):             "built\n",
		filepath.Join(dir, "services", "helm", "live.go"): "package helm\n",
		filepath.Join(dir, "docs", "old.md"):              "a page the call left alone\n",
		filepath.Join(elsewhere, "account.md"):            "a draft for a bead's thread\n",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		at := bashBegan.Add(2 * time.Second)
		if filepath.Base(path) == "old.md" {
			at = bashBegan.Add(-time.Hour)
		}
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}
	edit := func(page string) string {
		return "cd " + dir + " && python3 - <<'PY'\np = \"" + page + "\"\ns = open(p).read()\nopen(p, \"w\").write(s.replace(\"old\", \"new\"))\nPY"
	}
	const polecat = "gc-toolkit/gc-toolkit.polecat"
	for _, c := range []struct {
		name, template string
		payload        []byte
		want           bool
	}{
		{"a Write of a page", polecat, savePayload(t, "Write", filepath.Join(dir, "docs", "board.md")), true},
		{"an Edit of a page", polecat, savePayload(t, "Edit", filepath.Join(dir, "docs", "board.md")), true},
		{"an Edit of code", polecat, savePayload(t, "Edit", filepath.Join(dir, "services", "helm", "live.go")), false},
		{"a Write git ignores", polecat, savePayload(t, "Write", filepath.Join(dir, "build", "out.md")), false},
		{"a Write in no worktree", polecat, savePayload(t, "Write", filepath.Join(elsewhere, "account.md")), false},
		{"another class's Edit", "gc-toolkit/gc-toolkit.refinery", savePayload(t, "Edit", filepath.Join(dir, "docs", "board.md")), false},
		{"a Bash edit of a page", polecat, bashPayload(t, edit("docs/board.md"), ""), true},
		{"a Bash call that left its page as it was", polecat, bashPayload(t, edit("docs/old.md"), ""), false},
		{"a Bash edit git ignores", polecat, bashPayload(t, edit("build/out.md"), ""), false},
		{"a Bash edit of code", polecat, bashPayload(t, edit("services/helm/live.go"), ""), false},
		{"a Bash call with no recorded start", polecat, bashPayload(t, edit("docs/board.md"), readOnlyCall), false},
		{"another class's Bash edit", "gc-toolkit/gc-toolkit.refinery", bashPayload(t, edit("docs/board.md"), ""), false},
		{"a session Gas City did not start", "", savePayload(t, "Edit", filepath.Join(dir, "docs", "board.md")), false},
		{"a payload that is not JSON", polecat, []byte("not json"), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			var out bytes.Buffer
			docsReminder(c.payload, c.template, git.Committable, claudecode.CallStarted, &out)
			if !c.want {
				if out.Len() != 0 {
					t.Errorf("printed %q, want nothing", out.String())
				}
				return
			}
			var got postToolUseContext
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatalf("printed %q, want one JSON object: %v", out.String(), err)
			}
			if got.HookSpecificOutput.HookEventName != "PostToolUse" || got.HookSpecificOutput.AdditionalContext != session.DocsReminder() {
				t.Errorf("printed %q, want the reminder as a PostToolUse hook's context", out.String())
			}
		})
	}
}

// A Bash command that names no Markdown file reads no transcript, since every
// Bash call of a polecat runs the hook and most name none.
func TestTheDocsReminderReadsNoTranscriptForABashCallThatNamesNoDocs(t *testing.T) {
	read := false
	started := func(transcript, id string) (time.Time, bool) {
		read = true
		return claudecode.CallStarted(transcript, id)
	}
	var out bytes.Buffer
	docsReminder(bashPayload(t, "go test ./... && git status --short", ""), "gc-toolkit/gc-toolkit.polecat",
		git.Committable, started, &out)
	if read || out.Len() != 0 {
		t.Errorf("read the transcript: %v, printed %q; want no read and nothing printed", read, out.String())
	}
}

// The verb exits 0 and prints nothing for a payload it cannot read, since a
// PostToolUse hook's exit 2 puts its stderr in front of the agent.
func TestTheDocsReminderVerbExitsZeroOnAnyPayload(t *testing.T) {
	t.Setenv("GC_TEMPLATE", "gc-toolkit/gc-toolkit.polecat")
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdin := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = stdin }()
	if _, err := w.Write([]byte(`{"tool_name": "Write", "tool_input": "not an object"}`)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	if code := Run([]string{"session", "docs-reminder"}, "test", &out, &errb); code != 0 || out.Len() != 0 {
		t.Errorf("exit %d, stdout %q, stderr %q; want exit 0 and nothing printed", code, out.String(), errb.String())
	}
}
