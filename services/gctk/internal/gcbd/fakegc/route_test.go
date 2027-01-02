package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// rigFixture is a fixture whose default store sits beside rig stores of its
// own: alpha (prefix al), beta (bt) and deep (al-x) each keep a store at
// <path>/.beads, and bare (br) is listed with none. Every store holds the
// rows al-1, al-x-1, bt-1, br-1 and x-1, so a write lands wherever it is
// routed and the test reads where it went.
func rigFixture(t *testing.T) *fixture {
	t.Helper()
	rows := `[{"id":"al-1"},{"id":"al-x-1"},{"id":"bt-1"},{"id":"br-1"},{"id":"x-1"}]`
	f := newFixture(t, rows, "")
	for _, r := range []string{"alpha", "beta", "deep"} {
		dir := filepath.Join(f.dir, r, ".beads")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, body := range map[string]string{"beads.json": rows, "deps.txt": "", "kv.txt": "", "comments.json": "[]"} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := os.MkdirAll(filepath.Join(f.dir, "bare"), 0o755); err != nil {
		t.Fatal(err)
	}
	f.write("rigs.json", `{"rigs":[`+
		`{"name":"alpha","prefix":"al","path":"`+filepath.Join(f.dir, "alpha")+`"},`+
		`{"name":"beta","prefix":"bt","path":"`+filepath.Join(f.dir, "beta")+`"},`+
		`{"name":"deep","prefix":"al-x","path":"`+filepath.Join(f.dir, "deep")+`"},`+
		`{"name":"bare","prefix":"br","path":"`+filepath.Join(f.dir, "bare")+`"}]}`)
	f.env = append(f.env, "STUB_RIGS="+filepath.Join(f.dir, "rigs.json"))
	return f
}

// wroteTo names the stores whose row id carries metadata via=<tag>.
func (f *fixture) wroteTo(id, tag string) string {
	f.t.Helper()
	var got []string
	for _, s := range []string{"", "alpha/.beads/", "beta/.beads/", "deep/.beads/"} {
		if strings.Contains(f.file(s+"beads.json"), `{"id":"`+id+`","metadata":{"via":"`+tag+`"}}`) {
			got = append(got, strings.TrimSuffix(strings.TrimSuffix(s, "/.beads/"), "/"))
		}
	}
	return strings.Join(got, ",")
}

func TestACallActsInTheStoreGcPicks(t *testing.T) {
	f := rigFixture(t)
	beads := func(r string) string { return filepath.Join(f.dir, r, ".beads") }
	for _, c := range []struct {
		name     string
		settings []string
		args     []string
		id, want string
	}{
		{"an explicit --rig after the verb over the id's prefix", nil, []string{"--rig=alpha"}, "bt-1", "alpha"},
		{"an explicit --rig over the id's prefix", nil, []string{"--rig", "beta"}, "al-1", "beta"},
		{"an explicit --city over the id's prefix, the city keeping no store of its own", nil, []string{"--city", f.dir}, "al-1", ""},
		{"an explicit --city whose folder keeps a store", nil, []string{"--city=" + filepath.Join(f.dir, "deep")}, "al-1", "deep"},
		{"a --rig whose rig has no store is passed over", []string{"GC_RIG=beta"}, []string{"--rig", "bare"}, "x-1", "beta"},
		{"the id's prefix", nil, nil, "al-1", "alpha"},
		{"the longest prefix the id carries", nil, nil, "al-x-1", "deep"},
		{"a prefix whose rig has no store falls to GC_RIG", []string{"GC_RIG=beta"}, nil, "br-1", "beta"},
		{"an id no rig claims goes to GC_RIG's store", []string{"GC_RIG=beta"}, nil, "x-1", "beta"},
		{"GC_RIG naming a rig with no store", []string{"GC_RIG=bare"}, nil, "x-1", ""},
		{"no rig at all", nil, nil, "x-1", ""},
	} {
		tag := strings.ReplaceAll(c.name, " ", "_")
		args := []string{"bd"}
		pin := c.args
		if len(pin) > 0 && strings.Contains(pin[0], "=") {
			args = append(args, "update", c.id, "--set-metadata", "via="+tag, pin[0])
		} else {
			args = append(append(args, pin...), "update", c.id, "--set-metadata", "via="+tag)
		}
		if r := f.run(c.settings, args...); r.status != 0 {
			t.Errorf("%s: %+v", c.name, r)
			continue
		}
		if got := f.wroteTo(c.id, tag); got != c.want {
			t.Errorf("%s: the write landed in %q, want %q (the default store is \"\")", c.name, got, c.want)
		}
	}
	if r := f.run([]string{"GC_RIG=alpha"}, "bd", "create", "a-new-bead", "--json"); r.out != `{"id":"new-6"}`+"\n" || !strings.Contains(f.file("alpha/.beads/beads.json"), `"title":"a-new-bead"`) {
		t.Errorf("a create goes to GC_RIG's store and mints for its rows: %+v", r)
	}
	if r := f.gc("bd", "where", "--city", f.dir, "--json"); r.out != `{"path":"`+filepath.Join(f.dir, ".beads")+`","prefix":""}`+"\n" {
		t.Errorf("where names the city's store under --city: %+v", r)
	}
	if r := f.gc("bd", "--rig", "beta", "kv", "set", "k", "v"); r.status != 0 || f.file("beta/.beads/kv.txt") != "k=v\n" || f.file("kv.txt") != "" {
		t.Errorf("a kv write goes to the store's own kv rows: %+v", r)
	}
	if got := f.file("gc.log"); !strings.HasPrefix(got, "bd update bt-1 --set-metadata via=an_explicit_--rig_after_the_verb_over_the_id's_prefix --rig=alpha\n") {
		t.Errorf("a call is logged as it was made: %q", got)
	}
	if r := f.runAs("bd", nil, "--db", beads("beta"), "update", "al-1", "--set-metadata", "via=raw-bd"); r.status != 0 || f.wroteTo("al-1", "raw-bd") != "beta" {
		t.Errorf("a raw bd call's --db pin, which bd reads, picks the store: %+v", r)
	}
}

// An update of several ids writes each id in the one store the call acts in,
// here alpha's, which --rig names, though bt-1's own prefix names beta's.
func TestAnUpdateOfSeveralIdsWritesEachInTheStoreTheCallActsIn(t *testing.T) {
	f := rigFixture(t)
	if r := f.gc("bd", "--rig=alpha", "update", "al-1", "bt-1", "--set-metadata", "via=batch"); r.status != 0 || r.out != "updated al-1\nupdated bt-1\n" {
		t.Errorf("an update of two ids: %+v", r)
	}
	if r := f.gc("bd", "--rig=alpha", "update", "al-x-1", "al-gone", "br-1", "--set-metadata", "via=gap"); r.status != 1 || !strings.Contains(r.err, "al-gone") {
		t.Errorf("an update naming an id the store does not hold: %+v", r)
	}
	for id, tag := range map[string]string{"al-1": "batch", "bt-1": "batch", "al-x-1": "gap", "br-1": "gap"} {
		if got := f.wroteTo(id, tag); got != "alpha" {
			t.Errorf("%s's write of via=%s landed in %q, want alpha", id, tag, got)
		}
	}
}

// gc bd refuses each store flag before --, in every spelling, before or after
// the verb, with gc's own words on stderr at exit 1, and writes nothing. A
// command that declares a flag of that name keeps it, a value that opens with
// one dash and holds a C or an R is refused as gc's scan refuses it, and the
// --flag=value form and anything after -- pass. A raw bd call is bd's, which
// takes them.
func TestGcBdRefusesAStoreFlag(t *testing.T) {
	f := rigFixture(t)
	dbMsg := "gc bd: refused: --db selects another bd store or workspace; gc bd always works on the city's own store (use `gc bd --rig <rig>` to pick a scope). Nothing was written.\n"
	dirMsg := "gc bd: refused: -C/--directory selects another bd store or workspace; gc bd always works on the city's own store (use `gc bd --rig <rig>` to pick a scope). Nothing was written.\n"
	remoteMsg := "gc bd: refused: -R/--remote names another bd service, outside this city's store. Nothing was written.\n"
	other := func(label string) string {
		return "gc bd: refused: " + label + " selects another bd store or workspace; gc bd always works on the city's own store (use `gc bd --rig <rig>` to pick a scope). Nothing was written.\n"
	}
	before := f.file("beads.json")
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"bd", "--db", "/x/.beads", "update", "al-1", "--status=closed"}, dbMsg},
		{[]string{"bd", "update", "al-1", "--db", "/x/.beads", "--status=closed"}, dbMsg},
		{[]string{"bd", "update", "al-1", "--db=/x/.beads", "--status=closed"}, dbMsg},
		{[]string{"bd", "-C", "/x", "update", "al-1", "--status=closed"}, dirMsg},
		{[]string{"bd", "-C/x", "update", "al-1", "--status=closed"}, dirMsg},
		{[]string{"bd", "-qC", "/x", "update", "al-1", "--status=closed"}, dirMsg},
		{[]string{"bd", "--directory", "/x", "update", "al-1", "--status=closed"}, dirMsg},
		{[]string{"bd", "--database", "x", "update", "al-1", "--status=closed"}, other("--database")},
		{[]string{"bd", "--global", "update", "al-1", "--status=closed"}, other("--global")},
		{[]string{"bd", "--scope", "x", "update", "al-1", "--status=closed"}, other("--scope")},
		{[]string{"bd", "-R", "x", "update", "al-1", "--status=closed"}, remoteMsg},
		{[]string{"bd", "--remote=x", "update", "al-1", "--status=closed"}, remoteMsg},
		{[]string{"bd", "update", "al-1", "--append-notes", "- Rework the test"}, remoteMsg},
		{[]string{"bd", "close", "al-1", "--reason", "- Check the cases"}, dirMsg},
	} {
		r := f.gc(c.args...)
		if r.status != 1 || r.out != "" || r.err != c.want {
			t.Errorf("%q: %+v; want gc's refusal %q at exit 1 and nothing on stdout", c.args, r, c.want)
		}
	}
	if f.file("beads.json") != before {
		t.Errorf("a refused call wrote the store: %s", f.file("beads.json"))
	}
	for _, args := range [][]string{
		{"bd", "update", "al-1", "--append-notes=- Rework the test, one token"},
		{"bd", "update", "al-1", "--append-notes", "- lowercase only"},
		{"bd", "list", "--json", "--", "--db", "/x/.beads"},
		{"bd", "dolt", "push", "--remote", "origin"},
		{"bd", "setup", "--global"},
	} {
		if r := f.gc(args...); strings.Contains(r.err, "refused") {
			t.Errorf("%q: %+v; want it passed on", args, r)
		}
	}
	if r := f.runAs("bd", nil, "--db", filepath.Join(f.dir, "beta", ".beads"), "show", "bt-1", "--json"); r.status != 0 || strings.Contains(r.err, "refused") {
		t.Errorf("a raw bd call's --db: %+v; want bd to take it", r)
	}
}

