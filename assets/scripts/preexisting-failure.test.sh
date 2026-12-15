#!/usr/bin/env bash
# Hermetic test for assets/scripts/preexisting-failure.sh — one tracker per
# failure already red on a base branch. Stubbed gc over a JSON store; no live
# city, Dolt, or network.
#
# The load-bearing case is the RETITLE. A fixer renames the tracker to name the
# fix, so a lookup that matches only the title loses it, and the next gate to
# meet the red files a duplicate P1 while the fix is in review. The lookup
# matches the key stamped in the create, which a retitle leaves in place. The
# second is DRIFT: two gates that type their own tokens for one lint finding
# ("SC1087 gc-helm.sh", "SC1087 in gc-helm.sh") never meet, so the key is
# derived from the failure and a hand-typed one is refused. The third is a
# TITLE that merely contains the key ("Pre-existing failure:
# TestReconcileSessionBeads", "Fix TestFoo flake"): a bug is the key's tracker
# only by its stamp, so none of those is taken for it. The fourth is a FOLD: a
# triage closes trackers into a batch that clears them, and the batch carries
# no stamp, so a lookup that reads only live trackers files the red again while
# the batch is still open. The lookup follows the most recently closed
# tracker's disposition edge to the live bead that carries the failure, and a
# tracker that was fixed or ruled not needed still lets the next red file. The
# fifth is a RACE: two filers that meet one red at once each read no tracker
# and file one, so the lookup and the create run under the store's filing lock,
# and the second filer finds the first one's tracker.
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SUT="$HERE/preexisting-failure.sh"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-preexisting-failure-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

PASS=0; FAIL=0
ok()  { PASS=$((PASS + 1)); echo "ok   - $1"; }
bad() { FAIL=$((FAIL + 1)); echo "FAIL - $1"; }
eq()  { if [ "$1" = "$2" ]; then ok "$3"; else bad "$3 (got '$1' want '$2')"; fi; }
hasin() { grep -qF -- "$2" <<< "$1"; }
has()   { if hasin "$1" "$2"; then ok "$3"; else bad "$3 (missing '$2')"; fi; }
hasnt() { if hasin "$1" "$2"; then bad "$3 (found '$2')"; else ok "$3"; fi; }

BIN="$TMP/bin"; mkdir -p "$BIN"

# The walk from a closed tracker is `gctk bead carrier`'s, built from this tree,
# which reads the store through the gc stub below.
( cd "$HERE/../../services/gctk" && go build -buildvcs=false -o "$TMP/gctk" ./cmd/gctk ) >"$TMP/gctk-build.log" 2>&1 \
  || { echo "FAIL - gctk did not build: $(tail -3 "$TMP/gctk-build.log" | tr '\n' ' ')"; exit 1; }
export GCTK_BIN="$TMP/gctk" GC_NO_API=1

# ── gc stub ──────────────────────────────────────────────────────────
# A JSON bead store with the list/create/show surface the script uses. List
# filters the way bd does: --status takes one comma list, --title-contains is a
# case-insensitive substring, --metadata-field is an exact match, and
# --closed-after compares the close time. --metadata rides the create, as bd
# merges it. Failure shapes:
#   STUB_LIST_FAIL     list exits non-zero
#   STUB_LIST_EMPTY    list exits 0 with empty stdout (bd's fail-open shape)
#   STUB_LIST_OBJECT   list answers an error object at exit 0
#   STUB_LIST_IGNORE   a filter the list silently drops: metadata-field or
#                      status
#   STUB_CREATE_FAIL   create refuses and files nothing
#   STUB_CREATE_NO_ID  create files the bead but answers an empty id
#   STUB_CREATE_DROP_META  create files the bead without its metadata
#   STUB_CREATE_META   create files the bead with this metadata instead
#   STUB_SHOW_FAILS    the first N shows fail, in the STUB_SHOW_SHAPE shape:
#                      exit (non-zero, nothing on stdout), empty (exit 0,
#                      nothing on stdout), object (an error object at exit 0)
#                      or other (the bead's row under another bead's id)
#   STUB_ROW_FAIL_ID   every `list --id` of this id fails, in the shape
#                      STUB_ROW_SHAPE names: exit, empty or object, as above
#   STUB_SLING_FAIL    sling exits non-zero, as one whose rig names no
#                      default sling target does
#   STUB_CREATE_DELAY  create waits this many seconds before it files
#   STUB_WHERE_FAIL    where exits non-zero, naming no store directory
# A where answers STUB_BEADS as the store's .beads directory. A call made with
# fd 9 open, the descriptor the filing lock is held on, is logged as "fd9".
# A list --id answers that bead's row, or [] when the store does not hold it, and
# hides a gate unless --include-gates lifts that, as bd's type suppression does
# whatever the --id names. A show of an id the store does not hold answers bd's
# error object at exit 1, and leaves out an edge marked "external", one onto a bead
# in another rig's store, as bd's show does and its list does not. A sling that
# succeeds prints its result on stdout, as gc's does.
cat > "$BIN/gc" <<'STUB'
#!/usr/bin/env bash
set -u
STORE="${STUB_STORE:?}"
printf '%s\n' "$*" >> "${STUB_LOG:?}"
[ -e /dev/fd/9 ] && printf 'fd9 %s\n' "$*" >> "$STUB_LOG"
if [ "${1:-}" = "sling" ]; then
  [ -n "${STUB_SLING_FAIL:-}" ] && { echo 'gc sling: rig "rig-a" has no default_sling_target or default_sling_targets' >&2; exit 1; }
  echo "Started workflow tk-wf1 (formula \"mol-polecat-work\") → rig-a/polecat"
  exit 0
