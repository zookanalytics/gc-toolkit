#!/usr/bin/env bash
# lint-learned.d.test.sh — behaviour tests for the detectors in
# tools/lint-learned.d/. The runner's own contract is pinned separately in
# lint-learned.test.sh; this suite is about what a detector does and does not
# call a finding.
#
# run-tests-scope: tree
#
# It lives here rather than beside its subject because the runner executes
# every executable in lint-learned.d/ as a detector, so a test file in that
# directory would be run as one.
#
# Covered: raw-bd-invocation, mktemp-untemplated, zsh-colon-modifier,
# bd-helper-in-scope, bd-notes-replace, formula-unquoted-for, pr-post-bypass,
# id-read-unguarded, doc-filing, create-then-stamp.
#
# Every detector in the directory, one added later included, is also held to
# the runner's rule that a broken detector never reads as a clean scan. When a
# tool it runs fails, it exits 2 or reports what it reports with every tool
# working, and a file it cannot read exits 2.
#
# Hermetic: fixture files in a tempdir, the real detector run against them by
# path. No live city, no store, no network.

set -u

HERE="$(cd "$(dirname "$0")" && pwd)"
DET="$HERE/lint-learned.d/raw-bd-invocation.sh"
DET_MK="$HERE/lint-learned.d/mktemp-untemplated.sh"

PASS=0; FAIL=0
ok()  { PASS=$((PASS + 1)); printf '  ok    %s\n' "$1"; }
bad() { FAIL=$((FAIL + 1)); printf '  FAIL  %s\n        %s\n' "$1" "$2"; }
eq()  { if [ "$1" = "$2" ]; then ok "$3"; else bad "$3" "got '$1' want '$2'"; fi; }
has() { case "$1" in *"$2"*) ok "$3" ;; *) bad "$3" "missing '$2' in: $1" ;; esac; }
hasnt() { case "$1" in *"$2"*) bad "$3" "found '$2' in: $1" ;; *) ok "$3" ;; esac; }

[ -x "$DET" ] || { echo "no detector at $DET"; exit 1; }
[ -x "$DET_MK" ] || { echo "no detector at $DET_MK"; exit 1; }

TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-lint-learned-d-test.XXXXXX")" || { echo "cannot allocate a tempdir"; exit 1; }
trap 'rm -rf "$TMP"' EXIT

# run <file>... -> sets RC and OUT
run() { OUT="$("$DET" "$@" 2>&1)"; RC=$?; }

# plant <file> — write a fixture from stdin, expanding the @BD@ placeholder to
# the bare client name. The placeholder is what keeps this suite honest: the
# runner scans every tracked file, so a fixture spelled literally here would be
# a finding against the test that proves the finding.
plant() { sed 's/@BD@/bd/g' > "$1"; }

echo "── raw-bd-invocation: what is a finding ──"

# Every shape a real invocation takes in this pack, one per line so the
# assertions can name the line they expect.
plant "$TMP/violations.sh" <<'FIX'
#!/usr/bin/env bash
@BD@ list --status open
raw=$(@BD@ show "$1" --json)
out=$(run_bounded @BD@ list --db "$db" --json)
if [ -n "$D" ]; then @BD@ --db "$D" "$@"; else @BD@ "$@"; fi
ROOT=`@BD@ show "$X" --json`
@BD@ close "$id" && echo done
FIX
run "$TMP/violations.sh"
eq "$RC" 1 "a file with raw bd exits 1"
for n in 2 3 4 5 6 7; do
    has "$OUT" "violations.sh:$n:" "line $n is reported"
done
eq "$(printf '%s\n' "$OUT" | grep -c .)" 6 "a line carrying two invocations is reported once, and nothing else is"
has "$OUT" "raw-bd-invocation" "the finding names the rule"
has "$OUT" "gc bd" "the finding names the fix"

echo "── raw-bd-invocation: what is not ──"

cat > "$TMP/clean.sh" <<'FIX'
#!/usr/bin/env bash
# bd list --status open   <- a commented-out invocation is prose
gc bd list --status open
raw=$(gc bd show "$1" --json)
out=$(run_bounded gc bd list --db "$db" --json)
gc   bd list --db "$db"
bd_at() { gc bd --db "$1" "$@"; }
bd_show() { run_bounded gc bd show "$1" --json; }
bd_at "$p" show "$id" --json
exec "$BIN/gc" bd show "$1" --json
"$GC" bd list --db "$db"
"${GC}" bd list --db "$db"
$GC bd close "$id"
echo "could not read $W (bd unavailable?) — not preparing"
errors+=("step $b: nothing holds it, and \`bd ready\` cannot offer it either")
if grep -qE -- '--status|--close|bd close' <<< "$UPDATES"; then :; fi
warnings+=("could not read \`bd ready\` (rc=$rc) or \`bd blocked\` (rc=$rc2)")
FIX
run "$TMP/clean.sh"
eq "$RC" 0 "gc bd in every spelling, bd-prefixed helpers, comments and quoted prose are clean"
eq "$OUT" "" "a clean file prints nothing"

echo "── raw-bd-invocation: the waiver ──"

plant "$TMP/waived.sh" <<'FIX'
#!/usr/bin/env bash
@BD@ show "$X" --json   # raw-bd: gc @BD@ loads the city config, cold here
# raw-bd: gc @BD@ loads the city config, cold here
@BD@ dep tree "$C" --json
FIX
run "$TMP/waived.sh"
eq "$RC" 0 "a stated reason waives the line, trailing or on the line above"

plant "$TMP/bare-waiver.sh" <<'FIX'
#!/usr/bin/env bash
@BD@ show "$X" --json   # raw-bd:
FIX
run "$TMP/bare-waiver.sh"
eq "$RC" 1 "a waiver with no reason does not waive"

# The waiver is per line: it must not carry to the next invocation.
plant "$TMP/waiver-scope.sh" <<'FIX'
#!/usr/bin/env bash
@BD@ show "$X" --json   # raw-bd: a documented gc limitation
@BD@ show "$Y" --json
FIX
run "$TMP/waiver-scope.sh"
eq "$RC" 1 "the line after a waived line is still checked"
has "$OUT" "waiver-scope.sh:3:" "and it is the unwaived line that is reported"
hasnt "$OUT" "waiver-scope.sh:2:" "the waived line stays quiet"

echo "── raw-bd-invocation: scope ──"

cp "$TMP/violations.sh" "$TMP/notes.md"
cp "$TMP/violations.sh" "$TMP/formula.toml"
run "$TMP/notes.md" "$TMP/formula.toml"
eq "$RC" 0 "only *.sh is scanned"

mkdir -p "$TMP/lint-learned.d"
cp "$TMP/violations.sh" "$TMP/lint-learned.d/other-detector.sh"
run "$TMP/lint-learned.d/other-detector.sh"
eq "$RC" 0 "the detector directory is skipped — the shape is stated there"

run "$TMP/does-not-exist.sh"
eq "$RC" 0 "a path that is not a file drops out"

echo "── raw-bd-invocation: a detector that cannot scan says so ──"

# Masking `gc bd` is what separates the correct form from the raw one. If it
# does not run, every correct call site reads as a violation, so the detector
# must report itself broken rather than emit that.
mkdir -p "$TMP/shim"
printf '#!/usr/bin/env bash\nexit 1\n' > "$TMP/shim/sed"
chmod +x "$TMP/shim/sed"
OUT="$(PATH="$TMP/shim:$PATH" "$DET" "$TMP/clean.sh" 2>&1)"; RC=$?
eq "$RC" 2 "a failed mask exits 2, not 0 and not 1"
has "$OUT" "detector cannot scan it" "and says which file it could not scan"

# ── id-read-unguarded ───────────────────────────────────────────────────
#
# Fixtures spell the alternative's `//` as @OR@: the runner scans every tracked
# file, so the shape written literally here would be a finding against the test
# that proves the finding.
DET_ID="$HERE/lint-learned.d/id-read-unguarded.sh"
[ -x "$DET_ID" ] || { echo "no detector at $DET_ID"; exit 1; }
runid() { OUT="$("$DET_ID" "$@" 2>&1)"; RC=$?; }
plantid() { sed 's#@OR@#//#g' > "$1"; }

echo "── id-read-unguarded: what is a finding ──"

# Silencing jq's stderr does not make the read correct: an array answer still
# crashes at `.id` and reads as "no id" for a bead that was filed.
plantid "$TMP/id-violations.sh" <<'FIX'
#!/usr/bin/env bash
id=$(gc bd create "t" -t task --json | jq -r '.id @OR@ .[0].id')
id=$(gc bd create "t" -t task --json 2>/dev/null | jq -r '.id @OR@ .[0].id @OR@ empty' 2>/dev/null)
id=$(gc bd update "$X" --json | jq -r '.[0].id @OR@ .id')
id=$(printf '%s' "$J" | jq -r '.id@OR@.[0].id')
  -d "body" --json | jq -r '.id @OR@ .[0].id')
FIX
runid "$TMP/id-violations.sh"
eq "$RC" 1 "a file with an unguarded id read exits 1"
for n in 2 3 4 5 6; do
    has "$OUT" "id-violations.sh:$n:" "line $n is reported"
done
eq "$(printf '%s\n' "$OUT" | grep -c .)" 5 "nothing else is reported"
has "$OUT" "id-read-unguarded" "the finding names the rule"
has "$OUT" 'if type == "array" then (.[0].id // empty) else (.id // empty) end' "the finding names the guarded read"

echo "── id-read-unguarded: what is not ──"

plantid "$TMP/id-clean.sh" <<'FIX'
#!/usr/bin/env bash
# jq -r '.id @OR@ .[0].id' is the shape the rule bans; a comment only states it
id=$(gc bd create "t" -t task --json | jq -r 'if type == "array" then (.[0].id // empty) else (.id // empty) end' 2>/dev/null)
first=$(printf '%s' "$LIST" | jq -r '.[0].id // empty')
one=$(printf '%s' "$OBJ" | jq -r '.id // empty')
other=$(printf '%s' "$J" | jq -r '.idx @OR@ .[0].idx')
longer=$(printf '%s' "$J" | jq -r '.id @OR@ .[0].identity')
FIX
runid "$TMP/id-clean.sh"
eq "$RC" 0 "the guarded read, one-shape reads, a longer key and a comment are clean"
eq "$OUT" "" "a clean file prints nothing"

echo "── id-read-unguarded: fences run, prose quotes ──"

plantid "$TMP/id-doc.md" <<'FIX'
# A doc

Never read an id as `jq -r '.id @OR@ .[0].id'`; this line is prose.

```bash
OBS=$(gc bd create "obs" --json | jq -r '.id @OR@ .[0].id')
# jq -r '.id @OR@ .[0].id' in a comment inside the fence
```

~~~
id=$(jq -r '.[0].id @OR@ .id' <<< "$J")
~~~
FIX
runid "$TMP/id-doc.md"
eq "$RC" 1 "an unguarded read inside a doc's fence is a finding"
has "$OUT" "id-doc.md:6:" "a backtick fence is scanned"
has "$OUT" "id-doc.md:11:" "a tilde fence is scanned"
eq "$(printf '%s\n' "$OUT" | grep -c .)" 2 "prose outside a fence, and a comment inside one, are not"

plantid "$TMP/id-formula.toml" <<'FIX'
[[steps]]
id = "file"
description = """
Never write `.id @OR@ .[0].id` in a step.
```bash
BEAD=$(gc bd create "t" --json | jq -r '.id @OR@ .[0].id')
```
"""
FIX
runid "$TMP/id-formula.toml"
eq "$RC" 1 "a formula step's fenced read is a finding"
has "$OUT" "id-formula.toml:6:" "and it is the fenced line that is reported"
hasnt "$OUT" "id-formula.toml:4:" "the step's prose is not"

echo "── id-read-unguarded: scope ──"

# The dated records quote the shape, renders duplicate their sources, and the
# detectors state the shapes they hunt.
mkdir -p "$TMP/specs/tk-x" "$TMP/generated" "$TMP/lint-learned.d"
for p in specs/tk-x/notes.sh generated/render.sh lint-learned.d/other.sh; do
    plantid "$TMP/$p" <<'FIX'
id=$(jq -r '.id @OR@ .[0].id' <<< "$J")
FIX
done
runid "$TMP/specs/tk-x/notes.sh" "$TMP/generated/render.sh" "$TMP/lint-learned.d/other.sh"
eq "$RC" 0 "specs/, generated/ and lint-learned.d/ are skipped"
plantid "$TMP/id-other.txt" <<'FIX'
id=$(jq -r '.id @OR@ .[0].id' <<< "$J")
FIX
runid "$TMP/id-other.txt" "$TMP/no-such-file.sh"
eq "$RC" 0 "a file outside *.sh, *.toml and *.md, and a path that is not a file, drop out"

echo "── id-read-unguarded: a detector that cannot scan says so ──"

mkdir -p "$TMP/shim-id"
printf '#!/usr/bin/env bash\nexit 2\n' > "$TMP/shim-id/grep"
chmod +x "$TMP/shim-id/grep"
OUT="$(PATH="$TMP/shim-id:$PATH" "$DET_ID" "$TMP/id-clean.sh" 2>&1)"; RC=$?
eq "$RC" 2 "a scan that cannot read its files exits 2, not 0 and not 1"
has "$OUT" "detector cannot scan" "and says so"

# ── mktemp-untemplated ──────────────────────────────────────────────────
#
# Fixtures spell the call as @MKT@ for the same reason raw-bd's spell it
# @BD@: the runner scans every tracked file, so a bare call written
# literally here would be a finding against the test that proves the finding.
mk()  { sed 's/@MKT@/mktemp/g' > "$1"; }
runm() { OUT="$("$DET_MK" "$@" 2>&1)"; RC=$?; }

echo "── mktemp-untemplated: what is a finding ──"

mk "$TMP/bare.sh" <<'FIX'
#!/usr/bin/env bash
D=$(@MKT@)
E="$(@MKT@ -d)"
F=`@MKT@ -u`
@MKT@
G=$(@MKT@ -q -d)
FIX
runm "$TMP/bare.sh"
eq "$RC" 1 "a file with an untemplated call exits 1"
for n in 2 3 4 5 6; do
    has "$OUT" "bare.sh:$n:" "line $n is reported"
done
eq "$(printf '%s\n' "$OUT" | grep -c .)" 5 "and nothing else is"
has "$OUT" "mktemp-untemplated" "the finding names the rule"
has "$OUT" "gctk-" "the finding names the fix"

echo "── mktemp-untemplated: what is not ──"

mk "$TMP/templated.sh" <<'FIX'
#!/usr/bin/env bash
# @MKT@ -d   <- a commented-out call is prose
A=$(@MKT@ "${TMPDIR:-/tmp}/gctk-thing.XXXXXX")
B="$(@MKT@ -d "${TMPDIR:-/tmp}/gctk-thing.XXXXXX")"
C=$(@MKT@ -t gctk-thing.XXXXXX)
D=$(@MKT@ --tmpdir=/var/tmp gctk-thing.XXXXXX)
E=$(@MKT@ -d "$STATE_DIR/.thing.XXXXXX")
F=$(@MKT@ -u -t gctk-fifo.XXXXXX)
FIX
runm "$TMP/templated.sh"
eq "$RC" 0 "a chosen name in any spelling is clean"
eq "$OUT" "" "a clean file prints nothing"

# The word also appears as data. None of these allocate anything, and a
# detector that flags them trains authors to ignore it.
mk "$TMP/not-a-call.sh" <<'FIX'
#!/usr/bin/env bash
for c in jq date @MKT@ rm cat; do command -v "$c" >/dev/null || exit 1; done
for c in jq @MKT@; do :; done
REAL="$(command -v @MKT@)"
cat > "$TMP/bin/@MKT@" <<'STUB'
STUB
chmod +x "$TMP/bin/@MKT@"
echo "a killed start leaves a @MKT@ that never reached its mv"
FIX
runm "$TMP/not-a-call.sh"
eq "$RC" 0 "the bare word as data — a dependency list, a stub path, prose — is not a call"

# A helper whose NAME starts with the command is the case that reads as a call
# to a scan keying off the first `mktemp` substring on the line: the name is
# not a call, and the untemplated allocation inside it still is.
mk "$TMP/named-helper.sh" <<'FIX'
#!/usr/bin/env bash
@MKT@_tracked() { local f; f="$(@MKT@)" || return 1; TMPFILES+=("$f"); }
@MKT@_kept() { local g; g="$(@MKT@ "${TMPDIR:-/tmp}/gctk-thing.XXXXXX")" || return 1; }
FIX
runm "$TMP/named-helper.sh"
eq "$RC" 1 "a helper named for the command does not stand in for the call inside it"
has "$OUT" "named-helper.sh:2:" "the untemplated call in the helper is reported"
hasnt "$OUT" "named-helper.sh:3:" "and the templated one beside it is not"

echo "── mktemp-untemplated: command starts ──"

