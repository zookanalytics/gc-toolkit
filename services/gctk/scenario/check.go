package scenario

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// Git reads this repository's objects.
type Git interface {
	// Archive is `git archive --format=tar <sha>`'s output: the tree at sha.
	Archive(sha string) (string, error)
	// Show is `git show <sha>`'s output: the commit's message and its diff.
	Show(sha string) (string, error)
}

// GitHub reads what anyone can read of this repository on GitHub.
type GitHub interface {
	// Visibility is the repository's visibility: public, private or internal.
	Visibility(repo string) (string, error)
	// Served is the full name of the commit sha names, which GitHub serves to
	// anyone by that name. A commit it does not serve returns an error that
	// wraps ErrNotServed.
	Served(repo, sha string) (string, error)
	// PullRequestPosts is the text of a pull request: its title and body, each
	// comment and review, and the message of each commit on its branch.
	PullRequestPosts(repo string, number int) ([]string, error)
}

// ErrNotServed is a commit GitHub does not serve, which a GitHub read wraps.
var ErrNotServed = errors.New("github serves no such commit")

// Beads reads beads from the store: *ledger.Ledger.
type Beads interface {
	Read(ids ...string) (*ledger.Snapshot, error)
	Comments(id string) ([]string, error)
}

// Text is a text a scenario's builder read: where it comes from and the text.
type Text struct {
	From, Body string
}

// ReadRecord reads the record at path, a transcript or a rollout. A record in
// JSON lines gives each string value its lines hold. A string that is itself
// JSON, such as a tool call's arguments or a tool's JSON answer, is given whole,
// as the agent read it, so a run that crosses its keys is read, and then each
// value it holds, so a run that crosses an escaped line break is read. Any other
// file is one text.
func ReadRecord(path string) ([]Text, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if !strings.HasSuffix(path, ".jsonl") {
		return []Text{{From: "record " + path, Body: string(data)}}, nil
	}
	var out []Text
	for n, line := range bytes.Split(data, []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var v any
		if err := json.Unmarshal(line, &v); err != nil {
			return nil, fmt.Errorf("%s:%d: a line of a JSON-lines record does not decode: %w", path, n+1, err)
		}
		from := fmt.Sprintf("record %s:%d", path, n+1)
		strings_(v, func(s string) { out = append(out, Text{From: from, Body: s}) })
	}
	return out, nil
}

// strings_ calls each with every string v holds, at any depth, and also with
// the strings a string holds when it is itself a JSON object or array.
func strings_(v any, each func(string)) {
	switch x := v.(type) {
	case string:
		each(x)
		if t := strings.TrimSpace(x); strings.HasPrefix(t, "{") || strings.HasPrefix(t, "[") {
			var inner any
			if json.Unmarshal([]byte(t), &inner) == nil {
				strings_(inner, each)
			}
		}
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			strings_(x[k], each)
		}
	case []any:
		for _, e := range x {
			strings_(e, each)
		}
	}
}

// ReadBeads reads the text of each bead ids names: its title, description,
// design, acceptance criteria, notes, close reason, the values of its metadata
// and each comment on it.
func ReadBeads(beads Beads, ids []string) ([]Text, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	snap, err := beads.Read(ids...)
	if err != nil {
		return nil, err
	}
	out := make([][]Text, len(ids))
	errs := make([]error, len(ids))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 8)
	for i, id := range ids {
		r, ok := snap.Record(id)
		if !ok {
			return nil, fmt.Errorf("the store holds no bead %s", id)
		}
		from := "bead " + id
		texts := []Text{
			{from, r.Title()}, {from, r.Description()}, {from, r.Design()},
			{from, r.AcceptanceCriteria()}, {from, r.Notes()}, {from, r.CloseReason()},
		}
		if !r.Metadata().IsZero() {
			raw, err := json.Marshal(r.Metadata())
			if err != nil {
				return nil, fmt.Errorf("the metadata of %s does not encode: %w", id, err)
			}
			var v any
			if err := json.Unmarshal(raw, &v); err != nil {
				return nil, fmt.Errorf("the metadata of %s does not decode: %w", id, err)
			}
			strings_(v, func(s string) { texts = append(texts, Text{from, s}) })
		}
		out[i] = texts
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			comments, err := beads.Comments(id)
			if err != nil {
				errs[i] = err
				return
			}
			for _, c := range comments {
				out[i] = append(out[i], Text{from + " (a comment)", c})
			}
		}()
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	var all []Text
	for _, texts := range out {
		all = append(all, texts...)
	}
	return all, nil
}

