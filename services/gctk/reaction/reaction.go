// Package reaction is gctk's first reaction: the run of mol-first-reaction
// that each bead filed into the placement queue, each patrol finding and each
// operator capture gets, which reads the bead once, writes a card on it and
// takes one of five exits (docs/human-engagement.md). It holds the rule of
// which bead may take a first reaction, which `gctk reaction check`, `sling`
// and `sweep` apply the same way, the sweep's candidate rule, which takes a
// bead by the mark its filer wrote, and its deadline, the list of beads filed
// with no mark that `gctk reaction unmarked` prints, and
// `gctk reaction dispose`, each exit's writes in their order and the rules that
// decide them: intake's (docs/steering.md), an emergency's confirmation on the
// default branch, the form each named agent takes its work in, and whether a
// hand-off reaches the named agent. A recommend exit records its
// recommendation through the recommendation domain, whose Accept takes it. It
// asks waits what holds a bead and which runs work it, the arm to arm one, the
// takeaway to write each exit's headline with its release and whether a bead
// carries one, the arm's record and the PR record what a bead carries,
// recommendation whether a bead's dispatch refuses a recommendation, and
// prstatus which beads are human gates, and no domain asks it.
//
// A reaction disposes its subject and never closes it. Each exit orders its
// writes so that the write which dispatches, holds or gates the subject comes
// last, so a re-run of the same call after an exit stopped part way repeats
// its earlier writes harmlessly and finishes it. A subject that arrived held
// carries its hold from the start, so there the check that a re-offered
// reaction runs passes over the headline its own run wrote.
package reaction

import (
	"errors"
	"fmt"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/arm"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gh"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/recommendation"
	"github.com/zookanalytics/gc-toolkit/services/gctk/takeaway"
	waitrecord "github.com/zookanalytics/gc-toolkit/services/gctk/wait/record"
)

// anchorKey is a key the dispose reads and does not write. No domain owns it
// yet. Intake reads the failure a tracker tracks through package failure, which
// owns that key.
var anchorKey = ledger.ReadOnly("anchor_bead", ledger.String,
	"The bead whose PR a bead's work finishes. Intake admits such PR-finishing work to a pool.")

// GateKey is the situation key of the human gate a ruling or a recommend files
// on its subject, one open gate per subject under it.
const GateKey = "first-reaction"

// The exits.
const (
	Actionable = "actionable"
	Recommend  = "recommend"
	Blocked    = "blocked"
	Close      = "close"
	Ruling     = "ruling"
)

// Closer is the pack's validating closer, which re-checks the call and closes
// the subject or asks a person. The close exit hands its subject to it, and a
// wait's close arms it.
const Closer = "mol-validate-close"

// defaultPool is the template of the pool, in the caller's rig, an actionable
// or a close exit routes to when it names none (rigPool names the pool).
const defaultPool = "polecat"

// GitHubWait bounds each GitHub read an emergency's check makes, so a stalled
// connection cannot hold the reaction and its pool slot.
const GitHubWait = 20 * time.Second

// GitHub is what an emergency's check asks of GitHub.
type GitHub interface {
	DefaultBranch(repo string) (string, error)
	HeadChecks(repo, ref string) (*gh.HeadChecks, error)
}

// Reactions is the reaction's verbs over one store: its ledger, the Gas City
// the exits reach, GitHub, the arm, and the caller's rig, which qualifies a
// pool and names the rig a sling runs under.
type Reactions struct {
	Ledger  *ledger.Ledger
	Runtime gascity.Runtime
	GitHub  GitHub
	// Arm arms a bead, as `gctk bead arm` does.
	Arm func(arm.Request) (string, error)
	// Recommend records a recommend exit's recommendation on its subject, as
	// `gctk bead recommend` does: a start of the formula the exit recommends.
	Recommend func(recommendation.RecordRequest) (recommendation.Recorded, error)
	// Takeaway writes a bead's headline, and with a release takes the bead out
	// of play or sends it on, as `gctk bead takeaway` does, and says what
	// landed.
	Takeaway func(takeaway.Request) (string, error)
	// Waits holds a wait on a bead in another rig's store.
	Waits *waitrecord.Writer
	// Rig is the rig the caller runs in, GC_RIG, empty when it names none.
	Rig string
	// DB is the store the caller named, a store's .beads directory, which a
	// remedy names, empty when gc routes the bead to its store.
	DB string
	// Origin reads the origin URL of a rig's checkout.
	Origin func(dir string) (string, error)
	// Now is the clock a note's time is read from.
	Now func() time.Time
	// Log takes each line the exit says as it goes, nil for none.
	Log func(string)

	// proactive is the rig's proactive pool once the roster has named it, so a
	// sweep reads the roster once for all its slings.
	proactive string
}

func (r *Reactions) say(format string, args ...any) {
	if r.Log != nil {
		r.Log(fmt.Sprintf(format, args...))
	}
}

func (r *Reactions) stamp() string {
	return r.now().UTC().Format("2006-01-02T15:04:05Z")
}

// UsageError is a call refused for what it asks, before anything is written.
type UsageError struct{ Msg string }

func (e *UsageError) Error() string { return e.Msg }

func usage(format string, args ...any) error {
	return &UsageError{Msg: fmt.Sprintf(format, args...)}
}

// errNotOpen marks a subject that is not open, to which no exit writes.
var errNotOpen = errors.New("the subject is not open")

// NotOpen reports whether err is a call that wrote nothing because its subject
// is not open.
func NotOpen(err error) bool { return errors.Is(err, errNotOpen) }
