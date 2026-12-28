# Documentation that serves human readers and AI coding agents, and the role of interface documentation

Research date: 2026-12-28. Every finding is tagged **[measured]** (a study with a stated sample), **[vendor]** (a tool maker's or spec owner's recommendation), or **[opinion]** (practitioner view). Items marked *(snippet only)* were seen only in a search-result summary, not on the page itself, and need a check before being quoted.

## 1. Agent-facing doc conventions, what their owners recommend, and what evidence exists about their effect

### Takeaway
The one controlled evaluation found that repository context files do not raise task success and add about 20% cost, and that auto-generated files are mostly redundant with documentation the repo already has. Every vendor now recommends the same remedy: a short always-loaded file holding only what cannot be learned from the code, with the rest in docs or skills loaded on demand.

### Cited Findings

**Conventions and their specs**
- [vendor] AGENTS.md calls itself "a simple, open format for guiding coding agents" and a "README for agents". It has no required fields and gives no length guidance. Suggested content: project overview, build and test commands, code style, testing instructions, security considerations, commit/PR guidelines. Nested files are allowed and "the closest one takes precedence". The site claims use by "over 60k open-source projects" and says the format is now stewarded by the Agentic AI Foundation under the Linux Foundation (page read 2026-12) — [agents.md](https://agents.md/)
- [vendor] Claude Code (docs read 2026-12): "target under 200 lines per CLAUDE.md file. Longer files consume more context and reduce adherence." Instructions for part of the codebase go in path-scoped rules that load only for matching files. Imports organize a file but do not reduce its context cost. Claude Code now reads AGENTS.md directly when no CLAUDE.md is present (v2.1.277+) — [Claude Code memory docs](https://code.claude.com/docs/en/memory)
- [vendor] Claude Code states that these files "aren't enforced configuration" and "The more specific and concise your instructions, the more consistently Claude follows them." — [Claude Code memory docs](https://code.claude.com/docs/en/memory)
- [vendor] Claude Code best practices: the file "works best when it only holds what Claude couldn't work out from the code itself": the exact test/typecheck/lint commands, places where the code is misleading, decisions that are not in the repo, and "anything you've had to correct twice already". Its list of things not to do includes "Describe your architecture and file layout in CLAUDE.md", answered with "Claude reads the repo itself. Only write down what isn't in there." — [Claude Code best practices](https://code.claude.com/docs/en/best-practices)
- [vendor] Same page: "If Claude keeps ignoring a line that is in CLAUDE.md, adding IMPORTANT probably won't fix it. Either the file has grown long enough that the line gets lost, or the line is a rule that can't have exceptions, in which case it belongs in a hook." Team procedures (release steps, incident runbook, how API docs are written) belong in skills, where only the name and description load each session and the body loads when the task calls for it — [Claude Code best practices](https://code.claude.com/docs/en/best-practices)
- [vendor] OpenAI Codex caps the combined AGENTS.md chain at `project_doc_max_bytes`, 32 KiB by default, and stops adding files once the cap is reached *(snippet only, from localized OpenAI docs pages and third-party write-ups)* — [OpenAI Codex AGENTS.md docs](https://developers.openai.com/ja-JP/docs/agent-configuration/agents-md)
- [vendor] OpenAI, "Harness engineering" (Ryan Lopopolo, 2026-02-11): the team first tried one large AGENTS.md and it failed predictably. It crowded out the task and code, buried key constraints when everything was marked important, went stale quickly, and was hard to verify mechanically. Their fix: an AGENTS.md of roughly 100 lines used as a table of contents ("give Codex a map, not a 1,000-page instruction manual"), with a structured `docs/` directory as the system of record — [OpenAI harness engineering](https://openai.com/index/harness-engineering/)
- [vendor] Anthropic, "Effective context engineering for AI agents": good context engineering means "finding the smallest possible set of high-signal tokens that maximize the likelihood of some desired outcome"; instructions should sit at the "right altitude", specific enough to guide behavior yet flexible enough to give strong heuristics; "minimal does not necessarily mean short" *(snippet only)* — [Anthropic engineering blog](https://anthropic.com/engineering/effective-context-engineering-for-ai-agents)
- [vendor] llms.txt (Jeremy Howard, proposed 2024-09-03; the page now reads v2.1): a curated Markdown file at `/llms.txt` with an H1, a blockquote summary and H2 sections of links, plus a clean `.md` version of each page. It is positioned as a complement to human pages, not a replacement — [llmstxt.org](https://llmstxt.org/)

**Measured effect of context files**
- [measured] Gloaguen, Mündler-Sasahara, Müller, Raychev, Vechev, "Evaluating AGENTS.md: Are Repository-Level Context Files Helpful for Coding Agents?" (arXiv 2602.11988; v1 2026-02-12, v3 2026-09-29; presented at ICLR 2026). Setup: SWE-bench Lite (300 tasks, 11 Python repos, no developer context files) with LLM-generated files, plus a new benchmark of 138 instances from 12 Python repos that have developer-committed context files. Agents: Claude Code with Sonnet 4.5, Codex with GPT-5.2 and GPT-5.1 mini, Qwen Code with Qwen3-30b-coder — [arXiv HTML](https://arxiv.org/html/2602.11988)
  - LLM-generated files: resolution rate fell 0.5% on SWE-bench Lite and 2% on the new benchmark, neither significant (p = 0.87, p = 0.37). Steps rose by 2.45 and 3.92; cost rose about 20% and 23%.
  - Developer-written files: +2.4% over no file, not significant (p = 0.21); significantly better than LLM-generated files (p = 0.038). Steps +3.34, cost up to +19%.
  - With all other documentation deleted (`.md` files, examples, `docs/`), LLM-generated files improved performance by 2.7% on average. The authors read this as showing generated files are mostly redundant with existing docs.
  - Codebase overviews (in 8 of the 12 developer files and in nearly all generated ones) did not meaningfully reduce the steps before an agent reached a file the fix touched.
  - Agents do follow the instructions, which leads to more testing and file traversal. Authors' advice: omit LLM-generated files for now, limit human-written files to what is not already in the README (specific conventions, non-functional requirements), and evaluate any context file before adopting it.
- Source conflict: the v1 abstract and secondary summaries call the new benchmark "AGENTbench" and say context files "reduce task success rates"; the current HTML calls it "CTXbench" and the current abstract says context files do "not generally improve task success rates" — [arXiv abstract](https://arxiv.org/abs/2602.11988); [ICLR 2026 listing](https://iclr.cc/virtual/2026/10021142). Cite the latest version.
- [measured] Chatlatanagulchai et al., "Agent READMEs: An Empirical Study of Context Files for Agentic Coding" (arXiv 2511.12884; 2025-11-17, v2 2026-08-09): 2,303 context files from 1,925 repositories. The files are "complex and hard to read" and evolve like configuration code through frequent small additions. Of 16 instruction types, the most common are test procedures (75.9%), implementation details (70.8%) and architecture (68.1%); security (14.8%) and performance (14.5%) are rare. This study describes content and did not measure agent performance — [arXiv](https://arxiv.org/abs/2511.12884)
- [measured] Two further mining studies exist: an AGENTS.md content study reporting no established structure (arXiv 2510.21413) and a study of about 2,900 repositories finding context files are often the only agent configuration mechanism (arXiv 2602.14690) *(snippet only)* — [arXiv 2510.21413](https://arxiv.org/html/2510.21413v4); [arXiv 2602.14690](https://arxiv.org/html/2602.14690)
- [measured] llms.txt: Ahrefs' log analysis of 137K sites found 97% of llms.txt files received zero requests in May 2026, and most requests that did arrive came from SEO audit tools, coding agents and general crawlers rather than AI search bots. SEOmator's September 2026 scan found 8,598 of the top 100,000 domains (8.6%) publish one *(snippet only; vendor studies with non-comparable populations)* — [Ahrefs](https://ahrefs.com/blog/llmstxt-study/); [SEOmator](https://seomator.com/blog/llms-txt-adoption)

### Inferences
- The measured result and the vendor guidance point the same way: an always-loaded file is a cost paid on every task, so it should carry only non-obvious, repo-specific facts. A repository whose agent file has grown into the main body of documentation is in the configuration the study found unhelpful.
- The "docs removed" condition is the most relevant result for a docs rewrite: ordinary documentation was already doing the work that context files claimed to do.
- The mining study's "complex and hard to read" finding suggests the readability problem the requester describes is common, not particular to one repository.

### Gaps
- The controlled evidence is one paper, Python-only, on issue-resolution tasks, with four agent/model pairs. No study found for multi-agent or orchestration repositories, for skills, or for Cursor rules specifically.
- No measured threshold for file length. The 200-line and ~100-line figures are vendor practice, not experimental results.
- Cursor rules documentation was not read; no finding recorded for it.

## 2. Separate agent instruction files versus one source for both audiences; failure modes when they are mixed

### Takeaway
Most vendors and practitioners advise a split by purpose, with the agent file small and pointing at human-readable docs as the source of truth. A minority argue a good README makes the agent file mostly unnecessary. No one was found recommending that agent rules live inside human-facing docs.

### Cited Findings
- [vendor] agents.md states "README.md files are for humans" and gives the purpose of the split as keeping READMEs focused on people while holding detail that "would clutter a README or doesn't matter to human contributors" — [agents.md](https://agents.md/)
- [vendor] OpenAI's reported failure modes of a single large agent file: it consumes scarce context, buries key constraints when everything seems important, goes stale quickly, and is hard to verify mechanically. Their arrangement makes `docs/` the system of record and the agent file a pointer, with linters and CI checking that docs are current and cross-linked, and a recurring "doc-gardening" agent opening fix-up PRs (2026-02-11) — [OpenAI harness engineering](https://openai.com/index/harness-engineering/)
- [vendor] Claude Code separates three things by how they bind: guidelines in CLAUDE.md that the model may judge not to apply, procedures in skills loaded on demand, and rules that cannot have exceptions in hooks or settings the harness enforces. "If you keep adding emphasis to a CLAUDE.md line and Claude still misses it, that's a sign the line belongs in a hook." — [Claude Code best practices](https://code.claude.com/docs/en/best-practices)
- [vendor] Claude Code strips block-level HTML comments from CLAUDE.md before injecting it, so notes for human maintainers can sit in the file without costing context — [Claude Code memory docs](https://code.claude.com/docs/en/memory)
- [measured] The Gloaguen et al. recommendation is itself a separation rule: the human-written context file should hold only instructions not already in the README — [arXiv 2602.11988](https://arxiv.org/html/2602.11988)
- [opinion] Practitioner framings of the split: "README explains the project. AGENTS.md explains how to change the project safely"; do not duplicate README content, reference it; keep task-specific docs in separate files listed in AGENTS.md with one-line descriptions *(snippet only; blog posts, 2025-2026)* — [DEV Community](https://dev.to/johnnylemonny/your-readme-is-for-humans-your-agentsmd-is-for-coding-agents-16kg); [Agentic AI Foundation blog](https://aaif.io/blog/writing-an-effective-agents-md)
- [opinion] Dissent: Upsun argues the README should be the single source of truth for humans and agents; InfoQ's August 2025 coverage quotes a commenter "still not convinced that separating README.md and AGENTS.md is a good idea" *(snippet only)* — [Upsun](https://developer.upsun.com/posts/insights/why-your-readme-matters-more-than-ai-configuration-files); [InfoQ](https://infoq.com/news/2025/08/agents-md/)

### Inferences
- The two camps agree on more than they differ: both want facts stated once, in human-readable docs, and both want the agent file to avoid restating them. They differ only on whether a residual agent file is worth having.
- The failure modes the requester lists (length, internal jargon, rule-like tone, incident history in prose) map onto documented mechanisms. Length and "everything is important" are named by OpenAI and Anthropic. Incident history and accreted rules match the mining study's "frequent small additions" pattern and Claude Code's "anything you've had to correct twice" criterion, which grows without a matching removal rule.
- A workable division implied by the sources: reference and explanation written for people as the system of record; a short agent file listing commands, non-obvious constraints and pointers; procedures in on-demand skills; hard rules in mechanical checks.

### Gaps
- No study was found that measures human comprehension of docs that mix agent rules with user documentation. The failure modes for human readers are reported by practitioners, not measured.
- No source was found on jargon or rule-like tone specifically harming outside readers of agent-oriented repos.

## 3. Do agents do better with docs written for humans, and what do vendors say agents need from documentation

### Takeaway
The evidence suggests yes in a specific sense: accurate docs with worked examples help models most, wrong docs hurt more than missing docs, and existing human docs already supply what generated context files try to add. Vendors say agents need runnable verification commands, facts not visible in the code, and a small entry point that leads to deeper sources.

### Cited Findings
- [measured] Chen, Chen, Cao, Shen, Cheung, "When LLMs Meet API Documentation" (arXiv 2503.15231, 2025-03-19): for less common Python libraries, retrieving API documentation improved LLM code generation by 83% to 220%. Example code contributed the most; descriptive text and parameter lists contributed less. Models tolerated mild noise such as typos — [arXiv](https://arxiv.org/abs/2503.15231)
- [measured] Macke and Doyle (arXiv 2404.03114, 2024): incorrect documentation greatly hindered LLM code understanding, while incomplete or missing documentation did not significantly affect it *(snippet only)* — [arXiv](https://arxiv.org/abs/2404.03114)
- [measured] A class-level generation study (arXiv 2510.26130, 2025) found complete docstrings improved correctness by only 1 to 3%, with retrieval giving 4 to 7% when docstrings were partial; its failures were mostly attribute and type errors *(snippet only)* — [arXiv](https://arxiv.org/pdf/2510.26130)
- [measured] Gloaguen et al.: removing a repo's ordinary documentation is what made generated context files useful (+2.7%), which implies the ordinary docs were being used by the agents — [arXiv 2602.11988](https://arxiv.org/html/2602.11988)
- [vendor] Claude Code: "the single most useful line in your CLAUDE.md is the command that runs" the project's check, because the agent needs it to verify its own work — [Claude Code best practices](https://code.claude.com/docs/en/best-practices)
- [vendor] OpenAI: knowledge the agent cannot reach in the repository (chat threads, external documents) effectively does not exist for it; the team compares making the repo legible to agents with onboarding a new hire, and uses progressive disclosure from a small stable entry point — [OpenAI harness engineering](https://openai.com/index/harness-engineering/)
- [vendor] OpenAI's `docs/` includes `references/` holding LLM-friendly reference files for external tools, and `generated/` for docs produced from the system such as a database schema — [OpenAI harness engineering](https://openai.com/index/harness-engineering/)

### Inferences
- Examples and accuracy are the two properties with measured support. That matches what human-oriented guidance asks of reference docs, so writing for an outside human reader does not appear to cost agents anything.
- Because wrong docs measurably hurt and missing docs do not, stale documentation is a larger risk for agents than thin documentation. This supports generating reference from the source of truth and checking docs in CI.

### Gaps
- No study was found that isolates type signatures as a variable for agent performance.
- No head-to-head study was found comparing the same content written in a human style versus an agent-rule style.
- The API-doc studies test single-shot code generation, not long agentic tasks.

## 4. Evidence that interface or contract documentation helps people and agents understand scope and the effect of changes

### Takeaway
Support for the requester's claim is real but mostly indirect. Controlled experiments show design documentation helps human maintainers on complex changes at a maintenance cost, and API-doc retrieval helps models. The specs (OpenAPI, SemVer, Keep a Changelog) are built on the premise that a declared interface is what makes change communicable, but no study was found that measures interface docs improving an agent's sense of scope.

### Cited Findings
- [measured] Arisholm, Briand, Hove, Labiche (IEEE TSE, 2006; controlled experiments): for complex tasks past a certain complexity threshold, UML documentation helped maintenance *(snippet only; the summary was cut off)* — [Simula paper](https://web-backend.simula.no/sites/default/files/publications/Arisholm.2005.2.pdf)
- [measured] Scanniello, Gravino et al. aggregated 12 controlled experiments on UML models and Java code comprehension: the benefit is real but depends on context, and more experienced maintainers gained more *(snippet only; mostly student participants)* — [EMSE 2018](https://www.iris.unisa.it/retrieve/e2915b35-290e-8981-e053-6605fe0a83a3/EMSE_2018_gravino_risi.pdf)
- [measured] ADRs: an action-research study at one company (Ahmeti, Linder, Wohlrab, ECSA 2024) reported developers found ADRs useful and that where documentation is stored strongly affects perceived usefulness; a GitHub mining study (Buchgeher et al., IEEE Access 2023) found roughly half of repositories that start ADRs hold fewer than five records *(snippet only)* — [ECSA 2024](https://conf.researchr.org/details/ecsa-2024/ecsa-2024-research-papers/9/Introducing-Architecture-Decision-Records-in-Practice-An-Action-Research-Study); [IEEE Access 2023](https://doaj.org/article/f838f2a538ea48e7a3b15ce99befe612)
- [opinion] Nygard (2011-11-15), origin of ADRs: "Nobody ever reads large documents"; each record is one or two pages with Title, Context, Decision, Status, Consequences, so that newcomers are not left guessing why a decision was made — [Cognitect blog](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions)
- [vendor] OpenAPI Specification 3.2.1 (2026-09-10) defines "a standard, programming language-agnostic interface description for HTTP APIs, which allows both humans and computers to discover and understand the capabilities of a service without requiring access to source code" — [OpenAPI Specification](https://spec.openapis.org/oas/latest.html)
- [vendor] SemVer: "Software using Semantic Versioning MUST declare a public API", in code or strictly in documentation, and it should be precise and comprehensive. MAJOR is for incompatible API changes, MINOR for backward-compatible additions, PATCH for backward-compatible fixes. A deprecation needs a documentation update and a minor release before removal in a major release — [semver.org](https://semver.org/)
- [vendor] Keep a Changelog 1.1.0: "Changelogs are for humans, not machines." Change types are Added, Changed, Deprecated, Removed, Fixed, Security. Dumping commit logs is called bad practice because they are "full of noise". "If you do nothing else, list deprecations, removals, and any breaking changes in your changelog." — [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
- [vendor] OpenAI keeps a root `ARCHITECTURE.md` as a top-level map of business domains and package layering, separate from the agent file — [OpenAI harness engineering](https://openai.com/index/harness-engineering/)
- Counter-evidence [measured]: codebase overviews inside context files did not help agents find the relevant files sooner — [arXiv 2602.11988](https://arxiv.org/html/2602.11988). [vendor] Claude Code likewise advises against describing architecture and file layout in the always-loaded file — [Claude Code best practices](https://code.claude.com/docs/en/best-practices)

### Inferences
- The counter-evidence is narrower than it first looks. It concerns directory overviews preloaded into context, which restate what an agent can list for itself. It does not test contract documentation: what a command accepts and returns, what is stable, what a module owns. The second kind is what the API-doc studies found helpful.
- SemVer makes the dependency explicit: without a declared public interface there is no way to say whether a change is breaking. An operator-facing changelog therefore presupposes interface reference docs.
- A machine-checkable contract (schema, generated CLI reference, typed signatures) serves both audiences from one source and is the form least likely to go stale, which matters given that wrong docs hurt models more than absent ones.
- The human-side evidence says documentation pays off on complex changes and less on simple ones, so interface docs are best spent on the boundaries people and agents cross most.

### Gaps
- No study was found measuring whether interface docs, module READMEs, CODEOWNERS-style scope files, or C4/arc42 maps improve an agent's change scoping or reduce out-of-scope edits. The requester's second claim is plausible and consistent with the evidence, but unmeasured.
- C4, arc42, "Documenting Software Architectures" and protobuf/JSON Schema sources were not read in this pass; nothing is recorded for them.
- The UML experiments are old, mostly student-based, and about diagrams, so they transfer only loosely to text interface docs.

## 5. How well-regarded projects separate audiences in one repository

### Takeaway
Projects that are seen as doing this well split by reader need rather than by topic: learning, doing a task, looking something up, and understanding. Operator material and internals get their own sections, and agent instructions sit outside the docs tree as a short pointer file.

### Cited Findings
- [opinion] Diátaxis: "identifies four distinct needs, and four corresponding forms of documentation": tutorials (learning-oriented), how-to guides (goal-oriented), reference (information-oriented), explanation (understanding-oriented) — [diataxis.fr](https://diataxis.fr/)
- [vendor] Kubernetes enforces page types by directory. Concept: "explains some aspect of Kubernetes", typically with no step sequences, in `docs/concepts`. Task: "shows how to do a single thing, typically by giving a short sequence of steps", with "minimal explanation", in `docs/tasks`. Tutorial: a goal larger than a single task, in `docs/tutorials`. Reference pages for component tools are generated by scripts from the tools' own commands — [Kubernetes page content types](https://kubernetes.io/docs/contribute/style/page-content-types/)
- [vendor] PostgreSQL 19 manual (released 2026-11-19) separates audiences as parts: I Tutorial, II The SQL Language, III Server Administration, IV Client Interfaces, V Server Programming, VI Reference, VII Internals, VIII Appendixes, with Release Notes as Appendix E — [PostgreSQL docs](https://www.postgresql.org/docs/current/index.html)
- [vendor] OpenAI's agent-first repository layout: short `AGENTS.md` (table of contents) and `ARCHITECTURE.md` at the root; `docs/` with `design-docs/` (indexed, including core beliefs), `exec-plans/` (active, completed, tech-debt tracker), `generated/`, `product-specs/`, `references/`, and topic files such as `RELIABILITY.md` and `SECURITY.md` — [OpenAI harness engineering](https://openai.com/index/harness-engineering/)
- [vendor] Claude Code's own layering inside a repo: `CLAUDE.md` or `AGENTS.md` for always-on guidance, `.claude/rules/` with `paths` frontmatter for file-scoped rules, `.claude/skills/<name>/SKILL.md` for procedures loaded on demand — [Claude Code memory docs](https://code.claude.com/docs/en/memory)

### Inferences
- A layout consistent with all of the above: README (what it is, install, first use) → user docs split into tutorial, how-to, reference, explanation → operator docs (install, upgrade, configuration reference, runbooks) → contributor and internals docs → design records → a short agent file that points into these.
- Kubernetes and PostgreSQL both generate or tightly structure reference and keep it apart from explanation. Mixing rules, rationale and history in one page is the pattern these projects avoid.
- OpenAI's layout is the only cited example designed for agents first, and it still places knowledge in ordinary docs. It does not show how that repo serves outside users, so it is a model for the pointer pattern, not for user docs.

### Gaps
- Terraform's docs layout was not read. No repository was found that is documented as serving outside users, operators and agents equally well; the examples each cover part of the picture.
- No measured comparison of Diátaxis-style separation against other structures was found.

## 6. Operator-facing docs: what good ones look like and what SRE sources say they need

### Takeaway
Google's SRE sources ask that each alert have a playbook entry with a small agreed structure: severity and impact, debugging suggestions, and steps to mitigate and resolve. They warn that playbooks go stale as fast as production changes and that a deterministic list of commands should become automation.

### Cited Findings
- [vendor] SRE Workbook, On-Call chapter: playbooks are "high-level instructions on how to respond to automated alerts". Each explains the alert's severity and impact, gives debugging suggestions, and lists actions to mitigate impact and fully resolve the alert. An entry is usually created when the alert is created — [SRE Workbook, On-Call](https://sre.google/workbook/on-call/)
- [vendor] Same chapter: playbooks "reduce stress, the mean time to repair (MTTR), and the risk of human error". Level of detail is "a contentious topic" among Google SREs: some prefer general, slow-changing entries read with an architecture diagram, others step-by-step entries to reduce human variability. Teams should at least agree on the minimal structured details — [SRE Workbook, On-Call](https://sre.google/workbook/on-call/)
- [vendor] Same chapter: playbook details go out of date at the rate production changes; on-call engineers should update the entry when the page fires; watch for entries accumulating information beyond the agreed structure; if a playbook is a deterministic command list, automate it — [SRE Workbook, On-Call](https://sre.google/workbook/on-call/)
- [vendor] SRE Book, Monitoring Distributed Systems: "Every page should be actionable." "Pages with rote, algorithmic responses should be a red flag." — [SRE Book](https://sre.google/sre-book/monitoring-distributed-systems/)
- [vendor] The SRE book's claim that recording practices in a playbook gives roughly a 3x MTTR improvement over "winging it" *(snippet only, via an O'Reilly excerpt; Google's internal observation, no published method)* — [O'Reilly, Tenets of SRE](https://oreilly.com/ideas/tenets-of-sre)
- [vendor] PostgreSQL gives operators their own part, "Server Administration", apart from the SQL language, client interfaces and the command reference — [PostgreSQL docs](https://www.postgresql.org/docs/current/index.html)
- [vendor] Kubernetes task pages have a fixed shape an operator can scan: overview, prerequisites, steps, discussion, what's next — [Kubernetes page content types](https://kubernetes.io/docs/contribute/style/page-content-types/)
- [vendor] For upgrades, Keep a Changelog and SemVer together set the operator contract: breaking changes, deprecations and removals are listed first-class, and a deprecation ships in a minor release before removal in a major one — [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); [semver.org](https://semver.org/)

### Inferences
- The Workbook's warning about playbooks "accumulating information beyond the agreed structured details" describes the same accretion seen in agent files. The remedy is the same in both: a fixed small structure per entry, and promotion of repeated knowledge into automation or checks.
- Operator docs in the cited projects are organized by the moment of need (install, configure, upgrade, respond to an alert), each with prerequisites and steps, and they link out to explanation instead of containing it.
- A runbook written to the Workbook's structure is also directly usable by an agent as an on-demand procedure, which is where Claude Code's guidance says an incident runbook belongs.

### Gaps
- The MTTR benefit is asserted by Google without published data; the 3x figure was not verified at the primary source in this pass.
- No install, upgrade or configuration-reference page from a specific project was examined in detail, so "what good looks like" for those rests on structure alone.
- Terraform's operator docs were not read.
