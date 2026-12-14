#!/usr/bin/env bash
# Hermetic test for reconcile-rig-checkouts.sh.
#
# Uses real temp git repos as stand-in rigs, a fake `gc` (a text-file bead
# ledger) and a fake human-gate.sh (a call recorder) on PATH. No dependency on
# the live city, Dolt, an agent, or the network. Covers: (a) a rig only behind
# its remote advances; (b) a diverged rig is NOT mutated, files exactly one
# reconcile bead that names what git refused, and is put to a person through
# human-gate.sh with a declared quiet window on the pass that finds it, with no
# route to an agent, while an advanced or HQ rig is not; (c) a re-run does not
# duplicate that bead; (d) the bead auto-closes once the rig fast-forwards
# cleanly, recording gc.work_outcome=no-op before the
# close, and its human gate is withdrawn as moot through
# human-gate.sh --retract in the same pass, with no fresh gate filed; (e) the
# HQ root is excluded; (f) a rig that blocks again after a clean sync files on
# a new subject bead; (g) the reset a diverged rig's bead hands a person
# refuses while an untracked or ignored file is in its way, and resets the
# checkout once it is cleared; (h) a rig only behind whose fast-forward git
# refuses, over a local change on a path the incoming commits rewrite, over an
# untracked or ignored file in their way, a copy of the incoming bytes
# included, or over a modified copy of a file they delete, is NOT mutated and
# escalates once, then recovers as in (d) and keeps a local change the
# fast-forward does not touch, while a clean copy of a file the incoming
# commits delete leaves with them; (i) a rig parked off the default branch is
# escalated once, left untouched and not counted advanced, has its bead's
# description rewritten on the next pass to what that pass read, and recovers
# as in (d) once back on it; (j) a recovered rig whose gate withdrawal fails
# keeps its subject open until a later withdrawal succeeds; (k) a rig whose
# fetch fails is skipped, with nothing touched or filed, and is left with an
# empty FETCH_HEAD, which doctor/check-pour-text-current reports, while a pass
# whose fetch works leaves FETCH_HEAD listing what it fetched; (l) a
# fast-forward the city's config does not load with is held, its bead carrying
# gc's error lines, the incoming commits and what the mechanik is to do, whether
# the city imports the checkout's pack or only another pack does, and whether
# the rig map names the checkout through the root's path, through a link that
# path does not take, or at a link into the city from outside it; the pass that
# files the bead routes it to the mechanik, by the name the city's roster gives
# it, with a nudge and asks no person, a later pass that finds the hold standing
# puts it to a person, saying where the bead was routed, a pass whose route does
# not land, or whose roster names no mechanik, puts it to a person at once,
# saying so, a bead an earlier pass filed for another stall is put to a person
# with no route, and a nudge that does not land leaves the question to the next
# pass; the fast-forward goes once the config loads, and closes the bead whether
# or not a person was asked and while the mechanik holds it, while a config that
# fails with both trees holds nothing, a checkout no pack comes from
# fast-forwards on one check, and one already at its remote runs no check; (m)
# a pass that cannot read a rig's bead, whether the store fails or answers with
# something other than a list of beads, warns and files, withdraws and closes
# nothing, and a later pass that reads the store keeps to the bead already open;
# (n) no escalation tells a person to run git reset --hard or --keep.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SCRIPT="$HERE/reconcile-rig-checkouts.sh"
TMP="$(mktemp -d "${TMPDIR:-/tmp}/gctk-reconcile-rig-checkouts-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t
# Host signing of commits and tags must not make this suite need a signing agent.
export GIT_CONFIG_COUNT=2 GIT_CONFIG_KEY_0=commit.gpgsign GIT_CONFIG_VALUE_0=false \
  GIT_CONFIG_KEY_1=tag.gpgsign GIT_CONFIG_VALUE_1=false

PASS=0; FAIL=0
ok()   { PASS=$((PASS + 1)); echo "ok   - $1"; }
bad()  { FAIL=$((FAIL + 1)); echo "FAIL - $1"; }
eq()   { [ "$1" = "$2" ] && ok "$3" || bad "$3 (got '$1' want '$2')"; }

commit() { echo "$2" > "$1/f.txt"; git -C "$1" add -A; git -C "$1" commit -qm "$2"; }
# count every bead the fake ledger has filed, whatever its key or status.
filed_count() { wc -l < "$TMP/ledger" | tr -d ' '; }
# count OPEN reconcile beads in the fake ledger for a given rig key.
open_count() { awk -F'|' -v k="$1" '$2==k && $3=="open"' "$TMP/ledger" 2>/dev/null | wc -l | tr -d ' '; }
# id of the OPEN reconcile bead for a rig key (empty if none).
bead_for()   { awk -F'|' -v k="$1" '$2==k && $3=="open"{print $1; exit}' "$TMP/ledger" 2>/dev/null; }
# description of the OPEN reconcile bead for a rig key (empty if none).
body_for()   { local id; id="$(bead_for "$1")"; [ -n "$id" ] && cat "$TMP/ledger.$id.body" 2>/dev/null; }
# title of the OPEN reconcile bead for a rig key (empty if none).
title_for()  { local id; id="$(bead_for "$1")"; [ -n "$id" ] && cat "$TMP/ledger.$id.title" 2>/dev/null; }
# human-gate.sh filings recorded for a rig key, the subject of the first, and the
# quiet window the last one declared.
esc_count()   { awk -F'|' -v k="reconcile-diverged-$1" '$1==k' "$TMP/escalations" 2>/dev/null | wc -l | tr -d ' '; }
esc_subject() { awk -F'|' -v k="reconcile-diverged-$1" '$1==k{print $2; exit}' "$TMP/escalations" 2>/dev/null; }
esc_last_window() { awk -F'|' -v k="reconcile-diverged-$1" '$1==k{p=$3} END{print p}' "$TMP/escalations" 2>/dev/null; }
# the message of the last human-gate.sh filing for a rig key.
msg_for()     { cat "$TMP/escalations.reconcile-diverged-$1.msg" 2>/dev/null; }
# the checkout a diverged rig's subject bead hands a person on a line of its own.
remedy_for()  { sed -n 's/^ *\(git -C [^ ]* checkout .*\)$/\1/p' <<< "$(body_for "$1")"; }
# 0 when the checkout read into REMEDY from remedy_for runs, 1 when git refuses it.
remedy_rc()   { if ${REMEDY[@]+"${REMEDY[@]}"} >/dev/null 2>&1; then echo 0; else echo 1; fi; }
# 0 when the open reconcile bead for a rig key has a line matching an ERE.
body_has()    { grep -q -E -- "$2" <<< "$(body_for "$1")"; }
# human-gate.sh --retract calls recorded for a rig key, and the subject of the first.
retract_count()   { awk -F'|' -v k="reconcile-diverged-$1" '$1==k' "$TMP/retractions" 2>/dev/null | wc -l | tr -d ' '; }
retract_subject() { awk -F'|' -v k="reconcile-diverged-$1" '$1==k{print $2; exit}' "$TMP/retractions" 2>/dev/null; }
# the gc sling calls recorded for a bead, and the target of each nudge about it.
route_for()   { grep -E -- "(^| )$1( |\$)" "$TMP/slings" 2>/dev/null || true; }
nudged_for()  { grep -F -- "|$1 is routed to you" "$TMP/nudges" 2>/dev/null | cut -d'|' -f1 || true; }
rigs_json() { # names... -> the rig list holds the HQ root plus these rigs
  local n
  { printf '{"rigs":[\n  {"name":"mycity","path":"%s","hq":true}' "$TMP/hqrepo"
    for n in "$@"; do printf ',\n  {"name":"%s","path":"%s"}' "$n" "$TMP/$n"; done
    printf '\n]}\n'; } > "$TMP/rigs.json"
}
# behind_rig NAME -> a clone on b1 of a remote whose main is b2. b1 tracks
# f.txt, cfg.txt and old.txt. b2 rewrites f.txt, deletes old.txt and adds
# new.txt holding "incoming".
behind_rig() {
  local s="$TMP/$1.src"
  git init -q -b main "$s"
  echo base > "$s/f.txt"; echo cfg > "$s/cfg.txt"; echo old > "$s/old.txt"
  git -C "$s" add -A; git -C "$s" commit -qm b1
  git clone -q --bare "$s" "$TMP/$1.git"
  git clone -q "$TMP/$1.git" "$TMP/$1"
  echo upstream > "$s/f.txt"; echo incoming > "$s/new.txt"; git -C "$s" rm -q old.txt
  git -C "$s" add -A; git -C "$s" commit -qm b2
  git -C "$s" push -q "$TMP/$1.git" main
}

