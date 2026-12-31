package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/send"
)

const beadSendLong = `Sends the bead to the pool or the named agent --to names, whatever holds it,
and says what it did.

  gctk bead send <bead> --to <rig>/<pool> [--on <formula>] [--merge <strategy>] [--var <key>=<value>]... --reason <text>
  gctk bead send <bead> --to <agent> --reason <text>

A pool pours a formula on the bead: the one --on names, or else the pool's
default, which the city's config gives. While nothing holds the bead, the send
settles its priority (queue-priority.sh settle), which a pour copies once, and
then slings it at once, passing --merge and each --var to gc sling. While a
wait holds the bead, the send arms it (gctk bead arm), so the deferred-dispatch
order's pass sends it once nothing does. An arm carries no --merge or --var,
so a send that names either is refused while a wait holds the bead, and while
the same arm is on it already.

A named agent takes the bead itself, in the form it takes one: the mechanik by
Gas City's route, which its hook serves, and a refinery or the keeper by the
assignee, since each lists the beads assigned to it. The send hands the bead
over at once while nothing holds it, and otherwise arms the hand-off, which the
pass makes once nothing does. The hand-off sends the agent no reminder of its
own, because Gas City's nudge-on-route order reminds it of the route or the
assignee. --to names the agent as gc
agent list prints it, and the agent's hook must read the bead's store, as Gas
City reads it: an agent scoped to the city reads every store, and one scoped to
a rig reads that rig's store alone. Any other name is refused, and the refusal
names each agent of that role whose hook reads the store. A pass checks the
agent again before it hands the bead over. The witness works from its mail, so
a send to it is refused with the mail that reaches it.

Once it arms the bead, it prints what gctk bead holds reads of it and what the
pass's dry run would do with it (gctk bead start-armed --dry-run).

The same send made already is a success that writes nothing: a live run of the
formula on the bead, the same arm, or the bead routed or assigned to the named
agent. A run whose pour Gas City stamped as failed works none of the bead and is
not that send, so the send names the run's cleanup in place of the success:
gc workflow delete <root> --force.

It refuses a bead held for placement, one carrying Gas City's hold:mayor
label in any spelling, and names the placement that sends it (gctk bead
place). It refuses a bead hold:external holds, a bead that owns a pull request
(it carries a merge_result), and a bead sent already another way, by its
assignee, its route, a live run, an arm or its status in progress, which it
names with the release that sends it on (gctk bead takeaway --release). Work
that stopped and kept its branch is sent again, since nothing sends it now, and
a first reaction's run on the bead is none of its work. It also refuses a
closed bead, a status other than open, a pool that names no formula to pour, a
bead with a wait edge onto a bead its store does not hold, an edge bd never
holds a bead on, and a hand-off it would arm on a bead in the city's own store,
which no deferred-dispatch pass reads. A refused send writes nothing.

--reason is asked for whatever holds the bead, since the caller cannot tell
beforehand whether the send arms it, and an arm records it.

The send reads past the live run its caller is part of, the run its session's
current claim was poured under (gc hook current), since that run is none of the
bead's earlier dispatch. A formula's step that hands its run's own subject on is
such a caller.

It holds the bead's acceptance lock and its dispatch lock from its first read to
its last write, so no placement, Accept, first reaction's exit, arm, disarm or
start sends the bead beside it.

--db names the store, a store's .beads directory. Without it the send is made
in the store of the rig whose prefix begins the bead's id. GCTK_SCRIPTS_DIR
names the pack's scripts, where queue-priority.sh is.

exit: 0 sent, armed, or sent already
      2 usage, or refused: nothing written
      4 a read, a lock, the priority, the sling or a write did not land, and the message says what did`

func newBeadSendCmd(stdout, stderr io.Writer) *cobra.Command {
	var db string
	var req send.Request
	cmd := &cobra.Command{
		Use:   "send <bead> --to <rig>/<pool> | <agent> [--on <formula>] [--merge <strategy>] [--var <key>=<value>]... --reason <text> [--db <path>]",
		Short: "send a bead to a pool on a formula, or to a named agent, whatever holds it",
		Long:  beadSendLong,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			const prog = "gctk bead send"
			req.Bead = strings.TrimSpace(args[0])
			req.To, req.Formula, req.Merge = strings.TrimSpace(req.To), strings.TrimSpace(req.Formula), strings.TrimSpace(req.Merge)
			if err := send.Validate(req); err != nil {
				fmt.Fprintf(stderr, "%s: %v\n", prog, err)
				return exit(2)
			}
			rt := gascity.New()
			rig, store, err := rigOf(rt, req.Bead)
			if err != nil {
				fmt.Fprintf(stderr, "%s: %v. Nothing was written\n", prog, err)
				return exit(4)
			}
			if db == "" {
				db = store
			}
			l, err := ledger.Open(db, req.Bead)
			if err != nil {
				fmt.Fprintf(stderr, "%s: could not open %s's store (%v). Nothing was written\n", prog, req.Bead, err)
				return exit(4)
			}
			a, err := openArms(db, req.Bead, true)
			if err != nil {
				fmt.Fprintf(stderr, "%s: could not reach %s's arm (%v). Nothing was written\n", prog, req.Bead, err)
				return exit(4)
			}
			s := &send.Sends{Ledger: l, Runtime: rt, Arms: a, Rig: rig, DB: db, Scripts: os.Getenv("GCTK_SCRIPTS_DIR"),
				Log: func(line string) { fmt.Fprintf(stderr, "%s: %s\n", prog, line) }}
			out, err := s.Send(req)
			switch {
			case send.Refused(err):
				fmt.Fprintf(stderr, "%s: %v\n", prog, err)
				return exit(2)
			case err != nil:
				fmt.Fprintf(stderr, "%s: %v\n", prog, err)
				return exit(4)
			}
			fmt.Fprintln(stdout, out.Line())
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&req.To, "to", "", "the pool the bead is sent to, as <rig>/<pool>, or the named agent, by the qualified name gc agent list prints")
	f.StringVar(&req.Formula, "on", "", "the formula a pool pours on the bead; the pool's default when unnamed")
	f.StringVar(&req.Merge, "merge", "", "the merge strategy gc sling passes on, such as mr for a stage's PR into its integration branch")
	f.StringArrayVar(&req.Vars, "var", nil, "a formula variable gc sling passes on, as <key>=<value>, repeatable")
	f.StringVar(&req.Reason, "reason", "", "why the bead is sent, which an arm records")
	f.StringVar(&db, "db", "", "the store, a store's .beads directory")
	return cmd
}
