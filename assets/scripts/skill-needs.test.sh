#!/usr/bin/env bash
# skill-needs.test.sh — a pack skill's description is all an agent has to decide
# whether to load the skill. Every agent in the pack receives every pack skill
# at session start, and only the name and description are in its context until
# it loads one. So a description has to carry the words an agent has in mind at
# the moment it feels the need.
#
# Each row of NEEDS is a need an agent wrote in its own words, just before it
# went searching script source, docs and memory for how to act, paired with the
# skill that answers it. Bead ids in a need are elided as <bead>.
# specs/tk-fqw7x2b/hunts.md, and specs/tk-na4bo6e.11/needs.md for the choice of
# a formula, record where each one was found and what the agent did next. The
# test scores every pack skill's name and description against each need and
# fails unless the expected skill scores highest.
#
# The score counts the words a need shares with a description, after common
# words are dropped and word endings stripped, and weights each word by how few
# descriptions carry it, so a word most descriptions use decides little. It is
# a floor, not a model of the agent: a description that fails it lacks the words
# a real need used, and one that passes still has to read well. A description
# that carries more than the load decision fails on its own: over the character
# limit, with a contents list opening on "Covers", or with a step number.
#
# The same file checks the skills' shape and runs their examples. Each skill
# names its neighbors and keeps converse's vocabulary out of its description.
# Each calls every writer as the pack's own copy through the pack command
# `gc <binding> scripts-dir`, leaving the agent to fill in the binding the city
# imports the pack under, so no pack skill names one; the real gc answers that
# command under a renamed import. Every skill and formula names a pack skill to
# load by its catalog name, never by its path, so an agent in any tree loads
# the installed pack's copy.
#
# Where two skills or a fragment and a skill give one command, such as the
# sign-off's retire call or the send to a pool, the suite reads it from one and
# requires it in the other. The prompts that route work include the one
# ask-for-work fragment, and the dispatch fragment's render calls gc-bd-watch.sh
# only through the pack command. A skill keeps no copy of a rule another file
# owns, and names no path or flag the rule retires.
#
# It runs each example whose second step depends on its first under a gc that
# refuses the first step, and fails if anything after it runs. It runs each
# example that calls gctk bead wait or send, and fails unless gctk gets the
# pack's scripts directory. It runs the settle step's stay call, and the rework,
# accept and return calls the settle and continue steps derive from it, through
# the real sign-off's parser, and fails if the parser refuses one. It runs the
# stay's promise and the prs skill's ask through gctk built from this checkout,
# and fails unless each reaches the store. It runs the stay's claim-back before
# a fallback hold, and the hold's record, under a stub gc, and fails unless each
# line prints only for a conversation claimed under the sitting. It runs the
# blocks that write a scaffold, an order, a brief and an epic review's record,
# and fails unless each lands as written or is not reported written when the
# store refuses it. It runs the edit skill's copy of a UI, its checks of an open
# PR and its let-go under stubs, and fails unless the copy runs the command the
# rig declares as its ui_serve_command, the checks run in the tree, and the tree
# goes only once the branch holds its HEAD. It runs the premise re-check's moot
# or benign close, and the dispatch path's withdrawal before an answer, under
# stubs, and fails unless each settles only what it should.
#
# Hermetic: reads the repo, and runs the pack command and the writer call shape
# in a temporary directory outside any git repo, with a stub gc. The one case
# that runs the real gc, the one GC_BIN names, points it at a scratch city that
# is never started, where gc reads the config, lists skills and runs the pack
# command. With no GC_BIN, as in CI, that case prints SKIP.
#
# run-tests-scope: tree

set -u

HERE="$(cd "$(dirname "$0")" && pwd)"
REPO="$HERE/../.."
SKILLS="$REPO/skills"
PROMPT="$REPO/agents/_converse/prompt.template.md"
SETTLE="$REPO/skills/converse-settle/SKILL.md"
CONTINUE="$REPO/skills/converse-continue/SKILL.md"
ITERATE="$REPO/skills/converse-iterate-document/SKILL.md"
EPIC_REVIEW="$REPO/skills/converse-epic-review/SKILL.md"
EPIC_EVAL="$REPO/skills/epic-evaluation/SKILL.md"
STAY="$REPO/skills/converse-stay/SKILL.md"
HOLD="$REPO/skills/converse-hold/SKILL.md"
MECHANIK="$REPO/agents/mechanik/prompt.template.md"
WORK_SKILL="$REPO/skills/work/SKILL.md"
CHOOSE_SKILL="$REPO/skills/choose-formula/SKILL.md"
PRS_SKILL="$REPO/skills/prs/SKILL.md"
DESIGN_DOC="$REPO/docs/design-convoy.md"
BLOCKS="work waits records prs"

# shellcheck source=test-harness.sh
. "$HERE/test-harness.sh"   # its assertions only
PASS=0
FAIL=0
ok() {
    PASS=$((PASS + 1))
    printf '  ok    %s\n' "$1"
}
bad() {
    FAIL=$((FAIL + 1))
    if [ -n "${2:-}" ]; then
        printf '  FAIL  %s\n        %s\n' "$1" "$2"
    else
        printf '  FAIL  %s\n' "$1"
    fi
}

TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-skill-needs-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

# frontmatter <file> <key> — one key's value from a SKILL.md's frontmatter.
frontmatter() {
    awk -v k="$2" '
        NR == 1 && $0 != "---" { exit }
        NR > 1 && $0 == "---" { exit }
        NR > 1 && index($0, k ":") == 1 { v = substr($0, length(k) + 2); sub(/^[ \t]+/, "", v); print v; exit }
    ' "$1"
}

# The corpus: one line per pack skill, "<dir>\t<name> <description>", the text
# an agent's session lists for it.
: >"$TMP/corpus"
for f in "$SKILLS"/*/SKILL.md; do
    [ -r "$f" ] || continue
    d=$(basename "$(dirname "$f")")
    printf '%s\t%s %s\n' "$d" "$(frontmatter "$f" name)" "$(frontmatter "$f" description)" >>"$TMP/corpus"
done

echo "── each building-block skill is a well-formed pack skill ──"
for s in $BLOCKS; do
    f="$SKILLS/$s/SKILL.md"
    if [ ! -r "$f" ]; then
        bad "$s: skills/$s/SKILL.md exists" "missing $f"
        continue
    fi
    name=$(frontmatter "$f" name)
    desc=$(frontmatter "$f" description)
    compat=$(frontmatter "$f" compatibility)
    [ "$name" = "$s" ] && ok "$s: name equals its directory" || bad "$s: name equals its directory" "got '$name'"
    [ -n "$desc" ] && ok "$s: has a description" || bad "$s: has a description"
    [ -n "$compat" ] && ok "$s: declares its compatibility" || bad "$s: declares its compatibility"
    # Every agent reads these descriptions, so they speak in the words any role
    # uses, and say which neighbor to load instead.
    lower=$(printf '%s' "$desc" | tr '[:upper:]' '[:lower:]')
    case "$lower" in
        *sitting* | *converse* | *ruling*) bad "$s: description keeps converse's vocabulary out" "$desc" ;;
        *) ok "$s: description keeps converse's vocabulary out" ;;
    esac
    named=""
    for n in $BLOCKS; do
        [ "$n" = "$s" ] && continue
        case "$lower" in *"use $n"*) named="$named $n" ;; esac
    done
    [ -n "$named" ] && ok "$s: description names a neighbor to use instead ($named )" \
        || bad "$s: description names a neighbor to use instead" "no 'use <work|waits|records|prs>' in: $desc"
done

echo "── every description carries only what decides whether to load the skill ──"
# Every agent holds every description in context in every session, so a
# description says when to load the skill and the body carries the rest
# (docs/skills.md, Frontmatter). The needs below hold a description to the words
# a real need used. These checks hold back what no need asks for: a list of the
# skill's contents, and a step number that goes stale when the steps move. The
# limit sits a little above the longest description the needs justify, because
# the cost is the length, however the text is worded.
DESCRIPTION_LIMIT=650
for f in "$SKILLS"/*/SKILL.md; do
    [ -r "$f" ] || continue
    s=$(basename "$(dirname "$f")")
    desc=$(frontmatter "$f" description)
    [ "${#desc}" -le "$DESCRIPTION_LIMIT" ] && ok "$s: description fits the $DESCRIPTION_LIMIT-character limit" \
        || bad "$s: description fits the $DESCRIPTION_LIMIT-character limit" "${#desc} characters; what goes beyond the load decision belongs in the body"
    case "$desc" in
        Covers\ * | *". Covers "*) bad "$s: description lists no contents" "$desc" ;;
        *) ok "$s: description lists no contents" ;;
    esac
    case "$(printf '%s' "$desc" | tr '[:upper:]' '[:lower:]')" in
        *"step "[0-9]* | *"steps "[0-9]*) bad "$s: description carries no step number" "$desc" ;;
        *) ok "$s: description carries no step number" ;;
    esac
done

echo "── each building-block skill calls the pack's own writers, never a checkout's ──"
# A skill's writers are the pack's own scripts. The pack command
# commands/scripts-dir prints their directory from GC_PACK_DIR, which gc sets
# to the pack it loaded, so an example calls "$(gc <binding> scripts-dir)/<writer>"
# inside the one command that runs it. gc registers the command under the
# binding the city imports the pack as, which a skill's text cannot know, so
# the call leaves <binding> for the agent and the skill says where to read it.
# Nothing looks in the rig checkout or the caller's git toplevel, which can be a
# branch's worktree, and nothing relies on a variable an earlier tool call set,
# since each call starts a fresh shell.
ROOT="$(cd "$REPO" && pwd)"
RESOLVE='"$(gc <binding> scripts-dir)/'
for s in $BLOCKS; do
    f="$SKILLS/$s/SKILL.md"
    [ -r "$f" ] || continue
    found=""
    for probe in 'GC_RIG_ROOT' 'rev-parse --show-toplevel' '"$S/' 'GC_CITY_PATH/rigs'; do
        grep -qF -- "$probe" "$f" && found="$found [$probe]"
    done
    # CONV, the scripts directory a converse sitting sets, as a whole word: the
    # sitting's CONVERSATION, which a writer takes in its environment, is
    # another variable.
    grep -qE '(^|[^A-Za-z0-9_])CONV([^A-Za-z0-9_]|$)' "$f" && found="$found [CONV]"
    [ -z "$found" ] && ok "$s: looks for no writer in a checkout or a variable an earlier call set" \
        || bad "$s: looks for no writer in a checkout or a variable an earlier call set" "found:$found"
    refs=$(grep -oF -- "$RESOLVE" "$f" | wc -l | tr -d ' ')
    # The gctk-bin block names the city's build of gctk, which is no writer of
    # the pack's, by the one definition gctk-bin.test.sh holds.
    stray=$(awk '/# >>> gctk-bin$/ { skip = 1; next } /# <<< gctk-bin$/ { skip = 0; next } !skip' "$f" \
        | grep -oE '"\$(\{[^}]*\}|[A-Za-z_][A-Za-z_0-9]*)/[A-Za-z0-9._-]+' | sort -u | tr '\n' ' ')
    [ -z "$stray" ] && ok "$s: every writer an example calls goes through the pack command" \
        || bad "$s: every writer an example calls goes through the pack command" "stray: $stray"
    # A skill that names no pack script and no binding calls none of the pack's
    # writers, so it has none to resolve and no binding to name.
    if [ "${refs:-0}" -eq 0 ] && ! grep -qE -- '<binding>|\.sh([^A-Za-z0-9_]|$)' "$f"; then
        ok "$s: names no pack script, so it resolves none and names no binding"
        continue
    fi
    [ "${refs:-0}" -gt 0 ] && ok "$s: calls its writers through gc <binding> scripts-dir (calls: $refs)" \
        || bad "$s: calls its writers through gc <binding> scripts-dir" "no $RESOLVE<writer>\" call found"
    tr '\n' ' ' <"$f" >"$TMP/joined-$s"
    if grep -qF "\`gc-toolkit\` in \`gc-toolkit.$s\`" "$TMP/joined-$s" \
        && grep -qF "\`gc skill list\` prints it in this skill's FROM column" "$TMP/joined-$s"; then
        ok "$s: says where the agent reads the binding: this skill's name, and gc skill list's FROM"
    else
        bad "$s: says where the agent reads the binding" "no \`gc-toolkit\` in \`gc-toolkit.$s\` with gc skill list's FROM column"
    fi
