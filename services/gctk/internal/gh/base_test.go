package gh_test

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gh"
)

// The reads of what a base asks of a merge, each on an answer GitHub gave,
// recorded with its names made generic.

// fixture is the recorded answer in testdata/name.
func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The rules of a branch are every rule on every page, each with its ruleset,
// the checks a required_status_checks rule names with the app that must report
// each, and a pull_request rule's demand that every thread be resolved.
func TestABranchsRulesAreEveryPage(t *testing.T) {
	c, r := client([2]string{"rules/branches/main", fixture(t, "branch-rules-paged.json")})
	rules, err := c.BranchRules("acme/widgets", "main")
	if err != nil {
		t.Fatal(err)
	}
	var types []string
	for _, x := range rules {
		types = append(types, x.Type)
	}
	want := []string{"deletion", "non_fast_forward", "required_linear_history", "required_signatures", "pull_request",
		"required_status_checks", "required_signatures"}
	if !reflect.DeepEqual(types, want) {
		t.Fatalf("the rules read %v, want %v", types, want)
	}
	if !rules[4].ThreadResolution || rules[4].RulesetID != 16173954 || rules[4].Source != "acme/widgets" {
		t.Errorf("the pull_request rule reads %+v", rules[4])
	}
	checks := []gh.RequiredCheck{{Context: "test", AppID: 15368}, {Context: "test-macos", AppID: 15368}}
	if !reflect.DeepEqual(rules[5].Checks, checks) {
		t.Errorf("the required checks read %+v, want %+v", rules[5].Checks, checks)
	}
	args := strings.Join(r.calls[0].args, " ")
	if args != "api --hostname github.com repos/acme/widgets/rules/branches/main?per_page=100 --paginate" {
		t.Errorf("the read asks %q", args)
	}
}

// A branch whose name holds a slash is named in one path segment, and a rule
// with no parameters the city reads, or a pull_request rule that does not ask
// for resolved threads, reads as its type alone.
func TestABranchNameIsOnePathSegment(t *testing.T) {
	c, r := client([2]string{"rules/branches/integration%2Ftk-1", fixture(t, "branch-rules-no-checks.json")})
	rules, err := c.BranchRules("acme/widgets", "integration/tk-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 5 || rules[4].Type != "pull_request" || rules[4].ThreadResolution || len(rules[4].Checks) != 0 {
		t.Fatalf("the rules read %+v", rules)
	}
	if !strings.Contains(strings.Join(r.calls[0].args, " "), "repos/acme/widgets/rules/branches/integration%2Ftk-1?") {
		t.Errorf("the read asks %q", r.calls[0].args)
	}
}

// GitHub refuses the rules of a repository whose plan offers no rulesets,
// which Refused reads as a refusal, and a page that is no list of rules fails
// the read.
func TestARefusedReadOfTheRulesIsARefusal(t *testing.T) {
	c, _ := client([2]string{"rules/branches", "ERR:gh: Upgrade to GitHub Pro or make this repository public to enable " +
		"this feature. (HTTP 403)"})
	if _, err := c.BranchRules("acme/widgets", "main"); !gh.Refused(err) {
		t.Fatalf("the refusal read as %v", err)
	}
	c, _ = client([2]string{"rules/branches", `{"message":"Not Found"}`})
	if _, err := c.BranchRules("acme/widgets", "main"); err == nil {
		t.Fatal("an answer that is no list of rules read as one")
	}
	if _, err := c.BranchRules("acme/widgets", ""); err == nil {
		t.Fatal("a read naming no branch read")
	}
}

