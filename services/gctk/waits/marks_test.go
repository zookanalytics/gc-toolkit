package waits_test

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

// reactionCheck is a step's call of gctk reaction check, a first reaction's
// first act, which reads whether the run may react.
var reactionCheck = regexp.MustCompile(`\breaction check\b`)

// eachStep calls visit with each step of each of the pack's formulas, the
// steps nested under a step included.
func eachStep(t *testing.T, visit func(formula string, st formulaStep)) {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(formulasDir, "*.toml"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no formula found in %s (%v)", formulasDir, err)
	}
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
				visit(f.Formula, st)
			}
		}
		walk(f.Steps)
	}
}

// A reader tells a first reaction's run by the mark its formula gives a step,
// first_reaction = "true" in its metadata table, which the pour copies onto
// the step's bead. A first reaction's first act is gctk reaction check, so in
// each of the pack's formulas a step that runs the check carries the mark, and
// a step that carries the mark runs the check.
func TestEachStepThatRunsTheReactionCheckCarriesItsMark(t *testing.T) {
	checked := 0
	eachStep(t, func(formula string, st formulaStep) {
		runs, marked := reactionCheck.MatchString(st.Description), st.Metadata["first_reaction"] == "true"
		switch {
		case runs && !marked:
			t.Errorf("%s runs gctk reaction check at its step %s without the mark: set \"first_reaction\" = \"true\" in that step's metadata", formula, st.ID)
		case marked && !runs:
			t.Errorf("%s marks its step %s with first_reaction, which runs no gctk reaction check", formula, st.ID)
		}
		if runs {
			checked++
		}
	})
	if checked == 0 {
		t.Fatal("no formula's step runs gctk reaction check, so nothing was checked")
	}
}

// A mark reads only as "true", and any other value reads as no mark, so a step
// that carries a mark's key with another value is one each reader passes over.
func TestEachMarkAStepCarriesReadsTrue(t *testing.T) {
	marks := map[string]int{"work_gate": 0, "first_reaction": 0, "validating_closer": 0}
	eachStep(t, func(formula string, st formulaStep) {
		for key := range marks {
			v, ok := st.Metadata[key]
			if !ok {
				continue
			}
			marks[key]++
			if v != "true" {
				t.Errorf("%s gives its step %s the mark %s = %q, which every reader reads as no mark: set it to \"true\" or remove it", formula, st.ID, key, v)
			}
		}
	})
	for key, n := range marks {
		if n == 0 {
			t.Errorf("no formula's step carries %s, so its readers read every run of the pack's formulas as without it", key)
		}
	}
}
