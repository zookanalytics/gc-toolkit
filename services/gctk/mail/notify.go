// Package mail is the mail domain: what the pack asks of Gas City's mail. Gas
// City owns every message, each mailbox and each read mark, and it requests a
// recipient's turn only for a sender who asks it to. The domain owns the notify
// ledger, the unread messages its pass has requested a turn for, and the lock
// its passes share, both in the city's .gc/runtime/packs/gc-toolkit. Its pass,
// `gctk mail notify`, which the mail-notify orders run when mail is sent or
// replied to and on a cadence, requests a turn for each listed agent's session
// that holds unread mail no notice has told it of. A listed agent's configured
// named session that has no session gets the same turn at its address, and the
// nudge to that address opens its session.
package mail

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/session"
)

const (
	// Deadline bounds a pass from its start: its wait for the lock, the
	// session list, and every inbox read, queue read and nudge, and
	// TestTheOrders holds it below each mail-notify order's timeout. The reads
	// of the named sessions and the roster are bounded by gascity.RosterWait
	// each instead. So a pass whose lock wait and session list take nearly all
	// of Deadline can run up to two of those bounds past it, and its order's
	// timeout can end it. Such a pass reads no mail after Deadline. Each
	// mailbox it leaves unread fails the run, which Gas City records, and the
	// next pass reads it.
	Deadline = 120 * time.Second
	// Parallel is how many sessions a pass reads and nudges at once.
	Parallel = 4
)

// Wakeable are the states, as gc session list prints them, of a session a pass
// may request a turn for: one running or starting, and one asleep, which the
// nudge's wake starts (StateActive and its siblings in
// internal/session/manager.go at gastownhall/gascity c377651cb318). A session
// in any other state keeps its mail waiting: one draining, drained, archived
// or closed has finished, one suspended or quarantined is held from running,
// one whose create failed is being cleaned up, and a state Gas City adds later
// is not woken until it is named here.
var Wakeable = []string{"active", "awake", "asleep", "creating", "start-pending"}

// City is Gas City as the pass reaches it: the session list, the named
// sessions the city's config lists and the roster of agents they run, a
// session's mail, the nudges still to be delivered to it, and the nudge.
type City interface {
	Sessions(ctx context.Context) ([]gascity.Session, error)
	NamedSessions() ([]gascity.NamedSession, error)
	Agents() ([]gascity.Agent, error)
	MailInbox(ctx context.Context, session string) (gascity.Inbox, error)
	NudgeQueue(ctx context.Context, session string) (gascity.NudgeQueue, error)
	NudgeWaitIdle(ctx context.Context, session, message string) gascity.Bounded
}

// Notify is the pass: for each session of a listed agent in a wakeable state,
// it reads the session's unread mail, and when a message from another sender
// is not in the ledger and no mail notice is still to be delivered to the
// session, it requests the session's turn with one nudge naming each new
// message's sender. It does the same for each configured named session of a
// listed agent that has no row in the session list and whose agent is not
// suspended, at the address its mailbox answers to before it has a session
// (gascity.NamedSession.Address). Gas City opens a named session for a nudge to
// its address, reopening its closed session or creating one
// (resolveSessionIDMaterializingNamed in cmd/gc/session_resolve.go at
// gastownhall/gascity 5568fd28150e). It records each message it nudged for in
// the ledger, which keeps a message only while it stays unread.
type Notify struct {
	City City
	// Agents names each agent whose sessions the pass reads, by the name its
	// pack gives it, such as converse-claude-opus, or with its binding, such
	// as gc-toolkit.converse-claude-opus.
	Agents []string
	// State is the directory the ledger and the lock live in.
	State string
	Now   func() time.Time
}

// Woken is a session the pass requested a turn for: the name the nudge
// addressed, the session's id or, for a named session the nudge opens, its
// address, the messages it named and their senders.
type Woken struct {
	Session  string   `json:"session"`
	Agent    string   `json:"agent,omitempty"`
	Messages []string `json:"messages"`
	From     []string `json:"from"`
}

// Told is a session holding new mail that the pass left alone because a mail
// notice is still to be delivered to it, which a sender's own --notify queues.
type Told struct {
	Session  string   `json:"session"`
	Messages []string `json:"messages"`
}

// Failed is a session the pass could not finish, by its id or a named
// session's address, and why. Its messages stay out of the ledger, so the next
// pass tries them again.
type Failed struct {
	Session string `json:"session"`
	Why     string `json:"why"`
}