// A branch's legacy protection is read from the branch: its checks with the
// app that must report each, or, where it names contexts alone, each by any
// app, at the level it enforces them, and nothing at all on a branch it does
// not protect.
func TestABranchsProtectionIsReadFromTheBranch(t *testing.T) {
	c, r := client([2]string{"repos/acme/widgets/branches/main", fixture(t, "branch-unprotected.json")})
	p, err := c.BranchProtection("acme/widgets", "main")
	if err != nil {
		t.Fatal(err)
	}
	if p.Enabled || p.Enforcement != "off" || len(p.Checks) != 0 {
		t.Fatalf("an unprotected branch reads %+v", p)
	}
	if args := strings.Join(r.calls[0].args, " "); args != "api --hostname github.com repos/acme/widgets/branches/main" {
		t.Errorf("the read asks %q", args)
	}

	// GitHub's documented answers for a protected branch, by context alone and
	// by check with its app.
	for name, c := range map[string]struct {
		body string
		want gh.BranchProtection
	}{
		"contexts": {`{"name":"main","protected":true,"protection":{"enabled":true,"required_status_checks":` +
			`{"enforcement_level":"non_admins","contexts":["ci-test","linter"]}}}`,
			gh.BranchProtection{Enabled: true, Enforcement: "non_admins",
				Checks: []gh.RequiredCheck{{Context: "ci-test"}, {Context: "linter"}}}},
		"checks": {`{"name":"main","protected":true,"protection":{"enabled":true,"required_status_checks":` +
			`{"enforcement_level":"everyone","contexts":["ci-test","linter"],"checks":[{"context":"ci-test","app_id":15368},` +
			`{"context":"linter","app_id":null}]}}}`,
			gh.BranchProtection{Enabled: true, Enforcement: "everyone",
				Checks: []gh.RequiredCheck{{Context: "ci-test", AppID: 15368}, {Context: "linter"}}}},
	} {
		t.Run(name, func(t *testing.T) {
			client, _ := client([2]string{"branches/main", c.body})
			p, err := client.BranchProtection("acme/widgets", "main")
			if err != nil || !reflect.DeepEqual(*p, c.want) {
				t.Fatalf("the protection reads %+v, %v, want %+v", p, err, c.want)
			}
		})
	}
}

// The token's scopes are the X-OAuth-Scopes header of the answer to a read of
// the rate limit, whatever else names them, and an answer with no such header
// lists none.
func TestTheTokensScopesAreItsHeader(t *testing.T) {
	c, r := client([2]string{"rate_limit", fixture(t, "rate-limit-scopes.txt")})
	scopes, listed, err := c.Scopes()
	if err != nil || !listed || !reflect.DeepEqual(scopes, []string{"admin:public_key", "gist", "read:org", "repo"}) {
		t.Fatalf("the scopes read %v, %v, %v", scopes, listed, err)
	}
	if args := strings.Join(r.calls[0].args, " "); args != "api --hostname github.com -i rate_limit" {
		t.Errorf("the read asks %q", args)
	}
	c, _ = client([2]string{"rate_limit", "HTTP/2.0 200 OK\nContent-Type: application/json\r\n\r\n{}"})
	if scopes, listed, err := c.Scopes(); err != nil || listed || scopes != nil {
		t.Fatalf("an answer with no scopes header read %v, %v, %v", scopes, listed, err)
	}
	c, _ = client([2]string{"rate_limit", "HTTP/2.0 200 OK\nX-Oauth-Scopes: \r\n\r\n{}"})
	if scopes, listed, err := c.Scopes(); err != nil || !listed || len(scopes) != 0 {
		t.Fatalf("a token with no scopes read %v, %v, %v", scopes, listed, err)
	}
	c, _ = client([2]string{"rate_limit", `{"rate":{}}`})
	if _, _, err := c.Scopes(); err == nil {
		t.Fatal("an answer with no status line read")
	}
}

// The commit statuses at a commit are its contexts, none for a commit GitHub
// gives no combined status.
func TestTheStatusesAtACommitAreItsContexts(t *testing.T) {
	c, r := client([2]string{"status{contexts", fixture(t, "status-contexts.json")})
	got, err := c.StatusContexts("acme/widgets", "abc")
	if err != nil || !reflect.DeepEqual(got, []gh.StatusContext{{Context: "Vercel", State: "SUCCESS"}}) {
		t.Fatalf("the statuses read %+v, %v", got, err)
	}
	if args := strings.Join(r.calls[0].args, " "); !strings.Contains(args, "-f oid=abc") {
		t.Errorf("the read asks %q", args)
	}
	c, _ = client([2]string{"status{contexts", `{"data":{"repository":{"object":{"status":null}}}}`})
	if got, err := c.StatusContexts("acme/widgets", "abc"); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("a commit with no statuses read %+v, %v", got, err)
	}
	c, _ = client([2]string{"status{contexts", `{"data":{"repository":{"object":null}}}`})
	if _, err := c.StatusContexts("acme/widgets", "abc"); err == nil {
		t.Fatal("a commit the repository does not hold read")
	}
}

