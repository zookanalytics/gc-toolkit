package arm

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/beadlock"
)

// The dispatch lock: one lock per armed bead, dispatch-<bead>.lock in Locks,
// the city's .gc/runtime/packs/gc-toolkit, taken through beadlock. It is held
// by gctk bead arm, gctk bead disarm, each step the start takes on the bead, a
// hold for placement (package hold, through Locked) and a wait on other work
// (package wait, through Locked), so no arm, disarm, hold or wait lands while a
// start sends the bead, and no two starts send it.

// lockWait is how long arm and disarm wait for a start that holds the bead's
// lock to finish. A start holds it for one sling, and its allowance is the
// same time.
const lockWait = slingAllowance

// lockPoll is how often a waiting call tries the lock again.
const lockPoll = 200 * time.Millisecond

// lockWaiting takes the bead's lock, waiting while another call holds it, and
// returns its release. A lock still held once the wait has passed is an error
// that names its holder, and the call writes nothing.
func (a *Arms) lockWaiting(id string) (func(), error) {
	wait := a.Wait
	if wait == 0 {
		wait = lockWait
	}
	release, holder, err := a.takeLock(id, wait)
	switch {
	case err != nil:
		return nil, err
	case release == nil:
		return nil, fmt.Errorf("%s's dispatch lock is held by %s, so a start is sending it; nothing was written, and the call can run again once it finishes", id, holder)
	}
	return release, nil
}

// Locked runs act while it holds the bead's dispatch lock, taken as arm and
// disarm take it, so no start sends the bead while act reads and writes it. A
// lock still held once the wait has passed is an error that names its holder,
// and act does not run.
func (a *Arms) Locked(id string, act func() error) error {
	release, err := a.lockWaiting(strings.TrimSpace(id))
	if err != nil {
		return err
	}
	defer release()
	return act()
}

// takeLock takes the bead's lock, trying again for up to wait while another
// call holds it. It returns the release once it holds the lock, and a nil
// release with the holder's description when the lock is still held at the end
// of wait. An error says the lock could not be taken at all.
func (a *Arms) takeLock(id string, wait time.Duration) (func(), string, error) {
	deadline := time.Now().Add(wait)
	for {
		release, holder, err := beadlock.Take(a.Locks, "dispatch", id, os.Getpid())
		if err != nil {
			return nil, "", fmt.Errorf("the dispatch lock could not be taken, so nothing was written: %w", err)
		}
		if release != nil || !time.Now().Before(deadline) {
			return release, holder, nil
		}
		time.Sleep(lockPoll)
	}
}
