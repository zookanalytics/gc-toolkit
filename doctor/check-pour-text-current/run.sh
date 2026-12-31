#!/usr/bin/env bash
# doctor/check-pour-text-current — I9: the pack each rig executes is the pack
# that landed (docs/component-model.md §3). A graph.v2 step's description
# renders once, at pour, from rigs/<rig>, the checkout the runtime executes,
# and that checkout advances on the reconciler's 15m cooldown
# (orders/reconcile-rig-checkouts.toml). The findings: LAGGED, a checkout
# behind its remote past the self-heal window; UNFETCHED, a checkout whose
# remote-tracking ref is not the tip origin holds, or whose origin could not be
# read. UNFETCHED is the fail-open case: a ref that no fetch has brought up to
# origin's tip misses what landed since, so the behind-count measured against
# it is a floor, and the check reports it as one. A run poured before its
# formula last changed is no finding: nothing re-renders a poured run, so every
# formula change leaves the runs poured before it on their old text, and
# whether one should be poured again turns on what the change did, which no
# file history shows.
# Deliberately never fetches — a doctor check is a read, and fetching would
# repair the condition it observes. It reads origin's tip with `git ls-remote`,
# which writes nothing. Read-only.
# Exit 0=OK 1=Warning 2=Error. stdout: first line = message, then "  - detail"
# lines. Live probes are bounded; an UNREADABLE probe warns (1), never passes.

set -u


# The reconciler's cooldown, and the multiplier that turns it into a "no
# longer self-healing" threshold. 3x, not 1x: a cooldown order fires slower
# than it declares (the queue is serialized; ~19m gaps measured on a healthy
# 15m cadence), and a threshold at the interval would flag the duty cycle.
INTERVAL="${GC_DOCTOR_RECONCILE_INTERVAL:-900}"
SLACK="${GC_DOCTOR_RECONCILE_SLACK:-3}"

errors=(); warnings=(); notes=()
# >>> doctor-budget
# One deadline for the whole check, anchored at process start. `gc doctor
# --check-timeout` (default 60s) abandons an overrunning check and discards
# everything it had buffered, so a check that has not printed by then is never
# heard. A per-probe constant does not hold that line: the probes below run
# once per rig, so their ceilings sum. Each probe gets the time still left
# instead, capped at half the budget so one wedged store cannot eat the rest,
# and a probe that no longer fits is refused with 124 — `timeout`'s own expiry
# code, which every caller's "this store was NOT checked" arm already handles.
# GC_DOCTOR_CHECK_TIMEOUT overrides the default, in whole seconds. Nothing
# exports it: the runner passes GC_CITY_PATH and GC_PACK_DIR and no budget.
BUDGET_DEFAULT=60; BUDGET_RESERVE=5; BUDGET_MIN_PROBE=2
budget_now() { if [ -n "${EPOCHSECONDS:-}" ]; then printf %s "$EPOCHSECONDS"; else date +%s; fi; }
budget_init() {
    BUDGET_TOTAL="${GC_DOCTOR_CHECK_TIMEOUT:-$BUDGET_DEFAULT}"; BUDGET_TOTAL="${BUDGET_TOTAL%s}"
    case "$BUDGET_TOTAL" in ''|*[!0-9]*) BUDGET_TOTAL="$BUDGET_DEFAULT" ;; esac
    BUDGET_CAP=$(( BUDGET_TOTAL / 2 ))
    BUDGET_DEADLINE=$(( $(budget_now) - SECONDS + BUDGET_TOTAL - BUDGET_RESERVE ))
}
budget_slice() {
    local left=$(( BUDGET_DEADLINE - $(budget_now) ))
    [ "$left" -le "$BUDGET_CAP" ] || left="$BUDGET_CAP"
    [ "$left" -ge 0 ] || left=0
    printf %s "$left"
}
budget_spent() { [ "$(budget_slice)" -lt "$BUDGET_MIN_PROBE" ]; }
run_bounded() { local s; s=$(budget_slice); [ "$s" -ge "$BUDGET_MIN_PROBE" ] || return 124
    if command -v timeout >/dev/null 2>&1; then timeout "$s" "$@" </dev/null; else "$@" </dev/null; fi; }
