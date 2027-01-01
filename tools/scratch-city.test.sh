#!/usr/bin/env bash
# scratch-city.test.sh — tools/scratch-city.sh, the throwaway city a check runs
# the real gc in.
#
# Asserted here:
#   - usage: no verb, an unknown verb, a bad name, a bad --store, --ref with
#     --pack, run without a command and a verb with no NAME exit 2;
#   - new builds the city in a directory of its own under the parent, runs
#     gc init with --no-start on the minimal template and an unsplit store,
#     drops the template's mayor, imports the pack at the city's level, gives
#     the city a socket of its own and the legacy reconciler, patches each
#     agent with no start command of its own onto the stand-in but those
#     --model names, gives those the account's HOME, and skips each order but
#     those --order names;
#   - every gc call gets the city's own HOME, GC_HOME, TMPDIR, tmux and Dolt
#     directories, and none of the caller's TMUX, session, city, store,
#     credential or SSH variables, with --model too; --store file passes
#     GC_BEADS=file;
#   - --ref archives the tree at REF, --pack takes a directory with a
#     pack.toml, --rig makes a rig repository and adds it from the city's
#     directory, --gctk builds gctk from the pack into the city;
#   - a failed build, at gc init, an unknown --model or an unknown --order,
#     exits 1 and leaves no directory; an existing NAME is refused untouched;
#   - start runs gc start on the city, from the city's directory and under its
#     environment, and a gc start that fails fails it with the end of its log;
#   - run runs its command in the city's environment with GC_CITY and
#     GC_CITY_PATH set, in the city or a rig's checkout, with its exit status;
#   - list shows each city, started or built, with its processes, and a city
#     whose directory is gone while a process names it;
#   - stop and rm run gc stop, gc supervisor stop for a started city and bd
#     dolt stop in each bd store; kill a process whose command line or
#     environment names the city; spare the shell they run under and the ps
#     they run, which name the city when they run inside it; remove a
#     launchd unit that names the city and keep one that does not; exit 1 and
#     keep the directory while a process survives; refuse a directory outside
#     the parent or one the script did not make;
#   - with the real gc that RUN_TESTS_GC_BIN names, a city on bd's store is
#     built, holds a bead, and is removed with no process left naming it.
#
# Hermetic: runs a copy of scratch-city.sh in a throwaway git repository that
# stands in for the pack's checkout, under a parent directory of its own, with
# stand-ins for gc, bd, launchctl, go and ps that log each call. The
# stand-ins write their logs to fixed paths, because each city command runs
# under env -i. The gc is this suite's own, not the compiled fake gc: the
# script's gc calls build and run a city, such as gc init, gc rig add and gc
# start, which the fake, a model of the bead store, does not answer,
# and the real-gc case holds the script to gc itself. The real-gc case skips when RUN_TESTS_GC_BIN names no gc, as in
# CI, or when no bd and dolt are on PATH beneath the test floor.

set -u

HERE="$(cd "$(dirname "$0")" && pwd)"
SRC="$(cd "$HERE/.." && pwd)"

# shellcheck source=../assets/scripts/test-harness.sh
. "$HERE/../assets/scripts/test-harness.sh"   # its assertions only
PASS=0; FAIL=0
ok()  { PASS=$((PASS + 1)); printf '  ok    %s\n' "$1"; }
bad() { FAIL=$((FAIL + 1)); printf '  FAIL  %s\n        %s\n' "$1" "$2"; }
eq()  { if [ "$1" = "$2" ]; then ok "$3"; else bad "$3" "got '$1' want '$2'"; fi; }
has() { if contains "$1" "$2"; then ok "$3"; else bad "$3" "missing '$2' in: $1"; fi; }
lacks() { if contains "$1" "$2"; then bad "$3" "unexpected '$2' in: $1"; else ok "$3"; fi; }

TMP="$(mktemp -d "${TMPDIR:-/tmp}/scratch-city-test.XXXXXX")" || { echo "cannot mktemp"; exit 1; }
TMP="$(cd "$TMP" && pwd -P)" || { echo "cannot resolve the temp dir"; exit 1; }
HOLDERS=()
cleanup() {
  local p
  for p in ${HOLDERS[@]+"${HOLDERS[@]}"}; do kill -KILL "$p" 2>/dev/null; done
  [ -f "$TMP/stub/supervisor.pid" ] && kill -KILL "$(cat "$TMP/stub/supervisor.pid")" 2>/dev/null
  rm -rf "$TMP"
}
trap cleanup EXIT

