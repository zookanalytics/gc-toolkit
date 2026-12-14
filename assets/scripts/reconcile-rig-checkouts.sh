#!/usr/bin/env bash
# reconcile-rig-checkouts — keep the live rigs/* checkouts advanced to origin.
#
# The live rigs/* checkouts are what the runtime executes (pack
# source = "rigs/<rig>"); the refinery merges PRs via its own clone, so a
# merged PR is NOT live until the checkout syncs. For each rig but the HQ root
# this runs `git fetch origin` and, with HEAD on origin's default branch,
# `git merge --ff-only --no-overwrite-ignore origin/<default>`.
#
# --ff-only advances only on a clean fast-forward, keeps a dirty file the
# incoming commits do not touch, and refuses, mutating nothing, on a divergence,
# on a local change to a path the incoming commits rewrite, or on untracked
# content in the way of what they write. --no-overwrite-ignore makes that
# include an ignored file, which git otherwise overwrites. A file the incoming
# commits delete leaves the working tree with them when its copy is unmodified,
# as in any fast-forward.
#
# The rig root must also stay ON the default branch: it is a deploy mirror, and a
# HEAD parked elsewhere (detached, or a feature/integration branch an agent
# checked out and left) never fast-forwards and serves an off-default build to
# directory-imported packs. ff-only cannot see that, since a checkout ahead of
# the default reports "Already up to date" and looks advanced, so this reads the
# local branch first and runs no fast-forward on a parked HEAD.
#
# A pack the city imports from a checkout runs from its working tree, and the
# city's config names that pack's agents by exact name, so a tree that drops or
# renames one stops the config from loading. Any checkout under the city's root
# can hold such a pack, named by the city's imports or by another pack's. So
# before it fast-forwards a checkout under the city's root, the pass runs
# `gc config show --validate` on a copy of the city with the incoming tree in
# the checkout's place (scratch_city), and on one with the tree at HEAD. It
# holds the fast-forward when the config does not load with the incoming tree
# but does with the tree at HEAD. A config that fails with both trees holds
# nothing, because the check cannot tell then whether the incoming commits
# break it: the city's own config may fail already, or the copy may lack
# something the city's load needs (scratch_city). A held fast-forward takes the
# exception path, with what gc said.
#
# A parked HEAD and a refused fast-forward take the exception path, which never
# touches the checkout: one idempotent bead per blocked rig records why, and a
# human gate on it asks someone to act. A rig whose fetch fails is skipped until
# a pass that can fetch. The failed fetch leaves the checkout's .git/FETCH_HEAD
# empty, which doctor/check-pour-text-current reports as unfetched. Each run of
# the doctor order (orders/doctor-run.toml) records that check, and the helm
# board's city page shows a check that two runs in a row found failing
# (services/helm/README.md), so a fetch that keeps failing reaches a person and
# a single failed pass does not. When the store cannot be read for a rig's
# bead, the pass warns and leaves the bead to a pass that can, so a failed read
# never files a second bead and gate beside the one already open.
#
# A stalled deploy has to reach someone. The per-rig bead is the durable,
# self-healing SUBJECT: it carries the diagnosis and auto-closes when the rig
# next fast-forwards cleanly. human-gate.sh files a human gate that blocks it,
# which the helm board shows to the operator. It files nothing and exits 0
# while that gate is open or while the quiet window below holds. It exits
# non-zero when it could not read the bead's gates, or could not file the gate.
#
# A parked HEAD and a refused fast-forward need a person's judgment of what is
# in the checkout, so their bead is NOT handed to a fixed agent address: an
# address no agent holds is a bead nobody works, and a nudge into the void is
# worse than no safety net. Their gate is filed on the pass that finds them.
#
# A held fast-forward is the one stall handed to an agent first. Its remedy is
# an edit of the town's city.toml, which is the mechanik's to make
# (docs/authority-map.md, "Edit the town repo"), and its bead carries what gc
# said, from which that edit can be worked out. So the pass that files the bead
# routes it to the mechanik, nudges the mechanik, and files no gate. A later
# pass that finds the hold still standing files the gate, as does a pass whose
# route does not land. That gate is the safety net a fixed address lacks: an
# address no session holds, a nudge that does not arrive, a task taken and
# left, and an edit that does not clear the hold each leave the hold standing
# at the next pass.
#
# Runs as an exec order (no LLM, no agent, no wisp).
set -euo pipefail

