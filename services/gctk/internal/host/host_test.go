package host

import (
	"bytes"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// These tests start real processes, so they pin what host/fake stands in for:
// a process group that ends whole, a start that leads a session of its own
// with its caller's environment, listeners read through lsof, and a start
// inside the capture's sandbox.

// A helper process is this test binary, run again with GCTK_HOST_TEST_HELPER
// set: it sleeps until a signal ends it.
func TestMain(m *testing.M) {
	if os.Getenv("GCTK_HOST_TEST_HELPER") == "sleep" {
		time.Sleep(time.Minute)
		os.Exit(0)
	}
	os.Exit(m.Run())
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

// stat is a process's state as ps names it.
func stat(pid int) string {
	out, _ := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	return strings.TrimSpace(string(out))
}

// environ is a process's environment as Gas City's orphan sweep reads it:
// /proc on Linux, ps on macOS, which reads it for a binary that is not one of
// Apple's.
func environ(pid int) string {
	if b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/environ"); err == nil {
		return strings.ReplaceAll(string(b), "\x00", "\n")
	}
	out, _ := exec.Command("ps", "eww", "-o", "command=", "-p", strconv.Itoa(pid)).Output()
	return strings.ReplaceAll(string(out), " ", "\n")
}

func TestStartInASessionOfItsOwnLeadsAGroupWithTheCallersEnvironment(t *testing.T) {
	for k, v := range map[string]string{"GCTK_HOST_TEST_HELPER": "sleep", "GC_SESSION_ID": "host-test-session",
		"GC_CITY_PATH": "/no/city", "GC_RUNTIME_EPOCH": "7"} {
		t.Setenv(k, v)
	}
	h := Local()
	c, err := h.Start(Spec{Argv: []string{os.Args[0], "-test.run=^$"}, Session: true})
	if err != nil {
		t.Fatal(err)
	}
	pid := c.Pid()
	t.Cleanup(func() { _ = h.SignalGroup(pid, syscall.SIGKILL); c.Wait() })
	if !waitFor(10*time.Second, func() bool { return strings.Contains(environ(pid), "GC_SESSION_ID=") }) {
		t.Fatalf("the process's environment never showed: %q", environ(pid))
	}
	p, ok := h.Proc(pid)
	if !ok || p.Group != pid || p.Parent != os.Getpid() || p.Started == "" || p.Terminal != "" {
		t.Errorf("Proc = %+v, %v: want it leading group %d, this process's child, with a start and no terminal", p, ok, pid)
	}
	if s := stat(pid); !strings.Contains(s, "s") {
		t.Errorf("the process leads no session of its own: stat %q", s)
	}
	if me, _ := h.Proc(os.Getpid()); me.Group == pid {
		t.Error("the process is in its caller's group")
	}
	env := environ(pid)
	for _, kv := range []string{"GC_SESSION_ID=host-test-session", "GC_CITY_PATH=/no/city", "GC_RUNTIME_EPOCH=7"} {
		if !strings.Contains(env, kv) {
			t.Errorf("the process does not carry %s where the orphan sweep reads it", kv)
		}
	}
	if again, _ := h.Proc(pid); again.Started != p.Started {
		t.Errorf("the process's start reads %q, then %q", p.Started, again.Started)
	}

	if err := h.SignalGroup(pid, syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if code := c.Wait(); code != 128+int(syscall.SIGTERM) {
		t.Errorf("Wait = %d, want 143 for a process SIGTERM ended", code)
	}
	if _, ok := h.Proc(pid); ok || !h.GroupGone(pid) {
		t.Errorf("an ended process reads as running (%v), or its group as left (%v)", ok, !h.GroupGone(pid))
	}
}

// Proc names the terminal a process runs on as tty(1) names it there, without
// its /dev/, and a ps column that names none reads as no terminal. script(1)
// runs the process on a pty: util-linux's on Linux, BSD's on darwin.
func TestProcNamesTheTerminalAProcessRunsOn(t *testing.T) {
	for col, want := range map[string]string{"ttys036": "ttys036", "pts/3": "pts/3", "/dev/pts/3": "pts/3", "??": "", "?": "", "-": ""} {
		if got := terminal(col); got != want {
			t.Errorf("terminal(%q) = %q, want %q", col, got, want)
		}
	}

	var form func(inner string) []string
	switch {
	case exec.Command("script", "-qec", "true", "/dev/null").Run() == nil:
		form = func(inner string) []string { return []string{"script", "-qec", "sh -c '" + inner + "'", "/dev/null"} }
	case exec.Command("script", "-q", "/dev/null", "true").Run() == nil:
		form = func(inner string) []string { return []string{"script", "-q", "/dev/null", "sh", "-c", inner} }
	default:
		t.Skip("script(1) does not run here, so no process runs on a pty")
	}
	report := filepath.Join(t.TempDir(), "tty")
	// The report ends tty(1)'s line itself, because the uutils tty that Ubuntu
	// 26.04 ships prints the name with no newline.
	argv := form(`echo "$(tty)" > ` + report + "; echo $$ >> " + report + "; exec sleep 60")
	cmd := exec.Command(argv[0], argv[1:]...)
	// script(1) reads its input from a pipe this test holds open, so no end of
	// file hangs the pty up while the test reads it.
	in, keep, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stdin = in
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var inner int
	t.Cleanup(func() {
		if inner > 0 {
			_ = syscall.Kill(inner, syscall.SIGKILL)
		}
		_ = keep.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		_ = in.Close()
	})
	var lines []string
	if !waitFor(10*time.Second, func() bool {
		raw, _ := os.ReadFile(report)
		lines = strings.Fields(string(raw))
		return len(lines) == 2
	}) {
		t.Fatalf("the process on the pty never reported its terminal and pid: %q", lines)
	}
	inner, err = strconv.Atoi(lines[1])
	if err != nil {
		t.Fatalf("the process on the pty reported pid %q", lines[1])
	}
	if !strings.HasPrefix(lines[0], "/dev/") {
		t.Fatalf("tty(1) on the pty printed %q, not a terminal under /dev", lines[0])
	}
	if p, ok := Local().Proc(inner); !ok || p.Terminal != strings.TrimPrefix(lines[0], "/dev/") {
		t.Errorf("Proc(%d) = %+v, %v: want terminal %s, the one tty(1) printed there", inner, p, ok, strings.TrimPrefix(lines[0], "/dev/"))
	}
}

// A process Start starts gets its output and no other open file of its
// caller's, so an flock its caller holds ends with its caller's file however
// long the process runs. The lock each start of a rig's UI copy holds rests on
// this: the copy's leader, which a start runs, never holds it.
func TestStartPassesTheProcessNoOpenFileButItsOutput(t *testing.T) {
	t.Setenv("GCTK_HOST_TEST_HELPER", "sleep")
	dir := t.TempDir()
	lockPath := filepath.Join(dir, "lock")
	held, err := os.OpenFile(lockPath, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(held.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	out, err := os.Create(filepath.Join(dir, "out"))
	if err != nil {
		t.Fatal(err)
	}
	h := Local()
	c, err := h.Start(Spec{Argv: []string{os.Args[0], "-test.run=^$"}, Out: out, Session: true})
	if err != nil {
		t.Fatal(err)
	}
	pid := c.Pid()
	t.Cleanup(func() { _ = h.SignalGroup(pid, syscall.SIGKILL); c.Wait() })
	_ = out.Close()
	// Closed with no unlock, the lock ends once no open file of it is left.
	if err := held.Close(); err != nil {
		t.Fatal(err)
	}
	other, err := os.OpenFile(lockPath, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = other.Close() }()
	if err := syscall.Flock(int(other.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Errorf("the lock its caller held outlives the caller's file while the process runs: %v", err)
	}
	if _, ok := h.Proc(pid); !ok {
		t.Error("the process ended before the lock was tried, so the test proves nothing")
	}
}

func TestSignalGroupReachesEveryMemberAndAGroupEndsWhole(t *testing.T) {
	h := Local()
	c, err := h.Start(Spec{Argv: []string{"bash", "-c", `sleep 60 & (trap "" TERM; exec sleep 61) & wait`}, Session: true})
	if err != nil {
		t.Fatal(err)
	}
	pid := c.Pid()
	t.Cleanup(func() { _ = h.SignalGroup(pid, syscall.SIGKILL); c.Wait() })
	if !waitFor(10*time.Second, func() bool { return len(h.Members(pid)) == 3 }) {
		t.Fatalf("the group's members are %v, want the shell and its two sleeps", h.Members(pid))
	}
	members := h.Members(pid)
	if !slices.Contains(members, pid) {
		t.Errorf("the members %v leave out the group's leader, %d", members, pid)
	}
	for _, m := range members {
		if p, ok := h.Proc(m); !ok || p.Group != pid || (m != pid && p.Parent != pid) {
			t.Errorf("member %d reads as %+v, %v: want it in group %d, the leader's child", m, p, ok, pid)
		}
	}

	// SIGTERM ends the shell and the sleep that takes it, and leaves the one
	// that ignores it, which is no longer the shell's child.
	if err := h.SignalGroup(pid, syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if code := c.Wait(); code != 128+int(syscall.SIGTERM) {
		t.Errorf("the shell's status = %d, want 143", code)
	}
	if !waitFor(10*time.Second, func() bool { return len(h.Members(pid)) == 1 }) {
		t.Fatalf("after SIGTERM the members are %v, want the one that ignores it", h.Members(pid))
	}
	left := h.Members(pid)[0]
	if p, ok := h.Proc(left); !ok || p.Parent == pid {
		t.Errorf("the member left reads as %+v, %v: want it running, no longer the ended shell's child", p, ok)
	}
	if h.GroupGone(pid) {
		t.Error("the group reads as gone while a member runs")
	}

	if err := h.SignalGroup(pid, syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	if !waitFor(10*time.Second, func() bool { return h.GroupGone(pid) }) {
		t.Fatalf("the group survived SIGKILL: %v", h.Members(pid))
	}
	if m := h.Members(pid); len(m) != 0 {
		t.Errorf("a group that ended lists members %v", m)
	}
	if err := h.SignalGroup(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Errorf("signal 0 to an ended group = %v, want ESRCH", err)
	}
}

// An ended child that no one has reaped is still in the process table, as a
// zombie, and reads as ended.
func TestProcLeavesOutAProcessThatEndedAndWaitsToBeReaped(t *testing.T) {
	h := Local()
	c, err := h.Start(Spec{Argv: []string{"sh", "-c", "exit 3"}})
	if err != nil {
		t.Fatal(err)
	}
	pid := c.Pid()
	if !waitFor(10*time.Second, func() bool { return strings.HasPrefix(stat(pid), "Z") }) {
		t.Fatalf("the child never waited to be reaped: stat %q", stat(pid))
	}
	if p, ok := h.Proc(pid); ok {
		t.Errorf("a zombie reads as running: %+v", p)
	}
	me, _ := h.Proc(os.Getpid())
	if slices.Contains(h.Members(me.Group), pid) {
		t.Errorf("a zombie is among its group's members, %v", h.Members(me.Group))
	}
	if code := c.Wait(); code != 3 {
		t.Errorf("Wait = %d, want 3", code)
	}
}

func TestListenersAreTheProcessesLoopbackReachesOnThePort(t *testing.T) {
	if _, err := exec.LookPath("lsof"); err != nil {
		t.Skip("lsof is not on PATH, and the adapter reads listeners through it")
	}
	h := Local()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	port := l.Addr().(*net.TCPAddr).Port
	if !h.Answers(port) {
		t.Errorf("port %d, which this process listens on, does not answer", port)
	}
	if pids, err := h.Listeners(port); err != nil || !slices.Equal(pids, []int{os.Getpid()}) {
		t.Errorf("Listeners(%d) = %v, %v; want this process alone", port, pids, err)
	}
	free, err := h.FreePort()
	if err != nil {
		t.Fatal(err)
	}
	if pids, err := h.Listeners(free); err != nil || len(pids) != 0 || h.Answers(free) {
		t.Errorf("a free port: Listeners %v, %v, answers %v; want none, no error, and no answer", pids, err, h.Answers(free))
	}

	// A listener on an address loopback does not reach is left out.
	if ip := outsideAddress(); ip != nil {
		o, err := net.Listen("tcp", net.JoinHostPort(ip.String(), "0"))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = o.Close() }()
		op := o.Addr().(*net.TCPAddr).Port
		if pids, err := h.Listeners(op); err != nil || len(pids) != 0 {
			t.Errorf("a listener on %s only: Listeners %v, %v; want it left out", o.Addr(), pids, err)
		}
	}

	for addr, want := range map[string]bool{
		"127.0.0.1:80": true, "*:80": true, "[::1]:80": true, "[::]:80": true, "localhost:80": true,
		"100.64.1.2:80": false, "[fd7a:115c::1]:80": false, "192.168.1.5:80": false,
	} {
		if got := reachedFromLoopback(addr); got != want {
			t.Errorf("reachedFromLoopback(%q) = %v, want %v", addr, got, want)
		}
	}
}

// outsideAddress is an IPv4 address of this machine that is not loopback, or
// nil when it has none.
func outsideAddress() net.IP {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && !n.IP.IsLoopback() {
			return n.IP
		}
	}
	return nil
}

// sandboxStub stands in for demo-engine-lib.sh. Its demo_engine_sandboxed
// logs its port, its directory, PROG, its working directory and the record it
// is named, or unset, then runs the command in the directory, as the real one
// does inside the sandbox.
const sandboxStub = `demo_engine_sandboxed() {
  printf '%s|%s|%s|%s|%s\n' "$1" "$2" "$PROG" "$(pwd -P)" "${DEMO_ENGINE_SANDBOX_RECORD-unset}" > "$SANDBOX_LOG"
  local dir=$2
  shift 2
  cd "$dir" && exec "$@"
}
`

func TestStartInTheSandboxRunsTheCommandThroughTheLibraryFromItsDirectory(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	work, lib, log := filepath.Join(dir, "work"), filepath.Join(dir, "lib.sh"), filepath.Join(dir, "sandbox.log")
	record := filepath.Join(dir, "sandboxed")
	if err := os.Mkdir(work, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lib, []byte(sandboxStub), 0o644); err != nil {
		t.Fatal(err)
	}
	h := Local()
	var out bytes.Buffer
	c, err := h.Start(Spec{
		Argv:    []string{"bash", "-c", `echo "out $PORT $(pwd -P)"; echo err >&2; exit 3`},
		Dir:     work,
		Env:     []string{"PORT=4242", "SANDBOX_LOG=" + log},
		Out:     &out,
		Relay:   true,
		Sandbox: &Sandbox{Lib: lib, Port: 4242, Prog: "gctk host test", Record: record},
	})
	if err != nil {
		t.Fatal(err)
	}
	if code := c.Wait(); code != 3 {
		t.Errorf("Wait = %d, want the command's 3", code)
	}
	<-c.Relayed()
	if got, want := out.String(), "out 4242 "+work+"\nerr\n"; got != want {
		t.Errorf("relayed %q, want %q: the command's output and errors, through the relay", got, want)
	}
	b, _ := os.ReadFile(log)
	if got, want := strings.TrimSpace(string(b)), "4242|"+work+"|gctk host test|"+work+"|"+record; got != want {
		t.Errorf("the sandbox got %q, want %q: the port, the directory, the name its messages start with and the record, from the directory", got, want)
	}
	if c, err := h.Start(Spec{Argv: []string{"true"}, Dir: work, Env: []string{"SANDBOX_LOG=" + log}, Sandbox: &Sandbox{Lib: lib, Port: 4242}}); err != nil {
		t.Fatal(err)
	} else if code := c.Wait(); code != 0 {
		t.Errorf("a sandbox with no record: Wait = %d, want 0", code)
	}
	if b, _ := os.ReadFile(log); !strings.HasSuffix(strings.TrimSpace(string(b)), "|unset") {
		t.Errorf("a sandbox with no record got %q, want no record named", strings.TrimSpace(string(b)))
	}

	if c, err := h.Start(Spec{Argv: []string{"true"}, Dir: work, Sandbox: &Sandbox{Lib: filepath.Join(dir, "none.sh"), Port: 4242}}); err != nil {
		t.Fatal(err)
	} else if code := c.Wait(); code != 126 {
		t.Errorf("a sandbox whose library cannot be read: Wait = %d, want 126", code)
	}
	if _, err := h.Start(Spec{Argv: []string{"true"}, Sandbox: &Sandbox{Lib: lib, Port: 4242}}); err == nil {
		t.Error("a sandboxed start with no directory started")
	}
}

func TestStartGivesStdoutTheStandardOutputAloneRelayedOrNot(t *testing.T) {
	h := Local()
	for _, k := range []struct{ relay, noOut bool }{{true, false}, {false, false}, {true, true}, {false, true}} {
		var out, errs bytes.Buffer
		s := Spec{
			Argv:   []string{"bash", "-c", `echo one; echo err >&2; printf two`},
			Out:    &errs,
			Stdout: &out,
			Relay:  k.relay,
		}
		if k.noOut {
			s.Out = nil
		}
		c, err := h.Start(s)
		if err != nil {
			t.Fatal(err)
		}
		// A relayed process's output is copied once Relayed says so, and any
		// other's once the process has been waited for.
		if k.relay {
			<-c.Relayed()
		} else {
			c.Wait()
		}
		wantErr := "err\n"
		if k.noOut {
			wantErr = ""
		}
		if out.String() != "one\ntwo" || errs.String() != wantErr {
			t.Errorf("relay %v, no Out %v: Stdout got %q and Out %q, want the standard output and the standard error apart", k.relay, k.noOut, out.String(), errs.String())
		}
		c.Wait()
	}
}

// ending is a writer that takes the end of its stream (Ender): it keeps what
// was written into it, and closes ended at End.
type ending struct {
	mu    sync.Mutex
	got   bytes.Buffer
	ended chan struct{}
}

func newEnding() *ending { return &ending{ended: make(chan struct{})} }

func (e *ending) Write(b []byte) (int, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.got.Write(b)
}

func (e *ending) End() { close(e.ended) }

func (e *ending) String() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.got.String()
}

// A relay tells each writer that is an Ender when its own stream ends, once
// all of the stream is in it: Stdout as soon as the process closes its
// standard output and runs on, and Out once the process has ended.
func TestARelayTellsAnEnderWhenItsStreamEnds(t *testing.T) {
	h := Local()
	out, errs := newEnding(), newEnding()
	c, err := h.Start(Spec{
		Argv:    []string{"bash", "-c", `printf 'one\ntwo'; exec 1>&-; echo err >&2; exec sleep 60`},
		Out:     errs,
		Stdout:  out,
		Relay:   true,
		Session: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	pid := c.Pid()
	t.Cleanup(func() { _ = h.SignalGroup(pid, syscall.SIGKILL); c.Wait() })
	select {
	case <-out.ended:
	case <-time.After(10 * time.Second):
		t.Fatal("the standard output's end never reached Stdout")
	}
	if got := out.String(); got != "one\ntwo" {
		t.Errorf("Stdout held %q at its end, want the whole standard output", got)
	}
	if _, ok := h.Proc(pid); !ok {
		t.Fatal("the process had ended, so this shows nothing of a stream that ends before its process")
	}
	select {
	case <-errs.ended:
		t.Fatal("Out was told its stream ended while the process still holds its standard error")
	default:
	}
	if err := h.SignalGroup(pid, syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	c.Wait()
	select {
	case <-c.Relayed():
	case <-time.After(10 * time.Second):
		t.Fatal("the relay did not finish once the process ended")
	}
	select {
	case <-errs.ended:
	default:
		t.Fatal("the relay finished without telling Out its stream ended")
	}
	if got := errs.String(); got != "err\n" {
		t.Errorf("Out held %q, want the standard error", got)
	}
}

// refusing is an ending that refuses every write, as a writer whose file fails
// does.
type refusing struct{ *ending }

func (refusing) Write([]byte) (int, error) { return 0, syscall.EIO }

// A relay whose copy of a stream stops at a write its writer refuses tells
// that writer no end, because the stream did not end there, and still tells
// the process's other stream when it ends.
func TestARelayTellsAWriterThatRefusesAWriteNoEnd(t *testing.T) {
	h := Local()
	out, errs := refusing{newEnding()}, newEnding()
	c, err := h.Start(Spec{
		Argv:   []string{"bash", "-c", `printf one; echo err >&2`},
		Out:    errs,
		Stdout: out,
		Relay:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	c.Wait()
	select {
	case <-c.Relayed():
	case <-time.After(10 * time.Second):
		t.Fatal("the relay did not finish once the process ended")
	}
	select {
	case <-out.ended:
		t.Error("Stdout was told its stream ended, though its copy stopped at the write it refused")
	default:
	}
	select {
	case <-errs.ended:
	default:
		t.Error("Out was not told its stream ended, though all of it was copied in")
	}
}

// Group 1 and below would reach every process the caller may signal, or the
// caller's own group, so no signal goes there.
func TestSignalRefusesWhatNamesNoOneProcessOrGroup(t *testing.T) {
	h := Local()
	for _, pgid := range []int{1, 0, -5} {
		if err := h.SignalGroup(pgid, 0); !errors.Is(err, syscall.EINVAL) {
			t.Errorf("SignalGroup(%d) = %v, want EINVAL", pgid, err)
		}
	}
	for _, pid := range []int{0, -1} {
		if err := h.Signal(pid, 0); !errors.Is(err, syscall.EINVAL) {
			t.Errorf("Signal(%d) = %v, want EINVAL", pid, err)
		}
	}
}
