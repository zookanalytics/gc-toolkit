// Package branch is the domain that brings a branch current with its upstream:
// it merges the upstream in, a fast-forward when the branch holds nothing the
// upstream lacks and never a rebase, and sends a merge that conflicts to an
// agent, never to a person. One verb carries it, `gctk branch bring-current`,
// for a PR's branch and an integration effort's branch alike
// (docs/gctk-architecture.md, "The surface").
//
// Who merges is whoever works the branch, since one worker works a branch at a
// time. A caller that works the branch merges in its own checkout (Here): the
// refinery in the tree it prepares a bead in, a PR's review run in its
// worktree, a polecat on the branch it resumes. Its own push carries the merge.
// Any other caller hands the branch to its worker (Hand): to the PR's review
// run, as an ask, when the branch carries a PR on the record, and otherwise to
// the rig's refinery, as a request the refinery works (Work), when the
// refinery holds the bead whose branch it is.
package branch

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/git"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/record"
	"github.com/zookanalytics/gc-toolkit/services/gctk/review"
)

// requestKey names, on a request to the rig's refinery, the bead whose branch
// the request brings current. A request carries no branch, so the refinery's
// search never takes it as a branch to land, and a PR's composition never
// counts it among the beads whose work the branch carries.
var requestKey = ledger.Declare("bring_current", ledger.String,
	"The bead whose branch a request to the rig's refinery brings current with its target. gctk branch "+
		"bring-current files the request, a task assigned to the refinery, with it, and works the request once "+
		"the refinery takes it. Absent, the bead is no such request.")

// anchorKey is the bead whose PR a rework child's work finishes, which owns the
// PR on the child's branch.
var anchorKey = ledger.ReadOnly("anchor_bead", ledger.String,
	"gctk branch bring-current hands the branch of a bead that names its anchor to the worker of the anchor's PR.")

// Outcome is what a call did.
type Outcome string

// The outcomes. Current, FastForward and Merged say how the branch came to hold
// its target, Conflict that the merge conflicts, Asked and Requested that the
// branch went to its worker, Waiting that a request waits on its bead while
// another worker holds the bead, and Closed that a request closed with nothing
// to bring current.
const (
	Current     Outcome = "current"
	FastForward Outcome = "fast-forward"
	Merged      Outcome = "merged"
	Conflict    Outcome = "conflict"
	Asked       Outcome = "asked"
	Requested   Outcome = "requested"
	Waiting     Outcome = "waiting"
	Closed      Outcome = "closed"
)

// Result is one call's outcome: the bead it acted for, the branch and the
// target with the target's tip it read, the head the branch holds once the call
// ends, the files a merge that conflicts could not merge, the ask, request or
// task the call filed or found, with whether it filed it, and why, in a line a
// person reads.
type Result struct {
	Outcome             Outcome
	Bead                string
	Branch, Target, Tip string
	Head                string
	Conflicts           []string
	ID                  string
	Filed               bool
	Why                 string
}

// Refusal is a call the domain refuses, with why. Nothing was changed.
type Refusal struct{ Why string }

func (e *Refusal) Error() string { return e.Why }

func refuse(format string, a ...any) error { return &Refusal{Why: fmt.Sprintf(format, a...)} }

// Branches brings branches current for the session that calls it. Dir is the
// checkout the call runs in, whose clone fetches, merges and pushes. Rig names
// the rig whose refinery and polecat pool the roster gives. Self is every name
// the calling session goes by, which a request it works is assigned to.
// Rehome runs the pack's disposition writer, bead-rehome.sh, with args, acting
// as actor, because the writer closes an assigned bead only as its assignee.
type Branches struct {
	Ledger  *ledger.Ledger
	Runtime gascity.Runtime
	Rehome  func(actor string, args ...string) gascity.Result
	Dir     string
	Rig     string
	Self    []string
	Ctx     context.Context
}

func (b *Branches) ctx() context.Context {
	if b.Ctx != nil {
		return b.Ctx
	}
	return context.Background()
}

// message is the merge commit's message: the target merged, the branch it is
// merged into, and the bead the merge is made for.
func message(target, branch, bead string) string {
	return fmt.Sprintf("Merge origin/%s into %s (%s)", target, branch, bead)
}

