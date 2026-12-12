package codex

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// stub writes a codex onto a fresh directory that logs its argv, its working
// directory, its environment and its standard input, then runs body, and
// returns the adapter over it and the log's path.
func stub(t *testing.T, body string) (*CLI, string) {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	script := "#!/bin/sh\n" +
		"{ printf 'cwd=%s\\n' \"$PWD\"; for a in \"$@\"; do printf 'arg=%s\\n' \"$a\"; done; env | sed 's/^/env=/'; } > " + log + "\n" +
		"cat > " + filepath.Join(dir, "stdin") + "\n" +
		body + "\n"
	bin := filepath.Join(dir, "codex")
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return &CLI{bin: bin}, log
}

// events is a turn's event stream as `codex exec --json` prints it.
func events(lines ...string) string {
	return "cat <<'EOF'\n" + strings.Join(lines, "\n") + "\nEOF"
}

const (
	started   = `{"type":"thread.started","thread_id":"t"}`
	turn      = `{"type":"turn.started"}`
	message   = `{"type":"item.completed","item":{"id":"item_0","type":"agent_message","text":"  the reply\n"}}`
	completed = `{"type":"turn.completed","usage":{"input_tokens":16000,"cached_input_tokens":12000,"output_tokens":500,"reasoning_output_tokens":200}}`
)

// A turn is one `codex exec` on no daemon, kept nowhere, in an empty directory
// of its own that is no repository, under the read-only sandbox with the
// account's settings file unread, its skills unlisted and its apps and hooks
// off, on the model named, with the prompt as its argument, its standard input
// empty, and the account's variables alone.
func TestRunAsksOneCleanTurn(t *testing.T) {
	c, log := stub(t, `ls -A > "$(dirname "$0")/listing"
`+events(started, turn, `{"type":"item.completed","item":{"id":"r","type":"reasoning","text":"thinking"}}`, message, completed))
	for k, v := range map[string]string{
		"HOME": "/home/a", "USER": "a", "LOGNAME": "a", "TMPDIR": t.TempDir(), "LANG": "en_US.UTF-8",
		"CODEX_HOME": "/home/a/.codex", "CODEX_THREAD_ID": "x", "GC_SESSION_ID": "gc-1", "GC_PROVIDER": "codex",
		"OPENAI_API_KEY": "k", "TERM": "xterm",
	} {
		t.Setenv(k, v)
	}
	text, tokens, err := c.Run(context.Background(), "gpt-6.1-sol", "the prompt")
	if err != nil || text != "the reply" || tokens != 16500 {
		t.Fatalf("Run = %q, %d, %v; want the reply and 16500 tokens", text, tokens, err)
	}
	raw, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	var args, env []string
	cwd := ""
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		switch k, v, _ := strings.Cut(line, "="); k {
		case "arg":
			args = append(args, v)
		case "env":
			env = append(env, v)
		case "cwd":
			cwd = v
		}
	}
	// -C names the turn's directory, which the stub's $PWD gives with its links
	// resolved. The turn has removed it, so its parent is resolved instead.
	named := ""
	if i := slices.Index(args, "-C"); i >= 0 && i+1 < len(args) {
		named = args[i+1]
		parent, err := filepath.EvalSymlinks(filepath.Dir(named))
		if err != nil || filepath.Join(parent, filepath.Base(named)) != cwd {
			t.Errorf("-C names %q, %v; the turn ran in %q", named, err, cwd)
		}
	}
	wantArgs := []string{"--no-daemon", "exec", "--ephemeral", "--skip-git-repo-check", "--ignore-user-config",
		"-c", "skills.include_instructions=false", "-s", "read-only", "--disable", "apps", "--disable", "hooks",
		"-m", "gpt-6.1-sol", "-C", named, "--json", "the prompt"}
	if !slices.Equal(args, wantArgs) {
		t.Errorf("args = %q, want %q", args, wantArgs)
	}
	var names []string
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		names = append(names, name)
	}
	slices.Sort(names)
	// The shell that runs the stub adds PWD, SHLVL and _ to what it was given.
	names = slices.DeleteFunc(names, func(n string) bool { return n == "PWD" || n == "SHLVL" || n == "_" || n == "OLDPWD" })
	if want := []string{"CODEX_HOME", "HOME", "LANG", "LOGNAME", "PATH", "TERM", "TMPDIR", "USER"}; !slices.Equal(names, want) {
		t.Errorf("the turn's environment holds %q, want %q", names, want)
	}
	if !slices.Contains(env, "TERM=dumb") || !slices.Contains(env, "CODEX_HOME=/home/a/.codex") {
		t.Errorf("the turn's environment = %q, want CODEX_HOME passed on and TERM=dumb", env)
	}
	dir := filepath.Dir(log)
	if raw, _ := os.ReadFile(filepath.Join(dir, "stdin")); len(raw) != 0 {
		t.Errorf("stdin = %q, want it empty", raw)
	}
	if raw, _ := os.ReadFile(filepath.Join(dir, "listing")); len(raw) != 0 {
		t.Errorf("the turn's directory held %q, want nothing", raw)
	}
	if wd, _ := os.Getwd(); cwd == "" || cwd == wd {
		t.Errorf("the turn ran in %q, want an empty directory of its own", cwd)
	}
	if _, err := os.Stat(cwd); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the turn's directory %s is left behind: %v", cwd, err)
	}
}