// where names the store gc routes the call to: the store of the rig whose
// prefix the id carries, the longest such prefix, the city's own row among them,
// whether or not the fake keeps a store there; the store of the rig an explicit
// --rig names, which the city's own row is not; and the store the call acts in
// when it names neither, which for the default store, the city's own, is the
// city GC_CITY_PATH names when that is set, as gc names it. It fails at exit 1
// with nothing on stdout where gc does, and with no rig list every id is the
// default store's.
func TestWhereNamesTheStoreGcRoutesTheCallTo(t *testing.T) {
	f := rigFixture(t)
	path := func(r string) string { return filepath.Join(f.dir, r) }
	f.write("rigs.json", `{"rigs":[`+
		`{"name":"city","prefix":"hq","path":"`+f.dir+`","hq":true},`+
		`{"name":"alpha","prefix":"al","path":"`+path("alpha")+`","hq":false},`+
		`{"name":"beta","prefix":"bt","path":"`+path("beta")+`","hq":false},`+
		`{"name":"deep","prefix":"al-x","path":"`+path("deep")+`","hq":false},`+
		`{"name":"bare","prefix":"br","path":"`+path("bare")+`","hq":false},`+
		`{"name":"loose","prefix":"lo","path":"","hq":false}]}`)
	at := func(dir, prefix string) string {
		return `{"path":"` + filepath.Join(dir, ".beads") + `","prefix":"` + prefix + `"}` + "\n"
	}
	for _, c := range []struct {
		name     string
		settings []string
		args     []string
		want     string
	}{
		{"an id names its rig's store", nil, []string{"bd", "where", "--json", "al-1"}, at(path("alpha"), "al")},
		{"by the longest prefix it carries", nil, []string{"bd", "where", "--json", "al-x-1"}, at(path("deep"), "al-x")},
		{"whether or not the fake keeps a store there", nil, []string{"bd", "where", "--json", "br-1"}, at(path("bare"), "br")},
		{"the city's own row among the rigs", nil, []string{"bd", "where", "--json", "hq-1"}, at(f.dir, "hq")},
		{"over GC_RIG", []string{"GC_RIG=beta"}, []string{"bd", "where", "--json", "al-1"}, at(path("alpha"), "al")},
		{"an explicit --rig names its rig's store", nil, []string{"bd", "--rig=beta", "where", "--json"}, at(path("beta"), "bt")},
		{"in its spaced form too", nil, []string{"bd", "--rig", "bare", "where", "--json"}, at(path("bare"), "br")},
		{"no id and no --rig names GC_RIG's store", []string{"GC_RIG=beta"}, []string{"bd", "where", "--json"}, at(path("beta"), "bt")},
		{"and otherwise the default store", nil, []string{"bd", "where", "--json"}, `{"path":"` + filepath.Join(f.dir, ".beads") + `","prefix":""}` + "\n"},
		{"at the city GC_CITY_PATH names", []string{"GC_CITY_PATH=" + path("town")}, []string{"bd", "where", "--json"}, at(path("town"), "hq")},
	} {
		if r := f.run(c.settings, c.args...); r.status != 0 || r.out != c.want {
			t.Errorf("%s: %+v, want %q", c.name, r, c.want)
		}
	}
	for _, c := range []struct {
		name string
		args []string
		says string
	}{
		{"an id whose prefix no rig's begins", []string{"bd", "where", "--json", "zz-1"}, "no single bound store"},
		{"an id whose rig has no path", []string{"bd", "where", "--json", "lo-1"}, "no single bound store"},
		{"a --rig that names no rig", []string{"bd", "--rig=nowhere", "where", "--json"}, `rig "nowhere" not found`},
		{"a --rig that names the city's own row", []string{"bd", "--rig=city", "where", "--json"}, `rig "city" not found`},
		{"a --rig whose rig has no path", []string{"bd", "--rig=loose", "where", "--json"}, "no path binding"},
	} {
		if r := f.gc(c.args...); r.status != 1 || r.out != "" || !strings.Contains(r.err, c.says) {
			t.Errorf("%s: %+v, want exit 1, nothing on stdout and %q", c.name, r, c.says)
		}
	}
	lone := newFixture(t, `[]`, "")
	if r := lone.gc("bd", "where", "--json", "zz-1"); r.status != 0 || r.out != `{"path":"`+filepath.Join(lone.dir, ".beads")+`","prefix":""}`+"\n" {
		t.Errorf("with no rig list an id names the default store: %+v", r)
	}
	town := []string{"GC_CITY_PATH=" + path("town")}
	if r := lone.run(town, "bd", "where", "--json"); r.status != 0 || r.out != at(path("town"), "") {
		t.Errorf("with no rig list the default store is the city GC_CITY_PATH names: %+v", r)
	}
	if r := f.run(town, "bd", "--city="+path("town"), "show", "x-1", "--json"); r.status != 0 || !strings.Contains(r.out, `"x-1"`) {
		t.Errorf("a call pinned by --city to that city, which keeps no store of its own here, acts in the default store: %+v", r)
	}
}

