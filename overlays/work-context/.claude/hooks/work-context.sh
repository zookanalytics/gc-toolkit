#!/bin/sh
# work-context.sh — deliver the work bead's own description into the polecat's
# context, deterministically, at the moment the bead is claimed. The formula
# reads the bead jq-filtered to metadata, and a mid-workflow respawn never
# runs load-context, so without this hook the spec silently degrades to
# title-only. Runs as a Claude `PostToolUse` hook on Bash: after every claim
# it resolves the claimed bead to its work bead and injects the description
# as `additionalContext`. Full derivation: specs/tk-osf13/.
#
# Invariants:
#   * ALWAYS exit 0 — never block the polecat's tool call.
#   * stdout is a single JSON object or empty — never prose.
#   * Idempotent per (session, work bead); best-effort — the load-context
#     instruction stays the fallback.
#   * The common case (not a claim) stays cheap: one jq, then exit.

set -u

# >>> control-char-scrub
# A raw C0 byte inside a JSON string aborts jq on the whole payload, so every
# C0 byte (U+0000-U+001F) is scrubbed before jq, LF included. DEL and bytes
# above 0x1F pass through raw, which JSON permits; the output feeds jq, so
# dropping a structural LF or TAB just minifies.
scrub() { tr -d '\000-\037'; }
# <<< control-char-scrub
export PATH="$HOME/go/bin:$HOME/.local/bin:$PATH"

# --- 1. Self-gate: Claude polecat pools only -----------------------------
# GC_AGENT is the pool NAME (gc-toolkit/gc-toolkit.nux) and cannot identify the
# role — pool polecats are named after people, not roles. GC_TEMPLATE is the
# role: <prefix>/<rig>.<agent-base>, e.g. gc-toolkit/gc-toolkit.polecat. A
# polecat pool is the agent named polecat or polecat-<variant>.
[ "${GC_PROVIDER:-claude}" = "claude" ] || exit 0
template="${GC_TEMPLATE:-}"
[ -n "$template" ] || exit 0
case "${template##*.}" in
  polecat|polecat-*) : ;;
  *) exit 0 ;; # refinery/witness/mechanik/converse — not a work-bead worker
esac

command -v jq >/dev/null 2>&1 || exit 0
command -v gc >/dev/null 2>&1 || exit 0

# Bound every `gc` read: a wedged Dolt must not hold the tool call open.
run_bounded() {
  if command -v timeout >/dev/null 2>&1; then
    timeout 10 "$@"
  else
    "$@"
  fi
}

show_bead() {
  run_bounded gc bd show "$1" --json 2>/dev/null | scrub
}

# --- 2. Is this tool call a claim? ---------------------------------------
payload="$(cat 2>/dev/null)" || exit 0
[ -n "$payload" ] || exit 0

command_line="$(printf '%s' "$payload" | jq -r '.tool_input.command // ""' 2>/dev/null)" || exit 0
case "$command_line" in
  *--claim*) : ;;
  *) exit 0 ;; # the overwhelmingly common path: not a claim, nothing to do
esac

# --- 3. Resolve the claimed bead -----------------------------------------
# `gc hook --claim --json` prints {"bead_id":"tk-...",...}, but city.toml
# warnings pollute the same stream, so scan for the field rather than parsing
# the whole response as JSON.
#
# Bash's tool_response is an OBJECT ({stdout, stderr, ...}), so tojson re-escapes
# the JSON the command printed and the field arrives as \"bead_id\":\"tk-...\".
# Unescape before scanning, or the match silently never fires on the real
# payload shape (it fires only on clients that hand back a bare string).
response="$(printf '%s' "$payload" | jq -r '
  (.tool_response // "")
  | if type == "string" then . else tojson end' 2>/dev/null | sed 's/\\"/"/g')"
claimed="$(printf '%s' "$response" \
  | grep -o '"bead_id":"[^"]*"' \
  | head -1 \
  | sed 's/.*:"//; s/"$//')"
# The response is the only sound source for the claimed id. $GC_TRIGGER_BEAD_ID
# is spawn-fixed and no claim refreshes it, so a pool worker's copy names a bead
# it is not working; load-context covers a claim that printed no id.
[ -n "$claimed" ] || exit 0

# --- 4. Claimed bead -> work bead ----------------------------------------
# A claimed formula step carries gc.root_bead_id, and the work bead is the bead
# that root's run works, as the pack's run-lib.sh reads it. The hook is staged
# into the work dir, so it finds the pack the way a formula step does. A bead
# claimed outside a formula IS the work bead, and so is a step whose run names
# no bead or cannot be read.
work="$claimed"
root="$(show_bead "$claimed" | jq -r '.[0].metadata["gc.root_bead_id"] // empty' 2>/dev/null)"
if [ -n "${root:-}" ]; then
  lib="${GC_RUN_LIB:-}"
  if [ -z "$lib" ]; then
    for c in "${GC_PACK_DIR:-}" "${GC_RIG_ROOT:-}" "${GC_CITY_PATH:-}/rigs/gc-toolkit"; do
      [ -f "$c/assets/scripts/run-lib.sh" ] && { lib="$c/assets/scripts/run-lib.sh"; break; }
    done
  fi
  hook_bd() { run_bounded gc bd "$@"; }
  # shellcheck source=../../../../assets/scripts/run-lib.sh
  if [ -n "$lib" ] && . "$lib" 2>/dev/null; then
    member="$(run_lib subject hook_bd "$root" 2>/dev/null \
      | jq -r 'if length == 1 then .[0].bead else empty end' 2>/dev/null)"
    [ -n "${member:-}" ] && work="$member"
  fi
fi

# --- 5. Inject once per (session, work bead) -----------------------------
session="$(printf '%s' "$payload" | jq -r '.session_id // ""' 2>/dev/null)"
[ -n "$session" ] || session="${GC_SESSION_ID:-nosession}"
safe_key="$(printf '%s.%s' "$session" "$work" | tr -c 'A-Za-z0-9._-' '_')"
mark_dir="${TMPDIR:-/tmp}/gc-work-context"
mark="$mark_dir/$safe_key"
mkdir -p "$mark_dir" 2>/dev/null || exit 0
[ -e "$mark" ] && exit 0

# --- 6. Emit the description --------------------------------------------
bead_json="$(show_bead "$work")"
[ -n "$bead_json" ] || exit 0
title="$(printf '%s' "$bead_json" | jq -r '.[0].title // ""' 2>/dev/null)"
description="$(printf '%s' "$bead_json" | jq -r '.[0].description // ""' 2>/dev/null)"
# No description is the normal case for a title-only bead — inject nothing
# rather than an empty banner that reads as "the filer wrote nothing here".
[ -n "${description:-}" ] || exit 0

# Cap the injection. A description long enough to blow the context window is
# itself the pathology; deliver the head and name the command that reads the
# rest, which is strictly better than today's nothing.
limit=12000
# `cut -c` truncates per LINE, not per string, so it silently caps nothing on a
# multi-line description — `head -c` is the one that bounds the whole payload.
if [ "${#description}" -gt "$limit" ]; then
  description="$(printf '%s' "$description" | head -c "$limit")
[...truncated at ${limit} chars — read the rest with: gc bd show $work]"
fi

: > "$mark" 2>/dev/null || true

printf 'Work bead %s — description as filed (delivered by the work-context hook,\nbecause the formula reads this bead for metadata only):\n\n# %s\n\n%s\n' \
  "$work" "$title" "$description" \
  | jq -Rs '{hookSpecificOutput: {hookEventName: "PostToolUse", additionalContext: .}}' 2>/dev/null

exit 0
