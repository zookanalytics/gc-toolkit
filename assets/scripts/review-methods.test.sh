#!/usr/bin/env bash
# review-methods.test.sh — a check's method is the skill named from the check,
# held by iterating the pack's index rather than by any list of checks.
#
#   - Every row of the pack's review-checks.toml has skills/review-<check>/,
#     whose SKILL.md is named review-<check> and has a `## The verdict` section,
#     and every skills/review-* directory has a row, but review-ruling and
#     review-look, which the index declares no check for.
#   - Every skill a check's skill says to load is one the pack ships.
#   - The correctness method resolves no pack file by path, and its
#     references/ directory holds relative links to exactly the work-quality
#     fragments and the exemplar corpus in template-fragments/.
#   - A rig index that adds a check with no skill resolves it to its purpose
#     through --check, and a token no index declares resolves to nothing, which
#     are the two no-skill cases a review run's lane sends a reviewer to.
#   - The arch skill makes no document a precondition of approval and files no
#     follow-up of its own, and the token it gives an aggravated pattern's bead
#     tells two patterns from one file apart, while its listing finds both. The
#     pack's arch skill carries none of gc-toolkit's divergence lens.
#   - Every step of the review run that an agent claims, the loop's children and
#     the lane, carries the rule that what it fetches is untrusted data, as one
#     marked region with the same text in each.
#   - No review formula or review skill forbids subagents.
#   - The correctness method carries no shell block and reads no record
#     itself, because the review run gathers what it reads.
#   - The correctness method grows past METHOD_WORD_BUDGET words only in a
#     change that raises it.
#   - The demo method assumes no fixture data of its own for a message's run.
#   - The pm method's section on a rig with no product goals carries no filing
#     of the round's, the method names no foundation doc only this repo keeps,
#     and its words fit a person who is neither asked nor answers.
#   - Each gctk call in the fresh look's step, its read, its record and its
#     post, names the scripts directory of the binding the look is poured with,
#     since gctk runs human-gate.sh and pr-post.sh from the directory
#     GCTK_SCRIPTS_DIR names and a look's session names none. Each call runs as
#     the step writes it, from an environment with no scripts directory.
#
# Hermetic: reads this checkout and a scratch git repository; no gc, store or
# network.
set -u

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-review-methods-test.XXXXXX")" || exit 1
TMP="$(cd "$TMP" && pwd -P)"
trap 'rm -rf "$TMP"' EXIT

# The correctness method's size, rounded up, so the suite notices when the
# method grows.
METHOD_WORD_BUDGET=3600

# shellcheck source=test-harness.sh
. "$HERE/test-harness.sh"   # its assertions only
PASS=0; FAIL=0

# The check index, read through gctk built from this checkout, with this
# checkout's index as the pack's.
( cd "$ROOT/services/gctk" && go build -buildvcs=false -o "$TMP/gctk" ./cmd/gctk ) >"$TMP/gctk-build.log" 2>&1 \
  || { echo "gctk did not build: $(tail -3 "$TMP/gctk-build.log")" >&2; exit 1; }
checks() { GCTK_SCRIPTS_DIR="$ROOT/assets/scripts" "$TMP/gctk" review checks "$@"; }
INDEX="$ROOT/review-checks.toml"
NAMES=$(checks --file "$INDEX" 2>/dev/null | cut -f1)
[ -n "$NAMES" ] && ok "the pack's index declares checks ($(printf '%s' "$NAMES" | paste -sd' ' -))" \
  || bad "the pack's index declares checks" "none read"