SELF_DIR="$(cd "$(dirname "$0")" 2>/dev/null && pwd)"
# shellcheck source=bd-lib.sh
. "${GC_BD_LIB:-$SELF_DIR/bd-lib.sh}" || { echo "reconcile-rig-checkouts: cannot source bd-lib.sh beside this script" >&2; exit 1; }
HUMAN_GATE_SH="${GC_RECONCILE_HUMAN_GATE_TOOL:-$SELF_DIR/human-gate.sh}"

# The store the per-rig subject bead lives in. Its gate lands beside it.
RECONCILE_RIG="${RECONCILE_BEAD_RIG:-gc-toolkit}"
# A blocked rig stays blocked from one pass to the next, and each pass detects
# it again on the same subject bead, so the gate's call declares a quiet window:
# a person's moot or benign answer stands for a day. A rig that blocks again
# after a clean sync files on a new subject bead, which no earlier answer mutes.
QUIET_WINDOW=86400

# open_bead <rig> — the id of the rig's open reconcile bead, or nothing when
# the store holds none. A store bd_list cannot read, or a row with no id,
# returns non-zero, so a caller never takes a failed read for a rig with no bead.
open_bead() {
    local rows
    rows=$(bd_list --rig "$RECONCILE_RIG" --metadata-field "reconcile_rig=$1") || return 1
    jq -er 'if length == 0 then "" else .[0].id | strings | select(. != "") end' <<< "$rows" 2>/dev/null
}

# File a stalled rig as a human gate that blocks its subject bead. The exit
# status is human-gate.sh's, so the caller can report a total failure.
gate_divergence() {
    local subject="$1" key="$2" message="$3"
    "$HUMAN_GATE_SH" --subject "$subject" --key "$key" --quiet-window "$QUIET_WINDOW" \
        --message "$message" >/dev/null
}

# bead_field <bead> <jq path> — the field of the reconcile bead <bead> at the
# path, such as .assignee, or nothing when it carries none or cannot be read.
bead_field() {
    gc bd --rig "$RECONCILE_RIG" show "$1" --json 2>/dev/null \
        | jq -r ".[0] | $2 // empty" 2>/dev/null || true
}

# Route a held fast-forward's bead to the mechanik as Gas City's own route to
# it, a sling that pours nothing and files no convoy, which the mechanik's hook
# offers (docs/authority-map.md, "Route work"). Gas City names the mechanik
# after the key the city imports the pack under, so its name comes from the
# city's roster (resolve-route.sh). A route gives a running agent no turn, so
# the mechanik is nudged too. It fails when the roster names no one mechanik or
# the route does not land. A nudge that does not land is reported, and the next
# pass puts the hold to a person if it still stands.
route_to_mechanik() {
    local bead="$1" name="$2" mechanik
    mechanik=$("$SELF_DIR/resolve-route.sh" mechanik 2>/dev/null </dev/null) || return 1
    gc sling "$mechanik" "$bead" --no-formula --no-convoy >/dev/null 2>&1 </dev/null || return 1
    gc session nudge "$mechanik" "$bead is routed to you: rigs/$name is held off its remote, because the city's config does not load with the tree the remote brings. The bead says what gc said and what to edit in the town's city.toml." >/dev/null 2>&1 </dev/null \
        || warn "rigs/$name's held fast-forward is routed to $mechanik as $bead, but the nudge did not land, so the next pass puts it to a person if it still stands"
    return 0
}