func TestChildrenReadsTheStoreOfTheBeadItNames(t *testing.T) {
	f := rigFixture(t)
	if r := f.gc(writeFlag, "row", "al-c", "parent=al-1"); r.status != 0 {
		t.Fatalf("a fixture write of alpha's child: %+v", r)
	}
	if got := ids(t, f.gc("bd", "children", "al-1", "--json")); got != "al-c" {
		t.Errorf("children al-1 = %q, want the child alpha's store holds", got)
	}
}

func TestSlingAndWorkflowActInTheBeadsStore(t *testing.T) {
	f := rigFixture(t)
	if r := f.gc("sling", "--rig", "beta", "beta/pool", "x-1", "--on", "mol-x"); r.status != 0 || !strings.Contains(f.file("beta/.beads/beads.json"), `{"id":"x-1","metadata":{"gc.execution_routed_to":"beta/pool"}`) {
		t.Errorf("a sling's --rig picks the store it stamps: %+v %s", r, f.file("beta/.beads/beads.json"))
	}
	if r := f.gc("sling", "alpha/pool", "al-1", "--on", "mol-x"); r.status != 0 || !strings.Contains(f.file("alpha/.beads/beads.json"), `{"id":"al-1","metadata":{"gc.execution_routed_to":"alpha/pool"}`) {
		t.Errorf("a sling with no --rig stamps the bead's own store: %+v", r)
	}
	if r := f.gc("workflow", "reopen-source", "bt-1"); r.status != 0 || !strings.Contains(f.file("beta/.beads/beads.json"), `{"id":"bt-1","metadata":null,"status":"open","assignee":""}`) {
		t.Errorf("a workflow reopen acts in the bead's store: %+v", r)
	}
	if strings.Contains(f.file("beads.json"), "metadata") || strings.Contains(f.file("beads.json"), "status") {
		t.Errorf("the default store was written: %s", f.file("beads.json"))
	}
}

