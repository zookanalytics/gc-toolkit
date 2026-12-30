#!/usr/bin/env bash
# Hermetic test for doctor/check-root-advancing (I13). Stubs gc/bd and
# run-lib.sh's verbs only; no city, Dolt, network or beads.
#
# The check fires on a workflow root that STARTED and then stranded — its
# session gone, its work unlanded, and a ready frontier step nothing can claim —
# and it must stay silent on every shape that is not that: a live session behind
# it (including the affinity slot a restart reuses), a molecule that never closed
# a step, one whose work has landed, one whose run works no bead, one written
# recently (through a closed step too), a frontier that is routed, owned, empty,
# or all descriptor beads, and one parked on purpose. Every unestablished fact
# leaves the run silent, not guessing: an unread roster declines it, and an
# unread store, run, work bead or closed listing leaves that unit unjudged.
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# gc's own handling of the store a gc bd call names, refused by path and found
# by rig or city, before the bd stub answers (gc-bd.stub.sh).
export GC_BD_STUB="$HERE/../../assets/scripts/gc-bd.stub.sh"
CHECK="$HERE/run.sh"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-check-root-advancing-test.XXXXXX")"; trap 'rm -rf "$TMP"' EXIT
PASS=0; FAIL=0
ok()  { PASS=$((PASS + 1)); echo "ok   - $1"; }
bad() { FAIL=$((FAIL + 1)); echo "FAIL - $1"; }
eq()  { if [ "$1" = "$2" ]; then ok "$3"; else bad "$3 (got '$1' want '$2')"; fi; }
has() { case "$1" in *"$2"*) ok "$3" ;; *) bad "$3 (missing '$2' in: $1)" ;; esac; }
hasnt() { case "$1" in *"$2"*) bad "$3 (found '$2')" ;; *) ok "$3" ;; esac; }

mkdir -p "$TMP/bin" "$TMP/stores" "$TMP/alpha" "$TMP/beta"

# Fixtures are written relative to real time because the check dates a molecule
# with jq's `now`. Each age is read when its fixture is written.
ago() { jq -nr --argjson t "$(( $(date -u +%s) - $1 ))" '$t | todate'; }
OLD=$((200 * 60))       # past the 120m default bound
FRESH=$((10 * 60))      # inside it

cat > "$TMP/rigs.json" <<EOF
{"rigs":[{"name":"alpha","path":"$TMP/alpha"},{"name":"beta","path":"$TMP/beta"}]}
EOF

{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/bin/gc" <<'GC'
case "$1 $2" in
  "session list") rc="${SESSIONS_RC:-0}"; [ "$rc" -eq 0 ] || exit "$rc"; cat "$SESSIONS_JSON" ;;
  "rig list")     rc="${RIGS_RC:-0}";     [ "$rc" -eq 0 ] || exit "$rc"; cat "$RIGS_JSON" ;;
  "bd "*)         shift; VIA_GC_BD=1 exec "$GC_BD_STUB" run "$RIGS_JSON" "$(dirname "$0")/bd" "$@" ;;
  *) exit 0 ;;
esac
GC
# The stub applies the same --db, --status, --metadata-field, --has-metadata-key,
# --id and --all filters the real bd applies server-side, and hides closed beads
# unless a --status names it or --all is passed — the visibility the landed check
# and the closed-step read both turn on.
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/bin/bd" <<'BD'
[ -n "${VIA_GC_BD:-}" ] || { echo "stub bd: called directly, not through gc bd" >&2; exit 127; }
sub="$1"; shift
db=""; status=""; hmk=""; ids=""; all=0; mfk=""; mfv=""; prev=""
for a in "$@"; do
  case "$prev" in
    --db) db="$a" ;;
    --status) status="$a" ;;
    --has-metadata-key) hmk="$a" ;;
    --id) ids="$a" ;;
    --metadata-field) mfk="${a%%=*}"; mfv="${a#*=}" ;;
  esac
  [ "$a" = "--all" ] && all=1
  prev="$a"
done
name=$(basename "$(dirname "$db")")
[ "$name" = "${BD_FAIL_STORE:-}" ] && exit 3
if [ "$sub" = "ready" ]; then
  [ "$name" = "${BD_READY_FAIL_STORE:-}" ] && exit 3
  r="$STORES/$name.ready.json"; [ -f "$r" ] || { printf '[]'; exit 0; }
  cat "$r"; exit 0
