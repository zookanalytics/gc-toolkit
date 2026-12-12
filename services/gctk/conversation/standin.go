package conversation

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"text/template"
	"time"
)

// A stand-in reads a message a converse sitting is about to post to the
// operator the way the operator would, seeing only what the operator typed in
// the conversation and the message, and reports what it could not follow. The
// sitting revises once from the report. The report is never a verdict: nothing
// reads its predicted reply or its counts, and a read that does not come back
// leaves the message to post as written.

// StandInLimit bounds a stand-in read from its start to its report. Past it,
// the read's call is ended and the message posts unread, so a call that stalls
// never holds the operator's message. It is about twice the slowest read
// measured on either provider, so a slow but healthy read still comes back. Set
// lower, it cuts healthy reads on a slow day, whose messages post unread with
// the call's tokens spent for nothing. Set higher, it holds a message whose
// call stalled that much longer.
const StandInLimit = 60 * time.Second

// A Reader answers one prompt in one clean model turn: the reply's text and
// the tokens the turn used.
type Reader interface {
	Run(ctx context.Context, model, prompt string) (string, int, error)
}

// Draft is what a sitting gives its stand-in: each turn the operator typed in
// the conversation, verbatim and oldest first, and the message whole, as the
// operator will see it.
type Draft struct {
	Turns   []string
	Message string
}

// StandIn reads a draft the way the operator would.
type StandIn struct {
	// Questions reads the questions file: each provider's reader model in its
	// header, then the prompt, a text/template over the draft. It runs within
	// the read's limit.
	Questions func(ctx context.Context) (string, error)
	// Provider is the sitting's provider, which runs its reader.
	Provider string
	// Readers is each provider's reader, by provider.
	Readers map[string]Reader
	// OpeningAsk reads the request that opened the conversation, which the
	// reader sees in place of the operator's turns when they have typed none.
	OpeningAsk func(ctx context.Context) (string, error)
	// Limit bounds the read, StandInLimit when it is zero.
	Limit time.Duration
}

// Report is what a stand-in read came back with.
type Report struct {
	Text, Provider, Model string
	Tokens                int
	Elapsed               time.Duration
}

// Read runs the stand-in on d. An error is a read that did not come back,
// whatever its cause, and the message posts unread.
func (s StandIn) Read(ctx context.Context, d Draft) (Report, error) {
	limit := s.Limit
	if limit == 0 {
		limit = StandInLimit
	}
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	if s.Provider == "" {
		return Report{}, errors.New("no provider is set, so no reader runs")
	}
	reader, ok := s.Readers[s.Provider]
	if !ok {
		return Report{}, fmt.Errorf("no reader runs on the provider %q", s.Provider)
	}
	if s.Questions == nil {
		return Report{}, errors.New("nothing reads the questions file")
	}
	file, err := s.Questions(ctx)
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return Report{}, fmt.Errorf("the read ran past its limit of %s", limit)
	case err != nil:
		return Report{}, fmt.Errorf("the questions file did not read: %w", err)
	}
	q, err := parseQuestions(file)
	if err != nil {
		return Report{}, fmt.Errorf("the questions file does not read: %w", err)
	}
	model := q.models[s.Provider]
	if model == "" {
		return Report{}, fmt.Errorf("the questions file names no reader model for the provider %q", s.Provider)
	}
	ask := ""
	if len(d.Turns) == 0 {
		if s.OpeningAsk == nil {
			return Report{}, errors.New("the operator typed no turn, and nothing reads the request that opened the conversation")
		}
		if ask, err = s.OpeningAsk(ctx); err != nil {
			return Report{}, fmt.Errorf("the request that opened the conversation did not read: %w", err)
		}
	}
	prompt, err := q.render(d, ask)
	if err != nil {
		return Report{}, fmt.Errorf("the questions file does not render: %w", err)
	}
	start := time.Now()
	text, tokens, err := reader.Run(ctx, model, prompt)
	elapsed := time.Since(start)
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return Report{}, fmt.Errorf("the read ran past its limit of %s", limit)
	case err != nil:
		return Report{}, err
	}
	return Report{Text: text, Provider: s.Provider, Model: model, Tokens: tokens, Elapsed: elapsed}, nil
}

// ParseDraft reads a draft as a sitting writes it: one block for each turn the
// operator typed, between a line `<turn>` and a line `</turn>`, then one block
// for the message, between a line `<message>` and the last line `</message>`.
// Text outside the blocks, a block left open and an empty message are refused.
func ParseDraft(text string) (Draft, error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var d Draft
	for i := 0; i < len(lines); i++ {
		switch strings.TrimSpace(lines[i]) {
		case "":
		case "<turn>":
			end := -1
			for j := i + 1; j < len(lines); j++ {
				if strings.TrimSpace(lines[j]) == "</turn>" {
					end = j
					break
				}
			}
			if end < 0 {
				return Draft{}, fmt.Errorf("the <turn> on line %d is never closed by a line </turn>", i+1)
			}
			if t := strings.TrimSpace(strings.Join(lines[i+1:end], "\n")); t != "" {
				d.Turns = append(d.Turns, t)
			}
			i = end
		case "<message>":
			end := -1
			for j := len(lines) - 1; j > i; j-- {
				if strings.TrimSpace(lines[j]) == "</message>" {
					end = j
					break
				}
			}
			if end < 0 {
				return Draft{}, fmt.Errorf("the <message> on line %d is never closed by a line </message>", i+1)
			}
			if d.Message = strings.TrimSpace(strings.Join(lines[i+1:end], "\n")); d.Message == "" {
				return Draft{}, errors.New("the message is empty")
			}
			i = end
		default:
			return Draft{}, fmt.Errorf("line %d stands outside a <turn> or <message> block", i+1)
		}
	}
	if d.Message == "" {
		return Draft{}, errors.New("no <message> block holds the message")
	}
	return d, nil
}

// questions is a parsed questions file.
type questions struct {
	models map[string]string
	prompt *template.Template
}

// parseQuestions reads the header, a line `---`, a line `<provider>: <model>`
// for each provider and a line `---`, then the prompt.
func parseQuestions(file string) (questions, error) {
	rest, ok := strings.CutPrefix(file, "---\n")
	if !ok {
		return questions{}, errors.New("it does not open with a --- header")
	}
	header, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return questions{}, errors.New("its header is never closed by a line ---")
	}
	q := questions{models: map[string]string{}}
	for _, line := range strings.Split(header, "\n") {
		provider, model, ok := strings.Cut(line, ":")
		provider, model = strings.TrimSpace(provider), strings.TrimSpace(model)
		if !ok || provider == "" || model == "" {
			return questions{}, fmt.Errorf("the header line %q is not <provider>: <model>", line)
		}
		q.models[provider] = model
	}
	t, err := template.New("stand-in").Option("missingkey=error").Parse(body)
	if err != nil {
		return questions{}, err
	}
	q.prompt = t
	return q, nil
}

// render is the prompt for d, with ask in place of the turns when d has none.
func (q questions) render(d Draft, ask string) (string, error) {
	type turn struct {
		N    int
		Text string
	}
	data := struct {
		Turns      []turn
		OpeningAsk string
		Message    string
	}{OpeningAsk: ask, Message: d.Message}
	for i, t := range d.Turns {
		data.Turns = append(data.Turns, turn{N: i + 1, Text: t})
	}
	var b strings.Builder
	if err := q.prompt.Execute(&b, data); err != nil {
		return "", err
	}
	return b.String(), nil
}