// A test merge's files are the blobs directly in the directory, in the merge
// and in the base's tip, and a PR GitHub holds no test merge of names none.
func TestATestMergeNamesItsFilesAndTheBases(t *testing.T) {
	c, r := client([2]string{"potentialMergeCommit", fixture(t, "test-merge.json")})
	m, err := c.TestMerge("acme/widgets", 7, ".github/workflows/")
	if err != nil {
		t.Fatal(err)
	}
	want := gh.TestMerge{Commit: "f6617a37eb0ce94d1986fdf117b830f3d6b7aaee", BaseTip: "2cff619f7032681ed43835a5e0c2e4cf125477d3",
		Files: []gh.TreeFile{{Path: ".github/workflows/ci.yml", Oid: "665ff9b5226c421b00cab3f30654014dd7e74880"},
			{Path: ".github/workflows/publish.yml", Oid: "dd253dab831a46bf1eb0f5cf7de64662cdee5e51"}},
		BaseFiles: []gh.TreeFile{{Path: ".github/workflows/ci.yml", Oid: "f55080a99e15608d1ef617039d4394b15a48febb"},
			{Path: ".github/workflows/publish.yml", Oid: "dd253dab831a46bf1eb0f5cf7de64662cdee5e51"}}}
	if !reflect.DeepEqual(*m, want) {
		t.Fatalf("the test merge reads %+v, want %+v", *m, want)
	}
	args := strings.Join(r.calls[0].args, " ")
	for _, want := range []string{"-F number=7", "-f dir=.github/workflows"} {
		if !strings.Contains(args, want) {
			t.Errorf("the read asks %q without %q", args, want)
		}
	}
	c, _ = client([2]string{"potentialMergeCommit", `{"data":{"repository":{"pullRequest":{"potentialMergeCommit":null,` +
		`"baseRef":{"target":{"oid":"2cff619f7032681ed43835a5e0c2e4cf125477d3","file":null}}}}}}`})
	if m, err := c.TestMerge("acme/widgets", 7, ".github/workflows"); err != nil || m.Commit != "" || len(m.Files) != 0 ||
		len(m.BaseFiles) != 0 {
		t.Fatalf("a PR with no test merge read %+v, %v", m, err)
	}
}

// The branches holding a file are those whose tip holds it at its path with
// its contents, on every page of the branches, and a file none holds maps to
// none.
func TestTheBranchesHoldingAFileHoldItsContents(t *testing.T) {
	c, r := client([2]string{"refs(refPrefix", fixture(t, "branches-holding.json")})
	merged := gh.TreeFile{Path: ".github/workflows/ci.yml", Oid: "665ff9b5226c421b00cab3f30654014dd7e74880"}
	base := gh.TreeFile{Path: ".github/workflows/ci.yml", Oid: "f55080a99e15608d1ef617039d4394b15a48febb"}
	got, err := c.BranchesHolding("acme/widgets", []gh.TreeFile{merged, base})
	if err != nil {
		t.Fatal(err)
	}
	if want := map[gh.TreeFile][]string{merged: nil, base: {"main"}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("the branches read %v, want %v", got, want)
	}
	args := strings.Join(r.calls[0].args, " ")
	for _, want := range []string{"--paginate", "-f p0=.github/workflows/ci.yml", "f0:file(path:$p0){oid}"} {
		if !strings.Contains(args, want) {
			t.Errorf("the read asks %q without %q", args, want)
		}
	}
	if strings.Contains(args, "$p1") {
		t.Errorf("two files at one path asked for two paths: %q", args)
	}
	if got, err := c.BranchesHolding("acme/widgets", nil); err != nil || len(got) != 0 || len(r.calls) != 1 {
		t.Fatalf("no file to find read %v, %v and made %d calls", got, err, len(r.calls))
	}
}

// Whether the city's login may merge a PR past its base's rules is GitHub's
// viewerCanMergeAsAdmin on the PR, read by its number, as GitHub answered it
// for an account that may write to the repository and is no admin. A PR the
// repository does not hold is an error.
func TestWhetherTheLoginMayBypassTheRulesIsGitHubsWord(t *testing.T) {
	c, r := client([2]string{"viewerCanMergeAsAdmin", fixture(t, "can-bypass.json")})
	if bypass, err := c.CanBypass("acme/widgets", 7); err != nil || bypass {
		t.Fatalf("a login held to the rules read as %v, %v", bypass, err)
	}
	args := strings.Join(r.calls[0].args, " ")
	for _, want := range []string{"api --hostname github.com graphql", "-f owner=acme", "-f name=widgets", "-F number=7"} {
		if !strings.Contains(args, want) {
			t.Errorf("the read asks %q without %q", args, want)
		}
	}
	admin, _ := client([2]string{"viewerCanMergeAsAdmin", strings.Replace(fixture(t, "can-bypass.json"), "false", "true", 1)})
	if bypass, err := admin.CanBypass("acme/widgets", 7); err != nil || !bypass {
		t.Fatalf("a login that may bypass the rules read as %v, %v", bypass, err)
	}
	missing, _ := client([2]string{"viewerCanMergeAsAdmin", "PARTIAL:" + fixture(t, "can-bypass-missing.json")})
	if _, err := missing.CanBypass("acme/widgets", 7); err == nil {
		t.Fatal("a PR the repository does not hold read as one")
	}
}