echo "# every declared check has its skill, and every review skill a row"
while IFS= read -r c; do
  [ -n "$c" ] || continue
  f="$ROOT/skills/review-$c/SKILL.md"
  if [ ! -r "$f" ]; then bad "$c: skills/review-$c/SKILL.md ships"; continue; fi
  ok "$c: skills/review-$c/SKILL.md ships"
  eq "$(sed -n 's/^name: //p' "$f" | head -1)" "review-$c" "$c: its skill is named review-$c"
  awk '/^## The verdict$/ {f = 1; next} f && /^## / {exit} f' "$f" > "$TMP/verdict.$c"
  [ -s "$TMP/verdict.$c" ] && ok "$c: its skill has a verdict section" || bad "$c: its skill has a verdict section"
  for s in $(grep -oE 'gc-toolkit\.[a-z][a-z0-9-]*' "$f" | sed 's/^gc-toolkit\.//' | sort -u); do
    [ -r "$ROOT/skills/$s/SKILL.md" ] && ok "$c: the skill it says to load, gc-toolkit.$s, ships" \
      || bad "$c: the skill it says to load, gc-toolkit.$s, ships"
  done
done <<< "$NAMES"
# review-ruling and review-look are the review skills that are no check's
# method: the bar the review run's rule-and-repair step applies, and the method
# of its fresh look, each loaded by name by the step that applies it.
for d in "$ROOT"/skills/review-*/; do
  c=$(basename "$d"); c=${c#review-}
  if [ "$c" = ruling ]; then
    grep -qxF -- ruling <<< "$NAMES" && bad "ruling is no check, so the pack's index declares none" \
      || ok "ruling is no check, so the pack's index declares none"
    continue
  fi
  if [ "$c" = look ]; then
    grep -qxF -- look <<< "$NAMES" && bad "look is no check, so the pack's index declares none" \
      || ok "look is no check, so the pack's index declares none"
    continue
  fi
  grep -qxF -- "$c" <<< "$NAMES" && ok "skills/review-$c has a row in the pack's index" \
    || bad "skills/review-$c has a row in the pack's index"
done
grep -l 'specialist-stance' "$ROOT"/skills/review-*/SKILL.md | xargs -n1 dirname | xargs -n1 basename | sort > "$TMP/stance-holders"
[ -s "$TMP/stance-holders" ] && ok "the specialist checks load the stance ($(paste -sd' ' - < "$TMP/stance-holders"))" \
  || bad "no check's skill loads the specialist stance"

echo "# the correctness method reads its standards from its own skill directory"
METHOD="$ROOT/skills/review-correctness/SKILL.md"
if grep -qE 'GC_PACK_DIR|GC_RIG_ROOT|template-fragments/' "$METHOD"; then bad "the method resolves no pack file by path"
else ok "the method resolves no pack file by path"; fi
# A skill reaches a reviewer as a link to its directory, so a relative link in
# references/ resolves wherever the pack is installed. A new class fragment
# fails here until it has its link.
REFS="$(dirname "$METHOD")/references"
for frag in "$ROOT"/template-fragments/work-quality-*.template.md "$ROOT/template-fragments/learning-exemplars.template.md"; do
  b=$(basename "$frag")
  if [ -L "$REFS/$b" ] && [ "$REFS/$b" -ef "$frag" ]; then
    case "$(readlink "$REFS/$b")" in
      /*) bad "references/$b links template-fragments/$b by an absolute path" ;;
      *) ok "references/$b is a relative link to template-fragments/$b" ;;
    esac
  else
    bad "references/$b is not a link to template-fragments/$b"
  fi
done
for l in "$REFS"/*; do
  b=$(basename "$l")
  case "$b" in work-quality-*.template.md|learning-exemplars.template.md) ;; *) b="" ;; esac
  [ -n "$b" ] && [ "$l" -ef "$ROOT/template-fragments/$b" ] \
    && ok "references/$(basename "$l") is a fragment the method reads" \
    || bad "references/$(basename "$l") is not a fragment the method reads"
done

echo "# the two no-skill cases: a rig's own check resolves to its purpose, an undeclared one to nothing"
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t
unset GC_REVIEW_CHECKS_INDEX GC_RIG_ROOT 2>/dev/null || true
RIG="$TMP/rig"; git init -q "$RIG"
printf '[checks.ux]\npurpose = "Does the change keep the flows a person uses intact?"\n' > "$RIG/review-checks.toml"
git -C "$RIG" add review-checks.toml; git -C "$RIG" commit -q -m "a check of the rig's own"
AT=$(git -C "$RIG" rev-parse HEAD)
[ -d "$ROOT/skills/review-ux" ] && bad "the fixture's check has no pack skill" || ok "the fixture's check has no pack skill"
ROW=$(cd "$RIG" && checks --check ux --at "$AT" 2>/dev/null); rc=$?
eq "$rc" "0" "--check of the rig's own check succeeds at its commit"
eq "$(printf '%s' "$ROW" | cut -f2)" "Does the change keep the flows a person uses intact?" "…and prints the purpose the reviewer judges against"
ERR=$(cd "$RIG" && checks --check nonesuch --at "$AT" 2>&1 >/dev/null); rc=$?
eq "$rc" "1" "--check of a token no index declares exits 1"
case "$ERR" in *"does not declare check 'nonesuch'"*) ok "…saying no index declares it, the case the lane approves with needs_you" ;;
  *) bad "…saying no index declares it" "got '$ERR'" ;; esac
ERR=$(cd "$RIG" && checks --check ux --at 0000000000000000000000000000000000000000 2>&1 >/dev/null); rc=$?
eq "$rc" "1" "--check at a commit nothing can read exits 1 too"
case "$ERR" in *"does not declare"*) bad "…but never as a check declared nowhere" "got '$ERR'" ;;
  *) ok "…but never as a check declared nowhere, which nothing approves on" ;; esac

echo "# the arch skill holds no change for a missing document, and names each aggravated pattern's bead apart"
# flat <file>: the file's prose on one line, so a phrase may wrap.
flat() { tr '\n' ' ' < "$1" | tr -s ' '; }
notF() { if contains "$(flat "$1")" "$2"; then bad "$3" "unexpected: $2"; else ok "$3"; fi; }
ARCH_SKILL="$ROOT/skills/review-arch/SKILL.md"
notF "$ARCH_SKILL" 'A `docs/architecture.md` at the reviewed commit is a precondition of approval' "…and makes no document a precondition of approval"
notF "$ARCH_SKILL" 'a passable account' "…asks no change for an account of the architecture it covers"
notF "$ARCH_SKILL" '`docs/architecture.md: incomplete`' "…and files no follow-up for the rest of a document a change adds"
# An aggravated pattern's token and listing, read from the skill and built for
# two patterns whose first instance is one file, one name beginning the other.
# A filing titles its bead "<what is wrong> (<token>)", and the probes and the
# listing take each bead whose title holds the text in any case, as bd's
# --title-contains does.
P_PATH="<the path of the pattern's first instance>"; P_NAME="<the pattern's name>"
FORM=$(flat "$ARCH_SKILL" | grep -o "\`$P_PATH: aggravated[^\`]*\`" | head -n 1 | tr -d '`')
LISTED=$(flat "$ARCH_SKILL" | grep -o -- "--title-contains \"$P_PATH: aggravated[^\"]*\"" | head -n 1 | cut -d'"' -f2)
LISTED=${LISTED//"$P_PATH"/lib/client.ts}
token() { local t=${FORM//"$P_PATH"/lib/client.ts}; printf '%s' "${t//"$P_NAME"/$1}"; }
holds() { contains "${1,,}" "${2,,}"; }
ONE=$(token 'retry'); TWO=$(token 'retry loop')
T_ONE="Three clients retry by hand ($ONE)"; T_TWO="Three clients loop on a refused call ($TWO)"
if [ -n "$FORM" ] && ! holds "$T_TWO" "$ONE" && ! holds "$T_ONE" "$TWO"; then
  ok "…files an aggravated pattern's rearchitecture under a token that names the pattern, so another pattern from the same file keeps its own bead"
else bad "…files an aggravated pattern's rearchitecture under a token that names the pattern" "form '$FORM' gives '$ONE' and '$TWO'"; fi
if [ -n "$LISTED" ] && holds "$T_ONE" "$LISTED" && holds "$T_TWO" "$LISTED"; then
  ok "…lists the patterns already filed from that file"
else bad "…lists the patterns already filed from that file" "listing '$LISTED'"; fi
notF "$ARCH_SKILL" 'bd create' "…and files every follow-up through its review formula's own filing, never a create of its own"
notF "$ARCH_SKILL" 'divergence lens' "the pack's arch skill, which every rig's arch review loads, carries none of gc-toolkit's lens"
echo "# every step an agent claims in the review run carries the untrusted-data rule"
# A step's agent reads that step's text and never the formula's description,
# so the rule is in each step's own text. The loop's step holds the children an
# agent claims, and the templates of the lane and the fresh look are the steps
# their agents claim.
python3 - "$ROOT/formulas/mol-pr-review.toml" "$ROOT/formulas/mol-pr-review-lane.toml" \
  "$ROOT/formulas/mol-pr-review-look.toml" > "$TMP/run-regions" <<'PY'
import sys, tomllib, re, json
claimed, carrying, texts = [], [], set()
def walk(formula, steps):
    for s in steps or []:
        if s.get('children'):
            walk(formula, s['children'])
            continue
        ref = formula + '.' + s['id']
        claimed.append(ref)
        for m in re.finditer(r'<!-- >>> review-untrusted -->\n(.*?)\n<!-- <<< review-untrusted -->', s.get('description', ''), re.S):
            carrying.append(ref)
            texts.add(m.group(1))
for path in sys.argv[1:]:
    d = tomllib.load(open(path, 'rb'))
    walk(d['formula'], d.get('steps'))
    walk(d['formula'], d.get('template'))
print(json.dumps({'claimed': sorted(claimed), 'carrying': sorted(carrying), 'texts': sorted(texts)}))
PY
case "$(jq -r '.claimed | join(" ")' "$TMP/run-regions")" in
  *'mol-pr-review-lane.'*'mol-pr-review-look.'*'mol-pr-review.rule-and-repair'*'mol-pr-review.triage'*)
    ok "the steps read are the lane's, the fresh look's and the loop's children" ;;
  *) bad "the steps read are the lane's, the fresh look's and the loop's children" "$(jq -c .claimed "$TMP/run-regions")" ;;
esac
eq "$(jq -r '.carrying | join(" ")' "$TMP/run-regions")" "$(jq -r '.claimed | join(" ")' "$TMP/run-regions")" \
  "review-untrusted: every step an agent claims carries it, once"
eq "$(jq -r '.texts | length' "$TMP/run-regions")" "1" "review-untrusted: every copy is the same text"

echo "# the correctness method is method"
eq "$(grep -cE '^ *```(bash|sh|zsh|shell) *$' "$METHOD" || true)" "0" "the correctness method carries no shell block"
eq "$(grep -n -m1 -- '--check' "$METHOD" || true)" "" "the correctness method reads no record itself"

echo "# no review text forbids subagents"
# The formulas a review pours and the skills it loads, read flat so a phrase
# may wrap.
for f in "$ROOT/formulas/mol-pr-review.toml" "$ROOT/formulas/mol-pr-review-lane.toml" \
  "$ROOT"/skills/review-*/SKILL.md "$ROOT/skills/specialist-stance/SKILL.md"; do
  eq "$(flat "$f" | grep -Eio -- 'single honest pass|no subagents|no persona|no fan-out' | head -1)" "" \
    "${f#"$ROOT"/} forbids no subagents"
done

echo "# the correctness method stays inside its word budget"
WORDS=$(wc -w < "$METHOD" | tr -d ' ')
[ "$WORDS" -le "$METHOD_WORD_BUDGET" ] && ok "the correctness method is inside its word budget ($WORDS of $METHOD_WORD_BUDGET words)" \
  || bad "the correctness method is inside its word budget" \
    "$WORDS words, over the budget of $METHOD_WORD_BUDGET: check that the method is still concise, and raise METHOD_WORD_BUDGET if it still needs the words"

echo "# the demo method assumes no fixture data of its own for a message's run"
DEMO="$ROOT/skills/review-demo/SKILL.md"
awk '/^### Show each message$/ {f = 1; next} f && /^#/ {exit} f' "$DEMO" > "$TMP/demo.messages"
notF "$TMP/demo.messages" 'fixture' "…and the method assumes no fixture data of its own for that run"

echo "# the pm method files no request of the round's, and defines the goals page without this repo's foundation doc"
PM="$ROOT/skills/review-pm/SKILL.md"
awk '/^### A rig with no product goals$/ {f = 1; next} f && /^#/ {exit} f' "$PM" > "$TMP/pm.missing"
notF "$TMP/pm.missing" 'review-run.sh defer' "…so the lane's own section carries no filing of the round's"
notF "$PM" 'reading of `docs/foundation.md`' "the pm method defines the goals page without the foundation doc only this repo keeps"

echo "# the pm method's words fit a person who is neither asked nor answers"
awk '/^### What you judge$/ {f = 1; next} f && /^#/ {exit} f' "$PM" > "$TMP/pm.judge"
notF "$TMP/pm.judge" 'what confirms that their answer was taken' "…in words that fit a person who is neither asked nor answers"

echo "# the fresh look's gctk calls name the bound pack's scripts directory"
# Each call runs as the look's step writes it, compiled with the binding kit.,
# from an environment with no scripts directory: gc answers kit's scripts-dir
# and the step the session holds, and the city's gctk records the directory and
# the arguments it is given.
LK="$TMP/look-calls"
mkdir -p "$LK/bin" "$LK/city/.gc/services/gctk/bin" "$LK/scripts"
cat > "$LK/bin/gc" <<'STUB'
#!/usr/bin/env bash
case "$*" in
  'kit scripts-dir') printf '%s\n' "$LK_SCRIPTS" ;;
  'hook current --id-only') echo tk-look ;;
  *) echo "gc: unexpected call: $*" >&2; exit 1 ;;
