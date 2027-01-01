package claudecode

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"time"
)

// startWindow is how much of a transcript's end CallStarted reads. The line it
// looks for is written as the call starts, and Claude Code writes far less than
// this between a call's start and the hooks that follow the call
// (specs/tk-fig1vfx/gas-city-search.md measures it).
const startWindow = 1 << 20

// CallStarted reports when the tool call id began, from the call-started line
// Claude Code writes to the session's transcript as it starts a call. Claude
// Code writes none for a Bash command it takes as read-only, so ok is false for
// such a call, as for a transcript it cannot read.
func CallStarted(transcript, id string) (began time.Time, ok bool) {
	if transcript == "" || id == "" {
		return time.Time{}, false
	}
	f, err := os.Open(transcript)
	if err != nil {
		return time.Time{}, false
	}
	defer func() { _ = f.Close() }()
	fi, err := f.Stat()
	if err != nil {
		return time.Time{}, false
	}
	from := max(fi.Size()-startWindow, 0)
	tail, err := io.ReadAll(io.NewSectionReader(f, from, fi.Size()-from))
	if err != nil {
		return time.Time{}, false
	}
	quoted := []byte(`"` + id + `"`)
	lines := bytes.Split(tail, []byte("\n"))
	for i := len(lines) - 1; i >= 0; i-- {
		if !bytes.Contains(lines[i], quoted) || !bytes.Contains(lines[i], []byte(`"call-started"`)) {
			continue
		}
		var rec struct {
			Type      string    `json:"type"`
			ToolUseID string    `json:"toolUseId"`
			Timestamp time.Time `json:"timestamp"`
		}
		if json.Unmarshal(lines[i], &rec) == nil && rec.Type == "call-started" && rec.ToolUseID == id {
			return rec.Timestamp, true
		}
	}
	return time.Time{}, false
}