done
# gc answers `gc gc-toolkit <command>` only in a city that imports the pack as
# gc-toolkit, so no pack skill writes that binding into a command.
bound=$(grep -lE 'gc gc-toolkit [a-z]' "$SKILLS"/*/SKILL.md 2>/dev/null | sed "s#^$SKILLS/##" | tr '\n' ' ')
[ -z "$bound" ] && ok "no pack skill writes a binding into a gc command" \
    || bad "no pack skill writes a binding into a gc command" "found in: $bound"

echo "── a skill or formula names a pack skill to load by its catalog name, never its path ──"
# An agent's skill catalog links each pack skill, under its catalog name
# gc-toolkit.<name>, into the installed pack. A path to the skill,
# skills/<name>/SKILL.md or skills/<name>, resolves against whatever tree the
# agent stands in: in another rig it names nothing, and in a gc-toolkit
# worktree it opens that tree's copy, such as a branch under review. A path
# that goes on into a skill's directory names a file there, not the skill.
#
# A path that names a file to edit stays a path. The feedback distiller's
# formula and its rubric name the skills its proposals change, which the
# polecat that builds a proposal edits in its own checkout, and the formula
# reads the rubric from origin/main as a git object. EDIT_TARGETS holds each of
# those files with each skill it names that way, and nothing else is exempt.
EDIT_TARGETS="formulas/mol-feedback-distiller.toml:learning-distill
formulas/mol-feedback-distiller.toml:review-correctness
skills/learning-distill/SKILL.md:learning-distill
skills/learning-distill/SKILL.md:review-correctness"
# skill_paths <root> — each path to a pack skill in the text of <root>'s skills
# and formulas, as "<file>:<line>: <path>", leaving out EDIT_TARGETS.
skill_paths() {
    (
        cd "$1" || exit 1
        names=""
        for f in skills/*/SKILL.md; do
            [ -r "$f" ] && names="$names $(basename "$(dirname "$f")")"
        done
        files=()
        while IFS= read -r f; do files+=("$f"); done < <(
            { find skills -type f; ls formulas/*.toml 2>/dev/null; } | LC_ALL=C sort
        )
        [ "${#files[@]}" -gt 0 ] || exit 0
        LC_ALL=C awk -v names="$names" -v targets="$(printf '%s' "$EDIT_TARGETS" | tr '\n' ' ')" '
            BEGIN {
                n = split(names, a, " ")
                for (i = 1; i <= n; i++) skill[a[i]] = 1
                n = split(targets, a, " ")
                for (i = 1; i <= n; i++) { split(a[i], p, ":"); target[p[1], p[2]] = 1 }
            }
            {
                rest = $0 " "
                while (match(rest, /skills\/[a-z0-9][a-z0-9-]*/)) {
                    name = substr(rest, RSTART + 7, RLENGTH - 7)
                    rest = substr(rest, RSTART + RLENGTH)
                    path = ""
                    if (rest ~ /^\/SKILL\.md/) path = "skills/" name "/SKILL.md"
                    else if (rest !~ /^\/?([A-Za-z0-9_-]|\.[A-Za-z0-9])/) path = "skills/" name
                    if (path != "" && (name in skill) && !((FILENAME, name) in target))
                        printf "%s:%d: %s\n", FILENAME, FNR, path
                }
            }
        ' "${files[@]}"
    )
}
hits=$(skill_paths "$ROOT")
if [ -z "$hits" ]; then
    ok "no pack skill or formula names a pack skill to load by its path"
else
    bad "no pack skill or formula names a pack skill to load by its path" \
        "name each one gc-toolkit.<name>; a file a proposal edits is an EDIT_TARGETS entry:"
    printf '%s\n' "$hits" | sed 's/^/          /'
fi
FX="$TMP/skill-paths"
mkdir -p "$FX/formulas" "$FX/skills/a" "$FX/skills/b" "$FX/skills/learning-distill" "$FX/skills/review-correctness"
: >"$FX/skills/b/SKILL.md"
: >"$FX/skills/review-correctness/SKILL.md"
cat >"$FX/skills/a/SKILL.md" <<'MD'
Write the script by following `skills/b/SKILL.md`.
Deliver it the way the method in skills/b says.
Load `gc-toolkit.b` before you judge.
Its anchor goes in skills/b/ledger.md, and a check's method in skills/review-<check>/.
MD
cat >"$FX/formulas/mol-x.toml" <<'TOML'
description = "A bead whose work becomes the script, generated by following skills/b/SKILL.md."
TOML
cat >"$FX/formulas/mol-feedback-distiller.toml" <<'TOML'
RUBRIC_PATH="skills/learning-distill/SKILL.md"
- review-rubric -> skills/review-correctness/SKILL.md, What to check
Write each proposal the way skills/b/SKILL.md says.
TOML
cat >"$FX/skills/learning-distill/SKILL.md" <<'MD'
or a change to the correctness method itself (`skills/review-correctness/SKILL.md`)
a proposal against `skills/learning-distill/SKILL.md` rides the same pipeline
MD
got=$(skill_paths "$FX")
hit() { printf '%s\n' "$got" | grep -qxF -- "$1"; }
seen="got: $(printf '%s' "$got" | tr '\n' ';')"
hit 'skills/a/SKILL.md:1: skills/b/SKILL.md' && hit 'skills/a/SKILL.md:2: skills/b' \
    && ok "a skill that names a pack skill by its path fails, as skills/<name>/SKILL.md and as skills/<name>" \
    || bad "a skill that names a pack skill by its path fails, as skills/<name>/SKILL.md and as skills/<name>" "$seen"
hit 'formulas/mol-x.toml:1: skills/b/SKILL.md' && ok "a formula that names a pack skill by its path fails" \
    || bad "a formula that names a pack skill by its path fails" "$seen"
! printf '%s\n' "$got" | grep -qE '^(skills/learning-distill/SKILL\.md|formulas/mol-feedback-distiller\.toml:[12]):' \
    && hit 'formulas/mol-feedback-distiller.toml:3: skills/b/SKILL.md' \
    && ok "the distiller's edit targets pass, and its path to a skill it does not edit fails" \
    || bad "the distiller's edit targets pass, and its path to a skill it does not edit fails" "$seen"
! printf '%s\n' "$got" | grep -qE '^skills/a/SKILL\.md:[34]:' \
    && ok "a catalog name, a file in a skill's directory and a path to no pack skill pass" \
    || bad "a catalog name, a file in a skill's directory and a path to no pack skill pass" "$seen"

echo "── gc <binding> scripts-dir prints the scripts of the pack gc loaded ──"
CMD="$ROOT/commands/scripts-dir/run.sh"
[ -x "$CMD" ] && ok "commands/scripts-dir/run.sh is an executable pack command" \
    || bad "commands/scripts-dir/run.sh is an executable pack command" "missing or not executable: $CMD"
mkdir -p "$TMP/away" "$TMP/no-scripts"
got=$(cd "$TMP/away" && env -u GC_PACK_DIR GC_PACK_DIR="$ROOT" "$CMD" 2>/dev/null)
[ "$got" = "$ROOT/assets/scripts" ] && ok "it prints GC_PACK_DIR's assets/scripts" \
    || bad "it prints GC_PACK_DIR's assets/scripts" "printed '$got'"
if got=$(cd "$TMP/away" && env -u GC_PACK_DIR "$CMD" 2>/dev/null); then
    bad "with GC_PACK_DIR unset it fails" "exited 0 and printed '$got'"
else
    [ -z "$got" ] && ok "with GC_PACK_DIR unset it fails and prints nothing" \
        || bad "with GC_PACK_DIR unset it fails and prints nothing" "printed '$got'"
fi
if got=$(cd "$TMP/away" && env GC_PACK_DIR="$TMP/no-scripts" "$CMD" 2>/dev/null); then
    bad "with no assets/scripts under GC_PACK_DIR it fails" "exited 0 and printed '$got'"
else
    ok "with no assets/scripts under GC_PACK_DIR it fails"
fi
# gc registers a pack command under the binding the city imports the pack as,
# and under no other name, and runs it with GC_PACK_DIR set to the pack's root
# and the caller's arguments. The stub gc below does the same for a city that
# imports the pack as kit. The skills' call shape with that binding filled in
# then holds in a fresh bash and zsh, and the same call naming gc-toolkit fails,
# because its writer path names no file.
mkdir -p "$TMP/stub"
cat >"$TMP/stub/gc" <<STUB
#!/usr/bin/env bash
[ "\$1 \$2" = "kit scripts-dir" ] || { echo "gc: unknown command \\"\$1\\"" >&2; exit 1; }
GC_PACK_DIR="$ROOT" exec "$CMD"
STUB
chmod +x "$TMP/stub/gc"
# call_files <binding> — the skills' call shape with <binding> filled in: one
# file prints the path the call resolves, and one runs the writer there.
call_files() {
    printf 'printf "%%s" %sgc-helm.sh"\n' "${RESOLVE/<binding>/$1}" >"$TMP/call-path-$1"
    printf '%sgc-helm.sh" --help >/dev/null 2>&1\n' "${RESOLVE/<binding>/$1}" >"$TMP/call-writer-$1"
}
call_files kit
call_files gc-toolkit
# phys <path> — <path> with every symlink in its directory resolved.
phys() { (cd "$(dirname "$1")" 2>/dev/null && printf '%s/%s' "$(pwd -P)" "$(basename "$1")"); }
WANT="$(phys "$ROOT/assets/scripts/gc-helm.sh")"
shells="bash"
command -v zsh >/dev/null 2>&1 && shells="bash zsh"
for sh_ in $shells; do
    run=$sh_
    [ "$sh_" = zsh ] && run="zsh -f"
    got=$(cd "$TMP/away" && env -u GC_PACK_DIR -u BASH_ENV -u ENV PATH="$TMP/stub:$PATH" $run "$TMP/call-path-kit" 2>/dev/null)
    [ "$got" = "$ROOT/assets/scripts/gc-helm.sh" ] && ok "($sh_) the call with the city's binding resolves to the pack's own writer" \
        || bad "($sh_) the call with the city's binding resolves to the pack's own writer" "resolved '$got'"
    if (cd "$TMP/away" && env -u GC_PACK_DIR -u BASH_ENV -u ENV PATH="$TMP/stub:$PATH" $run "$TMP/call-writer-kit") 2>/dev/null; then
        ok "($sh_) …and the writer there runs"
    else
        bad "($sh_) …and the writer there runs" "gc-helm.sh --help through the call failed"
    fi
    if [ -e /gc-helm.sh ]; then
        bad "($sh_) the same call naming gc-toolkit fails" "/gc-helm.sh exists on this host, so the case cannot tell"
    elif (cd "$TMP/away" && env -u GC_PACK_DIR -u BASH_ENV -u ENV PATH="$TMP/stub:$PATH" $run "$TMP/call-writer-gc-toolkit") 2>/dev/null; then
        bad "($sh_) the same call naming gc-toolkit fails" "it exited 0"
    else
        ok "($sh_) the same call naming gc-toolkit fails"
    fi
done

echo "── under a renamed import, the real gc answers the binding the skill names ──"
# The stub above stands in for gc's registration; this case runs gc itself. A
# city that imports the pack as [imports.kit] lists the work skill as kit.work
# with kit as its FROM, answers gc kit scripts-dir with this pack's scripts, and
# has no gc gc-toolkit command at all. The scratch city is never started: gc
# reads its config, lists its skills and runs the pack command, with GC_CITY
# naming it and nothing in the environment naming a live city, rig or store.
# The real gc is the one GC_BIN names, which tools/run-tests.sh hands on as
# RUN_TESTS_GC_BIN.
REAL_GC="${RUN_TESTS_GC_BIN:-${GC_BIN:-}}"
if [ -z "$REAL_GC" ] || [ ! -x "$REAL_GC" ]; then
    printf '  SKIP  GC_BIN names no gc, so the renamed import was not checked against the real gc (set GC_BIN to run it)\n'
else
    CITY="$TMP/city-kit"
    mkdir -p "$CITY" "$TMP/real-gc" "$TMP/gc-home"
    ln -s "$REAL_GC" "$TMP/real-gc/gc"
    printf '[workspace]\nprovider = "claude"\n\n[providers.claude]\nbase = "builtin:claude"\n\n[providers.codex]\nbase = "builtin:codex"\n\n[providers.gemini]\nbase = "builtin:gemini"\n' >"$CITY/city.toml"
    printf '[pack]\nname = "skill-needs-probe"\nschema = 2\n\n[imports.kit]\nsource = "%s"\n' "$ROOT" >"$CITY/pack.toml"
    # in_city <command...> — run in the scratch city, with the real gc first on PATH.
    in_city() {
        (cd "$CITY" && env -u GC_CITY_PATH -u GC_RIG -u GC_RIG_ROOT -u GC_DIR -u GC_PACK_DIR \
            -u BEADS_DIR -u GC_BEADS_SCOPE_ROOT -u GC_DOLT_PORT -u BEADS_DOLT_SERVER_PORT -u BASH_ENV -u ENV \
            GC_CITY="$CITY" GC_HOME="$TMP/gc-home" PATH="$TMP/real-gc:$PATH" "$@")
    }
    binding=$(in_city gc skill list --json 2>/dev/null \
        | jq -r '[.entries[]? | select((.path // "") | endswith("/skills/work/SKILL.md")) | .source] | unique | join(" ")')
    [ "$binding" = kit ] && ok "gc lists the work skill with FROM kit, the binding the city imports the pack as" \
        || bad "gc lists the work skill with FROM kit, the binding the city imports the pack as" "FROM '$binding'"
    for sh_ in $shells; do
        run=$sh_
        [ "$sh_" = zsh ] && run="zsh -f"
        got=$(in_city $run "$TMP/call-path-kit" 2>/dev/null)
        [ -n "$got" ] && [ "$(phys "$got")" = "$WANT" ] && ok "($sh_) with kit filled in, the real gc resolves the call to the pack's own writer" \
            || bad "($sh_) with kit filled in, the real gc resolves the call to the pack's own writer" "resolved '$got'"
        if in_city $run "$TMP/call-writer-kit" 2>/dev/null; then
            ok "($sh_) …and the writer there runs"
        else
            bad "($sh_) …and the writer there runs" "gc-helm.sh --help through the call failed"
        fi
    done
    if in_city gc gc-toolkit scripts-dir >/dev/null 2>&1; then
        bad "the real gc has no gc gc-toolkit scripts-dir under [imports.kit]" "it exited 0"
    else
        ok "the real gc has no gc gc-toolkit scripts-dir under [imports.kit]"
    fi
fi

echo "── where two skills give one command they give it alike, and no skill keeps a rule another owns ──"
lacks() {
    if contains "$(cat "$3")" "$2"; then bad "$1" "$4"; else ok "$1"; fi
}
# agree <label> <anchor> <from> <file-a> <file-b>: the first line of file-a
# that holds <anchor>, from <from> to its end, is in file-b too, so the two
# files give one command.
agree() {
    local seg
    seg=$(grep -m1 -F -- "$2" "$4" | sed 's/[[:space:]]*\\$//')
    case "$seg" in *"$3"*) seg="$3${seg#*"$3"}" ;; *) seg="" ;; esac
    if [ -n "$seg" ] && contains "$(cat "$5")" "$seg"; then ok "$1"; else bad "$1" "${seg:-no line with $2 and $3 in $4} is not in $5"; fi
}
agree "the settle skill's retire call is the prs skill's" '--retire not-needed' '--ruled yes' "$SETTLE" "$PRS_SKILL"
agree "the continue step's answer through the writer is the epic review's" '--answer <gate>' 'converse-signoff.sh"' "$CONTINUE" "$EPIC_REVIEW"
# Where new work is filed has two cases (docs/component-model.md, I1). A
# dependency sits beside the bead that waits on it, because bd refuses a blocks
# edge from a parent to its own descendant. Work that decomposes an epic is that
# epic's member, and nothing makes the epic wait on it. A blanket "never under
# the bead it came from" would keep an epic's own decomposition out of it.
lacks "…and no blanket rule keeps new work out from under the bead it came from" \
    'Never file it under the bead it came from' "$WORK_SKILL" \
    "an epic's decomposition is filed under that epic, even when the epic is the bead it came from"
