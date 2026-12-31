#!/usr/bin/env bash
# gc-helm-handback.test.sh — the handback verb, which hands the hand-back a
# converse sitting is posting to gctk conversation handback, for a sitting
# whose prompt still names gc-helm.sh handback.
#
# Runs the REAL gc-helm.sh (via `sh`, as shipped). Covered:
#   (BRIDGE)   the hand-back on stdin and the conversation id reach gctk as
#              `conversation handback --file - <id>`, with gc-helm.sh's own
#              directory as the scripts gctk runs, and what gctk prints and
#              its exit are the verb's
#   (CITYBIN)  with no GCTK_BIN, the verb runs the gctk the city root holds
#   (NOGCTK)   with no gctk to run, the verb exits 3 and records nothing
#   (REAL)     through the real gctk, built from this checkout, over a stubbed
#              gc: a multi-line hand-back lands whole, as gc.handback beside
#              gc.handback_at, in one write pinned to the conversation's
#              store, and the verb's refusal of a bead that is not a
#              conversation is the bridge's exit
set -u

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SCRIPT="$HERE/gc-helm.sh"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-gc-helm-handback.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

PASS=0; FAIL=0
ok()     { PASS=$((PASS + 1)); echo "ok   - $1"; }
bad()    { FAIL=$((FAIL + 1)); echo "FAIL - $1"; }
eq()     { [ "$1" = "$2" ] && ok "$3" || bad "$3 (got '$1' want '$2')"; }
has()    { case "$1" in *"$2"*) ok "$3" ;; *) bad "$3 (missing '$2' in: $1)" ;; esac; }

[ -f "$SCRIPT" ] && ok "gc-helm.sh present" || bad "gc-helm.sh missing at $SCRIPT"

mkdir -p "$TMP/bin" "$TMP/store"
# Hermetic: no GC_* the session exports points the verb at the live city's gctk.
unset "${!GC_@}" GCTK_BIN GCTK_SCRIPTS_DIR 2>/dev/null || true
export TMPDIR="$TMP"

# --- gctk stub ----------------------------------------------------------------
# Logs its arguments, one a line, to $GCTK_ARGS, its stdin to $GCTK_STDIN and the
# scripts directory it was given to $GCTK_DIR, then prints what $GCTK_SAYS holds
# and exits $GCTK_EXIT, as gctk conversation handback prints its record or its
# refusal and exits.
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/bin/gctk-stub" <<'GCTK'
printf '%s\n' "$@" > "$GCTK_ARGS"
cat > "$GCTK_STDIN"
printf '%s' "${GCTK_SCRIPTS_DIR-unset}" > "$GCTK_DIR"
[ -z "${GCTK_SAYS:-}" ] || printf '%s\n' "$GCTK_SAYS"
exit "${GCTK_EXIT:-0}"
GCTK
chmod +x "$TMP/bin/gctk-stub"
export GCTK_ARGS="$TMP/gctk.args" GCTK_STDIN="$TMP/gctk.stdin" GCTK_DIR="$TMP/gctk.dir"

# run_handback <stdin-text> <args…> -> RC / OUT (stdout+stderr)
run_handback() {
    _in="$1"; shift
    rm -f "$GCTK_ARGS" "$GCTK_STDIN" "$GCTK_DIR"
    RC=0
    OUT="$(printf '%s' "$_in" | sh "$SCRIPT" handback "$@" 2>&1)" || RC=$?
}

HB='tk-subj — the board redesign

The new layout ships behind a flag, so nothing changes for anyone until it is
turned on.

Recommendation: turn the flag on for one week, then decide.'

echo "── handback hands its call to gctk ──"
GCTK_BIN="$TMP/bin/gctk-stub" GCTK_SAYS="gctk conversation handback: recorded on tk-conv at 2026-12-30T10:00:00Z" \
    run_handback "$HB
