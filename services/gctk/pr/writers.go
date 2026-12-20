package pr

import (
	"fmt"
	"regexp"
	"strings"
)

// Whose post is work. A post on a PR becomes work for the city's agents only
// when its author can write to the PR's repository, as GitHub states the
// author's permission there (Permissions): the landing order's take files an
// ask for such a post, and the operator's question for any other person's
// (question), and the feedback miner files an observation only for such a post
// (`gctk pr writers`). An app's post is no feedback at all (gc_app_post in
// assets/scripts/pr-post.sh), so neither reaches it.

// Permissions is GitHub as a reader of who can write reads it: the permission
// GitHub states an account holds on a repository, owner/name, "" for a login
// that names no account (gh.Client.Permission).
type Permissions interface {
	Permission(repo, login string) (string, error)
}

// writes is whether permission, GitHub's answer for an account on a
// repository, lets the account write to it: admin or write, which a
// maintainer's reads as. Read, which any account holds on a public repository,
// and none do not.
func writes(permission string) bool { return permission == "admin" || permission == "write" }

// writers answers whether an account can write to repo through g, asking
// GitHub once for each login.
type writers struct {
	g     Permissions
	repo  string
	known map[string]bool
}

func newWriters(g Permissions, repo string) *writers {
	return &writers{g: g, repo: repo, known: map[string]bool{}}
}

// can is whether login can write to the repository. An account GitHub no
// longer names, whose login is "", cannot.
func (w *writers) can(login string) (bool, error) {
	if login == "" {
		return false, nil
	}
	if v, ok := w.known[login]; ok {
		return v, nil
	}
	perm, err := w.g.Permission(w.repo, login)
	if err != nil {
		return false, fmt.Errorf("whether %s can write to %s did not read: %w", login, w.repo, err)
	}
	w.known[login] = writes(perm)
	return w.known[login], nil
}

// Writers is each of logins that can write to repo, owner/name, as g reads
// their permissions, in the order given and each once. A read that does not
// answer is an error, and names no writer, since a login it left out would
// read as one that cannot write.
func Writers(g Permissions, repo string, logins []string) ([]string, error) {
	w := newWriters(g, repo)
	out := []string{}
	seen := map[string]bool{}
	for _, login := range logins {
		if seen[login] {
			continue
		}
		seen[login] = true
		ok, err := w.can(login)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, login)
		}
	}
	return out, nil
}

// The operator's question about a post whose author cannot write. The take
// files it on the bead that owns the PR in place of an ask, one human gate for
// each account (questionKey), through human-gate.sh, which files one open gate
// per bead and key. While it is open it holds the PR's merge and keeps the
// landing order from pouring a review run, as any human gate on the bead does
// (heldBy in admit.go), and a later post by the same account is one its
// message covers. The take marks each such post with takenMark once the gate
// is filed or found open, so a post files nothing again after the operator
// answers.

// questionKeyPrefix opens the key of the operator's question about an account's
// posts on a PR, which the account's login, lower-cased, ends.
const questionKeyPrefix = "cannot-write-"

// loginShape is the shape of a GitHub login: letters, digits and hyphens, not
// opening with a hyphen, which a gate's key may hold (human-gate.sh).
var loginShape = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*$`)

// questionKey is the key of the question about the posts of login on one PR.
// A login of another shape, and an account GitHub no longer names, read as
// unnamed.
func questionKey(login string) string {
	if !loginShape.MatchString(login) {
		login = "unnamed"
	}
	return questionKeyPrefix + strings.ToLower(login)
}

// questionMessage is the question about a post by login on PR number in repo,
// owner/name, at url: a first line the board titles the question with, then
// what the city did with the post and what answering does. It names the post by
// its link and holds none of its text.
func questionMessage(repo string, number int, login, url string) string {
	who := login
	if who == "" {
		who = "an account GitHub no longer names"
	}
	return fmt.Sprintf("Read a post on PR #%d by %s, who cannot write to %s\n\n"+
		"%s cannot write to %s, so the city filed no ask for their post on PR #%d: %s\n\n"+
		"Read it on GitHub. If it asks for something the city should do, say so in a post of your own on the PR, "+
		"which the city takes as an ask. While this question is open, the PR does not merge, the city starts no "+
		"review run on it, and the question covers each later post %s makes on the PR. A post they make after "+
		"you answer asks you again.",
		number, who, repo, who, repo, number, url, who)
}
