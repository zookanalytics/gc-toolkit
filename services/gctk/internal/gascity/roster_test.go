package gascity

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// rosterCity is a city whose gc logs each call's arguments as one line, prints
// STUB_WARN on standard error when it is set, answers with the file the call's
// first two words name under replies (agent-list, config-show, rig-list), and
// exits STUB_EXIT.
func rosterCity(t *testing.T, replies map[string]string) (*City, string) {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	for name, body := range replies {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	stub := "#!/bin/sh\necho \"$*\" >> '" + log + "'\n[ -n \"$STUB_WARN\" ] && echo \"$STUB_WARN\" >&2\nf='" + dir + "'/\"$1-$2\"\n[ -f \"$f\" ] && cat \"$f\"\nexit \"${STUB_EXIT:-0}\"\n"
	if err := os.WriteFile(filepath.Join(dir, "gc"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("STUB_EXIT", "0")
	t.Setenv("STUB_WARN", "")
	return &City{bin: filepath.Join(dir, "gc")}, log
}

func rosterCalls(t *testing.T, log string) []string {
	t.Helper()
	raw, _ := os.ReadFile(log)
	return strings.Split(strings.TrimSpace(string(raw)), "\n")
}

// The roster reads every agent with the fields a named agent's answer reads,
// and a roster that does not answer, or answers with no list, is an error
// rather than an empty city.
func TestTheRosterReadsEveryAgent(t *testing.T) {
	c, _ := rosterCity(t, map[string]string{"agent-list": `{"agents":[
		{"qualified_name":"rig/gc-toolkit.polecat","name":"polecat","dir":"rig","scope":"rig","suspended":false,"pool":{"min":0,"max":2}},
		{"qualified_name":"gc-toolkit.mechanik","name":"mechanik","dir":null,"scope":"city","suspended":true}]}`})
	agents, err := c.Agents()
	if err != nil || len(agents) != 2 {
		t.Fatalf("Agents = %+v, %v", agents, err)
	}
	if a := agents[0]; a.QualifiedName != "rig/gc-toolkit.polecat" || a.Name != "polecat" || a.Dir != "rig" || a.Scope != "rig" || a.Suspended {
		t.Errorf("the pool read as %+v", a)
	}
	if a := agents[1]; a.Name != "mechanik" || a.Scope != "city" || !a.Suspended || a.Dir != "" {
		t.Errorf("the named agent read as %+v", a)
	}
	for _, reply := range []string{`{"ok":true}`, `not json`} {
		c, _ := rosterCity(t, map[string]string{"agent-list": reply})
		if a, err := c.Agents(); err == nil {
			t.Errorf("the roster %q read as %+v", reply, a)
		}
	}
	c, _ = rosterCity(t, map[string]string{"agent-list": `{"agents":[]}`})
	t.Setenv("STUB_EXIT", "1")
	if a, err := c.Agents(); err == nil {
		t.Errorf("a roster read that exited 1 read as %+v", a)
	}
}

// An agent's hook reads the store that holds a bead by Gas City's rule: a city
// agent reads every store, an agent that serves no rig the city's own, and a
// rig's agent that rig's store alone, the city's own excluded. The bead's
// prefix names its store, the longest prefix when two begin its id, and a bead
// no rig's prefix begins is read by city agents alone. Reaching names the agents
// of one name that read the store, once each. The rows are gc agent list's and
// gc rig list's as the city printed them, keys left out as gc leaves them out,
// with the names changed.
func TestAnAgentReadsTheStoresGasCityGivesIt(t *testing.T) {
	c, _ := rosterCity(t, map[string]string{
		"agent-list": `{"agents":[
			{"qualified_name":"kit.mechanik","name":"mechanik","scope":"city","suspended":false},
			{"qualified_name":"core.control-dispatcher","name":"control-dispatcher","suspended":false},
			{"qualified_name":"tool/core.control-dispatcher","name":"control-dispatcher","dir":"tool","suspended":false},
			{"qualified_name":"tool/kit.refinery","name":"refinery","dir":"tool","scope":"rig","suspended":false},
			{"qualified_name":"tool/kit.refinery","name":"refinery","dir":"tool","scope":"rig","suspended":false},
			{"qualified_name":"tool-x/kit.refinery","name":"refinery","dir":"tool-x","scope":"rig","suspended":false},
			{"qualified_name":"other/kit.refinery","name":"refinery","dir":"other","scope":"rig","suspended":false}]}`,
		"rig-list": `{"rigs":[
			{"name":"town","path":"/city","prefix":"hq","hq":true,"suspended":false,"running":true,"beads":"initialized"},
			{"name":"tool","path":"/city/rigs/tool","prefix":"tk","hq":false,"suspended":false,"running":true,"default_sling_target":"tool/kit.polecat","beads":"initialized"},
			{"name":"tool-x","path":"/city/rigs/tool-x","prefix":"tk-x","hq":false,"suspended":false,"running":true,"beads":"initialized"},
			{"name":"other","path":"/city/rigs/other","prefix":"ot","hq":false,"suspended":false,"running":true,"beads":"initialized"}]}`,
	})
	roster, err := c.Agents()
	if err != nil {
		t.Fatal(err)
	}
	rigs, err := c.Rigs()
	if err != nil {
		t.Fatal(err)
	}
	if rig, ok := StoreRig(rigs, "tk-x-abc"); !ok || rig.Name != "tool-x" {
		t.Errorf("StoreRig(tk-x-abc) = %+v, %v; want tool-x, the longer prefix", rig, ok)
	}
	if rig, ok := StoreRig(rigs, "zz-abc"); ok {
		t.Errorf("StoreRig(zz-abc) = %+v; want no rig", rig)
	}
	agent := func(name string) Agent {
		for _, a := range roster {
			if a.QualifiedName == name {
				return a
			}
		}
		t.Fatalf("the roster names no %s", name)
		return Agent{}
	}
	for _, tc := range []struct {
		agent, bead string
		reads       bool
	}{
		{"kit.mechanik", "tk-abc", true},
		{"kit.mechanik", "hq-abc", true},
		{"kit.mechanik", "zz-abc", true},
		{"core.control-dispatcher", "hq-abc", true},
		{"core.control-dispatcher", "tk-abc", false},
		{"tool/core.control-dispatcher", "tk-abc", true},
		{"tool/core.control-dispatcher", "hq-abc", false},
		{"tool/kit.refinery", "tk-abc", true},
		{"tool/kit.refinery", "hq-abc", false},
		{"tool/kit.refinery", "ot-abc", false},
		{"tool/kit.refinery", "tk-x-abc", false},
		{"tool-x/kit.refinery", "tk-x-abc", true},
		{"tool/kit.refinery", "zz-abc", false},
	} {
		if got := agent(tc.agent).Reads(rigs, tc.bead); got != tc.reads {
			t.Errorf("%s reads %s: %v, want %v", tc.agent, tc.bead, got, tc.reads)
		}
	}
	for name, want := range map[string]string{"kit.mechanik": "every store", "core.control-dispatcher": "the city's own store", "tool/kit.refinery": "rig tool's store"} {
		if got := agent(name).ReadsWhere(); got != want {
			t.Errorf("%s reads %q, want %q", name, got, want)
		}
	}
	var names []string
	for _, a := range Reaching(roster, rigs, "refinery", "tk-abc") {
		names = append(names, a.QualifiedName)
	}
	if strings.Join(names, " ") != "tool/kit.refinery" {
		t.Errorf("the refineries reaching tk-abc are %v, want tool's alone and once", names)
	}
	if got := Reaching(roster, rigs, "refinery", "hq-abc"); len(got) != 0 {
		t.Errorf("the refineries reaching hq-abc are %+v, want none", got)
	}
}

// A bounded read that runs out of time ends with its whole process group and
// says it did not answer in time.
func TestABoundedReadEndsAtItsLimit(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "gc")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nsleep 30 &\nwait\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	out, err := (&City{dir: dir}).readBounded(200*time.Millisecond, bin, "agent", "list")
	if err == nil || !strings.Contains(err.Error(), "did not answer within") {
		t.Fatalf("a read past its limit answered %q, %v", out, err)
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Fatalf("the read ended %s after it started", took)
	}
}

// gc prints a config warning on standard error and still exits 0 with its whole
// answer, so each read decodes standard output alone, and a read that exits
// non-zero says why from the last line gc printed on standard error.
func TestAReadDecodesItsAnswerPastAWarning(t *testing.T) {
	c, _ := rosterCity(t, map[string]string{
		"agent-list":  `{"agents":[{"qualified_name":"rig/gc-toolkit.proactive","suspended":true}]}`,
		"config-show": `{"config":{"NamedSessions":[{"Template":"refinery","Dir":"rig"}]}}`,
		"rig-list":    `{"rigs":[{"name":"rig","path":"/town/rigs/rig","prefix":"tk"}]}`,
	})
	t.Setenv("STUB_WARN", "city.toml: [agents] is a deprecated compatibility alias for [agent_defaults]; rewrite the table name to [agent_defaults]")
	if agents, err := c.Agents(); err != nil || len(agents) != 1 || !agents[0].Suspended {
		t.Errorf("a roster gc warned beside read as %+v, %v", agents, err)
	}
	if named, err := c.NamedSessions(); err != nil || len(named) != 1 || named[0].Template != "refinery" {
		t.Errorf("the named sessions gc warned beside read as %+v, %v", named, err)
	}
	if rigs, err := c.Rigs(); err != nil || len(rigs) != 1 || rigs[0].Prefix != "tk" {
		t.Errorf("a rig list gc warned beside read as %+v, %v", rigs, err)
	}
	c, _ = rosterCity(t, map[string]string{"agent-list": `{"agents":[]}`})
	t.Setenv("STUB_EXIT", "1")
	t.Setenv("STUB_WARN", "gc agent list: loading suspension state: permission denied")
	if a, err := c.Agents(); err == nil || !strings.HasSuffix(err.Error(), "exit 1: gc agent list: loading suspension state: permission denied") {
		t.Errorf("a roster read that exited 1 read as %+v, %v", a, err)
	}
}

// A city As an actor makes its bounded reads, as it runs every other command,
// with BEADS_ACTOR naming that actor and in the directory its commands start in.
func TestABoundedReadActsAsItsActorInItsDirectory(t *testing.T) {
	base := t.TempDir()
	log := filepath.Join(base, "who")
	stub := "#!/bin/sh\nprintf '%s %s\\n' \"${BEADS_ACTOR:-none}\" \"$(pwd -P)\" >> '" + log + "'\necho '{\"agents\":[]}'\n"
	if err := os.WriteFile(filepath.Join(base, "gc"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BEADS_ACTOR", "")
	there := t.TempDir()
	from := (&City{bin: filepath.Join(base, "gc")}).In(there)
	for _, c := range []*City{from.As("rig/gc-toolkit.refinery"), from} {
		if _, err := c.Agents(); err != nil {
			t.Fatal(err)
		}
	}
	resolved, err := filepath.EvalSymlinks(there)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(log)
	if want := "rig/gc-toolkit.refinery " + resolved + "\nnone " + resolved + "\n"; string(raw) != want {
		t.Fatalf("the reads ran as %q, want %q", raw, want)
	}
}

// The named sessions and the rigs are each read once per process, whatever
// asks, and a list the answer does not carry is an error.
func TestTheNamedSessionsAndTheRigsAreReadOnce(t *testing.T) {
	c, log := rosterCity(t, map[string]string{
		"config-show": `{"config":{"NamedSessions":[{"Name":"","Template":"mechanik","Scope":"city","Dir":""},{"Name":"night","Template":"refinery","Dir":"rig"}]}}`,
		"rig-list":    `{"rigs":[{"name":"town","path":"/town","prefix":"hq","hq":true},{"name":"rig","path":"/town/rigs/rig","prefix":"tk"}]}`,
	})
	for range 3 {
		named, err := c.NamedSessions()
		if err != nil || len(named) != 2 || named[0].Name != "" || named[1].Name != "night" || named[1].Template != "refinery" || named[1].Dir != "rig" {
			t.Fatalf("NamedSessions = %+v, %v", named, err)
		}
		rigs, err := c.Rigs()
		if err != nil || len(rigs) != 2 || !rigs[0].HQ || rigs[1].Prefix != "tk" || rigs[1].Path != "/town/rigs/rig" {
			t.Fatalf("Rigs = %+v, %v", rigs, err)
		}
	}
	if got := rosterCalls(t, log); len(got) != 2 {
		t.Fatalf("three asks of each made the calls %q, want one of each", got)
	}
	c, _ = rosterCity(t, map[string]string{"config-show": `{"config":{}}`, "rig-list": `{"ok":true}`})
	if _, err := c.NamedSessions(); err == nil {
		t.Error("a config with no named sessions listed read as an answer")
	}
	if _, err := c.Rigs(); err == nil {
		t.Error("a rig list with no rigs listed read as an answer")
	}
}

// A rig list that never answers ends at the bound GC_RIG_LIST_TIMEOUT sets and
// reads as a list that did not answer. Unset or empty, the bound is RigListWait,
// and a value that is not a whole number of seconds above 0 is refused before gc
// is asked.
func TestARigListThatNeverAnswersEndsAtItsBound(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "gc")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nsleep 60 &\nwait\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GC_RIG_LIST_TIMEOUT", "1")
	start := time.Now()
	if rigs, err := (&City{bin: bin}).Rigs(); err == nil || !strings.Contains(err.Error(), "did not answer within 1s") {
		t.Fatalf("a rig list that never answers read as %+v, %v", rigs, err)
	}
	if took := time.Since(start); took > 20*time.Second {
		t.Fatalf("the read ended %s after it started", took)
	}

	for v, want := range map[string]time.Duration{"": RigListWait, "45": 45 * time.Second, "007": 7 * time.Second} {
		t.Setenv("GC_RIG_LIST_TIMEOUT", v)
		if got, err := rigListWait(); err != nil || got != want {
			t.Errorf("GC_RIG_LIST_TIMEOUT=%q bounds the read by %s, %v, want %s", v, got, err, want)
		}
	}
	if err := os.Unsetenv("GC_RIG_LIST_TIMEOUT"); err != nil {
		t.Fatal(err)
	}
	if got, err := rigListWait(); err != nil || got != RigListWait {
		t.Errorf("an unset GC_RIG_LIST_TIMEOUT bounds the read by %s, %v, want %s", got, err, RigListWait)
	}
	for _, v := range []string{"0", "-5", "+5", " 5", "1.5", "5s", "ten", "99999999999"} {
		c, log := rosterCity(t, map[string]string{"rig-list": `{"rigs":[]}`})
		t.Setenv("GC_RIG_LIST_TIMEOUT", v)
		if rigs, err := c.Rigs(); err == nil || !strings.Contains(err.Error(), "GC_RIG_LIST_TIMEOUT") {
			t.Errorf("GC_RIG_LIST_TIMEOUT=%q read the rigs as %+v, %v", v, rigs, err)
		}
		if raw, _ := os.ReadFile(log); len(raw) != 0 {
			t.Errorf("GC_RIG_LIST_TIMEOUT=%q still asked gc %q", v, raw)
		}
	}
}

// A sling with no formula routes the bead to the target's own name and files
// no convoy, a sling with no title passes none, and a nudge and a formula's
// show each run as one call. An immediate nudge with no bead passes only the
// flags Gas City ships, and one about a bead adds the fork's --reference-bead.
func TestTheSlingNudgeAndFormulaCalls(t *testing.T) {
	c, log := rosterCity(t, nil)
	c.Sling(Sling{Rig: "rig", Target: "gc-toolkit.mechanik", Bead: "tk-1", NoFormula: true})
	c.Sling(Sling{Target: "rig/gc-toolkit.polecat", Bead: "tk-1", Formula: "mol-validate-close"})
	c.Nudge("gc-toolkit.mechanik", "tk-1 is routed to you and ready")
	c.NudgeNow("rig__polecat-hq-1", "a note on tk-1 changes your work", "")
	c.NudgeNow("rig__polecat-hq-1", "give tk-1 back", "tk-1")
	c.ShowFormula("mol-polecat-work")
	want := []string{
		"sling --rig rig gc-toolkit.mechanik tk-1 --no-formula --no-convoy",
		"sling rig/gc-toolkit.polecat tk-1 --on mol-validate-close",
		"session nudge gc-toolkit.mechanik tk-1 is routed to you and ready",
		"session nudge --delivery immediate rig__polecat-hq-1 a note on tk-1 changes your work",
		"session nudge --delivery immediate --reference-bead tk-1 rig__polecat-hq-1 give tk-1 back",
		"formula show mol-polecat-work",
	}
	if got := rosterCalls(t, log); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("the calls ran %q, want %q", got, want)
	}
}

// Sessions reads each row's identities, its provider, its state and its times,
// reads a row with no provider, as gc prints one for a session that runs a
// command of its own, as no provider, and reads a last_active of "" or one that
// does not parse as no time.
func TestSessionsReadsTheList(t *testing.T) {
	c, log := stubGC(t, `printf '%s\n' '{"schema_version":"1","_cache_age_s":2.5,"filters":{},"sessions":[{"id":"hq-1","name":"rig__polecat-hq-1","template":"rig/gc-toolkit.polecat","provider":"claude","state":"active","rig":"rig","agent_name":"rig/gc-toolkit.polecat-3","session_name":"rig__polecat-hq-1","created_at":"2026-11-16T20:00:00Z","last_active":"2026-11-16T23:15:36Z","attached":false,"closed":false},{"id":"hq-2","name":"rig/gc-toolkit.refinery","template":"rig/gc-toolkit.refinery","provider":"claude-watch","state":"asleep","alias":"rig/gc-toolkit.refinery","created_at":"2026-11-01T00:00:00Z","last_active":""},{"id":"hq-3","state":"active","created_at":"2026-11-01T00:00:00Z","last_active":"yesterday"}],"summary":{"total":3}}'
`)
	got, err := c.Sessions(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("read %d sessions: %+v", len(got), got)
	}
	s := got[0]
	if s.ID != "hq-1" || s.AgentName != "rig/gc-toolkit.polecat-3" || s.SessionName != "rig__polecat-hq-1" || s.State != "active" || s.Rig != "rig" {
		t.Errorf("first row %+v", s)
	}
	if !s.LastActive.Equal(time.Date(2026, 11, 16, 23, 15, 36, 0, time.UTC)) || !s.CreatedAt.Equal(time.Date(2026, 11, 16, 20, 0, 0, 0, time.UTC)) {
		t.Errorf("first row's times %v, %v", s.LastActive, s.CreatedAt)
	}
	if got[1].Alias != "rig/gc-toolkit.refinery" || !got[1].LastActive.IsZero() || !got[2].LastActive.IsZero() {
		t.Errorf("rows %+v", got[1:])
	}
	if s.Provider != "claude" || got[1].Provider != "claude-watch" || got[2].Provider != "" {
		t.Errorf("providers %q, %q, %q", s.Provider, got[1].Provider, got[2].Provider)
	}
	if strings.Join(log(), " ") != "session list --json" {
		t.Errorf("gc ran with %q", log())
	}
}

// Named finds a session by each form a claim's assignee takes, its id, its
// session name, its alias or the end of its alias, and Handle addresses it by
// its id, else its session name, else its alias.
func TestNamedMatchesTheFormsAClaimWrites(t *testing.T) {
	list := []Session{
		{ID: "hq-1", SessionName: "rig__polecat-hq-1", AgentName: "rig/gc-toolkit.polecat-1"},
		{ID: "hq-2", Alias: "rig/gc-toolkit.refinery"},
		{SessionName: "s-3", Alias: "rig/gc-toolkit.ripley"},
		{Alias: "rig/gc-toolkit.witness"},
	}
	for name, want := range map[string]string{
		"hq-1":                    "hq-1",
		"rig__polecat-hq-1":       "hq-1",
		"rig/gc-toolkit.refinery": "hq-2",
		"gc-toolkit.ripley":       "s-3",
		"rig/gc-toolkit.witness":  "rig/gc-toolkit.witness",
	} {
		var got []string
		for _, s := range Named(list, name) {
			got = append(got, s.Handle())
		}
		if strings.Join(got, " ") != want {
			t.Errorf("Named(%q) is %q, want %q", name, got, want)
		}
	}
}

// A list that reads with no sessions is an empty list, and a read that fails
// or prints no sessions list is an error.
func TestSessionsFailsClosed(t *testing.T) {
	c, _ := stubGC(t, `printf '%s\n' '{"schema_version":"1","sessions":[]}'`)
	if got, err := c.Sessions(context.Background()); err != nil || len(got) != 0 || got == nil {
		t.Errorf("an empty list answered %v, %v", got, err)
	}
	for _, body := range []string{
		"echo 'gc session list: no city' >&2\nexit 1\n",
		"printf '%s\\n' '{\"schema_version\":\"1\"}'\n",
		"printf '%s\\n' '{\"sessions\":null}'\n",
		"printf 'not json\\n'\n",
	} {
		c, _ := stubGC(t, body)
		if got, err := c.Sessions(context.Background()); err == nil {
			t.Errorf("%q answered %+v and no error", body, got)
		}
	}
}

// Rigs reads each rig's name, path, prefix, HQ flag and suspended flag, and a
// read that fails or prints no rigs list is an error.
func TestRigsReadsTheList(t *testing.T) {
	c, log := stubGC(t, `printf '%s\n' '{"city_name":"c","rigs":[{"name":"c","path":"/c","prefix":"hq","hq":true,"suspended":false,"beads":"initialized"},{"name":"tools","path":"/c/rigs/tools","prefix":"tk","hq":false,"suspended":true}]}'`)
	got, err := c.Rigs()
	if err != nil {
		t.Fatal(err)
	}
	want := []Rig{{Name: "c", Path: "/c", Prefix: "hq", HQ: true}, {Name: "tools", Path: "/c/rigs/tools", Prefix: "tk", Suspended: true}}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("read %+v", got)
	}
	if strings.Join(log(), " ") != "rig list --json" {
		t.Errorf("gc ran with %q", log())
	}
	for _, body := range []string{
		"exit 2\n",
		"printf '%s\\n' '{\"city_name\":\"c\"}'\n",
	} {
		c, _ := stubGC(t, body)
		if got, err := c.Rigs(); err == nil {
			t.Errorf("%q answered %+v and no error", body, got)
		}
	}
}

// A list read the context ends first answers ErrDeadline.
func TestListReadsEndAtTheDeadline(t *testing.T) {
	c, _ := stubGC(t, "sleep 30\n")
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	if _, err := c.Sessions(ctx); err == nil || !strings.Contains(err.Error(), ErrDeadline.Error()) {
		t.Errorf("answered %v", err)
	}
	if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Errorf("the context did not end: %v", ctx.Err())
	}
}