lacks "…in the body or in the description every agent reads" \
    'never under the bead it came from' "$WORK_SKILL" \
    "the description carries the rule to every role, so it states both cases"
tr -s '[:space:]' ' ' <"$SETTLE" >"$TMP/settle-squeezed"
# The sitting makes the subject's wait on work it sends in the send's own
# block, so the wait holds the subject before any gate is answered, and the
# sign-off names none.
lacks "…and no sentence says a wait the store refuses only warns" 'A wait the store refuses only warns' "$TMP/settle-squeezed" \
    "the sign-off stops when takeaway cannot wire a wait"
lacks "…and keeps no blanket rule against filing under the subject" \
    'Never file it under the subject' "$SETTLE" \
    "an epic subject's decomposition is filed as its member"
# A gate can hold a merge, so a sitting answers every gate through the sign-off
# writer, which carries out what the ruling does to the PR first.
lacks "…and never through a bare gate resolve" 'gc bd gate resolve <gate>' "$CONTINUE" \
    "a bare resolve releases what the gate holds before the ruling's rework or retirement is in place"
# One writer starts a recommendation, under the bead's acceptance lock and a
# token that finds a start an Accept that stopped part way already poured. A
# sling of the agent's own pours the formula again once that run has finished.
lacks "…and writes no recommendation record of its own" 'gc.recommendation' "$WORK_SKILL" \
    "a write of the record of its own bypasses Accept's lock and token, and starts the recommendation twice"
tr -s '[:space:]' ' ' <"$PROMPT" >"$TMP/prompt-stay"
# A full context ends no sitting. The provider compacts the thread, and the
# sitting runs the entry again before anything else and goes on with its
# conversation, so the only early ending left is one the operator asks for.
tr -s '[:space:]' ' ' <"$SETTLE" >"$TMP/settle-early"
tr -s '[:space:]' ' ' <"$REPO/skills/converse-edit/SKILL.md" >"$TMP/edit-early"
for f in "$TMP/prompt-stay" "$TMP/settle-early" "$TMP/edit-early"; do
    lacks "$(basename "$f"): no sitting ends because its context runs low" 'context runs low' "$f" \
        "a sitting whose context fills is compacted and goes on"
    lacks "$(basename "$f"): …nor for low context" 'for low context' "$f" \
        "a sitting whose context fills is compacted and goes on"
done
# A compaction keeps the thread and the claim, so the entry reads a hold that
# stands as interrupted. A turn of the operator's that the sitting had not
# finished, such as a ruling a summary quotes, comes before the wait.
tr -s '[:space:]' ' ' <"$CONTINUE" >"$TMP/continue-restart"
lacks "…and never waits while a turn of the operator's is unfinished" \
    'Your thread holds the framing you posted.** Wait for the operator' "$TMP/continue-restart" \
    "a compaction's summary can quote a ruling the sitting has not carried out"
# A compaction can come between the sign-off and the steps a sitting takes
# after it, such as the hand-back, whether the sign-off closed the
# conversation or handed it back to the operator's queue. The entry then finds
# no conversation, so the sitting takes those steps before it drains.
lacks "…and never drains on none before that message" \
    '| `none` | No conversation is assigned to this session. | `gc runtime drain-ack`, and stop. |' "$TMP/prompt-stay" \
    "a compaction between a sign-off and its message leaves the entry no conversation"
lacks "…and reconstructs no entry from a conversation's notes" 'staying:' "$PROMPT" \
    "the entry reads the record; the prompt acts on what it prints"
# A stay waits for one piece of work, through the gate its promise creates.
tr -s '[:space:]' ' ' <"$STAY" >"$TMP/stay-squeezed"
lacks "…and no stay waits on a convoy" 'convoy' "$STAY" \
    "a stay waits for one piece of work through its gate"
# Context that runs low during a return changes which session finishes the
# comparison, never whether it is done: the sitting compacts and goes on, or
# records a hand-over that the next session on the conversation starts from.
lacks "…nor lets a sitting sign off without it" 'say so in a hand-back and sign off the same way' "$TMP/stay-squeezed" \
    "the comparison stays owed when context runs low, and another session finishes it"
# Gas City's context advisory, which tells a session to reset itself, is off
# for every sitting, so no return is handed over on its notice.
lacks "…and no return is handed over on Gas City's context notice, which no sitting gets" \
    "context notice" "$TMP/stay-squeezed" "every converse template turns the advisory off"
# The roles that route work point at the four skills through one fragment, so
# the pointer is written once: each prompt includes it and keeps no copy of its
# own. The skill descriptions every agent sees say when to load each skill, so
# no prompt restates that, and no prompt singles out one formula.
ASK="$REPO/template-fragments/ask-for-work.template.md"
ASK_NAME=$(sed -nE '1s/^\{\{ define "([^"]+)" \}\}.*/\1/p' "$ASK")
for f in "$PROMPT" "$MECHANIK"; do
    role=$(basename "$(dirname "$f")")
    if [ -n "$ASK_NAME" ] && grep -qF "{{ template \"$ASK_NAME\" . }}" "$f"; then ok "$role: the prompt includes that fragment"
    else bad "$role: the prompt includes that fragment" "no {{ template \"$ASK_NAME\" . }} in $f"; fi
    tr '\n' ' ' <"$f" >"$TMP/joined-$role"
    lacks "$role: …and keeps no copy of its own" '`records` or `prs`' "$TMP/joined-$role" \
        "the ask-for-work fragment says it once for every prompt that includes it"
done
lacks "the mechanik prompt does not single out a design-first initiative" 'design-first initiative' "$MECHANIK" \
    "choosing a formula is the choose-formula skill's"
lacks "the converse prompt does not single out a design-convoy" 'design-convoy included' "$PROMPT" \
    "choosing a formula is the choose-formula skill's"
lacks "the prompt no longer carries the design-convoy questions" 'design-convoy-routing' "$PROMPT" \
    "choosing the formula is the choose-formula skill's"
# Every converse framing is composed from the prompt's hand-back definition.
# These read the prompt with its whitespace squeezed, so a re-wrap keeps them.
PROMPT_JOINED="$TMP/prompt-squeezed"
tr -s '[:space:]' ' ' <"$PROMPT" >"$PROMPT_JOINED"
lacks "…in place of a closing hand-back the operator acts on from its last lines" \
    'from its last several lines alone' "$PROMPT_JOINED" "the message is one brief, written once"
# The operator profile every sitting renders says what an option's cost is, so
# the prompt leaves that sentence to the profile.
lacks "…in place of a rule on wording an option that accepts a known defect" \
    'An option that accepts a known defect' "$PROMPT_JOINED" \
    "leaving things as they are is an option only when it has a case of its own"
lacks "…in place of an upside and a downside" 'true downside' "$PROMPT_JOINED" \
    "an option is stated by what it ships and what it asks of the operator"
lacks "…and leaves the operator profile's sentence on an option's cost to the profile" \
    "An option's cost is" "$PROMPT_JOINED" \
    "the operator profile, which every sitting renders, states what an option's cost is"
lacks "the hold skill points at the shape and keeps no copy of its order" 'detail and evidence' \
    "$SKILLS/converse-hold/SKILL.md" "the prompt's definition is the one place a framing's order is stated"
lacks "the choose-formula skill carries no one formula's variables" 'design_gated' "$CHOOSE_SKILL" \
    "a formula's own description says when it fits and how to tune it"
lacks "the work skill leaves what a send that names no formula runs to the choose-formula skill" \
    'default_sling_formula' "$WORK_SKILL" "the choose-formula skill states it once, beside the formulas"
# Which work a formula fits is its own catalog line and description, the text
# `gc formula catalog` and `gc formula show` print and the choose-formula skill
# reads. A doc describes the pattern; it does not tell an agent which formula
# to choose.
lacks "the choose-formula skill sends an agent to no doc" 'any doc a description names' "$CHOOSE_SKILL" \
    "the description is where an agent's choice comes from"
lacks "the design-convoy doc carries no formula choice for an agent" 'When to reach for it' "$DESIGN_DOC" \
    "which work a formula fits is its own description, which the choose-formula skill reads"
# The effort recipe pushes the effort's branch. Read with whitespace squeezed,
# so a re-wrap keeps it.
WORK_JOINED="$TMP/work-squeezed"
tr -s '[:space:]' ' ' <"$WORK_SKILL" >"$WORK_JOINED"
lacks "the work skill claims no scope the recipe's push breaks" 'nothing here changes a repo.' "$WORK_JOINED" \
    "the effort recipe pushes the effort's branch"
# fenced_block <file> <marker> — the fenced bash block that holds <marker>, with
# the fence's own indent taken off each of its lines.
fenced_block() {
    awk -v m="$2" '
        /^[ \t]*```/ {
            if (inb) { if (hit) { printf "%s", buf; exit } inb = 0; buf = ""; hit = 0 }
            else if ($0 ~ /```bash[ \t]*$/) { inb = 1; match($0, /^[ \t]*/); ind = RLENGTH }
            next
        }
        inb {
            l = $0
            if (ind > 0 && substr(l, 1, ind) ~ /^[ \t]+$/) l = substr(l, ind + 1)
            buf = buf l "\n"
            if (index($0, m)) hit = 1
        }
    ' "$1"
}
# The dispatch fragment renders into the keeper's prompt. The keeper comes from
# the gascity-keeper sub-pack, and a pack path rendered for it names that
# sub-pack, which holds none of the scripts the fragment calls. So the render
# calls the watch through the pack command, which resolves to the pack's own
# copy. The mechanik comes from this pack, so its prompt calls its watch under
# the binding it is rendered with, which the seed audit renders as gc-toolkit.
DISPATCH="$REPO/template-fragments/watch-dispatched-work.template.md"
KEEPER_RENDER="$REPO/generated/seed-audit/agents/keeper.render.md"
MECHANIK_RENDER="$REPO/generated/seed-audit/agents/mechanik.render.md"
agree "the dispatch fragment's send is the work skill's" 'bead send <bead>' 'GCTK_SCRIPTS_DIR=' "$DISPATCH" "$WORK_SKILL"
# named_only_via <render> <script> [<binding>] — prose names a script by its bare
# name in backticks. Every other mention is a call, and goes through the pack
# command under <binding>, the placeholder itself when none is given.
named_only_via() {
    call="\"\$(gc ${3:-<binding>} scripts-dir)/$2\""
    named=$(grep -oF -- "$2" "$1" | wc -l | tr -d ' ')
    prose=$(grep -oF -- "\`$2\`" "$1" | wc -l | tr -d ' ')
    via=$(grep -oF -- "$call" "$1" | wc -l | tr -d ' ')
    [ "$via" -gt 0 ] && [ "$named" = "$((via + prose))" ] && ok "…and names $2 no other way ($via calls)" \
        || bad "…and names $2 no other way" "$via of its $((named - prose)) calls go through the pack command"
}
# The wait is gctk's verb, from the binary the city builds, so the render names
# no pack path for it and reaches the same binary whichever pack it came from.
lacks "…and names no script for it" 'deferred-dispatch.sh' "$KEEPER_RENDER" "the wait is gctk bead wait, and no script of the pack writes it"
named_only_via "$KEEPER_RENDER" gc-bd-watch.sh
named_only_via "$MECHANIK_RENDER" gc-bd-watch.sh gc-toolkit
script=gc-bd-watch.sh
call="\"\$(gc <binding> scripts-dir)/$script\""
printf 'printf "%%s" %s\n' "${call/<binding>/kit}" >"$TMP/fragment-call-$script"
got=$(cd "$TMP/away" && env -u GC_PACK_DIR -u BASH_ENV -u ENV PATH="$TMP/stub:$PATH" bash "$TMP/fragment-call-$script" 2>/dev/null)
[ "$got" = "$ROOT/assets/scripts/$script" ] && [ -x "$got" ] \
    && ok "with the city's binding filled in, the fragment's call resolves to the pack's own $script" \
    || bad "with the city's binding filled in, the fragment's call resolves to the pack's own $script" "resolved '$got'"

echo "── a problem in software the rig does not own goes through one skill ──"
# It arises rarely, so its procedure is a skill the situation loads rather than
# a section every polecat run carries, and each command is stated there once.
# Nothing in the skill drafts a send or asks the operator anything.
EXTERNAL="$SKILLS/external-issue/SKILL.md"
OUTBOUND="$REPO/docs/outbound-sends.md"
[ "$(frontmatter "$EXTERNAL" name)" = "$(basename "$(dirname "$EXTERNAL")")" ] && ok "external-issue: name equals its directory" \
    || bad "external-issue: name equals its directory"
[ -n "$(frontmatter "$EXTERNAL" compatibility)" ] && ok "external-issue: declares its compatibility" \
    || bad "external-issue: declares its compatibility"
for f in "$REPO/template-fragments/polecat-doctrine.template.md" "$REPO/agents/polecat/prompt.template.md" "$REPO/agents/polecat-codex/prompt.template.md"; do
    lacks "$(basename "$f"): leaves a problem in someone else's software to the skill" 'upstream-finding' "$f" \
        "this runs on every polecat turn and applies rarely, so it lives in the skill"
