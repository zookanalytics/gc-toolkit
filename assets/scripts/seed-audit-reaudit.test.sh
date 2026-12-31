#!/usr/bin/env bash
# Hermetic test for assets/scripts/seed-audit-reaudit.sh — the one writer of the
# seed audit's re-audit. Stubbed gc over a JSON store; no live city, Dolt, or
# network. gctk's landing tests (services/gctk/internal/cli/prland_test.go) pin
# the landing order's hand-off to it. This suite pins the writer's own contract: the usage refusals; a base
# that is not the default branch, read from origin/HEAD, filing nothing; a filed
# re-audit carrying its identity in the create, listing the files, who found
# them and both ways a page goes stale, settled before it is slung on
# mol-polecat-work to the pool route, with the stdout line its callers quote;
# one live re-audit per base, whether dispatched, held, armed to re-sling once
# its wait clears, or never dispatched (adopted and slung), while a closed one
# or another base's files beside it; one call at a time per store, under the
# lock in the .beads directory gc bd where names, so a call that overlaps
# another's dedup read files nothing and the two file one re-audit, and no
# process a call's gc or scripts leave running holds the lock; the stops that
# dispatch nothing (an unanswered dedup query, a refused create, an unsettled
# priority, a sling that fails, a store gc names none of), each leaving what a
# retry adopts; and every metadata key it writes registered in lifecycle.toml.
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SUT="$HERE/seed-audit-reaudit.sh"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-seed-audit-reaudit-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT
# Host signing of commits must not make this suite need a signing agent.
export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=commit.gpgsign GIT_CONFIG_VALUE_0=false

PASS=0; FAIL=0
ok()  { PASS=$((PASS + 1)); echo "ok   - $1"; }
bad() { FAIL=$((FAIL + 1)); echo "FAIL - $1"; }
eq()  { if [ "$1" = "$2" ]; then ok "$3"; else bad "$3 (got '$1' want '$2')"; fi; }
hasin() { case "$1" in *"$2"*) return 0 ;; esac; return 1; }
has()   { if hasin "$1" "$2"; then ok "$3"; else bad "$3 (missing '$2')"; fi; }
hasnt() { if hasin "$1" "$2"; then bad "$3 (found '$2')"; else ok "$3"; fi; }

BIN="$TMP/bin"; mkdir -p "$BIN"

# The store is a JSON array of beads. Every call is logged, so a case reads
# what was written and in what order.
cat > "$BIN/gc" <<'STUB'
#!/usr/bin/env bash
set -u
STORE="${STUB_STORE:?}"
printf '%s\n' "$*" >> "${STUB_GC_LOG:?}"
# STUB_DAEMON leaves a process running past the call, as a gc that brings up a
# Dolt server does, and names it in that file for the case to stop.
if [ -n "${STUB_DAEMON:-}" ]; then
  sleep 30 </dev/null >/dev/null 2>&1 &
  echo "$!" >> "$STUB_DAEMON"
fi
if [ "${1:-}" = "sling" ]; then
  # A graph.v2 pour retires gc.routed_to and stamps gc.execution_routed_to=<pool>,
  # unless the case says the sling fails.
  shift; pool=""; bead=""
  while [ $# -gt 0 ]; do
    case "$1" in
      --rig|--on) shift ;;
      -*) ;;
      *) if [ -z "$pool" ]; then pool="$1"; elif [ -z "$bead" ]; then bead="$1"; fi ;;
    esac
    shift || true
  done
  [ -z "${STUB_SLING_FAIL:-}" ] || { echo "gc sling: the pool refused the pour" >&2; exit 1; }
  tmp=$(mktemp "${TMPDIR:-/tmp}/gctk-sar.XXXXXX")
  jq -c --arg id "$bead" --arg p "$pool" \
    'map(if .id == $id then (.metadata["gc.execution_routed_to"] = $p | .metadata |= del(.["gc.routed_to"])) else . end)' \
    "$STORE" > "$tmp" && mv "$tmp" "$STORE"
  exit 0