" tk-conv
eq "$RC" 0 "(BRIDGE) a hand-back gctk records exits 0"
eq "$(paste -s -d' ' - < "$GCTK_ARGS")" "conversation handback --file - tk-conv" "(BRIDGE) gctk is asked to record it from stdin on the conversation named"
if printf '%s\n' "$HB" | cmp -s - "$GCTK_STDIN"; then ok "(BRIDGE) …the hand-back on stdin, byte for byte"
else bad "(BRIDGE) …the hand-back on stdin, byte for byte (got '$(cat "$GCTK_STDIN" 2>/dev/null)')"; fi
eq "$(cat "$GCTK_DIR")" "$HERE" "(BRIDGE) …with gc-helm.sh's own directory as the scripts gctk runs"
has "$OUT" "recorded on tk-conv at 2026-12-30T10:00:00Z" "(BRIDGE) …and what gctk prints is the verb's"
GCTK_BIN="$TMP/bin/gctk-stub" GCTK_EXIT=2 GCTK_SAYS="gctk conversation handback: nothing to record" run_handback "" tk-conv
eq "$RC" 2 "(BRIDGE) gctk's refusal is the verb's exit"
GCTK_BIN="$TMP/bin/gctk-stub" GCTK_EXIT=4 run_handback "$HB" tk-conv
eq "$RC" 4 "(BRIDGE) …and so is a store that does not answer"

echo "── with no GCTK_BIN, the city's gctk ──"
mkdir -p "$TMP/city/.gc/services/gctk/bin"
cp "$TMP/bin/gctk-stub" "$TMP/city/.gc/services/gctk/bin/gctk"
GC_CITY_PATH="$TMP/city" run_handback "$HB" tk-conv
eq "$RC" 0 "(CITYBIN) the verb runs the gctk the city root holds"
eq "$(paste -s -d' ' - < "$GCTK_ARGS" 2>/dev/null)" "conversation handback --file - tk-conv" "(CITYBIN) …asking it the same"

echo "── with no gctk, nothing is recorded ──"
GCTK_BIN="$TMP/no-gctk" run_handback "$HB" tk-conv
eq "$RC" 3 "(NOGCTK) no gctk to run exits 3"
has "$OUT" "no gctk binary to record the hand-back with" "(NOGCTK) …saying why"
has "$OUT" "Nothing was recorded." "(NOGCTK) …and that nothing was recorded"

echo "── through the real gctk ──"
# gc stub, as the store adapter calls it: `rig list --json` names one rig,
# gc-toolkit, whose store is under $TMP/store, and `bd where --json <id>` names
# that store. `bd --rig=<name> list` answers the rows in $ROWS that --id names,
# and `bd --rig=<name> update` applies each --set-metadata pair to $ROWS and logs
# its arguments, the store's flag first, one a line between markers, to
# $UPDATES. A bd call that names a store by path is refused as gc refuses it
# (gc-bd.stub.sh). The rows are in the shape `gc bd list --json` prints: tk-conv
# a conversation, a task its sitting holds that tracks one bead, and tk-task a
# task that tracks none.
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/bin/gc" <<'GC'
if [ "${1:-} ${2:-}" = "rig list" ]; then
  jq -n --arg p "$STORE" '{rigs:[{name:"gc-toolkit", path:$p, prefix:"tk"}]}'
  exit 0
