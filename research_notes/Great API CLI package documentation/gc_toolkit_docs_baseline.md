# gc-toolkit documentation baseline (local audit, read as an outside operator)

Method. Read-only audit of `/home/user/gc-toolkit` at commit `4544e1f`, on 2026-12-28. Sizes are from `wc -l -w`. Page-shape numbers come from a small script that strips code blocks, lists, tables and headings and then counts prose paragraphs and sentences, so they are approximate. Command-help numbers come from a `gctk` binary built from the tree into a scratch folder outside the repository and run with `--help`. Audience labels and "usable reference" verdicts are my judgment from each page's description and opening; the evidence is quoted so the report writer can re-judge. All sources are local paths, cited as `path:line`.

## 1. Inventory: what documentation exists, how large, and for whom

### Takeaway
There are about 186,000 words in `docs/*.md` alone (43 pages), plus about 79,000 words of agent skills, 14,000 words of service READMEs and about 31,500 words of generated command help, against a 1,240-word README. Most pages are written as binding rules for agents and for people changing the pack; three or four pages are written to a human operator, and they are among the shortest.

### Cited Findings
Sizes
- `README.md`: 128 lines, 1,240 words — `README.md`
- `AGENTS.md`: 146 lines, 1,415 words; `CLAUDE.md` is one line that includes it (`@AGENTS.md`) — `AGENTS.md`, `CLAUDE.md:1`
- `docs/*.md`: 43 pages, 15,231 lines, about 183,000 words excluding README and AGENTS (15,506 lines and 185,687 words with them). The largest are `human-engagement.md` (1,980 lines, 22,125 words), `gctk-architecture.md` (971 lines, 20,661 words), `component-model.md` (516 lines, 15,068 words), `authority-map.md` (131 lines, 12,681 words, so very long table cells), `state-machine.md` (938 lines, 10,485 words) and `warrants.md` (1,148 lines, 10,093 words). The smallest are `commit-conventions.md` (29 lines, 225 words), `review-triage.md` (59 lines, 446 words), `worktree-ownership.md` (47 lines, 612 words) and `foundation.md` (65 lines, 816 words) — `docs/`
- `docs/gascity/`: 6 pages, 2,322 lines, about 18,300 words, about the Gas City platform and not the pack — `docs/gascity/README.md:8-11`
- `services/gctk/README.md`: 294 lines, 5,611 words. `services/helm/README.md`: 874 lines, 8,397 words — `services/gctk/README.md`, `services/helm/README.md`
- `skills/*/SKILL.md`: 33 skills, 8,758 lines, 79,003 words; the largest is `learning-distill` (690 lines, 6,446 words) — `skills/`
- Agent prompts: 9 `prompt.template.md` files, about 10,600 words, from 78 words (`polecat`) to 3,694 (`proactive`) — `agents/*/prompt.template.md`
- `specs/`: 578 files of per-bead design records — `specs/`
- `generated/seed-audit/`: 43 files, the rendered prompt of every agent and the compiled recipe of every formula. "**Do not hand-edit**" — `generated/seed-audit/INDEX.md:3-8`
- Go code: 65 non-test package directories under `services/`, 60 of them with a `// Package` comment; about 78,000 lines of non-test Go — `services/`
- Command help in source: 72 cobra commands in `services/gctk/internal/cli/`, each with `Use`, `Short` and `Long` (72 of each), 114 flag definitions, and no `Example:` field anywhere — `services/gctk/internal/cli/*.go`
- There is no `CONTRIBUTING`, no `CHANGELOG`, no `docs/README.md` and no `docs/index.md` — repository root and `docs/`

