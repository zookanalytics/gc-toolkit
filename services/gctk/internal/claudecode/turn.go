package claudecode

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

// turnEnv names the variables a turn takes from its caller's environment: the
// account's home and Claude Code's config directory, which sign the call in,
// the user, the path the CLI is found on, the temporary directory and the
// locale. Every other variable stays behind, so nothing of the session that
// runs gctk reaches the turn.
var turnEnv = []string{"HOME", "USER", "LOGNAME", "PATH", "TMPDIR", "LANG", "CLAUDE_CONFIG_DIR"}

// Run answers prompt in one turn of model, run clean: `claude -p` in a fresh
// empty directory, under an environment of turnEnv alone, with Claude Code's
// customizations off (--safe-mode: CLAUDE.md, skills, plugins, hooks, MCP
// servers, custom commands and agents), no settings files (--restricted), no
// tools, MCP servers or slash commands, no transcript, and one turn. The prompt
// goes on standard input. It returns the reply's text and the tokens the turn
// used. Once ctx ends, the call is stopped with SIGTERM, then killed after a
// short grace, and Run answers ctx's error.
func (c *CLI) Run(ctx context.Context, model, prompt string) (string, int, error) {
	dir, err := os.MkdirTemp("", "gctk-turn-")
	if err != nil {
		return "", 0, fmt.Errorf("the turn's empty directory was not made: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	cmd := exec.CommandContext(ctx, c.bin, "-p", "--safe-mode", "--restricted", "--strict-mcp-config",
		"--disable-slash-commands", "--no-session-persistence", "--tools", "", "--model", model,
		"--max-turns", "1", "--output-format", "json")
	cmd.Dir = dir
	cmd.Env = append(only(os.Environ(), turnEnv), "TERM=dumb")
	cmd.Stdin = strings.NewReader(prompt)
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = stopGrace
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	runErr := cmd.Run()
	if ctx.Err() != nil {
		return "", 0, fmt.Errorf("claude did not answer: %w", ctx.Err())
	}
	var res struct {
		Subtype string `json:"subtype"`
		IsError bool   `json:"is_error"`
		Result  string `json:"result"`
		Usage   struct {
			Input         int `json:"input_tokens"`
			CacheCreation int `json:"cache_creation_input_tokens"`
			CacheRead     int `json:"cache_read_input_tokens"`
			Output        int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(stdout.Bytes()), &res); err != nil {
		return "", 0, fmt.Errorf("claude printed no result (%s)", failure(runErr, stderr.String()))
	}
	if res.IsError || res.Subtype != "success" {
		return "", 0, fmt.Errorf("claude's turn ended %q: %s", res.Subtype, firstLine(res.Result))
	}
	text := strings.TrimSpace(res.Result)
	if text == "" {
		return "", 0, errors.New("claude answered nothing")
	}
	u := res.Usage
	return text, u.Input + u.CacheCreation + u.CacheRead + u.Output, nil
}

// only is the entries of env whose names are listed.
func only(env, names []string) []string {
	out := make([]string, 0, len(names))
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		for _, n := range names {
			if name == n {
				out = append(out, kv)
				break
			}
		}
	}
	return out
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return line
}