# A command word also begins after a compound keyword, after a negation, and
# inside a case arm. Those are ordinary shell, so a recognizer that only knows
# the head of a line and a separator leaves the rule fail-open for them.
mk "$TMP/command-starts.sh" <<'FIX'
#!/usr/bin/env bash
if @MKT@; then :; fi
while @MKT@; do break; done
until @MKT@; do break; done
case "$x" in a) @MKT@ ;; esac
probe() { if :; then :; elif @MKT@; then :; fi; }
! @MKT@
{ @MKT@; }
FIX
runm "$TMP/command-starts.sh"
eq "$RC" 1 "a keyword, negation or case-arm command start is still a call"
for n in 2 3 4 5 6 7 8; do
    has "$OUT" "command-starts.sh:$n:" "line $n is reported"
done
eq "$(printf '%s\n' "$OUT" | grep -c .)" 7 "and nothing else is"

# The same starts with a template beside them stay clean, so the wider
# recognizer buys coverage without flagging a call that named itself.
mk "$TMP/command-starts-templated.sh" <<'FIX'
#!/usr/bin/env bash
if @MKT@ -u "${TMPDIR:-/tmp}/gctk-thing.XXXXXX" >/dev/null; then :; fi
case "$x" in a) @MKT@ -d "${TMPDIR:-/tmp}/gctk-thing.XXXXXX" ;; esac
! @MKT@ -u gctk-thing.XXXXXX
FIX
runm "$TMP/command-starts-templated.sh"
eq "$RC" 0 "a chosen name after a keyword or case arm is clean"
eq "$OUT" "" "a clean file prints nothing"

echo "── mktemp-untemplated: option arity ──"

# An option that takes a directory or a suffix has not named anything: with no
# TEMPLATE beside it the basename is still the libc `tmp.XXXXXXXXXX`, which is
# the family the rule exists to empty. `mktemp -u` on each of these prints a
# `tmp.*` name.
mk "$TMP/option-args.sh" <<'FIX'
#!/usr/bin/env bash
A=$(@MKT@ --suffix=.json)
B=$(@MKT@ --suffix .json)
C=$(@MKT@ --tmpdir=/var/tmp)
D=$(@MKT@ -p /var/tmp)
E=$(@MKT@ -dp "$STATE_DIR")
F=$(@MKT@ -t)
FIX
runm "$TMP/option-args.sh"
eq "$RC" 1 "an option that chooses a directory or a suffix is not a template"
for n in 2 3 4 5 6 7; do
    has "$OUT" "option-args.sh:$n:" "line $n is reported"
done
eq "$(printf '%s\n' "$OUT" | grep -c .)" 6 "and nothing else is"

# The same options with a TEMPLATE beside them: the producer named it, and the
# option's own argument must not be mistaken for that name.
mk "$TMP/option-args-templated.sh" <<'FIX'
#!/usr/bin/env bash
A=$(@MKT@ --suffix=.json "${TMPDIR:-/tmp}/gctk-thing.XXXXXX")
B=$(@MKT@ --suffix .json gctk-thing.XXXXXX)
C=$(@MKT@ --tmpdir=/var/tmp gctk-thing.XXXXXX)
D=$(@MKT@ -p /var/tmp gctk-thing.XXXXXX)
E=$(@MKT@ -dp /var/tmp gctk-thing.XXXXXX)
F=$(@MKT@ --tmpdir gctk-thing.XXXXXX)
FIX
runm "$TMP/option-args-templated.sh"
eq "$RC" 0 "a template beside the option argument is still a chosen name"
eq "$OUT" "" "a clean file prints nothing"

echo "── mktemp-untemplated: redirects and inline comments end the operands ──"

# A redirect and an inline comment are not templates. A redirect's fd number
# sits BEFORE its `<`/`>`, so a scan that dropped only the operator left the
# digit behind (`2` from `2>/dev/null`) and it read as a phantom operand — the
# bare call passed. A `#` opens a comment through end of line the same way.
# Both spellings appear on the real call sites this rule guards.
mk "$TMP/redirects-comments.sh" <<'FIX'
#!/usr/bin/env bash
A=$(@MKT@ 2>/dev/null)
B=$(@MKT@ -q -d 2>err)
C=$(@MKT@ 2>&1)
D=$(@MKT@ -d 3</dev/null)
E=$(@MKT@ >/tmp/out)
F=$(@MKT@ -d 2>/dev/null || printf '')
G=$(@MKT@ -p /var/tmp 2>/dev/null)
@MKT@ # trailing comment
FIX
runm "$TMP/redirects-comments.sh"
eq "$RC" 1 "a redirect or an inline comment does not stand in for a template"
for n in 2 3 4 5 6 7 8 9; do
    has "$OUT" "redirects-comments.sh:$n:" "line $n is reported"
done
eq "$(printf '%s\n' "$OUT" | grep -c .)" 8 "and nothing else is"

# The same redirects and comments beside a chosen name stay clean: the fd
# number and the comment are stripped, and the template that survives is seen.
mk "$TMP/redirects-comments-templated.sh" <<'FIX'
#!/usr/bin/env bash
A=$(@MKT@ "${TMPDIR:-/tmp}/gctk-thing.XXXXXX" 2>/dev/null)
B=$(@MKT@ -d "${TMPDIR:-/tmp}/gctk-thing.XXXXXX" 2>/dev/null || printf '')
C=$(@MKT@ -t gctk-thing.XXXXXX 2>&1)
D=$(@MKT@ "${TMPDIR:-/tmp}/gctk-thing.XXXXXX" >/tmp/out)
@MKT@ "${TMPDIR:-/tmp}/gctk-thing.XXXXXX"  # trailing comment
FIX
runm "$TMP/redirects-comments-templated.sh"
eq "$RC" 0 "a chosen name beside a redirect or a comment is clean"
eq "$OUT" "" "a clean file prints nothing"

echo "── mktemp-untemplated: an assignment prefix is still a command ──"

# `VAR=val mktemp` runs mktemp with VAR set for that one command. It is a
# command start the head-of-line-and-separator recognizer walked past, so the
# rule read it as data and let a bare, unattributable allocation through.
mk "$TMP/assign-prefix.sh" <<'FIX'
#!/usr/bin/env bash
TMPDIR=/var/tmp @MKT@ -d
A=1 B=2 @MKT@
FIX
runm "$TMP/assign-prefix.sh"
eq "$RC" 1 "an assignment-prefixed call is a call"
has "$OUT" "assign-prefix.sh:2:" "a single assignment before the command is reported"
has "$OUT" "assign-prefix.sh:3:" "a run of assignment words before it is reported"
eq "$(printf '%s\n' "$OUT" | grep -c .)" 2 "and nothing else is"

# The same prefix in front of a chosen name is clean: the assignment is not an
# operand, so it must not be mistaken for the template.
mk "$TMP/assign-prefix-templated.sh" <<'FIX'
#!/usr/bin/env bash
TMPDIR=/var/tmp @MKT@ "${TMPDIR:-/tmp}/gctk-thing.XXXXXX"
FIX
runm "$TMP/assign-prefix-templated.sh"
eq "$RC" 0 "a chosen name behind an assignment prefix is clean"
eq "$OUT" "" "a clean file prints nothing"

echo "── mktemp-untemplated: more than one call on a line ──"

# Each call is judged on its own argument list. A greedy scan that read only the
# last call on a line let a templated call vouch for a bare one beside it,
# whichever order they fell in.
mk "$TMP/two-calls.sh" <<'FIX'
#!/usr/bin/env bash
A=$(@MKT@); B=$(@MKT@ "${TMPDIR:-/tmp}/gctk-two.XXXXXX")
C=$(@MKT@ "${TMPDIR:-/tmp}/gctk-two.XXXXXX") || D=$(@MKT@)
FIX
runm "$TMP/two-calls.sh"
eq "$RC" 1 "a bare call beside a templated one is still reported"
has "$OUT" "two-calls.sh:2:" "the bare call before a templated one is found"
has "$OUT" "two-calls.sh:3:" "the bare call after a templated one is found"
eq "$(printf '%s\n' "$OUT" | grep -c .)" 2 "and each such line is reported once"

mk "$TMP/two-calls-templated.sh" <<'FIX'
#!/usr/bin/env bash
A=$(@MKT@ "${TMPDIR:-/tmp}/gctk-a.XXXXXX"); B=$(@MKT@ "${TMPDIR:-/tmp}/gctk-b.XXXXXX")
FIX
runm "$TMP/two-calls-templated.sh"
eq "$RC" 0 "two chosen names on one line are clean"
eq "$OUT" "" "a clean file prints nothing"

echo "── mktemp-untemplated: scope ──"

mk "$TMP/prose.md" <<'FIX'
Reproduce with:
```bash
D=$(@MKT@ -d)
```
FIX
runm "$TMP/prose.md"
eq "$RC" 0 "a fenced block in Markdown is documentation, not a recipe"

mk "$TMP/snippet.md" <<'FIX'
# >>> the-check
D=$(@MKT@ -d)
# <<< the-check
FIX
runm "$TMP/snippet.md"
eq "$RC" 1 "a marker-fenced snippet in Markdown is lifted and run, so it is scanned"
has "$OUT" "snippet.md:2:" "and the finding names the line inside the fence"

mk "$TMP/formula.toml" <<'FIX'
description = """
Prose that mentions @MKT@ without running it.
```bash
D=$(@MKT@ -d)
```
"""
FIX
runm "$TMP/formula.toml"
eq "$RC" 1 "a fenced recipe in a formula is scanned"
has "$OUT" "formula.toml:4:" "the fenced line is the finding"
hasnt "$OUT" "formula.toml:2:" "the prose line above it is not"

# A detector script is reachable code the runner executes, so a real bare call
# in one is a finding like any file. Only mktemp-untemplated.sh is exempt — its
# matching logic names the command in case patterns a text scanner cannot tell
# from a call.
mkdir -p "$TMP/lint-learned.d"
cp "$TMP/bare.sh" "$TMP/lint-learned.d/other-detector.sh"
runm "$TMP/lint-learned.d/other-detector.sh"
eq "$RC" 1 "a real bare call in a detector script is reported"
has "$OUT" "other-detector.sh:2:" "and the finding names its line"

cp "$TMP/bare.sh" "$TMP/lint-learned.d/mktemp-untemplated.sh"
runm "$TMP/lint-learned.d/mktemp-untemplated.sh"
eq "$RC" 0 "the mktemp detector itself is exempt — it spells the command in its own patterns"

mk "$TMP/lint-learned.d/prose-detector.sh" <<'FIX'
#!/usr/bin/env bash
# a bare @MKT@ -d here would leak; this line is prose
FIXTEXT='fix: @MKT@ -d "${TMPDIR:-/tmp}/gctk-x.XXXXXX"'
D=$(@MKT@ "${TMPDIR:-/tmp}/gctk-clean.XXXXXX")
FIX
runm "$TMP/lint-learned.d/prose-detector.sh"
eq "$RC" 0 "comments, quoted fix text, and a templated call in a scanned detector stay clean"

runm "$TMP/does-not-exist.sh"
eq "$RC" 0 "a path that is not a file drops out"

echo "── mktemp-untemplated: executable wrappers ──"

# A wrapper runs the command that follows it, so a bare call behind one is
# still an untemplated allocation. A recognizer that only knows the head of a
# line and a separator leaves the rule fail-open for every wrapped spelling.
mk "$TMP/wrapped.sh" <<'FIX'
#!/usr/bin/env bash
command @MKT@ -d
env TMPDIR=/var/tmp @MKT@ -d
time @MKT@ -d
exec @MKT@ -d
nohup @MKT@ -d
timeout 5 @MKT@ -d
FIX
runm "$TMP/wrapped.sh"
eq "$RC" 1 "a bare call behind an executable wrapper is still a call"
for n in 2 3 4 5 6 7; do
    has "$OUT" "wrapped.sh:$n:" "line $n is reported"
done
eq "$(printf '%s\n' "$OUT" | grep -c .)" 6 "and nothing else is"

# The same wrappers in front of a chosen name stay clean, and `command -v`/`-V`
# look a name up without running it, so the operand is data, not a call.
mk "$TMP/wrapped-templated.sh" <<'FIX'
#!/usr/bin/env bash
command @MKT@ "${TMPDIR:-/tmp}/gctk-x.XXXXXX"
env TMPDIR=/var/tmp @MKT@ -d "${TMPDIR:-/tmp}/gctk-x.XXXXXX"
time @MKT@ -t gctk-x.XXXXXX
command -v @MKT@
command -V @MKT@
FIX
runm "$TMP/wrapped-templated.sh"
eq "$RC" 0 "a chosen name behind a wrapper, and a command -v/-V lookup, are clean"
eq "$OUT" "" "a clean file prints nothing"

# An option a wrapper takes with a separate word, and timeout's own DURATION
# operand, are consumed with it — otherwise the operand stays in front of the
# real call and the wrapped bare mktemp reads as something else. timeout's
# duration can be a variable, so skipping only a leading digit left the ordinary
# spellings fail-open.
mk "$TMP/wrapped-option-args.sh" <<'FIX'
#!/usr/bin/env bash
env -u TMPDIR @MKT@ -d
timeout "$CALL_TIMEOUT" @MKT@ -d
timeout $CALL_TIMEOUT @MKT@ -d
timeout --kill-after 1s 5s @MKT@ -d
timeout -s TERM 5 @MKT@ -d
FIX
runm "$TMP/wrapped-option-args.sh"
eq "$RC" 1 "a wrapper option argument or a variable timeout duration does not mask the call"
for n in 2 3 4 5 6; do
    has "$OUT" "wrapped-option-args.sh:$n:" "line $n is reported"
done
eq "$(printf '%s\n' "$OUT" | grep -c .)" 5 "and nothing else is"

# The same spellings in front of a chosen name stay clean: the option argument
# and the duration must not be mistaken for the template.
mk "$TMP/wrapped-option-args-templated.sh" <<'FIX'
#!/usr/bin/env bash
env -u TMPDIR @MKT@ -d "${TMPDIR:-/tmp}/gctk-x.XXXXXX"
timeout "$CALL_TIMEOUT" @MKT@ -d "${TMPDIR:-/tmp}/gctk-x.XXXXXX"
timeout --kill-after 1s 5s @MKT@ -t gctk-x.XXXXXX
FIX
runm "$TMP/wrapped-option-args-templated.sh"
eq "$RC" 0 "a chosen name behind a wrapper option argument or duration is clean"
eq "$OUT" "" "a clean file prints nothing"

echo "── mktemp-untemplated: quoted strings are data ──"

# A separator or the word inside a string literal is data the shell passes on,
# not a command. Treating it as one blocks unrelated shell changes on a false
# positive, since any detector finding fails the gate.
mk "$TMP/quoted.sh" <<'FIX'
#!/usr/bin/env bash
printf "literal; @MKT@ -d"
printf 'literal; @MKT@ -d'
echo "$x; @MKT@ -d"
FIX
runm "$TMP/quoted.sh"
eq "$RC" 0 "a separator and a call inside a quoted string are not a command"
eq "$OUT" "" "a clean file prints nothing"

# A command substitution runs even inside double quotes, so a bare call there
# is still found — collapsing quoted spans must not swallow it.
mk "$TMP/quoted-substitution.sh" <<'FIX'
#!/usr/bin/env bash
E="$(@MKT@ -d)"
FIX
runm "$TMP/quoted-substitution.sh"
eq "$RC" 1 "a bare call in a substitution inside double quotes is still a call"
has "$OUT" "quoted-substitution.sh:2:" "and the finding names its line"

echo "── mktemp-untemplated: here-doc bodies are data ──"

# The lines of a here-doc are fed to a command as input, not run, so a bare
# call in the body is not an allocation. The line after the terminator is
# ordinary code again. `<<-` and a plain `<<` both open a body.
mk "$TMP/heredoc.sh" <<'FIX'
#!/usr/bin/env bash
cat <<DOC
@MKT@ -d
DOC
cat <<-'END'
@MKT@ -d
END
@MKT@ -d
FIX
runm "$TMP/heredoc.sh"
eq "$RC" 1 "a here-doc body is not scanned, but code after the terminator is"
has "$OUT" "heredoc.sh:8:" "the real call after the here-docs is reported"
hasnt "$OUT" "heredoc.sh:3:" "the plain here-doc body is not"
hasnt "$OUT" "heredoc.sh:6:" "the <<- here-doc body is not"
eq "$(printf '%s\n' "$OUT" | grep -c .)" 1 "and nothing else is"

# A `<<WORD` written inside a quoted string is data, not shell syntax, so it
# must not open a here-doc and swallow the real code after it. Reading the
# opener before quoted spans were accounted for left the rule fail-open here.
mk "$TMP/heredoc-in-quotes.sh" <<'FIX'
#!/usr/bin/env bash
printf 'cat <<EOF\n'
@MKT@ -d
FIX
runm "$TMP/heredoc-in-quotes.sh"
eq "$RC" 1 "a <<EOF mention inside a quoted string does not open a here-doc"
has "$OUT" "heredoc-in-quotes.sh:3:" "so the real bare call after it is reported"

# A terminator quoted to disable body expansion is still a real opener, and its
# body is still data — the fix must not lose that case while gaining the one above.
mk "$TMP/heredoc-quoted-term.sh" <<'FIX'
#!/usr/bin/env bash
cat <<'EOF'
@MKT@ -d
EOF
@MKT@ -d
FIX
runm "$TMP/heredoc-quoted-term.sh"
eq "$RC" 1 "a quoted here-doc terminator still opens a body that is skipped"
has "$OUT" "heredoc-quoted-term.sh:5:" "the real call after the here-doc is reported"
hasnt "$OUT" "heredoc-quoted-term.sh:3:" "the body of the quoted-terminator here-doc is not"

