package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/host"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/refinery"
)

// gctk refinery stuck is the refinery-queue-detect order's verb, and gctk
// refinery land the merge-push step's (docs/gctk-architecture.md, "The
// surface"), each through the refinery package.

func newRefineryCmd(stdout, stderr io.Writer) *cobra.Command {
	return group("refinery", "a rig's refinery queue",
		`A rig's refinery queue: the one item a refinery session takes next (refinery
next), the land of an item, one at a time for each bead (refinery land), and
each handoff that has sat there unprepared, held by nothing, past the time a
handoff takes to turn over (refinery stuck).`,
		newRefineryNextCmd(stdout, stderr), newRefineryLandCmd(stdout, stderr), newRefineryStuckCmd(stdout, stderr))
}

const refineryLandLong = `The refinery's land of a bead it prepared and gated, which the merge-push
step of mol-refinery-patrol runs. It runs the pack's refinery-land.sh --bead
<bead> from the scripts directory GCTK_SCRIPTS_DIR names, with this process's
environment, standard output and standard error, and exits with the script's
own status (refinery-land.sh --help).

A land runs under a lock on its bead, land-<bead>.lock in the city's
.gc/runtime/packs/gc-toolkit, which it takes without waiting and holds until
refinery-land.sh ends. While another land of the bead holds it, this call
starts nothing and exits 3, naming that land by the process that runs it and
when it took the lock. That land's own exit is the bead's result, so wait for
it to end, take its exit as this call's, and start no other land of the bead
while it runs. The kernel releases the lock when its holder ends, however it
ends, so a land that crashed holds nothing. A SIGTERM, SIGINT or SIGHUP that
reaches this process while the land runs goes on to the land's process group,
and the lock is held until the land ends. A SIGKILL sent to this process alone
cannot be passed on, so the call exits 137 and frees the lock while the land
runs on, and a land of the bead started meanwhile runs beside it. Before you
land the bead again, find that land with
pgrep -f 'refinery-land.sh --bead <bead>', and end it and what it started with
kill -TERM -<its pid>.

exit: refinery-land.sh's own status when the land ran, or 128+N when signal N
      ended it, and when no land ran:
      3 refused: another land of the bead runs
      1 GCTK_SCRIPTS_DIR names no directory, the lock could not be taken, or
        refinery-land.sh did not start
      2 usage`

func newRefineryLandCmd(stdout, stderr io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "land <bead>",
		Short: "land the bead the refinery prepared, through refinery-land.sh, refusing while another land of the bead runs",
		Long:  refineryLandLong,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			say := func(format string, a ...any) { fmt.Fprintf(stderr, "gctk refinery land: "+format+"\n", a...) }
			bead := strings.TrimSpace(args[0])
			if bead == "" {
				say("name the bead to land")
				return exit(2)
			}
			locks, err := arm.LockDir(gascity.New())
			if err != nil {
				say("nothing started: %v", err)
				return exit(1)
			}
			land := &refinery.Land{Host: host.Local(), Locks: locks, Scripts: os.Getenv("GCTK_SCRIPTS_DIR")}
			res := land.Run(bead, stdout, stderr)
			switch {
			case res.Failure != nil:
				say("nothing started: %v", res.Failure)
				return exit(1)
			case res.Running != "":
				say("a land of %s is already running (%s), so this call started nothing. That land's own exit is %s's result: wait for it to end, take its exit as this call's, and start no other land of %s while it runs.", bead, res.Running, bead, bead)
				return exit(3)
			}
			return exit(res.Status)
		},
	}
}

const refineryNextLong = `The refinery's search, which a refinery session's gc hook --claim runs as
its work query (agents/refinery/agent.toml). It reads the beads assigned to
$GC_AGENT in the store gc resolves here, open or in progress, and prints the
one the session takes next as a JSON array of one row, as gc hook --claim reads
a work query's row, or [] when it takes none. Each bead it leaves, and why, goes
to stderr.

Gas City starts a refinery session for a bead assigned to it that is ready or
in progress, so the search leaves no such bead as that demand:

  - a bead in progress is a claim a session left, taken first; one something
    holds goes back to open, so the wait decides when it is taken
  - a bead something holds (gctk bead holds) waits until its waits land, but a
    conversation or an ask on its PR holds only the merge, so it is taken
  - a bead with no branch is taken as it is, for the session to read
  - a bead whose branch another open bead works on is made to wait on that
    bead, by a blocks edge, so it turns ready when that bead closes; when that
    bead waits on it, itself or through a bead it waits on, bd refuses the
    edge as a cycle, so it waits on the live runs that work that bead instead

Among the rest it takes a rework child handed back before its anchor, then
the highest priority, then the oldest. A write it cannot make is named on
stderr as WARN. A bead that gets no wait on the beads that work its branch is
deferred an hour, and any other write it cannot make leaves its bead demand
for the next session.

exit: 0 answered, a bead or none · 1 GC_AGENT is empty, or a read did not
      answer, so nothing is taken`

