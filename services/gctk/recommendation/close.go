package recommendation

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	prrecord "github.com/zookanalytics/gc-toolkit/services/gctk/pr/record"
)

// The keys the close's no-work test reads and no domain owns, each declared
// read-only, its definition in lifecycle/lifecycle.toml.
var (
	workOutcomeKey = ledger.ReadOnly("gc.work_outcome", ledger.String,
		"A close a recommendation records passes a bead that reads no-op, which shipped nothing, and refuses one "+
			"that reads any other outcome.", ledger.Alias("work_outcome"))
	workDirKey = ledger.ReadOnly("work_dir", ledger.String,
		"A close a recommendation records refuses a bead that carries one and reads no gc.work_outcome, as work it may hold.")
	gcWorkDirKey = ledger.ReadOnly("gc.work_dir", ledger.String,
		"The worktree a run's work is built in. A close a recommendation records refuses a bead that carries one and "+
			"reads no gc.work_outcome, as work it may hold.")
	workCommitKey = ledger.ReadOnly("gc.work_commit", ledger.String,
		"The commit a bead's work landed as. A close a recommendation records refuses a bead that carries one and reads "+
			"no gc.work_outcome, as work it may hold.")
	stepRefKey = ledger.ReadOnly("gc.step_ref", ledger.String,
		"A close a recommendation records refuses a step, which its own run closes.")
	stepIDKey = ledger.ReadOnly("gc.step_id", ledger.String,
		"A close a recommendation records refuses a step, which its own run closes.")
	gcKindKey = ledger.ReadOnly("gc.kind", ledger.String,
		"A close a recommendation records refuses a workflow root, which its own run closes.")
)

// closeKinds are the kinds of close the disposition writer, bead-rehome.sh,
// makes, and how a yes's line names each with the bead the close names.
var closeKinds = []struct{ kind, as string }{
	{"re-homed", "re-homed to"},
	{"folded", "folded into"},
	{"fixed-upstream", "fixed upstream by"},
	{"duplicate", "a duplicate of"},
	{"not-needed", "not needed, per"},
}

// notNeeded is the kind of close whose successor is the evidence that ruled the
// bead out, which carries none of its work.
const notNeeded = "not-needed"

var (
	kindKey = key{name: "kind", flag: "kind", arg: "<kind>", required: true,
		usage: "the kind of close bead-rehome.sh makes: " + kindsSaid(),
		has:   func(a Act) bool { return strings.TrimSpace(a.Kind) != "" },
		set:   func(a *Act, vals []string) { a.Kind = strings.TrimSpace(vals[len(vals)-1]) }}
	successorKey = key{name: "successor", flag: "successor", arg: "<bead>",
		usage: "the bead the close names: the bead that carries the work now, or under not-needed the evidence that ruled the bead out, the question when none is given",
		has:   func(a Act) bool { return strings.TrimSpace(a.Successor) != "" },
		set:   func(a *Act, vals []string) { a.Successor = strings.TrimSpace(vals[len(vals)-1]) }}
	digestKey = key{name: "digest", required: true,
		has: func(a Act) bool { return strings.TrimSpace(a.Digest) != "" }}
)

// kindsSaid is the kinds of close, for a message.
func kindsSaid() string {
	out := make([]string, 0, len(closeKinds))
	for _, k := range closeKinds {
		out = append(out, k.kind)
	}
	return strings.Join(out[:len(out)-1], ", ") + " or " + out[len(out)-1]
}

// closeAct is a yes that answers the question and closes the bead it holds
// through the disposition writer, onto the bead the close names. The close is
// recorded only on a bead nothing else would carry on, and Accept makes it only
// while the bead is still as it was when the close was recorded, unless the yes
// is a sitting's, whose operator read the bead in the conversation.
type closeAct struct{}

func (closeAct) keys() []key { return []key{kindKey, successorKey, digestKey} }

func (closeAct) when() string {
	return "the course closes the bead the question holds, such as a duplicate or a bead not needed, and nothing else would carry the bead on"
}

func (closeAct) yes() string {
	return "answers the question and closes the bead through bead-rehome.sh, while the bead is as it was when the close was recorded"
}

func (closeAct) carriesOn() bool { return true }

func (closeAct) readsWaiters(a Act) bool { return strings.TrimSpace(a.Kind) == notNeeded }

