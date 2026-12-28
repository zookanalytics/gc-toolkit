package session

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/host"
	hostfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/host/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	tmuxfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/tmux/fake"
)

// The clients the tests watch, from the listing the city's server printed
// (internal/tmux/testdata/list-clients.txt), which holds 10: a sitting that had
// acknowledged its stop, one that had not, and a seat. Each is its terminal,
// its tmux session and its Gas City session.
const (
	ackedTTY, ackedTmux, ackedID = "/dev/ttys036", "s-hq-wisp-bgt9a", "hq-wisp-bgt9a"
	liveTTY, liveTmux, liveID    = "/dev/ttys082", "s-hq-wisp-tlrc5", "hq-wisp-tlrc5"
	seatTmux                     = "gc-toolkit__mechanik"
	recordedClients              = 10
)

// The conversation the sittings hold, its sitting's alias, and the statuses
// and assignee it takes.
const (
	conv, alias                = "tk-c1", "gc-toolkit/gc-toolkit.tk-c1"
	opened, closed, inProgress = "open", "closed", "in_progress"
	human                      = "human"
)

// recorded is a server holding the clients the city's server listed.
func recorded(t *testing.T) *tmuxfake.Server {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "internal", "tmux", "testdata", "list-clients.txt"))
	if err != nil {
		t.Fatal(err)
	}
	srv, err := tmuxfake.Recorded(string(raw), sessionIDMeta, drainAckMeta)
	if err != nil {
		t.Fatal(err)
	}
	return srv
}

// watching is one watch and what it reads: the server, and the store that
// holds the conversation.
type watching struct {
	*Watch
	srv   *tmuxfake.Server
	store *fake.Store
	opens int
}

// watchOn is a watch from the terminal tty on Gas City session id, over the
// recorded server and a store whose conversation has status and assignee.
func watchOn(t *testing.T, tty, id, status, assignee string) *watching {
	t.Helper()
	m := hostfake.New()
	m.Terminal = strings.TrimPrefix(tty, "/dev/")
	w := &watching{srv: recorded(t), store: fake.New()}
	if status != "" {
		w.store.Put(fake.Bead{ID: conv, Title: "a conversation", Status: status, IssueType: "task", Assignee: assignee})
	}
	w.Watch = &Watch{Machine: m.Caller(), Server: w.srv, Session: id, Conversation: conv,
		Open: func(context.Context) (*ledger.Ledger, error) { w.opens++; return ledger.New(w.store), nil }}
	return w
}

// result is how a watch run in the background ended, and when.
type result struct {
	end   Ending
	err   error
	after time.Duration
}

// start runs the watch in the background until it ends or the window after
// the start passes.
func (w *watching) start(window time.Duration) <-chan result {
	done := make(chan result, 1)
	ctx, cancel := context.WithTimeout(context.Background(), window)
	go func() {
		defer cancel()
		began := time.Now()
		end, err := w.Run(ctx)
		done <- result{end, err, time.Since(began)}
	}()
	return done
}

// A sitting whose session has acknowledged its stop, and whose conversation
// closed or went back to the operator's queue, has ended: the watch detaches
// its own client at its first read, and leaves every other client attached.
func TestAWatchDetachesItsClientOnceTheSittingHasEnded(t *testing.T) {
	for _, tc := range []struct{ name, status, assignee string }{
		{"closed", closed, alias},
		{"closed by the operator", closed, human},
		{"back in the queue", opened, human},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w := watchOn(t, ackedTTY, ackedID, tc.status, tc.assignee)
				r := <-w.start(time.Hour)
				if r.err != nil || r.end != Detached || r.after != 0 {
					t.Fatalf("the watch ended %v, %v after %v: want Detached at once", r.end, r.err, r.after)
				}
				if got := w.srv.Detached(); !slices.Equal(got, []string{ackedTTY}) {
					t.Errorf("detached %v, want the watch's own client alone", got)
				}
				left, _ := w.srv.Clients(context.Background())
				if len(left) != recordedClients-1 {
					t.Errorf("%d clients are left, want every client but the watch's", len(left))
				}
			})
		})
	}
}

// window is how long a watch that keeps its client runs in a test.
const window = 61 * time.Second

