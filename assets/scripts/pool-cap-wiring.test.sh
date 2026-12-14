#!/usr/bin/env bash
# An agent's work_dir and its max_active_sessions have to agree about how many
# sessions of that agent run at once. Gas City runs an agent with no
# max_active_sessions of its own, or a negative one, as a pool: work routed to
# it starts numbered sessions, as many as the work asks for. Only a cap the city
# sets on the agent's rig or on the whole city bounds them, and a pack cannot
# count on one. A work_dir templated on {{.AgentBase}} gives each session its
# own tree, and an untemplated one names a single tree they all share. So a
# per-instance work_dir needs a cap to bound it, and a shared work_dir needs a
# cap of 1 or 0.
#
# An agent that a [[named_session]] stanza names needs max_active_sessions = 1
# and no namepool in its own agent.toml, whatever the stanza's mode. With them,
# Gas City puts work routed to the template on the named session. Without them,
# routed work starts a numbered session beside an on_demand named session, and
# an always one stays clear of that only until its mode changes
# (docs/gascity/agent-types.md, "A cap of 1 puts routed work on the named
# session").
#
# The pairing needs a test because each half reads as reasonable alone, and the
# damage lands somewhere else entirely. An uncapped per-instance agent whose
# patrol reconciles one wisp per rig has its instances burning each other's
# in-flight wisps, an uncapped shared one has its sessions working in one tree,
# and nothing in the agent's own config looks wrong.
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

# named_templates <pack.toml> — the template of each [[named_session]] stanza,
# one per line.
named_templates() {
  awk '
    /^[[:space:]]*\[\[named_session\]\][[:space:]]*(#.*)?$/ { in_stanza = 1; next }
    /^[[:space:]]*\[/ { in_stanza = 0 }
    in_stanza && /^[[:space:]]*template[[:space:]]*=/ {
      sub(/^[[:space:]]*template[[:space:]]*=[[:space:]]*/, "")
      sub(/[[:space:]]*(#.*)?$/, "")
      gsub(/^"|"$/, "")
      print
    }
  ' "$1"
}

for TOML in "${TOMLS[@]}"; do
  NAME=$(basename "$(dirname "$TOML")")
  WORK_DIR=$(toplevel "$TOML" work_dir)
  CAP=$(toplevel "$TOML" max_active_sessions)

  # A cap the runtime cannot parse as a number bounds nothing, so it is the same
  # finding as a missing one and has to be caught here rather than compared below.
  if [ -n "$CAP" ] && ! [[ "$CAP" =~ ^-?[0-9]+$ ]]; then
    bad "$NAME: max_active_sessions = $CAP is not an integer, so nothing bounds the pool"
    continue
  fi

  if [ -z "$WORK_DIR" ]; then
    bad "$NAME: declares no work_dir, so nothing says whether its instances share a tree"
    continue
  fi

  if [ -z "$CAP" ]; then
    UNBOUNDED="no max_active_sessions bounds it"
  elif [ "$CAP" -lt 0 ]; then
    UNBOUNDED="max_active_sessions = $CAP leaves it unbounded"
  else
    UNBOUNDED=
  fi

  case "$WORK_DIR" in
    *'{{'*'.AgentBase'*'}}'*) PER_INSTANCE=yes ;;
    *)                        PER_INSTANCE=no ;;
  esac

  if [ "$PER_INSTANCE" = yes ]; then
    if [ -n "$UNBOUNDED" ]; then
      bad "$NAME: work_dir is per-instance ({{.AgentBase}}) but $UNBOUNDED — the pool path can materialize instances without limit"
    elif [ "$CAP" -eq 0 ]; then
      ok "$NAME: per-instance work_dir, max_active_sessions = 0 holds the pool closed"
    else
      ok "$NAME: per-instance work_dir, bounded at max_active_sessions = $CAP"
    fi
    continue
  fi

  if [ -n "$UNBOUNDED" ]; then
    bad "$NAME: work_dir names one shared tree ($WORK_DIR) but $UNBOUNDED — routed work can start numbered sessions in that one tree; set max_active_sessions = 1"
  elif [ "$CAP" -gt 1 ]; then
    bad "$NAME: max_active_sessions = $CAP but work_dir names one shared tree ($WORK_DIR) — give it {{.AgentBase}} or lower the cap"
  elif [ "$CAP" -eq 1 ]; then
    ok "$NAME: single work_dir, held to one session by max_active_sessions = 1"
  else
    ok "$NAME: single work_dir, and max_active_sessions = 0 starts no pool session in it"
  fi
done

NAMED=0
for PACK in "$ROOT/pack.toml" "$ROOT"/packs/*/pack.toml; do
  [ -s "$PACK" ] || continue
  PACK_DIR=$(dirname "$PACK")
  PACK_REL=${PACK#"$ROOT"/}
  while IFS= read -r TEMPLATE; do
    [ -n "$TEMPLATE" ] || continue
    NAMED=$((NAMED + 1))
    TOML="$PACK_DIR/agents/$TEMPLATE/agent.toml"
    if [ ! -s "$TOML" ]; then
      bad "named session $TEMPLATE ($PACK_REL): its pack has no agents/$TEMPLATE/agent.toml, so nothing shows the cap it needs"
      continue
    fi
    CAP=$(toplevel "$TOML" max_active_sessions)
    NAMEPOOL=$(toplevel "$TOML" namepool)
    if [ -n "$NAMEPOOL" ]; then
      bad "named session $TEMPLATE ($PACK_REL): its agent sets namepool = $NAMEPOOL, so routed work can start sessions under pool names beside the named one"
    elif [ "$CAP" != 1 ]; then
      SETS="${CAP:+max_active_sessions = $CAP}"
      bad "named session $TEMPLATE ($PACK_REL): its agent sets ${SETS:-no max_active_sessions}, so routed work can start a numbered session beside the named one; set max_active_sessions = 1"
    else
      ok "named session $TEMPLATE ($PACK_REL): max_active_sessions = 1 and no namepool, so routed work goes to the named session"
    fi
  done < <(named_templates "$PACK")
done
[ "$NAMED" -gt 0 ] || { echo "no [[named_session]] stanza found in $ROOT/pack.toml or $ROOT/packs/*/pack.toml" >&2; exit 1; }

echo
echo "pool-cap-wiring: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
