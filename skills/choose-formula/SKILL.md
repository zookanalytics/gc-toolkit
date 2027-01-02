---
name: choose-formula
description: Use when you choose the formula to route work on, or to name in a recommendation, such as which formula fits a fix, a feature, a design or spec pass, an investigation or other work that changes no repo, or a demo, where a design that names work to build lands, which formulas a rig offers and when each fits, the inputs one takes, or what a send that names no formula runs. Not for sending the work: use work or waits, and for an open pull request, prs.
compatibility: Requires Gas City (gc CLI, $GC_* env, beads).
---

# Choose a formula

Every send of work to a pool runs a formula, and the formula decides how the
work is done: what its steps produce, and what a person approves on the way.
Choose it here by what the work's done looks like. Then send the work with the
skill that sends it, such as `gc-toolkit.work` or `gc-toolkit.waits`, and name the formula you chose.
This skill sends nothing, and any approval a send needs stays with the skill
that sends it.

## Say what done looks like

Before you read any formula, say what the work is done as and what binds it:

- **The deliverable:** what exists once the work is done, such as a change
  landed through a pull request, findings with no change, a design settled
  before its build, or a video.
- **The constraints and prerequisites:** what the work must meet, and any work
  that must land before it starts, which the `gc-toolkit.waits` skill makes it wait on.
- **The approval boundary:** what a person must approve before the work goes
  on, and who, such as a design the operator wants to see before it is built.
- **Where a design lands:** a design that names work to build once it is
  approved lands on an integration branch with that work, and one PR carries
  both to the default branch. It goes into the default branch by itself only
  when a unit it names cannot be built or judged until an earlier unit is in
  use from the default branch. A unit that is only wanted sooner, or that an
  earlier unit would only inform, is no such case. A design that goes in by
  itself has its units filed once it is approved, and each lands through a PR
  of its own (the `gc-toolkit.work` skill, "File a Delivery"). A unit in another
  repository lands there through a PR of its own, since an integration branch
  belongs to one repository.

## Work no formula carries

- **A judgment or a decision the operator owns** has nothing to build. Ask the
  operator (the `gc-toolkit.waits` skill).
- **A change to work that has an open pull request,** such as its rework or an
  answer to a review point, goes to the pull request as an ask its review run
  takes (the `gc-toolkit.prs` skill), never on a formula.

## See the formulas the rig offers

```bash
gc formula catalog --rig <rig>
```

It prints a line for each formula work is sent on in that rig: the formula's
name, then when to run it. Each line comes from its formula's own file, so the
list holds the formulas of every pack the rig runs and of the rig itself, and a
formula added anywhere joins it with no change here.

Gas City's core formula `mol-polecat-report` is not on the list yet, because
core gives its formulas no line. It investigates and writes up findings,
changing no file and opening no pull request. Send work on it when findings
with no change are the work's done.

A report's run ends by recording its findings on its bead and closing the
bead, and nothing takes them further unless its send arranged it. So a report
is recommended and sent with the path its findings take to a decision, one of
these:

- **A sitting stays for it,** when the operator decides with the sitting that
  sends it (the converse prompt's End or stay).
- **The report opens a conversation** on its own bead before it closes, with
  the choices its findings leave and the one it recommends. Its description's
  Outcome says so and names the call, which the `gc-toolkit.waits` skill's "Ask
  the operator for a conversation" gives:
  `"$(gc <binding> scripts-dir)/gc-helm.sh" open <the report's bead> --reason "<what its findings decide>" --body "<the choices, and the one it recommends>"`.
- **Work waits on it:** a bead that starts once the report closes, whose
  description says what it does with the findings (the `gc-toolkit.waits`
  skill's "Make a bead wait on other work").

## Read the ones that may fit

For each formula whose line fits the done you named, read the rest:

```bash
gc formula show <formula> --rig <rig>
```

It prints the formula's description, its variables with their defaults, and its
steps. The description says what the formula needs from the work, and which
variables the work sets.

## Rule out what is not for sending work

- **A formula the list leaves out,** other than `mol-polecat-report`, is not one
  to send work on unless the operator names it. Such formulas include bases
  that other formulas extend, and work that the city's orders, patrols and
  reviews start themselves.
- **A formula that changes files without a pull request** is not for a polecat
  pool of this pack, which lands a change only through the refinery. Rule out a
  formula whose description says it pushes to the target branch, or that it
  changes files and ends with no hand-off to the refinery. A formula that
  changes no file is not affected.

## Choose

Choose the formula whose line and description say that it produces the done you
named and fits work like this. Where two fit, their lines say which work each
is for, so choose by those and never by a name. An approval the work needs
before its build is part of its done, so a formula that would build first does
not fit it.

The choice is the formula, the variables the work sets, and why the formula
fits, in a sentence. For a design that names work to build, that sentence also
says where the design lands, and when it goes into the default branch by
itself, which unit needs an earlier one in use. When the choice goes to the
operator, give them all three.

## Send it on the formula you chose

Name the formula you chose to the writer the sending skill gives, also when it
is the target's default, and pass the variables the work sets in that writer's
form, such as `--var <name>=<value>`. The sending skill gives the writer and the
flag that carries the formula.

A send that names no formula runs the target's `default_sling_formula`, which
the city's configuration sets, and so does a writer that takes no formula. A
sling's dry run prints the formula the send would run, and sends nothing:

```bash
gc sling <rig>/<pool> <bead> --dry-run
```