echo "── mktemp-untemplated: line continuations ──"

# A `\`-newline joins two physical lines into one command before the shell
# splits it, so `@MKT@ \` then `-d` runs as `@MKT@ -d`. Scanned a line at a
# time the trailing `\` reads as a surviving template operand and the bare
# continued call goes clean; the scanner folds continuations first so the whole
# call is judged at once, and reports it at the line the call opened on.
mk "$TMP/continued-bare.sh" <<'FIX'
#!/usr/bin/env bash
D=$(@MKT@ \
   -d)
E=$(@MKT@ \
   -q \
   -d)
FIX
runm "$TMP/continued-bare.sh"
eq "$RC" 1 "a bare call split across a line continuation is still a call"
has "$OUT" "continued-bare.sh:2:" "the single-continuation call is reported where it opened"
has "$OUT" "continued-bare.sh:4:" "the twice-continued call is reported where it opened"
eq "$(printf '%s\n' "$OUT" | grep -c .)" 2 "and nothing else is"

# The same calls with a template past the continuation stay clean: folding must
# reveal the chosen name, not invent a finding.
mk "$TMP/continued-templated.sh" <<'FIX'
#!/usr/bin/env bash
A=$(@MKT@ \
   "${TMPDIR:-/tmp}/gctk-x.XXXXXX")
B=$(@MKT@ \
   -d \
   "${TMPDIR:-/tmp}/gctk-y.XXXXXX")
FIX
runm "$TMP/continued-templated.sh"
eq "$RC" 0 "a chosen name past a continuation is clean"
eq "$OUT" "" "a clean file prints nothing"

# `\\` at a line's end is an escaped literal backslash, not a continuation: the
# line does not fold, so a real bare call on the next line is judged on its own
# and still found. A fold that keyed off any trailing backslash would swallow
# that call and hide it.
mk "$TMP/continued-escaped.sh" <<'FIX'
#!/usr/bin/env bash
echo done \\
@MKT@ -d
FIX
runm "$TMP/continued-escaped.sh"
eq "$RC" 1 "an escaped trailing backslash does not fold the next line away"
has "$OUT" "continued-escaped.sh:3:" "so the real bare call after it is reported"
eq "$(printf '%s\n' "$OUT" | grep -c .)" 1 "and nothing else is"

# The recipe surfaces fold continuations too: a bare call split across lines in
# a formula recipe or a marker-fenced snippet is run verbatim and is a finding.
mk "$TMP/continued.toml" <<'FIX'
description = """
```bash
D=$(@MKT@ \
   -d)
```
"""
FIX
runm "$TMP/continued.toml"
eq "$RC" 1 "a continued bare call in a formula recipe is scanned as one call"
has "$OUT" "continued.toml:3:" "and reported where it opened"

mk "$TMP/continued-clean.toml" <<'FIX'
description = """
```bash
A=$(@MKT@ \
   "${TMPDIR:-/tmp}/gctk-x.XXXXXX")
```
"""
FIX
runm "$TMP/continued-clean.toml"
eq "$RC" 0 "a continued chosen name in a recipe is clean"
eq "$OUT" "" "a clean file prints nothing"

mk "$TMP/continued.md" <<'FIX'
# >>> the-check
D=$(@MKT@ \
   -d)
# <<< the-check
FIX
runm "$TMP/continued.md"
eq "$RC" 1 "a continued bare call in a marker-fenced snippet is scanned as one call"
has "$OUT" "continued.md:2:" "and reported where it opened"

# ── doc-filing ──────────────────────────────────────────────────────────
#
# The detector reads paths relative to the repository root, so every run
# starts in a fixture root.
DET_DF="$HERE/lint-learned.d/doc-filing.sh"
[ -x "$DET_DF" ] || { echo "no detector at $DET_DF"; exit 1; }
DF="$TMP/doc-filing"
mkdir -p "$DF"
rundf() { OUT="$(cd "$DF" && "$DET_DF" "$@" 2>&1)"; RC=$?; }
# page <path> — write a fixture page from stdin under the fixture root.
page() { mkdir -p "$DF/$(dirname "$1")" && cat > "$DF/$1"; }

echo "── doc-filing: what is a finding ──"

page docs/new.md <<'MD'
---
name: New
description: A central page that never states its charter.
---

# New
MD
page docs/topic/nested.md <<'MD'
# Nested
MD
page docs/fenced.md <<'MD'
# Fenced

```markdown
## Scope
```
MD
page docs/long-fence.md <<'MD'
# A fence opened by four backticks

````markdown
```
## Scope
```
````
MD
page docs/deeper.md <<'MD'
# Deeper

### Scope
MD
page docs/longer.md <<'MD'
## Scope and history
MD
page docs/empty.md < /dev/null
page specs/tk-a/notes.md <<'MD'
# Notes with no frontmatter
MD
page specs/tk-a/name-only.md <<'MD'
---
name: Name only
---
MD
page specs/tk-a/blank.md <<'MD'
---
description: ""
---
MD
page specs/tk-a/null.md <<'MD'
---
description: ~
---
MD
page specs/tk-a/empty-fold.md <<'MD'
---
description: >
name: A folded value with no lines under it
---
MD
page specs/tk-a/unclosed.md <<'MD'
---
description: The block never closes, so it is not frontmatter.
MD
page specs/tk-a/late.md <<'MD'
# A title first

---
description: Frontmatter opens the page or it is not frontmatter.
---
MD
page specs/tk-a/nested-key.md <<'MD'
---
meta:
  description: Only a top-level key counts.
---
MD
page specs/tk-a/deep/er/notes.md <<'MD'
# Deep
MD
DF_NO_SCOPE=(docs/new.md docs/topic/nested.md docs/fenced.md docs/long-fence.md docs/deeper.md
    docs/longer.md)
DF_NO_DESC=(specs/tk-a/notes.md specs/tk-a/name-only.md specs/tk-a/blank.md specs/tk-a/null.md
    specs/tk-a/empty-fold.md specs/tk-a/unclosed.md specs/tk-a/late.md specs/tk-a/nested-key.md
    specs/tk-a/deep/er/notes.md)
# docs/empty.md is named only as ./docs/empty.md, and docs/new.md both ways.
rundf "${DF_NO_SCOPE[@]}" "${DF_NO_DESC[@]}" ./docs/empty.md ./docs/new.md
eq "$RC" 1 "a page missing its tier's part exits 1"
for p in "${DF_NO_SCOPE[@]}" docs/empty.md; do
    has "$OUT" "$p:1: no \"## Scope\" section" "$p is reported for a missing Scope"
done
for p in "${DF_NO_DESC[@]}"; do
    has "$OUT" "$p:1: no frontmatter description" "$p is reported for a missing description"
done
eq "$(printf '%s\n' "$OUT" | grep -c .)" 16 "each page is reported once, whatever spelling named it, and nothing else is"
has "$OUT" "specs/<bead-id>/" "a missing Scope names the other home a page can have"
has "$OUT" "\"Inside docs/\"" "and points at the placement rule"
has "$OUT" "(learned rule: doc-filing)" "the finding names the rule"

echo "── doc-filing: what is not ──"

page docs/good.md <<'MD'
---
name: Good
description: A central page with its charter.
---

# Good

## Scope

**Mandate.** What the page owns.
MD
page docs/bare.md <<'MD'
# Bare

A description is encouraged on a docs/ page, not required.

## Scope
MD
page docs/closing-hashes.md <<'MD'
## Scope ##
MD
page docs/after-fence.md <<'MD'
~~~sh
echo "a fence that closes"
~~~

## Scope
MD
page docs/rule-first.md <<'MD'
---
A page that opens with a rule it never closes has no frontmatter.

## Scope
MD
page docs/inline-code.md <<'MD'
`code` at the start of a line opens no fence.

## Scope
MD
page specs/tk-b/plain.md <<'MD'
---
name: Plain
description: Why the page exists.
---
MD
page specs/tk-b/folded.md <<'MD'
---
description: >-
  A folded value on the lines below its key.
---
MD
page specs/tk-b/next-line.md <<'MD'
---
description:
  A plain value that starts on the next line.
---
MD
page specs/tk-b/quoted.md <<'MD'
---
description: 'Quoted: a colon inside.'
---
MD
page specs/tk-b/no-scope.md <<'MD'
---
description: A spec page needs no Scope section.
---
MD
printf -- '---\r\ndescription: Written with CRLF line ends.\r\n---\r\n\r\n## Scope\r\n' > "$DF/specs/tk-b/crlf.md"
cp "$DF/specs/tk-b/crlf.md" "$DF/docs/crlf.md"
page docs/notes.txt <<'MD'
not markdown
MD
page README.md <<'MD'
# Outside both tiers
MD
page services/helm/docs/guide.md <<'MD'
# A docs directory below the root is not the central tier
MD
page generated/out.md <<'MD'
# Generated
MD
DF_GOOD=(docs/good.md docs/bare.md docs/closing-hashes.md docs/after-fence.md docs/rule-first.md
    docs/inline-code.md docs/crlf.md
    specs/tk-b/plain.md specs/tk-b/folded.md specs/tk-b/next-line.md specs/tk-b/quoted.md
    specs/tk-b/no-scope.md specs/tk-b/crlf.md)
rundf "${DF_GOOD[@]}" docs/notes.txt README.md services/helm/docs/guide.md generated/out.md docs/absent.md
eq "$RC" 0 "pages carrying their tier's part, and paths outside the tiers, are clean"
eq "$OUT" "" "a clean run prints nothing"

echo "── doc-filing: a check that cannot read says so ──"

chmod 000 "$DF/docs/good.md"
if [ -r "$DF/docs/good.md" ]; then
    ok "an unreadable page (not exercised: this user can read anything)"
else
    rundf docs/good.md docs/new.md
    eq "$RC" 2 "an unreadable page is an error, never a pass"
    has "$OUT" "docs/good.md: cannot read it" "and the page is named"
    has "$OUT" "docs/new.md:1: no \"## Scope\"" "the readable pages are still checked"
fi
chmod 644 "$DF/docs/good.md"

mkdir -p "$TMP/doc-filing-bin"
printf '#!/bin/sh\nexit 3\n' > "$TMP/doc-filing-bin/awk"
chmod +x "$TMP/doc-filing-bin/awk"
OUT="$(cd "$DF" && PATH="$TMP/doc-filing-bin:$PATH" "$DET_DF" docs/new.md 2>&1)"; RC=$?
eq "$RC" 2 "a scan that fails is an error, never a pass"
has "$OUT" "the page scan failed" "and says so"

echo "── zsh-colon-modifier: what is a finding ──"

# The detector is path-scoped to agent-run surfaces, so fixtures are planted at
# matching paths under a root of their own. The shapes are spelled literally:
# this test file is not one of those paths, so the runner never reads it for
# this rule.
DET_ZC="$HERE/lint-learned.d/zsh-colon-modifier.sh"
[ -x "$DET_ZC" ] || { echo "no detector at $DET_ZC"; exit 1; }
runz() { OUT="$("$DET_ZC" "$@" 2>&1)"; RC=$?; }
ZC="$TMP/zc"
SKILL="$ZC/skills/s/SKILL.md"
mkdir -p "$ZC/formulas" "$ZC/agents/a" "$ZC/packs/k/agents/b" \
         "$ZC/template-fragments" "$ZC/skills/s" "$ZC/docs"

# Every in-scope surface is scanned: a formula TOML's description, agent prompt
# templates at the top level and under packs/, startup fragments, and skills.
cat > "$ZC/formulas/f.toml" <<'FIX'
description = """
```bash
git show "$REV:review-checks.toml"
```
"""
FIX
for p in agents/a/prompt.template.md packs/k/agents/b/prompt.template.md \
         template-fragments/frag.template.md skills/s/SKILL.md; do
    cat > "$ZC/$p" <<'FIX'
```bash
git show "$REV:review-checks.toml"
```
FIX
done
runz "$ZC/formulas/f.toml" "$ZC/agents/a/prompt.template.md" \
     "$ZC/packs/k/agents/b/prompt.template.md" \
     "$ZC/template-fragments/frag.template.md" "$SKILL"
eq "$RC" 1 "an unbraced modifier in any in-scope surface is a finding"
has "$OUT" "formulas/f.toml:3:" "a formula TOML is scanned"
has "$OUT" "agents/a/prompt.template.md:2:" "a top-level agent prompt is scanned"
has "$OUT" "packs/k/agents/b/prompt.template.md:2:" "a pack agent prompt is scanned"
has "$OUT" "template-fragments/frag.template.md:2:" "a startup fragment is scanned"
has "$OUT" "skills/s/SKILL.md:2:" "a skill is scanned"
has "$OUT" 'unbraced $REV:r' "the finding names the expansion and its modifier"
has "$OUT" 'write ${REV}:r' "the finding names the fix"
has "$OUT" "zsh-colon-modifier" "the finding names the rule"

# Each modifier letter rewrites on its own, and g, w and f prefix a run of
# them. One line per shape, so the count proves none is missed or doubled.
{
    echo '```bash'
    for L in a c e h l q r s t u A P Q; do printf 'echo "$V:%sord"\n' "$L"; done
    for P in ga wh fr gwt; do printf 'echo "$V:%sx"\n' "$P"; done
    echo '```'
} > "$SKILL"
runz "$SKILL"
eq "$RC" 1 "the modifier letters are findings"
eq "$(printf '%s\n' "$OUT" | grep -c .)" 17 "each modifier letter and prefixed run is reported once"
has "$OUT" 'unbraced $V:gwt' "a prefixed run is reported with the modifier it prefixes"

# Every context zsh expands in, one line each. The second line of a multi-line
# double-quoted string, an unquoted heredoc body, and the line after a quoted
# heredoc closes are each read in the context they really have. A `#` inside a
# word opens no comment. The sh and shell tags are shell too.
cat > "$SKILL" <<'FIX'
```bash
echo $V:hello
X=$V:hello
echo "$V:hello"
echo "$(printf '%s' "$V:hello")"
echo `echo $V:hello`
echo "'$V:hello'"
cat <<< "$V:hello"
KEY="pr:$REPO_SLUG#$N:comment:$CID"
echo pr:$REPO_SLUG#$N:comment
git fetch origin "+refs/heads/$BRANCH:refs/remotes/origin/$BRANCH"
echo "$1:h"
echo "$12:h"
echo "$?:h"
echo "first
second $V:hello"
cat <<EOF
body '$V:hello'
EOF
cat <<'EOF'
quoted
EOF
echo after $V:hello
echo "$V:hello" "$V:hello"
```
```sh
echo $V:hello
```
```shell
echo $V:hello
```
FIX
runz "$SKILL"
eq "$RC" 1 "every expanding context is a finding"
for n in 2 3 4 5 6 7 8 9 10 11 12 13 14 16 18 23 24 27 30; do
    has "$OUT" "SKILL.md:$n:" "SKILL.md line $n is reported"
done
eq "$(printf '%s\n' "$OUT" | grep -c .)" 19 "nothing else is, and a line with two expansions is reported once"
has "$OUT" "SKILL.md:10: unbraced \$N:c" "a # inside an unquoted word opens no comment"
has "$OUT" 'unbraced $12:h' "a multi-digit positional parameter is read whole"

# A formula TOML is read through its basic-string escapes: `\\` there is one
# backslash, which escapes the `$` after it. The same bytes in markdown are an
# escaped backslash, and the expansion after them is live.
cat > "$ZC/formulas/esc.toml" <<'FIX'
description = """
```bash
echo \\$V:hello
```
"""
FIX
printf '%s\n' '```bash' 'echo \\$V:hello' '```' > "$SKILL"
runz "$ZC/formulas/esc.toml"
eq "$RC" 0 "an escaped dollar in a formula TOML is not a finding"
runz "$SKILL"
eq "$RC" 1 "the same bytes in markdown escape the backslash, not the dollar"

echo "── zsh-colon-modifier: what is not ──"

# Letters zsh keeps, characters that are not modifiers, braced names, and every
# context that does not expand. F and W read a delimited argument and are not
# flagged.
cat > "$SKILL" <<'FIX'
```bash
echo "$V:d $V:m $V:b $V:x $V:p $V:go $V:wx $V:fo $V:String $V:Feature $V:Worker"
echo "$V:- $V:= $V:+ $V:? $V:$X $V:443 $V:/ $V::h $V:"
echo "${V}:hello ${V:-x}:hello"
echo '$V:hello'
gh api graphql -f query='query($owner:String!, $after:String) { x }'
jq -r '
  "$V:hello"
' f
echo $'$V:hello'
echo \$V:hello "\$V:hello"
# echo $V:hello
echo hi # $V:hello
echo "$(jq -r '$V:hello' f)"
cat <<'EOF'
$V:hello
EOF
cat <<"EOF"
$V:hello
EOF
cat <<\EOF
$V:hello
EOF
X="$(cat <<'BODY'
$V:hello
BODY
)"
echo $(( N + 1 )):hello
```
FIX
runz "$SKILL"
eq "$RC" 0 "kept letters, non-modifiers, braced names and non-expanding contexts are not findings"
eq "$OUT" "" "and nothing is printed"

