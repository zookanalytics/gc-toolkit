#!/usr/bin/env bash
# Hermetic tests for the helm build/start split and the
# build-scratch bounding that came before it.
#
# THE SPLIT. gc-helm-svc.sh used to build the binary and then exec it. The
# supervisor allows a proxy_process 5s to answer its health probe
# (proxyProcessReadyTimeout), and a build of helm-svc that linked Dolt took
# ~12.5s warm and 2m29s cold. So the build never finished inside the window,
# waitReady's stopProcessGroup() killed it along with the start, and the next
# start began again — 2,677 abandoned .helm-svc.build.* staging files in three days, and a
# restart that could only report "did not become ready before timeout".
#
# Building now lives in gc-build.sh (component helm), out of band, driven by the
# helm-build order. gc-helm-svc.sh execs and nothing else. These tests pin BOTH halves:
# that the launcher cannot build, and that the builder still does everything the
# launcher used to do correctly.
#
# THE SCRATCH BOUNDING (inherited). The build pointed TMPDIR/GOTMPDIR
# at a shared /var/tmp/gotmp that nothing ever emptied; one post-reboot rebuild
# storm stranded 222 dirs (33G) and filled the root fs. Each invocation now
# builds in $GOTMP/run.<pid> and deletes it on every exit path, and sweeps both
# run dirs whose pid is gone and day-old un-owned scratch.
#
# These run the REAL scripts — copied into a throwaway rig tree, because they
# derive the repository root from their own path — with a stub toolchain on
# GC_GO_BIN, a stub gc on GC_HELM_GC_BIN, and GC_HELM_GOTMP pointed at scratch
# under $TMPDIR. No live city, no network,
# no real /var/tmp/gotmp. Covered:
#
#   launcher (gc-helm-svc.sh)
#   (EXEC)        an existing binary is exec'd, with its arguments
#   (NOBIN)       no binary -> exit 1 naming the out-of-band builder
#   (NOBUILD)     the launcher NEVER invokes a toolchain, even with sources
#                 newer than the binary — the whole point of the split
#   (NOSTALE)     a stale binary is still exec'd; staleness is not its business
#
#   builder (gc-build.sh helm)
#   (BUILD)       builds and publishes when the binary is missing
#   (REBUILD)     rebuilds when a source is newer than the binary
#   (CURRENT)     up-to-date binary -> no toolchain call, exit 0
#   (GOMOD)       a go.mod-only change still counts as newer
#   (DEPMOD)      a change in services/gctk, which helm-svc imports, forces a rebuild
#   (FAILKEEP)    a failed build leaves the previous binary untouched, exits 1
#   (TOOLLESS)    a build owed with no Go toolchain is a failed build, recorded
#                 as one, and the serving binary is left untouched
#   (RELEASE)     the build runs the Go release go.mod's go line names, through
#                 GOTOOLCHAIN, whichever go starts it
#   (TOOLCHAIN)   a toolchain line in go.mod names the release over the go line
#   (NORELEASE)   a go.mod that names no release is a failed build, the same
#                 way, and the toolchain is never started
#   (ATOMIC)      the binary is published by rename, never built in place
#   (STAGE)       the failed build's staging file does not survive
#   (SWEEPSTAGE)  old stranded staging files are reclaimed; fresh ones are not
#   (SCRATCH)     the toolchain is handed $GOTMP/run.<pid>, never $GOTMP itself
#   (OWN)         that dir — and scratch the toolchain leaked inside it — is gone
#   (DEAD/LIVE)   a dead pid's run dir is reclaimed; a live pid's is not
#   (STALE/FRESH) day-old un-owned scratch is reclaimed; minutes-old is not
#   (NONPID)      a non-numeric run.* is not mistaken for a dead pid
#   (DEGRADE)     an unwritable scratch root degrades to a reported failure,
#                 leaves the last good binary intact, and the service still starts
#   (OWNED)       a run dir refused on a writable root leaves every other
#                 build's scratch in place
#   (LISTROOT)    the state root comes from the city's own service listing
#   (SCOPED)      an inherited GC_SERVICE_STATE_ROOT, or gctk's override, does
#                 not move helm's state root
#   (ROOT)        it falls back to GC_CITY_ROOT when there is no listing
#   (NOROOT)      with no hint at all it refuses instead of hunting for a city
#   (ISOLATION)   the suite cannot reach a real city's service root
#
#   deploy mode (--deploy, what the order runs)
#   (SKIP)        a city with no helm service builds nothing
#   (LISTFAIL)    a failed service listing does NOT read as "not registered"
#   (QFAIL)       nor does one the filter cannot parse
#   (RESTART)     a successful build restarts the service
#   (NORESTART)   an up-to-date binary restarts nothing
#   (RCFAIL)      a failed restart is reported as a failure
#   (RETRY)       a failed restart is retried on the NEXT run, even though the
#                 binary is by then current — and stops once it is serving
#   (HANDBUILT)   a hand-run build's binary is restarted onto by the next tick
#
#   build-status record
#   (STATUS)      a successful build records source_rev == binary_rev, rc 0
#   (STATUSFAIL)  a FAILED build moves source_rev, keeps the last good
#                 binary_rev and built_at, and records the non-zero rc — the
#                 gap between the two revisions IS the signal
#   (STATUSNOOP)  a run with nothing to build still writes a record, with the
#                 checked_at the check times the next run by
#   (STATUSDEL)   a deletion-only change rebuilds — `find -newer` is blind to an
#                 input that no longer exists, and the record must never name a
#                 revision the binary was not built from
#   (DEPREV)      a services/gctk revision change rebuilds when mtime is blind;
#                 SOURCE_REV spans every folder helm-svc compiles from, not just
#                 services/helm
#   (DEPBUMP)     a committed go.mod and go.sum change, a dependency's version
#                 moving, rebuilds when mtime is blind
#   (OTHER)       a commit that touches none of helm-svc's inputs moves no
#                 revision and rebuilds nothing
#   (STATUSPEND)  a published-but-not-serving binary is recorded as such
#   (STATUSTMP)   the record's publish leaves no staging file
#
#   the order's check (--due); gc-build.test.sh pins its build cases
#   (DUESKIP)     a city with no helm service: the run records its pass, so the
#                 check owes the next run five minutes later, not every pass
#   (DUEPEND)     a published binary that waits for its restart owes a run,
#                 timed from the run whose restart failed; once a restart
#                 succeeds, none is owed
#   (DUEHAND)     a hand-run build's publish is owed its restart five minutes
#                 after the build
#   (DUEROOT)     with the city in its environment and a listing that does not
#                 name the service, or none that reads, the check reads
#                 <city>/.gc/services/<name>, and says nothing on stderr
#   (DUELIST)     the check reads the state root the listing reports, the root
#                 the deploy publishes to, and not a binary or a record left at
#                 <city>/.gc/services/<name>
#   every check case: the check asks gc for nothing but the service listing
#
#   static guards
#   (STATIC)      the toolchain is never re-pointed at the unbounded $GOTMP;
#                 the launcher contains no build at all
#   (EXEC)        the launcher execs the binary, keeping its pid
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SVC="$HERE/gc-helm-svc.sh"
BUILD="$HERE/gc-build.sh"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-gc-helm-svc-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

# ---------------------------------------------------------------------------
# This suite must never be able to write into a real city.
#
# It runs inside one: GC_CITY, GC_CITY_PATH, GC_RIG_ROOT and friends are all in
# the ambient environment. Several cases deliberately omit GC_HELM_STATE_ROOT
# in order to exercise the builder's fallback chain — and that chain ends at
# "$GC_CITY/.gc/services/<name>". Inherit the ambient city and such a case
# publishes its stub binary straight into the running service's bin/.
#
# That is not hypothetical. On 2026-08-22 it replaced the live 161MB helm-svc
# with a 39-byte shell stub, twice. Nothing failed at the time: the fallback
# "worked", the case passed, and the damage was invisible until the next restart
# would have exec'd the stub.
#
# Three independent layers, because one guard that can be edited away is not a
# guard for a file whose whole job is to survive edits:
#
#   1. strip the city from THIS process, so every child inherits a clean env —
#      no per-call wrapper to forget at a new call site;
#   2. refuse to run at all if anything still points at a city;
#   3. give the fallback cases a sacrificial service name, so even a defeated
#      (1) and (2) resolves to .../services/helm-selftest-<pid>/, never to the
#      real service's binary.
# ---------------------------------------------------------------------------
unset GC_CITY GC_CITY_PATH GC_CITY_ROOT GC_CITY_RUNTIME_DIR GC_SERVICE_STATE_ROOT
unset GC_HELM_STATE_ROOT GC_GCTK_STATE_ROOT GC_HELM_CITY_PATH
unset GC_RIG GC_RIG_ROOT GC_PACK_DIR PACK_DIR GC_HELM_SERVICE_NAME GC_HELM_GC_BIN
for _leak in GC_CITY GC_CITY_PATH GC_CITY_ROOT GC_SERVICE_STATE_ROOT GC_HELM_STATE_ROOT GC_GCTK_STATE_ROOT; do
    if [ -n "$(eval "printf '%s' \"\${$_leak:-}\"")" ]; then
        echo "REFUSING TO RUN: $_leak is still set — this suite writes service" >&2
        echo "state roots and must not run against a real city." >&2
        exit 1
    fi
