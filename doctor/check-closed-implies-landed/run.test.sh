#!/usr/bin/env bash
# Hermetic test for doctor/check-closed-implies-landed (I5). Stub gc/bd only.
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# gc's own handling of the store a gc bd call names, refused by path and found
# by rig or city, before the bd stub answers (gc-bd.stub.sh).
export GC_BD_STUB="$HERE/../../assets/scripts/gc-bd.stub.sh"
CHECK="$HERE/run.sh"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-check-closed-implies-landed-test.XXXXXX")"; trap 'rm -rf "$TMP"' EXIT
PASS=0; FAIL=0
ok()  { PASS=$((PASS + 1)); echo "ok   - $1"; }
bad() { FAIL=$((FAIL + 1)); echo "FAIL - $1"; }
eq()  { if [ "$1" = "$2" ]; then ok "$3"; else bad "$3 (got '$1' want '$2')"; fi; }
has() { case "$1" in *"$2"*) ok "$3" ;; *) bad "$3 (missing '$2' in: $1)" ;; esac; }
hasnt() { case "$1" in *"$2"*) bad "$3 (found '$2')" ;; *) ok "$3" ;; esac; }

mkdir -p "$TMP/bin" "$TMP/stores" "$TMP/alpha"
cat > "$TMP/rigs.json" <<EOF
{"rigs":[{"name":"alpha","path":"$TMP/alpha"}]}
EOF
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/bin/gc" <<'GC'
case "$1 $2" in
  "rig list")
    # RIGS_FAIL_TIMES>0 fails the first N calls of a run, then succeeds — a
    # transient blip the check must retry past. RIGS_RC (persistent) applies to
    # every call. RIGS_ATTEMPT_FILE counts calls within one run so the transient
    # window is per-run, not global.
    ft="${RIGS_FAIL_TIMES:-0}"
    if [ "$ft" -gt 0 ] && [ -n "${RIGS_ATTEMPT_FILE:-}" ]; then
      n=0; [ -f "$RIGS_ATTEMPT_FILE" ] && n=$(cat "$RIGS_ATTEMPT_FILE")
      n=$((n + 1)); printf '%s' "$n" > "$RIGS_ATTEMPT_FILE"
      [ "$n" -le "$ft" ] && exit 1
    fi
    rc="${RIGS_RC:-0}"; [ "$rc" -eq 0 ] || exit "$rc"; cat "$RIGS_JSON" ;;
  "bd "*)    shift; VIA_GC_BD=1 exec "$GC_BD_STUB" run "$RIGS_JSON" "$(dirname "$0")/bd" "$@" ;;
  *) exit 0 ;;
esac
GC
# Deliberately looser than bd: it serves the whole store whatever the query
# filters on, so a fixture can feed the check rows the real `--has-metadata-key`
# would have withheld. That is what proves the check's own anchor test rather
# than the query's.
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/bin/bd" <<'BD'
# The check reaches the store through `gc bd`; a direct `bd` is the regression
# this guard catches, so only the gc stub above may run this one.
[ -n "${VIA_GC_BD:-}" ] || { echo "stub bd: called directly, not through gc bd" >&2; exit 127; }
printf '%s\n' "$*" >> "${BD_ARGS:-/dev/null}"
db=""; prev=""
for a in "$@"; do [ "$prev" = "--db" ] && db="$a"; prev="$a"; done
name=$(basename "$(dirname "$db")")
[ "$name" = "${BD_FAIL_STORE:-}" ] && exit 3
f="$STORES/$name.json"; if [ -f "$f" ]; then cat "$f"; else printf '[]'; fi
BD
chmod +x "$TMP/bin/gc" "$TMP/bin/bd"
export PATH="$TMP/bin:$PATH" STORES="$TMP/stores" BD_ARGS="$TMP/bd-args.log" RIGS_ATTEMPT_FILE="$TMP/rigs-attempts.log"
run_check() { : > "$BD_ARGS"; : > "$RIGS_ATTEMPT_FILE"; RIGS_JSON="$TMP/rigs.json" GC_PACK_DIR="$TMP" bash "$CHECK" 2>&1; }
bead() { printf '{"id":"%s","status":"closed","parent":null,"metadata":%s}' "$1" "$2"; }
# The full shape: a bead's status and parent decide whether it is the anchor.
beadx() { printf '{"id":"%s","status":"%s","parent":%s,"metadata":%s}' "$1" "$2" \
    "$(if [ "$3" = "-" ]; then printf 'null'; else printf '"%s"' "$3"; fi)" "$4"; }
