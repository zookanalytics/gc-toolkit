#!/usr/bin/env bash
# Hermetic test for assets/scripts/learning-recurrence.sh — the
# feedback-learning loop's recurrence metric. Stubbed gc; no live city, Dolt,
# or network. Fixture timestamps are computed from `now` so the windows stay
# meaningful whenever the suite runs.
# It also holds the review rubric this checkout ships: every anchor in the
# correctness method's rubric ledger names a dimension of its What to check list,
# the method itself carries no anchor, and the inventory reads them all. And it
# holds the fragment carriers this checkout ships: each anchor keeps its sources
# in a template comment, which the render drops, and the inventory reads every
# anchor in them.
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SUT="$HERE/learning-recurrence.sh"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-learning-recurrence-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

PASS=0; FAIL=0
ok()  { PASS=$((PASS + 1)); echo "ok   - $1"; }
bad() { FAIL=$((FAIL + 1)); echo "FAIL - $1"; }
eq()  { if [ "$1" = "$2" ]; then ok "$3"; else bad "$3 (got '$1' want '$2')"; fi; }
has()   { if grep -qF -- "$2" <<< "$1"; then ok "$3"; else bad "$3 (missing '$2')"; fi; }
hasnt() { if grep -qF -- "$2" <<< "$1"; then bad "$3 (found '$2')"; else ok "$3"; fi; }

ago()     { jq -nr --argjson t "$(( $(date -u +%s) - $1 * 86400 ))" '$t | todate'; }
day_ago() { jq -nr --argjson t "$(( $(date -u +%s) - $1 * 86400 ))" '$t | strftime("%Y-%m-%d")'; }

# --- stub gc --------------------------------------------------------------
BIN="$TMP/bin"; mkdir -p "$BIN"
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$BIN/gc" <<'STUB'
set -u
case "${1:-}" in
  rig)
    [ -n "${STUB_RIGS_EMPTY:-}" ] && { echo '{"rigs":[]}'; exit 0; }
    cat "${STUB_RIGS:?}" ;;
  bd)
    shift
    # gc's own handling of the store a call names (gc-bd.stub.sh): one named
    # by path is refused, a rig is its row's path and the city its folder.
    "$STUB_GC_BD" refuse "$@" || exit 1
    printf '%s\n' "$*" >> "${STUB_BD_LOG:-/dev/null}"
    store=""
    while [ $# -gt 0 ]; do
      case "$1" in
        --rig=*) store=$(jq -r --arg n "${1#--rig=}" '[.rigs[]? | select(.name == $n and .hq != true) | .path] | .[0] // empty' "$STUB_RIGS") ;;
        --city=*) store="${1#--city=}" ;;
        list)    : ;;
      esac
      shift || true
    done
    case "$store" in
      */"$STUB_BROKEN_RIG".json|"$STUB_BROKEN_RIG") echo 'bd: store unreachable' >&2; exit 1 ;;
    esac
    [ -r "$store" ] && cat "$store" || echo '[]' ;;
  *) exit 0 ;;
esac
STUB
chmod +x "$BIN/gc"
export PATH="$BIN:$PATH"
export STUB_STORE_DIR="$TMP/stores"; mkdir -p "$STUB_STORE_DIR"
export STUB_BROKEN_RIG="__none__"
export STUB_GC_BD="$HERE/gc-bd.stub.sh" STUB_BD_LOG="$TMP/bd.log"

# `gc rig list --json` returns an OBJECT whose HQ entry, which carries hq, gc bd
# names only by the city's folder; the stub keeps that shape so the script's
# own reader is exercised. beta stands for the city's own store.
cat > "$TMP/rigs.json" <<JSON
{"rigs":[{"name":"alpha","path":"$STUB_STORE_DIR/alpha.json"},
         {"name":"beta","path":"$STUB_STORE_DIR/beta.json","hq":true}]}
JSON
export STUB_RIGS="$TMP/rigs.json"

