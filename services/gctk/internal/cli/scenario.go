package cli

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gh"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/git"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gitleaks"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/scenario"
)

// gctk scenario check is the check a lesson's scenario passes before the push
// that publishes it (docs/gctk-architecture.md, "The surface"), through the
// scenario package.

// scenarioGit reads the objects of the checkout at dir.
type scenarioGit struct{ dir string }

func (g scenarioGit) Archive(sha string) (string, error) {
	return git.Output(g.dir, "archive", "--format=tar", sha)
}

func (g scenarioGit) Show(sha string) (string, error) {
	return git.Output(g.dir, "show", "--no-color", "--no-ext-diff", sha)
}

// scenarioGitHub reads github.com, with a commit GitHub does not serve
// reported as the scenario package's ErrNotServed.
type scenarioGitHub struct{ *gh.Client }

func (g scenarioGitHub) Served(repo, sha string) (string, error) {
	full, err := g.Client.Served(repo, sha)
	if errors.Is(err, gh.ErrNotServed) {
		return "", fmt.Errorf("%w: %v", scenario.ErrNotServed, err)
	}
	return full, err
}

// scenarioSecrets scans with gitleaks.
type scenarioSecrets struct{}

func (scenarioSecrets) Scan(dir string) ([]scenario.Secret, error) {
	found, err := gitleaks.Scan(dir)
	if err != nil {
		return nil, err
	}
	out := make([]scenario.Secret, len(found))
	for i, f := range found {
		out[i] = scenario.Secret{File: f.File, Line: f.Line, Rule: f.Rule}
	}
	return out, nil
}

// newScenarioChecker gives the check its readers over the checkout at dir,
// whose origin is repo on github.com, and the store gc routes a bead to. A
// variable so a test can give it fakes.
var newScenarioChecker = func(dir, repo string) (*scenario.Checker, scenario.Beads) {
	c := &scenario.Checker{Git: scenarioGit{dir}, GitHub: scenarioGitHub{gh.New("github.com")}, Secrets: scenarioSecrets{}, Repo: repo}
	return c, ledger.Unpinned()
}

func newScenarioCmd(stdout, stderr io.Writer) *cobra.Command {
	return group("scenario", "a lesson's scenario, checked before the push that publishes it",
		`A lesson's scenario, a directory of the suite under promptfoo/scenarios,
and the check it passes before the push that publishes it (scenario check).`,
		newScenarioCheckCmd(stdout, stderr))
}

const scenarioCheckLong = `The check of each scenario named before the push that publishes it. Each
argument is a scenario's directory, which holds its task.txt, judge.txt,
proof-fail.txt, proof-pass.txt, test.yaml and proofs.yaml.

It compares every file of each scenario with the private sources its builder
read for any scenario of the change: each --record, a transcript or a rollout,
whose JSON lines it reads as the text their strings hold, and each --bead,
whose title, description, design, acceptance criteria, notes, close reason,
metadata values and comments it reads from the store gc routes the bead to. A
run of eight words in a row that a scenario shares with them passes only when
a public source the scenario's test.yaml names under metadata.public holds the
same run: "tree <sha>", this repository's tree at a commit GitHub serves to
anyone, "commit <sha>", such a commit's message and diff, or "pr <number>", a
pull request's title, body, comments, reviews and the messages of its commits.
Words are compared lowercased, as the letters a to z and digits between other
characters. It reads a tree and a commit from this checkout, which must hold
the commit, and a pull request and what GitHub serves from github.com, for the
repository this checkout's origin names, which must be public.

It refuses, too, a run of eight words that a scenario's task shares with a
passage its failing proof marks between <!-- failing --> and <!-- /failing -->,
a failing proof that marks no passage, and a secret that gitleaks' default rules
find in any of a scenario's files, named by its rule and never printed. gitleaks
runs through go run at the version the gitleaks adapter pins, so the first
check on a host builds it, which needs Go and the network.

It prints, for each scenario, how many runs it shares with the private sources
and how many of those its public sources hold, then each refused stretch of
runs as file:line with its words and the source it is shared with, and each
secret as file:line with its rule.

exit: 0 every scenario passed
      1 a scenario was refused, or did not load, as it prints
      2 usage
      4 a source could not be read, so the check gave no verdict`

