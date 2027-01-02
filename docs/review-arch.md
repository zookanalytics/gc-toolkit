---
name: The arch check on gc-toolkit
description: Use when you run the arch check on a gc-toolkit change, or when you want to know what that check asks of new pack surface, of pack code that accommodates a behavior of Gas City, or of a new command's fit to its caller.
---

# The arch check on gc-toolkit

gc-toolkit is a pack for Gas City, and its foundation holds it to Gas City as
shipped ([foundation.md](foundation.md#boundaries)). The arch check's method
asks whether a change reimplements what a primitive already offers. On this rig
the primitives include Gas City's, and the divergence lens below is how new
surface is held to them. The pack's architecture docs describe the pack as it
is, divergence included, so a change can fit them and still rebuild what Gas
City ships. The lens holds new surface to Gas City's own documentation instead.
It holds a change that accommodates a behavior of Gas City to that behavior's
reason, tested in this city, and to the fix at its source. The check also reads
each command a change adds from [its caller's seat](#the-callers-seat), and
holds each power a change exercises to
[its rows in the authority map](#the-powers-a-change-exercises).

## Scope

**Mandate.** What the arch check adds on a gc-toolkit change: the divergence
lens, with when it applies, its checks and how they reach the verdict, what
counts as evidence of what Gas City ships and where the pack records its
warrants, the reading of each new command from its caller's seat, and the
reading of each power a change exercises against the authority map.

**Boundaries.** The arch check's method and its verdict are pack content, in
`skills/review-arch/SKILL.md`, and every rig's arch review applies them. The
rule and the tests that decide what belongs in the pack are
[foundation.md](foundation.md#boundaries). The warrants in force are
[warrants.md](warrants.md). What a gctk verb owes its caller is
[gctk-architecture.md](gctk-architecture.md#the-surface). When triage adds the
arch check on this rig is [review-triage.md](review-triage.md). Who may
exercise each power is [authority-map.md](authority-map.md).

## When the lens applies

The lens applies to a change that adds operational surface, or grows existing
surface with a new verb, mode or key, and to a change that touches a path or key
a warrant covers. Operational surface here is:

- a script anywhere in the pack, such as under `assets/scripts/`, `doctor/` or
  `tools/`;
- a service under `services/`, or a command in one;
- an order under `orders/`, or another scheduled job;
- a cluster of steps in a formula under `formulas/`;
- a metadata key, registered in `lifecycle/lifecycle.toml`;
- a bead kind, or a lifecycle state.

Prompts, skills, checklists, a formula's prose and work queries are not
operational surface, and neither are tests or the fixtures they use.

The lens also applies to a change that accommodates a behavior of Gas City,
whether or not the change adds surface: one that avoids one of Gas City's
routes, mirrors one of its skips or works around one of its faults. A call that
steps around Gas City's API is one, and so is an alarm that leaves out what one
of its orders skips.

## The checks

1. **The search came up empty, and the change shows it.** For each piece of new
   surface, the change names the Gas City primitive it looked for and says why
   none covers the need. It cites
   [evidence of what Gas City ships](#evidence-of-what-gas-city-ships). The
   pack's own pages about Gas City are not evidence. They are the pack's reading
   of Gas City, and they can carry the divergence this lens looks for, so where
   one names an upstream doc, read and cite that doc. The search is shown in the
   reviewed commits: in a warrant the change adds, in its spec, or in a commit
   message. A change that does not show it is a finding. So is a search Gas
   City's documentation refutes, and that finding names the primitive the
   change should compose instead.
2. **A pack noun carries a warrant.** A pack noun is a state or a mechanism the
   pack keeps in the platform's place, such as a wait, a hold or a claim. Its
   warrant is a dated record of the Gas City primitive it stands in for, the
   evidence that Gas City lacks it, and the trigger that retires it, in the form
   [an entry](warrants.md#an-entry) gives. The warrant lands in
   [warrants.md](warrants.md) in the same change. A new pack noun without one is
   a finding, and so is a trigger the change writes that does not take that
   form. Glue that runs a series of native calls as one call adds no noun, as
   long as it adds no semantics that Gas City's own mechanisms express, such as
   claim leases, assignment, continuation groups and waits.
   Formulas and orders need no warrant either. A new order or step cluster still
   shows the search, because Gas City may already ship the job or the loop it
   adds.
3. **A converter is a finding on sight.** A converter keeps a pack noun in step
   with one of Gas City's ([pack nouns and converters](#pack-nouns-and-converters)).
   It is a finding whatever else the change does well. It means Gas City now
   ships the primitive the pack noun stood in for, and the noun's retirement
   trigger fired with nobody acting on it. The fix is to move the pack noun onto
   Gas City's, or to drop it, and never to keep the two in step. Name both nouns
   and the Gas City primitive in the finding. A move too broad for this change is
   filed as its own bead, the way an aggravated pattern is, and the converter
   stays out of this change.
4. **A warrant the change touches is re-verified.** When the change touches a
   path or key a warrant covers, it re-verifies that warrant against Gas City's
   current documentation and records the new date, or retires the warrant when
   its trigger has fired. Check the re-verification against the cited
   documentation yourself. A touched warrant left unverified is a finding. So is
   a change that builds further on a noun whose trigger has fired: the move onto
   Gas City's primitive is the work, filed as its own bead when no bead carries
   it yet.
5. **An accommodation tests Gas City's reason and names the fix at the
   source.** A change that accommodates a behavior of Gas City shows the search
   of check 1 whether or not it adds surface, and its record holds the two
   things
   [AGENTS.md](../AGENTS.md#a-change-that-adds-operational-surface-or-accommodates-gas-city-shows-its-gas-city-search)
   adds for an accommodation: the measurement that tests the behavior's reason
   in this city, and, where the behavior is a fault or its reason does not hold
   here, the fix at the source with its size and the bead that carries it.
   Read the reason at the upstream source the record cites, and check that the
   measurement tests that reason and not something beside it. A skip whose
   reason is that nothing writes to a store, for example, is tested by
   counting the writes the store took. Look up the bead the record names. A
   record without the measurement is a finding, and so is one without the fix
   where a fix is owed, or a measurement that does not test the reason it
   cites. The finding names the behavior and the reason Gas City gives for
   it, read upstream.

On this rig a change fits the architecture only when it also passes the lens
wherever the lens applies. A change that fails one of its checks earns
`request-changes`, and each failed check is a finding of its own.

## Evidence of what Gas City ships

Gas City is the `gc` and `bd` binaries, and the packs Gas City bundles, such as
`core`. Evidence of what it ships is cited by page, or by symbol and file at a
named commit:

- Gas City's documentation at https://docs.gascity.com/, whose source is
  `docs/` in `gastownhall/gascity`, and the engineering docs under that repo's
  `engdocs/`. [gascity/README.md](gascity/README.md) indexes them.
- The packs Gas City bundles. `core` is under `internal/bootstrap/packs/` in
  the same repo. Its orders and formulas are the files in its `orders/` and
  `formulas/` directories. Its README describes the orders, but the README's
  table can lag the directory, so list the directory. `gastown` is published
  in `gastownhall/gascity-packs`.
- Gas City's source in `gastownhall/gascity`, at upstream `main`.
- bd's documentation and source in `gastownhall/beads`.

A local clone serves as well when it is read at upstream's `main`, for example:

```bash
git -C <clone> grep -n -i '<term>' <upstream main ref> -- docs engdocs internal/bootstrap/packs
```

These are not evidence of what Gas City ships:

- The pack's own pages about Gas City, in `docs/gascity/`. They state the pack's
  reading of Gas City. Cite the upstream page or source a page names instead.
- A fork of Gas City, or a `gc` built from one. A fork carries patches upstream
  does not, so a primitive found only in a fork is not one Gas City ships.

## Pack nouns and converters

Gas City's own nouns include beads and their dependency edges, gates, waits,
sessions, mail, convoys, molecules and orders.

A converter here is code that keeps a pack noun in step with one of those: a
sweep that files a pack bead for each gate or session, a poll that copies a
Gas City field into a pack metadata key, or a writer that sets a pack state each
time a Gas City state changes.

## Where warrants live

[warrants.md](warrants.md) records the warrants in force, the paths and keys
each one covers, and how an entry is kept true.
`tools/warrants-touched.sh --base origin/<base>`, run in the review's worktree,
lists the warrants a branch touches, the list its author saw at self-review. It
is built from the Covers lines, so check 4 still judges the diff against them.

## The caller's seat

The check reads each command, verb, flag or mode a change adds from the seat of
its caller, the agent or the code that calls it. It reads a command added to a
script the same way as one added to gctk.

A caller knows a command only as it is taught. Its teaching is the skill,
prompt, formula step or usage text where the caller meets the command. Read
that teaching, and list the other commands it teaches for what the caller means
to do, the native ones among them. Then answer two questions:

1. What must the caller know to choose it over those and to use it correctly?
   Answer from the teaching, not from what the command alone can do.
2. Could the command find that out itself?

The change earns `request-changes` when both of these hold:

- To choose or use the command correctly, the caller must know more than what
  it means to do, such as whether a bead's work is running or who holds it.
- The command could find that out itself.

The finding names what the caller must know, the choice it decides and how the
command could find it out. The design it asks for takes what the caller means
to do and finds out the rest. Its flags and modes carry only what the caller
alone knows ([gctk-architecture.md](gctk-architecture.md#the-surface)).

Read
[the rule that no verb parallels a native act](gctk-architecture.md#writes-stay-native-and-pack-logic-reacts)
from the same seat. A teaching may send a caller to a verb in some states of an
act and to the native call in the others. That caller chooses between the two
by the state, so the verb parallels the native call. A verb whose mechanism
differs from the native call's is a parallel all the same. The verb is a
parallel even when it could carry the act in every state.

The verdict body adds a line for each command, verb, flag or mode the change
adds:

```
Caller: <the command, verb, flag or mode>: <the other commands for the same act>; <what its caller must know to choose it over those and use it>; <what of that the command could find out itself, or none>
```

## The powers a change exercises

A power is an act that writes state or ends something, such as a close, an arm,
a hold label, a lifecycle write or a merge.
[authority-map.md](authority-map.md) gives each power its one holder, the
evidence its act needs and what that holder may never do. The check reads each
write the change makes, in its code and in the prose of a skill or step that
tells an agent to act, and each act the change asks another holder to make,
such as the edit a human gate asks a person for or the work a routed bead asks
an agent for. It finds the map's row for the power each write or act exercises,
by grepping the map for the key, label, command or file it uses, such as
`grep -n -F '<the file it edits>' docs/authority-map.md` for a gate that asks a
person to edit a file.

Each of these is a finding:

- a power the change exercises that no row names;
- a row whose holder cell leaves out a component the change makes perform the
  power, or still names one the change retires;
- an act the change sends to a holder other than the one its row names, such
  as an edit the change asks a person for through a human gate where the row
  gives the edit to an agent;
- a write the change makes that a May-never cell of its row forbids, or a case
  such a cell forbids that the code can reach and does not refuse.

The finding names the row, the cell and the write. A change that moves a power
on purpose amends the row in the same change, and the check then reads the
amended row against the design.