// Record is what a pass did, which the verb prints.
type Record struct {
	Read   time.Time `json:"read"`
	Woken  []Woken   `json:"woken"`
	Told   []Told    `json:"told,omitempty"`
	Failed []Failed  `json:"failed,omitempty"`
}

// Summary is the record in one line.
func (rec *Record) Summary() string {
	if len(rec.Woken) == 0 {
		return "no session holds new mail that no notice has told it of"
	}
	woken := make([]string, len(rec.Woken))
	for i, w := range rec.Woken {
		woken[i] = fmt.Sprintf("%s for %s", w.Session, strings.Join(w.Messages, ", "))
	}
	return "requested a turn for " + strings.Join(woken, "; ")
}

// Outcome is what a run did: its record, nil when a read the whole pass rests
// on failed, and each thing that failed, any of which makes the run's exit
// non-zero.
type Outcome struct {
	Record   *Record
	Failures []string
}

// target is what a pass visits: a listed agent's session in a wakeable state,
// or a listed agent's configured named session that has no session. handle is
// the name each gc command addresses it by, the session's id or the named
// session's address, and own is every address its own mail comes from.
type target struct {
	handle string
	agent  string
	own    []string
}

// sessionTarget is the target a listed session is.
func sessionTarget(s gascity.Session) target {
	t := target{handle: s.ID, agent: s.AgentName}
	for _, a := range []string{s.ID, s.Name, s.Alias, s.AgentName, s.SessionName} {
		if a != "" {
			t.own = append(t.own, a)
		}
	}
	return t
}

// visit is what the pass found and did for one target: whether its inbox
// read, every unread message it holds, and what became of its new mail.
type visit struct {
	target target
	read   bool
	unread []string
	woken  *Woken
	told   *Told
	failed string
}

// Run makes one pass. Each session's reads and its nudge end when ctx does,
// or at Deadline from the start of the run, whichever comes first.
func (n *Notify) Run(ctx context.Context) Outcome {
	ctx, cancel := context.WithTimeout(ctx, Deadline)
	defer cancel()
	now := n.Now().UTC().Truncate(time.Second)
	release, err := lock(ctx, n.State)
	if err != nil {
		return Outcome{Failures: []string{err.Error()}}
	}
	defer release()
	led, err := readLedger(n.State)
	if err != nil {
		return Outcome{Failures: []string{err.Error() + ", so no session was nudged"}}
	}
	list, err := n.City.Sessions(ctx)
	if err == nil {
		_, err = session.Read(list)
	}
	if err != nil {
		return Outcome{Failures: []string{"the session list did not read, so no session's mail was read: " + err.Error()}}
	}
	var targets []target
	for _, s := range list {
		if n.listed(s.Template) && slices.Contains(Wakeable, s.State) {
			targets = append(targets, sessionTarget(s))
		}
	}
	named, unknown, namedErr := n.unopened(list)
	targets = append(targets, named...)
	visits := make([]visit, len(targets))
	sem := make(chan struct{}, Parallel)
	var wg sync.WaitGroup
	for i, t := range targets {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			visits[i] = n.visit(ctx, t, led)
		}()
	}
	wg.Wait()

	rec := &Record{Read: now, Woken: []Woken{}}
	var failures []string
	if namedErr != nil {
		failures = append(failures, "no named session that has no session was visited: "+namedErr.Error())
	}
	failures = append(failures, unknown...)
	next := ledger{}
	visited := map[string]bool{}
	for _, v := range visits {
		for _, a := range v.target.own {
			visited[a] = true
		}
		if v.read {
			for _, id := range v.unread {
				if e, ok := led[id]; ok {
					next[id] = e
				}
			}
		} else {
			for id, e := range led {
				if slices.Contains(v.target.own, e.Session) {
					next[id] = e
				}
			}
		}
		switch {
		case v.woken != nil:
			rec.Woken = append(rec.Woken, *v.woken)
			for _, id := range v.woken.Messages {
				next[id] = entry{Session: v.target.handle, At: now}
			}
		case v.told != nil:
			rec.Told = append(rec.Told, *v.told)
		case v.failed != "":
			rec.Failed = append(rec.Failed, Failed{Session: v.target.handle, Why: v.failed})
			failures = append(failures, v.target.handle+": "+v.failed)
		}
	}
	if namedErr != nil || len(unknown) > 0 {
		// A named session this pass could not look for, or found with no
		// address, may hold a message the ledger holds, so the ledger keeps it
		// until a pass reads that mail.
		for id, e := range led {
			if _, kept := next[id]; !kept && !visited[e.Session] {
				next[id] = e
			}
		}
	}
	if err := writeLedger(n.State, next); err != nil {
		failures = append(failures, err.Error())
	}
	return Outcome{Record: rec, Failures: failures}
}

