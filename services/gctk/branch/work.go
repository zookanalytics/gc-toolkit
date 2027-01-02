package branch

import (
	"fmt"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/gascity"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/git"
	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
	"github.com/zookanalytics/gc-toolkit/services/gctk/pr/record"
	"github.com/zookanalytics/gc-toolkit/services/gctk/waits"
)

// conflictFormula is the formula a conflict's task is slung on.
const conflictFormula = "mol-polecat-work"

// conflictTitle is the title of the task that sends a branch's conflict with
// its target to a polecat, by which a later call finds it among what the
// request waits on.
func conflictTitle(target, branch string) string {
	return fmt.Sprintf("Merge origin/%s into %s and resolve its conflicts", target, branch)
}

// Work works item, a request to bring a branch current that the calling
// session, the rig's refinery, holds. It is no landing: it moves work the
// target already carries into the branch, never the reverse, so no check or
// review runs on it. It refuses, with nothing written, an item that is no open
// request, a call from a checkout that is no clone of the rig whose prefix
// begins the request's id (clone), and a request that is not assigned to that
// rig's refinery or not to the calling session. Once the request is the calling
// session's to work, a call ends in one of these ways and no other:
//
//   - The branch already holds the target's tip, read in this call. The request
//     closes, with nothing pushed.
//   - The fast-forward or the merge is pushed under the lease on the commit
//     read on the branch. The request closes.
//   - The merge conflicts. The task that sends it to a polecat goes out, and
//     the request waits on it (conflict).
//   - The request waits on another open bead. It is refused, with nothing
//     written.
//   - Any other reading stops the call (Stop): the bead whose branch it is has
//     closed, records no branch, owns a PR on the record or is not held by the
//     rig's refinery, or origin carries no such branch. Nothing is pushed,
//     closed, filed or waited on.
//
// Only a branch that holds its target closes a request, because a request is
// what a caller makes work wait on until the branch is current. Who holds the
// bead is read seconds before the push, so a bead reassigned by hand between
// the two is pushed onto, and the lease refuses the push when the branch moved
// meanwhile. A request filed for a bead the refinery is about to publish,
// between a polecat's submit and its PR, stops once the PR is on the record,
// and the refinery's own prep brings that branch current.
//
// It merges with no checkout, in the clone the call runs in. The branch is
// fast-forwarded to its target when it holds nothing the target lacks, and
// otherwise takes a merge of the target, signed as git merge would sign it. The
// push goes through the pack's pusher, branch-push.sh, under the lease on the
// commit read on the branch, so a push someone made after the read is never
// overwritten, and the request closes once the push has landed, which releases
// what waits on it.
//
// A merge that conflicts is a polecat's to resolve. The call pushes nothing and
// files the merge as a task on the branch, which the request and the bead whose
// branch it is wait on, and sends it (send). The task lands as a fast-forward
// of the branch, so the polecat's merge commit reaches the branch as it is, and
// once it lands the request is the refinery's to take again, which brings the
// branch current from where the task's merge left it. A call that finds the
// request waiting on that task sends the task again, which sends nothing once
// its workflow runs. When the bead already waits on an open task for the same
// merge, which another request for the branch filed, the request waits on that
// task too and nothing is filed, so one polecat resolves the merge.
func (b *Branches) Work(item *ledger.Record) (Result, error) {
	if st := item.Status(); st != "open" && st != "in_progress" {
		return Result{}, refuse("%s is %s, not open or in progress", item.ID, st)
	}
	ownerID := Request(item)
	if ownerID == "" {
		return Result{}, refuse("%s is no request to bring a branch current", item.ID)
	}
	rig, err := b.rigOf(item.ID)
	if err != nil {
		return Result{}, err
	}
	if err := b.clone(rig); err != nil {
		return Result{}, err
	}
	refinery, err := b.rigAgent(rig, "refinery")
	if err != nil {
		return Result{}, err
	}
	switch {
	case item.Assignee() != refinery:
		return Result{}, refuse("%s is assigned to %q, not to the rig's refinery, %s, which alone works a request", item.ID, item.Assignee(), refinery)
	case !b.Mine(item):
		return Result{}, refuse("%s is assigned to the rig's refinery, %s, not to this session", item.ID, refinery)
	}
	owner, err := b.one(ownerID)
	if err != nil {
		return Result{}, err
	}
	branch := text(record.Branch, owner)
	switch {
	case owner.Status() == "closed":
		return Result{}, stop(item, "%s is closed", ownerID)
	case branch == "":
		return Result{}, stop(item, "%s records no branch", ownerID)
	}
	target, err := b.target(owner)
	if err != nil {
		return Result{}, err
	}
	out := Result{Bead: ownerID, Branch: branch, Target: target}
	if task, others, err := b.waits(item, conflictTitle(target, branch)); err != nil {
		return Result{}, err
	} else if task != "" {
		if err := b.send(rig, task); err != nil {
			return Result{}, err
		}
		out.Outcome, out.ID = Conflict, task
		out.Why = fmt.Sprintf("%s waits on %s, which sends %s's conflict with %s to a polecat, and comes back to the refinery once %s lands",
			item.ID, task, branch, target, task)
		return out, nil
	} else if len(others) > 0 {
		return Result{}, refuse("%s waits on %s, so it is not the refinery's to take yet", item.ID, strings.Join(others, ", "))
	}
	rec, err := record.Read(owner)
	if err != nil {
		return Result{}, err
	}
	if record.OnRecord(rec.Result) {
		return Result{}, stop(item, "%s owns a PR on the record, whose review run brings its branch current", ownerID)
	}
	if err := names(ownerID, branch, target); err != nil {
		return Result{}, err
	}
	if _, other, err := b.holder(owner, rig); err != nil {
		return Result{}, err
	} else if other != "" {
		return Result{}, stop(item, "the rig's refinery does not hold %s: %s works %s", ownerID, other, branch)
	}
	carried, err := git.RemoteHas(b.Dir, branch)
	if err != nil {
		return Result{}, err
	}
	if !carried {
		return Result{}, stop(item, "origin carries no %s, the branch of %s", branch, ownerID)
	}
	for _, br := range []string{branch, target} {
		if err := git.FetchBranch(b.ctx(), b.Dir, br); err != nil {
			return Result{}, fmt.Errorf("origin/%s did not fetch: %w", br, err)
		}
	}
	ours, err := git.Tip(b.Dir, branch)
	if err != nil {
		return Result{}, err
	}
	theirs, err := git.Tip(b.Dir, target)
	if err != nil {
		return Result{}, err
	}
	out.Tip, out.Head = theirs, ours
	current, err := git.Contains(b.Dir, ours, theirs)
	if err != nil {
		return Result{}, err
	}
	if current {
		out.Outcome = Current
		return b.close(item, out, fmt.Sprintf("%s at %s already holds %s at %s", branch, short(ours), target, short(theirs)))
	}
	behind, err := git.Contains(b.Dir, theirs, ours)
	if err != nil {
		return Result{}, err
	}
	head, outcome := theirs, FastForward
	if !behind {
		m, err := git.MergeTrees(b.Dir, ours, theirs)
		if err != nil {
			return Result{}, err
		}
		if len(m.Conflicts) > 0 {
			task, filed, err := b.conflict(item, owner, rig, branch, target, ours, theirs, m.Conflicts)
			if err != nil {
				return Result{}, err
			}
			out.Outcome, out.ID, out.Filed, out.Conflicts = Conflict, task, filed, m.Conflicts
			out.Why = fmt.Sprintf("merging origin/%s into %s conflicts in %s, so %s sends the merge to a polecat, and %s comes back to the refinery once %s lands",
				target, branch, strings.Join(m.Conflicts, ", "), task, item.ID, task)
			return out, nil
		}
		if head, err = git.CommitMerge(b.Dir, m.Tree, ours, theirs, message(target, branch, item.ID)); err != nil {
			return Result{}, fmt.Errorf("the merge commit of origin/%s into %s was not made: %w", target, branch, err)
		}
		outcome = Merged
	}
	res := b.Runtime.Script("branch-push.sh", "--repo", b.Dir, "--branch", branch, "--head", head, "--from", ours)
	switch {
	case res.Err == nil && res.Code == 0:
	case res.Err == nil && (res.Code == 3 || res.Code == 4):
		return Result{}, fmt.Errorf("%s moved after it was read at %s, so nothing was pushed; run this again, which reads it afresh: %s",
			branch, short(ours), res.Tail())
	default:
		return Result{}, fmt.Errorf("the push of %s onto %s did not land: %s", short(head), branch, res.Failure())
	}
	out.Outcome, out.Head = outcome, head
	return b.close(item, out, fmt.Sprintf("brought %s current with %s at %s, at %s", branch, target, short(theirs), short(head)))
}