# Both writers (mol-feedback-miner, the file-feedback-observations fragment)
# create with `-l observation` AND stamp task_kind=observation, so the fixture
# carries both. `mislabelled` drops the metadata to stand for the beads the
# label alone sweeps in.
obs() { # id created_at provenance category pattern source [given_at]
  jq -nc --arg id "$1" --arg c "$2" --arg p "$3" --arg cat "$4" --arg pat "$5" --arg s "$6" --arg g "${7:-}" \
    '{id:$id, created_at:$c, metadata:({task_kind:"observation", "obs.provenance":$p, "obs.category":$cat, "obs.distilled":$pat, "obs.source":$s}
                                       + (if $g == "" then {} else {"obs.given_at":$g} end))}'
}
mislabelled() { # id created_at category — carries the label, not the kind
  jq -nc --arg id "$1" --arg c "$2" --arg cat "$3" \
    '{id:$id, created_at:$c, metadata:{"obs.provenance":("prov-" + $id), "obs.category":$cat}}'
}

# alpha: one pattern drawing an event before its rule's adoption and three
# after it, one singleton, one post double-captured and not judged yet, and
# one whole-turn provenance whose corrections the distiller put in two
# patterns, with another capture of that turn it has not judged yet.
{
  obs a1 "$(ago 80)"  "pr:o/r#1:comment:1" doc-venue tk-pat1   self
  obs a2 "$(ago 10)"  "pr:o/r#2:comment:2" doc-venue tk-pat1   miner
  obs a3 "$(ago 3)"   "pr:o/r#3:comment:3" doc-venue tk-pat1   operator
  obs a4 "$(ago 5)"   "bead:x:turn:1"      lone-slug ""        self
  obs a5 "$(ago 4)"   "pr:o/r#9:comment:9" dup-slug  ""        self
  obs a6 "$(ago 4)"   "pr:o/r#9:comment:9" dup-slug  ""        miner
  obs a7 "$(ago 6)"   "bead:y:turn:2"      turn-one  tk-pat1   self
  obs a8 "$(ago 6)"   "bead:y:turn:2"      turn-two  tk-pat2   self
  obs a9 "$(ago 6)"   "bead:y:turn:2"      turn-one  ""        miner
} | jq -s . > "$STUB_STORE_DIR/alpha.json"

# beta: one older event the distiller has not judged.
{
  obs b1 "$(ago 45)" "pr:o/r#4:comment:4" doc-venue "" miner
} | jq -s . > "$STUB_STORE_DIR/beta.json"

# --- fixture pack checkout ------------------------------------------------
REPO="$TMP/repo"; mkdir -p "$REPO/template-fragments" "$REPO/docs"
ADOPTED=$(day_ago 30)
UPDATED=$(day_ago 2)
# A fragment carrier's anchor is its marker line, the entry's sources and dates
# in a template comment beside the marker, as the shipped carriers write it.
cat > "$REPO/template-fragments/learned-conventions-polecat.template.md" <<MD
{{ define "learned-conventions-polecat" }}
{{/* A note: each anchor holds src:<refs> adopted:<date> in a template comment. */ -}}
<!-- rule:tk-pat1 -->{{/* src:audit:tk-test adopted:$ADOPTED */}}
- A rule whose pattern bead keeps collecting evidence after adoption.
<!-- rule:tk-quiet -->{{/* src:audit:tk-test, bead:tk-test (operator) adopted:$ADOPTED updated:$UPDATED */}}
- A rule nothing has recurred against.
{{ end }}
MD
cat > "$REPO/template-fragments/operator-profile.template.md" <<MD
{{ define "operator-profile" }}
{{/* src:pr:#465:review:r1 (operator feedback) adopted:2026-08-25 */ -}}
- An entry with no pattern-bead anchor, so recurrence cannot be attributed.
{{ end }}
MD
# The review-rubric carrier anchors in a ledger beside the correctness method,
# not in the method a reviewer reads, so the inventory reads the ledger and
# never the method.
mkdir -p "$REPO/skills/review-correctness"
cat > "$REPO/skills/review-correctness/rubric-ledger.md" <<MD
    <!-- rule:<pattern-bead> src:<refs> adopted:<date> --> <dimension>
    <!-- rule:tk-rub1 src:audit:tk-test adopted:$ADOPTED --> Contract
