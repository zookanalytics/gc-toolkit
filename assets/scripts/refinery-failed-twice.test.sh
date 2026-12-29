#!/usr/bin/env bash
# refinery-failed-twice.test.sh — an item a refinery call fails on twice waits
# on a patrol finding, so no session starts for it again until the finding
# closes.
#
# formulas/mol-refinery-patrol.toml's steps tell the refinery to run a call that
# left the item with it once more, and to take a second failure to end-session.
# end-session files the finding through patrol-finding.sh and makes the item
# wait on it before the claim goes back. What is exercised here:
#   * ONCE MORE: each exit that leaves the item with the refinery says to run
#     the call once more and to take a second failure to end-session's finding:
#     the exit 1 of refinery-prep.sh, refinery-gate.sh start, refinery-requeue.sh,
#     refinery-pre-existing.sh and gctk refinery land, a gate that stops short
#     twice, and the exit 2 of a request to bring a branch current, in the
#     refinery's prompt;
#   * ALREADY LANDING: the land's exit 3, a land of the bead already running,
#     says to wait for that land's own exit, take it as the call's and start no
#     other land while it runs, so it is no failure and sends nothing to
#     end-session;
#   * THE PARK: end-session files the finding and adds its edge before the
#     give-back. Run as the step gives them, for each step that sends a failure
#     there, with the real patrol-finding.sh over the compiled fake gc, they
#     leave the item open, still the refinery's and out of bd's ready set,
#     behind an open bug finding about it, on which a first reaction is slung;
#   * THE NEXT ITEM: gctk refinery next, built from this tree, takes the
#     refinery's other item and leaves the one the finding holds;
#   * THE RELEASE: once the finding closes, the item is ready again, and the
#     search takes it.
# The retry is the refinery's own act, which it reads from the step text, and
# nothing here runs an agent.
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
FORMULA="$ROOT/formulas/mol-refinery-patrol.toml"
PROMPT="$ROOT/agents/refinery/prompt.template.md"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-refinery-failed-twice-test.XXXXXX")" || exit 1
trap 'rm -rf "$TMP"' EXIT
# shellcheck source=assets/scripts/test-harness.sh
. "$HERE/test-harness.sh"
command -v jq >/dev/null 2>&1 || { echo "jq is required for this test" >&2; exit 1; }
harness_build_gctk
harness_init
[ -n "${GCTK_BUILT:-}" ] || { echo "passed: $PASS  failed: $FAIL"; exit 1; }

REFINERY="tools/gc-toolkit.refinery"
# Every step whose failure end-session parks, by the id its finding's key names.
STEPS="find-work rebase run-tests handle-failures merge-push"

# ── The step text, as TOML decodes it ────────────────────────────────
# steps.json holds each step's description with its whitespace collapsed, and
# under park the three things end-session gives the refinery: the inline call
# that files the finding, the fenced edge onto it, and the fenced give-back.
if ! TOML_PY="$(tomllib_python)"; then
  echo "skip - every check here reads the step text: $TOML_PY"
  echo "passed: $PASS  failed: $FAIL"
  exit 0
fi
"$TOML_PY" -I - "$FORMULA" > "$TMP/steps.json" <<'PY' || { bad "the formula's steps did not read"; echo "passed: $PASS  failed: $FAIL"; exit 1; }
import json, re, sys, tomllib
steps = {s["id"]: s["description"] for s in tomllib.load(open(sys.argv[1], "rb"))["steps"]}
flat = lambda t: " ".join(t.split())
end = steps["end-session"]
call = re.search(r'`("\$\(b=[^`]*?/patrol-finding\.sh"[^`]*)`', end)
fences = re.findall(r"```bash\n(.*?)```", end, re.S)
pick = lambda word: next((f.strip() for f in fences if word in f), "")
print(json.dumps({
    "text": {k: flat(v) for k, v in steps.items()},
    "park": {
        "call": flat(call.group(1)) if call else "",
        "edge": pick("gc bd dep add"),
        "give_back": pick("--status=open"),
        "order": [flat(end).find("patrol-finding.sh"), flat(end).find("--status=open")],
    },
}))
PY
text() { jq -r --arg s "$1" '.text[$s] // ""' "$TMP/steps.json"; }
park() { jq -r --arg k "$1" '.park[$k] // ""' "$TMP/steps.json"; }

