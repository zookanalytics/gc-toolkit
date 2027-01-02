---
name: gctk architecture — the CLI, its callers, the ledger and the adapters
description: The shape gctk is built to. Its CLI is a product, and every verb on it is called by an agent, a hook or an order and defends the feature it adds over the native call it wraps, or names the debt it contains and what retires it. The page covers that bar, the surface and its caller classes, the rule that names a verb, the rule that admits an order and what an order guarantees, the code that parallels Gas City's, the ledger, the adapters, how commands, orders, doctor checks and the board compose the domains, the contract of `bead holds`, which answers what holds a bead, the contract of `bead stands`, which answers where a bead stands and whose move it is, and the rules a domain move follows. Read it before moving logic into gctk, adding or naming a verb or an order, adding a flag or a mode to a verb, declaring a metadata key, or deciding what holds a bead or whose move it is.
---

# gctk architecture

`gctk` is gc-toolkit's CLI, one Go binary
([services/gctk/README.md](../services/gctk/README.md)). The CLI is a product: a
documented interface that defends why it is shaped as it is and what each part
adds by existing. Each piece of pack logic that survives the move onto Gas City
is one verb of the form `gctk <noun> <verb>`, called by an agent, a hook or an
order. A noun is a domain. A domain owns its state, the only writers of that
state, and the questions asked about it. Every other piece of code asks the
domain's questions and never reads its keys.

## Scope

**Mandate.** The shape of gctk's code: the bar every element meets, the CLI
surface with each verb's caller class, intent and defense, the rule that names
a verb, the rule that admits an order and what an order guarantees, the code
that parallels Gas City's, the ledger, the adapters, how commands, orders,
doctor checks and the helm board compose the domains, the contract of
`bead holds`, where the one rule for what holds a bead lives, the contract of
`bead stands`, where the one rule for whose move a bead is lives, the rules
every domain move follows, and the debt where the built code falls short of
that shape.

