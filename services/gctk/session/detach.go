package session

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/conversation"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/host"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/tmux"
)

// The session metadata the watch reads, each a key Gas City keeps in a
// session's tmux environment. GC_SESSION_ID names the Gas City session a tmux
// session runs, which Gas City writes at each start (RuntimeEnv in
// internal/session/lifecycle.go) and reads to tell its sessions apart
// (runtimeSessionMatchesBead in internal/session/manager.go). GC_DRAIN_ACK is
// the session's acknowledgement of its stop, which `gc runtime drain-ack` sets
// (providerDrainOps.setDrainAck in cmd/gc/cmd_runtime_drain.go), all at
// gastownhall/gascity a389789c52, and which a converse sitting's terminal
// title shows as "done".
const (
	sessionIDMeta = "GC_SESSION_ID"
	drainAckMeta  = "GC_DRAIN_ACK"
)

// The watch samples a sitting's end, since neither half of it is an event the
// watch can wait on: Gas City's events name no acknowledgement, and a store
// read is the only way to the conversation.
//
// MarkEvery is how often the watch reads its client's row, the mark with it.
// Gas City refuses the stop an acknowledgement asks for while a client is
// attached, and tries it again after waits of 10 seconds, then 20, doubling up
// to 5 minutes (vetoBackoff in cmd/gc/allocator_backoff.go at
// gastownhall/gascity a389789c52). Noticing the mark within 2 seconds, then a
// conversation read and the detach, lets the stop go at the first retry. A
// value past about 10 seconds holds the stop to the second retry, 20 seconds
// later, so the window stays longer, and a value under a second runs tmux more
// often for nothing the operator would see.
//
// ConversationEvery is how often the watch reads the conversation again while
// the mark stands and the conversation still reads as its sitting's, as it
// does once an operator acknowledges a sitting's stop from outside it, or a
// sitting that stays acknowledges its own. A later sign-off sets no new mark,
// so only this read sees it. Gas City has backed its retries off by then, so a
// quicker read barely moves when the window goes. The value bounds how long
// the operator watches a finished sitting before the tab leaves, and costs one
// store read per such tab each time.
const (
	MarkEvery         = 2 * time.Second
	ConversationEvery = 10 * time.Second
)

// Machine is the machine as the watch asks it: this process, and the process
// table's row for it, which names its controlling terminal. host.Host meets it.
type Machine interface {
	Pid() int
	Proc(pid int) (host.Proc, bool)
}

// Ending is how a watch ended without an error.
type Ending int

const (
	// Detached is a watch that detached its client once the sitting ended.
	Detached Ending = iota + 1
	// Left is a watch whose client left the server on its own, as it does
	// when the operator detaches it or the session ends under it.
	Left
)

// Watch is one terminal's watch on the sitting it is attached to. It finds
// the terminal's client on the city's tmux server and detaches that client
// once the sitting has ended: its session has acknowledged its stop, and the
// conversation it held reads as ended (conversation.Ended). It detaches no
// other client, and stops, closes or kills nothing, so Gas City's own stop
// goes ahead once no client holds it.
type Watch struct {
	// Machine names this process's controlling terminal, the one the client
	// to watch runs on.
	Machine Machine
	// Server is the tmux server the city's sessions run on.
	Server tmux.Server
	// Open opens the ledger over the store that holds the conversation. The
	// watch opens it at its first read of the conversation, and again after an
	// open that failed.
	Open func(ctx context.Context) (*ledger.Ledger, error)
	// Session is the Gas City session the terminal is attached to, and
	// Conversation the conversation its sitting holds.
	Session, Conversation string

	store *ledger.Ledger
}

// Run watches until the sitting ends, its client leaves the server, or ctx
// ends. A watch trusts the mark only on a row that names its terminal and
// the sitting's session, so a client the operator moved to another session is
// kept. The exception is a move in the span between the read of the row that
// showed the mark and the detach, a span that holds one read of the
// conversation: the detach finds the client where it moved and detaches it
// from there. The tab shows that detach at once, nothing stops the session it
// was detached from, and attaching again brings the tab back to it. A read of
// the clients that fails ends the watch with its error, since
// the server it reads is the one the client is attached to. A read of the
// conversation that fails keeps the client and reads again after
// ConversationEvery.
func (w *Watch) Run(ctx context.Context) (Ending, error) {
	terminal, err := w.terminal()
	if err != nil {
		return 0, err
	}
	seen := false
	// read is when the conversation was last read while the mark stood, zero
	// while the mark has not stood on the client's row since that read.
	var read time.Time
	for {
		clients, err := w.Server.Clients(ctx, sessionIDMeta, drainAckMeta)
		if err != nil {
			if ctx.Err() != nil {
				return 0, ctx.Err()
			}
			return 0, fmt.Errorf("the clients on the city's tmux server did not read: %w", err)
		}
		row, found := clientOn(clients, terminal)
		switch {
		case !found && seen:
			return Left, nil
		case !found:
		case row.Meta[sessionIDMeta] != w.Session || row.Meta[drainAckMeta] == "":
			seen = true
			read = time.Time{}
		default:
			seen = true
			if read.IsZero() || time.Since(read) >= ConversationEvery {
				read = time.Now()
				if w.ended(ctx) {
					if err := w.Server.Detach(ctx, terminal); err != nil {
						return 0, fmt.Errorf("the sitting on session %s has ended, but its client on %s did not detach: %w", w.Session, terminal, err)
					}
					return Detached, nil
				}
			}
		}
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-time.After(MarkEvery):
		}
	}
}

// terminal is the terminal this process runs on, as tmux names a client's.
func (w *Watch) terminal() (string, error) {
	p, ok := w.Machine.Proc(w.Machine.Pid())
	if !ok {
		return "", errors.New("the process table does not name this process, so the terminal its client runs on is not known")
	}
	if p.Terminal == "" {
		return "", errors.New("this process runs on no terminal, so no client of the sitting runs on its terminal")
	}
	return "/dev/" + p.Terminal, nil
}

// clientOn is the client that runs on terminal, when one does.
func clientOn(clients []tmux.Client, terminal string) (tmux.Client, bool) {
	for _, c := range clients {
		if c.Terminal == terminal {
			return c, true
		}
	}
	return tmux.Client{}, false
}

// ended reads the conversation fresh from its store and reports whether it
// reads as ended. A read that fails reads as not ended.
func (w *Watch) ended(ctx context.Context) bool {
	if w.store == nil {
		l, err := w.Open(ctx)
		if err != nil {
			return false
		}
		w.store = l
	}
	recs, err := w.store.Find(ledger.ByID(w.Conversation).WithClosed())
	if err != nil {
		return false
	}
	for _, r := range recs {
		if r.ID == w.Conversation {
			return conversation.Ended(r.Status(), r.Assignee())
		}
	}
	return false
}
