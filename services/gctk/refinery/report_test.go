package refinery

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	gcfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
)

func (c *city) report(t *testing.T, rt *gcfake.Runtime) Acted {
	t.Helper()
	q := &Queue{City: c, Open: c.open, Now: func() time.Time { return t0 }}
	return (&Report{Look: q, Scripts: rt}).Run(context.Background())
}

// stuckNow reads the queues as the look does, and records nothing.
func (c *city) stuckNow(t *testing.T) []string {
	t.Helper()
	out := (&Queue{City: c, Open: c.open, Now: func() time.Time { return t0 }}).Read(context.Background())
	if len(out.Failures) > 0 {
		t.Fatal(out.Failures)
	}
	return stuckIDs(out.Record)
}

// writers stands in for the two pack writers an act could run, each changing
// the store of the rig its call names as the real one does, and printing the
// real one's line. patrol-finding.sh files a finding under its key, or counts
// an occurrence on the one open under it, and a finding that names no subject
// draws no edge. human-gate.sh files a human gate that blocks its subject.
type writers struct {
	c        *city
	rt       *gcfake.Runtime
	findings []string
	gates    []string
	text     map[string]string
}

func (c *city) writers() *writers {
	w := &writers{c: c, text: map[string]string{}}
	w.rt = &gcfake.Runtime{OnScript: w.run}
	return w
}

func (w *writers) run(call gcfake.Call) gascity.Result {
	arg := func(flag string) string {
		if i := slices.Index(call.Args, flag); i >= 0 && i+1 < len(call.Args) {
			return call.Args[i+1]
		}
		return ""
	}
	var s *fake.Store
	for _, rig := range []gascity.Rig{hq, tools} {
		if rig.Name == arg("--rig") || call.Name == "human-gate.sh" && rig == tools {
			s = w.c.stores[rig.Store()]
		}
	}
	if s == nil {
		return gascity.Result{Code: 1, Output: call.Name + ": no store for the call"}
	}
	switch call.Name {
	case "patrol-finding.sh":
		key, message, prior := arg("--key"), arg("--message"), ""
		for i := len(w.findings) - 1; i >= 0; i-- {
			b, _ := s.Row(w.findings[i])
			if b.Metadata["finding.key"] != key {
				continue
			}
			if b.Status == "closed" {
				prior = b.ID
				break
			}
			n, _ := strconv.Atoi(b.Metadata["finding.occurrences"])
			b.Metadata["finding.occurrences"] = strconv.Itoa(n + 1)
			s.Put(b)
			noted := "text unchanged"
			if w.text[key] != message {
				noted = "and a one-line note of the changed text"
			}
			w.text[key] = message
			return gascity.Result{Output: fmt.Sprintf("patrol-finding: %s already tracks [%s] — recorded occurrence %d, %s\n", b.ID, key, n+1, noted)}
		}
		id := fmt.Sprintf("tk-f%d", len(w.findings)+1)
		s.Put(fake.Bead{ID: id, Title: arg("--title"), Status: "open", IssueType: "bug", Description: message,
			Metadata: map[string]string{"finding.key": key, "finding.scope": arg("--scope"), "finding.occurrences": "1"}})
		w.findings = append(w.findings, id)
		w.text[key] = message
		line := fmt.Sprintf("patrol-finding: filed %s for [%s]", id, key)
		if prior != "" {
			line += " (recurrence of closed " + prior + ")"
		}
		return gascity.Result{Output: line + "\n"}
	case "human-gate.sh":
		subject, id := arg("--subject"), fmt.Sprintf("tk-g%d", len(w.gates)+1)
		s.Put(fake.Bead{ID: id, Title: "gate", Status: "open", IssueType: "gate", AwaitType: "human", AwaitID: arg("--key")})
		if _, err := s.AddEdge(subject, id, gcbd.EdgeBlocks); err != nil {
			return gascity.Result{Code: 1, Output: "human-gate: " + err.Error()}
		}
		s.List(subject, id)
		s.Mark(subject)
		w.gates = append(w.gates, id)
		return gascity.Result{Output: fmt.Sprintf("human-gate: filed gate %s on %s [%s]\n%s\n", id, subject, arg("--key"), id)}
	}
	return gascity.Result{Code: 127, Output: call.Name + ": not found"}
}