// Checker checks scenarios against their sources.
type Checker struct {
	Git     Git
	GitHub  GitHub
	Secrets Scanner
	// Repo is this repository on GitHub, owner/name.
	Repo string
}

// Result is the check of one scenario.
type Result struct {
	Name string
	// Shared is how many of its runs a private source holds, and Held how many
	// of those a public source it names holds.
	Shared, Held int
	// Refused is each stretch of runs a private source holds and no public
	// source it names holds.
	Refused []Stretch
	// Marked is each stretch of runs its task shares with a passage its
	// failing proof marks.
	Marked []Stretch
	// Secrets is each secret its files hold.
	Secrets []Secret
	// Unserved is each public source it names that anyone cannot read, so it
	// holds no run.
	Unserved []string
	// Unmarked is set when its failing proof marks no passage.
	Unmarked bool
}

// Passed reports whether the scenario passed the check.
func (r *Result) Passed() bool {
	return len(r.Refused) == 0 && len(r.Marked) == 0 && len(r.Secrets) == 0 && !r.Unmarked
}

// Stretch is consecutive runs of a scenario's file: the file, the line the
// first starts on, how many runs, their words, and the source they are shared
// with.
type Stretch struct {
	File  string
	Line  int
	Runs  int
	Words string
	From  string
}

// Secret is a secret a scenario's file holds: the file, its line, and the
// secret scanner's rule that found it.
type Secret struct {
	File string
	Line int
	Rule string
}

// SourceError is a source the check could not read, so it gave no verdict.
type SourceError struct {
	Source string
	Err    error
}

func (e *SourceError) Error() string { return fmt.Sprintf("%s could not be read: %v", e.Source, e.Err) }

func (e *SourceError) Unwrap() error { return e.Err }

// Check compares each scenario with private, the texts its builder read for
// any scenario of the change, and reads the public sources each names for the
// runs it shares with them. A source it cannot read returns a *SourceError.
func (c *Checker) Check(scenarios []*Scenario, private []Text) ([]Result, error) {
	all := runSet{}
	for _, s := range scenarios {
		for _, f := range s.Files {
			for h, rs := range runsOf(f.Text) {
				for _, r := range rs {
					all.add(r, h)
				}
			}
		}
	}
	from := map[string]string{}
	for _, t := range private {
		all.scan(t.Body, func(run string) {
			if _, ok := from[run]; !ok {
				from[run] = t.From
			}
		})
	}

	// shared is each scenario's runs that a private source holds, and held
	// the runs of those that a public source it names holds.
	shared := make([]runSet, len(scenarios))
	held := make([]map[string]bool, len(scenarios))
	readers := map[Source][]int{}
	for i, s := range scenarios {
		shared[i], held[i] = runSet{}, map[string]bool{}
		for _, f := range s.Files {
			ws := split(f.Text)
			for j := 0; j+Size <= len(ws); j++ {
				run := runAt(ws, j)
				if _, ok := from[run]; ok {
					shared[i].add(run, hashAt(ws, j))
				}
			}
		}
		if len(shared[i]) == 0 {
			continue
		}
		for _, src := range s.Public {
			readers[src] = append(readers[src], i)
		}
	}
	unserved := map[Source]string{}
	if len(readers) > 0 {
		vis, err := c.GitHub.Visibility(c.Repo)
		if err != nil {
			return nil, &SourceError{Source: c.Repo + " on GitHub", Err: err}
		}
		for _, src := range sortedSources(readers) {
			if vis != "public" {
				unserved[src] = fmt.Sprintf("%s: %s is %s on GitHub", src, c.Repo, vis)
				continue
			}
			texts, why, err := c.read(src)
			if err != nil {
				return nil, &SourceError{Source: src.String(), Err: err}
			}
			if why != "" {
				unserved[src] = fmt.Sprintf("%s: %s", src, why)
				continue
			}
			for _, i := range readers[src] {
				for _, t := range texts {
					shared[i].scan(t, func(run string) { held[i][run] = true })
				}
			}
		}
	}

	out := make([]Result, len(scenarios))
	for i, s := range scenarios {
		r := Result{Name: s.Name}
		for _, rs := range shared[i] {
			r.Shared += len(rs)
			for _, run := range rs {
				if held[i][run] {
					r.Held++
				}
			}
		}
		for _, src := range s.Public {
			if why, ok := unserved[src]; ok && len(shared[i]) > 0 {
				r.Unserved = append(r.Unserved, why)
			}
		}
		for _, f := range s.Files {
			r.Refused = append(r.Refused, stretches(f, func(run string) (string, bool) {
				if _, ok := from[run]; !ok || held[i][run] {
					return "", false
				}
				return from[run], true
			})...)
		}
		secrets, err := secretsOf(c.Secrets, s)
		if err != nil {
			return nil, err
		}
		r.Secrets = secrets
		r.Unmarked = len(s.Failing) == 0
		r.Marked = Leaks(s)
		out[i] = r
	}
	return out, nil
}

