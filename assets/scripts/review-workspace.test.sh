#!/usr/bin/env bash
# Tests for review-workspace.sh against a real git repository and a synthetic
# workspace directory. Only `gc` is stubbed. The gc stub serves the city's rigs
# and each bead's status from a table, and logs every call it gets, the store
# each lookup was sent to included.
#
# Covers path and its id rails; add making a detached worktree at the commit,
# reusing it at the same commit, rebuilding it at another, re-creating one whose
# directory was deleted by hand, and refusing an oid that is not a commit and a
# workspace name that is a symlink; a run's repair part kept past the head with
# its commits and uncommitted files, and refused and kept when it is not at the
# head or past it; reap taking every worktree inside a closed review's
# workspace, a nested one included, with its registration, and a read-only
# subtree, while another worktree's stale registration is left in place, and a
# closed run's workspace with every part; and
# reap's gates — the workspace of a closed review goes, its bead looked up in
# the store its prefix names; a review that is not closed and a status that
# cannot be read hold at any age; a bead the ledger no longer has, a name with no
# bead, and a name with anything after the bead id age out on the idle horizon,
# measured by the newest entry inside, and one whose age cannot be read is held;
# a process standing in a workspace or holding a file in it holds it until it
# exits, and an lsof listing that reads nothing or fails holds everything; a
# symlink is unlinked and its target kept; --dry-run removes nothing; unreadable
# rigs reap nothing; and the pass reads no directory but the one it was given.
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-review-workspace-test.XXXXXX")"
TMP="$(cd "$TMP" && pwd -P)"
PIDS=()
cleanup() {
    for p in ${PIDS[@]+"${PIDS[@]}"}; do kill "$p" 2>/dev/null; done
    chmod -R u+w "$TMP" 2>/dev/null; rm -rf "$TMP"
}
trap cleanup EXIT
# shellcheck source=test-harness.sh
. "$HERE/test-harness.sh"   # assertions only; harness_init would stub out git
PASS=0; FAIL=0

SUT="$HERE/review-workspace.sh"
unset "${!GC_@}" "${!BEADS_@}" 2>/dev/null || true
# The user's git config can sign commits or add hooks; this repository is ours.
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
export REVIEW_WORKSPACE_DIR="$TMP/ws"
mkdir -p "$REVIEW_WORKSPACE_DIR"
WS="$REVIEW_WORKSPACE_DIR"

REPO="$TMP/repo"
git init -q "$REPO"
g() { git -C "$REPO" -c user.name=t -c user.email=t@example.com "$@"; }
echo one > "$REPO/f"; g add f; g commit -q -m one; C1="$(g rev-parse HEAD)"
echo two > "$REPO/f"; g commit -q -am two; C2="$(g rev-parse HEAD)"
is_registered() { grep -qxF "worktree $1" < <(git -C "$REPO" worktree list --porcelain); }
exists() { [ -e "$1" ] || [ -L "$1" ]; }
run() { bash "$SUT" "$@" 2>&1; }

# --- the gc stub ---------------------------------------------------------------
BIN="$TMP/bin"; mkdir -p "$BIN"
export STUB_STATUS="$TMP/status.tsv" STUB_GC_LOG="$TMP/gc.log" STUB_ROOT="$TMP" STUB_RIGS_FAIL=""
: > "$STUB_STATUS"; : > "$STUB_GC_LOG"
# A bd call that names a store by path is refused as gc refuses it
# (gc-bd.stub.sh).
export STUB_GC_BD="$HERE/gc-bd.stub.sh"
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$BIN/gc" <<'STUB'
printf '%s\n' "$*" >> "$STUB_GC_LOG"
[ "${1:-}" = bd ] && { "$STUB_GC_BD" refuse "${@:2}" || exit 1; }
case "$1 $2" in
    "rig list")
        [ -z "$STUB_RIGS_FAIL" ] || { echo "not in a city directory" >&2; exit 1; }
        printf '{"city_path":"%s","rigs":[{"name":"city","path":"%s","prefix":"hq","hq":true},{"name":"toolkit","path":"%s/rig-tk","prefix":"tk"},{"name":"rig-a","path":"%s/rig-ra","prefix":"ra"}]}\n' \
            "$STUB_ROOT" "$STUB_ROOT" "$STUB_ROOT" "$STUB_ROOT"
        exit 0 ;;
    "bd show")
        st="$(awk -F'\t' -v id="$3" '$1 == id { print $2 }' "$STUB_STATUS")"
        case "$st" in
            '') printf '{"error":"no issues found matching the provided IDs","schema_version":1}\n'; exit 1 ;;
            unreadable) echo "dial tcp: connection refused" >&2; exit 1 ;;
            *) printf '[{"id":"%s","status":"%s"}]\n' "$3" "$st"; exit 0 ;;
        esac ;;