store() { local IFS=,; printf '[%s]' "$*" > "$TMP/stores/alpha.json"; }

# --- 1. healthy terminal shapes pass -----------------------------------------
store "$(bead c-1 '{"merge_result":"merged","merged_sha":"abc123"}')" \
      "$(bead c-2 '{"merge_result":"abandoned"}')" \
      "$(bead c-3 '{"merge_result":"blocked"}')"
OUT=$(run_check); RC=$?
eq "$RC" "0" "merged+sha and explicit terminal states pass"
has "$OUT" "OK:" "the pass message is the OK line"
ARGS=$(cat "$BD_ARGS")
has "$ARGS" "--all" "the scan spans every status — an OPEN parent is what proves a closed bead is not the anchor"
has "$ARGS" "--has-metadata-key merge_result" "merge_result is the candidate net, not the anchor test"
has "$ARGS" "--limit 0" "the scan is not truncated by a default limit"

# --- 2. closed but not landed (the 2026-08-23 shape) --------------------------
store "$(bead c-4 '{"merge_result":"pull_request_pending","pr_url":"https://x/pr/4"}')" \
      "$(bead c-5 '{"merge_result":"pull_request_head_changed"}')"
OUT=$(run_check); RC=$?
eq "$RC" "2" "closed with merge_result=pull_request_pending/pull_request_head_changed is an ERROR"
has "$OUT" "c-4" "the pending husk is named"
has "$OUT" "https://x/pr/4" "the stranded PR is named"
has "$OUT" "c-5" "the head-changed husk is named"

# --- 2b. closed on the pending record -----------------------------------------
store "$(bead c-r1 '{"merge_result":"pull_request_pending","pr_url":"https://x/pr/11"}')" \
      "$(bead c-r2 '{"merge_result":"pull_request_head_changed","pr_url":"https://x/pr/12"}')"
OUT=$(run_check); RC=$?
eq "$RC" "2" "closed with an open PR on the pending record is an ERROR"
has "$OUT" "c-r1" "the pending husk is named"
has "$OUT" "https://x/pr/11" "…with its PR"
has "$OUT" "c-r2" "the head-changed husk is named"
has "$OUT" "the landing order records a PR's end only on a bead that is not closed" "…and why nothing lands it"
has "$OUT" "gc bd update c-r1 --set-metadata merge_result=mr_merged --set-metadata merged_sha=<the full 40-character merge commit id> --set-metadata pr_merged_at=<the PR's mergedAt>" \
    "…and a merged PR's repair writes the whole mr_merged record the landing order settles, the sha in full"
hasnt "$OUT" "lifecycle.sh" "…with repairs that do not go through the old record's machine"
store "$(bead c-r3 '{"merge_result":"mr_merged","merged_sha":"abc123"}')" \
      "$(bead c-r4 '{"merge_result":"pull_request_closed_unmerged"}')"
OUT=$(run_check); RC=$?
eq "$RC" "0" "the landing order's mr_merged with its sha, and an exception a person closed, pass"
store "$(bead c-r5 '{"merge_result":"mr_merged"}')"
OUT=$(run_check); RC=$?
eq "$RC" "1" "the landing order's mr_merged with NO merged_sha is a WARNING"
has "$OUT" "c-r5" "…naming the unevidenced landing"

# --- 3. merged with no evidence -----------------------------------------------
store "$(bead c-6 '{"merge_result":"merged"}')"
OUT=$(run_check); RC=$?
eq "$RC" "1" "closed merged with NO merged_sha is a WARNING, not an error"
has "$OUT" "c-6" "the unevidenced landing is named"
has "$OUT" "merged_sha" "the warning names the missing evidence"

# --- 4. unanchored closed beads are out of scope --------------------------------
store "$(bead c-7 '{"merge_result":""}')"
OUT=$(run_check); RC=$?
eq "$RC" "0" "an empty merge_result on a closed bead is not a finding here"

# --- 5. carrying merge_result is not being an anchor ----------------------------
# A rework child of an OPEN anchor: same branch, stamped by the same machinery.
# The landing order reads the anchor, so the child's stamp strands nothing.
store "$(beadx a-1 open - '{"merge_result":"pull_request_head_changed","branch":"polecat/a-1"}')" \
      "$(beadx k-1 closed a-1 '{"merge_result":"pull_request_head_changed","branch":"polecat/a-1"}')"
OUT=$(run_check); RC=$?
eq "$RC" "0" "a rework child sharing its open anchor's branch is not a finding"
hasnt "$OUT" "k-1" "the child is not named"
has "$OUT" "1 closed bead(s) carry merge_result but are not anchors" "the exemption is counted, not silent"

