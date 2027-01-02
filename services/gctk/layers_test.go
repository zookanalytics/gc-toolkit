package gctk_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The rule a domain move follows, "Dependencies point down"
// (docs/gctk-architecture.md): commands, orders, doctor checks and the board
// depend on domains; domains depend on the ledger, on adapters and on other
// domains' exported questions; the ledger depends on the store adapter; and
// adapters depend on nothing else in gctk. The compiler already refuses an
// import cycle between two packages. This test refuses an import that points
// up the layers, or across from one adapter to another, and a file above the
// ledger that reaches the store around it. Only the store adapter hands out a
// bead's row, so a file that cannot import it reads a bead only as the
// ledger's record, whose keys it reads through their declarations: it can read
// no key by name.

const module = "github.com/zookanalytics/gc-toolkit/services/gctk/"

// A layer, from the bottom up.
const (
	adapter = iota
	theLedger
	domain
	command
	binary
)

var layerName = map[int]string{adapter: "adapter", theLedger: "ledger", domain: "domain", command: "command", binary: "binary"}

// pkgLayer places every gctk package. An adapter names the outside
// system it reaches, and the store adapter is the one the ledger reaches. A
// package added to gctk is placed here, or this test fails.
var pkgLayer = map[string]struct {
	layer   int
	adapter string
}{
	"internal/host":            {adapter, "host"},
	"internal/host/fake":       {adapter, "host"},
	"internal/gcbd":            {adapter, "store"},
	"internal/gcbd/fake":       {adapter, "store"},
	"internal/gcbd/gcbdtest":   {adapter, "store"},
	"internal/gcbd/fakegc":     {layer: binary},
	"internal/daemon":          {adapter, "store"},
	"internal/feedback":        {adapter, "feedback"},
	"internal/git":             {adapter, "git"},
	"internal/gascity":         {adapter, "runtime"},
	"internal/gascity/fake":    {adapter, "runtime"},
	"internal/gh":              {adapter, "github"},
	"internal/gh/fake":         {adapter, "github"},
	"internal/gitleaks":        {adapter, "secrets"},
	"internal/claudecode":      {adapter, "claude"},
	"internal/claudecode/fake": {adapter, "claude"},
	"internal/promptfoo":       {adapter, "promptfoo"},
	"internal/promptfoo/fake":  {adapter, "promptfoo"},
	"internal/tmux":            {adapter, "tmux"},
	"internal/tmux/fake":       {adapter, "tmux"},
	"internal/ledger":          {layer: theLedger},
	"internal/beadlock":        {layer: domain},
	"internal/lifecycle":       {layer: domain},
	"internal/rig":             {layer: domain},
	"actions":                  {layer: domain},
	"arm":                      {layer: domain},
	"arm/record":               {layer: domain},
	"beadread":                 {layer: domain},
	"branch":                   {layer: domain},
	"conversation":             {layer: domain},
	"deployment":               {layer: domain},
	"disposition":              {layer: domain},
	"distiller":                {layer: domain},
	"doctor":                   {layer: domain},
	"epic":                     {layer: domain},
	"failure":                  {layer: domain},
	"gate":                     {layer: domain},
	"handback":                 {layer: domain},
	"hold":                     {layer: domain},
	"listing":                  {layer: domain},
	"mail":                     {layer: domain},
	"memory":                   {layer: domain},
	"note":                     {layer: domain},
	"observation":              {layer: domain},
	"park":                     {layer: domain},
	"place":                    {layer: domain},
	"pr":                       {layer: domain},
	"pr/record":                {layer: domain},
	"pr/prstatus":              {layer: domain},
	"pr/prstatus/fixture":      {layer: binary},
	"queue":                    {layer: domain},
	"reaction":                 {layer: domain},
	"recommendation":           {layer: domain},
	"refinery":                 {layer: domain},
	"review":                   {layer: domain},
	"scenario":                 {layer: domain},
	"send":                     {layer: domain},
	"session":                  {layer: domain},
	"standing":                 {layer: domain},
	"standing/person":          {layer: domain},
	"takeaway":                 {layer: domain},
	"town":                     {layer: domain},
	"wait":                     {layer: domain},
	"waits":                    {layer: domain},
	"internal/cli":             {layer: command},
	"cmd/gctk":                 {layer: binary},
}

