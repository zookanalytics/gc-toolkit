package refinery

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"testing/synctest"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/host"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/host/fake"
)

// A land's rules run on host/fake, inside a synctest bubble: each process is a
// goroutine running the program the fixture names for what was started. The
// lock is a real flock(2) on a file under the test's directory, and two opens
// of one file in this process conflict as two processes' do. What only real
// processes show, a lock the kernel frees when its holder is killed, is
// tested at the command, in internal/cli.

// landFixture is a lock directory, a scripts directory and a fake machine
// whose programs are:
//   - the verb, `gctk refinery land <bead>`, which runs Land.Run on the process
//     that runs it, with the outputs it was started with, as a real process
//     hands its own to the land, records what the run did, and exits with the
//     land's status, 3 when another land of the bead runs, or 1 when nothing
//     could start;
//   - the land, `<scripts>/refinery-land.sh --bead <bead>`, which writes a line
//     to its standard output and one to its standard error, then runs until the
//     test sends the code it returns on the bead's channel. A land of a bead in
//     catching catches SIGTERM and records it, and runs on.
type landFixture struct {
	m       *fake.Machine
	dir     string
	locks   string
	scripts string

	mu       sync.Mutex
	finish   map[string]chan int
	catching map[string]bool
	caught   map[string]int
	results  map[int]LandResult
}

func landTest(t *testing.T, body func(t *testing.T, f *landFixture)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		dir := t.TempDir()
		f := &landFixture{m: fake.New(), dir: dir, locks: filepath.Join(dir, "runtime"), scripts: filepath.Join(dir, "scripts"),
			finish: map[string]chan int{}, catching: map[string]bool{}, caught: map[string]int{}, results: map[int]LandResult{}}
		f.m.Programs = f.program
		t.Cleanup(f.m.Halt)
		body(t, f)
	})
}

func (f *landFixture) program(s host.Spec) fake.Program {
	a := s.Argv
	switch {
	case len(a) == 4 && a[0] == "gctk" && a[1] == "refinery" && a[2] == "land":
		return func(p *fake.Process) int {
			res := (&Land{Host: p, Locks: f.locks, Scripts: f.scripts}).Run(a[3], s.Stdout, s.Out)
			f.mu.Lock()
			f.results[p.Pid()] = res
			f.mu.Unlock()
			switch {
			case res.Failure != nil:
				return 1
			case res.Running != "":
				return 3
			}
			return res.Status
		}
	case len(a) == 3 && a[0] == filepath.Join(f.scripts, LandScript) && a[1] == "--bead":
		bead := a[2]
		return func(p *fake.Process) int {
			fmt.Fprintf(p.Stdout(), "landing %s\n", bead)
			fmt.Fprintf(p.Out(), "the push of %s goes on\n", bead)
			f.mu.Lock()
			finish, catching := f.ends(bead), f.catching[bead]
			f.mu.Unlock()
			term := make(chan os.Signal, 1)
			if catching {
				p.Notify(term, syscall.SIGTERM)
			}
			for {
				select {
				case code := <-finish:
					return code
				case <-term:
					f.mu.Lock()
					f.caught[bead]++
					f.mu.Unlock()
				case <-p.Done():
					return 0
				}
			}
		}
	}
	return nil
}

// ends is the channel the land of bead returns its code from. The caller holds
// f.mu.
func (f *landFixture) ends(bead string) chan int {
	if f.finish[bead] == nil {
		f.finish[bead] = make(chan int, 1)
	}
	return f.finish[bead]
}

// verb starts `gctk refinery land <bead>` as a process of its own, a child of
// the test's, with its output in buffers, and waits until every process the
// bubble runs is blocked.
func (f *landFixture) verb(t *testing.T, bead string) (host.Child, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	c, err := f.m.Caller().Start(host.Spec{Argv: []string{"gctk", "refinery", "land", bead}, Out: &stderr, Stdout: &stdout})
	if err != nil {
		t.Fatal(err)
	}
	synctest.Wait()
	return c, &stdout, &stderr
}

// end has the running land of bead return code.
func (f *landFixture) end(bead string, code int) {
	f.mu.Lock()
	finish := f.ends(bead)
	f.mu.Unlock()
	finish <- code
	synctest.Wait()
}

func (f *landFixture) result(pid int) LandResult {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.results[pid]
}