// close closes item, guarded on the status and assignee it was read with, with
// no work of its own on record and a note saying why, and returns out with that
// account.
func (b *Branches) close(item *ledger.Record, out Result, why string) (Result, error) {
	w := b.Ledger.Write(item.ID)
	w.Guard(item.Status(), item.Assignee())
	w.Status("closed")
	w.WorkRecord("no-op", "", "")
	w.Note(why + ".")
	if err := b.Ledger.Commit(w); err != nil {
		return Result{}, fmt.Errorf("%s, and %s did not close: %w", why, item.ID, err)
	}
	out.ID = item.ID
	out.Why = why + ", and " + item.ID + " closed"
	return out, nil
}

// stop is the Stop of a call on item that reads the state format names, in
// which Work leaves the request as it stands. Its line reaches the agent that
// takes the refinery's finding once the stop holds on a second run, so it says
// what that agent settles.
func stop(item *ledger.Record, format string, a ...any) error {
	return &Stop{Why: fmt.Sprintf("%s stops: %s. A request closes only once its branch holds its target, so %s stays "+
		"open, and what waits on it stays held, until an agent settles both", item.ID, fmt.Sprintf(format, a...), item.ID)}
}

// waits reads what holds item (waits.Holds): the task titled title, a
// conflict's task an earlier call filed, and every other bead it waits on.
func (b *Branches) waits(item *ledger.Record, title string) (task string, others []string, err error) {
	snap, err := waits.ReadFrom(b.Ledger, []*ledger.Record{item}, item.ID)
	if err != nil {
		return "", nil, err
	}
	h, err := snap.Holds(item.ID)
	if err != nil {
		return "", nil, err
	}
	if h.Status == waits.Clear {
		return "", nil, nil
	}
	for _, w := range h.Waits {
		switch {
		case task == "" && w.Ancestor == "" && w.Title == title:
			task = w.ID
		case w.ID != "":
			others = append(others, w.ID)
		}
	}
	if task == "" && len(others) == 0 {
		others = append(others, string(h.Status))
	}
	return task, others, nil
}