done
unset _leak

# The name the fallback cases build under. Never "helm", so the resolution chain
# cannot land on the live service's binary even if the strip above is defeated.
SAFE_NAME="helm-selftest-$$"

# shellcheck source=test-harness.sh
. "$HERE/test-harness.sh"   # its assertions only
PASS=0; FAIL=0
present() { [ -e "$1" ] && ok "$2" || bad "$2 (missing: $1)"; }
absent()  { [ ! -e "$1" ] && ok "$2" || bad "$2 (still present: $1)"; }

[ -f "$SVC" ]   && ok "gc-helm-svc.sh present"   || bad "gc-helm-svc.sh missing at $SVC"
[ -f "$BUILD" ] && ok "gc-build.sh present"     || bad "gc-build.sh missing at $BUILD"

# A pid the kernel cannot have handed out: allocation stops below pid_max, so
# this one is dead by construction and no case can flake on pid reuse. Linux
# reads pid_max from /proc; macOS has no /proc and never allocates a pid above
# 99999 (XNU's PID_MAX).
DEAD_PID=$(( $(cat /proc/sys/kernel/pid_max 2>/dev/null || echo 99999) + 7 ))

# A gc that is not there, so the service listing is unavailable.
NO_SUCH_GC="$TMP/no-such-gc"

# Backdate an entry past a sweep threshold. The sweep stats the entry itself, so
# fill it BEFORE calling this — writing inside afterwards refreshes the
# directory mtime and un-ages it. GNU and BSD touch both read a UTC ISO-8601
# stamp as UTC, whatever the local time zone.
age_secs() { # <path> <seconds>
    touch -d "$(jq -nr --argjson t "$(( $(date -u +%s) - $2 ))" '$t | todate')" "$1"
}
age_days() { age_secs "$1" $(( $2 * 86400 )); }  # <path> <days>
age_mins() { age_secs "$1" $(( $2 * 60 )); }     # <path> <minutes>

# --- fixture ------------------------------------------------------------------
CASE=0
FAIL_BUILD=""
fixture() { # -> ROOT GOTMP STATE RECORD GOBIN GCBIN GCLOG SERVICES
    CASE=$((CASE + 1))
    local base="$TMP/case$CASE"
    ROOT="$base/root"; GOTMP="$base/gotmp"; STATE="$base/state"
    STATE_CITY="$base/city"
    RECORD="$base/go-env"; GOBIN="$base/bin/go"
    GCBIN="$base/bin/gc"; GCLOG="$base/gc-calls"; SERVICES="$base/services.json"
    mkdir -p "$ROOT/assets/scripts" "$ROOT/services/helm/cmd/helm-svc" \
             "$GOTMP" "$STATE" "$base/bin" "$STATE_CITY/.gc/services/helm"
    cp "$SVC" "$ROOT/assets/scripts/gc-helm-svc.sh"
    cp "$BUILD" "$ROOT/assets/scripts/gc-build.sh"
    echo 'package main' > "$ROOT/services/helm/cmd/helm-svc/main.go"
    printf 'module example.invalid/fixture\n\ngo 1.22.0\n' > "$ROOT/go.mod"
    printf 'example.invalid/dep v1.0.0 h1:one=\n' > "$ROOT/go.sum"
    # The REAL `gc service list --json` reports `service_name`, not `name`, and
    # carries `city_path` + a relative `state_root`. An earlier stub here said
    # `name`; the suite passed while the live gate matched nothing, so the order
    # would have skipped every city forever. The stub answers what the tool
    # answers — verified against the live CLI on 2026-08-22.
    printf '{"city_path":"%s","services":[{"service_name":"helm","state_root":".gc/services/helm"}]}' \
        "$STATE_CITY" > "$SERVICES"

    # Stub toolchain: records the scratch and toolchain env it was handed,
    # leaks a go-link dir into it the way a killed linker does, then fails or
    # writes a stand-in binary. `go build -o` produces an executable; mktemp
    # staged $BIN_TMP 0600, so the chmod is what keeps the -x check downstream
    # honest.
    cat > "$GOBIN" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
printf 'TMPDIR=%s\nGOTMPDIR=%s\nGOTOOLCHAIN=%s\n' "${TMPDIR:-}" \
    "${GOTMPDIR:-}" "${GOTOOLCHAIN:-}" > "$STUB_RECORD"
mkdir -p "$GOTMPDIR/go-link-stub"
head -c 4096 /dev/zero > "$GOTMPDIR/go-link-stub/obj"
if [ -n "${STUB_GO_FAIL:-}" ]; then
    echo "stub go: link failed" >&2
    exit 1
fi
out=""
while [ $# -gt 0 ]; do
    case "$1" in -o) out="$2"; shift 2 ;; *) shift ;; esac
done
# Record what the build was told to write to, so (ATOMIC) can prove the
# toolchain was never pointed straight at the published binary.
printf '%s\n' "$out" >> "$STUB_RECORD.out"
cat > "$out" <<'BUILT'
#!/bin/sh
echo "helm-svc-stub ran: $*"
BUILT
chmod +x "$out"
STUB
    chmod +x "$GOBIN"

    # Stub gc: answers `service list --json` from a file the case controls and
    # logs every invocation so restart behaviour can be asserted.
    cat > "$GCBIN" <<'STUB'
#!/usr/bin/env bash
printf '%s\n' "$*" >> "$STUB_GC_LOG"
if [ "${1:-} ${2:-}" = "service list" ]; then
    [ -n "${STUB_GC_LIST_FAIL:-}" ] && exit 1
    cat "$STUB_GC_SERVICES"
    exit 0
fi
if [ "${1:-} ${2:-}" = "service restart" ]; then
    [ -n "${STUB_GC_RESTART_FAIL:-}" ] && { echo "restart refused" >&2; exit 1; }
    echo "restarted ${3:-}"
    exit 0
fi
exit 0
STUB
    chmod +x "$GCBIN"
}

cache_binary() { # plant a previously-built binary
    mkdir -p "$STATE/bin"
    cat > "$STATE/bin/helm-svc" <<'CACHED'
#!/bin/sh
[ -n "${STUB_PID_FILE:-}" ] && echo "$$" > "$STUB_PID_FILE"
echo "cached-binary ran: $*"
CACHED
    chmod +x "$STATE/bin/helm-svc"
}

touch_source() { touch "$ROOT/services/helm/cmd/helm-svc/main.go"; }

# A throwaway repo so the builder's revision read has an answer. The revisions
# are the whole point of the record, and a fixture with no repo would let every
# revision assertion pass vacuously against the empty string. Local and never
# pushed, so the identity here is scaffolding, not provenance. What comes back
# is the identity the builder records: git's hash of the `git ls-tree HEAD`
# listing of helm-svc's inputs, go.mod, go.sum, services/helm and services/gctk,
# which moves only when one of them changes.
identity() { # <dir> -> helm-svc's revision at the dir's HEAD on stdout
    local listing
    listing="$(git -C "$1" ls-tree HEAD -- go.mod go.sum services/helm services/gctk 2>/dev/null)" || return 1
    [ -n "$listing" ] || return 1
    printf '%s\n' "$listing" | git -C "$1" hash-object --stdin 2>/dev/null
}
commit_fixture() { # <dir> -> the new revision on stdout
    git -C "$1" init -q >/dev/null 2>&1 || return 1
    git -C "$1" add -A >/dev/null 2>&1 || return 1
    git -C "$1" -c user.email=fixture@example.invalid -c user.name=fixture \
        -c commit.gpgsign=false commit -q -m "fixture" >/dev/null 2>&1 || return 1
    identity "$1"
}