fi
[ "${1:-}" = bd ] || { echo "stub gc: unexpected call: gc $*" >&2; exit 1; }
shift
"$STUB_GC_BD" refuse "$@" || exit 1
scope=""
case "${1:-}" in --rig=*|--city=*) scope="$1"; shift ;; esac
case "${1:-}" in
  where) printf '{"path":"%s/.beads","prefix":"tk"}\n' "$STORE" ;;
  list)
    ids=""
    while [ $# -gt 0 ]; do case "$1" in --id) ids="$2"; shift 2 ;; --id=*) ids="${1#--id=}"; shift ;; *) shift ;; esac; done
    jq -c --arg ids "$ids" '[.[] | select(.id as $i | $ids | split(",") | index($i))]' "$ROWS" ;;
  update)
    shift; id="$1"
    { echo "<<update"; printf '%s\n' "$scope" "$@"; echo "update>>"; } >> "$UPDATES"
    while [ $# -gt 0 ]; do
      case "$1" in
        --set-metadata) kv="$2"; shift 2
          jq --arg id "$id" --arg k "${kv%%=*}" --arg v "${kv#*=}" 'map(if .id == $id then .metadata[$k] = $v else . end)' "$ROWS" > "$ROWS.t" \
            && mv "$ROWS.t" "$ROWS" ;;
        *) shift ;;
      esac
    done ;;
  *) echo "stub gc: unexpected call: gc bd $*" >&2; exit 1 ;;
esac
GC
chmod +x "$TMP/bin/gc"
export STORE="$TMP/store" ROWS="$TMP/rows.json" UPDATES="$TMP/updates" STUB_GC_BD="$HERE/gc-bd.stub.sh"
cat > "$ROWS" <<'ROWS'
[{"id":"tk-conv","title":"talk it over","issue_type":"task","status":"in_progress","assignee":"gc-toolkit/gc-toolkit.tk-conv","created_at":"2026-12-30T09:00:00Z","dependencies":[{"issue_id":"tk-conv","depends_on_id":"tk-subj","type":"tracks","created_at":"2026-12-30T09:00:00Z","created_by":"controller","metadata":"{}"}],"metadata":{}},
 {"id":"tk-task","title":"a bead","issue_type":"task","status":"in_progress","assignee":"gc-toolkit/gc-toolkit.polecat-1","created_at":"2026-12-30T09:00:00Z","metadata":{}}]
ROWS
ROOT="$(cd "$HERE/../.." && pwd)"
if ( cd "$ROOT/services/gctk" && go build -buildvcs=false -o "$TMP/gctk" ./cmd/gctk ) >"$TMP/gctk-build.log" 2>&1; then
    : > "$UPDATES"
    PATH="$TMP/bin:$PATH" GCTK_BIN="$TMP/gctk" run_handback "$HB
" tk-conv
    eq "$RC" 0 "(REAL) a hand-back on a conversation exits 0"
    eq "$(jq -r '.[] | select(.id == "tk-conv") | .metadata["gc.handback"]' "$ROWS")" "$HB" "(REAL) the stored hand-back is the text as piped in, every line of it"
    case "$(jq -r '.[] | select(.id == "tk-conv") | .metadata["gc.handback_at"]' "$ROWS")" in
      20[0-9][0-9]-[01][0-9]-[0-3][0-9]T[0-2][0-9]:[0-5][0-9]:[0-5][0-9]Z) ok "(REAL) gc.handback_at is a UTC timestamp" ;;
      *) bad "(REAL) gc.handback_at is a UTC timestamp (got '$(jq -r '.[0].metadata["gc.handback_at"]' "$ROWS")')" ;;
    esac
    eq "$(grep -c '^<<update$' "$UPDATES")" "1" "(REAL) one write lands it"
    eq "$(sed -n '2p' "$UPDATES")" "--rig=gc-toolkit" "(REAL) …pinned to the conversation's rig store, by the rig's name"
    has "$OUT" "recorded on tk-conv" "(REAL) the verb says where it recorded"
    : > "$UPDATES"
    PATH="$TMP/bin:$PATH" GCTK_BIN="$TMP/gctk" run_handback "$HB" tk-task
    eq "$RC" 2 "(REAL) a bead that is not a conversation exits 2"
    has "$OUT" "Nothing was recorded" "(REAL) …saying nothing was recorded"
    eq "$(cat "$UPDATES")" "" "(REAL) …and writes nothing"
else
    bad "(REAL) gctk did not build, so the real verb was NOT exercised: $(tail -3 "$TMP/gctk-build.log" | tr '\n' ' ')"
fi

echo
echo "gc-helm handback: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
