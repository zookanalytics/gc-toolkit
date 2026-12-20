---
name: work
description: Use when you carry out a decision about work, such as filing it as a task or an epic in the right rig under the right parent, writing the description a new bead carries, routing or slinging it to a pool on a formula, assigning it to a named agent, taking a recommended formula, stopping or redirecting it once dispatched, bringing a branch current with its upstream, or closing a bead that needs no work or duplicates another. Not for doing the work yourself. To make work wait first, use waits; for work that is already a pull request, use prs.
compatibility: Requires Gas City (gc CLI, $GC_* env, beads).
---

# Work: file it, send it, stop it, or close it

Use this skill to file new work, send a bead to a pool or a named agent, stand
up an integration effort, take a recommended formula, choose a formula, stop or
redirect work already sent, or close a bead that needs no work. The pool or
agent you send a bead to does the work.

Commands call the gc-toolkit pack's scripts as
`"$(gc <binding> scripts-dir)/<script>"`, and only that way. The call looks up
the pack gc loaded inside the command, so it runs no checkout's copy and needs
nothing an earlier call set. `<binding>` is the name the city imports the pack
under, which gc puts in front of this skill's name: `gc-toolkit` in
`gc-toolkit.work`. `gc skill list` prints it in this skill's FROM column. A
script's `--help` lists its flags.

## File new work

File a bead for the work. Its description tells whoever does the work the need
it answers, what the record shows about it, and what binds the work. How to
meet the need is theirs to choose, so the description carries no design of
yours:

```bash
gc bd create "<the need, in one line>" -t task -d "<the description, on the template below>" --json
```

Fill in each part of the template. A part can be one line, and a part the
record does not answer says unknown or none. Never invent a requirement to fill
a part:

```text
Need: <the problem someone met, or the capability someone wants, as they meet it>
Who: <who meets it or would use it, and where they meet it>
Evidence: <what was seen, where and when, with links, bead ids or paths, and what was tried and what it found>
Outcome: <what must be true for them once the work is done, each with the words or the evidence that shows it is needed>
Constraints: <each requirement or approved design the work must meet, with whose it is and where it was stated>
Open: <each question the record leaves, and each outcome or constraint you inferred, marked as yours>
```

- **An outcome is what they could observe once the work is done, not how it
  gets there.** An end state you propose, such as a step that happens by itself
  or leaves nothing for anyone to run, chooses a mechanism, so it goes under
  Open as yours. A measure, such as a count or a time limit, belongs to an
  outcome only when the evidence shows it is needed.
- **Constraints hold only what has authority over the work:** a requirement the
  operator stated, in their words and where they said them; a design they
  explicitly approved, as they approved it and where; a safety or permission
  rule; a limit of the platform or of a system outside the repository; and a
  rule of the repository's architecture or its standing instructions, such as
  an AGENTS.md, unless the need is about that rule. A go on an agent's
  recommendation binds its direction, not each detail the agent wrote into it.
  A convention or a code comment records an earlier choice: name it under
  Evidence, and the work may change it within its scope.
- **Keep every fact, and leave the design out.** A fact stays when it names a
  mechanism, such as an error, what a command printed or an attempt that
  failed, and so does an idea the operator offered, in their words, under
  Evidence. A mechanism, a file to change, a command, a test or a list of
  alternatives that no constraint requires is for the worker to choose.