**Boundaries.** Which pack logic survives at all is
[built-once-target.md](built-once-target.md)'s, and how a feature is
re-expressed on Gas City is the migration member that carries it. A warrant is
[warrants.md](warrants.md)'s. A command's flags, output and exit codes are its
own usage text, which the [README](../services/gctk/README.md) maps. The anchor
lifecycle is [state-machine.md](state-machine.md), and a rig check record's
lifetime and authority are in [architecture.md](architecture.md#the-boundary).
The board's UX is the Helm UX epic's. Gas City's own behavior is in
[docs/gascity/](gascity/README.md).

## The bar

- **Every element defends itself.** A verb, an order, a key or a package states
  the feature it adds over the native call it wraps, or the debt it contains
  and what retires it. An element that defends neither is cut. A caller class
  never waives the defense.
- **A feature is stated against the native call.** It names what the native
  surface cannot give, then what the element adds. The model is the ledger's
  rule for a wait edge: bd reports success for an edge that holds nothing, so
  the ledger checks the target first.
- **Debt is stated with its retirement.** It names what it compensates for and
  what retires it. The model is `pr record` and `pr reconcile` in
  [the re-implementation register](#the-re-implementation-register).
- **A warrant is cited only when [warrants.md](warrants.md) holds it.** A pack
  noun missing from that page has no warrant. A warrant whose member has not
  written it yet is cited as pending, with that member.

## Writes stay native, and pack logic reacts

- **No verb parallels a native act.** An act is what its caller means to do,
  such as telling a bead something. It is never the mechanism that carries the
  act out, such as a nudge to the session working the bead. An agent writes
  through the native surface, such as `gc bd update --priority`, and never
  chooses between that and a gctk verb for the same act. A gctk verb exists
  where the native surface cannot express the act, such as a raise relative to
  what a bead follows, or an arm that names the formula its start pours. Where
  the native surface carries an act in some states only, the verb carries it in
  every state. Agents are taught the verb alone, so none chooses between the two
  by the state.
- **Pack logic that follows a native write reacts through an order.** The
  order recomputes from durable state on its cadence, under
  [the rule that admits it](#the-rule-that-admits-an-order).
- **The order is the least the pack does after a write, not the most.** Where
  the pack owns the writer, the writer settles in the same act, as a hook, and
  the order stays as the backstop for the raw writes no writer sees. An order
  never replaces a synchronous settle the pack already performs.

## The surface

Every verb carries a caller class, agent, hook or order, and each class has a
registry that enumerates its consumers.

- **Agent.** An agent expresses one intent, and the verb carries out every step
  of it, so no agent strings together steps it could get wrong. The registry is
  this surface.
- **Hook.** Code injected into a workflow at a named place, which runs because a
  formula step, a patrol, a commit, a tool use or an operator's command reaches
  it. The registry is its call sites: formula steps, the doctor checks the
  doctor order runs, the git and tool-use hooks the pack installs, and the
  attach `gc-helm engage` makes for the operator.
- **Order.** Code the city runs on a schedule, an event or a condition. The
  registry is the orders set, and every order meets
  [the rule that admits it](#the-rule-that-admits-an-order).

Each verb, and each flag or mode on it, is designed from its caller's seat. The
plan that adds one lists every other command its caller could run for the same
act, native ones among them. Then it answers two questions:

1. What must the caller know to choose it over those and to use it correctly?
2. Could the command find that out itself?

What the command could find out is the command's to find, such as whether a
bead's work is running or who holds it. A design that leaves any of that to its
caller is reshaped. The arch check sends back a change that ships one
([review-arch.md](review-arch.md#the-callers-seat)). The caller chooses by what
it means to do. A flag or mode carries only what the caller alone knows, such as
the parent a placement puts a bead under.

Nothing callable is internal. A consumer outside these classes cannot be
enumerated, so nothing could hold its verb to the bar. The Go packages,
`waits`, the ledger and the adapters among them, are implementation beneath
the verbs, and a package that no verb of any class reaches is dead code.

A row's defense cell carries the verb's whole meaning. A verb gets a contract
section below only when no steward doc holds its semantics, and its row links
that section. `bead holds` and `bead stands` have one each, because no other
doc defines what holds a bead or whose move it is.

| Verb | Caller class | Intent | Defense |
|---|---|---|---|
| `gctk bead read <bead> [--full] [--db <path>]` | agent | one bead's working context in one read, for an agent orienting on it: its core, its edges, what holds it with how far each wait advances, and its children; with `--full`, what a sitting opens on: its own human gates with their answers, the conversations about it with their outcomes, its open PR's state, and its description and notes whole | bd's `show` selects no fields and returns the beads that track or wait on a bead only whole and unbounded, and Gas City reads no bead's notes, so no native read is bounded or whole ([the search](../specs/tk-xecm6uv.7/gas-city-search.md)). The verb asks the domains behind `bead holds`, `bead stands` and `pr status` through one listing of the store, and holds only the reading's own rules: which edges it names and how many, which children it counts, and which reads that do not answer leave the verdict stuck. What a caller would otherwise choose by the bead's state, it reads: what holds the bead is part of every read, and the children appear whenever the bead has any. `--full` carries the one thing only the caller knows, that a sitting is opening on the bead. |
| `gctk bead holds [--db <path>] <bead>...` | agent, hook, order | what holds each bead, in the store `--db` names or the one gc routes the first bead to: one status, the waits behind it, its own pending waits and when the last one landed, why it is in flight, its arm, and its wait edges into another store | It puts "is this blocked?" in one place, where [the census](../specs/tk-ssm8qns.2/blocked-census.md) finds 46 places deciding it by 27 rules, and it gives one consistent reading where the store's blocked mark, its close rule and its blocked listing disagree ([its contract](#the-bead-holds-contract)). A raw row read stays native, and any question about what holds a bead, or what its close waits on, is this verb. |
| `gctk bead stands [--db <path>] <bead>...` | agent | where each bead stands and whose move it is: its group in the helm board's words, the rule that placed it there, what a person owes when the bead is itself the ask, the beads that rule names, and how far the city carries it without a person | Gas City and bd answer whether a bead is ready or blocked, and name a bead's next actor only by a label a writer sets on that bead (`hold:mayor`, `hold:external`, bd's `human`), so none answers whose move a bead is from what it waits on, the pull request it carries or a conversation about it ([the search](../specs/tk-ssm8qns.28/gas-city-search.md)). The verb gives the answer the helm board's rig read gives, so an agent's read of a bead and the board cannot disagree ([its contract](#the-bead-stands-contract)). |
| `gctk bead wait <bead> --for <bead> --then start\|placement\|close\|hand-off` | agent | make a bead wait on other work, and settle what happens to it once that work lands: it starts by itself, it waits for the operator's placement, it is checked and closed, or it is handed to a named agent | bd's `dep add` writes the wait in every state and reads nothing of what follows it, though what the bead needs then turns on its state: whether something sends it already, whether its work has begun, whether intake lets it start by itself, whether it is held for placement, and whether the other bead is in another store, where an edge exits 0 and holds nothing ([the search](../specs/tk-xecm6uv.1/gas-city-search.md)). The verb asks the code that does the outcome's act what it would do with the bead, the arm for a start or the validating closer's check, writes the wait alone where that code refuses because something else already sets where the bead goes, composes the native writes the outcome needs, and takes only what the caller alone knows: the outcome, where a start goes and on what formula, why the bead waits, the close brief, and that the operator routed the work in a sitting. A run again after a stop finishes the act. What each state takes and what the verb refuses are its help's and `services/gctk/wait`'s. Agents are taught it alone for this act, and `gc bd dep remove` stays the release. |
| `gctk bead send <bead> --to <rig>/<pool> \| <agent> [--on <formula>] [--merge <strategy>] [--var <key>=<value>]... --reason <text>` | agent, hook | send a bead that exists to a pool on a formula, or to a named agent, whatever holds it | `gc sling` pours whatever holds the bead and reads no hold label, and `gc sling --no-formula` and an assignee write hand a named agent a bead even while it waits, which leaves the agent a bead it cannot act on ([the search](../specs/tk-xecm6uv.2/gas-city-search.md)). So a caller had to find out what holds the bead before it chose among a sling, a placement, a disarm and a wait, and the send finds that out itself. While nothing holds the bead, a pool's send settles its priority and slings it, and a named agent's is the arm's hand-off made at once. While a wait holds it, the send arms it. It refuses, naming the command that sends the bead instead, a bead held for placement, a bead sent already another way and whatever the arm refuses, and the same send made already writes nothing. |
| `gctk bead arm <bead>` | agent, hook | start this bead by itself on a formula once nothing holds it | One intent over gc's lower-level sling and routing calls. Gas City keeps no launch for later ([warrants.md](warrants.md#deferred-dispatch-residual)), so the arm records one: the caller states what starts and on what, and the start performs every later step. It records the formula it pours, the one named or the target's default from the city's config, so the root each start pours carries the arm's token. It refuses an arm that could never fire or would fire wrong: a closed, dispatched or non-open bead, another arm already on it, a target with no formula, and a wait edge into another store, which bd never holds a bead on. |
| `gctk bead disarm <bead> --reason <text>` | agent, hook | stop an armed bead from starting by itself | The other half of the arm's intent. It takes the bead's dispatch lock, so once it exits 0 no start has the bead in flight and none will send it, which is what lets a stop release the bead's holds after it. |
| `gctk bead start-armed` | order | start each armed bead that nothing holds any more, exactly once, and retire the arm of a bead that closed or whose work another path delivered | Gas City slings only when asked. Its `cascade-nudge-on-blocker-close` order nudges the assignees of a closed bead's dependents and slings nothing ([warrants.md](warrants.md#deferred-dispatch-residual)). The start selects by `bd ready` with the flags Gas City renders for a pool's routed demand, so it sends what the pool would serve, and holds back the `waits-for` edges and waits into another store that bd cannot judge. It sends each arm once from Gas City's own records: `gc sling`'s exit 3 when a live workflow works the bead, and the token `arm:<bead>@<armed at>` on the root each start pours, which a start searches after an earlier attempt, so a pour whose run has ended is not made again. A root Gas City stamped as a failed pour is neither: it is an attempt that failed, which the start makes again under its cap on attempts. Each start runs under the bead's dispatch lock, which `arm` and `disarm` take too, and the retire of a delivered bead covers the run another path poured, which carries no token ([deferred-dispatch.md](deferred-dispatch.md#exactly-once)). |
| `gctk bead park <bead> ("<text>" [--body <text>] \| --waiting-on <bead>)` | agent | hold everything under a bead that has not started behind one blocker that says why, and leave work in flight running | bd's defer holds the bead itself, and its children only while a date it names is in the future, and releases on that date or a person's undefer, never on a condition, and never one bead alone ([the search](../specs/tk-1tfzr71.226/gas-city-search.md#park-bds-deferred-status-and-its-gates)). A park composes bd's own gate: it files a plain gate titled with why the bead is parked and what releases it, born with its `blocks` edge, so bd holds the whole subtree, and closing the gate releases it. It adds what bd does not: it refuses a bead in flight, whose own edge would hold its merge and its close, finds the gate an earlier park filed under the same title, and says what the park holds and what it leaves running. |
| `gctk bead hold-for-placement <bead> --reason <text>` | agent | hold a bead that exists for the operator's placement, with nothing left on it that would send it | Gas City's hold is the `hold:mayor` label, which it reads and never writes, and its convention's writer, bd's `set-state`, swaps out another hold ([the search](../specs/tk-pxbnhjl/gas-city-search.md)). bd's `--add-label` keeps the other holds, but holds the bead only while it carries no arm, route or assignee, since each of those still sends it once the hold is lifted. The verb carries the hold in every state, in one write guarded on the status and the assignee it read and made under the arm's dispatch lock: the label and its note, and the removal of the arm, the route with its session pins, the assignee, and the caller's own claim. It refuses, naming the next step, what a hold would harm: a closed bead, a bead armed for its validating closer, PR-finishing work and a landing state, a live run's work, and another agent's claim. A first reaction's held exit writes its hold through the same write. A bead filed new takes the label in its create. |
| `gctk bead place <bead> (--under <parent> [--shift <±n>] \| --standalone) [--route <rig>/<pool>] [--on <formula>]` | agent | place a bead held for placement: its parent or none, its dispatch, then the lift of its `hold:mayor` | `gc sling` reads no hold, so a sling leaves `hold:mayor` on, and no write of Gas City's both dispatches a bead and lifts its hold ([the search](../specs/tk-1tfzr71.226/gas-city-search.md#place-gc-sling-and-the-deferred-dispatch-arm)). The verb makes the native writes in one order, each taking its exit, the dispatch before the lift (`Places.Place` in `services/gctk/place`), so a dispatch that fails leaves the bead in the queue, and a run again after a stop finishes the placement without a second run. |
| `gctk bead takeaway <bead> <text> [--waiting-on <bead>]... [--no-wait] [--release]` | agent, hook | record the one line a bead's handling concluded in its notes with the mark that the bead was handled, write each wait it names as an edge, and with `--release` stop the bead, or send it on to a pool (`--route`) or a named agent (`--assign`) | bd's notes hold the one-line conclusion, but nothing in bd or Gas City keeps a lasting mark that a bead was handled ([warrants.md](warrants.md#handled-mark)), and no primitive takes a bead out of play whole ([the search](../specs/tk-1tfzr71.220/gas-city-search.md)). bd's guarded update, Gas City's run cancel through `run-cancel.sh`, a plain `gc sling` that pours the pool's default formula, the immediate nudge and the session list each cover one part, and the verb composes them in the order that keeps a stop safe: the arm removed first, then the headline and the release in one update guarded on the status and the assignee it read, the wait edges, the run's end, then the sling. A refused guard is read again to settle which change it met: a bead closed since keeps its disposition and takes the headline alone, and any other change leaves the bead with whoever holds it now, with nothing written. A claim a live session holds is never taken, and its holder is asked to give the bead back. A route is refused before any write while the releasing session holds a step of a run that already works the bead on the formula the route pours, because Gas City starts no second live run of a formula on a bead and the release leaves that session's own run to close its own chain ([the search](../specs/tk-1tfzr71.255/gas-city-search.md#the-live-run-a-route-meets)). Each wait is a `blocks` edge ([component-model.md](component-model.md), I1), and the release's guards are `guardRelease` in `services/gctk/takeaway/takeaway.go`. |
| `gctk bead carrier <bead>` | hook | the open bead that carries a bead's work now, through the duplicates and supersedes edges its disposition wrote | bd writes such an edge when it closes a bead as a duplicate or superseded (`bd duplicate`, `bd supersede`, and the pack's disposition writer `bead-rehome.sh`), and no read of bd's or Gas City's follows a chain of them to the bead that carries the work ([the search](../specs/tk-qjdt90g.12/gas-city-search.md)). The walk is one definition, for the failure tracker's lookup (`gctk failure find`) and for the trackers a pre-existing mark names. |
| `gctk bead note [--notify] <bead> <note>` | agent | put a note on a bead, and with `--notify` tell whoever is working the bead now, for a note that changes what that work should do | bd's append (`bd note`) tells no one, and no Gas City primitive goes from a bead to the sessions working it, since a bead whose workflow runs reads unassigned while the run claims its steps ([the search](../specs/tk-raefwni/gas-city-search.md)). The verb composes bd's append, the run link and Gas City's immediate nudge. Agents write their notes through it, so none chooses between it and bd's append by whether the work runs. |
| `gctk bead recommend <bead> --gate <question> --sentence <text> --act <act> [<the act's flags>]` | agent | record the one course recommended on a question a bead puts to the operator: what a yes does, and the act it makes | bd's metadata write takes any value under any key and checks nothing, and no bd field or Gas City route holds a question's recommended course ([the search](../specs/tk-3d1d6p0.3/gas-city-search.md#2-recording-one-recommendation-on-a-bead)). So the verb checks the question, the act and the bead's dispatch before its one write. A cobra flag group is set by which flags a call gives, never by another flag's value, so each act's definition checks the flags `--act` names it with, and the help prints the acts from those definitions ([the search](../specs/tk-3d1d6p0.14/gas-city-search.md#4-naming-the-act-and-printing-the-acts)). A first reaction's recommend exit records through it. |
| `gctk bead accept <bead> [--var <key>=<value>]... [--dry-run [--answering <question>]...]` | agent | answer a question with the operator's yes to its bead's recommendation, and make the recommendation's act, once | `gc sling` refuses a second launch of a formula at a bead only while the first root is live, and no flag of it checks an earlier root by a caller's key ([the search](../specs/tk-1tfzr71.226/gas-city-search.md#accept-gc-slings-launch-lock)). So the acceptance runs under its own lock ([warrants.md](warrants.md#accepts-lock)), titles its root with its token, which a later run searches before it slings, and records the acceptance, its token and the act as accepted, on the question, so whoever finishes an acceptance an earlier run left makes what was accepted. bd's gate resolve exits 0 on a gate already closed, so the verb reads which answer the question took, and the first answer stands. `gc sling` also starts a formula on a bead that still waits ([the record](../specs/tk-3d1d6p0.3/gas-city-search.md#the-fault-accepts-read-works-around)), so the verb starts one only once nothing but its question holds the bead. Its dry run gives a sitting's sign-off the recommendation, what a yes does, whether the yes carries the bead on and whether Accept takes it, without spelling the record's key. |
| `gctk gate create --type <type> --await-id <work-bead-id> --blocks <conversation-bead-id>` | agent | file a gate the city closes itself on a piece of work, blocking a conversation, or find the open one the conversation already waits on for that work | bd stores a gate of any type unchecked, and neither bd's gate check nor Gas City's sweep closes a type of the pack's own, so a stay's promise is a bd gate of the pack's type `gctk:needs-review`, defined once in `services/gctk/gate`, which the landing order alone resolves ([warrants.md](warrants.md#the-stays-gate), [the search](../specs/tk-ai367om/gas-city-search.md#filing-it-gctk-gate-create)). The verb is bd's `gate create`, with bd's own flags, and the pack's checks in front, which `gate.(*Promises).Create` makes. |
| `gctk conversation handback <conversation>... [--file -\|<path> [--stay]] [--db <path>]` | agent, hook | record the hand-back a converse sitting posts on its conversation, marking the one its stay begins with, or print the hand-back each conversation records | A hand-back is prose at the end of a sitting's turn. Gas City reads a session's transcript after it ends, and nothing in a transcript marks which text is a hand-back ([the hand-back's search](../specs/tk-6sn8yea/gas-city-search.md)), and neither Gas City nor bd records which message a stay began with ([the stay's mark](../specs/tk-tnvts1x/gas-city-search.md)). The verb composes bd's metadata update with the pack's checks, which `handback.(*Recorder).Record` makes. Only the sitting knows which hand-back its stay begins with, so `--stay` carries it ([warrants.md](warrants.md#the-stays-hand-back)). The shell's readers ask the verb for the record. The verb sits under `conversation`, the noun of the bead it records on. |
| `gctk priority shift <bead> <±n>` | agent | raise or lower a bead against what it follows, and re-rank the queue, in one act | The native surface writes only an absolute priority, which carries no intent term, so the next settle reads it as drift and overwrites it. The stored shift is that term ([steering.md](steering.md#the-rule)). Its callers are sittings and the po. |
| `gctk priority settle <bead>` | hook | give a bead the priority of what it follows before anything claims or pours it | A pour copies a bead's priority once, so the bead carries its derived priority before the pour. The pack's own writers run it before they make a bead claimable: filing follow-up work, a sling, a release, and a placement. |
| `gctk priority reconcile` | order | re-settle the queued beads after raw writes no writer saw | The backstop of the shape the pack ships, ported and never replaced: the settle in the pack's writers, a rig-scoped pass every fifteen minutes that reads the queue and never the whole store, one lock per store, and the stored shift ([steering.md](steering.md#the-pass)). |
| `gctk pr summary <bead>` | agent, hook | record what the change does, for its PR's summary and title, or read the summary recorded | Gas Town's refinery fills a PR's summary from its bead's description, which is written before the work. This summary is written once the work is done, and says what the diff does. The change's subject line rides the same write as the bead's title, since the PR's title is composed from it, and a reader of a PR's text asks the verb for the summary. |
| `gctk pr compose <bead> [--edit]` | hook | the PR's conventional-commit title and managed summary region, from the bead that owns it, and with `--edit` the open PR's title and body brought to them | Gas Town's refinery titles a PR with its bead's title and writes the body once, when it opens the PR. Compose puts the type prefix the repository's title check requires ahead of the title, and keeps a marked region of the body current with the summary while leaving the text people add. The refinery's publication onto an open PR and a review run's push edit it to that composition with `--edit`, so one comparison decides each edit and the next round's lanes read the summary the round fixed, since Gas City writes no PR's text ([the search](../specs/tk-1tfzr71.211/gas-city-search.md)). `--pr` names a PR the bead does not record yet, such as one the refinery adopts from the bead's branch ([its search](../specs/tk-1tfzr71.237/gas-city-search.md)). |
| `gctk pr record <bead> --pr <url> --head <sha> --target <branch> --refinery <address>` | hook | record the PR the bead owns as pending until its merge is verified | Gas Town's refinery keeps this record (`gastown/commands/pr-merge-reconcile`), and no gastown release the city can take carries the command. The verb writes Gas Town's two writes under the store's record lock, each guarded on the status and assignee it read, so a bead that a close or another assignment reached first gets no record, where Gas Town's unguarded second write would reopen it as blocked. The second write assigns the bead to nobody, since the refinery's work on it ends there (Gas City's meaning of an assignee, [the search](../specs/tk-1tfzr71.209/gas-city-search.md)). |
| `gctk pr reconcile --refinery <address>` | order | land the PRs on the pending record: merge a ready one with its head pinned, close its bead once the merge commit is on the target, close through the disposition writer the bead of a PR a ruling retired once the PR has closed, hand to the refinery a changed head that no withdrawal and no review run holds, and a half-written record ([handover.go](../services/gctk/pr/handover.go)), pour a review run for a PR open at its validated head with no passed result there or an ask a run can take, and settle its priority as the bead's PR-finishing work, pour again a run that ended without a result and ask a person once two at one head did, mark a draft ready once the review loop has passed at its validated head, carry out the withdrawals filed on the bead, take each post on an owned PR that is feedback the city has not taken as its own ask, or as the operator's question when its author cannot write to the repository, and mark the post with the city's `EYES` once its ask or question stands, file an ask for an owned PR's red required check or its conflict, file a red-check gate where the city cannot go on, or one that names what holds an approved PR GitHub reads BLOCKED with nothing failing or still running at its head, ask GitHub to merge such a PR where it finds nothing holding it and put GitHub's refusal to a person in GitHub's words, and withdraw a gate once the PR's state leaves it moot, and before the bead of a PR that merged or closed closes, ask for the seed audit's re-render once a landing leaves the default branch's audit stale, resolve each stay's gate and request no merge of a PR an open one names (`services/gctk/pr/gates.go`), and keep each owned PR's `status:` and `held:` labels equal to what the store derives | Gas Town's refinery reconciles one record per find-work and merges nothing. The landing order (orders/pr-reconcile.toml) runs this with no agent every minute, at the order budget the city sets ([The PR watch](refinery-merge-cadence.md#the-pr-watch)). Each run reads the store once and decides every record through that read, on the GitHub read the PR watch saved on its bead, as the displays do, so a run in which no record owes an act asks GitHub nothing and writes nothing. It reads GitHub first for a merge, since a merge made in error puts work on the target, which no run takes back, and for an approved PR GitHub holds back with nothing else unmet, which reads what the PR's base asks of the merge, since the saved read holds only the PR's own side. The one-PR update re-reads the PR in full with the record lock free, and the act decides the record again under the lock on what that read saved. Every other act reads of GitHub only what it changes: a withdrawal's reads of the reviews and review threads, and a fetch of the PR's branch before a changed head goes back, since the saved read can lag a push. A withdrawal dismisses an approval only while neither its message nor an inline comment it carries is feedback the city has not taken, and closes only once its read of the reviews after the dismissals shows no approval standing on a commit without its head. The run pins the merge request to the head the evaluator judged on the re-read. It takes the records it decides and the PRs whose labels owe a write in a shuffled order, starts none past 45 seconds and stops each at 30, and holds the store's record lock for one act at a time, so two runs that overlap act on one record one after the other. An act that does not complete records nothing on the bead, where Gas Town's reconcile writes `pr_reconcile_error`, because the next run finds the same difference and acts on it ([the search](../specs/tk-1tfzr71.149/gas-city-search.md#what-runs-each-order-and-how-the-landing-order-starts-units-1-2-and-3)). It makes the draft cycle's ready transition, because a review run cannot tell whether the head it passed is the round's last, and it carries out a withdrawal where it reads the record, once the take has filed the posts a dismissal would retire. No Gas City order or command reads a PR's posts, and the PR monitor's repair bead takes none as its input ([the search](../specs/tk-1tfzr71.161/gas-city-search.md#the-act-that-takes-each-post-unit-2)), so the run takes each post itself, decided from the saved read: it files the post's ask, the form for work on a PR's branch, marks the post, and has the one-PR update read the PR's conversation again once the marks land, since a reaction moves no sign. Gas City's PR monitor reads no check's required flag, counts a cancelled check as pending and files a repair bead that a second worker takes onto the PR's branch ([the search](../specs/tk-1tfzr71.161/gas-city-search.md#red-checks-unit-5), [and for conflicts](../specs/tk-1tfzr71.161/gas-city-search.md#conflicts-unit-5)), so the run decides a red check or a conflict from the saved read: an ask the PR's review run works, and a human gate where the city cannot go on. Gas City's PR monitor names no cause for a PR GitHub reads BLOCKED and reads no rule or protection of its base, and bd's `gh:pr` gate closes only on the PR's merge, for no person ([the search](../specs/tk-9q2fryu/gas-city-search.md)), so the run reads the base itself for the gate of such a PR, and withdraws the gate once the PR's state leaves it moot. No Gas City order or command, and no pack, merges a PR GitHub reads BLOCKED or puts GitHub's refusal of a merge to a person ([the search](../specs/tk-99h9ijx.1/gas-city-search.md)), so where the run finds nothing holding such a PR it asks GitHub for the merge, which GitHub checks against every rule of the base, and files GitHub's refusal as the gate. No order trigger fires on a head with no result and Gas City's PR monitor reads no review, so the run pours each review run itself, with `gc formula cook --attach` under the record lock, and reads the runs attached to a bead from its `blocks` edges onto their roots, so it re-offers one that ended without a result with no list of its own ([the search](../specs/tk-1tfzr71.108/gas-city-search.md#pouring-a-run-for-each-head-unit-4)). An assignment alone gives a running refinery no turn, so the run wakes it ([the search](../specs/tk-1tfzr71.165/gas-city-search.md), [and for a bead a conversation or an ask holds](../specs/tk-1tfzr71.202/gas-city-search.md)). The run is where the city verifies a merge on its target, and Gas City's events name no merge landing on a branch, so the run checks the default branch's seed audit after a landing there, through the pack's renderer and its one re-audit writer. Nothing in Gas City, Gas Town or the github pack writes a PR's `status:` or `held:` label or keeps a retry for a failed write ([the search](../specs/tk-1tfzr71.149/gas-city-search.md#the-label-writes-and-no-record-of-one-that-failed-unit-4)), so each run compares the labels the one-PR update saved on each owned PR's bead with the ones `pr status` derives over the run's listing, and where they differ it writes the labels it derived, reading the PR's labels first and changing only those that differ, the comparison being the retry. Neither bd's gate check nor Gas City's sweep resolves a gate on a PR's status, so the run resolves each stay's gate itself ([the search](../specs/tk-ai367om/gas-city-search.md#resolving-it-the-packs-status-of-a-pr-read-by-the-landing-order)). |
| `gctk pr poll` | order | ask GitHub cheaply whether each PR the store's live beads own moved, and run the one-PR update for each that did | Gas City's PR monitor lists only open PRs and reads no labels, no counts of comments or reviews, no base tip and no required flag, so it misses a merge and the signs that say a PR moved, and Gas Town's reconcile reads one record's PR a call ([the search](../specs/tk-1tfzr71.149/gas-city-search.md#the-cheap-question-and-the-net-read-github-units-1-and-3)). The pass asks about each owned PR by its number, at most 50 a request with one aliased field each, so a merged PR is read too, and a pass in which nothing moved writes no bead but that of an open PR whose merge state GitHub had not yet computed. orders/pr-poll.toml runs it every minute on each rig, at the order budget the city sets ([The PR watch](refinery-merge-cadence.md#the-pr-watch)). |
| `gctk pr compare` | order | read each PR the store's live beads own in full, run the one-PR update for each part that differs from the read saved on its bead, and clear the city's labels off the PRs no live bead owns | Gas City's PR monitor lists only open PRs and reads no review decision, no review thread, no post's time and no required flag ([the search](../specs/tk-1tfzr71.149/gas-city-search.md#the-cheap-question-and-the-net-read-github-units-1-and-3)), so nothing Gas City runs sees a thread resolved, the city's reaction that answers a thread, an edit to a post that moved no sign, or a check the PR comes to require. The pass reads each owned PR by its number, at most 10 a request with one aliased field each, so each check run's required flag is read at the PR's own number, reads each list on to its end and no post's text, and writes no bead when no part differs or moved. No bead holds a PR no live bead owns, such as one whose bead closed, for the landing order to find, so the pass searches the rig's own repository for the city's labels, a page at a time until it has found 20 such PRs or the results end, and takes them off each. orders/pr-compare.toml runs it every hour on each rig, at the order budget the city sets ([The PR watch](refinery-merge-cadence.md#the-pr-watch)). |
| `gctk pr refresh --pr <url>` | order, hook | read the parts of a PR whose signs moved and save them on the bead that owns it | Nothing in Gas City, Gas Town, the github pack or bd keeps a PR's checks, reviews, threads or labels on the bead that owns it ([the search](../specs/tk-1tfzr71.149/gas-city-search.md#the-one-pr-update-saves-githubs-side-on-the-bead-unit-1)). The update is that read's one writer, in four parts that each keep the instant their read was sent, written once under the store's record lock and guarded on what it read, so an older read never replaces a newer one. Its conversation keeps each post that is feedback the city has not taken, read with the city's marks, which no Gas City read keeps ([the search](../specs/tk-1tfzr71.161/gas-city-search.md#the-saved-reads-untaken-posts-unit-2)), its checks keep each check suite at the head with its status and its creation time, which the landing order's red-check acts read, and it stamps a bead's `pr_provenance_since` in the write that saves the first conversation it reads there. A webhook's rule can call it for the PR an event names, as the cheap question's pass runs it for each PR that moved and the net's for each PR that differs. |
| `gctk pr draft <bead>` | agent, hook | return the PR a bead owns to draft before a writer of the city pushes onto it | Nothing in Gas City or its packs moves an open PR between draft and ready, and gh does with `gh pr ready --undo` ([the search](../specs/tk-1tfzr71.108/gas-city-search.md#the-draft-cycle-and-the-withdrawal-unit-2)). The verb reads the draft flag first and converts only a ready PR, so a round's first push returns the PR to draft, a later push changes nothing, and a retry or a person's toggle leaves the cycle to finish from where the PR stands. |
| `gctk pr withdraw <bead> --head <oid> --reason <text>` | agent | withdraw the approvals a material change leaves behind | Nothing in Gas City dismisses a GitHub review ([the search](../specs/tk-1tfzr71.108/gas-city-search.md#the-draft-cycle-and-the-withdrawal-unit-2)). Triage files the withdrawal as a bead that blocks the bead that owns the PR, so the evaluator holds the PR from the moment it is filed, and the landing order carries it out by each review's commit: it dismisses each approval given on a commit that does not contain the head, keeps every approval of the head or a later one, and asks a person through a gate when GitHub refuses. |
| `gctk pr answer <run>` | hook | post a review round on its PR: the head's comment, and each person's post an ask the round ruled answered where it was made, its thread resolved and the city's `THUMBS_UP` on it once nothing more is owed, the gate of a question a person's post settles closed with that post as its answer, and a person's request for changes dismissed once every point it raised is answered, after its author is asked to review again | Nothing in Gas City or its packs replies in a review thread, resolves one, reacts on a post, asks for a review or dismisses one ([the search](../specs/tk-1tfzr71.161/gas-city-search.md#the-answers-on-github-unit-4)), and the loop's check that records the run's result runs with no GitHub login, so the round's own step makes the answers, through `review-run.sh post`. Each reply opens with a line naming its ask, a mark is found by the city's own reaction, a resolve by the thread's state and a dismissal by the review's, so a post run again posts nothing twice, and each write is decided on the post's own read of the PR, read again once a reply lands, so a mark and a resolve stand behind a reply that read shows. Every post goes through `pr-post.sh`, the city's one writer of posts. Gas City reads no PR comment as a gate's answer ([the search](../specs/tk-1tfzr71.161/gas-city-search.md#a-run-behind-its-own-question-gates-unit-4)), so the post closes a question's gate with the person's post the round's ruling names, and the landing order pours the run that rules a post made after the questions that hold the bead. |
| `gctk pr push <bead> --held-by <conversation>` | agent | push a sitting's commits onto the branch of an open PR it edits with the operator | Gas City ships no push onto a PR's branch for the session that holds it: Gas Town's refinery pushes a PR's branch only inside its own patrol step, and its crew pushes straight to the default branch ([the search](../specs/tk-e70808f/gas-city-search.md)). The verb carries the sitting's one intent through every step of it. It proves the holding: the bead owns a PR on the pending record and waits on the conversation through the edge that holds the PR's merge, and the conversation is in progress under this session. A review run or another writer may work the branch meanwhile. It refuses a checkout whose origin fetches from or pushes to a repository other than the PR's, as git resolves the origin's URLs. It then returns the PR to draft by `pr draft`'s rule and pushes through the pack's one pusher under the lease, so a push another writer made is never overwritten. |
| `gctk pr status <bead>` | hook, order | where the PR stands, a value `prstatus.State` declares, with each condition not met for a PR on the pending record | Nothing in Gas City gates a merge on approval or on required checks, so the pack reads both for the status label and the board. For a PR on the pending record the status renders the pr domain's evaluator over the store as it stands and the GitHub read the one-PR update saved on the PR's bead, so the verb reads no GitHub, and the label, the rig board and the landing order run one rule over the same saved read, the landing order once more over the one-PR update's re-read before a merge. The landing order keeps the labels: each run compares the labels saved on each owned PR's bead with the ones this verb's rule gives, and writes only where they differ, so a change of any input reaches them at its next run. The landing order resolves a stay's gate on the PR's own status, which `prstatus.Own` reads. |
| `gctk pr post <pr>` | agent, hook | post the city's comment, review or reply on a PR, carrying the city's mark | Every agent's `gh` token is one bot account, so a post's author cannot tell the city's notice from feedback. The mark can, and this one writer owns the mark and the definition of which posts are feedback. |
| `gctk pr guard` | hook | refuse an agent's `gh` write outside the rig's own origin, or an unmarked post on it | Gas City scopes no agent's writes ([warrants.md](warrants.md#gh-write-containment)). The rule lives in the GitHub adapter, so gctk's own writes meet it, and the tool-use hook every agent carries applies it to the commands an agent types. |
| `gctk pr writers --repo <host/owner/name> <login>...` | hook | which of the accounts named can write to the repository, whose posts on its pull requests are work | The feedback miner, a script, files an observation only for a post by an account the landing order's take would file an ask for, so the two read one rule of whose posts count ([refinery-merge-cadence.md](refinery-merge-cadence.md#whose-posts-count)). GitHub states an account's permission on a repository (`gh api repos/<repo>/collaborators/<login>/permission`), and the verb is the take's own reading of that answer (`pr.Writers`): admin or write can, and a login that names no account cannot. Gas City reads no post's author's standing: its PR monitor's author list names whose pull requests it evaluates ([the search](../specs/tk-lt8buwq/gas-city-search.md)). |
| `gctk epic create <title>` | agent | file an epic with its contract, each field in its own key | bd's create checks hold no issue type to a metadata key, so nothing native refuses an epic filed with no hypothesis, which [epics.md](epics.md) makes the one hard gate on an epic. The verb refuses such an epic, files the contract in the create itself, and, under an epic, files a Delivery, which carries no contract. |
| `gctk epic unweighed [--rig <rig>]` | agent | each close and each latest shift of a rig's epics that no portfolio sync has weighed, oldest first | bd keeps only an epic's latest ruling in its keys, and its audit history keeps no ruling a read can rely on: the proxied store Gas City gives a new rig records each write with neither the row it found nor the fields it set ([the search](../specs/tk-h63alox/gas-city-search.md)). So the epic review stamps a shift's time in a key a later ruling leaves standing, the po's sync note marks each epic it weighs with the time the verb read the epics, which the verb prints first, and the verb answers each epic by its own mark, from one read of the rig's epics, leaving out each Delivery as the epic-close doctor reads one. A store that does not answer stops it, so a sync never weighs a list it could not read. Its caller is the po's portfolio sync. |
| `gctk epic evaluate [--rig <rig>] [--dry-run]` | order, agent | file and send the evaluation of each epic in the rig due one, or list where each epic that waits for a ruling stands with its evaluation | Nothing in Gas City starts work on a bead nobody slung, and `bd epic status --eligible-only` names the epics whose work has all closed but reads no park, no conversation and no evaluation, so the verb takes the ruling ask and the parks from the shared reader the board reads, and runs on its order's cadence. A task `gc sling` files from text carries no label, key or edge, so the verb files each evaluation with bd, its `tracks` edge and its kind in the create, then slings it by its id on Gas City's `mol-polecat-report` ([the search](../specs/tk-wmwcdlc.4/gas-city-search.md)). The dispatcher keeps only the order's own passes apart, and `gc order run` and a pass by hand pass no such gate, so a pass takes the rig's evaluation lock, which `gctk epic evaluate --help` describes, and no other pack writer files an evaluation. Its dry run writes nothing and lists each epic's state, for an agent that reads where each evaluation stands. |
| `gctk epic members <bead>` | agent | what sits under an epic or a Delivery, through its Deliveries, each bead with its close, merged commit and PR | bd reads one level of a bead's dependents by edge type (`bd dep list --direction=up --type parent-child`), and its tree walk takes no edge type, so it mixes a bead's `blocks` and `tracks` dependents in with its members (`depTreeCmd`'s flags in `cmd/bd/dep.go` at bd v1.4.2, `581c4b783230`). `bd children`, which is `bd list --parent`, also returns a bead whose id sits under the parent's and that carries no parent-child edge (`sqlbuild/filter.go` at the same tag). So the verb composes the one-level read, in `epic.Members`, and `gctk epic members --help` says what it prints. Its callers are an epic's evaluation and a review of the epic that makes its reads ([the epic-evaluation skill](../skills/epic-evaluation/SKILL.md)). |
| `gctk rig test`, `lint`, `typecheck`, `setup`, `build` | agent, hook | run a rig's check and record its result at the commit, or read that record | One consistent surface that simplifies an agent's logic, caches each result at its commit, and processes every check the same way. |
| `gctk rig pre-existing <check> --bead <bead> (--record <json> \| --commit <sha> --tracker <bead>...)` | agent, hook | mark a recorded fail of a check as red on the target too, carried by its trackers, or ask whether a bead's mark holds the fail its caller read at HEAD | A record says what a command did at a commit and never whose failure it is, and nothing in Gas City or bd records that a failing check is a known failure of the target, or answers for it later ([the search](../specs/tk-qjdt90g.12/gas-city-search.md)). The verb keeps that judgment beside the records it excuses: a mark holds only at its commit, for the very fail it judged, which a question takes from its caller and does not read again, and while a tracker it names is open, which it reads by `bead carrier`'s walk, so a tracker that closed, or a fold that moved the failure, is a store read and not something the marking agent must remember. Its writer refuses a tracker that is not open. The self-review step and the refinery's handle-failures mark, and the self-review's exit condition and a review's evidence ask. |
| `gctk rig serve` | agent, hook | run a copy of the rig's UI from a checkout, with no address for a demo capture or at an address of its own for a person, report its state, or stop it | Gas City supervises a declared service under the supervisor's origin, one process per name, and runs no app instance from a worktree on a port of its own ([the search](../specs/tk-rymdhac/gas-city-search.md#a-copy-of-a-rigs-ui)). The verb serves both consumers on one path, running the copy as the pack's demo capture runs it, inside its sandbox for a rig whose app reads the city, and ends the copy's whole process group with the copy, at the caller's stop, or through Gas City's orphan sweep once the caller's session has ended. |
| `gctk review checks` | hook, order | which checks gate a change at a commit, with the rig's index laid over the pack's | Gas City's formula check loop runs a check script and iterates, and holds no review checks. The check index and its rig overlay are the feature. The review run's steps read it at the reviewed commit, a lane for its own row and triage for the whole index. The loop's shape is the review-lane member's design. |
| `gctk review guidance <check>` | hook | the rig's guidance for a check at the reviewed commit, or the guidance a change edits | Part of the check index: a rig's guidance, read at the commit under review rather than the one checked out. |
| `gctk review passed <run>` | hook | whether an iteration of a review run passed: the loop's pass-or-iterate check, and with `--record` the run's result for the head and target it judged, with the asks it answered closed, at the iteration that ends the loop | The check script that a review formula's check loop runs after each round. It holds the pass rule over the lanes, their findings and rulings and the asks open on the bead, which the loop itself cannot, and reads only the store, since a check runs with no `gh`. Gas City's PR review and its PR monitor keep their reports per head SHA and record no pass on the bead that owns a PR, and a formula has no script step, so the check records the result as it ends the loop ([the search](../specs/tk-1tfzr71.108/gas-city-search.md#the-check-script-and-the-result-unit-1)). The result is the one the pr domain's evaluator counts, written under the store's record lock, and each ask closes with the work record Gas City's close reads. |
| `gctk review ask <bead> --reason <text>` | agent, hook | ask for a change on a PR's branch, or for a check at its next head | Gas City's PR monitor files a repair bead that is routed and poured as it is filed, a writer of its own ([the search](../specs/tk-1tfzr71.108/gas-city-search.md#asks-unit-1-unit-4)). An ask is a task bd files with its `blocks` edge onto the PR's bead in one create and no route, so the review run is the branch's one writer. An ask that waits on other beads (`--waiting-on`) carries its own `blocks` edge onto each in that same create, bd's `--deps blocked-by`, so no landing pass reads it clear before it waits ([the search](../specs/tk-h0sherg/gas-city-search.md)). The verb refuses a bead that owns no PR on the record and a check the index does not declare, and finds an ask of the same source and reason, open or closed, before it files, refusing one that does not wait on each bead the call names. The ledger's rule for a wait edge refuses the create, with nothing filed, when the ask's edge onto the bead or onto a bead it waits on would hold nothing: a bead of another id prefix than the store gives the ask, or one the store does not hold. |
| `gctk review step <bead>` | hook | what a review run's step judges: the iteration it runs in, the head that iteration judges and the change triage reads there, and for triage's read whether the run must stop | Gas City records a step's iteration (`gc.attempt`) and the vars a run was poured with, and says neither which head a later iteration of a check loop judges nor what changed since the last head that passed. The verb derives both from the steps' outputs and the results on the bead, and its `--stands` form stops a run whose vars do not name the bead's record, or whose PR is no longer at the head the iteration judges, with no result. |
| `gctk review output <bead> --file <path>` | hook | check the output a run's step wrote, before the step writes it | Gas City keeps a step's `gc.output_json` as written, and reads it only for a fan-out's items, so a slip shows only once the pass rule reads the output as not written, which spends an attempt, or a fan-out cannot read a triage output's checks, which stops the run. The verb checks the output in the run's shape and against the run's facts, and carries the guidance-edit guard on a correctness approve. The write stays native. |
| `gctk review comment <run>` | agent | the head's one comment: every lane's verdict there, its findings and how the round ruled each, and each ask the round took | Gas City's PR review posts one lane's report per head SHA and runs no loop ([the search](../specs/tk-1tfzr71.108/gas-city-search.md#the-runs-formulas-unit-3)), and nothing renders a loop's lanes and rulings. The comment carries every lane's verdict at the head, approvals included, and each point's answer as what the head carries for it. The round's post, `gctk pr answer`, posts it through `pr-post.sh`, the city's one writer of posts. |
| `gctk review look <step> [--file <path>]` | agent | a review run's fresh look: what it reads of the whole review, and with `--file` the record of what it wrote | Gas City's checked step ends a loop early only through a member's hard failure, which runs no check, and counts a review's rounds by attempt alone, so nothing reads a review's rounds as an account, or puts one that is not converging to a person ([the search](../specs/tk-vdyedm5/gas-city-search.md)). The read prints the run's account, every round's findings and rulings, the PR's earlier runs and the review's rules that changed on the PR's target. The record checks the look's output, files a stop's question as a human gate, and gives the step its output and, for a stop, Gas City's hard failure record, which ends the loop through Gas City's own exit. |
| `gctk memory due [--limit N \| --count]` | hook | the agent memory notes due for the feedback distiller's judge, oldest first | Claude Code keeps memory notes with no lifecycle and documents no command that prints where a session's memory is ([the search](../specs/tk-zlot608.8/gas-city-search.md)). The verb asks Claude Code itself in each rig's checkout and the city's root, reads each directory against its list, which stands on its warrant ([warrants.md](warrants.md#memory-note-waits)), and hashes a note's body alone, so neither a Claude Code save nor a recorded use brings a note due. |
| `gctk memory apply <decisions>` | hook | record the judge's decision on each memory note it judged | bd's waits hold only an issue, and a note is a file ([warrants.md](warrants.md#memory-note-waits)). The verb records a note's wait or its next date on the list, keeps a dropped note's text before it removes it, acts only on the text the judge read, and takes out the pointers to a note it removed from the index and the collection notes. |
| `gctk memory settle` | hook | end each memory note's wait that is done | Nothing in Gas City ends a wait that holds a file. The verb reads the beads notes wait on through the ledger, one read per store, then one more for each pattern's follow-ups and each integration branch's landing bead it has not read, removes a note whose fix reached its repository's default branch, by the merge record and `git merge-base --is-ancestor`, an integration branch's landing bead followed, makes due a note whose wait ended with no fix, and keeps one finding through `patrol-finding.sh` for a place Claude Code names no memory directory for and another for the links to removed notes it leaves. |
| `gctk memory links` | agent | each link to a removed memory note that a settle leaves, by file and line as the files stand | A finding's recurrence through `patrol-finding.sh` keeps only the head of its changed text, so the links a settle leaves now cannot ride the finding it files. Claude Code checks no link in its memory files, and nothing in Gas City reads them. The verb reads each memory directory and the intake's record of what it removed, takes no lock and writes nothing, and exits 1 while a link stays, so whoever edits the lines can see the last one go. |
| `gctk distiller start` | order | start the city's one feedback distiller run in the pack's home rig, the rig whose checkout holds the pack, unless one is open there | Gas City registers a pack's order once per importing rig or once for the city, and only the city's config picks the rigs an order runs in, while a formula order of city scope pours into the city's store, where a rig's pool does not reliably claim it ([the search](../specs/tk-zlot608.13/gas-city-search.md)). So the city's order runs the verb, which finds the home rig by the `pack.toml` its checkout holds and the rig's polecat pool by `gc agent list`, and slings the formula with `gc sling`, which pours the run in that rig's store. Each pass reads the rig list, the roster, each rig's `pack.toml` and the home store's live roots of the formula. It slings only while no live root Gas City stamped as a run of the formula is there, so an open run, however it was poured, holds the next. A read that does not answer, a second rig holding the pack and a pool that is not one each sling nothing. The dispatcher keeps the order's own passes apart, and `gc order run` and a start by hand pass no such gate, so the start takes a lock of its own without waiting, `distiller-start.lock` beside the dispatch locks in the city's `.gc/runtime/packs/gc-toolkit`, and holds it from before its read of the store to the sling's end. Of starts that overlap, the one that holds it reads and slings, and each other starts nothing. No other pack writer pours the formula, so every writer of a run takes that lock. |
| `gctk reaction check <bead>` | hook | whether this run may still react to its subject | A subject's state can change between its reaction's sling and the claim of its step. Gas City retires a run whose subject closed or took an assignee before the claim and checks nothing else then, so the check, the reaction's first act, applies the sling's refusals again. |
| `gctk reaction sling <bead>` | agent, hook | sling a first reaction on a bead nobody has decided on, through the rig's proactive pool | `gc sling` pours on a bead whatever already speaks for it, such as a hold label, a human gate, an assignee or a live run of another formula. The verb refuses a bead whose next move is someone's, and leaves a second live reaction to `gc sling`'s own refusal. |
| `gctk reaction sweep [--dry-run]` | order, agent | sling a first reaction at each bead in the rig its filer marked for one | Nothing in Gas City starts work on a bead nobody slung, and its work query offers only routed work, so the sweep runs on its order's cadence. Its dry run shows an agent what a sweep would take. |
| `gctk reaction unmarked [--rig <rig>]` | agent | list the open beads filed with no mark a first reaction reads, which nothing else claims | bd's ready read selects on a key's presence and a label's exact text, not on their absence or a label in any case, and Gas City names the live runs of one bead at a time ([the search](../specs/tk-qy1fm8q/gas-city-search.md)). The verb filters bd's ready read by the marks and by the keys machinery carries. |
| `gctk reaction dispose <bead> --disposition <exit>` | agent | take one of a first reaction's exits on its subject: route it, recommend an action, hold it on its wait, hand it to a validating closer, or put it to the operator | One intent over the native writes each exit makes. It applies intake's rule ([steering.md](steering.md)). |
| `gctk session title` | agent | give a session a title its record and its terminal show | `gc session rename` writes only the title on Gas City's record. An agent's terminal shows the name the agent's own `/rename` sets, typed into its input box, so the verb renames the session and has Gas City type `/rename <title>` into it through `gc session submit`, for Claude Code and Codex alike. |
| `gctk session kill-guard` | hook | refuse a shell call an agent types that kills processes picked by their name or command line | Every session runs as one user on one host, so `pkill` and `killall` reach other sessions' processes and the caller's own. Gas City sets no rule on what an agent's shell runs ([the search](../specs/tk-73z7kto/gas-city-search.md)), and Claude Code's permission rules refuse a command with fixed text of their own, which cannot tell the agent how to stop a process it started. The tool-use hook every agent carries runs the verb, so the refusal names the ways: the task stop, and the pid or process group the agent recorded. |
| `gctk session docs-reminder` | hook | remind a polecat that has just saved docs prose to name the code it describes instead of retelling it | The standard sits in the polecat's prompt, and polecats still retell code in the docs they write, while the same check read at the moment of the write stops it ([the search](../specs/tk-fig1vfx/gas-city-search.md)). Gas City sees no tool call an agent makes. Claude Code's path-scoped rules match paths relative to where a session starts, and its record of the files a Bash command changed covers only that directory's repository, while a polecat writes in a worktree outside its home. So the polecat's overlay runs the verb as a PostToolUse hook, and the verb reads a save from the call itself. |
| `gctk session beacon` | hook | print the line Gas City opens a session's context with, once a compaction has summarized it away | Gas City prints a session's beacon only on `gc prime --hook`'s SessionStart path, and its Claude hooks run that path on a start alone. Run after a compaction, the path would also take and archive the auto-handoff mail the PreCompact hook has just sent, add the unread mail and the step reminder, and print nothing for a session outside the states its live-session proof accepts ([the search](../specs/tk-j43p5ye/gas-city-search.md)). So the verb prints the line alone, in the shape Gas City's hook prints, naming the session and the city as that hook names them ([the register](#the-re-implementation-register)). Each Claude agent's overlay runs it in a SessionStart hook matched on `compact`. |
| `gctk session detach-when-ended <conversation> --session <id>` | hook | detach the terminal it runs on from a converse sitting once the sitting has ended, and detach nothing else | Gas City refuses to stop a session while a client is attached to it, and nothing in Gas City or tmux detaches a client once its session has acknowledged its stop: `gc session` attaches and has no detach, and `gc runtime drain-ack` writes only the session's metadata ([the search](../specs/tk-v37wefz/gas-city-search.md)). So a tab left on a finished sitting holds its session until someone presses a key. The verb ends a sitting by two records: the acknowledgement Gas City keeps in the session's tmux environment, and the conversation's own status in its store. It detaches only the client on its own terminal, while that client shows the sitting's session, and stops, closes and kills nothing, so Gas City's own stop goes ahead once no client holds the session. `gc-helm engage` runs it beside each attach of its tab, and stops it once the attach returns. `MarkEvery` and `ConversationEvery` in `services/gctk/session/detach.go` set how often it reads each record. |
| `gctk session waiting-on` | hook | mark a converse sitting's tmux session with who it waits on, the operator or work, for the tab's status tool | Gas City publishes no session's wait: program status carries a program's own report, with no state for waiting on work, and is off in this city, no command writes a session key a pack names, and a registered wait reaches nothing in tmux ([warrants.md](warrants.md#who-a-sitting-waits-on), and [the search](../specs/tk-tpjra28/gas-city-search.md)). The Claude converse sittings' overlay, `overlays/converse-compact`, runs it. |
| `gctk seed render` | hook, order | render every agent's prompt and every formula's recipe into the audit under `generated/seed-audit/` | Gas City renders one prompt or recipe on demand and keeps no copy. The audit keeps them all in the tree, so a PR's diff shows what each agent will receive. It writes only the output it owns, which is what lets an order run it. |
| `gctk seed check` | hook | whether the render is current | The pre-commit hook and a doctor check read it, so a stale audit is caught before it lands. |
| `gctk dolt reclaim` | order | reclaim each store at or over the reclaim line | The reclaim line is a store's on-disk noms size of `GC_DOLT_RECLAIM_THRESHOLD_MIB`, 2048 MiB by default, the size at which Gas City's `dolt-noms-size` doctor check warns. The supervisor runs no Dolt GC, and scheduled compaction skips a store under its commit threshold ([warrants.md](warrants.md#dolt-reclaim)). |
| `gctk doctor run --accepted <file>` | order | run gc doctor once and record the run as one event: each check that fails and since when, each the run did not measure, each the operator accepted, and each monitor order's last good run | Gas City keeps no doctor result: `gc doctor --json` prints its report and stores nothing, and the supervisor's API serves no doctor route ([the search](../specs/tk-1tfzr71.158/gas-city-search.md#the-doctor-order-gctk-doctor-run-and-its-event)). So the verb records each run with `gc event emit` as one `gc-toolkit.doctor.ran` event, and the event log is the record. It adds what no primitive does. Each failing check carries the time it first failed and its streak, the runs in a row that measured it failing, from the previous run's event, so a reader can show only what two runs found. A run that did not complete, or did not measure a check, adds to no streak and ends none, as its help says. The checks `doctor/accepted.toml` names are marked accepted, which `[doctor]` config cannot express. Each monitor's newest `order.completed` is read from the events, because the city deletes a closed order-tracking bead. It runs `gc doctor` with no `--fix` under a deadline, and writes no bead. |
| `gctk session progress [--act]` | order | find each pool seat that prints but has stopped writing, and record them as one `gc-toolkit.seat-progress.stalled` event, or with `--act` file a patrol finding for each | Gas City's work ladder paces only a quiet pool seat, and nothing in Gas City reads a session's own writes ([the search](../specs/tk-1tfzr71.158/gas-city-search.md#gctk-session-progress)). The verb judges each busy pool seat by its newest write as the identity its claim is assigned to, in the claim's store and the city's. `Bound` and the `From` constants in `services/gctk/session/progress.go` set how long a seat may go silent and what its silence counts from. Run plain it writes no bead. `orders/seat-progress-report.toml` runs it with `--act` on the look's event. Gas City tells an exec order nothing of the event that fired it, so the act reads the seats again, and `Report` (`services/gctk/session/report.go`) files what it finds. |
| `gctk session prompt-alert` | order | mail the escalation recipient once about each prompt a pool seat waits at that Gas City escalated the seat for, and once when the prompt clears | Gas City records each prompt a session waits at as `session.pending` and its clear as `session.pending_cleared`, and its work ladder records `work.escalated` with reason `nudge_refused` when a pool seat refuses its nudges at one, about hourly while it stays up, and nothing in Gas City mails any of them: only the dashboard and its pending read show them, to someone already looking ([warrants.md](warrants.md#prompt-alert), and [the search](../specs/tk-npkp7mk.7/gas-city-search.md)). The verb mails the escalation recipient once about each escalated prompt and notes its clear once, through `gc mail send --dedup`, and its ledger keeps each prompt whose mail is still owed, because `--dedup` suppresses a send only while the earlier message is unarchived, and core's `escalate.sh`, whose incident keys throttle by time, cannot be reached from another pack's order. orders/prompt-alert-on-escalation.toml and orders/prompt-alert-on-clear.toml run it on each escalation and each clear, so Gas City's hourly escalation is its cadence. It retires once Gas City mails its escalation recipient when it escalates a seat at a prompt. |
| `gctk refinery next` | hook | print the one item a refinery session takes next, as the work query the session's `gc hook --claim` claims through, and leave no bead it passes over as demand that starts a session for nothing | Gas City starts an on-demand session for work assigned to it that is ready or in progress, and a session claims through its agent's `work_query`, whose default takes only work bd reads ready. The refinery takes a PR's bead past a conversation or an ask that holds only its merge, and passes over a bead whose branch another open bead writes ([the search](../specs/tk-1tfzr71.242/gas-city-search.md)). The verb is that search as the refinery's work query. It makes a bead it passes over wait on the bead that writes its branch, and puts a claim something holds back to open, so what Gas City counts as the refinery's demand is what the search takes. |
| `gctk refinery land <bead>` | hook | land the bead the refinery prepared and gated, through the pack's `refinery-land.sh`, and start nothing while another land of the bead runs | Gas Town's merge-push lands inline and holds nothing for the bead, Gas City's per-bead lock guards only its own launches, and Claude Code refuses a rerun of a command it moved into the background only when the text and the directory are the same ([the search](../specs/tk-a8bm08l/gas-city-search.md)). Claude Code moves a land that outlasts its timeout, or that a message arrives during, into the background, and the session then judges for itself whether the land still runs. The verb answers from the land's own state: it runs the script under a lock on the bead ([warrants.md](warrants.md#the-land-lock)), and refuses a second land of the bead with an exit of its own that names the land that runs. `Land` in `services/gctk/refinery/land.go` holds the lock and the run, and every decision of the land stays the script's. |
| `gctk refinery stuck [--act]` | order | find each refinery handoff that has sat unprepared past the bound with nothing holding it, and record them as one `gc-toolkit.refinery-queue.stuck` event, or with `--act` file one patrol finding for each refinery that holds them | Gas Town's check-refinery nudges the refinery and mails a report of the queue, and doctor's `pool-idle-routed-work` reads the routed work a pool leaves, not a refinery's assigned queue ([the search](../specs/tk-1tfzr71.158/gas-city-search.md#gctk-refinery-stuck-and-gctk-mail-finding)). The verb reads each rig's queue at the identity of the refinery `gc agent list` names for that rig, and asks `bead holds` what holds each handoff past the bound, which `Bound` in `services/gctk/refinery/refinery.go` sets. Run plain it writes no bead. `orders/refinery-queue-report.toml` runs it with `--act` on the look's event, and the act reads the queues again, for the reason the seat act reads its seats again, and `Report` (`services/gctk/refinery/report.go`) files what it finds. |
| `gctk mail finding <mail> --key <key>` | agent | file one mail as a patrol finding, and archive the mail | `gc mail` reads, peeks, archives and marks mail, and turns none into a record ([the search](../specs/tk-1tfzr71.158/gas-city-search.md#gctk-refinery-stuck-and-gctk-mail-finding)). Which mail the witness files this way is its prompt's to say (`agents/witness/prompt.template.md`), and `Finding.File` (`services/gctk/mail/finding.go`) files it. |
| `gctk branch bring-current <bead> [--here [--target <branch>] \| --waiting-on <bead>...]` | agent, hook | bring the branch of a bead current with its upstream, a PR's branch or an integration effort's, or hand the branch to the agent that works it | Neither Gas City nor Gas Town keeps a branch current: Gas Town's refinery rebases a branch only as it lands it, `gc convoy land` runs no git, and GitHub's update-branch and merge-a-branch merge on the server, where no worker can resolve a conflict ([warrants.md](warrants.md#requests-to-bring-a-branch-current)). The verb is the one merge every caller runs, a fast-forward when the branch holds nothing its target lacks and otherwise a merge of the target, never a rebase. One worker works a branch at a time, so whoever works it merges. With `--here` the caller merges in its own checkout, where a conflict stays for it and its own push carries the merge. Otherwise the verb finds the worker itself: the PR's review run, through an ask, when the PR is on the record, or the rig's refinery, through a request, when the refinery holds the bead. How the refinery works a request is `branch.Branches.Work`'s. `--target` and `--waiting-on` carry what only the caller knows: an upstream other than the bead's, and work that must land first. |
| `gctk town land <bead>` | hook | land the change a town bead's question showed, once the operator's answer lets it land, on the live city root and the town repo's origin | Gas City has no landing of a commit in a city's live checkout: its direct-commit formula pushes to the origin and leaves the checkout, and nothing in Gas City refreshes one ([warrants.md](warrants.md#the-town-landing)). The verb is the one landing its callers run, the town pool's landing formula and the operator's terminal for a change with a run, so the landing reads the answer, the root and the origin itself and none of it is left to its caller. What lands, in what order and on which refusal is `Landing.Land`'s, in `services/gctk/town/land.go`, and `gctk town land --help` prints its exits. |
| `gctk deployment report --rig <rig> [--environment <name>]` | order | report a rig's run of failed deployments to an environment as one patrol finding in its store, and clear its situation once a deployment succeeds | Gas City reads no deployment, and bd's `bd github` syncs issues alone ([the search](../specs/tk-vkio7qb/gas-city-search.md)). GitHub keeps each deployment's status, but nothing in the city reads it, so a deployment that fails is seen only by someone who opens the host. The verb reads the environment's newest deployments in one GitHub call, decides from the newest finished one, and files, notes or clears the finding through `patrol-finding.sh`, which dedups it on its key and slings its first reaction. Its text is made from the run alone, so a pass that finds nothing new only counts on the finding. |
| `gctk actions track --rig <rig> [--dry-run]` | order | file a tracker for each workflow failing on a rig's default branch, which sends it to be fixed | Gas City reads no run of a branch's workflows: bd's `gh:run` gate waits on one named run, and Gas City's PR monitor reads open pull requests ([the search](../specs/tk-t9bp1h5/gas-city-search.md)). So a check that fails only in GitHub's CI is seen by nobody until an agent asks about it. The verb files through the `failure` domain, the pack's one record of a failure on a base branch, so a failure it finds and the same failure a merge gate or a pre-flight finds reach one tracker, held or worked. Its write is guarded by the filing lock that domain takes for every filer ([the rule that admits an order](#the-rule-that-admits-an-order)). `gctk actions track --help` states which run decides a workflow and which failed runs a closed tracker still covers. |
| `gctk failure key (--test <function> \| --target <path> \| --lint <linter>)` | agent, hook | the key that names a failure already red on a base branch, never its wording | No native call names a failure: bd matches a title, and two agents title one failure two ways. `Keys` in `services/gctk/failure/key.go` derives the key from the failure, never its wording, so two gates that meet one red reach one key, and the tracker's stamp outlives a retitle. |
| `gctk failure find <key> [--closed-after <date>]` | agent, hook | the bead that tracks a failure's key, or the key's tracker closed since a date | `bd list` matches the stamp on a live tracker but cannot reach the live bead a fold moved a closed tracker's failure to. The lookup, `Find` in `services/gctk/failure/find.go`, follows the carrier's walk to it, so a fold cannot hide the tracker. |
| `gctk failure file <key> --message <text> [--summary <text>]` | agent, hook | file a failure's tracker, sent to be fixed, or name the bead that tracks it already | A create and a sling are two acts, and a sling that fails, or a filing stopped between them, leaves the tracker filed and sent nowhere, which every later lookup finds live. The filing, `(*Filer).File` in `services/gctk/failure/file.go`, composes the arm in place of the sling ([warrants.md](warrants.md#deferred-dispatch-residual)), so the deferred-dispatch order sends the tracker and tries again after a sling that fails. |
| `gctk scenario check <dir>... [--record <path>]... [--bead <id>]...` | agent | check a lesson's scenario before the push that publishes it: refuse each run of eight words it shares with what its builder read that no public source it names holds, a task that shares one with the passage its failing proof marks, and a secret | Gas City holds no check of text against a private source and no secret scan, and the pack's `rig-mentions.sh` lists another rig's names, not a private passage ([the search](../specs/tk-zlot608.22/gas-city-search.md#what-each-need-found)). A scenario is committed to a public repository, so its first push cannot be taken back. The verb compares each scenario with the records and beads its builder read, reads the public sources it names with `git` and `gh`, and runs gitleaks, an established scanner, at a pinned version through `go run`, outside gctk's build. |
| `gctk scenario run` | order | run each lesson scenario that is due again, and file what its check found: an observation for a mistake that came back, a task to repair a judge that failed its proofs, and an observation for a rule a new model no longer needs | Gas City runs an order on a cooldown and holds no eval, and promptfoo runs an eval and keeps its results but decides nothing of a check: when a scenario is due, what its check owes, or what the results mean ([the design's search](../specs/tk-zlot608.22/gas-city-search.md#what-each-need-found), [the build's](../specs/tk-zlot608.26/gas-city-search.md)). The verb keeps no record of its own. Each pass reads every check from promptfoo's store, by the commit and kind its evals are tagged with and the model each ran on, so a pass stopped part way leaves only evals, and the next pass runs what is still owed. Each run a check owes is a new eval of the scenarios and the side that owe it, since promptfoo's resume and its filters for failing and errored runs rerun more than they were given ([measured](../specs/tk-zlot608.26/gas-city-search.md#tools-beside-gas-city)). It files through the ledger, an observation once for each provenance and category and a repair task once while one is open, and declares in Gas City's outcome file the work a pass that exits 0 left. A lock keeps a pass started by hand from overlapping the order's. |
| `gctk scenario list` | agent | each lesson scenario's last check, whether it is due and why, and the suite's figure | promptfoo's `list evals` names evals, not checks, and nothing in Gas City reads one, so neither says which check a scenario is on, whether it is due, or how the share of failing runs moved. The verb reads what `scenario run` reads and writes nothing, so what it prints is what the next pass acts on. |
| `gctk mail notify --agents <names>` | order | request a turn for each named agent's session that holds unread mail no notice will tell it of | Gas City requests a recipient's turn only when the sender passes `--notify`, and the API's send and reply, which the dashboard uses, cannot ask for one ([warrants.md](warrants.md#mail-wake), and [the search](../specs/tk-qpnzxnj/gas-city-search.md)). The verb reads the sessions of the named agents that can wake, their unread mail and the notices still queued for them, and sends one wait-idle `gc session nudge` naming each new message's sender, so mail from any sender requests the turn. Its ledger keeps each message nudged for while the message stays unread, so a pass that runs again on the same mail requests no second turn. orders/mail-notify-on-send.toml and orders/mail-notify-on-reply.toml run it on each send and reply, and orders/mail-notify-reconcile.toml on a cadence, which recovers mail whose event's run failed or never came. It is debt: once a Gas City release wakes a session on its mail, as gastownhall/gascity#1966 rules it will, the verb retires with its orders. |
| `gctk version` | hook | the revision this binary was built from | The build stamps one hash over gctk's inputs, services/gctk and the root go.mod and go.sum, so a doctor check can tell whether the deployed binary is the one the checkout builds. |
| `gctk lifecycle transition <bead> --to <value>` | hook | write a bead's `merge_result` outside the pending record, with the work record a landing writes | Gas City's `bd update` writes the fields. The verb composes into that one update the rules `lifecycle.sh`'s callers share, which `cmdTransition` in `services/gctk/internal/cli/lifecycle.go` applies. It checks no edge between values, and the doctor checks the beads after the write. |

What each noun owns:

- **`bead`:** the arm record on a bead armed to start by itself, and a bead's
  takeaway: the headline its handling concluded and the mark that it was
  handled, which the `takeaway` package writes.
  A park, a placement, a send, a note and a wait write only native state and
  the arm: a gate with its `blocks` edge, a wait's `blocks` edge, a parent, a dispatch,
  a label's add or lift, and the bead's notes.
  The carrier reads only native state: the duplicates and supersedes edges a
  disposition closes a bead with.
- **`priority`:** the derivation, which is a bead's shift and the computed bd
  priority of every bead that follows another, its poured workflow's included.
  The field itself is bd's. The derivation is a feature: work takes the
  priority of the epic it belongs to, a raise of specific work is a stored
  shift, and code computes both rather than a prompt. It stands on its warrant
  ([warrants.md](warrants.md#priority-following)).
- **`pr`:** a bead's PR summary, the title and managed summary region of its
  PR, Gas Town's pending-through-merge record on the bead that owns the PR,
  with the branch the bead's work is on and the store's record lock that each
  writer of the record takes, the withdrawal of the PR's approvals that triage
  files, and the GitHub read the one-PR update saves on that bead when the PR
  moves.
  The read is GitHub's facts about the PR, in four parts that each keep the
  instant their read was sent, over which the evaluator's rule decides for the
  displays and for the landing order without reading GitHub, and it holds no
  answer. It stands on its warrant
  ([warrants.md](warrants.md#saved-github-read)).
  The noun starts
  from Gas City's own PR concept. Gas Town's refinery opens a PR
  with a title and a body taken from its bead, Gas City's PR monitor and
  `gc github pr backfill` read a PR's readiness when something runs them, and
  a `gh:pr` gate resolves when its PR merges. A pr verb is only what those
  leave out.
- **`epic`:** the contract an epic is filed with, its fields' keys in
  `lifecycle/lifecycle.toml`'s `[metadata.epic_stewardship]`, the question of
  which closes and shifts no portfolio sync has weighed, which it reads from
  the ruling's keys, the shift's time and each sync's mark there, and the
  evaluation of an epic that waits for its ruling. Of the epics that
  `standing` gives the `ruling` ask, on the epic or on one of its Deliveries,
  it answers which are due an evaluation and where each one's evaluation
  stands, which the po's portfolio sync and the board read. It files the
  evaluation of each epic due and sends it to the rig's pool.
- **`rig`:** actions specific to, or on, the rig an agent works in. The check
  records are the first: the records under the rig clone's git common
  directory, their copies on beads, and the pre-existing marks on beads that
  excuse a recorded fail. Beside them is the record of each copy of the rig's UI
  that runs.
- **`seed`:** the rendered audit under `generated/seed-audit/`.
- **`review`:** a review run's result on the bead that owns a PR, in
  `review_results`, which the pr domain's evaluator reads through its reading
  face, and the checks an ask sends back, in `review_checks`. The check index is
  config in the pack and the rig, and what a run judged is in its steps' outputs,
  which Gas City keeps on the run's beads, in the shape the review domain
  declares and checks.
- **`memory`:** each memory directory's list, the units the judge kept with the
  bead each waits on or the day it is next due, and the text of each unit it
  removed, under the pack's state directory and keyed by the SHA-256 of the
  directory's real path. It owns no key on a bead: it reads the distiller's
  `task_kind`, `proposal_bead` and `eng_bead` read-only, and a landing through
  the pr record's reading face. Its bead writes are the patrol findings
  `memory-intake.places`, for the places Claude Code names no memory directory
  for, and `memory-intake.links`, for the links to removed notes a settle
  leaves, which it files and clears through the runtime adapter's
  `patrol-finding.sh`.
- **`distiller`:** the start's lock, `distiller-start.lock` in the city's
  `.gc/runtime/packs/gc-toolkit`, which each start holds from its read of the
  home rig's store to its sling. It reads the rig list, the roster, the
  `pack.toml` each rig's checkout holds, and the stamps Gas City writes on a
  run's root at the pour, and its one write is a sling.
- **`reaction`:** nothing of its own. A reaction is a Gas City run of
  `mol-first-reaction`, and each record its exits leave has another owner: the
  human gate and the hold label are Gas City's, the headline is the takeaway's,
  the arm is `bead`'s, and a recommend exit's recommendation is
  `recommendation`'s.
- **`recommendation`:** the one course recommended on a question a bead puts to
  the operator, in `gc.recommendation` on the bead, and an acceptance's input on
  the question it answers, in `gc.acceptance`, under the acceptance lock,
  `accept-<bead>.lock` in the city's `.gc/runtime/packs/gc-toolkit`, which each
  Accept holds from its live read to its last write
  ([warrants.md](warrants.md#accepts-lock)).
- **`doctor`:** the record of each doctor run, the `gc-toolkit.doctor.ran` event,
  which `doctor run` alone records, and the shape of its payload. The accepted
  file it reads, `doctor/accepted.toml`, is config in the pack, and a PR the
  operator approves is the ruling on each entry.
- **`session`:** the record of each seat-progress look, the
  `gc-toolkit.seat-progress.stalled` event, and the shape of its payload, and
  the prompt alert's ledger, `prompt-alert.json` in the city's
  `.gc/runtime/packs/gc-toolkit`, which keeps each escalated prompt whose alert
  or note is still owed, with the lock every pass holds while it reads and
  writes the ledger, `prompt-alert.lock` beside it. The seat-progress act's one
  bead write is a patrol finding, which it files through the runtime adapter. A
  session's state and its title are Gas City's record and the agent's own
  terminal, and each prompt, its clear and each escalation are Gas City's events.
  The detach keeps nothing of its own: the acknowledgement it reads is Gas City's
  session metadata, the conversation is the converse agent's bead, and its one
  act is a tmux detach that writes nothing.
- **`conversation`:** a converse sitting's hand-back on its conversation, the
  text and when it was recorded, and the mark that names the hand-back a stay
  began with and the stay's gate, which the `handback` package declares.
  Whether a staying sitting has spoken since its stay began is
  `handback.SinceStay`'s rule, which `person.Stays` reads. The
  conversation is the converse agent's bead, the stay's gate is `gate`'s, and
  the comment the conclusion draws is `pr-sitting-comment.sh`'s.
- **`branch`:** a request to the rig's refinery to bring a branch current,
  which names the bead whose branch it is in `bring_current`. The branch, its
  target and its merge strategy are `pr/record`'s keys, and the ask it files
  for a PR's branch is `review`'s.
- **`refinery`:** the record of each queue look, the
  `gc-toolkit.refinery-queue.stuck` event, with the shape of its payload, and
  the land lock, `land-<bead>.lock` in the city's
  `.gc/runtime/packs/gc-toolkit`, which each land holds while its script runs
  ([warrants.md](warrants.md#the-land-lock)).
  Its act's one bead write is a patrol finding, which it files through the
  runtime adapter.
- **`deployment`:** nothing of its own. It reads each deployment from GitHub
  again on every pass, and its one bead write is the patrol finding
  `deployment.<environment>` in the rig's store, which it files, notes and
  clears through the runtime adapter's `patrol-finding.sh`.
- **`scenario`:** the stamp `scenario_repair`, which names the scenario whose
  judge a repair task repairs, and the pass's lock, `scenario-pass.lock` in the
  city's `.gc/runtime/packs/gc-toolkit`, which each pass holds for its whole
  run. A check's runs are promptfoo's evals in the city's `.gc/scenarios`, with
  what each ran under in its tags and its model variable, which every pass and
  every list read again. A pass's observations are filed through the
  `observation` package, which declares the keys an observation carries. The
  check before a push reads a scenario's files, the records and beads its
  command names and the public sources the scenario names again on every check,
  and writes nothing.
- **`actions`:** nothing of its own. It reads a rig's runs from GitHub, and the
  closed trackers of a failing workflow's key from the rig's store, again on
  every pass, and its one bead write is that workflow's tracker, which it files
  through the `failure` domain.
- **`failure`:** the stamp `failure_key`, the key of the failure a tracker
  tracks, and the store's filing lock, `preexisting-failure.lock` in the
  store's `.beads` directory, which each filing holds from its lookup to its
  create. A tracker's arm is the `bead` noun's record, which the filing writes in
  the create through that record.
- **`mail`:** the notify ledger, `mail-notify.json` in the city's
  `.gc/runtime/packs/gc-toolkit`, which holds each unread message its pass has
  requested a turn for, and the lock every pass holds while it reads and writes
  the ledger, `mail-notify.lock` beside it. Each message, its mailbox and its
  read mark are Gas City's, and the pass's one write outside its own files is a
  nudge. `mail finding`'s one bead write is a patrol finding under the key its
  caller names, which it files through the runtime adapter.
- **`dolt`:** nothing.

What gets a verb:

- **A verb carries an intent that survives the migration onto Gas City.** An
  intent the migration retires gets no verb, because porting it would carry it
  forward. The exceptions are `bead holds`, which is the proof's and defends
  itself, and the commands gctk holds now, below.
- **A verb is wrong if its caller still needs a script** to turn its intent
  into action.
- **A migration member fixes the verbs of a feature it reshapes,** in its own
  design. The verbs above for such a noun are the intents its callers express
  today, and the member keeps the noun and what it owns.
- **Judgment gets no verb.** The synthesis of review lanes into one verdict
  stays in the review formula's step text.
- **The commands gctk holds keep their place.** `epic`, `rig`, `session` and
  `version` stand on their own rows, `pr status` is the pr noun's status verb,
  and `lifecycle` sits in the tree with its own flag parsing.

## The rule that names a verb

A term's relation to its native meaning decides its name.

- **Same meaning, same word.** A noun means what Gas City and bd mean by it, as
  `bead`, `pr`, `rig`, `dolt` and `gate` do. A status value is the word the board's
  labels show for the same state, so `pr status` answers in the words its
  `status:` label shows.
- **A verb that does the whole act over a native primitive keeps its word.**
  When agents are documented onto the verb alone, no agent chooses between it
  and the primitive beneath it, so its word misleads no one. `bead arm` slings
  through `gc sling` once nothing holds the bead, and an agent that wants that
  learns only the arm.
- **A verb whose answer can differ from the native call it would be taken for
  gets a fresh word, always.** A shared word would tell an agent the two are
  one. `bd blocked` answers differently for work in flight and for a bead with
  a `waits-for` edge of its own, so the bead read is `bead holds`, a word no
  native call uses.

Each verb takes one test: is there a native call it could be mistaken for, and
could the two answers ever differ? When both hold, the verb takes a fresh word
or is cut.

## The rule that admits an order

An order is admissible only when all of these hold.

- **It converges from durable state.** Each pass recomputes from what the store
  and the files hold. Gas City's event bus is lossy by design. Recording is
  best-effort, a `bead.updated` is dropped when the write's re-read fails, a
  repeated payload is deduplicated, delivery is at least once, and an exec
  order's cursor moves before its script runs, so a failed run never sees
  those events again. So an event cuts latency and never decides.
- **It is idempotent.** It writes only where the computed state differs from
  the stored one.
- **It tolerates lag.** A consumer that reads the state before the order reacts
  is at worst mis-ordered, never wrong.
- **Every intent it must keep is stored.** Each divergence the pass must not
  flatten exists as stored data before the order ships. The priority shift is
  the model.
- **Its scan is bounded.** It reads a declared bounded set, never the whole
  store, under a per-pass call and time budget its suite asserts.
- **Its writes are guarded.** It takes one lock shared with every pack writer of
  the field it writes.

These are not admissible, and each is a synchronous hook or an adapter rule
instead:

- a value a consumer copies before any order can run. A pour copies a bead's
  priority once, so the fix is a pour and a claim that read the derived value,
  at the hook point, never an order chasing the copy;
- an external effect that must happen exactly once, except as a nudge with a
  dedup ledger;
- a write that must be refused or normalized before anyone sees it;
- logic that must see every transition.

## What an order guarantees

- **Per cadence, never per change.** Nothing may rely on an order having run
  because a write happened. Each pass recomputes from durable state, so a raw
  write is never lost, only late: by up to one cadence, plus the orders lane's
  wait, the pass's own run and any delay a loaded store adds, and the next pass
  heals it. An event can start a pass sooner but bounds nothing shorter than
  the cadence, because no write is sure to reach an order as an event. The bus
  is lossy by design, and the cache rescan that carries a bare `bd` write to
  it by default skips some changes.
- **What the city gives an order** (read at Gas City 221b1476dc10,
  2026-10-28):
  - A write through bare `bd`, an agent's or a person's, emits no event of its
    own. Gas City installs no bd hooks, and `[beads] event_hooks` changes
    nothing. Such a write reaches the bus when the controller's cache rescans
    the store, every 30 to 120 seconds by store size, or within a second from
    the journal when `[beads] ledger_feed` is `auto`, which is off by default.
    The rescan skips a change to labels alone and the close of a bead the
    cache never held.
  - The orders lane evaluates every trigger once per `[daemon]
    patrol_interval`, 30 seconds by default, and starts at most `[orders]
    max_dispatches_per_tick` cooldown, cron or event orders a pass, 4 by
    default. An event trigger is polled on that pass, never woken by its
    event.
  - An exec order receives no event payload, only its environment. A script
    that reacts to events re-reads them with `gc events --since`, as the core
    pack's own do.
- **The residual is a stated cost.** After a raw agent write, a claim can read a
  stale priority until the order reacts. Priority accepts that cost, because a
  priority orders work and gates nothing. A field where that residual is
  unacceptable cannot be kept this way at all. It needs a refusal before the
  write is visible, in an adapter or the ledger, or a pack write verb defended
  under the bar, and no such field exists today.

## The re-implementation register

Every row stands on the register: no verb parallels Gas City's logic except
where an entry here says why.

Where gctk parallels Gas City's logic, it states why it is re-implemented, keeps
the goal of staying in step with upstream, and carries the divergence risk as a
stated burden.

- **`pr record` and `pr reconcile`.** They write Gas Town's pending-through-merge
  record, with its values and their meanings
  (`gastown/commands/pr-merge-reconcile` in gascity-packs at 7f86098c04ea). They
  are re-implemented because no gastown release carries the command and the
  city imports no gastown pack. The goal is that the record stays Gas Town's,
  so a gastown release that carries the command, writes nothing on a bead that
  a close or another assignment reached first and leaves a bead someone else is
  assigned to that assignee, replaces their writes, and the pack keeps the
  readiness check and the merge request. The
  risk is that Gas Town's record changes before then, and the two drift.
- **The store adapter's compensations.** The `waits-for` error for a bead with
  a `waits-for` edge of its own and the marks read that checks bd's blocked
  listing ([The adapters](#the-adapters)) stand in for bd's own answers where
  its listing cannot give them. The goal is that every answer stays the
  store's. The risk is that the marks read repeats the query `bd blocked`
  starts from, so a change upstream to that query that the adapter does not
  follow makes the check disagree with the store.
- **The escalation recipient's mail.** `session prompt-alert` mails
  `${GC_ESCALATION_RECIPIENT:-human}` and requests its turn unless it is
  `human`, as core's escalation hook does
  (`internal/bootstrap/packs/core/assets/scripts/escalate.sh` at
  gastownhall/gascity 6dce31bbb6). It is re-implemented because an exec order of
  a pack outside the gascity repository cannot run that hook: the order's env
  names only its own pack's directory, and the hook's override search walks the
  `.gc/system/packs` tree Gas City prunes
  ([the search](../specs/tk-npkp7mk.7/gas-city-search.md#delivery-cores-escalatesh-its-incident-keys-and-gc_escalation_recipient)).
  The goal is that the escalation recipient's mail goes through core's hook once
  a pack's order can reach it, so a city's override of the hook carries this
  alert too. The risk is that the hook's recipient or wake rule changes first,
  and this alert keeps the old one.
- **The run link.** `waits` tells which bead a live workflow run works from
  the input convoy its root names and the bead that convoy tracks, or from a
  classic molecule's issue variable, as `assets/scripts/run-lib.sh` defines
  the link and Gas City's launch lock reads it. It is re-implemented because
  Gas City serves no read of it: a run on the supervisor's run routes carries
  no bead, and its lookup of a bead's live workflows keys on a source key that
  a pour over an input convoy never stamps
  ([the search](../specs/tk-ssm8qns.11/gas-city-search.md)). The goal is that
  the link read stays the one Gas City writes, so a read Gas City adds retires
  this copy and run-lib.sh's together. The risk is that Gas City changes how a
  pour links its root to its bead and the copy, held to run-lib.sh's fixture,
  keeps reading the old link.
- **The beacon.** `session beacon` prints the line Gas City's SessionStart hook
  opens a session's context with, in `FormatBeaconAt`'s format
  (`internal/runtime/beacon.go`). It names the session by its alias, else its
  agent's name, as `buildPrimeContextWithIdentity` does
  (`cmd/gc/cmd_prime.go`), and the city by the name `.gc/site.toml` binds,
  else the one `gc config show` prints, as `applyWorkspaceIdentityBinding`
  resolves it (`internal/config/site_binding.go`, all at gastownhall/gascity
  12c515e49a). It is re-implemented because Gas City prints the line only on
  `gc prime --hook`'s SessionStart path, which its Claude hooks run on a start
  alone and which does more than print it
  ([the search](../specs/tk-j43p5ye/gas-city-search.md)). The goal is that
  the line a compacted session sees is Gas City's own, so a Gas City hook that
  prints the beacon after a compaction (upstream finding tk-6kcn7au) retires
  the verb and the overlays' hook with it. The risk is that Gas City changes
  the line's format, or the name it gives a session or a city, first, and the
  line after a compaction stops matching the one a start prints.

## The layers

```mermaid
flowchart TB
  subgraph callers["Callers"]
    STEP[formula steps · prompts · skills]
    ORD[orders]
    DOC[doctor checks]
    HELM[helm board]
  end
  CMD[commands<br/>one per domain verb]
  DOM[domains<br/>each owns its keys, writers and questions]
  LED[ledger<br/>declarations · typed records · snapshots · writes]
  subgraph adapters["Adapters, each with a fake"]
    STORE[store]
    GIT[git]
    GH[github]
    RT[runtime]
    HOST[host]
    TMUX[tmux]
  end
  STEP -->|gctk domain verb| CMD
  ORD -->|gctk domain verb| CMD
  DOC -->|gctk domain verb| CMD
  HELM -->|imports| DOM
  CMD --> DOM
  DOM --> LED
  DOM --> GIT
  DOM --> GH
  DOM --> RT
  DOM --> HOST
  DOM --> TMUX
  LED --> STORE
```

Dependencies point down the figure. A domain may ask another domain's exported
questions, and the domains form no cycle. Only the ledger reaches the store,
and only an adapter reaches an outside system. `services/gctk/layers_test.go`
refuses an import that points up, and a file above the ledger that imports the
store adapter, but for the fakes that build a store for tests and the files the
Debt names.

## The ledger

Every row stands on the ledger: a verb reads and writes bead state only
through it.

The ledger is the one module that turns bead rows into typed records and back.
Nothing outside it parses a metadata value or spells a key's name. Its record
has no read of a key by name, and only the store adapter hands out a bead's
row, which the layers keep below the ledger, so a reader above it reads a key
only through the key's declaration. A reader outside gctk that reads a bead's
row itself, such as `gc hook --claim` reading the refinery's work query, takes
the record's metadata whole, which reads no key.

- **A key is declared once, by its owner.** A domain declares each key it owns
  in its own package, as an unexported value that names the key, its type, its
  codec and its legacy aliases. Because the value is unexported, only the
  owner's package can read or write the key, and the compiler refuses any other
  package that tries.
- **Each key is parsed once.** The declaration's codec decodes the stored value,
  whether it is a plain string, a list, a flag, or a dated value such as
  `value@oid@since`. Every reader gets the typed value from that one decode.
- **A key holds no value in one way.** A row holds no value of a key when it
  lacks the key, holds it as a JSON null or a blank text, or holds a `String`
  key as a JSON false. The declaration's read applies that test before its codec
  decodes, and returns a value the row holds as stored. Every selection by key
  keeps only the rows that read finds holding the key: `Carrying` and `Ready` the
  rows that hold it, and `Matching` the rows whose value is the one matched. So
  no domain meets a bead the store selects by a key its read says the bead does
  not hold.
- **A legacy alias lives in its key's declaration.** A key that still has an
  older spelling in some store declares the alias beside its name. The ledger
  reads either spelling and writes only the current one, and the alias goes
  once no store holds it.
- **One act is one write.** A verb's change of state is one `bd update`,
  create or close, carrying every key the act sets, so the act lands whole or
  not at all. A write that exits non-zero has failed, and no caller discards
  that status. A close carries the runtime's work record, `gc.work_outcome`,
  and for work that shipped `gc.work_commit` and `gc.work_branch`, which Gas
  City's close reads and no domain owns, so the ledger sets them as part of the
  act that closes the bead.
- **A write's exit decides whether it landed.** Nothing reads a write back to
  confirm it, before an act that cannot be undone or anywhere else, so a close,
  a push, a dismissal or a sling that rests on a write goes ahead once the write
  exits 0. A degraded server can roll back a write it reported, and bd guards
  only its coordination writes, such as a claim, against that. The ledger takes
  the cost bd takes for every other write: the rare record lost that way reads
  as never written. A read that settles a race is not a read-back. bd's gate
  resolve exits 0 on a gate already closed and leaves its answer, so an
  acceptance reads which answer the gate took to tell its own from one that
  reached the gate first, and a write guarded by `--if-status` cannot stand in,
  because it writes no answer.
- **A wait edge is written only onto a bead of its own prefix that its store
  holds.** bd accepts an edge onto an id its store does not hold and reports
  success, and the edge holds nothing. bd also keeps an edge between beads of
  two id prefixes as one into another store, which holds nothing even when this
  store holds the far bead. So the ledger refuses, with nothing written, a wait
  edge onto a bead of another prefix, then reads the target in the bead's own
  store and refuses one the store does not hold. A filing (`Create`) checks
  the edge from each bead it blocks and the edge onto each bead it waits on
  against the prefix the store gives the new bead, and `AddBlocker` checks the
  blocker against the bead that waits on it. Its refusal is `ErrNotHeld`, which
  a caller tells from any other failure. The one wait that holds across stores
  is bd's cross-repository dependency, an edge onto a reference rather than a
  bead, which bd judges on each read and `AddExternal` writes
  (`gcbd.External`).
- **The key registry is generated from the declarations.** It is
  `services/gctk/key-registry.json`, and a test fails when it is stale. Each
  entry names its key, its owner, its type, its aliases and, for a pack noun,
  its warrant, and a key no domain owns yet names the packages that read it.
  A doctor check that reads the registry reads the generated one, so the
  registry cannot drift from the code. A key that shell still writes, by
  setting it or by clearing it, stays in `lifecycle/lifecycle.toml` until its
  last shell writer moves or retires, and the change that moves that writer
  into a domain takes the key out of that file, so that its declaration is its
  one definition. A domain that must read such a key while no domain owns it
  declares it read-only in its own package, and the change that moves the
  key's writer takes that declaration over. A domain can own such a key before
  its last shell writer moves, and [Debt](#debt) names each domain whose keys
  shell still writes.
- **A snapshot is one pass's read.** The ledger reads, in one pass, the beads a
  question needs and every parent-child ancestor, with their dependencies and
  the store's own blocked answers, and types them through the declarations. A domain's question takes
  that snapshot and reads what it needs from it. A caller hands over a snapshot
  or bead ids, never facts it assembled, so every caller in one pass gets the
  same answer. A command builds a snapshot of the beads it names, and the
  board builds one per render. A domain that must find beads by a key, as the
  bead read finds the runs that work a bead, selects them through the ledger
  by the key's declaration, so it never spells the key.
- **A pass reads a store once.** A pass is a ledger whose every read of a bead
  answers with the row it kept when it first read that bead. Once it has read
  every live bead, it answers a selection of live beads, and the live beads
  with an edge onto a bead, from those rows. It
  answers a selection it has read from the store before from its rows too, so
  two domains that ask one selection through it read the store for it once.
  It reads the store again only for a bead it has not read, such as a closed
  one, and a selection it has not read. Every domain asked through one pass
  answers from one read of each bead, and a pass takes no write.

## The adapters

Every row stands on the adapters: a verb reaches an outside system only
through one.

There is one adapter per outside system. Only an adapter starts a process or
opens a connection, and each has a fake, so every domain rule is tested in Go
and CI runs those tests on every PR.

| Adapter | Outside system | How it reaches it | Its fake |
|---|---|---|---|
| store | the bead store | `gc bd` for writes, for reads and for the blocked set, the supervisor API for the cached read a caller names | in-memory rows and edges, with the store's blocked answers set by the test, and the work-record close gate `gc bd` enforces under `GC_WORK_RECORD_ENFORCE` when a test turns it on |
| git | git | one `git` command per call, in a named directory | a scratch repository |
| github | GitHub | `gh` and the GitHub API | in-memory PRs a test sets, and recorded answers in the adapter's own tests |
| feedback | the pack's one definition of feedback, `pr-post.sh feedback-def` | jq, applying the definition as each shell reader does | answers a test sets |
| runtime | Gas City | `gc` (sling, config, session, rig, agent, doctor, events and event emit, runtime), the supervisor API (runs, sessions), the settings file Gas City starts each Claude session with, the writer of the city's posts and its mark, `pr-post.sh`, the pack's scripts that ask a person, `human-gate.sh` and `gc-helm.sh`, the one that files a patrol finding, `patrol-finding.sh`, the priority writer, `queue-priority.sh`, the subject resolver, `gc-helm.sh resolve`, the seed audit's, `render-seed-audit.sh` and `seed-audit-reaudit.sh`, the disposition writer, `bead-rehome.sh`, run as the actor a close needs, and the run's end, `run-cancel.sh`, which calls the supervisor's run cancel, and the outcome file an exec order declares a skipped or partial run in | recorded responses |
| promptfoo | promptfoo's store of the lesson scenarios' runs | the suite's `promptfoo.sh`, which runs the promptfoo the suite pins, with the store named in `PROMPTFOO_CONFIG_DIR`: `list evals`, `export eval` and `eval` | a store in memory whose evals a test puts, and whose eval writes what promptfoo's would |
| claude code | Claude Code | one bounded `claude -p` per ask, run as a city session runs with its hooks off, reading the stream's init record, which then removes each directory the ask made, and a read of the transcript Claude Code writes for a session | answers a test sets, and a transcript recorded from a real session |
| tmux | the tmux server the city's sessions run on | `tmux -N` on the socket Gas City starts the city's sessions on, which the runtime adapter reads from the city's config: `list-clients` for each client's terminal and session and that session's metadata, and `detach-client` for one client. The same calls on the socket the calling process's `TMUX` names reach the session of the pane it runs in: `set-option` for that session's user options | a server in memory whose clients and session environments a test sets, starting from a listing the city's server printed, and a session in memory whose options a test reads and whose writes fail as the test sets |
| host | the machine | `os/exec` and kill(2) for the processes it starts and signals, `ps` for the process table, `lsof` for a port's listeners, a dial for whether a loopback port answers, `<command> --version` for a command's version, and `demo-engine-lib.sh` for a start as a demo capture runs one, inside its sandbox for a rig whose app reads the city | a machine in memory whose processes are goroutines running the programs a test names, with process groups, signals and loopback ports, on the fake clock of a `testing/synctest` bubble |

The store's rules are the store's own. The store adapter asks the store whether
a bead is blocked or ready and returns its answer, and computes none itself.
The supervisor serves the ready set but no blocked set, so the adapter reads
the blocked set through `gc bd blocked`. For a bead the store marks blocked,
the listing names the bead's own waits or, when it has none, one of its
parents. It judges a `waits-for` edge by its spawner's status rather
than by its gate, though, and bd's close rule judges it the same way. So for a
bead with a `waits-for` edge of its own, the listing can leave the bead out,
blame a parent that holds nothing, or name a spawner whose gate has opened. The
adapter finds that edge among the edges it reads with the bead, and answers
such a bead with the `waits-for` error, whatever the listing says of it.

The listing can also lose beads to a read that failed. When its read of parents
fails, `gc bd blocked` leaves out every bead held only through a parent and
still exits 0. So the adapter also reads the ids the store marks blocked,
through `gc bd sql` with the query the listing starts from, and answers a
marked bead that the listing leaves out with a read error, the error any read
that fails returns. It answers every other bead from the listing. The two reads
are not one transaction, so a bead that changes between them can get a read
error, which the next read clears. The blocked mark on the supervisor's bead
rows cannot stand in for that read, because it is Gas City's readiness answer,
which also holds a bead whose blocker closed with `gc.work_outcome=blocked`.

The marks also decide which parent holds a bead. A bead can have several
parents, and bd marks a bead blocked when any of them is marked. The listing
names one of them, the one its query for the bead's parents returns last,
which can be a parent that holds nothing. So the adapter answers a bead the
listing holds through a parent with a parent the store marks blocked: the one
the listing names when the store marks it, else the first by id that the store
marks. It answers with a read error when the store marks none of the bead's
parents.

The adapter's errors are distinct types. The `waits-for` error comes from a
bead's own edges and stands until bd's repair, and a read error says only that
one read could not answer, so a caller tells them apart by type alone.

The ledger's snapshot reads the store's listing, `gc bd list`, which names each
edge's far bead by its id and the edge's type alone: one read of the beads
named, then for each generation of ancestors one read of the far beads their
wait and parent-child edges name, so a snapshot of any number of beads costs a
few reads. `gc bd show` hydrates each far bead whole, at seconds per hundred
beads. What each record's edges carry, and which edges a record leaves out,
is `ledger.(*Ledger).ReadFrom`'s, and which wait edges are into another store
is the `waits` package's.

Every read `waits` makes names one store: the store its caller names, or the
store gc routes a read of the first bead named to (`gcbd.Client.Route`). gc
routes a read that names a bead and no store by the bead's prefix, and a read
that names none to the store it resolves, so unpinned reads would mix stores: a
read of a far bead in another rig would find it and hide the edge.

The compensations retire with one repair of bd. Once the bd the city runs
judges a `waits-for` edge by its gate and returns an error when its read of
parents fails (tk-ssm8qns.5), the adapter drops the `waits-for` error and the
marks read (tk-ssm8qns.6).

The adapter's own tests drive it through a stub `gc` on `PATH`, so they pin the
questions it asks. A marked bead that the stub listing leaves out gets a read
error, and a bead with a `waits-for` edge of its own gets the `waits-for` error
whether the stub listing names it or not. Its acceptance tests run the bd the
city runs against a scratch store, so they pin the answer that bd gives for
each kind of wait, each gate included, the beads it marks blocked, and the
prefix its create mints an id from. The domains' tests run on the fake.

The host adapter's own tests start real processes, so they pin what its fake
stands in for: a group that ends whole, a start that leads a session of its own
with its caller's environment, a port's listeners as `lsof` reads them, and a
start through the library that runs it as a demo capture does. The tmux
adapter's own tests start a tmux server of their own, so they pin what its fake
stands in for. A domain's tests run on its fake inside a
`testing/synctest` bubble, so a wait or a grace a rule sets passes on the
bubble's clock, and no rule's test needs a tool on the machine.

The promptfoo adapter's own tests read exports promptfoo wrote for a copy of
the suite whose agent and judge are stand-ins, and hold the fake's eval to
write the same results, so a domain's tests on the fake read what promptfoo
writes.

## Compositions

- **Commands.** The command tree is cobra's. Each domain verb is one command,
  `gctk <domain> <verb>`, with generated help. A command parses its flags,
  builds its domain, asks or acts, and prints the result. It holds no rule.
- **Orders.** An order runs one gctk command. An event order on `bead.closed`
  runs the verb that reacts to closes, and that verb reads the recent close
  events itself, as Gas City's own event orders do.
- **Doctor checks.** A check asks a domain's question across a store and
  reports what it finds. The check that guards a domain moves with that domain.
- **The helm board.** The board imports the domain packages and asks the same
  questions the commands ask, against one snapshot per render, so it shows what
  the loops act on. Its rig page reads each rig's store through `listing`, one
  pass that lists the store once, decodes each key the page shows through the
  listing's declarations, and asks `standing` over those rows where each row's
  bead stands and whose move it is, which `standing` answers from `waits`,
  `prstatus` and `queue`. It asks `recommendation` over the same rows what
  Accept does now with the recommendation each question's bead records, by
  the rule Accept's own live read calls. The page lists work in the order
  `queue` gives for the open work the page names, the order the work is
  expected to land in.
  Beside those rows it shows when GitHub was last asked about the rig's pull
  requests: the start of the newest run of the rig's `pr-poll` order that
  exited 0, read from Gas City's run history through the supervisor's API,
  since a pass in which nothing moved writes nothing to a pull request's bead.
  Its words, ranking, bands and grouping are its own, and so is the fold of a
  conversation into the row of the question it answers. A question that a loop
  or an agent also asks belongs to a domain, not to the board.

## The `bead holds` contract

`gctk bead holds` answers what holds a bead, through the `waits` package, and
the answer is the store's. Whether the bead is blocked is one question inside
it. [The census](../specs/tk-ssm8qns.2/blocked-census.md) holds the store's
rules, every place in the pack that decides that question, and where those
places disagree.

What `waits` adds over the store's answer:

- **The rule that applies, by where the work is.** Work that has not started is
  blocked while the store keeps it out of `bd ready` for a wait, its own or one
  on a parent-child ancestor. Work in flight is blocked only by its own waits,
  the ones bd refuses its close for, because a wait gates claims, not running
  work.
- **In flight, as adopted debt.** A bead is in flight by steering.md's
  definition ([In flight](steering.md#in-flight)). The test exists because a
  bead's execution state lives at once in its status, its metadata stamps and
  the position of a workflow poured for it. `waits` holds the test in one
  definition, and the test goes once execution state has one home.
- **Own or inherited.** Each answer names the waits on the bead itself, or the
  ancestor it is held through.
- **One status.** A bead is `blocked` when a wait of its own holds it, and
  `held` when only an ancestor's wait holds it and its work has not started.
  It is `unjudged` when it has a `waits-for` edge of its own. bd's listing
  cannot answer such a bead, so the adapter answers it with the `waits-for`
  error, and `waits` reads that error, and no other, as this status. Every
  caller that acts treats the edge as a wait that holds. Otherwise the bead is
  `clear`. A read that fails returns an error, never a status, and so does a
  marked bead the listing lost. A listing that misses a bead for one read
  therefore never stands as `unjudged`, and the next read clears it.

The status rests on these answers.

- **Is this bead blocked, and on what?** For work that has not started, the
  answer is the store's blocked set, which names the waits on the bead itself
  or, when it has none of its own, a parent it is held through. For work in
  flight, only the waits the store names on the bead itself count.
- **Which of its own waits are pending?** These are the waits on the bead
  itself that have not landed. A caller that asks what a bead records it waits
  on, what still holds its close, or whether its own work sits on another bead
  asks this: a takeaway's waits and its route guard. An ancestor's park answers
  none of them, because the work it holds is still the bead's own.
- **When did the last wait that applies to it land?** This is the latest close
  among the waits the rule for where its work is applies: its own, and for work
  that has not started each live ancestor's too. A caller that ages the time
  since nothing held a bead reads it. A cross-repository dependency lands with
  a close in another store, which the store's answer gives no time for, so it
  is not among them, and a caller ages a bead that waited on one from its last
  other landing.

No surviving intent maps to `waits`. It exists to prove that one rule can live
in one place, so its defense is its own. `waits` computes no wait itself. It
reads the store's blocked set with the blockers the store names on each bead,
and the close times of the waits that have landed. The ancestor it names for a
held bead is the one the store's own answers lead to, parent by parent. It
never walks the graph to compute a hold and never judges a gate, so a change in
the store's rule reaches every caller at once, and the pack's use of that rule
is one package.

## The `bead stands` contract

`gctk bead stands` answers where a bead stands and whose move it is, through
the `standing` package, and the helm board's rig read asks the package the same
question for each row it draws. The answer is in the board's words, and
[bead-standing.md](bead-standing.md) gives each group and each ask to a person,
with what the person can do.

- **Its group.** `waiting-on-you` when a person owes the next move, `queued`
  when the city takes it as things stand, `not-moving` when nothing moves it as
  things stand, and `closed`. A bead with no move of its own has no group: a
  conversation that answers a question, which the question's row carries, an
  epic or a Delivery with open members or with no members at all, and a gate
  that asks no one, which is no human gate and carries no `human` label.
- **The rule that placed it.** The first of these that applies answers:
  1. `closed`.
  2. `ask`: the bead is itself what a person owes, and the answer names the
     ask. It is a `question` when it is an open human gate, or an open decision
     that does not wait on work of its own first. It is a `conversation` when
     it is an open conversation its sitting does not stay in, or one whose
     sitting has recorded a hand-back since the one its stay began with, which
     answers no open human gate and tracks no decision that asks. It is a `pull-request`
     when its pull request reads needs-review or needs-attention, a `ruling`
     when it is an epic with members and none of them open, or a landed
     Delivery, `human-needed` when it is any other open bead that carries
     bd's `human` label, and `assigned-to-you` when it is any other open bead
     only a person clears.
     Work that carries `hold:mayor` asks nothing, because Gas City's hold
     names the Product Owner as its next actor. A pull request whose
     needs-attention rests only on the human gates and the beads a person owes
     that hold it, with no reason of its own beside them, is no
     `pull-request` while one of them is itself an ask, or is the conversation
     that answers a question. Answering that ask is the person's move on it,
     so the next rule answers it. The read decides this once it has answered
     those beads, so the pull request reads the same whether it is asked about
     alone or beside them.
  3. `own-wait` or `further-along`: a human gate, or a bead only a person
     clears, holds it through a wait of its own, or further along its waits,
     an ancestor's included. So does an ask that an open pull request holding
     it stands in or stands beneath (`Reading.Beneath`), which the read decides
     once every bead is answered.
  4. `parked`: a gate that is no human gate and carries no `human` label
     holds it, its own or an ancestor's.
  5. `status`: its status is one no pool offers, such as deferred.
  6. `staying`: it is a conversation its sitting stays in, or a decision a
     ruling left waiting on the work it sent. It is a person's move again once
     that work closes, and a conversation is one as soon as its sitting
     records a hand-back after the one its stay began with
     (`person.Stays`).
  7. `answers`, `members` or `gate`: it has no move of its own, as above.
  8. `not-scheduled`, `outside` or `for-product-owner`, by the work's place
     in the order `queue` gives: `not-scheduled` when it is ready work that
     nothing sends anywhere, `outside` when it waits outside the city, and
     `for-product-owner` when nothing sends it and it is held for the
     Product Owner's placement.
  9. `in-flight`: it is work in flight by steering.md's definition
     ([In flight](steering.md#in-flight)), or work a live run works, and
     where its pull request stands is part of the answer.
  10. `scheduled`: it is work that is armed, routed or assigned, and no
      dispatch hold holds it. An arm or a route sends no work that carries
      bd's `human` label.
  11. `not-ready`: it is any other work, which nothing sends and the store
      does not serve as ready.

  A read that cannot answer the part a rule needs answers `unread` at that
  rule, and says why.
- **The beads the rule names.** Its waits, the gate or the bead a person owes,
  the question a conversation answers, or, for a conversation its sitting has
  spoken in since its stay began, the waits of its stay.
- **How far the city carries it.** A bead advances when it is queued and every
  bead it waits on advances, and an epic or a Delivery the `members` rule
  places, one with open members that no earlier rule answers, advances when
  every open member does. Any other bead is stuck on the bead that stops it.
  That is the bead its rule names when the rule is about another bead: the
  gate or the bead a person owes, the gate that parks it, or the question a
  conversation answers. A queued bead is stuck on what stops the first of its
  waits that does not advance, and such an epic or Delivery on what stops the
  first of its open members that does not advance. Any other bead is stuck on
  itself. The word that says why is the ask of the bead that stops it when
  that bead is itself the ask, and otherwise the rule that names that bead. A
  wait on a bead with no standing of its own reads as the bead that speaks for
  it, the anchor that work a merge anchor carries names or the bead a live run
  works for the run's root, and a wait that is the waiting bead's own work
  stops nothing. A `waits-for` wait, which the store cannot judge yet, a bead
  the read cannot answer and a cycle of waits each read `unread`. A bead's
  frontier is `ready` when nothing holds it, as `bead holds` answers, and
  otherwise `advancing` or `stuck` by the beads it waits on, each read as the
  bead's advance reads it.

A bead only a person clears is an open decision, a conversation, any bead
assigned to `human`, the operator's queue, or any open bead that carries bd's
`human` label, whatever it is routed, armed or assigned to, because bd reads
that label as a request for a person. That rule, the rule for a human gate
and the rule for a bead that waits on work of its own first are the rules about
one bead. They sit in `standing/person`, beneath `prstatus`, which reads them
for what holds a pull request.

`standing` computes no wait, no pull request's status and no place in the
queue. It takes what holds a bead and whether a live run works it from
`waits`, where a pull request stands and the human gates and beads a person
owes along a bead's waits from `prstatus`, whether the city takes a bead from
`queue`, and a conversation's shape from `conversation`. What it adds is the
rule above, which turns those answers into a group and a move.

## The rules a domain move follows

1. **Only a surviving intent moves, and it moves whole.** The change moves the
   intent's keys, its writers, its questions and every caller, among them
   formula steps, prompts, orders, doctor checks and the board. It deletes the
   shell it replaces, keeps no test that holds two copies equal, and shows its
   net in the PR's size line.
2. **Dependencies point down.** Commands, orders, doctor checks and the board
   depend on domains. Domains depend on the ledger, on adapters and on other
   domains' exported questions. The ledger depends on the store adapter.
   Adapters depend on nothing else in gctk. A Go test fails an import that
   points up or closes a cycle.
3. **An owner gathers its own inputs.** A question takes bead ids or a
   snapshot, never facts the caller assembled.
4. **Each power is one verb.** Each power [authority-map.md](authority-map.md)
   grants to a moved domain is one exported verb on its owner, and the map
   names that verb as the holder.
5. **Each rule is tested in Go.** Every rule has a Go test against the fakes,
   and CI runs gctk's and helm's Go tests on every PR.
6. **A key's name appears once.** No script, formula, prompt, doctor check or
   other package spells a key a domain declares.
7. **Retiring code gets no new work.** A domain move does not reach into code
   the deletion plan retires
   ([built-once-target.md](built-once-target.md#the-rules), rule 1). A caller
   there is replaced by the member that retires it, and that member's
   replacement asks the domain. The one exception is a shared definition that
   the move deletes, in shell or in Go. Each of its call sites swaps onto the
   domain in the same change, in retiring code too, and nothing else there
   changes.

## Debt

Each entry is a place where the built code falls short of the layers above,
why a reader must know it, and the work that retires it.

- **The pr domain reads which posts are feedback through the pack's shell.**
  Its evaluator asks the feedback adapter, which runs `pr-post.sh feedback-def`
  through jq, because that script holds the one definition every reader of
  feedback applies. The move of the city's PR posts into gctk (tk-ssm8qns.8)
  brings the definition into the pr domain, whose post verb owns it, and the
  adapter goes.
- **`epic create`, `session title` and `rig`'s checks start processes outside
  an adapter.** `epic create` files the epic with its own `gc bd create`,
  `session title` runs `gc session rename` and `gc session submit`, and the
  rig domain runs a check's command itself.
  `epic create` also reads its parent through the store adapter, around the
  ledger, so the layers test names `internal/cli/epic.go`. The runtime
  adapter's `Runtime` (`internal/gascity`) holds no session rename or submit,
  and the host adapter only what a copy of a rig's UI needs, so the tests of
  these verbs stub `gc` on `PATH` or run real processes, and none of these
  verbs is the model for a new one.
  tk-ssm8qns.16 puts them behind the ledger and the adapters.
- **Readers outside the `bead` domain read the arm's keys.** The arm's record
  (`services/gctk/arm/record`) declares the arm's keys and is their one writer,
  but the scripts, doctor checks and skills that read an arm still read its
  keys themselves, `dispatch-path.sh`'s dispatch path and `check-po-queue-only`
  among them, against rules 1 and 6. The arm is a residual under its warrant
  ([warrants.md](warrants.md#deferred-dispatch-residual)): Gas City's fix for a
  launch that waits on its input bead retires the arm, and a migration of its
  readers built now would be rebuilt then. The operator ruled this exception in
  conversation tk-au9jrqt. It retires with the arm.
- **Shell still writes keys that `pr/record` and `observation` declare.**
  Scripts, formula steps and skills write keys that `pr/record` declares, such
  as `branch`, `target` and `merge_result`. Those writers include the
  refinery's, the work formula's and the direct landing's scripts. An agent's
  own capture of an observation and the feedback miner write the keys the
  `observation` package declares. Each of these writers spells a key a domain
  declares, against rule 6, and the compiler that refuses another package's
  write of a declared key does not reach shell. So a change to one of these
  keys in its domain reaches its shell writers only by hand. The move of
  gc-toolkit's scripts into gctk (tk-ssm8qns) retires them, as its first
  closure condition requires.
- **`lifecycle` writes the store through its adapter, around the ledger.** It
  is the plain write `lifecycle.sh` execs for the direct landing
  (`direct-merge-push.sh`). It writes keys by name, `pr/record`'s among them,
  around their declarations, and the layers test names
  `internal/cli/lifecycle.go`. It reads `merge_result` and `merged_target`
  through `pr/record`, and it compares each key its caller names with the row
  in the store's own terms, the text bd's listing compares and whether the row
  has the key in any form. tk-ssm8qns.16, which puts the
  other commands that read the store around the ledger behind it, carries this
  one too.