# --- Build a remote with two commits, then derive three checkouts. ----------
SRC="$TMP/src"; git init -q -b main "$SRC"; commit "$SRC" c1; commit "$SRC" c2
git clone -q --bare "$SRC" "$TMP/remote.git"

git clone -q "$TMP/remote.git" "$TMP/alpha"            # clean-behind: rewind to c1
git -C "$TMP/alpha" reset --hard -q HEAD~1
git clone -q "$TMP/remote.git" "$TMP/beta"             # diverged: own commit on c2
commit "$TMP/beta" c3-local
BETA_DIVERGED="$(git -C "$TMP/beta" rev-parse HEAD)"
git clone -q "$TMP/remote.git" "$TMP/hqrepo"           # diverged too, but is HQ -> skipped
commit "$TMP/hqrepo" c3-hq

commit "$SRC" c3-remote                                # advance the remote past c2
git -C "$SRC" push -q "$TMP/remote.git" main
REMOTE_HEAD="$(git -C "$TMP/remote.git" rev-parse main)"

# --- Fake gc + rig list (only the surface the script touches). ---------------
mkdir -p "$TMP/bin"
rigs_json alpha beta
: > "$TMP/ledger"
{ printf '#!%s\n' "${BASH:-/usr/bin/env bash}"; cat; } > "$TMP/bin/gc" <<'GC'
case "$1" in
  rig) cat "$FAKE_RIGS_JSON" ;;
  bd)
    shift; [ "$1" = "--rig" ] && shift 2; sub="$1"; shift
    case "$sub" in
      list)
        # FAKE_LIST_FAIL answers as a store that cannot be read: error is bd's
        # error object at a non-zero exit, status a list at a non-zero exit,
        # object an answer that is not a list, and noid a row with no id.
        case "${FAKE_LIST_FAIL:-}" in
          error)  printf '{"error":"invalid connection"}\n'; exit 1 ;;
          status) printf '[]\n'; exit 1 ;;
          object) printf '{"issues":[]}\n'; exit 0 ;;
          noid)   printf '[{"title":"Reconcile"}]\n'; exit 0 ;;
        esac
        key=""; while [ $# -gt 0 ]; do [ "$1" = "--metadata-field" ] && key="${2#reconcile_rig=}"; shift; done
        id=$(awk -F'|' -v k="$key" '$2==k && $3=="open"{print $1; exit}' "$FAKE_LEDGER" 2>/dev/null)
        [ -n "$id" ] && printf '[{"id":"%s"}]\n' "$id" || printf '[]\n' ;;
      create)
        # A bead's rig key comes from its create's --metadata alone, as update
        # sets no key, so a bead filed without one is a bead no lookup finds.
        n=$(( $(wc -l < "$FAKE_LEDGER" 2>/dev/null || echo 0) + 1 )); id="esc-$n"; key=""
        printf '%s\n' "$1" > "$FAKE_LEDGER.$id.title"
        while [ $# -gt 0 ]; do
          [ "$1" = "-d" ] && printf '%s\n' "$2" > "$FAKE_LEDGER.$id.body"
          [ "$1" = "--metadata" ] && key=$(printf '%s' "$2" | jq -r '.reconcile_rig // empty')
          shift
        done
        printf '%s|%s|open\n' "$id" "$key" >> "$FAKE_LEDGER"
        printf '{"id":"%s"}\n' "$id" ;;
      update)
        # A work outcome is recorded with the bead's status when it was written.
        id="$1"; shift
        while [ $# -gt 0 ]; do
          case "$1=${2-}" in
            --set-metadata=gc.work_outcome=*)
              printf '%s %s\n' "${2#gc.work_outcome=}" "$(awk -F'|' -v i="$id" '$1==i{print $3}' "$FAKE_LEDGER")" \
                > "$FAKE_LEDGER.$id.work_outcome" ;;
          esac
          [ "$1" = "--title" ] && printf '%s\n' "$2" > "$FAKE_LEDGER.$id.title"
          [ "$1" = "--description" ] && printf '%s\n' "$2" > "$FAKE_LEDGER.$id.body"
          shift
        done ;;
      close)
        # bd refuses to close a bead another actor holds, in its own words.
        a=$(cat "$FAKE_LEDGER.$1.assignee" 2>/dev/null)
        if [ -n "$a" ]; then
          echo "cannot close $1: assignee is \"$a\", actor is \"order:reconcile-rig-checkouts\"; reclaim or use --force to override" >&2
          exit 1
        fi
        sed -i.bak "s/^\($1\)|\([^|]*\)|open/\1|\2|closed/" "$FAKE_LEDGER" && rm -f "$FAKE_LEDGER.bak" ;;
      unclaim)
        # unclaim <id> --if-assignee <holder> releases the claim only while that
        # holder still holds the bead.
        id="$1"; want=""; while [ $# -gt 0 ]; do [ "$1" = "--if-assignee" ] && want="$2"; shift; done
        [ -n "$want" ] && [ "$(cat "$FAKE_LEDGER.$id.assignee" 2>/dev/null)" = "$want" ] || exit 1
        rm -f "$FAKE_LEDGER.$id.assignee" ;;
      show)
        # A bead shows its assignee, and the gc.routed_to a route that landed
        # wrote on it.
        r=$(cat "$FAKE_LEDGER.$1.routed_to" 2>/dev/null); a=$(cat "$FAKE_LEDGER.$1.assignee" 2>/dev/null)
        jq -nc --arg id "$1" --arg r "$r" --arg a "$a" \
          '[{id: $id, assignee: (if $a == "" then null else $a end), metadata: (if $r == "" then {} else {"gc.routed_to": $r} end)}]' ;;
    esac ;;
  config)
    # config show --validate --city <dir>: the load fails when a fragment
    # <dir>/city.toml includes is missing, or when <dir>/city.toml names an
    # agent that no pack defines, among those it or <dir>/pack.toml imports and
    # those their own pack.toml imports, as Gas City's does, and warns either way.
    dir=""
    while [ $# -gt 0 ]; do [ "$1" = "--city" ] && dir="$2"; shift; done
    printf '%s\n' "$dir" >> "$FAKE_CONFIG_CALLS"
    echo "gc config show: warning: a warning the check leaves out" >&2
    for fragment in $(sed -n 's/^include = \["\(.*\)"\]$/\1/p' "$dir/city.toml"); do
      if [ ! -f "$dir/$fragment" ]; then
        echo "gc config show: loading fragment \"$fragment\": open $dir/$fragment: no such file or directory" >&2
        exit 1
      fi
    done
    sources() { sed -n -E 's#^source = "(\./|//)?(.*)"$#\2#p' "$@" 2>/dev/null; }
    packs=$(sources "$dir/city.toml" "$dir/pack.toml")
    for pack in $packs; do packs="$packs $(sources "$dir/$pack/pack.toml")"; done
    rig=$(sed -n 's/^name = "\(.*\)"$/\1/p' "$dir/city.toml"); i=0
    for agent in $(sed -n 's/^agent = "\(.*\)"$/\1/p' "$dir/city.toml"); do
      found=""
      for pack in $packs; do [ ! -d "$dir/$pack/agents/$agent" ] || found=1; done
      if [ -z "$found" ]; then
        echo "gc config show: applying rig patches: rig \"$rig\": overrides[$i]: agent \"$agent\" not found in pack" >&2
        exit 1
      fi
      i=$((i + 1))
    done
    echo "Config valid." ;;
  agent)
    # agent list --json: the roster, in the shape gc 1.4.3 prints, with the
    # city-scoped mechanik under the key the city imports the pack as
    # (FAKE_BINDING), or no mechanik under FAKE_ROSTER=nomechanik.
    b="${FAKE_BINDING:-gc-toolkit}"
    if [ "${FAKE_ROSTER:-}" = nomechanik ]; then
      printf '{"schema_version":"1","ok":true,"agents":[{"name":"polecat","qualified_name":"app/%s.polecat","dir":"app","scope":"rig"}]}\n' "$b"
    else
      printf '{"schema_version":"1","ok":true,"agents":[{"name":"mechanik","qualified_name":"%s.mechanik","scope":"city"},{"name":"polecat","qualified_name":"app/%s.polecat","dir":"app","scope":"rig"}]}\n' "$b" "$b"
    fi ;;
  sling)
    # Record each route as `<args>`. It fails under FAKE_SLING_FAIL, as gc sling
    # does for a target the city defines no agent for.
    shift; printf '%s\n' "$*" >> "$FAKE_SLINGS"
    [ -z "${FAKE_SLING_FAIL:-}" ] || exit 1
    printf '%s\n' "$1" > "$FAKE_LEDGER.$2.routed_to" ;;
  session)
    # Record each nudge as `<target>|<message>`. It fails under FAKE_NUDGE_FAIL.
    [ "${2:-}" = nudge ] && printf '%s|%s\n' "$3" "$4" >> "$FAKE_NUDGES"
    [ -z "${FAKE_NUDGE_FAIL:-}" ] || exit 1 ;;
