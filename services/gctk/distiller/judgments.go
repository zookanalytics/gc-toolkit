package distiller

import (
	"fmt"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

var taskKindKey = ledger.ReadOnly("task_kind", ledger.String,
	"A bead whose task_kind is feedback-pattern is a pattern bead, whose notes hold each distiller run's judgment "+
		"of it, which gctk distiller judgments reads.")

// patternKind is the task kind of a pattern bead.
const patternKind = "feedback-pattern"

// Judgment is one pattern's judgment by one distiller run: the pattern, its
// status, the section of its notes the run wrote last, and how many sections
// of that run its notes hold.
type Judgment struct {
	Pattern  string
	Status   string
	Section  string
	Sections int
}

// NotARun is a root that names no distiller run: no bead the store holds, or
// one that is no workflow root of the distiller's formula.
type NotARun struct{ Root, Why string }

func (e *NotARun) Error() string {
	return fmt.Sprintf("%s is no distiller run's root: %s", e.Root, e.Why)
}

// Judgments reads the judgments the distiller run whose root is root recorded
// on the pattern beads, in pattern id order. The judge step writes each as a
// note headed "## Judgment (<time>, distiller run <root>)", and a pattern's
// last such section is its judgment, since a later one replaces an earlier.
// A section runs from its heading to the next line that opens a section of
// the notes. It reads the root and every pattern bead, closed ones among
// them, from l's store. A read that fails returns its error, and a root that
// is no distiller run's returns a *NotARun.
func Judgments(l *ledger.Ledger, root string) ([]Judgment, error) {
	roots, err := l.Find(ledger.ByID(root).WithClosed())
	if err != nil {
		return nil, err
	}
	if len(roots) == 0 {
		return nil, &NotARun{Root: root, Why: "the store holds no such bead"}
	}
	kind, _, err := kindKey.Get(roots[0])
	if err != nil {
		return nil, err
	}
	formula, _, err := formulaNameKey.Get(roots[0])
	if err != nil {
		return nil, err
	}
	if kind != workflowKind || formula != Formula {
		return nil, &NotARun{Root: root, Why: fmt.Sprintf("its gc.kind is %q and its gc.formula_name %q", kind, formula)}
	}
	patterns, err := l.Find(ledger.Matching(taskKindKey, patternKind).WithClosed())
	if err != nil {
		return nil, err
	}
	var out []Judgment
	for _, p := range patterns {
		sections := runSections(p.Notes(), root)
		if len(sections) == 0 {
			continue
		}
		out = append(out, Judgment{Pattern: p.ID, Status: p.Status(), Section: sections[len(sections)-1], Sections: len(sections)})
	}
	return out, nil
}

// runSections is each section of notes that root's run wrote, in the order the
// notes hold them, each without its trailing blank lines.
func runSections(notes, root string) []string {
	heading := func(line string) bool {
		return strings.HasPrefix(line, "## Judgment (") && strings.HasSuffix(strings.TrimSpace(line), "distiller run "+root+")")
	}
	var out []string
	var cur []string
	open := false
	flush := func() {
		if open {
			out = append(out, strings.TrimRight(strings.Join(cur, "\n"), "\n "))
		}
		cur, open = nil, false
	}
	for _, line := range strings.Split(notes, "\n") {
		if strings.HasPrefix(line, "## ") {
			flush()
			open = heading(line)
		}
		if open {
			cur = append(cur, line)
		}
	}
	flush()
	return out
}
