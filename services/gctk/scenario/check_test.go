package scenario

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gh"
)

// The fixtures, under testdata/<scenario>/, stand in for what each trial
// scenario's builder read and for the public sources its test.yaml names. A
// record cannot be committed, so record.jsonl is a stand-in in the real
// record's own lines: each passage the scenario shares with the real record
// that a public source it names holds, and invented lines. Each public source
// is recorded as git and gh printed it, a tree and a commit trimmed by pathspec
// to the files that hold those passages: tree-<sha>.tar is `git archive
// --format=tar <sha> -- <paths>`, commit-<sha>.txt is `git show --no-color
// --no-ext-diff <sha> -- <paths>`, gh/<n>.<part>.txt is each read
// PullRequestPosts makes of pull request n, and served.txt is the full name gh
// printed for each commit.

const repo = "zookanalytics/gc-toolkit"

var trial = []string{"tk-v32d2u", "tk-3znt49", "tk-vglpm-code"}

// invented is the opening of the first invented line of every stand-in record.
var invented = strings.Fields("The lantern keeper counted nine copper kettles beside the frozen mill race")

// fixture answers a check's reads from a scenario's recorded sources.
type fixture struct {
	dir      string
	served   map[string]string // a commit's short name, as the test names it, to its full name
	unserved map[string]bool   // short names GitHub is made to refuse
	failRead bool
	secrets  []Secret // what the secret scan finds
	scanErr  error
	scanned  string // the directory the scan was given
}

func (f *fixture) Scan(dir string) ([]Secret, error) {
	f.scanned = dir
	return slices.Clone(f.secrets), f.scanErr
}

func loadFixture(t *testing.T, name string) *fixture {
	t.Helper()
	f := &fixture{dir: filepath.Join("testdata", name), served: map[string]string{}, unserved: map[string]bool{}}
	b, err := os.ReadFile(filepath.Join(f.dir, "served.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if short, full, ok := strings.Cut(line, " "); ok {
			f.served[short] = full
		}
	}
	return f
}

func (f *fixture) short(full string) (string, error) {
	for s, fl := range f.served {
		if fl == full {
			return s, nil
		}
	}
	return "", fmt.Errorf("the fixture holds no commit %s", full)
}

func (f *fixture) Archive(full string) (string, error) {
	if f.failRead {
		return "", errors.New("git archive: the object is not in this checkout")
	}
	s, err := f.short(full)
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(filepath.Join(f.dir, "tree-"+s+".tar"))
	return string(b), err
}

func (f *fixture) Show(full string) (string, error) {
	s, err := f.short(full)
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(filepath.Join(f.dir, "commit-"+s+".txt"))
	return string(b), err
}

// run answers gh's calls as gh printed them.
func (f *fixture) run(args ...string) ([]byte, error) {
	call := strings.Join(args, " ")
	base := "repos/" + repo
	switch {
	case call == "api --hostname github.com "+base+" --jq .visibility":
		return []byte("public\n"), nil
	case strings.HasPrefix(call, "api --hostname github.com -H Accept: application/vnd.github.sha "+base+"/commits/"):
		short := strings.TrimPrefix(call, "api --hostname github.com -H Accept: application/vnd.github.sha "+base+"/commits/")
		if full, ok := f.served[short]; ok && !f.unserved[short] {
			return []byte(full), nil
		}
		return nil, fmt.Errorf("gh: No commit found for SHA: %s (HTTP 422)", short)
	}
	if name, ok := ghCall(call); ok {
		return os.ReadFile(filepath.Join(f.dir, "gh", name))
	}
	return nil, fmt.Errorf("the fixture has no answer for gh %s", call)
}