fi
[ "${1:-}" = "bd" ] || exit 0
shift
case "${1:-}" in
  list)
    [ -n "${STUB_LIST_FAIL:-}" ] && { echo "bd: down" >&2; exit 1; }
    [ -n "${STUB_LIST_EMPTY:-}" ] && exit 0
    [ -n "${STUB_LIST_OBJECT:-}" ] && { echo '{"error":"database is locked"}'; exit 0; }
    shift
    st=""; ty=""; tc=""; after=""; fields=(); idf=""; gates=""
    while [ $# -gt 0 ]; do
      case "$1" in
        --id) shift; idf="${1:-}" ;;
        --include-gates) gates=1 ;;
        --status=*) st="${1#--status=}" ;;
        --status|-s) shift; st="${1:-}" ;;
        --type=*) ty="${1#--type=}" ;;
        --type|-t) shift; ty="${1:-}" ;;
        --title-contains) shift; tc="${1:-}" ;;
        --title-contains=*) tc="${1#--title-contains=}" ;;
        --metadata-field) shift; fields+=("${1:-}") ;;
        --metadata-field=*) fields+=("${1#--metadata-field=}") ;;
        --closed-after) shift; after="${1:-}" ;;
        --closed-after=*) after="${1#--closed-after=}" ;;
      esac
      shift || true
    done
    if [ -n "$idf" ]; then
      if [ "$idf" = "${STUB_ROW_FAIL_ID:-}" ]; then
        case "${STUB_ROW_SHAPE:-exit}" in
          exit)   echo "bd: database is locked" >&2; exit 1 ;;
          empty)  exit 0 ;;
          object) echo '{"error":"database is locked"}'; exit 0 ;;
        esac
      fi
      jq -c --arg id "$idf" --arg gates "$gates" \
        '[ .[] | select(.id == $id) | select($gates != "" or ((.issue_type // "") != "gate")) ]' "$STORE"
      exit 0
    fi
    ign="${STUB_LIST_IGNORE:-}"
    out=$(cat "$STORE")
    if [ -n "$st" ] && [ "$ign" != "status" ]; then
      out=$(printf '%s' "$out" | jq -c --arg st ",$st," '[ .[] | select((.status // "open") as $s | $st | contains("," + $s + ",")) ]')
    fi
    [ -n "$ty" ] && out=$(printf '%s' "$out" | jq -c --arg t "$ty" '[ .[] | select((.issue_type // "") == $t) ]')
    [ -n "$tc" ] && out=$(printf '%s' "$out" | jq -c --arg t "$tc" '[ .[] | select((.title // "") | ascii_downcase | contains($t | ascii_downcase)) ]')
    if [ "$ign" != "metadata-field" ]; then
      for f in ${fields[@]+"${fields[@]}"}; do
        out=$(printf '%s' "$out" | jq -c --arg k "${f%%=*}" --arg v "${f#*=}" '[ .[] | select(((.metadata // {})[$k] // "") == $v) ]')
      done
    fi
    [ -n "$after" ] && out=$(printf '%s' "$out" | jq -c --arg a "$after" '[ .[] | select((.closed_at // "") >= $a) ]')
    printf '%s\n' "$out" ;;
  show)
    shift; id="${1:-}"
    fail=""
    if [ -n "${STUB_SHOW_FAILS:-}" ]; then
      c=$(cat "$STUB_SEQ.show" 2>/dev/null || echo 0); c=$((c + 1)); printf '%s' "$c" > "$STUB_SEQ.show"
      [ "$c" -le "$STUB_SHOW_FAILS" ] && fail=1
    fi
    if [ -n "$fail" ]; then
      case "${STUB_SHOW_SHAPE:-exit}" in
        exit)   echo "bd: database is locked" >&2; exit 1 ;;
        empty)  exit 0 ;;
        object) echo '{"error":"database is locked"}'; exit 0 ;;
        other)  jq -c --arg id "$id" '[ .[] | select(.id == $id) | .id = "tk-elsewhere" ]' "$STORE"; exit 0 ;;
      esac
    fi
    out=$(jq -c --arg id "$id" '[ .[] | select(.id == $id)
          | if has("dependencies") then .dependencies |= map(select(.external != true)) else . end ]' "$STORE")
    if [ "$(printf '%s' "$out" | jq 'length')" = "0" ]; then
      echo '{"error":"no issues found matching the provided IDs"}'
      exit 1
    else
      printf '%s\n' "$out"
    fi ;;
  where)
    [ -n "${STUB_WHERE_FAIL:-}" ] && { echo "bd: no beads database found" >&2; exit 1; }
    jq -nc --arg p "${STUB_BEADS:?}" '{path: $p, prefix: "tk"}' ;;
  create)
    [ -n "${STUB_CREATE_FAIL:-}" ] && { echo "bd: create refused" >&2; exit 1; }
    [ -n "${STUB_CREATE_DELAY:-}" ] && sleep "$STUB_CREATE_DELAY"
    shift
    title=""; body=""; design=""; ty="task"; prio=""; meta="{}"
    while [ $# -gt 0 ]; do
      case "$1" in
        --title) shift; title="${1:-}" ;;
        --title=*) title="${1#--title=}" ;;
        -d|--description) shift; body="${1:-}" ;;
        --design) shift; design="${1:-}" ;;
        --type|-t) shift; ty="${1:-}" ;;
        --type=*) ty="${1#--type=}" ;;
        --priority|-p) shift; prio="${1:-}" ;;
        --priority=*) prio="${1#--priority=}" ;;
        --metadata) shift; meta="${1:-}" ;;
      esac
      shift || true
    done
    [ -n "${STUB_CREATE_DROP_META:-}" ] && meta="{}"
    [ -n "${STUB_CREATE_META:-}" ] && meta="$STUB_CREATE_META"
    n=$(cat "${STUB_SEQ:?}" 2>/dev/null || echo 0); n=$((n + 1)); printf '%s' "$n" > "$STUB_SEQ"
    jq -c --arg id "tk-new$n" --arg t "$title" --arg d "$body" --arg g "$design" \
          --arg ty "$ty" --arg p "$prio" --argjson m "$meta" \
      '. + [{id: $id, status: "open", issue_type: $ty, priority: $p, title: $t,
             description: $d, design: $g, metadata: $m, closed_at: null}]' \
      "$STORE" > "$STORE.n" && mv "$STORE.n" "$STORE"
    if [ -n "${STUB_CREATE_NO_ID:-}" ]; then printf '{"id":""}\n'; else printf '{"id":"tk-new%s"}\n' "$n"; fi ;;
esac
exit 0
STUB
chmod +x "$BIN/gc"

