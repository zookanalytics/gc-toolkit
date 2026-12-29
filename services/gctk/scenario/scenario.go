// Package scenario reads a lesson's scenarios, the directories of the suite
// under promptfoo/scenarios, and checks each one before the push that
// publishes it. The check refuses a run of words a scenario shares with what
// its builder read unless a public source the scenario names holds the run,
// a run its task shares with the passage its failing proof marks, and a
// secret in any of its files.
package scenario

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Parts is each file a scenario's directory holds, by name: its task, its
// judge, its failing and passing proofs, and its two promptfoo tests.
var Parts = []string{"task.txt", "judge.txt", "proof-fail.txt", "proof-pass.txt", "test.yaml", "proofs.yaml"}

// The marks around each passage of a failing proof that its judge fails.
const (
	openMark  = "<!-- failing -->"
	closeMark = "<!-- /failing -->"
)

// Scenario is one scenario's directory as the check and the suite's test read
// it.
type Scenario struct {
	// Dir is the directory, and Name its base name.
	Dir, Name string
	// Files is each file the directory holds, by name.
	Files []File
	// Lesson, Role and Tools are the test's vars: the lesson it tests, the
	// agent class it runs on, and the tools a run gives the agent.
	Lesson, Role, Tools string
	// Named is the files the test names, for a fix that is no anchored rule.
	Named []string
	// Model is the model the test names, which a scenario leaves to the run.
	Model string
	// Public is each public source the test names under metadata.public.
	Public []Source
	// Failing is each passage the failing proof marks.
	Failing []Passage
}

// File is a file of a scenario: its name and its text.
type File struct {
	Name, Text string
}

// Passage is a passage of a file: the line it starts on and its text.
type Passage struct {
	Line int
	Text string
}

// Source is a public source a scenario names, such as "tree 5450c40e2": this
// repository's tree at a commit (tree), a commit's message and diff (commit),
// or a pull request's posts and the messages of its commits (pr).
type Source struct {
	Kind, Ref string
}

func (s Source) String() string { return s.Kind + " " + s.Ref }

var commitName = regexp.MustCompile(`^[0-9a-f]{7,40}$`)

// ParseSource reads one entry of a test's metadata.public.
func ParseSource(entry string) (Source, error) {
	kind, ref, ok := strings.Cut(strings.TrimSpace(entry), " ")
	ref = strings.TrimSpace(ref)
	switch {
	case !ok:
	case kind == "pr":
		if n, err := strconv.Atoi(ref); err == nil && n > 0 {
			return Source{kind, ref}, nil
		}
	case kind == "tree" || kind == "commit":
		if commitName.MatchString(ref) {
			return Source{kind, ref}, nil
		}
	}
	return Source{}, fmt.Errorf("%q is no public source: give pr <number>, commit <sha> or tree <sha>", entry)
}

// test is the part of a scenario's test.yaml the check reads: promptfoo's
// test case, of which the file holds one.
type test struct {
	Description string `yaml:"description"`
	Vars        struct {
		Lesson string   `yaml:"lesson"`
		Role   string   `yaml:"role"`
		Tools  string   `yaml:"tools"`
		Files  []string `yaml:"files"`
		Model  string   `yaml:"model"`
	} `yaml:"vars"`
	Metadata struct {
		Public []string `yaml:"public"`
	} `yaml:"metadata"`
}

