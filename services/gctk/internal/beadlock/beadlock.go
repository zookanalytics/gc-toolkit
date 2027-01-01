// Package beadlock is the lock file each of gctk's per-bead locks takes: the
// dispatch lock (arm), the acceptance lock (recommendation) and the land lock
// (refinery). A lock is one flock(2) on <prefix>-<id>.lock in the directory
// its caller names. The id is a bead's, which names its store by its prefix,
// so one file per id is one per store and bead. The rig's evaluation lock
// (epic) takes it the same way with a rig's name for its id, one file per rig.
//
// Take takes a lock without waiting. While the lock is held, its file names
// its holder: the pid the caller gives and when it took the lock. The kernel
// releases the lock when the process that took it ends, however it ends. Go
// opens the file close-on-exec, so no process the holder starts carries the
// lock. The release removes the file, and a take that locked a file removed
// meanwhile takes the file that replaced it.
package beadlock

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Take takes the lock <prefix>-<id>.lock in dir without waiting, and names
// pid as its holder. It returns the release once it holds the lock, and a nil
// release with the holder the file names when another holder has it. An error
// says the lock could not be taken at all.
func Take(dir, prefix, id string, pid int) (func(), string, error) {
	if dir == "" {
		return nil, "", errors.New("no directory for it was named")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, "", fmt.Errorf("its directory %s could not be made: %w", dir, err)
	}
	path := filepath.Join(dir, prefix+"-"+fileSafe(id)+".lock")
	for {
		f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
		if err != nil {
			return nil, "", fmt.Errorf("%s could not be opened: %w", path, err)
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
			return nil, holder(path), nil
		}
		if err != nil {
			_ = f.Close()
			return nil, "", fmt.Errorf("%s could not be taken: %w", path, err)
		}
		held, herr := f.Stat()
		now, nerr := os.Stat(path)
		if herr == nil && nerr == nil && os.SameFile(held, now) {
			_ = f.Truncate(0)
			_, _ = f.WriteAt([]byte(fmt.Sprintf("pid %d since %s\n", pid, time.Now().UTC().Format(time.RFC3339))), 0)
			return func() {
				_ = os.Remove(path)
				_ = syscall.Flock(fd, syscall.LOCK_UN)
				_ = f.Close()
			}, "", nil
		}
		_ = f.Close()
		if herr != nil {
			return nil, "", fmt.Errorf("%s could not be read: %w", path, herr)
		}
		if nerr != nil && !errors.Is(nerr, fs.ErrNotExist) {
			return nil, "", fmt.Errorf("%s could not be read: %w", path, nerr)
		}
	}
}

// holder is the holder the lock file at path names, or says it names none.
func holder(path string) string {
	raw, err := os.ReadFile(path)
	if s := strings.TrimSpace(string(raw)); err == nil && s != "" {
		return s
	}
	return "a holder that has not named itself yet"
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