// lands lists the lands the machine started, by the bead each names.
func (f *landFixture) lands() []string {
	var beads []string
	for _, s := range f.m.Starts() {
		if a := s.Spec.Argv; len(a) == 3 && strings.HasSuffix(a[0], "/"+LandScript) {
			beads = append(beads, a[2])
		}
	}
	return beads
}

// landOf is the pid of the land the verb with pid started.
func (f *landFixture) landOf(t *testing.T, verb int) int {
	t.Helper()
	for _, s := range f.m.Starts() {
		if s.Parent == verb && strings.HasSuffix(s.Spec.Argv[0], "/"+LandScript) {
			return s.Pid
		}
	}
	t.Fatalf("process %d started no land: %+v", verb, f.m.Starts())
	return 0
}

func (f *landFixture) lockFile(bead string) string {
	return filepath.Join(f.locks, "land-"+bead+".lock")
}

func TestASecondLandOfABeadStartsNothingWhileTheFirstRuns(t *testing.T) {
	landTest(t, func(t *testing.T, f *landFixture) {
		first, out, errOut := f.verb(t, "tk-one")
		land := f.landOf(t, first.Pid())
		holder, err := os.ReadFile(f.lockFile("tk-one"))
		if err != nil {
			t.Fatalf("the first land's lock file: %v", err)
		}
		want := fmt.Sprintf("pid %d since 2000-01-01T00:00:00Z", first.Pid())
		if strings.TrimSpace(string(holder)) != want {
			t.Errorf("the lock file names %q, want %q", holder, want)
		}

		second, _, _ := f.verb(t, "tk-one")
		if code := second.Wait(); code != 3 {
			t.Errorf("the second land exited %d, want 3", code)
		}
		res := f.result(second.Pid())
		if res.Running != want || res.Failure != nil {
			t.Errorf("the second land = %+v, want it to name the running land, %q", res, want)
		}
		if got := f.lands(); len(got) != 1 {
			t.Errorf("the lands started = %v, want the first one alone", got)
		}
		if p, ok := f.m.Caller().Proc(land); !ok || p.Group != land {
			t.Errorf("the first land = %+v, %v: want it running, leading a group of its own", p, ok)
		}
		for _, e := range f.m.Ends() {
			if e.Pid == land || e.Pid == first.Pid() {
				t.Errorf("process %d ended (%+v) while the first land ran", e.Pid, e)
			}
		}

		f.end("tk-one", 4)
		if code := first.Wait(); code != 4 {
			t.Errorf("the first land's verb exited %d, want the land's own 4", code)
		}
		if got := f.result(first.Pid()); got.Status != 4 || got.Running != "" || got.Failure != nil {
			t.Errorf("the first land = %+v, want status 4", got)
		}
		if out.String() != "landing tk-one\n" || errOut.String() != "the push of tk-one goes on\n" {
			t.Errorf("the land's output came through as stdout %q, stderr %q", out, errOut)
		}
		if _, err := os.Stat(f.lockFile("tk-one")); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("the lock file after the land: %v, want it removed", err)
		}

		third, _, _ := f.verb(t, "tk-one")
		f.end("tk-one", 0)
		if code := third.Wait(); code != 0 {
			t.Errorf("a land once the first had ended exited %d, want 0", code)
		}
		if got := f.lands(); len(got) != 2 {
			t.Errorf("the lands started = %v, want the first and the third", got)
		}
	})
}

func TestALandKilledPartwayFreesItsBeadForTheNext(t *testing.T) {
	landTest(t, func(t *testing.T, f *landFixture) {
		first, _, _ := f.verb(t, "tk-one")
		if err := f.m.Caller().Signal(f.landOf(t, first.Pid()), syscall.SIGKILL); err != nil {
			t.Fatal(err)
		}
		if code := first.Wait(); code != 128+int(syscall.SIGKILL) {
			t.Errorf("the verb of a land killed partway exited %d, want %d", code, 128+int(syscall.SIGKILL))
		}
		next, _, _ := f.verb(t, "tk-one")
		if got := f.lands(); len(got) != 2 {
			t.Errorf("the lands started = %v, want the killed one and the next", got)
		}
		f.end("tk-one", 0)
		if code := next.Wait(); code != 0 {
			t.Errorf("the next land exited %d, want 0", code)
		}
	})
}