export PATH="$BIN:$PATH"
export STUB_STORE="$TMP/store.json" STUB_LOG="$TMP/gc.log" STUB_SEQ="$TMP/seq" STUB_BEADS="$TMP/beads"
mkdir -p "$STUB_BEADS"

# bead <id> <status> <type> <title> [<metadata json>] [<closed_at>]
bead() {
  jq -nc --arg id "$1" --arg st "$2" --arg ty "$3" --arg t "$4" \
        --argjson m "${5:-null}" --arg c "${6:-}" \
    '{id: $id, status: $st, issue_type: $ty, title: $t, metadata: $m,
      closed_at: (if $c == "" then null else $c end)}'
}
# store <bead json>... — reset the store, the call log and the id sequence.
store() {
  local IFS=,
  printf '[%s]\n' "$*" > "$STUB_STORE"
  : > "$STUB_LOG"; rm -f "$STUB_SEQ" "$STUB_SEQ.show"
}
run() {
  OUT=$("$SUT" "$@" 2>"$TMP/err"); RC=$?
  ERR=$(cat "$TMP/err")
}
creates() { grep -c '^bd create' "$STUB_LOG"; }
shows() { grep -c '^bd show' "$STUB_LOG"; }
slings() { grep -c '^sling' "$STUB_LOG"; }
field() { jq -r --arg id "$1" ".[] | select(.id == \$id) | $2" "$STUB_STORE"; }
# closed <id> <closed_at> <metadata json> [<close reason>] [<notes>] — a closed
# bead carrying the close reason and the notes bd shows for it. A "ptr" member
# of the metadata (ptr below) is the bead's disposition edge, and becomes the
# edge on its row as `bd show` prints it: the far bead's id and the edge's type.
closed() {
  jq -nc --arg id "$1" --arg c "$2" --argjson m "$3" --arg r "${4:-}" --arg n "${5:-}" \
    '{id: $id, status: "closed", issue_type: "bug", title: "A closed bead", metadata: ($m | del(.ptr)),
      closed_at: $c, close_reason: $r, notes: $n}
     + (if $m.ptr then {dependencies: [{id: $m.ptr.to, dependency_type: $m.ptr.type}]} else {} end)'
}
# ptr <key> <successor> [<type>] — what bead-rehome.sh leaves on a bead it closed
# into <successor>: its supersedes edge, or under <type> duplicates its
# duplicates edge, with the tracker stamp for <key> when <key> is not empty.
ptr() {
  jq -nc --arg k "$1" --arg s "$2" --arg t "${3:-supersedes}" \
    '(if $k == "" then {} else {failure_key: $k} end) + {ptr: {to: $s, type: $t}}'
}
# reason <kind phrase> <successor> — the close reason bead-rehome.sh writes.
reason() { printf '%s %s in rig:gc-toolkit — closed by a triage sitting' "$1" "$2"; }

echo "# key: one failure, one key"
run key --test TestReconcile/drain_ack_async
eq "$RC/$OUT" "0/TestReconcile" "a Go subtest suffix is dropped at the first slash"
run key --test "    --- FAIL: TestReconcile/other_case (0.21s)"
eq "$RC/$OUT" "0/TestReconcile" "a pasted --- FAIL line yields the same function key"
run key --test test_widget_rebase
eq "$RC/$OUT" "0/test_widget_rebase" "a pytest function is its own key"
run key --test assets/scripts/pr-facts.test.sh
eq "$RC" "2" "a suite path is refused as a test function"
has "$ERR" "--target" "the refusal names --target for a suite file"
run key --test timeout
eq "$RC" "2" "a word that is no test function is refused"
run key --target ./assets//scripts/pr-facts.test.sh/
eq "$RC/$OUT" "0/assets/scripts/pr-facts.test.sh" "a target path is spelled repo-relative: no ./, no //, no trailing /"
run key --target internal/api/genclient:14:2
eq "$RC/$OUT" "0/internal/api/genclient" "a trailing :line:col is dropped from a target"
run key --lint ShellCheck ./assets/scripts/gc-helm.sh:120:5
A="$OUT"
run key --lint shellcheck assets/scripts/render-seed-audit.sh:1233
eq "$A" "shellcheck" "a lint key is the linter alone, lower-cased"
eq "$OUT" "$A" "two files one linter flags meet at one key"
run key --lint shellcheck
eq "$RC/$OUT" "0/shellcheck" "--lint with no path keys the linter"
run key --lint "go vet" services/helm
eq "$RC/$OUT" "0/go-vet" "a two-word linter is joined into one word"
run key --lint doc-filing docs/design-convoy.md:1:
eq "$RC/$OUT" "0/doc-filing" "a learned-rule finding keys on the rule"
run key --lint shellcheck "<repo-relative path>"
eq "$RC" "2" "a path after the linter is checked: a placeholder is refused"
run key --lint shellcheck assets/scripts/a.sh assets/scripts/b.sh
eq "$RC" "2" "--lint takes one path at most"
run key --target "<repo-relative path>"
eq "$RC" "2" "an unsubstituted placeholder is refused, never keyed"
run key --target /etc/hosts
eq "$RC" "2" "an absolute path outside the checkout is refused"
run key --target ../elsewhere/x.sh
eq "$RC" "2" "a path that climbs out of the checkout is refused"
mkdir -p "$TMP/repo/sub"
git -C "$TMP/repo" init -q 2>/dev/null
TOP=$(git -C "$TMP/repo" rev-parse --show-toplevel)
OUT=$(cd "$TMP/repo" && "$SUT" key --target "$TOP/sub/x.sh:3" 2>/dev/null); RC=$?
eq "$RC/$OUT" "0/sub/x.sh" "an absolute path inside the checkout is made repo-relative"

