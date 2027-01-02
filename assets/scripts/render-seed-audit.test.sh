#!/usr/bin/env bash
# Tests for the properties generated/seed-audit and its renderer have to hold.
# Two are about the artifact at a merge: --check-merge refuses a merge that lands
# a file it does not render, and the artifact's committed shape lets two
# branches that re-rendered different agents merge at all. Real git: both are
# questions about trees, and stubbing git would leave the merge itself
# unexercised. Two are about sizes: --sizes prints them, against a base revision
# when given one, and nothing commits them. Three are about the renderer: the gcq
# wrapper pins its working directory so the render resolves the synthetic city
# and not one discovered from the cwd it was invoked in, the render is one tree
# however TMPDIR spells the scratch directory, and a byte count reads as the bare
# number whichever wc counted it. Three are refusals: --install-hook will not
# shadow a hand-installed hook, a render fails when an agent the pack owns
# renders the builtin worker prompt, and a render fails when the throwaway
# city's path survives the substitution. The rest are about names: an agent name
# two packs share is rendered once per agent, under each one's qualified name,
# and no render is named as an instruction file an agent provider loads.
# Every render runs against a stub `gc` on PATH, so no real `gc`, city or
# network is involved. The stub most cases share answers from the files of the
# pack it is asked about, so a render is a function of the tree rendered. The
# shared-name cases need agents from a second pack, which no file of the pack
# under test describes, so they have a stub of their own that answers from files
# each case writes. The hermeticity check reads the renderer's text.
#
# Covers, for the merge gate: a head that moves a render input without
# re-rendering, named with its reason; a head that commits the fresh render,
# judged on one render; a base already stale in a file the head leaves alone,
# reported as base's and not held; a revision checked against itself, naming
# each file it is stale in on one render, and none when it is current; a
# hand-edited render; an agent added without
# its render and one removed with its render kept; a head that changes the
# renderer, judged by the renderer it ships, against a control rendered by this
# checkout's; no gc on PATH; a merge result that does not render; a merge result
# carrying no audit, and the stub tree before a first render; a head that
# deletes INDEX.md and leaves renders committed, one of them stale, and the
# stub's README beside a render the head left; the cannot-tell
# exits (unresolvable rev, conflicting merge, missing revs, no scratch dir); the
# remedy a held merge names, run, clearing the hold, and renewing a re-render
# that gc has moved past rather than putting back the base's copy;
# --base-stale-out naming the file the base is stale in alone, emptying what an
# earlier check left, and
# refused outside --check-merge; and the merge shape, against a control carrying
# the per-agent size rows the index no longer commits. For what a commit
# renders: --since writing the file the change moves and keeping, as HEAD
# commits them, the text that moved with gc, a file only gc added and the index
# row that would list it, against a plain render as the control; a page gc
# added or dropped written as rendered beside an index the change moves, while
# a page whose text alone moved with gc is kept; one render when
# no file differs; the whole render since a revision with no audit; its
# refusals; the pre-commit hook committing what the commit moves and not gc's
# text, renewing what an earlier commit of its branch left stale, and keeping
# the text a commit of its branch adopted; renewing a re-render of its branch
# that gc has moved past, again after a third move, and an index it adopted
# with the formula gc added since; putting back gc's text that
# rode in beside a change to a seed input, and renewing no re-render the branch
# took back out; putting back a page whose change the branch reverted after gc
# moved its text; a hooked commit that concludes a
# merge of the default branch keeping what that branch re-rendered, judged from
# the fork point the merge leaves, one on a re-audit branch renewing its
# re-render, and one writing a page both sides changed as rendered, after one
# gc move; and, with no gc on PATH, the render the hook
# names instead, since the fork point, or since the head a merge brings in where
# there is no origin/HEAD. For the renderer and sizes: what INDEX.md
# carries and SOURCES.txt's absence; the builtin claude agent's render, beside
# which no file folds to an instruction file's name; --sizes with and without a
# base; the gcq
# wrapper's cwd pin; the hook install's refusal, for a hand-installed hook and
# for a listing that fails, against a control holding only a sample hook; the
# builtin-fallback guard, which holds the pack's own agents and not a builtin
# provider's; a TMPDIR spelled with a trailing slash, by its physical path and
# through a symlink, each against the tree a plain one renders; a city spelling
# no needle names, which fails the render; and a wc that pads its count, against
# the host's. For names: a shared name, rendered per agent under its qualified
# name against a control that refuses the bare one, with the guard holding only
# this pack's copy, a rig-scoped copy rendered from the rig declared first, and
# this pack's agent missing beside another pack's copy failing the render.
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-render-seed-audit-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT
# Host signing of commits and tags must not make this suite need a signing agent.
export GIT_CONFIG_COUNT=2 GIT_CONFIG_KEY_0=commit.gpgsign GIT_CONFIG_VALUE_0=false \
  GIT_CONFIG_KEY_1=tag.gpgsign GIT_CONFIG_VALUE_1=false
# shellcheck source=test-harness.sh
. "$HERE/test-harness.sh"   # assertions only; harness_init would stub out git
PASS=0; FAIL=0

SUT="$HERE/render-seed-audit.sh"