# Give the fixture the services/gctk folder helm-svc compiles from, the way the
# real board imports gctk's domain packages, prstatus among them. The stub
# toolchain never compiles it; what matters is that the builder folds the
# folder's sources into both its staleness identity and its mtime scan.
add_gctk_dep() {
    mkdir -p "$ROOT/services/gctk/pr/prstatus"
    printf 'package prstatus\n'            > "$ROOT/services/gctk/pr/prstatus/prstatus.go"
    printf 'package prstatus\n'            > "$ROOT/services/gctk/pr/prstatus/extra.go"
}

# `has`, not `//`: jq's alternative operator treats FALSE as absent, so a
# `// ""` reader would report restart_pending=false as an empty string and the
# cleared case would pass against the wrong value.
status_field() { jq -r --arg k "$1" 'if has($k) then .[$k] else "" end | tostring' "$STATE/build-status.json" 2>/dev/null; }

# Move the record's checked_at <seconds> into the past, as if its run were that
# old, which is what the check times the next run by.
age_record() {
    local at
    at="$(jq -nr --argjson t "$(( $(date -u +%s) - $1 ))" '$t | todate')"
    jq --arg at "$at" '.checked_at = $at' "$STATE/build-status.json" > "$STATE/build-status.json.new" \
        && mv "$STATE/build-status.json.new" "$STATE/build-status.json"
}

run_build() { # -> OUT ERR RC
    local err="$TMP/case$CASE/stderr-build"
    set +e
    OUT="$(STUB_RECORD="$RECORD" STUB_GO_FAIL="$FAIL_BUILD" \
           STUB_GC_LOG="$GCLOG" STUB_GC_SERVICES="$SERVICES" \
           STUB_GC_LIST_FAIL="${LIST_FAIL:-}" STUB_GC_RESTART_FAIL="${RESTART_FAIL:-}" \
           GC_GO_BIN="$GOBIN" GC_HELM_GOTMP="$GOTMP" GC_HELM_STATE_ROOT="$STATE" \
           GC_HELM_GC_BIN="$GCBIN" \
           bash "$ROOT/assets/scripts/gc-build.sh" helm "$@" 2>"$err")"
    RC=$?
    set -e
    ERR="$(cat "$err")"
}

run_svc() { # -> OUT ERR RC
    local err="$TMP/case$CASE/stderr-svc"
    set +e
    OUT="$(STUB_RECORD="$RECORD" GC_GO_BIN="$GOBIN" GC_HELM_GOTMP="$GOTMP" \
           GC_SERVICE_STATE_ROOT="$STATE" \
           bash "$ROOT/assets/scripts/gc-helm-svc.sh" "$@" 2>"$err")"
    RC=$?
    set -e
    ERR="$(cat "$err")"
}

run_dir_of() { sed -n 's/^GOTMPDIR=//p' "$RECORD"; }

# ==============================================================================
# LAUNCHER — gc-helm-svc.sh must exec and never build
# ==============================================================================

# --- the happy path: exec what the builder left -------------------------------
fixture
cache_binary
run_svc --socket /run/helm.sock
eq "$RC" 0 "(EXEC) exits 0 exec'ing the prebuilt binary"
has "$OUT" "cached-binary ran: --socket /run/helm.sock" "(EXEC) args reach the binary"
absent "$RECORD" "(EXEC) the launcher invoked no toolchain"

# --- sources newer than the binary: STILL no build ----------------------------
# This is the split. Before it, a newer source here triggered a ~12.5s build
# inside a 5s readiness window, which the supervisor then killed along with the
# start. The launcher must now serve what it has and leave the build to the
# out-of-band builder.
fixture
cache_binary
touch_source
run_svc --socket /run/helm.sock
eq "$RC" 0 "(NOSTALE) a stale binary is still served"
has "$OUT" "cached-binary ran:" "(NOSTALE) the stale binary is the one exec'd"
absent "$RECORD" "(NOBUILD) the launcher does not build even when sources are newer"
eq "$(find "$GOTMP" -mindepth 1 -maxdepth 1 | wc -l | tr -d ' ')" "0" \
   "(NOBUILD) the launcher creates no build scratch at all"

# --- no binary at all ---------------------------------------------------------
fixture
run_svc --socket /run/helm.sock
eq "$RC" 1 "(NOBIN) exits 1 when there is no binary to exec"
has "$ERR" "no binary at" "(NOBIN) says what is missing"
has "$ERR" "gc-build.sh helm" "(NOBIN) names the out-of-band builder"
absent "$RECORD" "(NOBIN) still refuses to build its way out"

# ==============================================================================
# BUILDER — gc-build.sh helm
# ==============================================================================

# --- case: builds when the binary is missing, and sweeps while it is there ----
fixture
mkdir -p "$GOTMP/run.$DEAD_PID" "$GOTMP/run.$$" "$GOTMP/run.bogus" \
         "$GOTMP/go-link-old" "$GOTMP/go-link-fresh"
: > "$GOTMP/run.$DEAD_PID/obj"
: > "$GOTMP/go-link-old/obj"
age_days "$GOTMP/run.$DEAD_PID" 2      # stranded AND stale: the pid decides first
age_days "$GOTMP/go-link-old" 2
run_build

eq "$RC" 0 "(BUILD) exits 0 after building"
has "$OUT" "built" "(BUILD) reports that it built"
present "$STATE/bin/helm-svc" "(BUILD) binary published to the state root"
[ -x "$STATE/bin/helm-svc" ] && ok "(BUILD) the published binary is executable" \
                             || bad "(BUILD) the published binary is not executable"

RUN_DIR="$(run_dir_of)"
eq "$(sed -n 's/^TMPDIR=//p' "$RECORD")" "$RUN_DIR" "(SCRATCH) TMPDIR and GOTMPDIR agree"
case "$RUN_DIR" in
    "$GOTMP"/run.[0-9]*) ok "(SCRATCH) toolchain got a per-invocation \$GOTMP/run.<pid>" ;;
    *) bad "(SCRATCH) toolchain scratch was '$RUN_DIR', want $GOTMP/run.<pid>" ;;
esac
absent "$RUN_DIR" "(OWN) the invocation's own scratch is removed"
absent "$RUN_DIR/go-link-stub" "(OWN) scratch the toolchain leaked inside it goes with it"

absent "$GOTMP/run.$DEAD_PID" "(DEAD) run dir of a gone pid is reclaimed"
present "$GOTMP/run.$$"        "(LIVE) run dir of a live pid is left alone"
absent  "$GOTMP/go-link-old"   "(STALE) day-old un-owned scratch is reclaimed"
present "$GOTMP/go-link-fresh" "(FRESH) minutes-old un-owned scratch is left alone"
present "$GOTMP/run.bogus"     "(NONPID) non-numeric run.* is not read as a dead pid"

# The toolchain must be told to write somewhere other than the published path,
# so a failed link can never truncate the binary that is currently serving.
BUILT_TO="$(cat "$RECORD.out")"
[ "$BUILT_TO" != "$STATE/bin/helm-svc" ] \
    && ok "(ATOMIC) the toolchain built to staging, not to the published binary" \
    || bad "(ATOMIC) the toolchain was pointed straight at $STATE/bin/helm-svc"
case "$BUILT_TO" in
    "$STATE/bin/".helm-svc.build.*) ok "(ATOMIC) staging sits beside the binary, so the rename is atomic" ;;
    *) bad "(ATOMIC) staging was '$BUILT_TO', not a .helm-svc.build.* beside the binary" ;;
esac
eq "$(find "$STATE/bin" -maxdepth 1 -name '.helm-svc.build.*' | wc -l | tr -d ' ')" "0" \
   "(STAGE) no staging file survives a successful build"

# --- case: rebuilds when a source is newer ------------------------------------
fixture
cache_binary
touch_source
run_build
eq "$RC" 0 "(REBUILD) exits 0"
present "$RECORD" "(REBUILD) the toolchain WAS invoked for a newer source"
run_svc --socket /run/helm.sock
has "$OUT" "helm-svc-stub ran:" "(REBUILD) the freshly built binary replaced the cached one"

# --- case: go.mod-only change still counts -------------------------
fixture
cache_binary
touch "$ROOT/go.mod"
run_build
eq "$RC" 0 "(GOMOD) exits 0"
present "$RECORD" "(GOMOD) a go.mod-only change triggers a rebuild"