MD
cat > "$REPO/skills/review-correctness/SKILL.md" <<MD
<!-- rule:tk-instray src:audit:tk-test adopted:$ADOPTED -->
- **Contract** — a dimension.
MD

# --- 1. inventory ---------------------------------------------------------
INV=$(cd "$REPO" && "$SUT" --inventory --repo "$REPO" 2>&1)
eq "$(grep -c . <<< "$INV")" "4" "inventory lists one row per adopted entry"
hasnt "$INV" 'rule:<pattern-bead>' "inventory skips the seeded placeholder anchor"
hasnt "$INV" 'A note:' "a template comment that names the format is no entry"
has "$INV" "tk-pat1" "inventory extracts the pattern bead from a rule: anchor"
has "$INV" "learned-conventions-polecat.template.md	tk-quiet	$ADOPTED	" "an anchor's adoption date is read beside its updated: date"
has "$INV" "operator-profile.template.md	-	2026-08-25" "an anchor with no rule: field reports '-' rather than guessing"
has "$INV" "skills/review-correctness/rubric-ledger.md	tk-rub1" "the review-rubric ledger is inventoried beside the fragment carriers"
hasnt "$INV" "tk-instray" "the correctness method itself is not inventoried"

# --- 2. report over the fixture corpus ------------------------------------
J=$("$SUT" --repo "$REPO" --window-days 30 --json 2>&1)
eq "$(jq -r '.corpus.observations' <<< "$J")" "10" "every observation across both stores is read"
eq "$(jq -r '.corpus.events_after_dedup' <<< "$J")" "9" "two captures of one post the distiller has not judged are one event"
eq "$(jq -r '.corpus.stores' <<< "$J")" "2" "both stores counted"
has "$(cat "$TMP/bd.log")" "--rig=alpha list" "a rig's store is read by its name"
has "$(cat "$TMP/bd.log")" "--city=$STUB_STORE_DIR/beta.json list" "the city's own store is read by its folder"

# a2, a3 and a7 carry obs.distilled=tk-pat1 after the adoption date, a1 before it.
eq "$(jq -r '[.post_adoption.rules[] | select(.pattern=="tk-pat1")] | .[0].since_adoption' <<< "$J")" "3" \
   "recurrence after adoption attributes events through obs.distilled"
eq "$(jq -r '[.post_adoption.rules[] | select(.pattern=="tk-quiet")] | .[0].since_adoption' <<< "$J")" "0" \
   "a rule with no matching observations scores zero, not null"
eq "$(jq -r '.post_adoption.adopted_total' <<< "$J")" "4" "every adopted entry is inventoried"
eq "$(jq -r '.post_adoption.measurable' <<< "$J")" "3" "an entry without a pattern anchor is not counted as measurable"
eq "$(jq -r '.post_adoption.window_attribution.events' <<< "$J")" "7" "coverage is read over the window's events"
eq "$(jq -r '.post_adoption.window_attribution.attributed' <<< "$J")" "4" "and counts those the distiller attributed"

# --- 2a. task_kind decides, the label only narrows ------------------------
# `-l observation` is a listing narrowing, not the discriminator: the label is
# free-text and any bead may carry it. A bead without task_kind=observation is
# not an observation, and admitting it would inflate the corpus the coverage
# is read over.
mkdir -p "$TMP/stores2a"
{
  obs         k1 "$(ago 5)" "pr:o/r#30:comment:30" real-slug tk-pat1 self
  mislabelled k2 "$(ago 4)" impostor-slug
} | jq -s . > "$TMP/stores2a/alpha.json"
cat > "$TMP/rigs2a.json" <<JSON
{"rigs":[{"name":"alpha","path":"$TMP/stores2a/alpha.json"}]}
JSON
K=$(STUB_RIGS="$TMP/rigs2a.json" "$SUT" --repo "$REPO" --window-days 30 --json 2>&1)
eq "$(jq -r '.corpus.observations' <<< "$K")" "1" \
   "a bead carrying the label but not task_kind=observation is not an observation"

