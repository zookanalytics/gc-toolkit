package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gh"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr"
)

const prWritersLong = `Which of the accounts named can write to a repository, as GitHub states
each one's permission there: admin or write, which a maintainer's reads as. It
is the rule by which a post on one of the repository's pull requests is work
for the city's agents, which the landing order's take applies to each post it
files and the feedback miner to each post it would file an observation for. A
login that names no account cannot write. GitHub is asked once for each login.

It prints the logins that can write as one JSON array, in the order given, each
once.

exit: 0 printed
      1 usage
      2 a permission did not read, so nothing was printed`

const prWritersExample = `  $ gctk pr writers --repo github.com/acme/widgets octocat zook-bot operator
  ["zook-bot","operator"]`

// prWritersGitHub is the GitHub that answers an account's permission on host,
// which a test replaces.
var prWritersGitHub = func(host string) pr.Permissions { return gh.New(host) }

func newPRWritersCmd(stdout, stderr io.Writer) *cobra.Command {
	var repo string
	cmd := &cobra.Command{
		Use:         "writers --repo <host/owner/name> <login>...",
		Short:       "print which of the accounts named can write to a repository",
		Long:        prWritersLong,
		Example:     prWritersExample,
		Args:        cobra.MinimumNArgs(1),
		Annotations: map[string]string{usageExitKey: "1"},
		RunE: func(_ *cobra.Command, args []string) error {
			host, slug, ok := splitRepo(strings.TrimSpace(repo))
			if !ok {
				return fmt.Errorf("--repo %q is not host/owner/name", repo)
			}
			for _, login := range args {
				if strings.TrimSpace(login) == "" {
					return errors.New("a login is empty")
				}
			}
			return exit(prWriters(host, slug, args, stdout, stderr))
		},
	}
	cmd.Flags().StringVar(&repo, "repo", "", "the repository, as host/owner/name, such as github.com/acme/widgets")
	return cmd
}

// splitRepo is repo, host/owner/name, as its host and owner/name.
func splitRepo(repo string) (host, slug string, ok bool) {
	host, slug, ok = strings.Cut(repo, "/")
	owner, name, two := strings.Cut(slug, "/")
	if !ok || !two || host == "" || owner == "" || name == "" || strings.Contains(name, "/") {
		return "", "", false
	}
	return host, slug, true
}

func prWriters(host, slug string, logins []string, stdout, stderr io.Writer) int {
	got, err := pr.Writers(prWritersGitHub(host), slug, logins)
	if err != nil {
		fmt.Fprintf(stderr, "gctk pr writers: %v\n", err)
		return 2
	}
	out, err := json.Marshal(got)
	if err != nil {
		fmt.Fprintf(stderr, "gctk pr writers: %v\n", err)
		return 2
	}
	fmt.Fprintln(stdout, string(out))
	return 0
}
