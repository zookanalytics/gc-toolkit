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
# The same file pins the skills' shape: each names its neighbors, keeps
# converse's vocabulary out of its description, and calls every writer as the
# pack's own copy through the pack command `gc <binding> scripts-dir`, leaving
# the agent to fill in the binding the city imports the pack under, so no pack
# skill names one. It pins that command and checks it against the real gc
# under a renamed import. It pins that the converse steps and the mechanik give
# the exact command for each act they name while the skills explain the act
# once, with one fragment pointing both prompts at the skills. It pins how the
# prompt's hand-back definition has a framing name its subject and state its
# decision, and that the hold skill points at it and has a ruling on an open
# PR say where each of the PR's open review points lands. It pins that the
# dispatch fragment the keeper composes arms through gctk's verb by the gctk-bin
# block and calls gc-bd-watch.sh the work skill's way, and that the mechanik's
# prompt calls gc-bd-watch.sh under the binding it is rendered with, so its
# render reaches the pack's own copy. It pins that a formula's own
# description, not a doc, says which work
# the formula fits. It pins that a problem in software the rig does not own goes
# through the external-issue skill, which alone holds that path's commands and
# files the finding set aside, with no send drafted and no question asked.
# It runs each example whose second step depends on its first
# under a gc that refuses the first step, and fails if anything after it runs.
# It runs the settle step's arm under a gc that answers a dep add as bd does for
# a blocker in another store, and fails if the arm runs. It runs the settle
# step's stay call, and the rework, accept and return calls the settle and
# continue steps derive from it, through the real sign-off's parser, and fails
# if the parser refuses one. It runs the stay's promise and the prs skill's ask
# through gctk built from this checkout, and fails unless each reaches the
# store. It runs the stay's claim-back before a fallback hold, and the hold's
# record, under a stub gc, and fails unless each line prints only for a
# conversation claimed under the sitting. It runs the converse prompt's drain
# read under a stub gc,
# and fails unless a list that does not read prints UNREADABLE, never the NONE
# that drains a sitting that stays. It runs the premise
# re-check's moot or benign close under stubs, and fails unless the close
# settles a headline that still waits on a subject nothing holds any more,
# leaves one that an open blocker holds, and closes the conversation only once
# every read and write before it has answered. It runs the edit skill's copy of a
# UI under a stub gc, and fails unless the copy runs the command the rig declares
# as its ui_serve_command, as written, from the tree, with the city's publisher,
# and starts no copy for a rig that declares none. It pins that the demo:capture
# skill and the demo check read that command for a capture of the rig's app, and
# that they start a drafted terminal script's shell at the worktree's root, as
# the drafter's script expects. It pins that every skill and formula names a
# pack skill to load by its catalog
# name, never by its path, so an agent in any tree loads the installed pack's
# copy.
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
DESIGN_FORMULA="$REPO/formulas/mol-design-convoy.toml"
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

echo "── a step that names an act gives its exact command, and the skill explains it once ──"
lacks() {
    if contains "$(cat "$3")" "$2"; then bad "$1" "$4"; else ok "$1"; fi
}
have() {
    if contains "$(cat "$3")" "$2"; then ok "$1"; else bad "$1" "missing: $2"; fi
}
have "the action table points asking for work at the skills" '`gc-toolkit.work`, `gc-toolkit.waits`, `gc-toolkit.records`, `gc-toolkit.prs`' "$PROMPT"
have "the record step gives the note it writes" '"$GCTK" bead note "$SUBJECT" "The operator ruled in conversation $CONVERSATION: <what was decided>. <why>. It answered <the question or the recommendation>.' "$SETTLE"
have "…and the comment that carries the sitting's account" 'gc bd comment "$SUBJECT" --file' "$SETTLE"
have "…and the note of a current-state block" '"$GCTK" bead note "$SUBJECT" "## Current state' "$SETTLE"
have "the settle step gives the create and the send for routed work" '"$GCTK" bead send "$WORK" --to <rig>/<pool> --on <formula>' "$SETTLE"
have "the settle step gives the subject's parent lookup" 'converse-parent.sh" "$SUBJECT"' "$SETTLE"
# Where new work is filed has two cases (docs/component-model.md, I1). A
# dependency sits beside the bead that waits on it, because bd refuses a blocks
# edge from a parent to its own descendant. Work that decomposes an epic is that
# epic's member, and nothing makes the epic wait on it. A blanket "never under
# the bead it came from" would keep an epic's own decomposition out of it.
have "…and the work skill states the rule it serves: a dependency goes beside the bead it came from" \
    'A dependency goes beside the bead it came from, never under it.' "$WORK_SKILL"
have "…and work that decomposes an epic is that epic's member" \
    'Work that genuinely decomposes an epic is a member of that epic.' "$WORK_SKILL"
lacks "…and no blanket rule keeps new work out from under the bead it came from" \
    'Never file it under the bead it came from' "$WORK_SKILL" \
    "an epic's decomposition is filed under that epic, even when the epic is the bead it came from"
lacks "…in the body or in the description every agent reads" \
    'never under the bead it came from' "$WORK_SKILL" \
    "the description carries the rule to every role, so it states both cases"
have "the settle step files an epic subject's decomposition as its member" \
    'created with `--parent "$SUBJECT"`' "$SETTLE"
have "…and makes the epic no wait on that member, which bd refuses" \
    'and the epic makes no wait on it' "$SETTLE"
tr -s '[:space:]' ' ' <"$SETTLE" >"$TMP/settle-squeezed"
have "…but a sitting that stays promises it" \
    'A sitting that stays for it promises it.' "$TMP/settle-squeezed"
# The sitting makes the subject's wait on work it sends in the send's own
# block, so the wait holds the subject before any gate is answered, and the
# sign-off names none.
have "the settle skill makes the subject wait on the work it sends, in the send's block" \
    '&& GCTK_SCRIPTS_DIR="$CONV" "$GCTK" bead wait "$SUBJECT" --for "$WORK" --then close --brief' "$SETTLE"
have "…has an epic subject wait on a dependency it sent by a park, since the wait refuses an epic" \
    '`"$GCTK" bead park "$SUBJECT" --waiting-on "$WORK"`' "$SETTLE"
have "…and withdraws the subject's arm before that wait, whose closer's arm the disarm would take off too" \
    'Withdraw before the wait, and never once it stands' "$TMP/settle-squeezed"
have "the continue skill sends a ruling's work with the subject's wait on it" \
    'send it then, with the subject'"'"'s wait on it' "$CONTINUE"
lacks "…and no sentence says a wait the store refuses only warns" 'A wait the store refuses only warns' "$TMP/settle-squeezed" \
    "the sign-off stops when takeaway cannot wire a wait"
lacks "…and keeps no blanket rule against filing under the subject" \
    'Never file it under the subject' "$SETTLE" \
    "an epic subject's decomposition is filed as its member"
# An epic may land through Deliveries, each an epic under it whose description
# opens with an Aim: line (docs/epics.md). Work under an epic goes into the open
# Delivery whose aim covers it, so the filer lists those first. A Delivery is
# filed by the operator's aim alone, and goes to no pool. A follow-up never goes
# under a closed parent, where it would follow no priority and sit under no open
# row, so the parent lookup gives the nearest open ancestor.
have "the work skill lists an epic's open Deliveries before filing under it" \
    'gc bd list --parent <epic> -t epic --limit 0 --json' "$WORK_SKILL"
have "…files a Delivery as an epic under its epic" \
    'gc bd create "Delivery: <what it lands>" -t epic --parent <epic>' "$WORK_SKILL"
have "…only by the operator's decision that aims it" \
    "A Delivery is filed only by the decision that aims it, and that decision is the" "$WORK_SKILL"
have "…and says the parent lookup climbs past a closed parent" \
    'This prints that parent, or the nearest open bead above it once' "$WORK_SKILL"
# The work skill's "File a Delivery" says when a design's own run files the bead
# that files its units, and gives the wait that starts that bead once the
# design's bead closes. The filing skill, which a design's run loads to place
# the design, points there.
have "…and has a design's own run file the bead that files its units" \
    'File the work the design <design bead> names, once it is approved' "$WORK_SKILL"
have "…which waits on the design's bead and starts once that bead closes" \
    '"$GCTK" bead wait <the filing bead> --for <design bead> --then start --on mol-polecat-report' "$WORK_SKILL"
FILING_JOINED="$TMP/filing-squeezed"
tr -s '[:space:]' ' ' <"$SKILLS/filing-documentation/SKILL.md" >"$FILING_JOINED"
have "the filing skill sends a design that names units to that section" \
    'the `gc-toolkit.work` skill'"'"'s "File a Delivery" says whether the run that writes it also files a bead that files those units once the approval lands, and gives the calls.' "$FILING_JOINED"
have "the settle step says the same of the subject's parent" \
    "It is the subject's own parent, or the nearest open" "$SETTLE"
