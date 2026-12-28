# shellcheck shell=bash
# refinery-test-lib.sh — the fixture the refinery patrol scripts' suites share.
# Sourced by refinery-*.test.sh, branch by branch; never run as a suite.
#
# rt_init builds, under $TMP:
#   - real git repositories: a bare origin with main and the bead branches a
#     suite adds, the rig's clone of it, and the refinery's home, a worktree
#     of that clone, which GC_DIR names;
#   - a SUT dir holding copies of the scripts under test and the libraries
#     they source, beside stubs for the scripts they call but no suite here
#     proves (human-gate.sh, patrol-finding.sh, pool-route.sh, lifecycle.sh,
#     stand-down.sh), each logging its argv;
#   - fake gc, gh and gctk on PATH, over a JSON bead store ($STORE). The fake
#     `gctk bead arm` refuses what the real one refuses, in its order and with
#     its exit and text, sampled from the real verb: a closed bead, one that
#     carries a merge_result, one armed for another target or formula, one in
#     progress or routed, and one at any other status but open. It answers an
#     arm for the same target and formula as a success that writes nothing,
#     and otherwise writes the arm's keys and note as the real one does. When
#     $STUB_ARM_RC is set to a non-zero exit, it says the store did not answer,
#     writes nothing and exits that. The fake `gctk bead disarm` removes the
#     arm's keys with the note the real one leaves, answers a bead that carries
#     no arm as a success that writes nothing, and, when $STUB_DISARM_RC is set
#     to a non-zero exit, says the store did not answer, writes nothing and
#     exits that. The fake
#     `gctk pr record` keeps the real one's guard: it writes nothing on a bead
#     that is closed or assigned to anyone but the refinery, and exits 3, and
#     it leaves a bead it records blocked and assigned to nobody. The
#     fake `gctk pr draft` logs its call and exits $STUB_DRAFT_RC, 0 when unset.
#     The fake `gctk review ask` files an ask on the bead's branch, with the
#     bead's blocks edge onto it, or finds one of the same reason, and exits
#     $STUB_ASK_RC with nothing filed when that is set.
#     The fake `gctk rig pre-existing` logs its call and the directory it ran
#     in, and exits $STUB_MARK_RC, 0 when unset. The fake `gctk failure key`
#     prints the name it is given. The fake `gctk failure find` prints
#     $STUB_TRACKER, or exits $STUB_FIND_RC when that is set. The fake `gctk
#     failure file` files tk-filed into the store with its key and message,
#     which it also writes to filed.txt in the logs, and prints it. It prints
#     $STUB_FILED and files nothing when that is set, as a filing that finds a
#     tracker another gate filed after the lookup does, and exits
#     $STUB_FILE_RC with nothing filed when that is set.
#     The fake `gctk pr compose` names, as riding the owner's PR, each bead whose
#     landing onto the owner's branch the lifecycle stub logged. It answers the
#     summary outcome $STUB_COMPOSE_SUMMARY names, written when that is unset,
#     and for any other outcome a body with no summary region. With --edit it
#     is the real one's, through $BIN/gctk-real (_rt_gctk_real). The fake gh
#     answers GitHub's GraphQL as gctk asks it: the read of PR #<n>'s title and
#     body from $GH_DIR/view_<n>.json, and updatePullRequest, which writes the
#     title and body it sets back there and logs "<n> <field>..." to
#     $LOGS/edits.log, or exits $STUB_EDIT_RC when that is not 0. The
#     store's wait edges are lines of $STUB_HOLDS, "<bead> <what it waits on>":
#     a blocks edge a create writes is added there, `gc bd dep list` reads
#     them, and `gctk bead holds` answers from the ones whose far bead the
#     store does not hold closed. `gctk bead holds` asked about the
#     bead $STUB_HOLDS_FAIL names exits 1 with no answer. `gc bd comments`
#     answers a bead's "comments" member, a list of texts, as bd's comment
#     rows, and exits 1 with no answer when $STUB_COMMENTS_FAIL is set.
#     `gc session list`
#     prints $STUB_SESSIONS_JSON, and nothing when it is unset, which is a list
#     that cannot be read. `gctk review` is the real one's, the binary
#     $RT_GCTK_REAL names, which a suite that reads the check index builds.
#     `gctk branch bring-current` is $BIN/gctk-real's, run with the suite's
#     global config, so its fetch takes the rewrite to the local origin.
#     `gc bd update` exits 1 with nothing written, as a store that fails does,
#     on the nth update since the logs were reset when $STUB_UPDATE_FAIL is n,
#     and exits 13 with nothing written, as bd does when a guard no longer
#     holds, on the nth when $STUB_GUARD_FAIL is n.
#   - a cut-off ($BIN/rt-cut): $STUB_CUT, "<gc|gctk> <call>#<n>", kills the
#     script under test, each process above the fake that runs a script from
#     the SUT dir, with SIGKILL, as a session killed mid-command leaves its
#     command, when it makes the nth call since the logs were reset whose
#     arguments open with <call>. The call does not run, and the logs hold
#     only the calls that ran.
#   - $BIN/gctk-real, the binary $RT_GCTK_REAL names, for a suite that also
#     names the compiled fake gc (services/gctk/internal/gcbd/fakegc) in
#     $RT_FAKE_GC: it reads $STORE through that fake gc, first on PATH for it
#     alone, and GitHub through the fake gh.
# No live city, store, GitHub or network.