fi
# The roster pool-route.sh resolves the pool's template against: STUB_AGENTS,
# else this rig's polecat under the binding gc-toolkit. STUB_AGENTS_FAIL makes
# it unreadable.
if [ "${1:-} ${2:-}" = "agent list" ]; then
  [ -z "${STUB_AGENTS_FAIL:-}" ] || { echo "gc: agent list unavailable" >&2; exit 1; }
  roster='{"agents":[{"qualified_name":"gc-toolkit/gc-toolkit.polecat"}]}'
  printf '%s\n' "${STUB_AGENTS:-$roster}"
  exit 0
fi
# Any other non-bd command is a quiet success.
[ "${1:-}" = "bd" ] || exit 0
shift
case "${1:-}" in
  where)
    [ -z "${STUB_WHERE_FAIL:-}" ] || { echo "Error: no beads database found" >&2; exit 1; }
    printf '{"path":"%s","prefix":"re"}\n' "${STUB_BEADS:?}" ;;
  show)
    out=$(jq -c --arg id "$2" '[.[] | select(.id == $id)]' "$STORE")
    if [ "$(printf '%s' "$out" | jq 'length')" = "0" ]; then echo '{"error":"no issues found"}'
    else printf '%s\n' "$out"; fi ;;
  update)
    shift; id="$1"; shift
    tmp=$(mktemp "${TMPDIR:-/tmp}/gctk-sar.XXXXXX"); cp "$STORE" "$tmp"
    while [ $# -gt 0 ]; do
      case "$1" in
        --set-metadata) shift; k="${1%%=*}"; v="${1#*=}"
          jq -c --arg id "$id" --arg k "$k" --arg v "$v" \
            'map(if .id == $id then .metadata[$k] = $v else . end)' "$tmp" > "$tmp.n" && mv "$tmp.n" "$tmp" ;;
      esac
      shift || true
    done
    mv "$tmp" "$STORE"; echo "updated $id" ;;
  create)
    [ -z "${STUB_CREATE_FAIL:-}" ] || { echo '{"error":"the store refused the create"}'; exit 1; }
    shift
    title=""; body=""; cmeta='{}'; prio=2
    while [ $# -gt 0 ]; do
      case "$1" in
        --title) shift; title="${1:-}" ;;
        -d|--description) shift; body="${1:-}" ;;
        --metadata) shift; cmeta="${1:-}" ;;
        --priority=*) prio="${1#--priority=}" ;;
      esac
      shift || true
    done
    n=$(cat "$STUB_SEQ" 2>/dev/null || echo 0); n=$((n + 1)); printf '%s' "$n" > "$STUB_SEQ"
    tmp=$(mktemp "${TMPDIR:-/tmp}/gctk-sar.XXXXXX")
    jq -c --arg id "re-$n" --arg t "$title" --arg d "$body" --argjson m "$cmeta" --argjson p "$prio" \
      '. + [{"id":$id,"title":$t,"description":$d,"status":"open","assignee":"","priority":$p,"metadata":$m,"notes":""}]' \
      "$STORE" > "$tmp" && mv "$tmp" "$STORE"
    printf '{"id":"re-%s"}\n' "$n" ;;
  list)
    [ -z "${STUB_LIST_FAIL:-}" ] || { echo "Error: store unreachable" >&2; exit 1; }
    shift
    statuses=""; fields=()
    while [ $# -gt 0 ]; do
      case "$1" in
        --status=*) statuses="${1#--status=}" ;;
        --metadata-field) shift; fields+=("${1:-}") ;;
      esac
      shift || true
    done
    out=$(jq -c --arg st "$statuses" '[ .[] | (.status // "open") as $b
      | select($st == "" or (($st | split(",")) | index($b))) ]' "$STORE")
    for f in ${fields[@]+"${fields[@]}"}; do
      out=$(printf '%s' "$out" | jq -c --arg k "${f%%=*}" --arg v "${f#*=}" \
        '[ .[] | select(((((.metadata // {})[$k]) // "") | tostring) == $v) ]')
    done
    # STUB_LIST_HOLD holds the read's answer, taken from the store as it stood,
    # until the case removes that file, and marks the read with <file>.read, so
    # a second call can act in between.
    if [ -n "${STUB_LIST_HOLD:-}" ]; then
      : > "$STUB_LIST_HOLD.read"
      while [ -e "$STUB_LIST_HOLD" ]; do sleep 0.05; done
    fi
    printf '%s\n' "$out" ;;