echo "# find: the stamp alone, never a title"
store "$(bead tk-fix open bug 'Reconcile scans the process table only when a prune consults it' '{"failure_key":"TestReconcile"}')"
run find TestReconcile
eq "$RC/$OUT" "0/tk-fix" "a RETITLED tracker is found by its stamp"
hasnt "$(cat "$STUB_LOG")" "--title-contains" "the lookup never lists by title"
store "$(bead tk-old in_progress bug 'Pre-existing failure: TestReconcile — misses the async window')"
run find TestReconcile
eq "$RC/$OUT" "0/" "an unstamped bug titled with the key is not its tracker"
store "$(bead tk-long open bug 'Pre-existing failure: TestReconcileSessionBeads_drain')"
run find TestReconcile
eq "$RC/$OUT" "0/" "a title naming a longer test function is not the tracker of its prefix"
store "$(bead tk-gen open bug 'Pre-existing failure: internal/api/genclient')"
run find internal/api
eq "$RC/$OUT" "0/" "a title naming a path below the key is not the key's tracker"
store "$(bead tk-flake open bug 'Fix TestFoo flake by raising timeout')"
run find TestFoo
eq "$RC/$OUT" "0/" "a bug whose title merely mentions the key is not its tracker"
store "$(bead tk-other open bug 'Pre-existing failure: TestReconcileAll' '{"failure_key":"TestReconcileAll"}')"
run find TestReconcile
eq "$RC/$OUT" "0/" "a bead stamped with another key is not this key's tracker, though its title contains it"
run find TestReconcileAll
eq "$RC/$OUT" "0/tk-other" "the same bead is its own key's tracker"
store "$(bead tk-old open bug 'Pre-existing failure: TestReconcile')" \
      "$(bead tk-fix open bug 'Fix the reconcile window' '{"failure_key":"TestReconcile"}')"
run find TestReconcile
eq "$OUT" "tk-fix" "the stamped tracker is found, never an unstamped bug titled with the key"
for st in open in_progress blocked deferred hooked pinned; do
  store "$(bead tk-live "$st" bug 'Renamed by its fixer' '{"failure_key":"TestReconcile"}')"
  run find TestReconcile
  eq "$OUT" "tk-live" "a $st tracker is live"
done
store "$(bead tk-done closed bug 'Renamed by its fixer' '{"failure_key":"TestReconcile"}' 2026-10-09T08:00:00Z)"
run find TestReconcile
eq "$RC/$OUT" "0/" "a closed tracker is not live"
run find TestReconcile --closed-after 2026-10-04
eq "$RC/$OUT" "0/tk-done" "the landed-fix check finds the closed tracker by its stamp"
run find TestReconcile --closed-after 2026-10-10
eq "$RC/$OUT" "0/" "a tracker closed before the cutoff is not a recent fix"
store "$(bead tk-done closed bug 'Pre-existing failure: TestReconcile' null 2026-10-09T08:00:00Z)"
run find TestReconcile --closed-after 2026-10-04
eq "$RC/$OUT" "0/" "the landed-fix check takes no unstamped closed bug by its title"
run find TestReconcile --closed-after "last week"
eq "$RC" "2" "--closed-after takes a date"

echo "# find: an unread store is unknown, never none"
store "$(bead tk-fix open bug 'Renamed' '{"failure_key":"TestReconcile"}')"
STUB_LIST_FAIL=1 run find TestReconcile
eq "$RC/$OUT" "1/" "a list that exits non-zero fails the lookup"
STUB_LIST_EMPTY=1 run find TestReconcile
eq "$RC/$OUT" "1/" "an empty stdout fails the lookup"
STUB_LIST_OBJECT=1 run find TestReconcile
eq "$RC/$OUT" "1/" "an error object fails the lookup"
has "$ERR" "not proof the tracker is missing" "the failure says why it is not an all-clear"
store "$(bead tk-stranger open bug 'Unrelated bug' '{"failure_key":"TestOther"}')"
STUB_LIST_IGNORE=metadata-field run find TestReconcile
eq "$OUT" "" "a listing that dropped the stamp filter cannot pass a stranger off as the tracker"
store "$(bead tk-twin open bug 'Pre-existing failure: TestReconcile')"
STUB_LIST_IGNORE=metadata-field run find TestReconcile
eq "$OUT" "" "nor an unstamped bug titled with the key"
store "$(bead tk-done closed bug 'Renamed' '{"failure_key":"TestReconcile"}' 2026-10-09T08:00:00Z)"
STUB_LIST_IGNORE=status run find TestReconcile
eq "$OUT" "" "a listing that dropped the status filter cannot pass a closed tracker off as live"

echo "# find and file take only a key the script derives"
store
for k in "SC1087 in gc-helm.sh" "SC1087 gc-helm.sh" "<failing test name>" "" "shellcheck  x.sh" "shellcheck " "./x.sh"; do
  run find "$k"
  eq "$RC" "2" "find refuses the hand-typed key '$k'"
done
run file "SC1087 in gc-helm.sh" --message "log"
eq "$RC/$(creates)" "2/0" "file refuses a hand-typed key and files nothing"

echo "# file: the stamp rides the create"
store
run file "shellcheck" --message 'SC1087 at line 120: `$x[1]` reads as $x then [1]'
eq "$RC/$OUT" "0/tk-new1" "file prints the new tracker's id"
eq "$(creates)" "1" "exactly one bead is created"
eq "$(field tk-new1 .title)" "Pre-existing failure: shellcheck" "the title carries the key"
eq "$(field tk-new1 .issue_type)/$(field tk-new1 .priority)" "bug/1" "it is a P1 bug"
eq "$(field tk-new1 '.metadata.failure_key')" "shellcheck" "the key is stamped as failure_key"
hasnt "$(cat "$STUB_LOG")" "bd update" "the stamp rides the create, not a second write"
has "$(field tk-new1 .description)" 'SC1087 at line 120: `$x[1]` reads as $x then [1]' "the evidence is the body, verbatim"
has "$(field tk-new1 .description)" '`failure_key` metadata, `shellcheck`' "the body names the key a gate finds it by"
eq "$(field tk-new1 .design)" "" "nothing is filed in .design, which no reader reads"
REGISTERED=$(sed -n '/^# The metadata-key registry/,$p' "$HERE/../../lifecycle/lifecycle.toml" \
  | sed 's/#.*//' | grep -oE '"[^"]+"' | tr -d '"' | sort -u)
UNREGISTERED=$(field tk-new1 '.metadata | keys[]' | grep -Fxv -f <(printf '%s\n' "$REGISTERED") | tr '\n' ' ') || true
eq "$UNREGISTERED" "" "every metadata key the filing writes is registered in lifecycle.toml"