Add `--parent <epic>` when an epic applies, and `--labels hold:mayor` when the
bead may not be sent yet (below). A bead that already exists is held with:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" bead hold-for-placement <id> --reason "<why it waits for placement>"
```

Filing starts nothing: afterwards, send the bead, make it wait (the waits
skill), or leave it for the operator to place.

- **File it in the store of the pool that will work it.** A pool reads only its
  own rig's store, so a city-scoped session names the rig:
  `gc bd --rig <rig> create`.
- **A dependency goes beside the bead it came from, never under it.** A
  dependency is work the bead it came from waits on, and it is the default. bd
  refuses a `blocks` edge from a parent to its own descendant, so a child could
  never block the bead it came from. Leave work already filed under the bead it
  came from where it is.
- **Work that genuinely decomposes an epic is a member of that epic.** File it
  with `--parent <that epic>`, even when the epic is the bead it came from. Add
  no `blocks` edge that makes the epic wait on it: an epic already waits on its
  members.
- **Give it a parent only when one applies.** A parent makes the bead a member
  of its epic: parking the epic (`gctk bead park`) holds the bead too, and the
  bead follows the epic's priority. The parent of the bead it came from applies
  only when the new work serves the same epic. Find it with
  `"$(gc <binding> scripts-dir)/converse-parent.sh" <bead>`.
  This prints that parent, or the nearest open bead above it once that parent
  has closed, or an empty line when none is open. Never file under a closed
  parent: work there follows no priority, and the board shows it under no open
  bead. A non-zero exit means a bead on the way could not be read, not that
  there is no parent. When no epic applies, give the bead no parent.
- **Under an epic, file it in the open Delivery whose aim covers it.** A
  Delivery is a child epic that lands a bounded step toward its epic's
  hypothesis, and its description opens with an `Aim:` line (`docs/epics.md`).
  Before filing under an epic, list its open Deliveries and read each aim:
  `gc bd list --parent <epic> -t epic --limit 0 --json`. A list that errors is
  not an empty answer. File work an open Delivery's aim covers under that
  Delivery, and other work under the epic itself, where the epic's next
  checkpoint gathers it into a Delivery or leaves it. Check a Delivery that
  `converse-parent.sh` prints the same way: when its aim does not cover the
  work, file under its epic. A Delivery whose Stories, the beads under it, have
  all closed has landed. It stays open until its checkpoint, and until then
  takes only work its aim covers, such as a follow-up that finishes one of its
  Stories.
- **Send it now only when it is one of these:** a member of an epic, work that
  finishes an open PR and carries `anchor_bead`, a failure on the default
  branch, or work the operator routed in a sitting (a converse session with the
  operator), by hand or by Accept. A failure on the default branch is one you
  saw fail at its head, whether a check there shows it or you ran it there
  yourself, and one call files its tracker armed to be sent (below). Other
  critical work runs now only when the operator routes it. File any other bead
  with Gas City's `hold:mayor` label in its create and no route or arm: the
  operator decides where it goes. `gc beads list --label hold:mayor` lists each
  bead filed so that still waits, in every rig.
- **A failure on the default branch is filed as its tracker, and never held.**
  `gctk failure file` files one tracker per failure, with no hold, armed in its
  create to go to its rig's polecat pool, so the failure goes to be fixed.
  Derive the failure's key, then file it, with the block below, in a checkout
  of the rig or with `GC_RIG=<rig>` in front of each call.

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
KEY=$("$GCTK" failure key --test "<the failing test function>")
"$GCTK" failure file "$KEY" --summary "<a few words>" --message "<where it failed: the branch and commit, the check or the command that ran, and its raw output>"
```

`key --target <repo-relative path>` keys a failure with no test function, such
as a suite file, a package or a build target, and `key --lint <linter>` keys a
lint finding. When a bead already tracks the key, `file` files nothing and
prints that bead's id: add what you saw to it with
`gc bd comment <that id> "<what you saw, and where>"`. For a lint failure, name
each file it flags by its repo-relative path.

### File a Delivery

A Delivery is filed only by the decision that aims it, and that decision is the
operator's:

- a review's continue or shift ruling that aims it, whether it is the epic's
  first Delivery or the next one after an Epic Checkpoint;
- the approval of a design whose units deliver it, after which the units are
  filed as its Stories.

