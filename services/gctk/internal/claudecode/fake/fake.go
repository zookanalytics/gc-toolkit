// Package fake is the Claude Code adapter's fake: it records each ask and
// each turn and answers as its test says.
package fake

import (
	"context"
	"fmt"
	"sync"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/claudecode"
)

// Claude is an in-memory claudecode.Claude, safe for concurrent use.
type Claude struct {
	// Dirs is the memory directory each directory's ask answers, and Errs the
	// error each fails with. A directory in neither answers an error.
	Dirs map[string]string
	Errs map[string]error
	// Version is the version every answer names.
	Version string
	// OnAsk, when set, runs before an ask answers, as the ask's side effects.
	OnAsk func(claudecode.Ask)
	// Reply and Tokens are what every turn answers, and TurnErr the error it
	// fails with instead. With Stall set, a turn answers nothing until its
	// context ends, and then answers the context's error.
	Reply   string
	Tokens  int
	TurnErr error
	Stall   bool

	mu    sync.Mutex
	asks  []claudecode.Ask
	turns []Turn
}

// Turn is one turn Run was asked for.
type Turn struct {
	Model, Prompt string
}

var _ claudecode.Claude = (*Claude)(nil)

// MemoryDir records a and answers it.
func (c *Claude) MemoryDir(a claudecode.Ask) (claudecode.Answer, error) {
	c.mu.Lock()
	c.asks = append(c.asks, a)
	on := c.OnAsk
	c.mu.Unlock()
	if on != nil {
		on(a)
	}
	if err, ok := c.Errs[a.Dir]; ok {
		return claudecode.Answer{}, err
	}
	dir, ok := c.Dirs[a.Dir]
	if !ok {
		return claudecode.Answer{}, fmt.Errorf("fake claude: no answer for %s", a.Dir)
	}
	return claudecode.Answer{Dir: dir, Version: c.Version}, nil
}

// Asks returns every ask, in order.
func (c *Claude) Asks() []claudecode.Ask {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]claudecode.Ask(nil), c.asks...)
}

// Run records the turn and answers it.
func (c *Claude) Run(ctx context.Context, model, prompt string) (string, int, error) {
	c.mu.Lock()
	c.turns = append(c.turns, Turn{Model: model, Prompt: prompt})
	c.mu.Unlock()
	if c.Stall {
		<-ctx.Done()
		return "", 0, ctx.Err()
	}
	if c.TurnErr != nil {
		return "", 0, c.TurnErr
	}
	return c.Reply, c.Tokens, nil
}

// Turns returns every turn, in order.
func (c *Claude) Turns() []Turn {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]Turn(nil), c.turns...)
}