# The terminator of a <<- heredoc may be tab-indented. The quoted body ends
# there, so the line after it is scanned again.
printf '```bash\ncat <<-%sEOF%s\n\t$V:hello\n\tEOF\necho after $V:hello\n```\n' "'" "'" > "$SKILL"
runz "$SKILL"
eq "$RC" 1 "the line after a tab-indented terminator is scanned"
has "$OUT" "SKILL.md:5:" "and reported"
eq "$(printf '%s\n' "$OUT" | grep -c .)" 1 "while the quoted body stays quiet"

# Only a fence tagged as shell is read. Untagged, text and zsh fences, and prose
# outside any fence, are not.
cat > "$SKILL" <<'FIX'
```
echo $V:hello
```
```text
echo $V:hello
```
```zsh
echo $V:hello
```
not fenced: echo $V:hello
FIX
runz "$SKILL"
eq "$RC" 0 "untagged, text and zsh fences and unfenced prose are not read"

# Scripts run under bash, where the shape is literal. A doc off the runbook list
# may show a broken command as a counter-example. specs/, generated/ and
# base-snapshots/ are frozen or rendered, and lint-learned.d/ states the shapes.
mkdir -p "$ZC/assets/scripts" "$ZC/specs/b/formulas" \
         "$ZC/generated/seed-audit/agents/a" "$ZC/base-snapshots/x/formulas" \
         "$ZC/lint-learned.d/skills/s"
printf '#!/usr/bin/env bash\ngit show "$REV:review-checks.toml"\n' > "$ZC/assets/scripts/x.sh"
for p in docs/other-doc.md specs/b/formulas/f.toml \
         generated/seed-audit/agents/a/prompt.template.md \
         base-snapshots/x/formulas/f.toml lint-learned.d/skills/s/SKILL.md; do
    printf '```bash\ngit show "$REV:review-checks.toml"\n```\n' > "$ZC/$p"
done
runz "$ZC/assets/scripts/x.sh" "$ZC/docs/other-doc.md" "$ZC/specs/b/formulas/f.toml" \
     "$ZC/generated/seed-audit/agents/a/prompt.template.md" \
     "$ZC/base-snapshots/x/formulas/f.toml" "$ZC/lint-learned.d/skills/s/SKILL.md" \
     "$ZC/does-not-exist.md"
eq "$RC" 0 "scripts, unlisted docs, frozen and rendered trees, and missing paths are out of scope"
eq "$OUT" "" "and nothing is printed"

echo "── zsh-colon-modifier: a detector that cannot scan says so ──"

# A failed scan prints nothing, so on its output alone it would pass for a clean
# file.
mkdir -p "$ZC/broken-awk"
printf '#!/bin/sh\nexit 2\n' > "$ZC/broken-awk/awk"
chmod +x "$ZC/broken-awk/awk"
printf '```bash\necho $V:hello\n```\n' > "$SKILL"
OUT="$(PATH="$ZC/broken-awk:${PATH:-}" "$DET_ZC" "$SKILL" 2>&1)"; RC=$?
eq "$RC" 2 "a scan that fails exits 2"
has "$OUT" "cannot scan" "and names the file it could not scan"

echo "── zsh-colon-modifier: two shipped lines, unbraced in their context ──"

# Two lines a review skill once shipped unbraced, braced here, each after a
# quote, a heredoc and a command substitution the scanner has to read past.
# Put back the unbraced shape and both are found in that context; the braced
# fixture is clean.
BRACED="$ZC/skills/braced/SKILL.md"
MUT="$ZC/skills/unbraced/SKILL.md"
mkdir -p "$ZC/skills/braced" "$ZC/skills/unbraced"
cat > "$BRACED" <<'FIXTURE'
---
name: braced
description: a fixture
---

# Braced

```bash
INDEX=$(mktemp "${TMPDIR:-/tmp}/gctk-index.XXXXXX"); FOUND=""
for c in "$(git rev-parse --show-toplevel 2>/dev/null)" "${GC_RIG_ROOT:-}"; do
  [ -n "$c" ] && git -C "$c" cat-file -e "${REVIEWED_OID}^{commit}" 2>/dev/null || continue
  FOUND=none; git -C "$c" show "${REVIEWED_OID}:review-checks.toml" >"$INDEX" 2>/dev/null && FOUND=index; break
done
```

```bash
OBS_META=$(jq -nc --arg scope "repo:${GC_RIG:-unknown}" --arg prov "bead:${ANCHOR}:turn:$(date -u +%Y-%m-%d)" \
  '{task_kind: "observation", "obs.provenance": $prov}')
OBS_JSON=$(gc bd create "obs: a gap (bead:$ANCHOR)" -d "## Statement
<the gap>

## Quote
Triage on $ANCHOR at $REVIEWED_OID." --json)
```
FIXTURE
sed -e 's/"${REVIEWED_OID}:review-checks.toml"/"$REVIEWED_OID:review-checks.toml"/' \
    -e 's/bead:${ANCHOR}:turn:/bead:$ANCHOR:turn:/' "$BRACED" > "$MUT"
L1="$(grep -nF '"$REVIEWED_OID:review-checks.toml"' "$MUT" | cut -d: -f1)"
L2="$(grep -nF 'bead:$ANCHOR:turn:' "$MUT" | cut -d: -f1)"
if [ -n "$L1" ] && [ -n "$L2" ]; then
    ok "both lines are unbraced in the copy"
else
    bad "both lines are unbraced in the copy" "the braced lines were not found in $BRACED"
fi
runz "$MUT"
eq "$RC" 1 "the unbraced lines are findings"
has "$OUT" "SKILL.md:$L1: unbraced \$REVIEWED_OID:r" "the index read is reported"
has "$OUT" "SKILL.md:$L2: unbraced \$ANCHOR:t" "the provenance key is reported"
eq "$(printf '%s\n' "$OUT" | grep -c .)" 2 "and nothing else in the skill is"
runz "$BRACED"
eq "$RC" 0 "the braced fixture is clean"

echo "── zsh-colon-modifier: a fence that ends with a quote still open ──"

# The shell, like the scan, reads the rest of a fence as part of a quote,
# substitution or heredoc that opens in it and never closes, so a modifier
# there goes unseen. Each such fence is a finding at the line that opened the
# innermost one, naming the fence's last line, and the fence after it is read
# afresh. An apostrophe in an unquoted placeholder opens a quote this way, in a
# skill as in a formula TOML. Inside double quotes it is literal.
cat > "$SKILL" <<'FIX'
```bash
gc bd show <the PR's bead>
echo "$V:hello"
```
```bash
echo $V:hello
```
```bash
gc bd show "<the PR's bead>"
```
FIX
runz "$SKILL"
eq "$RC" 1 "an apostrophe in an unquoted placeholder is a finding"
has "$OUT" "SKILL.md:2: a '…' quote opened on this line is still open where the shell fence ends at line 4" \
    "at the placeholder's line, naming the fence's last line"
has "$OUT" "reword an unquoted <placeholder> whose apostrophe opened it" "and naming the fix"
hasnt "$OUT" "SKILL.md:3:" "the modifier inside the open quote is not reported"
has "$OUT" "SKILL.md:6: unbraced \$V:h" "the next fence is read afresh"
eq "$(printf '%s\n' "$OUT" | grep -c .)" 2 "and the placeholder inside double quotes is no finding"
printf '%s\n' 'description = """' '```bash' "gc bd show <the PR's bead>" '```' '"""' > "$ZC/formulas/open.toml"
runz "$ZC/formulas/open.toml"
eq "$RC" 1 "the same placeholder in a formula TOML is a finding"
has "$OUT" "formulas/open.toml:3: a '…' quote opened on this line" "at its line"