# --- case: nothing to build ---------------------------------------------------
fixture
cache_binary                                        # newer than main.go -> current
mkdir -p "$GOTMP/go-link-old"
: > "$GOTMP/go-link-old/obj"
age_days "$GOTMP/go-link-old" 3
run_build
eq "$RC" 0 "(CURRENT) exits 0 when the binary is current"
has "$OUT" "up to date" "(CURRENT) says so"
absent "$RECORD" "(CURRENT) the toolchain was never invoked"
present "$GOTMP/go-link-old" "(CURRENT) the sweep is scoped to builds; scratch is untouched"

# --- case: a change in services/gctk, which helm-svc imports, rebuilds ---------
# helm-svc compiles gctk's domain packages, among them the shared prstatus core
# the PR label writer also derives from. A change confined to services/gctk
# touches no file under services/helm, so unless the mtime scan spans every
# folder the binary compiles from, the builder reports the binary current while
# the label path has already moved, and the board and the label diverge again.
fixture
add_gctk_dep
cache_binary
touch "$ROOT/services/gctk/pr/prstatus/prstatus.go"
[ -z "$(find "$ROOT/services/helm" \( -name '*.go' -o -name go.mod -o -name go.sum \) -newer "$STATE/bin/helm-svc" -print -quit 2>/dev/null)" ] \
    && ok "(DEPMOD) the change is confined to services/gctk — nothing under services/helm is newer" \
    || bad "(DEPMOD) something under services/helm is newer; the case would not isolate the sibling"
run_build
eq "$RC" 0 "(DEPMOD) exits 0"
present "$RECORD" "(DEPMOD) a services/gctk source change forces a helm rebuild"

# --- case: build fails -> previous binary untouched, non-zero -----------------
fixture
cache_binary
touch_source
FAIL_BUILD=1
run_build
FAIL_BUILD=""
eq "$RC" 1 "(FAILKEEP) exits 1 when the build fails"
has "$ERR" "BUILD FAILED" "(FAILKEEP) reports the failure"
run_svc --socket /run/helm.sock
has "$OUT" "cached-binary ran:" "(FAILKEEP) the previously-built binary is untouched and still serves"
absent "$(run_dir_of)" "(FAILKEEP) the failed build's scratch does not survive"
eq "$(find "$STATE/bin" -maxdepth 1 -name '.helm-svc.build.*' | wc -l | tr -d ' ')" "0" \
   "(STAGE) the failed build's staging file does not survive either"

# --- case: a build owed with no Go toolchain is a failed build ----------------
# Nothing can perform the build, so it is recorded the way any failed build is:
# the record carries the non-zero rc, and the binary already serving is left
# exactly as it was.
fixture
cache_binary
touch_source
SUM_BEFORE="$(cksum < "$STATE/bin/helm-svc")"
GOBIN="$TMP/case$CASE/no-go"
run_build --deploy
eq "$RC" 1 "(TOOLLESS) a build owed with no Go toolchain fails, under --deploy too"
has "$ERR" "no Go toolchain" "(TOOLLESS) and says what is missing"
eq "$(status_field last_build_rc)" "1" "(TOOLLESS) the record reports the failed build"
eq "$(cksum < "$STATE/bin/helm-svc")" "$SUM_BEFORE" "(TOOLLESS) the serving binary is left exactly as it was"
hasnt "$(cat "$GCLOG" 2>/dev/null || true)" "service restart" "(TOOLLESS) and nothing is restarted"

# --- case: the build runs the Go release go.mod names --------------------------
# GOTOOLCHAIN naming a release makes whichever go starts the build run that
# release. The fixture's go.mod names go 1.22.0 on its go line.
fixture
run_build
eq "$RC" 0 "(RELEASE) the build exits 0"
eq "$(sed -n 's/^GOTOOLCHAIN=//p' "$RECORD")" "go1.22.0" \
   "(RELEASE) the toolchain is handed GOTOOLCHAIN naming the release on go.mod's go line"
has "$OUT" "with go1.22.0" "(RELEASE) and the build says which release it runs"

# --- case: a toolchain line names the release over the go line ------------------
# CI's setup-go reads go.mod's toolchain line before its go line, so the build
# takes the same one.
fixture
printf 'module example.invalid/fixture\n\ngo 1.22.0\n\ntoolchain go1.22.5\n' > "$ROOT/go.mod"
run_build
eq "$RC" 0 "(TOOLCHAIN) the build exits 0"
eq "$(sed -n 's/^GOTOOLCHAIN=//p' "$RECORD")" "go1.22.5" \
   "(TOOLCHAIN) the toolchain is handed the release on go.mod's toolchain line"

# --- case: a go.mod that names no release is a failed build ---------------------
# A go line that names a language version, not a release, leaves the build no
# release to run, so it fails the way a build with no toolchain does.
fixture
cache_binary
touch_source
SUM_BEFORE="$(cksum < "$STATE/bin/helm-svc")"
printf 'module example.invalid/fixture\n\ngo 1.22\n' > "$ROOT/go.mod"
run_build --deploy
eq "$RC" 1 "(NORELEASE) a build owed with no release named in go.mod fails, under --deploy too"
has "$ERR" "names no Go release" "(NORELEASE) and says what is missing"
eq "$(status_field last_build_rc)" "1" "(NORELEASE) the record reports the failed build"
absent "$RECORD" "(NORELEASE) the toolchain is never started"
eq "$(cksum < "$STATE/bin/helm-svc")" "$SUM_BEFORE" "(NORELEASE) the serving binary is left exactly as it was"

# --- case: the 2,677 stranded staging files are reclaimed ---------------------
# One per killed start, laid down by the inline-build era between 08-19 and
# 08-22. mktemp publishes the name before the build writes a byte, so a kill in
# between leaves one behind.
fixture
cache_binary
touch_source
mkdir -p "$STATE/bin"
: > "$STATE/bin/.helm-svc.build.OLD001"
: > "$STATE/bin/.helm-svc.build.OLD002"
: > "$STATE/bin/.helm-svc.build.FRESH1"
age_mins "$STATE/bin/.helm-svc.build.OLD001" 120
age_mins "$STATE/bin/.helm-svc.build.OLD002" 120
run_build
absent "$STATE/bin/.helm-svc.build.OLD001" "(SWEEPSTAGE) stranded staging files are reclaimed"
absent "$STATE/bin/.helm-svc.build.OLD002" "(SWEEPSTAGE) all of them, not just one"
present "$STATE/bin/.helm-svc.build.FRESH1" \
    "(SWEEPSTAGE) a fresh staging file — a concurrent build's — is left alone"

# --- case: scratch hygiene degrades rather than aborting ----------------------
# `set -e` is live in the script, so an unguarded mkdir/rm in the hygiene would
# abort it at the first EACCES — before the build, before any diagnostic, and
# before the cleanup that protects the published binary. An unwritable $GOTMP
# stands in for the full disk: every sweep call fails and the run dir cannot be
# created at all.
#
# The build genuinely cannot succeed on a disk it cannot write to, so this does
# NOT assert a green build. What it asserts is that the script degrades all the
# way through to a reported failure with the previously-built binary intact —
# rather than dying mid-hygiene, which is the state that would leave a
# half-swept scratch root and no diagnostic at all.
if [ "$(id -u)" -eq 0 ]; then
    # root ignores directory modes, so the unwritable scratch cannot be staged.
    ok "(DEGRADE) skipped (running as root; chmod cannot make the scratch unwritable)"
else
fixture
cache_binary
touch_source
mkdir -p "$GOTMP/go-link-old" "$GOTMP/run.$DEAD_PID"
: > "$GOTMP/go-link-old/obj"
: > "$GOTMP/run.$DEAD_PID/obj"
age_days "$GOTMP/go-link-old" 2                     # both sweepable, but every
chmod 500 "$GOTMP"                                  # rm below will fail on EACCES
run_build
chmod 700 "$GOTMP"
eq "$RC" 1 "(DEGRADE) reaches a reported build failure instead of dying in the hygiene"
has "$ERR" "cannot create" "(DEGRADE) the degraded scratch path says so"
has "$ERR" "BUILD FAILED" "(DEGRADE) and the build failure is still reported"
present "$GOTMP" "(DEGRADE) the shared root is not removed as if it were owned scratch"
present "$GOTMP/go-link-old" "(DEGRADE) a failed age sweep is swallowed, not fatal"
present "$GOTMP/run.$DEAD_PID" "(DEGRADE) a failed dead-pid sweep is swallowed, not fatal"
run_svc --socket /run/helm.sock
eq "$RC" 0 "(DEGRADE) the service still starts — the launcher does not depend on the build"
has "$OUT" "cached-binary ran:" "(DEGRADE) on the binary the last good build left"
fi