func newRefineryNextCmd(stdout, stderr io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "next",
		Short: "print the one item a refinery session takes next, as its work query, and make each bead it leaves wait",
		Long:  refineryNextLong,
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			say := func(format string, a ...any) { fmt.Fprintf(stderr, "gctk refinery next: "+format+"\n", a...) }
			agent := strings.TrimSpace(os.Getenv("GC_AGENT"))
			if agent == "" {
				say("GC_AGENT is empty, and an empty assignee filter is no filter, so nothing is taken")
				return exit(1)
			}
			l, err := ledger.Open("")
			if err != nil {
				say("the store did not open, so nothing is taken: %v", err)
				return exit(1)
			}
			var self []string
			for _, v := range []string{"GC_SESSION_NAME", "GC_SESSION_ID", "GC_AGENT", "GC_ALIAS"} {
				if s := strings.TrimSpace(os.Getenv(v)); s != "" {
					self = append(self, s)
				}
			}
			city := gascity.New()
			search := &refinery.Search{Ledger: l, Refinery: agent, Self: self,
				Sessions: func() ([]gascity.Session, error) { return city.Sessions(context.Background()) }}
			ans, err := search.Next()
			if err != nil {
				say("%v, so nothing is taken", err)
				return exit(1)
			}
			for _, left := range ans.Left {
				if left.Wrote != "" {
					say("left %s: %s; %s", left.ID, left.Why, left.Wrote)
				} else {
					say("left %s: %s", left.ID, left.Why)
				}
			}
			for _, f := range ans.Failures {
				say("WARN %s", f)
			}
			rows := []*refinery.Item{}
			if ans.Take != nil {
				rows = append(rows, ans.Take)
			}
			out, err := json.Marshal(rows)
			if err != nil {
				return err
			}
			fmt.Fprintf(stdout, "%s\n", out)
			return nil
		},
	}
}

const refineryStuckLong = `The refinery queue's look, which the refinery-queue-detect order runs every 30
minutes. For each rig gc rig list --json lists that is not suspended, the HQ
aside, it reads the open beads assigned to the agent named refinery that gc
agent list --json names in the rig, and records one Gas City event,
gc-toolkit.refinery-queue.stuck, when it finds a handoff stuck there. It writes
no bead. A rig whose roster names no refinery is a queue that cannot be read.

A handoff is a bead of no kind bd's default listing hides (a wisp, a template,
a gate, or an agent, role or message bead), and no epic, that carries a branch
and no merge_result. It is stuck when its last write is more than four hours
old, nothing holds it (gctk bead holds answers clear), and the close of the
last wait that held it is more than four hours old too. A handoff turns over
within a poll interval, and a rebase or rework task once the fix pool claims
it, so one past that bound is not churn.

A rig list or an agent list that does not read judges nothing. The event's
payload holds:

  read     when the look read
  stuck    each handoff found: rig, bead, refinery, and since, the later of
           its last write and the close of the last wait that held it
  unread   each rig whose queue, its address, or what holds a handoff past
           the bound did not read, and why, when one did not

With --act, which the refinery-queue-report order passes when the look's event
fires, it reads the same way, records no event, and files the patrol finding
stuck-handoffs.<refinery> for each refinery whose queue holds a stuck handoff,
in the refinery's rig, through the pack's patrol-finding.sh in the directory
GCTK_SCRIPTS_DIR names. The finding names each of those handoffs and holds
none of them. While a finding is open under the key, the writer files no
second one, and a later run counts one more occurrence on it.

` + lookHelpEnd + "\n\n" + actHelpEnd

func newRefineryStuckCmd(stdout, stderr io.Writer) *cobra.Command {
	var act bool
	cmd := &cobra.Command{
		Use:   "stuck",
		Short: "find each refinery handoff that has sat unprepared past four hours, held by nothing, and record them as one gc-toolkit.refinery-queue.stuck event",
		Long:  refineryStuckLong,
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			city := gascity.New()
			q := &refinery.Queue{City: city, Open: ledger.OpenStore, Now: time.Now}
			ctx, release := stopOnSignal()
			if act {
				acted := (&refinery.Report{Look: q, Scripts: city.Within(ctx)}).Run(ctx)
				if sig := release(); sig != 0 {
					return exit(128 + int(sig))
				}
				outputs := make([]string, len(acted.Filed))
				for i, f := range acted.Filed {
					outputs[i] = f.Output
				}
				return reportAct("refinery stuck", acted, len(acted.Filed), outputs, acted.Failures, stdout, stderr)
			}
			out := q.Run(ctx)
			if sig := release(); sig != 0 {
				return exit(128 + int(sig))
			}
			if out.Record == nil {
				return reportLook("refinery stuck", nil, "", false, false, out.Failures, stdout, stderr)
			}
			return reportLook("refinery stuck", out.Record, out.Record.Summary(), len(out.Record.Stuck) > 0, out.Recorded, out.Failures, stdout, stderr)
		},
	}
	cmd.Flags().BoolVar(&act, "act", false, "file the stuck-handoffs finding for each refinery with a stuck handoff, and record no event")
	return cmd
}
