package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/beadread"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing"
)

// `gctk bead read <bead>` prints one bead's working context, through the
// beadread package, from one read of its store. It renders text and holds no
// rule: the package composes the reading, and the domains it asks decide.

var beadReadLong = fmt.Sprintf(`Prints one bead's working context from one read of its store, for an agent
orienting on it, so one call says what the bead is and what holds it.

The core is the bead's title, status, priority, type, task kind and assignee,
the store that answered, its route and the route Gas City's sling stamped on
it, its origin, its headline, the record an older first reaction left on it,
and its anchor record when it carries one. The edges hold nothing: its parent,
its relates-to links, the beads that track it, and the beads that wait on it by
a blocks or an until edge, the open ones first, %d named and the rest counted.
The frontier is what holds it, as gctk bead holds answers, with the verdict
gctk bead stands gives: ready when nothing holds it, advancing when every wait
behind that advances, and stuck when one does not, with each wait and how far
the city carries it, its closed blockers counted and its wait edges into
another store listed. A bead with children adds them: each direct child
counted by status, and each open one named with how far the city carries it.

--full adds what a sitting opens on: the bead's own human gates with their
answers, the conversations about it with their outcomes, where its pull request
stands while its record shows the PR open, as gctk pr status prints it, and its
description and its notes whole.

A read that does not answer leaves the rest: the part it belonged to says why
it is unread, and a verdict it fed is stuck.

--db names the store to read, a store's .beads directory. Without it the
command reads the store gc routes a read of the bead to.

exit: 0 the whole context read
      1 a part did not read, and the part says why
      2 usage
      4 the store holds no bead by that id`, beadread.AwaitedCap)

func newBeadReadCmd(stdout, stderr io.Writer) *cobra.Command {
	var db string
	var full bool
	cmd := &cobra.Command{
		Use:   "read <bead> [--full] [--db <path>]",
		Short: "one bead's working context in one read: its core, its edges, what holds it and how far each wait advances, its children, and with --full what a sitting opens on",
		Long:  beadReadLong,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			id := strings.TrimSpace(args[0])
			if id == "" {
				return errors.New("name the bead by its id")
			}
			return exit(beadRead(db, id, full, stdout, stderr))
		},
	}
	cmd.Flags().BoolVar(&full, "full", false,
		"add what a sitting opens on: the bead's gates and conversations with their outcomes, its open PR, its description and its notes")
	cmd.Flags().StringVar(&db, "db", "", "the store to read, a store's .beads directory")
	return cmd
}

func beadRead(db, id string, full bool, stdout, stderr io.Writer) int {
	r, err := beadread.Read(context.Background(), db, id, full)
	var nh *beadread.NotHeldError
	switch {
	case errors.As(err, &nh):
		fmt.Fprintf(stderr, "gctk bead read: %v, so there is nothing to read (pass --db <path>/.beads if it lives in another store)\n", err)
		return 4
	case err != nil:
		fmt.Fprintf(stderr, "gctk bead read: could not read %s: %v\n", id, err)
		return 1
	}
	writeReading(stdout, r)
	if r.Unread() {
		return 1
	}
	return 0
}

// writeReading prints r as text.
func writeReading(w io.Writer, r *beadread.Reading) {
	s := r.Subject
	line := func(label, value string) { fmt.Fprintf(w, "  %-11s %s\n", label, value) }
	fmt.Fprintf(w, "%s\n\n", s.ID)
	line("Title", cmp.Or(s.Title, "(untitled)"))
	line("Status", s.Status)
	line("Priority", fmt.Sprint(s.Priority))
	line("Type", cmp.Or(s.IssueType, "(none)"))
	if s.TaskKind != "" {
		line("Task kind", s.TaskKind)
	}
	line("Assignee", cmp.Or(s.Assignee, "(unassigned)"))
	if r.Store != "" {
		line("Store", r.Store)
	}
	if s.RoutedTo != "" {
		line("Routed to", s.RoutedTo)
	}
	if s.ExecutionRoutedTo != "" {
		line("Execution", s.ExecutionRoutedTo+"  (provenance, not a live route)")
	}
	if s.Origin != "" {
		line("Origin", s.Origin)
	}
	if s.Takeaway != "" {
		settled := ""
		if s.TakeawaySettled {
			settled = "  [settled]"
		}
		line("Takeaway", s.Takeaway+settled)
	}
	if s.FirstReaction != "" {
		target := ""
		if s.FirstReactionTarget != "" {
			target = " → " + s.FirstReactionTarget
		}
		line("First react", s.FirstReaction+target)
	}
	if a := s.Anchor; a != nil {
		fmt.Fprintf(w, "\n  Anchor\n")
		fmt.Fprintf(w, "    merge_result  %s\n", a.MergeResult)
		if a.PRNumber != "" {
			fmt.Fprintf(w, "    pr            #%s\n", a.PRNumber)
		}
		fmt.Fprintf(w, "    branch        %s\n", cmp.Or(a.Branch, "(unset)"))
		fmt.Fprintf(w, "    merged_target %s\n", cmp.Or(a.MergedTarget, "(unset)"))
	}
	writeEdges(w, r.Edges)
	writeFrontier(w, r.Frontier)
	if c := r.Children; c != nil {
		fmt.Fprintf(w, "\n  Children\n")
		if c.Total > 0 {
			fmt.Fprintf(w, "    children    %d total · %d open · %d closed · %d advancing · %d stuck\n",
				c.Total, c.Open, c.Closed, c.Advancing, c.Stuck)
		}
		if c.Unread != "" {
			fmt.Fprintf(w, "    unread      %s\n", c.Unread)
		}
		for _, ch := range c.OpenNamed {
			fmt.Fprintf(w, "    open        %s  %s (%s, %s)\n", ch.ID, ch.Title, ch.Status, advanceText(ch.ID, ch.Advance))
		}
	}
	if r.Full != nil {
		writeFull(w, r.Full)
	}
}