esac
exit 0
GC
chmod +x "$TMP/bin/gc"

# Fake human-gate.sh: record each filing as `<key>|<subject>|<quiet-window>`.
cat > "$TMP/bin/human-gate.sh" <<'ESC'
#!/usr/bin/env bash
subject=""; key=""; window=""; message=""; retract=0
while [ $# -gt 0 ]; do
  case "$1" in
    --retract) retract=1; shift;;
    --subject) subject="${2:-}"; shift 2;;
    --key)     key="${2:-}";     shift 2;;
    --message) message="${2:-}"; shift 2;;
    --quiet-window) window="${2:-}"; shift 2;;
    *) shift;;
  esac
done
# The withdrawal records apart from filings so the file counts stay exact; the
# real one resolves the open gate with a moot: reason (proven in
# human-gate.test.sh), and is a no-op success when none is open. It exits
# non-zero under FAKE_RETRACT_FAIL, as the real one does on an unreadable bead or
# a gate that did not resolve, so the caller's skip-close gate is testable.
if [ "$retract" = 1 ]; then
  printf '%s|%s\n' "$key" "$subject" >> "$FAKE_RETRACTIONS"
  [ -n "${FAKE_RETRACT_FAIL:-}" ] && exit 1
  exit 0
fi
printf '%s|%s|%s\n' "$key" "$subject" "$window" >> "$FAKE_ESCALATIONS"
printf '%s\n' "$message" > "$FAKE_ESCALATIONS.$key.msg"
exit 0
ESC
chmod +x "$TMP/bin/human-gate.sh"

export PATH="$TMP/bin:$PATH" FAKE_RIGS_JSON="$TMP/rigs.json" FAKE_LEDGER="$TMP/ledger"
export GC_RECONCILE_HUMAN_GATE_TOOL="$TMP/bin/human-gate.sh" FAKE_ESCALATIONS="$TMP/escalations"
export FAKE_RETRACTIONS="$TMP/retractions" FAKE_CONFIG_CALLS="$TMP/config-calls"
export FAKE_SLINGS="$TMP/slings" FAKE_NUDGES="$TMP/nudges"
: > "$TMP/escalations"; : > "$TMP/retractions"; : > "$TMP/slings"; : > "$TMP/nudges"

# --- Run 1: alpha advances, beta files a gate, hq is skipped. ----------------
RUN1_OUT="$(bash "$SCRIPT")"
eq "$(git -C "$TMP/alpha" rev-parse HEAD)" "$REMOTE_HEAD" "clean-behind rig advances to origin"
eq "$(git -C "$TMP/beta"  rev-parse HEAD)" "$BETA_DIVERGED" "diverged rig is not mutated"
grep -q c3-local < <(git -C "$TMP/beta" log --oneline) && ok "diverged rig keeps local commit" || bad "diverged rig keeps local commit"
eq "$(open_count beta)"  "1" "diverged rig files exactly one reconcile bead"
eq "$(open_count alpha)" "0" "advanced rig files no reconcile bead"
eq "$(open_count mycity)" "0" "HQ root is excluded (not reconciled)"
eq "$RUN1_OUT" "reconcile-rig-checkouts: 1 advanced, 1 blocked" "the summary line counts the advanced and the blocked rigs"
eq "$([ -s "$TMP/alpha/.git/FETCH_HEAD" ] && echo listed || echo empty)" "listed" \
  "a pass whose fetch works leaves the rig's FETCH_HEAD listing what it fetched"

# The divergence is put to a person through human-gate.sh, on the reconcile bead
# as subject; an advanced or HQ rig files nothing.
eq "$(esc_count beta)"  "1" "diverged rig files a human gate through human-gate.sh"
eq "$(esc_subject beta)" "$(bead_for beta)" "the gate's subject is the reconcile bead"
eq "$(esc_last_window beta)" "86400" "the call declares a day-long quiet window, since every pass detects the blocked rig again"
eq "$(esc_count alpha)" "0" "advanced rig files no gate"
eq "$(esc_count mycity)" "0" "HQ root files no gate"
eq "$(route_for "$(bead_for beta)")" "" "a diverged rig's bead is routed to no agent"
# A still-diverged rig's gate stays open: nothing is withdrawn while the
# subject is unresolved.
eq "$(retract_count beta)" "0" "a still-diverged rig withdraws no gate"
eq "$(title_for beta)" "Reconcile: rigs/beta cannot fast-forward to origin/main" "the reconcile bead's title names the rig and the remote"
body_has beta '^fatal: Not possible to fast-forward, aborting\.$' \
  && ok "the diverged escalation names what git refused" \
  || bad "the diverged escalation names what git refused (got '$(body_for beta)')"
body_has beta '^hint:' && bad "the diverged escalation leaves out git's advice to merge or rebase" \
  || ok "the diverged escalation leaves out git's advice to merge or rebase"
body_has beta '^[0-9a-f]+ c3-local$' \
  && ok "the diverged escalation lists the local commit" \
  || bad "the diverged escalation lists the local commit (got '$(body_for beta)')"
grep -q "Subject bead $(bead_for beta) names what git refused and the steps to reset by hand" <<< "$(msg_for beta)" \
  && ok "the diverged gate's message points at its subject bead" \
  || bad "the diverged gate's message points at its subject bead (got '$(msg_for beta)')"

# --- Run 2: idempotent — no duplicate reconcile bead. ------------------------
# human-gate.sh is called again (it dedups the gate on its own side, proven in
# its own test); the reconcile bead must not be duplicated.
bash "$SCRIPT" >/dev/null
eq "$(open_count beta)" "1" "re-run does not duplicate the reconcile bead"

# --- Run 3: rig resolved -> bead auto-closes, its moot gate is withdrawn, and
# no fresh gate is filed. -----------------------------------------------------
BETA_ESC_BEFORE="$(esc_count beta)"
BETA_BEAD="$(bead_for beta)"
: > "$TMP/retractions"
git -C "$TMP/beta" reset --hard -q origin/main
bash "$SCRIPT" >/dev/null
eq "$(open_count beta)" "0" "reconcile bead auto-closes after a clean fast-forward"
eq "$(cat "$TMP/ledger.$BETA_BEAD.work_outcome" 2>/dev/null)" "no-op open" \
  "…recording gc.work_outcome=no-op while the bead is still open, before its close"
eq "$(esc_count beta)" "$BETA_ESC_BEFORE" "a recovered rig files no fresh gate"
eq "$(retract_count beta)" "1" "the recovered rig's gate is withdrawn as moot"
eq "$(retract_subject beta)" "$BETA_BEAD" "the withdrawal names the reconcile bead as its subject"