PASS=0; FAIL=0
rt_ok()   { PASS=$((PASS + 1)); echo "ok   - $1"; }
rt_bad()  { FAIL=$((FAIL + 1)); echo "FAIL - $1${2:+ ($2)}"; }
eq()      { if [ "$1" = "$2" ]; then rt_ok "$3"; else rt_bad "$3" "got '$1' want '$2'"; fi; }
has()     { case "$1" in *"$2"*) rt_ok "$3" ;; *) rt_bad "$3" "missing '$2' in: $1" ;; esac; }
hasnt()   { case "$1" in *"$2"*) rt_bad "$3" "found '$2' in: $1" ;; *) rt_ok "$3" ;; esac; }

# rt_init <sut script>... — the fixture, with the named scripts copied in.
rt_init() {
  unset "${!GC_@}" "${!BEADS_@}" 2>/dev/null || true
  unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_OBJECT_DIRECTORY GIT_COMMON_DIR 2>/dev/null || true
  export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null
  export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t
  local here f
  here="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
  SUT="$TMP/sut"; BIN="$TMP/bin"; GH_DIR="$TMP/gh"; LOGS="$TMP/logs"
  mkdir -p "$SUT" "$BIN" "$GH_DIR" "$LOGS"
  for f in bd-lib.sh refinery-lib.sh gctk-resolve.sh branch-push.sh pr-post.sh work-lib.sh run-lib.sh conversation.sh "$@"; do
    cp "$here/$f" "$SUT/"; chmod +x "$SUT/$f"
  done
  for f in human-gate patrol-finding lifecycle stand-down pool-route queue-priority; do
    [ -e "$SUT/$f.sh" ] || _rt_stub "$f"
  done
  export GC_QUEUE_PRIORITY_TOOL="$SUT/queue-priority.sh"
  STORE="$TMP/store.json"; echo '[]' > "$STORE"
  reset_logs
  export STORE LOGS GH_DIR SUT
  export STUB_LOGIN="gc-city-bot" STUB_SLING_RC=0 STUB_CREATE_RC=0 STUB_EDIT_RC=0 STUB_RECORD_RC=0
  export STUB_NEXT_PR=500 STUB_UPDATE_FAIL="" STUB_VARS="$TMP/vars.json" STUB_HOLDS="$TMP/holds.txt"
  : > "$STUB_HOLDS"
  rt_vars
  _rt_gc; _rt_gh; _rt_gctk; _rt_gctk_real; _rt_cut
  export PATH="$BIN:$PATH"
  export GCTK_BIN="$BIN/gctk"
  rt_repos
  export GC_AGENT="rig-a/gc-toolkit.refinery" GC_RIG="rig-a" GC_DIR="$HOME_DIR"
}