done
fences=$(grep -c '^ *```' "$OUTBOUND")
[ "$fences" = 0 ] && ok "the outbound-sends doc holds no command block: each command an agent runs lives in the skill" \
    || bad "the outbound-sends doc holds no command block: each command an agent runs lives in the skill" "$fences fence lines"
lacks "the skill gives a finding no pack kind: bd's status, label and edge carry it" 'task_kind' "$EXTERNAL" \
    "nothing counts findings or branches on one, and bd's status, label and edge carry it, the primitives a new kind of bead looks for first (AGENTS.md)"
for probe in '--status deferred' 'isSecurityPolicyEnabled' 'private-vulnerability-reporting'; do
    lacks "…and the doc does not: $probe" "$probe" "$OUTBOUND" "each command an agent runs lives only in the skill"
done
for probe in 'human-gate.sh' 'gh issue create' 'gh pr create' 'gh issue comment' 'upstream-finding.sh'; do
    lacks "the skill drafts no send and asks nothing: no $probe" "$probe" "$EXTERNAL" \
        "a finding is set aside with nothing drafted and no question owed; the send is drafted when the operator picks it up"
done

echo "── a step that depends on the one before it runs only once that one succeeded ──"
# An example that records an outcome and then closes, files a bead and then
# sends it, or adds a wait and then arms, chains the second step onto the first
# with &&. Run apart, a refused first step lets the second act on what never
# happened: a close with no recorded outcome, a sling of a bead never filed, or
# an arm with no edge, which sends its bead on the next pass. Each example
# runs as written, its placeholders filled, under a stub gc that refuses its
# first call, and nothing may run after that call.
CH="$TMP/chain"
mkdir -p "$CH/bin" "$CH/pack/assets/scripts"
cat >"$CH/bin/gc" <<'STUB'
#!/usr/bin/env bash
# Logs each call on one line, and refuses the one numbered CHAIN_FAIL_AT. It answers
# scripts-dir under any binding, prints an id for a create, and applies an
# update's --set-metadata and --unset-metadata to a store of one file per key.
# An --append-notes adds to one notes file that a show prints.
# A dep add records its edge as a "<waiting> <blocker>" line that a dep list
# prints and a dep remove deletes, in the one store a --rig names or not.
n=$(( $(cat "$CHAIN_DIR/count" 2>/dev/null || echo 0) + 1 ))
echo "$n" >"$CHAIN_DIR/count"
{ printf 'gc %s' "$*" | tr '\n' ' '; echo; } >>"$CHAIN_DIR/log"
if [ "$n" = "${CHAIN_FAIL_AT:-}" ]; then echo "gc: refused" >&2; exit 1; fi
[ "${2:-}" = scripts-dir ] && { printf '%s\n' "$CHAIN_DIR/pack/assets/scripts"; exit 0; }
[ "${1:-} ${2:-}" = "bd --rig" ] && set -- bd "${@:4}"
case "$1 ${2:-}" in
    "bd create") echo '{"id":"tk-new"}' ;;
    "bd update")
        shift 3
        while [ $# -gt 0 ]; do
            case "$1" in
                --set-metadata) printf '%s' "${2#*=}" >"$CHAIN_DIR/store/${2%%=*}"; shift 2 ;;
                --unset-metadata) rm -f "$CHAIN_DIR/store/$2"; shift 2 ;;
                --append-notes) printf '%s\n' "$2" >>"$CHAIN_DIR/notes"; shift 2 ;;
                *) shift ;;
            esac
        done ;;
    "bd show") jq -Rs '[{notes: .}]' "$CHAIN_DIR/notes" ;;
    "bd dep")
        case "${3:-}" in
            add)
                printf '%s %s\n' "$4" "$5" >>"$CHAIN_DIR/edges"
                echo "✓ Added dependency: $4 depends on $5 (blocks)" ;;
            remove)
                grep -vxF -- "$4 $5" "$CHAIN_DIR/edges" >"$CHAIN_DIR/edges.new"
                mv "$CHAIN_DIR/edges.new" "$CHAIN_DIR/edges" ;;
            list)
                awk -v w="$4" '$1 == w { printf "%s{\"id\":\"%s\",\"dependency_type\":\"blocks\"}", (n++ ? "," : "["), $2 }
                    END { print (n ? "]" : "[]") }' "$CHAIN_DIR/edges" ;;
        esac ;;
esac
exit 0
STUB
cat >"$CH/pack/assets/scripts/bead-rehome.sh" <<'STUB'
#!/usr/bin/env bash
# Logs its call, numbered with gc's, and refuses the one numbered CHAIN_FAIL_AT.
n=$(( $(cat "$CHAIN_DIR/count" 2>/dev/null || echo 0) + 1 ))
echo "$n" >"$CHAIN_DIR/count"
{ printf 'writer %s %s' "${0##*/}" "$*" | tr '\n' ' '; echo; } >>"$CHAIN_DIR/log"
if [ "$n" = "${CHAIN_FAIL_AT:-}" ]; then echo "writer: refused" >&2; exit 1; fi
exit 0
STUB
cat >"$CH/bin/gctk" <<'STUB'
#!/usr/bin/env bash
# Logs its call, numbered with gc's, and refuses the one numbered CHAIN_FAIL_AT.
# A bead note adds its note to the notes file a show prints, as gc's
# --append-notes does.
n=$(( $(cat "$CHAIN_DIR/count" 2>/dev/null || echo 0) + 1 ))
echo "$n" >"$CHAIN_DIR/count"
{ printf 'writer %s %s' "${0##*/}" "$*" | tr '\n' ' '; echo; } >>"$CHAIN_DIR/log"
if [ "$n" = "${CHAIN_FAIL_AT:-}" ]; then echo "writer: refused" >&2; exit 1; fi
if [ "${1:-} ${2:-}" = "bead note" ]; then
    shift 2
    [ "${1:-}" = --notify ] && shift
    printf '%s\n' "$2" >>"$CHAIN_DIR/notes"
fi
exit 0
STUB
cp "$CH/pack/assets/scripts/bead-rehome.sh" "$CH/pack/assets/scripts/human-gate.sh"
cp "$CH/pack/assets/scripts/bead-rehome.sh" "$CH/pack/assets/scripts/finalize-gate.sh"
chmod +x "$CH/bin/gc" "$CH/pack/assets/scripts/bead-rehome.sh" "$CH/bin/gctk" \
    "$CH/pack/assets/scripts/human-gate.sh" "$CH/pack/assets/scripts/finalize-gate.sh"
# fill_block — an example with each <placeholder> filled with x, the stub pack in
# for a template's {{ .ConfigDir }}, and the disposition kinds cut to one.
fill_block() {
    sed -e "s#{{ \\.ConfigDir }}#$CH/pack#g" \
        -e 's#--kind re-homed|folded|fixed-upstream|duplicate|not-needed#--kind not-needed#' \
        -e 's#<[^>]*>#x#g'
}
# run_chain <shell> <block> [fail-at] — one run of a filled example
# in a fresh shell, from an empty log, no edges and an empty store, with call
# number <fail-at> refused; prints its status.
run_chain() {
    rm -rf "$CH/store" "$CH/count"
    mkdir -p "$CH/store"
    : >"$CH/log"
    : >"$CH/edges"
    : >"$CH/notes"
    (cd "$TMP/away" && env -u BASH_ENV -u ENV CHAIN_DIR="$CH" CHAIN_FAIL_AT="${3:-}" GCTK_BIN="$CH/bin/gctk" \
        CONV="$CH/pack/assets/scripts" SUBJECT=tk-x CONVERSATION=tk-v EPIC=tk-e \
        PATH="$CH/bin:$PATH" $1 "$2" </dev/null >/dev/null 2>&1)
    echo $?
}
while IFS='|' read -r label file marker; do
    fenced_block "$file" "$marker" | fill_block >"$CH/block"
    if [ ! -s "$CH/block" ]; then
        bad "$label: the example is found" "no fenced bash block holds '$marker' in $file"
        continue
    fi
    for sh_ in $shells; do
        run=$sh_
        [ "$sh_" = zsh ] && run="zsh -f"
        rc=$(run_chain "$run" "$CH/block" 1)
        calls=$(grep -c . "$CH/log")
        if [ "$rc" -ne 0 ] && [ "$calls" -eq 1 ]; then
            ok "($sh_) $label: a refused first step stops the example"
        else
            bad "($sh_) $label: a refused first step stops the example" "exit $rc, calls: $(tr '\n' ';' <"$CH/log")"
        fi
        rc=$(run_chain "$run" "$CH/block")
        calls=$(grep -c . "$CH/log")
        if [ "$rc" -eq 0 ] && [ "$calls" -ge 2 ]; then
            ok "($sh_) $label: …and the next step runs once the first succeeds"
        else
            bad "($sh_) $label: …and the next step runs once the first succeeds" "exit $rc, calls: $(tr '\n' ';' <"$CH/log")"
        fi
    done
done <<SPECS
work: closing a bead that needs no work|$WORK_SKILL|gc.work_outcome=no-op
converse-settle: disposing of a no-work subject|$SETTLE|gc.work_outcome=no-op
converse-settle: filing and sending routed work|$SETTLE|bead send "\$WORK" --to <rig>/<pool>
converse-epic-review: closing a bead the ruling closes|$EPIC_REVIEW|finalize-gate.sh" check <bead>
converse-epic-review: retiring a bead that served only this hypothesis|$EPIC_REVIEW|gc.work_outcome=no-op
SPECS
echo "── each example of gctk bead wait or gctk bead send hands gctk the pack's scripts, with none exported ──"
# A command the wait prints for its caller to run, such as a stop that ends a
# run through the pack's run-cancel.sh, names the scripts directory the wait
# was handed. The send settles a bead's priority through the pack's
# queue-priority.sh before it slings it. Each takes the pack's scripts
# directory only from GCTK_SCRIPTS_DIR. So each example hands it the directory:
# the waits skill's through gc <binding> scripts-dir, a sitting's as the CONV
# its entry sets. Each runs as written, its placeholders filled, in a fresh
# shell that exports no GCTK_SCRIPTS_DIR, under a gctk that records the
# directory each of its calls got, so a block that calls gctk twice passes only
# when both did.
cat >"$CH/bin/gctk-scripts" <<'STUB'
#!/usr/bin/env bash
printf '%s\n' "${GCTK_SCRIPTS_DIR:-<none>}" >>"$CHAIN_DIR/scripts-handed"
STUB
chmod +x "$CH/bin/gctk-scripts"
while IFS='|' read -r label file marker; do
    fenced_block "$file" "$marker" | fill_block >"$CH/block"
    if [ ! -s "$CH/block" ]; then
        bad "$label: the example is found" "no fenced bash block holds '$marker' in $file"
        continue
    fi
    for sh_ in $shells; do
        run=$sh_
        [ "$sh_" = zsh ] && run="zsh -f"
        rm -f "$CH/scripts-handed"
        (cd "$TMP/away" && env -u GCTK_SCRIPTS_DIR -u BASH_ENV -u ENV CHAIN_DIR="$CH" GCTK_BIN="$CH/bin/gctk-scripts" \
            CONV="$CH/pack/assets/scripts" SUBJECT=tk-x CHANGE=tk-c PATH="$CH/bin:$PATH" $run "$CH/block" </dev/null >/dev/null 2>&1)
        got=$(sort -u "$CH/scripts-handed" 2>/dev/null)
        [ "$got" = "$CH/pack/assets/scripts" ] && ok "($sh_) $label: hands gctk the pack's scripts" \
            || bad "($sh_) $label: hands gctk the pack's scripts" "gctk got '${got:-nothing, since it did not run}'"
    done
done <<WAITSPECS
waits: a bead that starts once other work lands|$SKILLS/waits/SKILL.md|--then start --on <formula> --reason
waits: a bead checked and closed once other work lands|$SKILLS/waits/SKILL.md|--then close --brief
converse-settle: a follow-up that waits on another bead|$SETTLE|bead wait <follow-up>
converse-edit: the subject that waits on the change|$REPO/skills/converse-edit/SKILL.md|bead wait "\$SUBJECT"
converse-settle: the subject that waits on the work it sent|$SETTLE|bead wait "\$SUBJECT" --for "\$WORK"
work: a bead sent to a pool or a named agent|$WORK_SKILL|bead send <bead> --to <rig>/<pool> --on <formula>
backlog-refinement: the request sent on|$SKILLS/backlog-refinement/SKILL.md|bead send <bead> --to <rig>/<binding>.polecat
converse-settle: the work a sitting files and sends|$SETTLE|bead send "\$WORK" --to <rig>/<pool>
WAITSPECS
echo "── the stay example, and each call the skills derive from it, passes the sign-off's parser ──"
# The stay skill gives one stay call and says how its rework and accept forms,
# and the return's call, differ from it. The rework form takes converse-settle's
# --pr-anchor when the ruling reaches more than one open PR, and its return
# leaves that out with the --rework. A ruling made on a visit that adds to the
# PR under discussion runs the rework form again.
# Each form is built from the example's own arguments the way those skills word
# it, then run through the real sign-off under a gc that answers nothing. A form
# the parser takes reaches the conversation read and stops there (exit 1). One
# it refuses exits 2 before that read.
SV="$TMP/stay-forms"
mkdir -p "$SV/bin" "$SV/pack"
printf '#!/bin/sh\nexit 1\n' >"$SV/bin/gc"
printf '#!/bin/sh\nprintf "%%s\\n" "$@" >"$STAY_ARGV"\n' >"$SV/pack/converse-signoff.sh"
chmod +x "$SV/bin/gc" "$SV/pack/converse-signoff.sh"
fenced_block "$STAY" '--stay "<what the operator agreed' | sed 's#<[^>]*>#x#g' >"$SV/block"
# drop_args <file> <flag>... — the arguments in <file>, one per line, less each
# named flag and the value after it.
drop_args() {
    f=$1
    shift
    awk -v drop=" $* " 'skip { skip = 0; next } index(drop, " " $0 " ") { skip = 1; next } { print }' "$f"
}
if [ ! -s "$SV/block" ]; then
    bad "converse-stay: the stay example is found" "no fenced bash block holds its --stay in $STAY"
