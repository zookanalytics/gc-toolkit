#!/usr/bin/env bash
# named-session-title-wiring.test.sh — each of the pack's named sessions, the
# standing agents, takes its agent's name at every start, as its session's
# title and as the title of the terminal of a client attached to it.
#
# The name rides two session_live entries in the agent's agent.toml. One runs
# `gc session rename` on the session with the name. The other turns tmux's
# set-titles on for the session alone, with the name as its set-titles-string,
# led by "done · " once the session has drained. Gas City expands {{.Session}},
# {{.Agent}} and {{.Rig}} in them and runs each under sh -c, with
# GC_TMUX_SOCKET naming the city's tmux server, in the session's environment,
# which carries GC_BIN. This suite reads the named sessions from the
# [[named_session]] stanzas of pack.toml and of each pack under packs/, and
# replays each agent's entries the same way, for a session of a generic rig and
# binding.
#
#   (WIRED)  each named session's agent carries one session_live entry that
#            runs `session rename` and one that sets set-titles; a rig
#            session's entries name its rig by {{.Rig}} and a city session's do
#            not; and they use no template field but {{.Session}}, {{.Agent}}
#            and {{.Rig}}, since Gas City runs an entry it cannot expand as
#            written
#   (RENAME) the rename entry calls gc once, as `gc session rename <the agent's
#            qualified name> <name>`, through the gc that GC_BIN names, and
#            through gc on PATH when GC_BIN is unset; the name is not blank,
#            and a rig session's name holds its rig's
#   (SET)    the set-titles entry sets set-titles on, and a title equal to the
#            name the rename gives, on that session alone: a session whose name
#            the session's name prefixes keeps no value of its own, even when
#            the session has gone, and the server's global values are left as
#            they are
#   (DONE)   the title leads with "done · " while the session's tmux
#            environment holds GC_DRAIN_ACK=1, and is the name alone once the
#            flag is removed
#
# converse-title-wiring.test.sh shows that tmux carries a session's
# set-titles-string to the terminal of a client attached to it. The live checks
# need tmux, and are skipped with a notice where it is missing.
#
# run-tests-scope: tree
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-named-session-title-test.XXXXXX")" || { echo "mktemp failed" >&2; exit 1; }
SOCK="gcnst-test-$$"
# kill-server leaves the socket file behind, so the suite removes its own.
SOCKET_DIR="${TMUX_TMPDIR:-/tmp}/tmux-$(id -u)"
T() { env -u TMUX -u TMUX_PANE -u GC_TMUX_SOCKET tmux -L "$SOCK" -f /dev/null "$@"; }
cleanup() {
    T kill-server >/dev/null 2>&1 || true
    rm -f "$SOCKET_DIR/$SOCK"
    rm -rf "$TMP"
}
trap cleanup EXIT

PASS=0; FAIL=0; SKIP=0
# shellcheck source=test-harness.sh
. "$HERE/test-harness.sh"
skip() { SKIP=$((SKIP + 1)); echo "skip - $1"; }
summary() { echo "named-session-title-wiring: $PASS passed, $FAIL failed, $SKIP skipped"; }

if ! TOML_PY="$(tomllib_python)"; then
    skip "every check: $TOML_PY"
    summary
    exit 0
fi

###############################################################################
# (WIRED) — the entries each named session's agent carries.
###############################################################################
# Each result line is "ok|<message>", "bad|<message>", or, for an agent whose
# entries the live checks replay, "run" and then its template, its scope, its
# rename entry and its set-titles entry, each led by the unit separator (US).
# The separator is no whitespace, so read keeps an empty field where it stands.
US=$'\x1f'
RESULTS="$("$TOML_PY" -I - "$ROOT" <<'PY'
import glob, os, sys, tomllib

