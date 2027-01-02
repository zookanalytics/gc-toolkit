package town

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	gcfake "github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gcbd/fake"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

const (
	bead   = "tk-town1"
	gate   = "tk-q1"
	accept = "ruled: accepted: Land the weekly note script. accept:0123456789abcdef"
)

// world is a town repo's origin, the live city root cloned from it with
// untracked entries beside its files, and a store holding a town bead whose
// question the test answers.
type world struct {
	t       *testing.T
	origin  string
	root    string
	store   *fake.Store
	rt      *gcfake.Runtime
	config  *config
	arms    *arms
	landing *Landing
}

func run(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// config stands in for `gc config show --validate`: a city whose city.toml
// holds "broken" does not load. It keeps what each copy it checked held.
type config struct {
	checked []string
	linked  bool
	site    bool
	err     error
}

func (c *config) ValidateConfig(city string) gascity.Result {
	c.checked = append(c.checked, city)
	if c.err != nil {
		return gascity.Result{Code: -1, Err: c.err}
	}
	if fi, err := os.Lstat(filepath.Join(city, "rigs")); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		c.linked = true
	}
	if _, err := os.Stat(filepath.Join(city, ".gc", "site.toml")); err == nil {
		c.site = true
	}
	text, _ := os.ReadFile(filepath.Join(city, "city.toml"))
	if strings.Contains(string(text), "broken") {
		return gascity.Result{Code: 1, Output: "city.toml: warning: an old key\ncity.toml: line 1: broken is not a key"}
	}
	return gascity.Result{Code: 0}
}

type arms struct{ disarmed []string }

func (a *arms) Disarm(id, reason string) (string, error) {
	a.disarmed = append(a.disarmed, id)
	return "disarmed " + id, nil
}

// remote wraps the real origin, so a test can fail a push, lose its answer or
// fail the origin's read.
type remote struct {
	Origin
	push func(root, branch string) error
	tip  func(root, branch string) (string, error)
}

func (r *remote) Push(root, branch string) error {
	if r.push != nil {
		return r.push(root, branch)
	}
	return r.Origin.Push(root, branch)
}

func (r *remote) Tip(root, branch string) (string, error) {
	if r.tip != nil {
		return r.tip(root, branch)
	}
	return r.Origin.Tip(root, branch)
}

func newWorld(t *testing.T) *world {
	t.Helper()
	dir := t.TempDir()
	key := filepath.Join(dir, "key")
	if out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "town@test", "-f", key).CombinedOutput(); err != nil {
		t.Fatalf("ssh-keygen: %v\n%s", err, out)
	}
	pub, err := os.ReadFile(key + ".pub")
	if err != nil {
		t.Fatal(err)
	}
	allowed := filepath.Join(dir, "allowed")
	write(t, allowed, "town@test namespaces=\"git\" "+string(pub))
	global := filepath.Join(dir, "gitconfig")
	write(t, global, "[user]\n\tname = Town Test\n\temail = town@test\n\tsigningkey = "+key+".pub\n"+
		"[gpg]\n\tformat = ssh\n[gpg \"ssh\"]\n\tallowedSignersFile = "+allowed+"\n"+
		"[commit]\n\tgpgsign = true\n[init]\n\tdefaultBranch = main\n")
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")

	seed := filepath.Join(dir, "seed")
	if err := os.MkdirAll(seed, 0o755); err != nil {
		t.Fatal(err)
	}
	run(t, seed, "init", "--quiet")
	write(t, filepath.Join(seed, "city.toml"), "[workspace]\nname = \"town\"\n")
	write(t, filepath.Join(seed, "notes.txt"), "one\ntwo\nthree\nfour\nfive\nsix\nseven\n")
	write(t, filepath.Join(seed, ".gitignore"), "rigs/\n.gc/\n")
	run(t, seed, "add", ".")
	run(t, seed, "commit", "--quiet", "-m", "seed")
	origin := filepath.Join(dir, "origin.git")
	run(t, dir, "clone", "--quiet", "--bare", seed, origin)
	root := filepath.Join(dir, "root")
	run(t, dir, "clone", "--quiet", origin, root)
	write(t, filepath.Join(root, "rigs", "app", "README"), "a rig checkout\n")
	write(t, filepath.Join(root, ".gc", "site.toml"), "[site]\n")

	w := &world{t: t, origin: origin, root: root, store: fake.New(), config: &config{}, arms: &arms{}}
	w.rt = &gcfake.Runtime{Root: root, Roster: []gascity.Agent{
		{QualifiedName: "gc-toolkit.town", Name: "town", Scope: "city"},
		{QualifiedName: "gc-toolkit.mechanik", Name: "mechanik", Scope: "city"},
	}}
	w.rt.OnScript = func(c gcfake.Call) gascity.Result { return gascity.Result{Code: 0, Output: "tk-gate9\n"} }
	w.landing = &Landing{
		Ledger: ledger.New(w.store), Runtime: w.rt, Config: w.config, Arms: w.arms,
		Remote: &remote{}, Tries: 3, sleep: func(time.Duration) {},
	}
	return w
}

