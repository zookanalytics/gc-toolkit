package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm"
	"github.com/zookanalytics/gc-toolkit/services/gctk/distiller"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// gctk distiller start is the feedback-distiller order's verb, and gctk
// distiller judgments the distiller formula's read of a run's judgments
// (docs/gctk-architecture.md, "The surface"), each through the distiller
// package.

func newDistillerCmd(stdout, stderr io.Writer) *cobra.Command {
	return group("distiller", "the feedback distiller's run",
		`The feedback distiller's run: the city's one run of mol-feedback-distiller,
in the pack's home rig (distiller start), and the judgments a run records on
the pattern beads (distiller judgments).`,
		newDistillerStartCmd(stdout, stderr), newDistillerJudgmentsCmd(stdout, stderr))
}

const distillerStartLong = `The feedback-distiller order's start, which the order runs once a day for the
city. It reads gc rig list --json and finds the pack's home rig, the one rig,
the HQ aside, whose checkout holds a pack.toml that names the gc-toolkit pack,
and the one agent named polecat that gc agent list --json places there. Unless
the home rig's store holds a live root of a mol-feedback-distiller run, it runs
gc sling <that pool> mol-feedback-distiller --formula, which pours the run in
the home rig's store. An open run, whichever path poured it, holds the start,
so a day whose run is still going starts no second one.

From before its read of the home rig's store to the sling's end, the start holds
a lock, distiller-start.lock in the city's .gc/runtime/packs/gc-toolkit, which
it takes without waiting. A start that finds another holding it, the order's or
one made by hand, starts nothing and exits 0, since that start reads and slings.

A city where no rig's checkout holds the pack has nowhere to distill, and a
suspended home rig takes no run, as Gas City dispatches no order of a suspended
rig. Each slings nothing and exits 0. Two rigs that each hold the pack, a
pack.toml that does not read, a home rig the roster places no polecat in or
several, a lock that cannot be taken, and a read or a sling that does not
answer each sling nothing and exit 1.

The line on standard output says what the start did, or why it started
nothing, and a failure goes to standard error.

exit: 0 a run started, or nothing needed to
      1 a read failed, the home rig or its pool is not one, the lock could not
        be taken, or the sling failed
      2 usage
      128+N stopped by signal N`

func newDistillerStartCmd(stdout, stderr io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: "start the city's feedback distiller run in the pack's home rig, unless one is open there",
		Long:  distillerStartLong,
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			rt := gascity.New()
			locks, err := arm.LockDir(rt)
			if err != nil {
				fmt.Fprintf(stderr, "gctk distiller start: started nothing: %v\n", err)
				return exit(1)
			}
			s := &distiller.Starter{City: rt, Open: ledger.OpenStore, Locks: locks}
			ctx, release := stopOnSignal()
			out := s.Run(ctx)
			if sig := release(); sig != 0 {
				return exit(128 + int(sig))
			}
			if out.Failure != "" {
				fmt.Fprintf(stderr, "gctk distiller start: %s\n", out.Summary())
				return exit(1)
			}
			fmt.Fprintln(stdout, out.Summary())
			return nil
		},
	}
}

const distillerJudgmentsLong = `The judgments one run of mol-feedback-distiller recorded on the pattern beads,
the beads whose task_kind is feedback-pattern. The run's judge step appends one
note to each pattern it judges, headed "## Judgment (<time>, distiller run
<root>)", and the run's terminal step rebuilds what it files, stamps and applies
from them once its context is lost. A pattern's last such section is its
judgment, since a later one of the run replaces an earlier.

It reads the root, from the store its id routes to, and every pattern bead
there, closed ones among them. For each pattern that holds a section of the
run, in id order, it prints a line naming the pattern, its status and how many
sections of the run its notes hold, then the last of them. A run that recorded
none prints one line that says so, as the root of a run of another formula
does. It writes nothing.

A section runs from its heading to the next line of the notes that opens a
section with "## ".

exit: 0 the judgments were read, none among them
      1 a read failed, or the root is no workflow's root, such as a step's id
      2 usage`

func newDistillerJudgmentsCmd(stdout, stderr io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "judgments <run-root>",
		Short: "print the judgments one distiller run recorded on the pattern beads",
		Long:  distillerJudgmentsLong,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			root := args[0]
			l, err := ledger.Open("", root)
			if err != nil {
				fmt.Fprintf(stderr, "gctk distiller judgments: %v\n", err)
				return exit(1)
			}
			js, err := distiller.Judgments(l, root)
			if err != nil {
				fmt.Fprintf(stderr, "gctk distiller judgments: %v\n", err)
				return exit(1)
			}
			if len(js) == 0 {
				fmt.Fprintf(stdout, "no pattern bead holds a judgment of distiller run %s\n", root)
				return nil
			}
			for _, j := range js {
				fmt.Fprintf(stdout, "=== %s (%s), %d section(s) of run %s, the last shown\n%s\n", j.Pattern, j.Status, j.Sections, root, j.Section)
			}
			return nil
		},
	}
}
