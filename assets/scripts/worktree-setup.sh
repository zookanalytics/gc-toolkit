#!/bin/sh
# worktree-setup.sh — provision an agent's home, the git worktree its sessions
# start in.
#
# Usage: worktree-setup.sh <rig-root> <target-dir> <agent-name> [--sync]
#
# Ensures <target-dir> is a git worktree of the rig repo, on a per-target
# branch cut from the remote default-branch tip, with the bead redirect and
# local excludes an agent needs (provision_worktree). Called from agent
# pre_start (agents/*/agent.toml) before the session exists, so the agent
# starts IN the worktree. An existing worktree is never re-created: it gets
# whatever provisioning it lacks, and --sync fast-forwards it to the
# default-branch tip at every start, or fails the start and reports what in
# the home stopped it (sync_worktree).
#
# docs/warrants.md, "Agent home provisioning", says why a home is not a
# `gc worktree` tree.

set -eu

RIG_ROOT="${1:?usage: worktree-setup.sh <rig-root> <target-dir> <agent-name> [--sync]}"
WT="${2:?missing target-dir}"
AGENT="${3:?missing agent-name}"
SYNC="${4:-}"
FINDING="${GC_PATROL_FINDING_TOOL:-$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)/patrol-finding.sh}"

# What gc and the pack write into a home or the rig checkout, one gitignore
# pattern per line, each naming its writer's own files. A rig keeps commands,
# skills, agents and prompts of its own under a provider's directory, so no
# line names a whole one. The lines are the bead redirect and bd's files beside
# it, the per-bead worktrees at a home's root, the Claude settings gc merges
# the pack's overlays into, each hook those overlays stage, the Codex hooks gc
# installs, the city settings session start stages under .gc/, bd's workspace
# gate, and the marker the worker-dir prune leaves in a home it keeps. The
# skill links gc records join them (gc_writes). provision_worktree hides each
# from git status, and sync_worktree counts none of them as an edit.
# worktree-setup.test.sh holds the list to the files under overlays/.
GC_WRITES='.beads/redirect
.beads/hooks/
.beads/formulas/
/worktrees/
.claude/settings.json
.claude/hooks/converse-compact.md
.claude/hooks/cycle-recycle.sh
.claude/hooks/work-context.sh
.codex/hooks.json
.gc/
.beads.gate.lock
.worktree-stale'

# The directories gc links skills into, one for each provider that reads them,
# Gas City's vendorSinks. Each holds the ownership manifest naming gc's links
# there, in a home and in the rig checkout.
SKILL_SINKS='.claude/skills .agents/skills .gemini/skills .opencode/skills .mimocode/skills'

# The provider settings files gc merges its hooks into, Gas City's
# mergeablePaths. In a rig that tracks one of them, gc's merge is a tracked
# change in every home, so sync_worktree does not count it as an edit.
GC_MERGED='.agents/hooks.json
.claude/settings.json
.gemini/settings.json
.codex/hooks.json
.cursor/hooks.json
.github/hooks/gascity.json'