# --- 2a2. one post read twice, under two slugs ----------------------------
# The miner files every outside review post under outside-review, and a
# self-report of the same post mints a slug of its own. Once the distiller
# puts both captures in one pattern they are one event, which keeps the
# earlier capture's time, so a post first captured before adoption and read
# again after it is not recurrence.
mkdir -p "$TMP/stores2o"
{
  obs o1 "$(ago 6)"  "pr:o/r#42:review:42"  outside-review     tk-pat1 miner
  obs o2 "$(ago 5)"  "pr:o/r#42:review:42"  split-the-function tk-pat1 self
  obs o3 "$(ago 40)" "pr:o/r#43:comment:43" guard-empty-input  tk-pat1 self
  obs o4 "$(ago 2)"  "pr:o/r#43:comment:43" outside-review     tk-pat1 miner
  obs o5 "$(ago 4)"  "pr:o/r#44:comment:44" outside-review     ""      miner
} | jq -s . > "$TMP/stores2o/alpha.json"
cat > "$TMP/rigs2o.json" <<JSON
{"rigs":[{"name":"alpha","path":"$TMP/stores2o/alpha.json"}]}
JSON
O=$(STUB_RIGS="$TMP/rigs2o.json" "$SUT" --repo "$REPO" --window-days 30 --json 2>&1)
eq "$(jq -r '.corpus.events_after_dedup' <<< "$O")" "3" "a post read twice and put in one pattern is one event"
eq "$(jq -r '[.post_adoption.rules[] | select(.pattern=="tk-pat1")] | .[0].since_adoption' <<< "$O")" "1" \
   "so it recurs once, and the post first captured before adoption does not recur"

# --- 2a3. an event is dated by when its feedback was given ----------------
# The miner records each post's own time, and a capture can run days after
# the post. Every fixture rule was adopted 30 days ago, so each counts from 29
# days ago, and each rule here holds one way of dating an event.
mkdir -p "$TMP/stores2g"
{
  obs g1 "$(ago 5)"  "pr:o/r#50:comment:50" outside-review   tk-pat1  miner "$(ago 40)"
  obs g2 "$(ago 5)"  "pr:o/r#51:comment:51" outside-review   tk-pat1  miner "$(ago 10)"
  obs g3 "$(ago 20)" "pr:o/r#52:comment:52" guard-the-input  tk-quiet self
  obs g4 "$(ago 3)"  "pr:o/r#52:comment:52" outside-review   tk-pat2  miner "$(ago 33)"
  obs g5 "$(ago 6)"  "pr:o/r#53:comment:53" name-the-commit  tk-quiet self
  obs g6 "$(ago 7)"  "pr:o/r#54:comment:54" outside-review   tk-rub1  miner "not-a-time"
} | jq -s . > "$TMP/stores2g/alpha.json"
cat > "$TMP/rigs2g.json" <<JSON
{"rigs":[{"name":"alpha","path":"$TMP/stores2g/alpha.json"}]}
JSON
G=$(STUB_RIGS="$TMP/rigs2g.json" "$SUT" --repo "$REPO" --window-days 30 --json 2>&1)
eq "$(jq -r '[.post_adoption.rules[] | select(.pattern=="tk-pat1")] | .[0].since_adoption' <<< "$G")" "1" \
   "a post given before adoption and captured after it does not recur, and one given after it does"
eq "$(jq -r '[.post_adoption.rules[] | select(.pattern=="tk-quiet")] | .[0].since_adoption' <<< "$G")" "1" \
   "a capture that records no time takes its post's from another capture, and keeps its own where none records one"
