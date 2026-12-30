#!/usr/bin/env bash
# gc-bd.stub.sh — what a suite's own `gc` stub does with the store a gc bd call
# names, as gc does it: a store named by path is refused, so a suite whose
# script names one fails as the script would on the gc this city runs, and a
# store named by rig or city reaches the stub's store for it.
#
#   gc-bd.stub.sh refuse <args...>
#       <args> are a gc bd call's arguments after `bd`. Exits 1 with gc's
#       refusal on stderr when they spell a store flag gc refuses before --,
#       and exits 0 with nothing printed when they do not.
#
#   gc-bd.stub.sh run <rigs.json> <bd> <args...>
#       Refuses as refuse does, then runs <bd>, a suite's stub for bd itself,
#       with <args>. Each --rig <name>, --rig=<name>, --city <dir> or
#       --city=<dir> before -- is replaced where it stands by --db and the
#       store gc picks for it: the .beads directory under the path of the rig
#       called <name> in <rigs.json>, a `gc rig list --json` answer, or under
#       <dir>. A rig <rigs.json> does not list fails as gc fails it, at exit 1,
#       and so does the city's own row, which carries hq: gc bd's --rig takes
#       no name for it.
#
#   gc-bd.stub.sh db <rigs.json> <args...>
#       Refuses as refuse does, then prints the store gc picks for the first
#       --rig or --city in <args>, as run names it, for a stub that keys its
#       stores by path. It prints nothing when <args> name no store.
#
# The refusal is the compiled fake gc's (storeFlagRefusal in
# services/gctk/internal/gcbd/fakegc/route.go), which names the gc source it
# follows, and reads its arguments as that function reads them.

usage() { echo "usage: gc-bd.stub.sh refuse <args...> | run <rigs.json> <bd> <args...> | db <rigs.json> <args...>" >&2; exit 2; }

mode="${1:-}"
[ "$#" -gt 0 ] && shift
case "$mode" in
  refuse) ;;
  run) [ "$#" -ge 2 ] || usage; rigs="$1"; bd="$2"; shift 2 ;;
  db) [ "$#" -ge 1 ] || usage; rigs="$1"; shift ;;
  *) usage ;;
esac

# refusal exits 1 with gc's refusal when its arguments spell a refused flag.
refusal() {
  local args=() words=() a skip=0 verb path shorts
  while [ "$#" -gt 0 ]; do
    case "$1" in
      --) args+=("$@"); break ;;
      --rig|--city) shift; [ "$#" -gt 0 ] && shift; continue ;;
      --rig=*|--city=*) shift; continue ;;
    esac
    args+=("$1")
    shift
  done
  for a in ${args[@]+"${args[@]}"}; do
    [ "$a" = -- ] && break
    if [ "$skip" = 1 ]; then skip=0; continue; fi
    case "$a" in
      --actor) skip=1 ;;
      -*) ;;
      *) words+=("$a") ;;
    esac
  done
  verb="${words[0]:-}"
  path="$verb ${words[1]:-}"
  for a in ${args[@]+"${args[@]}"}; do
    case "$a" in
      --) return 0 ;;
      --db|--db=*) refused "--db" ;;
      --directory|--directory=*) refused "-C/--directory" ;;
      --database|--database=*) [ "$verb" = db-proxy-child ] || refused "--database" ;;
      --scope|--scope=*) refused "--scope" ;;
      --global|--global=*) [ "$verb" = setup ] || refused "--global" ;;
      --remote|--remote=*)
        case "$verb|$path" in
          init\|*|sync\|*|*\|"dolt pull"|*\|"dolt push") ;;
          *) remote ;;
        esac ;;
      --*) ;;
      -?*)
        shorts="${a#-}"
        shorts="${shorts%%=*}"
        case "$shorts" in
          *R*) remote ;;
          *C*) refused "-C/--directory" ;;
        esac ;;
    esac
  done
  return 0
}
refused() {
  printf 'gc bd: refused: %s selects another bd store or workspace; gc bd always works on the city'"'"'s own store (use `gc bd --rig <rig>` to pick a scope). Nothing was written.\n' "$1" >&2
  exit 1
}
remote() {
  printf '%s\n' "gc bd: refused: -R/--remote names another bd service, outside this city's store. Nothing was written." >&2
  exit 1
}

refusal "$@"
[ "$mode" = refuse ] && exit 0

# store prints the store gc picks for flag ($1, --rig or --city) and its value.
store() {
  local path
  if [ "$1" = --city ]; then
    printf '%s/.beads\n' "$2"
    return 0
  fi
  path=$(jq -r --arg n "$2" '[.rigs[]? | select(.name == $n and .hq != true) | .path] | .[0] // empty' "$rigs" 2>/dev/null)
  [ -n "$path" ] || { printf 'gc bd: rig "%s" not found\n' "$2" >&2; return 1; }
  printf '%s/.beads\n' "$path"
}

out=()
while [ "$#" -gt 0 ]; do
  a="$1"
  shift
  case "$a" in
    --) out+=("$a" "$@"); break ;;
    --rig|--city) db=$(store "$a" "${1:-}") || exit 1; [ "$#" -gt 0 ] && shift ;;
    --rig=*|--city=*) db=$(store "${a%%=*}" "${a#*=}") || exit 1 ;;
    *) out+=("$a"); continue ;;
  esac
  [ "$mode" = db ] && { printf '%s\n' "$db"; exit 0; }
  out+=(--db "$db")
done
[ "$mode" = db ] && exit 0
exec "$bd" ${out[@]+"${out[@]}"}
