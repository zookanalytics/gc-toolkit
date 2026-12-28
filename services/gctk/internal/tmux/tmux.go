// Package tmux is gctk's adapter to the tmux server a session's pane runs in
// (docs/gctk-architecture.md, "The adapters"). Gas City runs each session in a
// tmux session of its own, and every process the session's pane runs, an
// agent's hook among them, inherits TMUX, which names the server, and
// TMUX_PANE, which names the pane. The adapter reaches that pane's session
// alone, through the tmux on PATH with the server TMUX names, as a tmux command
// run in the pane reaches it, so it looks nothing up. tmux/fake is a session in
// memory, so a domain's rules about what it writes are tested with no server.
package tmux

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Session is the tmux session of the pane a process runs in. A write ends once
// its ctx does, and a write whose ctx is already done fails and changes nothing.
type Session interface {
	// SetOption sets the session's user option name, such as @name, to value.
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

func (p paneSession) SetOption(ctx context.Context, name, value string) error {
	return p.run(ctx, "set-option", "-t", p.pane, name, value)
}

func (p paneSession) UnsetOption(ctx context.Context, name string) error {
	return p.run(ctx, "set-option", "-u", "-t", p.pane, name)
}

// run runs one tmux command against the server Own read, which tmux takes from
// TMUX when no socket is named, and ends it once ctx does.
func (p paneSession) run(ctx context.Context, args ...string) error {
	cmd := exec.CommandContext(ctx, "tmux", args...)
	cmd.Env = append(os.Environ(), "TMUX="+p.server)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		why := strings.Join(strings.Fields(stderr.String()), " ")
		if why == "" {
			why = err.Error()
		}
		return fmt.Errorf("tmux %s failed: %s", strings.Join(args, " "), why)
	}
	return nil
}