Audience
- 38 of the 43 `docs/` pages open with frontmatter (`name`, `description`), the same format as a skill file. All 43 have a `## Scope` section with a `**Mandate.**` and a `**Boundaries.**` paragraph — `docs/*.md`
- 11 page descriptions begin "Use when you ...", which is how a skill tells an agent when to load it: `commit-conventions`, `demo-capture-sandbox`, `epic-stewardship`, `epics`, `outbound-sends`, `review-arch`, `review-correctness`, `review-demo`, `review-triage`, `skills`, `testing`. Example: "Use when you run the arch check on a gc-toolkit change" — `docs/review-arch.md:3`
- 28 of the 38 descriptions contain "Use when" or "Read it ..." trigger wording — `docs/*.md` frontmatter
- The project instructions say docs pages may hold rules for agents: "A docs page is a right place for such a rule, even though the polecats' standard keeps other guidance for an agent out of docs pages." — `AGENTS.md:13-14`
- Three review pages are printed into agent runs: "which the review formula prints for each arch review at the commit it reviews" — `README.md:112-114`
- The CLI states its audience outright: "Agents are its users. A person can run any command and it should make sense, but no command is shaped for ad-hoc human use." — `services/gctk/README.md:5-6`. The root help repeats it: "the documented, structured surface through which agents act on a city" — `services/gctk/internal/cli/root.go:83-86`
- Pages written to a person, in the second person: `pull-request-states.md` ("Read it when you meet a pull request the city opened and want to know what its labels and its bead's merge state mean, whose move it is, and what you can do" — `docs/pull-request-states.md:3`) and `bead-standing.md` ("This page explains the words" — `docs/bead-standing.md`, opening). `install.md` addresses the person wiring a city ("add the import to your `city.toml`" — `docs/install.md:50-51`)
- `foundation.md` names the human audience under "## Who It Is For": "It's for operators who want agent labor to feel abundant without making human judgment feel cheap." — `docs/foundation.md:52-54`
- Skills are addressed to agents and say so: "Do not invoke this skill without the operator asking for it." — `skills/handoff/SKILL.md:8-10`

My audience sort of the 43 `docs/` pages (judgment, from descriptions and openings)
- Human operator, as the reader: `pull-request-states`, `bead-standing`, `install`, and partly `steering`, `outbound-sends`, `not-for-review`, `fork-patching`, `foundation`, `product-goals` (about 9, of which 3 are clearly second-person)
- Contributor or agent changing this repository: `commit-conventions`, `testing`, `skills`, `file-structure`, `pack-authoring`, the four `review-*` pages, `built-once-target`, `warrants`, `gctk-architecture`, `component-model`, `authority-map` (about 14)
- Internal mechanism description that mixes rules, rationale and behavior: the remaining 20 or so, such as `human-engagement`, `state-machine`, `refinery-merge-cadence`, `deferred-dispatch`, `cycle-recycle`, `finalize-gate`, `bead-store-resolution`, the three `*-reclaim` pages

### Inferences
- The owner's impression holds for the inventory as a whole. By word count, pages a person can read without being an agent or a pack author are a small share: the three clearly operator-facing pages total about 5,100 words (`install` 2,010, `bead-standing` 1,594, `pull-request-states` 1,562), under 3% of `docs/`.
- The agent orientation is a stated design choice, not an accident: the frontmatter format, the "Use when" triggers, AGENTS.md's rule about docs pages, and the gctk README's "Agents are its users" all say so.
- The impression does not hold everywhere. The two operator pages are plain, table-led and define their terms on first use.

### Gaps
- I did not read all 43 pages in full, so the three-way sort above rests on descriptions, openings and headings for most pages.
- I did not measure the `specs/` tree or judge whether an outside reader is ever sent there.

## 2. First contact: what README.md alone tells a newcomer

### Takeaway
The README says what the project is in one clause and shows a working import snippet within the first 60 lines, but it never says who the project is for, what you need first, or what you will see after running it, and it uses about 20 project terms with no definition and no glossary link.

### Cited Findings
Sentences that help
- "A pack for [Gas City](https://github.com/gastownhall/gascity), the multi-agent runtime." — `README.md:3-4`
- The six-workflow table gives one plain line per workflow, such as "a filed bead becomes a pushed branch" and "a validated, approved head becomes a landed PR" — `README.md:12-19`
- "Import gc-toolkit from a rig in your `city.toml`:" followed by a five-line TOML block, then `gc start` and `gc session attach mechanik` — `README.md:37-61`
- The four `make` targets, one line each — `README.md:71-74`
- A docs list of 27 pages with a one-line gloss each — `README.md:94-119`

Sentences that assume inside knowledge
- The second sentence is the project's philosophy before any description of what it does: "gc-toolkit gets work done by relentlessly focusing on high-bandwidth human interaction: agents do the cheap work before they interrupt, the surface makes judgment easier rather than transferring work back to the operator, and every lesson compounds into the pack so attention is never spent twice" (one 56-word sentence) — `README.md:4-8`
- "All agents are native to this pack — no gastown import." Gastown is not explained — `README.md:23`
- "a human decision is asked for on the bead that waits for it, and settled in a sitting" — `README.md:17`
- "merge judgment: rejection, blocked/refused calls; the landing order runs as an order" — `README.md:29`
- "The commit carries only the renders its change moves: text the `gc` binary moved lands through the default branch's re-audit, a pull request of its own." — `README.md:84-86`
- Docs-list glosses that need the vocabulary to parse: "the anchor state machine: every state, every transition, every writer" (`README.md:99`); "which store answers for a bead id, and the proof a destructive gate owes before reading absence" (`README.md:115`)