# The pack's checkout: a repository of two commits holding the script.
REPO=$TMP/repo
mkdir -p "$REPO/tools"
cp "$SRC/tools/scratch-city.sh" "$REPO/tools/scratch-city.sh"
printf '[pack]\nname = "gc-toolkit"\nschema = 2\n' > "$REPO/pack.toml"
gitc() { git -C "$REPO" -c user.name=sc-test -c user.email=sc-test@example.invalid -c commit.gpgsign=false "$@"; }
gitc init -q
printf 'one\n' > "$REPO/marker"
gitc add -A && gitc commit -q -m one
printf 'two\n' > "$REPO/marker"
gitc add -A && gitc commit -q -m two
SC=$REPO/tools/scratch-city.sh

STUB=$TMP/stub
mkdir -p "$STUB/bin" "$TMP/acct/Library/LaunchAgents"
mkfifo "$STUB/fifo"
LOG=$STUB/calls

# gc: each call logs its arguments, working directory and environment, and
# answers as the real gc does for the calls the script makes. Its config and
# order answers are sampled from the real gc's for a city that imports the
# pack, with the fields the script reads.
cat > "$STUB/bin/gc" <<EOF
#!/bin/bash
S=$STUB
n=\$(( \$(cat "\$S/n" 2>/dev/null || echo 0) + 1 )); echo "\$n" > "\$S/n"
printf 'gc %s | cwd=%s\n' "\$*" "\$PWD" >> "\$S/calls"
env | sort > "\$S/env.\$n"
city=""
[ "\${1:-}" = --city ] && { city=\$2; shift 2; }
case "\$1 \${2:-}" in
  "init --no-start")
    [ -f "\$S/init-fails" ] && { echo "gc init: refused" >&2; exit 1; }
    d=\${@: -1}
    mkdir -p "\$d/agents/mayor" "\$d/.gc"
    if [ "\${GC_BEADS:-}" = file ]; then echo '{}' > "\$d/.gc/beads.json"; else mkdir -p "\$d/.beads"; fi
    printf '[workspace]\nprovider = "claude"\n\n[providers]\n[providers.claude]\nbase = "builtin:claude"\nready_delay_ms = 0\n' > "\$d/city.toml"
    printf '[pack]\nname = "x"\nschema = 2\n\n[imports]\n[imports.core]\nsource = "core"\n\n[[named_session]]\ntemplate = "mayor"\nmode = "always"\n' > "\$d/pack.toml"
    # The store's Dolt, which a stop ends.
    if [ "\${GC_BEADS:-}" != file ]; then
      ( exec perl -e 'sleep 300' "\$d/.beads/dolt" ) </dev/null >/dev/null 2>&1 &
      echo \$! >> "\$S/dolt.pids"
    fi ;;
  "config show")
    case "\${3:-}" in
      --validate) [ -f "\$S/validate-fails" ] && exit 1; exit 0 ;;
    esac
    cd='{{.GCBin}} convoy control --serve --follow '"'"'{{.Agent}}'"'"''
    printf '{"config":{"Agents":['
    printf '{"Dir":"","Name":"dog","StartCommand":""},{"Dir":"","Name":"control-dispatcher","StartCommand":"%s"},' "\$cd"
    printf '{"Dir":"","Name":"mayor","StartCommand":""},{"Dir":"","Name":"mechanik","StartCommand":""}'
    if grep -q '^name = "probe"' "\$city/city.toml" 2>/dev/null; then
      printf ',{"Dir":"probe","Name":"control-dispatcher","StartCommand":"%s"},{"Dir":"probe","Name":"witness","StartCommand":""},{"Dir":"probe","Name":"polecat","StartCommand":""}' "\$cd"
    fi
    printf ']}}\n'
    echo "gc config: a warning on stderr" >&2 ;;
  "order list")
    printf '{"city_name":"x","ok":true,"orders":[{"name":"dolt-health","scoped_name":"dolt-health"},{"name":"actions-track","scoped_name":"actions-track:rig:probe"},{"name":"scratch-reap","scoped_name":"scratch-reap"}]}\n' ;;
  "rig add")
    rig=""; prev=""
    for a in "\$@"; do [ "\$prev" = --name ] && rig=\$a; prev=\$a; done
    mkdir -p "\$3/.beads"
    printf '\n[[rigs]]\nname = "%s"\nprefix = "zq"\n' "\$rig" >> "\$city/city.toml" ;;
  "start "*)
    [ -f "\$S/start-fails" ] && { echo "gc start: startup did not complete" >&2; exit 1; }
    printf '[[cities]]\n  path = "%s"\n' "\$2" > "\$GC_HOME/cities.toml"
    if ! kill -0 "\$(cat "\$S/supervisor.pid" 2>/dev/null)" 2>/dev/null; then
      # One process whose environment ps shows, as the real supervisor's.
      ( exec "$BASH" -c 'read -r -t 300 x <> "\$0"' "\$S/fifo" ) </dev/null >/dev/null 2>&1 &
      echo \$! > "\$S/supervisor.pid"
      echo "Supervisor started (PID \$!)"
    fi
    echo "City started under supervisor." ;;
  "supervisor status")
    p=\$(cat "\$S/supervisor.pid" 2>/dev/null)
    kill -0 "\$p" 2>/dev/null && { echo "Supervisor is running (PID \$p)"; exit 0; }
    echo "Supervisor is not running"; exit 1 ;;
  "supervisor stop")
    p=\$(cat "\$S/supervisor.pid" 2>/dev/null)
    kill -0 "\$p" 2>/dev/null || { echo "gc supervisor stop: supervisor is not running" >&2; exit 1; }
    kill "\$p"; rm -f "\$S/supervisor.pid"; echo "Supervisor stopped." ;;
  "stop "*)
    [ -f "\$S/stop-leaves" ] && exit 0
    for p in \$(cat "\$S/dolt.pids" 2>/dev/null); do kill -KILL "\$p" 2>/dev/null; done; : > "\$S/dolt.pids" ;;
