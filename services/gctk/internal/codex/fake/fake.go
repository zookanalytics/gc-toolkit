// Package fake is the Codex adapter's fake: it records each turn and answers
// as its test says.
package fake

import (
	"context"
	"sync"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/codex"
)

// Codex is an in-memory codex.Codex, safe for concurrent use.
type Codex struct {
	// Reply and Tokens are what every turn answers, and Err the error it fails
	// with instead. With Stall set, a turn answers nothing until its context
	// ends, and then answers the context's error.
	Reply  string
	Tokens int
	Err    error
	Stall  bool

	mu    sync.Mutex
	turns []Turn
}

var _ codex.Codex = (*Codex)(nil)

// Turn is one turn Run was asked for.
type Turn struct {
	Model, Prompt string
}

// Run records the turn and answers it.
func (c *Codex) Run(ctx context.Context, model, prompt string) (string, int, error) {
	c.mu.Lock()
	c.turns = append(c.turns, Turn{Model: model, Prompt: prompt})
	c.mu.Unlock()
	if c.Stall {
		<-ctx.Done()
		return "", 0, ctx.Err()
	}
	if c.Err != nil {
		return "", 0, c.Err
	}
	return c.Reply, c.Tokens, nil
}

// Turns returns every turn, in order.
func (c *Codex) Turns() []Turn {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]Turn(nil), c.turns...)
}
