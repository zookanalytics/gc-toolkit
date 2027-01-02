#!/usr/bin/env bash
# work-context-hook.test.sh — hermetic test for the shipped PostToolUse hook
# overlays/work-context/.claude/hooks/work-context.sh.
#
# The hook injects a work bead's description into the polecat's context right
# after the bead is claimed, because upstream mol-polecat-work reads the bead
# only through jq-filtered metadata queries and its `implement` step never reads
# the description at all. Every failure mode of that hook is SILENT by design —
# it exits 0 and prints nothing rather than blocking a tool call — so nothing at
# runtime can distinguish "correctly stayed quiet" from "broken and stayed
# quiet". That is exactly what this test exists to tell apart.
#
# It runs the SHIPPED script (never a copy), so the fixtures cannot drift from
# what polecats actually execute. Hermetic: no live city, no Dolt, no network.
# `gc` is stubbed by pointing HOME at a sandbox — the hook prepends
# "$HOME/go/bin" to PATH itself, so a stub placed there wins over the real gc.
# run-lib.sh is stubbed through GC_RUN_LIB, so the run a root names comes from
# runs.json rather than from reads of its convoy.
#
# The test lives under assets/scripts/ rather than beside the hook because
# everything under overlays/work-context/.claude/ is STAGED into every polecat's
# work dir at session start; a test file there would ship to production sessions.
#
# Covered:
#   (1)  claim of a formula step -> resolves step->root->the bead the root's run
#        works (run-lib.sh, stubbed) and injects that bead's description
#   (2)  emitted stdout is one valid JSON object with hookEventName=PostToolUse
#   (3)  tool_response as a Bash OBJECT ({stdout:...}) still yields the bead id.
#        This is the REAL payload shape: jq's tojson re-escapes the JSON the
#        command printed, so a scanner written against a bare string matches
#        nothing and the hook silently injects nothing forever.
#   (4)  city.toml warning noise ahead of the JSON does not defeat extraction
#   (5)  second claim in the same session -> silent (no duplicate injection)
#   (6)  a DIFFERENT work bead in the same session -> injects again
#   (7)  non-claim Bash command -> silent (the common path)
#   (8)  claimed bead with no gc.root_bead_id -> treated as the work bead itself,
#        and so is a step whose run names no bead, or cannot be read
#   (9)  empty description -> silent (no empty banner)
#   (10) over-long description -> truncated with a pointer, and the WHOLE payload
#        is bounded. `cut -c` caps per LINE, so a multi-line description would
#        sail past an unbounded cap; this asserts the byte bound really holds.
#   (11) non-polecat template (refinery) -> silent
#   (12) non-claude provider -> silent
#   (13) empty/malformed stdin -> silent, exit 0
#   (14) a claim whose response carries no bead_id -> silent, even when
#        $GC_TRIGGER_BEAD_ID names an injectable bead. That variable is
#        spawn-fixed, so in a pool it names a bead the worker is not working,
#        and injecting it sends the polecat to do that bead under this claim.
#   (15) every case exits 0 — a hook that fails must never block a tool call
#   (16) the runner reports a hook's own exit status and keeps its stdout: the
#        shipped hook followed by `exit 19` reads rc=19 with its context intact

set -u

HERE="$(cd "$(dirname "$0")" && pwd)"
REPO="$HERE/../.."
HOOK="$REPO/overlays/work-context/.claude/hooks/work-context.sh"

PASS=0; FAIL=0
ok()  { PASS=$((PASS + 1)); printf '  ok    %s\n' "$1"; }
bad() { FAIL=$((FAIL + 1)); printf '  FAIL  %s\n        %s\n' "$1" "$2"; }

if [ ! -s "$HOOK" ]; then
    echo "FATAL: missing hook script: $HOOK" >&2
    exit 1
fi

command -v jq >/dev/null 2>&1 || { echo "FATAL: jq required" >&2; exit 1; }

SANDBOX="$(mktemp -d "${TMPDIR:-/tmp}/gctk-work-context-hook-test.XXXXXX")"
trap 'rm -rf "$SANDBOX"' EXIT

# --- gc stub -------------------------------------------------------------
# Serves fixtures from $GCSTUB_DIR: bead-<id>.json.
mkdir -p "$SANDBOX/home/go/bin" "$SANDBOX/fixtures" "$SANDBOX/tmp"
cat > "$SANDBOX/home/go/bin/gc" <<'STUB'
#!/bin/sh
case "$1 $2" in
    "bd show")     f="$GCSTUB_DIR/bead-$3.json";   [ -f "$f" ] && cat "$f" || echo '[]' ;;
    *) exit 1 ;;