The four newcomer questions
- What it is: answered, if the reader already knows Gas City. A link is given — `README.md:3`
- Who it is for: not stated in the README. "the operator" appears without definition (`README.md:6`). The answer is in `docs/foundation.md:52-54`
- What you need first: not stated in the README. `docs/install.md:3-5` says "Assumes a working Gas City install (`gc version` returns a version) and a city created with `gc init`", and `docs/install.md:14-19` lists `flock` and `timeout`
- How to run one thing: partly. The commands are there (`README.md:58-61`), but nothing says what happens after `gc session attach mechanik` or what success looks like. `docs/install.md:294-303` has the smoke test with the success sign: "If the mechanik session comes up with the gc-toolkit prompt header, the import composed correctly."

Terms used in the README without definition (count in README, count across `docs/*.md`)
- pack (20; 708), city (16; 1,245), bead (13; 2,757), rig (11; 945), formula (9; 302), order (7; 638), helm (6; 193), polecat (5; 169), refinery (5; 482), warrant (4; 115), mechanik (4; 49), sitting (3; 614), witness (2; 38), patrol (2; 131), anchor (1; 213), human gate (1; 168), gctk (1; 762). Also undefined in the README: converse, epic, Delivery, seed audit, doctor, gastown, the `mol-` prefix — `README.md`
- Terms absent from the README but frequent in the docs: sling (222), convoy (72), Dolt (70), nudge (61), supervisor (43), wisp (42), overlay (39), molecule (35) — `docs/*.md`

Glossary
- No glossary file exists. The only section titled Glossary has two bullets that redirect elsewhere: "**Check / lane** — see state-machine.md §Checks" and "**Subject / human gate / conversation / sitting / takeaway** — see human-engagement.md" — `docs/authority-map.md:127-131`
- `human-engagement.md` has a "**Vocabulary.**" block defining four terms (subject, human gate, conversation, sitting), each in a 60-to-130-word bullet — `docs/human-engagement.md:15-45`
- One inline definition of bead exists, on an operator page: "Each piece of work is tracked as a bead, the city's record of one task" — `docs/pull-request-states.md:10-11`
- Platform terms (bead, rig, city, pack, formula, order) belong to Gas City; `docs/gascity/README.md` indexes the upstream documentation and says "gc-toolkit does not paraphrase or mirror it" — `docs/gascity/README.md:18-20`

### Inferences
- A newcomer who does not already run Gas City cannot get from the README to a first result. The README assumes the platform, and the prerequisite sentence lives one click away in install.md.
- The vocabulary problem is two-layered: platform nouns that upstream defines (bead, rig, city, pack) and pack nouns that only this repository defines (sitting, warrant, anchor, park, takeaway, standing). Neither layer has a single definitions page here.
- The README leads with rationale and a component taxonomy, and puts Usage third (line 35). The contributor section ("Developing this pack", `README.md:67-90`) is as long as the user section and sits above the docs list.

### Gaps
- I did not check the upstream Gas City documentation, so I cannot say how well it defines the platform terms a reader is sent to it for.

## 3. Interfaces: what the project exposes and whether each has a usable reference

