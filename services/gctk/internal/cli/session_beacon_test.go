package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// beaconContext is the context a SessionStart hook's object adds, or what is
// wrong with the object.
func beaconContext(t *testing.T, out string) string {
	t.Helper()
	var got sessionStartContext
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("the beacon's output %q is not one JSON object: %v", out, err)
	}
	if got.HookSpecificOutput.HookEventName != "SessionStart" {
		t.Errorf("the output names the event %q, want SessionStart", got.HookSpecificOutput.HookEventName)
	}
	return got.HookSpecificOutput.AdditionalContext
}

// The beacon names the session by its alias, else its agent's name, in the
// city the city's name read gives, at the time given. A process with neither
// name prints nothing and reads no city name, and a city name that cannot be
// read is an error on stderr with nothing printed.
func TestSessionBeacon(t *testing.T) {
	at := time.Date(2026, 12, 19, 1, 2, 3, 0, time.Local)
	city := func() (string, error) { return "town", nil }
	for name, tc := range map[string]struct {
		env  map[string]string
		want string
	}{
		"an agent's session": {map[string]string{"GC_AGENT": "ab-wisp-x1"}, "[town] ab-wisp-x1 \u2022 2026-12-19T01:02:03"},
		"an aliased session": {map[string]string{"GC_ALIAS": "rig-a/pack.sitting", "GC_AGENT": "rig-a/pack.converse"}, "[town] rig-a/pack.sitting \u2022 2026-12-19T01:02:03"},
	} {
		var out, errb bytes.Buffer
		code := sessionBeacon(func(k string) string { return tc.env[k] }, city, at, &out, &errb)
		if code != 0 || errb.Len() != 0 {
			t.Errorf("%s: exit %d, stderr %q", name, code, errb.String())
		}
		if got := beaconContext(t, out.String()); got != tc.want {
			t.Errorf("%s: the context is %q, want %q", name, got, tc.want)
		}
	}

	var out, errb bytes.Buffer
	asked := false
	code := sessionBeacon(func(string) string { return "" }, func() (string, error) { asked = true; return "town", nil }, at, &out, &errb)
	if code != 0 || out.Len() != 0 || errb.Len() != 0 || asked {
		t.Errorf("no session: exit %d, stdout %q, stderr %q, city read %v; want exit 0 with nothing printed or read", code, out.String(), errb.String(), asked)
	}

	out.Reset()
	errb.Reset()
	code = sessionBeacon(func(k string) string { return map[string]string{"GC_AGENT": "ab-wisp-x1"}[k] }, func() (string, error) {
		return "", errors.New("gc config show did not read the city's config: exit 1")
	}, at, &out, &errb)
	if code != 1 || out.Len() != 0 || !strings.Contains(errb.String(), "gctk session beacon: gc config show did not read") {
		t.Errorf("no city name: exit %d, stdout %q, stderr %q; want exit 1 with the reason on stderr", code, out.String(), errb.String())
	}
}

// The command reads the session from the environment and the city's name from
// its site binding, and prints the beacon at the time it runs.
func TestTheBeaconCommand(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".gc"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".gc", "site.toml"), []byte("workspace_name = \"town\"\nworkspace_prefix = \"tn\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GC_CITY_PATH", root)
	t.Setenv("GC_ALIAS", "")
	t.Setenv("GC_AGENT", "rig-a/pack.witness")
	var out, errb bytes.Buffer
	if code := Run([]string{"session", "beacon"}, "test", &out, &errb); code != 0 || errb.Len() != 0 {
		t.Fatalf("exit %d, stderr %q", code, errb.String())
	}
	got := beaconContext(t, out.String())
	if !regexp.MustCompile(`^\[town\] rig-a/pack\.witness \x{2022} \d{4}-\d\d-\d\dT\d\d:\d\d:\d\d$`).MatchString(got) {
		t.Errorf("the context is %q, want the beacon for rig-a/pack.witness in town", got)
	}
}