# What an agent needs in its worktree beyond the checkout: the bead redirect,
# submodule config, and the runtime excludes. Every write is skipped when it is
# already in place, so this runs after a fresh add and on every later run. A
# worktree an earlier run left half-built is completed by the next one: git
# keeps the worktree when a checkout hook fails the add, and a run killed
# between the add and these writes leaves the same state. Only a linked
# worktree (.git is a file) is provisioned. A main checkout's .beads is the
# rig's own store, not a pointer to one, so it never gets a redirect.
provision_worktree() {
    [ -f "$WT/.git" ] || return 0

    # Bead redirect for filesystem beads. A non-empty one is kept, so a
    # deliberate redirect survives.
    mkdir -p "$WT/.beads"
    if [ ! -s "$WT/.beads/redirect" ]; then
        echo "$RIG_ROOT/.beads" > "$WT/.beads/redirect"
    fi

    git -C "$WT" submodule init 2>/dev/null || true

    # Runtime ignores live in git metadata (--git-path resolves the exclude file
    # for linked-worktree layouts), never in the tracked .gitignore. git shares
    # that file among all of a repo's worktrees, the rig checkout included, so
    # these rules hide gc's writes there too. A worktree whose git metadata git
    # cannot find has no exclude file to write, and git cannot stage anything
    # from it either.
    EXCLUDE=$(git -C "$WT" rev-parse --git-path info/exclude) || return 0
    case "$EXCLUDE" in
        /*) ;;
        *) EXCLUDE="$WT/$EXCLUDE" ;;
    esac
    mkdir -p "$(dirname "$EXCLUDE")"
    touch "$EXCLUDE"

    # Gas City's block runs from MARKER to END_MARKER, or to the end of the
    # file when no end marker follows. Each run leaves it holding GC_WRITES and
    # the skill links: every link the block already names, since another
    # home's manifest can still name a link this home no longer has, and every
    # one this run reads. So a line GC_WRITES drops leaves the block at the
    # next run. What a person keeps before or after the block stays. The file
    # is replaced whole, and only when it changes. Of two runs at once, the one
    # that replaces it last drops the links only the other read, until that
    # home's next start reads them again. A home's sync reads its own
    # manifests, not this file.
    MARKER="# Gas City worktree infrastructure (local excludes)"
    END_MARKER="# End of Gas City worktree infrastructure"
    LINKS=$(exclude_part links)
    NEW=$(mktemp "$EXCLUDE.XXXXXX")
    {
        exclude_part before
        printf '%s\n' "$MARKER" "$GC_WRITES"
        { printf '%s\n' "$LINKS"; skill_links "$WT"; skill_links "$RIG_ROOT"; } | sed '/^$/d' | LC_ALL=C sort -u
        printf '%s\n' "$END_MARKER"
        exclude_part after
    } > "$NEW"
    if cmp -s "$NEW" "$EXCLUDE"; then
        rm -f "$NEW"
    else
        chmod 644 "$NEW"
        mv -f "$NEW" "$EXCLUDE"
    fi
}

# exclude_part <before|links|after> — one part of the exclude file: the lines
# before Gas City's block, the skill links the block names, or the lines after
# the block. A link is a sink in SKILL_SINKS, a slash and a name skill_links
# would write.
exclude_part() {
    awk -v part="$1" -v start="$MARKER" -v end="$END_MARKER" -v sinks="$SKILL_SINKS" '
        BEGIN { n = split(sinks, sink, " ") }
        at == 0 && $0 == start { at = 1; next }
        at == 1 && $0 == end { at = 2; next }
        at == 0 && part == "before" { print }
        at == 2 && part == "after" { print }
        at == 1 && part == "links" {
            for (i = 1; i <= n; i++) {
                p = sink[i] "/"
                name = substr($0, length(p) + 1)
                if (index($0, p) == 1 && name ~ /^[A-Za-z0-9._-]+$/ && name != "." && name != "..") print
            }
        }' "$EXCLUDE"
}

# gc_writes — GC_WRITES, then the skill links and manifests skill_links reads
# in this worktree and in the rig checkout, one pattern per line.
gc_writes() {
    printf '%s\n' "$GC_WRITES"
    skill_links "$WT"
    skill_links "$RIG_ROOT"
}

# skill_links <checkout> — gc links each skill into the sinks of the providers
# that read it, one symlink per skill, and records each link's name in the
# ownership manifest it keeps in that sink. A person can keep files, links and
# skills of their own in a sink, so only the names a manifest records are gc's,
# each by its exact path, and the manifest is gc's too. A link gc adds later
# counts once a run reads it. git reads each line as a pattern, so a name is
# taken only when it is letters, digits, dots, dashes and underscores, which
# git matches literally. The match is anchored with \A and \z, because jq's $
# also matches before a final newline, and a name ending in one would reach git
# as another name. Any other name stays visible rather than risk a pattern that
# hides a person's file. A manifest jq cannot read, or no jq, gives no link.
skill_links() {
    for SINK in $SKILL_SINKS; do
        MANIFEST="$1/$SINK/.gc-skill-ownership.json"
        [ -f "$MANIFEST" ] || continue
        printf '%s\n' "$SINK/.gc-skill-ownership.json"
        NAMES=$(jq -r '.targets | keys[] | select(test("\\A[A-Za-z0-9._-]+\\z") and . != "." and . != "..")' \
            "$MANIFEST" 2>/dev/null) || continue
        [ -z "$NAMES" ] || printf '%s\n' "$NAMES" | sed "s#^#$SINK/#"
    done
}

# --sync brings a home to the remote default branch's tip at every start. A
# home is gc's, so what a session leaves in it is a sign of a bug: a session
# that moved the home, committed in it or edited it. The sync then saves,
# discards and forces nothing. It reports what it found through
# patrol-finding.sh, one report per home, and exits non-zero, so the session
# does not start. The next start that finds the home clean records that the
# report has cleared.
#
# A home on its own branch fast-forwards to the tip. A detached home whose HEAD
# the tip contains moves there too, back onto its own branch when that branch
# fast-forwards to the tip, and otherwise detached at the tip. A home whose HEAD
# is a tip the default branch had before a rewrite, such as a fork's rebase,
# holds nothing origin did not have, so it moves to the new tip as a detached
# home does, its own branch left on the old history. Anything else fails the
# start: a commit the tip lacks, a branch not the home's own, a rebase, merge
# or other operation stopped partway, a change to a tracked file other than
# gc's merge into a provider settings file, an untracked file gc did not write,
# and a fast-forward git refuses. A failed fetch leaves the last tip fetched.
# Only a linked worktree syncs, since a main checkout is the rig's own, and a
# repository with no origin is left alone.
sync_worktree() {
    [ "$SYNC" = "--sync" ] || return 0
    [ -f "$WT/.git" ] || return 0
    if ! git -C "$WT" remote get-url origin >/dev/null 2>&1; then
        return 0
    fi

    git -C "$WT" fetch origin 2>/dev/null || true

    BRANCH=$(branch_name)
    FOUND=""; FIX=""; DETAIL=""
    if ! DEFAULT_REF=$(git -C "$WT" symbolic-ref -q refs/remotes/origin/HEAD) \
        || ! git -C "$WT" rev-parse -q --verify "$DEFAULT_REF^{commit}" >/dev/null; then
        found "an origin/HEAD that names no commit, so no default branch to move to" \
            "set it with git -C '$WT' remote set-head origin --auto"
        report
    fi
    TIP=${DEFAULT_REF#refs/remotes/}
    check_operation
    check_head
    check_changes
    [ -z "$FOUND" ] || report

    if ! ERR=$(fast_forward 2>&1); then
        if [ -n "$CURRENT" ]; then MOVE="merge --ff-only origin/HEAD"; else MOVE="checkout --detach origin/HEAD"; fi
        found "a fast-forward to $TIP that git refused" \
            "clear what git names below, then make the move by hand with git -C '$WT' $MOVE, since a file gc writes comes back before the next start's sync"
        DETAIL=$ERR
        report
    fi
    "$FINDING" --key "$(report_key)" --scope home-sync --cleared \
        --message "$WT started clean at $TIP" >/dev/null 2>&1 || true
}

# found <what> <how to clear it> — records one thing that keeps the home from
# starting.
found() {
    FOUND="${FOUND:+$FOUND; }$1"
    FIX="${FIX:+$FIX; }$2"
}

# check_operation — a rebase, git am, merge, cherry-pick, revert or bisect that
# a session left stopped partway.
check_operation() {
    OPS=""
    for STATE in rebase-merge rebase-apply MERGE_HEAD CHERRY_PICK_HEAD REVERT_HEAD sequencer BISECT_LOG; do
        F=$(git -C "$WT" rev-parse --path-format=absolute --git-path "$STATE") || continue
        [ ! -e "$F" ] || OPS="${OPS:+$OPS, }$STATE"
    done
    [ -z "$OPS" ] || found "a git operation stopped partway ($OPS)" \
        "finish or abort it, as git -C '$WT' status says"
}

# check_head — a HEAD the tip does not contain, or a branch not the home's own.
# A HEAD the tip does not contain is no finding when it is itself a tip the
# default branch had before a rewrite. git's merge-base --fork-point answers
# that from the reflog of the default branch's remote-tracking ref, which
# records each tip a fetch or push gave it, until git expires the entries the
# new tip no longer reaches (gc.reflogExpireUnreachable, 30 days by default).
# Such a home's own branch cannot fast-forward to the new tip, so the home moves
# as a detached home does.
check_head() {
    CURRENT=$(git -C "$WT" symbolic-ref -q --short HEAD) || CURRENT=""
    if ! git -C "$WT" rev-parse -q --verify 'HEAD^{commit}' >/dev/null; then
        found "a HEAD that names no commit" \
            "check out the tip with git -C '$WT' checkout --detach origin/HEAD"
        return 0
    fi
    if [ -n "$CURRENT" ] && [ "$CURRENT" != "$BRANCH" ]; then
        found "branch $CURRENT checked out, not its own $BRANCH" \
            "switch it back with git -C '$WT' switch $BRANCH"
    fi
    if git -C "$WT" merge-base --is-ancestor HEAD "$DEFAULT_REF" 2>/dev/null; then
        return 0
    fi
    if [ "$(git -C "$WT" merge-base --fork-point "$DEFAULT_REF" HEAD 2>/dev/null)" = "$(git -C "$WT" rev-parse HEAD)" ]; then
        CURRENT=""
        return 0
    fi
    AHEAD=$(git -C "$WT" rev-list --count HEAD --not "$DEFAULT_REF" 2>/dev/null) || AHEAD="?"
    found "commits $TIP lacks on its HEAD ($AHEAD, newest $(git -C "$WT" rev-parse --short HEAD))" \
        "keep what they hold elsewhere, then move it with git -C '$WT' checkout --detach origin/HEAD"
}

# check_changes — a change to a tracked file other than gc's merge into a
# provider settings file, and an untracked file gc did not write. Each pattern
# gc writes reaches git as a command-line exclude, which outranks a .gitignore
# that re-includes one of those paths.
check_changes() {
    set --
    while IFS= read -r P; do
        [ -z "$P" ] || set -- "$@" ":(exclude)$P"
    done <<EOF
$GC_MERGED
EOF
    TRACKED=$(git -C "$WT" status --porcelain --untracked-files=no --no-renames -- . "$@") || {
        TRACKED=""
        found "git status failing in it" "repair it until git -C '$WT' status runs"
    }
    set --
    while IFS= read -r P; do
        [ -z "$P" ] || set -- "$@" "--exclude=$P"
    done <<EOF
$(gc_writes)
EOF
    UNTRACKED=$(git -C "$WT" ls-files --others --exclude-standard --directory --no-empty-directory "$@") || {
        UNTRACKED=""
        found "git failing to list its untracked files" "repair it until git -C '$WT' status runs"
    }
    [ -z "$TRACKED" ] || found "changes to files git tracks ($(listing "$(printf '%s\n' "$TRACKED" | cut -c4-)"))" \
        "keep what matters elsewhere and discard the changes with git -C '$WT' reset --hard"
    [ -z "$UNTRACKED" ] || found "files git does not track ($(listing "$UNTRACKED"))" \
        "move or remove the untracked files"
}

# listing <lines> — the first five lines, joined by commas, and how many more.
listing() {
    printf '%s\n' "$1" | awk 'NR <= 5 { out = out (NR > 1 ? ", " : "") $0 }
        END { if (NR > 5) out = out ", and " (NR - 5) " more"; print out }'
}

# fast_forward — moves the home to the tip, as the checks leave it. A home on
# its own branch whose HEAD the tip contains, the only kind of home the checks
# leave CURRENT set for, fast-forwards that branch. Any other home moves by a
# checkout, and is done once its HEAD is the tip, since a post-checkout hook's
# exit status becomes the checkout's after the checkout has moved the home.
fast_forward() {
    if [ -n "$CURRENT" ]; then
        git -C "$WT" merge -q --ff-only "$DEFAULT_REF"
        return
    fi
    if ! git -C "$WT" show-ref --verify --quiet "refs/heads/$BRANCH" \
        || git -C "$WT" merge-base --is-ancestor "refs/heads/$BRANCH" "$DEFAULT_REF" 2>/dev/null; then
        GIT_LFS_SKIP_SMUDGE=1 git -C "$WT" checkout -q --track -B "$BRANCH" "$DEFAULT_REF" || true
    fi
    at_tip || GIT_LFS_SKIP_SMUDGE=1 git -C "$WT" checkout -q --detach "$DEFAULT_REF" || at_tip
}

at_tip() {
    [ "$(git -C "$WT" rev-parse HEAD)" = "$(git -C "$WT" rev-parse "$DEFAULT_REF^{commit}")" ]
}

# report — files what keeps this home from starting, one report per home, and
# ends the run non-zero, so the session does not start. A report that does not
# land still fails the start, and gc keeps the run's output in its error.
report() {
    MESSAGE="$WT did not start, because its sync found $FOUND. To clear it, $FIX. The next start that finds it clean clears this report."
    [ -z "$DETAIL" ] || MESSAGE="$MESSAGE

$DETAIL"
    "$FINDING" --key "$(report_key)" --scope home-sync --priority 1 \
        --title "Agent home $AGENT did not start: ${FOUND%%; *}" --message "$MESSAGE" >&2 \
        || printf 'worktree-setup: the report on %s did not land\n' "$WT" >&2
    printf 'worktree-setup: %s\n' "$MESSAGE" >&2
    exit 1
}

# report_key — the home's report key, from its per-target branch, which names
# the agent and carries a hash of the home's path.
report_key() {
    printf 'home-sync.%s' "$(printf '%s' "$BRANCH" | tr -c 'A-Za-z0-9._-' '-')"
}

branch_name() {
    # Namespace by target path so multiple cities/rigs can share one repo
    # without colliding on global refs.
    HASH=$(printf '%s' "$WT" | git -C "$RIG_ROOT" hash-object --stdin | cut -c1-12)
    printf 'gc-%s-%s' "$AGENT" "$HASH"
}

mkdir -p "$(dirname "$WT")"

# The stage dir beside the home holds what the home held while git adds the
# worktree, each move in a numbered set of its own, and SETS counts the sets.
STAGE=""
SETS=0

merge_stage_entry() (
    SRC="$1"
    DST="$2"

    if [ -d "$SRC" ]; then
        # A staged directory loses to an existing non-directory at the same
        # path: the existing file wins, so drop the whole losing source subtree.
        # Recursing would mkdir over the file, which fails and ends the run.
        if [ -e "$DST" ] && [ ! -d "$DST" ]; then
            rm -rf "$SRC"
            exit 0
        fi
        mkdir -p "$DST"
        for ENTRY in "$SRC"/.[!.]* "$SRC"/..?* "$SRC"/*; do
            [ -e "$ENTRY" ] || continue
            merge_stage_entry "$ENTRY" "$DST/$(basename "$ENTRY")"
        done
        rmdir "$SRC" 2>/dev/null || true
        exit 0
    fi

    # Existing destination wins; drop the losing source. Leaving it would keep
    # the stage dir non-empty, so the rmdir in restore_stage would leave it behind.
    if [ -e "$DST" ]; then
        rm -f "$SRC"
        exit 0
    fi
    mv "$SRC" "$DST"
)

# restore_stage — merges every set back into the home, the newest first, and
# removes the stage dir once it is empty. What the home already holds wins over
# every set, so a file the checkout brought stays, and a newer set wins over an
# older one, because a later rewrite is gc's current content.
restore_stage() {
    [ -n "$STAGE" ] || return 0
    mkdir -p "$WT"
    while [ "$SETS" -gt 0 ]; do
        for ENTRY in "$STAGE/$SETS"/.[!.]* "$STAGE/$SETS"/..?* "$STAGE/$SETS"/*; do
            [ -e "$ENTRY" ] || continue
            merge_stage_entry "$ENTRY" "$WT/$(basename "$ENTRY")"
        done
        rmdir "$STAGE/$SETS" 2>/dev/null || true
        SETS=$((SETS - 1))
    done
    rmdir "$STAGE" 2>/dev/null || true
    STAGE=""
}

# stage_home — moves what the home holds into a new set and removes the emptied
# home, because git adds a worktree only where nothing is. Once anything is
# staged, the run's exit restores it, and a signal ends the run, so the grace gc
# gives a stopped pre_start goes to the restore and not to another attempt.
stage_home() {
    if [ -d "$WT" ] && [ -n "$(find "$WT" -mindepth 1 -maxdepth 1 | head -n 1)" ]; then
        if [ -z "$STAGE" ]; then
            STAGE=$(mktemp -d "$(dirname "$WT")/.gascity-worktree-stage.XXXXXX")
            trap 'restore_stage' EXIT
            trap 'exit 129' HUP; trap 'exit 130' INT; trap 'exit 143' TERM
        fi
        SETS=$((SETS + 1))
        mkdir "$STAGE/$SETS"
        find "$WT" -mindepth 1 -maxdepth 1 -exec mv {} "$STAGE/$SETS"/ \;
    fi
    rmdir "$WT" 2>/dev/null || true
}

# home_came_back — whether, after a failed add, the home is a directory again
# with no .git, as a writer that re-creates it leaves it. An add that fails
# after git has made the worktree leaves its .git, and is not tried again.
home_came_back() {
    [ -d "$WT" ] && [ ! -e "$WT/.git" ]
}

# add_worktree — adds the home on its per-target branch. A new branch is cut
# at the default tip. An existing branch, such as the one a home Gas City
# pruned leaves behind, is cut there again unless it holds a commit that
# neither the tip nor another local branch or tag holds, since a rewrite of the
# default branch can leave it on history the tip no longer has. Other remote
# branches do not count, so a branch holding a commit a session pushed is added
# as it stands, and the sync reports it. When the test fails, or there is no
# default tip, an existing branch is added as it stands too. The re-cut keeps
# the branch's upstream rather than writing it again. An upstream lives in the
# config every worktree of the rig shares, and git fails a write to that
# config, and the add that makes it, while another write holds the config's
# lock. A failed add can leave the branch it made, so every attempt checks for
# it again.
add_worktree() {
    if git -C "$RIG_ROOT" show-ref --verify --quiet "refs/heads/$BRANCH"; then
        if [ -n "$DEFAULT_REF" ] \
            && UNIQUE=$(git -C "$RIG_ROOT" rev-list -n1 "refs/heads/$BRANCH" --not "$DEFAULT_REF" \
                --exclude="$BRANCH" --branches --tags 2>/dev/null) \
            && [ -z "$UNIQUE" ]; then
            GIT_LFS_SKIP_SMUDGE=1 git -C "$RIG_ROOT" worktree add "$WT" --no-track -B "$BRANCH" "$DEFAULT_REF"
        else
            GIT_LFS_SKIP_SMUDGE=1 git -C "$RIG_ROOT" worktree add "$WT" "$BRANCH"
        fi
        return
    fi
    # argv, not a command string, so paths with whitespace survive.
    set -- worktree add "$WT" -b "$BRANCH"
    if [ -n "$DEFAULT_REF" ]; then
        set -- "$@" "$DEFAULT_REF"
    fi
    GIT_LFS_SKIP_SMUDGE=1 git -C "$RIG_ROOT" "$@"
}

# Idempotent: an existing worktree is provisioned and synced, never re-created.
if [ -d "$WT/.git" ] || [ -f "$WT/.git" ]; then
    provision_worktree
    sync_worktree
    exit 0
fi

# What can wait on the network or a busy host runs while the home still holds
# its files, so nothing between the home's emptying and the add waits on it.
git -C "$RIG_ROOT" worktree prune >/dev/null 2>&1 || true

BRANCH=$(branch_name)

# Cut the worktree branch from the refreshed remote default-branch tip, never
# from a stale local default branch — feature branches cut from a lagging tip
# carry already-merged commits the refinery rebase rejects.
DEFAULT_REF=$(git -C "$RIG_ROOT" symbolic-ref refs/remotes/origin/HEAD 2>/dev/null || true)
if [ -n "$DEFAULT_REF" ]; then
    DEFAULT_BRANCH=${DEFAULT_REF#refs/remotes/origin/}
    git -C "$RIG_ROOT" fetch origin "$DEFAULT_BRANCH" >/dev/null 2>&1 || true
fi

# A home that is not yet a worktree holds what gc staged for the start. Its
# contents move aside, git adds the worktree, and they merge back. gc writes
# into the home each time it builds the city's desired state, so a build can
# re-create the home before the add, and git then refuses it. What the build
# wrote moves aside as another set, and the add runs again after a pause
# longer than a build's writes take, up to ADD_ATTEMPTS adds in all.
ADD_ATTEMPTS=3
ATTEMPT=1
stage_home
until add_worktree; do
    if [ "$ATTEMPT" -ge "$ADD_ATTEMPTS" ] || ! home_came_back; then
        echo "worktree-setup: failed to create worktree at $WT from $RIG_ROOT (branch $BRANCH)" >&2
        restore_stage
        exit 1
    fi
    ATTEMPT=$((ATTEMPT + 1))
    printf 'worktree-setup: %s was written to again before the add, so what it holds is staged as well and the add runs again (attempt %s of %s)\n' \
        "$WT" "$ATTEMPT" "$ADD_ATTEMPTS" >&2
    sleep 1
    stage_home
done

restore_stage
trap - EXIT HUP INT TERM

provision_worktree
sync_worktree

exit 0