esac
STUB
chmod +x "$BIN/gc"
# The priority writer, logged into the same call log so a case reads its order
# against the sling; STUB_SETTLE_RC makes it refuse.
cat > "$BIN/queue-priority" <<'STUB'
#!/usr/bin/env bash
printf 'settle %s\n' "$2" >> "${STUB_GC_LOG:?}"
if [ -n "${STUB_DAEMON:-}" ]; then
  sleep 30 </dev/null >/dev/null 2>&1 &
  echo "$!" >> "$STUB_DAEMON"
fi
[ -z "${STUB_SETTLE_RC:-}" ] || { echo "queue-priority: settle: could not take the priority lock" >&2; exit "$STUB_SETTLE_RC"; }
STUB
chmod +x "$BIN/queue-priority"
export PATH="$BIN:$PATH"
export GC_RIG="gc-toolkit"
export GC_QUEUE_PRIORITY_TOOL="$BIN/queue-priority"
export STUB_STORE="$TMP/store.json" STUB_GC_LOG="$TMP/gc.log" STUB_SEQ="$TMP/seq"
# The store's .beads directory, where the re-audit lock lives.
export STUB_BEADS="$TMP/rig/.beads"
mkdir -p "$STUB_BEADS"
LOCKFILE="$STUB_BEADS/seed-audit-reaudit.lock"
unset STUB_LIST_FAIL STUB_SETTLE_RC STUB_SLING_FAIL STUB_CREATE_FAIL STUB_WHERE_FAIL STUB_LIST_HOLD STUB_DAEMON

# The checkout the writer runs in: its origin/HEAD names the default branch.
repo() { # <dir> <default branch>
  git init -q "$1" && git -C "$1" symbolic-ref refs/remotes/origin/HEAD "refs/remotes/origin/$2"
}
repo "$TMP/main-repo" main
repo "$TMP/trunk-repo" trunk
mkdir -p "$TMP/no-repo"

# reset [<bead-json>...]: seed the store and clear the logs.
reset() {
  local rows="" b
  for b in "$@"; do rows="${rows:+$rows,}$b"; done
  printf '[%s]\n' "$rows" > "$STUB_STORE"
  : > "$STUB_GC_LOG"; printf '0' > "$STUB_SEQ"
}
run() { ( cd "${RUN_IN:-$TMP/main-repo}" && "$SUT" "$@" ); }
meta()    { jq -r --arg id "$1" --arg k "$2" 'first(.[] | select(.id == $id) | .metadata[$k]) // ""' "$STUB_STORE"; }
field()   { jq -r --arg id "$1" --arg k "$2" 'first(.[] | select(.id == $id) | .[$k]) // ""' "$STUB_STORE"; }
beads()   { jq 'length' "$STUB_STORE"; }
calls()   { grep -c -- "$1" "$STUB_GC_LOG" | tr -d ' '; }
ROUTE="gc-toolkit/gc-toolkit.polecat"
PAGES=(--page agents/claude.render.md --page formulas/mol-polecat-base.render.md)
reaudit() { # id [status] [assignee] [extra-metadata-json]
  printf '{"id":"%s","status":"%s","assignee":"%s","metadata":{"seed_audit_reaudit":"main","target":"main"%s},"notes":""}' \
    "$1" "${2:-open}" "${3:-}" "${4:-}"
}

