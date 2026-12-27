package listing

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/recommendation"
)

func recommends(t *testing.T, rec recommendation.Recommendation) map[string]string {
	t.Helper()
	raw, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{"gc.recommendation": string(raw)}
}

// A listing answers what Accept does with each live bead's recommendation, by
// the rule Accept's own read takes, from its rows: a start whose question
// alone holds its bead is taken with the formula a yes starts, an answer is
// taken with what a yes lets go on, and one whose question holds two beads is
// not. A bead with no recommendation, one whose record does not decode, one in
// the layout from before acts were named and a closed bead get no offer, and
// the listing reads no bead's dependents.
func TestListingOffersEachLiveRecommendation(t *testing.T) {
	s := fake.New()
	on := func(gate string) []gcbd.Edge { return []gcbd.Edge{blocks(gate)} }
	gate := func(id string) fake.Bead {
		return fake.Bead{ID: id, Title: "which way?", Status: "open", IssueType: "gate", AwaitType: "human"}
	}
	for _, b := range []fake.Bead{
		gate("tk-g1"), gate("tk-g2"), gate("tk-g3"), gate("tk-g4"), gate("tk-g5"),
		{ID: "tk-fix", Title: "a fix", Status: "open", IssueType: "task", Edges: on("tk-g1"),
			Metadata: recommends(t, recommendation.Recommendation{Sentence: "send the fix", Question: "tk-g1", Act: recommendation.Start("mol-fix")})},
		{ID: "tk-run", Title: "a review", Status: "open", IssueType: "task", Edges: on("tk-g2"),
			Metadata: map[string]string{"gc.routed_to": "gc-toolkit/gc-toolkit.polecat",
				"gc.recommendation": `{"sentence":"let the review run again","question":"tk-g2","act":{"name":"answer"}}`}},
		{ID: "tk-one", Title: "one of two", Status: "open", IssueType: "task", Edges: on("tk-g3"),
			Metadata: recommends(t, recommendation.Recommendation{Sentence: "go on", Question: "tk-g3", Act: recommendation.Answer()})},
		{ID: "tk-two", Title: "two of two", Status: "open", IssueType: "task", Edges: on("tk-g3")},
		{ID: "tk-bare", Title: "asks with no course", Status: "open", IssueType: "task", Edges: on("tk-g4")},
		{ID: "tk-bad", Title: "a record that does not decode", Status: "open", IssueType: "task",
			Metadata: map[string]string{"gc.recommendation": `{"sentence":"no question","act":{"name":"answer"}}`}},
		{ID: "tk-old", Title: "a record from before acts were named", Status: "open", IssueType: "task", Edges: on("tk-g5"),
			Metadata: map[string]string{"gc.recommendation": `{"sentence":"send the fix","formula":"mol-fix","gate":"tk-g5"}`}},
		{ID: "tk-done", Title: "closed", Status: "closed", IssueType: "task", Edges: on("tk-g4"),
			Metadata: recommends(t, recommendation.Recommendation{Sentence: "go on", Question: "tk-g4", Act: recommendation.Answer()})},
	} {
		s.Put(b)
	}
	for bead, g := range map[string]string{"tk-fix": "tk-g1", "tk-run": "tk-g2", "tk-one": "tk-g3", "tk-two": "tk-g3", "tk-bare": "tk-g4", "tk-old": "tk-g5"} {
		s.List(bead, g)
		s.Mark(bead)
	}
	s.DependentsErr = &gcbd.ReadError{Reason: "a dependents read the listing should not make"}

	ls, err := read(ledger.New(s))
	if err != nil {
		t.Fatal(err)
	}
	offers, err := ls.Offers()
	if err != nil {
		t.Fatal(err)
	}
	got := slices.Sorted(maps.Keys(offers))
	if want := []string{"tk-fix", "tk-one", "tk-run"}; !slices.Equal(got, want) {
		t.Fatalf("offers for %v, want %v", got, want)
	}
	if o := offers["tk-fix"]; !o.Takes || o.Question != recommendation.QuestionOpen || o.AfterYes != "starts mol-fix on tk-fix" || !o.CarriesOn {
		t.Errorf("tk-fix = %+v, want taken, its question open, starting mol-fix and carrying the bead on", o)
	}
	if o := offers["tk-run"]; !o.Takes || !strings.Contains(o.AfterYes, "gc-toolkit/gc-toolkit.polecat") || o.CarriesOn {
		t.Errorf("tk-run = %+v, want taken, letting its route's pool go on", o)
	}
	if o := offers["tk-one"]; o.Takes || !strings.Contains(o.Refused, "tk-two") {
		t.Errorf("tk-one = %+v, want refused for the other bead its question holds", o)
	}
}
