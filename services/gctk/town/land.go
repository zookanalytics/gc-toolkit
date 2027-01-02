// Package town lands a town change: a change to the town repo, the city
// root's own repository, that a town worker built and put to the operator as
// a question, once the operator's yes lets it land (the town landing,
// specs/tk-pnmylw2.1/design.md, section 4). `gctk town land` is its verb.
//
// What lands is the commit the question showed, which the bead records, never
// the branch that keeps it. The root is the live city checkout, and the landing
// moves it before it pushes, so git orders the landing against the mechanik's
// own commits there: a landing the root moved under is made again on the new
// HEAD, and a commit made after the landing sits on the landed commit.
//
// Each refusal leaves the root and the origin as they were and says what
// stands: a Refusal changes nothing at all, a SentBack returns the bead to the
// town pool to be rebuilt and asked again, and a Held names the human gate the
// landing filed for what only a person can settle. Any other error is a read or
// a move that did not answer, which a second run may clear.
package town

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/git"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/recommendation"
	"github.com/zookanalytics/gc-toolkit/services/gctk/standing/person"
)

// The keys a town change carries on its bead. The town question records the
// shown change and the run, and the landing records what landed; nothing else
// reads them.
var (
	shownKey = ledger.Declare("town.shown", ledger.String,
		"The commit a town question shows the operator, by its full id: the change a yes lands. The town question (gctk town ask) records it when it files the question, and the town landing (gctk town land) lands this commit or its replay, never the branch town/<bead> that keeps it. Absent, the bead has no change to land.")
	runKey = ledger.Declare("town.run", ledger.String,
		"The command a town change needs run once the root holds it, such as a setup step, recorded before its question is put. A change with one lands only from the operator's terminal, which makes the run. Absent, the change takes effect as the root holds it.")
	landedKey = ledger.Declare("town.landed", ledger.String,
		"The commit the town landing (gctk town land) put on the city root's default branch and the origin's, by its full id. Its presence is the landing's record that the change landed, so a second landing refuses the bead.")
)

// QuestionKey is the situation key of a town change's question, the human gate
// on its bead that the town question files and the landing reads.
const QuestionKey = "town-question"

// The keys of the gates the landing files on the bead, one for each thing a
// person must settle before the change can land.
const (
	gateRootDirty   = "town-root-dirty"
	gateRootBranch  = "town-root-branch"
	gateOriginAhead = "town-origin-ahead"
	gatePushUnread  = "town-push-unread"
)

// Pool is the town pool's name: a city-scoped agent whose qualified name is
// this, or ends in "." and this, takes a bead the landing sends back.
const Pool = "town"

// Runtime is what the landing asks Gas City: where the root is, who the town
// pool is, a sling of a bead sent back to it, and the gate script.
type Runtime interface {
	CityRoot() (string, error)
	Agents() ([]gascity.Agent, error)
	Sling(s gascity.Sling) gascity.SlingResult
	Script(name string, args ...string) gascity.Result
}

// Config checks that a city directory's config loads: `gc config show
// --validate`, which (*gascity.City).ValidateConfig runs.
type Config interface {
	ValidateConfig(city string) gascity.Result
}

// Arms removes the arm behind a question whose change the operator lands from
// a terminal, so the arm pours no second landing.
type Arms interface {
	Disarm(id, reason string) (string, error)
}

// Remote is the town repo's origin, as the root reaches it.
type Remote interface {
	// Fetch brings the root's copy of the origin's branch up to the origin.
	Fetch(root, branch string) error
	// Push pushes the root's branch to the origin's branch of that name.
	Push(root, branch string) error
	// Tip reads the origin's branch live, not from the root's copy.
	Tip(root, branch string) (string, error)
	// Delete removes the origin's branch. A branch the origin lacks is a
	// success.
	Delete(root, branch string) error
}