func TestHarnessReadsAndWritesFollowTheRoute(t *testing.T) {
	f := rigFixture(t)
	if r := f.gc(writeFlag, "row", "al-9", "status=blocked"); r.status != 0 || !strings.Contains(f.file("alpha/.beads/beads.json"), `{"id":"al-9","status":"blocked"}`) {
		t.Fatalf("a fixture write goes to the id's store: %+v", r)
	}
	if r := f.gc(readFlag, "status", "al-9"); r.out != "blocked\n" {
		t.Errorf("a read of the id's store: %+v", r)
	}
	if r := f.gc(readFlag, "status", "x-9"); r.out != "<absent>\n" {
		t.Errorf("an id no rig claims reads the default store: %+v", r)
	}
	f.run([]string{"GC_RIG=beta"}, writeFlag, "row", "x-9", "status=open")
	if r := f.run([]string{"GC_RIG=beta"}, readFlag, "status", "x-9"); r.out != "open\n" || strings.Contains(f.file("beads.json"), "x-9") {
		t.Errorf("GC_RIG picks the store an unclaimed id is read and written in: %+v", r)
	}
	if r := f.run([]string{"GC_RIG=alpha"}, readFlag, "ids", "status=blocked"); r.out != "al-9\n" {
		t.Errorf("ids reads GC_RIG's store: %+v", r)
	}
	if got := f.file("gc.log"); got != "" {
		t.Errorf("the harness's calls logged %q", got)
	}
}

