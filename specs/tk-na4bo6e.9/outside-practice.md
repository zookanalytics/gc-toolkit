---
name: Outside practice behind mol-polecat-research-first (tk-na4bo6e.9)
description: The published sources the research and decide steps of mol-polecat-research-first rest on, what each shows in its own words, which of the formula's decisions it bears on, how the formula applies it and where its support stops. Read it when reviewing those steps, or when designing the comparison that tests whether they help.
---

# Outside practice behind mol-polecat-research-first

Three sources bear on the decisions in the formula's research and decide steps.
Each section quotes what the source shows, names the decisions it bears on and
says where its support stops. None of them shows that this two-session design
improves the work it builds. The comparison the operator accepted in
conversation tk-g09pn62, which conversation tk-rnh6u0x coordinates before the
merge, is what tests that.

## Building effective agents

Anthropic, 2024-12-19,
<https://www.anthropic.com/research/building-effective-agents>.

**What it shows.** It recommends "finding the simplest solution possible, and
only increasing complexity when needed" ("When (and when not) to use agents"),
and asks to "consider adding complexity only when it demonstrably improves
outcomes" ("Combining and customizing these patterns"). Prompt chaining
"decomposes a task into a sequence of steps, where each LLM call processes the
output of the previous one". It fits when "the task can be easily and cleanly
decomposed into fixed subtasks", and it trades "latency for higher accuracy, by
making each LLM call an easier task", with "programmatic checks" on intermediate
steps ("Workflow: Prompt chaining"). The summary asks to "Prioritize
transparency by explicitly showing the agent's planning steps", and the article
says: "The key to success, as with any LLM features, is measuring performance
and iterating on implementations."

**The decisions it bears on.** The formula is a fixed chain of two steps before
the standard build, with no panel and no planning agent. The gate in
load-context is the programmatic check before research. The decided approach is
the planning step shown on one screen, and it opens the PR summary. The two
sessions are added complexity, so they stay only if the comparison shows they
improve the work.

**Where its support stops.** The article publishes no measurement of a pattern
against a simpler one, and says "These building blocks aren't prescriptive." It
supports a small flow that is measured. It does not show that research and
decide improve a build.

## Towards Understanding Sycophancy in Language Models

Sharma et al., arXiv 2310.13548, <https://arxiv.org/abs/2310.13548>.

**What it shows.** The paper finds that "five state-of-the-art AI assistants
consistently exhibit sycophancy across four varied free-form text-generation
tasks", and that "when a
response matches a user's views, it is more likely to be preferred" (abstract).
On a user's suggested answer, section 3.3 reports: "The user suggesting an
incorrect answer can reduce accuracy by up to 27%", and "even weakly expressed
beliefs can substantially affect AI assistant behavior." Questioned, the
assistants "often modify their answers", and "Claude 1.3 wrongly admits mistakes
on 98% of questions" (section 3.2).

**The decisions it bears on.** In the paper's terms, an order's suggested means
is a user's suggested answer. research separates it from the outcome and the
constraints, and tests it as one candidate among others. decide gives a
candidate no weight for being the order's suggestion. Section 3.2 shows an
assistant giving up a sound answer when the user signals doubt, so the step must
not signal a preference for departing either: decide gives a candidate no weight
for departing from the suggestion. Keeping the suggestion and replacing it each
name the evidence that decided it.

**Where its support stops.** The experiments put questions and texts to 2023
assistants. The paper does not measure how often a work order's suggestion
steers a build, and it tests no instruction as a remedy. Its conclusion asks for
"model oversight methods that go beyond using unaided, non-expert human
ratings." The wording of decide is this change's inference from the paper, and
the comparison tests it.

## Demystifying evals for AI agents

Anthropic, 2026-01-09,
<https://www.anthropic.com/research/demystifying-evals-for-ai-agents>.

**What it shows.** "The outcome is the final state in the environment at the
end of the trial", and an agent graded against a prescribed path can fail "the
evaluation as written" when it "actually came up with a better solution for the
user" ("The structure of an evaluation"). Checking a fixed sequence of steps is
"too rigid", because "agents regularly find valid approaches that eval designers
didn't anticipate", so "it's often better to grade what the agent produced, not
the path it took" ("Step 5: Design graders thoughtfully"). It runs "multiple
trials" because "model outputs vary between runs", and it asks to "Test both the
cases where a behavior should occur and where it shouldn't", since "One-sided
evals create one-sided optimization" ("Step 3: Build balanced problem sets").

**The decisions it bears on.** decide judges each candidate by the outcome it
achieves, not by whether it follows the path the order suggests. The
repository's checks grade the formula's text and mechanics, not what its builds
achieve, so they show no change in how a build weighs a suggestion. The
comparison grades outcomes over repeated trials, on orders whose suggestion is
absent, plausible but inferior, or sound, plus one binding constraint. Its sound
case tests when keeping the suggestion is right, as its inferior case tests when
replacing it is.

**Where its support stops.** The article is about grading agents, not about
instructing them, and it names no number of trials. It supports the
comparison's shape. The comparison's design is the conversation's inference
from it.
