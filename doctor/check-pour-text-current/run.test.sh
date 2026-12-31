#!/usr/bin/env bash
# Hermetic test for doctor/check-pour-text-current (I9). Real
# throwaway git repos, each with a bare origin beside it, plus a stub `gc` on
# PATH; no live city, Dolt, network.
# Exercised: every ERROR arm with a positive control each; the fail-open case
# (a remote-tracking ref behind origin's tip makes the naive behind-count read
# 0, so it must warn as a floor, never pass), for a landing no fetch has taken,
# for one a stale ref lock keeps a real `git fetch` from taking, and for an
# origin that cannot be read; a real failed fetch of another branch, which
# empties FETCH_HEAD and is no finding; the self-heal window in both
# directions, and under a floor; a run poured before its formula last changed,
# which is no finding; the quiet path; the fail-closed arms (every unreadable
# probe warns, never passes).
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
CHECK="$HERE/run.sh"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-check-pour-text-current-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

PASS=0; FAIL=0
ok()  { PASS=$((PASS + 1)); echo "ok   - $1"; }
bad() { FAIL=$((FAIL + 1)); echo "FAIL - $1"; }
eq()  { if [ "$1" = "$2" ]; then ok "$3"; else bad "$3 (got '$1' want '$2')"; fi; }
ne()  { if [ "$1" != "$2" ]; then ok "$3"; else bad "$3 (got '$1')"; fi; }
has() { case "$1" in *"$2"*) ok "$3" ;; *) bad "$3 (missing '$2' in: $1)" ;; esac; }
hasnt() { case "$1" in *"$2"*) bad "$3 (found '$2' in: $1)" ;; *) ok "$3" ;; esac; }

mkdir -p "$TMP/bin" "$TMP/beads"
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t
# Host signing of commits and tags must not make this suite need a signing agent.
export GIT_CONFIG_COUNT=2 GIT_CONFIG_KEY_0=commit.gpgsign GIT_CONFIG_VALUE_0=false \
  GIT_CONFIG_KEY_1=tag.gpgsign GIT_CONFIG_VALUE_1=false

# Timestamps are computed, never hardcoded: every threshold in the check is a
# distance from NOW, and a frozen literal would drift across it.
NOW=$(date -u +%s)
iso_at() { date -u -d "@$(( NOW - $1 ))" +%Y-%m-%dT%H:%M:%SZ 2>/dev/null \
        || date -u -r "$(( NOW - $1 ))" +%Y-%m-%dT%H:%M:%SZ 2>/dev/null; }

# The check's defaults: 15m interval x 3 slack = 45m stale threshold.
# Fixtures sit unambiguously on one side, never near an edge.
INSIDE_WINDOW=600        # 10m  — a lag the reconciler is still working through
PAST_WINDOW=7200         # 2h   — a lag that has stopped self-healing
LIVE=3600                # 1h   — a run plausibly still going
OLD=172800               # 48h  — a formula long since landed

# mkrepo <path> <formula-age> — a checkout whose HEAD and remote-tracking ref
# are origin's tip, with one formula committed <formula-age> seconds ago. Its
# origin is a bare repository at <path>-origin.git, and the push that fills it
# moves the checkout's ref, as a fetch would.
mkrepo() {
    local path="$1" formula_age="$2"
    mkdir -p "$path/formulas"
    git -C "$path" init -q -b main 2>/dev/null
    printf 'step = "one"\n' > "$path/formulas/mol-test.toml"
    git -C "$path" add -A 2>/dev/null
    GIT_COMMITTER_DATE="$(iso_at "$formula_age")" GIT_AUTHOR_DATE="$(iso_at "$formula_age")" \
        git -C "$path" commit -q -m "formula" 2>/dev/null
    git init -q --bare -b main "$path-origin.git" 2>/dev/null
    git -C "$path" remote add origin "$path-origin.git"
    git -C "$path" push -q origin main 2>/dev/null
}

# advance_remote <path> <n> <age> — land n commits on origin, dated <age>
# seconds ago, with the checkout's ref on them and HEAD left behind by n.
advance_remote() {
    local path="$1" n="$2" age="$3" i saved
    saved=$(git -C "$path" rev-parse HEAD)
    for i in $(seq 1 "$n"); do
        printf 'extra %s\n' "$i" >> "$path/formulas/mol-test.toml"
        git -C "$path" add -A 2>/dev/null
        GIT_COMMITTER_DATE="$(iso_at "$age")" GIT_AUTHOR_DATE="$(iso_at "$age")" \
            git -C "$path" commit -q -m "landed $i" 2>/dev/null
    done
    git -C "$path" push -q origin main 2>/dev/null
    git -C "$path" reset -q --hard "$saved"
}