eq "$(jq -r '[.post_adoption.rules[] | select(.pattern=="tk-rub1")] | .[0].since_adoption' <<< "$G")" "1" \
   "a time that does not parse leaves the event dated by its capture"
eq "$(jq -r '.post_adoption.window_attribution.events' <<< "$G")" "3" \
   "the window holds the events whose feedback was given in it"

# --- 2b. one provenance key, several corrections --------------------------
# A whole-turn provenance (bead:<id>:turn:<date>) covers every correction made
# in that turn. Its corrections in two patterns are an event in each, two of
# them in one pattern are one event there, and a capture the distiller has not
# judged stands apart until it does.
mkdir -p "$TMP/stores4"
{
  obs t1 "$(ago 5)" "bead:z:turn:9" cat-one   tk-pat1  self
  obs t2 "$(ago 5)" "bead:z:turn:9" cat-two   tk-quiet self
  obs t3 "$(ago 5)" "bead:z:turn:9" cat-three tk-pat1  self
  obs t4 "$(ago 4)" "bead:z:turn:9" cat-one   ""       miner
} | jq -s . > "$TMP/stores4/alpha.json"
cat > "$TMP/rigs4.json" <<JSON
{"rigs":[{"name":"alpha","path":"$TMP/stores4/alpha.json"}]}
JSON
D=$(STUB_RIGS="$TMP/rigs4.json" "$SUT" --repo "$REPO" --window-days 30 --json 2>&1)
eq "$(jq -r '.corpus.observations' <<< "$D")" "4" "all four captures are read"
eq "$(jq -r '.corpus.events_after_dedup' <<< "$D")" "3" \
   "one turn is an event in each pattern its corrections fall in, and in the unjudged set"
eq "$(jq -r '[.post_adoption.rules[] | select(.pattern=="tk-pat1")] | .[0].since_adoption' <<< "$D")" "1" \
   "two corrections of one turn in one pattern recur once"
eq "$(jq -r '[.post_adoption.rules[] | select(.pattern=="tk-quiet")] | .[0].since_adoption' <<< "$D")" "1" \
   "and its correction in another pattern recurs there"

# --- 2c. a date-only anchor does not count its own adoption day -----------
# The distiller stamps consumed observations when it files the proposal, so
# same-day evidence predates the merge as often as it follows it.
REPO2="$TMP/repo2"; mkdir -p "$REPO2/template-fragments"
TODAY=$(date -u +%Y-%m-%d)
TWO_DAYS_AGO=$(day_ago 2)
cat > "$REPO2/template-fragments/learned-conventions-polecat.template.md" <<MD
{{ define "learned-conventions-polecat" }}
<!-- rule:tk-today -->{{/* src:audit:tk-test adopted:$TODAY */}}
- A rule adopted today, on evidence captured today.
<!-- rule:tk-older -->{{/* src:audit:tk-test adopted:$TWO_DAYS_AGO */}}
- A rule adopted two days ago.
{{ end }}
MD
mkdir -p "$TMP/stores5"
NOW_TS=$(date -u +%Y-%m-%dT%H:%M:%SZ)
{
  obs s1 "$NOW_TS" "pr:o/r#20:comment:20" same-day  tk-today self
  obs s2 "$NOW_TS" "pr:o/r#21:comment:21" later-day tk-older self
} | jq -s . > "$TMP/stores5/alpha.json"
cat > "$TMP/rigs5.json" <<JSON
{"rigs":[{"name":"alpha","path":"$TMP/stores5/alpha.json"}]}
JSON
A=$(STUB_RIGS="$TMP/rigs5.json" "$SUT" --repo "$REPO2" --window-days 30 --json 2>&1)
eq "$(jq -r '[.post_adoption.rules[] | select(.pattern=="tk-today")] | .[0].since_adoption' <<< "$A")" "0" \
   "evidence from the adoption day itself is not post-adoption recurrence"
eq "$(jq -r '[.post_adoption.rules[] | select(.pattern=="tk-older")] | .[0].since_adoption' <<< "$A")" "1" \
   "evidence after the adoption day still counts"