# A chain of them: each child is cleared by the parent one hop up.
store "$(beadx a-1 open - '{"merge_result":"pull_request_head_changed","branch":"polecat/a-1"}')" \
      "$(beadx k-1 closed a-1 '{"merge_result":"pull_request_head_changed","branch":"polecat/a-1"}')" \
      "$(beadx k-2 closed k-1 '{"merge_result":"pull_request_head_changed","branch":"polecat/a-1"}')"
OUT=$(run_check); RC=$?
eq "$RC" "0" "a rework chain clears one hop at a time, not just the first child"

# The anchor's own state is judged on its own: exempting children never
# silences the bead the landing order would actually have read.
store "$(beadx a-2 closed - '{"merge_result":"pull_request_pending","pr_number":"9","pr_url":"https://x/pr/9"}')" \
      "$(beadx k-3 closed a-2 '{"merge_result":"pull_request_pending","pr_number":"9"}')"
OUT=$(run_check); RC=$?
eq "$RC" "2" "a closed unlanded ANCHOR is still an error when its children are exempt"
has "$OUT" "a-2" "the anchor is named"
hasnt "$OUT" "bead k-3" "its child is not reported as a second copy of the same defect"

# The anchor may have landed since: the child's stale stamp is still not the
# thing that strands a PR, and its parent needs no state test to prove it.
store "$(beadx a-3 closed - '{"merge_result":"merged","merged_sha":"deadbee","pr_number":"568"}')" \
      "$(beadx k-4 closed a-3 '{"merge_result":"pull_request_pending","pr_number":"568"}')"
OUT=$(run_check); RC=$?
eq "$RC" "0" "a child of an anchor that has since landed is not a finding"

# The guard: a parent edge alone exempts nothing. A convoy child is an anchor
# in its own right, and its parent names different work.
store "$(beadx p-1 open - '{"merge_result":"pull_request_head_changed","branch":"polecat/p-1"}')" \
      "$(beadx c-8 closed p-1 '{"merge_result":"pull_request_pending","branch":"polecat/c-8","pr_url":"https://x/pr/8"}')"
OUT=$(run_check); RC=$?
eq "$RC" "2" "a child whose parent names DIFFERENT work is judged as the anchor it is"
has "$OUT" "c-8" "the convoy child is named"

# A parent that carries no merge_result is no anchor either.
store "$(beadx p-2 open - '{"branch":"polecat/p-2"}')" \
      "$(beadx c-9 closed p-2 '{"merge_result":"pull_request_pending","branch":"polecat/p-2"}')"
OUT=$(run_check); RC=$?
eq "$RC" "2" "a parent with no merge_result cannot clear its child"

# --- 6. a disposed bead carries its own terminal state ---------------------------
# A listing row carries every edge the bead has, one onto another rig's bead
# included, by depends_on_id and type.
store '{"id":"c-10","status":"closed","parent":null,"metadata":{"merge_result":"pull_request_pending"},"dependencies":[{"issue_id":"c-10","depends_on_id":"s-1","type":"supersedes"}]}' \
      '{"id":"c-10d","status":"closed","parent":null,"metadata":{"merge_result":"pull_request_head_changed"},"dependencies":[{"issue_id":"c-10d","depends_on_id":"c-1","type":"duplicates"}]}' \
      '{"id":"c-10x","status":"closed","parent":null,"metadata":{"merge_result":"pull_request_pending"},"dependencies":[{"issue_id":"c-10x","depends_on_id":"zz-9","type":"supersedes"}]}'
OUT=$(run_check); RC=$?
eq "$RC" "0" "a supersedes or duplicates edge IS the explicit terminal state the OK line promises"
hasnt "$OUT" "c-10" "the disposed beads are not named"
has "$OUT" "3 disposed onto a successor" "the disposals are counted, an edge into another store's bead among them"
# The retired successor key alone records nothing a reader acts on.
store "$(bead c-10k '{"merge_result":"pull_request_pending","gc.superseded_by":"s-1"}')" \
      '{"id":"c-10r","status":"closed","parent":null,"metadata":{"merge_result":"pull_request_pending"},"dependencies":[{"issue_id":"c-10r","depends_on_id":"s-1","type":"related"}]}'
OUT=$(run_check); RC=$?
eq "$RC" "2" "the retired gc.superseded_by key, and an edge of another type, leave the bead judged"
has "$OUT" "c-10k" "the bead with only the retired key is named"
has "$OUT" "c-10r" "the bead with only a related edge is named"