have "the settle step gives the wait it names, as work the operator routed" '"$GCTK" bead wait <follow-up> --for <blocker> --then start --operator-routed' "$SETTLE"
have "the settle skill gives the disposal writer's call" 'bead-rehome.sh" --origin "$SUBJECT"' "$SETTLE"
have "the settle skill gives the retire call, through the sign-off" '--ruled yes --ruling "<the ruling, one line>" --retire not-needed' "$SETTLE"
have "…as the prs skill does" '--ruled yes --ruling "<the ruling, one line>" --retire not-needed' "$PRS_SKILL"
# A gate can hold a merge, so a sitting answers every gate through the sign-off
# writer, which carries out what the ruling does to the PR first.
have "the continue step answers a ruling on a turn that does not sign off through the writer" 'converse-signoff.sh" --conversation "$CONVERSATION" --answer <gate>' "$CONTINUE"
lacks "…and never through a bare gate resolve" 'gc bd gate resolve <gate>' "$CONTINUE" \
    "a bare resolve releases what the gate holds before the ruling's rework or retirement is in place"
# The hold keeps the subject's arm and route, so an answer that clears its last
# blocker releases it to them. Before the answer, a ruling that sends the
# subject elsewhere withdraws both, by the settle skill's one block, which the
# dispatch-path section below runs.
have "…and first settles the dispatch path by the settle skill's block" "settle the subject's dispatch path, as \`gc-toolkit.converse-settle\` gives it" "$CONTINUE"
have "the settle skill withdraws an arm the ruling does not keep" '"$GCTK" bead disarm "$SUBJECT" --reason "$WHY"' "$SETTLE"
have "…and a pool route" 'gc bd update "$SUBJECT" --unset-metadata gc.routed_to' "$SETTLE"
# One writer starts a recommendation, under the bead's acceptance lock and a
# token that finds a start an Accept that stopped part way already poured. A
# sling of the agent's own pours the formula again once that run has finished.
have "the work skill takes a recommendation through Accept's writer, on the question the operator approved" '"$GCTK" bead accept <question>' "$WORK_SKILL"
lacks "…and writes no recommendation record of its own" 'gc.recommendation' "$WORK_SKILL" \
    "a write of the record of its own bypasses Accept's lock and token, and starts the recommendation twice"
have "the settle step takes a subject's recommendation through the sign-off" '--ruled yes --accept' "$SETTLE"
have "the continue skill gives the call that opens a conversation" 'gc-helm.sh" open <bead>' "$CONTINUE"
have "the prs skill gives the PR post calls the return uses" 'pr-post.sh" reply --host github.com' "$PRS_SKILL"
# A sitting that sends work agrees with the operator whether it ends at its
# hand-off or stays for the work's return. A stay comes back for one piece of
# work, before the operator's next decision about it, and always to discuss the
# result with them, so the sitting says which piece and when, in their terms,
# and says that trouble on the work and other work it sent bring it no return.
# Each skill that puts the choice carries the same table of when each stay comes
# back (specs/tk-ai367om/design.md, section 3). One that stays sleeps with its
# conversation open, and the entry (converse-entry.sh, its own suite) tells its
# return, and a wake while the work is out, from a fresh sitting.
tr -s '[:space:]' ' ' <"$PROMPT" >"$TMP/prompt-stay"
have "the prompt says a stay comes back for one piece of work, before the operator's next decision, to discuss the result whatever it finds" \
    'A stay comes back for one piece of work, before the operator'"'"'s next decision about it, and always to discuss the result with them, whatever it finds.' "$TMP/prompt-stay"
have "…says which piece and when it would come back, in the operator's terms, from the skills' table" \
    'Say which piece it is for, and when it would come back, in the operator'"'"'s terms, as the table of when a stay comes back gives (`gc-toolkit.converse-hold`, `gc-toolkit.converse-settle`).' "$TMP/prompt-stay"
have "…says trouble on the work does not bring the sitting back" \
    'Trouble on the work, such as a failed check or a question filed on it, does not bring the sitting back' "$TMP/prompt-stay"
have "…and that other work the ruling sends brings no return of its own" \
    'Other work the ruling sends brings no return of its own, so say so.' "$TMP/prompt-stay"
have "…recommends staying when the discussion helps judge the result" \
    'Recommend staying when the discussion will help judge the result' "$TMP/prompt-stay"
have "…and ending when the brief and the ordinary checks suffice" \
    'Recommend ending when the brief and the work'"'"'s ordinary checks suffice.' "$TMP/prompt-stay"
have "…puts the choice to the operator, so they need not know to ask" \
    'Put the choice to the operator with your recommendation, so they need not know to ask, and never stay without their agreement.' "$TMP/prompt-stay"
have "…says the return waits for the operator whatever it found, and the PR waits for them" \
    'and waits for them whatever it found. The work'"'"'s PR does not merge until they settle it with you.' "$TMP/prompt-stay"
have "…and says a sitting that ends promises nothing it cannot keep" \
    'makes no promise of its own to confirm, check, watch or follow up' "$TMP/prompt-stay"
for f in "$HOLD" "$SETTLE" "$STAY"; do
    skill=$(basename "$(dirname "$f")")
    have "$skill: a stay for new work with its own PR comes back once the city has finished with that PR, or at the work's close if that comes first" \
        '| New work that opens its own PR | Once the city has finished with that PR. Work that closes first brings the sitting back at its close. |' "$f"
    have "$skill: …one for a rework of the PR under discussion once the city has finished with that PR again" \
        '| A rework of the PR under discussion | Once the city has finished with the PR again. |' "$f"
    have "$skill: …one for the conversation's own subject once the city has finished with its PR, or at its close if that comes first" \
        '| The conversation'"'"'s own subject | Once the city has finished with the subject'"'"'s PR. A subject that closes first brings the sitting back at its close. |' "$f"
    have "$skill: …and one for work with no PR of its own once that work closes" \
        '| Work that opens no PR of its own | Once the work closes. |' "$f"
    tr -s '[:space:]' ' ' <"$f" >"$TMP/$skill-stay-table"
    if [ "$f" = "$STAY" ]; then
        have "$skill: …where the city has finished with a PR once only the operator's part is left, with the city's open work as examples and the gate's own status as its owner" \
            'The city has finished with a PR when only the operator'"'"'s part is left on it. It has not finished while any work of its own is open there, such as a send-back, a review run, a check still running, or a head its review has not passed. The landing order resolves the stay'"'"'s gate at that moment, on the PR'"'"'s own status (`prstatus.Own`).' "$TMP/$skill-stay-table"
    else
        have "$skill: …where the city has finished with a PR once only the operator's part is left, as converse-stay defines it" \
            'The city has finished with a PR when only the operator'"'"'s part is left on it, as `gc-toolkit.converse-stay`'"'"'s When a stay comes back defines.' "$TMP/$skill-stay-table"
    fi
done
tr -s '[:space:]' ' ' <"$HOLD" >"$TMP/hold-stay"
have "the framing's decision names the piece a stay is for and when it would come back" \
    'It names the one piece of work a stay would be for, and says when the stay would come back, in the operator'"'"'s terms, that it comes back to discuss the result whatever it finds, and that other work the ruling sends brings no return of its own' "$TMP/hold-stay"
tr -s '[:space:]' ' ' <"$SETTLE" >"$TMP/settle-stay"
have "the settle skill puts the choice with when a stay would come back" \
    'Put it to them with your recommendation, and say when a stay would come back, in their terms' "$TMP/settle-stay"
have "…writes what was agreed into the order as a list of items the return can check" \
    'Write what was agreed into the order as a list of items. Each item is a thing the result either covers or does not.' "$TMP/settle-stay"
have "…promises the work it sends itself right after the send, before the sign-off" \
    'When the sitting stays for work it sends itself, promise that work right after its send, before the sign-off' "$TMP/settle-stay"
have "…and tells the operator before it stays that other work brings no return of its own" \
    'Before it stays, tell the operator that each other piece of work the ruling sends brings no return of its own' "$TMP/settle-stay"
have "…and stays for the subject by sending it, promising it, then staying" \
    'A sitting that stays for the subject sends it first, then promises it, then makes this sign-off its stay' "$TMP/settle-stay"
have "the prompt enters through converse-entry.sh, which tells each entry apart" \
    '/converse-entry.sh"' "$PROMPT"
# A sitting still up when its work closes gets no wake, only Gas City's notice
# that a blocker closed, so the prompt runs the entry on that notice too.
have "…and runs it on Gas City's notice that a blocker closed, which a sitting still up gets in place of a wake" \
    'and on Gas City'"'"'s notice that a blocker closed and your conversation may be unblocked, run the entry before anything else' "$TMP/prompt-stay"
# A full context ends no sitting. The provider compacts the thread, and the
# sitting runs the entry again before anything else and goes on with its
# conversation, so the only early ending left is one the operator asks for.
have "…and runs it again after each compaction of its context" \
    'Each time this session starts or wakes, after each compaction of its context, and on Gas City' "$TMP/prompt-stay"
