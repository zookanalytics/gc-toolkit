# Write an approval

An approval is a question you put to the operator with one course they can
accept. The board shows its title on the question's row with the start of its
text beneath, the whole text under the row's Details, and its Accept line
beside Accept, and the operator answers from those alone. Write it so they can
say yes, no or let's talk in about a minute, with nothing else open.

The approval is the message of the human gate you file, as Wait on a person in
`SKILL.md` beside this file says, and its Accept line is the sentence you
record there with `gctk bead recommend`, beside the act the yes makes. A writer
whose command files the gate for it, such as a first reaction's exit, passes
the same parts to that command.

## The template

Each part is a paragraph of its own, in this order:

```text
<the title: what is wrong or what is asked, one line, at most 140 characters>

<what a yes costs: what it removes or reverses, changes in scope, or asks of
the operator or another rig>

A yes <what a yes does, as the changes it makes>.

A no leaves <what stays in place, and what that breaks>.

Worth a conversation if <what would make another course better>.
```

The Accept line is recorded apart from the message:

```text
<what a yes does, on one line of at most 140 characters>
```

- **The title** says what is wrong, or what is asked, in the operator's plain
  words. It names neither the course you recommend, which the Accept line
  says, nor your own steps, such as the exit or the formula you chose.
- **What a yes costs** says what a yes removes or reverses, such as work that
  exists or a ruling the operator gave, what it changes in scope, and what it
  asks of the operator or of another rig, such as a merge by hand or a write in
  that rig's records. It comes ahead of the rest, so the operator meets it
  before the yes. Leave it out when a yes does none of these.
- **A yes** gives the changes a yes makes, each once: what it is today, then
  what it becomes. It says who makes each change, such as a worker or the
  mechanik, and what the operator, or the people the work serves, will see
  change.
- **A no** says what stays in place, and what that breaks and where.
- **Worth a conversation if** names what would make the operator want to talk
  instead, such as another course and what it costs, or a fact they may know
  that you do not.
- **The Accept line** says what a yes does, opening on the act, as in "Delete
  the stale lock file the nightly backup check names." It is the yes itself,
  never a formula's name or the title again.

Use the operator's words and the names they see on the board. A bead id, a
formula's name or a path is a reference in parentheses beside those words,
never the noun that carries the meaning. Write plain sentences, say each thing
once, and keep the approval to one screen. The evidence and the path your
reading took stay in the notes of the bead the question holds.

## When no one course stands out

A question with several reasonable courses, or one only the operator's
judgment can answer, is a choice. It keeps the title, and What a yes costs
becomes what every course costs, when the courses share a cost. The choice
takes the place of A yes: one paragraph for each course, opening on the
course's name and saying what it costs before what it does. A no says what
leaving things as they are keeps, unless leaving them is one of the courses. A
choice has no Worth a conversation part and no Accept line, because the
operator answers it in a conversation.

## A worked example

A lock file that a crashed run left behind fails a rig's nightly backup check,
and deleting the file is the one course that stands out. Its approval:

```text
The nightly backup check fails on every run over a lock file left behind

The file sits in another rig's checkout, and that rig's owner asked to keep it
until they had looked at the crash.

A yes has a worker delete the lock file the check names. The next run takes a
fresh lock, and the check passes from then on. The backups already taken stay
as they are.

A no leaves the backup check failing on every run, as it has since the crash,
and no backup is taken until the file goes.

Worth a conversation if you would rather the owner look at the crash first.
```

Its Accept line:

```text
Delete the stale lock file the nightly backup check names.
```
