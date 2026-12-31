package gh

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// What a reader with no login sees of a public repository: its visibility,
// whether GitHub serves a commit by its name, and the text of a pull request.
// A scenario's check before a public push reads these as its public sources
// (services/gctk/scenario).

// ErrNotServed is a commit GitHub does not serve in the repository: it answers
// 404 or 422 to a read of it, as for a commit that was never pushed.
var ErrNotServed = errors.New("github serves no such commit")

// Visibility reads repo's visibility as GitHub reports it: public, private or
// internal.
func (c *Client) Visibility(repo string) (string, error) {
	if _, err := repoVars(repo); err != nil {
		return "", err
	}
	// The read keeps the one field: the repository's JSON carries a clone token
	// for an account that can push to it.
	out, err := c.call("api", "--hostname", c.host, "repos/"+repo, "--jq", ".visibility")
	if err != nil {
		return "", fmt.Errorf("github: the read of %s failed: %w", repo, err)
	}
	vis := strings.TrimSpace(string(out))
	if vis != "public" && vis != "private" && vis != "internal" {
		return "", fmt.Errorf("github: the read of %s named no visibility", repo)
	}
	return vis, nil
}

// Served reads the full name of the commit sha names in repo, which GitHub
// serves to anyone by that name whatever branch or pull request holds it. A
// commit GitHub does not serve returns ErrNotServed.
func (c *Client) Served(repo, sha string) (string, error) {
	if _, err := repoVars(repo); err != nil {
		return "", err
	}
	if sha == "" || strings.ContainsAny(sha, "/?#") {
		return "", fmt.Errorf("github: %q names no commit", sha)
	}
	// The sha media type answers with the commit's full name alone, where the
	// commit's JSON carries its whole diff.
	out, err := c.call("api", "--hostname", c.host, "-H", "Accept: application/vnd.github.sha", "repos/"+repo+"/commits/"+sha)
	if err != nil {
		if msg := err.Error(); strings.Contains(msg, "(HTTP 404)") || strings.Contains(msg, "(HTTP 422)") {
			return "", fmt.Errorf("%w: %s in %s", ErrNotServed, sha, repo)
		}
		return "", fmt.Errorf("github: the read of commit %s in %s failed: %w", sha, repo, err)
	}
	full := strings.TrimSpace(string(out))
	if len(full) != 40 || !strings.HasPrefix(full, sha) {
		return "", fmt.Errorf("github: the read of commit %s in %s named no such commit", sha, repo)
	}
	return full, nil
}

// PullRequestPosts reads the text of pull request number in repo as anyone can
// read it: its title and body, each comment on it, each review's body, each
// comment in a review, and the message of each commit on its branch, each
// list read to its last page. A review its author has not submitted, which
// GitHub shows that author alone, is left out, and so is each comment in it:
// a review comment is kept only when the reviews read names its review as
// submitted. Each read keeps its text fields alone, one JSON value to a line.
// An empty text is left out.
func (c *Client) PullRequestPosts(repo string, number int) ([]string, error) {
	if _, err := repoVars(repo); err != nil {
		return nil, err
	}
	if number < 1 {
		return nil, fmt.Errorf("github: %d names no pull request", number)
	}
	base := "repos/" + repo
	n := strconv.Itoa(number)
	submitted := map[int64]bool{}
	reads := []struct {
		args   []string
		decode func([]byte) ([]string, error)
	}{
		{[]string{base + "/pulls/" + n, "--jq", ".title, .body | @json"}, jsonLines},
		{[]string{"--paginate", base + "/issues/" + n + "/comments?per_page=100", "--jq", ".[].body | @json"}, jsonLines},
		{[]string{"--paginate", base + "/pulls/" + n + "/reviews?per_page=100", "--jq", ".[] | {id, state, body} | @json"},
			func(out []byte) ([]string, error) {
				return reviewLines(out, func(p reviewPost) bool {
					if p.State == "PENDING" {
						return false
					}
					submitted[p.ID] = true
					return true
				})
			}},
		{[]string{"--paginate", base + "/pulls/" + n + "/comments?per_page=100", "--jq", ".[] | {pull_request_review_id, body} | @json"},
			func(out []byte) ([]string, error) {
				return reviewLines(out, func(p reviewPost) bool { return submitted[p.ReviewID] })
			}},
		{[]string{"--paginate", base + "/pulls/" + n + "/commits?per_page=100", "--jq", ".[].commit.message | @json"}, jsonLines},
	}
	var texts []string
	for i, r := range reads {
		out, err := c.call(append([]string{"api", "--hostname", c.host}, r.args...)...)
		if err != nil {
			return nil, fmt.Errorf("github: the read of %s#%d failed: %w", repo, number, err)
		}
		got, err := r.decode(out)
		if err != nil {
			return nil, fmt.Errorf("github: the read of %s#%d: %w", repo, number, err)
		}
		if i == 0 && (len(got) == 0 || got[0] == "") {
			return nil, fmt.Errorf("github: the read of %s#%d named no pull request", repo, number)
		}
		texts = append(texts, got...)
	}
	kept := texts[:0]
	for _, t := range texts {
		if strings.TrimSpace(t) != "" {
			kept = append(kept, t)
		}
	}
	return kept, nil
}

// reviewPost is a line of the reviews read, which names a review's id and
// state, or of the review comments read, which names the review a comment is
// in.
type reviewPost struct {
	ID       int64   `json:"id"`
	State    string  `json:"state"`
	ReviewID int64   `json:"pull_request_review_id"`
	Body     *string `json:"body"`
}

// reviewLines reads gh's output of one reviewPost to a line, and returns the
// body of each that keep takes.
func reviewLines(out []byte, keep func(reviewPost) bool) ([]string, error) {
	var texts []string
	for _, line := range strings.Split(string(out), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var p reviewPost
		if err := json.Unmarshal([]byte(line), &p); err != nil {
			return nil, fmt.Errorf("a line of its answer is no review or review comment: %w", err)
		}
		if keep(p) && p.Body != nil {
			texts = append(texts, *p.Body)
		}
	}
	return texts, nil
}

// jsonLines reads gh's output of one JSON string or null to a line.
func jsonLines(out []byte) ([]string, error) {
	var texts []string
	for _, line := range strings.Split(string(out), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var s *string
		if err := json.Unmarshal([]byte(line), &s); err != nil {
			return nil, fmt.Errorf("a line of its answer is no JSON string: %w", err)
		}
		if s != nil {
			texts = append(texts, *s)
		}
	}
	return texts, nil
}