// Landing lands town changes.
type Landing struct {
	Ledger  *ledger.Ledger
	Runtime Runtime
	Config  Config
	Arms    Arms
	Remote  Remote
	// Session is true when a city session runs the landing, and false in a
	// shell that no city session owns, such as the operator's terminal.
	Session bool
	// Tries is how many times the landing reads the root for an uncommitted
	// change, Pause apart, before it files the gate that names its files.
	Tries int
	Pause time.Duration

	// beforeMove runs just before the root moves, for a test to commit in the
	// root under the landing.
	beforeMove func(root string)
	// sleep stands in for time.Sleep between reads of the root, for a test.
	sleep func(time.Duration)
}

// Landed is a landing that took: the commit the root and the origin now hold
// on branch, whether it is a replay of the shown commit, and the run the
// change still needs, which a change with none lacks.
type Landed struct {
	Bead, Commit, Branch string
	Replayed             bool
	Run                  string
}

// Refusal is a landing refused with nothing written and nothing moved.
type Refusal struct{ Msg string }

func (e *Refusal) Error() string { return e.Msg }

func refuse(format string, args ...any) error {
	return &Refusal{Msg: fmt.Sprintf(format, args...)}
}

// SentBack is a change that cannot land as shown: the bead went back to the
// town pool, with why in its notes, to be rebuilt and asked again.
type SentBack struct{ Bead, Pool, Why string }

func (e *SentBack) Error() string {
	return fmt.Sprintf("%s was sent back to %s: %s", e.Bead, e.Pool, e.Why)
}

// Held is a landing that waits on a person, at the human gate it filed.
type Held struct{ Bead, Gate, Why string }

func (e *Held) Error() string {
	return fmt.Sprintf("%s waits on gate %s: %s", e.Bead, e.Gate, e.Why)
}

// moves is how many times the landing reads the root again after the root
// moved under it. Each move is a commit made in the root during one landing,
// which the mechanik makes a few times a week, so a third one in one landing
// is no race but a root that keeps moving, and the landing stops.
const moves = 3

// Land lands the change the bead's question showed.
func (l *Landing) Land(bead string) (Landed, error) {
	row, err := l.read(bead)
	if err != nil {
		return Landed{}, err
	}
	if at, ok := get(landedKey, row); ok {
		return Landed{}, refuse("%s landed already, at %s", bead, at)
	}
	if row.Status() == "closed" {
		return Landed{}, refuse("%s is closed, so nothing of it lands", bead)
	}
	shown, ok := get(shownKey, row)
	if !ok || !git.IsObjectID(shown) {
		return Landed{}, refuse("%s records no change its question shows (%s), so there is nothing to land", bead, shownKey.Name())
	}
	run, _ := get(runKey, row)
	if err := l.answered(row, run); err != nil {
		return Landed{}, err
	}
	root, err := l.Runtime.CityRoot()
	if err != nil {
		return Landed{}, err
	}
	for range moves {
		landed, moved, err := l.attempt(row, root, shown)
		if err != nil || !moved {
			if err == nil {
				landed.Run = run
				err = l.record(row, landed)
			}
			return landed, err
		}
	}
	return Landed{}, fmt.Errorf("the root at %s moved %d times while %s landed; run the landing again", root, moves, bead)
}

// answered goes on only when the operator's answer lets the change land. A
// change with no run lands on the question's Accept, and any other answer
// sends the bead back with the answer as what to change. A change with a run
// lands only from a shell no city session owns, where the operator running the
// landing is their yes, and the arm behind its question comes off first.
func (l *Landing) answered(row *ledger.Record, run string) error {
	bead := row.ID
	if run != "" {
		if l.Session {
			return l.sendBack(row, "its change needs the run `"+run+"`, so it lands only when the operator runs gctk town land "+bead+" in a terminal, and a city session ran it")
		}
		if _, err := l.Arms.Disarm(bead, "the operator lands the change from a terminal"); err != nil {
			return fmt.Errorf("the arm behind %s's question did not come off: %w", bead, err)
		}
		return nil
	}
	q, err := l.question(bead)
	if err != nil {
		return err
	}
	switch {
	case q == nil:
		return refuse("%s has no question under %s, so no answer lets its change land", bead, QuestionKey)
	case q.Status() != "closed":
		return refuse("%s's question %s is not answered yet, so nothing lands", bead, q.ID)
	}
	if _, ok := recommendation.AcceptToken(q.CloseReason()); ok {
		return nil
	}
	answer := strings.TrimSpace(q.CloseReason())
	if answer == "" {
		answer = "(no words)"
	}
	return l.sendBack(row, "the operator answered question "+q.ID+" with something other than its Accept, which is what to change: "+answer)
}