# land <path> — a commit lands on origin from another clone, so the checkout's
# ref stays behind origin's tip until a fetch takes it.
land() {
    local other="$1-other"
    git clone -q "$1-origin.git" "$other" 2>/dev/null
    printf 'landed elsewhere\n' >> "$other/formulas/mol-test.toml"
    git -C "$other" commit -q -am "landed elsewhere" 2>/dev/null
    git -C "$other" push -q origin main 2>/dev/null
}

# tip_of <path> -> the first ten characters of origin's tip, as the check
# names it.
tip_of() { git -C "$1-origin.git" rev-parse main | cut -c1-10; }

# root <id> <status> <age-seconds> <formula-path> — one molecule-root row.
root() {
    printf '{"id":"%s","status":"%s","created_at":"%s","metadata":{"gc.formula_source":"%s"}}' \
        "$1" "$2" "$(iso_at "$3")" "$4"
}

# The stub `gc` serves the rig roster and the bead listing. bd records its argv,
# refuses a store named by path as gc does (gc-bd.stub.sh), and answers per
# store, named by rig or city as gc bd takes it, from a fixture file, so a
# check that listed a store would see the run the (POUREDBEFORE) case puts
# there.
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/bin/gc" <<'GCEOF'
if [ "${1:-}" = "rig" ] && [ "${2:-}" = "list" ]; then
    [ -f "$GC_RIGS_RC" ] && exit "$(cat "$GC_RIGS_RC")"
    cat "$GC_RIGS"; exit 0
fi
if [ "${1:-}" = "bd" ]; then
    printf '%s\n' "$*" >> "$BD_CALLS"
    "$STUB_GC_BD" refuse "${@:2}" || exit 1
    db=""
    for a in "$@"; do
        case "$a" in
            --rig=*) db="$(jq -r --arg n "${a#--rig=}" '[.rigs[]? | select(.name == $n) | .path][0] // empty' "$GC_RIGS")/.beads" ;;
            --city=*) db="${a#--city=}/.beads" ;;
        esac
    done
    fixture="$BD_FIXTURES/$(printf '%s' "$db" | tr -c 'A-Za-z0-9' '_').json"
    if [ -f "$fixture" ]; then cat "$fixture"; else printf '[]'; fi
    exit 0
fi
exit 0
GCEOF
chmod +x "$TMP/bin/gc"

export BD_FIXTURES="$TMP/beads"
export GC_RIGS="$TMP/rigs.json" GC_RIGS_RC="$TMP/rigs.rc" STUB_GC_BD="$HERE/../../assets/scripts/gc-bd.stub.sh"

# run <case-tag> -> sets OUT / RC / CALLS. Each case gets its own call log.
run() {
    local tag="$1"
    BD_CALLS="$TMP/calls-$tag"; : > "$BD_CALLS"
    RC=0
    OUT="$(BD_CALLS="$BD_CALLS" PATH="$TMP/bin:$PATH" bash "$CHECK" 2>&1)" || RC=$?
    CALLS="$(cat "$BD_CALLS" 2>/dev/null || true)"
}

fixture_for() { printf '%s/%s' "$BD_FIXTURES" "$(printf '%s' "$1" | tr -c 'A-Za-z0-9' '_')"; }
rigs_json() { printf '{"rigs":[%s]}' "$1" > "$TMP/rigs.json"; rm -f "$TMP/rigs.rc"; }

echo "── currency: the checkout the runtime executes ──"

# (CURRENT) the healthy city — the quiet control: without it, every arm below
# could pass while the check flagged a clean city on every run.
A="$TMP/a"; mkrepo "$A" "$OLD"
rigs_json "{\"name\":\"alpha\",\"path\":\"$A\",\"hq\":false}"
run current
eq "$RC" "0" "(CURRENT) a checkout at its remote tip exits 0"
has "$OUT" "executed pack is current across 1 checkout" "(CURRENT) …and says so"
hasnt "$OUT" "behind" "(CURRENT) …naming no lag"

# (LAGGED) behind, past the self-heal window, with the ref at origin's tip —
# the behind-count is trustworthy and the lag is real.
B="$TMP/b"; mkrepo "$B" "$OLD"; advance_remote "$B" 2 "$PAST_WINDOW"
rigs_json "{\"name\":\"beta\",\"path\":\"$B\",\"hq\":false}"
run lagged
eq "$RC" "2" "(LAGGED) a lag past the self-heal window is an ERROR"
has "$OUT" "2 commit(s) behind" "(LAGGED) …naming how far behind"
has "$OUT" "past the" "(LAGGED) …and that it is past the window"