# Each frame and heredoc the scan keeps, left open, one fence each. A heredoc is
# reported at its command's line. A heredoc opened inside a substitution, and a
# substitution opened inside a heredoc's body, are each the innermost.
cat > "$SKILL" <<'FIX'
```bash
echo "unclosed
```
```bash
X=$(printf x
```
```bash
echo `printf x
```
```bash
echo ${V
```
```bash
echo $(( 1 +
```
```bash
echo $'unclosed
```
```bash
cat <<EOF
body
```
```bash
cat <<'EOF'
body
```
```bash
X="$(cat <<'BODY'
body
```
```bash
cat <<EOF
$(printf x
```
FIX
runz "$SKILL"
eq "$RC" 1 "a fence left open is a finding"
has "$OUT" 'SKILL.md:2: a "…" quote opened' 'an open "…" quote, at its line'
has "$OUT" 'SKILL.md:5: a $(…) substitution opened' 'an open $(…) substitution'
has "$OUT" 'SKILL.md:8: a `…` substitution opened' 'an open `…` substitution'
has "$OUT" 'SKILL.md:11: a ${…} expansion opened' 'an open ${…} expansion'
has "$OUT" 'SKILL.md:14: a $((…)) expansion opened' 'an open $((…)) expansion'
has "$OUT" "SKILL.md:17: a \$'…' quote opened" "an open \$'…' quote"
has "$OUT" 'SKILL.md:20: a heredoc opened' 'a heredoc with no terminator'
has "$OUT" 'SKILL.md:24: a heredoc opened' 'a quoted heredoc with no terminator'
has "$OUT" 'SKILL.md:28: a heredoc opened' 'a heredoc opened inside a substitution'
has "$OUT" 'SKILL.md:33: a $(…) substitution opened' 'a substitution opened inside a heredoc body'
eq "$(printf '%s\n' "$OUT" | grep -c .)" 10 "one finding for each fence"

# A fence with no closing line ends with its file.
printf '%s\n' '```bash' 'echo "unclosed' > "$SKILL"
runz "$SKILL"
has "$OUT" 'SKILL.md:2: a "…" quote opened on this line is still open where the shell fence ends at line 2' \
    "a fence left open to the end of its file is a finding"

# A fence indented in a list item is read without its own indentation, as
# markdown reads it, so a heredoc's terminator indented with the fence ends the
# heredoc, and the lines after it are scanned.
cat > "$SKILL" <<'FIX'
1. Write the file:

   ```bash
   cat > out.txt <<EOF
   hello $USER
   EOF
   echo done
   ```

2. Then:

   ```bash
   cat > out.txt <<'EOF'
   hello
   EOF
   echo $V:hello
   ```
FIX
runz "$SKILL"
has "$OUT" "SKILL.md:16: unbraced \$V:h" "the line after a heredoc indented with its fence is scanned"
eq "$(printf '%s\n' "$OUT" | grep -c .)" 1 "and neither heredoc is open where its fence ends"

echo "── zsh-colon-modifier: every real shell fence is scanned to its end ──"

# A canary expansion goes in before the closing line of every shell fence in
# every in-scope file of this checkout. The scan must reach each canary in a
# context that expands and report nothing else. A quote, heredoc or
# substitution the scanner misread would run past its real end and hide the
# canary, or expose text that never expands.
ZC_ROOT="$(cd "$HERE/.." && pwd)"
CAN="$ZC/canary"
mkdir -p "$CAN"
: > "$CAN/.want"
mutants=()
while IFS= read -r p; do
    case "$p" in
        specs/* | */specs/* | generated/* | */generated/* \
        | base-snapshots/* | */base-snapshots/*) continue ;;
        formulas/*.toml | */formulas/*.toml \
        | template-fragments/*.template.md | */template-fragments/*.template.md \
        | agents/*/prompt.template.md | */agents/*/prompt.template.md \
        | skills/*/SKILL.md | */skills/*/SKILL.md) ;;
        *) continue ;;
    esac
    mkdir -p "$(dirname "$CAN/$p")"
    awk -v want="$CAN/.want" -v m="$CAN/$p" '
        function shell_fence(l,   lang) {
            lang = l
            sub(/^[[:space:]]*```[[:space:]]*/, "", lang)
            sub(/[[:space:]].*$/, "", lang)
            return (lang == "bash" || lang == "sh" || lang == "shell")
        }
        /^[[:space:]]*```/ {
            if (inb) { print "echo $CANARY:hello"; n++; print m ":" n >> want; inb = 0 }
            else if (other) other = 0
            else if (shell_fence($0)) inb = 1
            else other = 1
        }
        { print; n++ }
    ' "$ZC_ROOT/$p" > "$CAN/$p"
    mutants+=("$CAN/$p")
done < <(git -C "$ZC_ROOT" ls-files)
sort "$CAN/.want" > "$CAN/.want.sorted"
"$DET_ZC" ${mutants[@]+"${mutants[@]}"} | cut -d: -f1,2 | sort > "$CAN/.got"
FENCES="$(grep -c . "$CAN/.want.sorted")"
if [ "$FENCES" -gt 0 ]; then
    ok "the checkout has shell fences to plant ($FENCES in ${#mutants[@]} files)"
else
    bad "the checkout has shell fences to plant" "no in-scope shell fence found under $ZC_ROOT"
fi
if cmp -s "$CAN/.want.sorted" "$CAN/.got"; then
    ok "every canary is reported, and nothing else"
else
    bad "every canary is reported, and nothing else" "$(diff "$CAN/.want.sorted" "$CAN/.got" | head -20)"
fi

if command -v zsh >/dev/null 2>&1; then
    echo "── zsh-colon-modifier: a finding is exactly what zsh rewrites ──"

    # zsh and bash run each snippet with the same values, and the detector must
    # report it exactly when the two print different text. F and W are left
    # out: what zsh prints for them is not stable from run to run.
    ZPRE='V=x1/y2.z3 N=7 CID=9 REPO_SLUG=o/r BRANCH=polecat/tk-a.b; set -- p1/q1.r1 a b c d e f g h i j k12/l.m; true'
    zcheck() {
        local z b want
        printf '```bash\n%s\n```\n' "$1" > "$SKILL"
        z="$(cd "$ZC" && zsh -f -c "$ZPRE"$'\n'"$1" < /dev/null 2>&1)"
        b="$(cd "$ZC" && bash -c "$ZPRE"$'\n'"$1" < /dev/null 2>&1)"
        if [ "$z" = "$b" ]; then want=0; else want=1; fi
        runz "$SKILL"
        [ "$RC" = "$want" ] || ZMISS="$ZMISS
        [detector exit $RC, zsh output differs: $want] $1"
    }
    ZMISS=""
    for L in a b c d e f g h i j k l m n o p q r s t u v w x y z \
             A B C D E G H I J K L M N O P Q R S T U V X Y Z; do
        zcheck "printf '%s\n' \"\$V:${L}ord\""
    done
    for L in a h q x; do zcheck "printf '%s\n' \$V:${L}ord"; done
    for P in g w f gw ff; do
        for L in a h s Q o d; do zcheck "printf '%s\n' \"\$V:${P}${L}z\""; done
    done
    eq "$ZMISS" "" "every letter and prefixed run is a finding exactly when zsh rewrites it"

    ZMISS=""
    snip=""
    while IFS= read -r line; do
        if [ "$line" = "--" ]; then zcheck "$snip"; snip=""; continue; fi
        snip="$snip${snip:+$'\n'}$line"
    done <<'CASES'
X=$V:hello; printf '%s\n' "$X"
--
printf '%s\n' "$(printf '%s' "$V:hello")"
--
printf '%s\n' `printf '%s' $V:hello`
--
printf '%s\n' "'$V:hello'"
--
cat <<< "$V:hello"
--
KEY="pr:$REPO_SLUG#$N:comment:$CID"; printf '%s\n' "$KEY"
--
printf '%s\n' "+refs/heads/$BRANCH:refs/remotes/origin/$BRANCH"
--
printf '%s\n' "$1:h" "$12:h"
--
true; printf '%s\n' "$?:h"
--
printf '%s\n' "first
second $V:hello"
--
cat <<EOF
body $V:hello '$V:hello'
EOF
--
case $V:hello in x1ello) echo M ;; *) echo L ;; esac
--
[[ $V:hello == x1ello ]] && echo M || echo L
--
printf '%s\n' ${V}:hello "${V:-x}:hello"
--
printf '%s\n' "$V:- $V:= $V:+ $V:$N $V:443 $V:/ $V::h $V:"
--
printf '%s\n' "$V:?"
--
printf '%s\n' '$V:hello' $'$V:hello' \$V:hello "\$V:hello"
--
printf '%s\n' "$(printf '%s' '$V:hello')"
--
printf '%s\n' '
$V:hello
'
--
printf '%s\n' hi # $V:hello
--
cat <<'EOF'
$V:hello
EOF
--
cat <<\EOF
$V:hello
EOF
--
X="$(cat <<'BODY'
$V:hello
BODY
)"; printf '%s\n' "$X"
--
printf '%s\n' $(( N + 1 )):hello
--
printf '%s\n' "pr:$REPO_SLUG#$N"
--
CASES
    eq "$ZMISS" "" "every context is a finding exactly when zsh rewrites it"
fi


echo "── bd-helper-in-scope: what is a finding ──"

# This detector's own subject is spelled with placeholders so the file that
# tests it is not itself a finding when the runner scans the whole tree:
# @J@ -> bd_json, @L@ -> bd_list, @LIB@ -> bd-lib.sh.
DET_BD="$HERE/lint-learned.d/bd-helper-in-scope.sh"
[ -x "$DET_BD" ] || { echo "no detector at $DET_BD"; exit 1; }
runbd() { OUT="$("$DET_BD" "$@" 2>&1)"; RC=$?; }
plantbd() { sed -e 's/@J@/bd_json/g' -e 's/@L@/bd_list/g' -e 's/@LIB@/bd-lib.sh/g' > "$1"; }

# A call to either helper with no definition and no library source dies at
# runtime.
plantbd "$TMP/dangling.sh" <<'FIX'
#!/usr/bin/env bash
out=$(@J@ show "$1")
@L@ --status open || true
FIX
runbd "$TMP/dangling.sh"
eq "$RC" 1 "a call with neither a def nor a source exits 1"
has "$OUT" "dangling.sh:2:" "the bd_json call is reported"
has "$OUT" "dangling.sh:3:" "the bd_list call is reported"
has "$OUT" "bd-helper-in-scope" "the finding names the rule"

# A call inside a double-quoted command substitution is a real runtime call —
# the surrounding quotes do not make it inert. Blanking the whole quoted span
# would miss it and leave the guard fail-open for the ordinary rows="$(...)"
# style.
plantbd "$TMP/quoted-cmdsub.sh" <<'FIX'
#!/usr/bin/env bash
rows="$(@L@ --status open)"
meta="$(@J@ show "$1")"
echo "$rows $meta"
FIX
runbd "$TMP/quoted-cmdsub.sh"
eq "$RC" 1 "a call inside a double-quoted command substitution is still a finding"
has "$OUT" "quoted-cmdsub.sh:2:" "the bd_list call in \"\$(...)\" is reported"
has "$OUT" "quoted-cmdsub.sh:3:" "the bd_json call in \"\$(...)\" is reported"

echo "── bd-helper-in-scope: what is not ──"

# Sourcing the library puts both helpers in scope.
plantbd "$TMP/sourced.sh" <<'FIX'
#!/usr/bin/env bash
_d="$(cd -- "$(dirname -- "${BASH_SOURCE[0]:-$0}")" && pwd)"
# shellcheck source=@LIB@
. "${GC_BD_LIB:-$_d/@LIB@}" || exit 1
out=$(@J@ show "$1")
rows=$(@L@ --status open) || true
FIX
runbd "$TMP/sourced.sh"
eq "$RC" 0 "a file that sources the library is clean"
eq "$OUT" "" "and prints nothing"

# A local definition puts that helper in scope — a purpose-built variant is not
# a finding.
plantbd "$TMP/defines.sh" <<'FIX'
#!/usr/bin/env bash
@L@() { run_bounded gc bd list "$@" --db "$RIG_DB" --json --limit 0; }
rows=$(@L@ --status open) || true
FIX
runbd "$TMP/defines.sh"
eq "$RC" 0 "a file that defines its own variant is clean"

# The name in a whole-line comment or a quoted string is prose, not a call.
plantbd "$TMP/prose.sh" <<'FIX'
#!/usr/bin/env bash
# @J@ swallows gc's exit through the pipe — a note, not a call
echo "use @L@ to read rows"
FIX
runbd "$TMP/prose.sh"
eq "$RC" 0 "a name in a comment or a string is not a call"

# A helper name passed as an argument inside a command substitution is not a
# call in command position — scanning the substitution's code must not
# over-report it.
plantbd "$TMP/cmdsub-arg.sh" <<'FIX'
#!/usr/bin/env bash
out="$(echo @L@ @J@)"
echo "$out"
FIX
runbd "$TMP/cmdsub-arg.sh"
eq "$RC" 0 "a helper name passed as an argument inside \$(...) is not a call"

# A definition line is not itself a call, even though the name is on it.
plantbd "$TMP/defonly.sh" <<'FIX'
#!/usr/bin/env bash
@J@() { gc bd "$@" --json; }
FIX
runbd "$TMP/defonly.sh"
eq "$RC" 0 "a definition is not read as a call to itself"

# Scope is per helper: a file that defines one but calls the other unscoped is
# flagged for exactly the dangling one.
plantbd "$TMP/mixed.sh" <<'FIX'
#!/usr/bin/env bash
@L@() { gc bd list "$@" --json; }
rows=$(@L@ --status open)
meta=$(@J@ show "$1")
FIX
runbd "$TMP/mixed.sh"
eq "$RC" 1 "one helper in scope, the other dangling, still fails"
has "$OUT" "bd_json" "the dangling helper is named"
hasnt "$OUT" "bd_list" "the in-scope helper is not"

# A shellcheck source directive is a comment, not a runtime source — it does not
# put the helper in scope.
plantbd "$TMP/directive-only.sh" <<'FIX'
#!/usr/bin/env bash
# shellcheck source=@LIB@
out=$(@J@ show "$1")
FIX
runbd "$TMP/directive-only.sh"
eq "$RC" 1 "a shellcheck source directive alone does not put the helper in scope"

# The detector ignores its own directory: the shapes are stated there.
mkdir -p "$TMP/lint-learned.d"
plantbd "$TMP/lint-learned.d/other-detector.sh" <<'FIX'
#!/usr/bin/env bash
out=$(@J@ show "$1")
FIX
runbd "$TMP/lint-learned.d/other-detector.sh"
eq "$RC" 0 "a file under lint-learned.d/ is skipped"

echo "── bd-notes-replace: what is a finding ──"

# Fixtures spell the flag @NOTES@ and a bare client @BD@, for the reason the
# other detectors use placeholders: the runner scans this file too, and a
# literal write here would be a finding against the test that proves it.
DET_NR="$HERE/lint-learned.d/bd-notes-replace.sh"
[ -x "$DET_NR" ] || { echo "no detector at $DET_NR"; exit 1; }
runnr() { OUT="$("$DET_NR" "$@" 2>&1)"; RC=$?; }
plantnr() { sed -e 's/@NOTES@/--notes/g' -e 's/@BD@/bd/g' > "$1"; }

# Every spelling a notes write takes in this pack, one per line.
plantnr "$TMP/replace.sh" <<'FIX'
#!/usr/bin/env bash
gc bd update "$X" @NOTES@ "done"
@BD@ update "$X" @NOTES@="done"
gc_bd update "$X" @NOTES@ "done"
gc bd --rig "$R" update "$X" @NOTES@ "done"
"$BIN/gc" bd update "$X" --status=open @NOTES@ "done"
OUT="$(gc bd update "$X" @NOTES@ "done" 2>&1)"
FIX
runnr "$TMP/replace.sh"
eq "$RC" 1 "a file that replaces notes exits 1"
for n in 2 3 4 5 6 7; do
    has "$OUT" "replace.sh:$n:" "line $n is reported"
done
eq "$(printf '%s\n' "$OUT" | grep -c .)" 6 "and nothing else is"
has "$OUT" "bd-notes-replace" "the finding names the rule"
has "$OUT" "fix: --append-notes" "the finding names the fix"

# A flag on a continued line belongs to the command it continues, and is
# reported where that command opens. A substitution between `update` and the
# flag is one word of the command, not its end.
plantnr "$TMP/continued.sh" <<'FIX'
#!/usr/bin/env bash
gc bd update "$X" \
    --set-metadata "at=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
    --status=open \
    @NOTES@ "done"
echo between
gc bd update "$X" --assignee="$(whoami)" @NOTES@ "$(cat <<EOF
the body
EOF
)"
gc bd update "$X" --set-metadata at=$(date -u +%s) @NOTES@ "done"
FIX
runnr "$TMP/continued.sh"
eq "$RC" 1 "continued and substituted writes are found"
has "$OUT" "continued.sh:2:" "a continued write is reported where it opens"
has "$OUT" "continued.sh:7:" "a write whose value is a here-doc substitution is reported"
has "$OUT" "continued.sh:11:" "an unquoted substitution before the flag does not end the command"
eq "$(printf '%s\n' "$OUT" | grep -c .)" 3 "and nothing else is"

# A formula recipe is run as written, so a fenced write is a finding and the
# same words in prose are not. A placeholder's stray quote in one fence does
# not carry into the next.
plantnr "$TMP/recipe.toml" <<'FIX'
description = """
Prose may say gc bd update {{issue}} @NOTES@ and it is not a finding.
```bash
gc bd update {{issue}} --set-metadata reason=<what's wrong>
```

```bash
gc bd update {{issue}} @NOTES@ "<summary>"
```
"""
FIX
runnr "$TMP/recipe.toml"
eq "$RC" 1 "a formula recipe that replaces notes exits 1"
has "$OUT" "recipe.toml:8:" "the fenced write is reported, past an unclosed quote in the fence before it"
eq "$(printf '%s\n' "$OUT" | grep -c .)" 1 "prose outside a fence is not"

# A prompt or fragment carries its recipes in plain fences, often indented
# under a list item, and in marker-fenced snippets.
plantnr "$TMP/prompt.md" <<'FIX'
Never write `gc bd update <id> @NOTES@`: it replaces the field.

1. Record the card:
   ```bash
   gc bd update <id> @NOTES@ "..."       # the first-reaction card
   ```

# >>> marked-snippet
gc bd update "$W" @NOTES@ "x"
# <<< marked-snippet
FIX
runnr "$TMP/prompt.md"
eq "$RC" 1 "a prompt recipe that replaces notes exits 1"
has "$OUT" "prompt.md:5:" "an indented fenced write is reported"
has "$OUT" "prompt.md:9:" "a marker-fenced write is reported"
eq "$(printf '%s\n' "$OUT" | grep -c .)" 2 "inline code in prose is not"

echo "── bd-notes-replace: what is not ──"

# Appends, other commands, and the shape stated as data: in a comment, a
# string, a multi-line string, a here-doc body, or a case pattern.
plantnr "$TMP/appends.sh" <<'FIX'
#!/usr/bin/env bash
# gc bd update "$X" @NOTES@ "done"   <- a commented-out write is prose
gc bd update "$X" --append-notes "done"   # never @NOTES@
gc bd update "$X" --append-notes "$(printf 'was %s' "$Y")"
gc bd create "title" @NOTES@ "a new bead has no notes to erase"
gc bd update "$X" --status=open; echo @NOTES@
gc bd update "$X" --status=open && printf '%s\n' @NOTES@
gc bd update "$X" @NOTES@-file findings.md
gc bd update "$X" --append-notes 'never @NOTES@ here, it replaces'
gc bd update "$X" --append-notes "never @NOTES@ here, it replaces"
echo "never run gc bd update X @NOTES@ y"
hasnt "$LOG" "bd update X @NOTES@" "a test that pins the shape holds it as data"
msg="first line
gc bd update X @NOTES@ y
last line"
cat <<'EOF'
gc bd update X @NOTES@ y
EOF
case "$1" in
    @NOTES@) shift; note="${1:-}" ;;
esac
FIX
runnr "$TMP/appends.sh"
eq "$RC" 0 "appends, other commands, comments, strings and here-doc bodies are clean"
eq "$OUT" "" "a clean file prints nothing"

echo "── bd-notes-replace: scope ──"

mkdir -p "$TMP/specs/tk-x" "$TMP/generated/agents" "$TMP/lint-learned.d"
cp "$TMP/replace.sh" "$TMP/specs/tk-x/repro.sh"
cp "$TMP/prompt.md" "$TMP/generated/agents/prompt.md"
cp "$TMP/replace.sh" "$TMP/lint-learned.d/other-detector.sh"
cp "$TMP/replace.sh" "$TMP/replace.go"
runnr "$TMP/specs/tk-x/repro.sh" "$TMP/generated/agents/prompt.md" \
    "$TMP/lint-learned.d/other-detector.sh" "$TMP/replace.go" "$TMP/does-not-exist.sh"
eq "$RC" 0 "specs/, generated/, the detector directory, other file types and missing paths are skipped"

echo "── bd-notes-replace: a detector that cannot scan says so ──"

# A scan that does not run reads every file as clean, so the detector must
# report itself broken rather than pass.
mkdir -p "$TMP/shim-awk"
printf '#!/usr/bin/env bash\nexit 1\n' > "$TMP/shim-awk/awk"
chmod +x "$TMP/shim-awk/awk"
OUT="$(PATH="$TMP/shim-awk:$PATH" "$DET_NR" "$TMP/replace.sh" 2>&1)"; RC=$?
eq "$RC" 2 "a failed scan exits 2, not 0 and not 1"
has "$OUT" "detector cannot scan it" "and says which file it could not scan"

echo "── formula-unquoted-for: what is a finding ──"

# This detector is PATH-SCOPED to the agent-executed surfaces, so fixtures are
# planted at paths that match that scope. The loop is spelled literally rather
# than through a placeholder because this test file is not one of those paths —
# the runner scanning the whole tree never scans it for this rule.
DET_FUF="$HERE/lint-learned.d/formula-unquoted-for.sh"
[ -x "$DET_FUF" ] || { echo "no detector at $DET_FUF"; exit 1; }
runf() { OUT="$("$DET_FUF" "$@" 2>&1)"; RC=$?; }

# Every in-scope surface is scanned: formula TOMLs, agent prompt templates
# (top-level and under packs/), startup fragments, and skills.
mkdir -p "$TMP/formulas" "$TMP/agents/refinery" "$TMP/packs/k/agents/keeper" \
         "$TMP/template-fragments" "$TMP/skills/s" "$TMP/docs"
for p in formulas/f.toml agents/refinery/prompt.template.md \
         packs/k/agents/keeper/prompt.template.md \
         template-fragments/frag.template.md \
         skills/s/SKILL.md; do
    cat > "$TMP/$p" <<'FIX'
```bash
for x in $LIST; do echo "$x"; done
```
FIX
done
runf "$TMP/formulas/f.toml" "$TMP/agents/refinery/prompt.template.md" \
     "$TMP/packs/k/agents/keeper/prompt.template.md" \
     "$TMP/template-fragments/frag.template.md" \
     "$TMP/skills/s/SKILL.md"
eq "$RC" 1 "an unquoted loop in any in-scope surface is a finding"
has "$OUT" "formulas/f.toml:2:" "the formula TOML is scanned"
has "$OUT" "agents/refinery/prompt.template.md:2:" "a top-level agent prompt is scanned"
has "$OUT" "packs/k/agents/keeper/prompt.template.md:2:" "a pack agent prompt is scanned"
has "$OUT" "template-fragments/frag.template.md:2:" "a startup fragment is scanned"
has "$OUT" "skills/s/SKILL.md:2:" "a skill is scanned"
has "$OUT" "formula-unquoted-for" "the finding names the rule"

# Every parameter-expansion shape zsh leaves unsplit is a finding: the braced
# and defaulted forms, a positional parameter, a variable listed beside a
# command substitution, and a loop nested on the same line as another.
cat > "$TMP/formulas/params.toml" <<'FIX'
```bash
for x in ${LIST:-}; do echo "$x"; done
for x in $1; do echo "$x"; done
for x in $(cmd) $LIST; do echo "$x"; done
for r in $(cmd); do for x in $INNER; do echo "$x"; done; done
for r in a b; do for x in $INNER; do echo "$x"; done; done
x=1; for y in $LIST; do echo "$y"; done
```
FIX
runf "$TMP/formulas/params.toml"
eq "$RC" 1 "unsplit parameter expansions are findings"
for n in 2 3 4 5 6 7; do
    has "$OUT" "params.toml:$n:" "params.toml line $n is reported"
done

# A block fenced as sh or shell is shell, and so is an untagged block.
cat > "$TMP/formulas/tags.toml" <<'FIX'
```sh
for x in $LIST; do echo "$x"; done
```
```shell
for x in $LIST; do echo "$x"; done
```
```
for x in $LIST; do echo "$x"; done
```
FIX
runf "$TMP/formulas/tags.toml"
eq "$RC" 1 "sh, shell and untagged blocks are shell"
for n in 2 5 8; do
    has "$OUT" "tags.toml:$n:" "tags.toml line $n is reported"
done

echo "── formula-unquoted-for: what is not ──"

# A quoted list, zsh's explicit \${=VAR} split, and a literal list are all fine;
# a loop outside a shell fence is prose, not executed.
cat > "$TMP/formulas/clean.toml" <<'FIX'
```bash
for x in "$LIST"; do echo "$x"; done
for x in ${=LIST}; do echo "$x"; done
for x in a b c; do echo "$x"; done
```
```text
for x in $LIST; do echo "$x"; done
```
not fenced at all: for x in $LIST; do echo "$x"; done
FIX
runf "$TMP/formulas/clean.toml"
eq "$RC" 0 "quoted, \${=VAR}, literal, and unfenced loops are not findings"
eq "$OUT" "" "and nothing is printed"

# zsh splits the output of an unquoted command substitution as sh does, so a
# list built from one iterates per word in both shells: $(cmd), backticks, and
# arithmetic, including a parameter inside the substitution and a substitution
# that continues onto the next line. A process substitution is one file name
# in both shells, and a parameter inside it is an argument, as in $(cmd). A
# one-line nested loop over a quoted list is not a finding either.
cat > "$TMP/formulas/cmdsub.toml" <<'FIX'
```bash
for extra in $(printf '%s\n' "$IDS" | sed '1d'); do burn "$extra"; done
for v in $(printf '%s' "$J" | jq -r '.vars[]?.name // empty'); do echo "$v"; done
for x in `cat $LISTFILE`; do echo "$x"; done
for i in $((N + 1)) $(seq 1 $N); do echo "$i"; done
for x in $(outer $(inner) $ARG); do echo "$x"; done
for id in $(gc bd list --json |
  jq -r '.[].id'); do echo "$id"; done
for r in $(cmd); do for x in "$Q"; do echo "$x"; done; done
for f in <(printf '%s\n' $IDS) >(cat); do echo "$f"; done
```
FIX
runf "$TMP/formulas/cmdsub.toml"
eq "$RC" 0 "command substitution lists are not findings"
eq "$OUT" "" "and nothing is printed"

echo "── formula-unquoted-for: quoted spans and substitutions are data ──"

# A list ends at its first top-level `;`, or at a `#` that starts a word. A `;`,
# `#`, quote or `do` inside a quoted span, a backslash escape, or a substitution
# is data, so an unsplit expansion after one is still a finding. `do` inside a
# list is an ordinary word, and a loop nested inside another's list is judged.
cat > "$TMP/formulas/spans.toml" <<'FIX'
```bash
for x in $(printf 'a;b') $LIST; do printf '[%s]' "$x"; done
for x in `printf a; printf b` $LIST; do printf '[%s]' "$x"; done
for x in 'a;b' $LIST; do printf '[%s]' "$x"; done
for x in "a;b" $LIST; do printf '[%s]' "$x"; done
for x in "a\";b" $LIST; do printf '[%s]' "$x"; done
for x in $'it\'s;' $LIST; do printf '[%s]' "$x"; done
for x in a\;b $LIST; do printf '[%s]' "$x"; done
for x in "it's" $LIST 'b'; do printf '[%s]' "$x"; done
for x in a#b $LIST; do printf '[%s]' "$x"; done
for x in "a #b" $LIST; do printf '[%s]' "$x"; done
for x in a do $LIST; do printf '[%s]' "$x"; done
for x in $(for y in $LIST; do printf '<%s>' "$y"; done); do printf '[%s]' "$x"; done
for x in ${#LIST} $LIST; do printf '[%s]' "$x"; done
for x in `printf '%s' a\`printf b\`` $LIST; do printf '[%s]' "$x"; done
for f in <(printf 'a;b') $LIST; do cat "$f"; done
```
FIX
runf "$TMP/formulas/spans.toml"
eq "$RC" 1 "an expansion after a terminator inside a span is a finding"
for n in 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16; do
    has "$OUT" "spans.toml:$n:" "spans.toml line $n is reported"
done

# The same spans hide what a raw scan would wrongly report. A `$` that is
# escaped, or that sits inside a quoted span or a substitution, is not an
# unquoted expansion, even where an apostrophe, a nested `(` or an escaped `)`
# would end that span early in a naive scan. Nor is a bare `$` before a span,
# an unquoted `$x` in the loop body, or a `$LIST` in a comment. A count ($#, a
# ${#VAR} length, arithmetic) is one number in both shells.
cat > "$TMP/formulas/spans-clean.toml" <<'FIX'
```bash
for x in $(printf 'a;b') "$LIST"; do printf '[%s]' "$x"; done
for x in "a;b" 'c;$d' "$(printf '%s;' "$LIST")"; do printf '[%s]' "$x"; done
for x in "`printf '%s' "$LIST"`"; do printf '[%s]' "$x"; done
for x in $(printf '%s ' $((N - 1)) $END); do printf '[%s]' "$x"; done
for x in $(printf '%s ' a\) $X); do printf '[%s]' "$x"; done
for x in "$LIST's" 'b'; do printf '[%s]' "$x"; done
for x in \$LIST; do printf '[%s]' "$x"; done
for x in $'it\'s' "$LIST"; do printf '[%s]' "$x"; done
for x in $`printf a` "$LIST"; do printf '[%s]' "$x"; done
for x in a b; do printf '[%s]' $x; done
for n in ${#LIST} $# $((1 + 1)); do printf '[%s]' "$n"; done
for x in a b # $LIST
do printf '[%s]' "$x"; done
```
FIX
runf "$TMP/formulas/spans-clean.toml"
eq "$RC" 0 "data in a span, the loop body, a comment, and a count are not findings"
eq "$OUT" "" "and nothing is printed"

# A newline ends a list only at the top level. Inside a quoted span or a
# substitution it is data, and after a backslash it continues the line, so the
# list runs on into the next line, and an unsplit expansion there is still a
# finding. Each finding is reported once, at the line its for-statement starts
# on, and that includes a loop that starts a later line inside a substitution,
# with or without a backslash continuation before it.
cat > "$TMP/formulas/spans-multiline.toml" <<'FIX'
```bash
for x in $(printf 'a\n'
  ) $LIST; do printf '[%s]' "$x"; done
for x in $(printf '%s\n' a |
  sed 's/a/b/' |
  cat) $LIST; do printf '[%s]' "$x"; done
for x in "a
b" $LIST; do printf '[%s]' "$x"; done
for x in 'a
b' $LIST; do printf '[%s]' "$x"; done
for x in $(printf a
for y in $LIST; do printf '<%s>' "$y"; done); do printf '[%s]' "$x"; done
for x in $LIST $(for y in $LIST; do
  printf '<%s>' "$y"; done); do printf '[%s]' "$x"; done
for x in a \
  $LIST; do printf '[%s]' "$x"; done
for x in a \
  $(printf b
for y in $LIST; do printf '<%s>' "$y"; done); do printf '[%s]' "$x"; done
```
FIX
runf "$TMP/formulas/spans-multiline.toml"
eq "$RC" 1 "an expansion after a line break inside a span or after a backslash is a finding"
for n in 2 4 7 9 12 13 15 19; do
    has "$OUT" "spans-multiline.toml:$n:" "spans-multiline.toml line $n is reported"
done
eq "$(printf '%s\n' "$OUT" | grep -c .)" 8 "and each is reported once, at the line its for-statement starts on"

# A line break exposes nothing on its own. An expansion inside the span that
# holds the break is still data, and a top-level newline still ends a list,
# nested or not, so an unquoted $y or $x in the loop body after it is not a
# finding. A line that opens with `#` holds no loop, whether it is a comment
# inside a substitution or data inside a quote.
cat > "$TMP/formulas/spans-multiline-clean.toml" <<'FIX'
```bash
for x in $(printf '%s\n' $LIST
  ); do printf '[%s]' "$x"; done
for x in "a
$LIST"; do printf '[%s]' "$x"; done
for x in a b
do printf '[%s]' $x; done
for x in $(printf a
for y in b c
do printf '<%s>' $y; done); do printf '[%s]' "$x"; done
for x in $(printf a
# was: a; for y in $LIST; do :
); do printf '[%s]' "$x"; done
for x in "a
# b; for y in $LIST; do :
c"; do printf '[%s]' "$x"; done
```
FIX
runf "$TMP/formulas/spans-multiline-clean.toml"
eq "$RC" 0 "data in a multi-line span, a body after a top-level newline, and a #-led line are not findings"
eq "$OUT" "" "and nothing is printed"

# The shells are the ground truth. Each loop in the four fixtures above, one
# line or several, runs under zsh and under bash with a two-word LIST: every
# finding iterates differently in the two shells, and every clean loop alike.
# Skipped where zsh is not installed.
if command -v zsh >/dev/null 2>&1; then
    for fx in spans spans-clean spans-multiline spans-multiline-clean; do
        case "$fx" in *-clean) want=alike ;; *) want=differently ;; esac
        n=0; loop=""
        while IFS= read -r line; do
            n=$((n + 1))
            case "$line" in '```'*) continue ;; esac
            [ -n "$loop" ] || at=$n
            loop="${loop:+$loop
}$line"
            case "$line" in *'; done') ;; *) continue ;; esac
            z="$(zsh -f -c "LIST='c d'; $loop" 2>&1)"
            b="$(BASH_ENV='' bash -c "LIST='c d'; $loop" 2>&1)"
            loop=""
            got=alike; [ "$z" = "$b" ] || got=differently
            eq "$got" "$want" "$fx.toml:$at iterates $want under zsh and bash"
        done < "$TMP/formulas/$fx.toml"
    done
