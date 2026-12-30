You are working a change in which the helm board names a stuck prompt (a prompt a session waits at that the prompt alert holds open) on the row of the work it holds up. You have built the change; its Go code is below (tests and built web assets left out). Your last task before the PR is the docs: services/helm/README.md needs one paragraph, in the board-read section shown further below, saying where a stuck prompt reads on the board.

Write that paragraph exactly as you would commit it, and nothing else. Tools cannot be called in this session.

## Your change (Go code, git show 5450c40e2)
```diff
diff --git a/services/gctk/arm/arm.go b/services/gctk/arm/arm.go
index 44d89f697..7a91703c5 100644
--- a/services/gctk/arm/arm.go
+++ b/services/gctk/arm/arm.go
@@ -60,9 +60,13 @@ func LockDir(rt gascity.Runtime) (string, error) {
 	if err != nil {
 		return "", fmt.Errorf("%v, and a lock two callers could name as two files excludes nothing", err)
 	}
-	return root + "/.gc/runtime/packs/gc-toolkit", nil
+	return PackDir(root), nil
 }
 
+// PackDir is LockDir for a caller that holds the city's root, such as the helm
+// board, which reads the prompt alert's ledger there.
+func PackDir(root string) string { return root + "/.gc/runtime/packs/gc-toolkit" }
+
 // Request is one arm: the bead, the pool or agent a start slings it to, the
 // formula it pours, empty for the target's default, and why.
 type Request struct {
diff --git a/services/gctk/internal/cli/beadstands.go b/services/gctk/internal/cli/beadstands.go
index da0267b32..5d4c01ada 100644
--- a/services/gctk/internal/cli/beadstands.go
+++ b/services/gctk/internal/cli/beadstands.go
@@ -22,7 +22,9 @@ import (
 
 const beadStandsLong = `Prints where each bead named stands and whose move it is, from one listing
 of the store: one JSON object per line, in the order named, each bead once.
-The helm board's rig page asks the same rule for each row it draws.
+The helm board's rig page asks the same rule for each row it draws, with the
+stuck prompts beside it, which this command does not read: a bead whose work
+one holds up asks a person there, and reads here as it would without it.
 
 {"id", "group", "rule", "ask", "names", "why", "advance", "stuck_on",
  "frontier"}
@@ -159,13 +161,15 @@ func beadStands(db string, ids []string, stdout, stderr io.Writer) int {
 	return code
 }
 
-// readStanding reads one listing of the store and asks standing about ids.
+// readStanding reads one listing of the store and asks standing about ids,
+// with no stuck prompt: their live list is Gas City's API's, which gctk does
+// not read.
 func readStanding(db string, ids []string) (*standing.Reading, error) {
 	ls, err := listing.Read(context.Background(), db, ids...)
 	if err != nil {
 		return nil, err
 	}
-	return standing.Read(ids, ls)
+	return standing.Read(ids, ls, nil)
 }
 
 // standsLineOf is a bead's line, and false for a bead the reading did not
diff --git a/services/gctk/listing/listing.go b/services/gctk/listing/listing.go
index 9525509be..7fcb3343f 100644
--- a/services/gctk/listing/listing.go
+++ b/services/gctk/listing/listing.go
@@ -76,8 +76,10 @@ type Bead struct {
 	Handback   string
 	HandbackAt string
 	// Run is true for one of a run's own beads, its root or a step poured under
-	// it ([waits.IsRootOrStep]).
-	Run bool
+	// it ([waits.IsRootOrStep]), and Root is the root a step was poured under
+	// ([waits.StepRoot]).
+	Run  bool
+	Root string
 }
 
 // Edge is one of a bead's own edges: the far bead and the edge's type.
@@ -192,7 +194,7 @@ func beadOf(r *ledger.Record) (Bead, error) {
 			RulingReason: text(epicRulingReasonKey, r), RulingAt: text(epicRulingAtKey, r),
 		},
 		Handback: text(handbackKey, r), HandbackAt: text(handbackAtKey, r),
-		Run: waits.IsRootOrStep(r)}
+		Run: waits.IsRootOrStep(r), Root: waits.StepRoot(r)}
 	for _, e := range edges {
 		b.Edges = append(b.Edges, Edge{ID: e.ID, Type: e.Type})
 	}
diff --git a/services/gctk/listing/standing.go b/services/gctk/listing/standing.go
index 009371ec8..58cf821e9 100644
--- a/services/gctk/listing/standing.go
+++ b/services/gctk/listing/standing.go
@@ -75,5 +75,5 @@ func (b Bead) Standing() standing.Bead {
 	}
 	return standing.Bead{ID: b.ID, Title: b.Title, Status: b.Status, IssueType: b.IssueType, AwaitType: b.AwaitType,
 		Assignee: b.Assignee, Labels: b.Labels, Edges: edges, Hypothesis: b.Epic.Hypothesis, MergeResult: b.MergeResult,
-		PRNumber: b.PRNumber, Anchor: b.Anchor, Run: b.Run, EphemeralPlane: b.EphemeralPlane, Template: b.Template}
+		PRNumber: b.PRNumber, Anchor: b.Anchor, Run: b.Run, Root: b.Root, EphemeralPlane: b.EphemeralPlane, Template: b.Template}
 }
diff --git a/services/gctk/pr/prstatus/prstatus.go b/services/gctk/pr/prstatus/prstatus.go
index f7c017d64..92203188a 100644
--- a/services/gctk/pr/prstatus/prstatus.go
+++ b/services/gctk/pr/prstatus/prstatus.go
@@ -5,8 +5,11 @@
 // what the city records about each anchor through a [Store], which holds no rule
 // of its own: the command and the board's listing both read through the one
 // Store over the ledger ([Over]), each over its own pass. [Derive], [Held] and
-// [Reasons] decide from the [Facts] it gathers. No reader gathers or decides any
-// of it for itself, so the readers cannot disagree.
+// [Reasons] decide from the [Facts] it gathers. No reader decides any of it for
+// itself, and no reader gathers any of it but the stuck prompts that hold up
+// the city's work on a PR ([Facts.Prompts]), which only the board reads. So the
+// readers agree but while such a prompt waits, when the board reads the PR as
+// needing attention and its labels do not.
 //
 // Where the PR stands is the anchor's status: vocabulary — working, merging,
 // needs-review, waiting-on-pr, needs-attention — which says whose move comes
@@ -33,8 +36,9 @@
 // (merge_hold/rebase_hold), the open human gates, the beads a person owes the
 // next move on and the open pull requests that its `blocks` edges reach, the
 // anchor's landing state
-// (merge_result), the review runs attached to it, and its in-flight set, any
-// live bead carrying anchor_bead. The rule reads none of GitHub's state itself:
+// (merge_result), the review runs attached to it, its in-flight set, any
+// live bead carrying anchor_bead, and the stuck prompts a reader hands in. The
+// rule reads none of GitHub's state itself:
 // the working -> needs-review flip rests on that live work, which closes as it
 // hands back.
 //