have "…and says a full context ends nothing, because the provider compacts it and the sitting carries on" \
    'A full context ends nothing either: your provider compacts the thread into a summary, and the sitting carries on with its conversation. After a compaction, run the entry again before anything else' "$TMP/prompt-stay"
have "…and hands the conversation back to the operator's queue only when the operator asks to end the sitting before they rule" \
    'When the operator asks to end the sitting before they rule, hand the conversation back to their queue (`gc-toolkit.converse-settle`, Ending early).' "$TMP/prompt-stay"
tr -s '[:space:]' ' ' <"$SETTLE" >"$TMP/settle-early"
have "the settle skill ends a sitting early when the operator asks to end it before they rule" \
    'When the operator asks to end the sitting before they rule, such as asking to put the conversation back in their queue or for a handoff, end the sitting early:' "$TMP/settle-early"
have "…and never because its context filled, since a full context is compacted and the sitting goes on" \
    'Never end a sitting the operator has not ruled on to unblock something else. A full context ends no sitting either: the provider compacts it, and the sitting runs its entry again and goes on' "$TMP/settle-early"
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
have "the prompt reads an interrupted entry as a restart or a compaction" \
    '| `interrupted` | A restart or a compaction came in the middle of the sitting. |' "$TMP/prompt-stay"
tr -s '[:space:]' ' ' <"$CONTINUE" >"$TMP/continue-restart"
have "the continue skill picks a sitting up after a compaction as after a restart" \
    'names this skill when a restart or a compaction came while the hold stood' "$TMP/continue-restart"
have "…and first takes up each turn of the operator's it has not finished, whether the thread or the summary shows it" \
    'First take up each turn of the operator'"'"'s that you have not finished, as Each turn says. Such a turn can be a ruling you have not carried out or a question you have not answered, in your thread or in its summary.' "$TMP/continue-restart"
have "…and works from its thread or summary and the entry's output, reading again only the part a turn needs that neither holds" \
    'Work from your thread, or its summary, and from what the entry printed. Read again only what a turn needs that neither holds, and only that part of it.' "$TMP/continue-restart"
have "…and waits for the operator only once none is left" \
    'Once none is left, wait for the operator: there is nothing else to do.' "$TMP/continue-restart"
lacks "…and never waits while a turn of the operator's is unfinished" \
    'Your thread holds the framing you posted.** Wait for the operator' "$TMP/continue-restart" \
    "a compaction's summary can quote a ruling the sitting has not carried out"
# A compaction can come between the sign-off and the steps a sitting takes
# after it, such as the hand-back, whether the sign-off closed the
# conversation or handed it back to the operator's queue. The entry then finds
# no conversation, so the sitting takes those steps before it drains.
have "the prompt finishes the steps after its own sign-off before a none entry drains, whichever way the sign-off left the conversation" \
    'Check your thread for a sign-off of your own. It may have closed the conversation or handed it back to the operator'"'"'s queue. Take each step after it that has not landed. Those steps are the subject'"'"'s send or close, where the ruling makes one, and the hand-back, recorded and posted. Then `gc runtime drain-ack`, and stop.' "$TMP/prompt-stay"
lacks "…and never drains on none before that message" \
    '| `none` | No conversation is assigned to this session. | `gc runtime drain-ack`, and stop. |' "$TMP/prompt-stay" \
    "a compaction between a sign-off and its message leaves the entry no conversation"
# Gas City refuses a session's own drain-ack while the session holds a claim it
# started and has not finished, so a sitting that holds its conversation when
# Gas City stops the session goes on with it, and acknowledges the drain once
# the conversation no longer holds it. A stop writes nothing to the
# conversation before it tries the acknowledgement.
have "…whose stop writes nothing to the conversation before it acknowledges the drain" \
    'On `stop`, write nothing to the conversation. Run `gc runtime drain-ack`' "$TMP/prompt-stay"
have "…and says a sitting refused its ack over its conversation goes on with it" \
    'The acknowledgement is refused because this session holds the conversation**, which it started and has not finished. The sitting goes on: carry the conversation on where your thread left it, and run the acknowledgement again once the conversation is closed, back in the operator'"'"'s queue or left to wait.' "$TMP/prompt-stay"
have "…and asks for help when its thread does not hold the conversation" \
    'The acknowledgement is refused and your thread does not hold the conversation**, so you cannot tell where it was left. Say so in the thread, mail the witness `HELP:` with `--notify`, and wait.' "$TMP/prompt-stay"
lacks "…and reconstructs no entry from a conversation's notes" 'staying:' "$PROMPT" \
    "the entry reads the record; the prompt acts on what it prints"
# The stay takes one of its forms: its own call sends the work and promises it,
# or the sitting sends the work, promises it with gctk gate create, then stays.
# A call that sends nothing refuses with no gate, so a skipped promise stops the
# stay. The return records the hold first, reads the result at the head the
# gate closed at and the head the PR has now, checks each agreed item, and
# posts a summary that closes with one of its closing lines, then waits for the
# operator whatever it found.
have "the stay skill stays through the sign-off" \
    '--stay "<what the operator agreed, which the return checks the work against, one line>"' "$STAY"
tr -s '[:space:]' ' ' <"$STAY" >"$TMP/stay-squeezed"
have "…and a stay drains nothing" 'A stay closes nothing, so it drains nothing' "$TMP/stay-squeezed"
have "…and its hand-back says when the sitting comes back" \
    'says when the sitting comes back, in the table'"'"'s terms, to discuss the result against what was agreed' "$TMP/stay-squeezed"
have "…and the agreement is a list of items the return can check" \
    'Write what was agreed as a list of items the return can check' "$TMP/stay-squeezed"
have "…and trouble on the work does not bring the sitting back" \
    'Trouble on the work does not bring the sitting back' "$TMP/stay-squeezed"
have "the stay skill gives the stay's first form, whose own call sends the work and promises it" \
    'The stay'"'"'s own call sends the work.** A ruling that sends the PR under discussion back goes out through the call'"'"'s `--rework`. A ruling that takes the subject'"'"'s recommendation goes out through its `--accept`.' "$TMP/stay-squeezed"
have "…and its second, where the sitting sends the work, promises it, then stays" \
    'You send the work.** New work, the subject you sling, and another PR you send back through the `gc-toolkit.prs` skill are sent before the sign-off. Once the send is made, promise the work, and then stay.' "$TMP/stay-squeezed"
have "…with the promise's command, which names the gate's type where the sitting types it" \
    '"$GCTK" gate create --type gctk:needs-review --await-id <work-bead-id> --blocks "$CONVERSATION"' "$STAY"
have "…which a call that sends nothing needs, since it refuses with no open gate, each condition its own item" \
    'A call with nothing to come back for.** The call refuses when both of these hold: - It sends nothing: neither `--rework` nor `--accept`. - The conversation waits on no open gate. Its message gives the promise'"'"'s command. Promise the work you sent with it, then run the call again.' "$TMP/stay-squeezed"
have "…and the stay says a piece its call sends that it is not for brings no return of its own" \
    'For each piece the call sends that the stay does not come back for, it prints that the piece brings no return of its own. Say so in the hand-back.' "$TMP/stay-squeezed"
lacks "…and no stay waits on a convoy" 'convoy' "$STAY" \
    "a stay waits for one piece of work through its gate"
# A ruling made on a visit, while the stay's gate is open, adds to the piece the
# sitting waits for through an ask on it, or sends other work, which gets no
# gate (specs/tk-ai367om/design.md, section 9).
have "a ruling on a visit that adds to the piece is an ask on it, whose gate is open already" \
    'That is an ask on that piece, and its gate is open already, so the stay goes on' "$TMP/stay-squeezed"
have "…for the PR under discussion, the stay's call again in its rework form, which keeps the gate" \
    'run the stay'"'"'s call again in its rework form, which files the ask and keeps the gate' "$TMP/stay-squeezed"
have "…for another PR, the ask the prs skill gives" \
    'For another PR, such as new work'"'"'s, file the ask on its anchor as the `gc-toolkit.prs` skill'"'"'s send-back gives, and run nothing else.' "$TMP/stay-squeezed"
have "…and one that sends other work promises nothing, which brings it no return" \
    'and promise nothing, because the stay waits for one piece at a time and the promise refuses a second' "$TMP/stay-squeezed"
have "the return records what the operator owes first" \
    'Record what the operator owes, first**, as `gc-toolkit.converse-hold` gives (Record the hold).' "$TMP/stay-squeezed"
have "…reads the PR at the head the entry's returned line names and at the head it has now" \
    'Read the work'"'"'s PR at the head the entry'"'"'s `returned` line names and at the head it has now' "$TMP/stay-squeezed"
have "…and reports on a newer head only once the city has finished with the PR at that head" \
    'Report on the head the PR has now only once its status shows that the city has finished with the PR at that head (When a stay comes back, above).' "$TMP/stay-squeezed"