# --- Run 4: a rig that blocks again files on a new subject bead. ------------
# The old subject closed on the clean sync, so a new divergence is a new bead,
# and no answer given about the old one mutes its gate.
git -C "$TMP/beta" reset --hard -q "$BETA_DIVERGED"    # re-diverge beta
: > "$TMP/escalations"
bash "$SCRIPT" >/dev/null
eq "$(esc_count beta)" "1" "the re-diverged rig files one gate"
[ "$(esc_subject beta)" != "$BETA_BEAD" ] && [ -n "$(esc_subject beta)" ] \
  && ok "the gate is filed on a new subject bead, not the closed one" \
  || bad "the gate is filed on a new subject bead (got '$(esc_subject beta)', old '$BETA_BEAD')"

# --- The reset a diverged rig's bead hands a person. -------------------------
# The remote adds added.txt while beta holds an untracked added.txt of its own.
# The reset refuses while that file is in its way, also once beta ignores it,
# and resets beta to the remote once the file is moved aside.
echo theirs > "$SRC/added.txt"; git -C "$SRC" add added.txt; git -C "$SRC" commit -qm added
git -C "$SRC" push -q "$TMP/remote.git" main
REMOTE_HEAD="$(git -C "$TMP/remote.git" rev-parse main)"
echo mine > "$TMP/beta/added.txt"
bash "$SCRIPT" >/dev/null
read -r -a REMEDY <<< "$(remedy_for beta)"
eq "${REMEDY[*]:-}" "git -C $TMP/beta checkout --no-overwrite-ignore -B main origin/main" \
  "the diverged rig's bead hands a person a checkout that refuses rather than overwrites"
eq "$(remedy_rc)" "1" "the reset refuses while an untracked file is in its way"
eq "$(cat "$TMP/beta/added.txt")" "mine" "the refused reset leaves the untracked file as it was"
echo added.txt >> "$TMP/beta/.git/info/exclude"
eq "$(remedy_rc)" "1" "the reset refuses while an ignored file is in its way"
eq "$(cat "$TMP/beta/added.txt")" "mine" "the refused reset leaves the ignored file as it was"
mv "$TMP/beta/added.txt" "$TMP/beta-added.txt"
eq "$(remedy_rc)" "0" "the reset runs once the file in its way is moved aside"
eq "$(git -C "$TMP/beta" rev-parse HEAD)" "$REMOTE_HEAD" "the reset puts the checkout on the remote"
BETA_BEAD="$(bead_for beta)"
: > "$TMP/retractions"
bash "$SCRIPT" >/dev/null
eq "$(open_count beta)" "0" "the next pass closes the bead of a rig reset by hand"
eq "$(retract_subject beta)" "$BETA_BEAD" "the next pass withdraws the gate of a rig reset by hand"

# --- A rig only behind whose fast-forward git refuses. ----------------------
# mu holds a local change on f.txt, which the incoming commits rewrite, and on
# cfg.txt, which they do not touch.
behind_rig mu
echo machine-local > "$TMP/mu/cfg.txt"
echo local-edit > "$TMP/mu/f.txt"
MU_HEAD="$(git -C "$TMP/mu" rev-parse HEAD)"
MU_REMOTE="$(git -C "$TMP/mu.git" rev-parse main)"
rigs_json mu
: > "$TMP/escalations"; : > "$TMP/retractions"
MU_OUT="$(bash "$SCRIPT")"
eq "$(git -C "$TMP/mu" rev-parse HEAD)" "$MU_HEAD" "a refused fast-forward leaves the checkout where it was"
eq "$(cat "$TMP/mu/f.txt")" "local-edit" "a refused fast-forward keeps the local change on the path it rewrites"
eq "$(esc_count mu)" "1" "a refused fast-forward escalates once"
eq "$(route_for "$(bead_for mu)")" "" "a refused fast-forward's bead is routed to no agent"
eq "$(open_count mu)" "1" "a refused fast-forward files one reconcile bead"
eq "$MU_OUT" "reconcile-rig-checkouts: 0 advanced, 1 blocked" "a refused fast-forward counts as blocked"
body_has mu '^error: Your local changes to the following files would be overwritten by merge:$' \
  && body_has mu '^  f\.txt$' \
  && ok "the escalation names what git refused and the path it named" \
  || bad "the escalation names what git refused and the path it named (got '$(body_for mu)')"
body_has mu '^Please ' && bad "the escalation leaves out git's advice to commit or stash" \
  || ok "the escalation leaves out git's advice to commit or stash"
grep -q 'though it is only behind it' <<< "$(msg_for mu)" \
  && ok "the gate's message says the rig is only behind" \
  || bad "the gate's message says the rig is only behind (got '$(msg_for mu)')"
bash "$SCRIPT" >/dev/null
eq "$(open_count mu)" "1" "a refused fast-forward does not duplicate its bead on the next pass"
eq "$(retract_count mu)" "0" "a still-refused rig withdraws no gate"
MU_BEAD="$(bead_for mu)"
git -C "$TMP/mu" restore --source=HEAD --staged --worktree -- f.txt
bash "$SCRIPT" >/dev/null
eq "$(git -C "$TMP/mu" rev-parse HEAD)" "$MU_REMOTE" "once the stray write is restored the rig fast-forwards"
eq "$(cat "$TMP/mu/cfg.txt")" "machine-local" "the fast-forward keeps a local change on a path it does not touch"
eq "$(open_count mu)" "0" "the recovered rig's bead closes"
eq "$(retract_count mu)" "1" "the recovered rig's gate is withdrawn once"
eq "$(retract_subject mu)" "$MU_BEAD" "the withdrawal names the recovered rig's bead"

# xi holds an untracked copy of the incoming new.txt, byte for byte; omicron an
# ignored new.txt of its own; pi a modified copy of old.txt, which the incoming
# commits delete; sigma a clean copy of old.txt.
for r in xi omicron pi sigma; do behind_rig "$r"; done
echo incoming > "$TMP/xi/new.txt"
echo machine-local > "$TMP/omicron/new.txt"; echo new.txt >> "$TMP/omicron/.git/info/exclude"
echo machine-local > "$TMP/pi/old.txt"
XI_HEAD="$(git -C "$TMP/xi" rev-parse HEAD)"
OMICRON_HEAD="$(git -C "$TMP/omicron" rev-parse HEAD)"
PI_HEAD="$(git -C "$TMP/pi" rev-parse HEAD)"
SIGMA_REMOTE="$(git -C "$TMP/sigma.git" rev-parse main)"
rigs_json xi omicron pi sigma
: > "$TMP/escalations"
bash "$SCRIPT" >/dev/null
eq "$(git -C "$TMP/xi" rev-parse HEAD)" "$XI_HEAD" "an untracked copy of the incoming bytes still refuses the fast-forward"
eq "$(cat "$TMP/xi/new.txt")" "incoming" "the untracked copy stays where it is"
eq "$(esc_count xi)" "1" "an untracked file in the way escalates once"
body_has xi '^error: The following untracked working tree files would be overwritten by merge:$' \
  && body_has xi '^  new\.txt$' \
  && ok "the escalation names the untracked file in the way" \
  || bad "the escalation names the untracked file in the way (got '$(body_for xi)')"
eq "$(git -C "$TMP/omicron" rev-parse HEAD)" "$OMICRON_HEAD" "an ignored file in the way refuses the fast-forward"
eq "$(cat "$TMP/omicron/new.txt")" "machine-local" "the fast-forward never overwrites an ignored file"
eq "$(esc_count omicron)" "1" "an ignored file in the way escalates once"
body_has omicron '^  new\.txt$' \
  && ok "the escalation names the ignored file in the way" \
  || bad "the escalation names the ignored file in the way (got '$(body_for omicron)')"
eq "$(git -C "$TMP/pi" rev-parse HEAD)" "$PI_HEAD" "a modified copy of a file the incoming commits delete refuses the fast-forward"
eq "$(cat "$TMP/pi/old.txt")" "machine-local" "the modified copy stays as it is"
eq "$(esc_count pi)" "1" "a modified copy of a deleted file escalates once"
eq "$(git -C "$TMP/sigma" rev-parse HEAD)" "$SIGMA_REMOTE" "a clean copy of a file the incoming commits delete does not stop the fast-forward"
[ ! -e "$TMP/sigma/old.txt" ] && ok "the clean copy leaves the working tree with the commits that delete it" \
  || bad "the clean copy leaves the working tree with the commits that delete it"
