#!/usr/bin/env bash
# doctor/check-wisp-cascade-intact — every bead store enforces the wisp
# auxiliary cascade in its own schema. wisp_labels, wisp_events and
# wisp_comments each carry a FOREIGN KEY on issue_id, and wisp_child_counters
# one on parent_id, all REFERENCES wisps(id) ON DELETE CASCADE ON UPDATE CASCADE.
#
# The constraint carries two properties the code does not carry itself.
# Deleting a wisp through the bulk path issues DELETE FROM wisps plus the
# sync-plane dependency delete and touches no auxiliary table, so the cascade
# is what removes those rows. Writing an auxiliary row that names a wisp with
# no row in wisps is refused only by the constraint; without it the write is
# accepted and the row is an orphan the moment it lands. A store missing the
# constraint therefore accumulates auxiliary rows unreachable from any wisp,
# and nothing in the store's own behaviour reports it.
#
# Schema is asserted, not row counts. A store can be arbitrarily far behind on
# cleanup and still be correct going forward, while a store missing the
# constraint is accumulating whatever its current counts say; and counting
# orphans means a join across the largest tables in the store, which a check
# on a cadence must not issue.
#
# Each loop and split reads its input through a pipe, never a `<<<`
# here-string, because a here-string bash cannot stage in a temp file reads as
# no rows (docs/review-correctness.md, Loop input).
#
# Read-only. Exit 0=OK 1=Warning 2=Error. stdout: message, then "  - detail"
# lines. Probes bounded; an UNREADABLE store warns (1), never passes.

set -u

US=$'\037'

# Severity for a store missing the constraint. A store that has already
# accumulated orphan rows cannot take the constraint back until those rows are
# gone — ADD CONSTRAINT validates existing rows and fails on the first
# violation — so the finding names work sequenced behind a purge rather than
# work that can be done on sight. Raise it to "error" once no store carries a
# standing backlog, which is the point at which every finding is a fresh
# divergence repairable immediately.
SEVERITY="${GC_DOCTOR_WISP_CASCADE_SEVERITY:-warn}"
case "$SEVERITY" in
    warn|error) ;;
    # A check about a constraint that went missing without a word does not get
    # to downgrade itself on a typo.
    *) echo "cannot determine wisp cascade integrity"
       printf '  - %s\n' "GC_DOCTOR_WISP_CASCADE_SEVERITY=\"$SEVERITY\" is neither warn nor error; refusing to guess a severity."
       exit 1 ;;
esac

# The four cascade edges, each as name:table:column. The referenced side is
# wisps(id) and both rules are CASCADE for all four, asserted per row below. A
# present foreign key is checked against its whole tuple, not just its name: a
# same-named key with a DELETE_RULE other than CASCADE, the wrong source column,
# or a different referenced table reads as present while still failing to clear
# the auxiliary rows on delete — the exact state this check has to gate against
# once the city store is repaired. The canonical names stay the key: enforcing the same edge
# under a different name reads as missing here, and renaming one is a schema
# migration that has to reach every store anyway.
EXPECTED=(
    "fk_wisp_labels_issue:wisp_labels:issue_id"
    "fk_wisp_events_issue:wisp_events:issue_id"
    "fk_wisp_comments_issue:wisp_comments:issue_id"
    "fk_wisp_child_counters_parent:wisp_child_counters:parent_id"
)
REF_TABLE=wisps
REF_COLUMN=id

# The IN-clause is built from EXPECTED so the query and the comparison cannot
# name different sets: a constraint listed in one and not the other would read
# as permanently missing, or never be asked about at all.
in_clause=""
for want in "${EXPECTED[@]}"; do in_clause="${in_clause:+$in_clause,}'${want%%:*}'"; done

# REFERENTIAL_CONSTRAINTS carries both rules and the referenced table;
# KEY_COLUMN_USAGE carries the source and referenced columns. Joined on the
# constraint, one row per single-column foreign key yields the whole tuple the
# comparison below checks — the name alone, which is all TABLE_CONSTRAINTS
# exposes, proves a constraint exists, not that it cascades.
FK_QUERY="SELECT rc.CONSTRAINT_NAME AS name, rc.TABLE_NAME AS tbl, kcu.COLUMN_NAME AS col, rc.REFERENCED_TABLE_NAME AS ref_tbl, kcu.REFERENCED_COLUMN_NAME AS ref_col, rc.DELETE_RULE AS del_rule, rc.UPDATE_RULE AS upd_rule
 FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS rc
 JOIN INFORMATION_SCHEMA.KEY_COLUMN_USAGE kcu
   ON kcu.CONSTRAINT_SCHEMA = rc.CONSTRAINT_SCHEMA
  AND kcu.CONSTRAINT_NAME = rc.CONSTRAINT_NAME
  AND kcu.TABLE_NAME = rc.TABLE_NAME
 WHERE rc.CONSTRAINT_SCHEMA = DATABASE()
   AND rc.CONSTRAINT_NAME IN ($in_clause)"

