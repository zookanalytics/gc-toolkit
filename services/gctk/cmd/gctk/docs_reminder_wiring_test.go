package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"

	"github.com/zookanalytics/gc-toolkit/services/gctk/session"
)

// docsReminderHandler is the command the polecat's overlay registers for the
// docs reminder, and docsReminderVerb the gctk words it runs. The command exits
// 0 whatever gctk does, because Claude Code puts a PostToolUse hook's stderr in
// front of the agent when the hook exits 2, as a gctk too old to know the verb
// does.
const (
	docsReminderHandler = `G="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"; [ -x "$G" ] && "$G" session docs-reminder; exit 0`
	docsReminderVerb    = "session docs-reminder"
	docsReminderOverlay = "work-context"
)

// The pack gives the polecat the work-context overlay, and that overlay alone
// runs the reminder, once, in a PostToolUse group matched on the tools that
// save a file.
func TestThePolecatsOverlayRunsTheDocsReminderAfterASave(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(overlaysDir, "..", "pack.toml"))
	if err != nil {
		t.Fatal(err)
	}
	var pack struct {
		Patches struct {
			Agent []struct {
				Name       string `toml:"name"`
				OverlayDir string `toml:"overlay_dir"`
			} `toml:"agent"`
		} `toml:"patches"`
	}
	if err := toml.Unmarshal(raw, &pack); err != nil {
		t.Fatal(err)
	}
	polecat := ""
	for _, a := range pack.Patches.Agent {
		if a.Name == "polecat" {
			polecat = a.OverlayDir
		}
	}
	if polecat != "overlays/"+docsReminderOverlay {
		t.Fatalf("pack.toml gives the polecat the overlay %q, want overlays/%s", polecat, docsReminderOverlay)
	}

	paths, err := filepath.Glob(filepath.Join(overlaysDir, "*", ".claude", "settings.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no overlay settings found in %s (%v)", overlaysDir, err)
	}
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var settings struct {
			Hooks map[string][]hookGroup `json:"hooks"`
		}
		if err := json.Unmarshal(raw, &settings); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		runs := 0
		for event, groups := range settings.Hooks {
			for _, g := range groups {
				for _, h := range g.Hooks {
					if !strings.Contains(h.Command, docsReminderVerb) {
						continue
					}
					runs++
					if event != "PostToolUse" || g.Matcher != "Bash|Edit|Write" || h.Type != "command" || h.Command != docsReminderHandler {
						t.Errorf("%s: the reminder runs as %s %q in a %s group matched on %q, want command %q in a PostToolUse group matched on Bash|Edit|Write", path, h.Type, h.Command, event, g.Matcher, docsReminderHandler)
					}
				}
			}
		}
		want := 0
		if filepath.Base(filepath.Dir(filepath.Dir(path))) == docsReminderOverlay {
			want = 1
		}
		if runs != want {
			t.Errorf("%s: the overlay runs the reminder %d times, want %d", path, runs, want)
		}
	}
}

// The handler runs the verb and prints what it prints. A gctk that is missing,
// or too old to know the verb, prints nothing and exits the hook 0.
func TestTheDocsReminderHandlerRunsTheVerb(t *testing.T) {
	dir := t.TempDir()
	args := filepath.Join(dir, "args")
	fake := filepath.Join(dir, "gctk")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\necho \"$*\" > '"+args+"'\necho printed\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	stale := filepath.Join(dir, "stale")
	if err := os.WriteFile(stale, []byte("#!/bin/sh\necho 'unknown command' >&2\nexit 2\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for bin, want := range map[string]string{fake: "printed\n", stale: "", filepath.Join(dir, "missing"): ""} {
		cmd := exec.Command("sh", "-c", docsReminderHandler)
		cmd.Env = append(os.Environ(), "GCTK_BIN="+bin)
		out, err := cmd.Output()
		if err != nil || string(out) != want {
			t.Errorf("GCTK_BIN=%s: the handler printed %q and ended %v, want %q and exit 0", filepath.Base(bin), out, err, want)
		}
	}
	if raw, _ := os.ReadFile(args); strings.TrimSpace(string(raw)) != docsReminderVerb {
		t.Errorf("the handler ran gctk with %q, want %q", raw, docsReminderVerb)
	}
}

// The reminder names the standard it applies, after "your standard", by the
// words its bullet opens with in the polecat's prompt, so a change to those
// words fails here until the reminder names the standard again.
func TestTheDocsReminderNamesAStandardThePolecatsPromptHolds(t *testing.T) {
	quoted := regexp.MustCompile(`your standard "([^"]+)"`).FindStringSubmatch(session.DocsReminder())
	if quoted == nil {
		t.Fatalf("the reminder %q quotes no standard", session.DocsReminder())
	}
	render, err := os.ReadFile(filepath.Join(overlaysDir, "..", "generated", "seed-audit", "agents", "polecat.render.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(render), "\n- "+quoted[1]) {
		t.Errorf("no bullet of the polecat's prompt opens with %q, which the reminder names as its standard", quoted[1])
	}
}
