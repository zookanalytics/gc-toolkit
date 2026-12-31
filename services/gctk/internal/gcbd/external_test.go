package gcbd

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The fixtures under testdata/external are bd 1.4.2's answers. Most are on two
// stores in server mode, the city's: wa-i04 in the store wa carries the
// dependency external:pb:pb-bcs, recorded while pb-bcs was open in the store pb
// and again once it had closed carrying provides:pb-bcs. The parent- fixtures
// are on a store in proxied-server mode, from which bd opens no other store, so
// the dependency stays unmet: wa-86m.1, a member of the epic wa-86m, which waits
// on wa-7v0, carries the dependency external:pb:pb-sqg.
func fixture(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "external", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestAnExternalReferenceReadsAsBdParsesIt(t *testing.T) {
	for _, c := range []struct {
		ref  string
		want External
		ok   bool
	}{
		{"external:pb:pb-bcs", External{Project: "pb", Capability: "pb-bcs"}, true},
		{"external:pb:a:b", External{Project: "pb", Capability: "a:b"}, true},
		{"external:pb:", External{}, false},
		{"external::pb-bcs", External{}, false},
		{"external:pb", External{}, false},
		{"pb-bcs", External{}, false},
	} {
		got, ok := ParseExternal(c.ref)
		if got != c.want || ok != c.ok {
			t.Errorf("ParseExternal(%q) = %+v, %v; want %+v, %v", c.ref, got, ok, c.want, c.ok)
		}
		if IsExternal(c.ref) != strings.HasPrefix(c.ref, "external:") {
			t.Errorf("IsExternal(%q) = %v", c.ref, IsExternal(c.ref))
		}
		if ok && got.Ref() != c.ref {
			t.Errorf("%+v.Ref() = %q, want %q", got, got.Ref(), c.ref)
		}
	}
	x := External{Project: "pb", Capability: "pb-bcs"}
	if x.ExportLabel() != "export:pb-bcs" || x.ProvidesLabel() != "provides:pb-bcs" {
		t.Errorf("labels %q and %q", x.ExportLabel(), x.ProvidesLabel())
	}
}

// bd's blocked listing names an unmet dependency's reference among the bead's
// blockers and stores no mark for it, and leaves the bead out once a bead that
// provides it has closed. A list row carries the dependency, so the store's
// answer for that row holds the bead on it. A show row leaves it out.
func TestTheBlockedListingNamesAnUnmetExternalDependency(t *testing.T) {
	const ref = "external:pb:pb-bcs"
	var rows []Bead
	if err := json.Unmarshal([]byte(fixture(t, "open-list.json")), &rows); err != nil || len(rows) != 1 {
		t.Fatalf("the list fixture = %v, %v", rows, err)
	}
	blockedStub(t, fixture(t, "open-show.json"), fixture(t, "open-blocked.json"), fixture(t, "open-marks.json"))
	set, err := (&Client{bin: "gc"}).Blocked()
	if err != nil {
		t.Fatal(err)
	}
	if !set.Lists("wa-i04", ref) || set.marked["wa-i04"] {
		t.Errorf("the open set = %+v; want wa-i04 listed as held by %s, with no mark", set, ref)
	}
	if b, err := set.Answer(&rows[0]); err != nil || !b.Blocked || !slices.Equal(b.On, []string{ref}) {
		t.Errorf("the answer for the list row = %+v, %v; want blocked on %s", b, err, ref)
	}
	shown, err := (&Client{bin: "gc"}).Rows([]string{"wa-i04"})
	if err != nil || len(shown) != 1 {
		t.Fatalf("Rows = %v, %v", shown, err)
	}
	if edges, err := shown[0].Edges(); err != nil || len(edges) != 0 {
		t.Errorf("the show row's edges = %+v, %v; want none", edges, err)
	}

	blockedStub(t, fixture(t, "open-show.json"), fixture(t, "closed-blocked.json"), "[]")
	set, err = (&Client{bin: "gc"}).Blocked()
	if err != nil {
		t.Fatal(err)
	}
	if set.Lists("wa-i04", ref) {
		t.Errorf("the closed set = %+v; want wa-i04 left out", set)
	}
	if b, err := set.Answer(&rows[0]); err != nil || b.Blocked {
		t.Errorf("the answer once met = %+v, %v; want clear", b, err)
	}
}

// bd's blocked listing names a member held through its blocked epic by the
// epic, then the member's unmet dependency, and the store marks the member for
// the epic alone. The dependency is the member's own wait, so the answer holds
// the member on it. The answer still checks the parent, so a listing whose
// parent the store marks none of is a read error.
func TestAMemberHeldThroughItsEpicIsHeldOnItsOwnExternalDependency(t *testing.T) {
	const member, epic, ref = "wa-86m.1", "wa-86m", "external:pb:pb-sqg"
	var rows []Bead
	if err := json.Unmarshal([]byte(fixture(t, "parent-list.json")), &rows); err != nil || len(rows) != 1 {
		t.Fatalf("the list fixture = %v, %v", rows, err)
	}
	blockedStub(t, "[]", fixture(t, "parent-blocked.json"), fixture(t, "parent-marks.json"))
	set, err := (&Client{bin: "gc"}).Blocked()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(set.listed[member], []string{epic, ref}) || !set.marked[member] {
		t.Fatalf("the set = %+v; want %s listed as held by %s, then %s, and marked", set, member, epic, ref)
	}
	if b, err := set.Answer(&rows[0]); err != nil || !b.Blocked || !slices.Equal(b.On, []string{ref}) || b.Through != "" {
		t.Errorf("the answer for the member = %+v, %v; want blocked on %s alone", b, err, ref)
	}
	stale := NewBlockedSet(map[string][]string{member: {epic, ref}}, []string{member})
	var re *ReadError
	if b, err := stale.Answer(&rows[0]); !errors.As(err, &re) || re.ID != member {
		t.Errorf("the answer once the store marks none of its parents = %+v, %v; want a *ReadError naming %s", b, err, member)
	}
}

// configStub puts a `gc` on PATH that answers `bd config get` with
// $STUB_CONFIG and exit $STUB_CONFIG_RC, and `bd ship` with $STUB_SHIP and exit
// $STUB_SHIP_RC, logging each call's argv to the file it returns.
func configStub(t *testing.T, config, ship string) string {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "calls")
	stub := `#!/bin/sh
printf '%s\n' "$*" >> "$STUB_LOG"
case " $* " in
*" config get "*) printf '%s\n' "$STUB_CONFIG"; exit "${STUB_CONFIG_RC:-0}" ;;
*" config set "*) echo "Set (in config.yaml)"; exit 0 ;;
*" ship "*) printf '%s\n' "$STUB_SHIP"; exit "${STUB_SHIP_RC:-0}" ;;
esac
echo "stub gc: no answer for $*" >&2
exit 2
`
	if err := os.WriteFile(filepath.Join(dir, "gc"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("STUB_LOG", log)
	t.Setenv("STUB_CONFIG", config)
	t.Setenv("STUB_SHIP", ship)
	return log
}

func TestConfigReadsTheValueBdAnswers(t *testing.T) {
	log := configStub(t, fixture(t, "config-get-set.json"), "")
	c := (&Client{bin: "gc", rigs: &rigList{}}).InScope("/stores/wa/.beads", "--rig=wa")
	if v, err := c.Config("external_projects.pb"); err != nil || v != "/stores/pb" {
		t.Errorf("Config = %q, %v; want /stores/pb", v, err)
	}
	t.Setenv("STUB_CONFIG", fixture(t, "config-get-unset.json"))
	if v, err := c.Config("external_projects.nosuch"); err != nil || v != "" {
		t.Errorf("Config of an unset key = %q, %v; want empty", v, err)
	}
	t.Setenv("STUB_CONFIG", `{"key":"external_projects.pb"}`)
	var re *ReadError
	if _, err := c.Config("external_projects.pb"); !errors.As(err, &re) {
		t.Errorf("Config of an answer with no value = %v, want a read error", err)
	}
	t.Setenv("STUB_CONFIG_RC", "1")
	if _, err := c.Config("external_projects.pb"); !errors.As(err, &re) {
		t.Errorf("Config that exits 1 = %v, want a read error", err)
	}
	if _, err := c.SetConfig("external_projects.pb", "/stores/pb"); err != nil {
		t.Errorf("SetConfig: %v", err)
	}
	raw, _ := os.ReadFile(log)
	for _, want := range []string{
		"bd --rig=wa config get external_projects.pb --json",
		"bd --rig=wa config set external_projects.pb /stores/pb",
	} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("calls %q, want %q", raw, want)
		}
	}
}

func TestShipForcesTheCapabilitysOneBead(t *testing.T) {
	log := configStub(t, "", fixture(t, "ship-shipped.json"))
	c := (&Client{bin: "gc", rigs: &rigList{}}).InScope("/stores/pb/.beads", "--rig=pb")
	if _, err := c.Ship("pb-uf4"); err != nil {
		t.Errorf("Ship: %v", err)
	}
	t.Setenv("STUB_SHIP", fixture(t, "ship-none.json"))
	t.Setenv("STUB_SHIP_RC", "1")
	if out, err := c.Ship("nolabel-x"); err == nil || !strings.Contains(out, "no issue found with label 'export:nolabel-x'") {
		t.Errorf("Ship of a capability no bead exports = %q, %v; want bd's refusal", out, err)
	}
	raw, _ := os.ReadFile(log)
	if !strings.Contains(string(raw), "bd --rig=pb ship pb-uf4 --force --json") {
		t.Errorf("calls %q", raw)
	}
}