# ------------------------------------------------ a gc that renders from files
#
# The render runs every gc call through `env -i` from inside the synthetic city,
# so the stub receives no environment and finds the pack it is asked about the
# way gc does, from the city's own city.toml: the pack this repo imports is the
# first absolute source there, and the import that names it is the binding gc
# qualifies the pack's agents by. The render counts an agent as this pack's only
# under that binding, so the composed config carries the import and the agent
# list the qualified names. Each answer is then read from that pack's files.
# Every call logs the pack it answered for, which is how a case counts the trees
# one check rendered.
STUB="$TMP/stub-gc"
mkdir -p "$STUB"
BUILTIN_WORKER='You are a worker agent in a Gas City workspace using the graph-first workflow'
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$STUB/gc" <<STUB
[ "\${1:-}" = --city ] && shift 2
root="\$(sed -n 's|^source = "\(/[^"]*\)"\$|\1|p' city.toml | head -1)"
binding="\$(grep -B1 -x -F "source = \"\$root\"" city.toml | sed -n 's|^\[imports\.\(.*\)\]\$|\1|p' | head -1)"
printf '%s\n' "\$root" >> "$STUB/roots.log"
agents() { local d; for d in "\$root"/agents/*/; do [ -f "\$d/agent.toml" ] && basename "\$d"; done; }
case "\$1 \${2:-}" in
    "config show")  printf '[imports.%s]\nsource = "%s"\n' "\$binding" "\$root"
                    agents | while IFS= read -r a; do printf '[[agent]]\nname = "%s"\n' "\$a"; done ;;
    "agent list")   { agents | sed "s|.*|{\"name\":\"&\",\"qualified_name\":\"\$binding.&\"}|"
                      echo '{"name":"claude","qualified_name":"claude"}'; } | paste -s -d, - \
                        | sed 's/.*/{"agents":[&]}/' ;;
    "formula list") for f in "\$root"/formulas/*.toml "$STUB"/*.toml; do if [ -f "\$f" ]; then basename "\$f" .toml; fi; done ;;
    "formula show") if [ -f "$STUB/\$3.toml" ]; then cat "$STUB/\$3.toml"; else cat "\$root/formulas/\$3.toml"; fi ;;
    "prime claude") printf '%s\n' "$BUILTIN_WORKER"
                    if [ -f "$STUB/claude.gc" ]; then cat "$STUB/claude.gc"; fi ;;
    "prime "*)      "$STUB/spell-city" < "\$root/agents/\$2/prompt.template.md"
                    if [ -f "$STUB/\$2.gc" ]; then cat "$STUB/\$2.gc"; fi ;;
    *)              exit 1 ;;
esac
STUB
chmod +x "$STUB/gc"
# A prompt can name the city the way a real prime does. @@CITY@@ is gc's
# spelling of the path --city was given, which is gascity's
# pathutil.NormalizePathForCompare: cleaned, symlinks resolved, and the darwin
# /private/tmp and /private/var aliases collapsed. @@FOREIGN@@ is a spelling no
# rule derives, the city's own directory names under a root the render never
# saw. gcq runs every call from the city, so the working directory names it.
cat > "$STUB/spell-city" <<'STUB'
#!/usr/bin/env bash
city="$(pwd -P)"
if [ "$(uname -s)" = Darwin ]; then
    case "$city" in /private/tmp/*|/private/var/*) city="${city#/private}" ;; esac
fi
foreign="/elsewhere/$(basename "$(dirname "$city")")/$(basename "$city")"
sed -e "s|@@CITY@@|$city|g" -e "s|@@FOREIGN@@|$foreign|g"
STUB
chmod +x "$STUB/spell-city"

# A PATH with no gc anywhere on it. The directories that hold one are dropped,
# and git and tar keep a link of their own in case they shared one of them.
without_gc() {
    local d out="$TMP/no-gc" IFS=:
    mkdir -p "$TMP/no-gc"
    ln -sf "$(command -v git)" "$TMP/no-gc/git"
    ln -sf "$(command -v tar)" "$TMP/no-gc/tar"
    for d in $PATH; do [ -x "$d/gc" ] || out="$out:$d"; done
    printf '%s\n' "$out"
}

# ---------------------------------------------------------------- the fixture
#
# c0 is the shape a pack has before its first render: sources and the renderer,
# no artifact. `base` renders it, so base is current, and every branch below
# answers base unless it says otherwise.
R="$TMP/repo"
mkdir -p "$R/agents/alpha" "$R/agents/beta" "$R/formulas" "$R/assets/scripts"
cp "$SUT" "$R/assets/scripts/render-seed-audit.sh"
cp "$HERE/bd-lib.sh" "$R/assets/scripts/bd-lib.sh"
printf 'name = "fixture"\n' > "$R/pack.toml"
for a in alpha beta; do
    printf 'name = "%s"\n' "$a" > "$R/agents/$a/agent.toml"
    printf '# %s doctrine\n' "$a" > "$R/agents/$a/prompt.template.md"
done
printf 'formula = "mol-x"\n' > "$R/formulas/mol-x.toml"
git -C "$R" init -q -b c0
git -C "$R" config user.email test@example.invalid
git -C "$R" config user.name "test"

on() { # <branch> — check out a branch with no residue from the last one
    git -C "$R" checkout -q "$1" && git -C "$R" clean -qfd
}
branch() { on "$1" && git -C "$R" checkout -q -b "$2"; } # <from> <new>
commit() { git -C "$R" add -A && git -C "$R" commit -q --allow-empty -m "$1"; }
# The render a commit would carry, made by the renderer in the tree itself.
render() { PATH="$STUB:$PATH" bash "$R/assets/scripts/render-seed-audit.sh" --jobs 1 >/dev/null 2>&1; }
# The render of what the change since <rev> moves, and what it said.
render_since() { : > "$STUB/roots.log"; PATH="$STUB:$PATH" bash "$R/assets/scripts/render-seed-audit.sh" --jobs 1 --since "$1" 2>&1; }
check_merge() { # <base> <head> [extra args...]
    local b="$1" h="$2"; shift 2
    : > "$STUB/roots.log"; PATH="$STUB:$PATH" bash "$SUT" --root "$R" --check-merge "$b" "$h" "$@" 2>&1
}
# A newer gc moves the text of the agents and formulas gc itself defines, with
# no commit in the pack. While the stub's drift files exist, every tree renders
# the builtin claude with a line a newer gc adds, and lists one formula only gc
# defines.
gc_moves() { printf 'a line a newer gc renders\n' > "$STUB/claude.gc"; printf 'formula = "mol-gc"\n' > "$STUB/mol-gc.toml"; }
# A still newer gc moves both again, the formula only gc defines included.
gc_moves_again() { printf 'a line a still newer gc renders\n' > "$STUB/claude.gc"; printf 'formula = "mol-gc"\n# a still newer gc\n' > "$STUB/mol-gc.toml"; }
# A newer gc defines one more formula of its own.
gc_adds_formula() { printf 'formula = "mol-gc-new"\n' > "$STUB/mol-gc-new.toml"; }
# A newer gc moves the text of one of this pack's agents, as it does a formula
# of the pack's that extends one of gc's own.
gc_moves_into() { printf 'a line gc renders into %s\n' "$1" > "$STUB/$1.gc"; } # <agent>
gc_restores() { rm -f "$STUB"/*.gc "$STUB"/*.toml; }
# The working tree holds <file> under the audit as <rev> commits it, absence included.
as_committed() { git -C "$R" diff --quiet "$1" -- "generated/seed-audit/$2"; } # <rev> <file>
renders() { LC_ALL=C sort -u "$STUB/roots.log" | grep -c .; } # trees the last check rendered
edit_prompt() { printf '%s\n' "$2" >> "$R/agents/$1/prompt.template.md"; } # <agent> <line>

commit "sources, no audit yet"
git -C "$R" checkout -q -b base
render; commit "render the audit"

# ------------------------------------------------------------- the merge gate
echo "# a head that moves a render input without re-rendering is held"
branch base moved
edit_prompt alpha "moved by the head"
commit "move alpha's prompt, render nothing"
out=$(check_merge base moved); rc=$?
eq "$rc" 1 "the unrendered input exits 1"
has "$out" "would be STALE at the merge of moved into base" "the verdict names both sides"
has "$out" "agents/alpha.render.md (the merge changes its render but keeps the copy base commits)" \
    "the file whose render moved is named, with why"
hasnt "$out" "agents/beta.render.md" "…and a file whose render did not move is not"
has "$out" "assets/scripts/render-seed-audit.sh --since base && git add generated/seed-audit" "the remedy is spelled out"
render_since base >/dev/null; commit "render what the branch moves"
out=$(check_merge base moved); rc=$?
eq "$rc" 0 "…and the remedy it names clears the hold"

# A re-audit renders what gc moved, and gc moves again before it merges. Its
# copy is then neither the base's nor the render, and the remedy the hold
# names renews the re-render rather than putting back the base's copy.
echo "# a re-render that gc has moved past is held, and the remedy renews it"
branch base readopted
gc_moves
render; commit "re-audit: adopt the text gc moved"
gc_moves_again
out=$(check_merge base readopted); rc=$?
eq "$rc" 1 "a re-render that gc has moved past exits 1"
has "$out" "agents/claude.render.md (the merge commits a copy that is neither base's nor its render)" \
    "…naming the re-render's copy, with why"
render_since base >/dev/null; commit "render what the branch moves"
has "$(git -C "$R" show HEAD:generated/seed-audit/agents/claude.render.md)" "a line a still newer gc renders" \
    "the remedy renews the re-render to what gc renders now"
out=$(check_merge base readopted); rc=$?
eq "$rc" 0 "…and clears the hold"
has "$out" "seed audit is current at the merge of readopted into base" "…leaving the merge current, not the base's staleness"
gc_restores

echo "# a head that commits the fresh render is current, on one render"
branch base fresh
edit_prompt alpha "moved and rendered"
render; commit "move alpha's prompt and render it"
printf 'left by an earlier check\n' > "$TMP/base-stale.txt"
out=$(check_merge base fresh --base-stale-out "$TMP/base-stale.txt"); rc=$?
eq "$rc" 0 "a fresh render exits 0"
eq "$(wc -c < "$TMP/base-stale.txt" | tr -d ' ')" "0" "…and --base-stale-out names no file, emptying what was there"
has "$out" "seed audit is current at the merge of fresh into base" "…and says so"
eq "$(renders)" 1 "…having rendered the merge result alone, since every file matched it"

echo "# a base that is already stale holds no head that leaves the file alone"
branch base stale-base
edit_prompt beta "moved on the base, never rendered"
commit "the base moves beta's prompt without rendering"
branch stale-base bystander
mkdir -p "$R/docs"; printf 'a doc\n' > "$R/docs/d.md"
commit "touch nothing the audit renders"
out=$(check_merge stale-base bystander --base-stale-out "$TMP/base-stale.txt"); rc=$?
eq "$rc" 0 "the base's own staleness does not hold the merge"
eq "$(cat "$TMP/base-stale.txt")" "agents/beta.render.md" "…and --base-stale-out names the file the base is stale in, alone"
has "$out" "the merge of bystander into stale-base makes no render stale" "…which is what the verdict says"
hasnt "$out" "seed audit is current" "…without calling a tree current that is not"
has "$out" "stale-base is already stale in these files" "…and the staleness is reported as the base's"
has "$out" "agents/beta.render.md" "…naming the stale file"
eq "$(renders)" 2 "…which took a render of the base as well"

# The landing order checks the default branch this way after a landing on it.
echo "# a revision checked against itself names each file it is stale in, on one render"
out=$(check_merge stale-base stale-base --base-stale-out "$TMP/base-stale.txt"); rc=$?
eq "$rc" 0 "a stale revision checked against itself exits 0"
eq "$(cat "$TMP/base-stale.txt")" "agents/beta.render.md" "…and --base-stale-out names each file it is stale in"
has "$out" "stale-base is already stale in these files" "…reporting them as its own staleness"
eq "$(renders)" 1 "…on one render, since its tree is the merge result"
out=$(check_merge base base --base-stale-out "$TMP/base-stale.txt"); rc=$?
eq "$rc" 0 "a current revision checked against itself exits 0"
eq "$(wc -c < "$TMP/base-stale.txt" | tr -d ' ')" "0" "…naming no file"
has "$out" "seed audit is current at the merge of base into base" "…and saying it is current"

echo "# a hand-edited render is held"
branch base hand-edit
printf 'a line no render writes\n' >> "$R/generated/seed-audit/agents/alpha.render.md"
commit "edit a rendered file by hand"
out=$(check_merge base hand-edit); rc=$?
eq "$rc" 1 "a hand-edited render exits 1"
has "$out" "agents/alpha.render.md (the merge commits a copy that is neither base's nor its render)" \
    "…naming the file and why"

echo "# agents added and removed are judged by the same rule"
branch base added
mkdir -p "$R/agents/gamma"
printf 'name = "gamma"\n' > "$R/agents/gamma/agent.toml"
printf '# gamma doctrine\n' > "$R/agents/gamma/prompt.template.md"
commit "add an agent, render nothing"
out=$(check_merge base added); rc=$?
eq "$rc" 1 "an agent added without its render exits 1"
has "$out" "agents/gamma.render.md (rendered, but the merge does not commit it)" "…naming the missing render"
has "$out" "INDEX.md (the merge changes its render" "…and the index that lists it"
branch base removed
git -C "$R" rm -rq agents/beta
commit "remove an agent, keep its render"
out=$(check_merge base removed); rc=$?
eq "$rc" 1 "an agent removed with its render kept exits 1"
has "$out" "agents/beta.render.md (committed, but nothing renders it)" "…naming the orphaned render"

echo "# a head that changes the renderer is judged by the renderer it ships"
branch base new-renderer
python3 - "$R/assets/scripts/render-seed-audit.sh" <<'PY'
import sys
p = sys.argv[1]; s = open(p).read()
old = "# Agent Seed Audit\n"
assert s.count(old) == 1, "fixture patch no longer matches the INDEX.md title"
open(p, "w").write(s.replace(old, "# Agent Seed Audit, as the head renders it\n"))
PY
render; commit "change what the renderer writes, and render with it"
out=$(check_merge base new-renderer); rc=$?
eq "$rc" 0 "a render made by the renderer the head ships is current"
mt=$(git -C "$R" merge-tree --write-tree base new-renderer)
mkdir -p "$TMP/mt" && git -C "$R" archive --format=tar -o "$TMP/mt.tar" "$mt" && tar -x -f "$TMP/mt.tar" -C "$TMP/mt"
PATH="$STUB:$PATH" bash "$SUT" --root "$TMP/mt" --out "$TMP/mt-ours" --jobs 1 >/dev/null 2>&1
if cmp -s "$TMP/mt-ours/INDEX.md" "$TMP/mt/generated/seed-audit/INDEX.md"; then
    bad "control: this checkout's renderer agrees, so the case above proves nothing"
else ok "control: this checkout's renderer renders that tree differently"; fi

echo "# a merge result carrying no audit has nothing to keep current"
out=$(check_merge c0 c0); rc=$?
eq "$rc" 0 "no artifact in the merge result exits 0"
has "$out" "carries no seed audit" "…as a stated fact, not a silent pass"
eq "$(renders)" 0 "…and renders nothing"

echo "# the stub tree a pack carries before its first render is MISSING, not stale"
branch c0 stub
mkdir -p "$R/generated/seed-audit"
printf 'rendered on first install\n' > "$R/generated/seed-audit/README.md"
commit "the pre-render stub"
out=$(check_merge c0 stub); rc=$?
eq "$rc" 0 "a stub carrying no INDEX.md exits 0"
has "$out" "carries no seed audit" "…for the stated reason, not by falling through a file test"

echo "# a head that deletes INDEX.md and leaves renders committed is judged, not passed"
branch base no-index
edit_prompt alpha "moved by the head that drops the index"
git -C "$R" rm -q generated/seed-audit/INDEX.md
commit "move alpha's prompt, render nothing, delete the index"
out=$(check_merge base no-index); rc=$?
eq "$rc" 1 "an index deleted beside committed renders exits 1"
hasnt "$out" "carries no seed audit" "…since renders left behind are an audit, not its absence"
has "$out" "INDEX.md (rendered, but the merge does not commit it)" "…naming the missing index"
has "$out" "agents/alpha.render.md (the merge changes its render but keeps the copy base commits)" \
    "…and the render the head left stale"

branch base stub-beside-render
git -C "$R" rm -rq generated/seed-audit/INDEX.md generated/seed-audit/agents
printf 'rendered on first install\n' > "$R/generated/seed-audit/README.md"
commit "keep only the formula's render, beside the pre-render stub"
out=$(check_merge base stub-beside-render); rc=$?
eq "$rc" 1 "the stub's README beside a leftover render exits 1"
hasnt "$out" "carries no seed audit" "…since the README is the stub only when nothing else is committed"
has "$out" "INDEX.md (rendered, but the merge does not commit it)" "…naming the missing index"

echo "# cannot-tell exits 2 rather than passing"
out=$(PATH="$(without_gc)" "$BASH" "$SUT" --root "$R" --check-merge base fresh 2>&1); rc=$?
eq "$rc" 2 "a host with no gc exits 2"
has "$out" "gc is not on PATH" "…and says why"

branch base unrenderable
mkdir -p "$R/agents/delta"
printf 'name = "delta"\n' > "$R/agents/delta/agent.toml"
commit "an agent with no prompt template, which the render refuses"
out=$(check_merge base unrenderable); rc=$?
eq "$rc" 2 "a merge result that does not render exits 2"
has "$out" "could not render the merge of unrenderable into base" "…naming what did not render"
has "$out" "agents/delta" "…and quoting the render's own reason"

out=$(check_merge base no-such-branch); rc=$?
eq "$rc" 2 "an unresolvable rev exits 2"
has "$out" "names no commit" "…and says which"

branch base conflicting
edit_prompt alpha "a different line where fresh added its own"
render; commit "move the input fresh moved, another way"
out=$(check_merge fresh conflicting); rc=$?
eq "$rc" 2 "a conflicting merge exits 2"
has "$out" "does not merge into" "…rather than reporting on a tree that cannot exist"

out=$(bash "$SUT" --root "$R" --check-merge 2>&1); rc=$?
eq "$rc" 2 "--check-merge without its two revs exits 2"

# Both arms fail closed here; what the guard buys is the diagnosis, so the
# assertion is on the message rather than the exit.
out=$(TMPDIR=/nonexistent-under-test bash "$SUT" --root "$R" --check-merge base fresh 2>&1); rc=$?
eq "$rc" 2 "a scratch dir that cannot be made exits 2"
has "$out" "mktemp failed" "…naming the cause, not the tar failure downstream of it"

out=$(bash "$SUT" --root "$R" --check --base-stale-out "$TMP/base-stale.txt" 2>&1); rc=$?
eq "$rc" 2 "--base-stale-out outside --check-merge exits 2"
has "$out" "--base-stale-out applies to --check-merge" "…and says why"

# --------------------------------------------------- what a commit renders
#
# A commit carries the renders its own change moves. Text that moved with the
# gc binary renders the same at HEAD as in the working tree, so it is no change
# of this commit's, and it stays as HEAD commits it until a change of its own
# lands it.
echo "# --since writes what the change moves and keeps what moved with gc"
branch base own-render
gc_moves
edit_prompt alpha "moved by the change"
out=$(render_since HEAD); rc=$?
eq "$rc" 0 "a render since HEAD exits 0"
has "$(cat "$R/generated/seed-audit/agents/alpha.render.md")" "moved by the change" "the file the change moves is written as rendered"
if as_committed HEAD agents/claude.render.md; then ok "…the file whose text moved with gc is kept as HEAD commits it"
else bad "…the text that moved with gc was written into claude.render.md"; fi
if as_committed HEAD formulas/mol-gc.render.md; then ok "…a file only gc added is left out, as HEAD has it"
else bad "…the formula only gc added was written"; fi
if as_committed HEAD INDEX.md; then ok "…and so is the index row that would list it"
else bad "…the index was rewritten for a formula only gc added"; fi
has "$out" "kept 3 file(s) as HEAD commits them" "…saying what it kept"
has "$out" "  agents/claude.render.md" "…by path"
eq "$(renders)" 2 "…having rendered HEAD as well, since some file differed from it"
render
if as_committed HEAD agents/claude.render.md; then bad "control: a plain render keeps claude.render.md too, so the case above proves nothing"
else ok "control: a plain render writes the text that moved with gc"; fi
gc_restores
git -C "$R" reset -q --hard && git -C "$R" clean -qfd

# A change that adds an agent moves the index, which is then written as
# rendered and lists the formula only gc added. That formula is written as
# rendered beside it, so the index lists no page the commit leaves out, while a
# page whose text alone moved with gc is still kept.
echo "# a page gc added goes with an index the change moves"
branch base own-index
gc_moves
mkdir -p "$R/agents/gamma"
printf 'name = "gamma"\n' > "$R/agents/gamma/agent.toml"
printf '# gamma doctrine\n' > "$R/agents/gamma/prompt.template.md"
out=$(render_since HEAD); rc=$?
eq "$rc" 0 "a render since HEAD of a change that adds an agent exits 0"
index=$(cat "$R/generated/seed-audit/INDEX.md")
has "$index" "agents/gamma.render.md" "…writing the index as rendered, with the agent the change adds"
has "$index" "formulas/mol-gc.render.md" "…and the formula only gc added"
if [ -f "$R/generated/seed-audit/formulas/mol-gc.render.md" ]; then ok "…so that formula is written as rendered beside it"
else bad "…but the index lists a formula the render left out"; fi
if as_committed HEAD agents/claude.render.md; then ok "…while the file whose text alone moved with gc is kept as HEAD commits it"
else bad "…but the text that moved with gc was written into claude.render.md"; fi
has "$out" "kept 1 file(s) as HEAD commits them" "…keeping that file alone"
has "$out" "wrote 1 page(s) as rendered to match the index this commit writes" "…and saying which page follows the index"
commit "add an agent"
out=$(check_merge base own-index); rc=$?
eq "$rc" 0 "…so the merge gate holds nothing"
hasnt "$out" "formulas/mol-gc.render.md" "…and finds the formula current, not the base's staleness"
gc_restores

# The other way round: the default branch re-rendered a formula that gc then
# stops defining, and a change that moves the index drops it with the index.
echo "# a page gc dropped goes with an index the change moves"
branch base own-index-drop-base
gc_moves
render; commit "the default branch re-renders what gc moved"
branch own-index-drop-base own-index-drop
gc_restores
mkdir -p "$R/agents/gamma"
printf 'name = "gamma"\n' > "$R/agents/gamma/agent.toml"
printf '# gamma doctrine\n' > "$R/agents/gamma/prompt.template.md"
out=$(render_since HEAD); rc=$?
eq "$rc" 0 "a render since HEAD of a change that adds an agent exits 0"
hasnt "$(cat "$R/generated/seed-audit/INDEX.md")" "formulas/mol-gc.render.md" "…writing the index as rendered, without the formula gc no longer defines"
if [ -e "$R/generated/seed-audit/formulas/mol-gc.render.md" ]; then bad "…but the formula the index no longer lists was put back"
else ok "…so that formula goes with it"; fi
if as_committed HEAD agents/claude.render.md; then ok "…while the file whose text alone moved with gc is kept as HEAD commits it"
else bad "…but the text that moved with gc was written into claude.render.md"; fi
has "$out" "wrote 1 page(s) as rendered to match the index this commit writes" "…saying which page follows the index"
commit "add an agent"
out=$(check_merge own-index-drop-base own-index-drop); rc=$?
eq "$rc" 0 "…so the merge gate holds nothing"
hasnt "$out" "formulas/mol-gc.render.md" "…and finds the formula's removal current"

echo "# --since over a tree that renders as HEAD commits it renders once"
branch base own-quiet
out=$(render_since HEAD); rc=$?
eq "$rc" 0 "a render since HEAD of an unchanged tree exits 0"
eq "$(renders)" 1 "…rendering the tree alone, since no file differed"
hasnt "$out" "kept" "…and keeping nothing"
if git -C "$R" diff --quiet HEAD -- generated/seed-audit; then ok "…leaving the audit as HEAD commits it"
else bad "…but the audit changed"; fi

echo "# --since a revision that carries no audit writes the whole render"
branch base own-first
gc_moves
out=$(render_since c0); rc=$?
eq "$rc" 0 "a render since a revision with no audit exits 0"
has "$(cat "$R/generated/seed-audit/agents/claude.render.md")" "a line a newer gc renders" "…writing the whole render, gc's text included"
eq "$(renders)" 1 "…with no render of a revision that has nothing to keep"
gc_restores
git -C "$R" reset -q --hard && git -C "$R" clean -qfd

out=$(bash "$SUT" --root "$R" --check --since base 2>&1); rc=$?
eq "$rc" 2 "--since outside a render exits 2"
has "$out" "--since applies to a render" "…and says why"
out=$(PATH="$STUB:$PATH" bash "$SUT" --root "$R" --jobs 1 --since no-such-rev 2>&1); rc=$?
eq "$rc" 2 "--since an unresolvable revision exits 2"
has "$out" "names no commit" "…and says which"

echo "# the pre-commit hook commits what the commit moves, and not gc's text"
branch base hooked
mkdir -p "$R/assets/hooks"
cp "$HERE/../hooks/pre-commit" "$R/assets/hooks/pre-commit"
commit "carry the pre-commit hook"
git -C "$R" config core.hooksPath assets/hooks
gc_moves
edit_prompt alpha "moved by a commit the hook renders"
git -C "$R" add -A
out=$(cd "$R" && PATH="$STUB:$PATH" git commit -q -m "move alpha's prompt" 2>&1); rc=$?
eq "$rc" 0 "the hooked commit lands"
changed=$(git -C "$R" diff --name-only HEAD~1 HEAD)
has "$changed" "generated/seed-audit/agents/alpha.render.md" "…carrying the render its own change moved"
hasnt "$changed" "generated/seed-audit/agents/claude.render.md" "…and not the text that moved with gc"
hasnt "$changed" "generated/seed-audit/formulas/mol-gc.render.md" "…nor a file only gc added"
has "$out" "kept 3 file(s) as HEAD commits them" "…saying what it left for the re-audit"
git -C "$R" config --unset core.hooksPath
gc_restores

echo "# the hook renders since the branch's fork point, renewing what an earlier commit left stale"
branch base hooked-fork
mkdir -p "$R/assets/hooks"
cp "$HERE/../hooks/pre-commit" "$R/assets/hooks/pre-commit"
commit "carry the pre-commit hook"
edit_prompt alpha "moved by a commit that rendered nothing"
commit "move alpha's prompt, render nothing"
git -C "$R" symbolic-ref refs/remotes/origin/HEAD refs/heads/base
git -C "$R" config core.hooksPath assets/hooks
gc_moves
edit_prompt beta "moved by a hooked commit"
git -C "$R" add -A
out=$(cd "$R" && PATH="$STUB:$PATH" git commit -q -m "move beta's prompt" 2>&1); rc=$?
eq "$rc" 0 "the hooked commit lands"
changed=$(git -C "$R" diff --name-only HEAD~1 HEAD)
has "$changed" "generated/seed-audit/agents/beta.render.md" "…carrying the render its own change moved"
has "$changed" "generated/seed-audit/agents/alpha.render.md" "…and renewing the render an earlier commit of its branch left stale"
hasnt "$changed" "generated/seed-audit/agents/claude.render.md" "…and still not the text that moved with gc"
has "$out" "as $(git -C "$R" rev-parse base) commits them" "…keeping what it keeps as the fork point commits it"
git -C "$R" config --unset core.hooksPath
git -C "$R" symbolic-ref --delete refs/remotes/origin/HEAD
gc_restores

echo "# a hooked commit keeps the text a commit of its branch adopted"
branch base hooked-adopted
mkdir -p "$R/assets/hooks"
cp "$HERE/../hooks/pre-commit" "$R/assets/hooks/pre-commit"
commit "carry the pre-commit hook"
git -C "$R" symbolic-ref refs/remotes/origin/HEAD refs/heads/base
gc_moves
render; commit "re-audit: adopt the text gc moved"
git -C "$R" config core.hooksPath assets/hooks
edit_prompt alpha "moved by a hooked commit after the re-audit"
git -C "$R" add -A
out=$(cd "$R" && PATH="$STUB:$PATH" git commit -q -m "move alpha's prompt" 2>&1); rc=$?
eq "$rc" 0 "the hooked commit lands"
has "$(git -C "$R" diff --name-only HEAD~1 HEAD)" "generated/seed-audit/agents/alpha.render.md" "…carrying the render its own change moved"
if as_committed HEAD~1 agents/claude.render.md; then ok "…and keeping the text the re-audit adopted"
else bad "…but claude.render.md went back to the text the fork point commits"; fi
if as_committed HEAD~1 formulas/mol-gc.render.md; then ok "…the file the re-audit added"
else bad "…but the file the re-audit added was dropped"; fi
if as_committed HEAD~1 INDEX.md; then ok "…and the index row that lists it"
else bad "…but the index went back to the fork point's"; fi
hasnt "$out" "kept" "…keeping nothing as the fork point commits it"
git -C "$R" config --unset core.hooksPath
git -C "$R" symbolic-ref --delete refs/remotes/origin/HEAD
gc_restores

# The branch re-renders what gc moved, and gc moves again before a hooked
# commit. The copy the re-render committed is then neither the fork point's nor
# the render, and the adoption is renewed rather than put back as the fork
# point commits it. A third move renews it again, though a hooked commit, not a
# re-render, changed it last.
echo "# a hooked commit renews a re-render of its branch that gc has moved past"
branch base hooked-readopted
mkdir -p "$R/assets/hooks"
cp "$HERE/../hooks/pre-commit" "$R/assets/hooks/pre-commit"
commit "carry the pre-commit hook"
git -C "$R" symbolic-ref refs/remotes/origin/HEAD refs/heads/base
gc_moves
render; commit "re-audit: adopt the text gc moved"
git -C "$R" config core.hooksPath assets/hooks
gc_moves_again
edit_prompt alpha "moved by a hooked commit after gc moved again"
git -C "$R" add -A
out=$(cd "$R" && PATH="$STUB:$PATH" git commit -q -m "move alpha's prompt" 2>&1); rc=$?
eq "$rc" 0 "the hooked commit lands"
has "$(git -C "$R" diff --name-only HEAD~1 HEAD)" "generated/seed-audit/agents/alpha.render.md" "…carrying the render its own change moved"
has "$(git -C "$R" show HEAD:generated/seed-audit/agents/claude.render.md)" "a line a still newer gc renders" \
    "…renewing the text the re-audit adopted to what gc renders now, not the fork point's"
has "$(git -C "$R" show HEAD:generated/seed-audit/formulas/mol-gc.render.md 2>&1)" "a still newer gc" "…keeping the file the re-audit added, renewed"
if as_committed HEAD~1 INDEX.md; then ok "…and the index row that lists it"
else bad "…but the index lost the row the re-audit added"; fi
has "$out" "renewed 2 file(s) a re-render of this branch adopted" "…saying what it renewed"
hasnt "$out" "kept" "…and keeping nothing as the fork point commits it"
out=$(check_merge base hooked-readopted); rc=$?
eq "$rc" 0 "…so the merge gate holds nothing"
has "$out" "seed audit is current at the merge" "…and finds the merge current, with no staleness left to the base"
printf 'a line a third gc renders\n' > "$STUB/claude.gc"
edit_prompt alpha "moved by a hooked commit after gc moved a third time"
git -C "$R" add -A
out=$(cd "$R" && PATH="$STUB:$PATH" git commit -q -m "move alpha's prompt again" 2>&1); rc=$?
eq "$rc" 0 "a hooked commit after a third move lands"
has "$(git -C "$R" show HEAD:generated/seed-audit/agents/claude.render.md)" "a line a third gc renders" \
    "…renewing the re-render again, though a hooked commit changed it last"
git -C "$R" config --unset core.hooksPath
git -C "$R" symbolic-ref --delete refs/remotes/origin/HEAD
gc_restores

# The re-render adopted the index too, and gc then defines one more formula of
# its own. The renewed index lists it, so it is written as rendered as well.
echo "# a hooked commit renews an adopted index with the formula gc added since"
branch base hooked-readopted-index
mkdir -p "$R/assets/hooks"
cp "$HERE/../hooks/pre-commit" "$R/assets/hooks/pre-commit"
commit "carry the pre-commit hook"
git -C "$R" symbolic-ref refs/remotes/origin/HEAD refs/heads/base
gc_moves
render; commit "re-audit: adopt the text gc moved"
git -C "$R" config core.hooksPath assets/hooks
gc_adds_formula
edit_prompt alpha "moved by a hooked commit after gc added a formula"
git -C "$R" add -A
out=$(cd "$R" && PATH="$STUB:$PATH" git commit -q -m "move alpha's prompt" 2>&1); rc=$?
eq "$rc" 0 "the hooked commit lands"
has "$(git -C "$R" show HEAD:generated/seed-audit/INDEX.md)" "formulas/mol-gc-new.render.md" \
    "…renewing the index the re-audit adopted, with the formula gc added since"
if git -C "$R" cat-file -e HEAD:generated/seed-audit/formulas/mol-gc-new.render.md 2>/dev/null; then ok "…and carrying that formula beside it"
else bad "…but the index lists a formula the commit does not carry"; fi
has "$out" "  formulas/mol-gc-new.render.md" "…naming it"
out=$(check_merge base hooked-readopted-index); rc=$?
eq "$rc" 0 "…so the merge gate holds nothing"
has "$out" "seed audit is current at the merge" "…and finds the merge current"
git -C "$R" config --unset core.hooksPath
git -C "$R" symbolic-ref --delete refs/remotes/origin/HEAD
gc_restores

# A commit that changed a seed input and rendered everything plainly carried
# gc's text in beside its own change. That is no adoption: once gc moves again,
# a hooked commit puts the fork point's copy back, the index included, though
# gc's move left the index's text as HEAD commits it.
echo "# gc's text that rode in beside a change to a seed input is put back, not renewed"
branch base hooked-ride-in
mkdir -p "$R/assets/hooks"
cp "$HERE/../hooks/pre-commit" "$R/assets/hooks/pre-commit"
commit "carry the pre-commit hook"
git -C "$R" symbolic-ref refs/remotes/origin/HEAD refs/heads/base
gc_moves
edit_prompt beta "moved by a commit that rendered everything"
render; commit "move beta's prompt and render the whole audit"
git -C "$R" config core.hooksPath assets/hooks
gc_moves_again
edit_prompt alpha "moved by a hooked commit"
git -C "$R" add -A
out=$(cd "$R" && PATH="$STUB:$PATH" git commit -q -m "move alpha's prompt" 2>&1); rc=$?
eq "$rc" 0 "the hooked commit lands"
if as_committed base agents/claude.render.md; then ok "…putting claude.render.md back as the fork point commits it"
else bad "…but claude.render.md kept or renewed the text that rode in"; fi
if as_committed base formulas/mol-gc.render.md; then ok "…and leaving out the file only gc added"
else bad "…but the file only gc added stayed"; fi
if as_committed base INDEX.md; then ok "…with the index row that would list it"
else bad "…but the index still lists the file it left out"; fi
has "$out" "as $(git -C "$R" rev-parse base) commits them" "…saying what it kept as the fork point commits it"
hasnt "$out" "renewed" "…and renewing nothing"
git -C "$R" config --unset core.hooksPath
git -C "$R" symbolic-ref --delete refs/remotes/origin/HEAD
gc_restores

# A branch that re-rendered what gc moved and then took the re-render back out
# has no copy of its own left, so once gc moves again a hooked commit keeps the
# fork point's copy.
echo "# a re-render the branch took back out is not renewed"
branch base hooked-taken-back
mkdir -p "$R/assets/hooks"
cp "$HERE/../hooks/pre-commit" "$R/assets/hooks/pre-commit"
commit "carry the pre-commit hook"
git -C "$R" symbolic-ref refs/remotes/origin/HEAD refs/heads/base
gc_moves
render; commit "re-audit: adopt the text gc moved"
git -C "$R" rm -q -r generated/seed-audit && git -C "$R" checkout -q base -- generated/seed-audit
commit "take the re-render back out"
git -C "$R" config core.hooksPath assets/hooks
gc_moves_again
edit_prompt alpha "moved by a hooked commit"
git -C "$R" add -A
out=$(cd "$R" && PATH="$STUB:$PATH" git commit -q -m "move alpha's prompt" 2>&1); rc=$?
eq "$rc" 0 "the hooked commit lands"
if as_committed base agents/claude.render.md; then ok "…keeping claude.render.md as the fork point commits it"
else bad "…but the re-render the branch took back out was renewed"; fi
if as_committed base formulas/mol-gc.render.md; then ok "…and leaving out the file only gc added"
else bad "…but the file only gc added came back"; fi
hasnt "$out" "renewed" "…renewing nothing"
git -C "$R" config --unset core.hooksPath
git -C "$R" symbolic-ref --delete refs/remotes/origin/HEAD
gc_restores

# A branch changes alpha's prompt, gc then moves alpha's text, and a later
# commit reverts the change. HEAD's alpha.render.md differs from the fork point's, but
# a change to a seed input started it, so it is no adoption: keeping it would
# commit the reverted change, and rendering it would commit gc's text.
echo "# a hooked commit that reverts a change puts the page back as the fork point commits it"
branch base hooked-revert
mkdir -p "$R/assets/hooks"
cp "$HERE/../hooks/pre-commit" "$R/assets/hooks/pre-commit"
commit "carry the pre-commit hook"
git -C "$R" symbolic-ref refs/remotes/origin/HEAD refs/heads/base
git -C "$R" config core.hooksPath assets/hooks
edit_prompt alpha "a change the branch later reverts"
git -C "$R" add -A
(cd "$R" && PATH="$STUB:$PATH" git commit -q -m "move alpha's prompt" >/dev/null 2>&1)
has "$(git -C "$R" show HEAD:generated/seed-audit/agents/alpha.render.md)" "a change the branch later reverts" "the hooked change renders alpha"
gc_moves_into alpha
git -C "$R" checkout -q base -- agents/alpha/prompt.template.md
git -C "$R" add -A
out=$(cd "$R" && PATH="$STUB:$PATH" git commit -q -m "revert alpha's prompt" 2>&1); rc=$?
eq "$rc" 0 "the hooked commit that reverts the change lands"
if as_committed base agents/alpha.render.md; then ok "…putting alpha.render.md back as the fork point commits it"
else bad "…but alpha.render.md kept the reverted change or took gc's text"; fi
has "$out" "  agents/alpha.render.md" "…naming it among what it kept"
git -C "$R" config --unset core.hooksPath
git -C "$R" symbolic-ref --delete refs/remotes/origin/HEAD
gc_restores

# The default branch re-renders what gc moved, and gc moves again before a
# branch cut earlier merges it in. The merge conflicts, so the commit that
# concludes it runs the hook.
echo "# a hooked merge of the default branch keeps what that branch re-rendered"
branch base hooked-merge-fork
mkdir -p "$R/assets/hooks"
cp "$HERE/../hooks/pre-commit" "$R/assets/hooks/pre-commit"
printf 'shared\n' > "$R/shared.md"
commit "carry the pre-commit hook and a file both sides edit"
branch hooked-merge-fork hooked-merge-main
gc_moves
render; commit "the default branch's re-audit adopts the text gc moved"
edit_prompt beta "moved on the default branch"
render; printf 'the default branch\n' > "$R/shared.md"
commit "the default branch moves beta's prompt"
gc_restores
branch hooked-merge-fork hooked-merge
edit_prompt alpha "moved by the branch"
render; printf 'the branch\n' > "$R/shared.md"
commit "the branch moves alpha's prompt"
git -C "$R" symbolic-ref refs/remotes/origin/HEAD refs/heads/hooked-merge-main
git -C "$R" config core.hooksPath assets/hooks
gc_moves; printf 'a line a still newer gc renders\n' > "$STUB/claude.gc"
if git -C "$R" merge -q --no-edit hooked-merge-main >/dev/null 2>&1; then bad "the merge was meant to conflict"
else ok "the merge of the default branch conflicts"; fi
printf 'the branch and the default branch\n' > "$R/shared.md"; git -C "$R" add shared.md
out=$(cd "$R" && PATH="$STUB:$PATH" git commit -q --no-edit 2>&1); rc=$?
eq "$rc" 0 "the hooked commit that concludes the merge lands"
if as_committed hooked-merge-main agents/claude.render.md; then ok "…keeping the text the default branch's re-audit adopted"
else bad "…but claude.render.md is not as the default branch commits it"; fi
if as_committed hooked-merge-main formulas/mol-gc.render.md; then ok "…and the file it added"
else bad "…but mol-gc.render.md is not as the default branch commits it"; fi
has "$out" "as $(git -C "$R" rev-parse hooked-merge-main) commits them" "…judged from the fork point the merge leaves"
out=$(check_merge hooked-merge-main hooked-merge); rc=$?
eq "$rc" 0 "…so the merge gate holds nothing"
has "$out" "hooked-merge-main is already stale in these files" "…and reports gc's newer text as the default branch's own"
git -C "$R" config --unset core.hooksPath
git -C "$R" symbolic-ref --delete refs/remotes/origin/HEAD
gc_restores

# The other side of that merge: a re-audit branch brings the default branch in
# after gc moves again. Its commits are read along the side the merge is made
# on, which shows the re-render, so the re-render is renewed and not put back as
# the default branch commits it.
echo "# a hooked merge of the default branch renews a re-render that gc has moved past"
branch base readopt-merge-fork
mkdir -p "$R/assets/hooks"
cp "$HERE/../hooks/pre-commit" "$R/assets/hooks/pre-commit"
printf 'shared\n' > "$R/shared.md"
commit "carry the pre-commit hook and a file both sides edit"
branch readopt-merge-fork readopt-merge-main
edit_prompt beta "moved on the default branch"
render; printf 'the default branch\n' > "$R/shared.md"
commit "the default branch moves beta's prompt"
branch readopt-merge-fork readopt-merge
gc_moves
render; commit "re-audit: adopt the text gc moved"
printf 'the branch\n' > "$R/shared.md"
commit "the branch edits the shared file"
git -C "$R" symbolic-ref refs/remotes/origin/HEAD refs/heads/readopt-merge-main
git -C "$R" config core.hooksPath assets/hooks
gc_moves_again
if git -C "$R" merge -q --no-edit readopt-merge-main >/dev/null 2>&1; then bad "the merge was meant to conflict"
else ok "the re-audit branch's merge of the default branch conflicts"; fi
printf 'the branch and the default branch\n' > "$R/shared.md"; git -C "$R" add shared.md
out=$(cd "$R" && PATH="$STUB:$PATH" git commit -q --no-edit 2>&1); rc=$?
eq "$rc" 0 "the hooked commit that concludes the merge lands"
has "$(git -C "$R" show HEAD:generated/seed-audit/agents/claude.render.md)" "a line a still newer gc renders" \
    "…renewing the text the re-audit adopted, not the default branch's"
has "$(git -C "$R" show HEAD:generated/seed-audit/formulas/mol-gc.render.md 2>&1)" "a still newer gc" "…and the file it added"
has "$(git -C "$R" show HEAD:generated/seed-audit/agents/beta.render.md)" "moved on the default branch" "…beside the render the merge brings in"
has "$out" "renewed 2 file(s) a re-render of this branch adopted" "…saying what it renewed"
out=$(check_merge readopt-merge-main readopt-merge); rc=$?
eq "$rc" 0 "…so the merge gate holds nothing"
has "$out" "seed audit is current at the merge" "…and finds the merge current"
git -C "$R" config --unset core.hooksPath
git -C "$R" symbolic-ref --delete refs/remotes/origin/HEAD
gc_restores

# The default branch changes alpha's prompt, and a re-audit branch adopted gc's
# text in alpha's own page. Bringing the re-audit current conflicts in that
# page after one gc move, and the commit that concludes the merge writes it as
# rendered, with the default branch's change and gc's text both.
echo "# a hooked merge on a re-audit branch writes a page both sides changed as rendered"
branch base readopt-page-fork
mkdir -p "$R/assets/hooks"
cp "$HERE/../hooks/pre-commit" "$R/assets/hooks/pre-commit"
commit "carry the pre-commit hook"
branch readopt-page-fork readopt-page-main
edit_prompt alpha "moved on the default branch"
render; commit "the default branch moves alpha's prompt"
branch readopt-page-fork readopt-page
gc_moves; gc_moves_into alpha
render; commit "re-audit: adopt the text gc moved"
git -C "$R" symbolic-ref refs/remotes/origin/HEAD refs/heads/readopt-page-main
git -C "$R" config core.hooksPath assets/hooks
if git -C "$R" merge -q --no-edit readopt-page-main >/dev/null 2>&1; then bad "the merge was meant to conflict"
else ok "the re-audit branch's merge of the default branch conflicts"; fi
has "$(git -C "$R" diff --name-only --diff-filter=U)" "generated/seed-audit/agents/alpha.render.md" "…in the page both sides changed"
git -C "$R" checkout -q --ours generated/seed-audit/agents/alpha.render.md
git -C "$R" add -A
out=$(cd "$R" && PATH="$STUB:$PATH" git commit -q --no-edit 2>&1); rc=$?
eq "$rc" 0 "the hooked commit that concludes the merge lands"
alpha=$(git -C "$R" show HEAD:generated/seed-audit/agents/alpha.render.md)
has "$alpha" "moved on the default branch" "…writing alpha.render.md with the default branch's change"
has "$alpha" "a line gc renders into alpha" "…and the text the re-audit adopted"
out=$(check_merge readopt-page-main readopt-page); rc=$?
eq "$rc" 0 "…so the merge gate holds nothing"
has "$out" "seed audit is current at the merge" "…and finds the merge current"
git -C "$R" config --unset core.hooksPath
git -C "$R" symbolic-ref --delete refs/remotes/origin/HEAD
gc_restores

# With no gc to render with, the hook names the render to run instead, which
# shows the fork point it judges from without rendering anything.
echo "# with no gc, the hook names the render it would have run"
branch base hooked-no-gc
mkdir -p "$R/assets/hooks"
cp "$HERE/../hooks/pre-commit" "$R/assets/hooks/pre-commit"
printf 'shared\n' > "$R/shared.md"
commit "carry the pre-commit hook and a file both sides edit"
branch hooked-no-gc hooked-no-gc-base
edit_prompt beta "moved on the base"; printf 'the base\n' > "$R/shared.md"
commit "the base moves beta's prompt"
branch hooked-no-gc hooked-no-gc-head
git -C "$R" symbolic-ref refs/remotes/origin/HEAD refs/heads/base
git -C "$R" config core.hooksPath assets/hooks
edit_prompt alpha "moved on the head"; printf 'the head\n' > "$R/shared.md"
git -C "$R" add -A
out=$(cd "$R" && PATH="$(without_gc)" git commit -q -m "move alpha's prompt" 2>&1); rc=$?
eq "$rc" 0 "a hooked commit on a host with no gc lands"
has "$out" "render-seed-audit.sh --since $(git -C "$R" rev-parse base) && git add generated/seed-audit" \
    "…naming the render since the branch's fork point"
git -C "$R" symbolic-ref --delete refs/remotes/origin/HEAD
if git -C "$R" merge -q --no-edit hooked-no-gc-base >/dev/null 2>&1; then bad "the merge was meant to conflict"
else ok "a merge that conflicts in a checkout with no origin/HEAD"; fi
printf 'the head and the base\n' > "$R/shared.md"; git -C "$R" add shared.md
out=$(cd "$R" && PATH="$(without_gc)" git commit -q --no-edit 2>&1); rc=$?
eq "$rc" 0 "…is concluded by a hooked commit"
has "$out" "render-seed-audit.sh --since $(git -C "$R" rev-parse hooked-no-gc-base) && git add generated/seed-audit" \
    "…that names the render since the head the merge brings in, not since HEAD"
git -C "$R" config --unset core.hooksPath

# ------------------------------------------------ the shape that has to merge
#
# The gate above is only half of what the artifact owes the merge queue. A line
# that moves on every edit to one agent's prompt, committed beside lines that
# move for every other agent, collides two pull requests that touched two
# unrelated agents. Neighbouring agents are the case that loses: git needs one
# unchanged line between two changes, and adjacent rows leave none.
echo "# two branches that re-render two different agents merge"
two_branches() { # <suffix> <extra-line-writer> — returns 0 when the merge is clean
    local sfx="$1" extra="$2" a
    # The two branches have to MODIFY the extra lines, which means a base that
    # already carries them: two branches that each add them conflict as add/add
    # whatever the lines say.
    branch base "shape-base-$sfx"
    "$extra" "$R"; commit "the shape under test"
    for a in alpha beta; do
        branch "shape-base-$sfx" "edit-$a-$sfx"
        edit_prompt "$a" "moved by edit-$a"
        render; "$extra" "$R"
        commit "move and render $a"
    done
    git -C "$R" merge-tree --write-tree "edit-alpha-$sfx" "edit-beta-$sfx" >/dev/null 2>&1
}
no_extra() { :; }
add_size_rows() { local a; for a in alpha beta; do
    printf '| `%s` | %s |\n' "$a" "$(wc -c < "$1/generated/seed-audit/agents/$a.render.md" | tr -d ' ')" \
        >> "$1/generated/seed-audit/INDEX.md"; done; }

if two_branches shape no_extra; then ok "neighbouring agents re-rendered on two branches: the merge is clean"
else bad "two re-rendered agents collide — the artifact re-serializes the merge queue"; fi

# The control proves the fixture can fail: the same two branches, with a size
# row per agent added back to the index.
if two_branches control add_size_rows; then
    bad "control: per-agent size rows merged, so the case above proves nothing"
else ok "control: the per-agent size rows these two each moved conflict"; fi

# ------------------------------------------------------- the committed shape
echo "# the index carries composition only, and no manifest is written"
on base
idx="$(cat "$R/generated/seed-audit/INDEX.md")"
has "$idx" '- [`alpha`](agents/alpha.render.md)' "the index links each agent"
has "$idx" '| [`mol-x`](formulas/mol-x.render.md) | `city` |' "…and each formula, with its scope"
hasnt "$idx" '| bytes |' "…but carries no byte column"
hasnt "$idx" 'est. tokens' "…no token column"
hasnt "$idx" 'agents: ' "…no count line"
hasnt "$idx" 'SOURCES.txt' "…and names no manifest"
if [ -e "$R/generated/seed-audit/SOURCES.txt" ]; then bad "a render writes SOURCES.txt"
else ok "a render writes no SOURCES.txt"; fi

# A provider loads a file of a fixed name, such as CLAUDE.md, from a directory
# as instructions, and on a case-insensitive filesystem a render named for the
# builtin claude agent alone opens under that name. The stub lists that agent,
# so the tree base commits holds its render.
echo "# no render's file name is one an agent provider loads as instructions"
if [ -f "$R/generated/seed-audit/agents/claude.render.md" ]; then ok "the builtin claude agent renders to agents/claude.render.md"
else bad "the builtin claude agent has no render at agents/claude.render.md"; fi
folded="$(find "$R/generated/seed-audit" -type f -print | sed 's|.*/||' | tr '[:upper:]' '[:lower:]' \
    | grep -x -E 'claude\.md|agents\.md|gemini\.md')"
eq "$folded" "" "…and no file in the tree folds to CLAUDE.md, AGENTS.md or GEMINI.md"

# ----------------------------------------------------------------- the sizes
echo "# --sizes prints each render's bytes and tokens, and commits nothing"
on fresh
out=$(PATH="$STUB:$PATH" bash "$R/assets/scripts/render-seed-audit.sh" --sizes --jobs 1 2>&1); rc=$?
eq "$rc" 0 "--sizes exits 0"
has "$out" '| `alpha` | 36 | 9 |' "…printing each agent's bytes and estimated tokens"
has "$out" '| `mol-x` | 18 | 4 |' "…and each formula's"
has "$out" '| **total** | 18 | 4 |' "…with the total for each kind"
eq "$(git -C "$R" status --porcelain)" "" "…and leaves the working tree as it was"

echo "# --sizes <rev> prints the change since that revision"
out=$(PATH="$STUB:$PATH" bash "$R/assets/scripts/render-seed-audit.sh" --sizes base --jobs 1 2>&1); rc=$?
eq "$rc" 0 "--sizes <rev> exits 0"
has "$out" 'change since base' "…naming the revision"
has "$out" '| `alpha` | 36 | 9 | +19 | +5 |' "…with the change on the row that moved"
has "$out" '| `beta` | 16 | 4 | 0 | 0 |' "…and none on the row that did not"
on added
out=$(PATH="$STUB:$PATH" bash "$R/assets/scripts/render-seed-audit.sh" --sizes base --jobs 1 2>&1); rc=$?
has "$out" '| `gamma` (added) | 17 | 4 | +17 | +4 |' "an agent the base lacks is marked added"
on removed
out=$(PATH="$STUB:$PATH" bash "$R/assets/scripts/render-seed-audit.sh" --sizes base --jobs 1 2>&1); rc=$?
has "$out" '| `beta` (removed) | 0 | 0 | -16 | -4 |' "…and one the head lacks, removed"
out=$(PATH="$STUB:$PATH" bash "$R/assets/scripts/render-seed-audit.sh" --sizes no-such-rev 2>&1); rc=$?
eq "$rc" 2 "--sizes against a revision that names nothing exits 2"
has "$out" "names no commit" "…and says so"

# ------------------------------------------------ the renderer's cwd hermeticity
#
# gcq is the one chokepoint every gc call passes through. `env -i` scrubs the
# environment but not the working directory, and `gc` discovers a city by walking
# up from cwd, so a render invoked from a worktree nested inside the live city
# could resolve that city rather than the synthetic one. The wrapper pins cwd to
# the synthetic city to close that path. The wrapper runs here as the script
# defines it, from another directory, against a gc stub that reports the
# directory, the arguments and whether a caller's variable reached it.
echo "# gcq pins cwd so the render cannot inherit a city from the caller's cwd"
gcq_body="$(sed -n '/^gcq() {/,/^}/p' "$SUT")"
mkdir -p "$TMP/gcq/city" "$TMP/gcq/bin" "$TMP/gcq/elsewhere"
cat > "$TMP/gcq/bin/gc" <<'STUB'
#!/usr/bin/env bash
printf 'cwd=%s\nargs=%s\nleak=%s\n' "$(pwd -P)" "$*" "${GCQ_LEAK:-}"
STUB
chmod +x "$TMP/gcq/bin/gc"
gcq_out="$(cd "$TMP/gcq/elsewhere" && CITY="$TMP/gcq/city" PATH="$TMP/gcq/bin:$PATH" GCQ_LEAK=1 \
  bash -c "$gcq_body"$'\ngcq config show' 2>&1)"
eq "$(grep '^cwd=' <<< "$gcq_out")" "cwd=$(cd "$TMP/gcq/city" && pwd -P)" "gcq runs gc from the synthetic city, not the invoking cwd"
eq "$(grep '^leak=' <<< "$gcq_out")" "leak=" "gcq still scrubs the environment"
eq "$(grep '^args=' <<< "$gcq_out")" "args=--city $TMP/gcq/city config show" "gcq still names the synthetic city explicitly"

# ------------------------------------------------ the hook install's refusal
#
# core.hooksPath replaces .git/hooks rather than layering onto it, so the install
# refuses while a hand-installed hook sits there. The listing that finds one has
# to work under BSD find as well as GNU find: a listing that comes back empty
# reads as "no hooks" and shadows the hook it was meant to protect. Run from the
# repo root, the way the install is run.
echo "# --install-hook refuses to shadow a hand-installed hook"
H="$TMP/hooked"
mkdir -p "$H"
printf 'name = "fixture"\n' > "$H/pack.toml"
git -C "$H" init -q
mkdir -p "$H/.git/hooks"
printf '#!/bin/sh\n' > "$H/.git/hooks/pre-commit.sample"
printf '#!/bin/sh\nexit 0\n' > "$H/.git/hooks/pre-push"
chmod +x "$H/.git/hooks/pre-push"
out=$(cd "$H" && bash "$SUT" --root "$H" --install-hook 2>&1); rc=$?
eq "$rc" 2 "a hand-installed hook refuses the install"
has "$out" "pre-push" "…and the refusal names it"
hasnt "$out" "pre-commit.sample" "…but not a sample git ships"
eq "$(git -C "$H" config --get core.hooksPath)" "" "…and core.hooksPath is left unset"
rm "$H/.git/hooks/pre-push"
# A find that fails stands in for any listing that cannot see the directory.
mkdir -p "$TMP/failing-find"
printf '#!/bin/sh\necho "find: listing refused" >&2\nexit 1\n' > "$TMP/failing-find/find"
chmod +x "$TMP/failing-find/find"
out=$(cd "$H" && PATH="$TMP/failing-find:$PATH" bash "$SUT" --root "$H" --install-hook 2>&1); rc=$?
eq "$rc" 2 "a hook listing that fails refuses the install"
has "$out" "hand-installed hooks there cannot be ruled out" "…and says why"
eq "$(git -C "$H" config --get core.hooksPath)" "" "…and core.hooksPath is still unset"
out=$(cd "$H" && bash "$SUT" --root "$H" --install-hook 2>&1); rc=$?
eq "$rc" 0 "control: with only a sample hook left, the install proceeds"
eq "$(git -C "$H" config --get core.hooksPath)" "assets/hooks" "…and points core.hooksPath at assets/hooks"

# ------------------------------------------------ the builtin-fallback guard
#
# An agent this pack owns that renders the builtin worker prompt fails the render,
# while a builtin-provider agent may render it. Which agents the pack owns comes
# from its agent.toml files and from the imports that bind its pack, and the
# agent list has to come out the same under BSD and GNU find: an empty list holds
# no agent to the rule.
echo "# a pack agent that renders the builtin worker prompt fails the render"
P="$TMP/render-pack"
mkdir -p "$P/agents/alpha" "$P/formulas"
printf 'name = "fixture"\n' > "$P/pack.toml"
printf 'name = "alpha"\n' > "$P/agents/alpha/agent.toml"
printf 'formula = "mol-fixture"\n' > "$P/formulas/mol-fixture.toml"
render_stub() { PATH="$STUB:$PATH" bash "$SUT" --root "$P" --out "$TMP/render-out" --jobs 1 2>&1; }

printf '# alpha doctrine\n' > "$P/agents/alpha/prompt.template.md"
out=$(render_stub); rc=$?
eq "$rc" 0 "control: the pack agent renders its own doctrine and the builtin claude its builtin prompt"
printf '%s\n' "$BUILTIN_WORKER" > "$P/agents/alpha/prompt.template.md"
out=$(render_stub); rc=$?
eq "$rc" 2 "the pack agent rendering the builtin worker prompt fails the render"
has "$out" "FAILED agent alpha (rendered a builtin fallback prompt" "…and names the agent and the reason"
hasnt "$out" "FAILED agent claude" "…while claude, which the pack does not own, still passes"

# ------------------------------------------------ the throwaway city's spellings
#
# The city is built under TMPDIR, and gc prints it under the path it resolves
# rather than the one it was handed. A TMPDIR ending in a slash (macOS sets one),
# one spelled by its physical path (/private/var on macOS), and one reached
# through a symlink must each render the tree a plain TMPDIR renders. Otherwise
# the random scratch path lands in the render, and --check calls the tree stale
# straight after the render that wrote it.
echo "# the city's path is substituted however TMPDIR spells it"
D="$(cd "$TMP" && pwd)/scratch"
mkdir -p "$D"
ln -s "$D" "$TMP/scratch-link"
render_under() { # <TMPDIR> <out>
    TMPDIR="$1" PATH="$STUB:$PATH" bash "$SUT" --root "$P" --out "$2" --jobs 1 2>&1
}
printf '# alpha doctrine\ncity: @@CITY@@/city.toml\n' > "$P/agents/alpha/prompt.template.md"
out=$(render_under "$D" "$TMP/city-plain"); rc=$?
eq "$rc" 0 "control: a render under a plain TMPDIR succeeds"
has "$(cat "$TMP/city-plain/agents/alpha.render.md" 2>/dev/null)" "city: [[CITY-ROOT]]/city.toml" \
    "…and substitutes the city's path"
for spelling in "a trailing slash|$D/" "its physical path|$(cd "$D" && pwd -P)" \
        "a symlink|$TMP/scratch-link"; do
    out=$(render_under "${spelling#*|}" "$TMP/city-other"); rc=$?
    eq "$rc" 0 "a TMPDIR spelled with ${spelling%%|*} renders"
    if diff -r "$TMP/city-plain" "$TMP/city-other" > /dev/null 2>&1; then
        ok "…the same tree as the plain TMPDIR"
    else
        bad "…a tree that differs from the plain TMPDIR's: $(diff -r "$TMP/city-plain" "$TMP/city-other" 2>&1 | head -4)"
    fi
    rm -rf "$TMP/city-other"
done

echo "# a spelling of the city that no needle names fails the render"
printf '# alpha doctrine\ncity: @@FOREIGN@@/city.toml\n' > "$P/agents/alpha/prompt.template.md"
out=$(render_under "$D" "$TMP/city-foreign"); rc=$?
eq "$rc" 2 "a city path that survives the substitution fails the render"
has "$out" "FAILED agent alpha (the throwaway city path survived normalization)" "…naming the agent"
has "$out" "city: /elsewhere/" "…and quoting the line that carries the path"
if [ -e "$TMP/city-foreign" ]; then bad "…but it wrote a tree anyway"; else ok "…and writes no tree"; fi

# ------------------------------------------------ a byte count, however wc pads it
#
# BSD wc pads its count with leading blanks and GNU wc prints it bare. The
# stand-in pads on either host, so the case exercises the BSD shape under GNU
# too, and the row assertion holds on a host whose own wc pads.
echo "# a padded wc count reaches the sizes table as the bare number"
mkdir -p "$TMP/padding-wc"
cat > "$TMP/padding-wc/wc" <<STUB
#!/usr/bin/env bash
printf '%8s\n' "\$("$(command -v wc)" "\$@" | tr -d ' ')"
STUB
chmod +x "$TMP/padding-wc/wc"
printf '# alpha doctrine\n' > "$P/agents/alpha/prompt.template.md"
host=$(TMPDIR="$D" PATH="$STUB:$PATH" bash "$SUT" --root "$P" --sizes --jobs 1 2>&1); rc=$?
eq "$rc" 0 "control: --sizes with the host's wc succeeds"
padded=$(TMPDIR="$D" PATH="$TMP/padding-wc:$STUB:$PATH" bash "$SUT" --root "$P" --sizes --jobs 1 2>&1); rc=$?
eq "$rc" 0 "--sizes with a padding wc succeeds"
has "$padded" '| `alpha` | 17 | 4 |' "…and its row carries the bare byte count"
eq "$padded" "$host" "…the same table as the host's wc prints"

# ------------------------------------------------ a name two packs share
#
# Two packs that each ship an agent called dog give the city two agents under one
# bare name. gc qualifies each by the import that bound its pack, and only the
# qualified names say which dog is meant: a gc that refuses the bare name fails a
# render that primes it, and one that does not renders whichever agent comes
# first. The stub refuses the bare name the way gc does.
#
# No file of the pack under test describes a second pack's agents, so these
# cases run against a stub of their own. It receives no environment through the
# render's env -i, so it reads every answer from files: the composed config, the
# agent list, and what each name primes to or the refusal it draws. Every prompt
# it primes passes through the shared stub's spell-city filter.
NAMES="$TMP/stub-names"
mkdir -p "$NAMES/prime"
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$NAMES/gc" <<STUB
[ "\${1:-}" = --city ] && shift 2
case "\$1 \${2:-}" in
    "config show")  cat "$NAMES/config.txt" ;;
    "agent list")   cat "$NAMES/agents.json" ;;
    "formula list") printf 'mol-fixture\n' ;;
    "formula show") printf '# mol-fixture\n' ;;
    "prime "?*)     f="$NAMES/prime/\$(printf '%s' "\$2" | tr / :)"
                    if [ -f "\$f" ]; then "$STUB/spell-city" < "\$f"; exit; fi
                    [ -f "\$f.err" ] && cat "\$f.err" >&2
                    exit 1 ;;
    *)              exit 1 ;;
