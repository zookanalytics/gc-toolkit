// Package failure is the tracker of a failure already red on a base branch:
// the key that names the failure, the one bead per key that tracks it, and the
// filing of that bead, armed in its create to go to be fixed. Its verbs are
// gctk failure key, find and file. The callers that look a tracker up and file
// it are the ones docs/authority-map.md names for filing one.
//
// The key names the failure, never its wording, so two gates that meet one red
// reach one key (Keys). The tracker carries the key as its stamp, written in the
// create that files it, and a lookup matches that stamp exactly and nothing
// else, so a fixer who retitles the tracker to name the fix does not hide it. A
// title is never read. A key is a substring of titles that name other failures,
// as TestFoo is of a TestFooBar tracker's title, and of titles that merely
// mention it, so a title match can take an unrelated bug for the tracker. A bug
// that carries no stamp is no key's tracker.
//
// A failure red on a base branch is work to fix, so no person places its
// tracker first (docs/steering.md, the intake rule). The tracker a filing files
// carries its arm from that create (package arm), so the deferred-dispatch
// order sends it to its rig's default sling target, on that agent's default
// formula, tries again after a sling that fails, and asks a person once its
// attempts reach their cap. A filing stopped after its create leaves the
// tracker armed, since the create was its last write.
package failure

import (
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// stamp is the failure's key on the bead that tracks it.
var stamp = ledger.Declare("failure_key", ledger.String,
	"The failure a tracker tracks, its key as gctk failure key derives it. gctk failure file writes it in the "+
		"create that files the tracker, and gctk failure find matches it exactly, over the live statuses and then "+
		"over closed beads, never a title, so a retitle or a fold leaves the tracker found. Never cleared. A "+
		"first reaction's intake admits a bead that carries it to a pool, because a failure on a base branch is work "+
		"to fix, and gctk actions track reads the closed trackers of a workflow's key. A bead without it is no "+
		"tracker.")

// Stamp is the stamp's reading face, for a domain that asks which failure a bead
// tracks.
var Stamp = stamp.View()