# _rt_stub <name> — a stub <name>.sh that logs its argv to scripts.log, prints
# STUB_<NAME>_OUT when set, and exits STUB_<NAME>_RC (default 0). pool-route.sh
# prints rig-a/<pool> for a pool named with its binding, and
# rig-a/gc-toolkit.<pool> for a template alone, as the roster of a city that
# imports the pack as gc-toolkit resolves it, unless STUB_POOL_ROUTE_OUT says
# otherwise.
_rt_stub() {
  local var
  var=$(printf '%s' "$1" | tr 'a-z-' 'A-Z_')
  cat > "$SUT/$1.sh" <<STUB
#!/usr/bin/env bash
echo "$1 \$*" >> "\$LOGS/scripts.log"
out="\${STUB_${var}_OUT:-}"
case "\$1" in *.*|*/*) pool="\$1" ;; *) pool="gc-toolkit.\$1" ;; esac
[ "$1" != pool-route ] || [ -n "\$out" ] || out="rig-a/\$pool"
[ -z "\$out" ] || printf '%s\n' "\$out"
exit "\${STUB_${var}_RC:-0}"
STUB
  chmod +x "$SUT/$1.sh"
}

# shellcheck disable=SC2120  # rt_init calls it bare; the suites pass values
# rt_vars [name=value]... — the rig's formula vars `gc formula show --rig`
# answers with, as rig values over the formula's defaults.
rt_vars() {
  local pair args=()
  for pair in "$@"; do args+=(--arg "${pair%%=*}" "${pair#*=}"); done
  jq -n ${args[@]+"${args[@]}"} '
    {default_merge_strategy: "direct", delete_merged_branches: "true",
     run_tests: "true", setup_command: "", typecheck_command: "",
     lint_command: "", test_command: "", build_command: ""} as $d
    | {ok: true, vars: [ $d | to_entries[] | .key as $k
        | {name: $k, default: .value, rig_default: ($ARGS.named[$k] // null)} ]}' > "$STUB_VARS"
}

# rt_repos — a bare origin with main, the rig's clone and the refinery's home.
rt_repos() {
  ORIGIN="$TMP/origin.git"; SEED="$TMP/seed"; RIG="$TMP/rig"; HOME_DIR="$TMP/rig-homes/refinery"
  git init -q --bare -b main "$ORIGIN"
  git init -q -b main "$SEED"
  printf 'base\n' > "$SEED/base.txt"
  git -C "$SEED" add base.txt && git -C "$SEED" commit -q -m base
  git -C "$SEED" remote add origin "$ORIGIN"
  git -C "$SEED" push -q origin main
  git clone -q "$ORIGIN" "$RIG"
  # The rig's origin is a github.com repository by its URL, which git rewrites
  # to the local bare origin for every fetch and push. The rewrite is in the
  # suite's global config, so $BIN/gctk-real, which reads the origin's URL and
  # reaches no remote, runs without it.
  export REPO_SLUG="zook/rig"
  git config --file "$TMP/gitconfig" "url.$ORIGIN.insteadOf" "https://github.com/$REPO_SLUG"
  export GIT_CONFIG_GLOBAL="$TMP/gitconfig"
  git -C "$RIG" remote set-url origin "https://github.com/$REPO_SLUG"
  git -C "$RIG" remote set-head origin main >/dev/null 2>&1 || git -C "$RIG" symbolic-ref refs/remotes/origin/HEAD refs/remotes/origin/main
  mkdir -p "$TMP/rig-homes"
  git -C "$RIG" worktree add -q -b gc-refinery-home "$HOME_DIR" origin/main
  HOME_DIR=$(cd "$HOME_DIR" && pwd -P)
}

# branch_with <branch> <file> [<from>]: a branch on origin with one commit of
# its own adding <file>, cut from <from> (default main). Prints its tip.
branch_with() {
  git -C "$SEED" fetch -q origin
  git -C "$SEED" checkout -q -B "$1" "origin/${3:-main}"
  printf '%s\n' "$2" > "$SEED/$2"
  git -C "$SEED" add "$2" && git -C "$SEED" commit -q -m "add $2"
  git -C "$SEED" push -q -f origin "$1"
  git -C "$SEED" rev-parse HEAD
}
# main_with <file>: a commit on origin's main adding <file>. Prints its tip.
main_with() { branch_with main "$1" main; }
tip() { git -C "$ORIGIN" rev-parse --verify -q "refs/heads/$1" 2>/dev/null || echo "<absent>"; }

# put <json object> — add a bead to the store.
put() { jq --argjson b "$1" '. + [$b]' "$STORE" > "$STORE.n" && mv "$STORE.n" "$STORE"; }
# work <id> <branch> [<extra metadata json>] [<status>] [<assignee>] — a work bead handed to the refinery.
work() {
  put "$(jq -nc --arg id "$1" --arg b "$2" --argjson m "${3:-{\}}" --arg s "${4:-open}" --arg a "${5-$GC_AGENT}" \
    '{id: $id, title: ("Work " + $id), status: $s, assignee: $a, issue_type: "task", priority: 2,
      created_at: ("2026-11-12T00:00:" + ($id | length | tostring) + "Z"), notes: "",
      metadata: ({branch: $b, target: "main"} + $m)}')"
}
meta()     { jq -r --arg id "$1" --arg k "$2" '(.[] | select(.id == $id) | .metadata[$k] // "<absent>") // "<absent>"' "$STORE"; }
bstatus()  { jq -r --arg id "$1" '(.[] | select(.id == $id) | .status) // "<absent>"' "$STORE"; }
bassignee(){ jq -r --arg id "$1" '(.[] | select(.id == $id) | .assignee) // "<absent>"' "$STORE"; }
bnotes()   { jq -r --arg id "$1" '(.[] | select(.id == $id) | .notes) // ""' "$STORE"; }
logged()   { cat "$LOGS/$1.log"; }
reset_logs() { : > "$LOGS/gc.log"; : > "$LOGS/gh.log"; : > "$LOGS/gctk.log"; : > "$LOGS/scripts.log"; : > "$LOGS/edits.log"; : > "$LOGS/cut.log"; }
# pr <number> <branch> <author> [<state>] [<base>] [<body>] — a PR the fake gh serves.
pr() {
  jq -n --argjson n "$1" --arg b "$2" --arg a "$3" --arg s "${4:-OPEN}" --arg t "${5:-main}" --arg body "${6:-}" --arg r "$REPO_SLUG" \
    '{number: $n, url: ("https://github.com/" + $r + "/pull/" + ($n | tostring)), state: $s, headRefName: $b,
      baseRefName: $t, headRepository: {name: ($r | split("/")[1])}, headRepositoryOwner: {login: ($r | split("/")[0])},
      isCrossRepository: false, author: {login: $a}, title: ("old title " + ($n | tostring)), body: $body}' > "$GH_DIR/view_$1.json"
}
# prepared <bead> <branch> — the refinery's tree for <bead>, as the prep leaves it.
prepared() {
  git -C "$HOME_DIR" fetch -q origin "+refs/heads/$2:refs/remotes/origin/$2" "+refs/heads/main:refs/remotes/origin/main"
  local read; read=$(git -C "$HOME_DIR" rev-parse "refs/remotes/origin/$2")
  mkdir -p "$HOME_DIR/worktrees"
  git -C "$HOME_DIR" worktree add -q --detach "$HOME_DIR/worktrees/$1" "$read"
  git -C "$HOME_DIR/worktrees/$1" update-ref "refs/worktree/refinery/$2" "$read"
  git -C "$HOME_DIR/worktrees/$1" merge -q --no-edit refs/remotes/origin/main >/dev/null 2>&1 || true
}

_rt_gc() {
cat > "$BIN/gc" <<'GC'
#!/usr/bin/env bash
[ -z "${STUB_CUT:-}" ] || "$(dirname "$0")/rt-cut" gc "$*" || exit 137
echo "$*" >> "$LOGS/gc.log"
st() { jq "$@" "$STORE" > "$STORE.n" && mv "$STORE.n" "$STORE"; }
case "$1 $2" in
  "gc-toolkit scripts-dir") echo "$SUT"; exit 0 ;;
  "formula show") cat "$STUB_VARS"; exit 0 ;;
  "sling "*) exit "${STUB_SLING_RC:-0}" ;;
  "session list") [ -z "${STUB_SESSIONS_JSON:-}" ] || printf '%s\n' "$STUB_SESSIONS_JSON"; exit 0 ;;
  "session "*|"mail "*) exit 0 ;;
esac
[ "$1" = bd ] || { echo "gc stub: unsupported $*" >&2; exit 2; }
shift
verb="$1"; shift
case "$verb" in
  show)
    id="$1"
    row=$(jq -c --arg id "$id" '[ .[] | select(.id == $id) ]' "$STORE")
    [ "$row" != "[]" ] || { echo '{"error":"not found"}'; exit 1; }
    printf '%s\n' "$row" ;;
  comments)
    [ -z "${STUB_COMMENTS_FAIL:-}" ] || { echo "store unreachable" >&2; exit 1; }
    jq -c --arg id "$1" '[ .[] | select(.id == $id) | (.comments // [])[] | {id: 1, issue_id: $id, author: "a", text: .} ]' "$STORE" ;;
  list)
    [ -z "${STUB_GC_LIST_FAIL:-}" ] || { echo "store unreachable" >&2; exit 1; }
    # STUB_GC_LIST_OUT, when set, is what every list prints in place of the
    # store's answer, and STUB_GC_LIST_RC is that list's exit.
    [ -z "${STUB_GC_LIST_OUT+set}" ] || { printf '%s\n' "$STUB_GC_LIST_OUT"; exit "${STUB_GC_LIST_RC:-0}"; }
    # A read by id (--id) answers in every status, as bd's --all does, and
    # STUB_GC_ID_FAIL fails that read alone.
    case " $* " in *" --id "*) [ -z "${STUB_GC_ID_FAIL:-}" ] || { echo "store unreachable" >&2; exit 1; } ;; esac
    f='.'
    for a in "$@"; do
      case "$a" in
        --assignee=*) f="$f | map(select(.assignee == \"${a#--assignee=}\"))" ;;
        --status=*) f="$f | map(select(.status as \$s | \"${a#--status=}\" | split(\",\") | index(\$s)))" ;;
        --has-metadata-key=*) f="$f | map(select(.metadata | has(\"${a#--has-metadata-key=}\")))" ;;
        --exclude-type=*) f="$f | map(select(.issue_type != \"${a#--exclude-type=}\"))" ;;
        --type=*) f="$f | map(select(.issue_type == \"${a#--type=}\"))" ;;
      esac
    done
    prev=""
    for a in "$@"; do
      if [ "$prev" = --metadata-field ]; then
        k="${a%%=*}"; v="${a#*=}"
        f="$f | map(select((.metadata[\"$k\"] // \"\") == \"$v\"))"
      fi
      [ "$prev" != --id ] || f="$f | map(select(.id as \$i | \"$a\" | split(\",\") | index(\$i)))"
      prev="$a"
    done
    jq -c "$f" "$STORE" ;;
  update)
    id="$1"; shift
    nth=$(awk 'index($0, "bd update ") == 1' "$LOGS/gc.log" | wc -l | tr -d ' ')
    [ "${STUB_UPDATE_FAIL:-}" != "$nth" ] || { echo "update refused" >&2; exit 1; }
    [ "${STUB_GUARD_FAIL:-}" != "$nth" ] || { echo "guard: the bead moved" >&2; exit 13; }
    cur=$(jq -c --arg id "$id" '.[] | select(.id == $id)' "$STORE")
    [ -n "$cur" ] || { echo "no bead $id" >&2; exit 1; }
    prog='.'
    while [ $# -gt 0 ]; do
      case "$1" in
        --if-assignee=*) [ "$(printf '%s' "$cur" | jq -r '.assignee // ""')" = "${1#--if-assignee=}" ] || { echo "guard: assignee" >&2; exit 13; } ;;
        --if-status=*) [ "$(printf '%s' "$cur" | jq -r '.status')" = "${1#--if-status=}" ] || { echo "guard: status" >&2; exit 13; } ;;
        --status=*) prog="$prog | .status = \"${1#--status=}\"" ;;
        --assignee=*) prog="$prog | .assignee = \"${1#--assignee=}\"" ;;
        --set-metadata) k="${2%%=*}"; v="${2#*=}"; prog="$prog | .metadata[$(jq -Rn --arg k "$k" '$k')] = $(jq -Rn --arg v "$v" '$v')"; shift ;;
        --unset-metadata) prog="$prog | del(.metadata[$(jq -Rn --arg k "$2" '$k')])"; shift ;;
        --append-notes) prog="$prog | .notes = ((.notes // \"\") + \"\\n\" + $(jq -Rn --arg v "$2" '$v'))"; shift ;;
      esac
      shift
    done
    st --arg id "$id" "map(if .id == \$id then $prog else . end)" ;;
  create)
    title="$1"; shift; meta='{}'; type=task; waiters=""
    while [ $# -gt 0 ]; do
      case "$1" in
        --metadata) meta="$2"; shift ;;
        -t) type="$2"; shift ;;
        --deps) case "$2" in blocks:*) waiters="$waiters ${2#blocks:}" ;; esac; shift ;;
      esac
      shift
    done
    n=$(jq 'length' "$STORE")
    id="rw-$n"
    st --arg id "$id" --arg t "$title" --arg ty "$type" --argjson m "$meta" \
      '. + [{id: $id, title: $t, status: "open", assignee: "", issue_type: $ty, priority: 2, created_at: "2026-11-12T01:00:00Z", notes: "", metadata: $m}]'
    for w in $waiters; do echo "$w $id" >> "$STUB_HOLDS"; done
    printf '{"id":"%s"}\n' "$id" ;;
  dep)
    [ "$1" = list ] || { echo "gc stub: unsupported bd dep $*" >&2; exit 2; }
    awk -v i="$2" '$1 == i { print $2 }' "$STUB_HOLDS" | jq -Rsc 'split("\n") | map(select(. != "") | {id: .})' ;;
  close)
    id="$1"
    st --arg id "$id" 'map(if .id == $id then .status = "closed" else . end)' ;;
  *) echo "gc stub: unsupported bd $verb" >&2; exit 2 ;;
esac
GC
chmod +x "$BIN/gc"
}

_rt_gh() {
cat > "$BIN/gh" <<'GH'
#!/usr/bin/env bash
echo "$*" >> "$LOGS/gh.log"
# graphql <-f|-F key=value>... — GitHub's GraphQL, as gctk's gh adapter asks it.
graphql() {
  local q="" n="" id="" title="" body="" set="" f
  while [ $# -gt 1 ]; do
    case "$2" in
      query=*) q="${2#query=}" ;;
      number=*) n="${2#number=}" ;;
      id=*) id="${2#id=}" ;;
      title=*) title="${2#title=}"; set="$set title" ;;
      body=*) body="${2#body=}"; set="$set body" ;;
    esac
    shift 2
  done
  case "$q" in
    *updatePullRequest*)
      [ "${STUB_EDIT_RC:-0}" = 0 ] || { echo "gh: HTTP 502" >&2; exit "$STUB_EDIT_RC"; }
      n="${id#PR_}"; f="$GH_DIR/view_$n.json"
      jq --arg t "$title" --arg b "$body" --arg s "$set" \
        '(if ($s | contains("title")) then .title = $t else . end) | (if ($s | contains("body")) then .body = $b else . end)' \
        "$f" > "$f.n" && mv "$f.n" "$f"
      echo "$n$set" >> "$LOGS/edits.log"
      printf '{"data":{"updatePullRequest":{"pullRequest":{"id":"%s"}}}}\n' "$id" ;;
    *)
      f="$GH_DIR/view_$n.json"
      [ -f "$f" ] || { echo '{"data":{"repository":{"pullRequest":null}}}'; exit 0; }
      jq -c --arg r "$REPO_SLUG" '{data: {repository: {pullRequest: {id: ("PR_" + (.number | tostring)), number, url, state,
        isDraft: (.isDraft // false), headRefName, headRefOid: "", baseRefName, mergeStateStatus: "",
        repository: {nameWithOwner: $r}, mergedAt: null, mergeCommit: null, isInMergeQueue: false,
        isMergeQueueEnabled: false, title: (.title // ""), body: (.body // "")}}}}' "$f" ;;
  esac
  exit 0
}
case "$1 $2" in
  "api --hostname"|"api user")
    [ "${4:-}" != graphql ] || graphql "${@:5}"
    [ -n "${STUB_LOGIN:-}" ] || { echo "gh: not logged in" >&2; exit 1; }
    echo "$STUB_LOGIN"; exit 0 ;;
  "pr view")
    # STUB_VIEW_FAIL fails every view the way a lost connection does.
    [ -z "${STUB_VIEW_FAIL:-}" ] || { echo "error connecting to api.github.com" >&2; exit 1; }
    ref="$3"; num="${ref##*/}"
    f="$GH_DIR/view_$num.json"
    [ -f "$f" ] || { echo "GraphQL: Could not resolve to a PullRequest with the number of $num." >&2; exit 1; }
    cat "$f"; exit 0 ;;
  "pr list")
    head=""; base=""; prev=""
    for a in "$@"; do
      [ "$prev" = --head ] && head="$a"
      [ "$prev" = --base ] && base="$a"
      prev="$a"
    done
    [ -z "${STUB_LIST_FAIL:-}" ] || exit 1
    rows='[]'
    for f in "$GH_DIR"/view_*.json; do
      [ -f "$f" ] || continue
      rows=$(jq -c --slurpfile r "$f" --arg h "$head" --arg b "$base" '. + [ $r[0] | select(.headRefName == $h and .baseRefName == $b and .state == "OPEN") ]' <<< "$rows")
    done
    printf '%s\n' "$rows"; exit 0 ;;
  "pr create")
    [ "${STUB_CREATE_RC:-0}" = 0 ] || exit "$STUB_CREATE_RC"
    head=""; base=""; title=""; bodyf=""; prev=""
    for a in "$@"; do
      case "$prev" in --head) head="$a" ;; --base) base="$a" ;; --title) title="$a" ;; --body-file) bodyf="$a" ;; esac
      prev="$a"
    done
    n="$STUB_NEXT_PR"
    jq -n --argjson n "$n" --arg b "$head" --arg t "$base" --arg title "$title" --rawfile body "$bodyf" --arg a "$STUB_LOGIN" --arg r "$REPO_SLUG" \
      '{number: $n, url: ("https://github.com/" + $r + "/pull/" + ($n | tostring)), state: "OPEN", headRefName: $b,
        baseRefName: $t, headRepository: {name: ($r | split("/")[1])}, headRepositoryOwner: {login: ($r | split("/")[0])},
        isCrossRepository: false, author: {login: $a}, isDraft: true, title: $title, body: $body}' > "$GH_DIR/view_$n.json"
    echo "https://github.com/$REPO_SLUG/pull/$n"; exit 0 ;;