esac
STUB
chmod +x "$NAMES/gc"
render_names() { PATH="$NAMES:$PATH" bash "$SUT" --root "$P" --out "$TMP/render-out" --jobs 1 2>&1; }
# The composed config imports this pack as "fixture" and a second pack as
# "other", then declares the given rigs in order. The fixture source is the pack
# root the way the render resolves it, which gc prints back as given. The other
# pack's path extends that root's spelling, so only a match on the whole path
# component keeps it from reading as this pack's.
stub_config() {
    local root r
    root="$(cd "$P" && pwd)"
    { printf '[imports]\n[imports.fixture]\nsource = "%s"\n' "$root"
      printf '[imports.other]\nsource = "%s-other"\n' "$root"
      for r in "$@"; do printf '\n[[rigs]]\nname = "%s"\n' "$r"; done
    } > "$NAMES/config.txt"
}
stub_agents() { local IFS=,; printf '{"agents":[%s]}\n' "$*" > "$NAMES/agents.json"; }
stub_prime() { local f; f="$NAMES/prime/$(printf '%s' "$1" | tr / :)"; rm -f "$f.err"; printf '%s\n' "$2" > "$f"; }
stub_refuse() { local f; f="$NAMES/prime/$(printf '%s' "$1" | tr / :)"; rm -f "$f"; printf '%s\n' "$2" > "$f.err"; }