# --- 2d. a lesson scenario's check ---------------------------------------
# gctk scenario run files two observations, with obs.source=check and the
# provenance keys its pass writes, and the distiller stamps each onto the
# lesson it names. A confirmed failure with the rule in is the mistake back,
# and a rule's scenarios failing none of their runs without it on a new model
# finds the mistake absent.
mkdir -p "$TMP/stores2d"
{
  obs c1 "$(ago 3)" "check:tk-pat1-long@8c9ea52f6d0b1a2c3d4e5f60718293a4b5c6d7e8:claude-opus-5-5" scenario-check-failed tk-pat1 check
  obs c2 "$(ago 2)" "check:tk-pat1:without-rule:claude-opus-5-6" rule-not-needed tk-pat1 check
} | jq -s . > "$TMP/stores2d/alpha.json"
cat > "$TMP/rigs2d.json" <<JSON
{"rigs":[{"name":"alpha","path":"$TMP/stores2d/alpha.json"}]}
JSON
C=$(STUB_RIGS="$TMP/rigs2d.json" "$SUT" --repo "$REPO" --window-days 30 --json 2>&1)
eq "$(jq -r '[.post_adoption.rules[] | select(.pattern=="tk-pat1")] | .[0].since_adoption' <<< "$C")" "1" \
   "a scenario check's confirmed failure recurs, and its finding that the rule is not needed does not"
eq "$(jq -r '.corpus.observations' <<< "$C")" "1" \
   "the finding that a rule is not needed stays out of the corpus the coverage is read over"

# --- 3. the qualifiers fire ----------------------------------------------
T=$("$SUT" --repo "$REPO" --window-days 30 2>&1)
has "$T" "unmeasurable (no pattern-bead anchor)" "entries that cannot be attributed are named"

# A corpus the distiller has not judged: the coverage qualifier must fire, or
# an unmeasured count reads as a healthy loop.
mkdir -p "$TMP/stores3"
{
  obs f1 "$(ago 12)" "q1" slug-one   "" self
  obs f2 "$(ago 11)" "q2" slug-two   "" self
  obs f3 "$(ago 10)" "q3" slug-three "" self
  obs f4 "$(ago 9)"  "q4" slug-four  "" miner
} | jq -s . > "$TMP/stores3/alpha.json"
cat > "$TMP/rigs3.json" <<JSON
{"rigs":[{"name":"alpha","path":"$TMP/stores3/alpha.json"}]}
JSON
F=$(STUB_RIGS="$TMP/rigs3.json" "$SUT" --repo "$REPO" --window-days 30 2>&1)
has "$F" "LOW COVERAGE" "the coverage qualifier fires when most window events are unattributed"

# Negative control: a fully attributed window must NOT print the qualifier, or
# the warning is unconditional decoration.
mkdir -p "$TMP/stores2"
{
  obs c1 "$(ago 40)" "p1" shared-slug tk-pat1 self
  obs c2 "$(ago 9)"  "p2" shared-slug tk-pat1 miner
  obs c3 "$(ago 8)"  "p3" shared-slug tk-pat1 operator
  obs c4 "$(ago 7)"  "p4" shared-slug tk-pat1 self
} | jq -s . > "$TMP/stores2/alpha.json"
cat > "$TMP/rigs2.json" <<JSON
{"rigs":[{"name":"alpha","path":"$TMP/stores2/alpha.json"}]}
JSON
C=$(STUB_RIGS="$TMP/rigs2.json" "$SUT" --repo "$REPO" --window-days 30 2>&1)
hasnt "$C" "LOW COVERAGE" "a fully attributed window does not trip the coverage qualifier"

# --- 4. fail closed on a partial city ------------------------------------
OUT=$(STUB_BROKEN_RIG="beta" "$SUT" --repo "$REPO" 2>&1); RC=$?
eq "$RC" "1" "an unreadable store exits 1"
has "$OUT" "refusing to report on a partial city" "and says why"
hasnt "$OUT" "corpus:" "no partial report is printed"