// one reads the bead id names, closed or not.
func (b *Branches) one(id string) (*ledger.Record, error) {
	rows, err := b.Ledger.Find(ledger.ByID(id).WithClosed())
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, &ledger.ReadError{ID: id, Reason: "the store holds no such bead"}
	}
	return rows[0], nil
}

// text is a String view's value on r, trimmed, "" when r carries none.
func text(v ledger.View[string], r *ledger.Record) string {
	s, _, _ := v.Get(r)
	return strings.TrimSpace(s)
}

// target is the branch r's branch is brought current with: the target of r's
// PR when r owns one on the record, which the PR's review run is held to, else
// the target r records, else the default branch origin's HEAD names in the
// clone.
func (b *Branches) target(r *ledger.Record) (string, error) {
	rec, err := record.Read(r)
	if err != nil {
		return "", err
	}
	if record.OnRecord(rec.Result) && rec.Target != "" {
		return rec.Target, nil
	}
	if t := text(record.Target, r); t != "" {
		return t, nil
	}
	t, err := git.DefaultBranch(b.Dir)
	if err != nil {
		return "", fmt.Errorf("%s records no target, and the clone names no default branch: %w", r.ID, err)
	}
	return t, nil
}

// names checks that branch and target are branch names and two branches.
func names(bead, branch, target string) error {
	switch {
	case !git.ValidBranch(branch):
		return refuse("%s records %q as its branch, which is no branch name", bead, branch)
	case !git.ValidBranch(target):
		return refuse("%s's target %q is no branch name", bead, target)
	case branch == target:
		return refuse("%s's branch is its own target, %s", bead, target)
	}
	return nil
}

// Here brings the branch of bead current in the checkout the call runs in, for
// a caller that works the branch there. It merges origin/<target> into HEAD,
// where target is the one the caller names, else the upstream of the bead that
// owns the branch's work (target), which is the anchor's for a rework child. A
// HEAD that already holds the target is current, and
// nothing is merged. A merge that conflicts stays in git's merge state, for the
// caller to resolve and commit, and a call made while a merge is in progress
// reads as that conflict. Nothing is pushed: the caller's own push carries the
// merge, under the lease its push takes.
//
// It refuses a bead that records no branch, and a checkout on another branch
// than the bead's. A detached checkout, such as the refinery's tree or a review
// run's worktree, is taken as the branch's.
func (b *Branches) Here(bead, target string) (Result, error) {
	r, err := b.one(bead)
	if err != nil {
		return Result{}, err
	}
	branch := text(record.Branch, r)
	if branch == "" {
		return Result{}, refuse("%s records no branch, so there is nothing to bring current", bead)
	}
	if target == "" {
		owner, err := b.owner(r)
		if err != nil {
			return Result{}, err
		}
		if target, err = b.target(owner); err != nil {
			return Result{}, err
		}
	}
	if err := names(bead, branch, target); err != nil {
		return Result{}, err
	}
	head, on, err := git.Head(b.Dir)
	if err != nil {
		return Result{}, fmt.Errorf("the checkout's HEAD did not read: %w", err)
	}
	if on != "" && on != branch {
		return Result{}, refuse("the checkout is on %s, not on %s, %s's branch", on, branch, bead)
	}
	out := Result{Bead: bead, Branch: branch, Target: target, Head: head}
	merging, err := git.Merging(b.Dir)
	if err != nil {
		return Result{}, err
	}
	if merging {
		files, err := git.Unmerged(b.Dir)
		if err != nil {
			return Result{}, err
		}
		out.Outcome, out.Conflicts = Conflict, files
		out.Why = "a merge is in progress in the checkout: resolve each file it has not merged, commit the merge, then run this again"
		return out, nil
	}
	if err := git.FetchBranch(b.ctx(), b.Dir, target); err != nil {
		return Result{}, fmt.Errorf("origin/%s did not fetch: %w", target, err)
	}
	tip, err := git.Tip(b.Dir, target)
	if err != nil {
		return Result{}, err
	}
	out.Tip = tip
	held, err := git.Contains(b.Dir, head, tip)
	if err != nil {
		return Result{}, err
	}
	if held {
		out.Outcome = Current
		out.Why = fmt.Sprintf("%s at %s already holds %s at %s", branch, short(head), target, short(tip))
		return out, nil
	}
	files, err := git.Merge(b.Dir, tip, message(target, branch, bead))
	if err != nil {
		return Result{}, err
	}
	if len(files) > 0 {
		out.Outcome, out.Conflicts = Conflict, files
		out.Why = fmt.Sprintf("merging origin/%s at %s into %s conflicts: resolve each file, commit the merge with "+
			"the account of what collided and what you decided, then run this again", target, short(tip), branch)
		return out, nil
	}
	if out.Head, _, err = git.Head(b.Dir); err != nil {
		return Result{}, fmt.Errorf("the merge landed and the checkout's HEAD did not read: %w", err)
	}
	out.Outcome = Merged
	if out.Head == tip {
		out.Outcome = FastForward
	}
	out.Why = fmt.Sprintf("%s holds %s at %s, at %s", branch, target, short(tip), short(out.Head))
	return out, nil
}