func TestEdgeAndRecordReaders(t *testing.T) {
	f := newFixture(t, `[{"id":"a","status":"open","parent":"p"},{"id":"b"},{"id":"c"}]`, "a|supersedes|b\nb|blocks|a\nc|tracks|b\n")
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"edge", "a", "b"}, "blocks supersedes\n"},
		{[]string{"edge", "a", "p"}, "parent-child\n"},
		{[]string{"edge", "b", "a"}, "\n"},
		{[]string{"edge", "c", "b"}, "tracks\n"},
		{[]string{"record", "a"}, `{"id":"a","status":"open","parent":"p"}` + "\na|supersedes|b\nb|blocks|a\n"},
		{[]string{"record", "z"}, ""},
	} {
		if r := f.gc(append([]string{readFlag}, c.args...)...); r.out != c.want {
			t.Errorf("%v = %q, want %q", c.args, r.out, c.want)
		}
	}
}

func TestAfterWriteStartsWithTheSettingsTheCallFound(t *testing.T) {
	f := rigFixture(t)
	fired := filepath.Join(f.dir, "fired")
	prog := filepath.Join(f.dir, "after.sh")
	f.write("after.sh", "#!/bin/sh\nprintf '%s|%s\\n' \"$STUB_STORE\" \"$STUB_DEPS\" >> \""+fired+"\"\n")
	if err := os.Chmod(prog, 0o755); err != nil {
		t.Fatal(err)
	}
	if r := f.run([]string{"STUB_AFTER_WRITE=" + prog}, "bd", "update", "al-1", "--set-metadata", "via=after"); r.status != 0 {
		t.Fatalf("an update routed to alpha: %+v", r)
	}
	if got := f.wroteTo("al-1", "after"); got != "alpha" {
		t.Fatalf("the update landed in %q, want alpha", got)
	}
	want := filepath.Join(f.dir, "beads.json") + "|" + filepath.Join(f.dir, "deps.txt") + "\n"
	if got := f.file("fired"); got != want {
		t.Errorf("the program started with the settings %q, want the ones the call found, %q", got, want)
	}
}