// validate refuses a kind the writer does not make, and a close with no
// successor under any kind but not-needed, whose successor defaults to the
// question.
func (closeAct) validate(a Act) error {
	kind, succ := strings.TrimSpace(a.Kind), strings.TrimSpace(a.Successor)
	switch {
	case !slices.ContainsFunc(closeKinds, func(k struct{ kind, as string }) bool { return k.kind == kind }):
		return stop(2, "--kind %q is none of the kinds bead-rehome.sh closes a bead as: %s", kind, kindsSaid())
	case succ == "" && kind != notNeeded:
		return stop(2, "--act close --kind %s needs --successor <bead>, the bead that carries the work now", kind)
	case succ != "" && !beadID.MatchString(succ):
		return stop(2, "--successor %q is no bead id", succ)
	}
	return nil
}

// check refuses the close by the checks a close is recorded under and the
// writer's own check, and records the digest of the bead as it stands.
func (closeAct) check(r *Recommendations, row *ledger.Record, rec Recommendation) (Act, error) {
	a := rec.Act
	guarded, err := r.guardsOf(row.ID, rec)
	if err != nil {
		return a, stop(4, "could not read what holds %s (%v). Nothing recorded", row.ID, err)
	}
	waiters, err := r.waitersOf(row.ID, a)
	if err != nil {
		return a, stop(4, "could not read the beads that wait on %s (%v). Nothing recorded", row.ID, err)
	}
	if why := closeBars(row, rec.Question, guarded, waiters, a); why != "" {
		return a, stop(4, "%s, so the close is a conversation. Nothing recorded", why)
	}
	if err := r.writerCheck(row.ID, a.closing(rec.Question)); err != nil {
		return a, stop(4, "%v. Nothing recorded", err)
	}
	a.Digest = digestOf(row)
	return a, nil
}

// takes takes the close as a start is taken, while the checks a close is
// recorded under still pass, and while the bead is as it was when the close was
// recorded, unless the yes is a sitting's.
func (closeAct) takes(s *Snapshot, o *Offer, row *ledger.Record, rec *Recommendation, by asked) error {
	if err := s.carryOn(o, row, rec, by.answering, "Accept's own close", "the close is made"); err != nil || !o.Takes {
		return err
	}
	o.Takes = false
	if why := closeBars(row, rec.Question, *o, s.waiters[row.ID], rec.Act); why != "" {
		o.Refused = why
		return nil
	}
	if !by.sitting && digestOf(row) != rec.Act.Digest {
		o.Refused = row.ID + " has changed since the close was recorded, in its title, description, notes or comments, so the close is a conversation on the bead as it is now"
		return nil
	}
	o.Takes = true
	return nil
}

// atYes runs the writer's check, which reads the close's evidence and the
// bead's waiters, from the pack's scripts directory.
func (closeAct) atYes(r *Recommendations, row *ledger.Record, rec Recommendation) error {
	return r.writerCheck(row.ID, rec.Act.closing(rec.Question))
}

func (closeAct) afterYes(row *ledger.Record, a Act) string {
	return row.ID + " closes as " + closeSaid(a)
}

// closeSaid is how a line names the close: its kind, with the bead it names,
// and under not-needed the evidence only when the record names one.
func closeSaid(a Act) string {
	kind := strings.TrimSpace(a.Kind)
	if kind == notNeeded && strings.TrimSpace(a.Successor) == "" {
		return "not needed"
	}
	for _, k := range closeKinds {
		if k.kind == kind {
			return k.as + " " + strings.TrimSpace(a.Successor)
		}
	}
	return kind + " " + strings.TrimSpace(a.Successor)
}

func (closeAct) accepted(bead string, a Act, given []string) (Act, error) {
	if len(given) > 0 {
		return a, stop(2, "%s's recommendation closes it, so a --var has nothing to reach. Nothing started", bead)
	}
	return a, nil
}

