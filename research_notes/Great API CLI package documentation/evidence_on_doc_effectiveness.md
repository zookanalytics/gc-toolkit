# Evidence on what makes software documentation effective

Notes compiled 2026-12-28. Source access: the Uddin & Robillard, Robillard & DeLine, Meng et al. (2019), Aghajani et al. (2019), Aghajani thesis (2020) and DORA 2021 texts were read in full or in the relevant sections from the PDFs. Items marked "(search summary only)" were not read in the primary source and should be treated as lower confidence. Most primary studies are from 2003 to 2020; I found no later study that overturns them, and I did not find a large peer-reviewed study of documentation reading from 2024 to 2026.

Shorthand used below for the requester's hypothesis: H1 quick to understand, H2 clear in purpose, H3 does not require extensive reading, H4 avoids overly technical explanation or complexity.

## 1. What do empirical studies of developers find about how documentation is read, and what is missing or wrong in it?

### Takeaway
The strongest and most repeated finding is that documentation fails on content (missing, ambiguous, wrong or outdated information) far more than on presentation (length, layout). Readers split into those who jump straight to code examples and reference and those who read concepts first, so documentation has to serve both, and what developers say they read differs from what they are observed to read.

### Cited Findings

Uddin & Robillard, "How API Documentation Fails" (IEEE Software, 2015):
- Two surveys of 323 IBM software professionals in total: an exploratory survey (69 respondents of 698 invited, 9.9 percent) and a validation survey (254 respondents of 1,064 invited, 23.8 percent; 203 developers and 51 architects). — [Uddin & Robillard 2015](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- The exploratory survey yielded 10 problem types from 79 concrete examples of bad documentation. Content problems, by number of examples: incompleteness 20, ambiguity 16, unexplained examples 10, obsoleteness 6, inconsistency 5, incorrectness 4 (61 total). Presentation problems: bloat 12, fragmentation 5, excess structural information 4, tangled information 4 (25 total). — [Uddin & Robillard 2015](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- "The three severest problems were ambiguity, incompleteness, and incorrectness of content." Six problems were rated "Blocker" (the respondent abandoned the API for another) at least once: incompleteness, ambiguity, obsoleteness, incorrectness, inconsistency and unexplained examples. All six are content problems; no presentation problem was ever a blocker. — [Uddin & Robillard 2015](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- Ambiguity was observed "Frequently" by 26.5 percent of those with an opinion, and was ranked the top fix priority 51.9 percent of the time. Incorrect content was rare but rated severe or blocker when met. — [Uddin & Robillard 2015](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- "The respondents prioritized addressing five content-related problems over any presentation problem." No respondent chose "tangled information" or "excessive structural information" as a top problem. — [Uddin & Robillard 2015](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- Bloat was still the third most reported problem by example count (12 examples, 11 developers). The stated risk: with large chunks of text, "readers won't readily be able to determine whether the text provides the information they seek, especially when the title or header is general." One respondent: an introduction "so bloated" that it "gives neither an overview nor the purpose." — [Uddin & Robillard 2015](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- No statistically significant difference between the less and more experienced halves of respondents in how they experienced the problems. — [Uddin & Robillard 2015](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- The authors' explanation of why content problems persist: "Completing, clarifying, and correcting documentation require deep, authoritative knowledge of the API's implementation." — [Uddin & Robillard 2015](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)

Robillard, "What Makes APIs Hard to Learn?" (IEEE Software, 2009) and Robillard & DeLine, "A field study of API learning obstacles" (Empirical Software Engineering, 2011):
- Microsoft study of over 440 developers in three phases: exploratory survey (80 respondents, 8 percent response), 28 interviews, follow-up survey (334 respondents, 17.3 percent response). — [Robillard & DeLine 2011](https://www.cs.mcgill.ca/~martin/papers/ese2011.pdf)
- In the exploratory survey, obstacles related to learning resources (documentation, examples) were named by 50 of 80 respondents, more than API structure (36), developer background (17), technical environment (15) or process (13). In the follow-up survey, "documentation-related obstacles are perceived as the most severe by developers." — [Robillard & DeLine 2011](https://www.cs.mcgill.ca/~martin/papers/ese2011.pdf)
- Seven implications drawn from the interviews: (1) document design intent only as needed, where correct use is not self-evident, for advanced uses and for performance; (2) small examples that show a usage pattern across more than one call beat single-call examples; (3) examples should show best practice; (4) mapping scenarios to API elements is especially helpful and can compensate for a hard API structure; (5) document performance consequences, error handling and the abstract operation of large behaviors, to reduce source reading and trial and error; (6) "Navigating to a documentation page is an implicit query. Boilerplate member-level documentation will often not answer the query, and waste developer's time"; (7) some developers want "a coherent, linear presentation" especially for entry-point overviews, and "fragmented collections of hyperlinked articles can be overwhelming." — [Robillard & DeLine 2011](https://www.cs.mcgill.ca/~martin/papers/ese2011.pdf)
- "Focusing on completeness of member-level documentation can backfire", because it takes effort from conceptual documentation and because pages that only restate a method name waste the reader's visit. — [Robillard & DeLine 2011](https://www.cs.mcgill.ca/~martin/papers/ese2011.pdf)
- The 2009 article's authors frame its lessons as qualitative interpretation, not prevalence statistics (search summary only). — [Robillard 2009, dblp record](https://dblp.uni-trier.de/rec/journals/software/Robillard09.html)

Meng, Steinhardt & Schubert, "How Developers Use API Documentation: An Observation Study" (Communication Design Quarterly, 2019):
- Observation of 11 developers from three organizations solving tasks with an unfamiliar REST API, recorded with screencasts and eye tracking. The authors state the sample "is too small to warrant statistical" generalization. — [Meng et al. 2019](https://sigdoc.acm.org/cdq/how-developers-use-api-documentation-an-observation-study/)
- Participants used documentation about 49 percent of the test time (min 31, max 68 percent). The API reference was the most used category; the two example categories (Recipes and Samples) together were "head to head with the API reference" at about 21 percent of total time each. — [Meng et al. 2019](https://sigdoc.acm.org/cdq/how-developers-use-api-documentation-an-observation-study/)
- Use of the Concepts page split the group: five participants spent 0 to 5.6 percent of documentation time there, the other six 12.5 to 42.9 percent. The split did not track years of experience. — [Meng et al. 2019](https://sigdoc.acm.org/cdq/how-developers-use-api-documentation-an-observation-study/)
- Two strategies appeared, matching Clarke's personas. Opportunistic developers "wanted fast and direct access to information. They did not systematically read larger sections of the documentation", started from an example and modified it. Systematic developers read sections first and also started each task from a clean code example. — [Meng et al. 2019](https://sigdoc.acm.org/cdq/how-developers-use-api-documentation-an-observation-study/)
- Task speed tracked domain knowledge (e-commerce experience), not general programming experience. — [Meng et al. 2019](https://sigdoc.acm.org/cdq/how-developers-use-api-documentation-an-observation-study/)
- Observed barriers: inconsistent navigation, no search, a top-level split by content type that readers could not predict ("participants had no specific hypothesis whether the information they were looking for would be located in the Concepts, API reference, Samples section"), and examples with placeholders that could not be copied and run. — [Meng et al. 2019](https://sigdoc.acm.org/cdq/how-developers-use-api-documentation-an-observation-study/)
- Guidelines: organize by API functionality, not by information type; present concepts inside the tasks that need them, not in a separate concepts section; give transparent navigation and strong search (or put everything on one page); provide clean, working, complete examples; visually separate code from text and signal text-to-code links. — [Meng et al. 2019](https://sigdoc.acm.org/cdq/how-developers-use-api-documentation-an-observation-study/)
- Self-report caveat: in Lethbridge, Singer & Forward (2003) engineers claimed to spend about 40 percent of their time reading documentation, but only 3 percent of logged events involved documentation. — [Meng et al. 2019, citing Lethbridge et al. 2003](https://sigdoc.acm.org/cdq/how-developers-use-api-documentation-an-observation-study/)
- The same group's earlier interview and questionnaire study ("Application Programming Interface Documentation: What Do Software Developers Want?", Journal of Technical Writing and Communication, 2018) is the source of the "developers want examples and quick entry" findings the 2019 study confirms. I did not read it directly. — [Meng et al. 2018](https://journals.sagepub.com/doi/full/10.1177/0047281617721853)

Aghajani et al., "Software Documentation Issues Unveiled" (ICSE 2019):
- Manual analysis of 878 documentation-related artifacts (mailing lists, Stack Overflow, issues, pull requests) produced a taxonomy of 162 issue types. — [Aghajani et al. 2019](https://emadpres.github.io/pdfs/icse2019.pdf)
- Artifact counts by top-level category: information content, what is written (485); information content, how it is written (255); tools (134); process (81). — [Aghajani et al. 2019](https://emadpres.github.io/pdfs/icse2019.pdf)
- Within "what": completeness 268 (55 percent of content issues), up-to-dateness 190 (39 percent), correctness 72. Code examples were the documentation type most often hit by correctness issues (50 percent of labeled cases), then installation guides (20 percent). — [Aghajani et al. 2019](https://emadpres.github.io/pdfs/icse2019.pdf)
- Within "how": usability 138, readability 107. Half of usability issues (50 percent) were findability; information organization was 18 percent. — [Aghajani et al. 2019](https://emadpres.github.io/pdfs/icse2019.pdf)

Aghajani et al., "Software Documentation: The Practitioners' Perspective" (ICSE 2020), read through chapter 6 of Aghajani's thesis, which reproduces the paper:
- Two surveys of 146 practitioners (125 from ABB, 21 from open source). — [Aghajani thesis 2020](https://folia.unifr.ch/documents/319169/files/2020INFO014.pdf); paper at [ICSE 2020](https://2020.icse-conferences.org/details/icse-2020-papers/28/Software-Documentation-The-Practitioners-Perspective)
- Share of practitioners rating an issue important: documentation clarity 88 percent (the highest readability issue); missing documentation for a new feature 69 percent; missing installation, deployment and release instructions 68 percent; inappropriate installation instructions and faulty tutorials 65 percent each; missing user documentation 65 percent; erroneous code examples 59 percent; code and documentation inconsistency 59 percent; content not useful in practice 59 percent; superfluous content 55 percent; duplicate content 46 percent. — [Aghajani thesis 2020](https://folia.unifr.ch/documents/319169/files/2020INFO014.pdf)
- Format and presentation issues were met often but only 33 percent considered them important. Missing code comments were a major concern for only 28 percent. — [Aghajani thesis 2020](https://folia.unifr.ch/documents/319169/files/2020INFO014.pdf)
- In "what is written", 7 of 23 issue types were rated important by at least 60 percent; in "how it is written", only 2 of 12. — [Aghajani thesis 2020](https://folia.unifr.ch/documents/319169/files/2020INFO014.pdf)
- Usefulness is task-specific: all participants in the second survey found code comments useful for debugging, 80 percent for program comprehension, and almost none for other tasks. — [Aghajani thesis 2020](https://folia.unifr.ch/documents/319169/files/2020INFO014.pdf)

DORA (State of DevOps) on internal documentation:
- 2021 was the first year DORA measured documentation quality, defined as the degree to which documentation "helps readers accomplish their goals", "is accurate, up-to-date, and comprehensive" and "is findable, well organized, and clear." About 25 percent of respondents had good-quality documentation. — [DORA 2021 report](https://dora.dev/publications/pdf/state-of-devops-2021.pdf)
- Teams with higher-quality documentation were 2.4 times more likely to see better software delivery and operational performance, 3.8 times more likely to implement security practices, 3.5 times more likely to implement SRE practices. "Documentation doesn't have to be perfect... any improvement in documentation quality has a positive and direct impact on performance." — [DORA 2021 report](https://dora.dev/publications/pdf/state-of-devops-2021.pdf)
- 2022: "documentation quality driving the implementation of every single technical practice we studied." Lift to organizational performance from a technical capability, below-average versus above-average documentation: trunk-based development 36 percent vs 1525 percent, continuous integration 34 vs 750, continuous delivery 63 vs 656, version control 27 vs 278. — [DORA capability page](https://dora.dev/capabilities/documentation-quality/)
- 2023: reported as high-quality documentation leading to 25 percent higher team performance, and trunk-based development having 12.8 times more impact with high-quality documentation (search summary only). — [DORA 2023 report](https://dora.dev/research/2023/dora-report/2023-dora-accelerate-state-of-devops-report.pdf)

### Inferences
- Across four independent data sets (IBM, Microsoft, open-source artifacts, ABB) the ranking is stable: completeness, correctness, currency and unambiguity come first; length and layout come second. H1 and H3 describe second-tier drivers. H2 (clear in purpose) is first-tier when read as "unambiguous and tells me whether this page answers my question."
- Brevity matters mostly through findability: bloat is harmful because the reader cannot tell whether the page holds the answer, not because reading is slow.
- "Complete" in these studies means "the thing I looked for was where I expected it", not "every member has text." Boilerplate completeness is itself a reported failure.
- DORA results are survey correlations with self-rated documentation and self-rated performance from one research program. They support "documentation quality is a multiplier" but do not isolate which attribute carries the effect.
- All these studies concern professional developers reading API or internal documentation. Evidence about operators or end users of CLIs is thinner; the closest transfer is from task-oriented minimalism (section 2).

### Gaps
- I could not read Meng et al. (2018) or the Robillard (2009) article directly, nor Google-internal documentation studies; I found no published Google reader study beyond DORA and the practices in section 8.
- No study found measures documentation written primarily for AI agents versus for humans, or reader outcomes for agent-oriented documentation.
- The DORA 2023 numbers were not verified in the report text.

## 2. What does minimalism research show about short, task-first instruction, and where are its limits?

### Takeaway
Carroll's minimalism has experimental support for learning to use software: let people act on real tasks at once, cut passive reading, and support error recovery. Its founders say brevity is a by-product, not the principle, and the evidence is for novice instruction, not for reference.

### Cited Findings
- Four principles as summarized from Carroll (1990): start learners immediately on meaningful tasks; minimize reading and other passive training; include error recognition and recovery; make learning activities self-contained and independent of sequence. — [InstructionalDesign.org summary of Carroll](https://www.instructionaldesign.org/theories/minimalism/)
- Example evidence from The Nurnberg Funnel (1990, chapter 5): 25 task cards replaced a 94-page word-processor manual; each card covered one self-contained task with error-recovery information and gave hints, not full steps; "users learned the task in about half the time with the cards." — [InstructionalDesign.org summary of Carroll](https://www.instructionaldesign.org/theories/minimalism/)
- The canonical statement of the principles is van der Meij & Carroll, "Principles and heuristics for designing minimalist instruction", Technical Communication 42(2), 1995. Sources disagree on how they label the fourth principle (search summary only). — [EduTech Wiki, Minimalist instruction](https://edutechwiki.unige.ch/en/Minimalist_instruction)
- Carroll & van der Meij, "Ten misconceptions about minimalism" (1996), argues brevity is "a derivative property of minimalist designs, caused by other more central principles", and Carroll warns there is "no deductive theory of minimalist instruction" from which a manual can be cranked out (search summary only). — [Penn State record](https://pure.psu.edu/en/publications/ten-misconceptions-about-minimalism/); [EduTech Wiki](https://edutechwiki.unige.ch/en/Minimalist_instruction)
- Meng et al. apply the minimalist principle that "the components of the documentation should reflect task structure" to API documentation. — [Meng et al. 2019](https://sigdoc.acm.org/cdq/how-developers-use-api-documentation-an-observation-study/)
- A limit from developer research: Nykaza et al. subjects "felt that the learning content should focus on how to do things, not necessarily why", yet at least eight Microsoft interviewees described concrete benefits of intent documentation for using an API correctly; the reconciled rule is intent "on an as-needed basis." — [Robillard & DeLine 2011](https://www.cs.mcgill.ca/~martin/papers/ese2011.pdf)

### Inferences
- Minimalism supports H3 for getting-started and how-to material, with an important correction: the active ingredient is task orientation plus error recovery, and short length follows from it. A short page that is not organized around a reader's task is not minimalist.
- Error recovery ("what you will see if this goes wrong and what to do") is a driver the hypothesis omits and is especially relevant to CLI documentation.
- Minimalism does not license thin reference. The original experiments are about learning a word processor in the 1980s; no source found tests it on API reference.

### Gaps
- I did not read The Nurnberg Funnel, Minimalism Beyond the Nurnberg Funnel (1998) or the 1995 and 1996 papers directly; the pages were blocked or not online. Effect sizes beyond "about half the time" are unverified, and a "40 percent faster" figure sometimes quoted could not be sourced.
- No recent (post-2015) controlled replication of minimal-manual results on developer documentation was found.

## 3. What does Diátaxis claim, who has adopted it, and what criticism or evidence exists?

### Takeaway
Diátaxis is a widely adopted practitioner framework that separates documentation by reader need. Its support is adoption and testimonial, not controlled study, and one observation study found that a top-level split by content type confused readers.

### Cited Findings
- Claim: "Diátaxis identifies four distinct needs, and four corresponding forms of documentation": tutorials (learning-oriented), how-to guides (goal-oriented), reference (information-oriented), explanation (understanding-oriented), laid out on two axes: directs action versus describes, and serves acquisition of skill versus application of skill. — [diataxis.fr](https://diataxis.fr/)
- Adoption claimed on the site: Vonage, Gatsby and Cloudflare are quoted (Cloudflare: "Diátaxis became our north star for information architecture"), plus "adopted successfully in hundreds of documentation projects." This is self-reported by the framework's site. — [diataxis.fr](https://diataxis.fr/)
- The framework's own limits: it "cannot address functional quality" (accuracy, completeness, currency), and it is "not a scheme into which documentation must be placed - four boxes" (search summary only). — [diataxis.fr, quality](https://diataxis.fr/quality/)
- Criticism (Hillel Wayne, July 2023, practitioner opinion): the model suits tools but "doesn't fully address the needs of frameworks and programming languages"; it is "oriented around random-access" while languages are learned in sequence; it omits conceptual overviews and snippets; it gets used as a rigid format; it is "not the final word in documentation." — [Hillel Wayne](https://hillelwayne.com/post/problems-with-the-4doc-model/)
- Criticism (Steve Arrants, practitioner opinion): Diátaxis says what a how-to should contain, not how to write the steps (search summary only). — [Documentation Frameworks: A Field Guide](https://stevearrants.substack.com/p/documentation-frameworks-a-field)
- Empirical tension: in the Meng observation study, a portal divided into "Concepts", "Samples", "Recipes" and "API reference" left readers unable to predict where an answer lived; the authors recommend organizing by functionality and embedding concepts in tasks. This study predates and does not name Diátaxis. — [Meng et al. 2019](https://sigdoc.acm.org/cdq/how-developers-use-api-documentation-an-observation-study/)
- Supporting evidence for the underlying distinction: reference and examples are both heavily used and by different people at different moments; a tutorial-like "coherent, linear presentation" is wanted for entry-point overviews. — [Meng et al. 2019](https://sigdoc.acm.org/cdq/how-developers-use-api-documentation-an-observation-study/); [Robillard & DeLine 2011](https://www.cs.mcgill.ca/~martin/papers/ese2011.pdf)

### Inferences
- The well-supported part of Diátaxis is "do not mix modes within one page" (a how-to that stops to explain, a reference that tutors). The weakly supported part is using the four types as top-level navigation; the one relevant observation study points toward navigation by subject or task, with page type as a secondary property.
- Diátaxis addresses H2 (clear purpose per page) directly. By its own statement it does nothing for accuracy, completeness or currency, which section 1 shows are the first-tier drivers.

### Gaps
- No controlled or observational study testing Diátaxis itself was found. Adoption lists beyond the three testimonials (for example Canonical, Django, NumPy, often cited by practitioners) were not verified in this research.

## 4. What do Every Page is Page One, information foraging theory and web reading studies say about how readers arrive at and scan docs?

### Takeaway
Readers arrive mid-site from search, scan before they read, and read a small fraction of a page, so each page must state what it is, who it is for and where to go next. The headline numbers are old and from general web use, though developer observation agrees with them in direction.

### Cited Findings
- NN/g 1997: "79 percent of our test users always scanned any new page they came across; only 16 percent read word-by-word." Rewriting one site raised measured usability by 58 percent (concise), 47 percent (scannable), 27 percent (objective, not promotional) and 124 percent (all three). Sample size is not given in the article. — [NN/g, How Users Read on the Web](https://www.nngroup.com/articles/how-users-read-on-the-web/)
- NN/g 2008 (data from 2005): "users will read about 20% of the text on the average page" (at most 28 percent); time on page fits about 25 seconds plus 4.4 seconds per additional 100 words. Based on 45,237 page views from 25 highly literate users; not eye tracking; valid for pages of 30 to 1,250 words. — [NN/g, How Little Do Users Read?](https://www.nngroup.com/articles/how-little-do-users-read/)
- NN/g 2017 (qualitative study of domain experts in science, technology and medicine; no counts published): "highly educated online readers crave succinct information that is easy to scan." — [NN/g, Plain Language Is for Everyone, Even Experts](https://www.nngroup.com/articles/plain-language-experts/)
- Every Page is Page One (Mark Baker, XML Press): readers forage for good-enough answers at least effort and land on individual pages through search, so each topic should be self-contained, have a specific and limited purpose, conform to a type, establish its context, assume a qualified reader, stay on one level, and link richly. Practitioner framework, not a study. — [Every Page is Page One, the book](https://everypageispageone.com/the-book/)
- Developer-specific agreement: "Navigating to a documentation page is an implicit query"; opportunistic developers "typically searched for a specific piece of information and then scanned the documentation"; lack of search was a barrier. — [Robillard & DeLine 2011](https://www.cs.mcgill.ca/~martin/papers/ese2011.pdf); [Meng et al. 2019](https://sigdoc.acm.org/cdq/how-developers-use-api-documentation-an-observation-study/)
- Counter-evidence on fragmentation: Microsoft participants "came out strongly in favor of a relatively continuous, unfragmented presentation"; IBM respondents complained of "10s of clicks through links to find the information you need." — [Robillard & DeLine 2011](https://www.cs.mcgill.ca/~martin/papers/ese2011.pdf); [Uddin & Robillard 2015](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- Half of documentation usability issues in the artifact study were findability. — [Aghajani et al. 2019](https://emadpres.github.io/pdfs/icse2019.pdf)

### Inferences
- These sources support H1 and H3 as facts about reader behavior: most readers will not read the page in full, so the first lines and the headings carry most of the value.
- They also bound H3. "Self-contained pages" and "do not fragment" pull against each other; the reconciliation in the sources is one page per reader question that is complete for that question, not many tiny pages and not one undivided wall.
- "Assumes a qualified reader" (Baker) is a qualification of H4: a page need not teach everything, but it must make the assumed background visible and link to it.

### Gaps
- I did not fetch an information foraging primary source (Pirolli & Card) or NN/g's F-pattern and inverted-pyramid articles; those claims here rest on Baker's summary and the two NN/g articles above.
- NN/g studies are of general web content. No eye-tracking study of developer documentation with a large sample was found; Meng (n=11) is the closest.

## 5. What do plain-language and readability research, and the curse of knowledge literature, say about sentence length, jargon and undefined internal vocabulary?

### Takeaway
Unfamiliar terms impose a cost that definitions do not fully remove, experts also prefer plain wording, and authors systematically underestimate how opaque their own vocabulary is. The best experiments are from science communication, not software documentation.

### Cited Findings
- Shulman et al. (2020, Journal of Language and Social Psychology; 650 adults): readers of jargon-laden paragraphs reported lower processing fluency and engagement, and hover definitions did not help: "giving people definitions didn't matter at all -- it had no effect on how difficult they thought the reading was" (search summary only). — [Ohio State news release](https://news.osu.edu/node/14541); related paper: [Bullock et al. 2019](https://pubmed.ncbi.nlm.nih.gov/31354058/)
- Boundary condition from the same group: jargon reduced persuasion for low-urgency topics but had no effect for COVID-19, suggesting motivated readers tolerate more (search summary only). — [PMC7540871](https://pmc.ncbi.nlm.nih.gov/articles/PMC7540871)
- NN/g recommends sentences of 15 to 20 words or fewer, one idea per paragraph, and a 10th to 12th grade reading level even for expert audiences; jargon is useful only when the audience shares it, and an IT manager in the study objected to "a whole lot of jargon and technical terms I'm not aware of." Guidance from a qualitative study. — [NN/g, Plain Language Is for Everyone, Even Experts](https://www.nngroup.com/articles/plain-language-experts/)
- Curse of knowledge: term coined by Camerer, Loewenstein & Weber (Journal of Political Economy, 1989); better-informed people cannot ignore what they know when predicting others' judgments, feedback alone does little, market forces cut the bias by about half. — [Camerer, Loewenstein & Weber 1989](https://www.cmu.edu/dietrich/sds/docs/loewenstein/CurseknowledgeEconSet.pdf)
- Newton's 1990 tapping study: listeners identified 2.5 percent of 120 tapped songs while tappers predicted about 50 percent (search summary only, secondary source). — [Wikipedia, Curse of knowledge](https://en.wikipedia.org/wiki/Curse_of_knowledge)
- In software: clarity was the readability issue most practitioners rated important (88 percent); ambiguity was the top-priority API documentation problem; domain knowledge, not programming experience, predicted task speed. — [Aghajani thesis 2020](https://folia.unifr.ch/documents/319169/files/2020INFO014.pdf); [Uddin & Robillard 2015](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf); [Meng et al. 2019](https://sigdoc.acm.org/cdq/how-developers-use-api-documentation-an-observation-study/)
- Readability formulas are a weak tool for software documentation: the artifact study notes formulas such as Flesch-Kincaid exist, but pinpointing the section that causes a readability problem is the hard part. — [Aghajani et al. 2019](https://emadpres.github.io/pdfs/icse2019.pdf)

### Inferences
- H4 is supported in a narrower form than stated. The evidence is against unfamiliar vocabulary and ambiguity, not against technical precision. Uddin & Robillard's ambiguity example is a sentence that was too vague about a technical detail, so removing technical detail can make documentation worse.
- A project-internal vocabulary (invented nouns, role names, metaphors) is the case the jargon findings fit best: a glossary helps less than using a familiar word, because the cost is paid at each encounter. Where a coined term is unavoidable, the sources suggest defining it in place, in terms of what the reader already knows, and connecting it to the code or command it corresponds to (Meng's "connect concepts to code").
- The curse of knowledge predicts that authors, human or AI, who work inside a system daily cannot judge this by introspection; testing with an outside reader is the only check the literature supports.

### Gaps
- No controlled study of undefined project-specific vocabulary in software documentation was found. The jargon experiments were not read in the primary papers. Pinker's treatment in The Sense of Style was not retrieved.

## 6. What does evidence say about code examples, and about documentation staleness and trust?

### Takeaway
Examples are the most-used entry point alongside reference, but only when they run as shown and are explained; wrong or stale content is rarer than missing content yet does the most damage per instance.

### Cited Findings
- Examples were active as much as the reference (about 21 percent of total time each); "both opportunistic and systematic developers use code examples as starting point." Examples with placeholders "made it impossible to simply reuse the code via copy and paste." — [Meng et al. 2019](https://sigdoc.acm.org/cdq/how-developers-use-api-documentation-an-observation-study/)
- "Unexplained examples" was the third most reported content problem (10 examples) and was a blocker for some. — [Uddin & Robillard 2015](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- Nasehi et al. (ICSM 2012; 163 well-received Stack Overflow posts per a secondary summary): "explanations accompanying an example are as important as the examples themselves." — quoted in [Uddin & Robillard 2015](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf); paper at [IEEE Xplore](https://ieeexplore.ieee.org/document/6405249/citations)
- Trivial single-call examples were a repeated complaint from 12 named interviewees plus survey comments; multi-call usage-pattern examples and examples that integrate several APIs were what was missing. — [Robillard & DeLine 2011](https://www.cs.mcgill.ca/~martin/papers/ese2011.pdf)
- Code examples are the documentation type most often wrong (50 percent of correctness issues); 59 percent of practitioners rate erroneous examples important; the authors recommend testing examples like production code, but no surveyed practitioner mentioned doing so. — [Aghajani et al. 2019](https://emadpres.github.io/pdfs/icse2019.pdf); [Aghajani thesis 2020](https://folia.unifr.ch/documents/319169/files/2020INFO014.pdf)
- Staleness: up-to-dateness was 39 percent of content issues (190 artifacts); 21 percent of those were mismatches between behavior and description. Obsoleteness was a blocker in the IBM survey. — [Aghajani et al. 2019](https://emadpres.github.io/pdfs/icse2019.pdf); [Uddin & Robillard 2015](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- A practitioner-suggested remedy: "limit code comments to the minimum needed, so it is simpler to co-evolve them with code." — [Aghajani thesis 2020](https://folia.unifr.ch/documents/319169/files/2020INFO014.pdf)
- Lethbridge, Singer & Forward (IEEE Software, 2003, three industrial studies): out-of-date documentation, especially high-level abstractions, "might remain useful" (search summary only; the paper could not be downloaded). — [Lethbridge et al. 2003](https://courses.cs.duke.edu//cps196.1/fall11/classwork/Lethbridge-Singer-Forward-2003.pdf)
- DORA 2021 practices with significant positive effect on documentation quality: document critical use cases; clear guidelines for updating and editing; defined owners; documentation as part of the development process; recognition in performance reviews. Also supportive: "automated testing for code samples or incomplete documentation." DORA's 2022 items include "I can rely on our technical documentation" and "Technical documentation is updated as changes are made." — [DORA 2021 report](https://dora.dev/publications/pdf/state-of-devops-2021.pdf); [DORA 2022 questions](https://dora.dev/research/2022/questions/)
- Google's practice guide: "Change your documentation in the same CL as the code change"; "Dead docs are bad"; "Default to delete." Practitioner guidance. — [Google documentation best practices](https://google.github.io/styleguide/docguide/best_practices.html)

### Inferences
- Examples are the largest driver the hypothesis leaves unnamed. They are the fastest route to H1 and H3, since a reader can act without reading prose, but only with three properties the studies name: complete enough to copy and run, explained, and showing a realistic multi-step use.
- Currency is a trust property: one wrong page costs more than one missing page because the reader stops relying on the set. This argues for less text that is kept true over more text that drifts, which is a reason for brevity that the hypothesis does not state and that is better supported than reading speed.
- Detail that sits close to code (flags, parameters, outputs) must be exact and is best generated or tested; high-level description tolerates some age.

### Gaps
- No study found quantifies how one stale page changes later reliance on the rest of a documentation set. The Lethbridge and Nasehi papers were not read directly.

## 7. Where does brevity hurt, and how do good docs reconcile short pages with complete coverage?

### Takeaway
Brevity hurts when it removes the specific fact a reader came for: edge cases, error behavior, performance, exact semantics, or the reason behind a non-obvious design. The supported reconciliation is layering: a short task-first surface over complete, exact reference, with rationale attached only where correct use depends on it.

### Cited Findings
- Incompleteness was the most reported problem (20 examples) and ambiguity, described as "a form of incompleteness" where "the missing information is of a specific, clarifying nature", was the top priority. — [Uddin & Robillard 2015](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- What missing detail costs: without documentation of performance consequences, error handling and the abstract operation of large behaviors, developers fall back on reading source and "reverse-engineering its behavior." — [Robillard & DeLine 2011](https://www.cs.mcgill.ca/~martin/papers/ese2011.pdf)
- Rationale is wanted selectively: "Intent documentation should only be provided on an as-needed basis", for sections "where correct usage is not self-evident", advanced uses and performance. One survey respondent warned that documenting intent too much turns every divergence into "a must-fix bug." — [Robillard & DeLine 2011](https://www.cs.mcgill.ca/~martin/papers/ese2011.pdf)
- Over-completeness also hurts: boilerplate member-level text, inherited-member listings and structure an IDE already shows waste the visit; 55 percent of practitioners flag superfluous content. — [Robillard & DeLine 2011](https://www.cs.mcgill.ca/~martin/papers/ese2011.pdf); [Aghajani thesis 2020](https://folia.unifr.ch/documents/319169/files/2020INFO014.pdf)
- Over-splitting hurts: fragmentation "makes the information less discoverable"; a two-page split of function overview and configuration was itself a complaint. — [Robillard & DeLine 2011](https://www.cs.mcgill.ca/~martin/papers/ese2011.pdf); [Uddin & Robillard 2015](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- Progressive disclosure (Nielsen, 2006, interface design): show the core first and defer the rest; it needs "the right split between initial and secondary features", an obvious path to the next level, and no more than two levels because users get lost beyond that. — [NN/g, Progressive Disclosure](https://www.nngroup.com/articles/progressive-disclosure/)
- Layering in documentation terms: concepts "on-demand and integrated with the description of tasks"; a single page as a fallback for search; a linear overview at the point of entry. — [Meng et al. 2019](https://sigdoc.acm.org/cdq/how-developers-use-api-documentation-an-observation-study/); [Robillard & DeLine 2011](https://www.cs.mcgill.ca/~martin/papers/ese2011.pdf)
- Google's framing of the same trade: "Docs work best when they are alive but frequently trimmed, like a bonsai tree." — [Google documentation best practices](https://google.github.io/styleguide/docguide/best_practices.html)

### Inferences
- The evidence supports "short to reach, complete on arrival" over "short". A workable reading for API, CLI and package documentation: (a) an entry page that states purpose, shows one runnable multi-step example and links onward; (b) task pages organized by what the reader is trying to do; (c) reference that is exhaustive on behavior (inputs, outputs, defaults, errors, side effects) but carries no boilerplate; (d) rationale placed at the specific points where a reader would otherwise misuse the thing.
- The two-level limit from progressive disclosure is a UI finding applied here by analogy; it agrees with the fragmentation complaints but is not itself evidence about documentation.
- H3 should be restated as "does not require extensive reading to find and use the answer", which is compatible with a large total volume of reference.

### Gaps
- No experiment found compares layered against flat documentation for the same content with developer readers.

## 8. What measurable quality attributes or rubrics exist?

### Takeaway
The established rubrics agree on three families: usable for a task and correct; understandable; findable. DORA's eight survey items are the only one tied to outcome data, and they are perception items, not page-level checks.

### Cited Findings
- DORA 2022 documentation items (agreement scale), verbatim where the page shows them in full: "I can rely on our technical documentation when I need to use or work with the services or applications I work on"; "It is easy for me to understand our technical documentation"; "It is easy to find the right technical document when I need to understand something…"; "Most of the code for the services or applications I work with is documented"; "Our technical documentation is well organized"; "Technical documentation is updated as changes are made"; "The technical documentation correctly reflects the capabilities and requirements of the primary service…"; "When there's an incident or problem that needs troubleshooting, I reach for the documentation." — [DORA 2022 questions](https://dora.dev/research/2022/questions/)
- DORA 2021 definition: helps readers accomplish their goals; accurate, up-to-date, comprehensive; findable, well organized, clear. DORA states these metrics were informed by Aghajani et al. (2019), Plösch et al. (2014) and Zhi et al. (2015). — [DORA 2021 report](https://dora.dev/publications/pdf/state-of-devops-2021.pdf)
- IBM, Developing Quality Technical Information (3rd edition, 2014): nine characteristics in three groups. Easy to use: task orientation, accuracy, completeness. Easy to understand: clarity, concreteness, style. Easy to find: organization, retrievability, visual effectiveness (from publisher table of contents; search summary only). — [O'Reilly listing](https://www.oreilly.com/library/view/developing-quality-technical/9780133119046/)
- Research-derived attribute lists: Plösch et al. (2014) rank accuracy, clarity, consistency, readability and structuredness as most important; Zhi et al. (2015, systematic mapping) find completeness, consistency and accessibility most often discussed. — as summarized in [Aghajani et al. 2019](https://emadpres.github.io/pdfs/icse2019.pdf)
- Aghajani taxonomy as a defect checklist: what is written (correctness, completeness, up-to-dateness); how it is written (usability including findability and organization, readability, maintainability including superfluous and duplicate content, usefulness). — [Aghajani et al. 2019](https://emadpres.github.io/pdfs/icse2019.pdf)
- Uddin & Robillard's ten problems as a review checklist, ordered by measured priority: ambiguity, incompleteness, incorrectness first; then obsoleteness, inconsistency, unexplained examples; then bloat, fragmentation; excess structural information and tangled information last. — [Uddin & Robillard 2015](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf)
- Google's documentation best practices (practitioner): minimum viable documentation; update docs with code; delete dead documentation; prefer the good over the perfect; "write for humans first, computers second"; "Duplication is evil" (link, do not restate). — [Google documentation best practices](https://google.github.io/styleguide/docguide/best_practices.html)
- Every Page is Page One's seven topic characteristics work as a per-page checklist (section 4). — [Every Page is Page One](https://everypageispageone.com/the-book/)
- Diátaxis states it cannot assess functional quality and separates it from "deep quality" (search summary only). — [diataxis.fr, quality](https://diataxis.fr/quality/)

### Inferences
- A rubric consistent with all sources, in priority order by evidence: (1) correct and current; (2) complete for the reader's question and unambiguous; (3) findable, with purpose evident from title and first lines; (4) task-oriented, with runnable explained examples; (5) plain wording with shared vocabulary; (6) no bloat, duplication or boilerplate; (7) consistent format. The requester's four criteria cover items 3, 5 and 6 and part of 4.
- DORA's items can be reused nearly verbatim as a before-and-after reader survey for an internal documentation effort.

### Gaps
- The Good Docs Project and Write the Docs guides were named in the brief but not retrieved; I have no cited findings from them. "Docs for Developers" (Bhatti et al., 2021) was likewise not retrieved. The IBM book was seen only through its table of contents.

## 9. How does the working hypothesis hold up against the evidence?

### Takeaway
Each part of the hypothesis is supported as a description of reader behavior, but together they describe the second tier of what the evidence says drives effectiveness. The first tier is being correct, current, complete for the question asked and unambiguous, delivered through task orientation, runnable examples and findability.

### Cited Findings
- H1, quick to understand. Supported: readers scan (79 percent) and read about 20 percent of a page; opportunistic developers want "fast and direct access." Qualified: speed came from domain knowledge and from examples, not from simpler prose. — [NN/g 1997](https://www.nngroup.com/articles/how-users-read-on-the-web/); [NN/g 2008](https://www.nngroup.com/articles/how-little-do-users-read/); [Meng et al. 2019](https://sigdoc.acm.org/cdq/how-developers-use-api-documentation-an-observation-study/)
- H2, clear in purpose. Supported strongly: a page visit is "an implicit query"; bloat fails because readers cannot tell whether the page has the answer; EPPO and Diátaxis both make single purpose per page the organizing rule. — [Robillard & DeLine 2011](https://www.cs.mcgill.ca/~martin/papers/ese2011.pdf); [Uddin & Robillard 2015](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf); [Every Page is Page One](https://everypageispageone.com/the-book/); [diataxis.fr](https://diataxis.fr/)
- H3, no extensive reading. Supported for instruction: task cards halved learning time against a 94-page manual; concise text measured 58 percent better. Qualified: incompleteness is the most reported failure, presentation problems were never blockers, fragmentation is a named failure, and some readers want a linear overview. — [Carroll summary](https://www.instructionaldesign.org/theories/minimalism/); [NN/g 1997](https://www.nngroup.com/articles/how-users-read-on-the-web/); [Uddin & Robillard 2015](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf); [Robillard & DeLine 2011](https://www.cs.mcgill.ca/~martin/papers/ese2011.pdf)
- H4, avoids overly technical explanation or complexity. Supported for vocabulary: experts prefer plain language; jargon lowers engagement even when defined; clarity is rated important by 88 percent. Contradicted for substance: the worst-rated problem, ambiguity, is cured by more precise technical detail, and developers need performance, error and behavior detail to avoid reading source. — [NN/g 2017](https://www.nngroup.com/articles/plain-language-experts/); [Ohio State news release](https://news.osu.edu/node/14541); [Aghajani thesis 2020](https://folia.unifr.ch/documents/319169/files/2020INFO014.pdf); [Uddin & Robillard 2015](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf); [Robillard & DeLine 2011](https://www.cs.mcgill.ca/~martin/papers/ese2011.pdf)
- Drivers the hypothesis leaves out, each with direct evidence: accuracy and currency (blockers; 39 percent of content issues; DORA items); completeness for the question (most reported problem); task and scenario orientation (minimalism; scenario mapping; DORA "document critical use cases"); runnable, explained examples (used as much as reference); findability, navigation and search (50 percent of usability issues); serving two reading strategies; error recognition and recovery; ownership and update process (DORA practices). — [Uddin & Robillard 2015](https://www.cs.mcgill.ca/~martin/papers/ieeesw2015.pdf); [Aghajani et al. 2019](https://emadpres.github.io/pdfs/icse2019.pdf); [DORA 2021 report](https://dora.dev/publications/pdf/state-of-devops-2021.pdf); [Meng et al. 2019](https://sigdoc.acm.org/cdq/how-developers-use-api-documentation-an-observation-study/); [Carroll summary](https://www.instructionaldesign.org/theories/minimalism/)

### Inferences
- A restatement that fits the evidence: great documentation lets a reader who arrives with a specific question confirm within seconds that they are on the right page, act on a working example, and find the exact, current fact they need without reading around it, in words they already know.
- The requester's concern that documentation written around AI agents is hard for outside readers maps onto three evidenced failure types: undefined internal vocabulary (section 5), content organized by the author's process and not by the reader's task (sections 1 and 2), and rules or rationale tangled into pages a reader visits for something else ("tangled information", section 1). I found no study of agent-oriented documentation as such, so this mapping is an inference.
- The requester's second aim, interface documentation that tells both operators and agents the scope of a piece of code, is the kind of content the studies rate highest: exact behavior, intent where use is not self-evident, and kept in step with the code.

### Gaps
- The evidence base is professional developers and API documentation, mostly 2009 to 2020, mostly surveys with single-company samples. Transfer to operators of a CLI or to readers of package READMEs is by analogy.
- No source found tests whether documentation that works well for human readers by these criteria also works well for AI agents, or the reverse.