esac
STUB
cat > "$LK/city/.gc/services/gctk/bin/gctk" <<'STUB'
#!/usr/bin/env bash
printf '%s|%s\n' "${GCTK_SCRIPTS_DIR:-unset}" "$*" >> "$LK_LOG"
STUB
chmod +x "$LK/bin/gc" "$LK/city/.gc/services/gctk/bin/gctk"
python3 - "$ROOT/formulas/mol-pr-review-look.toml" > "$LK/calls" <<'PY'
import sys, tomllib, re
d = tomllib.load(open(sys.argv[1], 'rb'))
text = d['template'][0]['description'].replace('{binding_prefix}', 'kit.')
for m in re.finditer(r'`([^`\n]*/gctk/bin/gctk}"[^`\n]*)`', text):
    print(m.group(1))
PY
while IFS= read -r call; do
  ( cd "$TMP" && env -u GCTK_BIN -u GCTK_SCRIPTS_DIR PATH="$LK/bin:$PATH" GC_CITY_PATH="$LK/city" \
      LK_SCRIPTS="$LK/scripts" LK_LOG="$LK/log" bash -c "$call" </dev/null ) || bad "the look's call runs: $call"
done < "$LK/calls"
eq "$(cat "$LK/log" 2>/dev/null)" "$(printf '%s|%s\n' "$LK/scripts" 'review look tk-look' \
  "$LK/scripts" "review look tk-look --file <the output's file>" "$LK/scripts" 'pr answer tk-look')" \
  "the look's read, record and post each give gctk the scripts directory of the binding it is poured with"

echo "---"
echo "$PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
