#!/usr/bin/env bash
# A rig-scoped agent shells gh/git to inspect the rig it serves, and those tools
# resolve the repo from the working directory. An agent whose work_dir is a plain
# directory under the city .gc tree therefore resolves to the CITY repo, not its
# rig — gh reports a rig PR as nonexistent, git ls-remote misses a rig branch.
# The fix is a work_dir that is a git worktree of the rig repo, cut by a
# worktree-setup.sh pre_start hook, exactly as the polecat/proactive/refinery
# pools already do. This test holds that wiring so a rig-scoped agent cannot
# silently be added — or reverted — onto a city-tree path again.
#
# Gas City makes one instance of a scope="rig" agent in each rig, one of a
# scope="city" agent in the city, and both of an unscoped agent, and in a city
# instance {{.Rig}} renders empty. So an agent's work_dir and pre_start are read
# as each of its instances renders them: a {{if .Rig}}...{{else}}...{{end}}
# keeps its first branch in a rig instance and its {{else}} branch, or nothing,
# in the city instance.
#
# Its invariants, checked over every instance of every agent TOML in the pack:
#
#   1. Wiring agreement. A work_dir under .gc/worktrees/ needs a worktree-setup
#      pre_start to create it, and a worktree-setup pre_start needs a
#      .gc/worktrees/ work_dir to land in. Half of the pair alone is a work_dir
#      that resolves to a directory nothing prepares, or a worktree nothing uses.
#      A city instance's work_dir references no {{.Rig}}, which renders empty
#      there and leaves a malformed .gc/worktrees//... path.
#
#   2. Rig resolution. A rig instance must resolve git/gh to its rig. It does
#      so with a .gc/worktrees/ work_dir (its cwd IS a rig worktree), OR it
#      never resolves from cwd at all — it passes the repo explicitly on every
#      call (gh --repo, git -C <root>) — and then declares a `# worktree-exempt:`
#      marker naming why. The marker makes the exception deliberate and visible;
#      its absence on a city-tree rig agent is the bug this test exists to catch.
#
#   3. Home lifetime. A sitting's home serves one conversation, so every
#      converse-<model> template sets prune_worker_dir = true, and Gas City
#      removes the home when the sitting's session record closes. Without it
#      Gas City keeps a manual session's folder, one more per conversation.
#      An agent that prunes gives each session a folder of its own, a work_dir
#      ending in {{.AgentBase}}, because Gas City deletes a pruned folder with
#      everything git ignores in it whenever no other session has it open.
#
# run-tests-scope: tree
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$HERE/../.."
PASS=0; FAIL=0
ok()  { PASS=$((PASS + 1)); echo "ok   - $1"; }
bad() { FAIL=$((FAIL + 1)); echo "FAIL - $1"; }