esac
exit 0
EOF
for t in bd launchctl go; do
  cat > "$STUB/bin/$t" <<EOF
#!/bin/bash
printf '%s %s | cwd=%s\n' "$t" "\$*" "\$PWD" >> "$STUB/calls"
case "$t \$*" in
  "go build -o "*) mkdir -p "\$(dirname "\$3")" && printf 'gctk\n' > "\$3" ;;
esac
exit 0
EOF
done
# ps: the real ps, and with a ghost file, one more process that names a city
# and that no kill ends, since no system assigns its pid. The stand-in runs
# under this suite's bash, whose environment ps shows on macOS, as Linux shows
# every process's, so the script's own ps names a city when the script runs
# in a shell inside it.
cat > "$STUB/bin/ps" <<EOF
#!$BASH
/bin/ps "\$@"
rc=\$?
if [ -f "$STUB/ghost" ] && [ "\$*" = "axwwe -o pid=,ppid=,uid=,command=" ]; then
  printf '999999999 1 %s /fake/survivor %s\n' "\$(id -u)" "\$(cat "$STUB/ghost")"
fi
exit \$rc
EOF
chmod +x "$STUB/bin/"*
: > "$LOG"

export PATH="$STUB/bin:$PATH"
export SCRATCH_CITY_PARENT=$TMP/parent SCRATCH_CITY_ACCOUNT_HOME=$TMP/acct
# The caller's own session, city and credentials, none of which may reach a city.
export TMUX=/tmp/tmux-0/live,1,0 GC_SESSION_ID=caller-session GC_CITY_PATH=/live/city \
  GC_CITY=/live/city BEADS_DIR=/live/.beads OPENAI_API_KEY=sk-caller SSH_AUTH_SOCK=/tmp/agent.sock
unset GC_BIN
PARENT=$TMP/parent

envof() { cat "$STUB/env.$(grep -c '^gc ' "$LOG")"; }       # the env of the last gc call
lastgc() { grep '^gc ' "$LOG" | tail -1; }
reset_log() { : > "$LOG"; rm -f "$STUB"/env.* "$STUB/n"; }
hold() { "$@" </dev/null >/dev/null 2>&1 & HOLDERS+=("$!"); LAST_HOLDER=$!; disown "$!" 2>/dev/null; }
# A process that waits on a FIFO is one process, with no child a kill would
# orphan, and bash shows its environment on macOS, where Apple's own binaries
# show none.
mkfifo "$TMP/fifo"