# Withdraw the gate on a subject whose stall has resolved. The subject bead
# auto-closes on a clean sync, and its gate blocks that close until it is
# cleared, so a rig that recovers before the operator answers would otherwise
# leave a moot gate on the board and the subject open behind it. The subject
# tracks exactly this one stall and clears only on a clean sync, so
# subject-resolved is premise-moot here: human-gate.sh --retract resolves the
# open gate with a moot: reason. A failure returns non-zero so the caller skips
# the subject close: bd list defaults away from closed beads and open_bead does
# not pass --all, so leaving the subject open on failure is the retry handle —
# the next patrol re-finds it and retries.
retract_gate() {
    local subject="$1" key="$2" message="$3"
    if "$HUMAN_GATE_SH" --retract --subject "$subject" --key "$key" --message "$message" >/dev/null; then
        return 0
    fi
    warn "could not withdraw the gate on $subject — leaving its subject open so the next patrol retries"
    return 1
}

# A rig that fast-forwarded clears its exception: withdraw the gate as moot,
# then close the subject. The close waits on retract_gate, so a failed
# withdrawal leaves the subject open as the retry handle, as a failed read of
# the subject does.
resolve_subject() {
    local name="$1" reading="$2" bead holder
    if ! bead=$(open_bead "$name"); then
        warn "could not read the reconcile bead of rigs/$name, which fast-forwarded — an open one keeps its gate until a pass that can read the store withdraws it"
        return 0
    fi
    [ -n "$bead" ] || return 0
    if retract_gate "$bead" "reconcile-diverged-$name" "$reading; the stall this gate asked about is resolved."; then
        # Gas City's close gate asks the close of a plain task for its work
        # record, and a subject ships nothing.
        gc bd --rig "$RECONCILE_RIG" update "$bead" --set-metadata gc.work_outcome=no-op >/dev/null 2>&1 || true
        # bd refuses to close a bead another actor holds, as the mechanik holds
        # a held fast-forward's bead it took, and the stall is over whoever
        # holds it. So the claim read here is released first, only while the
        # holder read here still holds the bead: bd compares the holder's name
        # in its own transaction. A claim another actor took since the read
        # stays in place, and the next pass, which finds the subject still
        # open, retries. A claim the same holder gave up and took again since
        # the read carries the same name, so it is released as the one read
        # would have been.
        holder=$(bead_field "$bead" '.assignee')
        [ -z "$holder" ] || gc bd --rig "$RECONCILE_RIG" unclaim "$bead" --if-assignee "$holder" --reason "$reading" >/dev/null 2>&1 || true
        gc bd --rig "$RECONCILE_RIG" close "$bead" --reason "$reading" >/dev/null 2>&1 || true
    fi
}