eq "$(esc_count sigma)" "0" "a rig the fast-forward advances files no gate"

# --- A rig parked off the default branch. ----------------------------------
# kappa: an agent checked out an integration branch in the rig root and left a
# seed commit on it, ahead of origin/main. `merge --ff-only origin/main`
# reports "Already up to date", so a HEAD-blind reconciler counts it advanced;
# the parked-off-default check must surface it instead, mutating nothing.
git init -q -b main "$TMP/kappa.src"; commit "$TMP/kappa.src" k1; commit "$TMP/kappa.src" k2
git clone -q --bare "$TMP/kappa.src" "$TMP/kappa.git"
git clone -q "$TMP/kappa.git" "$TMP/kappa"                       # on main == origin/main
git -C "$TMP/kappa" checkout -q -b integration/seed origin/main  # park off the default branch
echo seed > "$TMP/kappa/seed.txt"; git -C "$TMP/kappa" add -A; git -C "$TMP/kappa" commit -qm seed
KAPPA_PARKED="$(git -C "$TMP/kappa" rev-parse HEAD)"
rigs_json kappa
: > "$TMP/escalations"; : > "$TMP/retractions"
KAPPA_OUT="$(bash "$SCRIPT")"
eq "$(git -C "$TMP/kappa" rev-parse HEAD)" "$KAPPA_PARKED" "a rig parked off the default branch is not mutated"
eq "$(git -C "$TMP/kappa" symbolic-ref --short HEAD)" "integration/seed" "a parked rig is left on its branch, not force-moved"
eq "$(esc_count kappa)" "1" "a rig parked off the default branch is escalated"
eq "$(route_for "$(bead_for kappa)")" "" "a parked rig's bead is routed to no agent"
eq "$(open_count kappa)" "1" "a rig parked off the default branch files a reconcile bead"
eq "$KAPPA_OUT" "reconcile-rig-checkouts: 0 advanced, 1 blocked" "a parked rig is not counted as advanced"
body_has kappa '^rigs/kappa is parked off main — its live checkout HEAD is on integration/seed\.$' \
  && ok "the parked escalation names the branch the HEAD is on" \
  || bad "the parked escalation names the branch the HEAD is on (got '$(body_for kappa)')"
# Another commit on the parked branch changes what the next pass reads, and the
# open bead's description is rewritten to it rather than left as first filed.
echo seed2 > "$TMP/kappa/seed2.txt"; git -C "$TMP/kappa" add -A; git -C "$TMP/kappa" commit -qm seed-two
bash "$SCRIPT" >/dev/null
eq "$(open_count kappa)" "1" "a parked rig does not duplicate its bead on the next pass"
body_has kappa '^[0-9a-f]+ seed-two$' \
  && ok "the next pass rewrites the open bead's description to what it read" \
  || bad "the next pass rewrites the open bead's description to what it read (got '$(body_for kappa)')"
KAPPA_BEAD="$(bead_for kappa)"
git -C "$TMP/kappa" checkout -q main
bash "$SCRIPT" >/dev/null
eq "$(open_count kappa)" "0" "a rig back on its default branch closes its bead"
eq "$(retract_count kappa)" "1" "a rig back on its default branch has its gate withdrawn once"
eq "$(retract_subject kappa)" "$KAPPA_BEAD" "the withdrawal names the parked rig's bead"

# --- A recovered rig whose gate withdrawal fails. ----------------------------
# lambda must keep its reconcile subject OPEN. open_bead lists open beads only
# (no --all), so the subject is the only handle the next patrol has to retry the
# withdrawal; closing it after a failed one would strand a gate nobody can
# withdraw. A later pass whose withdrawal succeeds closes it.
git init -q -b main "$TMP/lambda.src"; commit "$TMP/lambda.src" l1; commit "$TMP/lambda.src" l2
git clone -q --bare "$TMP/lambda.src" "$TMP/lambda.git"
git clone -q "$TMP/lambda.git" "$TMP/lambda"
commit "$TMP/lambda" l3-local                                    # diverge
commit "$TMP/lambda.src" l3-remote
git -C "$TMP/lambda.src" push -q "$TMP/lambda.git" main
LAMBDA_REMOTE="$(git -C "$TMP/lambda.git" rev-parse main)"
rigs_json lambda
: > "$TMP/escalations"; : > "$TMP/retractions"
bash "$SCRIPT" >/dev/null
eq "$(open_count lambda)" "1" "lambda files a reconcile bead while diverged"
LAMBDA_BEAD="$(bead_for lambda)"

# A person resets lambda, but the withdrawal fails: lambda advances, the
# withdrawal is attempted, and because it did not land the subject is NOT
# closed.
git -C "$TMP/lambda" reset --hard -q origin/main
: > "$TMP/retractions"
FAKE_RETRACT_FAIL=1 bash "$SCRIPT" >/dev/null 2>&1
eq "$(git -C "$TMP/lambda" rev-parse HEAD)" "$LAMBDA_REMOTE" "lambda is on origin"
eq "$(retract_count lambda)" "1" "a withdrawal is attempted on the recovered rig"
eq "$(open_count lambda)" "1" "a FAILED withdrawal leaves the reconcile subject OPEN as the retry handle"
eq "$(bead_for lambda)" "$LAMBDA_BEAD" "the same subject stays open — no fresh bead is filed"

# Next patrol, the withdrawal succeeds: the still-open subject is re-found and closed.
: > "$TMP/retractions"
bash "$SCRIPT" >/dev/null
eq "$(retract_count lambda)" "1" "the next patrol retries the withdrawal on the still-open subject"
eq "$(open_count lambda)" "0" "a successful withdrawal finally closes the subject"

# --- A fast-forward the city's config does not load with. -------------------
# The city imports a pack from each checkout a source of its city.toml or
# pack.toml names, and names the pack's agent keeper. pack_rig's incoming commit
# deletes keeper.
CITY="$TMP/city"
mkdir -p "$CITY/.gc"
config_names() { # SOURCE AGENT... -> the city's rig app imports SOURCE and overrides each AGENT
  local source="$1" agent; shift
  { printf '[[rigs]]\nname = "app"\n\n[rigs.imports.pk]\nsource = "%s"\n' "$source"
    for agent in "$@"; do printf '\n[[rigs.overrides]]\nagent = "%s"\n' "$agent"; done; } > "$CITY/city.toml"
}
city_rigs() { # NAME [ROOT [VIA]] -> the rig list holds the city's root, at ROOT or the city, and its checkout NAME, under VIA or ROOT
  local root="${2:-$CITY}"
  printf '{"rigs":[\n  {"name":"mycity","path":"%s","hq":true},\n  {"name":"%s","path":"%s"}\n]}\n' \
    "$root" "$1" "${3:-$root}/rigs/$1" > "$TMP/rigs.json"
}
# pack_rig NAME -> a checkout under the city whose remote's main is one commit
# ahead and deletes agents/keeper.
pack_rig() {
  local s="$TMP/$1.src"
  git init -q -b main "$s"; mkdir -p "$s/agents/keeper" "$s/agents/other"
  echo keeper > "$s/agents/keeper/agent.toml"; echo other > "$s/agents/other/agent.toml"
  git -C "$s" add -A; git -C "$s" commit -qm p1
  git clone -q --bare "$s" "$TMP/$1.git"; git clone -q "$TMP/$1.git" "$CITY/rigs/$1"
  git -C "$s" rm -rq agents/keeper; git -C "$s" commit -qm "p2: drop keeper"
  git -C "$s" push -q "$TMP/$1.git" main
}
calls() { wc -l < "$TMP/config-calls" | tr -d ' '; }

