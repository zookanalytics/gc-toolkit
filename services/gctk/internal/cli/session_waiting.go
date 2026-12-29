package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/tmux"
	"github.com/zookanalytics/gc-toolkit/services/gctk/session"
)

// sessionWaitingOnLong is waiting-on's help, given the bound on its reads.
const sessionWaitingOnLong = `Marks the tmux session of the pane it runs in with who the converse sitting
there waits on, as the session user option @waiting_on, for a reader on the
terminal's side: the title line each converse template sets, and a tab's
status tool, which reads it in the query that reads the title.

It reads the conversation the session's alias, GC_ALIAS, holds: the bead
assigned to that alias, open or in progress, that reads as a conversation, in
the store gc resolves for the session. It sets the option to

  operator  while the conversation is in progress under the alias: the sitting
            holds it, and talks with the operator. Also while the sitting
            stays once it has recorded a hand-back since it stayed, such as
            one that puts a decision to the operator while its work is out
  work      while the conversation is open under the alias and a wait of its
            own holds it: the sitting stays for work it sent

and removes it in every other case: no conversation, one that reads as
neither, such as a stay whose work is back before the sitting takes it up
again, and a read that fails or has not answered in %s. So the option never
says more than the record.

A hand-back since the stay is one recorded after the hand-back the
conversation carried when this first read the stay, which is the one the
sitting posted as it stayed. Any such hand-back counts, a report that asks
nothing among them. It keeps that first hand-back's time in a session user
option of its own, @stay_handback_at, which no reader needs. It removes that
option whenever the record reads no stay, and leaves it through a read that
fails. A restart or a wake starts a fresh tmux session with neither option, so
a sitting that has handed back since it stayed reads work again until it hands
back once more or its stay ends. It reads work the same way when no read of
its record succeeded between its stay and that later hand-back. A stay that
begins with no read succeeding since the last one ended keeps that one's time,
and reads operator until it ends.

Each Claude sitting's overlay runs it as the sitting ends a turn
(overlays/converse-compact/.claude/settings.json), so the option holds what the
record read when the sitting's last turn ended. A process with no GC_ALIAS, or
outside tmux, with TMUX or TMUX_PANE unset, reads nothing and writes nothing.

exit: 0 set the option, removed it, or had nothing to mark
      1 a tmux read or write failed, and stderr says why
      2 usage`

// waitingOnBound is how long a mark's reads may take. A read of the store took
// one to two and a half seconds on this host at a load average of about 107
// (specs/tk-tpjra28/gas-city-search.md), and a mark makes three, so a slow store
// still answers within it. Past it the reads' processes are killed and the
// option is removed, as for any read that fails, so a store that does not
// answer leaves nothing of the hook running. Set too low, a loaded host's tab
// loses a mark the record holds. A variable so a test can shorten it.
var waitingOnBound = 30 * time.Second

func newSessionWaitingOnCmd(stdout, stderr io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "waiting-on",
		Short: "mark a converse sitting's tmux session with who it waits on, the operator or work",
		Long:  fmt.Sprintf(sessionWaitingOnLong, waitingOnBound),
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			open := func(ctx context.Context) (*ledger.Ledger, error) { return ledger.OpenContext(ctx, "") }
			return exit(sessionWaitingOn(os.Getenv, open, tmux.Own, stdout, stderr))
		},
	}
}

// sessionWaitingOn marks the tmux session own finds, for the alias getenv
// names, from the store open gives.
func sessionWaitingOn(getenv func(string) string, open func(context.Context) (*ledger.Ledger, error),
	own func(func(string) string) (tmux.Session, bool), stdout, stderr io.Writer) int {
	alias := getenv("GC_ALIAS")
	if alias == "" {
		return 0
	}
	s, ok := own(getenv)
	if !ok {
		return 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), waitingOnBound)
	defer cancel()
	m, err := session.Mark(ctx, open, alias, s)
	if m.ReadErr != nil {
		fmt.Fprintf(stderr, "gctk session waiting-on: what %s holds did not read: %v\n", alias, m.ReadErr)
	}
	if err != nil {
		fmt.Fprintf(stderr, "gctk session waiting-on: %v\n", err)
		return 1
	}
	switch {
	case m.ReadErr != nil:
		fmt.Fprintf(stdout, "%s removed: what %s holds did not read\n", session.WaitingOnOption, alias)
	case m.WaitingOn != "":
		fmt.Fprintf(stdout, "%s %s: conversation %s under %s\n", session.WaitingOnOption, m.WaitingOn, m.Conversation, alias)
	case m.Conversation != "":
		fmt.Fprintf(stdout, "%s removed: conversation %s under %s reads neither\n", session.WaitingOnOption, m.Conversation, alias)
	default:
		fmt.Fprintf(stdout, "%s removed: no conversation reads as held by %s\n", session.WaitingOnOption, alias)
	}
	return 0
}
