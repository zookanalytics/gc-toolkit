package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/epic"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// `gctk epic members` is the read of what landed under an epic that an epic's
// evaluation, and a review of the epic that makes the reads itself, rests on
// (skills/epic-evaluation/SKILL.md, item 7). The epic package walks the
// parent-child edges. This command opens the store that holds the bead and
// prints the walk, or nothing when a read of it failed.

const epicMembersLong = `Lists what sits under a bead, an epic or a Delivery, one line for each bead,
and under each Delivery beneath it, indented, what sits under that Delivery,
through Deliveries, closed ones among them:

  <id> [<type> <status>] <closed> <merged commit> <PR> <title>

<closed> is the close time the store stamps, and <merged commit> and <PR> are
what the bead's PR record names. Each is "-" when there is none. A Delivery is
an epic with no hypothesis of its own. An epic with one is an epic of its own,
whose members its own evaluation reads, so the line under it says so and its
members are not listed. A Delivery the walk already reached under another bead
lists its members once, where it was first reached.

What sits under a bead is read from its parent-child edges, because
gc bd list --parent also returns a bead whose id sits under the parent's and
that carries no parent-child edge, such as one moved out from under it.

A bead with nothing under it prints "nothing sits under it" in place of its
members, so an empty answer always prints a line. When a read does not answer,
it prints nothing on stdout and says so on stderr, since a walk it could not
finish is not one that found no work.

It reads the store gc routes the bead to.

exit: 0 listed, or nothing sits under it
      1 a read did not answer, or the bead did not resolve, so what sits under
        it is unknown
      2 usage`

// The exit codes epicMembersLong states.
const (
	membersExitDone    = 0
	membersExitNoStore = 1
)

// membersNone is what the command prints in place of the members of a bead
// with none.
const membersNone = "nothing sits under it"

func newEpicMembersCmd(stdout, stderr io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "members <bead>",
		Short: "what sits under an epic or a Delivery, through its Deliveries, with each bead's close, merged commit and PR",
		Long:  epicMembersLong,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			id := strings.TrimSpace(args[0])
			if id == "" {
				return fmt.Errorf("no bead: the epic or Delivery to read is the one argument")
			}
			l, err := ledger.Open("", id)
			if err != nil {
				fmt.Fprintf(stderr, "gctk epic members: the store of %s did not resolve (%v), so what sits under it is unknown: run it again before you weigh its work\n", id, err)
				return exit(membersExitNoStore)
			}
			return exit(epicMembers(l, id, stdout, stderr))
		},
	}
}

// epicMembers prints what sits under id once the whole walk has read, so a
// read that fails leaves stdout empty.
func epicMembers(l *ledger.Ledger, id string, stdout, stderr io.Writer) int {
	members, err := epic.Members(l, id)
	if err != nil {
		fmt.Fprintf(stderr, "gctk epic members: what sits under %s did not read (%v), so its work is unknown: run it again before you weigh its work\n", id, err)
		return membersExitNoStore
	}
	writeMembers(stdout, members, "")
	return membersExitDone
}

// writeMembers writes each member on its line after indent, and under each
// Delivery its own members, or the line that says why they are not listed.
func writeMembers(w io.Writer, members []epic.Member, indent string) {
	if len(members) == 0 {
		fmt.Fprintln(w, indent+membersNone)
		return
	}
	for _, m := range members {
		fmt.Fprintln(w, indent+memberLine(m))
		switch {
		case m.OwnEpic:
			fmt.Fprintln(w, indent+"  an epic of its own: its members are read with it")
		case m.Repeat:
			fmt.Fprintln(w, indent+"  its members are listed where it is first reached")
		case m.Delivery:
			writeMembers(w, m.Under, indent+"  ")
		}
	}
}

// memberLine is m as one line, each control character a space.
func memberLine(m epic.Member) string {
	dash := func(s string) string {
		if s = strings.TrimSpace(s); s == "" {
			return "-"
		}
		return s
	}
	return oneLine(fmt.Sprintf("%s [%s %s] %s %s %s %s", m.ID, dash(m.IssueType), dash(m.Status), dash(m.ClosedAt),
		dash(m.MergedSHA), dash(m.PRURL), m.Title))
}