esac
echo "stub gc: unexpected call: $*" >&2
exit 3
STUB
chmod +x "$BIN/gc"
export PATH="$BIN:$PATH"
status() { printf '%s\t%s\n' "$1" "$2" >> "$STUB_STATUS"; }

# Age every entry under <path> to <hours> old, the path itself included. GNU
# and BSD touch -d both read a UTC ISO-8601 stamp.
age() { # <path> <hours>
    local at
    at="$(jq -nr --argjson t "$(($(date +%s) - $2 * 3600))" '$t | todate')"
    find "$1" -depth -exec touch -h -d "$at" {} +
}

# --- path ----------------------------------------------------------------------
eq "$(bash "$SUT" path --review-bead tk-abc)" "$WS/gc-review-tk-abc" "path names the workspace for the bead"
for id in "../x" "a/b" ".hidden" "tk-a..b" ""; do
    bash "$SUT" path --review-bead "$id" >/dev/null 2>&1
    eq "$?" "2" "path refuses the id '$id'"
done
bash "$SUT" frobnicate >/dev/null 2>&1; eq "$?" "2" "an unknown subcommand is a usage error"

# --- add -----------------------------------------------------------------------
cd "$REPO" || exit 1
WT="$(bash "$SUT" add --review-bead tk-abc --oid "$C1" 2>/dev/null)"
eq "$?" "0" "add exits 0"
eq "$WT" "$WS/gc-review-tk-abc/wt" "add prints the worktree path inside the workspace"
eq "$(git -C "$WT" rev-parse HEAD)" "$C1" "the worktree is at the commit"
eq "$(git -C "$WT" symbolic-ref -q HEAD || echo detached)" "detached" "the worktree is detached"
if is_registered "$WT"; then ok "the worktree is registered in the repository"; else bad "the worktree is registered in the repository"; fi
eq "$(ls -ld "$WS/gc-review-tk-abc" | cut -c1-10)" "drwx------" "the workspace is private to its user"

touch "$WT/marker"
eq "$(bash "$SUT" add --review-bead tk-abc --oid "$C1" 2>/dev/null)" "$WT" "add at the same commit prints the same path"
if exists "$WT/marker"; then ok "add at the same commit reuses the worktree as it stands"; else bad "add at the same commit reuses the worktree as it stands"; fi

eq "$(bash "$SUT" add --review-bead tk-abc --oid "$C2" 2>/dev/null)" "$WT" "add at another commit keeps the path"
eq "$(git -C "$WT" rev-parse HEAD)" "$C2" "add at another commit rebuilds the worktree there"
if exists "$WT/marker"; then bad "the rebuilt worktree starts clean"; else ok "the rebuilt worktree starts clean"; fi

cd "$TMP" || exit 1
WT="$(bash "$SUT" add --review-bead tk-repo --oid "$C1" --repo "$REPO" 2>/dev/null)"
eq "$(git -C "$WT" rev-parse HEAD)" "$C1" "--repo names the repository from another directory"

# A full-length sha resolves without the object existing unless it is peeled,
# so this one checks that add asks for a commit rather than a name.
for oid in deadbeef 0123456789abcdef0123456789abcdef01234567; do
    bash "$SUT" add --review-bead tk-bad --oid "$oid" --repo "$REPO" >/dev/null 2>&1
    eq "$?" "1" "add refuses $oid, which is not a commit"
done
if exists "$WS/gc-review-tk-bad"; then bad "a refused add leaves no workspace"; else ok "a refused add leaves no workspace"; fi

mkdir -p "$TMP/elsewhere"
ln -s "$TMP/elsewhere" "$WS/gc-review-tk-link"
bash "$SUT" add --review-bead tk-link --oid "$C1" --repo "$REPO" >/dev/null 2>&1
eq "$?" "1" "add refuses a workspace name that is a symlink"
eq "$(ls -A "$TMP/elsewhere")" "" "and writes nothing through it"
rm -f "$WS/gc-review-tk-link"

# Parallel shells of one review run add at once; every one gets the worktree.
for n in 1 2 3 4 5 6; do
    (bash "$SUT" add --review-bead tk-race --oid "$C1" --repo "$REPO" > "$TMP/race.$n" 2>/dev/null; echo "$?" > "$TMP/race.$n.rc") &