echo "# --- usage ---"
reset
OUT=$(run 2>&1); RC=$?
eq "$RC" "1" "no --base is a usage error"
has "$OUT" "--base is required" "…naming the flag"
OUT=$(run --base "two words" 2>&1); RC=$?
eq "$RC" "1" "a --base that is no branch name is a usage error"
OUT=$(run --base main --frobnicate 2>&1); RC=$?
eq "$RC" "1" "an unknown flag is a usage error"
eq "$(calls 'bd ')" "0" "…and none of them reads or writes the store"

echo "# --- only the default branch is re-audited ---"
reset
OUT=$(run --base integration/x "${PAGES[@]}" 2>/dev/null); RC=$?
eq "$RC" "0" "a base that is not the default branch exits 0"
eq "$OUT" "none integration/x not-default" "…saying it is not the default branch"
eq "$(calls 'bd ')" "0" "…and reads or writes nothing"
OUT=$(RUN_IN="$TMP/trunk-repo" run --base trunk 2>/dev/null); RC=$?
eq "$RC" "0" "the default branch is read from origin/HEAD"
has "$OUT" "re-1 $ROUTE filed" "…so a checkout whose default is trunk re-audits trunk"
reset
OUT=$(RUN_IN="$TMP/trunk-repo" run --base main 2>/dev/null)
eq "$OUT" "none main not-default" "…and not main"
reset
OUT=$(RUN_IN="$TMP/no-repo" run --base main 2>/dev/null)
has "$OUT" "re-1 $ROUTE filed" "a checkout with no origin/HEAD takes main as the default"

echo "# --- the re-audit is filed whole and slung ---"
reset
OUT=$(run --base main "${PAGES[@]}" --seen-by "The merge gate, checking PR#7," 2>/dev/null); RC=$?
eq "$RC" "0" "a base with no live re-audit files one"
eq "$OUT" "re-1 $ROUTE filed" "…printing the line the merge gate quotes"
eq "$(beads)" "1" "…exactly one bead"
eq "$(meta re-1 seed_audit_reaudit)" "main" "…carrying its identity, the base"
eq "$(meta re-1 target)" "main" "…and the branch it lands on"
has "$(cat "$STUB_GC_LOG")" '--metadata {"seed_audit_reaudit":"main","target":"main"} --json' "…both written in the create itself"
eq "$(calls '^bd update re-1')" "0" "…with no second write to complete it"
eq "$(field re-1 title)" "Re-render the seed audit on main: its pages no longer render as committed" "…titled for the work"
BODY=$(field re-1 description)
has "$BODY" "- generated/seed-audit/agents/claude.render.md" "…listing each file it was handed"
has "$BODY" "- generated/seed-audit/formulas/mol-polecat-base.render.md" "…every one of them"
has "$BODY" "The merge gate, checking PR#7, found main stale in the files of generated/seed-audit below" "…and who found it"
has "$BODY" "The \`gc\` binary moves the text its builtin packs carry" "…naming a gc that moved its text as one way a page goes stale"
has "$BODY" "a landing whose render was made before another landing moved an input it renders" "…and a landing as the other"
has "$BODY" 'run `assets/scripts/render-seed-audit.sh` and commit generated/seed-audit as it renders' "…stating the work"
eq "$(field re-1 priority)" "2" "…at P2"
eq "$(meta re-1 gc.execution_routed_to)" "$ROUTE" "the pour stamps the pool route"
has "$(grep -- '^sling ' "$STUB_GC_LOG")" "--rig gc-toolkit $ROUTE re-1 --on mol-polecat-work" "…slung on mol-polecat-work"
SETTLE_AT=$(grep -n '^settle re-1$' "$STUB_GC_LOG" | cut -d: -f1)
SLING_AT=$(grep -n '^sling ' "$STUB_GC_LOG" | cut -d: -f1)
if [ -n "$SETTLE_AT" ] && [ -n "$SLING_AT" ] && [ "$SETTLE_AT" -lt "$SLING_AT" ]; then
  ok "…after it is settled at its priority"
else bad "…after it is settled at its priority (settle at '${SETTLE_AT:-none}', sling at '${SLING_AT:-none}')"; fi

