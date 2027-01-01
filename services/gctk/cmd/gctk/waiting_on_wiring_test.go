package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// waitingOnHandler is the command the converse sittings' overlay registers for
// the Stop hook that marks a sitting's tmux session with who it waits on, and
// waitingOnVerb the gctk words it runs. The command exits 0 whatever gctk does:
// Claude Code reads a Stop hook's exit 2 as a refusal to stop, which an async
// hook cannot make, but a hook run in the foreground could.
const (
	waitingOnHandler = `export PATH="$HOME/go/bin:$HOME/.local/bin:$PATH"; G="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"; [ -x "$G" ] && "$G" session waiting-on; exit 0`
	waitingOnVerb    = "session waiting-on"
	// waitingOnOverlay is the overlay pack.toml gives the Claude converse
	// agents, and no other agent (assets/scripts/converse-compact-wiring.test.sh,
	// case 1).
	waitingOnOverlay = "converse-compact"
)

// stopHook is one handler of a Stop group in a settings file.
type stopHook struct {
	Type    string `json:"type"`
	Command string `json:"command"`
	Async   bool   `json:"async"`
}

// The Claude converse sittings' overlay runs the mark once, in the background,
// each time a sitting ends a turn, so a sitting's turn ends while the mark
// reads the store. No other overlay runs it, so no other agent's tmux session
// carries the option.
func TestTheConverseOverlayMarksWhoASittingWaitsOn(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(overlaysDir, "*", ".claude", "settings.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no overlay settings found in %s (%v)", overlaysDir, err)
	}
	seen := false
	for _, path := range paths {
		overlay := filepath.Base(filepath.Dir(filepath.Dir(path)))
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var settings struct {
			Hooks map[string][]struct {
				Hooks []stopHook `json:"hooks"`
			} `json:"hooks"`
		}
		if err := json.Unmarshal(raw, &settings); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		marks := 0
		for event, groups := range settings.Hooks {
			for _, g := range groups {
				for _, h := range g.Hooks {
					if !strings.Contains(h.Command, waitingOnVerb) {
						continue
					}
					marks++
					if event != "Stop" || h.Type != "command" || !h.Async || h.Command != waitingOnHandler {
						t.Errorf("%s: the mark runs at %s as %s %q, async %v; want an async command at Stop, %q", path, event, h.Type, h.Command, h.Async, waitingOnHandler)
					}
				}
			}
		}
		switch {
		case overlay == waitingOnOverlay:
			seen = true
			if marks != 1 {
				t.Errorf("%s: the converse sittings' overlay runs the mark %d times, want once", path, marks)
			}
		case marks != 0:
			t.Errorf("%s: overlay %s runs the mark, which only the converse sittings' overlay runs", path, overlay)
		}
	}
	if !seen {
		t.Fatalf("no settings for overlay %s in %s", waitingOnOverlay, overlaysDir)
	}
}

// The handler runs the verb, and exits 0 whether gctk marks the session, fails,
// is too old to know the verb, or is missing.
func TestTheWaitingOnHandlerRunsTheVerb(t *testing.T) {
	dir := t.TempDir()
	args := filepath.Join(dir, "args")
	fake := filepath.Join(dir, "gctk")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\necho \"$*\" > '"+args+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	failed := filepath.Join(dir, "failed")
	if err := os.WriteFile(failed, []byte("#!/bin/sh\necho 'gctk session waiting-on: tmux set-option failed' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	stale := filepath.Join(dir, "stale")
	if err := os.WriteFile(stale, []byte("#!/bin/sh\necho 'unknown command' >&2\nexit 2\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, bin := range []string{fake, failed, stale, filepath.Join(dir, "missing")} {
		cmd := exec.Command("sh", "-c", waitingOnHandler)
		cmd.Env = append(os.Environ(), "GCTK_BIN="+bin)
		if err := cmd.Run(); err != nil {
			t.Errorf("GCTK_BIN=%s: the handler exited %v, want 0", filepath.Base(bin), err)
		}
	}
	if raw, _ := os.ReadFile(args); strings.TrimSpace(string(raw)) != waitingOnVerb {
		t.Errorf("the handler ran gctk with %q, want %q", raw, waitingOnVerb)
	}
}