// short is a commit's first ten characters.
func short(c string) string {
	if len(c) > 10 {
		return c[:10]
	}
	return c
}

// Hand hands the branch of bead to the agent that works it, for a caller that
// does not. A branch whose PR is on the record goes to the PR's review run, as
// an ask on the bead that owns the PR, which the run answers by bringing the
// branch current in its worktree. A rework child's PR is its anchor's. Any
// other branch goes to the rig's refinery, as a request, when the refinery
// holds the bead whose branch it is, such as an integration effort's landing
// bead. The ask or request waits on each bead in waitingOn, by its own blocks
// edge written in the create that files it, so no worker takes it before that
// work lands. An open ask or request for the branch that waits on exactly those
// beads is found rather than filed again. One that waits on other beads is left
// as it stands, and a new one is filed: a wait written onto an ask or request
// after its create can come after its worker took it, and one more wait would
// hold back the caller that filed it.
//
// It refuses a closed bead, one that records no branch, and one whose branch
// another worker works, such as a polecat's: that worker brings it current
// where it works it.
func (b *Branches) Hand(bead string, waitingOn ...string) (Result, error) {
	r, err := b.one(bead)
	if err != nil {
		return Result{}, err
	}
	return b.hand(r, waitList(waitingOn))
}

// waitList is the beads a call names to wait on, trimmed, each once and in
// order, as an ask's reason and a request's description name them.
func waitList(ids []string) []string {
	var out []string
	for _, id := range ids {
		if id = strings.TrimSpace(id); id != "" {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// sameWaits reports whether held, the beads an ask or request waits on, are
// exactly want, a waitList.
func sameWaits(held, want []string) bool {
	return slices.Equal(waitList(held), want)
}

// waitClause is the sentence an ask's reason or a request's description ends
// with when it waits on beads, so two that wait on different beads read apart.
func waitClause(waits []string, worker string) string {
	if len(waits) == 0 {
		return ""
	}
	return fmt.Sprintf(" It waits on %s, which close before %s takes it.", strings.Join(waits, ", "), worker)
}

func (b *Branches) hand(r *ledger.Record, waitingOn []string) (Result, error) {
	bead := r.ID
	if r.Status() == "closed" {
		return Result{}, refuse("%s is closed, so no work waits on its branch", bead)
	}
	branch := text(record.Branch, r)
	if branch == "" {
		return Result{}, refuse("%s records no branch, so there is nothing to bring current", bead)
	}
	owner, err := b.owner(r)
	if err != nil {
		return Result{}, err
	}
	rec, err := record.Read(owner)
	if err != nil {
		return Result{}, err
	}
	if record.OnRecord(rec.Result) {
		return b.ask(owner, branch, waitingOn)
	}
	refinery, other, err := b.holder(owner)
	if err != nil {
		return Result{}, err
	}
	if other == "" {
		return b.request(owner, branch, refinery, waitingOn)
	}
	return Result{}, refuse("%s owns no PR on the record and the rig's refinery does not hold it, so %s works %s: "+
		"it brings the branch current where it works it, with --here", owner.ID, other, branch)
}

// owner is the bead that owns the work on r's branch: the anchor r names, whose
// PR a rework child's work finishes, else r itself.
func (b *Branches) owner(r *ledger.Record) (*ledger.Record, error) {
	if a, _, _ := anchorKey.Get(r); strings.TrimSpace(a) != "" && strings.TrimSpace(a) != r.ID {
		return b.one(strings.TrimSpace(a))
	}
	return r, nil
}

// holder reads who works owner's branch while owner owns no PR on the record.
// It returns the rig's refinery, and other, which is "" when the refinery holds
// owner, and otherwise the agent owner is assigned to, or the run that works
// owner when nobody is. Hand files a request only while the refinery holds
// owner, and Work acts on one only while it still does.
func (b *Branches) holder(owner *ledger.Record) (refinery, other string, err error) {
	if refinery, err = b.rigAgent("refinery"); err != nil {
		return "", "", err
	}
	switch who := owner.Assignee(); who {
	case refinery:
		return refinery, "", nil
	case "":
		return refinery, "the run that works " + owner.ID, nil
	default:
		return refinery, who, nil
	}
}

// ask hands branch to the review run of the PR owner owns, as an ask. An open
// ask that already asks for the branch to be brought current, such as the
// landing order's conflict act files, and waits on exactly waitingOn, is found.
// A new ask names the target's tip it was asked at, so a later call, once the
// target has moved, files an ask of its own, and the beads it waits on.
func (b *Branches) ask(owner *ledger.Record, branch string, waitingOn []string) (Result, error) {
	target, err := b.target(owner)
	if err != nil {
		return Result{}, err
	}
	if err := names(owner.ID, branch, target); err != nil {
		return Result{}, err
	}
	out := Result{Outcome: Asked, Bead: owner.ID, Branch: branch, Target: target}
	asks, err := review.AsksOn(b.Ledger, owner.ID)
	if err != nil {
		return Result{}, err
	}
	line := "Bring '" + branch + "' current"
	for _, a := range asks {
		if a.Open() && strings.Contains(a.Reason, line) && sameWaits(a.WaitingOn, waitingOn) {
			out.ID = a.ID
			out.Why = fmt.Sprintf("ask %s, which asks %s's review run to bring %s current, is open", a.ID, owner.ID, branch)
			return out, nil
		}
	}
	if err := git.FetchBranch(b.ctx(), b.Dir, target); err != nil {
		return Result{}, fmt.Errorf("origin/%s did not fetch: %w", target, err)
	}
	tip, err := git.Tip(b.Dir, target)
	if err != nil {
		return Result{}, err
	}
	out.Tip = tip
	reason := fmt.Sprintf("%s with '%s' at %s by merging origin/%s in.", line, target, tip, target) + waitClause(waitingOn, "a run")
	noChecks := func(string) (review.Index, error) { return review.Index{}, errors.New("the ask sends back no check") }
	id, filed, err := review.FileAsk(b.Ledger, review.AskRequest{Bead: owner.ID, Reason: reason, WaitingOn: waitingOn}, noChecks)
	var refused *review.Refusal
	if errors.As(err, &refused) {
		return Result{}, refuse("%s", refused.Error())
	}
	if err != nil {
		return Result{}, err
	}
	out.ID, out.Filed = id, filed
	out.Why = fmt.Sprintf("ask %s asks %s's review run to bring %s current with %s at %s", id, owner.ID, branch, target, short(tip))
	if !filed {
		out.Why = fmt.Sprintf("ask %s already asked %s's review run to bring %s current with %s at %s", id, owner.ID, branch, target, short(tip))
	}
	return out, nil
}

// requestTitle is a request's title, which the refinery's find-work reads.
func requestTitle(branch, target string) string {
	return fmt.Sprintf("Bring %s current with %s", branch, target)
}

// requestBrief is a request's description, which ends by naming the beads it
// waits on, so an open request found by it waits on exactly those beads. The
// task a conflict sends to a polecat adds a wait of the request's own, which
// the description leaves out.
func requestBrief(owner, branch, target string, waits []string) string {
	return fmt.Sprintf("The rig's refinery brings %s, the branch of %s, current with %s: it merges origin/%s in, "+
		"a fast-forward when the branch holds nothing %s lacks, and pushes the branch under the lease on the commit it "+
		"read. It runs gctk branch bring-current on this request. A merge that conflicts goes to a polecat as a task "+
		"this request then waits on, and once that task lands the refinery brings the branch current from there.",
		branch, owner, target, target, target) + waitClause(waits, "the refinery")
}

// request hands branch to the rig's refinery, as a request assigned to it, filed
// under owner's parent when it has one. An open request for owner's branch
// that waits on exactly waitingOn, which its description names, is found.
func (b *Branches) request(owner *ledger.Record, branch, refinery string, waitingOn []string) (Result, error) {
	target, err := b.target(owner)
	if err != nil {
		return Result{}, err
	}
	if err := names(owner.ID, branch, target); err != nil {
		return Result{}, err
	}
	out := Result{Outcome: Requested, Bead: owner.ID, Branch: branch, Target: target}
	brief := requestBrief(owner.ID, branch, target, waitingOn)
	open, err := b.Ledger.Find(ledger.Matching(requestKey, owner.ID).InStatus("open", "in_progress", "blocked"))
	if err != nil {
		return Result{}, err
	}
	for _, r := range open {
		if strings.TrimSpace(r.Description()) == brief {
			out.ID = r.ID
			out.Why = fmt.Sprintf("request %s, which asks the rig's refinery to bring %s current, is open", out.ID, branch)
			return out, nil
		}
	}
	f := b.Ledger.File(requestTitle(branch, target), "task")
	f.Description(brief)
	f.Assignee(refinery)
	requestKey.Set(f, owner.ID)
	f.BlockedBy(waitingOn...)
	if parents, err := owner.Parents(); err == nil && len(parents) > 0 {
		f.Parent(parents[0])
	}
	id, err := b.Ledger.Create(f)
	var notHeld *ledger.NotHeld
	if errors.As(err, &notHeld) {
		return Result{}, refuse("nothing filed for %s: %v", owner.ID, notHeld)
	}
	if err != nil {
		return Result{}, err
	}
	out.ID, out.Filed = id, true
	out.Why = fmt.Sprintf("request %s asks the rig's refinery to bring %s current with %s", id, branch, target)
	return out, nil
}

// rigAgent is the qualified name of the rig's agent named template, which the
// city's roster gives: the one agent of that name scoped to the city or to the
// rig. A roster that does not read, and one that names none or several, name
// no agent.
func (b *Branches) rigAgent(template string) (string, error) {
	if b.Rig == "" {
		return "", fmt.Errorf("GC_RIG names no rig, so the rig's %s is not known", template)
	}
	agents, err := b.Runtime.Agents()
	if err != nil {
		return "", fmt.Errorf("the city's roster did not read, so the rig's %s is not known: %w", template, err)
	}
	var found []string
	for _, a := range agents {
		if a.Name == template && (a.Scope == "city" || a.Dir == b.Rig) && !slices.Contains(found, a.QualifiedName) {
			found = append(found, a.QualifiedName)
		}
	}
	switch len(found) {
	case 1:
		return found[0], nil
	case 0:
		return "", fmt.Errorf("the city's roster names no agent %s in rig %s", template, b.Rig)
	}
	return "", fmt.Errorf("the city's roster names %d agents %s in rig %s (%s)", len(found), template, b.Rig, strings.Join(found, ", "))
}

// Bring brings the branch of bead current for a caller that does not merge in
// a checkout of it: it works bead when bead is a request to the rig's refinery
// that the caller holds (Work), and hands the branch of any other bead to the
// agent that works it (Hand).
func (b *Branches) Bring(bead string, waitingOn ...string) (Result, error) {
	r, err := b.one(bead)
	if err != nil {
		return Result{}, err
	}
	if Request(r) == "" {
		return b.hand(r, waitList(waitingOn))
	}
	if len(waitingOn) > 0 {
		return Result{}, refuse("%s is a request to bring %s's branch current, and a wait is named on the bead whose branch it is: "+
			"run this on %s with --waiting-on", bead, Request(r), Request(r))
	}
	if !b.Mine(r) {
		return Result{}, refuse("%s is a request to bring a branch current, which the rig's refinery works, and it is assigned to %q",
			bead, r.Assignee())
	}
	return b.Work(r)
}

// Request is the bead a request names, when r is a request to bring a branch
// current, and "" otherwise.
func Request(r *ledger.Record) string {
	v, _, _ := requestKey.Get(r)
	return strings.TrimSpace(v)
}

// Mine reports whether r is assigned to the calling session, by any name it
// goes by.
func (b *Branches) Mine(r *ledger.Record) bool {
	return r.Assignee() != "" && slices.Contains(b.Self, r.Assignee())
}