// question is the bead's newest question: the human gate its blocks edges name
// under QuestionKey, open before closed, then the latest filed.
func (l *Landing) question(bead string) (*ledger.Record, error) {
	row, err := l.read(bead)
	if err != nil {
		return nil, err
	}
	edges, err := row.Edges()
	if err != nil {
		return nil, fmt.Errorf("%s's edges did not decode: %w", bead, err)
	}
	var far []string
	for _, e := range edges {
		if e.Type == ledger.EdgeBlocks {
			far = append(far, e.ID)
		}
	}
	if len(far) == 0 {
		return nil, nil
	}
	gates, err := l.Ledger.Find(ledger.ByID(far...).WithClosed())
	if err != nil {
		return nil, err
	}
	var best *ledger.Record
	for _, g := range gates {
		if !person.IsHumanGate(g.IssueType(), g.AwaitType()) || g.AwaitID() != QuestionKey {
			continue
		}
		if best == nil || newer(g, best) {
			best = g
		}
	}
	return best, nil
}

func newer(a, b *ledger.Record) bool {
	if (a.Status() == "closed") != (b.Status() == "closed") {
		return a.Status() != "closed"
	}
	return a.CreatedAt() > b.CreatedAt()
}

// attempt makes one landing from the root as it stands. moved reports a root
// that moved under it before it moved the root, which a new attempt meets.
func (l *Landing) attempt(row *ledger.Record, root, shown string) (Landed, bool, error) {
	bead := row.ID
	head, branch, err := l.ready(bead, root)
	if err != nil {
		return Landed{}, false, err
	}
	if !git.HasCommit(root, shown) {
		return Landed{}, false, refuse("the root holds no commit %s, the change %s's question shows", shown, bead)
	}
	commit, replayed, err := l.make(row, root, head, shown)
	if err != nil {
		return Landed{}, false, err
	}
	if sig, err := signature(root, commit); err != nil {
		return Landed{}, false, err
	} else if sig != "G" && sig != "U" {
		return Landed{}, false, refuse("%s carries no good signature (git's %%G? reads %s), and the town repo's origin checks none, so it does not land", commit, sig)
	}
	if err := l.checkConfig(root, commit); err != nil {
		var bad *configRefused
		if errors.As(err, &bad) {
			return Landed{}, false, l.sendBack(row, fmt.Sprintf("the city's config does not load with %s: %s", commit, bad.said))
		}
		return Landed{}, false, err
	}
	if l.beforeMove != nil {
		l.beforeMove(root)
	}
	if _, err := git.Output(root, "merge", "--ff-only", "--no-overwrite-ignore", "--quiet", commit); err != nil {
		if now, _, herr := git.Head(root); herr == nil && now != head {
			return Landed{}, true, nil
		}
		return Landed{}, false, fmt.Errorf("the root did not move to %s: %w", commit, err)
	}
	if err := l.push(bead, root, branch, head, commit); err != nil {
		return Landed{}, false, err
	}
	l.clean(root, bead)
	return Landed{Bead: bead, Commit: commit, Branch: branch, Replayed: replayed}, false, nil
}

