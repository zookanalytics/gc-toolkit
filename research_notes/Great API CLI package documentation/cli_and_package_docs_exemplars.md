# CLI and package documentation exemplars: what they do that works

Research date: 2026-12-28. Two kinds of evidence are used below and are labelled.

- **Fetched**: the page was read during this research and the link is the page read.
- **Local run**: help output captured by running the installed binary in the research
  sandbox (git 2.43.0, gh 2.89.0, jq 1.7, ripgrep 14.1.0, cargo 1.100.1, docker 29.10.2,
  go 1.27.5). The link points at the tool's home, not at a page that was read. Output can
  differ in other versions.

Not installed and not read: kubectl, fly, heroku CLI binaries, the tldr client. Claims
about those tools' own help screens are in Gaps, not Findings.

## What does a great `--help` screen contain and omit, and in what order? What do clig.dev and similar guidelines say, and which tools follow them?

### Takeaway
The published guidance and the best tools agree on a two-tier design: a short screen
(one-line purpose, usage line, one or two examples, the common commands or flags, a
pointer to more) and a long screen on request. The well-regarded tools differ mainly in
where they put examples and in how they group commands, and none of the ones run here
follows clig.dev's "lead with examples" literally.

### Cited Findings

**clig.dev (Command Line Interface Guidelines; authors Aanand Prasad, Ben Firshman, Carl Tashian, Eva Parish; page carries no publication date)**
- Two tiers are prescribed: "Display concise help text by default" when the command is run with no arguments or a required argument is missing, and "Show full help when `-h` and `--help` are passed." — [clig.dev](https://clig.dev/) (fetched)
- The concise screen should contain four things: a description of what the program does, one or two example invocations, flag descriptions unless there are many, and a pointer to `--help`. — [clig.dev](https://clig.dev/) (fetched)
- Order rules: "Lead with examples." and "Display the most common flags and commands at the start of the help text." If there are many examples, the exhaustive set goes to a cheat sheet or web page. — [clig.dev](https://clig.dev/) (fetched)
- `-h` is reserved: "Don't overload `-h`." Help should work with other flags present, so `-h` can be appended to any command. — [clig.dev](https://clig.dev/) (fetched)
- Help links outward: "In help text, link to the web version of the documentation", to a specific page or anchor where possible, and "Provide a support path for feedback and issues." — [clig.dev](https://clig.dev/) (fetched)
- Typos get a suggestion, not a silent correction: "If the user did something wrong and you can guess what they meant, suggest it." — [clig.dev](https://clig.dev/) (fetched)
- Documentation lives in three places: "Provide web-based documentation", "Provide terminal-based documentation", "Consider providing man pages". Terminal docs are valued because they match the installed version and work offline. git and npm are cited for exposing man content through a `help` subcommand (`npm help ls`). — [clig.dev](https://clig.dev/) (fetched)
- The tools clig.dev itself holds up: jq for the concise screen, git for grouped subcommands, heroku for formatted help, brew and heroku for did-you-mean suggestions. — [clig.dev](https://clig.dev/) (fetched)
- Related output rules that shape what docs must explain: "Human-readable output is paramount", "If you change state, tell the user", offer `--json` for structured and `--plain` for stable tabular output, and "Catch errors and rewrite them for humans." — [clig.dev](https://clig.dev/) (fetched)

**Heroku CLI style guide (no dedicated help section; the description rules are the relevant part)**
- Purpose statement: "The Heroku CLI is for humans before machines." Input and output "should be consistent across commands to allow the user to easily learn how to interact with new commands." — [Heroku CLI Style Guide](https://devcenter.heroku.com/articles/cli-style-guide) (fetched)
- Description rule, the tightest length rule found: descriptions are required for every topic and command, and "should fit on 80 character width screens, begin with a lowercase character, and should not end in a period." Flag descriptions follow the same rule and must be "concise (so as to fit on narrow screens)". — [Heroku CLI Style Guide](https://devcenter.heroku.com/articles/cli-style-guide) (fetched)
- Naming is the first layer of documentation: "Generally topics are plural nouns and commands are verbs", names are a single lowercase word, and the root command of a topic lists the nouns ("Never create a `*:list` command"). — [Heroku CLI Style Guide](https://devcenter.heroku.com/articles/cli-style-guide) (fetched)
- "Flags are preferred to args", because they "make the use of the CLI clearer", can be given in any order, and allow better error messages. Args are fine when there is one or the order is obvious. — [Heroku CLI Style Guide](https://devcenter.heroku.com/articles/cli-style-guide) (fetched)
- Output contract: stdout for output, stderr for warnings, errors and progress; "Human-readable output should be grep-parseable, but not necessarily awk-parseable"; `--json` where scripting matters. — [Heroku CLI Style Guide](https://devcenter.heroku.com/articles/cli-style-guide) (fetched)
- A stated stability promise for output: commands should not "change their inputs and stdout after general availability in ways that will break current scripts. Generally this means additional information is OK, but modifying existing output is problematic." — [Heroku CLI Style Guide](https://devcenter.heroku.com/articles/cli-style-guide) (fetched)
- Prompts must be bypassable: "Ensure that args or flags can always be provided to bypass the prompt." — [Heroku CLI Style Guide](https://devcenter.heroku.com/articles/cli-style-guide) (fetched)

**What the tools actually print (local runs)**
- `jq -h` (jq 1.7) fits the clig.dev concise pattern most closely. In order: name and version line, three usage lines, a three-line statement of what jq does, a note that the simplest filter is `.` with a pointer to `man jq` and the website, one worked example with its output, then the option list with one line each. — local run; tool home [jq](https://jqlang.github.io/jq/)
- `git` with no arguments (git 2.43.0) prints a usage line, then 22 common commands under five task-phrased headings ("start a working area", "work on the current change", "examine the history and state", "grow, mark and tweak your common history", "collaborate"), each with a one-line imperative description ("Clone a repository into a new directory"). Three of the headings point at a guide ("see also: git help tutorial"). It closes with how to list everything (`git help -a`, `git help -g`). It contains no examples. — local run; tool home [git](https://git-scm.com/docs/git)
- `git commit -h` is the counter-example in the same tool: it opens with an eight-line bracketed synopsis of every option combination before any description. — local run; tool home [git](https://git-scm.com/docs/git-commit)
- `gh` with no arguments (gh 2.89.0) prints, in order: a one-line purpose ("Work seamlessly with GitHub from the command line."), USAGE, CORE COMMANDS (10), GITHUB ACTIONS COMMANDS, ALIAS COMMANDS, ADDITIONAL COMMANDS, HELP TOPICS, FLAGS, EXAMPLES. Core commands are split from the long tail, and concept docs ("environment", "exit-codes", "formatting", "reference") are reachable as help topics from the same screen. Examples come last, not first. — local run; tool home [GitHub CLI manual](https://cli.github.com/manual/)
- `gh pr create --help` prints, in order: a one-sentence purpose, a sentence stating the output ("Upon success, the URL of the created pull request will be printed."), about 30 lines of behaviour prose (prompts, precedence of `--title` over `--fill`, default base branch, required auth scope), USAGE, ALIASES, FLAGS, INHERITED FLAGS, EXAMPLES (five one-liners), LEARN MORE. — local run; tool home [GitHub CLI manual](https://cli.github.com/manual/)
- `gh help exit-codes` documents the exit contract in four lines (0 success, 1 failure, 2 cancelled, 4 authentication required) and adds a caveat that individual commands may use more. — local run; tool home [GitHub CLI manual](https://cli.github.com/manual/)
- ripgrep implements the two tiers with two flags and says so on the screen: "Use -h for short descriptions and --help for more details." In ripgrep 14.1.0, `rg -h` is 135 lines and `rg --help` is 1,564 lines. The short screen opens with a three-line description that also states the default behaviour ("By default, ripgrep will respect gitignore rules and automatically skip hidden files/directories and binary files"), then USAGE, POSITIONAL ARGUMENTS, and options grouped by purpose (INPUT OPTIONS, SEARCH OPTIONS, and so on), not alphabetically. — local run; tool home [ripgrep](https://github.com/BurntSushi/ripgrep)
- `cargo` with no arguments (cargo 1.100.1) prints a three-word purpose ("Rust's package manager"), usage, 13 global options, then 16 commands in workflow order (build, check, clean, doc, new, init, add, remove, run, test, ...), ending "... See all commands with --list" and "See 'cargo help <command>' for more information on a specific command." — local run; tool home [Cargo book](https://doc.rust-lang.org/cargo/)
- `docker` with no arguments (docker 29.10.2) splits "Common Commands" (13, starting with run, exec, ps, build) from "Management Commands", after a one-line purpose. — local run; tool home [Docker CLI reference](https://docs.docker.com/reference/cli/docker/)

### Inferences
- The shared skeleton across jq, git, gh, cargo, docker and ripgrep is: one-line purpose, usage line, a curated subset (not the full list) of commands or flags with one-line descriptions, then a pointer to the full list. Curation is the observable technique; every one of these tools hides most of its surface on the first screen.
- Grouping by task or purpose (git's five headings, gh's CORE versus ADDITIONAL, docker's Common versus Management, ripgrep's option categories) is more common in the exemplars than alphabetical order.
- One-line descriptions use a consistent grammatical form within each tool: imperative verb phrase, no trailing period (git, gh, cargo, docker). Heroku's guide is the only source found that writes this down as a rule.
- clig.dev's "lead with examples" is the guideline least followed by its own exemplars: jq puts one example mid-screen, gh puts examples last, git and cargo top-level screens have none.
- gh's command help is the best example found of stating a command's contract in help text: what is printed on success, what prompts appear and how to skip them, which flag wins on conflict, and what auth is needed.

### Gaps
- GNU Coding Standards text on `--help` and `--version` could not be read (gnu.org returned HTTP 503), and POSIX Utility Syntax Guidelines were not fetched. No findings are recorded for either.
- kubectl, fly and heroku help output were not observed (binaries not installed, pages not fetched).
- No controlled evidence was found that any help layout improves task success. The guidelines are practitioner consensus, not measured results.
- clig.dev shows no publication date on the page; it is commonly dated to 2020, which was not verified here.

## Why are tldr-pages and Redis-style command pages seen as easier than man pages? What is the structure of each?

### Takeaway
tldr pages replace a complete reference with at most eight task-labelled, copyable examples under a one-line description. Redis command pages keep the full reference but put it in a fixed template with the contract facts (syntax, complexity, version, return values) in the same place on every page. Man pages have a sound fixed order too, but put examples near the end and options in one flat list.

### Cited Findings

**tldr-pages**
- The project calls itself "a collection of community-maintained help pages for command-line tools" and "a simpler, more approachable complement to traditional man pages." — [tldr-pages README](https://github.com/tldr-pages/tldr/blob/main/README.md) (fetched)
- Its stated criticism of man pages is ordering by completeness, not usefulness: in `man tar` the first option shown is `-b blocksize`, "Specify the block size, in 512-byte records, for tape drive I/O", which is "only needed when reading from or writing to tape drives." The project sees "room for simpler help pages focused on practical examples." — [tldr-pages README](https://github.com/tldr-pages/tldr/blob/main/README.md) (fetched)
- Page template, fixed: an H1 with the command name; a blockquote with a "Short, snappy command description" of one line (two if needed); a "More information" link; then examples, each a `- Description:` line followed by the command in backticks. — [tldr style guide](https://github.com/tldr-pages/tldr/blob/main/contributing-guides/style-guide.md) (fetched)
- Hard cap: a maximum of 8 examples per page. — [tldr style guide](https://github.com/tldr-pages/tldr/blob/main/contributing-guides/style-guide.md) (fetched)
- Ordering: most practical commands first; help and version examples last. — [tldr style guide](https://github.com/tldr-pages/tldr/blob/main/contributing-guides/style-guide.md) (fetched)
- Wording: every description is in the imperative mood ("Go to the specified directory"), does not repeat the page title, and does not say the program is a command-line tool. No bold or italics. — [tldr style guide](https://github.com/tldr-pages/tldr/blob/main/contributing-guides/style-guide.md) (fetched)
- Placeholders are marked with `{{...}}` and named for what goes there (`{{path/to/source_file}}`), so the user can see which part to replace. For irreversible operations the placeholder is chosen to prevent blind copy-paste (`{{/dev/sdX}}`). — [tldr style guide](https://github.com/tldr-pages/tldr/blob/main/contributing-guides/style-guide.md) (fetched)
- Long options are preferred over short ones (`--help` over `-h`), which makes examples self-explaining. — [tldr style guide](https://github.com/tldr-pages/tldr/blob/main/contributing-guides/style-guide.md) (fetched)
- tldr does not try to be the reference: the "More information" link goes to the author's own documentation, with manned.org as fallback. — [tldr style guide](https://github.com/tldr-pages/tldr/blob/main/contributing-guides/style-guide.md) (fetched)
- Julia Evans reports of tldr: "Lots of people have told me they find it useful." — [Notes on clarifying man pages, Feb 2026](https://jvns.ca/blog/2026/02/18/man-pages/) (fetched)

**Redis command pages (the `SET` page as read)**
- Each page is driven by structured metadata: a one-sentence description ("Sets the string value of a key, ignoring its type. The key is created if it doesn't exist."), a syntax string, `complexity` ("O(1)"), `since` ("1.0.0"), ACL categories (`@write`, `@string`, `@slow`), and a per-argument `since` (for example `GET` since 6.2.0, `KEEPTTL` since 6.0.0, `IFEQ` since 8.4.0). — [Redis SET](https://redis.io/docs/latest/commands/set/) (fetched)
- Body order on the page: three plain sentences of behaviour ("Set `key` to hold the string `value`. If `key` already holds a value, it is overwritten, regardless of its type. Any previous time to live associated with the key is discarded on successful `SET` operation."), Required arguments, Optional arguments, Examples, Details (including Patterns), product compatibility table, Return information. — [Redis SET](https://redis.io/docs/latest/commands/set/) (fetched)
- Each option gets one sentence ("NX: Only set the key if it does not already exist."), and the page states up front which options are mutually exclusive. — [Redis SET](https://redis.io/docs/latest/commands/set/) (fetched)
- The example is a short transcript showing commands with their replies (`> SET mykey "Hello"` then `OK`), with the same operation available in a dozen client languages. — [Redis SET](https://redis.io/docs/latest/commands/set/) (fetched)
- Return information is an exhaustive case list per protocol version (RESP2, RESP3): which reply type comes back under which condition, including the cases where the key was not set. — [Redis SET](https://redis.io/docs/latest/commands/set/) (fetched)
- Usage patterns and advice are kept in a separate "Patterns" section after the reference facts, and the page marks its own locking pattern as discouraged in favour of Redlock. — [Redis SET](https://redis.io/docs/latest/commands/set/) (fetched)

**Man page conventions (man-pages(7), Linux man-pages 6.20, dated 2026-02-08)**
- Conventional section order: NAME, LIBRARY, SYNOPSIS, CONFIGURATION, DESCRIPTION, OPTIONS, EXIT STATUS, RETURN VALUE, ERRORS, ENVIRONMENT, FILES, ATTRIBUTES, VERSIONS, STANDARDS, HISTORY, NOTES, CAVEATS, BUGS, EXAMPLES, AUTHORS, SEE ALSO. SYNOPSIS, DESCRIPTION and SEE ALSO are the required ones. — [man-pages(7)](https://man7.org/linux/man-pages/man7/man-pages.7.html) (fetched)
- EXAMPLES sits near the end of that order, after BUGS. — [man-pages(7)](https://man7.org/linux/man-pages/man7/man-pages.7.html) (fetched)
- SYNOPSIS is defined as "A brief summary of the command or function's interface." DESCRIPTION should describe the usual case and omit internals. — [man-pages(7)](https://man7.org/linux/man-pages/man7/man-pages.7.html) (fetched)
- The convention gives each contract fact a named home: EXIT STATUS for commands, RETURN VALUE and ERRORS for functions (errors listed alphabetically, one entry per condition), ATTRIBUTES for thread safety, STANDARDS for conformance, HISTORY for when the interface appeared or changed ("As a general rule, every new interface should include a HISTORY section."), CAVEATS for typical misuse, BUGS for known defects. — [man-pages(7)](https://man7.org/linux/man-pages/man7/man-pages.7.html) (fetched)

**Practitioner analysis of what makes man pages hard (Julia Evans, Feb 2026)**
- Complaints: a synopsis that lists every flag is unreadable (`ls [-@ABCFGHILOPRSTUWabcdefghiklmnopqrstuvwxy1%,]`); in a terminal it is "hard to know what sections the man page has"; "After a certain level of complexity a man page gets really hard to navigate." — [Notes on clarifying man pages](https://jvns.ca/blog/2026/02/18/man-pages/) (fetched)
- Examples were the feature readers named most. One commenter: "I like any man page that has examples." GNU coreutils man pages lack examples; OpenBSD's `tail` page has them. rsync places examples at the start. — [Notes on clarifying man pages](https://jvns.ca/blog/2026/02/18/man-pages/) (fetched)
- Techniques she found in well-liked pages: rsync "keeps its SYNOPSIS very terse" and adds an OPTIONS SUMMARY with one line per option; strace "organizes its options by category"; curl gives an example for every option and keeps each option in its own source file with an "Example" field; `man ascii` is "very easy to scan" because it is a table; perlcheat is a condensed cheat sheet; the HTML git pages have a sidebar table of contents. — [Notes on clarifying man pages](https://jvns.ca/blog/2026/02/18/man-pages/) (fetched)
- She followed up by adding basic examples to the tcpdump and dig man pages, aimed at infrequent users. — [Examples for the tcpdump and dig man pages, Mar 2026](https://jvns.ca/blog/2026/03/10/examples-for-the-tcpdump-and-dig-man-pages/) (search summary only; page not fetched)

### Inferences
- tldr and Redis are easier for different reasons. tldr drops completeness and orders by frequency of use. Redis keeps completeness but makes every page the same shape, so a reader learns once where complexity, version and return values are.
- Both write for the returning reader who knows roughly what the tool does and needs the exact form. Neither teaches concepts on the command page.
- The tldr cap of 8 examples and Heroku's 80-character description rule are the only hard numeric limits found in CLI guidance. Both force the writer to choose.
- The man page section list is a ready-made checklist of contract facts (exit status, errors, environment, files, history, caveats). The criticism is of ordering and navigation, not of the checklist.
- Redis's per-argument `since` field and Django's `versionadded` markup (see the contract section) are the same technique: version facts attached to the smallest unit they apply to.

### Gaps
- No reading-time or task-success measurement comparing tldr with man pages was found. The evidence that tldr is easier is adoption and reader reports.
- The Redis page as fetched is long in rendered form because every client-language example is expanded; the claim that readers find Redis command pages easy is reputation and was not sourced to a study or survey here.
- The tcpdump and dig follow-up post was seen only in a search summary.

## What does a great README contain in its first screen, and what do the README standards prescribe?

### Takeaway
The standards agree on the opening sequence: name, a one-line description, then install and a minimal usage example, with everything else below. The best-known exemplar read here (Requests) gets its name, an eight-word description and a working example with real output onto the first screen.

### Cited Findings
- Standard Readme required sections, in mandated order: Title, Short Description, Table of Contents, Install, Usage, Contributing, License. Optional sections slot between them (Banner, Badges, Long Description, Security, Background, Extra Sections, API, Maintainers, Thanks). License must be last. — [Standard Readme spec](https://github.com/RichardLitt/standard-readme/blob/main/spec.md) (fetched)
- The short description has a hard limit: "Must be less than 120 characters", on its own line, with no heading, and matching the package manager's `description` field and the GitHub description. — [Standard Readme spec](https://github.com/RichardLitt/standard-readme/blob/main/spec.md) (fetched)
- A table of contents is required, but optional for READMEs shorter than 100 lines. — [Standard Readme spec](https://github.com/RichardLitt/standard-readme/blob/main/spec.md) (fetched)
- Install must include a code block showing how to install. Usage must include a code block showing common usage, a CLI block if there is a CLI, and import-plus-usage if the package is importable. — [Standard Readme spec](https://github.com/RichardLitt/standard-readme/blob/main/spec.md) (fetched)
- The long description is suggested at a few paragraphs; longer material belongs in Background. The API section may be a pointer to a generated file. — [Standard Readme spec](https://github.com/RichardLitt/standard-readme/blob/main/spec.md) (fetched)
- Contributing must state where to ask questions and whether pull requests are accepted. — [Standard Readme spec](https://github.com/RichardLitt/standard-readme/blob/main/spec.md) (fetched)
- Make a README defines a README as "a text file that introduces and explains a project" and suggests, in order: Name, Description, Badges, Visuals, Installation, Usage, Support, Roadmap, Contributing, Authors and acknowledgment, License, Project status. — [Make a README](https://www.makeareadme.com/) (fetched)
- Make a README asks for usage examples that are minimal and show expected output, with links to longer examples. — [Make a README](https://www.makeareadme.com/) (fetched)
- On length, Make a README sides with more: "while a README can be too long and detailed, too long is better than too short." — [Make a README](https://www.makeareadme.com/) (fetched)
- GitHub's guidance frames a README as five answers: "What the project does", "Why the project is useful", "How users can get started with the project", "Where users can get help with your project", "Who maintains and contributes to the project". — [GitHub: About READMEs](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-readmes) (fetched)
- GitHub generates a table of contents from headings automatically and truncates content beyond 500 KiB. — [GitHub: About READMEs](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-readmes) (fetched)
- The Requests README opens with the title, then one sentence ("**Requests** is a simple, yet elegant, HTTP library."), then immediately an interactive session that makes an authenticated request and shows the status code, a header, the encoding, the text and the parsed JSON with their actual values. Install instructions and the feature list come after. The whole README is about 80 lines with two further headings. — [Requests README](https://github.com/psf/requests/blob/main/README.md) (fetched)
- rustdoc's guidance for a crate front page asks the same of the first line: "Users should know whether this crate meets their use case after reading this line", written as "a sentence without highly technical details". After the introduction, "it is important that the front-page gives an example of how to use the crate in a real world setting." — [rustdoc: How to write documentation](https://doc.rust-lang.org/rustdoc/how-to-write-documentation.html) (fetched)

### Inferences
- The standards converge on three first-screen items: what it is in one line, how to install it, and one example that runs. Requests reorders them (example before install), which suggests the example is what earns the reader's attention.
- Showing output with the example (Requests, Make a README's advice, jq's help, Redis transcripts) recurs across every category in these notes. It lets a reader judge the tool without running it.
- The one-line description is treated as reusable metadata, not prose: Standard Readme requires it to match the package manager field, and Go and Rust reuse the first sentence in listings (see the next section).
- The standards disagree mildly on length. Standard Readme pushes detail out (Background, external API file); Make a README says too long beats too short. Neither sets a maximum.

### Gaps
- None of the README standards read says anything explicit about "the first screen"; that framing is an inference from their section order.
- Standard Readme and Make a README carry no visible revision dates in the content read; both are several years old and were not checked for recent changes.
- Tailwind, htmx, Django and SQLite READMEs or landing pages were not read.

## How do Go and Rust keep package docs short and accurate (first-sentence summary rule, examples compiled and tested, docs generated from code)?

### Takeaway
Both ecosystems make the first sentence of a doc comment do double duty as the listing entry, write the docs in the source next to the declaration, and run the examples as tests so a wrong example fails the build. Go's rules also say what to leave out.

### Cited Findings

**Go**
- Coverage rule: "Every exported (capitalized) name should have a doc comment." "Every package should have a package comment introducing the package." — [Go Doc Comments](https://go.dev/doc/comment) (fetched)
- First-sentence form is fixed: for a package, "the first sentence begins with "Package "" (example: "Package path implements utility routines for manipulating slash-separated paths."). For a command, the first sentence begins with the program name and "describes the behavior of the program rather than the Go symbols in the package." — [Go Doc Comments](https://go.dev/doc/comment) (fetched)
- Function comments say what comes back: "A function's doc comment should explain what the function returns or, for functions called for side effects, what it does." Booleans use "reports whether"; "The phrase "or not" is unnecessary." — [Go Doc Comments](https://go.dev/doc/comment) (fetched)
- Explicit omission rule: "Doc comments should not explain internal details such as the algorithm used in the current implementation. Those are best left to comments inside the function body." Asymptotic bounds are allowed "when that detail is particularly important to callers." — [Go Doc Comments](https://go.dev/doc/comment) (fetched)
- Defaults remove words: "programmers can assume that a top-level function is safe to call from multiple goroutines; this fact need not be stated explicitly", and a type is assumed safe for one goroutine at a time unless the comment says otherwise. — [Go Doc Comments](https://go.dev/doc/comment) (fetched)
- Observed result: `go doc strings.Cut` prints the signature with named results and three sentences: "Cut slices s around the first instance of sep, returning the text before and after sep. The found result reports whether sep appears in s. If sep does not appear in s, cut returns s, "", false." `go doc -all sort` opens with one sentence: "Package sort provides primitives for sorting slices and user-defined collections." — local run of go 1.27.5; reference [pkg.go.dev/strings#Cut](https://pkg.go.dev/strings#Cut)
- Examples are tests: Example functions live in `_test.go` files, are compiled by `go test`, and are run when they carry an output comment. "The test passes if the test's output matches its output comment." An example without an output comment is compiled but not run. — [Testable Examples in Go, Go Blog, Andrew Gerrand, 7 May 2015](https://go.dev/blog/examples) (fetched; older source, mechanism still current)
- The stated reason: executable documentation "guarantees that the information will not go out of date as the API changes." — [Testable Examples in Go](https://go.dev/blog/examples) (fetched)
- Examples are attached to what they document by name: `ExampleFoo` for function or type `Foo`, `ExampleBar_Qux` for method `Qux` of `Bar`, `Example` for the package, with a lowercase suffix for additional examples. — [Testable Examples in Go](https://go.dev/blog/examples) (fetched)

**Rust**
- Prescribed shape of every item's documentation: "[short sentence explaining what it is]", "[more detailed explanation]", "[at least one code example that users can copy/paste to try it]", "[even more advanced explanations if necessary]". — [rustdoc: How to write documentation](https://doc.rust-lang.org/rustdoc/how-to-write-documentation.html) (fetched)
- The summary is reused mechanically: "Everything before the first empty line will be reused to describe the component in searches and module overviews." "It is good practice to keep the summary to one line: concise writing is a goal of good documentation." — [rustdoc: How to write documentation](https://doc.rust-lang.org/rustdoc/how-to-write-documentation.html) (fetched)
- Examples are tests: "`rustdoc` supports executing your documentation examples as tests. This makes sure that examples within your documentation are up to date and working." A doctest passes if it compiles and runs without panicking. — [rustdoc: Documentation tests](https://doc.rust-lang.org/rustdoc/write-documentation/documentation-tests.html) (fetched)
- Setup can be hidden from the reader while still compiled: lines starting with `#` "will be hidden from the output, but will be used when compiling your code." — [rustdoc: Documentation tests](https://doc.rust-lang.org/rustdoc/write-documentation/documentation-tests.html) (fetched)
- Examples that cannot run are still checked: `no_run` "will compile your code but not run it"; `should_panic` and `compile_fail` assert the failure. `ignore` is discouraged: "this is almost never what you want". — [rustdoc: Documentation tests](https://doc.rust-lang.org/rustdoc/write-documentation/documentation-tests.html) (fetched)
- Rust API Guidelines on examples: every public item should have "an example that exercises the functionality", and the example should show why someone would use the item, not only how to call it (C-EXAMPLE). Crate-level docs should be thorough and include examples (C-CRATE-DOC). — [Rust API Guidelines: Documentation](https://rust-lang.github.io/api-guidelines/documentation.html) (fetched)
- Examples should use `?` and not `unwrap`, because users copy them: "Unwrapping an error should be a conscious decision that the user needs to make." (C-QUESTION-MARK) — [Rust API Guidelines: Documentation](https://rust-lang.github.io/api-guidelines/documentation.html) (fetched)
- The reference should show only what users need: implementation details are kept out of the rendered docs with `#[doc(hidden)]` and `pub(crate)` (C-HIDDEN). — [Rust API Guidelines: Documentation](https://rust-lang.github.io/api-guidelines/documentation.html) (fetched)
- Observed result on `std::vec::Vec`: `with_capacity` opens "Constructs a new, empty `Vec<T>` with at least the specified capacity." and has Panics and Examples sections; `from_raw_parts` opens "Creates a `Vec<T>` directly from a pointer, a length, and a capacity." and has Safety and Examples sections. — [std::vec::Vec](https://doc.rust-lang.org/std/vec/struct.Vec.html) (fetched, first 100,000 characters only)

**Python, for comparison (older source)**
- PEP 257 (created 2001, status Active, last modified 2024) sets the same first-line rule: a one-line docstring is "a phrase ending in a period" that states the effect as a command ("Do this", "Return that"), and "should NOT be a "signature" reiterating the function/method parameters." Multi-line docstrings start with a one-line summary, then a blank line; indexing tools may use the summary. — [PEP 257](https://peps.python.org/pep-0257/) (fetched)

### Inferences
- Three mechanisms keep these docs accurate, and all three are enforced by tooling, not by review: docs are generated from comments next to the code, the first sentence is extracted for indexes (so a bad one is visible everywhere), and examples are compiled or run in the test suite.
- Brevity comes from conventions about what not to say. Go names defaults that need no statement (concurrency safety of functions) and bans implementation detail from doc comments. Rust hides non-public items from the reference. PEP 257 bans restating the signature.
- The signature carries much of the documentation. Go's guidance to name results (`before, after string, found bool`) lets a three-sentence comment cover inputs, outputs and the not-found case.
- Go and Rust differ on the summary's grammatical form (Go: full sentence starting with the name; Python: imperative phrase; Rust: short sentence, third person in std) but each ecosystem is internally uniform, and that uniformity is what makes listings scannable.

### Gaps
- Effective Go was not fetched; the Go findings come from the newer Go Doc Comments page and the 2015 blog post.
- pkg.go.dev and docs.rs site behaviour (automatic builds on publish, version selectors, badges) was not read directly. That docs.rs builds docs automatically for every published crate is widely stated but is not sourced here.
- The Go Doc Comments page has no rule on Example functions; the only source for the mechanism here is the 2015 blog post.
- `Vec::insert` and `Vec::swap_remove` were beyond the portion of the page read.

## How do these ecosystems document an interface's contract and scope (what it does, inputs, outputs, errors, stability guarantees) in few words?

### Takeaway
Each ecosystem gives every contract fact a fixed, named slot and attaches it to the smallest unit it applies to: Rust uses Errors, Panics and Safety headings plus a version label; man pages use EXIT STATUS, ERRORS and HISTORY; Redis uses complexity, since and a return-case list; Go folds the facts into a few sentences in a fixed phrasing. Scope is kept narrow by separating reference from tutorials, how-tos and explanation.

### Cited Findings

**What it does, inputs and outputs**
- Go: named parameters and results are referred to directly in the sentence, with no parameter table. The `io.Reader` comment states the contract for callers and implementers in prose, including bounds ("It returns the number of bytes read (0 <= n <= len(p)) and any error encountered") and caller obligations ("Callers should always process the n > 0 bytes returned before considering the error err."). — local run of `go doc io.Reader`, go 1.27.5; reference [pkg.go.dev/io#Reader](https://pkg.go.dev/io#Reader)
- Go types: "A type's doc comment should explain what each instance of that type represents or provides", and the zero value's meaning is documented when not obvious ("The zero value for Buffer is an empty buffer ready to use."). — [Go Doc Comments](https://go.dev/doc/comment) (fetched)
- Go special cases are listed as a compact table of input-to-output facts (`Sqrt(+Inf) = +Inf`, `Sqrt(x < 0) = NaN`): "Special cases can be particularly important to document." — [Go Doc Comments](https://go.dev/doc/comment) (fetched)
- PEP 257 lists what a function docstring covers: behaviour, arguments, return values, side effects, exceptions raised, and restrictions on when it can be called. A script's docstring "should be usable as its usage message". — [PEP 257](https://peps.python.org/pep-0257/) (fetched)
- gh states output and exit behaviour in help: "Upon success, the URL of the created pull request will be printed", and a four-line exit code table under `gh help exit-codes`. — local run of gh 2.89.0; tool home [GitHub CLI manual](https://cli.github.com/manual/)
- SQLite's C reference page for `sqlite3_open` puts the C prototypes first, then prose. Return contract in three sentences: "If the database is opened (and/or created) successfully, then SQLITE_OK is returned." "Otherwise an error code is returned." "A database connection handle is usually returned in *ppDb, even if an error occurs." — [SQLite: Opening A New Database Connection](https://sqlite.org/c3ref/open.html) (fetched)

**Errors and failure**
- Rust fixes the headings (C-FAILURE): error conditions go in an "Errors" section, panic conditions in a "Panics" section, and unsafe functions get a "Safety" section listing the invariants the caller must uphold. — [Rust API Guidelines: Documentation](https://rust-lang.github.io/api-guidelines/documentation.html) (fetched)
- Observed: `Vec::with_capacity` Panics section is one sentence, "Panics if the new capacity exceeds `isize::MAX` _bytes_." — [std::vec::Vec](https://doc.rust-lang.org/std/vec/struct.Vec.html) (fetched)
- Go has no dedicated error rule but the exemplar phrasing is exhaustive in one sentence: "The only possible returned error is [ErrBadPattern], when pattern is malformed." and "A successful Copy returns err == nil, not err == EOF." — [Go Doc Comments](https://go.dev/doc/comment) (fetched)
- Man pages: ERRORS lists each errno with its cause, alphabetically, with separate entries per condition; EXIT STATUS lists exit values and causes. — [man-pages(7)](https://man7.org/linux/man-pages/man7/man-pages.7.html) (fetched)
- Redis: return information enumerates every reply by condition, including not-set cases, per protocol version. — [Redis SET](https://redis.io/docs/latest/commands/set/) (fetched)

**Stability and versions**
- Rust std shows a version label on each item (`1.0.0`), and marks unstable items with a banner, "This is a nightly-only experimental API.", followed by the feature gate and tracking issue number. Partial stability is shown inline (`1.0.0 (const: unstable)`). — [std::vec::Vec](https://doc.rust-lang.org/std/vec/struct.Vec.html) (fetched)
- Go deprecation is a fixed syntax: "Paragraphs starting with `Deprecated:` are treated as deprecation notices. Some tools will warn when deprecated identifiers are used. pkg.go.dev will hide their docs by default." The notice says what to use instead. — [Go Doc Comments](https://go.dev/doc/comment) (fetched)
- Django marks version facts with `versionadded` and `versionchanged` blocks that are "self-contained" so they can be removed later "without having to reflow, reindent, or edit the surrounding text", placed "at the bottom of a section, not the top", and it tells writers to "avoid referring to a specific version of Django outside a `versionadded` or `versionchanged` block." — [Django: Writing documentation](https://docs.djangoproject.com/en/stable/internals/contributing/writing-documentation/) (fetched)
- Redis records `since` per command and per argument. — [Redis SET](https://redis.io/docs/latest/commands/set/) (fetched)
- Man pages: HISTORY records the versions where an interface appeared or changed; STANDARDS records conformance; new flags are introduced inline as "(since Linux X.Y)". — [man-pages(7)](https://man7.org/linux/man-pages/man7/man-pages.7.html) (fetched)
- Heroku states an output stability rule for the CLI as a whole (additions are fine, changes to existing stdout after general availability are not). — [Heroku CLI Style Guide](https://devcenter.heroku.com/articles/cli-style-guide) (fetched)
- SQLite's `sqlite3_open` page carries no stable or experimental label but flags reserved space: "Future versions of SQLite might make use of additional special filenames", and surplus flag bits may not be carried into future versions. — [SQLite: Opening A New Database Connection](https://sqlite.org/c3ref/open.html) (fetched)
- Rust release notes must document all significant changes and clearly identify breaking changes (C-RELNOTES). — [Rust API Guidelines: Documentation](https://rust-lang.github.io/api-guidelines/documentation.html) (fetched)

**Scope: keeping reference pages to reference**
- Django splits its docs into four kinds. Tutorials "take the reader by the hand through a series of steps to create something." Topic guides "aim to explain a concept or subject at a fairly high level" and should "Link to reference material rather than repeat it." Reference guides "contain technical references for APIs", and "Reference guides aren't the place for general explanation." How-to guides "are recipes" and "should always be result-oriented rather than focused on internal details". — [Django: Writing documentation](https://docs.djangoproject.com/en/stable/internals/contributing/writing-documentation/) (fetched)
- Diátaxis on reference: "*Neutral description* is the key imperative of technical reference." "Reference material is useful when it is consistent." "the structure of the documentation should mirror the structure of the product". Readers "consult" reference rather than read it. Reference "should not attempt to show how to perform tasks" and should link out to how-to guides, explanation and tutorials. Examples are welcome as illustration. — [Diátaxis: Reference](https://diataxis.fr/reference/) (fetched)
- Diátaxis's analogy is the food label: a reader wants facts, not "opinions, speculation, instructions or interpretation". — [Diátaxis: Reference](https://diataxis.fr/reference/) (fetched)
- Django's style rule against minimising words: avoid "'easily', 'simply', 'just', 'merely', 'straightforward', and so on." — [Django: Writing documentation](https://docs.djangoproject.com/en/stable/internals/contributing/writing-documentation/) (fetched)
- The same separation appears at small scale: Redis keeps "Patterns" after the reference facts; gh exposes concept pages as separate help topics; git's top-level help points to `git help tutorial`, `everyday`, `revisions` and `workflows`; tldr links out for the full reference. — [Redis SET](https://redis.io/docs/latest/commands/set/) (fetched); local runs of gh and git; [tldr style guide](https://github.com/tldr-pages/tldr/blob/main/contributing-guides/style-guide.md) (fetched)

### Inferences
- A compact contract template can be assembled from the slots these ecosystems share: one-sentence purpose; signature or syntax; what is returned or printed; each failure condition and its signal (error value, exit code, panic); defaults and special cases; caller obligations; version introduced and stability status; what to use instead if deprecated.
- Fixed slots are what allow few words. A reader who knows that Panics, EXIT STATUS or "Return information" is always in the same place does not need connecting prose, and an absent section is itself information (`from_raw_parts` has Safety but no Panics).
- Exhaustive phrasing is a recurring device for scope: "The only possible returned error is...", Redis's "one of the following", gh's caveat that other exit codes may exist. Each tells the reader where the contract ends.
- Stability information is most compact when it is a label generated from metadata (Rust's version badge, Redis's `since`, Go's `Deprecated:` paragraph that tools act on) and least compact when it is prose.
- None of these exemplars explains design rationale or history on the reference page. Rationale is routed to topic guides (Django), Background (Standard Readme) or separate concept pages.

### Gaps
- The Diátaxis page does not name Django; the link between them here is that Django's four categories match the four Diátaxis kinds. Django's own page was read; a statement from the Diátaxis author about Django's role was not sourced.
- Tailwind and htmx documentation were not read. kubectl reference pages were not read.
- SQLite's separate statements about long-term interface stability were not fetched; only the one function page was read.
- No source was found that measures whether fixed contract sections reduce misuse or support load.

## What is credible criticism of these exemplars (for example git's man pages, Kubernetes docs sprawl)?

### Takeaway
The strongest criticism is of reference pages that are complete but assume vocabulary the reader lacks (git) or are hard to navigate once long (man pages generally). Short formats draw the opposite criticism only by implication: they are deliberately incomplete. Evidence on Kubernetes is thin and old.

### Cited Findings
- git's documentation used core terms without defining them: it "uses the terms 'object', 'reference', or 'index' in its documentation a lot" without explaining them or how they relate to "commit" and "branch". — [Julia Evans, A data model for Git, Jan 2026](https://jvns.ca/blog/2026/01/08/a-data-model-for-git/) (fetched)
- About 80 test readers commented on drafts; most had used git for at least 5 to 10 years, and they still flagged unfamiliar terms ("pathspec", "reference"), confusing sentences and internal inconsistencies. — [A data model for Git](https://jvns.ca/blog/2026/01/08/a-data-model-for-git/) (fetched)
- Her method point: expert users are poor judges of whether an explanation works for non-experts, so she gathered reader feedback instead of debating wording. — [A data model for Git](https://jvns.ca/blog/2026/01/08/a-data-model-for-git/) (fetched)
- The remedy accepted upstream was additive and small: a new roughly 1,600-word data model document, rewritten introductions for `git add`, `git checkout`, `git push` and `git pull`, a new definition of "upstream branch", and a rewritten description of a push refspec. — [A data model for Git](https://jvns.ca/blog/2026/01/08/a-data-model-for-git/) (fetched)
- git's own help shows the problem at small scale: `git commit -h` opens with an eight-line synopsis of bracketed option combinations before any description. — local run, git 2.43.0; tool home [git-commit](https://git-scm.com/docs/git-commit)
- Man pages in general: flag-soup synopses, no visible section list in a terminal, and "After a certain level of complexity a man page gets really hard to navigate." — [Notes on clarifying man pages](https://jvns.ca/blog/2026/02/18/man-pages/) (fetched)
- GNU coreutils man pages have no examples, and GNU directs readers to info manuals instead, stating "the man pages are no longer being maintained"; Evans reports never having met a user of the standalone `info` reader. — [Notes on clarifying man pages](https://jvns.ca/blog/2026/02/18/man-pages/) (fetched)
- The man-pages convention itself places EXAMPLES near the end, after BUGS, and requires example programs to be in C. — [man-pages(7)](https://man7.org/linux/man-pages/man7/man-pages.7.html) (fetched)
- tldr's criticism of man pages is that the first thing shown can be the least useful (`tar -b blocksize`). — [tldr-pages README](https://github.com/tldr-pages/tldr/blob/main/README.md) (fetched)
- gh's command help can run long before reaching usage: `gh pr create --help` has about 30 lines of prose ahead of USAGE and FLAGS, and its EXAMPLES are the last section. — local run, gh 2.89.0; tool home [GitHub CLI manual](https://cli.github.com/manual/)
- Redis's lock pattern on the `SET` page is marked by the page itself as discouraged, which shows usage advice ageing inside a reference page. — [Redis SET](https://redis.io/docs/latest/commands/set/) (fetched)
- Kubernetes: a 2019 SIG Docs end-user survey reported 69.70% of respondents look at the Kubernetes documentation first, with a quoted respondent comment "I've never understood how to navigate or interpret the reference section", and requests for more in-depth examples and walkthroughs. — [Kubernetes Documentation End User Survey, Oct 2019](https://kubernetes.io/blog/2019/10/29/kubernetes-documentation-end-user-survey/) (search summary only; page not fetched; about seven years old)
- Jeff Geerling wrote in 2018 that the Kubernetes docs had "a very long way to go" before being user-friendly. — [Kubernetes' Complexity, 2018](https://www.jeffgeerling.com/blog/2018/kubernetes-complexity/) (search summary only; page not fetched; older source)

### Inferences
- The git case is the most useful for an audit of documentation written by and for insiders: the pages were accurate and complete, long-time users still could not follow them, and the fix was to define terms and rewrite introductions, not to shorten or restructure the reference.
- Completeness and approachability fail in different places. Man pages and Kubernetes fail on finding and vocabulary. tldr and short READMEs succeed by leaving things out, and depend on a link to a full reference existing.
- Tested examples (Go, Rust) cannot go stale, but prose advice can (Redis's lock pattern). Advice that is opinion ages faster than contract facts, which supports keeping the two apart.
- Even the exemplars break the guidelines that cite them (examples last in gh, no examples in git's top-level help). The guidelines describe a direction, not a standard anyone fully meets.

### Gaps
- The Kubernetes findings rest on search summaries of a 2019 survey and a 2018 blog post. No recent, primary evidence on Kubernetes docs sprawl was read, so the common claim that the docs are sprawling is not well supported here.
- No credible published criticism was found, in the time available, of Go doc comments, rustdoc, Redis command pages, Django's four-way split or Diátaxis. Known lines of argument (for example that Diátaxis is too rigid, or that auto-generated API reference substitutes for explanation) are not sourced and should not be reported as findings.
- No criticism of clig.dev or Standard Readme was sourced.
- Docker and cargo documentation criticism was not researched.
