package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"slices"
	"time"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/distiller"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gh"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/git"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gitleaks"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/host"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/promptfoo"
	"github.com/zookanalytics/gc-toolkit/services/gctk/scenario"
)

// gctk scenario check is the check a lesson's scenario passes before the push
// that publishes it, gctk scenario run the daily pass of the scenarios'
// checks, and gctk scenario list their list (docs/gctk-architecture.md, "The
// surface"), through the scenario package.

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
	return group("scenario", "a lesson's scenario: checked before the push that publishes it, run again once due, and listed",
		`A lesson's scenario, a directory of the suite under promptfoo/scenarios:
the check it passes before the push that publishes it (scenario check), the
daily pass that runs each scenario again once it is due (scenario run), and the
list of each scenario's last run and the suite's figure (scenario list).`,
		newScenarioCheckCmd(stdout, stderr), newScenarioRunCmd(stdout, stderr), newScenarioListCmd(stdout, stderr))
}

// scenarioCheckout reads the pack's checkout at dir.
type scenarioCheckout struct{ dir string }

func (c scenarioCheckout) Head() (string, error) {
	out, err := git.Output(c.dir, "rev-parse", "--verify", "HEAD")
	return trimNewline(out), err
}

func (c scenarioCheckout) Tree(rev, path string) (string, bool) {
	out, err := git.Output(c.dir, "rev-parse", "--verify", "--quiet", rev+":"+path)
	if err != nil {
		return "", false
	}
	return trimNewline(out), true
}

// scenarioCity is Gas City as the suite reaches it: the rigs, the city's
// root, each class's model and the mail.
type scenarioCity interface {
	Rigs() ([]gascity.Rig, error)
	CityRoot() (string, error)
	ClassModel(name string) (string, error)
	SendMail(ctx context.Context, m gascity.MailSend) (gascity.MailSent, error)
}

// newScenarioCity is the city the suite reads. A variable so a test can give
// it a fake.
var newScenarioCity = func() scenarioCity { return gascity.New() }

// scenarioSuite finds the suite in the checkout of the pack's home rig, the one
// rig whose checkout holds the pack, which reconcile-rig-checkouts keeps at
// origin/main, and gives it the city's one store of the scenarios' runs,
// .gc/scenarios under the city's root, the rig's store and each class's model.
func scenarioSuite(city scenarioCity) (*scenario.Suite, string, error) {
	rigs, err := city.Rigs()
	if err != nil {
		return nil, "", err
	}
	home, err := distiller.HomeRig(rigs)
	if err != nil {
		return nil, "", err
	}
	if home == nil {
		return nil, "", fmt.Errorf("no rig's checkout holds the %s pack", distiller.Pack)
	}
	root, err := city.CityRoot()
	if err != nil {
		return nil, "", err
	}
	l, err := ledger.Open(home.Store())
	if err != nil {
		return nil, "", err
	}
	dir := filepath.Join(home.Path, "promptfoo")
	return &scenario.Suite{
		Dir:      dir,
		Store:    promptfoo.Suite{Dir: dir, City: root, Store: filepath.Join(root, ".gc", "scenarios")},
		Checkout: scenarioCheckout{home.Path},
		Model:    city.ClassModel,
		Ledger:   l,
		Now:      time.Now,
	}, root, nil
}

const scenarioRunLong = `One pass of the lesson scenarios' checks, which the order lesson-scenarios
runs once a day in the checkout of the pack's home rig. It reads promptfoo's
store of the scenarios' runs, .gc/scenarios under the city's root, and runs each
scenario that is due: one with no complete check, one whose check began and is
not complete, one whose last check is 30 days old, one whose agent class runs
another model than its last check ran, and one whose files differ from those its
last check read.

For each due scenario it grades the proofs, then runs what the check owes: 3
runs with the lesson's rule, 5 more when one of them failed, and at a model
change, for a scenario of an anchored rule whose lesson closed proved, 5 runs
without the rule and 10 more when none of them failed. Each run takes the model
Gas City resolves for the scenario's class and the instructions at the
checkout's commit, and its eval is tagged with that commit, the run's kind and
each CLI's version. A check begun at an earlier commit is finished at that
commit while the scenario's files and model are unchanged. A run that errored
is still owed: the pass runs it again until an eval grades no run of its
scenario, and the next pass runs the rest.

It then files, in the home rig's store, an observation for a scenario whose
confirming runs failed 2 or more of 5, a task to repair a judge that failed its
proofs unless one is open, and an observation for a rule whose lesson closed
proved and whose scenarios each failed none of 15 runs without it on a new
model. It mails the operator only when every run it started errored, when
promptfoo did not run one of its evals, or when it could not read the store. A
pass holds a lock in the city's .gc/runtime/packs/gc-toolkit, and one that
finds it held ends at once.

A pass stops its evals at a deadline short of the order's timeout, then files
what the store holds, and the next pass runs what is still owed. Run by the
order, a pass that exits 0 declares in Gas City's outcome file a skip when
another pass held the lock, and each scenario it left due when it reached its
deadline.

exit: 0 the pass ran, or another holds the lock
      1 the pass could not read the store, the checkout, the city's config or
        the rig's store, promptfoo did not run one of its evals, a filing
        failed, or its declaration did not write to the outcome file`

