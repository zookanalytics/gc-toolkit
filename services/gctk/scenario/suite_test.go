package scenario

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// filePath is a promptfoo file reference to a scenario's file.
var filePath = regexp.MustCompile(`file://(scenarios/[^\s'"]+)`)

// TestSuite holds every scenario of the suite at promptfoo/scenarios to what a
// run reads: each part present, its test naming its lesson, its agent class and
// its tools and leaving its model to the run, its failing proof marking a
// passage its task shares no run with, its rule's anchor in its class's render,
// or the files it names, at this commit, and each file its tests name its own.
func TestSuite(t *testing.T) {
	suite := suiteDir(t)
	root := filepath.Dir(filepath.Dir(suite))
	entries, err := os.ReadDir(suite)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("the suite holds no scenario")
	}
	for _, e := range entries {
		if !e.IsDir() {
			t.Errorf("%s: the suite's directory holds a file, where it holds a directory for each scenario", e.Name())
			continue
		}
		t.Run(e.Name(), func(t *testing.T) {
			s, err := Load(filepath.Join(suite, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			if s.Lesson == "" || s.Role == "" {
				t.Errorf("test.yaml names no lesson or no agent class: lesson %q, role %q", s.Lesson, s.Role)
			}
			if s.Tools == "" {
				t.Error("test.yaml states no tools")
			}
			if s.Model != "" {
				t.Errorf("test.yaml names the model %s, which the run takes from Gas City", s.Model)
			}
			if len(s.Failing) == 0 {
				t.Error("proof-fail.txt marks no passage")
			}
			for _, st := range Leaks(s) {
				t.Errorf("%s:%d shares %d words with the passage proof-fail.txt marks: %s", st.File, st.Line, st.Runs+Size-1, st.Words)
			}
			if len(s.Named) > 0 {
				for _, f := range s.Named {
					if _, err := os.Stat(filepath.Join(root, f)); err != nil {
						t.Errorf("test.yaml names %s, which this commit does not hold", f)
					}
				}
			} else if s.Role != "" {
				render, err := os.ReadFile(filepath.Join(root, "generated", "seed-audit", "agents", s.Role+".render.md"))
				if err != nil {
					t.Fatalf("no render of %s: %v", s.Role, err)
				}
				if !strings.Contains("\n"+string(render), "\n<!-- rule:"+s.Lesson+" ") {
					t.Errorf("the render of %s holds no anchor of rule %s", s.Role, s.Lesson)
				}
			}
			for _, part := range []string{"test.yaml", "proofs.yaml"} {
				text, _ := s.File(part)
				for _, m := range filePath.FindAllStringSubmatch(text, -1) {
					if !strings.HasPrefix(m[1], "scenarios/"+s.Name+"/") {
						t.Errorf("%s names %s, a file of another scenario", part, m[1])
					} else if _, err := os.Stat(filepath.Join(filepath.Dir(suite), m[1])); err != nil {
						t.Errorf("%s names %s, which the scenario does not hold", part, m[1])
					}
				}
			}
		})
	}
}

// TestTheSuiteRunsATestOnceForEachRunAskedFor holds the suite's config to
// turning promptfoo's var expansion off for every test. A scenario that names
// its files gives vars.files a list, and promptfoo runs a test whose var is a
// list once for each of its items unless the test's options turn that off, so
// each side's count would be over that many times the runs asked for.
func TestTheSuiteRunsATestOnceForEachRunAskedFor(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(suiteDir(t)), "promptfooconfig.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		DefaultTest struct {
			Options struct {
				DisableVarExpansion bool `yaml:"disableVarExpansion"`
			} `yaml:"options"`
		} `yaml:"defaultTest"`
	}
	if err := yaml.Unmarshal(raw, &config); err != nil {
		t.Fatal(err)
	}
	if !config.DefaultTest.Options.DisableVarExpansion {
		t.Error("promptfooconfig.yaml's defaultTest leaves var expansion on, so a test whose vars.files lists several files runs once for each of them")
	}
}
