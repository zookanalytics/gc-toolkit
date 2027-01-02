package town

import (
	"fmt"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/git"
)

// Origin is the Remote a root reaches as its origin, through git.
type Origin struct{}

// Fetch updates the root's refs/remotes/origin/<branch> from the origin.
func (Origin) Fetch(root, branch string) error {
	_, err := git.Output(root, "fetch", "--quiet", "--no-tags", "origin", "+refs/heads/"+branch+":refs/remotes/origin/"+branch)
	return err
}

// Push pushes the root's branch to the origin's branch of that name, which the
// origin takes only as a fast-forward.
func (Origin) Push(root, branch string) error {
	_, err := git.Output(root, "push", "--quiet", "origin", "refs/heads/"+branch+":refs/heads/"+branch)
	return err
}

// Tip reads the origin's branch with ls-remote, empty for a branch the origin
// lacks.
func (Origin) Tip(root, branch string) (string, error) {
	out, err := git.Output(root, "ls-remote", "origin", "refs/heads/"+branch)
	if err != nil {
		return "", err
	}
	tip, _, _ := strings.Cut(strings.TrimSpace(out), "\t")
	return tip, nil
}

// Delete removes the origin's branch, a success when the origin lacks it.
func (o Origin) Delete(root, branch string) error {
	if _, err := git.Output(root, "push", "--quiet", "origin", "--delete", "refs/heads/"+branch); err != nil {
		if tip, terr := o.Tip(root, branch); terr == nil && tip == "" {
			return nil
		}
		return fmt.Errorf("the origin's %s was not deleted: %w", branch, err)
	}
	return nil
}