stub_config
echo "# a name two packs share renders each agent under its qualified name"
mkdir -p "$P/agents/dog"
printf 'name = "dog"\n' > "$P/agents/dog/agent.toml"
printf '# fixture dog doctrine\n' > "$P/agents/dog/prompt.template.md"
DOGS_REFUSED='gc prime: agent "dog" is ambiguous: matches fixture.dog, other.dog; use a qualified name'
stub_prime alpha '# alpha doctrine'
stub_agents '{"name":"alpha","qualified_name":"fixture.alpha"}' \
    '{"name":"dog","qualified_name":"fixture.dog"}' '{"name":"dog","qualified_name":"other.dog"}'
stub_refuse dog "$DOGS_REFUSED"
stub_prime fixture.dog '# fixture dog doctrine'
stub_prime other.dog '# other dog doctrine'
PATH="$NAMES:$PATH" gc prime dog --strict >/dev/null 2>&1; rc=$?
eq "$rc" 1 "control: the bare name is refused, so a render that primes it fails"
out=$(render_names); rc=$?
eq "$rc" 0 "a render that primes each agent by its qualified name succeeds"
eq "$(cat "$TMP/render-out/agents/fixture.dog.render.md" 2>/dev/null)" "# fixture dog doctrine" \
    "this pack's dog is filed as fixture.dog"