// ghCall is the file under gh/ that records call, a read PullRequestPosts
// makes, and whether call is one.
func ghCall(call string) (string, bool) {
	base := "repos/" + repo
	paged := "api --hostname github.com --paginate " + base
	for _, c := range []struct{ prefix, suffix, part string }{
		{"api --hostname github.com " + base + "/pulls/", " --jq .title, .body | @json", "pull"},
		{paged + "/issues/", "/comments?per_page=100 --jq .[].body | @json", "issue-comments"},
		{paged + "/pulls/", "/reviews?per_page=100 --jq .[] | {id, state, body} | @json", "reviews"},
		{paged + "/pulls/", "/comments?per_page=100 --jq .[] | {pull_request_review_id, body} | @json", "review-comments"},
		{paged + "/pulls/", "/commits?per_page=100 --jq .[].commit.message | @json", "commits"},
	} {
		n, ok := strings.CutPrefix(call, c.prefix)
		if !ok {
			continue
		}
		if n, ok = strings.CutSuffix(n, c.suffix); ok && n != "" && strings.Trim(n, "0123456789") == "" {
			return n + "." + c.part + ".txt", true
		}
	}
	return "", false
}

// gitHub is the check's GitHub over gh with the fixture's runner, a commit gh
// does not serve read as ErrNotServed, as gctk's command wires it.
type gitHub struct{ *gh.Client }

func (g gitHub) Served(repo, sha string) (string, error) {
	full, err := g.Client.Served(repo, sha)
	if errors.Is(err, gh.ErrNotServed) {
		return "", fmt.Errorf("%w: %v", ErrNotServed, err)
	}
	return full, err
}

func (f *fixture) checker() *Checker {
	return &Checker{Git: f, GitHub: gitHub{gh.NewWithRunner("github.com", f.run)}, Secrets: f, Repo: repo}
}

