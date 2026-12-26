package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/hold"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/park"
	"github.com/zookanalytics/gc-toolkit/services/gctk/place"
	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
)

// `gctk bead park`, `gctk bead hold-for-placement` and `gctk bead place` are
// the steering moves on a bead (docs/steering.md), through the park, hold and
// place packages. None holds a rule: the domain decides, and the command prints
// its answer.

const beadParkLong = `Parks the bead: everything under it that has not started waits on one
blocker, and work already in flight finishes. The bead takes one blocks edge,
onto the gate the text form files or onto the bead --waiting-on names, and bd
marks every bead under it blocked while that edge holds.

  gctk bead park <bead> "<text>" [--body <text>]
  gctk bead park <bead> --waiting-on <bead>

The text form files a gate titled <text>, one line of at most 140 characters
saying why the bead is parked and what releases it, which is refused rather
than cut when it is longer, and described by --body. The gate is born with its
edge in one create, in the bead's own store. Running it again with the same
text files no second gate, and a --body then becomes that gate's description.
--waiting-on parks the bead behind a bead that already exists in its store,
which is refused when it is the bead itself, closed or pinned, or under the
bead.

It refuses a closed bead, and a bead in flight: claimed (in_progress or
hooked), carrying branch, merge_result or rejection_reason, or worked by a
workflow past load-context or by one with no step marked work_gate, whose
load-context does not read the park, because its own edge would hold its merge
and its close. Park its parent instead. It prints
"park <blocker> holds <bead>: <title>", then what the park holds and what it
leaves running. Closing the blocker releases the park, and removing one bead's
edge onto it (gc bd dep remove <bead> <blocker>) releases that bead alone.

--db names the store, a store's .beads directory. Without it the park is made
in the store gc routes the bead to.

exit: 0 parked
      2 usage, or refused: nothing written
      4 a read or a write did not land, and the message says what did`

