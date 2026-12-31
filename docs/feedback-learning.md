---
name: Feedback-Learning Loop
description: The conventions of the feedback-learning loop — its ceiling-raising purpose, how feedback is recorded as observation beads and agent memory notes are read beside them, how both become operator-reviewed rule changes, the five carriers adopted rules land in, and the recurrence metric that says whether the loop works.
---

# Feedback-Learning Loop

The learning system's purpose is **ceiling-raising**: capturing what the
operator cares about and responds to, so agents present better options
and escalations over time. It has two intakes and one judge. Feedback to
be evaluated is recorded as observation beads, and what should change the
next agent's behavior is written as agent memory notes. A distiller judges
what both add up to. Every resulting change to the pack lands as an
operator-reviewed PR against this pack, a fix in code another rig owns is
filed as that rig's work, and one in a project outside the city is recorded
as an upstream finding for the operator. A memory note steers the agents
that read it from the moment it is written, with only its writer behind it,
and nothing else changes agent behavior until such a change merges.

Hardened detectors (`tools/lint-learned.d/`) and doctor checks are **not
the learning system**. They are ordinary pack hygiene — a well-architected
pack fixing its own bugs — which is why they live outside the conventions
cap and outside `gc doctor`'s invariant set. A rule that hardens has
graduated out of the learning system into tooling.

## Scope

**Mandate.** The conventions of the feedback-learning loop — the
observation contract, the capture channels, the memory intake, the
promotion and retirement path, the carriers adopted rules land in, and how
the loop's own success is measured.

**Boundaries.** The design rationale and decision record live in
`specs/2026-08-learning-system/`. The judgment content of the promotion
rubric — what makes an observation promotable — lives in
`skills/learning-distill/SKILL.md`, not here.

## The observation bead

An observation is a standard `task` bead, **closed at creation** — an
ephemeral record unit where "landed" means "recorded". It is never
routed, never assigned, and never blocks anything.