echo "# --- the pool is the one the roster names, under the city's binding ---"
# A city that imports the pack as kit runs this rig's polecats as
# gc-toolkit/kit.polecat, and no agent answers to gc-toolkit/gc-toolkit.polecat.
reset
OUT=$(STUB_AGENTS='{"agents":[{"qualified_name":"gc-toolkit/kit.polecat"}]}' run --base main "${PAGES[@]}" 2>/dev/null); RC=$?
eq "$RC" "0" "a city that imports the pack under another key gets its re-audit"
eq "$OUT" "re-1 gc-toolkit/kit.polecat filed" "…routed to the pool under that key"
has "$(grep -- '^sling ' "$STUB_GC_LOG")" "--rig gc-toolkit gc-toolkit/kit.polecat re-1 --on mol-polecat-work" "…and slung there"
reset
OUT=$(STUB_AGENTS_FAIL=1 run --base main "${PAGES[@]}" 2>&1); RC=$?
eq "$RC" "2" "a roster that does not read leaves the re-audit no pool to go to"
has "$OUT" "nothing filed" "…so it says nothing was filed"
eq "$(beads)|$(calls '^sling ')" "0|0" "…and files and slings nothing"

echo "# --- one live re-audit per base ---"
reset "$(reaudit re-9 open "" ',"gc.execution_routed_to":"gc-toolkit/gc-toolkit.polecat"')"
OUT=$(run --base main "${PAGES[@]}" 2>&1); RC=$?
eq "$RC" "0" "a re-audit already dispatched exits 0"
has "$OUT" "re-9 $ROUTE in-flight" "…reporting it in flight"
eq "$(beads)" "1" "…filing no second one"
eq "$(calls '^sling ')" "0" "…and slinging nothing"
eq "$(calls '^agent list')" "0" "…at the cost of the dedup read alone, with no route to prove"

reset "$(reaudit re-9 in_progress "someone")"
OUT=$(run --base main 2>&1); RC=$?
eq "$RC" "0" "a re-audit someone holds exits 0"
has "$OUT" "re-9 - held" "…reporting it held"
has "$OUT" "held (status in_progress, assignee someone)" "…naming what holds it"
eq "$(beads)" "1" "…filing no second one"
eq "$(calls '^sling ')" "0" "…and slinging nothing"

reset "$(reaudit re-9 blocked)"
OUT=$(run --base main 2>/dev/null)
eq "$OUT" "re-9 - held" "a parked re-audit is left to whoever parked it"

# A declined run leaves its bead open, unassigned and unrouted, waiting on a
# human gate with a re-sling armed for when the gate closes (await-ruling.sh).
reset "$(reaudit re-9 open "" ',"gc.dispatch_when_ready":"gc-toolkit/gc-toolkit.polecat","resling_target":"gc-toolkit/gc-toolkit.polecat"')"
OUT=$(run --base main 2>&1); RC=$?
eq "$RC" "0" "a re-audit armed to re-sling once its wait clears exits 0"
has "$OUT" "re-9 - held" "…reporting it held"
has "$OUT" "held (armed for gc-toolkit/gc-toolkit.polecat)" "…naming the arm"
eq "$(beads)" "1" "…filing no second one"
eq "$(calls '^sling ')" "0" "…and slinging nothing past the wait"

reset '{"id":"re-9","status":"open","assignee":"","metadata":{"seed_audit_reaudit":"main","target":"main"},"notes":""}'
OUT=$(run --base main 2>&1); RC=$?
eq "$RC" "0" "a re-audit filed and never dispatched is adopted"
has "$OUT" "re-9 $ROUTE adopted" "…reporting it adopted"
eq "$(beads)" "1" "…filing no second one"
eq "$(meta re-9 gc.execution_routed_to)" "$ROUTE" "…and slung"

reset '{"id":"re-9","status":"open","assignee":"","metadata":{"seed_audit_reaudit":"main"},"notes":""}'
OUT=$(run --base main 2>&1); RC=$?
eq "$RC" "2" "an adopted re-audit short of its identity exits 2"
has "$OUT" "re-9 does not carry its whole identity (short: target)" "…naming the key it is short of"
eq "$(calls '^sling ')" "0" "…and slings nothing"
eq "$(calls '^bd update ')" "0" "…and writes nothing to repair it"

