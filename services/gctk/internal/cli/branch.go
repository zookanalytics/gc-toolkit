package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/branch"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/review"
)

// gctk branch bring-current is the one verb that brings a branch current with
// its upstream, through the branch domain (docs/gctk-architecture.md, "The
// surface").

func newBranchCmd(stdout, stderr io.Writer) *cobra.Command {
	return group("branch", "a branch work is on: bringing it current with its upstream",
		`A branch work is on, a PR's or an integration effort's: bringing it current
with its upstream (branch bring-current).`,
		newBranchBringCurrentCmd(stdout, stderr))
}

const branchBringCurrentLong = `Brings the branch of a bead current with its upstream: it merges the upstream
in, a fast-forward when the branch holds nothing the upstream lacks, and never
a rebase. The upstream is the target of the PR the bead owns when the PR is on
the record, the anchor's PR for a rework child, else the target the bead
records, else the rig's default branch. A merge that conflicts goes to an
agent, never to a person.

With --here it merges into the checkout it runs in, for a caller that works the
branch there: the refinery in the tree it prepares a bead in, a PR's review
run in its worktree, a polecat on the branch it resumes. A checkout that
already holds the upstream is current. A merge that conflicts stays in git's
merge state: resolve each file, commit the merge with what collided and what
you decided, and run it again. It pushes nothing, since the caller's own push
carries the merge. --target names another upstream than the bead's, which only
--here takes.

Without --here, run it in a checkout of the bead's rig, such as your worktree
or your home: the rig is the one whose prefix begins the bead's id, whatever
GC_RIG names, and a checkout of another repository is refused. It hands the
branch to the agent that works it. A branch whose PR is on the record goes to
the PR's review run, as an ask on the bead that owns the PR (gctk review ask),
and a rework child's PR is its anchor's. Any other branch goes to the rig's
refinery, as a request titled "Bring <branch> current with <target>", when the
refinery holds the bead, such as an integration effort's landing bead.
--waiting-on makes the ask or the request wait on a bead, such as work that
must land upstream first, so no worker takes it before that bead closes. The
wait is written as the ask or the request is filed. An ask for the branch at
the upstream's tip the call reads, open or closed, that waits on exactly the
beads named is found, not filed again, and one that waits on other beads is
left as it stands while a new one is filed. A closed ask found this way reads
current when the branch holds that tip, and is refused, naming the ask, when it
does not. Each call files a request of its own. Another worker's branch, such
as a polecat's, is refused: that worker brings it current with --here.

Run by the rig's refinery on a request assigned to it, it works the request.
It merges with no checkout and pushes the branch through branch-push.sh, from
the scripts directory GCTK_SCRIPTS_DIR names, under the lease on the commit it
read. The request closes only once the branch holds the upstream's tip, as the
call found it or as it pushed it. A merge that conflicts pushes nothing and
files a task on the branch, which the request and the bead wait on, sent to
the rig's polecat pool on mol-polecat-work with direct as its merge strategy,
so the polecat's merge lands on the branch as a fast-forward and the request
comes back to the refinery once it lands. Any other reading stops the call
with nothing written, and its line names the reading: the bead has closed,
records no branch, owns a PR on the record or is not held by the rig's
refinery, or origin carries no such branch.

exit: 0 the branch holds its upstream, or went to its worker
      1 usage
      2 a read, the merge, the push or a write did not answer or failed, or a
        request stopped, and nothing it changed is lost: run it again
      3 the merge conflicts: with --here it stays in git's merge state for you;
        on a request a polecat's task resolves it
      4 refused, and nothing was changed`

func newBranchBringCurrentCmd(stdout, stderr io.Writer) *cobra.Command {
	var here bool
	var target string
	var waits []string
	cmd := &cobra.Command{
		Use:         "bring-current <bead> [--here [--target <branch>] | --waiting-on <bead>...]",
		Short:       "bring a bead's branch current with its upstream, or hand it to the agent that works it",
		Long:        branchBringCurrentLong,
		Args:        cobra.ExactArgs(1),
		Annotations: map[string]string{usageExitKey: "1"},
		RunE: func(_ *cobra.Command, args []string) error {
			bead := strings.TrimSpace(args[0])
			if bead == "" {
				return errors.New("name the bead whose branch it is")
			}
			target = strings.TrimSpace(target)
			if target != "" && !here {
				return errors.New("--target names the upstream only for a merge here, with --here")
			}
			for _, w := range waits {
				if strings.TrimSpace(w) == "" {
					return errors.New("--waiting-on names the bead the ask or request waits on")
				}
			}
			if here && len(waits) > 0 {
				return errors.New("--waiting-on is for an ask or a request, and a merge here waits on nothing")
			}
			return exit(bringCurrent(bead, target, here, waits, stdout, stderr))
		},
	}
	cmd.Flags().BoolVar(&here, "here", false, "merge into the checkout it runs in, for a caller that works the branch there")
	cmd.Flags().StringVar(&target, "target", "", "with --here, the upstream to merge in, when it is not the bead's target")
	cmd.Flags().StringArrayVar(&waits, "waiting-on", nil, "a bead the ask or request waits on, which must close before a worker takes it, once per bead")
	return cmd
}

func bringCurrent(bead, target string, here bool, waits []string, stdout, stderr io.Writer) int {
	fail := func(code int, err error) int {
		fmt.Fprintf(stderr, "gctk branch bring-current: %v\n", err)
		return code
	}
	dir, err := os.Getwd()
	if err != nil {
		return fail(2, fmt.Errorf("the checkout's directory did not read: %w", err))
	}
	// The store is the one gc routes the bead to, and no --db names another:
	// queue-priority.sh and gc sling each find a bead's store from its id, so
	// they write only in the routed store.
	_, l, err := storeOf("", bead)
	if err != nil {
		return fail(2, err)
	}
	b := &branch.Branches{Ledger: l, Runtime: gascity.New().In(dir), Dir: dir, Self: sessionNames(), Now: time.Now, Actor: actor()}
	var res branch.Result
	switch {
	case here:
		res, err = b.Here(bead, target)
	default:
		res, err = b.Bring(bead, waits...)
	}
	var refused *branch.Refusal
	var reviewRefused *review.Refusal
	var stopped *branch.Stop
	switch {
	case errors.As(err, &refused), errors.As(err, &reviewRefused):
		return fail(4, err)
	case errors.As(err, &stopped), err != nil:
		return fail(2, err)
	}
	fmt.Fprintf(stdout, "%s: %s: %s\n", bead, res.Outcome, res.Why)
	for _, f := range res.Conflicts {
		fmt.Fprintf(stdout, "  %s\n", f)
	}
	if res.Outcome == branch.Conflict {
		return 3
	}
	return 0
}