// make reads again that nothing but the question it answered holds the bead
// and that no route or arm is on it, runs the disposition writer held to the
// status and assignee Accept's live read found, then lifts the bead's
// hold:mayor and clears the recommendation. A close that does not land reopens
// the question from Accept's own answer.
func (closeAct) make(r *Recommendations, t *taking) error {
	bead, a := t.bead, t.act.closing(t.rec.Question)
	again, err := r.guardsOf(bead, t.rec)
	switch {
	case err != nil:
		return stop(4, "could not read what holds %s again after its acceptance %s (%v), so nothing is closed yet. The next Accept finishes it once the store answers: gctk bead accept %s", bead, t.token, err, t.rec.Question)
	case again.Dispatch != "" || len(again.Holding) > 0:
		why := fmt.Sprintf("%s still waits on %s", bead, strings.Join(again.Holding, " "))
		if again.Dispatch != "" {
			why = fmt.Sprintf("%s is %s now", bead, again.Dispatch)
		}
		back := r.reopen("Accept stood down: "+why, t.rec.Question)
		return stop(4, "%s, so it does not close ahead of it.%s Discuss it: gc-helm engage %s", why, back, bead)
	}
	note := fmt.Sprintf("Accept closed it on the operator's yes (acceptance %s): %s%s", t.token, t.rec.Sentence, reasonOf(t.reason))
	res := r.Runtime.Script("bead-rehome.sh", "--origin", bead, "--successor", a.Successor, "--kind", a.Kind,
		"--note", note, "--if-status", t.status, "--if-assignee", t.assignee)
	if f := res.Failure(); f != "" {
		// The writer can exit non-zero after its close landed, as when a late
		// waiter's edge does not write, so the bead decides.
		landed, err := r.closedAs(bead, a)
		switch {
		case err != nil:
			return stop(4, "bead-rehome.sh did not close %s cleanly (%s), and whether the close landed could not be read (%v), so nothing more is written. The next Accept finishes acceptance %s once the store answers: gctk bead accept %s", bead, f, err, t.token, t.rec.Question)
		case landed:
			r.say("bead-rehome.sh said %s, but %s is closed as %s, so the close landed", f, bead, closeSaid(t.act))
		default:
			back := r.reopen("Accept's close of "+bead+" did not land, so the question stands", t.rec.Question)
			return stop(4, "bead-rehome.sh refused to close %s as %s (%s). Nothing is closed.%s Discuss it: gc-helm engage %s", bead, closeSaid(t.act), f, back, bead)
		}
	}
	return r.landed(t, fmt.Sprintf("Accept closed it as %s (acceptance %s)%s", closeSaid(t.act), t.token, reasonOf(t.reason)),
		"closed "+bead+" as "+closeSaid(t.act))
}

// finish lifts the hold and clears the record when the bead is closed, and
// otherwise makes the close the acceptance records while the checks a close is
// recorded under and the writer's check still pass, and reopens the question
// when they do not. The digest does not stop a finish, since the yes was given
// against the bead as it then stood.
func (closeAct) finish(r *Recommendations, t *taking) error {
	row, err := r.readBead(t.bead)
	switch {
	case err != nil || row == nil:
		return stop(4, "could not read %s again to finish acceptance %s (%v), so nothing is closed or written. Run it again once the store answers: gctk bead accept %s", t.bead, t.token, err, t.rec.Question)
	case row.Status() == "closed":
		return r.landed(t, fmt.Sprintf("Accept found it closed, finishing acceptance %s of its close as %s%s", t.token, closeSaid(t.act), reasonOf(t.reason)),
			t.bead+" is closed")
	}
	guarded, err := r.guardsOf(t.bead, t.rec)
	if err != nil {
		return stop(4, "could not read what holds %s to finish acceptance %s (%v), so nothing is closed or written. Run it again once the store answers: gctk bead accept %s", t.bead, t.token, err, t.rec.Question)
	}
	waiters, err := r.waitersOf(t.bead, t.act)
	if err != nil {
		return stop(4, "could not read the beads that wait on %s to finish acceptance %s (%v), so nothing is closed or written. Run it again once the store answers: gctk bead accept %s", t.bead, t.token, err, t.rec.Question)
	}
	why := closeBars(row, t.rec.Question, guarded, waiters, t.act)
	if why == "" {
		if err := r.writerCheck(t.bead, t.act.closing(t.rec.Question)); err != nil {
			why = err.Error()
		}
	}
	if why != "" {
		back := r.reopen("Accept stood down: "+why, t.rec.Question)
		return stop(4, "%s, so acceptance %s does not close it.%s Discuss it: gc-helm engage %s", why, t.token, back, t.bead)
	}
	t.status, t.assignee = row.Status(), row.Assignee()
	return closeAct{}.make(r, t)
}

// closing is the close as the writer makes it: under not-needed with no
// successor recorded, the question names the evidence, since it carries the
// operator's answer.
func (a Act) closing(question string) Act {
	if strings.TrimSpace(a.Successor) == "" {
		a.Successor = question
	}
	return a
}

// closeBars says why the bead cannot close as the act would close it, by the
// checks a close is recorded under that the store answers, or nothing: the
// no-work test a sitting's own close applies, a route or an arm, a wait
// besides its question, and under not-needed an open bead waiting on it.
// guarded carries the bead's route or arm and what holds it besides its
// question.
func closeBars(row *ledger.Record, question string, guarded Offer, waiters []string, a Act) string {
	if why := workOn(row); why != "" {
		return why
	}
	switch {
	case guarded.Dispatch != "":
		return fmt.Sprintf("%s is %s, so the question's answer would free it to that dispatch beside Accept's own close", row.ID, guarded.Dispatch)
	case len(guarded.Holding) > 0:
		return fmt.Sprintf("%s still waits on %s, and the close is made only once nothing but its question holds it", row.ID, strings.Join(guarded.Holding, " "))
	case strings.TrimSpace(a.Kind) == notNeeded && len(waiters) > 0:
		return fmt.Sprintf("%s holds %s, which a close as not needed would free without the work they wait for", row.ID, strings.Join(waiters, " "))
	}
	return ""
}