# --- case: the degraded scratch path removes no scratch it did not create -----
# On the degraded path $GOTMP_RUN is the shared root. A run dir that cannot be
# made while the root stays writable, as on a full disk, must leave every other
# build's scratch in place. A mkdir stand-in refuses only the run dir, so the
# root stays writable and the cleanup's rm would succeed if it ran.
fixture
cache_binary
touch_source
mkdir -p "$GOTMP/run.$$" "$TMP/case$CASE/mkdir-refuses"
: > "$GOTMP/run.$$/obj"                             # a live build's scratch
cat > "$TMP/case$CASE/mkdir-refuses/mkdir" <<STUB
#!/bin/sh
case "\$*" in *"$GOTMP/run."*) exit 1 ;; esac
exec /bin/mkdir "\$@"
STUB
chmod +x "$TMP/case$CASE/mkdir-refuses/mkdir"
PATH="$TMP/case$CASE/mkdir-refuses:$PATH" run_build
has "$ERR" "cannot create" "(OWNED) the run dir is refused while the root stays writable"
present "$GOTMP/run.$$/obj" "(OWNED) cleanup only removes scratch this invocation created"

# --- case: the listing's state_root is authoritative -------------------------
# A service's state root is the one the city's listing reports for it.
# Reproducing gascity's StateRootOrDefault() here would be a second copy of a
# rule that lives in another repo; reading `city_path` + `state_root` off the
# listing cannot drift from it. Pinned because a build published to the wrong
# path is invisible: it succeeds, and the service keeps serving the old binary.
fixture
set +e
OUT="$(STUB_RECORD="$RECORD" GC_GO_BIN="$GOBIN" GC_HELM_GOTMP="$GOTMP" \
       STUB_GC_LOG="$GCLOG" STUB_GC_SERVICES="$SERVICES" GC_HELM_GC_BIN="$GCBIN" \
       bash "$ROOT/assets/scripts/gc-build.sh" helm 2>&1)"
RC=$?
set -e
eq "$RC" 0 "(LISTROOT) builds using the state root the city reported"
present "$STATE_CITY/.gc/services/helm/bin/helm-svc" \
    "(LISTROOT) the binary lands where the listing said, not at a guessed path"

# --- case: an inherited service state root is not the builder's --------------
# The supervisor sets GC_SERVICE_STATE_ROOT for whichever service spawned a
# process, so a builder that read it would publish into that service's root.
# Neither it nor the other component's override moves helm's binary: it lands
# where the listing says, and nothing is written under the inherited roots.
fixture
OTHER="$TMP/case$CASE/other-service"
GCTK_ROOT="$TMP/case$CASE/gctk-root"
set +e
OUT="$(STUB_RECORD="$RECORD" GC_GO_BIN="$GOBIN" GC_HELM_GOTMP="$GOTMP" \
       STUB_GC_LOG="$GCLOG" STUB_GC_SERVICES="$SERVICES" GC_HELM_GC_BIN="$GCBIN" \
       GC_SERVICE_STATE_ROOT="$OTHER" GC_GCTK_STATE_ROOT="$GCTK_ROOT" \
       bash "$ROOT/assets/scripts/gc-build.sh" helm 2>&1)"
RC=$?
set -e
eq "$RC" 0 "(SCOPED) builds with another service's state root in the environment"
present "$STATE_CITY/.gc/services/helm/bin/helm-svc" \
    "(SCOPED) the binary lands in helm's own state root"
absent "$OTHER" "(SCOPED) nothing is written under GC_SERVICE_STATE_ROOT"
absent "$GCTK_ROOT" "(SCOPED) nor under the gctk component's override"

# --- case: the state root is derived when there is no listing to read ---------
# With no listing, the state root comes from the city the environment names.
fixture
CITY="$TMP/case$CASE/city2"
mkdir -p "$CITY/.gc/services/$SAFE_NAME"
set +e
OUT="$(STUB_RECORD="$RECORD" GC_GO_BIN="$GOBIN" GC_HELM_GOTMP="$GOTMP" \
       GC_CITY_ROOT="$CITY" GC_HELM_GC_BIN="$NO_SUCH_GC" GC_HELM_SERVICE_NAME="$SAFE_NAME" \
       bash "$ROOT/assets/scripts/gc-build.sh" helm 2>&1)"
RC=$?
set -e
eq "$RC" 0 "(ROOT) builds with only GC_CITY_ROOT set"
present "$CITY/.gc/services/$SAFE_NAME/bin/helm-svc" \
    "(ROOT) the binary lands where the supervisor will look for it"

# --- case: no state-root hint at all -> refuse, do not go hunting -------------
# Every resolution step is unavailable here: no GC_HELM_STATE_ROOT, no listing,
# and no GC_CITY_PATH, GC_CITY or GC_CITY_ROOT. The builder must say it cannot
# locate the city and stop.
#
# This is the assertion that would have caught the 2026-08-22 accident, in which
# a case with no explicit state root silently inherited the ambient GC_CITY and
# published into the live service. The strip at the top of this file removes
# that env; this proves what the script does once it is stripped.
fixture
set +e
OUT="$(STUB_RECORD="$RECORD" GC_GO_BIN="$GOBIN" GC_HELM_GOTMP="$GOTMP" \
       GC_HELM_GC_BIN="$NO_SUCH_GC" GC_HELM_SERVICE_NAME="$SAFE_NAME" \
       bash "$ROOT/assets/scripts/gc-build.sh" helm 2>&1)"
RC=$?
set -e
eq "$RC" 1 "(NOROOT) refuses when it cannot locate a state root"
has "$OUT" "cannot locate the city runtime dir" "(NOROOT) says so, naming the env to set"
hasnt "$OUT" "built" "(NOROOT) publishes nothing"

# ==============================================================================
# DEPLOY MODE — what the helm-build order runs
# ==============================================================================

# --- case: a city with no helm service does nothing ---------------------------
fixture
printf '{"city_path":"%s","services":[{"service_name":"something-else","state_root":".gc/services/other"}]}' \
    "$STATE_CITY" > "$SERVICES"
run_build --deploy
eq "$RC" 0 "(SKIP) exits 0 in a city with no helm service"
has "$OUT" "nothing to deploy" "(SKIP) says why"
absent "$RECORD" "(SKIP) no 161MB build for a city that will never run it"
absent "$STATE/bin/helm-svc" "(SKIP) nothing published"

# --- case: a broken listing is not proof of absence ---------------------------
# Reading a failed `gc service list` as "not registered" would silently stop
# deploying on any transient CLI failure — the class of silent stall this whole
# change exists to end.
fixture
LIST_FAIL=1
run_build --deploy
LIST_FAIL=""
eq "$RC" 0 "(LISTFAIL) proceeds when the service listing fails"
has "$ERR" "could not list services" "(LISTFAIL) says it is proceeding blind"
present "$RECORD" "(LISTFAIL) the build still happened"

# --- case: an unreadable listing is not proof of absence either ---------------
# `gc service list` SUCCEEDS here but hands back something the filter cannot
# answer from. Collapsing that into "no helm service" is the same silent-stall
# bug as (LISTFAIL): one missing dependency or one schema change and the order
# deploys nothing, forever, without ever failing.
fixture
printf 'not json at all' > "$SERVICES"
run_build --deploy
eq "$RC" 0 "(QFAIL) proceeds when the listing cannot be parsed"
has "$ERR" "could not read the service listing" "(QFAIL) says the lookup broke, not that helm is absent"
present "$RECORD" "(QFAIL) the build still happened"
hasnt "$OUT" "nothing to deploy" "(QFAIL) an unparseable listing is never read as absence"

# --- case: a build restarts the service ---------------------------------------
fixture
run_build --deploy
eq "$RC" 0 "(RESTART) exits 0"
present "$STATE/bin/helm-svc" "(RESTART) the binary was published"
has "$(cat "$GCLOG")" "service restart helm" "(RESTART) build and restart are one step"

# --- case: nothing to build restarts nothing ----------------------------------
# A restart on every tick would bounce the board every 5 minutes forever.
fixture
cache_binary
run_build --deploy
eq "$RC" 0 "(NORESTART) exits 0 with the binary already current"
hasnt "$(cat "$GCLOG")" "service restart" "(NORESTART) an up-to-date binary restarts nothing"

# --- case: a failed restart is a failure --------------------------------------
# The binary is published but not serving; that is exactly the "landed but
# inert" state this order exists to prevent, so it must not exit 0.
fixture
RESTART_FAIL=1
run_build --deploy
RESTART_FAIL=""
eq "$RC" 1 "(RCFAIL) a failed restart exits non-zero"
has "$ERR" "not yet serving" "(RCFAIL) names the half-applied state"
present "$STATE/restart-pending" "(RCFAIL) the unfinished restart is recorded for the next run"