pack_rig pk
PK_HEAD="$(git -C "$CITY/rigs/pk" rev-parse HEAD)"
config_names rigs/pk keeper
city_rigs pk
: > "$TMP/escalations"; : > "$TMP/retractions"; : > "$TMP/config-calls"; : > "$TMP/slings"; : > "$TMP/nudges"
PK_OUT="$(bash "$SCRIPT")"
PK_BEAD="$(bead_for pk)"
eq "$(git -C "$CITY/rigs/pk" rev-parse HEAD)" "$PK_HEAD" "a fast-forward the city's config does not load with is held"
eq "$PK_OUT" "reconcile-rig-checkouts: 0 advanced, 1 blocked" "a held fast-forward is counted blocked"
eq "$(open_count pk)" "1" "a held fast-forward files one reconcile bead"
eq "$(route_for "$PK_BEAD")" "gc-toolkit.mechanik $PK_BEAD --no-formula --no-convoy" \
  "the pass that files a held fast-forward's bead routes it to the mechanik, pouring nothing and filing no convoy"
eq "$(nudged_for "$PK_BEAD")" "gc-toolkit.mechanik" "…and nudges the mechanik about it"
eq "$(esc_count pk)" "0" "…and puts it to no person on that pass"
body_has pk 'agent "keeper" not found in pack' && ok "the held rig's bead carries what gc said" || bad "the held rig's bead carries what gc said"
body_has pk 'a warning the check leaves out' && bad "the held rig's bead leaves out gc's warnings" || ok "the held rig's bead leaves out gc's warnings"
body_has pk 'p2: drop keeper' && ok "the held rig's bead names the incoming commit" || bad "the held rig's bead names the incoming commit"
body_has pk '^## For the mechanik$' && body_has pk "^- Take out, or rename, each entry of the town's city\.toml that the error above$" \
  && ok "the held rig's bead tells the mechanik to take out or rename the entries gc names" \
  || bad "the held rig's bead tells the mechanik to take out or rename the entries gc names (got '$(body_for pk)')"
body_has pk '^- Leave this bead open\. The reconcile pass closes it once the incoming tree is$' \
  && ok "…to leave the bead open for the pass to close" || bad "…to leave the bead open for the pass to close"
body_has pk '^- A question to a person can appear on this bead while you hold it\. A later$' \
  && ok "…that a question filed while it holds the bead does not stop its edit" \
  || bad "…that a question filed while it holds the bead does not stop its edit"
body_has pk '^  like one that should not have landed, write why in a note on this bead and$' \
  && ok "…and to note why and leave the bead when the edit cannot be worked out" \
  || bad "…and to note why and leave the bead when the edit cannot be worked out"
eq "$(calls)" "2" "a held fast-forward validates the incoming tree and the tree at HEAD"

# The mechanik takes the bead. A later pass that finds the hold standing puts
# it to a person, on the same bead, and routes it no second time.
printf 'gc-toolkit.mechanik\n' > "$TMP/ledger.$PK_BEAD.assignee"
bash "$SCRIPT" >/dev/null
eq "$(esc_count pk)" "1" "a later pass that finds the hold standing puts it to a person"
eq "$(esc_subject pk)" "$PK_BEAD" "…on the bead the first pass filed and routed"
eq "$(open_count pk)" "1" "…and files no second bead"
eq "$(wc -l < "$TMP/slings" | tr -d ' ')" "1" "…and routes the bead no second time"
grep -q 'agent "keeper" not found in pack' <<< "$(msg_for pk)" && ok "the held rig's gate says what gc said" || bad "the held rig's gate says what gc said"
grep -qx "It was routed to gc-toolkit.mechanik, and the hold still stands at this later pass." <<< "$(msg_for pk)" \
  && ok "…and that the mechanik was sent the hold and it still stands" \
  || bad "…and that the mechanik was sent the hold and it still stands (got '$(msg_for pk)')"

# Once the town takes the entry out, the next pass fast-forwards, withdraws the
# question and closes the bead.
config_names rigs/pk
: > "$TMP/config-calls"
bash "$SCRIPT" >/dev/null
eq "$(git -C "$CITY/rigs/pk" rev-parse HEAD)" "$(git -C "$TMP/pk.git" rev-parse main)" "the fast-forward goes once the config loads with the incoming tree"
eq "$(open_count pk)" "0" "the held rig's bead closes once it fast-forwards, while the mechanik holds it"
eq "$(retract_count pk)" "1" "the held rig's gate is withdrawn once it fast-forwards"
eq "$(calls)" "1" "a fast-forward the config loads with validates the incoming tree alone"
: > "$TMP/config-calls"
bash "$SCRIPT" >/dev/null
eq "$(calls)" "0" "a checkout already at its remote runs no check"

# A hold the town clears before a later pass closes a bead that never had a
# question: the withdrawal finds none to withdraw, and nobody is asked.
pack_rig pv
config_names rigs/pv keeper
city_rigs pv
: > "$TMP/escalations"; : > "$TMP/retractions"
bash "$SCRIPT" >/dev/null
PV_BEAD="$(bead_for pv)"
config_names rigs/pv
bash "$SCRIPT" >/dev/null
eq "$(git -C "$CITY/rigs/pv" rev-parse HEAD)" "$(git -C "$TMP/pv.git" rev-parse main)" "a hold the town clears before a later pass fast-forwards"
eq "$(open_count pv)" "0" "…and closes a bead that never had a question"
eq "$(cat "$TMP/ledger.$PV_BEAD.work_outcome" 2>/dev/null)" "no-op open" "…recording its work outcome before the close"
eq "$(retract_subject pv)" "$PV_BEAD" "…after a withdrawal on it, which finds no question when the real one runs"
eq "$(esc_count pv)" "0" "…and nobody is asked"

# A pass whose route does not land puts the hold to a person on that pass.
pack_rig pw
config_names rigs/pw keeper
city_rigs pw
: > "$TMP/escalations"; : > "$TMP/nudges"
FAKE_SLING_FAIL=1 bash "$SCRIPT" >/dev/null 2>"$TMP/pw.err"
eq "$(open_count pw)" "1" "a held fast-forward whose route does not land files its bead"
eq "$(esc_count pw)" "1" "…and puts it to a person on that pass"
eq "$(esc_subject pw)" "$(bead_for pw)" "…on that bead"
eq "$(wc -l < "$TMP/nudges" | tr -d ' ')" "0" "…and nudges no one"
grep -q "could not route rigs/pw's held fast-forward" "$TMP/pw.err" \
  && ok "…and says the route did not land" || bad "…and says the route did not land (got '$(cat "$TMP/pw.err")')"
grep -qx "It could not be routed to the mechanik, whose edit this is, so it comes to you on the pass that found it." <<< "$(msg_for pw)" \
  && ok "…and its question says the route did not land" || bad "…and its question says the route did not land (got '$(msg_for pw)')"

# A bead an earlier pass filed for another stall is not routed when its rig is
# then held for the config, and its question claims no route. py's fast-forward
# is first refused over a local change to a file the incoming commit deletes,
# while the config names no agent, and then the town names keeper.
pack_rig py
echo local-edit > "$CITY/rigs/py/agents/keeper/agent.toml"
config_names rigs/py
city_rigs py
: > "$TMP/escalations"; : > "$TMP/slings"
bash "$SCRIPT" >/dev/null
PY_BEAD="$(bead_for py)"
grep -q 'though it is only behind it' <<< "$(msg_for py)" && ok "py's first pass is a refused fast-forward" || bad "py's first pass is a refused fast-forward (got '$(msg_for py)')"
config_names rigs/py keeper
bash "$SCRIPT" >/dev/null
eq "$(bead_for py)" "$PY_BEAD" "a rig held for the config keeps the bead an earlier pass filed for another stall"
grep -q 'is held off origin/main' <<< "$(msg_for py)" && ok "…and is put to a person as held" || bad "…and is put to a person as held (got '$(msg_for py)')"
eq "$(route_for "$PY_BEAD")" "" "…with no route, since its pass did not file the bead"
grep -q 'It was routed to' <<< "$(msg_for py)" && bad "…and its question claims no route" || ok "…and its question claims no route"

# The mechanik's name comes from the city's roster, under the key the city
# imports the pack as, and a roster that names no mechanik puts the hold to a
# person on the pass that files its bead.
pack_rig pb
config_names rigs/pb keeper
city_rigs pb
: > "$TMP/slings"
FAKE_BINDING=kit bash "$SCRIPT" >/dev/null 2>&1
eq "$(route_for "$(bead_for pb)")" "kit.mechanik $(bead_for pb) --no-formula --no-convoy" \
  "a held fast-forward is routed to the mechanik under the key the city imports the pack as"
