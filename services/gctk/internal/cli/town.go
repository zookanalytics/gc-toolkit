package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/town"
)

// gctk town land lands a town change on the live city root, through the town
// domain (docs/gctk-architecture.md, "The surface").

func newTownCmd(stdout, stderr io.Writer) *cobra.Command {
	return group("town", "a change to the town repo, the city root's own repository: landing it",
		`A change to the town repo, the city root's own repository, that a town worker
built and put to the operator as a question: landing it once the operator's
answer lets it land (town land).`,
		newTownLandCmd(stdout, stderr))
}

const townLandLong = `Lands the change a town bead's question showed the operator on the live city
root and the town repo's origin, with no pull request: the shown commit, or its
replay on the root's HEAD when the root has moved, whose patch must be the one
shown. It checks the commit's signature and that the city's config loads with
it, on a copy of the city, before the root moves. It then fast-forwards the root
and pushes it, deletes the branch town/<bead> that kept the change, and closes
the bead as landed.

A change with no run lands only once its question is answered by its Accept.
Any other answer is what to change, and sends the bead back to the town pool. A
change whose bead records a run lands only from a shell no city session owns,
the operator's terminal, where running this is the operator's yes.

exit:
  0  landed
  1  usage
  2  nothing landed and the root is as it was: a read or a push that did not
     answer, which a second run may clear
  3  held behind a gate the landing filed on the bead, which names what a
     person must settle, such as an uncommitted change in the root
  4  refused, with nothing written and nothing moved
  5  sent back to the town pool to be rebuilt and asked again, with why in the
     bead's notes`

// rootTries and rootPause are how long the landing waits out an uncommitted
// change in the root before it files the gate that names its files. Such a
// change is most often the mechanik's config edit between its save and its
// commit, which takes a few minutes, so the landing reads the root five times a
// minute apart. Too short a wait puts an edit about to commit to a person;
// too long a wait only delays the landing.
const (
	rootTries = 5
	rootPause = time.Minute
)

func newTownLandCmd(stdout, stderr io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:         "land <bead>",
		Short:       "land an accepted town change on the live city root and the origin",
		Long:        townLandLong,
		Args:        cobra.ExactArgs(1),
		Annotations: map[string]string{usageExitKey: "1"},
		RunE: func(_ *cobra.Command, args []string) error {
			bead := strings.TrimSpace(args[0])
			if bead == "" {
				return errors.New("name the town bead whose change lands")
			}
			return exit(townLand(bead, stdout, stderr))
		},
	}
}

func townLand(bead string, stdout, stderr io.Writer) int {
	fail := func(code int, err error) int {
		fmt.Fprintf(stderr, "gctk town land: %v\n", err)
		return code
	}
	db, l, err := storeOf("", bead)
	if err != nil {
		return fail(2, err)
	}
	arms, err := openArms(db, bead, true)
	if err != nil {
		return fail(2, err)
	}
	city := gascity.New()
	landing := &town.Landing{
		Ledger: l, Runtime: city, Config: city, Arms: arms, Remote: town.Origin{},
		Session: len(sessionNames()) > 0, Tries: rootTries, Pause: rootPause,
	}
	landed, err := landing.Land(bead)
	var refused *town.Refusal
	var held *town.Held
	var back *town.SentBack
	switch {
	case errors.As(err, &refused):
		return fail(4, err)
	case errors.As(err, &held):
		return fail(3, err)
	case errors.As(err, &back):
		return fail(5, err)
	case err != nil:
		return fail(2, err)
	}
	how := "the shown commit"
	if landed.Replayed {
		how = "a replay of the shown commit"
	}
	fmt.Fprintf(stdout, "%s: landed %s on %s (%s)\n", bead, landed.Commit, landed.Branch, how)
	if landed.Run != "" {
		fmt.Fprintf(stdout, "%s: its run is next: %s\n", bead, landed.Run)
	}
	return 0
}
