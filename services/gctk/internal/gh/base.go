package gh

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// The reads of what a PR's base branch asks of a merge and of what the merge
// would write: the rules GitHub applies to the branch, its legacy protection,
// the OAuth scopes of the token gh acts with, the commit statuses at a commit,
// the files of a directory in the merge GitHub tested for a PR and in its
// base's tip, and the branches whose tips hold a file.

// BranchRule is one rule GitHub applies to a branch: its type, such as
// pull_request or required_status_checks, the ruleset that carries it and that
// ruleset's source, and the parameters a merge answers to: the checks a
// required_status_checks rule requires, and whether a pull_request rule
// requires every review thread resolved.
type BranchRule struct {
	Type             string
	RulesetID        int64
	Source           string
	Checks           []RequiredCheck
	ThreadResolution bool
}

// RequiredCheck is a check a branch requires to pass: the context a check run
// or a commit status reports under, and the app that must report it, 0 when
// any may.
type RequiredCheck struct {
	Context string
	AppID   int64
}

// BranchRules reads every rule GitHub applies to branch in repo, from every
// ruleset that targets it, at the repository's level or its owner's (GET
// repos/<repo>/rules/branches/<branch>), across all its pages. GitHub refuses
// the read of a repository whose plan offers no rulesets, an error Refused
// reads as a refusal.
func (c *Client) BranchRules(repo, branch string) ([]BranchRule, error) {
	if _, err := repoVars(repo); err != nil {
		return nil, err
	}
	if branch == "" {
		return nil, errors.New("github: a read of a branch's rules names no branch")
	}
	raw, err := c.call("api", "--hostname", c.host, "repos/"+repo+"/rules/branches/"+url.PathEscape(branch)+"?per_page=100",
		"--paginate")
	if err != nil {
		return nil, err
	}
	out := []BranchRule{}
	err = eachPage(raw, func(page json.RawMessage) error {
		var rules []struct {
			Type       string `json:"type"`
			RulesetID  int64  `json:"ruleset_id"`
			Source     string `json:"ruleset_source"`
			Parameters *struct {
				Checks []struct {
					Context       string `json:"context"`
					IntegrationID *int64 `json:"integration_id"`
				} `json:"required_status_checks"`
				ThreadResolution bool `json:"required_review_thread_resolution"`
			} `json:"parameters"`
		}
		if err := json.Unmarshal(page, &rules); err != nil {
			return fmt.Errorf("github: a page of the rules of %s in %s is no list of them: %w", branch, repo, err)
		}
		for _, r := range rules {
			if r.Type == "" {
				return fmt.Errorf("github: a rule of %s in %s names no type", branch, repo)
			}
			rule := BranchRule{Type: r.Type, RulesetID: r.RulesetID, Source: r.Source}
			if p := r.Parameters; p != nil {
				rule.ThreadResolution = p.ThreadResolution
				for _, x := range p.Checks {
					rule.Checks = append(rule.Checks, RequiredCheck{Context: x.Context, AppID: anyApp(x.IntegrationID)})
				}
			}
			out = append(out, rule)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// anyApp is the app a required check names, 0 when it names none or names
// -1, which GitHub takes as any app.
func anyApp(id *int64) int64 {
	if id == nil || *id < 1 {
		return 0
	}
	return *id
}

// BranchProtection is a branch's legacy protection as GitHub sums it up to an
// account that can read the repository: whether it is enabled, and the checks
// it requires with the level it enforces them at, off when it does not.
type BranchProtection struct {
	Enabled     bool
	Enforcement string
	Checks      []RequiredCheck
}

// BranchProtection reads branch's legacy protection in repo from its read of
// the branch (GET repos/<repo>/branches/<branch>), which an account without
// the admin role its full read needs can make. A check the protection names
// only by its context, as protection set before GitHub named apps does, may
// be reported by any app.
func (c *Client) BranchProtection(repo, branch string) (*BranchProtection, error) {
	if _, err := repoVars(repo); err != nil {
		return nil, err
	}
	if branch == "" {
		return nil, errors.New("github: a read of a branch's protection names no branch")
	}
	raw, err := c.call("api", "--hostname", c.host, "repos/"+repo+"/branches/"+url.PathEscape(branch))
	if err != nil {
		return nil, err
	}
	var b struct {
		Name       string `json:"name"`
		Protection *struct {
			Enabled bool `json:"enabled"`
			Checks  *struct {
				Enforcement string   `json:"enforcement_level"`
				Contexts    []string `json:"contexts"`
				Checks      []struct {
					Context string `json:"context"`
					AppID   *int64 `json:"app_id"`
				} `json:"checks"`
			} `json:"required_status_checks"`
		} `json:"protection"`
	}
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, fmt.Errorf("github: the branch %s of %s did not decode: %w", branch, repo, err)
	}
	if b.Name == "" {
		return nil, fmt.Errorf("github: the read of the branch %s of %s names no branch", branch, repo)
	}
	out := &BranchProtection{}
	p := b.Protection
	if p == nil {
		return out, nil
	}
	out.Enabled = p.Enabled
	if p.Checks == nil {
		return out, nil
	}
	out.Enforcement = p.Checks.Enforcement
	for _, x := range p.Checks.Checks {
		out.Checks = append(out.Checks, RequiredCheck{Context: x.Context, AppID: anyApp(x.AppID)})
	}
	if len(p.Checks.Checks) == 0 {
		for _, ctx := range p.Checks.Contexts {
			out.Checks = append(out.Checks, RequiredCheck{Context: ctx})
		}
	}
	return out, nil
}

// Scopes reads the OAuth scopes of the token gh acts with on the host, which
// GitHub lists in the X-OAuth-Scopes header of its answers, here of GET
// rate_limit, which counts against no rate limit. listed is false when the
// answer carries no such header, as for a token GitHub issues to an app.
func (c *Client) Scopes() (scopes []string, listed bool, err error) {
	raw, err := c.call("api", "--hostname", c.host, "-i", "rate_limit")
	if err != nil {
		return nil, false, err
	}
	r := bufio.NewScanner(bytes.NewReader(raw))
	r.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	if !r.Scan() || !strings.HasPrefix(r.Text(), "HTTP/") {
		return nil, false, errors.New("github: the answer to the read of the token's scopes opens with no status line")
	}
	for r.Scan() {
		line := strings.TrimRight(r.Text(), "\r")
		if line == "" {
			break
		}
		name, value, ok := strings.Cut(line, ":")
		if !ok || !strings.EqualFold(strings.TrimSpace(name), "X-OAuth-Scopes") {
			continue
		}
		scopes = []string{}
		for _, s := range strings.Split(value, ",") {
			if s = strings.TrimSpace(s); s != "" {
				scopes = append(scopes, s)
			}
		}
		return scopes, true, nil
	}
	if err := r.Err(); err != nil {
		return nil, false, fmt.Errorf("github: the answer to the read of the token's scopes did not read: %w", err)
	}
	return nil, false, nil
}

const bypassQuery = `query($owner:String!,$name:String!,$number:Int!){
  repository(owner:$owner,name:$name){pullRequest(number:$number){viewerCanMergeAsAdmin}}}`

// CanBypass reports whether the account gh acts as can merge PR number in repo
// past the rules of its base, as GitHub states it for that account
// (viewerCanMergeAsAdmin: whether it "can bypass branch protections and merge
// the pull request immediately"). A merge request names no field that keeps it
// within the rules (MergePullRequestInput), so this is the read that says
// whether GitHub would check the rules against the city's merge.
func (c *Client) CanBypass(repo string, number int) (bool, error) {
	vars, err := prVars(repo, number)
	if err != nil {
		return false, err
	}
	var page struct {
		Repository *struct {
			PullRequest *struct {
				CanBypass bool `json:"viewerCanMergeAsAdmin"`
			} `json:"pullRequest"`
		} `json:"repository"`
	}
	if err := c.graphql(bypassQuery, vars, false, func(data json.RawMessage) error {
		return json.Unmarshal(data, &page)
	}); err != nil {
		return false, err
	}
	if page.Repository == nil || page.Repository.PullRequest == nil {
		return false, fmt.Errorf("github: %s holds no pull request %d", repo, number)
	}
	return page.Repository.PullRequest.CanBypass, nil
}

// StatusContext is one commit status at a commit: the context it reports
// under and its state, such as SUCCESS, PENDING or FAILURE.
type StatusContext struct {
	Context, State string
}

const statusQuery = `query($owner:String!,$name:String!,$oid:GitObjectID!){
  repository(owner:$owner,name:$name){object(oid:$oid){... on Commit{status{contexts{context state}}}}}}`

// StatusContexts reads the commit statuses at commit oid in repo, the latest
// of each context, as GitHub's combined status gives them. A commit with none
// has none.
func (c *Client) StatusContexts(repo, oid string) ([]StatusContext, error) {
	vars, err := repoVars(repo)
	if err != nil {
		return nil, err
	}
	if oid == "" {
		return nil, errors.New("github: a read of the commit statuses names no commit")
	}
	var page struct {
		Repository *struct {
			Object *struct {
				Status *struct {
					Contexts []StatusContext `json:"contexts"`
				} `json:"status"`
			} `json:"object"`
		} `json:"repository"`
	}
	if err := c.graphql(statusQuery, append(vars, "-f", "oid="+oid), false, func(data json.RawMessage) error {
		return json.Unmarshal(data, &page)
	}); err != nil {
		return nil, err
	}
	if page.Repository == nil || page.Repository.Object == nil {
		return nil, fmt.Errorf("github: %s holds no commit %s", repo, oid)
	}
	out := []StatusContext{}
	if s := page.Repository.Object.Status; s != nil {
		out = append(out, s.Contexts...)
	}
	return out, nil
}

// TreeFile is a file in a commit's tree: its path and the id of its contents.
type TreeFile struct {
	Path, Oid string
}

// TestMerge is the merge GitHub made to test whether a PR can merge, its
// potentialMergeCommit, and the PR's base's tip, each with the files directly
// in one directory of its tree. Commit is empty when GitHub holds no such
// merge, as while it computes one or for a PR that conflicts.
type TestMerge struct {
	Commit, BaseTip  string
	Files, BaseFiles []TreeFile
}

const testMergeQuery = `query($owner:String!,$name:String!,$number:Int!,$dir:String!){
  repository(owner:$owner,name:$name){pullRequest(number:$number){
    potentialMergeCommit{oid file(path:$dir){object{... on Tree{entries{name type oid}}}}}
    baseRef{target{... on Commit{oid file(path:$dir){object{... on Tree{entries{name type oid}}}}}}}}}}`

// TestMerge reads the merge GitHub tested for PR number in repo and the tip of
// its base, with the files directly in dir in each, such as .github/workflows,
// none where a commit holds no such directory.
func (c *Client) TestMerge(repo string, number int, dir string) (*TestMerge, error) {
	vars, err := prVars(repo, number)
	if err != nil {
		return nil, err
	}
	dir = strings.Trim(dir, "/")
	if dir == "" {
		return nil, errors.New("github: a read of a test merge's files names no directory")
	}
	type tree struct {
		Object *struct {
			Entries []struct {
				Name string `json:"name"`
				Type string `json:"type"`
				Oid  string `json:"oid"`
			} `json:"entries"`
		} `json:"object"`
	}
	type commit struct {
		Oid  string `json:"oid"`
		File *tree  `json:"file"`
	}
	var page struct {
		Repository *struct {
			PullRequest *struct {
				Merge   *commit `json:"potentialMergeCommit"`
				BaseRef *struct {
					Target *commit `json:"target"`
				} `json:"baseRef"`
			} `json:"pullRequest"`
		} `json:"repository"`
	}
	if err := c.graphql(testMergeQuery, append(vars, "-f", "dir="+dir), false, func(data json.RawMessage) error {
		return json.Unmarshal(data, &page)
	}); err != nil {
		return nil, err
	}
	if page.Repository == nil || page.Repository.PullRequest == nil {
		return nil, fmt.Errorf("github: %s holds no pull request %d", repo, number)
	}
	files := func(t *tree) []TreeFile {
		out := []TreeFile{}
		if t == nil || t.Object == nil {
			return out
		}
		for _, e := range t.Object.Entries {
			if e.Type == "blob" {
				out = append(out, TreeFile{Path: dir + "/" + e.Name, Oid: e.Oid})
			}
		}
		return out
	}
	p := page.Repository.PullRequest
	out := &TestMerge{Files: []TreeFile{}, BaseFiles: []TreeFile{}}
	if p.Merge != nil {
		out.Commit, out.Files = p.Merge.Oid, files(p.Merge.File)
	}
	if p.BaseRef == nil || p.BaseRef.Target == nil || p.BaseRef.Target.Oid == "" {
		return nil, fmt.Errorf("github: %s#%d names no base tip", repo, number)
	}
	out.BaseTip, out.BaseFiles = p.BaseRef.Target.Oid, files(p.BaseRef.Target.File)
	return out, nil
}

// BranchesHolding names, for each of files, every branch of repo whose tip
// holds that file at its path with its contents, across every page of the
// repository's branches. A file no branch holds maps to none.
func (c *Client) BranchesHolding(repo string, files []TreeFile) (map[TreeFile][]string, error) {
	vars, err := repoVars(repo)
	if err != nil {
		return nil, err
	}
	out := map[TreeFile][]string{}
	var paths []string
	for _, f := range files {
		if f.Path == "" || f.Oid == "" {
			return nil, fmt.Errorf("github: a file to find on the branches names no path or no contents: %+v", f)
		}
		out[f] = nil
		if !slices.Contains(paths, f.Path) {
			paths = append(paths, f.Path)
		}
	}
	if len(paths) == 0 {
		return out, nil
	}
	var decl, fields strings.Builder
	for i, p := range paths {
		fmt.Fprintf(&decl, ",$p%d:String!", i)
		fmt.Fprintf(&fields, " f%d:file(path:$p%d){oid}", i, i)
		vars = append(vars, "-f", fmt.Sprintf("p%d=%s", i, p))
	}
	query := `query($owner:String!,$name:String!,$endCursor:String` + decl.String() + `){
  repository(owner:$owner,name:$name){refs(refPrefix:"refs/heads/",first:100,after:$endCursor){
    pageInfo{hasNextPage endCursor} nodes{name target{... on Commit{` + fields.String() + `}}}}}}`
	err = c.graphql(query, vars, true, func(data json.RawMessage) error {
		var page struct {
			Repository *struct {
				Refs *connection[struct {
					Name   string                           `json:"name"`
					Target map[string]*struct{ Oid string } `json:"target"`
				}] `json:"refs"`
			} `json:"repository"`
		}
		if err := json.Unmarshal(data, &page); err != nil {
			return err
		}
		if page.Repository == nil || page.Repository.Refs == nil {
			return fmt.Errorf("the page holds no branches of %s", repo)
		}
		for _, n := range page.Repository.Refs.Nodes {
			for i, p := range paths {
				held := n.Target[fmt.Sprintf("f%d", i)]
				if held == nil {
					continue
				}
				f := TreeFile{Path: p, Oid: held.Oid}
				if _, wanted := out[f]; wanted {
					out[f] = append(out[f], n.Name)
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
