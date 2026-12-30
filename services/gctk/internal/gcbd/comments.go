package gcbd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
)

// ReadComments runs one `gc bd comments <id> --json` and returns the text of
// each comment on the bead's thread, in bd's order. bd prints null for a thread
// with no comment, and an error object with a non-zero exit for an id it does
// not hold.
func (c *Client) ReadComments(id string) ([]string, error) {
	var stderr bytes.Buffer
	cmd := c.command("bd", "comments", id, "--json")
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if cause := c.stopped(); cause != nil {
			return nil, &ReadError{ID: id, Reason: fmt.Sprintf("gc bd comments was stopped: %v", cause), Err: cause}
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return nil, &ReadError{ID: id, Reason: fmt.Sprintf("gc bd comments exited %d: %s", ee.ExitCode(), failure(out, stderr.String()))}
		}
		return nil, &ReadError{ID: id, Reason: fmt.Sprintf("gc bd comments did not run: %v", err)}
	}
	var rows []struct {
		Text *string `json:"text"`
	}
	if err := json.Unmarshal(Scrub(out), &rows); err != nil {
		return nil, &ReadError{ID: id, Reason: "gc bd comments printed no thread: " + err.Error()}
	}
	texts := make([]string, 0, len(rows))
	for _, r := range rows {
		if r.Text == nil {
			return nil, &ReadError{ID: id, Reason: "gc bd comments printed a comment with no text"}
		}
		texts = append(texts, *r.Text)
	}
	return texts, nil
}
