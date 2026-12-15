package git

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Merge merges commit into the checkout dir sits in with message: a
// fast-forward when HEAD holds nothing commit lacks, a merge commit otherwise,
// and never a rebase. --ff overrules a merge.ff the repository's config sets,
// and --no-squash and --commit overrule a branch's mergeOptions, which can ask
// for a squash or no commit and leave HEAD where it was. The merge commit is
// signed when commit.gpgSign says so, as git merge signs it. A merge that conflicts stays in progress, in git's merge state, for
// whoever works the checkout to resolve, and Merge returns the files git could
// not merge. Any other failure, such as a change in the worktree the merge
// would overwrite, is an error, and git leaves no merge in progress.
func Merge(dir, commit, message string) (conflicts []string, err error) {
	if !IsObjectID(commit) {
		return nil, fmt.Errorf("git merge: %q is not a full object name", commit)
	}
	if _, err := Output(dir, "merge", "--ff", "--no-squash", "--commit", "--no-edit", "-m", message, commit); err != nil {
		files, ferr := Unmerged(dir)
		if ferr == nil && len(files) > 0 {
			return files, nil
		}
		return nil, err
	}
	return nil, nil
}

// Unmerged lists the files the merge in progress in dir's checkout has not
// merged, by their paths as the repository holds them, unquoted. A checkout
// with no such files lists none.
func Unmerged(dir string) ([]string, error) {
	out, err := Output(dir, "-c", "core.quotePath=false", "diff", "--name-only", "--diff-filter=U")
	if err != nil {
		return nil, err
	}
	return lines(out), nil
}

// Merging reports whether the checkout dir sits in has a merge in progress, a
// MERGE_HEAD git keeps until the merge is committed or aborted.
func Merging(dir string) (bool, error) {
	cmd := exec.Command("git", "-C", dir, "rev-parse", "--verify", "--quiet", "MERGE_HEAD")
	err := cmd.Run()
	var ee *exec.ExitError
	switch {
	case err == nil:
		return true, nil
	case errors.As(err, &ee) && ee.ExitCode() == 1:
		return false, nil
	}
	return false, fmt.Errorf("git rev-parse MERGE_HEAD: %w", err)
}

// TreeMerge is the merge of two commits git made with no checkout: the tree it
// wrote, and the files it could not merge, none when the merge is clean.
type TreeMerge struct {
	Tree      string
	Conflicts []string
}

// MergeTrees merges theirs into ours in the clone dir sits in, with no
// checkout (`git merge-tree --write-tree`), so nothing is left to remove. The
// tree is the merge's result, with conflict markers in each file it could not
// merge. An error is a merge git could not attempt, such as a commit the clone
// does not hold.
func MergeTrees(dir, ours, theirs string) (TreeMerge, error) {
	if !IsObjectID(ours) || !IsObjectID(theirs) {
		return TreeMerge{}, fmt.Errorf("git merge-tree: %q or %q is not a full object name", ours, theirs)
	}
	cmd := exec.Command("git", "-C", dir, "-c", "core.quotePath=false", "merge-tree", "--write-tree", "--no-messages",
		"--name-only", ours, theirs)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var ee *exec.ExitError
	out := lines(stdout.String())
	switch {
	case err == nil && len(out) > 0 && IsObjectID(out[0]):
		return TreeMerge{Tree: out[0]}, nil
	case errors.As(err, &ee) && ee.ExitCode() == 1 && len(out) > 1 && IsObjectID(out[0]):
		return TreeMerge{Tree: out[0], Conflicts: out[1:]}, nil
	}
	if msg := strings.TrimSpace(stderr.String()); msg != "" {
		return TreeMerge{}, fmt.Errorf("git merge-tree: %s", msg)
	}
	if err != nil {
		return TreeMerge{}, fmt.Errorf("git merge-tree: %w", err)
	}
	return TreeMerge{}, fmt.Errorf("git merge-tree: it printed no tree (%q)", stdout.String())
}

// CommitMerge makes the merge commit of tree, whose first parent is ours and
// second theirs, with message, in the clone dir sits in, and returns it. It is
// signed when the repository's commit.gpgSign says so, as git merge would sign
// it.
func CommitMerge(dir, tree, ours, theirs, message string) (string, error) {
	sign := "--no-gpg-sign"
	if v, err := Output(dir, "config", "--type=bool", "commit.gpgSign"); err == nil && strings.TrimSpace(v) == "true" {
		sign = "-S"
	}
	out, err := Output(dir, "commit-tree", sign, tree, "-p", ours, "-p", theirs, "-m", message)
	if err != nil {
		return "", err
	}
	c := strings.TrimSpace(out)
	if !IsObjectID(c) {
		return "", fmt.Errorf("git commit-tree: it printed no commit (%q)", out)
	}
	return c, nil
}

// Head is the commit at HEAD in the checkout dir sits in, and the branch HEAD
// is on, "" for a detached HEAD.
func Head(dir string) (commit, branch string, err error) {
	out, err := Output(dir, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return "", "", err
	}
	commit = strings.TrimSpace(out)
	if ref, err := Output(dir, "symbolic-ref", "-q", "HEAD"); err == nil {
		branch = strings.TrimPrefix(strings.TrimSpace(ref), "refs/heads/")
	}
	return commit, branch, nil
}

// lines is s split into its non-empty lines.
func lines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimRight(l, "\r"); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// RemoteHas reports whether origin carries branch, as `git ls-remote
// --exit-code --heads` answers from the clone dir sits in: exit 2 for a branch
// origin does not carry, and any other failure a read that did not answer.
func RemoteHas(dir, branch string) (bool, error) {
	if !ValidBranch(branch) {
		return false, fmt.Errorf("git ls-remote: %q is not a branch name", branch)
	}
	cmd := exec.Command("git", "-C", dir, "ls-remote", "--exit-code", "--heads", "origin", "refs/heads/"+branch)
	cmd.Env = append(cmd.Environ(), "GIT_TERMINAL_PROMPT=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	var ee *exec.ExitError
	switch {
	case err == nil:
		return true, nil
	case errors.As(err, &ee) && ee.ExitCode() == 2:
		return false, nil
	}
	if msg := strings.TrimSpace(stderr.String()); msg != "" {
		return false, fmt.Errorf("git ls-remote: %s", msg)
	}
	return false, fmt.Errorf("git ls-remote: %w", err)
}
