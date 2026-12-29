package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/cli"
)

// beaconHandler is the command each Claude overlay registers for the SessionStart
// hook a compaction runs, and beaconVerb the gctk words it runs. A gctk that is
// missing exits the hook 0 with nothing printed.
const (
	beaconHandler = `export PATH="$HOME/go/bin:$HOME/.local/bin:$PATH"; G="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"; [ -x "$G" ] && exec "$G" session beacon; exit 0`
	beaconVerb    = "session beacon"
)

// Every Claude agent's overlay registers the gh origin guard in a PreToolUse
// group (assets/scripts/gh-origin-guard-wiring.test.sh holds each agent to it),
// so the beacon reaches every Claude agent when each such overlay runs it in a
// SessionStart group matched on compact alone. No overlay runs it on another
// source, so a start, a resume and a /clear show only the beacon Gas City's own
// hook prints.
func TestEveryClaudeOverlayPrintsTheBeaconAfterACompaction(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(overlaysDir, "*", ".claude", "settings.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no overlay settings found in %s (%v)", overlaysDir, err)
	}
	overlays := 0
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var settings struct {
			Hooks struct {
				PreToolUse   []hookGroup `json:"PreToolUse"`
				SessionStart []hookGroup `json:"SessionStart"`
			} `json:"hooks"`
		}
		if err := json.Unmarshal(raw, &settings); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		ghGuard := false
		for _, g := range settings.Hooks.PreToolUse {
			for _, h := range g.Hooks {
				ghGuard = ghGuard || strings.Contains(h.Command, "gh-origin-guard.sh")
			}
		}
		onCompact := 0
		for _, g := range settings.Hooks.SessionStart {
			for _, h := range g.Hooks {
				if !strings.Contains(h.Command, beaconVerb) {
					continue
				}
				if g.Matcher != "compact" {
					t.Errorf("%s: the beacon runs in a SessionStart group matched on %q, want compact alone", path, g.Matcher)
					continue
				}
				onCompact++
				if h.Command != beaconHandler || h.Type != "command" {
					t.Errorf("%s: the beacon's handler is %s %q, want command %q", path, h.Type, h.Command, beaconHandler)
				}
			}
		}
		if !ghGuard {
			continue
		}
		overlays++
		if onCompact != 1 {
			t.Errorf("%s: a Claude agent's overlay runs the beacon after a compaction %d times, want once", path, onCompact)
		}
	}
	if overlays == 0 {
		t.Fatalf("no overlay in %s registers gh-origin-guard.sh", overlaysDir)
	}
}

// The handler prints what the verb prints, and the verb prints the beacon as a
// SessionStart hook's context. A gctk that is missing, or too old to know the
// verb, prints nothing to the context.
func TestTheBeaconHandlerRunsTheVerb(t *testing.T) {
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
		cmd := exec.Command("sh", "-c", beaconHandler)
		cmd.Env = append(os.Environ(), "GCTK_BIN="+bin)
		out, _ := cmd.Output()
		if string(out) != want {
			t.Errorf("GCTK_BIN=%s: the handler printed %q, want %q", filepath.Base(bin), out, want)
		}
	}
	if raw, _ := os.ReadFile(args); strings.TrimSpace(string(raw)) != beaconVerb {
		t.Errorf("the handler ran gctk with %q, want %q", raw, beaconVerb)
	}

	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".gc"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".gc", "site.toml"), []byte("workspace_name = \"town\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GC_CITY_PATH", root)
	t.Setenv("GC_ALIAS", "")
	t.Setenv("GC_AGENT", "rig-a/pack.witness")
	var out, errb bytes.Buffer
	if code := cli.Run(strings.Fields(beaconVerb), "test", &out, &errb); code != 0 {
		t.Fatalf("the verb exited %d (stderr %q)", code, errb.String())
	}
	var printed struct {
		HookSpecificOutput struct {
			HookEventName     string `json:"hookEventName"`
			AdditionalContext string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(out.Bytes(), &printed); err != nil ||
		printed.HookSpecificOutput.HookEventName != "SessionStart" ||
		!strings.HasPrefix(printed.HookSpecificOutput.AdditionalContext, "[town] rig-a/pack.witness \u2022 ") {
		t.Errorf("the verb printed %q (%v), want the beacon as a SessionStart hook's context", out.String(), err)
	}
}
