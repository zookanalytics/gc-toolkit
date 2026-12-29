package beadlock_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/beadlock"
)

// Two opens of one file in this process conflict as two processes' do, so a
// second Take in the test stands in for another process's. The holder line's
// time is the synctest bubble's clock.

func take(t *testing.T, dir, prefix, id string, pid int) (func(), string) {
	t.Helper()
	release, holder, err := beadlock.Take(dir, prefix, id, pid)
	if err != nil {
		t.Fatalf("Take(%s, %s, %d) = %v", prefix, id, pid, err)
	}
	return release, holder
}

func TestASecondTakeOfAHeldLockGetsItsHolderAndNoLock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "runtime")
		first, _ := take(t, dir, "dispatch", "tk-one", 41)
		if first == nil {
			t.Fatal("the first Take of a free lock got no release")
		}
		path := filepath.Join(dir, "dispatch-tk-one.lock")
		want := "pid 41 since 2000-01-01T00:00:00Z"
		if raw, err := os.ReadFile(path); err != nil || strings.TrimSpace(string(raw)) != want {
			t.Errorf("the lock file names %q (%v), want %q", raw, err, want)
		}

		second, holder := take(t, dir, "dispatch", "tk-one", 42)
		if second != nil || holder != want {
			t.Errorf("a second Take = release %v, holder %q; want no release and the holder %q", second != nil, holder, want)
		}

		first()
		if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("the lock file after its release: %v, want it removed", err)
		}
		third, _ := take(t, dir, "dispatch", "tk-one", 43)
		if third == nil {
			t.Fatal("a Take once the lock was released got no release")
		}
		defer third()
		if raw, _ := os.ReadFile(path); strings.TrimSpace(string(raw)) != "pid 43 since 2000-01-01T00:00:00Z" {
			t.Errorf("the lock file names %q, want its new holder", raw)
		}
	})
}

func TestLocksOfOtherBeadsAndPrefixesAreApart(t *testing.T) {
	dir := t.TempDir()
	held, _ := take(t, dir, "dispatch", "tk-one", 41)
	defer held()
	for _, l := range []struct{ prefix, id string }{{"dispatch", "tk-two"}, {"accept", "tk-one"}} {
		release, holder := take(t, dir, l.prefix, l.id, 42)
		if release == nil {
			t.Errorf("Take(%s, %s) beside dispatch-tk-one = no release, holder %q", l.prefix, l.id, holder)
			continue
		}
		release()
	}
}

func TestAnIDIsReadAsOneFileName(t *testing.T) {
	dir := t.TempDir()
	release, _ := take(t, dir, "land", "../a/b c", 41)
	defer release()
	if _, err := os.Stat(filepath.Join(dir, "land-.._a_b_c.lock")); err != nil {
		t.Errorf("the lock file of id ../a/b c: %v", err)
	}
}

// A file locked by a holder that has not written its line yet names nobody, and
// the holder says so.
func TestAHeldLockWhoseFileNamesNoHolder(t *testing.T) {
	dir := t.TempDir()
	f, err := os.OpenFile(filepath.Join(dir, "accept-tk-one.lock"), os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	release, holder := take(t, dir, "accept", "tk-one", 42)
	if release != nil || holder != "a holder that has not named itself yet" {
		t.Errorf("Take of a lock whose file is empty = release %v, holder %q", release != nil, holder)
	}
}

func TestNoDirectoryOrOneThatCannotBeMadeTakesNothing(t *testing.T) {
	blocked := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocked, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"", filepath.Join(blocked, "runtime")} {
		release, _, err := beadlock.Take(dir, "land", "tk-one", 41)
		if err == nil || release != nil {
			t.Errorf("Take in %q = error %v, release %v; want an error and no lock", dir, err, release != nil)
		}
	}
}