else
    for sh_ in $shells; do
        run=$sh_
        [ "$sh_" = zsh ] && run="zsh -f"
        rm -f "$SV/stay"
        (cd "$TMP/away" && env -u BASH_ENV -u ENV STAY_ARGV="$SV/stay" CONV="$SV/pack" CONVERSATION=tk-v \
            $run "$SV/block" </dev/null >/dev/null 2>&1)
        { cat "$SV/stay"; printf '%s\n' --rework; } >"$SV/rework"
        { cat "$SV/rework"; printf '%s\n' --pr-anchor x; } >"$SV/rework-pick"
        { cat "$SV/stay"; printf '%s\n' --accept; } >"$SV/accept"
        { drop_args "$SV/stay" --stay; printf '%s\n' --no-rework; } >"$SV/return"
        for f in rework rework-pick; do
            drop_args "$SV/$f" --stay --pr-anchor | sed 's/^--rework$/--no-rework/' >"$SV/$f-return"
        done
        { drop_args "$SV/accept" --stay; printf '%s\n' --no-rework; } >"$SV/accept-return"
        while IFS='|' read -r form label; do
            args=()
            while IFS= read -r a; do args+=("$a"); done <"$SV/$form"
            out=$(cd "$TMP/away" && env -u BASH_ENV -u ENV PATH="$SV/bin:$PATH" \
                bash "$ROOT/assets/scripts/converse-signoff.sh" ${args[@]+"${args[@]}"} 2>&1)
            rc=$?
            case "$rc:$out" in
                1:*"conversation tk-v could not be read"*) ok "($sh_) $label" ;;
                *) bad "($sh_) $label" "exit $rc on: ${args[*]+"${args[*]}"}: $out" ;;
            esac
        done <<FORMS
stay|the stay example's call passes the sign-off's parser
rework|…as does its rework form, with --rework added, which a ruling on a visit runs again
rework-pick|…and that form with the --pr-anchor that picks its PR when the ruling reaches more than one
accept|…as does its accept form, with --accept added
return|…the return's call, the stay's less --stay, and --no-rework for the PR it holds
rework-return|…the return of a rework stay, with --no-rework in place of its --rework
rework-pick-return|…and the return of one that picked its PR, which leaves out its --pr-anchor
accept-return|…and the return of an accept stay, less --stay, with --no-rework for the subject's PR
FORMS
    done
    # Work can close before the stay's edge onto it is written, and then no
    # close is left to bring the sitting back, so the stay's block runs the
    # entry as soon as its sign-off lands, and never after one that stopped
    # short.
    printf '#!/bin/sh\n: >"$ENTRY_RAN"\n' >"$SV/pack/converse-entry.sh"
    mkdir -p "$SV/stopped"
    printf '#!/bin/sh\nexit 1\n' >"$SV/stopped/converse-signoff.sh"
    cp "$SV/pack/converse-entry.sh" "$SV/stopped/converse-entry.sh"
    chmod +x "$SV/pack/converse-entry.sh" "$SV/stopped/converse-signoff.sh" "$SV/stopped/converse-entry.sh"
    for sh_ in $shells; do
        run=$sh_
        [ "$sh_" = zsh ] && run="zsh -f"
        while IFS='|' read -r pack want label; do
            rm -f "$SV/entry-ran"
            (cd "$TMP/away" && env -u BASH_ENV -u ENV STAY_ARGV="$SV/stay" ENTRY_RAN="$SV/entry-ran" CONV="$SV/$pack" \
                CONVERSATION=tk-v $run "$SV/block" </dev/null >/dev/null 2>&1)
            ran=no
            [ -e "$SV/entry-ran" ] && ran=yes
            [ "$ran" = "$want" ] && ok "($sh_) $label" || bad "($sh_) $label" "the entry ran: $ran"
        done <<RUNS
pack|yes|the stay's block runs the entry once its sign-off lands
stopped|no|…and not after a sign-off that stopped short
RUNS
    done
fi
echo "── a stay that stopped short claims its conversation back before it holds ──"
# A stay run again on a visit leaves its conversation open, where a hold would
# read as a fresh sitting once its gate closes, so the fallback claims it back.
# Its line prints once the guarded write lands, or once the read after the
# guard's miss (exit 13) finds the conversation claimed under the sitting, and
# never when the store refused the write or the conversation moved.
CB="$TMP/claim-back"
mkdir -p "$CB/bin"
cat >"$CB/bin/gc" <<'STUB'
#!/bin/sh
case "$1 $2" in
    "bd update") exit "$CLAIM_RC" ;;
    "bd show") printf '[{"id":"tk-v","status":"%s","assignee":"%s"}]\n' "$SHOW_STATUS" "$SHOW_ASSIGNEE" ;;
esac
exit 0
STUB
chmod +x "$CB/bin/gc"
fenced_block "$STAY" '--if-status open --status in_progress' >"$CB/block"
if [ ! -s "$CB/block" ]; then
    bad "converse-stay: the claim-back is found" "no fenced bash block holds the claim-back in $STAY"
else
    for sh_ in $shells; do
        run=$sh_
        [ "$sh_" = zsh ] && run="zsh -f"
        while IFS='|' read -r rc status assignee want label; do
            out=$(cd "$TMP/away" && env -u BASH_ENV -u ENV PATH="$CB/bin:$PATH" CONVERSATION=tk-v GC_ALIAS=rig/rig.tk-v \
                CLAIM_RC="$rc" SHOW_STATUS="$status" SHOW_ASSIGNEE="$assignee" $run "$CB/block" </dev/null 2>/dev/null)
            case "$want:$out" in
                yes:*"is claimed"*|no:) ok "($sh_) $label" ;;
                *) bad "($sh_) $label" "printed: $out" ;;
            esac
        done <<CASES
0|open|rig/rig.tk-v|yes|the claim-back of an open conversation prints its line
13|in_progress|rig/rig.tk-v|yes|…as does a guard's miss on one the sitting still holds
13|closed|rig/rig.tk-v|no|…but not on one a dismiss closed
13|in_progress|human|no|…nor on one claimed under another
1|in_progress|rig/rig.tk-v|no|…nor when the store refused the write, whatever a read would say
CASES
    done
fi
echo "── a hold, a return's among them, is recorded only on the conversation the entry claimed ──"
# The entry claims the conversation before it reads a return, so the hold's
# line is one write guarded on that claim (specs/tk-ai367om/design.md, section
# 5). The block runs as written under a gc that guards an update as bd does:
# it prints its line on a conversation in progress under the sitting, as an
# ordinary return and a restart's entry leave it, and writes nothing when the
# guard does not match, exit 13, or when the store refuses the write.
HR="$TMP/hold-record"
mkdir -p "$HR/bin"
cat >"$HR/bin/gc" <<'STUB'
#!/bin/sh
case "${1:-} ${2:-}" in
    "bd update")
        id=$3
        shift 3
        want_a=""
        want_s=""
        while [ $# -gt 0 ]; do
            case "$1" in
                --if-assignee) want_a=$2; shift ;;
                --if-status) want_s=$2; shift ;;
            esac
            shift
        done
        [ "$HR_RC" -eq 0 ] || exit "$HR_RC"
        if [ -n "$want_a$want_s" ]; then
            { [ "$want_a" = "$HR_ASSIGNEE" ] && [ "$want_s" = "$HR_STATUS" ]; } || exit 13
        fi
        printf 'update %s\n' "$id" >>"$HR_LOG" ;;
esac
exit 0
STUB
chmod +x "$HR/bin/gc"
fenced_block "$HOLD" '--append-notes "holding: $NEED"' >"$HR/block"
if [ ! -s "$HR/block" ]; then
    bad "converse-hold: the hold's record is found" "no fenced bash block holds the hold's record in $HOLD"
else
    for sh_ in $shells; do
        run=$sh_
        [ "$sh_" = zsh ] && run="zsh -f"
        while IFS='|' read -r rc status assignee want label; do
            : >"$HR/log"
            out=$(cd "$TMP/away" && env -u BASH_ENV -u ENV PATH="$HR/bin:$PATH" HR_LOG="$HR/log" CONVERSATION=tk-v \
                GC_ALIAS=rig/rig.tk-v HR_RC="$rc" HR_STATUS="$status" HR_ASSIGNEE="$assignee" $run "$HR/block" </dev/null 2>/dev/null)
            writes=$(tr '\n' ';' <"$HR/log")
            case "$want:$out:$writes" in
                yes:"the hold is recorded":"update tk-v;" | no::) ok "($sh_) $label" ;;
                *) bad "($sh_) $label" "printed: $out, writes: $writes" ;;
            esac
        done <<CASES
0|in_progress|rig/rig.tk-v|yes|a return's hold, on the conversation the entry claimed, records its line
0|open|rig/rig.tk-v|no|…but writes nothing on one left open to wait, which the sitting has not claimed back
0|closed|rig/rig.tk-v|no|…nor on one the operator ended meanwhile
0|in_progress|human|no|…nor on one claimed under another
1|in_progress|rig/rig.tk-v|no|…nor when the store refused the write
CASES
    done
fi
echo "── the stay's promise, and a visit's ask on another PR, pass gctk's own parser ──"
# The sitting types the promise itself, so the stay skill's call runs through
# gctk built from this checkout, its placeholders filled, under a gc that
# answers nothing. A call the parser takes reaches the conversation's store,
# whose read the stub refuses, and one it refuses reads nothing. The prs skill's
# ask, which a ruling made on a visit files on another PR, runs the same way.
PG="$TMP/promise"
mkdir -p "$PG/bin"
cat >"$PG/bin/gc" <<'STUB'
#!/bin/sh
printf 'gc %s\n' "$*" >>"$PG_LOG"
exit 1
STUB
chmod +x "$PG/bin/gc"
if ! PG_GCTK="$("$REPO/assets/scripts/holds-store.stub.sh" build "$TMP/gctk")"; then
    bad "gctk builds, so the stay's promise can run through its parser"
else
    fenced_block "$STAY" 'gate create --type gctk:needs-review' \
        | sed -e 's#<work-bead-id>#tk-w#g' -e 's#<[^>]*>#x#g' >"$PG/promise"
    fenced_block "$PRS_SKILL" 'review ask <the anchor of the PR>' \
        | sed -e 's#<the anchor of the PR>#tk-a#g' -e 's#<the bead the point came from>#tk-v#g' -e 's#<[^>]*>#x#g' >"$PG/ask"
    for f in promise ask; do
        [ -s "$PG/$f" ] || bad "the $f's example is found" "no fenced bash block holds it"
    done
    for sh_ in $shells; do
        run=$sh_
        [ "$sh_" = zsh ] && run="zsh -f"
        while IFS='|' read -r f label; do
            [ -s "$PG/$f" ] || continue
            : >"$PG/log"
            out=$(cd "$TMP/away" && env -u BASH_ENV -u ENV PATH="$PG/bin:$PATH" PG_LOG="$PG/log" GCTK_BIN="$PG_GCTK" GC_NO_API=1 \
                GC_ALIAS=rig/rig.tk-v CONVERSATION=tk-v $run "$PG/$f" </dev/null 2>&1)
            if grep -q '^gc bd ' "$PG/log" && ! printf '%s' "$out" | grep -qi 'unknown flag\|usage:\|accepts [0-9]'; then
                ok "($sh_) $label"
            else
                bad "($sh_) $label" "calls: $(tr '\n' ';' <"$PG/log"), printed: $(printf '%s' "$out" | head -3 | tr '\n' ' ')"
            fi
        done <<CASES
promise|the stay skill's promise passes gctk's parser and reaches the store
ask|…as does the prs skill's ask, which a ruling made on a visit files on another PR
CASES
    done
fi
echo "── a sitting iterating on a document writes one scaffold and names it in the ruling ──"
fenced_block "$ITERATE" 'bead note --notify "$SUBJECT" "$SCAFFOLD"' | fill_block >"$CH/block"
for sh_ in $shells; do
    run=$sh_
    [ "$sh_" = zsh ] && run="zsh -f"
    rc=$(run_chain "$run" "$CH/block")
    if [ "$rc" -eq 0 ] && head -n 1 "$CH/notes" | grep -qE '^## Current state \([0-9]{4}-[0-9]{2}-[0-9]{2}\)$' \
        && grep -qxF 'Where a file'"'"'s text and this block disagree, this block wins.' "$CH/notes" \
        && grep -qF 'goes to the operator through a human gate. Never decide it.' "$CH/notes" \
        && grep -qxF 'Open questions: none' "$CH/notes"; then
        ok "($sh_) converse-iterate-document: the block lands dated, carrying the worker's rules and no open question"
    else
        bad "($sh_) converse-iterate-document: the block lands dated, carrying the worker's rules and no open question" "exit $rc, notes: $(head -c 400 "$CH/notes")"
    fi
    if [ "$rc" -eq 0 ] && grep -qxF 'It gives the direction of each change, and the words are yours to write, except words it marks exact, which go in as they stand.' "$CH/notes" \
        && grep -qxF 'A section it does not name stays as it is, apart from what a WHOLE DOCUMENT line changes in it.' "$CH/notes"; then
        ok "($sh_) converse-iterate-document: the block leaves the worker the words, and a section it does not name as it is"
    else
        bad "($sh_) converse-iterate-document: the block leaves the worker the words, and a section it does not name as it is" "exit $rc, notes: $(head -c 400 "$CH/notes")"
    fi
    sed 's/^x$/the `echo ran` and $HOME stay as written/' "$CH/block" >"$CH/literal-block"
    rc=$(run_chain "$run" "$CH/literal-block")
    if [ "$rc" -eq 0 ] && grep -qxF 'the `echo ran` and $HOME stay as written' "$CH/notes"; then
        ok "($sh_) converse-iterate-document: what the block quotes stays as written"
    else
        bad "($sh_) converse-iterate-document: what the block quotes stays as written" "exit $rc, notes: $(head -c 400 "$CH/notes")"
    fi
    rc=$(run_chain "$run" "$CH/block" 1)
    if [ "$rc" -ne 0 ] && [ ! -s "$CH/notes" ]; then
        ok "($sh_) converse-iterate-document: a scaffold the store refuses is not reported as written"
    else
        bad "($sh_) converse-iterate-document: a scaffold the store refuses is not reported as written" "exit $rc"
    fi