echo "# file: the tracker it files goes to be fixed"
eq "$(grep '^sling' "$STUB_LOG")" "sling tk-new1" "the new tracker is slung once, naming no target and no formula, so its rig's default sling target takes it on that agent's default formula"
LAST_SHOW=$(grep -n '^bd show' "$STUB_LOG" | tail -n 1 | cut -d: -f1)
SLING_AT=$(grep -n '^sling' "$STUB_LOG" | cut -d: -f1)
[ -n "$SLING_AT" ] && [ "$SLING_AT" -gt "${LAST_SHOW:-0}" ] && ok "it is slung once the read-back has confirmed its stamp" || bad "it is slung once the read-back has confirmed its stamp (sling at line ${SLING_AT:-none}, last show at ${LAST_SHOW:-none})"
has "$ERR" "sent tk-new1 to be fixed" "the filing says the tracker was sent"
has "$ERR" "Started workflow tk-wf1" "the sling's own result goes to stderr"
hasnt "$(cat "$STUB_LOG")" "hold" "nothing holds it for placement"

echo "# file: the retitled tracker is still the key's tracker"
jq -c 'map(if .id == "tk-new1" then .title = "Quote the array reads in gc-helm.sh" else . end)' "$STUB_STORE" > "$STUB_STORE.n" && mv "$STUB_STORE.n" "$STUB_STORE"
run find "shellcheck"
eq "$OUT" "tk-new1" "after its fixer retitles it, the lookup still finds it"
: > "$STUB_LOG"
run file "shellcheck" --message "seen again"
eq "$RC/$OUT/$(creates)" "0/tk-new1/0" "a second filing files nothing and prints the live tracker"
has "$ERR" "already tracked as tk-new1" "it says the key was already tracked"
eq "$(slings)" "0" "a tracker the lookup finds is not slung again: it was sent when it was filed"

echo "# file: a live twin found at filing time, a closed one not"
store "$(bead tk-twin blocked bug 'Renamed by its fixer' '{"failure_key":"TestReconcile"}')"
run file TestReconcile --message "seen"
eq "$RC/$OUT/$(creates)" "0/tk-twin/0" "a live twin filed since the caller's lookup is found by its stamp, not duplicated"
eq "$(slings)" "0" "the live twin it finds is not slung: a sling would step past whatever holds it"
store "$(bead tk-old blocked bug 'Pre-existing failure: TestReconcile — misses the window')"
run file TestReconcile --message "seen"
eq "$RC/$OUT/$(creates)" "0/tk-new1/1" "an unstamped bug titled with the key does not stop the filing"
eq "$(field tk-new1 '.metadata.failure_key')" "TestReconcile" "the tracker filed beside it carries the stamp"
store "$(bead tk-done closed bug 'Fixed it' '{"failure_key":"TestReconcile"}' 2026-10-09T08:00:00Z)"
run file TestReconcile --message "red again after the fix landed"
eq "$RC/$(creates)" "0/1" "a closed tracker with no successor does not suppress the filing: a red that outlives a fix is new"
eq "$(grep '^sling' "$STUB_LOG")" "sling tk-new1" "the red that outlives a fix is sent to be fixed again"

echo "# find and file: a tracker a fold closed answers through the live bead its failure moved to"
K="shellcheck"
store "$(closed tk-folded 2026-10-09T07:17:10Z "$(ptr "$K" tk-batch)" "$(reason "folded into" tk-batch)")" \
      "$(bead tk-batch open task 'batch: clear the pre-existing shellcheck tracker set')"
run find "$K"
eq "$RC/$OUT" "0/tk-batch" "a closed twin folded into a live batch answers with the batch"
has "$ERR" "closed tracker tk-folded moved the failure to tk-batch" "the answer names the closed tracker it came through"
hasnt "$(cat "$STUB_LOG")" "--title-contains" "the successor is reached by its edge, never by a title"
run file "$K" --message "seen again"
eq "$RC/$OUT/$(creates)" "0/tk-batch/0" "a closed twin with a live successor files nothing"
hasnt "$(cat "$STUB_LOG")" "fd9 " "the chain's walk, which runs under the filing lock, holds none of its descriptor"
has "$ERR" "tracked by tk-batch" "the filing says which bead tracks the key"
eq "$(slings)" "0" "the live bead a fold moved the failure to is not slung: it carries the failure already"
for st in in_progress blocked deferred hooked pinned; do
  store "$(closed tk-folded 2026-10-09T07:17:10Z "$(ptr "$K" tk-batch)" "$(reason "folded into" tk-batch)")" \
        "$(bead tk-batch "$st" task 'batch: clear the pre-existing shellcheck tracker set')"
  run find "$K"
  eq "$OUT" "tk-batch" "a $st successor is live"
done
store "$(closed tk-fixed 2026-10-09T08:00:00Z "{\"failure_key\":\"$K\"}" "Fixed on main")"
run find "$K"
eq "$RC/$OUT" "0/" "a closed twin with no successor tracks nothing"
run file "$K" --message "red again after the fix landed"
eq "$RC/$(creates)" "0/1" "a closed twin with no successor still files"

echo "# find: the chain runs through every bead that closed onward"
store "$(closed tk-folded 2026-10-09T07:17:10Z "$(ptr "$K" tk-batch1)" "$(reason "folded into" tk-batch1)")" \
      "$(closed tk-batch1 2026-10-10T07:00:00Z "$(ptr "" tk-batch2)" "$(reason "re-homed to" tk-batch2)")" \
      "$(bead tk-batch2 open task 'batch: the lint debt, re-homed')"
run find "$K"
eq "$RC/$OUT" "0/tk-batch2" "a batch that re-homed onward passes the failure to the bead it moved to"
has "$ERR" "tk-folded moved the failure to tk-batch2" "the answer names the tracker the chain began at"
store "$(closed tk-folded 2026-10-09T07:17:10Z "$(ptr "$K" tk-batch1)" "$(reason "folded into" tk-batch1)")" \
      "$(closed tk-batch1 2026-10-10T07:00:00Z '{"gc.work_outcome":"shipped"}' "Merged to main")"
