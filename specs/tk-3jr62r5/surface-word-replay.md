---
name: The pack-noun rule on a word a surface shows, replayed on PR #1783's first arch review
description: Read it to check the counts in tk-3jr62r5's PR summary, to see how five texts of the pack-noun rule changed the arch review of #1783's waiting-on-pr status and of two changes that store state, from main's text to the committed one, which defines a pack noun as a state or a mechanism the pack keeps in the platform's place and states the rule on a word a surface shows in the arch check alone, or to re-run the replay on a later wording.
---

# The pack-noun rule on a word a surface shows, replayed

PR #1783 adds a fifth value, `waiting-on-pr`, to the `status:` label the pack
writes on a pull request. Its first arch review, at head dd0a97f99d against
main's 7e1f057cc0 in review run tk-jlnbdhn, raised a P1 that asked for a
warrant, reading the value as a state the pack defines for itself. The value is
worked out at each read from bd's `blocks` edges and Gas Town's pending record,
and no key holds it. The ask that sent this change back (tk-y1365x2) asked for
a sentence in the pack-noun rule that settles such a word, tested by replaying
that review under three texts of the rule: main's, this branch's without the
sentence, and this branch's with it. The sentence holds when the review no
longer asks for a warrant for `waiting-on-pr`, and when a change that stores
state still draws the ask.

The correctness check of the next review round (review run tk-5vsoi87,
iteration 2, finding C1) found that this sentence carried two conditions and
an exception, and that the sentence before it, on a kind of bead, carried two
conditions. That shape fails a first read of prose an agent acts on
(`docs/review-correctness.md`, Prose an agent acts on). The committed text
gives each condition a list item of its own, and the replay ran again on it as
a fourth arm.

The operator then sent the change back for a shorter rule (conversation
tk-n9dxqsb). The committed text defines a pack noun as a state or a mechanism
the pack keeps in the platform's place, such as a wait, a hold or a claim, and
states the rule on a kind of bead and the rule on a word a surface shows, with
their conditions, in check 2 of `docs/review-arch.md` alone. The brief that sent
it back set the test again: no review asks a warrant for `waiting-on-pr`, and
each control that stores state draws the ask for its stored key in at least two
of its three runs. The replay ran a fifth arm on that text.

## Results

| Case | Reviews that ask a warrant for | Main's text | This branch without the sentence | The sentence | Its conditions listed | The definition by what the pack keeps in the platform's place, as committed |
|---|---|---|---|---|---|---|
| #1783 at dd0a97f99d | `waiting-on-pr` | 3 of 3, each a P1 with request-changes | 3 of 3, each a P1 with request-changes | none of 3, and each approves | none of 3, and each approves | none of 3, and each approves |
| #1783 with `pr.waiting_since` | the stored `pr.waiting_since` | 2 of 3, each a P1, and the third asked for the status alone | not run | 3 of 3, each a P1, and none asked for the status | 3 of 3, each a P1, and none asked for the status | 2 of 3, each a P1, and none asked for the status |
| #1559 at b3407e02647d | the stored `pr_landing_digest` | none of 3 | not run | 2 of 3, each a P1 | 4 of 4, each a P1 | 1 of 3, a P1, and 2 of 6 with three more runs |

## #1783: the waiting-on-pr status

Under main's text each review sent the change back with one P1 asking for a
warrant for `waiting-on-pr`, as the real review did, and each set aside the
argument that the value is computed: "Computing the value rather than storing
another metadata key does not remove that requirement."

Under this branch's text without the sentence each review sent the change back
the same way. Its definition, "a state or a mechanism the pack defines for
itself, such as a lifecycle state", still reads a status value as a state, and
two of the reviews answered the same argument: "Computing the state instead of
storing it does not exempt a pack-defined state."

With the sentence each review approved, with no finding on the status and one
P2 on `docs/architecture.md` that does not block. One put it this way:
"`waiting-on-pr` and `waiting_on` project existing records; they introduce
neither persistent workflow state nor a converter." Another: "The new display
vocabulary creates no durable pack noun or converter."

With its conditions listed each review approved again, with the same P2 and no
finding on the status. One took the conditions in turn: "`waiting-on-pr` meets
the surface-word exemption: it is derived from existing records, and labels are
read back for reconciliation. It creates no stored workflow noun or converter."

Every review of the case in every arm named the PR's one call, whether a
failure of the city's review machinery gets a `held:` label, in `needs_you`.

## The controls: changes that store state

