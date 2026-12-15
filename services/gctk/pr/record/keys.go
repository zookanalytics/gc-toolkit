package record

import (
	"regexp"
	"strconv"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// The record's keys, with the meanings Gas Town's pr-merge-reconcile gives
// them, but for pr_state and pr_last_checked_at, which say what the one-PR
// update read. Gas Town's pr_reconcile_error has no counterpart here: nothing
// records a read or an act that failed, whose difference stays on the bead for
// a later run (specs/tk-1tfzr71.149/design.md, section 11). `gctk pr record`,
// `gctk pr reconcile` and `gctk pr refresh` write the keys through the writes
// in record.go. The keys the old path also writes (merge_result, pr_url,
// pr_number, merged_target, merged_sha, existing_pr, blocked_reason and
// rejection_reason) keep those shell writers, whose definitions stay in
// lifecycle/lifecycle.toml's [metadata.merge_identity], until the merge
// member's retirement removes them. So does branch, the merge identity's
// source branch, which the work formula's workspace-setup writes, and which a
// review ask names through NameBranch, and so do target and merge_strategy,
// which the work formula's submit and gc sling write, and which the task that
// sends a branch's conflict to a polecat names through NameLanding.
var (
	branchKey = ledger.Declare("branch", ledger.String,
		"The source branch a work bead's change is on, which the work formula's workspace-setup writes, and "+
			"the PR's branch on each ask gctk review ask files. A bead carrying it is in flight. The pr "+
			"evaluator and the landing order hold a PR whose head branch is not this one, a PR's composition "+
			"finds the beads whose work the branch carries by it, and a review run takes only an ask that names "+
			"the branch of its PR.")
	targetKey = ledger.Declare("target", ledger.String,
		"The branch a bead's work lands on, which the work formula's submit records. gctk branch "+
			"bring-current brings a bead's branch current with it, and the rig's default branch when the bead "+
			"carries none, and names it on the task that sends a conflict to a polecat, the branch the "+
			"polecat's merge lands on.")
	strategyKey = ledger.Declare("merge_strategy", ledger.String,
		"How the refinery lands a bead's branch, in Gas City's values: direct, mr or local, which gc sling "+
			"stamps from its --merge or the rig's default. gctk branch bring-current names direct on the task "+
			"that sends a conflict to a polecat, so the polecat's merge reaches the branch as a fast-forward.")
	mergeResultKey = ledger.Declare("merge_result", ledger.String,
		"Where the work a bead carries stands on its way to its target. On Gas Town's pending record it reads "+
			Pending+", "+HeadChanged+", "+Merged+", "+Incomplete+" or one of the exceptions, "+Invalid+", "+
			ClosedUnmerged+", "+MergedUnvalidatedHead+", "+EvidenceContradiction+", "+LegacyClosed+" and "+CloseRefused+
			", each of which keeps the bead blocked behind a human gate keyed by its value. Absent, the bead "+
			"has not landed and owns no open PR. Outside the record it reads merged for a direct landing, and "+
			"blocked or refused_false_completion for the refinery's park. "+
			"A PR's composition reads a bead on its branch that carries one as the branch's anchor, and one "+
			"that reads merged, or "+Merged+", "+CloseRefused+" or "+MergedUnvalidatedHead+", as having landed "+
			"its work on its merged_target.")
	prURLKey = ledger.Declare("pr_url", ledger.String,
		"The URL of the PR the record names, https://<host>/<owner>/<repo>/pull/<number>.")
	prNumberKey = ledger.Declare("pr_number", ledger.String,
		"The number of the PR the record names, in decimal.")
	prRepoKey = ledger.Declare("pr_repo", ledger.String,
		"The repository of the PR the record names, owner/name, which matches the rig's origin and is "+
			"compared without case.")
	prHeadKey = ledger.Declare("pr_head_sha", ledger.String,
		"The head the refinery validated, the one head the bead's PR may merge at. A requeue keeps it.")
	observedHeadKey = ledger.Declare("observed_pr_head_sha", ledger.String,
		"The head the landing order found on a PR open at a head the refinery has not validated. The next "+
			"publication clears it.")
	prStateKey = ledger.Declare("pr_state", ledger.String,
		"The PR's state as the one-PR update (gctk pr refresh) last read and saved it, lower-cased: open, "+
			"closed or merged. The update writes it, with pr_last_checked_at, in each write it makes to a bead "+
			"on the record, and nothing else writes it.")
	checkedAtKey = ledger.Declare("pr_last_checked_at", ledger.String,
		"When the one-PR update last read GitHub's side of the PR and saved it on a bead on the record, RFC "+
			"3339 UTC to the second. A pass of the PR watch that finds the PR unmoved writes nothing, so it "+
			"says when the PR was last read and saved, not when GitHub was last asked about it.")
	mergedTargetKey = ledger.Declare("merged_target", ledger.String,
		"The branch the bead's PR is to merge into, the base its PR must name, and once it lands the branch "+
			"it landed on. A PR's composition reads it to find the beads that landed on the PR's branch.")
	mergedSHAKey = ledger.Declare("merged_sha", ledger.String,
		"The merge commit the landing order found on the target when it closed the bead.")
	mergedAtKey = ledger.Declare("pr_merged_at", ledger.String,
		"When GitHub says the PR merged, recorded with the merge commit.")
	existingPRKey = ledger.Declare("existing_pr", ledger.String,
		"The PR the refinery reuses rather than open another, a PR's URL: armed with the marker before the "+
			"record's second write, and set by a requeue. A publication clears it.")
	blockedReasonKey = ledger.Declare("blocked_reason", ledger.String,
		"Why a bead on the record is blocked: the merge it awaits, or the exception that holds it.")
	rejectionReasonKey = ledger.Declare("rejection_reason", ledger.String,
		"Why the work was sent back to the refinery: a head it has not validated, or a record left half "+
			"written. A publication clears it.")
	pendingKey = ledger.Declare("pr_reconcile_pending", ledger.String,
		"true while a reconciliation of the record is still owed, the marker the landing order selects the "+
			"records it reads by. The record's first write sets it, and the order clears it when the bead "+
			"closes on a verified merge, has its changed head handed to the refinery, meets an exception or has "+
			"been released from the refinery. A disposition's close clears it in the same write, through "+
			"bead-rehome.sh, the one shell writer that spells it, because only that write closes the bead under "+
			"the record lock.")
)

// The reading faces of the record's keys whose value is another domain's whole
// question: whether a bead carries a merge_result or a rejection_reason, which
// puts it in flight, and the PR a listing names on each bead.
var (
	Result    = mergeResultKey.View()
	PRURL     = prURLKey.View()
	PRNumber  = prNumberKey.View()
	Rejection = rejectionReasonKey.View()
	Branch    = branchKey.View()
	Target    = targetKey.View()
)

// OnBranch selects the beads whose branch is branch: the ones whose work the
// branch carries, and the asks on its PR.
func OnBranch(branch string) ledger.Selection { return ledger.Matching(branchKey, branch) }

// NameBranch names, in a, the branch the bead's work is on, as an ask's filing
// names the branch of the PR it asks a change of.
func NameBranch(a ledger.Act, branch string) { branchKey.Set(a, branch) }

// NameLanding names, in a, the branch the bead's work lands on and the strategy
// it lands by, as the task that sends a branch's conflict to a polecat names
// the branch and direct.
func NameLanding(a ledger.Act, target, strategy string) {
	targetKey.Set(a, target)
	strategyKey.Set(a, strategy)
}

// OnTarget selects the beads whose merged_target is branch: the ones whose PR
// is to merge into it, and the ones whose work landed on it.
func OnTarget(branch string) ledger.Selection { return ledger.Matching(mergedTargetKey, branch) }

// prURL is a PR's URL: https, its host, its repository and its number.
var prURL = regexp.MustCompile(`^https://([^/]+)/([^/]+/[^/]+)/pull/([0-9]+)$`)

// ParseURL reads a PR's URL into its host, its repository, owner/name, and its
// number. ok is false for anything else.
func ParseURL(u string) (host, repo string, number int, ok bool) {
	m := prURL.FindStringSubmatch(u)
	if m == nil {
		return "", "", 0, false
	}
	n, err := strconv.Atoi(m[3])
	if err != nil || n < 1 {
		return "", "", 0, false
	}
	return m[1], m[2], n, true
}

// objectID is a full git object name, SHA-1 or SHA-256, as GitHub writes one.
var objectID = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)

// IsObjectID reports whether s is a full git object name.
func IsObjectID(s string) bool { return objectID.MatchString(s) }