TOMLS=()
for T in "$ROOT"/agents/*/agent.toml "$ROOT"/packs/*/agents/*/agent.toml; do
  [ -s "$T" ] && TOMLS+=("$T")
done
[ "${#TOMLS[@]}" -gt 0 ] || { echo "no agent TOMLs under $ROOT" >&2; exit 1; }

# toplevel <toml> <key> — the key's value, read only from the region above the
# first [table] header, so a same-named key inside [env] or [pool] cannot be
# mistaken for the agent's own.
toplevel() {
  awk -v k="$2" '
    /^[[:space:]]*\[/ { exit }
    $0 ~ "^" k "[[:space:]]*=" {
      sub("^" k "[[:space:]]*=[[:space:]]*", "")
      sub(/[[:space:]]*(#.*)?$/, "")
      gsub(/^"|"$/, "")
      print; exit
    }
  ' "$1"
}

# render <instance> — stdin as Gas City renders it for a rig or city instance.
render() {
  perl -pe 'BEGIN { $i = shift @ARGV }
    s/\{\{if \.Rig\}\}(.*?)(?:\{\{else\}\}(.*?))?\{\{end\}\}/$i eq "rig" ? $1 : (defined $2 ? $2 : "")/ge' "$1"
}

for TOML in "${TOMLS[@]}"; do
  NAME=$(basename "$(dirname "$TOML")")
  SCOPE=$(toplevel "$TOML" scope)
  RAW_WORK_DIR=$(toplevel "$TOML" work_dir)
  # The pre_start hook, if present, is a non-comment line naming worktree-setup.sh.
  RAW_SETUP=$(grep -E '^[^#]*worktree-setup\.sh' "$TOML")
  # A deliberate, documented exception to the rig-resolution invariant.
  if grep -qE '^[[:space:]]*#[[:space:]]*worktree-exempt:' "$TOML"; then EXEMPT=yes; else EXEMPT=no; fi
  PRUNE=$(toplevel "$TOML" prune_worker_dir)

  case "$SCOPE" in
    rig)  INSTANCES=rig ;;
    city) INSTANCES=city ;;
    *)    INSTANCES="city rig" ;;
  esac

  for INSTANCE in $INSTANCES; do
    case "$INSTANCES" in
      *' '*) LABEL="$NAME ($INSTANCE instance)" ;;
      *)     LABEL="$NAME" ;;
    esac
    WORK_DIR=$(printf '%s\n' "$RAW_WORK_DIR" | render "$INSTANCE")
    case "$WORK_DIR" in
      .gc/worktrees/*) WT_PATH=yes ;;
      *)               WT_PATH=no ;;
    esac
    case "$(printf '%s\n' "$RAW_SETUP" | render "$INSTANCE")" in
      *worktree-setup.sh*) WT_SETUP=yes ;;
      *)                   WT_SETUP=no ;;
    esac

    # 1. Wiring agreement — both directions.
    if [ "$WT_PATH" = yes ] && [ "$WT_SETUP" = no ]; then
      bad "$LABEL: work_dir is under .gc/worktrees/ ($WORK_DIR) but no worktree-setup.sh pre_start creates it"
    elif [ "$WT_SETUP" = yes ] && [ "$WT_PATH" = no ]; then
      bad "$LABEL: has a worktree-setup.sh pre_start but work_dir ($WORK_DIR) is not under .gc/worktrees/ — the worktree it cuts is never the cwd"
    else
      ok "$LABEL: worktree wiring agrees (work_dir under .gc/worktrees/: $WT_PATH; worktree-setup pre_start: $WT_SETUP)"
    fi
    if [ "$INSTANCE" = city ]; then
      case "$WORK_DIR" in
        *'{{'*'.Rig'*'}}'*) bad "$LABEL: a city instance's work_dir references {{.Rig}} ($WORK_DIR), which renders empty there" ;;
      esac
    fi

    # 2. Rig resolution.
    if [ "$INSTANCE" = rig ]; then
      if [ "$WT_PATH" = yes ]; then
        ok "$LABEL: rig-scoped and its cwd is a rig worktree"
      elif [ "$EXEMPT" = yes ]; then
        ok "$LABEL: rig-scoped, not a rig worktree, but declares worktree-exempt (resolves the repo explicitly)"
      else
        bad "$LABEL: rig-scoped but work_dir ($WORK_DIR) is not a rig worktree and no '# worktree-exempt:' marker explains why — its gh/git resolve to the city repo, not the rig it serves"
      fi
    fi

    # 3. Home lifetime: each session's own folder.
    if [ "$PRUNE" = true ]; then
      case "$WORK_DIR" in
        *'/{{.AgentBase}}') ok "$LABEL: prunes a work_dir that ends in {{.AgentBase}}, a folder of each session's own" ;;
        *) bad "$LABEL: sets prune_worker_dir = true but its work_dir ($WORK_DIR) does not end in {{.AgentBase}}, so its sessions can share the folder Gas City deletes" ;;
      esac
    fi
  done

  # 3. Home lifetime: a sitting's home is pruned.
  case "$NAME" in
    converse-*)
      [ "$PRUNE" = true ] \
        && ok "$NAME: prune_worker_dir = true, so Gas City removes a sitting's home when its record closes" \
        || bad "$NAME: prune_worker_dir must be true (got '${PRUNE:-unset}'); Gas City keeps a manual session's folder otherwise, one more per conversation" ;;
  esac
done

echo
echo "agent-worktree-wiring: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
