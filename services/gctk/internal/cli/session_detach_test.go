package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The verb's calls: one that names no conversation or no session is a usage
// error that runs nothing, and one in a city whose tmux socket does not read
// fails, says so, and watches nothing.
func TestSessionDetachWhenEndedCalls(t *testing.T) {
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	stub := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> '" + calls + "'\necho 'gc: no city here' >&2\nexit 1\n"
	if err := os.WriteFile(filepath.Join(dir, "gc"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	city := filepath.Join(dir, "city")
	if err := os.MkdirAll(filepath.Join(city, ".gc"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GC_CITY_PATH", city)

	for name, args := range map[string][]string{
		"no conversation":      {"--session", "gc-1"},
		"no session":           {"tk-c1"},
		"a blank session":      {"tk-c1", "--session", " "},
		"a blank conversation": {" ", "--session", "gc-1"},
		"two conversations":    {"tk-c1", "tk-c2", "--session", "gc-1"},
	} {
		code, out, errs := runGctk(t, append([]string{"session", "detach-when-ended"}, args...)...)
		if code != 2 || out != "" || !strings.Contains(errs, "Usage:") {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want a usage error", name, code, out, errs)
		}
	}
	if b, _ := os.ReadFile(calls); len(b) != 0 {
		t.Errorf("a usage error ran gc: %s", b)
	}

	code, out, errs := runGctk(t, "session", "detach-when-ended", "tk-c1", "--session", "gc-1")
	if code != 1 || out != "" || !strings.Contains(errs, "the city's tmux socket did not read") || !strings.Contains(errs, "no city here") {
		t.Errorf("a city whose config does not read: exit %d, stdout %q, stderr %q; want exit 1 with the reason", code, out, errs)
	}
	if b, _ := os.ReadFile(calls); strings.TrimSpace(string(b)) != "config show --json --city "+city {
		t.Errorf("gc ran %q, want the city's config read alone", b)
	}
}

// The verb's help says what it watches, how often, what it detaches, and its
// exits.
func TestSessionDetachWhenEndedHelp(t *testing.T) {
	code, out, errs := runGctk(t, "session", "detach-when-ended", "--help")
	if code != 0 || errs != "" {
		t.Fatalf("exit %d, stderr %q", code, errs)
	}
	flat := strings.Join(strings.Fields(out), " ")
	for _, want := range []string{"detaches nothing else", "every 2s", "every 10s", "stops, closes and kills nothing", "exit: 0", "128+N"} {
		if !strings.Contains(flat, want) {
			t.Errorf("the help does not say %q:\n%s", want, out)
		}
	}
	code, out, _ = runGctk(t, "session", "--help")
	if code != 0 || !strings.Contains(out, "detach-when-ended") {
		t.Errorf("the session group's help does not list the verb: exit %d\n%s", code, out)
	}
}