// Leaks is each stretch of runs the scenario's task shares with a passage its
// failing proof marks: the agent's own write of the failing text, which would
// make every run copy it.
func Leaks(s *Scenario) []Stretch {
	marked := runSet{}
	for _, p := range s.Failing {
		for h, rs := range runsOf(p.Text) {
			for _, r := range rs {
				marked.add(r, h)
			}
		}
	}
	task, _ := s.File("task.txt")
	return stretches(File{Name: "task.txt", Text: task}, func(run string) (string, bool) {
		if _, ok := marked.match(split(run), 0); ok {
			return "the passage proof-fail.txt marks", true
		}
		return "", false
	})
}

// stretches groups the runs of f that refuse reports, with the source refuse
// names for the first of each, into stretches of consecutive runs.
func stretches(f File, refuse func(run string) (string, bool)) []Stretch {
	ws := split(f.Text)
	var out []Stretch
	last := -2
	for i := 0; i+Size <= len(ws); i++ {
		src, ok := refuse(runAt(ws, i))
		if !ok {
			continue
		}
		if i == last+1 {
			st := &out[len(out)-1]
			st.Runs++
			st.Words += " " + ws[i+Size-1].text
		} else {
			out = append(out, Stretch{File: f.Name, Line: ws[i].line, Runs: 1, Words: runAt(ws, i), From: src})
		}
		last = i
	}
	return out
}

func sortedSources(m map[Source][]int) []Source {
	out := make([]Source, 0, len(m))
	for s := range m {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].String() < out[j].String() })
	return out
}

// read reads a public source's texts. A source anyone cannot read returns why
// in place of its texts.
func (c *Checker) read(src Source) (texts []string, why string, err error) {
	switch src.Kind {
	case "pr":
		n, _ := strconv.Atoi(src.Ref)
		posts, err := c.GitHub.PullRequestPosts(c.Repo, n)
		return posts, "", err
	case "tree", "commit":
		full, err := c.GitHub.Served(c.Repo, src.Ref)
		if errors.Is(err, ErrNotServed) {
			return nil, "GitHub does not serve the commit", nil
		}
		if err != nil {
			return nil, "", err
		}
		if src.Kind == "commit" {
			shown, err := c.Git.Show(full)
			return []string{shown}, "", err
		}
		archive, err := c.Git.Archive(full)
		if err != nil {
			return nil, "", err
		}
		texts, err := tarTexts(archive)
		return texts, "", err
	}
	return nil, "", fmt.Errorf("no source of kind %q", src.Kind)
}

// tarTexts returns the text of each regular file a tar archive holds, leaving
// out a file whose opening bytes hold a NUL, which is no text.
func tarTexts(archive string) ([]string, error) {
	tr := tar.NewReader(strings.NewReader(archive))
	var out []string
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("the tree's archive does not read: %w", err)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			return nil, fmt.Errorf("%s in the tree's archive does not read: %w", filepath.Clean(h.Name), err)
		}
		if bytes.IndexByte(b[:min(len(b), 8000)], 0) >= 0 {
			continue
		}
		out = append(out, string(b))
	}
}