run find "$K"
eq "$RC/$OUT" "0/" "a batch that landed ends the chain: the failure was fixed there"
run file "$K" --message "red after the batch landed"
eq "$RC/$(creates)" "0/1" "so a red after the batch landed is filed"
store "$(closed tk-dup 2026-10-10T07:00:00Z "$(ptr "$K" tk-fix duplicates)" "$(reason "duplicate of" tk-fix)")" \
      "$(closed tk-fix 2026-10-10T06:00:00Z '{"merge_result":"merged"}' "Merged")"
run find "$K"
eq "$RC/$OUT" "0/" "a duplicate of a fix that merged ends at the fix: nothing tracks the key"
store "$(closed tk-up 2026-10-10T07:00:00Z "$(ptr "$K" tk-fixpr)" "$(reason "fixed upstream by" tk-fixpr)")" \
      "$(bead tk-fixpr in_progress bug 'Quote the array reads in gc-helm.sh')"
run find "$K"
eq "$RC/$OUT" "0/tk-fixpr" "a fixed-upstream edge onto a fix still in flight answers with the fix"

echo "# find and file: every file one linter flags meets that linter's one tracker"
KA=$("$SUT" key --lint shellcheck assets/scripts/bd-lib.test.sh:12 2>/dev/null)
KB=$("$SUT" key --lint shellcheck assets/scripts/run-lib.test.sh 2>/dev/null)
eq "$KB" "$KA" "two files one linter flags derive one key"
store
run file "$KA" --message "SC2034 at assets/scripts/bd-lib.test.sh line 12: OUT appears unused"
eq "$RC/$OUT/$(creates)" "0/tk-new1/1" "the first file's finding files the linter's tracker"
run file "$KB" --message "SC2155 at assets/scripts/run-lib.test.sh line 40: declare and assign separately"
eq "$RC/$OUT/$(creates)" "0/tk-new1/1" "the second file's finding files nothing and prints that tracker"
eq "$(slings)" "1" "…and sends nothing more"
store "$(closed tk-folded 2026-10-09T07:18:35Z "$(ptr "$KA" tk-batch)" "$(reason "folded into" tk-batch)")" \
      "$(bead tk-batch open task 'batch: clear the pre-existing shellcheck tracker set')"
run file "$KB" --message "SC2155, in a file the batch has not seen"
eq "$RC/$OUT/$(creates)" "0/tk-batch/0" "a linter's tracker folded into a batch answers with the batch for every file"

echo "# find: the most recently closed tracker decides"
store "$(closed tk-old 2026-10-09T09:01:03Z "$(ptr "$K" tk-batch)" "$(reason "folded into" tk-batch)")" \
      "$(bead tk-batch open task 'batch: clear the pre-existing shellcheck tracker set')" \
      "$(closed tk-new 2026-10-10T06:35:03Z "$(ptr "$K" tk-fix duplicates)" "$(reason "duplicate of" tk-fix)")" \
      "$(closed tk-fix 2026-10-10T06:00:00Z '{"merge_result":"merged"}' "Merged")"
run find "$K"
eq "$RC/$OUT" "0/" "an older twin folded into a live batch does not outrank a newer twin whose fix landed"
run file "$K" --message "red after the macOS fix landed"
eq "$RC/$(creates)" "0/1" "so the recurrence is filed"
store "$(closed tk-old 2026-10-09T08:00:00Z "{\"failure_key\":\"$K\"}" "Fixed on main")" \
      "$(closed tk-new 2026-10-10T08:00:00Z "$(ptr "$K" tk-batch)" "$(reason "folded into" tk-batch)")" \
      "$(bead tk-batch open task 'batch: clear the pre-existing shellcheck tracker set')"
run find "$K"
eq "$OUT" "tk-batch" "a newer twin folded into a live batch outranks an older fixed one"
store "$(bead tk-live open bug 'Renamed by its fixer' "{\"failure_key\":\"$K\"}")" \
      "$(closed tk-folded 2026-10-10T08:00:00Z "$(ptr "$K" tk-batch)" "$(reason "folded into" tk-batch)")" \
      "$(bead tk-batch open task 'batch: clear the pre-existing shellcheck tracker set')"
run find "$K"
eq "$OUT" "tk-live" "a live tracker answers before any closed twin's successor"
hasnt "$ERR" "moved the failure" "and nothing says it came through a chain"

echo "# find and file: a not-needed ruling names its evidence, never a filing"
store "$(closed tk-ruled 2026-10-10T08:00:00Z "$(ptr "$K" tk-visit)" "$(reason "not needed, per" tk-visit)")" \
      "$(bead tk-visit open task 'visit: the gc-helm.sh shellcheck trackers' '{"task_kind":"visit"}')"
run find "$K"
eq "$RC/$OUT" "0/" "a tracker ruled not needed is not tracked by the open visit that ruled it"
run file "$K" --message "red again after the ruling"
eq "$RC/$(creates)" "0/1" "so a red after the ruling is filed"
store "$(closed tk-ruled 2026-10-10T08:00:00Z "$(ptr "$K" tk-visit)" "Closed" \
          "Disposition recorded 2026-10-10T09:00Z: $(reason "not needed, per" tk-visit). (Pointer added after the close; the close reason above predates it.)")" \
      "$(bead tk-visit open task 'visit: the gc-helm.sh shellcheck trackers' '{"task_kind":"visit"}')"
run find "$K"
eq "$RC/$OUT" "0/" "a ruling recorded in the note of an earlier close ends the chain too"
store "$(closed tk-ruled 2026-10-10T08:00:00Z "$(ptr "$K" tk-visit)" "" \
          "Disposition 2026-10-10T08:00Z: $(reason "not needed, per" tk-visit).")" \
      "$(bead tk-visit open task 'visit: the gc-helm.sh shellcheck trackers' '{"task_kind":"visit"}')"
run find "$K"
eq "$RC/$OUT" "0/" "a ruling in the note its own close appended ends the chain"
store "$(closed tk-moved 2026-10-10T08:00:00Z "$(ptr "$K" tk-batch)" "Closed" \
          "Disposition recorded 2026-10-10T09:00Z: $(reason "not needed, per" tk-other). (Pointer added after the close; the close reason above predates it.)")" \
      "$(bead tk-batch open task 'batch: clear the pre-existing shellcheck tracker set')"
run find "$K"
eq "$OUT" "tk-batch" "a ruling that names another bead does not end this edge's chain"

