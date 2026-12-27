package reaction

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pelletier/go-toml/v2"

	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
)

// declaredIn is the marks the pack's file of formula declares on its steps,
// which the pour copies onto a run's step beads, read as an arm's formula is
// read (waits.DeclaredMarks).
func declaredIn(t *testing.T, formula string) waits.Marks {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("../../../formulas", formula+".toml"))
	if err != nil {
		t.Fatal(err)
	}
	type step struct {
		Metadata map[string]string `toml:"metadata"`
		Children []step            `toml:"children"`
	}
	var f struct {
		Steps []step `toml:"steps"`
	}
	if err := toml.Unmarshal(raw, &f); err != nil {
		t.Fatalf("%s: %v", formula, err)
	}
	var tables []map[string]string
	var walk func([]step)
	walk = func(steps []step) {
		for _, st := range steps {
			tables = append(tables, st.Metadata)
			walk(st.Children)
		}
	}
	walk(f.Steps)
	return waits.DeclaredMarks(tables)
}

// A sling pours Formula, and a close exit and a wait's close send their bead
// to Closer. The readers tell their runs and the closer's arm by the marks the
// formulas declare, so Formula declares the first reaction's and Closer the
// closer's.
func TestTheFormulasAReactionSendsDeclareTheirMarks(t *testing.T) {
	if m := declaredIn(t, Formula); !m.FirstReaction {
		t.Errorf("a sling pours %s, whose steps declare no first_reaction mark (%+v), so its run reads as work in flight", Formula, m)
	}
	if m := declaredIn(t, Closer); !m.Closer {
		t.Errorf("a close exit and a wait's close send their bead to %s, whose steps declare no validating_closer mark (%+v), so its arm and its run read as work", Closer, m)
	}
}