func newScenarioRunCmd(stdout, stderr io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "run",
		Short: "run each lesson scenario that is due again, and file what its check found",
		Long:  scenarioRunLong,
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			city := newScenarioCity()
			suite, root, err := scenarioSuite(city)
			if err != nil {
				fmt.Fprintf(stderr, "gctk scenario run: ran nothing: %v\n", err)
				return exit(1)
			}
			clis := map[string]string{}
			for _, cli := range []string{"claude", "codex"} {
				if v, ok := host.Version(cli); ok {
					clis[cli] = v
				}
			}
			p := &scenario.Pass{Suite: *suite, City: city, Locks: filepath.Join(root, ".gc", "runtime", "packs", "gc-toolkit"),
				CLIs: clis, Out: stdout}
			ctx, release := stopOnSignal()
			out, err := p.Run(ctx)
			if sig := release(); sig != 0 {
				return exit(128 + int(sig))
			}
			if err != nil {
				fmt.Fprintf(stderr, "gctk scenario run: %v\n", err)
				return exit(1)
			}
			fmt.Fprintf(stdout, "%d due, %d evals run, %d runs graded, %d errored, %d filed\n",
				out.Due, len(out.Evals), out.Graded, out.Errored, len(out.Filed))
			return declareScenarioOutcome(stderr, out)
		},
	}
}

// declareScenarioOutcome declares what a pass that exits 0 left, as
// scenarioOutcome says it. A declaration that did not write fails the run,
// since Gas City keeps the output of an order's run only when it exits
// non-zero.
func declareScenarioOutcome(stderr io.Writer, out scenario.Outcome) error {
	if o := scenarioOutcome(out); o.Outcome != "" {
		if err := gascity.Declare(o); err != nil {
			fmt.Fprintf(stderr, "gctk scenario run: %v\n", err)
			return exit(1)
		}
	}
	return nil
}

// scenarioOutcome is what a pass that exits 0 declares to the order that ran
// it: a skip when another pass held the lock, and the scenarios a pass that
// reached its deadline left due.
func scenarioOutcome(out scenario.Outcome) gascity.Outcome {
	switch {
	case out.Held != "":
		return gascity.Outcome{Outcome: gascity.Skipped, Reason: "another pass holds the lock: " + out.Held}
	case out.Stopped:
		o := gascity.Outcome{Outcome: gascity.Partial, Reason: fmt.Sprintf("the pass reached its deadline of %s", scenario.Deadline)}
		for _, name := range slices.Sorted(maps.Keys(out.Left)) {
			o.Scopes = append(o.Scopes, gascity.OutcomeScope{Scope: name, Reason: out.Left[name]})
		}
		return o
	}
	return gascity.Outcome{}
}

const scenarioListLong = `Each lesson scenario of the suite in the checkout of the pack's home rig, with
its lesson, its agent class and the model Gas City resolves for the class now,
its last check, that check's date, commit, model, kind and counts, a check begun
and not complete, and whether the scenario is due and why, as gctk scenario run
reads it from promptfoo's store of the scenarios' runs.

It ends with the suite's figure: the share of failing runs with the rule across
the complete checks of the last 30 days, beside the same share for the 30 days
before, each with the commits, models and CLI versions its runs span, and the
count of lessons closed unproved, labeled lesson:unproved in the home rig's
store. It writes nothing.

exit: 0 listed
      1 the store, the checkout, the city's config or the rig's store did not read`

func newScenarioListCmd(stdout, stderr io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "list each lesson scenario's last check, whether it is due and why, and the suite's figure",
		Long:  scenarioListLong,
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			suite, _, err := scenarioSuite(newScenarioCity())
			if err != nil {
				fmt.Fprintf(stderr, "gctk scenario list: %v\n", err)
				return exit(1)
			}
			if err := suite.List(context.Background(), stdout); err != nil {
				fmt.Fprintf(stderr, "gctk scenario list: %v\n", err)
				return exit(1)
			}
			return nil
		},
	}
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