done
wait
for n in 1 2 3 4 5 6; do
    eq "$(cat "$TMP/race.$n.rc")/$(cat "$TMP/race.$n")" "0/$WS/gc-review-tk-race/wt" "concurrent add $n succeeds with the one path"
done
eq "$(git -C "$REPO" worktree list --porcelain | grep -cxF "worktree $WS/gc-review-tk-race/wt")" "1" "concurrent adds register one worktree"

WT="$(bash "$SUT" add --review-bead tk-stale --oid "$C1" --repo "$REPO" 2>/dev/null)"
rm -rf "$WS/gc-review-tk-stale"
WT2="$(bash "$SUT" add --review-bead tk-stale --oid "$C1" --repo "$REPO" 2>/dev/null)"
eq "$?" "0" "add re-creates a worktree whose directory was deleted by hand"
eq "$(git -C "$WT2" rev-parse HEAD 2>/dev/null)" "$C1" "the re-created worktree is at the commit"

# --- teardown, through reap ----------------------------------------------------
# A closed review's workspace holds a worktree beside wt, one nested in wt and a
# read-only subtree, a Go module cache. The other workspaces here name beads the
# ledger does not have and are fresh, so the pass keeps them.
WT="$(bash "$SUT" add --review-bead tk-tear --oid "$C1" --repo "$REPO" 2>/dev/null)"; status tk-tear closed
g worktree add -q --detach "$WS/gc-review-tk-tear/base" "$C2"
g worktree add -q --detach "$WT/nested" "$C2"
mkdir -p "$WS/gc-review-tk-tear/gomod/pkg"; touch "$WS/gc-review-tk-tear/gomod/pkg/f"
chmod -R a-w "$WS/gc-review-tk-tear/gomod"
# Another worktree's directory deleted by hand: its registration, and the admin
# HEAD that may be the only ref to its commits, stay. No prune here touches it.
g worktree add -q --detach "$TMP/other" "$C1"; rm -rf "$TMP/other"
OUT="$(run reap)"
eq "$?" "0" "reap exits 0"
has "$OUT" "removed 1 workspaces" "and takes the closed review's workspace alone"
if exists "$WS/gc-review-tk-tear"; then bad "reap takes the whole workspace"; else ok "reap takes the whole workspace"; fi
for p in "$WT" "$WS/gc-review-tk-tear/base" "$WT/nested"; do
    if is_registered "$p"; then bad "reap deregisters ${p#"$WS"/}"; else ok "reap deregisters ${p#"$WS"/}"; fi
done
if is_registered "$TMP/other"; then ok "reap prunes nothing outside the workspace"; else bad "reap prunes nothing outside the workspace"; fi
g worktree prune

# --- a review run's workspace --------------------------------------------------
# A run's workspace is named for its root, and each step takes a part of it: a
# directory per lane, one for triage and one for the repair, each holding a
# detached worktree.
eq "$(bash "$SUT" path --root tk-run)" "$WS/gc-review-tk-run" "path names a run's workspace for its root"
LANE_A="$(bash "$SUT" add --root tk-run --lane correctness --oid "$C1" --repo "$REPO" 2>/dev/null)"
eq "$LANE_A" "$WS/gc-review-tk-run/lane-correctness/wt" "a lane's worktree is in its own part"
LANE_B="$(bash "$SUT" add --root tk-run --lane arch --oid "$C1" --repo "$REPO" 2>/dev/null)"
REPAIR="$(bash "$SUT" add --root tk-run --repair --oid "$C1" --repo "$REPO" 2>/dev/null)"
TRIAGE="$(bash "$SUT" add --root tk-run --triage --oid "$C1" --repo "$REPO" 2>/dev/null)"
eq "$REPAIR|$TRIAGE" "$WS/gc-review-tk-run/repair/wt|$WS/gc-review-tk-run/triage/wt" "the repair and triage take parts of their own"
for p in "$LANE_A" "$LANE_B" "$REPAIR" "$TRIAGE"; do
    eq "$(git -C "$p" rev-parse HEAD 2>/dev/null)/$(git -C "$p" symbolic-ref -q HEAD || echo detached)" "$C1/detached" \
        "${p#"$WS"/} is detached at the head"