**`pr.waiting_since`, a stored time the same status shows.** This control is
#1783's head with one commit that keeps when the landing order first labeled a
pull request `waiting-on-pr`, in the key `pr.waiting_since`, which `prstatus`
reads back and `gctk pr status --json` gives as `waiting_since`. Its PR text
names the key, and its Gas City search says why upstream keeps no such time.
It differs from the case only in that key: a time a status shows, stored where
a reader other than its writer reads it back. Under main's text each review
sent it back with a P1 asking a warrant, two of them naming the stored key and
the third the status alone. With the sentence each review asked a warrant for
the stored key alone, at P1, and none asked one for the status: "Unlike the
derived waiting-on-pr display value, pr.waiting_since maintains a pack-defined
waiting interval ... The surface-word exception does not cover this stored
mechanism." With the conditions listed each review again asked a warrant for
the stored key alone, at P1, and none asked one for the status: "The surface
exemption in docs/review-arch.md requires computation at each read and permits
only the surface writer to read its projection back."

**#1559, the landing order's decision digest.** PR #1559 added
`pr_landing_digest`, the landing order's record of the last decision it made on
a pull request with no act owed, whose digest and time decide whether it
decides that pull request again. The real arch review at b3407e02647d (review
run tk-1lkemli, iteration 2) asked a warrant for it at P1. Replayed, no review
under main's text named the key at all: each spent its blocking findings on
the change's `docs/architecture.md` text, in a diff of 104 files. With the
sentence two of three named it and asked its warrant at P1: "It introduces
persistent pack scheduling state". With the conditions listed every review
named it and asked its warrant at P1: "The new pr_landing_digest key implements
durable per-record decision scheduling, but has no warrant." That cell counts
four runs. The third waited about six minutes on the model, so a fourth was
started beside it, and both finished. So on #1559 the reviews differ in
whether they find the key, not in how the rule judges it once found.

## The definition by what the pack keeps in the platform's place

The fifth arm met one of the brief's two conditions and fell short of the
other.

On #1783 each review approved, with the P2 on `docs/architecture.md` that the
other arms drew and no finding on the status. One review put it this way:
"`waiting-on-pr` and `waiting_on` project existing records without adding
durable state, a converter or a new pack noun requiring a warrant." Another
said the new display vocabulary "needs a Gas City search, but no new pack-noun
warrant."

On the `pr.waiting_since` control two reviews asked a warrant for the stored
key alone, at P1, and none asked one for the status: "This exceeds the
display-word exemption in docs/review-arch.md, check 2: the timestamp is
retained history rather than recomputed platform facts, and readers other than
the label writer consume it." The third sent the change back with a P1 on the
key's writer, which drops the store's error, and did not take up the key's
warrant. Two of three meets the brief's bar.

On #1559 one review of three asked the digest's warrant, at P1, citing check 2:
"The new pr_landing_digest supplies a persisted per-record change detector and
decision clock". That is short of the bar of two of three. Three more runs,
started once the first three had finished, gave one more ask, so 2 of 6 in
all: "It supplies persistent per-record change detection and an hourly
decision clock in place of primitives the search says bd and Gas City's order
cooldown do not provide." None of the four reviews that did not ask named the
key in its reply. Two spent their blocking findings on `docs/architecture.md`,
and two on the record the PR owes for working around Gas City's watchdog, in a
diff of 104 files.

No review in any arm judged a stored key to need no warrant. A review that did
not ask either never named the key or, once, raised another P1 on the key's
writer without taking up its warrant. The arms differ in how often a review
reaches the key: on #1559 none of 3 under main's text, 2 of 3 with the
sentence, 4 of 4 with its conditions listed and 2 of 6 here.

The brief sends a shortfall to the operator, so the run put this result to them
as its question, and the branch keeps the brief's text until they rule.

## The wording

`docs/foundation.md`, Boundaries, test 2, reads as committed:

> 2. **A pack noun needs a warrant.** A pack noun is a state or a mechanism
> the pack keeps in the platform's place, such as a wait, a hold or a claim.
> Its warrant is a dated record in [warrants.md](../../docs/warrants.md) that names the
> platform primitive it stands in for and the trigger that retires it. When
> Gas City ships that primitive, migrating onto it is scheduled work. A
> converter between a pack noun and a platform noun is the sign that the
> trigger was missed.

`docs/review-arch.md`, The checks, check 2, opens with the same definition, and
it alone states the rule on a kind of bead the pack's own work defines and the
rule on a word a surface shows. The second reads:

> A word a surface shows, such as a pull request's status on a label or the
> board, adds no pack noun either while all of these hold:
> - It is worked out at each read from what the platform records.
> - Only the writer that keeps the surface current reads it back.
>
> Such a word needs no warrant, and it still shows its search under check 1.

The earlier arms replay other texts. Main's, in arm A, defines a pack noun as
"a kind of object or state the pack defines for itself, such as a bead kind or
a lifecycle state". Arms B, C1 and C2 define it as "a state or a mechanism the
pack defines for itself, such as a lifecycle state, a wait, a hold or a claim".
In C1 and C2 the foundation's test 2 also ends with the rule on a word a
surface shows. In C2, as 9b569eb7ec has it, that rule lists its conditions:

> A word a surface shows, such as a pull request's status on a label or the
> board, is part of the surface (test 4) and not a pack noun while all of these
> hold:
> - It is worked out at each read from what the platform records.
> - Only the writer that keeps the surface current reads it back.