// A named session's address is the qualified name of the agent it runs, with
// the template at its end swapped for the session's own name when it has one.
// The agent is the one in the session's directory that the template names, by
// its name or, for a template that carries its binding, by its qualified name.
// A roster with no such agent, or more than one, gives no address.
func TestANamedSessionsAddress(t *testing.T) {
	roster := []Agent{
		{QualifiedName: "gc-toolkit.mayor", Name: "mayor", Scope: "city"},
		{QualifiedName: "rig/gc-toolkit.witness", Name: "witness", Dir: "rig", Scope: "rig"},
		{QualifiedName: "other/gc-toolkit.witness", Name: "witness", Dir: "other", Scope: "rig"},
		{QualifiedName: "rig/keeper", Name: "keeper", Dir: "rig", Scope: "rig"},
		{QualifiedName: "rig/a.po", Name: "po", Dir: "rig", Scope: "rig"},
		{QualifiedName: "rig/b.po", Name: "po", Dir: "rig", Scope: "rig"},
	}
	for _, tc := range []struct {
		named          NamedSession
		agent, address string
	}{
		{NamedSession{Template: "mayor"}, "gc-toolkit.mayor", "gc-toolkit.mayor"},
		{NamedSession{Template: "witness", Dir: "rig"}, "rig/gc-toolkit.witness", "rig/gc-toolkit.witness"},
		{NamedSession{Name: "boot", Template: "witness", Dir: "rig"}, "rig/gc-toolkit.witness", "rig/gc-toolkit.boot"},
		{NamedSession{Template: "gc-toolkit.witness", Dir: "rig"}, "rig/gc-toolkit.witness", "rig/gc-toolkit.witness"},
		{NamedSession{Name: "boot", Template: "gc-toolkit.witness", Dir: "rig"}, "rig/gc-toolkit.witness", "rig/boot"},
		{NamedSession{Name: "night", Template: "keeper", Dir: "rig"}, "rig/keeper", "rig/night"},
	} {
		agent, address, err := tc.named.Address(roster)
		if err != nil || agent.QualifiedName != tc.agent || address != tc.address {
			t.Errorf("%+v: agent %q, address %q, %v; want %q, %q", tc.named, agent.QualifiedName, address, err, tc.agent, tc.address)
		}
	}
	for _, named := range []NamedSession{{Template: "witness"}, {Template: "deacon", Dir: "rig"}, {Template: "po", Dir: "rig"}} {
		if agent, address, err := named.Address(roster); err == nil || address != "" {
			t.Errorf("%+v: agent %q, address %q and no error", named, agent.QualifiedName, address)
		}
	}
}