A product area, a theme or a wish to find work on the board files none. List
the epic's open Deliveries first, and file a new one only once the list has
succeeded and no open Delivery's aim already covers the work. Start its title
with `Delivery: `, and open its description with the `Aim:` and `Done when:`
lines. Send it to no pool: its Stories are the work.

```bash
gc bd list --parent <epic> -t epic --limit 0 --json
gc bd create "Delivery: <what it lands>" -t epic --parent <epic> \
  -d "Aim: <the portion of the epic's hypothesis its landing tests>
Done when: <what lands>" --json
```

An epic is filed with its contract (`docs/epics.md`, "The contract an epic
carries"), each field in its own key, through the writer below. The one field
it cannot go without is its hypothesis: one sentence that says for whom, what
changes and the signal that shows it worked. A rough sentence that sets the
general direction is enough. When the operator has stated none, write one
yourself and file at once, without asking first, with the handle and the
boundaries too when you can. Write each field from the outcome the epic seeks,
even when you file the epic from inside a design for its work, so that it would
still read true if a different design landed. Each closure check tests that
outcome, and no field names a mechanism of the design, such as its judge, its
schedule, the limits it sets or the records it keeps. The boundaries name the
work that someone who reads the hypothesis could mistake for the epic's own,
found from the hypothesis rather than from a list of the other epics
(`docs/epics.md`, "Belongs and Boundaries"). Wherever you report the filing,
quote each field you wrote and call it your proposal. A Delivery
carries an `Aim:` line instead, as above. An area that is only ever improvable
has no hypothesis to answer, so it is not an epic. A bounded push on such an
area is an epic: its hypothesis says that clearing a named standing set leads
to an outcome (`docs/epics.md`, "Epics are mortal").

The writer refuses an epic whose parent is not an epic when it has no
hypothesis, and files nothing. It prints the new epic's id:

```bash
"$(gc <binding> scripts-dir)/epic.sh" create "<title>" \
  --hypothesis "<for whom, what changes, and the signal that shows it worked>" \
  --handle "<three to five words>" \
  --boundaries "<the axis it is cut on, and the work a reader could mistake for its own, with where that lives>" \
  -d "<what the epic is about>"
```

`--closure-condition` and `--indicators` record the rest of the contract, and
`--parent` and `--rig` place the epic as they place any bead. Once the create
has printed the epic's id, record on the epic whose words each field is:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" bead note <epic> "Filed $(date -u +%Y-%m-%d) by <you>. Proposed by <you>: <each field you wrote>. Stated by the operator: <each field they stated, and where they stated it, or none>."
```

Work the epic plainly owns goes on under it meanwhile, and the epic's next
review judges your proposals.

After the filing, a field's key takes only words the operator stated or
approved, with a note that says where they said it. This records the
hypothesis, and `epic_handle`, `epic_boundaries`, `epic_closure_condition` and
`epic_indicators` go the same way:

```bash
gc bd update <epic> --set-metadata epic_hypothesis="<the operator's words>" \
  --append-notes "Stated by the operator in <where they said it>: the hypothesis."
```

A change you would make yourself is a proposal for the epic's next review:
leave the keys as they are, and record the change with its evidence:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" bead note <epic> "Proposed by <you>, $(date -u +%Y-%m-%d): <the change, quoted>. Evidence: <what you read or ran>."
```

When work you must do depends on the operator's answer, file a human gate on
that work under the key `epic-review.<epic>`, whose message names the epic and
quotes the change with its evidence, and arm the work behind it, as the `waits`
skill waits on a person. When nothing waits on the answer but what you found
contradicts the contract, open a conversation on the epic whose body quotes the
change and its evidence (the `waits` skill, "Ask the operator for a
conversation").

## Send a bead to a pool on a formula

Choose the formula (below), then sling the bead to the pool:

```bash
gc sling <rig>/<pool> <bead> --on <formula>
```

With no `--on`, the sling runs the pool's `default_sling_formula`, which for a
polecat pool is `mol-polecat-work`.

- **A held bead is placed, never slung.** A bead carrying `hold:mayor` waits
  for the operator's placement, and a sling reads no hold, so it would start
  the work with the label left on and the bead still in the queue. Carry out
  the operator's placement with `gctk bead place`. It sets the parent, settles
  the priority, slings the bead to its rig's polecat pool, or arms it while a
  park or a blocker holds it, and then lifts the hold. A placement under a
  parent names it with `--under`. The parent is the epic, or the epic's open
  Delivery whose aim covers the bead. A placement on its own takes
  `--standalone`, which sets no parent. It is for an emergency that cannot wait
  for an epic. It is also for work the operator names to run on its own.
  `--route <rig>/<pool>` and `--on <formula>` send it elsewhere, and
  `--shift <±n>` ranks it against its parent. Running it again after a failure
  finishes the placement without a second run:
```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
GCTK_SCRIPTS_DIR="$(gc <binding> scripts-dir)" "$GCTK" bead place <bead> --under <parent>
```
- **One dispatch, never two.** A sling starts a workflow on the bead and sets
  `gc.execution_routed_to` on it. A pool takes work only that way. Never send a
  pool the bead itself, with `--no-formula` or a `gc.routed_to` written by
  hand. A bare route is how a named agent takes its work, as Send a bead to a
  named agent says. A bead set to start by itself once its wait lands (the
  waits skill) is sent then. Send it one way, and stop a bead set to start by
  itself (`gctk bead disarm`, the waits skill) before you send it another. Any
  two start two workers on one branch.
- **Release its wait first.** On `mol-polecat-work` and
  `mol-polecat-research-first`, a worker's first step starts nothing that still
  waits. It re-arms a bead with an open blocker to be sent again when the
  blocker closes, and it ends the run on a bead that carries a `merge_result` as
  finished. Release the wait (the waits skill), then send. `mol-design-convoy`'s
  first step does not check, so never sling it onto a subject that still waits:
  have the subject start by itself on it instead, with
  `--then start --on mol-design-convoy` (the waits skill). That start carries
  no var, so the run it starts takes the formula's defaults.

### In a sitting, decide which bead is the work

Sign off by the case that fits (the converse-settle step):

- **The subject is the work.** Sign off with `--ruled yes --no-wait`, then send
  the subject: `gc sling <rig>/<pool> <subject> --on <formula>`. When the
  formula is the one the subject recommends, add `--accept` to the same sign-off
  and send nothing yourself (Take a recommendation, below).
- **A new bead is the work, and the subject waits for it.** File the work, send
  it, and sign off with `--ruled yes --waiting-on <the work> --close-brief "<…>"`.
  The sign-off arms the subject's validating closer, which checks the brief
  once the work lands and closes the subject or asks the operator.
- **New work decomposes an epic subject.** File it as the subject's member,
  with `--parent <subject>`, send it, and sign off with `--ruled yes --no-wait`.
  Leave it out of `--waiting-on`, which names a dependency only: the epic
  already waits on its members, and bd refuses a `blocks` edge from a parent to
  its own descendant. When the sitting also sent a dependency, name that one
  with `--waiting-on` in place of `--no-wait`.

## Send a bead to a named agent

The mechanik, witness, refinery and keeper are named agents. Address
one by the qualified name `gc agent list` prints, in the form it finds its work
by (`docs/deferred-dispatch.md`). A bead is ready when bd reports it so, which
this answers:
`gc bd --rig <rig> ready --brief --json --limit 0 | jq -e --arg b <bead> 'any(.[]; .id == $b)'`.

- **The mechanik claims through its hook**, so hand the bead over with Gas
  City's route. A route alone gives a running agent no turn, so nudge the
  agent too when the bead is ready:

  ```bash
  gc sling <qualified-name> <bead> --no-formula --no-convoy \
    && gc session nudge <qualified-name> "<bead> is routed to you and ready"
  ```

  A bead that still waits on a blocker takes the route alone, and Gas City
  nudges the agent when the blocker closes.
- **The refinery and the keeper list the beads assigned to them**, which a
  route never reaches, so assign the bead, and nudge the agent when the bead
  is ready:

  ```bash
  gc bd update <bead> --assignee <qualified-name> \
    && gc session nudge <qualified-name> "<bead> is assigned to you and ready"
  ```

  A bead that still waits takes the assignee alone, and Gas City nudges the
  agent when its blocker closes. The refinery takes an integration effort's
  landing bead, which `integration-effort.md` files, and a request to bring a
  branch current (Bring a branch current, below).
- **The witness** takes no bead. Send what it must act on as mail, with
  `--notify`:

  ```bash
  gc mail send <qualified-name> --notify -s "<what it must do>" -m "<the bead, and what to do about it>"
  ```

## Stand up an integration effort

Stand one up when several beads must reach the default branch as one PR the
operator reviews. A lone bead needs none: slung to a pool, it opens its own PR.

The procedure is the recipe in `integration-effort.md`, beside this file, which
the mechanik runs. It also covers adding a bead to an existing effort. The
recipe pushes the effort's branch, and a converse sitting pushes only the
branch of a change the operator rules it make, through Work's hand-off, so a
sitting does not run it. A sitting sends the effort this way instead:

- When the subject's recommendation is `mol-design-convoy`, the sign-off's
  `--accept` takes it (Take a recommendation, below), and that formula's run
  cuts the branch.
- Any other effort goes to the mechanik. File a bead in the effort's rig on the
  template in File new work, above, with the effort's beads under its Evidence:
  `gc bd --rig <rig> create "<title>" -t task -d "<description>" --json`. Then
  send it to the mechanik (Send a bead to a named agent, above).

## Bring a branch current

Bring a branch current only when something needs it current:

- Work the branch builds on has landed upstream.
- An approved PR conflicts with its target.

One command brings any branch current with its upstream, a PR's branch or an
integration effort's, by merging the upstream in. Name the bead whose branch it
is, such as the bead that owns the PR or the effort's landing bead. Run the
command in a checkout of the rig, such as your worktree or your home:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" branch bring-current <the bead> [--waiting-on <the work that must land first>]
```

It hands the branch to the agent that works it, and prints the ask or the
request that carries it:

- When the branch carries an open PR, the PR's review run brings it current,
  through an ask.
- When the rig's refinery holds the bead, the refinery brings it current,
  through a request.

`--waiting-on` holds the ask or the request until that work closes, such as a
PR whose change the branch needs. Exit 4 refuses with nothing filed, and the
line says why, such as another worker that works the branch, a polecat, which
brings it current where it works it.

To make a bead wait until the branch is current, make it wait on the ask or the
request the call printed (the waits skill). A line that reads `current` says
the branch already holds its upstream, so nothing needs to wait.

When you work the branch yourself, in a checkout of it, add `--here`. It merges
the upstream into your checkout and pushes nothing. Push the merge with your
own push. A merge that conflicts stays in git's merge state (exit 3): resolve
each file, and commit the merge with what collided and what you decided.

## Take a recommendation

An agent that asks the operator something with one course records it on the
bead the question holds (`gctk bead recommend`): one sentence that says what
the operator's yes does, and the formula that yes starts, or none when the
question already holds work that goes on once it is answered. Take a
recommendation only once the operator approves it, and only through
`gctk bead accept`, the one writer that starts a recommendation:

- **Outside a sitting:** name the question whose recommendation the operator
  approved, the `gate` that `gctk bead accept <bead> --dry-run` prints. Accept
  then takes nothing when the bead records another question's recommendation
  by the time it runs.
```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
GCTK_SCRIPTS_DIR="$(gc <binding> scripts-dir)" "$GCTK" bead accept <question>
```
- **In a sitting:** pass `--accept` on the sign-off, or on the `--answer` call
  of a turn that does not sign off. It answers the recommendation's question
  through `gctk bead accept` after the ruling's other writes succeed,
  including its answer to every other gate (the converse-settle step). Pass a
  var the operator settles for the formula beside it as `--var <key>=<value>`;
  the formula's own description names the vars it takes.

Never send a recommended formula with a sling of your own. Accept holds a lock
on the bead while it answers the recommendation's question and nothing else,
starts the formula and clears the recommendation. It refuses a formula while
anything but its question holds the bead, or while the bead carries a route or
an arm, because a sling reads no wait. `gctk bead accept <bead> --dry-run` says
what Accept would do now and writes nothing. When an Accept stopped after its
sling, run it again: it finds the run it started by the token in that run's
title and only finishes it, where a sling of your own sends the work a second
time once that run has finished.

## Choose the formula

Read the formulas the rig can run now, rather than recall them:

```bash
gc formula list --rig <rig>               # every formula the rig can run
gc formula show <formula> --rig <rig>     # what one does, the variables that tune it, and its steps
```

Choose by what done looks like for the work:

1. **Nothing to build.** A judgment or a decision the operator owns has nothing
   to send. Ask the operator (the waits skill).
2. **A change to a repository that lands as one pull request.** Send it to a
   polecat pool on one of two formulas:
   - `mol-polecat-research-first` researches the work and decides its approach
     before the build, and the PR's summary opens with that approach. Send work
     on it that adds or changes something people use, or something that must
     be kept running. An approach its order names does not exempt the work,
     whoever said go to that approach. When you cannot tell which kind of work
     it is, send it on this formula.
   - The pool's default formula, which a sling with no `--on` runs, builds the
     order as it stands. Send work on it that has one plain way to be done: a
     correction to existing behavior that adds nothing, a mechanical change, or
     a rework of an open PR.

   Work whose design the operator wants to settle before it is built goes to
   neither: it is case 3's.
3. **Any other kind of done**, such as findings with no change, a design
   settled and reviewed before the build, or a demo. Read the descriptions of
   the formulas whose names fit, and send it on the one whose description says
   it produces that and fits work like this.

Never send new work on a patrol, review or validation formula: the city's
orders and review cadence start those. Set a formula's variables with
`--var <name>=<value>` on the sling. When you put the choice to the operator,
name the formula and why you chose it.

## Stop or redirect work already sent

A release stops work already sent, or sends it on. It stops any workflow
running on the bead, through the pack's run-cancel.sh, which it finds where
GCTK_SCRIPTS_DIR points, and leaves the bead open, unassigned and routed to no
pool, with the sentence you give as its headline:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
GCTK_SCRIPTS_DIR="$(gc <binding> scripts-dir)" "$GCTK" bead takeaway <bead> "<why it stops>" --release --no-wait
```

- **Stop it.** Run the release as it stands. Its first write removes the
  bead's deferred-dispatch arm, so the order does not send the bead again once
  nothing holds it, and a disarm that does not land stops the release with
  nothing else written. When the bead now waits on something, pass
  `--waiting-on <bead>` in place of `--no-wait`.
  A claim a live session holds is not taken from it: the release writes the
  headline and any wait, nudges the holder to stop and give the bead back, and
  exits 4 naming the holder. If the holder dies before it gives the bead back,
  Gas City's orphan sweep reopens the bead with its route still on it, and its
  pool takes it up again. So a stop that must hold even then waits on a human
  gate, which `bd ready` withholds whatever the bead's route: file one,
  `"$(gc <binding> scripts-dir)/human-gate.sh" --subject <bead> --key <situation-key> --message "<what must happen before it goes on>"`,
  which prints the gate's id, and pass `--waiting-on <gate>` in place of
  `--no-wait`.
- **Send it elsewhere.** Name where it goes in the same call: add
  `--route <rig>/<pool>` to the release, and make its sentence where the bead
  goes now, and why. The route starts a run of the pool's default formula on
  the bead, as a plain sling does. For the refinery or the keeper, pass
  `--assign <named-agent>` in place of `--route <rig>/<pool>`, which writes the
  assignee in the release, then nudge it once the bead is ready, as Send a bead
  to a named agent says. For the mechanik or the witness, release
  the bead with neither and send it as that section says.

When the work already has an open pull request, retire the pull request instead
of stopping the bead, and send more work on its branch as an ask on the pull
request, both through the prs skill.

## Close a bead that needs no work

Record the no-op, then close through `bead-rehome.sh`, which runs only once the
record is written:

```bash
gc bd update <bead> --set-metadata gc.work_outcome=no-op \
  && "$(gc <binding> scripts-dir)/bead-rehome.sh" --origin <bead> --successor <successor> --kind not-needed --note "<why, one sentence>"
```

Name a successor under every kind. Under `not-needed` it is the evidence that
ruled the work out, such as the conversation where it was decided. Under
`duplicate`, `folded`, `re-homed` and `fixed-upstream` it is the bead the work
moved to. The script records the successor in bd's own edge, `duplicates` under
`duplicate` and `supersedes` otherwise, reads it back and only then closes the
bead, through bd's checked close, so never close it by hand: a close that names
no successor cannot be told from a careless one. On a bead already closed by
hand, the same call adds the missing edge. An open human gate that blocks the
bead stops the close: the script records nothing and exits 5, and the same call
closes the bead once each such gate is cleared.

A bead that duplicates another closes at once, whatever state its canonical is
in, because the canonical carries the work: `--kind duplicate` needs the two in
one store and a bead that did no work of its own. `fixed-upstream` needs the fix
closed or shipped. A duplicate close records the canonical, so `bd show` names
it under DUPLICATE OF.

What waits on the bead goes on waiting for its work. Under every kind but
`not-needed`, while the successor has neither closed nor shipped, each open
bead the closing bead blocks comes to wait on the successor before the close, so
none goes ready before the successor has delivered, and a waiter that cannot
take that wait refuses the close. Under `not-needed` the waits end with the
close. A bead a ruling has recorded a PR-close disposition on closes under that
ruling and gains no wait.

Before you run it:

- Read what waits on the bead:
  `gc bd dep list <bead> --direction=up --type blocks`. End first the wait of a
  bead that does not need the work the successor carries:
  `gc bd dep remove <waiter> <bead>`.
- A successor in another rig's store holds no wait from this store, so while a
  bead waits on the closing bead the script refuses the close. Give each waiter
  that needs the work a human gate that names the successor (the waits skill),
  then end its wait on the closing bead as above. The refusal prints both
  commands.
- Check that no work on the bead is under way: it is unassigned, has no branch
  or PR that a pool still works on, and is not a step or workflow bead.
  Check it yourself, because `gc doctor` skips a bead closed this way and
  nothing checks it again. Retire a bead with an open PR instead (the prs
  skill), which closes the PR too: a bare `gc bd close` on a bead whose
  `merge_result` is not a closed state leaves its PR unlanded.
- Disarm an armed bead, so that a wait cleared before the close cannot send
  it:
```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" bead disarm <bead> --reason "<why>"
```
- In a sitting, close a subject only on the operator's agreement, and only
  after the sign-off, which answers the gates the ruling settles.

When a person rules that work a human gate holds will not go on, one call does
all of this in order (the waits skill):
`"$(gc <binding> scripts-dir)/stand-down.sh" <bead> --key <situation-key> --ruling "<the ruling, one sentence>"`.
In a sitting it runs before the sign-off, with `--successor <conversation>`
(the converse-settle step).

A bead that needs no work only once another bead lands is not closed now. Have
it checked and closed once that bead lands (the waits skill): the check runs
then, and closes the bead or asks a person.