// Load reads the scenario in dir. A directory that holds anything but files,
// such as a directory or a link, whose files the check would not read, that
// lacks one of Parts, whose test.yaml does not hold one test case described by
// the directory's name,
// whose proofs.yaml does not describe its failing and passing proofs by that
// name, or whose failing proof's marks do not pair up, returns an error that
// says so.
func Load(dir string) (*Scenario, error) {
	s := &Scenario{Dir: dir, Name: filepath.Base(dir)}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if !e.Type().IsRegular() {
			return nil, fmt.Errorf("%s holds %s, which is not a file: a scenario's directory holds only files, each of which the check reads", s.Name, e.Name())
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		s.Files = append(s.Files, File{Name: e.Name(), Text: string(b)})
	}
	sort.Slice(s.Files, func(i, j int) bool { return s.Files[i].Name < s.Files[j].Name })
	for _, part := range Parts {
		if _, ok := s.File(part); !ok {
			return nil, fmt.Errorf("%s holds no %s", s.Name, part)
		}
	}
	raw, _ := s.File("test.yaml")
	var tests []test
	if err := yaml.Unmarshal([]byte(raw), &tests); err != nil {
		return nil, fmt.Errorf("%s/test.yaml does not parse: %w", s.Name, err)
	}
	if len(tests) != 1 {
		return nil, fmt.Errorf("%s/test.yaml holds %d test cases, where a scenario's holds one", s.Name, len(tests))
	}
	t := tests[0]
	// A check filters a scenario's runs by its tests' descriptions and reads
	// each result's scenario from them.
	if t.Description != s.Name {
		return nil, fmt.Errorf("%s/test.yaml's test is described %q, where a scenario's test takes its directory's name", s.Name, t.Description)
	}
	raw, _ = s.File("proofs.yaml")
	var proofs []struct {
		Description string `yaml:"description"`
	}
	if err := yaml.Unmarshal([]byte(raw), &proofs); err != nil {
		return nil, fmt.Errorf("%s/proofs.yaml does not parse: %w", s.Name, err)
	}
	if len(proofs) != 2 || proofs[0].Description != s.Name+failingProof || proofs[1].Description != s.Name+passingProof {
		return nil, fmt.Errorf("%s/proofs.yaml's tests are not described %q and %q", s.Name, s.Name+failingProof, s.Name+passingProof)
	}
	s.Lesson, s.Role, s.Tools, s.Named, s.Model = t.Vars.Lesson, t.Vars.Role, t.Vars.Tools, t.Vars.Files, t.Vars.Model
	for _, entry := range t.Metadata.Public {
		src, err := ParseSource(entry)
		if err != nil {
			return nil, fmt.Errorf("%s/test.yaml: %w", s.Name, err)
		}
		s.Public = append(s.Public, src)
	}
	proof, _ := s.File("proof-fail.txt")
	if s.Failing, err = marked(proof); err != nil {
		return nil, fmt.Errorf("%s/proof-fail.txt: %w", s.Name, err)
	}
	return s, nil
}

// Anchored is whether the scenario tests an anchored rule, which its run
// without the rule takes out of its class's render, rather than a fix that
// names the files it changed.
func (s *Scenario) Anchored() bool { return len(s.Named) == 0 }

// File returns the text of the scenario's file name, and whether it has one.
func (s *Scenario) File(name string) (string, bool) {
	for _, f := range s.Files {
		if f.Name == name {
			return f.Text, true
		}
	}
	return "", false
}

// marked returns each passage between a failing proof's marks.
func marked(text string) ([]Passage, error) {
	var out []Passage
	rest, offset := text, 0
	for {
		open := strings.Index(rest, openMark)
		stray := strings.Index(rest, closeMark)
		if open < 0 {
			if stray >= 0 {
				return nil, errors.New("a closing mark has no opening mark")
			}
			return out, nil
		}
		if stray >= 0 && stray < open {
			return nil, errors.New("a closing mark has no opening mark")
		}
		start := open + len(openMark)
		end := strings.Index(rest[start:], closeMark)
		if end < 0 {
			return nil, errors.New("an opening mark has no closing mark")
		}
		body := rest[start : start+end]
		if strings.Contains(body, openMark) {
			return nil, errors.New("an opening mark sits inside a marked passage")
		}
		line := 1 + strings.Count(text[:offset+start], "\n")
		out = append(out, Passage{Line: line, Text: body})
		next := start + end + len(closeMark)
		rest, offset = rest[next:], offset+next
	}
}