// RequiredVars names each var the formula marks required that has neither a
// default nor a rig's default, from gc formula show's JSON as Gas City prints
// it: the binding_prefix row is mol-validate-close's as the city printed it,
// and the rows marked required follow formulaVarJSON's fields
// (cmd/gc/cmd_formula.go at gastownhall/gascity 4c5fb30a5f). mol-plain is
// mol-validate-close's answer as the city printed it, its values shortened,
// without the vars key, which formulaShowJSON leaves out for a recipe that
// declares no vars, so it needs none. A formula the city does not resolve, and
// an answer that does not read as a formula, are errors: mol-failed is the
// answer the city printed for a formula it did not resolve, given here with
// exit 0, which says ok is false.
func TestRequiredVarsNamesTheVarsAPourMustBeGiven(t *testing.T) {
	c, log := stubGC(t, `case "$3" in
mol-gated) printf '%s\n' '{"schema_version":"1","ok":true,"name":"mol-gated","vars":[{"name":"binding_prefix","default":"gc-toolkit."},{"name":"design_gated","description":"d","required":true},{"name":"pool","required":true,"rig_default":"polecat"},{"name":"mode","required":true,"default":"x"},{"name":"note"}]}' ;;
mol-plain) printf '%s\n' '{"schema_version":"1","ok":true,"city_path":"/city","name":"mol-plain","description":"a recipe that declares no vars","search_paths":["/city/formulas"],"steps":[{"id":"mol-plain","title":"mol-plain"}]}' ;;
mol-garbled) echo 'not json' ;;
mol-failed) printf '%s\n' '{"schema_version":"1","ok":false,"error":{"code":"command_failed","message":"loading formula \"mol-failed\": formula \"mol-failed\" not found in search paths","exit_code":1}}' ;;
*) echo "formula $3 not found" >&2; exit 1 ;;
esac
`)
	need, err := c.RequiredVars("mol-gated")
	if err != nil || strings.Join(need, ",") != "design_gated" {
		t.Fatalf("mol-gated needs %q, %v; want design_gated", need, err)
	}
	if got := strings.Join(log(), " "); got != "formula show mol-gated --json" {
		t.Errorf("gc ran with %q", got)
	}
	if need, err := c.RequiredVars("mol-plain"); err != nil || len(need) != 0 {
		t.Errorf("a formula that declares no vars needs %q, %v; want none", need, err)
	}
	if _, err := c.RequiredVars("mol-none"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("a formula the city does not resolve read as %v", err)
	}
	for _, name := range []string{"mol-garbled", "mol-failed"} {
		if _, err := c.RequiredVars(name); err == nil || !strings.Contains(err.Error(), "no formula that reads") {
			t.Errorf("%s, an answer that does not read as a formula, read as %v", name, err)
		}
	}
}