# A probe fed from a pipe cannot borrow run_bounded's </dev/null.
run_piped() { local s; s=$(budget_slice); [ "$s" -ge "$BUDGET_MIN_PROBE" ] || return 124
    if command -v timeout >/dev/null 2>&1; then timeout "$s" "$@"; else "$@"; fi; }
budget_init
# <<< doctor-budget
detail() { local v; for v in "$@"; do printf '  - %s\n' "$v"; done; }
mins() { printf '%s' "$(( $1 / 60 ))"; }

NOW=$(date -u +%s 2>/dev/null || echo 0)
if [ "$NOW" -eq 0 ]; then
    echo "cannot determine whether the executed pack is current (I9)"
    detail "date(1) could not produce an epoch timestamp; every age below would be meaningless."
    exit 1
fi
STALE_AFTER=$(( INTERVAL * SLACK ))

# rig-map.sh prints the map when the listing reads and only its reason when it
# does not, so one capture holds whichever came back.
RIG_MAP="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)/assets/scripts/rig-map.sh"
# `gc rig list` is the roster the reconciler itself reads
# (assets/scripts/reconcile-rig-checkouts.sh), so this asserts that order's
# own contract over exactly the set it promises to keep current.
rigs_raw=$(run_bounded "$RIG_MAP" 2>&1); rigs_rc=$?
if [ "$rigs_rc" -ne 0 ] || [ -z "$rigs_raw" ]; then
    echo "cannot determine whether the executed pack is current (I9)"
    detail "\`gc rig list --json\` failed (rc=$rigs_rc) or returned nothing; there is no set of checkouts to scan."
    [ "$rigs_rc" -eq 0 ] || [ -z "$rigs_raw" ] || detail "$rigs_raw"
    exit 1