# --- case: the next run finishes a restart the last one could not -------------
# Two runs, because the hole only opens on the second. Run 1 publishes and its
# restart fails, which leaves the binary NEWER than every source: nothing is
# stale any more, so the up-to-date branch is the only one any later run can
# reach. Exiting 0 there — "is up to date", no restart — is what would make a
# transient restart failure permanent, the old process serving the old inode for
# as long as nobody edits a source file again. That is the "landed but inert"
# state this whole order exists to end, reached the other way round.
fixture
RESTART_FAIL=1
run_build --deploy
RESTART_FAIL=""
eq "$RC" 1 "(RETRY) run 1's restart fails"
present "$STATE/bin/helm-svc" "(RETRY) run 1 published the binary regardless"
rm -f "$RECORD"; : > "$GCLOG"          # judge run 2 on its own calls alone
run_build --deploy
eq "$RC" 0 "(RETRY) run 2 exits 0"
absent "$RECORD" "(RETRY) run 2 rebuilds nothing — the binary is current"
has "$(cat "$GCLOG")" "service restart helm" "(RETRY) run 2 restarts onto it anyway"
absent "$STATE/restart-pending" "(RETRY) and the record is cleared by the restart that worked"
rm -f "$RECORD"; : > "$GCLOG"
run_build --deploy
eq "$RC" 0 "(RETRY) run 3 exits 0"
hasnt "$(cat "$GCLOG")" "service restart" "(RETRY) a served binary is not restarted again every tick"

# --- case: a hand-run build reaches the service on the next tick --------------
# `gc-build.sh helm` with no --deploy publishes and restarts nothing by design.
# Before the pending record existed, that binary was inert until the next SOURCE
# edit made it stale again — the same dead end as a failed restart, entered by
# someone building by hand.
fixture
run_build
eq "$RC" 0 "(HANDBUILT) a hand-run build exits 0"
hasnt "$(cat "$GCLOG")" "service restart" "(HANDBUILT) and restarts nothing itself"
rm -f "$RECORD"; : > "$GCLOG"
run_build --deploy
eq "$RC" 0 "(HANDBUILT) the next deploy tick exits 0"
absent "$RECORD" "(HANDBUILT) with nothing left to build"
has "$(cat "$GCLOG")" "service restart helm" "(HANDBUILT) and serves what the hand build left"

# ==============================================================================
# BUILD-STATUS RECORD — what the component serves against what the sources say
# ==============================================================================
#
# Nothing in the running system builds this binary, so a helm-svc older than
# services/helm serves a stale dashboard in silence. This record is the only
# thing that can say so, so a record that lies hides a stale board.

# --- case: a successful build records what it built ---------------------------
fixture
REV_A="$(commit_fixture "$ROOT" || true)"
[ -n "$REV_A" ] && ok "(STATUS) the fixture has a revision to record" \
                || bad "(STATUS) could not create a fixture repo; the revision assertions would pass vacuously"
run_build
eq "$RC" 0 "(STATUS) the build exits 0"
present "$STATE/build-status.json" "(STATUS) a record is written"
eq "$(status_field component)" "helm" "(STATUS) it names the component"
eq "$(status_field last_build_rc)" "0" "(STATUS) rc 0"
eq "$(status_field source_rev)" "$REV_A" "(STATUS) source_rev is the revision the tick saw"
eq "$(status_field binary_rev)" "$REV_A" "(STATUS) a successful build makes binary_rev match it"
eq "$(status_field restart_pending)" "true" "(STATUS) a hand build publishes without restarting, and says so"
[ -n "$(status_field built_at)" ] && ok "(STATUS) built_at is stamped" || bad "(STATUS) built_at is empty"
[ -n "$(status_field checked_at)" ] && ok "(STATUS) checked_at is stamped" || bad "(STATUS) checked_at is empty"

# --- case: a failed build keeps the last good binary in the record ------------
# The binary that is still SERVING is the one the record must name. Moving
# binary_rev to the revision that failed to build would report the cadence as
# current at a commit it cannot run.
BUILT_AT_A="$(status_field built_at)"
# A content change, not just a touch: `git commit` with nothing staged fails,
# and REV_B would come back empty with the assertions comparing '' to ''.
echo '// second revision' >> "$ROOT/services/helm/cmd/helm-svc/main.go"
REV_B="$(commit_fixture "$ROOT" || true)"
[ "$REV_B" != "$REV_A" ] && ok "(STATUSFAIL) the tree moved to a second revision" \
                         || bad "(STATUSFAIL) the fixture did not advance; the gap cannot be shown"
FAIL_BUILD=1
run_build
FAIL_BUILD=""
eq "$RC" 1 "(STATUSFAIL) a failed build exits 1"
eq "$(status_field last_build_rc)" "1" "(STATUSFAIL) the failure is recorded"
eq "$(status_field source_rev)" "$REV_B" "(STATUSFAIL) source_rev follows the tree"
eq "$(status_field binary_rev)" "$REV_A" "(STATUSFAIL) binary_rev stays on what is still serving"
eq "$(status_field built_at)" "$BUILT_AT_A" "(STATUSFAIL) and so does built_at"

# --- case: a run with nothing to build still reports --------------------------
# checked_at is the only field such a run moves, and it is what the check times
# the next run by: a run that left something owed, a failed restart, comes back
# five minutes after its own checked_at.
fixture
REV_C="$(commit_fixture "$ROOT" || true)"
run_build
rm -f "$RECORD"
CHECKED_1="$(status_field checked_at)"
sleep 1
run_build
eq "$RC" 0 "(STATUSNOOP) the no-op tick exits 0"
absent "$RECORD" "(STATUSNOOP) and builds nothing"
eq "$(status_field last_build_rc)" "0" "(STATUSNOOP) it still reports success"
eq "$(status_field binary_rev)" "$REV_C" "(STATUSNOOP) binary_rev still names the revision the binary was built from"
[ "$(status_field checked_at)" != "$CHECKED_1" ] \
    && ok "(STATUSNOOP) checked_at advanced to the run that wrote it" \
    || bad "(STATUSNOOP) checked_at did not move; the check would time the next run by an older one"

# --- case: a deletion-only change still rebuilds ------------------------------
# `find -newer` can only test files that still exist. Delete a source and
# nothing remaining has to be newer than the binary, so the mtime test alone
# takes the no-op path and records the new revision for a binary built from the
# old one — the record then reads current exactly when the cadence is serving
# the previous binary.
fixture
echo 'package main' > "$ROOT/services/helm/cmd/helm-svc/doomed.go"
REV_D="$(commit_fixture "$ROOT" || true)"
run_build
eq "$RC" 0 "(STATUSDEL) the first build exits 0"
eq "$(status_field binary_rev)" "$REV_D" "(STATUSDEL) the binary starts current at its own revision"
rm -f "$RECORD"
git -C "$ROOT" rm -q "services/helm/cmd/helm-svc/doomed.go" >/dev/null 2>&1 || true
REV_E="$(commit_fixture "$ROOT" || true)"
[ -n "$REV_E" ] && [ "$REV_E" != "$REV_D" ] \
    && ok "(STATUSDEL) the deletion advanced the tree" \
    || bad "(STATUSDEL) the fixture did not advance; the stale binary cannot be shown"
# The control: without it this case would pass through the ordinary mtime arm
# and prove nothing about the deletion.
[ -z "$(find "$ROOT/services/helm" \( -name '*.go' -o -name go.mod -o -name go.sum \) -newer "$STATE/bin/helm-svc" -print -quit 2>/dev/null)" ] \
    && ok "(STATUSDEL) and left nothing newer than the binary — the mtime test is blind here" \
    || bad "(STATUSDEL) something is newer than the binary; the case would pass without reaching the blind spot"
run_build
eq "$RC" 0 "(STATUSDEL) the next tick exits 0"
present "$RECORD" "(STATUSDEL) the deleted input forces a rebuild"
eq "$(status_field binary_rev)" "$REV_E" "(STATUSDEL) so binary_rev names a revision the binary was really built from"