echo "# the not-needed reading matches what bead-rehome.sh writes"
REHOME="$HERE/bead-rehome.sh"
# shellcheck disable=SC2016  # the dollar signs are bead-rehome.sh's own text
for line in 'PHRASE="not needed, per"' 'REASON="$PHRASE $SUCCESSOR in $SUCCESSOR_STORE"' \
            'Disposition recorded $(date -u +%Y-%m-%dT%H:%MZ): $REASON.'; do
  if grep -qF -- "$line" "$REHOME"; then
    ok "bead-rehome.sh writes: $line"
  else
    bad "bead-rehome.sh no longer writes: $line (tracked_by reads a not-needed close by it)"
  fi
done

echo "# find and file: a chain that cannot be read is unknown, one that names nothing tracks nothing"
store "$(closed tk-folded 2026-10-09T07:17:10Z "$(ptr "$K" tk-batch)" "$(reason "folded into" tk-batch)")" \
      "$(bead tk-batch open task 'batch: clear the pre-existing shellcheck tracker set')"
for shape in exit empty object; do
  STUB_ROW_FAIL_ID=tk-batch STUB_ROW_SHAPE=$shape run find "$K"
  eq "$RC/$OUT" "1/" "a successor read that fails ($shape) fails the lookup"
done
has "$ERR" "not proof the tracker is missing" "the failure says why it is not an all-clear"
STUB_ROW_FAIL_ID=tk-folded run find "$K"
eq "$RC/$OUT" "1/" "a tracker read that fails fails the lookup"
STUB_ROW_FAIL_ID=tk-batch run file "$K" --message "seen"
eq "$RC/$OUT/$(creates)" "1//0" "an unread chain files nothing"
store "$(closed tk-folded 2026-10-09T07:17:10Z "$(ptr "$K" tk-gone)" "$(reason "folded into" tk-gone)")"
run find "$K"
eq "$RC/$OUT" "0/" "an edge onto a bead the store does not hold tracks nothing"
has "$ERR" "tk-folded names tk-gone as its successor, but the store holds no such bead" "the dangling edge is reported"
run file "$K" --message "seen"
eq "$RC/$(creates)" "0/1" "so the red is filed"
store "$(closed tk-a 2026-10-10T08:00:00Z "$(ptr "$K" tk-b)" "$(reason "folded into" tk-b)")" \
      "$(closed tk-b 2026-10-10T07:00:00Z "$(ptr "" tk-a)" "$(reason "re-homed to" tk-a)")"
run find "$K"
eq "$RC/$OUT" "0/" "a chain that loops tracks nothing"
has "$ERR" "loops back to tk-a" "the loop is reported"
ROWS=("$(closed tk-c0 2026-10-10T08:00:00Z "$(ptr "$K" tk-c1)" "$(reason "folded into" tk-c1)")")
for i in $(seq 1 21); do
  ROWS+=("$(closed "tk-c$i" 2026-10-10T07:00:00Z "$(ptr "" "tk-c$((i + 1))")" "$(reason "folded into" "tk-c$((i + 1))")")")
done
ROWS+=("$(bead tk-c22 open task 'the end of a long chain')")
store "${ROWS[@]}"
run find "$K"
eq "$RC/$OUT" "0/" "a chain past the cap tracks nothing"
has "$ERR" "runs past 20 edges" "the cap is reported"
ROWS=("$(closed tk-c0 2026-10-10T08:00:00Z "$(ptr "$K" tk-c1)" "$(reason "folded into" tk-c1)")")
for i in $(seq 1 19); do
  ROWS+=("$(closed "tk-c$i" 2026-10-10T07:00:00Z "$(ptr "" "tk-c$((i + 1))")" "$(reason "folded into" "tk-c$((i + 1))")")")
done
ROWS+=("$(bead tk-c20 open task 'the end of a chain at the cap')")
store "${ROWS[@]}"
run find "$K"
eq "$OUT" "tk-c20" "a chain of exactly the cap reaches its live bead"

echo "# find and file: a fold into another rig's store, whose edge only the list row carries"
XR=$(closed tk-xfold 2026-10-09T07:17:10Z "$(ptr "$K" xr-batch)" "$(reason "folded into" xr-batch)" \
     | jq -c '.dependencies = [{issue_id: .id, depends_on_id: "xr-batch", type: "supersedes", external: true}]')
store "$XR" "$(bead xr-batch open task 'batch in another rig')"
run find "$K"
eq "$RC/$OUT" "0/xr-batch" "a tracker folded into another rig's store answers through the bead there"
run file "$K" --message "seen"
eq "$RC/$OUT/$(creates)" "0/xr-batch/0" "so the red is confirmed there, and no duplicate tracker is filed"
store "$(closed tk-gfold 2026-10-09T07:17:10Z "$(ptr "$K" tk-qgate)" "$(reason "re-homed to" tk-qgate)")" \
      "$(bead tk-qgate open gate 'a person owes the call on this failure')"
run find "$K"
eq "$RC/$OUT" "0/tk-qgate" "a tracker re-homed onto a gate answers through the gate, which a plain list hides"

echo "# find: a listing that dropped a filter cannot pass another bead off as the key's"
store "$(closed tk-stranger 2026-10-11T08:00:00Z "$(ptr TestOther tk-batch)" "$(reason "folded into" tk-batch)")" \
      "$(bead tk-batch open task 'batch: clear the pre-existing shellcheck tracker set')"
STUB_LIST_IGNORE=metadata-field run find "$K"
eq "$OUT" "" "another key's closed tracker is not followed for this key"
store "$(closed tk-folded 2026-10-09T07:17:10Z "$(ptr "$K" tk-batch)" "$(reason "folded into" tk-batch)")" \
      "$(bead tk-batch open task 'batch: clear the pre-existing shellcheck tracker set')"
STUB_LIST_IGNORE=status run find "$K"
eq "$OUT" "tk-batch" "a closed tracker a listing returned as live is not taken for a live one"
store "$(closed tk-folded 2026-10-09T07:17:10Z "$(ptr "$K" tk-batch)" "$(reason "folded into" tk-batch)")" \
      "$(bead tk-batch open task 'batch: clear the pre-existing shellcheck tracker set')" \
      "$(bead tk-gone tombstone bug 'Renamed by its fixer' "{\"failure_key\":\"$K\"}" 2026-10-12T08:00:00Z)"
