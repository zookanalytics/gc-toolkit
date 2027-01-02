package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	gfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/observation"
)

// The city the naming read runs in: an HQ and one rig, each with its store.
var (
	obsHQ   = gascity.Rig{Name: "city", Path: "/city", Prefix: "hq", HQ: true}
	obsRig  = gascity.Rig{Name: "tools", Path: "/city/rigs/tools", Prefix: "tk"}
	obsRigs = []gascity.Rig{obsHQ, obsRig}
)

// observationStores puts the read onto a fake rig list and a fake store for
// each rig, which the test fills, and returns the stores by rig.
func observationStores(t *testing.T, roster *gfake.Roster) map[string]*fake.Store {
	t.Helper()
	stores := map[string]*fake.Store{obsHQ.Store(): fake.New(), obsRig.Store(): fake.New()}
	restoreCity, restoreOpen := observationCity, observationOpen
	observationCity = func() observation.City { return roster }
	observationOpen = func(_ context.Context, db, scope string) (*ledger.Ledger, error) {
		for _, r := range obsRigs {
			if r.Store() == db && ledger.RigScope(r.Name, r.Path, r.HQ) != scope {
				return nil, fmt.Errorf("the store at %s was opened by %q", db, scope)
			}
		}
		s, ok := stores[db]
		if !ok {
			return nil, fmt.Errorf("no store at %s", db)
		}
		return ledger.New(s), nil
	}
	t.Cleanup(func() { observationCity, observationOpen = restoreCity, restoreOpen })
	return stores
}

// observed is a closed observation bead as a capture files it.
func observed(id, title, description, provenance, category string) fake.Bead {
	return fake.Bead{ID: id, Title: title, Description: description, Status: "closed", IssueType: "task",
		Labels: []string{"learning", "observation"},
		Metadata: map[string]string{"task_kind": "observation", "obs.provenance": provenance, "obs.category": category,
			"obs.source": "self", "gc.outcome": "recorded", "gc.work_outcome": "no-op"}}
}

func runObservation(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := Run(append([]string{"observation"}, args...), "test", &out, &errb)
	return code, out.String(), errb.String()
}

// A self-report keyed on a sitting's bead is found by the sitting's id, and
// one in the HQ's store by the post's id in its quote, though neither is keyed
// on the post. A bead that is not an observation is never a hit, whatever it
// holds.
func TestObservationNamingFindsSelfReportsInEveryStore(t *testing.T) {
	stores := observationStores(t, &gfake.Roster{RigList: obsRigs})
	stores[obsRig.Store()].Put(observed("tk-self", "obs: a summary hid a change from its design (bead:tk-sit1)",
		"## Quote\nthe operator's ruling", "bead:tk-sit1:turn:2027-03-04", "summary-hides-departure"))
	stores[obsRig.Store()].Put(fake.Bead{ID: "tk-work", Title: "the work tk-sit1 was about", Status: "open", IssueType: "task"})
	stores[obsHQ.Store()].Put(observed("hq-self", "obs: a line count stood in for scope",
		"## Quote\n> ... https://example.test/pull/9#issuecomment-9100234511", "bead:hq-fix1:turn:2027-03-01", "numeric-proxy"))

	code, out, errs := runObservation("naming", "TK-SIT1", "9100234511", "absent")
	if code != 0 || errs != "" {
		t.Fatalf("naming = %d, %q, %q", code, out, errs)
	}
	want := "TK-SIT1\ttk-self\tbead:tk-sit1:turn:2027-03-04\tsummary-hides-departure\tobs: a summary hid a change from its design (bead:tk-sit1)\n" +
		"9100234511\thq-self\tbead:hq-fix1:turn:2027-03-01\tnumeric-proxy\tobs: a line count stood in for scope\n"
	if out != want {
		t.Errorf("naming printed\n%s\nwant\n%s", out, want)
	}
}

// A term is found in a metadata value too, such as the provenance of an
// observation keyed on a comment's id that its title does not carry.
func TestObservationNamingReadsMetadataValues(t *testing.T) {
	stores := observationStores(t, &gfake.Roster{RigList: obsRigs})
	stores[obsRig.Store()].Put(observed("tk-key", "obs: a title with no id", "", "pr:acme/tools#7:comment:5551", "some-slug"))

	code, out, _ := runObservation("naming", "comment:5551")
	if code != 0 || !strings.HasPrefix(out, "comment:5551\ttk-key\t") {
		t.Errorf("naming = %d, %q", code, out)
	}
}

// A store that does not read is named on stderr and exits 3, and the other
// store's hits are still printed.
func TestObservationNamingNamesAStoreThatDidNotRead(t *testing.T) {
	stores := observationStores(t, &gfake.Roster{RigList: obsRigs})
	stores[obsHQ.Store()].FindErr = errors.New("dolt is down")
	stores[obsRig.Store()].Put(observed("tk-self", "obs: tk-sit1's point", "", "bead:tk-sit1:turn:2027-03-04", "a"))

	code, out, errs := runObservation("naming", "tk-sit1")
	if code != 3 || !strings.HasPrefix(out, "tk-sit1\ttk-self\t") {
		t.Errorf("naming = %d, %q", code, out)
	}
	if !strings.Contains(errs, "the observations of city did not read") || !strings.Contains(errs, "dolt is down") {
		t.Errorf("stderr %q", errs)
	}
}

// A rig list that does not read reads no store and exits 2.
func TestObservationNamingRefusesWithNoRigList(t *testing.T) {
	observationStores(t, &gfake.Roster{RigsErr: errors.New("gc is gone")})
	code, out, errs := runObservation("naming", "tk-sit1")
	if code != 2 || out != "" || !strings.Contains(errs, "the rig list did not read") {
		t.Errorf("naming = %d, %q, %q", code, out, errs)
	}
}

// A call with no term, or an empty one, is usage.
func TestObservationNamingNeedsATerm(t *testing.T) {
	observationStores(t, &gfake.Roster{RigList: obsRigs})
	for _, args := range [][]string{{"naming"}, {"naming", " "}} {
		if code, _, _ := runObservation(args...); code != 1 {
			t.Errorf("%v = %d, want 1", args, code)
		}
	}
}