have "…and a return for work that closed checks it except when the PR merged at a head already discussed, in a step of its own" \
    '2. Check it against what was agreed, as above. Skip this check when the PR merged at a head you already discussed. 3. Wait for the operator, as on any return.' "$TMP/stay-squeezed"
have "…checks the result against each agreed item" 'Check it against what was agreed, item by item.' "$TMP/stay-squeezed"
have "…posts a summary that closes with one of its closing lines" \
    'closes with one of these lines, so the operator can tell at a glance which it is' "$TMP/stay-squeezed"
have "…the first: every item is covered" \
    'every item is covered, you see nothing left to discuss, and they can approve when they are comfortable, or raise anything else;' "$TMP/stay-squeezed"
have "…the second: some items still need the operator's word" \
    'some items are covered, and it names each one that still needs their word, with the question;' "$TMP/stay-squeezed"
have "…the third: a departure they have to rule on" \
    'the work departs from what was agreed in a way they have to rule on.' "$TMP/stay-squeezed"
have "…and waits for the operator whichever line it closed with" \
    'Wait for the operator**, whichever line the summary closed with.' "$TMP/stay-squeezed"
have "the stay skill gives the return its sign-off" \
    'Sign off with the stay'"'"'s call less `--stay` and less any `--rework`, whose ask has closed.' "$TMP/stay-squeezed"
have "…with --no-rework added when the work has a PR, which the return holds, in a sentence of its own" \
    'When the work has a PR, add `--no-rework`.' "$TMP/stay-squeezed"
have "…which leaves out the --pr-anchor of a rework that picked its PR" \
    'Leave out the `--pr-anchor` that named the PR the rework went to' "$TMP/stay-squeezed"
have "…or settles, lifts the settled PR's hold, and stays for another piece" \
    'Lift the hold on the PR they settled (`gc-toolkit.converse-hold`), then promise the next piece and stay (Stay, above).' "$TMP/stay-squeezed"
have "…and the return passes and fails nothing" \
    'It works on nothing, takes no check'"'"'s send-back, and passes and fails nothing' "$TMP/stay-squeezed"
# Context that runs low during a return changes which session finishes the
# comparison, never whether it is done: the sitting compacts and goes on, or
# records a hand-over that the next session on the conversation starts from.
have "…and context that runs low never ends the comparison" \
    'Never sign off, hold, or tell the operator that the comparison is done because your context ran low' "$TMP/stay-squeezed"
lacks "…nor lets a sitting sign off without it" 'say so in a hand-back and sign off the same way' "$TMP/stay-squeezed" \
    "the comparison stays owed when context runs low, and another session finishes it"
have "…which a fresh session takes over only from a hand-over recorded before the reset" \
    'Never reset during a return without this hand-over.' "$TMP/stay-squeezed"
# Gas City's context advisory, which tells a session to reset itself, is off
# for every sitting, so no return is handed over on its notice.
lacks "…and no return is handed over on Gas City's context notice, which no sitting gets" \
    "context notice" "$TMP/stay-squeezed" "every converse template turns the advisory off"
have "…and the return starts from a hand-over an earlier session left" \
    'The conversation'"'"'s notes carry a return hand-over** from an earlier session' "$TMP/stay-squeezed"
# The return records its hold before it checks the work, so a restart after
# that reads the hold as standing and loads the continue skill, which sends a
# return whose check is not finished back to the stay's skill.
tr -s '[:space:]' ' ' <"$CONTINUE" >"$TMP/continue-stay"
have "the continue skill sends a restart during a return back to finish it, when the thread shows the return unposted" \
    'Your thread shows a return whose summary you have not posted.** Finish the return from where it stopped (`gc-toolkit.converse-stay`, The return).' "$TMP/continue-stay"
have "…and when the notes carry a return hand-over after their newest hold, each case its own" \
    'The conversation'"'"'s notes carry a `## Return hand-over` after their newest `holding:` line.** Finish the return from that hand-over (`gc-toolkit.converse-stay`, The return).' "$TMP/continue-stay"
# The roles that route work point at the four skills through one fragment, so
# the pointer is written once: each prompt includes it and keeps no copy of its
# own. The skill descriptions every agent sees say when to load each skill, so
# no prompt restates that, and no prompt singles out one formula.
ASK="$REPO/template-fragments/ask-for-work.template.md"
tr '\n' ' ' <"$ASK" >"$TMP/ask-joined"
have "one fragment names the four skills" '`gc-toolkit.work`, `gc-toolkit.waits`, `gc-toolkit.records` or `gc-toolkit.prs`' "$TMP/ask-joined"
for f in "$PROMPT" "$MECHANIK"; do
    role=$(basename "$(dirname "$f")")
    have "$role: the prompt includes that fragment" '{{ template "ask-for-work" . }}' "$f"
    tr '\n' ' ' <"$f" >"$TMP/joined-$role"
    lacks "$role: …and keeps no copy of its own" '`gc-toolkit.records` or `gc-toolkit.prs`' "$TMP/joined-$role" \
        "the ask-for-work fragment says it once for every prompt that includes it"
done
lacks "the mechanik prompt does not single out a design-first initiative" 'design-first initiative' "$MECHANIK" \
    "choosing a formula is the choose-formula skill's"
lacks "the converse prompt does not single out a design-convoy" 'design-convoy included' "$PROMPT" \
    "choosing a formula is the choose-formula skill's"
lacks "the prompt no longer carries the design-convoy questions" 'design-convoy-routing' "$PROMPT" \
    "choosing the formula is the choose-formula skill's"
# Every converse framing is composed from the prompt's hand-back definition, so
# the definition says how a framing places its subject and the step skills point
# at it. These read the prompt with its whitespace squeezed, so a re-wrap keeps
# them.
PROMPT_JOINED="$TMP/prompt-squeezed"
tr -s '[:space:]' ' ' <"$PROMPT" >"$PROMPT_JOINED"
have "a message that returns a decision, a framing, a sign-off or a return is one brief" \
    'is a hand-back: a brief for the operator.' "$PROMPT_JOINED"
have "…written once, as one screen, in order" 'Write it once, as one screen, in this order:' "$PROMPT_JOINED"
have "…which opens on what the message answers or asks, in the operator's words" \
    'the first sentences say what the message answers or asks, in the operator'"'"'s words, so they could act on it if they read no further.' "$PROMPT_JOINED"
have "…answering each question the operator asked before any account of how things work" \
    'When they asked something, answer each question in a sentence or two they could repeat to someone else, before any account of how things work.' "$PROMPT_JOINED"
have "…and asking a point held in the code's or the city's terms as what it changes that they would see" \
    'is not yet a question they can answer, so ask it as what it changes that they would see.' "$PROMPT_JOINED"
have "…while a sign-off and a stay's waiting hand-back open with where the subject stands" \
    'A sign-off and a stay'"'"'s waiting hand-back ask nothing, so they open on where the subject stands now' "$PROMPT_JOINED"
have "…whose body is a few plain sentences, with no headings or lists, on what the subject is to the operator, its state and why it needs them now" \
    'a few plain sentences, with no headings or lists, on what the subject is to the operator, what state it is in, and why it needs them now, as far as the opening leaves it unsaid.' "$PROMPT_JOINED"
have "the decision gives what you would do as its changes, each once, as what it is today and what it becomes" \
    'what you would do, as the changes it makes, each once: what it is today, then what it becomes.' "$PROMPT_JOINED"
have "…with what each course does for the operator and what it costs them before how it works" \
    'Each course says what it does for the operator, then what it costs them or asks of them, before how it works.' "$PROMPT_JOINED"
have "…and never as a goal, a target or a principle" \
    'A goal, a target or a principle is not a change, so say what each one changes.' "$PROMPT_JOINED"
have "…takes each point the operator raised, or each open thread, in turn" \
    'When the operator raised several points, or the sitting has several threads open, take each in turn here: the change that answers it, the answer itself, or that it stays open and why.' "$PROMPT_JOINED"
have "…and says what a yes sets going" \
    'Then say what a yes sets going, as the operator or the people the work serves would see it change.' "$PROMPT_JOINED"
have "a finding or a reason appears once, so the body does not lay out what the decision says or the decision answer again" \
    'A finding or a reason appears once, where it first helps, so the body does not lay out what the decision says, and the decision does not answer again what the opening answered.' "$PROMPT_JOINED"
have "…and the message holds about 250 words above the close-out line, a figure that wins over the parts" \
    'The minute the operator gives a hand-back holds about 250 words above the close-out line, and that figure wins when the parts ask for more' "$PROMPT_JOINED"
have "…and work the course sends or places is said to do something before what it costs or when it lands" \
    'When the course sends or places work, say what the work does before what it costs or when it lands.' "$PROMPT_JOINED"
lacks "…in place of a closing hand-back the operator acts on from its last lines" \
    'from its last several lines alone' "$PROMPT_JOINED" "the message is one brief, written once"
