---
name: records
description: Use when you record something on a bead, such as a decision, where it stands or a change to what the work on it should do in its notes, or an account of the work, such as what you did, found or measured, in its comment thread, sum up long notes, set a bead's one-line headline (its takeaway), or file an observation of feedback about standing agent behavior or of a change to it you would suggest. To ask a person to decide, use waits; for a durable document such as a spec, use filing-documentation.
compatibility: Requires Gas City (gc CLI, $GC_* env, beads).
---

# Records: notes, headlines and observations

Use this skill to record a decision or where a bead stands in its notes, to
record an account of the work in its comment thread, to sum up long notes in a
current-state block, to set a bead's one-line headline, or to file an
observation of feedback about standing agent behavior or of a change to it you
would suggest.

## Record a decision or where a bead stands

A bead's notes hold what the next agent to act on it must know first: what is
decided, what it must do, and where the bead stands. Put each such note on the
bead with `gctk bead note`. A decision says what was decided, who decided it
and where, why, and the question or recommendation it answered. Quote the
operator's exact words only where the words themselves are the decision's
content, such as a name or a number they set. Otherwise their words stay with
the discussion: the account of it in the bead's comment thread says what was
put to them and what they answered (Record an account of the work, below).

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" bead note <bead> "<the decision, who made it and where, why, and what it answered>"
```

Put `--notify` before the bead when your note changes what the work on the bead
should do. Leave it off a note on work you are doing yourself. Decide the flag
by what your note says, never by whether anyone is working the bead.

With `--notify`, expect the note to reach:

- a Claude Code session working the bead inside its running turn, with its next
  tool result;
- a Codex session working the bead once any turn it is running ends;
- whoever takes the bead next, through its notes, when nobody works it now;
- a session the output says was not told, at its next read of the bead's notes.

Never pass `--notes` to a bd write: it replaces the whole field and erases every
note other writers left there.

`gc bd` can refuse text that opens with a dash and holds a capital C or R when
the text is an argument of its own, as in `--append-notes "- Check it"`,
because it reads the text as a store flag: the call exits 1 naming
`-C/--directory` or `-R/--remote` and writes nothing, so join such text to its
flag with `=`, as in `--append-notes="- Check it"`, and open text you give gctk
with something other than a dash.

When the notes have grown past a quick read, append a current-state block that
says where things stand, each decision in force and each open question. The
newest current-state block is the one in force:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" bead note <bead> "## Current state ($(date -u +%Y-%m-%d))
<where things stand>
Decisions in force: <each decision in force>
Open questions: <each open question, or none>"
```

## Record an account of the work

What you did, found, measured or tried on a bead goes in its comment thread,
not in its notes. Write the account to a file and add it to the thread:

```bash
gc bd comment <bead> --file <a file holding the account>
```

`gc bd comments <bead>` reads the thread. A decision the account reports, such
as the operator's ruling, also goes in the notes as a decision.

Put a durable document, such as a spec, an analysis or a decision record, in a
file in a repo through the `gc-toolkit.filing-documentation` skill, not on the bead. A
sitting, a converse session with the operator, writes a document only as a
change the operator rules it make with them, and otherwise files a bead for
the document (the `gc-toolkit.work` skill).

## Write a time from a clock

A time you write as when something happened or was read, such as when a census
ran, when a branch was read or the window a set of checks ran in, comes from one
of two places. It comes from a clock read in the same command as the act or the
write, or from the record's own timestamp, such as a bead's `updated_at`, a
comment's time, a file's modification time or a CI run's time. Never type a
time from memory. A session's sense of the time drifts by tens of minutes, and
a wrong time stays in every later read of the record until a correction follows
it. This holds for a note, an account, a headline, a mail, a spec and a commit
message alike.

- End a command whose time a later record may cite, such as a census or a test
  run, with `; date -u +%FT%TZ`, and copy the time it prints.
- Put `$(date -u +%FT%TZ)` in the write itself, such as the text of a note or
  an unquoted heredoc.
- A quoted heredoc (`<<'EOF'`) and a file you write with the editor tool expand
  no `$(date)`. Text built either way carries a time only when you copy it from
  a line a command printed or from a record's timestamp. Otherwise leave the
  time out, or run the act again with the clock read beside it.

## Set a bead's headline

Write one sentence that says what the bead needs now, and name what it waits
on:

```bash
# >>> gctk-bin
GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"
# <<< gctk-bin
"$GCTK" bead takeaway <bead> "<what it needs now, at most 140 characters>" --no-wait
```

The headline goes into the bead's notes, under a `## Takeaway` heading that
names who wrote it and when. Pass `--no-wait` when the bead waits on nothing.
When it waits, pass `--waiting-on <bead>` in its place, once for each bead it
waits on. Each named wait is also written as a `blocks` edge, after the
headline. A wait in another store than the bead is refused before anything is
written, because an edge there would hold nothing, and an edge the store
refuses leaves the headline written and makes the call exit 4 (the `gc-toolkit.waits`
skill). A headline with neither flag writes no edge. When a live `blocks` edge
already holds the bead, that edge is its wait. When no such edge holds it, the
bead waits on the headline's text alone and sits until someone notices.

In a sitting, leave the headlines to the hold and the sign-off (the
gc-toolkit.converse-hold and gc-toolkit.converse-settle steps). The one other headline a sitting
writes is the one that comes with stopping work already sent (the `gc-toolkit.work` skill).

## Record feedback as an observation

When someone corrects how agents behave as a standing matter, such as the
operator correcting you, a PR review or comment, or a rework whose cause was a
habit rather than a one-off, fix the instance in front of you first. Then file
one observation before the turn ends, by `references/file-an-observation.md` in
this skill's directory: it gives the one `gc bd create` call that files the
observation with every field, and says how to set its provenance, category and
directive.

A change to how agents work that you would suggest but should not make on your
own is an observation too, filed the same way and kept out of your memory.

Feedback about one change's content, such as a bug or a wrong approach, is
review, not an observation.