eq "$(cat "$TMP/render-out/agents/other.dog.render.md" 2>/dev/null)" "# other dog doctrine" \
    "…and the other pack's as other.dog"
eq "$(cd "$TMP/render-out/agents" && printf '%s ' *)" "alpha.render.md fixture.dog.render.md other.dog.render.md " \
    "…and no file claims the bare name"
has "$(cat "$TMP/render-out/INDEX.md" 2>/dev/null)" '- [`other.dog`](agents/other.dog.render.md)' \
    "INDEX lists each agent under its qualified name"

echo "# the builtin-fallback guard holds this pack's copy of a shared name, not the other's"
stub_prime fixture.dog "$BUILTIN_WORKER"
out=$(render_names); rc=$?
eq "$rc" 2 "this pack's dog rendering the builtin worker prompt fails the render"
has "$out" "FAILED agent fixture.dog (rendered a builtin fallback prompt" "…naming it by its qualified name"
stub_prime fixture.dog '# fixture dog doctrine'
stub_prime other.dog "$BUILTIN_WORKER"
out=$(render_names); rc=$?
eq "$rc" 0 "the other pack's dog may render it, though that pack's path extends this one's"

echo "# an agent this pack defines that renders only from another pack's copy fails the render"
stub_prime other.dog '# other dog doctrine'
stub_agents '{"name":"alpha","qualified_name":"fixture.alpha"}' '{"name":"dog","qualified_name":"other.dog"}'
stub_prime dog '# other dog doctrine'
out=$(render_names); rc=$?
eq "$rc" 2 "this pack's dog absent beside the other pack's fails the render"
has "$out" "composes only under another" "…saying why"
has "$out" "  dog" "…and naming the agent"

