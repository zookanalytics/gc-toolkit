package cli

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/failure"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/git"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// gctk failure key, find and file are the verbs of a failure's tracker
// (docs/gctk-architecture.md, "The surface"), through the failure package.

// failureStore is the store a find or a file reads and writes: the store gc
// resolves for this process, its .beads directory, the ledger pinned to it, and
// the ledger that reads each bead on a closed tracker's chain from the store
// that holds it. A variable so a test can give it fakes.
var failureStore = func() (store string, l, walk *ledger.Ledger, err error) {
	if store, err = ledger.Route(); err != nil {
		return "", nil, nil, err
	}
	if l, err = ledger.Open(store); err != nil {
		return "", nil, nil, err
	}
	return store, l, ledger.Unpinned(), nil
}

// failureRigs reads the city's rigs, for the default sling target of the rig
// whose store a tracker is filed in. A variable so a test can give it a fake.
var failureRigs = func() ([]gascity.Rig, error) { return gascity.New().Rigs() }

// failureKeys derives keys against the checkout the process runs in.
var failureKeys = failure.Keys{Top: func() (string, bool) { return git.Toplevel(".") }}

func newFailureCmd(stdout, stderr io.Writer) *cobra.Command {
	return group("failure", "the tracker of a failure already red on a base branch: its key, its lookup and its filing",
		`The one tracker of each failure already red on a base branch, keyed by the
failure_key its key derives and its filing stamps in the create, so every gate
that meets the red confirms on that bead instead of filing another, and the
tracker goes to be fixed from the create that files it (failure key, find and
file).`,
		newFailureKeyCmd(stdout, stderr),
		newFailureFindCmd(stdout, stderr),
		newFailureFileCmd(stdout, stderr))
}

const failureKeyLong = `Prints the failure's key, which names the failure and never its wording, so two
gates that meet one red reach one key. Name the failure with exactly one of:

  --test <function>   a failing test function, or a pasted '--- FAIL: TestFoo/case'
                      line. A Go subtest suffix is dropped, at the first /.
  --target <path>     the repo-relative path of a failing suite file, package or
                      build target. A trailing :<line>[:<col>] is dropped, and an
                      absolute path inside this checkout is made relative to it.
  --lint <linter>     a lint finding: the linter or learned rule, whose name is
                      the key for every file it flags. A flagged file's path may
                      follow it as an argument; it is checked and left out of
                      the key.

exit: 0 the key printed
      2 usage, or a name that derives no key`

func newFailureKeyCmd(stdout, stderr io.Writer) *cobra.Command {
	var test, target, lint string
	c := &cobra.Command{
		Use:   "key (--test <function> | --target <path> | --lint <linter> [<path>])",
		Short: "the failure's key, from a failing test, a failing path or a lint finding",
		Long:  failureKeyLong,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			named := 0
			for _, f := range []string{"test", "target", "lint"} {
				if cmd.Flags().Changed(f) {
					named++
				}
			}
			if named != 1 {
				return errors.New("name the failure with one of --test, --target or --lint")
			}
			if len(args) > 0 && !cmd.Flags().Changed("lint") {
				return errors.New("only --lint takes a path after its name")
			}
			var key string
			var err error
			switch {
			case cmd.Flags().Changed("test"):
				key, err = failureKeys.Test(test)
			case cmd.Flags().Changed("target"):
				key, err = failureKeys.Target(target)
			default:
				key, err = failureKeys.Lint(lint, args...)
			}
			if err != nil {
				fmt.Fprintf(stderr, "gctk failure key: %v\n", err)
				return exit(2)
			}
			fmt.Fprintln(stdout, key)
			return nil
		},
	}
	c.Flags().StringVar(&test, "test", "", "a failing test function, or a pasted '--- FAIL: TestFoo/case' line")
	c.Flags().StringVar(&target, "target", "", "the repo-relative path of a failing suite file, package or build target")
	c.Flags().StringVar(&lint, "lint", "", "the linter or learned rule that reported a lint finding")
	return c
}

const failureFindLong = `Prints the id of the bead that tracks the key, or nothing when none does, from
the store gc resolves for this process. That bead is the live tracker stamped
with the key, in any status a bead still carrying its work holds. When there is
none, it is the live bead that the most recently closed tracker's chain of
duplicates and supersedes edges reaches, and stderr names that closed tracker.
The lookup matches the stamp alone and never reads a title.

With --closed-after it prints instead the tracker of the key that closed after
that date, a fix landed since then, and follows no chain. A date alone is
midnight where the caller is.

exit: 0 answered: the bead's id, or nothing
      1 the store could not be read, which is never "none"
      2 usage, or a key gctk failure key did not derive`