# --- 7. the remedy states the ledger's fact, never the PR's -----------------------
store "$(bead c-11 '{"merge_result":"pull_request_pending","existing_pr":"https://x/pr/11"}')"
OUT=$(run_check); RC=$?
eq "$RC" "2" "a stranded anchor is an error however it records its PR"
has "$OUT" "https://x/pr/11" "existing_pr identifies the PR when pr_url is absent"

store "$(bead c-11b '{"merge_result":"pull_request_pending","pr_url":"","existing_pr":"https://x/pr/11"}')"
OUT=$(run_check); RC=$?
has "$OUT" "https://x/pr/11" "a pr_url stamped EMPTY reads the same as an absent one"
has "$OUT" "merge_result=mr_merged --set-metadata merged_sha" "a stale stamp after a real landing is recorded, not reopened"
has "$OUT" "--status=open" "an unlanded anchor can come back to the refinery"
hasnt "$OUT" "will never merge" "the check is ledger-only; it does not assert what the PR did"

# --- 8. fail-CLOSED ------------------------------------------------------------
OUT=$(RIGS_RC=1 run_check); RC=$?
eq "$RC" "1" "a PERSISTENTLY failing \`gc rig list\` warns, never passes (retries exhausted)"
# A transient failure — the enumeration fails a few times, then succeeds — is
# retried, not filed as a blocking all-rigs finding: the scan recovers and
# reports the real verdict.
store "$(bead c-13 '{"merge_result":"merged","merged_sha":"abc123"}')"
OUT=$(RIGS_FAIL_TIMES=2 run_check); RC=$?
eq "$RC" "0" "a transient \`gc rig list\` failure is retried, then the scan runs"
has "$OUT" "OK:" "the recovered run reports the landing verdict, not the enumeration abort"
hasnt "$OUT" "cannot determine" "a transient blip is not filed as an all-rigs finding"
OUT=$(BD_FAIL_STORE=alpha run_check); RC=$?
eq "$RC" "1" "an unreadable store warns"
has "$OUT" "NOT checked" "the warning says the store was skipped"
printf 'not json' > "$TMP/stores/alpha.json"
OUT=$(run_check); RC=$?
eq "$RC" "1" "an unparseable store listing warns"

# --- 9. offline-safe: the check never calls gh ----------------------------------
if grep -qE '(^|[^a-z])gh[[:space:]]' < <(grep -vE '^[[:space:]]*#' "$CHECK"); then
    bad "the check shells out to gh — it is specified ledger-only"
else
    ok "the check is ledger-only (no gh calls)"
fi

# --- disk pressure must not forge an all-clear --------------------------------
# bash backs a `<<<` here-string with a temp file; under disk pressure that file
# cannot be staged, the redirection fails silently (the check is set -u, not
# set -e), and the loop runs zero times — so the pre-fix check read a non-empty
# store as empty and printed the OK line. The fix stages every enumeration
# through a checked `mktemp -d`, so a failing `mktemp` aborts the run non-clean.
# A failing `mktemp` command is a NO-OP on the pre-fix `<<<` (bash's here-string
# temp is internal, never the mktemp command), which is exactly what makes this
# case fail against the pre-fix script and so proves it discriminates.
store "$(bead c-dp '{"merge_result":"pull_request_pending","pr_url":"https://x/pr/dp"}')"
# Mirror: with a working mktemp the fixture yields its finding, so the
# disk-pressure assertions below are not vacuously satisfied by an empty store.
OUT=$(run_check); RC=$?
eq "$RC" "2" "mirror: the fixture reports its finding when mktemp works"
has "$OUT" "c-dp" "mirror: the finding names the bead"
# Now fail every mktemp — the hermetic stand-in for a full /tmp — and re-run.
cat > "$TMP/bin/mktemp" <<'MK'
#!/usr/bin/env bash
echo "mktemp: stubbed disk-pressure failure" >&2
exit 1
MK
chmod +x "$TMP/bin/mktemp"
OUT=$(run_check); RC=$?
rm -f "$TMP/bin/mktemp"
eq "$RC" "1" "a temp-file failure warns (1) — it neither passes (0) nor errors (2)"
has "$OUT" "not an all-clear" "it says the run could not scan, not that the invariant holds"
hasnt "$OUT" "OK:" "it does not forge the clean all-clear line"
hasnt "$OUT" "c-dp" "the store is not reported clean — the run is non-clean, not a false pass"

echo
echo "check-closed-implies-landed: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
