package cli

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/wait"
)

// `gctk bead wait` makes a bead wait on other work, through the wait package.
// It holds no rule: the domain decides, and the command prints its answer.

const beadWaitLong = `Makes a bead wait on other work, and settles what happens to it once that
work lands. Name the bead, the bead it waits on, and the outcome:

  gctk bead wait <bead> --for <bead> --then start [--route <rig>/<pool>] [--on <formula>] [--operator-routed] [--reason <text>]
  gctk bead wait <bead> --for <bead> --then placement [--reason <text>]
  gctk bead wait <bead> --for <bead> --then close --brief <text>

start has the bead start by itself once that work lands. It is armed (gctk
bead arm) for the polecat pool of its rig on that pool's default formula,
unless --route or --on names another. A bead a route, an assignee, an arm or
a live run of mol-polecat-work already sends takes the wait alone. Intake
decides whether a bead may start by itself (docs/steering.md, "The intake
rule"): a member of an epic, PR-finishing work (anchor_bead) and a failure's
tracker (failure_key) may, and so may work the operator routed in a sitting,
which only that sitting says, with --operator-routed. Any other bead is
refused, and placement is its outcome.

placement leaves the bead for the operator to place. It waits, and carries
hold:mayor with a note that says why, so their placement arms it while the
wait holds it. Work intake admits is never held for placement, so a bead that
does not carry the hold already is refused, and start is its outcome.

close has the bead checked and closed once that work lands. Its close brief,
--brief, goes in its notes, the validating closer (mol-validate-close) is
armed for it, and its hold:mayor, in any spelling, is lifted. The closer
checks the brief against what landed, then closes the bead or asks a person.
A bead a route, an assignee, an arm for work or a live run of
mol-polecat-work already sends takes the wait alone, and no closer.

A bead whose work has begun keeps its course: start and close write the wait
alone. The wait holds that work's landing, its PR's merge and its close, and
stops none of it. A bead that owns a PR open on the record takes the wait this
way under a live run of any formula, such as the PR's review, which goes on. A
bead whose status was set on purpose, such as deferred, keeps its course too.
The line the command prints says what the wait holds.

A live first reaction (mol-first-reaction) triages the bead and works none of
it, so the command passes over it, and the outcome applies as on a bead no run
works.

The wait is a blocks edge. bd keeps an edge onto a bead of another id prefix
as one into another store, which holds nothing, so a bead that waits on a bead
in another rig's store waits instead on a human gate in its own store
(human-gate.sh, key waits-for-<bead>), which asks a person to clear it once
that bead closes, and the outcome applies against the gate.

It refuses, with nothing written, a closed bead, a pinned bead, a bead that is
the other's parent or member, an epic, whose members are its work and whose
work waits by a park (gctk bead park --waiting-on), an edge of another type
between the two, a wait edge into another store the bead carries already, an
arm the deferred-dispatch order cannot read, a live run of a formula other
than mol-polecat-work, whose first step does not hold a bead that still waits,
on a bead that owns no PR open on the record, and an outcome its state rules
out: start on a bead held for placement or armed for its closer, placement on
work intake admits, and placement on a bead sent already, whose work has begun
or whose status was set on purpose. Each refusal says what to run instead.
Running it again after a stop at any write finishes the act, and once it is in
place writes nothing.

--db names the store, a store's .beads directory. Without it the wait is made
in the store of the rig whose prefix begins the bead's id. GCTK_SCRIPTS_DIR
names the pack's scripts, where human-gate.sh is.

exit: 0 the wait and its outcome are in place
      2 usage, or refused: nothing written
      4 a read or a write did not land, and the message says what did`

func newBeadWaitCmd(stdout, stderr io.Writer) *cobra.Command {
	var db string
	var req wait.Request
	cmd := &cobra.Command{
		Use:   "wait <bead> --for <bead> --then start|placement|close [--route <rig>/<pool>] [--on <formula>] [--operator-routed] [--reason <text>] [--brief <text>] [--db <path>]",
		Short: "make a bead wait on other work, and say what happens once it lands: it starts by itself, it waits for placement, or it is checked and closed",
		Long:  beadWaitLong,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			const prog = "gctk bead wait"
			req.Bead, req.For, req.Then = strings.TrimSpace(args[0]), strings.TrimSpace(req.For), strings.TrimSpace(req.Then)
			if err := wait.Validate(req); err != nil {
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
			w := &wait.Waits{Ledger: l, Runtime: rt, Arm: a.ArmLocked, Locked: a.Locked, Rig: rig, DB: db, Now: time.Now,
				Elsewhere: func(rig, id string) (*ledger.Record, error) { return readIn(rt, rig, id) },
				Log:       func(line string) { fmt.Fprintf(stderr, "%s: %s\n", prog, line) }}
			out, err := w.Wait(req)
			switch {
			case wait.Refused(err):
				fmt.Fprintf(stderr, "%s: %v\n", prog, err)
				return exit(2)
			case err != nil:
				fmt.Fprintf(stderr, "%s: %v\n", prog, err)
				return exit(4)
			}
			fmt.Fprintln(stdout, out.Line(req))
			return nil
		},
	}
	cmd.Flags().StringVar(&req.For, "for", "", "the bead this one waits on")
	cmd.Flags().StringVar(&req.Then, "then", "", "what happens once it lands: start, placement or close")
	cmd.Flags().StringVar(&req.Route, "route", "", "with start, the pool the bead goes to, as <rig>/<pool>; the rig's polecat pool when unnamed")
	cmd.Flags().StringVar(&req.Formula, "on", "", "with start, the formula the bead is poured on; the pool's default when unnamed")
	cmd.Flags().BoolVar(&req.OperatorRouted, "operator-routed", false, "with start, the operator routed this work in a sitting, so it may start by itself")
	cmd.Flags().StringVar(&req.Reason, "reason", "", "with start or placement, why the bead waits")
	cmd.Flags().StringVar(&req.Brief, "brief", "", "with close, what the landing fixes here and what to check once it has")
	cmd.Flags().StringVar(&db, "db", "", "the store, a store's .beads directory")
	return cmd
}

// readIn is the bead id in rig's store, nil when that store does not hold it.
func readIn(rt gascity.Runtime, rig, id string) (*ledger.Record, error) {
	rigs, err := rt.Rigs()
	if err != nil {
		return nil, fmt.Errorf("the city's rigs did not read: %w", err)
	}
	for _, r := range rigs {
		if r.Name != rig || r.Path == "" {
			continue
		}
		l, err := ledger.Open(filepath.Join(r.Path, ".beads"), id)
		if err != nil {
			return nil, err
		}
		rows, err := l.Find(ledger.ByID(id).WithClosed())
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			if row.ID == id {
				return row, nil
			}
		}
		return nil, nil
	}
	return nil, fmt.Errorf("the city names no rig %s with a path", rig)
}