fi
# US-joined so a rig with an empty name still yields its other fields intact.
scopes=$(printf '%s' "$rigs_raw" \
    | jq -r '.rigs[]? | select((.path // "") != "")
             | [((.name // "") | gsub("[[:cntrl:]]"; " ")), .path,
                ((.hq // false) | tostring)]
             | join("\u001f")' 2>/dev/null)
if [ -z "$scopes" ]; then
    echo "cannot determine whether the executed pack is current (I9)"
    detail "\`gc rig list --json\` listed no rig paths; the listing shape changed or the output is corrupt."
    exit 1
fi

checked=0; unfetched=0

# check_currency <label> <checkout> — LAGGED and UNFETCHED for one pack-source
# checkout.
check_currency() {
    local label="$1" rig_path="$2"
    local remote default copy behind listed probe_rc tip head_short oldest waited

    # The remote the reconciler advances to, resolved the same way it does.
    remote=$(run_bounded git -C "$rig_path" symbolic-ref --short refs/remotes/origin/HEAD 2>/dev/null)
    [ -n "$remote" ] || remote="origin/main"
    default="${remote#origin/}"
    if ! copy=$(run_bounded git -C "$rig_path" rev-parse --verify --quiet "$remote" 2>/dev/null); then
        warnings+=("$label: remote-tracking ref \`$remote\` does not exist in $rig_path — currency was NOT checked")
        return 0
    fi
    behind=$(run_bounded git -C "$rig_path" rev-list --count "HEAD..$remote" 2>/dev/null)
    case "$behind" in
        ''|*[!0-9]*)
            warnings+=("$label: could not count commits behind \`$remote\` — currency was NOT checked")
            return 0 ;;
    esac
    checked=$((checked + 1))

    # The behind-count is only as current as the checkout's copy of origin's
    # branch, which moves only when a fetch takes what landed, so the check
    # asks origin for its tip. GIT_TERMINAL_PROMPT=0 keeps git from asking for
    # credentials on the terminal. A pattern matches the tail of a ref's name,
    # so only the line with the exact name counts. Both UNFETCHED arms are the
    # fail-open case, reported even when behind=0, and especially then.
    listed=$(run_bounded env GIT_TERMINAL_PROMPT=0 git -C "$rig_path" ls-remote origin "refs/heads/$default" 2>/dev/null)
    probe_rc=$?
    tip=$(printf '%s\n' "$listed" | awk -v ref="refs/heads/$default" '$2 == ref { print $1; exit }')
    if [ -z "$tip" ]; then
        unfetched=$((unfetched + 1))
        warnings+=("$label: \`git -C $rig_path ls-remote origin refs/heads/$default\` exited $probe_rc without listing that branch, so whether \`$remote\` is origin's tip is unknown, and \"behind=$behind\" is a floor, not the lag. Run it to see why.")
    elif [ "$tip" != "$copy" ]; then
        unfetched=$((unfetched + 1))
        warnings+=("$label: \`$remote\` here is ${copy:0:10}, but origin's $default is ${tip:0:10}, so \"behind=$behind\" is a floor, not the lag. A landing reads this way until a fetch takes it, and \`git -C $rig_path fetch origin\` takes it or shows why a fetch fails.")
    fi

    [ "$behind" -gt 0 ] || return 0
    head_short=$(run_bounded git -C "$rig_path" rev-parse --short HEAD 2>/dev/null || echo '?')

    # Age the finding by how long the OLDEST unmerged commit has waited: that is
    # how long the city has been executing something other than what landed.
    # Under an UNFETCHED arm the count is a floor, and the commits it holds
    # landed all the same, so they are aged the same way.
    oldest=$(run_bounded git -C "$rig_path" log --format=%ct --reverse "HEAD..$remote" 2>/dev/null | head -n1)
    case "$oldest" in
        ''|*[!0-9]*)
            notes+=("$label: behind \`$remote\` by $behind commit(s) at $head_short; could not date them, so not judged against the $(mins "$STALE_AFTER")m threshold")
            return 0 ;;
    esac
    waited=$(( NOW - oldest ))
    if [ "$waited" -gt "$STALE_AFTER" ]; then
        errors+=("$label: executing a pack $behind commit(s) behind \`$remote\` at $head_short, and the oldest has been waiting $(mins "$waited")m — past the $(mins "$STALE_AFTER")m self-heal window. Agents in this rig are running reviewed code that is not what landed.")
    else
        notes+=("$label: behind \`$remote\` by $behind commit(s) at $head_short, oldest $(mins "$waited")m — inside the reconciler's $(mins "$STALE_AFTER")m window, self-healing")
    fi
}

while IFS=$'\037' read -r rig_name rig_path is_hq; do
    [ -n "$rig_path" ] || continue
    label="${rig_name:-<unnamed>}"
    if [ "$is_hq" = "true" ]; then
        # Not a pack source, and reconcile-rig-checkouts.sh deliberately
        # excludes it (`select(.hq != true)`) — noted, not judged.
        notes+=("$label: HQ rig — not a pack source and deliberately excluded by reconcile-rig-checkouts.sh (\`select(.hq != true)\`); its checkout currency is not judged")
    elif [ ! -d "$rig_path/.git" ]; then
        warnings+=("$label: $rig_path is not a git checkout — currency of its pack source was NOT checked")
    else
        check_currency "$label" "$rig_path"
    fi
done <<< "$scopes"

if [ "$checked" -eq 0 ]; then
    echo "cannot determine whether the executed pack is current (I9)"
    detail "No pack-source checkout could be examined."
    detail ${warnings[@]+"${warnings[@]}"}
    detail ${notes[@]+"${notes[@]}"}
    exit 1
fi
if budget_spent; then
    warnings+=("this run reached its ${BUDGET_TOTAL}s doctor budget before every probe ran — what follows is partial, and an arm skipped for time is not an arm that passed")
fi
if [ "${#errors[@]}" -ne 0 ]; then
    echo "${#errors[@]} checkout(s) executing a pack that is not what landed (I9)"
    detail "${errors[@]}"
    detail ${warnings[@]+"${warnings[@]}"}
    detail ${notes[@]+"${notes[@]}"}
    exit 2
fi
if [ "${#warnings[@]}" -ne 0 ]; then
    # The doctor order's record keeps only this first line as the check's
    # message, so it names an UNFETCHED checkout rather than calling the pack
    # current.
    if [ "$unfetched" -ne 0 ]; then
        echo "executed pack may be behind what landed: $unfetched checkout(s) not refreshed from origin (I9)"
    else
        echo "executed pack looks current across $checked checkout(s), but ${#warnings[@]} probe(s) could not be read (I9)"
    fi
    detail "${warnings[@]}"
    detail ${notes[@]+"${notes[@]}"}
    exit 1
fi
echo "OK: executed pack is current across $checked checkout(s)"
detail ${notes[@]+"${notes[@]}"}
exit 0