echo "# a rig-scoped name two packs share renders the copy in the rig declared first"
mkdir -p "$P/agents/worker"
printf 'name = "worker"\n' > "$P/agents/worker/agent.toml"
printf '# fixture worker doctrine\n' > "$P/agents/worker/prompt.template.md"
stub_config r2 r1
stub_refuse dog "$DOGS_REFUSED"
stub_refuse worker 'gc prime: agent "worker" is ambiguous: matches r1/fixture.worker, r1/other.worker, r2/fixture.worker, r2/other.worker; use a qualified name'
stub_agents '{"name":"alpha","qualified_name":"fixture.alpha"}' \
    '{"name":"dog","qualified_name":"fixture.dog"}' '{"name":"dog","qualified_name":"other.dog"}' \
    '{"name":"worker","qualified_name":"r1/fixture.worker","dir":"r1"}' \
    '{"name":"worker","qualified_name":"r1/other.worker","dir":"r1"}' \
    '{"name":"worker","qualified_name":"r2/fixture.worker","dir":"r2"}' \
    '{"name":"worker","qualified_name":"r2/other.worker","dir":"r2"}'
stub_prime r1/fixture.worker '# fixture worker in r1'
stub_prime r2/fixture.worker '# fixture worker in r2'
stub_prime r1/other.worker '# other worker in r1'
stub_prime r2/other.worker '# other worker in r2'
out=$(render_names); rc=$?
eq "$rc" 0 "a rig-scoped shared name renders"
eq "$(cat "$TMP/render-out/agents/fixture.worker.render.md" 2>/dev/null)" "# fixture worker in r2" \
    "…this pack's agent from r2, which is declared first though r1 sorts first"
eq "$(cat "$TMP/render-out/agents/other.worker.render.md" 2>/dev/null)" "# other worker in r2" \
    "…and the other pack's agent the same way"

echo
echo "passed: $PASS  failed: $FAIL"
[ "$FAIL" -eq 0 ]
