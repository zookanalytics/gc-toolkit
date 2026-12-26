package wait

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

// The wait's close arms closer, and its retry, a hold and a placement tell
// that arm and its run from work by the closer's mark, so the formula the wait
// arms declares it.
func TestTheCloserTheWaitArmsDeclaresItsMark(t *testing.T) {
	if m := declaredIn(t, closer); !m.Closer {
		t.Errorf("the wait arms %s as its closer, whose steps declare no validating_closer mark (%+v), so its arm and its run read as work", closer, m)
	}
}
