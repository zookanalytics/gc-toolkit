package gcbd

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// closedChildrenReply is bd's answer to the children query for two epics and an
// id it holds no bead for, sampled from `gc bd sql --json` against a copy of a
// rig's store (bd 1.4.2). Three of its beads took their epic after they were
// filed, so their ids do not extend the epic's.
const closedChildrenReply = `[
  {
    "id": "tk-3dyvhpv",
    "parent": "tk-3synv53"
  },
  {
    "id": "tk-3synv53.1",
    "parent": "tk-3synv53"
  },
  {
    "id": "tk-isd5sa",
    "parent": "tk-rctkrj"
  },
  {
    "id": "tk-rctkrj.1",
    "parent": "tk-rctkrj"
  },
  {
    "id": "tk-xgj2ko",
    "parent": "tk-rctkrj"
  }
]`

// The children query asks the store once for every parent named, in both of
// its planes, and reads each row under the parent its edge names, each
// parent's ids in id order whatever order bd prints the rows in.
func TestClosedChildIDsReadsTheChildrenQuery(t *testing.T) {
	want := map[string][]string{"tk-3synv53": {"tk-3dyvhpv", "tk-3synv53.1"}, "tk-rctkrj": {"tk-isd5sa", "tk-rctkrj.1", "tk-xgj2ko"}}
	var rows []any
	if err := json.Unmarshal([]byte(closedChildrenReply), &rows); err != nil {
		t.Fatal(err)
	}
	slices.Reverse(rows)
	reversed, _ := json.Marshal(rows)
	var log string
	for _, reply := range []string{string(reversed), closedChildrenReply} {
		log = blockedStub(t, "", "", reply)
		got, err := (&Client{bin: "gc"}).ClosedChildIDs([]string{"tk-rctkrj", "tk-3synv53", "tk-rctkrj", "tk-none"})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("read %v, want %v", got, want)
		}
	}
	raw, _ := os.ReadFile(log)
	call := strings.TrimSpace(string(raw))
	if strings.Count(call, "\n") != 0 || !strings.HasPrefix(call, "bd sql --json SELECT d.issue_id AS id") {
		t.Fatalf("the store was asked %q", call)
	}
	for _, part := range []string{"FROM dependencies d JOIN issues i ON i.id = d.issue_id", "FROM wisp_dependencies d JOIN wisps w ON w.id = d.issue_id"} {
		if !strings.Contains(call, part) {
			t.Errorf("the query lacks %q: %s", part, call)
		}
	}
	if n := strings.Count(call, "IN ('tk-3synv53','tk-none','tk-rctkrj')"); n != 2 {
		t.Errorf("the query names the parents in %d lists, want one for each plane: %s", n, call)
	}
}

// A read of no parents asks the store nothing.
func TestClosedChildIDsOfNoParents(t *testing.T) {
	log := blockedStub(t, "", "", "")
	got, err := (&Client{bin: "gc"}).ClosedChildIDs(nil)
	if err != nil || len(got) != 0 {
		t.Errorf("answered %v, %v", got, err)
	}
	if raw, _ := os.ReadFile(log); len(raw) != 0 {
		t.Errorf("the store was asked %q", raw)
	}
}

// Parents past one read's worth are named IDBatch to a query.
func TestClosedChildIDsReadsInBatches(t *testing.T) {
	log := blockedStub(t, "", "", "[]")
	parents := make([]string, IDBatch+1)
	for i := range parents {
		parents[i] = fmt.Sprintf("tk-p%03d", i)
	}
	if _, err := (&Client{bin: "gc"}).ClosedChildIDs(parents); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(log)
	calls := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(calls) != 2 {
		t.Fatalf("the store was asked %d times, want 2", len(calls))
	}
	for i, n := range []int{IDBatch, 1} {
		list := calls[i][strings.Index(calls[i], " IN (")+5:]
		list = list[:strings.Index(list, ")")]
		if got := strings.Count(list, ",") + 1; got != n {
			t.Errorf("query %d names %d parents, want %d", i, got, n)
		}
	}
}

// An id a query cannot hold is refused before the store is asked, and a read
// that fails or a row that does not read is a read error, never an empty
// answer.
func TestClosedChildIDsFailsClosed(t *testing.T) {
	log := blockedStub(t, "", "", "[]")
	var rerr *ReadError
	for _, bad := range []string{"tk-a' OR '1'='1", "tk a", `tk-a\`, ""} {
		if got, err := (&Client{bin: "gc"}).ClosedChildIDs([]string{"tk-b", bad}); !errors.As(err, &rerr) {
			t.Errorf("the parent %q answered %v, %v", bad, got, err)
		}
	}
	if raw, _ := os.ReadFile(log); len(raw) != 0 {
		t.Errorf("the store was asked %q", raw)
	}
	for _, c := range []struct{ answer, rc string }{
		{`{"error":"table \"d\" does not have column \"depends_on_id\""}`, "1"},
		{`[]`, "1"},
		{`{"rows":[]}`, "0"},
		{`[{"id":"tk-a.1","parent":"tk-other"}]`, "0"},
		{`[{"id":"","parent":"tk-a"}]`, "0"},
		{`[{"id":"tk-a.1","parent":null}]`, "0"},
		{`[{"id":"tk-a.1"}]`, "0"},
	} {
		blockedStub(t, "", "", c.answer)
		t.Setenv("STUB_MARKS_RC", c.rc)
		if got, err := (&Client{bin: "gc"}).ClosedChildIDs([]string{"tk-a"}); !errors.As(err, &rerr) {
			t.Errorf("%s (exit %s) answered %v, %v", c.answer, c.rc, got, err)
		}
	}
}