# (LAGWINDOW) behind, but the oldest unmerged commit is INSIDE the window —
# the reconciler's ordinary duty cycle, not a finding.
C="$TMP/c"; mkrepo "$C" "$OLD"; advance_remote "$C" 1 "$INSIDE_WINDOW"
rigs_json "{\"name\":\"gamma\",\"path\":\"$C\",\"hq\":false}"
run lagwindow
eq "$RC" "0" "(LAGWINDOW) a lag inside the reconciler's window is NOT a finding"
has "$OUT" "self-healing" "(LAGWINDOW) …and is noted as self-healing"

# (LEAD) the fail-open control: a landing no fetch has taken leaves the ref
# behind origin's tip, so behind reads 0, and that 0 is worthless.
D="$TMP/d"; mkrepo "$D" "$OLD"; land "$D"
D_REF=$(git -C "$D" rev-parse origin/main)
rigs_json "{\"name\":\"delta\",\"path\":\"$D\",\"hq\":false}"
run lead
eq "$RC" "1" "(LEAD) behind=0 with a ref behind origin's tip WARNS instead of passing"
has "$OUT" "but origin's main is $(tip_of "$D")" "(LEAD) …naming origin's tip"
has "$OUT" "a floor" "(LEAD) …and that the behind-count is a floor, not the lag"
# The doctor order records only the first line, so it must name the checkout.
has "$(printf '%s\n' "$OUT" | head -n1)" "1 checkout(s) not refreshed from origin" \
    "(LEAD) …in a first line that names it rather than calling the pack current"
eq "$(git -C "$D" rev-parse origin/main)" "$D_REF" "(LEAD) …and leaves the ref where it was, since the check never fetches"

# (LEADWINDOW) a lag inside the window under a floor: HEAD is behind the ref by
# a young commit, and origin holds one more. The floor warns, and the lag it
# counts is dated and noted as self-healing, not an error.
E="$TMP/e"; mkrepo "$E" "$OLD"; advance_remote "$E" 1 "$INSIDE_WINDOW"; land "$E"
rigs_json "{\"name\":\"eps\",\"path\":\"$E\",\"hq\":false}"
run leadwindow
eq "$RC" "1" "(LEADWINDOW) a young lag under a floor WARNS, and is no ERROR"
has "$OUT" "a floor" "(LEADWINDOW) …saying the behind-count is a floor"
has "$OUT" "self-healing" "(LEADWINDOW) …and noting the lag it counts as self-healing"

# (UNREACHABLE) an origin that cannot be read: whether the ref is origin's tip
# is unknown, so behind=0 must warn as a floor.
K="$TMP/k"; mkrepo "$K" "$OLD"; git -C "$K" remote set-url origin "$TMP/absent.git"
rigs_json "{\"name\":\"lambda\",\"path\":\"$K\",\"hq\":false}"
run unreachable
eq "$RC" "1" "(UNREACHABLE) behind=0 with origin unreadable WARNS instead of passing"
has "$OUT" "without listing that branch" "(UNREACHABLE) …saying origin's tip could not be read"
has "$OUT" "a floor" "(UNREACHABLE) …and that the behind-count is a floor, not the lag"
has "$(printf '%s\n' "$OUT" | head -n1)" "1 checkout(s) not refreshed from origin" \
    "(UNREACHABLE) …in a first line that names it rather than calling the pack current"

# (UNREACHABLEFLOOR) behind past the window with origin unreadable: the
# commits the floor counts are dated all the same, so the lag is an ERROR.
L="$TMP/l"; mkrepo "$L" "$OLD"; advance_remote "$L" 2 "$PAST_WINDOW"
git -C "$L" remote set-url origin "$TMP/absent.git"
rigs_json "{\"name\":\"mu\",\"path\":\"$L\",\"hq\":false}"
run unreachablefloor
eq "$RC" "2" "(UNREACHABLEFLOOR) behind past the window with origin unreadable is an ERROR"
has "$OUT" "past the" "(UNREACHABLEFLOOR) …dated past the window"
has "$OUT" "without listing that branch" "(UNREACHABLEFLOOR) …beside the floor's warning"

# The next two run a real `git fetch`, because what a fetch leaves behind is
# the evidence. fetch_size <path> -> FETCH_HEAD's size in bytes.
fetch_size() { wc -c < "$1/.git/FETCH_HEAD" | tr -d ' '; }