esac
STUB
chmod +x "$SANDBOX/home/go/bin/gc"

FX="$SANDBOX/fixtures"
bead() { # bead <id> <json>
    printf '%s' "$2" > "$FX/bead-$1.json"
}

# A claimed formula step -> its workflow root -> the bead that run works.
# tk-step2's root is a run that names no bead.
bead tk-step1 '[{"id":"tk-step1","title":"Load context","description":"STEP-MARKER","metadata":{"gc.root_bead_id":"tk-root"}}]'
bead tk-step2 '[{"id":"tk-step2","title":"Load context","description":"STEP2-MARKER","metadata":{"gc.root_bead_id":"tk-root2"}}]'
printf '%s' '[{"root":"tk-root","convoy":"tk-convoy","bead":"tk-work","formula":"mol-polecat-work","live":true},
              {"root":"tk-root2","convoy":"tk-convoy2","bead":"","formula":"mol-polecat-work","live":true}]' > "$FX/runs.json"
bead tk-work  '[{"id":"tk-work","title":"Real bead title","description":"## Problem\nSPEC-MARKER-BODY\n\n## Asked-for fix\ndo the thing"}]'

# A bead claimed outside any formula: no gc.root_bead_id.
bead tk-solo  '[{"id":"tk-solo","title":"Standalone","description":"SOLO-MARKER"}]'

# Empty description.
bead tk-bare  '[{"id":"tk-bare","title":"Title only","description":""}]'

# Over-long, MULTI-LINE description: 400 lines x ~60 chars ~= 24000 chars, every
# line short. A per-line cap leaves this untouched; a byte cap bounds it.
{
    printf '[{"id":"tk-long","title":"Long","description":"'
    i=0
    while [ "$i" -lt 400 ]; do
        printf 'LONGLINE-%03d-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\\n' "$i"
        i=$((i + 1))
    done
    printf 'TAIL-MARKER"}]'
} > "$FX/bead-tk-long.json"

# --- runner --------------------------------------------------------------
# run_hook <payload> [env assignments...] — the hook on one tool call's payload.
# Sets OUT to its stdout and RC to its exit status. Call it bare: inside $(...)
# it runs in a subshell, and both values are lost with it.
run_hook() {
    local payload="$1"; shift
    OUT="$(printf '%s' "$payload" | env -i \
        HOME="$SANDBOX/home" \
        PATH="/usr/bin:/bin" \
        TMPDIR="$SANDBOX/tmp" \
        GCSTUB_DIR="$FX" \
        GC_RUN_LIB="$HERE/run-lib.stub.sh" \
        RUN_LIB_STUB_RUNS="$FX/runs.json" \
        GC_PROVIDER="claude" \
        GC_TEMPLATE="gc-toolkit/gc-toolkit.polecat" \
        "$@" \
        sh "$HOOK" 2>/dev/null)"
    RC=$?
}

claim_payload() { # claim_payload <session> <bead-id-json-blob>
    jq -nc --arg s "$1" --arg stdout "$2" \
        '{session_id: $s, tool_name: "Bash",
          tool_input: {command: "gc hook --claim --json"},
          tool_response: {stdout: $stdout, stderr: "", interrupted: false}}'
}

echo "── runner ──"

# (16) The shipped hook followed by `exit 19`: it injects as it always does,
# then exits non-zero. RC must read 19, or the exit-0 assertions below pass
# for a hook that fails, and OUT must still hold the injection.
EXIT19_HOOK="$SANDBOX/hook-then-exit-19.sh"
printf 'sh "%s"\nexit 19\n' "$HOOK" > "$EXIT19_HOOK"
HOOK="$EXIT19_HOOK" run_hook "$(claim_payload s-runner '{"bead_id":"tk-step1"}')"
[ "$RC" -eq 19 ] && ok "hook that exits 19: the runner reports 19" \
    || bad "hook that exits 19: the runner reports 19" "rc=$RC"
case "$(printf '%s' "$OUT" | jq -r '.hookSpecificOutput.additionalContext // ""' 2>/dev/null)" in
    *SPEC-MARKER-BODY*) ok "hook that exits 19: the runner keeps its stdout" ;;
    *) bad "hook that exits 19: the runner keeps its stdout" "got: ${OUT:0:200}" ;;
