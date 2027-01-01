package waits

import "github.com/zookanalytics/gc-toolkit/services/gctk/internal/ledger"

// The keys the bead read reads that no domain owns: the runtime writes the run
// link's, and shell writes the rest, so each is declared read-only here and its
// definition stays in lifecycle/lifecycle.toml. The change that moves a shell
// writer into a domain takes its key's declaration over. branch,
// merge_result and rejection_reason are the pr domain's record's, read through
// its reading faces.

// The run link Gas City keeps, which assets/scripts/run-lib.sh defines and
// run.go copies under its fixture test. The runtime writes each at the pour
// (lifecycle/lifecycle.toml, [metadata.runtime_owned]).
var (
	inputConvoyKey = ledger.ReadOnly("gc.input_convoy_id", ledger.String,
		"The input convoy a graph.v2 workflow root was poured over. The convoy tracks the bead the run works, "+
			"and the bead a live run works is in flight once the run has passed load-context. A root without it "+
			"works the bead its gc.var.issue names.")
	issueVarKey = ledger.ReadOnly("gc.var.issue", ledger.String,
		"The bead a classic molecule's issue variable names, which a root that names no input convoy works. "+
			"A root whose input convoy tracks another bead works none.")
	kindKey = ledger.ReadOnly("gc.kind", ledger.String,
		"The runtime's kind of a bead. A root reading workflow is a run's root.")
	formulaContractKey = ledger.ReadOnly("gc.formula_contract", ledger.String,
		"The formula contract a root was poured under. A root reading graph.v2 is a run's root.")
	rootBeadKey = ledger.ReadOnly("gc.root_bead_id", ledger.String,
		"The workflow root a step was poured under. A caller is part of the run its session's current claim names.")
	formulaNameKey = ledger.ReadOnly("gc.formula_name", ledger.String,
		"The run link reports a run's formula as its root's, which names the run where a reader is told of it.")
	stepRefKey = ledger.ReadOnly("gc.step_ref", ledger.String,
		"The formula step a step bead carries out, as <formula>.<step>. A live run with an open step whose "+
			"ref ends in .load-context has not passed load-context.")
)

// The marks a formula gives a step in that step's metadata table, which the
// pour copies onto the step's bead, so a run says what it is by its own steps
// and a reader names no formula (lifecycle/lifecycle.toml, [metadata.work_gate],
// [metadata.first_reaction] and [metadata.validating_closer]).
var (
	workGateKey = ledger.ReadOnly("work_gate", ledger.String,
		"A step reading true runs the work gate, which ends its run on a bead that still waits. A live run with "+
			"such a step takes a wait on its bead, and one still at load-context with such a step open is held by "+
			"a park on the bead or an ancestor. A run with no such step goes on past both.")
	firstReactionKey = ledger.ReadOnly("first_reaction", ledger.String,
		"A step reading true makes its run a first reaction, which reads its bead once and disposes it, and works "+
			"none of it. Such a live run puts no bead in flight and is no dispatch, so a wait, a hold for placement "+
			"and a placement go on as on a bead no run works, and gctk reaction counts it as a reaction already "+
			"running.")
	closerKey = ledger.ReadOnly("validating_closer", ledger.String,
		"A step reading true makes its run a validating closer, which checks its bead once the work the bead "+
			"waited on has landed, and closes it or asks a person, so it starts no work on the bead. A wait's "+
			"retry of a start takes no such run's formula, and an arm whose formula declares the mark is a check, "+
			"which gctk bead hold-for-placement and gctk bead place leave in place.")
)
