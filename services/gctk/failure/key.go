package failure

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// testFunc is the test functions a key names: Go's Test, Benchmark, Example and
// Fuzz functions, and a pytest function, which opens test_.
var testFunc = regexp.MustCompile(`^((Test|Benchmark|Example|Fuzz)[A-Za-z0-9_]*|test_[A-Za-z0-9_]*)$`)

// linterName is a linter's name as a key spells it.
var linterName = regexp.MustCompile(`^[a-z0-9][a-z0-9._+-]*$`)

// leadingLine is a trailing :<line>[:<col>] on a path, from its first colon
// that a digit follows to its end.
var leadingLine = regexp.MustCompile(`:[0-9].*$`)

// Keys derives a failure's key. A failing test function is its own key, cut at
// the first `/` because two gates often trip different Go subtests of one
// function. A failure with no test function, such as a suite file, a package or
// a build target, is its repo-relative path. A lint finding is the linter's name
// alone, so a linter red on a base branch is one tracker, whatever files, lines
// and codes it reports there, and one fix clears it.
//
// While a linter's tracker is open, a later failure of that linter joins it
// instead of getting its own, so a tracker a person holds also holds every
// later failure of that linter in its rig. Nothing alerts on that. The tracker
// shows it from the next pre-flight or self-review that lints in the rig, which
// confirms on the tracker naming the files it saw (mol-polecat-work's
// preflight-tests and self-review), and its fix waits for the hold to lift.
//
// Top is the toplevel of the checkout the caller works in, which an absolute
// path is read against, and reports false when it works in none. A nil Top
// works in none.
type Keys struct {
	Top func() (string, bool)
}

// Test is the key of a failing test: its function, from the function's name or
// a pasted `--- FAIL: TestFoo/case` line, cut at the first `/`.
func (Keys) Test(name string) (string, error) {
	n := name
	if _, after, found := strings.Cut(n, "--- FAIL: "); found {
		n = after
	}
	n = strings.TrimLeftFunc(n, unicode.IsSpace)
	if i := strings.IndexFunc(n, unicode.IsSpace); i >= 0 {
		n = n[:i]
	}
	n, _, _ = strings.Cut(n, "/")
	if !testFunc.MatchString(n) {
		return "", fmt.Errorf("--test takes a test function, such as TestFoo or a pasted '--- FAIL: TestFoo/case' line (got '%s'). A failing suite file, package or build target is --target <path>", name)
	}
	return n, nil
}

// Target is the key of a failure with no test function: its path, spelled
// repo-relative.
func (k Keys) Target(path string) (string, error) {
	p, ok := k.normPath(path)
	if !ok {
		return "", fmt.Errorf("--target takes a repo-relative path (got '%s')", path)
	}
	return p, nil
}

// Lint is the key of a lint finding: the linter or learned rule that reported
// it, lower case, with its words joined by hyphens, so "ShellCheck" and "go vet"
// each have one spelling. A path, when one is given, is the repo-relative path
// of a file the linter flagged: it is checked and left out of the key.
func (k Keys) Lint(linter string, path ...string) (string, error) {
	l, ok := lintName(linter)
	if !ok {
		return "", fmt.Errorf("--lint takes the linter or learned rule that reported the finding, such as shellcheck (got '%s')", linter)
	}
	for _, p := range path {
		if _, ok := k.normPath(p); !ok {
			return "", fmt.Errorf("a path after --lint's linter is the repo-relative path of a file it flagged (got '%s')", p)
		}
	}
	return l, nil
}

// Valid reports whether key is one Keys could have derived: a test function, or
// a path in its repo-relative spelling, which is also how a linter's name is
// spelled. A hand-typed token, such as a prose summary or a shellcheck code
// list, is refused, because the stamp match is exact and a token derived any
// other way never meets the tracker.
func (k Keys) Valid(key string) bool {
	if key == "" || strings.ContainsFunc(key, unicode.IsControl) {
		return false
	}
	if testFunc.MatchString(key) {
		return true
	}
	p, ok := k.normPath(key)
	return ok && p == key
}

// lintName is the linter's name as a key spells it, and false when it is no
// name a key holds.
func lintName(linter string) (string, bool) {
	var b strings.Builder
	space := false
	for _, r := range strings.ToLower(linter) {
		if unicode.IsSpace(r) || r == '-' {
			space = true
			continue
		}
		if space {
			b.WriteByte('-')
			space = false
		}
		b.WriteRune(r)
	}
	l := b.String()
	if space {
		l += "-"
	}
	l = strings.TrimSuffix(strings.TrimPrefix(l, "-"), "-")
	return l, linterName.MatchString(l)
}

// normPath is the repo-relative spelling of a path, and false when it has none.
// A trailing :<line>[:<col>] is dropped, because a linter prints one and the
// line moves as the file changes. An absolute path inside the caller's checkout
// is made relative to it; any other absolute path names one agent's worktree,
// so it is refused.
func (k Keys) normPath(path string) (string, bool) {
	p := leadingLine.ReplaceAllString(path, "")
	if p == "" || strings.HasPrefix(p, "-") || strings.ContainsAny(p, "<>=") || strings.ContainsFunc(p, unicode.IsSpace) {
		return "", false
	}
	if strings.HasPrefix(p, "/") {
		if k.Top == nil {
			return "", false
		}
		top, ok := k.Top()
		if !ok {
			return "", false
		}
		rel, found := strings.CutPrefix(p, top+"/")
		if !found {
			return "", false
		}
		p = rel
	}
	for strings.HasPrefix(p, "./") {
		p = strings.TrimPrefix(p, "./")
	}
	for strings.Contains(p, "//") {
		p = strings.ReplaceAll(p, "//", "/")
	}
	p = strings.TrimSuffix(p, "/")
	switch s := "/" + p + "/"; {
	case s == "//", strings.Contains(s, "/./"), strings.Contains(s, "/../"):
		return "", false
	}
	return p, true
}