// conflict sends branch's conflict with target to a polecat, and says which
// task carries it and whether this call filed it. An open task for the same
// merge that owner already waits on, which another request for the branch
// filed, is the one item waits on too, sent again; otherwise it files the task
// (fileConflict).
func (b *Branches) conflict(item, owner *ledger.Record, rig gascity.Rig, branch, target, ours, theirs string, files []string) (string, bool, error) {
	task, _, err := b.waits(owner, conflictTitle(target, branch))
	if err != nil {
		return "", false, fmt.Errorf("merging origin/%s into %s conflicts, and what %s waits on did not read, so whether a task "+
			"already carries the merge is unknown and none was filed: %w", target, branch, owner.ID, err)
	}
	if task == "" {
		task, err := b.fileConflict(item, owner, rig, branch, target, ours, theirs, files)
		return task, err == nil, err
	}
	if err := b.Ledger.AddBlocker(item.ID, task); err != nil {
		return "", false, fmt.Errorf("merging origin/%s into %s conflicts, %s carries that merge, and %s does not wait on it: %w",
			target, branch, task, item.ID, err)
	}
	if err := b.send(rig, task); err != nil {
		return "", false, err
	}
	return task, false, nil
}

// fileConflict files the task that sends branch's conflict with target to a
// polecat, and sends it. The task lands on branch by a fast-forward, and item
// and owner wait on it. It goes under owner's parent when owner has one.
func (b *Branches) fileConflict(item, owner *ledger.Record, rig gascity.Rig, branch, target, ours, theirs string, files []string) (string, error) {
	pool, err := b.rigAgent(rig, "polecat")
	if err != nil {
		return "", fmt.Errorf("merging origin/%s into %s conflicts in %s, and %v, so no task was filed for it", target, branch,
			strings.Join(files, ", "), err)
	}
	f := b.Ledger.File(conflictTitle(target, branch), "task")
	f.Description(conflictBrief(item.ID, owner.ID, branch, target, ours, theirs, files))
	record.NameLanding(f, branch, "direct")
	f.Blocks(item.ID, owner.ID)
	if parents, err := owner.Parents(); err == nil && len(parents) > 0 {
		f.Parent(parents[0])
	}
	task, err := b.Ledger.Create(f)
	if err != nil {
		return "", fmt.Errorf("merging origin/%s into %s conflicts, and its task's create did not answer, so whether it filed is "+
			"unknown; run this again, which finds the task among what %s waits on: %w", target, branch, item.ID, err)
	}
	if err := b.sendTo(rig, pool, task); err != nil {
		return "", err
	}
	return task, nil
}