# ── ONCE MORE ────────────────────────────────────────────────────────
WAITS="jump to end-session, where the bead waits on a finding"
REBASE=$(text rebase)
has "$REBASE" "Exit 1: nothing prepared, and the bead stays with you. Run it once more. When it exits 1 again, $WAITS" \
  "(once) the prep's exit 1 runs it once more and takes a second failure to the finding"
GATE=$(text run-tests)
has "$GATE" "Exit 1: nothing started. Run start once more. When it exits 1 again, $WAITS" \
  "(once) the gate start's exit 1 runs it once more and takes a second failure to the finding"
has "$GATE" "start it once more. If it stops short again, $WAITS" \
  "(once) a gate that stops short twice takes the same finding"
hasnt "$GATE" "human-gate.sh" "(once) no gate step files a human gate of its own"
FAILURES=$(text handle-failures)
has "$FAILURES" "Exit 0 or 3: jump to end-session. Exit 1: nothing went back. Run it once more. When it exits 1 again, $WAITS" \
  "(once) the send-back's exit 1 runs it once more and takes a second failure to the finding"
has "$FAILURES" "Otherwise no tracker was found or filed. Run it once more. When it exits 1 again, $WAITS" \
  "(once) the pre-existing filing's exit 1 runs it once more and takes a second failure to the finding"
LAND=$(text merge-push)
has "$LAND" "Exit 1: nothing landed, and the bead stays with you. Run it once more. When it exits 1 again, $WAITS" \
  "(once) the land's exit 1 runs it once more and takes a second failure to the finding"
REQUEST=$(tr -s '[:space:]' ' ' < "$PROMPT")
has "$REQUEST" "Exit 2: run it once more. When it exits 2 again, the request waits on a finding, as the end-session step says." \
  "(once) a request's exit 2 in the prompt runs it once more and takes a second failure to the finding"
has "$(text find-work)" "then jump to end-session" "(once) find-work takes a request to end-session"

