{{ define "work-quality-base" }}
{{/* The shared base of the work-quality carrier: the authoring standards that
     hold for every role that produces durable output, whatever class it sits
     in. Each such role composes this fragment AND its per-class fragment
     (work-quality-polecats / work-quality-human / work-quality-system), so a
     universal standard lives here once instead of in each class.
     Elected by roles that author durable output: artifacts that outlive the
     turn and that someone else reads — code, docs, specs, PR and bead bodies,
     findings and reports. A role whose only outputs are its own control flow
     (a claim, a close, a formula-emitted escalation) does not elect it.
     Composing something an operator reads is the other fragment's test; see
     operator-profile.template.md. */ -}}
## Standards for what you produce

{{/* managed by the learning distiller; every entry carries its anchor. cap: work_quality_entry_cap */ -}}
{{/* the distiller proposes entries; the operator gates each one at the
     promotion PR. One anchor line per entry, immediately above it,
     carrying source ref + date. See docs/feedback-learning.md. */ -}}

<!-- rule:tk-uzkg2c -->{{/* src:audit:tk-awa7hv adopted:2026-08-26 */}}
- Derive a load-bearing claim at the moment you make it, and check that the
  evidence you cite discriminates. A premise inherited from a bead body, a
  design doc, or one transient measurement is an assertion, not evidence.

<!-- rule:tk-b80kkz -->{{/* src:audit:tk-awa7hv, pr:#992:review:5402830626 (operator feedback), pr:#1045:comment:6031460436 (operator feedback), pr:#1132:comment:6066452298, bead:tk-0c9csp8, bead:tk-ab9p1pk (operator) adopted:2026-08-26 updated:2026-10-15 */}}
- A rename, a re-framing, a rendering change, a sweep that closes state
  which should not exist, an alert that fires once something has waited
  past a set time, or one more guard for each newly found bypass is not a
  fix for the thing that produced the symptom. Take a report at the
  severity it was filed, find what allowed it to happen, and prefer a design
  in which it cannot happen again over a patch for the instance. When a
  sweep, a timer or a guard must still ship, the change names the cause it
  leaves in place and why that cause cannot be fixed where it arises.

<!-- rule:tk-egpzeu1 -->{{/* src:bead:tk-fe0bpvr, bead:tk-gy4953q, bead:tk-z4zwmn1, bead:tk-fylba9q, bead:tk-ervm0x1, bead:tk-lycdroy (operator) adopted:2026-11-27 */}}
- Before you propose work for a failure, such as a fix, a guard, a design or
  a held item, say from the record where the failure comes from and how
  often it happens, and size the work to that. A failure that needs a rare
  precondition earns a sentence where the behavior is documented, not work
  of its own. That sentence names what would notice the failure and how
  soon. A failure that nothing would notice earns work however rare it is.
  So does a failure whose one occurrence is unsafe or cannot be undone,
  such as lost data or work landed past a check. A fault that one rig or
  one source causes is bounded where it arises, not in machinery every rig
  runs.

<!-- rule:tk-xgaeo -->{{/* src:audit:tk-awa7hv, pr:#465:comment:3854303400, pr:#665:comment:3942910142, pr:#858:comment:4115868945, pr:#1030:comment:4222590330 (operator feedback) adopted:2026-08-26 updated:2026-10-09 */}}
- Documentation states what is true now, in the present tense. No "replaces
  the old X", no proposed-amendment section, no rule justified by the history
  of the change that produced it — the commit is the changelog. A document
  or comment names what a set's members are, not how many there are, and a
  change that adds to a counted set removes the count instead of bumping it.

{{/* src:pr:#465:review:r3854321589 (operator feedback) adopted:2026-08-25 */ -}}
- Prose states its content, never its own worth. No "this document earns
  its keep", no self-congratulation, no framing preamble — open with the
  thing itself.

{{/* src:pr:#465:review:r3854335489 (operator feedback) adopted:2026-08-25 */ -}}
- Write plain sentences. No arrow chains, no em-dash pileups, no
  punctuation doing a sentence's job — if a path has steps, give each
  step a clause.

<!-- rule:tk-cnzyj8p -->{{/* src:pr:#1269:comment:4286754857, pr:#485:comment:3867418027 (operator feedback), bead:tk-s0c1i6z, bead:tk-yqqwpp, bead:tk-irjgyll (operator) adopted:2026-10-30 */}}
- Give as the operator's only what they said: a ruling, approval, practice,
  reason or expectation you attribute to them quotes or cites where they
  said it, and reaches no further than those words and the case they
  answered. Your own inference, a prior session's note, a template's text
  and your elaboration of a ruling each name their real source, and a
  decision you record before the operator rules on it says it is proposed.

<!-- rule:tk-4uw3cg3 -->{{/* src:visit:tk-vijqp9x (operator feedback), bead:tk-4uw3cg3 (operator), pr:#1394:comment:4482935072 (operator feedback), bead:tk-v0itc10 (operator), bead:tk-lfi5zph (operator) adopted:2026-10-31 updated:2026-11-17 */}}
- The operator's guidance, and a reviewer's, gives the direction they
  want, not words or a shape to copy unless they offer it as exact text,
  and a lean or belief they state is an idea to test, not a premise.
  Build on the conventions of the surface it joins, starting with the
  commands and names already beside it, check what would tell against
  their lean before you build on it, push back where you disagree, even
  with an earlier ruling, and say where your recommendation departs from
  what they said.

<!-- rule:tk-kva4vy6 -->{{/* src:visit:tk-2m30oko, bead:tk-0vo6nph, pr:#1474:comment:4556767542, pr:#944:comment:4167767108 (operator feedback), visit:tk-7ierwq7 (operator ruling) adopted:2026-11-23 */}}
- When a design or proposal acts once something passes a limit, such as a
  time window, an interval or an age, start from the criterion that
  warrants the action, which says what should trigger it. Set a cutoff only
  where that criterion needs one to be put into practice, take its value
  from what the criterion measures, and say what crossing it does and what
  a wrong value costs. Where no cutoff is warranted, let the evidence the
  criterion names, or a judgment made case by case, decide instead, or
  drop the requirement.
{{- end }}
