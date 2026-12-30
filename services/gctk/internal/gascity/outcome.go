package gascity

import (
	"encoding/json"
	"fmt"
	"os"
)

// OutcomeFile is the variable in which Gas City names an exec order's per-run
// outcome file (GC_ORDER_OUTCOME_FILE in gascity's internal/orders, read at
// upstream main 853f0cccdb92).
const OutcomeFile = "GC_ORDER_OUTCOME_FILE"

// Outcome is what an exec order that exits 0 declares about the work it did
// not do: Skipped when none of it ran, Partial when some of it did, with each
// scope that did not run and why. Gas City records the declaration as an
// order.skipped event, and keeps an exec order's output only when it exits
// non-zero, so a declaration is how a run that exits 0 says it left work.
type Outcome struct {
	Outcome string         `json:"outcome"`
	Reason  string         `json:"reason"`
	Scopes  []OutcomeScope `json:"scopes"`
}

// OutcomeScope is one scope an Outcome left, and why.
type OutcomeScope struct {
	Scope  string `json:"scope"`
	Reason string `json:"reason"`
}

// The outcomes Gas City's decoder takes.
const (
	Skipped = "skipped"
	Partial = "partial"
)

// Declare writes o to the outcome file Gas City named for this run, and does
// nothing outside an order's run, where it names none.
func Declare(o Outcome) error {
	path := os.Getenv(OutcomeFile)
	if path == "" {
		return nil
	}
	if o.Outcome != Skipped && o.Outcome != Partial {
		return fmt.Errorf("an order's outcome is %s or %s, not %q", Skipped, Partial, o.Outcome)
	}
	if o.Scopes == nil {
		o.Scopes = []OutcomeScope{}
	}
	raw, err := json.Marshal(o)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return fmt.Errorf("the order's outcome file did not take its declaration: %w", err)
	}
	return nil
}