root = sys.argv[1]
FIELDS = ("{{.Session}}", "{{.Agent}}", "{{.Rig}}")
packs = [os.path.join(root, "pack.toml")]
packs += sorted(glob.glob(os.path.join(root, "packs", "*", "pack.toml")))

named = 0
for pack in packs:
    rel = os.path.relpath(pack, root)
    try:
        with open(pack, "rb") as f:
            stanzas = tomllib.load(f).get("named_session", [])
    except (OSError, tomllib.TOMLDecodeError) as e:
        print("bad|(WIRED) %s does not read: %s" % (rel, e))
        continue
    for ns in stanzas:
        named += 1
        template = ns.get("template", "")
        where = "%s (%s)" % (template, rel)
        path = os.path.join(os.path.dirname(pack), "agents", template, "agent.toml")
        try:
            with open(path, "rb") as f:
                agent = tomllib.load(f)
        except (OSError, tomllib.TOMLDecodeError) as e:
            print("bad|(WIRED) %s: its agent.toml does not read: %s" % (where, e))
            continue
        scope = ns.get("scope") or agent.get("scope", "")
        live = agent.get("session_live", [])
        if not (isinstance(live, list) and all(isinstance(x, str) for x in live)):
            print("bad|(WIRED) %s: session_live is not a list of strings" % where)
            continue
        renames = [x for x in live if "session rename" in x]
        titles = [x for x in live if "set-titles" in x]
        if len(renames) != 1 or len(titles) != 1:
            print("bad|(WIRED) %s carries one session_live entry that runs session rename and one that sets set-titles (got %d and %d)"
                  % (where, len(renames), len(titles)))
            continue
        print("ok|(WIRED) %s carries one session_live entry that runs session rename and one that sets set-titles" % where)
        pair = (renames[0], titles[0])
        if scope == "rig":
            if all("{{.Rig}}" in x for x in pair):
                print("ok|(WIRED) %s: a rig session's entries name its rig by {{.Rig}}" % where)
            else:
                print("bad|(WIRED) %s: a rig session's entries name its rig by {{.Rig}} (one does not)" % where)
        elif scope == "city":
            if any("{{.Rig}}" in x for x in pair):
                print("bad|(WIRED) %s: a city session's entries use no {{.Rig}}, which expands to nothing for it (one does)" % where)
            else:
                print("ok|(WIRED) %s: a city session's entries use no {{.Rig}}" % where)
        else:
            print("bad|(WIRED) %s: its scope is rig or city (got %r)" % (where, scope))
            continue
        rest = "".join(pair)
        for field in FIELDS:
            rest = rest.replace(field, "")
        if "{{" in rest:
            print("bad|(WIRED) %s: its entries use no template field but %s" % (where, ", ".join(FIELDS)))
            continue
        print("ok|(WIRED) %s: its entries use no template field but %s" % (where, ", ".join(FIELDS)))
        print("\x1f".join(("run", template, scope, pair[0], pair[1])))
if named == 0:
    print("bad|(WIRED) pack.toml or a pack under packs/ has a [[named_session]] stanza")
PY
)" || bad "(WIRED) the reader of the pack's TOML exits 0"

RUNS=()
while IFS= read -r LINE; do
    case "$LINE" in
        '') ;;
        ok\|*)       ok "${LINE#ok|}" ;;
        bad\|*)      bad "${LINE#bad|}" ;;
        run"$US"*)   RUNS+=("${LINE#run"$US"}") ;;
        *)           bad "(WIRED) the reader prints only results (got: $LINE)" ;;
    esac
done <<<"$RESULTS"