# --- case: a services/gctk revision change rebuilds when mtime is blind -------
# The revision identity catches what `find -newer` cannot see — a deletion. It
# must span every folder the binary compiles from: a file removed from
# services/gctk leaves nothing newer than the binary, so only a SOURCE_REV that
# covers services/gctk forces the rebuild. Without it the record names a
# revision the binary was never built from, exactly the STATUSDEL failure but
# one folder over.
fixture
add_gctk_dep
GCTK_REV1="$(commit_fixture "$ROOT" || true)"
run_build
eq "$RC" 0 "(DEPREV) the first build exits 0"
eq "$(status_field source_rev)" "$GCTK_REV1" "(DEPREV) source_rev is the revision over every folder helm-svc compiles from"
rm -f "$RECORD"
git -C "$ROOT" rm -q "services/gctk/pr/prstatus/extra.go" >/dev/null 2>&1 || true
GCTK_REV2="$(commit_fixture "$ROOT" || true)"
[ -n "$GCTK_REV2" ] && [ "$GCTK_REV2" != "$GCTK_REV1" ] \
    && ok "(DEPREV) the services/gctk deletion advanced the revision" \
    || bad "(DEPREV) the revision did not advance; the case cannot reach the blind spot"
[ -z "$(find "$ROOT/go.mod" "$ROOT/go.sum" "$ROOT/services/helm" "$ROOT/services/gctk" \( -name '*.go' -o -name go.mod -o -name go.sum \) -newer "$STATE/bin/helm-svc" -print -quit 2>/dev/null)" ] \
    && ok "(DEPREV) the deletion leaves nothing newer — the mtime test is blind here" \
    || bad "(DEPREV) something is newer than the binary; the case would not reach the revision path"
run_build
eq "$RC" 0 "(DEPREV) the next tick exits 0"
present "$RECORD" "(DEPREV) a services/gctk revision change forces a rebuild"
eq "$(status_field binary_rev)" "$GCTK_REV2" "(DEPREV) and binary_rev names the revision it was built from"

# --- case: a dependency's version moving rebuilds when mtime is blind ---------
# A bump rewrites go.mod and go.sum, which pin every module helm-svc compiles.
# Their dates are put back behind the binary, so only the revision sees it.
fixture
add_gctk_dep
BUMP_REV1="$(commit_fixture "$ROOT" || true)"
run_build
eq "$RC" 0 "(DEPBUMP) the first build exits 0"
rm -f "$RECORD"
printf 'module example.invalid/fixture\n\ngo 1.22.0\n\nrequire example.invalid/dep v1.0.1\n' > "$ROOT/go.mod"
printf 'example.invalid/dep v1.0.1 h1:two=\n' > "$ROOT/go.sum"
BUMP_REV2="$(commit_fixture "$ROOT" || true)"
age_mins "$ROOT/go.mod" 60
age_mins "$ROOT/go.sum" 60
[ -n "$BUMP_REV2" ] && [ "$BUMP_REV2" != "$BUMP_REV1" ] \
    && ok "(DEPBUMP) the bump advanced the revision" \
    || bad "(DEPBUMP) the revision did not advance; the case cannot reach the blind spot"
[ -z "$(find "$ROOT/go.mod" "$ROOT/go.sum" "$ROOT/services/helm" "$ROOT/services/gctk" \( -name '*.go' -o -name go.mod -o -name go.sum \) -newer "$STATE/bin/helm-svc" -print -quit 2>/dev/null)" ] \
    && ok "(DEPBUMP) the bump leaves nothing newer — the mtime test is blind here" \
    || bad "(DEPBUMP) something is newer than the binary; the case would not reach the revision path"
run_build
eq "$RC" 0 "(DEPBUMP) the next tick exits 0"
present "$RECORD" "(DEPBUMP) a go.mod and go.sum change forces a rebuild"
eq "$(status_field binary_rev)" "$BUMP_REV2" "(DEPBUMP) and binary_rev names the bumped revision"

# --- case: a commit that touches none of helm-svc's inputs --------------------
# The revision spans helm-svc's inputs and nothing else, so a merge to main that
# touches none of them neither rebuilds the binary nor restarts the service.
fixture
add_gctk_dep
mkdir -p "$ROOT/docs"
echo 'notes' > "$ROOT/docs/notes.md"
OTHER_REV1="$(commit_fixture "$ROOT" || true)"
run_build
eq "$RC" 0 "(OTHER) the first build exits 0"
rm -f "$RECORD"
echo 'more notes' >> "$ROOT/docs/notes.md"
OTHER_REV2="$(commit_fixture "$ROOT" || true)"
eq "$OTHER_REV2" "$OTHER_REV1" "(OTHER) a commit outside helm-svc's inputs leaves its revision where it was"
run_build
eq "$RC" 0 "(OTHER) the next tick exits 0"
absent "$RECORD" "(OTHER) and builds nothing"
has "$OUT" "up to date" "(OTHER) the binary is current"

# --- case: published but not serving -----------------------------------------
fixture
commit_fixture "$ROOT" >/dev/null 2>&1 || true
RESTART_FAIL=1
run_build --deploy
RESTART_FAIL=""
eq "$RC" 1 "(STATUSPEND) a failed restart exits 1"
eq "$(status_field restart_pending)" "true" "(STATUSPEND) the record says the new binary is not serving"
eq "$(status_field last_build_rc)" "0" "(STATUSPEND) the BUILD did not fail — only the restart"
: > "$GCLOG"
run_build --deploy
eq "$RC" 0 "(STATUSPEND) the retry tick exits 0"
eq "$(status_field restart_pending)" "false" "(STATUSPEND) and the record clears once it is serving"

# --- case: the record is published atomically ---------------------------------
# A reader polls this file; catching it half-written would hand that reader a
# record it cannot parse.
fixture
commit_fixture "$ROOT" >/dev/null 2>&1 || true
run_build
if [ -n "$(find "$STATE" -maxdepth 1 -name '.build-status.*' -print -quit)" ]; then
    bad "(STATUSTMP) a staging file survived the publish"
else
    ok "(STATUSTMP) no staging file survives the publish"
fi
# ==============================================================================
# THE ORDER'S CHECK (--due) — whether the helm-build order runs this pass
# ==============================================================================

# The check writes nothing and restarts nothing, so the one gc call it may make
# is the service listing.
listed_only() { # <label> — every gc call since the case emptied the log listed services
    if grep -qvx 'service list --json' "$GCLOG"; then
        bad "$1 (the check called gc: $(tr '\n' ';' < "$GCLOG"))"
    else
        ok "$1"
    fi
}

# --- case: a city with no helm service is owed a run every five minutes -------
# The binary never appears in such a city, so a run stays owed. The run's record
# is what keeps the check from owing one on every pass.
fixture
REV_SKIP="$(commit_fixture "$ROOT" || true)"
printf '{"city_path":"%s","services":[{"service_name":"something-else","state_root":".gc/services/other"}]}' \
    "$STATE_CITY" > "$SERVICES"
run_build --deploy
eq "$RC" 0 "(DUESKIP) the run exits 0, with nothing to deploy"
eq "$(status_field source_rev)" "$REV_SKIP" "(DUESKIP) and records the revision it saw"
absent "$STATE/bin/helm-svc" "(DUESKIP) and publishes nothing"
: > "$GCLOG"
run_build --due
eq "$RC" 1 "(DUESKIP) the next pass owes no run"
eq "$ERR" "" "(DUESKIP) and says nothing on stderr"
age_record 360
run_build --due
eq "$RC" 0 "(DUESKIP) five minutes after the run, the next is due"
listed_only "(DUESKIP) and the check asked gc for nothing but the service listing"

# --- case: a restart that failed is owed again five minutes later -------------
fixture
commit_fixture "$ROOT" >/dev/null 2>&1 || true
RESTART_FAIL=1
run_build --deploy
RESTART_FAIL=""
eq "$RC" 1 "(DUEPEND) the run's restart fails"
present "$STATE/restart-pending" "(DUEPEND) and leaves the marker"
: > "$GCLOG"
run_build --due
eq "$RC" 1 "(DUEPEND) the next pass does not try the restart again"
age_record 360
run_build --due
eq "$RC" 0 "(DUEPEND) five minutes after the failed run, the restart is owed"
has "$OUT" "has not restarted" "(DUEPEND) and the check names the restart as what is owed"
listed_only "(DUEPEND) the check asked gc for nothing but the service listing"
run_build --deploy
eq "$RC" 0 "(DUEPEND) the owed run restarts the service"
absent "$STATE/restart-pending" "(DUEPEND) and clears the marker"
age_record 3600
run_build --due
eq "$RC" 1 "(DUEPEND) once a restart succeeds, no run is owed, however long ago the last was"