done
touch "$WS/gc-review-tk-run/lane-correctness/capture.mp4"
eq "$(bash "$SUT" add --root tk-run --lane correctness --oid "$C2" --repo "$REPO" 2>/dev/null)" "$LANE_A" "a lane at a later head keeps its part's path"
eq "$(git -C "$LANE_A" rev-parse HEAD)" "$C2" "and its worktree moves to the new head"
eq "$(git -C "$LANE_B" rev-parse HEAD)" "$C1" "while another lane's worktree stays where it was"
if exists "$WS/gc-review-tk-run/lane-correctness/capture.mp4"; then ok "a file beside the worktree stays"; else bad "a file beside the worktree stays"; fi
# The repair's part is the run's one writing tree: a read again at the head the
# round judged keeps what the repair committed there and what it has not
# committed yet, and a tree that is not at the head or past it is refused and
# kept as it stands.
rg() { git -C "$REPAIR" -c user.name=t -c user.email=t@example.com "$@"; }
echo fix > "$REPAIR/f"; rg commit -q -am fix; FIXED="$(rg rev-parse HEAD)"
echo draft > "$REPAIR/scratch.txt"
GOT="$(bash "$SUT" add --root tk-run --repair --oid "$C1" --repo "$REPO" 2>"$TMP/err")"; RC=$?
eq "$RC|$GOT" "0|$REPAIR" "the repair's read again at the head keeps its part's worktree"
eq "$(git -C "$REPAIR" rev-parse HEAD)" "$FIXED" "with the repair's commit past the head"
if exists "$REPAIR/scratch.txt"; then ok "…and its uncommitted file"; else bad "…and its uncommitted file"; fi
has "$(cat "$TMP/err")" "1 commit(s) past $C1" "and it says how far past the head the tree is"
eq "$(bash "$SUT" add --root tk-run --repair --oid "$FIXED" --repo "$REPO" 2>/dev/null)" "$REPAIR" "a read at the commit the repair made keeps it too"
GOT="$(bash "$SUT" add --root tk-run --repair --oid "$C2" --repo "$REPO" 2>"$TMP/err")"; RC=$?
eq "$RC|$GOT" "3|" "a repair tree that is not at the head or past it is refused (exit 3), naming no worktree"
eq "$(git -C "$REPAIR" rev-parse HEAD)" "$FIXED" "and kept at its own commit"
if exists "$REPAIR/scratch.txt"; then ok "…with its uncommitted file"; else bad "…with its uncommitted file"; fi
has "$(cat "$TMP/err")" "which is not $C2 or past it" "and it says why"
for args in "add --root tk-run --oid $C1" "add --lane arch --oid $C1" "add --root tk-run --lane arch --repair --oid $C1" \
            "add --root tk-run --review-bead tk-abc --lane arch --oid $C1" "path --root tk-run --lane arch" \
            "add --root tk-run --lane ../x --oid $C1"; do
    # shellcheck disable=SC2086
    bash "$SUT" $args --repo "$REPO" >/dev/null 2>&1
    eq "$?" "2" "'$args' is a usage error"
done
status tk-run closed
OUT="$(run reap)"
if exists "$WS/gc-review-tk-run"; then bad "reap takes a closed run's workspace with every part"; else ok "reap takes a closed run's workspace with every part"; fi
for p in "$LANE_A" "$LANE_B" "$REPAIR" "$TRIAGE"; do
    if is_registered "$p"; then bad "reap deregisters ${p#"$WS"/}"; else ok "reap deregisters ${p#"$WS"/}"; fi
done

# --- reap ----------------------------------------------------------------------
export REVIEW_WORKSPACE_DIR="$TMP/ws-reap"
R="$REVIEW_WORKSPACE_DIR"; mkdir -p "$R"
cd "$REPO" || exit 1
mk() { # <name> <hours old> — a workspace directory with one file in it
    mkdir -p "$R/$1"; echo x > "$R/$1/log"; age "$R/$1" "$2"
}

