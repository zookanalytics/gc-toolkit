#!/usr/bin/env bash
# scratch-city.sh — a throwaway Gas City city for a check that runs the real gc,
# kept apart from the live city, and a teardown that leaves none of it running.
# `scratch-city.sh help` prints its use.
#
# The script composes Gas City's own commands and settings. What it adds is the
# order they run in, the isolation every command gets, and a teardown that
# checks its own result:
#
#   - Every command runs under `env -i` with a short list of the caller's
#     variables, as Gas City's acceptance harness builds its environment
#     (test/acceptance/helpers/env.go, NewEnv): its own GC_HOME, HOME, TMPDIR,
#     TMUX_TMPDIR and a seeded DOLT_ROOT_PATH, launchctl and systemctl stubs
#     that exit 1 first on PATH, and a global git config of its own. The
#     caller's TMUX, session, city, rig, store and credential variables never
#     reach it.
#   - GC_ISOLATED=1 makes Gas City write a free port into the city's
#     supervisor.toml the first time it reads that file
#     (internal/supervisor/config.go, seedIsolatedSupervisorConfig), so no gc
#     call in a scratch city reaches the live supervisor's port.
#   - With a HOME other than the account's, GC_SUPERVISOR_ISOLATED_HOME=1 and
#     the city's own GC_HOME, gc start forks a supervisor outside the service
#     manager and installs no unit (cmd/gc/cmd_supervisor_lifecycle.go,
#     ensureSupervisorRunning and supervisorIsolatedHome).
#   - An agent --model names gets the account's HOME through its patch's env,
#     where its provider finds its login, and no other process does. Under the
#     account's HOME a gc start or gc register installs a launchd unit for the
#     city's GC_HOME (ensureSupervisorRunning), and the city cannot stop that
#     agent's session from running one, so the teardown removes a unit that
#     names the city's directory.
#   - gc stop ends the tmux server of the city's socket, and a gc whose TMUX
#     names a server with the city's socket name pins its calls to that server
#     (internal/runtime/tmux/server_socket_probe.go, pinnedServerSocket). The
#     city's socket is named for the city, and TMUX never reaches it.
#   - The v2 session reconciler refuses to boot on the store this script's
#     gc init makes, which has no atomic conditional closer
#     (cmd/gc/city_runtime_v2.go, v2CapabilityRefusal), so a city runs the
#     legacy reconciler, where the live city runs v2.
#   - A process can outlive Gas City's own stops, such as bd's db-proxy-child
#     and its dolt sql-server when nothing ran a stop. The teardown kills every
#     process of the caller's user whose command line or environment names the
#     city's directory, by pid and with SIGKILL, because SIGTERM does not end
#     bd's proxy. It spares itself, the processes it runs under and the ones it
#     runs, such as its ps: each names the city when the script runs in a
#     shell inside it.
#
# A city lives in one directory under $SCRATCH_CITY_PARENT (default
# /tmp/scratch-city-<uid>, resolved to its physical path). The parent's path is
# short, because a Unix socket's path under it must stay within macOS's 104
# bytes. The account's home, where a provider finds its login, is the passwd
# entry's home unless $SCRATCH_CITY_ACCOUNT_HOME names another.
set -uo pipefail

PROG=scratch-city.sh
HERE=$(cd "$(dirname "$0")" && pwd -P)
CHECKOUT=$(cd "$HERE/.." && pwd -P)
STATE_FILE=.scratch-city
BINDING=gc-toolkit

