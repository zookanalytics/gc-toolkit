package tmux

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// server starts a private tmux server with two sessions, sit and other, and
// returns a reader of tmux on it and the TMUX and TMUX_PANE a process in sit's
// pane inherits. It skips the test where tmux is missing.
func server(t *testing.T) (tm func(args ...string) string, env map[string]string) {
	t.Helper()
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux is not installed")
	}
	name := fmt.Sprintf("gctk-tmux-test-%d", os.Getpid())
	tm = func(args ...string) string {
		cmd := exec.Command("tmux", append([]string{"-L", name, "-f", "/dev/null"}, args...)...)
		cmd.Env = append(os.Environ(), "TMUX=", "TMUX_PANE=")
		out, _ := cmd.CombinedOutput()
		return strings.TrimSpace(string(out))
	}
	for _, s := range []string{"sit", "other"} {
		if out := tm("new-session", "-d", "-s", s, "-x", "80", "-y", "24", "sleep 600"); out != "" {
			t.Fatalf("the private tmux server did not start %s: %s", s, out)
		}
	}
	sock := tm("display-message", "-p", "-t", "=sit:", "#{socket_path}")
	t.Cleanup(func() {
		tm("kill-server")
		// kill-server leaves the socket file behind.
		if err := os.Remove(sock); err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("the private server's socket was not removed: %v", err)
		}
	})
	env = map[string]string{
		"TMUX":      sock + "," + tm("display-message", "-p", "-t", "=sit:", "#{pid}") + ",0",
		"TMUX_PANE": tm("display-message", "-p", "-t", "=sit:", "#{pane_id}"),
	}
	return tm, env
}

// A process outside tmux has no session to reach.
func TestOwnOutsideTmux(t *testing.T) {
	for _, env := range []map[string]string{{}, {"TMUX": "/tmp/tmux-1/default,1,0"}, {"TMUX_PANE": "%1"}} {
		if s, ok := Own(func(k string) string { return env[k] }); ok || s != nil {
			t.Errorf("Own with %v = %v, true; want no session", env, s)
		}
	}
}

// The session reached is the one that holds the pane TMUX_PANE names, on the
// server TMUX names: its user option is read, set and removed there, another
// session's is left alone, and a second removal succeeds. An option set to the
// empty string reads as held. A read or a write whose context is done fails,
// and the write changes nothing, which the fake copies. A pane the server does
// not hold reads as holding no option, and fails the write with tmux's own
// words.
func TestOwnSessionOnAServer(t *testing.T) {
	tm, env := server(t)
	s, ok := Own(func(k string) string { return env[k] })
	if !ok {
		t.Fatalf("Own with %v found no session", env)
	}
	ctx := context.Background()
	show := func(s Session, name string) (string, bool) {
		t.Helper()
		v, held, err := s.ShowOption(ctx, name)
		if err != nil {
			t.Fatalf("the read of %s failed: %v", name, err)
		}
		return v, held
	}
	if v, held := show(s, "@probe"); held || v != "" {
		t.Errorf("@probe reads %q (held %v) before any write, want none", v, held)
	}
	if err := s.SetOption(ctx, "@probe", "work"); err != nil {
		t.Fatal(err)
	}
	if v, held := show(s, "@probe"); !held || v != "work" {
		t.Errorf("@probe reads %q (held %v), want work", v, held)
	}
	if err := s.SetOption(ctx, "@empty", ""); err != nil {
		t.Fatal(err)
	}
	if v, held := show(s, "@empty"); !held || v != "" {
		t.Errorf("@empty reads %q (held %v), want the empty string, held", v, held)
	}
	if got := tm("show-options", "-v", "-t", "=sit:", "@probe"); got != "work" {
		t.Errorf("sit's @probe reads %q, want work", got)
	}
	if got := tm("show-options", "-t", "=other:", "@probe"); got != "" && !strings.Contains(got, "invalid option") {
		t.Errorf("other's @probe reads %q, want none", got)
	}
	if got := tm("display-message", "-p", "-t", "=other:", "#{?#{@probe},set,unset}"); got != "unset" {
		t.Errorf("other's format reads @probe %q, want unset", got)
	}
	if err := s.UnsetOption(ctx, "@probe"); err != nil {
		t.Fatal(err)
	}
	if got := tm("display-message", "-p", "-t", "=sit:", "#{?#{@probe},set,unset}"); got != "unset" {
		t.Errorf("sit's format reads @probe %q after the removal, want unset", got)
	}
	if err := s.UnsetOption(ctx, "@probe"); err != nil {
		t.Errorf("a second removal failed: %v", err)
	}

	done, cancel := context.WithCancel(ctx)
	cancel()
	if err := s.SetOption(done, "@probe", "work"); err == nil {
		t.Error("a write whose context is done succeeded")
	}
	if _, _, err := s.ShowOption(done, "@empty"); err == nil {
		t.Error("a read whose context is done succeeded")
	}
	if got := tm("display-message", "-p", "-t", "=sit:", "#{?#{@probe},set,unset}"); got != "unset" {
		t.Errorf("a write whose context is done left @probe %q, want unset", got)
	}

	gone, _ := Own(func(k string) string {
		if k == "TMUX_PANE" {
			return "%999"
		}
		return env[k]
	})
	if v, held := show(gone, "@empty"); held || v != "" {
		t.Errorf("a pane the server does not hold reads @empty %q (held %v), want none", v, held)
	}
	err := gone.SetOption(ctx, "@probe", "work")
	if err == nil || !strings.Contains(err.Error(), "tmux set-option -t %999 @probe work failed: ") {
		t.Errorf("a write to a pane the server does not hold returned %v, want tmux's refusal", err)
	}
}