// A sitting that has not ended keeps its client however long the watch runs:
// one at work, which has set no mark, one whose conversation it still holds
// in progress, one staying for work under its alias with its stop
// acknowledged, and one whose conversation does not read at all. The watch
// reads the client every MarkEvery and, once the mark stands, the
// conversation every ConversationEvery.
func TestAWatchKeepsASittingThatHasNotEnded(t *testing.T) {
	for _, tc := range []struct {
		name, tty, id, status, assignee string
		conversationReads               int
	}{
		{"at work, no mark", liveTTY, liveID, inProgress, alias, 0},
		{"no mark, back in the queue", liveTTY, liveID, opened, human, 0},
		{"acknowledged, still in progress", ackedTTY, ackedID, inProgress, alias, 7},
		{"acknowledged, staying for work", ackedTTY, ackedID, opened, alias, 7},
		{"acknowledged, no conversation in the store", ackedTTY, ackedID, "", "", 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w := watchOn(t, tc.tty, tc.id, tc.status, tc.assignee)
				r := <-w.start(window)
				if !errors.Is(r.err, context.DeadlineExceeded) || len(w.srv.Detached()) != 0 {
					t.Fatalf("the watch ended %v, %v and detached %v: want it watching still, nothing detached", r.end, r.err, w.srv.Detached())
				}
				if got, want := w.srv.Reads(), int(window/MarkEvery)+1; got != want {
					t.Errorf("the watch read the clients %d times in %v, want %d, one every %v", got, window, want, MarkEvery)
				}
				if got := len(w.store.Finds()); got != tc.conversationReads {
					t.Errorf("the watch read the conversation %d times in %v, want %d", got, window, tc.conversationReads)
				}
			})
		})
	}
}

// The mark set while the watch runs is read within MarkEvery, and a
// conversation that has already ended then detaches the client at once.
func TestAWatchSeesTheMarkWithinMarkEvery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watchOn(t, liveTTY, liveID, closed, alias)
		done := w.start(time.Hour)
		time.Sleep(7 * time.Second)
		w.srv.SetMeta(liveTmux, drainAckMeta, "1")
		r := <-done
		if r.err != nil || r.end != Detached || r.after != 8*time.Second {
			t.Fatalf("the watch ended %v, %v after %v: want Detached at the read after the mark, 8s in", r.end, r.err, r.after)
		}
	})
}

// A conversation that still reads as its sitting's when the mark stands is
// read again every ConversationEvery, so a sign-off that sets no new mark
// detaches the client at the next read.
func TestAWatchReadsTheConversationAgainWhileTheMarkStands(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watchOn(t, ackedTTY, ackedID, opened, alias)
		done := w.start(time.Hour)
		time.Sleep(25 * time.Second)
		w.store.Put(fake.Bead{ID: conv, Title: "a conversation", Status: closed, IssueType: "task", Assignee: alias})
		r := <-done
		if r.err != nil || r.end != Detached || r.after != 30*time.Second {
			t.Fatalf("the watch ended %v, %v after %v: want Detached at the conversation's read 30s in", r.end, r.err, r.after)
		}
		if got := len(w.store.Finds()); got != 4 {
			t.Errorf("the watch read the conversation %d times, want 4: at the start and every %v", got, ConversationEvery)
		}
		if w.opens != 1 {
			t.Errorf("the watch opened the store %d times, want once", w.opens)
		}
	})
}

// A mark the session lost and set again starts the conversation's reads over,
// so the read after a new mark comes at once.
func TestAMarkSetAgainReadsTheConversationAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watchOn(t, ackedTTY, ackedID, opened, alias)
		done := w.start(time.Hour)
		time.Sleep(3 * time.Second)
		w.srv.SetMeta(ackedTmux, drainAckMeta, "")
		w.store.Put(fake.Bead{ID: conv, Title: "a conversation", Status: opened, IssueType: "task", Assignee: human})
		time.Sleep(2 * time.Second)
		w.srv.SetMeta(ackedTmux, drainAckMeta, "1")
		r := <-done
		if r.err != nil || r.end != Detached || r.after != 6*time.Second {
			t.Fatalf("the watch ended %v, %v after %v: want Detached at the read after the new mark, 6s in", r.end, r.err, r.after)
		}
	})
}

// The watch trusts the mark only on a row that shows the sitting's session: a
// client the operator moved to another session is kept, even one whose
// session set the mark, until it shows the sitting's session again.
func TestAWatchTrustsTheMarkOnlyOnTheSittingsSession(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watchOn(t, ackedTTY, ackedID, closed, alias)
		w.srv.SetMeta(seatTmux, drainAckMeta, "1")
		w.srv.Switch(ackedTTY, seatTmux)
		done := w.start(time.Hour)
		time.Sleep(time.Minute + time.Second)
		if got := w.srv.Detached(); len(got) != 0 {
			t.Fatalf("detached %v from a session the watch does not watch", got)
		}
		w.srv.Switch(ackedTTY, ackedTmux)
		r := <-done
		if r.err != nil || r.end != Detached || r.after != 62*time.Second {
			t.Fatalf("the watch ended %v, %v after %v: want Detached at the read after the switch back, 62s in", r.end, r.err, r.after)
		}
	})
}

