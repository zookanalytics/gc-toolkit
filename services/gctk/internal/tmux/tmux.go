// Package tmux is gctk's adapter to the tmux server Gas City runs the city's
// sessions on (docs/gctk-architecture.md, "The adapters"). It lists the clients
// attached to the server, each with the terminal it runs on, the session it
// shows and the session metadata a caller names, and it detaches one client by
// its terminal. Gas City keeps a session's metadata in the tmux session's
// environment, which its GetMeta reads and its SetMeta writes
// (internal/runtime/tmux/adapter.go at gastownhall/gascity a389789c52), so a
// read names a key Gas City writes there, such as GC_SESSION_ID or
// GC_DRAIN_ACK. City is the city's server, and tmux/fake is one in memory, so a
// domain's rules about clients are tested in Go with no tmux.
//
// It also reaches the session of the pane a process runs in, whose user
// options it sets and removes ([Own]). Every process a session's pane runs, an
// agent's hook among them, inherits TMUX, which names the server, and
// TMUX_PANE, which names the pane, so Own reaches that pane's session alone, as
// a tmux command run in the pane reaches it, and looks nothing up. tmux/fake
// holds such a session in memory too.
package tmux

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Server is a tmux server as one gctk process reaches it.
type Server interface {
	// Clients lists the clients attached to the server, each with the value of
	// each key named in its session's metadata. A read that does not answer is
	// an error, and so is a row that does not read.
	Clients(ctx context.Context, keys ...string) ([]Client, error)
	// Detach detaches the client that runs on terminal from its session, as
	// tmux's detach-client does: that client exits, and the session and its
	// other clients stay as they are.
	Detach(ctx context.Context, terminal string) error
}

// Client is one client attached to the server.
type Client struct {
	// Terminal is the terminal the client runs on, as tmux names it, such as
	// /dev/ttys036.
	Terminal string
	// Session is the name of the session the client shows.
	Session string
	// Meta holds each key the read named, with the value a tmux format reads
	// for it on the client: the session's environment, else the server's
	// global one, and "" when neither holds the key.
	Meta map[string]string
}

// key is a name a format can read from a session's environment. Holding a
// key to it keeps a caller's name from changing the format around it.
var key = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// City is the server Gas City runs the city's sessions on, reached through the
// tmux on PATH by the socket Gas City names the server by.
type City struct {
	socket string
	bin    string
}

var _ Server = (*City)(nil)

// New returns the server whose socket is socket: a path, which tmux's -S
// takes, or a name, which tmux's -L resolves under TMUX_TMPDIR as Gas City's
// own attach resolves it (SocketPath in
// internal/runtime/tmux/server_socket_probe.go at gastownhall/gascity
// a389789c52).
func New(socket string) *City { return &City{socket: socket, bin: "tmux"} }

// Clients runs one `tmux list-clients` whose format names each client's
// terminal, its session and each key.
func (c *City) Clients(ctx context.Context, keys ...string) ([]Client, error) {
	format, err := Format(keys...)
	if err != nil {
		return nil, err
	}
	out, err := c.run(ctx, "list-clients", "-F", format)
	if err != nil {
		return nil, err
	}
	return ParseClients(out, keys...)
}

// Detach runs one `tmux detach-client -t <terminal>`.
func (c *City) Detach(ctx context.Context, terminal string) error {
	if strings.TrimSpace(terminal) == "" {
		return errors.New("tmux detach-client: no terminal names the client to detach")
	}
	_, err := c.run(ctx, "detach-client", "-t", terminal)
	return err
}

// run runs one tmux command on the server. -N keeps it from starting a server
// where none runs.
func (c *City) run(ctx context.Context, args ...string) (string, error) {
	if strings.TrimSpace(c.socket) == "" {
		return "", errors.New("tmux: no socket names the city's server")
	}
	conn := []string{"-N", "-L", c.socket}
	if filepath.IsAbs(c.socket) {
		conn = []string{"-N", "-S", c.socket}
	}
	cmd := exec.CommandContext(ctx, c.bin, append(conn, args...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		why := strings.TrimSpace(stderr.String())
		if why == "" {
			why = err.Error()
		}
		return "", fmt.Errorf("tmux %s on %s: %s", args[0], c.socket, why)
	}
	return stdout.String(), nil
}

// Format is the list-clients format Clients reads: each client's terminal,
// its session, then each key, separated by tabs. A key that is not a name a
// format reads from an environment is an error.
func Format(keys ...string) (string, error) {
	f := "#{client_tty}\t#{client_session}"
	for _, k := range keys {
		if !key.MatchString(k) {
			return "", fmt.Errorf("tmux: %q is not a name a session's environment holds", k)
		}
		f += "\t#{" + k + "}"
	}
	return f, nil
}

// ParseClients reads the rows a list-clients with Format(keys...) prints, one
// client a line. A row without a terminal, or without one field for each part
// of the format, is an error, since it could be any client.
func ParseClients(out string, keys ...string) ([]Client, error) {
	var clients []Client
	for _, line := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if line == "" {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 2+len(keys) || f[0] == "" {
			return nil, fmt.Errorf("tmux list-clients printed a row that does not read: %q", line)
		}
		c := Client{Terminal: f[0], Session: f[1], Meta: make(map[string]string, len(keys))}
		for i, k := range keys {
			c.Meta[k] = f[2+i]
		}
		clients = append(clients, c)
	}
	return clients, nil
}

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
// on the server whose socket TMUX names, as getenv reads them. TMUX holds the
// socket's path, then the server's pid and the session's index, each after a
// comma, and tmux reads the path from it the same way. It is false when either
// is empty, as it is outside tmux.
func Own(getenv func(string) string) (Session, bool) {
	socket, _, _ := strings.Cut(getenv("TMUX"), ",")
	pane := getenv("TMUX_PANE")
	if socket == "" || pane == "" {
		return nil, false
	}
	return paneSession{server: New(socket), pane: pane}, true
}

// paneSession reaches a pane's session through the pane: tmux resolves a pane
// target of a session option to the session that holds the pane.
type paneSession struct {
	server *City
	pane   string
}

// ShowOption reads the option with show-options -q, which prints nothing for an
// option the session does not hold, and the value and a newline for one it
// holds, an empty value among them. -q prints nothing for a pane the server
// does not hold either, so such a pane's option reads as not held, and a write
// to it fails.
func (p paneSession) ShowOption(ctx context.Context, name string) (string, bool, error) {
	out, err := p.server.run(ctx, "show-options", "-q", "-v", "-t", p.pane, name)
	if err != nil || out == "" {
		return "", false, err
	}
	return strings.TrimSuffix(out, "\n"), true, nil
}

func (p paneSession) SetOption(ctx context.Context, name, value string) error {
	_, err := p.server.run(ctx, "set-option", "-t", p.pane, name, value)
	return err
}

func (p paneSession) UnsetOption(ctx context.Context, name string) error {
	_, err := p.server.run(ctx, "set-option", "-u", "-t", p.pane, name)
	return err
}