// ready reads the root: its HEAD and branch, the default branch with no
// uncommitted change to a tracked file, and an origin that holds nothing the
// root lacks.
func (l *Landing) ready(bead, root string) (head, branch string, err error) {
	def, err := git.DefaultBranch(root)
	if err != nil {
		return "", "", err
	}
	head, branch, err = git.Head(root)
	if err != nil {
		return "", "", err
	}
	if branch != def {
		return "", "", l.hold(bead, gateRootBranch, fmt.Sprintf("The city root at %s is on %q, not its default branch %s, so the town change of %s cannot land there. Put the root back on %s, then clear this gate, and the landing runs again.", root, branch, def, bead, def))
	}
	tries := max(l.Tries, 1)
	var files []string
	for i := range tries {
		files, err = uncommitted(root)
		if err != nil {
			return "", "", err
		}
		if len(files) == 0 {
			break
		}
		if i < tries-1 {
			l.wait(l.Pause)
		}
	}
	if len(files) > 0 {
		return "", "", l.hold(bead, gateRootDirty, fmt.Sprintf("The city root at %s has uncommitted changes to %s, which nothing records, so the town change of %s cannot land over them. Commit or discard them, then clear this gate, and the landing runs again.", root, strings.Join(files, ", "), bead))
	}
	if head, _, err = git.Head(root); err != nil {
		return "", "", err
	}
	if err := l.Remote.Fetch(root, def); err != nil {
		return "", "", fmt.Errorf("the origin's %s did not fetch: %w", def, err)
	}
	tip, err := git.Tip(root, def)
	if err != nil {
		return "", "", err
	}
	if tip != head {
		behind, err := git.IsAncestor(root, tip, head)
		if err != nil {
			return "", "", err
		}
		if !behind {
			ahead, _ := git.Output(root, "log", "--format=%h %s", head+".."+tip)
			return "", "", l.hold(bead, gateOriginAhead, fmt.Sprintf("The town repo's origin holds commits on %s that the city root at %s lacks, a write made outside the city:\n%s\nBring the root up to them, then clear this gate, and the landing of %s runs again.", def, root, strings.TrimSpace(ahead), bead))
		}
	}
	return head, branch, nil
}

// uncommitted is the tracked files the root changes and has not committed.
func uncommitted(root string) ([]string, error) {
	out, err := git.Output(root, "status", "--porcelain", "--untracked-files=no")
	if err != nil {
		return nil, fmt.Errorf("the root's status did not read: %w", err)
	}
	var files []string
	for _, line := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if len(line) > 3 {
			files = append(files, line[3:])
		}
	}
	return files, nil
}

// make is the shown change as one commit on head: the shown commit itself when
// head is its parent, or else its replay on head, which lands only when its
// patch is the one shown.
func (l *Landing) make(row *ledger.Record, root, head, shown string) (string, bool, error) {
	parent, err := git.Output(root, "rev-parse", "--verify", "--quiet", shown+"^1")
	if err != nil {
		return "", false, refuse("%s has no parent, so it is not a change to the root", shown)
	}
	if strings.TrimSpace(parent) == head {
		return shown, false, nil
	}
	tree, err := os.MkdirTemp("", "town-land-")
	if err != nil {
		return "", false, err
	}
	defer func() {
		_, _ = git.Output(root, "worktree", "remove", "--force", tree)
		_ = os.RemoveAll(tree)
	}()
	if _, err := git.Output(root, "worktree", "add", "--detach", "--quiet", tree, head); err != nil {
		return "", false, fmt.Errorf("the replay's tree at %s was not made: %w", head, err)
	}
	if _, err := git.Output(tree, "cherry-pick", "--allow-empty-message", shown); err != nil {
		_, _ = git.Output(tree, "cherry-pick", "--abort")
		return "", false, l.sendBack(row, fmt.Sprintf("the change %s shows no longer applies on the root's HEAD %s", shown, head))
	}
	replay, _, err := git.Head(tree)
	if err != nil {
		return "", false, err
	}
	want, err := git.PatchID(root, shown)
	if err != nil {
		return "", false, err
	}
	got, err := git.PatchID(root, replay)
	if err != nil || got != want {
		return "", false, l.sendBack(row, fmt.Sprintf("the change %s shows, replayed on the root's HEAD %s, is not the change shown: its patch differs", shown, head))
	}
	return replay, true, nil
}