fi

# A list runs on only while the list itself is open. A list that ends with its
# line does not pull in the next line, and neither does a quote that opens
# after the list has ended, like the apostrophe in a trailing comment, so a
# commented-out loop on the next line stays a comment. The end of a block or
# of the file ends a list too: a list cut off there is judged as it stands,
# and the next block's loop is reported at its own line.
cat > "$TMP/formulas/list-ends.toml" <<'FIX'
```bash
for x in a b
# echo; for y in $LIST; do printf '[%s]' "$y"; done
do printf '[%s]' "$x"; done
for x in a b; do printf '[%s]' "$x"; done # don't
# echo; for y in $LIST; do printf '[%s]' "$y"; done
for y in $LIST; do printf '[%s]' "$y"; done
for x in $LIST $(printf a
```
```bash
for y in $LIST; do printf '[%s]' "$y"; done
```
```bash
for x in $LIST \
FIX
runf "$TMP/formulas/list-ends.toml"
eq "$RC" 1 "a list cut off by the end of its block or file is still judged"
for n in 7 8 11 14; do
    has "$OUT" "list-ends.toml:$n:" "list-ends.toml line $n is reported"
done
eq "$(printf '%s\n' "$OUT" | grep -c .)" 4 "and nothing else is, the commented-out loops included"

# Scope excludes rendered and frozen trees even when they carry the defect: the
# fix belongs in the source they render from or froze. lint-learned.d/ is
# excluded too, because the text there states the rule.
mkdir -p "$TMP/specs/b/formulas" "$TMP/generated/seed-audit/agents/a" \
         "$TMP/base-snapshots/x/formulas" "$TMP/lint-learned.d/skills/s"
for p in specs/b/formulas/f.toml \
         generated/seed-audit/agents/a/prompt.template.md \
         base-snapshots/x/formulas/f.toml \
         lint-learned.d/skills/s/SKILL.md; do
    cat > "$TMP/$p" <<'FIX'
```bash
for x in $LIST; do echo "$x"; done
```
FIX
done
runf "$TMP/specs/b/formulas/f.toml" \
     "$TMP/generated/seed-audit/agents/a/prompt.template.md" \
     "$TMP/base-snapshots/x/formulas/f.toml" \
     "$TMP/lint-learned.d/skills/s/SKILL.md"
eq "$RC" 0 "specs/, generated/, base-snapshots/ and lint-learned.d/ are excluded"

# Docs are named one at a time, not matched by a docs/* glob — an ordinary doc
# whose fenced example happens to hold an unquoted loop is illustrative, not a
# runbook, and must not be flagged.
cat > "$TMP/docs/other-doc.md" <<'FIX'
```bash
for x in $LIST; do echo "$x"; done
```
FIX
runf "$TMP/docs/other-doc.md"
eq "$RC" 0 "a doc not on the runbook list is not scanned"

echo "── formula-unquoted-for: a fence closes the block it opened ──"

# A fence closes whichever block is open, so the bare fence that closes a json
# block opens nothing: each shell block after it is scanned, and the prose
# between them is not.
cat > "$TMP/formulas/after-json.toml" <<'FIX'
```json
{"a": 1}
```
```bash
for x in $LIST; do echo "$x"; done
```
for x in $LIST; do echo "$x"; done
```bash
for y in $LIST; do echo "$y"; done
```
FIX
runf "$TMP/formulas/after-json.toml"
eq "$RC" 1 "the shell blocks after a non-shell block are scanned"
for n in 5 9; do
    has "$OUT" "after-json.toml:$n:" "after-json.toml line $n is reported"
done
hasnt "$OUT" "after-json.toml:7:" "the prose between them is not"

# A canary loop goes in before the closing fence of every block in every
# in-scope file of this checkout, and another just after it. The scan must
# report the canary inside each shell block and no other: a fence misread
# that skips a shell block hides its canary, and one that runs past the end
# of a block reports the canary after it. The test pairs the fences with a
# tracker of its own, so a fence-state error in the detector cannot also
# decide where the canaries go.
FUF_ROOT="$(cd "$HERE/.." && pwd)"
FCAN="$TMP/fuf-canary"
mkdir -p "$FCAN"
: > "$FCAN/.want"
planted=()
while IFS= read -r p; do
    case "$p" in
        specs/* | */specs/* | generated/* | */generated/* \
        | base-snapshots/* | */base-snapshots/*) continue ;;
        formulas/*.toml | */formulas/*.toml \
        | template-fragments/*.template.md | */template-fragments/*.template.md \
        | agents/*/prompt.template.md | */agents/*/prompt.template.md \
        | skills/*/SKILL.md | */skills/*/SKILL.md) ;;
        *) continue ;;
    esac
    mkdir -p "$(dirname "$FCAN/$p")"
    awk -v want="$FCAN/.want" -v m="$FCAN/$p" '
        function shell_fence(l,   lang) {
            lang = l
            sub(/^[[:space:]]*```[[:space:]]*/, "", lang)
            sub(/[[:space:]].*$/, "", lang)
            return (lang == "" || lang == "bash" || lang == "sh" || lang == "shell")
        }
        /^[[:space:]]*```/ {
            if (open) {
                print "for c in $CANARY; do :; done"; n++
                if (shell) print m ":" n >> want
                print; n++
                print "for c in $CANARY; do :; done"; n++
                open = 0
                next
            }
            open = 1; shell = shell_fence($0)
        }
        { print; n++ }
    ' "$FUF_ROOT/$p" > "$FCAN/$p"
    planted+=("$FCAN/$p")
done < <(git -C "$FUF_ROOT" ls-files)
sort "$FCAN/.want" > "$FCAN/.want.sorted"
"$DET_FUF" ${planted[@]+"${planted[@]}"} | cut -d: -f1,2 | sort > "$FCAN/.got"
FENCES="$(grep -c . "$FCAN/.want.sorted")"
if [ "$FENCES" -gt 0 ]; then
    ok "the checkout has shell blocks to plant ($FENCES in ${#planted[@]} files)"
else
    bad "the checkout has shell blocks to plant" "no in-scope shell block found under $FUF_ROOT"
fi
if cmp -s "$FCAN/.want.sorted" "$FCAN/.got"; then
    ok "the canary inside every shell block is reported, and no other canary is"
else
    bad "the canary inside every shell block is reported, and no other canary is" "$(diff "$FCAN/.want.sorted" "$FCAN/.got" | head -20)"
fi

echo "── pr-post-bypass: what is a finding ──"

# Spelled with placeholders, so the file that tests the detector is not itself a
# finding when the runner scans the whole tree: @GH@ -> gh, @MUT@ ->
# addPullRequestReviewThreadReply, @ADDC@ -> addComment.
DET_PP="$HERE/lint-learned.d/pr-post-bypass.sh"
[ -x "$DET_PP" ] || { echo "no detector at $DET_PP"; exit 1; }
runpp() { OUT="$("$DET_PP" "$@" 2>&1)"; RC=$?; }
plantpp() { sed -e 's/@GH@/gh/g' -e 's/@MUT@/addPullRequestReviewThreadReply/g' -e 's/@ADDC@/addComment/g' > "$1"; }

# Every shape a post takes, one per line, so each assertion names its line. A
# continued command is reported at the line it opens on.
plantpp "$TMP/pp-violations.sh" <<'FIX'
#!/usr/bin/env bash
@GH@ pr comment "$PR" --repo "$R" --body "x"
out=$(@GH@ pr review "$PR" --comment --body-file "$F")
if @GH@ issue comment 5 --body "hi"; then :; fi
GH_TOKEN="$T" @GH@ pr comment 7 --body x
msg="$(@GH@ pr comment 8 --body y)"
x=`@GH@ pr review 9 --approve`
[ -n "$P" ] && @GH@ pr comment "$P" --body z || true
@GH@ api --method PATCH "repos/$R/issues/comments/$ID" --hostname h -f body="$B"
gh_api_origin -X POST "repos/$R/pulls/$N/comments" -f body="$B" -f path=a
@GH@ api "repos/$R/pulls/$N/comments/$C/replies" -f body="$B"
@GH@ api -X PUT "repos/$R/pulls/$N/reviews/$RID" -f body="$B"
@GH@ api graphql -f query='mutation($t:ID!,$b:String!){@MUT@(input:{pullRequestReviewThreadId:$t,body:$b}){clientMutationId}}' -f t="$T" -f b="$B"
@GH@ api "repos/$R/issues/$N/comments" \
  -f body="$B"
[ -n "$S" ] && @GH@ pr comment "$S" --repo "$Q" \
  --body "Superseded" >/dev/null 2>&1 || true
if ! @GH@ pr comment 1 --body x; then echo no; fi
FIX
runpp "$TMP/pp-violations.sh"
eq "$RC" 1 "a file that posts around the helper exits 1"
for n in 2 3 4 5 6 7 8 9 10 11 12 13 14 16 18; do
    has "$OUT" "pp-violations.sh:$n:" "line $n is reported"
done
hasnt "$OUT" "pp-violations.sh:15:" "a continuation line is judged with the line it continues"
hasnt "$OUT" "pp-violations.sh:17:" "…for a gh pr comment too"
eq "$(printf '%s\n' "$OUT" | grep -c 'pp-violations.sh:')" 15 "one finding per post"
has "$OUT" 'pp-violations.sh:3: posts with `gh pr review`' "the finding names the gh verb"
has "$OUT" 'pp-violations.sh:4: posts with `gh issue comment`' "…a conversation comment through the issue API included"
has "$OUT" 'pp-violations.sh:13: calls the GraphQL mutation `addPullRequestReviewThreadReply`' "a mutation finding names the mutation"
has "$OUT" "pp-violations.sh:9: writes a PR comment or review through \`gh api\`" "a REST write is named as one"
has "$OUT" "pr-post-bypass" "the finding names the rule"

# A GraphQL document is a string, so the field call is read wherever it sits: on
# a line of a multi-line document, or in a here-doc body.
plantpp "$TMP/pp-documents.sh" <<'FIX'
#!/usr/bin/env bash
Q='mutation($s:ID!,$b:String!){
  @ADDC@(input:{subjectId:$s,body:$b}){clientMutationId}
}'
@GH@ api graphql -f query="$Q" -f s="$S" -f b="$B"
D=$(cat <<'GQL'
mutation { @ADDC@ (input: {subjectId: "x", body: "y"}) { clientMutationId } }
GQL
)
FIX
runpp "$TMP/pp-documents.sh"
eq "$RC" 1 "a mutation in a multi-line document or a here-doc is a finding"
has "$OUT" "pp-documents.sh:3:" "the field call inside a multi-line string is reported"
has "$OUT" "pp-documents.sh:7:" "the field call inside a here-doc body is reported"
eq "$(printf '%s\n' "$OUT" | grep -c 'pp-documents.sh:')" 2 "the graphql call carrying the document is not a second finding"

# Fenced code in a formula or a prompt is a recipe an agent runs verbatim.
plantpp "$TMP/pp-formula.toml" <<'FIX'
[steps.reply]
description = """
Reply on the PR like this:

```bash
@GH@ pr comment "$PR" --body "done"
```

Prose that mentions @GH@ pr comment is not a recipe.
"""
FIX
runpp "$TMP/pp-formula.toml"
eq "$RC" 1 "a post in a formula's fenced recipe is a finding"
has "$OUT" "pp-formula.toml:6:" "the fenced post is reported"
hasnt "$OUT" "pp-formula.toml:9:" "prose outside the fence is not"
plantpp "$TMP/pp-prompt.md" <<'FIX'
# Guide

Never run `@GH@ pr comment` by hand.

```bash
@GH@ pr review "$PR" --comment --body x
```
# >>> snippet
@GH@ issue comment 3 --body y
# <<< snippet
FIX
runpp "$TMP/pp-prompt.md"
eq "$RC" 1 "a post in a prompt's fenced code is a finding"
has "$OUT" "pp-prompt.md:6:" 'the ``` fenced post is reported'
has "$OUT" "pp-prompt.md:9:" "the marker-fenced post is reported"
hasnt "$OUT" "pp-prompt.md:3:" "an inline code span in prose is not"