// show makes the change a town worker's question shows: one commit on the
// root's HEAD, kept as the branch town/<bead> in the root and on the origin,
// and records it on the bead, whose question answer is the test's.
func (w *world) show(files map[string]string, sign bool, answer string, meta map[string]string) string {
	w.t.Helper()
	tree := filepath.Join(w.t.TempDir(), "tree")
	run(w.t, w.root, "worktree", "add", "--quiet", "-b", "town/"+bead, tree, "HEAD")
	for path, text := range files {
		write(w.t, filepath.Join(tree, path), text)
	}
	run(w.t, tree, "add", ".")
	args := []string{"commit", "--quiet", "-m", "the weekly note script"}
	if !sign {
		args = append(args, "--no-gpg-sign")
	}
	run(w.t, tree, args...)
	shown := run(w.t, tree, "rev-parse", "HEAD")
	run(w.t, w.root, "worktree", "remove", "--force", tree)
	run(w.t, w.root, "push", "--quiet", "origin", "town/"+bead)
	md := map[string]string{"town.shown": shown}
	for k, v := range meta {
		md[k] = v
	}
	status, reason := "closed", answer
	if answer == "" {
		status = "open"
	}
	w.store.Put(fake.Bead{ID: gate, Title: "Land the weekly note script?", Status: status, IssueType: "gate",
		AwaitType: "human", AwaitID: QuestionKey, CloseReason: reason, CreatedAt: "2027-01-02T09:00:00Z"})
	w.store.Put(fake.Bead{ID: bead, Title: "the weekly note script", Status: "open", IssueType: "task",
		Metadata: md, Edges: []gcbd.Edge{{Type: gcbd.EdgeBlocks, ID: gate}}})
	return shown
}

// commit makes a signed commit in the root, as the mechanik's config edit is.
func (w *world) commit(path, text string, push bool) string {
	w.t.Helper()
	write(w.t, filepath.Join(w.root, path), text)
	run(w.t, w.root, "add", path)
	run(w.t, w.root, "commit", "--quiet", "-m", "mechanik: edit "+path)
	if push {
		run(w.t, w.root, "push", "--quiet", "origin", "main")
	}
	return run(w.t, w.root, "rev-parse", "HEAD")
}

func (w *world) head() string       { return run(w.t, w.root, "rev-parse", "HEAD") }
func (w *world) originTip() string  { return run(w.t, w.origin, "rev-parse", "refs/heads/main") }
func (w *world) row() fake.Bead     { b, _ := w.store.Row(bead); return b }
func (w *world) branchKept() bool   { return refExists(w.origin, "refs/heads/town/"+bead) }
func (w *world) branchInRoot() bool { return refExists(w.root, "refs/heads/town/"+bead) }

func refExists(dir, ref string) bool {
	return exec.Command("git", "-C", dir, "rev-parse", "--verify", "--quiet", ref).Run() == nil
}