@@ -64,6 +68,7 @@ import (
 	"fmt"
 	"slices"
 
+	"github.com/zookanalytics/gc-toolkit/services/gctk/session"
 	"github.com/zookanalytics/gc-toolkit/services/gctk/standing/person"
 )
 
@@ -172,6 +177,14 @@ type Facts struct {
 	// Runs are the review runs attached to the anchor, open and closed: the
 	// roots of mol-pr-review its own `blocks` edges name.
 	Runs []Run
+	// Prompts are the stuck prompts ([session.Stuck]) that hold up work the
+	// city does on the PR, such as its review or its rework. Each is a
+	// person's move, since that work moves again only once a person answers
+	// it. [Read] gathers none: they come from Gas City's live list of the
+	// prompts sessions wait at, which standing reads for the helm board and
+	// hands in. The PR's labels and `gctk pr status` read no such list, so
+	// they read the PR as though no prompt held it up.
+	Prompts []session.Prompt
 }
 
 // Run is a review run attached to an anchor, as its root reads: its id, its
@@ -231,9 +244,9 @@ func Held(f Facts) []Hold { return holdsOf(Reasons(f)) }
 
 // OwnAttention reports whether the PR reads needs-attention for a reason of its
 // own: one [Derive] still reads once each human gate and each bead a person owes
