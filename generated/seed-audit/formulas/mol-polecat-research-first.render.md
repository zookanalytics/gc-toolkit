Formula: mol-polecat-research-first
Description: Research, decide, then build: the builder formula for work whose approach
deserves a look at the big picture before it is built. Two steps run before the
build, each in one session that ends with it. research starts from the problem
the work answers: who meets it, what it costs them and how large it is. It
establishes the outcome that solves it and the constraints the work must meet,
tests what the order claims for each as well as the means it suggests, and
finds the evidence that could change how the work is done. It chooses nothing.
decide chooses the approach that best solves the problem within the
constraints, at a cost the problem's size justifies. It adds the detail behind
the choice to the work bead's comment thread, writes the approach in the bead's
notes as a brief the operator can assess in about a minute, then slings the
bead to the pool this run executes on with no formula named. The pool's default
formula, mol-polecat-work, then builds it, self-reviews it and hands it to the
refinery. No step waits for a person.

Each stage states the problem before what would solve it. The order states the
problem and the outcome as its filer knew them, research tests them, the
decided approach answers the problem, the outcome, the change and the cost, and
the build's PR summary opens with the problem, what approving changes and what
that costs, as the build left them.

load-context refuses a bead that still waits, is parked, is finished or is in
another live run of this formula. A bead whose notes already carry a decided
approach is not researched again: research closes at once, and decide only
sends it to its build.


Variables:
  {{base_branch}}: The branch the build is poured from, which research reads the repository at. Resolved by gc sling: the bead's own metadata.target, else the rig's default branch. (default=main)
  {{binding_prefix}}: The binding the city imports the pack under, with its trailing dot. A step drops the dot to call the pack's own scripts as gc <binding> scripts-dir prints them. Gas City's sling adds it to every pour it makes; a pour that names none takes this default. (default=gc-toolkit.)

Steps (4):
  ├── mol-polecat-research-first.load-context: Prove the work is this run's to research
  ├── mol-polecat-research-first.research: Research the work before its approach is chosen [needs: mol-polecat-research-first.load-context]
  ├── mol-polecat-research-first.decide: Decide the approach, then send the work to its build [needs: mol-polecat-research-first.research]
  └── mol-polecat-research-first.workflow-finalize: Finalize workflow [needs: mol-polecat-research-first.decide]