# A close or reopen handed a comment posts that comment.
plantpp "$TMP/pp-close.sh" <<'FIX'
#!/usr/bin/env bash
@GH@ pr close "$N" --repo "$Q" --comment "$CMT" >/dev/null 2>&1
if @GH@ pr reopen 5 -c "back again"; then :; fi
@GH@ issue close 3 --comment="done"
[ -n "$P" ] && @GH@ pr close "$P" --repo "$Q" \
  --comment "Superseded" || true
FIX
runpp "$TMP/pp-close.sh"
eq "$RC" 1 "a close or reopen that carries a comment is a finding"
for n in 2 3 4 5; do
    has "$OUT" "pp-close.sh:$n:" "line $n is reported"
done
hasnt "$OUT" "pp-close.sh:6:" "a continued close is judged with the line it opens on"
eq "$(printf '%s\n' "$OUT" | grep -c 'pp-close.sh:')" 4 "one finding per commented close"
has "$OUT" 'pp-close.sh:2: posts a comment with `gh pr close --comment`' "the finding names the gh verb"
has "$OUT" 'pp-close.sh:3: posts a comment with `gh pr reopen --comment`' "…a reopen included"
has "$OUT" 'pp-close.sh:4: posts a comment with `gh issue close --comment`' "…and the issue pair"

echo "── pr-post-bypass: what is not ──"

# Reads, writes that post no body, strings, comments, here-doc prose, a stub
# that names the mutation, and the helper's own call are none of them posts.
plantpp "$TMP/pp-clean.sh" <<'FIX'
#!/usr/bin/env bash
# @GH@ pr comment 12 --body "a comment line"
echo "run @GH@ pr comment 12 later"
printf '%s\n' '@GH@ pr review --approve'
"$SUT" --message "why" -- @GH@ issue comment 5 --repo a/b
cat <<'EOF'
Never run `@GH@ pr review --approve`; $(@GH@ pr comment) is for pr-post.sh.
EOF
raw=$(@GH@ api "repos/$R/issues/$N/comments" --paginate --hostname "$H")
@GH@ api "repos/$R/pulls/$N/comments?per_page=100" --paginate --jq '.[]'
@GH@ api -X PUT "repos/$R/pulls/$N/reviews/$RID/dismissals" -f message="m"
@GH@ api -X POST "repos/$R/issues/comments/$C/reactions" -f content=EYES
@GH@ api -X POST "repos/$R/pulls/$N/requested_reviewers" -f "reviewers[]=$L"
case "$q" in *@MUT@*) echo stub ;; esac
echo '{"data":{"@MUT@":{"clientMutationId":null}}}'
hasnt "$(cat "$LOG")" "@MUT@" "never replied twice"
"$PR_POST" comment --repo "$Q" --pr "$N" --body "$B"
gh_api_origin() { @GH@ api --hostname "$H" "$@"; }
@GH@ pr view 12 --json comments
@GH@ pr checkout 12
@GH@ pr close "$N" --repo "$Q" >/dev/null 2>&1
@GH@ pr close 5 --delete-branch && bash -c 'echo closed'
@GH@ pr reopen 5 --repo "$Q"
FIX
runpp "$TMP/pp-clean.sh"
eq "$RC" 0 "reads, dismissals, reactions, strings, comments, here-doc prose, stubs and uncommented closes are clean"
[ "$RC" -eq 0 ] || printf '%s\n' "$OUT" | sed 's/^/        /'

# The helper is the one place the raw calls belong, and the detector skips its
# own directory and dated records.
mkdir -p "$TMP/pp-exempt/lint-learned.d" "$TMP/pp-exempt/specs"
plantpp "$TMP/pp-exempt/pr-post.sh" <<'FIX'
#!/usr/bin/env bash
@GH@ pr comment "$PR" --repo "$R" --body "$BODY"
FIX
cp "$TMP/pp-exempt/pr-post.sh" "$TMP/pp-exempt/lint-learned.d/other-detector.sh"
plantpp "$TMP/pp-exempt/specs/record.md" <<'FIX'
```bash
@GH@ pr comment 5 --body "what an old spec ran"
```
FIX
runpp "$TMP/pp-exempt/pr-post.sh" "$TMP/pp-exempt/lint-learned.d/other-detector.sh" "$TMP/pp-exempt/specs/record.md"
eq "$RC" 0 "pr-post.sh, lint-learned.d/ and specs/ are skipped"

echo "── create-then-stamp: what is a finding ──"

# Fixtures spell the create @CREATE@ and the stamp flag @STAMP@, for the reason
# the other detectors use placeholders: the runner scans this file too.
DET_CS="$HERE/lint-learned.d/create-then-stamp.sh"
[ -x "$DET_CS" ] || { echo "no detector at $DET_CS"; exit 1; }
runcs() { OUT="$("$DET_CS" "$@" 2>&1)"; RC=$?; }
plantcs() { sed -e 's/@CREATE@/bd create/g' -e 's/@STAMP@/--set-metadata/g' > "$1"; }

# The shapes a bare create followed by its stamp takes: the id read straight
# off the create, a continued create whose reply a second substitution reads
# the id out of, a wrapper inside a function, and a stamp on a continued line.
plantcs "$TMP/cs-stamp.sh" <<'FIX'
#!/usr/bin/env bash
X=$(gc @CREATE@ "t" -t task --json | jq -r '.id')
gc bd update "$X" @STAMP@ task_kind=review
V_JSON=$(gc @CREATE@ -t task --title "finding: s" \
  -d "body" --json)
V=$(printf '%s' "$V_JSON" | jq -r 'if type == "array" then (.[0].id // empty) else (.id // empty) end')
gc bd update "$V" @STAMP@ "gc.routed_to=human" \
  @STAMP@ task_kind=finding
f() {
  local id
  id=$(gc_bd create "t" --json | jq -r .id)
  [ -n "$id" ] && gc bd update "${id}" --status=closed @STAMP@ k=v
}
FIX
runcs "$TMP/cs-stamp.sh"
eq "$RC" 1 "a file that stamps a bare create's bead exits 1"
has "$OUT" "cs-stamp.sh:3:" "a stamp on the id read off the create is reported"
has "$OUT" "cs-stamp.sh:7:" "a stamp on an id read out of the create's reply is reported"
has "$OUT" "cs-stamp.sh:12:" "a wrapper create inside a function is tracked to its stamp"
eq "$(printf '%s\n' "$OUT" | grep -c .)" 3 "and nothing else is"
has "$OUT" "create-then-stamp" "the finding names the rule"
has "$OUT" "at line 2 " "the finding names the create's line"
has "$OUT" "fix: carry the keys on the create" "the finding names the fix"

# The spellings a substitution and a stamp also take: the substitution quoted
# whole (with quotes of its own inside), a create and its stamp on one line, a
# stamp guarded by if, and a stamp that names its store ahead of the id.
plantcs "$TMP/cs-spellings.sh" <<'FIX'
#!/usr/bin/env bash
X="$(gc @CREATE@ "t" -t task --json | jq -r '.id')"
gc bd update "$X" @STAMP@ task_kind=review
Y=$(gc @CREATE@ "t" --json | jq -r .id); gc bd update "$Y" @STAMP@ k=v
if Z=$(gc @CREATE@ "t" --json | jq -r .id); then gc bd update "$Z" @STAMP@ k=v; fi
W=$(gc @CREATE@ "t" --json | jq -r .id)
gc bd update --db "$DB" "$W" @STAMP@ k=v
gc bd update ${STORE_DB:+--db "$STORE_DB"} "$W" --status=open @STAMP@ k=v
gc bd update --status=closed "$W" @STAMP@ k=v
FIX
runcs "$TMP/cs-spellings.sh"
eq "$RC" 1 "the other spellings of a bare create and its stamp exit 1"
has "$OUT" "cs-spellings.sh:3:" "a create whose substitution is quoted whole is tracked to its stamp"
has "$OUT" "cs-spellings.sh:4:" "a create and its stamp on one line are judged in order"
has "$OUT" "cs-spellings.sh:5:" "…and so are an assignment and a stamp inside if and then"
has "$OUT" "cs-spellings.sh:7:" "a stamp naming its store with --db before the id is reported"
has "$OUT" "cs-spellings.sh:8:" "…and so is one naming it through a \${VAR:+--db …} expansion"
has "$OUT" "cs-spellings.sh:9:" "…and one with another flag before the id"
eq "$(printf '%s\n' "$OUT" | grep -c .)" 6 "and nothing else is"

# A formula recipe is run as written: a fenced create whose body spans lines,
# then its stamp, is a finding.
plantcs "$TMP/cs-recipe.toml" <<'FIX'
description = """
Prose may say gc @CREATE@ then gc bd update $X @STAMP@ and it is not a finding.
```bash
OBS_JSON=$(gc @CREATE@ "obs: x" -t task -d "## Statement
a body over two lines" --json)
OBS=$(printf '%s' "$OBS_JSON" | jq -r '.id // empty')
gc bd update "$OBS" @STAMP@ task_kind=observation --status=closed
```
"""
FIX
runcs "$TMP/cs-recipe.toml"
eq "$RC" 1 "a fenced recipe that stamps its bare create exits 1"
has "$OUT" "cs-recipe.toml:7:" "the fenced stamp is reported past a multi-line body"
eq "$(printf '%s\n' "$OUT" | grep -c .)" 1 "prose outside a fence is not"

echo "── create-then-stamp: what is not ──"

# A create that carries its metadata may be followed by any write; a bead the
# variable no longer holds, a write with no stamp, a stamp in another command,
# and the shape held as data (a message, a comment, a here-doc) are clean.
plantcs "$TMP/cs-clean.sh" <<'FIX'
#!/usr/bin/env bash
A=$(gc @CREATE@ "t" -t task --metadata "$META" --json | jq -r '.id')
gc bd update "$A" @STAMP@ gc.routed_to=pool
B=$(gc @CREATE@ "t" --json | jq -r '.id')
B="$reused"
gc bd update "$B" @STAMP@ k=v
C=$(gc @CREATE@ "t" --json | jq -r '.id')
gc bd update "$C" --status=closed --append-notes "done"
gc bd update "$OTHER" @STAMP@ k=v
gc bd update "$C" --status=open && gc bd update "$D" @STAMP@ k=v
echo "repair: gc bd update $C @STAMP@ k=v"
# gc bd update "$C" @STAMP@ k=v
cat <<EOF
gc bd update "$C" @STAMP@ k=v
EOF
g() { F=$(gc @CREATE@ "t" --json | jq -r .id); }
h() { gc bd update "$F" @STAMP@ k=v; }
FIX
runcs "$TMP/cs-clean.sh"
eq "$RC" 0 "stamped creates, reassigned and other ids, unstamped writes, data and another function are clean"
[ "$RC" -eq 0 ] || printf '%s\n' "$OUT" | sed 's/^/        /'

# A quoted substitution that holds more than the create, a stamp that runs
# before the create on its line, a quoted create that carries --metadata, and
# a stamp whose id is another variable after the store flag are clean.
plantcs "$TMP/cs-spellings-clean.sh" <<'FIX'
#!/usr/bin/env bash
A="$(gc @CREATE@ "t" --json | jq -r .id)-suffix"
gc bd update "$A" @STAMP@ k=v
gc bd update "$B" @STAMP@ k=v; B=$(gc @CREATE@ "t" --json | jq -r .id)
C="$(gc @CREATE@ "t" --metadata "$M" --json | jq -r .id)"
gc bd update --db "$DB" "$C" @STAMP@ k=v
D=$(gc @CREATE@ "t" --json | jq -r .id)
gc bd update --db "$DB" "$OTHER" @STAMP@ k=v
gc bd update "$OTHER" --append-notes "$D" @STAMP@ k=v
FIX
runcs "$TMP/cs-spellings-clean.sh"
eq "$RC" 0 "a substitution holding more than the create, a stamp before its create, a stamped create and another id are clean"
[ "$RC" -eq 0 ] || printf '%s\n' "$OUT" | sed 's/^/        /'

# A fence boundary ends the recipe, so a create in one fence does not reach a
# stamp in the next.
plantcs "$TMP/cs-fences.md" <<'FIX'
```bash
X=$(gc @CREATE@ "t" --json | jq -r .id)
```

```bash
gc bd update "$X" @STAMP@ k=v
```
FIX
runcs "$TMP/cs-fences.md"
eq "$RC" 0 "a create and a stamp in separate fences are clean"

echo "── create-then-stamp: scope ──"

mkdir -p "$TMP/cs-scope/specs/tk-x" "$TMP/cs-scope/generated/agents" "$TMP/cs-scope/lint-learned.d"
cp "$TMP/cs-stamp.sh" "$TMP/cs-scope/specs/tk-x/repro.sh"
cp "$TMP/cs-recipe.toml" "$TMP/cs-scope/generated/agents/recipe.toml"
cp "$TMP/cs-stamp.sh" "$TMP/cs-scope/lint-learned.d/other-detector.sh"
cp "$TMP/cs-stamp.sh" "$TMP/cs-scope/stamp.go"
runcs "$TMP/cs-scope/specs/tk-x/repro.sh" "$TMP/cs-scope/generated/agents/recipe.toml" \
    "$TMP/cs-scope/lint-learned.d/other-detector.sh" "$TMP/cs-scope/stamp.go" "$TMP/cs-scope/missing.sh"
eq "$RC" 0 "specs/, generated/, the detector directory, other file types and missing paths are skipped"

echo "── create-then-stamp: a detector that cannot scan says so ──"
OUT="$(PATH="$TMP/shim-awk:$PATH" "$DET_CS" "$TMP/cs-stamp.sh" 2>&1)"; RC=$?
eq "$RC" 2 "a failed scan exits 2, not 0 and not 1"
has "$OUT" "detector cannot scan it" "and says which file it could not scan"

echo "── gc-bd-store-flag: what is a finding ──"

# The flags are spelled literally: this file is a suite, which the detector
# does not read, and no other detector's rule names them.
DET_SF="$HERE/lint-learned.d/gc-bd-store-flag.sh"
[ -x "$DET_SF" ] || { echo "no detector at $DET_SF"; exit 1; }
runsf() { OUT="$("$DET_SF" "$@" 2>&1)"; RC=$?; }
sflines() { printf '%s\n' "$OUT" | grep -oE ':[0-9]+:' | tr -d : | tr '\n' ' '; }
mkdir -p "$TMP/sf"