###############################################################################
# (RENAME) — the rename entry, run as Gas City runs it, against a stub gc.
###############################################################################
RIG="myrig"
BINDING="pack"
mkdir -p "$TMP/gc-bin" "$TMP/path-gc"
# The stub records each call: its argument count, then each argument.
cat > "$TMP/gc-bin/gc" <<'SH'
#!/bin/sh
{ printf 'argc=%s\n' "$#"; for a in "$@"; do printf 'arg=%s\n' "$a"; done; } >> "$GC_STUB_LOG"
SH
# A gc on PATH that refuses, for the run whose GC_BIN names the stub.
cat > "$TMP/path-gc/gc" <<'SH'
#!/bin/sh
echo "the gc on PATH ran in place of the one GC_BIN names" >&2
exit 97
SH
chmod +x "$TMP/gc-bin/gc" "$TMP/path-gc/gc"

# expand <entry> <session> <agent> <rig> — the entry with its fields expanded
# as Gas City expands them.
expand() {
    local c="$1"
    c="${c//'{{.Session}}'/$2}"
    c="${c//'{{.Agent}}'/$3}"
    c="${c//'{{.Rig}}'/$4}"
    printf '%s' "$c"
}

# Per run: the template, its session, its qualified name, its rig and the name
# the rename gives, for the live checks below.
LIVE=()
for RUN in "${RUNS[@]}"; do
    IFS="$US" read -r TEMPLATE SCOPE RENAME TITLES <<<"$RUN"
    if [ "$SCOPE" = rig ]; then
        R="$RIG"; AGENT="$RIG/$BINDING.$TEMPLATE"; S="$RIG--${BINDING}__$TEMPLATE-t$$"
    else
        R=""; AGENT="$BINDING.$TEMPLATE"; S="${BINDING}__$TEMPLATE-t$$"
    fi
    X="$(expand "$RENAME" "$S" "$AGENT" "$R")"

    LOG="$TMP/rename-$TEMPLATE.log"; : > "$LOG"
    if env -u TMUX -u TMUX_PANE GC_BIN="$TMP/gc-bin/gc" GC_STUB_LOG="$LOG" PATH="$TMP/path-gc:$PATH" \
        sh -c "$X" >"$TMP/rename.out" 2>&1; then
        ok "(RENAME) $TEMPLATE: the entry runs clean through the gc that GC_BIN names"
    else
        bad "(RENAME) $TEMPLATE: the entry runs clean through the gc that GC_BIN names ($(tr '\n' ' ' < "$TMP/rename.out"))"
    fi
    NAME="$(sed -n '5s/^arg=//p' "$LOG")"
    eq "$(sed -n '1,4p;6,$p' "$LOG")" "argc=4
arg=session
arg=rename
arg=$AGENT" \
       "(RENAME) $TEMPLATE: it calls gc once, as gc session rename <the agent's qualified name> <name>"
    if [ -n "${NAME//[[:space:]]/}" ]; then
        ok "(RENAME) $TEMPLATE: the name is not blank ('$NAME')"
    else
        bad "(RENAME) $TEMPLATE: the name is not blank (got '$NAME')"
    fi
    if [ "$SCOPE" = rig ]; then
        has "$NAME" "$RIG" "(RENAME) $TEMPLATE: a rig session's name holds its rig's"
    fi

    LOG2="$TMP/rename-path-$TEMPLATE.log"; : > "$LOG2"
    env -u GC_BIN -u TMUX -u TMUX_PANE GC_STUB_LOG="$LOG2" PATH="$TMP/gc-bin:$PATH" \
        sh -c "$X" >/dev/null 2>&1
    eq "$(cat "$LOG2")" "$(cat "$LOG")" \
       "(RENAME) $TEMPLATE: with GC_BIN unset, the same call goes to gc on PATH"

    LIVE+=("$TEMPLATE$US$S$US$AGENT$US$R$US$NAME$US$TITLES")
done

###############################################################################
# (SET) (DONE) — the set-titles entry, replayed on a private tmux server whose
# global set-titles is off, as the city's is.
###############################################################################
if ! command -v tmux >/dev/null 2>&1; then
    skip "(SET) (DONE) tmux is not installed"
    summary
    [ "$FAIL" -eq 0 ]; exit
fi