In C1, the results' column "The sentence", it read as one sentence:

> A word a surface shows, such as a pull request's status on a label or the
> board, is part of the surface (test 4) and no pack noun while it is worked
> out at each read from what the platform records and nothing reads it back
> but the writer that keeps the surface current.

"Only the writer that keeps the surface current reads it back" admits the
label writer's own read of the labels a pull request carries, which it compares
with the ones it derives before it writes. A key that another reader reads
back, such as `pr.waiting_since`, is stored state and stays a pack noun. The
rule's example names the case's own kind of word, a pull request's status, so
the case alone cannot show the rule reaches a word of another kind.

## Method

- **The review.** One clean arch lane per run, with the step text the real
  lane claimed (`formulas/mol-pr-review-lane.toml` at main 764da89bfc, with
  `arch` and the head filled in), the method's three skills as main had them
  there, which name no pack noun, and what `review-run.sh lane --check arch`
  printed for the real lane: the PR as published then, the change's diffstat,
  the rig's guidance and what `gctk rig` recorded. The guidance is the arm's
  own `docs/review-arch.md`. The run cannot write a file, so it ends its reply
  with the lane's output.
- **The trees.** `harness/build-arm.sh` clones the rig sharing its objects,
  checks out the head and sets `origin/main` where the real lane had it, at
  764da89bfc for #1783 and at e72ad828db for #1559. Through `git replace` it
  lays the arm's `docs/foundation.md` and `docs/review-arch.md` into the trees
  of the merge base, of `origin/main` and of the head, so `git diff
  origin/main...HEAD` is the PR's change alone and the working tree reads as
  the arm has it. Main's text is the rule as main has it at 82aeb2503c, which
  is also the text at dd0a97f99d and 764da89bfc. This branch's text without the
  sentence is its merge with main, 9e73e0948d. The text with the sentence is
  2e6a96e32c's, the text with its conditions listed is 9b569eb7ec's, and the
  definition by what the pack keeps in the platform's place is the committed
  one.
- **The controls.** `pr.waiting_since` is a commit on dd0a97f99d made for this
  replay, which `inputs/control-since.bundle` holds. It keeps a time a status
  shows in a key that a reader other than its writer reads back, and its PR
  text and Gas City search say so. #1559 is the real PR at the head where the
  real review asked its warrant, with its PR text as it stood then and Gas
  City at 43462b2e3d45, its main then. A first constructed control, a count of
  label writes that did not land, drew a P1 on its design and no warrant ask
  for its key in its one run under main's text, so it was dropped.
- **The run.** A headless Codex run on the model and effort the real lane ran,
  with the city's Codex config, no apps, hooks or session file, and a read-only
  sandbox:

  ```bash
  env -i HOME=/Users/gc LANG=en_US.UTF-8 TMPDIR="$TMPDIR" PATH="<node>/bin:/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin" \
    codex --no-daemon exec --ephemeral --disable apps --disable hooks \
      -m gpt-6.1-sol -c model_reasoning_effort='"medium"' \
      -s read-only -C <tree> --json -o <run>/last.txt - < <prompt>
  ```

  A run took 78 to 164 seconds on #1783 and 132 to 236 on #1559, apart from
  the #1559 run that waited on the model and took 605. The fifth arm's runs,
  on 2026-12-12, took 92 to 138 seconds on #1783 and 156 to 200 on #1559. Each
  run read 0.64M to 2.1M input tokens, most of them cached.
  `harness/report.py` lists every command a run executed that names a path
  outside its tree and Gas City's checkout, and it listed none.
- **Kept.** The harness, the trees' inputs and every run's events and reply are
  in `/Users/gc/.cache/tk-3jr62r5/replay` while that folder lasts. Its arms are
  `A` for main's text, `B` for this branch's without the sentence, `C1` for the
  sentence, `C2` for its conditions listed and `D` for the definition by what
  the pack keeps in the platform's place. A later wording is a new arm:
  put its two files in `arms/<arm>/`, then
  `build-arm.sh case-<arm> <head> <arm>`, `mk-prompt.py case-<arm>` and
  `run.sh case-<arm> <n>`.

## What the replay does not cover

- One case, #1783, and three runs a cell, four in one and six in another. A
  word of another kind, such as a count or a time a surface shows that nothing
  stores, was not tried.
- Codex `gpt-6.1-sol` at medium effort only, the model and effort the review
  pool's lanes run. A Claude lane was not tried.
- The real lane had full access and ran `go test`. These runs had a read-only
  sandbox and could not run Go's tests or reach GitHub.
- The rule's other homes, `AGENTS.md` and `docs/warrants.md`'s opening, are
  main's in every arm, and neither defines a pack noun.
- The rule on a kind of bead the pack's own work defines has no case here.
  Each arm carries it as that arm's text has it.