# Zero constraints is ambiguous on its own: a store with no wisp plane at all
# answers exactly as one that lost the cascade. Only that case pays for the
# second query.
PLANE_QUERY="SELECT COUNT(*) AS n FROM INFORMATION_SCHEMA.TABLES
 WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'wisps'"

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

# rig-map.sh prints the map when the listing reads and only its reason when it
# does not, so one capture holds whichever came back.
RIG_MAP="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)/assets/scripts/rig-map.sh"

# `gc rig list` names the stores this check scans, and it can fail
# transiently: a momentary Dolt or lock blip returns a non-zero rc that a
# later call clears. Since this check files an all-rigs BLOCKING finding when
# it cannot enumerate, a single blip must not stand in for "stores
# unscannable" — retry a non-zero rc a bounded number of times, pausing
# briefly so the blip can clear, each attempt drawn from the same doctor
# budget as every probe. An rc of 0 is never retried: rc=0 with no rigs is a
# genuinely empty city, and a retry would return the same nothing. A
# persistent failure and a true empty city both fall through to the
# fail-closed exit below — a check that cannot name the stores has not proven
# the cascade holds.
RIGS_MAX_ATTEMPTS=3
rigs_attempt=0
while : ; do
    rigs_attempt=$((rigs_attempt + 1))
    rigs_raw=$(run_bounded "$RIG_MAP" 2>&1); rigs_rc=$?
    [ "$rigs_rc" -eq 0 ] && break
    [ "$rigs_attempt" -ge "$RIGS_MAX_ATTEMPTS" ] && break
    budget_spent && break
    sleep 1