usage() {
  cat <<'EOF'
scratch-city.sh — a throwaway city for a check that runs the real gc

  scratch-city.sh new [NAME] [option...]   build a city, and leave it unstarted
  scratch-city.sh start NAME [--timeout SECS]
                                          start the city with gc start, and give
                                          it SECS to run (default 180)
  scratch-city.sh run NAME [--rig RIG] -- COMMAND [ARG...]
                                          run COMMAND in the city's environment,
                                          in the city's directory or RIG's checkout
  scratch-city.sh list                    each city the script made, and what of
                                          it still runs
  scratch-city.sh stop NAME...            stop everything a city runs, keep its files
  scratch-city.sh rm NAME...              stop a city, then delete it
  scratch-city.sh help                    print this

new's options:
  --ref REF        the pack is this checkout's tree at REF, archived into the city
  --pack DIR       the pack is DIR (default: this checkout's working tree)
  --rig RIG        add a rig RIG, a repository of its own, that imports the pack
                   (repeatable)
  --model AGENT    AGENT runs its own provider, under the account's HOME
                   (repeatable). AGENT is [RIG/]NAME, as in mechanik or
                   probe/witness, and NAME may carry its pack's binding in
                   front, as gc agent list shows it. Every other agent with no
                   start command of its own runs a stand-in that logs its
                   session and each line typed into it, and runs no model.
  --order ORDER    leave ORDER to run (repeatable); every other order is skipped
  --store bd|file  bd's store, as the live city runs (default), or Gas City's
                   file store, which starts no Dolt and which gc bd refuses
  --gc PATH        the gc to run (default: $GC_BIN, else gc on PATH)
  --gctk           build gctk from the pack's tree into the city, where an exec
                   order and the pack's scripts find it

A city is one directory, printed by new and list, that holds the city, its
rigs and its pack, and its own GC_HOME, HOME, TMPDIR, tmux sockets, Dolt config
and logs. The stand-in logs to log/sessions there. Every command the script runs
in a city, run's COMMAND included, starts from an empty environment with a few
of the caller's variables, so no session, city, store or credential of the
caller's reaches it.

An agent --model names runs its provider under the account's HOME, where the
provider finds its login. The providers are the city template's: set command
and option_defaults under [providers.NAME] in the city's city.toml before
start, such as a launcher the live city uses or a cheaper model. Claude Code
can ask whether to trust the agent's new folder before its first turn, with
"No, exit" preselected. A gc that does not recognize the dialog leaves it
unanswered, and the session waits on it: run NAME -- tmux -L scratch-NAME
send-keys -t SESSION Down Enter answers yes.

stop and rm run Gas City's own stops, then kill each process that still names
the city's directory and say what each was, remove each launchd unit that
names it, and exit 1 while anything that names it still runs. rm deletes the
directory only once nothing does.

What the teardown does not reach:
  - A city its caller never tears down keeps running. list shows it, with the
    processes that still name its directory, so a later session can run rm on
    it. On bd's store, a city never started keeps bd's proxy and Dolt for each
    of its stores until bd's idle timeout retires them.
  - A real session's transcripts stay in the Claude projects folder of the
    HOME its provider runs under, in folders named for the city's path.
EOF
}

die() { printf '%s: %s\n' "$PROG" "$*" >&2; exit 1; }
usage_error() {
  printf '%s: %s\n' "$PROG" "$*" >&2
  printf 'Run "%s help" for its use.\n' "$PROG" >&2
  exit 2
}
say() { printf '%s\n' "$*"; }
valid_name() { [[ $1 =~ ^[a-z][a-z0-9-]{0,23}$ ]]; }

# parent [create] sets PARENT to the physical directory that holds the cities.
parent() {
  local p=${SCRATCH_CITY_PARENT:-/tmp/scratch-city-$(id -u)}
  if [ ! -d "$p" ]; then
    [ "${1:-}" = create ] || { PARENT=""; return 0; }
    mkdir -p "$p" && chmod 700 "$p" || die "cannot make $p"
  fi
  PARENT=$(cd "$p" && pwd -P) || die "cannot resolve $p"
  [ -O "$PARENT" ] || die "$PARENT belongs to another user"
  [[ $PARENT =~ ^[A-Za-z0-9_./-]+$ ]] || die "$PARENT holds a character a city's config cannot carry"
}

# locate NAME|PATH sets NAME and ROOT. A path must name a directory directly
# under the parent, so nothing outside it can be stopped or deleted.
locate() {
  local arg=$1 d
  case $arg in
    */*)
      d=$(cd "$arg" 2>/dev/null && pwd -P) || die "$arg is not a directory"
      [ -n "$PARENT" ] && [ "$(dirname "$d")" = "$PARENT" ] \
        || die "$d is not a city directory under ${PARENT:-the scratch-city parent}"
      NAME=$(basename "$d")
      ;;
    *) NAME=$arg ;;
  esac
  valid_name "$NAME" || usage_error "a city's name is a lowercase letter, then letters, digits and dashes: $NAME"
  [ -n "$PARENT" ] || die "no city is named $NAME: the scratch-city parent does not exist"
  ROOT=$PARENT/$NAME
  CITY=$ROOT/city
}

load_state() {
  [ -f "$ROOT/$STATE_FILE" ] || die "$ROOT is not a city this script made"
  S_GC="" S_STORE="" S_PACK="" S_SESSION="" S_CREATED=""
  local k v
  while IFS='=' read -r k v; do
    case $k in
      gc) S_GC=$v ;; store) S_STORE=$v ;; pack) S_PACK=$v ;;
      session) S_SESSION=$v ;; created) S_CREATED=$v ;;
    esac
  done < "$ROOT/$STATE_FILE"
}

account_home() {
  if [ -n "${SCRATCH_CITY_ACCOUNT_HOME:-}" ]; then
    printf '%s\n' "$SCRATCH_CITY_ACCOUNT_HOME"
  else
    perl -e 'print +(getpwuid($<))[7], "\n"'
  fi
}

# city_env sets ENV to the `env -i` prefix every command in the city runs under.
city_env() {
  local v
  ENV=(env -i "PATH=$ROOT/bin:$PATH")
  for v in LANG LC_ALL USER LOGNAME SHELL TERM; do
    [ -n "${!v:-}" ] && ENV+=("$v=${!v}")
  done
  ENV+=("HOME=$ROOT/home" GC_SUPERVISOR_ISOLATED_HOME=1 "GC_HOME=$ROOT/gc-home" GC_ISOLATED=1
    "TMPDIR=$ROOT/tmp" "TMUX_TMPDIR=$ROOT/tmux"
    "XDG_RUNTIME_DIR=$ROOT/run" "DOLT_ROOT_PATH=$ROOT/dolt-root" DOLT_DISABLE_EVENT_FLUSH=1
    "GC_DOLT_INIT_LOCK_DIR=$ROOT/gc-home/dolt-init-locks" BD_DOLT_SHARED_SERVER=false
    BD_DISABLE_METRICS=1 BD_NON_INTERACTIVE=1 "GIT_CONFIG_GLOBAL=$ROOT/gitconfig"
    GIT_CONFIG_NOSYSTEM=1 "GH_CONFIG_DIR=$ROOT/gh" GH_PROMPT_DISABLED=1)
  [ "$S_STORE" = file ] && ENV+=(GC_BEADS=file GC_DOLT=skip)
  return 0
}

LOG=/dev/null
# step DESCRIPTION DIR CMD... runs CMD in DIR under the city's environment,
# appending its output to the city's log.
step() {
  local what=$1 dir=$2; shift 2
  printf '\n== %s (%s)\n' "$what" "$(date -u +%Y-%m-%dT%H:%M:%SZ)" >> "$LOG"
  ( cd "$dir" && exec "${ENV[@]}" "$@" ) >> "$LOG" 2>&1
}

# step_to FILE DESCRIPTION DIR CMD... is step with CMD's standard output kept in
# FILE, for a JSON answer gc's warnings on standard error must not mix into.
step_to() {
  local file=$1 what=$2 dir=$3; shift 3
  printf '\n== %s (%s)\n' "$what" "$(date -u +%Y-%m-%dT%H:%M:%SZ)" >> "$LOG"
  ( cd "$dir" && exec "${ENV[@]}" "$@" ) > "$file" 2>> "$LOG"
}

# bounded SECS CMD... runs CMD and ends it once SECS pass; 124 when it ran out.
# CMD runs in a subshell, and a step's command is that subshell's child, so both
# are ended.
bounded() {
  local secs=$1 pid kids i=0; shift
  "$@" &
  pid=$!
  while kill -0 "$pid" 2>/dev/null; do
    if [ "$i" -ge $((secs * 10)) ]; then
      kids=$(pgrep -P "$pid" | tr '\n' ' ')
      # shellcheck disable=SC2086 # one pid a word
      kill -TERM $kids "$pid" 2>/dev/null; sleep 2
      # shellcheck disable=SC2086
      kill -KILL $kids "$pid" 2>/dev/null
      wait "$pid" 2>/dev/null
      return 124
    fi
    sleep 0.1
    i=$((i + 1))
  done
  wait "$pid"
}

# --- processes that name a city ---------------------------------------------

# Gas City spells /private/tmp and /private/var as /tmp and /var in some paths it
# writes, so a process can name the directory either way.
root_spellings() {
  SPELLINGS=("$1")
  case $1 in /private/tmp/* | /private/var/*) SPELLINGS+=("${1#/private}") ;; esac
}

declare -A PPID_OF=()

# procs reads the process list once. PROCS holds a line "PID PPID UID COMMAND"
# for each process, where COMMAND carries the process's environment wherever ps
# shows one, and PPID_OF maps each pid to its parent's. It fails when the list
# does not hold this script, so a list it could not read never passes for an
# empty one.
procs() {
  local pid ppid
  PROCS=$(ps axwwe -o pid=,ppid=,uid=,command= 2>/dev/null)
  PPID_OF=()
  while read -r pid ppid _; do [ -n "$pid" ] && PPID_OF[$pid]=$ppid; done <<< "$PROCS"
  [ -n "${PPID_OF[$$]:-}" ]
}

# own PID reports whether PID, in the list procs read, is this script, runs it
# or is run by it. Each of those names a city's directory when the script runs
# in a shell inside the city: the shell by its command line or working
# directory, and what the script runs, such as the ps that read the list, by
# the environment it inherits.
own() {
  local p=$1 i
  for ((i = 0; i < 64; i++)); do
    [ "$p" = "$$" ] && return 0
    p=${PPID_OF[$p]:-0}
    [ "$p" -gt 1 ] 2>/dev/null || break
  done
  p=$$
  for ((i = 0; i < 64; i++)); do
    p=${PPID_OF[$p]:-0}
    [ "$p" -gt 1 ] 2>/dev/null || return 1
    [ "$p" = "$1" ] && return 0
  done
  return 1
}

# naming DIR prints "PID COMMAND" for each process of this user whose command
# line or environment names DIR, other than this script's own (own). macOS
# shows no environment for its own binaries, such as /bin/sleep, so it finds
# those by their command lines alone. It fails when procs does.
naming() {
  local dir=$1 uid pid puid rest s hit
  uid=$(id -u)
  root_spellings "$dir"
  procs || return 1
  while read -r pid _ puid rest; do
    [ "$puid" = "$uid" ] || continue
    hit=""
    for s in "${SPELLINGS[@]}"; do
      case "$rest " in *"$s/"* | *"$s "*) hit=1 ;; esac
    done
    [ -n "$hit" ] || continue
    own "$pid" && continue
    printf '%s %s\n' "$pid" "${rest:0:160}"
  done <<< "$PROCS"
}

# sweep DIR kills what still names DIR, twice over for anything a kill set
# off, and prints what survives into SURVIVORS.
sweep() {
  local dir=$1 list pid cmd i
  SURVIVORS=""
  for _ in 1 2; do
    list=$(naming "$dir") || { SURVIVORS="(the process list could not be read)"; return 1; }
    [ -n "$list" ] || return 0
    while read -r pid cmd; do
      kill -KILL "$pid" 2>/dev/null && say "$NAME: killed $pid ${cmd:-(gone)}"
    done <<< "$list"
    for i in 1 2 3 4 5; do
      list=$(naming "$dir") || break
      [ -n "$list" ] || return 0
      sleep 0.4
    done
  done
  SURVIVORS=$(naming "$dir") || SURVIVORS="(the process list could not be read)"
  [ -z "$SURVIVORS" ]
}

# unplist DIR removes each launchd unit in the account's LaunchAgents, and in
# the city's own HOME, that names DIR.
unplist() {
  local dir=$1 f s found
  root_spellings "$dir"
  for f in "$(account_home)"/Library/LaunchAgents/*.plist "$dir"/home/Library/LaunchAgents/*.plist; do
    [ -f "$f" ] || continue
    found=""
    for s in "${SPELLINGS[@]}"; do grep -q -F -e "$s/" "$f" 2>/dev/null && found=1; done
    [ -n "$found" ] || continue
    if command -v launchctl >/dev/null 2>&1; then
      launchctl bootout "gui/$(id -u)" "$f" >/dev/null 2>&1
    fi
    rm -f -- "$f" && say "$NAME: removed launchd unit $f"
  done
  return 0
}

# supervisor_runs reports whether the city's supervisor runs, by gc's own
# status, under the city's environment.
supervisor_runs() {
  ( cd "$ROOT" && exec "${ENV[@]}" gc supervisor status ) >/dev/null 2>&1
}

# --- new ----------------------------------------------------------------------

cmd_new() {
  local name="" ref="" pack="" store=bd gc_bin="" gctk="" rigs=() models=() orders=()
  while [ $# -gt 0 ]; do
    case $1 in
      --ref) [ $# -ge 2 ] || usage_error "--ref needs a ref"; ref=$2; shift 2 ;;
      --pack) [ $# -ge 2 ] || usage_error "--pack needs a directory"; pack=$2; shift 2 ;;
      --rig) [ $# -ge 2 ] || usage_error "--rig needs a name"; rigs+=("$2"); shift 2 ;;
      --model) [ $# -ge 2 ] || usage_error "--model needs an agent"; models+=("$2"); shift 2 ;;
      --order) [ $# -ge 2 ] || usage_error "--order needs an order's name"; orders+=("$2"); shift 2 ;;
      --store) [ $# -ge 2 ] || usage_error "--store needs bd or file"; store=$2; shift 2 ;;
      --gc) [ $# -ge 2 ] || usage_error "--gc needs a path"; gc_bin=$2; shift 2 ;;
      --gctk) gctk=1; shift ;;
      -*) usage_error "new does not take $1" ;;
      *) [ -z "$name" ] || usage_error "new takes one NAME, and got $name and $1"; name=$1; shift ;;
    esac
  done
  case $store in bd | file) ;; *) usage_error "--store is bd or file, not $store" ;; esac
  [ -z "$ref" ] || [ -z "$pack" ] || usage_error "--ref and --pack name two packs; give one"
  [ -n "$name" ] || name=sc$(printf '%04x%04x' "$RANDOM" "$RANDOM")
  valid_name "$name" || usage_error "a city's name is a lowercase letter, then letters, digits and dashes: $name"
  local r
  for r in ${rigs[@]+"${rigs[@]}"}; do
    valid_name "$r" || usage_error "a rig's name is a lowercase letter, then letters, digits and dashes: $r"
  done

  [ -n "$gc_bin" ] || gc_bin=${GC_BIN:-$(command -v gc 2>/dev/null)}
  [ -n "$gc_bin" ] || die "no gc: name one with --gc"
  case $gc_bin in /*) ;; *) gc_bin=$(cd "$(dirname "$gc_bin")" && pwd -P)/$(basename "$gc_bin") ;; esac
  [ -x "$gc_bin" ] || die "$gc_bin is not an executable gc"
  local sha=""
  if [ -n "$ref" ]; then
    sha=$(git -C "$CHECKOUT" rev-parse --verify --quiet "$ref^{commit}") || die "$ref is not a commit of $CHECKOUT"
  elif [ -n "$pack" ]; then
    pack=$(cd "$pack" 2>/dev/null && pwd -P) || die "$pack is not a directory"
    [ -f "$pack/pack.toml" ] || die "$pack holds no pack.toml"
  else
    pack=$CHECKOUT
  fi
  if [ -n "$gctk" ]; then command -v go >/dev/null 2>&1 || die "--gctk builds gctk, and go is not on PATH"; fi

  parent create
  NAME=$name ROOT=$PARENT/$name CITY=$PARENT/$name/city
  [ ! -e "$ROOT" ] || die "$ROOT exists already: pick another NAME, or rm $name"
  local started_at
  started_at=$(date +%s)
  mkdir -p "$ROOT"/{bin,home,gc-home,tmp,tmux,run,dolt-root/.dolt,gh,log/sessions,rigs} || die "cannot make $ROOT"
  chmod 700 "$ROOT/tmux" "$ROOT/run"
  LOG=$ROOT/log/scratch-city.log
  [ -n "$ref" ] && pack=$ROOT/pack
  {
    printf 'gc=%s\nstore=%s\npack=%s\n' "$gc_bin" "$store" "$pack"
    [ -n "$sha" ] && printf 'ref=%s\n' "$sha"
    printf 'session=%s\ncreated=%s\n' "${GC_SESSION_ID:-}" "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  } > "$ROOT/$STATE_FILE"
  load_state

  ln -s "$gc_bin" "$ROOT/bin/gc"
  local t
  for t in launchctl systemctl; do
    printf '#!/bin/sh\n# A scratch city stands in for the service manager, so gc never hands a\n# supervisor to it.\nprintf "%%s %%s\\n" "%s" "$*" >> %s/log/service-manager.log\nexit 1\n' \
      "$t" "$ROOT" > "$ROOT/bin/$t"
    chmod +x "$ROOT/bin/$t"
  done
  cat > "$ROOT/bin/stand-in" <<EOF
#!/bin/bash
# The start command a scratch city gives an agent in place of its provider. It
# logs the session it is and each line typed into its pane, runs no model and no
# gc call, and ends when its pane closes. A C-c, which gc types to interrupt a
# session, is logged and ends nothing, as a provider's interface survives one.
# It is one process, which names the city on its command line.
log="$ROOT/log/sessions/\$(printf '%s' "\${GC_SESSION_NAME:-\${GC_ALIAS:-unknown}}" | tr '/' '_').log"
say() { printf '%s %s\n' "\$(date -u +%H:%M:%S)" "\$*" >> "\$log"; }
trap 'say "interrupted"' INT
say "start pid=\$\$ cwd=\$PWD"
env | grep -E '^GC_(AGENT|ALIAS|DIR|RIG|SESSION_ID|SESSION_NAME|TEMPLATE)=' | sort | sed 's/^/    /' >> "\$log"
while :; do
  IFS= read -r line
  case \$? in
    0) say "typed: \$line" ;;
    1) [ -z "\$line" ] || say "typed: \$line"; break ;;
  esac
done
say "stdin closed"
EOF
  chmod +x "$ROOT/bin/stand-in"
  printf '[user]\n\tname = scratch-city\n\temail = scratch-city@example.invalid\n[beads]\n\trole = maintainer\n[safe]\n\tdirectory = *\n[commit]\n\tgpgsign = false\n[tag]\n\tgpgsign = false\n[init]\n\tdefaultBranch = main\n' \
    > "$ROOT/gitconfig"
  printf '{"user.name":"scratch-city","user.email":"scratch-city@example.invalid","metrics.disabled":"true","versioncheck.disabled":"true"}\n' \
    > "$ROOT/dolt-root/.dolt/config_global.json"
  city_env

  if [ -n "$ref" ]; then
    mkdir -p "$pack"
    git -C "$CHECKOUT" archive --format=tar "$sha" | tar -x -C "$pack" || new_failed "archiving $ref"
  fi

  step "gc init" "$ROOT" gc init --no-start --template minimal --storage single --default-provider claude \
    --skip-provider-readiness --name "$NAME" --prefix sc "$CITY" || new_failed "gc init"
  # The template's own mayor is no agent of the pack under test.
  perl -0pi -e 's/\n\[\[named_session\]\]\ntemplate = "mayor"\nmode = "always"\n/\n/' "$CITY/pack.toml"
  rm -rf -- "$CITY/agents/mayor"
  printf '\n[imports.%s]\nsource = "%s"\n' "$BINDING" "$pack" >> "$CITY/pack.toml"
  cat >> "$CITY/city.toml" <<EOF

# The pack's agents name these providers.
[providers.codex]
base = "builtin:codex"

[providers.gemini]
base = "builtin:gemini"

# A socket name no other city has, so gc stop ends only this city's sessions.
[session]
socket = "scratch-$NAME"

# The live city's formula and nudge settings. The v2 reconciler refuses this
# store, so the city runs the legacy one.
[daemon]
formula_v2 = true
nudge_dispatcher = "supervisor"
session_reconciler = "legacy"
EOF

  for r in ${rigs[@]+"${rigs[@]}"}; do add_rig "$r"; done

  local agents_json=$ROOT/log/agents.json orders_json=$ROOT/log/orders.json
  step_to "$agents_json" "gc config show" "$CITY" gc --city "$CITY" config show --json \
    || new_failed "reading the city's agents"
  # One row per agent: its rig ("" for the city), its name, and its own start
  # command, if any, apart by a unit separator, which no field holds.
  local agents
  agents=$(jq -r '.config.Agents[] | [.Dir, .Name, (.StartCommand // "")] | join("\u001f")' "$agents_json") \
    || new_failed "reading the city's agents"
  local m dir aname keep=() pdir pname pcmd found acct=""
  if [ ${#models[@]} -gt 0 ]; then
    acct=$(account_home)
    [[ $acct =~ ^/[A-Za-z0-9_./-]+$ ]] || new_failed "the account's home, $acct, which a city's config cannot carry"
  fi
  for m in ${models[@]+"${models[@]}"}; do
    dir=""
    case $m in */*) dir=${m%%/*} m=${m#*/} ;; esac
    aname=${m##*.}
    found=""
    while IFS=$'\x1f' read -r pdir pname pcmd; do
      [ "$pdir" = "$dir" ] && [ "$pname" = "$aname" ] && found=1
    done < <(printf '%s\n' "$agents")
    [ -n "$found" ] || new_failed "no agent ${dir:+$dir/}$aname in the city (--model)"
    keep+=("$dir/$aname")
  done
  local patched=0 k skip
  {
    for k in ${keep[@]+"${keep[@]}"}; do
      printf '\n# --model: its provider, under the account'"'"'s HOME.\n[[patches.agent]]\ndir = "%s"\nname = "%s"\nenv = { HOME = "%s" }\n' \
        "${k%%/*}" "${k#*/}" "$acct"
    done
    printf '\n# Each other agent that would run a provider runs the stand-in.\n'
    while IFS=$'\x1f' read -r pdir pname pcmd; do
      [ -n "$pname" ] && [ -z "$pcmd" ] || continue
      skip=""
      for k in ${keep[@]+"${keep[@]}"}; do [ "$k" = "$pdir/$pname" ] && skip=1; done
      [ -n "$skip" ] && continue
      printf '\n[[patches.agent]]\ndir = "%s"\nname = "%s"\nstart_command = "%s/bin/stand-in"\n' "$pdir" "$pname" "$ROOT"
      patched=$((patched + 1))
    done < <(printf '%s\n' "$agents")
  } >> "$CITY/city.toml"

  step_to "$orders_json" "gc order list" "$CITY" gc --city "$CITY" order list --json \
    || new_failed "listing the city's orders"
  local names o
  names=$(jq -r '[.orders[].name] | unique | .[]' "$orders_json") || new_failed "listing the city's orders"
  for o in ${orders[@]+"${orders[@]}"}; do
    grep -q -x -F -- "$o" <<< "$names" || new_failed "no order $o in the city (--order)"
  done
  local skipped="" kept
  while IFS= read -r o; do
    [ -n "$o" ] || continue
    kept=""
    for m in ${orders[@]+"${orders[@]}"}; do [ "$m" = "$o" ] && kept=1; done
    [ -n "$kept" ] || skipped="$skipped\"$o\", "
  done < <(printf '%s\n' "$names")
  printf '\n# Every order but those --order named.\n[orders]\nskip = [%s]\n' "${skipped%, }" >> "$CITY/city.toml"
  step "gc config show --validate" "$CITY" gc --city "$CITY" config show --validate \
    || new_failed "the city's config, once patched"

  if [ -n "$gctk" ]; then
    printf '\n== go build gctk (%s)\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" >> "$LOG"
    ( cd "$pack" && go build -o "$CITY/.gc/services/gctk/bin/gctk" ./services/gctk/cmd/gctk ) >> "$LOG" 2>&1 \
      || new_failed "building gctk from $pack"
  fi

  say "built $NAME in $ROOT in $(( $(date +%s) - started_at ))s, never started"
  say "  city:    $CITY"
  say "  pack:    $pack${sha:+ ($ref at $sha)}"
  for r in ${rigs[@]+"${rigs[@]}"}; do say "  rig:     $r at $ROOT/rigs/$r"; done
  say "  agents:  $patched on the stand-in${models[0]+; on their own provider, under HOME=$acct: ${models[*]}}"
  say "  orders:  ${orders[*]:-none} left to run"
  say "  run:     $0 run $NAME -- gc session list"
  say "  start:   $0 start $NAME"
  say "  remove:  $0 rm $NAME"
}

# new_failed WHAT prints the end of the city's log, then tears the city down.
new_failed() {
  printf '%s: building %s failed at %s. The end of its log:\n' "$PROG" "$NAME" "$1" >&2
  tail -n 25 "$LOG" >&2
  teardown rm >&2
  exit 1
}

add_rig() {
  local rig=$1 dir=$ROOT/rigs/$1
  step "git: rig $rig" "$ROOT" sh -c 'set -e
    git init -q --bare "$1.git"
    git init -q "$1"
    printf "# %s\n\nA scratch rig.\n" "$2" > "$1/README.md"
    git -C "$1" add README.md
    git -C "$1" commit -q -m "a scratch rig"
    git -C "$1" remote add origin "$1.git"
    git -C "$1" push -q -u origin main' sh "$dir" "$rig" || new_failed "making rig $rig's repository"
  step "gc rig add $rig" "$CITY" gc --city "$CITY" rig add "$dir" --name "$rig" \
    --include "$BINDING=$S_PACK" --default-branch main || new_failed "gc rig add $rig"
}

# --- start --------------------------------------------------------------------

cmd_start() {
  local arg="" timeout=180
  while [ $# -gt 0 ]; do
    case $1 in
      --timeout) [ $# -ge 2 ] || usage_error "--timeout needs seconds"; timeout=$2; shift 2 ;;
      -*) usage_error "start does not take $1" ;;
      *) [ -z "$arg" ] || usage_error "start takes one NAME"; arg=$1; shift ;;
    esac
  done
  [ -n "$arg" ] || usage_error "start needs a city's NAME"
  [[ $timeout =~ ^[0-9]+$ ]] || usage_error "--timeout takes whole seconds, not $timeout"
  parent
  locate "$arg"
  load_state
  LOG=$ROOT/log/scratch-city.log
  city_env
  local started_at rc
  started_at=$(date +%s)
  bounded "$timeout" step "gc start" "$ROOT" gc start "$CITY"
  rc=$?
  if [ "$rc" -ne 0 ]; then
    [ "$rc" -eq 124 ] && rc="no end after ${timeout}s" || rc="exit $rc"
    printf '%s: gc start of %s failed (%s). The end of its log:\n' "$PROG" "$NAME" "$rc" >&2
    tail -n 25 "$LOG" >&2
    printf 'The city is left as it is: "%s stop %s" or "%s rm %s" ends it.\n' "$0" "$NAME" "$0" "$NAME" >&2
    return 1
  fi
  say "started $NAME in $(( $(date +%s) - started_at ))s"
  say "  log:     $ROOT/gc-home/supervisor.log"
  say "  attach:  $0 run $NAME -- tmux -L scratch-$NAME attach -t <session>"
  say "  stop:    $0 stop $NAME"
}