func TestLandsOfTwoBeadsRunSideBySide(t *testing.T) {
	landTest(t, func(t *testing.T, f *landFixture) {
		one, _, _ := f.verb(t, "tk-one")
		two, _, _ := f.verb(t, "tk-two")
		if got := f.lands(); strings.Join(got, ",") != "tk-one,tk-two" {
			t.Errorf("the lands started = %v, want one of each bead", got)
		}
		f.end("tk-two", 6)
		f.end("tk-one", 0)
		if a, b := one.Wait(), two.Wait(); a != 0 || b != 6 {
			t.Errorf("the lands exited %d and %d, want 0 and 6", a, b)
		}
	})
}

func TestASignalToTheVerbGoesToItsLandAndTheLockHoldsUntilTheLandEnds(t *testing.T) {
	landTest(t, func(t *testing.T, f *landFixture) {
		f.catching["tk-one"] = true
		first, _, _ := f.verb(t, "tk-one")
		land := f.landOf(t, first.Pid())
		if err := f.m.Caller().Signal(first.Pid(), syscall.SIGTERM); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		f.mu.Lock()
		caught := f.caught["tk-one"]
		f.mu.Unlock()
		if caught != 1 {
			t.Errorf("the land caught %d SIGTERMs, want the one sent to its verb", caught)
		}
		if _, ok := f.m.Caller().Proc(first.Pid()); !ok {
			t.Fatal("the verb ended on SIGTERM while its land ran")
		}

		second, _, _ := f.verb(t, "tk-one")
		if code := second.Wait(); code != 3 {
			t.Errorf("a land while the signalled one still ran exited %d, want 3", code)
		}

		f.end("tk-one", 128+int(syscall.SIGTERM))
		if code := first.Wait(); code != 128+int(syscall.SIGTERM) {
			t.Errorf("the signalled verb exited %d, want its land's %d", code, 128+int(syscall.SIGTERM))
		}
		if _, ok := f.m.Caller().Proc(land); ok {
			t.Error("the land still runs after its verb ended")
		}
		third, _, _ := f.verb(t, "tk-one")
		f.end("tk-one", 0)
		if code := third.Wait(); code != 0 {
			t.Errorf("a land once the signalled one ended exited %d, want 0", code)
		}
	})
}

func TestALandThatDoesNotStartStartsNothingAndFreesTheLock(t *testing.T) {
	landTest(t, func(t *testing.T, f *landFixture) {
		programs := f.m.Programs
		f.m.Programs = func(s host.Spec) fake.Program {
			if strings.HasSuffix(s.Argv[0], "/"+LandScript) {
				return nil
			}
			return programs(s)
		}
		v, _, _ := f.verb(t, "tk-one")
		if code := v.Wait(); code != 1 {
			t.Errorf("a land whose script did not start exited %d, want 1", code)
		}
		var nf *exec.Error
		if res := f.result(v.Pid()); !errors.As(res.Failure, &nf) || !strings.Contains(res.Failure.Error(), LandScript+" did not start") {
			t.Errorf("the land = %+v, want the start's failure", res)
		}
		if _, err := os.Stat(f.lockFile("tk-one")); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("the lock file after a land that did not start: %v, want it removed", err)
		}

		f.m.Programs = programs
		next, _, _ := f.verb(t, "tk-one")
		f.end("tk-one", 0)
		if code := next.Wait(); code != 0 {
			t.Errorf("the next land exited %d, want 0", code)
		}
	})
}

func TestALandWithNoScriptsOrLockDirectoryStartsNothing(t *testing.T) {
	landTest(t, func(t *testing.T, f *landFixture) {
		blocked := filepath.Join(f.dir, "file")
		if err := os.WriteFile(blocked, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		for _, l := range []*Land{
			{Host: f.m.Caller(), Locks: f.locks},
			{Host: f.m.Caller(), Scripts: f.scripts},
			{Host: f.m.Caller(), Locks: filepath.Join(blocked, "runtime"), Scripts: f.scripts},
		} {
			res := l.Run("tk-one", &bytes.Buffer{}, &bytes.Buffer{})
			if res.Failure == nil || res.Running != "" {
				t.Errorf("a land with scripts %q and locks %q = %+v, want a failure", l.Scripts, l.Locks, res)
			}
		}
		if got := f.m.Starts(); len(got) != 0 {
			t.Errorf("the machine started %+v, want nothing", got)
		}
	})
}