fi
# The landed check asks the work beads by id; failing that alone isolates it.
[ -n "$ids" ] && [ "$name" = "${BD_ID_FAIL_STORE:-}" ] && exit 3
# The per-survivor closed read is the only one asking --status closed; failing
# that alone isolates the closed-read degrade.
[ "$status" = "closed" ] && [ "$name" = "${BD_CLOSED_FAIL_STORE:-}" ] && exit 3
f="$STORES/$name.json"; [ -f "$f" ] || { printf '[]'; exit 0; }
jq -c --arg s "$status" --arg hmk "$hmk" --arg ids "$ids" --argjson all "$all" \
      --arg mfk "$mfk" --arg mfv "$mfv" '
  ($s | split(",") | map(select(. != ""))) as $S
  | ($ids | split(",") | map(select(. != ""))) as $I
  | [ .[] | ((.id // "") | tostring) as $bid | ((.status // "") | tostring) as $st
          | ((.metadata // {})) as $m
          | select(($S | length) == 0 or ($S | index($st) != null))
          | select($hmk == "" or ($m | has($hmk)))
          | select($mfk == "" or (($m[$mfk] // "") | tostring) == $mfv)
          | select(($I | length) == 0 or (($I | index($bid)) != null))
          | select($all == 1 or ($S | length) > 0 or $st != "closed") ]' "$f"
BD
chmod +x "$TMP/bin/gc" "$TMP/bin/bd"
# The landed check asks run-lib.sh which bead each root's run works, which
# run-lib.stub.sh answers from the runs the stores' roots and convoys make, by
# run-lib.sh's own run_rows. The ids are distinct across the stores, so one set
# of runs answers for every rig. RUN_LIB_STUB_FAIL fails the read.
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; printf '. %q || exit 1\n' "$HERE/../../assets/scripts/run-lib.sh"; cat; } > "$TMP/bin/fixture-runs" <<'RUNS'
cat "$STORES"/*.json 2>/dev/null | jq -cs "$RUN_JQ"'add // [] | run_rows'
RUNS
chmod +x "$TMP/bin/fixture-runs"
export PATH="$TMP/bin:$PATH" STORES="$TMP/stores"
export GC_RUN_LIB="$HERE/../../assets/scripts/run-lib.stub.sh" RUN_LIB_STUB_CMD="$TMP/bin/fixture-runs" RUN_LIB_STUB_FAIL=""

run_check() {
    SESSIONS_JSON="${SESSIONS_JSON:-$TMP/sessions.json}" RIGS_JSON="${RIGS_JSON:-$TMP/rigs.json}" \
    bash "$CHECK" 2>&1
}
# no_temp_files <cmd>... runs <cmd> where no regular file can take a byte: the
# file size limit is 0, and SIGXFSZ is ignored so a write fails instead of
# ending the writer. BASH_COMPAT=50 has bash stage every here-string in a temp
# file, as it does unasked only for one longer than the pipe buffer, so a read
# a here-string feeds gets nothing, whatever the fixture's size.
no_temp_files() { ( trap '' XFSZ; ulimit -f 0; export BASH_COMPAT=50; "$@" ); }
store() { local n="$1"; shift; local IFS=,; printf '[%s]' "$*" > "$TMP/stores/$n.json"; }
ready() { local n="$1"; shift; local IFS=,; printf '[%s]' "$*" > "$TMP/stores/$n.ready.json"; }
clear_stores() { rm -f "$TMP/stores/"*.json; }
# sessions <json-rows...>
sessions() { local IFS=,; printf '{"sessions":[%s]}' "$*" > "$TMP/sessions.json"; }
# live <id> <session_name> [alias]
live() { printf '{"id":"%s","session_name":"%s","alias":"%s","state":"active"}' "$1" "$2" "${3:-}"; }
asleep() { printf '{"id":"%s","session_name":"%s","alias":"","state":"asleep"}' "$1" "$2"; }

# root <id> <convoy> <session_name> <updated-seconds-ago> [extra-meta-json]
root() { printf '{"id":"%s","status":"in_progress","updated_at":"%s","metadata":{"gc.kind":"workflow","gc.input_convoy_id":"%s","gc.session_name":"%s","gc.formula_name":"mol-x"%s}}' \
    "$1" "$(ago "$4")" "$2" "$3" "${5:+,$5}"; }
# step <id> <root> <status> <updated-ago> [assignee] [sid] [routed] [exec] [kind] [extra-meta]
step() {
    local id="$1" root="$2" st="$3" ago="$4" as="${5:-}" sid="${6:-}" routed="${7:-}" exec="${8:-}" kind="${9:-}" extra="${10:-}"
    local md="\"gc.root_bead_id\":\"$root\",\"gc.step_ref\":\"mol-x.$id\""
    [ -n "$sid" ]    && md="$md,\"gc.session_id\":\"$sid\""
    [ -n "$routed" ] && md="$md,\"gc.routed_to\":\"$routed\""
    [ -n "$exec" ]   && md="$md,\"gc.execution_routed_to\":\"$exec\""
    [ -n "$kind" ]   && md="$md,\"gc.kind\":\"$kind\""
    [ -n "$extra" ]  && md="$md,$extra"
    printf '{"id":"%s","status":"%s","assignee":"%s","updated_at":"%s","metadata":{%s}}' "$id" "$st" "$as" "$(ago "$ago")" "$md"
}
# convoy <id> <status> — an input convoy and the one bead it tracks, W-<id>, at
# <status>: the work a root over <id> lands, which closes on land.
convoy() { printf '{"id":"%s","status":"open","issue_type":"convoy","metadata":{},"dependencies":[{"issue_id":"%s","depends_on_id":"W-%s","type":"tracks"}]},{"id":"W-%s","status":"%s","issue_type":"task","metadata":{}}' \
    "$1" "$1" "$1" "$1" "$2"; }

# The default roster: the dead molecule's slot is NOT among the live sessions.
sessions "$(live hq-live gc-toolkit__other)"

echo "== 1. a started, session-less, unlanded molecule with an unclaimable ready frontier is an error =="
clear_stores
store alpha "$(root R1 CV1 dead-slot "$OLD")" \
            "$(step done1 R1 closed "$OLD" hq-dead hq-dead gc-toolkit/gc-toolkit.polecat)" \
            "$(step front1 R1 open "$OLD")" \
            "$(convoy CV1 open)"
ready alpha "$(step front1 R1 open "$OLD")"
OUT="$(run_check)"; RC=$?
eq "$RC" "2" "exit 2 on a genuine strand"
has "$OUT" "root R1" "names the stranded root"
has "$OUT" "front1" "names the unreachable frontier step"
has "$OUT" "STRANDED" "labels it stranded"
has "$OUT" "work bead W-CV1 not landed (open)" "names the bead its run works, not landed"

echo "== 1b. a strand whose root carries NO gc.session_name is reported, not crashed =="
# A stranded root commonly has no session_name back-reference: the slot that
# drove it is gone and nothing restamped the root. The empty value must index
# nothing in the live-session set and fall through to member liveness, never
# abort the check on a bad associative-array subscript — the one shape that
# turned this detector into a no-op on exactly the roots it exists to catch.
clear_stores
store alpha "$(root R1b CV1b "" "$OLD")" \
            "$(step done1b R1b closed "$OLD" hq-dead hq-dead gc-toolkit/gc-toolkit.polecat)" \
            "$(step front1b R1b open "$OLD")" \
            "$(convoy CV1b open)"
ready alpha "$(step front1b R1b open "$OLD")"
OUT="$(run_check)"; RC=$?
eq "$RC" "2" "a session-less root strand is reported, not crashed"
has "$OUT" "root R1b" "names the session-less stranded root"
hasnt "$OUT" "bad array subscript" "an empty session_name does not abort the check"

echo "== 2. exempt: a live session holds a non-closed member =="
clear_stores
sessions "$(live hq-hold gc-toolkit__worker)"
store alpha "$(root R1 CV1 dead-slot "$OLD")" \
            "$(step done1 R1 closed "$OLD" hq-dead hq-dead)" \
            "$(step front1 R1 in_progress "$OLD" hq-hold hq-hold)" \
            "$(convoy CV1 open)"
ready alpha "$(step front1 R1 in_progress "$OLD" hq-hold hq-hold)"
OUT="$(run_check)"; RC=$?
eq "$RC" "0" "a live member holder exempts the molecule"
hasnt "$OUT" "STRANDED" "no strand reported when held"
sessions "$(live hq-live gc-toolkit__other)"

echo "== 3. exempt: the root's affinity slot is live (a restart reuses it) =="
clear_stores
sessions "$(live hq-new gc-toolkit__polecat-7-pool)"
store alpha "$(root R1 CV1 gc-toolkit__polecat-7-pool "$OLD")" \
            "$(step done1 R1 closed "$OLD" hq-dead hq-dead)" \
            "$(step front1 R1 open "$OLD")" \
            "$(convoy CV1 open)"
ready alpha "$(step front1 R1 open "$OLD")"
OUT="$(run_check)"; RC=$?
eq "$RC" "0" "a live affinity slot on the root exempts it"
sessions "$(live hq-live gc-toolkit__other)"

echo "== 4. exempt: never started (no closed step) — an inline husk, not a strand =="
clear_stores
store alpha "$(root R1 CV1 dead-slot "$OLD")" \
            "$(step front1 R1 open "$OLD")" \
            "$(convoy CV1 open)"
ready alpha "$(step front1 R1 open "$OLD")"
OUT="$(run_check)"; RC=$?
eq "$RC" "0" "zero closed steps is exempt (never advanced)"

echo "== 5. exempt: work landed (the bead its run works closed) =="
clear_stores
store alpha "$(root R1 CV1 dead-slot "$OLD")" \
            "$(step done1 R1 closed "$OLD" hq-dead hq-dead)" \
            "$(step front1 R1 open "$OLD")" \
            "$(convoy CV1 closed)"
ready alpha "$(step front1 R1 open "$OLD")"
OUT="$(run_check)"; RC=$?
eq "$RC" "0" "a closed work bead (landed work) is exempt"

echo "== 5b. exempt: a run that works no bead has no landing to wait for =="
clear_stores
store alpha "$(root R1 CV1 dead-slot "$OLD")" \
            "$(step done1 R1 closed "$OLD" hq-dead hq-dead)" \
            "$(step front1 R1 open "$OLD")" \
            '{"id":"CV1","status":"open","issue_type":"convoy","metadata":{}}'
ready alpha "$(step front1 R1 open "$OLD")"
OUT="$(run_check)"; RC=$?
eq "$RC" "0" "a run whose input convoy tracks no bead is not judged"
hasnt "$OUT" "STRANDED" "…and nothing is reported for it"

echo "== 6. exempt: a non-closed member was written recently (still advancing) =="
clear_stores
store alpha "$(root R1 CV1 dead-slot "$OLD")" \
            "$(step done1 R1 closed "$OLD" hq-dead hq-dead)" \
            "$(step front1 R1 open "$FRESH")" \
            "$(convoy CV1 open)"
ready alpha "$(step front1 R1 open "$FRESH")"
OUT="$(run_check)"; RC=$?
eq "$RC" "0" "a fresh non-closed member keeps it out of the silent set"

echo "== 7. exempt: a step CLOSED recently dates the molecule (closed members count for silence) =="
clear_stores
store alpha "$(root R1 CV1 dead-slot "$OLD")" \
            "$(step done1 R1 closed "$FRESH" hq-dead hq-dead)" \
            "$(step front1 R1 open "$OLD")" \
            "$(convoy CV1 open)"
ready alpha "$(step front1 R1 open "$OLD")"
OUT="$(run_check)"; RC=$?
eq "$RC" "0" "a recently CLOSED step (advancement) exempts, though every open member is stale"

echo "== 8. exempt: the frontier is routed (reachable) =="
clear_stores
store alpha "$(root R1 CV1 dead-slot "$OLD")" \
            "$(step done1 R1 closed "$OLD" hq-dead hq-dead)" \
            "$(step front1 R1 open "$OLD" '' '' gc-toolkit/gc-toolkit.polecat)" \
            "$(convoy CV1 open)"
ready alpha "$(step front1 R1 open "$OLD" '' '' gc-toolkit/gc-toolkit.polecat)"
OUT="$(run_check)"; RC=$?
eq "$RC" "0" "a routed frontier is reachable (a pool has demand)"

echo "== 9. exempt: the frontier carries an EXECUTION route (the recovery-fix stamp) =="
clear_stores
store alpha "$(root R1 CV1 dead-slot "$OLD")" \
            "$(step done1 R1 closed "$OLD" hq-dead hq-dead)" \
            "$(step front1 R1 open "$OLD" '' '' '' gc-toolkit/gc-toolkit.polecat)" \
            "$(convoy CV1 open)"
ready alpha "$(step front1 R1 open "$OLD" '' '' '' gc-toolkit/gc-toolkit.polecat)"
OUT="$(run_check)"; RC=$?
eq "$RC" "0" "an execution-routed frontier reads as reachable"

echo "== 10. exempt: empty frontier (nothing ready) — a blocker names the wait =="
clear_stores
store alpha "$(root R1 CV1 dead-slot "$OLD")" \
            "$(step done1 R1 closed "$OLD" hq-dead hq-dead)" \
            "$(step front1 R1 open "$OLD")" \
            "$(convoy CV1 open)"
ready alpha
OUT="$(run_check)"; RC=$?
eq "$RC" "0" "no ready frontier is exempt"

echo "== 11. exempt: the only ready members are inert descriptor kinds (spec/scope) =="
clear_stores
store alpha "$(root R1 CV1 dead-slot "$OLD")" \
            "$(step done1 R1 closed "$OLD" hq-dead hq-dead)" \
            "$(step spec1 R1 open "$OLD" '' '' '' '' spec)" \
            "$(step scope1 R1 open "$OLD" '' '' '' '' scope)" \
            "$(convoy CV1 open)"
ready alpha "$(step spec1 R1 open "$OLD" '' '' '' '' spec)" \
            "$(step scope1 R1 open "$OLD" '' '' '' '' scope)"
OUT="$(run_check)"; RC=$?
eq "$RC" "0" "a descriptor-only frontier is not an executable frontier"

echo "== 12. held on purpose is a NOTE, not a finding =="
clear_stores
store alpha "$(root R1 CV1 dead-slot "$OLD" '"hold_reason":"operator parked this"')" \
            "$(step done1 R1 closed "$OLD" hq-dead hq-dead)" \
            "$(step front1 R1 open "$OLD")" \
            "$(convoy CV1 open)"
ready alpha "$(step front1 R1 open "$OLD")"
OUT="$(run_check)"; RC=$?
eq "$RC" "0" "a parked molecule does not error"
has "$OUT" "held on purpose" "it is reported as a held note"

echo "== 13. fail-safe: an unreadable roster declines the whole run =="
clear_stores
export SESSIONS_RC=7; OUT="$(run_check)"; RC=$?; unset SESSIONS_RC
eq "$RC" "1" "roster read failure warns (1)"
has "$OUT" "session list" "and says why"

echo "== 14. fail-safe: an empty roster declines (every molecule would look unheld) =="
clear_stores
printf '{"sessions":[]}' > "$TMP/sessions.json"
OUT="$(run_check)"; RC=$?
eq "$RC" "1" "empty roster warns (1)"
sessions "$(live hq-live gc-toolkit__other)"

echo "== 15. fail-safe: an unreadable store is a warning, not a strand =="
clear_stores
store alpha "$(root R1 CV1 dead-slot "$OLD")" \
            "$(step done1 R1 closed "$OLD" hq-dead hq-dead)" \
            "$(step front1 R1 open "$OLD")" \
            "$(convoy CV1 open)"
ready alpha "$(step front1 R1 open "$OLD")"
export BD_FAIL_STORE=alpha; OUT="$(run_check)"; RC=$?; unset BD_FAIL_STORE
eq "$RC" "1" "an unreadable store warns rather than erroring"
has "$OUT" "NOT checked" "and names it as unchecked"

echo "== 16. fail-safe: an unreadable work bead leaves the candidate unjudged =="
clear_stores
store alpha "$(root R1 CV1 dead-slot "$OLD")" \
            "$(step done1 R1 closed "$OLD" hq-dead hq-dead)" \
            "$(step front1 R1 open "$OLD")" \
            "$(convoy CV1 open)"
ready alpha "$(step front1 R1 open "$OLD")"
export BD_ID_FAIL_STORE=alpha; OUT="$(run_check)"; RC=$?; unset BD_ID_FAIL_STORE
eq "$RC" "1" "an unreadable work bead warns, not errors (landed is unproven)"
has "$OUT" "W-CV1, the bead its run works, could not be read" "…naming the bead it could not read"
hasnt "$OUT" "STRANDED" "and does not flag the unjudged candidate"

echo "== 16b. fail-safe: an unreadable run leaves the candidate unjudged =="
export RUN_LIB_STUB_FAIL="subject:R1"; OUT="$(run_check)"; RC=$?; RUN_LIB_STUB_FAIL=""
eq "$RC" "1" "an unreadable run warns, not errors (landed is unproven)"
has "$OUT" "its run could not be read" "…saying the run could not be read"
hasnt "$OUT" "STRANDED" "and does not flag the unjudged candidate"

echo "== 17. two rigs: a strand in beta is found while alpha is clean =="
clear_stores
store alpha "$(root A1 CVA live-clean "$FRESH")" "$(convoy CVA open)"
store beta  "$(root B1 CVB dead-slot "$OLD")" \
            "$(step done1 B1 closed "$OLD" hq-dead hq-dead)" \
            "$(step front1 B1 open "$OLD")" \
            "$(convoy CVB open)"
ready beta "$(step front1 B1 open "$OLD")"
OUT="$(run_check)"; RC=$?
eq "$RC" "2" "the strand in beta errors"
has "$OUT" "root B1" "names beta's stranded root"
hasnt "$OUT" "root A1" "does not name the clean alpha root"

echo "== 18. a temp file bash cannot write changes no answer =="
# Each run below reads a fixture whose answer turns on a loop or split that a
# here-string would leave empty under no_temp_files: the stores, roots, steps,
# ready ids, work-bead statuses and closed count behind a strand, the live
# roster behind an exemption, and the labels behind a held note.
clear_stores
store alpha "$(root R1 CV1 dead-slot "$OLD")" \
            "$(step done1 R1 closed "$OLD" hq-dead hq-dead gc-toolkit/gc-toolkit.polecat)" \
            "$(step front1 R1 open "$OLD")" \
            "$(convoy CV1 open)"
ready alpha "$(step front1 R1 open "$OLD")"
OUT="$(no_temp_files run_check)"; RC=$?
eq "$RC" "2" "a strand is still an error when no temp file can be written"
has "$OUT" "root R1" "…naming the stranded root"
has "$OUT" "STRANDED" "…labelled stranded"
has "$OUT" "1 step(s) closed, its work bead W-CV1 not landed (open)" "…with its closed count and its unlanded work bead"
clear_stores
sessions "$(live hq-new gc-toolkit__polecat-7-pool)"
store alpha "$(root R1 CV1 gc-toolkit__polecat-7-pool "$OLD")" \
            "$(step done1 R1 closed "$OLD" hq-dead hq-dead)" \
            "$(step front1 R1 open "$OLD")" \
            "$(convoy CV1 open)"
ready alpha "$(step front1 R1 open "$OLD")"
OUT="$(no_temp_files run_check)"; RC=$?
eq "$RC" "0" "a live affinity slot on the root still exempts it when no temp file can be written"
hasnt "$OUT" "STRANDED" "…and no strand is reported"
sessions "$(live hq-live gc-toolkit__other)"
clear_stores
store alpha "$(root R1 CV1 dead-slot "$OLD" '"hold_reason":"operator parked this"')" \
            "$(step done1 R1 closed "$OLD" hq-dead hq-dead)" \
            "$(step front1 R1 open "$OLD")" \
            "$(convoy CV1 open)"
ready alpha "$(step front1 R1 open "$OLD")"
OUT="$(no_temp_files run_check)"; RC=$?
eq "$RC" "0" "a parked molecule still does not error when no temp file can be written"
has "$OUT" "alpha: 1 started, session-less molecule(s) held on purpose" "…and its held note is still reported"

echo
echo "── $PASS passed, $FAIL failed ──"
[ "$FAIL" -eq 0 ]