OUT=$(STUB_RIGS_EMPTY=1 "$SUT" --repo "$REPO" 2>&1); RC=$?
eq "$RC" "1" "an empty rig enumeration exits 1"
has "$OUT" "refusing to report on a partial city" "and says why"

# --- 5. --ref pins the carrier read in report mode too --------------------
# The distiller passes --ref origin/main to the report as well as to
# --inventory: read from a working tree, a proposal branch counts its own
# unmerged entries as adopted.
GREPO="$TMP/grepo"; mkdir -p "$GREPO/template-fragments"
git -C "$GREPO" init -q >/dev/null 2>&1
cat > "$GREPO/template-fragments/learned-conventions-polecat.template.md" <<MD
{{ define "learned-conventions-polecat" }}
<!-- rule:tk-merged -->{{/* src:audit:tk-test adopted:$ADOPTED */}}
- A rule that is already on the ref.
{{ end }}
MD
git -C "$GREPO" add -A >/dev/null 2>&1
git -C "$GREPO" -c user.email=t@example.invalid -c user.name=t -c commit.gpgsign=false \
    commit -q --no-verify -m seed >/dev/null 2>&1
cat >> "$GREPO/template-fragments/learned-conventions-polecat.template.md" <<MD
<!-- rule:tk-unmerged -->{{/* src:audit:tk-test adopted:$ADOPTED */}}
- A rule that exists only in the working tree.
MD
R=$("$SUT" --inventory --repo "$GREPO" --ref HEAD 2>&1)
has   "$R" "tk-merged"   "--ref reads the carrier from the ref"
hasnt "$R" "tk-unmerged" "and not from the working tree"
R=$(STUB_RIGS="$TMP/rigs2.json" "$SUT" --repo "$GREPO" --ref HEAD --window-days 30 --json 2>&1)
eq "$(jq -r '.post_adoption.adopted_total' <<< "$R")" "1" \
   "report mode honors --ref, so an unmerged entry is not counted as adopted"
R=$(STUB_RIGS="$TMP/rigs2.json" "$SUT" --repo "$GREPO" --window-days 30 --json 2>&1)
eq "$(jq -r '.post_adoption.adopted_total' <<< "$R")" "2" \
   "and without --ref the working tree is what it reads"
SREPO="$TMP/srepo"; mkdir -p "$SREPO/skills/review-correctness"
git -C "$SREPO" init -q >/dev/null 2>&1
cat > "$SREPO/skills/review-correctness/rubric-ledger.md" <<MD
    <!-- rule:tk-rubref src:audit:tk-test adopted:$ADOPTED --> Testing
MD
git -C "$SREPO" add -A >/dev/null 2>&1
git -C "$SREPO" -c user.email=t@example.invalid -c user.name=t -c commit.gpgsign=false \
    commit -q --no-verify -m seed >/dev/null 2>&1
R=$("$SUT" --inventory --repo "$SREPO" --ref HEAD 2>&1)
has "$R" "skills/review-correctness/rubric-ledger.md	tk-rubref" "--ref reads the review-rubric ledger from the ref too"

# --- 6. usage ------------------------------------------------------------
OUT=$("$SUT" --window-days 0 --repo "$REPO" 2>&1); eq "$?" "2" "--window-days 0 is rejected"
OUT=$("$SUT" --window-days x --repo "$REPO" 2>&1); eq "$?" "2" "a non-numeric window is rejected"
OUT=$("$SUT" --nope --repo "$REPO" 2>&1); eq "$?" "2" "an unknown flag is rejected"