- **Title:** `obs: <one-line restatement of the feedback> (<source ref>)`
- **Type/labels:** `-t task -l learning -l observation`. Both halves are
  required and neither substitutes for the other: `task_kind=observation` is
  what makes the bead an observation, and the `observation` label is how the
  distiller, the miner and the recurrence metric narrow their listings before
  they filter on it. A capture that sets the metadata but omits the label is
  an observation no reader in the loop enumerates
  ([component-model.md](component-model.md#what-kind-of-bead-this-is)).
- **Body sections:** `## Statement` (the generalizable point),
  `## Quote` (verbatim feedback + link), `## Proposed norm` (draft rule
  text, explicitly non-binding), optionally `## Context` (what the diff
  was doing). An outside-review observation carries no proposed norm: its
  statement condenses what the review post said, and its context names the
  PR and where the post sits.
- **Metadata:**

| key | values |
|---|---|
| `task_kind` | `observation` |
| `obs.category` | free slug naming the finding: the finding half of the dedup key, so two observations from one event need different slugs. The distiller groups observations into patterns and records each one's pattern in `obs.distilled`, the grouping the recurrence metric reads. `outside-review` is reserved for the miner's outside capture, one observation per review post |
| `obs.scope` | `repo:<rig>` \| `agent:<role>` \| `global` — guess narrow |
| `obs.source` | `self` \| `miner` \| `operator` \| `check`, a lesson scenario's check (`gctk scenario run --help`) |
| `obs.directive` | `standing` \| `diff` — capture-time guess; the distiller re-judges |
| `obs.endorsed` | `operator` when filed via "learn this" |
| `obs.provenance` | the event half of the dedup key: `pr:<owner/repo>#<n>:comment:<id>`, `pr:<owner/repo>#<n>:review:<id>`, `pr:<owner/repo>#<n>:veto`, `bead:<id>:turn:<date>`, or a check's `check:<scenario>@<commit>:<model>` for a confirmed failure and `check:<lesson>:without-rule:<model>` for a rule a model no longer needs — `<owner/repo>` is origin's full slug (`gh repo view "$(git remote get-url origin)" --json nameWithOwner -q .nameWithOwner`, or parse the origin URL). A bare `gh repo view` names whichever remote gh picks, which is upstream in a checkout that has one and no `gh repo set-default` |
| `obs.given_at` | when the feedback was given, an RFC 3339 UTC time: the time a review post was made, as `gc_city_posted_at` in `assets/scripts/pr-post.sh` reads it. The miner records it on each observation it files of a post whose time its sweep read, and the other captures record none |
| `gc.outcome` | `recorded`; `--status=closed` in the same update |
| `gc.work_outcome` | `no-op` — an observation records feedback and ships no code, so this is the honest value for the work-record gate that fires on every close |

**Dedup is on the pair (`obs.provenance`, `obs.category`), always.** The
same finding captured by self-report and by the miner merges to one
occurrence: the miner checks before filing, and the distiller checks again
before counting. The category half is what keeps two findings from one
sitting or one review comment from collapsing into one, because provenance
names the event and a single event can produce several findings. Recurrence
and source-diversity rollups still count distinct `obs.provenance`, so one
event stays one occurrence and one voice however many findings came out of
it.

## Capture channels

These producers file the same bead contract:

1. **Self-report.** Working agents (polecat, converse) carry the
   `file-feedback-observations` fragment, which says when a turn brings
   feedback to file, and the mechanik's prompt carries a trigger of its own.
   Each sends the filing to the `records` skill, whose
   `references/file-an-observation.md` gives the call that files the
   observation. When a turn brings corrective feedback about standing
   behavior, the agent fixes the instance first, then files one
   observation bead with `obs.source=self`. A pool session such as a
   polecat has no one at its terminal, so every turn there is text the
   city sends. It captures only from durable sources: a PR review or
   comment, a rework's rejection reason, and a bead's notes. A session the
   operator attends, mechanik or a converse sitting, also captures the
   operator's own turns. Any agent also files one, from any session, for a
   change to how agents work that it would suggest but should not make on
   its own: the statement says what it saw that led there, and the proposed
   norm carries the suggestion, which binds no agent unless the loop proposes
   it and the operator approves it.
2. **PR miner.** The `mol-feedback-miner` order sweeps each importing
   rig's merged/closed PRs' review and conversation comments, with
   `obs.source=miner`, in two captures:
   - **The outside capture.** Every review post from outside the city
     becomes one condensed observation, `obs.category=outside-review`,
     whether or not it is about standing behavior. A post from outside the
     city counts only when its author can write to the repository, by
     [the rule the landing order's take applies](refinery-merge-cadence.md#whose-posts-count),
     so a post by any other account, an app's among them, files nothing. A
     post is the city's when the city's login posted it with the city's
     mark (`assets/scripts/pr-post.sh`). The mark counts under no other
     login. The header of `assets/scripts/feedback-miner.sh` says how the
     sweep classes every other post. The rig's store records the day from
     which the outside capture still owes a read of every merged or closed
     PR updated since, and every run reads the PRs updated since then. A
     post updates its PR, so a post made long after its PR closed is read
     too. A rig's first run records the day `outside_backfill_days` (30)
     back, so the capture back-fills the month before it. After each run the
     day moves to the oldest last update among the PRs the run still owes,
     one that did not read or has an outside post not yet recorded, or to
     the run's own day when it owes none. So a back-fill one run could not
     finish is finished by the runs after it, however long after they come.
     The distiller reads these observations as a set for what the city's
     review missed, and a proposal from them is a `review-rubric` amendment
     or a change to the correctness method, never a rule per observation
     (`skills/learning-distill/SKILL.md`).
   - **The standing-behavior capture.** The city's own posts are read for
     corrective feedback about standing behavior that self-report missed, at
     most `max_obs_per_run` a run. An outside post is never read here, so the
     miner files one observation per outside post, not two of one point.

   An unmarked post under the city's login that is not `/code-review` output,
   posted after its PR's provenance cutover, means a writer skipped the mark;
   the miner flags it in one patrol finding. The miner files observations and
   that finding only — never patterns, never proposals.
3. **Operator fast path.** "learn this: …" in any conversational session
   files the same bead with the operator's wording as `## Statement`,
   `obs.source=operator`, and `obs.endorsed=operator`. Endorsed
   observations never wait on volume: they trigger the distiller's next
   run and promote at any occurrence count.
4. **Distiller veto sweep.** The distiller records each promotion PR
   closed unmerged as one observation (`obs.category=learning-rubric`,
   provenance `pr:<owner/repo>#<n>:veto`) — the rubric's own misses feed
   the loop it powers.
5. **Lesson scenario checks.** The `lesson-scenarios` order's pass files an
   observation with `obs.source=check` when a lesson's mistake comes back in
   one of its scenarios with the rule in, and when a new model no longer needs
   a rule (`gctk scenario run --help`). The rubric's Pattern states and
   Retirement questions say what each does to its lesson.

## The memory intake

Claude Code keeps a directory of memory notes for each project. Its index,
`MEMORY.md`, loads into every session that has memory, and a session reads a
note when it needs one. The distiller's first step, read-memory, runs `gctk
memory settle`. `gctk memory` asks Claude Code where the sessions of each rig
and of the city's root keep memory, so it copies none of Claude Code's location
rules, and it files one finding through `patrol-finding.sh` for a place whose
memory directory Claude Code does not name, where it reads and removes nothing.

A note is due when the distiller has not judged it at its current text, or
when the date the judge set for it has come. The text is the note's body:
neither its use lines nor what Claude Code rewrites in its front matter when an
agent saves it counts as a change, and neither does an edit to its front
matter alone. Due notes join the pending observations, count toward the
cadence gate, and are judged oldest first, at most `memory_notes_per_run` a
run. The judge gives each due note one outcome by the rubric's memory section,
whose tests are the operator's three questions as
`specs/tk-zlot608.2/design.md` quotes them. It drops a note that holds nothing
worth keeping, once what the note shows is carried to where it goes. It sets a
note on the feedback pattern its lesson joins, or keeps it until a date it
chooses. A note whose fix is in code another rig or project owns waits instead
on the bead in that rig's store that carries the fix, or on the upstream
finding that records the problem. A note it
cannot substantiate either way stays, and a line in it asks its users to record
the days they use it, one dated line a day, for the judge's next look. A
decision that does not ask again takes that line out, and the use lines stay as
the note's dated record.

A note on a pattern leaves once the pattern closes and a fix it spawned has
landed on its repository's default branch. When the pattern closes with no fix
landed, such as a prompt-update the operator vetoed, the note comes due at
once, as old as the day the pattern closed, and the judge reads why. No note
leaves because of its age. `gctk memory` keeps, for each directory, the list of
the notes the judge kept, with each one's hash and what it waits on, and the
text of each note it removed, in the pack's state directory. It removes a note
only while the note is unchanged since the judge read it.

Each apply and settle then takes out of the index, and of each collection note,
every pointer to a note `gctk memory` has removed while that note's name holds
no file. A collection note is a note named `hub-*.md` or `index-*.md`, which
gathers pointers and entries with text of their own. The judge reads it entry by
entry, so a run also takes out of it the line that asks a note's users to record
their uses. `gctk memory` learns which notes it removed from the text it kept of
each, so a pointer one run leaves comes out on the next. A pointer sits in a
list item of one line that begins with a link, `[text](note.md)` or `[[note]]`,
after an optional label. A label is bold or italic text that ends in a colon,
such as `**Verify:**`. Bold or italics can wrap the link, as in
`**[text](note.md)**`. Each link in that line to a note in the directory begins
a pointer. A pointer runs to the next such link at its own depth of
parentheses, and a pointer inside parentheses ends at their close at the
latest. So the text that describes a removed note goes with its link, along
with any parentheses in that text and the links they hold. The label and the
line's other pointers stay, and a line left with no pointer goes. A link in a
code span is text.

A link to a removed note that a run leaves in the index, or in a collection
note outside an entry with text of its own, is a failure the run names by file
and line, and each run names it again until someone edits that line. Settle
files these links as the patrol finding `memory-intake.links`, which names each
one, and clears it once a settle reads the links of every memory directory it
learns and leaves none. `gctk memory links` names each such link by file and
line as the files stand, writes nothing, and exits 0 once none is left. The
finding's text begins with that command, because a recurrence of a patrol
finding whose text changed keeps only the head of the new text. A link in a
note's own text, or in an entry's, stays as written. A note `gctk memory` removes, and the text each of its edits replaces,
stay as files in the memory directory's hidden `.memory-intake` folder, since an
agent that opened one before can still write to it.

Where what an agent learns goes is guidance every Claude role that keeps
memory carries in its prompt (`template-fragments/memory-notes.template.md`).

## The promotion path

The distiller (`mol-feedback-distiller`, judging by the
`learning-distill` rubric skill) dedups pending observations, clusters
them and the due memory notes onto pattern beads, and decides which
clusters have earned a rule.
One run a day serves the whole city. The `feedback-distiller` order starts it
through `gctk distiller start` in the pack's home rig, the rig whose checkout
holds the pack, because the changes a run proposes are edits to the pack. The
order starts no run while one is still open there. The run reads the
observations and memory notes of every rig.
A pattern bead (`task_kind=feedback-pattern`) is backlog work the distiller
triages, the way a bug is, and nothing routes or assigns it. Every run leaves
each pattern closed once resolved, waiting on its follow-up through a `blocks`
edge, or deferred with a date while it gathers evidence, as the rubric's
[Pattern states](../skills/learning-distill/SKILL.md#pattern-states--every-run-leaves-each-pattern-decided)
defines them. A pattern is a lesson. It closes once its fix lands with the
measure the `gc-toolkit.scenario` skill has the fix's builder take, which
finds the fix proved or unproved, and it reopens when its mistake is raised
again. A deferred pattern comes back to the distiller when its date passes.
`gc bd ready` lists a pattern only while it needs a decision, which the
distiller makes on its next run.
Each surviving proposal becomes one `prompt-update` bead carrying the
distiller's draft of the rule, the evidence list, and the reasoning. A proposal
is new work, so the distiller files it held with Gas City's `hold:mayor` label
and routed to no pool, and it waits for the operator's placement sitting
([steering.md](steering.md)). Once the sitting places it under an epic or
routes it on its own, a polecat builds it and the refinery opens the PR;
**operator review of that PR is the gate**. The polecat owns the rule's final
words, as the bead's For the builder section says
(`formulas/mol-feedback-distiller.toml`, file-and-dispatch).

A lesson one moment needs, such as the work of one formula step, is not a
rule for every turn. The distiller makes it a fix in the code that moment
loads, such as a skill, a formula step, a script or a review's method, and
files an engineering bead for it, leaving the words to whoever builds it. When
a file already owns the rule, the fix makes that file reach the moment instead
of copying the rule. An engineering bead, including one from Gate 2 below,
waits for placement the same way. A fix in code another rig owns is filed as
that rig's work, and one in a project outside the city is recorded as an
upstream finding for the operator, which no pattern waits on. The rubric's
Fixes in code section says how the distiller chooses where a fix goes and what
its bead says. The distiller records and proposes — it never edits a prompt,
fragment, skill or other code, and neither does any capturing agent.

### Three gates on promotion into a paid carrier

Not every earned pattern may be auto-adopted into content every future agent
pays for. Three gates — defined in full in the `learning-distill` rubric,
`skills/learning-distill/SKILL.md` — guard the `convention`, `profile`,
`work-quality`, and `review-rubric` carriers:

- **External check (Gate 1).** A cluster that is entirely
  `obs.source=self` cannot auto-promote into a paid carrier without an
  `obs.endorsed=operator` observation: a self-report that promotes itself
  has no external check. An all-operator cluster spanning two or more
  distinct `obs.provenance` events is corroborated and promotes unendorsed,
  because the operator's correction is that check. Endorsement clears this
  gate for the **direction** the operator endorsed, not for the
  conventions-list mechanism: agreeing a behavior matters is not agreeing
  that a static bullet every agent pays for is how to secure it, so an
  endorsed cluster still faces the carrier choice and Gate 3. A blocked
  pattern is *surfaced* to the operator, never adopted on its own: once
  nothing else holds it back, its proposal is filed held for placement like
  any other, with the block stated, so their placing it is the endorsement
  and their closing it turns the pattern down until evidence from an event it
  had not seen reopens it.
  `obs.source` records who filed an observation, not whose words it carries,
  so an operator correction captured by the agent it corrected reads `self`.
  The distiller checks the voice behind each `self` observation before it
  treats a cluster as all-self.
- **Remedy class (Gate 2).** A remedy that is an exhortation ("be
  thorough", "try harder") or that fixes a structural failure (a
  verification gap, a race, a missing mechanical check) does not become a
  prompt bullet — a bullet an agent can forget fails silently, since the
  agent who forgets the behavior is the one who skips the bullet. It routes
  instead to an **engineering work bead** for a mechanism at the moment the
  agent fails (the promotion-time twin of the retirement pass's
  *hardenable?* question). Only a concrete behavior keyed to a concrete
  trigger promotes as prose.
- **Lever fit (Gate 3).** A candidate that clears Gate 2 is a concrete
  behavior keyed to a trigger, but that does not yet make a static entry the
  right *lever* for it. A `convention` bullet or a `work-quality` entry
  states an outcome and waits to be read: it can bind a behavior an agent
  carries into the turn, but it cannot make a decision when the decision
  arrives. When the target is a live judgment call — the agent weighing
  particulars that differ every time — the entry names the outcome it wants
  and leaves the agent to judge exactly as they would have without it. The
  tell for the wrong lever is a candidate that hardcodes the easy half of a
  discrimination and leaves the hard half to judgment anyway. When the lever
  is wrong, the distiller **holds rather than files the static bullet** and
  routes to where the call is made: a decision-point mechanism (an
  engineering bead, a gate), a `review-rubric` dimension a reader applies to
  the diff, or the author's own discrimination in the moment.

All three gates guard the paid carriers only; they do not apply to
`learning-rubric` proposals against the skill, to retirements, or to
hardens (see decisions D8/D9 in
`specs/2026-08-learning-system/decisions.md`). Gate 2 has one redirect
beyond the engineering bead: a remedy that reads as an exhortation only
because the right behavior resists compression becomes an `exemplar`, if a
real before/after pair exists.

## The rule surface: five carriers

An adopted rule lands in one of five carriers. The carrier is chosen at
promotion, and it decides the target, the budget, and what the adoption
costs to keep. Different shapes of learning need different carriers; a prose
bullet is one of five, not the default. The selection rule lives in the
`learning-distill` rubric.

**`profile` — the operator profile.**
`template-fragments/operator-profile.template.md`
(`{{ define "operator-profile" }}`), a "What the operator cares about"
section. Its entries fire while a person is being addressed: what earns the
operator's attention, how a decision reaches them, how a standing ruling is
read. It is elected by the roles that decide what claims that attention and
compose it, a test stated in the fragment itself. This is the loop's
ceiling-raising surface — the taste that makes agents present better options
and escalations, not just mistakes to avoid. Because it states operator
taste, a cluster with no `obs.source=operator` observation cannot claim it.
Hard cap **12 entries**. `specs/tk-awa7hv/operator-profile-audit.md` records
the audit that populated it.

**`work-quality` — standards for what you produce.** A shared base,
`template-fragments/work-quality-base.template.md`
(`{{ define "work-quality-base" }}`), plus one per-class fragment —
`work-quality-polecats`, `work-quality-human`, `work-quality-system` — that
render together under a single "Standards for what you produce" section. Its
entries fire while an artifact is being written: the evidence a load-bearing
claim rests on, whether a fix reaches the cause, how prose and documentation
read. It is elected by the roles that author durable output, which is a wider
set than the profile's — a role that never addresses the operator still writes
code, docs, and bead bodies someone else reads. Each such role composes the base
and its class fragment, so a universal standard lives in the base once while a
class-specific one reaches only the classes it impacts. A standard about
changing a repository lives in the polecats' fragment, and it reaches a converse
sitting through the edit skill, `gc-toolkit.converse-edit`, which has the
sitting read the polecat class's fragments before its first edit. The classes:
polecats (polecat, polecat-codex), human (every converse-<model> sitting),
system (mechanik, proactive, witness, refinery, keeper).
The correctness method, `skills/review-correctness/SKILL.md`, holds the diff's
output to every one of these fragments. It reads them from its own
`references/` directory, where a relative link to each fragment keeps one
source for the text and delivers it with the skill, so the method resolves no
pack file by path. A new class fragment gets its link there too, and
`review-methods.test.sh` fails until it has one. Hard cap **12 entries per
fragment**.

**`convention` — learned conventions, per role.**
`template-fragments/learned-conventions-<role>` fragments — one per role,
seeded by the role's first promotion (`learned-conventions-polecat` ships
seeded empty). Each holds at most **15 bullets**. The polecat fragment is
injected by both polecat prompts (`agents/polecat` and `agents/polecat-codex`
both render `{{ template "learned-conventions-polecat" . }}`). Use this
carrier when the behavior must be carried into the turn by one role and no
reviewer sees the moment it goes wrong.

**`review-rubric` — what a reviewer checks.** The correctness method,
`skills/review-correctness/SKILL.md`: its "What to check" dimensions.
Preferred over `convention` whenever the failure is visible in a diff: one
dimension reaches every agent's version of the mistake through the reviewer,
where a bullet reaches only the role whose fragment renders it. An amendment
is one dimension sharpened or added, as a rule a reviewer of any repository
would apply. An amendment replaces text where it can, so the method stays
concise. Its anchor goes in the ledger beside the
method, `skills/review-correctness/rubric-ledger.md`, not beside the
dimension: a reviewer reads the whole method file, where an HTML comment is
noise.

**`exemplar` — the exemplar corpus.**
`template-fragments/learning-exemplars.template.md`, at most **8**
before/after pairs, read during a review through the correctness method's link
to it rather than injected into any prompt. For lessons that are a shape rather
than a statement.

Every adopted entry carries an anchor. In a carrier under
`template-fragments/` the anchor is the line immediately above the entry: an
HTML marker that names the rule, then on the same line a Go template comment
that holds the entry's sources and dates.

```
<!-- rule:<pattern-bead> -->{{/* src:<refs> adopted:<date> */}}
```

The render keeps the marker and drops the template comment, so a prompt
carries each rule's id and not its provenance. The marker stays for the
readers that find a rule in a rendered prompt, `promptfoo/launch.sh` and
`services/gctk/scenario`. An entry with no pattern bead has the template
comment alone, on its own line as `{{/* src:<refs> adopted:<date> */ -}}`,
whose `-` trims the newline so the whole line leaves the render. A carrier's
notes are template comments too, and
`assets/scripts/learning-recurrence.test.sh` holds the carriers to this form.
A template comment that does not parse fails every prompt that composes its
file, and `make lint` names the file and line. For `review-rubric` the anchor
is one HTML comment in the ledger, on a line that ends with the dimension it
amends, since nothing renders a skill file:

```
<!-- rule:<pattern-bead> src:<refs> adopted:<date> --> <dimension>
```

The `rule:<pattern-bead>` field is what makes recurrence attributable; an
entry without one is adopted but unmeasured. A promotion that would exceed a
carrier's cap must name the entry it displaces — the weakest incumbent goes
in the same PR, or the promotion does not file.

## Measuring the loop

`assets/scripts/learning-recurrence.sh` is the loop's success metric.
Recurrence after adoption is the honest one: if the loop works, a correction
the city adopted a rule for stops coming back. Per adopted entry, the report
counts the events attributed to the entry's pattern bead since its adoption
date in which its mistake came back. Attribution runs through
`obs.distilled`, which only the distiller stamps. An anchor records a date,
not a moment, and the distiller stamps consumed observations when it files
the proposal — before merge. Counting therefore starts the day after the
anchor date, so a rule cannot recur against its own evidence.

The report reads observation beads across every store and collapses
duplicate captures of one event. Two observations are one event when they
share a provenance key and the distiller attributed both to one pattern, such
as the self-report and the miner's reading of one post, whatever category
slug each capture minted. A provenance key can name a whole turn, and a
turn's corrections in different patterns are an event in each. An event is
dated by when its feedback was given, the earliest `obs.given_at` any capture
of its post records, because a capture can run days after the post. An event
no capture dates that way keeps its earliest capture's time, so a post
captured before adoption and read again after it is not recurrence.

The count is keyed on the pattern, because equality on `obs.category`, a slug
each capture mints, measures how capturing agents reuse slugs rather than
whether a correction came back. Repeats of a pattern before adoption are no
measure either: they are the evidence the distiller weighs before it
generalizes, so they grow while the loop works.

The count can floor out for reasons that are not improvement, so the report
states its limits beside it: an unattributed window leaves it unmeasured, and
an entry with no `rule:<pattern-bead>` anchor cannot be scored at all. An
unreadable store exits non-zero rather than reporting a smaller city as a
smaller problem.

The script runs standalone and needs no distiller run. The distiller echoes
it at the end of every run, and `--inventory` is the shared parser its
retirement pass reads instead of re-deriving the same anchor grep. Both the
distiller's calls pass `--ref origin/main`: read from a working tree, the
inventory counts a proposal branch's unmerged entries as adopted.

## Retirement and hardening

Every distiller run asks the retirement questions of each adopted entry, in
every carrier: still binding, still recurring, subsumed, over cap, or
mechanically detectable? Retirements ride the same prompt-update → PR →
operator-review path as promotions, and a retirement names the carrier it
removes from. The best outcome a rule can have is hardening: when its
violation lints cleanly, the lint or doctor check lands in the same PR
that deletes the prose bullet AND its anchor — provenance thereafter
lives on the pattern bead and the harden PR. A hardened rule has left
the learning system: the detector is ordinary pack hygiene, holding no
prompt weight and counting against no cap.

Recurrence after adoption is the pass's sharpest input: the rule was
adopted and the feedback came back anyway. That argues for a different
carrier or a mechanism, never for restating the same bullet more loudly.
Evidence against an adopted rule never silently retires it — contradiction
reopens the rule's pattern bead and files a human gate on it for the operator,
who picks scope-narrowing, retirement, or dismissal.