// Two handoffs stuck with one refinery are one finding in the refinery's rig,
// filed through the finding writer, and no gate. The finding holds neither
// handoff, so the queue still reads both as stuck, free for the refinery to
// take. The act records no event, so it does not fire itself.
func TestTheActFilesOneFindingForARefinerysStuckHandoffsAndHoldsNone(t *testing.T) {
	c := newCity()
	c.handoff("tk-1", 5*time.Hour)
	c.handoff("tk-2", 6*time.Hour)
	c.handoff("tk-3", time.Hour)
	w := c.writers()
	out := c.report(t, w.rt)
	if len(out.Failures) > 0 {
		t.Fatal(out.Failures)
	}
	if len(c.Emitted()) != 0 {
		t.Errorf("the act recorded %v", c.Emitted())
	}
	if len(w.gates) != 0 || len(w.findings) != 1 {
		t.Fatalf("gates %v, findings %v", w.gates, w.findings)
	}
	if got := c.stuckNow(t); !reflect.DeepEqual(got, []string{"tk-1", "tk-2"}) {
		t.Errorf("after the act the queue reads %v stuck, not both handoffs", got)
	}
	calls := w.rt.Scripts()
	want := []string{"--rig", "tools", "--scope", "witness-findings", "--key", "stuck-handoffs.tools.gc-toolkit.refinery", "--title"}
	if len(calls) != 1 || calls[0].Name != "patrol-finding.sh" || !reflect.DeepEqual(calls[0].Args[:len(want)], want) {
		t.Fatalf("calls %+v", calls)
	}
	if slices.Contains(calls[0].Args, "--about") || slices.Contains(calls[0].Args, "--distinct") {
		t.Errorf("the finding names a subject: %q", calls[0].Args)
	}
	title, message := calls[0].Args[len(want)], calls[0].Args[len(want)+2]
	if title != ref+" has 2 handoffs unprepared past 4 hours, held by nothing" {
		t.Errorf("title %q", title)
	}
	for _, part := range []string{"the refinery " + ref + ",", "- tk-1, since " + stamp(5*time.Hour), "- tk-2, since " + stamp(6*time.Hour)} {
		if !strings.Contains(message, part) {
			t.Errorf("message lacks %q: %s", part, message)
		}
	}
	if strings.Contains(message, "tk-3") {
		t.Errorf("message names the fresh handoff: %s", message)
	}
	wantFiled := []Filed{{Rig: "tools", Refinery: ref, Beads: []string{"tk-1", "tk-2"}, Key: "stuck-handoffs.tools.gc-toolkit.refinery"}}
	for i := range out.Filed {
		out.Filed[i].Output = ""
	}
	if !reflect.DeepEqual(out.Filed, wantFiled) {
		t.Errorf("filed %+v", out.Filed)
	}
}

// A later run while the finding is open passes the same key and the same
// text, so the writer counts an occurrence on that finding and files no
// second one. Once the finding is closed with a handoff still stuck, the next
// run files a new one.
func TestARepeatCountsOnTheOpenFindingAndAClosedOneIsFiledAgain(t *testing.T) {
	c := newCity()
	c.handoff("tk-1", 5*time.Hour)
	c.handoff("tk-2", 6*time.Hour)
	w := c.writers()
	c.report(t, w.rt)
	again := c.report(t, w.rt)
	if len(again.Failures) > 0 || len(again.Filed) != 1 {
		t.Fatalf("failures %v, filed %+v", again.Failures, again.Filed)
	}
	if len(w.findings) != 1 {
		t.Fatalf("findings %v", w.findings)
	}
	s := c.stores[tools.Store()]
	f, _ := s.Row(w.findings[0])
	if f.Metadata["finding.occurrences"] != "2" || !strings.Contains(again.Filed[0].Output, "recorded occurrence 2, text unchanged") {
		t.Errorf("occurrences %q, writer said %q", f.Metadata["finding.occurrences"], again.Filed[0].Output)
	}
	f.Status = "closed"
	s.Put(f)
	after := c.report(t, w.rt)
	if len(after.Failures) > 0 || len(w.findings) != 2 {
		t.Fatalf("failures %v, findings %v", after.Failures, w.findings)
	}
	if !strings.Contains(after.Filed[0].Output, "filed "+w.findings[1]+" for [stuck-handoffs.tools.gc-toolkit.refinery] (recurrence of closed "+w.findings[0]+")") {
		t.Errorf("writer said %q", after.Filed[0].Output)
	}
}