# --- case: a hand-run build is restarted onto five minutes after it -----------
fixture
commit_fixture "$ROOT" >/dev/null 2>&1 || true
run_build
eq "$RC" 0 "(DUEHAND) a hand-run build exits 0"
present "$STATE/restart-pending" "(DUEHAND) and leaves its publish for the order to restart onto"
run_build --due
eq "$RC" 1 "(DUEHAND) the check does not restart onto it at once"
age_record 360
run_build --due
eq "$RC" 0 "(DUEHAND) five minutes after the build, the restart is owed"

# --- case: a listing that does not name the service ---------------------------
# The city in the environment, no override, and a listing with no entry for the
# service, under the sacrificial name: the check reads Gas City's default root
# for the service, as a deploy would. A listing that does not read lands on the
# same root. The record there is from a run ten minutes ago, so the run a missing
# binary owes is due.
fixture
REV_ROOT="$(commit_fixture "$ROOT" || true)"
CITY_STATE="$STATE_CITY/.gc/services/$SAFE_NAME"
mkdir -p "$CITY_STATE/bin"
printf '#!/bin/sh\n' > "$CITY_STATE/bin/helm-svc"
chmod +x "$CITY_STATE/bin/helm-svc"
RAN_AT="$(jq -nr --argjson t "$(( $(date -u +%s) - 600 ))" '$t | todate')"
jq -n --arg n "$SAFE_NAME" --arg rev "$REV_ROOT" --arg at "$RAN_AT" \
    '{component: $n, built_at: $at, source_rev: $rev, binary_rev: $rev,
      last_build_rc: 0, restart_pending: false, checked_at: $at}' > "$CITY_STATE/build-status.json"
due_in_city() { # -> OUT ERR RC
    local err="$TMP/case$CASE/stderr-due"
    set +e
    OUT="$(GC_CITY_PATH="$STATE_CITY" GC_HELM_SERVICE_NAME="$SAFE_NAME" GC_HELM_GC_BIN="$GCBIN" \
           STUB_GC_LOG="$GCLOG" STUB_GC_SERVICES="$SERVICES" STUB_GC_LIST_FAIL="${LIST_FAIL:-}" \
           bash "$ROOT/assets/scripts/gc-build.sh" helm --due 2>"$err")"
    RC=$?
    set -e
    ERR="$(cat "$err")"
}
: > "$GCLOG"
due_in_city
eq "$RC" 1 "(DUEROOT) a current binary at <city>/.gc/services/<name> owes no run"
LIST_FAIL=1
due_in_city
LIST_FAIL=""
eq "$RC" 1 "(DUEROOT) nor does it when the listing does not read"
eq "$ERR" "" "(DUEROOT) and the check says nothing on stderr about the listing"
rm -f "$CITY_STATE/bin/helm-svc"
due_in_city
eq "$RC" 0 "(DUEROOT) and with no binary there, a run is owed"
listed_only "(DUEROOT) the check asked gc for nothing but the service listing"

# --- case: the check reads the state root the listing reports -----------------
# A service whose declaration names its own state_root is served from that root,
# and the deploy publishes there. The check reads the same root: a current
# binary and record left at <city>/.gc/services/<name> owe nothing to the
# configured root, which has no binary, and the configured root's record paces
# the next run.
fixture
REV_LIST="$(commit_fixture "$ROOT" || true)"
printf '{"city_path":"%s","services":[{"service_name":"%s","state_root":"custom-helm"}]}' \
    "$STATE_CITY" "$SAFE_NAME" > "$SERVICES"
OLD_STATE="$STATE_CITY/.gc/services/$SAFE_NAME"
NEW_STATE="$STATE_CITY/custom-helm"
mkdir -p "$OLD_STATE/bin" "$NEW_STATE"
printf '#!/bin/sh\n' > "$OLD_STATE/bin/helm-svc"
chmod +x "$OLD_STATE/bin/helm-svc"
RAN_AT="$(jq -nr --argjson t "$(( $(date -u +%s) - 600 ))" '$t | todate')"
jq -n --arg n "$SAFE_NAME" --arg rev "$REV_LIST" --arg at "$RAN_AT" \
    '{component: $n, built_at: $at, source_rev: $rev, binary_rev: $rev,
      last_build_rc: 0, restart_pending: false, checked_at: $at}' > "$OLD_STATE/build-status.json"
: > "$GCLOG"
due_in_city
eq "$RC" 0 "(DUELIST) a configured root with no binary owes a run, whatever the default root holds"
has "$OUT" "$NEW_STATE/bin/helm-svc" "(DUELIST) and the check names the configured root's binary"
FRESH_AT="$(jq -nr --argjson t "$(( $(date -u +%s) - 60 ))" '$t | todate')"
jq -n --arg n "$SAFE_NAME" --arg rev "$REV_LIST" --arg at "$FRESH_AT" \
    '{component: $n, built_at: "", source_rev: $rev, binary_rev: "",
      last_build_rc: 1, restart_pending: false, checked_at: $at}' > "$NEW_STATE/build-status.json"
due_in_city
eq "$RC" 1 "(DUELIST) a run there a minute ago that saw this revision paces the next"
has "$OUT" "not yet due" "(DUELIST) which the check says it waits for"
mkdir -p "$NEW_STATE/bin"
printf '#!/bin/sh\n' > "$NEW_STATE/bin/helm-svc"
chmod +x "$NEW_STATE/bin/helm-svc"
jq -n --arg n "$SAFE_NAME" --arg rev "$REV_LIST" --arg at "$RAN_AT" \
    '{component: $n, built_at: $at, source_rev: $rev, binary_rev: $rev,
      last_build_rc: 0, restart_pending: false, checked_at: $at}' > "$NEW_STATE/build-status.json"
due_in_city
eq "$RC" 1 "(DUELIST) a current binary at the configured root owes no run"
eq "$ERR" "" "(DUELIST) and the check says nothing on stderr"
listed_only "(DUELIST) the check asked gc for nothing but the service listing"

# ==============================================================================
# STATIC GUARDS
# ==============================================================================

# The regression this guards against is pointing the toolchain
# straight at the shared, unbounded $GOTMP. Whatever else the build line grows,
# it must hand the toolchain a dir this invocation owns and deletes.
if grep -qE '(TMPDIR|GOTMPDIR)="\$GOTMP"' "$BUILD"; then
    bad "(STATIC) build points TMPDIR/GOTMPDIR at the unbounded \$GOTMP again"
else
    ok "(STATIC) build never points TMPDIR/GOTMPDIR at the unbounded \$GOTMP"
fi
# The launcher must contain no build. (NOBUILD) proves the current one does not
# build for the cases it exercises; this refuses the whole shape, so a future
# edit cannot reintroduce a build down some path the cases do not reach.
if grep -qE '(go build|GC_GO_BIN|GOTMPDIR|newer_than_binary)' "$SVC"; then
    bad "(STATIC) the launcher has grown a build again — it has 5s, and a cold build takes longer"
else
    ok "(STATIC) the launcher contains no build"
fi

# The launcher execs the binary, so the supervisor's SIGTERM reaches the Go
# process: the binary runs with the pid the launcher started with.
fixture
cache_binary
STUB_PID_FILE="$TMP/case$CASE/svc.pid" STUB_RECORD="$RECORD" GC_GO_BIN="$GOBIN" \
    GC_HELM_GOTMP="$GOTMP" GC_SERVICE_STATE_ROOT="$STATE" \
    bash "$ROOT/assets/scripts/gc-helm-svc.sh" --socket /run/helm.sock >/dev/null 2>&1 &
svc_pid=$!
wait "$svc_pid" || true
eq "$(cat "$TMP/case$CASE/svc.pid" 2>/dev/null || true)" "$svc_pid" \
    "(EXEC) the launcher execs the binary, so SIGTERM reaches the Go process"

# The isolation is load-bearing, so it is asserted rather than assumed. If a
# future edit drops the strip above, this fails in the suite instead of being
# discovered as a replaced production binary.
[ -z "${GC_CITY:-}${GC_CITY_PATH:-}${GC_CITY_ROOT:-}${GC_SERVICE_STATE_ROOT:-}" ] \
    && ok "(ISOLATION) the ambient city is stripped for the whole suite" \
    || bad "(ISOLATION) a city env var survived — cases can reach the live service root"
case "$SAFE_NAME" in
    helm) bad "(ISOLATION) the fallback cases build under the REAL service name" ;;
    *)    ok "(ISOLATION) fallback cases build under a sacrificial service name" ;;
esac

echo ""
echo "helm build/start split: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ] || exit 1
