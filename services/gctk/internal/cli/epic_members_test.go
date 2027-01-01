package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// under is a row with a parent-child edge onto each parent, its keys those a
// dependents read of a real store prints.
func under(id, typ, status, closedAt string, meta map[string]string, parents ...string) fake.Bead {
	b := fake.Bead{ID: id, Title: "title of " + id, IssueType: typ, Status: status, ClosedAt: closedAt, Metadata: meta}
	for _, p := range parents {
		b.Edges = append(b.Edges, gcbd.Edge{Type: gcbd.EdgeParentChild, ID: p})
	}
	return b
}

// failsUnder is a store whose dependents read of one bead fails.
type failsUnder struct {
	*fake.Store
	id string
}

func (s failsUnder) Dependents(id, typ string) ([]gcbd.Bead, error) {
	if id == s.id {
		return nil, &gcbd.ReadError{ID: id, Reason: "gc bd dep exited 1"}
	}
	return s.Store.Dependents(id, typ)
}

func runMembers(t *testing.T, s gcbd.Store, id string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := epicMembers(ledger.New(s), id, &out, &errb)
	return code, out.String(), errb.String()
}

// The walk lists each bead under the epic with its type, status, close time,
// merged commit and PR, and under each Delivery, open or closed, what sits
// under it, through Deliveries. An epic with a hypothesis of its own is not
// walked, and a Delivery reached twice lists its members once.
func TestEpicMembersListsWhatSitsUnderAnEpicThroughItsDeliveries(t *testing.T) {
	s := fake.New()
	landed := map[string]string{"merged_sha": "24ab8a647b649222b08e0e1a673720424458c435",
		"pr_url": "https://github.com/o/r/pull/1900"}
	s.Put(under("e", "epic", "open", "", map[string]string{"epic_hypothesis": "h"}))
	s.Put(under("e.1", "task", "closed", "2026-12-30T05:17:11Z", landed, "e"))
	s.Put(under("e.2", "epic", "closed", "2026-12-30T00:00:07Z", nil, "e"))
	s.Put(under("e.2.1", "task", "closed", "2026-11-06T00:10:41Z", map[string]string{"pr_url": "https://github.com/o/r/pull/1392"}, "e.2"))
	s.Put(under("e.2.2", "epic", "open", "", nil, "e.2"))
	s.Put(under("e.2.3", "epic", "open", "", nil, "e.2", "e"))
	s.Put(under("e.2.3.1", "task", "open", "", nil, "e.2.3"))
	s.Put(under("e.3", "epic", "open", "", map[string]string{"epic_hypothesis": "its own"}, "e"))
	s.Put(under("e.3.1", "task", "closed", "2026-11-01T00:00:00Z", nil, "e.3"))
	s.Put(under("e.4", "task", "open", "", nil, "e"))

	code, out, errs := runMembers(t, s, "e")
	want := strings.Join([]string{
		"e.1 [task closed] 2026-12-30T05:17:11Z 24ab8a647b649222b08e0e1a673720424458c435 https://github.com/o/r/pull/1900 title of e.1",
		"e.2 [epic closed] 2026-12-30T00:00:07Z - - title of e.2",
		"  e.2.1 [task closed] 2026-11-06T00:10:41Z - https://github.com/o/r/pull/1392 title of e.2.1",
		"  e.2.2 [epic open] - - - title of e.2.2",
		"    nothing sits under it",
		"  e.2.3 [epic open] - - - title of e.2.3",
		"    e.2.3.1 [task open] - - - title of e.2.3.1",
		"e.2.3 [epic open] - - - title of e.2.3",
		"  its members are listed where it is first reached",
		"e.3 [epic open] - - - title of e.3",
		"  an epic of its own: its members are read with it",
		"e.4 [task open] - - - title of e.4",
	}, "\n") + "\n"
	if code != membersExitDone || out != want || errs != "" {
		t.Errorf("exit %d, stdout:\n%s\nstderr: %q\nwant exit 0, stdout:\n%s", code, out, errs, want)
	}
}

// A bead with nothing under it prints the line that says so, so an empty
// answer is never silent.
func TestEpicMembersSaysWhenNothingSitsUnderTheBead(t *testing.T) {
	s := fake.New()
	s.Put(under("e", "epic", "open", "", map[string]string{"epic_hypothesis": "h"}))
	if code, out, errs := runMembers(t, s, "e"); code != membersExitDone || out != membersNone+"\n" || errs != "" {
		t.Errorf("exit %d, stdout %q, stderr %q; want exit 0 and %q", code, out, errs, membersNone)
	}
}

// A read that fails, of the bead or of a Delivery deep in the walk, prints
// nothing on stdout, says so on stderr and exits 1, since a walk it could not
// finish is not one that found no work.
func TestEpicMembersPrintsNothingWhenAReadFails(t *testing.T) {
	s := fake.New()
	s.Put(under("e", "epic", "open", "", map[string]string{"epic_hypothesis": "h"}))
	s.Put(under("e.1", "task", "closed", "2026-12-30T05:17:11Z", nil, "e"))
	s.Put(under("e.2", "epic", "open", "", nil, "e"))
	for name, store := range map[string]gcbd.Store{
		"the bead":   failsUnder{s, "e"},
		"a Delivery": failsUnder{s, "e.2"},
	} {
		code, out, errs := runMembers(t, store, "e")
		if code != membersExitNoStore || out != "" || !strings.Contains(errs, "did not read") || !strings.Contains(errs, "run it again") {
			t.Errorf("%s fails: exit %d, stdout %q, stderr %q; want exit 1, nothing on stdout and a line that says it did not read", name, code, out, errs)
		}
	}
}
