// Package codex is gctk's adapter for the Codex CLI: it asks a model for one
// clean turn (docs/gctk-architecture.md, "The adapters").
package codex

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

// Codex is the Codex CLI as one gctk process asks it.
type Codex interface {
	// Run answers prompt in one clean turn of model: the reply's text and the
	// tokens the turn used. An error is a turn that did not answer, ctx's own
	// once ctx ends.
	Run(ctx context.Context, model, prompt string) (string, int, error)
}

// CLI asks the codex on PATH.
type CLI struct {
	bin string
}

var _ Codex = (*CLI)(nil)

// New returns the adapter over the codex on PATH.
func New() *CLI { return &CLI{bin: "codex"} }

const stopGrace = 2 * time.Second

// turnEnv names the variables a turn takes from its caller's environment: the
// account's home and Codex's own home, which sign the call in, the user, the
// path the CLI is found on, the temporary directory and the locale. Every other
// variable stays behind, so nothing of the session that runs gctk reaches the
// turn.
var turnEnv = []string{"HOME", "USER", "LOGNAME", "PATH", "TMPDIR", "LANG", "CODEX_HOME"}

// homeInstructions are the files in the account's Codex home whose text Codex
// gives every turn it runs from that home. No setting of the CLI leaves them
// out, and the turn signs in from that home, so a home that holds one runs no
// clean turn.
var homeInstructions = []string{"AGENTS.override.md", "AGENTS.md"}

// quiet are the items a turn may hold besides its reply: the model's
// reasoning, its plan and a warning Codex itself raises. Any other item, such
// as a command it ran or a file it read, is a tool the model used.
var quiet = []string{"reasoning", "todo_list", "error"}

// Run answers prompt in one turn of model, run clean: `codex exec` on no
// daemon, its session kept nowhere, in a fresh empty directory that is no git
// repository, under the read-only sandbox, with the account's settings file
// unread, its skills unlisted, its apps and hooks off and an environment of
// turnEnv alone. A Codex home that holds instructions Codex gives every turn
// answers an error before any call. The prompt is its argument and its
// standard input is empty, since Codex waits for standard input to end. It
// reads the turn's events: the last message is the reply and the completed
// turn's usage its tokens. A turn in which the model used a tool answers an
// error, so a reply built from anything but the prompt never comes back. Once
// ctx ends, the call is stopped with SIGTERM, then killed after a short grace,
// and Run answers ctx's error.
func (c *CLI) Run(ctx context.Context, model, prompt string) (string, int, error) {
	home := os.Getenv("CODEX_HOME")
	if home == "" {
		home = filepath.Join(os.Getenv("HOME"), ".codex")
	}
	for _, name := range homeInstructions {
		if fi, err := os.Stat(filepath.Join(home, name)); err == nil && !fi.IsDir() {
			return "", 0, fmt.Errorf("the account's Codex home %s holds %s, which Codex gives every turn, so no clean turn runs", home, name)
		}
	}
	dir, err := os.MkdirTemp("", "gctk-turn-")
	if err != nil {
		return "", 0, fmt.Errorf("the turn's empty directory was not made: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	cmd := exec.CommandContext(ctx, c.bin, "--no-daemon", "exec", "--ephemeral", "--skip-git-repo-check",
		"--ignore-user-config", "-c", "skills.include_instructions=false",
		"-s", "read-only", "--disable", "apps", "--disable", "hooks", "-m", model, "-C", dir, "--json", prompt)
	cmd.Dir = dir
	cmd.Env = append(only(os.Environ(), turnEnv), "TERM=dumb")
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = stopGrace
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	runErr := cmd.Run()
	if ctx.Err() != nil {
		return "", 0, fmt.Errorf("codex did not answer: %w", ctx.Err())
	}
	return reply(&stdout, runErr, stderr.String())
}

// reply is what a turn's events answer.
func reply(events *bytes.Buffer, runErr error, stderr string) (string, int, error) {
	var text, failed, tool string
	tokens, completed := 0, false
	sc := bufio.NewScanner(events)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		var ev struct {
			Type    string `json:"type"`
			Message string `json:"message"`
			Error   struct {
				Message string `json:"message"`
			} `json:"error"`
			Item struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"item"`
			Usage struct {
				Input  int `json:"input_tokens"`
				Output int `json:"output_tokens"`
			} `json:"usage"`
		}
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			continue
		}
		switch ev.Type {
		case "item.started", "item.updated", "item.completed":
			switch {
			case ev.Item.Type == "agent_message":
				if ev.Type == "item.completed" {
					text = ev.Item.Text
				}
			case !slices.Contains(quiet, ev.Item.Type) && tool == "":
				tool = ev.Item.Type
			}
		case "turn.completed":
			completed, tokens = true, ev.Usage.Input+ev.Usage.Output
		case "turn.failed":
			failed = ev.Error.Message
		case "error":
			if failed == "" {
				failed = ev.Message
			}
		}
	}
	switch {
	case failed != "":
		return "", 0, fmt.Errorf("codex's turn failed: %s", failed)
	case tool != "":
		return "", 0, fmt.Errorf("the model used a tool (%s), so its reply is not from the prompt alone", tool)
	case !completed:
		return "", 0, fmt.Errorf("codex completed no turn (%s)", failure(runErr, stderr))
	case strings.TrimSpace(text) == "":
		return "", 0, errors.New("codex answered nothing")
	}
	return strings.TrimSpace(text), tokens, nil
}

// only is the entries of env whose names are listed.
func only(env, names []string) []string {
	out := make([]string, 0, len(names))
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		if slices.Contains(names, name) {
			out = append(out, kv)
		}
	}
	return out
}

// failure is why a run completed no turn, in one line.
func failure(err error, stderr string) string {
	lines := strings.Split(strings.TrimSpace(stderr), "\n")
	last := strings.TrimSpace(lines[len(lines)-1])
	var ee *exec.ExitError
	switch {
	case err == nil && last == "":
		return "it exited 0"
	case err == nil:
		return "it exited 0: " + last
	case errors.As(err, &ee) && last != "":
		return fmt.Sprintf("exit %d: %s", ee.ExitCode(), last)
	case errors.As(err, &ee):
		return fmt.Sprintf("exit %d", ee.ExitCode())
	}
	return err.Error()
}
