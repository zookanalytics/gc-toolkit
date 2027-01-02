package ledger

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
)

func recordIDs(rs []*Record) []string {
	var out []string
	for _, r := range rs {
		out = append(out, r.ID)
	}
	return out
}

// passStore is a store with live beads, one of them under an epic, a closed
// member of that epic, and a key the live beads carry.
func passStore() *fake.Store {
	s := fake.New()
	under := []gcbd.Edge{{Type: gcbd.EdgeParentChild, ID: "e"}}
	s.Put(fake.Bead{ID: "e", Status: "open", IssueType: "epic"})
	s.Put(fake.Bead{ID: "a", Status: "open", IssueType: "task", Metadata: map[string]string{"gc.x": "cv"}, Edges: under})
	s.Put(fake.Bead{ID: "b", Status: "in_progress", IssueType: "task", Metadata: map[string]string{"gc.x": "other"}})
	s.Put(fake.Bead{ID: "c", Status: "closed", IssueType: "task", Edges: under})
	return s
}

// Once a pass has read every live bead, it answers each selection of live
// beads from those rows, by id, by a key's presence and by its value, and by
// issue type, and reads the store again only for what they cannot answer: a
// closed bead, once, and a bead the store does not hold, once.
func TestPassAnswersLiveSelectionsFromItsListing(t *testing.T) {
	s := passStore()
	k := Key[string]{decl: &decl{name: "gc.x", typ: "string"}, codec: String}
	l := New(s).Pass()
	live, err := l.Find(Every())
	if err != nil || !slices.Equal(recordIDs(live), []string{"a", "b", "e"}) {
		t.Fatalf("every live bead = %v, %v", recordIDs(live), err)
	}
	reads := len(s.Finds())
	for _, tc := range []struct {
		name string
		sel  Selection
		want []string
	}{
		{"the live beads named", ByID("b", "a", "c"), []string{"a", "b"}},
		{"the beads that carry the key", Carrying(k), []string{"a", "b"}},
		{"the beads whose key holds a value", Matching(k, "cv"), []string{"a"}},
		{"every live bead", Every(), []string{"a", "b", "e"}},
		{"the live beads of one type", Typed("epic"), []string{"e"}},
	} {
		got, err := l.Find(tc.sel)
		if err != nil || !slices.Equal(recordIDs(got), tc.want) {
			t.Errorf("%s = %v, %v; want %v", tc.name, recordIDs(got), err, tc.want)
		}
	}
	if n := len(s.Finds()) - reads; n != 0 {
		t.Errorf("the live selections read the store %d times, want none", n)
	}
	for range 2 {
		got, err := l.Find(ByID("a", "c", "gone").WithClosed())
		if err != nil || !slices.Equal(recordIDs(got), []string{"a", "c"}) {
			t.Errorf("the beads named, closed ones too = %v, %v; want a and c", recordIDs(got), err)
		}
	}
	if finds := s.Finds()[reads:]; len(finds) != 1 || !slices.Equal(finds[0].IDs, []string{"c", "gone"}) {
		t.Errorf("the reads past the listing = %+v, want one of c and gone", finds)
	}
}