func writeEdges(w io.Writer, e beadread.Edges) {
	fmt.Fprintf(w, "\n  Edges\n")
	if e.Unread != "" {
		fmt.Fprintf(w, "    unread      %s\n", e.Unread)
	}
	if e.Parent != nil {
		fmt.Fprintf(w, "    parent      %s  %s (%s)\n", e.Parent.ID, e.Parent.Title, cmp.Or(e.Parent.Status, "?"))
	}
	refs := func(rs []beadread.Ref) string {
		var out []string
		for _, r := range rs {
			out = append(out, fmt.Sprintf("%s (%s)", r.ID, cmp.Or(r.Status, "?")))
		}
		return strings.Join(out, ", ")
	}
	if len(e.RelatesTo) > 0 {
		fmt.Fprintf(w, "    relates-to  %d: %s\n", len(e.RelatesTo), refs(e.RelatesTo))
	}
	if len(e.TrackedBy) > 0 {
		fmt.Fprintf(w, "    tracked-by  %d: %s\n", len(e.TrackedBy), refs(e.TrackedBy))
	}
	if e.Awaited > 0 {
		var named []string
		for _, a := range e.AwaitedBy {
			named = append(named, fmt.Sprintf("%s (%s, %s)", a.ID, a.Status, a.Edge))
		}
		more := ""
		if n := e.Awaited - len(e.AwaitedBy); n > 0 {
			more = fmt.Sprintf(", and %d more", n)
		}
		fmt.Fprintf(w, "    awaited-by  %d (%d open): %s%s\n", e.Awaited, e.AwaitedOpen, strings.Join(named, ", "), more)
	}
	if e.Parent == nil && len(e.RelatesTo) == 0 && len(e.TrackedBy) == 0 && e.Awaited == 0 && e.Unread == "" {
		fmt.Fprintf(w, "    (none)\n")
	}
}

func writeFrontier(w io.Writer, f beadread.Frontier) {
	fmt.Fprintf(w, "\n  Frontier\n")
	fmt.Fprintf(w, "    verdict     %s (%s)\n", f.Verdict, f.Holds)
	if f.Unread != "" {
		fmt.Fprintf(w, "    unread      %s\n", f.Unread)
	}
	fmt.Fprintf(w, "    blockers    %d open · %d closed\n", len(f.Open), f.ClosedBlockers)
	for _, o := range f.Open {
		extra := ""
		if o.Ancestor != "" {
			extra += " on ancestor " + o.Ancestor
		}
		if o.Unjudged {
			extra += ", waits-for, unjudged"
		}
		fmt.Fprintf(w, "    open        %s  %s (%s, %s)%s\n", o.ID, o.Title, o.Status, advanceText(o.ID, o.Advance), extra)
	}
	if len(f.Foreign) > 0 {
		fmt.Fprintf(w, "    foreign     %s (edges into another store, which hold nothing)\n", strings.Join(f.Foreign, ", "))
	}
}

// advanceText is how far the city carries the bead id, in one phrase:
// advancing, stuck with why when it stops itself, or stuck on the bead that
// stops it, with why.
func advanceText(id string, a standing.Advance) string {
	if a.Advancing {
		return "advancing"
	}
	why := cmp.Or(a.Why, "unknown")
	if a.On == "" || a.On == id {
		return "stuck: " + why
	}
	return "stuck on " + a.On + ": " + why
}

func writeFull(w io.Writer, f *beadread.Full) {
	outcomes := func(title string, os []beadread.Outcome) {
		fmt.Fprintf(w, "\n  %s\n", title)
		if len(os) == 0 {
			fmt.Fprintf(w, "    (none)\n")
		}
		for _, o := range os {
			answer := ""
			if o.Answer != "" {
				answer = ": " + o.Answer
			}
			fmt.Fprintf(w, "    %s [%s] %s%s\n", o.ID, o.Status, o.Title, answer)
		}
	}
	outcomes("Gates", f.Gates)
	outcomes("Conversations", f.Conversations)
	if f.PR != nil {
		fmt.Fprintf(w, "\n  Pull request\n    %s\n", f.PR.Status)
		for _, c := range f.PR.Conditions {
			fmt.Fprintf(w, "    %s\n", c)
		}
	}
	if len(f.Unread) > 0 {
		fmt.Fprintf(w, "\n  Unread\n")
		for _, u := range f.Unread {
			fmt.Fprintf(w, "    %s\n", u)
		}
	}
	text := func(title, body string) {
		fmt.Fprintf(w, "\n  %s\n", title)
		if strings.TrimSpace(body) == "" {
			fmt.Fprintf(w, "(none)\n")
			return
		}
		fmt.Fprintf(w, "%s\n", strings.TrimRight(body, "\n"))
	}
	text("Description", f.Description)
	text("Notes", f.Notes)
}
