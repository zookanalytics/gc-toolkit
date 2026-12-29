package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/spf13/cobra"
	"mvdan.cc/sh/v3/syntax"
)

// The shape of a command's help is held by these tests, not by a writing
// guide: an Example that runs against the tree as it is, a Short line that
// fits its listing, and a Long text inside a word budget.

// shapedSubtrees are the nouns whose commands the shape tests hold and
// generated/gctk carries a reference page for. A noun joins by being named
// here, once its commands pass and its page is generated (make
// gctk-reference).
var shapedSubtrees = []string{"pr"}

// listingWidth is the terminal width a Short line fits in its parent's
// listing, after the two-space indent and the padded name cobra prints.
const listingWidth = 80

// longBudget is how many words a command's Long text holds before its author
// is asked whether it belongs there. It is no cap: helpBudgetFile records
// each command that is over, and the test fails only when one joins them or
// grows. 500 is the length the tree's longest help, gctk pr reconcile, fits
// in when written to the standard with its usage, example and flags
// (reports/doc-trial), and about one command in six is over it today.
const longBudget = 500

// helpBudgetFile is the ratchet's record, one line per command over
// longBudget: its path, a tab and its Long text's word count.
const helpBudgetFile = "testdata/help-budget.tsv"

const budgetQuestion = "Is this help carrying a specification that belongs with the code, " +
	"or is the command doing more than one job?"

// shaped is every command of the tree under shapedSubtrees, each noun's group
// first and then its verbs.
func shaped(t *testing.T) []*cobra.Command {
	t.Helper()
	root := newRoot("", io.Discard, io.Discard)
	var out []*cobra.Command
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		out = append(out, c)
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	for _, noun := range shapedSubtrees {
		c, _, err := root.Find([]string{noun})
		if err != nil || c == root {
			t.Fatalf("shapedSubtrees names %q, which is no command of gctk", noun)
		}
		walk(c)
	}
	return out
}

func TestEveryVerbHasAnExampleThatParses(t *testing.T) {
	for _, c := range shaped(t) {
		if c.HasSubCommands() {
			continue
		}
		path := c.CommandPath()
		if strings.TrimSpace(c.Example) == "" {
			t.Errorf("%s has no Example: add one to three invocations, each on a line that opens with \"$ gctk\", with the output where it is fixed", path)
			continue
		}
		own := false
		for _, line := range exampleCommands(c.Example) {
			calls, err := gctkCalls(line)
			if err != nil {
				t.Errorf("%s: the example line %q is not shell: %v", path, line, err)
				continue
			}
			for _, args := range calls {
				reached, err := parses(args)
				if err != nil {
					t.Errorf("%s: the example %q no longer runs: %v. Change the example to match the command", path, "gctk "+strings.Join(args, " "), err)
				}
				own = own || reached == path
			}
		}
		if !own {
			t.Errorf("%s: no line of its Example calls it: open a line with \"$ %s\"", path, path)
		}
	}
}

