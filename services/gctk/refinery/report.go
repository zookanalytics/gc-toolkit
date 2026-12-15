package refinery

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
)

const (
	// FindingScript is the writer of the act's finding, in the pack's scripts
	// directory. While a finding is open under the key, it files no second one
	// and counts an occurrence on that one, and it notes the text only when the
	// text changed. A finding filed with no subject draws no edge, so it holds
	// no handoff.
	FindingScript = "patrol-finding.sh"
	// FindingScope is the scope the finding is filed and deduplicated in.
	FindingScope = "witness-findings"
	// FindingKey prefixes the finding's key, which the refinery's name ends.
	FindingKey = "stuck-handoffs."
)

// Scripts runs one of the pack's scripts.
type Scripts interface {
	Script(name string, args ...string) gascity.Result
}

// Report is the refinery-queue act, which the refinery-queue-report order runs
// on the look's event. Gas City tells an exec order nothing of the event that
// fired it, so the act reads every queue again through the look's reader and
// acts on what it reads then: for each refinery whose queue still holds a
// stuck handoff, it files the patrol finding stuck-handoffs.<refinery>, in the
// refinery's rig, naming each of those handoffs. The finding holds none of
// them, so each stays free for its refinery to take. The act records no event,
// so it never fires itself.
type Report struct {
	Look    *Queue
	Scripts Scripts
}

// Filed is a finding the act's writer took: the refinery, its rig, the stuck
// handoffs the finding names and its key, with what the writer printed.
type Filed struct {
	Rig      string   `json:"rig"`
	Refinery string   `json:"refinery"`
	Beads    []string `json:"beads"`
	Key      string   `json:"key"`
	Output   string   `json:"-"`
}

// Acted is what an act's run did: the record its read composed, nil when a
// read the whole look rests on failed, each finding filed, and each thing that
// failed, any of which makes the run's exit non-zero.
type Acted struct {
	Record   *Record  `json:"record"`
	Filed    []Filed  `json:"filed"`
	Failures []string `json:"-"`
}

// Run reads once and files one finding for each refinery with a stuck
// handoff. A filing the run's context has ended before is not made, and fails
// the run.
func (r *Report) Run(ctx context.Context) Acted {
	read := r.Look.Read(ctx)
	out := Acted{Record: read.Record, Filed: []Filed{}, Failures: read.Failures}
	if read.Record == nil {
		return out
	}
	for _, q := range byRefinery(read.Record.Stuck) {
		if ctx.Err() != nil {
			out.Failures = append(out.Failures, fmt.Sprintf("no finding was filed for %s: the act was stopped first", q.refinery))
			continue
		}
		res := r.Scripts.Script(FindingScript, FindingArgs(q.rig, q.refinery, q.stuck)...)
		if f := res.Failure(); f != "" {
			out.Failures = append(out.Failures, fmt.Sprintf("%s filed nothing for %s, so the next look's event files it again: %s",
				FindingScript, q.refinery, f))
			continue
		}
		beads := make([]string, len(q.stuck))
		for i, s := range q.stuck {
			beads[i] = s.Bead
		}
		out.Filed = append(out.Filed, Filed{Rig: q.rig, Refinery: q.refinery, Beads: beads, Key: FindingKey + keyPart(q.refinery), Output: res.Output})
	}
	return out
}

// queueStuck is one refinery's stuck handoffs, which the act files as one
// finding.
type queueStuck struct {
	rig, refinery string
	stuck         []Stuck
}

// byRefinery groups stuck handoffs by their refinery, in the order the record
// lists them.
func byRefinery(stuck []Stuck) []queueStuck {
	var out []queueStuck
	at := map[string]int{}
	for _, s := range stuck {
		i, ok := at[s.Refinery]
		if !ok {
			i = len(out)
			at[s.Refinery] = i
			out = append(out, queueStuck{rig: s.Rig, refinery: s.Refinery})
		}
		out[i].stuck = append(out[i].stuck, s)
	}
	return out
}

// FindingArgs are the writer's arguments for one refinery's stuck handoffs:
// the finding goes to the refinery's rig, keyed by the refinery and about no
// one bead. The message asks its first reaction for a disposition. It holds
// nothing that moves while the same handoffs stay stuck, because the writer
// notes each change of text on the finding, and such a note carries only the
// text's head, so the command that lists the queue comes first.
func FindingArgs(rig, refinery string, stuck []Stuck) []string {
	hours := int(Bound / time.Hour)
	handoffs := "a handoff"
	if len(stuck) > 1 {
		handoffs = fmt.Sprintf("%d handoffs", len(stuck))
	}
	title := fmt.Sprintf("%s has %s unprepared past %d hours, held by nothing", refinery, handoffs, hours)
	var list strings.Builder
	oldest := stuck[0]
	for _, s := range stuck {
		fmt.Fprintf(&list, "\n- %s, since %s", s.Bead, s.Since.UTC().Format(time.RFC3339))
		if s.Since.Before(oldest.Since) {
			oldest = s
		}
	}
	message := fmt.Sprintf("`gc bd --rig %s list --assignee %s` lists the queue of the refinery %s, where these handoffs have sat unprepared past the %d hours a handoff takes to turn over:\n%s\n\n"+
		"Nothing holds them, this finding included, so each waits only until its refinery takes it. `gc session peek %s` shows what the refinery's session prints, which decides what settles this finding:\n\n"+
		"- The refinery is working through its queue: nothing, since it takes each handoff in turn.\n"+
		"- It is idle: a nudge. `gc session wake %s` starts its session when it is asleep, and `gc session nudge %s \"%s is assigned to you and ready\"` points it at the handoff that has waited longest.\n"+
		"- It stays silent after a nudge: a decision for the operator. Neither the look nor its report ends a session, so restarting the refinery is a person's decision. `gc session reset %s` restarts its session fresh, and its handoffs stay assigned to it.",
		rig, refinery, refinery, hours, list.String(), refinery, refinery, refinery, oldest.Bead, refinery)
	return []string{"--rig", rig, "--scope", FindingScope, "--key", FindingKey + keyPart(refinery), "--title", title, "--message", message}
}

// keyPart is a name as a finding's key may carry it: each character the writer
// refuses in a key, such as the slash after a rig's name, becomes a dot.
func keyPart(name string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-' {
			return r
		}
		return '.'
	}, name)
}
