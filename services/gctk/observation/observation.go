// Package observation is the feedback-learning loop's observation bead, as gctk
// files one: a task that lands closed, which the feedback distiller judges
// (docs/feedback-learning.md, "The observation bead"). It owns the obs.* keys a
// filing from gctk writes. An agent's own capture and the miner's write the
// same keys from shell, by the same contract.
package observation

import (
	"errors"
	"fmt"
	"strings"

	"github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"
)

var (
	categoryKey = ledger.Declare("obs.category", ledger.String,
		"The finding an observation names, a slug: the finding half of its dedup key, so two observations "+
			"of one event take different slugs (docs/feedback-learning.md). Written once, when the observation is "+
			"filed, and never cleared.")
	scopeKey = ledger.Declare("obs.scope", ledger.String,
		"Where an observation's point applies, repo:<rig>, agent:<role> or global. Written once, when the "+
			"observation is filed, and never cleared.")
	sourceKey = ledger.Declare("obs.source", ledger.String,
		"Who filed an observation: self, miner, operator, or check for a lesson scenario's check. Written once, "+
			"when the observation is filed, and never cleared.")
	directiveKey = ledger.Declare("obs.directive", ledger.String,
		"Whether an observation states a standing intent or one about a diff, standing or diff, a guess the "+
			"distiller judges again. Written once, when the observation is filed, and never cleared.")
	provenanceKey = ledger.Declare("obs.provenance", ledger.String,
		"The event an observation came from: the event half of its dedup key, which the distiller counts "+
			"distinct events by (docs/feedback-learning.md). Written once, when the observation is filed, and "+
			"never cleared.")
)

// Observation is one observation to file.
type Observation struct {
	// Title restates the point with its source ref, as "<restatement>
	// (<source ref>)". The filing puts "obs: " before it.
	Title string
	// Statement is the generalizable point, Quote what it was seen in, Norm
	// the proposed norm, explicitly non-binding, and Context, which may be
	// empty, what the work was doing.
	Statement, Quote, Norm, Context string
	// Category, Scope, Source, Directive and Provenance are its obs.* keys.
	Category, Scope, Source, Directive, Provenance string
}

// Find is the observation in l with provenance and category, the pair an
// observation is deduplicated on, "" when l holds none.
func Find(l *ledger.Ledger, provenance, category string) (string, error) {
	rows, err := l.Find(ledger.Matching(provenanceKey, provenance).WithClosed())
	if err != nil {
		return "", fmt.Errorf("the observations of %s did not read: %w", provenance, err)
	}
	for _, r := range rows {
		if c, ok, err := categoryKey.Get(r); err == nil && ok && c == category {
			return r.ID, nil
		}
	}
	return "", nil
}

// File files o in l, unless l holds an observation with its provenance and
// category, which it returns with filed false. The observation lands closed,
// with its role, its labels and its keys, in one create.
func File(l *ledger.Ledger, o Observation) (id string, filed bool, err error) {
	for name, v := range map[string]string{
		"title": o.Title, "statement": o.Statement, "category": o.Category, "scope": o.Scope,
		"source": o.Source, "directive": o.Directive, "provenance": o.Provenance,
	} {
		if strings.TrimSpace(v) == "" {
			return "", false, fmt.Errorf("the observation names no %s", name)
		}
	}
	if id, err := Find(l, o.Provenance, o.Category); err != nil || id != "" {
		return id, false, err
	}
	f := l.File("obs: "+o.Title, "task")
	f.Kind("observation")
	f.Label("learning")
	f.Description(o.body())
	categoryKey.Set(f, o.Category)
	scopeKey.Set(f, o.Scope)
	sourceKey.Set(f, o.Source)
	directiveKey.Set(f, o.Directive)
	provenanceKey.Set(f, o.Provenance)
	f.Closed("recorded", "no-op")
	id, err = l.Create(f)
	if err != nil {
		return "", false, fmt.Errorf("the observation %q did not file: %w", o.Title, err)
	}
	if id == "" {
		return "", false, errors.New("the observation's create named no bead")
	}
	return id, true, nil
}

// body is the observation's description, in the sections the contract names.
func (o Observation) body() string {
	var b strings.Builder
	b.WriteString("## Statement\n" + strings.TrimSpace(o.Statement) + "\n")
	if o.Quote != "" {
		b.WriteString("\n## Quote\n" + strings.TrimSpace(o.Quote) + "\n")
	}
	if o.Norm != "" {
		b.WriteString("\n## Proposed norm\n" + strings.TrimSpace(o.Norm) + "\n")
	}
	if o.Context != "" {
		b.WriteString("\n## Context\n" + strings.TrimSpace(o.Context) + "\n")
	}
	return b.String()
}