// The live beads with an edge of one type onto a bead are the store's
// dependents less the closed ones. A pass that holds every live bead answers
// them from its rows and reads nothing, leaving out a closed row it read by its
// id, and a pass that does not yet hold them reads the store's dependents.
func TestLiveDependentsAnswerFromAListedPass(t *testing.T) {
	s := passStore()
	onQ := []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "q"}}
	s.Put(fake.Bead{ID: "q", Status: "open", IssueType: "gate"})
	s.Put(fake.Bead{ID: "w1", Status: "open", IssueType: "task", Edges: onQ})
	s.Put(fake.Bead{ID: "w2", Status: "blocked", IssueType: "task", Edges: onQ})
	s.Put(fake.Bead{ID: "w3", Status: "closed", IssueType: "task", Edges: onQ})
	s.Put(fake.Bead{ID: "t", Status: "open", IssueType: "task", Edges: []gcbd.Edge{{Type: "tracks", ID: "q"}}})
	want := []string{"w1", "w2"}

	l := New(s)
	got, err := l.LiveDependents("q", gcbd.EdgeBlocks)
	if err != nil || !slices.Equal(recordIDs(got), want) {
		t.Errorf("a ledger's live dependents = %v, %v; want %v", recordIDs(got), err, want)
	}

	p := New(s).Pass()
	got, err = p.LiveDependents("q", gcbd.EdgeBlocks)
	if err != nil || !slices.Equal(recordIDs(got), want) {
		t.Errorf("an unlisted pass's live dependents = %v, %v; want %v", recordIDs(got), err, want)
	}
	if _, err := p.Find(Every()); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Find(ByID("w3").WithClosed()); err != nil {
		t.Fatal(err)
	}
	s.DependentsErr = &gcbd.ReadError{Reason: "a dependents read the listed pass should not make"}
	got, err = p.LiveDependents("q", gcbd.EdgeBlocks)
	if err != nil || !slices.Equal(recordIDs(got), want) {
		t.Errorf("a listed pass's live dependents = %v, %v; want %v from its rows", recordIDs(got), err, want)
	}
}

// A narrowed read asks the store for its own selection, so it never stands in
// for a read of every live bead, and once the pass holds every live bead it
// answers an assignee's, a status's and the listing's beads from those rows.
func TestPassNarrowsByAssigneeStatusAndListing(t *testing.T) {
	s := fake.New()
	s.Put(fake.Bead{ID: "h", Status: "open", IssueType: "task", Assignee: "rig/refinery"})
	s.Put(fake.Bead{ID: "o", Status: "open", IssueType: "task"})
	s.Put(fake.Bead{ID: "p", Status: "in_progress", IssueType: "task", Assignee: "rig/refinery"})
	s.Put(fake.Bead{ID: "w", Status: "open", IssueType: "task", Assignee: "rig/refinery", Ephemeral: true})
	l := New(s).Pass()
	work := Every().InStatus("open", "in_progress").Listed()
	got, err := l.Find(work)
	if err != nil || !slices.Equal(recordIDs(got), []string{"h", "o", "p"}) {
		t.Fatalf("the open and in-progress listed beads = %v, %v; want h, o and p", recordIDs(got), err)
	}
	if finds := s.Finds(); len(finds) != 1 || !finds[0].Every || !finds[0].Listed || len(finds[0].Statuses) != 2 {
		t.Errorf("the reads = %+v; want one, of the narrowed selection", finds)
	}
	all, err := l.Find(Every())
	if err != nil || !slices.Equal(recordIDs(all), []string{"h", "o", "p", "w"}) || len(s.Finds()) != 2 {
		t.Fatalf("every live bead = %v, %v after %d reads; want each, read afresh", recordIDs(all), err, len(s.Finds()))
	}
	reads := len(s.Finds())
	for _, tc := range []struct {
		name string
		sel  Selection
		want []string
	}{
		{"one assignee's open listed beads", Assigned("rig/refinery").InStatus("open").Listed(), []string{"h"}},
		{"the open and in-progress listed beads", work, []string{"h", "o", "p"}},
		{"one assignee's beads in every plane", Assigned("rig/refinery"), []string{"h", "p", "w"}},
	} {
		got, err := l.Find(tc.sel)
		if err != nil || !slices.Equal(recordIDs(got), tc.want) {
			t.Errorf("%s = %v, %v; want %v", tc.name, recordIDs(got), err, tc.want)
		}
	}
	if n := len(s.Finds()) - reads; n != 0 {
		t.Errorf("the narrowed selections read the store %d times once it held every live bead, want none", n)
	}
}