echo "── usage ──"
OUT=$("$SC" 2>&1); RC=$?
eq "$RC" 2 "no verb exits 2"; has "$OUT" "scratch-city.sh new" "and prints the usage"
OUT=$("$SC" help); eq "$?" 0 "help exits 0"; has "$OUT" "What the teardown does not reach" "help says what the teardown leaves"
OUT=$("$SC" frob 2>&1); eq "$?" 2 "an unknown verb exits 2"
OUT=$("$SC" new Bad_Name 2>&1); eq "$?" 2 "a name with capitals or underscores exits 2"
OUT=$("$SC" new c1 --store dolt 2>&1); eq "$?" 2 "--store takes bd or file"
OUT=$("$SC" new c1 --ref HEAD --pack "$REPO" 2>&1); eq "$?" 2 "--ref with --pack exits 2"
OUT=$("$SC" new c1 --rig 'a b' 2>&1); eq "$?" 2 "a bad rig name exits 2"
OUT=$("$SC" run c1 2>&1); eq "$?" 2 "run without a command exits 2"
OUT=$("$SC" stop 2>&1); eq "$?" 2 "stop without a NAME exits 2"
OUT=$("$SC" rm 'x y' 2>&1); eq "$?" 2 "rm of a name no city can have exits 2"
eq "$(grep -c . "$LOG")" 0 "no usage error ran anything"
[ ! -e "$PARENT" ] && ok "no usage error made the parent" || bad "no usage error made the parent" "it exists"

echo "── new: a city with a rig, on bd's store ──"
OUT=$("$SC" new c1 --rig probe --order actions-track 2>&1); RC=$?
eq "$RC" 0 "new exits 0"
ROOT=$PARENT/c1 CITY=$PARENT/c1/city
has "$OUT" "built c1 in $ROOT" "it names the city's directory"
has "$OUT" "never started" "and says it is not started"
INIT=$(grep '^gc init' "$LOG")
has "$INIT" "init --no-start --template minimal --storage single" "gc init leaves it unstarted, on the minimal template's unsplit store"
has "$INIT" "--name c1 --prefix sc $CITY" "and names the city"
has "$INIT" "cwd=$ROOT" "and runs in the city's own directory"
ENV1=$(cat "$STUB/env.1")
has "$ENV1" "HOME=$ROOT/home" "its HOME is the city's own"
has "$ENV1" "GC_HOME=$ROOT/gc-home" "so is its GC_HOME"
has "$ENV1" "GC_ISOLATED=1" "GC_ISOLATED asks Gas City for a port of the city's own"
has "$ENV1" "GC_SUPERVISOR_ISOLATED_HOME=1" "a HOME of its own opts into a bare supervisor"
has "$ENV1" "TMPDIR=$ROOT/tmp" "its TMPDIR is the city's"
has "$ENV1" "TMUX_TMPDIR=$ROOT/tmux" "its tmux sockets are the city's"
has "$ENV1" "DOLT_ROOT_PATH=$ROOT/dolt-root" "its Dolt config is the city's"
has "$ENV1" "GIT_CONFIG_GLOBAL=$ROOT/gitconfig" "its git config is the city's"
has "$ENV1" "PATH=$ROOT/bin:" "its own bin comes first on PATH"
for v in TMUX GC_SESSION_ID GC_CITY_PATH GC_CITY BEADS_DIR OPENAI_API_KEY SSH_AUTH_SOCK; do
  lacks "$ENV1" "$v=" "the caller's $v does not reach it"
done
[ -x "$ROOT/bin/launchctl" ] && ! "$ROOT/bin/launchctl" load x 2>/dev/null && ok "its launchctl stand-in exits 1" \
  || bad "its launchctl stand-in exits 1" "missing or exit 0"
