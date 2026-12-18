Formula: mol-polecat-work
Description: Polecat work lifecycle: the feature-branch variant. It extends core's
mol-polecat-base and overrides the steps it really changes, each for the reason
docs/warrants.md gives under "The work formula's overrides". `implement` is
core's. A step text here calls a tested script and passes it the step's own
facts. Run by every polecat in the city; the agent prompt carries the doctrine,
this file carries the mechanics.

Contract (self-cleaning model): receive work -> follow steps in order ->
push branch, hand the bead to the refinery -> close this step -> drain. A run
whose whole product is store work has no branch to push and takes
submit-and-exit's store-only exit instead, which releases the bead and names the
disposition for whoever owns the close. A bead its record finishes goes to its
validating closer, mol-validate-close.
NEVER close the work bead, except as the duplicate of another bead through
bead-rehome.sh (the polecat doctrine): the refinery closes an anchor on a
verified merge, and closes a rework hand-back landed-on-branch, both from
merge-push. ALWAYS close
your own step through assets/scripts/claim-close.sh: a graph.v2 step advances
only by closing its own bead. workflow-finalize is the control-dispatcher's;
never close it.

Two distinct branch questions: {{base_branch}} is what the worktree is poured
FROM (on a rework child, the reviewed branch, by design); metadata.target is
where the work LANDS. work-submit.sh resolves the landing target once and fails
closed.

Two distinct BEAD questions, the same way: the bead you claimed is not always
the bead the branch is gated by. On a rework or rebase child the anchor is a
separate bead, which every reader of the PR reads.
work-submit.sh resolves it once, and the summary follows it.

Rejection-aware: metadata.branch + metadata.rejection_reason mean a prior
attempt bounced with the branch intact: resume it by bringing the branch current
with MERGE (never rebase or force-push), don't redo the work.


Variables:
  {{affected_tests_command}}: Shell-safe command that runs the tests the branch's change can affect. It names the branch it reads that change against, the rig's default branch such as origin/main, because a var's value is used as written and a `{{base_branch}}` in it reaches the shell unreplaced. A run that started from another branch, as a rework or an integration effort's child does, still compares with the branch the command names. An empty value runs the full `test_command`. (default=)
  {{base_branch}}: The base branch to rebase on and compare against (e.g., main, integration/convoy-id) (default=main)
  {{binding_prefix}}: Agent identity prefix with trailing dot. Non-empty default on purpose: an empty prefix renders `<rig>/refinery`, an address no agent holds, and the refinery's exact-match find-work makes that strand silent. (default=gc-toolkit.)
  {{build_command}}: Command to run build. From rig `formula_vars` or empty to skip; if ALL are empty, falls back to repo instructions. (default=)
  {{escalation_target}}: Mail recipient for help and escalation mail. Defaults to the reserved `human`
alias, which resolves in every city. Cities that staff a work-health role
(e.g. the gastown pack's witness) can point this at it, for example
`escalation_target = "<rig>/witness"`.
 (default=human)
  {{lint_command}}: Command to run linting. From rig `formula_vars` or empty to skip; if ALL are empty, falls back to repo instructions. (default=)
  {{setup_command}}: Setup/install command (e.g., pnpm install). From rig `formula_vars` or empty to skip; if ALL are empty, falls back to repo instructions. (default=)
  {{test_command}}: Command to run tests. From rig `formula_vars` or empty to skip; if ALL are empty, falls back to repo instructions. (default=)
  {{typecheck_command}}: Type check command (e.g., tsc --noEmit). From rig `formula_vars` or empty to skip; if ALL are empty, falls back to repo instructions. (default=)

Steps (9):
  ├── mol-polecat-work.load-context: Load context and verify assignment
  ├── mol-polecat-work.workspace-setup: Set up worktree and feature branch [needs: mol-polecat-work.load-context]
  ├── mol-polecat-work.preflight-tests: Verify pre-flights pass on base branch [needs: mol-polecat-work.workspace-setup]
  ├── mol-polecat-work.implement: Implement the solution [needs: mol-polecat-work.preflight-tests]
  ├── mol-polecat-work.self-review.spec: Step spec for Self-review and verify green (affected-aware, bounded check loop) (spec)
  ├── mol-polecat-work.self-review.iteration.1: Self-review and verify green (affected-aware, bounded check loop) [needs: mol-polecat-work.implement]
  ├── mol-polecat-work.self-review: Self-review and verify green (affected-aware, bounded check loop) [needs: mol-polecat-work.implement, mol-polecat-work.self-review.iteration.1]
  ├── mol-polecat-work.submit-and-exit: Submit work to refinery and exit [needs: mol-polecat-work.self-review]
  └── mol-polecat-work.workflow-finalize: Finalize workflow [needs: mol-polecat-work.submit-and-exit]