have "the message uses the operator's words and the names they see, and plain words for anything else" \
    'Anything else, a word of the city'"'"'s process, a name from the code or a label you made up, gives way to plain words for what it stands for' "$PROMPT_JOINED"
# Another course is offered only where the choice turns on the operator's
# judgment, leaving things as they are is one only when it has a case the
# operator has not already weighed, any course that leaves a known problem in
# place says what it breaks, and each course says what it ships and what it
# asks of them. The operator profile every sitting renders says what an option's
# cost is, so the prompt uses its terms and leaves the sentence to the profile.
have "another course is offered only when the choice turns on the operator's judgment, with the reason for any set aside" \
    'Offer another course only when the choice turns on the operator'"'"'s judgment, such as which of two costs to accept, and give the reason for any course you set aside.' "$PROMPT_JOINED"
have "…leaving things as they are is a course only with a case the operator has not already weighed, which it makes" \
    'Leaving things as they are is such a course only with a case the operator has not already weighed, which it makes.' "$PROMPT_JOINED"
have "any course that leaves a known problem in place, the recommendation included, says what it breaks and where" \
    'Any course that leaves a known problem in place, yours included, says what that problem breaks, and where.' "$PROMPT_JOINED"
have "…and each course asks only a decision and says what it ships and what it asks" \
    'Each course asks of the operator only a decision, never an agent'"'"'s work such as resolving a conflict, and says what it ships and what it asks.' "$PROMPT_JOINED"
have "…and that course is the whole decision when the operator asked for the best solution" \
    'When the operator asked for the best solution, your course is the whole decision.' "$PROMPT_JOINED"
have "…states a course that changed again whole" \
    'A course that changes during the sitting is stated whole again.' "$PROMPT_JOINED"
lacks "…in place of a rule on wording an option that accepts a known defect" \
    'An option that accepts a known defect' "$PROMPT_JOINED" \
    "leaving things as they are is an option only when it has a case of its own"
lacks "…in place of an upside and a downside" 'true downside' "$PROMPT_JOINED" \
    "an option is stated by what it ships and what it asks of the operator"
lacks "…and leaves the operator profile's sentence on an option's cost to the profile" \
    "An option's cost is" "$PROMPT_JOINED" \
    "the operator profile, which every sitting renders, states what an option's cost is"
# A ruling on an open PR lands what the PR's own review asked for on its branch
# before approval, so the hold lists the points still open, with the reads that
# show them, and says where each lands.
HOLD_JOINED="$TMP/hold-squeezed"
tr -s '[:space:]' ' ' <"$HOLD" >"$HOLD_JOINED"
have "the hold has a ruling on an open PR say where each open review point lands" \
    'On an open PR, say where each of its open review points lands.' "$HOLD_JOINED"
have "…reads the PR's conversation from the subject" \
    '`"$CONV/converse-pr-conversation.sh" "$SUBJECT"`' "$HOLD_JOINED"
have "…and reads what still holds the PR in the subject's full read" '"$GCTK" bead read "$SUBJECT" --full' "$HOLD"
have "…lands a point on the PR's branch before approval when its review asked for it, its change caused it or its purpose covers it" \
    'A point lands on the PR'"'"'s branch, before approval, when the operator'"'"'s review asked for it, when the PR'"'"'s change caused it, or when the PR'"'"'s stated purpose covers it.' "$HOLD_JOINED"
have "…counts sharing a file, a screen or a record entry as no scope" \
    'Sharing a file, a screen or a record entry with the PR does not make a point the PR'"'"'s.' "$HOLD_JOINED"
have "…and leaves a follow-up only a point outside that scope, or one the operator rules separable" \
    'A follow-up carries only a point outside that scope, or one the operator rules separable.' "$HOLD_JOINED"
# The close-out ends the sitting and offers no course, so its reason names the
# sitting's topic and that it closed without a ruling.
have "the close-out's reason names only the sitting's topic and that it closed without a ruling" \
    'so its reason names only the sitting'"'"'s topic and that it closed without a ruling, and every course stays in the decision' "$HOLD_JOINED"
have "…in the line the hold offers" 'dismiss --reason "<the sitting'"'"'s topic>: closed without a ruling"' "$HOLD"
lacks "the hold skill points at the shape and keeps no copy of its order" 'detail and evidence' \
    "$SKILLS/converse-hold/SKILL.md" "the prompt's definition is the one place a framing's order is stated"