// exampleCommands are the command lines of an Example: each line that opens
// with "$ " or with "gctk ", joined with the lines a trailing backslash
// continues it onto. Every other line is output or a comment.
func exampleCommands(example string) []string {
	var out []string
	lines := strings.Split(example, "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if rest, ok := strings.CutPrefix(line, "$ "); ok {
			line = rest
		} else if !strings.HasPrefix(line, "gctk ") {
			continue
		}
		for strings.HasSuffix(line, `\`) && i+1 < len(lines) {
			i++
			line = strings.TrimSuffix(line, `\`) + " " + strings.TrimSpace(lines[i])
		}
		out = append(out, line)
	}
	return out
}

// gctkCalls are the arguments of each call of gctk in a line of shell. An
// expansion, such as $(git rev-parse HEAD), reads as the one word x.
func gctkCalls(line string) ([][]string, error) {
	file, err := syntax.NewParser().Parse(strings.NewReader(line), "")
	if err != nil {
		return nil, err
	}
	var out [][]string
	syntax.Walk(file, func(n syntax.Node) bool {
		call, ok := n.(*syntax.CallExpr)
		if !ok || len(call.Args) == 0 {
			return true
		}
		words := make([]string, len(call.Args))
		for i, w := range call.Args {
			words[i] = wordText(w.Parts)
		}
		if words[0] == "gctk" {
			out = append(out, words[1:])
		}
		return true
	})
	return out, nil
}

func wordText(parts []syntax.WordPart) string {
	var b strings.Builder
	for _, p := range parts {
		switch p := p.(type) {
		case *syntax.Lit:
			b.WriteString(p.Value)
		case *syntax.SglQuoted:
			b.WriteString(p.Value)
		case *syntax.DblQuoted:
			b.WriteString(wordText(p.Parts))
		default:
			b.WriteString("x")
		}
	}
	return b.String()
}

// parses resolves args in a tree of its own, parses the flags and validates
// the positional arguments, as cobra does before a command's RunE, which it
// never calls. It returns the path of the command args reach.
func parses(args []string) (string, error) {
	root := newRoot("", io.Discard, io.Discard)
	c, rest, err := root.Find(args)
	if err != nil {
		return "", err
	}
	c.InitDefaultHelpFlag()
	if err := c.ParseFlags(rest); err != nil {
		return c.CommandPath(), err
	}
	if err := c.ValidateArgs(c.Flags().Args()); err != nil {
		return c.CommandPath(), err
	}
	if err := c.ValidateRequiredFlags(); err != nil {
		return c.CommandPath(), err
	}
	return c.CommandPath(), nil
}

// A Short line is one line that opens in lower case, or with an acronym, ends
// with no period, as every Short in the tree does, and fits its parent's
// listing in listingWidth columns.
func TestEveryShortFitsItsListing(t *testing.T) {
	for _, c := range shaped(t) {
		path, short := c.CommandPath(), c.Short
		first, _ := utf8.DecodeRuneInString(short)
		word, _, _ := strings.Cut(short, " ")
		switch {
		case strings.TrimSpace(short) == "":
			t.Errorf("%s has no Short: say what it does in one line", path)
			continue
		case strings.Contains(short, "\n"):
			t.Errorf("%s: its Short is more than one line", path)
		case strings.HasSuffix(short, "."):
			t.Errorf("%s: its Short ends with a period, and no Short in the tree does: drop it", path)
		case unicode.IsUpper(first) && word != strings.ToUpper(word):
			t.Errorf("%s: its Short opens with a capital, and every Short in the tree opens in lower case: %q", path, short)
		}
		room := listingWidth - 2 - c.NamePadding() - 1
		if n := utf8.RuneCountInString(short); n > room {
			t.Errorf("%s: its Short is %d characters, and %d fit its line of `%s --help` in %d columns. Say what the command does, and leave how to its Long text: %q",
				path, n, room, c.Parent().CommandPath(), listingWidth, short)
		}
	}
}

func TestLongTextStaysInsideItsBudget(t *testing.T) {
	recorded := helpBudget(t)
	seen := map[string]bool{}
	for _, c := range shaped(t) {
		path := c.CommandPath()
		words := len(strings.Fields(c.Long))
		was, listed := recorded[path]
		seen[path] = true
		switch {
		case words <= longBudget && listed:
			t.Errorf("%s: its Long text is %d words, inside the budget of %d: remove its line from %s", path, words, longBudget, helpBudgetFile)
		case words > longBudget && !listed:
			t.Errorf("%s: its Long text is %d words, over the budget of %d. %s If neither, add the line %q to %s",
				path, words, longBudget, budgetQuestion, path+"\t"+strconv.Itoa(words), helpBudgetFile)
		case words > was && listed:
			t.Errorf("%s: its Long text grew from %d words to %d, and was over the budget of %d already. %s If neither, record %d in %s",
				path, was, words, longBudget, budgetQuestion, words, helpBudgetFile)
		case words < was:
			t.Errorf("%s: its Long text shrank from %d words to %d: record %d in %s, so it cannot grow back", path, was, words, words, helpBudgetFile)
		}
	}
	var gone []string
	for path := range recorded {
		if !seen[path] {
			gone = append(gone, path)
		}
	}
	sort.Strings(gone)
	for _, path := range gone {
		t.Errorf("%s names %s, which is no command under shapedSubtrees: remove its line", helpBudgetFile, path)
	}
}

// helpBudget reads helpBudgetFile: the word count recorded for each command.
func helpBudget(t *testing.T) map[string]int {
	t.Helper()
	raw, err := os.ReadFile(filepath.FromSlash(helpBudgetFile))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]int{}
	for i, line := range strings.Split(string(raw), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		path, count, ok := strings.Cut(line, "\t")
		n, err := strconv.Atoi(count)
		if !ok || err != nil {
			t.Fatalf("%s:%d: %q is not a command, a tab and a word count", helpBudgetFile, i+1, line)
		}
		if _, twice := out[path]; twice {
			t.Fatalf("%s:%d: %s has a line already", helpBudgetFile, i+1, path)
		}
		out[path] = n
	}
	return out
}

// The checks above fail on the faults they name: a flag an example gives that
// the command lacks, a verb it lacks, and a wrong count of arguments.
func TestAnExampleThatDriftedDoesNotParse(t *testing.T) {
	for _, line := range []string{
		"gctk pr status mr-41 --jsn",
		"gctk pr statsu mr-41",
		"gctk pr status",
		"gctk pr answer mr-60 --iteration one",
	} {
		calls, err := gctkCalls(line)
		if err != nil || len(calls) != 1 {
			t.Fatalf("%q read as %v, %v", line, calls, err)
		}
		if _, err := parses(calls[0]); err == nil {
			t.Errorf("%q parsed, and it names what gctk does not have", line)
		}
	}
	got := exampleCommands("  # a comment\n  $ gctk pr record mr-41 \\\n      --pr \"$(echo x)\"\n  mr-41: pending\n  gctk pr poll | head -1\n")
	want := []string{`gctk pr record mr-41  --pr "$(echo x)"`, "gctk pr poll | head -1"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("exampleCommands = %q, want %q", got, want)
	}
	if calls, err := gctkCalls(got[0]); err != nil || fmt.Sprint(calls) != "[[pr record mr-41 --pr x]]" {
		t.Fatalf("gctkCalls(%q) = %v, %v", got[0], calls, err)
	}
}