var note = map[string]string{"scripts/weekly-note.sh": "#!/bin/sh\necho shipped\n"}

// untouched fails the test when the root or the origin moved from head.
func (w *world) untouched(head string) {
	w.t.Helper()
	if w.head() != head || w.originTip() != head {
		w.t.Fatalf("the root is at %s and the origin at %s, want both still at %s", w.head(), w.originTip(), head)
	}
	if b := w.row(); b.Metadata["town.landed"] != "" {
		w.t.Fatalf("the bead records a landing at %s, want none", b.Metadata["town.landed"])
	}
}

// sentBack fails the test unless err sent the bead back to the town pool with
// why in its notes, the bead open and unassigned, and slung there.
func (w *world) sentBack(err error, why string) {
	w.t.Helper()
	var back *SentBack
	if !errors.As(err, &back) {
		w.t.Fatalf("Land = %v, want the bead sent back", err)
	}
	if back.Pool != "gc-toolkit.town" || !strings.Contains(back.Why, why) {
		w.t.Fatalf("sent back to %s for %q, want the town pool for %q", back.Pool, back.Why, why)
	}
	b := w.row()
	if b.Status != "open" || b.Assignee != "" || !strings.Contains(b.Notes, why) {
		w.t.Fatalf("the bead is %s, assigned %q, with notes %q, want open and unassigned with why", b.Status, b.Assignee, b.Notes)
	}
	slings := w.rt.Slings()
	if len(slings) != 1 || slings[0].Target != "gc-toolkit.town" || slings[0].Bead != bead {
		w.t.Fatalf("slings = %+v, want the bead slung to the town pool", slings)
	}
}

func held(t *testing.T, err error, words ...string) *Held {
	t.Helper()
	var h *Held
	if !errors.As(err, &h) || h.Gate != "tk-gate9" {
		t.Fatalf("Land = %v, want the landing held at the gate it filed", err)
	}
	for _, word := range words {
		if !strings.Contains(h.Why, word) {
			t.Fatalf("the gate's message %q does not name %q", h.Why, word)
		}
	}
	return h
}

func refused(t *testing.T, err error, words ...string) {
	t.Helper()
	var r *Refusal
	if !errors.As(err, &r) {
		t.Fatalf("Land = %v, want a refusal", err)
	}
	for _, word := range words {
		if !strings.Contains(r.Msg, word) {
			t.Fatalf("the refusal %q does not name %q", r.Msg, word)
		}
	}
}

func TestLandsTheShownCommit(t *testing.T) {
	w := newWorld(t)
	shown := w.show(note, true, accept, nil)
	landed, err := w.landing.Land(bead)
	if err != nil {
		t.Fatalf("Land = %v", err)
	}
	if landed.Commit != shown || landed.Replayed || w.head() != shown || w.originTip() != shown {
		t.Fatalf("landed %+v; root at %s, origin at %s, want the shown commit %s in both", landed, w.head(), w.originTip(), shown)
	}
	if w.branchKept() || w.branchInRoot() {
		t.Fatalf("town/%s is still on the origin or in the root", bead)
	}
	b := w.row()
	if b.Status != "closed" || b.Metadata["town.landed"] != shown || b.Metadata["gc.work_outcome"] != "shipped" {
		t.Fatalf("the bead is %s with %v, want closed as landed at %s", b.Status, b.Metadata, shown)
	}
	if !w.config.linked || !w.config.site {
		t.Fatalf("the config check's copy linked the root's untracked entries %v and copied site.toml %v, want both", w.config.linked, w.config.site)
	}
}