pack_rig pr
config_names rigs/pr keeper
city_rigs pr
: > "$TMP/escalations"; : > "$TMP/slings"
FAKE_ROSTER=nomechanik bash "$SCRIPT" >/dev/null 2>&1
eq "$(wc -l < "$TMP/slings" | tr -d ' ')" "0" "a held fast-forward is routed nowhere when the roster names no mechanik"
eq "$(esc_count pr)" "1" "…and is put to a person on the pass that files its bead"

# A nudge that does not land leaves the question to the next pass.
pack_rig px
config_names rigs/px keeper
city_rigs px
: > "$TMP/escalations"
FAKE_NUDGE_FAIL=1 bash "$SCRIPT" >/dev/null 2>"$TMP/px.err"
eq "$(esc_count px)" "0" "a held fast-forward routed with a nudge that does not land is put to no person on that pass"
grep -q "the nudge did not land" "$TMP/px.err" \
  && ok "…and the pass says the nudge did not land" || bad "…and the pass says the nudge did not land (got '$(cat "$TMP/px.err")')"
bash "$SCRIPT" >/dev/null
eq "$(esc_count px)" "1" "…and the next pass puts it to a person while it still stands"

# A config that fails with the tree at HEAD too holds nothing, since the check
# cannot tell then whether the incoming commits break it.
pack_rig pq
config_names rigs/pq keeper ghost
city_rigs pq
: > "$TMP/config-calls"
bash "$SCRIPT" >/dev/null
eq "$(git -C "$CITY/rigs/pq" rev-parse HEAD)" "$(git -C "$TMP/pq.git" rev-parse main)" "a config that fails with both trees holds nothing"
eq "$(open_count pq)" "0" "a config that fails with both trees files no reconcile bead"

# A checkout no pack of the city comes from fast-forwards on one check, since
# the config loads with its incoming tree. The city imports pk's pack and names
# its agent other.
pack_rig pz
config_names rigs/pk other
city_rigs pz
: > "$TMP/config-calls"
bash "$SCRIPT" >/dev/null
eq "$(git -C "$CITY/rigs/pz" rev-parse HEAD)" "$(git -C "$TMP/pz.git" rev-parse main)" "a checkout no pack comes from fast-forwards"
eq "$(calls)" "1" "a checkout no pack comes from is checked against its incoming tree alone"

# A source Gas City resolves to the checkout holds it however it is spelled:
# from the city's root with ./ in a rig's imports, and with // in the city's own.
# In the first, the rig list reaches the city through a symlink.
pack_rig pd
PD_HEAD="$(git -C "$CITY/rigs/pd" rev-parse HEAD)"
config_names ./rigs/pd keeper
ln -s "$CITY" "$TMP/city-link"
city_rigs pd "$TMP/city-link"
: > "$TMP/config-calls"
bash "$SCRIPT" >/dev/null
eq "$(git -C "$CITY/rigs/pd" rev-parse HEAD)" "$PD_HEAD" "a fast-forward is held when a rig imports its pack by a source that starts with ./"
eq "$(open_count pd)" "1" "a fast-forward held under a ./ source files its reconcile bead"
eq "$(calls)" "2" "a ./ source is checked against the incoming tree and the tree at HEAD"
pack_rig pe
PE_HEAD="$(git -C "$CITY/rigs/pe" rev-parse HEAD)"
config_names https://example.invalid/pk keeper
printf '[imports.pe]\nsource = "//rigs/pe"\n' > "$CITY/pack.toml"
city_rigs pe
bash "$SCRIPT" >/dev/null
eq "$(git -C "$CITY/rigs/pe" rev-parse HEAD)" "$PE_HEAD" "a fast-forward is held when the city imports its pack by a source that starts with //"
eq "$(open_count pe)" "1" "a fast-forward held under a // source files its reconcile bead"
rm -f "$CITY/pack.toml"

