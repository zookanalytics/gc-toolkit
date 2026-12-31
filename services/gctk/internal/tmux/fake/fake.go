// Package fake is the tmux adapter's fake: a server in memory whose clients
// and session environments a test sets, starting from a listing the real
// server printed. A change a test makes stands for the write that makes it on
// a real server: SetMeta for a set-environment on a session, which every client
// of that session reads, Switch for a client moved to another session, and
// Leave for a client that exits. Detach removes the one client it names, as
// detach-client does. It is also a session in memory, whose user options a
// test reads and whose reads and writes fail as the test sets.
package fake

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/tmux"
)

// Server is an in-memory tmux.Server, safe for concurrent use.
type Server struct {
	mu       sync.Mutex
	clients  []client
	env      map[string]map[string]string
	errs     []error
	detachFn func(terminal string) error
	reads    int
	detached []string
}

type client struct{ terminal, session string }

var _ tmux.Server = (*Server)(nil)

// Recorded returns a server holding the clients a list-clients with
// tmux.Format(keys...) printed as listing, each one's session holding the
// values its row read for keys. A listing that does not read is an error.
func Recorded(listing string, keys ...string) (*Server, error) {
	rows, err := tmux.ParseClients(listing, keys...)
	if err != nil {
		return nil, err
	}
	s := &Server{env: map[string]map[string]string{}}
	for _, r := range rows {
		s.clients = append(s.clients, client{terminal: r.Terminal, session: r.Session})
		for k, v := range r.Meta {
			if v != "" {
				s.set(r.Session, k, v)
			}
		}
	}
	return s, nil
}

func (s *Server) set(session, key, value string) {
	if s.env[session] == nil {
		s.env[session] = map[string]string{}
	}
	s.env[session][key] = value
}

// SetMeta sets key in session's environment, as Gas City's SetMeta does with
// `tmux set-environment -t <session> <key> <value>`.
func (s *Server) SetMeta(session, key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.set(session, key, value)
}

// Attach adds a client on terminal that shows session, as an attach-session
// from that terminal does.
func (s *Server) Attach(terminal, session string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clients = append(s.clients, client{terminal: terminal, session: session})
}

// Switch moves the client on terminal to session, as a switch-client does.
func (s *Server) Switch(terminal, session string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.clients {
		if s.clients[i].terminal == terminal {
			s.clients[i].session = session
		}
	}
}

// Leave removes the client on terminal, as a client that exits leaves the
// server's list.
func (s *Server) Leave(terminal string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clients = slices.DeleteFunc(s.clients, func(c client) bool { return c.terminal == terminal })
}

// FailReads has the next len(errs) reads fail, each with the next error.
func (s *Server) FailReads(errs ...error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.errs = append(s.errs, errs...)
}

// OnDetach, when set, answers each Detach in place of the fake's own: a nil
// it returns detaches the client as Detach does, and an error fails the
// Detach with nothing changed.
func (s *Server) OnDetach(fn func(terminal string) error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.detachFn = fn
}

// Clients answers as a list-clients does: each client's terminal and session,
// and each key from that session's environment.
func (s *Server) Clients(_ context.Context, keys ...string) ([]tmux.Client, error) {
	if _, err := tmux.Format(keys...); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reads++
	if len(s.errs) > 0 {
		err := s.errs[0]
		s.errs = s.errs[1:]
		return nil, err
	}
	out := make([]tmux.Client, 0, len(s.clients))
	for _, c := range s.clients {
		meta := make(map[string]string, len(keys))
		for _, k := range keys {
			meta[k] = s.env[c.session][k]
		}
		out = append(out, tmux.Client{Terminal: c.terminal, Session: c.session, Meta: meta})
	}
	return out, nil
}

// Detach removes the client on terminal, leaving its session and every other
// client. A terminal no client runs on is an error, as detach-client's "can't
// find client".
func (s *Server) Detach(_ context.Context, terminal string) error {
	s.mu.Lock()
	fn := s.detachFn
	s.mu.Unlock()
	if fn != nil {
		if err := fn(terminal); err != nil {
			return err
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.clients, func(c client) bool { return c.terminal == terminal })
	if i < 0 {
		return fmt.Errorf("tmux detach-client: can't find client: %s", terminal)
	}
	s.clients = slices.Delete(s.clients, i, i+1)
	s.detached = append(s.detached, terminal)
	return nil
}

// Reads is how many reads of the clients the server has taken, the ones it
// failed among them.
func (s *Server) Reads() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.reads
}

// Detached lists each terminal Detach detached, in order.
func (s *Server) Detached() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.detached)
}

// Session is an in-memory tmux.Session, safe for concurrent use. A read or a
// write whose context is done fails with the context's error, and the write
// changes nothing, as the adapter's do.
type Session struct {
	// Err, when set, fails every write with it, and the write changes nothing.
	Err error
	// ReadErr, when set, fails every read with it.
	ReadErr error

	mu      sync.Mutex
	options map[string]string
	writes  int
}

var _ tmux.Session = (*Session)(nil)

// New returns a session that holds the options given, name then value.
func New(options map[string]string) *Session {
	s := &Session{options: map[string]string{}}
	for k, v := range options {
		s.options[k] = v
	}
	return s
}

// ShowOption is name's value, and whether the session holds it.
func (s *Session) ShowOption(ctx context.Context, name string) (string, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return "", false, err
	}
	if s.ReadErr != nil {
		return "", false, s.ReadErr
	}
	v, ok := s.options[name]
	return v, ok, nil
}

// SetOption sets name to value.
func (s *Session) SetOption(ctx context.Context, name, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.writes++
	if err := s.refusal(ctx); err != nil {
		return err
	}
	s.options[name] = value
	return nil
}

// UnsetOption removes name.
func (s *Session) UnsetOption(ctx context.Context, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.writes++
	if err := s.refusal(ctx); err != nil {
		return err
	}
	delete(s.options, name)
	return nil
}

// refusal is the error a write fails with, nil when it lands.
func (s *Session) refusal(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return s.Err
}

// Option is name's value, and whether the session holds it.
func (s *Session) Option(name string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.options[name]
	return v, ok
}

// Writes is how many writes the session was asked for, failed ones included.
func (s *Session) Writes() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writes
}
