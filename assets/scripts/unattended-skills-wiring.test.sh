#!/usr/bin/env bash
# unattended-skills-wiring.test.sh — hold each Claude agent the pack runs to the
# skills its sessions load. An unattended role's sessions leave out the skills no
# formula, prompt or script here calls, and a person's sitting keeps every one.
#
# The switches ride the .claude/settings.local.json an agent's overlay stages
# into its work dir (pack.toml, "UNATTENDED SESSIONS"). Nothing at runtime
# reports an unattended role left without them, whose every start then lists
# about 20K characters of skills none of its steps use, or an attended role that
# gained them, whose sitting then lacks a skill the person asks for.
#
# Covered:
#   (1) every agent under agents/ that may run under claude is unattended unless
#       ATTENDED below names it, and every name there is an agent under agents/
#   (2) an unattended agent's overlay carries .claude/settings.local.json, which
#       sets each switch to the value SWITCHES gives it
#   (3) every unattended overlay carries the same bytes, so the files cannot
#       drift apart
#   (4) an attended agent's overlay carries no .claude/settings.local.json, and
#       its .claude/settings.json sets none of the switches
#
# run-tests-scope: tree

set -u

HERE="$(cd "$(dirname "$0")" && pwd)"
REPO="$(cd "$HERE/../.." && pwd)"

PASS=0; FAIL=0
# shellcheck source=test-harness.sh
. "$HERE/test-harness.sh"

command -v jq >/dev/null 2>&1 || { echo "FATAL: jq required" >&2; exit 1; }

# The agents a person opens or holds: the converse sittings `gc-helm engage`
# opens, the mechanik's standing conversation, the po's and the mayor's
# sittings, and a demo capture a person watches.
ATTENDED="converse-claude-fable converse-claude-opus converse-fable converse-opus mechanik po mayor demo"

# Each switch as a jq path and the value an unattended session needs. The
# account's synced skills and plugins, the bundled skills, and the built-in
# plugin that carries the plugin-authoring skill.
SWITCHES='.disableBundledSkills=true
.syncClaudeAiSkills=false
.syncClaudeAiPlugins=false
.enabledPlugins["cc-plugin-plugin-authoring@builtin"]=false'

echo "unattended-skills wiring"

is_attended() { case " $ATTENDED " in *" $1 "*) return 0 ;; esac; return 1; }

# pack.toml: agent -> overlay_dir, read from its [[patches.agent]] stanzas.
overlay_of() { # overlay_of <agent>
    awk -v want="$1" '
        /^\[\[patches\.agent\]\]/ { name = ""; overlay = ""; next }
        /^name *=/    { gsub(/^name *= *"|" *$/, ""); name = $0; next }
        /^overlay_dir *=/ {
            gsub(/^overlay_dir *= *"|" *$/, ""); overlay = $0
            if (name == want) { print overlay; exit }
        }
    ' "$REPO/pack.toml"
}

# --- (1) ATTENDED names agents that exist --------------------------------
for a in $ATTENDED; do
    if [ -f "$REPO/agents/$a/agent.toml" ]; then ok "attended agent $a exists"
    else bad "attended agent $a exists" "no agents/$a/agent.toml: drop it from ATTENDED"; fi
done

# --- (1)(2)(4) each agent's overlay, agent by agent ----------------------
FIRST=""; FIRST_OVERLAY=""
UNATTENDED_OVERLAYS=""
for dir in "$REPO"/agents/*/; do
    agent="$(basename "$dir")"
    [ -f "$dir/agent.toml" ] || continue
    # A codex agent reads no .claude settings, and Codex has no such skills.
    grep -Eq '^provider *= *"codex"' "$dir/agent.toml" && continue

    overlay="$(overlay_of "$agent")"
    if [ -z "$overlay" ]; then
        bad "$agent has an overlay" "no [[patches.agent]] overlay_dir in pack.toml"
        continue
    fi
    local_file="$REPO/$overlay/.claude/settings.local.json"
    shared_file="$REPO/$overlay/.claude/settings.json"

    if is_attended "$agent"; then
        if [ -e "$local_file" ]; then
            bad "$agent keeps every skill" "$overlay carries .claude/settings.local.json, which an attended sitting must not take"
        else
            set_keys=""
            if [ -s "$shared_file" ]; then
                set_keys="$(jq -r '. as $doc
                    | [ "disableBundledSkills", "syncClaudeAiSkills", "syncClaudeAiPlugins", "enabledPlugins" ]
                    | map(select(. as $k | $doc | has($k))) | join(" ")' "$shared_file" 2>/dev/null)"
            fi
            if [ -n "$set_keys" ]; then
                bad "$agent keeps every skill" "$overlay/.claude/settings.json sets $set_keys"
            else
                ok "$agent keeps every skill (via $overlay)"
            fi
        fi
        continue
    fi

    if [ ! -s "$local_file" ]; then
        bad "$agent leaves the unused skills out" "missing $overlay/.claude/settings.local.json"
        continue
    fi
    if ! jq -e . "$local_file" >/dev/null 2>&1; then
        bad "$agent leaves the unused skills out" "$overlay/.claude/settings.local.json is not JSON"
        continue
    fi
    wrong=""
    while IFS= read -r sw; do
        [ -n "$sw" ] || continue
        path="${sw%=*}"; want="${sw##*=}"
        got="$(jq -c "$path" "$local_file" 2>/dev/null)"
        [ "$got" = "$want" ] || wrong="$wrong $path is ${got:-unreadable}, wants $want;"
    done <<EOF
$SWITCHES
EOF
    if [ -n "$wrong" ]; then
        bad "$agent leaves the unused skills out" "$overlay/.claude/settings.local.json:$wrong"
        continue
    fi
    ok "$agent leaves the unused skills out (via $overlay)"

    # --- (3) one set of bytes across the unattended overlays -------------
    if [ -z "$FIRST" ]; then
        FIRST="$local_file"; FIRST_OVERLAY="$overlay"
    else
        case " $UNATTENDED_OVERLAYS " in
            *" $overlay "*) ;;
            *)
                if cmp -s "$FIRST" "$local_file"; then
                    ok "$overlay's settings.local.json matches $FIRST_OVERLAY's"
                else
                    bad "$overlay's settings.local.json matches $FIRST_OVERLAY's" "the files differ"
                fi
                ;;
        esac
    fi
    UNATTENDED_OVERLAYS="$UNATTENDED_OVERLAYS $overlay"
done

[ -n "$FIRST" ] || bad "an unattended Claude agent exists" "none found under agents/"

echo
printf 'unattended-skills wiring: %d passed, %d failed\n' "$PASS" "$FAIL"
[ "$FAIL" -eq 0 ]
