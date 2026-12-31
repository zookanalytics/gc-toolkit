package cli

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/wait"
	"github.com/zookanalytics/gc-toolkit/services/gctk/wait/record"
)

// `gctk bead wait` makes a bead wait on other work, through the wait package.
// It holds no rule: the domain decides, and the command prints its answer.

const beadWaitLong = `Makes a bead wait on other work, and settles what happens to it once that
work lands. Name the bead, the bead it waits on, and the outcome:

  gctk bead wait <bead> --for <bead> --then start [--route <rig>/<pool>] [--on <formula>] [--operator-routed] [--reason <text>]
  gctk bead wait <bead> --for <bead> --then placement [--reason <text>]
  gctk bead wait <bead> --for <bead> --then close --brief <text>
  gctk bead wait <bead> --for <bead> --then hand-off --to <agent> [--reason <text>]

start has the bead start by itself once that work lands, as gctk bead arm
arms it: for the polecat pool of its rig on that pool's default formula,
unless --route or --on names another. Intake decides whether a bead may start
by itself (docs/steering.md, "The intake rule"): a member of an epic,
PR-finishing work (anchor_bead) and a failure's tracker (failure_key) may, and
so may work the operator routed in a sitting, which only that sitting says,
with --operator-routed. Any other bead is refused, and placement is its
outcome.

placement leaves the bead for the operator to place. It waits, and carries
hold:mayor with a note that says why, so their placement arms it while the
wait holds it. A bead that carries hold:mayor already keeps it. Work intake
admits is never held for placement, so such a bead that does not carry the
hold is refused, and start is its outcome. A bead the arm their placement sets
would refuse, such as one sent already, is refused too.

close has the bead checked and closed once that work lands. Its close brief,
--brief, goes in its notes, the validating closer (mol-validate-close) is
armed for it as gctk bead arm arms it, and its hold:mayor, in any spelling, is
lifted. The closer checks the brief against what landed, then closes the bead
or asks a person. A brief holds no line that opens a ## heading, which in the
bead's notes would read as the start of the next note.

hand-off has the bead handed to the named agent --to names once that work
lands, as gctk bead send arms a hand-off: the mechanik takes Gas City's
route, and a refinery or the keeper the assignee. Until then the agent is
handed nothing it cannot act on. It is the agent's own work, so intake does
not read it. A bead in the city's own store, which no deferred-dispatch pass
reads, takes no hand-off.

Where the arm refuses a start, a closer or a hand-off because something else already sets
where the bead goes, such as a route, a claim, an arm for another target or
formula, a PR the bead owns or a status set on purpose, the bead keeps that
course: the wait is written alone, with no brief, hold or lift, and the line
gives the arm's reason. So does a bead a live run with a step marked work_gate
works. The wait stops no work. A bead that owns a PR open on the record takes
it under a live run of any formula, such as the PR's review, which goes on.

The line it prints says what this run set up, in the words of the code that
did it, then what the city's readers answer for the bead once the wait is
written: what gctk bead holds reads of it, the act a pass of the
deferred-dispatch start would take on an arm it carries (gctk bead start-armed
--dry-run), the landing order's own waits on the merge of a PR open on the
record, and each dispatch hold it carries.

A live first reaction (mol-first-reaction) triages the bead and works none of
it, so the command passes over it, and the outcome applies as on a bead no run
works.

The wait is a blocks edge. bd keeps an edge onto a bead of another id prefix
as one into another store, which holds nothing, so a bead that waits on a bead
in another rig's store waits by bd's cross-repository dependency instead, the
edge external:<rig>:<bead>, which bd holds the bead on until that bead closes.
For it the command writes, each only where it is not in place already, the
bead's store's config entry external_projects.<rig>, the rig's path, and on the
bead waited on, in its rig's store, the label export:<bead> and the label
provides:<bead> that bd ship gives it. The outcome then applies as on a wait in
one store. bd judges the dependency on each read from the store at the entry's
path, and while it cannot open that store, such as one in proxied-server mode
or at a path the rig has left, the bead stays held, and each bd read of the
bead's store warns that the project is unavailable.

It refuses, with nothing written, a closed bead, a pinned bead, a pinned bead
to wait on, which bd never holds a bead on, a bead that is the other's parent or
member, an epic, whose members are its work and whose
work waits by a park (gctk bead park --waiting-on), an edge of another type
between the two, a wait edge into another store the bead carries already, a
config entry for the other rig that names another path than the rig's, a rig
whose name the dependency cannot carry, a
live run with no step marked work_gate, whose first step does not hold a bead
that still waits, on a bead that owns no PR open on the record, and any other
refusal of the arm, such as an arm the deferred-dispatch order cannot read.
Each refusal says why. Running it again after a stop at any write finishes the
act, and once it is in place writes nothing.

--db names the store, a store's .beads directory. Without it the wait is made
in the store of the rig whose prefix begins the bead's id. GCTK_SCRIPTS_DIR
names the pack's scripts, which each command a message gives to run names.

exit: 0 the wait and its outcome are in place
      2 usage, or refused: nothing written
      4 a read or a write did not land, and the message says what did`