// A selection a pass has read from the store it answers again from its rows,
// through a pass made over it too, so two domains that ask one selection read
// the store once, and the second answer holds no bead the store gained after
// the first. A selection that differs reads the store for itself.
func TestPassAnswersASelectionItReadFromItsRows(t *testing.T) {
	s := passStore()
	k := Key[string]{decl: &decl{name: "gc.x", typ: "string"}, codec: String}
	l := New(s).Pass()
	for _, through := range []*Ledger{l, l, l.Pass()} {
		got, err := through.Find(Matching(k, "cv"))
		if err != nil || !slices.Equal(recordIDs(got), []string{"a"}) {
			t.Fatalf("the beads whose key holds cv = %v, %v; want a", recordIDs(got), err)
		}
		s.Put(fake.Bead{ID: "d", Status: "open", IssueType: "task", Metadata: map[string]string{"gc.x": "cv"}})
	}
	if finds := s.Finds(); len(finds) != 1 {
		t.Errorf("the reads = %+v; want one, of the selection asked three times", finds)
	}
	got, err := l.Find(Matching(k, "cv").WithClosed())
	if err != nil || !slices.Equal(recordIDs(got), []string{"a", "d"}) || len(s.Finds()) != 2 {
		t.Errorf("the selection widened to closed beads = %v, %v after %d reads; want a and d, read afresh",
			recordIDs(got), err, len(s.Finds()))
	}
}

// Every read of a bead through a pass answers with the row it kept first, so
// a write that lands between two reads changes neither: not a read by id, not
// a parent's beads, and not a snapshot.
func TestPassAnswersEachBeadWithTheRowItKeptFirst(t *testing.T) {
	s := passStore()
	l := New(s).Pass()
	if _, err := l.Find(Every()); err != nil {
		t.Fatal(err)
	}
	if live, err := l.Find(Under("e")); err != nil || !slices.Equal(recordIDs(live), []string{"a"}) {
		t.Errorf("the epic's live beads = %v, %v; want a", recordIDs(live), err)
	}
	s.Put(fake.Bead{ID: "a", Status: "closed", IssueType: "task", Edges: []gcbd.Edge{{Type: gcbd.EdgeParentChild, ID: "e"}}})
	got, err := l.Find(ByID("a").WithClosed())
	if err != nil || len(got) != 1 || got[0].Status() != "open" {
		t.Fatalf("a read after the write = %+v, %v; want the row the listing kept, open", got, err)
	}
	members, err := l.Find(Under("e").WithClosed())
	if err != nil || !slices.Equal(recordIDs(members), []string{"a", "c"}) || members[0].Status() != "open" {
		t.Errorf("the epic's beads = %v, %v; want a as the listing kept it, open, and c", recordIDs(members), err)
	}
	snap, err := l.Read("a")
	if err != nil {
		t.Fatal(err)
	}
	if r, ok := snap.Record("a"); !ok || r.Status() != "open" {
		t.Errorf("the snapshot's a = %+v; want the row the listing kept", r)
	}
}

// A pass reads the store's blocked set once, and takes no write.
func TestPassReadsTheBlockedSetOnceAndTakesNoWrite(t *testing.T) {
	s := passStore()
	s.Put(fake.Bead{ID: "a", Status: "open", IssueType: "task", Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: "b"}}})
	s.List("a", "b")
	s.Mark("a")
	l := New(s).Pass()
	for range 2 {
		snap, err := l.Read("a")
		if err != nil {
			t.Fatal(err)
		}
		if ans, err := snap.Blocking("a"); err != nil || !ans.Blocked {
			t.Errorf("a = %+v, %v; want blocked", ans, err)
		}
		s.BlockedErr = &gcbd.ReadError{Reason: "a second read of the blocked set"}
	}
	w := l.Write("a")
	testText.Set(w, "now")
	if err := l.Commit(w); err == nil {
		t.Error("a write through a pass landed")
	}
	if len(s.Writes()) != 0 {
		t.Errorf("the store took %+v", s.Writes())
	}
}

