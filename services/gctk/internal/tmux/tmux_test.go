package tmux

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// testdata/list-clients.txt is what the city's own server printed for
// Format(GC_SESSION_ID, GC_DRAIN_ACK) on 2026-12-28 at 09:12Z, with the rows of
// other rigs' sessions left out and the city store's bead prefix written as hq:
// two seats, a rig's po and seven sittings, four of which had acknowledged their
// stop. Gas City wrote every value in it.
func TestParseClientsReadsTheRowsTheCitysServerPrinted(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "list-clients.txt"))
	if err != nil {
		t.Fatal(err)
	}
	clients, err := ParseClients(string(raw), "GC_SESSION_ID", "GC_DRAIN_ACK")
	if err != nil {
		t.Fatalf("the recorded listing does not read: %v", err)
	}
	if len(clients) != 10 {
		t.Fatalf("read %d clients, want the listing's 10", len(clients))
	}
	want := Client{Terminal: "/dev/ttys036", Session: "s-hq-wisp-bgt9a",
		Meta: map[string]string{"GC_SESSION_ID": "hq-wisp-bgt9a", "GC_DRAIN_ACK": "1"}}
	if got := clients[5]; got.Terminal != want.Terminal || got.Session != want.Session ||
		got.Meta["GC_SESSION_ID"] != want.Meta["GC_SESSION_ID"] || got.Meta["GC_DRAIN_ACK"] != "1" {
		t.Errorf("the sixth row reads %+v, want %+v", got, want)
	}
	var acked []string
	for _, c := range clients {
		if !strings.HasPrefix(c.Terminal, "/dev/") || c.Session == "" || c.Meta["GC_SESSION_ID"] == "" {
			t.Errorf("a row reads %+v: want a terminal, a session and the session's id", c)
		}
		if c.Meta["GC_DRAIN_ACK"] != "" {
			acked = append(acked, c.Session)
		}
	}
	if want := []string{"s-hq-wisp-bgt9a", "s-hq-wisp-f0dir", "s-hq-wisp-mxjly", "s-hq-wisp-yixt1"}; !slices.Equal(acked, want) {
		t.Errorf("the sessions that acknowledged their stop read %v, want %v", acked, want)
	}
}

func TestParseClientsRefusesARowThatCouldBeAnyClient(t *testing.T) {
	if got, err := ParseClients(""); err != nil || len(got) != 0 {
		t.Errorf("an empty listing = %v, %v, want no clients", got, err)
	}
	for _, out := range []string{
		"/dev/ttys001\tsit\n",
		"/dev/ttys001\tsit\tid\t1\textra\n",
		"\tsit\tid\t1\n",
	} {
		if got, err := ParseClients(out, "GC_SESSION_ID", "GC_DRAIN_ACK"); err == nil {
			t.Errorf("ParseClients(%q) = %v, want an error", out, got)
		}
	}
}

func TestFormatRefusesANameNoEnvironmentHolds(t *testing.T) {
	if f, err := Format("GC_SESSION_ID", "GC_DRAIN_ACK"); err != nil ||
		f != "#{client_tty}\t#{client_session}\t#{GC_SESSION_ID}\t#{GC_DRAIN_ACK}" {
		t.Errorf("Format = %q, %v", f, err)
	}
	for _, k := range []string{"", "A B", "A}#{session_name", "9A", "A-B"} {
		if f, err := Format(k); err == nil {
			t.Errorf("Format(%q) = %q, want an error", k, f)
		}
	}
	if _, err := New("x").Clients(context.Background(), "A}"); err == nil {
		t.Error("Clients read a key that is no name")
	}
}

// A server reached with -N starts no server, so a socket nothing listens on
// is a read that fails, not an empty one.
func TestClientsOfAServerThatDoesNotRunIsAnError(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux is not installed")
	}
	dir := shortDir(t)
	sock := filepath.Join(dir, "none")
	if got, err := New(sock).Clients(context.Background(), "GC_DRAIN_ACK"); err == nil {
		t.Errorf("Clients on a socket nothing listens on = %v, want an error", got)
	}
	if _, err := os.Stat(sock); err == nil {
		t.Error("the read started a server")
	}
	if err := New("").Detach(context.Background(), "/dev/ttys001"); err == nil {
		t.Error("a server with no socket detached a client")
	}
	if err := New(sock).Detach(context.Background(), " "); err == nil {
		t.Error("a detach that names no terminal ran")
	}
}

