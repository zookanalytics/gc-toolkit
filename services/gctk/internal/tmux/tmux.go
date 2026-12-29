// Package tmux is gctk's adapter to the tmux server a session's pane runs in
// (docs/gctk-architecture.md, "The adapters"). Gas City runs each session in a
// tmux session of its own, and every process the session's pane runs, an
// agent's hook among them, inherits TMUX, which names the server, and
// TMUX_PANE, which names the pane. The adapter reaches that pane's session
// alone, through the tmux on PATH with the server TMUX names, as a tmux command
// run in the pane reaches it, so it looks nothing up. tmux/fake is a session in
// memory, so a domain's rules about what it reads and writes are tested with no
// server.
package tmux

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Session is the tmux session of the pane a process runs in. A read or a write
// ends once its ctx does, and a write whose ctx is already done fails and
// changes nothing.
type Session interface {
	// ShowOption is the session's user option name, such as @name, and whether
	// the session holds it. An option set to the empty string is held.
	ShowOption(ctx context.Context, name string) (string, bool, error)
	// SetOption sets the session's user option name to value.
	SetOption(ctx context.Context, name, value string) error
	// UnsetOption removes the session's user option name. Removing one the
	// session does not hold succeeds, as tmux's removal does.
	UnsetOption(ctx context.Context, name string) error
}

// Own is the session of the pane this process runs in, the pane TMUX_PANE names
// on the server TMUX names, as getenv reads them. It is false when either is
// empty, as it is outside tmux.
func Own(getenv func(string) string) (Session, bool) {
	server, pane := getenv("TMUX"), getenv("TMUX_PANE")
	if server == "" || pane == "" {
		return nil, false
	}
	return paneSession{server: server, pane: pane}, true
}

// paneSession reaches a pane's session through the pane: tmux resolves a pane
// target of a session option to the session that holds the pane.
type paneSession struct{ server, pane string }

// ShowOption reads the option with show-options -q, which prints nothing for an
// option the session does not hold, and the value and a newline for one it
// holds, an empty value among them. -q prints nothing for a pane the server
// does not hold either, so such a pane's option reads as not held, and a write
// to it fails.
func (p paneSession) ShowOption(ctx context.Context, name string) (string, bool, error) {
	out, err := p.run(ctx, "show-options", "-q", "-v", "-t", p.pane, name)
	if err != nil || out == "" {
		return "", false, err
	}
	return strings.TrimSuffix(out, "\n"), true, nil
}

func (p paneSession) SetOption(ctx context.Context, name, value string) error {
	_, err := p.run(ctx, "set-option", "-t", p.pane, name, value)
	return err
}

func (p paneSession) UnsetOption(ctx context.Context, name string) error {
	_, err := p.run(ctx, "set-option", "-u", "-t", p.pane, name)
	return err
}

// run runs one tmux command against the server Own read, which tmux takes from
// TMUX when no socket is named, ends it once ctx does, and returns what it
// printed.
func (p paneSession) run(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "tmux", args...)
	cmd.Env = append(os.Environ(), "TMUX="+p.server)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		why := strings.Join(strings.Fields(stderr.String()), " ")
		if why == "" {
			why = err.Error()
		}
		return "", fmt.Errorf("tmux %s failed: %s", strings.Join(args, " "), why)
	}
	return stdout.String(), nil
}
