# Exemplary HTTP/web API and SDK reference documentation: what the pages actually do

Research date: 2026-12-28. Pages marked "read directly" were fetched on that date and described from the returned text.

Reading caveat that applies throughout: pages were fetched as text, not viewed in a browser. Visual layout (columns, sticky panes, tabs, hover effects) could not be observed. Stripe served the fetcher a Markdown variant of its pages, so the order of blocks on Stripe pages below is the order in that variant, which may differ from the rendered browser page.

## Which API docs do practitioners and surveys most often cite as the best, and what evidence backs the reputation?

### Takeaway
Stripe is the exemplar with the most published evidence behind it (its own tooling post, interviews with its docs managers), followed by Twilio, which has published its platform and structure decisions. The reputations rest on practitioner write-ups and company self-reports. I found no survey that ranks named API doc sets, so "best" is a reputation claim, not a measured one.

### Cited Findings
- Surveys measure what developers want from docs, not which vendor is best. Postman's 2025 State of the API (over 5,700 respondents) reports 55% struggle with inconsistent documentation and 34% cannot find existing APIs. It lists "Inconsistent, outdated, or missing documentation" first among common collaboration failures. — [Postman 2025](https://www.postman.com/state-of-api/2025/)
- Earlier Postman editions put lack of documentation as the top obstacle to consuming APIs: 54.3% (2020), 55% (2021), 55% (2022), 52% (2023). The 2024 edition asked differently: 39% named inconsistent docs the biggest roadblock. These figures come from search-result summaries of the Postman pages, not from pages I read in full. — [Postman 2020](https://postman.com/state-of-api/2020/executing-on-apis), [Postman 2022](https://www.postman.com/state-of-api/2022/executing-on-apis/), [Postman 2023](https://postman.com/state-of-api/executing-on-apis), [Postman 2024 release](https://businesswire.com/news/home/20241015081863/en/Postman%E2%80%99s-2024-State-of-the-API-Report-Finds-API-First-Approach-Yields-Tangible-Results)
- SmartBear's 2020 State of API (3,500+ respondents, 52 questions), as summarised by Tom Johnson: "Accurate and detailed documentation" rose to the 2nd most important API characteristic, chosen by 63% in 2020 against 25% in 2016. For API consumers, ease of use and accurate documentation were the top choices. Older source (2020). — [I'd Rather Be Writing review](https://idratherbewriting.com/blog/smartBear-2020-state-of-api-docs-review/)
- Same survey, most-wanted documentation elements: Examples 70% (top for the second year running), Status and errors 51%, Authentication 50%, Error messages 49%. — [I'd Rather Be Writing review](https://idratherbewriting.com/blog/smartBear-2020-state-of-api-docs-review/)
- Same survey, self-assessment by producers: 43% rated their docs poor and needing improvement, 52% good to average, 5% very good. 64% cited limited time as the biggest obstacle to up-to-date docs, and 47% said their docs were out of sync with the implementation. — [I'd Rather Be Writing review](https://idratherbewriting.com/blog/smartBear-2020-state-of-api-docs-review/)
- Stripe evidence, primary: Stripe's Head of Docs Ryan Paul described building Markdoc because product docs needed interactivity and per-user tailoring (test API keys in code samples, collapsible sections, content varying by location or features used). Published 2022-09-13. — [Stripe: Markdoc](https://stripe.dev/blog/markdoc)
- Stripe evidence, secondary: a Mintlify post (2023-11-10) credits Stripe's docs to language-switchable code samples, pages that change with onboarding state, and the reader's own test keys inserted into samples. It quotes Ryan Paul: "Our product docs are designed to feel like an application rather than a traditional user manual." Mintlify sells docs tooling, so it has a stake. — [Mintlify](https://www.mintlify.com/blog/stripe-docs)
- Twilio evidence, primary: before its 2024 platform migration Twilio's docs held more than 5,000 pages and nearly 20,000 code samples across nine languages. The post claims Twilio pioneered generating API reference pages from specifications. Published 2024-07-08. — [Twilio: A New Era](https://www.twilio.com/en-us/blog/developers/new-era-for-twilio-documentation)
- Academic evidence on what matters: a two-survey study of 323 IBM software professionals found "the most pressing problems were related to content, as opposed to presentation." Older source (IEEE Software, July/August 2015). — [Uddin and Robillard, How API Documentation Fails](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)

### Inferences
- The strongest measured signal is consistent across a decade of surveys: developers want examples first, then errors and authentication, and their main complaint is docs that are missing, inconsistent or out of sync. Layout is not what they report.
- The "Stripe is the best" claim is mostly circular: practitioner posts cite each other and Stripe's own statements. The defensible version is "Stripe is the most-cited exemplar and has published the most about how it works."
- The requester's working hypothesis (quick to understand, clear purpose, little reading) is partly supported and partly not. The IBM study ranks bloat lowest in severity. Accuracy, completeness and unambiguity rank highest. Brevity looks like a means to clarity, not the main driver.

### Gaps
- No developer survey found that ranks specific vendors' API docs. Stack Overflow's survey was not checked.
- No adoption or conversion data found that ties any company's docs quality to business outcomes. The Mintlify post asserts a link without numbers.
- The 2020 to 2024 Postman figures and the SmartBear figures should be confirmed against the original reports before being quoted.

## What concrete page-level patterns recur across them?

### Takeaway
Across Stripe, Slack, GitHub, Twilio, Plaid, Cloudflare and Tailwind, a reference entry has the same skeleton: a one-sentence statement of what the thing does, the literal call (method and path), a copyable request, a full sample response, a typed parameter list, and the errors. The one-sentence purpose line and the full response example are the most consistent elements.

### Cited Findings

Stripe, "Create a charge" (read directly, Markdown variant):
- Order of blocks as served: title, a deprecation notice pointing to the replacement API, a curl request, the full JSON response, the parameter list, then "Returns". — [Stripe API: Create a charge](https://docs.stripe.com/api/charges/create)
- The curl sample is seven lines and uses realistic values (`amount=1099`, `currency=usd`, `source=tok_visa`) and a pinned version header (`Stripe-Version: 2026-12-16.endive`). — [Stripe API: Create a charge](https://docs.stripe.com/api/charges/create)
- Each parameter is one line of name, type and required/optional, followed by one to four sentences. Example of a short one: `customer` (string, optional), "The ID of an existing customer that will be charged in this request." — [Stripe API: Create a charge](https://docs.stripe.com/api/charges/create)
- Parameter descriptions state units, defaults and limits inline: "Defaults to `true`", "The maximum length is 22 characters", "100 cents to charge $1.00". — [Stripe API: Create a charge](https://docs.stripe.com/api/charges/create)
- Nested objects (`radar_options`, `shipping`, `transfer_data`) are collapsed by default and expanded by link. — [Stripe API: Create a charge](https://docs.stripe.com/api/charges/create)
- "Returns" is three sentences and names the most common failure: "A common source of error is an invalid or expired card, or a valid card with insufficient available balance." — [Stripe API: Create a charge](https://docs.stripe.com/api/charges/create)
- Stripe's pages now open with a block for agents and terminals: "Read this page in your terminal" via `stripe docs`, plus a pointer to agent skills. Pages are also served as `.md`. — [Stripe API: Create a charge](https://docs.stripe.com/api/charges/create)

Stripe, "Errors" (read directly):
- One page covers errors for the whole API. A three-bullet intro explains 2xx, 4xx and 5xx. A ten-row status table follows, each row a single sentence, such as "401 | Unauthorized | No valid API key provided." — [Stripe API: Errors](https://docs.stripe.com/api/errors)
- Four error types are defined in one or two sentences each, and the error object's attributes are listed in the same format as any other object. The object includes `doc_url` ("A URL to more information about the error code reported") and `request_log_url`, so the error response itself links back to docs. — [Stripe API: Errors](https://docs.stripe.com/api/errors)

Slack, `chat.postMessage` (read directly):
- First screen is a facts block: method URL, the call name in each SDK, required scopes, content types and rate limit. The description is one sentence: "Sends a message to a channel." — [Slack: chat.postMessage](https://docs.slack.dev/reference/methods/chat.postMessage)
- Arguments are split into Required (2) and Optional (18), each with type, description and example. — [Slack: chat.postMessage](https://docs.slack.dev/reference/methods/chat.postMessage)
- The page shows both a success and an error response example, then a two-column errors table (code, description) of roughly 70 entries, plus a warnings subsection. — [Slack: chat.postMessage](https://docs.slack.dev/reference/methods/chat.postMessage)

GitHub REST, "Create an issue" (read directly; text rendering only):
- Order: heading, method and path, a description of about three sentences, media types, parameters grouped as headers, path and query, then body, a list of HTTP status codes (201, 400, 403, 404, 410, 422, 503), a curl example, and the response schema. — [GitHub REST: Issues](https://docs.github.com/en/rest/issues/issues?apiVersion=2022-11-28)
- Permission requirements sit inline with the parameter they govern: "Only users with push access can set the milestone for new issues." — [GitHub REST: Issues](https://docs.github.com/en/rest/issues/issues?apiVersion=2022-11-28)
- The response schema is long and deeply nested (the embedded Repository object alone has roughly 100 fields). — [GitHub REST: Issues](https://docs.github.com/en/rest/issues/issues?apiVersion=2022-11-28)

Twilio, Message resource (read directly; first 100,000 of 159,651 characters):
- The page is organised by resource, not by endpoint. It opens "A Message resource represents an inbound or outbound message.", then a properties table, a table defining every status value, and then each action (create, fetch, list, update, delete). — [Twilio: Message resource](https://www.twilio.com/docs/messaging/api/message-resource)
- Each action has parameters, a code sample in nine tabs (Node, Python, C#, Java, Go, PHP, Ruby, Twilio CLI, curl) and a sample JSON output. Create has extra named variants (SMS, RCS, WhatsApp, Messaging Service). — [Twilio: Message resource](https://www.twilio.com/docs/messaging/api/message-resource)
- Warnings appear at the point of use: a trial-mode notice and a rate-limit notice sit inside the Create section. — [Twilio: Message resource](https://www.twilio.com/docs/messaging/api/message-resource)

Plaid, Transactions (read directly; first 100,000 of 244,539 characters):
- Opens with a one-line summary, "Retrieve and refresh up to 24 months of historical transaction data", a link to the conceptual Transactions docs, then summary tables of endpoints, related endpoints and webhooks before any detail. — [Plaid API: Transactions](https://plaid.com/docs/api/products/transactions/)
- Each endpoint has a description, request fields, code samples (Node, curl, Ruby, Java, Python, Go), response fields and a response example. The description of a superseded endpoint opens by steering to its replacement: "All new implementations are encouraged to use" `/transactions/sync`. — [Plaid API: Transactions](https://plaid.com/docs/api/products/transactions/)

Cloudflare, "Create DNS Record" (read directly; first 100,000 of 115,532 characters):
- Order: title with a "Generally Available" label, method and path with full URL, a one-sentence description ("Create a new DNS record for a zone."), authorization schemes with the exact permission needed (DNS Write), parameters, returns, examples in six forms (cf CLI, curl, TypeScript, Python, Go, Terraform), then a success and an error response example. — [Cloudflare API: Create DNS Record](https://developers.cloudflare.com/api/resources/dns/subresources/records/methods/create/)

Tailwind CSS, `padding` (read directly; a non-HTTP reference used as a comparison):
- Order: title, one-line description ("Utilities for controlling an element's padding."), a two-column quick reference table mapping each class to the CSS it produces, then seven named examples. — [Tailwind: padding](https://tailwindcss.com/docs/padding)
- Prose per example is one to three sentences. Most examples pair a rendered preview with the code. — [Tailwind: padding](https://tailwindcss.com/docs/padding)

### Inferences
- The recurring skeleton, in the order most pages use: (1) one sentence saying what it does, (2) the literal call, (3) who may call it (scopes or permissions), (4) parameters with required separated from optional, (5) a copyable request with realistic values, (6) a complete sample response, (7) the errors.
- Status and replacement notices come before anything else. Stripe and Plaid both put "this is deprecated, use X" at the very top of the entry.
- The exemplars differ on one real design choice. Stripe documents errors once for the whole API. Slack and GitHub list errors per method. Slack's 70-row table suggests per-method lists grow without limit.
- Every exemplar shows a full response, not a schema alone. That matches the survey finding that examples are the most-wanted element.
- Required versus optional is the first cut readers get on parameters. Slack makes it two separate lists (2 against 18), which shows the minimum viable call at a glance.

### Gaps
- The three-column layout (navigation, prose, code) commonly attributed to Stripe was not observable in text fetches, and none of the sources I read describe it. Treat it as unverified here.
- The GitHub fetch showed a single curl example and no dedicated fine-grained-token permissions block. The rendered page may include tabs and blocks the text extraction dropped. Do not treat their absence as confirmed.
- Twilio's Update and Delete sections and the later Plaid endpoints fell outside the portion read.
- Search behaviour, sidebar structure and in-page navigation were not inspected on any site.

## How do they keep reference entries short, and where do they put the longer conceptual material?

### Takeaway
Each entry is short, but the page is not: single reference pages run to 115,000 to 245,000 characters. Brevity comes from a fixed template per entry, collapsed nested detail, and linking out to separate guide pages for anything that explains why or how.

### Cited Findings
- Stripe links conceptual material from inside a parameter description instead of explaining it there: "For more information, see the application fees documentation", "See the Connect documentation for details." — [Stripe API: Create a charge](https://docs.stripe.com/api/charges/create)
- Stripe collapses nested parameters, fields and event types by default on reference pages. — [Stripe API: Create a charge](https://docs.stripe.com/api/charges/create)
- Stripe's upgrade page is a guide, not reference, and is long: per-language version pinning for eight SDKs, then a multi-phase webhook migration with code. It links to a separate changelog for the record of changes: "Check the Developer Changelog for the complete record of changes to Stripe's API." — [Stripe: Upgrade your integration](https://docs.stripe.com/upgrades)
- Plaid's reference page links at the top to the conceptual Transactions documentation and to a separate migration guide. — [Plaid API: Transactions](https://plaid.com/docs/api/products/transactions/)
- Twilio's reference page opens with a callout linking to quickstarts and a tutorial. — [Twilio: Message resource](https://www.twilio.com/docs/messaging/api/message-resource)
- Twilio's 2026 restructuring gives every product the same three-part sidebar: Quickstarts ("a working sample running in about five minutes"), Guides (conceptual overviews and how-tos), and Reference (API parameters, SDK specs). Published 2026-11-23. — [Twilio: A New Shape](https://www.twilio.com/en-us/blog/developers/new-shape-twilio-docs)
- The stated reason: Voice docs spanned over 300 pages, readers were "guessing which branch of nested page trees held the relevant answer", and each product organised its sidebar differently. Guides are now offered by use case and by feature, and landing pages carry a short summary of each linked guide. — [Twilio: A New Shape](https://www.twilio.com/en-us/blog/developers/new-shape-twilio-docs)
- GitHub's content model separates conceptual, referential, procedural and troubleshooting content. It sets length rules: "Intros should be one sentence long and general or high-level enough to scale with future product changes." Category titles must be 67 characters or shorter. — [GitHub Docs: content model](https://docs.github.com/en/contributing/style-guide-and-content-model/about-the-content-model)
- GitHub's model also caps grouping size: categories should be split past ten articles, and map topics past eight may need splitting. — [GitHub Docs: content model](https://docs.github.com/en/contributing/style-guide-and-content-model/about-the-content-model)
- Not every exemplar keeps concept out of reference. Slack's `chat.postMessage` has a "Usage info" section that is the longest on the page (formatting, threads, channel types, rate limiting). Plaid's `/transactions/sync` description is long and covers cursors, pagination and update timing. — [Slack: chat.postMessage](https://docs.slack.dev/reference/methods/chat.postMessage); [Plaid API: Transactions](https://plaid.com/docs/api/products/transactions/)
- Tailwind keeps prose to one to three sentences per section and lets the class-to-CSS table and the examples carry the explanation. — [Tailwind: padding](https://tailwindcss.com/docs/padding)

### Inferences
- "Short" in these doc sets means short per unit and predictable in shape, so a reader can skip to the block they need. It does not mean short pages.
- The split is by reader question. Reference answers "what exactly does this take and return". Guides answer "how do I do X". Quickstarts answer "does it work for me in five minutes". Twilio and GitHub have each written this split down as a rule.
- Where usage rules are tightly bound to one method (Slack's text and blocks interaction, Plaid's cursor behaviour), the exemplars keep them on the reference page. The rule seems to be: explanation that applies to one entry stays with it, explanation that spans entries moves out.
- Written length limits (GitHub's one-sentence intros, character caps on titles) are a mechanism for brevity that does not depend on each author's judgment.

### Gaps
- No source states a word or sentence limit for a Stripe or Twilio reference description. The one-to-four-sentence range is my observation from one Stripe page.
- I did not read Stripe's or Twilio's published style guides, so their own rules on length are not captured.
- No evidence found on whether readers prefer one long page per resource or one page per endpoint.

## What have these companies published about how they write and maintain docs?

### Takeaway
Stripe and Twilio have both published that they treat docs as a built, tested product: content in a constrained markup, validated in CI, reviewed like code. Stripe's writing culture is documented mainly through interviews with its former docs manager. The often-repeated claims about career ladders and performance reviews trace to a single vendor blog post.

### Cited Findings
- Stripe's legacy docs platform was a Ruby app with ERB templates mixing HTML, Markdown, Ruby and helper functions. As docs grew to hundreds of pages, "Content authoring effectively became software development." — [Stripe: Markdoc](https://stripe.dev/blog/markdoc)
- Markdoc extends Markdown with custom tags (callouts, conditional content, includes, variables, tabs, collapsible sections) and deliberately omits loops and variable assignment to keep content stateless. — [Stripe: Markdoc](https://stripe.dev/blog/markdoc)
- Stripe parses docs into a syntax tree, which allows static analysis, link checking and automated refactoring. Validation runs in CI at build time, and an internal VS Code extension shows errors as writers type. — [Stripe: Markdoc](https://stripe.dev/blog/markdoc)
- Stripe's docs team publishes sample documents (the life of a charge, sample READMEs, runbooks, FAQs) in preference to fill-in templates. Dave Nunez, then Documentation Manager: "We create docs that offer some of the basics, so engineers aren't forced to stare at a blank page." Older source (2020-09-02). — [Slab: How Stripe Built a Writing Culture](https://slab.com/blog/stripe-writing-culture)
- Stripe standardises selectively: only high-leverage documents, such as those read by three or more teams, follow a set format or get dedicated review. — [Slab](https://slab.com/blog/stripe-writing-culture)
- Stripe offers writing and documentation classes in onboarding and writing office hours. Readability guidance is short paragraphs, subheads, bulleted lists and frequent editing. — [Slab](https://slab.com/blog/stripe-writing-culture)
- Claim that each Stripe engineering level carries a documentation expectation and that managers assess documentation in performance reviews, with some naming a "doc star of the week". The only source I read that states this is Mintlify's 2023 post. The Slab interview with the same manager does not mention it. — [Mintlify](https://www.mintlify.com/blog/stripe-docs); not corroborated by [Slab](https://slab.com/blog/stripe-writing-culture)
- Every change to Stripe's API "must pass a strict review process, which goes way beyond a 'normal' code review." Stripe's API review guidelines emphasise archiving design decisions. The detail is behind a paywall. Published 2024-01-23. — [Pragmatic Engineer: Stripe part 2](https://newsletter.pragmaticengineer.com/p/stripe-part-2)
- Stripe's internal docs system, Trailhead, is modelled on the structure of its external docs. — [Pragmatic Engineer: Stripe part 2](https://newsletter.pragmaticengineer.com/p/stripe-part-2)
- Twilio's Developer Education team adopted docs-as-code so that "documentation can be tested, modified at build time, and reviewed before release." Content is MDX, authors collaborate through GitHub pull requests, and each pull request gets a preview deployment with commenting. — [Twilio: A New Era](https://www.twilio.com/en-us/blog/developers/new-era-for-twilio-documentation)
- Twilio's migration shipped section by section over roughly ten months, finishing in May 2024. Reported results: Lighthouse performance 59 to 100 and accessibility 76 to 94. — [Twilio: A New Era](https://www.twilio.com/en-us/blog/developers/new-era-for-twilio-documentation)
- Twilio moved to OpenAPI as the source for reference and built a new code sample generation tool alongside an audit of existing samples. — [Twilio: A New Era](https://www.twilio.com/en-us/blog/developers/new-era-for-twilio-documentation)
- GitHub publishes its content model and style guide as part of its public docs, stating the model exists to "ensure that our content consistently, clearly, and comprehensively communicates the information that people need." — [GitHub Docs: content model](https://docs.github.com/en/contributing/style-guide-and-content-model/about-the-content-model)
- Stripe versions the API by dated release, recommends pinning the version per request or per SDK, and keeps a filterable changelog of breaking changes. — [Stripe: Upgrade your integration](https://docs.stripe.com/upgrades)

### Inferences
- The common mechanism is generation plus constraint: reference is generated from a spec (Twilio, and by the look of its schema notation Cloudflare), and hand-written content lives in a markup limited enough to lint. Staleness is attacked with tooling, not discipline.
- Stripe's "show a good sample document" approach is a reusable idea for any project: one exemplary page per document type does more than a template.
- Cloudflare's page looks generated from OpenAPI by an SDK generator (schema notation such as "{9 properties}", idiomatic SDK calls in each language). This is my inference from the page's structure. The page does not name its generator.

### Gaps
- I found no primary Stripe source saying docs are part of a feature's definition of done. The Pragmatic Engineer section on API review is paywalled.
- The career-ladder claim needs a primary source before it is repeated as fact.
- Sources conflict on who "tries to publish more than one internal blog piece per month": the Pragmatic Engineer article attributes it to CTO David Singleton, while a search summary attributed it to Dave Nunez. I read the former directly.
- Nothing found from Slack, Plaid or Cloudflare docs teams on their process. Kat King's 2018 Write the Docs talk on Twilio's principles was located but not read.

## What are the documented failure modes of API docs?

### Takeaway
The best evidence (IBM, 2015) says docs fail on content: incomplete, ambiguous and incorrect documentation are the most severe problems, and six content problems were bad enough to make developers pick another API. Verbosity was the least severe. The exemplars themselves draw criticism for product sprawl and for making hard things look simple.

### Cited Findings
- Study design: two surveys at IBM, 69 respondents then 254 (323 total). The first collected 179 examples of good or bad documentation across 72 APIs. The second rated frequency and severity. Older source (2015). — [Uddin and Robillard](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- Ten problems, with example counts from the first survey. Content: incompleteness 20, ambiguity 16, unexplained examples 10, obsoleteness 6, inconsistency 5, incorrectness 4. Presentation: bloat 12, fragmentation 5, excess structural information 4, tangled information 4. — [Uddin and Robillard](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- "The three severest problems were ambiguity, incompleteness, and incorrectness of content." Six problems were rated a blocker at least once: incompleteness, ambiguity, obsoleteness, incorrectness, inconsistency and unexplained examples. — [Uddin and Robillard](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- Incorrect content was seen rarely but judged severe when seen. Bloat sits lowest on the severity axis of the paper's chart. Nobody chose tangled information or excess structural information as a top priority. — [Uddin and Robillard](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- On generated-only docs, a respondent: "I have had to deal with lots of auto-generated documentation, with no documentation at all for many classes or methods." — [Uddin and Robillard](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- On fragmentation, a respondent: "you have to have 10s of clicks through links to find the information you need". Another objected to a function's description and its usage configuration being split across two documents. — [Uddin and Robillard](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- On examples: the paper cites Nasehi et al. that "explanations accompanying an example are as important as the examples themselves." — [Uddin and Robillard](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- The authors' explanation for why content problems persist: "Completing, clarifying, and correcting documentation require deep, authoritative knowledge of the API's implementation." — [Uddin and Robillard](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- Out-of-sync docs are common by producers' own account: 47% in SmartBear 2020 said their docs were out of sync with the implementation. — [I'd Rather Be Writing review](https://idratherbewriting.com/blog/smartBear-2020-state-of-api-docs-review/)
- A practitioner checklist of failure modes, written as satire by a product manager who has built API docs tooling (2023-02-14): bare generated output never improved, unexplained jargon and acronyms, no examples or outdated ones, undocumented errors, rate limits and authentication, stale response schemas, inconsistent terms for one concept, no version information, dead links, and no feedback channel. Opinion piece. — [den.dev](https://den.dev/blog/horrible-api-documentation/)
- Counter-example, AWS: complaints are anecdotal. Developers describe being unable to find a practical example without a search engine and call the generated reference verbose. AWS's own 2025 update acknowledged feedback that its navigation features "can also be distracting when trying to read a long guide." From search summaries, not pages read in full. — [AWS documentation update](https://aws.amazon.com/blogs/aws-insights/aws-documentation-update-progress-challenges-and-whats-next-for-2025/); [thread on improving AWS docs](https://threadreaderapp.com/thread/1329833948147458049.html)
- Criticism of Stripe is mostly about product sprawl, not page quality. Users say overlapping named products make choosing the first hurdle, and that the difference between Checkout, Elements and Payment Intents is not obvious until you have chosen wrong once. A DEV post argues the docs make subscription billing look simpler than it is in production. Anecdotal, from search summaries. — [Indie Hackers](https://www.indiehackers.com/post/alternatives-to-stripe-5ddf2965d8); [Product Hunt reviews](https://www.producthunt.com/products/stripe?page=3); [DEV Community](https://dev.to/order_and_chaos_work/what-stripe-wont-tell-you-about-subscription-billing-1j9g)
- Exemplars are not immune to length: Twilio said its own Voice docs had grown past 300 pages where key capabilities "could be missed", and its old platform carried content debt from features added and never removed. — [Twilio: A New Shape](https://www.twilio.com/en-us/blog/developers/new-shape-twilio-docs); [Twilio: A New Era](https://www.twilio.com/en-us/blog/developers/new-era-for-twilio-documentation)
- Tom Johnson's critique of the SmartBear report: it treats OpenAPI-generated output as the main documentation process, and the list of everything good docs need (examples, errors, getting started, tutorials, changelogs, glossaries) "feels daunting". — [I'd Rather Be Writing review](https://idratherbewriting.com/blog/smartBear-2020-state-of-api-docs-review/)

### Inferences
- Ranked by evidence, the failure modes are: (1) missing or incomplete, (2) ambiguous, (3) wrong or out of date, (4) examples without explanation, (5) scattered across too many pages, (6) too long. Jargon is named in practitioner writing but was not measured in the studies I read.
- Two of the measured failures pull against each other. Cutting text risks incompleteness and ambiguity, the two worst problems. Splitting content into many small pages risks fragmentation. The exemplars handle this with a fixed entry template and collapsed detail, so nothing is removed, only folded away.
- Generated reference is necessary but not sufficient. Twilio and Cloudflare generate from a spec and still add hand-written descriptions, notes and warnings at the point of use. The failure is generating and stopping.
- The exemplars' weak point is the layer above reference: deciding which product or object to use. Good endpoint pages do not fix an unclear map of the whole.
- For docs read by both operators and agents, Stripe's direction is notable: the same page is served as Markdown and through a CLI, and nested detail is addressable by query string. The human page and the machine page are one source.

### Gaps
- The IBM study is from 2015, drew on one employer, and covered mostly Java and JavaScript library APIs, not HTTP APIs. I found no comparable recent study of HTTP API docs.
- No measured evidence found on jargon or on writing "too technically" as a failure mode. It appears only in opinion pieces.
- AWS and Stripe criticism is anecdotal and came from search summaries. No systematic comparison of doc sets was found.
- No data found on how AI-generated docs (41% of Postman 2025 respondents use AI to generate API documentation, per [Postman 2025](https://www.postman.com/state-of-api/2025/)) affect accuracy or staleness.