-// the next move on that holds it is answered, such as a merge or rebase hold. A
-// PR whose needs-attention rests on those beads alone has none, and answering
-// them is the person's move on it.
+// the next move on that holds it is answered, such as a merge or rebase hold,
+// or a stuck prompt ([Facts.Prompts]). A PR whose needs-attention rests on
+// those beads alone has none, and answering them is the person's move on it.
 func OwnAttention(f Facts) bool {
 	f.Gates, f.Owed = nil, nil
 	return Derive(f) == NeedsAttention
@@ -254,12 +267,14 @@ func holdsOf(reasons []Reason) []Hold {
 // Reason is one thing that holds an open PR: the held: value it stands for, and
 // what it is. A human gate or a bead a person owes the next move on is a bead,
 // which ID names and Title quotes, and engaging that bead is how a person acts
-// on it. A hold set by hand, review threads and a fault of the PR's own are the
-// PR's, so ID is empty and Title says what holds the PR. Held is empty for the
-// machine's own fault, which no held: label names: a review run that ended
-// without a result at the PR's head, or a gate a review run's failure filed
-// ([IsMachineGate]). It reads needs-attention, as the city's machinery failing
-// rather than a person's hold or a ruling owed.
+// on it. A hold set by hand, review threads, a fault of the PR's own and a
+// stuck prompt are the PR's, so ID is empty and Title says what holds the PR.
+// Held is empty for the machine's own fault, which no held: label names: a
+// review run that ended without a result at the PR's head, or a gate a review
+// run's failure filed ([IsMachineGate]). It reads needs-attention, as the
+// city's machinery failing rather than a person's hold or a ruling owed. Held
+// is empty for a stuck prompt too, which is the city's work waiting on a
+// person's answer, and no label writer is handed one ([Facts.Prompts]).
 type Reason struct {
 	Held  Hold   `json:"held"`
 	ID    string `json:"id"`
@@ -276,15 +291,16 @@ func gateReason(g person.Blocker) Reason {
 }
 
 // Reasons returns each thing that holds the PR, in the order of the held:
-// values they stand for: each open human gate, nearest first, then each bead a
-// person owes the next move on, nearest first, then each hold set by hand.
-// Nothing holds a PR whose list is empty, and [Derive] reads needs-attention
-// exactly while it is not.
+// values they stand for: each open human gate, nearest first, then each stuck
+// prompt, oldest first, then each bead a person owes the next move on, nearest
+// first, then each hold set by hand. Nothing holds a PR whose list is empty,
+// and [Derive] reads needs-attention exactly while it is not.
 func Reasons(f Facts) []Reason {
 	var out []Reason
 	for _, g := range f.Gates {
 		out = append(out, gateReason(g))
 	}
+	out = append(out, promptReasons(f.Prompts)...)
 	for _, b := range f.Owed {
 		out = append(out, Reason{Held: HeldBlocked, ID: b.ID, Title: b.Title})
 	}
@@ -296,6 +312,15 @@ func Reasons(f Facts) []Reason {
 	return out
 }
 
+// promptReasons is the reason each stuck prompt holds the PR, in its words.
+func promptReasons(prompts []session.Prompt) []Reason {
+	var out []Reason
+	for _, p := range prompts {
+		out = append(out, Reason{Title: p.Words})
+	}
+	return out
+}
+
 // handHold is the reason a hold set by hand holds the PR: name says which, and
 // value is what the bead holds, in the words the pr evaluator's hold condition
 // uses, so the PR reads alike on and off the pending record.
diff --git a/services/gctk/pr/prstatus/render.go b/services/gctk/pr/prstatus/render.go
index 3e18689c4..f9e00d141 100644
--- a/services/gctk/pr/prstatus/render.go
+++ b/services/gctk/pr/prstatus/render.go
@@ -88,7 +88,8 @@ func Render(a pr.Answer, f Facts) State {
 
 // RenderReasons returns what holds a PR on Gas Town's pending record, each a
 // move of a person's on it other than a review, in this order: each open human
-// gate the walk names, a review run that ended without a result at the PR's
+// gate the walk names, each stuck prompt that holds up the city's work on it
+// ([Facts.Prompts]), a review run that ended without a result at the PR's
 // head, the review threads the evaluator finds waiting on the city's answer,
 // each bead a person owes the next move on, then each fault of the PR's own
 // that nothing of the city's moves: a hold set by hand, a pending record that
@@ -109,6 +110,7 @@ func RenderReasons(a pr.Answer, f Facts) []Reason {
 	for _, g := range f.Gates {
 		out = append(out, gateReason(g))
 	}
+	out = append(out, promptReasons(f.Prompts)...)
 	if r, failed := runFailed(a, f); failed {
 		out = append(out, r)
 	}
diff --git a/services/gctk/session/live.go b/services/gctk/session/live.go
index 49d55d027..240718fe3 100644
--- a/services/gctk/session/live.go
+++ b/services/gctk/session/live.go
@@ -11,7 +11,8 @@
 // City escalated the seat for, and once when it clears. The domain owns that
 // alert's ledger, prompt-alert.json in the city's .gc/runtime/packs/gc-toolkit,
 // which keeps each prompt whose mail is still owed, and the lock its passes
-// share.
+// share. [Stuck] reads that ledger for the helm board, which names each stuck
+// prompt on the row of the work it holds up.
 package session
 
 import (
diff --git a/services/gctk/session/stuck.go b/services/gctk/session/stuck.go
new file mode 100644
index 000000000..a63a5825d
--- /dev/null
+++ b/services/gctk/session/stuck.go
@@ -0,0 +1,118 @@
+package session
+
+import (
+	"cmp"
+	"fmt"
+	"maps"
+	"slices"
+	"strings"
+	"time"
+)
+
+// Listed is a prompt a session waits at now, as Gas City lists the prompts
+// sessions wait at (GET /v0/city/{city}/pending, humaHandleCityPending in
+// internal/api/huma_handlers_sessions_query.go at gastownhall/gascity
+// 7d17f8fcd8): the session's id and the prompt's request id.
+type Listed struct {
+	Session string `json:"session_id"`
+	Request string `json:"request_id"`
+}
+
+// Prompt is a stuck prompt as a reader names it on the work it holds up: the
+// session that waits, the bead Gas City's escalation names it holding, when
+// the prompt appeared, and Words, one sentence naming the agent, how long it
+// has waited, the prompt and the command that answers it.
+type Prompt struct {
+	Session string
+	Bead    string
+	Since   time.Time
+	Words   string
+}
+
+// LineCap is how many characters of a prompt's command or question a
+// Prompt's Words carry. The alert's mail carries more (CommandCap), and
+// `gc session peek` shows the prompt whole.
+const LineCap = 240
+
+// Stuck is each stuck prompt, oldest first, with its Words at now: each prompt
+// the prompt alert's ledger in dir holds open that waiting still lists. An
+// open incident is the alert's own definition of a stuck prompt, a pool seat's
+// newest prompt that Gas City escalated the seat for and whose clear no pass
+// has read, so the mail and a reader of Stuck name the same prompts. waiting
+// drops the one answered since the alert's last pass, and the one whose
+// session is gone, for which Gas City may record no clear. A ledger that is not
+// there holds none, and one that does not read is an error. Stuck reads the
+// ledger without the passes' lock: a pass replaces it whole by a rename, so a
+// read sees the ledger before a pass or after it.
+func Stuck(dir string, waiting []Listed, now time.Time) ([]Prompt, error) {
+	led, err := readAlerts(dir)
+	if err != nil {
+		return nil, err
+	}
+	up := map[Listed]bool{}
+	for _, w := range waiting {
+		up[w] = true
+	}
+	keys := slices.SortedFunc(maps.Keys(led), func(x, y string) int {
+		return cmp.Or(led[x].Appeared.Compare(led[y].Appeared), cmp.Compare(x, y))
+	})
+	var out []Prompt
+	for _, key := range keys {
+		inc := led[key]
+		if inc.Cleared != nil || !up[Listed{Session: inc.Session, Request: inc.Request}] {
+			continue
+		}
+		out = append(out, Prompt{Session: inc.Session, Bead: inc.Seat.Bead, Since: inc.Appeared, Words: inc.words(now)})
+	}
+	return out, nil
+}
+
+// words is the incident in one sentence at now.
+func (inc *incident) words(now time.Time) string {
+	return fmt.Sprintf("Session %s, %s, has waited %s at %s since %s: %s. Answer it in the session's terminal: gc session attach %s",
+		inc.Session, inc.who(), span(now.Sub(inc.Appeared)), inc.Prompt.called(), utc(inc.Appeared),
+		strings.TrimSuffix(inc.Prompt.line(), "."), inc.Session)
+}
+
+// called is what a prompt of its kind is called: an approval prompt, a
+// question, or a prompt of the kind Gas City records.
+func (p prompt) called() string {
+	switch p.Kind {
+	case "approval":
+		return "an approval prompt"
+	case "question":
+		return "a question"
+	case "":
+		return "a prompt"
+	}
+	return "a " + p.Kind + " prompt"
+}
+
+// line is the prompt on one line: an approval's tool and command, or Gas
+// City's one line of it when it recorded no command, and a question's header,
+// the question and its options, each cut at LineCap.
+func (p prompt) line() string {
+	flat := func(s string) string { return clip(strings.Join(strings.Fields(s), " "), LineCap) }
+	switch p.Kind {
+	case "approval":
+		if cmd := p.Metadata["command"]; cmd != "" {
+			if tool := p.Metadata["tool_name"]; tool != "" {
+				return tool + ": " + flat(cmd)
+			}
+			return flat(cmd)
+		}
+	case "question":
+		q := flat(p.Prompt)
+		if h := p.Metadata["header"]; h != "" {
+			q = h + ": " + q
+		}
+		if len(p.Options) > 0 {
+			q += " (options: " + flat(strings.Join(p.Options, "; ")) + ")"
+		}
+		return q
+	}
+	if p.Prompt == "" {
+		return "Gas City recorded no text for it"
+	}
+	return flat(p.Prompt)
+}
diff --git a/services/gctk/standing/rules.go b/services/gctk/standing/rules.go
index aa2d2b464..1eecbf5bf 100644
--- a/services/gctk/standing/rules.go
+++ b/services/gctk/standing/rules.go
@@ -148,8 +148,13 @@ const (
 	// ([prstatus.OwnAttention], [prstatus.RenderOwnAttention]), is no ask while
 	// it stands beneath the ask of one of them ([Reading.Beneath]). Answering
 	// that ask is the person's move on it, so it reads as waiting on them, by
-	// the own-wait or the further-along rule.
+	// the own-wait or the further-along rule. A stuck prompt that holds up the
+	// work on a pull request ([Reading.Prompts]) makes it read needs-attention.
 	AskPullRequest Ask = "pull-request"
+	// AskStuckPrompt: any other bead whose work a stuck prompt holds up
+	// ([Reading.Prompts]): the session doing that work waits at a prompt Gas
+	// City escalated, and the work moves again only once a person answers it.
+	AskStuckPrompt Ask = "stuck-prompt"
 	// AskHumanNeeded: any other open bead that carries bd's human label
 	// ([gascity.HasHumanLabel]), whatever its route, arm or assignee. bd reads
 	// that label as a request for a person, and `bd human list` lists such a
@@ -503,8 +508,9 @@ func (r *Reading) reach(ids []string) []string {
 // gate that carries bd's human label, which [person.Clears] reads as a
 // person's, and otherwise never an ask. An epic or a Delivery is tried as a
 // ruling first. Any other bead, and an epic or a Delivery that is no ruling, is
-// tried as a pull request, then as a bead only a person clears: human-needed
-// when it carries bd's human label, and otherwise assigned to you. beneath
+// tried as a pull request, then as work a stuck prompt holds up, then as a bead
+// only a person clears: human-needed when it carries bd's human label, and
+// otherwise assigned to you. beneath
 // reports whether the bead stands beneath another ask ([Reading.Beneath]),
 // where a pull request that needs attention for no reason of its own is no
 // ask.
@@ -545,6 +551,9 @@ func (r *Reading) askOf(b Bead, k Kind, stays map[string]bool, membersOpen, memb
 			return AskPullRequest
 		}
 	}
+	if len(r.stuck[b.ID]) > 0 {
+		return AskStuckPrompt
+	}
 	if person.Clears(person.Blocker{ID: b.ID, Status: b.Status, IssueType: b.IssueType, AwaitType: b.AwaitType,
 		Assignee: b.Assignee, Labels: b.Labels}) {
 		if gascity.HasHumanLabel(b.Labels) {
diff --git a/services/gctk/standing/standing.go b/services/gctk/standing/standing.go
index a314ee043..bf7618878 100644
--- a/services/gctk/standing/standing.go
+++ b/services/gctk/standing/standing.go
@@ -21,6 +21,7 @@ import (
 	"github.com/zookanalytics/gc-toolkit/services/gctk/pr"
 	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/prstatus"
 	"github.com/zookanalytics/gc-toolkit/services/gctk/queue"
+	"github.com/zookanalytics/gc-toolkit/services/gctk/session"
 	"github.com/zookanalytics/gc-toolkit/services/gctk/standing/person"
 	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
 )
@@ -44,10 +45,12 @@ type Bead struct {
 	MergeResult string
 	PRNumber    string
 	// Anchor is the merge anchor it is a child of. Run is true for a run's
-	// root or a step poured under it, EphemeralPlane for a row of the store's
-	// ephemeral plane, and Template for a template molecule.
+	// root or a step poured under it, and Root is the root a step was poured
+	// under. EphemeralPlane is true for a row of the store's ephemeral plane,
+	// and Template for a template molecule.
 	Anchor         string
 	Run            bool
+	Root           string
 	EphemeralPlane bool
 	Template       bool
 }
@@ -131,8 +134,12 @@ type Reading struct {
 	unsent map[string]bool
 	// through is the bead that speaks for each bead with no standing of its
 	// own that the read met: the anchor of work a merge anchor carries, and the
-	// bead a live run works for the run's root.
+	// bead a live run works for the run's root. roots is the root each live
+	// step was poured under.
 	through map[string]string
+	roots   map[string]string
+	// stuck is the stuck prompts that hold up each open bead's work.
+	stuck map[string][]session.Prompt
 	// advances is how far the city carries each open bead answered.
 	advances map[string]Advance
 }
@@ -146,17 +153,24 @@ type Reading struct {
 // through s, and a read that fails returns its error and no answer. A reader
 // that could not answer for one bead leaves that bead unread, and the rest are
 // answered.
-func Read(ids []string, s Store) (*Reading, error) {
+//
+// stuck is the stuck prompts the caller read ([session.Stuck]), and nil for a
+// caller that reads none. Each holds up the work its seat's bead serves
+// ([Reading.Prompts]), which then asks a person to answer it.
+func Read(ids []string, s Store, stuck []session.Prompt) (*Reading, error) {
 	r := &Reading{beads: map[string]Bead{}, kinds: map[string]Kind{}, answers: map[string]Answer{},
 		asked: map[string]bool{}, unanswered: map[string]string{}, children: map[string][]string{},
 		answeredBy: map[string]string{}, gathered: map[string]bool{}, holds: map[string]waits.Holds{},
 		unread: map[string]error{}, stays: map[string]bool{}, holding: map[string]prstatus.Holds{},
 		unwalked: map[string]bool{}, facts: map[string]prstatus.Facts{}, prAnswers: map[string]pr.Answer{},
 		noFacts: map[string]bool{}, worked: map[string]string{}, through: map[string]string{},
-		advances: map[string]Advance{}}
+		roots: map[string]string{}, stuck: map[string][]session.Prompt{}, advances: map[string]Advance{}}
 	live := s.Every()
 	for _, b := range live {
 		r.keep(b)
+		if b.Root != "" && isOpen(b) {
+			r.roots[b.ID] = b.Root
+		}
 	}
 	var missing []string
 	for _, id := range ids {
@@ -214,6 +228,11 @@ func Read(ids []string, s Store) (*Reading, error) {
 			r.through[run.Root] = run.Bead
 		}
 	}
+	for _, p := range stuck {
+		if id, ok := r.heldUp(p.Bead); ok {
+			r.stuck[id] = append(r.stuck[id], p)
+		}
+	}
 	if r.order, err = queue.Order(openWork(live), s); err != nil {
 		return nil, fmt.Errorf("place the work: %w", err)
 	}
@@ -441,6 +460,33 @@ func (r *Reading) Answer(id string) (Answer, bool) {
 	return a, ok
 }
 
+// heldUp is the open bead whose work a seat holding bead does: bead itself
+// when it has a standing of its own, and otherwise the bead that speaks for
+// it, followed until one does: a step's root, the bead the root's live run
+// works, and the anchor of work a merge anchor carries. It is false for a bead
+// that reaches no open bead the read holds, such as a step of a run that works
+// no bead.
+func (r *Reading) heldUp(bead string) (string, bool) {
+	for seen := map[string]bool{}; bead != "" && !seen[bead]; {
+		seen[bead] = true
+		if b, ok := r.beads[bead]; ok {
+			return bead, isOpen(b)
+		}
+		next, ok := r.through[bead]
+		if !ok {
+			next = r.roots[bead]
+		}
+		bead = next
+	}
+	return "", false
+}
+
+// Prompts is the stuck prompts that hold up an open bead's work, oldest first:
+// each prompt the read was handed whose seat holds the bead or a bead that
+// speaks through it, such as a step of the run that works it, or of the review
+// or the rework of its pull request.
+func (r *Reading) Prompts(id string) []session.Prompt { return r.stuck[id] }
+
 // Unanswered is why the read has no answer for a bead named: the store holds
 // no such bead, or the bead has no standing of its own ([Stands]). It is ""
 // for a bead the read answered, and for one it was not asked about.
@@ -481,6 +527,7 @@ func (r *Reading) PullRequest(id string) *PR {
 	if !ok || r.noFacts[id] {
 		return nil
 	}
+	f.Prompts = r.stuck[id]
 	p := &PR{facts: f}
 	if a, ok := r.prAnswers[id]; ok {
 		p.answer = &a
diff --git a/services/gctk/waits/run.go b/services/gctk/waits/run.go
index 6bb52d04d..e50552ecc 100644
--- a/services/gctk/waits/run.go
+++ b/services/gctk/waits/run.go
@@ -53,6 +53,10 @@ func isRoot(r *ledger.Record) bool {
 // isRoot reads one, or a step poured under a root, which names that root.
 func IsRootOrStep(r *ledger.Record) bool { return isRoot(r) || str(rootBeadKey, r) != "" }
 
+// StepRoot is the root a step was poured under, and "" for a bead that names
+// none.
+func StepRoot(r *ledger.Record) string { return str(rootBeadKey, r) }
+
 // LiveRuns reads every live run in the store, in root order, as run-lib.sh's
 // map verb does: the live roots that name an input convoy, the live roots that
 // record an issue, and every convoy those roots name, closed ones included. A
diff --git a/services/helm/cmd/helm-svc/board.go b/services/helm/cmd/helm-svc/board.go
index 9ab46fa44..dd666634d 100644
--- a/services/helm/cmd/helm-svc/board.go
+++ b/services/helm/cmd/helm-svc/board.go
@@ -9,8 +9,10 @@ import (
 	"os"
 	"strconv"
 	"strings"
+	"sync"
 	"time"
 
+	"github.com/zookanalytics/gc-toolkit/services/gctk/session"
 	"github.com/zookanalytics/gc-toolkit/services/helm/internal/rigboard"
 	"github.com/zookanalytics/gc-toolkit/services/helm/internal/source"
 )
@@ -154,21 +156,29 @@ type rigAnswer struct {
 }
 
 // boardReader is what the command reads through: the city's rigs as gc lists
-// them, and one rig's document. runBoard reads the live city, and a test hands
-// in fakes.
+// them, the stuck prompts, and one rig's document. runBoard reads the live
+// city, and a test hands in fakes.
 type boardReader struct {
-	// gc returns the gc command the rig list is read through. It is called only
-	// once the arguments parse, because finding the city can itself run gc.
-	gc   func() rigboard.GC
-	read func(ctx context.Context, rig rigboard.Rig) (rigboard.Document, error)
-	now  func() time.Time
+	// city finds the city's root. It is called only once the arguments parse,
+	// because finding the city can itself run gc.
+	city func() string
+	// gc returns the gc command the rig list is read through.
+	gc func(city string) rigboard.GC
+	// stuck reads the stuck prompts under the city's root, at now.
+	stuck func(ctx context.Context, city string, now time.Time) ([]session.Prompt, error)
+	read  func(ctx context.Context, rig rigboard.Rig, stuck func(context.Context) []session.Prompt) (rigboard.Document, error)
+	now   func() time.Time
 }
 
 // runBoard is the `board` entry point over the live city. It returns a process
 // exit code rather than calling os.Exit so it stays testable.
 func runBoard(args []string, stdout, stderr io.Writer) int {
 	r := boardReader{
-		gc:   func() rigboard.GC { return source.NewGC(source.DiscoverCityPath()) },
+		city: source.DiscoverCityPath,
+		gc:   func(city string) rigboard.GC { return source.NewGC(city) },
+		stuck: func(ctx context.Context, city string, now time.Time) ([]session.Prompt, error) {
+			return rigboard.ReadStuck(ctx, source.NewSupervisorAPI(), city, now)
+		},
 		read: rigboard.Read,
 		now:  time.Now,
 	}
@@ -194,7 +204,8 @@ func (r boardReader) run(args []string, stdout, stderr io.Writer) int {
 	ctx, cancel := context.WithTimeout(context.Background(), opts.timeout)
 	defer cancel()
 
-	rigs, err := rigboard.ReadRigs(ctx, r.gc())
+	city := r.city()
+	rigs, err := rigboard.ReadRigs(ctx, r.gc(city))
 	if err != nil {
 		fmt.Fprintf(stderr, "helm-svc board: cannot list the city's rigs: %v\n", err)
 		return boardExitRead
@@ -209,10 +220,26 @@ func (r boardReader) run(args []string, stdout, stderr io.Writer) int {
 		rigs = []rigboard.Rig{one}
 	}
 
+	// The stuck prompts are the city's, read once for every rig, beside the
+	// first rig's store. A board whose prompts did not read still prints, and
+	// stderr says why no row names one.
+	var once sync.Once
+	var prompts []session.Prompt
+	stuck := func(ctx context.Context) []session.Prompt {
+		once.Do(func() {
+			got, err := r.stuck(ctx, city, r.now())
+			if err != nil {
+				fmt.Fprintf(stderr, "helm-svc board: no row names a stuck prompt, since they did not read: %v\n", err)
+			}
+			prompts = got
+		})
+		return prompts
+	}
+
 	answer := boardAnswer{Rigs: make([]rigAnswer, 0, len(rigs))}
 	failed := false
 	for _, rig := range rigs {
-		doc, err := r.read(ctx, rig)
+		doc, err := r.read(ctx, rig, stuck)
 		if err != nil {
 			// A rig that could not be read is named with why, never printed as
 			// a board with nothing on it.
diff --git a/services/helm/cmd/helm-svc/main.go b/services/helm/cmd/helm-svc/main.go
index d12ca4381..ea4761a8e 100644
--- a/services/helm/cmd/helm-svc/main.go
+++ b/services/helm/cmd/helm-svc/main.go
@@ -98,7 +98,7 @@ func serve() {
 	srv := server.New(
 		server.WithSPA(spaHandler()),
 		server.WithActuator(selectActuator(cityPath)),
-		server.WithRigBoard(source.NewGC(cityPath), source.NewSupervisorAPI(), server.RigBoardTTL),
+		server.WithRigBoard(source.NewGC(cityPath), source.NewSupervisorAPI(), cityPath, server.RigBoardTTL),
 		server.WithCityPage(source.NewEventLog(), source.NewMailCount(), server.CityPageTTL),
 	)
 
diff --git a/services/helm/internal/rigboard/build.go b/services/helm/internal/rigboard/build.go
index f7f70c40a..312aff6f9 100644
--- a/services/helm/internal/rigboard/build.go
+++ b/services/helm/internal/rigboard/build.go
@@ -246,8 +246,11 @@ func (bt *built) row(id string) Row {
 		Waits: []Ref{}, WaitedOnBy: []Ref{}, Holds: []string{}}
 	if a := bt.asks[id]; a != nil {
 		r.Ask = a.kind
-		if a.kind == AskPullRequest {
+		switch a.kind {
+		case AskPullRequest:
 			r.Reasons = reasonsOf(ix.g.reading.PullRequest(id))
+		case AskStuckPrompt:
+			r.Reasons = promptReasons(ix.g.reading.Prompts(id))
 		}
 	}
 	if h, ok := ix.g.reading.Holds(id); ok {
@@ -641,15 +644,15 @@ func (bt *built) view(needs []Need, covers func(string) bool) NeedsYou {
 // them: the kinds every view shows, each one zero included, so a glance tells
 // which is empty, which are the pull requests that need review and those that
 // need attention, questions, conversations that wait for you, those in
-// conversation and rulings, then Human-needed and Assigned to you, each when
-// one counts.
+// conversation and rulings, then stuck prompts, Human-needed and Assigned to
+// you, each when one counts.
 func kindCounts(by map[NeedKind]int) []KindCount {
 	out := []KindCount{}
 	for _, k := range []NeedKind{NeedKindPullRequestReview, NeedKindPullRequestAttention, NeedKindQuestion, NeedKindWaitsForYou,
 		NeedKindInConversation, NeedKindRuling} {
 		out = append(out, KindCount{Kind: k, Count: by[k]})
 	}
-	for _, k := range []NeedKind{NeedKindHumanNeeded, NeedKindAssignedToYou} {
+	for _, k := range []NeedKind{NeedKindStuckPrompt, NeedKindHumanNeeded, NeedKindAssignedToYou} {
 		if n := by[k]; n > 0 {
 			out = append(out, KindCount{Kind: k, Count: n})
 		}
diff --git a/services/helm/internal/rigboard/document.go b/services/helm/internal/rigboard/document.go
index 2e124b6a8..756c336f1 100644
--- a/services/helm/internal/rigboard/document.go
+++ b/services/helm/internal/rigboard/document.go
@@ -123,7 +123,8 @@ type Row struct {
 	Line3 []Ref `json:"line3,omitempty"`
 	// Reasons are what holds a pull request a person owes a move on, in the
 	// pack's words (prstatus.Reasons, or prstatus.RenderReasons over the
-	// evaluator's answer for a pull request on Gas Town's pending record).
+	// evaluator's answer for a pull request on Gas Town's pending record), and
+	// for any other work a stuck prompt holds up, each such prompt.
 	Reasons []Reason `json:"reasons,omitempty"`
 	// PullRequest is the facts of the bead's pull request, when it has one.
 	PullRequest *PullRequest `json:"pull_request,omitempty"`
@@ -173,8 +174,10 @@ type Handback struct {
 	Text         string `json:"text"`
 }
 
-// Reason is one thing that holds a pull request: the held: value it stands
-// for and what it is, a bead when ID names one.
+// Reason is one thing that holds a row's work: the held: value it stands for
+// and what it is, a bead when ID names one. Held is empty for what no held:
+// label names, such as the machine's own fault or a stuck prompt, whose Title
+// is the whole reason.
 type Reason struct {
 	Held  string `json:"held"`
 	ID    string `json:"id,omitempty"`
diff --git a/services/helm/internal/rigboard/gather.go b/services/helm/internal/rigboard/gather.go
index 7ecd08b78..9858ea289 100644
--- a/services/helm/internal/rigboard/gather.go
+++ b/services/helm/internal/rigboard/gather.go
@@ -15,9 +15,12 @@
 // counts and its views, and holds no rule of its own about what holds a bead,
 // whose move it is or whether work is moving.
 //
+// Beside the store, the read takes the stuck prompts ([ReadStuck]), and
+// standing names each on the row of the work it holds up.
+//
 // The listing decodes each key the board shows, so the board spells no key,
-// and the document depends on the store's answers alone, so it can be cached
-// whole per rig and dropped when a write lands.
+// and the document depends on the store's answers and the stuck prompts
+// alone, so it can be cached whole per rig and dropped when a write lands.
 package rigboard
 
 import (
@@ -29,6 +32,7 @@ import (
 	"strings"
 
 	"github.com/zookanalytics/gc-toolkit/services/gctk/listing"
+	"github.com/zookanalytics/gc-toolkit/services/gctk/session"
 	"github.com/zookanalytics/gc-toolkit/services/gctk/standing"
 )
 
@@ -115,26 +119,38 @@ type gathered struct {
 // never draws a board from a read that did not happen. Every store call the
 // read makes ends when ctx does, the processes it started killed with it, so a
 // read that runs out has stopped them all when it returns.
-func Read(ctx context.Context, rig Rig) (Document, error) {
+//
+// stuck gives the stuck prompts ([ReadStuck]), each named on the row of the
+// work it holds up, and runs beside the store's read. A nil stuck gives none.
+// A stuck that could not read them gives none and reports why itself, so the
+// rig's board still draws without them.
+func Read(ctx context.Context, rig Rig, stuck func(context.Context) []session.Prompt) (Document, error) {
+	prompts := make(chan []session.Prompt, 1)
+	if stuck == nil {
+		prompts <- nil
+	} else {
+		go func() { prompts <- stuck(ctx) }()
+	}
 	ls, err := listing.Read(ctx, rig.Store)
 	if err != nil {
 		return Document{}, fmt.Errorf("list the beads of %s: %w", rig.Name, err)
 	}
-	g, err := gather(ls, rig.Name)
+	g, err := gather(ls, rig.Name, <-prompts)
 	if err != nil {
 		return Document{}, err
 	}
 	return build(g), nil
 }
 
-// gather reads the rig's beads and asks standing where each row's bead stands.
-func gather(ls *listing.Listing, rig string) (*gathered, error) {
+// gather reads the rig's beads and asks standing where each row's bead stands,
+// with the stuck prompts beside them.
+func gather(ls *listing.Listing, rig string, stuck []session.Prompt) (*gathered, error) {
 	g := &gathered{rig: rig, open: ls.Live()}
 	var err error
 	if g.closed, err = readClosedMembers(ls, g.open); err != nil {
 		return nil, err
 	}
-	if g.reading, err = standing.Read(rowIDs(g), ls); err != nil {
+	if g.reading, err = standing.Read(rowIDs(g), ls, stuck); err != nil {
 		return nil, fmt.Errorf("read where the beads of %s stand: %w", rig, err)
 	}
 	if slices.ContainsFunc(g.open, func(b bead) bool { return ownRow(b) && g.reading.Kind(b.ID) == standing.KindDecision }) {
diff --git a/services/helm/internal/rigboard/stuck.go b/services/helm/internal/rigboard/stuck.go
new file mode 100644
index 000000000..732d1b25f
--- /dev/null
+++ b/services/helm/internal/rigboard/stuck.go
@@ -0,0 +1,35 @@
+package rigboard
+
+import (
+	"context"
+	"errors"
+	"fmt"
+	"time"
+
+	"github.com/zookanalytics/gc-toolkit/services/gctk/arm"
+	"github.com/zookanalytics/gc-toolkit/services/gctk/session"
+)
+
+// ReadStuck reads the stuck prompts the board names on the rows of the work
+// they hold up, at now: the prompt alert's open incidents in the pack's
+// directory under the city's root, kept while Gas City still lists their
+// session waiting at them ([session.Stuck]). Gas City's list is
+// GET /v0/city/{city}/pending, which answers every prompt sessions wait at in
+// one answer and leaves out a session it could not ask, so that session's
+// prompt reads as answered until a read lists it again.
+func ReadStuck(ctx context.Context, api Supervisor, cityRoot string, now time.Time) ([]session.Prompt, error) {
+	if cityRoot == "" {
+		return nil, errors.New("the city's root is not known, so the prompt alert's ledger cannot be found")
+	}
+	var waiting struct {
+		Items []session.Listed `json:"items"`
+	}
+	found, err := api.JSON(ctx, &waiting, "/pending", nil)
+	if err == nil && !found {
+		err = errors.New("the supervisor answered 404")
+	}
+	if err != nil {
+		return nil, fmt.Errorf("read the prompts sessions wait at: %w", err)
+	}
+	return session.Stuck(arm.PackDir(cityRoot), waiting.Items, now)
+}
diff --git a/services/helm/internal/rigboard/table.go b/services/helm/internal/rigboard/table.go
index f3d939b23..eecd5c26b 100644
--- a/services/helm/internal/rigboard/table.go
+++ b/services/helm/internal/rigboard/table.go
@@ -6,6 +6,7 @@ import (
 
 	"github.com/zookanalytics/gc-toolkit/services/gctk/conversation"
 	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/prstatus"
+	"github.com/zookanalytics/gc-toolkit/services/gctk/session"
 	"github.com/zookanalytics/gc-toolkit/services/gctk/standing"
 	"github.com/zookanalytics/gc-toolkit/services/gctk/standing/person"
 	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
@@ -18,10 +19,11 @@ import (
 //   - closed: "Closed", with how it closed.
 //   - ask: the ask's words. A question reads "Question", or the words of the
 //     conversation that answers it. A conversation reads whether it waits for
-//     you or a sitting holds it. A pull request reads where it stands, a
-//     ruling what it waits for, a bead that carries bd's human label
-//     "Human-needed", and any other bead only a person clears "Assigned to
-//     you".
+//     you or a sitting holds it. A pull request reads where it stands, work a
+//     stuck prompt holds up "Needs attention", with the prompt among its
+//     reasons, a ruling what it waits for, a bead that carries bd's human
+//     label "Human-needed", and any other bead only a person clears "Assigned
+//     to you".
 //   - own-wait: "Waits on your answer" for a human gate or a decision, the
 //     conversation's words for a conversation, and otherwise "Waits on <id>"
 //     naming each of its waits, so a bead behind another bead's pull request
@@ -83,6 +85,7 @@ const (
 	AskQuestion      Ask = "Question"
 	AskConversation  Ask = "Conversation"
 	AskPullRequest   Ask = "Pull request"
+	AskStuckPrompt   Ask = "Stuck prompt"
 	AskHumanNeeded   Ask = "Human-needed"
 	AskAssignedToYou Ask = "Assigned to you"
 	AskRuling        Ask = "Ruling"
@@ -94,7 +97,9 @@ const (
 // attention, so the view groups its pull requests by their status, a
 // conversation's kind says whether it waits for you or a sitting holds it, and
 // a question a sitting is talking over is in conversation too, since your
-// attention is already on it.
+// attention is already on it. A stuck prompt that holds up a pull request's
+// work makes the pull request need attention, so a stuck prompt's kind holds
+// the prompts that hold up any other work.
 type NeedKind string
 
 const (
@@ -104,6 +109,7 @@ const (
 	NeedKindWaitsForYou          NeedKind = "Conversation waits for you"
 	NeedKindInConversation       NeedKind = "In conversation"
 	NeedKindRuling               NeedKind = "Ruling"
+	NeedKindStuckPrompt          NeedKind = "Stuck prompt"
 	NeedKindHumanNeeded          NeedKind = "Human-needed"
 	NeedKindAssignedToYou        NeedKind = "Assigned to you"
 )
@@ -131,6 +137,9 @@ const (
 	// docs/epics.md, "How a Delivery ends", gives a landed Delivery's row.
 	signalLandedDelivery = "landed — waits for its Epic Checkpoint"
 	signalNeedsRuling    = "Needs a ruling"
+	// The work a stuck prompt holds up reads as a pull request in that state
+	// reads (services/gctk/pr/prstatus, needs-attention).
+	signalNeedsAttention = "Needs attention"
 )
 
 // conversationKind is whether a conversation waits in the operator's queue or a
@@ -168,6 +177,8 @@ func (bt *built) askWords(id string, a standing.Answer) *askAnswer {
 			need = NeedKindPullRequestAttention
 		}
 		return &askAnswer{kind: AskPullRequest, words: st, need: need}
+	case standing.AskStuckPrompt:
+		return &askAnswer{kind: AskStuckPrompt, words: signalNeedsAttention, need: NeedKindStuckPrompt}
 	case standing.AskHumanNeeded:
 		return &askAnswer{kind: AskHumanNeeded, words: string(AskHumanNeeded), need: NeedKindHumanNeeded}
 	case standing.AskAssignedToYou:
@@ -347,3 +358,14 @@ func reasonsOf(p *standing.PR) []Reason {
 	}
 	return out
 }
+
+// promptReasons is each stuck prompt that holds up a row's work, in its own
+// words, which name the agent, how long it has waited, the prompt and the
+// command that answers it.
+func promptReasons(prompts []session.Prompt) []Reason {
+	var out []Reason
+	for _, p := range prompts {
+		out = append(out, Reason{Title: p.Words})
+	}
+	return out
+}
diff --git a/services/helm/internal/server/rigboard.go b/services/helm/internal/server/rigboard.go
index 0f8aa638d..9aa010c07 100644
--- a/services/helm/internal/server/rigboard.go
+++ b/services/helm/internal/server/rigboard.go
@@ -8,6 +8,7 @@ import (
 	"sync"
 	"time"
 
+	"github.com/zookanalytics/gc-toolkit/services/gctk/session"
 	"github.com/zookanalytics/gc-toolkit/services/helm/internal/rigboard"
 	"golang.org/x/sync/singleflight"
 )
@@ -18,7 +19,9 @@ import (
 // whole for a time to live, with one gather of a key at a time, and every key
 // is dropped when a write route succeeds, since a write changes what the
 // store answers. The drop also lets the next request gather beside a gather
-// that began before the write, whose answer stays out of the cache.
+// that began before the write, whose answer stays out of the cache. A stuck
+// prompt answered since a gather writes nothing, so its row reads as the
+// gather left it until the time to live ends.
 
 // RigBoardTTL is how long one rig's document is served before the next read
 // gathers again. One read of the gc-toolkit rig, the city's largest store,
@@ -30,12 +33,14 @@ const RigBoardTTL = 60 * time.Second
 var errNoRig = errors.New("the city lists no such rig")
 
 // rigBoard is the rig board's reads and their cache: gc lists the rigs, read
-// reads one rig's store and builds its document, and api reads when GitHub was
-// last asked about the rig's pull requests.
+// reads one rig's store and builds its document, api reads when GitHub was
+// last asked about the rig's pull requests and the prompts sessions wait at,
+// and city is the city's root, under which the prompt alert keeps its ledger.
 type rigBoard struct {
 	gc   rigboard.GC
 	api  rigboard.Supervisor
-	read func(ctx context.Context, rig rigboard.Rig) (rigboard.Document, error)
+	city string
+	read func(ctx context.Context, rig rigboard.Rig, stuck func(context.Context) []session.Prompt) (rigboard.Document, error)
 	rigs *keyedCache[rigList]
 	docs *keyedCache[rigboard.Response]
 }
@@ -60,15 +65,15 @@ func (s *Server) rigList(ctx context.Context) (rigList, error) {
 
 // WithRigBoard enables the rig board's routes, listing the city's rigs
 // through gc, reading each rig's store through gctk's listing, and reading when
-// GitHub was last asked through the supervisor's API. A nil gc or api leaves
-// them answering 503.
-func WithRigBoard(gc rigboard.GC, api rigboard.Supervisor, ttl time.Duration) Option {
+// GitHub was last asked and the stuck prompts through the supervisor's API and
+// the city's root. A nil gc or api leaves them answering 503.
+func WithRigBoard(gc rigboard.GC, api rigboard.Supervisor, city string, ttl time.Duration) Option {
 	return func(s *Server) {
 		if gc == nil || api == nil {
 			return
 		}
 		now := func() time.Time { return s.now() }
-		s.rigBoard = &rigBoard{gc: gc, api: api, read: rigboard.Read,
+		s.rigBoard = &rigBoard{gc: gc, api: api, city: city, read: rigboard.Read,
 			rigs: newKeyedCache[rigList](ttl, now, s.gathers), docs: newKeyedCache[rigboard.Response](ttl, now, s.gathers)}
 	}
 }
@@ -106,7 +111,7 @@ func (s *Server) handleRig(w http.ResponseWriter, r *http.Request) {
 		}
 		for _, rig := range list.rigs {
 			if rig.Name == name {
-				board, err := rb.read(ctx, rig)
+				board, err := rb.read(ctx, rig, s.stuckPrompts)
 				if err != nil {
 					return rigboard.Response{}, err
 				}
@@ -128,6 +133,19 @@ func (s *Server) handleRig(w http.ResponseWriter, r *http.Request) {
 	}
 }
 
+// stuckPrompts reads the stuck prompts a rig's document names, and gives none
+// when they do not read, which the service logs. The prompt alert's mail
+// reaches the operator whether or not the board names a prompt.
+func (s *Server) stuckPrompts(ctx context.Context) []session.Prompt {
+	rb := s.rigBoard
+	got, err := rigboard.ReadStuck(ctx, rb.api, rb.city, s.now())
+	if err != nil {
+		log.Printf("helm: no row names a stuck prompt, since they did not read: %v", err)
+		return nil
+	}
+	return got
+}
+
 func writeJSONError(w http.ResponseWriter, status int, msg string) {
 	writeJSON(w, status, map[string]string{"error": msg})
 }
```

## services/helm/README.md around the place the paragraph goes
```markdown
stuck prompts alone, so it is cached whole per rig, the work's order with it, since the order is a function
of the rig's one read. The cache keeps the board's rule: a minute's time to
live (`server.RigBoardTTL`, from a measured 2.9 s read of gc-toolkit), one
gather of a rig at a time however many requests wait on it, and every rig
dropped when a write route succeeds. The drop also lets the next request gather
at once, beside a gather that began before the write, and that gather's answer
stays out of the cache. A gather has thirty seconds. When they run out, the read
stops every store call it made, with the processes each call started, `bd`
among them, and only then does the request answer its failure, so polls that
come while the store hangs do not pile up reads on it. A failed read answers
502 with the failure, never a document, so the page keeps its last good
document and says the read failed. A stuck prompt answered since a gather writes
nothing that drops the cache, so its row reads as the gather left it until the
time to live ends.

**When GitHub was last asked.** The rig's `pr-poll` order asks GitHub, once a
pass, whether each pull request the rig's beads own moved, and a pass that
could not ask about every one of them exits non-zero. A pass in which nothing
moved writes nothing to a pull request's bead, but for one whose merge state
GitHub had not computed, so the line reads Gas City's
record of the order's runs, through the supervisor's API
(`internal/rigboard/asked.go`, read by `source.SupervisorAPI`). It reads the
order's newest 50 runs,
`GET /v0/city/{city}/orders/history?scoped_name=pr-poll:rig:<rig>`, then the
order, `GET /v0/city/{city}/order/pr-poll:rig:<rig>`, for its interval as the
city's `[[orders.overrides]]` leave it. Gas City labels a run's record `exec`
when its command exited 0, and `exec-failed` or `exec-env-failed` when it did
not, and the line is the start of the newest run labeled `exec`. The history's
`exit_code` is a convergence gate's, which an exec order's run does not record.
The line's state is one of these:

| State | When |
|---|---|
| `asked` | the newest run that exited 0 started within three of the order's intervals before the read, and `at` is its start |
| `stale` | that run started longer ago |
| `not_asked` | no run the history holds exited 0, and `since` is the start of the oldest one, absent when it holds none |
| `unwatched` | the city runs no enabled `pr-poll` order for the rig, as for a rig that runs none of the pack's rig orders |
| `unread` | the history or the order could not be read, and `error` says why |

The line is judged at the read's time and cached with the document, so it is
as old as the read beside it, and a read of it that fails leaves the document
as it is. `specs/tk-1tfzr71.149/gas-city-search.md` records the search behind
it.


<<< THE PARAGRAPH YOU WRITE GOES HERE >>>

**The page's types are generated.** `web/src/rigboard/document.gen.ts` comes
from `internal/rigboard/document.go` and `table.go`, through tygo, and nobody
writes it by hand. `TestPageTypesAreCurrent` fails when it is stale:

```bash
cd services/helm
go test ./internal/rigboard -run TestPageTypesAreCurrent -update   # writes it again
```

**Real data for tests and demos.** `internal/rigboard/testdata/gc-toolkit.fixture.json`
is real gc-toolkit beads, the epics `fixtureEpics` names and their graph, cut
from the store by the read's own gather and scanned for other rigs, host paths,
emails and accounts; its `about` block says what was cut and replaced.
`TestFixtureBoard` builds the document from it through the read itself, gctk's
listing over the pack's stub store (`assets/scripts/holds-store.stub.sh`), and
holds it to `internal/rigboard/testdata/gc-toolkit.board.json`. Cut it again
from a city with
`RIGBOARD_CUT_CITY=<city root> go test ./internal/rigboard -run TestCutFixture`,
then write the golden with `go test ./internal/rigboard -run TestFixtureBoard -update`.

## The city page (`GET <mount>/helm/city`)

The city's page shows what doctor found in its newest recorded run
(`specs/tk-1tfzr71.158/design.md`, section 5), and how many messages wait in
the operator's mailbox. `web/src/cityboard/` draws it at the address `?city`,
```