// signature is git's read of commit's signature, %G?: G for a good one, U for
// a good one of unknown validity, and another letter for none or a bad one.
func signature(root, commit string) (string, error) {
	out, err := git.Output(root, "log", "-1", "--format=%G?", commit)
	if err != nil {
		return "", fmt.Errorf("%s's signature did not read: %w", commit, err)
	}
	return strings.TrimSpace(out), nil
}

// push pushes the root's branch, trying twice. When both fail, it reads the
// origin: a branch that holds the commit took the push and lost its answer,
// and one that does not took nothing, so the root moves back to head. The root
// keeps the landing, behind a gate that names the commits the origin may
// lack, when the origin cannot be read, when the root took a commit since, or
// when git refuses to move it back.
func (l *Landing) push(bead, root, branch, head, commit string) error {
	err := l.Remote.Push(root, branch)
	if err != nil {
		err = l.Remote.Push(root, branch)
	}
	if err == nil {
		return nil
	}
	commits, _ := git.Output(root, "log", "--format=%h %s", head+"..HEAD")
	lacks := strings.TrimSpace(commits)
	tip, terr := l.Remote.Tip(root, branch)
	if terr != nil {
		return l.hold(bead, gatePushUnread, fmt.Sprintf("The town landing of %s moved the city root at %s to %s, and its push to the origin's %s failed (%v), and the origin could not be read (%v), so the root keeps the landing. The origin may lack:\n%s\nThe next push from the root carries them once the origin takes one. Clear this gate once the origin holds them.", bead, root, commit, branch, err, terr, lacks))
	}
	if tip == commit {
		return nil
	}
	if git.HasCommit(root, tip) {
		if took, aerr := git.IsAncestor(root, commit, tip); aerr == nil && took {
			return nil
		}
	}
	now, _, herr := git.Head(root)
	if herr != nil || now != commit {
		return l.hold(bead, gatePushUnread, fmt.Sprintf("The town landing of %s moved the city root at %s to %s, its push to the origin's %s failed (%v), and the root has taken a commit since, so it keeps the landing. The origin lacks:\n%s\nThe next push from the root carries them once the origin takes one. Clear this gate once the origin holds them.", bead, root, commit, branch, err, lacks))
	}
	if _, rerr := git.Output(root, "reset", "--keep", "--quiet", head); rerr != nil {
		return l.hold(bead, gatePushUnread, fmt.Sprintf("The town landing of %s moved the city root at %s to %s, its push to the origin's %s failed (%v), and git refused to move the root back (%v), so the root keeps the landing. The origin lacks:\n%s\nThe next push from the root carries them once the origin takes one. Clear this gate once the origin holds them.", bead, root, commit, branch, err, rerr, lacks))
	}
	return fmt.Errorf("the origin took no push of %s (%v), so the root is back at %s and nothing landed; run the landing again", commit, err, head)
}

// clean deletes the branch that kept the change, on the origin and in the
// root. The change has landed, so a branch left behind is noted, not refused.
func (l *Landing) clean(root, bead string) {
	name := "town/" + bead
	_ = l.Remote.Delete(root, name)
	if _, err := git.Output(root, "rev-parse", "--verify", "--quiet", "refs/heads/"+name); err == nil {
		_, _ = git.Output(root, "branch", "-D", "--quiet", name)
	}
}