done
echo "── a sitting writes the order of the work it sends in its own voice ──"
# The order, a task's description or a rework's brief, is one statement in the
# sitting's own voice that carries each point the operator raised. A rework's
# ruling line reaches the rework as the operator's ruling, so it names the brief
# or states their decision, and nothing they did not decide.
fenced_block "$SETTLE" 'bead send "$WORK" --to <rig>/<pool>' | fill_block >"$CH/order-block"
fenced_block "$SETTLE" 'bead note --notify <anchor> "$BRIEF"' | fill_block >"$CH/brief-block"
for sh_ in $shells; do
    run=$sh_
    [ "$sh_" = zsh ] && run="zsh -f"
    rc=$(run_chain "$run" "$CH/order-block")
    if [ "$rc" -eq 0 ] && grep -qxF -- 'gc bd create x -t task -d x --json' "$CH/log"; then
        ok "($sh_) converse-settle: the task a sitting files carries its order as its description"
    else
        bad "($sh_) converse-settle: the task a sitting files carries its order as its description" "exit $rc, calls: $(tr '\n' ';' <"$CH/log")"
    fi
    sed 's/^x$/"the `echo ran` and $HOME stay as written"/' "$CH/order-block" >"$CH/literal-order"
    rc=$(run_chain "$run" "$CH/literal-order")
    if [ "$rc" -eq 0 ] && grep -qxF -- 'gc bd create x -t task -d "the `echo ran` and $HOME stay as written" --json' "$CH/log" \
        && grep -qxF -- 'writer gctk bead send tk-new --to x/x --on x --reason x' "$CH/log"; then
        ok "($sh_) converse-settle: what the task's description quotes stays as written, and the task is sent"
    else
        bad "($sh_) converse-settle: what the task's description quotes stays as written, and the task is sent" "exit $rc, calls: $(tr '\n' ';' <"$CH/log")"
    fi
    # Nothing works a bead until it is sent, so a wait made before the send
    # stands before the work can land. When a ruling sends several pieces, the
    # closer the first wait arms then cannot start before the last wait.
    wait_at=$(grep -nxF -- 'writer gctk bead wait tk-x --for tk-new --then close --brief x' "$CH/log" | head -1 | cut -d: -f1)
    send_at=$(grep -nxF -- 'writer gctk bead send tk-new --to x/x --on x --reason x' "$CH/log" | head -1 | cut -d: -f1)
    if [ -n "$wait_at" ] && [ -n "$send_at" ] && [ "$wait_at" -lt "$send_at" ]; then
        ok "($sh_) converse-settle: the subject waits on the task before it is sent"
    else
        bad "($sh_) converse-settle: the subject waits on the task before it is sent" "calls: $(tr '\n' ';' <"$CH/log")"
    fi
    rc=$(run_chain "$run" "$CH/brief-block")
    if [ "$rc" -eq 0 ] && head -n 1 "$CH/notes" | grep -qE '^## Rework brief \([0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z\)$' \
        && [ "$(sed -n 2p "$CH/notes")" = x ]; then
        ok "($sh_) converse-settle: a rework's brief lands headed by when it was written, its order beneath"
    else
        bad "($sh_) converse-settle: a rework's brief lands headed by when it was written, its order beneath" "exit $rc, notes: $(head -c 400 "$CH/notes")"
    fi
    sed 's/^x$/"the `echo ran` and $HOME stay as written"/' "$CH/brief-block" >"$CH/literal-brief"
    rc=$(run_chain "$run" "$CH/literal-brief")
    if [ "$rc" -eq 0 ] && grep -qxF '"the `echo ran` and $HOME stay as written"' "$CH/notes"; then
        ok "($sh_) converse-settle: what the brief quotes stays as written"
    else
        bad "($sh_) converse-settle: what the brief quotes stays as written" "exit $rc, notes: $(head -c 400 "$CH/notes")"
    fi
    rc=$(run_chain "$run" "$CH/brief-block" 1)
    if [ "$rc" -ne 0 ] && [ ! -s "$CH/notes" ]; then
        ok "($sh_) converse-settle: a brief the store refuses is not reported as written"
    else
        bad "($sh_) converse-settle: a brief the store refuses is not reported as written" "exit $rc"
    fi
done
echo "── a sitting's copy of a UI runs the command the rig declares ──"
EDIT="$REPO/skills/converse-edit/SKILL.md"
# The copy's block runs as written. gc answers the formula's vars for the rig,
# whose ui_serve_command is LC_SERVE, unset when that is empty, and gctk records
# where it runs and what it is given. A stale SERVE in the environment names
# nothing.
LC="$TMP/live-copy"
mkdir -p "$LC/bin" "$LC/city/.gc/services/gctk/bin" "$LC/tree"
cat >"$LC/bin/gc" <<'STUB'
#!/usr/bin/env bash
[ "$*" = "formula show mol-rig-demo --rig rig-x --json" ] || { echo "gc: unexpected call: $*" >&2; exit 1; }
jq -n --arg c "$LC_SERVE" '{ok: true, vars: [{name: "ui_serve_command", default: "", rig_default: (if $c == "" then null else $c end)}, {name: "ui_publish_command", default: "", rig_default: "publish $PORT"}, {name: "ui_address_pattern", default: "", rig_default: "https://host:$PORT/"}]}'
STUB
cat >"$LC/city/.gc/services/gctk/bin/gctk" <<'STUB'
#!/usr/bin/env bash
{ printf 'in %s\n' "$(pwd -P)"; printf 'scripts %s\n' "$GCTK_SCRIPTS_DIR"; printf '%s\n' "$@"; } >"$LC_LOG"
printf '%s\n' '{"state":"running","address":"https://host:1/","port":1,"app_url":"http://127.0.0.1:1/"}'
STUB
chmod +x "$LC/bin/gc" "$LC/city/.gc/services/gctk/bin/gctk"
LC_TREE=$(cd "$LC/tree" && pwd -P)
# lc_run <shell> <ui_serve_command> — one run of the block from no log; prints
# its stdout and stderr.
lc_run() {
    rm -f "$LC/log"
    (cd "$TMP/away" && env -u BASH_ENV -u ENV CONV="$REPO/assets/scripts" TREE="$LC/tree" GC_RIG=rig-x \
        GC_CITY_PATH="$LC/city" LC_LOG="$LC/log" LC_SERVE="$2" SERVE=stale PATH="$LC/bin:$PATH" $1 "$LC/block" </dev/null 2>&1)
}
fenced_block "$EDIT" 'rig serve --command "$SERVE"' >"$LC/block"
LC_CMD='cd app && exec ./serve --port $PORT'
LC_WANT=$(printf 'in %s\nscripts %s\nrig\nserve\n--command\n%s\n--publish-command\n%s\n--address-pattern\n%s' \
    "$LC_TREE" "$REPO/assets/scripts" "$LC_CMD" 'publish $PORT' 'https://host:$PORT/')
for sh_ in $shells; do
    run=$sh_
    [ "$sh_" = zsh ] && run="zsh -f"
    out=$(lc_run "$run" "$LC_CMD")
    if [ "$(cat "$LC/log" 2>/dev/null)" = "$LC_WANT" ]; then
        ok "($sh_) converse-edit: the copy runs the rig's ui_serve_command as written, from the tree, with the city's publisher"
    else
        bad "($sh_) converse-edit: the copy runs the rig's ui_serve_command as written, from the tree, with the city's publisher" "gctk got: $(tr '\n' '|' <"$LC/log" 2>/dev/null); printed: $out"
    fi
    out=$(lc_run "$run" "")
    if [ ! -e "$LC/log" ] && printf '%s\n' "$out" | grep -qF 'declares no ui_serve_command, so it offers no copy'; then
        ok "($sh_) converse-edit: a rig that declares no ui_serve_command gets no copy, and the block says so"
    else
        bad "($sh_) converse-edit: a rig that declares no ui_serve_command gets no copy, and the block says so" "gctk got: $(tr '\n' '|' <"$LC/log" 2>/dev/null); printed: $out"
    fi
done
echo "── a sitting runs an open PR's checks in its tree ──"
# The PR's bead records no tree, so the checks of an open PR's edit run from the
# tree itself. The block runs as written. gc answers mol-polecat-work's vars for
# the rig: lint as a command with quotes and a substitution, build declared
# empty over a formula default, typecheck and setup with nothing declared, the
# whole suite as the formula's own default, and the affected tests as
# OC_AFFECTED, undeclared when that is empty. gctk logs where each call runs
# and what it is given, and fails the check OC_FAIL names.
OC="$TMP/open-pr-checks"
mkdir -p "$OC/bin" "$OC/tree"
cat >"$OC/bin/gc" <<'STUB'
#!/usr/bin/env bash
[ "$*" = "formula show mol-polecat-work --rig rig-x --json" ] || { echo "gc: unexpected call: $*" >&2; exit 1; }
jq -n --arg a "$OC_AFFECTED" '{ok: true, vars: [
    {name: "setup_command", default: "", rig_default: null},
    {name: "typecheck_command", default: ""},
    {name: "lint_command", default: "", rig_default: "tools/lint.sh \"$(git diff --name-only origin/main...HEAD)\""},
    {name: "build_command", default: "make", rig_default: ""},
    {name: "affected_tests_command", default: "", rig_default: (if $a == "" then null else $a end)},
    {name: "test_command", default: "tools/run-tests.sh", rig_default: null}]}'
STUB
cat >"$OC/gctk" <<'STUB'
#!/usr/bin/env bash
{ printf 'in %s:' "$(pwd -P)"; printf ' [%s]' "$@"; printf '\n'; } >>"$OC_LOG"
[ "$2" != "$OC_FAIL" ]
STUB
chmod +x "$OC/bin/gc" "$OC/gctk"
OC_TREE=$(cd "$OC/tree" && pwd -P)
# oc_run <shell> <affected tests command> <the check gctk fails> — one run of
# the block from no log; returns its exit.
oc_run() {
    rm -f "$OC/log"
    (cd "$TMP/away" && env -u BASH_ENV -u ENV TREE="$OC/tree" GC_RIG=rig-x GCTK_BIN="$OC/gctk" OC_LOG="$OC/log" \
        OC_AFFECTED="$2" OC_FAIL="$3" PATH="$OC/bin:$PATH" $1 "$OC/block" </dev/null >/dev/null 2>&1)
}
# oc_want <test scope> <test command> — the calls gctk gets: lint, then the test.
oc_want() {
    printf 'in %s: [rig] [lint] [--command] [%s]\nin %s: [rig] [test] [--scope] [%s] [--command] [%s]' \
        "$OC_TREE" 'tools/lint.sh "$(git diff --name-only origin/main...HEAD)"' "$OC_TREE" "$1" "$2"
}
fenced_block "$EDIT" 'rig test --scope "$SCOPE" --command "$T"' >"$OC/block"
OC_AFF='tools/run-tests.sh --affected origin/main'
for sh_ in $shells; do
    run=$sh_
    [ "$sh_" = zsh ] && run="zsh -f"
    oc_run "$run" "$OC_AFF" ""; rc=$?
    if [ "$rc" -eq 0 ] && [ "$(cat "$OC/log" 2>/dev/null)" = "$(oc_want affected "$OC_AFF")" ]; then
        ok "($sh_) converse-edit: an open PR's checks run each command the rig declares, as written, from the tree"
    else
        bad "($sh_) converse-edit: an open PR's checks run each command the rig declares, as written, from the tree" "exit $rc; gctk got: $(tr '\n' '|' <"$OC/log" 2>/dev/null)"
    fi
    oc_run "$run" "" ""; rc=$?
    if [ "$rc" -eq 0 ] && [ "$(cat "$OC/log" 2>/dev/null)" = "$(oc_want full tools/run-tests.sh)" ]; then
        ok "($sh_) converse-edit: a rig that declares no affected tests runs its whole suite on an open PR"
    else
        bad "($sh_) converse-edit: a rig that declares no affected tests runs its whole suite on an open PR" "exit $rc; gctk got: $(tr '\n' '|' <"$OC/log" 2>/dev/null)"
    fi
    oc_run "$run" "$OC_AFF" lint; rc=$?
    if [ "$rc" -eq 1 ] && [ "$(cat "$OC/log" 2>/dev/null)" = "$(oc_want affected "$OC_AFF")" ]; then
        ok "($sh_) converse-edit: a check that fails fails an open PR's checks, and the checks after it still run"
    else
        bad "($sh_) converse-edit: a check that fails fails an open PR's checks, and the checks after it still run" "exit $rc; gctk got: $(tr '\n' '|' <"$OC/log" 2>/dev/null)"
    fi