func newFailureFindCmd(stdout, stderr io.Writer) *cobra.Command {
	var after string
	c := &cobra.Command{
		Use:   "find <key> [--closed-after <YYYY-MM-DD>]",
		Short: "the bead that tracks a failure's key, or the tracker of it closed since a date",
		Long:  failureFindLong,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			key := args[0]
			if !failureKeys.Valid(key) {
				fmt.Fprintf(stderr, "gctk failure find: '%s' is not a key gctk failure key derives; derive it with gctk failure key\n", key)
				return exit(2)
			}
			var since time.Time
			if cmd.Flags().Changed("closed-after") {
				var ok bool
				if since, ok = closedAfter(after); !ok {
					fmt.Fprintf(stderr, "gctk failure find: --closed-after takes a date, YYYY-MM-DD (got '%s')\n", after)
					return exit(2)
				}
			}
			_, l, walk, err := failureStore()
			if err != nil {
				fmt.Fprintf(stderr, "gctk failure find: the store could not be named (%v); that is not proof the tracker is missing\n", err)
				return exit(1)
			}
			var id string
			if !since.IsZero() {
				id, err = failure.ClosedSince(l, key, since)
			} else {
				var t failure.Tracked
				t, err = failure.Find(l, walk, key)
				if t.Warning != "" {
					fmt.Fprintf(stderr, "gctk failure find: %s\n", t.Warning)
				}
				if t.Via != "" {
					fmt.Fprintf(stderr, "gctk failure find: no live tracker holds '%s'; its closed tracker %s moved the failure to %s, which is live, so %s is its filing\n", key, t.Via, t.By, t.By)
				}
				id = t.By
			}
			if err != nil {
				fmt.Fprintf(stderr, "gctk failure find: the lookup for '%s' could not read the store (%v); that is not proof the tracker is missing\n", key, err)
				return exit(1)
			}
			if id != "" {
				fmt.Fprintln(stdout, id)
			}
			return nil
		},
	}
	c.Flags().StringVar(&after, "closed-after", "", "print the key's tracker that closed after this date, and follow no chain")
	return c
}

// closedAfter reads a --closed-after date: YYYY-MM-DD at midnight where the
// caller is, or an RFC 3339 time, as bd's --closed-after reads them.
func closedAfter(s string) (time.Time, bool) {
	if t, err := time.ParseInLocation("2006-01-02", s, time.Local); err == nil {
		return t, true
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, true
	}
	return time.Time{}, false
}

const failureFileLong = `Files the key's tracker into the store gc resolves for this process and prints
its id: a P1 bug titled 'Pre-existing failure: <key>', with --summary's few words
after the key and --message, the failure's evidence, as its body. The key is
stamped as failure_key in the create, and so is the arm, which has the
deferred-dispatch order send the tracker to the default sling target of the rig
whose store holds it, on that agent's default formula, try again after a sling
that fails, and ask a person once its attempts reach their cap. The filing slings
nothing itself.

When a bead already tracks the key, as find reads it, it files and arms nothing
and prints that bead's id instead, since that bead was armed when it was filed,
or someone holds it, works it or has it wait. The lookup and the create run
under the store's filing lock, so a filer that meets the same red at the same
moment finds this one's tracker.

exit: 0 the tracker filed, or the bead found, printed
      1 the store could not be read or written, its filing lock could not be
        taken, or its rig names no default sling target
      2 usage, or a key gctk failure key did not derive`

func newFailureFileCmd(stdout, stderr io.Writer) *cobra.Command {
	var message, summary string
	c := &cobra.Command{
		Use:   "file <key> --message <text> [--summary <text>]",
		Short: "file the key's tracker armed to be sent to be fixed, or print the bead that tracks it already",
		Long:  failureFileLong,
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			key := args[0]
			if err := failure.Check(key, summary, message); err != nil {
				fmt.Fprintf(stderr, "gctk failure file: %s\n", strings.TrimPrefix(err.Error(), failure.ErrUsage.Error()+": "))
				return exit(2)
			}
			store, l, walk, err := failureStore()
			if err != nil {
				fmt.Fprintf(stderr, "gctk failure file: the store could not be named (%v); filing nothing, so the next filer to meet the red files it\n", err)
				return exit(1)
			}
			f := &failure.Filer{Ledger: l, Walk: walk, Store: store, Target: func() (string, error) { return rigTarget(store) },
				Actor: actor(), Now: time.Now}
			filed, err := f.File(key, summary, message)
			for _, line := range filed.Said {
				fmt.Fprintf(stderr, "gctk failure file: %s\n", line)
			}
			switch {
			case errors.Is(err, failure.ErrUsage):
				fmt.Fprintf(stderr, "gctk failure file: %s\n", strings.TrimPrefix(err.Error(), failure.ErrUsage.Error()+": "))
				return exit(2)
			case err != nil:
				fmt.Fprintf(stderr, "gctk failure file: %v\n", err)
				return exit(1)
			}
			fmt.Fprintln(stdout, filed.ID)
			return nil
		},
	}
	c.Flags().StringVar(&message, "message", "", "the failure's evidence, the tracker's body")
	c.Flags().StringVar(&summary, "summary", "", "a few words the title carries after the key")
	return c
}

// rigTarget is the default sling target of the rig whose store is store, a
// .beads directory.
func rigTarget(store string) (string, error) {
	rigs, err := failureRigs()
	if err != nil {
		return "", err
	}
	want := filepath.Clean(store)
	for _, r := range rigs {
		if filepath.Clean(r.Store()) != want {
			continue
		}
		if r.DefaultSlingTarget == "" {
			return "", fmt.Errorf("rig %s names no default_sling_target", r.Name)
		}
		return r.DefaultSlingTarget, nil
	}
	return "", fmt.Errorf("no rig the city names keeps its store at %s", store)
}
