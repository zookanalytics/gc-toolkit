package waits_test

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

// formulasDir is the pack's formulas, from this package's directory.
const formulasDir = "../../../formulas"

// workGate is a step's call of work-gate.sh, which ends the run on a bead that
// a wait holds.
var workGate = regexp.MustCompile(`work-gate\.sh"? --convoy`)

// formulaStep is a formula's step as its file writes it, with the steps nested
// under it.
type formulaStep struct {
	ID          string            `toml:"id"`
	Description string            `toml:"description"`
	Metadata    map[string]string `toml:"metadata"`
	Children    []formulaStep     `toml:"children"`
}

// A reader tells the step that runs the work gate by the mark its formula gives
// that step, work_gate = "true" in its metadata table, which the pour copies
// onto the step's bead. So in each of the pack's formulas a step that runs
// work-gate.sh carries the mark, and a step that carries the mark runs it. A run
// whose open steps hold none that ends in .load-context reads as started, so
// the mark is on load-context and on no other step.
func TestEachStepThatRunsTheWorkGateCarriesItsMark(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(formulasDir, "*.toml"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no formula found in %s (%v)", formulasDir, err)
	}
	gated := 0
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var f struct {
			Formula string        `toml:"formula"`
			Steps   []formulaStep `toml:"steps"`
		}
		if err := toml.Unmarshal(raw, &f); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		var walk func([]formulaStep)
		walk = func(steps []formulaStep) {
			for _, st := range steps {
				walk(st.Children)
				runs, marked := workGate.MatchString(st.Description), st.Metadata["work_gate"] == "true"
				switch {
				case runs && !marked:
					t.Errorf("%s runs work-gate.sh at its step %s without the mark: set \"work_gate\" = \"true\" in that step's metadata", f.Formula, st.ID)
				case marked && !runs:
					t.Errorf("%s marks its step %s with work_gate, which runs no work-gate.sh", f.Formula, st.ID)
				case marked && st.ID != "load-context":
					t.Errorf("%s marks its step %s with work_gate: a run reads as started once it has no open load-context step, so the gate runs at load-context", f.Formula, st.ID)
				}
				if runs {
					gated++
				}
			}
		}
		walk(f.Steps)
	}
	if gated == 0 {
		t.Fatal("no formula's step runs work-gate.sh, so nothing was checked")
	}
}