func newBeadParkCmd(stdout, stderr io.Writer) *cobra.Command {
	var db, body string
	var waitingOn []string
	cmd := &cobra.Command{
		Use:   `park <bead> ("<text>" [--body <text>] | --waiting-on <bead>) [--db <path>]`,
		Short: "hold everything under a bead that has not started, behind a gate or a bead, and leave work in flight running",
		Long:  beadParkLong,
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(c *cobra.Command, args []string) error {
			const prog = "gctk bead park"
			req := park.Request{Bead: strings.TrimSpace(args[0]), Body: body, BodySet: c.Flags().Changed("body")}
			if len(args) == 2 {
				req.Text = args[1]
				if strings.TrimSpace(req.Text) == "" {
					fmt.Fprintf(stderr, "%s: park needs \"<text>\", the one-line headline saying why %s is parked and what releases it. Nothing was written\n", prog, req.Bead)
					return exit(2)
				}
			}
			if len(waitingOn) > 1 {
				fmt.Fprintf(stderr, "%s: --waiting-on names one bead to wait on, and this call names %s. Park once per bead. Nothing was written\n", prog, strings.Join(waitingOn, " and "))
				return exit(2)
			}
			if len(waitingOn) == 1 {
				if req.WaitingOn = waitingOn[0]; strings.TrimSpace(req.WaitingOn) == "" {
					return errors.New("--waiting-on requires a bead id")
				}
			}
			if _, err := park.Validate(req); err != nil {
				fmt.Fprintf(stderr, "%s: %v\n", prog, err)
				return exit(2)
			}
			l, err := ledger.Open(db, req.Bead)
			if err != nil {
				fmt.Fprintf(stderr, "%s: could not open %s's store (%v). Nothing was written\n", prog, req.Bead, err)
				return exit(4)
			}
			out, err := (&park.Parks{Ledger: l, DB: db}).Park(req)
			switch {
			case park.Refused(err):
				fmt.Fprintf(stderr, "%s: %v\n", prog, err)
				return exit(2)
			case err != nil:
				fmt.Fprintf(stderr, "%s: %v\n", prog, err)
				return exit(4)
			}
			if out.Reused {
				said := ""
				if out.Described {
					said = ", and its description is now the --body this call names"
				}
				fmt.Fprintf(stderr, "%s: %s already waits on the open gate %s under this text; no second gate filed%s\n", prog, req.Bead, out.Blocker, said)
			}
			for _, line := range out.Lines(req.Bead) {
				fmt.Fprintln(stdout, line)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&body, "body", "", "the description of the gate the text form files")
	cmd.Flags().StringArrayVar(&waitingOn, "waiting-on", nil, "park the bead behind this bead, filing no gate")
	cmd.Flags().StringVar(&db, "db", "", "the store, a store's .beads directory")
	return cmd
}

const beadHoldLong = `Holds a bead that exists for the operator's placement: Gas City's hold:mayor
label, beside any other hold the bead carries, and a note with the --reason it
waits, so its placement (gctk bead place) decides where it goes. A bead filed
new is held by the label in its create instead.

The label stops a pool from serving the bead, and nothing else that would send
it, so the hold removes the rest in the same write: the arm the bead carries
(gctk bead arm), its route with the session pins its last executor left, and
its assignee. A claim this session holds, such as an item a refinery took that
is not its work, is released to open in that write. The write is guarded on
the status and the assignee it read, and made under the bead's dispatch lock,
which gctk bead disarm and each start hold too, so once it exits 0 the bead
carries hold:mayor and the note, and no arm, route or assignee, and no start
has it in flight.

It refuses, with nothing written:
  - a closed bead;
  - a bead armed for its validating closer (mol-validate-close), which waits
    on another bead to land and is checked then, so it is not new work to
    place. The refusal names the hold's lift when the bead is held already,
    and the disarm to run first when it is new work after all;
  - PR-finishing work (anchor_bead) and a bead with a landing state
    (merge_result), which are not new work either;
  - a bead a live run works, other than a first reaction's, which triages it
    and works none of it, since a hold stops no run, and a bead another agent
    has claimed (in_progress or hooked). The refusal names the release to run
    first, gctk bead takeaway --release, which ends the run and asks a live
    holder to give the bead back.
A bead that carries hold:mayor in any spelling, and nothing the write would
remove, is held already, and nothing is written.

--db names the store, a store's .beads directory. Without it the hold is made
in the store gc routes the bead to.

exit: 0 held, or held already
      2 usage, or refused: nothing written
      4 the lock, a read or the write did not land, and the message says what did`

func newBeadHoldForPlacementCmd(stdout, stderr io.Writer) *cobra.Command {
	var db, reason string
	cmd := &cobra.Command{
		Use:   "hold-for-placement <bead> --reason <text> [--db <path>]",
		Short: "hold a bead that exists for the operator's placement, with nothing left on it that would send it",
		Long:  beadHoldLong,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			const prog = "gctk bead hold-for-placement"
			req := hold.Request{Bead: strings.TrimSpace(args[0]), Reason: strings.TrimSpace(reason)}
			if req.Bead == "" || req.Reason == "" {
				return errors.New("name the bead and the --reason it waits for placement")
			}
			a, err := openArms(db, req.Bead, true)
			if err != nil {
				fmt.Fprintf(stderr, "%s: could not reach %s's store and its dispatch lock (%v). Nothing was written\n", prog, req.Bead, err)
				return exit(4)
			}
			var self []string
			for _, v := range []string{"GC_SESSION_NAME", "GC_SESSION_ID", "GC_AGENT", "GC_ALIAS"} {
				if s := strings.TrimSpace(os.Getenv(v)); s != "" {
					self = append(self, s)
				}
			}
			h := &hold.Holds{Ledger: a.Ledger, Locked: a.Locked, Declared: declaredMarks(req.Bead), Self: self, Actor: actor(), DB: db, Now: time.Now}
			out, err := h.Hold(req)
			switch {
			case hold.Refused(err):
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
	cmd.Flags().StringVar(&reason, "reason", "", "why the bead waits for placement, written in its note")
	cmd.Flags().StringVar(&db, "db", "", "the store, a store's .beads directory")
	return cmd
}

const beadPlaceLong = `Places a bead held for placement, one carrying Gas City's hold:mayor label in
any spelling (docs/steering.md): its parent, or none, its dispatch, then the
lift of its hold, in one order.

  gctk bead place <bead> --under <parent> [--shift <±n>] [--route <rig>/<pool>] [--on <formula>]
  gctk bead place <bead> --standalone [--route <rig>/<pool>] [--on <formula>]

It clears a route, and returns a bead the Product Owner set aside, held at
bd's deferred status, to open, as bd undefer does. With --under it then
removes a relates-to link between the bead and the parent, sets the parent and
moves --shift through queue-priority.sh move. It settles the bead's priority (queue-priority.sh
settle), then dispatches, then lifts the hold with a note in one write, and
each write's exit decides whether it landed. With no --route it sends the bead
to the polecat pool of its rig, and with no --on on that pool's default
formula. While a wait holds the bead or a parent above it, such as a park on
the epic, it arms the dispatch (gctk bead arm) instead of slinging, so the run
starts once nothing holds it.

It refuses a closed bead, PR-finishing work (anchor_bead), a bead
hold:external also holds, a status other than open or deferred, a parent that
is closed or not in the bead's store, --standalone on a bead that has a parent, and a bead
an arm already sends to another pool or on another formula. A bead with no
hold:mayor is refused, or reported as placed already when a live run, a route,
an arm or an assignee shows its dispatch; a first reaction's run shows none,
since it triages the bead and works none of it. A dispatch that fails leaves
the hold on, so the bead stays in the queue. Running it again after a stop at
any write finishes the placement without a second run: it dispatches nothing
once an assignee, a merge_result, a live run or an arm shows a dispatch, and gc
sling refuses a second live run of one formula at one bead (exit 3). A run that
ends without claiming, landing or closing its bead leaves none of these, so a
stop at the lift names the lift by hand, which dispatches nothing.

--db names the store, a store's .beads directory. Without it the placement is
made in the store of the rig whose prefix begins the bead's id. GCTK_SCRIPTS_DIR
names the pack's scripts, where queue-priority.sh is.

exit: 0 placed, or placed already
      2 usage, or refused: nothing written
      4 a read, a write or the dispatch did not land, and the message says what did`

func newBeadPlaceCmd(stdout, stderr io.Writer) *cobra.Command {
	var db string
	var req place.Request
	cmd := &cobra.Command{
		Use:   "place <bead> (--under <parent> [--shift <±n>] | --standalone) [--route <rig>/<pool>] [--on <formula>] [--db <path>]",
		Short: "place a bead held for placement: its parent or none, its dispatch, then its hold lifted",
		Long:  beadPlaceLong,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			const prog = "gctk bead place"
			req.Bead = strings.TrimSpace(args[0])
			if err := place.Validate(req); err != nil {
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
			p := &place.Places{Ledger: l, Runtime: rt, Arm: a.Arm, Rig: rig, DB: db, Scripts: os.Getenv("GCTK_SCRIPTS_DIR"), Now: time.Now,
				Log: func(line string) { fmt.Fprintf(stderr, "%s: %s\n", prog, line) }}
			out, err := p.Place(req)
			switch {
			case place.Refused(err):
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
	cmd.Flags().StringVar(&req.Under, "under", "", "the epic or Delivery the bead goes under")
	cmd.Flags().BoolVar(&req.Standalone, "standalone", false, "place the bead with no parent, at its own priority")
	cmd.Flags().StringVar(&req.Shift, "shift", "", "the bead's shift against its parent, such as +1 for one level later")
	cmd.Flags().StringVar(&req.Route, "route", "", "the pool the bead is sent to, as <rig>/<pool>; the rig's polecat pool when unnamed")
	cmd.Flags().StringVar(&req.Formula, "on", "", "the formula the bead is poured on; the pool's default when unnamed")
	cmd.Flags().StringVar(&db, "db", "", "the store, a store's .beads directory")
	return cmd
}

// rigOf is the rig whose bead prefix begins id, the longest when several do,
// and its store, a .beads directory, from the rigs the city names.
// declaredMarks reads the marks a formula declares on its steps, as the city
// resolves it for the rig whose store holds bead, which a run of it would
// carry once poured.
func declaredMarks(bead string) func(formula string) (waits.Marks, error) {
	return func(formula string) (waits.Marks, error) {
		rt := gascity.New()
		rig, _, err := rigOf(rt, bead)
		if err != nil {
			return waits.Marks{}, err
		}
		steps, err := rt.FormulaSteps(rig, formula)
		if err != nil {
			return waits.Marks{}, err
		}
		return waits.DeclaredMarks(steps), nil
	}
}

func rigOf(rt gascity.Runtime, id string) (name, store string, err error) {
	rigs, err := rt.Rigs()
	if err != nil {
		return "", "", fmt.Errorf("the city's rigs did not read (%v), so the store that holds %s cannot be named", err, id)
	}
	best := ""
	for _, r := range rigs {
		if r.Prefix != "" && r.Path != "" && strings.HasPrefix(id, r.Prefix+"-") && len(r.Prefix) > len(best) {
			best, name, store = r.Prefix, r.Name, filepath.Join(r.Path, ".beads")
		}
	}
	if name == "" {
		return "", "", fmt.Errorf("no rig's store holds %s: its prefix names no rig the city names", id)
	}
	return name, store, nil
}
