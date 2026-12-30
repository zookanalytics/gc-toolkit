package scenario

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
)

// List prints each scenario with its class and the model the class runs now,
// its last check, and whether it is due and why. It ends with the suite's
// figure, the share of failing runs with the rule across the complete checks
// of the last 30 days beside the 30 days before, each with the commits, models
// and CLI versions its runs span, and the count of lessons closed unproved.
func (s *Suite) List(ctx context.Context, w io.Writer) error {
	r, err := s.Read(ctx)
	if err != nil {
		return err
	}
	unproved, err := s.UnprovedLessons()
	if err != nil {
		return err
	}
	now := s.Now()
	for _, st := range r.States {
		sc := st.Scenario
		fmt.Fprintf(w, "%s: lesson %s, class %s on %s\n", sc.Name, sc.Lesson, sc.Role, st.Model)
		if c := st.Last; c != nil {
			fmt.Fprintf(w, "  last check: %s, commit %s, %s, %s: %s\n", day(c.Ended), short(c.Commit), c.Model, c.kind(), c.Counts())
		} else {
			fmt.Fprintln(w, "  last check: none")
		}
		if c := st.Open; c != nil {
			fmt.Fprintf(w, "  open check: begun %s, commit %s, %s: %s\n", day(c.Began), short(c.Commit), c.Model, c.Counts())
		}
		if len(st.Due) == 0 {
			fmt.Fprintf(w, "  due: no, its last check is due again on %s\n", day(st.Last.Ended.Add(Clock)))
		} else {
			fmt.Fprintf(w, "  due: %s\n", strings.Join(st.Due, "; "))
		}
	}
	fmt.Fprintln(w, "\nThe suite's runs with the rule, across complete checks:")
	recent, before := now.Add(-Clock), now.Add(-2*Clock)
	fmt.Fprintf(w, "  last 30 days: %s\n", figure(r.States, recent, now))
	fmt.Fprintf(w, "  30 days before: %s\n", figure(r.States, before, recent))
	fmt.Fprintf(w, "Lessons closed unproved: %d\n", unproved)
	return nil
}

// kind names a check's kind, as the list prints it.
func (c *Check) kind() string {
	if c.Proving {
		return "a fix's proving run"
	}
	return "check"
}

// figure is the share of failing runs with the rule across the complete checks
// that ended in [from, to), with the commits, models and CLI versions their
// runs span.
func figure(states []*State, from, to time.Time) string {
	var runs, fails int
	var commits, models, clis []string
	for _, st := range states {
		for c, complete := range st.complete {
			if !complete || c.Ended.Before(from) || !c.Ended.Before(to) {
				continue
			}
			g := graded(c.With)
			runs += len(g)
			fails += count(g, failsWith)
			commits = append(commits, short(c.Commit))
			models = append(models, c.Model)
			for _, run := range g {
				for cli, v := range run.CLIs {
					clis = append(clis, cli+" "+v)
				}
			}
		}
	}
	if runs == 0 {
		return "no complete check"
	}
	span := func(xs []string) string {
		slices.Sort(xs)
		return strings.Join(slices.Compact(xs), ", ")
	}
	out := fmt.Sprintf("%d of %s failed (%.1f%%); commits %s; models %s", fails, plural(runs, "run"),
		100*float64(fails)/float64(runs), span(commits), span(models))
	if len(clis) > 0 {
		out += "; CLIs " + span(clis)
	}
	return out
}