# scratch_city <dir> <path> <rel> <rev> — a copy of the city in <dir> with the
# tree of <rev> in place of the checkout at <path>, which <rel> names from the
# city's root. The copy differs from the city in these ways:
# - Every other entry of the city's root but .gc, and of each folder on the way
#   to the checkout, is a link to the city's own. gc reads the city's file
#   through it, such as an include fragment or a pack in another checkout, and
#   the check sees the incoming tree.
# - A path the config gives absolutely, or through a link to the checkout,
#   reaches the live checkout from the copy too. Such a path can be an import's
#   source, packs/<name> linked to rigs/<rig>, or a rig's path in .gc/site.toml,
#   from which Gas City loads the rig's own pack.toml when the rig has no
#   imports or includes. The check does not see the incoming tree in a pack
#   reached that way, so a change there goes unchecked. When the config also
#   reaches the checkout by a relative path, the load with the incoming tree
#   reads that pack at HEAD beside it, which can hold a fast-forward the city
#   would load, such as one that moves an agent into that pack.
# - The copy lacks what git archive leaves out of the checkout's place: an
#   untracked or ignored file, a local change, which it holds as committed, a
#   submodule's files, .git, and a path the export-ignore attribute names. It
#   lacks everything in .gc but a copy of site.toml, because the city's .gc is
#   its running state and a load writes there. It also lacks whatever a
#   relative path that climbs out of the city's root names, since that path
#   reads beside the copy. When the load with the tree at HEAD needs one of
#   these, it fails, so nothing is held and the fast-forward goes ahead
#   unchecked. When only the load with the incoming tree needs one, such as a
#   pack the incoming commits import from an untracked folder, that load fails
#   alone, which can hold a fast-forward the city would load. When a load does
#   without one of these, the check sees the incoming tree without it, so a
#   local change the fast-forward keeps goes unchecked.
# - A path the incoming commits mark export-ignore is missing from the incoming
#   copy alone, which can hold a tree the city would load.
# - The copy fills export-subst placeholders, and the name of <dir>, next or
#   head in config_refusal, is the city's name when neither city.toml nor
#   .gc/site.toml names the city. The check sees the incoming tree, though a
#   load that turns on either, such as a bead prefix Gas City derives from the
#   city's name when none is set, can differ from the city's.
# - A copy that cannot be built holds nothing, and the fast-forward goes ahead
#   unchecked.
scratch_city() (
    dir="$1" path="$2" rest="$3" rev="$4" from="$CITY_DIR"
    shopt -s dotglob nullglob
    mkdir -p "$dir/.gc" || exit 1
    [ ! -f "$from/.gc/site.toml" ] || cp "$from/.gc/site.toml" "$dir/.gc/" || exit 1
    while [ -n "$rest" ]; do
        step="${rest%%/*}" links=()
        for entry in "$from"/*; do
            [ "$entry" = "$from/$step" ] || [ "$entry" = "$CITY_DIR/.gc" ] || links+=("$entry")
        done
        [ "${#links[@]}" -eq 0 ] || ln -s "${links[@]}" "$dir/" || exit 1
        from="$from/$step" dir="$dir/$step" rest="${rest#"$step"}" rest="${rest#/}"
        mkdir "$dir" || exit 1
    done
    git -C "$path" archive "$rev" | tar -x -C "$dir"
)

# config_refusal <path> <remote> — gc's error lines when the city's config does
# not load with the tree a fast-forward of the checkout at <path> to <remote>
# brings, but does with the tree at HEAD (see the header). It runs no check on
# a checkout outside the city's root, or one the fast-forward would not move.
config_refusal() {
    local path="$1" remote="$2" root up="" at rel head next scratch said=""
    [ -n "$CITY_DIR" ] && [ -f "$CITY_DIR/city.toml" ] || return 0
    # The rig map can name a checkout under the root through a link the root's
    # own path does not take, to the root, to a folder below it or to the
    # checkout itself. So the checkout's listed path is read from the top. The
    # first folder on it that resolves to the root or below it gives the
    # checkout's place in the copy: where that folder resolves below the root,
    # followed by the rest of the listed path. The checkout's own path is
    # resolved only when no folder above it resolves there, because one linked
    # into the city from a folder outside it resolves outside the root, though
    # the city's config can name it through the link.
    root=$(cd "$CITY_DIR" 2>/dev/null && pwd -P) || return 0
    rel="${path#/}"
    while :; do
        at=$(cd "${up:-/}" 2>/dev/null && pwd -P) || at=""
        case "$at/" in "$root"/*) break ;; esac
        [ -n "$rel" ] || return 0
        up="$up/${rel%%/*}"
        case "$rel" in */*) rel="${rel#*/}" ;; *) rel="" ;; esac
    done
    rel="${at#"$root"}${rel:+/$rel}" rel="${rel#/}"
    [ -n "$rel" ] || return 0
    head=$(git -C "$path" rev-parse HEAD 2>/dev/null) && next=$(git -C "$path" rev-parse "$remote" 2>/dev/null) || return 0
    [ "$head" != "$next" ] && git -C "$path" merge-base --is-ancestor "$head" "$next" 2>/dev/null || return 0
    scratch=$(mktemp -d "${TMPDIR:-/tmp}/reconcile-config.XXXXXX") || return 0
    if scratch_city "$scratch/next" "$path" "$rel" "$next" \
        && ! said=$(gc config show --validate --city "$scratch/next" 2>&1 >/dev/null) \
        && scratch_city "$scratch/head" "$path" "$rel" "$head" \
        && gc config show --validate --city "$scratch/head" >/dev/null 2>&1; then
        said=$(printf '%s\n' "$said" | grep -v ': warning: ' || true)
        printf '%s\n' "${said:-gc config show --validate refused the incoming tree with no error line}"
    fi
    rm -rf -- "$scratch"
}