// storeFakes are the packages above the ledger that build the fake store for
// tests, a fake gc and the board's fixture stores, which hold a row as the
// store does.
var storeFakes = []string{"internal/gcbd/fakegc", "pr/prstatus/fixture"}

// aroundTheLedger are the files above the ledger that still reach the store
// around it, each named, with the work that moves it behind the ledger, in
// docs/gctk-architecture.md's Debt. No other file above the ledger imports the
// store adapter.
var aroundTheLedger = []string{"internal/cli/epic.go", "internal/cli/lifecycle.go"}

func TestImportsPointDown(t *testing.T) {
	imports := moduleImports(t)
	pkgs := make([]string, 0, len(imports))
	for p := range imports {
		pkgs = append(pkgs, p)
	}
	sort.Strings(pkgs)
	for _, p := range pkgs {
		from, ok := pkgLayer[p]
		if !ok {
			t.Errorf("%s has no layer: place it in pkgLayer", p)
			continue
		}
		for _, imp := range imports[p] {
			q := imp.path
			to, ok := pkgLayer[q]
			if !ok {
				t.Errorf("%s imports %s, which has no layer", p, q)
				continue
			}
			switch {
			case to.layer > from.layer:
				t.Errorf("%s (%s) imports %s (%s): an import points down the layers, never up", p, layerName[from.layer], q, layerName[to.layer])
			case from.layer == adapter && to.adapter != from.adapter:
				t.Errorf("%s (the %s adapter) imports %s: an adapter depends on nothing else in gctk", p, from.adapter, q)
			case from.layer == theLedger && to.layer == theLedger:
			case from.layer == theLedger && to.adapter != "store":
				t.Errorf("%s imports %s: the ledger depends on the store adapter alone", p, q)
			case from.layer > theLedger && to.adapter == "store" &&
				!slices.Contains(storeFakes, p) && !slices.Contains(aroundTheLedger, imp.file):
				t.Errorf("%s (%s) imports %s: only the ledger reaches the store, so read a bead through the ledger's "+
					"record and a key through its declaration", imp.file, layerName[from.layer], q)
			}
		}
	}
}

// The files the layers name as reaching the store around the ledger are each
// still there and still import the store adapter, so an entry goes with the
// change that moves its file behind the ledger.
func TestEachFileAroundTheLedgerStillReachesTheStore(t *testing.T) {
	reaches := map[string]bool{}
	for p, imps := range moduleImports(t) {
		for _, imp := range imps {
			if pkgLayer[p].layer > theLedger && pkgLayer[imp.path].adapter == "store" {
				reaches[imp.file] = true
			}
		}
	}
	for _, f := range aroundTheLedger {
		if !reaches[f] {
			t.Errorf("%s no longer reaches the store: take it out of aroundTheLedger", f)
		}
	}
}

// moduleImports reads, for each gctk package, the gctk packages its non-test
// files import, each with the file that imports it.
func moduleImports(t *testing.T) map[string][]fileImport {
	t.Helper()
	out := map[string][]fileImport{}
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		pkg := filepath.ToSlash(filepath.Dir(path))
		if _, seen := out[pkg]; !seen {
			out[pkg] = nil
		}
		for _, imp := range f.Imports {
			ip, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return err
			}
			if q, ok := strings.CutPrefix(ip, module); ok {
				out[pkg] = append(out[pkg], fileImport{file: filepath.ToSlash(path), path: q})
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// fileImport is one gctk package a file imports.
type fileImport struct{ file, path string }
