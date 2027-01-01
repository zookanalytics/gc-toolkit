package claudecode

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// testdata/transcript.jsonl is sampled from a session's transcript as Claude
// Code 2.1.358 had written it when the PostToolUse hook of a cat, a call it
// takes as read-only, ran: the lines of the call before it, a python3 edit of a
// page, from its start line to its result. Host paths are replaced, and the
// thinking text and its signature are left out.
const (
	written  = "toolu_01R7yXoghQTG1FEtU2KmpJry"
	readOnly = "toolu_014SyCzKJiJ8Udat2gZm7eSa"
)

// A call's start is its call-started line's timestamp. A call with none, an id
// the transcript does not hold, and a transcript that cannot be read give no
// start.
func TestCallStartedIsTheTimeOfTheCallsStartLine(t *testing.T) {
	transcript := filepath.Join("testdata", "transcript.jsonl")
	began, ok := CallStarted(transcript, written)
	if want := time.Date(2026, 12, 31, 13, 4, 58, 954_000_000, time.UTC); !ok || !began.Equal(want) {
		t.Errorf("CallStarted(%s) = %v, %v; want %v, true", written, began, ok, want)
	}
	for _, c := range []struct{ name, transcript, id string }{
		{"a read-only call", transcript, readOnly},
		{"an id the transcript lacks", transcript, "toolu_0000"},
		{"no id", transcript, ""},
		{"no transcript", filepath.Join(t.TempDir(), "gone.jsonl"), written},
	} {
		if began, ok := CallStarted(c.transcript, c.id); ok {
			t.Errorf("%s: CallStarted = %v, true; want no start", c.name, began)
		}
	}
}

// The read finds the line at the end of a transcript longer than its window,
// and the window ends the search, as a line a session wrote long before the
// call it follows is not that call's.
func TestCallStartedReadsTheTranscriptsEnd(t *testing.T) {
	recorded, err := os.ReadFile(filepath.Join("testdata", "transcript.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	filler := bytes.Repeat([]byte(`{"type":"progress","data":"`+string(bytes.Repeat([]byte("x"), 1000))+`"}`+"\n"), 2*startWindow/1000)
	for _, c := range []struct {
		name string
		text []byte
		want bool
	}{
		{"the line after a long session", append(append([]byte{}, filler...), recorded...), true},
		{"the line before a window of other lines", append(append([]byte{}, recorded...), filler...), false},
	} {
		path := filepath.Join(t.TempDir(), "transcript.jsonl")
		if err := os.WriteFile(path, c.text, 0o644); err != nil {
			t.Fatal(err)
		}
		if _, ok := CallStarted(path, written); ok != c.want {
			t.Errorf("%s: CallStarted found the start %v, want %v", c.name, ok, c.want)
		}
	}
}