// workOn says why the bead fails the no-work test a sitting's own close
// applies (docs/authority-map.md, Close-with-successor), or nothing: an
// assignee, a step or a workflow root, a pull request whose merge has not
// landed, or work it records, which gc.work_outcome=no-op answers, and
// otherwise any key a branch, a worktree, a pull request or a commit leaves.
func workOn(row *ledger.Record) string {
	text := func(k ledger.View[string]) string { v, _, _ := k.Get(row); return strings.TrimSpace(v) }
	own := func(k ledger.Key[string]) string { v, _, _ := k.Get(row); return strings.TrimSpace(v) }
	if who := strings.TrimSpace(row.Assignee()); who != "" {
		return fmt.Sprintf("%s is assigned to %s", row.ID, who)
	}
	if own(stepRefKey) != "" || own(stepIDKey) != "" {
		return row.ID + " is a step, which its own run closes"
	}
	if own(gcKindKey) == "workflow" {
		return row.ID + " is a workflow root, which its own run closes"
	}
	if result := text(prrecord.Result); result != "" && !prrecord.PRMerged(result) {
		return fmt.Sprintf("%s records merge_result %s, a pull request whose merge has not landed", row.ID, result)
	}
	switch outcome := own(workOutcomeKey); {
	case outcome == "no-op":
		return ""
	case outcome != "":
		return fmt.Sprintf("%s records gc.work_outcome=%s, so it did work of its own", row.ID, outcome)
	}
	for _, k := range []struct {
		name, value string
	}{
		{"branch", text(prrecord.Branch)}, {"work_dir", own(workDirKey)}, {"gc.work_dir", own(gcWorkDirKey)},
		{"pr_number", text(prrecord.PRNumber)}, {"pr_url", text(prrecord.PRURL)},
		{"merge_result", text(prrecord.Result)}, {"gc.work_commit", own(workCommitKey)},
	} {
		if k.value != "" {
			return fmt.Sprintf("%s records %s and no gc.work_outcome, so it may hold work of its own", row.ID, k.name)
		}
	}
	return ""
}

// digestOf is the digest of the bead as the close's guard reads it: its
// title, description and notes, and how many comments its thread holds. bd
// adds a comment and has no command that edits or deletes one, so the count
// moves whenever the thread does, and the record's own write moves none of
// these.
func digestOf(row *ledger.Record) string {
	raw, _ := json.Marshal([]any{row.Title(), row.Description(), row.Notes(), row.Comments()})
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// waitersOf is each open bead that waits on the bead by a blocks edge, read
// only for a close as not needed, which frees them.
func (r *Recommendations) waitersOf(bead string, a Act) ([]string, error) {
	if !(closeAct{}).readsWaiters(a) {
		return nil, nil
	}
	on, err := r.Ledger.LiveDependents(bead, ledger.EdgeBlocks)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(on))
	for _, b := range on {
		out = append(out, b.ID)
	}
	return out, nil
}

// writerCheck runs the disposition writer's own check of the close, which
// reads the kind's evidence and the bead's waiters and writes nothing, from
// the pack's scripts directory GCTK_SCRIPTS_DIR names. It refuses with what
// the writer said, or with why the writer could not run.
func (r *Recommendations) writerCheck(bead string, a Act) error {
	res := r.Runtime.Script("bead-rehome.sh", "--origin", bead, "--successor", a.Successor, "--kind", a.Kind, "--check")
	switch {
	case res.Err != nil:
		return fmt.Errorf("bead-rehome.sh could not check the close of %s (%v), and Accept makes no close it cannot check", bead, res.Err)
	case res.Code != 0:
		return fmt.Errorf("bead-rehome.sh refuses to close %s as %s (%s)", bead, closeSaid(a), res.Failure())
	}
	return nil
}

// closedAs reports whether the bead is closed with the disposition the act
// makes: an edge of the kind's type onto its successor.
func (r *Recommendations) closedAs(bead string, a Act) (bool, error) {
	row, err := r.readBead(bead)
	if err != nil || row == nil || row.Status() != "closed" {
		return false, err
	}
	edges, err := row.Edges()
	if err != nil {
		return false, err
	}
	typ := "supersedes"
	if strings.TrimSpace(a.Kind) == "duplicate" {
		typ = "duplicates"
	}
	return slices.ContainsFunc(edges, func(e ledger.Edge) bool { return e.Type == typ && e.ID == a.Successor }), nil
}
