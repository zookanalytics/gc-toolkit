package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/host"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/tmux"
	"github.com/zookanalytics/gc-toolkit/services/gctk/session"
)

// gctk session detach-when-ended is gc-helm's engage's verb
// (docs/gctk-architecture.md, "The surface"), through the session package's
// Watch.

var sessionDetachLong = fmt.Sprintf(`Detaches this terminal from a converse sitting once the sitting has ended,
and detaches nothing else. gc-helm's engage runs it beside each attach of its
tab to a sitting, and stops it once the attach returns.

The sitting has ended when its session has acknowledged its stop, the
GC_DRAIN_ACK Gas City keeps in the session's tmux environment, which the
sitting's title shows as "done", and the conversation it held reads closed, or
open and assigned to human, back in the operator's queue. A session whose
conversation still reads as its sitting's keeps the terminal, mark or no mark,
as one an operator acknowledged from outside it does, until the conversation
reads ended.

The command finds its client on the city's tmux server by the terminal this
process runs on, and trusts the mark only on that client's row while the
client shows the session --session names. It reads the row every %s, and once
the mark stands, it reads the conversation from its store, then again every
%s while the conversation reads as its sitting's. A read of the conversation
that fails is read again then. The command writes nothing to the terminal, and
it stops, closes and kills nothing: once the client is detached, Gas City's
own stop of the session goes ahead when no other client holds it.

It ends once it has detached the client, or once the client has left the
server, as it does when the operator detaches it or the session ends under
it. It prints one line saying which on standard output, and why it could not
go on on standard error.

exit: 0 the client was detached, or it left the server
      1 the watch could not go on: this process runs on no terminal, the
        city's tmux socket or its clients did not read, or the detach failed
      2 usage
      128+N stopped by signal N`, session.MarkEvery, session.ConversationEvery)

func newSessionDetachCmd(stdout, stderr io.Writer) *cobra.Command {
	var sess string
	cmd := &cobra.Command{
		Use:   "detach-when-ended <conversation> --session <id>",
		Short: "detach this terminal from a converse sitting once the sitting has ended",
		Long:  sessionDetachLong,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			conv, sess := strings.TrimSpace(args[0]), strings.TrimSpace(sess)
			switch {
			case conv == "":
				return errors.New("name the conversation the sitting holds")
			case sess == "":
				return errors.New("--session needs the id of the session this terminal attaches to")
			}
			return exit(sessionDetach(conv, sess, gascity.New(), stdout, stderr))
		},
	}
	cmd.Flags().StringVar(&sess, "session", "", "the Gas City `id` of the session this terminal attaches to")
	return cmd
}

// sessionDetach runs the watch over the city's tmux server and the
// conversation's store, and reports how it ended.
func sessionDetach(conv, sess string, city *gascity.City, stdout, stderr io.Writer) int {
	const verb = "gctk session detach-when-ended"
	socket, err := city.SessionSocket()
	if err != nil {
		fmt.Fprintf(stderr, "%s: the city's tmux socket did not read: %v\n", verb, err)
		return 1
	}
	w := &session.Watch{
		Machine:      host.Local(),
		Server:       tmux.New(socket),
		Open:         func(ctx context.Context) (*ledger.Ledger, error) { return ledger.OpenContext(ctx, "", conv) },
		Session:      sess,
		Conversation: conv,
	}
	ctx, release := stopOnSignal()
	out, err := w.Run(ctx)
	if sig := release(); sig != 0 {
		return 128 + int(sig)
	}
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", verb, err)
		return 1
	}
	switch out {
	case session.Detached:
		fmt.Fprintf(stdout, "%s: detached this terminal from session %s, since conversation %s has ended\n", verb, sess, conv)
	case session.Left:
		fmt.Fprintf(stdout, "%s: this terminal's client left session %s\n", verb, sess)
	}
	return 0
}