echo "# the shipped review rubric: its anchors sit in the ledger beside the correctness method"
# The reviewer reads the whole method file, comments included, so no anchor, nor
# any other HTML comment, sits in it. Each anchor's ledger line names the What to
# check dimension it amends, and the inventory reads every one.
ROOT="$(cd "$HERE/../.." && pwd)"
METHOD_REL="skills/review-correctness/SKILL.md"
METHOD="$ROOT/$METHOD_REL"
LEDGER_REL="$(dirname "$METHOD_REL")/rubric-ledger.md"
LEDGER="$ROOT/$LEDGER_REL"
[ -r "$LEDGER" ] && ok "the review-rubric ledger ships beside the correctness method" || bad "$LEDGER_REL is missing"
if grep -qF '<!--' "$METHOD"; then bad "the correctness method carries an HTML comment, which reaches the reviewer"
else ok "the correctness method carries no HTML comment, so no anchor reaches the reviewer"; fi
awk '/^### What to check/ {f = 1; next} /^##/ {f = 0} f && /^- \*\*/ {sub(/^- \*\*/, ""); sub(/\*\*.*/, ""); print}' "$METHOD" > "$TMP/dimensions"
[ -s "$TMP/dimensions" ] && ok "the What to check list's dimensions are read" || bad "no dimension found in the What to check list"
grep -E '<!-- [^>]*adopted:[0-9]{4}-[0-9]{2}-[0-9]{2}[^>]*-->' "$LEDGER" > "$TMP/ledger-lines" || true
ANCHORS=$(grep -c . "$TMP/ledger-lines" || true)
UNKNOWN=$(sed 's/.*--> *//' "$TMP/ledger-lines" | grep -vxF -f "$TMP/dimensions" | head -n1 || true)
eq "$UNKNOWN" "" "every ledger line names a dimension of the What to check list"
# The dimension each of these anchors amends: each is held to that dimension,
# not to any.
while read -r rule dim; do
  got=$(grep -F -- "<!-- rule:$rule " "$LEDGER" | sed 's/.*--> *//')
  eq "$got" "$dim" "$rule's ledger line names $dim, the dimension it amends"
done <<'MAP'
tk-wamr3 Comments
tk-v32d2u Comments
tk-0rhvews Testing
tk-prvea Cross-file trace
tk-gz2vhjc Scope claims
MAP
INV=$(bash "$SUT" --inventory --repo "$ROOT" | grep -c "^$LEDGER_REL	" || true)
eq "$INV" "$ANCHORS" "the inventory reads every anchor in the ledger"

echo "# the shipped fragment carriers: each anchor keeps its sources out of the render"
# The render keeps a carrier's HTML comments and drops its template comments. So
# a carrier's only HTML comment is each anchor's marker, and the entry's sources
# and dates sit in a template comment on the marker's line. A marker without that
# comment reaches the prompt but drops out of the inventory, so the retirement
# pass never sees its entry.
CARRIERS=("$ROOT"/template-fragments/learned-conventions-*.template.md
          "$ROOT"/template-fragments/operator-profile.template.md
          "$ROOT"/template-fragments/work-quality-*.template.md
          "$ROOT"/template-fragments/learning-exemplars.template.md)
MARKER_LINE='<!-- rule:[A-Za-z0-9._-]+ -->[{][{]/[*] src:([^*]|[*][^/])*adopted:[0-9]{4}-[0-9]{2}-[0-9]{2}([^*]|[*][^/])*[*]/[}][}]$'
STRAY=$(grep -H -n -F -- '<!--' "${CARRIERS[@]}" | grep -v -E "^[^:]+:[0-9]+:$MARKER_LINE" | sed "s|^$ROOT/||" | head -n1 || true)
eq "$STRAY" "" "every HTML comment in a fragment carrier is an anchor's marker, with its sources and dates in a template comment on its line, as docs/feedback-learning.md shows"
DATED=$(grep -h -E 'adopted:[0-9]' "${CARRIERS[@]}" | grep -c . || true)
INV=$(bash "$SUT" --inventory --repo "$ROOT" | grep -c '^template-fragments/' || true)
[ "$DATED" -gt 0 ] && ok "the fragment carriers' anchors are read" || bad "no dated anchor found in the fragment carriers"
eq "$INV" "$DATED" "the inventory reads every dated anchor in the fragment carriers"

echo
echo "learning-recurrence.test.sh: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
