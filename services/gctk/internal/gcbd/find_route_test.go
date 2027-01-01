package gcbd

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// listedArgs is the arguments of a listing that reads what the listing shows,
// less the ids.
const listedArgs = " --json --limit 0"

// A client pinned to no store reads several ids from the store gc routes each
// to: the ids of the store gc resolves here through the listing as it is, and
// each other store's pinned by its flag, with gc asked once for each id prefix.
// An id gc routes to no store is read from the store gc resolves here.
func TestFindReadsSeveralIDsFromTheStoreGcRoutesEachTo(t *testing.T) {
	answer, log := gcAnswers(t)
	session(t, "", "", "/city")
	answer("bd where --json", 0, whereReply("/city/.beads", "hq"), "")
	answer("bd where --json hq-1", 0, whereReply("/city/.beads", "hq"), "")
	answer("bd where --json tk-2", 0, whereReply("/city/rigs/gc-toolkit/.beads", "tk"), "")
	answer("bd where --json zz-9", 1, "", refusedID("zz-9"))
	answer("rig list --json", 0, rigListReply, "")
	answer("bd list --id hq-1"+listedArgs, 0, `[{"id":"hq-1","status":"open"}]`, "")
	answer("bd list --id hq-1,zz-9"+listedArgs, 0, `[{"id":"hq-1","status":"open"}]`, "")
	answer("bd --rig=gc-toolkit list --id tk-2,tk-3"+listedArgs, 0, `[{"id":"tk-2","status":"open"},{"id":"tk-3","status":"closed"}]`, "")
	for _, tc := range []struct {
		name  string
		ids   []string
		rows  []string
		calls []string
	}{
		{"two stores", []string{"tk-3", "hq-1", "tk-2"}, []string{"hq-1", "tk-2", "tk-3"}, []string{
			"bd where --json",
			"bd where --json hq-1",
			"bd where --json tk-2",
			"bd list --id hq-1" + listedArgs,
			"rig list --json",
			"bd --rig=gc-toolkit list --id tk-2,tk-3" + listedArgs,
		}},
		{"an id gc routes to no store", []string{"zz-9", "hq-1"}, []string{"hq-1"}, []string{
			"bd where --json",
			"bd where --json hq-1",
			"bd where --json zz-9",
			"bd where --json",
			"bd list --id hq-1,zz-9" + listedArgs,
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(log, nil, 0o644); err != nil {
				t.Fatal(err)
			}
			rows, err := (&Client{bin: "gc", rigs: &rigList{}}).Find(Query{IDs: tc.ids, Listed: true})
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, r := range rows {
				got = append(got, r.ID)
			}
			if !slices.Equal(got, tc.rows) {
				t.Errorf("rows = %q; want %q", got, tc.rows)
			}
			if calls := findCalls(t, log); !slices.Equal(calls, tc.calls) {
				t.Errorf("calls = %q; want %q", calls, tc.calls)
			}
		})
	}
}

// A read of several ids through a client pinned to no store fails when gc
// names no store it resolves here, and lists nothing.
func TestFindOfSeveralIDsFailsWhenGcNamesNoStore(t *testing.T) {
	answer, log := gcAnswers(t)
	session(t, "", "", "")
	answer("bd where --json", 1, "", noCity)
	var re *ReadError
	if _, err := (&Client{bin: "gc"}).Find(Query{IDs: []string{"tk-2", "tk-3"}, Listed: true}); !errors.As(err, &re) {
		t.Fatalf("Find outside a city = %v; want a *ReadError", err)
	}
	if calls := findCalls(t, log); !slices.Equal(calls, []string{"bd where --json"}) {
		t.Errorf("calls = %q; want the store lookup alone", calls)
	}
}

// Run from the city's folder with no rig in the environment, a read of several
// ids, pinned to no store, answers each from the store that holds it: the
// city's beads from the city's store and the rig's from the rig's. gc answers
// an unpinned `gc bd list --id a,b` from the store it resolves here, whatever
// stores hold the ids, and the compiled fake gc answers it the same way.
func TestAnUnpinnedFindOfSeveralIDsAnswersFromTheirStores(t *testing.T) {
	for _, kv := range os.Environ() {
		if name, _, _ := strings.Cut(kv, "="); strings.HasPrefix(name, "GC_") || strings.HasPrefix(name, "BEADS_") || strings.HasPrefix(name, "STUB_") {
			t.Setenv(name, "")
			if err := os.Unsetenv(name); err != nil {
				t.Fatal(err)
			}
		}
	}
	dir := t.TempDir()
	bin, city, rig := filepath.Join(dir, "bin"), filepath.Join(dir, "city"), filepath.Join(dir, "city", "rigs", "gc-toolkit")
	for _, d := range []string{bin, filepath.Join(city, ".beads"), filepath.Join(rig, ".beads")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := exec.Command("go", "build", "-o", filepath.Join(bin, "gc"), "./fakegc").CombinedOutput(); err != nil {
		t.Fatalf("the fake gc did not build: %v\n%s", err, out)
	}
	// Each row is a `gc bd list --json` row cut to the fields a store keeps.
	hold := func(db string, rows ...string) {
		t.Helper()
		for name, body := range map[string]string{"beads.json": "[" + strings.Join(rows, ",") + "]", "deps.txt": "", "kv.txt": "", "comments.json": "[]"} {
			if err := os.WriteFile(filepath.Join(db, name), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	hold(filepath.Join(city, ".beads"),
		`{"id":"hq-1","title":"a bead of the city's","status":"open","priority":2,"issue_type":"task","created_at":"2026-12-31T11:43:49Z"}`)
	hold(filepath.Join(rig, ".beads"),
		`{"id":"tk-2","title":"a bead of the rig's","status":"deferred","priority":2,"issue_type":"task","created_at":"2026-12-31T11:43:49Z"}`,
		`{"id":"tk-3","title":"another bead of the rig's","status":"open","priority":2,"issue_type":"task","created_at":"2026-12-31T11:50:00Z"}`)
	rigs := filepath.Join(dir, "rigs.json")
	list := `{"rigs":[` +
		`{"name":"city","path":"` + city + `","prefix":"hq","hq":true,"suspended":false,"running":true,"beads":"initialized"},` +
		`{"name":"gc-toolkit","path":"` + rig + `","prefix":"tk","hq":false,"suspended":false,"running":true,"beads":"initialized"}]}`
	if err := os.WriteFile(rigs, []byte(list), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GC_CITY_PATH", city)
	t.Setenv("STUB_RIGS", rigs)
	t.Setenv("STUB_STORE", filepath.Join(city, ".beads", "beads.json"))
	t.Setenv("STUB_DEPS", filepath.Join(city, ".beads", "deps.txt"))
	t.Setenv("STUB_KV", filepath.Join(city, ".beads", "kv.txt"))
	t.Setenv("STUB_COMMENTS", filepath.Join(city, ".beads", "comments.json"))
	t.Setenv("STUB_GC_LOG", filepath.Join(dir, "gc.log"))
	t.Chdir(city)

	for _, tc := range []struct {
		name string
		ids  []string
		want []string
	}{
		{"the rig's beads", []string{"tk-3", "tk-2"}, []string{"tk-2", "tk-3"}},
		{"a bead of each store", []string{"tk-2", "hq-1"}, []string{"hq-1", "tk-2"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows, err := New().Find(Query{IDs: tc.ids, Closed: true})
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, r := range rows {
				got = append(got, r.ID)
			}
			slices.Sort(got)
			if !slices.Equal(got, tc.want) {
				t.Errorf("rows = %q; want %q", got, tc.want)
			}
		})
	}
}
