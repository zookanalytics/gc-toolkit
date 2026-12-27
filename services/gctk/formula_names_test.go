package gctk_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// A run or an arm says what it is by what it carries, such as the marks its
// formula gives its steps (waits.Marks) or a review run's pr_bead var
// (review.Judges), and never by its formula's name, since a city runs any
// formula it resolves. A formula's name stands in gctk's code as what a pour, a
// sling or an arm takes. This test refuses a compare of a formula's name with
// a value. A formula's name is a string literal that starts with mol-, a
// concatenation that starts with one, or a const whose declaration holds one:
// such a literal, another such const of its package or of a gctk package it
// imports, or the value its const block repeats from a line above. A compare is
// an operand of == or !=, a switch's case, an argument of a strings or slices
// compare, or an argument of the ledger.Matching find, which compares a key
// with it in the store. The scan tells each of those packages by the path the
// file imports it from, whatever name the file gives it. A compare a pour makes
// of its own formula stands only where formulaNameCompares names it with its
// reason.

// formulaNameCompares is each compare the test lets stand, by its file and the
// function it sits in, with why the compare is a pour's own.
var formulaNameCompares = map[string]string{
	"distiller/distiller.go openRuns": "the distiller's start finds the open runs of the formula it slings, so a day " +
		"whose run is still going slings no second. Its sling names no bead, so Gas City's refusal of a second live " +
		"run of a formula on a bead does not hold it.",
}

// compareCalls is the functions of each package that compare their arguments,
// by the package as a namer names an import: a standard package by external:
// and its path, and a gctk package by its dir.
var compareCalls = map[string][]string{
	"external:strings": {"Compare", "Contains", "EqualFold", "HasPrefix", "HasSuffix", "Index"},
	"external:slices":  {"Contains", "Index"},
	"internal/ledger":  {"Matching"},
}

// formulaCompare is a compare the scan found: where it is, the function it sits
// in, and its text.
type formulaCompare struct {
	pos      token.Position
	file, fn string
	expr     string
}

// namer reads a file's expressions with the formula consts of each package by
// its dir, the dir of the file's package, and each package the file imports by
// the name the file gives it: a gctk package by its dir, and any other by
// external: and its path.
type namer struct {
	consts  map[string]map[string]bool
	dir     string
	imports map[string]string
}

// namerOf is the namer of f, a file of the package at dir, with module the
// import path gctk's packages share. It names each import by the name f gives
// it, or by the last element of its path.
func namerOf(f *ast.File, dir, module string, consts map[string]map[string]bool) namer {
	n := namer{consts: consts, dir: dir, imports: map[string]string{}}
	for _, imp := range f.Imports {
		path, _ := strconv.Unquote(imp.Path.Value)
		local := filepath.Base(path)
		if imp.Name != nil {
			local = imp.Name.Name
		}
		if rel, ok := strings.CutPrefix(path, module); ok {
			n.imports[local] = rel
		} else {
			n.imports[local] = "external:" + path
		}
	}
	return n
}

// names reports whether e is a formula's name as the scan reads one: a string
// literal that starts with mol-, a concatenation whose first part is one, or a
// const of the file's package, or of a gctk package it imports, that holds one.
func (n namer) names(e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.ParenExpr:
		return n.names(e.X)
	case *ast.BasicLit:
		v, err := strconv.Unquote(e.Value)
		return e.Kind == token.STRING && err == nil && strings.HasPrefix(v, "mol-")
	case *ast.BinaryExpr:
		return e.Op == token.ADD && n.names(e.X)
	case *ast.Ident:
		return n.consts[n.dir][e.Name]
	case *ast.SelectorExpr:
		if x, ok := e.X.(*ast.Ident); ok {
			if dir, ok := n.imports[x.Name]; ok {
				return n.consts[dir][e.Sel.Name]
			}
		}
	}
	return false
}

// formulaConsts is each const, by package dir, whose declaration holds a
// formula's name as names reads one, with module the import path gctk's
// packages share. A const with no value of its own on its line takes the value
// its const block gives the line above, as Go repeats it. A const that holds
// another such const is one once that one is, so the scan reads the
// declarations again until a pass adds none.
func formulaConsts(files map[string][]*ast.File, module string) map[string]map[string]bool {
	type declared struct {
		n     namer
		name  string
		value ast.Expr
	}
	out := map[string]map[string]bool{}
	var decls []declared
	for dir, fs := range files {
		out[dir] = map[string]bool{}
		for _, f := range fs {
			n := namerOf(f, dir, module, out)
			ast.Inspect(f, func(node ast.Node) bool {
				d, ok := node.(*ast.GenDecl)
				if !ok || d.Tok != token.CONST {
					return true
				}
				var values []ast.Expr
				for _, spec := range d.Specs {
					vs := spec.(*ast.ValueSpec)
					if len(vs.Values) > 0 {
						values = vs.Values
					}
					for i, name := range vs.Names {
						if i < len(values) {
							decls = append(decls, declared{n, name.Name, values[i]})
						}
					}
				}
				return true
			})
		}
	}
	for added := true; added; {
		added = false
		for _, d := range decls {
			if !out[d.n.dir][d.name] && d.n.names(d.value) {
				out[d.n.dir][d.name], added = true, true
			}
		}
	}
	return out
}