func newBeadWaitCmd(stdout, stderr io.Writer) *cobra.Command {
	var db string
	var req wait.Request
	cmd := &cobra.Command{
		Use:   "wait <bead> --for <bead> --then start|placement|close|hand-off [--route <rig>/<pool>] [--on <formula>] [--to <agent>] [--operator-routed] [--reason <text>] [--brief <text>] [--db <path>]",
		Short: "make a bead wait on other work, and say what happens once it lands: it starts by itself, it waits for placement, it is checked and closed, or it is handed to a named agent",
		Long:  beadWaitLong,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			const prog = "gctk bead wait"
			req.Bead, req.For, req.Then, req.To = strings.TrimSpace(args[0]), strings.TrimSpace(req.For), strings.TrimSpace(req.Then), strings.TrimSpace(req.To)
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
			w := &wait.Waits{Ledger: l, Runtime: rt, Admit: a.Admit, Arm: a.ArmLocked, Locked: a.Locked, Judge: a.DryStart, Rig: rig, DB: db, Now: time.Now,
				Scripts: os.Getenv("GCTK_SCRIPTS_DIR"), Self: sessionNames(),
				Elsewhere: func(r gascity.Rig) *ledger.Ledger {
					return ledger.OpenScope(r.Store(), ledger.RigScope(r.Name, r.Path, r.HQ))
				},
				Log: func(line string) { fmt.Fprintf(stderr, "%s: %s\n", prog, line) }}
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
	cmd.Flags().StringVar(&req.Then, "then", "", "what happens once it lands: start, placement, close or hand-off")
	cmd.Flags().StringVar(&req.Route, "route", "", "with start, the pool the bead goes to, as <rig>/<pool>; the rig's polecat pool when unnamed")
	cmd.Flags().StringVar(&req.Formula, "on", "", "with start, the formula the bead is poured on; the pool's default when unnamed")
	cmd.Flags().StringVar(&req.To, "to", "", "with hand-off, the named agent the bead is handed to, by its qualified name")
	cmd.Flags().BoolVar(&req.OperatorRouted, "operator-routed", false, "with start, the operator routed this work in a sitting, so it may start by itself")
	cmd.Flags().StringVar(&req.Reason, "reason", "", "with start, placement or hand-off, why the bead waits")
	cmd.Flags().StringVar(&req.Brief, "brief", "", "with close, what the landing fixes here and what to check once it has")
	cmd.Flags().StringVar(&db, "db", "", "the store, a store's .beads directory")
	return cmd
}

// waitWriter is the writer of a wait on a bead in another store, over the
// store l reads, the city rt and a read of another rig's store.
func waitWriter(l *ledger.Ledger, rt *gascity.City) *record.Writer {
	return &record.Writer{Ledger: l, City: rt, Read: func(rig, id string) (*ledger.Record, error) { return readIn(rt, rig, id) }}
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
		rows, err := ledger.OpenScope(r.Store(), ledger.RigScope(r.Name, r.Path, r.HQ)).Find(ledger.ByID(id).WithClosed())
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