advanced=0; blocked=0
map=$("$SELF_DIR/rig-map.sh") || exit 0
rigs=$(jq -r '.rigs[] | select(.hq != true) | "\(.name)\t\(.path)"' <<< "$map") || exit 0
# The city's root, whose config the packs in its checkouts feed.
CITY_DIR=$(jq -r '[.rigs[] | select(.hq == true) | .path][0] // empty' <<< "$map")

while IFS=$'\t' read -r name path; do
    [ -n "${name:-}" ] && [ -d "$path/.git" ] || continue
    git -C "$path" fetch origin --quiet 2>/dev/null || continue
    remote=$(git -C "$path" symbolic-ref --short refs/remotes/origin/HEAD 2>/dev/null || echo origin/main)
    default_branch="${remote#origin/}"

    # The fast-forward runs only on the default branch (see the header). When
    # git refuses it, the refusal keeps git's error lines and the paths it names
    # under them, and drops git's advice lines, which suggest commits, stashes
    # and merges that a deploy mirror never takes.
    local_branch=$(git -C "$path" symbolic-ref --short HEAD 2>/dev/null || true)
    refusal=""
    held=""
    [ "$local_branch" != "$default_branch" ] || held=$(config_refusal "$path" "$remote")
    if [ "$local_branch" = "$default_branch" ] && [ -z "$held" ]; then
        if refusal=$(git -C "$path" merge --ff-only --no-overwrite-ignore "$remote" 2>&1 >/dev/null); then
            # Advanced or already up to date.
            advanced=$((advanced + 1))
            resolve_subject "$name" "rigs/$name fast-forwarded cleanly to $remote"
            continue
        fi
        refusal=$(printf '%s\n' "$refusal" | awk '/^(Please |Aborting$|hint:)/ || NF == 0 { next } { sub(/^\t/, "  "); print }')
        [ -n "$refusal" ] || refusal="git merge --ff-only refused with no message"
    fi

    # Reached when the HEAD is parked off the default branch, the city's config
    # does not load with the incoming tree, or git refused the fast-forward.
    # File the subject bead, and its human gate unless the bead goes to the
    # mechanik first (see the header).
    blocked=$((blocked + 1))
    porcelain=$(git -C "$path" status --porcelain 2>/dev/null || true)
    local_log=$(git -C "$path" log --oneline "$remote"..HEAD 2>/dev/null || true)
    title="Reconcile: rigs/$name cannot fast-forward to $remote"
    # The reset a diverged checkout's gate hands a person. It refuses rather
    # than loses what is in its way.
    reset_cmd="git -C $path checkout --no-overwrite-ignore -B $default_branch $remote"
    restore_cmd="git -C $path restore --source=HEAD --staged --worktree -- <file>"
    if [ -n "$held" ]; then
        stall=config
        incoming_log=$(git -C "$path" log --oneline HEAD.."$remote" 2>/dev/null || true)
        body=$(printf 'rigs/%s is held where it is: the config of the city does not load with the\ntree %s brings, though it loads with the tree the checkout holds now.\nPath: %s\nCity: %s\n\n## What gc config show --validate said\n%s\n\n## For the mechanik\nThe city.toml of the town names the agents of this pack by exact name, so an\nincoming commit that deletes or renames one fails the whole load. The edit that\nmakes the config load with the incoming tree is a town edit, which is yours to\nmake (docs/authority-map.md, "Edit the town repo"):\n- Take out, or rename, each entry of the town'"'"'s city.toml that the error above\n  names, as that row of the authority map has the edit made.\n- Leave this bead open. The reconcile pass closes it once the incoming tree is\n  live. A bead closed while the hold stands is filed and routed again, with no\n  question to a person.\n- A question to a person can appear on this bead while you hold it. A later\n  pass filed it because the hold still stood then. It does not stop your edit,\n  and the pass withdraws it once the incoming tree is live.\n- When the edit cannot be worked out from this bead, or the pack change looks\n  like one that should not have landed, write why in a note on this bead and\n  leave it, and the next pass puts the hold to a person. Reverting the pack\n  change on %s is a person'"'"'s call, not a town edit.\n\n## git log --oneline HEAD..%s\n%s\n' \
            "$name" "$remote" "$path" "$CITY_DIR" "$held" "$default_branch" "$remote" "$incoming_log")
    elif [ "$local_branch" != "$default_branch" ]; then
        stall=parked
        body=$(printf 'rigs/%s is parked off %s — its live checkout HEAD is on %s.\nPath: %s\n\nThe rig root is a deploy mirror: reconcile fast-forwards it to %s and\ndirectory-imported packs build from its working tree, so nothing checks out a\nbranch or commits there. Restore it once any local work is saved elsewhere:\n  git -C %s checkout %s\nThis bead closes on its own when the rig next fast-forwards cleanly.\n\n## git status --porcelain\n%s\n\n## git log --oneline %s..HEAD\n%s\n' \
            "$name" "$default_branch" "${local_branch:-<detached HEAD>}" "$path" \
            "$default_branch" "$path" "$default_branch" "$porcelain" "$remote" "$local_log")
    elif git -C "$path" merge-base --is-ancestor HEAD "$remote" 2>/dev/null; then
        stall=behind
        body=$(printf 'rigs/%s could not fast-forward to %s, though it is only behind it.\nPath: %s\n\n## What git refused\n%s\n\nJudge each path git names, then act. This bead closes on its own when the\nrig next fast-forwards cleanly.\n- A stray write: %s\n- Machine-local config: carry it across the incoming change by hand.\n- Real work: save it elsewhere first.\n- An untracked file in the way: move it aside. git calls an ignored file in\n  the way untracked too, though git status does not list it.\n\n## git status --porcelain\n%s\n' \
            "$name" "$remote" "$path" "$refusal" "$restore_cmd" "$porcelain")
    else
        stall=diverged
        body=$(printf 'rigs/%s could not fast-forward to %s: its live checkout holds commits that\n%s does not.\nPath: %s\n\n## What git refused\n%s\n\nJudge and act. This bead closes on its own when the rig next fast-forwards\ncleanly. To reset the checkout by hand:\n1. Save real work elsewhere, since the reset drops each local commit.\n2. Restore each local change you judge a stray write:\n     %s\n3. Move aside each untracked file in the way of the reset, an ignored one\n   included, which git status does not list.\n4. Reset:\n     %s\nThe reset keeps a local change on a path it does not rewrite, such as\nmachine-local config. It refuses, rather than overwrites or deletes, a local\nchange or an untracked file still in its way, an ignored file included, so\nskipping step 2 or 3 costs a refusal, not content. A local commit does not\nstop it, so only step 1 keeps one. Carry machine-local config across by hand\nwhere the reset rewrites its path.\n\n## git status --porcelain\n%s\n\n## git log --oneline %s..HEAD\n%s\n' \
            "$name" "$remote" "$remote" "$path" "$refusal" "$restore_cmd" "$reset_cmd" \
            "$porcelain" "$remote" "$local_log")
    fi

    if ! bead=$(open_bead "$name"); then
        warn "could not read the reconcile bead of rigs/$name, which is blocked — skipping it until a pass that can read the store, so no second bead or gate is filed"
        continue
    fi
    filed=""
    if [ -n "$bead" ]; then
        gc bd --rig "$RECONCILE_RIG" update "$bead" --title "$title" --description "$body" >/dev/null 2>&1 || true
    else
        # The rig key rides the create. A bead filed without it is one
        # open_bead never finds, and the next pass files a second bead and gate.
        bead=$(gc bd --rig "$RECONCILE_RIG" create "$title" -t task -d "$body" \
            --metadata "$(jq -cn --arg rig "$name" '{reconcile_rig: $rig}')" --json 2>/dev/null \
            | jq -r '.id // empty' 2>/dev/null) || bead=""
        [ -n "$bead" ] || { warn "could not file a reconcile bead for rigs/$name — its stalled deploy is UNTRACKED and nobody was asked"; continue; }
        filed=1
    fi

    if [ "$stall" = config ] && [ -n "$filed" ]; then
        route_to_mechanik "$bead" "$name" && continue
        warn "could not route rigs/$name's held fast-forward to the mechanik, so it is put to a person on this pass"
    fi

    # Make someone hear about it. A failure here is reported, never swallowed —
    # a stall nobody is asked about is the exact silent rot this script
    # prevents.
    case "$stall" in
        config)
            # Which way the hold came to a person: the route this pass made did
            # not land, or an earlier pass routed the bead to the mechanik and
            # the hold still stands. A bead an earlier pass filed for another
            # stall carries no route.
            sent=""
            if [ -n "$filed" ]; then
                sent="It could not be routed to the mechanik, whose edit this is, so it comes to you on the pass that found it."$'\n'
            else
                routed=$(bead_field "$bead" '.metadata["gc.routed_to"]')
                [ -z "$routed" ] || sent="It was routed to $routed, and the hold still stands at this later pass."$'\n'
            fi
            msg=$(printf 'rigs/%s is held off %s: the config of the city does not load with the tree it brings, so its pack change is not live.\n%sgc config show --validate said: %s\nPath: %s\nSubject bead %s carries what gc said in full and the incoming commits, and clears when rigs/%s next fast-forwards cleanly.\nMake the config load with the incoming tree: take each city.toml entry that names an agent the incoming commits delete or rename out of the town repo, or revert the pack change.' \
                "$name" "$remote" "$sent" "$(printf '%s\n' "$held" | head -1)" "$path" "$bead" "$name") ;;
        parked)
            msg=$(printf 'rigs/%s is parked off its deploy branch %s — HEAD is on %s, so reconcile cannot advance it and its working tree serves an off-%s build to every directory-imported pack.\nPath: %s\nSubject bead %s carries the full git status and log, and clears when rigs/%s next fast-forwards cleanly.\nRestore it: save any local work elsewhere, then git -C %s checkout %s.' \
                "$name" "$default_branch" "${local_branch:-<detached HEAD>}" "$default_branch" "$path" "$bead" "$name" "$path" "$default_branch") ;;
        behind)
            msg=$(printf 'rigs/%s cannot fast-forward to %s, though it is only behind it, and its deploy is stalled.\nPath: %s\nSubject bead %s names what git refused and carries the full git status, and clears when rigs/%s next fast-forwards cleanly.\nRestore a stray write with %s, carry machine-local config across the incoming change by hand, save real work elsewhere first, and move aside an untracked file in the way.' \
                "$name" "$remote" "$path" "$bead" "$name" "$restore_cmd") ;;
        *)
            msg=$(printf 'rigs/%s cannot fast-forward to %s: its live checkout holds commits that %s does not, and its deploy is stalled.\nPath: %s\nSubject bead %s names what git refused and the steps to reset by hand, carries the full git status and divergence log, and clears when rigs/%s next fast-forwards cleanly.\nTo reset by hand: save real work elsewhere, restore each stray write, and move aside each untracked file in the way. Then run %s, which refuses rather than overwrites or deletes a local change or an untracked file still in its way, an ignored file included.' \
                "$name" "$remote" "$remote" "$path" "$bead" "$name" "$reset_cmd") ;;
    esac
    if ! gate_divergence "$bead" "reconcile-diverged-$name" "$msg"; then
        warn "rigs/$name stall could NOT be put to a person (human-gate.sh failed) — subject bead $bead"
    fi
done <<< "$rigs"

echo "reconcile-rig-checkouts: $advanced advanced, $blocked blocked"
