package waits_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"github.com/pelletier/go-toml/v2"

	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
)

// formulasDir is the pack's formulas, from this package's directory.
const formulasDir = "../../../formulas"

// workGate is a step's call of work-gate.sh, which ends the run on a bead that
// a wait holds.
var workGate = regexp.MustCompile(`work-gate\.sh"? --convoy`)

// formulaStep is a formula's step as its file writes it, with the steps nested
// under it.
type formulaStep struct {
	ID          string        `toml:"id"`
	Description string        `toml:"description"`
	Children    []formulaStep `toml:"children"`
}

// A formula's first step holds a bead that still waits when its load-context
// runs work-gate.sh. So the holding formulas are the pack's formulas that have
// such a step, and no other. A run whose open steps hold none that ends in
// .load-context reads as started, so a formula runs the gate at its
// load-context and at no other step.
func TestHoldingFormulasRunTheWorkGate(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(formulasDir, "*.toml"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no formula found in %s (%v)", formulasDir, err)
	}
	var gated []string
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
				if !workGate.MatchString(st.Description) {
					continue
				}
				if st.ID != "load-context" {
					t.Errorf("%s runs work-gate.sh at its step %s: a run reads as started once it has no open load-context step, so the gate runs at load-context", f.Formula, st.ID)
				}
				if !slices.Contains(gated, f.Formula) {
					gated = append(gated, f.Formula)
				}
			}
		}
		walk(f.Steps)
	}
	holding := waits.HoldingFormulas()
	slices.Sort(gated)
	slices.Sort(holding)
	if len(gated) == 0 {
		t.Fatal("no formula's step runs work-gate.sh, so nothing was checked")
	}
	if !slices.Equal(gated, holding) {
		t.Errorf("the formulas that run work-gate.sh are %v, and waits names %v as the formulas whose first step holds a bead that still waits: name each of the first in waits' holdingFormulas, and no other", gated, holding)
	}
}