// record writes the landing on the bead. A change with no run closes as
// landed; one with a run stays open for its run.
func (l *Landing) record(row *ledger.Record, landed Landed) error {
	w := l.Ledger.Write(row.ID)
	landedKey.Set(w, landed.Commit)
	how := "the shown commit"
	if landed.Replayed {
		how = "a replay of the shown commit on the root's HEAD, whose patch is the one shown"
	}
	if landed.Run == "" {
		w.Status("closed")
		w.WorkRecord("shipped", landed.Commit, landed.Branch)
		w.Note(fmt.Sprintf("Landed %s on %s in the city root and the origin (%s).", landed.Commit, landed.Branch, how))
	} else {
		w.Note(fmt.Sprintf("Landed %s on %s in the city root and the origin (%s). Its run, `%s`, is next.", landed.Commit, landed.Branch, how, landed.Run))
	}
	if err := l.Ledger.Commit(w); err != nil {
		return fmt.Errorf("%s landed as %s, and its record did not write: %w", row.ID, landed.Commit, err)
	}
	return nil
}

// sendBack returns the bead to the town pool with why in its notes: open,
// with no assignee, route or session, and slung to the pool, whose formula
// rebuilds the change and asks again.
func (l *Landing) sendBack(row *ledger.Record, why string) error {
	bead := row.ID
	pool, err := l.pool()
	if err != nil {
		return fmt.Errorf("%s cannot land (%s), and it was not sent back: %w", bead, why, err)
	}
	w := l.Ledger.Write(bead)
	w.Guard(row.Status(), row.Assignee())
	w.Status("open")
	w.Assignee("")
	w.Release()
	w.Note("Town landing sent this back to be rebuilt and asked again: " + why + ".")
	if err := l.Ledger.Commit(w); err != nil {
		return fmt.Errorf("%s cannot land (%s), and it was not sent back: %w", bead, why, err)
	}
	if res := l.Runtime.Sling(gascity.Sling{Target: pool, Bead: bead}); res.Failure() != "" {
		return fmt.Errorf("%s cannot land (%s); it is open with why in its notes, and its sling to %s failed: %s", bead, why, pool, res.Failure())
	}
	return &SentBack{Bead: bead, Pool: pool, Why: why}
}

// pool is the town pool's qualified name, from the city's roster.
func (l *Landing) pool() (string, error) {
	agents, err := l.Runtime.Agents()
	if err != nil {
		return "", err
	}
	var found []string
	for _, a := range agents {
		name := a.QualifiedName
		if name == "" {
			name = a.Name
		}
		if a.Scope == "city" && (name == Pool || strings.HasSuffix(name, "."+Pool)) {
			found = append(found, name)
		}
	}
	slices.Sort(found)
	found = slices.Compact(found)
	switch len(found) {
	case 0:
		return "", fmt.Errorf("the city's roster holds no city-scoped agent named %s, the town pool", Pool)
	case 1:
		return found[0], nil
	}
	return "", fmt.Errorf("the city's roster holds more than one town pool: %s", strings.Join(found, ", "))
}

// hold files the gate a person clears and returns the Held that names it.
func (l *Landing) hold(bead, key, message string) error {
	res := l.Runtime.Script("human-gate.sh", "--subject", bead, "--key", key, "--message", message)
	if f := res.Failure(); f != "" {
		return fmt.Errorf("%s: %s, and its gate did not file: %s", bead, message, f)
	}
	return &Held{Bead: bead, Gate: res.Tail(), Why: message}
}

func (l *Landing) read(bead string) (*ledger.Record, error) {
	rows, err := l.Ledger.Find(ledger.ByID(bead).WithClosed())
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if r.ID == bead {
			return r, nil
		}
	}
	return nil, refuse("the store holds no bead %s", bead)
}

func (l *Landing) wait(d time.Duration) {
	if l.sleep != nil {
		l.sleep(d)
		return
	}
	time.Sleep(d)
}

func get(k ledger.Key[string], r *ledger.Record) (string, bool) {
	v, ok, err := k.Get(r)
	v = strings.TrimSpace(v)
	return v, ok && err == nil && v != ""
}