have "the choose-formula skill reads the formulas a rig offers now" 'gc formula catalog --rig <rig>' "$CHOOSE_SKILL"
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
awk '/^\[/ { exit }
     /^description = """/ { f = 1; sub(/^description = """/, ""); if ($0 != "") print; next }
     f && /^"""/ { exit }
     f { print }' "$DESIGN_FORMULA" >"$TMP/design-description"
have "the design-convoy formula's own description says which work it fits" 'It is for a design that names work to build' "$TMP/design-description"
lacks "the design-convoy doc carries no formula choice for an agent" 'When to reach for it' "$DESIGN_DOC" \
    "which work a formula fits is its own description, which the choose-formula skill reads"
# The effort recipe pushes the effort's branch, and converse sittings, which
# push only the branch of a change the operator rules them make, load the work
# skill. So the skill and the recipe name the session that runs it, and the
# skill sends a sitting's effort to the Accept path or to that session. Read
# with whitespace squeezed, so a re-wrap keeps them.
WORK_JOINED="$TMP/work-squeezed"
tr -s '[:space:]' ' ' <"$WORK_SKILL" >"$WORK_JOINED"
EFFORT_JOINED="$TMP/effort-squeezed"
tr -s '[:space:]' ' ' <"$SKILLS/work/integration-effort.md" >"$EFFORT_JOINED"
have "the work skill names the session that runs the effort recipe" \
    'beside this file, which the mechanik runs.' "$WORK_JOINED"
have "…and the recipe names it too" 'The mechanik runs this recipe.' "$EFFORT_JOINED"
have "…and a sitting does not run it" "a converse sitting pushes only the branch of a change the operator rules it make, through Work's hand-off, so a sitting does not run it." "$WORK_JOINED"
have "…but takes a design-convoy recommendation through Accept" \
    "When the subject's recommendation is \`mol-design-convoy\`, the sign-off's \`--accept\` takes it" "$WORK_JOINED"
have "…and hands any other effort to the mechanik" 'Any other effort goes to the mechanik' "$WORK_JOINED"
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
# sub-pack, which holds none of the scripts the fragment calls. So the fragment
# calls each of them the work skill's way, and the render's calls resolve
# through the pack command to the pack's own copy. The mechanik comes from this
# pack, so its prompt calls its watch under the binding it is rendered with,
# which the seed audit renders as gc-toolkit.
DISPATCH="$REPO/template-fragments/watch-dispatched-work.template.md"
WATCH_CALL='"$(gc <binding> scripts-dir)/gc-bd-watch.sh"'
KEEPER_RENDER="$REPO/generated/seed-audit/agents/keeper.render.md"
MECHANIK_RENDER="$REPO/generated/seed-audit/agents/mechanik.render.md"
SEND='GCTK_SCRIPTS_DIR="$(gc <binding> scripts-dir)" "$GCTK" bead send <bead> --to <rig>/<pool> --on <formula> --reason "<why it goes there>"'
have "the dispatch fragment gives the work skill's send to a pool or a named agent" "$SEND" "$DISPATCH"
have "…the send the work skill gives" "$SEND" "$WORK_SKILL"
have "…and runs its watch through the pack command" "command: '$WATCH_CALL <bead>'" "$DISPATCH"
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
WAIT_CALL='GCTK_SCRIPTS_DIR="$(gc <binding> scripts-dir)" "$GCTK" bead wait <bead> --for <blocker> --then start'
have "the dispatch fragment makes a blocked follow-up wait through gctk's verb" "$WAIT_CALL" "$DISPATCH"
have "…and keeper's render gives that wait" "$WAIT_CALL" "$KEEPER_RENDER"
have "…with GCTK set by the gctk-bin block" 'GCTK="${GCTK_BIN:-${GC_CITY_PATH:-}/.gc/services/gctk/bin/gctk}"' "$KEEPER_RENDER"
lacks "…and names no script for it" 'deferred-dispatch.sh' "$KEEPER_RENDER" "the wait is gctk bead wait, and no script of the pack writes it"
have "…and the watch" "command: '$WATCH_CALL <bead>'" "$KEEPER_RENDER"
named_only_via "$KEEPER_RENDER" gc-bd-watch.sh
MECHANIK_WATCH_CALL='"$(gc gc-toolkit scripts-dir)/gc-bd-watch.sh"'
have "the mechanik's render gives the watch as a call through the pack command" "command: '$MECHANIK_WATCH_CALL <bead>'" "$MECHANIK_RENDER"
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
# The origin guard stays the hard stop, so a run that never loads the skill is
# still stopped, and the guard's refusal names the skill. The finding is filed
# whole in one create, already deferred and labelled, so no reader of
# ready work ever offers it, and nothing in the skill drafts a send or asks the
# operator anything. A create whose reply was lost may still have filed the
# finding, so the skill looks again in the stores themselves, which the
# supervisor's cache can lag, before it files a second.
EXTERNAL="$SKILLS/external-issue/SKILL.md"
OUTBOUND="$REPO/docs/outbound-sends.md"
ext_desc=$(frontmatter "$EXTERNAL" description)
[ "$(frontmatter "$EXTERNAL" name)" = external-issue ] && ok "external-issue: name equals its directory" \
    || bad "external-issue: name equals its directory"
[ -n "$(frontmatter "$EXTERNAL" compatibility)" ] && ok "external-issue: declares its compatibility" \
    || bad "external-issue: declares its compatibility"
case "$ext_desc" in
    *"bug, gap or vulnerability in software this rig does not own"*"gh write to such a repository was refused"*)
        ok "external-issue: the description names both occasions" ;;
    *) bad "external-issue: the description names both occasions" "$ext_desc" ;;
esac
for f in "$REPO/template-fragments/polecat-doctrine.template.md" "$REPO/agents/polecat/prompt.template.md" "$REPO/agents/polecat-codex/prompt.template.md"; do
    lacks "$(basename "$f"): leaves a problem in someone else's software to the skill" 'upstream-finding' "$f" \
        "this runs on every polecat turn and applies rarely, so it lives in the skill"
done
have "the outbound-sends doc links the skill" '../skills/external-issue/SKILL.md' "$OUTBOUND"
fences=$(grep -c '^ *```' "$OUTBOUND")
[ "$fences" = 0 ] && ok "the outbound-sends doc holds no command block: each command an agent runs lives in the skill" \
    || bad "the outbound-sends doc holds no command block: each command an agent runs lives in the skill" "$fences fence lines"
for probe in 'gc beads list --label upstream-finding' '--status deferred' '-l upstream-finding' \
    '--deps "discovered-from:' 'isSecurityPolicyEnabled securityPolicyUrl' \
    '/private-vulnerability-reporting'; do
    have "the skill gives the command: $probe" "$probe" "$EXTERNAL"
done
have "the skill looks for the finding in the stores themselves before it files again" \
    'GC_NO_API=1 gc beads list --label upstream-finding' "$EXTERNAL"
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
have "the stay example's rework form adds --rework" \
    '# --rework when the work is the PR'"'"'s rework, and the other flags as gc-toolkit.converse-settle'"'"'s sign-off takes them' "$STAY"
have "…and its accept form --accept" \
    '# --accept when the ruling takes the subject'"'"'s recommendation' "$STAY"
have "…and converse-settle's sign-off, whose other flags it takes, picks the PR a rework acts on with --pr-anchor" \
    '# --pr-anchor <bead> names the PR --rework or --retire acts on, when it reaches more than one' "$SETTLE"
have "the stay's call names no wait of the subject's, which the send made" \
    'The call names no wait of the subject'"'"'s. The subject waits on work you sent from its send' "$TMP/stay-squeezed"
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
have "the stay's fallback claims the conversation back before it holds" \
    'gc bd update "$CONVERSATION" --if-assignee "$GC_ALIAS" --if-status open --status in_progress' "$STAY"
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
have "the hold records its line in one write guarded on the entry's claim" \
    'gc bd update "$CONVERSATION" --if-assignee "$GC_ALIAS" --if-status in_progress --append-notes "holding: $NEED"' "$HOLD"
have "…and says that no closing line means nothing is held" \
    'No closing line means the write did not land, so nothing is held.' "$TMP/hold-stay"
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
have "the action table sends a sitting iterating on a document to its skill" '**Iterate on a document**' "$PROMPT"
have "…by name" '`gc-toolkit.converse-iterate-document` |' "$PROMPT"
have "the ruling line names the block the worker starts from" 'to the scaffold in the notes of <bead>, the block headed ## Current state (<date>)' "$ITERATE"
tr -s '[:space:]' ' ' <"$ITERATE" >"$TMP/iterate-squeezed"
have "…and the sign-off files the rework" 'the block headed ## Current state (<date>)" \ --rework ```' "$TMP/iterate-squeezed"
have "a self-review that starts fresh finds the block through the worker's notes" "so your work bead's notes name this block" "$ITERATE"
have "a block on another bead leaves the next sitting its name" "name that bead in the subject's record" "$ITERATE"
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
echo "── a sitting answers for the work it sends ──"
# The work a sitting sends is its own to get right. It reasons through what the
# operator says, reads their go as trust in the course, puts first in the
# decision what they would most want to stop, and sends once they have decided.
tr -s '[:space:]' ' ' <"$SETTLE" >"$TMP/settle-order"
tr -s '[:space:]' ' ' <"$CONTINUE" >"$TMP/continue-order"
tr -s '[:space:]' ' ' <"$PROMPT" >"$TMP/prompt-order"
have "the settle skill makes the work a sitting sends its own to get right" \
    'The work you send is yours to get right.' "$TMP/settle-order"
have "…takes what the operator says as direction to reason through, point by point" \
    'What the operator says is direction to reason through: take each point up in the course or say why not.' "$TMP/settle-order"
have "…holds a remark to be neither an order to the letter nor a decision of theirs" \
    'A remark is not an order to carry out to the letter, and it is not a decision they made.' "$TMP/settle-order"
have "…reads their go, given at the big picture, as trust in the course" \
    'The operator usually engages and reviews at the big picture, unless they call out a specific item, and their go means they trust the course.' "$TMP/settle-order"
have "…puts first in the decision, each as its concrete result, what they would most want to stop" \
    'So put first in the hand-back'"'"'s decision, each as its concrete result in a short line, what they would most want to stop: anything the course removes, any change of scope, and anything it asks of another rig.' "$TMP/settle-order"
have "…and sends the work once they have decided" \
    'Send the work once they have decided, not while they are still thinking it through.' "$TMP/settle-order"
have "the continue skill writes a turn's work order the settle skill's way, before anything files it" \
    'Write the order of work or a rework that a turn'"'"'s ruling sends as `gc-toolkit.converse-settle` gives it (Send the work), before you or the answer files it.' "$TMP/continue-order"
have "the prompt makes the work a sitting sends its own to get right, with what the operator would most want to stop first" \
    'What the operator says is direction to reason through, and their go means they trust the course, so the work you send is yours to get right. They usually engage at the big picture, so put first in the decision what they would most want to stop: anything the course removes, any change of scope and anything it asks of another rig (`gc-toolkit.converse-settle`).' "$TMP/prompt-order"
echo "── a sitting writes the order of the work it sends in its own voice ──"
# The order, a task's description or a rework's brief, is one statement in the
# sitting's own voice that carries each point the operator raised. A rework's
# ruling line reaches the rework as the operator's ruling, so it names the brief
# or states their decision, and nothing they did not decide.
have "the order is written in the sitting's own voice, with each point the operator raised carried into it" \
    'Write the order in your own voice, on the `gc-toolkit.work` skill'"'"'s filing template (File new work), with each point the operator raised carried into it.' "$TMP/settle-order"
have "…quoting their words where they carry the point, and never the sitting's reading as their ruling" \
    'Quote their words where their words carry the point, and never write your reading as their ruling.' "$TMP/settle-order"
have "…in a task's description, in this rig's store or another's, and in a rework's brief" \
    'The order is the description of a task you file, in this rig'"'"'s store or another'"'"'s, or the brief of a rework the sign-off files' "$TMP/settle-order"
have "a rework's ruling line names a brief or states the operator's decision as Record does, and nothing they did not decide" \
    'which the sign-off hands the rework as the operator'"'"'s ruling (`--rework`, below). So the line names a brief, or states their decision as Record, above, does: what was decided, why, and the question or recommendation it answered, and nothing they did not decide.' "$TMP/settle-order"
have "…and names the brief written on the PR's anchor" \
    '--ruling "Rework PR #<number> to the brief in the notes of <anchor>, the block headed ## Rework brief (<the time the write printed>)"' "$SETTLE"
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
echo "── a sitting makes a change the operator rules it make through Work's writers ──"
# A sitting's change is held on its conversation and goes through the writers a
# polecat's work goes through, under --held-by, so the step table loads the edit
# skill by name and the skill calls both writers that way.
EDIT="$REPO/skills/converse-edit/SKILL.md"
have "the action table sends a sitting the operator rules make a change to its skill" '**Make a change with the operator**' "$PROMPT"
have "…by name" '`gc-toolkit.converse-edit` |' "$PROMPT"
have "the edit skill holds the change on the conversation" 'gc bd dep add "$CHANGE" "$CONVERSATION" --type=blocks' "$EDIT"
have "…cuts its tree through Work's setup under --held-by" '"$CONV/work-setup.sh" --bead "$CHANGE" --held-by "$CONVERSATION"' "$EDIT"
have "…and hands it off through Work's hand-off under --held-by" '"$CONV/work-submit.sh" --bead "$CHANGE" --held-by "$CONVERSATION"' "$EDIT"
have "…and reads the polecat class's standards before the first edit" 'template-fragments/work-quality-polecats.template.md' "$EDIT"
have "…holds an open PR's branch through its conversation's edge on the PR's bead" 'gc bd dep add "$PR" "$CONVERSATION" --type=blocks' "$EDIT"
have "…proves it holds the PR before the first edit" '"$GCTK" pr push "$PR" --held-by "$CONVERSATION" --check' "$EDIT"
have "…pushes it through gctk with the pack's pusher, from the tree" '( cd "$TREE" && GCTK_SCRIPTS_DIR="$CONV" "$GCTK" pr push "$PR" --held-by "$CONVERSATION" )' "$EDIT"
have "…and answers the PR it edited with --no-rework at the sign-off" '`--no-rework`, since its branch carries what the ruling asked for' "$EDIT"
have "…shows the operator a copy of a UI change at an address of its own" 'GCTK_SCRIPTS_DIR="$CONV" "$GC_CITY_PATH/.gc/services/gctk/bin/gctk" rig serve --command "$SERVE"' "$EDIT"
have "…with the city's publisher" '--publish-command "$(var ui_publish_command)" --address-pattern "$(var ui_address_pattern)"' "$EDIT"
have "…and stops the copy" '( cd "$TREE" && "$GC_CITY_PATH/.gc/services/gctk/bin/gctk" rig serve --stop )' "$EDIT"
echo "── a sitting's copy of a UI runs the command the rig declares ──"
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
# A capture of a rig's own app takes the same command the copy runs: the
# demo:capture skill reads it for a rig, and its Demo a PR and the demo check
# pass it to the capture as --serve.
DEMO_SKILL="$REPO/skills/demo-capture/SKILL.md"
DEMO_CHECK="$REPO/skills/review-demo/SKILL.md"
START_READ='SERVE=$(gc formula show mol-rig-demo --rig <rig> --json | jq -r '"'"'[.vars[]? | select(.name == "ui_serve_command")][0].rig_default // empty'"'"')'
have "the demo:capture skill reads a rig's start command, its ui_serve_command" "$START_READ" "$DEMO_SKILL"
have "…and its Demo a PR captures a page script with it" 'rig-demo-capture.sh" --script <script.md> --output <clip.mp4> --serve "$SERVE" --cwd .' "$DEMO_SKILL"
have "the demo check's capture reads the same command, for the review's rig" 'SERVE=$(gc formula show mol-rig-demo --rig "${GC_RIG:-}" --json | jq -r '"'"'[.vars[]? | select(.name == "ui_serve_command")][0].rig_default // empty'"'"')' "$DEMO_CHECK"
have "…and serves it from the reviewed worktree" 'Give it as `--serve "$SERVE" --cwd <worktree>`.' "$DEMO_CHECK"
# A terminal script the drafter writes runs on three paths, mol-rig-demo, the
# demo check and Demo a PR. Each starts its shell at the worktree's root, which
# mol-rig-demo-capture-arm.test.sh runs for mol-rig-demo, so the draft changes
# into the directory its guide names in its first step.
have "the drafter's terminal script changes into the directory its guide names, in its first step" \
    'changes into it before its other actions, as `run cd <dir>`,' "$REPO/skills/gc-demo-script/SKILL.md"
have "…which Demo a PR captures from the worktree's root" 'A terminal script takes `--cwd .` alone,' "$DEMO_SKILL"
have "…and so does the demo check" '`--cwd <worktree>`, the root its shell starts in on every demo path.' "$DEMO_CHECK"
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
DP_POINTER="settle the subject's dispatch path, as \`gc-toolkit.converse-settle\` gives it"
fenced_block "$SETTLE" "$DP_WITHDRAW_MARK" >"$TMP/dp-settle"
fenced_block "$CONTINUE" "$DP_WITHDRAW_MARK" >"$TMP/dp-continue"
if [ -s "$TMP/dp-settle" ] && [ ! -s "$TMP/dp-continue" ]; then
    ok "the settle skill holds the dispatch path's withdrawal, and the continue skill keeps no copy"
else
    bad "the settle skill holds the dispatch path's withdrawal, and the continue skill keeps no copy" \
        "settle: $(wc -l <"$TMP/dp-settle") lines, continue: $(wc -l <"$TMP/dp-continue") lines"
fi
withdraw_at=$(grep -nF "$DP_POINTER" "$CONTINUE" | head -1 | cut -d: -f1)
answer_at=$(grep -nF 'converse-signoff.sh" --conversation "$CONVERSATION" --answer <gate>' "$CONTINUE" | head -1 | cut -d: -f1)
if [ -n "$withdraw_at" ] && [ -n "$answer_at" ] && [ "$withdraw_at" -lt "$answer_at" ]; then
    ok "…and withdraws the path before its --answer call"
else
    bad "…and withdraws the path before its --answer call" "withdrawal at line ${withdraw_at:-none}, answer at line ${answer_at:-none}"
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
echo "── a review of an epic gates what waits on its ruling, records it, and closes through the close gate ──"
# A sitting that reviews an epic is sent to its skill by name, and the prompt
# sends the closes its ruling makes to that skill, none forced, apart from the
# disposition writer it gives other subjects. The skill holds each landed
# Delivery's close, and only the work that waits on the ruling, with a human
# gate. The evaluation's checklist, whose reads the review makes, reads every
# epic not yet closed for the ground it owns, in a read that lists the epic
# itself, so an empty one is no answer. The skill records
# the review under its dated heading, then the contract the ruling sets and the
# ruling, with the gates it clears as its evidence, in one write whatever the
# ruling. It answers the landed Deliveries' gates before any close, and leaves
# the gates on waiting work to the sign-off, because an answer sends that work
# on and the work must start on what the ruling wrote. A close stands down
# waiting work it retires, which disarms it before the answer, and disarms and
# releases waiting work it closes as re-homed before answering its gate, because
# the disposition writer refuses a bead a gate holds. Each bead closes
# through the close gate, never forced, because bd refuses a close over an open
# child or a live blocker. The sign-off records the PR a retirement acts on
# under the words of its ruling, so each gate on a PR's anchor is answered under
# that PR's own ruling, and the final sign-off reaches none of those PRs. A
# subject that is itself a PR's anchor is reached by every call, so each call
# under the review's own ruling gives that PR's answer, the same each time, and
# its gate waits for the sign-off unless a close retires the PR, whose bead must
# close before the beads above it can. A re-home into another store names the
# new bead on each of those calls, so it is filed before the first. A call under
# another PR's ruling leaves the subject's PR standing. A park's gate can hold
# other beads, so a release closes it only once nothing else waits on it, and
# never closes a blocker that is not a park's own gate.
have "the action table sends a sitting that reviews an epic to its skill" '**Review an epic**' "$PROMPT"
have "…by name" '`gc-toolkit.converse-epic-review` |' "$PROMPT"
have "the prompt sends a review's closes to its skill, none of them forced" \
    'A review of an epic makes its own closes, none of them forced, through the `gc-toolkit.converse-epic-review` skill.' "$PROMPT_JOINED"
tr -s '[:space:]' ' ' <"$SETTLE" >"$TMP/settle-squeezed"
have "…and an epic ruled close is the disposition writer's exception, which that skill closes" \
    'An epic ruled close is the `gc-toolkit.converse-epic-review` skill'"'"'s to close.' "$TMP/settle-squeezed"
EPIC_REVIEW_JOINED="$TMP/epic-review-squeezed"
tr -s '[:space:]' ' ' <"$EPIC_REVIEW" >"$EPIC_REVIEW_JOINED"
have "the hold gates each landed Delivery's close" \
    'file the gate on each landed Delivery, with that Delivery as the bead that must wait' "$EPIC_REVIEW_JOINED"
have "…and never the epic, whose gate would hold its unstarted work" \
    'Gate no other part of the epic, and never the epic itself' "$EPIC_REVIEW_JOINED"
have "the ruling's evidence is the gates it clears, read off the conversation" \
    'select(.type == "replies-to")' "$EPIC_REVIEW"
have "…and is unset when it clears none" '--unset-metadata epic_ruling_evidence' "$EPIC_REVIEW"
have "the gates are answered before any close, through the sign-off's writer" \
    'converse-signoff.sh" --conversation "$CONVERSATION" --answer <gate>' "$EPIC_REVIEW"
EPIC_EVAL_JOINED="$TMP/epic-eval-squeezed"
tr -s '[:space:]' ' ' <"$EPIC_EVAL" >"$EPIC_EVAL_JOINED"
have "the checklist's boundary read takes every epic not yet closed, whatever its status" \
    'gc bd list -t epic --status open,in_progress,blocked,deferred,hooked,pinned --limit 0 --json' "$EPIC_EVAL"
lacks "…never the open status alone" '-t epic --status open --' "$EPIC_EVAL" \
    "an epic in progress, blocked or deferred still owns its ground, and a read of the open status leaves it out"
have "…and a read that does not list the epic under review has not answered" \
    'The list always includes this epic, so a run without it has not answered' "$EPIC_EVAL_JOINED"
fenced_block "$EPIC_REVIEW" 'epic_ruling=<continue|shift|close>' >"$CH/ruling-write"
if grep -qF -- '--set-metadata epic_hypothesis=' "$CH/ruling-write" \
    && grep -qF -- '--set-metadata epic_boundaries=' "$CH/ruling-write"; then
    ok "every ruling records the contract it sets in the write that records the ruling"
else
    bad "every ruling records the contract it sets in the write that records the ruling" "the ruling's write: $(head -c 400 "$CH/ruling-write")"
fi
review_contract_at=$(grep -nF -- '--set-metadata epic_boundaries=' "$EPIC_REVIEW" | head -1 | cut -d: -f1)
review_answer_at=$(grep -nF -- 'converse-signoff.sh" --conversation "$CONVERSATION" --answer <gate>' "$EPIC_REVIEW" | head -1 | cut -d: -f1)
if [ -n "$review_contract_at" ] && [ -n "$review_answer_at" ] && [ "$review_contract_at" -lt "$review_answer_at" ]; then
    ok "…before the gates are answered"
else
    bad "…before the gates are answered" "the contract's write at line ${review_contract_at:-none}, the first answer at line ${review_answer_at:-none}"
fi
have "the answers before the closes are the landed Deliveries' gates" \
    '# --answer <gate> once for each gate on a landed Delivery' "$EPIC_REVIEW"
have "…and a gate on waiting work is the sign-off's, once every write has landed" \
    'A gate on work that waits for a judgment takes no call here, because its answer sends that work on. The sign-off answers it once every write below has landed' "$EPIC_REVIEW_JOINED"
have "a close stands down waiting work it retires, which disarms it before the answer" \
    '"$CONV/stand-down.sh" <bead> --key <situation-key> --ruling "<the ruling, one sentence>" --successor "$CONVERSATION"' "$EPIC_REVIEW"
have "…and releases waiting work it re-homes into another store, a release that disarms it first, before its gate is answered" \
    'GCTK_SCRIPTS_DIR="$CONV" "$GCTK" bead takeaway <bead> "<the ruling, one sentence>" --release --no-wait' "$EPIC_REVIEW"
have "…then answers that gate on its own call and runs the writer last" \
    'then answer its gate on a call of its own, as write 2 answers one, and run the writer last' "$EPIC_REVIEW_JOINED"
have "each gate on a PR's anchor is answered on a call of its own, under that PR's own ruling" \
    "Each gate on a PR's anchor is answered on a call of its own, under that PR's own ruling: the review's ruling and what it does to that PR, naming the PR." "$EPIC_REVIEW_JOINED"
have "…a retirement's ruling names its PR, and --pr-anchor names it as the target" \
    '--ruling "<the ruling, one line>; it retires PR #<number> (<its anchor>)" --pr-anchor <its anchor>' "$EPIC_REVIEW"
have "…and so does the ruling of a PR left standing" \
    '--ruling "<the ruling, one line>; PR #<number> (<its anchor>) stands" --no-rework' "$EPIC_REVIEW"
have "…so the final sign-off reaches none of those PRs and takes no PR answer" \
    'the sign-off reaches none of those PRs and takes none of `--rework`, `--no-rework` or `--retire`' "$EPIC_REVIEW_JOINED"
lacks "…and gives none of the PR answers again" 'that answer took' "$EPIC_REVIEW_JOINED" \
    "a sign-off under the review's ruling would answer a gate still open under that ruling, and two retirements under one ruling share one record"
have "a subject that is a PR's anchor is the exception, because the writer reaches it on every call" \
    "A subject that is itself a PR's anchor is the exception, because every call reaches it." "$EPIC_REVIEW_JOINED"
have "…so each call under the review's own ruling gives that PR's answer, write 2's answer to the Deliveries' gates among them" \
    "Each call under the review's own ruling gives that PR's answer, as the settle step gives it, and those are write 2's answer to the Deliveries' gates, write 5's to a re-homed bead's gate, and the sign-off." "$EPIC_REVIEW_JOINED"
have "…which write 2's call gives beside the Deliveries' gates" \
    "# and, when the subject is a PR's anchor, that PR's answer (the section above)" "$EPIC_REVIEW"
have "…keeping its outcome to 95 characters when it leaves that PR standing, since the writer adds that it still needs an Approve" \
    "at most 140 characters, or 95 when it leaves the subject's PR standing>\"" "$EPIC_REVIEW"
have "…the same ruling and answer each time, which the first call carries out and the later ones find done" \
    'Each gives the same ruling, word for word, and the same answer, so the first carries out a rework or a retirement, and the calls after it find it done.' "$EPIC_REVIEW_JOINED"
have "…with the subject's gate left to the sign-off, unless a close retires the PR, when write 5 answers it before the closes" \
    "The subject's gate takes no call of its own, and the sign-off answers it, unless a close retires the PR. Then write 5 answers that gate on a call of its own, as write 2 answers one" "$EPIC_REVIEW_JOINED"
have "…and a re-home into another rig's store files the new bead before the first of those calls, each of which names it as the successor" \
    "When that answer re-homes the PR into another rig's store, each call names the new bead as its successor, so file that bead there first, as write 5 files one." "$EPIC_REVIEW_JOINED"
have "…while a call under another PR's ruling leaves the subject's PR standing, and what it prints about that PR is not passed on" \
    "A call under another PR's ruling leaves it standing, and what that call prints about the subject's PR is no answer for it, so pass on only its lines about the PR it names." "$EPIC_REVIEW_JOINED"
have "…so a retirement on its own call keeps its outcome to 95 characters too when it leaves the subject's PR standing" \
    "--retire <kind> --outcome \"<where the epic stands now, at most 140 characters, or 95 when it leaves the subject's PR standing>\"" "$EPIC_REVIEW"
have "every close runs through the close gate" \
    '"$CONV/finalize-gate.sh" check <bead> && gc bd close <bead> --reason' "$EPIC_REVIEW"
lacks "…and none is forced" '--force' "$EPIC_REVIEW" \
    "bd refuses a close over an open child or a live blocker, and the review settles what holds the bead instead"
have "the next Delivery is filed after the epic's open Deliveries are listed" \
    'select(.issue_type == "epic" and .status != "closed")' "$EPIC_REVIEW"
have "what sits under a bead is read off its parent-child edges, as bd's close reads it" \
    'gc bd dep list <bead> --direction=up -t parent-child --json' "$EPIC_REVIEW"
lacks "…never off bd's parent filter, which also returns a bead moved out from under it" 'gc bd list --parent' "$EPIC_REVIEW" \
    "a bead whose parent edge was removed still lists under the parent its id names, so a close would wait on work that has left"
lacks "…in the checklist's reads of the work too" 'gc bd list --parent' "$EPIC_EVAL" \
    "a bead whose parent edge was removed still lists under the parent its id names, so the evaluation would count work that has left"
have "…as an epic under the epic, opening with its aim" \
    'gc bd create "Delivery: <what it lands>" -t epic --parent "$EPIC"' "$EPIC_REVIEW"
have "the next priority uses the steering move" '"$CONV/queue-priority.sh" move "$EPIC" <P0-P4>' "$EPIC_REVIEW"
have "…and so does the park" '"$GCTK" bead park "$EPIC"' "$EPIC_REVIEW"
have "an unpark releases the epic by write 3's release step" \
    "A ruling that unparks the epic releases it from its park instead, by write 3's release step with \`\"\$EPIC\"\` as the bead." "$EPIC_REVIEW_JOINED"
have "…which takes only the epic's edge off a gate another bead waits on" 'gc bd dep remove "$EPIC" <park>' "$EPIC_REVIEW"
have "the release lists what else waits on the park, and says so when nothing does" \
    'if length == 0 then "nothing else waits on it" else .[] end' "$EPIC_REVIEW"
have "…and never closes a blocker that is not a park's own gate" \
    "A blocker that is not a park's own gate never closes here" "$EPIC_REVIEW_JOINED"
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
grep -E '^\| \*\*' "$PROMPT" | grep -oE '`gc-toolkit\.converse-[a-z-]+`' | tr -d '`' | sed 's/^gc-toolkit\.//' | sort -u >"$TMP/by-name"
[ -s "$TMP/by-name" ] && ok "the action table names the skills it loads by name ($(tr '\n' ' ' <"$TMP/by-name"))" \
    || bad "the action table names the skills it loads by name" "no \`gc-toolkit.converse-…\` names in $PROMPT"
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
