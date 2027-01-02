package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm"
	"github.com/zookanalytics/gc-toolkit/services/gctk/epic"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// `gctk epic evaluate` is the pass the epic-evaluation order runs in each rig
// (orders/epic-evaluation.toml), and with --dry-run the read a portfolio sync
// takes each epic's evaluation from. The epic package holds the rule. This
// command opens the rig's store, runs the pass, and prints each epic's line.

const epicEvaluateLong = `Files the evaluation of each epic in the rig's store that is due one, and sends
it on mol-polecat-report to the rig's polecat-top pool, the polecat pool on the
city's top model. The epic-evaluation order runs it in each rig once an hour.

An epic is due an evaluation when all three of these hold:
  - the shared reader the helm board reads gives the epic, or one of its
    Deliveries, the ruling ask, and no park holds that row or a bead above it.
    A Delivery's row stands for its epic, the bead a review rules on.
  - no evaluation of the epic is open, none closed after the latest close of a
    bead under the epic, its Deliveries' members included, and no ruling was
    recorded on the epic after that close (epic_ruling_at).
  - no open conversation tracks the epic, one of its Deliveries or one of
    their members, stays on one of them by the blocks edge a stay writes, or
    answers a human gate or a decision that holds one of them.

An evaluation is a task with a tracks edge onto its epic and task_kind
epic-evaluation with its label, filed in one create, whose description names
the epic and the gc-toolkit.epic-evaluation skill and nothing else. A pass also
sends an open evaluation that nothing sends and nothing holds, such as one
whose sling failed after its create. An open evaluation of an epic that no
longer waits for a ruling is left as it is until the epic does again.

Each epic that waits for a ruling gets one JSON line on stdout, longest waiting
first: its id (epic), title, the rows that read the ruling ask, its state, why,
the evaluation the state names, its proposal, its last close and what the pass
did (outcome). Its state is the first of these that holds:
  running       an open evaluation the city carries, in flight or sent
  unsent        an open evaluation nothing sends and nothing holds; the pass
                sends it
  stalled       an open evaluation the city does not carry, which why names
  ruled         a ruling recorded after the last close, later than any
                evaluation since
  evaluated     an evaluation closed after the last close, whose close reason
                is the proposal
  parked        a park holds each of its rows, which why names
  conversation  an open conversation is on it, which why names
  due           the pass files its evaluation and sends it
  unread        a close or ruling time does not read, which why names, and the
                pass does nothing for it
The outcome is filed, sent, left for the next pass at the deadline, or failed
with why. The summary goes to stderr.

--dry-run files and sends nothing and prints each epic with its state: the read
a portfolio sync takes.

A pass starts no create or sling once less of its deadline is left than its
slowest took, each figure taken in whole seconds as its upper bound, and the
next pass takes the rest. The deadline is GC_EPIC_EVALUATION_TIMEOUT, a
duration such as 300s, and 300s when unset.

A pass takes the rig's evaluation lock, epic-evaluation-<rig>.lock in the
city's .gc/runtime/packs/gc-toolkit, without waiting before it reads the
store, and holds it to its last write. Of passes that overlap, the order's
and any started by hand or by gc order run, the one that holds the lock
reads, files and sends, and each other files and sends nothing, prints no
line and exits 0. --dry-run takes no lock.

--rig names the rig whose store it reads and whose polecat-top pool runs each
evaluation, as gc bd --rig takes it, and GC_RIG names it when --rig is unset.
A --dry-run with neither reads the store gc resolves for this session.

exit: 0 read, and every create and sling landed, or another pass holds the
        rig's evaluation lock
      1 a read failed, the roster names no one polecat-top pool in the rig, no
        rig is named, the deadline does not read, the evaluation lock could
        not be taken, or a create or a sling failed, which its line names
      2 usage, or a name gc bd --rig names no store for`

// The exit codes epicEvaluateLong states.
const (
	evaluateExitDone   = 0
	evaluateExitFailed = 1
	evaluateExitUsage  = 2
)

func newEpicEvaluateCmd(stdout, stderr io.Writer) *cobra.Command {
	var rig string
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "evaluate [--rig <rig>] [--dry-run]",
		Short: "file and send the evaluation of each epic in the rig due one, or with --dry-run list where each stands",
		Long:  epicEvaluateLong,
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return exit(epicEvaluate(strings.TrimSpace(rig), dryRun, gascity.New(), stdout, stderr))
		},
	}
	cmd.Flags().StringVar(&rig, "rig", "", "the `rig` whose epics it reads and whose polecat-top pool runs each evaluation; default GC_RIG")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "file and send nothing, and print each epic with its state")
	return cmd
}

// epicEvaluate runs one pass over the rig's store, or a dry run, printing each
// epic's line on stdout and the summary on stderr, and returns the exit.
func epicEvaluate(rig string, dryRun bool, rt gascity.Runtime, stdout, stderr io.Writer) int {
	const prog = "gctk epic evaluate"
	timeout := os.Getenv(epic.DeadlineVar)
	if timeout == "" {
		timeout = epic.DeadlineDefault
	}
	deadline, err := epic.Deadline(timeout)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v. Nothing is filed or sent\n", prog, err)
		return evaluateExitFailed
	}
	if rig == "" {
		rig = strings.TrimSpace(os.Getenv("GC_RIG"))
	}
	if rig == "" && !dryRun {
		fmt.Fprintf(stderr, "%s: %v, and --rig names none. Nothing is filed or sent\n", prog, epic.ErrNoRig)
		return evaluateExitFailed
	}
	var locks string
	if !dryRun {
		if locks, err = arm.LockDir(rt); err != nil {
			fmt.Fprintf(stderr, "%s: the rig's evaluation lock has no directory: %v. Nothing is filed or sent\n", prog, err)
			return evaluateExitFailed
		}
	}
	l, code := epicEvaluateOpen(rig, stderr)
	if l == nil {
		return code
	}
	e := &epic.Evaluations{Ledger: l, Runtime: rt, Rig: rig, Locks: locks, Now: now}
	enc := json.NewEncoder(stdout)
	failed := false
	summary, err := e.Sweep(dryRun, deadline, func(r epic.Reading) {
		failed = failed || r.Outcome == epic.Failed
		_ = enc.Encode(r)
	})
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", prog, err)
		return evaluateExitFailed
	}
	fmt.Fprintf(stderr, "%s: %s\n", prog, summary)
	if failed {
		return evaluateExitFailed
	}
	return evaluateExitDone
}

// epicEvaluateOpen opens the store of the rig named, or the one gc resolves for
// this session when rig is empty, and returns nil with the exit when it cannot.
func epicEvaluateOpen(rig string, stderr io.Writer) (*ledger.Ledger, int) {
	const prog = "gctk epic evaluate"
	if rig != "" {
		path, ok, err := ledger.RigStore(rig)
		switch {
		case err != nil:
			fmt.Fprintf(stderr, "%s: the rig's store did not resolve (%v). Nothing is filed or sent\n", prog, err)
			return nil, evaluateExitFailed
		case !ok:
			fmt.Fprintf(stderr, "%s: gc names no rig %q: give --rig a rig it names\n", prog, rig)
			return nil, evaluateExitUsage
		}
		// RigStore names no store for the city's own name, so rig is not the city's row.
		return ledger.OpenScope(path, ledger.RigScope(rig, "", false)), evaluateExitDone
	}
	l, err := ledger.Open("")
	if err != nil {
		fmt.Fprintf(stderr, "%s: the store did not resolve (%v). Nothing is read\n", prog, err)
		return nil, evaluateExitFailed
	}
	return l, evaluateExitDone
}
