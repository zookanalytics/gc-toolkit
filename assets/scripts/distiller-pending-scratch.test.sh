#!/usr/bin/env bash
# distiller-pending-scratch.test.sh — mol-feedback-distiller's load-and-gate
# block owns every temp it allocates, the pending set included.
#
# The pending set outlives the block on purpose: the later blocks read it, and
# each block is its own shell, so the block cannot simply trap it. That makes
# the trap conditional, and a conditional cleanup has two failure directions —
# it can leak on an abort, or it can delete a set the later blocks still need.
# Both are asserted here, because either one alone is satisfiable by a wrong
# fix.
#
# A store whose observations cannot join the set aborts the block as an
# unreadable listing does, because the set it would hand on is short or gone.
# The set lost partway through the stores and a listing whose entries cannot be
# read as beads both reach that arm.
#
# The block is extracted verbatim between the distiller-pending-scratch
# markers and EXECUTED against stubs, so what passes is the shipped formula
# text and not a paraphrase of it.
#
# Hermetic: no gc, no city. TMPDIR is a private sandbox, so every allocation
# the block makes is countable, and the block runs in an empty cwd that must
# stay empty.

set -u

HERE="$(cd "$(dirname "$0")" && pwd)"
REPO="$HERE/../.."
TOML="$REPO/formulas/mol-feedback-distiller.toml"

PASS=0; FAIL=0
ok()  { PASS=$((PASS + 1)); printf '  ok    %s\n' "$1"; }
bad() { FAIL=$((FAIL + 1)); printf '  FAIL  %s\n        %s\n' "$1" "$2"; }
eq()  { if [ "$1" = "$2" ]; then ok "$3"; else bad "$3" "got '$1' want '$2'"; fi; }

SANDBOX="$(mktemp -d "${TMPDIR:-/tmp}/gctk-distiller-pending-test.XXXXXX")"
trap 'rm -rf "$SANDBOX"' EXIT
trap 'exit 130' INT; trap 'exit 143' TERM; trap 'exit 129' HUP

echo "── the block extracts ──"
# The formula body is a TOML basic string, so a backslash reaches the file
# doubled. `\\` is the only escape the block carries; the census below fails
# if another form appears, which would make this one-rule unescape wrong.
RAW_BLOCK="$(awk '
  /# >>> distiller-pending-scratch/ { inb = 1; next }
  /# <<< distiller-pending-scratch/ { inb = 0; next }
  inb' "$TOML")"

if [ -n "$RAW_BLOCK" ]; then
  ok "block extracted between distiller-pending-scratch markers"
else
  bad "block extracted between distiller-pending-scratch markers" "no marked block in $TOML"
  printf '\n%d passed, %d failed\n' "$PASS" "$FAIL"; exit 1
fi

ODD="$(printf '%s\n' "$RAW_BLOCK" | grep -c '\(^\|[^\\]\)\\\([^\\]\|$\)' || true)"
eq "$ODD" "0" "every backslash in the block is a TOML-doubled pair"

BLOCK="$(printf '%s\n' "$RAW_BLOCK" | sed 's/\\\\/\\/g; s/{{rig_list}}/r-alpha r-beta/g; s/{{memory_notes_per_run}}/200/g')"

printf '%s\n' "$BLOCK" > "$SANDBOX/block.sh"
if bash -n "$SANDBOX/block.sh" 2>"$SANDBOX/syntax.err"; then
  ok "extracted block is syntactically valid bash"
else
  bad "extracted block is syntactically valid bash" "$(cat "$SANDBOX/syntax.err")"
fi

# ── stubs ─────────────────────────────────────────────────────────────────
mkdir -p "$SANDBOX/bin" "$SANDBOX/stores" "$SANDBOX/pack/assets/scripts"

{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$SANDBOX/bin/gc" <<'STUB'
# Only `gc bd --rig=<R> list ...` is reachable from the block: the poured rig
# list means `gc rig list` is never called, so each store is a poured name.
# A store named by path is refused as gc refuses it (gc-bd.stub.sh).
[ "${1:-}" = bd ] && { "$STUB_GC_BD" refuse "${@:2}" || exit 1; }
rig=""
for a in "$@"; do
  case "$a" in --rig=*) rig="${a#--rig=}" ;; esac