// The adapter's reads and its detach on a real server, its sessions made and
// its metadata written the way Gas City makes and writes them: each session
// started with its environment by new-session -e, and the acknowledgement set
// by set-environment -t. Clients are real tmux clients that script(1) runs on
// a pty. The server is reached once by its path and once by a name tmux
// resolves under TMUX_TMPDIR, as Gas City's -L resolves the city's.
func TestClientsAndDetachOnARealServer(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux is not installed")
	}
	form := scriptForm()
	if form == nil {
		t.Skip("script(1) does not run here, so no client runs on a pty")
	}
	dir := shortDir(t)
	t.Setenv("TMUX_TMPDIR", dir)
	t.Setenv("TMUX", "")
	// The server's global environment is the one its first command carries,
	// which a session's own values override. Gas City's keys are kept out of
	// it, as the city's server holds none, so a key reads only what a session
	// set.
	for _, k := range []string{"GC_SESSION_ID", "GC_DRAIN_ACK"} {
		t.Setenv(k, "")
		_ = os.Unsetenv(k)
	}
	socketDir := filepath.Join(dir, "tmux-"+strconv.Itoa(os.Getuid()))
	if err := os.Mkdir(socketDir, 0o700); err != nil {
		t.Fatal(err)
	}
	byName := New("city")
	sock := filepath.Join(socketDir, "city")
	byPath := New(sock)
	raw := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("tmux", append([]string{"-S", sock, "-f", "/dev/null"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("tmux %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	raw("new-session", "-d", "-s", "sit", "-x", "80", "-y", "24", "-e", "GC_SESSION_ID=gc-1", "sleep 600")
	t.Cleanup(func() { _ = exec.Command("tmux", "-S", sock, "kill-server").Run() })
	raw("new-session", "-d", "-s", "seat", "-x", "80", "-y", "24", "-e", "GC_SESSION_ID=gc-2", "sleep 600")
	raw("set-environment", "-t", "=sit", "GC_DRAIN_ACK", "1")

	ctx := context.Background()
	first, firstOut := attach(t, form, sock, "sit", byPath)
	second, _ := attach(t, form, sock, "sit", byPath)
	other, _ := attach(t, form, sock, "seat", byPath)
	for _, srv := range []*City{byPath, byName} {
		clients, err := srv.Clients(ctx, "GC_SESSION_ID", "GC_DRAIN_ACK", "GC_UNSET")
		if err != nil {
			t.Fatalf("Clients: %v", err)
		}
		got := map[string]Client{}
		for _, c := range clients {
			got[c.Terminal] = c
		}
		for term, want := range map[string][2]string{first: {"sit", "gc-1"}, second: {"sit", "gc-1"}, other: {"seat", "gc-2"}} {
			c, ok := got[term]
			if !ok || c.Session != want[0] || c.Meta["GC_SESSION_ID"] != want[1] || c.Meta["GC_UNSET"] != "" {
				t.Errorf("the client on %s reads %+v, %v: want session %s, id %s, and no value for a key no one set", term, c, ok, want[0], want[1])
			}
		}
		if got[first].Meta["GC_DRAIN_ACK"] != "1" || got[other].Meta["GC_DRAIN_ACK"] != "" {
			t.Errorf("the acknowledgement reads %q on the sitting's client and %q on the seat's, want 1 and none",
				got[first].Meta["GC_DRAIN_ACK"], got[other].Meta["GC_DRAIN_ACK"])
		}
	}

	if err := byName.Detach(ctx, first); err != nil {
		t.Fatalf("Detach(%s): %v", first, err)
	}
	if !waitFor(10*time.Second, func() bool { return !slices.Contains(terminals(t, byPath), first) }) {
		t.Fatalf("the detached client is still listed: %v", terminals(t, byPath))
	}
	if left := terminals(t, byPath); !slices.Contains(left, second) || !slices.Contains(left, other) {
		t.Errorf("after the detach the clients are %v, want the sitting's other client and the seat's", left)
	}
	if n := raw("list-sessions", "-f", "#{==:#{session_name},sit}", "-F", "#{session_attached}"); n != "1" {
		t.Errorf("the sitting's session counts %q attached clients after the detach, want 1", n)
	}
	if !waitFor(10*time.Second, func() bool { b, _ := os.ReadFile(firstOut); return strings.Contains(string(b), "[detached") }) {
		b, _ := os.ReadFile(firstOut)
		t.Errorf("the detached client did not show [detached]: %q", b)
	}
	if err := byPath.Detach(ctx, first); err == nil {
		t.Error("a detach of a terminal no client runs on succeeded")
	}
}

// shortDir is a directory whose path leaves room for a socket under it, which
// a unix socket's path bounds at about a hundred bytes.
func shortDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "gctk-tmux-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

// scriptForm is how the host's script(1) runs a command on a pty: util-linux's
// on Linux, BSD's on darwin, nil when neither runs.
func scriptForm() func(cmd string) []string {
	switch {
	case exec.Command("script", "-qec", "true", "/dev/null").Run() == nil:
		return func(cmd string) []string { return []string{"script", "-qec", cmd, "/dev/null"} }
	case exec.Command("script", "-q", "/dev/null", "true").Run() == nil:
		return func(cmd string) []string { return []string{"script", "-q", "/dev/null", "sh", "-c", cmd} }
	}
	return nil
}

// attach runs one tmux client on a pty, attached to session, and returns the
// terminal the server lists it on, and the file its screen goes to. Its input
// is a pipe the test holds open, so no end of file hangs the pty up.
func attach(t *testing.T, form func(string) []string, sock, session string, srv *City) (string, string) {
	t.Helper()
	before := terminals(t, srv)
	out := filepath.Join(t.TempDir(), "screen")
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	argv := form("tmux -S " + sock + " attach-session -t =" + session)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "TMUX=")
	in, keep, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = in, f, f
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = keep.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		_ = in.Close()
		_ = f.Close()
	})
	var term string
	if !waitFor(10*time.Second, func() bool {
		for _, tty := range terminals(t, srv) {
			if !slices.Contains(before, tty) {
				term = tty
				return true
			}
		}
		return false
	}) {
		b, _ := os.ReadFile(out)
		t.Skipf("no client attached under TERM=xterm-256color: %q", b)
	}
	return term, out
}

