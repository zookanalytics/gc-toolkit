package gh_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gh"
)

// The answers below are as gh printed them for public pull request #1419 of
// this repository, one JSON string or null to a line under --jq '... | @json'.

func TestVisibilityReadsTheOneField(t *testing.T) {
	c, r := client([2]string{"repos/acme/widgets\x00--jq\x00.visibility", "public\n"})
	got, err := c.Visibility("acme/widgets")
	if err != nil || got != "public" {
		t.Fatalf("Visibility = %q, %v", got, err)
	}
	if args := strings.Join(r.calls[0].args, " "); args != "api --hostname github.com repos/acme/widgets --jq .visibility" {
		t.Fatalf("the read asks %q", args)
	}
	c, _ = client([2]string{"--jq", "\n"})
	if _, err := c.Visibility("acme/widgets"); err == nil {
		t.Fatal("an answer that names no visibility was read")
	}
}

func TestServedReadsTheFullNameAndRefusesACommitGitHubDoesNotServe(t *testing.T) {
	full := "8c9ea52f6aa0b0a8c2a5d4a8f0d3c1e9b7a6f5e4"
	c, r := client([2]string{"commits/8c9ea52f6", full})
	got, err := c.Served("acme/widgets", "8c9ea52f6")
	if err != nil || got != full {
		t.Fatalf("Served = %q, %v", got, err)
	}
	if args := strings.Join(r.calls[0].args, " "); !strings.Contains(args, "-H Accept: application/vnd.github.sha repos/acme/widgets/commits/8c9ea52f6") {
		t.Fatalf("the read asks %q", args)
	}
	c, _ = client([2]string{"commits/", "ERR:gh: No commit found for SHA: 0000000 (HTTP 422)"})
	if _, err := c.Served("acme/widgets", "0000000"); !errors.Is(err, gh.ErrNotServed) {
		t.Fatalf("an unserved commit read as %v", err)
	}
	c, _ = client([2]string{"commits/", "ERR:gh: HTTP 502"})
	if _, err := c.Served("acme/widgets", "8c9ea52f6"); err == nil || errors.Is(err, gh.ErrNotServed) {
		t.Fatalf("a failed read read as %v", err)
	}
	c, _ = client([2]string{"commits/", "1111111111111111111111111111111111111111"})
	if _, err := c.Served("acme/widgets", "8c9ea52f6"); err == nil {
		t.Fatal("an answer naming another commit was read")
	}
}

func TestPullRequestPostsReadsEachTextOfThePullRequest(t *testing.T) {
	c, r := client(
		[2]string{"pulls/1419\x00--jq", `"fix(gctk): read a PR whose work waits on a person as held, not working (tk-ikpyzn.14)"
"<!-- gc:pr-summary -->\n## Summary"
`},
		[2]string{"issues/1419/comments", `"Triage: correctness, arch and demo reopen. Nothing needs you."
`},
		[2]string{"pulls/1419/reviews", `{"id":5808185226,"state":"APPROVED","body":""}
{"id":5817113034,"state":"COMMENTED","body":"Arch: approve. Nothing needs you."}
`},
		[2]string{"pulls/1419/comments", ""},
		[2]string{"pulls/1419/commits", `"fix(gctk): read a PR whose work waits on a person as held\n\nA PR's status: label"
null
`},
	)
	got, err := c.PullRequestPosts("acme/widgets", 1419)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"fix(gctk): read a PR whose work waits on a person as held, not working (tk-ikpyzn.14)",
		"<!-- gc:pr-summary -->\n## Summary",
		"Triage: correctness, arch and demo reopen. Nothing needs you.",
		"Arch: approve. Nothing needs you.",
		"fix(gctk): read a PR whose work waits on a person as held\n\nA PR's status: label",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("posts = %q, want %q", got, want)
	}
	for _, c := range r.calls[1:] {
		if args := strings.Join(c.args, " "); !strings.Contains(args, "--paginate") || !strings.Contains(args, "per_page=100") {
			t.Errorf("a list read does not page to its end: %q", args)
		}
	}
}

// A review its author has not submitted is GitHub's to show that author
// alone, as is each comment in it, so neither is a text anyone can read. A
// comment is kept only when its review is one the reviews read named as
// submitted.
func TestPullRequestPostsLeavesOutAPendingReviewAndItsComments(t *testing.T) {
	c, _ := client(
		[2]string{"pulls/7\x00--jq", `"the title"
null
`},
		[2]string{"issues/7/comments", ""},
		[2]string{"pulls/7/reviews", `{"id":11,"state":"COMMENTED","body":"Correctness: approve."}
{"id":12,"state":"PENDING","body":"the words of a review not submitted"}
`},
		[2]string{"pulls/7/comments", `{"pull_request_review_id":11,"body":"a comment in a submitted review"}
{"pull_request_review_id":12,"body":"a comment in the pending review"}
{"pull_request_review_id":13,"body":"a comment in a review the reviews read did not name"}
`},
		[2]string{"pulls/7/commits", ""},
	)
	got, err := c.PullRequestPosts("acme/widgets", 7)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"the title", "Correctness: approve.", "a comment in a submitted review"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("posts = %q, want %q", got, want)
	}
}

func TestPullRequestPostsRefusesAnAnswerItCannotRead(t *testing.T) {
	c, _ := client([2]string{"pulls/7\x00--jq", "not json\n"})
	if _, err := c.PullRequestPosts("acme/widgets", 7); err == nil {
		t.Fatal("an answer that is no JSON string was read")
	}
	c, _ = client([2]string{"pulls/7\x00--jq", "null\nnull\n"})
	if _, err := c.PullRequestPosts("acme/widgets", 7); err == nil {
		t.Fatal("a pull request with no title was read")
	}
	if _, err := c.PullRequestPosts("acme/widgets", 0); err == nil {
		t.Fatal("pull request 0 was read")
	}
}