done
# STUB_LOSE_SET_AT=<store> removes the pending set just before that store is
# listed, as anything that deletes scratch can. Of the block's temps, the set
# is the only one that holds a JSON array at that point.
if [ "$rig" = "${STUB_LOSE_SET_AT:-}" ]; then
  for t in "$TMPDIR"/gctk-feedback-distiller.*; do
    jq -e 'type == "array"' "$t" >/dev/null 2>&1 && rm -f "$t"
  done
fi
f="$STUB_STORE_DIR/$rig.json"
if [ -f "$f" ]; then cat "$f"; else printf 'no such store: %s\n' "$rig" >&2; exit 1; fi
STUB
chmod +x "$SANDBOX/bin/gc"

cat > "$SANDBOX/pack/assets/scripts/claim-close.sh" <<'STUB'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$STUB_CLOSE_LOG"
STUB
chmod +x "$SANDBOX/pack/assets/scripts/claim-close.sh"

# gctk memory due seeds the set with the due notes. STUB_MEMORY=fail stands
# for a gctk that prints nothing, as one that cannot run does.
cat > "$SANDBOX/gctk" <<'STUB'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$STUB_MEMORY_LOG"
[ "${STUB_MEMORY:-}" = fail ] && exit 1
printf '%s\n' '[{"memory_ref": "0123456789abcdef/a.md@0123456789abcdef", "memory_kind": "note", "created_at": "2026-08-01T00:00:00Z"}]'
STUB
chmod +x "$SANDBOX/gctk"

# write_store <path> <bead-id> <category> — one pending observation.
write_store() {
  jq -n --arg id "$2" --arg cat "$3" \
    '[{id: $id, status: "closed", created_at: "2026-08-01T00:00:00Z",
       metadata: {task_kind: "observation", "obs.category": $cat}}]' > "$1"
}

# run_block <label> — execute the extracted block with the fixtures now in
# place, in a fresh TMPDIR and a fresh empty cwd.
run_block() {
  label="$1"
  RUN_TMP="$SANDBOX/tmp-$label"; RUN_CWD="$SANDBOX/cwd-$label"
  mkdir -p "$RUN_TMP" "$RUN_CWD"
  : > "$SANDBOX/close-$label.log"
  {
    printf '%s\n' 'SC="$STUB_SC"'
    printf '%s\n' "$BLOCK"
  } > "$SANDBOX/run-$label.sh"
  (
    cd "$RUN_CWD" || exit 1
    TMPDIR="$RUN_TMP" \
    PATH="$SANDBOX/bin:$PATH" \
    STUB_STORE_DIR="$SANDBOX/stores" STUB_GC_BD="$HERE/gc-bd.stub.sh" \
    STUB_SC="$SANDBOX/pack/assets/scripts/claim-close.sh" \
    STUB_CLOSE_LOG="$SANDBOX/close-$label.log" \
    STUB_MEMORY_LOG="$SANDBOX/memory-$label.log" STUB_MEMORY="${STUB_MEMORY:-}" GCTK_BIN="$SANDBOX/gctk" \
    STUB_LOSE_SET_AT="${STUB_LOSE_SET_AT:-}" \
    GC_PACK_DIR="$SANDBOX/pack" GC_RIG_ROOT="" GC_CITY_PATH="" \
      bash "$SANDBOX/run-$label.sh"
  ) > "$SANDBOX/out-$label.txt" 2>&1
}

# leftovers <label> — every temp the block allocated that still exists.
leftovers() { find "$SANDBOX/tmp-$1" -maxdepth 1 -name 'gctk-feedback-distiller.*' | LC_ALL=C sort; }
count_leftovers() { leftovers "$1" | grep -c . || true; }

echo "── an unreadable store aborts the block and leaves nothing behind ──"
write_store "$SANDBOX/stores/r-alpha.json" tk-aaaaaa first-cat
printf '%s\n' '{"error":"store unreadable"}' > "$SANDBOX/stores/r-beta.json"
run_block abort

has_abort_msg="$(grep -c 'FAIL-SAFE: observation listing for store' "$SANDBOX/out-abort.txt" || true)"
eq "$has_abort_msg" "1" "abort path announced the fail-safe"
eq "$(grep -c -- '--outcome fail' "$SANDBOX/close-abort.log" || true)" "1" \
  "abort path closed the step --outcome fail"