// Each refinery whose queue holds a stuck handoff gets a finding of its own,
// naming only its handoffs.
func TestEachRefineryGetsAFindingOfItsOwn(t *testing.T) {
	c := newCity()
	const other = "tools/other.refinery"
	c.AgentList = append(c.AgentList, gascity.Agent{Name: "refinery", QualifiedName: other, Dir: "tools"})
	c.handoff("tk-1", 5*time.Hour)
	b := c.handoff("tk-2", 5*time.Hour)
	b.Assignee = other
	c.stores[tools.Store()].Put(b)
	w := c.writers()
	out := c.report(t, w.rt)
	if len(out.Failures) > 0 {
		t.Fatal(out.Failures)
	}
	var got []string
	for _, f := range out.Filed {
		got = append(got, f.Key+"="+strings.Join(f.Beads, ","))
	}
	if want := []string{"stuck-handoffs.tools.gc-toolkit.refinery=tk-1", "stuck-handoffs.tools.other.refinery=tk-2"}; !reflect.DeepEqual(got, want) {
		t.Errorf("filed %v, want %v", got, want)
	}
}

// A finding the writer does not file fails the run, and a queue that does not
// read files nothing for it.
func TestTheActFailsForAFindingNotFiled(t *testing.T) {
	c := newCity()
	c.handoff("tk-1", 5*time.Hour)
	rt := &gcfake.Runtime{OnScript: func(gcfake.Call) gascity.Result {
		return gascity.Result{Code: 1, Output: "patrol-finding: could not file"}
	}}
	out := c.report(t, rt)
	if len(out.Filed) != 0 || len(out.Failures) != 1 || !strings.Contains(out.Failures[0], "patrol-finding.sh filed nothing for "+ref) {
		t.Errorf("filed %+v, failures %v", out.Filed, out.Failures)
	}
	c.openErr[tools.Store()] = context.DeadlineExceeded
	rt = &gcfake.Runtime{}
	if out := c.report(t, rt); len(out.Failures) != 1 || len(rt.Scripts()) != 0 {
		t.Errorf("failures %v, calls %v", out.Failures, rt.Scripts())
	}
}

// The finding asks its first reaction to settle the stall, not a person to
// inspect it. The note the writer makes of a changed text carries the text's
// first 200 characters, with each run of whitespace one space, and the command
// that lists the refinery's queue is among them. The text names what to read
// next and what settles each case, and its nudge names the handoff that has
// waited longest.
func TestTheFindingAsksForADisposition(t *testing.T) {
	const long = "growth-factor-rig/gc-toolkit.refinery"
	args := FindingArgs("growth-factor-rig", long, []Stuck{
		{Rig: "growth-factor-rig", Bead: "gf-1", Refinery: long, Since: t0.Add(-5 * time.Hour)},
		{Rig: "growth-factor-rig", Bead: "gf-2", Refinery: long, Since: t0.Add(-9 * time.Hour)},
	})
	message := args[len(args)-1]
	head := []rune(strings.Join(strings.Fields(message), " "))
	if len(head) > 200 {
		head = head[:200]
	}
	if list := "`gc bd --rig growth-factor-rig list --assignee " + long + "`"; !strings.Contains(string(head), list) {
		t.Errorf("the first 200 characters lack %s: %s", list, string(head))
	}
	for _, part := range []string{
		"Nothing holds them, this finding included",
		"`gc session peek " + long + "`",
		"working through its queue: nothing,",
		"idle: a nudge. `gc session wake " + long + "`",
		"`gc session nudge " + long + " \"gf-2 is assigned to you and ready\"`",
		"silent after a nudge: a decision for the operator.",
		"`gc session reset " + long + "`",
	} {
		if !strings.Contains(message, part) {
			t.Errorf("message lacks %q: %s", part, message)
		}
	}
	if strings.Contains(strings.ToLower(message), "inspect") {
		t.Errorf("message asks for an inspection: %s", message)
	}
}

// A name becomes a key the writer takes, with each character it refuses a dot.
func TestAKeyCarriesTheRefinerysName(t *testing.T) {
	for name, want := range map[string]string{
		"tools/gc-toolkit.refinery": "tools.gc-toolkit.refinery",
		"gc-toolkit.refinery":       "gc-toolkit.refinery",
		"my rig/x:refinery":         "my.rig.x.refinery",
	} {
		if got := keyPart(name); got != want {
			t.Errorf("keyPart(%q) = %q, want %q", name, got, want)
		}
	}
}