esac
echo "gh stub: unsupported $*" >&2
exit 2
GH
chmod +x "$BIN/gh"
}

_rt_gctk() {
cat > "$BIN/gctk" <<'GCTK'
#!/usr/bin/env bash
[ -z "${STUB_CUT:-}" ] || "$(dirname "$0")/rt-cut" gctk "$*" || exit 137
echo "$*" >> "$LOGS/gctk.log"
case "$1 $2" in
  "review checks"|"review guidance")
    exec "${RT_GCTK_REAL:?the suite builds no gctk to read the check index with}" "$@" ;;
  "branch bring-current")
    RT_REAL_GIT_CONFIG="$GIT_CONFIG_GLOBAL" exec "$(dirname "$0")/gctk-real" "$@" ;;
  "bead arm")
    [ "${STUB_ARM_RC:-0}" = 0 ] || { echo "gctk bead arm: could not read $3: the store did not answer" >&2; exit "$STUB_ARM_RC"; }
    id="$3"; target=""; formula=""; reason=""; shift 3
    while [ $# -gt 0 ]; do
      case "$1" in --target) target="$2"; shift ;; --on) formula="$2"; shift ;; --reason) reason="$2"; shift ;; esac
      shift
    done
    row=$(jq -c --arg id "$id" '[ .[] | select(.id == $id) ][0] // empty' "$STORE")
    [ -n "$row" ] || { echo "gctk bead arm: could not read $id: $id does not resolve in this store" >&2; exit 1; }
    f() { printf '%s' "$row" | jq -r "$1"; }
    status=$(f '.status'); assignee=$(f '.assignee // ""'); mr=$(f '.metadata.merge_result // ""')
    routed=$(f '.metadata["gc.routed_to"] // ""'); had=$(f '.metadata["gc.dispatch_when_ready"] // ""')
    hadf=$(f '(.metadata["gc.dispatch_when_ready_args"] // "[]") | fromjson | (index("--on") as $i | if $i == null then "" else .[$i + 1] end)')
    # The real verb's refusals, in admit's order (services/gctk/arm/arm.go).
    [ "$status" != closed ] || { echo "gctk bead arm: $id is closed, so no dispatch is owed" >&2; exit 1; }
    [ -z "$mr" ] || { echo "gctk bead arm: $id owns a pull request (merge_result=$mr), and the start retires any arm on a bead that carries one, so this arm could never fire. To hold the PR until other work lands, make its bead wait on that work (the waits skill, \"Make a bead wait on other work\"), which holds the PR's merge until that work closes" >&2; exit 1; }
    if [ -n "$had" ]; then
      if [ "$had" = "$target" ] && [ "$hadf" = "$formula" ]; then
        echo "$id is already armed for $target on $formula, so nothing was written"; exit 0
      fi
      echo "gctk bead arm: $id is already armed for $had on $hadf. Disarm it first if you mean to change where it goes" >&2; exit 1
    fi
    [ "$status" != in_progress ] && [ -z "$routed" ] || { echo "gctk bead arm: $id is dispatched already (status $status, routed to \"$routed\"). Disarm and arm again only if you mean to dispatch it again" >&2; exit 1; }
    [ "$status" = open ] || { echo "gctk bead arm: $id is at status $status, and the start sends an open bead alone, so this arm could never fire. Return it to open, then arm it" >&2; exit 1; }
    at="2026-11-12T02:00:00Z"; by="${GC_AGENT:-gctk}"
    note="deferred-dispatch: dispatch armed by $by at $at, for $target on $formula: $reason. The deferred-dispatch order starts it once nothing holds this bead, and no agent keeps it in context."
    jq --arg id "$id" --arg t "$target" --arg a "$(jq -nc --arg f "$formula" '["--on", $f]')" --arg r "$reason" --arg by "$by" --arg at "$at" --arg n "$note" \
      'map(if .id == $id then .metadata += {"gc.dispatch_when_ready": $t, "gc.dispatch_when_ready_args": $a, "gc.dispatch_when_ready_armed_by": $by,
         "gc.dispatch_when_ready_armed_at": $at, "gc.dispatch_when_ready_reason": $r} | .notes = ((.notes // "") + "\n" + $n) else . end)' \
      "$STORE" > "$STORE.n" && mv "$STORE.n" "$STORE"
    if [ -n "$assignee" ]; then
      echo "armed $id for $target on $formula. It is assigned to $assignee, and the start sends no assigned bead: clear the assignee, or disarm it."
    else
      echo "armed $id for $target on $formula. Nothing holds it now, so the next pass of the deferred-dispatch order sends it."
    fi ;;
  "bead disarm")
    [ "${STUB_DISARM_RC:-0}" = 0 ] || { echo "gctk bead disarm: could not read $3: the store did not answer" >&2; exit "$STUB_DISARM_RC"; }
    id="$3"; reason=""; shift 3
    while [ $# -gt 0 ]; do
      case "$1" in --reason) reason="$2"; shift ;; esac
      shift
    done
    row=$(jq -c --arg id "$id" '[ .[] | select(.id == $id) ][0] // empty' "$STORE")
    [ -n "$row" ] || { echo "gctk bead disarm: $id does not resolve in this store" >&2; exit 1; }
    # The arm's keys, as services/gctk/arm/record declares them.
    keys='["gc.dispatch_when_ready", "gc.dispatch_when_ready_args", "gc.dispatch_when_ready_armed_by",
      "gc.dispatch_when_ready_armed_at", "gc.dispatch_when_ready_reason", "gc.dispatch_when_ready_fail_count"]'
    printf '%s' "$row" | jq -e --argjson k "$keys" '.metadata // {} | keys | any(IN($k[]))' >/dev/null \
      || { echo "$id carries no arm, so nothing was written"; exit 0; }
    jq --arg id "$id" --argjson k "$keys" --arg n "deferred-dispatch: dispatch record cleared at 2026-11-12T02:00:00Z: $reason" \
      'map(if .id == $id then .metadata |= with_entries(select(.key | IN($k[]) | not))
         | .notes = ((.notes // "") + "\n" + $n) else . end)' "$STORE" > "$STORE.n" && mv "$STORE.n" "$STORE"
    echo "disarmed $id" ;;
  "bead holds")
    shift 2
    case " $* " in *" ${STUB_HOLDS_FAIL:-<none>} "*) echo "gctk: the store did not answer" >&2; exit 1 ;; esac
    for id in "$@"; do
      waits=$(awk -v i="$id" '$1 == i { print $2 }' "$STUB_HOLDS" | jq -Rsc --slurpfile s "$STORE" \
        '[ split("\n")[] | select(. != "") | . as $w | select(any($s[0][]; .id == $w and .status == "closed") | not) | {id: .} ]')
      if [ "$waits" != "[]" ]; then
        printf '{"id":"%s","status":"held","waits":%s}\n' "$id" "$waits"
      else
        printf '{"id":"%s","status":"clear","waits":[]}\n' "$id"
      fi
    done ;;
  "pr compose")
    case " $* " in *" --edit "*) exec "$(dirname "$0")/gctk-real" "$@" ;; esac
    owner="$3"; shift 3; head=""; target=""
    while [ $# -gt 0 ]; do
      case "$1" in --head) head="$2"; shift ;; --target) target="$2"; shift ;; esac
      shift
    done
    # The real command refuses a summary region with no --target as usage.
    [ -n "$target" ] || { echo "the summary region names the branch the PR opens into: give --target" >&2; exit 1; }
    # A bead whose landing onto the owner's branch the lifecycle stub logged
    # rides the owner's PR, as the branch-beads section names it.
    branch=$(jq -r --arg id "$owner" '[ .[] | select(.id == $id) ][0].metadata.branch // ""' "$STORE")
    riders=$(awk -v t="--set merged_target=$branch " '$1 == "lifecycle" && index($0, " --to merged ") && index($0 " ", t) { print $3 }' "$LOGS/scripts.log" | paste -sd, -)
    body="<!-- gc:pr-summary -->composed for $owner at $head<!-- /gc:pr-summary -->${riders:+