// visit reads one target's mail and nudges it when it holds new mail that no
// notice has told it of.
func (n *Notify) visit(ctx context.Context, t target, led ledger) visit {
	v := visit{target: t}
	in, err := n.City.MailInbox(ctx, t.handle)
	if err != nil {
		v.failed = "its mail did not read: " + err.Error()
		return v
	}
	v.read = true
	own := map[string]bool{}
	for _, a := range append(slices.Clone(t.own), in.Addresses...) {
		if a != "" {
			own[a] = true
		}
	}
	var fresh []gascity.Message
	for _, m := range in.Unread {
		v.unread = append(v.unread, m.ID)
		if !own[m.From] && !led.has(m.ID) {
			fresh = append(fresh, m)
		}
	}
	if len(fresh) == 0 {
		return v
	}
	slices.SortStableFunc(fresh, func(a, b gascity.Message) int { return a.CreatedAt.Compare(b.CreatedAt) })
	ids := make([]string, len(fresh))
	var from []string
	for i, m := range fresh {
		ids[i] = m.ID
		if !slices.Contains(from, m.From) {
			from = append(from, m.From)
		}
	}
	q, err := n.City.NudgeQueue(ctx, t.handle)
	if err != nil {
		v.failed = "its nudges did not read, so whether a notice is still to tell it of its mail is unknown: " + err.Error()
		return v
	}
	if mailNotice(q) {
		v.told = &Told{Session: t.handle, Messages: ids}
		return v
	}
	if b := n.City.NudgeWaitIdle(ctx, t.handle, "You have mail from "+strings.Join(from, ", ")); b.Failure() != "" {
		v.failed = "the nudge did not land: " + b.Failure()
		return v
	}
	v.woken = &Woken{Session: t.handle, Agent: t.agent, Messages: ids, From: from}
	return v
}

// unopened is each listed agent's configured named session that has no row in
// list and whose agent the roster does not mark suspended, by the address Gas
// City gives it before it has a session, and why each named session of a
// listed agent whose address is not known was left out. A named session with a
// row in any state is the session list's to answer for. err is a read of the
// named sessions or of the roster that failed.
func (n *Notify) unopened(list []gascity.Session) (targets []target, unknown []string, err error) {
	named, err := n.City.NamedSessions()
	if err != nil {
		return nil, nil, err
	}
	roster, err := n.City.Agents()
	if err != nil {
		return nil, nil, err
	}
	for _, ns := range named {
		agent, address, err := ns.Address(roster)
		switch {
		case err != nil:
			if n.listed(ns.Template) {
				unknown = append(unknown, err.Error())
			}
		case n.listed(agent.QualifiedName) && !agent.Suspended && !hasRow(list, address):
			targets = append(targets, target{handle: address, agent: address, own: []string{address}})
		}
	}
	return targets, unknown, nil
}

// hasRow reports whether list holds the session of the named session at
// address, whose row carries the address as its alias, its name and its agent
// name.
func hasRow(list []gascity.Session, address string) bool {
	return slices.ContainsFunc(list, func(s gascity.Session) bool {
		return s.Alias == address || s.Name == address || s.AgentName == address
	})
}

// listed reports whether template, as gc session list prints it,
// <rig>/<binding>.<name> or <binding>.<name>, which is the form of an agent's
// qualified name too, is an agent the pass reads.
func (n *Notify) listed(template string) bool {
	qualified := template[strings.LastIndex(template, "/")+1:]
	_, name, _ := strings.Cut(qualified, ".")
	return slices.Contains(n.Agents, qualified) || (name != "" && slices.Contains(n.Agents, name))
}

// mailNotice reports whether a mail notice is still to be delivered to the
// session, from Gas City's nudge queue or its conversation lane, either of
// which a sender's --notify fills.
func mailNotice(q gascity.NudgeQueue) bool {
	for _, item := range slices.Concat(q.Pending, q.InFlight) {
		if item.Source == "mail" || item.Source == "gc:mail" {
			return true
		}
	}
	return false
}