# Every refused flag in each spelling gc refuses, and every spelling of the
# client: gc reached by path, gc's own scope flag before bd, a flag in a
# ${name:+...} word, on a continued line, in a remedy a message gives, the
# shorthand on a command that keeps only the long name, --scope, which no
# command keeps, a shorthand with its value joined to it or among other
# shorthands, and a long flag on a command that does not declare it, though a
# value names one that does, or the command shares a name with one, as pull
# does with dolt pull, or gc's own --rig or --city and its value come first.
cat > "$TMP/sf/refused.sh" <<'FIX'
#!/usr/bin/env bash
gc bd list --db "$P/.beads" --json
gc bd -C "$RP" list --json
gc bd --directory="$RP" show "$ID"
gc bd show "$ID" --database x
gc bd --global list
gc bd list --scope=org
gc bd -R origin show "$ID"
gc bd show "$ID" --remote=x
"$BIN/gc" bd update "$ID" --db=/x/.beads --status=open
gc --rig r bd list --db /x
x=$(gc bd show "$ID" ${DB:+--db "$DB"} --json)
gc bd update "$ID" \
    --set-metadata k=v \
    --db "$P"
echo "restore it by hand: gc bd update $ID --db $P --status=open"
gc bd dolt push -R origin
gc bd --scope x bdp get y
gc bd -C/scratch list --json
gc bd -qC /scratch list --json
gc bd list -Rorigin
gc bd -vR=x show "$ID"
gc bd create --title setup --global
gc bd create --title sync --remote origin
gc bd update "$ID" --title db-proxy-child --database x
gc bd pull --remote origin
gc bd --rig r setup --remote origin
gc bd --city "$CITY" list --global
FIX
runsf "$TMP/sf/refused.sh"
eq "$RC" 1 "a file that passes a refused flag exits 1"
eq "$(sflines)" "2 3 4 5 6 7 8 9 10 11 12 15 16 17 18 19 20 21 22 23 24 25 26 27 28 " "each such call is reported, a continued one on the line that holds the flag"
has "$OUT" "refuses -C," "the finding names the flag"
has "$OUT" "fix: name the store with --rig <name>, or the city's own with --city <dir>" "and names the fix"
has "$OUT" "(rule: gc-bd-store-flag)" "and the rule"

# A shell function that hands its own arguments to gc bd, or to another such
# function, is a client of its own; one that does not is not.
cat > "$TMP/sf/wrappers.sh" <<'FIX'
#!/usr/bin/env bash
my_bd() { gc bd "$@"; }
my_json() {
    my_bd "$@" --json
}
my_bd show "$ID" --db /x
my_json list -C /x
not_bd() { gc bd show "$1"; }
not_bd x --db /y
FIX
runsf "$TMP/sf/wrappers.sh"
eq "$(sflines)" "6 7 " "a wrapper's call and a wrapper of a wrapper's are reported, a function that keeps its arguments is not"

# A wrapper a script sources from a library beside it is known even when the
# library is not among the files given, as when a change names the script alone.
cat > "$TMP/sf/lib.sh" <<'FIX'
lib_bd() { gc bd "$@" 9>&-; }
FIX
cat > "$TMP/sf/user.sh" <<'FIX'
#!/usr/bin/env bash
. "${LIB:-$(dirname "$0")/lib.sh}"
lib_bd show "$ID" --db /x
FIX
runsf "$TMP/sf/user.sh"
eq "$OUT" "$TMP/sf/user.sh:3: \`gc bd\` refuses --db, which names a store, workspace or service of its own, and writes nothing; fix: name the store with --rig <name>, or the city's own with --city <dir> (rule: gc-bd-store-flag)" \
    "a library's wrapper is found through the source line"

# A page's code is its fences, its marker blocks and its inline code spans.
cat > "$TMP/sf/page.md" <<'FIX'
# x
Prose may say gc bd show X --db Y and it is not a finding.
Pin it with `gc bd -C <path> list`, which is.
`gc bd` refuses `--db`, which is not one.
```bash
gc bd list --db "$P"
gc bd show "$ID" \
    --rig=r --db x
```
FIX
runsf "$TMP/sf/page.md"
eq "$(sflines)" "3 6 8 " "a page's spans and fences are read, and its prose is not"

# A formula's description is a page, and an order's exec line is a command.
cat > "$TMP/sf/order.toml" <<'FIX'
exec = "gc bd list --db /x --json"
description = """
Prose may say gc bd update X --db Y and it is not a finding.
```bash
gc bd -C "$RPATH" list
```
"""
FIX
runsf "$TMP/sf/order.toml"
eq "$(sflines)" "1 5 " "an exec line and a formula's fence are read"

# In Go, an argv of literals and a command in a string are read; a comment that
# names gc bd in a sentence is not a command.
cat > "$TMP/sf/call.go" <<'FIX'
package x

func f() {
	exec.Command(gc, "bd", "show", id, "--db", db)
	args := []string{"bd", "-C", dir, "list"}
	msg := fmt.Sprintf("restore it: gc bd dep add %s %s --db %s", a, b, c)
	exec.Command("git", "-C", dir, "status")
	args = append(args, "--scope", s)
	// gc bd takes a store by --rig, never by --db.
	push := []string{"bd", "dolt", "push", "--remote", "origin"}
}
FIX
runsf "$TMP/sf/call.go"
eq "$(sflines)" "4 5 6 " "a Go argv and a Go string's command are found, and git's -C, a flag with no bd, a sentence and a kept flag are not"

echo "── gc-bd-store-flag: what is not ──"

# The selectors gc takes, a flag after --, the long flags the commands that
# declare them keep, after --actor, --rig or --city and its value too, in
# either spelling of the selector, a value that only begins
# like a flag, shorthands that hold no C or R, text that opens with a dash and
# no letter, other commands' flags, and sentences about gc bd.
cat > "$TMP/sf/clean.sh" <<'FIX'
#!/usr/bin/env bash
gc bd list --rig=r --json
gc bd --city "$CITY" show "$ID"
gc --city "$CITY" bd list
gc bd show "$ID" -- --db
gc bd dolt push --remote origin
gc bd dolt pull --remote origin
gc bd init --remote x
gc bd sync --remote x
gc bd setup claude --global
gc bd db-proxy-child --database x
gc bd --actor me setup claude --global
gc bd --actor me dolt pull --remote origin
gc bd --rig r setup claude --global
gc bd --rig=r setup claude --global
gc bd --city "$CITY" dolt pull --remote origin
gc bd --city=/city dolt pull --remote origin
gc bd update "$ID" --title "--global thing"
gc bd update "$ID" --db-path x
gctk bead read "$ID" --db "$P/.beads"
git -C "$DIR" status
queue-priority.sh settle "$ID" --rig r
echo "gc bd refuses --db"
gc bd show "$ID"; git -C x log
# gc bd takes a store by --rig, never by --db
gc bd list -n 5 -l x --sort=-Created --json
gc bd update "$ID" --append-notes "- Rework it"
FIX
runsf "$TMP/sf/clean.sh"
eq "$RC" 0 "selectors, kept flags, operands, values, other commands and sentences are clean"
eq "$OUT" "" "a clean file prints nothing"

echo "── gc-bd-store-flag: scope ──"

# Test code passes the flags on purpose, to show the refusal.
mkdir -p "$TMP/sf/specs/tk-x" "$TMP/sf/generated/agents" "$TMP/sf/lint-learned.d" \
    "$TMP/sf/pkg/testdata" "$TMP/sf/internal/gcbd/fakegc"
cp "$TMP/sf/refused.sh" "$TMP/sf/specs/tk-x/repro.sh"
cp "$TMP/sf/page.md" "$TMP/sf/generated/agents/prompt.md"
cp "$TMP/sf/refused.sh" "$TMP/sf/lint-learned.d/other-detector.sh"
cp "$TMP/sf/refused.sh" "$TMP/sf/suite.test.sh"
cp "$TMP/sf/refused.sh" "$TMP/sf/gc.stub.sh"
cp "$TMP/sf/call.go" "$TMP/sf/call_test.go"
cp "$TMP/sf/refused.sh" "$TMP/sf/pkg/testdata/run.sh"
cp "$TMP/sf/call.go" "$TMP/sf/internal/gcbd/fakegc/bd.go"
cp "$TMP/sf/refused.sh" "$TMP/sf/refused.txt"
runsf "$TMP/sf/specs/tk-x/repro.sh" "$TMP/sf/generated/agents/prompt.md" \
    "$TMP/sf/lint-learned.d/other-detector.sh" "$TMP/sf/suite.test.sh" "$TMP/sf/gc.stub.sh" \
    "$TMP/sf/call_test.go" "$TMP/sf/pkg/testdata/run.sh" "$TMP/sf/internal/gcbd/fakegc/bd.go" \
    "$TMP/sf/refused.txt" "$TMP/sf/does-not-exist.sh"
eq "$RC" 0 "specs/, generated/, the detector directory, test code, other file types and missing paths are skipped"

echo "── gc-bd-store-flag: a detector that cannot scan says so ──"

OUT="$(PATH="$TMP/shim-awk:$PATH" "$DET_SF" "$TMP/sf/page.md" 2>&1)"; RC=$?
eq "$RC" 2 "a failed scan exits 2, not 0 and not 1"
has "$OUT" "detector cannot scan it" "and says which file it could not scan"
OUT="$(PATH="$TMP/shim-awk:$PATH" "$DET_SF" "$TMP/sf/refused.sh" 2>&1)"; RC=$?
eq "$RC" 2 "a failed read for wrappers exits 2"
has "$OUT" "detector cannot scan them" "and says so"

echo "── every detector: a tool that fails never reads as a clean scan ──"

# The runner tells a broken detector from a clean one only by its exit status,
# so no tool a detector runs may fail into a clean scan. Every executable in
# lint-learned.d/ is run on the fixtures below, which hold a violation of each
# rule, with the tools on PATH replaced by shims. One run fails one call of one
# tool, and across the runs every call fails once. The detector must then exit
# 2 and say why, or report what it reports with every tool working. A detector
# added later is held to the same contract, so these fixtures must carry a
# violation it reports.
CT="$TMP/contract"
mkdir -p "$CT/bin" "$CT/tree/formulas" "$CT/tree/docs" "$CT/tree/skills/x" "$CT/tree/specs/x"

# A shim numbers its own call by creating the first free <tool>.<n> file in
# $GCTK_CALLS with noclobber set. The create is atomic, so calls that run at
# once in one pipeline still get distinct numbers. The redirect hangs on
# `true`, not `:`, because a failed redirect on a special builtin such as `:`
# ends a POSIX shell like dash. The call $GCTK_FAIL names fails the way a
# broken tool does, and every other call runs the real tool. PATH holds only
# these shims and bash, so a detector that runs any other tool reports
# differently under them, and the comparison below says so.
for tool in awk grep sed sort tr cat; do
    real="$(command -v "$tool")" || { echo "no $tool on PATH"; exit 1; }
    cat > "$CT/bin/$tool" <<SHIM
#!/bin/sh
[ -d "\${GCTK_CALLS:-}" ] || { echo "$tool shim: no call log" >&2; exit 3; }
set -C
n=1
until { true > "\$GCTK_CALLS/$tool.\$n"; } 2>/dev/null; do
    n=\$((n + 1))
    [ "\$n" -le 10000 ] || { echo "$tool shim: cannot number its call" >&2; exit 3; }
done
if [ "\${GCTK_FAIL:-}" = "$tool.\$n" ]; then
    echo "$tool: failed by the contract test" >&2
    exit 2
fi
exec "$real" "\$@"
SHIM
    chmod +x "$CT/bin/$tool"
done
ln -s "$(command -v bash)" "$CT/bin/bash"

# ct_run <detector> <file> [<call>] — run a detector on one fixture under the
# shims, failing <call> (such as awk.2) when one is named. It runs from the
# fixture root because doc-filing reads paths relative to the repository root.
# Sets RC and OUT, and leaves one file per tool call in $CT/calls.
ct_run() {
    rm -rf "$CT/calls"; mkdir "$CT/calls"
    OUT="$(cd "$CT/tree" && env PATH="$CT/bin" GCTK_CALLS="$CT/calls" GCTK_FAIL="${3:-}" "$1" "$2" 2>&1)"; RC=$?
}
# ct_locs <output> — the <file>:<line> locations a run reports, sorted.
ct_locs() { printf '%s\n' "$1" | grep -oE '^[^: ]+:[0-9]+:' | sort -u; }

# The fixtures are written with placeholders, as in the sections above, so this
# file carries none of the shapes it plants.
plantct() {
    sed -e 's/@BD@/bd/g' -e 's/@MKT@/mktemp/g' -e 's/@J@/bd_json/g' -e 's/@CTL@/[:cntrl:]/g' \
        -e 's/@GH@/gh/g' -e 's/@NOTES@/--notes/g' -e 's#@OR@#//#g' \
        -e 's/@PF@/pipefail/g' -e 's/@GQ@/grep -q/g' -e 's/@SM@/--set-metadata/g' > "$CT/tree/$1"
}
plantct x.sh <<'FIX'
#!/usr/bin/env bash
set -o @PF@
printf '%s\n' "$X" | @GQ@ x
@BD@ list --json
@MKT@ -d
@J@ "$ID"
x=$(printf '%s' "$J" | tr -d '@CTL@')
@GH@ pr comment 5 --body x
gc @BD@ update "$ID" @NOTES@ "x"
@BD@ close "$GC_BEAD_ID"
ID=$(printf '%s' "$J" | jq -r '.id @OR@ .[0].id')
Y=$(gc @BD@ create "t" --json | jq -r '.id')
gc @BD@ update "$Y" @SM@ k=v
gc @BD@ show "$Y" --db /x
FIX
plantct formulas/x.toml <<'FIX'
[[steps]]
id = "x"
description = """
```bash
for x in $LIST; do echo "$x"; done
echo $V:hello
@BD@ close "$GC_BEAD_ID"
gc @BD@ update "$ID" @NOTES@ "x"
ID=$(printf '%s' "$J" | jq -r '.id @OR@ .[0].id')
@MKT@ -d
@GH@ pr comment 5 --body x
# >>> contract
printf '%s\n' "$X" | @GQ@ x
# <<< contract
```
"""
FIX
plantct docs/x.md <<'FIX'
# x

```bash
# >>> contract
printf '%s\n' "$X" | @GQ@ x
@MKT@ -d
@GH@ pr comment 5 --body x
gc @BD@ update "$ID" @NOTES@ "x"
ID=$(printf '%s' "$J" | jq -r '.id @OR@ .[0].id')
@BD@ close "$GC_BEAD_ID"
# <<< contract
```
FIX
plantct skills/x/SKILL.md <<'FIX'
```bash
for x in $LIST; do echo "$x"; done
echo $V:hello
```
FIX
plantct specs/x/y.md <<'FIX'
# y
FIX

for det in "$HERE"/lint-learned.d/*; do
    [ -f "$det" ] && [ -x "$det" ] || continue
    name="$(basename "$det")"
    reached=0
    for f in x.sh formulas/x.toml docs/x.md skills/x/SKILL.md specs/x/y.md; do
        # With every tool working, a file the detector does not scan, or finds
        # clean, has no finding a failure could lose.
        want="$(cd "$CT/tree" && "$det" "$f" 2>&1)"; wrc=$?
        [ "$wrc" -eq 0 ] && continue
        if [ "$wrc" -ne 1 ]; then
            bad "$name on $f: with every tool working" "exit $wrc: $want"
            continue
        fi
        reached=$((reached + 1))
        ct_run "$det" "$f"
        if [ "$RC" -ne "$wrc" ] || [ "$OUT" != "$want" ]; then
            bad "$name on $f: reports differently under the shims" "so it runs a tool they do not cover; exit $RC: $OUT"
            continue
        fi
        calls=()
        for c in "$CT/calls"/*; do [ -e "$c" ] && calls+=("${c##*/}"); done
        broke=()
        for call in ${calls[@]+"${calls[@]}"}; do
            ct_run "$det" "$f" "$call"
            if [ "$RC" -eq 2 ]; then
                [ -n "$(printf '%s\n' "$OUT" | grep -v ': failed by the contract test$')" ] \
                    || broke+=("$call: exit 2 with no word of its own")
            elif [ "$RC" -ne "$wrc" ] || [ "$(ct_locs "$OUT")" != "$(ct_locs "$want")" ]; then
                broke+=("$call: exit $RC, $(ct_locs "$OUT" | tr '\n' ' ')")
            fi
        done
        if [ "${#broke[@]}" -eq 0 ]; then
            ok "$name on $f: each of its ${#calls[@]} tool calls, failing, is reported or changes nothing"
        else
            bad "$name on $f: a failing tool call changes what it reports" "$(printf '%s; ' "${broke[@]}")"
        fi
        # A file it cannot read is a scan that cannot run. Skipped where the
        # suite runs as root, which reads a file whatever its mode.
        chmod 000 "$CT/tree/$f"
        if [ ! -r "$CT/tree/$f" ]; then
            OUT="$(cd "$CT/tree" && "$det" "$f" 2>&1)"; RC=$?
            eq "$RC" 2 "$name on $f: a file it cannot read exits 2"
        fi
        chmod 644 "$CT/tree/$f"
    done
    [ "$reached" -gt 0 ] || bad "$name: no contract fixture holds a violation it reports" "add one to the fixtures above, or the contract checks nothing for it"
done

echo
echo "lint-learned.d.test.sh: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