func TestADryRunCreatePreviewsTheRowAndWritesNothing(t *testing.T) {
	f := newFixture(t, `[]`, "")
	bin := filepath.Join(f.dir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	f.write("bin/git", "#!/bin/sh\n[ \"$*\" = 'config user.name' ] && echo 'Git Name'\n")
	if err := os.Chmod(filepath.Join(bin, "git"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		settings []string
		args     []string
		actor    string
	}{
		{nil, nil, "unknown"},
		{[]string{"USER=u"}, nil, "u"},
		{[]string{"USER=u", "PATH=" + bin}, nil, "Git Name"},
		{[]string{"USER=u", "PATH=" + bin, "BD_ACTOR=bd-actor"}, nil, "bd-actor"},
		{[]string{"BD_ACTOR=bd-actor", "BEADS_ACTOR=beads-actor"}, nil, "beads-actor"},
		{[]string{"BEADS_ACTOR=beads-actor"}, []string{"--actor", "Named Actor"}, "Named Actor"},
	} {
		r := f.run(c.settings, append(append([]string{"bd"}, c.args...), "create", "a preview", "--dry-run", "--json", "-p", "1")...)
		want := `{"created_by":"` + c.actor + `","id":"","issue_type":"task","priority":1,"status":"open","title":"a preview"}` + "\n"
		if r.status != 0 || r.out != want {
			t.Errorf("%v %v: %+v, want %s", c.settings, c.args, r, want)
		}
	}
	if got := f.file("beads.json"); got != "[]" {
		t.Errorf("a dry run wrote the store: %s", got)
	}
	if r := f.run([]string{"STUB_CREATE_FAIL=1"}, "bd", "create", "a preview", "--dry-run", "--json"); r.status != 1 || r.out != "" {
		t.Errorf("a create that is refused previews nothing: %+v", r)
	}
}

func TestStatusesNameEachStatusAndItsCategory(t *testing.T) {
	f := newFixture(t, `[]`, "")
	r := f.gc("bd", "statuses", "--json")
	v, err := Decode([]byte(r.out))
	if r.status != 0 || err != nil {
		t.Fatalf("statuses: %+v %v", r, err)
	}
	var live []string
	for _, s := range iterate(get(v.(*Object), "built_in_statuses")) {
		o := s.(*Object)
		if ToString(get(o, "category")) != "done" {
			live = append(live, ToString(get(o, "name")))
		}
	}
	if got := strings.Join(live, ","); got != "open,in_progress,blocked,deferred,pinned,hooked" {
		t.Errorf("the statuses outside the done category are %s", got)
	}
}

func TestACreateKeepsADependencyOntoAnotherStoresBead(t *testing.T) {
	f := rigFixture(t)
	if r := f.run([]string{"GC_RIG=alpha"}, "bd", "create", "c", "--deps", "related:bt-9", "--json"); r.status != 0 || !strings.Contains(f.file("alpha/.beads/deps.txt"), "new-6|related|bt-9\n") {
		t.Errorf("a rig's store keeps a dependency onto another prefix's bead: %+v", r)
	}
	if r := f.run([]string{"GC_RIG=alpha"}, "bd", "create", "c2", "--deps", "related:al-9", "--json"); r.status != 1 || strings.Contains(f.file("alpha/.beads/beads.json"), `"c2"`) {
		t.Errorf("a missing bead of the store's own prefix refuses the create: %+v", r)
	}
	if r := f.gc("bd", "create", "c3", "--deps", "related:bt-9", "--json"); r.status != 1 {
		t.Errorf("a store that is no rig's knows no prefix of its own, so it refuses every missing target: %+v", r)
	}
}

func TestTheCheckedCloseKeepsBdsRules(t *testing.T) {
	enforce := []string{"STUB_ENFORCE_BLOCKS=1"}
	for _, c := range []struct {
		name, store, deps string
		args              []string
		status            int
		says              string
	}{
		{"a pinned blocker holds nothing", `[{"id":"a"},{"id":"b","status":"pinned"}]`, "b|blocks|a\n",
			[]string{"update", "a", "--status=closed"}, 0, ""},
		{"an open blocker holds the close", `[{"id":"a"},{"id":"b","status":"open"},{"id":"c","status":"closed"}]`, "b|blocks|a\nc|blocks|a\n",
			[]string{"update", "a", "--status=closed"}, 1, "a is blocked by [b]"},
		{"a blocker a row stores holds it too", `[{"id":"a","dependencies":[{"id":"b","dependency_type":"blocks"}]},{"id":"b"}]`, "",
			[]string{"close", "a"}, 1, "a is blocked by [b]"},
		{"a pinned child holds its parent", `[{"id":"a"},{"id":"k","status":"pinned"}]`, "k|parent-child|a\n",
			[]string{"update", "a", "--status=closed"}, 1, "1 open child issue(s)"},
		{"a deferred child named by its parent field", `[{"id":"a"},{"id":"k","status":"deferred","parent":"a"}]`, "",
			[]string{"close", "a"}, 1, "1 open child issue(s)"},
		{"a closed child holds nothing", `[{"id":"a"},{"id":"k","status":"closed"}]`, "k|parent-child|a\n",
			[]string{"update", "a", "--status=closed"}, 0, ""},
		{"a stale guard refuses ahead of the blockers", `[{"id":"a","status":"open"},{"id":"b"}]`, "b|blocks|a\n",
			[]string{"update", "a", "--if-status=in_progress", "--status=closed"}, 13, "status mismatch"},
		{"an update that does not close is not checked", `[{"id":"a"},{"id":"b"}]`, "b|blocks|a\n",
			[]string{"update", "a", "--status=in_progress"}, 0, ""},
	} {
		f := newFixture(t, c.store, c.deps)
		r := f.run(enforce, append([]string{"bd"}, c.args...)...)
		if r.status != c.status || !strings.Contains(r.err, c.says) {
			t.Errorf("%s: %+v, want exit %d saying %q", c.name, r, c.status, c.says)
		}
	}
	f := newFixture(t, `[{"id":"a","assignee":"someone"},{"id":"p","status":"pinned"}]`, "")
	for _, id := range []string{"a", "p"} {
		if r := f.run(append(enforce, "BEADS_ACTOR=other"), "bd", "update", id, "--status=closed"); r.status != 0 {
			t.Errorf("an update closes %s whoever holds it and whatever its status, as bd's update keeps no such guard: %+v", id, r)
		}
	}
}

func TestADepAddThatIsNeverKeptReportsSuccess(t *testing.T) {
	f := newFixture(t, `[{"id":"a"},{"id":"b"}]`, "")
	if r := f.run([]string{"STUB_DEP_ADD_NOOP=a"}, "bd", "dep", "add", "a", "b", "--type", "supersedes"); r.status != 0 || f.file("deps.txt") != "" {
		t.Errorf("a dep add from a bead the setting names: %+v, deps %q", r, f.file("deps.txt"))
	}
	if r := f.run([]string{"STUB_DEP_ADD_NOOP=a"}, "bd", "dep", "add", "b", "a", "--type", "supersedes"); r.status != 0 || f.file("deps.txt") != "b|supersedes|a\n" {
		t.Errorf("one from any other bead lands: %+v, deps %q", r, f.file("deps.txt"))
	}
}