done
# Each row ends with the flag a gc bd call names its store by: gc bd takes a
# rig's store by the rig's name and the city's own by the city's folder, never
# by path.
scopes=$(printf '%s' "$rigs_raw" | jq -r '.rigs[]? | select((.path // "") != "")
    | [((.name // "") | gsub("[[:cntrl:]]"; " ")), .path, ((.suspended // false) | tostring),
       (if .hq == true then "--city=" + .path else "--rig=" + ((.name // "") | gsub("[[:cntrl:]]"; " ")) end)]
    | join("")' 2>/dev/null)
if [ "$rigs_rc" -ne 0 ] || [ -z "$scopes" ]; then
    echo "cannot determine wisp cascade integrity"
    detail "\`gc rig list --json\` failed (rc=$rigs_rc) or listed no rig paths after $rigs_attempt attempt(s); there is no set of bead stores to scan."
    [ "$rigs_rc" -eq 0 ] || [ -z "$rigs_raw" ] || detail "$rigs_raw"
    exit 1
fi

declare -A GOT
while IFS=$'\037' read -r rig_name rig_path suspended scope; do
    [ -n "$rig_path" ] || continue
    label="${rig_name:-<city>}"
    if [ "$suspended" = "true" ]; then
        notes+=("$label: skipped (suspended — querying its store would auto-start an orphan Dolt server)")
        continue
    fi
    raw=$(run_bounded gc bd sql "$scope" --json "$FK_QUERY" 2>/dev/null); rc=$?
    if [ "$rc" -ne 0 ] || [ -z "$raw" ]; then
        warnings+=("$label: could not read INFORMATION_SCHEMA from $rig_path/.beads (rc=$rc) — this store was NOT checked")
        continue
    fi
    parsed=$(printf '%s' "$raw" | jq -r '.[]? | [.name, .tbl, .col, .ref_tbl, .ref_col, .del_rule, .upd_rule] | join("")' 2>/dev/null)
    if [ $? -ne 0 ]; then
        warnings+=("$label: constraint listing from $rig_path/.beads could not be parsed — this store was NOT checked")
        continue
    fi

    # name -> "tbl<US>col<US>ref_tbl<US>ref_col<US>del_rule<US>upd_rule"
    GOT=()
    while IFS=$'\037' read -r gname gtbl gcol grtbl grcol gdel gupd; do
        [ -n "$gname" ] || continue
        GOT["$gname"]="$gtbl$US$gcol$US$grtbl$US$grcol$US$gdel$US$gupd"
    done < <(printf '%s\n' "$parsed")

    problems=(); absent=0
    for want in "${EXPECTED[@]}"; do
        name="${want%%:*}"; rest="${want#*:}"; etbl="${rest%%:*}"; ecol="${rest##*:}"
        got="${GOT[$name]:-}"
        if [ -z "$got" ]; then
            problems+=("$name (absent)"); absent=$((absent + 1)); continue
        fi
        [ "$got" = "$etbl$US$ecol$US$REF_TABLE$US$REF_COLUMN${US}CASCADE${US}CASCADE" ] && continue
        # Present but not the whole tuple — name each field that diverges, so
        # the finding says what to fix, not merely that something is off.
        IFS="$US" read -r gtbl gcol grtbl grcol gdel gupd < <(printf '%s\n' "$got")
        d=""
        [ "$gtbl" = "$etbl" ]        || d="${d:+$d; }table=$gtbl want $etbl"
        [ "$gcol" = "$ecol" ]        || d="${d:+$d; }column=$gcol want $ecol"
        [ "$grtbl" = "$REF_TABLE" ]  || d="${d:+$d; }references=$grtbl want $REF_TABLE"
        [ "$grcol" = "$REF_COLUMN" ] || d="${d:+$d; }referenced column=$grcol want $REF_COLUMN"
        [ "$gdel" = "CASCADE" ]      || d="${d:+$d; }ON DELETE=$gdel want CASCADE"
        [ "$gupd" = "CASCADE" ]      || d="${d:+$d; }ON UPDATE=$gupd want CASCADE"
        problems+=("$name ($d)")
    done

    [ "${#problems[@]}" -ne 0 ] || continue

    # Every expected name absent is ambiguous: a store with no wisp plane at all
    # answers the same way. A present-but-wrong constraint proves the plane
    # exists, so only the all-absent case pays for the second query.
    if [ "$absent" -eq "${#EXPECTED[@]}" ]; then
        plane=$(run_bounded gc bd sql "$scope" --json "$PLANE_QUERY" 2>/dev/null)
        if [ "$(printf '%s' "$plane" | jq -r '.[0].n // 0' 2>/dev/null)" = "0" ]; then
            notes+=("$label: no wisps table — this store carries no wisp plane, so the cascade does not apply")
            continue
        fi
    fi

    finding="$label: $rig_path/.beads is not enforcing ${#problems[@]} of ${#EXPECTED[@]} wisp cascade constraints (${problems[*]}) — a constraint that is absent or does not cascade lets the bulk wisp delete leave the matching auxiliary rows behind, and a write naming a wisp with no row in wisps is accepted rather than refused. Repair an absent constraint with ALTER TABLE <table> ADD CONSTRAINT <name> FOREIGN KEY (issue_id, or parent_id on wisp_child_counters) REFERENCES wisps(id) ON DELETE CASCADE ON UPDATE CASCADE; a constraint present with the wrong shape must be dropped (ALTER TABLE <table> DROP FOREIGN KEY \`<name>\`) and re-added the same way. Adding validates existing rows and so has to follow a purge of this store's orphaned auxiliary rows"
    if [ "$SEVERITY" = "error" ]; then errors+=("$finding"); else warnings+=("$finding"); fi
done < <(printf '%s\n' "$scopes")

if [ "${#errors[@]}" -ne 0 ]; then
    echo "wisp cascade not enforced: ${#errors[@]} store(s)"
    detail "${errors[@]}"
    detail ${warnings[@]+"${warnings[@]}"}
    detail ${notes[@]+"${notes[@]}"}
    exit 2
fi
if [ "${#warnings[@]}" -ne 0 ]; then
    echo "wisp cascade incomplete: ${#warnings[@]} finding(s)"
    detail "${warnings[@]}"
    detail ${notes[@]+"${notes[@]}"}
    exit 1
fi
echo "OK: every store enforces the wisp auxiliary cascade on wisps(id)"
detail ${notes[@]+"${notes[@]}"}
exit 0
