// Package fake is the tmux adapter's fake: a session in memory, whose user
// options a test reads and whose reads and writes fail as the test sets.
package fake

import (
	"context"
	"sync"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/tmux"
)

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
