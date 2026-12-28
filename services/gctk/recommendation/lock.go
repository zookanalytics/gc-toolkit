package recommendation

import (
	"errors"
	"fmt"
	"os"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/beadlock"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
)

// The acceptance lock: one lock per bead, accept-<bead>.lock in the city's
// .gc/runtime/packs/gc-toolkit, where the dispatch locks live too
// (arm.LockDir), taken through beadlock. It is held from an Accept's live read
// of the bead to its last write, so one Accept's search, sling and record never
// interleave with another's, and an acceptance is dispatched once even after
// the work it sent has finished (docs/warrants.md, "Accept's lock"). A
// placement (gctk bead place), a first reaction's exit and gctk bead recommend
// hold the same lock from their own live read to their last write, so an exit
// and a placement never both send a bead on, and no recommendation lands
// between an Accept's read and its clear.

// errLockDir is the error of a lock that cannot be taken at all: no city root
// names its directory, or the file cannot be made.
var errLockDir = errors.New("no acceptance lock can be taken")

// acceptLock takes the bead's acceptance lock without waiting, as LockBead
// does.
func (r *Recommendations) acceptLock(bead string) (func(), string, error) {
	return LockBead(r.Runtime, bead)
}

// LockBead takes the bead's acceptance lock without waiting. It returns the
// release once it holds the lock, and a nil release with the holder's
// description when an Accept, a placement, gctk bead recommend or a first
// reaction's exit holds it. An error that is errLockDir says no lock could be
// taken.
func LockBead(rt gascity.Runtime, bead string) (func(), string, error) {
	dir, err := arm.LockDir(rt)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", errLockDir, err)
	}
	release, holder, err := beadlock.Take(dir, "accept", bead, os.Getpid())
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", errLockDir, err)
	}
	return release, holder, nil
}
