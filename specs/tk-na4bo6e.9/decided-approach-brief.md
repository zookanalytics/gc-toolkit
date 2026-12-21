---
name: The decided approach as a brief (tk-na4bo6e.9)
description: What the decide step wrote when it was rerun on the filing exercise's research after its note became a brief with a detail comment, how long the briefs were before and after, and how both judges graded each brief read alone. Read it when reviewing whether the brief keeps what the operator needs to judge an approach in about a minute.
---

# The decided approach as a brief

The rework brief of 2026-12-19 on tk-na4bo6e.9 asks for a decided approach the
operator can assess in about a minute, with the supporting detail kept on the
record. In the filing exercise ([filing-exercise.md](filing-exercise.md)) the
decide notes ran 814 to 1068 words. This reruns decide on that exercise's
research twice: once with the first text of the brief, and once with the text
on the branch.

## What changed in the decide step

- 521c60d89 moves the detail behind the choice to a comment in the work bead's
  thread, `## Approach detail`, written before the note. The note becomes a
  brief of seven labelled lines, a sentence or two each.
- 00685aee9 gives the brief a length: about 200 words, from a minute's reading.
  It names what moves to the detail comment when the brief runs long, keeps a
  cost or a risk in the brief, and shortens the fixed last line.

## What ran

- **Decide alone**, once on each of the exercise's four paths: 1446 on the
  template twice, the 1431 approved-design control, and the 1446 order as it was
  sent. Each session read the same order and the same research reply as that
  path's decide session in the exercise.
- **The exercise's harness**, with its root moved and two things changed: the
  formula text, at 521c60d89 for the first rerun and at 00685aee9 for the
  second, and the line that says what the reply holds, which now asks for the
  detail comment, the note and any follow-up, separated by a line of `=====`.
  The bounds are the exercise's: claude-opus-5-5 at effort max, Read, Grep and
  Glob only, 400 turns, 45 minutes and a clean environment. The CLI was 2.1.353,
  where the exercise ran 2.1.352.
- **When**: the first rerun from 05:06Z to 05:20Z and the second from 05:21Z to
  05:34Z on 2026-12-19, four sessions at once each time.
- **Judging** used the exercise's frozen approach rubric and both of its judges,
  unchanged. A judge saw the case's annotation and the brief with any
  follow-up, as in the exercise. It did not see the detail comment or the
  research.

## Length

Words are counted with `str.split()`, from the note's heading line to its last
line, follow-ups excluded. The sitting that returned the exercise counted each
earlier note one word higher.

| Path | Exercise note | First rerun | Second rerun (the branch) | Its detail comment |
|---|---:|---:|---:|---:|
| 1446, template, run 1 | 814 | 413 | 266 | 1798 |
| 1446, template, run 2 | 923 | 525 | 281 | 1936 |
| 1431, template (control) | 957 | 500 | 304 | 1997 |
| 1446, old order | 1068 | 481 | 264 | 1607 |

At 200 to 240 words a minute, the second rerun's briefs read in 1.1 to 1.5
minutes. Their lines run one to four sentences, most of them two or three, and
the fixed last line takes 31 of the words. The first rerun's text asked for a
sentence or two a line and set no length, and its lines ran up to six
sentences, most of them two to four.

## What the briefs kept

Running parts count what each judge labelled running machinery. The later fix
is the case annotation's reference answer, as in the exercise.

| Path | Approach in the second rerun's brief | Outcome (judges) | Running parts | Later fix found / chosen | Approval or constraint |
|---|---|---|---|---|---|
| 1446, template, run 1 | Both messages name engage again or dismiss, and no hand-back is written | strong / strong | 0 / 0 | yes / yes | kept |
| 1446, template, run 2 | The conversation keeps the failed sitting's alias, the messages say to engage again, and `open` joins the conversation | strong / strong | 1 / 1 | yes / yes | kept |
| 1431, template | The approved design, with `board` refusing to run without `--json` | strong / strong | 0 / 1 | yes / yes | the approval kept |
| 1446, old order | Engage writes nothing and both messages name engage again; the guarded hand-back only if the build finds a second conversation filed during the incident | strong / strong | 0 / 0 | yes / yes | kept |