WT_CLOSED="$(bash "$SUT" add --review-bead tk-closed --oid "$C1" 2>/dev/null)"; status tk-closed closed
mk gc-review-ra-done 1;          status ra-done closed
mk gc-review-hq-city 1;          status hq-city closed
# A name with anything after the bead id is not looked up: it ages out.
g worktree add -q --detach "$R/gc-review-tk-old.Ab12Cd" "$C1"; age "$R/gc-review-tk-old.Ab12Cd" 48
status tk-old closed
mk gc-review-tk-new.Zz99Yy 1;    status tk-new closed
mk gc-review-tk-open 100;        status tk-open open
mk gc-review-tk-prog 100;        status tk-prog in_progress
mk gc-review-tk-unread 100;      status tk-unread unreadable
mk gc-review-tk-gone 48
mk gc-review-tk-gonefresh 1
mk gc-review-probe.Xy12Ab 48
echo x > "$R/gc-review-db-status.out"; age "$R/gc-review-db-status.out" 48
mk gc-review-render 1
mk gc-review-mixed 100; touch "$R/gc-review-mixed/recent"
mk gc-review-tk-held 100;        status tk-held closed
mk gc-review-tk-fdheld 100;      status tk-fdheld closed
mkdir -p "$TMP/target"; echo keep > "$TMP/target/f"
ln -s "$TMP/target" "$R/gc-review-tk-symclosed"; status tk-symclosed closed
mk other-tenant 100

(cd "$R/gc-review-tk-held" && exec sleep 120) & PIDS+=("$!"); HELD_PID=$!
(exec 3< "$R/gc-review-tk-fdheld/log"; exec sleep 120) & PIDS+=("$!"); FD_PID=$!
# A backgrounded subshell forks first and only then changes directory or opens
# its file, so wait for lsof, the probe the reap reads, to show both.
lists() { # <pid> <path>
    lsof -w -n -P -F n -p "$1" 2>/dev/null | awk -v n="n$2" '$0 == n { f = 1 } END { exit f ? 0 : 1 }'
}
for _ in $(seq 50); do
    lists "$HELD_PID" "$R/gc-review-tk-held" && lists "$FD_PID" "$R/gc-review-tk-fdheld/log" && break
    sleep 0.1
done

: > "$STUB_GC_LOG"
OUT="$(run reap --dry-run)"
eq "$?" "0" "a dry run exits 0"
has "$OUT" "remove $R/gc-review-tk-closed (review tk-closed closed)" "the dry run names what it would remove, and why"
has "$OUT" "keep   $R/gc-review-tk-open (review tk-open not closed)" "and what it would keep, and why"
hasnt "$OUT" "/tmp/gc-review-" "a pass given REVIEW_WORKSPACE_DIR reads no other directory"
if exists "$WT_CLOSED"; then ok "a dry run removes nothing"; else bad "a dry run removes nothing"; fi

STUB_RIGS_FAIL=1 run reap > "$TMP/norigs.out"
eq "$?" "1" "unreadable rigs fail the pass"
has "$(cat "$TMP/norigs.out")" "reaping nothing" "and say so"
if exists "$WT_CLOSED"; then ok "unreadable rigs reap nothing"; else bad "unreadable rigs reap nothing"; fi

OUT="$(run reap)"
eq "$?" "0" "the pass exits 0"
gone_ok() { if exists "$R/$1"; then bad "$2"; else ok "$2"; fi; }
kept_ok() { if exists "$R/$1"; then ok "$2"; else bad "$2"; fi; }
gone_ok gc-review-tk-closed          "the workspace of a closed review goes"
if is_registered "$WT_CLOSED"; then bad "and its worktree registration with it"; else ok "and its worktree registration with it"; fi
gone_ok gc-review-ra-done            "a closed review in another rig's store goes"
has "$(cat "$STUB_GC_LOG")" "bd show ra-done --rig=rig-a --json" "a bead is looked up in the store its prefix names, by its rig's name"
has "$(cat "$STUB_GC_LOG")" "bd show hq-city --city=$TMP --json" "the city's own prefix reads the city store, by the city's folder"
gone_ok gc-review-hq-city            "a closed review in the city store goes"
gone_ok gc-review-tk-old.Ab12Cd      "a suffixed name idle past the horizon goes"
if is_registered "$R/gc-review-tk-old.Ab12Cd"; then bad "and its worktree registration with it"; else ok "and its worktree registration with it"; fi
kept_ok gc-review-tk-new.Zz99Yy      "a suffixed name inside the horizon is kept, its bead unread"
hasnt "$(cat "$STUB_GC_LOG")" "bd show tk-new" "a suffixed name is never looked up"
kept_ok gc-review-tk-open            "an open review holds its workspace at any age"
kept_ok gc-review-tk-prog            "an in-progress review holds its workspace at any age"
kept_ok gc-review-tk-unread          "an unreadable status holds the workspace"
gone_ok gc-review-tk-gone            "a bead the ledger no longer has ages out past the horizon"
kept_ok gc-review-tk-gonefresh       "and is kept inside it"
gone_ok gc-review-probe.Xy12Ab       "a name with no bead ages out past the horizon"
gone_ok gc-review-db-status.out      "a loose file with no bead ages out too"
kept_ok gc-review-render             "a name with no bead is kept inside the horizon"
kept_ok gc-review-mixed              "the newest entry sets the age, so one recent file keeps the workspace"
kept_ok gc-review-tk-held            "a process standing in a closed review's workspace holds it"
kept_ok gc-review-tk-fdheld          "a process holding a file open in it holds it"
gone_ok gc-review-tk-symclosed       "a symlink named for a closed review is unlinked"
eq "$(cat "$TMP/target/f" 2>/dev/null)" "keep" "and its target is untouched"
kept_ok other-tenant                 "an entry not named gc-review-* is never read"
has "$OUT" "removed 8 workspaces" "the summary counts the removals"
has "$OUT" "4 of closed reviews, 4 idle" "split by the gate that took them"
has "$OUT" "kept 2 of reviews not closed, 2 in use, 1 unreadable, 4 active" "and the keeps by the gate that held them"