# ── ALREADY LANDING ──────────────────────────────────────────────────
has "$LAND" "refinery land <the bead>" "(landing) merge-push lands through gctk refinery land"
RUNNING=${LAND#*"- Exit 3: "}
RUNNING=${RUNNING%%" - Exit "*}
has "$RUNNING" "a land of the bead is already running, so this call started nothing." \
  "(landing) the land's exit 3 is a land of the bead already running"
has "$RUNNING" "Wait for that task's completion notice, then take the exit it reports as this call's and go on as these lines say." \
  "(landing) it waits for the running land's own exit and goes on by it as the call's"
has "$RUNNING" "Start no other land of the bead while it runs." "(landing) it starts no land beside the running one"
hasnt "$RUNNING" "end-session" "(landing) it sends nothing to end-session's finding"
hasnt "$RUNNING" "once more" "(landing) it is not run once more"

# ── THE PARK, THE NEXT ITEM, THE RELEASE ─────────────────────────────
CALL=$(park call); EDGE=$(park edge); GIVE_BACK=$(park give_back)
has "$CALL" "--scope refinery-findings --distinct --key refinery-<the step>-failed --about <the item>" \
  "(park) end-session files the finding about the item, in the refinery's scope, one per item"
eq "$EDGE" "gc bd dep add <the item> <the finding> --type=blocks" "(park) the item waits on the finding by a blocks edge"
has "$GIVE_BACK" '--if-status=in_progress --if-assignee="$GC_AGENT" --status=open' "(park) the give-back is guarded on the claim"
ORDER=$(jq -r '.park.order | (.[0] >= 0 and .[0] < .[1])' "$TMP/steps.json")
eq "$ORDER" "true" "(park) the finding comes before the give-back, while the claim holds the item"

# The finding's reaction is slung on filing, by gctk reaction sling, logged here;
# every other verb is the build's.
export STUB_PROACTIVE_LOG="$TMP/reaction.log"
cat > "$BIN/gctk" <<GCTK
#!/usr/bin/env bash
if [ "\${1:-}" = reaction ]; then shift; printf '%s\\n' "\$*" >> "\$STUB_PROACTIVE_LOG"; exit 0; fi
exec "$GCTK_BIN" "\$@"
GCTK
chmod +x "$BIN/gctk"
export GCTK_BIN="$BIN/gctk" STUB_PACK="$ROOT" GC_RIG=tools GC_AGENT="$REFINERY"

# fill <text> <step> <finding>: the step text with the values the refinery
# writes in: the binding, the step its call failed in, the item and the finding.
fill() {
  local t=$1
  t=${t//\{\{binding_prefix\}\}/gc-toolkit.}
  t=${t//<the step>/$2}
  t=${t//<the item>/tk-failed}
  t=${t//<the finding>/$3}
  t=${t//<the call, its exit and its last output>/the call exited 1 on both runs: the fetch failed}
  printf '%s' "$t"
}
ready() { gc bd ready --json 2>/dev/null | jq -r '[.[].id] | sort | join(",")'; }
next() { "$GCTK_BIN" refinery next 2>/dev/null | jq -r '.[0].id // ""'; }

for STEP in $STEPS; do
  # The item a session claimed and failed on twice, and the item behind it.
  store "[
    {\"id\":\"tk-failed\",\"title\":\"failed twice\",\"status\":\"in_progress\",\"issue_type\":\"task\",\"priority\":2,
     \"assignee\":\"$REFINERY\",\"created_at\":\"2026-11-28T00:00:00Z\",\"metadata\":{\"branch\":\"polecat/tk-failed\"}},
    {\"id\":\"tk-next\",\"title\":\"next\",\"status\":\"open\",\"issue_type\":\"task\",\"priority\":2,
     \"assignee\":\"$REFINERY\",\"created_at\":\"2026-11-28T06:00:00Z\",\"metadata\":{\"branch\":\"polecat/tk-next\"}}
  ]"
  : > "$STUB_DEPS"; : > "$STUB_PROACTIVE_LOG"

  OUT=$(bash -c "$(fill "$CALL" "$STEP" "")" 2>&1)
  F=$(printf '%s\n' "$OUT" | sed -n 's/^patrol-finding: filed \([^ ]*\) for .*/\1/p' | head -1)
  [ -n "$F" ] || { bad "($STEP) the finding was filed" "$OUT"; continue; }
  bash -c "$(fill "$EDGE" "$STEP" "$F")" >/dev/null 2>&1 || bad "($STEP) the edge onto $F landed"
  bash -c "$(fill "$GIVE_BACK" "$STEP" "$F")" >/dev/null 2>&1 || bad "($STEP) the give-back landed"

  eq "$(bstatus tk-failed) $(bassignee tk-failed)" "open $REFINERY" "($STEP) the item is open and still the refinery's"
  eq "$(bfield "$F" issue_type) $(bstatus "$F")" "bug open" "($STEP) its finding is an open bug"
  eq "$(meta "$F" finding.about) $(meta "$F" finding.scope) $(meta "$F" finding.key)" \
    "tk-failed refinery-findings refinery-$STEP-failed" "($STEP) the finding is about the item, keyed on its step"
  eq "$(cat "$STUB_PROACTIVE_LOG")" "sling $F" "($STEP) a first reaction is slung on the finding"
  eq "$(ready)" "$F,tk-next" "($STEP) the item is out of bd's ready set"
  eq "$(next)" "tk-next" "($STEP) the search takes the next item"

  gc bd close "$F" --reason "the fetch answers again" >/dev/null 2>&1 || bad "($STEP) the finding closed"
  eq "$(ready)" "tk-failed,tk-next" "($STEP) once the finding closes, the item is ready again"
  eq "$(next)" "tk-failed" "($STEP) and the search takes it"
done

echo "passed: $PASS  failed: $FAIL"
[ "$FAIL" -eq 0 ]
