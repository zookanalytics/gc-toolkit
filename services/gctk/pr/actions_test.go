package pr

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

// meaningWidth is how long an action's meaning may be: what fits one line of
// `gctk pr reconcile --help` in 80 columns beside the longest action's name.
const meaningWidth = 64

// The help of gctk pr reconcile lists the actions from Actions, so an action
// declared and not listed there would print on a run's line with no meaning
// anywhere. This reads the package's source for every Act constant, and holds
// each one that is not the PR watch's to be in Actions once, with a meaning of
// one line.
func TestEveryActionIsListedWithItsMeaning(t *testing.T) {
	watch := map[string]bool{ActSaved: true, ActUnchanged: true, ActUnowned: true}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	declared := map[string]string{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			spec, ok := n.(*ast.ValueSpec)
			if !ok {
				return true
			}
			for i, name := range spec.Names {
				if !strings.HasPrefix(name.Name, "Act") || i >= len(spec.Values) {
					continue
				}
				lit, ok := spec.Values[i].(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				value, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Fatalf("%s: %v", name.Name, err)
				}
				if !watch[value] {
					declared[value] = name.Name
				}
			}
			return true
		})
	}
	if len(declared) == 0 {
		t.Fatal("the package's source declares no Act constant, so this test read nothing")
	}
	listed := map[string]bool{}
	for _, a := range Actions {
		switch {
		case listed[a.Name]:
			t.Errorf("Actions lists %q twice", a.Name)
		case declared[a.Name] == "":
			t.Errorf("Actions lists %q, which no Act constant declares", a.Name)
		}
		listed[a.Name] = true
		switch n := utf8.RuneCountInString(a.Meaning); {
		case strings.TrimSpace(a.Meaning) == "" || strings.Contains(a.Meaning, "\n"):
			t.Errorf("the meaning of %q is not one line: %q", a.Name, a.Meaning)
		case n > meaningWidth:
			t.Errorf("the meaning of %q is %d characters, and %d fit its line of the help: say the rest in the comment above its entry", a.Name, n, meaningWidth)
		}
	}
	for value, name := range declared {
		if !listed[value] {
			t.Errorf("%s (%q) is not in Actions: add it there with its one-line meaning, which is what gctk pr reconcile --help says of it", name, value)
		}
	}
}
