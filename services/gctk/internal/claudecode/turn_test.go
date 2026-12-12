package claudecode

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

const result = `{"type":"result","subtype":"success","is_error":false,"result":"  the reply\n","usage":{"input_tokens":2,"cache_creation_input_tokens":4000,"cache_read_input_tokens":600,"output_tokens":900}}`

// A turn is one `claude -p` with Claude Code's customizations, settings files,
// tools, MCP servers, slash commands and transcript off, on the model named,
// for one turn. It runs in an empty directory of its own, which it removes,
// under the account's variables alone, and the prompt is its standard input.
func TestRunAsksOneCleanTurn(t *testing.T) {
	c, log := stub(t, `cat > "$(dirname "$0")/stdin"; ls -A > "$(dirname "$0")/listing"
cat <<'EOF'
`+result+`
EOF`)
	for k, v := range map[string]string{
		"HOME": "/home/a", "USER": "a", "LOGNAME": "a", "TMPDIR": t.TempDir(), "LANG": "en_US.UTF-8",
		"CLAUDE_CONFIG_DIR": "/cfg", "CLAUDECODE": "1", "CLAUDE_CODE_SESSION_ID": "s", "GC_SESSION_ID": "gc-1",
		"GC_PROVIDER": "claude", "GC_CITY_PATH": "/city", "ANTHROPIC_API_KEY": "k", "TERM": "xterm",
	} {
		t.Setenv(k, v)
	}
	text, tokens, err := c.Run(context.Background(), "claude-opus-5-5", "the prompt\n")
	if err != nil || text != "the reply" || tokens != 5502 {
		t.Fatalf("Run = %q, %d, %v; want the reply and 5502 tokens", text, tokens, err)
	}
	got := logged(t, log)
	var args, env []string
	cwd := ""
	for _, line := range strings.Split(strings.TrimSpace(got), "\n") {
		switch k, v, _ := strings.Cut(line, "="); k {
		case "arg":
			args = append(args, v)
		case "env":
			env = append(env, v)
		case "cwd":
			cwd = v
		}
	}
	wantArgs := []string{"-p", "--safe-mode", "--restricted", "--strict-mcp-config", "--disable-slash-commands",
		"--no-session-persistence", "--tools", "", "--model", "claude-opus-5-5", "--max-turns", "1", "--output-format", "json"}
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
	if want := []string{"CLAUDE_CONFIG_DIR", "HOME", "LANG", "LOGNAME", "PATH", "TERM", "TMPDIR", "USER"}; !slices.Equal(names, want) {
		t.Errorf("the turn's environment holds %q, want %q", names, want)
	}
	if !slices.Contains(env, "TERM=dumb") || !slices.Contains(env, "HOME=/home/a") {
		t.Errorf("the turn's environment = %q, want HOME passed on and TERM=dumb", env)
	}
	dir := filepath.Dir(log)
	if raw, _ := os.ReadFile(filepath.Join(dir, "stdin")); string(raw) != "the prompt\n" {
		t.Errorf("stdin = %q, want the prompt", raw)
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

func TestRunFailsOnATurnThatDidNotAnswer(t *testing.T) {
	for body, want := range map[string]string{
		`echo '{"type":"result","subtype":"error_max_turns","is_error":true,"result":"Reached max turns (1)"}'`: `ended "error_max_turns": Reached max turns (1)`,
		`echo '{"type":"result","subtype":"success","is_error":true,"result":"Not logged in"}'`:                 `ended "success": Not logged in`,
		`echo '{"type":"result","subtype":"success","is_error":false,"result":"  "}'`:                           "claude answered nothing",
		`echo 'Invalid API key' >&2; exit 1`:                                                                    "printed no result (exit 1: Invalid API key)",
	} {
		c, _ := stub(t, body)
		if _, _, err := c.Run(context.Background(), "m", "p"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("stub %s: Run error = %v; want one naming %q", body, err, want)
		}
	}
}

// A turn still running when its context ends is stopped with SIGTERM, and Run
// answers the context's error.
func TestRunStopsATurnWhenItsContextEnds(t *testing.T) {
	c, log := stub(t, `l="$(dirname "$0")/log"
trap 'echo stopped >> "$l"; exit 143' TERM
echo trapped >> "$l"
while :; do sleep 0.05; done`)
	for bound := 200 * time.Millisecond; ; bound *= 2 {
		_ = os.Remove(log)
		ctx, cancel := context.WithTimeout(context.Background(), bound)
		_, _, err := c.Run(ctx, "m", "p")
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