// formulaCompares is each compare of a formula's name the files make, which
// files holds by package dir, with module the import path gctk's packages
// share.
func formulaCompares(fset *token.FileSet, files map[string][]*ast.File, module string) []formulaCompare {
	consts := formulaConsts(files, module)
	var out []formulaCompare
	for dir, fs := range files {
		for _, f := range fs {
			n := namerOf(f, dir, module, consts)
			file := fset.Position(f.Pos()).Filename
			for _, decl := range f.Decls {
				fn := ""
				if fd, ok := decl.(*ast.FuncDecl); ok {
					fn = fd.Name.Name
				}
				found := func(e ast.Expr) {
					out = append(out, formulaCompare{pos: fset.Position(e.Pos()), file: file, fn: fn, expr: types.ExprString(e)})
				}
				ast.Inspect(decl, func(node ast.Node) bool {
					switch node := node.(type) {
					case *ast.BinaryExpr:
						if (node.Op == token.EQL || node.Op == token.NEQ) && (n.names(node.X) || n.names(node.Y)) {
							found(node)
						}
					case *ast.SwitchStmt:
						if node.Tag == nil {
							return true
						}
						for _, clause := range node.Body.List {
							for _, e := range clause.(*ast.CaseClause).List {
								if n.names(e) {
									found(e)
								}
							}
						}
					case *ast.CallExpr:
						sel, ok := node.Fun.(*ast.SelectorExpr)
						if !ok {
							return true
						}
						pkg, ok := sel.X.(*ast.Ident)
						if !ok || !slices.Contains(compareCalls[n.imports[pkg.Name]], sel.Sel.Name) {
							return true
						}
						for _, arg := range node.Args {
							if n.names(arg) {
								found(node)
								break
							}
						}
					}
					return true
				})
			}
		}
	}
	slices.SortFunc(out, func(a, b formulaCompare) int {
		if c := strings.Compare(a.pos.Filename, b.pos.Filename); c != 0 {
			return c
		}
		return a.pos.Line - b.pos.Line
	})
	return out
}

// parseTree parses each non-test Go file under root, by its package dir.
func parseTree(t *testing.T, fset *token.FileSet, root string) map[string][]*ast.File {
	t.Helper()
	files := map[string][]*ast.File{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		dir := filepath.ToSlash(filepath.Dir(path))
		files[dir] = append(files[dir], f)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestNoCodeComparesAFormulasName(t *testing.T) {
	fset := token.NewFileSet()
	matched := map[string]bool{}
	for _, c := range formulaCompares(fset, parseTree(t, fset, "."), module) {
		key := filepath.ToSlash(c.file) + " " + c.fn
		if _, ok := formulaNameCompares[key]; ok {
			matched[key] = true
			continue
		}
		t.Errorf("%s: %s compares a formula's name. Read what the run or the arm is from what it carries, as "+
			"waits.WorkOf and waits.ArmChecks read its steps' marks and review.Judges its root's vars; a formula's "+
			"name stands only as what a pour, a sling or an arm takes", c.pos, c.expr)
	}
	for key := range formulaNameCompares {
		if !matched[key] {
			t.Errorf("formulaNameCompares lets %q stand, where the scan finds no compare: remove it", key)
		}
	}
}

// The scan finds each form of compare it refuses, of a literal and of a const
// of the package or of a package it imports, and passes over a formula's name
// given to a pour. It reads a const through its declaration, so it finds a
// const that holds another, one its block repeats, one a concatenation gives,
// and one that holds an imported package's. It tells a compare's package by
// its import path, so it finds one the file imports under another name and
// passes over a package of another path that the file calls strings.
func TestTheFormulaNameScanFindsEachCompare(t *testing.T) {
	const mod = "example.com/m/"
	sources := map[string]string{
		"a/a.go": `package a

import (
	"slices"
	"strings"

	"example.com/m/b"
	"example.com/m/internal/ledger"
)

const own = "mol-own"

func compares(name string, names []string) {
	_ = name == "mol-x"
	_ = own != name
	_ = name == b.Formula
	switch name {
	case "mol-y":
	}
	_ = strings.HasPrefix(name, own)
	_ = slices.Contains(names, b.Formula)
	_ = ledger.Matching(nil, "mol-z")
}

func pours(pour func(string)) {
	pour(own)
	pour(b.Formula)
	_ = "mol-not-compared"
	_ = strings.ToUpper("mol-not-a-compare")
}
`,
		"b/b.go": `package b

const Formula = "mol-b"
`,
		"c/c.go": `package c

import (
	sl "slices"
	str "strings"

	bb "example.com/m/b"
	led "example.com/m/internal/ledger"
	strings "example.com/m/notstrings"
)

const first = "mol-first"

const alias = first

const (
	once = "mol-once"
	again
)

const joined = "mol-" + "joined"

const fromB = bb.Formula

func aliases(name string, names []string) {
	_ = name == alias
	_ = again != name
	_ = name == joined
	_ = name == fromB
	_ = str.EqualFold(name, first)
	_ = sl.Index(names, alias)
	_ = led.Matching(nil, once)
	_ = strings.Contains(name, first)
	_ = str.ToUpper(alias)
}
`,
	}
	fset := token.NewFileSet()
	files := map[string][]*ast.File{}
	for path, src := range sources {
		f, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files[filepath.Dir(path)] = append(files[filepath.Dir(path)], f)
	}
	var got []string
	for _, c := range formulaCompares(fset, files, mod) {
		got = append(got, c.fn+": "+c.expr)
	}
	want := []string{
		`compares: name == "mol-x"`,
		`compares: own != name`,
		`compares: name == b.Formula`,
		`compares: "mol-y"`,
		`compares: strings.HasPrefix(name, own)`,
		`compares: slices.Contains(names, b.Formula)`,
		`compares: ledger.Matching(nil, "mol-z")`,
		`aliases: name == alias`,
		`aliases: again != name`,
		`aliases: name == joined`,
		`aliases: name == fromB`,
		`aliases: str.EqualFold(name, first)`,
		`aliases: sl.Index(names, alias)`,
		`aliases: led.Matching(nil, once)`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("the scan found\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