[ -x "$ROOT/bin/stand-in" ] && ok "it writes the stand-in" || bad "it writes the stand-in" "missing"
eq "$(readlink "$ROOT/bin/gc")" "$STUB/bin/gc" "its gc is the caller's gc"
TOML=$(cat "$CITY/city.toml"); PACKTOML=$(cat "$CITY/pack.toml")
lacks "$PACKTOML" 'template = "mayor"' "the template's mayor session is dropped"
[ ! -e "$CITY/agents/mayor" ] && ok "and so is its agent" || bad "and so is its agent" "agents/mayor exists"
has "$PACKTOML" "[imports.gc-toolkit]
source = \"$REPO\"" "the pack is imported at the city's level, from the checkout"
has "$TOML" '[providers.codex]' "the codex provider is declared"
has "$TOML" '[providers.gemini]' "the gemini provider is declared"
has "$TOML" 'socket = "scratch-c1"' "the city's tmux socket is named for it"
has "$TOML" 'session_reconciler = "legacy"' "the city runs the legacy reconciler"
for a in '""|dog' '""|mayor' '""|mechanik' '"probe"|witness' '"probe"|polecat'; do
  d=${a%%|*} n=${a#*|}
  has "$TOML" "dir = $d
name = \"$n\"
start_command = \"$ROOT/bin/stand-in\"" "agent $n ($d) runs the stand-in"
done
lacks "$TOML" 'name = "control-dispatcher"' "an agent with a start command of its own keeps it"
has "$TOML" 'skip = ["dolt-health", "scratch-reap"]' "every order but the one --order names is skipped"
has "$(grep '^gc --city .* rig add' "$LOG")" "rig add $ROOT/rigs/probe --name probe --include gc-toolkit=$REPO --default-branch main | cwd=$CITY" \
  "the rig is added from the city's directory and imports the pack"
eq "$(git -C "$ROOT/rigs/probe" log --format=%s 2>/dev/null)" "a scratch rig" "the rig is a repository of one commit"
RIGHEAD=$(git -C "$ROOT/rigs/probe" rev-parse HEAD 2>/dev/null)
[ -n "$RIGHEAD" ] && [ "$(git -C "$ROOT/rigs/probe" rev-parse origin/main 2>/dev/null)" = "$RIGHEAD" ] \
  && ok "pushed to an origin of its own" || bad "pushed to an origin of its own" "origin/main is not HEAD ${RIGHEAD:-(no HEAD)}"
grep -q '^gc --city .* config show --validate' "$LOG" && ok "the patched config is validated" || bad "the patched config is validated" "no call"
OUT=$("$SC" new c1 2>&1); RC=$?
eq "$RC" 1 "an existing name is refused"; has "$OUT" "exists already" "and says so"
[ -f "$CITY/city.toml" ] && ok "and the city is untouched" || bad "and the city is untouched" "city.toml is gone"

echo "── the stand-in ──"
wait_for() {   # wait_for FILE TEXT: up to 5 seconds for FILE to hold TEXT
  for _ in $(seq 50); do contains "$(cat "$1" 2>/dev/null)" "$2" && return 0; sleep 0.1; done
  return 1
}
SILOG=$ROOT/log/sessions/probe_witness.log
mkfifo "$TMP/si-in"
# A pane's process gets SIGINT at its default, which a background job does not.
( GC_SESSION_NAME=probe/witness exec perl -e '$SIG{INT} = "DEFAULT"; exec @ARGV' "$ROOT/bin/stand-in" < "$TMP/si-in" ) &
SI=$!
# Read and write, so a write never blocks or meets a closed pipe.
exec 7<> "$TMP/si-in"
wait_for "$SILOG" "start pid=$SI" && ok "it logs its start, to a log named for its session" \
  || bad "it logs its start, to a log named for its session" "$(cat "$SILOG" 2>&1)"
printf 'first line\n' >&7
wait_for "$SILOG" "typed: first line" && ok "it logs a line typed into it" || bad "it logs a line typed into it" "$(cat "$SILOG")"
kill -INT "$SI"
wait_for "$SILOG" "interrupted" && ok "it logs a C-c" || bad "it logs a C-c" "$(cat "$SILOG")"
printf 'second line\n' >&7
wait_for "$SILOG" "typed: second line" && ok "and reads on after it" || bad "and reads on after it" "$(cat "$SILOG")"
exec 7>&-
wait "$SI"; eq "$?" 0 "it ends when its input closes"
has "$(cat "$SILOG")" "stdin closed" "and logs it"

echo "── run ──"
OUT=$("$SC" run c1 -- sh -c 'pwd; env'); RC=$?
eq "$RC" 0 "run exits with its command's status"
eq "$(printf '%s\n' "$OUT" | head -1)" "$CITY" "it runs in the city's directory"
has "$OUT" "GC_CITY=$CITY" "with GC_CITY naming the city"
has "$OUT" "GC_CITY_PATH=$CITY" "and GC_CITY_PATH"
has "$OUT" "HOME=$ROOT/home" "under the city's HOME"
lacks "$OUT" "TMUX=" "and none of the caller's TMUX"
lacks "$OUT" "GC_SESSION_ID=caller" "or session"
"$SC" run c1 -- sh -c 'exit 7'; eq "$?" 7 "a failing command's status comes back"
eq "$("$SC" run c1 --rig probe -- pwd)" "$ROOT/rigs/probe" "--rig runs in the rig's checkout"
OUT=$("$SC" run c1 --rig nosuch -- pwd 2>&1); eq "$?" 1 "an unknown rig fails"
OUT=$("$SC" run c9 -- pwd 2>&1); eq "$?" 1 "an unknown city fails"

echo "── list, start ──"
OUT=$("$SC" list)
has "$OUT" "c1             built" "list shows the city built"
reset_log
OUT=$("$SC" start c1 --timeout 20 2>&1); RC=$?
eq "$RC" 0 "start exits 0"
has "$OUT" "started c1" "it says the city started"
has "$OUT" "log:     $ROOT/gc-home/supervisor.log" "and where the supervisor logs"
has "$(grep '^gc start' "$LOG")" "gc start $CITY | cwd=$ROOT" "gc start runs on the city, from its directory"
ENVS=$(envof)
has "$ENVS" "HOME=$ROOT/home" "under the city's HOME"
has "$ENVS" "GC_SUPERVISOR_ISOLATED_HOME=1" "which keeps gc from installing a service unit"
has "$ENVS" "GC_HOME=$ROOT/gc-home" "and the city's GC_HOME"
SUP=$(cat "$STUB/supervisor.pid")
kill -0 "$SUP" 2>/dev/null && ok "the supervisor runs" || bad "the supervisor runs" "pid $SUP is gone"
OUT=$("$SC" list); has "$OUT" "c1             started" "list shows it started, by gc supervisor status"

echo "── stop: a started city ──"
printf '<plist><string>GC_HOME=%s/gc-home</string></plist>\n' "$ROOT" > "$TMP/acct/Library/LaunchAgents/scratch.plist"
printf '<plist><string>GC_HOME=/elsewhere</string></plist>\n' > "$TMP/acct/Library/LaunchAgents/other.plist"
hold perl -e 'sleep 300' "$ROOT/tmp/leaked-by-argv"; BYARGV=$LAST_HOLDER
hold env "LEAKED=$ROOT/tmp" bash -c 'read -r -t 300 x <> "$0"' "$TMP/fifo"; BYENV=$LAST_HOLDER
reset_log
OUT=$("$SC" stop c1 2>&1); RC=$?
eq "$RC" 0 "stop exits 0"
has "$(cat "$LOG")" "gc stop $CITY" "gc stop runs on the city"
has "$(cat "$LOG")" "gc supervisor stop --wait" "and gc supervisor stop"
has "$(grep '^bd dolt stop' "$LOG" | head -1)" "cwd=$CITY" "bd dolt stop runs in the city's store"
has "$(grep '^bd dolt stop' "$LOG" | tail -1)" "cwd=$ROOT/rigs/probe" "and in the rig's"
kill -0 "$SUP" 2>/dev/null && bad "the supervisor is gone" "pid $SUP runs" || ok "the supervisor is gone"
has "$OUT" "killed $BYARGV" "a process whose command line names the city is killed"
has "$OUT" "killed $BYENV" "so is one whose environment does"
kill -0 "$BYARGV" 2>/dev/null && bad "and it is gone" "pid $BYARGV runs" || ok "and it is gone"
[ ! -e "$TMP/acct/Library/LaunchAgents/scratch.plist" ] && ok "a launchd unit naming the city is removed" \
  || bad "a launchd unit naming the city is removed" "it is there"
[ -e "$TMP/acct/Library/LaunchAgents/other.plist" ] && ok "one naming another directory stays" \
  || bad "one naming another directory stays" "it is gone"
has "$(grep '^launchctl' "$LOG")" "bootout gui/$(id -u) $TMP/acct/Library/LaunchAgents/scratch.plist" "the unit is booted out first"
has "$OUT" "no process names $ROOT" "it says nothing names the city"
[ -f "$CITY/city.toml" ] && ok "stop keeps the city's files" || bad "stop keeps the city's files" "gone"

echo "── rm ──"
mkdir -p "$TMP/elsewhere" && : > "$TMP/elsewhere/.scratch-city"
OUT=$("$SC" rm "$TMP/elsewhere" 2>&1); RC=$?
eq "$RC" 1 "rm of a directory outside the parent is refused"
has "$OUT" "is not a city directory under $PARENT" "and says why"
[ -e "$TMP/elsewhere/.scratch-city" ] && ok "and leaves it" || bad "and leaves it" "it was touched"
mkdir -p "$PARENT/plain"
OUT=$("$SC" rm plain 2>&1); RC=$?
eq "$RC" 1 "rm of a directory the script did not make is refused"
[ -d "$PARENT/plain" ] && ok "and leaves it" || bad "and leaves it" "it is gone"
printf '%s/tmp/ghost\n' "$ROOT" > "$STUB/ghost"
OUT=$("$SC" rm c1 2>&1); RC=$?
rm -f "$STUB/ghost"
eq "$RC" 1 "rm exits 1 while a process that names the city survives"
has "$OUT" "/fake/survivor" "and names it"
[ -d "$ROOT" ] && ok "and keeps the directory" || bad "and keeps the directory" "it is gone"
OUT=$(bash -c "cd '$CITY' && '$SC' rm '$ROOT'; echo \"rc=\$?\"; echo caller-alive" 2>&1)
has "$OUT" "rc=0" "rm by path exits 0 once nothing survives, sparing the ps it runs inside the city"
has "$OUT" "caller-alive" "and spares the shell it runs under, which names the city"
[ ! -e "$ROOT" ] && ok "the directory is gone" || bad "the directory is gone" "it exists"

echo "── list: a city whose directory is gone ──"
hold perl -e 'sleep 300' "$PARENT/ghostcity/city/.beads/dolt"; GHOST=$LAST_HOLDER
OUT=$("$SC" list)
has "$OUT" "ghostcity      gone     1" "list shows a city whose directory is gone and what names it"
OUT=$("$SC" rm ghostcity 2>&1); RC=$?
eq "$RC" 0 "rm of a gone city kills what names it"
kill -0 "$GHOST" 2>/dev/null && bad "and it is gone" "pid $GHOST runs" || ok "and it is gone"

echo "── new: --ref, --model, --store file, --gctk ──"
reset_log
OUT=$("$SC" new c2 --ref HEAD~1 --model gc-toolkit.mechanik --store file --gctk 2>&1); RC=$?
eq "$RC" 0 "new exits 0"
ROOT=$PARENT/c2 CITY=$PARENT/c2/city
eq "$(cat "$ROOT/pack/marker" 2>/dev/null)" one "--ref archives the tree at REF"
has "$(cat "$CITY/pack.toml")" "source = \"$ROOT/pack\"" "and the city imports that tree"
ENV1=$(cat "$STUB/env.1")
has "$ENV1" "HOME=$ROOT/home" "with --model the city keeps its own HOME"
lacks "$ENV1" "OPENAI_API_KEY" "and none of the caller's credentials"
has "$ENV1" "GC_BEADS=file" "--store file uses Gas City's file store"
has "$ENV1" "GC_DOLT=skip" "with no Dolt"
TOML=$(cat "$CITY/city.toml")
has "$TOML" "dir = \"\"
name = \"mechanik\"
env = { HOME = \"$TMP/acct\" }" "the agent --model names runs its provider under the account's HOME"
lacks "$TOML" "name = \"mechanik\"
start_command" "and not the stand-in"
has "$TOML" 'name = "dog"' "another still runs the stand-in"
has "$(grep '^go build' "$LOG")" "go build -o $CITY/.gc/services/gctk/bin/gctk ./services/gctk/cmd/gctk | cwd=$ROOT/pack" \
  "--gctk builds gctk from the pack into the city"
has "$OUT" "on their own provider, under HOME=$TMP/acct: gc-toolkit.mechanik" "new says which agents run their provider, and under which HOME"
reset_log
OUT=$("$SC" rm c2 2>&1); RC=$?
eq "$RC" 0 "rm exits 0"
has "$(cat "$LOG")" "gc stop $CITY" "rm runs gc stop on it"
lacks "$(cat "$LOG")" "bd dolt stop" "a file store needs no bd dolt stop"
lacks "$(cat "$LOG")" "supervisor stop" "and a city never started no supervisor stop"

echo "── new: a build that fails is torn down ──"
for c in "--model nosuch|no agent nosuch" "--model probe/witness|no agent probe/witness" "--order nosuch|no order nosuch"; do
  args=${c%%|*} want=${c#*|}
  # shellcheck disable=SC2086 # the case's arguments split on purpose
  OUT=$("$SC" new c3 $args 2>&1); RC=$?
  eq "$RC" 1 "new $args exits 1"
  has "$OUT" "$want" "and names what it could not find"
  [ ! -e "$PARENT/c3" ] && ok "and leaves no directory" || bad "and leaves no directory" "c3 exists"
done
: > "$STUB/init-fails"
OUT=$("$SC" new c3 2>&1); RC=$?
rm -f "$STUB/init-fails"
eq "$RC" 1 "a failed gc init exits 1"; has "$OUT" "failed at gc init" "and says where"
[ ! -e "$PARENT/c3" ] && ok "and leaves no directory" || bad "and leaves no directory" "c3 exists"
OUT=$("$SC" new c4 --pack "$TMP/elsewhere" 2>&1); eq "$?" 1 "--pack of a directory with no pack.toml fails"
OUT=$("$SC" new c4 --ref nosuch 2>&1); eq "$?" 1 "--ref of no commit fails"

echo "── start: a gc start that fails ──"
"$SC" new c5 >/dev/null 2>&1
: > "$STUB/start-fails"
OUT=$("$SC" start c5 --timeout 20 2>&1); RC=$?
rm -f "$STUB/start-fails"
eq "$RC" 1 "start fails when gc start does"
has "$OUT" "gc start of c5 failed (exit 1)" "and says so"
has "$OUT" "startup did not complete" "with the end of its log"
has "$OUT" "rm c5\" ends it" "and how to end the city"
"$SC" rm c5 >/dev/null 2>&1; eq "$?" 0 "rm removes it"

echo "── a city on bd's store, with the real gc ──"
REAL_GC="${RUN_TESTS_GC_BIN:-}"
FLOOR=$SRC/tools/test-floor
real_tool() {
  local IFS=: d
  for d in $PATH; do
    case $d in "$STUB/bin" | "$FLOOR" | "$FLOOR"/*) continue ;; esac
    [ -x "$d/$1" ] && { printf '%s\n' "$d"; return 0; }
  done
  return 1
}
if [ -z "$REAL_GC" ] || [ ! -x "$REAL_GC" ]; then
  printf '  SKIP  RUN_TESTS_GC_BIN names no gc, so no real city was built\n'
elif ! BD_DIR=$(real_tool bd) || ! DOLT_DIR=$(real_tool dolt); then
  printf '  SKIP  no bd and dolt beneath the test floor, so no real city was built\n'
else
  mkdir -p "$TMP/real"
  REALP=$(cd "$TMP/real" && pwd -P)
  OUT=$(PATH="$BD_DIR:$DOLT_DIR:$PATH" SCRATCH_CITY_PARENT=$REALP "$SC" new real1 --gc "$REAL_GC" 2>&1); RC=$?
  eq "$RC" 0 "the real gc builds a city"
  if [ "$RC" != 0 ]; then
    printf '%s\n' "$OUT" | tail -20
  else
    OUT=$(PATH="$BD_DIR:$DOLT_DIR:$PATH" SCRATCH_CITY_PARENT=$REALP "$SC" run real1 -- gc bd create "a bead" --json 2>&1)
    has "$OUT" '"id": "sc-' "its bd store takes a bead"
    OUT=$(PATH="$BD_DIR:$DOLT_DIR:$PATH" SCRATCH_CITY_PARENT=$REALP "$SC" rm real1 2>&1); RC=$?
    eq "$RC" 0 "rm removes it"
    has "$OUT" "no process names $REALP/real1" "and says nothing names it"
    lacks "$OUT" "killed" "Gas City's own stop left nothing to kill"
    LEFT=$(/bin/ps axwwe -o pid=,command= | grep -F "$REALP/real1" | grep -v -F -e 'grep -F' | grep -c .)
    eq "$LEFT" 0 "no process names the city afterwards"
  fi
fi

printf '\n%d passed, %d failed\n' "$PASS" "$FAIL"
[ "$FAIL" -eq 0 ]