// send sends task, a conflict's task an earlier call filed, to rig's polecat
// pool.
func (b *Branches) send(rig gascity.Rig, task string) error {
	pool, err := b.rigAgent(rig, "polecat")
	if err != nil {
		return fmt.Errorf("%s is not sent: %w", task, err)
	}
	return b.sendTo(rig, pool, task)
}

// sendTo settles task's priority, since a pour copies it once, and slings it to
// pool on mol-polecat-work with direct as its merge strategy, which a sling
// would otherwise stamp with the rig's default. A sling that finds the task's
// workflow already running has sent it.
func (b *Branches) sendTo(rig gascity.Rig, pool, task string) error {
	if res := b.Runtime.Script("queue-priority.sh", "settle", task); res.Err != nil || res.Code != 0 {
		return fmt.Errorf("%s was filed and not settled, so it is not sent; run this again, which sends it: %s", task, res.Failure())
	}
	res := b.Runtime.Sling(gascity.Sling{Rig: rig.Name, Target: pool, Bead: task, Formula: conflictFormula, Merge: "direct"})
	switch {
	case res.Err == nil && (res.Code == 0 || res.Code == 3):
		return nil
	}
	return fmt.Errorf("%s was filed and settled, and its sling to %s failed; run this again, which sends it: %s", task, pool, res.Failure())
}

// conflictBrief is the task's description: what conflicts, and how the polecat
// resolves it so that the request finds nothing left to merge once it lands.
func conflictBrief(item, owner, branch, target, ours, theirs string, files []string) string {
	return fmt.Sprintf(`The refinery's request %[1]s could not bring %[3]s, the branch of %[2]s, current with %[4]s: merging origin/%[4]s at %[6]s into it at %[5]s conflicts in these files, one per line:

%[7]s

It pushed nothing, and %[1]s waits on this task.

Merge origin/%[4]s into this task's branch, which is cut from %[3]s, and resolve each conflict by keeping what each side meant, as your prompt's rule on resolving a conflict says. Make one merge commit whose second parent is origin/%[4]s, and never rebase or squash it, so that once it lands on %[3]s the refinery finds nothing left to merge and closes %[1]s. In its message, say for each file what collided and what you decided. The diff against %[3]s holds all that %[4]s gained since the branch was cut, and your change is the resolution: run git show --remerge-diff on the merge to see only the hunks resolved by hand. Your checks run on the merged tree, and a check that reads a diff reads all of it. A check that fails the same way at origin/%[4]s is a failure of %[4]s's own, so treat it as pre-existing, as your self-review step says of a failure on its base.

When your resolution keeps %[3]s's side of every file %[4]s changed, so that git diff --quiet origin/%[3]s HEAD exits 0, the merge leaves the tree of %[3]s as it is. The refinery refuses a landing that changes no file and puts the task to a person. Say so in the notes you hand off with, and name the merge commit, because pushing it to %[3]s as a fast-forward and closing this task lands it.

The conflict is yours to resolve. Ask the operator only when a resolution needs a product decision, because the two sides want different behavior and nothing written settles which. Then ask through a human gate on this task with nothing pushed, as your prompt's section on blocked work and human gates says.`,
		item, owner, branch, target, ours, theirs, strings.Join(files, "\n"))
}
