package session

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// Listed is a prompt a session waits at now, as Gas City lists the prompts
// sessions wait at (GET /v0/city/{city}/pending, humaHandleCityPending in
// internal/api/huma_handlers_sessions_query.go at gastownhall/gascity
// 7d17f8fcd8): the session's id and the prompt's request id.
type Listed struct {
	Session string `json:"session_id"`
	Request string `json:"request_id"`
}

// Prompt is a stuck prompt as a reader names it on the work it holds up: the
// session that waits, the bead Gas City's escalation names it holding, when
// the prompt appeared, and Words, one sentence naming the agent, how long it
// has waited, the prompt and the command that answers it.
type Prompt struct {
	Session string
	Bead    string
	Since   time.Time
	Words   string
}

// LineCap is how many characters of a prompt's command or question a
// Prompt's Words carry. The alert's mail carries more (CommandCap), and
// `gc session peek` shows the prompt whole.
const LineCap = 240

// Stuck is each stuck prompt, oldest first, with its Words at now: each prompt
// the prompt alert's ledger in dir holds open that waiting still lists. An
// open incident is the alert's own definition of a stuck prompt, a pool seat's
// newest prompt that Gas City escalated the seat for and whose clear no pass
// has read, so the mail and a reader of Stuck name the same prompts. waiting
// drops the one answered since the alert's last pass, and the one whose
// session is gone, for which Gas City may record no clear. A ledger that is not
// there holds none, and one that does not read is an error. Stuck reads the
// ledger without the passes' lock: a pass replaces it whole by a rename, so a
// read sees the ledger before a pass or after it.
func Stuck(dir string, waiting []Listed, now time.Time) ([]Prompt, error) {
	led, err := readAlerts(dir)
	if err != nil {
		return nil, err
	}
	up := map[Listed]bool{}
	for _, w := range waiting {
		up[w] = true
	}
	keys := slices.SortedFunc(maps.Keys(led), func(x, y string) int {
		return cmp.Or(led[x].Appeared.Compare(led[y].Appeared), cmp.Compare(x, y))
	})
	var out []Prompt
	for _, key := range keys {
		inc := led[key]
		if inc.Cleared != nil || !up[Listed{Session: inc.Session, Request: inc.Request}] {
			continue
		}
		out = append(out, Prompt{Session: inc.Session, Bead: inc.Seat.Bead, Since: inc.Appeared, Words: inc.words(now)})
	}
	return out, nil
}

// words is the incident in one sentence at now.
func (inc *incident) words(now time.Time) string {
	return fmt.Sprintf("Session %s, %s, has waited %s at %s since %s: %s. Answer it in the session's terminal: gc session attach %s",
		inc.Session, inc.who(), span(now.Sub(inc.Appeared)), inc.Prompt.called(), utc(inc.Appeared),
		strings.TrimSuffix(inc.Prompt.line(), "."), inc.Session)
}

// called is what a prompt of its kind is called: an approval prompt, a
// question, or a prompt of the kind Gas City records.
func (p prompt) called() string {
	switch p.Kind {
	case "approval":
		return "an approval prompt"
	case "question":
		return "a question"
	case "":
		return "a prompt"
	}
	return "a " + p.Kind + " prompt"
}

// line is the prompt on one line: an approval's tool and command, or Gas
// City's one line of it when it recorded no command, and a question's header,
// the question and its options, each cut at LineCap.
func (p prompt) line() string {
	flat := func(s string) string { return clip(strings.Join(strings.Fields(s), " "), LineCap) }
	switch p.Kind {
	case "approval":
		if cmd := p.Metadata["command"]; cmd != "" {
			if tool := p.Metadata["tool_name"]; tool != "" {
				return tool + ": " + flat(cmd)
			}
			return flat(cmd)
		}
	case "question":
		q := flat(p.Prompt)
		if h := p.Metadata["header"]; h != "" {
			q = h + ": " + q
		}
		if len(p.Options) > 0 {
			q += " (options: " + flat(strings.Join(p.Options, "; ")) + ")"
		}
		return q
	}
	if p.Prompt == "" {
		return "Gas City recorded no text for it"
	}
	return flat(p.Prompt)
}