# run_live <entry> <session> — the expanded entry as Gas City runs it: sh -c,
# GC_SESSION and GC_TMUX_SOCKET in the environment.
run_live() { env -u TMUX -u TMUX_PANE GC_TMUX_SOCKET="$SOCK" GC_SESSION="$2" sh -c "$1"; }
# title_of <session> — the title tmux sends a client attached to the session:
# its set-titles-string, expanded. It reads with -u, so the "·" of the done
# lead prints as written whatever the locale.
title_of() { T -u display-message -p -t "=$1:" '#{T:set-titles-string}' 2>/dev/null; }

T new-session -d -s "keep-t$$" -x 80 -y 24 'sleep 600' >/dev/null 2>&1
T set-option -g set-titles off >/dev/null 2>&1
GLOBAL_STRING="$(T show-options -g -v set-titles-string 2>&1)"

for ROW in "${LIVE[@]}"; do
    IFS="$US" read -r TEMPLATE S AGENT R NAME TITLES <<<"$ROW"
    T new-session -d -s "$S" -x 80 -y 24 'sleep 600' >/dev/null 2>&1
    T new-session -d -s "${S}9" -x 80 -y 24 'sleep 600' >/dev/null 2>&1
    # A pane title, as Claude Code or Codex sets one, which the name replaces.
    T select-pane -t "=$S:" -T "the agent's own pane title" >/dev/null 2>&1

    if run_live "$(expand "$TITLES" "$S" "$AGENT" "$R")" "$S" >"$TMP/set.out" 2>&1; then
        ok "(SET) $TEMPLATE: the entry runs clean"
    else
        bad "(SET) $TEMPLATE: the entry runs clean ($(tr '\n' ' ' < "$TMP/set.out"))"
    fi
    eq "$(T show-options -t "=$S:" -v set-titles 2>&1)" "on" \
       "(SET) $TEMPLATE: the session reads set-titles on"
    eq "$(title_of "$S")" "$NAME" \
       "(SET) $TEMPLATE: the session titles a client with the name the rename gives"
    eq "$(T show-options -t "=${S}9:" set-titles 2>&1)$(T show-options -t "=${S}9:" set-titles-string 2>&1)" "" \
       "(SET) $TEMPLATE: a session whose name the session's name prefixes keeps no value of its own"
    # A run whose session has already gone must not reach the session its name
    # prefixes, which a target without the exact-match "=" would.
    GONE="${S}-gone"
    T new-session -d -s "${GONE}9" -x 80 -y 24 'sleep 600' >/dev/null 2>&1
    run_live "$(expand "$TITLES" "$GONE" "$AGENT" "$R")" "$GONE" >/dev/null 2>&1
    eq "$(T show-options -t "=${GONE}9:" set-titles 2>&1)" "" \
       "(SET) $TEMPLATE: for a session that has gone, it sets nothing on a session its name prefixes"

    # `gc runtime drain-ack` records each ack of a session as GC_DRAIN_ACK=1 in
    # its tmux environment, and Gas City removes it with set-environment -u.
    T set-environment -t "=$S" GC_DRAIN_ACK 1 >/dev/null 2>&1
    eq "$(title_of "$S")" "done · $NAME" \
       "(DONE) $TEMPLATE: once the session's environment holds GC_DRAIN_ACK=1, the title leads with done"
    T set-environment -t "=$S" -u GC_DRAIN_ACK >/dev/null 2>&1
    eq "$(title_of "$S")" "$NAME" \
       "(DONE) $TEMPLATE: …and is the name alone again once the flag is removed"
done

eq "$(T show-options -g -v set-titles 2>&1)" "off" \
   "(SET) the server's global set-titles is left as it is"
eq "$(T show-options -g -v set-titles-string 2>&1)" "$GLOBAL_STRING" \
   "(SET) the server's global set-titles-string is left as it is"

summary
[ "$FAIL" -eq 0 ]
