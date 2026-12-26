// Package review is gctk's review domain (docs/gctk-architecture.md, "The
// surface"): the check index, which says which checks gate a change at a
// commit with the rig's index laid over the pack's, and the rig's guidance for
// each; and a review run's pass rule, its result and its asks
// (specs/tk-1tfzr71.108/design.md, sections 1 and 8).
//
// A review run is a workflow root whose pr_bead var names the bead that owns a
// PR, attached to that bead (Judges). Its steps write what they judged as their outputs, in the shapes
// run.go declares, and the domain reads only the store to judge them: Passed
// is the loop's check, Record writes the run's one result on the bead that
// owns the PR, review_results, which the domain owns and the pr evaluator reads
// through Results, and FileAsk files the asks the run works, whose checks the
// domain's review_checks names.
package review