reset "$(reaudit re-9 closed "" ',"gc.execution_routed_to":"gc-toolkit/gc-toolkit.polecat"')" \
  '{"id":"re-8","status":"open","assignee":"","metadata":{"seed_audit_reaudit":"trunk","gc.execution_routed_to":"x"},"notes":""}'
OUT=$(run --base main 2>/dev/null); RC=$?
eq "$OUT" "re-1 $ROUTE filed" "a closed re-audit, and another base's live one, leave this base none"
eq "$(meta re-1 seed_audit_reaudit)" "main" "…so one is filed for it"

echo "# --- one call at a time per store ---"
reset
rm -f "$LOCKFILE"
OUT=$(run --base main 2>/dev/null)
eq "$OUT" "re-1 $ROUTE filed" "a call files under the store's re-audit lock"
if [ -f "$LOCKFILE" ]; then ok "…kept in the .beads directory gc bd where names"
else bad "…kept in the .beads directory gc bd where names (no $LOCKFILE)"; fi
WHERE_AT=$(grep -n '^bd where' "$STUB_GC_LOG" | head -1 | cut -d: -f1)
LIST_AT=$(grep -n '^bd list' "$STUB_GC_LOG" | head -1 | cut -d: -f1)
if [ -n "$WHERE_AT" ] && [ -n "$LIST_AT" ] && [ "$WHERE_AT" -lt "$LIST_AT" ]; then
  ok "…named before the dedup read"
else bad "…named before the dedup read (where at '${WHERE_AT:-none}', list at '${LIST_AT:-none}')"; fi
if flock -n "$LOCKFILE" true; then ok "…and freed by the call's exit"; else bad "…and freed by the call's exit"; fi

# Another call holds the lock until the case lets it go.
reset
: > "$TMP/keep"
( exec 8>>"$LOCKFILE"; flock 8; : > "$TMP/locked"; while [ -e "$TMP/keep" ]; do sleep 0.05; done ) &
HOLDER=$!
n=0; until [ -e "$TMP/locked" ] || [ "$n" -ge 100 ]; do sleep 0.05; n=$((n + 1)); done
OUT=$(run --base main "${PAGES[@]}" 2>&1); RC=$?
rm -f "$TMP/keep" "$TMP/locked"; wait "$HOLDER"
eq "$RC" "2" "a call that finds the store's re-audit lock held exits 2"
has "$OUT" "another call holds the store's re-audit lock ($LOCKFILE) while it reads or writes main's re-audit" "…naming the lock"
eq "$(calls '^bd list')|$(beads)|$(calls '^sling ')" "0|0|0" "…before its dedup read, filing and slinging nothing"

# Two calls overlap: the first reads no live bead and is held there, and the
# second runs while it is. Without the lock both read none, and each files and
# slings a re-audit.
reset
: > "$TMP/hold"
( STUB_LIST_HOLD="$TMP/hold" run --base main "${PAGES[@]}" >"$TMP/first.out" 2>/dev/null; echo "$?" >"$TMP/first.rc" ) &
FIRST=$!
n=0; until [ -e "$TMP/hold.read" ] || [ "$n" -ge 100 ]; do sleep 0.05; n=$((n + 1)); done
OUT=$(run --base main "${PAGES[@]}" 2>&1); RC=$?
rm -f "$TMP/hold" "$TMP/hold.read"; wait "$FIRST"
eq "$RC" "2" "a call that overlaps another's dedup read exits 2"
has "$OUT" "this call filed nothing, and a retry reads what that call left" "…saying a retry reads what the other call left"
eq "$(cat "$TMP/first.rc")|$(cat "$TMP/first.out")" "0|re-1 $ROUTE filed" "…while the call holding the lock files the base's re-audit"
eq "$(beads)|$(calls '^bd create')|$(calls '^sling ')" "1|1|1" "…one bead, one create and one sling between them"
OUT=$(run --base main 2>/dev/null)
eq "$OUT" "re-1 $ROUTE in-flight" "…and a retry reads it in flight"

