package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// A land's lock is the kernel's, so these tests run `gctk refinery land` as
// processes of their own: this test binary run again as the gctk command
// (TestMain), in a scratch city, with a stub refinery-land.sh in the scripts
// directory GCTK_SCRIPTS_DIR names. Each stub writes its pid to
// <token>.started and its bead to its standard output, then runs until the
// test writes the code it exits with to <token>.release. The rules the lock
// decides are tested on the host fake, in package refinery.

const landStub = `#!/usr/bin/env bash
[ "${1:-}" = --bead ] || exit 2
echo "$$" > "$STUB_DIR/$STUB_TOKEN.started"
echo "landing $2"
while [ ! -s "$STUB_DIR/$STUB_TOKEN.release" ]; do sleep 0.05; done
exit "$(cat "$STUB_DIR/$STUB_TOKEN.release")"
`

type landCity struct {
	dir   string
	locks string
}

func newLandCity(t *testing.T) *landCity {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	city, scripts := filepath.Join(dir, "city"), filepath.Join(dir, "scripts")
	for _, d := range []string{filepath.Join(city, ".gc"), scripts} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(scripts, "refinery-land.sh"), []byte(landStub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GC_CITY_PATH", city)
	t.Setenv("GCTK_SCRIPTS_DIR", scripts)
	t.Setenv("STUB_DIR", dir)
	return &landCity{dir: dir, locks: filepath.Join(city, ".gc", "runtime", "packs", "gc-toolkit")}
}

// land is `gctk refinery land <bead>` as a process of its own, whose stub
// takes the token. With quiet its output goes nowhere, so nothing waits on a
// stub that outlives it.
func (c *landCity) land(token, bead string, quiet bool) (*exec.Cmd, *bytes.Buffer, *bytes.Buffer) {
	cmd := exec.Command(os.Args[0], "refinery", "land", bead)
	cmd.Env = append(os.Environ(), "GCTK_CLI_TEST_RUN=1", "STUB_TOKEN="+token)
	var stdout, stderr bytes.Buffer
	if !quiet {
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
	}
	return cmd, &stdout, &stderr
}

// started waits for the stub of token to start, and returns its pid. The stub
// leads a process group of its own, which can outlive the land that ran it, so
// the test's end stops that group.
func (c *landCity) started(t *testing.T, token string) int {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for {
		raw, err := os.ReadFile(filepath.Join(c.dir, token+".started"))
		if pid, perr := strconv.Atoi(strings.TrimSpace(string(raw))); err == nil && perr == nil && pid > 1 {
			t.Cleanup(func() { _ = syscall.Kill(-pid, syscall.SIGKILL) })
			return pid
		}
		if time.Now().After(deadline) {
			t.Fatalf("the land of %s never started", token)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// refused runs cmd, a land that should start nothing, and returns its exit
// code. A land that took no lock runs its stub until the test releases it, so
// one still running after a while fails the test, and the test stops it and
// its stub.
func (c *landCity) refused(t *testing.T, token string, cmd *exec.Cmd) int {
	t.Helper()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return exitCode(err)
	case <-time.After(20 * time.Second):
		_ = cmd.Process.Kill()
		raw, _ := os.ReadFile(filepath.Join(c.dir, token+".started"))
		if pid, err := strconv.Atoi(strings.TrimSpace(string(raw))); err == nil && pid > 1 {
			_ = syscall.Kill(-pid, syscall.SIGKILL)
		}
		t.Fatalf("the land of %s still ran after 20s, where a refused land ends at once (stopped: %v)", token, <-done)
		return 0
	}
}

// release has the stub of token exit with code.
func (c *landCity) release(t *testing.T, token string, code int) {
	t.Helper()
	tmp := filepath.Join(c.dir, token+".release.tmp")
	if err := os.WriteFile(tmp, []byte(strconv.Itoa(code)+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, filepath.Join(c.dir, token+".release")); err != nil {
		t.Fatal(err)
	}
}

func exitCode(err error) int {
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	if err != nil {
		return -1
	}
	return 0
}

func TestRefineryLandRefusesASecondLandOfABeadWhileTheFirstRuns(t *testing.T) {
	c := newLandCity(t)

	first, out, errOut := c.land("first", "tk-one", false)
	if err := first.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = first.Process.Kill(); _ = first.Wait() })
	stub := c.started(t, "first")
	if _, err := os.Stat(filepath.Join(c.locks, "land-tk-one.lock")); err != nil {
		t.Errorf("the first land's lock file: %v", err)
	}

	second, _, secondErr := c.land("second", "tk-one", false)
	if code := c.refused(t, "second", second); code != 3 {
		t.Errorf("the second land of tk-one exited %d, want 3; stderr: %s", code, secondErr)
	}
	if want := fmt.Sprintf("pid %d since ", first.Process.Pid); !strings.Contains(secondErr.String(), want) ||
		!strings.Contains(secondErr.String(), "wait for it to end, take its exit as this call's, and start no other land of tk-one while it runs") {
		t.Errorf("the refusal says %q, want it to name the running land (%q), to say to wait for it and go on by its exit, and to start no land beside it", secondErr, want)
	}
	if _, err := os.Stat(filepath.Join(c.dir, "second.started")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the refused land started refinery-land.sh: %v", err)
	}
	if err := syscall.Kill(stub, 0); err != nil || first.ProcessState != nil {
		t.Errorf("the first land stopped when the second was refused: %v", err)
	}

	other, _, _ := c.land("other", "tk-two", false)
	if err := other.Start(); err != nil {
		t.Fatal(err)
	}
	c.started(t, "other")
	c.release(t, "other", 0)
	if code := exitCode(other.Wait()); code != 0 {
		t.Errorf("a land of another bead beside the first exited %d, want 0", code)
	}

	c.release(t, "first", 4)
	if code := exitCode(first.Wait()); code != 4 {
		t.Errorf("the first land exited %d, want its refinery-land.sh's 4; stderr: %s", code, errOut)
	}
	if out.String() != "landing tk-one\n" {
		t.Errorf("the first land's standard output = %q, want its refinery-land.sh's", out)
	}
	if _, err := os.Stat(filepath.Join(c.locks, "land-tk-one.lock")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the lock file once the first land ended: %v, want it removed", err)
	}
}

// A SIGKILL sent to the verb alone ends it and frees the lock, while its land
// runs on, leading a process group of its own: the exception Land's doc names.
// A land of the bead started then runs beside it.
func TestRefineryLandKilledAloneFreesTheLockWhileItsLandRunsOn(t *testing.T) {
	c := newLandCity(t)

	killed, _, _ := c.land("killed", "tk-one", true)
	if err := killed.Start(); err != nil {
		t.Fatal(err)
	}
	stub := c.started(t, "killed")
	if err := killed.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = killed.Wait()
	if err := syscall.Kill(stub, 0); err != nil {
		t.Fatalf("the land of the killed verb ended with it (%v), where it runs on in its own session", err)
	}
	if pgid, err := syscall.Getpgid(stub); err != nil || pgid != stub {
		t.Errorf("the land that runs on is in group %d (%v), want a group of its own, %d", pgid, err, stub)
	}

	next, _, nextErr := c.land("next", "tk-one", false)
	if err := next.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = next.Process.Kill(); _ = next.Wait() })
	c.started(t, "next")
	if err := syscall.Kill(stub, 0); err != nil {
		t.Errorf("the killed verb's land ended when the next land started (%v), where the two run side by side", err)
	}
	c.release(t, "next", 0)
	if code := exitCode(next.Wait()); code != 0 {
		t.Errorf("a land once the verb holding the lock was killed exited %d, want 0; stderr: %s", code, nextErr)
	}
}

func TestRefineryLandWithNoScriptsDirectoryStartsNothing(t *testing.T) {
	c := newLandCity(t)
	t.Setenv("GCTK_SCRIPTS_DIR", "")
	cmd, _, stderr := c.land("none", "tk-one", false)
	if code := exitCode(cmd.Run()); code != 1 || !strings.Contains(stderr.String(), "nothing started") {
		t.Errorf("a land with no scripts directory exited %d with %q, want 1, nothing started", code, stderr)
	}
}