esac

echo "── injection ──"

# (1)(2)(3)(4) claim of a formula step, real object-shaped tool_response with
# warning noise ahead of the JSON.
run_hook "$(claim_payload s1 'note: city.toml unreadable
{"schema_version":"1","ok":true,"bead_id":"tk-step1","assignee":"x"}')"
[ "$RC" -eq 0 ] && ok "step claim: exit 0" || bad "step claim: exit 0" "rc=$RC"
if printf '%s' "$OUT" | jq -e . >/dev/null 2>&1; then
    ok "step claim: stdout is valid JSON"
else
    bad "step claim: stdout is valid JSON" "got: ${OUT:0:200}"
fi
evt="$(printf '%s' "$OUT" | jq -r '.hookSpecificOutput.hookEventName // ""' 2>/dev/null)"
[ "$evt" = "PostToolUse" ] && ok "step claim: hookEventName=PostToolUse" \
    || bad "step claim: hookEventName=PostToolUse" "got: '$evt'"
ctx="$(printf '%s' "$OUT" | jq -r '.hookSpecificOutput.additionalContext // ""' 2>/dev/null)"
case "$ctx" in
    *SPEC-MARKER-BODY*) ok "step claim: injects the WORK bead's description" ;;
    *) bad "step claim: injects the WORK bead's description" "context: ${ctx:0:200}" ;;
esac
case "$ctx" in
    *tk-work*) ok "step claim: names the work bead" ;;
    *) bad "step claim: names the work bead" "context: ${ctx:0:200}" ;;
esac
case "$ctx" in
    *"Real bead title"*) ok "step claim: carries the title" ;;
    *) bad "step claim: carries the title" "context: ${ctx:0:200}" ;;
esac

echo "── idempotence ──"

# (5) same session, same work bead -> silent.
run_hook "$(claim_payload s1 '{"bead_id":"tk-step1"}')"
[ -z "$OUT" ] && ok "repeat claim in same session: silent" \
    || bad "repeat claim in same session: silent" "got: ${OUT:0:120}"
[ "$RC" -eq 0 ] && ok "repeat claim: exit 0" || bad "repeat claim: exit 0" "rc=$RC"

# (6) same session, DIFFERENT work bead -> injects again.
run_hook "$(claim_payload s1 '{"bead_id":"tk-solo"}')"
case "$(printf '%s' "$OUT" | jq -r '.hookSpecificOutput.additionalContext // ""' 2>/dev/null)" in
    *SOLO-MARKER*) ok "different bead, same session: injects again" ;;
    *) bad "different bead, same session: injects again" "got: ${OUT:0:200}" ;;
esac

echo "── resolution ──"

# (8) no gc.root_bead_id -> the claimed bead IS the work bead (fresh session).
run_hook "$(claim_payload s2 '{"bead_id":"tk-solo"}')"
case "$(printf '%s' "$OUT" | jq -r '.hookSpecificOutput.additionalContext // ""' 2>/dev/null)" in
    *SOLO-MARKER*) ok "non-formula claim: uses the claimed bead itself" ;;
    *) bad "non-formula claim: uses the claimed bead itself" "got: ${OUT:0:200}" ;;
esac

# (8b) a step whose run names no bead, or whose run cannot be read, is the
# work bead itself: the hook injects the step's own description rather than
# guessing at another bead.
run_hook "$(claim_payload s2b '{"bead_id":"tk-step2"}')"
case "$(printf '%s' "$OUT" | jq -r '.hookSpecificOutput.additionalContext // ""' 2>/dev/null)" in
    *STEP2-MARKER*) ok "a run that names no bead: uses the claimed step itself" ;;
    *) bad "a run that names no bead: uses the claimed step itself" "got: ${OUT:0:200}" ;;
esac
run_hook "$(claim_payload s2c '{"bead_id":"tk-step1"}')" RUN_LIB_STUB_FAIL="subject"
case "$(printf '%s' "$OUT" | jq -r '.hookSpecificOutput.additionalContext // ""' 2>/dev/null)" in
    *STEP-MARKER*) ok "a run that cannot be read: uses the claimed step itself" ;;
    *) bad "a run that cannot be read: uses the claimed step itself" "got: ${OUT:0:200}" ;;