// A pass reads the dependents of the same many beads once, and answers a read
// of other beads, or of another edge type, from the store.
func TestPassReadsTheDependentsOfManyBeadsOnce(t *testing.T) {
	s := passStore()
	s.Put(fake.Bead{ID: "s1", Status: "closed", Edges: []gcbd.Edge{{Type: "tracks", ID: "a"}}})
	s.Put(fake.Bead{ID: "s2", Status: "open", Edges: []gcbd.Edge{{Type: "tracks", ID: "b"}}})
	l := New(s).Pass()
	for i := range 2 {
		rows, err := l.DependentsOfEach([]string{"a", "b"}, "tracks")
		if err != nil || !slices.Equal(recordIDs(rows), []string{"s1", "s2"}) {
			t.Errorf("read %d = %v, %v; want s1 and s2", i, recordIDs(rows), err)
		}
		s.DependentsErr = &gcbd.ReadError{Reason: "a second read of the same dependents"}
	}
	for _, q := range []struct {
		ids []string
		typ string
	}{{[]string{"a"}, "tracks"}, {[]string{"a", "b"}, "blocks"}} {
		if _, err := l.DependentsOfEach(q.ids, q.typ); err == nil {
			t.Errorf("DependentsOfEach(%v, %s) answered from the pass", q.ids, q.typ)
		}
	}
}

// A record carries the row's own fields, and its metadata whole for a reader
// outside gctk.
func TestRecordCarriesTheRowsFields(t *testing.T) {
	s := fake.New()
	s.Put(fake.Bead{ID: "w", Title: "a task", Status: "open", IssueType: "gate", AwaitType: "human", Assignee: "human",
		Description: "the whole text", Priority: 2, Labels: []string{"hold:mayor"}, CreatedAt: "2026-11-01T00:00:00Z",
		CloseReason: "not yet", Metadata: map[string]string{"gc.routed_to": "human"}})
	got, err := New(s).Find(ByID("w"))
	if err != nil || len(got) != 1 {
		t.Fatalf("Find = %v, %v", got, err)
	}
	r := got[0]
	if r.Title() != "a task" || r.Description() != "the whole text" || r.Priority() != 2 || r.Assignee() != "human" ||
		!slices.Equal(r.Labels(), []string{"hold:mayor"}) || r.AwaitType() != "human" || r.CreatedAt() != "2026-11-01T00:00:00Z" ||
		r.ClosedAt() != "" || r.CloseReason() != "not yet" {
		t.Errorf("record = %q %q %d %q %q %q %q %q %q", r.Title(), r.Description(), r.Priority(), r.Assignee(), r.Labels(),
			r.AwaitType(), r.CreatedAt(), r.ClosedAt(), r.CloseReason())
	}
	if raw, err := json.Marshal(r.Metadata()); err != nil || string(raw) != `{"gc.routed_to":"human"}` || r.Metadata().IsZero() {
		t.Errorf("metadata = %s, %v, zero %t", raw, err, r.Metadata().IsZero())
	}
}

// A record's metadata prints each value as text, as `(.metadata[k] // "") |
// tostring` renders it, so a row printed with it reads byte for byte as one
// printed with those texts in a map: a false and a null print empty, and a row
// that carries no key at all prints none.
func TestARecordsMetadataPrintsEachValueAsText(t *testing.T) {
	s := newTypedStore()
	s.put(t, "m", "open", `{"s":"<x>","b":"  ","f":false,"t":true,"z":null,"n":1.50,"o":{"k":[1]}}`)
	s.put(t, "blank", "open", `{"k":""}`)
	s.put(t, "none", "open", `{}`)
	got, err := New(s).Find(ByID("m", "blank", "none"))
	if err != nil || len(got) != 3 {
		t.Fatalf("Find = %v, %v", recordIDs(got), err)
	}
	type printed struct {
		Metadata Metadata `json:"metadata,omitzero"`
	}
	type texts struct {
		Metadata map[string]string `json:"metadata,omitempty"`
	}
	want := map[string]map[string]string{
		"m":     {"s": "<x>", "b": "  ", "f": "", "t": "true", "z": "", "n": "1.50", "o": `{"k":[1]}`},
		"blank": {"k": ""},
		"none":  nil,
	}
	for _, r := range got {
		gotRow, err := json.Marshal(printed{r.Metadata()})
		wantRow, _ := json.Marshal(texts{want[r.ID]})
		if err != nil || string(gotRow) != string(wantRow) || r.Metadata().IsZero() != (want[r.ID] == nil) {
			t.Errorf("%s printed %s, %v, zero %t; want %s", r.ID, gotRow, err, r.Metadata().IsZero(), wantRow)
		}
	}
}