eq "$(count_leftovers abort)" "0" \
  "abort path left no gctk-feedback-distiller.* temp behind"
eq "$(find "$SANDBOX/cwd-abort" -mindepth 1 | grep -c . || true)" "0" \
  "abort path wrote nothing into the cwd"

echo "── a readable set reaches the handoff and survives it ──"
write_store "$SANDBOX/stores/r-beta.json" tk-bbbbbb second-cat
run_block keep

eq "$(count_leftovers keep)" "1" \
  "handoff left exactly the pending set behind"
KEPT="$(leftovers keep)"
case "$KEPT" in
  *.next) bad "the surviving temp is the pending set, not its .next scratch" "kept: $KEPT" ;;
  "")     bad "the surviving temp is the pending set, not its .next scratch" "nothing survived" ;;
  *)      ok "the surviving temp is the pending set, not its .next scratch" ;;
esac

if [ -n "$KEPT" ] && [ -f "$KEPT" ]; then
  eq "$(jq -r '[.[] | select(.memory_ref == null)] | length' "$KEPT" 2>/dev/null || echo ERR)" "2" \
    "the pending set carries one observation from each store"
  eq "$(jq -r '[.[] | select(.memory_ref == null) | .obs_rig] | sort | join(",")' "$KEPT" 2>/dev/null || echo ERR)" "r-alpha,r-beta" \
    "each observation is tagged with the store it came from"
  eq "$(jq -r '[.[] | .memory_ref // empty] | join(",")' "$KEPT" 2>/dev/null || echo ERR)" "0123456789abcdef/a.md@0123456789abcdef" \
    "and the due memory notes seed it"
fi
eq "$(cat "$SANDBOX/memory-keep.log")" "memory due --limit 200" "the seed asks gctk for memory_notes_per_run notes"
eq "$(grep -c -- '--outcome fail' "$SANDBOX/close-keep.log" || true)" "0" \
  "handoff path closed no step --outcome fail"
eq "$(find "$SANDBOX/cwd-keep" -mindepth 1 | grep -c . || true)" "0" \
  "handoff path wrote nothing into the cwd"

echo "── a gctk that prints no due notes leaves the observations ──"
STUB_MEMORY=fail run_block nomem
NOMEM="$(leftovers nomem)"
if [ -n "$NOMEM" ] && [ -f "$NOMEM" ]; then
  eq "$(jq -r '[.[].obs_rig] | sort | join(",")' "$NOMEM" 2>/dev/null || echo ERR)" "r-alpha,r-beta" \
    "the pending set still carries every observation"
else
  bad "the pending set still carries every observation" "no pending set survived"
fi
eq "$(grep -c -- '--outcome fail' "$SANDBOX/close-nomem.log" || true)" "0" \
  "and the step does not fail"

echo "── a set lost partway through the stores aborts the block ──"
STUB_LOSE_SET_AT=r-beta run_block lost
eq "$(grep -c 'FAIL-SAFE: the observations of store r-beta did not reach the pending set' "$SANDBOX/out-lost.txt" || true)" "1" \
  "the fail-safe names the store that could not join the set"
eq "$(grep -c -- '--outcome fail' "$SANDBOX/close-lost.log" || true)" "1" \
  "and the step closes --outcome fail"
eq "$(count_leftovers lost)" "0" \
  "and no gctk-feedback-distiller.* temp is left behind"
eq "$(find "$SANDBOX/cwd-lost" -mindepth 1 | grep -c . || true)" "0" \
  "and nothing is written into the cwd"

echo "── a listing whose entries are not beads aborts the block ──"
# It is an array, so it passes the listing check, and only the merge can find
# that it holds no beads.
printf '%s\n' '[42]' > "$SANDBOX/stores/r-beta.json"
run_block short
eq "$(grep -c 'FAIL-SAFE: the observations of store r-beta did not reach the pending set' "$SANDBOX/out-short.txt" || true)" "1" \
  "the fail-safe names the store whose entries could not be read"
eq "$(grep -c -- '--outcome fail' "$SANDBOX/close-short.log" || true)" "1" \
  "and the step closes --outcome fail rather than handing on a short set"
eq "$(count_leftovers short)" "0" \
  "and no gctk-feedback-distiller.* temp is left behind"

printf '\n%d passed, %d failed\n' "$PASS" "$FAIL"
[ "$FAIL" -eq 0 ]