func TestLandsAReplayOnARootThatMoved(t *testing.T) {
	w := newWorld(t)
	shown := w.show(note, true, accept, nil)
	moved := w.commit("city.toml", "[workspace]\nname = \"town\"\nprovider = \"claude\"\n", true)
	landed, err := w.landing.Land(bead)
	if err != nil {
		t.Fatalf("Land = %v", err)
	}
	if !landed.Replayed || landed.Commit == shown || w.head() != landed.Commit || w.originTip() != landed.Commit {
		t.Fatalf("landed %+v, root at %s, origin at %s, want a replay in both", landed, w.head(), w.originTip())
	}
	if parent := run(t, w.root, "rev-parse", "HEAD^"); parent != moved {
		t.Fatalf("the replay sits on %s, want the root's HEAD %s", parent, moved)
	}
	if sig := run(t, w.root, "log", "-1", "--format=%G?", "HEAD"); sig != "G" {
		t.Fatalf("the replay's signature reads %s, want a good one", sig)
	}
}

func TestSendsBackAReplayThatDiffers(t *testing.T) {
	for name, tc := range map[string]struct {
		shown      map[string]string
		edit, text string
		why        string
	}{
		"it no longer applies": {
			shown: map[string]string{"notes.txt": "one\ntwo\nthree\nFOUR\nfive\nsix\nseven\n"},
			edit:  "notes.txt", text: "one\ntwo\nthree\nfour, edited\nfive\nsix\nseven\n",
			why: "no longer applies",
		},
		"its patch differs": {
			shown: map[string]string{"notes.txt": "one\ntwo\nthree\nfour\nFIVE\nsix\nseven\n"},
			edit:  "notes.txt", text: "one\ntwo, edited\nthree\nfour\nfive\nsix\nseven\n",
			why: "its patch differs",
		},
		"its config does not load": {
			shown: map[string]string{"scripts/weekly-note.sh": "#!/bin/sh\n"},
			edit:  "city.toml", text: "broken\n",
			why: "does not load",
		},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.show(tc.shown, true, accept, nil)
			moved := w.commit(tc.edit, tc.text, true)
			_, err := w.landing.Land(bead)
			w.sentBack(err, tc.why)
			w.untouched(moved)
		})
	}
}

func TestSendsBackAnAnswerOtherThanAccept(t *testing.T) {
	w := newWorld(t)
	head := w.head()
	w.show(note, true, "Call it the weekly digest instead.", nil)
	_, err := w.landing.Land(bead)
	w.sentBack(err, "Call it the weekly digest instead.")
	w.untouched(head)
}

func TestRefusesAQuestionNotAnswered(t *testing.T) {
	w := newWorld(t)
	head := w.head()
	w.show(note, true, "", nil)
	_, err := w.landing.Land(bead)
	refused(t, err, "not answered yet")
	w.untouched(head)
}

func TestSendsBackAChangeWithARunFromACitySession(t *testing.T) {
	w := newWorld(t)
	head := w.head()
	w.show(note, true, "", map[string]string{"town.run": "setup/10-dolt.sh"})
	w.landing.Session = true
	_, err := w.landing.Land(bead)
	w.sentBack(err, "lands only when the operator runs")
	w.untouched(head)
	if len(w.arms.disarmed) != 0 {
		t.Fatalf("disarmed %v from a city session, want nothing", w.arms.disarmed)
	}
}

func TestLandsAChangeWithARunFromATerminal(t *testing.T) {
	w := newWorld(t)
	shown := w.show(note, true, "", map[string]string{"town.run": "setup/10-dolt.sh"})
	landed, err := w.landing.Land(bead)
	if err != nil {
		t.Fatalf("Land = %v", err)
	}
	if landed.Commit != shown || landed.Run != "setup/10-dolt.sh" || w.originTip() != shown {
		t.Fatalf("landed %+v, origin at %s, want the shown commit with its run", landed, w.originTip())
	}
	if len(w.arms.disarmed) != 1 {
		t.Fatalf("disarmed %v, want the arm behind the question off first", w.arms.disarmed)
	}
	if b := w.row(); b.Status == "closed" || b.Metadata["town.landed"] != shown {
		t.Fatalf("the bead is %s with landed %q, want it open for its run with the landing recorded", b.Status, b.Metadata["town.landed"])
	}
}