# A checkout added through a link the root's path does not take is named
# through it, as gc 1.4.3 printed the rig map of a city reached through a link:
# the root resolved, with macOS's /private dropped, and the checkout as it was
# added. Its fast-forward is held as any other's, whether the link leads to the
# root, to a folder below it or to the checkout itself, and so is that of a
# checkout linked into the city from a folder outside it.
GC_ROOT="$(cd "$CITY" && pwd -P)"
case "$GC_ROOT" in /private/tmp/*|/private/var/*) GC_ROOT="${GC_ROOT#/private}" ;; esac
pack_rig pl
PL_HEAD="$(git -C "$CITY/rigs/pl" rev-parse HEAD)"
config_names rigs/pl keeper
city_rigs pl "$GC_ROOT" "$TMP/city-link"
: > "$TMP/config-calls"
bash "$SCRIPT" >/dev/null
eq "$(git -C "$CITY/rigs/pl" rev-parse HEAD)" "$PL_HEAD" "a fast-forward is held when the rig map names the checkout through a link to the root that the root's path does not take"
eq "$(open_count pl)" "1" "…and files its reconcile bead"
eq "$(calls)" "2" "…once it has checked the incoming tree and the tree at HEAD"
pack_rig pm
PM_HEAD="$(git -C "$CITY/rigs/pm" rev-parse HEAD)"
config_names rigs/pm keeper
mkdir -p "$TMP/rigs-link"
ln -s "$CITY/rigs" "$TMP/rigs-link/rigs"
city_rigs pm "$GC_ROOT" "$TMP/rigs-link"
: > "$TMP/config-calls"
bash "$SCRIPT" >/dev/null
eq "$(git -C "$CITY/rigs/pm" rev-parse HEAD)" "$PM_HEAD" "a fast-forward is held when the rig map names the checkout through a link to a folder below the root"
eq "$(open_count pm)" "1" "…and files its reconcile bead"
eq "$(calls)" "2" "…once it has checked the incoming tree and the tree at HEAD"
pack_rig pj
PJ_HEAD="$(git -C "$CITY/rigs/pj" rev-parse HEAD)"
config_names rigs/pj keeper
mkdir -p "$TMP/checkout-link/rigs"
ln -s "$CITY/rigs/pj" "$TMP/checkout-link/rigs/pj"
city_rigs pj "$GC_ROOT" "$TMP/checkout-link"
: > "$TMP/config-calls"
bash "$SCRIPT" >/dev/null
eq "$(git -C "$CITY/rigs/pj" rev-parse HEAD)" "$PJ_HEAD" "a fast-forward is held when the rig map names the checkout at a link to it from a folder outside the city"
eq "$(open_count pj)" "1" "…and files its reconcile bead"
eq "$(calls)" "2" "…once it has checked the incoming tree and the tree at HEAD"
pack_rig po
mv "$CITY/rigs/po" "$TMP/po-outside"
ln -s "$TMP/po-outside" "$CITY/rigs/po"
PO_HEAD="$(git -C "$TMP/po-outside" rev-parse HEAD)"
config_names rigs/po keeper
city_rigs po "$GC_ROOT"
bash "$SCRIPT" >/dev/null
eq "$(git -C "$TMP/po-outside" rev-parse HEAD)" "$PO_HEAD" "a fast-forward is held in a checkout linked into the city from a folder outside it"
eq "$(open_count po)" "1" "…and files its reconcile bead"

# A pack the city reaches only through another pack's imports holds its
# checkout the same way: the city imports a wrapper pack from a folder of its
# own, and the wrapper's pack.toml imports pn's pack.
pack_rig pn
PN_HEAD="$(git -C "$CITY/rigs/pn" rev-parse HEAD)"
mkdir -p "$CITY/packs/wrapper"
printf '[imports.pn]\nsource = "//rigs/pn"\n' > "$CITY/packs/wrapper/pack.toml"
config_names packs/wrapper keeper
city_rigs pn
: > "$TMP/config-calls"
bash "$SCRIPT" >/dev/null
eq "$(git -C "$CITY/rigs/pn" rev-parse HEAD)" "$PN_HEAD" "a fast-forward is held when only another pack's imports name its pack"
eq "$(open_count pn)" "1" "a fast-forward held under another pack's import files its reconcile bead"
eq "$(calls)" "2" "a pack another pack imports is checked against the incoming tree and the tree at HEAD"
rm -rf "$CITY/packs"

# The check's copy of the city reads every file the city's load reads, so a
# fast-forward is held the same way when the city's config takes a fragment by
# include, here one that holds only a comment, or a pack from a folder outside
# the checkout, as another checkout would be.
pack_rig pf
PF_HEAD="$(git -C "$CITY/rigs/pf" rev-parse HEAD)"
config_names rigs/pf keeper
printf 'include = ["fragment.toml"]\n\n%s\n' "$(cat "$CITY/city.toml")" > "$TMP/city.toml"
mv "$TMP/city.toml" "$CITY/city.toml"
echo '# a fragment of the city config' > "$CITY/fragment.toml"
city_rigs pf
: > "$TMP/config-calls"
bash "$SCRIPT" >/dev/null
eq "$(git -C "$CITY/rigs/pf" rev-parse HEAD)" "$PF_HEAD" "a fast-forward is held when the city's config includes a fragment"
eq "$(open_count pf)" "1" "a fast-forward held in a city with an include fragment files its reconcile bead"
eq "$(calls)" "2" "a city with an include fragment is checked against the incoming tree and the tree at HEAD"
rm -f "$CITY/fragment.toml"
pack_rig pg
PG_HEAD="$(git -C "$CITY/rigs/pg" rev-parse HEAD)"
mkdir -p "$CITY/rigs/helpers/agents/helper"
{ printf '[[rigs]]\nname = "app"\n\n[rigs.imports.pg]\nsource = "rigs/pg"\n\n[rigs.imports.helpers]\nsource = "rigs/helpers"\n'
  printf '\n[[rigs.overrides]]\nagent = "%s"\n' keeper helper; } > "$CITY/city.toml"
city_rigs pg
bash "$SCRIPT" >/dev/null
eq "$(git -C "$CITY/rigs/pg" rev-parse HEAD)" "$PG_HEAD" "a fast-forward is held when a pack of the city comes from outside the checkout too"
eq "$(open_count pg)" "1" "a fast-forward held beside a pack from outside the checkout files its reconcile bead"

# --- A rig whose fetch fails. -----------------------------------------------
# rho's origin is gone, so its pass skips it: nothing moves and nothing is filed.
# A fetch that worked first fills its FETCH_HEAD, so the pass is what empties it.
behind_rig rho
echo local-edit > "$TMP/rho/f.txt"
git -C "$TMP/rho" fetch -q origin
git -C "$TMP/rho" remote set-url origin "$TMP/absent.git"
RHO_HEAD="$(git -C "$TMP/rho" rev-parse HEAD)"
rigs_json rho
: > "$TMP/escalations"; : > "$TMP/retractions"
RHO_OUT="$(bash "$SCRIPT")"
eq "$(git -C "$TMP/rho" rev-parse HEAD)" "$RHO_HEAD" "a rig whose fetch fails is not moved"
eq "$(cat "$TMP/rho/f.txt")" "local-edit" "a rig whose fetch fails keeps its local change"
eq "$(esc_count rho)" "0" "a rig whose fetch fails files no gate"
eq "$(open_count rho)" "0" "a rig whose fetch fails files no reconcile bead"
eq "$(retract_count rho)" "0" "a rig whose fetch fails withdraws nothing"
eq "$RHO_OUT" "reconcile-rig-checkouts: 0 advanced, 0 blocked" "a rig whose fetch fails is counted neither advanced nor blocked"
eq "$(wc -c < "$TMP/rho/.git/FETCH_HEAD" | tr -d ' ')" "0" \
  "a rig whose fetch fails is left with an empty FETCH_HEAD, which doctor/check-pour-text-current reports"

# --- A rig whose bead cannot be read. ----------------------------------------
# nu is diverged. A pass whose lookup of nu's bead fails, in each way the fake
# list answers under FAKE_LIST_FAIL, warns and files nothing, whether nu has a
# bead yet or not. The next pass that reads the store keeps to the bead already
# open, and once nu recovers, a pass that cannot read it withdraws and closes
# nothing, leaving both to the pass after.
git init -q -b main "$TMP/nu.src"; commit "$TMP/nu.src" n1; commit "$TMP/nu.src" n2
git clone -q --bare "$TMP/nu.src" "$TMP/nu.git"
git clone -q "$TMP/nu.git" "$TMP/nu"
commit "$TMP/nu" n3-local                                        # diverge
commit "$TMP/nu.src" n3-remote
git -C "$TMP/nu.src" push -q "$TMP/nu.git" main
NU_REMOTE="$(git -C "$TMP/nu.git" rev-parse main)"
NU_WARNED='could not read the reconcile bead of rigs/nu'
rigs_json nu
: > "$TMP/escalations"; : > "$TMP/retractions"
FILED_BEFORE="$(filed_count)"
NU_OUT="$(FAKE_LIST_FAIL=error bash "$SCRIPT" 2>"$TMP/nu.err")"
eq "$(filed_count)" "$FILED_BEFORE" "a pass that cannot read the store files no bead for a rig with none"
eq "$(esc_count nu)" "0" "a pass that cannot read the store files no gate for a rig with no bead"
eq "$NU_OUT" "reconcile-rig-checkouts: 0 advanced, 1 blocked" "a rig whose bead cannot be read is still counted blocked"
grep -q "$NU_WARNED" "$TMP/nu.err" \
  && ok "a pass that cannot read the store warns, naming the rig" \
  || bad "a pass that cannot read the store warns, naming the rig (got '$(cat "$TMP/nu.err")')"
bash "$SCRIPT" >/dev/null
eq "$(open_count nu)" "1" "the next pass that reads the store files the bead"
NU_BEAD="$(bead_for nu)"
for shape in error status object noid; do
  : > "$TMP/escalations"
  FILED_BEFORE="$(filed_count)"
  FAKE_LIST_FAIL="$shape" bash "$SCRIPT" >/dev/null 2>"$TMP/nu.err"
  eq "$(filed_count)" "$FILED_BEFORE" "a lookup that fails ($shape) files no second bead beside the open one"
  eq "$(esc_count nu)" "0" "a lookup that fails ($shape) files no second gate"
  grep -q "$NU_WARNED" "$TMP/nu.err" \
    && ok "a lookup that fails ($shape) warns" \
    || bad "a lookup that fails ($shape) warns (got '$(cat "$TMP/nu.err")')"
done
: > "$TMP/escalations"
bash "$SCRIPT" >/dev/null
eq "$(bead_for nu)" "$NU_BEAD" "the next pass that reads the store keeps to the bead already open"
eq "$(open_count nu)" "1" "the rig still has one open bead"
eq "$(esc_subject nu)" "$NU_BEAD" "the next pass files its gate on the bead already open"

git -C "$TMP/nu" reset --hard -q origin/main
: > "$TMP/retractions"
FAKE_LIST_FAIL=error bash "$SCRIPT" >/dev/null 2>"$TMP/nu.err"
eq "$(git -C "$TMP/nu" rev-parse HEAD)" "$NU_REMOTE" "a rig whose bead cannot be read still fast-forwards"
eq "$(retract_count nu)" "0" "a pass that cannot read a recovered rig's bead withdraws no gate"
eq "$(open_count nu)" "1" "a pass that cannot read a recovered rig's bead closes nothing"
grep -q "$NU_WARNED" "$TMP/nu.err" \
  && ok "a pass that cannot read a recovered rig's bead warns" \
  || bad "a pass that cannot read a recovered rig's bead warns (got '$(cat "$TMP/nu.err")')"
bash "$SCRIPT" >/dev/null
eq "$(retract_subject nu)" "$NU_BEAD" "the next pass that reads the store withdraws the recovered rig's gate"
eq "$(open_count nu)" "0" "the next pass that reads the store closes the recovered rig's bead"

# No subject bead or gate message this suite filed tells a person to run a
# reset that overwrites what is in its way.
RESET_TOLD="$(grep -l -E 'reset --(hard|keep)' "$TMP"/ledger.*.body "$TMP"/escalations.*.msg 2>/dev/null || true)"
eq "$RESET_TOLD" "" "no escalation tells a person to run git reset --hard or --keep"

echo "---"
echo "$PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]
