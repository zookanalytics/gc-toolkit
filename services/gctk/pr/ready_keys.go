package pr

import (
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

// The keys the evaluator reads beside Gas Town's pending record and the PR's
// branch, which the record package owns, the review loop's results, which the
// review domain owns and the evaluator reads through review.Results, and the
// saved read and the provenance instant, which this domain owns (read.go). No
// domain owns any of these yet, so each is declared read-only here: shell
// writes the holds and the anchor link, and their definitions stay in
// lifecycle/lifecycle.toml.

// reading is a key's read, through its own declaration or through the reading
// face the key's owner exports.
type reading interface {
	Get(*ledger.Record) (string, bool, error)
}

// The holds a person sets by hand (lifecycle/lifecycle.toml, [holds] and
// [metadata.holds]). Every reader of a hold reads it through Holds.
var (
	mergeHoldKey = ledger.ReadOnly("merge_hold", ledger.String,
		"A hold on the bead's merge, set by hand. Any value but an unset spelling holds the PR, which the pr "+
			"evaluator, its red-checks arm and prstatus each read through pr.Holds.")
	rebaseHoldKey = ledger.ReadOnly("rebase_hold", ledger.String,
		"A hold on bringing the bead's branch current, set by hand. Any value but an unset spelling "+
			"holds the PR, which the pr evaluator, its red-checks arm and prstatus each read through pr.Holds.")
)

// Holds is the merge hold and the rebase hold r carries, each the text a person
// set, and "" when the hold is unset: when r holds no value of its key, or holds
// a spelling of an unset flag, false, False, FALSE, 0 or null, as
// lifecycle/lifecycle.toml's [metadata.holds] reads a hold. A value that does
// not read is an error.
func Holds(r *ledger.Record) (merge, rebase string, err error) {
	read := func(k ledger.Key[string]) (string, error) {
		v, _, err := k.Get(r)
		switch v = strings.TrimSpace(v); v {
		case "false", "False", "FALSE", "0", "null":
			return "", err
		}
		return v, err
	}
	if merge, err = read(mergeHoldKey); err != nil {
		return "", "", err
	}
	if rebase, err = read(rebaseHoldKey); err != nil {
		return "", "", err
	}
	return merge, rebase, nil
}

// The link from work on a PR's branch to the bead that owns the PR, which the
// review lanes and the intake write until they file that work with a blocks
// edge (lifecycle/lifecycle.toml, [metadata.gates]).
var anchorKey = ledger.ReadOnly("anchor_bead", ledger.String,
	"The pr evaluator holds the PR of the bead an open bead names, until that work is filed with a blocks edge.")
