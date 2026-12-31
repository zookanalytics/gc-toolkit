package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/beadread"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing"
)

// readBead runs `gctk bead read` over holdsStore, through the store adapter's
// real reads of the gc stub.
func readBead(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "gc"), []byte(storeStub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("STUB_STORE", holdsStore)
	t.Setenv("STUB_BLOCKED", holdsBlocked)
	t.Setenv("STUB_MARKS", holdsMarks)
	var out, errbuf bytes.Buffer
	code := Run(append([]string{"bead", "read"}, args...), "", &out, &errbuf)
	return out.String(), errbuf.String(), code
}

// The command prints the bead's core, its edges, what holds it, its children
// and, with --full, its gates, its conversations and its text, and exits 0
// when every part read.
func TestBeadReadPrintsTheWholeContext(t *testing.T) {
	out, errs, code := readBead(t, "epic", "--full")
	want := `epic

  Title       (untitled)
  Status      open
  Priority    0
  Type        epic
  Assignee    (unassigned)
  Store       /stub/.beads

  Edges
    (none)

  Frontier
    verdict     stuck (blocked)
    blockers    1 open · 0 closed
    open        gate  park the epic (open, stuck: question)

  Children
    children    2 total · 2 open · 0 closed · 1 advancing · 1 stuck
    open        member   (open, stuck on gate: further-along)
    open        worked   (open, advancing)

  Gates
    gate [open] park the epic

  Conversations
    (none)

  Description
(none)

  Notes
(none)
`
	if code != 0 || out != want || errs != "" {
		t.Errorf("exit %d, stderr %q, output\n%s\nwant exit 0 and\n%s", code, errs, out, want)
	}
	bounded, _, code := readBead(t, "epic")
	if code != 0 || strings.Contains(bounded, "Gates") || !strings.Contains(bounded, "  Children\n") {
		t.Errorf("the bounded read exits %d and prints\n%s\nwant the core, edges, frontier and children alone", code, bounded)
	}
}

// Children that listed but whose standing did not read print their counts and
// why, and children that did not list print why alone.
func TestBeadReadPrintsWhyItsChildrenAreUnread(t *testing.T) {
	var out bytes.Buffer
	writeReading(&out, &beadread.Reading{Subject: beadread.Subject{ID: "epic"}, Children: &beadread.Children{
		Total: 1, Open: 1, Stuck: 1, Unread: "where its open children stand did not read: down",
		OpenNamed: []beadread.Child{{Ref: beadread.Ref{ID: "member", Status: "open"},
			Advance: standing.Advance{On: "member", Why: "unread"}}}}})
	want := `
  Children
    children    1 total · 1 open · 0 closed · 0 advancing · 1 stuck
    unread      where its open children stand did not read: down
    open        member   (open, stuck: unread)
`
	if !strings.HasSuffix(out.String(), want) {
		t.Errorf("children whose standing did not read print\n%s\nwant it to end\n%s", out.String(), want)
	}
	out.Reset()
	writeReading(&out, &beadread.Reading{Subject: beadread.Subject{ID: "epic"},
		Children: &beadread.Children{Unread: "its children did not read: down"}})
	if want := "\n  Children\n    unread      its children did not read: down\n"; !strings.HasSuffix(out.String(), want) {
		t.Errorf("children that did not list print\n%s\nwant it to end\n%s", out.String(), want)
	}
}

// A bead the store does not hold exits 4 and prints nothing to read.
func TestBeadReadABeadTheStoreDoesNotHold(t *testing.T) {
	out, errs, code := readBead(t, "nope")
	if code != 4 || out != "" || !strings.Contains(errs, "nope did not resolve to a bead in /stub/.beads") {
		t.Errorf("exit %d, output %q, stderr %q; want 4 and the store it read", code, out, errs)
	}
}

func TestBeadReadUsageErrors(t *testing.T) {
	for _, args := range [][]string{{}, {"epic", "member"}, {" "}} {
		if _, _, code := readBead(t, args...); code != 2 {
			t.Errorf("bead read %q exits %d; want 2", args, code)
		}
	}
}

// --db pins every read to the store it names, which each read names by its
// rig's name and the core names by its folder.
func TestBeadReadReadsTheNamedStore(t *testing.T) {
	log := filepath.Join(t.TempDir(), "db.log")
	t.Setenv("STUB_DB_LOG", log)
	out, _, code := readBead(t, "member", "--db", "/pinned/.beads")
	raw, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	for _, db := range strings.Fields(string(raw)) {
		if db != "--rig=pinned" {
			t.Errorf("a read named %s; want every read pinned to the rig at /pinned", db)
		}
	}
	if code != 0 || !strings.Contains(out, "  Store       /pinned/.beads\n") {
		t.Errorf("exit %d, output\n%s\nwant the pinned store named", code, out)
	}
}