# (LOCK) a stale ref lock, as a fetch killed mid-update leaves one: a real fetch
# reaches origin and lists what it fetched in FETCH_HEAD, then fails to move
# the ref, so the ref stays behind origin's tip while the last fetch looks as
# if it worked.
M="$TMP/m"; mkrepo "$M" "$OLD"; land "$M"
: > "$M/.git/refs/remotes/origin/main.lock"
FETCH_RC=0; git -C "$M" fetch -q origin 2>/dev/null || FETCH_RC=$?
ne "$FETCH_RC" "0" "(LOCK) the fixture's fetch failed"
ne "$(fetch_size "$M")" "0" "(LOCK) …after listing what it fetched in FETCH_HEAD"
ne "$(git -C "$M" rev-parse origin/main | cut -c1-10)" "$(tip_of "$M")" "(LOCK) …and left the ref behind origin's tip"
rigs_json "{\"name\":\"nu\",\"path\":\"$M\",\"hq\":false}"
run lock
eq "$RC" "1" "(LOCK) a ref the lock holds behind origin's tip WARNS instead of passing"
has "$(printf '%s\n' "$OUT" | head -n1)" "1 checkout(s) not refreshed from origin" \
    "(LOCK) …in a first line that names it"

# (OTHERBRANCH) a real fetch of a branch origin lacks exits 128 and leaves
# FETCH_HEAD empty, while the ref is origin's tip. Another tool's fetch in the
# rig root is no finding.
N="$TMP/n"; mkrepo "$N" "$OLD"
FETCH_RC=0; git -C "$N" fetch -q origin no-such-branch 2>/dev/null || FETCH_RC=$?
eq "$FETCH_RC" "128" "(OTHERBRANCH) the fixture's fetch failed"
eq "$(fetch_size "$N")" "0" "(OTHERBRANCH) …and left FETCH_HEAD empty"
rigs_json "{\"name\":\"xi\",\"path\":\"$N\",\"hq\":false}"
run otherbranch
eq "$RC" "0" "(OTHERBRANCH) an empty FETCH_HEAD, with the ref at origin's tip, reads OK"
hasnt "$OUT" "not refreshed" "(OTHERBRANCH) …naming no unrefreshed checkout"

# (HQ) the HQ rig is excluded from currency by construction (the reconciler
# selects .hq != true) but must be named, not silently dropped.
G="$TMP/g"; mkrepo "$G" "$OLD"; advance_remote "$G" 5 "$PAST_WINDOW"
rigs_json "{\"name\":\"hq\",\"path\":\"$G\",\"hq\":true},{\"name\":\"alpha\",\"path\":\"$A\",\"hq\":false}"
run hq
eq "$RC" "0" "(HQ) an HQ rig behind its remote is not a currency finding"
has "$OUT" "HQ rig" "(HQ) …but is named as deliberately excluded"

# (NOTGIT) a rig path that is not a checkout: warn, never silently skip.
mkdir -p "$TMP/notgit"
rigs_json "{\"name\":\"nope\",\"path\":\"$TMP/notgit\",\"hq\":false},{\"name\":\"alpha\",\"path\":\"$A\",\"hq\":false}"
run notgit
eq "$RC" "1" "(NOTGIT) a non-checkout rig path warns"
has "$OUT" "not a git checkout" "(NOTGIT) …saying so"

echo "── a run poured before its formula last changed ──"

# (POUREDBEFORE) nothing re-renders a poured run, so the run finishes on the
# step text it poured with whatever the change did. That is no finding, and
# the check lists no bead store to look for it.
H="$TMP/h"; mkrepo "$H" 1800   # formula last changed 30m ago
mkdir -p "$H/.beads"
rigs_json "{\"name\":\"eta\",\"path\":\"$H\",\"hq\":false}"
printf '[%s]' "$(root mol-old in_progress "$LIVE" "$H/formulas/mol-test.toml")" \
  > "$(fixture_for "$H/.beads").json"
run pouredbefore
eq "$RC" "0" "(POUREDBEFORE) a live run poured before its formula last changed reads OK"
hasnt "$OUT" "mol-old" "(POUREDBEFORE) …and is not named"
eq "$CALLS" "" "(POUREDBEFORE) …and no bead store is listed"

echo "── the fail-closed arms ──"

# (RIGFAIL) no roster at all — the check cannot run and must say so, not pass.
printf '2' > "$TMP/rigs.rc"
run rigfail
eq "$RC" "1" "(RIGFAIL) a failed rig listing exits 1"
has "$OUT" "cannot determine" "(RIGFAIL) …and refuses to judge"
rm -f "$TMP/rigs.rc"

echo ""
echo "check-pour-text-current: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