func TestLandsOnACommitTheRootTookUnderTheLanding(t *testing.T) {
	w := newWorld(t)
	w.show(note, true, accept, nil)
	var mechanik string
	w.landing.beforeMove = func(root string) {
		if mechanik == "" {
			mechanik = w.commit("city.toml", "[workspace]\nname = \"town\"\nsuspended = false\n", false)
		}
	}
	landed, err := w.landing.Land(bead)
	if err != nil {
		t.Fatalf("Land = %v", err)
	}
	if parent := run(t, w.root, "rev-parse", "HEAD^"); parent != mechanik || w.originTip() != landed.Commit {
		t.Fatalf("the landing sits on %s, origin at %s, want it on the mechanik's %s and pushed", parent, w.originTip(), mechanik)
	}
}

func TestWaitsOutAnUncommittedChange(t *testing.T) {
	w := newWorld(t)
	shown := w.show(note, true, accept, nil)
	write(t, filepath.Join(w.root, "city.toml"), "[workspace]\nname = \"editing\"\n")
	waits := 0
	w.landing.sleep = func(time.Duration) {
		waits++
		run(t, w.root, "checkout", "--", "city.toml")
	}
	if _, err := w.landing.Land(bead); err != nil {
		t.Fatalf("Land = %v", err)
	}
	if waits != 1 || w.originTip() != shown {
		t.Fatalf("waited %d times, origin at %s, want one wait and the change landed", waits, w.originTip())
	}
}

func TestRefusesAnUncommittedChangeThatStays(t *testing.T) {
	w := newWorld(t)
	head := w.head()
	w.show(note, true, accept, nil)
	write(t, filepath.Join(w.root, "city.toml"), "[workspace]\nname = \"editing\"\n")
	waits := 0
	w.landing.sleep = func(time.Duration) { waits++ }
	_, err := w.landing.Land(bead)
	held(t, err, "city.toml")
	if waits != 2 || w.head() != head || w.originTip() != head {
		t.Fatalf("waited %d times, root at %s, origin at %s, want two waits and nothing moved", waits, w.head(), w.originTip())
	}
	if calls := w.rt.Scripts(); len(calls) != 1 || !strings.Contains(strings.Join(calls[0].Args, " "), gateRootDirty) {
		t.Fatalf("gate calls = %+v, want one under %s", calls, gateRootDirty)
	}
}

func TestRefusesAnOriginAheadOfTheRoot(t *testing.T) {
	w := newWorld(t)
	head := w.head()
	w.show(note, true, accept, nil)
	other := filepath.Join(t.TempDir(), "other")
	run(t, filepath.Dir(other), "clone", "--quiet", w.origin, other)
	write(t, filepath.Join(other, "notes.txt"), "squashed on GitHub\n")
	run(t, other, "commit", "--quiet", "-am", "a PR squashed on GitHub")
	run(t, other, "push", "--quiet", "origin", "main")
	ahead := w.originTip()
	_, err := w.landing.Land(bead)
	held(t, err, "a PR squashed on GitHub")
	if w.head() != head || w.originTip() != ahead {
		t.Fatalf("root at %s, origin at %s, want neither moved", w.head(), w.originTip())
	}
}

func TestConfigThatDoesNotLoadMovesNothing(t *testing.T) {
	w := newWorld(t)
	head := w.head()
	w.show(map[string]string{"city.toml": "broken\n"}, true, accept, nil)
	_, err := w.landing.Land(bead)
	w.sentBack(err, "does not load")
	w.untouched(head)
}

func TestConfigThatFixesABrokenRootLands(t *testing.T) {
	w := newWorld(t)
	w.commit("city.toml", "broken\n", true)
	shown := w.show(map[string]string{"city.toml": "[workspace]\nname = \"town\"\n"}, true, accept, nil)
	if _, err := w.landing.Land(bead); err != nil {
		t.Fatalf("Land = %v", err)
	}
	if w.originTip() != shown {
		t.Fatalf("origin at %s, want the fix %s landed", w.originTip(), shown)
	}
}