func terminals(t *testing.T, srv *City) []string {
	t.Helper()
	clients, err := srv.Clients(context.Background())
	if err != nil {
		return nil
	}
	var ttys []string
	for _, c := range clients {
		ttys = append(ttys, c.Terminal)
	}
	return ttys
}

func waitFor(bound time.Duration, cond func() bool) bool {
	deadline := time.Now().Add(bound)
	for !cond() {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(50 * time.Millisecond)
	}
	return true
}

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

// A process outside tmux has no session to reach, and neither does one whose
// TMUX names no socket.
func TestOwnOutsideTmux(t *testing.T) {
	for _, env := range []map[string]string{{}, {"TMUX": "/tmp/tmux-1/default,1,0"}, {"TMUX_PANE": "%1"},
		{"TMUX": ",1,0", "TMUX_PANE": "%1"}} {
		if s, ok := Own(func(k string) string { return env[k] }); ok || s != nil {
			t.Errorf("Own with %v = %v, true; want no session", env, s)
		}
	}
}

// The session reached is the one that holds the pane TMUX_PANE names, on the
// server whose socket TMUX names: its user option is read, set and removed
// there, another session's is left alone, and a second removal succeeds. An
// option set to the empty string reads as held. A read or a write whose context
// is done fails, and the write changes nothing, which the fake copies. A pane
// the server does not hold reads as holding no option, and fails the write with
// tmux's own words.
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
	sock, _, _ := strings.Cut(env["TMUX"], ",")
	err := gone.SetOption(ctx, "@probe", "work")
	if err == nil || !strings.HasPrefix(err.Error(), "tmux set-option on "+sock+": ") {
		t.Errorf("a write to a pane the server does not hold returned %v, want tmux's refusal", err)
	}
}