# --- run ----------------------------------------------------------------------

cmd_run() {
  local arg="" rig=""
  while [ $# -gt 0 ]; do
    case $1 in
      --rig) [ $# -ge 2 ] || usage_error "--rig needs a name"; rig=$2; shift 2 ;;
      --) shift; break ;;
      -*) usage_error "run does not take $1" ;;
      *) [ -z "$arg" ] || usage_error "run takes one NAME, then -- and the command"; arg=$1; shift ;;
    esac
  done
  [ -n "$arg" ] || usage_error "run needs a city's NAME"
  [ $# -gt 0 ] || usage_error "run needs -- and a command"
  parent
  locate "$arg"
  load_state
  city_env
  local dir=$CITY
  if [ -n "$rig" ]; then
    dir=$ROOT/rigs/$rig
    [ -d "$dir" ] || die "$NAME has no rig $rig"
  fi
  cd "$dir" || die "cannot enter $dir"
  exec "${ENV[@]}" "GC_CITY=$CITY" "GC_CITY_PATH=$CITY" "GC_BIN=$S_GC" "$@"
}

# --- list ---------------------------------------------------------------------

cmd_list() {
  [ $# -eq 0 ] || usage_error "list takes no argument"
  parent
  [ -n "$PARENT" ] || return 0
  local d n state count
  printf '%-14s %-8s %-9s %-16s %-20s %s\n' NAME STATE PROCESSES SESSION CREATED DIRECTORY
  for d in "$PARENT"/*/; do
    [ -f "$d$STATE_FILE" ] || continue
    ROOT=${d%/} NAME=$(basename "$ROOT")
    load_state
    count=$(naming "$ROOT" | grep -c .)
    city_env
    if supervisor_runs; then state=started; else state=built; fi
    printf '%-14s %-8s %-9s %-16s %-20s %s\n' "$NAME" "$state" "$count" "${S_SESSION:--}" "$S_CREATED" "$ROOT"
  done
  # A process can name a city whose directory is gone, as when a session
  # deleted it before stopping it.
  for n in $(gone_names); do
    printf '%-14s %-8s %-9s %-16s %-20s %s\n' "$n" gone "$(naming "$PARENT/$n" | grep -c .)" - - "$PARENT/$n"
  done
}

# gone_names prints the name of each city directory under the parent that a
# process of this user other than this script's own names and that no longer
# exists.
gone_names() {
  local uid pid puid rest r s n hit seen=""
  uid=$(id -u)
  root_spellings "$PARENT"
  procs || return 0
  while read -r pid _ puid rest; do
    [ "$puid" = "$uid" ] || continue
    hit=""
    for s in "${SPELLINGS[@]}"; do case $rest in *"$s/"*) hit=1 ;; esac; done
    [ -n "$hit" ] || continue
    own "$pid" && continue
    for s in "${SPELLINGS[@]}"; do
      r=$rest
      while :; do
        case $r in *"$s/"*) ;; *) break ;; esac
        r=${r#*"$s/"}
        n=${r%%[/ ]*}
        valid_name "$n" && [ ! -d "$PARENT/$n" ] || continue
        case " $seen " in *" $n "*) ;; *) seen="$seen $n" ;; esac
      done
    done
  done <<< "$PROCS"
  [ -z "$seen" ] || printf '%s\n' $seen
}

# --- stop and rm --------------------------------------------------------------

cmd_teardown() {
  local verb=$1 rc=0 arg; shift
  [ $# -gt 0 ] || usage_error "$verb needs a city's NAME"
  for arg in "$@"; do
    case $arg in */*) ;; *) valid_name "$arg" || usage_error "no city can be named $arg" ;; esac
  done
  parent
  for arg in "$@"; do
    ( locate "$arg" && LOG=$ROOT/log/scratch-city.log && teardown "$verb" ) || rc=1
  done
  return "$rc"
}