func newScenarioCheckCmd(stdout, stderr io.Writer) *cobra.Command {
	var records, beads []string
	c := &cobra.Command{
		Use:   "check <scenario-dir>... [--record <path>]... [--bead <id>]...",
		Short: "refuse a scenario that shares eight words in a row with a private source its public sources do not hold, whose task holds its failing proof, or that holds a secret",
		Long:  scenarioCheckLong,
		Args:  cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, dirs []string) error {
			var scenarios []*scenario.Scenario
			failed := false
			for _, dir := range dirs {
				s, err := scenario.Load(dir)
				if err != nil {
					fmt.Fprintf(stdout, "%s: refused: %v\n", filepath.Base(dir), err)
					failed = true
					continue
				}
				scenarios = append(scenarios, s)
			}
			if len(scenarios) == 0 {
				return exit(1)
			}
			top, err := git.Output(scenarios[0].Dir, "rev-parse", "--show-toplevel")
			if err != nil {
				fmt.Fprintf(stderr, "gctk scenario check: %s is in no git checkout: %v\n", scenarios[0].Dir, err)
				return exit(4)
			}
			dir := filepath.Clean(trimNewline(top))
			origin, err := git.OriginURL(dir)
			if err != nil {
				fmt.Fprintf(stderr, "gctk scenario check: %v\n", err)
				return exit(4)
			}
			host, repo, ok := git.RemoteRepository(origin)
			if !ok || host != "github.com" {
				fmt.Fprintf(stderr, "gctk scenario check: the checkout's origin, %s, is no github.com repository\n", origin)
				return exit(4)
			}
			checker, store := newScenarioChecker(dir, repo)
			var private []scenario.Text
			for _, path := range records {
				texts, err := scenario.ReadRecord(path)
				if err != nil {
					fmt.Fprintf(stderr, "gctk scenario check: the record %s could not be read: %v\n", path, err)
					return exit(4)
				}
				private = append(private, texts...)
			}
			texts, err := scenario.ReadBeads(store, beads)
			if err != nil {
				fmt.Fprintf(stderr, "gctk scenario check: a bead could not be read: %v\n", err)
				return exit(4)
			}
			private = append(private, texts...)
			results, err := checker.Check(scenarios, private)
			if err != nil {
				fmt.Fprintf(stderr, "gctk scenario check: %v\n", err)
				return exit(4)
			}
			for _, r := range results {
				printScenarioResult(stdout, r)
				failed = failed || !r.Passed()
			}
			if failed {
				return exit(1)
			}
			return nil
		},
	}
	c.Flags().StringArrayVar(&records, "record", nil, "a transcript or rollout the scenarios' builder read, repeatable")
	c.Flags().StringArrayVar(&beads, "bead", nil, "a bead the scenarios' builder read, repeatable")
	return c
}

func printScenarioResult(w io.Writer, r scenario.Result) {
	verdict := "passed"
	if !r.Passed() {
		verdict = "refused"
	}
	fmt.Fprintf(w, "%s: %s: %d runs of %d words shared with the private sources, %d of them held by a public source it names\n",
		r.Name, verdict, r.Shared, scenario.Size, r.Held)
	for _, why := range r.Unserved {
		fmt.Fprintf(w, "  %s, so it holds no run\n", why)
	}
	for _, st := range r.Refused {
		fmt.Fprintf(w, "  %s:%d: %d words in no public source it names, shared with %s: %s\n",
			st.File, st.Line, st.Runs+scenario.Size-1, st.From, st.Words)
	}
	if r.Unmarked {
		fmt.Fprintf(w, "  proof-fail.txt marks no passage between <!-- failing --> and <!-- /failing -->\n")
	}
	for _, st := range r.Marked {
		fmt.Fprintf(w, "  %s:%d: %d words shared with %s: %s\n", st.File, st.Line, st.Runs+scenario.Size-1, st.From, st.Words)
	}
	for _, s := range r.Secrets {
		fmt.Fprintf(w, "  %s:%d: a secret (%s)\n", s.File, s.Line, s.Rule)
	}
}

func trimNewline(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}
