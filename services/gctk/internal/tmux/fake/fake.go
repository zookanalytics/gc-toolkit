// Package fake is the tmux adapter's fake: a session in memory, whose user
// options a test reads and whose writes fail as the test sets.
package fake

import (
	"context"
	"sync"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/tmux"
)

// Session is an in-memory tmux.Session, safe for concurrent use.
type Session struct {
	// Err, when set, fails every write with it, and the write changes nothing.
	Err error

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

// SetOption sets name to value.
func (s *Session) SetOption(_ context.Context, name, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.writes++
	if s.Err != nil {
		return s.Err
	}
	s.options[name] = value
	return nil
}

// UnsetOption removes name.
func (s *Session) UnsetOption(_ context.Context, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.writes++
	if s.Err != nil {
		return s.Err
	}
	delete(s.options, name)
	return nil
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
