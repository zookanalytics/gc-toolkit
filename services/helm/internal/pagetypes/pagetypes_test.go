package pagetypes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gzuidhof/tygo/tygo"
)

// generated writes decls as a Go file and returns its path, with the
// TypeScript tygo writes for them in the union style the board's page-type
// tests use.
func generated(t *testing.T, decls string) (string, []byte) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "kinds.go")
	if err := os.WriteFile(path, []byte("package kinds\n\n"+decls), 0o644); err != nil {
		t.Fatal(err)
	}
	ts, err := tygo.ConvertGoToTypescript(decls, tygo.PackageConfig{EnumStyle: "union"})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	return path, []byte(ts)
}

func TestMissingFromUnions(t *testing.T) {
	cases := []struct {
		name  string
		decls string
		want  []string
	}{
		{
			name: "every const named for its type",
			decls: `type NeedKind string
const (
	NeedKindQuestion NeedKind = "Question"
	NeedKindRuling   NeedKind = "Ruling"
)
`,
		},
		{
			name: "a first const misnamed gives a plain alias",
			decls: `type NeedKind string
const (
	NeedQuestion NeedKind = "Question"
	NeedRuling   NeedKind = "Ruling"
)
`,
			want: []string{"NeedQuestion", "NeedRuling"},
		},
		{
			name: "a later const misnamed is left out of the union",
			decls: `type NeedKind string
const (
	NeedKindQuestion NeedKind = "Question"
	NeedKindRuling   NeedKind = "Ruling"
	NeedHumanNeeded  NeedKind = "Human-needed"
)
`,
			want: []string{"NeedHumanNeeded"},
		},
		{
			name: "a const that takes its type from the one before",
			decls: `type Level int
const (
	LevelLow Level = iota
	LevelHigh
	Urgent
)
`,
			want: []string{"Urgent"},
		},
		{
			name: "a type with no consts, and consts of no declared type",
			decls: `type Label string
const (
	MaxRows   = 10
	unexportedName Label = "x"
	Title     string = "Board"
)
`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path, ts := generated(t, tc.decls)
			got, err := MissingFromUnions([]string{path}, ts)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %d reports, want %d for %v:\n%s\nfrom:\n%s", len(got), len(tc.want), tc.want, strings.Join(got, "\n"), ts)
			}
			for i, c := range tc.want {
				if !strings.HasPrefix(got[i], c+" is missing from ") {
					t.Errorf("report %d = %q, want one for %s", i, got[i], c)
				}
			}
		})
	}
}