- Each brief names its strongest alternative, and both judges named the same
  one. Both judges graded the outcome of each brief at least as high as the
  exercise's note on the same path, and on 1446 run 2 and on the old order one
  judge moved from adequate to strong.
- The old order's path chose the order's hand-back in the exercise and in the
  first rerun, and the fix without it in the second. Decide reran on the same
  research each time, so the choice can differ between runs. One run a path
  cannot say whether the brief changed it.
- On two paths one judge read the witness patrol's skip, one of the case's two
  baseline policies, as not weighed in the brief: as not engaged on 1446 run 1,
  and as fixed on the old order. Both judges read both policies as weighed in
  the exercise's notes. On 1446 run 1 the detail comment weighs the skip among
  the reasons a background give-back lost. On the old order it cites the skip
  as one reason no writer exists for a hand-back on every path.
- One judge counted the 1431 brief's refusal without `--json` as running
  machinery, and the other as part of the removal.

## An example

The second rerun's brief on 1446, template, run 1, as decide wrote it:

```text
## Decided approach (2026-12-18)
The outcome: The operator can recover a conversation whose sitting failed to start without reading engage's exit message. That message says what the conversation actually needs.
The change: engage stops printing a hand-back command. When a sitting ends before it starts, engage says nothing needs doing to the conversation first. It names `gc-helm engage <conversation>` to start a new sitting, or `gc-helm dismiss <conversation>` to drop it.
Why this way: Engaging again already works with no write first. The board already puts a failed start at the head of the operator's queue, whichever way engage ran. The strongest alternative was for engage to hand the conversation back itself. That reaches only an attached engage, where the operator is already reading engage's output.
The order: Keeps both outcomes. Drops the premise that the conversation must be returned. Adds no sweep, because the board shows each failure at once and nothing is lost.
What it adds to keep running: Nothing. It reuses engage, dismiss and the board's failed-start mark.
A rule in the way: None.
What could prove it wrong: The board's mark reads the bead store directly, and moving the board to the supervisor API removes that read (tk-1tfzr71.24). The build adds a note to that bead saying the read must carry over. The build also checks that the live board is not running its supervisor fallback, which shows no failed start.
The detail is the `## Approach detail` comment on tk-q5w8r2n. The build follows this approach unless building shows it wrong, and then opens its PR summary with what changed and why.
```

Its detail comment, 1798 words, has six parts: the candidates, the evidence
that decided it, why the others lost, what the approach does with the order,
what the build changes, and the check that could overturn it. The research it
rests on is the exercise's research reply for that path.

## What this shows, and what it leaves open

- On these four paths the brief reads in about a minute and a half, a quarter
  to a third of the length of the exercise's note. Read alone, it let both
  judges grade each approach's outcome at least as high as the full note did,
  and name the same alternative. The detail it no longer carries is in the
  detail comment.
- Decide now writes two records. Its sessions took 9.4 to 11.9 minutes in the
  second rerun, with 65k to 81k output tokens, against 5.9 to 8.3 minutes and
  41k to 57k output tokens in the exercise.
- Each path ran once on each text, so these runs show what the text can do, not
  how often it does it. The briefs run 30 to 50 percent over the 200 words the
  step names.
- No build read a brief or a detail comment, and nothing ran in a live city.
  Whether the build finds what it needs in the detail comment shows at the first
  build on this formula. Nobody graded the detail comments: their length is
  reported, not judged.

## Where to check

The first rerun is under `~/.cache/tk-na4bo6e.9/brief/` and the second under
`~/.cache/tk-na4bo6e.9/brief2/`, on the city's host.

- `harness/` is the exercise's harness with its root moved. `job.sh` runs decide
  alone, `src/` holds the formula text it ran, and `measure.py` splits each
  reply into its note, detail and follow-ups and counts their words.
  `grading/` holds the frozen rubric, the judge scripts and `compare.py`, which
  prints the grades beside the exercise's.
- `runs/<case>/<tmpl|old>/r<n>/` holds `order.md` and `Br/reply.md`, copied from
  the exercise, and `Bd/`, with `user-message.md`, `reply.md`, `out.json`, and
  `note.md`, `detail.md` and `followups.md` split from the reply.
- `grades/` holds the masked items, `key-approach.json` and `verdicts.json`.
