package refinery

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/beadlock"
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
// The lock is land-<bead>.lock in Locks, the city's
// .gc/runtime/packs/gc-toolkit, where the dispatch locks live too
// (arm.LockDir), taken through beadlock. A land takes it without waiting and
// holds it until its script ends. Its holder is the process that runs the
// land, so the script and what it starts, the push and the rig's push hook
// among them, do not carry it. A SIGKILL sent to that process alone, which it
// cannot pass on, ends it and frees the lock while the script runs on in its
// own session, so a land of the bead started meanwhile runs beside it. The
// killed call's exit, 137, says so at once, and the process table still lists
// the script, leading a process group of its own (gctk refinery land --help
// says how to end it).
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
	release, holder, err := beadlock.Take(l.Locks, "land", bead, l.Host.Pid())
	switch {
	case err != nil:
		return LandResult{Failure: fmt.Errorf("the land lock could not be taken: %w", err)}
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
