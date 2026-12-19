package gascity

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Message is one mail message as gc prints it (mail.Message in internal/mail
// at gastownhall/gascity c377651cb318), less its body, which no reader here
// needs.
type Message struct {
	ID        string    `json:"id"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	Subject   string    `json:"subject"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	Read      bool      `json:"read"`
}

// Inbox is what one `gc mail inbox <session> --json` answered: every address
// the session's mailbox answers to, its alias, its id and its earlier aliases
// among them, and the messages to any of them it has not read
// (doMailInboxTargetWithJSON and jsonRecipients in cmd/gc/cmd_mail.go at
// gastownhall/gascity c377651cb318).
type Inbox struct {
	Addresses []string
	Unread    []Message
}

// MailInbox reads `gc mail inbox <session> --json` once. gc prints the
// messages of a session's inbox that holds no unread mail as null (Inbox.Unread
// in internal/mail/beadmail/inbox.go at gastownhall/gascity c377651cb318), and
// that reads as an empty inbox. A read that fails, or prints no JSON object
// whose messages key holds a list or null, is an error, never an empty inbox.
func (c *City) MailInbox(ctx context.Context, session string) (Inbox, error) {
	b := c.runBounded(ctx, c.bin, "mail", "inbox", session, "--json")
	if f := b.Failure(); f != "" {
		return Inbox{}, fmt.Errorf("gc mail inbox %s did not read: %s", session, f)
	}
	var out struct {
		Recipients []string        `json:"recipients"`
		Messages   json.RawMessage `json:"messages"`
	}
	var unread []Message
	if err := json.Unmarshal([]byte(strings.TrimSpace(b.Stdout)), &out); err != nil || out.Messages == nil ||
		json.Unmarshal(out.Messages, &unread) != nil {
		return Inbox{}, fmt.Errorf("gc mail inbox %s printed no message list that reads: %s", session, clipLine(b.Stdout))
	}
	return Inbox{Addresses: out.Recipients, Unread: unread}, nil
}

// MailSend is one message to send: its recipient, subject and body, the key
// Gas City keeps a second live copy of it out of the recipient's mailbox by,
// and whether to request the recipient's turn.
type MailSend struct {
	To, Subject, Body, Dedup string
	Notify                   bool
}

// MailSent is what a send answered: the message's id, and whether the
// recipient's mailbox already held a live message with the send's dedup key,
// so that nothing was sent.
type MailSent struct {
	ID      string
	Already bool
}

// SendMail runs one `gc mail send <to> --subject <s> --message <body> --json`,
// with --dedup when m names a key and --notify when m asks for it, ended once
// ctx ends. gc prints one JSON result when the mailbox holds the message, and
// with a dedup key it answers already_done, sending nothing, while a live
// message with that key is in the mailbox (doMailSendJSON in cmd/gc/cmd_mail.go
// at gastownhall/gascity 6dce31bbb6). A send that fails, or answers no result
// with ok and an id, is an error.
func (c *City) SendMail(ctx context.Context, m MailSend) (MailSent, error) {
	args := []string{"mail", "send", m.To, "--subject=" + m.Subject, "--message=" + m.Body, "--json"}
	if m.Dedup != "" {
		args = append(args, "--dedup="+m.Dedup)
	}
	if m.Notify {
		args = append(args, "--notify")
	}
	b := c.runBounded(ctx, c.bin, args...)
	if f := b.Failure(); f != "" {
		return MailSent{}, fmt.Errorf("gc mail send %s did not send: %s", m.To, f)
	}
	var out struct {
		OK          bool   `json:"ok"`
		ID          string `json:"id"`
		AlreadyDone bool   `json:"already_done"`
	}
	line := strings.TrimSpace(b.Stdout)
	if i := strings.LastIndexByte(line, '\n'); i >= 0 {
		line = line[i+1:]
	}
	if err := json.Unmarshal([]byte(line), &out); err != nil || !out.OK || out.ID == "" {
		return MailSent{}, fmt.Errorf("gc mail send %s printed no result that says it sent: %s", m.To, clipLine(b.Stdout))
	}
	return MailSent{ID: out.ID, Already: out.AlreadyDone}, nil
}

// QueuedNudge is one nudge `gc nudge status` lists for a session: its source,
// "mail" for a mail notice from the nudge queue and "gc:mail" for one the
// session's conversation lane carries, and the bead it is about where the
// queue names one (nudgequeue.Item in internal/nudgequeue/state.go,
// deliverMailNotifyLegacy in cmd/gc/cmd_nudge.go and laneNudgeItem in
// cmd/gc/nudge_lane_status.go, at gastownhall/gascity c377651cb318).
type QueuedNudge struct {
	ID        string `json:"id"`
	Source    string `json:"source"`
	Reference *struct {
		Kind string `json:"kind"`
		ID   string `json:"id"`
	} `json:"reference,omitempty"`
}

// NudgeQueue is what one `gc nudge status <session> --json` answered: the
// nudges still to be delivered to the session, those waiting and those being
// delivered now.
type NudgeQueue struct {
	Pending, InFlight []QueuedNudge
}

// NudgeQueue reads `gc nudge status <session> --json` once. gc exits 1 when it
// cannot read every one of the session's lane operations, and a read that
// fails, or prints no JSON object carrying both lists, is an error, never an
// empty queue.
func (c *City) NudgeQueue(ctx context.Context, session string) (NudgeQueue, error) {
	b := c.runBounded(ctx, c.bin, "nudge", "status", session, "--json")
	if f := b.Failure(); f != "" {
		return NudgeQueue{}, fmt.Errorf("gc nudge status %s did not read: %s", session, f)
	}
	var out struct {
		Pending  *[]QueuedNudge `json:"pending"`
		InFlight *[]QueuedNudge `json:"in_flight"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(b.Stdout)), &out); err != nil || out.Pending == nil || out.InFlight == nil {
		return NudgeQueue{}, fmt.Errorf("gc nudge status %s printed no nudge lists that read: %s", session, clipLine(b.Stdout))
	}
	return NudgeQueue{Pending: *out.Pending, InFlight: *out.InFlight}, nil
}

// NudgeWaitIdle runs one `gc session nudge --delivery wait-idle <session>
// <message>`, ended once ctx ends. The message arrives as a prompt at the
// session's next idle boundary and never inside a running turn. A session
// that is not running gets it queued with a wake requested for it, and a busy
// one gets it queued for that boundary (deliverSessionNudgeLegacy in
// cmd/gc/cmd_nudge.go at gastownhall/gascity c377651cb318). Its exit is the
// outcome: 0 when the nudge was delivered or queued.
func (c *City) NudgeWaitIdle(ctx context.Context, session, message string) Bounded {
	return c.runBounded(ctx, c.bin, "session", "nudge", "--delivery", "wait-idle", session, message)
}

// MailPeek reads one message with `gc mail peek <id> --json`, which leaves it
// unread and prints it under "message" (mailMessageJSONResult in
// cmd/gc/cmd_mail.go at gastownhall/gascity 6dce31bbb6). A message that does
// not read, or reads with no subject, is an error.
func (c *City) MailPeek(ctx context.Context, id string) (Message, error) {
	b := c.runBounded(ctx, c.bin, "mail", "peek", id, "--json")
	if f := b.Failure(); f != "" {
		return Message{}, fmt.Errorf("gc mail peek %s did not read: %s", id, f)
	}
	var out struct {
		Message *Message `json:"message"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(b.Stdout)), &out); err != nil || out.Message == nil || out.Message.Subject == "" {
		return Message{}, fmt.Errorf("gc mail peek %s printed no message with a subject: %s", id, clipLine(b.Stdout))
	}
	return *out.Message, nil
}

// MailArchive archives one message with `gc mail archive <id>`.
func (c *City) MailArchive(ctx context.Context, id string) error {
	if f := c.runBounded(ctx, c.bin, "mail", "archive", id).Failure(); f != "" {
		return fmt.Errorf("gc mail archive %s failed: %s", id, f)
	}
	return nil
}

// MailMarkUnread marks one message unread with `gc mail mark-unread <id>`.
func (c *City) MailMarkUnread(ctx context.Context, id string) error {
	if f := c.runBounded(ctx, c.bin, "mail", "mark-unread", id).Failure(); f != "" {
		return fmt.Errorf("gc mail mark-unread %s failed: %s", id, f)
	}
	return nil
}