func TestConfigCheckThatCannotRunMovesNothing(t *testing.T) {
	w := newWorld(t)
	head := w.head()
	w.show(note, true, accept, nil)
	w.config.err = errors.New("gc: not found")
	_, err := w.landing.Land(bead)
	var r *Refusal
	var b *SentBack
	if err == nil || errors.As(err, &r) || errors.As(err, &b) || !strings.Contains(err.Error(), "did not run") {
		t.Fatalf("Land = %v, want a check that did not run, to try again", err)
	}
	w.untouched(head)
}

func TestPushTheOriginDidNotTakeLeavesTheRoot(t *testing.T) {
	w := newWorld(t)
	head := w.head()
	w.show(note, true, accept, nil)
	pushes := 0
	w.landing.Remote = &remote{push: func(string, string) error { pushes++; return errors.New("connection reset") }}
	_, err := w.landing.Land(bead)
	if err == nil || !strings.Contains(err.Error(), "back at") {
		t.Fatalf("Land = %v, want the root moved back", err)
	}
	if pushes != 2 {
		t.Fatalf("pushed %d times, want two tries", pushes)
	}
	w.untouched(head)
	if !w.branchKept() {
		t.Fatalf("town/%s was deleted, want it kept while nothing landed", bead)
	}
}

func TestPushWhoseAnswerWasLostGoesOn(t *testing.T) {
	w := newWorld(t)
	shown := w.show(note, true, accept, nil)
	w.landing.Remote = &remote{push: func(root, branch string) error {
		if err := (Origin{}).Push(root, branch); err != nil {
			return err
		}
		return errors.New("the connection closed before the answer")
	}}
	if _, err := w.landing.Land(bead); err != nil {
		t.Fatalf("Land = %v", err)
	}
	if b := w.row(); b.Status != "closed" || w.originTip() != shown {
		t.Fatalf("the bead is %s, origin at %s, want it closed with the shown commit on the origin", b.Status, w.originTip())
	}
}

func TestPushWhoseOutcomeCannotBeReadHoldsTheLanding(t *testing.T) {
	w := newWorld(t)
	head := w.head()
	shown := w.show(note, true, accept, nil)
	w.landing.Remote = &remote{
		push: func(string, string) error { return errors.New("connection reset") },
		tip:  func(string, string) (string, error) { return "", errors.New("could not resolve host") },
	}
	_, err := w.landing.Land(bead)
	held(t, err, "could not be read", "the weekly note script")
	if w.head() != shown || w.originTip() != head {
		t.Fatalf("root at %s, origin at %s, want the root keeping the landing and the origin as it was", w.head(), w.originTip())
	}
}

func TestRollbackGitRefusesHoldsTheLanding(t *testing.T) {
	w := newWorld(t)
	shown := w.show(note, true, accept, nil)
	w.landing.Remote = &remote{push: func(root, _ string) error {
		write(t, filepath.Join(root, "scripts", "weekly-note.sh"), "#!/bin/sh\necho an edit in the root\n")
		return errors.New("connection reset")
	}}
	_, err := w.landing.Land(bead)
	held(t, err, "refused to move the root back")
	if w.head() != shown {
		t.Fatalf("root at %s, want it keeping the landing %s", w.head(), shown)
	}
}

func TestRefusesAnUnsignedCommit(t *testing.T) {
	w := newWorld(t)
	head := w.head()
	w.show(note, false, accept, nil)
	_, err := w.landing.Land(bead)
	refused(t, err, "no good signature")
	w.untouched(head)
}

func TestRefusesABeadAlreadyLanded(t *testing.T) {
	w := newWorld(t)
	w.show(note, true, accept, nil)
	if _, err := w.landing.Land(bead); err != nil {
		t.Fatalf("Land = %v", err)
	}
	tip := w.originTip()
	_, err := w.landing.Land(bead)
	refused(t, err, "landed already")
	if w.originTip() != tip {
		t.Fatalf("origin moved to %s on the second landing", w.originTip())
	}
}