### Takeaway
I found 13 interface families. Four have a reference a newcomer could use as written (pack import config, doctor checks, the helm service, make targets); five have material that is complete but dense or scattered (gctk, gc-helm, pack scripts, metadata keys, review-check index); four have no reader-facing reference I could find (orders as a set, formulas, environment variables, agents' configuration). No command in the tree carries a usage example.

### Cited Findings
gctk binary
- 20 top-level command groups and 74 leaf commands in the built binary — `gctk --help` output; source in `services/gctk/internal/cli/`
- Every command has generated help. 72 commands carry a `Long` text; no command has an `Example` field — `services/gctk/internal/cli/*.go`
- Leaf help length: median 373 words, maximum 3,178 words (`gctk pr reconcile --help`, 263 lines), total about 31,550 words across the 74 leaves. `gctk lifecycle --help` prints nothing because "It parses its own verbs and flags" — built binary; `services/gctk/README.md:34`
- Help states behavior, flags and exit codes in prose. Example, `gctk bead note --help`: 37 lines of prose before the usage line, then "exit: 0 the note is on the bead's notes ... 1 nothing was written ... 2 usage, or refused" — `services/gctk/internal/cli/beadnote.go`
- Group descriptions are single very long sentences. `gctk bead --help` opens with one sentence of about 140 words beginning "A bead's working context in one read, its waits, what holds it, read from the store, where it stands and whose move it is, ..." — `services/gctk/internal/cli/bead.go`
- `gctk pr status --help` does give the output shape inline: `{"status": <that value>, "held": [<gate, review, blocked>], "reasons": [{"held", "id", "title"}]}` and the five status words — `services/gctk/internal/cli/prstatus.go`
- The README has a command table of 49 rows with columns "Command | What it does | Documented in". Seven leaf commands in the binary are not in it: `bead carrier`, `bead hold-for-placement`, `mail finding`, `memory links`, `pr writers`, `refinery next`, `review look` — `services/gctk/README.md:15-65`
- Table cells run to a paragraph. The `pr compare` row is one sentence of about 150 words — `services/gctk/README.md:43`
- The README frames itself as a pointer: "a command's generated help (`gctk <noun> <verb> --help`) and its code's doc comments state what it does and how; this README is the map to them" — `services/gctk/README.md:6-8`
- A second command table, with caller class, intent and defense per verb, is in `docs/gctk-architecture.md:116` onward ("## The surface", lines 76-331)
- How to get the binary is not in the gctk README's opening. It says a "`gctk-build` order ... publishes the binary" and "A fresh city has no binary until that order's first build" — `services/gctk/README.md:80-84`

`gc gc-toolkit` pack commands
- One command, `scripts-dir`, with a one-line description and a header comment stating purpose and exit codes ("Exit: 0 printed · 1 GC_PACK_DIR unset or no assets/scripts under it") — `commands/scripts-dir/command.toml:1`, `commands/scripts-dir/run.sh:2-11`
- install.md explains why it needs a city-level import and the error without it: "`gc: unknown command \"gc-toolkit\"`" — `docs/install.md:98-105`

helm service (`helm-svc`)
- Three entry points (serve, `board --json`, `form`), six GET routes and three POST routes, listed in two code blocks near the top — `services/helm/README.md:24-55`
- The JSON read has examples, the answer's shape and exit codes: "The answer is one object, `{read_at, rigs: [...]}`" and "Exit codes: `0` when every rig was read, `2` for a usage error ... `3` when a read failed" — `services/helm/README.md:59-78`
- The page title carries internal tracking: "# helm — Attention Canvas backend spine (spike: tk-sy3vj)", and line 8 opens with history: "**The bash board is gone; the bash verbs are what is left.**" — `services/helm/README.md:1,8`
- It ends with "## Deferred" and "## Handoff" sections — `services/helm/README.md:857,868`

`gc-helm.sh` (operator's terminal verbs)
- Ten verbs: `po`, `mechanik`, `mayor`, `open`, `engage`, `attach`, `conversations`, `dismiss`, `handback`, `resolve` — `assets/scripts/gc-helm.sh:43-54`
- Usage text exists, but each verb is one unbroken line of synopsis plus description (for example the `engage` line carries 12 optional flags and a sentence), followed by about 190 lines of prose paragraphs inside the usage text — `assets/scripts/gc-helm.sh:41-240`
- Exit codes are stated in the header: "0 ok, 2 usage, 3 environment ..., 4 verb runtime failure" — `assets/scripts/gc-helm.sh:23-25`

Pack scripts
- 99 non-test shell scripts in `assets/scripts/`; 76 contain usage text and 56 handle `--help` — `assets/scripts/*.sh`
- `component-model.md` has a component table with 79 `assets/scripts/` rows and rows for orders, each "path | workflow | one-line job" — `docs/component-model.md:342-395`

Orders, formulas, doctor checks
- 29 orders in `orders/*.toml`, all with a `description` key. Explanations live in long header comments; `pr-reconcile.toml` opens with a 30-line-plus comment citing two spec files — `orders/pr-reconcile.toml:1-30`
- 12 formulas in `formulas/*.toml` (76 to 663 lines), all with a `description`. The description of the main work formula is written to the agent running it: "NEVER close the work bead ... ALWAYS close your own step through assets/scripts/claim-close.sh" — `formulas/mol-polecat-work.toml:1-21`
- 8 doctor checks in `doctor/`. install.md has a table "Check | Asserts (invariant) | First-failure cause" for all eight — `docs/install.md:220-229`

Config and file formats
- City and pack import config: four TOML examples (per-rig, remote git, default across rigs, city-level), the helm `[[service]]` stanza, and a Gotchas list — `docs/install.md:46-96`, `190-198`, `307-319`
- `pack.toml`: 138 lines, of which the first 40 are a comment block explaining overlay wiring — `pack.toml:1-40`
- Metadata keys: `services/gctk/key-registry.json` holds 102 entries with `name`, `type`, `readers` and a `doc` string; the `doc` strings are concatenated sentences from each reader (the `anchor_bead` entry is about 150 words) — `services/gctk/key-registry.json`
- `review-checks.toml` and `lifecycle/lifecycle.toml` document their grammar in header comments — `review-checks.toml:1-30`, `lifecycle/lifecycle.toml:1-20`
- Environment variables: 157 distinct `GC_*` / `GCTK_*` names appear across docs, READMEs and scripts; I found no single page listing them — `docs/`, `assets/scripts/`

Developer commands
- `make test`, `make test-affected`, `make build`, `make lint`, each with a one-line purpose in both README and Makefile — `README.md:71-74`, `Makefile:3-6`

Summary table (verdicts are my judgment)

| Interface family | Count | Reference found | Purpose | Inputs | Outputs | Example | Usable by a newcomer |
|---|---|---|---|---|---|---|---|
| Pack import config | 4 import forms + 1 service stanza | `docs/install.md` | yes | yes | n/a | yes | yes |
| Doctor checks | 8 | `docs/install.md:220-229` | yes | n/a | failure cause | command only | yes |
| helm-svc commands and routes | 3 + 9 | `services/helm/README.md:18-90` | yes | yes | yes | yes | yes, past the first 16 lines |
| Make targets | 4 | `README.md:71-74` | yes | `BASE` | no | n/a | yes |
| gctk commands | 74 leaves | `--help`, README table, gctk-architecture table | yes | yes | mostly, in prose | none | partly: complete but dense, no examples |
| gc-helm.sh verbs | 10 | `gc-helm --help` | yes | yes | partly | none | partly |
| `gc gc-toolkit scripts-dir` | 1 | `command.toml`, install.md | yes | n/a | yes | in AGENTS.md only | partly |
| Pack scripts | 99 | header comments, component-model table | one line each | per-script usage in 76 | varies | rare | partly |
| Metadata keys | 102 | `key-registry.json` | yes, as run-on text | type only | n/a | no | partly |
| Review-check index | 1 file | header comment | yes | yes | n/a | no | partly |
| Orders | 29 | TOML comments, one line each in component-model | yes | no | no | no | no single reference |
| Formulas | 12 | TOML descriptions, rendered in `generated/` | yes, to the agent | vars in TOML | no | no | no reader-facing reference |
| Environment variables | 157 names seen | none found | scattered | — | — | — | no |

### Inferences
- The CLI reference is closer to complete than the owner's impression suggests: every command has help with exit codes. What is missing is the shape a human scans: a one-line summary that is one line, a synopsis, a runnable example and sample output.
- The same command is described in three places (help text, gctk README table, gctk-architecture surface table), and the README table has already drifted from the binary by seven commands.
- Reference material is mixed with history and rationale (helm README's title and opening, order header comments citing specs), so a reader has to read past the story of how it got here to find what it does.

### Gaps
- I did not open all 99 scripts or all 29 orders, so "usage text" counts are grep counts for the word, not verified usage blocks.
- I did not check whether doc comments on exported Go symbols are complete; only package comments were counted.
- I searched for an environment-variable or orders reference by file name and headings only; one may exist inside a longer page.

## 4. Page shape of six representative pages

### Takeaway
Pages are long, link-heavy and prose-first: the four large pages run 6,000 to 22,000 words with the first example or table hundreds of lines down or absent, while install.md and the short operator pages are built from numbered steps and tables. Sentences average about 20 to 26 words, and every page opens its body with a Scope section about the page itself.

### Cited Findings
Measured shape (prose only; code, lists, tables and headings excluded from sentence and paragraph counts)

| Page | Lines | Words | First code block at line | First table at line | Code blocks | Tables | Other `.md` pages linked | Mean sentence (words) | Sentences over 40 words | Longest paragraph (words) | Rule words* |
|---|---|---|---|---|---|---|---|---|---|---|---|
| `docs/install.md` | 319 | 2,010 | 53 | 220 | 13 | 1 | 6 | 19.5 | 2 | 151 | 6 |
| `docs/architecture.md` | 594 | 6,001 | 40 (diagram) | 286 | 1 | 1 | 22 | 21.8 | 3 | 114 | 20 |
| `docs/gctk-architecture.md` | 971 | 20,661 | 492 | 116 | 1 | 2 | 54 | 21.8 | 10 | 308 | 96 |
| `docs/human-engagement.md` | 1,980 | 22,125 | 590 | 843 | 1 | 3 | 17 | 25.7 | 41 | 843 | 126 |
| `docs/warrants.md` | 1,148 | 10,093 | none | none | 0 | 0 | 27 | 17.2 | 0 | 127 | 37 |
| `docs/commit-conventions.md` (short) | 29 | 225 | none | none | 0 | 0 | 0 | 19.6 | 0 | 84 | 1 |
| For comparison: `docs/foundation.md` | 65 | 816 | none | none | 0 | 0 | 4 | 14.7 | 1 | 82 | 4 |
| For comparison: `docs/pull-request-states.md` | 116 | 1,562 | none | 34 | 0 | 4 | 4 | 21.4 | 2 | 86 | 2 |

*Rule words = occurrences of must, never, always, refuse(s/d), owe(s). Most of the body of `warrants.md`, `gctk-architecture.md` and `human-engagement.md` is bulleted lists, which the sentence counts leave out, so their real density is higher than the prose columns show.

Per page
- `install.md`. Opens with a blockquote stating purpose and assumptions: "Reference for wiring `gc-toolkit` into a Gas City. Assumes a working Gas City install (`gc version` returns a version) and a city created with `gc init`." Then host needs, then a five-item numbered contents list (`docs/install.md:3-27`). First runnable snippet at line 53. Mostly description for a reader. It drifts into internals in "The seed audit's upkeep", a contributor topic inside Verification, with sentences such as "The hook renders `--since` the branch's fork point from the default branch, so a file whose text moved with the `gc` binary, and not with the branch, stays as the fork point has it." (`docs/install.md:261-292`). Section 4 names five other commands in one paragraph without saying what the reader should do with them (`docs/install.md:200-206`).
- `architecture.md`. First paragraph: "gc-toolkit delivers the beliefs in foundation.md by *composing Gas City* — the multi-agent runtime it runs on — rather than by growing bespoke machinery beside it. The pack is its workflows: **work, review, merge, engagement, feedback, patrol**." (`docs/architecture.md:8-12`). The Boundaries paragraph then names eight other pages in one sentence (`docs/architecture.md:22-33`). A diagram arrives at line 40. Headings read as questions a reader has ("How work moves", "How humans engage"); it ends with "Decisions" and "Debt" (`docs/architecture.md:538,587`). Its description is 80 words (`docs/architecture.md:3`). Mostly description, with rules in "The consistency test".
- `gctk-architecture.md`. First paragraph: "`gctk` is gc-toolkit's CLI, one Go binary ... The CLI is a product: a documented interface that defends why it is shaped as it is and what each part adds by existing." (`docs/gctk-architecture.md:8-15`). The frontmatter description alone is about 150 words and ends "Read it before moving logic into gctk, adding or naming a verb or an order, adding a flag or a mode to a verb, declaring a metadata key ..." (`docs/gctk-architecture.md:3`). Section titles are rules: "The bar", "The rule that names a verb", "The rule that admits an order", "The rules a domain move follows" (`docs/gctk-architecture.md:39,332,355,901`). Mostly rules and rationale for whoever changes gctk. Links 54 other pages.
- `human-engagement.md`. First paragraph says what the page is not: "This page is gc-toolkit's model for engaging a person, not Gas City behavior." (`docs/human-engagement.md:8`). Vocabulary follows at line 15, then Scope at line 66. Two sections run about 500 lines each ("How a conversation starts" 243-741, "The sitting" 742-1242). 41 sentences exceed 40 words and one paragraph is 843 words. Ends with "Watch items — moving now, re-verify before building on them" and "Refresh procedure" (`docs/human-engagement.md:1898,1973`), which are maintenance notes for the pack's authors. A mix of behavior description and binding rules.
- `warrants.md`. First paragraph: "A pack noun needs a warrant (foundation.md#boundaries): a dated record that names the Gas City primitive it stands in for and the trigger that retires it." (`docs/warrants.md:8-12`). The entry format is defined partly in terms of a tool that parses the page: "`tools/warrants-touched.sh` builds the list of warrants a branch touches from this line, and reads these forms" (`docs/warrants.md:28-39`). 21 entries, one per heading, no table and no code block. It is a ledger for reviewers and agents; "pack noun" is not defined on the page.
- `commit-conventions.md`. 225 words. Scope first, then one rule section titled as a sentence: "A scope is a subsystem the size comment names" (`docs/commit-conventions.md:16`). Gives one command (`tools/measure.sh --pr origin/<target> HEAD`) inline, with no example commit subject (`docs/commit-conventions.md:24`). It depends on a skill for the rest: "The rules every rig shares are the `gc-toolkit.commit-conventions` skill's" (`docs/commit-conventions.md:13-14`).

Shared conventions
- Every page's first section is Scope with Mandate and Boundaries, describing the page's ownership relative to other pages before describing the subject — all 43 pages, e.g. `docs/install.md:31-42`
- Headings are often full sentences stating a rule, for example "Code the deletion plan retires gets no new work" — `AGENTS.md:16`
- Bead ids and spec paths appear in reference text, for example "(spike: tk-sy3vj)" and "(epic `tk-eemvf`)" — `services/helm/README.md:1-6`; "specs/tk-1tfzr71.66/design.md, section 4" — `orders/pr-reconcile.toml:1-2`

### Inferences
- The Scope section is useful to an agent deciding which page owns a rule, and costs a human reader 10 to 20 lines before the subject starts. On `architecture.md` it is where eight other pages are named before any content.
- Rules-versus-description share, as a rough judgment: `install.md` about 90% description; `architecture.md` about 75% description; `human-engagement.md` roughly half and half; `gctk-architecture.md`, `warrants.md` and `commit-conventions.md` mostly rules and rationale for people or agents changing the pack.
- Sentence length alone is not extreme (17 to 26 words on average). The difficulty comes from sentences that chain several defined nouns ("a gate that a second bead also waits on is about both"), from long paragraphs, and from the number of other pages a reader must hold.
- The pages that read most easily (`foundation`, `pull-request-states`, `install`) share three traits: under about 2,000 words, a first paragraph that says what the thing is to the reader, and a table or steps doing most of the work.

### Gaps
- The rules-versus-description shares are estimates from headings, rule-word counts and sampled passages, not a line-by-line classification.
- "Pages a reader must open to follow it" is measured as distinct linked `.md` files; I did not test how many are truly required to understand each page.

## 5. Navigation: index, reading order, finding the page for a task

### Takeaway
The only index is the README's flat list of 27 of the 43 docs pages, in no stated reading order and with no grouping by reader or task; 16 pages, including the CLI's architecture page, are reachable only through links from other pages.

### Cited Findings
- The README "## Docs" list has 27 entries, each with a one-line gloss, ungrouped — `README.md:92-119`
- 16 `docs/` pages are not linked from the README: `authority-map`, `commit-conventions`, `cycle-recycle`, `deferred-dispatch`, `demo-capture-sandbox`, `design-convoy`, `dolt-reclaim`, `file-structure`, `finalize-gate`, `fork-patching`, `gctk-architecture`, `gh-origin-guard`, `lifecycle-composition`, `product-goals`, `review-demo`, `skills` — `README.md` versus `docs/`
- Neither service README is linked from the root README's docs list; `services/helm/README.md` is reached from `docs/install.md:206` and `services/gctk/README.md` from `docs/gctk-architecture.md:9`
- The list starts with the charter, architecture and warrants, and install is 11th — `README.md:94-104`
- Glosses in the list run up to about 50 words (the `outbound-sends` entry) — `README.md:116`
- There is no docs landing page; `docs/gascity/README.md` is an index, but for the upstream platform's documentation — `docs/gascity/README.md:6-22`
- Each page's Boundaries paragraph says which other page owns each neighbouring topic, which acts as a page-to-page router — e.g. `docs/architecture.md:22-33`
- Frontmatter descriptions say when to read a page ("Read it before adding any component that writes state or ends anything" — `docs/authority-map.md:3`), but they are only visible after opening the file, and are aimed at a loader that reads frontmatter
- `docs/file-structure.md` states where documentation is written and its frontmatter rules: "Where gc-toolkit writes documentation and specs, with rules for document types, naming, semantics, and frontmatter." — `docs/file-structure.md:3`
- `generated/seed-audit/INDEX.md` indexes rendered prompts and formulas, for auditing what agents receive — `generated/seed-audit/INDEX.md:1-12`

### Inferences
- A reader with a task ("install it", "what does this PR label mean", "what does this command do") has no task-shaped entry point. They scan 27 glosses, or follow Boundaries links page to page.
- Navigation is designed around ownership of rules (which page is the authority for X), which serves an agent or reviewer resolving a conflict better than a person looking for a how-to.

### Gaps
- I did not read `docs/file-structure.md` beyond its description, so I cannot say whether it prescribes a reading order or document types that the pages then fail to follow.
- I did not check whether the repository is published anywhere with a rendered docs site.

## 6. Strengths: what is already good

### Takeaway
The repository already has several of the things well-regarded documentation is built from: a copy-paste install path with verification, plain operator tables, exit codes on every command, a single-sentence statement per component, and unusually current and consistent pages. They are scattered and outweighed, not absent.

### Cited Findings
- Install steps a person can follow: stated assumptions, host needs with the exact `brew` commands, four copy-paste TOML variants, a verification section and a smoke test with its success sign — `docs/install.md:3-19`, `46-96`, `210-303`
- A Gotchas list of real traps, such as "**`source` paths are city-root-relative**, not rig-root-relative" and "**Rig names must differ in their first two letters**" — `docs/install.md:307-319`
- Troubleshooting-style table for doctor checks: check, what it asserts, first-failure cause — `docs/install.md:220-229`
- Operator pages in the second person with "What it means | What you can do" tables: "`status: needs-review` | The city has finished with the PR, and it waits for a person to review it. | Review it. Approve it, or comment, and the city works on your comments." — `docs/pull-request-states.md:34-40`
- Those pages define terms on first use: "tracked as a bead, the city's record of one task" — `docs/pull-request-states.md:10-11`
- `foundation.md` is short (816 words), with the shortest sentences measured (mean 14.7 words) and one bolded claim per belief: "**Human attention is the budget.** Attention is genuinely scarce and not restartable on demand." — `docs/foundation.md:15`
- README workflow and roster tables give one line per workflow and per agent — `README.md:12-33`
- Every gctk command has help with flags and an explicit exit-code block; several state the JSON output shape — `services/gctk/internal/cli/prstatus.go`, `beadnote.go`
- The helm README shows routes and response shapes in a compact block and gives exit codes for its JSON read — `services/helm/README.md:40-78`
- A component table gives every script and order a one-line job — `docs/component-model.md:342-395`
- 60 of 65 Go packages have a package comment — `services/`
- One architecture diagram near the top of the architecture page — `docs/architecture.md:40`
- Consistent page skeleton across all 43 pages (frontmatter, title, lead, Scope), and documented conventions for where docs go — `docs/file-structure.md:3`
- The pages separate platform facts from pack conventions and cite upstream as the authority: "Upstream's documentation stays the authority on Gas City" — `docs/gascity/README.md:18`
- The README states the one-time contributor setup and the four developer commands plainly — `README.md:69-80`

### Inferences
- The best existing models for outward-facing pages are already in the tree: `pull-request-states.md` and `bead-standing.md` for explanation, `install.md` sections 1, 2 and 5 for a getting-started path, and the helm README's route block for reference.
- The discipline that makes the docs heavy for a human (one owner per fact, explicit scope, rules stated exactly) is also why the content is internally consistent; the material for a reader-facing layer exists and would not need to be invented.
- Named gaps, without proposing rewrites: no statement of audience or prerequisites in the README; no glossary; no docs index grouped by reader or task; no usage examples on any command; no single reference for orders, formulas or environment variables; reference pages interleaved with history, rationale and rules for agents; a CLI whose own README says it is not shaped for people.

### Gaps
- I did not verify that the install steps work against a real Gas City; "can follow" is a reading judgment, not a test.
- I did not compare help text against behavior, so accuracy of the references is unverified.
