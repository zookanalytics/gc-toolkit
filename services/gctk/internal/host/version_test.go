package host

import (
	"os"
	"path/filepath"
	"testing"
)

// A version is the first word starting with a digit that `<bin> --version`
// prints, as Claude Code and Codex print theirs (2026-12-29), and none when
// the command is missing or prints no such word.
func TestAVersionIsTheFirstWordThatStartsWithADigit(t *testing.T) {
	dir := t.TempDir()
	for name, says := range map[string]string{
		"claude": "2.1.358 (Claude Code)",
		"codex":  "codex-cli 0.177.3",
		"bare":   "version unknown",
	} {
		script := "#!/bin/sh\n[ \"$1\" = --version ] || exit 2\necho '" + says + "'\n"
		if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, want := range map[string]string{"claude": "2.1.358", "codex": "0.177.3"} {
		if got, ok := Version(filepath.Join(dir, name)); !ok || got != want {
			t.Errorf("Version(%s) = %q, %v; want %q", name, got, ok, want)
		}
	}
	for _, name := range []string{"bare", "missing"} {
		if got, ok := Version(filepath.Join(dir, name)); ok {
			t.Errorf("Version(%s) = %q, want none", name, got)
		}
	}
}
