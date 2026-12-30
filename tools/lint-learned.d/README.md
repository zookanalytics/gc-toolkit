# lint-learned.d — pack hygiene, not the learning system

These detectors are ordinary pack hygiene: a hardened rule has graduated OUT
of prompts INTO tooling. The learning system's prose surfaces are the operator
profile, for how a role addresses a person; the work-quality fragments — a
shared base and one per role class — for the artifacts a role produces; and the
per-role conventions fragments (docs/feedback-learning.md).

One detector per hardened rule. Each executable here is the executable form
of a single learned convention that graduated out of prose, or of a rule set by
a tool the pack calls, such as the store flags `gc bd` refuses — run by
`tools/lint-learned.sh` over every tracked file, exit 0 clean / 1 findings
(`<file>:<line>: <message>` lines) / 2 when it cannot scan a file. See
`specs/2026-08-learning-system/implementation-design.md` §8.

A file the detector cannot read, or one a tool call fails on, is a file it
cannot scan, so the detector says so and exits 2. The runner tells a broken
detector from a clean one only by its exit status, and a failure that prints
nothing and exits 0 would pass the unscanned file as clean.
`tools/lint-learned.d.test.sh` holds every executable here to this by failing,
in turn, each tool call a detector makes on its contract fixtures. Those
fixtures must hold a violation of every detector's rule, so a new detector adds
one.

## The admission test

A detector may state an invariant and nothing else: **every finding it can
produce is a defect, never a judgment call.** A rule that is only mostly true
produces findings a reasonable author will decline, and declined findings
either train people to ignore the runner or pile into a backlog nobody
clears. Either way the gate stops meaning anything.

Two questions settle a candidate before it is written:

- Is there a context where the flagged shape is correct? If there is, the
  rule is guidance, not an invariant.
- Does the candidate need exemption categories to be tolerable? A rule that
  must carve out cases to avoid being wrong is admitting it is not one.

Skipping the *documentation* of a hazard is different and is allowed: a
detector ignores its own directory and the specs describing the bug it hunts,
because that text states the rule rather than breaks it.

Guidance that fails the test is still real guidance. It belongs in the prose
that instructs agents — the operator profile, the work-quality fragments, and
the learned-conventions fragments — where an author reads it with the case in
front of them.

The test is also why the runner reads the whole tree rather than a diff.
Scoping to changed files cannot make the codebase satisfy an invariant; it
only picks who gets told, and it turns every honest report that the rule does
not hold into a backlog item. A finding anywhere is a finding.

## Landing and retiring

A detector lands via a `prompt-update: harden` PR that deletes the
corresponding prose bullet AND its anchor from the fragment that carries it
**in the same diff** — the rule is never stated twice and the fragment
shrinks as rules harden. The pattern bead waits on that harden, and once it
lands the distiller closes the pattern as resolved with a reason that names the
detector that replaced the rule, so provenance lives on the bead and the harden
PR, not in the fragment. A violation the detector lets through is the pattern
recurring, and the distiller reopens it.

A detector of a rule a tool sets has no prose bullet to delete. It lands with
the change that makes the tree meet the rule, and its header names where the
tool states it.

Detectors retire the same way prose rules do: a challenge that finds the rule
no longer earns its keep produces a PR deleting the detector. A detector that
fails the admission test retires on that ground alone, and the same PR puts
its content back into prose if the prose does not already carry it.

Non-executables here (this README) are data, not detectors.