reset
rm -f "$TMP/daemons"
OUT=$(STUB_DAEMON="$TMP/daemons" run --base main 2>/dev/null)
eq "$OUT" "re-1 $ROUTE filed" "a call whose gc and scripts leave processes running files its re-audit"
if flock -n "$LOCKFILE" true; then ok "…and none of those processes holds the lock once it exits"
else bad "…and none of those processes holds the lock once it exits"; fi
while read -r pid; do kill "$pid" 2>/dev/null; done < "$TMP/daemons"

echo "# --- stops that dispatch nothing ---"
reset
OUT=$(STUB_LIST_FAIL=1 run --base main 2>&1); RC=$?
eq "$RC" "2" "a dedup query that does not answer exits 2"
has "$OUT" "dedup query failed" "…saying why"
eq "$(beads)" "0" "…and files nothing"

reset
OUT=$(STUB_WHERE_FAIL=1 run --base main 2>&1); RC=$?
eq "$RC" "2" "a store gc bd where does not name exits 2"
has "$OUT" "gc bd where named no store here" "…saying no lock can hold its re-audits"
eq "$(calls '^bd list')|$(beads)" "0|0" "…reading and filing nothing"

reset
OUT=$(STUB_SETTLE_RC=1 run --base main 2>&1); RC=$?
eq "$RC" "2" "a re-audit whose priority does not settle exits 2"
has "$OUT" "re-1 did not settle at its priority" "…naming the bead"
has "$OUT" "could not take the priority lock" "…with the writer's own reason"
eq "$(calls '^sling ')" "0" "…and slings nothing"
OUT=$(run --base main 2>/dev/null); RC=$?
eq "$OUT" "re-1 $ROUTE adopted" "…while a retry adopts and slings it"
eq "$(beads)" "1" "…filing no second one"

reset
OUT=$(STUB_SLING_FAIL=1 run --base main 2>&1); RC=$?
eq "$RC" "2" "a sling that fails exits 2"
has "$OUT" "sling to $ROUTE failed (gc sling: the pool refused the pour)" "…with the sling's own reason"
eq "$(meta re-1 gc.routed_to)" "" "…and stamps no bare route in its place"

reset
OUT=$(STUB_CREATE_FAIL=1 run --base main 2>&1); RC=$?
eq "$RC" "2" "a create the store refuses exits 2"
has "$OUT" "the re-audit create failed: the store refused the create" "…with bd's reason"
has "$OUT" "a retry adopts the bead by seed_audit_reaudit=main if it was written anyway" "…and what a retry does"
eq "$(beads)|$(calls '^sling ')" "0|0" "…filing and slinging nothing"


echo "# --- metadata-key drift against lifecycle.toml ---"
# A key the writer stamps that nothing registers is state no audit can account
# for. The identity rides the create's payload, outside a flag extraction, so
# its keys are read off what the create wrote.
REGISTERED=$(sed -n '/^# The metadata-key registry/,$p' "$HERE/../../lifecycle/lifecycle.toml" \
  | sed 's/#.*//' | grep -oE '"[^"]+"' | tr -d '"' | sort -u)
reset; run --base main >/dev/null 2>&1
WRITTEN=$(jq -r '.[0].metadata | keys[] | select(startswith("gc.") | not)' "$STUB_STORE" | sort -u)
has "$WRITTEN" "seed_audit_reaudit" "the extraction reads the writer's identity"
UNREGISTERED=$(printf '%s\n' "$WRITTEN" \
  | grep -Fxv -f <(printf '%s\n' "$REGISTERED") | tr '\n' ' ' | sed 's/ *$//') || true
eq "$UNREGISTERED" "" "every metadata key seed-audit-reaudit.sh writes is registered in lifecycle.toml"

echo
echo "===================="
echo "PASS=$PASS FAIL=$FAIL"
[ "$FAIL" -eq 0 ] || exit 1