# teardown stop|rm stops the city ROOT names, and for rm deletes it.
teardown() {
  local verb=$1 d rc
  if [ -d "$ROOT" ]; then
    load_state
    city_env
    if [ -d "$CITY" ]; then
      bounded 120 step "gc stop" "$ROOT" gc stop "$CITY"
      say "$NAME: gc stop: exit $?"
      if supervisor_runs; then
        bounded 60 step "gc supervisor stop" "$ROOT" gc supervisor stop --wait
        say "$NAME: gc supervisor stop: exit $?"
      fi
      if [ "$S_STORE" = bd ]; then
        for d in "$CITY" "$ROOT"/rigs/*/; do
          d=${d%/}
          [ -d "$d/.beads" ] || continue
          bounded 30 step "bd dolt stop" "$d" bd dolt stop
          say "$NAME: bd dolt stop in ${d#"$ROOT"/}: exit $?"
        done
      fi
    fi
  fi
  sweep "$ROOT"
  rc=$?
  unplist "$ROOT"
  if [ "$rc" -ne 0 ]; then
    printf '%s: %s: still running, so %s is kept:\n%s\n' "$PROG" "$NAME" "$ROOT" "$SURVIVORS" >&2
    return 1
  fi
  say "$NAME: no process names $ROOT"
  [ "$verb" = rm ] || return 0
  [ -d "$ROOT" ] || return 0
  [ -f "$ROOT/$STATE_FILE" ] || { printf '%s: %s is not a city this script made\n' "$PROG" "$ROOT" >&2; return 1; }
  rm -rf -- "$ROOT"
  [ ! -e "$ROOT" ] || { printf '%s: %s could not be removed\n' "$PROG" "$ROOT" >&2; return 1; }
  say "$NAME: removed $ROOT"
}

# --- main ---------------------------------------------------------------------

[ $# -gt 0 ] || { usage >&2; exit 2; }
verb=$1
shift
case $verb in
  new) cmd_new "$@" ;;
  start) cmd_start "$@" ;;
  run) cmd_run "$@" ;;
  list) cmd_list "$@" ;;
  stop | rm) cmd_teardown "$verb" "$@" ;;
  help | -h | --help) usage ;;
  *) usage_error "no verb $verb" ;;
esac