// A watch whose client is not on the server yet, as before its attach runs,
// waits for it, and one whose client left, as an operator's own detach or a
// session ended under it leaves it, ends at its next read with nothing
// detached.
func TestAWatchWaitsForItsClientAndEndsWhenItLeaves(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watchOn(t, "/dev/ttys099", liveID, inProgress, alias)
		done := w.start(time.Hour)
		time.Sleep(5 * time.Second)
		w.srv.Attach("/dev/ttys099", liveTmux)
		time.Sleep(10 * time.Second)
		w.srv.Leave("/dev/ttys099")
		r := <-done
		if r.err != nil || r.end != Left || r.after != 16*time.Second || len(w.srv.Detached()) != 0 {
			t.Fatalf("the watch ended %v, %v after %v, detaching %v: want Left at the read after the client left, 16s in, nothing detached",
				r.end, r.err, r.after, w.srv.Detached())
		}
	})
}

// A conversation that does not read keeps the client, and the watch reads it
// again ConversationEvery later, opening the store again after an open that
// failed.
func TestAWatchReadsAConversationThatDidNotReadAgain(t *testing.T) {
	t.Run("the store did not open", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := watchOn(t, ackedTTY, ackedID, closed, alias)
			openStore := w.Open
			w.Open = func(ctx context.Context) (*ledger.Ledger, error) {
				if w.opens == 0 {
					w.opens++
					return nil, errors.New("gc bd where: timed out")
				}
				return openStore(ctx)
			}
			r := <-w.start(time.Hour)
			if r.err != nil || r.end != Detached || r.after != ConversationEvery || w.opens != 2 {
				t.Fatalf("the watch ended %v, %v after %v with %d opens: want Detached at the second open, %v in", r.end, r.err, r.after, w.opens, ConversationEvery)
			}
		})
	})
	t.Run("the read failed", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := watchOn(t, ackedTTY, ackedID, closed, alias)
			w.store.FindErr = errors.New("database is locked")
			w.store.OnFind = func(gcbd.Query) {
				if len(w.store.Finds()) == 1 {
					w.store.FindErr = nil
				}
			}
			r := <-w.start(time.Hour)
			if r.err != nil || r.end != Detached || r.after != ConversationEvery || w.opens != 1 {
				t.Fatalf("the watch ended %v, %v after %v with %d opens: want Detached at the second read, %v in, the store opened once", r.end, r.err, r.after, w.opens, ConversationEvery)
			}
		})
	})
}

// A watch that cannot go on says why and detaches nothing: the clients did
// not read, the detach failed, or this process runs on no terminal.
func TestAWatchThatCannotGoOnSaysWhy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := watchOn(t, ackedTTY, ackedID, closed, alias)
		w.srv.FailReads(errors.New("no server running on /tmp/tmux-502/city"))
		if _, err := w.Run(context.Background()); err == nil || !strings.Contains(err.Error(), "no server running") {
			t.Errorf("a watch whose clients did not read = %v, want the read's error", err)
		}

		w = watchOn(t, ackedTTY, ackedID, closed, alias)
		w.srv.OnDetach(func(string) error { return errors.New("can't find client") })
		if _, err := w.Run(context.Background()); err == nil || !strings.Contains(err.Error(), "did not detach") {
			t.Errorf("a watch whose detach failed = %v, want an error that says so", err)
		}
		if left, _ := w.srv.Clients(context.Background()); len(left) != recordedClients {
			t.Errorf("%d clients are left after a failed detach, want all %d", len(left), recordedClients)
		}

		w = watchOn(t, "", ackedID, closed, alias)
		if _, err := w.Run(context.Background()); err == nil || !strings.Contains(err.Error(), "no terminal") || w.srv.Reads() != 0 {
			t.Errorf("a watch on no terminal = %v after %d reads, want an error before any read", err, w.srv.Reads())
		}

		w = watchOn(t, ackedTTY, ackedID, closed, alias)
		w.Machine = unlisted{}
		if _, err := w.Run(context.Background()); err == nil || w.srv.Reads() != 0 {
			t.Errorf("a watch whose process the table does not name = %v after %d reads, want an error before any read", err, w.srv.Reads())
		}
	})
}

// unlisted is a machine whose process table does not name the process.
type unlisted struct{}

func (unlisted) Pid() int                   { return 7 }
func (unlisted) Proc(int) (host.Proc, bool) { return host.Proc{}, false }