// FormulaSteps reads each step's metadata table from gc formula show's JSON as
// Gas City prints it, for the rig named, or for the city's root when it names
// none: mol-marked is mol-polecat-work's answer as the city printed it, its
// root's table, the gate's mark on load-context, a step with a null table and
// the runtime's finalize, with the other steps left out. A formula the city
// does not resolve, and an answer that does not read as a formula, are errors.
func TestFormulaStepsReadsEachStepsTable(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".gc"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GC_CITY_PATH", root)
	c, log := stubGC(t, `case "$3" in
mol-marked) printf '%s\n' '{"schema_version":"1","ok":true,"name":"mol-marked","steps":[{"id":"mol-marked","metadata":{"gc.formula_contract":"graph.v2","gc.formula_name":"mol-marked","gc.kind":"workflow"}},{"id":"mol-marked.load-context","metadata":{"gc.continuation_group":"main","gc.session_affinity":"require","work_gate":"true"}},{"id":"mol-marked.implement","metadata":null},{"id":"mol-marked.workflow-finalize","metadata":{"gc.kind":"workflow-finalize"}}]}' ;;
mol-garbled) echo 'not json' ;;
mol-failed) printf '%s\n' '{"schema_version":"1","ok":false,"error":{"code":"command_failed","message":"loading formula \"mol-failed\": formula \"mol-failed\" not found in search paths","exit_code":1}}' ;;
*) echo "formula $3 not found" >&2; exit 1 ;;
esac
`)
	steps, err := c.FormulaSteps("rig-a", "mol-marked")
	if err != nil || len(steps) != 4 || steps[1]["work_gate"] != "true" || steps[2] != nil || steps[0]["gc.kind"] != "workflow" {
		t.Fatalf("mol-marked's steps = %v, %v; want four tables, the gate's mark on the second and none on the third", steps, err)
	}
	if got := strings.Join(log(), " "); got != "formula show mol-marked --json --rig rig-a" {
		t.Errorf("gc ran with %q", got)
	}
	if steps, err := c.FormulaSteps("", "mol-marked"); err != nil || len(steps) != 4 {
		t.Fatalf("mol-marked's steps for the city = %v, %v; want four tables", steps, err)
	}
	if got := strings.Join(log()[6:], " "); got != "formula show mol-marked --json --city "+root {
		t.Errorf("gc ran for the city with %q, want the city's scope pinned by its root", got)
	}
	if _, err := c.FormulaSteps("", "mol-none"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("a formula the city does not resolve read as %v", err)
	}
	for _, name := range []string{"mol-garbled", "mol-failed"} {
		if _, err := c.FormulaSteps("", name); err == nil || !strings.Contains(err.Error(), "no formula that reads") {
			t.Errorf("%s, an answer that does not read as a formula, read as %v", name, err)
		}
	}
}
