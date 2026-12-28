package refinery

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/host"
)

// LandScript is the pack's land, which a Land runs from the pack's scripts
// directory: the merge-push step's landing of a prepared head, or its
// publication on the bead's PR.
const LandScript = "refinery-land.sh"

// Land runs a bead's land under the bead's land lock, so no second land of the
// bead starts while one runs. A land can outlive the tool call that starts it,
// when the rig's push runs long or a message reaches the session meanwhile, and
// the refinery session then judges for itself whether the land still runs, so
// the lock answers that question from the land's own state.
//
// The lock is one flock(2) per bead, land-<bead>.lock in Locks, the city's
// .gc/runtime/packs/gc-toolkit, where the dispatch locks live too
// (arm.LockDir). A land takes it without waiting and holds it until its
// script ends, and while it is held the file names its holder: the process
// that runs the land and when it took the lock. The kernel releases the lock
// when its holder ends, however it ends. Go opens the file close-on-exec, so
// the script and what it starts, the push and the rig's push hook among them,
// do not carry it. The release removes the file, and a land that locked a file
// removed meanwhile takes the file that replaced it.
type Land struct {
	// Host is the machine as the process that runs the land sees it.
	Host host.Host
	// Locks is the directory the land locks live in.
	Locks string
	// Scripts is the pack's scripts directory, which holds LandScript.
	Scripts string
}

// LandResult is what one call of Run did. A call that ran the land has its
// status. A call that started nothing has Running, the land of the bead that
// holds the lock, as its file names it, or Failure, why no land could start.
type LandResult struct {
	Status  int
	Running string
	Failure error
}

// relayed are the signals Run passes on to the land, each one that ends a
// process by default and that a terminal, a session's stop or a kill sends.
var relayed = []os.Signal{syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP}

// Run lands the bead: it takes the bead's land lock, then runs LandScript
// --bead <bead> with the process's environment, its standard output going to
// stdout and its standard error to stderr, and returns the script's status as
// a shell reports it. The script leads a process group of its own, and a
// SIGTERM, SIGINT or SIGHUP that reaches this process while the script runs
// goes on to that group, so this process ends, and frees the lock, only once
// the script has ended. While another land of the bead holds the lock, Run
// starts nothing.
func (l *Land) Run(bead string, stdout, stderr io.Writer) LandResult {
	if l.Scripts == "" {
		return LandResult{Failure: fmt.Errorf("no pack scripts directory was named, so %s cannot be run", LandScript)}
	}
	release, holder, err := l.lock(bead)
	switch {
	case err != nil:
		return LandResult{Failure: err}
	case release == nil:
		return LandResult{Running: holder}
	}
	defer release()
	sigs := make(chan os.Signal, len(relayed))
	l.Host.Notify(sigs, relayed...)
	child, err := l.Host.Start(host.Spec{
		Argv:    []string{filepath.Join(l.Scripts, LandScript), "--bead", bead},
		Out:     stderr,
		Stdout:  stdout,
		Session: true,
	})
	if err != nil {
		return LandResult{Failure: fmt.Errorf("%s did not start: %w", LandScript, err)}
	}
	ended := make(chan int, 1)
	go func() { ended <- child.Wait() }()
	for {
		select {
		case status := <-ended:
			return LandResult{Status: status}
		case sig := <-sigs:
			if s, ok := sig.(syscall.Signal); ok {
				_ = l.Host.SignalGroup(child.Pid(), s)
			}
		}
	}
}

// lock takes the bead's land lock without waiting. It returns the release
// once it holds the lock, and a nil release with the holder's description when
// another land holds it. An error says the lock could not be taken at all.
func (l *Land) lock(bead string) (func(), string, error) {
	if l.Locks == "" {
		return nil, "", errors.New("no directory for the land locks was named, so no lock can be taken")
	}
	if err := os.MkdirAll(l.Locks, 0o755); err != nil {
		return nil, "", fmt.Errorf("the land locks' directory %s could not be made: %w", l.Locks, err)
	}
	path := filepath.Join(l.Locks, "land-"+fileSafe(bead)+".lock")
	for {
		f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
		if err != nil {
			return nil, "", fmt.Errorf("the land lock %s could not be opened: %w", path, err)
		}
		fd := int(f.Fd())
		for {
			err = syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB)
			if !errors.Is(err, syscall.EINTR) {
				break
			}
		}
		if errors.Is(err, syscall.EWOULDBLOCK) {
			_ = f.Close()
			return nil, lockHolder(path), nil
		}
		if err != nil {
			_ = f.Close()
			return nil, "", fmt.Errorf("the land lock %s could not be taken: %w", path, err)
		}
		held, herr := f.Stat()
		now, nerr := os.Stat(path)
		if herr == nil && nerr == nil && os.SameFile(held, now) {
			_ = f.Truncate(0)
			_, _ = f.WriteAt([]byte(fmt.Sprintf("pid %d since %s\n", l.Host.Pid(), time.Now().UTC().Format(time.RFC3339))), 0)
			return func() {
				_ = os.Remove(path)
				_ = syscall.Flock(fd, syscall.LOCK_UN)
				_ = f.Close()
			}, "", nil
		}
		_ = f.Close()
		if herr != nil {
			return nil, "", fmt.Errorf("the land lock %s could not be read: %w", path, herr)
		}
		if nerr != nil && !errors.Is(nerr, fs.ErrNotExist) {
			return nil, "", fmt.Errorf("the land lock %s could not be read: %w", path, nerr)
		}
	}
}

// lockHolder describes the holder the lock file names, or says it names none.
func lockHolder(path string) string {
	raw, err := os.ReadFile(path)
	if s := strings.TrimSpace(string(raw)); err == nil && s != "" {
		return s
	}
	return "a land that has not named itself yet"
}

// fileSafe is id with each byte outside A-Za-z0-9._- read as _.
func fileSafe(id string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			return r
		}
		return '_'
	}, id)
}