done
echo "── a sitting removes an open PR's tree only once the branch holds its HEAD ──"
# The let-go block runs as written against a real origin, from a home clone
# whose tree is a checkout of the branch's tip with no local branch. A commit
# the branch does not hold keeps the tree, and once a push puts it on the
# branch the tree goes. gctk logs the copy's stop.
LG="$TMP/let-go"
mkdir -p "$LG/city/.gc/services/gctk/bin"
cat >"$LG/city/.gc/services/gctk/bin/gctk" <<'STUB'
#!/usr/bin/env bash
printf '%s\n' "$*" >>"$LG_LOG"
STUB
chmod +x "$LG/city/.gc/services/gctk/bin/gctk"
fenced_block "$EDIT" 'merge-base --is-ancestor HEAD "origin/$BRANCH"' >"$LG/block"
lgit() {
    env GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@example.com \
        GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@example.com git "$@"
}
# lg_home <dir> — a home clone of a fresh origin, its tree checked out at the
# branch's tip with one commit in it that the branch does not hold.
lg_home() {
    mkdir -p "$1" \
        && lgit init -q --bare "$1/origin.git" 2>/dev/null \
        && lgit clone -q "$1/origin.git" "$1/home" 2>/dev/null \
        && lgit -C "$1/home" commit -q --allow-empty -m base \
        && lgit -C "$1/home" push -q origin HEAD:refs/heads/main HEAD:refs/heads/polecat/tk-pr \
        && lgit -C "$1/home" worktree add -q --detach "$1/home/worktrees/tk-pr" origin/polecat/tk-pr \
        && lgit -C "$1/home/worktrees/tk-pr" commit -q --allow-empty -m edit
}
# lg_run <shell> <dir> — one run of the block from no log; returns its exit.
lg_run() {
    rm -f "$LG/log"
    (cd "$TMP/away" && env -u BASH_ENV -u ENV GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null \
        TREE="$2/home/worktrees/tk-pr" BRANCH=polecat/tk-pr GC_DIR="$2/home" GC_CITY_PATH="$LG/city" LG_LOG="$LG/log" \
        $1 "$LG/block" </dev/null >/dev/null 2>&1)
}
for sh_ in $shells; do
    run=$sh_
    [ "$sh_" = zsh ] && run="zsh -f"
    d="$LG/$sh_"
    if ! lg_home "$d"; then
        bad "($sh_) converse-edit: the let-go's home clone did not set up"
        continue
    fi
    lg_run "$run" "$d"; rc=$?
    if [ "$rc" -ne 0 ] && [ -d "$d/home/worktrees/tk-pr" ] && [ "$(cat "$LG/log" 2>/dev/null)" = "rig serve --stop" ]; then
        ok "($sh_) converse-edit: an open PR's tree that holds a commit the branch does not is kept, with its copy stopped"
    else
        bad "($sh_) converse-edit: an open PR's tree that holds a commit the branch does not is kept, with its copy stopped" "exit $rc; tree $([ -d "$d/home/worktrees/tk-pr" ] && echo kept || echo gone); gctk got: $(tr '\n' '|' <"$LG/log" 2>/dev/null)"
    fi
    lgit -C "$d/home/worktrees/tk-pr" push -q origin HEAD:refs/heads/polecat/tk-pr
    lg_run "$run" "$d"; rc=$?
    if [ "$rc" -eq 0 ] && [ ! -e "$d/home/worktrees/tk-pr" ]; then
        ok "($sh_) converse-edit: once the branch holds the tree's HEAD, letting go removes the tree"
    else
        bad "($sh_) converse-edit: once the branch holds the tree's HEAD, letting go removes the tree" "exit $rc; tree $([ -d "$d/home/worktrees/tk-pr" ] && echo kept || echo gone)"
    fi
done
# A capture of a rig's own app takes the same command the copy runs, which the
# demo:capture skill and the demo check each read for a rig.
DEMO_SKILL="$REPO/skills/demo-capture/SKILL.md"
DEMO_CHECK="$REPO/skills/review-demo/SKILL.md"
agree "the demo check's capture reads the start command the demo:capture skill reads" 'ui_serve_command")][0]' '--json | jq' "$DEMO_SKILL" "$DEMO_CHECK"
echo "── a moot or benign close records the reading and closes the conversation ──"
# The next sitting's premise re-check can find a conversation moot and close
# it. The block runs as written, its placeholders filled, under stubs of gc and
# gctk that log each call. gc refuses the action's comment under
# RL_COMMENT_REFUSE, and gctk takes only a bead note.
RECHECK="$REPO/skills/converse-recheck-premise/SKILL.md"
RL="$TMP/release"
mkdir -p "$RL/bin" "$RL/pack/assets/scripts"
cat >"$RL/bin/gc" <<'STUB'
#!/usr/bin/env bash
printf 'gc %s\n' "$*" >>"$RL_DIR/log"
case "$1 ${2:-} ${3:-}" in
    "bd comment "*) [ -z "${RL_COMMENT_REFUSE:-}" ] || exit 1 ;;
esac
exit 0
STUB
cat >"$RL/bin/gctk" <<'STUB'
#!/usr/bin/env bash
printf 'gctk %s\n' "$*" >>"$RL_DIR/log"
[ "${1:-} ${2:-}" = "bead note" ] || exit 2
STUB
cat >"$RL/pack/assets/scripts/pr-sitting-comment.sh" <<'STUB'
#!/usr/bin/env bash
printf 'pr-sitting-comment %s\n' "$*" >>"$RL_DIR/log"
STUB
chmod +x "$RL/bin/gc" "$RL/bin/gctk" "$RL/pack/assets/scripts/"*.sh
fenced_block "$RECHECK" 'closed $CONVERSATION as $KIND' | fill_block >"$RL/block"
[ -s "$RL/block" ] && ok "the premise re-check's close is found" \
    || bad "the premise re-check's close is found" "no fenced bash block closes the conversation in $RECHECK"
# run_release <shell> [NAME=VALUE...] — one run of the close; prints its status.
run_release() {
    local run=$1
    shift
    : >"$RL/log"
    (cd "$TMP/away" && env -u BASH_ENV -u ENV RL_DIR="$RL" GCTK_BIN="$RL/bin/gctk" "$@" CONV="$RL/pack/assets/scripts" \
        SUBJECT=tk-x CONVERSATION=tk-v PATH="$RL/bin:$PATH" $run "$RL/block" >"$RL/out" 2>&1)
    echo $?
}
for sh_ in $shells; do
    run=$sh_
    [ "$sh_" = zsh ] && run="zsh -f"
    rc=$(run_release "$run")
    calls=$(tr '\n' ';' <"$RL/log")
    case "$rc:$calls" in
        "0:gctk bead note tk-x x (conversation tk-v): x;"*"gc bd close tk-v --reason x: x;gc bd comment tk-v x;pr-sitting-comment refresh --sitting tk-v;")
            ok "($sh_) recheck close: the reading goes on the subject, the close is recorded among the visit's actions, then the visit's PR comment is drawn again" ;;
        *) bad "($sh_) recheck close: the reading goes on the subject, the close is recorded among the visit's actions, then the visit's PR comment is drawn again" "exit $rc, calls: $calls" ;;
    esac
    rc=$(run_release "$run" RL_COMMENT_REFUSE=1)
    calls=$(tr '\n' ';' <"$RL/log")
    case "$rc:$calls:$(cat "$RL/out")" in
        0:*"gc bd close tk-v "*"pr-sitting-comment refresh --sitting tk-v;"*"the close was not recorded among the actions of tk-v"*)
            ok "($sh_) recheck close: an action the store will not record still closes the conversation, says so, and draws the comment" ;;
        *) bad "($sh_) recheck close: an action the store will not record still closes the conversation, says so, and draws the comment" "exit $rc, calls: $calls, out: $(cat "$RL/out")" ;;
    esac
done
echo "── every answer to a gate settles the subject's dispatch path first ──"
# The hold leaves the subject's arm and route in place, and the writer leaves
# them too, so an answer that clears the subject's last blocker releases the
# subject to them. The sign-off and a turn's --answer settle that path by one
# procedure, the withdrawal the settle skill gives, run before the answer. The
# continue skill points at that procedure and keeps no copy.
DP_WITHDRAW_MARK='carries no arm and no pool route"'
fenced_block "$SETTLE" "$DP_WITHDRAW_MARK" >"$TMP/dp-settle"
fenced_block "$CONTINUE" "$DP_WITHDRAW_MARK" >"$TMP/dp-continue"
if [ -s "$TMP/dp-settle" ] && [ ! -s "$TMP/dp-continue" ]; then
    ok "the settle skill holds the dispatch path's withdrawal, and the continue skill keeps no copy"
else
    bad "the settle skill holds the dispatch path's withdrawal, and the continue skill keeps no copy" \
        "settle: $(wc -l <"$TMP/dp-settle") lines, continue: $(wc -l <"$TMP/dp-continue") lines"
fi
# The blocks run as written, their placeholders filled, under stubs over one
# subject's row in $DP/row.json: gc reads and unsets its metadata, the disarm
# drops its arm, and the writer's --answer logs the arm and route the answer
# would release the subject to. DP_SHOW_EMPTY answers the read with [],
# DP_SHOW_RC makes it exit with that status after printing the row, and
# DP_UPDATE_REFUSE refuses the update.
DP="$TMP/dispatch"
mkdir -p "$DP/bin" "$DP/pack/assets/scripts"
cat >"$DP/bin/gc" <<'STUB'
#!/usr/bin/env bash
printf 'gc %s\n' "$*" >>"$DP_DIR/log"
case "$1 ${2:-}" in
    "bd show")
        [ -z "${DP_SHOW_EMPTY:-}" ] || { printf '[]\n'; exit 0; }
        cat "$DP_DIR/row.json"; exit "${DP_SHOW_RC:-0}" ;;
    "bd update")
        [ -z "${DP_UPDATE_REFUSE:-}" ] || exit 1
        k=""; p=""
        for a in "$@"; do [ "$p" = "--unset-metadata" ] && k="$a"; p="$a"; done
        [ -z "$k" ] || { jq -c --arg k "$k" '.[0].metadata |= del(.[$k])' "$DP_DIR/row.json" >"$DP_DIR/row.tmp" \
            && mv "$DP_DIR/row.tmp" "$DP_DIR/row.json"; } ;;
esac
exit 0
STUB
cat >"$DP/bin/gctk" <<'STUB'
#!/usr/bin/env bash
printf 'gctk %s\n' "$*" >>"$DP_DIR/log"
[ "${1:-} ${2:-}" = "bead disarm" ] || exit 2
jq -c '.[0].metadata |= with_entries(select(.key | startswith("gc.dispatch_when_ready") | not))' "$DP_DIR/row.json" >"$DP_DIR/row.tmp" \
    && mv "$DP_DIR/row.tmp" "$DP_DIR/row.json"
STUB
cat >"$DP/pack/assets/scripts/converse-signoff.sh" <<'STUB'
#!/usr/bin/env bash
printf 'converse-signoff.sh %s\n' "$*" >>"$DP_DIR/log"
jq -r '.[0].metadata | "answered with arm \(.["gc.dispatch_when_ready"] // "none") route \(.["gc.routed_to"] // "none")"' "$DP_DIR/row.json" >>"$DP_DIR/log"
STUB
chmod +x "$DP/bin/gc" "$DP/bin/gctk" "$DP/pack/assets/scripts/"*.sh
fenced_block "$SETTLE" "$DP_WITHDRAW_MARK" | fill_block >"$DP/withdraw"
fenced_block "$CONTINUE" 'converse-signoff.sh" --conversation "$CONVERSATION" --answer <gate>' | fill_block >"$DP/answer"
# dp_seed <metadata-json> — a store whose subject tk-x carries that metadata,
# and an empty log.
dp_seed() { jq -cn --argjson m "$1" '[{id: "tk-x", metadata: $m}]' >"$DP/row.json"; : >"$DP/log"; }
# run_dp <shell> <block> [NAME=VALUE...] — one run of <block> over the store as
# it stands; prints its status.
run_dp() {
    local run=$1 block=$2
    shift 2
    (cd "$TMP/away" && env -u BASH_ENV -u ENV DP_DIR="$DP" GCTK_BIN="$DP/bin/gctk" "$@" CONV="$DP/pack/assets/scripts" \
        SUBJECT=tk-x CONVERSATION=tk-v PATH="$DP/bin:$PATH" $run "$block" >"$DP/out" 2>&1)
    echo $?
}
POOLED='{"gc.dispatch_when_ready":"rig-a/old-pool","gc.dispatch_when_ready_args":"[\"--on\",\"mol-polecat-work\"]","gc.routed_to":"rig-a/old-pool"}'
for sh_ in $shells; do
    run=$sh_
    [ "$sh_" = zsh ] && run="zsh -f"
    # A ruling on a turn that does not sign off sends the subject to another
    # pool: the continue step withdraws the old arm and route, then answers,
    # and the answer releases the subject to neither.
    dp_seed "$POOLED"
    rc=$(run_dp "$run" "$DP/withdraw")
    out=$(cat "$DP/out")
    rc2=$(run_dp "$run" "$DP/answer")
    calls=$(tr '\n' ';' <"$DP/log")
    case "$rc:$rc2:$calls" in
        0:0:*"gctk bead disarm tk-x --reason x;"*"gc bd update tk-x --unset-metadata gc.routed_to;"*"converse-signoff.sh --conversation tk-v --answer x "*"answered with arm none route none;")
            ok "($sh_) dispatch path: a turn's ruling that sends the subject elsewhere answers only once its old arm and pool route are gone" ;;
        *) bad "($sh_) dispatch path: a turn's ruling that sends the subject elsewhere answers only once its old arm and pool route are gone" "exit $rc/$rc2, calls: $calls" ;;
    esac
    case "$out" in
        *"tk-x carries no arm and no pool route"*) ok "($sh_) dispatch path: …and the withdrawal says so" ;;
        *) bad "($sh_) dispatch path: …and the withdrawal says so" "out: $out" ;;
    esac
    dp_seed '{}'
    rc=$(run_dp "$run" "$DP/withdraw")
    calls=$(tr '\n' ';' <"$DP/log")
    case "$rc:$calls:$(cat "$DP/out")" in
        *"bd update"*) bad "($sh_) dispatch path: a subject with no arm and no route is left as it is" "exit $rc, calls: $calls" ;;
        0:*"carries no arm and no pool route"*) ok "($sh_) dispatch path: a subject with no arm and no route is left as it is, and the withdrawal says so" ;;
        *) bad "($sh_) dispatch path: a subject with no arm and no route is left as it is" "exit $rc, calls: $calls, out: $(cat "$DP/out")" ;;
    esac
    [ "$(jq -r '.[0].metadata["gc.routed_to"]' "$DP/row.json" 2>/dev/null)" = null ] \
        && ok "($sh_) dispatch path: …and nothing is written to it" \
        || bad "($sh_) dispatch path: …and nothing is written to it" "row: $(cat "$DP/row.json")"
    dp_seed '{"gc.routed_to":"human"}'
    run_dp "$run" "$DP/withdraw" >/dev/null
    got=$(jq -r '.[0].metadata["gc.routed_to"]' "$DP/row.json")
    [ "$got" = null ] \
        && ok "($sh_) dispatch path: a human route is withdrawn as any route is" \
        || bad "($sh_) dispatch path: a human route is withdrawn as any route is" "gc.routed_to: $got"
    # A withdrawal the store refuses, or a subject read that is not its own
    # row alone, prints no success line and exits non-zero, so the sitting
    # answers nothing. A read that does not answer writes nothing at all.
    for stop in "DP_UPDATE_REFUSE=1|an update the store refuses" \
        "DP_SHOW_EMPTY=1|a subject read that answers no row" \
        "DP_SHOW_RC=1|a subject read that exits non-zero, whatever it printed,"; do
        IFS='|' read -r setting what <<EOF