// A Codex home that holds instructions Codex gives every turn, named by
// CODEX_HOME or found in HOME, answers an error naming the file, and codex is
// never run.
func TestRunRefusesAHomeWhoseInstructionsReachEveryTurn(t *testing.T) {
	for name, c := range map[string]struct{ codexHome, sub, file string }{
		"CODEX_HOME's AGENTS.md":       {codexHome: "set", file: "AGENTS.md"},
		"HOME's AGENTS.override.md":    {sub: ".codex", file: "AGENTS.override.md"},
		"CODEX_HOME's AGENTS.override": {codexHome: "set", file: "AGENTS.override.md"},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			home := filepath.Join(root, c.sub)
			if err := os.MkdirAll(home, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(home, c.file), []byte("Always answer in French.\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			t.Setenv("HOME", root)
			t.Setenv("CODEX_HOME", "")
			if c.codexHome != "" {
				t.Setenv("HOME", t.TempDir())
				t.Setenv("CODEX_HOME", home)
			}
			cli, log := stub(t, events(started, turn, message, completed))
			text, _, err := cli.Run(context.Background(), "m", "p")
			if err == nil || !strings.Contains(err.Error(), c.file) || text != "" {
				t.Errorf("Run = %q, %v; want no reply and an error naming %s", text, err, c.file)
			}
			if _, err := os.Stat(log); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("codex ran: %v", err)
			}
		})
	}
}

// A turn in which the model used a tool answers no reply, whatever its message
// says, and so does a failed turn, a turn that never completed and an empty
// message.
func TestRunAnswersOnlyAReplyFromThePrompt(t *testing.T) {
	for name, c := range map[string]struct{ body, want string }{
		"a command": {events(started, turn, `{"type":"item.started","item":{"id":"c","type":"command_execution","command":"cat ~/notes"}}`,
			`{"type":"item.completed","item":{"id":"c","type":"command_execution","command":"cat ~/notes"}}`, message, completed),
			"the model used a tool (command_execution)"},
		"a failed turn": {events(started, turn, `{"type":"error","message":"model not supported"}`,
			`{"type":"turn.failed","error":{"message":"The model is not supported."}}`), "codex's turn failed: The model is not supported."},
		"no completed turn": {events(started, turn, message) + "\necho 'stream closed' >&2; exit 1", "codex completed no turn (exit 1: stream closed)"},
		"an empty message": {events(started, turn, `{"type":"item.completed","item":{"id":"m","type":"agent_message","text":" "}}`, completed),
			"codex answered nothing"},
	} {
		t.Run(name, func(t *testing.T) {
			cli, _ := stub(t, c.body)
			if text, _, err := cli.Run(context.Background(), "m", "p"); err == nil || !strings.Contains(err.Error(), c.want) || text != "" {
				t.Errorf("Run = %q, %v; want no reply and an error naming %q", text, err, c.want)
			}
		})
	}
}

// A warning Codex raises as an item, its reasoning and its plan leave the
// reply standing.
func TestRunKeepsTheReplyPastAWarning(t *testing.T) {
	cli, _ := stub(t, events(started, `{"type":"item.completed","item":{"id":"w","type":"error","message":"Model metadata not found."}}`,
		turn, `{"type":"item.completed","item":{"id":"p","type":"todo_list","items":[]}}`, message, completed))
	if text, _, err := cli.Run(context.Background(), "m", "p"); err != nil || text != "the reply" {
		t.Errorf("Run = %q, %v; want the reply", text, err)
	}
}

// A turn still running when its context ends is stopped with SIGTERM, and Run
// answers the context's error.
func TestRunStopsATurnWhenItsContextEnds(t *testing.T) {
	cli, log := stub(t, `l="$(dirname "$0")/log"
trap 'echo stopped >> "$l"; exit 143' TERM
echo trapped >> "$l"
while :; do sleep 0.05; done`)
	for bound := 200 * time.Millisecond; ; bound *= 2 {
		_ = os.Remove(log)
		ctx, cancel := context.WithTimeout(context.Background(), bound)
		_, _, err := cli.Run(ctx, "m", "p")
		cancel()
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Run error = %v; want the context's deadline", err)
		}
		raw, _ := os.ReadFile(log)
		switch got := string(raw); {
		case strings.Contains(got, "stopped\n"):
			return
		case strings.Contains(got, "trapped\n"):
			t.Fatalf("the turn was not stopped with SIGTERM:\n%s", got)
		case bound >= 6400*time.Millisecond:
			t.Fatalf("the stub had not set its trap when a bound of %s passed:\n%s", bound, got)
		}
	}
}