esac
[ "$RC" -eq 0 ] && ok "a run that cannot be read: exit 0" || bad "a run that cannot be read: exit 0" "rc=$RC"

# (9) empty description -> silent.
run_hook "$(claim_payload s3 '{"bead_id":"tk-bare"}')"
[ -z "$OUT" ] && ok "empty description: silent" \
    || bad "empty description: silent" "got: ${OUT:0:120}"

# (10) over-long multi-line description -> bounded + pointer.
run_hook "$(claim_payload s4 '{"bead_id":"tk-long"}')"
ctx6="$(printf '%s' "$OUT" | jq -r '.hookSpecificOutput.additionalContext // ""' 2>/dev/null)"
n="${#ctx6}"
if [ "$n" -gt 0 ] && [ "$n" -lt 13000 ]; then
    ok "long description: whole payload bounded ($n chars)"
else
    bad "long description: whole payload bounded" "got $n chars; a per-line cap does not bound a multi-line body"
fi
case "$ctx6" in
    *truncated*) ok "long description: names the truncation" ;;
    *) bad "long description: names the truncation" "context tail: ${ctx6: -120}" ;;
esac
case "$ctx6" in
    *TAIL-MARKER*) bad "long description: tail dropped" "TAIL-MARKER survived a 12000-char cap" ;;
    *) ok "long description: tail dropped" ;;
esac

echo "── gates ──"

# (7) not a claim -> silent.
notclaim="$(jq -nc '{session_id: "s9", tool_name: "Bash",
    tool_input: {command: "git status --short"},
    tool_response: {stdout: "", stderr: ""}}')"
run_hook "$notclaim"
[ -z "$OUT" ] && ok "non-claim command: silent" || bad "non-claim command: silent" "got: ${OUT:0:120}"

# (11) non-polecat role -> silent.
run_hook "$(claim_payload s5 '{"bead_id":"tk-solo"}')" GC_TEMPLATE="gc-toolkit/gc-toolkit.refinery"
[ -z "$OUT" ] && ok "refinery template: silent" || bad "refinery template: silent" "got: ${OUT:0:120}"

# (11b) a polecat pool of another name, polecat-<variant> -> injects.
run_hook "$(claim_payload s5v '{"bead_id":"tk-solo"}')" GC_TEMPLATE="gc-toolkit/gc-toolkit.polecat-top"
[ -n "$OUT" ] && ok "polecat-<variant> template: injects" || bad "polecat-<variant> template: injects" "got nothing"

# (12) non-claude provider -> silent (this overlay is Claude-only).
run_hook "$(claim_payload s6 '{"bead_id":"tk-solo"}')" GC_PROVIDER="codex"
[ -z "$OUT" ] && ok "codex provider: silent" || bad "codex provider: silent" "got: ${OUT:0:120}"

# (13) empty stdin, and malformed stdin.
run_hook ""
[ -z "$OUT" ] && ok "empty stdin: silent" || bad "empty stdin: silent" "got: ${OUT:0:120}"
[ "$RC" -eq 0 ] && ok "empty stdin: exit 0" || bad "empty stdin: exit 0" "rc=$RC"
run_hook 'not json at all --claim'
[ -z "$OUT" ] && ok "malformed stdin: silent" || bad "malformed stdin: silent" "got: ${OUT:0:120}"
[ "$RC" -eq 0 ] && ok "malformed stdin: exit 0" || bad "malformed stdin: exit 0" "rc=$RC"

# (14) a claim that printed no bead_id, which is what a redirected or swallowed
# stdout looks like. $GC_TRIGGER_BEAD_ID is spawn-fixed and survives every later
# claim, so a pool worker's copy names a bead it is not working.
noid="$(jq -nc '{session_id: "s7", tool_name: "Bash",
    tool_input: {command: "gc hook --claim --json > /dev/shm/claim.txt 2>&1"},
    tool_response: {stdout: "", stderr: "", interrupted: false}}')"
run_hook "$noid" GC_TRIGGER_BEAD_ID="tk-solo"
[ -z "$OUT" ] && ok "claim with no bead_id: silent despite a stale trigger id" \
    || bad "claim with no bead_id: silent despite a stale trigger id" "got: ${OUT:0:200}"
[ "$RC" -eq 0 ] && ok "claim with no bead_id: exit 0" \
    || bad "claim with no bead_id: exit 0" "rc=$RC"

echo
echo "work-context-hook: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