$stop
EOF
        dp_seed "$POOLED"
        rc=$(run_dp "$run" "$DP/withdraw" "$setting")
        calls=$(tr '\n' ';' <"$DP/log")
        out=$(cat "$DP/out")
        case "$rc:$out" in
            0:*|*"carries no arm and no pool route"*) bad "($sh_) dispatch path: $what clears nothing for the answer" "exit $rc, out: $out" ;;
            *) ok "($sh_) dispatch path: $what clears nothing for the answer" ;;
        esac
        case "$setting:$calls" in
            DP_SHOW_*:*"bead disarm"*|DP_SHOW_*:*"bd update"*) bad "($sh_) dispatch path: …$what writes nothing" "calls: $calls" ;;
            DP_SHOW_*) ok "($sh_) dispatch path: …and writes nothing" ;;
        esac
    done
done
echo "── a review of an epic reads every open epic, forces no close, and records its review in one write ──"
# The evaluation's checklist reads every epic not yet closed for the ground it
# owns. The review closes each bead through the close gate, never forced,
# because bd refuses a close over an open child or a live blocker, and it
# records the review under its dated heading in one write.
EPIC_REVIEW_JOINED="$TMP/epic-review-squeezed"
tr -s '[:space:]' ' ' <"$EPIC_REVIEW" >"$EPIC_REVIEW_JOINED"
lacks "…never the open status alone" '-t epic --status open --' "$EPIC_EVAL" \
    "an epic in progress, blocked or deferred still owns its ground, and a read of the open status leaves it out"
lacks "…and gives none of the PR answers again" 'that answer took' "$EPIC_REVIEW_JOINED" \
    "a sign-off under the review's ruling would answer a gate still open under that ruling, and two retirements under one ruling share one record"
lacks "…and none is forced" '--force' "$EPIC_REVIEW" \
    "bd refuses a close over an open child or a live blocker, and the review settles what holds the bead instead"
lacks "…never off bd's parent filter, which also returns a bead moved out from under it" 'gc bd list --parent' "$EPIC_REVIEW" \
    "a bead whose parent edge was removed still lists under the parent its id names, so a close would wait on work that has left"
lacks "…in the checklist's reads of the work too" 'gc bd list --parent' "$EPIC_EVAL" \
    "a bead whose parent edge was removed still lists under the parent its id names, so the evaluation would count work that has left"
fenced_block "$EPIC_REVIEW" 'bead note "$EPIC" "$RECORD"' | fill_block >"$CH/block"
[ -s "$CH/block" ] && ok "the review record's block is found" \
    || bad "the review record's block is found" "no fenced bash block holds its append in $EPIC_REVIEW"
for sh_ in $shells; do
    run=$sh_
    [ "$sh_" = zsh ] && run="zsh -f"
    rc=$(run_chain "$run" "$CH/block")
    if [ "$rc" -eq 0 ] && head -n 1 "$CH/notes" | grep -qE '^## Epic review, [0-9]{4}-[0-9]{2}-[0-9]{2}$' \
        && grep -qxF 'Ruling: x. x' "$CH/notes" && grep -qxF 'Contract lacked: x' "$CH/notes" \
        && grep -qxF 'Evaluation: x' "$CH/notes" \
        && grep -q '^writer gctk bead note tk-e ' "$CH/log"; then
        ok "($sh_) converse-epic-review: the record lands on the epic under its dated heading"
    else
        bad "($sh_) converse-epic-review: the record lands on the epic under its dated heading" "exit $rc, notes: $(head -c 400 "$CH/notes")"
    fi
    sed 's/^Measures: x$/Measures: the `echo ran` and $HOME stay as written/' "$CH/block" >"$CH/literal-block"
    rc=$(run_chain "$run" "$CH/literal-block")
    if [ "$rc" -eq 0 ] && grep -qxF 'Measures: the `echo ran` and $HOME stay as written' "$CH/notes"; then
        ok "($sh_) converse-epic-review: what the record quotes stays as written"
    else
        bad "($sh_) converse-epic-review: what the record quotes stays as written" "exit $rc, notes: $(head -c 400 "$CH/notes")"
    fi
    rc=$(run_chain "$run" "$CH/block" 1)
    if [ "$rc" -ne 0 ] && [ ! -s "$CH/notes" ]; then
        ok "($sh_) converse-epic-review: a record the store refuses is not reported as written"
    else
        bad "($sh_) converse-epic-review: a record the store refuses is not reported as written" "exit $rc"
    fi
done
echo "── each real need scores highest on the skill that answers it ──"
# <expected skill> TAB <the need, verbatim>
cat >"$TMP/needs" <<'NEEDS'
work	I'll check how the sitting should carry out the routing before acting.
work	Before I route, I need to get the mechanics exactly right — the subject <bead> is the implementation task ("Wire a Dolt reclaim cadence"), so I must understand whether --route releases the held subject itself or expects a separate sibling bead.
work	Before the safety-critical writes, I need three things: the subject's own parent (work must be filed as a sibling), the right formula to route through (not a bare sling), and the exact `converse-signoff.sh` semantics.
work	Let me confirm the exact sling incantation used elsewhere in the codebase for routing fresh implementation work to the polecat pool, so I route it the canonical way.
work	The record/sign-off procedure is clear, but I need to get the routing shape exactly right before I act — specifically whether `--route` in the sign-off itself performs the sling, and how a bug subject (already a workable bead) is routed versus filing a sibling.
work	Before dispatching a third time, let me confirm how the pool actually starts work — does the polecat pour the formula on claim, or does it need the convoy pre-built?
work	Checking the subject's parent and the routing options first.
work	Checking cross-rig filing mechanics and default sling targets before creating.
work	Now working out the right way to retire this duplicate, since polecats may not close work beads themselves.
choose-formula	Since the drawing-board work is a **design** task, let me check which formula routes a design/spec pass while the subagents finish.
choose-formula	One last lookup (which formula a findings report runs on), then the framing goes up.
choose-formula	I'm checking which formula should carry the design work before I post my recommendation.
choose-formula	First checking which formula fits the comment clean-up, since it changes no repo.
choose-formula	Next I'm checking which formula the fix would go out on, so the framing can name it, and then I'll record the hold and post.
choose-formula	Before I write the framing, I'm checking which formula the `work` skill gives an investigation like this.
waits	No existing tracker covers the class gap. Checking the deferred-dispatch arm's usage before filing.
waits	Before arming, I'll check that an arm behind the park gate fits how the gate is meant to work.
waits	I'm reading `escalate.sh` to see how it files the visit and whether it wires the subject to it.
waits	Wiring the approved cleanup so it comes back to you on its own once the fix lands, and can't delete anything until you've approved the list. Checking the demand-filing verb first.
waits	Checking the demand-resolution verb first.
waits	First, the disarm command's usage.
records	Let me confirm the notes-append verb (I must not clobber the rich Sitting-1 notes) and re-stamp the takeaway.
prs	While the suite runs, I'm reading `pr-post.sh` to see how it marks the city's reply, so I can draft the answer to the review.
prs	Still routing: I'm finding the right way to send rework back to an open PR's branch, so the polecat works on the same PR rather than starting a new one.
prs	Before acting on your ruling, I'm checking that the PR's state hasn't moved overnight and reading how the sign-off files the rework.
NEEDS

# The converse action skills are loaded by name from the action table in the
# converse prompt, never chosen by description, so they are not competitors.
grep -E '^\| \*\*' "$PROMPT" | grep -oE '`converse-[a-z-]+`' | tr -d '`' | sort -u >"$TMP/by-name"
[ -s "$TMP/by-name" ] && ok "the action table names the skills it loads by name ($(tr '\n' ' ' <"$TMP/by-name"))" \
    || bad "the action table names the skills it loads by name" "no \`converse-…\` names in $PROMPT"
while read -r s; do
    [ -r "$SKILLS/$s/SKILL.md" ] && ok "$s: the skill the action table names exists" \
        || bad "$s: the skill the action table names exists" "no $SKILLS/$s/SKILL.md"
done <"$TMP/by-name"
for d in "$SKILLS"/converse-*/; do
    s=$(basename "$d")
    grep -qx "$s" "$TMP/by-name" && ok "$s: the action table loads it by name" \
        || bad "$s: the action table loads it by name" "no row of the action table in $PROMPT names \`$s\`"
done

awk -F '\t' -v byname="$TMP/by-name" '
    BEGIN {
        # Function words, then the words a hunt uses for hunting itself (the
        # script, its usage, the syntax), which name no act.
        n = split("a about above after again against all also am an and any are as at be because been before being below between both but by can cannot could d did do does doing don down during each else even ever every exactly few first for from further get gets getting go going got had has have having he her here hers him his how i if in into is isn it its itself just know last let lets ll look looking looks m make me might more most must my myself need needed needs no nor not now of off on once only or other ought our ours out over own per re right s same see seems shall she should so some such sure t than that the their them then there these they this those though through to too under until up us use used uses using ve very want was way we well were what when where whether which while who whom why will with within without would yet you your yours " \
                  "check checks checked checking confirm confirming find figure understand covers cover read reads reading script scripts step steps flag flags verb verbs usage command commands syntax mechanic mechanics contract contracts interface semantics tool tools option options order", sw, " ")
        for (i = 1; i <= n; i++) stop[sw[i]] = 1
        while ((getline line < byname) > 0) skip[line] = 1
    }
    # stem <word> — strip one common ending. "ing" and "ed" come off only when
    # a vowel is left, so sling keeps its shape.
    function stem(w,   n, c, r) {
        n = length(w)
        if (n > 4 && w ~ /(ies|ied)$/) return substr(w, 1, n - 3) "y"
        r = ""
        if (n > 5 && w ~ /ings$/) r = substr(w, 1, n - 4)
        else if (n > 4 && w ~ /ing$/) r = substr(w, 1, n - 3)
        else if (n > 3 && w ~ /ed$/) r = substr(w, 1, n - 2)
        if (r != "" && r ~ /[aeiouy]/) {
            w = r
            n = length(w)
            c = substr(w, n, 1)
            if (n > 3 && c == substr(w, n - 1, 1) && c !~ /[lsz]/) w = substr(w, 1, n - 1)
        } else if (n > 3 && w ~ /es$/) w = substr(w, 1, n - 2)
        else if (n > 2 && w ~ /s$/ && w !~ /ss$/) w = substr(w, 1, n - 1)
        n = length(w)
        if (n > 3 && w ~ /e$/) w = substr(w, 1, n - 1)
        return w
    }
    # stems <text> — fill the global set S with the text'"'"'s stems.
    function stems(text,   k, n, words) {
        for (k in S) delete S[k]
        text = tolower(text)
        gsub(/[^a-z0-9]+/, " ", text)
        n = split(text, words, " ")
        for (k = 1; k <= n; k++) {
            if (words[k] == "" || (words[k] in stop)) continue
            S[stem(words[k])] = 1
        }
    }
    FNR == NR {
        if ($1 in skip) next
        nsk++; sk[nsk] = $1
        stems($2)
        for (k in S) { has[$1, k] = 1; df[k]++ }
        next
    }
    {
        want = $1; need = $2
        stems(need)
        best = ""; bestsc = -1; second = ""; secsc = -1; wantsc = 0; wanthits = ""
        for (i = 1; i <= nsk; i++) {
            s = sk[i]; sc = 0; hits = ""
            for (k in S) if ((s, k) in has) { sc += 1 / df[k]; hits = hits " " k }
            if (s == want) { wantsc = sc; wanthits = hits }
            if (sc > bestsc) { second = best; secsc = bestsc; best = s; bestsc = sc }
            else if (sc > secsc) { second = s; secsc = sc }
        }
        if (best == want && bestsc > 0 && bestsc > secsc)
            printf "ok\t%s\t%s scores %.2f (%s ), next %s %.2f\n", need, want, wantsc, wanthits, second, secsc
        else if (best == want)
            printf "bad\t%s\t%s ties %s at %.2f (%s )\n", need, want, second, wantsc, wanthits
        else
            printf "bad\t%s\t%s scores %.2f (%s ), but %s scores %.2f\n", need, want, wantsc, wanthits, best, bestsc
    }
' "$TMP/corpus" "$TMP/needs" >"$TMP/scores"

while IFS="$(printf '\t')" read -r verdict need detail; do
    if [ "$verdict" = ok ]; then
        ok "\"$need\": $detail"
    else
        bad "\"$need\"" "$detail"
    fi
done <"$TMP/scores"
rows=$(grep -c . "$TMP/needs")
scored=$(grep -c . "$TMP/scores")
[ "$rows" = "$scored" ] && ok "every need was scored ($scored)" || bad "every need was scored" "$scored of $rows"

echo
echo "skill-needs: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