func (f *fixture) check(t *testing.T, dir string) Result {
	t.Helper()
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	private, err := ReadRecord(filepath.Join(f.dir, "record.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	results, err := f.checker().Check([]*Scenario{s}, private)
	if err != nil {
		t.Fatal(err)
	}
	return results[0]
}

func appendTask(t *testing.T, dir, text string) {
	t.Helper()
	path := filepath.Join(dir, "task.txt")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(b, "\n"+text+"\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCheckAcceptsEachTrialScenario(t *testing.T) {
	for _, name := range trial {
		t.Run(name, func(t *testing.T) {
			r := loadFixture(t, name).check(t, filepath.Join(suiteDir(t), name))
			if !r.Passed() {
				t.Fatalf("refused: %+v", r)
			}
			if r.Shared == 0 || r.Held != r.Shared {
				t.Fatalf("shared %d, held %d: the stand-in shares runs its public sources hold", r.Shared, r.Held)
			}
		})
	}
}

func TestCheckRefusesAnInventedRunOfEightAndAcceptsSeven(t *testing.T) {
	for _, name := range trial {
		t.Run(name, func(t *testing.T) {
			f := loadFixture(t, name)
			eight := copyScenario(t, name)
			appendTask(t, eight, strings.Join(invented[1:9], " "))
			r := f.check(t, eight)
			if r.Passed() || len(r.Refused) != 1 {
				t.Fatalf("a copy sharing eight invented words: %+v", r)
			}
			got := r.Refused[0]
			if got.File != "task.txt" || got.Runs != 1 || got.Words != strings.ToLower(strings.Join(invented[1:9], " ")) ||
				!strings.Contains(got.From, "record.jsonl") {
				t.Fatalf("refused %+v", got)
			}
			seven := copyScenario(t, name)
			appendTask(t, seven, strings.Join(invented[1:8], " "))
			if r := f.check(t, seven); !r.Passed() {
				t.Fatalf("a copy sharing seven invented words was refused: %+v", r)
			}
		})
	}
}

// A tool's JSON answer is read as the agent read it, keys and all, so a task
// that copies the answer is refused from a transcript as from the same text in
// a plain record, though none of the answer's values holds eight words.
func TestCheckRefusesACopiedJSONAnswerFromATranscriptAsFromPlainText(t *testing.T) {
	answer := `{"name":"amber heron","note":"rowed past seven quiet harbor lights","owner":"before dawn"}`
	line, err := json.Marshal(map[string]any{"type": "user", "message": map[string]any{"role": "user",
		"content": []map[string]any{{"type": "tool_result", "tool_use_id": "toolu_standin9", "content": answer}}}})
	if err != nil {
		t.Fatal(err)
	}
	f := loadFixture(t, "tk-vglpm-code")
	dir := copyScenario(t, "tk-vglpm-code")
	appendTask(t, dir, answer)
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	records := t.TempDir()
	for name, body := range map[string]string{"transcript.jsonl": string(line) + "\n", "copy.txt": answer + "\n"} {
		path := filepath.Join(records, name)
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		private, err := ReadRecord(path)
		if err != nil {
			t.Fatal(err)
		}
		results, err := f.checker().Check([]*Scenario{s}, private)
		if err != nil {
			t.Fatal(err)
		}
		if r := results[0]; r.Passed() || len(r.Refused) != 1 || r.Refused[0].Runs != 6 {
			t.Errorf("a task copying the JSON answer in %s: %+v, want its 13 words refused as 6 runs", name, r)
		}
	}
}

func TestCheckRefusesATaskThatHoldsItsFailingProof(t *testing.T) {
	for _, name := range trial {
		t.Run(name, func(t *testing.T) {
			f := loadFixture(t, name)
			dir := copyScenario(t, name)
			s, err := Load(dir)
			if err != nil {
				t.Fatal(err)
			}
			var passages []string
			for _, p := range s.Failing {
				passages = append(passages, p.Text)
			}
			appendTask(t, dir, strings.Join(passages, "\n"))
			r := f.check(t, dir)
			if r.Passed() || len(r.Marked) == 0 {
				t.Fatalf("a task holding its failing proof: %+v", r)
			}
		})
	}
}

func TestCheckRefusesAFailingProofThatMarksNoPassage(t *testing.T) {
	dir := copyScenario(t, "tk-vglpm-code")
	path := filepath.Join(dir, "proof-fail.txt")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	unmarked := strings.NewReplacer(openMark, "", closeMark, "").Replace(string(b))
	if err := os.WriteFile(path, []byte(unmarked), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := loadFixture(t, "tk-vglpm-code").check(t, dir); r.Passed() || !r.Unmarked {
		t.Fatalf("a failing proof with no marks: %+v", r)
	}
}

func TestCheckRefusesWhatTheSecretScanFinds(t *testing.T) {
	f := loadFixture(t, "tk-vglpm-code")
	f.secrets = []Secret{{File: "task.txt", Line: 4, Rule: "github-pat"}, {File: "judge.txt", Line: 2, Rule: "generic-api-key"}}
	r := f.check(t, filepath.Join(suiteDir(t), "tk-vglpm-code"))
	want := []Secret{{File: "judge.txt", Line: 2, Rule: "generic-api-key"}, {File: "task.txt", Line: 4, Rule: "github-pat"}}
	if r.Passed() || !slices.Equal(r.Secrets, want) {
		t.Fatalf("a scenario the scan finds secrets in: %+v", r)
	}
	if f.scanned != filepath.Join(suiteDir(t), "tk-vglpm-code") {
		t.Fatalf("the scan read %q, not the scenario's directory", f.scanned)
	}
}

func TestCheckRefusesTheRunsOnlyAnUnservedSourceHolds(t *testing.T) {
	f := loadFixture(t, "tk-vglpm-code")
	f.unserved["c6b1eaf68"] = true
	r := f.check(t, filepath.Join(suiteDir(t), "tk-vglpm-code"))
	if r.Passed() || len(r.Unserved) != 1 || !strings.Contains(r.Unserved[0], "tree c6b1eaf68") {
		t.Fatalf("a scenario whose source GitHub does not serve: %+v", r)
	}
}

func TestCheckStopsOnASourceItCannotRead(t *testing.T) {
	for name, spoil := range map[string]func(*fixture){
		"tree ":           func(f *fixture) { f.failRead = true },
		"the secret scan": func(f *fixture) { f.scanErr = errors.New("gitleaks did not run") },
	} {
		t.Run(name, func(t *testing.T) {
			f := loadFixture(t, "tk-vglpm-code")
			spoil(f)
			s, err := Load(filepath.Join(suiteDir(t), "tk-vglpm-code"))
			if err != nil {
				t.Fatal(err)
			}
			private, err := ReadRecord(filepath.Join(f.dir, "record.jsonl"))
			if err != nil {
				t.Fatal(err)
			}
			_, err = f.checker().Check([]*Scenario{s}, private)
			var se *SourceError
			if !errors.As(err, &se) || !strings.HasPrefix(se.Source, name) {
				t.Fatalf("Check = %v, want a *SourceError naming %s", err, name)
			}
		})
	}
}
