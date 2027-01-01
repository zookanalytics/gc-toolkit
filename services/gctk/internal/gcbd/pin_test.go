package gcbd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// pinStub puts a `gc` on PATH that logs each call's argv and answers every read
// with an empty array.
func pinStub(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "calls")
	stub := `#!/bin/sh
printf '%s\n' "$*" >> "$STUB_LOG"
echo '[]'
`
	if err := os.WriteFile(filepath.Join(dir, "gc"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("STUB_LOG", log)
	return log
}

// session sets the stores the session's environment names, its rig's as GC_RIG
// and GC_RIG_ROOT and the city's as GC_CITY_PATH, an empty value naming none,
// so a test does not read the environment it runs in.
func session(t *testing.T, rig, root, city string) {
	t.Helper()
	t.Setenv("GC_RIG", rig)
	t.Setenv("GC_RIG_ROOT", root)
	t.Setenv("GC_CITY_PATH", city)
}

// A pinned client names its store ahead of the verb on every call, the
// listing, the rows, the blocked set and its marks alike, and reads none of
// them from the supervisor.
func TestInNamesTheStoreOnEveryCall(t *testing.T) {
	log := pinStub(t)
	session(t, "gc-toolkit", "/rig", "")
	c := (&Client{bin: "gc", baseURL: "http://supervisor", city: knownCity("city")}).In("/rig/.beads")
	if c.daemonConfigured() {
		t.Error("a pinned client still reads the supervisor's bead route, which answers from another store")
	}
	if _, err := c.Find(Query{IDs: []string{"b-1"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Rows([]string{"b-1"}); err == nil {
		t.Fatal("rows: want the error for a bead the reply carries no row for")
	}
	if _, err := c.Blocked(); err != nil {
		t.Fatal(err)
	}
	calls := findCalls(t, log)
	if len(calls) != 4 {
		t.Fatalf("calls = %q, want the listing, the rows, the blocked set and its marks", calls)
	}
	for _, call := range calls {
		if !strings.HasPrefix(call, "bd --rig=gc-toolkit ") {
			t.Errorf("call %q does not name the store ahead of its verb", call)
		}
	}
}

// A call that names its own store, by --rig or by --city in either spelling,
// keeps it, a selector after -- is no selector, and an empty pin is no pin.
func TestInKeepsAStoreTheCallNames(t *testing.T) {
	log := pinStub(t)
	session(t, "gc-toolkit", "/rig", "")
	c := (&Client{bin: "gc"}).In("/rig/.beads")
	for _, args := range [][]string{
		{"bd", "show", "b-1", "--rig", "other", "--json"},
		{"bd", "show", "b-1", "--rig=other", "--json"},
		{"bd", "--city", "/city", "show", "b-1", "--json"},
		{"bd", "show", "b-1", "--city=/city", "--json"},
	} {
		if err := os.WriteFile(log, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		c.array(false, args...)
		if got := findCalls(t, log); !slices.Equal(got, []string{strings.Join(args, " ")}) {
			t.Errorf("calls = %q, want the store the call names and no other", got)
		}
	}
	if err := os.WriteFile(log, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	c.array(false, "bd", "list", "--json", "--", "--rig=other")
	if got := findCalls(t, log); !slices.Equal(got, []string{"bd --rig=gc-toolkit list --json -- --rig=other"}) {
		t.Errorf("calls = %q, want the pin named ahead of a --rig gc does not read", got)
	}
	plain := &Client{bin: "gc"}
	if plain.In("") != plain {
		t.Error("In(\"\") returned a new client; want the same one, pinned to nothing")
	}
}

// A rig's store is named by the rig's name, and the city's own row's, whose
// name gc bd's --rig does not take, by the city's folder.
func TestRigScopeNamesTheCitysRowByItsFolder(t *testing.T) {
	for _, tc := range []struct {
		name, path string
		hq         bool
		want       string
	}{
		{"city", "/city", true, "--city=/city"},
		{"gc-toolkit", "/city/rigs/gc-toolkit", false, "--rig=gc-toolkit"},
	} {
		if got := RigScope(tc.name, tc.path, tc.hq); got != tc.want {
			t.Errorf("RigScope(%q, %q, %v) = %q; want %q", tc.name, tc.path, tc.hq, got, tc.want)
		}
	}
}

// rigListReply is `gc rig list --json` for the city at /city with two rigs, cut to
// the keys a lookup reads and a few beside them, as gc 1.4.3 (built from the
// fork's main at b144e85f40) prints it, with the city's folders replaced.
const rigListReply = `{"_cache_age_s":0,"city_name":"city","city_path":"/city","ok":true,"rigs":[` +
	`{"name":"city","path":"/city","prefix":"hq","hq":true,"suspended":false,"running":true,"beads":"initialized"},` +
	`{"name":"gc-toolkit","path":"/city/rigs/gc-toolkit","prefix":"tk","hq":false,"suspended":false,"running":true,` +
	`"default_sling_target":"gc-toolkit/gc-toolkit.polecat","beads":"initialized"},` +
	`{"name":"other","path":"/city/rigs/other","prefix":"ot","hq":false,"suspended":false,"running":false,"beads":"initialized"}]}`

// Each store gc bd takes is named by the flag gc reads for it: the session's
// own rig's and the city's from the environment with no read, any other rig's
// by its name and the city's by its folder from the rig list, which a client
// and its copies read once. A pin no flag names fails each call before it
// runs, with a *ReadError that names the store, and prints no flag.
func TestScopeFlagNamesEachStoreGcBdTakes(t *testing.T) {
	answer, log := gcAnswers(t)
	answer("rig list --json", 0, rigListReply, "")
	answer("bd --rig=gc-toolkit list --json", 0, "[]", "")
	answer("bd --city=/city list --json", 0, "[]", "")
	answer("bd --rig=other list --json", 0, "[]", "")
	session(t, "gc-toolkit", "/city/rigs/gc-toolkit", "/city")
	base := &Client{bin: "gc", rigs: &rigList{}}
	for _, tc := range []struct {
		db, flag string
		calls    []string
	}{
		{"/city/rigs/gc-toolkit/.beads", "--rig=gc-toolkit", []string{"bd --rig=gc-toolkit list --json"}},
		{"/city/rigs/gc-toolkit/.beads/", "--rig=gc-toolkit", []string{"bd --rig=gc-toolkit list --json"}},
		{"/city/.beads", "--city=/city", []string{"bd --city=/city list --json"}},
		{"/city/rigs/other/.beads", "--rig=other", []string{"rig list --json", "bd --rig=other list --json"}},
	} {
		if err := os.WriteFile(log, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		c := base.In(tc.db)
		if _, ok := c.List("--json"); !ok {
			t.Errorf("list pinned to %s failed", tc.db)
		}
		if got := c.ScopeFlag(); got != tc.flag {
			t.Errorf("ScopeFlag() pinned to %s = %q; want %q", tc.db, got, tc.flag)
		}
		if got := findCalls(t, log); !slices.Equal(got, tc.calls) {
			t.Errorf("calls pinned to %s = %q; want %q", tc.db, got, tc.calls)
		}
	}

	session(t, "", "", "")
	if err := os.WriteFile(log, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, db := range []string{"/city/.beads", "/city/rigs/gc-toolkit/.beads"} {
		if _, ok := base.In(db).List("--json"); !ok {
			t.Errorf("list pinned to %s with no session's stores failed", db)
		}
	}
	if got := findCalls(t, log); !slices.Equal(got, []string{"bd --city=/city list --json", "bd --rig=gc-toolkit list --json"}) {
		t.Errorf("calls with the rig list read once already = %q; want the city's store by its folder and the rig's by its name", got)
	}

	if err := os.WriteFile(log, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	lost := base.In("/scratch/.beads")
	if _, ok := lost.List("--json"); ok {
		t.Error("a list pinned to a store gc bd cannot reach answered")
	}
	_, err := lost.Update("b-1", "--status=closed")
	var re *ReadError
	if !errors.As(err, &re) || !strings.Contains(re.Error(), "/scratch/.beads") {
		t.Errorf("an update pinned to a store gc bd cannot reach = %v; want a *ReadError that names the store", err)
	}
	if lost.ScopeFlag() != "" {
		t.Errorf("ScopeFlag() of a store gc bd cannot reach = %q; want none", lost.ScopeFlag())
	}
	if raw, err := os.ReadFile(log); err != nil || len(raw) != 0 {
		t.Errorf("calls pinned to a store gc bd cannot reach = %q, %v; want none run", raw, err)
	}
}

// A pin relative to the working directory names the store its absolute path
// names: the session's own rig's and the city's from the environment, and any
// other rig's from the rig list.
func TestScopeFlagNamesARelativePinAsItsAbsolutePath(t *testing.T) {
	answer, _ := gcAnswers(t)
	city := t.TempDir()
	rig := filepath.Join(city, "rigs", "gc-toolkit")
	if err := os.MkdirAll(rig, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(rig)
	session(t, "gc-toolkit", rig, city)
	answer("rig list --json", 0, strings.ReplaceAll(rigListReply, "/city", city), "")
	base := &Client{bin: "gc", rigs: &rigList{}}
	for _, tc := range []struct{ rel, abs, flag string }{
		{".beads", filepath.Join(rig, ".beads"), "--rig=gc-toolkit"},
		{"../../.beads", filepath.Join(city, ".beads"), "--city=" + city},
		{"../other/.beads", filepath.Join(city, "rigs", "other", ".beads"), "--rig=other"},
	} {
		for _, db := range []string{tc.rel, tc.abs} {
			if got := base.In(db).ScopeFlag(); got != tc.flag {
				t.Errorf("ScopeFlag() pinned to %s from %s = %q; want %q", db, rig, got, tc.flag)
			}
		}
	}
}

// A rig list that does not answer fails the lookup, and is not kept, so the
// next lookup reads the list again.
func TestScopeFlagReadsAFailedRigListAgain(t *testing.T) {
	answer, log := gcAnswers(t)
	session(t, "", "", "")
	answer("rig list --json", 1, "", "gc rig list: not in a city directory (no city.toml or .gc/ found)\n")
	c := (&Client{bin: "gc", rigs: &rigList{}}).In("/city/rigs/other/.beads")
	var re *ReadError
	if _, err := c.Update("ot-1", "--status=closed"); !errors.As(err, &re) || !strings.Contains(re.Error(), "not in a city directory") {
		t.Errorf("an update while the rig list fails = %v; want a *ReadError with gc's reason", err)
	}
	answer("rig list --json", 0, rigListReply, "")
	answer("bd --rig=other update ot-1 --status=closed", 0, "", "")
	if _, err := c.Update("ot-1", "--status=closed"); err != nil {
		t.Errorf("an update once the rig list answers = %v", err)
	}
	if got := findCalls(t, log); !slices.Equal(got, []string{"rig list --json", "rig list --json", "bd --rig=other update ot-1 --status=closed"}) {
		t.Errorf("calls = %q; want the failed read, the read again and the update", got)
	}
}

// A client that holds its store's flag names the store by it on every gc bd
// call and asks gc nothing to find it, whatever rig the session is in.
func TestInScopeNamesTheStoreByTheFlagItHolds(t *testing.T) {
	answer, log := gcAnswers(t)
	session(t, "gc-toolkit", "/city/rigs/gc-toolkit", "/city")
	answer("bd --rig=other update ot-1 --status=closed", 0, "", "")
	c := (&Client{bin: "gc", rigs: &rigList{}}).InScope("/city/rigs/other/.beads", "--rig=other")
	if got := c.ScopeFlag(); got != "--rig=other" {
		t.Errorf("ScopeFlag = %q, want the flag the client holds", got)
	}
	if _, err := c.Update("ot-1", "--status=closed"); err != nil {
		t.Errorf("an update = %v", err)
	}
	if got := findCalls(t, log); !slices.Equal(got, []string{"bd --rig=other update ot-1 --status=closed"}) {
		t.Errorf("calls = %q; want the update alone", got)
	}
}

// A rig list that never answers ends with the client's context, and the call
// that needed the list runs nothing.
func TestScopeFlagEndsARigListWithTheClientsContext(t *testing.T) {
	bin := t.TempDir()
	log := filepath.Join(bin, "calls")
	stub := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$STUB_LOG\"\n[ \"$1 $2\" = \"rig list\" ] && exec sleep 30\nexit 2\n"
	if err := os.WriteFile(filepath.Join(bin, "gc"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("STUB_LOG", log)
	session(t, "", "", "")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	c := (&Client{bin: "gc", rigs: &rigList{}}).WithContext(ctx).In("/city/rigs/other/.beads")
	start := time.Now()
	_, err := c.Update("ot-1", "--status=closed")
	var re *ReadError
	if !errors.As(err, &re) || !strings.Contains(re.Error(), "gc rig list did not name the rig") || !strings.Contains(re.Error(), "was stopped") {
		t.Errorf("the update = %v; want a *ReadError saying the rig list was stopped", err)
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("the update ended %s after it started", took)
	}
	raw, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "update") {
		t.Errorf("the update ran: %q", raw)
	}
}

// gcAnswers puts a `gc` on PATH that logs each call's argv and answers a call
// with the answer the test gave for exactly that argv: what it prints on stdout
// and on stderr, and its exit. A call the test gave no answer fails at exit 2,
// so a read that makes a call the test does not expect fails. A second answer
// for the same argv replaces the first.
func gcAnswers(t *testing.T) (answer func(argv string, code int, stdout, stderr string), log string) {
	t.Helper()
	dir := t.TempDir()
	log = filepath.Join(dir, "calls")
	answers := filepath.Join(dir, "answers")
	stub := `#!/bin/sh
printf '%s\n' "$*" >> "$STUB_LOG"
for a in "$STUB_ANSWERS"/*; do
  [ -f "$a/argv" ] && [ "$(cat "$a/argv")" = "$*" ] || continue
  cat "$a/stdout"
  cat "$a/stderr" >&2
  exit "$(cat "$a/code")"
done
echo "stub gc: no answer for $*" >&2
exit 2
`
	if err := os.WriteFile(filepath.Join(dir, "gc"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("STUB_LOG", log)
	t.Setenv("STUB_ANSWERS", answers)
	given := map[string]string{}
	answer = func(argv string, code int, stdout, stderr string) {
		t.Helper()
		d, ok := given[argv]
		if !ok {
			d = filepath.Join(answers, strconv.Itoa(len(given)))
			given[argv] = d
		}
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, text := range map[string]string{"argv": argv, "code": strconv.Itoa(code), "stdout": stdout, "stderr": stderr} {
			if err := os.WriteFile(filepath.Join(d, name), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	return answer, log
}

// The answers below are the ones the gc the city runs gives (gc 1.4.3, built
// from the fork's main at 2924477bc1), with the city's folders replaced.

// whereReply is `gc bd where --json` naming the store at path, as bd prints it.
func whereReply(path, prefix string) string {
	return fmt.Sprintf("{\n  \"database_path\": %q,\n  \"path\": %q,\n  \"prefix\": %q,\n  \"schema_version\": 1\n}\n", path+"/dolt", path, prefix)
}

// refusedID is gc's refusal of `gc bd where --json <id>` for an id whose
// prefix no one store owns, on stderr at exit 1 with nothing on stdout.
func refusedID(id string) string {
	return "gc bd: where " + id + ": no single bound store in this city owns that id's prefix, so gc routes the id to no store. `gc rig list` shows the prefix of the city and of each rig\n"
}

// noRig is gc's refusal of a --rig that names no rig, at exit 1.
func noRig(name string) string { return "gc bd: rig \"" + name + "\" not found\n" }

// unboundRig is gc's refusal of a --rig that names a rig the config binds to
// no folder, at exit 1 (resolveBdScopeTarget in cmd/gc/cmd_bd.go).
func unboundRig(name string) string {
	return "gc bd: rig \"" + name + "\" is declared but has no path binding — run `gc rig add <dir> --name " + name + "` to bind it before scoping bd commands\n"
}

// noCity is gc bd's refusal of every call made outside a city, at exit 1.
const noCity = "gc bd: not in a city directory (no city.toml or .gc/ found)\n"

// cityConfig is `gc config show --json` for the city at /city, cut to one rig.
const cityConfig = `{"schema_version":"1","city_path":"/city","config":{"Workspace":{"Name":"city","Prefix":"hq"},` +
	`"Rigs":[{"Name":"gc-toolkit","Path":"/city/rigs/gc-toolkit","Prefix":"tk","Suspended":false}]},` +
	`"warnings":[],"validation":{"ok":true,"warnings":[],"errors":[]}}`

// noCityConfig is `gc config show --json` outside a city, with its line on
// stderr, at exit 1.
const noCityConfig = `{"schema_version":"1","ok":false,"error":{"code":"command_failed","message":"command failed; see stderr for diagnostics","exit_code":1}}`

// asksWhereOnly fails t unless every call in log asked gc bd where, so no read
// listed the rigs or read the city's config.
func asksWhereOnly(t *testing.T, log string) {
	t.Helper()
	for _, call := range findCalls(t, log) {
		if !strings.HasPrefix(call, "bd where --json") && !strings.HasPrefix(call, "bd --rig=") {
			t.Errorf("call %q; want only gc bd where", call)
		}
	}
}

// Where names the store gc resolves, and a reply that names no store fails
// the read.
func TestWhereNamesTheResolvedStore(t *testing.T) {
	answer, _ := gcAnswers(t)
	c := &Client{bin: "gc"}
	answer("bd where --json", 0, whereReply("/rig/.beads", "tk"), "")
	if path, err := c.Where(); err != nil || path != "/rig/.beads" {
		t.Errorf("Where() = %q, %v; want /rig/.beads", path, err)
	}
	for _, tc := range []struct {
		code           int
		stdout, stderr string
	}{
		{0, `{"prefix":"tk","schema_version":1}`, ""},
		{1, "", noCity},
	} {
		answer("bd where --json", tc.code, tc.stdout, tc.stderr)
		var re *ReadError
		if _, err := c.Where(); !errors.As(err, &re) {
			t.Errorf("Where() on %q%q = %v; want a *ReadError", tc.stdout, tc.stderr, err)
		}
	}
}

// Prefix is the store's issue_prefix setting, read pinned to the store the
// client reads, and not the prefix bd where names from config.yaml. It drops
// the trailing dash bd's create drops, and a read that fails or names no
// prefix fails.
func TestPrefixReadsTheStoresIssuePrefix(t *testing.T) {
	answer, log := gcAnswers(t)
	session(t, "gc-toolkit", "/rig", "")
	c := (&Client{bin: "gc"}).In("/rig/.beads")
	const get = "bd --rig=gc-toolkit config get issue_prefix --json"
	answer(get, 0, `{"key":"issue_prefix","schema_version":1,"value":"tk"}`, "")
	if p, err := c.Prefix(); err != nil || p != "tk" {
		t.Errorf("Prefix() = %q, %v; want tk, the store's setting", p, err)
	}
	if got := findCalls(t, log); !slices.Equal(got, []string{get}) {
		t.Errorf("calls = %q, want one read of the setting pinned to the store", got)
	}
	answer(get, 0, `{"key":"issue_prefix","schema_version":1,"value":"tk-"}`, "")
	if p, err := c.Prefix(); err != nil || p != "tk" {
		t.Errorf("Prefix() on the setting tk- = %q, %v; want tk", p, err)
	}
	for _, tc := range []struct {
		code   int
		stdout string
	}{
		{0, `{"key":"issue_prefix","schema_version":1,"value":""}`},
		{1, `{"error":"no beads database found","schema_version":1}`},
	} {
		answer(get, tc.code, tc.stdout, "")
		var re *ReadError
		if _, err := c.Prefix(); !errors.As(err, &re) {
			t.Errorf("Prefix() on %s = %v; want a *ReadError", tc.stdout, err)
		}
	}
}

// StoreOf names the store gc routes the id to, as gc bd where names it for the
// id, and none when gc routes the id to no store while it still names the store
// it resolves here. A gc that names no store at all fails the read for the id.
// No read lists the rigs or reads the city's config.
func TestStoreOfNamesTheStoreGcRoutesTheIdTo(t *testing.T) {
	answer, log := gcAnswers(t)
	answer("bd where --json", 0, whereReply("/city/rigs/gc-toolkit/.beads", "tk"), "")
	answer("bd where --json tk-ssm8qns.12", 0, whereReply("/city/rigs/gc-toolkit/.beads", "tk"), "")
	answer("bd where --json hq-wisp-1a2b3", 0, whereReply("/city/.beads", "hq"), "")
	answer("bd where --json zz-1", 1, "", refusedID("zz-1"))
	c := &Client{bin: "gc"}
	for _, tc := range []struct {
		id, want string
		ok       bool
	}{
		{"tk-ssm8qns.12", "/city/rigs/gc-toolkit/.beads", true},
		{"hq-wisp-1a2b3", "/city/.beads", true},
		{"zz-1", "", false},
	} {
		got, ok, err := c.StoreOf(tc.id)
		if err != nil || got != tc.want || ok != tc.ok {
			t.Errorf("StoreOf(%q) = %q, %v, %v; want %q, %v", tc.id, got, ok, err, tc.want, tc.ok)
		}
	}
	asksWhereOnly(t, log)
	answer("bd where --json", 1, "", noCity)
	answer("bd where --json zz-1", 1, "", noCity)
	var re *ReadError
	if _, _, err := c.StoreOf("zz-1"); !errors.As(err, &re) || re.ID != "zz-1" {
		t.Errorf("StoreOf outside a city = %v; want a *ReadError for zz-1", err)
	}
}

// InRig tells a bead in a rig's store from one in the city's own, the store gc
// names under --city for the city gc config show prints, and names none where
// StoreOf names none. A city that does not read fails the read for the id.
func TestInRigTellsARigsStoreFromTheCitys(t *testing.T) {
	answer, _ := gcAnswers(t)
	answer("bd where --json", 0, whereReply("/city/rigs/gc-toolkit/.beads", "tk"), "")
	answer("bd where --json tk-1", 0, whereReply("/city/rigs/gc-toolkit/.beads", "tk"), "")
	answer("bd where --json hq-1", 0, whereReply("/city/.beads", "hq"), "")
	answer("bd where --json zz-1", 1, "", refusedID("zz-1"))
	answer("config show --json", 0, cityConfig, "")
	answer("--city=/city bd where --json", 0, whereReply("/city/.beads", "hq"), "")
	c := &Client{bin: "gc"}
	for _, tc := range []struct {
		id      string
		rig, ok bool
	}{
		{"tk-1", true, true},
		{"hq-1", false, true},
		{"zz-1", false, false},
	} {
		rig, ok, err := c.InRig(tc.id)
		if err != nil || rig != tc.rig || ok != tc.ok {
			t.Errorf("InRig(%q) = %v, %v, %v; want %v, %v", tc.id, rig, ok, err, tc.rig, tc.ok)
		}
	}
	for _, tc := range []struct {
		code           int
		stdout, stderr string
	}{
		{1, noCityConfig, "gc config show: not in a city directory (no city.toml or .gc/ found)\n"},
		{0, `{"schema_version":"1","config":{}}`, ""},
	} {
		answer("config show --json", tc.code, tc.stdout, tc.stderr)
		var re *ReadError
		if _, _, err := c.InRig("tk-1"); !errors.As(err, &re) || re.ID != "tk-1" {
			t.Errorf("InRig over a config show of %q = %v; want a *ReadError for tk-1", tc.stdout, err)
		}
	}
}

// RigStore names the store gc names under --rig for the name, and none for a
// name gc names no store for: the city's own name, a prefix, a rig the config
// binds to no folder, and an empty name, which it asks gc nothing about. A gc
// that names no store at all fails the read. No read lists the rigs or reads
// the city's config.
func TestRigStoreNamesTheStoreGcNamesForTheRig(t *testing.T) {
	answer, log := gcAnswers(t)
	answer("bd where --json", 0, whereReply("/city/.beads", "hq"), "")
	answer("bd --rig=gc-toolkit where --json", 0, whereReply("/city/rigs/gc-toolkit/.beads", "tk"), "")
	for _, name := range []string{"city", "tk", "nowhere"} {
		answer("bd --rig="+name+" where --json", 1, "", noRig(name))
	}
	answer("bd --rig=unbound where --json", 1, "", unboundRig("unbound"))
	c := &Client{bin: "gc"}
	for _, tc := range []struct {
		name, want string
		ok         bool
	}{
		{"gc-toolkit", "/city/rigs/gc-toolkit/.beads", true},
		{"city", "", false},
		{"tk", "", false},
		{"unbound", "", false},
		{"nowhere", "", false},
		{"", "", false},
	} {
		got, ok, err := c.RigStore(tc.name)
		if err != nil || got != tc.want || ok != tc.ok {
			t.Errorf("RigStore(%q) = %q, %v, %v; want %q, %v", tc.name, got, ok, err, tc.want, tc.ok)
		}
	}
	asksWhereOnly(t, log)
	if slices.Contains(findCalls(t, log), "bd --rig= where --json") {
		t.Error("RigStore(\"\") asked gc under an empty --rig, which gc reads as none")
	}
	answer("bd where --json", 1, "", noCity)
	answer("bd --rig=gc-toolkit where --json", 1, "", noCity)
	var re *ReadError
	if _, _, err := c.RigStore("gc-toolkit"); !errors.As(err, &re) {
		t.Errorf("RigStore outside a city = %v; want a *ReadError", err)
	}
}

// Route pins to the store gc names for the first id, and to the store gc
// resolves here when no id is named or gc routes the first to no store. A gc
// that names no store at all fails the read.
func TestRouteFollowsTheStoreGcRoutesTheFirstBeadTo(t *testing.T) {
	answer, log := gcAnswers(t)
	answer("bd where --json", 0, whereReply("/city/.beads", "hq"), "")
	answer("bd where --json hq-10", 0, whereReply("/city/.beads", "hq"), "")
	answer("bd where --json tk-2", 0, whereReply("/city/rigs/gc-toolkit/.beads", "tk"), "")
	answer("bd where --json zz-9", 1, "", refusedID("zz-9"))
	c := &Client{bin: "gc"}
	for _, tc := range []struct {
		ids   []string
		want  string
		calls []string
	}{
		{nil, "/city/.beads", []string{"bd where --json"}},
		{[]string{"hq-10", "tk-2"}, "/city/.beads", []string{"bd where --json hq-10"}},
		{[]string{"tk-2", "hq-10"}, "/city/rigs/gc-toolkit/.beads", []string{"bd where --json tk-2"}},
		{[]string{"zz-9"}, "/city/.beads", []string{"bd where --json zz-9", "bd where --json"}},
	} {
		if err := os.WriteFile(log, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := c.Route(tc.ids...)
		if err != nil || got != tc.want {
			t.Errorf("Route(%q) = %q, %v; want %q", tc.ids, got, err, tc.want)
		}
		if calls := findCalls(t, log); !slices.Equal(calls, tc.calls) {
			t.Errorf("Route(%q) made the calls %q; want %q", tc.ids, calls, tc.calls)
		}
	}
	answer("bd where --json", 1, "", noCity)
	answer("bd where --json tk-2", 1, "", noCity)
	var re *ReadError
	if _, err := c.Route("tk-2"); !errors.As(err, &re) {
		t.Errorf("Route outside a city = %v; want a *ReadError", err)
	}
}

// DB names the store a client is pinned to, as the caller named it or as gc
// routes a bead when the caller named none, the store the ledger's Open pins,
// and none for a client pinned to no store.
func TestDBNamesTheStoreTheClientIsPinnedTo(t *testing.T) {
	answer, _ := gcAnswers(t)
	answer("bd where --json tk-1", 0, whereReply("/city/rigs/gc-toolkit/.beads", "tk"), "")
	c := &Client{bin: "gc"}
	if got := c.DB(); got != "" {
		t.Errorf("DB of a client pinned to no store = %q, want none", got)
	}
	routed, err := c.Route("tk-1")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.In(routed).DB(); got != "/city/rigs/gc-toolkit/.beads" {
		t.Errorf("DB of a client pinned where gc routes tk-1 = %q, want that store", got)
	}
	if got := c.In("rig/.beads").DB(); got != "rig/.beads" {
		t.Errorf("DB of a client pinned to a store named relative = %q, want it as named", got)
	}
}
