---
name: Gas City search — accepting a question's one recommendation
description: The search for the bd and Gas City primitives behind the surface the design for tk-3d1d6p0.3 adds (the gc.recommendation record on a bead, gctk bead recommend, gctk bead accept, the board's POST /helm/accept, and the first reaction the review loop's check slings on its question), read at bd v1.4.0 and Gas City upstream main 796fdf1c36. Read it to check what the design composes and why each new element exists.
---

# Gas City search: accepting a question's one recommendation

The design ([design.md](design.md)) adds these elements:

- `gc.recommendation`, a metadata key on a bead;
- `gctk bead recommend`, which writes it;
- `gctk bead accept`, which moves from `gctk reaction accept`;
- `POST /helm/accept`, the board's route to it;
- a first reaction's question mode, which the review loop's check slings once
  it files its question.

It retires the bead keys `gc.recommended_formula` and
`gc.recommended_formula_dispatched`, and
`converse-invalidate-recommendation.sh`. Each section below names a need, the
primitives searched for it, and what they leave. bd is cited by symbol at
v1.4.0, the version the city runs, and Gas City by symbol at upstream main
796fdf1c36.

## 1. Recording the operator's yes

**Searched.**

- bd's `gate resolve` (`gateResolveCmd`, `cmd/bd/gate.go`) closes a gate with
  `--reason` as its close reason, and its help says it "is equivalent to
  'bd close <gate-id>'". It calls the store's `CloseIssue` with the reason.
- Gas City's `gc bd` passes `gate resolve` through as an allowed write, "closes
  a gate" (`bd_split_allowlist.go`, `cmd/gc`).
- Gas City's supervisor API has no route of its own for a gate. Its bead close
  route, `POST /v0/city/{cityName}/bead/{id}/close`
  (`supervisor_city_routes.go`; handler `humaHandleBeadClose` in
  `huma_handlers_beads.go`, `internal/api`), stamps the reason it is given and
  closes the bead through the store, and `BdStore` forwards the reason to bd's
  close (`internal/beads/bdstore.go`). It refuses a row Gas City owns, such as
  a session or a message (`genericRefused`, `internal/api`), and a task that
  fails the work-record close contract (`Gated`, `internal/workrecord`). A
  human gate, whose type is `gate`, is neither.

**Covers.** The record of the yes: the gate's resolve reason, written by bd's
gate resolve. Accept composes it unchanged.

**Leaves.** None of them knows which answer is the question's recommendation,
or starts the formula a yes to it needs. So `gctk bead accept` stays a verb,
under the defense today's `gctk reaction accept` row gives in
docs/gctk-architecture.md.

## 2. Recording one recommendation on a bead

**Searched.**

- bd's fields on an issue (`Issue`, `internal/types/types.go`). Its text
  fields, description, design, `acceptance_criteria` and notes, hold prose. A
  gate's own fields, `await_type`, `await_id`, `timeout` and `waiters`, say
  what it waits for and whom it tells when it clears.
- bd's metadata, which takes any JSON value under any key through
  `bd update --set-metadata`, and Gas City's `gc bd`, which passes that write
  through.
- Gas City's durable waits (`GET /v0/city/{cityName}/waits` and
  `/wait/{id}`), which its route table files under "Durable session waits
  (session coordination-class)": what a session waits on, not a question a
  bead puts to a person.
- `POST /v0/city/{cityName}/session/{id}/respond`, "Respond to a pending
  interaction", which answers a session's pending prompt, not a bead.

**Leaves.** No field or route holds "the one course recommended for this
question, and the formula a yes to it starts". The pack's own key,
`gc.recommended_formula`, holds a formula's name, with no sentence to show and
no question whose close ends it. So the record is bead metadata,
`gc.recommendation`, which gctk's ledger declares, with gctk its only writer.
`gctk bead recommend` stays a verb because the native metadata write takes any
value and checks nothing. The verb checks that the question is an open human
gate that blocks the bead and no other open bead, that the formula resolves,
that every var it requires with no default is given, and that a bead whose
recommendation has a formula carries no route or arm. Then it writes the
record in one write.

## 3. Starting work on one answer and not another

**Searched.**

- bd's `blocks` edge releases the bead it holds when the gate closes, whatever
  the answer.
- bd's `conditional-blocks` edge ("B runs only if A fails",
  `DepConditionalBlocks`) releases only when the blocker's close reason
  contains one of `FailureCloseKeywords`, such as "rejected", "abandoned" or
  "canceled" (`IsFailureClose`, `internal/types/types.go`). It keys on words in
  the answer, so the wording of a yes could release the wrong work, and it
  answers to a failure, the opposite of a yes.
- bd's `approved-by` and `validates` edges are associations: they hold nothing
  (`AffectsReadyWork`, `internal/types/types.go`).
- `gc sling` refuses a second launch of a formula at a bead only while the
  first root is live, and no flag checks an earlier root by a caller's key
  ([the search for today's Accept](../tk-1tfzr71.226/gas-city-search.md#accept-gc-slings-launch-lock)).

**Leaves.** Nothing starts work on one answer of a gate and not on another. So
`gctk bead accept` slings the formula itself, and only once the gate took its
own answer, under the lock today's Accept holds
([warrants.md](../../docs/warrants.md#accepts-lock)). A recommendation with no
formula composes the wait the bead already has, a `blocks` edge and what it
releases, and adds nothing.

## 4. The board's door for the write

**Searched.** The supervisor API serves the board's reads, and its bead close
route of section 1 could answer a question whose recommendation has no
formula.

**Leaves.** The route cannot read the recommendation, start its formula or
tell its own answer from another. So the board's Accept calls the one verb
every caller uses, through a write route beside `/helm/open` and
`/helm/engage`, which run their verbs the same way. The route is the board's
own code, in its service.

## 5. Starting a first reaction when code files a question

**Searched.**

- Gas City's event orders (`trigger = "event"`, with `on` naming an event
  type). Such an order is due when events of its type appear past its cursor,
  and it runs once for all of them (`checkEvent` in
  `internal/orders/triggers.go`), so its run would have to search the store for
  the questions that need a reaction.
- `gc sling`, which slings a formula on a bead through a pool, and which
  `patrol-finding.sh` already composes to start a first reaction on a finding
  as it files it.

**Covers.** `gc sling` starts the reaction. The loop's check holds the
question's id when it files it, so it slings the reaction then, through the
reaction domain's sling, which composes `gc sling`.

**Leaves.** A first reaction's check refuses a bead that waits on a person's
answer (`refusal` in `services/gctk/reaction/refusal.go`), and no Gas City
setting touches that refusal, which is the pack's. So the question mode is the
reaction's own: a var that names the question its check passes over, and one
exit that records a recommendation for that question or none.