riding: $riders}"
    summary="${STUB_COMPOSE_SUMMARY:-written}" beads=single count=1
    # Any other summary outcome composes no summary region, and the body is the
    # branch-beads section alone, as a branch of two beads gives it.
    [ "$summary" = written ] || { body="<!-- gc:branch-beads -->beads on $branch<!-- /gc:branch-beads -->"; beads=written count=2; }
    jq -n --arg t "feat: $owner (${owner})" --arg b "$body" --arg s "$summary" --arg bb "$beads" --argjson n "$count" \
      '{title: $t, body: $b, summary: $s, branch_beads: $bb, branch_bead_count: $n}' ;;
  "pr draft")
    exit "${STUB_DRAFT_RC:-0}" ;;
  "review ask")
    rc="${STUB_ASK_RC:-0}"
    [ "$rc" = 0 ] || { echo "gctk review ask: $3: the store did not answer" >&2; exit "$rc"; }
    bead="$3"; shift 3; reason=""
    while [ $# -gt 0 ]; do case "$1" in --reason) reason="$2"; shift ;; esac; shift; done
    branch=$(jq -r --arg id "$bead" '[ .[] | select(.id == $id) ][0].metadata.branch // ""' "$STORE")
    found=$(jq -r --arg b "$branch" --arg r "$reason" '[ .[] | select(.metadata.branch == $b and (.description // "") == $r and (.assignee // "") == "") ][0].id // ""' "$STORE")
    [ -z "$found" ] || { echo "$found found"; exit 0; }
    id="$bead-ask-$(jq 'length' "$STORE")"
    jq --arg id "$id" --arg b "$branch" --arg r "$reason" '. + [{id: $id, title: ("Review ask: " + $r), status: "open", assignee: "",
      issue_type: "task", notes: "", description: $r, metadata: {branch: $b}}]' "$STORE" > "$STORE.n" && mv "$STORE.n" "$STORE"
    echo "$bead $id" >> "$STUB_HOLDS"
    echo "$id filed" ;;
  "pr record")
    bead="$3"; shift 3; url=""; head=""; target=""; refinery=""
    while [ $# -gt 0 ]; do
      case "$1" in --pr) url="$2"; shift ;; --head) head="$2"; shift ;; --target) target="$2"; shift ;; --refinery) refinery="$2"; shift ;; esac
      shift
    done
    rc="${STUB_RECORD_RC:-0}"
    [ "$rc" = 0 ] || exit "$rc"
    # Landing.Record's guard: a bead that is closed, or assigned to anyone but
    # the refinery, gets nothing written and exit 3.
    row=$(jq -c --arg id "$bead" '[ .[] | select(.id == $id) ][0] // empty' "$STORE")
    [ -n "$row" ] || { echo "gctk pr record: $bead: the store holds no such bead" >&2; exit 2; }
    if [ "$(printf '%s' "$row" | jq -r '.status')" = closed ] || [ "$(printf '%s' "$row" | jq -r '.assignee // ""')" != "$refinery" ]; then
      echo "gctk pr record: $bead: nothing written: it is closed or not assigned to the refinery, $refinery" >&2
      exit 3
    fi
    jq --arg id "$bead" --arg u "$url" --arg h "$head" --arg t "$target" \
      'map(if .id == $id then .status = "blocked" | .assignee = "" | .metadata += {merge_result: "pull_request_pending", pr_url: $u, pr_head_sha: $h, merged_target: $t, pr_reconcile_pending: "true", existing_pr: $u} else . end)' \
      "$STORE" > "$STORE.n" && mv "$STORE.n" "$STORE" ;;
  "rig pre-existing")
    echo "rig pre-existing ran in $PWD" >> "$LOGS/gctk.log"
    exit "${STUB_MARK_RC:-0}" ;;
  "failure key")
    echo "$4" ;;
  "failure find")
    [ -z "${STUB_FIND_RC:-}" ] || exit "$STUB_FIND_RC"
    echo "${STUB_TRACKER:-}" ;;
  "failure file")
    [ -z "${STUB_FILE_RC:-}" ] || exit "$STUB_FILE_RC"
    [ -z "${STUB_FILED:-}" ] || { echo "$STUB_FILED"; exit 0; }
    key="$3"; shift 3; msg=""
    while [ $# -gt 0 ]; do case "$1" in --message) msg="$2"; shift ;; esac; shift; done
    printf '%s\n' "$msg" > "$LOGS/filed.txt"
    jq --arg k "$key" --arg d "$msg" '. + [{id: "tk-filed", status: "open", issue_type: "bug",
      title: ("Pre-existing failure: " + $k), description: $d, notes: "", metadata: {failure_key: $k}}]' \
      "$STORE" > "$STORE.n" && mv "$STORE.n" "$STORE"
    echo "tk-filed" ;;
  rig\ *)
    check="$2"; shift 2; cmd=""
    while [ $# -gt 0 ]; do case "$1" in --command) cmd="$2"; shift ;; esac; shift; done
    bash -c "$cmd" </dev/null; rc=$?
    case "$rc" in
      0) echo "gctk rig $check: pass" ;;
      1) echo "gctk rig $check: fail"; exit 1 ;;
      *) echo "gctk rig $check: stopped short ($rc)"; exit "$rc" ;;
    esac ;;
  *) echo "gctk stub: unsupported $*" >&2; exit 2 ;;