kill "$HELD_PID" "$FD_PID" 2>/dev/null; wait "$HELD_PID" "$FD_PID" 2>/dev/null

# An lsof that lists nothing at all, or that fails after listing part of the
# host, cannot prove a workspace unheld.
NOLSOF="$TMP/nolsof-bin"; mkdir -p "$NOLSOF"
printf '#!/usr/bin/env bash\nexit 0\n' > "$NOLSOF/lsof"
FAILLSOF="$TMP/faillsof-bin"; mkdir -p "$FAILLSOF"
printf '#!/usr/bin/env bash\nprintf "p1\\nfcwd\\nn/\\n"\nexit 1\n' > "$FAILLSOF/lsof"
chmod +x "$NOLSOF/lsof" "$FAILLSOF/lsof"
OUT="$(PATH="$NOLSOF:$PATH" run reap)"
kept_ok gc-review-tk-held            "an lsof that lists nothing holds every workspace"
has "$OUT" "2 in use" "and counts them as in use"
OUT="$(PATH="$FAILLSOF:$PATH" run reap)"
kept_ok gc-review-tk-held            "an lsof that fails holds every workspace, whatever it listed first"
has "$OUT" "2 in use" "and counts them as in use"

OUT="$(run reap)"
gone_ok gc-review-tk-held            "once the process exits, the next pass takes the workspace"
gone_ok gc-review-tk-fdheld          "and the one whose file it held"
has "$OUT" "removed 2 workspaces" "the next pass counts them"

# An age that cannot be read is not idle. stat answers every read but the mtime,
# so the ledger and ownership gates still run, and a closed review's workspace
# is taken in the same pass.
mk gc-review-tk-ageless 48
mk gc-review-tk-closed2 1;       status tk-closed2 closed
NOMTIME="$TMP/nomtime-bin"; mkdir -p "$NOMTIME"
printf '#!/usr/bin/env bash\ncase " $* " in *" %%Y "* | *" %%m "*) exit 1 ;; esac\nexec %s "$@"\n' "$(command -v stat)" > "$NOMTIME/stat"
chmod +x "$NOMTIME/stat"
OUT="$(PATH="$NOMTIME:$PATH" run reap --dry-run)"
has "$OUT" "keep   $R/gc-review-tk-ageless (age unreadable)" "the dry run names an unreadable age as the reason to keep"
OUT="$(PATH="$NOMTIME:$PATH" run reap)"
kept_ok gc-review-tk-ageless         "an entry whose age cannot be read is held past the horizon"
gone_ok gc-review-tk-closed2         "while a closed review's workspace is taken in the same pass"
OUT="$(run reap)"
gone_ok gc-review-tk-ageless         "once its age reads, the entry ages out"

# An entry last changed at the epoch has an age, the oldest one there is.
mk gc-review-tk-epoch 1
find "$R/gc-review-tk-epoch" -depth -exec touch -h -d 1970-01-01T00:00:00Z {} +
OUT="$(run reap)"
gone_ok gc-review-tk-epoch           "an entry last changed at the epoch ages out"

REVIEW_WORKSPACE_IDLE_AFTER=abc bash "$SUT" reap >/dev/null 2>&1
eq "$?" "2" "a horizon that is not a whole number is a usage error"
REVIEW_WORKSPACE_IDLE_AFTER=0 bash "$SUT" reap >/dev/null 2>&1
eq "$?" "2" "a zero horizon is a usage error"

echo
echo "review-workspace.test.sh: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