STUB_LIST_IGNORE=status run find "$K"
eq "$OUT" "tk-batch" "a bead in a status the closed listing was not asked for does not decide the chain"
run find "$K" --closed-after 2026-10-04
eq "$RC/$OUT" "0/tk-folded" "the landed-fix check prints the closed tracker and follows no chain"

echo "# file: the title"
store
run file TestReconcile --summary "  misses the
async window  " --message "log"
eq "$(field "$OUT" .title)" "Pre-existing failure: TestReconcile — misses the async window" "a summary joins the title after the key, on one line"
store
LONG=$(printf 'word%.0s ' $(seq 1 80))
run file TestReconcile --summary "$LONG" --message "log"
T=$(field "$OUT" .title)
case "$T" in "Pre-existing failure: TestReconcile — word"*"…") ok "a long summary is cut at a word, after the whole key" ;; *) bad "a long summary is cut at a word, after the whole key (got '$T')" ;; esac
# jq counts characters in every locale, where ${#T} counts bytes under C.
TLEN=$(field "$OUT" '.title | length')
[ -n "$T" ] && [ "${TLEN:-0}" -le 200 ] && ok "the title fits 200 characters" || bad "the title is ${TLEN:-0} characters, want 1 to 200"
store
run file TestReconcile --summary "<short description>" --message "log"
eq "$RC/$(creates)" "2/0" "a summary still carrying its placeholder files nothing"
run file TestReconcile --message "   "
eq "$RC/$(creates)" "2/0" "a filing with no evidence files nothing"
run file TestReconcile
eq "$RC/$(creates)" "2/0" "--message is required"

echo "# file: two filers that meet one red at once file one tracker"
store
( STUB_CREATE_DELAY=1 "$SUT" file TestReconcile --message "seen by one gate" >"$TMP/a.out" 2>"$TMP/a.err" ) &
( STUB_CREATE_DELAY=1 "$SUT" file TestReconcile --message "seen by another" >"$TMP/b.out" 2>"$TMP/b.err" ) &
wait
eq "$(creates)/$(slings)" "1/1" "the second filer waits for the filing lock, so one tracker is filed and sent"
eq "$(cat "$TMP/a.out")/$(cat "$TMP/b.out")" "tk-new1/tk-new1" "both filers print the one tracker"
has "$(cat "$TMP/a.err" "$TMP/b.err")" "is already tracked as tk-new1; filed and sent nothing" "the second filer says it found the first one's tracker"
hasnt "$(cat "$STUB_LOG")" "fd9 " "no gc call holds the filing lock's descriptor, so nothing it leaves running holds the lock"

echo "# file: fail closed"
store
STUB_WHERE_FAIL=1 run file TestReconcile --message "log"
eq "$RC/$(creates)/$(slings)" "1/0/0" "a store whose filing lock cannot be taken files and sends nothing"
has "$ERR" "could not take the store's filing lock (gc bd where named no store directory)" "the refusal names why the lock was not taken"
store
STUB_LIST_FAIL=1 run file TestReconcile --message "log"
eq "$RC/$(creates)/$(slings)" "1/0/0" "an unread lookup files and sends nothing"
store
STUB_CREATE_FAIL=1 run file TestReconcile --message "log"
eq "$RC/$OUT/$(slings)" "1//0" "a refused create fails the filing and sends nothing"
store
STUB_CREATE_NO_ID=1 run file TestReconcile --message "log"
eq "$RC/$OUT/$(creates)" "0/tk-new1/1" "a create that answers no id is recovered by its stamp, not re-filed"
has "$ERR" "returned no id" "the recovery is reported"
eq "$(grep '^sling' "$STUB_LOG")" "sling tk-new1" "the recovered tracker is sent"
store
STUB_SLING_FAIL=1 run file TestReconcile --message "log"
eq "$RC/$OUT/$(creates)" "0/tk-new1/1" "a sling that fails leaves the tracker filed, and the filing still prints it"
has "$ERR" "has no default_sling_target" "the warning carries gc's reason"
has "$ERR" "nothing is fixing it yet. Send it: gc sling tk-new1" "the warning names the sling that sends it"
store
STUB_CREATE_DROP_META=1 run file TestReconcile --message "log"
eq "$RC/$OUT/$(slings)" "1//0" "a read-back that shows the stamp missing fails the filing, and the bead no lookup finds is not sent"
has "$ERR" "--set-metadata \"failure_key=TestReconcile\" && gc sling tk-new1" "the failure names the repair, and the sling once the stamp is right"
store
STUB_CREATE_META='{"failure_key":"TestOther"}' run file TestReconcile --message "log"
eq "$RC/$OUT" "1/" "a read-back that shows another key fails the filing"
has "$ERR" "read back as 'TestOther'" "the failure names the key it read"

echo "# file: a read-back that fails is not a failed filing"
store
STUB_SHOW_FAILS=1 run file TestReconcile --message "log"
eq "$RC/$OUT/$(creates)/$(shows)" "0/tk-new1/1/2" "one failed read is retried, and the retry confirms the stamp"
hasnt "$ERR" "could not read" "a retry that reads the stamp warns nothing"
for shape in exit empty object other; do
  store
  STUB_SHOW_FAILS=2 STUB_SHOW_SHAPE=$shape run file TestReconcile --message "log"
  eq "$RC/$OUT/$(creates)" "0/tk-new1/1" "two failed reads ($shape) still print the filed tracker"
  has "$ERR" "could not read tk-new1 back" "the unconfirmed stamp is reported ($shape)"
  eq "$(grep '^sling' "$STUB_LOG")" "sling tk-new1" "the filed tracker is sent though its stamp is unconfirmed ($shape)"
done
has "$ERR" "--set-metadata \"failure_key=TestReconcile\"" "the warning names the repair"
store
STUB_SHOW_FAILS=1 STUB_CREATE_DROP_META=1 run file TestReconcile --message "log"
eq "$RC/$OUT" "1/" "a retry that reads the stamp missing still fails the filing"

echo "---"
echo "$PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
