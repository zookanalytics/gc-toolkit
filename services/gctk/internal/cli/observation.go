package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/observation"
)

// gctk observation naming is the feedback miner's read of the observations
// already recorded (docs/gctk-architecture.md, "The surface"), through the
// observation package.

const observationNamingLong = `The observations already recorded anywhere in the city that name a term: the
HQ's store and the store of each rig gc rig list --json lists, each read once,
live and closed. An observation names a term when its title, description,
notes, obs.provenance or obs.category holds it, compared without case. The
feedback miner asks it, before it files a post's point, with each id the post
names and a phrase of its point, because a self-report of that point can be
keyed on a bead, such as a sitting's conversation or a finding's rework, rather
than on the post, and can sit in another rig's store.

It prints a line for each observation that names a term, grouped by term in
the order given: the term, the observation's id, its obs.provenance, its
obs.category and its title, separated by tabs. A store whose observations did
not read is named on stderr, and the other stores are still read.

exit: 0 every store read
      1 usage
      2 the rig list did not read, so no store was read
      3 a store did not read, as stderr names; the lines printed are the other stores'`

// observationCity is the city the read reaches, which a test replaces.
var observationCity = func() observation.City { return gascity.New() }

// observationOpen opens each store the read reaches, which a test replaces.
var observationOpen ledger.Opener = ledger.OpenStore

func newObservationCmd(stdout, stderr io.Writer) *cobra.Command {
	return group("observation", "the feedback-learning loop's observations", "The feedback-learning loop's observation beads (docs/feedback-learning.md).",
		newObservationNamingCmd(stdout, stderr))
}

func newObservationNamingCmd(stdout, stderr io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:         "naming <term>...",
		Short:       "the observations recorded in any of the city's stores that name a term, such as a post's id or a bead it names",
		Long:        observationNamingLong,
		Args:        cobra.MinimumNArgs(1),
		Annotations: map[string]string{usageExitKey: "1"},
		RunE: func(_ *cobra.Command, args []string) error {
			for _, t := range args {
				if strings.TrimSpace(t) == "" {
					return fmt.Errorf("a term is empty")
				}
			}
			return exit(observationNaming(args, stdout, stderr))
		},
	}
}

func observationNaming(terms []string, stdout, stderr io.Writer) int {
	ctx, release := stopOnSignal()
	res, err := (&observation.Naming{City: observationCity(), Open: observationOpen}).Read(ctx, terms)
	if sig := release(); sig != 0 {
		return 128 + int(sig)
	}
	if err != nil {
		fmt.Fprintf(stderr, "gctk observation naming: the rig list did not read, so no store was read: %v\n", err)
		return 2
	}
	for _, h := range res.Hits {
		fmt.Fprintf(stdout, "%s\t%s\t%s\t%s\t%s\n", h.Term, h.ID, h.Provenance, h.Category, oneLine(h.Title))
	}
	for _, u := range res.Unread {
		fmt.Fprintf(stderr, "gctk observation naming: the observations of %s did not read, so their self-reports are not searched: %s\n", u.Rig, u.Why)
	}
	if len(res.Unread) > 0 {
		return 3
	}
	return 0
}