esac
GCTK
chmod +x "$BIN/gctk"
}

# _rt_gctk_real — $BIN/gctk-real. GC_NO_API keeps gctk's reads off a running
# supervisor's API, which would answer from the live city the suite runs in.
_rt_gctk_real() {
cat > "$BIN/gctk-real" <<'REAL'
#!/usr/bin/env bash
: "${RT_GCTK_REAL:?the suite builds no gctk}" "${RT_FAKE_GC:?the suite builds no fake gc for gctk to read the store through}"
d="$(dirname "$STORE")/real-gc"
mkdir -p "$d/city" && touch "$d/deps.txt" "$d/kv.txt" && { [ -e "$d/gc" ] || ln -s "$RT_FAKE_GC" "$d/gc"; } || exit 2
PATH="$d:$PATH" GIT_CONFIG_GLOBAL="${RT_REAL_GIT_CONFIG:-/dev/null}" GC_NO_API=1 GC_CITY_PATH="$d/city" \
  STUB_STORE="$STORE" STUB_DEPS="$d/deps.txt" STUB_KV="$d/kv.txt" STUB_GC_LOG="$d/gc.log" exec "$RT_GCTK_REAL" "$@"
REAL
chmod +x "$BIN/gctk-real"
}

# _rt_cut — $BIN/rt-cut <gc|gctk> <the call's arguments>, which each fake asks
# before it logs a call: exit 0 to run the call, and exit 1 once it has killed
# the script under test, for the fake to die with it. The chain is read before
# any kill, since a process killed first no longer names its parent, and a
# command substitution can put a subshell of the script between it and the fake.
_rt_cut() {
cat > "$BIN/rt-cut" <<'CUT'
#!/usr/bin/env bash
want="${STUB_CUT%#*}"; n="${STUB_CUT##*#}"
case "$want" in "$1 "*) call="${want#"$1 "}" ;; *) exit 0 ;; esac
case "$2 " in "$call "*) ;; *) exit 0 ;; esac
ran=$(awk -v c="$call " 'index($0 " ", c) == 1' "$LOGS/$1.log" | wc -l | tr -d ' ')
[ $((ran + 1)) -eq "$n" ] || exit 0
echo "$STUB_CUT" >> "$LOGS/cut.log"
kill=(); p=$PPID
while [ "${p:-1}" -gt 1 ]; do
  case "$(ps -ww -o args= -p "$p" 2>/dev/null)" in *"$SUT/"*) kill+=("$p") ;; esac
  p=$(ps -o ppid= -p "$p" 2>/dev/null | tr -d ' ')
done
[ "${#kill[@]}" -eq 0 ] || kill -KILL "${kill[@]}" 2>/dev/null
exit 1
CUT
chmod +x "$BIN/rt-cut"
}
